package upgrade

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/lock"
	"github.com/bytepunx/system-flow/flai/internal/template"
	"github.com/bytepunx/system-flow/flai/internal/workflow"
)

const mini = "../template/testdata/mini"

func vars() map[string]any {
	return map[string]any{"project_name": "p", "project_key": "p", "description": "d"}
}

// render creates a project from the fixture and returns its root and lock.
func render(t *testing.T) (string, *lock.Lock) {
	t.Helper()
	m, err := template.LoadManifest(mini)
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	src := template.Source{Repo: mini, Local: true, Dir: mini}
	res, err := template.Render(m, mini, root, template.Options{Vars: vars(), Source: src})
	if err != nil {
		t.Fatal(err)
	}
	lk := &lock.Lock{Template: lock.Template{Version: m.Version}, Files: res.Hashes}
	if err := lock.Save(root, lk); err != nil {
		t.Fatal(err)
	}
	back, err := lock.Load(root)
	if err != nil || back == nil || len(back.Files) != len(res.Hashes) || back.Files["README.md"] != res.Hashes["README.md"] {
		t.Fatalf("lock round trip: %+v %v", back, err)
	}
	return root, back
}

// newer copies the fixture and changes it: bumped version, changed README
// template, changed CLAUDE baseline, changed plain.txt, a new file.
func newer(t *testing.T) string {
	t.Helper()
	dst := t.TempDir()
	_ = filepath.WalkDir(mini, func(path string, d os.DirEntry, err error) error {
		rel, _ := filepath.Rel(mini, path)
		if d.IsDir() {
			return os.MkdirAll(filepath.Join(dst, rel), 0o755)
		}
		b, _ := os.ReadFile(path)
		return os.WriteFile(filepath.Join(dst, rel), b, 0o644)
	})
	w := func(rel, body string) { _ = os.WriteFile(filepath.Join(dst, rel), []byte(body), 0o644) }
	y, _ := os.ReadFile(filepath.Join(dst, "template.yaml"))
	w("template.yaml", strings.Replace(string(y), "version: 9.9.9", "version: 10.0.0", 1))
	w("root/README.md.tmpl", "# {{ .project_name }} v2\n")
	w("root/CLAUDE.md.tmpl", "# {{ .project_name }}\n\nBaseline line two.\n\n<!-- system-flow:end-of-baseline -->\n\n## Project additions\n")
	w("root/plain.txt", "verbatim v2\n")
	w("root/new.txt", "brand new\n")
	return dst
}

func TestComputeClassesAndApply(t *testing.T) {
	root, lk := render(t)
	// project edits: CLAUDE additions below the marker, plain.txt changed
	claude := filepath.Join(root, "CLAUDE.md")
	b, _ := os.ReadFile(claude)
	_ = os.WriteFile(claude, append(b, []byte("- my rule\n")...), 0o644)
	_ = os.WriteFile(filepath.Join(root, "plain.txt"), []byte("edited by project\n"), 0o644)

	nt := newer(t)
	m, _ := template.LoadManifest(nt)
	src := template.Source{Repo: nt, Local: true, Dir: nt}
	plan, err := Compute(root, m, src, template.Options{Vars: vars(), Source: src}, lk, "9.9.9")
	if err != nil {
		t.Fatal(err)
	}
	classes := map[string]string{}
	for _, c := range plan.Changes {
		classes[c.Path] = c.Class
	}
	want := map[string]string{"README.md": Replace, "CLAUDE.md": Merge, "plain.txt": Conflict, "new.txt": Add, "wip/README.md": Same, "design/system/overview.md": Same}
	for p, cls := range want {
		if classes[p] != cls {
			t.Errorf("%s: got %s want %s", p, classes[p], cls)
		}
	}
	if plan.NoLock || len(plan.Conflicts()) != 1 {
		t.Errorf("plan: %+v", plan)
	}
	written, err := Apply(root, plan, Policy{"plain.txt": "keep"})
	if err != nil {
		t.Fatal(err)
	}
	if len(written) != 3 {
		t.Errorf("written: %v", written)
	}
	got, _ := os.ReadFile(claude)
	if !strings.Contains(string(got), "Baseline line two.") || !strings.Contains(string(got), "- my rule") || strings.Contains(string(got), "line one") {
		t.Errorf("merge:\n%s", got)
	}
	if b, _ := os.ReadFile(filepath.Join(root, "plain.txt")); string(b) != "edited by project\n" {
		t.Error("kept conflict was overwritten")
	}
	if b, _ := os.ReadFile(filepath.Join(root, "README.md")); string(b) != "# p v2\n" {
		t.Errorf("replace: %q", b)
	}
	if _, err := os.Stat(filepath.Join(root, "new.txt")); err != nil {
		t.Error("add missing")
	}
	nl := NewLock(plan, src, m.Version, time.Now())
	if nl.Files["plain.txt"] != lock.Hash([]byte("verbatim v2\n")) {
		t.Error("lock must record the template's hash for kept conflicts")
	}
	// replace-all policy
	written, _ = Apply(root, plan, Policy{"plain.txt": "replace"})
	if b, _ := os.ReadFile(filepath.Join(root, "plain.txt")); string(b) != "verbatim v2\n" || len(written) != 4 {
		t.Errorf("replace policy: %q %v", b, written)
	}
}

// role is a role file as ADR-0207 shapes it, cut short: front matter with
// its topics and charge, its body, the baseline marker, and the additions.
func role(name, topics, charge, body, additions string) string {
	return "---\ntitle: " + name + "\nupdated: 2026-10-28\nstatus: active\nname: " + name + "\nrole: plan\n" +
		"definition:\n  description: Plans.\n  tools: [Read, mcp__flai__item_new]\n  model: inherit\n" +
		"action: plan\ntrigger: [asked]\nitem: [epic, story]\ntopics: [" + topics + "]\ncharge: " + charge + "\n" +
		"tools:\n  - {call: item_new, when: draft-only}\n---\n\n" + body + "\n\n<!-- system-flow:end-of-baseline -->\n\n## Project additions\n" + additions
}

