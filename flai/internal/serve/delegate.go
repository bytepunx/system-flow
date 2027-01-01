package serve

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/harness"
	"github.com/bytepunx/system-flow/flai/internal/inbox"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/roles"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/usage"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// The delegate (ADR-0433): a built-in role behind the delegate host action,
// which flai serve starts for the open threads that await the operator.
//
// A thread that needs a credential, one the delegate left, and one whose
// decision left the operator an act are theirs, and the condition holds for
// none of them. A thread left for its class is taken again once the operator
// turns that class on: the leave is an entry no run has taken, and the
// thread's leave no longer stands (threads.Thread.Left).
//
// A delegate per served project looks whenever the project's launcher does.
// At each look with the action on it reads the threads that await the
// operator, as the reminder does (awaitsOperator), and queues each the
// condition awaits-delegate holds for (roles.DelegateDue), once for each
// newest entry, while the role file's trigger names it on a thread event. A
// thread the condition holds for only after a wait has the loop look again
// then. Once orchestration.coalesce has passed since the first was queued,
// and no run goes, it starts one run for all of them, in the project's main
// checkout, as the merger is started: from the role file or the baseline,
// with the delegate's agent (roles.delegate.agent over agent), each thread a
// line of FLAI_REASONS. Threads queued while a run goes wait for the next.
//
// Each thread is read again just before the start, and one that no longer
// awaits the operator is let go. A run that ends well has taken its threads:
// none is taken again until it has a new entry. A run that could not be
// started, that failed, or whose exit nobody saw and whose log has no closing
// line (delegateFailed), gives its threads back (ADR-0433 §3): they start
// no run by themselves, the next run takes them with its own, and each time
// the schedule the role file names comes round, roles.delegate.schedule, it
// queues them again, and every other thread the condition holds for that no
// run has taken since its newest entry. A start the budget state holds keeps
// them queued.
//
// What is queued, taken, and given back is kept by thread in
// serve/delegate-threads.json, so that a flai serve started again neither
// loses a thread nor takes one twice; only threads that await the operator
// are in it. A file that does not read is replaced, as if the action had just
// been turned on, so that one run takes the threads waiting; while it cannot
// be written, no run starts. Turning the action off empties it, and leaves a
// run going to end. flai serve writes on no thread here.

// delegateWhen is the condition under which a thread event starts the
// delegate: the only one its launcher serves.
const delegateWhen = "awaits-delegate"

// The states of a thread the delegate's queue holds.
const (
	// delegateQueued waits for a run, and starts one.
	delegateQueued = "queued"
	// delegateTaken is the running run's.
	delegateTaken = "taken"
	// delegateGiven was given back by a run that failed: it starts no run by
	// itself.
	delegateGiven = "given-back"
	// delegateDone was taken by a run that ended well.
	delegateDone = "done"
)

// delegateThread is a thread that awaits the operator, as the queue holds it.
type delegateThread struct {
	// Entry is the newest entry it was last queued or taken with (entryKey).
	Entry string `json:"entry"`
	State string `json:"state"`
	// Queued is when it was queued.
	Queued string `json:"queued"`
	// Schedule is the schedule that queued it, "" when its event did.
	Schedule string `json:"schedule,omitempty"`
}

// delegateQueue is what flai serve keeps of the delegate for one project.
type delegateQueue struct {
	// Threads are the threads queued, taken, and given back, by ID.
	Threads map[string]delegateThread `json:"threads,omitempty"`
	// Session is the run's that holds the threads taken, until it is settled.
	Session string `json:"session,omitempty"`
}

