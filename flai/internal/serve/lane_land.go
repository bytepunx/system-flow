package serve

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/closeout"
	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/hostapi"
	"github.com/bytepunx/system-flow/flai/internal/mergequeue"
	"github.com/bytepunx/system-flow/flai/internal/metrics"
	"github.com/bytepunx/system-flow/flai/internal/preview"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workflow"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// The validating lane's landing and its send-backs (ADR-0394 § Decision 2,
// steps 4 and 5, and choice 7). Once a story's state job for its entry into
// the lane (workflow.Lane) passes, flai serve lands it through flai accept
// <story> --by=<approver> --lane=<job> in the main checkout, as the merge
// queue lands a batch's story (ADR-0176): with this flai's executable,
// FLAI_AGENT naming flai serve, and none of the variables that mark an
// agent's run. The approver is who approved the story, as the merge queue's
// state records the approval (mergequeue.State.EnqueuedAs); a story the lane
// holds with no approval, as one the operator moved in by hand, is left for
// the operator to accept. The job verified the story over the main it lands
// on, so the landing waits on no close-out of its own.
//
// A landing flai accept refuses is judged as the merge queue judges a
// batch's (mergequeue.Land, ADR-0234), with what the acceptance's own gates
// read: main moved by paths that overlap the story (preview.LaneMainMove),
// which restarts its job in the lane at main's new head (laneMainMoved,
// lane_restart.go); the story's change would overwrite files the main
// checkout has not committed (mergequeue.OverwrittenBy), or the landing's
// preflight finds something on the main checkout, either of which leaves
// the story in the lane, the preflight's hold followed by the lane's pull
// with its one thread to the operator (lookLane); and otherwise the story's
// own reason, such as a thread opened on it or a criterion unticked, which
// returns it from the lane to the state before it, by the workflow's
// transition with no effect, its approval withdrawn. A story left in the
// lane, unlanded, whose job passed, lands on a later look that finds
// nothing holding it (lookLanding), with no new state job: its entry had
// its job (entryHadJob). A story that flai serve's look owes a send back, for
// the operator's reply or overrule on a thread on it, waits for that and does
// not land (landHeldByReply).
//
// Each send-back out of the lane, the state job's for a rebase that stopped
// or a suite that failed and the kluster pass's for a deploy or checks that
// failed, withdraws the story's approval, as the merge queue's send-back
// dequeues the story (mergequeue.SendBack), and is journalled once
// (laneSentBack). A rebase that stops on conflicts the merger or the story's
// agent takes, in the state job or in flai accept --lane at the landing, is
// no send-back: the story returns to review with the stop and keeps its
// approval (laneBackToReview, ADR-0401 §5). In each case the story leaves
// the lane at once, so that the lane's next look has its room.

const (
	// laneLandedMethod is the journal method of a story the lane landed,
	// laneSentBackMethod of one sent back out of the lane, and
	// laneReturnedMethod of one returned to the state before the lane as its
	// landing was refused for its own reason. None is a validation: flai
	// stats counts none of them among the close-outs, the rebase and resolve
	// jobs, or the state jobs.
	laneLandedMethod   = "lane.landed"
	laneSentBackMethod = "lane.sent_back"
	laneReturnedMethod = "lane.returned"
	// noLaneJob names the job of a send-back out of the lane when the
	// story's state job cannot be read.
	noLaneJob = "none"
)

// Why flai serve's landing of a story its state job verified in the lane
// waits, as the reason field of the log line that says so, once while it
// stands for the job (landWaits).
const (
	// landHeld is a landing the preflight's hold on the main checkout holds:
	// the story stays in the lane and lands on the look that finds main clean.
	landHeld = "held"
	// landDirtyMain is a landing held as the story's change would overwrite
	// files the main checkout has not committed: the story stays in the lane
	// and lands on a look that finds them clean.
	landDirtyMain = "dirty_main"
	// landReplied is a landing held as the operator has replied on a thread on
	// the story, or overruled a decision there, since it came to wait, or the
	// delegate has decided one: flai serve sends the story back for it, and it
	// does not land first.
	landReplied = "replied"
	// landMainMoved is a landing main's move by paths that overlap the story
	// refuses (ADR-0394 choice 6) that restarts nothing, as its entry was
	// restarted at that head of main already or the head cannot be read:
	// the story stays in the lane, its approval kept (laneMainMoved).
	landMainMoved = "main_moved"
	// landNotRun is a landing that did not run, or whose refusal could not
	// be acted on: the story stays in the lane and a later look tries again,
	// but for a refusal that could not return it, which is not tried again
	// for the same job.
	landNotRun = "not_run"
	// landRefused is the key of a story whose landing was refused for its
	// own reason but which could not be returned to the state before the
	// lane, so that its job's landing is not tried again.
	landRefused = "refused"
)

