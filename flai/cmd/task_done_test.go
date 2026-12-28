package cmd

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/gittest"
	"github.com/bytepunx/system-flow/flai/internal/inbox"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
	"github.com/bytepunx/system-flow/flai/internal/taskdone"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// taskDoneClock is a day after the good fixture's S-004 started.
var taskDoneClock = time.Date(2026, 9, 1, 12, 0, 0, 0, time.UTC)

// taskDoneProject is the good fixture in a git repository whose main branch
// holds it, with S-004's branch checked out in its worktree; it returns the
// main checkout and the worktree. Integration: it runs real git.
func taskDoneProject(t *testing.T) (root, wt string) {
	t.Helper()
	if testing.Short() {
		t.Skip("integration: runs real git")
	}
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	inEnv(t, "GIT_AUTHOR_NAME", "t")
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	inEnv(t, "FLAI_AGENT", "agent-S-004")
	inEnv(t, "FLAI_SESSION", "s1")
	root = t.TempDir()
	if err := os.CopyFS(root, os.DirFS("../internal/metrics/testdata/good")); err != nil {
		t.Fatal(err)
	}
	writeIn(t, root, ".gitignore", ".flai-cache/\n")
	gitIn(t, root, "init", "-q", "-b", "main")
	gitIn(t, root, "add", "-A")
	gitIn(t, root, "commit", "-q", "-m", "project")
	repo, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	wt = repo.WorktreePath("S-004")
	gitIn(t, root, "worktree", "add", "-q", "-b", storygit.Branch("S-004"), wt, "main")
	return root, wt
}

// TestInTheSessionOfS004sAgent runs the tests of flai task done, as together
// runs them, in the session of S-004's agent with a git identity: FLAI_AGENT
// agent-S-004 and FLAI_SESSION s1, set once here, so that they run in
// parallel with each other (S-0548).
func TestInTheSessionOfS004sAgent(t *testing.T) {
	gittest.Identity(t, "t", "t@t")
	t.Setenv("FLAI_AGENT", "agent-S-004")
	t.Setenv("FLAI_SESSION", "s1")
	together(t,
		testTaskDoneClosesATaskAndAnswersTextAndJSON,
		testTaskDoneStopsAtARefusedSync,
		testTaskDoneStopsAtAFailedCheck,
		testTaskDoneLeavesAnotherOpenTasksPaths,
		testTaskDoneNeedsAMessageOnlyToCommit,
		testTaskDoneCountsTheThreadsOnOtherItems,
		testTaskDonePrintsNoneOfTheOperatorsThreads,
		testTaskDonePrintsALineForEachAnsweredThread,
	)
}

