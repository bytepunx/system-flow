package storygit

import (
	"fmt"
	"strings"
)

// A rebase of a story's branch that stops on conflicts flai cannot settle
// goes to the merger while it can run (ADR-0400): the sync records the stop
// as the story's rebase merge, leaves the rebase waiting, and continues it
// once every file of the merge is approved. Package upgrade keeps the merge
// and imports this package, so the sync reaches it through a Merger's funcs.

// How a rebase merge a sync found open ended, as SyncResult.MergeFinished
// says it; the words package upgrade's FinishRebase takes.
const (
	MergeCompleted = "completed" // the rebase finished
	MergeAborted   = "aborted"   // the rebase was aborted
)

// Merger is how a sync hands a stop on conflicts to the merger and reads the
// story's rebase merge back (ADR-0400); upgrade.SyncMerger makes one. A nil
// Merger in SyncOptions keeps the sync's behaviour from before it: every stop
// is the agent's.
type Merger struct {
	// CanRun says whether the merger can run for the project now, and why
	// not, in words that end with what turns it on (ADR-0400 §1, §6).
	CanRun func() (bool, string)
	// Record records the stop waiting in the story's worktree as the story's
	// rebase merge, or as the next round of the one open for the same
	// rebase, and answers it.
	Record func() (MergeState, error)
	// Open reads the story's open rebase merge, after sending back to
	// pending each approved file changed in the worktree since; ok is false
	// when none is open.
	Open func() (st MergeState, ok bool, err error)
	// Stage stages every file of the merge in the story's worktree, once
	// every file is approved, so that the stop is resolved (ADR-0294).
	Stage func() error
	// Finish ends the story's open rebase merge as outcome, MergeCompleted
	// or MergeAborted.
	Finish func(outcome string) error
}

// MergeState is what a sync reads of a story's rebase merge.
type MergeState struct {
	Round   int      // the stop's round in the rebase, from 1
	Main    string   // the commit of main the rebase replays the branch onto
	Files   []string // the paths the round's stop left unmerged
	Pending []string // those not approved yet
}

// MergeReport is the story's rebase merge the merger has, as a sync's result
// names it (ADR-0400 §5).
type MergeReport struct {
	Story string `json:"story"`
	Round int    `json:"round"`
	// Recorded is whether this sync recorded the stop; false when it found
	// the merge open, waiting on files not approved yet.
	Recorded bool     `json:"recorded"`
	Files    []string `json:"files"`
	Pending  []string `json:"pending"`
	// Status is the command that shows the merge's files and blocks.
	Status string `json:"status"`
}

// MergeStatus is the command that shows story's rebase merge.
func MergeStatus(story string) string { return "flai upgrade status --story " + story }

// mergeReport is st as a sync's result names it.
func mergeReport(story string, st MergeState, recorded bool) *MergeReport {
	return &MergeReport{Story: story, Round: st.Round, Recorded: recorded, Files: nonEmpty(st.Files), Pending: nonEmpty(st.Pending), Status: MergeStatus(story)}
}

// nonEmpty is l, or an empty list for JSON's [] in place of null.
func nonEmpty(l []string) []string {
	if l == nil {
		return []string{}
	}
	return l
}

// Line is the one line that says the merger has the story's rebase merge
// and what waits, which the reports of flai stream sync and task_done print
// and scripts/close-out.sh repeats when it stops on it.
func (m *MergeReport) Line() string {
	waits := "every file is approved"
	if n := len(m.Pending); n > 0 {
		waits = fmt.Sprintf("%d of %d files wait: %s", n, len(m.Files), strings.Join(m.Pending, ", "))
	}
	return fmt.Sprintf("The merger has it: %s's rebase merge, round %d, %s; %s shows them", m.Story, m.Round, waits, m.Status)
}

// mergerContinue is the step a stop handed to the merger tells the agent:
// to leave the worktree's conflicting paths to the merger, who settles them,
// and the operator, who settles a block it leaves open, and to sync again
// once every file is approved, which continues the rebase (ADR-0400 §4).
func mergerContinue(o SyncOptions, res SyncResult) string {
	id := o.Story.ID
	return fmt.Sprintf("the merger settles the conflicts in %s and records each block with flai upgrade resolve --story %s, and the operator settles a block it leaves open with flai upgrade block --story %s; "+
		"%s shows what waits; once every file is approved, flai stages them, and %s continues the rebase; until then leave the conflicting paths alone and do not stage them",
		res.Worktree, id, id, MergeStatus(id), again(o))
}

