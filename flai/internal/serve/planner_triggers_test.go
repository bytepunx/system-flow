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
	"github.com/bytepunx/system-flow/flai/internal/inbox"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workflow"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// The planner starts on the trigger entries its role file names, judged as
// the defined roles' are, through the replanner's queue (ADR-0250 §4).

// plannerTriggers writes the project's planner role file: the template's,
// with its trigger list given as entries, one a line.
func (lab *replanLab) plannerTriggers(entries ...string) {
	lab.t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "..", "template", "root", "design", "workflows", "roles", "planner.md"))
	if err != nil {
		lab.t.Fatal(err)
	}
	s := string(data)
	start, end := strings.Index(s, "\ntrigger:\n"), strings.Index(s, "\nitem:")
	if start < 0 || end < start {
		lab.t.Fatalf("the template's planner.md has no trigger list before item:\n%s", s)
	}
	s = s[:start] + "\ntrigger:\n  - " + strings.Join(entries, "\n  - ") + s[end:]
	dir := filepath.Join(lab.root, "design", "workflows", "roles")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		lab.t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "planner.md"), []byte(s), 0o644); err != nil {
		lab.t.Fatal(err)
	}
}

// queued is the queue as items and their triggers, "S-0001: a; b".
func (lab *replanLab) queued() []string {
	var out []string
	for _, q := range lab.r.queue {
		out = append(out, q.item+": "+strings.Join(q.triggers, "; "))
	}
	return out
}

// ADR-0250 §4: an edit starts the planner when the planner's file names
// {event: edited}; with no condition, an edit of a story never planned does
// too, while the planner's own edit does not.
func TestThePlannerStartsOnAnEditItsFileNames(t *testing.T) {
	lab := newReplanLab(t, "")
	lab.plannerTriggers("asked", "{event: edited}")
	ctx := context.Background()
	lab.hold()
	planned, unplanned := lab.ready("Planned"), lab.ready("Unplanned")
	lab.forecast(planned, "2h", "2026-12-01T00:00:00Z")
	lab.r.look(ctx)
	if run := lab.planRun(planned); run != nil || len(lab.r.queue) != 0 {
		t.Fatalf("the planner's own forecast queued the planner: %+v, queue %v", run, lab.queued())
	}
	lab.clock = lab.clock.Add(time.Minute)
	lab.edit(unplanned, "alex", lab.clock, lab.newGoal(unplanned))
	lab.r.look(ctx)
	waitFor(t, "the planner started", func() bool { return lab.planRun(unplanned) != nil })
	if run := lab.planRun(unplanned); run.Trigger != "edited goal by alex" {
		t.Errorf("run = %+v, want started by the edit", run)
	}
	lab.release(unplanned)
}

// ADR-0250 §4: without {event: edited} in the planner's file, an edit that
// stale-figures would have taken starts nothing.
func TestThePlannerIgnoresAnEditItsFileDoesNotName(t *testing.T) {
	lab := newReplanLab(t, "")
	lab.plannerTriggers("asked", "{event: accepted, when: replan-agent}")
	ctx := context.Background()
	id := lab.ready("Planned")
	lab.forecast(id, "2h", "2026-12-01T00:00:00Z")
	lab.r.look(ctx)
	lab.clock = lab.clock.Add(time.Minute)
	lab.edit(id, "alex", lab.clock, lab.newGoal(id))
	lab.r.look(ctx)
	if run := lab.planRun(id); run != nil || len(lab.r.queue) != 0 {
		t.Errorf("an edit the file does not name queued the planner: %+v, queue %v", run, lab.queued())
	}
}

// ADR-0250 §4, §5: under planning.replan: agent, an acceptance queues the
// planner for each story the replay moved when the file names {event:
// accepted, when: replan-agent}; without it the replay still moves the
// forecasts, and no planner is queued.
func TestThePlannerStartsOnAnAcceptanceUnderReplanAgentFromItsFile(t *testing.T) {
	for _, named := range []bool{true, false} {
		t.Run(map[bool]string{true: "named", false: "not named"}[named], func(t *testing.T) {
			lab := newReplanLab(t, "  replan: agent\n")
			entries := []string{"asked", "{event: cancelled, when: replan-agent}"}
			if named {
				entries = append(entries, "{event: accepted, when: replan-agent}")
			}
			lab.plannerTriggers(entries...)
			ctx := context.Background()
			lab.hold()
			ahead, later, behind := lab.ready("Ahead"), lab.ready("Later"), lab.ready("Behind")
			stale := "2026-01-01T00:00:00Z"
			lab.forecast(later, "1h", stale)
			lab.forecast(behind, "1h", stale)
			lab.accept(ahead)
			lab.clock = lab.clock.Add(time.Minute)
			lab.r.look(ctx)
			if f := lab.item(later).Forecast; f.Delivery == stale || f.By != "flai" || len(lab.git.commits()) != 1 {
				t.Fatalf("forecast = %+v, commits %v: want it replayed whatever the file names", f, lab.git.commits())
			}
			trigger := "accepted " + ahead
			if !named {
				if run := lab.planRun(later); run != nil || len(lab.r.queue) != 0 {
					t.Fatalf("queued with no entry for it: %+v, queue %v", run, lab.queued())
				}
				return
			}
			waitFor(t, "the planner started", func() bool { return lab.planRun(later) != nil })
			if run := lab.planRun(later); run.Trigger != trigger {
				t.Errorf("run = %+v, want %q", run, trigger)
			}
			if got := lab.queued(); !slices.Equal(got, []string{behind + ": " + trigger}) {
				t.Errorf("queue = %v, want %s left", got, behind)
			}
			lab.release(later)
			lab.release(behind)
		})
	}
}