func writeIn(t *testing.T, dir, rel, content string) {
	t.Helper()
	p := filepath.Join(dir, rel)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// otherStory is S-006, in progress with an empty claim, so that every path a
// commit of S-004 changes is told to it.
const otherStory = "---\nid: S-006\ntype: story\nnature: feature\ntitle: Six\nstatus: in-progress\nparent: E-001\nowner: agent\ncreated: 2026-08-25T09:00:00Z\nupdated: 2026-08-31T10:00:00Z\ntransitions:\n  - to: ready\n    at: 2026-08-25T10:00:00Z\n    by: agent\n  - to: in-progress\n    at: 2026-08-31T10:00:00Z\n    by: agent\ntags: []\n---\n\n# S-006 Six\n\n## Goal\ng\n\n## Acceptance criteria\n- [ ] works\n\n## Tasks\n\n## Notes\n"

// taskDone runs flai task done in the worktree at the fixture's clock.
func taskDone(t *testing.T, wt string, args ...string) (string, string, int) {
	t.Helper()
	return runInAt(t, wt, taskDoneClock, append([]string{"task", "done"}, args...)...)
}

func taskStatus(t *testing.T, root string) string {
	t.Helper()
	repo, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	it, err := repo.Get("T-003")
	if err != nil {
		t.Fatal(err)
	}
	return it.Status
}

// I-0272: in S-004's agent container, whose flai reads its configuration
// from the story's cache folder with FLAI_STORY set, the main checkout's .git
// is read-only, so flai task done refuses before any git call, naming the MCP
// tools task_done and verify: nothing is committed, HEAD stays, and the task
// stays in progress. With FLAI_STORY set and the configuration outside the
// story's cache folder, as on the host, it closes the task as before.
func TestTaskDoneRefusesInAStorysContainer(t *testing.T) {
	gittest.Identity(t, "t", "t@t")
	t.Setenv("FLAI_AGENT", "agent-S-004")
	t.Setenv("FLAI_SESSION", "s1")
	root, wt := taskDoneProject(t)
	writeIn(t, wt, "README.md", "# good\n\nChanged on the story's branch.\n")
	head := gitIn(t, wt, "rev-parse", "HEAD")
	roleCacheConfig(t, root, "S-004") // the configuration S-004's container gives its flai
	t.Setenv("FLAI_STORY", "S-004")

	out, errOut, code := taskDone(t, wt, "T-003", "-m", "feat: [S-004] T-003 the readme")
	if code == 0 || out != "" {
		t.Fatalf("task done in the story's container must be refused: exit %d\n%s", code, out)
	}
	for _, want := range []string{"flai task done cannot run in S-004's agent container", "the main checkout's .git is mounted read-only there", "the MCP tool task_done", "the MCP tool verify", "ADR-0274"} {
		if !strings.Contains(errOut, want) {
			t.Errorf("the refusal must say %q:\n%s", want, errOut)
		}
	}
	if got := gitIn(t, wt, "rev-parse", "HEAD"); got != head {
		t.Errorf("a refused close moved HEAD from %s to %s", head, got)
	}
	if dirty := gitIn(t, wt, "status", "--porcelain"); dirty != "M README.md" {
		t.Errorf("a refused close must leave README.md uncommitted: %q", dirty)
	}
	if st := taskStatus(t, root); st != workitem.InProgress {
		t.Errorf("T-003 is %s", st)
	}

	useConfig(t, filepath.Join(t.TempDir(), "host.json"))
	if out, errOut, code := taskDone(t, wt, "T-003", "-m", "feat: [S-004] T-003 the readme"); code != 0 {
		t.Errorf("task done on the host closes the task: exit %d\n%s%s", code, out, errOut)
	}
	if st := taskStatus(t, root); st != workitem.Done {
		t.Errorf("T-003 is %s", st)
	}
}

// ADR-0107: flai task done commits, tells the other open stories whose claim
// covers the commit (S-0333), syncs, moves the task to done, logs, widens the
// touches, checks, and reads the inbox, a line for each; called again with
// --json it commits nothing, tells nobody, does not move the task again, and
// prints the result.
func testTaskDoneClosesATaskAndAnswersTextAndJSON(t *testing.T) {
	root, wt := taskDoneProject(t)
	writeIn(t, root, "wip/kanban/stories/S-006-six.md", otherStory)
	writeIn(t, wt, "README.md", "# good\n\nChanged on the story's branch.\n")

	out, errOut, code := taskDone(t, wt, "T-003", "-m", "feat: [S-004] T-003 the readme\n\nWhy, at length.")
	if code != 0 {
		t.Fatalf("task done: %d\n%s\n%s", code, out, errOut)
	}
	head := gitIn(t, wt, "rev-parse", "HEAD")
	for _, want := range []string{
		"commit: " + short(head) + " feat: [S-004] T-003 the readme\ntold: S-006 (MS-0001) of README.md\nsync: story/S-004 is rebased onto main\n",
		"move: T-003 → done\n",
		": feat: [S-004] T-003 the readme\n",
		"touches: added to T-003: README.md\n",
		"touches: added to S-004: README.md\n",
		"check: passed",
		"inbox: ",
		"ready to pull, in pull order (can pull: ",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %q:\n%s", want, out)
		}
	}
	if !strings.Contains(out, "\nlog: S-004 at ") || strings.Contains(out, "stopped at") {
		t.Errorf("output:\n%s", out)
	}
	if st := taskStatus(t, root); st != workitem.Done {
		t.Errorf("T-003 is %s", st)
	}
	if dirty := gitIn(t, wt, "status", "--porcelain"); dirty != "" {
		t.Errorf("the worktree is not clean: %s", dirty)
	}

	out, errOut, code = taskDone(t, wt, "--json", "T-003", "-m", "fix: [S-004] nothing left", "--log", "checked it again")
	if code != 0 {
		t.Fatalf("task done --json: %d\n%s\n%s", code, out, errOut)
	}
	var res taskdone.Result
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	if res.Task != "T-003" || res.Story != "S-004" || res.Stopped != "" || res.Commit != nil || res.Told == nil || len(res.Told) != 0 {
		t.Errorf("json: %+v", res)
	}
	if res.Sync == nil || !res.Sync.Synced || res.Move == nil || !res.Move.Skipped || res.Log == nil || res.Log.Entry != "checked it again" {
		t.Errorf("json: sync %+v, move %+v, log %+v", res.Sync, res.Move, res.Log)
	}
	if res.Check == nil || !res.Check.Passed || res.Inbox == nil || res.Inbox.Agent != "agent-S-004" {
		t.Errorf("json: check %+v, inbox %+v", res.Check, res.Inbox)
	}
}

