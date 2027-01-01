package serve

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/actions"
	"github.com/bytepunx/system-flow/flai/internal/closeout"
	"github.com/bytepunx/system-flow/flai/internal/hostapi"
	"github.com/bytepunx/system-flow/flai/internal/issues"
	"github.com/bytepunx/system-flow/flai/internal/mdlint"
	"github.com/bytepunx/system-flow/flai/internal/sendback"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/upgrade"
	"github.com/bytepunx/system-flow/flai/internal/verify"
	"github.com/bytepunx/system-flow/flai/internal/workflow"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// The Rebase and resolve job (S-0804): the operator's flai accept --resolve,
// the review page's button, or the verify pass itself for a story behind the
// main branch (lookBehind, S-0867), asks flai serve's verify pass for a job
// of kind closeout.KindResolve on a story waiting before the validating
// lane, review with the lane or the baseline, and never on one in the lane,
// which is the lane's state job's (ADR-0401 §1, Workflow.WaitsBeforeLane); and the job
// tells the dashboard of its steps (tellResolve). With no agent, the job
// rebases the story's branch onto the main branch with this flai's flai
// stream sync, then runs the story's close-out at the rebased head exactly as
// a close-out job does, its output and its own progress lines in the job's
// log. A clean rebase and a passing close-out leave the story where it is.
// Only a rebase that stops on conflicts, which the job aborts, or a step that
// fails sends the story back to in-progress, with the send back's thread by
// flai (package sendback) naming the paths, or the step, its findings, and
// the log, which flai serve starts the story's agent on (ADR-0248). While the
// merger can run, a rebase that stops on conflicts is not aborted: the job
// records the stop as the story's rebase merge, leaves the rebase waiting
// for the merger, and the story stays where it waits, with its approval, no
// thread, and the outcome stayed in review, which the job's reason and its
// journal entry name the merge in (ADR-0401 §3). Once every file of the
// merge's round is approved, the merger's watch asks the job again
// (askRebaseContinuation), whose sync continues the rebase it finds waiting
// and whose close-out runs over the result; a later stop the merger takes
// again opens the merge's next round. A merge the merger can no longer settle
// has stalled, and the watch asks the job for it too: the job ends the merge,
// puts git's conflicts back, and leaves the rebase waiting for the story's
// agent (ADR-0428 §2, handStalled). While the merger cannot run, but flai
// serve can start the story's agent, the job leaves the rebase waiting for
// the agent instead, and the story stays where it waits too, with the
// outcome stayed in review and a thread of the story's own titled Rebase
// stopped: S-nnnn, which flai serve starts the agent on and resolves once no
// rebase waits and a close-out has passed at the branch's head (ADR-0401
// §3). The agent's own request for the close-out, made while that rebase
// waits, is a rebase and resolve too: it stages what the agent settled and
// continues the rebase (ADR-0428 §4, stageStop). Only when neither can take
// the stop does the job abort it and send the story back (ADR-0401 §5). A
// move of the story out of every state where it waits before the lane stops
// the job, which then sends nothing back (ADR-0325).

// resolveFindings is how many of the stopped step's findings the send back's
// thread lists; it counts the rest.
const resolveFindings = 10

// resolveMessage is the commit message the close-out of story's rebase and
// resolve commits what is outstanding with, when the request gives none.
func resolveMessage(story string) string {
	return fmt.Sprintf("chore: [%s] close out again after rebase and resolve", story)
}

// resolveRefusal is why story's rebase and resolve does not run: it cannot
// be read, or it is not in a state where it waits before the validating
// lane (Workflow.WaitsBeforeLane), which the refusal names: review, with the lane or
// the baseline; "" when it may run (ADR-0401 §1). Its words say what happened
// and name no command, as the operator reads them (ADR-0402 § 3).
func resolveRefusal(repo *workitem.Repo, story string) string {
	it, err := repo.Get(story)
	if err != nil {
		return fmt.Sprintf("flai serve could not read %s (%v), so its rebase and resolve does not run; ask again once its file reads", story, err)
	}
	if flow := repo.Flow(); !flow.WaitsBeforeLane(it.Type, it.Status) {
		in := beforeLaneStates(flow)
		return fmt.Sprintf("%s is in %s, not in %s: rebase and resolve runs only for a story in %s, so nothing runs", story, it.Status, in, in)
	}
	return ""
}

// beforeLaneStates names, for a text, the states a story waits before the
// validating lane in: review with the lane or the baseline.
func beforeLaneStates(flow workflow.Workflow) string {
	return strings.Join(flow.BeforeLane(workflow.TypeStory), " or ")
}

// approveState is the first state a story waits in, under flow, for its
// acceptance to be approved, where a move takes a story that left the states
// its acceptance leaves from back: review with the baseline, and with a
// validating lane after it; review when flow names none.
func approveState(flow workflow.Workflow) string {
	if in := flow.ApproveIn(workflow.TypeStory); len(in) > 0 {
		return in[0]
	}
	return workitem.Review
}

// branchRebase is the rebase of a story's branch onto the main branch that a
// job of flai serve's runs first, the rebase and resolve job's and the state
// job's (ADR-0312 §4), with what it found, which only the job's own
// goroutine reads and writes.
type branchRebase struct {
	p     *verifyPass
	story string
	// id is the job's, which every process it starts carries in
	// closeout.JobEnv, so that its flai stream sync is known as its own.
	id       string
	worktree string
	by       string
	// container is whether the story's agent runs in a container, whose
	// worktree's git files the host checks before each of its own steps
	// there (ADR-0274).
	container bool
	// source begins the rebase's own lines in the job's log, the job's
	// progress lines' source: closeout.SourceResolve or SourceState.
	source string

	// conflicts are the paths the sync's rebase stopped on.
	conflicts []string
	// waits says why the rebase that stopped still waits in the worktree:
	// one the sync found there, which the job leaves as it found it, or one
	// it could not abort; "" when it aborted it, or none stopped.
	waits string
	// merge is the story's rebase merge the job handed the rebase's stop to,
	// which waits in the worktree for the merger (ADR-0400 §5); nil when the
	// job aborted it, or none stopped.
	merge *upgrade.RebaseMerge
	// toAgent is whether the job left the rebase's stop waiting in the
	// worktree for the story's agent, which flai serve starts on a thread of
	// the story's own, while the merger cannot run (ADR-0401 §3).
	toAgent bool
	// settled are the paths of conflicts whose content the merger settled
	// before the job handed its stalled merge to the story's agent
	// (ADR-0428 §2); nil otherwise.
	settled []string
	// agentRefused is why flai serve cannot start the story's agent on the
	// stop, StoryAgentCanRun's answer when handToAgent asked and it could
	// not; nil otherwise. The send-back says it and carries its steps
	// (AgentRefusedText, I-0564).
	agentRefused error
	// noAgent is whether the job leaves no stop for the story's agent, as a
	// state job out of a state that is not the validating lane, whose story
	// is sent back with the stop (ADR-0400 §5): only the merger takes it.
	noAgent bool
	// agentStop is the stop of the waiting rebase that the story's agent said
	// it settled, by asking for its close-out (agentsStop), which the job
	// stages before its sync; "" for a rebase and resolve that flai or the
	// operator asked for, which stages nothing (ADR-0428 §4).
	agentStop string
	// staged is whether the job staged that stop, so that a stop its sync
	// meets now is a later one.
	staged bool
	// uncontinued is why the job did not continue the rebase its agent asked
	// it to, left waiting with the agent; nil otherwise.
	uncontinued *uncontinued
}

