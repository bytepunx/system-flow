package verify

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/gitver"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// oldGit is the real git but for its version, which it answers as 2.30.
type oldGit struct{ execx.System }

func (g oldGit) Run(dir, name string, args ...string) (string, error) {
	if name == "git" && slices.Equal(args, []string{"version"}) {
		return "git version 2.30.1", nil
	}
	return g.System.Run(dir, name, args...)
}

// pendingStoryPath is S-004's story file in the good project.
const pendingStoryPath = "wip/kanban/stories/S-004-four.md"

// pendingFixture is a real repository of the good project whose S-004 has a
// worktree on a branch that changes its story file with branch, and whose
// main checkout changes it with main, uncommitted, as a send-back leaves it,
// once set is called; and the options that check its sync.
type pendingFixture struct {
	root, worktree string
	opts           StoryOptions
}

func newPendingFixture(t *testing.T) *pendingFixture {
	t.Helper()
	root := realRepo(t)
	if v, err := gitver.Installed(execx.System{}); err != nil || !v.AtLeast(gitver.MergeTree) {
		t.Skipf("git %v is older than %s: %v", v, gitver.MergeTree, err)
	}
	if err := os.CopyFS(root, os.DirFS("../metrics/testdata/good")); err != nil {
		t.Fatal(err)
	}
	writeFile(t, root, ".gitignore", ".flai-cache/\n")
	runGit(t, root, "add", "-A")
	runGit(t, root, "commit", "-q", "-m", "init")
	repo, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	worktree := repo.WorktreePath("S-004")
	runGit(t, root, "worktree", "add", "-q", "-b", "story/S-004", worktree)
	return &pendingFixture{root: root, worktree: worktree, opts: StoryOptions{Story: "S-004", Project: repo, Base: "main", Git: execx.System{}}}
}

// set commits the story file changed by branch on the story's branch and
// leaves it changed by main in the main checkout.
func (f *pendingFixture) set(t *testing.T, branch, main func(string) string) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(f.root, pendingStoryPath))
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, f.worktree, pendingStoryPath, branch(string(data)))
	runGit(t, f.worktree, "commit", "-q", "-am", "S-004's change")
	writeFile(t, f.root, pendingStoryPath, main(string(data)))
}

// sync runs SyncOnly and answers its sync step.
func (f *pendingFixture) sync(t *testing.T) Step {
	t.Helper()
	rep, err := SyncOnly(f.opts)
	if err != nil {
		t.Fatal(err)
	}
	return rep.Steps[1]
}

// sentBack is a story file as a send-back leaves it in the main checkout:
// updated anew and a move note appended under its Notes.
func sentBack(s string) string {
	s = strings.Replace(s, "updated: 2026-08-31T10:00:00Z", "updated: 2026-12-09T10:00:00Z", 1)
	return s + "- 2026-12-09T10:00:00Z: moved to in-progress: sent back on a conflict with main\n"
}

// S-0922: a branch that adds a note to its story file passes the sync step
// against the main checkout's pending send-back note on the same file, as
// the acceptance's rebase settles the two; with nothing pending, the step
// passes with no note.
func TestSyncPassesOverAPendingSendBackNoteTheRebaseSettles(t *testing.T) {
	f := newPendingFixture(t)
	if s := f.sync(t); s.State != Passed || s.Note != "" || len(s.Findings) != 0 {
		t.Fatalf("nothing pending, yet sync %+v", s)
	}
	f.set(t, func(s string) string { return s + "- the branch's own note\n" }, sentBack)
	if s := f.sync(t); s.State != Passed || s.Note != "" || len(s.Findings) != 0 {
		t.Fatalf("against a pending send-back note, sync %+v", s)
	}
}

// S-0922: a branch that rewrites a line of its story file that the main
// checkout's pending copy rewrites too fails the sync step, naming the path,
// that the next acceptance would stop on it and send the story back, and
// what to do; with a git too old to trial-merge, it passes with a note.
func TestSyncFailsOnAConflictWithTheMainCheckoutsPendingFiles(t *testing.T) {
	f := newPendingFixture(t)
	goal := func(to string) func(string) string {
		return func(s string) string { return strings.Replace(s, "## Goal\ng\n", "## Goal\n"+to+"\n", 1) }
	}
	f.set(t, goal("the branch's goal"), goal("main's goal"))
	s := f.sync(t)
	if s.State != Failed || len(s.Findings) != 1 {
		t.Fatalf("sync %+v", s)
	}
	for _, want := range []string{
		"the next acceptance's rebase of the branch onto main with the main checkout's 1 file uncommitted under wip, design, and the shared paths",
		"would stop on conflicts in " + pendingStoryPath + " and send S-004 back",
		"run flai stream sync S-004 once the main checkout's pending files are committed",
		"or move the branch's change away from them",
	} {
		if !strings.Contains(s.Findings[0].Message, want) {
			t.Errorf("finding %q\nwant it to say %q", s.Findings[0].Message, want)
		}
	}
	if out := runGit(t, f.root, "status", "--porcelain"); out != "M "+pendingStoryPath {
		t.Errorf("the main checkout after the trial: %q", out)
	}

	f.opts.Git = oldGit{}
	if s := f.sync(t); s.State != Passed || !strings.Contains(s.Note, "did not trial-merge the branch onto main") || !strings.Contains(s.Note, "older than 2.38") {
		t.Errorf("with git 2.30, sync %+v", s)
	}
}