// A sync that stops on a conflict with the main branch stops the run with
// exit 3, the paths, and how to continue, before the move. Called again with
// the rebase unfinished, the commit step refuses, with exit 1, naming the
// path; called once it is resolved and staged, the sync continues the rebase
// and the task closes (ADR-0294).
func testTaskDoneStopsAtARefusedSync(t *testing.T) {
	root, wt := taskDoneProject(t)
	writeIn(t, root, "README.md", "# good\n\nChanged on main.\n")
	gitIn(t, root, "commit", "-q", "-am", "docs: main's readme")
	writeIn(t, wt, "README.md", "# good\n\nChanged on the story's branch.\n")

	out, errOut, code := taskDone(t, wt, "T-003", "-m", "feat: [S-004] T-003 the readme")
	if code != 3 {
		t.Fatalf("task done: %d, want 3\n%s\n%s", code, out, errOut)
	}
	for _, want := range []string{
		"commit: ",
		"sync: story/S-004 was not synced: the rebase onto main stopped on conflicts in 1 path:\n  README.md\n",
		"To continue: ",
		"git add it, then run flai task done T-003 again",
		"To abort: ",
		"stopped at sync: ",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %q:\n%s", want, out)
		}
	}
	for _, not := range []string{"move: ", "log: ", "check: ", "inbox: "} {
		if strings.Contains(out, not) {
			t.Errorf("a step after the sync ran (%q):\n%s", not, out)
		}
	}
	if !strings.Contains(errOut, "T-003 stopped at the sync step") {
		t.Errorf("error: %s", errOut)
	}
	if st := taskStatus(t, root); st != workitem.InProgress {
		t.Errorf("T-003 is %s", st)
	}

	out, errOut, code = taskDone(t, wt, "--json", "T-003", "-m", "feat: [S-004] T-003 the readme")
	if code != 1 {
		t.Fatalf("task done during the rebase: %d, want 1\n%s\n%s", code, out, errOut)
	}
	var res taskdone.Result
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	if res.Stopped != taskdone.StepCommit || res.Sync != nil || !strings.Contains(res.Error, "on README.md: resolve each of them, git add it, then run flai task done T-003 again") {
		t.Errorf("json: stopped %q: %s", res.Stopped, res.Error)
	}
	if strings.Contains(out, "rebase --continue") {
		t.Errorf("task done tells the agent to continue the rebase by hand:\n%s", out)
	}

	writeIn(t, wt, "README.md", "# good\n\nChanged on main.\n\nChanged on the story's branch.\n")
	gitIn(t, wt, "add", "README.md")
	out, errOut, code = taskDone(t, wt, "T-003")
	if code != 0 || !strings.Contains(out, "sync: story/S-004 is rebased onto main: the sync continued the rebase whose stop you resolved\n") {
		t.Fatalf("task done with the stop resolved: %d\n%s\n%s", code, out, errOut)
	}
	if st := taskStatus(t, root); st != workitem.Done {
		t.Errorf("T-003 is %s", st)
	}
}

