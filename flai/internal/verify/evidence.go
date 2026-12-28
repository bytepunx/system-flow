package verify

import (
	"errors"
	"fmt"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// EvidenceCheck is the move's workitem.EvidenceCheck in project, reading git
// with r in the story's worktree (ADR-0404 §4): an entry's commit holds while
// it is the worktree's HEAD or an ancestor of it, and its files while the
// branch still changes each against the main branch. It is nil with no
// runner, and judges nothing of a story with no worktree or no branch. What
// the branch changes is read once a story, however many entries it judges.
// An entry that names a task is the criteria-ticked rule's to judge
// (ADR-0404 §5): it holds here, with git asked nothing.
func EvidenceCheck(r execx.Runner, project *workitem.Repo) workitem.EvidenceCheck {
	if r == nil {
		return nil
	}
	branches := map[string]*evidenceBranch{}
	return func(story string, e workitem.Evidence) (string, error) {
		if e.Task != "" {
			return "", nil
		}
		b, ok := branches[story]
		if !ok {
			var err error
			if b, err = readEvidenceBranch(r, project, story); err != nil {
				return "", err
			}
			branches[story] = b
		}
		if b == nil {
			return "", nil
		}
		var why []string
		if e.Commit != "" {
			w, err := b.commit(r, e.Commit)
			if err != nil {
				return "", err
			}
			if w != "" {
				why = append(why, w)
			}
		}
		if w := b.files(e.Files); w != "" {
			why = append(why, w)
		}
		return strings.Join(why, ", and "), nil
	}
}

// evidenceBranch is a story's branch as its evidence is judged against it:
// the branch's name, its worktree, and the paths it changes against the
// main branch.
type evidenceBranch struct {
	branch, worktree string
	changed          []string
}

// readEvidenceBranch reads story's branch, nil when the story has no
// worktree or no branch.
func readEvidenceBranch(r execx.Runner, project *workitem.Repo, story string) (*evidenceBranch, error) {
	worktree := project.WorktreePath(story)
	root := mainRoot(project)
	branch := storygit.Branch(story)
	if !isDir(worktree) || !storygit.BranchExists(r, root, branch) {
		return nil, nil
	}
	base, err := storygit.MainBranch(r, root)
	if err != nil {
		return nil, fmt.Errorf("find the main branch %s's evidence names files changed against: %w", branch, err)
	}
	changed, err := committedChanges(r, worktree, base)
	if err != nil {
		return nil, err
	}
	return &evidenceBranch{branch: branch, worktree: worktree, changed: changed}, nil
}

// committedChanges are the paths the commits of the checkout at dir changed
// since it left base, sorted: a file deleted among them, and a rename as both
// of its paths, so that evidence naming a file the story removed or moved
// holds. What is not committed is no commit's evidence, and is left out.
func committedChanges(r execx.Runner, dir, base string) ([]string, error) {
	out, err := r.Run(dir, "git", "diff", "--name-only", "--no-renames", base+"...HEAD")
	if err != nil {
		return nil, fmt.Errorf("list what %s changed against %s; check that %s is a branch of its repository: %w", dir, base, base, err)
	}
	var changed []string
	for _, line := range strings.Split(out, "\n") {
		if p := unquote(line); p != "" {
			changed = append(changed, p)
		}
	}
	slices.Sort(changed)
	return slices.Compact(changed), nil
}

// commit is why evidence naming commit no longer holds: "" while it is the
// head of the branch's worktree or an ancestor of it. A commit git does not
// know there is stale too; an error is git failing otherwise.
func (b *evidenceBranch) commit(r execx.Runner, commit string) (string, error) {
	if _, err := r.Run(b.worktree, "git", "rev-parse", "--verify", "--quiet", commit+"^{commit}"); err != nil {
		return fmt.Sprintf("names commit %s, which %s does not have", shortHash(commit), b.branch), nil //nolint:nilerr // a commit git does not find is evidence that no longer holds
	}
	_, err := r.Run(b.worktree, "git", "merge-base", "--is-ancestor", commit, "HEAD")
	var exit *exec.ExitError
	switch {
	case err == nil:
		return "", nil
	case errors.As(err, &exit) && exit.ExitCode() == 1:
		return fmt.Sprintf("names commit %s, which is not %s's head or an ancestor of it", shortHash(commit), b.branch), nil
	}
	return "", fmt.Errorf("tell whether commit %s is in the history of %s's head in %s: %w; check that git can read the worktree", shortHash(commit), b.branch, b.worktree, err)
}

// files is why evidence naming files no longer holds: "" while the branch
// changes each of them against the main branch.
func (b *evidenceBranch) files(files []string) string {
	var gone []string
	for _, f := range files {
		if !slices.Contains(b.changed, path.Clean(filepath.ToSlash(f))) {
			gone = append(gone, f)
		}
	}
	if len(gone) == 0 {
		return ""
	}
	return fmt.Sprintf("names %s, which %s no longer changes against the main branch", strings.Join(gone, ", "), b.branch)
}
