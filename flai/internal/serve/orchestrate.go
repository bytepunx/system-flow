package serve

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/conventions"
	"github.com/bytepunx/system-flow/flai/internal/cron"
	"github.com/bytepunx/system-flow/flai/internal/harness"
	"github.com/bytepunx/system-flow/flai/internal/hostapi"
	"github.com/bytepunx/system-flow/flai/internal/inbox"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/mergequeue"
	"github.com/bytepunx/system-flow/flai/internal/roles"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workflow"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// The orchestrator, run for a project while the orchestrate host action is
// on (S-0218), for reasons (ADR-0209).
//
// An orchestrator per served project looks whenever the project's launcher
// does: when its work items or threads change, when an agent ends, and every
// minute, and when the reasons it holds come due between those. At each look
// it reads the inbox's catch-up as the orchestrator would, under a cursor of
// flai serve's own (serveCursor), and queues as a reason each event a
// trigger in the orchestrator's role file matches (orchestratorTriggers,
// reasonsOf), a thread event on a thread the orchestrator owns read by the
// owner rule, so that a reply to it is a reason once (ownedThreads,
// ADR-0407); orchestration.schedule coming round is one too. The queue is
// kept per project in serve/orchestrate-reasons.json, so that a flai serve
// started again loses none. With the action on, no run going, and the
// orchestrator not held, it starts one run once orchestration.coalesce has
// passed since the first reason was queued, or at once for the operator's
// asked, with every reason queued, in the project's main checkout with the
// project's orchestration agent (orchestration.agent over agent) and the
// harness's orchestrator request, as orchestrator, with FLAI_ROLE=orchestrate
// and the reasons in FLAI_REASONS. A start takes the reasons it was given
// out of the queue, and a run that fails gives them back; one refused keeps
// them, and after a failed run the next is started no sooner
// than orchestrateRetry later, so that a run that fails at once does not
// spin. Reasons that come while a run goes wait for its end, and start the
// next run at the first look after it. With nothing queued, nothing starts:
// a run that ends is not started again by itself. A run going past
// orchestration.run_timeout is stopped at the next look, journalled and
// logged, and recorded stopped, which is no failure (orchestrate_timeout.go).
//
// Inside orchestration.quiet_hours, a span of each day in the host's local
// time, only the operator's asked starts a run, with every reason queued
// (ADR-0378). The reasons of events wait for the span's end and start one run
// then; a time of the schedule's is dropped, unless the schedule has none
// outside the span (comesRound). A run going when the span starts goes on.
//
// The action turned on, or found on at flai serve's first look with no
// queue kept, queues one asked reason, and none of the catch-up's history.
// While it is off the schedule keeps up, nothing is queued, and nothing is
// written in the project; the look that finds it turned on takes the events
// since as history, so that turning it on does not act on the past; and a
// run going is stopped as Stop stops a story's agent.
//
// Like the planner's, the run is recorded in serve/agents.json, under
// orchestrator, the newest alone; its log is the orchestrator's
// (Dir.ActivityLogs); and once it has ended, its activity since its last
// activity_log is logged in wip/agents/orchestrator.md. It is no story's
// agent: the in-progress limit does not count it, and it holds no story back.
//
// The operator may stop it and hold it stopped, and start it, from its
// dashboard page or in a shell (S-0228, OrchestratorStop and
// OrchestratorStart). The hold is kept on its run in serve/agents.json:
// while it is held no look starts it, and turning the action off lifts it.

// orchestrateRetry is how long after a failed run the orchestrator is
// started again.
const orchestrateRetry = time.Minute

// orchestrateOff is the activity of a run stopped because the orchestrate
// host action was turned off.
const orchestrateOff = "stopped: orchestrate turned off"

// orchestrateHeld is the activity of a run the operator stopped and held
// stopped (S-0228).
const orchestrateHeld = "stopped: stopped from the dashboard"

// orchestrator runs the orchestrator for one project while the orchestrate
// host action is on (S-0218).
type orchestrator struct {
	o       Options
	e       Entry
	starter *launcher

	mu sync.Mutex
	// said is the refusal to start last recorded, or why the budget state
	// held the last start, as logged, so that a look every minute does not
	// record or log it again; "" when the last start was neither.
	said string
	// seen is the run as the last look left it, its session and whether it
	// was held, so that a run started or held by a process of its own (flai
	// serve orchestrate start or stop) is told to the dashboard at the next
	// look (S-0228); "" before the first look.
	seen string
	// cadence follows orchestration.schedule.
	cadence cadence
	// zone is the time zone orchestration.quiet_hours is in: the host's.
	zone *time.Location
	// quietUntil is the end of the quiet hours last logged as holding a
	// start, so that a look every minute does not log it again.
	quietUntil time.Time
	// warned are the failures to read the project warned of, so that a look
	// every minute does not warn of them again.
	warned map[string]bool
	// offTold are the replies to the orchestrator's threads logged as not
	// starting it while the action is off, each by its thread and its time,
	// so that each is logged once (tellOff).
	offTold map[string]bool
	// wake is sent on when the reasons queued come due between looks, and
	// timer sends it.
	wake  chan struct{}
	timer *time.Timer
}