// A check that fails in the story stops the run with exit 4 and each
// finding, after the move and the log, and before the inbox.
func testTaskDoneStopsAtAFailedCheck(t *testing.T) {
	root, wt := taskDoneProject(t)
	writeIn(t, wt, "docs/notes.md", "# Notes\n\nNo front matter.\n")

	out, errOut, code := taskDone(t, wt, "T-003", "-m", "docs: [S-004] T-003 notes")
	if code != 4 {
		t.Fatalf("task done: %d, want 4\n%s\n%s", code, out, errOut)
	}
	for _, want := range []string{
		"move: T-003 → done\n",
		"touches: added to T-003: docs/notes.md\n",
		"check: failed with ",
		"docs/notes.md:",
		": doc.front-matter: ",
		"stopped at check: ",
		"flai task done T-003 again",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "inbox: ") {
		t.Errorf("the inbox was read after a failed check:\n%s", out)
	}
	if !strings.Contains(errOut, "T-003 stopped at the check step") {
		t.Errorf("error: %s", errOut)
	}
	if st := taskStatus(t, root); st != workitem.Done {
		t.Errorf("T-003 is %s", st)
	}
}

// A story or an epic is refused with what moves it on instead, with no
// project needed.
func TestTaskDoneRefusesAStoryOrAnEpic(t *testing.T) {
	t.Parallel()
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	dir := t.TempDir()
	for _, tc := range []struct {
		name string
		args []string
		want []string
	}{
		{"a story", []string{"S-4", "-m", "m"}, []string{"S-0004 is a story", "flai move S-0004 review after its close-out"}},
		{"an epic", []string{"E-1", "-m", "m"}, []string{"E-0001 is an epic", "follows its stories"}},
	} {
		out, errOut, code := taskDone(t, dir, tc.args...)
		if code != 1 || out != "" {
			t.Errorf("%s: %d %q", tc.name, code, out)
		}
		for _, want := range tc.want {
			if !strings.Contains(errOut, want) {
				t.Errorf("%s: error lacks %q: %s", tc.name, want, errOut)
			}
		}
	}
}

// sibling creates a second in-progress task of S-004, Second, touching
// touches, in the main checkout, sets T-003's touches to mine, and returns
// the new task's ID.
func sibling(t *testing.T, root string, mine, touches []string) string {
	t.Helper()
	repo, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	t003, err := repo.Get("T-003")
	if err != nil {
		t.Fatal(err)
	}
	t003.Touches = mine
	if err := repo.Save(t003); err != nil {
		t.Fatal(err)
	}
	it, err := repo.Create(workitem.NewOptions{Type: workitem.Task, Title: "Second", Parent: "S-004", Touches: touches, Now: taskDoneClock})
	if err != nil {
		t.Fatal(err)
	}
	for _, to := range []string{workitem.Ready, workitem.InProgress} {
		if _, err := repo.TransitionAll(it, to, "agent", "", taskDoneClock, false); err != nil {
			t.Fatal(err)
		}
	}
	return it.ID
}

