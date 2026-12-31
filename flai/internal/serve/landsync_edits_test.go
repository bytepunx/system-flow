package serve

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/itemedit"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
)

// keptEditLines is a file of twenty lines, long enough that an edit to its
// end has none of its first lines in its diff, with first and last in place
// of its first and last lines.
func keptEditLines(first, last string) string {
	lines := []string{first}
	for c := 'b'; c < 't'; c++ {
		lines = append(lines, string(c))
	}
	return strings.Join(append(lines, last), "\n") + "\n"
}

// keptEditRun is what a sync of a landing that stopped on landSyncShared
// left, once the agent's edits were made between the stop and the abort.
type keptEditRun struct {
	lab    *verifyLab
	before string // the branch's head before the sync
	notice itemedit.SyncNotice
}

// keptEditSync commits base's files on main and under the branch, then has
// main change landSyncShared's first line, which the branch changes too, and
// mains' files, and looks once: the sync stops on landSyncShared, and edit is
// called with the worktree before the pass aborts it. git wraps the pass's
// git when it is not nil.
func keptEditSync(t *testing.T, base, mains map[string]string, git execx.Runner, edit func(lab *verifyLab)) keptEditRun {
	t.Helper()
	lab, fake, s := landSyncLab(t)
	root := lab.repo.Root
	for rel, content := range base {
		landSyncCommit(t, root, rel, content, "chore: "+rel)
	}
	runGit(t, lab.worktree, "rebase", "-q", "main")
	before := runGit(t, lab.worktree, "rev-parse", "HEAD")
	for rel, content := range mains {
		landSyncCommit(t, root, rel, content, "feat: main's "+rel)
	}
	landSyncCommit(t, root, landSyncShared, landSyncLines("1", "main's one"), "feat: [S-0099] main's first line")
	if git != nil {
		lab.pass.o.Git = git
	}
	fake.answer = func(_ []string, out io.Writer) int {
		code := lab.streamSync(out, "")
		if !storygit.RebaseInProgress(execx.System{}, lab.worktree) {
			t.Error("the sync did not stop")
		}
		edit(lab)
		return code
	}
	s.look(context.Background())
	notices := landSyncNotices(lab)
	if len(notices) != 1 || notices[0].Outcome != itemedit.SyncStopped {
		t.Fatalf("notices: %+v", notices)
	}
	return keptEditRun{lab: lab, before: before, notice: notices[0]}
}

// aborted checks that the branch is at its old head, checked out, with no
// rebase waiting, nothing staged, and landSyncShared as the branch has it.
func (r keptEditRun) aborted(t *testing.T) {
	t.Helper()
	wt := r.lab.worktree
	if storygit.RebaseInProgress(execx.System{}, wt) {
		t.Error("a rebase waits under the working agent")
	}
	if got := runGit(t, wt, "rev-parse", "HEAD"); got != r.before {
		t.Errorf("the branch is at %s, want %s as it was", got, r.before)
	}
	if got := runGit(t, wt, "symbolic-ref", "--short", "HEAD"); got != storygit.Branch(r.lab.story) {
		t.Errorf("the worktree has %s checked out", got)
	}
	if got := runGit(t, wt, "diff", "--cached", "--name-only"); got != "" {
		t.Errorf("the pass staged %s", got)
	}
	r.holds(t, landSyncShared, landSyncLines("1", "the branch's one"))
	if !r.notice.Aborted {
		t.Errorf("the notice does not say the rebase was aborted: %+v", r.notice)
	}
}

// holds checks rel's content in the worktree.
func (r keptEditRun) holds(t *testing.T, rel, want string) {
	t.Helper()
	got, err := os.ReadFile(filepath.Join(r.lab.worktree, rel))
	if err != nil || string(got) != want {
		t.Errorf("%s holds %q (%v), want %q", rel, got, err, want)
	}
}

// says checks that the notice's words and the journal each hold every want.
func (r keptEditRun) says(t *testing.T, wants ...string) {
	t.Helper()
	sum, j := r.notice.Summary(), landSyncJournal(r.lab)
	if len(j) != 1 {
		t.Fatalf("the journal: %q", j)
	}
	for _, w := range wants {
		if !strings.Contains(sum, w) {
			t.Errorf("the notice says %q, want %q", sum, w)
		}
		if !strings.Contains(j[0], w) {
			t.Errorf("the journal says %q, want %q", j[0], w)
		}
	}
}