// newOrchestrator is the orchestrator for project e, starting its runs with
// starter, the project's launcher. orchestration.schedule's times before now
// do not come round, but for a frequency the queue kept the mark of, which
// goes on from it (ADR-0378 §2).
func newOrchestrator(o Options, e Entry, starter *launcher) *orchestrator {
	now := o.Now().UTC()
	r := &orchestrator{o: o, e: e, starter: starter, cadence: cadence{mark: now}, zone: time.Local, warned: map[string]bool{}, wake: make(chan struct{}, 1)}
	if repo, err := workitem.Open(e.Root); err == nil {
		r.cadence.see(repo.Manifest.Orchestration.Schedule, now)
		if mark, ok := o.Dir.reasonQueue(e.Root).marked(r.cadence.spec); ok && mark.Before(now) {
			r.cadence.mark = mark
		}
	}
	return r
}

// queueBatches reports whether the merge queue batches for project e with
// manifest m, as flai serve's queue pass judges it: the merge-queue host
// action on, accept_reviews on, and local acceptance (ADR-0173, S-0403), and
// no validating lane in its workflow, flow (ADR-0394 §5).
func queueBatches(o Options, e Entry, m manifest.Manifest, flow workflow.Workflow) bool {
	return mergequeue.Batches(o.Host.Enabled != nil && o.Host.Enabled(hostapi.ActionMergeQueue, e.Root), m, flow)
}

// orchestratorEnqueues reports whether the orchestrator's start prompt for
// project e tells it to enqueue each story it has verified with queue_add in
// place of accepting it: while the merge queue batches (queueBatches), and in
// a project whose workflow, flow, has the validating lane, where the enqueue
// is the story's approval, which the lane lands (ADR-0394 §4). It is the
// prompt's alone: queueBatches, false under the lane, still says whether
// flai verify leaves the tiers marked queue to a batch and whether the
// auto-resolve trigger passes over an enqueued story.
func orchestratorEnqueues(o Options, e Entry, m manifest.Manifest, flow workflow.Workflow) bool {
	if _, lane := flow.Lane(workflow.TypeStory); lane {
		return true
	}
	return queueBatches(o, e, m, flow)
}

// look queues the reasons the events since the last look give while the
// action is on, and starts the orchestrator for those queued once they are
// due (reasonQueue.due) and no run is going, unless the operator holds it
// stopped (S-0228), the last run ended on the harness's usage limit and its
// provider's budget state holds (S-0534), or the last run failed otherwise
// less than orchestrateRetry ago. A start takes the reasons it was given,
// and a run that fails gives them back (reasonQueue.settle); while
// the budget state holds, they stay queued (ADR-0209 §5). A last run on the
// usage limit waits for the budget state alone, not orchestrateRetry: the
// first look once the state no longer holds starts the next. A start the
// budget state holds otherwise, as when another role's run set it, records
// nothing, so it is not a failure orchestrateRetry counts, and the next look
// tries again. A start held for its image job waits for it, and is made
// again once it ends; a start that failed with its image job waits for a
// reason queued after it, which asks for another job (S-0751). A run going
// past orchestration.run_timeout is stopped
// (stopOverdue). Inside orchestration.quiet_hours only an asked reason starts
// a run (quiet). While the action is off it keeps up with the events and the
// schedule and queues nothing, stops the run going, which also lifts the
// hold, and logs each reply to a thread it owns once (tellOff, ADR-0407 §4). While the manifest turns the orchestrator's agent off
// (orchestration.agent.enabled false, ADR-0372 § 4) it keeps up and queues
// nothing as well, but leaves a run going to end, and logs why it starts
// nothing once until the reason changes.
func (r *orchestrator) look(ctx context.Context) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var cfg AgentConfig
	if r.o.Agent != nil {
		cfg = r.o.Agent(r.e.Root)
	}
	run := r.o.Dir.AgentStates()[r.e.Root].Orchestrator
	r.notice(run)
	now := r.o.Now().UTC()
	repo, err := openRepo(r.o, r.e.Root)
	if err != nil {
		r.warnOnce("orchestrator could not read the project", err)
	}
	if !cfg.Orchestrate {
		r.said = ""
		if run.live() {
			r.stop(run)
		}
		r.unhold()
		if repo != nil {
			r.keepUp(repo, now)
			r.tellOff(repo, "orchestrate is off")
		}
		return
	}
	if repo == nil {
		return
	}
	if err := agentOff("the orchestrator", "orchestration.agent", repo.Manifest.Orchestration.Agent); err != nil {
		// turned off in the manifest (ADR-0372 § 4): it keeps up as while
		// the action is off, so that turned on it does not act on the past,
		// leaves a run going to end, and says why it starts nothing once
		r.keepUp(repo, now)
		if run.live() {
			r.stopOverdue(repo.Manifest.Orchestration, run, now)
			return
		}
		if r.said != err.Error() {
			r.starter.log("orchestrator not started", "reason", err.Error())
		}
		r.said = err.Error()
		return
	}
	q := r.gather(repo, now, runStarted(run))
	switch {
	case run.live():
		r.stopOverdue(repo.Manifest.Orchestration, run, now)
		return
	case run != nil && run.Held:
		return
	case run.startHeld():
		// its start waits for its image job (S-0751), or for the project's
		// HTTP MCP server, which flai host starts after flai serve (I-0476),
		// and is made again once the wait is over
		return
	case run != nil && run.Outcome == OutcomeFailed && run.ImageJob != "" && !q.queuedSince(run.Ended):
		// its start failed with its image job: only a reason that came after
		// asks for another, so that the failure is not tried again every
		// orchestrateRetry (S-0751)
		return
	case run != nil && run.UsageLimited:
		if _, held := r.starter.budgetHolds(runBudgetKey(run)); held {
			return
		}
	case run != nil && run.Outcome == OutcomeFailed && !r.due(run):
		return
	}
	if r.quiet(repo.Manifest.Orchestration, q, now) {
		return
	}
	coalesce, err := repo.Manifest.Orchestration.CoalesceDuration()
	if err != nil {
		r.warnOnce("orchestration coalesce not valid", err)
		coalesce = manifest.DefaultCoalesce
	}
	ready, at := q.due(now, coalesce)
	if !ready {
		if !at.IsZero() {
			r.wakeIn(at.Sub(now))
		}
		return
	}
	r.starter.mu.Lock()
	defer r.starter.mu.Unlock()
	r.said, _ = r.starter.orchestrate(ctx, cfg, repo.Manifest.OrchestrationAgent(), r.said, orchestratorEnqueues(r.o, r.e, repo.Manifest, repo.Flow()), q.Reasons)
	run = r.o.Dir.AgentStates()[r.e.Root].Orchestrator
	r.seen = seenAs(run) // told as it was recorded
}

