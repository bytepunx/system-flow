package cmd

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/gittest"
)

// runStdin is runIn with content on standard input and the exit code kept.
func runStdin(t *testing.T, dir, stdin string, args ...string) (string, string, int) {
	t.Helper()
	var out, errOut bytes.Buffer
	a := &app{configPath: configOf(t), out: &out, errOut: &errOut, cwd: dir, clock: func() time.Time { return time.Date(2026, 9, 19, 2, 0, 0, 0, time.UTC) }}
	root := testRoot(t, a)
	root.SetArgs(args)
	root.SetIn(strings.NewReader(stdin))
	code := 0
	if err := root.Execute(); err != nil {
		var ee *exitError
		if errors.As(err, &ee) {
			code = ee.code
			if ee.msg != "" {
				a.fail(err)
			}
		} else {
			a.fail(err)
			code = 1
		}
	}
	return out.String(), errOut.String(), code
}

const designDoc = "---\ntitle: Plan\nupdated: 2026-09-01\nstatus: active\n---\n\n# Plan\n\n## Shape\ntext\n"

func docProject(t *testing.T) string {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	inEnv(t, "GIT_AUTHOR_NAME", "Dana Designer")
	root := tempProject(t)
	for _, d := range []string{"wip/kanban/epics", "wip/kanban/stories", "wip/kanban/tasks", "wip/agents", "wip/archive", "design/system", "docs"} {
		_ = os.MkdirAll(filepath.Join(root, d), 0o755)
	}
	_ = os.WriteFile(filepath.Join(root, ".gitignore"), []byte(".flai-cache/\n"), 0o644)
	_ = os.WriteFile(filepath.Join(root, "design/system/plan.md"), []byte(designDoc), 0o644)
	for _, args := range [][]string{{"epic", "new", "Epic"}, {"story", "new", "Editable", "--epic", "E-0001"}} {
		if _, errOut, code := runIn(t, root, args...); code != 0 {
			t.Fatal(errOut)
		}
	}
	gitIn(t, root, "init", "-q", "-b", "main")
	gitIn(t, root, "add", "-A")
	gitIn(t, root, "commit", "-q", "-m", "init")
	return root
}

// TestAsTheDesigner runs the tests of flai doc and file save, as together runs
// them, with the designer's git identity, set once here, so that they run in
// parallel with each other (S-0548).
func TestAsTheDesigner(t *testing.T) {
	gittest.Identity(t, "Dana Designer", "dana@example.com")
	together(t,
		testDocSaveCommitsOnePathAsTheDesigner,
		testDocSaveKeepsTheDesignersOwnDate,
		testDocSaveWithoutCommit,
		testDocSaveBodyModeProtectsFrontMatter,
		testDocSaveRefusesWhatCannotBeEdited,
		testDocSaveConflict,
		testDocSaveWithoutHashCreates,
		testDocSaveWithoutHashRefuses,
		testDocSaveRefusedByTheCheckRestoresTheFile,
		testDocSaveWithAStoryCommitsOnItsBranch,
		testDocSaveWithAStoryRefusesWipAndAStoryWithoutAWorktree,
		testDocSearchRanksSections,
		testDocShowHeadingPrintsOneSection,
		testFileShow,
		testFileRefusesWhatItDoesNotReach,
		testFileSaveWithoutHashCreates,
		testFileSaveCommitsOnePath,
		testFileSaveTokensCommitsTheStylesheet,
		testFileSaveConflict,
		testFileSaveRefused,
		testFileSaveWithAStory,
	)
}

func showDoc(t *testing.T, root, path string, flags ...string) (content, hash, mode string) {
	t.Helper()
	out, errOut, code := runIn(t, root, append([]string{"doc", "show", path, "--json"}, flags...)...)
	if code != 0 {
		t.Fatalf("doc show %s: %s", path, errOut)
	}
	var d struct{ Content, Hash, Mode, Reason string }
	if err := json.Unmarshal([]byte(out), &d); err != nil {
		t.Fatal(err)
	}
	return d.Content, d.Hash, d.Mode
}

