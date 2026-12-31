package release

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/actions"
	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// Found in T-0318's end-to-end review: flaiover reads From/To as plain
// strings, and without this Version marshalled as its struct fields, which
// the board's Publish banner showed as "[object Object]".
func TestVersionMarshalsAsAPlainString(t *testing.T) {
	v := Version{Major: 1, Minor: 2, Patch: 3}
	data, err := json.Marshal(v)
	if err != nil || string(data) != `"1.2.3"` {
		t.Fatalf("marshal: %s %v", data, err)
	}
	var back Version
	if err := json.Unmarshal(data, &back); err != nil || back != v {
		t.Fatalf("round trip: %+v %v", back, err)
	}
	if err := json.Unmarshal([]byte(`"not a version"`), &back); err == nil {
		t.Error("a non-version string must be refused")
	}
}

func TestVersionsAndLevels(t *testing.T) {
	v, ok := ParseVersion("v1.2.3")
	if !ok || v.String() != "1.2.3" || v.Bumped(Major).String() != "2.0.0" || v.Bumped(Minor).String() != "1.3.0" || v.Bumped(Patch).String() != "1.2.4" {
		t.Errorf("version: %v %v", v, ok)
	}
	if _, ok := ParseVersion("flai/v1.0"); ok {
		t.Error("partial version accepted")
	}
	cases := map[*workitem.Item]string{
		{Type: workitem.Epic, Nature: "feature"}:      None, // ADR-0078
		{Type: workitem.Story, Nature: "feature"}:     Minor,
		{Type: workitem.Story, Nature: "remediation"}: Patch,
		{Type: workitem.Story, Nature: "improvement"}: Patch,
	}
	for it, want := range cases {
		if got, err := LevelFor(it); err != nil || got != want {
			t.Errorf("%s/%s: %s %v", it.Type, it.Nature, got, err)
		}
	}
	// ADR-0025, ADR-0066: research and experiments are accepted without a release.
	for _, nature := range []string{"research", "experiment"} {
		if got, err := LevelFor(&workitem.Item{ID: "S-9", Type: workitem.Story, Nature: nature}); err != nil || got != None {
			t.Errorf("%s is accepted with no release: %q %v", nature, got, err)
		}
	}
}

// ADR-0025: a research story plans no release whatever it touched, and the
// plan names the components whose files land on main unreleased.
func TestComputeResearch(t *testing.T) {
	root, r := gitRepo(t)
	// S-003 touched only docs
	findings := &workitem.Item{ID: "S-003", Type: workitem.Story, Nature: "research", Title: "Findings"}
	plan, err := Compute(r, root, m, findings, nil, "")
	if err != nil {
		t.Fatal(err)
	}
	if plan.Level != None || len(plan.Steps) != 0 || len(plan.Unreleased) != 0 || !strings.Contains(plan.Skipped, "S-003 is research") || !strings.Contains(plan.Skipped, "ADR-0025") {
		t.Errorf("docs-only research: %+v", plan)
	}
	if len(plan.Commits) != 1 || len(plan.Untouched) != 1 {
		t.Errorf("the plan still says what the story changed: %+v", plan)
	}
	// S-002 touched two components and carries no tag: for a feature that is
	// an error asking for --deliver; for research there is nothing to deliver.
	code := &workitem.Item{ID: "S-002", Type: workitem.Story, Nature: "research", Title: "Spike with code"}
	plan, err = Compute(r, root, m, code, nil, "")
	if err != nil {
		t.Fatalf("research that touched components is not refused: %v", err)
	}
	if len(plan.Steps) != 0 || plan.Skipped == "" {
		t.Errorf("no step, so no tag and no version bump: %+v", plan)
	}
	if len(plan.Unreleased) != 2 || plan.Unreleased[0].Component != "cli" || plan.Unreleased[1].Component != "web" || len(plan.Unreleased[0].Files) != 1 || plan.Unreleased[0].Files[0] != "cli/feature.go" {
		t.Errorf("components landing unreleased, in manifest order: %+v", plan.Unreleased)
	}
	// a tag or --deliver changes nothing: research never delivers to a component
	code.Tags = []string{"command"}
	plan, _ = Compute(r, root, m, code, nil, "web")
	if len(plan.Steps) != 0 || len(plan.Unreleased) != 2 {
		t.Errorf("tags and --deliver do not make research release: %+v", plan)
	}
	// applying and tagging a research plan changes nothing
	if err := Apply(r, root, plan, time.Date(2026, 9, 19, 0, 0, 0, 0, time.UTC)); err != nil {
		t.Fatal(err)
	}
	tags, err := Tag(r, root, plan)
	if err != nil || len(tags) != 0 {
		t.Errorf("no tags for research: %v %v", tags, err)
	}
	out, _ := r.Run(root, "git", "status", "--porcelain")
	if strings.TrimSpace(out) != "" {
		t.Errorf("no version file or changelog changed: %q", out)
	}
}