// laneLander lands story, which by approved, on the lane's state job job,
// from the main checkout dir, as flai accept <story> --by=<by> --lane=<job>
// does; a *laneRefusal when flai accept ran and refused, any other error
// when it could not run.
type laneLander func(ctx context.Context, dir, story, by, job string) error

// laneRefusal is a landing flai accept ran and refused, exiting non-zero.
type laneRefusal struct{ err error }

func (r *laneRefusal) Error() string { return r.err.Error() }
func (r *laneRefusal) Unwrap() error { return r.err }

// flaiLaneLander is the laneLander flai serve lands a story with: exe, this
// flai's own executable, run with run as flai accept <story> --by=<by>
// --lane=<job> in dir, with the environment flaiAccepter gives the merge
// queue's landing (acceptEnv). Its error carries the command and its last
// lines on standard error (acceptFailed).
func flaiLaneLander(run commandRunner, exe func() (string, error)) laneLander {
	return func(ctx context.Context, dir, story, by, job string) error {
		flai, err := exe()
		if err != nil {
			return fmt.Errorf("this flai's executable is not known: %w", err)
		}
		args := []string{"accept", story, "--by=" + by, "--lane=" + job}
		stderr, err := run(ctx, dir, acceptEnv(os.Environ()), flai, args...)
		if err == nil {
			return nil
		}
		said := acceptFailed(args, stderr, err)
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			return &laneRefusal{err: said}
		}
		return said
	}
}

// laneLanding is what the verify pass keeps for the lane's landing: how it
// lands, what it reads to judge a refusal, and what it last logged of each
// story waiting to land. The state job's goroutine and the one lookLanding
// starts both land, never the same story at once (track).
type laneLanding struct {
	// accept lands a story; flaiLaneLander but in a test.
	accept laneLander
	// mainMoved is how main moved since the job rebased the story over it,
	// with why when by paths the acceptance's gate does not pass over, as
	// the job judges it while it runs and the landing once it passed;
	// preview.LaneMainMove but in a test.
	mainMoved func(r execx.Runner, repo *workitem.Repo, it *workitem.Item, j closeout.Job) preview.LaneMove
	// overwrites are the files the main checkout has not committed that the
	// story's change would overwrite; mergequeue.OverwrittenBy but in a test.
	overwrites func(r execx.Runner, repo *workitem.Repo, story string) ([]string, error)

	mu sync.Mutex
	// said is, by story, the outcome and the job of the wait last logged,
	// so that a wait that stands is logged once.
	said map[string]string
	// restarts is, by story, the entry into the lane and the head of main
	// its state job was last restarted at, so that an entry is restarted
	// once per head (lane_restart.go).
	restarts map[string]string
}

// newLaneLanding is the lane's landing as flai serve runs it.
func newLaneLanding() *laneLanding {
	return &laneLanding{accept: flaiLaneLander(runCommand, os.Executable), mainMoved: preview.LaneMainMove, overwrites: mergequeue.OverwrittenBy,
		said: map[string]string{}, restarts: map[string]string{}}
}

// restartedAt is the head of main story's entry into the lane at entry was
// last restarted at, "" when it was not.
func (l *laneLanding) restartedAt(story string, entry time.Time) string {
	l.mu.Lock()
	defer l.mu.Unlock()
	at, head, _ := strings.Cut(l.restarts[story], " ")
	if at != entry.UTC().Format(time.RFC3339Nano) {
		return ""
	}
	return head
}

// markRestarted records that story's entry into the lane at entry was
// restarted at main's head head.
func (l *laneLanding) markRestarted(story string, entry time.Time, head string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.restarts[story] = entry.UTC().Format(time.RFC3339Nano) + " " + head
}