func testDocSaveCommitsOnePathAsTheDesigner(t *testing.T) {
	root := docProject(t)
	// an agent's uncommitted wip change must not be swept into the commit
	story := filepath.Join(root, "wip/kanban/stories/S-0001-editable.md")
	s, _ := os.ReadFile(story)
	_ = os.WriteFile(story, append(s, []byte("agent note\n")...), 0o644)

	content, hash, mode := showDoc(t, root, "design/system/plan.md")
	if mode != "full" {
		t.Fatalf("design docs are fully editable, got %s", mode)
	}
	edited := strings.Replace(content, "text\n", "better text\n", 1)
	out, errOut, code := runStdin(t, root, edited, "doc", "save", "design/system/plan.md", "--hash", hash, "--message", "clarify the shape", "--trailer", "Co-Authored-By: flaiover <flaiover@localhost>", "--json")
	if code != 0 {
		t.Fatalf("save: %d %s", code, errOut)
	}
	var res struct {
		Hash      string
		Committed bool
		Commit    string
	}
	_ = json.Unmarshal([]byte(out), &res)
	if !res.Committed || res.Commit == "" || res.Hash == hash {
		t.Errorf("result: %s", out)
	}
	saved, _ := os.ReadFile(filepath.Join(root, "design/system/plan.md"))
	if !strings.Contains(string(saved), "better text") || !strings.Contains(string(saved), "updated: 2026-09-19") {
		t.Errorf("saved content should carry the edit and today's date:\n%s", saved)
	}
	log := gitIn(t, root, "log", "-1", "--format=%an <%ae>%n%B")
	for _, want := range []string{"Dana Designer <dana@example.com>", "docs: clarify the shape", "Co-Authored-By: flaiover <flaiover@localhost>"} {
		if !strings.Contains(log, want) {
			t.Errorf("commit should have %q:\n%s", want, log)
		}
	}
	if files := gitIn(t, root, "show", "--name-only", "--format=", "HEAD"); files != "design/system/plan.md" {
		t.Errorf("the commit must hold that path only, got %q", files)
	}
	if st := gitIn(t, root, "status", "--porcelain"); !strings.Contains(st, "S-0001-editable.md") {
		t.Errorf("the agent's wip change should still be uncommitted: %q", st)
	}

	// the same content again is not a new commit
	_, hash2, _ := showDoc(t, root, "design/system/plan.md")
	out, _, code = runStdin(t, root, string(saved), "doc", "save", "design/system/plan.md", "--hash", hash2, "--json")
	if code != 0 || !strings.Contains(out, `"unchanged": true`) {
		t.Errorf("unchanged save: %d %s", code, out)
	}
}

func testDocSaveKeepsTheDesignersOwnDate(t *testing.T) {
	root := docProject(t)
	content, hash, _ := showDoc(t, root, "design/system/plan.md")
	edited := strings.Replace(content, "updated: 2026-09-01", "updated: 2026-09-10", 1)
	if _, errOut, code := runStdin(t, root, edited, "doc", "save", "design/system/plan.md", "--hash", hash); code != 0 {
		t.Fatal(errOut)
	}
	saved, _ := os.ReadFile(filepath.Join(root, "design/system/plan.md"))
	if !strings.Contains(string(saved), "updated: 2026-09-10") {
		t.Errorf("a date the designer set is kept:\n%s", saved)
	}
}

func testDocSaveWithoutCommit(t *testing.T) {
	root := docProject(t)
	head := gitIn(t, root, "rev-parse", "HEAD")
	content, hash, _ := showDoc(t, root, "design/system/plan.md")
	if out, errOut, code := runStdin(t, root, content+"more\n", "doc", "save", "design/system/plan.md", "--hash", hash, "--no-commit", "--json"); code != 0 || !strings.Contains(out, `"committed": false`) {
		t.Fatalf("--no-commit: %d %s %s", code, out, errOut)
	}
	// and by project setting
	m := filepath.Join(root, "system-flow.yaml")
	data, _ := os.ReadFile(m)
	_ = os.WriteFile(m, append(data, []byte("dashboard:\n  autocommit: false\n")...), 0o644)
	content, hash, _ = showDoc(t, root, "design/system/plan.md")
	if out, errOut, code := runStdin(t, root, content+"and more\n", "doc", "save", "design/system/plan.md", "--hash", hash, "--json"); code != 0 || !strings.Contains(out, `"committed": false`) {
		t.Fatalf("autocommit false: %d %s %s", code, out, errOut)
	}
	if gitIn(t, root, "rev-parse", "HEAD") != head {
		t.Error("nothing should have been committed")
	}
}