// patches are the patch files kept for the lab's story.
func (r keptEditRun) patches(t *testing.T) []string {
	t.Helper()
	var out []string
	err := filepath.WalkDir(landSyncEditsDir(r.lab.repo.Root, r.lab.story), func(path string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			out = append(out, path)
		}
		return err
	})
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		t.Fatal(err)
	}
	return out
}

// S-1102 criterion 1, I-0520, ADR-0428 §5: an edit the agent makes outside
// the conflict after the sync stops and before the abort is in the worktree
// afterwards, not staged, with the branch at its old head and no rebase
// waiting: a changed file, a deleted one, a binary one, one whose name has
// spaces and letters git quotes, one whose diff ends in a blank line, and
// one main changed too, which returns without main's lines. The notice and
// the journal name each, and no patch is left.
func TestLandSyncKeepsTheAgentsEditsAcrossTheAbort(t *testing.T) {
	t.Parallel()
	const named = "docs/a näme with spaces.txt"
	base := map[string]string{
		"notes.txt": "one\n", "gone.txt": "bye\n", "blob.bin": "\x00\x01\x02", named: "one\n",
		"blank.txt": "one\ntwo\n\n", "both.txt": keptEditLines("a", "t"),
	}
	r := keptEditSync(t, base, map[string]string{"both.txt": keptEditLines("main's a", "t")}, nil, func(lab *verifyLab) {
		wt := lab.worktree
		writeIn(t, wt, "notes.txt", "one\nthe agent's\n")
		if err := os.Remove(filepath.Join(wt, "gone.txt")); err != nil {
			t.Error(err)
		}
		writeIn(t, wt, "blob.bin", "\x00\xff\n\x00 ")
		writeIn(t, wt, named, "the agent's, no newline")
		writeIn(t, wt, "blank.txt", "the agent's\ntwo\n\n")
		if got, _ := os.ReadFile(filepath.Join(wt, "both.txt")); string(got) != keptEditLines("main's a", "t") {
			t.Errorf("the stopped rebase does not hold main's lines: %q", got)
		}
		writeIn(t, wt, "both.txt", keptEditLines("main's a", "the agent's t"))
	})
	r.aborted(t)
	r.holds(t, "notes.txt", "one\nthe agent's\n")
	r.holds(t, "blob.bin", "\x00\xff\n\x00 ")
	r.holds(t, named, "the agent's, no newline")
	r.holds(t, "blank.txt", "the agent's\ntwo\n\n")
	r.holds(t, "both.txt", keptEditLines("a", "the agent's t"))
	if _, err := os.Stat(filepath.Join(r.lab.worktree, "gone.txt")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("the file the agent deleted is back: %v", err)
	}
	r.says(t, "stopped on conflicts in "+landSyncShared+", and flai aborted it, so the branch is as it was",
		"put back, not staged, the edits made meanwhile to blank.txt, blob.bin, both.txt, "+named+", gone.txt, notes.txt")
	if strings.Contains(r.notice.Summary(), "Settle it") {
		t.Errorf("the notice asks for a rebase that does not wait to be settled: %q", r.notice.Summary())
	}
	if got := r.patches(t); len(got) != 0 {
		t.Errorf("patches of edits put back are left: %v", got)
	}
}