// saidOnce reports whether key is new for story, recording it.
func (l *laneLanding) saidOnce(story, key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.said[story] == key {
		return false
	}
	l.said[story] = key
	return true
}

// saidKey is what was last logged of story's wait.
func (l *laneLanding) saidKey(story string) string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.said[story]
}

// forget forgets what was logged of story's wait, once main's move restarted
// its job, so that the next job's wait is logged again.
func (l *laneLanding) forget(story string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.said, story)
}

// left forgets what was logged of story's wait and its restarts, once it
// left the lane.
func (l *laneLanding) left(story string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.said, story)
	delete(l.restarts, story)
}

// laneOf is flow's validating lane for stories when state is it, by its name
// or an alias.
func laneOf(flow workflow.Workflow, state string) (workflow.Lane, bool) {
	lane, ok := flow.Lane(workflow.TypeStory)
	if !ok {
		return workflow.Lane{}, false
	}
	s, ok := flow.State(state)
	return lane, ok && s.Name == lane.State
}

// laneJobPassed reports whether j, a state job, ended, passed, and left the
// story in its state, for story it's entry into the state it is in now.
func laneJobPassed(it *workitem.Item, j closeout.Job) bool {
	return j.State == it.Status && j.Entry.Equal(it.EnteredAt().UTC()) && !j.Running() &&
		j.Verdict == closeout.VerdictPassed && j.Outcome == closeout.OutcomeStayedInState
}

// lookLanding lands, each in the background as its story's one job, every
// story in the project's validating lane whose state job for its entry
// passed and which has not landed: one whose landing was held by the main
// checkout, or which flai serve stopped under, lands on a look that finds
// nothing holding it, without a new state job. While the preflight holds
// the lane it lands nothing: the lane's pull runs the preflight again and
// clears the hold once main is clean (lookLane). It lands nothing while an
// upgrade waits on the drain (ADR-0320), and a story whose job runs, or
// whose landing does, or a request of which is being answered, is left to it.
func (p *verifyPass) lookLanding(ctx context.Context) {
	if _, holding := p.drain.holding(); holding {
		return
	}
	repo, err := openRepo(p.o, p.e.Root)
	if err != nil {
		return
	}
	flow := repo.Flow()
	lane, ok := flow.Lane(workflow.TypeStory)
	if !ok {
		return
	}
	if st, err := mergequeue.ReadState(repo.CacheDir()); err != nil || st.PreflightHeld() {
		return
	}
	items, err := repo.List(false)
	if err != nil {
		return
	}
	for _, it := range items {
		if ctx.Err() != nil {
			return
		}
		if it.Type != workitem.Story {
			continue
		}
		if s, ok := flow.State(it.Status); !ok || s.Name != lane.State || p.busy(it.ID) {
			continue
		}
		j, ok, err := closeout.ReadStateJob(repo.CacheDir(), it.ID)
		if err != nil || !ok || !laneJobPassed(it, j) || p.landing.saidKey(it.ID) == landRefused+" "+j.ID {
			continue
		}
		if err := p.track(it.ID, j.ID, it.Status); err != nil {
			var busy *storyBusy
			if errors.As(err, &busy) {
				continue // it lands on the look after what has it now
			}
			return // the drain's: no story lands until it lifts
		}
		p.wg.Add(1)
		go func() {
			defer p.wg.Done()
			defer p.forgetState(j.Story, j.ID)
			p.landLane(ctx, j)
		}()
	}
}

