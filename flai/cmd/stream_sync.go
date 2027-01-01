package cmd

import (
	"fmt"
	"io"
	"path"
	"strings"

	"github.com/bytepunx/system-flow/flai/internal/serve"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
	"github.com/bytepunx/system-flow/flai/internal/upgrade"
	"github.com/bytepunx/system-flow/flai/internal/workflow"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// flai stream sync runs storygit.Sync, the rebase and the checks after it
// (ADR-0069, S-0131, ADR-0046), and prints what it answers.

// syncStoppedFrom is the stop a sync's result describes, for the report it
// prints and the error it exits with.
func syncStoppedFrom(res storygit.SyncResult) *syncStopped {
	return &syncStopped{
		Story: res.Story, Base: res.Base, Worktree: res.Worktree, Uncommitted: res.Uncommitted,
		RebaseInProgress: res.RebaseInProgress(), Found: res.Stopped == storygit.StopRebaseInProgress,
		Conflicts: res.Conflicts, Said: res.RebaseError, Continue: res.Continue, Abort: res.Abort, AbortUnsafe: res.AbortUnsafe != "",
		Merge: res.Merge, MergerOff: res.MergerOff,
	}
}

// mergerCanRun says whether the merger can run for repo's project now, and
// why not (ADR-0400 §1, §6): serve.MergerCanRun over flai serve's options on
// this host, or the test's answer.
func (a *app) mergerCanRun(repo *workitem.Repo) (bool, string) {
	return a.mergerCanAt(mainRootOf(repo))
}

// mergerCanAt is mergerCanRun for the project whose main checkout is root,
// as the MCP server's task_done asks it.
func (a *app) mergerCanAt(root string) (bool, string) {
	if a.mergerCan != nil {
		return a.mergerCan(root)
	}
	return serve.MergerCanRun(a.serveOptions(), root)
}

// syncMerger is the merger a sync of story id's branch hands a stop on
// conflicts to while it can run, and through which it continues the rebase
// once every file of the story's rebase merge is approved (ADR-0400); by
// records who recorded a stop.
func (a *app) syncMerger(repo *workitem.Repo, id, by string) *storygit.Merger {
	return upgrade.SyncMerger(a.runner, mainRootOf(repo), id, repo.WorktreePath(id), by, a.now, func() (bool, string) { return a.mergerCanRun(repo) })
}

// rebasedLine says that the sync rebased the branch onto the main branch,
// and that it did so by continuing the rebase whose stop the agent resolved
// and staged, or whose rebase merge was approved, when it did (ADR-0294,
// ADR-0400).
func rebasedLine(res storygit.SyncResult) string {
	if res.Resumed && res.MergeFinished == storygit.MergeCompleted {
		return fmt.Sprintf("%s is rebased onto %s: the sync continued the rebase whose rebase merge was approved, and finished the merge (ADR-0400)", res.Branch, res.Base)
	}
	if res.Resumed {
		return fmt.Sprintf("%s is rebased onto %s: the sync continued the rebase whose stop you resolved", res.Branch, res.Base)
	}
	return fmt.Sprintf("%s is rebased onto %s", res.Branch, res.Base)
}

// mergedWhat is what a merge of p kept from both sides: an issue file's
// instances (ADR-0126), and a shared markdown file's sections (ADR-0175).
func mergedWhat(p string) string {
	if path.Base(path.Dir(p)) == "issues" && strings.HasPrefix(path.Base(p), "I-") {
		return "instances"
	}
	return "sections"
}

// printSyncChecks says, one line each, the files the rebase merged, issue
// files by their instances and the shared markdown files by their sections
// (ADR-0175), the generated files it wrote again at the branch's head
// (ADR-0286), the changelogs whose lines it put back under "## Unreleased"
// (ADR-0257), the files it took the branch's copy of an import out of
// (ADR-0437), the issues it folded (ADR-0126), the files whose lint it fixed (S-0367),
// each sub-project install it ran in the worktree, with the command to run by
// hand for one that failed (ADR-0354),
// why the trial merge did not run or did not run to its end (I-0272),
// how story's branch merges with the other open branches, with the
// conversation that tells a conflicting pair and the old conflict thread a
// clean pair resolved, and what it changed outside the story's claim. It reads
// the branches' states on the baseline workflow; printSyncChecksOn reads them
// on a repository's own.
func printSyncChecks(w io.Writer, story *workitem.Item, res storygit.SyncResult) {
	printSyncChecksOn(w, workflow.Baseline(), story, res)
}

// printSyncChecksOn is printSyncChecks with each branch's state read on wf: a
// state that waits reads "in" before its name (ADR-0301).
func printSyncChecksOn(w io.Writer, wf workflow.Workflow, story *workitem.Item, res storygit.SyncResult) {
	mine := storyBranch(story.ID)
	if res.MergeFinished != "" && !res.Resumed {
		fmt.Fprintf(w, "%s's rebase merge was open with no rebase waiting in %s, so the sync finished it as %s (ADR-0400)\n", story.ID, res.Worktree, res.MergeFinished)
	}
	for _, p := range res.Merged {
		fmt.Fprintf(w, "merged %s: kept both sides' %s\n", p, mergedWhat(p))
	}
	for _, p := range res.RegeneratedAtHead {
		fmt.Fprintf(w, "wrote %s again at the branch's head and committed it (ADR-0286)\n", p)
	}
	for _, p := range res.Changelogs {
		fmt.Fprintf(w, "put the branch's changelog lines under ## Unreleased in %s and committed it\n", p)
	}
	for _, p := range res.Imports {
		fmt.Fprintf(w, "took the branch's copy of an import %s has too out of %s and committed it (ADR-0437)\n", res.Base, p)
	}
	for _, f := range res.Folded {
		fmt.Fprintf(w, "folded %s into %s\n", f.From, f.Into)
	}
	if len(res.Fixed) > 0 {
		fmt.Fprintf(w, "fixed the lint of %s and committed it: %s\n", plural(len(res.Fixed), "file"), strings.Join(res.Fixed, ", "))
	}
	for _, r := range res.Installs {
		if r.OK {
			fmt.Fprintf(w, "installed %s: %s\n", r.Project, storygit.CommandLine(r.Command))
		} else {
			fmt.Fprintln(w, r.FailedLine())
		}
	}
	if res.TrialMergeSkipped != "" {
		fmt.Fprintf(w, "no trial merge with the other open story branches: %s\n", res.TrialMergeSkipped)
	}
	if res.TrialMergeFailed != "" {
		fmt.Fprintf(w, "the trial merge with the other open story branches did not run to its end: %s; a conflict with a branch it did not merge goes unfound until a sync runs it\n", res.TrialMergeFailed)
	}
	for _, b := range res.Branches {
		state := strings.ReplaceAll(b.Status, "-", " ")
		if workitem.IsKind(wf, b.Status, workflow.KindWaiting) {
			state = "in " + state
		}
		if b.Clean {
			resolved := ""
			if b.Thread != "" {
				resolved = "; resolved " + b.Thread
			}
			fmt.Fprintf(w, "%s merges cleanly with %s (%s)%s\n", mine, b.Branch, state, resolved)
			continue
		}
		see := ""
		if b.Conversation != "" {
			see = "; see " + b.Conversation
		}
		fmt.Fprintf(w, "%s conflicts with %s (%s) in %s%s\n", mine, b.Branch, state, strings.Join(b.Conflicts, ", "), see)
	}
	if len(res.Outside) > 0 {
		fmt.Fprintf(w, "%s changed %s outside %s's touches: %s\n", mine, plural(len(res.Outside), "path"), story.ID, strings.Join(res.Outside, ", "))
		fmt.Fprintf(w, "widen them so that stories that overlap wait: flai touches %s --add %s\n", story.ID, strings.Join(res.Outside, " "))
	}
}
