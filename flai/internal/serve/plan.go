package serve

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/conventions"
	"github.com/bytepunx/system-flow/flai/internal/harness"
	"github.com/bytepunx/system-flow/flai/internal/hostapi"
	"github.com/bytepunx/system-flow/flai/internal/inbox"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// The planner, started for an epic or a story on the operator's word
// (S-0208, ADR-0075, ADR-0079).
//
// flai plan, or the Plan button through plan.run, which runs it, starts the
// planner in the project's main checkout with the project's planning agent
// (planning.agent over agent) and the harness's planner request: it plans
// one item, writes work items and threads through flai, and ends. Like flai
// serve agent start it runs in a process of its own and records the run in
// serve/agents.json, by item, and its log beside the story agents' as the
// planner's (Dir.ActivityLogs); the serving flai settles the run once its
// process is gone, judges how it went, and logs its activity in
// wip/agents/planner.md. It is no story's agent: it is not counted against
// the active-work limit, and holds no story back.

// planned matches the ID of an item the planner plans: an epic's or a
// story's.
var planned = regexp.MustCompile(`^[ES]-\d{3,}$`)

// TriggerAsked is the trigger of a planner run the operator asked for
// (ADR-0084), and of an analyzer run they asked for (S-0223).
const TriggerAsked = "asked"

// TriggerOrchestrator is the trigger of a planner run the orchestrator asked
// for (S-0219). A run it asked for on an item planned before, for what the
// operator wrote on a thread since, records it followed by "; " and the
// thread, such as orchestrator; TH-0579 (S-0524, ADR-0222): orchestratorAsked
// reads either as the orchestrator's.
const TriggerOrchestrator = "orchestrator"

// TriggerBacklog is the trigger of a planner run flai serve started on its own
// for an epic or a story in the backlog that lacks a plan, under the
// orchestrator's plan_backlog_epics or plan_backlog_stories (ADR-0366).
const TriggerBacklog = "backlog"

// TriggerPlannerReply is the trigger of a planner run flai serve started on
// its own for a reply on a thread a planner owns, recorded followed by a space
// and the thread, such as reply TH-1636 (ADR-0407 §3): planReplyTrigger makes
// it and planReplyAsked reads it, among the triggers a queued run joins.
const TriggerPlannerReply = "reply"

// planReplyTrigger is the trigger of a planner run for a reply on thread.
func planReplyTrigger(thread string) string { return TriggerPlannerReply + " " + thread }

// planReplyThreadID matches a thread's ID, as a reply's trigger names it.
var planReplyThreadID = regexp.MustCompile(`^TH-\d+$`)

// planReplyThread is the thread trigger, one trigger alone, names when it is a
// reply's, and empty otherwise.
func planReplyThread(trigger string) string {
	if thread, ok := strings.CutPrefix(trigger, TriggerPlannerReply+" "); ok && planReplyThreadID.MatchString(thread) {
		return thread
	}
	return ""
}

// planReplyThreads are the threads the replies' triggers among triggers
// name, once each, in turn.
func planReplyThreads(triggers []string) []string {
	var out []string
	for _, t := range triggers {
		if thread := planReplyThread(t); thread != "" && !slices.Contains(out, thread) {
			out = append(out, thread)
		}
	}
	return out
}

// planReplyAsked is the thread the first reply's trigger among a run's
// triggers, joined by semicolons, names; empty when none is a reply's.
func planReplyAsked(triggers string) string {
	for _, t := range strings.Split(triggers, "; ") {
		if thread := planReplyThread(t); thread != "" {
			return thread
		}
	}
	return ""
}

// plannerAskedOn is the thread the planner of a run started by trigger is
// told to read, as its prompt's AskedOn: the one the orchestrator's trigger
// names (S-0524, ADR-0222), else the first a reply's names (ADR-0407 §3);
// empty for a run started by neither.
func plannerAskedOn(trigger string) string {
	if thread, ours := orchestratorAsked(trigger); ours {
		return thread
	}
	return planReplyAsked(trigger)
}

// orchestratorAsked says whether trigger is the orchestrator's, and the
// thread it names when it asked for an item planned before for what the
// operator wrote there since (S-0524, ADR-0222); empty when it names none,
// as another's trigger always does: plannerAskedOn reads a reply's thread
// apart.
func orchestratorAsked(trigger string) (thread string, ours bool) {
	if trigger == TriggerOrchestrator {
		return "", true
	}
	if thread, ours = strings.CutPrefix(trigger, TriggerOrchestrator+"; "); !ours || thread == "" {
		return "", false
	}
	return thread, true
}