// landLane lands story j.Story, which its state job j verified in the
// validating lane, as the comment at the head of this file says. It does
// nothing when j is not a passed job of the story's entry into the lane it
// is still in, or the project cannot be opened. The caller holds the story
// busy meanwhile.
func (p *verifyPass) landLane(ctx context.Context, j closeout.Job) {
	story := j.Story
	if ctx.Err() != nil {
		return
	}
	// a project that cannot be opened is looked at again by lookLanding
	repo, err := openRepo(p.o, p.e.Root)
	if err != nil {
		return
	}
	flow := repo.Flow()
	lane, ok := laneOf(flow, j.State)
	if !ok {
		return
	}
	it, err := repo.Get(story)
	if err != nil {
		p.landWaits(story, landNotRun, j.ID, "flai serve could not read the story to land it; a later look tries again", err)
		return
	}
	if !laneJobPassed(it, j) {
		return
	}
	st, err := mergequeue.ReadState(repo.CacheDir())
	if err != nil {
		p.landWaits(story, landNotRun, j.ID, "flai serve could not read the merge queue's state, which holds the approvals, so the story does not land; a later look tries again", err)
		return
	}
	a, ok := st.EnqueuedAs(story)
	if !ok {
		p.landWaits(story, landNotRun, j.ID, fmt.Sprintf("%s has no approval in the merge queue's state, as when the operator moved it into %s by hand, so flai serve lands nothing: the operator accepts it with flai accept %s", story, lane.State, story), nil)
		return
	}
	if st.PreflightHeld() {
		p.landWaits(story, landHeld, j.ID, "the landing's preflight holds the validating lane on the main checkout, so the story does not land; flai serve lands it, without a new state job, on the look that finds main clean (ADR-0234)", nil)
		return
	}
	if p.landHeldByReply(repo, it, j) || p.landHeldByMain(repo, it, j) {
		return
	}
	err = p.landing.accept(ctx, mainCheckout(repo), story, a.By, j.ID)
	if err == nil {
		p.laneLanded(repo, lane, it, j, a)
		return
	}
	if ctx.Err() != nil {
		return
	}
	var refusal *laneRefusal
	if !errors.As(err, &refusal) {
		p.landWaits(story, landNotRun, j.ID, "flai accept could not run to land the story; a later look tries again", err)
		return
	}
	if p.laneLeftByAccept(repo, lane, it, j, err) {
		return
	}
	// judged as the merge queue judges a batch's landing that failed: main's
	// state first, then the story's own reason (mergequeue.Land, ADR-0234)
	if p.landHeldByMain(repo, it, j) {
		return
	}
	d := mergequeue.Deps{Runner: gitOf(p.o), Now: p.o.Now, Preflight: p.lane.preflight, Log: p.o.Logger.With("root", p.e.Root, "key", p.e.Key)}
	clean, perr := mergequeue.PreflightLook(ctx, d, repo, true)
	switch {
	case perr != nil:
		p.landWaits(story, landNotRun, j.ID, fmt.Sprintf("flai accept refused the landing (%v), and the landing's preflight could not run to tell whether the main checkout or the story refused it; a later look tries again", err), perr)
	case !clean:
		p.landWaits(story, landHeld, j.ID, fmt.Sprintf("flai accept refused the landing (%v), and the landing's preflight found the main checkout not clean, so the lane holds with one thread to the operator; flai serve lands the story, without a new state job, on the look that finds main clean (ADR-0234)", err), nil)
	default:
		p.laneReturn(repo, lane, it, j, a, err)
	}
}

// landHeldByReply reports whether story it's landing on its state job j waits
// for the send back that flai serve's own look owes it (sendBackOnReplies),
// logging why: the operator replied on a thread on it, or overruled a decision
// there (ADR-0433 § 10), since it came to wait, or the delegate decided one. An
// acceptance the operator approved resolves the open threads it finds, so
// without this wait the story would land first, and a story blocked by hand,
// which no look sends back, would land while the thread says it goes back.
// Threads that cannot be read are a wait too, tried again at a later look.
func (p *verifyPass) landHeldByReply(repo *workitem.Repo, it *workitem.Item, j closeout.Job) bool {
	replies, err := threads.OperatorReplies(repo, it.ID, waitingSince(repo.Flow(), it))
	switch {
	case err != nil:
		p.landWaits(it.ID, landNotRun, j.ID, "flai serve could not read the threads on the story to tell whether the operator replied on one, so it does not land; a later look tries again", err)
	case len(replies) > 0:
		p.landWaits(it.ID, landReplied, j.ID, fmt.Sprintf("%s was answered on %s since it came to wait for its acceptance, so it does not land: flai serve sends it back to its agent once nothing stops the move", it.ID, replies[0].Thread), nil)
	default:
		return false
	}
	return true
}

