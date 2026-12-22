package upgrade

import (
	"errors"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/gittest"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// ADR-0400 §1, §4, §5 against real git: while the merger can run, the
// story's sync records its rebase's stop as the story's rebase merge, with
// the conflict block written over main's text, and leaves the rebase
// waiting; the next sync, with the block open, refuses naming the file; once
// the merger has resolved the block, which approves the file, the sync
// stages it, continues the rebase, and finishes the merge, so that none is
// open and the branch holds the merger's resolution.
func TestASyncHandsItsStopToTheMergerAndContinuesOnceTheFileIsApproved(t *testing.T) {
	if testing.Short() {
		t.Skip("integration: needs real git")
	}
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	gittest.Identity(t, "Tester", "tester@example.com")
	r := execx.System{}
	root := t.TempDir()
	rebaseGit(t, root, "init", "-q", "-b", "main")
	sessionWrite(t, root, "system-flow.yaml", "version: 1\nname: t\nkey: t\nlayout:\n  design: design\n  docs: docs\n  wip: wip\n")
	sessionWrite(t, root, ".gitignore", ".flai-cache/\n")
	for _, d := range []string{"wip/kanban/epics", "wip/kanban/stories", "wip/kanban/tasks", "wip/agents"} {
		sessionWrite(t, root, d+"/.keep", "")
	}
	sessionWrite(t, root, "two.txt", rebaseBase)
	rebaseGit(t, root, "add", "-A")
	rebaseGit(t, root, "commit", "-q", "-m", "project")
	repo, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	story := &workitem.Item{ID: rebaseStoryID, Type: workitem.Story, Nature: "feature", Title: "Story", Status: workitem.InProgress, Touches: []string{"two.txt"}}
	if err := repo.Save(story); err != nil {
		t.Fatal(err)
	}
	wt := repo.WorktreePath(rebaseStoryID)
	rebaseGit(t, root, "worktree", "add", "-q", "-b", storygit.Branch(rebaseStoryID), wt, "main")
	sessionWrite(t, wt, "two.txt", rebaseStory)
	rebaseGit(t, wt, "commit", "-q", "-am", "feat: [S-0001] the story's two")
	sessionWrite(t, root, "two.txt", rebaseMain)
	rebaseGit(t, root, "commit", "-q", "-am", "main's two")

	now := func() time.Time { return rebaseNow }
	sync := func() storygit.SyncResult {
		t.Helper()
		res, err := storygit.Sync(storygit.SyncOptions{Runner: r, Repo: repo, Story: story, Now: rebaseNow,
			Merger: SyncMerger(r, root, rebaseStoryID, wt, "agent-S-0001", now, func() (bool, string) { return true, "" })})
		if err != nil {
			t.Fatal(err)
		}
		return res
	}

	res := sync()
	if res.Stopped != storygit.StopConflicts || res.Merge == nil || !res.Merge.Recorded || res.Merge.Round != 1 || strings.Join(res.Merge.Pending, ",") != "two.txt" {
		t.Fatalf("the stop: %+v, merge %+v", res, res.Merge)
	}
	if !storygit.RebaseInProgress(r, wt) {
		t.Fatal("the rebase is not left waiting")
	}
	m, err := LoadRebase(root, rebaseStoryID)
	if err != nil || m.Worktree != wt || m.Files[0].Status != StatusPending {
		t.Fatalf("the merge: %+v, %v", m, err)
	}
	if got := sessionRead(t, wt, "two.txt"); strings.Contains(got, "<<<<<<<") || !strings.Contains(got, "main rewrote the opening of the file") {
		t.Errorf("two.txt is not the merge over main's text: %q", got)
	}

	// the blocks are open: refused, naming the file
	res = sync()
	if res.Stopped != storygit.StopRebaseInProgress || res.Merge == nil || res.Merge.Recorded || strings.Join(res.Conflicts, ",") != "two.txt" ||
		!strings.Contains(res.Continue, "1 file(s) of S-0001's rebase merge are not approved yet: two.txt") {
		t.Fatalf("with the blocks open: %+v, merge %+v", res, res.Merge)
	}

	// the merger rewrites both sections and resolves both blocks
	settled := strings.Replace(strings.Replace(rebaseMain, "main rewrote the opening of the file", "main and the story rewrote the opening", 1),
		"main rewrote the closing of the file", "main and the story rewrote the closing", 1)
	sessionWrite(t, wt, "two.txt", settled)
	st := RebaseStore(root, rebaseStoryID)
	for _, n := range []int{1, 2} {
		if _, err := ResolveIn(st, "two.txt", n, "kept both", false, "merger", rebaseNow); err != nil {
			t.Fatal(err)
		}
	}
	res = sync()
	if !res.Synced || !res.Resumed || res.MergeFinished != storygit.MergeCompleted || res.Merge != nil {
		t.Fatalf("once approved: %+v", res)
	}
	if storygit.RebaseInProgress(r, wt) {
		t.Fatal("a rebase still waits")
	}
	if got := rebaseGit(t, wt, "show", "HEAD:two.txt"); got != strings.TrimSpace(settled) {
		t.Errorf("the branch holds %q, want the merger's %q", got, settled)
	}
	if _, err := LoadRebase(root, rebaseStoryID); !errors.Is(err, ErrNoRebaseMerge) {
		t.Errorf("the merge is still open: %v", err)
	}
	if finished, _ := filepath.Glob(filepath.Join(root, MergeDir, FinishedDir, rebaseStoryID, "*", SessionFile)); len(finished) != 1 {
		t.Errorf("the finished merge is not kept: %v", finished)
	}
}

// ADR-0400 §6: a SyncMerger with no way to tell whether the merger can run
// says it cannot, so the stop stays the agent's.
func TestASyncMergerThatCannotTellLeavesTheStopToTheAgent(t *testing.T) {
	m := SyncMerger(noGit{t}, t.TempDir(), rebaseStoryID, "wt", "agent", nil, nil)
	if ok, why := m.CanRun(); ok || why == "" {
		t.Errorf("CanRun = %v, %q; want false with why", ok, why)
	}
	if _, open, err := m.Open(); open || err != nil {
		t.Errorf("Open with no merge = %v, %v; want none open", open, err)
	}
	if err := m.Finish(storygit.MergeAborted); err != nil {
		t.Errorf("Finish with no merge = %v, want nothing to do", err)
	}
}
