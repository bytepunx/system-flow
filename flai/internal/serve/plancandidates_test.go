//go:build !windows

package serve

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/harness"
	"github.com/bytepunx/system-flow/flai/internal/itemedit"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// bothPermitted is the orchestration block that has flai serve plan the
// backlog's epics and stories.
const bothPermitted = "    plan_backlog_epics: true\n    plan_backlog_stories: true\n"

// backlogLab is a replanLab with plan and orchestrate on and the
// orchestrator's permissions as given, its clock a minute on, past the quiet
// an item is left for after an edit.
func backlogLab(t *testing.T, permissions string) *replanLab {
	t.Helper()
	lab := newReplanLab(t, "")
	m := "version: 1\nname: t\nkey: t\nlayout:\n  design: design\n  docs: docs\n  wip: wip\n"
	if permissions != "" {
		m += "orchestration:\n  permissions:\n" + permissions
	}
	if err := os.WriteFile(filepath.Join(lab.root, "system-flow.yaml"), []byte(m), 0o644); err != nil {
		t.Fatal(err)
	}
	lab.cfg.Orchestrate = true
	lab.clock = lab.clock.Add(time.Minute)
	return lab
}

// emptyEpic makes an epic with no story.
func (lab *replanLab) emptyEpic(title string) string {
	lab.t.Helper()
	it, err := lab.repo.Create(workitem.NewOptions{Type: workitem.Epic, Title: title, Owner: "alex", Now: lab.now})
	if err != nil {
		lab.t.Fatal(err)
	}
	return it.ID
}

// planEnds waits for the newest planner run on id to be recorded as ended.
func (lab *replanLab) planEnds(id string) *AgentRun {
	lab.t.Helper()
	waitFor(lab.t, "the planner on "+id+" ended", func() bool { r := lab.planRun(id); return r != nil && r.Ended != "" })
	return lab.planRun(id)
}

// queuedItems are the items in the replanner's queue, in its order.
func (lab *replanLab) queuedItems() []string {
	var out []string
	for _, q := range lab.r.queue {
		out = append(out, q.item)
	}
	return out
}

// S-0940: with the orchestrator's permissions on, a look starts the planner
// for an epic and a story that lie unplanned in the backlog, though no event
// names them, one at a time, the epic first; neither is planned again while
// nothing of it changes, and a story changed since is.
func TestTheBacklogsUnplannedItemsArePlanned(t *testing.T) {
	lab := backlogLab(t, bothPermitted)
	ctx := context.Background()
	lab.hold()
	story := lab.backlog("Unplanned", nil)
	epic := lab.emptyEpic("Empty")
	lab.r.look(ctx)
	waitFor(t, "the epic's planner started", func() bool { return lab.planRun(epic) != nil })
	if run := lab.planRun(epic); run.Trigger != TriggerBacklog {
		t.Errorf("run = %+v, want the trigger %s", run, TriggerBacklog)
	}
	lab.r.look(ctx)
	if run := lab.planRun(story); run != nil {
		t.Fatalf("a second planner started while the first ran: %+v", run)
	}
	lab.release(epic)
	lab.planEnds(epic)
	lab.r.look(ctx)
	waitFor(t, "the story's planner started", func() bool { return lab.planRun(story) != nil })
	lab.release(story)
	first := lab.planEnds(story).Session
	onEpic := lab.planRun(epic).Session
	for range 3 {
		lab.clock = lab.clock.Add(2 * time.Hour)
		lab.r.look(ctx)
	}
	if got := lab.planRun(story).Session; got != first || lab.planRun(epic).Session != onEpic || len(lab.r.queue) != 0 {
		t.Fatalf("planned again with nothing changed: queue %v", lab.queuedItems())
	}
	lab.edit(story, "alex", lab.clock, lab.newGoal(story))
	lab.clock = lab.clock.Add(time.Minute)
	lab.r.look(ctx)
	waitFor(t, "the changed story's planner started", func() bool { return lab.planRun(story).Session != first })
}