func testDocSaveBodyModeProtectsFrontMatter(t *testing.T) {
	root := docProject(t)
	path := "wip/kanban/stories/S-0001-editable.md"
	content, hash, mode := showDoc(t, root, path)
	if mode != "body" {
		t.Fatalf("work items are body mode, got %s", mode)
	}
	out, errOut, code := runStdin(t, root, strings.Replace(content, "status: backlog", "status: done", 1), "doc", "save", path, "--hash", hash, "--json")
	if code != exitDocRefused || !strings.Contains(errOut, "front matter") || !strings.Contains(out, `"refused"`) {
		t.Errorf("front matter change must be refused: %d %s %s", code, out, errOut)
	}
	if now, _ := os.ReadFile(filepath.Join(root, path)); string(now) != content {
		t.Error("a refused save must leave the file as it was")
	}
	edited := strings.Replace(content, "## Goal\n", "## Goal\nEdit bodies in the dashboard.\n", 1)
	if _, errOut, code := runStdin(t, root, edited, "doc", "save", path, "--hash", hash); code != 0 {
		t.Fatalf("body edit: %s", errOut)
	}
	if subject := gitIn(t, root, "log", "-1", "--format=%s"); subject != "chore: [S-0001] edit "+path {
		t.Errorf("subject: %q", subject)
	}
}

func testDocSaveRefusesWhatCannotBeEdited(t *testing.T) {
	root := docProject(t)
	if _, errOut, code := runIn(t, root, "stream", "open", "S-0001", "--no-branch"); code != 0 {
		t.Fatal(errOut)
	}
	_, hash, mode := showDoc(t, root, "wip/agents/index.md")
	if mode != "none" {
		t.Fatalf("index.md is generated, got %s", mode)
	}
	if _, errOut, code := runStdin(t, root, "x\n", "doc", "save", "wip/agents/index.md", "--hash", hash); code != exitDocRefused || !strings.Contains(errOut, "generated") {
		t.Errorf("generated file: %d %s", code, errOut)
	}
	for _, p := range []string{"../outside.md", "system-flow.yaml", "README.md", "design/system/missing.md"} {
		if _, _, code := runIn(t, root, "doc", "show", p); code == 0 {
			t.Errorf("%s must not be served", p)
		}
	}
}

func testDocSaveConflict(t *testing.T) {
	root := docProject(t)
	content, hash, _ := showDoc(t, root, "design/system/plan.md")
	// someone else saves first
	_ = os.WriteFile(filepath.Join(root, "design/system/plan.md"), []byte(strings.Replace(content, "text\n", "their text\n", 1)), 0o644)
	out, errOut, code := runStdin(t, root, strings.Replace(content, "text\n", "my text\n", 1), "doc", "save", "design/system/plan.md", "--hash", hash, "--json")
	if code != exitDocConflict || !strings.Contains(errOut, "conflict:") {
		t.Fatalf("conflict: %d %s", code, errOut)
	}
	var res struct {
		Conflict struct{ Current, Hash, Diff string }
	}
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	c := res.Conflict
	if !strings.Contains(c.Current, "their text") || c.Hash == hash || !strings.Contains(c.Diff, "-their text") || !strings.Contains(c.Diff, "+my text") {
		t.Errorf("conflict payload: %+v", c)
	}
	if !strings.Contains(c.Diff, "--- design/system/plan.md (current)") || !strings.Contains(c.Diff, "+++ design/system/plan.md (yours)") || strings.Contains(c.Diff, root) || strings.Contains(c.Diff, os.TempDir()) {
		t.Errorf("the diff names the two sides and keeps host paths out:\n%s", c.Diff)
	}
	if now, _ := os.ReadFile(filepath.Join(root, "design/system/plan.md")); !strings.Contains(string(now), "their text") {
		t.Error("a conflict must not overwrite the other change")
	}
	// saving over it is the explicit second save with the current hash
	if _, errOut, code := runStdin(t, root, strings.Replace(content, "text\n", "my text\n", 1), "doc", "save", "design/system/plan.md", "--hash", c.Hash); code != 0 {
		t.Errorf("save over: %s", errOut)
	}
}

