package serve

import (
	"bytes"
	"crypto/rand"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/harness"
	"github.com/bytepunx/system-flow/flai/internal/itemedit"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
)

// The edits a stopped sync of a landing keeps (ADR-0428 §5). git rebase
// --abort resets every tracked file, so an edit the story's agent made since
// the pass found its worktree clean would be lost. The pass takes each such
// edit as a diff and writes it as a patch before it aborts, applies the diffs
// to the worktree after, and removes the patches that applied. It applies
// diffs and not whole files, since the agent edited a file as the rebase had
// it, which may hold main's lines. An edit to a path in conflict cannot be
// told from git's own conflict text, and is lost.

// landSyncEdit is the agent's edit to one tracked file while a sync ran.
type landSyncEdit struct {
	path  string // as git names it, from the worktree's root
	patch []byte // git's diff from the index to the worktree
	file  string // where the patch is kept
	kept  string // the same, from the story's agent cache folder
}

// landSyncEditsDir is where the patches of story's edits are kept, each
// sync's in a folder of its own. It is in the story's agent cache folder,
// which its container mounts, so that its agent can read them there too, and
// which flai host prune removes only once the story is finished.
func landSyncEditsDir(root, story string) string {
	return filepath.Join(harness.ContainerCache(root, story), landSyncEditsName)
}

// landSyncEditsName is that folder's name.
const landSyncEditsName = "sync-edits"

// abort aborts the rebase story's sync stopped at in worktree, with the
// agent's edits kept across it, and says in n.Why what is not as the sync
// left it: the edits put back and the patches kept, or why the rebase still
// waits. With no edit, and an abort that went through, it says nothing. An
// edit that can be neither taken nor kept leaves the rebase waiting.
func (s *landSyncPass) abort(git execx.Runner, story, worktree, branch string, n *itemedit.SyncNotice) {
	p := s.p
	edits, err := takeLandSyncEdits(git, worktree)
	if err == nil {
		err = s.keepEdits(story, edits)
	}
	if err != nil {
		n.Why = fmt.Sprintf("flai did not abort the rebase, so it waits in the worktree: the abort would undo any edit made there meanwhile, and flai could not keep them: %v", err)
		return
	}
	err = storygit.AbortRebase(git, worktree, branch)
	if err != nil {
		failed := ""
		if storygit.RebaseInProgress(git, worktree) {
			failed = "flai could not abort the rebase, so it waits in the worktree"
		} else if head, herr := git.Run(worktree, "git", "symbolic-ref", "--quiet", "--short", "HEAD"); herr != nil || strings.TrimSpace(head) != branch {
			failed = "flai's abort of the rebase did not put the branch back"
		}
		if failed != "" {
			n.Why = fmt.Sprintf("%s: %v", failed, err)
			for _, e := range edits {
				n.Why += fmt.Sprintf("; a copy of the edit made meanwhile to %s is in %s", e.path, e.file)
			}
			return
		}
	}
	back, left := s.putEditsBack(git, story, worktree, edits)
	s.finishAborted(story)
	n.Aborted = true
	if err == nil && len(edits) == 0 {
		return
	}
	n.Why = "flai aborted it, so the branch is as it was"
	if err != nil {
		// the abort went through, and only files the agent made are in the way
		n.Why += fmt.Sprintf(", but %v", err)
	}
	if len(back) > 0 {
		n.Why += "; flai put back, not staged, the edits made meanwhile to " + strings.Join(back, ", ")
	}
	for _, e := range left {
		n.Why += fmt.Sprintf("; the edit made meanwhile to %s did not apply over the branch's own version, so the file stays as the branch has it and the edit is kept in %s", e.path, e.file)
	}
	if len(edits) == 0 {
		return
	}
	n.Why += "; look at each of these files before you go on"
	p.o.Logger.Info("edits made while a story in progress was synced kept across the abort", "component", "serve", "root", p.e.Root, "story", story, "put_back", len(back), "patches_kept", len(left))
}

// takeLandSyncEdits reads the edits in worktree's tracked files that are not
// staged, but for the paths in conflict, each as a diff of its own, so that
// one that does not apply later keeps none of the others from it.
func takeLandSyncEdits(git execx.Runner, worktree string) ([]landSyncEdit, error) {
	tmp, err := os.MkdirTemp("", "flai-sync-edits-")
	if err != nil {
		return nil, fmt.Errorf("make a folder for git's diff: %w", err)
	}
	defer func() { _ = os.RemoveAll(tmp) }()
	out := filepath.Join(tmp, "diff")
	raw, err := landSyncDiff(git, worktree, out, "--raw", "-z")
	if err != nil {
		return nil, fmt.Errorf("list the edited files in %s: %w", worktree, err)
	}
	paths, err := landSyncEdited(raw)
	if err != nil {
		return nil, fmt.Errorf("list the edited files in %s: %w", worktree, err)
	}
	var edits []landSyncEdit
	for _, path := range paths {
		patch, err := landSyncDiff(git, worktree, out, "--binary", "--full-index", "--unified=3", "--src-prefix=a/", "--dst-prefix=b/", "--", path)
		if err != nil {
			return nil, fmt.Errorf("take the edit to %s in %s: %w", path, worktree, err)
		}
		if len(patch) > 0 { // none when the agent undid it since the list
			edits = append(edits, landSyncEdit{path: path, patch: patch})
		}
	}
	return edits, nil
}