// gather brings q in step with ths, the threads that await the operator at
// now: it lets go of every other thread, of one with a new entry, and of one
// queued that the condition no longer holds for, and queues each the
// condition holds for that is not in q and whose event starts the delegate.
// round is the schedule that has come round, "" for none: it queues every
// thread the condition holds for that no run has taken since its newest
// entry, those given back among them. A queued thread that gets a new entry
// keeps its place. It returns how many it queued.
func (q *delegateQueue) gather(ths []operatorThread, round string, now time.Time) int {
	was, n := q.Threads, 0
	q.Threads = map[string]delegateThread{}
	for _, th := range ths {
		t, known := was[th.id]
		if known && t.Entry != th.entry {
			known = t.State == delegateQueued
			t.Entry = th.entry
		}
		if known && t.State == delegateQueued && !th.due {
			known = false
		}
		if th.due && (!known && (th.starts || round != "") || known && t.State == delegateGiven && round != "") {
			by := round
			if !known && th.starts {
				by = ""
			}
			t, known = delegateThread{Entry: th.entry, State: delegateQueued, Queued: now.UTC().Format(time.RFC3339), Schedule: by}, true
			n++
		}
		if known {
			q.Threads[th.id] = t
		}
	}
	return n
}

// delegateFailed says whether run, which has ended, did not take its threads:
// it failed, or nobody saw its exit, as when the host went down with it, and
// its log does not hold the closing line of a run that came to its end
// without an error.
func delegateFailed(run *AgentRun, warn func(msg string, args ...any)) bool {
	if run.Outcome == OutcomeFailed || run.Exit != nil {
		return run.Outcome == OutcomeFailed
	}
	rec, err := usage.Read(harness.Adapters[harness.ClaudeCode].Reader(), run.Log)
	if err != nil {
		warn("delegate run's log not read for its closing line", "log", run.Log, "err", err)
		return true
	}
	if len(rec.Runs) == 0 {
		return true
	}
	last := rec.Runs[len(rec.Runs)-1]
	return last.Failed || last.Result == ""
}

// settle lets go of the run of session, now that it has ended: its threads
// are given back when it failed, and done otherwise. It returns how many it
// gave back; none for another session's run.
func (q *delegateQueue) settle(session string, failed bool) int {
	if session == "" || q.Session != session {
		return 0
	}
	q.Session = ""
	if failed {
		return q.turn(delegateTaken, delegateGiven)
	}
	q.turn(delegateTaken, delegateDone)
	return 0
}

// turn puts each thread of state from in state to, and returns how many.
func (q *delegateQueue) turn(from, to string) int {
	n := 0
	for id, t := range q.Threads {
		if t.State == from {
			t.State = to
			q.Threads[id] = t
			n++
		}
	}
	return n
}

// settleSeen settles a run st records as ended that nothing settled, as when
// flai serve stopped in between, by how failed says it went, and one st does
// not record, as one that failed.
func (q *delegateQueue) settleSeen(st AgentState, failed func(*AgentRun) bool) int {
	if q.Session == "" {
		return 0
	}
	for _, run := range append([]*AgentRun{st.Roles[roles.Delegate][""]}, st.PastRoles[roles.Delegate]...) {
		if run != nil && run.Session == q.Session {
			if run.live() {
				return 0
			}
			return q.settle(q.Session, failed(run))
		}
	}
	return q.settle(q.Session, true)
}

// dueAt is when the threads queued are due a run, by coalesce after the
// first was queued; zero with none queued.
func (q delegateQueue) dueAt(coalesce time.Duration) time.Time {
	first := ""
	for _, t := range q.Threads {
		if t.State == delegateQueued && (first == "" || t.Queued < first) {
			first = t.Queued
		}
	}
	if first == "" {
		return time.Time{}
	}
	at, err := time.Parse(time.RFC3339, first)
	if err != nil {
		return time.Unix(0, 0)
	}
	return at.Add(coalesce)
}

// delegateQueuesFile is where the delegate's queue of every project is kept,
// by project root, beside agents.json.
func (d Dir) delegateQueuesFile() string {
	return filepath.Join(string(d), "delegate-threads.json")
}

var delegateQueuesMu sync.Mutex

