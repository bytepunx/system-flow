package verify

import (
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
	"github.com/bytepunx/system-flow/flai/internal/upgrade"
)

// ADR-0400 §9, S-1027 criterion 1: while the story's rebase merge is open,
// its rebase waits unfinished in the worktree, so the rebased rule refuses
// the move to review: with the merger's block open, and still once every
// file is approved and staged but the rebase not yet continued. Once the
// rebase completes and the merge is finished, the move is let through.
func TestRebasedRefusesTheMoveToReviewWhileTheStorysMergeIsOpen(t *testing.T) {
	f := newRebaseFixture(t)
	r := execx.System{}
	check := RebaseCheck(r, f.opts.Project)
	const unfinished = "a rebase is unfinished in its worktree .flai-cache/worktrees/S-004"
	judge := func(when, want string) {
		t.Helper()
		got, err := check("S-004")
		if err != nil || !strings.HasPrefix(got, want) || (want == "") != (got == "") {
			t.Errorf("%s: RebaseCheck = %q, %v; want %q", when, got, err, want)
		}
	}
	writeFile(t, f.root, "flai/x.go", "package x // main's\n")
	runGit(t, f.root, "commit", "-q", "-am", "main changes x")
	if _, err := r.Run(f.worktree, "git", "rebase", "-q", "main"); err == nil {
		t.Fatal("the rebase onto main's change of flai/x.go did not stop")
	}
	m, err := upgrade.RecordRebase(upgrade.RebaseOptions{Runner: r, Root: f.root, Story: "S-004", Worktree: f.worktree, By: "agent-S-004", Now: f.proc.now})
	if err != nil {
		t.Fatal(err)
	}
	if len(m.Pending()) != 1 {
		t.Fatalf("the merge's pending files: %v, want flai/x.go", m.Pending())
	}
	judge("with the merge's block open", unfinished)

	writeFile(t, f.worktree, "flai/x.go", "package x // main's and S-004's\n")
	st := upgrade.RebaseStore(f.root, "S-004")
	if _, err := upgrade.ResolveIn(st, "flai/x.go", 1, "kept both", false, "merger", f.proc.now); err != nil {
		t.Fatal(err)
	}
	if _, err := upgrade.StageRebase(r, f.root, "S-004"); err != nil {
		t.Fatal(err)
	}
	judge("with every file approved and staged", unfinished)

	if err := storygit.ContinueRebase(r, f.worktree); err != nil {
		t.Fatal(err)
	}
	if _, err := upgrade.FinishRebase(f.root, "S-004", upgrade.RebaseCompleted, f.proc.now); err != nil {
		t.Fatal(err)
	}
	judge("once the rebase completed", "")
}