// landHeldByMain reports whether story it's landing on its state job j
// waits on the main branch or the main checkout, before flai accept runs or
// after it refused, logging why: main moved by paths that overlap the story
// (laneMainMoved), or its change would overwrite files the main checkout has
// not committed, the files the merge queue holds a story back for
// (ADR-0178). What git cannot read is a wait too, tried again at a later
// look.
func (p *verifyPass) landHeldByMain(repo *workitem.Repo, it *workitem.Item, j closeout.Job) bool {
	git := gitOf(p.o)
	if m := p.landing.mainMoved(git, repo, it, j); m.Why != "" {
		p.laneMainMoved(it, j, m)
		return true
	}
	paths, err := p.landing.overwrites(git, repo, it.ID)
	switch {
	case err != nil:
		p.landWaits(it.ID, landNotRun, j.ID, "flai serve could not read which uncommitted files of the main checkout the story's change would overwrite, so it does not land; a later look tries again", err)
	case len(paths) > 0:
		p.landWaits(it.ID, landDirtyMain, j.ID, preview.DirtyMainMessage(it.ID, paths)+"; it stays in the validating lane and lands, without a new state job, on a look that finds them clean", nil)
	default:
		return false
	}
	return true
}

// landWaits logs, once while it stands for job, why story's landing waits,
// with reason as its reason, at warn with err when something could not be
// read or run.
func (p *verifyPass) landWaits(story, reason, job, why string, err error) {
	if !p.landing.saidOnce(story, reason+" "+job) {
		return
	}
	args := []any{"component", "serve", "root", p.e.Root, "key", p.e.Key, "story", story, "job_id", job, "reason", reason, "detail", why}
	if err != nil {
		p.o.Logger.Warn("story not landed from the validating lane", append(args, "err", err.Error())...)
		return
	}
	p.o.Logger.Info("story not landed from the validating lane", args...)
}

// laneLanded journals that the lane landed story it, which a approved, on
// its state job j, with the commit the main branch is at after it. flai
// accept --lane recorded the approval as landed in the merge queue's state,
// so nothing is withdrawn here.
func (p *verifyPass) laneLanded(repo *workitem.Repo, lane workflow.Lane, it *workitem.Item, j closeout.Job, a mergequeue.Enqueued) {
	p.landing.left(it.ID)
	at := p.o.Now().UTC()
	commit := mainHeadOf(gitOf(p.o), repo)
	p.journal(hostapi.Entry{At: at.Format(time.RFC3339), Method: laneLandedMethod, By: a.By, Outcome: "done",
		Detail: fmt.Sprintf("%s job %s landed from %s at %s, approved by %s at %s", it.ID, j.ID, lane.State, orUnknown(commit), a.By, a.At.UTC().Format(time.RFC3339))})
	p.o.Logger.Info("story landed from the validating lane", "component", "serve", "root", p.e.Root, "key", p.e.Key, "story", it.ID, "job_id", j.ID,
		"approved_by", a.By, "commit", commit)
}

// laneLeftByAccept reports whether story it, whose landing on its state job
// j flai accept refused with refusal, is no longer in the lane, read again
// from the repository: flai accept moved it itself, as it does when its
// rebase stops on conflicts. One it returned to the state before the lane,
// as it does when the merger or the story's agent takes the conflicts
// (ADR-0401 §5), keeps its approval, and the return is journalled
// (laneBackToReview), so that the lane takes it again in its approval order
// once the stop is settled. One it sent back, as it does when neither can
// take them (S-1027), is not returned to the state before the lane, which
// would undo the send-back; its approval is withdrawn and the send-back
// journalled, as every send-back out of the lane is (laneSentBack). A story
// that cannot be read again is left where it is, logged once, and a later
// look tries again.
func (p *verifyPass) laneLeftByAccept(repo *workitem.Repo, lane workflow.Lane, it *workitem.Item, j closeout.Job, refusal error) bool {
	fresh, err := repo.Get(it.ID)
	if err != nil {
		p.landWaits(it.ID, landNotRun, j.ID, fmt.Sprintf("flai accept refused the landing (%v), and the story could not be read again to tell whether it sent the story back; a later look tries again", refusal), err)
		return true
	}
	flow := repo.Flow()
	if _, in := laneOf(flow, fresh.Status); in {
		return false
	}
	p.landing.left(it.ID)
	if s, ok := flow.State(fresh.Status); ok && s.Name == lane.Approve {
		laneBackToReview(p.o, p.e, repo, it.ID, j.ID, metrics.CauseConflict, closeout.StepRebase, lane.State, s.Name, refusal.Error())
		return true
	}
	laneSentBack(p.o, p.e, repo, it.ID, j.ID, metrics.CauseConflict, closeout.StepRebase, lane.State, fresh.Status, "", "")
	return true
}

