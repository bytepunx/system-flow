package roles

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

func TestConditionsTableIsWellFormed(t *testing.T) {
	seen := map[string]bool{}
	for _, c := range Conditions {
		if seen[c.Name] {
			t.Errorf("condition %s is listed twice", c.Name)
		}
		seen[c.Name] = true
		if !kebab.MatchString(c.Name) || c.Allows == "" {
			t.Errorf("condition %+v needs a kebab-case name and what it allows", c)
		}
		// A condition qualifies calls, triggers, or both (ADR-0211 §3), or
		// else each files entry and nothing more.
		if c.Files == (c.OnCall() || c.OnTrigger()) {
			t.Errorf("condition %s qualifies calls %v, a trigger %v, files %v; want calls or a trigger, or files alone", c.Name, c.OnCall(), c.OnTrigger(), c.Files)
		}
		if c.Schedule && len(c.Events) > 0 {
			t.Errorf("condition %s qualifies both a schedule and events", c.Name)
		}
		if c.Permission != "" && !slices.Contains(Permissions, c.Permission) {
			t.Errorf("condition %s is gated by unknown permission %s", c.Name, c.Permission)
		}
		for _, p := range c.Also {
			if c.Permission == "" || p == c.Permission || !slices.Contains(Permissions, p) {
				t.Errorf("condition %s may also stand under %s, unknown, its own, or with no permission gating it", c.Name, p)
			}
		}
		for _, e := range c.Events {
			if !slices.Contains(Events, e) {
				t.Errorf("condition %s qualifies unknown event %s", c.Name, e)
			}
		}
	}
	for _, g := range Gated {
		if !slices.Contains(Permissions, g.Permission) {
			t.Errorf("gate %+v names an unknown permission", g)
		}
		if g.Condition == "" {
			continue
		}
		c, ok := Condition(g.Condition)
		if !ok || !c.GatedBy(g.Permission) || !c.Qualifies(g.Call) {
			t.Errorf("gate %+v names a condition that does not qualify its call under its permission", g)
		}
	}
	for name := range matches {
		if c, ok := Condition(name); !ok || !c.OnTrigger() {
			t.Errorf("match %s is for no condition that qualifies a trigger", name)
		}
	}
	// ADR-0250 §5: every trigger condition is judged against an occurrence,
	// by its match, or by Trigger.Holds for one with an argument (ADR-0304)
	for _, c := range Conditions {
		if _, ok := matches[c.Name]; ok != (c.OnTrigger() && c.Argument == "") {
			t.Errorf("condition %s qualifies a trigger %v, takes an argument %q, has a match %v", c.Name, c.OnTrigger(), c.Argument, ok)
		}
		// ADR-0304 §1: to is the only condition that takes an argument
		if (c.Argument != "") != (c.Name == CondTo) {
			t.Errorf("condition %s takes argument %q", c.Name, c.Argument)
		}
	}
	// ADR-0304 §5: each old name stands for a condition that takes its
	// argument, and is not itself a condition
	for name, a := range ConditionAliases {
		if c, ok := Condition(a.Cond); !ok || c.Argument == "" || a.Arg == "" {
			t.Errorf("alias %s stands for %+v, which is no condition with an argument", name, a)
		}
		if _, ok := Condition(name); ok || slices.Contains(ConditionNames(), name) {
			t.Errorf("alias %s is listed among the conditions", name)
		}
	}
	for _, f := range Never {
		for _, w := range f.Unless {
			if _, ok := Condition(w); !ok {
				t.Errorf("never-granted %s names unknown condition %s", f.Call, w)
			}
		}
	}
}