// S-0940: nothing is planned from the backlog without the host action or the
// permission for the item's type, while the orchestrator is held stopped, or
// before the item has been left unedited for the coalesce time.
func TestTheBacklogIsPlannedOnlyAsPermitted(t *testing.T) {
	epic, story := "epic", "story"
	for _, c := range []struct {
		name, permissions string
		set               func(*replanLab)
		want              []string
	}{
		{"both", bothPermitted, nil, []string{epic, story}},
		{"epics alone", "    plan_backlog_epics: true\n", nil, []string{epic}},
		{"stories alone", "    plan_backlog_stories: true\n", nil, []string{story}},
		{"neither", "", nil, nil},
		{"plan off", bothPermitted, func(lab *replanLab) { lab.cfg.Plan = false }, nil},
		{"orchestrate off", bothPermitted, func(lab *replanLab) { lab.cfg.Orchestrate = false }, nil},
		{"orchestrator held", bothPermitted, func(lab *replanLab) {
			lab.l.dir.updateAgent(lab.root, func(s *AgentState) { s.Orchestrator = &AgentRun{Agent: "orchestrator", Held: true} })
		}, nil},
		{"just written", bothPermitted, func(lab *replanLab) { lab.clock = lab.now.Add(time.Second) }, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			lab := backlogLab(t, c.permissions)
			id := map[string]string{story: lab.backlog("Unplanned", nil), epic: lab.emptyEpic("Empty")}
			// held, so that the queue keeps what the look put in it
			lab.budgetHeldOn(harness.Command, anHour())
			if c.set != nil {
				c.set(lab)
			}
			lab.r.look(context.Background())
			var want []string
			for _, w := range c.want {
				want = append(want, id[w])
			}
			if got := lab.queuedItems(); !slices.Equal(got, want) {
				t.Errorf("queued %v, want %v\n%s", got, want, lab.logText())
			}
		})
	}
}

// S-0940: what the backlog queued is judged again at each look, so that an
// item that has its plan before its turn comes is not planned; what something
// else queued stays.
func TestTheBacklogsQueueIsMadeAgainAtEachLook(t *testing.T) {
	lab := backlogLab(t, bothPermitted)
	ctx := context.Background()
	lab.budgetHeldOn(harness.Command, anHour())
	a, b := lab.backlog("First", nil), lab.backlog("Second", nil)
	lab.r.look(ctx)
	if got := lab.queuedItems(); !slices.Equal(got, []string{a, b}) {
		t.Fatalf("queued %v, want %v", got, []string{a, b})
	}
	lab.r.queue = enqueue(lab.r.queue, b, "reordered")
	for _, id := range []string{a, b} { // both moved on
		if _, err := lab.repo.Transition(lab.item(id), workitem.Ready, "alex", "", lab.clock); err != nil {
			t.Fatal(err)
		}
	}
	lab.r.look(ctx)
	if len(lab.r.queue) != 1 || lab.r.queue[0].item != b || !slices.Equal(lab.r.queue[0].triggers, []string{"reordered"}) {
		t.Errorf("queue = %+v, want %s alone, reordered", lab.r.queue, b)
	}
}

// S-0940: a planner that failed is started again an hour after, not at every
// look, though nothing of its item changed.
func TestABacklogPlannerThatFailedIsTriedAgainLater(t *testing.T) {
	lab := backlogLab(t, bothPermitted)
	ctx := context.Background()
	story := lab.backlog("Fails", nil)
	if err := os.WriteFile(filepath.Join(lab.outDir, "exit-"+story), []byte("3"), 0o644); err != nil {
		t.Fatal(err)
	}
	lab.r.look(ctx)
	first := lab.planEnds(story)
	if first.Outcome != OutcomeFailed {
		t.Fatalf("run = %+v, want it failed", first)
	}
	lab.clock = lab.clock.Add(30 * time.Minute)
	lab.r.look(ctx)
	if run := lab.planRun(story); run.Session != first.Session {
		t.Fatalf("started again within the hour: %+v", run)
	}
	lab.clock = lab.clock.Add(time.Hour)
	lab.r.look(ctx)
	waitFor(t, "the planner started again", func() bool { return lab.planRun(story).Session != first.Session })
	lab.planEnds(story)
}