// resolveJob is one rebase and resolve job of a story: its run, the job's
// body, and its settle, which runJob calls once the job ended, from the same
// goroutine, so what the run found needs no lock.
type resolveJob struct {
	branchRebase
	// closeOut is the story's close-out, as a close-out job runs it.
	closeOut jobBody

	// rebased is whether the sync rebased the branch cleanly.
	rebased bool
	// leftAt is the step the job was at, closeout.StepRebase or StepCloseOut,
	// when the verify pass stopped it because its story left the states
	// where it waits before the validating lane; "" when it did not.
	leftAt string
}

// newResolveJob is the rebase and resolve of story in worktree, the job id,
// which by asked for, running closeOut once the rebase is clean.
func newResolveJob(p *verifyPass, story, id, worktree, by string, container bool, closeOut jobBody) *resolveJob {
	return &resolveJob{branchRebase: branchRebase{p: p, story: story, id: id, worktree: worktree, by: by, container: container, source: closeout.SourceResolve}, closeOut: closeOut}
}

// run is the job's body: the rebase, then, when it is clean, the close-out,
// each between the progress lines that say it started and how it ended. It
// answers the sync's exit code when the rebase did not end clean, else the
// close-out's. A step during which the verify pass stopped the job because
// its story left the states where it waits before the validating lane ends
// stopped, and no step follows it.
func (r *resolveJob) run(ctx context.Context, out io.Writer) (int, error) {
	line := func(s string) { fmt.Fprintln(out, s) }
	now := r.p.o.Now
	line(closeout.StartedLine(closeout.SourceResolve, r.story, closeout.LineStep, closeout.StepRebase, now()))
	r.p.tellResolve(r.story, closeout.StepRebase, nil)
	code, err := r.rebase(ctx, out)
	if r.left(ctx, closeout.StepRebase) {
		line(closeout.EndedLine(closeout.SourceResolve, r.story, closeout.LineStep, closeout.VerdictStopped, closeout.StepRebase, now()))
		return code, err
	}
	if err != nil || code != 0 {
		line(closeout.EndedLine(closeout.SourceResolve, r.story, closeout.LineStep, "failed", closeout.StepRebase, now()))
		return code, err
	}
	r.rebased = true
	line(closeout.EndedLine(closeout.SourceResolve, r.story, closeout.LineStep, "passed", closeout.StepRebase, now()))
	line(closeout.StartedLine(closeout.SourceResolve, r.story, closeout.LineStep, closeout.StepCloseOut, now()))
	r.p.tellResolve(r.story, closeout.StepCloseOut, nil)
	code, err = r.closeOut(ctx, out)
	outcome := "passed"
	switch {
	case r.left(ctx, closeout.StepCloseOut):
		outcome = closeout.VerdictStopped
	case err != nil || code != 0:
		outcome = "failed"
	}
	line(closeout.EndedLine(closeout.SourceResolve, r.story, closeout.LineStep, outcome, closeout.StepCloseOut, now()))
	return code, err
}

// left reports whether the verify pass ended ctx because the story left
// review, recording step as the step the job was at when it did.
func (r *resolveJob) left(ctx context.Context, step string) bool {
	if !errors.Is(context.Cause(ctx), errLeftReview) {
		return false
	}
	r.leftAt = step
	return true
}

// rebase runs this flai's flai stream sync of the story in its worktree, its
// output to out, and answers its exit code. When the sync stops with a
// rebase waiting, it reads the paths in conflict and aborts the rebase, but
// one it found waiting before the sync, which it leaves as it was unless its
// merge has stalled and its agent cannot take it (abortStalled), and one
// it hands to the merger while the merger can run (ADR-0400 §5), a rebase it
// found waiting on the story's open rebase merge included, as the
// continuation finds it (ADR-0401 §3), or else leaves for the story's agent
// when that merge has stalled (handStalled, ADR-0428 §2) or
// while flai serve can start it (handOver), a rebase it found waiting while
// the agent's thread for it is open included. A stop the agent said it
// settled it stages before the sync, and a later one goes to the merger, else
// to the agent again (stageStop, ADR-0428 §4). When the
// verify pass ends ctx during the sync because the story left review, it
// aborts the rebase the sync left waiting in the same way, reading no paths
// in conflict (ADR-0325 §2); when ctx ends otherwise, as with flai serve, it
// leaves the worktree as the sync left it. For a story whose agent runs in a
// container, it first puts the story's git pointers right
// (repairGitPointers), saying in out what each named and what flai serve
// wrote, and refuses while a container of the story runs. An executable it cannot find is
// an error that names no command, as the operator reads it in the journal;
// the send back's thread tells the story's agent to sync.
func (r *branchRebase) rebase(ctx context.Context, out io.Writer) (int, error) {
	p, root, git := r.p, r.p.e.Root, gitOf(r.p.o)
	flai, err := p.exe()
	if err != nil {
		return -1, fmt.Errorf("this flai's executable is not known, so flai serve could not rebase %s's branch: %w", r.story, err)
	}
	env := closeOutEnv(os.Environ(), r.by, r.id)
	if r.container {
		// The container may have pointed the worktree's git elsewhere since
		// the last job: put it right before the sync, saying what it named
		// (S-1057).
		fixes, err := p.repairGitPointers(r.story, r.worktree)
		for _, f := range fixes {
			fmt.Fprintf(out, "%s: %s\n", r.source, f)
		}
		if err != nil {
			return -1, err
		}
		env = containerHostEnv(root, r.by, r.id)
	}
	found := storygit.RebaseInProgress(git, r.worktree)
	if found && r.agentStop != "" && !r.stageStop(ctx, out, env) {
		return 1, nil
	}
	code, err := p.run(ctx, r.worktree, env, out, []string{flai, "stream", "sync", r.story})
	left := errors.Is(context.Cause(ctx), errLeftReview)
	if err != nil || code == 0 || (ctx.Err() != nil && !left) || !storygit.RebaseInProgress(git, r.worktree) {
		return code, err
	}
	if r.container {
		if err := gitPointers(root, r.story, r.worktree); err != nil {
			r.waits = err.Error()
			fmt.Fprintf(out, "%s: the rebase was not aborted: %v\n", r.source, err)
			return code, nil
		}
	}
	if !left {
		r.conflicts = storygit.Conflicts(git, r.worktree)
	}
	branch := storygit.Branch(r.story)
	// ADR-0428 §2: a rebase found waiting on a merge the merger can no longer
	// settle goes to the story's agent, or, when it cannot, is aborted
	if found && !left && !r.noAgent && r.handStalled(out) {
		return code, nil
	}
	// ADR-0428 §4: git did not go on from the stop the job staged for the
	// story's agent, which settles it further
	if r.staged && !left && len(r.conflicts) == 0 {
		r.leaveUnread(out)
		return code, nil
	}
	// ADR-0401 §3: a rebase found waiting on the story's rebase merge, as the
	// continuation asks the job for, that stops again, on a round not yet
	// approved or the next one, stays the merger's; so does a stop met after
	// the one the job staged for the story's agent (ADR-0428 §4)
	if found && !left && len(r.conflicts) > 0 && (r.staged || r.mergeOpen()) && r.handToMerger(out) {
		return code, nil
	}
	// and one its agent was started on, whose thread is still open, stays
	// its agent's
	if found && !left && len(r.conflicts) > 0 && !r.noAgent && r.agentHasStop() {
		r.toAgent = true
		fmt.Fprintf(out, "%s: %s's agent has the conflicts, on %s's thread %s; flai left the rebase waiting in %s\n", r.source, r.story, r.story, rebaseStoppedTitle(r.story), r.worktree)
		return code, nil
	}
	if found {
		r.waits = fmt.Sprintf("a rebase of %s was already in progress in %s, which flai left as it found it", branch, r.worktree)
		fmt.Fprintf(out, "%s: %s\n", r.source, r.waits)
		return code, nil
	}
	if !left && len(r.conflicts) > 0 && r.handOver(out) {
		return code, nil
	}
	if err := storygit.AbortRebase(git, r.worktree, branch); err != nil {
		r.waits = fmt.Sprintf("flai could not abort the rebase: %v", err)
		fmt.Fprintf(out, "%s: %s\n", r.source, r.waits)
		return code, nil
	}
	fmt.Fprintf(out, "%s: flai aborted the rebase of %s, so the branch is as it was\n", r.source, branch)
	r.finishAborted(out)
	return code, nil
}