// Plan starts the planner for item, an epic or a story, in project e, and
// returns its run as recorded. It is refused while the plan host action is
// off for the project, for an ID that is not an epic's or a story's, for an
// item that is archived, done, or cancelled, while a planner runs for the
// item, when nothing can start it, and while the budget state of the
// planner's provider holds its start, naming the provider and until, with
// nothing recorded (S-0534). It does not wait for the planner: the serving
// flai settles the run once the process is gone. The run's trigger is asked
// (ADR-0084).
func Plan(ctx context.Context, o Options, e Entry, item string) (*AgentRun, error) {
	return planFor(ctx, o, e, item, TriggerAsked)
}

// PlanForOrchestrator is Plan for a run the orchestrator asked for: its
// trigger is orchestrator in place of asked, so that the run and its entry
// in the planner's activity document say who asked (S-0219). With thread,
// the thread the operator wrote on since the item was planned before, the
// trigger is orchestrator; TH-nnnn, and the planner's prompt names the
// thread (S-0524, ADR-0222); empty for none. It is refused as Plan is;
// whether the orchestrator may ask for item is its caller's to judge.
func PlanForOrchestrator(ctx context.Context, o Options, e Entry, item, thread string) (*AgentRun, error) {
	trigger := TriggerOrchestrator
	if thread != "" {
		trigger += "; " + thread
	}
	return planFor(ctx, o, e, item, trigger)
}

// planFor is Plan for a run started by trigger, what the run records and its
// activity entry says started it (ADR-0084): asked for the operator's,
// orchestrator, or orchestrator; TH-nnnn, for the orchestrator's, the
// replanner's triggers otherwise, reply TH-nnnn among them (ADR-0407). It is
// refused as Plan is.
func planFor(ctx context.Context, o Options, e Entry, item, trigger string) (*AgentRun, error) {
	ps, err := planCheck(o, e, item)
	if err != nil {
		return nil, err
	}
	l := newLauncher(o, e)
	l.handOver = true
	if err := l.budgetRefusal(ps.cfg, ps.agent); err != nil {
		return nil, err
	}
	if _, held := l.plan(ctx, ps.cfg, ps.item, ps.agent, trigger); held != nil {
		return nil, l.budgetRefused(*held)
	}
	run := o.Dir.AgentStates()[e.Root].Plans[ps.item]
	if run == nil {
		return nil, fmt.Errorf("the planner run for %s was not recorded in %s", ps.item, o.Dir.agents())
	}
	if run.Error != "" {
		return run, l.notStarted(run)
	}
	return run, nil
}

// planStart is what the planner is started with for an item the checks pass:
// the operator's say, the item's canonical ID, and the planner's agent.
type planStart struct {
	cfg   AgentConfig
	item  string
	agent *manifest.Agent
}

// planCheck makes the checks before the planner is started for item in
// project e, for the operator (Plan) and for the replanner alike (S-0211),
// and returns what it is started with. It is refused, as a *Refused, while
// the plan host action is off, for an ID that is not an epic's or a story's,
// for an item that is archived or in a closed state, of the accepted or the
// cancelled kind, while a planner runs for the item, and when nothing can
// start it; an item that cannot be read is an error.
func planCheck(o Options, e Entry, item string) (planStart, error) {
	var cfg AgentConfig
	if o.Agent != nil {
		cfg = o.Agent(e.Root)
	}
	if !cfg.Plan {
		return planStart{}, hostActionOff("the plan host action", hostapi.ActionPlan)
	}
	if strings.HasPrefix(item, "T-") {
		return planStart{}, refused("%s is a task; the planner plans an epic or a story", item)
	}
	if !planned.MatchString(item) {
		return planStart{}, refused("%q is not an epic's or a story's ID; the planner plans an E-nnnn or an S-nnnn", item)
	}
	repo, err := openRepo(o, e.Root)
	if err != nil {
		return planStart{}, err
	}
	it, err := repo.Get(item)
	if err != nil {
		return planStart{}, err
	}
	switch {
	case it.Archived:
		return planStart{}, refused("%s is archived; the planner plans an epic or a story still on the board", it.ID)
	case isClosed(repo.Flow(), it.Status):
		return planStart{}, refused("%s is %s; there is nothing left to plan", it.ID, it.Status)
	}
	if run := o.Dir.AgentStates()[e.Root].Plans[it.ID]; run.running() {
		return planStart{}, refused("the planner is already running for %s (pid %d, started %s); one item has one planner at a time", it.ID, run.PID, run.Started)
	}
	if err := agentOff("the planner", "planning.agent", repo.Manifest.Planning.Agent); err != nil {
		return planStart{}, err
	}
	// flai's built-in default when nothing names a harness and no command is
	// set (ADR-0261)
	agent := cfg.startAgent(repo.Manifest.PlanningAgent())
	if err := cfg.refuseUnstartable("the planner", agent); err != nil {
		return planStart{}, err
	}
	return planStart{cfg: cfg, item: it.ID, agent: agent}, nil
}