func TestCondition(t *testing.T) {
	c, ok := Condition("to-ready")
	if !ok || c.Permission != PromoteToReady || !c.Qualifies("flai move") || c.Qualifies("item_new") {
		t.Errorf("Condition(to-ready) = %+v, %v", c, ok)
	}
	// S-0523, ADR-0224: cost-inputs stands under either permission that
	// lets the orchestrator set cost of delay inputs, and no other
	cost := cond(t, "cost-inputs")
	if !cost.GatedBy(PlanBacklogStories) || !cost.GatedBy(SetCostOfDelay) || cost.GatedBy(FinalizeDrafts) || cost.GatedBy("") || c.GatedBy(SetCostOfDelay) {
		t.Errorf("cost-inputs = %+v, to-ready = %+v", cost, c)
	}
	// ADR-0304: to qualifies the moved event and both move calls, and takes
	// the state as its argument; the old names are no conditions of their own
	to, ok := Condition(CondTo)
	if !ok || to.Argument != "state" || to.Permission != "" || !to.Qualifies("item_move") || !to.Qualifies("flai move") || to.Qualifies("item_new") ||
		!to.QualifiesTrigger(Trigger{Kind: TriggerEvent, Event: "moved"}) || to.QualifiesTrigger(Trigger{Kind: TriggerEvent, Event: "review"}) {
		t.Errorf("Condition(to) = %+v, %v; want it on item_move, flai move, and {event: moved}, taking a state", to, ok)
	}
	for _, old := range []string{"to-review", "to-backlog"} {
		if _, ok := Condition(old); ok {
			t.Errorf("Condition(%s) found a condition; want it an alias alone", old)
		}
	}
	if got := ConditionAliases["to-review"].String(); got != "{to: review}" {
		t.Errorf("to-review is read as %s, want {to: review}", got)
	}
	if got := ConditionAliases["to-backlog"].String(); got != "{to: backlog}" {
		t.Errorf("to-backlog is read as %s, want {to: backlog}", got)
	}
	for name, event := range map[string]string{"draft-changed": "edited", "awaits-orchestrator": "thread", "awaits-delegate": "thread", "passed-in-review": "verified"} {
		c, ok := Condition(name)
		if !ok || c.OnCall() || !c.OnTrigger() || !c.QualifiesTrigger(Trigger{Kind: TriggerEvent, Event: event}) || c.Allows == "" {
			t.Errorf("Condition(%s) = %+v, %v; want a trigger condition on {event: %s}", name, c, ok, event)
		}
	}
	if _, ok := Condition("anything-goes"); ok {
		t.Error("Condition(anything-goes) found a condition")
	}
}

func TestQualifiesTrigger(t *testing.T) {
	stale, _ := Condition("stale-figures")
	each, _ := Condition("each-ready-story")
	draft, _ := Condition("draft-only")
	cases := []struct {
		cond Cond
		t    Trigger
		want bool
	}{
		{stale, Trigger{Kind: TriggerEvent, Event: "edited"}, true},
		{stale, Trigger{Kind: TriggerEvent, Event: "accepted"}, false},
		{stale, Trigger{Kind: TriggerSchedule, Schedule: "planning.schedule"}, false},
		{each, Trigger{Kind: TriggerSchedule, Schedule: "planning.schedule"}, true},
		{each, Trigger{Kind: TriggerAsked}, false},
		{draft, Trigger{Kind: TriggerEvent, Event: "edited"}, false},
		{cond(t, CondTo), Trigger{Kind: TriggerEvent, Event: "moved"}, true},
		{cond(t, CondTo), Trigger{Kind: TriggerEvent, Event: "review"}, false},
		{cond(t, CondTo), Trigger{Kind: TriggerEvent, Event: "edited"}, false},
		{cond(t, CondTo), Trigger{Kind: TriggerSchedule, Schedule: "planning.schedule"}, false},
		{cond(t, "draft-changed"), Trigger{Kind: TriggerEvent, Event: "edited"}, true},
		{cond(t, "draft-changed"), Trigger{Kind: TriggerEvent, Event: "moved"}, false},
		{cond(t, "awaits-orchestrator"), Trigger{Kind: TriggerEvent, Event: "thread"}, true},
		{cond(t, "awaits-orchestrator"), Trigger{Kind: TriggerEvent, Event: "thread-opened"}, false},
		{cond(t, "awaits-delegate"), Trigger{Kind: TriggerEvent, Event: "thread"}, true},
		{cond(t, "awaits-delegate"), Trigger{Kind: TriggerEvent, Event: "thread-opened"}, false},
		{cond(t, "awaits-delegate"), Trigger{Kind: TriggerSchedule, Schedule: "roles.delegate.schedule"}, false},
		{cond(t, "passed-in-review"), Trigger{Kind: TriggerEvent, Event: "verified"}, true},
		{cond(t, "passed-in-review"), Trigger{Kind: TriggerEvent, Event: "moved"}, false},
	}
	for _, tc := range cases {
		if got := tc.cond.QualifiesTrigger(tc.t); got != tc.want {
			t.Errorf("%s.QualifiesTrigger(%+v) = %v, want %v", tc.cond.Name, tc.t, got, tc.want)
		}
	}
}

// cond is the condition named name, failing the test when there is none.
func cond(t *testing.T, name string) Cond {
	t.Helper()
	c, ok := Condition(name)
	if !ok {
		t.Fatalf("no condition %s", name)
	}
	return c
}