// I-0108, ADR-0128: with two open tasks' files in the worktree, closing one
// commits its own file alone, leaves the other's uncommitted and names it,
// says the sync waits for it, and exits 0; the other's close, with --json,
// commits it, leaves none, and syncs.
func testTaskDoneLeavesAnotherOpenTasksPaths(t *testing.T) {
	root, wt := taskDoneProject(t)
	second := sibling(t, root, []string{"README.md"}, []string{"src/two.go"})
	writeIn(t, wt, "README.md", "# good\n\nT-003's.\n")
	writeIn(t, wt, "src/two.go", "package two\n")

	out, errOut, code := taskDone(t, wt, "T-003", "-m", "docs: [S-004] T-003 the readme")
	if code != 0 {
		t.Fatalf("task done: %d\n%s\n%s", code, out, errOut)
	}
	head := gitIn(t, wt, "rev-parse", "HEAD")
	for _, want := range []string{
		"commit: " + short(head) + " docs: [S-004] T-003 the readme\nleft for the other open tasks: src/two.go\n",
		"sync: story/S-004 was not synced: the uncommitted paths wait for the close of the open tasks that cover them; the close that leaves none syncs story/S-004\n",
		"move: T-003 → done\n",
		"check: passed",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "stopped at") || strings.Contains(out, "To continue") {
		t.Errorf("output:\n%s", out)
	}
	if got := gitIn(t, wt, "show", "--name-only", "--format=", "HEAD"); got != "README.md" {
		t.Errorf("the commit changed %q", got)
	}
	if untracked := gitIn(t, wt, "ls-files", "--others", "--exclude-standard"); untracked != "src/two.go" {
		t.Errorf("untracked: %q", untracked)
	}

	out, errOut, code = taskDone(t, wt, "--json", second, "-m", "feat: [S-004] "+second+" two")
	if code != 0 {
		t.Fatalf("task done %s: %d\n%s\n%s", second, code, out, errOut)
	}
	var res taskdone.Result
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	if res.Commit == nil || strings.Join(res.Commit.Paths, ",") != "src/two.go" || res.Left == nil || len(res.Left) != 0 || res.Sync == nil || !res.Sync.Synced {
		t.Errorf("json: commit %+v, left %v, sync %+v", res.Commit, res.Left, res.Sync)
	}
	if !strings.Contains(out, `"left": []`) {
		t.Errorf("json lacks an empty left:\n%s", out)
	}
	if dirty := gitIn(t, wt, "status", "--porcelain"); dirty != "" {
		t.Errorf("the worktree is not clean: %s", dirty)
	}
}

// ADR-0128: a close with nothing to commit needs no -m: it runs to the end
// and logs that the task was closed; one with something to commit and no -m
// stops at the commit step asking for one.
func testTaskDoneNeedsAMessageOnlyToCommit(t *testing.T) {
	root, wt := taskDoneProject(t)
	second := sibling(t, root, nil, []string{"src/two.go"})

	out, errOut, code := taskDone(t, wt, "T-003")
	if code != 0 {
		t.Fatalf("task done: %d\n%s\n%s", code, out, errOut)
	}
	for _, want := range []string{"commit: nothing to commit\n", "move: T-003 → done\n", ": Closed T-003: T3\n", "check: passed"} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %q:\n%s", want, out)
		}
	}
	if st := taskStatus(t, root); st != workitem.Done {
		t.Errorf("T-003 is %s", st)
	}

	writeIn(t, wt, "src/two.go", "package two\n")
	out, errOut, code = taskDone(t, wt, second)
	if code != 1 || !strings.Contains(out, "stopped at commit: a commit message is needed to commit src/two.go: flai task done "+second+` -m "<message>"`) {
		t.Errorf("task done %s without -m: %d\n%s\n%s", second, code, out, errOut)
	}
}

// ADR-0179: the inbox flai task done prints lists the threads on the story
// and counts those awaiting the agent on other items, its questions the
// operator answered (ADR-0181), naming where they are listed.
func testTaskDoneCountsTheThreadsOnOtherItems(t *testing.T) {
	root, wt := taskDoneProject(t)
	repo, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, on := range []string{"E-001", "E-001"} {
		th, err := threads.New(repo, threads.NewOptions{Title: "Elsewhere", On: on, Author: "agent-S-004", Text: "And there?", Now: taskDoneClock})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := threads.Reply(repo, th.ID, "alex", "There too.", taskDoneClock); err != nil {
			t.Fatal(err)
		}
	}

	out, errOut, code := taskDone(t, wt, "T-003")
	if code != 0 {
		t.Fatalf("task done: %d\n%s\n%s", code, out, errOut)
	}
	if !strings.Contains(out, "\ninbox: 2 threads on other items: flai thread list lists them\n") || strings.Contains(out, "Elsewhere") {
		t.Errorf("output:\n%s", out)
	}
}