// gather reads the events since the last look as the orchestrator, under
// serveCursor, each thread event on a thread it owns read by the owner rule
// with since when its newest run started (ownedThreads), and queues those its
// triggers match, and
// orchestration.schedule when it has come round, and returns the queue. The
// action turned on, or on at the first look with no queue kept, queues an
// asked reason in their place: what came before is history.
func (r *orchestrator) gather(repo *workitem.Repo, now, since time.Time) reasonQueue {
	items, events := r.catchUp(repo, now)
	events = ownedThreads(repo, events, since)
	triggers := r.triggers(repo)
	sched := r.schedule(repo.Manifest.Orchestration, now)
	due := r.comesRound(sched, r.quietSpan(repo.Manifest.Orchestration), now) && scheduled(triggers)
	queued := 0
	q, err := r.o.Dir.updateReasonQueue(r.e.Root, func(q *reasonQueue) {
		q.mark(sched, r.cadence.mark)
		if !q.On {
			q.On = true
			queued = q.add(now, askedReason(askedTurnedOn, now))
			return
		}
		queued = q.add(now, reasonsOf(repo.Flow(), events, triggers, items)...)
		if due {
			queued += q.add(now, scheduleReason(sched, now))
		}
	})
	if err != nil {
		r.starter.warn("orchestrator reasons not kept", "err", err)
	}
	if queued > 0 {
		r.starter.log("orchestrator reasons queued", "queued", queued, "waiting", len(q.Reasons))
	}
	return q
}

// keepUp, while the action is off, marks the schedule as come round, keeping
// no mark for the next flai serve, and empties the queue. It reads no events and writes nothing in the project:
// the look that finds the action turned on takes the catch-up's events since
// as history and queues asked in their place (gather), so that turned on the
// orchestrator does not act on the past.
func (r *orchestrator) keepUp(repo *workitem.Repo, now time.Time) {
	r.cadence.see(repo.Manifest.Orchestration.Schedule, now)
	r.cadence.mark = now
	if _, err := r.o.Dir.updateReasonQueue(r.e.Root, func(q *reasonQueue) { q.On = false; q.clear(); q.mark(nil, now) }); err != nil {
		r.starter.warn("orchestrator reasons not kept", "err", err)
	}
}

// catchUp is the project's items, archive included, and the events since
// serveCursor's last look as the orchestrator reads them: its own changes
// left out, and threads that await it or the operator. A failure is warned
// of once, and is no events.
func (r *orchestrator) catchUp(repo *workitem.Repo, now time.Time) ([]*workitem.Item, []inbox.Event) {
	items, err := repo.List(true)
	if err != nil {
		r.warnOnce("orchestrator could not read the project", err)
		return nil, nil
	}
	events, _, err := inbox.CatchUp(repo, inbox.Reader{Agent: workitem.ActivityOrchestrator, Cursor: serveCursor}, "", true, now, items)
	if err != nil {
		r.warnOnce("orchestrator could not read the project's events", err)
		return items, nil
	}
	return items, events
}

