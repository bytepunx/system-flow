package cmd

import (
	"errors"
	"fmt"

	"github.com/bytepunx/system-flow/flai/internal/sendback"
	"github.com/bytepunx/system-flow/flai/internal/serve"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/upgrade"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// returnLaneStop answers flai accept --lane of story it, by by, after err
// (ADR-0401 §5). When err is the landing's own rebase of the story's branch,
// stopped in its worktree on conflicts the merge steps did not settle, of a
// story in the validating lane, it hands the stop over as flai serve's lane
// does with its own: to the merger while it can run (handAcceptStop), which
// records it as the story's rebase merge, or else to the story's agent while
// flai serve can start it (storyAgentCanRun), opening the story's thread of
// its own for the stop (serve.OpenRebaseStopped), which flai serve starts
// the agent on. Either way it leaves the rebase waiting in the worktree,
// returns the story from the lane to the state before it, by the workflow's
// move with no effect, as flai, with a reason naming the merge or the
// thread, keeps its approval, and commits on the main branch what the move
// and the thread wrote to the main checkout; the answer is a *sentBack whose
// SentBack is false and Returned that state, which flai serve's landing
// reads as the story returned with its approval (laneLeftByAccept). Only
// when neither can take the stop, or the agent's thread cannot be opened,
// is the story sent back as sendBackUnsettled sends it, its thread saying
// why the agent cannot be started, with the operator's step that lets it
// (serve.AgentRefusedText); a rebase found in
// progress, a stop with no path in conflict, a story not in the lane, and
// any other err are answered as sendBackUnsettled answers them.
func (a *app) returnLaneStop(repo *workitem.Repo, it *workitem.Item, by string, err error, met *storygit.Conflict) error {
	var stop *syncStopped
	flow := repo.Flow()
	lane, ok := flow.Lane(it.Type)
	if s, in := flow.State(it.Status); !in || s.Name != lane.State {
		ok = false
	}
	if !ok || !errors.As(err, &stop) || !stop.RebaseInProgress || stop.Found || len(stop.Conflicts) == 0 || stop.Said != "" {
		return a.sendBackUnsettled(repo, it, by, err, met)
	}
	branch, worktree := storyBranch(it.ID), repo.WorktreePath(it.ID)
	stopped := fmt.Sprintf("the rebase of %s onto %s at its landing from %s stopped on conflicts in %s", branch, stop.Base, lane.State, workitem.Shorten(stop.Conflicts, 10))
	merge := a.handAcceptStop(repo, it.ID, by, stop)
	writes := sendback.Begin(a.runner, repo, it.ID)
	var th *threads.Thread
	has := ""
	if merge != nil {
		has = "which the merger has: " + merge.Waits()
	} else {
		if why := a.storyAgentCanRun(repo, it.ID); why != nil {
			a.logger().Info("landing's rebase stop sent back: neither the merger nor the story's agent can take it", "component", "accept", "item", it.ID, "why", why.Error())
			return a.sendBackStop(repo, it, by, err, stop, nil, met, why)
		}
		who := fmt.Sprintf("landing of %s from the validating lane %s, flai accept --lane as %s,", it.ID, lane.State, orDefault(by, "its approver"))
		text := serve.RebaseStoppedText(it.ID, worktree, stop.Conflicts, who, branch, stop.Base, a.headOf(repo.MainRoot), lane.Approve, "")
		var terr error
		if th, terr = serve.OpenRebaseStopped(repo, it.ID, text, a.now()); terr != nil {
			// nothing would start the agent on the stop: the send back
			// aborts the rebase as the fallback
			a.logger().Warn("landing's rebase stop's thread for the story's agent not opened; the acceptance sends the story back", "component", "accept", "item", it.ID, "err", terr.Error())
			return a.sendBackStop(repo, it, by, err, stop, nil, met, nil)
		}
		has = fmt.Sprintf("which the merger cannot take, so %s's agent settles them on %s, %s", it.ID, th.ID, th.Title)
	}
	reason := fmt.Sprintf("%s, %s; the rebase waits in the worktree, so flai returned %s to %s with its approval kept: the validating lane holds it until the rebase is finished and a close-out has passed at its head, then takes it again in its approval order (ADR-0401 §5)",
		stopped, has, it.ID, lane.Approve)
	var own []string
	if th != nil {
		own = append(own, th.Path)
	}
	if _, merr := repo.Transition(it, lane.Approve, storygit.SentBackAuthor, reason, a.now()); merr != nil {
		writes.Commit(a.logger(), own...)
		return fmt.Errorf("%s, %s, but flai could not return %s to %s: %w; the operator moves it with flai move %s %s --reason %q", stopped, has, it.ID, lane.Approve, merr, it.ID, lane.Approve, reason)
	}
	writes.Commit(a.logger(), append(own, it.Path)...)
	a.logger().Info("story returned from the validating lane with its landing's rebase stop", "component", "accept", "item", it.ID, "by", by, "to", lane.Approve, "paths", stop.Conflicts, "merger", merge != nil)
	sb := &sentBack{ID: it.ID, Branch: branch, Base: stop.Base, Conflicts: nonNil(stop.Conflicts), Returned: lane.Approve,
		Reason: fmt.Sprintf("%s was returned to %s with its approval kept: %s, %s; the rebase waits in %s, and the validating lane takes %s again once it is finished and a close-out has passed at its head (ADR-0401 §5)",
			it.ID, lane.Approve, stopped, has, stop.Worktree, it.ID)}
	if merge != nil {
		sb.Merge = merge.Report(true)
	}
	if th != nil {
		sb.Thread = th.ID
	}
	return sb
}

// storyAgentCanRun answers nil when flai serve can start story's agent in
// repo's project now, else why not, carrying the operator's step where the
// dashboard has one (serve.StoryAgentCanRun, ADR-0401 §5).
func (a *app) storyAgentCanRun(repo *workitem.Repo, story string) error {
	root := mainRootOf(repo)
	if a.agentCan != nil {
		return a.agentCan(root, story)
	}
	return serve.StoryAgentCanRun(a.serveOptions(), root, story)
}

// sendBackUnsettled answers the acceptance of story it, by by, after err
// (ADR-0248). When err is the acceptance's own rebase of the story's branch,
// stopped on conflicts the merge steps did not settle, it aborts the rebase,
// which leaves the branch and the main branch as they were, moves the story
// back to in-progress as flai with a reason naming the paths, and opens one
// thread on it naming them and the branch, for flai serve to start its agent
// on, and commits what the move and the thread wrote to the main checkout on
// the main branch, by path, a commit that fails only warned of (S-0922); the
// answer is a *sentBack saying so. While the merger can run, it does not
// abort that rebase, which stopped in the story's worktree: it records the
// stop as the story's rebase merge and leaves the rebase waiting there for
// the merger, on the story's branch, and the reason and the thread say so,
// in place of naming the abort (ADR-0400 §5); a stop it cannot record is
// aborted as before. A rebase the sync found already in
// progress in the worktree, which the acceptance did not start, is left as it
// is and the story sent back the same way, for its agent to finish or abort:
// no acceptance tells the operator to resolve one. When met, the conflict
// log's line of the stop, repeats an earlier send back of the story over the
// same paths with only flai's commits on the main branch between, the thread
// asks the operator too (sendback.Escalate, S-0922). Any other err is
// answered as it is.
func (a *app) sendBackUnsettled(repo *workitem.Repo, it *workitem.Item, by string, err error, met *storygit.Conflict) error {
	var stop *syncStopped
	if !errors.As(err, &stop) || !stop.RebaseInProgress {
		return err
	}
	var merge *upgrade.RebaseMerge
	if !stop.Found {
		merge = a.handAcceptStop(repo, it.ID, by, stop)
	}
	return a.sendBackStop(repo, it, by, err, stop, merge, met, nil)
}

// sendBackStop is sendBackUnsettled once the acceptance's stop, stop, of err
// was handed to the merger, merge, or not, nil. agentRefused is why flai
// serve cannot start the story's agent on the stop (storyAgentCanRun), which
// the send back's thread says, nil when it was not asked or can.
func (a *app) sendBackStop(repo *workitem.Repo, it *workitem.Item, by string, err error, stop *syncStopped, merge *upgrade.RebaseMerge, met *storygit.Conflict, agentRefused error) error {
	branch, who, back := storyBranch(it.ID), acceptanceBy(it.ID, by), sendback.Target(repo.Flow(), it)
	stopped := fmt.Sprintf("the rebase of %s onto %s stopped", branch, stop.Base)
	if stop.Found {
		stopped = fmt.Sprintf("a rebase of %s was already in progress in %s", branch, stop.Worktree)
	}
	if len(stop.Conflicts) > 0 {
		stopped += " on conflicts in " + workitem.Shorten(stop.Conflicts, 10)
	}
	did := "it aborted the rebase"
	switch {
	case stop.Found:
		did = "it left that rebase as it found it"
	case merge != nil:
		did = fmt.Sprintf("the merger has the conflicts: %s; the rebase waits in %s", merge.Waits(), stop.Worktree)
	default:
		if aerr := storygit.AbortRebase(a.runner, repo.WorktreePath(it.ID), branch); aerr != nil {
			return fmt.Errorf("%w; %s could not send %s back to %s, since %w", err, who, it.ID, back, aerr)
		}
	}
	reason := fmt.Sprintf("%s, which %s cannot settle, so %s; its agent settles it in the worktree and syncs it with flai stream sync %s", stopped, who, did, it.ID)
	if merge != nil {
		reason = fmt.Sprintf("%s, which %s cannot settle, so %s; once every file is approved, its agent continues it with flai stream sync %s and closes out again (ADR-0400)", stopped, who, did, it.ID)
	}
	// what the send back writes is committed on the main branch, so that the
	// agent's sync rebases onto what the next acceptance sees (S-0922)
	writes := sendback.Begin(a.runner, repo, it.ID)
	if _, merr := repo.Transition(it, back, storygit.SentBackAuthor, reason, a.now()); merr != nil {
		return fmt.Errorf("%s, and %s could not move %s back to %s: %w; the operator moves it with flai move %s %s --reason %q", stopped, who, it.ID, back, merr, it.ID, back, reason)
	}
	th, terr := a.openSentBack(repo, it.ID, branch, who, stop, merge, agentRefused)
	if terr != nil {
		writes.Commit(a.logger(), it.Path)
		return fmt.Errorf("%s was sent back to %s: %s, and %s; but its thread could not be opened: %w; tell its agent with flai thread new --on %s", it.ID, back, stopped, did, terr, it.ID)
	}
	a.logger().Info("story sent back from its acceptance", "component", "accept", "item", it.ID, "by", by, "branch", branch, "paths", stop.Conflicts, "found", stop.Found, "thread", th.ID)
	// a stop the merger has is the merger's to settle, not the operator's
	repeats := ""
	if merge == nil {
		repeats = a.escalateRepeat(repo, th.ID, met)
	}
	writes.Commit(a.logger(), it.Path, th.Path)
	state := fmt.Sprintf("flai aborted the rebase, so %s and %s are as they were", branch, stop.Base)
	if stop.Found {
		state = fmt.Sprintf("flai left the rebase in %s as it found it", stop.Worktree)
	}
	sb := &sentBack{
		ID: it.ID, SentBack: true, Branch: branch, Base: stop.Base, Conflicts: nonNil(stop.Conflicts), Thread: th.ID,
		Reason: fmt.Sprintf("%s was sent back to %s: %s, which %s cannot settle; %s, and its agent resolves them on %s (ADR-0248)%s",
			it.ID, back, stopped, who, state, th.ID, repeats),
	}
	if merge != nil {
		sb.Merge = merge.Report(true)
		sb.Reason = fmt.Sprintf("%s was sent back to %s: %s, which %s cannot settle; the merger has them: %s; the rebase waits in %s, and once every file is approved its agent continues it with flai stream sync %s and closes out again, told on %s (ADR-0400)",
			it.ID, back, stopped, who, merge.Waits(), stop.Worktree, it.ID, th.ID)
	}
	return sb
}