// plan starts the planner for item with agent, records the run with what
// started it, trigger, journals it, and says whether it started. The thread
// an orchestrator's trigger names, or else the first a reply's trigger names,
// goes to the planner's request, whose prompt names it (plannerAskedOn;
// S-0524, ADR-0222, ADR-0407 §3). Its start, or the start it could not make,
// is an agent event on item (S-0532). A start the budget state of its
// provider holds is not made and nothing is recorded: held is that state, nil
// when it was not held (spawnGatedWith, S-0534).
func (l *launcher) plan(ctx context.Context, cfg AgentConfig, item string, agent *manifest.Agent, trigger string) (started bool, held *Budget) {
	now := l.now().UTC()
	run := &AgentRun{Item: item, Agent: workitem.ActivityPlanner + "-" + item, Started: now.Format(time.RFC3339), Session: newSession(), Trigger: trigger}
	if agent != nil {
		run.Model = agent.Model
	}
	entry := hostapi.Entry{At: run.Started, Action: hostapi.ActionPlan, Method: "serve.plan", Project: l.entry.Key, Root: l.entry.Root, By: "flai serve"}
	fail := func(err error) (bool, *Budget) {
		run.Error, run.Ended, run.Outcome, run.Why = err.Error(), run.Started, OutcomeFailed, "could not be started: "+err.Error()
		l.keepFailure(run, err)
		l.told(run)
		entry.Outcome, entry.Detail = "failed", fmt.Sprintf("the planner for %s could not be started: %s", item, run.Error)
		if l.record != nil {
			l.record(entry)
		}
		l.log("planner could not be started", "item", item, "harness", run.Harness, "err", run.Error)
		appendAgentEvent(l.entry.Root, run, inbox.AgentFailed, run.Why, l.warn)
		return false, nil
	}
	// the harness its name resolves to, on that harness's settings (ADR-0372)
	on, err := cfg.harnessFor("the planner", agent)
	name, adapter := on.name, on.adapter
	run.Harness = name
	if err != nil {
		return fail(err)
	}
	spec, keys, err := l.startOf(on.cfg, run, adapter, name, harness.Request{Role: conventions.RolePlan, Item: item, AskedOn: plannerAskedOn(trigger), Root: l.entry.Root, Project: l.entry.Key, Agent: on.agent,
		Name: run.Agent, Flai: cfg.Flai, Session: run.Session})
	if w := startWait(nil); errors.As(err, &w) {
		// held for its image job (S-0751) or for the project's HTTP MCP server
		// (I-0476), with what started it, and made again once the wait is over
		// (holdFor): no failure is recorded while it waits
		l.holdFor(ctx, run, w, func(ctx context.Context) bool {
			_, held := l.plan(ctx, cfg, item, agent, trigger)
			return held != nil
		})
		return true, nil
	}
	if err != nil {
		return fail(err)
	}
	cmd, out, held, err := l.spawnGatedWith(ctx, run, spec.Argv, workitem.ActivityPlanner, now, append(spec.Env, keys...), spec.Stdin)
	if held != nil {
		return false, held
	}
	if err != nil {
		return fail(err)
	}
	l.told(run)
	entry.Outcome, entry.Detail = "done", fmt.Sprintf("started %s to plan %s as %s (pid %d); log %s", run.startedSaid(), item, run.Agent, run.PID, run.Log)
	if l.record != nil {
		l.record(entry)
	}
	l.log("planner started", "item", item, "harness", run.Harness, "command", run.Command, "pid", run.PID)
	appendAgentEvent(l.entry.Root, run, inbox.AgentStarted, triggerWhy(run), l.warn)
	l.await(cmd, out, run.PID, func(code int) { l.planEnded(run, &code) })
	return true, nil
}

