package metrics

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/mergequeue"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

const reworkOwner = "alex"

// reworkStory is a story whose transitions are steps, each "state@time",
// and whose Notes hold notes.
func reworkStory(id string, steps []string, notes ...string) *workitem.Item {
	it := &workitem.Item{ID: id, Type: workitem.Story, Body: "# " + id + "\n\n## Notes\n" + strings.Join(notes, "\n") + "\n"}
	for _, s := range steps {
		to, at, _ := strings.Cut(s, "@")
		it.Transitions = append(it.Transitions, workitem.Transition{To: to, At: at, By: "alex"})
		it.Status = to
	}
	return it
}

// job is a journal entry of a job of closeOutRoot's project, method and by,
// ended at at with outcome and verdict, duration ms (none when negative),
// and detail.
func job(method, by, at, outcome, verdict string, ms int64, detail string) JournalEntry {
	e := closeOutEntry(at, outcome, verdict, ms, detail)
	e.Method, e.By = method, by
	return e
}

// reworkWindow is week 41 to week 43 of 2026: from Monday 2026-10-05 to
// Wednesday 2026-10-21 at noon.
var (
	reworkStart = time.Date(2026, 10, 5, 0, 0, 0, 0, time.UTC)
	reworkNow   = time.Date(2026, 10, 21, 12, 0, 0, 0, time.UTC)
)

func reworkOf(t *testing.T, items []*workitem.Item, in reworkInputs) (*Rework, map[string]*ItemRework) {
	t.Helper()
	if in.owner == "" {
		in.owner = reworkOwner
	}
	return rework(baselineFlow, items, in, reworkStart, reworkNow)
}

func reworkJSON(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}

// ADR-0396 §3: a job that starts while its story is in review is a
// revalidation, counted by who asked and how it ended in the week of its
// end; one that started while the story was in progress, an answer from the
// record, and another project's are none. Its start is its started entry's,
// else its end less its duration.
func TestReworkCountsRevalidationsByWhoAskedAndHowTheyEnded(t *testing.T) {
	t.Parallel()
	s := reworkStory("S-0001", []string{"ready@2026-10-05T08:00:00Z", "in-progress@2026-10-05T08:30:00Z", "review@2026-10-05T10:00:00Z", "done@2026-10-07T12:00:00Z"})
	other := job(resolveJobMethod, "flai", "2026-10-05T11:00:00Z", "done", "passed", 1000, "S-0001 job o")
	other.Root = "/home/op/elsewhere"
	j := CloseOutJournal{Root: closeOutRoot, Entries: []JournalEntry{
		// its own close-out, in progress
		job(closeOutMethod, "agent-S-0001", "2026-10-05T09:30:00Z", "done", "passed", 1_800_000, "S-0001 job a: passed in 30m"),
		// started in progress, ended in review: not a revalidation
		job(closeOutMethod, "agent-S-0001", "2026-10-05T09:50:00Z", "started", "", -1, "S-0001 job b"),
		job(closeOutMethod, "agent-S-0001", "2026-10-05T10:20:00Z", "done", "passed", 60_000, "S-0001 job b: passed in 1m"),
		// four in review, one of each requester and verdict
		job(resolveJobMethod, "flai", "2026-10-05T11:10:00Z", "done", "passed", 600_000, "S-0001 job c: passed in 10m; stayed in review"),
		job(resolveJobMethod, "orchestrator", "2026-10-06T09:00:00Z", "failed", "stopped", 2_000, "S-0001 job d: stopped at rebase in 2s"),
		job(closeOutMethod, "alex", "2026-10-06T10:00:00Z", "failed", "failed", 300_000, "S-0001 job e: failed at go-test in 5m"),
		job(resolveJobMethod, "agent-S-0001", "2026-10-06T11:00:00Z", "started", "", -1, "S-0001 job f"),
		job(resolveJobMethod, "agent-S-0001", "2026-10-06T11:30:00Z", "failed", "interrupted", -1, "S-0001 job f: interrupted, flai serve stopped while it ran"),
		// answered from the record, and another project's
		job(closeOutMethod, "flai", "2026-10-06T12:00:00Z", "done", "passed", 5000, "from the record: S-0001's close-out passed at abc1234, run 2026-10-06T11:00:00Z"),
		other,
	}}
	rep, items := reworkOf(t, []*workitem.Item{s}, reworkInputs{journal: &j})
	wk := rep.Weeks[0]
	want := Revalidations{Total: 4, By: RequesterCounts{Flai: 1, Orchestrator: 1, Operator: 1, Agent: 1}, Outcome: OutcomeCounts{Passed: 1, Stopped: 1, Failed: 1, Interrupted: 1}}
	if wk.Revalidations == nil || *wk.Revalidations != want {
		t.Fatalf("week 41's revalidations are %s, want %s", reworkJSON(wk.Revalidations), reworkJSON(want))
	}
	if wk.Landed != 1 || wk.RevalidationsPerLanded == nil || *wk.RevalidationsPerLanded != 4 {
		t.Errorf("week 41 landed %d at %v per landed, want 1 at 4", wk.Landed, wk.RevalidationsPerLanded)
	}
	if wk.JobSeconds == nil || *wk.JobSeconds != 902 {
		t.Errorf("week 41's job seconds are %v, want 902", wk.JobSeconds)
	}
	if wk.Repeated == nil || !reflect.DeepEqual(*wk.Repeated, []RepeatedStory{{ID: "S-0001", Revalidations: 4}}) {
		t.Errorf("week 41's repeated are %s, want S-0001 with 4", reworkJSON(wk.Repeated))
	}
	if r := items["S-0001"]; r == nil || *r.Revalidations != 4 || *r.JobSeconds != 902 {
		t.Errorf("S-0001's rework is %s, want 4 revalidations and 902 job seconds", reworkJSON(r))
	}
	if w := rep.Weeks[1]; w.RevalidationsPerLanded != nil || w.Revalidations.Total != 0 {
		t.Errorf("week 42 is %s, want no revalidation and no per landed", reworkJSON(w))
	}
}