// I-0624, ADR-0434: flai doc save without --hash creates a document that is
// absent, with its folders, commits that one path, and says so; where the
// project sets dashboard.autocommit: false, it leaves it uncommitted.
func testDocSaveWithoutHashCreates(t *testing.T) {
	root := docProject(t)
	path := "design/system/drafts/new.md"
	content := strings.Replace(designDoc, "status: active\n", "status: active\ntopics: [all]\n", 1)
	out, errOut, code := runStdin(t, root, content, "doc", "save", path)
	if code != 0 {
		t.Fatalf("create: %d %s", code, errOut)
	}
	sha := gitIn(t, root, "rev-parse", "--short", "HEAD")
	if want := "saved " + path + ", committed " + sha + "\n"; out != want {
		t.Errorf("output %q, want %q", out, want)
	}
	if got, err := os.ReadFile(filepath.Join(root, path)); err != nil || string(got) != content {
		t.Errorf("the created content: %q %v", got, err)
	}
	if files := gitIn(t, root, "show", "--name-only", "--format=", "HEAD"); files != path {
		t.Errorf("the commit must hold the created path only, got %q", files)
	}

	m := filepath.Join(root, "system-flow.yaml")
	data, _ := os.ReadFile(m)
	_ = os.WriteFile(m, append(data, []byte("dashboard:\n  autocommit: false\n")...), 0o644)
	out, errOut, code = runStdin(t, root, designDoc, "doc", "save", "docs/new.md")
	if code != 0 || out != "saved docs/new.md, not committed\n" {
		t.Errorf("autocommit false: %d %q %s", code, out, errOut)
	}
	if got := gitIn(t, root, "rev-parse", "--short", "HEAD"); got != sha {
		t.Errorf("nothing should have been committed: %s", got)
	}
}

// ADR-0434: without --hash, a document that exists is a conflict, exit 3, and
// a new one that the check or the folder refuses is exit 4, and a path out of
// reach exit 1; none leaves a file or a folder behind.
func testDocSaveWithoutHashRefuses(t *testing.T) {
	root := docProject(t)
	for _, c := range []struct {
		path, content, want string
		code                int
	}{
		{"design/system/plan.md", designDoc + "mine\n", "conflict: design/system/plan.md", exitDocConflict},
		{"design/system/drafts/new.md", "# No front matter\n", "refused: flai check has", exitDocRefused},
		{"design/adrs/0001-new.md", designDoc, "flai adr new", exitDocRefused},
		{"wip/kanban/stories/S-0009-new.md", designDoc, "flai story new", exitDocRefused},
		{"src/new.md", designDoc, "is outside the design, docs, and wip folders", 1},
	} {
		if _, errOut, code := runStdin(t, root, c.content, "doc", "save", c.path); code != c.code || !strings.Contains(errOut, c.want) {
			t.Errorf("%s: want exit %d with %q, got %d %s", c.path, c.code, c.want, code, errOut)
		}
	}
	if st := gitIn(t, root, "status", "--porcelain"); st != "" {
		t.Errorf("nothing should be left behind: %q", st)
	}
	for _, dir := range []string{"design/system/drafts", "design/adrs", "src"} {
		if _, err := os.Stat(filepath.Join(root, dir)); !os.IsNotExist(err) {
			t.Errorf("the folder %s should not be left behind: %v", dir, err)
		}
	}
}

func testDocSaveRefusedByTheCheckRestoresTheFile(t *testing.T) {
	root := docProject(t)
	content, hash, _ := showDoc(t, root, "design/system/plan.md")
	broken := strings.Replace(content, "title: Plan\n", "", 1)
	out, errOut, code := runStdin(t, root, broken, "doc", "save", "design/system/plan.md", "--hash", hash, "--json")
	if code != exitDocRefused || !strings.Contains(errOut, "refused:") {
		t.Fatalf("a document without a title fails the check: %d %s %s", code, out, errOut)
	}
	if !strings.Contains(out, "doc.title") {
		t.Errorf("the findings should name the rule:\n%s", out)
	}
	if now, _ := os.ReadFile(filepath.Join(root, "design/system/plan.md")); string(now) != content {
		t.Error("a refused save must restore the file")
	}
	if st := gitIn(t, root, "status", "--porcelain"); st != "" {
		t.Errorf("nothing should be left behind: %q", st)
	}
}