// ADR-0211 §3: each trigger condition with a match holds on an occurrence of
// its event that matches, and not on one that does not, nor on another event.
func TestMatches(t *testing.T) {
	cases := []struct {
		name string
		o    Occurrence
		want bool
	}{
		{"draft-changed", Occurrence{Event: "edited", Draft: true}, true},
		{"draft-changed", Occurrence{Event: "edited"}, false},
		{"draft-changed", Occurrence{Event: "moved", Draft: true}, false},
		{"awaits-orchestrator", Occurrence{Event: "thread", Awaits: "you"}, true},
		// ADR-0350: a thread awaiting the operator holds only when its newest
		// entry is by a story's agent or a planner, not by flai serve, the
		// orchestrator, or the operator
		{"awaits-orchestrator", Occurrence{Event: "thread", Awaits: "operator", ByAgent: true}, true},
		{"awaits-orchestrator", Occurrence{Event: "thread", Awaits: "operator"}, false},
		{"awaits-orchestrator", Occurrence{Event: "thread", Awaits: "planner-S-0001"}, false},
		{"awaits-orchestrator", Occurrence{Event: "thread"}, false},
		{"awaits-orchestrator", Occurrence{Event: "thread-opened", Awaits: "you"}, false},
		// ADR-0329: a job that passed on a story in review, and nothing else
		{"passed-in-review", Occurrence{Event: "verified", Verdict: "passed", InReview: true}, true},
		{"passed-in-review", Occurrence{Event: "verified", Verdict: "passed", Recorded: true, InReview: true}, false},
		{"passed-in-review", Occurrence{Event: "verified", Verdict: "failed", InReview: true}, false},
		{"passed-in-review", Occurrence{Event: "verified", Verdict: "stopped", InReview: true}, false},
		{"passed-in-review", Occurrence{Event: "verified", Verdict: "interrupted", InReview: true}, false},
		{"passed-in-review", Occurrence{Event: "verified", Verdict: "passed"}, false},
		{"passed-in-review", Occurrence{Event: "moved", Verdict: "passed", InReview: true}, false},
	}
	for _, tc := range cases {
		holds, implemented := cond(t, tc.name).Matches(tc.o)
		if !implemented || holds != tc.want {
			t.Errorf("%s.Matches(%+v) = %v, %v; want %v, true", tc.name, tc.o, holds, implemented, tc.want)
		}
	}
	// to's match needs its argument, which only Trigger.Holds sees
	for _, name := range []string{"draft-only", "under-folder", "cost-inputs", CondTo} {
		if holds, implemented := cond(t, name).Matches(Occurrence{Event: "edited", Draft: true}); holds || implemented {
			t.Errorf("%s.Matches = %v, %v; want no match implemented", name, holds, implemented)
		}
	}
}