// ADR-0396 §3: the state job a story enters a state the acceptance leaves
// from with is no revalidation, but each later one of the same stretch is,
// and the first of the next stretch is the entry job again.
func TestReworkLeavesOutTheStateJobAStoryEntersReviewWith(t *testing.T) {
	t.Parallel()
	s := reworkStory("S-0002", []string{"in-progress@2026-10-05T08:00:00Z", "review@2026-10-05T10:00:00Z", "in-progress@2026-10-06T10:00:00Z", "review@2026-10-07T10:00:00Z"},
		"- 2026-10-06T10:00:00Z: moved to in-progress: the operator wants a change")
	entry := func(at, end, id string) []JournalEntry {
		return []JournalEntry{
			job(stateJobMethod, "flai", at, "started", "", -1, "S-0002 job "+id+" on entering review"),
			job(stateJobMethod, "flai", end, "done", "passed", 1000, "S-0002 job "+id+" on entering review: passed in 1s; stayed in its state"),
		}
	}
	var es []JournalEntry
	es = append(es, entry("2026-10-05T10:00:00Z", "2026-10-05T10:00:01Z", "a")...)
	es = append(es, entry("2026-10-05T12:00:00Z", "2026-10-05T12:00:01Z", "b")...)
	es = append(es, entry("2026-10-07T10:00:00Z", "2026-10-07T10:00:01Z", "c")...)
	j := CloseOutJournal{Root: closeOutRoot, Entries: es}
	rep, _ := reworkOf(t, []*workitem.Item{s}, reworkInputs{journal: &j})
	if got := rep.Weeks[0].Revalidations.Total; got != 1 {
		t.Errorf("week 41 counts %d revalidations, want 1, the restart of the first stretch", got)
	}
}