// delegateQueues reads the delegate's queue of every project, by root: none
// with no file, and with err when the file does not read.
func (d Dir) delegateQueues() (all map[string]delegateQueue, err error) {
	data, err := os.ReadFile(d.delegateQueuesFile())
	if errors.Is(err, os.ErrNotExist) {
		return map[string]delegateQueue{}, nil
	}
	if err == nil {
		err = json.Unmarshal(data, &all)
	}
	if err != nil || all == nil {
		return map[string]delegateQueue{}, err
	}
	return all, nil
}

// updateDelegateQueue changes the delegate's queue of the project at root
// with change, writes it when it changed, or always with must, and returns it
// as written. A file that does not read is replaced, and lost is why.
func (d Dir) updateDelegateQueue(root string, must bool, change func(*delegateQueue)) (q delegateQueue, lost, err error) {
	delegateQueuesMu.Lock()
	defer delegateQueuesMu.Unlock()
	defer lockFile(d.delegateQueuesFile() + ".lock")()
	all, lost := d.delegateQueues()
	before, _ := json.Marshal(all[root])
	q = all[root]
	change(&q)
	if after, _ := json.Marshal(q); string(after) == string(before) && !must && lost == nil {
		return q, nil, nil
	}
	if len(q.Threads) == 0 && q.Session == "" {
		delete(all, root)
	} else {
		all[root] = q
	}
	if err := d.write(d.delegateQueuesFile(), all); err != nil {
		return q, lost, fmt.Errorf("write the delegate's threads for %s to %s: %w", root, d.delegateQueuesFile(), errors.Join(err, lost))
	}
	return q, lost, nil
}

// updateDelegate is updateDelegateQueue for the launcher's project, warning
// of a file that did not read and was replaced.
func (l *launcher) updateDelegate(must bool, change func(*delegateQueue)) (delegateQueue, error) {
	q, lost, err := l.dir.updateDelegateQueue(l.entry.Root, must, change)
	if lost != nil && err == nil {
		l.warn("delegate threads file not read, and replaced: the threads that await the operator are queued again while the host action is on", "file", l.dir.delegateQueuesFile(), "err", lost)
	}
	return q, err
}

// delegateEnded settles the delegate's queue once its run has ended as run
// records: one that failed gives its threads back (delegateFailed).
func (l *launcher) delegateEnded(run *AgentRun) {
	given, failed := 0, delegateFailed(run, l.warn)
	if _, err := l.updateDelegate(false, func(q *delegateQueue) { given = q.settle(run.Session, failed) }); err != nil {
		l.warn("delegate threads not kept", "err", err) // the next look settles it
	}
	l.givenBack(given)
}

// givenBack logs n threads given back by a run that failed; nothing for none.
func (l *launcher) givenBack(n int) {
	if n > 0 {
		l.log("delegate threads given back, for its schedule or the next run to take", "count", n)
	}
}

// operatorThread is an open thread that awaits the operator, as the
// delegate's condition judges it now.
type operatorThread struct {
	id, title string
	// entry tells its newest entry from any other.
	entry string
	since time.Time
	// due is whether awaits-delegate holds, and starts whether the role
	// file's trigger starts the delegate for it then.
	due, starts bool
	// in is how long until it starts the delegate if nothing changes; 0 when
	// it does now, or when waiting alone does not make it.
	in time.Duration
}

