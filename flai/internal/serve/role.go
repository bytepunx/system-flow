package serve

import (
	"context"
	"errors"
	"fmt"
	"path"
	"slices"
	"strings"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/actions"
	"github.com/bytepunx/system-flow/flai/internal/harness"
	"github.com/bytepunx/system-flow/flai/internal/hostapi"
	"github.com/bytepunx/system-flow/flai/internal/inbox"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/roles"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// A role a project defines, started on the operator's word (S-0417,
// ADR-0207).
//
// flai role run, the MCP tool role_run, and role.run through the host API
// start a role that a file under the design folder's workflows/roles
// defines through RunRole, behind the host action its file names: in the
// project's main checkout, with the role's agent (roles.<name>.agent over
// agent) and the harness's request for its file, on the item it is given
// when its file takes one. Like the planner it runs in a process of its own
// and records the run in serve/agents.json, under roles by its name and its
// item, with its log beside the others' under its name (openLog); the
// serving flai settles the run once its process is gone, judges how it went
// as a planner run's is, journals its end, and logs its activity in
// wip/agents/<name>.md, which charges nothing. It is no story's agent: it is
// not counted against the in-progress limit, and holds no story back. The
// agent of a formula's instance starts one too, for a role step of its
// formula, on the instance, through the same start with the trigger
// FormulaTrigger gives (S-0422); its end is an agent event on the instance,
// which that agent's wait_for_events reports. A role step that names the
// built-in analyzer starts it through the analyzer's own start, on the
// instance, the one built-in role a role step starts (S-0424).

// MethodRole is the method a defined role's start and end are journalled
// under, with the host action its file names as the entry's action.
const MethodRole = "serve.role"

// builtinRoles are the built-in roles, by name, each with how the operator
// starts it instead of by RunRole: they keep their own commands and start
// prompts, and their definitions take their role files' bodies, the
// project's or the baseline's, at the start every agent's run goes through
// (startOf, S-0419).
var builtinRoles = map[string]builtinRole{
	workitem.ActivityPlanner: {how: "**Plan** on the epic's or the story's page", acts: func(item string) []actions.Action {
		if id := workitem.CanonicalID(item); planned.MatchString(id) {
			return []actions.Action{actions.Plan(id)}
		}
		return nil
	}},
	workitem.ActivityOrchestrator: {how: "the orchestrate host action on, and **Start the orchestrator** while it is held", acts: func(string) []actions.Action {
		return []actions.Action{actions.StartOrchestrator()}
	}},
	workitem.ActivityAnalyzer: {how: "**Analyze now**", acts: func(string) []actions.Action {
		return []actions.Action{actions.Analyze("")}
	}},
	workitem.ActivityCurator: {how: "**Curate now**", acts: func(string) []actions.Action {
		return []actions.Action{actions.Curate()}
	}},
	assistantName: {how: "a message on the Assistant page", acts: func(string) []actions.Action {
		// no button sends a message: its words are the operator's own
		return nil
	}},
	roles.Merger: {how: "**Start the template upgrade**", acts: func(string) []actions.Action {
		return []actions.Action{actions.StartTemplateUpgrade()}
	}},
	// flai serve alone starts it, for threads (ADR-0433)
	roles.Delegate: {how: "the delegate host action on, and never by hand", acts: func(string) []actions.Action {
		return []actions.Action{actions.TurnOn(hostapi.ActionDelegate)}
	}},
}

// builtinRole is how the operator starts a built-in role: how, the step in
// words that name its button or its page and no command (ADR-0402 § 3), and
// acts, the actions that take the step for item, the item a start was asked
// on, "" when none is known.
type builtinRole struct {
	how  string
	acts func(item string) []actions.Action
}

// strategicRefused is refused's refusal of a strategic agent's start,
// carrying acts, the steps its words name for the operator (ADR-0402 § 2):
// errors.As still finds the *Refused in it, as every caller that tells a
// refusal from a failure asks.
func strategicRefused(acts []actions.Action, format string, args ...any) error {
	return withActions(refused(format, args...), acts...)
}

// hostActionOff is the refusal of a strategic agent's start while action,
// the host action it runs under, is off for the project, what naming it: it
// says that turning it on is the operator's, with Turn on or its toggle on
// the Features page, and carries Turn on (ADR-0402 § 3, § 4).
func hostActionOff(what, action string) error {
	return strategicRefused([]actions.Action{actions.TurnOn(action)}, "%s is off for this project: turning it on is the operator's, with **Turn on %s** or the %s toggle on the Features page", what, action, action)
}

// FormulaTrigger is the trigger of a role's run that the agent of story, an
// instance of the formula name, started for a role step of it (S-0422).
func FormulaTrigger(name, story string) string { return "formula " + name + " " + story }

// formulaTriggered is the formula and the story of trigger when it is one
// FormulaTrigger gives, and ok false otherwise.
func formulaTriggered(trigger string) (name, story string, ok bool) {
	rest, ok := strings.CutPrefix(trigger, "formula ")
	if !ok {
		return "", "", false
	}
	name, story, ok = strings.Cut(rest, " ")
	if !ok || name == "" || workitem.TypeOfID(story) != workitem.Story || strings.Contains(story, " ") {
		return "", "", false
	}
	return name, story, true
}

// RunRole starts name, a role project e defines in its role file, on item
// when its file takes one, with inputs, the run's inputs in the order given,
// and returns its run as recorded, with trigger as what started it:
// TriggerAsked for the operator's asking, FormulaTrigger's for the agent of
// a formula's instance (S-0422). It is refused, as a
// *Refused, for a built-in role's name, a name no role file gives, or one
// whose file does not load; while the host action the file names is off for
// the project; for an item when the file takes none, without one when it
// takes some, and for an item of a kind it does not take or that is
// archived, done, or cancelled; while a run of the role on the same item, or
// on none, runs; when its agent's harness is the host's command and none is
// set, or one flai cannot start; and while the budget state of its agent's
// provider holds its start, naming the provider and until, with nothing
// recorded (S-0534). It does not wait for the run: the serving flai settles
// it once the process is gone.
//
// With FormulaTrigger's trigger, which runTrigger in cmd gives the agent of
// a formula's instance for a role step of its formula, the built-in analyzer
// is the one built-in role started: through the analyzer's own start, with
// its checks, under the analyze host action, its focus the instance's, and
// the instance as the run's, so that its end is an agent event on the
// instance (analyzeStep, S-0424). The planner, the orchestrator, and the
// curator are refused for such a step, and every built-in role for any
// other trigger, the operator's own asking among them.
func RunRole(ctx context.Context, o Options, e Entry, name, item string, inputs []harness.Input, trigger string) (*AgentRun, error) {
	if _, story, ok := formulaTriggered(trigger); ok {
		if name == workitem.ActivityAnalyzer {
			return analyzeStep(ctx, o, e, story, item, inputs, trigger)
		}
		if b, builtin := builtinRoles[name]; builtin {
			return nil, strategicRefused(b.acts(item), "%s is a built-in role a role step cannot start: only the analyzer is started for a role step, through the analyzer's own start; the operator starts the %s with %s", name, name, b.how)
		}
	}
	rs, err := roleCheck(o, e, name, item)
	if err != nil {
		return nil, err
	}
	l := newLauncher(o, e)
	l.handOver = true
	if err := l.budgetRefusal(rs.cfg, rs.agent); err != nil {
		return nil, err
	}
	if _, held := l.role(ctx, rs.cfg, rs.file, rs.item, rs.agent, inputs, trigger); held != nil {
		return nil, l.budgetRefused(*held)
	}
	run := o.Dir.AgentStates()[e.Root].Roles[rs.file.Name][rs.item]
	if run == nil {
		return nil, fmt.Errorf("the run of the role %s was not recorded in %s", rs.file.Name, o.Dir.agents())
	}
	if run.Error != "" {
		return run, l.notStarted(run)
	}
	return run, nil
}

// startRole starts name, a role project e defines, on item, or on none,
// with trigger, what started it, through l, the project's launcher, whose
// lock the caller holds: the start an event or a schedule takes (S-0418).
// roleCheck's refusal is a *Refused, as for RunRole. A start the budget state
// of its provider holds is not made and nothing is recorded: held is that
// state, which the caller keeps the start for, to try again at a later look,
// rather than refuse it as RunRole does a start asked by hand (D-0421).
func startRole(ctx context.Context, o Options, e Entry, l *launcher, name, item, trigger string) (started bool, held *Budget, err error) {
	return startRoleFor(ctx, o, e, l, name, item, trigger, nil, false)
}

// startRoleFor is startRole for a run started for reasons, their lines, which
// its request carries, so that its session reads them in FLAI_REASONS and its
// start prompt's fields hold them (harness.Request.Reasons, ADR-0407 §3).
// With reply, the run is for a reply on a thread one of its runs owns, among
// the reasons: a harness that does not resolve for it (harnessFor) is then
// refused, as a *Refused, before any run is recorded, as a story's agent's is
// for a reply (startOnReplies), so that the reply keeps awaiting the role
// rather than be taken by a failed run.
func startRoleFor(ctx context.Context, o Options, e Entry, l *launcher, name, item, trigger string, reasons []string, reply bool) (started bool, held *Budget, err error) {
	rs, err := roleCheck(o, e, name, item)
	if err != nil {
		return false, nil, err
	}
	if reply {
		if _, err := rs.cfg.harnessFor("the role "+rs.file.Name, rs.agent); err != nil {
			var no *Refused
			if errors.As(err, &no) {
				return false, nil, err
			}
			return false, nil, refused("%s", err.Error())
		}
	}
	started, held = l.roleRunFor(ctx, rs.cfg, rs.file, rs.item, rs.agent, nil, trigger, false, "", reasons, nil)
	return started, held, nil
}

// roleStart is what a defined role is started with once the checks pass:
// the operator's say, its file, its item's canonical ID or "", and its
// agent.
type roleStart struct {
	cfg   AgentConfig
	file  roles.Role
	item  string
	agent *manifest.Agent
}

// roleCheck makes RunRole's checks before name is started on item in
// project e, and returns what it is started with. A refusal is a *Refused;
// a project, a role file folder, or an item that cannot be read is an error.
func roleCheck(o Options, e Entry, name, item string) (roleStart, error) {
	repo, err := openRepo(o, e.Root)
	if err != nil {
		return roleStart{}, err
	}
	f, err := definedRole(repo, name)
	if err != nil {
		return roleStart{}, err
	}
	var cfg AgentConfig
	if o.Agent != nil {
		cfg = o.Agent(e.Root)
	}
	if !cfg.RoleActions[f.Action] {
		return roleStart{}, hostActionOff(fmt.Sprintf("the %s host action, which the role %s's file %s names,", f.Action, f.Name, f.Path), f.Action)
	}
	if item, err = roleItem(repo, f, item); err != nil {
		return roleStart{}, err
	}
	if run := o.Dir.AgentStates()[e.Root].Roles[f.Name][item]; run.running() {
		return roleStart{}, refused("the role %s is already running %s (pid %d, started %s); a role has one run %s at a time", f.Name, onItem(item), run.PID, run.Started, onItem(item))
	}
	if err := agentOff("the role "+f.Name, "roles."+f.Name+".agent", repo.Manifest.Roles[f.Name].Agent); err != nil {
		return roleStart{}, err
	}
	// flai's built-in default when nothing names a harness and no command is
	// set (ADR-0261)
	agent := cfg.startAgent(repo.Manifest.RoleAgent(f.Name))
	if err := cfg.refuseUnstartable("the role "+f.Name, agent); err != nil {
		return roleStart{}, err
	}
	return roleStart{cfg: cfg, file: f, item: item, agent: agent}, nil
}

// onItem says where a run is: on its item, or on no item.
func onItem(item string) string {
	if item == "" {
		return "on no item"
	}
	return "on " + item
}

// definedRole is the role file of repo's project that gives the role name.
// A built-in role's name, a name no file gives, and a file of that name that
// does not load are refused, saying why and what to do; a built-in role's
// refusal carries the operator's step that starts it, the planner's none,
// since no item is known here.
func definedRole(repo *workitem.Repo, name string) (roles.Role, error) {
	if b, builtin := builtinRoles[name]; builtin {
		return roles.Role{}, strategicRefused(b.acts(""), "%s is a built-in role, which the operator starts with %s, not as a role the project defines", name, b.how)
	}
	design := repo.Manifest.Layout["design"]
	all, problems, err := roles.Load(repo.Root, design)
	if err != nil {
		return roles.Role{}, err
	}
	var names []string
	for _, f := range all {
		if f.Name == name {
			return f, nil
		}
		if _, builtin := builtinRoles[f.Name]; !builtin {
			names = append(names, f.Name)
		}
	}
	for _, p := range problems {
		if strings.TrimSuffix(path.Base(p.Path), ".md") == name {
			return roles.Role{}, refused("the role file %s does not load (%s: %s); fix what that names", p.Path, p.Code, p.Message)
		}
	}
	if len(names) == 0 {
		return roles.Role{}, refused("the project defines no role %s, nor any other: give a role its file under %s, as ADR-0207 says", name, roles.Dir(design))
	}
	return roles.Role{}, refused("the project defines no role %s; the roles it defines are %s", name, strings.Join(names, ", "))
}

// roleItem is item, as f's run takes it, by its canonical ID, or "" for a
// run on no item. A file that takes no item refuses one; a file that takes
// items refuses a run on none, since every run of such a role is on one of
// them (ADR-0207 §2, §3), and an item of a kind it does not take, or that is
// archived, or closed: in a state of the accepted or the cancelled kind.
func roleItem(repo *workitem.Repo, f roles.Role, item string) (string, error) {
	switch {
	case item == "" && len(f.Item) == 0:
		return "", nil
	case item == "":
		return "", refused("the role %s runs on an item, a %s, as its file %s says; give it one", f.Name, strings.Join(f.Item, " or "), f.Path)
	case len(f.Item) == 0:
		return "", refused("the role %s takes no item, as its file %s says, and was given %s; run it on none", f.Name, f.Path, item)
	}
	id := workitem.CanonicalID(item)
	if kind := workitem.TypeOfID(id); !slices.Contains(f.Item, kind) {
		return "", refused("the role %s runs on a %s, as its file %s says, and %q is none", f.Name, strings.Join(f.Item, " or "), f.Path, item)
	}
	it, err := repo.Get(id)
	if err != nil {
		return "", err
	}
	switch {
	case it.Archived:
		return "", refused("%s is archived; the role %s runs on an item still on the board", it.ID, f.Name)
	case isClosed(repo.Flow(), it.Status):
		return "", refused("%s is %s; the role %s runs on an item still open", it.ID, it.Status, f.Name)
	}
	return it.ID, nil
}

// role starts the role f on item with agent and inputs, records the run
// with trigger, what started it (asked, "<event> <ID>", or "schedule
// <spec>", joined by semicolons when coalesced, or "formula <name>
// <S-nnnn>"), journals it under f's action, and says whether it started. A
// start
// the budget state of its provider holds is not made and nothing is
// recorded: held is that state, nil when it was not held (spawnGatedWith,
// S-0534).
func (l *launcher) role(ctx context.Context, cfg AgentConfig, f roles.Role, item string, agent *manifest.Agent, inputs []harness.Input, trigger string) (started bool, held *Budget) {
	return l.roleRun(ctx, cfg, f, item, agent, inputs, trigger, false, "")
}

// roleRun is role, for f a role the project defines, or, with builtin, a
// built-in role started from its role file, the project's or the baseline's,
// as the merger is (ADR-0398 §4): the harness is then asked for the built-in
// role by its verb, given its file as Builtin (builtinFile), so that it runs
// as its own definition, and the run is recorded, judged, journalled, and
// logged as a defined role's run is. merge is the story whose rebase merge
// the merger's run settles, which its run records and its harness is given
// (ADR-0400 §3), "" for every other run.
func (l *launcher) roleRun(ctx context.Context, cfg AgentConfig, f roles.Role, item string, agent *manifest.Agent, inputs []harness.Input, trigger string, builtin bool, merge string) (started bool, held *Budget) {
	return l.roleRunFor(ctx, cfg, f, item, agent, inputs, trigger, builtin, merge, nil, nil)
}

// roleRunFor is roleRun for a run of a role the project defines that flai
// serve started for reasons, their lines, which go to its request
// (harness.Request.Reasons): the reply on a thread its run owns among them
// (ADR-0407 §3). The delegate's start, del, gives its reasons and its trigger
// itself, read as the start is made and again when one that was held is, and
// is told what came of it before the run's end can be seen (ADR-0433 §3); one
// with no reason left starts nothing. Every other run is given none, and del
// nil.
func (l *launcher) roleRunFor(ctx context.Context, cfg AgentConfig, f roles.Role, item string, agent *manifest.Agent, inputs []harness.Input, trigger string, builtin bool, merge string, reasons []string, del *delegateStart) (started bool, held *Budget) {
	if del != nil {
		if reasons, trigger = del.reasons(); len(reasons) == 0 {
			return false, nil
		}
	}
	now := l.now().UTC()
	run := &AgentRun{Item: item, Agent: harness.RoleAgent(f.Name, item), Role: f.Role, RoleName: f.Name, Action: f.Action,
		Started: now.Format(time.RFC3339), Session: newSession(), Trigger: trigger, Merge: merge}
	if agent != nil {
		run.Model = agent.Model
	}
	entry := hostapi.Entry{At: run.Started, Action: f.Action, Method: MethodRole, Project: l.entry.Key, Root: l.entry.Root, By: "flai serve"}
	fail := func(err error) (bool, *Budget) {
		run.Error, run.Ended, run.Outcome, run.Why = err.Error(), run.Started, OutcomeFailed, "could not be started: "+err.Error()
		l.keepFailure(run, err)
		l.told(run)
		if del != nil {
			del.made(run)
		}
		entry.Outcome, entry.Detail = "failed", fmt.Sprintf("the role %s %s could not be started: %s", f.Name, onItem(item), run.Error)
		if l.record != nil {
			l.record(entry)
		}
		l.log("role could not be started", "role", f.Name, "item", item, "trigger", run.Trigger, "harness", run.Harness, "err", run.Error)
		appendAgentEvent(l.entry.Root, run, inbox.AgentFailed, run.Why, l.warn)
		return false, nil
	}
	// the harness its name resolves to, on that harness's settings (ADR-0372)
	on, err := cfg.harnessFor("the role "+f.Name, agent)
	name, adapter := on.name, on.adapter
	run.Harness = name
	if err != nil {
		return fail(err)
	}
	req := harness.Request{Role: f.Role, Item: item, Inputs: inputs, Root: l.entry.Root, Project: l.entry.Key, Agent: on.agent,
		Name: run.Agent, Flai: cfg.Flai, Session: run.Session, MergeStory: merge, Reasons: reasons}
	if !builtin {
		req.RoleFile = &f // a built-in role's file is given by builtinFile
	}
	spec, keys, err := l.startOf(on.cfg, run, adapter, name, req)
	if w := startWait(nil); errors.As(err, &w) {
		// held for its image job or the project's HTTP MCP server, with what
		// started it, and made again once the wait is over (holdFor, S-0751,
		// I-0476): no failure is recorded
		l.holdFor(ctx, run, w, func(ctx context.Context) bool {
			_, held := l.roleRunFor(ctx, cfg, f, item, agent, inputs, trigger, builtin, merge, reasons, del)
			if del != nil && held == nil {
				l.dropHeld(run) // with no reason left there was nothing to start
			}
			return held != nil
		})
		return true, nil
	}
	if err != nil {
		return fail(err)
	}
	cmd, out, held, err := l.spawnGatedWith(ctx, run, spec.Argv, f.Name, now, append(spec.Env, keys...), spec.Stdin)
	if held != nil {
		return false, held
	}
	if err != nil {
		return fail(err)
	}
	l.told(run)
	if del != nil {
		del.made(run)
	}
	entry.Outcome, entry.Detail = "done", fmt.Sprintf("started %s to run the role %s %s as %s (pid %d), started by %s; log %s", run.startedSaid(), f.Name, onItem(item), run.Agent, run.PID, run.Trigger, run.Log)
	if l.record != nil {
		l.record(entry)
	}
	l.log("role started", "role", f.Name, "item", item, "trigger", run.Trigger, "harness", run.Harness, "command", run.Command, "pid", run.PID)
	appendAgentEvent(l.entry.Root, run, inbox.AgentStarted, triggerWhy(run), l.warn)
	l.await(cmd, out, run.PID, func(code int) { l.roleEnded(run, &code) })
	return true, nil
}

// dropHeld takes run, a role's run recorded as waiting to start, out of the
// record, since nothing is left to start it for: it never ran. One that was
// replaced since is left.
func (l *launcher) dropHeld(run *AgentRun) {
	dropped := false
	l.dir.updateAgent(l.entry.Root, func(s *AgentState) {
		if cur := s.Roles[run.RoleName][run.Item]; cur.same(run) && cur.startHeld() {
			delete(s.Roles[run.RoleName], run.Item)
			dropped = true
		}
	})
	if !dropped {
		return
	}
	l.log("held role start dropped, since no reason for it is left", "role", run.RoleName, "item", run.Item)
	if l.changed != nil {
		l.changed(run)
	}
}

// roleEnded records a defined role's run as ended, with its exit code when
// it was seen, as judgeRole judges it, journals the end under the role's
// action, and logs its activity in the role's activity document,
// wip/agents/<name>.md, naming its item when it ran on one and what started
// it, which charges nothing. An activity that cannot be logged is warned of,
// and the run stays recorded as it ended. The end that recorded the run as
// ended first appends its agent event, as a planner run's does (S-0532). A
// run whose log ends on the harness's usage limit and that asked nothing is
// failed on it, with why naming the limit, whether its exit was seen or not,
// and marked so (limitEnded); every end feeds its provider's budget state
// once (budgetEnd, S-0534), as a planner run's does. The delegate's settles
// the threads it was started for (delegateEnded).
func (l *launcher) roleEnded(run *AgentRun, exit *int) {
	ended := *run
	ended.Ended, ended.Exit = l.now().UTC().Format(time.RFC3339), exit
	ended.Outcome, ended.Why, ended.Thread = judgeRole(l.entry.Root, run, exit)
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
	if run.RoleName == roles.Delegate {
		l.delegateEnded(&ended)
	}
	args := []any{"role", run.RoleName, "item", run.Item, "pid", run.PID, "outcome", ended.Outcome}
	if exit != nil {
		args = append(args, "exit", *exit)
	}
	l.log("role ended", args...)
	if l.record != nil {
		e := hostapi.Entry{At: ended.Ended, Action: run.Action, Method: MethodRole, Project: l.entry.Key, Root: l.entry.Root, By: "flai serve",
			Outcome: "done", Detail: fmt.Sprintf("the role %s %s, as %s (pid %d), ended, %s", run.RoleName, onItem(run.Item), run.Agent, run.PID, ended.Outcome)}
		switch ended.Outcome {
		case OutcomeFailed:
			e.Outcome, e.Detail = "failed", e.Detail+": "+ended.Why
		case OutcomeAsked:
			e.Detail += ": " + ended.Why
		}
		l.record(e)
	}
	var items []string
	if run.Item != "" {
		items = []string{run.Item}
	}
	if _, err := logRunEnd(l.dir, l.entry.Root, l.entry.Key, run.RoleName, run.Log, run.Trigger, "", items); err != nil {
		l.warn("role activity not logged", "role", run.RoleName, "item", run.Item, "err", err)
	}
}

// judgeRole is how a defined role's run that has ended went, as a planner
// run's is (judgePlan): asked when a question of its own is open and
// unanswered, on its item when it ran on one and anywhere otherwise; failed
// on a failed exit; and worked otherwise, an exit nobody saw included.
func judgeRole(root string, run *AgentRun, exit *int) (outcome, why, thread string) {
	code := "an exit code nobody saw"
	if exit != nil {
		code = fmt.Sprintf("exit %d", *exit)
	}
	repo, err := workitem.Open(root)
	if err != nil {
		return OutcomeFailed, fmt.Sprintf("ended (%s); the project could not be read: %v", code, err), ""
	}
	var on []*threads.Thread
	if run.Item != "" {
		on, err = threads.For(repo, run.Item)
	} else {
		on, err = threads.List(repo)
	}
	if err != nil {
		return OutcomeFailed, fmt.Sprintf("ended (%s); the threads the role %s may have asked on could not be read: %v", code, run.RoleName, err), ""
	}
	for _, th := range on {
		if awaitsAnswer(repo, th, run.Agent) {
			return OutcomeAsked, "waiting for an answer to " + th.ID + ": " + th.Title, th.ID
		}
	}
	if exit != nil && *exit != 0 {
		return OutcomeFailed, fmt.Sprintf("ended (%s) running the role %s %s", code, run.RoleName, onItem(run.Item)), ""
	}
	return OutcomeWorked, "", ""
}