// ADR-0250 §4: an acceptance under {event: accepted} with no condition
// queues the planner for the story accepted, which the checks then refuse,
// whatever planning.replan says.
func TestAnAcceptanceWithNoConditionQueuesItsStory(t *testing.T) {
	lab := newReplanLab(t, "")
	lab.plannerTriggers("asked", "{event: accepted}")
	ctx := context.Background()
	done := lab.ready("Done")
	lab.accept(done)
	lab.clock = lab.clock.Add(time.Minute)
	lab.r.look(ctx)
	if !strings.Contains(lab.logText(), `msg="queued planner dropped" component=serve project=t item=`+done+` trigger="accepted `+done+`"`) {
		t.Errorf("the accepted story was not queued, and dropped by the checks:\n%s", lab.logText())
	}
}

// ADR-0250 §4, §5: a reorder queues the planner for each story the replay
// moved, under planning.replan: agent, when the file names {event:
// reordered, when: replan-agent}; without it the replay still moves the
// forecasts, and no planner is queued.
func TestThePlannerStartsOnAReorderFromItsFile(t *testing.T) {
	for _, named := range []bool{true, false} {
		t.Run(map[bool]string{true: "named", false: "not named"}[named], func(t *testing.T) {
			lab := newReplanLab(t, "  replan: agent\n")
			entries := []string{"asked", "{event: accepted, when: replan-agent}"}
			if named {
				entries = append(entries, "{event: reordered, when: replan-agent}")
			}
			lab.plannerTriggers(entries...)
			ctx := context.Background()
			lab.limit(1)
			lab.hold()
			first, second := lab.ready("First"), lab.ready("Second")
			lab.forecast(first, "2h", "2026-01-01T00:00:00Z")
			lab.forecast(second, "3h", "2026-01-01T00:00:00Z")
			lab.board(first, second)
			lab.r.look(ctx)
			lab.board(second, first)
			lab.clock = lab.clock.Add(time.Minute)
			lab.r.look(ctx)
			if got := lab.git.commits(); len(got) != 1 || !strings.Contains(strings.Join(got[0], " "), "-m chore: replan forecasts after reordered --") {
				t.Fatalf("commits = %v, want the replay whatever the file names", got)
			}
			if !named {
				if lab.planRun(first) != nil || lab.planRun(second) != nil || len(lab.r.queue) != 0 {
					t.Fatalf("queued with no entry for it: %v", lab.queued())
				}
				return
			}
			waitFor(t, "a planner started", func() bool { return lab.planRun(first) != nil || lab.planRun(second) != nil })
			started := 0
			for _, id := range []string{first, second} {
				if run := lab.planRun(id); run != nil {
					started++
					if run.Trigger != triggerReordered {
						t.Errorf("%s run = %+v, want started by reordered", id, run)
					}
				}
			}
			for _, q := range lab.r.queue {
				if !slices.Equal(q.triggers, []string{triggerReordered}) {
					t.Errorf("queued %+v, want reordered alone", q)
				}
			}
			if started != 1 {
				t.Errorf("%d planners started, want one at a time", started)
			}
			if lab.item(first).Forecast.By != "flai" {
				t.Errorf("%s was not moved by the replay: %+v", first, lab.item(first).Forecast)
			}
			lab.release(first)
			lab.release(second)
		})
	}
}