// handToMerger hands the rebase the job's sync left waiting on conflicts in
// the story's worktree to the merger, while it can run (ADR-0400 §5): it
// records the stop as the story's rebase merge, which the sync may have
// recorded already, and leaves the rebase waiting, saying so in out. It
// answers whether it did; while the merger cannot run, or the stop cannot be
// recorded, it says why in out, and handOver asks the story's agent next
// (ADR-0401 §3).
func (r *branchRebase) handToMerger(out io.Writer) bool {
	p := r.p
	if ok, why := p.mergerCanRun(); !ok {
		fmt.Fprintf(out, "%s: the merger does not take the conflicts: %s\n", r.source, why)
		return false
	}
	m, err := p.recordRebase(r.story, r.worktree)
	if err != nil {
		fmt.Fprintf(out, "%s: the rebase's stop could not be recorded for the merger: %v\n", r.source, err)
		p.o.Logger.Warn("rebase stop not handed to the merger; the job aborts it", "component", "serve", "root", p.e.Root, "story", r.story, "job_id", r.id, "err", err.Error())
		return false
	}
	r.merge = m
	fmt.Fprintf(out, "%s: the merger has the conflicts: %s; flai left the rebase waiting in %s\n", r.source, m.Waits(), r.worktree)
	p.o.Logger.Info("rebase stop handed to the merger", "component", "serve", "root", p.e.Root, "story", r.story, "job_id", r.id, "round", m.Round, "pending", m.Pending())
	return true
}

// handOver hands the rebase the job's sync left waiting on conflicts in the
// story's worktree to whoever settles it while the story stays where it
// waits (ADR-0401 §3): the merger while it can run (handToMerger), else the
// story's agent while flai serve can start it on a thread of the story's own
// (handToAgent). It answers whether either took it; when neither can, it has
// said why in out, and the job aborts the rebase and sends the story back,
// as the fallback (ADR-0401 §5). The rebase and resolve job calls it, and so
// does the validating lane's state job, whose story goes back to review with
// the stop: once it is true, the job opens the agent's thread with
// openRebaseStopped when toAgent is set, and leaves the merger's merge as it
// is otherwise. A job with noAgent set hands it to the merger alone.
func (r *branchRebase) handOver(out io.Writer) bool {
	return r.handToMerger(out) || (!r.noAgent && r.handToAgent(out))
}

// dropAgentStop takes back the stop the job left for the story's agent, when
// its thread could not be opened, err, which nothing then starts the agent
// on: it aborts the rebase, as the job does when neither the merger nor the
// agent can take it, finishing as aborted a rebase merge the sync recorded,
// or records in waits that it could not, and clears toAgent (ADR-0401 §5).
func (r *branchRebase) dropAgentStop(err error) {
	r.toAgent = false
	if aerr := storygit.AbortRebase(gitOf(r.p.o), r.worktree, storygit.Branch(r.story)); aerr != nil {
		r.waits = fmt.Sprintf("flai could not open the thread for %s's agent (%v), nor abort the rebase: %v", r.story, err, aerr)
		return
	}
	r.finishAborted(io.Discard)
}

// handToAgent leaves the rebase the job's sync left waiting on conflicts in
// the story's worktree for the story's agent, while flai serve can start it
// (agentCanRun), setting toAgent and saying so in out; it answers whether it
// did, and, when it cannot be started, keeps why in agentRefused for the send
// back and says it in out (ADR-0401 §3, §5).
func (r *branchRebase) handToAgent(out io.Writer) bool {
	p := r.p
	if err := p.agentCanRun(r.story); err != nil {
		r.agentRefused = err
		fmt.Fprintf(out, "%s: %s's agent cannot be started for the conflicts either: %v\n", r.source, r.story, err)
		return false
	}
	r.toAgent = true
	fmt.Fprintf(out, "%s: %s's agent has the conflicts, on a thread of its own, %s; flai left the rebase waiting in %s\n", r.source, r.story, rebaseStoppedTitle(r.story), r.worktree)
	p.o.Logger.Info("rebase stop left for the story's agent", "component", "serve", "root", p.e.Root, "story", r.story, "job_id", r.id, "paths", r.conflicts)
	return true
}

// agentHasStop reports whether the story's thread for a rebase's stop that
// its agent settles (rebaseStoppedTitle) is open in the main checkout.
func (r *branchRebase) agentHasStop() bool {
	repo, err := openRepo(r.p.o, r.p.e.Root)
	if err != nil {
		return false
	}
	return openRebaseStoppedOn(repo, r.story) != nil
}

// agentCanRun answers nil when flai serve can start the story's agent for the
// pass's project, else why not, as StoryAgentCanRun does (ADR-0401 §3, §5).
func (p *verifyPass) agentCanRun(story string) error {
	if p.agentCan != nil {
		return p.agentCan(story)
	}
	return StoryAgentCanRun(p.o, p.e.Root, story)
}