// S-0414: flai upgrade adds a baseline role file the project lacks, and
// merges one it has as it merges a convention: the template's front matter
// and baseline, the project's text from the marker on, and the project's
// topics (ADR-0207).
func TestUpgradeAddsAndMergesBaselineRoleFiles(t *testing.T) {
	root, lk := render(t)
	const planner, analyzer = "design/workflows/roles/planner.md", "design/workflows/roles/analyzer.md"
	// the project's planner from an older template: topics of its own,
	// another field changed, and a rule of its own below the marker
	mine := filepath.Join(root, filepath.FromSlash(planner))
	if err := os.MkdirAll(filepath.Dir(mine), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(mine, []byte(role("planner", "planning, cli", "none", "You are the planner, v1.", "- Plan the CLI first.\n")), 0o644); err != nil {
		t.Fatal(err)
	}
	lk.Topics = map[string][]string{planner: {"planning"}}

	nt := newer(t)
	roles := filepath.Join(nt, "root", "design", "workflows", "roles")
	tpl := map[string]string{
		"planner.md":  role("planner", "planning", "item", "You are the planner, v2.", ""),
		"analyzer.md": role("analyzer", "analysis", "issues", "You are the analyzer.", ""),
	}
	if err := os.MkdirAll(roles, 0o755); err != nil {
		t.Fatal(err)
	}
	for f, body := range tpl {
		if err := os.WriteFile(filepath.Join(roles, f), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	m, _ := template.LoadManifest(nt)
	src := template.Source{Repo: nt, Local: true, Dir: nt}
	plan, err := Compute(root, m, src, template.Options{Vars: vars(), Source: src}, lk, "9.9.9")
	if err != nil {
		t.Fatal(err)
	}
	classes := map[string]string{}
	for _, c := range plan.Changes {
		classes[c.Path] = c.Class
	}
	if classes[planner] != Merge || classes[analyzer] != Add {
		t.Fatalf("planner %q, analyzer %q: want merge and add", classes[planner], classes[analyzer])
	}
	if _, err := Apply(root, plan, Policy{}); err != nil {
		t.Fatal(err)
	}
	want := role("planner", "planning, cli", "item", "You are the planner, v2.", "- Plan the CLI first.\n")
	if b, _ := os.ReadFile(mine); string(b) != want {
		t.Errorf("planner after the upgrade:\n%s\nwant:\n%s", b, want)
	}
	if b, _ := os.ReadFile(filepath.Join(root, filepath.FromSlash(analyzer))); string(b) != tpl["analyzer.md"] {
		t.Errorf("analyzer was not added as the template ships it:\n%s", b)
	}
	if nl := NewLock(plan, src, m.Version, time.Now()); strings.Join(nl.Topics[planner], ",") != "planning" {
		t.Errorf("the new lock must record the template's topics for the planner: %v", nl.Topics[planner])
	}
}

func TestNoLockMakesEveryDifferenceAConflict(t *testing.T) {
	root, _ := render(t)
	_ = os.Remove(filepath.Join(root, lock.File))
	nt := newer(t)
	m, _ := template.LoadManifest(nt)
	src := template.Source{Repo: nt, Local: true, Dir: nt}
	plan, err := Compute(root, m, src, template.Options{Vars: vars(), Source: src}, nil, "9.9.9")
	if err != nil {
		t.Fatal(err)
	}
	if !plan.NoLock || plan.Count(Replace) != 0 || plan.Count(Conflict) != 2 || plan.Count(Merge) != 1 || plan.Count(Add) != 1 {
		t.Errorf("%s", Describe(plan))
	}
	rl, err := Relock(root, m, src, template.Options{Vars: vars(), Source: src}, time.Now())
	if err != nil || len(rl.Files) < 6 || rl.Files["README.md"] != mustHash(t, filepath.Join(root, "README.md")) {
		t.Errorf("relock: %+v %v", rl, err)
	}
}

func mustHash(t *testing.T, p string) string {
	h, err := lock.HashFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return h
}

// S-0134: a project made before conventions carried topics gets topics:
// [all] on every convention from flai upgrade, and keeps its additions.
func TestUpgradeBringsConventionTopics(t *testing.T) {
	const tpl = "../../../template"
	m, err := template.LoadManifest(tpl)
	if err != nil {
		t.Skip("the monorepo's template is not present")
	}
	src := template.Source{Repo: tpl, Local: true, Dir: tpl}
	v := vars()
	for _, k := range []string{"owner", "repo_url", "today"} {
		v[k] = ""
	}
	opts := template.Options{Vars: v, Source: src}
	root := t.TempDir()
	res, err := template.Render(m, tpl, root, opts)
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(root, "design", "conventions")
	files, _ := filepath.Glob(filepath.Join(dir, "*.md"))
	if len(files) == 0 {
		t.Fatal("the template renders no conventions")
	}
	// as the project was: no topics, and a rule of its own below the marker
	for _, f := range files {
		b, _ := os.ReadFile(f)
		if !strings.Contains(string(b), "\ntopics: [all]\n") {
			t.Fatalf("the template's %s has no topics: [all]", filepath.Base(f))
		}
		old := strings.Replace(string(b), "topics: [all]\n", "", 1)
		if err := os.WriteFile(f, []byte(old), 0o644); err != nil {
			t.Fatal(err)
		}
		res.Hashes[filepath.ToSlash(filepath.Join("design", "conventions", filepath.Base(f)))] = lock.Hash([]byte(old))
		if filepath.Base(f) != "README.md" {
			_ = os.WriteFile(f, []byte(old+"- A rule of this project.\n"), 0o644)
		}
	}
	lk := &lock.Lock{Template: lock.Template{Version: "1.0.0"}, Files: res.Hashes}
	plan, err := Compute(root, m, src, opts, lk, "1.0.0")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Apply(root, plan, Policy{}); err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		b, _ := os.ReadFile(f)
		if !strings.Contains(string(b), "\ntopics: [all]\n") {
			t.Errorf("%s has no topics after the upgrade:\n%s", filepath.Base(f), b)
		}
		if filepath.Base(f) != "README.md" && !strings.HasSuffix(string(b), "- A rule of this project.\n") {
			t.Errorf("%s lost the project's addition:\n%s", filepath.Base(f), b)
		}
	}
}

// S-0134: the merge keeps the topics a project set on a convention, and
// takes the template's when the project has none or has what the template
// last gave it.
func TestMergeKeepsTheProjectsTopics(t *testing.T) {
	const marker = "<!-- system-flow:end-of-baseline -->"
	file := func(topics, body string) []byte {
		fm := "---\ntitle: X\n"
		if topics != "" {
			fm += "topics: [" + topics + "]\n"
		}
		return []byte(fm + "order: 10\n---\n\n# X\n\n" + body + "\n\n" + marker + "\n\n## Project additions\n- mine\n")
	}
	tpl := file("code", "v2")
	cases := []struct {
		name, project string
		was           []string
		want          string
	}{
		{"unchanged since applied", "all", []string{"all"}, "code"},
		{"narrowed by the project", "cli, go", []string{"all"}, "cli, go"},
		{"nothing recorded", "cli", nil, "cli"},
		{"no topics in the project", "", []string{"all"}, "code"},
		{"the template's already", "code", []string{"all"}, "code"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := string(merge(tpl, file(c.project, "v1"), c.was))
			want := string(file(c.want, "v2"))
			if got != want {
				t.Errorf("got:\n%s\nwant:\n%s", got, want)
			}
		})
	}
	if Topics([]byte("---\ntopics: [code]\n---\n\n# no marker\n")) != nil {
		t.Error("a file without the marker has no topics to record")
	}
}

func TestLockRoundTripsTopics(t *testing.T) {
	root := t.TempDir()
	lk := &lock.Lock{Files: map[string]string{"a.md": "h"}, Topics: map[string][]string{"a.md": {"cli", "go"}, "b.md": {"all"}}}
	if err := lock.Save(root, lk); err != nil {
		t.Fatal(err)
	}
	back, err := lock.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(back.Topics["a.md"], ",") != "cli,go" || strings.Join(back.Topics["b.md"], ",") != "all" {
		t.Errorf("topics: %v", back.Topics)
	}
}

// S-0134: a project that narrows a convention's topics keeps them through
// flai upgrade, and a convention it left alone takes the template's.
func TestUpgradeKeepsNarrowedConventionTopics(t *testing.T) {
	const tpl = "../../../template"
	m, err := template.LoadManifest(tpl)
	if err != nil {
		t.Skip("the monorepo's template is not present")
	}
	src := template.Source{Repo: tpl, Local: true, Dir: tpl}
	v := vars()
	for _, k := range []string{"owner", "repo_url", "today"} {
		v[k] = ""
	}
	opts := template.Options{Vars: v, Source: src}
	root := t.TempDir()
	res, err := template.Render(m, tpl, root, opts)
	if err != nil {
		t.Fatal(err)
	}
	lk := &lock.Lock{Template: lock.Template{Version: m.Version}, Files: res.Hashes, Topics: TopicsOf(root, res.Written)}
	narrowed := filepath.Join(root, "design", "conventions", "code-quality.md")
	left := filepath.Join(root, "design", "conventions", "git.md")
	if strings.Join(lk.Topics["design/conventions/code-quality.md"], ",") != "all" {
		t.Fatalf("the lock does not record the template's topics: %v", lk.Topics)
	}
	edit := func(p, from, to string) {
		b, _ := os.ReadFile(p)
		if !strings.Contains(string(b), from) {
			t.Fatalf("%s has no %q", p, from)
		}
		_ = os.WriteFile(p, []byte(strings.Replace(string(b), from, to, 1)), 0o644)
	}
	edit(narrowed, "topics: [all]", "topics: [code]")
	// as if the template had given git.md other topics before
	edit(left, "topics: [all]", "topics: [old]")
	lk.Topics["design/conventions/git.md"] = []string{"old"}
	plan, err := Compute(root, m, src, opts, lk, m.Version)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Apply(root, plan, Policy{}); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(narrowed); !strings.Contains(string(b), "\ntopics: [code]\n") {
		t.Errorf("the project's topics were not kept:\n%s", b)
	}
	if b, _ := os.ReadFile(left); !strings.Contains(string(b), "\ntopics: [all]\n") {
		t.Errorf("the template's topics were not taken:\n%s", b)
	}
	nl := NewLock(plan, src, m.Version, time.Now())
	if strings.Join(nl.Topics["design/conventions/code-quality.md"], ",") != "all" {
		t.Errorf("the new lock must record the template's topics, not the project's: %v", nl.Topics["design/conventions/code-quality.md"])
	}
	rl, err := Relock(root, m, src, opts, time.Now())
	if err != nil || strings.Join(rl.Topics["design/conventions/code-quality.md"], ",") != "all" {
		t.Errorf("relock must record the template's topics: %v %v", rl.Topics, err)
	}
}

// boardTemplate copies the fixture and ships body as its workflow file.
func boardTemplate(t *testing.T, body string) (template.Manifest, template.Source) {
	t.Helper()
	dst := t.TempDir()
	err := filepath.WalkDir(mini, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(mini, path)
		if d.IsDir() {
			return os.MkdirAll(filepath.Join(dst, rel), 0o755)
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(dst, rel), b, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
	board := filepath.Join(dst, "root", "design", "workflows", "board.md")
	if err := os.MkdirAll(filepath.Dir(board), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(board, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	m, err := template.LoadManifest(dst)
	if err != nil {
		t.Fatal(err)
	}
	return m, template.Source{Repo: dst, Local: true, Dir: dst}
}

// boardPlan computes the upgrade to the template shipping body, and returns
// the plan and the workflow file's change in it.
func boardPlan(t *testing.T, root, body string, lk *lock.Lock) (*Plan, Change, template.Source, template.Manifest) {
	t.Helper()
	m, src := boardTemplate(t, body)
	plan, err := Compute(root, m, src, template.Options{Vars: vars(), Source: src}, lk, "9.9.9")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range plan.Changes {
		if c.Path == "design/workflows/board.md" {
			return plan, c, src, m
		}
	}
	t.Fatalf("the plan has no design/workflows/board.md: %s", Describe(plan))
	return nil, Change{}, src, m
}

// S-0755: flai upgrade adds the board's workflow file to a project that
// lacks it, and never writes the project's file afterwards, whatever its
// content and the lock; when the template's baseline changed since the lock
// recorded it, the plan says so once, and the new lock records the new hash
// (ADR-0307 §4).
func TestUpgradeAddsTheWorkflowFileAndKeepsTheProjects(t *testing.T) {
	const board = "design/workflows/board.md"
	const v1, v2, own = "---\ntitle: Board\n---\n\nv1\n", "---\ntitle: Board\n---\n\nv2\n", "---\ntitle: Board\n---\n\nthe project's own\n"
	notice := "the template's baseline " + board + " changed"

	t.Run("absent is added", func(t *testing.T) {
		root, lk := render(t)
		plan, c, _, _ := boardPlan(t, root, v1, lk)
		if c.Class != Add {
			t.Fatalf("class %s, want add", c.Class)
		}
		if _, err := Apply(root, plan, Policy{}); err != nil {
			t.Fatal(err)
		}
		if b, _ := os.ReadFile(filepath.Join(root, filepath.FromSlash(board))); string(b) != v1 {
			t.Errorf("added %q, want the template's", b)
		}
	})

	// project is a rendered project holding its own workflow file, with the
	// lock recording was for it, or no entry when was is empty.
	project := func(t *testing.T, was string) (string, *lock.Lock) {
		root, lk := render(t)
		p := filepath.Join(root, filepath.FromSlash(board))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(own), 0o644); err != nil {
			t.Fatal(err)
		}
		if was != "" {
			lk.Files[board] = lock.Hash([]byte(was))
		}
		return root, lk
	}
	untouched := func(t *testing.T, root string) {
		t.Helper()
		if b, _ := os.ReadFile(filepath.Join(root, filepath.FromSlash(board))); string(b) != own {
			t.Errorf("the project's file was written: %q", b)
		}
	}

	t.Run("edited by the project, template unchanged, is kept silently", func(t *testing.T) {
		root, lk := project(t, v1)
		plan, c, _, _ := boardPlan(t, root, v1, lk)
		if c.Class != Same || len(plan.Conflicts()) != 0 || strings.Contains(Describe(plan), notice) {
			t.Fatalf("class %s, conflicts %v: %s", c.Class, plan.Conflicts(), Describe(plan))
		}
		if _, err := Apply(root, plan, Policy{board: "replace"}); err != nil {
			t.Fatal(err)
		}
		untouched(t, root)
	})

	t.Run("template changed since the lock is kept and named once", func(t *testing.T) {
		root, lk := project(t, v1)
		plan, c, src, m := boardPlan(t, root, v2, lk)
		if c.Class != Keep || len(plan.Conflicts()) != 0 || !strings.Contains(Describe(plan), notice) {
			t.Fatalf("class %s, conflicts %v: %s", c.Class, plan.Conflicts(), Describe(plan))
		}
		written, err := Apply(root, plan, Policy{board: "replace"})
		if err != nil {
			t.Fatal(err)
		}
		if slices.Contains(written, board) {
			t.Errorf("written %v", written)
		}
		untouched(t, root)
		nl := NewLock(plan, src, m.Version, time.Now())
		if nl.Files[board] != lock.Hash([]byte(v2)) {
			t.Errorf("the new lock records %s, want the template's new hash", nl.Files[board])
		}
		again, err := Compute(root, m, src, template.Options{Vars: vars(), Source: src}, nl, m.Version)
		if err != nil {
			t.Fatal(err)
		}
		if again.Count(Keep) != 0 || strings.Contains(Describe(again), notice) {
			t.Errorf("the second upgrade names the change again: %s", Describe(again))
		}
	})

	t.Run("no lock entry or no lock is kept silently", func(t *testing.T) {
		root, lk := project(t, "")
		for name, l := range map[string]*lock.Lock{"no entry": lk, "no lock": nil} {
			plan, c, _, _ := boardPlan(t, root, v2, l)
			if c.Class != Same || slices.Contains(plan.Conflicts(), board) || strings.Contains(Describe(plan), notice) {
				t.Errorf("%s: class %s: %s", name, c.Class, Describe(plan))
			}
			if _, err := Apply(root, plan, Policy{board: "replace"}); err != nil {
				t.Fatal(err)
			}
			untouched(t, root)
		}
	})

	t.Run("relock records the template's hash", func(t *testing.T) {
		root, _ := project(t, "")
		m, src := boardTemplate(t, v1)
		rl, err := Relock(root, m, src, template.Options{Vars: vars(), Source: src}, time.Now())
		if err != nil {
			t.Fatal(err)
		}
		if rl.Files[board] != lock.Hash([]byte(v1)) {
			t.Errorf("relock records %s for the workflow file, want the template's hash", rl.Files[board])
		}
	})

	t.Run("under the design folder the layout chooses", func(t *testing.T) {
		root, lk := render(t)
		moved := "plans/workflows/board.md"
		p := filepath.Join(root, filepath.FromSlash(moved))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(own), 0o644); err != nil {
			t.Fatal(err)
		}
		lk.Files[moved] = lock.Hash([]byte(v1))
		m, src := boardTemplate(t, v2)
		plan, err := Compute(root, m, src, template.Options{Vars: vars(), Source: src, Layout: map[string]string{"design": "plans"}}, lk, "9.9.9")
		if err != nil {
			t.Fatal(err)
		}
		classes := map[string]string{}
		for _, c := range plan.Changes {
			classes[c.Path] = c.Class
		}
		if classes[moved] != Keep {
			t.Errorf("%s: class %q, want keep: %s", moved, classes[moved], Describe(plan))
		}
	})
}

// S-1013: when the template's board gained states since the lock recorded
// it, flai upgrade keeps the project's file byte for byte and names, beside
// the baseline's change, each state the project's board lacks, with its
// kind, once per change; a board on either side that does not parse keeps
// the notice without the list (ADR-0307 §4, ADR-0394 choice 10).
func TestUpgradeNamesTheStatesTheTemplatesBoardGained(t *testing.T) {
	const board = "design/workflows/board.md"
	const old = "---\ntitle: Board\nupdated: 2026-12-18\nstatus: active\nstates:\n" +
		"  - {name: backlog, kind: queue, initial: true}\n" +
		"  - {name: review, kind: waiting, limit: true}\n" +
		"  - {name: done, kind: accepted}\n" +
		"  - {name: cancelled, kind: cancelled}\n" +
		"transitions:\n" +
		"  - {from: backlog, to: review}\n" +
		"  - {from: review, to: done}\n" +
		"  - {from: backlog, to: cancelled}\n" +
		"---\n\nThe board.\n"
	// with is old with the named state lines after review's, and a move
	// into and out of each.
	with := func(states ...string) string {
		lines, moves := "", ""
		for _, s := range states {
			lines += "  - " + s + "\n"
			name, _, _ := strings.Cut(strings.TrimPrefix(s, "{name: "), ",")
			moves += "  - {from: review, to: " + name + "}\n  - {from: " + name + ", to: done}\n"
		}
		out := strings.Replace(old, "  - {name: done, kind: accepted}\n", lines+"  - {name: done, kind: accepted}\n", 1)
		return strings.Replace(out, "---\n\nThe board.", moves+"---\n\nThe board.", 1)
	}
	const validating = "{name: validating, kind: waiting, limit: true}"
	const parked = "{name: parked, kind: queue}"
	const archive = "{name: archiving, kind: active}"
	notice := "the template's baseline " + board + " changed: the project's file is kept, carry the change over to it in a story"
	for _, b := range []string{old, with(validating), with(validating, parked, archive)} {
		if _, prob := workflow.Parse(board, b); prob != nil {
			t.Fatalf("a test board does not parse: %s\n%s", prob, b)
		}
	}

	// project is a rendered project whose own workflow file is own, with the
	// lock recording the template's old board for it.
	project := func(t *testing.T, own string) (string, *lock.Lock) {
		t.Helper()
		root, lk := render(t)
		p := filepath.Join(root, filepath.FromSlash(board))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(own), 0o644); err != nil {
			t.Fatal(err)
		}
		lk.Files[board] = lock.Hash([]byte(old))
		return root, lk
	}

	t.Run("a gained state is named once and the project's file is not written", func(t *testing.T) {
		own := strings.Replace(old, "The board.", "The project's board.", 1)
		root, lk := project(t, own)
		plan, c, src, m := boardPlan(t, root, with(validating), lk)
		said := Describe(plan)
		want := notice + "; the template's board gained the state validating (a waiting state with a WIP limit), which the project's board lacks: carry it over in a story"
		if c.Class != Keep || !strings.Contains(said, want) {
			t.Fatalf("class %s, want keep and the gained state named:\n%s", c.Class, said)
		}
		written, err := Apply(root, plan, Policy{board: "replace"})
		if err != nil {
			t.Fatal(err)
		}
		if slices.Contains(written, board) {
			t.Errorf("written %v", written)
		}
		if b, _ := os.ReadFile(filepath.Join(root, filepath.FromSlash(board))); string(b) != own {
			t.Errorf("the project's file was written:\n%s", b)
		}
		nl := NewLock(plan, src, m.Version, time.Now())
		again, err := Compute(root, m, src, template.Options{Vars: vars(), Source: src}, nl, m.Version)
		if err != nil {
			t.Fatal(err)
		}
		if said := Describe(again); again.Count(Keep) != 0 || strings.Contains(said, notice) || strings.Contains(said, "validating") {
			t.Errorf("the second upgrade at the same template says it again: %s", said)
		}
	})

	t.Run("each state the project lacks is named, and none it has", func(t *testing.T) {
		root, lk := project(t, with(validating))
		plan, c, _, _ := boardPlan(t, root, with(validating, parked, archive), lk)
		said := Describe(plan)
		want := notice + "; the template's board gained the states parked (a queue state) and archiving (an active state), which the project's board lacks: carry them over in a story"
		if c.Class != Keep || !strings.Contains(said, want) || strings.Contains(said, "validating") {
			t.Errorf("class %s, want keep naming parked and archiving and not validating:\n%s", c.Class, said)
		}
	})

	t.Run("a project that has every state gets no list", func(t *testing.T) {
		own := strings.Replace(with(validating), "The board.", "The project's board.", 1)
		root, lk := project(t, own)
		plan, c, _, _ := boardPlan(t, root, with(validating), lk)
		if said := Describe(plan); c.Class != Keep || !strings.Contains(said, notice) || strings.Contains(said, "gained") {
			t.Errorf("class %s, want keep with the notice and no list:\n%s", c.Class, said)
		}
	})

	// S-1026: the template renamed its lane validate, with validating as the
	// alias, so a project whose board has it under the old name lacks nothing
	t.Run("a state the template renamed is not named as gained", func(t *testing.T) {
		root, lk := project(t, with(validating))
		plan, c, _, _ := boardPlan(t, root, with("{name: validate, aliases: [validating], kind: waiting, limit: true}"), lk)
		if said := Describe(plan); c.Class != Keep || !strings.Contains(said, notice) || strings.Contains(said, "gained") {
			t.Errorf("class %s, want keep with the notice and no list:\n%s", c.Class, said)
		}
	})

	t.Run("a board that does not parse keeps the notice without the list", func(t *testing.T) {
		const unparsed = "---\ntitle: Board\n---\n\nno states\n"
		for name, sides := range map[string][2]string{
			"the project's":  {unparsed, with(validating)},
			"the template's": {old, unparsed},
		} {
			root, lk := project(t, sides[0])
			plan, c, _, _ := boardPlan(t, root, sides[1], lk)
			if said := Describe(plan); c.Class != Keep || !strings.Contains(said, notice) || strings.Contains(said, "gained") {
				t.Errorf("%s does not parse: class %s, want keep with the notice and no list:\n%s", name, c.Class, said)
			}
			if _, err := Apply(root, plan, Policy{board: "replace"}); err != nil {
				t.Fatal(err)
			}
			if b, _ := os.ReadFile(filepath.Join(root, filepath.FromSlash(board))); string(b) != sides[0] {
				t.Errorf("%s does not parse: the project's file changed:\n%s", name, b)
			}
		}
	})
}

// S-0806: a project whose workflow file is the baseline of a template from
// before ADR-0312, untouched since, keeps it byte for byte when flai upgrade
// runs from a template whose baseline gives a transition's verify, a state's
// runs, and verify_at: upgrade never writes the keys into a project's file,
// so a flai older than them goes on reading it (ADR-0307 §4).
func TestUpgradeKeepsAProjectsWorkflowFileWithoutVerifyKeys(t *testing.T) {
	const board = "design/workflows/board.md"
	const before = "---\ntitle: Board\nupdated: 2026-11-01\nstatus: active\nstates:\n  - {name: backlog, kind: queue, initial: true}\n  - {name: review, kind: waiting}\n  - {name: done, kind: accepted}\ntransitions:\n  - {from: backlog, to: review}\n  - {from: review, to: done}\n---\n\nThe board.\n"
	after := strings.NewReplacer(
		"  - {name: review, kind: waiting}\n", "  - {name: review, kind: waiting, runs: {suites: [smoke], kluster: [deploy, checks]}}\n",
		"  - {from: review, to: done}\n", "  - {from: review, to: done, verify: {suites: all, severity: warn}}\nverify_at: {batch: all, publish: all, ci: [static]}\n",
	).Replace(before)
	for _, key := range []string{"verify:", "runs:", "verify_at:"} {
		if !strings.Contains(after, key) {
			t.Fatalf("the new template's baseline lacks %s:\n%s", key, after)
		}
	}
	root, lk := render(t)
	p := filepath.Join(root, filepath.FromSlash(board))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(before), 0o644); err != nil {
		t.Fatal(err)
	}
	lk.Files[board] = lock.Hash([]byte(before)) // the file as the old template shipped it

	plan, c, _, _ := boardPlan(t, root, after, lk)
	if c.Class != Keep || slices.Contains(plan.Conflicts(), board) {
		t.Fatalf("class %s, conflicts %v, want keep: %s", c.Class, plan.Conflicts(), Describe(plan))
	}
	written, err := Apply(root, plan, Policy{board: "replace"})
	if err != nil {
		t.Fatal(err)
	}
	if slices.Contains(written, board) {
		t.Errorf("written %v", written)
	}
	if b, _ := os.ReadFile(p); string(b) != before {
		t.Errorf("the project's file was written:\n%s", b)
	}
}

// S-0837: a file the template no longer ships is removed when the project
// has not changed it since the lock recorded it, and dropped from the new
// lock; one the project changed, or the lock has no hash for, is retained
// and reported with why; one the project does not hold yields nothing
// (ADR-0316 §5).
func TestUpgradeRemovesARetiredFileOnlyWhenUnchanged(t *testing.T) {
	const publish = "design/workflows/formulas/publish.md"
	const shipped = "---\ntitle: Publish\n---\n\nThe steps.\n\n<!-- system-flow:end-of-baseline -->\n"
	// holding is a rendered project holding content at publish, with the
	// lock recording shipped for it unless unrecorded.
	holding := func(t *testing.T, content string, unrecorded bool) (string, *lock.Lock) {
		t.Helper()
		root, lk := render(t)
		p := filepath.Join(root, filepath.FromSlash(publish))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		if !unrecorded {
			lk.Files[publish] = lock.Hash([]byte(shipped))
		}
		return root, lk
	}
	upgradeTo := func(t *testing.T, root string, lk *lock.Lock) (*Plan, map[string]Change, *lock.Lock) {
		t.Helper()
		nt := newer(t)
		m, _ := template.LoadManifest(nt)
		src := template.Source{Repo: nt, Local: true, Dir: nt}
		plan, err := Compute(root, m, src, template.Options{Vars: vars(), Source: src}, lk, "9.9.9")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := Apply(root, plan, Policy{"plain.txt": "keep"}); err != nil {
			t.Fatal(err)
		}
		byPath := map[string]Change{}
		for _, c := range plan.Changes {
			byPath[c.Path] = c
		}
		return plan, byPath, NewLock(plan, src, m.Version, time.Now())
	}
	exists := func(root string) bool {
		_, err := os.Stat(filepath.Join(root, filepath.FromSlash(publish)))
		return err == nil
	}

	t.Run("unchanged is removed and dropped from the lock", func(t *testing.T) {
		root, lk := holding(t, shipped, false)
		plan, byPath, nl := upgradeTo(t, root, lk)
		if byPath[publish].Class != Remove || slices.Contains(plan.Conflicts(), publish) {
			t.Fatalf("class %q: %s", byPath[publish].Class, Describe(plan))
		}
		if !strings.Contains(Describe(plan), "the template no longer ships "+publish+": removed") {
			t.Errorf("the removal is not named: %s", Describe(plan))
		}
		if exists(root) {
			t.Error("the unchanged retired file was not removed")
		}
		if _, ok := nl.Files[publish]; ok {
			t.Error("the new lock still records the removed file")
		}
	})

	for name, tc := range map[string]struct {
		content    string
		unrecorded bool
		lockless   bool
		why        string
	}{
		"changed below the marker": {content: shipped + "\n- the project's own step\n", why: "differs from the copy"},
		"no hash recorded":         {content: shipped, unrecorded: true, why: "records no hash for it"},
		"no lock":                  {content: shipped, lockless: true, why: "there is no " + lock.File},
	} {
		t.Run(name+" is retained and reported", func(t *testing.T) {
			root, lk := holding(t, tc.content, tc.unrecorded)
			if tc.lockless {
				lk = nil
			}
			plan, byPath, nl := upgradeTo(t, root, lk)
			c := byPath[publish]
			if c.Class != Retain || !strings.Contains(c.Why, tc.why) {
				t.Fatalf("class %q why %q, want retain with %q", c.Class, c.Why, tc.why)
			}
			if !strings.Contains(Describe(plan), "the template no longer ships "+publish+": retained, as "+c.Why) {
				t.Errorf("the retained file is not named with why: %s", Describe(plan))
			}
			if b, _ := os.ReadFile(filepath.Join(root, filepath.FromSlash(publish))); string(b) != tc.content {
				t.Errorf("the retained file was changed: %q", b)
			}
			if got, want := nl.Files[publish], recordedHash(lk, publish); got != want {
				t.Errorf("the new lock records %q for the retained file, want the recorded %q", got, want)
			}
		})
	}

	t.Run("absent yields nothing", func(t *testing.T) {
		root, lk := render(t)
		lk.Files[publish] = lock.Hash([]byte(shipped))
		plan, byPath, _ := upgradeTo(t, root, lk)
		if c, ok := byPath[publish]; ok {
			t.Errorf("an absent retired file is in the plan as %q", c.Class)
		}
		if strings.Contains(Describe(plan), publish) {
			t.Errorf("an absent retired file is named: %s", Describe(plan))
		}
	})

	t.Run("under the design folder the layout chooses", func(t *testing.T) {
		m, _ := template.LoadManifest(mini)
		got := retired(m, template.Options{Layout: map[string]string{"design": "plans"}})
		if !slices.Contains(got, "plans/workflows/formulas/publish.md") {
			t.Errorf("retired paths %v, want the publish formula under plans", got)
		}
	})
}

// S-0813: flai upgrade adds the template's workflow file to a project that
// has none with the move from in-progress to review verifying the suites
// ADR-0323 §1 maps the tests' queue without when to, and says so; the lock
// records the template's hash, so the next upgrade is quiet; a project's own
// file it never writes (ADR-0323 §4). S-0917 (ADR-0359 §4, §5): queue tiers
// that give when are carried over to verify.when on the move to review and
// the acceptance, and the note says so and to remove both keys.
func TestUpgradeWritesTheTestsQueueAndWhenIntoTheWorkflowFileItAdds(t *testing.T) {
	const board = "design/workflows/board.md"
	baseline, err := os.ReadFile("../workflow/baseline/board.md")
	if err != nil {
		t.Fatal(err)
	}
	const (
		queued = "  - {name: unit, command: [go, test], paths: [\"**\"]}\n  - {name: integration, command: [scripts/integration.sh], paths: [\"**\"], queue: true}\n"
		when   = "  - {name: unit, command: [go, test], paths: [\"**\"]}\n  - {name: integration, command: [scripts/integration.sh], paths: [\"**\"], queue: true, when: [\"flai/**\", \"template/**\"]}\n  - {name: smoke, command: [scripts/smoke.sh], all_only: true, queue: true, when: [\"flai/**\", \"template/**\"]}\n"
		plain  = "  - {name: unit, command: [go, test], paths: [\"**\"]}\n"
	)
	// project is a rendered project whose manifest gives tiers.
	project := func(t *testing.T, tiers string) (string, *lock.Lock) {
		t.Helper()
		root, lk := render(t)
		f, err := os.OpenFile(filepath.Join(root, "system-flow.yaml"), os.O_APPEND|os.O_WRONLY, 0)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = f.Close() }()
		if _, err := f.WriteString("tests:\n" + tiers); err != nil {
			t.Fatal(err)
		}
		return root, lk
	}
	// added applies the plan and reads the workflow file it added.
	added := func(t *testing.T, root string, plan *Plan) string {
		t.Helper()
		if _, err := Apply(root, plan, Policy{}); err != nil {
			t.Fatal(err)
		}
		b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(board)))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}

	t.Run("a queue tier without when is left out of the move to review", func(t *testing.T) {
		root, lk := project(t, queued)
		plan, c, src, m := boardPlan(t, root, string(baseline), lk)
		if c.Class != Add {
			t.Fatalf("class %s, want add", c.Class)
		}
		say := Describe(plan)
		for _, want := range []string{"added " + board + " with its move from in-progress to review verifying the suites [unit]", "leaving integration to the merge queue's batch", "remove queue from the tests in system-flow.yaml that give no when"} {
			if !strings.Contains(say, want) {
				t.Errorf("the plan does not say %q: %s", want, say)
			}
		}
		got := added(t, root, plan)
		w, prob := workflow.Parse(board, got)
		if prob != nil {
			t.Fatalf("the added file does not parse: %s", prob)
		}
		tr, ok := w.Find(workflow.TypeStory, "in-progress", "review")
		if !ok || tr.Verify == nil || tr.Verify.Suites.All || !slices.Equal(tr.Verify.Suites.Names, []string{"unit"}) || tr.Verify.Severity != workflow.SeverityWarn {
			t.Fatalf("the move to review verifies %+v, want [unit] with warn:\n%s", tr.Verify, got)
		}
		nl := NewLock(plan, src, m.Version, time.Now())
		if nl.Files[board] != lock.Hash(baseline) {
			t.Errorf("the new lock records %s for the workflow file, want the template's hash", nl.Files[board])
		}
		again, err := Compute(root, m, src, template.Options{Vars: vars(), Source: src}, nl, m.Version)
		if err != nil {
			t.Fatal(err)
		}
		for _, ch := range again.Changes {
			if ch.Path == board && (ch.Class != Same || ch.Note != "") {
				t.Errorf("the second upgrade gives the workflow file class %s, note %q: %s", ch.Class, ch.Note, Describe(again))
			}
		}
	})

	t.Run("queue tiers that give when are carried over to verify.when", func(t *testing.T) {
		root, lk := project(t, when)
		plan, c, src, m := boardPlan(t, root, string(baseline), lk)
		if c.Class != Add {
			t.Fatalf("class %s, want add", c.Class)
		}
		say := Describe(plan)
		for _, want := range []string{"added " + board + " with its move from in-progress to review and its acceptance giving verify.when for the suites [integration, smoke]",
			"(ADR-0359 §4)", "remove queue and when from the tests in system-flow.yaml"} {
			if !strings.Contains(say, want) {
				t.Errorf("the plan does not say %q: %s", want, say)
			}
		}
		if strings.Contains(say, "verifying the suites") {
			t.Errorf("no suite is left to the batch, so the plan names none: %s", say)
		}
		got := added(t, root, plan)
		const line = `    verify: {suites: all, severity: warn, when: {integration: ["flai/**", "template/**"], smoke: ["flai/**", "template/**"]}}` + "\n"
		if !strings.Contains(got, line) {
			t.Errorf("the added file's move to review does not give\n%s\n%s", line, got)
		}
		w, prob := workflow.Parse(board, got)
		if prob != nil {
			t.Fatalf("the added file does not parse: %s", prob)
		}
		want := map[string][]string{"integration": {"flai/**", "template/**"}, "smoke": {"flai/**", "template/**"}}
		review, _ := w.Find(workflow.TypeStory, "in-progress", "review")
		accept, _ := w.WithEffect(workflow.TypeStory, workflow.EffectAccept)
		for name, v := range map[string]*workflow.Verify{"move to review": review.Verify, "acceptance": accept.Verify} {
			if v == nil || !v.Suites.All || !reflect.DeepEqual(v.When, want) {
				t.Errorf("the %s verifies %+v, want all with when %v:\n%s", name, v, want, got)
			}
		}
		nl := NewLock(plan, src, m.Version, time.Now())
		again, err := Compute(root, m, src, template.Options{Vars: vars(), Source: src}, nl, m.Version)
		if err != nil {
			t.Fatal(err)
		}
		for _, ch := range again.Changes {
			if ch.Path == board && (ch.Class != Same || ch.Note != "") {
				t.Errorf("the second upgrade gives the workflow file class %s, note %q: %s", ch.Class, ch.Note, Describe(again))
			}
		}
	})

	t.Run("neither key leaves the template's file and says nothing", func(t *testing.T) {
		root, lk := project(t, plain)
		plan, c, _, _ := boardPlan(t, root, string(baseline), lk)
		if c.Note != "" || strings.Contains(Describe(plan), "queue and when") {
			t.Errorf("note %q: %s", c.Note, Describe(plan))
		}
		if got := added(t, root, plan); got != string(baseline) {
			t.Errorf("added:\n%s\nwant the template's", got)
		}
	})

	t.Run("a project's own file is never written", func(t *testing.T) {
		const own = "---\ntitle: Board\n---\n\nthe project's own\n"
		for name, was := range map[string]string{"template unchanged": string(baseline), "template changed": "---\ntitle: Board\n---\n\nv0\n"} {
			root, lk := project(t, queued)
			p := filepath.Join(root, filepath.FromSlash(board))
			if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(p, []byte(own), 0o644); err != nil {
				t.Fatal(err)
			}
			lk.Files[board] = lock.Hash([]byte(was))
			plan, c, _, _ := boardPlan(t, root, string(baseline), lk)
			if c.Class == Add || c.Note != "" || strings.Contains(Describe(plan), "queue and when") {
				t.Errorf("%s: class %s, note %q: %s", name, c.Class, c.Note, Describe(plan))
			}
			if _, err := Apply(root, plan, Policy{board: "replace"}); err != nil {
				t.Fatal(err)
			}
			if b, _ := os.ReadFile(p); string(b) != own {
				t.Errorf("%s: the project's file was written:\n%s", name, b)
			}
		}
	})
}
