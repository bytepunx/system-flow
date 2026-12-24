//go:build !windows

package serve

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/harness"
	"github.com/bytepunx/system-flow/flai/internal/inbox"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// told collects the runs the lab's launcher tells the dashboard of, as flai
// serve's changed does.
type told struct {
	mu   sync.Mutex
	runs []AgentRun
}

func (tl *told) of(lab *orchestrateLab) *told {
	lab.l.changed = func(run *AgentRun) {
		tl.mu.Lock()
		defer tl.mu.Unlock()
		tl.runs = append(tl.runs, *run)
	}
	return tl
}

// since are the runs told from the nth on.
func (tl *told) since(n int) []AgentRun {
	tl.mu.Lock()
	defer tl.mu.Unlock()
	return append([]AgentRun{}, tl.runs[min(n, len(tl.runs)):]...)
}

func (tl *told) count() int {
	tl.mu.Lock()
	defer tl.mu.Unlock()
	return len(tl.runs)
}

// orchestrating has the lab's stub print usage over a minute, so that a run's
// end logs its activity, turns the action on, and starts the orchestrator,
// whose run it returns once the stub has printed its usage.
func (lab *orchestrateLab) orchestrating() *AgentRun {
	lab.t.Helper()
	lab.hold() // the stub waits until released, or asked to stop
	stream := strings.Join([]string{streamCall("s", "m1", runStart, 999), streamCall("s", "m2", runStart.Add(time.Minute), 999)}, "\n") + "\n"
	if err := os.WriteFile(filepath.Join(lab.outDir, "stream-orchestrator"), []byte(stream), 0o644); err != nil {
		lab.t.Fatal(err)
	}
	lab.cfg.Orchestrate = true
	lab.look()
	run := lab.orchestrator()
	if !run.live() {
		lab.t.Fatalf("the orchestrator did not start: %+v", run)
	}
	lab.given(run.PID)
	return run
}

// reap waits for pid, a process the lab started and let go, as the system
// would for a process an earlier flai serve or a command left.
func reap(pid int) {
	go func() {
		if p, err := os.FindProcess(pid); err == nil {
			_, _ = p.Wait()
		}
	}()
}

// activity is the orchestrator's activity document's entries once there are
// n of them.
func (lab *orchestrateLab) activity(n int) []workitem.ActivityEntry {
	lab.t.Helper()
	waitFor(lab.t, "the orchestrator's activity logged", func() bool {
		doc, err := lab.repo.Activity(workitem.ActivityOrchestrator)
		return err == nil && len(doc.Entries) == n
	})
	doc, _ := lab.repo.Activity(workitem.ActivityOrchestrator)
	return doc.Entries
}

func refusal(err error) string {
	var no *Refused
	if errors.As(err, &no) {
		return no.Why
	}
	return ""
}

// orchestrateOffActs checks that err, the refusal while the orchestrate host
// action is off, carries the operator's Turn on orchestrate, settings.action
// for orchestrate, and that its words give no command to type (S-1034
// criteria 5, 6).
func orchestrateOffActs(t *testing.T, err error) {
	t.Helper()
	turnOnWant(t, "the refusal while orchestrate is off", carriedActs(t, err), "orchestrate")
	if strings.Contains(err.Error(), "flai serve enable") {
		t.Errorf("the refusal gives a command to type: %s", err)
	}
}