// ADR-0250 §4: the planner's schedule entry queues every ready story when
// its setting comes round; a project's file whose trigger list drops it
// queues nothing then.
func TestThePlannerFollowsTheScheduleItsFileNames(t *testing.T) {
	for _, named := range []bool{true, false} {
		t.Run(map[bool]string{true: "named", false: "dropped"}[named], func(t *testing.T) {
			lab := newReplanLab(t, "  schedule: daily\n")
			entries := []string{"asked", "{event: edited, when: stale-figures}", "{event: accepted, when: replan-agent}", "{event: cancelled, when: replan-agent}", "{event: reordered, when: replan-agent}"}
			if named {
				entries = append(entries, "{schedule: planning.schedule, when: each-ready-story}")
			}
			lab.plannerTriggers(entries...)
			ctx := context.Background()
			lab.hold()
			first, second := lab.ready("First"), lab.ready("Second")
			lab.backlog("Waiting", nil)
			lab.r.look(ctx)
			if len(lab.r.queue) != 0 || lab.planRun(first) != nil {
				t.Fatalf("queued before the schedule came round: %v", lab.queued())
			}
			lab.clock = lab.clock.Add(72 * time.Hour)
			lab.r.look(ctx)
			if !named {
				if lab.planRun(first) != nil || lab.planRun(second) != nil || len(lab.r.queue) != 0 {
					t.Fatalf("a file without the schedule entry queued on it: %v", lab.queued())
				}
				return
			}
			waitFor(t, "the first planner started", func() bool { return lab.planRun(first) != nil })
			if run := lab.planRun(first); run.Trigger != "schedule daily" {
				t.Errorf("run = %+v", run)
			}
			if got := lab.queued(); !slices.Equal(got, []string{second + ": schedule daily"}) {
				t.Errorf("queue = %v, want %s alone left", got, second)
			}
			lab.release(first)
			lab.release(second)
		})
	}
}

// A reply on a planner's thread starts the planner on its item (ADR-0407 §3).

// planReplyLab is a replanLab whose planner runs through Claude Code with
// the stub as its program, so that what the stub is given is its prompt, and
// whose planner holds until released. planningYAML adds to the planning
// block, which names the harness. Its threads are written an hour before the
// lab's clock, and so before any run it starts, which records real times.
func planReplyLab(t *testing.T, planningYAML string) (*replanLab, time.Time) {
	t.Helper()
	lab := newReplanLab(t, "  agent:\n    harness: claude-code\n"+planningYAML)
	lab.cfg.Harnesses = map[string]harness.Host{harness.ClaudeCode: {Program: lab.cfg.Command[0]}}
	lab.cfg.Command = nil
	lab.hold()
	return lab, lab.clock.Add(-time.Hour)
}

// planReplyAsked has planner-<item> open a thread on item at at, and records
// its run as ended asking a second later.
func (lab *replanLab) planReplyAsked(item, title string, at time.Time) string {
	lab.t.Helper()
	by := workitem.ActivityPlanner + "-" + item
	th, err := threads.New(lab.repo, threads.NewOptions{Title: title, On: item, Author: by, Text: "Which cost of delay should it carry?", Now: at})
	if err != nil {
		lab.t.Fatal(err)
	}
	lab.l.dir.updateAgent(lab.root, func(s *AgentState) {
		if s.Plans == nil {
			s.Plans = map[string]*AgentRun{}
		}
		s.Plans[item] = &AgentRun{Item: item, Agent: by, Session: "asked-" + item, Started: at.UTC().Format(time.RFC3339), Ended: at.Add(time.Second).UTC().Format(time.RFC3339), Outcome: OutcomeAsked, Thread: th.ID}
	})
	return th.ID
}

// planReplyBy writes author's reply on thread at at.
func (lab *replanLab) planReplyBy(thread, author string, at time.Time) {
	lab.t.Helper()
	if _, err := threads.Reply(lab.repo, thread, author, "High: two weeks late costs the launch.", at); err != nil {
		lab.t.Fatal(err)
	}
}

// planReplyLook looks at at, the lab's clock then.
func (lab *replanLab) planReplyLook(at time.Time) {
	lab.clock = at
	lab.r.look(context.Background())
}

// planReplySession is the session of item's newest planner run, "" for none.
func (lab *replanLab) planReplySession(item string) string {
	if run := lab.planRun(item); run != nil {
		return run.Session
	}
	return ""
}