// ADR-0396 §4, §5: each send-back out of review is counted by its cause,
// read from its move note or from a conflict or queue log line of its story
// in the 60 seconds up to it, and its rework time runs to the story's next
// entry into review; one not back yet adds no time.
func TestReworkCountsSendBacksByCauseWithTheirReworkTime(t *testing.T) {
	t.Parallel()
	back := func(id string, reason string, returns bool) *workitem.Item {
		steps := []string{"in-progress@2026-10-05T08:00:00Z", "review@2026-10-05T10:00:00Z", "in-progress@2026-10-06T10:00:00Z"}
		if returns {
			steps = append(steps, "review@2026-10-06T11:00:00Z")
		}
		var notes []string
		if reason != "" {
			notes = append(notes, "- 2026-10-06T10:00:00Z: moved to in-progress: "+reason)
		}
		return reworkStory(id, steps, notes...)
	}
	items := []*workitem.Item{
		back("S-0010", "rebase and resolve job S-0010-x stopped on conflicts in a.go; sent back on TH-1", true),
		back("S-0011", "flai accept could not rebase story/S-0011 onto main", true),
		back("S-0012", "", true), // a conflict log line 30s before
		back("S-0013", "merge queue batch b1 failed at go-test with S-0013", true),
		back("S-0014", "", true), // a queue sent_back line 60s before
		back("S-0015", "flai serve's kluster deploy of S-0015 failed at build", true),
		back("S-0016", "flai serve's checks of S-0016 failed", true),
		back("S-0017", "pull request #3's required check ci failed", true),
		back("S-0018", "a reviewer requested changes on pull request #4", true),
		back("S-0019", "rebase and resolve job S-0019-x failed at go-test after a clean rebase", true),
		back("S-0020", "state job S-0020-x on entering review: failed at smoke", true),
		back("S-0021", "the operator wants a change", true),
		back("S-0022", "", false), // a conflict log line 61s before, and not back yet
	}
	sent := time.Date(2026, 10, 6, 10, 0, 0, 0, time.UTC)
	conflicts := []storygit.Conflict{
		{At: sent.Add(-30 * time.Second), Story: "S-12", Where: storygit.WhereResolve},
		{At: sent.Add(-61 * time.Second), Story: "S-0022", Where: storygit.WhereAccept},
		{At: sent.Add(-10 * time.Second), Story: "S-0021", Where: storygit.WhereTrial},
	}
	queue := []mergequeue.Event{{At: sent.Add(-60 * time.Second), Event: mergequeue.EventSentBack, Stories: []string{"S-0014"}}}
	rep, per := reworkOf(t, items, reworkInputs{conflicts: conflicts, queue: queue})
	wk := rep.Weeks[0]
	want := SentBackCauses{Total: 13, Conflict: 3, Queue: 2, Kluster: 2, Review: 2, Suite: 2, Hand: 2}
	if wk.SentBack == nil || *wk.SentBack != want {
		t.Fatalf("week 41's send-backs are %s, want %s", reworkJSON(wk.SentBack), reworkJSON(want))
	}
	if wk.ReworkSeconds != 12*3600 {
		t.Errorf("week 41's rework seconds are %d, want %d, twelve that came back an hour later", wk.ReworkSeconds, 12*3600)
	}
	if wk.Revalidations != nil || wk.JobSeconds != nil || wk.Repeated != nil || wk.RevalidationsPerLanded != nil {
		t.Errorf("week 41 is %s, want no revalidation figures without a journal", reworkJSON(wk))
	}
	if r := per["S-0022"]; r == nil || r.ReworkSeconds != 0 || r.SentBack.Hand != 1 || r.Revalidations != nil {
		t.Errorf("S-0022's rework is %s, want one hand send-back, no rework time, no revalidations", reworkJSON(r))
	}
	if r := per["S-0012"]; r == nil || r.SentBack.Conflict != 1 || r.ReworkSeconds != 3600 {
		t.Errorf("S-0012's rework is %s, want one conflict send-back of an hour", reworkJSON(r))
	}
}

// ADR-0396 §6: an event belongs to the ISO week that holds it, so one at the
// last second of a Sunday and one at Monday's first fall in two weeks, and
// a story with no event in the window has no rework.
func TestReworkCountsEachEventInTheWeekThatHoldsIt(t *testing.T) {
	t.Parallel()
	s := reworkStory("S-0030", []string{"in-progress@2026-10-05T08:00:00Z", "review@2026-10-05T10:00:00Z", "in-progress@2026-10-11T23:59:59Z", "review@2026-10-12T00:00:00Z"})
	quiet := reworkStory("S-0031", []string{"in-progress@2026-10-05T08:00:00Z"})
	j := CloseOutJournal{Root: closeOutRoot, Entries: []JournalEntry{
		job(resolveJobMethod, "flai", "2026-10-11T23:59:59Z", "done", "passed", 1000, "S-0030 job a: passed in 1s"),
		job(resolveJobMethod, "flai", "2026-10-12T00:00:30Z", "done", "passed", 1000, "S-0030 job b: passed in 1s"),
	}}
	rep, per := reworkOf(t, []*workitem.Item{s, quiet}, reworkInputs{journal: &j})
	if got := []int{rep.Weeks[0].Revalidations.Total, rep.Weeks[1].Revalidations.Total}; !reflect.DeepEqual(got, []int{1, 1}) {
		t.Errorf("weeks 41 and 42 count %v revalidations, want [1 1]", got)
	}
	if got := []int{rep.Weeks[0].SentBack.Total, rep.Weeks[1].SentBack.Total}; !reflect.DeepEqual(got, []int{1, 0}) {
		t.Errorf("weeks 41 and 42 count %v send-backs, want [1 0]", got)
	}
	if rep.Weeks[0].ReworkSeconds != 1 {
		t.Errorf("week 41's rework seconds are %d, want 1", rep.Weeks[0].ReworkSeconds)
	}
	if per["S-0031"] != nil {
		t.Errorf("S-0031 has rework %s, want none", reworkJSON(per["S-0031"]))
	}
	if got := rep.Weeks[0].Start + " " + rep.Weeks[0].Week; got != "2026-10-05 2026-W41" {
		t.Errorf("the first week is %s, want 2026-10-05 2026-W41", got)
	}
}