// ADR-0433 §2: awaits-delegate holds at once or once after has passed, by the
// thread and by whether the orchestrator may answer it, and DelegateDue says
// how long is left of a wait.
func TestAwaitsDelegate(t *testing.T) {
	const after = 30 * time.Minute
	// state is a thread just asked that the orchestrator may answer, changed
	// by change when it is not nil.
	state := func(change func(*ThreadState)) *ThreadState {
		s := &ThreadState{OrchestratorOn: true, AnswerThreads: manifest.AnswerRecommend, After: after}
		if change != nil {
			change(s)
		}
		return s
	}
	recommended := state(func(s *ThreadState) { s.RecommendedBy = Orchestrator })
	// overruled is a thread whose decision was overruled an hour ago with no
	// preference, changed by change when it is not nil.
	overruled := func(change func(*OverruleState)) *ThreadState {
		o := &OverruleState{Ago: time.Hour}
		if change != nil {
			change(o)
		}
		return state(func(s *ThreadState) { s.Overruled = o })
	}
	cases := []struct {
		name   string
		awaits string
		thread *ThreadState
		want   bool
		in     time.Duration
	}{
		{"another author's recommendation", "operator", recommended, true, 0},
		{"a permission prompt", "operator", state(func(s *ThreadState) { s.PermissionPrompt = true }), true, 0},
		{"a waiver asked for", "operator", state(func(s *ThreadState) { s.WaiverAsk = true }), true, 0},
		{"opened by the orchestrator", "operator", state(func(s *ThreadState) { s.ByOrchestrator = true }), true, 0},
		{"any other, just asked", "operator", state(nil), false, after},
		{"any other, just asked, the orchestrator autonomous", "operator", state(func(s *ThreadState) { s.AnswerThreads = manifest.AnswerAutonomous }), false, after},
		{"any other, one second short of after", "operator", state(func(s *ThreadState) { s.Waited = after - time.Second }), false, time.Second},
		{"any other, exactly at after", "operator", state(func(s *ThreadState) { s.Waited = after }), true, 0},
		{"any other, past after", "operator", state(func(s *ThreadState) { s.Waited = after + time.Hour }), true, 0},
		{"any other, with no wait set", "operator", state(func(s *ThreadState) { s.After = 0 }), true, 0},
		{"the orchestrator's host action off", "operator", state(func(s *ThreadState) { s.OrchestratorOn = false }), true, 0},
		{"answer_threads off", "operator", state(func(s *ThreadState) { s.AnswerThreads = manifest.AnswerOff }), true, 0},
		{"answer_threads not set", "operator", state(func(s *ThreadState) { s.AnswerThreads = "" }), true, 0},
		{"the delegate's own recommendation", "operator", state(func(s *ThreadState) { s.RecommendedBy = Delegate }), false, after},
		{"the delegate's own recommendation, past after", "operator", state(func(s *ThreadState) { s.RecommendedBy, s.Waited = Delegate, after }), true, 0},
		{"the delegate's own recommendation on a permission prompt", "operator", state(func(s *ThreadState) { s.RecommendedBy, s.PermissionPrompt = Delegate, true }), true, 0},
		{"a credential needed", "operator", state(func(s *ThreadState) { s.NeedsCredential, s.Waited = true, after }), false, 0},
		{"a credential needed, just asked", "operator", state(func(s *ThreadState) { s.NeedsCredential = true }), false, 0},
		{"a credential needed, recommended on", "operator", state(func(s *ThreadState) { s.NeedsCredential, s.RecommendedBy = true, Orchestrator }), false, 0},
		{"left", "operator", state(func(s *ThreadState) { s.Left, s.Waited = true, after }), false, 0},
		{"left, recommended on", "operator", state(func(s *ThreadState) { s.Left, s.RecommendedBy = true, Orchestrator }), false, 0},
		{"a permission prompt, left", "operator", state(func(s *ThreadState) { s.Left, s.PermissionPrompt = true, true }), false, 0},
		{"a waiver asked for, left", "operator", state(func(s *ThreadState) { s.Left, s.WaiverAsk = true, true }), false, 0},
		{"left, the orchestrator's host action off", "operator", state(func(s *ThreadState) { s.Left, s.OrchestratorOn = true, false }), false, 0},
		{"an act waits", "operator", state(func(s *ThreadState) { s.ActWaits, s.Waited = true, after }), false, 0},
		{"an act waits, opened by the orchestrator", "operator", state(func(s *ThreadState) { s.ActWaits, s.ByOrchestrator = true, true }), false, 0},
		{"awaiting a story's agent", "agent-S-0001", recommended, false, 0},
		{"awaiting the reader", "you", recommended, false, 0},
		{"answered by the operator, awaiting no one", "", recommended, false, 0},
		{"answered by the operator during the wait", "", state(func(s *ThreadState) { s.Waited = after - time.Second }), false, 0},
		{"a thread not read", "operator", nil, false, 0},
		{"overruled with no preference", "", overruled(nil), true, 0},
		{"overruled, awaiting a story's agent", "agent-S-0001", overruled(nil), true, 0},
		{"overruled, and asked on again", "operator", overruled(nil), true, 0},
		{"overruled, exactly as old as it may be", "", overruled(func(s *OverruleState) { s.Ago = OverruleWithin }), true, 0},
		{"overruled, a second too old", "", overruled(func(s *OverruleState) { s.Ago = OverruleWithin + time.Second }), false, 0},
		{"overruled with a preference", "", overruled(func(s *OverruleState) { s.Preference = true }), false, 0},
		{"overruled, the record naming it", "", overruled(func(s *OverruleState) { s.Recorded = true }), false, 0},
		{"overruled, its item cancelled", "", overruled(func(s *OverruleState) { s.Cancelled = true }), false, 0},
		{"overruled with a preference, and asked on again", "operator", overruled(func(s *OverruleState) { s.Preference = true }), false, after},
	}
	c := cond(t, "awaits-delegate")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			o := Occurrence{Event: "thread", Awaits: tc.awaits, Thread: tc.thread}
			if holds, in := DelegateDue(o); holds != tc.want || in != tc.in {
				t.Errorf("DelegateDue = %v, %v; want %v, %v", holds, in, tc.want, tc.in)
			}
			if holds, implemented := c.Matches(o); !implemented || holds != tc.want {
				t.Errorf("Matches = %v, %v; want %v, true", holds, implemented, tc.want)
			}
			entry := Trigger{Kind: TriggerEvent, Event: "thread", When: "awaits-delegate"}
			if holds, implemented := entry.Holds(o); !implemented || holds != tc.want {
				t.Errorf("%s.Holds = %v, %v; want %v, true", entry, holds, implemented, tc.want)
			}
		})
	}
	// only on a thread event
	for _, o := range []Occurrence{{Event: "thread-opened"}, {Event: "edited"}, {Schedule: "roles.delegate.schedule"}} {
		o.Awaits, o.Thread = "operator", recommended
		if holds, implemented := c.Matches(o); holds || !implemented {
			t.Errorf("awaits-delegate.Matches on event %q, schedule %q = %v, %v; want false, true", o.Event, o.Schedule, holds, implemented)
		}
	}
}

