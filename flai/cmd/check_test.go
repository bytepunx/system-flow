package cmd

import (
	"encoding/json"
	"errors"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/check"
	"github.com/bytepunx/system-flow/flai/internal/issues"
	"github.com/bytepunx/system-flow/flai/internal/mdlint"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// scopeFixture copies the good fixture, whose S-004 is in progress, and
// gives the archived S-002 a branch that was never merged (I-0057). It
// ignores .flai-cache/, as a project made from the template does, since the
// record step makes it when it confirms a finding on a work item under the
// checked-write lock (I-0316).
func scopeFixture(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	if err := os.CopyFS(root, os.DirFS("../internal/metrics/testdata/good")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".gitignore"), []byte(".flai-cache/\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	refs := filepath.Join(root, ".git", "refs", "heads", "story")
	if err := os.MkdirAll(refs, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(refs, "S-002"), []byte("0123456789abcdef0123456789abcdef01234567\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return root
}

// untitleOverview takes the title out of root's design/system/overview.md: a
// doc.title warning outside S-004 that its close-out notes and records.
func untitleOverview(t *testing.T, root string) {
	t.Helper()
	overview := filepath.Join(root, "design", "system", "overview.md")
	data, err := os.ReadFile(overview)
	if err != nil || !strings.Contains(string(data), "title: Overview\n") {
		t.Fatalf("overview.md has no title line: %v", err)
	}
	if err := os.WriteFile(overview, []byte(strings.Replace(string(data), "title: Overview\n", "", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
}

// absentMainWorktree is S-004's worktree mounted without its main checkout,
// as in an agent container (I-0219): the good fixture in a folder S-004
// whose .git file names a main checkout's git directory that is not there.
// It returns the worktree and the absent main checkout.
func absentMainWorktree(t *testing.T) (worktree, main string) {
	t.Helper()
	dir := t.TempDir()
	worktree, main = filepath.Join(dir, "S-004"), filepath.Join(dir, "main")
	if err := os.CopyFS(worktree, os.DirFS("../internal/metrics/testdata/good")); err != nil {
		t.Fatal(err)
	}
	files := map[string]string{
		".gitignore": ".flai-cache/\n",
		".git":       "gitdir: " + filepath.Join(main, ".git", "worktrees", "S-004") + "\n",
	}
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(worktree, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return worktree, main
}

// I-0219: flai check in a worktree whose main checkout is absent refuses,
// naming the main checkout and the host, and reads and writes nothing,
// rather than checking the worktree's tracked wip/ for the board's.
func TestCheckRefusesAWorktreeWhoseMainCheckoutIsAbsent(t *testing.T) {
	t.Parallel()
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	worktree, main := absentMainWorktree(t)
	before := treeOf(t, worktree)
	for _, args := range [][]string{
		{"check", "--strict"},
		{"check", "--story", "S-004", "--record-issues"},
		{"check", worktree},
	} {
		out, errOut, code := runIn(t, worktree, args...)
		// the whole error, one line, as the command boundary logs it
		want := `"err":"flai check needs the main checkout ` + main + ", whose wip/ is the board, which is not here: " + worktree + ` is a story worktree mounted without it, as in an agent container; run flai check on the host, or call the MCP tool verify, which runs it there"}`
		if code == 0 || out != "" || !strings.Contains(errOut, want) {
			t.Errorf("%v: exit %d\nout %q\nerr %q, want %q", args, code, out, errOut, want)
		}
	}
	if after := treeOf(t, worktree); !maps.Equal(before, after) {
		t.Error("a refused check changed the worktree")
	}
}

// S-0249: --story S-nnnn passes over the findings outside the story, says
// how many in the summary, and marks them in --json.
func TestCheckStoryPassesOverFindingsOutsideIt(t *testing.T) {
	t.Parallel()
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	root := scopeFixture(t)
	untitleOverview(t, root)
	const untitled = "design/system/overview.md:1: warning: doc.title: front matter needs a title"
	out, errOut, code := runIn(t, root, "check", "--strict")
	if code != 1 || !strings.Contains(out, untitled+"\n") {
		t.Fatalf("unscoped --strict should fail on overview.md's title: %d\n%s%s", code, out, errOut)
	}
	out, errOut, code = runIn(t, root, "check", "--strict", "--story", "S-4")
	if code != 0 {
		t.Fatalf("scoped to S-004, --strict should pass: %d\n%s%s", code, out, errOut)
	}
	for _, want := range []string{
		untitled + " (outside S-004)\n",
		"10 items checked, 0 errors, 2 warnings; 2 outside S-004, notes the run passes over\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %q:\n%s", want, out)
		}
	}

	out, _, code = runIn(t, root, "check", "--strict", "--story", "S-004", "--json")
	var res struct {
		Warnings int `json:"warnings"`
		Advisory int `json:"advisory"`
		Outside  int `json:"outside"`
		Findings []struct {
			Rule    string `json:"rule"`
			Outside bool   `json:"outside"`
		} `json:"findings"`
	}
	if err := json.Unmarshal([]byte(out), &res); err != nil || code != 0 {
		t.Fatalf("json: %d %v %s", code, err, out)
	}
	if res.Outside != 2 || res.Warnings != 2 || res.Advisory != 0 || len(res.Findings) != 2 {
		t.Fatalf("json counts: %+v", res)
	}
	for _, f := range res.Findings {
		if !f.Outside {
			t.Errorf("%s should carry outside: %s", f.Rule, out)
		}
	}
	// Unscoped, --json has no outside at all.
	out, _, _ = runIn(t, root, "check", "--json")
	if strings.Contains(out, `"outside"`) {
		t.Errorf("unscoped json should not mention outside:\n%s", out)
	}

	if _, errOut, code := runIn(t, root, "check", "--story", "T-003"); code == 0 || !strings.Contains(errOut, "scope the check to T-003: it is a task; name a story") {
		t.Errorf("a task is not a scope: %d %s", code, errOut)
	}
}

// I-0174: --story takes several stories, comma-separated or repeated, as a
// merge queue batch names them; a finding outside both is a note, the
// summary names both, and --record-issues, which records one close-out's
// findings, is refused before checking.
func TestCheckStoryTakesSeveralStories(t *testing.T) {
	t.Parallel()
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	root := overlapFixture(t, "", map[string]string{"S-006": "docs"})
	untitleOverview(t, root)
	const untitled = "design/system/overview.md:1: warning: doc.title: front matter needs a title"
	out, errOut, code := runIn(t, root, "check", "--strict")
	if code != 1 || !strings.Contains(out, untitled+"\n") {
		t.Fatalf("unscoped --strict should fail on overview.md's title: %d\n%s%s", code, out, errOut)
	}
	for _, args := range [][]string{{"--story", "S-004,S-006"}, {"--story", "S-4", "--story", "S-006"}} {
		out, errOut, code = runIn(t, root, append([]string{"check", "--strict"}, args...)...)
		if code != 0 {
			t.Fatalf("%v: scoped to S-004 and S-006, --strict should pass: %d\n%s%s", args, code, out, errOut)
		}
		for _, want := range []string{untitled + " (outside S-004, S-006)\n", "; 2 outside S-004, S-006, notes the run passes over\n"} {
			if !strings.Contains(out, want) {
				t.Errorf("%v: output lacks %q:\n%s", args, want, out)
			}
		}
	}

	out, errOut, code = runIn(t, root, "check", "--strict", "--story", "S-004,S-006", "--record-issues")
	if code == 0 || !strings.Contains(errOut, "--record-issues records the findings outside one story's close-out, and --story names 2 (S-004, S-006)") || strings.Contains(out, "items checked") {
		t.Errorf("--record-issues with two stories should be refused before checking: %d\n%s%s", code, out, errOut)
	}
	if names := issueFiles(t, root); names != nil {
		t.Errorf("a refused run should write nothing under design/issues, got %v", names)
	}
}

// gitScript answers the git commands flai stream diff and git status run,
// for a story branch that changes design/system/overview.md, or, with
// porcelain, a worktree that has it uncommitted; statusErr fails git status.
type gitScript struct {
	changed, porcelain string
	statusErr          error
	more               map[string]string // what other commands answer, by their arguments
}

func (g gitScript) Run(_, _ string, args ...string) (string, error) {
	cmd := strings.Join(args, " ")
	if out, ok := g.more[cmd]; ok {
		return out, nil
	}
	switch {
	case cmd == "rev-parse --is-inside-work-tree":
		return "true", nil
	case cmd == "rev-parse --verify --quiet refs/heads/story/S-004":
		return "abc", nil
	case cmd == "rev-parse --abbrev-ref HEAD":
		return "main", nil
	case strings.HasPrefix(cmd, "merge-base "), strings.HasPrefix(cmd, "rev-parse --short "):
		return "base", nil
	case strings.HasPrefix(cmd, "rev-list --count "):
		return "1", nil
	case strings.HasPrefix(cmd, "diff --name-status "):
		if g.changed == "" {
			return "", nil
		}
		return "M\x00" + g.changed + "\x00", nil
	case strings.HasPrefix(cmd, "diff --numstat "):
		if g.changed == "" {
			return "", nil
		}
		return "1\t1\t" + g.changed + "\x00", nil
	case strings.HasPrefix(cmd, "diff --no-color "):
		return "@@ -1 +1 @@\n", nil
	case cmd == "status --porcelain":
		return g.porcelain, g.statusErr
	}
	return "", errors.New("unscripted: git " + cmd)
}

func (g gitScript) RunInput(dir, name, _ string, args ...string) (string, error) {
	return g.Run(dir, name, args...)
}

func (gitScript) LookPath(name string) (string, error) { return name, nil }

// S-0249: a finding on a path the story's branch changes, committed or
// uncommitted in its worktree, is the story's and still fails --strict.
func TestCheckStoryFailsOnAPathItChanges(t *testing.T) {
	t.Parallel()
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	for _, tc := range []struct {
		name string
		git  gitScript
		code int
	}{
		{"committed on its branch", gitScript{changed: "design/system/overview.md"}, 1},
		{"uncommitted in its worktree", gitScript{porcelain: " M design/system/overview.md\n"}, 1},
		{"changed elsewhere", gitScript{changed: "flai/main.go"}, 0},
		{"a worktree that does not read", gitScript{statusErr: errors.New("fatal: not a git repository")}, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := scopeFixture(t)
			overview := filepath.Join(root, "design/system/overview.md")
			data, _ := os.ReadFile(overview)
			if err := os.WriteFile(overview, []byte(strings.Replace(string(data), "title: Overview\n", "", 1)), 0o644); err != nil {
				t.Fatal(err)
			}
			if err := os.MkdirAll(filepath.Join(root, ".flai-cache", "worktrees", "S-004"), 0o755); err != nil {
				t.Fatal(err)
			}
			out, errOut, code := runWithApp(t, &app{configPath: configOf(t), cwd: root, runner: tc.git}, "check", "--strict", "--story", "S-004")
			if code != tc.code {
				t.Fatalf("exit %d, want %d:\n%s%s", code, tc.code, out, errOut)
			}
			line := "design/system/overview.md:1: warning: doc.title: front matter needs a title"
			if tc.git.statusErr != nil {
				if !strings.Contains(errOut, "read what S-004 has uncommitted in") || strings.Contains(out, "items checked") {
					t.Errorf("an unreadable worktree should stop the run:\n%s%s", out, errOut)
				}
				return
			}
			if tc.code == 1 && !strings.Contains(out, line+"\n") {
				t.Errorf("doc.title should be the story's:\n%s", out)
			}
			if tc.code == 0 && !strings.Contains(out, line+" (outside S-004)\n") {
				t.Errorf("doc.title should be outside the story:\n%s", out)
			}
		})
	}
}

// issueFiles is the files under design/issues in root, by name.
func issueFiles(t *testing.T, root string) []string {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(root, "design", "issues"))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	return names
}

// S-0249: --record-issues records each rule's findings outside the story in
// one issue, once per story and findings, and bumps it for another story.
func TestCheckRecordIssuesOpensThenBumpsOncePerStory(t *testing.T) {
	t.Parallel()
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	root := scopeFixture(t)
	untitleOverview(t, root)
	issue := filepath.Join(root, "design", "issues", "I-0001-flai-check-finds-doc-title-outside-the-story-at-close-out.md")
	finding := "`design/system/overview.md`: `front matter needs a title`"
	read := func() string {
		t.Helper()
		data, err := os.ReadFile(issue)
		if err != nil {
			t.Fatalf("the doc.title issue: %v (files: %v)", err, issueFiles(t, root))
		}
		return string(data)
	}

	out, errOut, code := runIn(t, root, "check", "--strict", "--story", "S-004", "--record-issues")
	if code != 0 {
		t.Fatalf("first run: exit %d\n%s%s", code, out, errOut)
	}
	if !strings.Contains(out, "recorded doc.title outside S-004 in I-0001 (opened)\n") {
		t.Errorf("first run should say it opened the issue:\n%s", out)
	}
	doc := read()
	for _, want := range []string{
		"title: \"flai check finds `doc.title` outside the story at close-out\"\n",
		"class: efficiency\n", "count: 1\n", "Story: S-0004.\n", finding + "\n",
	} {
		if !strings.Contains(doc, want) {
			t.Errorf("first run: issue lacks %q:\n%s", want, doc)
		}
	}
	if summary, err := os.ReadFile(filepath.Join(root, "design", "issues", "summary.md")); err != nil || !strings.Contains(string(summary), "[I-0001]") {
		t.Errorf("summary.md should list I-0001: %v\n%s", err, summary)
	}

	out, errOut, code = runIn(t, root, "check", "--strict", "--story", "S-004", "--record-issues")
	if code != 0 || !strings.Contains(out, "recorded doc.title outside S-004 in I-0001 (already recorded, count 1)\n") {
		t.Fatalf("second run: exit %d\n%s%s", code, out, errOut)
	}
	if again := read(); again != doc {
		t.Errorf("an identical run should leave the issue as it was:\n%s", again)
	}

	out, errOut, code = runIn(t, root, "check", "--strict", "--story", "S-003", "--record-issues", "--json")
	var res struct {
		Outside  int `json:"outside"`
		Recorded []struct {
			Rule, Issue, Path, Outcome string
			Count                      int
		} `json:"recorded"`
	}
	if err := json.Unmarshal([]byte(out), &res); err != nil || code != 0 {
		t.Fatalf("another story: exit %d %v\n%s%s", code, err, out, errOut)
	}
	if res.Outside != 2 || len(res.Recorded) != 2 {
		t.Fatalf("json should keep outside and list both rules: %+v", res)
	}
	got := res.Recorded[0]
	if got.Rule != "doc.title" || got.Issue != "I-0001" || got.Outcome != "bumped" || got.Count != 2 ||
		got.Path != "design/issues/I-0001-flai-check-finds-doc-title-outside-the-story-at-close-out.md" {
		t.Errorf("another story should bump the issue to 2: %+v", got)
	}
	doc = read()
	if !strings.Contains(doc, "count: 2\n") || !strings.Contains(doc, "Story: S-0003.\n") || strings.Count(doc, finding) != 2 {
		t.Errorf("another story should add its instance:\n%s", doc)
	}
	if names := issueFiles(t, root); len(names) != 3 {
		t.Errorf("one issue per rule and the summary, got %v", names)
	}
}

// overlapFixture copies the good fixture, whose S-004 is in progress, gives
// S-004 the touches s004 when it is not empty, and adds each story of stories
// in progress under E-001, with its touches, its narrative, and its row in
// the index, the in-progress limit raised to hold them: a board whose only
// findings a run scoped to S-004 notes are the wip.overlap ones.
func overlapFixture(t *testing.T, s004 string, stories map[string]string) string {
	t.Helper()
	root := t.TempDir()
	if err := os.CopyFS(root, os.DirFS("../internal/metrics/testdata/good")); err != nil {
		t.Fatal(err)
	}
	edit := func(rel, old, new string) {
		t.Helper()
		p := filepath.Join(root, rel)
		data, err := os.ReadFile(p)
		if err != nil || !strings.Contains(string(data), old) {
			t.Fatalf("%s has no %q: %v", rel, old, err)
		}
		if err := os.WriteFile(p, []byte(strings.Replace(string(data), old, new, 1)), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	edit("wip/kanban/board.md", "in-progress: 2\n", "in-progress: 5\n")
	if s004 != "" {
		edit("wip/kanban/stories/S-004-four.md", "tags: []\n", "tags: []\ntouches: ["+s004+"]\n")
	}
	narrative, err := os.ReadFile(filepath.Join(root, "wip/agents/S-004.md"))
	if err != nil {
		t.Fatal(err)
	}
	four, err := os.ReadFile(filepath.Join(root, "wip/kanban/stories/S-004-four.md"))
	if err != nil {
		t.Fatal(err)
	}
	if s004 != "" {
		four = []byte(strings.Replace(string(four), "touches: ["+s004+"]\n", "", 1))
	}
	for id, touches := range stories {
		story := strings.NewReplacer("S-004", id, "- T-003 T3\n", "", "tags: []\n", "tags: []\ntouches: ["+touches+"]\n").Replace(string(four))
		if err := os.WriteFile(filepath.Join(root, "wip/kanban/stories", id+"-four.md"), []byte(story), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, "wip/agents", id+".md"), []byte(strings.ReplaceAll(string(narrative), "S-004", id)), 0o644); err != nil {
			t.Fatal(err)
		}
		edit("wip/kanban/epics/E-001-epic.md", "- S-005 Five\n", "- S-005 Five\n- "+id+" Four\n")
		edit("wip/agents/index.md", "| [S-004](S-004.md) | Four | in-progress | bot | 2026-08-31T10:00:00Z |\n",
			"| [S-004](S-004.md) | Four | in-progress | bot | 2026-08-31T10:00:00Z |\n| ["+id+"]("+id+".md) | Four | in-progress | bot | 2026-08-31T10:00:00Z |\n")
	}
	return root
}

// I-0076, ADR-0115: two other stories in progress overlap; a close-out of a
// third neither notes the overlap nor records it in an issue.
func TestCheckRecordIssuesLeavesOutAnOverlapBetweenTwoOtherStories(t *testing.T) {
	t.Parallel()
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	root := overlapFixture(t, "", map[string]string{"S-006": "flai", "S-007": "flai/cmd"})
	git := gitScript{changed: "wip/kanban/epics/E-001-epic.md"}
	out, errOut, _ := runWithApp(t, &app{configPath: configOf(t), cwd: root, runner: git}, "check")
	if !strings.Contains(out, "warning: wip.overlap: S-006 touches flai, which S-007 (in progress) also touches as flai/cmd\n") {
		t.Fatalf("unscoped, the run should report the overlap of S-006 and S-007:\n%s%s", out, errOut)
	}
	out, errOut, code := runWithApp(t, &app{configPath: configOf(t), cwd: root, runner: git}, "check", "--strict", "--story", "S-004", "--record-issues", "--json")
	var res struct {
		Outside  int `json:"outside"`
		Findings []struct {
			Rule string `json:"rule"`
		} `json:"findings"`
		Recorded []json.RawMessage `json:"recorded"`
	}
	if err := json.Unmarshal([]byte(out), &res); err != nil || code != 0 {
		t.Fatalf("exit %d %v\n%s%s", code, err, out, errOut)
	}
	if strings.Contains(out, "wip.overlap") || res.Outside != 0 || len(res.Recorded) != 0 {
		t.Errorf("scoped to S-004, the overlap should be neither noted nor recorded: %s", out)
	}
	if names := issueFiles(t, root); names != nil {
		t.Errorf("no issue should be opened or bumped, got %v", names)
	}
}

// I-0566, ADR-0424: another story in progress uses a field its own branch
// adds, which this flai does not know. Unscoped, the run says so and passes;
// this story's close-out neither notes it nor records it in an issue. A field
// no branch adds is an error unscoped, and a note the close-out records.
func TestCheckPassesOverAFieldAnotherStorysBranchAdds(t *testing.T) {
	t.Parallel()
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	root := overlapFixture(t, "", map[string]string{"S-006": "flai"})
	for rel, change := range map[string][2]string{
		"system-flow.yaml":                 {"  wip: wip\n", "  wip: wip\nprojects:\n  - name: flai\n    path: flai\n    kind: go\n"},
		"wip/kanban/stories/S-006-four.md": {"tags: []\n", "tags: []\ncolour: blue\n"},
	} {
		p := filepath.Join(root, rel)
		data, err := os.ReadFile(p)
		if err != nil || !strings.Contains(string(data), change[0]) {
			t.Fatalf("%s has no %q: %v", rel, change[0], err)
		}
		if err := os.WriteFile(p, []byte(strings.Replace(string(data), change[0], change[1], 1)), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.MkdirAll(filepath.Join(root, "flai"), 0o755); err != nil {
		t.Fatal(err)
	}
	const fields = ":flai/internal/workitem/front-matter-fields.txt"
	git := func(branch string) gitScript {
		return gitScript{changed: "wip/kanban/epics/E-001-epic.md", more: map[string]string{
			"show HEAD" + fields: "item: id title",
			"for-each-ref --format=%(refname) refs/heads/story/S-006": "refs/heads/story/S-006",
			"show refs/heads/story/S-006" + fields:                    branch,
		}}
	}
	check := func(branch string, args ...string) (string, int) {
		out, errOut, code := runWithApp(t, &app{configPath: configOf(t), cwd: root, runner: git(branch)}, append([]string{"check"}, args...)...)
		return out + errOut, code
	}

	const knows, lacks = "item: colour id title", "item: id title"
	if out, code := check(knows); code != 0 || !strings.Contains(out, `warning: item.unknown-field: field "colour" is not one this flai knows, and the flai of story/S-006 knows it`) || !strings.Contains(out, "that --strict passes over") {
		t.Errorf("unscoped: exit %d, want 0 and the advisory finding:\n%s", code, out)
	}
	if out, code := check(knows, "--strict", "--story", "S-004", "--record-issues"); code != 0 || strings.Contains(out, "item.unknown-field") {
		t.Errorf("scoped to S-004: exit %d, want 0 and the finding left out:\n%s", code, out)
	}
	if names := issueFiles(t, root); names != nil {
		t.Errorf("no issue should be opened, got %v", names)
	}
	if out, code := check(lacks); code == 0 || !strings.Contains(out, `error: item.unknown-field: field "colour" is not one this flai knows: a newer flai wrote it, or it is misspelled`) {
		t.Errorf("unscoped, a field no branch adds: exit %d, want an error:\n%s", code, out)
	}
	if out, code := check(lacks, "--strict", "--story", "S-004", "--record-issues"); code != 0 || !strings.Contains(out, "recorded item.unknown-field outside S-004") {
		t.Errorf("scoped to S-004, a field no branch adds: exit %d, want a note, recorded:\n%s", code, out)
	}
}

// ADR-0115: an overlap that names the closing story is printed as a note
// outside it, and is not recorded in an issue.
func TestCheckRecordIssuesNotesButDoesNotRecordTheStorysOwnOverlap(t *testing.T) {
	t.Parallel()
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	root := overlapFixture(t, "flai", map[string]string{"S-006": "flai/cmd"})
	out, errOut, code := runWithApp(t, &app{configPath: configOf(t), cwd: root, runner: gitScript{changed: "wip/kanban/epics/E-001-epic.md"}}, "check", "--strict", "--story", "S-004", "--record-issues")
	if code != 0 {
		t.Fatalf("a note should not fail --strict: exit %d\n%s%s", code, out, errOut)
	}
	if !strings.Contains(out, "warning: wip.overlap: S-004 touches flai, which S-006 (in progress) also touches as flai/cmd (outside S-004)\n") {
		t.Errorf("the overlap should be a note outside S-004:\n%s", out)
	}
	if strings.Contains(out, "recorded ") {
		t.Errorf("the overlap should not be recorded:\n%s", out)
	}
	if names := issueFiles(t, root); names != nil {
		t.Errorf("no issue should be opened, got %v", names)
	}
}

// I-0078, ADR-0122: another story, cancelled from backlog, waits to be
// archived; a close-out of S-004 neither notes its item.archive nor records
// it in an issue, while the unscoped check still warns on it.
func TestCheckRecordIssuesLeavesOutAnItemArchiveOutsideTheStory(t *testing.T) {
	t.Parallel()
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	root := overlapFixture(t, "", nil)
	story := "---\nid: S-006\ntype: story\nnature: feature\ntitle: Six\nstatus: cancelled\nparent: E-001\nowner: agent\n" +
		"created: 2026-08-25T09:00:00Z\nupdated: 2026-08-26T10:00:00Z\ntransitions:\n  - to: cancelled\n    at: 2026-08-26T10:00:00Z\n    by: alex\ntags: []\n" +
		"---\n\n# S-006 Six\n\n## Goal\ng\n\n## Acceptance criteria\n- [ ] works\n\n## Tasks\n\n## Notes\n"
	if err := os.WriteFile(filepath.Join(root, "wip/kanban/stories/S-006-six.md"), []byte(story), 0o644); err != nil {
		t.Fatal(err)
	}
	epic := filepath.Join(root, "wip/kanban/epics/E-001-epic.md")
	data, err := os.ReadFile(epic)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(epic, []byte(strings.Replace(string(data), "- S-005 Five\n", "- S-005 Five\n- S-006 Six\n", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	git := gitScript{changed: "wip/kanban/epics/E-001-epic.md"}
	out, errOut, _ := runWithApp(t, &app{configPath: configOf(t), cwd: root, runner: git}, "check")
	if !strings.Contains(out, "warning: item.archive: S-006 is cancelled; run flai archive\n") {
		t.Fatalf("unscoped, the run should report S-006's item.archive:\n%s%s", out, errOut)
	}
	out, errOut, code := runWithApp(t, &app{configPath: configOf(t), cwd: root, runner: git}, "check", "--strict", "--story", "S-004", "--record-issues", "--json")
	var res struct {
		Outside  int               `json:"outside"`
		Recorded []json.RawMessage `json:"recorded"`
	}
	if err := json.Unmarshal([]byte(out), &res); err != nil || code != 0 {
		t.Fatalf("exit %d %v\n%s%s", code, err, out, errOut)
	}
	if strings.Contains(out, "item.archive") || res.Outside != 0 || len(res.Recorded) != 0 {
		t.Errorf("scoped to S-004, the item.archive should be neither noted nor recorded: %s", out)
	}
	if names := issueFiles(t, root); names != nil {
		t.Errorf("no issue should be opened or bumped, got %v", names)
	}
}

// I-0123, ADR-0133: in progress is over its limit on the main checkout's
// board, as at S-0321's and S-0339's close-outs; a close-out of S-004 neither
// notes the board.wip-limit nor records it in an issue, while the unscoped
// check still warns on it and fails --strict.
func TestCheckRecordIssuesLeavesOutABoardWIPLimitOutsideTheStory(t *testing.T) {
	t.Parallel()
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	root := overlapFixture(t, "", map[string]string{"S-006": "docs", "S-007": "template"})
	board := filepath.Join(root, "wip/kanban/board.md")
	data, err := os.ReadFile(board)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(board, []byte(strings.Replace(string(data), "in-progress: 5\n", "in-progress: 2\n", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	git := gitScript{changed: "wip/kanban/epics/E-001-epic.md"}
	out, errOut, code := runWithApp(t, &app{configPath: configOf(t), cwd: root, runner: git}, "check", "--strict")
	if code == 0 || !strings.Contains(out, "warning: board.wip-limit: 3 stories in in-progress, limit 2\n") {
		t.Fatalf("unscoped, the run should warn on the board's in-progress limit and fail --strict: exit %d\n%s%s", code, out, errOut)
	}
	out, errOut, code = runWithApp(t, &app{configPath: configOf(t), cwd: root, runner: git}, "check", "--strict", "--story", "S-004", "--record-issues", "--json")
	var res struct {
		Outside  int               `json:"outside"`
		Recorded []json.RawMessage `json:"recorded"`
	}
	if err := json.Unmarshal([]byte(out), &res); err != nil || code != 0 {
		t.Fatalf("exit %d %v\n%s%s", code, err, out, errOut)
	}
	if strings.Contains(out, "board.wip-limit") || res.Outside != 0 || len(res.Recorded) != 0 {
		t.Errorf("scoped to S-004, the board.wip-limit should be neither noted nor recorded: %s", out)
	}
	if names := issueFiles(t, root); names != nil {
		t.Errorf("no issue should be opened or bumped, got %v", names)
	}
}

// I-0134, ADR-0136: an open issue that no open story links has waited past
// issues.story_after, as I-0052 had at S-0343's, S-0289's, S-0342's, and
// S-0361's close-outs; a close-out of S-004, which did not touch it, neither
// notes the issues.no-story nor records it in an issue, while the unscoped
// check still warns on it and fails --strict.
func TestCheckRecordIssuesLeavesOutAnIssuesNoStoryOutsideTheStory(t *testing.T) {
	t.Parallel()
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	root := overlapFixture(t, "", nil)
	dir := filepath.Join(root, "design", "issues")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	issue := "---\nid: I-0052\ntitle: Waits for a story\nclass: defect\nstatus: open\ncount: 1\nfirst_reported: 2026-08-01T12:00:00Z\n" +
		"last_reported: 2026-08-01T12:00:00Z\nupdated: 2026-08-01T12:00:00Z\n---\n\n# I-0052 Waits for a story\n"
	if err := os.WriteFile(filepath.Join(dir, "I-0052-waits-for-a-story.md"), []byte(issue), 0o644); err != nil {
		t.Fatal(err)
	}
	parsed, err := issues.Parse(issue)
	if err != nil {
		t.Fatal(err)
	}
	parsed.Path = filepath.Join(dir, "I-0052-waits-for-a-story.md")
	// as flai issue summary writes it, so that issues.summary does not report it
	summary := issues.Summary([]*issues.Issue{parsed}, time.Date(2026, 8, 1, 12, 0, 0, 0, time.UTC))
	if err := os.WriteFile(filepath.Join(dir, "summary.md"), []byte(summary), 0o644); err != nil {
		t.Fatal(err)
	}
	git := gitScript{changed: "wip/kanban/epics/E-001-epic.md"}
	out, errOut, code := runWithApp(t, &app{configPath: configOf(t), cwd: root, runner: git}, "check", "--strict")
	if code == 0 || !strings.Contains(out, "warning: issues.no-story: I-0052 has been open since 2026-08-01 with no open story linking it") {
		t.Fatalf("unscoped, the run should warn on I-0052 with no story and fail --strict: exit %d\n%s%s", code, out, errOut)
	}
	out, errOut, code = runWithApp(t, &app{configPath: configOf(t), cwd: root, runner: git}, "check", "--strict", "--story", "S-004", "--record-issues", "--json")
	var res struct {
		Outside  int               `json:"outside"`
		Recorded []json.RawMessage `json:"recorded"`
	}
	if err := json.Unmarshal([]byte(out), &res); err != nil || code != 0 {
		t.Fatalf("exit %d %v\n%s%s", code, err, out, errOut)
	}
	if strings.Contains(out, "issues.no-story") || res.Outside != 0 || len(res.Recorded) != 0 {
		t.Errorf("scoped to S-004, the issues.no-story should be neither noted nor recorded: %s", out)
	}
	if names := issueFiles(t, root); !slices.Equal(names, []string{"I-0052-waits-for-a-story.md", "summary.md"}) {
		t.Errorf("no issue should be opened, got %v", names)
	}
	data, err := os.ReadFile(filepath.Join(dir, "I-0052-waits-for-a-story.md"))
	if err != nil || string(data) != issue {
		t.Errorf("I-0052 should be left as it was: %v\n%s", err, data)
	}
	if data, err := os.ReadFile(filepath.Join(dir, "summary.md")); err != nil || string(data) != summary {
		t.Errorf("summary.md should be left as it was: %v\n%s", err, data)
	}
}

// I-0135, ADR-0137: an open thread is anchored on an archived story, as
// TH-0389 was on S-0338 at S-0343's, S-0289's, and S-0342's close-outs; a
// close-out of S-004, which did not touch it, neither notes the
// threads.archived nor records it in an issue, while the unscoped check still
// warns on it and fails --strict.
func TestCheckRecordIssuesLeavesOutAThreadsArchivedOutsideTheStory(t *testing.T) {
	t.Parallel()
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	root := overlapFixture(t, "", nil)
	thread := "---\nid: TH-0389\ntitle: Waits for the operator\nanchor:\n  path: wip/kanban/stories/S-003-three.md\n  item: S-003\n" +
		"status: open\nparticipants: [orchestrator]\ncreated: 2026-08-30T09:00:00Z\nupdated: 2026-08-30T09:00:00Z\n---\n\n" +
		"# TH-0389 Waits for the operator\n\nOn S-003 (wip/kanban/stories/S-003-three.md).\n\n## Entries\n\n### 2026-08-30T09:00:00Z orchestrator\nOver to the operator.\n"
	path := filepath.Join(root, "wip", "threads", "TH-0389-waits-for-the-operator.md")
	if err := os.WriteFile(path, []byte(thread), 0o644); err != nil {
		t.Fatal(err)
	}
	git := gitScript{changed: "wip/kanban/epics/E-001-epic.md"}
	out, errOut, code := runWithApp(t, &app{configPath: configOf(t), cwd: root, runner: git}, "check", "--strict")
	if code == 0 || !strings.Contains(out, "warning: threads.archived: TH-0389 is open but S-003 is archived; resolve it with flai thread resolve TH-0389") {
		t.Fatalf("unscoped, the run should warn on TH-0389 open on the archived S-003 and fail --strict: exit %d\n%s%s", code, out, errOut)
	}
	out, errOut, code = runWithApp(t, &app{configPath: configOf(t), cwd: root, runner: git}, "check", "--strict", "--story", "S-004", "--record-issues", "--json")
	var res struct {
		Outside  int               `json:"outside"`
		Recorded []json.RawMessage `json:"recorded"`
	}
	if err := json.Unmarshal([]byte(out), &res); err != nil || code != 0 {
		t.Fatalf("exit %d %v\n%s%s", code, err, out, errOut)
	}
	if strings.Contains(out, "threads.archived") || res.Outside != 0 || len(res.Recorded) != 0 {
		t.Errorf("scoped to S-004, the threads.archived should be neither noted nor recorded: %s", out)
	}
	if names := issueFiles(t, root); len(names) != 0 {
		t.Errorf("no issue should be opened, got %v", names)
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != thread {
		t.Errorf("TH-0389 should be left as it was: %v\n%s", err, data)
	}
}

// ADR-0433 § 11: a decision of the delegate's that breaks a summary rule is
// printed and passes --strict. With --story and --record-issues the one on the
// story's thread is kept, another story's is left out, and no issue is written
// for either.
func TestCheckRecordIssuesRecordsNoDecisionSummary(t *testing.T) {
	t.Parallel()
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	root := overlapFixture(t, "", nil)
	for id, story := range map[string]string{"TH-0389": "S-004", "TH-0390": "S-003"} {
		thread := "---\nid: " + id + "\ntitle: Which\nanchor:\n  path: wip/kanban/stories/x.md\n  item: " + story +
			"\nstatus: resolved\nparticipants: [a, delegate]\ncreated: 2026-08-30T09:00:00Z\nupdated: 2026-08-30T09:00:00Z\n---\n\n" +
			"# " + id + " Which\n\n## Entries\n\n### 2026-08-30T09:00:00Z delegate (decision)\nVerdict: As S-001 says.\n"
		if err := os.WriteFile(filepath.Join(root, "wip", "threads", id+"-which.md"), []byte(thread), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	git := gitScript{changed: "wip/kanban/epics/E-001-epic.md"}
	out, errOut, code := runWithApp(t, &app{configPath: configOf(t), cwd: root, runner: git}, "check", "--strict")
	if code != 0 || strings.Count(out, "warning: threads.decision-summary: ") != 2 {
		t.Errorf("unscoped, both should be printed and pass --strict: exit %d\n%s%s", code, out, errOut)
	}
	out, errOut, code = runWithApp(t, &app{configPath: configOf(t), cwd: root, runner: git}, "check", "--strict", "--story", "S-004", "--record-issues")
	if code != 0 || !strings.Contains(out, "threads.decision-summary: TH-0389") || strings.Contains(out, "TH-0390") {
		t.Errorf("scoped to S-004, its own thread's alone should be printed: exit %d\n%s%s", code, out, errOut)
	}
	if names := issueFiles(t, root); len(names) != 0 {
		t.Errorf("no issue should be opened, got %v", names)
	}
}

// I-0235, ADR-0256: S-0549 was in progress with no narrative at the
// close-outs of S-0548, S-0547, S-0550, S-0546, and S-0551; a close-out of
// S-004, with S-006 in progress and no narrative, neither notes the
// narrative.missing nor records it in an issue, while the unscoped check
// still fails on it.
func TestCheckRecordIssuesLeavesOutANarrativeMissingOutsideTheStory(t *testing.T) {
	t.Parallel()
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	root := overlapFixture(t, "", map[string]string{"S-006": "docs"})
	if err := os.Remove(filepath.Join(root, "wip", "agents", "S-006.md")); err != nil {
		t.Fatal(err)
	}
	// With no narrative, S-006 is in no index row, as S-0549 was in none.
	index := filepath.Join(root, "wip", "agents", "index.md")
	data, err := os.ReadFile(index)
	if err != nil {
		t.Fatal(err)
	}
	var rows []string
	for line := range strings.SplitSeq(string(data), "\n") {
		if !strings.Contains(line, "[S-006]") {
			rows = append(rows, line)
		}
	}
	if err := os.WriteFile(index, []byte(strings.Join(rows, "\n")), 0o644); err != nil {
		t.Fatal(err)
	}
	git := gitScript{changed: "wip/kanban/epics/E-001-epic.md"}
	out, errOut, code := runWithApp(t, &app{configPath: configOf(t), cwd: root, runner: git}, "check")
	if code == 0 || !strings.Contains(out, "error: narrative.missing: S-006 is in-progress but has no narrative; run flai stream open S-006") {
		t.Fatalf("unscoped, the run should fail on S-006's narrative.missing: exit %d\n%s%s", code, out, errOut)
	}
	out, errOut, code = runWithApp(t, &app{configPath: configOf(t), cwd: root, runner: git}, "check", "--strict", "--story", "S-004", "--record-issues", "--json")
	var res struct {
		Outside  int               `json:"outside"`
		Recorded []json.RawMessage `json:"recorded"`
	}
	if err := json.Unmarshal([]byte(out), &res); err != nil || code != 0 {
		t.Fatalf("exit %d %v\n%s%s", code, err, out, errOut)
	}
	if strings.Contains(out, "narrative.missing") || res.Outside != 0 || len(res.Recorded) != 0 {
		t.Errorf("scoped to S-004, the narrative.missing should be neither noted nor recorded: %s", out)
	}
	if names := issueFiles(t, root); len(names) != 0 {
		t.Errorf("no issue should be opened, got %v", names)
	}
}

// I-0354, ADR-0296: the archived S-003 was cancelled with a blocked interval
// left open; a close-out of S-004, which did not touch it, neither notes the
// item.blocked-closed nor records it in an issue, while the unscoped check
// still warns on it and fails --strict.
func TestCheckRecordIssuesLeavesOutBlockedClosedOutsideTheStory(t *testing.T) {
	t.Parallel()
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	root := overlapFixture(t, "", nil)
	path := filepath.Join(root, "wip", "archive", "kanban", "stories", "S-003-three.md")
	data, err := os.ReadFile(path)
	if err != nil || !strings.Contains(string(data), "tags: []\n") {
		t.Fatalf("S-003 has no tags line: %v", err)
	}
	three := strings.Replace(string(data), "tags: []\n", "blocked:\n  - from: 2026-08-20T10:00:00Z\n    reason: pause for urgent fix\ntags: []\n", 1)
	if err := os.WriteFile(path, []byte(three), 0o644); err != nil {
		t.Fatal(err)
	}
	git := gitScript{changed: "wip/kanban/epics/E-001-epic.md"}
	out, errOut, code := runWithApp(t, &app{configPath: configOf(t), cwd: root, runner: git}, "check", "--strict")
	if code == 0 || !strings.Contains(out, "warning: item.blocked-closed: cancelled item still has an open blocked interval; close it at the item's close with flai unblock S-003") {
		t.Fatalf("unscoped, the run should warn on S-003's open blocked interval and fail --strict: exit %d\n%s%s", code, out, errOut)
	}
	out, errOut, code = runWithApp(t, &app{configPath: configOf(t), cwd: root, runner: git}, "check", "--strict", "--story", "S-004", "--record-issues", "--json")
	var res struct {
		Outside  int               `json:"outside"`
		Recorded []json.RawMessage `json:"recorded"`
	}
	if err := json.Unmarshal([]byte(out), &res); err != nil || code != 0 {
		t.Fatalf("exit %d %v\n%s%s", code, err, out, errOut)
	}
	if strings.Contains(out, "item.blocked-closed") || res.Outside != 0 || len(res.Recorded) != 0 {
		t.Errorf("scoped to S-004, the item.blocked-closed should be neither noted nor recorded: %s", out)
	}
	if names := issueFiles(t, root); len(names) != 0 {
		t.Errorf("no issue should be opened, got %v", names)
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != three {
		t.Errorf("S-003 should be left as it was: %v\n%s", err, data)
	}
}

// I-0371, ADR-0299: a test left the branch story/S-002 of the archived S-002
// in the main repository; a close-out of S-004, which did not touch it,
// neither notes the story.unaccepted nor records it in an issue, while the
// unscoped check still warns on it and fails --strict.
func TestCheckRecordIssuesLeavesOutAStoryUnacceptedOutsideTheStory(t *testing.T) {
	t.Parallel()
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	root := overlapFixture(t, "", nil)
	refs := filepath.Join(root, ".git", "refs", "heads", "story")
	if err := os.MkdirAll(refs, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(refs, "S-002"), []byte("0123456789abcdef0123456789abcdef01234567\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	git := gitScript{changed: "wip/kanban/epics/E-001-epic.md"}
	out, errOut, code := runWithApp(t, &app{configPath: configOf(t), cwd: root, runner: git}, "check", "--strict")
	if code == 0 || !strings.Contains(out, "warning: story.unaccepted: S-002 is done but its branch story/S-002 was never merged; merge or delete it\n") {
		t.Fatalf("unscoped, the run should warn on S-002's unmerged branch and fail --strict: exit %d\n%s%s", code, out, errOut)
	}
	out, errOut, code = runWithApp(t, &app{configPath: configOf(t), cwd: root, runner: git}, "check", "--strict", "--story", "S-004", "--record-issues", "--json")
	var res struct {
		Outside  int               `json:"outside"`
		Recorded []json.RawMessage `json:"recorded"`
	}
	if err := json.Unmarshal([]byte(out), &res); err != nil || code != 0 {
		t.Fatalf("exit %d %v\n%s%s", code, err, out, errOut)
	}
	if strings.Contains(out, "story.unaccepted") || res.Outside != 0 || len(res.Recorded) != 0 {
		t.Errorf("scoped to S-004, the story.unaccepted should be neither noted nor recorded: %s", out)
	}
	if names := issueFiles(t, root); len(names) != 0 {
		t.Errorf("no issue should be opened, got %v", names)
	}
	if _, err := os.Stat(filepath.Join(refs, "S-002")); err != nil {
		t.Errorf("the branch story/S-002 should be left as it was: %v", err)
	}
}

// I-0161, ADR-0171: a close-out on a host or in a worktree that cannot read
// a component's props, here a PATH without node, neither notes nor records
// the components.examples note for examples the story did not change, while
// the unscoped check still reports it. When the story changes an examples
// file, the note is inside it and still not recorded. (A sub-project whose
// svelte is not installed gets the same note on its folder; the check
// package's scope tests cover it, as node cannot be faked here.)
func TestCheckRecordIssuesLeavesOutAnUncheckedExamplesNoteOutsideTheStory(t *testing.T) {
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	t.Setenv("PATH", t.TempDir())
	root := overlapFixture(t, "", nil)
	const examples = "design/components/web/src/lib/Card.examples.json"
	manifest := filepath.Join(root, "system-flow.yaml")
	data, err := os.ReadFile(manifest)
	if err != nil {
		t.Fatal(err)
	}
	write := func(path, content string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(manifest, string(data)+"projects:\n  - name: web\n    path: web\n    kind: sveltekit\n")
	write(filepath.Join(root, "web", "src", "lib", "Card.svelte"), "")
	write(filepath.Join(root, filepath.FromSlash(examples)), `{"examples": [{"name": "A", "props": {}}]}`)
	const note = "warning: components.examples: the props of the examples under design/components are not checked against their components': flai reads a component's props with node, which is not on PATH"
	git := gitScript{changed: "wip/kanban/epics/E-001-epic.md"}
	out, errOut, code := runWithApp(t, &app{configPath: configOf(t), cwd: root, runner: git}, "check")
	if code != 0 || !strings.Contains(out, note) {
		t.Fatalf("unscoped, the run should note the examples left unchecked: exit %d\n%s%s", code, out, errOut)
	}
	var res struct {
		Findings []struct {
			Rule    string `json:"rule"`
			Outside bool   `json:"outside"`
		} `json:"findings"`
		Outside  int               `json:"outside"`
		Recorded []json.RawMessage `json:"recorded"`
	}
	out, errOut, code = runWithApp(t, &app{configPath: configOf(t), cwd: root, runner: git}, "check", "--strict", "--story", "S-004", "--record-issues", "--json")
	if err := json.Unmarshal([]byte(out), &res); err != nil || code != 0 {
		t.Fatalf("exit %d %v\n%s%s", code, err, out, errOut)
	}
	if strings.Contains(out, "components.examples") || res.Outside != 0 || len(res.Recorded) != 0 {
		t.Errorf("scoped to S-004, which changes no examples, the note should be neither noted nor recorded: %s", out)
	}
	if names := issueFiles(t, root); len(names) != 0 {
		t.Errorf("no issue should be opened, got %v", names)
	}

	// Here the story leaves E-001 alone, so its epic.lags-stories is outside
	// it and recorded; the note is not.
	var own struct {
		Findings []struct {
			Rule    string `json:"rule"`
			Outside bool   `json:"outside"`
		} `json:"findings"`
		Recorded []struct {
			Rule string `json:"rule"`
		} `json:"recorded"`
	}
	out, errOut, code = runWithApp(t, &app{configPath: configOf(t), cwd: root, runner: gitScript{changed: examples}}, "check", "--strict", "--story", "S-004", "--record-issues", "--json")
	if err := json.Unmarshal([]byte(out), &own); err != nil || code != 0 {
		t.Fatalf("exit %d %v\n%s%s", code, err, out, errOut)
	}
	inside := 0
	for _, f := range own.Findings {
		if f.Rule == "components.examples" && !f.Outside {
			inside++
		}
	}
	recorded := 0
	for _, r := range own.Recorded {
		if r.Rule == "components.examples" {
			recorded++
		}
	}
	if inside != 1 || recorded != 0 {
		t.Errorf("scoped to S-004, which changes %s, the note should be inside it and not recorded: %s", examples, out)
	}
}

// I-0096, ADR-0123: another story in progress leaves a code span ending in a
// space in its narrative, as S-0229 did; a close-out of S-004 neither notes
// its markdown.MD038 nor records it in an issue, while the unscoped check
// still warns on it.
func TestCheckRecordIssuesLeavesOutAMarkdownFindingOnAnotherOpenStorysNarrative(t *testing.T) {
	t.Parallel()
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	root := overlapFixture(t, "", map[string]string{"S-006": "docs"})
	if err := os.WriteFile(filepath.Join(root, ".markdownlint.yaml"), []byte("default: true\nMD022:\n  lines_below: 0\nMD024:\n  siblings_only: true\nMD025:\n  front_matter_title: \"\"\nMD041: false\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	narrative := filepath.Join(root, "wip/agents/S-006.md")
	data, err := os.ReadFile(narrative)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(narrative, append(data, "\nThe `rule: ` field.\n"...), 0o644); err != nil {
		t.Fatal(err)
	}
	git := gitScript{changed: "wip/kanban/epics/E-001-epic.md"}
	out, errOut, _ := runWithApp(t, &app{configPath: configOf(t), cwd: root, runner: git}, "check")
	if !strings.Contains(out, "wip/agents/S-006.md:29: warning: markdown.MD038: ") {
		t.Fatalf("unscoped, the run should report the MD038 on S-006's narrative:\n%s%s", out, errOut)
	}
	out, errOut, code := runWithApp(t, &app{configPath: configOf(t), cwd: root, runner: git}, "check", "--strict", "--story", "S-004", "--record-issues", "--json")
	var res struct {
		Outside  int               `json:"outside"`
		Recorded []json.RawMessage `json:"recorded"`
	}
	if err := json.Unmarshal([]byte(out), &res); err != nil || code != 0 {
		t.Fatalf("exit %d %v\n%s%s", code, err, out, errOut)
	}
	if strings.Contains(out, "markdown.MD038") || res.Outside != 0 || len(res.Recorded) != 0 {
		t.Errorf("scoped to S-004, the MD038 should be neither noted nor recorded: %s", out)
	}
	if names := issueFiles(t, root); names != nil {
		t.Errorf("no issue should be opened or bumped, got %v", names)
	}
}

// I-0109, ADR-0125: another story just started, its narrative's Current
// state and Next steps still the template's placeholders, as S-0265's were;
// a close-out of S-004 neither notes its narrative.state nor records it in an
// issue, while the unscoped check still warns on it.
func TestCheckRecordIssuesLeavesOutNarrativeStateOnAnotherOpenStorysNarrative(t *testing.T) {
	t.Parallel()
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	root := overlapFixture(t, "", map[string]string{"S-006": "docs"})
	narrative := filepath.Join(root, "wip/agents/S-006.md")
	data, err := os.ReadFile(narrative)
	if err != nil {
		t.Fatal(err)
	}
	unwritten := strings.Replace(string(data), "## Current state\ns\n\n## Next steps\n1. n\n", "## Current state\n\n## Next steps\n1.\n", 1)
	if unwritten == string(data) {
		t.Fatalf("S-006's narrative has no Current state and Next steps to unwrite:\n%s", data)
	}
	if err := os.WriteFile(narrative, []byte(unwritten), 0o644); err != nil {
		t.Fatal(err)
	}
	git := gitScript{changed: "wip/kanban/epics/E-001-epic.md"}
	out, errOut, _ := runWithApp(t, &app{configPath: configOf(t), cwd: root, runner: git}, "check")
	if !strings.Contains(out, "wip/agents/S-006.md:14: warning: narrative.state: ") {
		t.Fatalf("unscoped, the run should report the narrative.state on S-006's narrative:\n%s%s", out, errOut)
	}
	out, errOut, code := runWithApp(t, &app{configPath: configOf(t), cwd: root, runner: git}, "check", "--strict", "--story", "S-004", "--record-issues", "--json")
	var res struct {
		Outside  int               `json:"outside"`
		Recorded []json.RawMessage `json:"recorded"`
	}
	if err := json.Unmarshal([]byte(out), &res); err != nil || code != 0 {
		t.Fatalf("exit %d %v\n%s%s", code, err, out, errOut)
	}
	if strings.Contains(out, "narrative.state") || res.Outside != 0 || len(res.Recorded) != 0 {
		t.Errorf("scoped to S-004, the narrative.state should be neither noted nor recorded: %s", out)
	}
	if names := issueFiles(t, root); names != nil {
		t.Errorf("no issue should be opened or bumped, got %v", names)
	}
}

// S-1107: a finding outside the story whose message quotes a bare URL, a
// pattern with loose asterisks, and a backtick is recorded, once, in an issue
// the project's markdown lint passes, so it does not stop the close-out.
func TestCheckRecordsAFindingWhoseWordsTheLintWouldReject(t *testing.T) {
	t.Parallel()
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	root := scopeFixture(t)
	if err := os.WriteFile(filepath.Join(root, ".markdownlint.yaml"), []byte(issueLintConfig), 0o644); err != nil {
		t.Fatal(err)
	}
	adr := filepath.Join(root, "design", "adrs", "0001-odd.md")
	if err := os.MkdirAll(filepath.Dir(adr), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(adr, []byte("---\nid: ADR-0001\ntitle: Odd\nstatus: \"see https://example.com, only .markdownlint.* and .markdownlint.* `here\"\ndate: 2026-09-01\nsupersedes: []\nsuperseded_by: []\n---\n\n# ADR-0001 Odd\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for i, want := range []string{"(opened)", "(already recorded, count 1)"} {
		out, errOut, code := runIn(t, root, "check", "--story", "S-004", "--record-issues")
		if !strings.Contains(out, "recorded adr.status outside S-004 in I-") || !strings.Contains(out, want) || strings.Contains(errOut, "markdown lint") {
			t.Fatalf("run %d: exit %d, want adr.status recorded %s\n%s%s", i+1, code, want, out, errOut)
		}
	}
	files, err := filepath.Glob(filepath.Join(root, "design", "issues", "*-adr-status-*.md"))
	if err != nil || len(files) != 1 {
		t.Fatalf("one issue for adr.status: %v %v", files, err)
	}
	data, err := os.ReadFile(files[0])
	if err != nil || !strings.Contains(string(data), "https://example.com") || strings.Contains(string(data), "`here") {
		t.Errorf("the issue should hold the finding's words, its backtick a quote: %v\n%s", err, data)
	}
	if err := mdlint.Guard(root, files[0], "", string(data)); err != nil {
		t.Errorf("the issue recorded brings a finding of its own: %v", err)
	}
}

// S-0227, S-1107: a finding is written in one code span, a code span it
// quotes without backticks, so the issue it is recorded in passes the
// markdown lint (MD038).
func TestFindingTextLeavesNoCodeSpanOpen(t *testing.T) {
	t.Parallel()
	got := findingText("MD038/no-space-in-code Spaces inside code span elements\n  [Context: \"`rule: `\"]")
	want := "`MD038/no-space-in-code Spaces inside code span elements [Context: \"'rule: '\"]`"
	if got != want {
		t.Errorf("findingText = %q, want %q", got, want)
	}
}

// S-0249: --record-issues needs --story, and a run with nothing outside the
// story writes nothing under design/issues.
func TestCheckRecordIssuesNeedsStoryAndWritesOnlyWhatIsOutside(t *testing.T) {
	t.Parallel()
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	root := scopeFixture(t)
	out, errOut, code := runIn(t, root, "check", "--strict", "--record-issues")
	if code == 0 || !strings.Contains(errOut, "--record-issues records the findings outside a story: give --story S-nnnn") || strings.Contains(out, "items checked") {
		t.Errorf("without --story it should be refused before checking: %d\n%s%s", code, out, errOut)
	}

	// Without S-002's branch, the only finding is the epic, which the story's
	// branch changes here, so nothing is outside.
	root = t.TempDir()
	if err := os.CopyFS(root, os.DirFS("../internal/metrics/testdata/good")); err != nil {
		t.Fatal(err)
	}
	out, errOut, code = runWithApp(t, &app{configPath: configOf(t), cwd: root, runner: gitScript{changed: "wip/kanban/epics/E-001-epic.md"}}, "check", "--strict", "--story", "S-004", "--record-issues", "--json")
	var res struct {
		Outside  int               `json:"outside"`
		Findings []json.RawMessage `json:"findings"`
		Recorded []json.RawMessage `json:"recorded"`
	}
	if err := json.Unmarshal([]byte(out), &res); err != nil || code != 0 {
		t.Fatalf("exit %d %v\n%s%s", code, err, out, errOut)
	}
	if res.Outside != 0 || len(res.Findings) == 0 || res.Recorded == nil || len(res.Recorded) != 0 {
		t.Errorf("want findings, none outside, and an empty recorded: %s", out)
	}
	if names := issueFiles(t, root); names != nil {
		t.Errorf("nothing outside should write nothing under design/issues, got %v", names)
	}
}

// Run in a story's worktree, a finding on wip/, which lives in the main
// checkout, is recorded under the path the project names it by, not with ../.
func TestProjectPathNamesWipFromTheMainCheckout(t *testing.T) {
	t.Parallel()
	main := filepath.Join(t.TempDir(), "proj")
	wt := filepath.Join(main, ".flai-cache", "worktrees", "S-0004")
	repo := &workitem.Repo{Root: wt, MainRoot: main}
	for _, c := range []struct{ in, want string }{
		{filepath.Join("..", "..", "..", "wip", "kanban", "board.md"), "wip/kanban/board.md"},
		{filepath.Join("design", "issues", "summary.md"), "design/issues/summary.md"},
		{filepath.Join(main, "wip", "agents", "S-0004.md"), "wip/agents/S-0004.md"},
	} {
		if got := projectPath(repo, c.in); got != c.want {
			t.Errorf("projectPath(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

// S-0550: flai check --fix rewrites a design/issues/summary.md that differs
// from its issue files, prints what it rewrote before what remains, and
// checks again, so the run passes; with nothing to fix it says so, and
// --json lists the files it rewrote in fixed.
func TestCheckFixRewritesTheIssuesSummary(t *testing.T) {
	t.Setenv("FLAI_CONFIG", filepath.Join(t.TempDir(), "cfg.json"))
	root := t.TempDir()
	if err := os.CopyFS(root, os.DirFS("../internal/metrics/testdata/good")); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(root, "design", "issues")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	issue := "---\nid: I-0001\ntitle: Recurs\nclass: defect\nstatus: open\ncount: 1\nfirst_reported: 2026-09-15T20:00:00Z\n" +
		"last_reported: 2026-09-15T20:00:00Z\nupdated: 2026-09-15T20:00:00Z\n---\n\n# I-0001 Recurs\n"
	stale := "# Open issues\n\nWritten by hand.\n"
	summary := filepath.Join(dir, "summary.md")
	for name, body := range map[string]string{filepath.Join(dir, "I-0001-recurs.md"): issue, summary: stale} {
		if err := os.WriteFile(name, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	reported := "design/issues/summary.md:1: warning: issues.summary: summary.md differs from what its issue files render; run flai check --fix or flai issue summary, which rewrite it\n"
	out, errOut, code := runIn(t, root, "check", "--strict")
	if code != 1 || !strings.Contains(out, reported) {
		t.Fatalf("the stale summary should fail --strict: exit %d\n%s%s", code, out, errOut)
	}
	if data, _ := os.ReadFile(summary); string(data) != stale {
		t.Fatalf("without --fix the summary is left as it was:\n%s", data)
	}

	out, errOut, code = runIn(t, root, "check", "--strict", "--fix")
	if code != 0 || !strings.HasPrefix(out, "rewrote design/issues/summary.md (issues.summary)\n") || strings.Contains(out, "issues.summary:") {
		t.Fatalf("--fix should rewrite the summary, say so first, and pass: exit %d\n%s%s", code, out, errOut)
	}
	data, err := os.ReadFile(summary)
	if err != nil || !strings.Contains(string(data), "| [I-0001](I-0001-recurs.md) | defect | Recurs | 1 |") || !strings.Contains(string(data), "Generated by `flai issue summary`.") {
		t.Errorf("the summary should be what flai issue summary writes: %v\n%s", err, data)
	}

	out, errOut, code = runIn(t, root, "check", "--fix")
	if code != 0 || !strings.HasPrefix(out, "rewrote nothing\n") {
		t.Errorf("with nothing to fix, --fix says so: exit %d\n%s%s", code, out, errOut)
	}

	if err := os.WriteFile(summary, []byte(stale), 0o644); err != nil {
		t.Fatal(err)
	}
	out, errOut, code = runIn(t, root, "check", "--fix", "--json")
	type rulePath struct {
		Rule string `json:"rule"`
		Path string `json:"path"`
	}
	var res struct {
		Findings []rulePath `json:"findings"`
		Fixed    []rulePath `json:"fixed"`
	}
	if err := json.Unmarshal([]byte(out), &res); err != nil || code != 0 {
		t.Fatalf("json: exit %d %v\n%s%s", code, err, out, errOut)
	}
	if want := []rulePath{{"issues.summary", "design/issues/summary.md"}}; !slices.Equal(res.Fixed, want) {
		t.Errorf("json should list the rewritten summary in fixed: %s", out)
	}
	if slices.ContainsFunc(res.Findings, func(f rulePath) bool { return f.Rule == "issues.summary" }) {
		t.Errorf("json should hold no issues.summary finding after the fix: %s", out)
	}
}

// inFlightFixture is overlapFixture with two backlog stories outside S-004,
// S-006 and S-007, each written whole and then again without its ## Tasks
// section, as a checked creation's write the check is about to refuse.
func inFlightFixture(t *testing.T) (root string, whole map[string]string) {
	t.Helper()
	root = overlapFixture(t, "", nil)
	whole = map[string]string{}
	epic := filepath.Join(root, "wip/kanban/epics/E-001-epic.md")
	data, err := os.ReadFile(epic)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(epic, []byte(strings.Replace(string(data), "- S-005 Five\n", "- S-005 Five\n- S-006 Six\n- S-007 Seven\n", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	for id, title := range map[string]string{"S-006": "Six", "S-007": "Seven"} {
		path := filepath.Join(root, "wip/kanban/stories", id+"-"+strings.ToLower(title)+".md")
		whole[id] = path
		story := "---\nid: " + id + "\ntype: story\nnature: feature\ntitle: " + title + "\nstatus: backlog\nparent: E-001\nowner: agent\n" +
			"created: 2026-08-25T09:00:00Z\nupdated: 2026-08-25T09:00:00Z\ntransitions: []\ntags: []\n" +
			"---\n\n# " + id + " " + title + "\n\n## Goal\ng\n\n## Acceptance criteria\n- [ ] works\n\n## Tasks\n\n## Notes\n"
		if err := os.WriteFile(path, []byte(strings.Replace(story, "## Tasks\n\n", "", 1)), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path+".whole", []byte(story), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root, whole
}

// itemHeadingIssue is the issue a close-out records item.heading findings
// outside its story in, "" when none was opened.
func itemHeadingIssue(t *testing.T, root string) string {
	t.Helper()
	paths, err := filepath.Glob(filepath.Join(root, "design", "issues", "I-*-flai-check-finds-item-heading-outside-the-story-at-close-out.md"))
	if err != nil || len(paths) > 1 {
		t.Fatalf("item.heading issues: %v %v", paths, err)
	}
	if len(paths) == 0 {
		return ""
	}
	data, err := os.ReadFile(paths[0])
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// I-0316: S-0599's close-out read S-0636 while a checked creation had
// written it without ## Tasks and not yet kept or removed it, and recorded
// an item.heading the item never kept. The record step confirms a finding on
// a work item under the checked-write lock the creation holds: S-006's
// creation is put right before it lets go, so its finding is passed over;
// S-007's still holds, so it is recorded.
func TestCheckRecordIssuesConfirmsWorkItemFindingsUnderTheCheckedWriteLock(t *testing.T) {
	t.Parallel()
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	root, whole := inFlightFixture(t)
	git := gitScript{changed: "wip/kanban/epics/E-001-epic.md"}
	repo, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	res, err := check.RunScoped(repo, git, time.Now(), "S-004")
	if err != nil {
		t.Fatal(err)
	}
	var seen int
	for _, f := range res.Findings {
		if f.Rule == "item.heading" && f.Outside {
			seen++
		}
	}
	if seen != 2 {
		t.Fatalf("the check should find both stories' missing ## Tasks outside S-004: %+v", res.Findings)
	}

	unlock, err := repo.LockCheckedWrites() // the creation of S-006, in flight
	if err != nil {
		t.Fatal(err)
	}
	var errOut strings.Builder
	a := &app{configPath: configOf(t), cwd: root, runner: git, out: &strings.Builder{}, errOut: &errOut}
	done := make(chan error, 1)
	go func() {
		_, err := a.recordOutside(repo, res, "S-004")
		done <- err
	}()
	time.Sleep(200 * time.Millisecond)
	fixed, err := os.ReadFile(whole["S-006"] + ".whole")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(whole["S-006"], fixed, 0o644); err != nil {
		t.Fatal(err)
	}
	unlock()
	if err := <-done; err != nil {
		t.Fatalf("record: %v\n%s", err, errOut.String())
	}
	doc := itemHeadingIssue(t, root)
	if !strings.Contains(doc, "S-007-seven.md`: `body is missing the \"## Tasks\" section`") {
		t.Errorf("S-007's finding still holds under the lock and should be recorded:\n%s", doc)
	}
	if strings.Contains(doc, "S-006") {
		t.Errorf("S-006's finding was gone once its creation let go of the lock and should not be recorded:\n%s", doc)
	}
	if !strings.Contains(errOut.String(), "passed over") || !strings.Contains(errOut.String(), "S-006-six.md") {
		t.Errorf("the record step should warn of the finding it passed over:\n%s", errOut.String())
	}
}

// I-0316: when the checked-write lock cannot be taken, the record step
// records the findings on work items as before and warns, so a close-out
// never stops on the lock.
func TestCheckRecordIssuesRecordsUnconfirmedWhenTheCheckedWriteLockCannotBeTaken(t *testing.T) {
	t.Parallel()
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	root, _ := inFlightFixture(t)
	git := gitScript{changed: "wip/kanban/epics/E-001-epic.md"}
	repo, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	// a folder where the lock file goes cannot be opened to lock
	if err := os.MkdirAll(filepath.Join(repo.CacheDir(), "items-checked.lock"), 0o755); err != nil {
		t.Fatal(err)
	}
	res, err := check.RunScoped(repo, git, time.Now(), "S-004")
	if err != nil {
		t.Fatal(err)
	}
	var errOut strings.Builder
	a := &app{configPath: configOf(t), cwd: root, runner: git, out: &strings.Builder{}, errOut: &errOut}
	if _, err := a.recordOutside(repo, res, "S-004"); err != nil {
		t.Fatalf("record: %v\n%s", err, errOut.String())
	}
	doc := itemHeadingIssue(t, root)
	if !strings.Contains(doc, "S-006-six.md`") || !strings.Contains(doc, "S-007-seven.md`") {
		t.Errorf("without the lock both findings should be recorded as before:\n%s", doc)
	}
	if !strings.Contains(errOut.String(), "recorded unconfirmed") {
		t.Errorf("the record step should warn that it could not confirm them:\n%s", errOut.String())
	}
}
