package verify

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/gitver"
)

// suiteOver has the fixture verify as a lane's state job does: the tiers of
// the integration suite alone, none left to the merge queue, the report
// stored nowhere, and the branch judged over the commit over of main, "" its
// head.
func (f *rebaseFixture) suiteOver(over string) {
	f.opts.Suites, f.opts.NoStore, f.opts.Over = []string{"integration"}, true, over
}

// syncStep is the report's sync step.
func syncStep(t *testing.T, rep Report) Step {
	t.Helper()
	i := slices.IndexFunc(rep.Steps, func(s Step) bool { return s.Name == StepSync })
	if i < 0 {
		t.Fatalf("the report has no sync step: %+v", rep.Steps)
	}
	return rep.Steps[i]
}

// I-0559, ADR-0426: main gains a commit outside flai's folders after the
// lane's rebase. A suite's flai verify stops at sync, which the lane's job
// read as a failed suite; judged over the commit the branch was rebased
// over, it passes and runs the suite's tiers, its note saying main has a
// commit after it that the caller judges, whether or not the branch changes
// the path. The report names main as its base and that commit as the base's.
func TestVerifyOverTheCommitRebasedOverLeavesMainsLaterCommitsToTheCaller(t *testing.T) {
	for _, path := range []string{"system-flow.yaml", "flai/x.go"} {
		t.Run(path, func(t *testing.T) {
			f := newRebaseFixture(t)
			over := runGit(t, f.root, "rev-parse", "main")
			f.suiteOver(over)
			if rep := f.verify(t); !rep.Passed || syncStep(t, rep).Note != "" || rep.BaseCommit != over {
				t.Fatalf("main has not moved, yet %+v; want it passed over %s with no note", rep, over)
			}

			data, err := os.ReadFile(filepath.Join(f.root, path))
			if err != nil {
				t.Fatal(err)
			}
			writeFile(t, f.root, path, string(data)+"\n")
			runGit(t, f.root, "commit", "-q", "-am", "merge: another story")

			f.suiteOver("")
			rep := f.verify(t)
			if rep.Passed || rep.StoppedAt != StepSync || len(f.proc.ran) != 0 || !strings.Contains(syncStep(t, rep).Findings[0].Message, "the branch does not contain main, 1 commit behind it") {
				t.Fatalf("over main's head: %+v, ran %q; want it stopped at sync", rep, f.proc.ran)
			}

			f.suiteOver(over)
			rep = f.verify(t)
			if !rep.Passed || !slices.Equal(f.proc.ran, []string{"integration"}) {
				t.Fatalf("over %s: %+v, ran %q; want it passed, its tier run", over, rep, f.proc.ran)
			}
			want := "judged the branch over main at " + shortHash(over) + ", as the caller asked: main has 1 commit after it, which the caller judges"
			if got := syncStep(t, rep).Note; got != want {
				t.Errorf("the sync step's note %q, want %q", got, want)
			}
			if rep.Base != "main" || rep.BaseCommit != over || rep.MergeBase != over {
				t.Errorf("base %q at %s, merge base %s; want main at %s", rep.Base, rep.BaseCommit, rep.MergeBase, over)
			}
		})
	}
}

// ADR-0426: a run judged over a commit main has moved past stands for no
// close-out, whose branch contains main: it is stored neither as the story's
// last report nor in the record, though it ran every suite. Over main's head
// it is stored as any run is.
func TestVerifyOverACommitMainMovedPastStoresNoReport(t *testing.T) {
	f := newRebaseFixture(t)
	f.opts.Over = runGit(t, f.root, "rev-parse", "main")
	f.commitOnMain(t, "lib/one.go")
	if rep := f.verify(t); !rep.Passed || len(f.proc.ran) == 0 {
		t.Fatalf("%+v, ran %q; want it passed, its tiers run", rep, f.proc.ran)
	}
	if _, ok, err := LastReport(f.opts.Project, "S-004"); err != nil || ok {
		t.Errorf("the report was stored as the story's last (%v, %v)", ok, err)
	}
	if _, err := os.Stat(RecordPath(f.opts.Project, "S-004", runGit(t, f.worktree, "rev-parse", "HEAD"))); !os.IsNotExist(err) {
		t.Errorf("the report was kept in the record: %v", err)
	}
	f.rebase(t)
	f.opts.Over = runGit(t, f.root, "rev-parse", "main")
	rep := f.verify(t)
	if last, ok, err := LastReport(f.opts.Project, "S-004"); !rep.Passed || err != nil || !ok || last.BaseCommit != f.opts.Over {
		t.Errorf("over main's head: %+v, stored %v %v at base %s; want it passed and stored", rep, ok, err, last.BaseCommit)
	}
}