// ADR-0407 §3: the operator's answer on a planner's cost of delay thread on
// an epic starts the planner on that epic once orchestration.coalesce has
// passed, with the thread as its trigger, named in its prompt, its started
// event, and its activity entry; the run is the reply's record, so the reply
// starts no second run, and a reply before the window ends starts none yet.
func TestAReplyOnAPlannersThreadStartsThePlannerOnItsItem(t *testing.T) {
	lab, base := planReplyLab(t, "")
	epic := lab.epic.ID
	th := lab.planReplyAsked(epic, "Cost of delay of "+epic, base.Add(-2*time.Hour))
	lab.planReplyBy(th, "alex", base)
	lab.planReplyLook(base.Add(10 * time.Second))
	if got := lab.planReplySession(epic); got != "asked-"+epic || len(lab.r.queue) != 0 {
		t.Fatalf("started within orchestration.coalesce: session %q, queue %v", got, lab.queued())
	}
	stream := strings.Join([]string{streamCall("s", "m1", runStart, 999), streamFinal("Set the cost of delay of "+epic+".", 2000, 0.25)}, "\n") + "\n"
	if err := os.WriteFile(filepath.Join(lab.outDir, "stream-"+epic), []byte(stream), 0o644); err != nil {
		t.Fatal(err)
	}
	lab.planReplyLook(base.Add(time.Minute))
	waitFor(t, "the planner started", func() bool { return lab.planReplySession(epic) != "asked-"+epic })
	trigger := "reply " + th
	if run := lab.planRun(epic); run.Trigger != trigger || run.Agent != "planner-"+epic {
		t.Errorf("run = %+v, want the trigger %q", run, trigger)
	}
	if given := lab.given(epic); !strings.Contains(given, "to plan "+epic+" again: it was planned before, and "+th+" has had a reply since") {
		t.Errorf("the planner was not told the thread:\n%s", given)
	}
	events := inbox.AgentEventsOf(lab.repo, epic, time.Time{})
	if len(events) == 0 || events[0].To != inbox.AgentStarted || events[0].Fields[inbox.FieldWhy] != "its planner's thread "+th+" had a reply since it was last planned" {
		t.Errorf("the started event: %+v", events)
	}
	session := lab.planReplySession(epic)
	lab.planReplyLook(base.Add(2 * time.Minute))
	if got := lab.planReplySession(epic); got != session || len(lab.r.queue) != 0 {
		t.Fatalf("queued again while its run is under way: session %q, queue %v", got, lab.queued())
	}
	lab.release(epic)
	lab.planEnds(epic)
	waitFor(t, "its activity logged", func() bool {
		doc, err := lab.repo.Activity(workitem.ActivityPlanner)
		return err == nil && len(doc.Entries) == 1
	})
	doc, _ := lab.repo.Activity(workitem.ActivityPlanner)
	if data, _ := os.ReadFile(doc.Path); !strings.Contains(string(data), "\n- Trigger: "+trigger+"\n") {
		t.Errorf("the entry does not name the reply:\n%s", data)
	}
	lab.planReplyLook(base.Add(time.Hour))
	if got := lab.planReplySession(epic); got != session || len(lab.r.queue) != 0 {
		t.Errorf("the reply started a second run: session %q, queue %v", got, lab.queued())
	}
}

// ADR-0407 §2, §3: an orchestrator's recommendation awaiting the operator
// starts no planner, and flai serve's confirmation of it after confirm_after
// does, as the operator's would.
func TestFlaiServesConfirmationOnAPlannersThreadStartsThePlanner(t *testing.T) {
	lab, base := planReplyLab(t, "")
	epic := lab.epic.ID
	th := lab.planReplyAsked(epic, "Plan of "+epic, base.Add(-3*time.Hour))
	if _, err := threads.ReplyWith(lab.repo, th, "orchestrator", "Accept the plan as proposed.", base.Add(-90*time.Minute), threads.Marks{Recommendation: true}); err != nil {
		t.Fatal(err)
	}
	lab.planReplyLook(base.Add(-time.Minute))
	if got := lab.planReplySession(epic); got != "asked-"+epic || len(lab.r.queue) != 0 {
		t.Fatalf("a pending recommendation started the planner: session %q, queue %v", got, lab.queued())
	}
	if _, err := threads.ConfirmByTimeout(lab.repo, th, time.Hour, base); err != nil {
		t.Fatal(err)
	}
	lab.planReplyLook(base.Add(time.Minute))
	waitFor(t, "the planner started", func() bool { return lab.planReplySession(epic) != "asked-"+epic })
	if run := lab.planRun(epic); run.Trigger != "reply "+th {
		t.Errorf("run = %+v, want started by the confirmation", run)
	}
	lab.release(epic)
	lab.planEnds(epic)
}

// ADR-0407 §2: the planner's own entry is no reply: its opening question,
// and its entry after the operator's, start nothing.
func TestAPlannersOwnEntryStartsNothing(t *testing.T) {
	lab, base := planReplyLab(t, "")
	epic := lab.epic.ID
	th := lab.planReplyAsked(epic, "Cost of delay of "+epic, base.Add(-2*time.Hour))
	lab.planReplyLook(base.Add(-time.Hour))
	lab.planReplyBy(th, "alex", base.Add(-30*time.Minute))
	lab.planReplyBy(th, "planner-"+epic, base.Add(-29*time.Minute))
	lab.planReplyLook(base.Add(time.Minute))
	if got := lab.planReplySession(epic); got != "asked-"+epic || len(lab.r.queue) != 0 {
		t.Errorf("the planner's own entry started it: session %q, queue %v", got, lab.queued())
	}
}

