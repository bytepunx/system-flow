//go:build !windows

package serve

import (
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	ctxpack "github.com/bytepunx/system-flow/flai/internal/context"
	"github.com/bytepunx/system-flow/flai/internal/cron"
	"github.com/bytepunx/system-flow/flai/internal/harness"
	"github.com/bytepunx/system-flow/flai/internal/inbox"
	"github.com/bytepunx/system-flow/flai/internal/itemedit"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/roles"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workflow"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// reasonsGiven are the lines of FLAI_REASONS the orchestrator stub was given
// in the run with pid.
func (lab *orchestrateLab) reasonsGiven(pid int) []string {
	lab.t.Helper()
	given := lab.given(pid)
	_, after, ok := strings.Cut(given, "reasons: ")
	if !ok {
		lab.t.Fatalf("the stub wrote no reasons:\n%s", given)
	}
	reasons, _, _ := strings.Cut(after, "\nby: ")
	return strings.Split(reasons, "\n")
}

// history makes the lab's items from here on an hour old, so that what is
// made of them before a look is history to its catch-up.
func (lab *orchestrateLab) history() { lab.now = time.Now().Add(-time.Hour) }

// inProgress makes a story with a task and moves it to in progress, as
// history.
func (lab *orchestrateLab) inProgress(title string) (story, task string) {
	lab.t.Helper()
	story = lab.backlog(title, nil)
	lab.toReady(story)
	lab.moveAt(story, workitem.InProgress, lab.now)
	tk, err := lab.repo.Create(workitem.NewOptions{Type: workitem.Task, Title: "Work", Parent: story, Owner: "builder-" + story, Now: lab.now})
	if err != nil {
		lab.t.Fatal(err)
	}
	return story, tk.ID
}

// moveAt moves item id to state to at, as its agent would.
func (lab *orchestrateLab) moveAt(id, to string, at time.Time) {
	lab.t.Helper()
	it, err := lab.repo.Get(id)
	if err != nil {
		lab.t.Fatal(err)
	}
	if _, err := lab.repo.Transition(it, to, "builder", "", at); err != nil {
		lab.t.Fatal(err)
	}
}

// askOperator opens a thread on story by its agent at, which awaits the
// operator.
func (lab *orchestrateLab) askOperator(story, title string, at time.Time) string {
	lab.t.Helper()
	th, err := threads.New(lab.repo, threads.NewOptions{Title: title, On: story, Author: "agent-" + story, Text: "Which way?", Now: at})
	if err != nil {
		lab.t.Fatal(err)
	}
	return th.ID
}

// started are the journal's entries for the orchestrator's starts.
func (lab *orchestrateLab) started() []string {
	var out []string
	for _, e := range lab.orchestrateEntries() {
		if strings.HasPrefix(e.Detail, "started ") {
			out = append(out, e.Detail)
		}
	}
	return out
}

// firstRun has the lab's orchestrator turned on at base, its first run, for
// asked, started and ended.
func (lab *orchestrateLab) firstRun(base time.Time) *AgentRun {
	lab.t.Helper()
	lab.at = base
	lab.cfg.Orchestrate = true
	lab.look()
	first := lab.orchestrator()
	if first == nil {
		lab.t.Fatal("the orchestrator did not start when turned on")
	}
	return lab.ended(first.Session)
}

// S-0536 criterion 2, ADR-0209 §2: three events inside one coalescing
// window, a story moved to review, a thread come to await the operator, and
// a planner's run that wrote a story, start exactly one run, once the window
// has passed and not before, with all three reasons in its FLAI_REASONS and
// in its journal entry; the run takes them off the queue.
func TestThreeEventsInOneWindowStartOneRun(t *testing.T) {
	lab := newOrchestrateLab(t)
	lab.history()
	story, _ := lab.inProgress("Reviewed")
	base := time.Now().UTC().Truncate(time.Second)
	first := lab.firstRun(base)
	lab.moveAt(story, workitem.Review, base.Add(time.Second))
	thread := lab.askOperator(story, "Which way", base.Add(2*time.Second))
	planned := inbox.PlannedEvent(lab.epic.ID, workitem.Epic, "Epic", "planner", []string{story})
	planned.At = base.Add(3 * time.Second).Format(workitem.TimeFormat)
	if err := inbox.AppendEvent(lab.repo, planned); err != nil {
		t.Fatal(err)
	}
	queued := base.Add(5 * time.Second)
	for _, at := range []time.Time{queued, queued.Add(manifest.DefaultCoalesce - time.Second)} {
		lab.at = at
		lab.look()
		if r := lab.orchestrator(); r.Session != first.Session {
			t.Fatalf("started at %s, inside the window from %s: %+v", at, queued, r)
		}
	}
	if q := lab.o.Dir.reasonQueue(lab.root); len(q.Reasons) != 3 || q.First != queued.Format(time.RFC3339) {
		t.Fatalf("queue = %+v, want three reasons first queued at %s", q, queued)
	}
	lab.at = queued.Add(manifest.DefaultCoalesce)
	lab.look()
	run := lab.orchestrator()
	if run.Session == first.Session {
		t.Fatalf("not started once the window passed: %+v", run)
	}
	want := []string{
		"moved " + story + " to review: Reviewed",
		"thread " + thread + " awaits the operator: Which way",
		"planned " + lab.epic.ID + ", wrote " + story + ": Epic",
	}
	if got := lab.reasonsGiven(run.PID); strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("FLAI_REASONS =\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	lab.ended(run.Session)
	starts := lab.started()
	if len(starts) != 2 || !strings.Contains(starts[1], " for 3 reasons: "+strings.Join(want, "; ")+"; log ") {
		t.Errorf("the journal's starts: %q, want the second for the three reasons", starts)
	}
	if q := lab.o.Dir.reasonQueue(lab.root); len(q.Reasons) != 0 || q.First != "" {
		t.Errorf("the run left its reasons queued: %+v", q)
	}
	lab.at = queued.Add(2 * manifest.DefaultCoalesce)
	lab.look()
	if r := lab.orchestrator(); r.Session != run.Session {
		t.Errorf("started again with nothing queued: %+v", r)
	}
	lab.logs.mu.Lock()
	logged := lab.logs.buf.String()
	lab.logs.mu.Unlock()
	if !strings.Contains(logged, `msg="orchestrator started"`) || !strings.Contains(logged, "reasons=3") {
		t.Errorf("the start was not logged with its count of reasons:\n%s", logged)
	}
}

// ADR-0209 §2: a reason that comes while a run goes waits for it, past its
// window, and starts the next run at the first look after the run ends.
func TestAReasonWhileARunGoesStartsTheNextRunWhenItEnds(t *testing.T) {
	lab := newOrchestrateLab(t)
	lab.history()
	story, _ := lab.inProgress("Reviewed")
	lab.hold()
	base := time.Now().UTC().Truncate(time.Second)
	lab.at = base
	lab.cfg.Orchestrate = true
	lab.look()
	first := lab.orchestrator()
	lab.moveAt(story, workitem.Review, base.Add(time.Second))
	for _, at := range []time.Time{base.Add(2 * time.Second), base.Add(2*time.Second + 2*manifest.DefaultCoalesce)} {
		lab.at = at
		lab.look()
		if r := lab.orchestrator(); r.Session != first.Session || !r.live() {
			t.Fatalf("at %s, a run started beside the one going: %+v", at, r)
		}
	}
	if q := lab.o.Dir.reasonQueue(lab.root); len(q.Reasons) != 1 || q.Reasons[0].Kind != workitem.Moved {
		t.Fatalf("queue = %+v, want the move", q)
	}
	lab.release("orchestrator")
	lab.ended(first.Session)
	if err := os.Remove(filepath.Join(lab.outDir, "release-orchestrator")); err != nil {
		t.Fatal(err)
	}
	lab.at = base.Add(3*time.Second + 2*manifest.DefaultCoalesce)
	lab.look()
	next := lab.orchestrator()
	if next.Session == first.Session || !next.live() {
		t.Fatalf("not started at the first look after the run ended: %+v", next)
	}
	if got := lab.reasonsGiven(next.PID); len(got) != 1 || got[0] != "moved "+story+" to review: Reviewed" {
		t.Errorf("FLAI_REASONS = %q, want the move", got)
	}
	lab.release("orchestrator")
	lab.ended(next.Session)
}

// ADR-0209 §1: a task's move, and the replan's forecast edit by flai, even
// of a draft, are no reasons and start nothing; another's edit of a draft
// is one.
func TestATaskMoveAndAForecastEditByFlaiStartNothing(t *testing.T) {
	lab := newOrchestrateLab(t)
	lab.history()
	_, task := lab.inProgress("Worked")
	draft, err := lab.repo.Create(workitem.NewOptions{Type: workitem.Story, Title: "Drafted", Parent: lab.epic.ID, Owner: "alex", Draft: true, Now: lab.now})
	if err != nil {
		t.Fatal(err)
	}
	base := time.Now().UTC().Truncate(time.Second)
	first := lab.firstRun(base)
	lab.moveAt(task, workitem.Ready, base.Add(time.Second))
	lab.moveAt(task, workitem.InProgress, base.Add(time.Second))
	edit := func(ch itemedit.Change, by string, at time.Time) {
		t.Helper()
		if _, err := itemedit.Apply(lab.repo, gitOf(lab.o), draft.ID, ch, itemedit.Options{By: by, NoCommit: true, Now: at}); err != nil {
			t.Fatal(err)
		}
	}
	duration, delivery, basis := "6h", base.Add(time.Hour).Format(workitem.TimeFormat), "three tasks like S-0185's"
	edit(itemedit.Change{Forecast: &itemedit.ForecastEdit{Duration: &duration, Delivery: &delivery, Basis: &basis}}, "flai", base.Add(time.Second))
	for _, at := range []time.Time{base.Add(2 * time.Second), base.Add(time.Hour)} {
		lab.at = at
		lab.look()
	}
	if r := lab.orchestrator(); r.Session != first.Session {
		t.Fatalf("started for a task's move or flai's forecast edit: %+v", r)
	}
	if q := lab.o.Dir.reasonQueue(lab.root); len(q.Reasons) != 0 {
		t.Fatalf("queued %+v, want nothing", q.Reasons)
	}
	touches := []string{"docs/drafted"}
	edit(itemedit.Change{Touches: &touches}, "planner", base.Add(time.Hour+time.Second))
	lab.at = base.Add(time.Hour + 2*time.Second)
	lab.look()
	if q := lab.o.Dir.reasonQueue(lab.root); len(q.Reasons) != 1 || q.Reasons[0].line() != "edited draft "+draft.ID+" (touches): Drafted" {
		t.Errorf("queued %+v, want the planner's edit of the draft", q.Reasons)
	}
}

// ADR-0209 §2: the first look with orchestrate on starts one run for asked,
// and none of the catch-up's history; a run that ends with nothing queued
// is not started again.
func TestTheFirstLookStartsOneRunForAskedAlone(t *testing.T) {
	lab := newOrchestrateLab(t)
	lab.history()
	story, _ := lab.inProgress("Reviewed")
	lab.moveAt(story, workitem.Review, lab.now)
	lab.hold()
	lab.cfg.Orchestrate = true
	lab.look()
	run := lab.orchestrator()
	if got := lab.reasonsGiven(run.PID); len(got) != 1 || got[0] != "asked: orchestrate turned on" {
		t.Errorf("FLAI_REASONS = %q, want asked alone, not the hour-old move", got)
	}
	lab.release("orchestrator")
	lab.ended(run.Session)
	for _, shift := range []time.Duration{0, time.Hour} {
		lab.shift = shift
		lab.look()
		if r := lab.orchestrator(); r.Session != run.Session {
			t.Fatalf("started again with nothing queued: %+v", r)
		}
	}
	if starts := lab.started(); len(starts) != 1 {
		t.Errorf("the journal's starts: %q, want one", starts)
	}
}

// ADR-0209 §2: the queue is kept in the serve folder, so that a flai serve
// started again, a new orchestrator, starts the run for what the last one
// queued, and does not take itself for turned on.
func TestTheQueueSurvivesARestartOfFlaiServe(t *testing.T) {
	lab := newOrchestrateLab(t)
	lab.history()
	story, _ := lab.inProgress("Reviewed")
	base := time.Now().UTC().Truncate(time.Second)
	first := lab.firstRun(base)
	lab.moveAt(story, workitem.Review, base.Add(time.Second))
	lab.at = base.Add(2 * time.Second)
	lab.look()
	if r := lab.orchestrator(); r.Session != first.Session {
		t.Fatalf("started inside the window: %+v", r)
	}
	lab.orch = newOrchestrator(lab.orch.o, lab.entry(), lab.l)
	lab.at = base.Add(2*time.Second + manifest.DefaultCoalesce)
	lab.look()
	run := lab.orchestrator()
	if run.Session == first.Session {
		t.Fatalf("the new orchestrator did not start for the reason queued before it: %+v", run)
	}
	if got := lab.reasonsGiven(run.PID); len(got) != 1 || got[0] != "moved "+story+" to review: Reviewed" {
		t.Errorf("FLAI_REASONS = %q, want the move alone", got)
	}
	lab.ended(run.Session)
}

// ADR-0209 §1: orchestration.schedule coming round queues a schedule reason,
// once for the times missed between two looks; one set comes round first at
// its next time from the look that saw it.
func TestTheScheduleComingRoundIsAReason(t *testing.T) {
	lab := newOrchestrateLab(t)
	base := time.Date(2030, 1, 1, 9, 0, 0, 0, time.UTC)
	first := lab.firstRun(base)
	m := "version: 1\nname: t\nkey: t\nlayout:\n  design: design\n  docs: docs\n  wip: wip\norchestration:\n  schedule: \"0 * * * *\"\n"
	if err := os.WriteFile(filepath.Join(lab.root, "system-flow.yaml"), []byte(m), 0o644); err != nil {
		t.Fatal(err)
	}
	lab.at = base.Add(30 * time.Minute) // the schedule is seen, set
	lab.look()
	if q := lab.o.Dir.reasonQueue(lab.root); len(q.Reasons) != 0 {
		t.Fatalf("queued when set: %+v", q.Reasons)
	}
	lab.at = base.Add(3*time.Hour + time.Minute) // three times missed come round once
	lab.look()
	q := lab.o.Dir.reasonQueue(lab.root)
	if len(q.Reasons) != 1 || q.Reasons[0].line() != "schedule 0 * * * * came round" {
		t.Fatalf("queue = %+v, want the schedule once", q.Reasons)
	}
	if r := lab.orchestrator(); r.Session != first.Session {
		t.Fatalf("started inside the window: %+v", r)
	}
	lab.at = lab.at.Add(manifest.DefaultCoalesce)
	lab.look()
	if r := lab.orchestrator(); r.Session == first.Session {
		t.Fatalf("not started for the schedule: %+v", r)
	}
	lab.ended(lab.orchestrator().Session)
}

// The queue holds a reason once, by kind, ID, and to; is due for an asked
// reason at once, and otherwise once coalesce has passed since the first
// was queued; and a start takes out the reasons it took, and no others.
func TestTheReasonQueue(t *testing.T) {
	t0 := time.Date(2030, 1, 1, 9, 0, 0, 0, time.UTC)
	var q reasonQueue
	if ready, at := q.due(t0, time.Minute); ready || !at.IsZero() {
		t.Errorf("an empty queue is due: %v %v", ready, at)
	}
	moved := orchestrateReason{Kind: workitem.Moved, ID: "S-0001", To: workitem.Review}
	if n := q.add(t0, moved, moved); n != 1 {
		t.Errorf("queued %d of a reason given twice, want 1", n)
	}
	backlog := moved
	backlog.To = workitem.Backlog
	if n := q.add(t0.Add(10*time.Second), moved, backlog); n != 1 || len(q.Reasons) != 2 || q.First != t0.Format(time.RFC3339) {
		t.Errorf("queue = %+v, want the move to backlog beside the move to review", q)
	}
	if ready, at := q.due(t0.Add(59*time.Second), time.Minute); ready || !at.Equal(t0.Add(time.Minute)) {
		t.Errorf("due inside the window: %v %v", ready, at)
	}
	if ready, _ := q.due(t0.Add(time.Minute), time.Minute); !ready {
		t.Error("not due once the window passed")
	}
	took := append([]orchestrateReason{}, q.Reasons[0])
	q.remove(took)
	if len(q.Reasons) != 1 || q.Reasons[0].To != workitem.Backlog || q.First != t0.Add(10*time.Second).Format(time.RFC3339) {
		t.Errorf("after the start: %+v, want the move to backlog, first queued when it was", q)
	}
	q.add(t0.Add(20*time.Second), askedReason(askedOperator, t0))
	if ready, _ := q.due(t0.Add(20*time.Second), time.Minute); !ready {
		t.Error("an asked reason is not due at once")
	}
}

// The orchestrator's triggers are its role file's, unless it has none, or
// it still says continuous, when they are ADR-0209 §1's; only the events a
// trigger matches are reasons, a task's never.
// ADR-0209 §5: the reasons a run took wait for it to end. A run that fails,
// on the usage limit or otherwise, gives them back as they were queued, so
// that the next run takes them; any other end drops them, and the end of a
// run that took none, or of another session, settles nothing.
func TestARunThatFailsGivesItsReasonsBack(t *testing.T) {
	t0 := time.Date(2030, 1, 1, 9, 0, 0, 0, time.UTC)
	review := orchestrateReason{Kind: workitem.Moved, ID: "S-0001", To: workitem.Review}
	planned := orchestrateReason{Kind: "planned", ID: "E-0001"}
	later := orchestrateReason{Kind: workitem.Moved, ID: "S-0002", To: workitem.Review}
	for _, c := range []struct {
		name    string
		session string
		failed  bool
		given   int
		left    []string
	}{
		{"failed", "s1", true, 2, []string{"S-0001", "E-0001", "S-0002"}},
		{"worked", "s1", false, 0, []string{"S-0002"}},
		{"another session", "s2", true, 0, []string{"S-0002"}},
	} {
		var q reasonQueue
		q.add(t0, review, planned)
		took := slices.Clone(q.Reasons)
		q.take("s1", took)
		q.add(t0.Add(time.Minute), later)
		if len(q.Reasons) != 1 || len(q.Taken) != 2 || q.Session != "s1" {
			t.Fatalf("%s: after the start %+v, want two taken and the later one queued", c.name, q)
		}
		if n := q.settle(c.session, c.failed); n != c.given {
			t.Errorf("%s: gave back %d, want %d", c.name, n, c.given)
		}
		var left []string
		for _, r := range q.Reasons {
			left = append(left, r.ID)
		}
		if !slices.Equal(left, c.left) {
			t.Errorf("%s: queued %v, want %v", c.name, left, c.left)
		}
		if c.session == "s1" && (len(q.Taken) != 0 || q.Session != "") {
			t.Errorf("%s: still taken %+v", c.name, q)
		}
		if c.failed && c.session == "s1" && q.First != t0.Format(time.RFC3339) {
			t.Errorf("%s: first = %s, want the given back ones' queued time, so that they are due at once", c.name, q.First)
		}
	}
	var q reasonQueue
	if n := q.settle("", true); n != 0 {
		t.Errorf("a run that took nothing gave back %d", n)
	}
}

func TestTheRoleFilesTriggersChooseTheReasons(t *testing.T) {
	file := roles.Role{Name: roles.Orchestrator, Trigger: []roles.Trigger{{Kind: roles.TriggerEvent, Event: workitem.Moved, When: roles.CondTo, To: workitem.Review}}}
	if got := orchestratorTriggers(workflow.Baseline(), nil); len(got) != len(builtinTriggers) {
		t.Errorf("no role file: %+v", got)
	}
	continuous := roles.Role{Name: roles.Orchestrator, Trigger: []roles.Trigger{{Kind: roles.TriggerContinuous}}}
	if got := orchestratorTriggers(workflow.Baseline(), []roles.Role{continuous}); len(got) != len(builtinTriggers) {
		t.Errorf("continuous: %+v", got)
	}
	if got := orchestratorTriggers(workflow.Baseline(), []roles.Role{{Name: "planner"}, file}); len(got) != 1 {
		t.Errorf("the file's: %+v", got)
	}
	if scheduled(file.Trigger) || !scheduled(builtinTriggers) {
		t.Error("scheduled reads the schedule trigger wrong")
	}
	ev := func(kind, typ, id, to string, fields map[string]string) inbox.Event {
		return inbox.Event{Change: workitem.Change{Kind: kind, Type: typ, ID: id, Title: "T\nwo", To: to}, Summary: "s", Fields: fields}
	}
	by := func(e inbox.Event, author string) inbox.Event {
		e.By = author
		return e
	}
	events := []inbox.Event{
		ev(workitem.Moved, workitem.Story, "S-0001", workitem.Review, nil),
		ev(workitem.Moved, workitem.Task, "T-0001", workitem.Backlog, nil),
		ev(workitem.Moved, workitem.Story, "S-0002", workitem.Backlog, nil),
		ev(workitem.Moved, workitem.Story, "S-0003", workitem.InProgress, nil),
		ev(inbox.Thread, inbox.Thread, "TH-0001", "you", map[string]string{inbox.FieldAwaits: "orchestrator"}),
		by(ev(inbox.Thread, inbox.Thread, "TH-0002", "operator", map[string]string{inbox.FieldAwaits: "operator"}), "agent-S-0001"),
		by(ev(inbox.Thread, inbox.Thread, "TH-0003", "operator", map[string]string{inbox.FieldAwaits: "operator"}), readyEmptyAuthor),
		ev(inbox.Agent, inbox.RoleType, "orchestrator", inbox.AgentEnded, nil),
		ev(inbox.Overlapped, workitem.Story, "S-0004", "docs", nil),
		ev(reordered, "board", "board", "", nil),
	}
	var ids []string
	for _, r := range reasonsOf(workflow.Baseline(), events, builtinTriggers, nil) {
		ids = append(ids, r.ID)
	}
	if got := strings.Join(ids, " "); got != "S-0001 S-0002 TH-0001 TH-0002 board" {
		t.Errorf("built-in reasons: %s", got)
	}
	ids = nil
	for _, r := range reasonsOf(workflow.Baseline(), events, file.Trigger, nil) {
		ids = append(ids, r.ID)
		if r.Title != "T wo" {
			t.Errorf("title %q, want it on one line", r.Title)
		}
	}
	if got := strings.Join(ids, " "); got != "S-0001" {
		t.Errorf("the file's reasons: %s", got)
	}
	legacy := []roles.Trigger{{Kind: roles.TriggerEvent, Event: "review"}}
	if got := reasonsOf(workflow.Baseline(), events, legacy, nil); len(got) != 1 || got[0].ID != "S-0001" {
		t.Errorf("{event: review}: %+v", got)
	}
}

// ADR-0350: a thread event that awaits the operator is a reason under
// awaits-orchestrator only when its newest entry is by a story's agent or a
// planner, never by flai serve, the orchestrator, the operator, or anyone
// else; one that awaits the orchestrator is a reason whoever wrote it.
func TestAThreadAwaitingTheOperatorIsAReasonByItsNewestEntrysAuthor(t *testing.T) {
	cases := []struct {
		awaits, by string
		want       bool
	}{
		{"operator", "agent-S-0001", true},
		{"operator", "planner-S-0001", true},
		{"operator", readyEmptyAuthor, false},
		{"operator", workitem.ActivityOrchestrator, false},
		{"operator", "alex", false},
		{"operator", "builder-S-0001", false},
		{"operator", "", false},
		{workitem.ActivityOrchestrator, readyEmptyAuthor, true},
		{workitem.ActivityOrchestrator, "alex", true},
	}
	for _, c := range cases {
		e := inbox.Event{Change: workitem.Change{Kind: inbox.Thread, Type: inbox.Thread, ID: "TH-0001", Title: "Which way", To: "operator", By: c.by},
			Fields: map[string]string{inbox.FieldAwaits: c.awaits}}
		if got := len(reasonsOf(workflow.Baseline(), []inbox.Event{e}, builtinTriggers, nil)) == 1; got != c.want {
			t.Errorf("a thread awaiting %s with its newest entry by %q is a reason: %v, want %v", c.awaits, c.by, got, c.want)
		}
	}
}

// I-0445, ADR-0350: the entries flai serve writes on the starved board's
// thread, which leave it awaiting the operator, start no orchestrator run
// and queue no reason, however long the window; an entry a story's agent
// then writes on it, which leaves it awaiting the operator too, starts one
// for the thread.
func TestAStarvedBoardThreadEntryOfI0445StartsNoOrchestrator(t *testing.T) {
	lab := newOrchestrateLab(t)
	lab.history()
	story, _ := lab.inProgress("Reviewed")
	base := time.Now().UTC().Truncate(time.Second)
	first := lab.firstRun(base)
	th, err := threads.New(lab.repo, threads.NewOptions{Title: starvedTitle, On: "wip/kanban/board.md", Author: readyEmptyAuthor, Text: "Nothing in ready can start.", Now: base.Add(time.Second)})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := threads.Reply(lab.repo, th.ID, readyEmptyAuthor, "The list changed.", base.Add(2*time.Second)); err != nil {
		t.Fatal(err)
	}
	for _, at := range []time.Time{base.Add(3 * time.Second), base.Add(3*time.Second + manifest.DefaultCoalesce)} {
		lab.at = at
		lab.look()
		if r := lab.orchestrator(); r.Session != first.Session {
			t.Fatalf("at %s, flai serve's entries on the starved board's thread started a run: %+v", at, r)
		}
	}
	if q := lab.o.Dir.reasonQueue(lab.root); len(q.Reasons) != 0 {
		t.Fatalf("flai serve's entries queued reasons: %+v", q)
	}

	// after the last look, whose cursor would pass an entry made before it
	replied := base.Add(4*time.Second + manifest.DefaultCoalesce)
	if _, err := threads.Reply(lab.repo, th.ID, "agent-"+story, "I can take the next one.", replied); err != nil {
		t.Fatal(err)
	}
	queued := replied.Add(time.Second)
	lab.at = queued
	lab.look()
	lab.at = queued.Add(manifest.DefaultCoalesce)
	lab.look()
	run := lab.orchestrator()
	if run.Session == first.Session {
		t.Fatalf("the agent's entry on the starved board's thread started no run: %+v", run)
	}
	want := "thread " + th.ID + " awaits the operator: " + starvedTitle
	if got := lab.reasonsGiven(run.PID); strings.Join(got, "\n") != want {
		t.Errorf("FLAI_REASONS =\n%s\nwant\n%s", strings.Join(got, "\n"), want)
	}
	lab.ended(run.Session)
}

// verifyingBoard is the baseline board's front matter with a state of the
// project's own, verifying, between in-progress and review.
const verifyingBoard = `---
title: Board
updated: 2026-11-15
status: active
states:
  - {name: backlog, kind: queue, initial: true, order: true}
  - {name: ready, kind: queue, order: true, limit: true}
  - {name: in-progress, kind: active, limit: true}
  - {name: verifying, kind: waiting}
  - {name: review, kind: waiting, limit: true}
  - {name: done, kind: accepted}
  - {name: cancelled, kind: cancelled}
transitions:
  - {from: backlog, to: ready, effects: [commit], rules: [criteria-present, not-draft, after-done]}
  - {from: ready, to: in-progress, effects: [pull], rules: [not-blocked, not-held, task-after]}
  - {from: in-progress, to: verifying, rules: [has-task, clean-worktree]}
  - {from: verifying, to: review, rules: [no-open-question, kluster-verified]}
  - {from: verifying, to: in-progress, effects: [send-back], rules: [reason-given, not-blocked, task-after]}
  - {from: review, to: done, types: [epic, story], by: [acceptance], effects: [accept], rules: [children-closed, criteria-ticked]}
  - {from: review, to: done, types: [task], rules: [children-closed]}
  - {from: in-progress, to: done, types: [task], rules: [children-closed]}
  - {from: review, to: in-progress, effects: [send-back], rules: [reason-given, not-blocked, task-after]}
  - {from: ready, to: backlog}
  - {from: [backlog, ready, in-progress, verifying], to: cancelled, effects: [cancel], rules: [reason-given]}
  - {from: review, to: cancelled, by: [cascade], effects: [cancel], rules: [reason-given]}
  - {from: cancelled, to: backlog, effects: [reopen], rules: [parent-open]}
---
`

// gateRole is a role a project defines that starts on a story's move into
// verifying, a state of the project's own workflow (ADR-0304 §3).
const gateRole = `---
title: Gate
updated: 2026-11-15
status: active
name: gate
role: gate
definition:
  description: Checks a story as it enters verifying, for flai serve.
  tools: [Read, Grep]
  model: inherit
action: gate
trigger:
  - {event: moved, when: {to: verifying}}
item: [story]
topics: [planning]
works_story: false
charge: none
tools: []
commands: []
files: []
permissions: []
---

You are the gate: check the story as it enters verifying.

<!-- system-flow:end-of-baseline -->

## Project additions
`

// S-0748, ADR-0304 §3: a role whose trigger names a state the project's
// workflow adds between in-progress and review is valid against that
// workflow and starts on a move into that state, and not on a move into
// review or any other.
func TestARoleStartsOnAMoveIntoAStateOfTheProjectsOwn(t *testing.T) {
	wf, wp := workflow.Parse("design/workflows/board.md", verifyingBoard)
	if wp != nil {
		t.Fatalf("workflow.Parse: %s", wp)
	}
	r, p := roles.Parse("design/workflows/roles/gate.md", gateRole)
	if p != nil {
		t.Fatalf("roles.Parse: %s", p)
	}
	if ps := roles.Validate([]roles.Role{r}, "design", roles.Vocabulary{Workflow: &wf}); len(ps) != 0 {
		t.Fatalf("roles.Validate against the project's workflow = %v, want none", ps)
	}
	if ps := roles.Validate([]roles.Role{r}, "design", roles.Vocabulary{}); len(ps) != 1 || !strings.Contains(ps[0].Message, `state "verifying" is none of the workflow's states`) {
		t.Errorf("roles.Validate against the baseline = %v, want verifying refused", ps)
	}
	for _, c := range []struct {
		to   string
		want bool
	}{{"verifying", true}, {workitem.Review, false}, {workitem.InProgress, false}, {workitem.Backlog, false}} {
		got := matching(r.Trigger, roles.Occurrence{Event: workitem.Moved, To: c.to})
		if (len(got) == 1) != c.want {
			t.Errorf("a move into %s: matching = %+v, want it to start: %t", c.to, got, c.want)
		}
	}
	events := []inbox.Event{
		{Change: workitem.Change{Kind: workitem.Moved, Type: workitem.Story, ID: "S-0001", Title: "Verify", To: "verifying"}, Summary: "s"},
		{Change: workitem.Change{Kind: workitem.Moved, Type: workitem.Story, ID: "S-0002", Title: "Review", To: workitem.Review}, Summary: "s"},
		{Change: workitem.Change{Kind: inbox.Edited, Type: workitem.Story, ID: "S-0003", Title: "Edit", To: "verifying"}, Summary: "s"},
	}
	if got := reasonsOf(wf, events, r.Trigger, nil); len(got) != 1 || got[0].ID != "S-0001" || got[0].To != "verifying" {
		t.Errorf("reasons = %+v, want the move of S-0001 into verifying alone", got)
	}
}

// A run's reasons are named in a journal entry or a started event's why up
// to reasonsNamed, each cut to reasonSaidMax, and the rest counted.
func TestReasonsSaidCountsTheRest(t *testing.T) {
	var rs []orchestrateReason
	for i := range reasonsNamed + 2 {
		rs = append(rs, orchestrateReason{Kind: workitem.Moved, ID: "S-000" + strconv.Itoa(i), To: workitem.Review, Title: strings.Repeat("long ", 40)})
	}
	said := reasonsSaid(rs)
	if !strings.HasPrefix(said, strconv.Itoa(reasonsNamed+2)+" reasons: moved S-0000 to review: long") || !strings.HasSuffix(said, "; and 2 more") {
		t.Errorf("said %q", said)
	}
	for part := range strings.SplitSeq(said, "; ") {
		if len([]rune(part)) > reasonSaidMax+len("7 reasons: ")+1 {
			t.Errorf("a reason was not cut: %q", part)
		}
	}
	sched, err := cron.Parse("daily")
	if err != nil {
		t.Fatal(err)
	}
	if got := reasonsSaid([]orchestrateReason{scheduleReason(&sched, time.Now())}); got != "1 reason: schedule daily came round" {
		t.Errorf("said %q", got)
	}
}

// ADR-0217 §6: each reason flai serve starts the orchestrator for has the
// form prime takes, and asked, schedule, and an event with no form, none;
// every form serve writes is one flai prime --reason takes.
func TestEachReasonHasTheFormPrimeTakes(t *testing.T) {
	sched, err := cron.Parse("daily")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		r    orchestrateReason
		want string
	}{
		{orchestrateReason{Kind: workitem.Moved, ID: "S-0123", Type: workitem.Story, To: workitem.Review}, "review:S-0123"},
		{orchestrateReason{Kind: inbox.KindVerified, ID: "S-0123", Type: workitem.Story, To: roles.VerdictPassed}, "review:S-0123"},
		{orchestrateReason{Kind: workitem.Moved, ID: "S-0123", Type: workitem.Story, To: workitem.Backlog}, "draft:S-0123"},
		{orchestrateReason{Kind: inbox.Edited, ID: "S-0123", Type: workitem.Story, To: "criteria,touches"}, "draft:S-0123"},
		{orchestrateReason{Kind: inbox.Planned, ID: "E-0016", Type: workitem.Epic, To: "S-0200,S-0201"}, "planned:E-0016"},
		{orchestrateReason{Kind: inbox.Planned, ID: "S-0208", Type: workitem.Story}, "planned:S-0208"},
		{orchestrateReason{Kind: inbox.Thread, ID: "TH-0007", Type: inbox.Thread, To: "you"}, "thread:TH-0007"},
		{orchestrateReason{Kind: inbox.Thread, ID: "TH-0008", Type: inbox.Thread, To: "operator"}, "thread:TH-0008"},
		{orchestrateReason{Kind: inbox.ReleaseDue, ID: "S-0123", Type: workitem.Story}, "release"},
		{orchestrateReason{Kind: inbox.ReadyEmpty, ID: "board", Type: "board", To: "1"}, "ready"},
		{orchestrateReason{Kind: reordered, ID: "board"}, "ready"},
		{askedReason(askedOperator, time.Now()), ""},
		{scheduleReason(&sched, time.Now()), ""},
		{orchestrateReason{Kind: workitem.Moved, ID: "S-0123", Type: workitem.Story, To: workitem.Done}, ""},
		{orchestrateReason{Kind: workitem.Moved, ID: "E-0016", Type: workitem.Epic, To: workitem.Review}, ""},
		{orchestrateReason{Kind: inbox.Edited, ID: "E-0016", Type: workitem.Epic, To: "title"}, ""},
		{orchestrateReason{Kind: "agent", ID: "S-0123"}, ""},
	} {
		got := c.r.prime(workflow.Baseline())
		if got != c.want {
			t.Errorf("%s: prime %q, want %q", c.r.line(), got, c.want)
		}
		if got == "" {
			continue
		}
		parsed, err := ctxpack.ParseReasons([]string{got})
		if err != nil || len(parsed) != 1 || parsed[0].String() != got {
			t.Errorf("%s: flai prime --reason %s reads %+v, %v", c.r.line(), got, parsed, err)
		}
	}
}

// ADR-0217 §6: a run's forms for prime are one for each reason, in turn,
// a form given twice kept for its line, and none when any reason has no
// form, so that the run primes with the general pack.
func TestPrimeReasonsAreNoneWhenAnyReasonHasNoForm(t *testing.T) {
	review := orchestrateReason{Kind: workitem.Moved, ID: "S-0123", Type: workitem.Story, To: workitem.Review}
	empty := orchestrateReason{Kind: inbox.ReadyEmpty, ID: "board", Type: "board", To: "1"}
	order := orchestrateReason{Kind: reordered, ID: "board"}
	if got, want := primeReasons(workflow.Baseline(), []orchestrateReason{review, empty, order}), []string{"review:S-0123", "ready", "ready"}; !slices.Equal(got, want) {
		t.Errorf("primeReasons %q, want %q", got, want)
	}
	if got := primeReasons(workflow.Baseline(), []orchestrateReason{review, askedReason(askedTurnedOn, time.Now())}); got != nil {
		t.Errorf("with asked, primeReasons %q, want none", got)
	}
	if got := primeReasons(workflow.Baseline(), nil); got != nil {
		t.Errorf("with no reasons, primeReasons %q, want none", got)
	}
}

// t3216Moves are a story's moves, S-0001 to the first of states, S-0002 to
// the second, and so on, as the inbox gives them.
func t3216Moves(states ...string) []inbox.Event {
	var out []inbox.Event
	for i, to := range states {
		out = append(out, inbox.Event{Change: workitem.Change{Kind: workitem.Moved, Type: workitem.Story, ID: "S-000" + strconv.Itoa(i+1), Title: "T", To: to}, Summary: "s"})
	}
	return out
}

// t3216Reasons are the reasons triggers find among events read in wf, each
// as its ID and the form prime takes it in, joined by spaces.
func t3216Reasons(wf workflow.Workflow, events []inbox.Event, triggers []roles.Trigger) string {
	var out []string
	for _, r := range reasonsOf(wf, events, triggers, nil) {
		out = append(out, r.ID+"="+r.prime(wf))
	}
	return strings.Join(out, " ")
}

// S-0742 criterion 4: the orchestrator's reasons read a moved story's state
// by its kind. On a board where review is awaiting and in-progress doing,
// with testing, of the active kind, between them, a story's move to
// awaiting is the reason a move to review is on the baseline, with the same
// form for prime; a move to doing or testing is none that a move to review
// would be; and the moves to backlog, ready, done, and cancelled are what
// they are on the baseline, under the built-in triggers read by kind, a role
// file's to condition naming the board's own state, and each event name
// ADR-0207 gives a move.
func TestTheReasonsReadAMovedStatesKind(t *testing.T) {
	kinds := *kindsWorkflow(t)
	base := workflow.Baseline()
	baseMoves := t3216Moves(workitem.Review, workitem.InProgress, workitem.InProgress, workitem.Backlog, workitem.Ready, workitem.Done, workitem.Cancelled)
	kindsMoves := t3216Moves("awaiting", "doing", "testing", "backlog", "ready", "done", "cancelled")
	ev := func(event, when string) []roles.Trigger {
		return []roles.Trigger{{Kind: roles.TriggerEvent, Event: event, When: when}}
	}
	to := func(state string) []roles.Trigger {
		return []roles.Trigger{{Kind: roles.TriggerEvent, Event: workitem.Moved, When: roles.CondTo, To: state}}
	}
	// The built-in triggers are read on each board by kind; a role file
	// names the board's own states (ADR-0304), so its condition names
	// review on the baseline and awaiting on the other board.
	for _, c := range []struct {
		name        string
		base, other []roles.Trigger
		want        string
	}{
		{"built-in", builtinTriggersIn(base), builtinTriggersIn(kinds), "S-0001=review:S-0001 S-0004=draft:S-0004"},
		{"to the waiting state", to(workitem.Review), to("awaiting"), "S-0001=review:S-0001"},
		{"to the initial state", to(workitem.Backlog), to("backlog"), "S-0004=draft:S-0004"},
		{"review", ev(eventReview, ""), ev(eventReview, ""), "S-0001=review:S-0001"},
		{"ready", ev(eventReady, ""), ev(eventReady, ""), "S-0005="},
		{"accepted", ev(eventAccepted, ""), ev(eventAccepted, ""), "S-0006="},
		{"cancelled", ev(eventCancelled, ""), ev(eventCancelled, ""), "S-0007="},
	} {
		if got := t3216Reasons(base, baseMoves, c.base); got != c.want {
			t.Errorf("%s on the baseline: %q, want %q", c.name, got, c.want)
		}
		if got := t3216Reasons(kinds, kindsMoves, c.other); got != c.want {
			t.Errorf("%s on the other board: %q, want %q, as on the baseline", c.name, got, c.want)
		}
	}
	// A role file that names review on the other board names a state it
	// has not, so no move there starts it.
	if got := t3216Reasons(kinds, kindsMoves, to(workitem.Review)); got != "" {
		t.Errorf("a trigger on review reads the other board's moves as %q, want none", got)
	}
	// Read in the baseline, a move to awaiting is a move to a state the
	// baseline has not: it is no review.
	if got := t3216Reasons(base, t3216Moves("awaiting"), builtinTriggersIn(base)); got != "" {
		t.Errorf("the baseline reads a move to awaiting as %q, want no reason", got)
	}
	for _, to := range []string{"doing", "testing"} {
		r := orchestrateReason{Kind: workitem.Moved, ID: "S-0123", Type: workitem.Story, To: to}
		if got := r.prime(kinds); got != "" {
			t.Errorf("a move to %s has the form %q, want none", to, got)
		}
		if names := eventNames(kinds, t3216Moves(to)[0]); !slices.Equal(names, []string{workitem.Moved}) {
			t.Errorf("a move to %s is the events %v, want moved alone", to, names)
		}
	}
	// An epic's move to awaiting is a review event with no form for prime,
	// and its move to done no acceptance, as on the baseline.
	epic := t3216Moves("awaiting")[0]
	epic.Type, epic.ID = workitem.Epic, "E-0001"
	if names := eventNames(kinds, epic); !slices.Equal(names, []string{workitem.Moved, eventReview}) {
		t.Errorf("an epic's move to awaiting is the events %v, want moved and review", names)
	}
	if got := (orchestrateReason{Kind: workitem.Moved, ID: "E-0001", Type: workitem.Epic, To: "awaiting"}).prime(kinds); got != "" {
		t.Errorf("an epic's move to awaiting has the form %q, want none", got)
	}
	epic.To = "done"
	if names := eventNames(kinds, epic); !slices.Equal(names, []string{workitem.Moved}) {
		t.Errorf("an epic's move to done is the events %v, want moved alone", names)
	}
}

// S-0742: the curator's acceptances are the stories' moves into a state of
// the accepted kind, on the other board as on the baseline: a move to
// awaiting, or to cancelled, is none, and a task's or an epic's move to done
// is none.
func TestTheCuratorsAcceptancesReadTheAcceptedKind(t *testing.T) {
	changes := []workitem.Change{
		{ID: "S-0003", Type: workitem.Story, Kind: workitem.Moved, To: "done"},
		{ID: "S-0001", Type: workitem.Story, Kind: workitem.Moved, To: "awaiting"},
		{ID: "S-0002", Type: workitem.Story, Kind: workitem.Moved, To: "cancelled"},
		{ID: "T-0001", Type: workitem.Task, Kind: workitem.Moved, To: "done"},
		{ID: "E-0001", Type: workitem.Epic, Kind: workitem.Moved, To: "done"},
	}
	if got := acceptedIn(*kindsWorkflow(t), nil, changes); !slices.Equal(got, []string{"S-0003"}) {
		t.Errorf("acceptedIn = %v, want S-0003 alone", got)
	}
	if o := acceptance(workflow.Baseline()); o.Event != eventAccepted || o.To != workitem.Done {
		t.Errorf("an acceptance is %+v, want accepted into the baseline's done", o)
	}
}

// S-0851: the curator's acceptance goes into the state the project's own
// workflow accepts a story in, not the baseline's done (I-0406).
func TestTheCuratorsAcceptanceIsIntoTheWorkflowsAcceptedState(t *testing.T) {
	shipped, p := workflow.Parse("design/workflows/board.md", strings.ReplaceAll(kindsFlow, "done", "shipped"))
	if p != nil {
		t.Fatalf("the test's workflow does not parse: %s", p)
	}
	if o := acceptance(shipped); o.Event != eventAccepted || o.To != "shipped" {
		t.Errorf("an acceptance is %+v, want accepted into the workflow's shipped", o)
	}
	changes := []workitem.Change{{ID: "S-0004", Type: workitem.Story, Kind: workitem.Moved, To: "shipped"}}
	if got := acceptedIn(shipped, nil, changes); !slices.Equal(got, []string{"S-0004"}) {
		t.Errorf("acceptedIn = %v, want S-0004", got)
	}
}

// verifiedOf is the verified event of story id's job that came to verdict,
// answered from the verify record when recorded, as the inbox gives it to the
// orchestrator.
func verifiedOf(id, verdict string, recorded bool) inbox.Event {
	l := inbox.VerifiedEvent(id, "Waits", "flai serve", inbox.Verification{Job: "J-1", Commit: "abc123", Verdict: verdict, Recorded: recorded})
	return inbox.Event{Change: l.Change(), Summary: "s", Fields: l.Fields}
}

// storyIn is story id with status state.
func storyIn(id, state string) []*workitem.Item {
	return []*workitem.Item{{ID: id, Type: workitem.Story, Title: "Waits", Status: state}}
}

// I-0413, ADR-0329: a story in review whose close-out or rebase-and-resolve
// job passed is a reason that starts the orchestrator under the built-in
// triggers, primed as review:S-nnnn; before ADR-0329 no trigger matched a
// verified event, and the story waited for the operator.
func TestAPassedJobOfAStoryInReviewIsAReason(t *testing.T) {
	base := workflow.Baseline()
	got := reasonsOf(base, []inbox.Event{verifiedOf("S-0839", roles.VerdictPassed, false)}, builtinTriggersIn(base), storyIn("S-0839", workitem.Review))
	if len(got) != 1 {
		t.Fatalf("reasons = %+v, want the verified event of S-0839", got)
	}
	r := got[0]
	if r.Kind != inbox.KindVerified || r.ID != "S-0839" || r.Type != workitem.Story || r.To != roles.VerdictPassed {
		t.Errorf("reason = %+v, want S-0839's verified, passed", r)
	}
	if p := r.prime(base); p != "review:S-0839" {
		t.Errorf("prime = %q, want review:S-0839", p)
	}
	if l := r.line(); l != "verified S-0839 passed in review: Waits" {
		t.Errorf("line = %q", l)
	}
	untold := verifiedOf("S-0839", "", false)
	untold.Fields[inbox.FieldVerdict] = roles.VerdictPassed
	if got := reasonsOf(base, []inbox.Event{untold}, builtinTriggersIn(base), storyIn("S-0839", workitem.Review)); len(got) != 1 {
		t.Errorf("a verdict in the fields alone: reasons = %+v, want one", got)
	}
}

// ADR-0329 §5: a verdict answered from the verify record, a job that did not
// pass, and a story no longer in review start nothing.
func TestAVerifiedEventThatIsNoPassedJobInReviewIsNoReason(t *testing.T) {
	base := workflow.Baseline()
	for _, c := range []struct {
		name     string
		verdict  string
		recorded bool
		state    string
	}{
		{"answered from the record", roles.VerdictPassed, true, workitem.Review},
		{"failed", "failed", false, workitem.Review},
		{"stopped", "stopped", false, workitem.Review},
		{"interrupted", "interrupted", false, workitem.Review},
		{"in progress", roles.VerdictPassed, false, workitem.InProgress},
		{"done", roles.VerdictPassed, false, workitem.Done},
	} {
		if got := reasonsOf(base, []inbox.Event{verifiedOf("S-0001", c.verdict, c.recorded)}, builtinTriggersIn(base), storyIn("S-0001", c.state)); len(got) != 0 {
			t.Errorf("%s: reasons = %+v, want none", c.name, got)
		}
	}
	if got := reasonsOf(base, []inbox.Event{verifiedOf("S-0001", roles.VerdictPassed, false)}, builtinTriggersIn(base), nil); len(got) != 0 {
		t.Errorf("a story flai serve does not know: reasons = %+v, want none", got)
	}
}

// ADR-0329 Consequences: a story waits in review for each state of the
// workflow's waiting kind, so a job that passes on a story in verifying,
// which a project adds before review, or in awaiting, a board's review by
// another name, is a reason, and one in a state of the active kind is none.
func TestAPassedJobReadsTheProjectsWaitingStates(t *testing.T) {
	verifying, p := workflow.Parse("design/workflows/board.md", verifyingBoard)
	if p != nil {
		t.Fatalf("workflow.Parse: %s", p)
	}
	kinds := *kindsWorkflow(t)
	for _, c := range []struct {
		name  string
		wf    workflow.Workflow
		state string
		want  string
	}{
		{"verifying", verifying, "verifying", "S-0001=review:S-0001"},
		{"review beside verifying", verifying, workitem.Review, "S-0001=review:S-0001"},
		{"in progress beside verifying", verifying, workitem.InProgress, ""},
		{"awaiting", kinds, "awaiting", "S-0001=review:S-0001"},
		{"testing", kinds, "testing", ""},
	} {
		var out []string
		for _, r := range reasonsOf(c.wf, []inbox.Event{verifiedOf("S-0001", roles.VerdictPassed, false)}, builtinTriggersIn(c.wf), storyIn("S-0001", c.state)) {
			out = append(out, r.ID+"="+r.prime(c.wf))
		}
		if got := strings.Join(out, " "); got != c.want {
			t.Errorf("a story in %s: reasons %q, want %q", c.name, got, c.want)
		}
	}
}

// ADR-0329 §6: a story's move to review and its verified event in one window
// are two reasons of one run, their keys differing, each primed review:S-nnnn,
// which the harness gives once; a second pass of the same story is the first.
func TestAMoveToReviewAndAPassedJobAreTwoReasonsOfOneRun(t *testing.T) {
	base := workflow.Baseline()
	moved := inbox.Event{Change: workitem.Change{Kind: workitem.Moved, Type: workitem.Story, ID: "S-0001", Title: "Waits", To: workitem.Review}, Summary: "s"}
	passed := verifiedOf("S-0001", roles.VerdictPassed, false)
	rs := reasonsOf(base, []inbox.Event{moved, passed, passed}, builtinTriggersIn(base), storyIn("S-0001", workitem.Review))
	var q reasonQueue
	if n := q.add(time.Now(), rs...); n != 2 {
		t.Errorf("queued %d of %+v, want the move and one pass", n, rs)
	}
	if got, want := primeReasons(base, q.Reasons), []string{"review:S-0001", "review:S-0001"}; !slices.Equal(got, want) {
		t.Errorf("primeReasons %q, want %q", got, want)
	}
}

// orchestratorApproveLane is the workflow package's fixture board, the
// baseline with ADR-0394's validating lane after review, parsed.
func orchestratorApproveLane(t *testing.T) workflow.Workflow {
	t.Helper()
	path := filepath.Join("..", "workflow", "testdata", "validating-board.md")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	w, p := workflow.Parse("design/workflows/board.md", string(data))
	if p != nil {
		t.Fatalf("the fixture does not parse: %s", p)
	}
	return w
}

// orchestratorApproveMoves are the states the built-in triggers on wf start
// the orchestrator for a story's move into, in turn.
func orchestratorApproveMoves(wf workflow.Workflow) []string {
	var out []string
	for _, t := range builtinTriggersIn(wf) {
		if t.Event == workitem.Moved && t.When == roles.CondTo {
			out = append(out, t.To)
		}
	}
	return out
}

// S-1011, ADR-0394 choice 4: under a validating lane the built-in triggers
// start the orchestrator on a story's move into review, where it approves
// the story, and not on its move into validating, which flai serve lands; on
// the baseline they are builtinTriggers, the move into review among them,
// and on a board with no lane every state of the waiting kind is one.
func TestOrchestratorApproveTriggersOnAMoveIntoReviewNotTheLane(t *testing.T) {
	base := workflow.Baseline()
	if got := builtinTriggersIn(base); !slices.Equal(got, builtinTriggers) {
		t.Errorf("on the baseline, builtinTriggersIn = %+v, want builtinTriggers %+v", got, builtinTriggers)
	}
	if got, want := orchestratorApproveMoves(base), []string{workitem.Review, workitem.Backlog}; !slices.Equal(got, want) {
		t.Errorf("on the baseline, the moves that start it are into %v, want %v", got, want)
	}
	lane := orchestratorApproveLane(t)
	if got, want := orchestratorApproveMoves(lane), []string{workitem.Review, workitem.Backlog}; !slices.Equal(got, want) {
		t.Errorf("on the lane, the moves that start it are into %v, want %v", got, want)
	}
	// A state of the waiting kind before review that the story's agent moves
	// a story out of into review is no lane: both wake it, as before.
	verifying, p := workflow.Parse("design/workflows/board.md", verifyingBoard)
	if p != nil {
		t.Fatalf("workflow.Parse: %s", p)
	}
	if got, want := orchestratorApproveMoves(verifying), []string{"verifying", workitem.Review, workitem.Backlog}; !slices.Equal(got, want) {
		t.Errorf("beside verifying, the moves that start it are into %v, want %v", got, want)
	}
	moves := t3216Moves(workitem.Review, "validating", workitem.Backlog)
	if got, want := t3216Reasons(lane, moves, builtinTriggersIn(lane)), "S-0001=review:S-0001 S-0003=draft:S-0003"; got != want {
		t.Errorf("on the lane, reasons %q, want %q: the move into validating is none", got, want)
	}
}

// S-1011, ADR-0394 choices 4 and 8: under a validating lane a passed job
// starts the orchestrator for a story waiting in review, where it approves
// the story, and not for one in validating, which flai serve lands; on the
// baseline a story in review is a reason, as before.
func TestOrchestratorApprovePassedJobInReviewNotInTheLane(t *testing.T) {
	lane := orchestratorApproveLane(t)
	for _, c := range []struct {
		name  string
		wf    workflow.Workflow
		state string
		want  string
	}{
		{"baseline review", workflow.Baseline(), workitem.Review, "S-0001=review:S-0001"},
		{"lane review", lane, workitem.Review, "S-0001=review:S-0001"},
		{"lane validating", lane, "validating", ""},
		{"lane in progress", lane, workitem.InProgress, ""},
	} {
		var out []string
		for _, r := range reasonsOf(c.wf, []inbox.Event{verifiedOf("S-0001", roles.VerdictPassed, false)}, builtinTriggersIn(c.wf), storyIn("S-0001", c.state)) {
			out = append(out, r.ID+"="+r.prime(c.wf))
		}
		if got := strings.Join(out, " "); got != c.want {
			t.Errorf("a story in %s: reasons %q, want %q", c.name, got, c.want)
		}
	}
}

// ownerReasonOpen opens a thread on item on by author at, and returns its ID.
// On a story not started, no story's agent owns it (ADR-0407 § 1).
func ownerReasonOpen(t *testing.T, repo *workitem.Repo, on, author string, at time.Time) string {
	t.Helper()
	th, err := threads.New(repo, threads.NewOptions{Title: "Which way", On: on, Author: author, Text: "Which way?", Now: at})
	if err != nil {
		t.Fatal(err)
	}
	return th.ID
}

// ownerReasonReply writes an entry on thread id by author at, a
// recommendation when rec.
func ownerReasonReply(t *testing.T, repo *workitem.Repo, id, author string, at time.Time, rec bool) {
	t.Helper()
	if _, err := threads.ReplyWith(repo, id, author, "This way.", at, threads.Marks{Recommendation: rec}); err != nil {
		t.Fatal(err)
	}
}

// ownerReasonEvent is a thread event on id as the inbox reports it to the
// orchestrator: awaiting awaits, the orchestrator or the operator, by its
// newest entry's author at its time.
func ownerReasonEvent(id, awaits, by string, at time.Time) inbox.Event {
	to := "you"
	if awaits == "operator" {
		to = "operator"
	}
	return inbox.Event{Change: workitem.Change{Kind: inbox.Thread, Type: inbox.Thread, ID: id, Title: "Which way", To: to, By: by, At: at.Format(workitem.TimeFormat)},
		Fields: map[string]string{inbox.FieldAwaits: awaits}}
}

// S-1063 criteria 1 and 3, ADR-0407 §2: a thread event on a thread the
// orchestrator opened is read by the owner rule from the thread file. A
// reply by another gives the reason thread:TH-nnnn, by the reply's author at
// its time, unless a run that started after it covers it; flai's notice after
// the orchestrator's own entry gives none; a pending recommendation awaits
// the operator and gives none, but for ADR-0350's rule, which still makes a
// story's agent's newest entry awaiting the operator a reason; and a thread
// the orchestrator only takes part in keeps the inbox's rule.
func TestTheOrchestratorsOwnThreadsAreReadByTheOwnerRule(t *testing.T) {
	lab := newOrchestrateLab(t)
	orch := workitem.ActivityOrchestrator
	on := lab.backlog("Asked", nil)
	base := time.Now().UTC().Truncate(time.Second).Add(-time.Hour)
	sec := func(n int) time.Time { return base.Add(time.Duration(n) * time.Second) }
	replied := ownerReasonOpen(t, lab.repo, on, orch, base)
	ownerReasonReply(t, lab.repo, replied, "alex", sec(1), false)
	noticed := ownerReasonOpen(t, lab.repo, on, orch, base)
	ownerReasonReply(t, lab.repo, noticed, "alex", sec(1), false)
	ownerReasonReply(t, lab.repo, noticed, orch, sec(2), false)
	ownerReasonReply(t, lab.repo, noticed, readyEmptyAuthor, sec(3), false)
	recommended := ownerReasonOpen(t, lab.repo, on, orch, base)
	ownerReasonReply(t, lab.repo, recommended, "reviewer", sec(1), true)
	byAgent := ownerReasonOpen(t, lab.repo, on, orch, base)
	ownerReasonReply(t, lab.repo, byAgent, "agent-S-0001", sec(1), true)
	takenPart := ownerReasonOpen(t, lab.repo, on, "alex", base)
	ownerReasonReply(t, lab.repo, takenPart, orch, sec(1), false)
	ownerReasonReply(t, lab.repo, takenPart, "alex", sec(2), false)
	wf := workflow.Baseline()
	for _, c := range []struct {
		name  string
		e     inbox.Event
		since time.Time
		want  string
	}{
		{"a reply", ownerReasonEvent(replied, orch, "alex", sec(1)), time.Time{}, "thread:" + replied},
		{"a reply a run started after covers", ownerReasonEvent(replied, orch, "alex", sec(1)), sec(2), ""},
		{"a reply a run started before does not cover", ownerReasonEvent(replied, orch, "alex", sec(1)), base, "thread:" + replied},
		{"flai's notice after its own entry", ownerReasonEvent(noticed, orch, readyEmptyAuthor, sec(3)), time.Time{}, ""},
		{"a pending recommendation", ownerReasonEvent(recommended, "operator", "reviewer", sec(1)), time.Time{}, ""},
		{"a story's agent's pending recommendation, under ADR-0350", ownerReasonEvent(byAgent, "operator", "agent-S-0001", sec(1)), time.Time{}, "thread:" + byAgent},
		{"a thread it takes part in", ownerReasonEvent(takenPart, orch, "alex", sec(2)), time.Time{}, "thread:" + takenPart},
	} {
		var got []string
		for _, r := range reasonsOf(wf, ownedThreads(lab.repo, []inbox.Event{c.e}, c.since), builtinTriggers, nil) {
			got = append(got, r.prime(wf))
		}
		if strings.Join(got, " ") != c.want {
			t.Errorf("%s: reasons %q, want %q", c.name, got, c.want)
		}
	}
	// the reply as the reason names it: awaiting the orchestrator, by the
	// operator, at the reply's time, though the inbox said the operator
	event := ownerReasonEvent(replied, "operator", "flai serve", sec(5))
	got := ownedThreads(lab.repo, []inbox.Event{event}, time.Time{})
	if len(got) != 1 || got[0].By != "alex" || got[0].At != sec(1).Format(workitem.TimeFormat) || got[0].To != "you" || got[0].Fields[inbox.FieldAwaits] != orch {
		t.Errorf("the reply's event = %+v, want it awaiting the orchestrator by alex at %s", got, sec(1))
	}
	if event.Fields[inbox.FieldAwaits] != "operator" {
		t.Errorf("the inbox's event was changed: %+v", event)
	}
}

// S-1063 criteria 1, 3, and 4: a reply to a thread the orchestrator opened,
// coming after its last run, queues the reason thread:TH-nnnn, its own entry
// queues nothing, two replies inside the window queue one reason, and once
// the window has passed one run starts for it, naming it in FLAI_REASONS.
func TestAReplyToTheOrchestratorsThreadStartsItOnceForTheThread(t *testing.T) {
	lab := newOrchestrateLab(t)
	lab.history()
	base := time.Now().UTC().Truncate(time.Second)
	on := lab.backlog("Asked", nil)
	first := lab.firstRun(base)
	th := ownerReasonOpen(t, lab.repo, on, workitem.ActivityOrchestrator, base.Add(time.Second))
	lab.at = base.Add(2 * time.Second)
	lab.look()
	if q := lab.o.Dir.reasonQueue(lab.root); len(q.Reasons) != 0 {
		t.Fatalf("its own entry queued %+v", q.Reasons)
	}
	queued := base.Add(3 * time.Second)
	ownerReasonReply(t, lab.repo, th, "alex", queued, false)
	lab.at = queued
	lab.look()
	ownerReasonReply(t, lab.repo, th, "alex", queued.Add(time.Second), false)
	lab.at = queued.Add(time.Second)
	lab.look()
	q := lab.o.Dir.reasonQueue(lab.root)
	if len(q.Reasons) != 1 || q.Reasons[0].ID != th || q.Reasons[0].prime(lab.repo.Flow()) != "thread:"+th {
		t.Fatalf("queue = %+v, want one reason thread:%s", q.Reasons, th)
	}
	if r := lab.orchestrator(); r.Session != first.Session {
		t.Fatalf("started inside the window: %+v", r)
	}
	lab.at = queued.Add(manifest.DefaultCoalesce)
	lab.look()
	run := lab.orchestrator()
	if run.Session == first.Session {
		t.Fatalf("not started once the window passed: %+v", run)
	}
	want := "thread " + th + " awaits the orchestrator: Which way"
	if got := lab.reasonsGiven(run.PID); strings.Join(got, "\n") != want {
		t.Errorf("FLAI_REASONS = %q, want %q", got, want)
	}
	lab.ended(run.Session)
	if q := lab.o.Dir.reasonQueue(lab.root); len(q.Reasons) != 0 {
		t.Errorf("the run left %+v queued", q.Reasons)
	}
}

// finishedStoryAs finishes story id as how says: done, cancelled, or done
// and archived.
func finishedStoryAs(t *testing.T, repo *workitem.Repo, id, how string) {
	t.Helper()
	it, err := repo.Get(id)
	if err != nil {
		t.Fatal(err)
	}
	it.Status = workitem.Done
	if how == workitem.Cancelled {
		it.Status = workitem.Cancelled
	}
	if err := repo.Save(it); err != nil {
		t.Fatal(err)
	}
	if how != "archived" {
		return
	}
	items, _ := repo.List(false)
	plan, err := repo.PlanArchive(items, []string{id})
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.Archive(plan); err != nil {
		t.Fatal(err)
	}
}

// S-1063 criterion 3, ADR-0407 §4: a thread on a story that is done,
// cancelled, or archived starts no one. A reply on one the orchestrator
// opened, or on one it only takes part in, gives no reason, whoever replied;
// a story's agent's newest entry awaiting the operator still does, under
// ADR-0350's rule.
func TestAReplyOnAFinishedStorysThreadGivesTheOrchestratorNoReason(t *testing.T) {
	orch := workitem.ActivityOrchestrator
	wf := workflow.Baseline()
	for _, how := range []string{workitem.Done, workitem.Cancelled, "archived"} {
		lab := newOrchestrateLab(t)
		on := lab.backlog("Asked", nil)
		base := time.Now().UTC().Truncate(time.Second).Add(-time.Hour)
		sec := func(n int) time.Time { return base.Add(time.Duration(n) * time.Second) }
		opened := ownerReasonOpen(t, lab.repo, on, orch, base)
		ownerReasonReply(t, lab.repo, opened, "alex", sec(1), false)
		takenPart := ownerReasonOpen(t, lab.repo, on, "alex", base)
		ownerReasonReply(t, lab.repo, takenPart, orch, sec(1), false)
		ownerReasonReply(t, lab.repo, takenPart, "alex", sec(2), false)
		byAgent := ownerReasonOpen(t, lab.repo, on, orch, base)
		ownerReasonReply(t, lab.repo, byAgent, "agent-"+on, sec(1), true)
		finishedStoryAs(t, lab.repo, on, how)
		for _, c := range []struct {
			name string
			e    inbox.Event
			want string
		}{
			{"a reply to its thread", ownerReasonEvent(opened, orch, "alex", sec(1)), ""},
			{"a reply on a thread it takes part in", ownerReasonEvent(takenPart, orch, "alex", sec(2)), ""},
			{"a story's agent's pending recommendation, under ADR-0350", ownerReasonEvent(byAgent, "operator", "agent-"+on, sec(1)), "thread:" + byAgent},
		} {
			var got []string
			for _, r := range reasonsOf(wf, ownedThreads(lab.repo, []inbox.Event{c.e}, time.Time{}), builtinTriggers, nil) {
				got = append(got, r.prime(wf))
			}
			if strings.Join(got, " ") != c.want {
				t.Errorf("a story %s, %s: reasons %q, want %q", how, c.name, got, c.want)
			}
		}
	}
}

// S-1063 criterion 3, ADR-0407 §4: a reply on a thread the orchestrator
// opened on a story that is then done queues no reason, and once the window
// has passed no run starts for it.
func TestAReplyOnAFinishedStorysThreadDoesNotStartTheOrchestrator(t *testing.T) {
	lab := newOrchestrateLab(t)
	lab.history()
	base := time.Now().UTC().Truncate(time.Second)
	on := lab.backlog("Asked", nil)
	first := lab.firstRun(base)
	th := ownerReasonOpen(t, lab.repo, on, workitem.ActivityOrchestrator, base.Add(time.Second))
	finishedStoryAs(t, lab.repo, on, workitem.Done)
	ownerReasonReply(t, lab.repo, th, "alex", base.Add(2*time.Second), false)
	lab.at = base.Add(3 * time.Second)
	lab.look()
	if got := noStartQueuedThreads(lab); len(got) != 0 {
		t.Fatalf("queued %v, want no reason for the reply on %s", got, th)
	}
	lab.at = base.Add(3*time.Second + manifest.DefaultCoalesce)
	lab.look()
	if r := lab.orchestrator(); r.Session != first.Session {
		t.Errorf("started for a reply on a done story's thread: %+v, reasons %q", r, lab.reasonsGiven(r.PID))
	}
}

// noStartOrchestratorReply has the lab's orchestrator turned on and its
// first run ended at base, opens a thread by it on a backlog story a second
// later, as history, has the operator reply on it two seconds after base,
// and looks at three, which queues the reply; it returns the first run, the
// thread, and when the reply's reason is due.
func noStartOrchestratorReply(lab *orchestrateLab, base time.Time, before func()) (first *AgentRun, thread string, due time.Time) {
	lab.t.Helper()
	lab.history()
	on := lab.backlog("Asked", nil)
	first = lab.firstRun(base)
	thread = ownerReasonOpen(lab.t, lab.repo, on, workitem.ActivityOrchestrator, base.Add(time.Second))
	before()
	ownerReasonReply(lab.t, lab.repo, thread, "alex", base.Add(2*time.Second), false)
	lab.at = base.Add(3 * time.Second)
	lab.look()
	if got := noStartQueuedThreads(lab); len(got) != 1 || got[0] != thread {
		lab.t.Fatalf("queued %v, want the reply on %s", got, thread)
	}
	return first, thread, base.Add(3*time.Second + manifest.DefaultCoalesce)
}

// noStartQueuedThreads are the threads of the reasons the orchestrator's
// queue holds.
func noStartQueuedThreads(lab *orchestrateLab) []string {
	var out []string
	for _, r := range lab.o.Dir.reasonQueue(lab.root).Reasons {
		if r.Kind == inbox.Thread {
			out = append(out, r.ID)
		}
	}
	return out
}

// S-1063 criterion 4, ADR-0407 §4: an orchestrator whose harness is named
// nowhere is not started for a reply to its thread: the failure is recorded
// once, as any start it cannot make is, and the reply's reason stays queued,
// awaiting it, logged once over two looks with the thread, the harness, and
// why. Once its harness resolves, the next look starts it for the reply,
// named in FLAI_REASONS.
func TestAReplyToAnOrchestratorWhoseHarnessIsMissingStaysQueuedAndLogsIt(t *testing.T) {
	lab := newOrchestrateLab(t)
	base := time.Now().UTC().Truncate(time.Second)
	var restore func()
	first, th, due := noStartOrchestratorReply(lab, base, func() {
		restore = noStartManifest(lab.agentLab, "orchestration:\n  agent:\n    harness: nowhere\n")
	})
	for _, lab.at = range []time.Time{due, due.Add(orchestrateRetry)} {
		lab.look()
	}
	if r := lab.orchestrator(); r.live() || r.Session == first.Session || r.Outcome != OutcomeFailed {
		t.Fatalf("the orchestrator's run = %+v, want the start it could not make recorded failed", r)
	}
	if got := noStartQueuedThreads(lab); len(got) != 1 || got[0] != th {
		t.Errorf("queued %v, want the reply on %s kept", got, th)
	}
	if n := ownerReasonLogged(lab.agentLab, "orchestrator not started for replies", "threads="+th); n != 1 || !strings.Contains(lab.logText(), "nowhere") {
		t.Errorf("two looks logged the reply %d times; want once, naming the thread and the harness:\n%s", n, lab.logText())
	}
	restore()
	lab.at = due.Add(2 * orchestrateRetry)
	lab.look()
	run := lab.orchestrator()
	if !run.live() && run.Outcome == OutcomeFailed {
		t.Fatalf("not started once its harness resolves: %+v", run)
	}
	want := "thread " + th + " awaits the orchestrator: Which way"
	if got := lab.reasonsGiven(run.PID); strings.Join(got, "\n") != want {
		t.Errorf("FLAI_REASONS = %q, want %q", got, want)
	}
	lab.ended(run.Session)
	if got := noStartQueuedThreads(lab); len(got) != 0 {
		t.Errorf("the run left %v queued", got)
	}
}

// S-1063 criterion 4, ADR-0407 §4: while the budget state holds the
// orchestrator's provider, a reply to its thread starts nothing and records
// nothing, its reason stays queued, and the hold is logged once over two
// looks; once the hold clears, the next look starts it for the reply, once.
func TestAReplyToTheOrchestratorWaitsForAHeldProviderAndStartsOnceItClears(t *testing.T) {
	lab := newOrchestrateLab(t)
	base := time.Now().UTC().Truncate(time.Second)
	first, th, due := noStartOrchestratorReply(lab, base, func() { lab.budgetHeldOn(harness.Command, anHour()) })
	for _, lab.at = range []time.Time{due, due.Add(orchestrateRetry)} {
		lab.look()
	}
	if r := lab.orchestrator(); r.Session != first.Session {
		t.Fatalf("started while held: %+v", r)
	}
	if got := noStartQueuedThreads(lab); len(got) != 1 || got[0] != th {
		t.Errorf("queued %v, want the reply on %s kept", got, th)
	}
	if n := strings.Count(lab.logText(), `msg="orchestrator start held"`); n != 1 {
		t.Errorf("the hold was logged %d times, want once:\n%s", n, lab.logText())
	}
	lab.budgetCleared()
	lab.at = due.Add(2 * orchestrateRetry)
	lab.look()
	run := lab.orchestrator()
	if run.Session == first.Session {
		t.Fatalf("not started once the hold cleared: %+v", run)
	}
	if got := lab.reasonsGiven(run.PID); len(got) != 1 || !strings.Contains(got[0], "thread "+th) {
		t.Errorf("FLAI_REASONS = %q, want the reply on %s", got, th)
	}
	lab.ended(run.Session)
	lab.at = due.Add(time.Hour)
	lab.look()
	if r := lab.orchestrator(); r.Session != run.Session {
		t.Errorf("the reply started a second run: %+v", r)
	}
}
