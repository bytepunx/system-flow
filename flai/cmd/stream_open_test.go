package cmd

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/actions"
	"github.com/bytepunx/system-flow/flai/internal/issues"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// streamOpenMoved is the moved key of flai stream open --json's output.
func streamOpenMoved(t *testing.T, out string) bool {
	t.Helper()
	var got struct {
		Moved *bool `json:"moved"`
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil || got.Moved == nil {
		t.Fatalf("no moved key in the JSON: %v\n%s", err, out)
	}
	return *got.Moved
}

// I-0097, ADR-0153: flai stream open on a ready story starts it as flai
// story start does: it is in progress, moved by FLAI_AGENT, and the output
// says so before the narrative; --json gives moved true.
func testStreamOpenStartsAReadyStory(t *testing.T) {
	root := storyStartProject(t)
	out, errOut, code := runIn(t, root, "stream", "open", "S-0001")
	if code != 0 {
		t.Fatalf("stream open: %d\n%s\n%s", code, out, errOut)
	}
	if !strings.HasPrefix(out, "S-0001 → in-progress\n") || !strings.Contains(out, "opened wip/agents/S-0001.md\n") {
		t.Errorf("output should say the move, then the narrative:\n%s", out)
	}
	it := storyStartGet(t, root, "S-0001")
	if last := it.Transitions[len(it.Transitions)-1]; it.Status != workitem.InProgress || last.To != workitem.InProgress || last.By != "agent-a" {
		t.Errorf("S-0001 is %s, last moved to %s by %s", it.Status, last.To, last.By)
	}

	out, errOut, code = runIn(t, root, "stream", "open", "S-0002", "--json")
	if code != 0 {
		t.Fatalf("stream open --json: %d\n%s\n%s", code, out, errOut)
	}
	if !streamOpenMoved(t, out) {
		t.Errorf("moved should be true: %s", out)
	}
	if it := storyStartGet(t, root, "S-0002"); it.Status != workitem.InProgress {
		t.Errorf("S-0002 is %s", it.Status)
	}
}

// ADR-0153: a ready story the board holds is refused as flai story start
// refuses it, with exit 4 and the hold's reason, and nothing is written: no
// move, no narrative, no worktree.
func testStreamOpenRefusesAHeldReadyStory(t *testing.T) {
	root := storyStartProject(t)
	before := storyStartGet(t, root, "S-0004")
	out, errOut, code := runIn(t, root, "stream", "open", "S-0004")
	if code != exitDocRefused {
		t.Fatalf("want exit %d, got %d\n%s\n%s", exitDocRefused, code, out, errOut)
	}
	if reason := fatalErr(t, errOut); !strings.Contains(reason, "starts when S-0001 is done") || !strings.Contains(reason, "nothing was changed") {
		t.Errorf("reason: %q\n%s", reason, errOut)
	}
	storyStartUnchanged(t, root, before)
	if _, err := os.Stat(filepath.Join(root, ".flai-cache", "worktrees", "S-0004")); err == nil {
		t.Error("S-0004 has a worktree")
	}
}

// ADR-0153: a story in any state but ready is opened as before, unmoved:
// one in progress already and one in backlog; --json gives moved false.
func testStreamOpenLeavesAStoryThatIsNotReadyUnmoved(t *testing.T) {
	root := storyStartProject(t)
	if _, errOut, code := runIn(t, root, "move", "S-0002", workitem.InProgress, "--by", "alex"); code != 0 {
		t.Fatalf("move S-0002: %s", errOut)
	}
	for _, id := range []string{"S-0002", "S-0003"} {
		before := storyStartGet(t, root, id)
		out, errOut, code := runIn(t, root, "stream", "open", id, "--json")
		if code != 0 {
			t.Fatalf("stream open %s --json: %d\n%s\n%s", id, code, out, errOut)
		}
		if streamOpenMoved(t, out) {
			t.Errorf("%s: moved should be false: %s", id, out)
		}
		after := storyStartGet(t, root, id)
		if after.Status != before.Status || len(after.Transitions) != len(before.Transitions) {
			t.Errorf("%s changed: %s with %d transitions, was %s with %d", id, after.Status, len(after.Transitions), before.Status, len(before.Transitions))
		}
		if _, err := os.Stat(filepath.Join(root, "wip", "agents", id+".md")); err != nil {
			t.Errorf("%s has no narrative: %v", id, err)
		}
	}
}

// A story sent back to ready keeps its narrative: stream open moves it to in
// progress again and says to take it up where it is, rather than to run
// stream open again.
func testStreamOpenOfAStorySentBackSaysToTakeItUp(t *testing.T) {
	root := storyStartProject(t)
	if _, errOut, code := runIn(t, root, "stream", "open", "S-0001"); code != 0 {
		t.Fatalf("stream open: %s", errOut)
	}
	if _, errOut, code := runIn(t, root, "move", "S-0001", workitem.Ready, "--reason", "sent back"); code != 0 {
		t.Fatalf("move S-0001 back: %s", errOut)
	}
	_, errOut, code := runIn(t, root, "stream", "open", "S-0001")
	if code == 0 || !strings.Contains(errOut, "take it up in") {
		t.Errorf("want a refusal saying to take it up, got %d\n%s", code, errOut)
	}
	if it := storyStartGet(t, root, "S-0001"); it.Status != workitem.InProgress {
		t.Errorf("S-0001 is %s", it.Status)
	}

	// B19, ADR-0402: the refusal carries the story's start, the dashboard's
	// step for taking it up, its words unchanged
	if _, errOut, code := runIn(t, root, "move", "S-0001", workitem.Ready, "--reason", "sent back again"); code != 0 {
		t.Fatalf("move S-0001 back again: %s", errOut)
	}
	err := runErrT4493(t, root, "stream", "open", "S-0001")
	wt := filepath.Join(".flai-cache", "worktrees", "S-0001")
	if want := "S-0001 is in progress, and its narrative and worktree exist already: take it up in " + wt + " with flai prime --story S-0001"; err == nil || err.Error() != want {
		t.Errorf("refusal %v, want %q", err, want)
	}
	if got := errorActions(err); len(got) != 1 || got[0].Method != "agent.start" || got[0].Params["id"] != "S-0001" {
		t.Errorf("actions %+v, want agent.start for S-0001 alone", got)
	}
}

// runErrT4493 runs the CLI in dir with the clock fixed, as runIn does, and
// answers the error the command returned, whose actions errorActions reads,
// as the fatal event names them.
func runErrT4493(t *testing.T, dir string, args ...string) error {
	t.Helper()
	var out, errOut bytes.Buffer
	a := &app{configPath: configOf(t), out: &out, errOut: &errOut, cwd: dir, clock: func() time.Time { return time.Date(2026, 9, 15, 21, 0, 0, 0, time.UTC) }}
	root := testRoot(t, a)
	root.SetArgs(args)
	return root.Execute()
}

// noBranchRunnerT4500 answers git as a work tree whose main branch cannot be
// read, so a story's branch is not cut: every other git command fails.
type noBranchRunnerT4500 struct{}

func (noBranchRunnerT4500) Run(_, name string, args ...string) (string, error) {
	if line := name + " " + strings.Join(args, " "); line == "git rev-parse --is-inside-work-tree" {
		return "true", nil
	}
	return "", fmt.Errorf("%s %s failed", name, strings.Join(args, " "))
}

func (r noBranchRunnerT4500) RunInput(dir, name, _ string, args ...string) (string, error) {
	return r.Run(dir, name, args...)
}

func (noBranchRunnerT4500) LookPath(name string) (string, error) { return "/usr/bin/" + name, nil }

// B19, ADR-0402: a ready story flai stream open moves to in-progress, whose
// stream then does not open, is refused with Open the narrative for it, the
// dashboard's step for finishing the open, and words that keep the command
// for a shell user and a story's agent.
func TestStreamOpenOfAStoryInProgressWhoseStreamDidNotOpenCarriesOpenTheNarrative(t *testing.T) {
	t.Parallel()
	root := tempProject(t)
	if _, errOut, code := runIn(t, root, "story", "new", "One", "--touches", "docs/one"); code != 0 {
		t.Fatalf("story new: %s", errOut)
	}
	p := filepath.Join(root, "wip", "kanban", "stories", "S-0001-one.md")
	data, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(strings.Replace(string(data), "- [ ]\n", "- [ ] it works\n", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, errOut, code := runIn(t, root, "move", "S-0001", workitem.Ready, "--by", "alex"); code != 0 {
		t.Fatalf("move S-0001 ready: %s", errOut)
	}
	var out, errOut bytes.Buffer
	a := &app{configPath: configOf(t), out: &out, errOut: &errOut, cwd: root, runner: noBranchRunnerT4500{},
		clock: func() time.Time { return time.Date(2026, 9, 15, 21, 0, 0, 0, time.UTC) }}
	cmd := testRoot(t, a)
	cmd.SetArgs([]string{"stream", "open", "S-0001"})
	if err = cmd.Execute(); err == nil {
		t.Fatalf("stream open succeeded\n%s\n%s", out.String(), errOut.String())
	}
	if msg := err.Error(); !strings.HasPrefix(msg, "S-0001 is in progress, but its stream was not opened: ") || !strings.HasSuffix(msg, "; finish it with flai stream open S-0001") {
		t.Errorf("refusal %q should keep the command", msg)
	}
	if got := errorActions(err); !reflect.DeepEqual(got, []actions.Action{actions.OpenNarrative("S-0001")}) {
		t.Errorf("actions %+v, want stream.open for S-0001 alone", got)
	}
	if it := storyStartGet(t, root, "S-0001"); it.Status != workitem.InProgress {
		t.Errorf("S-0001 is %s, want it moved", it.Status)
	}
}

// I-0427, ADR-0352: a story made from an issue that the main checkout holds
// untracked, as flai issue new and flai issue story leave it, is opened on a
// branch that holds the issue: the issues folder is committed on main first,
// in a commit of its own that leaves the story's file uncommitted, and flai
// issue close --commit in the story's worktree finds the issue and commits
// the close on the story's branch. Integration: it runs real git.
func TestStreamOpenCommitsTheIssueItsStoryRemediatesBeforeCuttingTheBranch(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("integration: runs real git")
	}
	root := bodyProject(t)
	if _, errOut, code := runIn(t, root, "story", "new", "Remediate the slow board", "--epic", "E-0001"); code != 0 {
		t.Fatal(errOut)
	}
	storyFile := filepath.Join(root, "wip/kanban/stories/S-0001-remediate-the-slow-board.md")
	s, err := os.ReadFile(storyFile)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(storyFile, []byte(strings.Replace(string(s), "## Acceptance criteria\n- [ ]\n", "## Acceptance criteria\n- [ ] it is fast\n", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	// the issue and the line naming the story it was made from, written as
	// flai issue new and flai issue story write them, dated now, uncommitted
	repo, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	const title = "The board is slow to load"
	is, err := issues.New(repo, issues.NewOptions{Title: title, Class: "defect", Cost: "10m", Now: now})
	if err != nil {
		t.Fatal(err)
	}
	if err := issues.LinkStory(is, "S-0001", now); err != nil {
		t.Fatal(err)
	}
	if _, err := issues.WriteSummary(repo, now); err != nil {
		t.Fatal(err)
	}
	file := "design/issues/" + filepath.Base(is.Path)
	for _, st := range []string{workitem.Ready, workitem.InProgress} {
		if _, errOut, code := runIn(t, root, "move", "S-0001", st); code != 0 {
			t.Fatal(errOut)
		}
	}

	out, errOut, code := runIn(t, root, "stream", "open", "S-0001")
	if code != 0 {
		t.Fatalf("stream open: %d\n%s\n%s", code, out, errOut)
	}
	if got := gitIn(t, root, "log", "-1", "--format=%s", "main"); got != "chore: [S-0001] commit the issues it remediates before its branch is cut" {
		t.Errorf("main's last commit: %q", got)
	}
	if got := gitIn(t, root, "show", "--name-only", "--format=", "main"); got != file+"\ndesign/issues/summary.md" {
		t.Errorf("the commit should hold the issue and the summary only: %q", got)
	}
	if !strings.Contains(errOut, "issues the story remediates committed on the main branch") {
		t.Errorf("the commit is not logged:\n%s", errOut)
	}
	if st := gitIn(t, root, "status", "--porcelain", "--untracked-files=all"); strings.Contains(st, "design/issues") || !strings.Contains(st, "wip/kanban/stories/S-0001-remediate-the-slow-board.md") {
		t.Errorf("the issues folder should be clean and the story's file left uncommitted:\n%s", st)
	}
	wt := repo.WorktreePath("S-0001")
	if _, err := os.Stat(filepath.Join(wt, filepath.FromSlash(file))); err != nil {
		t.Errorf("the story's worktree lacks the issue: %v", err)
	}

	out, errOut, code = runInAt(t, wt, now.Add(time.Minute), "issue", "close", is.ID, "--reason", "fixed by S-0001", "--commit")
	if code != 0 {
		t.Fatalf("issue close --commit in the worktree: %d\n%s\n%s", code, out, errOut)
	}
	if got := storyCommits(t, wt); len(got) != 1 || got[0] != "docs: [S-0001] close "+is.ID+" "+title {
		t.Errorf("commits on story/S-0001: %q", got)
	}
}