// ADR-0396 §3, §5: a merge queue run is a validation of each story it holds,
// asked for by whoever enqueued the story, starting at its batch's built
// line or, for a step, the batch's line before it; its time counts once in
// its week and is shared evenly among its stories.
func TestReworkCountsTheQueuesRunsOncePerStory(t *testing.T) {
	t.Parallel()
	a := reworkStory("S-0040", []string{"in-progress@2026-10-05T08:00:00Z", "review@2026-10-05T10:00:00Z"})
	b := reworkStory("S-0041", []string{"in-progress@2026-10-05T08:00:00Z", "review@2026-10-05T10:00:00Z"})
	at := parseTime
	no, yes := false, true
	queue := []mergequeue.Event{
		{At: at("2026-10-06T09:00:00Z"), Event: mergequeue.EventEnqueued, Stories: []string{"S-0040"}, By: reworkOwner},
		{At: at("2026-10-06T09:00:00Z"), Event: mergequeue.EventEnqueued, Stories: []string{"S-0041"}, By: "orchestrator"},
		{At: at("2026-10-06T10:00:00Z"), Event: mergequeue.EventBatchBuilt, Batch: "b1", Stories: []string{"S-0040", "S-0041"}},
		{At: at("2026-10-06T10:20:00Z"), Event: mergequeue.EventVerified, Batch: "b1", Stories: []string{"S-0040", "S-0041"}, Passed: &no},
		{At: at("2026-10-06T10:20:00Z"), Event: mergequeue.EventBisected, Batch: "b1", Stories: []string{"S-0040", "S-0041"}},
		{At: at("2026-10-06T10:30:00Z"), Event: mergequeue.EventStepVerified, Batch: "b1", Stories: []string{"S-0040"}, Passed: &yes, Step: 1},
	}
	j := CloseOutJournal{Root: closeOutRoot}
	rep, per := reworkOf(t, []*workitem.Item{a, b}, reworkInputs{journal: &j, queue: queue})
	wk := rep.Weeks[0]
	want := Revalidations{Total: 3, By: RequesterCounts{Operator: 2, Orchestrator: 1}, Outcome: OutcomeCounts{Passed: 1, Failed: 2}}
	if *wk.Revalidations != want {
		t.Errorf("week 41's revalidations are %s, want %s", reworkJSON(wk.Revalidations), reworkJSON(want))
	}
	if *wk.JobSeconds != 1800 {
		t.Errorf("week 41's job seconds are %d, want 1800, the batch's 20m and the step's 10m once each", *wk.JobSeconds)
	}
	if *per["S-0040"].JobSeconds != 1200 || *per["S-0041"].JobSeconds != 600 {
		t.Errorf("job seconds are S-0040 %d and S-0041 %d, want 1200 and 600", *per["S-0040"].JobSeconds, *per["S-0041"].JobSeconds)
	}
}

// ADR-0396 §6: the stories landed in a week with three or more
// revalidations over their whole history are repeated, most first, then by
// ID; one with two is not.
func TestReworkListsTheStoriesLandedAfterThreeOrMoreRevalidations(t *testing.T) {
	t.Parallel()
	steps := []string{"in-progress@2026-09-28T08:00:00Z", "review@2026-09-28T10:00:00Z", "done@2026-10-08T10:00:00Z"}
	var items []*workitem.Item
	var es []JournalEntry
	for id, n := range map[string]int{"S-0050": 3, "S-0051": 4, "S-0052": 3, "S-0053": 2} {
		items = append(items, reworkStory(id, steps))
		for i := range n {
			// the first before the window: it still counts towards repeated
			day := []string{"2026-10-01", "2026-10-06", "2026-10-07", "2026-10-07"}[i]
			es = append(es, job(resolveJobMethod, "flai", day+"T12:00:00Z", "done", "passed", 1000, id+" job x"+itoa(i)))
		}
	}
	j := CloseOutJournal{Root: closeOutRoot, Entries: es}
	rep, _ := reworkOf(t, items, reworkInputs{journal: &j})
	want := []RepeatedStory{{ID: "S-0051", Revalidations: 4}, {ID: "S-0050", Revalidations: 3}, {ID: "S-0052", Revalidations: 3}}
	if got := rep.Weeks[0].Repeated; got == nil || !reflect.DeepEqual(*got, want) {
		t.Errorf("week 41's repeated are %s, want %s", reworkJSON(got), reworkJSON(want))
	}
	if got := rep.Weeks[1].Repeated; got == nil || len(*got) != 0 {
		t.Errorf("week 42's repeated are %s, want an empty list", reworkJSON(got))
	}
}