// S-0228: the operator's stop ends the run flai serve waits for as its stop
// of a story's agent does, holds the orchestrator stopped, logs the run's
// activity as stopped from the dashboard, journals the stop, and the
// dashboard is told of the end; no look starts it again while the action
// stays on, and a second stop is refused.
func TestTheOperatorStopsTheOrchestratorAndItStaysStopped(t *testing.T) {
	lab := newOrchestrateLab(t)
	tl := (&told{}).of(lab)
	_, err := OrchestratorStop(lab.o, lab.entry())
	if !strings.Contains(refusal(err), "the orchestrate host action is off for this project, so flai serve runs no orchestrator to stop: **Turn on orchestrate** turns it on") {
		t.Fatalf("off: %v", err)
	}
	orchestrateOffActs(t, err)
	lab.cfg.Orchestrate = true
	if _, err := OrchestratorStop(lab.o, lab.entry()); refusal(err) != "flai serve has started no orchestrator for this project, so there is none to stop" {
		t.Fatalf("no run: %v", err)
	}
	run := lab.orchestrating()
	before := tl.count()
	got, err := OrchestratorStop(lab.o, lab.entry())
	if err != nil {
		t.Fatal(err)
	}
	if Alive(run.PID) {
		t.Errorf("pid %d still runs", run.PID)
	}
	if got.Session != run.Session || !got.Held || got.Outcome != OutcomeStopped || got.Stopped == "" || got.live() {
		t.Errorf("answered %+v, want the run ended stopped and held", got)
	}
	if r := lab.orchestrator(); !r.Held || r.Outcome != OutcomeStopped {
		t.Errorf("recorded %+v, want it held and stopped", r)
	}
	if e := lab.activity(1)[0]; e.Summary != "stopped: stopped from the dashboard" || e.Seconds != 61 {
		t.Errorf("activity = %+v, want %q over the run's 61 s", e, orchestrateHeld)
	}
	j := lab.orchestrateEntries()
	if last := j[len(j)-1]; last.Method != "serve.orchestrate" || last.Outcome != "done" ||
		last.Detail != "stopped the orchestrator orchestrator on the operator's word, and held it stopped while orchestrate stays on: ended its process group (pid "+strconv.Itoa(run.PID)+")" {
		t.Errorf("journal: %+v", j)
	}
	if ends := tl.since(before); len(ends) == 0 || ends[len(ends)-1].Session != run.Session || ends[len(ends)-1].Ended == "" || !ends[len(ends)-1].Held {
		t.Errorf("the dashboard was told %+v, want the held run's end", ends)
	}
	for _, shift := range []time.Duration{0, 2 * orchestrateRetry} {
		lab.shift = shift
		lab.look()
		if r := lab.orchestrator(); r.Session != run.Session {
			t.Fatalf("started again while held: %+v", r)
		}
	}
	if _, err := OrchestratorStop(lab.o, lab.entry()); refusal(err) != "the orchestrator is already held stopped: flai serve orchestrate start starts it again" {
		t.Errorf("a second stop: %v", err)
	}
}

// S-0228: the operator's start lifts the hold and starts the orchestrator as
// turning the action on does, handed over to the serving flai, which starts
// no other beside it and tells the dashboard of it at its next look; it is
// refused while the action is off and while a run is going (ADR-0209).
func TestTheOperatorStartsTheHeldOrchestrator(t *testing.T) {
	lab := newOrchestrateLab(t)
	tl := (&told{}).of(lab)
	_, err := OrchestratorStart(context.Background(), lab.o, lab.entry())
	if !strings.Contains(refusal(err), "the orchestrate host action is off for this project, so flai serve runs no orchestrator to start") {
		t.Fatalf("off: %v", err)
	}
	orchestrateOffActs(t, err)
	run := lab.orchestrating()
	if _, err := OrchestratorStart(context.Background(), lab.o, lab.entry()); refusal(err) != "the orchestrator is running (pid "+strconv.Itoa(run.PID)+"): flai serve starts it again for what comes meanwhile once it has ended" {
		t.Fatalf("running: %v", err)
	}
	if _, err := OrchestratorStop(lab.o, lab.entry()); err != nil {
		t.Fatal(err)
	}
	lab.look() // the serving flai has seen it held
	before := tl.count()
	got, err := OrchestratorStart(context.Background(), lab.o, lab.entry())
	if err != nil {
		t.Fatal(err)
	}
	reap(got.PID)
	if got.Session == run.Session || got.Held || !got.live() || got.Agent != "orchestrator" || got.Command != "orch-agent" {
		t.Fatalf("started %+v, want a new run, not held", got)
	}
	if r := lab.orchestrator(); r.Session != got.Session || r.Held {
		t.Errorf("recorded %+v, want the new run, not held", r)
	}
	if given := lab.given(got.PID); !strings.Contains(given, "role: orchestrate\n") || !strings.Contains(given, "agent: orchestrator\n") || !strings.Contains(given, "reasons: asked: the operator asked\n") {
		t.Errorf("the orchestrator was given\n%s", given)
	}
	lab.l.mu.Lock()
	waited := lab.l.waiting[got.PID]
	lab.l.mu.Unlock()
	if waited {
		t.Error("the serving flai waits for a run a command started; it settles it once gone")
	}
	lab.look()
	if r := lab.orchestrator(); r.Session != got.Session {
		t.Errorf("another run was started beside the operator's: %+v", r)
	}
	if news := tl.since(before); len(news) != 1 || news[0].Session != got.Session || news[0].Held {
		t.Errorf("the dashboard was told %+v, want the started run once", news)
	}
	j := lab.orchestrateEntries()
	if last := j[len(j)-1]; last.Outcome != "done" || !strings.Contains(last.Detail, "started orch-agent (command) as orchestrator (pid "+strconv.Itoa(got.PID)+")") {
		t.Errorf("journal: %+v", j)
	}
}