// StoryAgentCanRun answers nil when flai serve can start story's agent now
// in the project whose main checkout is root, on a thread of the story's own
// for its rebase's stop, and otherwise why it cannot, an error whose words
// name the operator's step and which carries it as an action where the
// dashboard has one (ADR-0401 §3, §5, ADR-0402). It cannot while no flai
// serve runs on this host under o.Dir, or the one that runs does not serve
// the project, steps that stay in a shell; while the agent host action is
// off for the project, as o.Agent says, with Turn on agent; while the
// project's manifest turns its story agents off, its agent runs elsewhere,
// or nothing can start it, as refuseHarness refuses it; and while the
// operator stopped its last run, which waits for their Restart the agent. A
// run of it that is live does not keep it from running: flai serve starts it
// on the thread once that run has ended.
func StoryAgentCanRun(o Options, root, story string) error {
	now := time.Now
	if o.Now != nil {
		now = o.Now
	}
	st, alive := o.Dir.ReadStatus(now())
	switch {
	case !alive:
		return refused("flai serve is not running on this host, and it starts the story's agent: flai serve start, or flai host start")
	case !servesRoot(st, root):
		return refused("the flai serve running on this host (pid %d) does not serve the project at %s, and it starts the story's agent: flai serve project add %s", st.PID, root, root)
	}
	var cfg AgentConfig
	if o.Agent != nil {
		cfg = o.Agent(root)
	}
	if !cfg.Enabled {
		return hostActionOff("the agent host action", hostapi.ActionAgent)
	}
	repo, err := openRepo(o, root)
	if err != nil {
		return refused("the project at %s cannot be opened (%v), so its agent cannot be started", root, err)
	}
	it, err := repo.Get(story)
	if err != nil {
		return refused("%s cannot be read (%v), so its agent cannot be started", story, err)
	}
	if err := cfg.refuseHarness(repo, it.ID, cfg.storyAgent(repo, it)); err != nil {
		var no *Refused
		if errors.As(err, &no) {
			return err
		}
		return fmt.Errorf("the story's agent cannot be started: %w", err)
	}
	if run := o.Dir.AgentStates()[root].Stories[it.ID]; run != nil && run.Stopped != "" {
		restart := actions.RestartAgent(it.ID)
		return withActions(refused("the operator stopped %s's agent, which waits for their retry: the operator's **%s** starts a new one", it.ID, restart.Label), restart)
	}
	return nil
}

// AgentRefusedText is what the thread of a send-back of story adds for the
// operator when flai serve cannot start the story's agent on it: a paragraph
// saying so and why, StoryAgentCanRun's answer, with the operator's steps why
// carries, which the entry carries before Rebase and resolve (ADR-0402,
// I-0564). It is "" with no steps when why is nil.
func AgentRefusedText(story string, why error) (string, []actions.Action) {
	if why == nil {
		return "", nil
	}
	return fmt.Sprintf("\n\nflai serve cannot start %s's agent on this thread: %v.", story, why), carriedActions(why)
}

// rebaseStoppedPrefix begins the title of the thread of a story's own that
// flai serve starts its agent on for a rebase's stop it settles while the
// story waits where it is (ADR-0401 §3). It is not storygit.SentBackPrefix:
// the story was not sent back, and an acceptance's send back's handling
// leaves the thread alone.
const rebaseStoppedPrefix = "Rebase stopped: "

// rebaseStoppedTitle is that thread's title on story: "Rebase stopped:
// S-nnnn".
func rebaseStoppedTitle(story string) string {
	return rebaseStoppedPrefix + workitem.CanonicalID(story)
}

// isRebaseStopped says whether th is a story's thread for a rebase's stop
// its agent settles: open, on an item, opened by flai, and titled with
// rebaseStoppedPrefix.
func isRebaseStopped(th *threads.Thread) bool {
	return th.Open() && th.Anchor.Item != "" && th.Opener() == storygit.SentBackAuthor && strings.HasPrefix(th.Title, rebaseStoppedPrefix)
}

// openRebaseStoppedOn is story's open thread for a rebase's stop its agent
// settles, nil when there is none or the threads cannot be read.
func openRebaseStoppedOn(repo *workitem.Repo, story string) *threads.Thread {
	all, err := threads.For(repo, story)
	if err != nil {
		return nil
	}
	for _, th := range all {
		if isRebaseStopped(th) {
			return th
		}
	}
	return nil
}

// openRebaseStopped opens the story's thread for the rebase's stop the job
// left for its agent (rebaseStoppedTitle), by storygit.SentBackAuthor, saying
// text, or writes text on the one still open, and answers it; flai serve
// starts the story's agent on it (ADR-0401 §3).
func (r *branchRebase) openRebaseStopped(repo *workitem.Repo, text string) (*threads.Thread, error) {
	return OpenRebaseStopped(repo, r.story, text, r.p.o.Now())
}

// OpenRebaseStopped opens story's thread for a rebase's stop flai left in its
// worktree for its agent (rebaseStoppedTitle), by storygit.SentBackAuthor at
// now, saying text, or writes text on the one still open, and answers it;
// flai serve starts the story's agent on it (ADR-0401 §3). flai accept
// --lane opens it too, for the stop of its own rebase at the landing
// (ADR-0401 §5).
func OpenRebaseStopped(repo *workitem.Repo, story, text string, now time.Time) (*threads.Thread, error) {
	if th := openRebaseStoppedOn(repo, story); th != nil {
		return threads.Reply(repo, th.ID, storygit.SentBackAuthor, text, now)
	}
	return threads.NewByFlai(repo, threads.NewOptions{Title: rebaseStoppedTitle(story), On: story, Author: storygit.SentBackAuthor, Text: text, Now: now})
}

// rebaseStoppedText is RebaseStoppedText of the job's story, worktree, and
// paths in conflict, naming those the merger settled before the job took its
// stalled merge over (ADR-0428 §2): git still has them unmerged.
func (r *branchRebase) rebaseStoppedText(who, branch, base, main, state, log string) string {
	text := RebaseStoppedText(r.story, r.worktree, r.conflicts, who, branch, base, main, state, log)
	if len(r.settled) > 0 {
		text += fmt.Sprintf(" The merger settled `%s` before it stopped, and each is on disk as it left it: read it, and settle it with the rest.", strings.Join(r.settled, "`, `"))
	}
	return text
}

// RebaseStoppedText is what story's thread for its rebase's stop tells its
// agent: that who, flai serve's job or landing, rebased branch onto base at
// main, its commit, and stopped on each path in conflicts; that the rebase
// waits in worktree and the story stays in state, where flai left it; how
// the agent settles the paths, continues the rebase, which in a container the
// close-out does (ADR-0428 §4), asks for the close-out, and ends, never moving
// the story to in-progress for the conflict alone but when it cannot settle
// it; when flai serve resolves the thread; and, when log is not "", where the
// job's output is (ADR-0401 §3).
func RebaseStoppedText(story, worktree string, conflicts []string, who, branch, base, main, state, log string) string {
	var b strings.Builder
	at := ""
	if main != "" {
		at = fmt.Sprintf(" at `%s`", main)
	}
	fmt.Fprintf(&b, "flai serve's %s rebased `%s` onto `%s`%s, and the rebase stopped on conflicts that the merge of the issue files, the ADR index, the issue summary, the shared markdown files, and the Go files whose sides only add declarations did not settle, in:\n\n", who, branch, base, at)
	for _, path := range conflicts {
		fmt.Fprintf(&b, "- `%s`\n", path)
	}
	fmt.Fprintf(&b, "\nThe merger cannot take them, so the rebase waits in `%s` for %s's agent, and flai did not send %s back: it stays in %s, and the validating lane holds it until the rebase is finished and a close-out has passed at its head. "+
		"This thread is for %s's agent, which settles the conflicts; the operator does not. "+
		"In the worktree, resolve each path, `git add` it, and run `flai stream sync %s`, which continues the rebase; then ask for the close-out with the MCP tool `verify` or `flai verify %s --job`, and end. "+
		"In a container, which cannot write the host's git, do neither: resolve each path, leave no conflict marker, and call `verify`, which stages the paths and continues the rebase on the host. "+
		"Do not move %s to in-progress for the conflict alone. If you cannot settle it, send %s back yourself with `flai move %s in-progress --reason \"<why>\"`. "+
		"flai serve resolves this thread once no rebase waits in the worktree and a close-out has passed at the branch's head. If you sent %s back, your move of it back to review resolves this thread, once no rebase waits there.",
		worktree, story, story, state, story, story, story, story, story, story, story)
	if log != "" {
		fmt.Fprintf(&b, " The job's whole output is in `%s`.", log)
	}
	return b.String()
}