// ownedThreads are events with each thread event on a thread the
// orchestrator owns read by the owner rule (ADR-0407 §2, §3), from the thread
// file, threads.ReplyToOwner: a reply to the orchestrator that no run started
// after it covers, since being when its newest run started, makes the event
// await the orchestrator, by the reply's author at the reply's time, so that
// awaits-orchestrator holds and its reason is thread:TH-nnnn; with no reply,
// as for its own entry, a resolve, or flai's notice, or with one a run
// covers, an event that awaits the orchestrator is dropped. An event that
// awaits the operator stays as it is, under ADR-0350's rule, so that a
// pending recommendation is the operator's. A thread on a story that is done,
// cancelled, or archived starts no one (ADR-0407 §4): an event on it that
// awaits the orchestrator is dropped, whoever replied, and one that awaits the
// operator stays. Any other thread another owns, or none, keeps the inbox's
// rule that it awaits the orchestrator when it takes part in it (ADR-0181),
// and so does one whose file cannot be read.
func ownedThreads(repo *workitem.Repo, events []inbox.Event, since time.Time) []inbox.Event {
	out := make([]inbox.Event, 0, len(events))
	for _, e := range events {
		if e.Kind != inbox.Thread {
			out = append(out, e)
			continue
		}
		th, err := threads.Get(repo, e.ID)
		if err != nil {
			out = append(out, e)
			continue
		}
		owner, reply := threads.ReplyToOwner(repo, th)
		switch {
		case e.Fields[inbox.FieldAwaits] != "operator" && onFinishedStory(repo, th):
			// starts no one
		case owner.Kind != threads.OwnerOrchestrator:
			out = append(out, e)
		case reply != nil && !coveredBy(reply.At, since):
			out = append(out, replyEvent(repo.Flow(), e, *reply))
		case e.Fields[inbox.FieldAwaits] == "operator":
			out = append(out, e)
		}
	}
	return out
}

// onFinishedStory reports whether th is on a story that is done, cancelled,
// or archived, the test threads.OwnerOf makes for a thread with no owner.
func onFinishedStory(repo *workitem.Repo, th *threads.Thread) bool {
	story := threads.StoryOf(repo, th)
	if story == "" {
		return false
	}
	it, err := repo.Get(story)
	return err == nil && (it.Archived || it.Closed())
}

// runStarted is when run started, zero for no run or a start that does not
// parse.
func runStarted(run *AgentRun) time.Time {
	if run == nil {
		return time.Time{}
	}
	t, _ := time.Parse(time.RFC3339, run.Started)
	return t
}

// tellOff logs, while why turns the orchestrator off, each reply to a
// thread it owns that it is not started for (ADR-0407 §4), once per reply:
// one line for a look that finds any it has not logged, naming their
// threads.
func (r *orchestrator) tellOff(repo *workitem.Repo, why string) {
	replies, err := threads.RepliesToOwners(repo)
	if err != nil {
		r.warnOnce("orchestrator could not read the threads", err)
		return
	}
	told := map[string]bool{}
	var fresh []string
	for _, rep := range replies {
		if rep.Owner.Kind != threads.OwnerOrchestrator {
			continue
		}
		key := rep.Thread + "|" + rep.Entry.At
		told[key] = true
		if !r.offTold[key] {
			fresh = append(fresh, rep.Thread)
		}
	}
	r.offTold = told
	if len(fresh) > 0 {
		r.starter.log("orchestrator not started for replies", "reason", why, "threads", strings.Join(fresh, ","), "count", len(fresh))
	}
}

// triggers are the orchestrator's triggers, from its role file in repo's
// design folder or else builtinTriggers on repo's workflow.
func (r *orchestrator) triggers(repo *workitem.Repo) []roles.Trigger {
	all, _, err := roles.Load(repo.Root, repo.Manifest.Layout["design"])
	if err != nil {
		r.warnOnce("orchestrator role file not read", err)
	}
	return orchestratorTriggers(repo.Flow(), all)
}

// schedule is orchestration.schedule parsed, nil when it is unset or cannot
// be parsed, which is warned of once. A schedule set or changed comes round
// first at its next time from now.
func (r *orchestrator) schedule(o manifest.Orchestration, now time.Time) *cron.Schedule {
	r.cadence.see(o.Schedule, now)
	sched, err := o.OrchestrationSchedule()
	if err != nil {
		r.warnOnce("orchestration schedule not valid", err)
		return nil
	}
	return sched
}