// ADR-0407 §3: a planner run under way on the item, or on its epic for a
// story, is not started again for a reply; once the epic's run has ended, a
// reply written while it ran, which it never looked for, starts the planner
// on it once more (ADR-0412), and the story's reply starts the story's.
func TestAReplyWhileAPlannerRunsStartsOneRunOnceThatRunEnds(t *testing.T) {
	lab, base := planReplyLab(t, "")
	epic := lab.epic.ID
	story := lab.backlog("Under the epic", nil)
	onEpic := lab.planReplyAsked(epic, "Cost of delay of "+epic, base.Add(-2*time.Hour))
	onStory := lab.planReplyAsked(story, "Touches of "+story, base.Add(-2*time.Hour))
	lab.planReplyBy(onStory, "alex", base)
	if !lab.planHere(epic) {
		t.Fatalf("the operator's planner did not start: %+v", lab.planRun(epic))
	}
	running := lab.planReplySession(epic)
	waitFor(t, "a second after the run's start", func() bool {
		started, err := time.Parse(time.RFC3339, lab.planRun(epic).Started)
		return err == nil && time.Now().Truncate(time.Second).After(started)
	})
	lab.planReplyBy(onEpic, "alex", time.Now())
	lab.planReplyLook(time.Now().Add(time.Minute))
	if lab.planReplySession(epic) != running || lab.planReplySession(story) != "asked-"+story || len(lab.r.queue) != 0 {
		t.Fatalf("started while the epic's planner runs: epic %q, story %q, queue %v", lab.planReplySession(epic), lab.planReplySession(story), lab.queued())
	}
	lab.release(epic)
	lab.planEnds(epic)
	lab.release(story)
	waitFor(t, "both planners started and ended", func() bool { // one at a time
		lab.planReplyLook(time.Now().Add(2 * time.Minute))
		e, s := lab.planRun(epic), lab.planRun(story)
		return e.Session != running && e.Ended != "" && s.Session != "asked-"+story && s.Ended != ""
	})
	if run := lab.planRun(epic); run.Trigger != "reply "+onEpic {
		t.Errorf("epic run = %+v, want the trigger reply %s", run, onEpic)
	}
	if run := lab.planRun(story); run.Trigger != "reply "+onStory {
		t.Errorf("story run = %+v, want the trigger reply %s", run, onStory)
	}
	again := lab.planReplySession(epic)
	lab.planReplyLook(time.Now().Add(time.Hour))
	if got := lab.planReplySession(epic); got != again || len(lab.r.queue) != 0 {
		t.Errorf("the reply started a third run: session %q, queue %v", got, lab.queued())
	}
}

// ADR-0407 §3: two replies on a thread, and replies on two threads of one
// item, within orchestration.coalesce start one run, which names each
// thread in its trigger and the first in its prompt; a reply before the
// window since the newest ends starts nothing yet.
func TestRepliesWithinTheCoalesceWindowStartOneRun(t *testing.T) {
	lab, base := planReplyLab(t, "")
	epic := lab.epic.ID
	first := lab.planReplyAsked(epic, "Cost of delay of "+epic, base.Add(-2*time.Hour))
	second, err := threads.New(lab.repo, threads.NewOptions{Title: "Order of " + epic, On: epic, Author: "planner-" + epic, Text: "Which story first?", Now: base.Add(-2 * time.Hour)})
	if err != nil {
		t.Fatal(err)
	}
	lab.planReplyBy(first, "alex", base)
	lab.planReplyBy(first, "orchestrator", base.Add(10*time.Second))
	lab.planReplyBy(second.ID, "alex", base.Add(15*time.Second))
	lab.planReplyLook(base.Add(35 * time.Second))
	if got := lab.planReplySession(epic); got != "asked-"+epic || len(lab.r.queue) != 0 {
		t.Fatalf("started before the window since the newest reply ended: session %q, queue %v", got, lab.queued())
	}
	lab.planReplyLook(base.Add(time.Minute))
	waitFor(t, "the planner started", func() bool { return lab.planReplySession(epic) != "asked-"+epic })
	want := "reply " + first + "; reply " + second.ID
	if run := lab.planRun(epic); run.Trigger != want {
		t.Errorf("run = %+v, want the trigger %q", run, want)
	}
	if given := lab.given(epic); !strings.Contains(given, "and "+first+" has had a reply since") {
		t.Errorf("the planner was not told the first thread:\n%s", given)
	}
	session := lab.planReplySession(epic)
	lab.release(epic)
	lab.planEnds(epic)
	lab.planReplyLook(base.Add(time.Hour))
	if got := lab.planReplySession(epic); got != session || len(lab.r.queue) != 0 {
		t.Errorf("the replies started a second run: session %q, queue %v", got, lab.queued())
	}
}

// ADR-0407 §3: a thread resolved within orchestration.coalesce of its reply
// starts nothing.
func TestAThreadResolvedWithinTheWindowStartsNothing(t *testing.T) {
	lab, base := planReplyLab(t, "")
	epic := lab.epic.ID
	th := lab.planReplyAsked(epic, "Cost of delay of "+epic, base.Add(-2*time.Hour))
	lab.planReplyBy(th, "alex", base)
	if _, err := threads.Resolve(lab.repo, th, "alex", "settled elsewhere", base.Add(10*time.Second)); err != nil {
		t.Fatal(err)
	}
	lab.planReplyLook(base.Add(time.Minute))
	if got := lab.planReplySession(epic); got != "asked-"+epic || len(lab.r.queue) != 0 {
		t.Errorf("a resolved thread started the planner: session %q, queue %v", got, lab.queued())
	}
}