// ADR-0428 §5: an edit beside a line main changed does not apply over the
// branch's own version. The file stays as the branch has it and the notice
// names the patch, whole enough to apply over main's version, while the
// other file gets its edit back and a patch kept earlier stays.
func TestLandSyncKeepsAsAPatchAnEditThatDoesNotApply(t *testing.T) {
	t.Parallel()
	near := "one\ntwo\nthree\n\n"
	mains := "main's one\ntwo\nthree\n\n"
	earlier := ""
	r := keptEditSync(t, map[string]string{"near.txt": near, "notes.txt": "one\n"}, map[string]string{"near.txt": mains}, nil, func(lab *verifyLab) {
		writeIn(t, lab.worktree, "near.txt", "main's one\nthe agent's two\nthree\n\n")
		writeIn(t, lab.worktree, "notes.txt", "the agent's\n")
		dir := landSyncEditsDir(lab.repo.Root, lab.story)
		writeIn(t, dir, "20260101T000000Z-1/1.patch", "earlier")
		earlier = filepath.Join(dir, "20260101T000000Z-1", "1.patch")
	})
	r.aborted(t)
	r.holds(t, "near.txt", near)
	r.holds(t, "notes.txt", "the agent's\n")
	kept := slices.DeleteFunc(r.patches(t), func(p string) bool { return p == earlier })
	if len(kept) != 1 || len(r.patches(t)) != 2 {
		t.Fatalf("patches kept: %v, and %v before", kept, earlier)
	}
	if got, _ := os.ReadFile(earlier); string(got) != "earlier" {
		t.Errorf("the patch kept earlier holds %q", got)
	}
	r.says(t, "the edits made meanwhile to notes.txt;",
		"the edit made meanwhile to near.txt did not apply over the branch's own version, so the file stays as the branch has it and the edit is kept in "+kept[0])
	root := r.lab.repo.Root
	runGit(t, root, "apply", kept[0])
	if got, _ := os.ReadFile(filepath.Join(root, "near.txt")); string(got) != "main's one\nthe agent's two\nthree\n\n" {
		t.Errorf("the patch over main's version gives %q", got)
	}
}

// keptEditNoDiff is the system's git, but for the diffs of an edit, which it
// refuses.
type keptEditNoDiff struct{ execx.Runner }

func (g keptEditNoDiff) Run(dir, name string, args ...string) (string, error) {
	if slices.Contains(args, "--binary") {
		return "", errors.New("fatal: the diff is refused")
	}
	return g.Runner.Run(dir, name, args...)
}

// ADR-0428 §5: when the agent's edit cannot be taken, or its patch cannot be
// written, nothing is aborted: the rebase waits with the edit in place, and
// the notice says why.
func TestLandSyncKeepsTheRebaseWaitingWhenAnEditCannotBeKept(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name    string
		git     execx.Runner
		blocked bool
		why     string
	}{
		{"not taken", keptEditNoDiff{execx.System{}}, false, "the diff is refused"},
		{"not written", nil, true, "make the folder for the patches of them"},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			r := keptEditSync(t, map[string]string{"notes.txt": "one\n"}, nil, c.git, func(lab *verifyLab) {
				writeIn(t, lab.worktree, "notes.txt", "the agent's\n")
				if c.blocked {
					dir := landSyncEditsDir(lab.repo.Root, lab.story)
					writeIn(t, filepath.Dir(dir), filepath.Base(dir), "a file where the folder goes")
				}
			})
			if !storygit.RebaseInProgress(execx.System{}, r.lab.worktree) {
				t.Error("the rebase was aborted")
			}
			r.holds(t, "notes.txt", "the agent's\n")
			r.says(t, "flai did not abort the rebase, so it waits in the worktree: ", c.why)
			if r.notice.Aborted || strings.Contains(r.notice.Summary(), "as it was") {
				t.Errorf("the notice says it was aborted: %+v", r.notice)
			}
		})
	}
}

// ADR-0428 §5: an abort git refuses leaves the rebase and the edit where
// they are, and the notice says so and names the edit's copy.
func TestLandSyncKeepsACopyOfTheEditWhenTheAbortFails(t *testing.T) {
	t.Parallel()
	r := keptEditSync(t, map[string]string{"notes.txt": "one\n"}, nil, landSyncNoAbort{execx.System{}}, func(lab *verifyLab) {
		writeIn(t, lab.worktree, "notes.txt", "the agent's\n")
	})
	if !storygit.RebaseInProgress(execx.System{}, r.lab.worktree) {
		t.Error("the rebase was aborted")
	}
	r.holds(t, "notes.txt", "the agent's\n")
	kept := r.patches(t)
	if len(kept) != 1 {
		t.Fatalf("patches kept: %v", kept)
	}
	r.says(t, "flai could not abort the rebase, so it waits in the worktree: ", "the abort is refused", "a copy of the edit made meanwhile to notes.txt is in "+kept[0])
}