// mergeOpen reports whether the story's rebase merge is open in the main
// checkout (ADR-0400 §2).
func (r *branchRebase) mergeOpen() bool {
	_, err := upgrade.LoadRebase(r.p.e.Root, r.story)
	return err == nil
}

// finishAborted finishes as aborted the story's rebase merge that the job's
// sync recorded before the job aborted its rebase, if it did (ADR-0400 §2);
// one it cannot finish is said in out, and the next sync finishes it.
func (r *branchRebase) finishAborted(out io.Writer) {
	if err := r.endMerge(upgrade.RebaseAborted); err != nil {
		fmt.Fprintf(out, "%s: %s's rebase merge was not finished as aborted: %v\n", r.source, r.story, err)
	}
}

// endMerge finishes the story's rebase merge as outcome, if one is open.
func (r *branchRebase) endMerge(outcome string) error {
	// read without the lock first, which leaves a lock file behind
	if !r.mergeOpen() {
		return nil
	}
	if _, err := upgrade.FinishRebase(r.p.e.Root, r.story, outcome, r.p.o.Now()); err != nil && !errors.Is(err, upgrade.ErrNoRebaseMerge) {
		return err
	}
	return nil
}

// mergerCanRun says whether the merger can run for the pass's project, and
// why not (ADR-0400 §1).
func (p *verifyPass) mergerCanRun() (bool, string) {
	if p.mergerCan != nil {
		return p.mergerCan()
	}
	return MergerCanRun(p.o, p.e.Root)
}

// recordRebase records the stop of story's rebase waiting in worktree as its
// rebase merge in the pass's project, as flai serve (ADR-0400 §2).
func (p *verifyPass) recordRebase(story, worktree string) (*upgrade.RebaseMerge, error) {
	if p.recordMerge != nil {
		return p.recordMerge(story, worktree)
	}
	return upgrade.RecordRebase(upgrade.RebaseOptions{Runner: gitOf(p.o), Root: p.e.Root, Story: story, Worktree: worktree, By: storygit.SentBackAuthor, Now: p.o.Now()})
}

// settle sets how job ended once runJob gave it its verdict: a job the
// verify pass stopped because its story left the states where it waits
// before the lane is stopped at the step it was at, sending nothing back
// (stopped); a rebase that did not end clean is stopped at
// closeout.StepRebase; a passing close-out leaves the story where it waits,
// or records that it left; a rebase whose stop the job handed to the merger
// leaves it there too, naming the merge (stayForMerger, ADR-0401 §3);
// anything else sends it back, naming the paths in conflict, or the step,
// its findings in rep, the story's verify report, when newest, the job's
// own, and the job's log.
func (r *resolveJob) settle(repo *workitem.Repo, job *closeout.Job, rep verify.Report, newest bool) {
	if r.leftAt != "" {
		r.stopped(repo, job)
		return
	}
	branch, base := storygit.Branch(r.story), r.base()
	job.Conflicts = r.conflicts
	if !r.rebased {
		job.Verdict, job.StoppedAt = closeout.VerdictStopped, closeout.StepRebase
	}
	if job.Verdict == closeout.VerdictPassed {
		r.stay(repo, job, fmt.Sprintf("the rebase of %s onto %s was clean and its close-out passed at %s", branch, base, short(job.Commit)))
		return
	}
	if r.merge != nil {
		r.stayForMerger(repo, job, branch, base)
		return
	}
	log := closeout.File(r.p.dir(), r.story, closeout.LogSuffix)
	if r.toAgent && r.stayForAgent(repo, job, branch, base, log) {
		return
	}
	var reason, title string
	var text func(back string) string
	switch {
	case len(r.conflicts) > 0 || r.waits != "":
		state := "which flai aborted, so the branch is as it was"
		if r.waits != "" {
			state = "which still waits in the worktree: " + r.waits
		}
		on := ""
		if len(r.conflicts) > 0 {
			on = " on conflicts in " + workitem.Shorten(r.conflicts, 10)
		}
		reason = fmt.Sprintf("rebase and resolve job %s: the rebase of %s onto %s stopped%s, %s; its agent settles it in the worktree and syncs it with flai stream sync %s",
			job.ID, branch, base, on, state, r.story)
		title = storygit.SentBackTitle(branch, base, r.conflicts)
		text = func(back string) string { return r.conflictText(job, branch, base, log, back) }
	case !r.rebased:
		reason = fmt.Sprintf("rebase and resolve job %s: flai stream sync %s could not rebase %s onto %s, and its close-out did not run; its output is in %s; its agent syncs it, closes out again, and moves it to review",
			job.ID, r.story, branch, base, log)
		title = storygit.SentBackPrefix + fmt.Sprintf("%s could not be rebased onto %s by rebase and resolve", branch, base)
		text = func(back string) string { return r.stepText(job, branch, base, log, back, nil, 0) }
	default:
		findings, more := stepFindings(rep, newest, job.StoppedAt)
		reason = fmt.Sprintf("rebase and resolve job %s: %s's close-out after its clean rebase onto %s %s; its output is in %s; its agent fixes it, closes out again, and moves it to review",
			job.ID, branch, base, stoppedWhere(job.StoppedAt, len(findings)+more), log)
		title = storygit.SentBackPrefix + fmt.Sprintf("%s's close-out after its rebase onto %s %s", branch, base, stoppedWhere(job.StoppedAt, -1))
		text = func(back string) string { return r.stepText(job, branch, base, log, back, findings, more) }
	}
	r.sendBack(repo, job, reason, title, text)
}

// stay records in job, whose close-out passed, as passed words it, that the
// story, read again, stays in its state, or, when it no longer waits before
// the validating lane, review with the lane or the baseline, that it left:
// its state, who moved it there and when, and the move that takes it back,
// to approveState. A story that cannot be read, or whose project could not
// be opened, repo nil, is recorded as staying in review.
func (r *resolveJob) stay(repo *workitem.Repo, job *closeout.Job, passed string) {
	r.stayAs(repo, job, passed, "ready to accept")
}