// ADR-0396 §7: a source that cannot be read leaves out the values it feeds,
// never 0, and keeps landed and rework seconds, read from the transitions.
func TestReworkLeavesOutWhatAnUnreadableSourceFeeds(t *testing.T) {
	t.Parallel()
	s := reworkStory("S-0060", []string{"in-progress@2026-10-05T08:00:00Z", "review@2026-10-05T10:00:00Z", "in-progress@2026-10-06T10:00:00Z", "review@2026-10-06T11:00:00Z", "done@2026-10-07T10:00:00Z"})
	j := CloseOutJournal{Root: closeOutRoot, Entries: []JournalEntry{
		job(resolveJobMethod, "flai", "2026-10-05T12:00:00Z", "done", "passed", 1000, "S-0060 job a"),
	}}
	cases := []struct {
		name                    string
		in                      reworkInputs
		revalidated, causesRead bool
	}{
		{"all read", reworkInputs{journal: &j}, true, true},
		{"no journal", reworkInputs{}, false, true},
		{"conflict log unreadable", reworkInputs{journal: &j, conflictsBroken: true}, true, false},
		{"queue log unreadable", reworkInputs{journal: &j, queueBroken: true}, false, false},
	}
	for _, c := range cases {
		rep, per := reworkOf(t, []*workitem.Item{s}, c.in)
		wk, r := rep.Weeks[0], per["S-0060"]
		if wk.Landed != 1 || wk.ReworkSeconds != 3600 || r == nil || r.ReworkSeconds != 3600 {
			t.Errorf("%s: week 41 is %s and S-0060 %s, want 1 landed and 3600 rework seconds", c.name, reworkJSON(wk), reworkJSON(r))
			continue
		}
		if got := wk.Revalidations != nil && wk.JobSeconds != nil && wk.Repeated != nil && wk.RevalidationsPerLanded != nil && r.Revalidations != nil && r.JobSeconds != nil; got != c.revalidated {
			t.Errorf("%s: week 41 is %s and S-0060 %s, want revalidation figures %v", c.name, reworkJSON(wk), reworkJSON(r), c.revalidated)
		}
		if got := wk.SentBack != nil && r.SentBack != nil; got != c.causesRead {
			t.Errorf("%s: week 41's send-backs are %s and S-0060's %s, want present %v", c.name, reworkJSON(wk.SentBack), reworkJSON(r.SentBack), c.causesRead)
		}
	}
}

// ADR-0396 §6: Compute reports rework always, and each story's in its item,
// from the options' journal, owner, and logs.
func TestComputeReportsReworkAndEachStorysRework(t *testing.T) {
	t.Parallel()
	s := reworkStory("S-0070", []string{"in-progress@2026-10-05T08:00:00Z", "review@2026-10-05T10:00:00Z", "done@2026-10-07T10:00:00Z"})
	s.Created = "2026-10-05T07:00:00Z"
	j := CloseOutJournal{Root: closeOutRoot, Entries: []JournalEntry{
		job(resolveJobMethod, reworkOwner, "2026-10-06T12:00:00Z", "done", "passed", 2000, "S-0070 job a"),
	}}
	rep := Compute([]*workitem.Item{s}, Options{Now: reworkNow, Since: reworkNow.Sub(reworkStart), CloseOuts: &j, Owner: reworkOwner})
	if rep.Rework == nil || len(rep.Rework.Weeks) != 3 || rep.Rework.Weeks[0].Revalidations.By.Operator != 1 {
		t.Fatalf("rework is %s, want three weeks with one revalidation the operator asked for", reworkJSON(rep.Rework))
	}
	if len(rep.Items) != 1 || rep.Items[0].Rework == nil || *rep.Items[0].Rework.Revalidations != 1 || *rep.Items[0].Rework.JobSeconds != 2 {
		t.Errorf("S-0070's rework is %s, want one revalidation of 2 seconds", reworkJSON(rep.Items))
	}
	if b, _ := json.Marshal(Compute(nil, Options{Now: reworkNow})); !strings.Contains(string(b), `"rework":{"weeks":[`) {
		t.Errorf("a report with no items gives %s, want a rework section", b)
	}
}