// The condition's line of help names each thing it asks of an overrule, and
// that nothing is decided there.
func TestAwaitsDelegateSaysItsCaseOfAnOverrule(t *testing.T) {
	help := cond(t, "awaits-delegate").Allows
	for _, want := range []string{"decide nothing", "overruled in the last 30 days with no preference", "a struck one included", "not cancelled"} {
		if !strings.Contains(help, want) {
			t.Errorf("the help does not say %q:\n%s", want, help)
		}
	}
	if OverruleWithin != 30*24*time.Hour {
		t.Errorf("OverruleWithin is %v, and the help says 30 days", OverruleWithin)
	}
}

// staleStory is a ready story planned at 09:00, changed by change when it is
// not nil.
func staleStory(change func(*workitem.Item)) *workitem.Item {
	it := &workitem.Item{ID: "S-0001", Type: workitem.Story, Status: workitem.Ready,
		Forecast: &workitem.Forecast{Duration: "2h", Delivery: "2026-10-05T00:00:00Z", By: "planner-S-0001", At: "2026-10-04T09:00:00Z"}}
	if change != nil {
		change(it)
	}
	return it
}

// staleEdit is an edit at 10:00 by by of changed, by a story whose own agent
// is agent-S-0001.
func staleEdit(by string, changed ...string) Edit {
	return Edit{Changed: changed, By: by, At: "2026-10-04T10:00:00Z", Own: "agent-S-0001"}
}