// ADR-0407 §4: with the plan host action off, or the planner's agent block
// turned off, a reply starts nothing, and why is logged once, not at every
// look.
func TestAReplyStartsNoPlannerWhileItIsTurnedOff(t *testing.T) {
	for _, c := range []struct {
		name, planning, msg string
		off                 func(*replanLab)
	}{
		{"plan action off", "", `msg="planner not started for a reply"`, func(lab *replanLab) { lab.cfg.Plan = false }},
		{"agent block off", "    enabled: false\n", `msg="planner not started for a reply"`, func(*replanLab) {}},
	} {
		t.Run(c.name, func(t *testing.T) {
			lab, base := planReplyLab(t, c.planning)
			c.off(lab)
			epic := lab.epic.ID
			th := lab.planReplyAsked(epic, "Cost of delay of "+epic, base.Add(-2*time.Hour))
			lab.planReplyBy(th, "alex", base)
			lab.planReplyLook(base.Add(time.Minute))
			lab.planReplyLook(base.Add(2 * time.Minute))
			if got := lab.planReplySession(epic); got != "asked-"+epic {
				t.Errorf("started while turned off: %+v", lab.planRun(epic))
			}
			logs := lab.logText()
			if n := strings.Count(logs, c.msg); n != 1 || !strings.Contains(logs, "item="+epic) || !strings.Contains(logs, th) || !strings.Contains(logs, "reason=") {
				t.Errorf("logged %d times, want once with the item, the thread, and the reason:\n%s", n, logs)
			}
		})
	}
}

// ADR-0407 §3, §4, ADR-0412: with no look of the planner on record, a reply
// awaits a planner run until one on its item that did not fail starts after
// it, or in its second, and ends; a run under way, on the item or on a story's
// epic, or not yet settled, holds it, and a failed one holds it for
// planRetry.
func TestAReplyAwaitsAPlannerRunUntilOneStartsAfterItAndEnds(t *testing.T) {
	repo := newAgentLab(t).repo
	reply := time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC)
	stamp := func(d time.Duration) string { return reply.Add(d).Format(time.RFC3339) }
	ended := func(item string, d time.Duration, outcome string) *AgentRun {
		return &AgentRun{Item: item, Started: stamp(d - time.Minute), Ended: stamp(d), Outcome: outcome}
	}
	byID := map[string]*workitem.Item{"S-0002": {ID: "S-0002", Type: workitem.Story, Parent: "E-0001"}}
	for _, c := range []struct {
		name string
		item string
		st   AgentState
		now  time.Duration
		want bool
	}{
		{"never planned", "E-0001", AgentState{}, time.Minute, true},
		{"planned before the reply", "E-0001", AgentState{Plans: map[string]*AgentRun{"E-0001": ended("E-0001", -time.Hour, OutcomeAsked)}}, time.Minute, true},
		{"a run started in its second", "E-0001", AgentState{Plans: map[string]*AgentRun{"E-0001": ended("E-0001", time.Minute, OutcomeWorked)}}, 2 * time.Minute, false},
		{"a run ended in its second", "E-0001", AgentState{Plans: map[string]*AgentRun{"E-0001": ended("E-0001", 0, OutcomeWorked)}}, 2 * time.Minute, true},
		{"written while a run ran", "E-0001", AgentState{Plans: map[string]*AgentRun{"E-0001": ended("E-0001", 30*time.Second, OutcomeWorked)}}, 2 * time.Minute, true},
		{"a run not settled", "E-0001", AgentState{Plans: map[string]*AgentRun{"E-0001": {Item: "E-0001", Started: stamp(-time.Hour)}}}, time.Minute, false},
		{"a failed run within planRetry", "E-0001", AgentState{Plans: map[string]*AgentRun{"E-0001": ended("E-0001", time.Minute, OutcomeFailed)}}, 30 * time.Minute, false},
		{"a failed run past planRetry", "E-0001", AgentState{Plans: map[string]*AgentRun{"E-0001": ended("E-0001", time.Minute, OutcomeFailed)}, PastPlans: []*AgentRun{ended("E-0001", -time.Hour, OutcomeWorked)}}, 2 * time.Hour, true},
		{"a failed run after one that started in its second", "E-0001", AgentState{Plans: map[string]*AgentRun{"E-0001": ended("E-0001", 2*time.Minute, OutcomeFailed)}, PastPlans: []*AgentRun{ended("S-0002", time.Minute, OutcomeWorked), ended("E-0001", time.Minute, OutcomeWorked)}}, 2 * time.Hour, false},
		{"its epic's start held", "S-0002", AgentState{Plans: map[string]*AgentRun{"E-0001": {Item: "E-0001", Started: stamp(0), ImageHeld: true}}}, time.Minute, false},
	} {
		if got := planReplyAwaits(repo, c.st, byID, c.item, "TH-0001", reply, reply.Add(c.now)); got != c.want {
			t.Errorf("%s: awaits = %v, want %v", c.name, got, c.want)
		}
	}
	for trigger, thread := range map[string]string{
		"reply TH-0001": "TH-0001", "reordered; reply TH-0002; reply TH-0003": "TH-0002", "reply": "", "reply soon": "", "orchestrator; TH-0579": "TH-0579", "backlog": "",
	} {
		if got := plannerAskedOn(trigger); got != thread {
			t.Errorf("%q: names %q, want %q", trigger, got, thread)
		}
	}
}