// S-0940: a story under an epic whose planner waits on the operator is not
// planned on its own, and neither is an item planned before that the operator
// wrote on since, which the orchestrator judges (ADR-0222).
func TestTheBacklogLeavesWhatWaitsOnTheOperatorAndTheOrchestrator(t *testing.T) {
	lab := backlogLab(t, bothPermitted)
	ctx := context.Background()
	lab.backlog("Under an asking epic", nil)
	by := "planner-" + lab.epic.ID
	th, err := threads.New(lab.repo, threads.NewOptions{Title: "Which outcome?", On: lab.epic.ID, Author: by, Text: "Say which.", Now: lab.now})
	if err != nil {
		t.Fatal(err)
	}
	lab.l.dir.updateAgent(lab.root, func(s *AgentState) {
		s.Plans = map[string]*AgentRun{lab.epic.ID: {Item: lab.epic.ID, Agent: by, Started: lab.now.UTC().Format(time.RFC3339), Ended: lab.now.UTC().Format(time.RFC3339), Outcome: OutcomeAsked, Thread: th.ID}}
	})
	lab.budgetHeldOn(harness.Command, anHour())
	lab.r.look(ctx)
	if got := lab.queuedItems(); len(got) != 0 {
		t.Errorf("queued %v while the epic's planner waits on the operator", got)
	}

	again := workitem.PlanCandidates{Candidates: []workitem.PlanCandidate{{ID: lab.epic.ID, Type: workitem.Epic, Thread: th.ID}}}
	repo, err := workitem.Open(lab.root)
	if err != nil {
		t.Fatal(err)
	}
	if got := unplanned(repo, again, lab.byID(), AgentState{}, repo.Manifest.Orchestration.Permissions, 0, lab.clock); len(got) != 0 {
		t.Errorf("%v would be planned again with no one judging it", got)
	}
}

// S-0940: a backlog entry refused at every look is logged once, where another
// trigger's is logged each time.
func TestABacklogDropIsLoggedOnce(t *testing.T) {
	lab := backlogLab(t, bothPermitted)
	for _, c := range []struct {
		trigger string
		want    int
	}{{TriggerBacklog, 1}, {"reordered", 2}} {
		for range 2 {
			lab.r.dropped(queued{item: "S-0001", triggers: []string{c.trigger}}, "why")
		}
		if n := strings.Count(lab.logText(), `trigger=`+c.trigger); n != c.want {
			t.Errorf("%s: logged %d times, want %d", c.trigger, n, c.want)
		}
	}
}