// ADR-0084, ADR-0250 §5: stale-figures names the fields of an edit that
// leave a planned backlog or ready story's figures stale, as the replanner's
// edit trigger does, and none for an edit that does not.
func TestStaleFigures(t *testing.T) {
	value := 1000.0
	cases := []struct {
		name string
		it   *workitem.Item
		e    Edit
		want []string
	}{
		{"goal", staleStory(nil), staleEdit("alex", "goal"), []string{"goal"}},
		{"criteria", staleStory(nil), staleEdit("alex", "criteria"), []string{"criteria"}},
		{"touches", staleStory(nil), staleEdit("alex", "touches"), []string{"touches"}},
		{"several, in their order", staleStory(nil), staleEdit("alex", "touches", "goal", "notes"), []string{"goal", "touches"}},
		{"no one named", staleStory(nil), staleEdit("", "goal"), []string{"goal"}},
		{"in backlog", staleStory(func(it *workitem.Item) { it.Status = workitem.Backlog }), staleEdit("alex", "goal"), []string{"goal"}},
		{"a value older than the edit, no forecast", staleStory(func(it *workitem.Item) {
			it.Forecast, it.CostOfDelay = nil, &workitem.CostOfDelay{Value: &value, By: "alex", At: "2026-10-04T09:00:00Z"}
		}), staleEdit("alex", "criteria"), []string{"criteria"}},
		{"inputs changed after the value", staleStory(func(it *workitem.Item) {
			it.CostOfDelay = &workitem.CostOfDelay{Inputs: &workitem.CostInputs{RevenuePerWeek: &value, By: "alex", At: "2026-10-04T10:00:00Z"}, Value: &value, By: "planner-S-0001", At: "2026-10-04T09:00:00Z"}
		}), staleEdit("alex", "cost_of_delay"), []string{"cost_of_delay"}},
		{"a value written alone", staleStory(func(it *workitem.Item) {
			it.CostOfDelay = &workitem.CostOfDelay{Inputs: &workitem.CostInputs{RevenuePerWeek: &value, By: "alex", At: "2026-10-04T08:00:00Z"}, Value: &value, By: "alex", At: "2026-10-04T10:00:00Z"}
		}), staleEdit("alex", "cost_of_delay"), nil},
		{"a field outside the three", staleStory(nil), staleEdit("alex", "title", "notes", "body", "forecast"), nil},
		{"a planner's edit", staleStory(nil), staleEdit("planner-S-0001", "goal"), nil},
		{"another story's planner's edit", staleStory(nil), staleEdit("planner-S-0002", "goal"), nil},
		{"the story's own agent's edit", staleStory(nil), staleEdit("agent-S-0001", "touches"), nil},
		{"another story's agent's edit", staleStory(nil), staleEdit("agent-S-0002", "touches"), []string{"touches"}},
		{"no own agent named", staleStory(nil), Edit{Changed: []string{"touches"}, By: "agent-S-0001", At: "2026-10-04T10:00:00Z"}, []string{"touches"}},
		{"never planned", staleStory(func(it *workitem.Item) { it.Forecast = nil }), staleEdit("alex", "goal"), nil},
		{"never planned, inputs only", staleStory(func(it *workitem.Item) {
			it.Forecast, it.CostOfDelay = nil, &workitem.CostOfDelay{Inputs: &workitem.CostInputs{RevenuePerWeek: &value, By: "alex", At: "2026-10-04T10:00:00Z"}}
		}), staleEdit("alex", "cost_of_delay"), nil},
		{"a fresh forecast", staleStory(func(it *workitem.Item) { it.Forecast.At = "2026-10-04T11:00:00Z" }), staleEdit("alex", "goal"), nil},
		{"a forecast in the edit's second", staleStory(func(it *workitem.Item) { it.Forecast.At = "2026-10-04T10:00:00Z" }), staleEdit("alex", "goal"), nil},
		{"a forecast with no stamp", staleStory(func(it *workitem.Item) { it.Forecast.At = "" }), staleEdit("alex", "goal"), nil},
		{"an edit with no stamp", staleStory(nil), Edit{Changed: []string{"goal"}, By: "alex"}, nil},
		{"in progress", staleStory(func(it *workitem.Item) { it.Status = workitem.InProgress }), staleEdit("alex", "goal"), nil},
		{"archived", staleStory(func(it *workitem.Item) { it.Archived = true }), staleEdit("alex", "goal"), nil},
		{"a task", staleStory(func(it *workitem.Item) { it.Type = workitem.Task }), staleEdit("alex", "touches"), nil},
		{"an item not there", nil, staleEdit("alex", "goal"), nil},
	}
	stale := cond(t, "stale-figures")
	for _, c := range cases {
		if got := StaleFigures(c.it, c.e); !slices.Equal(got, c.want) {
			t.Errorf("%s: StaleFigures = %q, want %q", c.name, got, c.want)
		}
		holds, implemented := stale.Matches(Occurrence{Event: "edited", Item: c.it, Edit: c.e})
		if !implemented || holds != (len(c.want) > 0) {
			t.Errorf("%s: stale-figures.Matches = %v, %v; want %v, true", c.name, holds, implemented, len(c.want) > 0)
		}
	}
	// only on an edit
	if holds, _ := stale.Matches(Occurrence{Event: "moved", Item: staleStory(nil), Edit: staleEdit("alex", "goal")}); holds {
		t.Error("stale-figures holds on a move")
	}
}

// ADR-0084, ADR-0250 §5: replan-agent holds on an acceptance, a
// cancellation, or a reorder while planning.replan is agent, and gives each
// story whose delivery moved, once, rather than the event's item.
func TestReplanAgent(t *testing.T) {
	c := cond(t, "replan-agent")
	for _, event := range []string{"accepted", "cancelled", "reordered"} {
		for replan, want := range map[string]bool{"agent": true, "deterministic": false, "never": false, "": false} {
			if holds, implemented := c.Matches(Occurrence{Event: event, Replan: replan}); !implemented || holds != want {
				t.Errorf("replan-agent.Matches(%s, replan %q) = %v, %v; want %v, true", event, replan, holds, implemented, want)
			}
		}
	}
	for _, event := range []string{"moved", "edited", "ready", ""} {
		if holds, _ := c.Matches(Occurrence{Event: event, Replan: "agent"}); holds {
			t.Errorf("replan-agent holds on %q", event)
		}
	}
	moved := []string{"S-0003", "S-0002", "S-0003"}
	if got := ReplanAgent("agent", moved); !slices.Equal(got, []string{"S-0003", "S-0002"}) {
		t.Errorf("ReplanAgent(agent) = %v, want the stories moved in their order, once each", got)
	}
	if got := ReplanAgent("agent", nil); len(got) != 0 {
		t.Errorf("ReplanAgent(agent) with nothing moved = %v, want none", got)
	}
	for _, replan := range []string{"deterministic", "never", ""} {
		if got := ReplanAgent(replan, moved); len(got) != 0 {
			t.Errorf("ReplanAgent(%q) = %v, want none", replan, got)
		}
	}
}

