package cmd

import (
	"context"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/bytepunx/system-flow/flai/internal/gitver"
	"github.com/bytepunx/system-flow/flai/internal/issues"
	"github.com/bytepunx/system-flow/flai/internal/preview"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
	"github.com/bytepunx/system-flow/flai/internal/verify"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// Story branches (ADR-0019): each story is worked on story/S-nnnn in a git
// worktree under .flai-cache/worktrees; wip/ stays in the main checkout so
// the board is live. stream open creates the branch, stream sync rebases it
// onto the main branch, accept merges it and removes the worktree. What is
// only read of them is in storygit, which flai serve's reads share (S-0159);
// these run it with the command's runner.

func storyBranch(id string) string { return storygit.Branch(id) }

func (a *app) inGitWorkTree(root string) bool { return storygit.InWorkTree(a.runner, root) }

func (a *app) mainBranch(mainRoot string) (string, error) {
	return storygit.MainBranch(a.runner, mainRoot)
}

func (a *app) branchExists(root, branch string) bool {
	return storygit.BranchExists(a.runner, root, branch)
}

// openStoryBranch checks story/<id> out in a worktree with storygit.Open,
// with the command's runner, logger, and worktrees.relative_paths. Before it
// cuts a new branch from the main branch it commits the main checkout's
// uncommitted issues the story remediates there (ADR-0352).
func (a *app) openStoryBranch(repo *workitem.Repo, id string, fromRemote bool) (storygit.Opened, error) {
	log := a.logger()
	return storygit.Open(storygit.OpenOptions{Runner: a.runner, Repo: repo, Story: id, FromRemote: fromRemote, RelativePaths: a.relativeWorktrees, Log: log,
		BeforeNew: issues.BeforeNewBranch(a.runner, repo, id, log.Info, log.Warn)})
}

// relativeWorktrees reports whether to link a new worktree with relative
// paths: only when the operator set worktrees.relative_paths, and only with
// a git that understands them. The git version never turns it on by itself
// (ADR-0022); with the key on and an older git an ordinary worktree is made,
// which the dashboard's host-path mount covers.
func (a *app) relativeWorktrees() bool {
	cfg, _, err := a.loadConfig()
	if err != nil || !cfg.Worktrees.RelativePaths {
		return false
	}
	v, err := gitver.Installed(a.runner)
	if err != nil {
		a.logger().Warn("git version unreadable, creating an ordinary worktree", "component", "git", "setting", "worktrees.relative_paths", "err", err)
		return false
	}
	if !v.AtLeast(gitver.RelativeWorktrees) {
		a.logger().Warn("git is too old for relative worktree paths, creating an ordinary worktree", "component", "git", "setting", "worktrees.relative_paths", "git", v.String(), "needs", gitver.RelativeWorktrees.String())
		return false
	}
	return true
}

// syncStopped is a sync that did not rebase the story branch (ADR-0069):
// refused over uncommitted changes or a rebase already in progress, or
// stopped on conflicts. It names each path and how to continue or abort, so
// an agent never has to work out a rebase by hand and no work is lost.
type syncStopped struct {
	Story    string
	Base     string
	Worktree string // relative to the main checkout
	// Uncommitted is set when the sync was refused over uncommitted changes;
	// nothing was touched.
	Uncommitted []string
	// RebaseInProgress is set when a rebase waits in the worktree, whether
	// this sync stopped it or found it.
	RebaseInProgress bool
	// Found is set when the rebase was in progress before this sync, which
	// refused to touch it.
	Found     bool
	Conflicts []string
	// Said is what git said when it stopped this sync's rebase with no path
	// in conflict (I-0272).
	Said     string
	Continue string
	Abort    string // "" when there is nothing to abort
	// AbortUnsafe is set when git cannot update the branch's ref in the
	// worktree, so git rebase --abort alone leaves HEAD detached and Abort
	// names the way back (I-0272).
	AbortUnsafe bool
	// Merge is the story's rebase merge the merger has, when the sync handed
	// the stop to it or found the merge waiting on files not approved
	// (ADR-0400); the rebase waits for it, not for the agent.
	Merge *storygit.MergeReport
	// MergerOff is why the stop on conflicts was left to the agent and not
	// handed to the merger (ADR-0400 §6).
	MergerOff string
}

// headline says why the branch was not synced, with what names the paths:
// the paths themselves for the one-line error, a count for the report.
func (s *syncStopped) headline(paths string) string {
	b := storyBranch(s.Story)
	switch {
	case s.Merge != nil && s.Found:
		return fmt.Sprintf("%s was not synced: the merger has the rebase waiting in %s, with %s not approved yet", b, s.Worktree, paths)
	case s.Merge != nil:
		return fmt.Sprintf("%s was not synced: the rebase onto %s stopped on conflicts in %s, which the merger has", b, s.Base, paths)
	case s.Found && paths != "":
		return fmt.Sprintf("%s was not synced: a rebase is already in progress in %s, with %s unresolved", b, s.Worktree, paths)
	case s.Found:
		return fmt.Sprintf("%s was not synced: a rebase is already in progress in %s", b, s.Worktree)
	case s.RebaseInProgress && s.Said != "":
		return storygit.GitStopHeadline(b, s.Base, s.Said)
	case s.RebaseInProgress && paths != "":
		return fmt.Sprintf("%s was not synced: the rebase onto %s stopped on conflicts in %s", b, s.Base, paths)
	case s.RebaseInProgress:
		return fmt.Sprintf("%s was not synced: the rebase onto %s stopped", b, s.Base)
	}
	return fmt.Sprintf("%s was not synced: its worktree %s has uncommitted changes in %s", b, s.Worktree, paths)
}

// Error is one short line, for the error a command exits with: why, the
// paths (at most ten), and the next step. A stop with nothing to resolve, one
// whose abort alone would leave HEAD detached (I-0272), and a rebase the sync
// found and refused, which it may not be able to continue (ADR-0294), give
// their steps in full.
func (s *syncStopped) Error() string {
	msg := s.headline(workitem.Shorten(s.paths(), 10))
	switch {
	case !s.RebaseInProgress:
		return msg + fmt.Sprintf("; commit them on %s, then sync again", storyBranch(s.Story))
	case s.Merge != nil:
		return msg + "; " + s.Continue
	case s.Said != "" || s.AbortUnsafe || s.Found:
		return msg + "; " + s.Continue + "; to abort: " + s.Abort
	}
	return msg + fmt.Sprintf("; in %s, resolve them, git add them, and run flai stream sync %s again, or git rebase --abort", s.Worktree, s.Story)
}

// Report is why, each path on a line of its own, the line that says the
// merger has the stop or why it does not (ADR-0400), and the steps to
// continue and abort, for flai stream sync to print.
func (s *syncStopped) Report() string {
	var b strings.Builder
	paths := s.paths()
	if len(paths) > 0 {
		b.WriteString(s.headline(plural(len(paths), "path")) + ":\n")
	} else {
		b.WriteString(s.headline("") + "\n")
	}
	for _, p := range paths {
		b.WriteString("  " + p + "\n")
	}
	if s.Merge != nil {
		b.WriteString(s.Merge.Line() + "\n")
	}
	if s.MergerOff != "" {
		b.WriteString("The merger does not have it: " + s.MergerOff + "\n")
	}
	b.WriteString("To continue: " + s.Continue + "\n")
	if s.Abort != "" {
		b.WriteString("To abort: " + s.Abort + "\n")
	}
	return b.String()
}

// paths is every path the stop names: uncommitted or conflicting.
func (s *syncStopped) paths() []string { return slices.Concat(s.Uncommitted, s.Conflicts) }

// nonNil is l, or an empty list for JSON's [] in place of null.
func nonNil(l []string) []string {
	if l == nil {
		return []string{}
	}
	return l
}

// syncStoryBranch rebases the story branch onto the main branch inside its
// worktree with storygit.Rebase, the rebase of flai stream sync without its
// checks (ADR-0069, ADR-0098), its lint fix included (S-0367). It answers
// the main branch's name and what the lint fix after the rebase left, nil
// when it did not run (S-0609). A refusal or a rebase left for the agent is
// a *syncStopped, with the conflicting paths when there are any.
func (a *app) syncStoryBranch(repo *workitem.Repo, id string) (base string, fixed *verify.FixOutcome, err error) {
	fix := func(dir string, paths []string) ([]string, error) {
		out, err := verify.CheckoutFixRemaining(context.Background(), dir, paths, a.logger())
		if err != nil {
			return nil, err
		}
		fixed = &out
		return out.Changed, nil
	}
	// the rebase reads only the story's ID
	res, err := storygit.Rebase(storygit.SyncOptions{Runner: a.runner, Repo: repo, Story: &workitem.Item{ID: id}, Now: a.now(), Files: issues.SyncFiles(repo, id, a.runner, a.now), Fix: fix, Log: a.logger()})
	if err != nil {
		return res.Base, nil, err
	}
	if !res.Synced {
		return res.Base, nil, syncStoppedFrom(res)
	}
	return res.Base, fixed, nil
}

// checkoutFix runs the fix commands of the tiers a story's worktree declares
// over the paths a sync gives it, as the lint fix after the rebase (S-0367).
func (a *app) checkoutFix(ctx context.Context) storygit.FixFunc {
	return func(dir string, paths []string) ([]string, error) {
		return verify.CheckoutFix(ctx, dir, paths, a.logger())
	}
}

// mergeStoryBranch brings a story's branch into the main branch: the
// worktree must be clean, the branch is rebased, fast-forwarded into main,
// and the worktree and branch are removed. refuse judges the commit that is
// about to land, once it is rebased, and what it refuses is not merged.
// Returns false when the story has no branch.
func (a *app) mergeStoryBranch(repo *workitem.Repo, id string, refuse func(commit string) error) (bool, error) {
	if !a.inGitWorkTree(repo.MainRoot) || !a.branchExists(repo.MainRoot, storyBranch(id)) {
		return false, nil
	}
	branch, path := storyBranch(id), repo.WorktreePath(id)
	hasWorktree, base := false, ""
	var fixed *verify.FixOutcome
	if _, err := os.Stat(path); err == nil {
		hasWorktree = true
		if st, _ := a.runner.Run(path, "git", "status", "--porcelain"); strings.TrimSpace(st) != "" {
			return false, fmt.Errorf("the worktree %s has uncommitted changes; commit them on %s (or discard them) before accepting", relPath(repo.MainRoot, path), branch)
		}
		if base, fixed, err = a.syncStoryBranch(repo, id); err != nil {
			return false, err
		}
	}
	// a conflict git-added unresolved must not reach main (S-0253, I-0066)
	if err := a.refuseConflictMarkers(repo, id); err != nil {
		return false, err
	}
	// nor lint the fix after the rebase left (S-0367, TH-0413), as its exit
	// says (S-0609)
	if hasWorktree {
		if err := a.refuseUnfixedBranch(repo, id, base, fixed); err != nil {
			return false, err
		}
	}
	// the commit judged is the one merged, whatever is added to the branch
	// meanwhile (ADR-0433 §7)
	head, err := a.branchHead(repo.MainRoot, branch)
	if err != nil {
		return false, fmt.Errorf("%s is not merged: %w", branch, err)
	}
	if err := refuse(head); err != nil {
		return false, err
	}
	if _, err := a.runner.Run(repo.MainRoot, "git", "merge", "--ff-only", "--quiet", head); err != nil {
		return false, fmt.Errorf("merge %s into the main branch: %w", branch, err)
	}
	now, err := a.branchHead(repo.MainRoot, branch)
	if err != nil {
		return false, acceptAgain(id, fmt.Errorf("%s is merged at %s, and kept with its worktree, since %w: accept %s again once git can read it, which finds the merge", branch, short(head), err, id))
	}
	if now != head {
		return false, acceptAgain(id, fmt.Errorf("%s is merged at %s, and was changed meanwhile, so it and its worktree are kept: accept %s again, which judges and merges what was added", branch, short(head), id))
	}
	if hasWorktree {
		if _, err := a.runner.Run(repo.MainRoot, "git", "worktree", "remove", path); err != nil {
			return false, err
		}
	}
	// -D, not -d: main now holds the branch, but a branch flai serve pushed
	// tracks an upstream the rebase left behind, which -d checks (I-0204).
	// An acceptance run again from here fast-forwards nothing and goes on.
	if out, err := a.runner.Run(repo.MainRoot, "git", "branch", "-D", branch); err != nil {
		return false, fmt.Errorf("%s is fast-forwarded into the main branch, but git could not delete it (%s): delete it with git branch -D %s, then run flai accept %s again, which finds the merge and makes no second one", branch, gitSaid(out, err), branch, id)
	}
	a.logger().Info("story branch merged", "component", "git", "branch", branch)
	return true, nil
}

// branchHead is the full hash of the commit branch is at, by its full name,
// so that a tag of the same name is not taken for it.
func (a *app) branchHead(root, branch string) (string, error) {
	out, err := a.runner.Run(root, "git", "rev-parse", "--verify", "--quiet", "refs/heads/"+branch+"^{commit}")
	if head := strings.TrimSpace(out); err == nil && head != "" {
		return head, nil
	}
	return "", fmt.Errorf("git cannot read the head of %s: %s", branch, gitSaid(out, err))
}

// refuseConflictMarkers refuses a story branch any of whose files added or
// changed against the main branch carries a merge conflict marker, naming
// each path and line, by the check the acceptance preview reports by
// (S-0253, S-0276, I-0066). It runs after the sync, so it reads the branch
// as it will be merged.
func (a *app) refuseConflictMarkers(repo *workitem.Repo, id string) error {
	msg, err := preview.ConflictMarkers(a.runner, repo, id)
	if err != nil || msg == "" {
		return err
	}
	return errors.New(msg)
}