// ADR-0066: an experiment plans no release whatever it touched, as research
// does, and its plan names the nature and the components landing unreleased.
func TestComputeExperiment(t *testing.T) {
	root, r := gitRepo(t)
	trial := &workitem.Item{ID: "S-002", Type: workitem.Story, Nature: "experiment", Title: "Trial", Tags: []string{"command"}}
	plan, err := Compute(r, root, m, trial, nil, "web")
	if err != nil {
		t.Fatalf("an experiment that touched components is not refused: %v", err)
	}
	if plan.Level != None || len(plan.Steps) != 0 || !strings.Contains(plan.Skipped, "S-002 is an experiment") || !strings.Contains(plan.Skipped, "ADR-0066") || strings.Contains(plan.Skipped, "research") {
		t.Errorf("an experiment releases nothing, and says so as an experiment: %+v", plan)
	}
	if len(plan.Unreleased) != 2 || plan.Unreleased[0].Component != "cli" || plan.Unreleased[1].Component != "web" {
		t.Errorf("components landing unreleased: %+v", plan.Unreleased)
	}
}

func gitRepo(t *testing.T) (string, execx.Runner) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	root := t.TempDir()
	r := execx.System{}
	run := func(args ...string) {
		if out, err := r.Run(root, "git", args...); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	w := func(rel, body string) {
		p := filepath.Join(root, rel)
		_ = os.MkdirAll(filepath.Dir(p), 0o755)
		_ = os.WriteFile(p, []byte(body), 0o644)
	}
	run("init", "-q", "-b", "main")
	run("config", "user.email", "t@t")
	run("config", "user.name", "t")
	w("cli/main.go", "package main\n")
	w("web/app.js", "// web\n")
	w("tpl/template.yaml", "version: 1.0.0\nlayout: {}\n")
	w("tpl/CHANGELOG.md", "# Changelog\n\n## 1.0.0 - 2026-01-01\n\n- start\n")
	w("docs/a.md", "# a\n")
	run("add", "-A")
	run("commit", "-q", "-m", "chore: [S-001] init")
	run("tag", "-a", "cli/v0.2.0", "-m", "cli 0.2.0")
	run("tag", "-a", "cli/v0.10.0", "-m", "cli 0.10.0") // numeric sort matters
	w("cli/feature.go", "package main\n")
	w("web/x.js", "// touched incidentally\n")
	run("add", "-A")
	run("commit", "-q", "-m", "feat: [S-002] feature")
	w("docs/b.md", "# b\n")
	run("add", "-A")
	run("commit", "-q", "-m", "docs: [S-003] docs only")
	w("tpl/root/x.md", "x\n")
	run("add", "-A")
	run("commit", "-q", "-m", "feat: [S-004] template change")
	return root, r
}

var m = manifest.Manifest{
	Layout: map[string]string{"design": "design", "docs": "docs", "wip": "wip"},
	Projects: []manifest.Project{
		{Name: "cli", Path: "cli", Kind: "go", Tags: []string{"command"}},
		{Name: "web", Path: "web", Kind: "sveltekit"},
		{Name: "tpl", Path: "tpl", Kind: "template"},
	},
}

