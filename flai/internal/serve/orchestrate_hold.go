package serve

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/actions"
	"github.com/bytepunx/system-flow/flai/internal/harness"
	"github.com/bytepunx/system-flow/flai/internal/hostapi"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// The orchestrator stopped and held stopped, and started, on the operator's
// word (S-0228): flai serve orchestrate stop and start, which the
// dashboard's orchestrate.stop and orchestrate.start run. flai serve starts
// the orchestrator for the reasons it queues while the orchestrate action is
// on (ADR-0209), so a stop alone would be undone at the next look that finds
// one: the stop holds it stopped, on its run in serve/agents.json, and the
// start lifts the hold. Turning the action off lifts it too
// (orchestrator.look).

// orchestrateSettle is how long OrchestratorStop waits, once the run's
// process is gone, for the serving flai that waits for it to record its end,
// before it records the end itself.
var orchestrateSettle = 2 * time.Second

// OrchestratorStop stops the orchestrator of project e and holds it stopped,
// so that flai serve does not start it again while the orchestrate action
// stays on. A run going is ended as Stop ends a story's agent: marked
// stopped, its process group asked to end while it is still the one flai
// started, and made to once o.StopGrace has passed. The serving flai that
// waits for it records its end, and logs its activity in orchestrator.md as
// orchestrateHeld; when none has within orchestrateSettle, it is recorded
// here. A run that is not going, one that failed and waits to be started
// again, is held as it is. The stop is journalled, and the run returned as
// recorded. A run going is told as one stopped agent event, by whichever of
// the serving flai and this records its end first (S-0532); one held as it
// is told its end already.
//
// It is refused, as a *Refused, while the orchestrate action is off for the
// project, when flai serve has started no orchestrator for it, and when the
// orchestrator is already held stopped.
func OrchestratorStop(o Options, e Entry) (*AgentRun, error) {
	if err := orchestrateOn(o, e, "stop"); err != nil {
		return nil, err
	}
	now := o.Now
	if now == nil {
		now = time.Now
	}
	at := now().UTC().Format(time.RFC3339)
	// Held, and marked stopped, before the signal, so that whoever records
	// the end records the operator's stop, and no look starts another.
	var run *AgentRun
	var no error
	o.Dir.updateAgent(e.Root, func(s *AgentState) {
		cur := s.Orchestrator
		switch {
		case cur == nil:
			no = refused("flai serve has started no orchestrator for this project, so there is none to stop")
			return
		case cur.Held:
			no = refused("the orchestrator is already held stopped: flai serve orchestrate start starts it again")
			return
		}
		marked := *cur
		marked.Held = true
		if marked.live() {
			marked.Stopped = at
		}
		s.put(&marked)
		run = &marked
	})
	if no != nil {
		return nil, no
	}
	l := newLauncher(o, e)
	l.handOver = true
	signalled, killed := false, false
	if run.running() {
		signalled = true
		_ = TerminateGroup(run.PID)
		if !gone(run.PID, o.stopGrace()) {
			killed = true
			_ = KillGroup(run.PID)
			gone(run.PID, 2*time.Second)
		}
	}
	// the container's docker client was signalled; the container goes by its name
	contained := ""
	if run.live() && run.Harness == harness.Container {
		var cfg AgentConfig
		if o.Agent != nil {
			cfg = o.Agent(e.Root)
		}
		contained = l.stopContainer(cfg, run)
	}
	if run.live() && !settled(o, e, run) {
		if cur := o.Dir.AgentStates()[e.Root].Orchestrator; cur.same(run) && cur.live() {
			l.orchestrateEnded(cur, nil)
		}
	}
	what := fmt.Sprintf("it was not running: it ended %s, %s", run.Ended, outcomeOf(run))
	switch {
	case killed:
		what = fmt.Sprintf("killed its process group (pid %d), which had not ended %s after it was asked to", run.PID, o.stopGrace())
	case signalled:
		what = fmt.Sprintf("ended its process group (pid %d)", run.PID)
	case run.live():
		what = fmt.Sprintf("recorded it as stopped: pid %d is no longer the orchestrator flai started", run.PID)
	}
	if contained != "" {
		what += "; " + contained
	}
	if o.Host.Record != nil {
		o.Host.Record(hostapi.Entry{At: at, Action: hostapi.ActionOrchestrate, Method: "serve.orchestrate", Project: e.Key, Root: e.Root, By: "flai serve",
			Outcome: "done", Detail: fmt.Sprintf("stopped the orchestrator %s on the operator's word, and held it stopped while orchestrate stays on: %s", run.Agent, what)})
	}
	l.log("orchestrator stopped and held", "pid", run.PID, "signalled", signalled, "killed", killed)
	out := o.Dir.AgentStates()[e.Root].Orchestrator
	if out == nil {
		return nil, fmt.Errorf("the orchestrator's run is no longer recorded in %s; it was held stopped, but flai serve may start it again", o.Dir.agents())
	}
	return out, nil
}