// quietSpan is orchestration.quiet_hours parsed, the span that contains no
// time when it is unset or cannot be parsed, which is warned of once.
func (r *orchestrator) quietSpan(o manifest.Orchestration) cron.Span {
	span, err := o.QuietSpan()
	if err != nil {
		r.warnOnce("orchestration quiet hours not valid", err)
	}
	return span
}

// quiet says whether orchestration.quiet_hours hold the orchestrator at now:
// inside the span, with no asked reason in q, it starts nothing. The reasons
// queued then wait for the span's end, when the loop is woken for them, and
// the hold is logged once a span.
func (r *orchestrator) quiet(o manifest.Orchestration, q reasonQueue, now time.Time) bool {
	span, local := r.quietSpan(o), now.In(r.zone)
	if !span.Contains(local) || q.asked() {
		return false
	}
	if len(q.Reasons) == 0 {
		return true
	}
	end := span.End(local)
	r.wakeIn(end.Sub(now))
	if !end.Equal(r.quietUntil) {
		r.quietUntil = end
		r.starter.log("orchestrator held for quiet hours", "quiet_hours", span.String(), "until", end.Format(time.RFC3339), "waiting", len(q.Reasons))
	}
	return true
}

// scheduleAhead is how far ahead a schedule's times are looked at for one
// outside the quiet hours: a week of them, and a day more.
const scheduleAhead = 8 * 24 * time.Hour

// comesRound says whether sched comes round at now. A time inside the quiet
// hours is dropped: it is marked as come round and is no reason. But when the
// schedule's next time, and every other within scheduleAhead, is inside them
// too, dropping would silence it for good, so it stays due and comes round at
// their end (ADR-0378 §8).
func (r *orchestrator) comesRound(sched *cron.Schedule, quiet cron.Span, now time.Time) bool {
	if !quiet.Contains(now.In(r.zone)) {
		return r.cadence.due(sched, now)
	}
	if sched == nil || !scheduleDue(*sched, r.cadence.mark, now) {
		return false
	}
	for next := sched.Next(now); !next.IsZero(); next = sched.Next(next) {
		if !quiet.Contains(next.In(r.zone)) {
			r.cadence.mark = now
			break
		}
		if next.Sub(now) > scheduleAhead {
			break
		}
	}
	return false
}

// wakeIn has the serving loop look again in d, when the reasons queued come
// due, in place of any earlier wake.
func (r *orchestrator) wakeIn(d time.Duration) {
	if r.timer != nil {
		r.timer.Stop()
	}
	r.timer = time.AfterFunc(max(d, 0), func() {
		select {
		case r.wake <- struct{}{}:
		default:
		}
	})
}

// warnOnce warns of err with msg the first time it is seen.
func (r *orchestrator) warnOnce(msg string, err error) {
	if key := msg + "\x00" + err.Error(); !r.warned[key] {
		r.warned[key] = true
		r.starter.warn(msg, "err", err)
	}
}

// notice tells the dashboard of run when the last look left another, or the
// same one held otherwise: a process of its own, which tells no dashboard,
// started or held it since. The first look tells nothing.
func (r *orchestrator) notice(run *AgentRun) {
	seen := seenAs(run)
	if seen == r.seen {
		return
	}
	if r.seen != "" && run != nil && r.starter.changed != nil {
		r.starter.changed(run)
	}
	r.seen = seen
}

// seenAs is what notice compares of the orchestrator's run.
func seenAs(run *AgentRun) string {
	if run == nil {
		return "none"
	}
	return fmt.Sprintf("%s held=%t", run.Session, run.Held)
}

// unhold lifts the operator's hold on the orchestrator, if there is one,
// because the action was turned off (S-0228): turned on again, it starts the
// orchestrator. The dashboard is told, as of a run that ended.
func (r *orchestrator) unhold() {
	if run := r.o.Dir.AgentStates()[r.e.Root].Orchestrator; run == nil || !run.Held {
		return
	}
	var lifted *AgentRun
	r.o.Dir.updateAgent(r.e.Root, func(s *AgentState) {
		if cur := s.Orchestrator; cur != nil && cur.Held {
			c := *cur
			c.Held = false
			s.put(&c)
			lifted = &c
		}
	})
	if lifted == nil {
		return
	}
	r.seen = seenAs(lifted)
	r.starter.log("orchestrator no longer held stopped, since orchestrate was turned off", "pid", lifted.PID)
	if r.starter.changed != nil {
		r.starter.changed(lifted)
	}
}

// queuedSince reports whether q holds a reason queued after at, an RFC 3339
// time; one whose time cannot be read counts as after.
func (q reasonQueue) queuedSince(at string) bool {
	since, err := time.Parse(time.RFC3339, at)
	if err != nil {
		return true
	}
	for _, r := range q.Reasons {
		queued, err := time.Parse(time.RFC3339, r.Queued)
		if err != nil || queued.After(since) {
			return true
		}
	}
	return false
}