// landSyncDiff is git's diff from the index to worktree, with args, whatever
// diff settings the host's git has. git writes it to the file out, since a
// Runner trims what it reads and joins git's warnings to it, and a patch
// needs its bytes whole.
func landSyncDiff(git execx.Runner, worktree, out string, args ...string) ([]byte, error) {
	args = append([]string{"--literal-pathspecs", "-c", "diff.autoRefreshIndex=true", "diff", "--output=" + out,
		"--no-ext-diff", "--no-textconv", "--no-color", "--no-renames", "--no-relative", "--ignore-submodules=all"}, args...)
	if _, err := git.Run(worktree, "git", args...); err != nil {
		return nil, err
	}
	return os.ReadFile(out)
}

// landSyncEdited are the paths raw, git diff --raw -z with no renames, names,
// but for those in conflict, which it may name twice.
func landSyncEdited(raw []byte) ([]string, error) {
	if len(raw) == 0 {
		return nil, nil
	}
	fields := strings.Split(string(bytes.TrimSuffix(raw, []byte{0})), "\x00")
	var paths, conflicts []string
	for i := 0; i < len(fields); i += 2 {
		if !strings.HasPrefix(fields[i], ":") || i+1 == len(fields) {
			return nil, fmt.Errorf("git diff --raw gave %q, which names no file", fields[i])
		}
		if strings.HasSuffix(fields[i], " U") {
			conflicts = append(conflicts, fields[i+1])
		} else {
			paths = append(paths, fields[i+1])
		}
	}
	return slices.DeleteFunc(paths, func(path string) bool { return slices.Contains(conflicts, path) }), nil
}

// keepEdits writes each of story's edits as a patch, in a new folder under
// landSyncEditsDir, so that none is lost should flai serve die before it is
// back in the worktree and no patch kept earlier is overwritten. When one
// cannot be written it leaves none. The story's container writes the folder
// above too, so a link it left there is not followed out of it.
func (s *landSyncPass) keepEdits(story string, edits []landSyncEdit) error {
	if len(edits) == 0 {
		return nil
	}
	cache := harness.ContainerCache(s.p.e.Root, story)
	if err := os.MkdirAll(cache, 0o700); err != nil {
		return fmt.Errorf("make the folder for the patches of them: %w", err)
	}
	root, err := os.OpenRoot(cache)
	if err != nil {
		return fmt.Errorf("make the folder for the patches of them: %w", err)
	}
	defer func() { _ = root.Close() }()
	dir := filepath.Join(landSyncEditsName, s.p.o.Now().UTC().Format("20060102T150405Z")+"-"+rand.Text())
	if err := root.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("make the folder for the patches of them: %w", err)
	}
	for i := range edits {
		e := &edits[i]
		e.kept = filepath.Join(dir, fmt.Sprintf("%d.patch", i+1))
		e.file = filepath.Join(cache, e.kept)
		if err := root.WriteFile(e.kept, e.patch, 0o600); err != nil {
			_ = root.RemoveAll(dir)
			return fmt.Errorf("write the edit to %s as a patch: %w", e.path, err)
		}
	}
	return nil
}

// putEditsBack applies each of story's edits to worktree, and not to its
// index, and removes the patch of one that applied. It answers the paths of
// those and the edits that did not apply, whose files are as they were and
// whose patches stay.
func (s *landSyncPass) putEditsBack(git execx.Runner, story, worktree string, edits []landSyncEdit) (back []string, left []landSyncEdit) {
	if len(edits) == 0 {
		return nil, nil
	}
	p := s.p
	root, rerr := os.OpenRoot(harness.ContainerCache(p.e.Root, story))
	if rerr == nil {
		defer func() { _ = root.Close() }()
	}
	remove := func(name string) error {
		if rerr != nil {
			return rerr
		}
		return root.Remove(name)
	}
	for _, e := range edits {
		if _, err := git.RunInput(worktree, "git", string(e.patch), "apply", "--whitespace=nowarn", "--no-ignore-whitespace", "-"); err != nil {
			p.o.Logger.Warn("edit made while a story in progress was synced did not apply after the abort; its patch is kept", "component", "serve", "root", p.e.Root, "story", story, "path", e.path, "patch", e.file, "err", err.Error())
			left = append(left, e)
			continue
		}
		back = append(back, e.path)
		if err := remove(e.kept); err != nil {
			p.o.Logger.Warn("patch of an edit put back not removed", "component", "serve", "root", p.e.Root, "story", story, "patch", e.file, "err", err.Error())
		}
	}
	// each goes only when nothing is left in it
	_ = remove(filepath.Dir(edits[0].kept))
	_ = remove(landSyncEditsName)
	return back, left
}
