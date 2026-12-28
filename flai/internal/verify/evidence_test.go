package verify

import (
	"slices"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// evCountGit is execx.System counting the git commands it ran, by their
// first two arguments.
type evCountGit struct {
	execx.System
	ran *[]string
}

func (g evCountGit) Run(dir, name string, args ...string) (string, error) {
	*g.ran = append(*g.ran, strings.Join(args[:min(2, len(args))], " "))
	return g.System.Run(dir, name, args...)
}

// evEntry is evidence of a criterion naming commit and files.
func evEntry(commit string, files ...string) workitem.Evidence {
	return workitem.Evidence{Criterion: "one", Commit: commit, Files: files, Test: "go test ./x", By: "agent-S-004", At: "2026-12-28T20:00:00Z"}
}

// S-1064 criterion 3, ADR-0404 §4: evidence holds while its commit is the
// head of the story's worktree or an ancestor of it and the branch still
// changes each file it names against main. A commit off the branch, the
// branch's head before a rebase, a commit git does not know, and a file the
// branch does not change are stale; a story with no worktree is not judged;
// and what the branch changes is read once a story.
func TestEvidenceCheckJudgesTheCommitAndFilesAtTheHead(t *testing.T) {
	f := newRebaseFixture(t)
	var ran []string
	check := EvidenceCheck(evCountGit{ran: &ran}, f.opts.Project)
	first := runGit(t, f.worktree, "rev-parse", "HEAD")
	writeFile(t, f.worktree, "flai/y.go", "package x // y\n")
	runGit(t, f.worktree, "add", "-A")
	runGit(t, f.worktree, "commit", "-q", "-m", "S-004's second change")
	head := runGit(t, f.worktree, "rev-parse", "HEAD")
	side := runGit(t, f.root, "commit-tree", "main^{tree}", "-p", "main", "-m", "a side commit")
	unknown := strings.Repeat("0123456789", 4)
	judge := func(what string, e workitem.Evidence, want string) {
		t.Helper()
		got, err := check("S-004", e)
		if err != nil || got != want {
			t.Errorf("%s: EvidenceCheck = %q, %v; want %q", what, got, err, want)
		}
	}
	judge("the head", evEntry(head, "flai/x.go", "flai/y.go"), "")
	judge("an ancestor of the head", evEntry(first, "flai/x.go"), "")
	judge("a commit off the branch", evEntry(side, "flai/x.go"), "names commit "+side[:7]+", which is not story/S-004's head or an ancestor of it")
	judge("a commit git does not know", evEntry(unknown, "flai/x.go"), "names commit 0123456, which story/S-004 does not have")
	judge("a file the branch does not change", evEntry(head, "flai/x.go", "docs/z.md"), "names docs/z.md, which story/S-004 no longer changes against the main branch")
	judge("both stale", evEntry(side, "docs/z.md", "wip/w.md"), "names commit "+side[:7]+", which is not story/S-004's head or an ancestor of it, and names docs/z.md, wip/w.md, which story/S-004 no longer changes against the main branch")
	if n := len(slices.DeleteFunc(slices.Clone(ran), func(s string) bool { return s != "diff --name-only" })); n != 1 {
		t.Errorf("what the branch changes was read %d times, want once: %q", n, ran)
	}
	if got, err := check("S-999", evEntry(side, "docs/z.md")); got != "" || err != nil {
		t.Errorf("a story with no worktree: %q, %v; want nothing judged", got, err)
	}

	// the sync's rebase renames the branch's commits: the head before it is
	// no longer in the branch's history
	f.commitOnMain(t, "wip/other.md")
	f.rebase(t)
	check = EvidenceCheck(execx.System{}, f.opts.Project)
	if got, err := check("S-004", evEntry(head, "flai/x.go")); err != nil || got != "names commit "+head[:7]+", which is not story/S-004's head or an ancestor of it" {
		t.Errorf("the head before the rebase: %q, %v; want stale", got, err)
	}
	rebased := runGit(t, f.worktree, "rev-parse", "HEAD")
	if got, err := check("S-004", evEntry(rebased, "flai/x.go", "flai/y.go")); err != nil || got != "" {
		t.Errorf("the head after the rebase: %q, %v; want it to hold", got, err)
	}
	if EvidenceCheck(nil, f.opts.Project) != nil {
		t.Error("with no runner there is no check")
	}
}

// S-1064 criterion 3, ADR-0404 §5: an entry that names a formula step's task
// is the criteria-ticked rule's to judge, so EvidenceCheck holds it, with git
// asked nothing and the project not read: it has none here to read.
func TestEvidenceCheckLeavesATaskEntryToTheRule(t *testing.T) {
	t.Parallel()
	var ran []string
	check := EvidenceCheck(evCountGit{ran: &ran}, nil)
	e := workitem.Evidence{Criterion: "one", Task: "T-0042", By: "agent-S-004", At: "2026-12-28T20:00:00Z"}
	if got, err := check("S-004", e); got != "" || err != nil {
		t.Errorf("a task entry: %q, %v; want it held", got, err)
	}
	if len(ran) != 0 {
		t.Errorf("a task entry ran git: %q", ran)
	}
}

// S-1064 criterion 3, ADR-0404 §4: the branch changes a file it deletes and
// both paths of a file it renames, so evidence naming any of them holds.
func TestEvidenceCheckHoldsAFileTheBranchDeletesOrRenames(t *testing.T) {
	f := newRebaseFixture(t)
	f.commitOnMain(t, "docs/old.md")
	f.rebase(t)
	runGit(t, f.worktree, "rm", "-q", "docs/old.md")
	runGit(t, f.worktree, "mv", "flai/x.go", "flai/moved.go")
	runGit(t, f.worktree, "commit", "-q", "-m", "S-004 removes docs/old.md and moves flai/x.go")
	head := runGit(t, f.worktree, "rev-parse", "HEAD")
	check := EvidenceCheck(execx.System{}, f.opts.Project)
	if got, err := check("S-004", evEntry(head, "docs/old.md", "flai/x.go", "flai/moved.go")); err != nil || got != "" {
		t.Errorf("a deleted file and both paths of a rename: %q, %v; want them to hold", got, err)
	}
	if got, err := check("S-004", evEntry(head, "docs/z.md")); err != nil || got != "names docs/z.md, which story/S-004 no longer changes against the main branch" {
		t.Errorf("a file the branch does not change: %q, %v; want it stale", got, err)
	}
}