// planEnded records a planner run as ended, with its exit code when it was
// seen, as judgePlan judges it, and logs its activity in the planner's
// activity document (ADR-0079), naming the items it planned and what started
// the run (ADR-0084). An activity that cannot be logged is warned of, and
// the run stays recorded as it ended; items that cannot be read are warned
// of, and the activity names the planned item alone. A run that wrote items
// beyond the item it planned appends a planned event naming them to the event
// log (ADR-0211 §1); one that cannot be appended is warned of, and the run is
// handled as it would be otherwise. The end, as judgePlan judges it, is an
// agent event on the item, appended once, by the end that recorded the run
// as ended first (S-0532). A run whose log ends on the harness's usage limit
// and that asked nothing is failed on it, with why naming the limit, whether
// its exit was seen or not, and marked so (limitEnded); every end feeds its
// provider's budget state once (budgetEnd, S-0534).
func (l *launcher) planEnded(run *AgentRun, exit *int) {
	ended := *run
	ended.Ended, ended.Exit = l.now().UTC().Format(time.RFC3339), exit
	ended.Outcome, ended.Why, ended.Thread = judgePlan(l.entry.Root, run.Item, run.Agent, exit)
	lim, _ := runLimit(run, l.warn)
	ended.limitEnded(lim)
	if lim != nil && ended.Outcome != OutcomeAsked {
		ended.Outcome, ended.Why = OutcomeFailed, limitWhy(lim)
	}
	first := l.ended(&ended)
	if first {
		appendAgentEnd(l.entry.Root, &ended, l.warn)
	}
	l.budgetEnd(&ended, lim, first)
	args := []any{"item", run.Item, "pid", run.PID, "outcome", ended.Outcome}
	if exit != nil {
		args = append(args, "exit", *exit)
	}
	l.log("planner ended", args...)
	items := []string{run.Item}
	if since, err := time.Parse(time.RFC3339, run.Started); err != nil {
		l.warn("planner's items not named", "item", run.Item, "err", err)
	} else if items, err = plannedItems(l.entry.Root, run.Item, since); err != nil {
		items = []string{run.Item}
		l.warn("planner's items not named", "item", run.Item, "err", err)
	}
	if _, err := logRunEnd(l.dir, l.entry.Root, l.entry.Key, workitem.ActivityPlanner, run.Log, run.Trigger, "", items); err != nil {
		l.warn("planner activity not logged", "item", run.Item, "err", err)
	}
	if len(items) > 1 {
		if err := appendPlanned(l.entry.Root, run.Item, run.Agent, items[1:]); err != nil {
			l.warn("planned event not logged", "item", run.Item, "err", err)
		}
	}
}

// spawnGatedWith is spawnWith behind the budget gate (budgetStart, S-0534),
// for a strategic role's run whose harness and provider are resolved, stdin
// the container harness's start request for pilot when it runs in a
// container (S-0509): a start the budget state of its provider holds is not
// spawned, and held is that state, nil when it went. The probe's spawn that
// fails frees the probe for the next start, and the one that succeeds is
// recorded with its process.
func (l *launcher) spawnGatedWith(ctx context.Context, run *AgentRun, argv []string, subject string, at time.Time, env []string, stdin []byte) (cmd *exec.Cmd, out *os.File, held *Budget, err error) {
	gate := l.budgetStart(run)
	if !gate.Go {
		return nil, nil, &gate.State, nil
	}
	cmd, out, err = l.spawnWith(ctx, run, argv, subject, at, env, stdin)
	switch {
	case !gate.Probe:
	case err != nil:
		l.budgetRelease(run)
	default:
		l.budgetSpawned(run)
	}
	return cmd, out, nil, err
}

// budgetRefusal refuses a strategic role's start that the operator asked for
// by hand, with agent under cfg, while the budget state of its provider holds
// it (budgetRefused); nil when none does. It is checked before any run is
// recorded.
func (l *launcher) budgetRefusal(cfg AgentConfig, agent *manifest.Agent) error {
	if b, held := l.budgetHolds(budgetKeyFor(cfg, agent)); held {
		return l.budgetRefused(b)
	}
	return nil
}

// budgetRefused is the refusal, as a *Refused, of a start the operator asked
// for by hand that the budget state b holds, naming its provider and until
// (budgetHeldWhy).
func (l *launcher) budgetRefused(b Budget) error {
	return refused("%s", budgetHeldWhy(b, l.now()))
}