// laneBackToReview journals lane.returned once for story, which flai
// returned from the validating lane from to to, the state before it, with
// its approval kept, as its state job job's step step, or flai accept --lane
// at the landing, stopped for cause, with has saying who has the stop: the
// merger or the story's agent on its thread (ADR-0401 §5). By flai serve,
// with o's host, as project e, its detail "<story> job <job> returned from
// <from> to <to>, <approval> kept: cause=<cause> step=<step>: <has>", the
// approval read from the merge queue's state, "approval by <by>" or "no
// approval".
func laneBackToReview(o Options, e Entry, repo *workitem.Repo, story, job, cause, step, from, to, has string) {
	at := o.Now().UTC()
	kept := "no approval"
	if st, err := mergequeue.ReadState(repo.CacheDir()); err == nil {
		if a, ok := st.EnqueuedAs(story); ok {
			kept = "approval by " + a.By
		}
	}
	recordLane(o, e, hostapi.Entry{At: at.Format(time.RFC3339), Method: laneReturnedMethod, By: queueAuthor, Outcome: "done",
		Detail: fmt.Sprintf("%s job %s returned from %s to %s, %s kept: cause=%s step=%s: %s", story, job, from, to, kept, cause, step, has)})
	o.Logger.Info("story returned from the validating lane with its rebase's stop; its approval is kept", "component", "serve", "root", e.Root, "key", e.Key,
		"story", story, "job_id", job, "cause", cause, "step", step, "to", to, "approval", kept)
}

// laneReturn returns story it, whose landing on its state job j flai accept
// refused for its own reason, refusal, from the lane to the state before it,
// by the workflow's transition, as flai, with the reason; withdraws a's
// approval; and journals it. A move the workflow refuses leaves the story in
// the lane, logged once, and its job's landing is not tried again.
func (p *verifyPass) laneReturn(repo *workitem.Repo, lane workflow.Lane, it *workitem.Item, j closeout.Job, a mergequeue.Enqueued, refusal error) {
	at := p.o.Now().UTC()
	reason := fmt.Sprintf("flai serve's landing of %s on state job %s, as %s approved it, was refused for the story's own reason: %v; flai returned it to %s and withdrew its approval, so it lands once it is approved again (ADR-0394 choice 7)",
		it.ID, j.ID, a.By, refusal, lane.Approve)
	if _, err := repo.Transition(it, lane.Approve, workflow.MoverFlai, reason, at); err != nil {
		p.landWaits(it.ID, landRefused, j.ID, fmt.Sprintf("flai accept refused the landing for the story's own reason (%v), and flai could not return it to %s, so it stays in %s: the operator moves it with flai move %s %s", refusal, lane.Approve, lane.State, it.ID, lane.Approve), err)
		return
	}
	p.landing.left(it.ID)
	withdrawn := withdrawApproval(p.o, p.e, repo, it.ID, at)
	p.journal(hostapi.Entry{At: at.Format(time.RFC3339), Method: laneReturnedMethod, By: queueAuthor, Outcome: "done",
		Detail: fmt.Sprintf("%s job %s returned from %s to %s, %s: %v", it.ID, j.ID, lane.State, lane.Approve, approvalText(withdrawn), refusal)})
	p.o.Logger.Info("story returned from the validating lane; its landing was refused for its own reason", "component", "serve", "root", p.e.Root, "key", p.e.Key,
		"story", it.ID, "job_id", j.ID, "to", lane.Approve, "approved_by", a.By, "err", refusal.Error())
}

