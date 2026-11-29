package inbox

import (
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// catchUp is CatchUp for agent at the fixture's clock.
func (f *fixture) catchUp(t *testing.T, agent string) ([]Event, int) {
	t.Helper()
	items, err := f.repo.List(true)
	if err != nil {
		t.Fatal(err)
	}
	events, omitted, err := CatchUp(f.repo, Reader{Agent: agent}, "", false, f.clock, items)
	if err != nil {
		t.Fatal(err)
	}
	return events, omitted
}

// appendAt appends e stamped at.
func (f *fixture) appendAt(t *testing.T, e LoggedEvent, at time.Time) {
	t.Helper()
	e.At = at.Format(workitem.TimeFormat)
	if err := AppendEvent(f.repo, e); err != nil {
		t.Fatal(err)
	}
}

// ADR-0211 §4: each kind appended to the log is reported once through
// CatchUp, with its fields and in words, to every reader whoever caused it,
// and not again once the cursor has passed it.
func TestALoggedEventIsReportedOnceWithItsFields(t *testing.T) {
	f := setup(t)
	f.catchUp(t, "orchestrator") // the first look sets the cursor
	f.clock = t0.Add(10 * time.Minute)
	at := t0.Add(5 * time.Minute)
	f.appendAt(t, PlannedEvent(f.story.ID, workitem.Story, "Story", "planner-"+f.story.ID, []string{"T-0001", "T-0002"}), at)
	f.appendAt(t, ReadyEmptyEvent(1, 3, 5, "flai serve"), at.Add(time.Second))
	f.appendAt(t, ReleaseDueEvent(f.story.ID, "Story", "orchestrator", "not met: 1 of 3 stories", "met: 3 of 3 stories"), at.Add(2*time.Second))

	events, omitted := f.catchUp(t, "orchestrator")
	if len(events) != 3 || omitted != 0 {
		t.Fatalf("one event of each kind, the orchestrator's own acceptance too: %+v, %d omitted", events, omitted)
	}
	want := []struct {
		kind, to, summary string
		fields            map[string]string
	}{
		{Planned, "T-0001,T-0002", f.story.ID + " Story was planned by planner-" + f.story.ID + ": wrote T-0001, T-0002. A story's agent may let it pass", nil},
		{ReadyEmpty, "1", "the ready column holds 1 story, below the in-progress room of 3 (limit 5). A story's agent may let it pass", map[string]string{FieldRoom: "3", FieldLimit: "5"}},
		{ReleaseDue, "", f.story.ID + " Story's acceptance by orchestrator changed what flai release --evaluate answers: it answered not met: 1 of 3 stories and now answers met: 3 of 3 stories. A story's agent may let it pass", map[string]string{FieldBefore: "not met: 1 of 3 stories", FieldAfter: "met: 3 of 3 stories"}},
	}
	for i, w := range want {
		e := events[i]
		if e.Kind != w.kind || e.To != w.to || e.Summary != w.summary || fmt.Sprint(e.Fields) != fmt.Sprint(w.fields) {
			t.Errorf("event %d: got %+v, want %+v", i, e, w)
		}
	}
	if again, omitted := f.catchUp(t, "orchestrator"); len(again) != 0 || omitted != 0 {
		t.Errorf("told once: %+v, %d omitted", again, omitted)
	}
}

// A logged event stamped with the second the cursor stands at, after the
// reader looked in it, is news; the same line is not told again.
func TestALoggedEventInTheCursorsSecondIsToldOnce(t *testing.T) {
	f := setup(t)
	f.catchUp(t, "claude")
	f.clock = t0.Add(10 * time.Minute)
	f.catchUp(t, "claude") // the cursor stands at this second
	f.appendAt(t, ReadyEmptyEvent(0, 2, 2, "flai serve"), f.clock)
	if events, _ := f.catchUp(t, "claude"); len(events) != 1 || events[0].Kind != ReadyEmpty {
		t.Fatalf("the event in the cursor's second: %+v", events)
	}
	if events, _ := f.catchUp(t, "claude"); len(events) != 0 {
		t.Errorf("told once: %+v", events)
	}
}

// The logged events count under MaxEvents with the rest, the newest kept.
func TestLoggedEventsCountUnderTheCapWithTheOthers(t *testing.T) {
	f := setup(t)
	f.catchUp(t, "claude")
	f.clock = t0.Add(time.Hour)
	for i := range MaxEvents - 5 {
		s := f.storyIn(t, fmt.Sprintf("Story %d", i), []string{"docs"})
		if _, err := f.repo.Transition(s, workitem.Ready, "alex", "", t0.Add(time.Minute+time.Duration(i)*time.Second)); err != nil {
			t.Fatal(err)
		}
	}
	// ten events of the log, all newer than the moves
	for i := range 10 {
		f.appendAt(t, PlannedEvent(f.story.ID, workitem.Story, "Story", "planner", []string{fmt.Sprintf("T-%04d", i+1)}), t0.Add(30*time.Minute+time.Duration(i)*time.Second))
	}
	events, omitted := f.catchUp(t, "claude")
	if len(events) != MaxEvents || omitted != 5 {
		t.Fatalf("%d moves and 10 logged events, capped at %d: %d listed, %d omitted", MaxEvents-5, MaxEvents, len(events), omitted)
	}
	planned := 0
	for _, e := range events {
		if e.Kind == Planned {
			planned++
		}
	}
	if planned != 10 || events[len(events)-1].To != "T-0010" || events[0].Kind != workitem.Moved {
		t.Errorf("the newest kept, every logged event among them: %d planned, first %+v, last %+v", planned, events[0], events[len(events)-1])
	}
}

// Several writers append at once without breaking a line, and a line that
// does not parse, or lacks its time, kind, or ID, is passed over.
func TestTheEventLogKeepsEveryWritersLineAndSkipsWhatItCannotRead(t *testing.T) {
	f := setup(t)
	var wg sync.WaitGroup
	for i := range 20 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := AppendEvent(f.repo, PlannedEvent(fmt.Sprintf("S-%04d", i+1), workitem.Story, strings.Repeat("long title ", 100), "planner", []string{"T-0001"})); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	file, err := os.OpenFile(EventsPath(f.repo), os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := file.WriteString("not json\n{\"kind\":\"planned\",\"id\":\"S-0099\"}\n"); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	got := LoggedEvents(f.repo)
	if len(got) != 20 {
		t.Fatalf("every writer's line and nothing else: %d", len(got))
	}
	for _, e := range got {
		if _, err := time.Parse(workitem.TimeFormat, e.At); err != nil {
			t.Errorf("an event appended without a time is stamped: %+v", e)
		}
	}
}

// Describe says each logged kind from the change alone.
func TestDescribeSaysALoggedKindWithoutItsFields(t *testing.T) {
	for _, tc := range []struct {
		c    workitem.Change
		want string
	}{
		{workitem.Change{ID: "S-0001", Title: "Plan me", Kind: Planned, By: "planner-S-0001", To: "T-0001"}, "S-0001 Plan me was planned by planner-S-0001: wrote T-0001. A story's agent may let it pass"},
		{workitem.Change{ID: "board", Title: "ready column", Kind: ReadyEmpty, By: "flai serve", To: "0"}, "the ready column holds 0 stories, below the in-progress room. A story's agent may let it pass"},
		{workitem.Change{ID: "S-0002", Title: "Accept me", Kind: ReleaseDue, By: "alex"}, "S-0002 Accept me's acceptance by alex changed what flai release --evaluate answers: run it to see what it answers now. A story's agent may let it pass"},
	} {
		if got := Describe(tc.c); got != tc.want {
			t.Errorf("Describe(%s):\n got %s\nwant %s", tc.c.Kind, got, tc.want)
		}
	}
}

// ADR-0229 §4: a verified event says whose close-out came to what, at which
// step, in how long, whether the record answered it, its job, and its head;
// from the change alone, whose close-out came to what.
func TestAVerifiedEventSaysTheCloseOutsVerdict(t *testing.T) {
	t.Parallel()
	ran := VerifiedEvent("S-0007", "Close me", "flai serve", Verification{Job: "S-0007-20261031T090000Z", Commit: "0123456789abcdef", Verdict: "stopped", StoppedAt: "go-test", Duration: 4*time.Minute + 12*time.Second + 300*time.Millisecond})
	recorded := VerifiedEvent("S-0007", "Close me", "flai serve", Verification{Commit: "0123456789abcdef", Verdict: "passed", Recorded: true})
	for _, tc := range []struct {
		e    LoggedEvent
		want string
	}{
		{ran, "S-0007 Close me's close-out stopped at go-test in 4m12s (job S-0007-20261031T090000Z); head 0123456789ab"},
		{recorded, "S-0007 Close me's close-out passed, answered from the verify record; head 0123456789ab"},
	} {
		c := tc.e.Change()
		if got := describeLogged(c, tc.e.Fields); got != tc.want {
			t.Errorf("describeLogged:\n got %s\nwant %s", got, tc.want)
		}
	}
	if ran.To != "stopped" || ran.Type != workitem.Story || ran.Fields[FieldDuration] != "4m12s" || ran.Fields[FieldRecorded] != "false" || recorded.Fields[FieldDuration] != "" {
		t.Errorf("the events: %+v %+v", ran, recorded)
	}
	if got, want := Describe(ran.Change()), "S-0007 Close me's close-out stopped"; got != want {
		t.Errorf("Describe without fields: %q, want %q", got, want)
	}
}

// ADR-0292 §5: a kluster event says whose job of which kind ended how, at
// which step with which exit code, at which commit, its job, its log, and
// where the record is; from the change alone, whose job ended how.
func TestAKlusterEventSaysHowTheJobEnded(t *testing.T) {
	t.Parallel()
	code := 3
	failed := KlusterEvent("S-0660", "Deploy me", "flai serve", KlusterOutcome{Job: "S-0660-deploy-20261113T073353Z", Kind: "deploy", Commit: "0123456789abcdef", Outcome: "failed", FailedStep: "build", ExitCode: &code, Log: "/p/.flai-cache/kluster/logs/s-0660/build.log"})
	passed := KlusterEvent("S-0660", "Deploy me", "flai serve", KlusterOutcome{Job: "S-0660-teardown-20261113T080000Z", Kind: "teardown", Commit: "0123456789abcdef", Outcome: "passed"})
	for _, tc := range []struct {
		e    LoggedEvent
		want string
	}{
		{failed, "S-0660 Deploy me's kluster deploy failed at the build step with exit code 3 at 0123456789ab (job S-0660-deploy-20261113T073353Z); its log is /p/.flai-cache/kluster/logs/s-0660/build.log. flai kluster deployments shows the namespace's record"},
		{passed, "S-0660 Deploy me's kluster teardown passed at 0123456789ab (job S-0660-teardown-20261113T080000Z). flai kluster deployments shows the namespace's record"},
	} {
		if got := describeLogged(tc.e.Change(), tc.e.Fields); got != tc.want {
			t.Errorf("describeLogged:\n got %s\nwant %s", got, tc.want)
		}
	}
	if failed.To != "failed" || failed.Type != workitem.Story || failed.Fields[FieldExitCode] != "3" || failed.Fields[FieldKind] != "deploy" || passed.Fields[FieldExitCode] != "" || passed.Fields[FieldJob] != "S-0660-teardown-20261113T080000Z" {
		t.Errorf("the events: %+v %+v", failed, passed)
	}
	if got, want := Describe(failed.Change()), "S-0660 Deploy me's kluster job failed. flai kluster deployments shows the namespace's record"; got != want {
		t.Errorf("Describe without fields: %q, want %q", got, want)
	}
}

// ADR-0335 §3: a refused job's kluster event carries the reason it ran
// nothing, and says it, since a job flai serve asked for again has no asker
// to read its answer; any other outcome carries none.
func TestARefusedKlusterEventSaysWhy(t *testing.T) {
	t.Parallel()
	why := "S-0862 is review, and a story's agent asks for its namespace only while the story is in progress: move it to in-progress first."
	refused := KlusterEvent("S-0862", "Drain me", "flai serve", KlusterOutcome{Job: "S-0862-deploy-20261129T090000Z", Kind: "deploy", Outcome: "refused", Reason: why})
	if refused.Fields[FieldReason] != why || refused.To != "refused" {
		t.Fatalf("the refused event: %+v", refused)
	}
	want := "S-0862 Drain me's kluster deploy refused (job S-0862-deploy-20261129T090000Z): S-0862 is review, and a story's agent asks for its namespace only while the story is in progress: move it to in-progress first. flai kluster deployments shows the namespace's record"
	if got := describeLogged(refused.Change(), refused.Fields); got != want {
		t.Errorf("describeLogged:\n got %s\nwant %s", got, want)
	}
	passed := KlusterEvent("S-0862", "Drain me", "flai serve", KlusterOutcome{Job: "S-0862-deploy-20261129T090000Z", Kind: "deploy", Outcome: "passed"})
	if passed.Fields[FieldReason] != "" || strings.Contains(describeLogged(passed.Change(), passed.Fields), ": ") {
		t.Errorf("a passed event gives a reason: %+v", passed)
	}
}