// ADR-0426: over another commit than main's head, the other steps judge as
// before: a branch that lacks the commit stops at sync, naming it, an
// unfinished rebase stops at rebase, and a failing tier fails.
func TestVerifyOverACommitStillStopsWhereTheBranchIsNotReady(t *testing.T) {
	f := newRebaseFixture(t)
	first := runGit(t, f.root, "rev-parse", "main")
	f.commitOnMain(t, "lib/one.go")
	lacked := runGit(t, f.root, "rev-parse", "main")
	f.commitOnMain(t, "lib/two.go")

	f.suiteOver(lacked)
	rep := f.verify(t)
	if rep.StoppedAt != StepSync || len(f.proc.ran) != 0 {
		t.Fatalf("over a commit the branch lacks: %+v, ran %q; want it stopped at sync", rep, f.proc.ran)
	}
	if got := syncStep(t, rep).Findings[0].Message; !strings.HasPrefix(got, "the branch does not contain main at "+shortHash(lacked)+", 1 commit behind it") || !strings.Contains(got, "lib/one.go") || strings.Contains(got, "lib/two.go") {
		t.Errorf("the finding %q; want it naming main at %s, and lib/one.go alone", got, shortHash(lacked))
	}

	f.suiteOver(first)
	f.proc.steps = map[string]step{"integration": {exit: 1, stdout: "boom\n"}}
	if rep = f.verify(t); rep.Passed || rep.StoppedAt != "integration" {
		t.Errorf("a failing tier: %+v; want it stopped at integration", rep)
	}
	f.proc.steps = nil

	writeFile(t, f.root, "flai/x.go", "package x // main's\n")
	runGit(t, f.root, "commit", "-q", "-am", "main changes x")
	if _, err := (execx.System{}).Run(f.worktree, "git", "rebase", "-q", "main"); err == nil {
		t.Fatal("the rebase onto main's change of flai/x.go did not stop")
	}
	if rep = f.verify(t); rep.StoppedAt != StepRebase || len(f.proc.ran) != 0 {
		t.Errorf("a rebase left unfinished: %+v, ran %q; want it stopped at rebase", rep, f.proc.ran)
	}
}

// ADR-0426: a commit git cannot read, and one main does not contain, are
// refused with no report, and nothing runs.
func TestVerifyRefusesToJudgeOverWhatIsNoCommitOfMain(t *testing.T) {
	f := newRebaseFixture(t)
	for _, c := range []struct{ over, want string }{
		{"0123456789abcdef0123456789abcdef01234567", "git cannot read it as a commit"},
		{runGit(t, f.worktree, "rev-parse", "HEAD"), "it is not a commit of main"},
	} {
		f.suiteOver(c.over)
		rep, err := Verify(context.Background(), f.opts)
		if err == nil || !strings.Contains(err.Error(), c.want) || !strings.Contains(err.Error(), c.over) || rep.Story != "" || len(f.proc.ran) != 0 {
			t.Errorf("over %s: %v, report %+v, ran %q; want it refused as %q", c.over, err, rep, f.proc.ran, c.want)
		}
	}
}

// ADR-0426, S-0922: the trial merge with the main checkout's pending files is
// onto the commit judged over, and a conflict with them still stops the sync
// step once main has moved past it.
func TestVerifyOverACommitStillStopsOnAConflictWithPendingFiles(t *testing.T) {
	if v, err := gitver.Installed(execx.System{}); err != nil || !v.AtLeast(gitver.MergeTree) {
		t.Skipf("git %v is older than %s: %v", v, gitver.MergeTree, err)
	}
	f := newPendingFixture(t)
	goal := func(to string) func(string) string {
		return func(s string) string { return strings.Replace(s, "## Goal\ng\n", "## Goal\n"+to+"\n", 1) }
	}
	f.opts.Over = runGit(t, f.root, "rev-parse", "main")
	writeFile(t, f.root, "lib/one.go", "package lib\n")
	runGit(t, f.root, "add", "-A")
	runGit(t, f.root, "commit", "-q", "-m", "merge: another story")
	if s := f.sync(t); s.State != Passed {
		t.Fatalf("nothing pending, yet sync %+v", s)
	}
	f.set(t, goal("the branch's goal"), goal("main's goal"))
	s := f.sync(t)
	if s.State != Failed || len(s.Findings) != 1 || !strings.Contains(s.Findings[0].Message, "onto main at "+shortHash(f.opts.Over)+" with the main checkout's 1 file uncommitted") ||
		!strings.Contains(s.Findings[0].Message, "would stop on conflicts in "+pendingStoryPath) {
		t.Errorf("against a conflicting pending file, sync %+v", s)
	}
}