// S-0228: turning the action off lifts the hold and tells the dashboard, so
// that turned on again the orchestrator starts.
func TestTurningOrchestrateOffAndOnLiftsTheHold(t *testing.T) {
	lab := newOrchestrateLab(t)
	tl := (&told{}).of(lab)
	run := lab.orchestrating()
	if _, err := OrchestratorStop(lab.o, lab.entry()); err != nil {
		t.Fatal(err)
	}
	lab.look()
	before := tl.count()
	lab.cfg.Orchestrate = false
	lab.look()
	r := lab.orchestrator()
	if r.Held || r.Session != run.Session {
		t.Fatalf("turned off: %+v, want the run no longer held", r)
	}
	if news := tl.since(before); len(news) != 1 || news[0].Held {
		t.Errorf("the dashboard was told %+v, want the hold lifted once", news)
	}
	lab.look()
	if n := tl.count(); n != before+1 {
		t.Errorf("told again at a look that changed nothing: %+v", tl.since(before))
	}
	lab.cfg.Orchestrate = true
	lab.look()
	if again := lab.orchestrator(); again.Session == run.Session || !again.live() {
		t.Errorf("turned on again: %+v, want a new run", again)
	}
}

// S-0228: a run no flai serve waits for, one a command started, is recorded
// as ended by the stop itself, with its activity logged as stopped from the
// dashboard; and a run that failed, waiting to be started again, is held as
// it is, and not started again a minute later.
func TestTheOperatorStopsARunNobodyWaitsForAndAFailedOne(t *testing.T) {
	was := orchestrateSettle
	orchestrateSettle = 200 * time.Millisecond
	t.Cleanup(func() { orchestrateSettle = was })
	lab := newOrchestrateLab(t)
	lab.l.handOver = true
	run := lab.orchestrating()
	reap(run.PID)
	got, err := OrchestratorStop(lab.o, lab.entry())
	if err != nil {
		t.Fatal(err)
	}
	if got.Session != run.Session || got.Outcome != OutcomeStopped || !got.Held || got.Ended == "" {
		t.Errorf("answered %+v, want the run ended stopped and held", got)
	}
	if e := lab.activity(1)[0]; e.Summary != orchestrateHeld {
		t.Errorf("activity = %+v, want %q", e, orchestrateHeld)
	}

	lab = newOrchestrateLab(t)
	lab.cfg.Command, lab.cfg.Orchestrate = nil, true
	lab.onTheHostsCommand() // nothing can start it (ADR-0261)
	lab.look()
	failed := lab.orchestrator()
	if failed == nil || failed.Outcome != OutcomeFailed {
		t.Fatalf("no harness: %+v", failed)
	}
	got, err = OrchestratorStop(lab.o, lab.entry())
	if err != nil {
		t.Fatal(err)
	}
	if !got.Held || got.Session != failed.Session || got.Outcome != OutcomeFailed || got.Stopped != "" {
		t.Errorf("answered %+v, want the failed run held as it is", got)
	}
	j := lab.orchestrateEntries()
	if last := j[len(j)-1]; !strings.HasSuffix(last.Detail, "held it stopped while orchestrate stays on: it was not running: it ended "+failed.Ended+", failed: "+failed.Why) {
		t.Errorf("journal: %+v", last)
	}
	lab.shift = 2 * orchestrateRetry
	lab.look()
	if r := lab.orchestrator(); r.Session != failed.Session {
		t.Errorf("started again while held: %+v", r)
	}
}

func (lab *orchestrateLab) entry() Entry { return Entry{Key: "t", Name: "t", Root: lab.root} }