// noStartPlannerOn has the lab's planning block name harness in place of
// claude-code, and returns what puts it back.
func noStartPlannerOn(lab *replanLab, name string) (restore func()) {
	lab.t.Helper()
	path := filepath.Join(lab.root, manifest.File)
	data, err := os.ReadFile(path)
	if err != nil {
		lab.t.Fatal(err)
	}
	changed := strings.Replace(string(data), "harness: "+harness.ClaudeCode, "harness: "+name, 1)
	if changed == string(data) {
		lab.t.Fatalf("the lab's manifest names no claude-code harness:\n%s", data)
	}
	if err := os.WriteFile(path, []byte(changed), 0o644); err != nil {
		lab.t.Fatal(err)
	}
	return func() {
		lab.t.Helper()
		if err := os.WriteFile(path, data, 0o644); err != nil {
			lab.t.Fatal(err)
		}
	}
}

// noStartPlannerAwaits are the threads of the replies repliesDue finds for
// the lab's planner at now: those that still await a planner run.
func noStartPlannerAwaits(lab *replanLab, now time.Time) []string {
	lab.t.Helper()
	items, err := lab.repo.List(true)
	if err != nil {
		lab.t.Fatal(err)
	}
	var out []string
	for _, d := range lab.r.repliesDue(lab.repo, itemsByID(items), lab.state(), now) {
		out = append(out, d.thread)
	}
	return out
}

// S-1063 criterion 4, ADR-0407 §4: a planner whose harness is named nowhere
// is not started for a reply on its thread, and records no run: the reply
// keeps awaiting it, and why is logged once over two looks, naming the
// thread and the harness. Once its harness resolves, the next look starts it
// for the reply.
func TestAReplyToAPlannerWhoseHarnessIsMissingStartsNothingAndLogsIt(t *testing.T) {
	lab, base := planReplyLab(t, "")
	restore := noStartPlannerOn(lab, "nowhere")
	epic := lab.epic.ID
	th := lab.planReplyAsked(epic, "Cost of delay of "+epic, base.Add(-2*time.Hour))
	lab.planReplyBy(th, "alex", base)
	lab.planReplyLook(base.Add(time.Minute))
	lab.planReplyLook(base.Add(2 * time.Minute))
	if got := lab.planReplySession(epic); got != "asked-"+epic {
		t.Fatalf("a run was recorded for a planner that cannot be started: %+v", lab.planRun(epic))
	}
	if f := lab.failedStarts(); len(f) != 0 {
		t.Errorf("failed starts journalled: %+v", f)
	}
	if got := noStartPlannerAwaits(lab, base.Add(2*time.Minute)); len(got) != 1 || got[0] != th {
		t.Errorf("replies awaiting the planner: %v, want %s", got, th)
	}
	logs := lab.logText()
	if n := strings.Count(logs, `msg="planner not started for a reply"`); n != 1 || !strings.Contains(logs, "thread="+th) || !strings.Contains(logs, "nowhere") {
		t.Errorf("two looks logged the reply %d times; want once, naming the thread and the harness:\n%s", n, logs)
	}
	restore()
	lab.planReplyLook(base.Add(3 * time.Minute))
	waitFor(t, "the planner started once its harness resolves", func() bool { return lab.planReplySession(epic) != "asked-"+epic })
	if run := lab.planRun(epic); run.Trigger != "reply "+th {
		t.Errorf("run = %+v, want the trigger reply %s", run, th)
	}
	lab.release(epic)
	lab.planEnds(epic)
}