// stayAs is stay with until saying what the story waits for where it stays.
func (r *resolveJob) stayAs(repo *workitem.Repo, job *closeout.Job, passed, until string) {
	stays := workitem.Review
	if repo != nil {
		it, err := repo.Get(r.story)
		flow := repo.Flow()
		switch {
		case err != nil:
			r.p.o.Logger.Warn("rebase and resolve's story not read", "component", "serve", "root", r.p.e.Root, "story", r.story, "job_id", job.ID, "err", err.Error())
		case !flow.WaitsBeforeLane(it.Type, it.Status):
			back := approveState(flow)
			job.Outcome = closeout.OutcomeLeft
			job.Reason = fmt.Sprintf("%s, no longer in %s, so flai left it as it is: %s; flai move %s %s moves it back to %s, ready to accept",
				leftReview(r.story, it), beforeLaneStates(flow), passed, r.story, back, back)
			return
		default:
			stays = it.Status
		}
	}
	job.Outcome = closeout.OutcomeStayed
	job.Reason = fmt.Sprintf("%s, so %s stays in %s, %s", passed, r.story, stays, until)
}

// resolveToMerger is the journal outcome, under resolveMethod, of a rebase
// and resolve job that handed its rebase's stop to the merger and left the
// story where it waits (ADR-0401 §3).
const resolveToMerger = "handed to the merger"

// stayForMerger records in job, whose rebase of branch onto base stopped on
// conflicts the job handed to the merger, that the story, read again, stays
// where it waits before the validating lane, its approval kept and no thread
// opened, with the outcome stayed in review and a reason naming the merge
// and what waits, and journals the same (ADR-0401 §3); a story that left
// those states is recorded as left, as stay records it.
func (r *resolveJob) stayForMerger(repo *workitem.Repo, job *closeout.Job, branch, base string) {
	stopped := fmt.Sprintf("rebase and resolve job %s: the rebase of %s onto %s stopped on conflicts in %s, which the merger has: %s; the rebase waits in the worktree",
		job.ID, branch, base, workitem.Shorten(r.conflicts, 10), r.merge.Waits())
	r.stayAs(repo, job, stopped, "held from the validating lane until its merge is settled: once every file is approved, flai serve asks its rebase and resolve again, which continues the rebase and closes it out (ADR-0401 §3)")
	p := r.p
	p.journal(hostapi.Entry{Method: resolveMethod, By: autoResolveBy, Outcome: resolveToMerger, Detail: fmt.Sprintf("%s job %s: %s; %s", r.story, job.ID, job.Reason, job.Outcome)})
	p.o.Logger.Info("rebase and resolve left its story waiting for the merger", "component", "serve", "root", p.e.Root, "story", r.story, "job_id", job.ID,
		"round", r.merge.Round, "pending", r.merge.Pending(), "outcome", job.Outcome)
}

// resolveToAgent is the journal outcome, under resolveMethod, of a rebase
// and resolve job that left its rebase's stop for the story's agent and the
// story where it waits (ADR-0401 §3).
const resolveToAgent = "handed to its agent"

// stayForAgent opens the story's thread for the rebase's stop the job left
// for its agent (openRebaseStopped), naming the paths, the commit of base,
// and the job's log, or why the job did not continue the rebase the agent
// asked it to (uncontinuedText), and records in job that the story, read again, stays
// where it waits before the validating lane, its approval kept, with the
// outcome stayed in review and a reason naming the thread, and journals the
// same (ADR-0401 §3); a story that left those states is recorded as left, as
// stay records it. It answers true. When the thread cannot be opened,
// which nothing then starts the agent on, it aborts the rebase, as the job
// does when neither the merger nor the agent can take it, and answers false
// for settle to send the story back (ADR-0401 §5).
func (r *resolveJob) stayForAgent(repo *workitem.Repo, job *closeout.Job, branch, base, log string) bool {
	p := r.p
	state := workitem.Review
	var th *threads.Thread
	err := errors.New("flai serve could not open the project")
	if repo != nil {
		if it, gerr := repo.Get(r.story); gerr == nil {
			state = it.Status
		}
		who := "rebase and resolve job " + job.ID + askedBy(job)
		text := r.rebaseStoppedText(who, branch, base, sendback.MainHead(gitOf(p.o), repo), state, log)
		if r.uncontinued != nil {
			text = r.uncontinuedText(who, state, log)
		}
		th, err = r.openRebaseStopped(repo, text)
	}
	if err != nil {
		p.o.Logger.Warn("rebase stop's thread for the story's agent not opened; the job aborts the rebase and sends the story back", "component", "serve", "root", p.e.Root, "story", r.story, "job_id", job.ID, "err", err.Error())
		r.dropAgentStop(err)
		return false
	}
	job.Thread = th.ID
	stopped := fmt.Sprintf("rebase and resolve job %s: the rebase of %s onto %s stopped on conflicts in %s, which the merger cannot take, so the rebase waits in the worktree for %s's agent, which flai serve starts on %s, %s",
		job.ID, branch, base, workitem.Shorten(r.conflicts, 10), r.story, th.ID, th.Title)
	if r.uncontinued != nil {
		stopped = fmt.Sprintf("rebase and resolve job %s did not continue the rebase of %s onto %s, which waits in the worktree for %s's agent, as %s says: %s",
			job.ID, branch, base, r.story, th.ID, r.uncontinued.brief)
	}
	r.stayAs(repo, job, stopped, "held from the validating lane until its agent has continued the rebase and a close-out has passed at its head; it is not sent back (ADR-0401 §3)")
	p.journal(hostapi.Entry{Method: resolveMethod, By: autoResolveBy, Outcome: resolveToAgent, Detail: fmt.Sprintf("%s job %s: %s; %s", r.story, job.ID, job.Reason, job.Outcome)})
	p.o.Logger.Info("rebase and resolve left its story waiting for its agent", "component", "serve", "root", p.e.Root, "story", r.story, "job_id", job.ID,
		"thread", th.ID, "paths", r.conflicts, "outcome", job.Outcome)
	return true
}

// stopped records in job, which the verify pass stopped at the step it was
// at because its story left the states where it waits before the
// validating lane, review with the lane or the baseline, that it stopped there
// with the outcome left review, and why: the story's state, read again, who
// moved it there and when, and a rebase that still waits in the worktree
// (ADR-0325 §3). Nothing is sent back. A story that cannot be read is said to
// have left those states, and one whose project could not be opened, repo
// nil, to have left review.
func (r *resolveJob) stopped(repo *workitem.Repo, job *closeout.Job) {
	job.Verdict, job.StoppedAt, job.Outcome = closeout.VerdictStopped, r.leftAt, closeout.OutcomeLeft
	where := r.story + " left review"
	if repo != nil {
		flow := repo.Flow()
		in := beforeLaneStates(flow)
		where = r.story + " left " + in
		it, err := repo.Get(r.story)
		switch {
		case err != nil:
			r.p.o.Logger.Warn("rebase and resolve's story not read", "component", "serve", "root", r.p.e.Root, "story", r.story, "job_id", job.ID, "err", err.Error())
		case flow.WaitsBeforeLane(it.Type, it.Status):
			where = leftReview(r.story, it) + ", back in " + it.Status + " after it left it"
		default:
			where = leftReview(r.story, it) + ", no longer in " + in
		}
	}
	job.Reason = fmt.Sprintf("%s, so flai serve stopped rebase and resolve job %s during its %s and left the story as it is", where, job.ID, r.leftAt)
	if r.leftAt == closeout.StepRebase && r.waits != "" {
		job.Reason += "; the rebase still waits in the worktree: " + r.waits
	}
}