// S-0532: the operator's stop of the orchestrator is one stopped agent event,
// for its why, whoever records the end: the serving flai that waits for the
// run, or the stop itself for a run nobody waits for. Their start of the held
// orchestrator is a started event saying so; a failed run held as it is
// appends nothing more.
func TestTheOperatorsStopOfTheOrchestratorIsOneStoppedAgentEvent(t *testing.T) {
	started := [2]string{inbox.AgentStarted, turnedOn}
	t.Run("a run the serving flai waits for", func(t *testing.T) {
		lab := newOrchestrateLab(t)
		run := lab.orchestrating()
		got, err := OrchestratorStop(lab.o, lab.entry())
		if err != nil {
			t.Fatal(err)
		}
		waitFor(t, "the launcher saw it end", func() bool {
			lab.l.mu.Lock()
			defer lab.l.mu.Unlock()
			return !lab.l.waiting[run.PID]
		})
		if !strings.HasPrefix(got.Why, "stopped by the operator at ") {
			t.Fatalf("not stopped: %+v", got)
		}
		stopped := [2]string{inbox.AgentStopped, got.Why}
		lab.orchestratorEventsAre(started, stopped)
		again, err := OrchestratorStart(context.Background(), lab.o, lab.entry())
		if err != nil {
			t.Fatal(err)
		}
		lab.orchestratorEventsAre(started, stopped, [2]string{inbox.AgentStarted, "the operator started it again, held stopped until now, for 1 reason: asked: the operator asked"})
		lab.release("orchestrator")
		reap(again.PID)
	})
	t.Run("a run nobody waits for", func(t *testing.T) {
		was := orchestrateSettle
		orchestrateSettle = 200 * time.Millisecond
		t.Cleanup(func() { orchestrateSettle = was })
		lab := newOrchestrateLab(t)
		lab.l.handOver = true
		run := lab.orchestrating()
		reap(run.PID)
		got, err := OrchestratorStop(lab.o, lab.entry())
		if err != nil {
			t.Fatal(err)
		}
		lab.orchestratorEventsAre(started, [2]string{inbox.AgentStopped, got.Why})
	})
	t.Run("a failed run held as it is", func(t *testing.T) {
		lab := newOrchestrateLab(t)
		lab.cfg.Command, lab.cfg.Orchestrate = nil, true
		lab.onTheHostsCommand() // nothing can start it (ADR-0261)
		lab.look()
		failed := lab.orchestrator()
		if _, err := OrchestratorStop(lab.o, lab.entry()); err != nil {
			t.Fatal(err)
		}
		lab.orchestratorEventsAre([2]string{inbox.AgentFailed, failed.Why})
	})
}

// S-0534: flai serve orchestrate start is refused while the budget state of
// the orchestrator's provider holds, naming the provider and until: nothing
// is recorded or journalled, and the orchestrator stays held stopped; once
// the state clears, it starts.
func TestStartingTheOrchestratorIsRefusedWhileTheBudgetStateHoldsIt(t *testing.T) {
	lab := newOrchestrateLab(t)
	lab.cfg.Orchestrate = true
	lab.o.Dir.updateAgent(lab.root, func(s *AgentState) {
		s.put(&AgentRun{Agent: workitem.ActivityOrchestrator, Session: "held", Started: "2026-10-28T08:00:00Z", Ended: "2026-10-28T08:01:00Z", Outcome: OutcomeStopped, Held: true})
	})
	journalled := len(lab.entries())
	until := anHour()
	lab.budgetHeldOn(harness.Command, until)
	if _, err := OrchestratorStart(context.Background(), lab.o, lab.entry()); refusal(err) != heldFor(until) {
		t.Errorf("start: %v; want refused with %q", err, heldFor(until))
	}
	if r := lab.orchestrator(); r.Session != "held" || !r.Held || len(lab.entries()) != journalled {
		t.Fatalf("a held start recorded %+v, journalled %+v", r, lab.entries())
	}
	lab.budgetCleared()
	got, err := OrchestratorStart(context.Background(), lab.o, lab.entry())
	if err != nil || got.Session == "held" || got.Held {
		t.Fatalf("once the state cleared: %+v, %v", got, err)
	}
	reap(got.PID)
}

// ADR-0209: the operator's start starts an orchestrator neither held nor
// running, one that ended by itself, at once and for their asked reason,
// with the reasons queued beside it, which it takes; and it is refused while
// that run goes.
func TestTheOperatorStartsAnOrchestratorThatEndedByItself(t *testing.T) {
	lab := newOrchestrateLab(t)
	lab.hold()
	lab.cfg.Orchestrate = true
	lab.look()
	first := lab.orchestrator()
	lab.release("orchestrator")
	lab.ended(first.Session)
	if err := os.Remove(filepath.Join(lab.outDir, "release-orchestrator")); err != nil {
		t.Fatal(err)
	}
	lab.queueReason(reviewReason, time.Now())
	got, err := OrchestratorStart(context.Background(), lab.o, lab.entry())
	if err != nil {
		t.Fatal(err)
	}
	reap(got.PID)
	if got.Session == first.Session || got.Held || !got.live() {
		t.Fatalf("started %+v, want a new run", got)
	}
	if reasons := lab.reasonsGiven(got.PID); len(reasons) != 2 || reasons[0] != "moved S-0001 to review: Reviewed" || reasons[1] != "asked: the operator asked" {
		t.Errorf("the run's reasons = %q, want the queued one and the operator's", reasons)
	}
	if q := lab.o.Dir.reasonQueue(lab.root); len(q.Reasons) != 0 {
		t.Errorf("the start left its reasons queued: %+v", q)
	}
	if _, err := OrchestratorStart(context.Background(), lab.o, lab.entry()); !strings.HasPrefix(refusal(err), "the orchestrator is running (pid "+strconv.Itoa(got.PID)+")") {
		t.Errorf("a start while it runs: %v", err)
	}
	lab.release("orchestrator")
}