// S-1063 criterion 4, ADR-0407 §4: while the budget state holds the
// planner's provider, a reply on its thread starts nothing and records
// nothing, keeps awaiting the planner, and the hold is logged once over two
// looks; once the hold clears, the next look starts the planner for it, once.
func TestAReplyToAPlannerWaitsForAHeldProviderAndStartsOnceItClears(t *testing.T) {
	lab, base := planReplyLab(t, "")
	lab.holdBudget(time.Now().Add(time.Hour))
	epic := lab.epic.ID
	th := lab.planReplyAsked(epic, "Cost of delay of "+epic, base.Add(-2*time.Hour))
	lab.planReplyBy(th, "alex", base)
	lab.planReplyLook(base.Add(time.Minute))
	lab.planReplyLook(base.Add(2 * time.Minute))
	if got := lab.planReplySession(epic); got != "asked-"+epic {
		t.Fatalf("started while held: %+v", lab.planRun(epic))
	}
	if f := lab.failedStarts(); len(f) != 0 {
		t.Errorf("failed starts journalled: %+v", f)
	}
	if got := noStartPlannerAwaits(lab, base.Add(2*time.Minute)); len(got) != 1 || got[0] != th {
		t.Errorf("replies awaiting the planner: %v, want %s", got, th)
	}
	if n := strings.Count(lab.logText(), `msg="queued planner held"`); n != 1 || !strings.Contains(lab.logText(), "reply "+th) {
		t.Errorf("the hold was logged %d times over two looks, want once naming the reply:\n%s", n, lab.logText())
	}
	lab.clearBudget()
	lab.planReplyLook(base.Add(3 * time.Minute))
	waitFor(t, "the planner started once the hold cleared", func() bool { return lab.planReplySession(epic) != "asked-"+epic })
	session := lab.planReplySession(epic)
	if run := lab.planRun(epic); run.Trigger != "reply "+th {
		t.Errorf("run = %+v, want the trigger reply %s", run, th)
	}
	lab.release(epic)
	lab.planEnds(epic)
	lab.planReplyLook(base.Add(time.Hour))
	if got := lab.planReplySession(epic); got != session || len(lab.r.queue) != 0 {
		t.Errorf("the reply started a second run: session %q, queue %v", got, lab.queued())
	}
}

// S-1063, ADR-0407 §3: an epic in progress, as its first started story
// takes it, is kept from the planner for any trigger but a reply on its
// planner's thread: an edit's entry is dropped as before, and the reply's
// starts the planner on it. A story in progress is kept from it for a reply
// too, since its agent owns its threads.
func TestAnEpicInProgressGetsItsPlannerForAReplyAlone(t *testing.T) {
	wf := workflow.Baseline()
	epicIn := &workitem.Item{ID: "E-0001", Type: workitem.Epic, Status: workitem.InProgress}
	storyIn := &workitem.Item{ID: "S-0001", Type: workitem.Story, Status: workitem.InProgress}
	for _, c := range []struct {
		name     string
		it       *workitem.Item
		triggers []string
		kept     bool
	}{
		{"an epic's reply", epicIn, []string{"reply TH-0001"}, false},
		{"an epic's two replies", epicIn, []string{"reply TH-0001", "reply TH-0002"}, false},
		{"an epic's edit", epicIn, []string{"edited E-0001"}, true},
		{"an epic's edit and reply", epicIn, []string{"edited E-0001", "reply TH-0001"}, true},
		{"an epic's backlog", epicIn, []string{TriggerBacklog}, true},
		{"a story's reply", storyIn, []string{"reply TH-0001"}, true},
		{"an epic in the backlog's edit", &workitem.Item{ID: "E-0002", Type: workitem.Epic, Status: workitem.Backlog}, []string{"edited E-0002"}, false},
	} {
		if why := worked(wf, c.it.ID, c.it, nil, c.triggers); (why != "") != c.kept {
			t.Errorf("%s: worked = %q, want kept %v", c.name, why, c.kept)
		}
	}

	lab, base := planReplyLab(t, "")
	epic := lab.epic.ID
	for _, to := range []string{workitem.Ready, workitem.InProgress} {
		it, err := lab.repo.Get(epic)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := lab.repo.Transition(it, to, "builder", "", base.Add(-3*time.Hour)); err != nil {
			t.Fatal(err)
		}
	}
	items, err := lab.repo.List(true)
	if err != nil {
		t.Fatal(err)
	}
	lab.r.queue = enqueue(nil, epic, "edited "+epic)
	lab.r.drain(context.Background(), itemsByID(items))
	if got := lab.planReplySession(epic); got != "" || len(lab.r.queue) != 0 {
		t.Fatalf("an edit started the planner on an epic in progress: session %q, queue %v", got, lab.queued())
	}
	if !strings.Contains(lab.logText(), `msg="queued planner dropped" component=serve project=t item=`+epic+` trigger="edited `+epic+`" reason="`+epic+` is in-progress`) {
		t.Errorf("the edit's drop was not logged:\n%s", lab.logText())
	}
	th := lab.planReplyAsked(epic, "Cost of delay of "+epic, base.Add(-2*time.Hour))
	lab.planReplyBy(th, "alex", base)
	lab.planReplyLook(base.Add(time.Minute))
	waitFor(t, "the planner started on the epic in progress", func() bool { return lab.planReplySession(epic) != "asked-"+epic })
	if run := lab.planRun(epic); run.Trigger != "reply "+th {
		t.Errorf("run = %+v, want the trigger reply %s", run, th)
	}
	lab.release(epic)
	lab.planEnds(epic)
}