// heldOnce logs msg, with args, of a start l makes on its own that the
// budget state b holds, once per state: said remembers what was logged, so
// that a start held at every look is logged when it is first held and when
// the state it is held by changes, not at every look.
func (l *launcher) heldOnce(said map[string]bool, msg string, b Budget, args ...any) {
	why := budgetHeldWhy(b, l.now())
	if key := msg + "\x00" + why; !said[key] {
		said[key] = true
		l.log(msg, append(args, "provider", b.Provider, "until", b.Until.UTC().Format(time.RFC3339), "reason", why)...)
	}
}

// triggerWhy is why a strategic role's run was started, for its started
// agent event (S-0532), in a short form of the words its journal entry gives
// its trigger: the operator's asking and the orchestrator's said as theirs,
// the orchestrator's with the thread it names (S-0524, ADR-0222), a reply's
// with the first thread its triggers name (ADR-0407 §3), and any other
// trigger, a schedule's, an acceptance's, or an edit's, as startedBy says it.
func triggerWhy(run *AgentRun) string {
	switch run.Trigger {
	case TriggerAsked:
		return "the operator asked for it"
	case TriggerBacklog:
		return "it lay in the backlog without a plan"
	}
	switch thread, ours := orchestratorAsked(run.Trigger); {
	case ours && thread != "":
		return "the orchestrator asked for it again for what the operator wrote on " + thread
	case ours:
		return "the orchestrator asked for it"
	}
	if thread := planReplyAsked(run.Trigger); thread != "" {
		return "its planner's thread " + thread + " had a reply since it was last planned"
	}
	return startedBy(run)
}

// appendPlanned appends to the event log of the project at root the planned
// event of agent's run on item, which wrote the items written beyond it
// (ADR-0211 §1).
func appendPlanned(root, item, agent string, written []string) error {
	repo, err := workitem.Open(root)
	if err != nil {
		return err
	}
	it, err := repo.Get(item)
	if err != nil {
		return fmt.Errorf("reading the item planned: %w", err)
	}
	return inbox.AppendEvent(repo, inbox.PlannedEvent(it.ID, it.Type, it.Title, agent, written))
}

// plannedItems are the items a planner run on item, started at since, is
// said to have planned (S-0209): item first, then the items under it created
// since, then those under it created before and changed since, each in ID
// order. Under an epic are its stories and their tasks; under a story, its
// tasks. Archived items are not under it. The second since started counts
// as since.
func plannedItems(root, item string, since time.Time) ([]string, error) {
	repo, err := workitem.Open(root)
	if err != nil {
		return nil, err
	}
	all, err := repo.List(false)
	if err != nil {
		return nil, err
	}
	since = since.UTC().Truncate(time.Second)
	after := func(at string) bool {
		t, err := time.Parse(workitem.TimeFormat, at)
		return err == nil && !t.Before(since)
	}
	under := map[string]bool{item: true}
	var created, changed []string
	// List puts stories before tasks, so a story is known to be under the
	// epic before its tasks are seen.
	for _, it := range all {
		if it.ID == item || !under[it.Parent] {
			continue
		}
		under[it.ID] = true
		switch {
		case after(it.Created):
			created = append(created, it.ID)
		case after(it.Updated):
			changed = append(changed, it.ID)
		}
	}
	return append(append([]string{item}, created...), changed...), nil
}

// judgePlan is how a planner run that has ended went: asked when a question
// of its own on its item is open and unanswered, failed on a failed exit,
// and worked otherwise, an exit nobody saw included, since a planner leaves
// its item in no state that tells.
func judgePlan(root, item, agent string, exit *int) (outcome, why, thread string) {
	code := "an exit code nobody saw"
	if exit != nil {
		code = fmt.Sprintf("exit %d", *exit)
	}
	repo, err := workitem.Open(root)
	if err != nil {
		return OutcomeFailed, fmt.Sprintf("ended (%s); the project could not be read: %v", code, err), ""
	}
	on, err := threads.For(repo, item)
	if err != nil {
		return OutcomeFailed, fmt.Sprintf("ended (%s); the threads on %s could not be read: %v", code, item, err), ""
	}
	for _, th := range on {
		if awaitsAnswer(repo, th, agent) {
			return OutcomeAsked, "waiting for an answer to " + th.ID + ": " + th.Title, th.ID
		}
	}
	if exit != nil && *exit != 0 {
		return OutcomeFailed, fmt.Sprintf("ended (%s) planning %s", code, item), ""
	}
	return OutcomeWorked, "", ""
}