// withdrawApproval takes story's approval out of the merge queue's state, as
// flai serve, at at, as the merge queue's send-back dequeues a story, and
// answers who had approved it, "" when it was not approved. A state that
// cannot be written is warned of: the story has left the lane by then.
func withdrawApproval(o Options, e Entry, repo *workitem.Repo, story string, at time.Time) string {
	st, err := mergequeue.ReadState(repo.CacheDir())
	if err != nil {
		o.Logger.Warn("approval of a story out of the validating lane not withdrawn", "component", "serve", "root", e.Root, "key", e.Key, "story", story, "err", err.Error())
		return ""
	}
	a, ok := st.EnqueuedAs(story)
	if !ok {
		return ""
	}
	if _, err := mergequeue.Remove(repo, story, queueAuthor, at); err != nil {
		var refusal *mergequeue.Refusal
		if !errors.As(err, &refusal) {
			o.Logger.Warn("approval of a story out of the validating lane not withdrawn", "component", "serve", "root", e.Root, "key", e.Key, "story", story, "err", err.Error())
		}
		return ""
	}
	return a.By
}

// approvalText says whose approval was withdrawn, or that there was none.
func approvalText(by string) string {
	if by == "" {
		return "no approval to withdraw"
	}
	return "approval by " + by + " withdrawn"
}

// laneStep is a state job's step as a send-back's journal entry names it, in
// one word: rebase, suite:<name>, or kluster:<step>.
func laneStep(s closeout.StateStep) string {
	if s.Kind == closeout.StateStepSuite || s.Kind == closeout.StateStepKluster {
		return s.Kind + ":" + s.Name
	}
	return s.Name
}

// laneSentBack withdraws the approval of story, which flai sent back from
// the validating lane from to to, on thread, for cause, at its state job's
// step step, whose log is log, and journals lane.sent_back once, with
// o's host, as project e: by flai serve, its detail "<story> job <job>
// cause=<cause> step=<step>: sent back from <from> to <to>[ on <thread>],
// <approval>; log <log>". job is the state job of the story's entry, read
// from its state when "", noLaneJob when it cannot be.
func laneSentBack(o Options, e Entry, repo *workitem.Repo, story, job, cause, step, from, to, thread, log string) {
	at := o.Now().UTC()
	if job == "" {
		job = noLaneJob
		if j, ok, err := closeout.ReadStateJob(repo.CacheDir(), story); err == nil && ok {
			job = j.ID
		}
	}
	withdrawn := withdrawApproval(o, e, repo, story, at)
	on := ""
	if thread != "" {
		on = " on " + thread
	}
	recordLane(o, e, hostapi.Entry{At: at.Format(time.RFC3339), Method: laneSentBackMethod, By: queueAuthor, Outcome: "done",
		Detail: fmt.Sprintf("%s job %s cause=%s step=%s: sent back from %s to %s%s, %s; log %s", story, job, cause, step, from, to, on, approvalText(withdrawn), orUnknown(log))})
	o.Logger.Info("story sent back from the validating lane; its approval is withdrawn", "component", "serve", "root", e.Root, "key", e.Key,
		"story", story, "job_id", job, "cause", cause, "step", step, "to", to, "thread", thread, "approved_by", withdrawn)
}

// laneCause is the cause of a send-back out of the lane after the state
// job's step s failed, as flai stats reads send-backs (ADR-0394 choice 11):
// conflict for the rebase, kluster for a cluster step, suite for a suite.
func laneCause(s closeout.StateStep) string {
	switch s.Kind {
	case closeout.StateStepRebase:
		return metrics.CauseConflict
	case closeout.StateStepKluster:
		return metrics.CauseKluster
	}
	return metrics.CauseSuite
}

// recordLane records entry, of the validating lane, in o's host journal for
// project e, under the close-out action as the verify pass journals.
func recordLane(o Options, e Entry, entry hostapi.Entry) {
	if o.Host.Record == nil {
		return
	}
	entry.Action, entry.Project, entry.Root = closeOutAction, e.Key, e.Root
	o.Host.Record(entry)
}

// mainHeadOf is the commit repo's main branch is at, read through r in the
// main checkout; "" when git cannot say.
func mainHeadOf(r execx.Runner, repo *workitem.Repo) string {
	root := mainCheckout(repo)
	main, err := storygit.MainBranch(r, root)
	if err != nil {
		return ""
	}
	out, err := r.Run(root, "git", "rev-parse", "--verify", "--quiet", "refs/heads/"+main+"^{commit}")
	if err != nil {
		return ""
	}
	return strings.TrimSpace(out)
}

// orUnknown is s, or "unknown" when it is "".
func orUnknown(s string) string {
	if s == "" {
		return "unknown"
	}
	return s
}