// due says whether orchestrateRetry has passed since run ended; a run whose
// end cannot be read is due.
func (r *orchestrator) due(run *AgentRun) bool {
	ended, err := time.Parse(time.RFC3339, run.Ended)
	return err != nil || !r.o.Now().Before(ended.Add(orchestrateRetry))
}

// stop ends run, the orchestrator's, because the action was turned off, as
// halt does, marked stopped, and journals and logs the stop.
func (r *orchestrator) stop(run *AgentRun) {
	h := r.halt(run, func(marked *AgentRun, at string) { marked.Stopped = at })
	r.journalStop(h.at, fmt.Sprintf("stopped the orchestrator %s, since orchestrate was turned off: %s", run.Agent, h.what))
	r.starter.log("orchestrator stopped", "pid", run.PID, "signalled", h.signalled, "killed", h.killed)
}

// halted is what halt did to a run: when it marked it, what it did in the
// journal's words, and whether it signalled and killed its process group.
type halted struct {
	at, what          string
	signalled, killed bool
}

// halt ends run, the orchestrator's, as Stop ends a story's agent: mark
// marks it first, at the time given, so that whoever settles it records why
// it was stopped and not a failure, its process group is asked to end while
// it is still the one flai started, and made to once o.StopGrace has passed,
// and a run on the container harness has its container stopped by its name
// (stopContainer, ADR-0247 §2). The launcher waiting for it settles its end;
// when none does, it is settled here. Its caller journals and logs the stop.
func (r *orchestrator) halt(run *AgentRun, mark func(marked *AgentRun, at string)) halted {
	l := r.starter
	h := halted{at: r.o.Now().UTC().Format(time.RFC3339)}
	r.o.Dir.updateAgent(r.e.Root, func(s *AgentState) {
		if cur := s.Orchestrator; cur.same(run) && cur.live() {
			marked := *cur
			mark(&marked, h.at)
			s.put(&marked)
		}
	})
	if run.running() {
		h.signalled = true
		_ = TerminateGroup(run.PID)
		if !gone(run.PID, r.o.stopGrace()) {
			h.killed = true
			_ = KillGroup(run.PID)
			gone(run.PID, 2*time.Second)
		}
	}
	// the container's docker client was signalled; the container goes by its name
	contained := ""
	if run.live() && run.Harness == harness.Container {
		var cfg AgentConfig
		if r.o.Agent != nil {
			cfg = r.o.Agent(r.e.Root)
		}
		contained = l.stopContainer(cfg, run)
	}
	l.mu.Lock()
	if cur := r.o.Dir.AgentStates()[r.e.Root].Orchestrator; cur.same(run) && cur.live() && !l.waiting[run.PID] {
		l.orchestrateEnded(cur, nil)
	}
	l.mu.Unlock()
	switch {
	case h.killed:
		h.what = fmt.Sprintf("killed its process group (pid %d), which had not ended %s after it was asked to", run.PID, r.o.stopGrace())
	case h.signalled:
		h.what = fmt.Sprintf("ended its process group (pid %d)", run.PID)
	default:
		h.what = fmt.Sprintf("recorded it as stopped: pid %d is no longer the orchestrator flai started", run.PID)
	}
	if contained != "" {
		h.what += "; " + contained
	}
	return h
}

// journalStop journals a stop of the orchestrator made at, saying detail.
func (r *orchestrator) journalStop(at, detail string) {
	if l := r.starter; l.record != nil {
		l.record(hostapi.Entry{At: at, Action: hostapi.ActionOrchestrate, Method: "serve.orchestrate", Project: r.e.Key, Root: r.e.Root, By: "flai serve",
			Outcome: "done", Detail: detail})
	}
}