// operatorThreads are the threads of repo's project that await the operator
// at now, by ID, judged for the delegate under its role file f and cfg. A
// roles.delegate.after that does not parse is passed to warn, and read as its
// default.
func operatorThreads(repo *workitem.Repo, cfg AgentConfig, f roles.Role, now time.Time, warn func(error)) ([]operatorThread, error) {
	after, err := repo.Manifest.DelegateAfter()
	if err != nil {
		warn(err)
		after = manifest.DefaultDelegateAfter
	}
	listens := slices.ContainsFunc(f.Trigger, func(t roles.Trigger) bool {
		return t.Kind == roles.TriggerEvent && t.Event == inbox.Thread && t.When == delegateWhen
	})
	all, err := threads.List(repo)
	if err != nil {
		return nil, err
	}
	var out []operatorThread
	for _, th := range all {
		since, _, ok := awaitsOperator(repo, th)
		if !ok {
			continue
		}
		state := roles.ThreadState{PermissionPrompt: th.AsksPermission(), WaiverAsk: len(th.AsksWaiver) > 0, ByOrchestrator: workitem.IsOrchestrator(th.Opener()),
			OrchestratorOn: cfg.Orchestrate, AnswerThreads: repo.Manifest.Orchestration.Permissions.AnswerMode(), Waited: now.Sub(since), After: after,
			NeedsCredential: th.NeedsCredential(repo), Left: th.Left(repo) != nil, ActWaits: th.WaitingAct(repo) != nil}
		if rec := th.PendingRecommendation(); rec != nil {
			state.RecommendedBy = rec.Author
		}
		o := operatorThread{id: th.ID, title: th.Title, entry: entryKey(th, since), since: since}
		var in time.Duration
		if o.due, in = roles.DelegateDue(roles.Occurrence{Event: inbox.Thread, Awaits: "operator", Thread: &state}); listens {
			o.starts, o.in = o.due, in
		}
		out = append(out, o)
	}
	slices.SortFunc(out, func(a, b operatorThread) int { return strings.Compare(a.id, b.id) })
	return out, nil
}

// entryKey tells th's newest entry, written at since, from any other: how
// many entries it has, since two may share a second, and since.
func entryKey(th *threads.Thread, since time.Time) string {
	return fmt.Sprintf("%d %s", len(th.Entries()), since.UTC().Format(time.RFC3339))
}

// delegate starts the delegate for one project while the delegate host
// action is on (ADR-0433).
type delegate struct {
	o       Options
	e       Entry
	starter *launcher

	mu sync.Mutex
	// cadences follow the schedules the role file names, by setting.
	cadences map[string]*cadence
	said     map[string]bool // the problems warned of, and the holds logged (heldOnce)
	// cannotKeep is whether the queue could not be written when last it was.
	cannotKeep bool
	// wake is sent on when a thread comes due between looks, and timer sends
	// it.
	wake  chan struct{}
	timer *time.Timer
}

// newDelegate is the delegate's launcher for project e, starting its runs
// with starter, the project's launcher. Its schedules' times before now do
// not come round.
func newDelegate(o Options, e Entry, starter *launcher) *delegate {
	d := &delegate{o: o, e: e, starter: starter, cadences: map[string]*cadence{}, said: map[string]bool{}, wake: make(chan struct{}, 1)}
	if repo, f, err := d.project(); err == nil { // the first look says why not
		d.cadences = startCadences(f, repo.Manifest, o.Now().UTC())
	}
	return d
}

// project is the project as it is now, and the delegate's role file, the
// project's or the baseline's.
func (d *delegate) project() (*workitem.Repo, roles.Role, error) {
	repo, err := openRepo(d.o, d.e.Root)
	if err != nil {
		return nil, roles.Role{}, err
	}
	f, _, err := roles.Builtin(repo.Root, repo.Manifest.Layout["design"], roles.Delegate)
	return repo, f, err
}

// config is the operator's say as it is now.
func (d *delegate) config() AgentConfig {
	if d.o.Agent == nil {
		return AgentConfig{}
	}
	return d.o.Agent(d.e.Root)
}