// storyWorktreeIn opens S-0001's worktree on story/S-0001 in a docProject and
// commits a change to the plan there, so that the branch's plan is not the
// main checkout's.
func storyWorktreeIn(t *testing.T, root string) string {
	t.Helper()
	wt := filepath.Join(root, ".flai-cache", "worktrees", "S-0001")
	gitIn(t, root, "worktree", "add", "-q", "-b", "story/S-0001", wt)
	plan := filepath.Join(wt, "design/system/plan.md")
	_ = os.WriteFile(plan, []byte(strings.Replace(designDoc, "text\n", "branch text\n", 1)), 0o644)
	gitIn(t, wt, "commit", "-q", "-am", "docs: [S-0001] branch plan")
	return wt
}

// S-0378: flai doc save --story writes and commits the file on the story's
// branch in its worktree, leaves the main checkout as it was, and refuses a
// stale hash as a conflict.
func testDocSaveWithAStoryCommitsOnItsBranch(t *testing.T) {
	root := docProject(t)
	wt := storyWorktreeIn(t, root)
	mainHead := gitIn(t, root, "rev-parse", "HEAD")
	path := "design/system/plan.md"

	content, hash, mode := showDoc(t, root, path, "--story", "S-0001")
	if !strings.Contains(content, "branch text") || mode != "full" {
		t.Fatalf("show --story reads the branch's file: %q %s", content, mode)
	}
	edited := strings.Replace(content, "branch text\n", "better branch text\n", 1)
	out, errOut, code := runStdin(t, root, edited, "doc", "save", path, "--story", "S-0001", "--hash", hash, "--message", "clarify the shape", "--json")
	if code != 0 {
		t.Fatalf("save --story: %d %s", code, errOut)
	}
	var res struct {
		Committed bool
		Commit    string
	}
	if err := json.Unmarshal([]byte(out), &res); err != nil || !res.Committed {
		t.Fatalf("result: %s", out)
	}
	if got := gitIn(t, root, "rev-parse", "--short", "story/S-0001"); got != res.Commit {
		t.Errorf("the commit %s should be story/S-0001's head, which is %s", res.Commit, got)
	}
	if subject := gitIn(t, wt, "log", "-1", "--format=%s"); subject != "docs: [S-0001] clarify the shape" {
		t.Errorf("subject: %q", subject)
	}
	if files := gitIn(t, wt, "show", "--name-only", "--format=", "HEAD"); files != path {
		t.Errorf("the commit must hold that path only, got %q", files)
	}
	if saved, _ := os.ReadFile(filepath.Join(wt, path)); !strings.Contains(string(saved), "better branch text") {
		t.Errorf("the worktree's file carries the edit:\n%s", saved)
	}
	if now, _ := os.ReadFile(filepath.Join(root, path)); string(now) != designDoc {
		t.Errorf("the main checkout's file is left as it was:\n%s", now)
	}
	if gitIn(t, root, "rev-parse", "HEAD") != mainHead || gitIn(t, root, "status", "--porcelain") != "" {
		t.Error("the main checkout is left as it was")
	}

	// the hash loaded before that save is stale now
	out, errOut, code = runStdin(t, root, strings.Replace(content, "branch text\n", "my text\n", 1), "doc", "save", path, "--story", "S-0001", "--hash", hash, "--json")
	if code != exitDocConflict || !strings.Contains(errOut, "conflict:") || !strings.Contains(out, "better branch text") {
		t.Fatalf("a stale hash on the branch is a conflict: %d %s %s", code, out, errOut)
	}
	if saved, _ := os.ReadFile(filepath.Join(wt, path)); !strings.Contains(string(saved), "better branch text") {
		t.Errorf("a conflict must not overwrite the other change:\n%s", saved)
	}
}