// ADR-0428 §5: a file the agent makes meanwhile, which git does not track,
// outlives the abort. The notice names it and does not claim the rebase
// waits, and an edit made beside it is put back.
func TestLandSyncKeepsAnEditBesideANewFile(t *testing.T) {
	t.Parallel()
	r := keptEditSync(t, map[string]string{"notes.txt": "one\n"}, nil, nil, func(lab *verifyLab) {
		writeIn(t, lab.worktree, "notes.txt", "the agent's\n")
		writeIn(t, lab.worktree, "new.txt", "the agent's new file\n")
	})
	r.aborted(t)
	r.holds(t, "notes.txt", "the agent's\n")
	r.holds(t, "new.txt", "the agent's new file\n")
	r.says(t, "uncommitted changes in new.txt", "the edits made meanwhile to notes.txt")
	if strings.Contains(r.notice.Why, "waits in the worktree") {
		t.Errorf("the notice says a rebase waits: %q", r.notice.Why)
	}
}

// ADR-0428 §5: the edits come back whatever diff and apply settings the
// host's git has, which change what git diff prints and git apply writes.
func TestLandSyncKeepsEditsWhateverTheHostsGitSettings(t *testing.T) {
	t.Parallel()
	r := keptEditSync(t, map[string]string{"notes.txt": keptEditLines("a", "t")}, nil, nil, func(lab *verifyLab) {
		for _, kv := range [][2]string{
			{"diff.external", "false"}, {"diff.noprefix", "true"}, {"diff.context", "0"}, {"diff.renames", "copies"},
			{"color.diff", "always"}, {"apply.whitespace", "fix"}, {"core.autocrlf", "true"}, {"core.safecrlf", "warn"},
		} {
			runGit(t, lab.repo.Root, "config", kv[0], kv[1])
		}
		writeIn(t, lab.worktree, "notes.txt", strings.ReplaceAll(keptEditLines("a", "the agent's  "), "\n", "\r\n"))
	})
	r.holds(t, "notes.txt", strings.ReplaceAll(keptEditLines("a", "the agent's  "), "\n", "\r\n"))
	if !r.notice.Aborted || len(r.patches(t)) != 0 {
		t.Errorf("the edit was not put back: %+v", r.notice)
	}
}

// git diff --raw names a path in conflict as unmerged and may name it again
// as changed; neither is an edit to keep, and a list it cannot read is an
// error, not an empty list.
func TestLandSyncKeepsNoPathInConflict(t *testing.T) {
	t.Parallel()
	raw := ":000000 100644 0000000 0000000 U\x00c.txt\x00:100644 100644 1111111 0000000 M\x00c.txt\x00:100644 000000 1111111 0000000 D\x00 a b\x00"
	if got, err := landSyncEdited([]byte(raw)); err != nil || !slices.Equal(got, []string{" a b"}) {
		t.Errorf("edited: %q %v", got, err)
	}
	if got, err := landSyncEdited(nil); err != nil || len(got) != 0 {
		t.Errorf("no edit: %q %v", got, err)
	}
	for _, bad := range []string{"warning: x\x00a\x00", ":100644 100644 1 0 M\x00"} {
		if got, err := landSyncEdited([]byte(bad)); err == nil {
			t.Errorf("%q read as %q", bad, got)
		}
	}
}

// ADR-0428 §5: the story's container writes the folder the patches go in. A
// link it left there is not followed out of the folder: nothing is written
// where it leads, and the rebase waits with the edit in place.
func TestLandSyncKeepsNoPatchThroughAContainersLink(t *testing.T) {
	t.Parallel()
	outside := t.TempDir()
	r := keptEditSync(t, map[string]string{"notes.txt": "one\n"}, nil, nil, func(lab *verifyLab) {
		writeIn(t, lab.worktree, "notes.txt", "the agent's\n")
		dir := landSyncEditsDir(lab.repo.Root, lab.story)
		if err := errors.Join(os.MkdirAll(filepath.Dir(dir), 0o700), os.Symlink(outside, dir)); err != nil {
			t.Error(err)
		}
	})
	if left, err := os.ReadDir(outside); err != nil || len(left) != 0 {
		t.Errorf("written outside the story's folder: %v %v", left, err)
	}
	if !storygit.RebaseInProgress(execx.System{}, r.lab.worktree) {
		t.Error("the rebase was aborted")
	}
	r.holds(t, "notes.txt", "the agent's\n")
	r.says(t, "flai did not abort the rebase, so it waits in the worktree: ")
}