// settled waits up to orchestrateSettle for run, the orchestrator's, to be
// recorded as ended by whoever waits for it, and says whether it was.
func settled(o Options, e Entry, run *AgentRun) bool {
	deadline := time.Now().Add(orchestrateSettle)
	for {
		if cur := o.Dir.AgentStates()[e.Root].Orchestrator; !cur.same(run) || !cur.live() {
			return true
		}
		if time.Now().After(deadline) {
			return false
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// OrchestratorStart queues the operator's asked reason for the orchestrator
// of project e and starts it at once, for that reason and every other
// queued, as flai serve does when the orchestrate action is turned on: in
// the project's main checkout, with its orchestration agent, the run handed
// over to the serving flai, which settles it once its process is gone. A
// start takes the reasons it was given, and a run that fails gives them
// back (reasonQueue.settle). Recording the new run lifts the
// operator's hold, when there is one; so does a start that fails, which keeps
// the reasons, and which flai serve tries again a minute later, as it does
// after any failure. It returns the run as recorded, and an error saying why
// when the orchestrator could not be started.
//
// It is refused, as a *Refused, while the orchestrate action is off for the
// project, while a run is going, while the run it was held on is still
// being stopped, and while the budget state of its provider holds its start,
// naming the provider and until (S-0534): nothing is recorded or queued, and
// a held orchestrator stays held stopped.
func OrchestratorStart(ctx context.Context, o Options, e Entry) (*AgentRun, error) {
	if err := orchestrateOn(o, e, "start"); err != nil {
		return nil, err
	}
	run := o.Dir.AgentStates()[e.Root].Orchestrator
	switch {
	case run.running() && (run.Held || run.Stopped != ""):
		return nil, refused("the orchestrator is still being stopped (pid %d); start it once it has ended", run.PID)
	case run.live():
		return nil, refused("the orchestrator is running (pid %d): flai serve starts it again for what comes meanwhile once it has ended", run.PID)
	}
	repo, err := workitem.Open(e.Root)
	if err != nil {
		return nil, err
	}
	if err := agentOff("the orchestrator", "orchestration.agent", repo.Manifest.Orchestration.Agent); err != nil {
		return nil, err
	}
	cfg, agent := o.Agent(e.Root), repo.Manifest.OrchestrationAgent()
	l := newLauncher(o, e)
	l.handOver = true
	if err := l.budgetRefusal(cfg, agent); err != nil {
		return nil, err
	}
	now := o.Now
	if now == nil {
		now = time.Now
	}
	q, err := o.Dir.updateReasonQueue(e.Root, func(q *reasonQueue) { q.add(now(), askedReason(askedOperator, now())) })
	if err != nil {
		return nil, err
	}
	_, held := l.orchestrate(ctx, cfg, agent, "", orchestratorEnqueues(o, e, repo.Manifest, repo.Flow()), q.Reasons)
	if held != nil {
		return nil, l.budgetRefused(*held)
	}
	out := o.Dir.AgentStates()[e.Root].Orchestrator
	switch {
	case out == nil || (run != nil && out.Session == run.Session):
		return nil, fmt.Errorf("the orchestrator's new run was not recorded in %s; it was not started", o.Dir.agents())
	case out.Error != "":
		return out, errors.New(out.Why)
	}
	return out, nil
}

// orchestrateOn refuses verb, stop or start, while the orchestrate host
// action is off for project e: flai serve then runs no orchestrator to hold.
// The refusal names the operator's Turn on orchestrate and carries it.
func orchestrateOn(o Options, e Entry, verb string) error {
	if o.Agent != nil && o.Agent(e.Root).Orchestrate {
		return nil
	}
	return actionOffRefusal(hostapi.ActionOrchestrate, "flai serve runs no orchestrator to "+verb)
}

// actionOffRefusal is the refusal, a *Refused, of a step behind hostAction
// while it is off for the project, saying what so leaves undone and naming
// the operator's Turn on for it, which it carries (ADR-0402).
func actionOffRefusal(hostAction, so string) error {
	turnOn := actions.TurnOn(hostAction)
	return withActions(refused("the %s host action is off for this project, so %s: **%s** turns it on", hostAction, so, turnOn.Label), turnOn)
}

// actionsError is an error whose words name steps for the operator, with
// those steps as actions, which Actions gives (ADR-0402 § 2). It wraps the
// error of its words, so that errors.As still finds a *Refused in it, and
// whatever puts it in front of the operator, a refusal's data or a thread
// entry, carries the actions beside the words.
type actionsError struct {
	err  error
	acts []actions.Action
}

// withActions is err carrying acts for the operator.
func withActions(err error, acts ...actions.Action) error {
	return &actionsError{err: err, acts: acts}
}

// Error is the words of the error it wraps.
func (e *actionsError) Error() string { return e.err.Error() }

// Unwrap is the error of its words.
func (e *actionsError) Unwrap() error { return e.err }

// Actions are the operator's steps its words name.
func (e *actionsError) Actions() []actions.Action { return e.acts }