// I-0476: an item whose planner's start is held, for the project's HTTP MCP
// server or for its agent image, is left out of the candidates with what it
// waits for, so that no second planner is asked for it while it waits.
func TestAnItemWhosePlannerStartIsHeldIsLeftOutWithWhatItWaitsFor(t *testing.T) {
	lab := newReplanLab(t, "")
	story := lab.backlog("Its planner waits", nil)
	started := lab.clock.UTC().Format(time.RFC3339)
	for _, c := range []struct {
		name string
		run  *AgentRun
		want string
	}{
		{"server", &AgentRun{Item: story, Agent: "planner-" + story, Started: started, Harness: mcpAskingHarness, MCPHeld: true},
			"its planner's start waits for the project's HTTP MCP server, which its harness reaches flai through"},
		{"image", &AgentRun{Item: story, Agent: "planner-" + story, Started: started, Harness: harness.Container, ImageHeld: true, ImageJob: "j-1"},
			"its planner's start waits for its agent image"},
	} {
		got, err := PlanCandidates(lab.repo, AgentState{Plans: map[string]*AgentRun{story: c.run}}, lab.clock)
		if err != nil {
			t.Fatal(err)
		}
		if i := slices.IndexFunc(got.Candidates, func(p workitem.PlanCandidate) bool { return p.ID == story }); i >= 0 {
			t.Errorf("%s: a story whose planner's start is held is a candidate: %+v", c.name, got.Candidates[i])
		}
		if i := slices.IndexFunc(got.LeftOut, func(p workitem.PlanCandidate) bool { return p.ID == story }); i < 0 || got.LeftOut[i].Reason != c.want {
			t.Errorf("%s: left out %+v, want %s with the reason %q", c.name, got.LeftOut, story, c.want)
		}
	}
	if got, err := PlanCandidates(lab.repo, AgentState{}, lab.clock); err != nil || !slices.ContainsFunc(got.Candidates, func(p workitem.PlanCandidate) bool { return p.ID == story }) {
		t.Errorf("with no planner run the story is not a candidate (%v): %+v", err, got)
	}
}

// S-0940: an item has changed since a run when something other than flai's
// replay of its forecast updated it; for an epic, a story under it counts.
func TestWhatCountsAsAChangeSinceAPlannerRan(t *testing.T) {
	const before, end, after = "2026-12-10T01:00:00Z", "2026-12-10T02:00:00Z", "2026-12-10T03:00:00Z"
	replayed := &workitem.Forecast{Duration: "2h", At: after, By: replanBy}
	for _, c := range []struct {
		name    string
		it      workitem.Item
		ended   string
		notices []itemedit.Notice
		want    bool
	}{
		{"untouched", workitem.Item{Updated: before}, end, nil, false},
		{"updated", workitem.Item{Updated: after}, end, nil, true},
		{"replayed", workitem.Item{Updated: after, Created: before, Forecast: replayed}, end, nil, false},
		{"replayed, noticed as flai's", workitem.Item{ID: "S-0001", Updated: after, Created: before, Forecast: replayed}, end, []itemedit.Notice{{ID: "S-0001", By: replanBy, At: after}}, false},
		{"replayed, edited too", workitem.Item{ID: "S-0001", Updated: after, Created: before, Forecast: replayed}, end, []itemedit.Notice{{ID: "S-0001", By: "alex", At: after}}, true},
		{"replayed, another edited", workitem.Item{ID: "S-0001", Updated: after, Created: before, Forecast: replayed}, end, []itemedit.Notice{{ID: "S-0002", By: "alex", At: after}}, false},
		{"replayed, moved too", workitem.Item{Updated: after, Created: before, Forecast: replayed, Transitions: []workitem.Transition{{To: workitem.Backlog, At: after}}}, end, nil, true},
		{"its end does not read", workitem.Item{Updated: before}, "soon", nil, true},
	} {
		if got := changedSince(&c.it, c.ended, c.notices); got != c.want {
			t.Errorf("%s: changed = %v, want %v", c.name, got, c.want)
		}
	}
	lab := newReplanLab(t, "")
	st := AgentState{Plans: map[string]*AgentRun{"E-0001": {Item: "E-0001", Ended: end, Outcome: OutcomeWorked}}}
	epic := &workitem.Item{ID: "E-0001", Type: workitem.Epic, Updated: before}
	for updated, want := range map[string]bool{before: true, after: false} {
		items := []*workitem.Item{epic, {ID: "S-0001", Type: workitem.Story, Parent: "E-0001", Updated: updated}}
		if _, held := planHeld(lab.repo, items, st, nil, lab.clock)["E-0001"]; held != want {
			t.Errorf("story updated %s: the epic held = %v, want %v", updated, held, want)
		}
	}
}