// writeAcceptedItem writes an archived item file (S-0087's Pending finds
// items by their "chore: [ID] accept and archive" commit, and every such
// item is archived by then) and commits it with that exact message, having
// first written the given files, so the commit also touches whatever
// component the caller wants this item counted against.
func writeAcceptedItem(t *testing.T, root string, r execx.Runner, id, typ, nature, title string, files map[string]string) {
	t.Helper()
	dir := "stories"
	if typ == workitem.Epic {
		dir = "epics"
	}
	fm := "---\nid: " + id + "\ntype: " + typ + "\nnature: " + nature + "\ntitle: " + title + "\nstatus: done\n---\n# " + id + " " + title + "\n"
	p := filepath.Join(root, "wip/archive/kanban", dir, id+"-item.md")
	_ = os.MkdirAll(filepath.Dir(p), 0o755)
	if err := os.WriteFile(p, []byte(fm), 0o644); err != nil {
		t.Fatal(err)
	}
	for rel, body := range files {
		fp := filepath.Join(root, rel)
		_ = os.MkdirAll(filepath.Dir(fp), 0o755)
		if err := os.WriteFile(fp, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := r.Run(root, "git", "add", "-A"); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Run(root, "git", "commit", "-q", "-m", "chore: ["+id+"] accept and archive"); err != nil {
		t.Fatal(err)
	}
}

// TestPendingBatchesTheHighestLevel is S-0087's core rule: several items
// against one component since its last tag release together, at the
// highest delivery level among them, not one release each.
func TestPendingBatchesTheHighestLevel(t *testing.T) {
	root, r := gitRepo(t) // cli tagged at 0.10.0
	repo := &workitem.Repo{Root: root, Manifest: m}
	writeAcceptedItem(t, root, r, "S-101", workitem.Story, "remediation", "Fix one", map[string]string{"cli/a.go": "package main\n"})
	writeAcceptedItem(t, root, r, "S-102", workitem.Story, "feature", "Add a thing", map[string]string{"cli/b.go": "package main\n"})
	writeAcceptedItem(t, root, r, "S-103", workitem.Story, "improvement", "Tidy", map[string]string{"cli/c.go": "package main\n"})

	plans, err := Pending(r, root, m, repo)
	if err != nil {
		t.Fatal(err)
	}
	if len(plans) != 1 || plans[0].Component.Name != "cli" {
		t.Fatalf("one component pending: %+v", plans)
	}
	p := plans[0]
	if p.Level != Minor || p.From.String() != "0.10.0" || p.To.String() != "0.11.0" || p.Tag != "cli/v0.11.0" {
		t.Errorf("the highest level among the batch wins, one bump not three: %+v", p)
	}
	if len(p.Items) != 3 {
		t.Errorf("every item that touched cli is counted: %+v", p.Items)
	}
	if len(p.Files) != 3 {
		t.Errorf("files from every item, deduplicated: %v", p.Files)
	}
}

// Once a component is published (a tag on HEAD, as flai release --pending
// will create), what it already covered is not counted again; only what
// comes after the tag is pending next time (S-0087).
func TestPendingLeavesOutWhatALaterTagAlreadyCovered(t *testing.T) {
	root, r := gitRepo(t) // cli tagged at 0.10.0
	repo := &workitem.Repo{Root: root, Manifest: m}
	writeAcceptedItem(t, root, r, "S-101", workitem.Story, "remediation", "Fix one", map[string]string{"cli/a.go": "package main\n"})

	plans, err := Pending(r, root, m, repo)
	if err != nil || len(plans) != 1 || plans[0].Level != Patch {
		t.Fatalf("before publishing: %+v %v", plans, err)
	}
	// simulate a publish: tag cli at the level Pending found
	if _, err := r.Run(root, "git", "tag", "-a", plans[0].Tag, "-m", "published"); err != nil {
		t.Fatal(err)
	}

	if plans, err := Pending(r, root, m, repo); err != nil || len(plans) != 0 {
		t.Fatalf("right after publishing, nothing new is pending: %+v %v", plans, err)
	}

	writeAcceptedItem(t, root, r, "S-102", workitem.Story, "feature", "Add a thing", map[string]string{"cli/b.go": "package main\n"})
	plans, err = Pending(r, root, m, repo)
	if err != nil || len(plans) != 1 || plans[0].Level != Minor || len(plans[0].Items) != 1 || plans[0].Items[0].ID != "S-102" {
		t.Fatalf("only what came after the tag counts, S-101 is not double counted: %+v %v", plans, err)
	}
}

// A feature story outranks a remediation, and an epic accepted in the batch
// adds no bump of its own (ADR-0078): its stories carry theirs.
func TestPendingAnEpicInTheBatchAddsNothing(t *testing.T) {
	root, r := gitRepo(t)
	repo := &workitem.Repo{Root: root, Manifest: m}
	writeAcceptedItem(t, root, r, "S-101", workitem.Story, "remediation", "Fix one", map[string]string{"cli/a.go": "package main\n"})
	writeAcceptedItem(t, root, r, "S-102", workitem.Story, "feature", "Add a thing", map[string]string{"cli/b.go": "package main\n"})
	writeAcceptedItem(t, root, r, "E-010", workitem.Epic, "feature", "Ship the epic", map[string]string{"cli/c.go": "package main\n"})

	plans, err := Pending(r, root, m, repo)
	if err != nil {
		t.Fatal(err)
	}
	if len(plans) != 1 || plans[0].Level != Minor || plans[0].To.String() != "0.11.0" || len(plans[0].Items) != 2 {
		t.Fatalf("the feature story's minor, not a major for the epic: %+v", plans[0])
	}
}

// Nothing accepted at all: an empty batch, not an error.
func TestPendingEmptyBatch(t *testing.T) {
	root, r := gitRepo(t)
	repo := &workitem.Repo{Root: root, Manifest: m}
	plans, err := Pending(r, root, m, repo)
	if err != nil || len(plans) != 0 {
		t.Errorf("nothing accepted, nothing pending: %+v %v", plans, err)
	}
}

// A research story in the batch contributes nothing to the bump, even
// alongside items that do (ADR-0025 holds under batching too).
func TestPendingResearchContributesNothing(t *testing.T) {
	root, r := gitRepo(t)
	repo := &workitem.Repo{Root: root, Manifest: m}
	writeAcceptedItem(t, root, r, "S-101", workitem.Story, "research", "A finding", map[string]string{"cli/a.go": "package main\n"})

	plans, err := Pending(r, root, m, repo)
	if err != nil {
		t.Fatal(err)
	}
	if len(plans) != 0 {
		t.Errorf("research alone releases nothing, even having touched cli: %+v", plans)
	}

	writeAcceptedItem(t, root, r, "S-102", workitem.Story, "remediation", "Fix one", map[string]string{"cli/b.go": "package main\n"})
	plans, err = Pending(r, root, m, repo)
	if err != nil {
		t.Fatal(err)
	}
	if len(plans) != 1 || plans[0].Level != Patch || len(plans[0].Items) != 1 {
		t.Errorf("research alongside a patch: only the patch counts: %+v", plans)
	}
}

// An experiment in the batch contributes nothing either (ADR-0066).
func TestPendingExperimentContributesNothing(t *testing.T) {
	root, r := gitRepo(t)
	repo := &workitem.Repo{Root: root, Manifest: m}
	writeAcceptedItem(t, root, r, "S-101", workitem.Story, "experiment", "A trial", map[string]string{"cli/a.go": "package main\n"})
	plans, err := Pending(r, root, m, repo)
	if err != nil {
		t.Fatal(err)
	}
	if len(plans) != 0 {
		t.Errorf("an experiment releases nothing, even having touched cli: %+v", plans)
	}
}

func TestComputeAndApply(t *testing.T) {
	root, r := gitRepo(t)
	story := &workitem.Item{ID: "S-002", Type: workitem.Story, Nature: "feature", Title: "Feature", Tags: []string{"command"}}
	plan, err := Compute(r, root, m, story, nil, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Steps) != 2 || plan.Steps[0].Component.Name != "cli" || !plan.Steps[0].Delivered || plan.Steps[0].Level != Minor || plan.Steps[0].To.String() != "0.11.0" || plan.Steps[0].Tag != "cli/v0.11.0" {
		t.Errorf("delivered step: %+v", plan.Steps)
	}
	if plan.Steps[1].Component.Name != "web" || plan.Steps[1].Delivered || plan.Steps[1].Level != Patch || plan.Steps[1].To.String() != "0.0.1" {
		t.Errorf("incidental step: %+v", plan.Steps[1])
	}
	// docs-only story releases nothing
	docs := &workitem.Item{ID: "S-003", Type: workitem.Story, Nature: "feature", Title: "Docs"}
	plan, err = Compute(r, root, m, docs, nil, "")
	if err != nil || plan.Skipped == "" || len(plan.Steps) != 0 || len(plan.Untouched) != 1 {
		t.Errorf("docs-only: %+v %v", plan, err)
	}
	// ambiguous: two components touched, no tag
	amb := &workitem.Item{ID: "S-002", Type: workitem.Story, Nature: "feature", Title: "Ambiguous"}
	if _, err := Compute(r, root, m, amb, nil, ""); err == nil || !strings.Contains(err.Error(), "--deliver") {
		t.Errorf("ambiguous should ask for --deliver: %v", err)
	}
	// parent tags decide; --deliver overrides
	parent := &workitem.Item{ID: "E-001", Type: workitem.Epic, Tags: []string{"web"}}
	plan, _ = Compute(r, root, m, amb, parent, "")
	if plan.Steps[0].Component.Name != "web" || plan.Steps[0].Level != Minor {
		t.Errorf("parent tag: %+v", plan.Steps)
	}
	plan, _ = Compute(r, root, m, amb, parent, "cli")
	if plan.Steps[0].Component.Name != "cli" {
		t.Errorf("--deliver: %+v", plan.Steps)
	}
	// template component: version file and changelog, single touched => delivered
	tplStory := &workitem.Item{ID: "S-004", Type: workitem.Story, Nature: "improvement", Title: "Template tweak"}
	plan, err = Compute(r, root, m, tplStory, nil, "")
	if err != nil || len(plan.Steps) != 1 || plan.Steps[0].Version != "tpl/template.yaml" || plan.Steps[0].To.String() != "1.0.1" || plan.Steps[0].Tag != "" {
		t.Fatalf("template plan: %+v %v", plan, err)
	}
	if err := Apply(r, root, plan, time.Date(2026, 9, 17, 0, 0, 0, 0, time.UTC)); err != nil {
		t.Fatal(err)
	}
	ty, _ := os.ReadFile(filepath.Join(root, "tpl", "template.yaml"))
	cl, _ := os.ReadFile(filepath.Join(root, "tpl", "CHANGELOG.md"))
	if !strings.Contains(string(ty), "version: 1.0.1") || !strings.HasPrefix(string(cl), "# Changelog\n\n## 1.0.1 - 2026-09-17\n\n- S-004 Template tweak (patch).\n\n## 1.0.0") {
		t.Errorf("apply:\n%s\n%s", ty, cl)
	}
	// epic: no bump of its own, whatever its commits touched (ADR-0078)
	epic := &workitem.Item{ID: "S-002", Type: workitem.Epic, Nature: "feature", Title: "Epic", Tags: []string{"cli"}}
	plan, _ = Compute(r, root, m, epic, nil, "")
	if len(plan.Steps) != 0 || !strings.Contains(plan.Skipped, "is an epic") || len(plan.Unreleased) == 0 {
		t.Errorf("epic: %+v", plan)
	}
	plan, _ = Compute(r, root, m, story, nil, "")
	tags, err := Tag(r, root, plan)
	if err != nil || len(tags) != 2 || tags[0] != "cli/v0.11.0" {
		t.Errorf("tag: %v %v", tags, err)
	}
	out, _ := r.Run(root, "git", "tag", "-l", "cli/*")
	if !strings.Contains(out, "cli/v0.11.0") {
		t.Errorf("tags: %s", out)
	}
}

// S-0643: each component's newest release names its tag or version, the
// commit, who made it, and when: an annotated tag its tagger, a lightweight
// tag and the template the commit's author, and a component with none says so.
func TestLastReleases(t *testing.T) {
	root, r := gitRepo(t)
	head, _ := r.Run(root, "git", "rev-parse", "HEAD")
	head = strings.TrimSpace(head)
	first, _ := r.Run(root, "git", "rev-list", "--max-parents=0", "HEAD")
	first = strings.TrimSpace(first)

	got, err := LastReleases(r, root, m)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 {
		t.Fatalf("one per component: %+v", got)
	}
	cli := got[0]
	if cli.Component != "cli" || cli.Version != "0.10.0" || cli.Tag != "cli/v0.10.0" || cli.Commit != first || cli.By != "t" || !strings.HasSuffix(cli.At, "Z") {
		t.Errorf("annotated tag: %+v", cli)
	}
	if web := got[1]; web.Component != "web" || web.Version != "" || web.Commit != "" || web.String() != "web: no release yet" {
		t.Errorf("no release: %+v %q", web, web.String())
	}
	if tpl := got[2]; tpl.Version != "1.0.0" || tpl.File != "tpl/template.yaml" || tpl.Commit != first || tpl.By != "t" || tpl.Tag != "" {
		t.Errorf("template: %+v", tpl)
	}

	if out, err := r.Run(root, "git", "tag", "cli/v0.11.0"); err != nil { // lightweight
		t.Fatal(out, err)
	}
	got, err = LastReleases(r, root, m)
	if err != nil {
		t.Fatal(err)
	}
	if cli := got[0]; cli.Tag != "cli/v0.11.0" || cli.Commit != head || cli.By != "t" || cli.At == "" {
		t.Errorf("lightweight tag: %+v", cli)
	}
	if s := got[0].String(); !strings.HasPrefix(s, "cli/v0.11.0 at "+head[:12]+" by t on ") {
		t.Errorf("one line: %q", s)
	}
}

// I-0016, S-0047: a tag delivers only to a component the commits touched.
func TestDeliveryGoesToATouchedComponent(t *testing.T) {
	root, r := gitRepo(t)
	run := func(args ...string) {
		if out, err := r.Run(root, "git", args...); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	w := func(rel string) {
		p := filepath.Join(root, rel)
		_ = os.MkdirAll(filepath.Dir(p), 0o755)
		_ = os.WriteFile(p, []byte("x\n"), 0o644)
	}
	// S-010: pure CLI work
	w("cli/only.go")
	run("add", "-A")
	run("commit", "-q", "-m", "feat: [S-010] cli only")
	// S-011: mostly web, a little cli
	w("web/a.js")
	w("web/b.js")
	w("web/c.js")
	w("cli/little.go")
	run("add", "-A")
	run("commit", "-q", "-m", "feat: [S-011] mostly web")
	// S-012: one file in each
	w("cli/tie.go")
	w("web/tie.js")
	run("add", "-A")
	run("commit", "-q", "-m", "feat: [S-012] a tie")

	steps := func(plan *Plan) (out []string) {
		for _, st := range plan.Steps {
			kind := "incidental"
			if st.Delivered {
				kind = "delivered"
			}
			out = append(out, st.Component.Name+" "+st.Level+" "+kind)
		}
		return
	}
	story := func(id string, tags ...string) *workitem.Item {
		return &workitem.Item{ID: id, Type: workitem.Story, Nature: "feature", Title: id, Tags: tags}
	}

	// the case that went wrong: [web, command] on CLI-only work
	plan, err := Compute(r, root, m, story("S-010", "web", "command"), nil, "")
	if err != nil {
		t.Fatal(err)
	}
	if got := steps(plan); len(got) != 1 || got[0] != "cli minor delivered" {
		t.Errorf("an untouched component gets no release at all, the touched one delivers: %v", got)
	}
	// several tagged and touched: the most touched files wins, whatever the tag order
	for _, tags := range [][]string{{"command", "web"}, {"web", "command"}} {
		plan, _ = Compute(r, root, m, story("S-011", tags...), nil, "")
		if got := steps(plan); len(got) != 2 || got[0] != "web minor delivered" || got[1] != "cli patch incidental" {
			t.Errorf("tags %v: %v", tags, got)
		}
	}
	// a tie goes to the earlier tag
	plan, _ = Compute(r, root, m, story("S-012", "web", "cli"), nil, "")
	if got := steps(plan); got[0] != "web minor delivered" {
		t.Errorf("tie, web first: %v", got)
	}
	plan, _ = Compute(r, root, m, story("S-012", "cli", "web"), nil, "")
	if got := steps(plan); got[0] != "cli minor delivered" {
		t.Errorf("tie, cli first: %v", got)
	}
	// the story's tags name only an untouched component: the epic's tags are asked next
	epic := &workitem.Item{ID: "E-001", Type: workitem.Epic, Tags: []string{"command"}}
	plan, err = Compute(r, root, m, story("S-010", "tpl"), epic, "")
	if err != nil || steps(plan)[0] != "cli minor delivered" || len(plan.Steps) != 1 {
		t.Errorf("epic tags: %v %v", steps(plan), err)
	}
	// no tag names a touched component, one component touched: it delivers
	plan, err = Compute(r, root, m, story("S-010", "tpl"), nil, "")
	if err != nil || len(plan.Steps) != 1 || steps(plan)[0] != "cli minor delivered" {
		t.Errorf("the only touched component: %v %v", steps(plan), err)
	}
	// no tag names a touched component, two touched: still the operator's call
	if _, err := Compute(r, root, m, story("S-011", "tpl"), nil, ""); err == nil || !strings.Contains(err.Error(), "--deliver") {
		t.Errorf("ambiguous still asks: %v", err)
	}
	// --deliver overrides everything, even towards an untouched component
	plan, _ = Compute(r, root, m, story("S-010", "command"), nil, "web")
	if got := steps(plan); got[0] != "web minor delivered" {
		t.Errorf("--deliver: %v", got)
	}
	// tagged, and touching no component at all: nothing to release
	plan, err = Compute(r, root, m, story("S-003", "command"), nil, "")
	if err != nil || plan.Skipped == "" || len(plan.Steps) != 0 {
		t.Errorf("a tagged docs-only story releases nothing: %+v %v", plan, err)
	}
}

// I-0024: an accepted item whose own plan cannot be computed, such as a
// story touching two components with no tag saying which it delivers to, is
// named once with the reason, beside the rest of the batch, not dropped.
func TestPendingNamesWhatItCannotPlan(t *testing.T) {
	root, r := gitRepo(t)
	repo := &workitem.Repo{Root: root, Manifest: m}
	writeAcceptedItem(t, root, r, "S-101", workitem.Story, "remediation", "Fix one", map[string]string{"cli/a.go": "package main\n"})
	writeAcceptedItem(t, root, r, "S-102", workitem.Story, "feature", "Both sides", map[string]string{"cli/b.go": "package main\n", "web/b.js": "// b\n"})

	b, err := PendingBatch(r, root, m, repo)
	if err != nil {
		t.Fatal(err)
	}
	if len(b.Unplanned) != 1 || b.Unplanned[0].ID != "S-102" || b.Unplanned[0].Title != "Both sides" || !strings.Contains(b.Unplanned[0].Reason, "no tag says which it delivers to") {
		t.Errorf("the ambiguous item is named once, with why: %+v", b.Unplanned)
	}
	if len(b.Plans) != 1 || b.Plans[0].Component.Name != "cli" || len(b.Plans[0].Items) != 1 || b.Plans[0].Items[0].ID != "S-101" {
		t.Errorf("the rest of the batch is still planned: %+v", b.Plans)
	}
	if ids := PendingIDs(r, root, m, repo); !ids["S-101"] || !ids["S-102"] {
		t.Errorf("an item left out is still unpublished: %v", ids)
	}
	if plans, err := Pending(r, root, m, repo); err != nil || len(plans) != 1 {
		t.Errorf("Pending is the batch's plans: %+v %v", plans, err)
	}
}

// S-0181: a release whose front-matter fields changed since the component's
// previous release raises the manifest's flai.minimum to it; one that left
// them alone, a fields file the previous release did not have, a first
// release, or a component with no fields file, does not. I-0107: the
// minimum rises only to a release no newer than the flai publishing, so it
// never names one whose binaries are not built yet.
func TestRaiseMinimum(t *testing.T) {
	root, r := gitRepo(t)
	man := filepath.Join(root, manifest.File)
	_ = os.WriteFile(man, []byte("version: 1\nname: t\nlayout:\n  design: design\n  docs: docs\n  wip: wip\n"), 0o644)
	cli := manifest.Project{Name: "cli", Path: "cli", Kind: "go"}
	plan := func(from, to Version) *PendingPlan {
		return &PendingPlan{Component: cli, From: from, To: to, Tag: "cli/v" + to.String()}
	}
	git := func(args ...string) {
		t.Helper()
		if out, err := r.Run(root, "git", args...); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	fields := filepath.Join(root, "cli", FieldsFile)
	writeFields := func(body, msg string) {
		_ = os.MkdirAll(filepath.Dir(fields), 0o755)
		_ = os.WriteFile(fields, []byte(body), 0o644)
		git("add", "-A")
		git("commit", "-q", "-m", msg)
	}
	minimum := func() string {
		t.Helper()
		got, err := manifest.Load(man)
		if err != nil {
			t.Fatal(err)
		}
		return got.Flai.Minimum
	}
	raise := func(p *PendingPlan, running string, want Raise, why string) {
		t.Helper()
		got, err := RaiseMinimum(r, root, p, running)
		if err != nil || got != want {
			t.Fatalf("%s: %+v %v, want %+v", why, got, err, want)
		}
	}
	raise(plan(Version{0, 10, 0}, Version{0, 11, 0}), "0.11.0", Raise{}, "no fields file")
	writeFields("item: id\n", "feat: [S-005] the fields file")
	raise(plan(Version{0, 10, 0}, Version{0, 11, 0}), "0.11.0", Raise{}, "a fields file cli/v0.10.0 did not have")
	raise(plan(Version{}, Version{0, 1, 0}), "0.1.0", Raise{}, "a first release")
	// S-1096 (row B117): the last release's tag not in this clone is refused
	// with the button that fetches it, and then Publish
	var acts interface{ Actions() []actions.Action }
	if _, err := RaiseMinimum(r, root, plan(Version{0, 10, 5}, Version{0, 11, 0}), "0.11.0"); !errors.As(err, &acts) || len(acts.Actions()) != 2 || acts.Actions()[0].Method != "main.update" || acts.Actions()[1].Method != "publish.run" || !strings.Contains(err.Error(), "the button Take the remote's commits") {
		t.Errorf("a last release whose tag is not here: %v", err)
	}
	git("tag", "-a", "cli/v0.11.0", "-m", "cli 0.11.0")

	// I-0107: flai 0.11.0 publishes 0.12.0, whose fields changed. 0.12.0's
	// binaries are not built yet, so the minimum waits rather than rising.
	writeFields("item: hold id\n", "feat: [S-006] a field")
	raise(plan(Version{0, 11, 0}, Version{0, 12, 0}), "0.11.0", Raise{Waits: "0.12.0"}, "flai 0.11.0 publishing 0.12.0")
	if got := minimum(); got != "" {
		t.Fatalf("flai 0.11.0 raised the minimum to %q, above itself", got)
	}
	raise(plan(Version{0, 11, 0}, Version{0, 12, 0}), "dev", Raise{Waits: "0.12.0", NotRelease: true}, "a dev build")
	raise(plan(Version{0, 11, 0}, Version{0, 12, 0}), "0.0.0-abc1234", Raise{Waits: "0.12.0", NotRelease: true}, "a snapshot build")
	if got := minimum(); got != "" {
		t.Fatalf("a build that is not a release raised the minimum to %q", got)
	}
	git("tag", "-a", "cli/v0.12.0", "-m", "cli 0.12.0")

	// The next publish, still from flai 0.11.0, leaves it waiting; the first
	// from flai 0.12.0 raises it, the fields unchanged since.
	raise(plan(Version{0, 12, 0}, Version{0, 12, 1}), "0.11.0", Raise{Waits: "0.12.0"}, "flai 0.11.0 publishing 0.12.1")
	raise(plan(Version{0, 12, 0}, Version{0, 12, 1}), "0.12.0", Raise{To: "0.12.0"}, "flai 0.12.0 publishing 0.12.1")
	if got := minimum(); got != "0.12.0" {
		t.Fatalf("minimum after a publish from flai 0.12.0: %q", got)
	}
	raise(plan(Version{0, 12, 0}, Version{0, 12, 1}), "0.12.1", Raise{}, "a minimum already at the newest change")

	// The release being published counts once the flai publishing is it.
	writeFields("item: hold id note\n", "feat: [S-007] another field")
	raise(plan(Version{0, 12, 0}, Version{0, 13, 0}), "0.12.0", Raise{Waits: "0.13.0"}, "flai 0.12.0 publishing 0.13.0")
	raise(plan(Version{0, 12, 0}, Version{0, 13, 0}), "0.13.0", Raise{To: "0.13.0"}, "flai 0.13.0 publishing 0.13.0 again")

	if err := manifest.SetMinimum(man, "0.20.0"); err != nil {
		t.Fatal(err)
	}
	raise(plan(Version{0, 12, 0}, Version{0, 13, 0}), "0.13.0", Raise{}, "a minimum above every change")
	if got := minimum(); got != "0.20.0" {
		t.Errorf("minimum lowered: %q", got)
	}
	if _, err := RaiseMinimum(r, root, plan(Version{0, 14, 0}, Version{0, 14, 1}), "0.14.0"); err == nil || !strings.Contains(err.Error(), "cli/v0.14.0") {
		t.Errorf("a last release with no tag is an error naming it, not a change: %v", err)
	}
	if got := minimum(); got != "0.20.0" {
		t.Errorf("minimum moved: %q", got)
	}
}

// A git that fails is an error saying what it was asked, not a minimum left
// as it was in silence.
func TestRaiseMinimumGitFails(t *testing.T) {
	root := t.TempDir()
	_ = os.WriteFile(filepath.Join(root, manifest.File), []byte("version: 1\nname: t\nlayout:\n  design: design\n  docs: docs\n  wip: wip\n"), 0o644)
	_ = os.MkdirAll(filepath.Join(root, "cli", filepath.Dir(FieldsFile)), 0o755)
	_ = os.WriteFile(filepath.Join(root, "cli", FieldsFile), []byte("item: id\n"), 0o644)
	p := &PendingPlan{Component: manifest.Project{Name: "cli", Path: "cli", Kind: "go"}, From: Version{0, 1, 0}, To: Version{0, 2, 0}, Tag: "cli/v0.2.0"}
	_, err := RaiseMinimum(failingGit{}, root, p, "0.2.0")
	if err == nil || !strings.Contains(err.Error(), "list the cli/v* tags") {
		t.Errorf("a failing git: %v", err)
	}
}

type failingGit struct{}

func (failingGit) Run(_, name string, _ ...string) (string, error) {
	return "", errors.New(name + ": not a git repository")
}

func (f failingGit) RunInput(dir, name, _ string, args ...string) (string, error) {
	return f.Run(dir, name, args...)
}

func (failingGit) LookPath(name string) (string, error) { return name, nil }

// I-0107: a changelog that already has a section for the version being
// released, written by hand before the release was cut, gets the release's
// bullets under that heading, not a second heading the markdown lint refuses.
func TestBumpMergesIntoAChangelogSectionTheVersionAlreadyHas(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "tpl"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "tpl", "template.yaml"), []byte("version: 1.0.0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cl := filepath.Join(root, "tpl", "CHANGELOG.md")
	if err := os.WriteFile(cl, []byte("# Changelog\n\n## 1.0.1 - 2026-09-16\n\n- S-004 What the story wrote (patch): the detail.\n\n## 1.0.0 - 2026-01-01\n\n- start\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	to, _ := ParseVersion("1.0.1")
	if err := bumpVersionAndChangelog(root, "tpl/template.yaml", "tpl", to, time.Date(2026, 9, 17, 0, 0, 0, 0, time.UTC), "- S-004 Template tweak (patch).\n"); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(cl)
	want := "# Changelog\n\n## 1.0.1 - 2026-09-16\n\n- S-004 Template tweak (patch).\n- S-004 What the story wrote (patch): the detail.\n\n## 1.0.0 - 2026-01-01\n\n- start\n"
	if string(got) != want {
		t.Errorf("changelog:\n%s\nwant:\n%s", got, want)
	}
	if strings.Count(string(got), "## 1.0.1") != 1 {
		t.Errorf("one heading for 1.0.1:\n%s", got)
	}
}

// S-0550: stories write their changelog lines under "## Unreleased", which
// merges by union, and the release names that section the version: its
// bullets above the stories' lines, a new empty "## Unreleased" above it. A
// changelog without the section is released as before.
func TestBumpNamesTheUnreleasedSectionTheVersion(t *testing.T) {
	const older = "## 1.0.0 - 2026-01-01\n\n- start\n"
	for _, tc := range []struct {
		name, before, want string
	}{
		{
			name:   "lines stories wrote",
			before: "# Changelog\n\n## Unreleased\n\n- S-005 What one story wrote (patch).\n- S-006 What another wrote (patch).\n\n" + older,
			want:   "# Changelog\n\n## Unreleased\n\n## 1.0.1 - 2026-09-17\n\n- S-004 Template tweak (patch).\n- S-005 What one story wrote (patch).\n- S-006 What another wrote (patch).\n\n" + older,
		},
		{
			name:   "empty",
			before: "# Changelog\n\n## Unreleased\n\n" + older,
			want:   "# Changelog\n\n## Unreleased\n\n## 1.0.1 - 2026-09-17\n\n- S-004 Template tweak (patch).\n\n" + older,
		},
		{
			name:   "the only section",
			before: "# Changelog\n\n## Unreleased\n\n- S-005 What one story wrote (patch).\n",
			want:   "# Changelog\n\n## Unreleased\n\n## 1.0.1 - 2026-09-17\n\n- S-004 Template tweak (patch).\n- S-005 What one story wrote (patch).\n",
		},
		{
			name:   "beside a section the version already has",
			before: "# Changelog\n\n## Unreleased\n\n- S-005 What one story wrote (patch).\n\n## 1.0.1 - 2026-09-16\n\n- S-004 What the story wrote by hand (patch).\n\n" + older,
			want:   "# Changelog\n\n## Unreleased\n\n## 1.0.1 - 2026-09-16\n\n- S-004 Template tweak (patch).\n- S-005 What one story wrote (patch).\n- S-004 What the story wrote by hand (patch).\n\n" + older,
		},
		{
			name:   "none",
			before: "# Changelog\n\n" + older,
			want:   "# Changelog\n\n## 1.0.1 - 2026-09-17\n\n- S-004 Template tweak (patch).\n\n" + older,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			if err := os.MkdirAll(filepath.Join(root, "tpl"), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(root, "tpl", "template.yaml"), []byte("version: 1.0.0\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			cl := filepath.Join(root, "tpl", "CHANGELOG.md")
			if err := os.WriteFile(cl, []byte(tc.before), 0o644); err != nil {
				t.Fatal(err)
			}
			to, _ := ParseVersion("1.0.1")
			if err := bumpVersionAndChangelog(root, "tpl/template.yaml", "tpl", to, time.Date(2026, 9, 17, 0, 0, 0, 0, time.UTC), "- S-004 Template tweak (patch).\n"); err != nil {
				t.Fatal(err)
			}
			if got, _ := os.ReadFile(cl); string(got) != tc.want {
				t.Errorf("changelog:\n%s\nwant:\n%s", got, tc.want)
			}
		})
	}
}