// orchestrate starts the orchestrator with agent for reasons, records the
// run, journals it with its reasons, and returns why it was refused before it
// could be started, "" when it was not, and whether it was started. An agent
// that names no harness starts with the host's command, or flai's built-in
// default when none is set (ADR-0261). It is refused when the harness
// refuses the request, as claude-code
// does without the project's orchestrator definition, and when the agent's
// harness's provider is not whole or its key is not set (ADR-0369). A refusal that is
// said, the one returned last time, is not recorded, journalled, or logged
// again. queue says the merge queue batches for the project, which the
// orchestrator's prompt then says, so that it enqueues the stories it has
// verified instead of accepting them (S-0403). The run is given the reasons'
// lines in FLAI_REASONS (harness.Request.Reasons). Its start, each retry's
// included, is an agent event on the orchestrator's role, saying why it was
// started and for which reasons, and so is a start it could not make, once
// as it is journalled (S-0532). A start the budget state of its provider
// holds is not made and nothing is recorded (spawnGatedWith, S-0534): held is
// that state, nil when it was not held, and why it is held is returned as
// said, logged when it is not the one said last, so that a hold is logged
// once per state. The reasons a run is started for are taken out of the
// queue before the run is waited on, so that an end that comes at once
// settles them (reasonQueue.take). A start that could not be made takes
// none: a reply to a thread it owns among them stays queued, awaiting it,
// and the failure, recorded once while said holds it, logs their threads
// (replyThreads, ADR-0407 §4); a start the budget state holds keeps them
// too, and the first look once it clears starts the run for them.
func (l *launcher) orchestrate(ctx context.Context, cfg AgentConfig, agent *manifest.Agent, said string, queue bool, reasons []orchestrateReason) (string, *Budget) {
	now := l.now().UTC()
	last := l.dir.AgentStates()[l.entry.Root].Orchestrator
	run := &AgentRun{Agent: workitem.ActivityOrchestrator, Started: now.Format(time.RFC3339), Session: newSession()}
	if agent != nil {
		run.Model = agent.Model
	}
	entry := hostapi.Entry{At: run.Started, Action: hostapi.ActionOrchestrate, Method: "serve.orchestrate", Project: l.entry.Key, Root: l.entry.Root, By: "flai serve"}
	fail := func(err error) {
		run.Error, run.Ended, run.Outcome, run.Why = err.Error(), run.Started, OutcomeFailed, "could not be started: "+err.Error()
		l.keepFailure(run, err)
		l.told(run)
		entry.Outcome, entry.Detail = "failed", "the orchestrator could not be started: "+run.Error
		if l.record != nil {
			l.record(entry)
		}
		l.warn("orchestrator could not be started", "harness", run.Harness, "err", run.Error)
		if ths := replyThreads(reasons); len(ths) > 0 {
			// the replies stay queued, awaiting it, for the next start
			// (ADR-0407 §4)
			l.log("orchestrator not started for replies", "reason", run.Error, "harness", run.Harness, "threads", strings.Join(ths, ","), "count", len(ths))
		}
		appendAgentEvent(l.entry.Root, run, inbox.AgentFailed, run.Why, l.warn)
	}
	refuse := func(err error) (string, *Budget) {
		if err.Error() != said {
			fail(err)
		}
		return err.Error(), nil
	}
	// flai's built-in default when nothing names a harness and no command is
	// set (ADR-0261)
	agent = cfg.startAgent(agent)
	// the harness its name resolves to, on that harness's settings (ADR-0372)
	on, err := cfg.harnessFor("the orchestrator", agent)
	name, adapter := on.name, on.adapter
	run.Harness = name
	if err != nil {
		return refuse(err)
	}
	spec, keys, err := l.startOf(on.cfg, run, adapter, name, harness.Request{Role: conventions.RoleOrchestrate, Root: l.entry.Root, Project: l.entry.Key, Agent: on.agent,
		Name: run.Agent, Flai: cfg.Flai, Session: run.Session, Queue: queue, Reasons: reasonLines(reasons), PrimeReasons: primeReasons(Options{Workflow: l.flow}.flow(), reasons)})
	if w := startWait(nil); errors.As(err, &w) {
		// held for its image job or the project's HTTP MCP server, with what
		// started it, and made again once the wait is over (holdFor, S-0751,
		// I-0476): no failure is recorded
		l.holdFor(ctx, run, w, func(ctx context.Context) bool {
			_, held := l.orchestrate(ctx, cfg, agent, "", queue, reasons)
			return held != nil
		})
		return said, nil
	}
	if err != nil {
		return refuse(err)
	}
	cmd, out, held, err := l.spawnGatedWith(ctx, run, spec.Argv, workitem.ActivityOrchestrator, now, append(spec.Env, keys...), spec.Stdin)
	if held != nil {
		why := budgetHeldWhy(*held, now)
		if why != said {
			l.log("orchestrator start held", "provider", held.Provider, "until", held.Until.UTC().Format(time.RFC3339), "reason", why)
		}
		return why, held
	}
	if err != nil {
		fail(err)
		return "", nil
	}
	l.told(run)
	entry.Outcome, entry.Detail = "done", fmt.Sprintf("started %s as %s (pid %d) for %s; log %s", run.startedSaid(), run.Agent, run.PID, reasonsSaid(reasons), run.Log)
	if l.record != nil {
		l.record(entry)
	}
	l.log("orchestrator started", "harness", run.Harness, "command", run.Command, "pid", run.PID, "reasons", len(reasons))
	appendAgentEvent(l.entry.Root, run, inbox.AgentStarted, orchestrateWhy(last, reasons), l.warn)
	// the reasons are taken before the run's end can settle them: a run that
	// ends at once, before the look that started it comes back to take them,
	// would otherwise settle nothing, and the take after it would hold the
	// reasons as taken for a run already ended, so that a failed run's
	// reasons were never given back (ADR-0209 §5)
	if _, err := l.dir.updateReasonQueue(l.entry.Root, func(q *reasonQueue) { q.take(run.Session, reasons) }); err != nil {
		l.warn("orchestrator reasons not kept", "err", err)
	}
	l.await(cmd, out, run.PID, func(code int) { l.orchestrateEnded(run, &code) })
	return "", nil
}