// S-0378: --story refuses a story without a worktree and a path under wip,
// which lives on the main checkout (ADR-0019).
func testDocSaveWithAStoryRefusesWipAndAStoryWithoutAWorktree(t *testing.T) {
	root := docProject(t)
	path := "design/system/plan.md"
	_, hash, _ := showDoc(t, root, path)
	for _, args := range [][]string{{"doc", "show", path, "--story", "S-0001"}, {"doc", "save", path, "--story", "S-0001", "--hash", hash}} {
		if _, errOut, code := runStdin(t, root, designDoc, args...); code == 0 || !strings.Contains(errOut, "S-0001: it has no worktree") || !strings.Contains(errOut, "flai stream open S-0001") {
			t.Errorf("%v without a worktree: %d %s", args, code, errOut)
		}
	}
	wt := storyWorktreeIn(t, root)
	wip := "wip/kanban/stories/S-0001-editable.md"
	_, wipHash, _ := showDoc(t, root, wip)
	for _, args := range [][]string{{"doc", "show", wip, "--story", "S-0001"}, {"doc", "save", wip, "--story", "S-0001", "--hash", wipHash}} {
		if _, errOut, code := runStdin(t, root, "x\n", args...); code == 0 || !strings.Contains(errOut, "lives on the main checkout, not on story/S-0001") {
			t.Errorf("%v under wip: %d %s", args, code, errOut)
		}
	}
	if st := gitIn(t, wt, "status", "--porcelain"); st != "" {
		t.Errorf("nothing is written in the worktree: %q", st)
	}
}

// S-0147: flai doc search ranks sections of design and docs.
func testDocSearchRanksSections(t *testing.T) {
	root := docProject(t)
	_ = os.WriteFile(filepath.Join(root, "docs/guide.md"), []byte("---\ntitle: Guide\n---\n\n# Guide\n\n## Install\n\nDownload the shape tool.\n\n## Other\n\nNothing.\n"), 0o644)
	out, errOut, code := runIn(t, root, "doc", "search", "shape")
	if code != 0 {
		t.Fatal(errOut)
	}
	if !strings.Contains(out, "design/system/plan.md § Shape (") || !strings.Contains(out, "docs/guide.md § Install (") || !strings.Contains(out, "\n  Download the shape tool.\n") || strings.Contains(out, "Other") {
		t.Errorf("search:\n%s", out)
	}
	out, errOut, code = runIn(t, root, "doc", "search", "--limit", "1", "--json", "shape")
	if code != 0 {
		t.Fatal(errOut)
	}
	var res struct {
		Query string
		Hits  []struct{ Path, Heading, Lines string }
	}
	if err := json.Unmarshal([]byte(out), &res); err != nil || res.Query != "shape" || len(res.Hits) != 1 {
		t.Errorf("json: %s", out)
	}
	if out, _, code := runIn(t, root, "doc", "search", "heron"); code != 0 || !strings.Contains(out, `no section matches "heron"`) {
		t.Errorf("no match: %d %s", code, out)
	}
	if _, errOut, code := runIn(t, root, "doc", "search", "the"); code == 0 || !strings.Contains(errOut, "no words to rank by") {
		t.Errorf("stopwords: %d %s", code, errOut)
	}
}

// S-0147: flai doc show --heading prints one section; without it, as before.
func testDocShowHeadingPrintsOneSection(t *testing.T) {
	root := docProject(t)
	out, errOut, code := runIn(t, root, "doc", "show", "design/system/plan.md", "--heading", "Plan › Shape")
	if code != 0 || out != "## Shape\ntext\n" {
		t.Errorf("text: %d %q %s", code, out, errOut)
	}
	out, errOut, code = runIn(t, root, "doc", "show", "design/system/plan.md", "--heading", "shape", "--json")
	var part struct {
		Path, Heading, Text string
		Line, Size          int
		Hash                *string
	}
	if err := json.Unmarshal([]byte(out), &part); code != 0 || err != nil || part.Path != "design/system/plan.md" || part.Heading != "Shape" || part.Line != 9 || part.Size != len(part.Text) || part.Hash != nil {
		t.Errorf("json: %d %s %s", code, out, errOut)
	}
	if _, errOut, code := runIn(t, root, "doc", "show", "design/system/plan.md", "--heading", "Size"); code == 0 || !strings.Contains(errOut, `its headings are: \"Plan\", \"Shape\"`) {
		t.Errorf("unknown heading: %d %s", code, errOut)
	}
	if content, hash, mode := showDoc(t, root, "design/system/plan.md"); content != designDoc || hash == "" || mode != "full" {
		t.Errorf("without a heading: %q %q %q", content, hash, mode)
	}
}