// leftReview says where story, it, is now that it left the states where it
// waits before the validating lane: "S-nnnn is in <state>, moved there by
// <by> at <time>", from its last transition.
func leftReview(story string, it *workitem.Item) string {
	s := fmt.Sprintf("%s is in %s", story, it.Status)
	if n := len(it.Transitions); n > 0 {
		last := it.Transitions[n-1]
		s += fmt.Sprintf(", moved there by %s at %s", last.By, last.At)
	}
	return s
}

// sendBack moves the story, read again, back to the state the workflow's
// send back takes it to, as storygit.SentBackAuthor with reason, and opens
// the send back's thread titled title and saying text, or writes on the one
// still open, recording both in job, and commits what they wrote to the main
// checkout on the main branch, a commit that fails only warned of (S-0922).
// A send back over the job's rebase that stopped on conflicts writes its
// line of the conflict log, and, when it repeats an earlier send back of the
// story over the same paths with only flai's commits on the main branch
// between, asks the operator on the thread too (S-0922). A story that no
// longer waits before the validating lane, in review with the lane or the
// baseline, is left as it is, its outcome closeout.OutcomeLeft, and job's
// reason says where it is; so is one in a project that could not be opened,
// repo nil, with no outcome.
func (r *resolveJob) sendBack(repo *workitem.Repo, job *closeout.Job, reason, title string, text func(back string) string) {
	p, now := r.p, r.p.o.Now()
	warn := func(msg string, err error) {
		p.o.Logger.Warn(msg, "component", "serve", "root", p.e.Root, "story", r.story, "job_id", job.ID, "err", err.Error())
	}
	if repo == nil {
		job.Reason = fmt.Sprintf("%s; but flai serve could not open the project at %s, so nothing was sent back: tell its agent with flai thread new --on %s", reason, p.e.Root, r.story)
		return
	}
	it, err := repo.Get(r.story)
	if err != nil {
		job.Reason = fmt.Sprintf("%s; but flai serve could not read %s (%v), so nothing was sent back: tell its agent with flai thread new --on %s", reason, r.story, err, r.story)
		warn("rebase and resolve's story not read", err)
		return
	}
	if flow := repo.Flow(); !flow.WaitsBeforeLane(it.Type, it.Status) {
		job.Outcome = closeout.OutcomeLeft
		job.Reason = fmt.Sprintf("%s, no longer in %s, so flai left it as it is: %s", leftReview(r.story, it), beforeLaneStates(flow), reason)
		return
	}
	back := sendback.Target(repo.Flow(), it)
	// what the send back writes is committed on the main branch, so that the
	// agent's sync rebases onto what the next acceptance sees (S-0922)
	writes := sendback.Begin(gitOf(p.o), repo, r.story)
	if _, err := repo.Transition(it, back, storygit.SentBackAuthor, reason, now); err != nil {
		job.Reason = fmt.Sprintf("%s; but flai could not move %s back to %s (%v): the operator moves it with flai move %s %s", reason, r.story, back, err, r.story, back)
		warn("rebase and resolve's story not sent back", err)
		return
	}
	job.Outcome, job.Reason = closeout.OutcomeSentBack, reason
	met, logged := r.logConflict(repo, now)
	refusedText, steps := AgentRefusedText(r.story, r.agentRefused)
	th, err := sendback.Thread(repo, r.story, title, text(back)+refusedText, now, slices.Concat(steps, []actions.Action{actions.RebaseAndResolve(r.story)})...)
	if err != nil {
		writes.Commit(p.o.Logger, it.Path)
		job.Reason += fmt.Sprintf("; but its thread could not be opened (%v): tell its agent with flai thread new --on %s", err, r.story)
		warn("rebase and resolve's send back thread not opened", err)
		return
	}
	job.Thread = th.ID
	p.o.Logger.Info("story sent back from rebase and resolve", "component", "serve", "root", p.e.Root, "story", r.story, "job_id", job.ID,
		"to", back, "stopped_at", job.StoppedAt, "paths", r.conflicts, "thread", th.ID)
	// a stop the merger has is the merger's to settle, not the operator's
	if logged && r.merge == nil {
		r.escalateRepeat(repo, job, th.ID, met)
	}
	writes.Commit(p.o.Logger, it.Path, th.Path)
}

// logConflict writes the conflict log's line of the send back of the job's
// story over the rebase of its own that stopped on r.conflicts and that it
// aborted, met at now, with the files flai resolves itself left out of its
// paths and the main branch's head (S-0922), and answers it; false when
// there is none: no path in conflict, a rebase that still waits in the
// worktree, or a stop on files flai resolves alone.
func (r *resolveJob) logConflict(repo *workitem.Repo, now time.Time) (storygit.Conflict, bool) {
	if len(r.conflicts) == 0 || r.waits != "" {
		return storygit.Conflict{}, false
	}
	git := gitOf(r.p.o)
	c := storygit.Conflict{At: now, Story: r.story, Where: storygit.WhereResolve, Paths: r.conflicts, Main: sendback.MainHead(git, repo)}
	return storygit.RecordConflict(repo.CacheDir(), c, issues.SyncFiles(repo, r.story, git, r.p.o.Now), r.p.o.Logger)
}

// escalateRepeat asks the operator on the send back's thread id when met,
// the conflict log's line of the job's stop, repeats an earlier send back of
// its story (sendback.Escalate, S-0922), and adds so to job's reason. One it
// cannot judge or write is warned of, and the send back stands.
func (r *resolveJob) escalateRepeat(repo *workitem.Repo, job *closeout.Job, id string, met storygit.Conflict) {
	p := r.p
	prev, err := sendback.Escalate(gitOf(p.o), repo, id, met, p.o.Now())
	if err != nil {
		p.o.Logger.Warn("repeated send back not told to the operator", "component", "serve", "root", p.e.Root, "story", r.story, "job_id", job.ID, "thread", id, "err", err.Error())
		return
	}
	if prev == nil {
		return
	}
	job.Reason += fmt.Sprintf("; it repeats the send back at %s over the same paths with only flai's commits on the main branch since, so %s awaits the operator", prev.At.UTC().Format(workitem.TimeFormat), id)
	p.o.Logger.Info("repeated send back told to the operator", "component", "serve", "root", p.e.Root, "story", r.story, "job_id", job.ID, "thread", id,
		"paths", met.Paths, "earlier", prev.At, "earlier_main", prev.Main, "main", met.Main)
}

// base is the main branch the story's branch was rebased onto, or words for
// it when git cannot say.
func (r *branchRebase) base() string {
	base, err := storygit.MainBranch(gitOf(r.p.o), r.p.e.Root)
	if err != nil || base == "" {
		return "the main branch"
	}
	return base
}