// ADR-0250 §5: each-ready-story holds on a schedule and gives the ready
// stories in pull order, once each, and none when the ready column is empty.
func TestEachReadyStory(t *testing.T) {
	c := cond(t, "each-ready-story")
	if holds, implemented := c.Matches(Occurrence{Schedule: "planning.schedule"}); !holds || !implemented {
		t.Errorf("each-ready-story.Matches(schedule) = %v, %v; want true, true", holds, implemented)
	}
	for _, o := range []Occurrence{{}, {Event: "edited"}, {Event: "moved", Schedule: "planning.schedule"}} {
		if holds, implemented := c.Matches(o); holds || !implemented {
			t.Errorf("each-ready-story.Matches(%+v) = %v, %v; want false, true", o, holds, implemented)
		}
	}
	// a condition on events holds on no schedule
	if holds, _ := (Trigger{Kind: TriggerEvent, Event: "moved", When: CondTo, To: "review"}).Holds(Occurrence{Schedule: "planning.schedule", To: "review"}); holds {
		t.Error("{to: review} holds on a schedule")
	}
	story := func(id, status string) *workitem.Item {
		return &workitem.Item{ID: id, Type: workitem.Story, Status: status}
	}
	archived := story("S-0006", workitem.Ready)
	archived.Archived = true
	items := []*workitem.Item{
		story("S-0001", workitem.Ready), story("S-0002", workitem.Ready), story("S-0003", workitem.Backlog),
		story("S-0004", workitem.InProgress), story("S-0005", workitem.Ready), archived,
		{ID: "T-0001", Type: workitem.Task, Status: workitem.Ready},
	}
	order := []string{"S-0002", "S-0003", "S-0001", "S-0002"}
	if got := EachReadyStory(order, items); !slices.Equal(got, []string{"S-0002", "S-0001", "S-0005"}) {
		t.Errorf("EachReadyStory = %v, want the ready stories in pull order, then those it does not name", got)
	}
	if got := EachReadyStory(order, []*workitem.Item{story("S-0003", workitem.Backlog), story("S-0004", workitem.Review)}); len(got) != 0 {
		t.Errorf("EachReadyStory on an empty ready column = %v, want none", got)
	}
	if got := EachReadyStory(nil, nil); len(got) != 0 {
		t.Errorf("EachReadyStory with no items = %v, want none", got)
	}
}

func TestGrantsPlain(t *testing.T) {
	cases := []struct {
		call, perm string
		want       bool
	}{
		{"thread_open", "", true},
		{"thread_reply", "", true},
		{"item_edit", "", false},
		{"item_edit", FinalizeDrafts, false},
		{"item_new", FinalizeDrafts, true},
		{"item_new", "", false},
		{"queue_add", AcceptReviews, true},
		{"queue_add", Publish, false},
		{"resolve", AcceptReviews, true},
		{"resolve", Publish, false},
		{"flai queue add", AcceptReviews, false},
		{"release_publish", Publish, true},
		{"flai subproject set", EditSubprojects, true},
		{"flai doc save", EditDocuments, false},
		{"flai adr new", "", false},
	}
	for _, tc := range cases {
		if got := GrantsPlain(tc.call, tc.perm); got != tc.want {
			t.Errorf("GrantsPlain(%q, %q) = %v, want %v", tc.call, tc.perm, got, tc.want)
		}
	}
}

func TestForbids(t *testing.T) {
	cases := []struct {
		call, when string
		worksStory bool
		want       string // the forbidden call reached, empty for none
	}{
		{"flai push", "", false, "flai push"},
		{"flai release", "", false, "flai release"},
		{"flai queue *", "", false, "flai queue remove"},
		{"flai queue", "", false, ""},
		{"flai accept", "", false, "flai accept"},
		{"flai accept", "accept-as-self", false, ""},
		{"flai order", "by-policy", false, ""},
		{"item_move", "to-ready", false, ""},
		{"item_move", CondTo, false, ""},
		{"flai move", CondTo, false, ""},
		{"item_move", "", false, "item_move"},
		{"story_start", "", false, "story_start"},
		{"story_start", "", true, ""},
		{"flai stream *", "", false, "flai stream answer"},
		{"flai stream *", "", true, ""},
		{"flai move", "accept-as-self", false, ""},
		{"thread_open", "", false, ""},
		{"thread_decide", "", true, "thread_decide"},
		{"flai thread decide", "", false, "flai thread decide"},
		{"flai thread confirm", "", true, "flai thread confirm"},
		{"flai thread overrule", "", true, "flai thread overrule"},
		{"flai preference add", "", true, "flai preference add"},
		{"flai preference strike", "", true, "flai preference strike"},
		{"flai preference *", "", false, "flai preference add"},
		{"flai preference list", "", false, ""},
	}
	for _, tc := range cases {
		f, ok := Forbids(tc.call, tc.when, Role{Name: "reviewer", WorksStory: tc.worksStory})
		if got := map[bool]string{true: f.Call}[ok]; got != tc.want {
			t.Errorf("Forbids(%q, %q, %v) = %q, want %q", tc.call, tc.when, tc.worksStory, got, tc.want)
		}
	}
	// ADR-0433: a decision is the delegate's alone, and its own file reaches a
	// confirmation and an overrule no more than another's, and adds a
	// preference and strikes none
	for call, want := range map[string]string{"thread_decide": "", "flai thread decide": "", "flai thread confirm": "flai thread confirm", "flai thread overrule": "flai thread overrule", "flai thread *": "flai thread confirm",
		"flai preference add": "", "flai preference strike": "flai preference strike", "flai preference *": "flai preference strike"} {
		if f, _ := Forbids(call, "", Role{Name: Delegate}); f.Call != want {
			t.Errorf("the delegate's file naming %s reaches %q, want %q", call, f.Call, want)
		}
	}
}