// ADR-0181: with the fixture's thread on S-004 resolved and the operator's
// threads open on S-006, the epic, and a design folder, flai task done
// prints no thread and none on other items.
func testTaskDonePrintsNoneOfTheOperatorsThreads(t *testing.T) {
	root, wt := taskDoneProject(t)
	writeIn(t, root, "wip/kanban/stories/S-006-six.md", otherStory)
	repo, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := threads.Resolve(repo, "TH-0001", "alex", "ticked", taskDoneClock); err != nil {
		t.Fatal(err)
	}
	openOperatorsThreads(t, repo, "S-006", "E-001", "design/system")

	out, errOut, code := taskDone(t, wt, "T-003")
	if code != 0 {
		t.Fatalf("task done: %d\n%s\n%s", code, out, errOut)
	}
	if !strings.Contains(out, "\ninbox: 0 threads awaiting agent-S-004\n") || strings.Contains(out, "Question") || strings.Contains(out, "on other items") {
		t.Errorf("the output tells of the operator's threads:\n%s", out)
	}
}

// S-1062: flai task done prints a line for the thread S-004's agent opened on
// its task that the operator answered, saying to resolve it, and none for the
// one it asked again on.
func testTaskDonePrintsALineForEachAnsweredThread(t *testing.T) {
	root, wt := taskDoneProject(t)
	repo, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, title := range []string{"Answered", "Asked again"} {
		th, err := threads.New(repo, threads.NewOptions{Title: title, On: "T-003", Author: "agent-S-004", Text: "Which way?", Now: taskDoneClock})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := threads.Reply(repo, th.ID, "alex", "This way.", taskDoneClock); err != nil {
			t.Fatal(err)
		}
		ids = append(ids, th.ID)
	}
	if _, err := threads.Reply(repo, ids[1], "agent-S-004", "And then?", taskDoneClock); err != nil {
		t.Fatal(err)
	}

	out, errOut, code := taskDone(t, wt, "T-003")
	if code != 0 {
		t.Fatalf("task done: %d\n%s\n%s", code, out, errOut)
	}
	want := "\ninbox: " + ids[0] + " is answered (answered by alex at 2026-09-01T12:00:00Z): once you have carried the answer out, resolve it with thread_resolve " + ids[0] + " and a reason naming the answer and what you did; the move to review resolves it otherwise\n"
	if !strings.Contains(out, want) || strings.Contains(out, ids[1]+" is answered") {
		t.Errorf("the output has no line for %s alone, want %q:\n%s", ids[0], want, out)
	}
}

// S-1062: the inbox's text prints one line for each answered thread, after
// the threads, and none when the list is empty.
func TestPrintTaskDoneInboxSaysToResolveEachAnsweredThread(t *testing.T) {
	in := &inbox.Inbox{Agent: "agent-S-004", Answered: []inbox.AnsweredThread{{ID: "TH-0007", Line: "TH-0007 is answered (answered by alex at 2026-09-01T12:00:00Z): resolve it"}}}
	var b strings.Builder
	printTaskDoneInbox(&b, in)
	if !strings.Contains(b.String(), "\ninbox: TH-0007 is answered (answered by alex at 2026-09-01T12:00:00Z): resolve it\ninbox: 0 ready") {
		t.Errorf("output:\n%s", b.String())
	}
	in.Answered = nil
	b.Reset()
	printTaskDoneInbox(&b, in)
	if strings.Contains(b.String(), "is answered") {
		t.Errorf("an empty list prints a line:\n%s", b.String())
	}
}