// look queues the threads the delegate is due on and starts a run for those
// queued once they are due and none goes. While the host action is off it
// empties the queue and keeps up with the schedules.
func (d *delegate) look(ctx context.Context) {
	d.mu.Lock()
	defer d.mu.Unlock()
	now, cfg := d.o.Now().UTC(), d.config()
	if !cfg.Delegate {
		markAll(d.cadences, now)
		_, err := d.starter.updateDelegate(false, func(q *delegateQueue) { *q = delegateQueue{} })
		d.unkept(err)
		return
	}
	repo, f, err := d.project()
	if err != nil {
		d.warnOnce("delegate could not read the project", err)
		return
	}
	ths, err := operatorThreads(repo, cfg, f, now, func(err error) { d.warnOnce("delegate's wait not valid, and read as its default", err) })
	if err != nil {
		d.warnOnce("delegate could not read the threads", err)
		return
	}
	round := d.rounds(f, repo.Manifest, now)
	queued, given := 0, 0
	q, err := d.starter.updateDelegate(false, func(q *delegateQueue) {
		given = q.settleSeen(d.o.Dir.AgentStates()[d.e.Root], func(run *AgentRun) bool { return delegateFailed(run, d.starter.warn) })
		queued = q.gather(ths, round, now)
	})
	if d.unkept(err) {
		return
	}
	d.starter.givenBack(given)
	if queued > 0 {
		d.starter.log("delegate threads queued", "queued", queued, "schedule", round)
	}
	coalesce, err := repo.Manifest.Orchestration.CoalesceDuration()
	if err != nil {
		d.warnOnce("orchestration coalesce not valid", err)
		coalesce = manifest.DefaultCoalesce
	}
	at := q.dueAt(coalesce)
	ready := !at.IsZero() && !now.Before(at)
	d.wakeFor(ths, at, now)
	if ready {
		d.start(ctx, cfg, repo, f)
	}
}

// rounds is the schedule among those f's trigger names, with no condition,
// that has come round by now, joined by semicolons when several have, and ""
// for none.
func (d *delegate) rounds(f roles.Role, m manifest.Manifest, now time.Time) string {
	scheds, follows := followSchedules(f, d.cadences, m, now, func(err error) { d.warnOnce("delegate schedule not valid", err) })
	d.cadences = follows
	var came []string
	for _, setting := range slices.Sorted(maps.Keys(scheds)) {
		if servedPlainly(f.Trigger, roles.Occurrence{Schedule: setting}) && follows[setting].due(scheds[setting], now) {
			came = append(came, scheduleTrigger(scheds[setting]))
		}
	}
	return strings.Join(came, "; ")
}

// wakeFor has the serving loop look again at the first time after now that a
// thread comes due: at, when those queued are, or the end of a thread's wait.
func (d *delegate) wakeFor(ths []operatorThread, at, now time.Time) {
	var next time.Time
	if at.After(now) {
		next = at
	}
	for _, th := range ths {
		if then := now.Add(th.in); th.in > 0 && (next.IsZero() || then.Before(next)) {
			next = then
		}
	}
	if d.timer != nil {
		d.timer.Stop()
	}
	if next.IsZero() {
		return
	}
	d.timer = time.AfterFunc(next.Sub(now), func() {
		select {
		case d.wake <- struct{}{}:
		default:
		}
	})
}

// start starts one run for the threads queued, and those given back, unless
// one goes or waits to go on. An agent the manifest turns off is refused:
// that is logged, and the threads are given back, for the schedule to take
// again. The queue is written first even when it stands as it was, so that
// nothing starts while what a run took cannot be kept.
func (d *delegate) start(ctx context.Context, cfg AgentConfig, repo *workitem.Repo, f roles.Role) {
	l := d.starter
	l.mu.Lock()
	defer l.mu.Unlock()
	if run := d.o.Dir.AgentStates()[d.e.Root].Roles[roles.Delegate][""]; run.live() || run.startHeld() {
		return // its end has the loop look again
	}
	off := agentOff("the delegate", "roles."+roles.Delegate+".agent", repo.Manifest.Roles[roles.Delegate].Agent)
	if _, err := l.updateDelegate(true, func(q *delegateQueue) {
		if off != nil {
			q.turn(delegateQueued, delegateGiven)
		}
	}); d.unkept(err) {
		return
	}
	if off != nil {
		l.log("delegate not started", "reason", off.Error())
		return
	}
	s := &delegateStart{d: d}
	// flai's built-in default when nothing names a harness and no command is
	// set (ADR-0261)
	agent := cfg.startAgent(repo.Manifest.RoleAgent(roles.Delegate))
	if _, held := l.roleRunFor(ctx, cfg, f, "", agent, nil, "", true, "", nil, s); held != nil {
		l.heldOnce(d.said, "delegate start held", *held)
	}
}