// mergerWaits is the step a sync that found the story's rebase merge open,
// with files not approved, tells the agent (ADR-0400 §4).
func mergerWaits(o SyncOptions, pending []string) string {
	id := o.Story.ID
	return fmt.Sprintf("%d file(s) of %s's rebase merge are not approved yet: %s; the merger settles their blocks, and the operator settles a block it leaves open with flai upgrade block --story %s; "+
		"%s shows what waits; once every file is approved, run %s again, which continues the rebase",
		len(pending), id, strings.Join(pending, ", "), id, MergeStatus(id), again(o))
}

// handToMerger hands the stop on conflicts that *res describes, waiting in
// the story's worktree at path, to the merger, while o.Merger can run it
// (ADR-0400 §1): it records the stop as the story's rebase merge, and *res
// then names it and tells the agent what happens next. A stop whose every
// file flai's three-way merge settled at once needs no one: it stages them,
// and next is true, for the caller to continue the rebase. While the merger
// cannot run, or the stop cannot be recorded, *res says why in MergerOff and
// the stop is the agent's as before (ADR-0400 §6); a record that failed puts
// git's conflict back in each path, which it may have rewritten.
func handToMerger(o SyncOptions, path string, res *SyncResult) (next bool, err error) {
	m := o.Merger
	if m == nil {
		return false, nil
	}
	if ok, why := m.CanRun(); !ok {
		res.MergerOff = why
		return false, nil
	}
	id := o.Story.ID
	st, err := m.Record()
	if err != nil {
		res.MergerOff = "the stop could not be recorded for the merger: " + err.Error()
		o.Log.Warn("rebase stop not handed to the merger; it is left to the agent", "component", "git", "story", id, "err", err)
		if len(res.Conflicts) > 0 {
			args := append([]string{"checkout", "-m", "--"}, res.Conflicts...)
			if _, cerr := o.Runner.Run(path, "git", args...); cerr != nil {
				o.Log.Warn("conflicting paths not put back as git left them", "component", "git", "story", id, "err", cerr)
			}
		}
		return false, nil
	}
	o.Log.Info("rebase stop handed to the merger", "component", "git", "story", id, "round", st.Round, "files", st.Files, "pending", st.Pending)
	if len(st.Pending) == 0 {
		if err := m.Stage(); err != nil {
			return false, fmt.Errorf("stage the files of %s's rebase merge, which flai's merge settled whole: %w", id, err)
		}
		return true, nil
	}
	res.Merge = mergeReport(id, st, true)
	res.Continue = mergerContinue(o, *res)
	return false, nil
}

// openMerge reads the story's open rebase merge through o.Merger; ok is false
// with no Merger, none open, or one that cannot be read, which is logged and
// leaves the sync as it was before the merger (ADR-0400 §6).
func openMerge(o SyncOptions) (MergeState, bool) {
	if o.Merger == nil {
		return MergeState{}, false
	}
	st, ok, err := o.Merger.Open()
	if err != nil {
		o.Log.Warn("the story's rebase merge not read; the sync goes on without it", "component", "git", "story", o.Story.ID, "err", err)
		return MergeState{}, false
	}
	return st, ok
}

// finishMerge ends the story's open rebase merge as outcome and records it in
// res; one it cannot end is logged, and the sync stands.
func finishMerge(o SyncOptions, outcome string, res *SyncResult) {
	if err := o.Merger.Finish(outcome); err != nil {
		o.Log.Warn("the story's rebase merge not finished", "component", "git", "story", o.Story.ID, "outcome", outcome, "err", err)
		return
	}
	res.MergeFinished = outcome
	o.Log.Info("the story's rebase merge finished", "component", "git", "story", o.Story.ID, "outcome", outcome)
}

// settleGoneMerge finishes the story's rebase merge left open when no rebase
// waits in its worktree at path any more: the rebase was continued to its end
// or aborted outside the sync. It completed when the branch's head contains
// the commit the rebase replayed it onto, and was aborted otherwise.
func settleGoneMerge(o SyncOptions, path string, res *SyncResult) {
	st, open := openMerge(o)
	if !open {
		return
	}
	outcome := MergeAborted
	if st.Main != "" {
		if _, err := o.Runner.Run(path, "git", "merge-base", "--is-ancestor", st.Main, "HEAD"); err == nil {
			outcome = MergeCompleted
		}
	}
	finishMerge(o, outcome, res)
}