// ADR-0304 §3: a trigger entry holds on an occurrence of its event, or its
// schedule, whose condition holds; {to: <state>} on a move into that state,
// whatever its kind, and on nothing else.
func TestTriggerHolds(t *testing.T) {
	moved := func(when, to string) Trigger { return Trigger{Kind: TriggerEvent, Event: "moved", When: when, To: to} }
	cases := []struct {
		name string
		t    Trigger
		o    Occurrence
		want bool
	}{
		{"a move into a state of the project's own", moved(CondTo, "verifying"), Occurrence{Event: "moved", To: "verifying"}, true},
		{"a move into another state", moved(CondTo, "review"), Occurrence{Event: "moved", To: "verifying"}, false},
		{"a move into review", moved(CondTo, "review"), Occurrence{Event: "moved", To: "review"}, true},
		{"a move into backlog", moved(CondTo, "backlog"), Occurrence{Event: "moved", To: "backlog"}, true},
		{"a move into an accepted state", moved(CondTo, "done"), Occurrence{Event: "moved", To: "done"}, true},
		{"another event into the state", moved(CondTo, "verifying"), Occurrence{Event: "edited", To: "verifying"}, false},
		{"a cancellation into backlog", moved(CondTo, "backlog"), Occurrence{Event: "cancelled", To: "backlog"}, false},
		{"a move with no condition", moved("", ""), Occurrence{Event: "moved", To: "done"}, true},
		{"another event with no condition", moved("", ""), Occurrence{Event: "edited"}, false},
		{"another condition that holds", Trigger{Kind: TriggerEvent, Event: "edited", When: "draft-changed"}, Occurrence{Event: "edited", Draft: true}, true},
		{"another condition that does not", Trigger{Kind: TriggerEvent, Event: "edited", When: "draft-changed"}, Occurrence{Event: "edited"}, false},
		{"passed-in-review on a passed job in review", Trigger{Kind: TriggerEvent, Event: "verified", When: "passed-in-review"}, Occurrence{Event: "verified", Verdict: "passed", InReview: true}, true},
		{"passed-in-review on a verdict from the record", Trigger{Kind: TriggerEvent, Event: "verified", When: "passed-in-review"}, Occurrence{Event: "verified", Verdict: "passed", Recorded: true, InReview: true}, false},
		{"passed-in-review on a story in progress", Trigger{Kind: TriggerEvent, Event: "verified", When: "passed-in-review"}, Occurrence{Event: "verified", Verdict: "passed"}, false},
		{"its schedule", Trigger{Kind: TriggerSchedule, Schedule: "planning.schedule", When: CondEachReadyStory}, Occurrence{Schedule: "planning.schedule"}, true},
		{"another schedule", Trigger{Kind: TriggerSchedule, Schedule: "planning.schedule", When: CondEachReadyStory}, Occurrence{Schedule: "digest.schedule"}, false},
		{"asked", Trigger{Kind: TriggerAsked}, Occurrence{Event: "moved", To: "review"}, false},
	}
	for _, tc := range cases {
		holds, implemented := tc.t.Holds(tc.o)
		if !implemented || holds != tc.want {
			t.Errorf("%s: %s.Holds(%+v) = %v, %v; want %v, true", tc.name, tc.t, tc.o, holds, implemented, tc.want)
		}
	}
	for _, when := range []string{"to-review", "draft-only", "anything-goes"} {
		if holds, implemented := moved(when, "").Holds(Occurrence{Event: "moved", To: "review"}); holds || implemented {
			t.Errorf("%s.Holds = %v, %v; want no match implemented", when, holds, implemented)
		}
	}
}