// orchestrateEnded records an orchestrator run as ended, with its exit code
// when it was seen: failed on a failed exit, worked otherwise, an exit
// nobody saw included, and stopped when it was stopped. It journals the end,
// save a stop's, which the stop journals, and logs the run's activity since
// the last entry in the orchestrator's activity document, with its final
// reply as the summary, or, when it was stopped, orchestrateHeld when the
// operator held it stopped, the why stopOverdue marked it with when it ran
// past orchestration.run_timeout, and orchestrateOff otherwise. A run
// stopOverdue marked is stopped, for that why, whatever its exit, and its
// stop is no failure (overdueWhy). An activity that
// cannot be logged is warned of, and the run stays recorded as it ended. The
// end, a stop's included, is an agent event on the orchestrator's role,
// appended once, by the end that recorded the run as ended first (S-0532):
// a stop settled here and by the launcher that waits for it is told once.
// A run whose log ends on the harness's usage limit is failed on it, with
// why naming the limit, whether its exit was seen or not, and marked so
// (limitEnded), so that look holds the next start on its provider's budget
// state rather than orchestrateRetry; every end feeds that state once
// (budgetEnd, S-0534).
func (l *launcher) orchestrateEnded(run *AgentRun, exit *int) {
	ended := *run
	ended.Ended, ended.Exit = l.now().UTC().Format(time.RFC3339), exit
	ended.Outcome, ended.Why = OutcomeWorked, ""
	lim, _ := runLimit(run, l.warn)
	ended.limitEnded(lim)
	switch {
	case lim != nil:
		ended.Outcome, ended.Why = OutcomeFailed, limitWhy(lim)
	case exit != nil && *exit != 0:
		ended.Outcome, ended.Why = OutcomeFailed, fmt.Sprintf("ended (exit %d)", *exit)
	}
	overdue := overdueWhy(l.dir.AgentStates()[l.entry.Root].Orchestrator, run)
	if overdue != "" {
		ended.Outcome, ended.Why = OutcomeStopped, overdue
	}
	first := l.ended(&ended)
	if first {
		appendAgentEnd(l.entry.Root, &ended, l.warn)
	}
	l.budgetEnd(&ended, lim, first)
	l.settleReasons(&ended)
	args := []any{"pid", run.PID, "outcome", ended.Outcome}
	if exit != nil {
		args = append(args, "exit", *exit)
	}
	l.log("orchestrator ended", args...)
	summary := ""
	if ended.Outcome == OutcomeStopped {
		switch {
		case ended.Held:
			summary = orchestrateHeld
		case overdue != "":
			summary = overdue
		default:
			summary = orchestrateOff
		}
	} else if l.record != nil {
		e := hostapi.Entry{At: ended.Ended, Action: hostapi.ActionOrchestrate, Method: "serve.orchestrate", Project: l.entry.Key, Root: l.entry.Root, By: "flai serve",
			Outcome: "done", Detail: fmt.Sprintf("the orchestrator %s (pid %d) ended, %s", run.Agent, run.PID, ended.Outcome)}
		if ended.Outcome == OutcomeFailed {
			e.Outcome, e.Detail = "failed", e.Detail+": "+ended.Why
		}
		l.record(e)
	}
	if _, err := logRunEnd(l.dir, l.entry.Root, l.entry.Key, workitem.ActivityOrchestrator, run.Log, "", summary, nil); err != nil {
		l.warn("orchestrator activity not logged", "err", err)
	}
}

// orchestrateWhy is why the orchestrator was started, for its started agent
// event (S-0532): for reasons, named as reasonsSaid names them, and, told by
// last, the run recorded before it, the operator's start of one they held
// stopped, or a start after a run that failed, saying how it failed.
func orchestrateWhy(last *AgentRun, reasons []orchestrateReason) string {
	why := "started"
	switch {
	case last == nil:
	case last.Held:
		why = "the operator started it again, held stopped until now,"
	case last.Outcome == OutcomeFailed && last.Why != "":
		why = "started again after its last run failed (" + last.Why + "),"
	}
	return why + " for " + reasonsSaid(reasons)
}

// settleReasons lets go of the reasons run took, now that it has ended: a
// run that failed, on the usage limit or otherwise, gives them back to the
// queue, so that the next run takes them (reasonQueue.settle, ADR-0209 §5).
func (l *launcher) settleReasons(run *AgentRun) {
	given := 0
	if _, err := l.dir.updateReasonQueue(l.entry.Root, func(q *reasonQueue) { given = q.settle(run.Session, run.Outcome == OutcomeFailed) }); err != nil {
		l.warn("orchestrator reasons not kept", "err", err)
	}
	if given > 0 {
		l.log("orchestrator reasons given back", "pid", run.PID, "reasons", given)
	}
}
