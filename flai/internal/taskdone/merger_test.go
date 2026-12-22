package taskdone

import (
	"context"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
	"github.com/bytepunx/system-flow/flai/internal/upgrade"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// readmeStop commits a change of README.md on main and leaves another in
// S-004's worktree, so that the close of T-003 commits it and its sync
// stops on README.md.
func readmeStop(t *testing.T, repo *workitem.Repo, wt string) {
	t.Helper()
	write(t, repo.Root, "README.md", "# good\n\nChanged on main.\n")
	git(t, repo.Root, "commit", "-q", "-am", "docs: main's readme")
	write(t, wt, "README.md", "# good\n\nChanged on the story's branch.\n")
}

// ADR-0400 §5: while the merger can run, task_done's sync hands its stop on
// conflicts to the merger: it stops at the sync step naming the story's
// rebase merge and what happens next, with the rebase left waiting. Closed
// again while the merger's block is open, it commits nothing and stops at
// the sync step naming what waits; once the merger resolved the block,
// which approves the file, the close continues the rebase, finishes the
// merge, and closes the task.
func TestRunHandsAStopToTheMergerAndClosesOnceItsFileIsApproved(t *testing.T) {
	repo, wt := project(t)
	readmeStop(t, repo, wt)
	o := options(repo, "feat: [S-004] T-003 the readme")
	o.MergerCanRun = func() (bool, string) { return true, "" }

	res, err := Run(context.Background(), o)
	if err != nil {
		t.Fatal(err)
	}
	if res.Stopped != StepSync || res.Commit == nil || res.Sync == nil || res.Sync.Stopped != storygit.StopConflicts || res.Sync.Merge == nil || !res.Sync.Merge.Recorded {
		t.Fatalf("stopped at %q: %s, sync %+v", res.Stopped, res.Error, res.Sync)
	}
	for _, want := range []string{"stopped on conflicts in README.md, which the merger has", "The merger has it: S-004's rebase merge, round 1, 1 of 1 files wait: README.md",
		"flai upgrade resolve --story S-004", "flai stages them, and flai task done T-003 continues the rebase"} {
		if !strings.Contains(res.Error, want) {
			t.Errorf("the stop lacks %q: %s", want, res.Error)
		}
	}
	if strings.Contains(res.Error, "git rebase --abort") {
		t.Errorf("the stop tells the agent to abort the merger's rebase: %s", res.Error)
	}
	if !storygit.RebaseInProgress(execx.System{}, wt) {
		t.Fatal("the rebase is not left waiting for the merger")
	}

	o.Message = ""
	res, err = Run(context.Background(), o)
	if err != nil {
		t.Fatal(err)
	}
	if res.Stopped != StepSync || res.Commit != nil || res.Sync == nil || res.Sync.Stopped != storygit.StopRebaseInProgress || res.Sync.Merge == nil || res.Sync.Merge.Recorded ||
		!strings.Contains(res.Error, "the merger has the rebase waiting there, with README.md not approved yet") {
		t.Fatalf("with the block open: stopped %q: %s", res.Stopped, res.Error)
	}
	if st := get(t, repo, "T-003").Status; st != workitem.InProgress {
		t.Errorf("T-003 is %s", st)
	}

	resolved := "# good\n\nChanged on main.\n\nChanged on the story's branch.\n"
	write(t, wt, "README.md", resolved)
	if _, err := upgrade.ResolveIn(upgrade.RebaseStore(repo.Root, "S-004"), "README.md", 1, "kept both lines", false, "merger", clock); err != nil {
		t.Fatal(err)
	}
	res, err = Run(context.Background(), o)
	if err != nil {
		t.Fatal(err)
	}
	if res.Stopped != "" || res.Sync == nil || !res.Sync.Resumed || !res.Sync.Synced || res.Sync.MergeFinished != storygit.MergeCompleted {
		t.Fatalf("once approved: stopped %q: %s, sync %+v", res.Stopped, res.Error, res.Sync)
	}
	if got := git(t, wt, "show", "HEAD:README.md"); got != strings.TrimSpace(resolved) {
		t.Errorf("README.md on the branch: %q", got)
	}
	if res.Move == nil || get(t, repo, "T-003").Status != workitem.Done {
		t.Errorf("move: %+v", res.Move)
	}
}

// ADR-0400 §6: while the merger cannot run, task_done's sync leaves the stop
// to the agent as before, recording no merge, and says why the merger does
// not have it.
func TestRunLeavesAStopToTheAgentWhileTheMergerCannotRun(t *testing.T) {
	repo, wt := project(t)
	readmeStop(t, repo, wt)
	o := options(repo, "feat: [S-004] T-003 the readme")
	o.MergerCanRun = func() (bool, string) { return false, "the rebase-merge host action is off" }

	res, err := Run(context.Background(), o)
	if err != nil {
		t.Fatal(err)
	}
	if res.Stopped != StepSync || res.Sync == nil || res.Sync.Merge != nil || res.Sync.MergerOff != "the rebase-merge host action is off" ||
		!strings.Contains(res.Error, "git add it, then run flai task done T-003 again") {
		t.Fatalf("stopped at %q: %s, sync %+v", res.Stopped, res.Error, res.Sync)
	}
	if _, err := upgrade.LoadRebase(repo.Root, "S-004"); err == nil {
		t.Error("a merge was recorded while the merger cannot run")
	}
}