// unkept reports whether err, a write of the queue's, failed, and warns of it
// the first time since the queue was last written.
func (d *delegate) unkept(err error) bool {
	if err != nil && !d.cannotKeep {
		d.starter.warn("delegate not started, since its threads cannot be kept", "err", err)
	}
	d.cannotKeep = err != nil
	return err != nil
}

// warnOnce warns of err with msg the first time it is seen.
func (d *delegate) warnOnce(msg string, err error) {
	if key := msg + "\x00" + err.Error(); !d.said[key] {
		d.said[key] = true
		d.starter.warn(msg, "err", err)
	}
}

// delegateStart is one start of the delegate, as roleRunFor makes it, and
// makes it again when it was held for its image job or the MCP server. It
// holds no lock of the delegate's, since a start made again takes none.
type delegateStart struct {
	d *delegate
	// threads are the newest entries of the threads the start is for, by ID.
	threads map[string]string
}

// reasons reads the project's threads again, lets go of those queued that no
// longer await the operator, and returns what the start is for: a line for
// each thread queued, and for each given back the condition still holds for,
// oldest queued first, and the trigger that names the threads and schedules
// that queued them. None when no thread queued is left, or the host action
// is off.
func (s *delegateStart) reasons() (lines []string, trigger string) {
	d := s.d
	s.threads = map[string]string{}
	now, cfg := d.o.Now().UTC(), d.config()
	if !cfg.Delegate {
		return nil, ""
	}
	repo, f, err := d.project()
	var ths []operatorThread
	if err == nil {
		ths, err = operatorThreads(repo, cfg, f, now, func(error) {})
	}
	var q delegateQueue
	if err == nil {
		q, err = d.starter.updateDelegate(false, func(q *delegateQueue) { q.gather(ths, "", now) })
	}
	if err != nil {
		d.starter.warn("delegate not started, since its threads could not be read again", "err", err)
		return nil, ""
	}
	ths = slices.DeleteFunc(ths, func(th operatorThread) bool {
		t := q.Threads[th.id]
		return !th.due || t.State != delegateQueued && t.State != delegateGiven
	})
	slices.SortStableFunc(ths, func(a, b operatorThread) int { return cmp.Compare(q.Threads[a.id].Queued, q.Threads[b.id].Queued) })
	var by []string
	for _, th := range ths {
		s.threads[th.id] = th.entry
		lines = append(lines, orchestrateReason{Kind: inbox.Thread, ID: th.id, Title: th.title, To: "operator"}.line())
		t := q.Threads[th.id]
		if t.State != delegateQueued {
			continue
		}
		if said := cmp.Or(t.Schedule, inbox.Thread+" "+th.id); !slices.Contains(by, said) {
			by = append(by, said)
		}
	}
	if len(by) == 0 {
		return nil, ""
	}
	return lines, strings.Join(by, "; ")
}

// made keeps what came of the start: run took its threads, or, when it could
// not be started, gives them back.
func (s *delegateStart) made(run *AgentRun) {
	l, state := s.d.starter, delegateTaken
	if run.Error != "" {
		state = delegateGiven
	}
	if _, err := l.updateDelegate(false, func(q *delegateQueue) {
		if q.Threads == nil {
			q.Threads = map[string]delegateThread{}
		}
		for id, entry := range s.threads {
			t := q.Threads[id]
			t.Entry, t.State = entry, state
			q.Threads[id] = t
		}
		if state == delegateTaken {
			q.Session = run.Session
		}
	}); err != nil {
		l.warn("delegate threads not kept", "err", err)
	}
	if state == delegateGiven {
		l.givenBack(len(s.threads))
		return
	}
	// a project with no role file of the delegate's knows its kind by its
	// activity document, which the run and its end log in
	repo, err := workitem.Open(s.d.e.Root)
	if err == nil {
		err = repo.StartActivity(roles.Delegate)
	}
	if err != nil {
		l.warn("delegate activity document not made", "err", err)
	}
}