// askedBy is who asked for job, as the thread names them.
func askedBy(job *closeout.Job) string {
	if job.By == "" {
		return ""
	}
	return ", which " + job.By + " asked for,"
}

// conflictText is what the send back's thread tells the story's agent when
// job's rebase of branch onto base stopped on conflicts: each path, what flai
// did with the rebase, how the agent settles them, closes out, and comes back
// to review, and where the job's output is.
func (r *resolveJob) conflictText(job *closeout.Job, branch, base, log, back string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "flai serve's rebase and resolve job %s%s rebased `%s` onto `%s`, and the rebase stopped on conflicts that the merge of the issue files, the ADR index, the issue summary, the shared markdown files, and the Go files whose sides only add declarations did not settle", job.ID, askedBy(job), branch, base)
	if len(r.conflicts) > 0 {
		b.WriteString(", in:\n\n")
		for _, path := range r.conflicts {
			fmt.Fprintf(&b, "- `%s`\n", path)
		}
		b.WriteString("\n")
	} else {
		b.WriteString(".\n\n")
	}
	story := r.story
	if r.waits != "" {
		fmt.Fprintf(&b, "The rebase still waits in `%s`: %s. flai moved %s back to %s. "+
			"This thread is for %s's agent, which settles the conflicts; the operator does not. "+
			"In its worktree, resolve each path that still conflicts, `git add` it, and run `flai stream sync %s`, which continues the rebase, or run `git rebase --abort` and then `flai stream sync %s`; ",
			r.worktree, r.waits, story, back, story, story, story)
	} else {
		fmt.Fprintf(&b, "flai aborted the rebase, so `%s` and `%s` are as they were, and moved %s back to %s. "+
			"This thread is for %s's agent, which settles the conflicts; the operator does not. "+
			"In its worktree, run `flai stream sync %s`, resolve each path it stops on, `git add` it, and run `flai stream sync %s` again, which continues the rebase; ",
			branch, base, story, back, story, story, story)
	}
	fmt.Fprintf(&b, "then close out again, with the MCP tool `verify` or `flai verify %s --job`, and move %s to review again. "+
		"The move of %s back to review resolves this thread. %s The job's whole output is in `%s`.",
		story, story, story, sendback.RebaseAgain(story), log)
	return b.String()
}

// mergerText is what the send back's thread tells the story's agent when
// job's rebase of branch onto base stopped on conflicts that the job, which
// who names, handed to the merger (ADR-0400 §5): each path, the rebase merge
// that holds them and what waits, that the rebase waits in the worktree, that
// the agent leaves the paths to the merger and the operator, and how it
// continues the rebase once every file is approved, closes out, and comes
// back, as until says; back is where flai moved the story.
func (r *branchRebase) mergerText(branch, base, log, back, who, until string) string {
	var b strings.Builder
	story := r.story
	fmt.Fprintf(&b, "flai serve's %s rebased `%s` onto `%s`, and the rebase stopped on conflicts that the merge of the issue files, the ADR index, the issue summary, the shared markdown files, and the Go files whose sides only add declarations did not settle, in:\n\n", who, branch, base)
	for _, path := range r.conflicts {
		fmt.Fprintf(&b, "- `%s`\n", path)
	}
	fmt.Fprintf(&b, "\nThe merger has them: %s. The rebase waits in `%s`, and flai moved %s back to %s. "+
		"The merger settles the conflicts in the worktree and records each block with `flai upgrade resolve --story %s`; the operator settles a block it leaves open on the dashboard's merge page, `/merge/%s`. "+
		"This thread is for %s's agent, which leaves the conflicting paths alone meanwhile: `flai stream sync %s` refuses, naming what waits, until every file is approved, and once they are, flai stages them and `flai stream sync %s` continues the rebase. "+
		"Then close out again, with the MCP tool `verify` or `flai verify %s --job`, and %s `%s` shows what waits. The job's whole output is in `%s`.",
		r.merge.Waits(), r.worktree, story, back, story, story, story, story, story, story, until, storygit.MergeStatus(story), log)
	return b.String()
}

// stepText is what the send back's thread tells the story's agent when job's
// rebase of branch onto base could not be made, or its close-out after it
// stopped or failed: the step, its findings, at most resolveFindings with
// more counted, in one block the project's markdown lint passes whatever a
// tool printed (mdlint.Fenced, I-0614), where the job's output is, and how
// the agent fixes it, closes out, and comes back to review.
func (r *resolveJob) stepText(job *closeout.Job, branch, base, log, back string, findings []verify.Finding, more int) string {
	var b strings.Builder
	story := r.story
	if !r.rebased {
		fmt.Fprintf(&b, "flai serve's rebase and resolve job %s%s could not rebase `%s` onto `%s`: `flai stream sync %s` stopped on no path in conflict, as when the worktree has uncommitted changes or git failed, and left no rebase waiting, so the close-out did not run.\n\n", job.ID, askedBy(job), branch, base, story)
	} else {
		fmt.Fprintf(&b, "flai serve's rebase and resolve job %s%s rebased `%s` onto `%s` cleanly, and the close-out after it %s.\n\n", job.ID, askedBy(job), branch, base, stoppedWhere(job.StoppedAt, -1))
	}
	if len(findings) > 0 {
		b.WriteString("Its findings, from the story's last verify report:\n\n")
		var said strings.Builder
		for _, f := range findings {
			said.WriteString(f.Text())
		}
		b.WriteString(mdlint.Fenced(said.String()) + "\n\n")
		if more > 0 {
			fmt.Fprintf(&b, "And %d more.\n\n", more)
		}
	}
	fmt.Fprintf(&b, "Its whole output is in `%s`.\n\n", log)
	fmt.Fprintf(&b, "flai moved %s back to %s. "+
		"This thread is for %s's agent, which fixes it; the operator does not. "+
		"In its worktree, run `flai stream sync %s`, fix what stopped it, close out again, with the MCP tool `verify` or `flai verify %s --job`, and move %s to review again. "+
		"The move of %s back to review resolves this thread. %s",
		story, back, story, story, story, story, story, sendback.RebaseAgain(story))
	return b.String()
}

// stepFindings are the findings rep, the story's verify report, holds for
// step, at most resolveFindings, and how many more there are; none when rep
// is not the job's own run, newest, or names no such step.
func stepFindings(rep verify.Report, newest bool, step string) ([]verify.Finding, int) {
	if !newest || step == "" {
		return nil, 0
	}
	for _, s := range rep.Steps {
		if s.Name != step {
			continue
		}
		if len(s.Findings) <= resolveFindings {
			return s.Findings, s.Omitted
		}
		return s.Findings[:resolveFindings], len(s.Findings) - resolveFindings + s.Omitted
	}
	return nil, 0
}

// stoppedWhere says where a close-out ended that did not pass: "stopped at
// <step>", with n findings when n is not negative, or "failed at no step its
// verify report names" for step "".
func stoppedWhere(step string, n int) string {
	if step == "" {
		return "failed at no step its verify report names"
	}
	s := "stopped at " + step
	switch {
	case n == 1:
		s += " with 1 finding"
	case n > 1:
		s += fmt.Sprintf(" with %d findings", n)
	}
	return s
}
