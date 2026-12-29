package workitem

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/workflow"
)

// S-0087, found in T-0318's end-to-end review: acceptance archives a story
// the moment it merges, and the done column used to drop every archived
// item without exception, so a story could never be seen there before it
// was published, which is exactly the state the operator asked to be able
// to see. A done, archived story named in pendingPublish stays on the done
// column; one not named there, or archived under any other status, does not.
func TestArchivedDoneStoryStaysUntilPublished(t *testing.T) {
	items := []*Item{
		{ID: "S-0001", Type: Story, Title: "Waiting", Status: Done, Archived: true},
		{ID: "S-0002", Type: Story, Title: "Published", Status: Done, Archived: true},
		{ID: "S-0003", Type: Story, Title: "Cancelled but named anyway", Status: Cancelled, Archived: true},
		{ID: "S-0004", Type: Story, Title: "Not done", Status: InProgress},
	}
	board := &Board{}
	pending := map[string]bool{"S-0001": true, "S-0003": true}
	now := time.Date(2026, 9, 21, 12, 0, 0, 0, time.UTC)

	v := NewBoardView(items, board, now, false, pending, nil)
	got := ids(v.Columns[Done])
	if len(got) != 1 || got[0] != "S-0001" {
		t.Errorf("done column: %v", got)
	}
	if !v.Columns[Done][0].Archived {
		t.Error("the card says it is archived, so the dashboard can tell it is there only while pending (S-0174)")
	}
	if len(v.Columns[Cancelled]) != 0 {
		t.Error("pendingPublish names a cancelled item too, but only a done one may stay")
	}

	// nothing named as pending: the old behaviour, nothing archived shows
	if v := NewBoardView(items, board, now, false, nil, nil); len(v.Columns[Done]) != 0 || v.Unpublished != nil {
		t.Errorf("no pending map: %v, unpublished %v", ids(v.Columns[Done]), v.Unpublished)
	}
}

// S-0195, ADR-0067: the view lists what is accepted and not yet published,
// every ID pendingPublish names, in order, for whoever publishes.
func TestBoardViewListsWhatIsUnpublished(t *testing.T) {
	items := []*Item{{ID: "S-0002", Type: Story, Title: "Accepted", Status: Done, Archived: true}}
	pending := map[string]bool{"S-0009": true, "S-0002": true, "S-0005": false}
	v := NewBoardView(items, &Board{}, time.Now(), false, pending, nil)
	if got := v.Unpublished; len(got) != 2 || got[0] != "S-0002" || got[1] != "S-0009" {
		t.Errorf("unpublished: %v", got)
	}
}

// S-0201: a story an agent wrote and the operator has not finalized carries
// draft on its card, so the dashboard can mark it; any other card leaves the
// key out, and only a story is ever a draft.
func TestADraftStorysCardSaysSo(t *testing.T) {
	items := []*Item{
		{ID: "S-0001", Type: Story, Title: "Drafted", Status: Backlog, Draft: true},
		{ID: "S-0002", Type: Story, Title: "Finalized", Status: Backlog},
		{ID: "E-0001", Type: Epic, Title: "Not a story", Status: Backlog, Draft: true},
	}
	v := NewBoardView(items, &Board{}, time.Now(), true, nil, nil)
	cards := map[string]BoardCard{}
	for _, c := range v.Columns[Backlog] {
		cards[c.ID] = c
	}
	for _, tc := range []struct {
		id    string
		draft bool
	}{
		{"S-0001", true},
		{"S-0002", false},
		{"E-0001", false},
	} {
		c, ok := cards[tc.id]
		if !ok {
			t.Fatalf("%s: no card in %v", tc.id, ids(v.Columns[Backlog]))
		}
		if c.Draft != tc.draft {
			t.Errorf("%s: draft %v, want %v", tc.id, c.Draft, tc.draft)
		}
		data, err := json.Marshal(c)
		if err != nil {
			t.Fatalf("%s: marshal: %v", tc.id, err)
		}
		if got := strings.Contains(string(data), `"draft":true`); got != tc.draft {
			t.Errorf("%s: JSON %s", tc.id, data)
		}
		if !tc.draft && strings.Contains(string(data), `"draft"`) {
			t.Errorf("%s: a card that is not a draft has a draft key: %s", tc.id, data)
		}
	}
}

// S-0338: flai board --json gives a ready card held on overlap alone the
// conversation in which flai asked its holding story's agent about the hold,
// and leaves asked out of a held card no one was asked about and of one asked
// only before it last entered ready, or in a closed conversation; it gives a
// card started on a share the shared paths, the split, and the conversation,
// and none once the share has ended.
func TestBoardCardsNameTheAskAndTheShare(t *testing.T) {
	r := newProject(t)
	readyAt := func(id, at string, touches ...string) *Item {
		s := claimed(id, Ready, touches...)
		s.Transitions = []Transition{{To: Ready, At: at, By: "test"}}
		return s
	}
	items := []*Item{
		claimed("S-0001", InProgress, "flai/cmd"),
		claimed("S-0002", InProgress, "docs"),
		claimed("S-0003", InProgress, "flaiover/src/lib", "flaiover/src/routes"),
		readyAt("S-0007", "2026-10-08T09:00:00Z", "flai/cmd/serve"),        // asked
		readyAt("S-0008", "2026-10-08T09:00:00Z", "docs/users"),            // asked before it last entered ready
		readyAt("S-0009", "2026-10-08T09:00:00Z", "flai/cmd/board.go"),     // not asked
		readyAt("S-0006", "2026-10-08T09:00:00Z", "flaiover/src/lib/x.ts"), // asked in a closed conversation
		claimed("S-0005", InProgress, "flaiover/src/routes"),               // started on a share
	}
	writeConversationBody(t, r, "MS-0001-ask.md", "id: MS-0001\nfrom: S-0007\nto: S-0001\nstatus: open\n",
		askEntry("2026-10-08T08:00:00Z", "S-0007")+askEntry("2026-10-08T10:00:00Z", "S-0007"))
	writeConversationBody(t, r, "MS-0002-ask.md", "id: MS-0002\nfrom: S-0002\nto: S-0008\nstatus: open\n",
		askEntry("2026-10-08T08:00:00Z", "S-0008"))
	writeConversationBody(t, r, "MS-0003-closed.md", "id: MS-0003\nfrom: S-0006\nto: S-0003\nstatus: closed\n",
		askEntry("2026-10-08T10:00:00Z", "S-0006"))
	shares := "shares:\n  - holder: S-0003\n    held: S-0005\n    paths: [flaiover/src/routes]\n    split: \"S-0005 adds the page; S-0003 keeps the layout\"\n    by: agent\n    at: " + shareAt + "\n"
	writeConversationBody(t, r, "MS-0004-share.md", "id: MS-0004\nfrom: S-0005\nto: S-0003\nstatus: open\n"+shares,
		askEntry("2026-10-08T09:30:00Z", "S-0005"))

	cards := func() map[string]BoardCard {
		v := NewBoardView(items, &Board{}, time.Now(), false, nil, r.Holds(items))
		out := map[string]BoardCard{}
		for _, col := range v.Columns {
			for _, c := range col {
				out[c.ID] = c
			}
		}
		return out
	}
	asJSON := func(v any) string {
		data, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	got := cards()
	for id, want := range map[string]string{
		"S-0007": `[{"by":"S-0001","conversation":"MS-0001","at":"2026-10-08T10:00:00Z"}]`,
		"S-0008": "null",
		"S-0009": "null",
		"S-0006": "null",
	} {
		c := got[id]
		if c.Held == nil || c.Held.Code != HoldOverlap {
			t.Fatalf("%s: held = %+v", id, c.Held)
		}
		if a := asJSON(c.Held.Asked); a != want {
			t.Errorf("%s: asked = %s\nwant     %s", id, a, want)
		}
		if want == "null" && strings.Contains(asJSON(c), `"asked"`) {
			t.Errorf("%s: a card no one was asked about since it entered ready has an asked key: %s", id, asJSON(c))
		}
	}
	want := `[{"holder":"S-0003","held":"S-0005","paths":["flaiover/src/routes"],"split":"S-0005 adds the page; S-0003 keeps the layout","by":"agent","at":"` + shareAt + `","conversation":"MS-0004"}]`
	if s := asJSON(got["S-0005"].Shared); s != want {
		t.Errorf("shared = %s\nwant     %s", s, want)
	}
	for id, c := range got {
		if id != "S-0005" && strings.Contains(asJSON(c), `"shared"`) {
			t.Errorf("%s: shared on a card no share was made for: %s", id, asJSON(c))
		}
	}

	// the share ends when the story it was made for goes back to backlog
	// after it, and the card returned to ready names no share
	items[7].Status = Ready
	items[7].Transitions = []Transition{
		{To: Backlog, At: "2026-10-08T11:00:00Z", By: "test"},
		{To: Ready, At: "2026-10-08T11:30:00Z", By: "test"},
	}
	if c := cards()["S-0005"]; c.Shared != nil || strings.Contains(asJSON(c), `"shared"`) {
		t.Errorf("a share that ended is shown: %s", asJSON(c))
	}
}

func ids(cards []BoardCard) []string {
	out := make([]string, len(cards))
	for i, c := range cards {
		out[i] = c.ID
	}
	return out
}

// boardFlow is a workflow the board's tests run a case under: the board
// LoadBoard reads for a new project running it, with its default limits, and
// its name for each of the baseline's states.
type boardFlow struct {
	name  string
	board *Board
	state func(string) string
}

// boardFlows are the two workflows the board's tests run each case under:
// the baseline, and the fixture with in-progress renamed doing and testing
// added after it (S-0739).
func boardFlows(t *testing.T) []boardFlow {
	t.Helper()
	load := func(r *Repo) *Board {
		b, err := r.LoadBoard()
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	same := func(s string) string { return s }
	return []boardFlow{
		{"baseline", load(newProject(t)), same},
		{"fixture", load(withTestFlow(t, newProject(t))), inTestFlow},
	}
}

// storiesIn are n stories in state, numbered from first.
func storiesIn(first, n int, state string) []*Item {
	var out []*Item
	for i := range n {
		out = append(out, &Item{ID: fmt.Sprintf("S-%04d", first+i), Type: Story, Status: state})
	}
	return out
}

// S-0739, ADR-0301 §2: the view gives its columns in the workflow's order,
// each with its kind, its WIP limit, and whether it takes a limit and reads
// in the pull order, so a reader needs no list of states of its own; under
// the fixture the renamed and the added state are columns in their places.
// Review runs the cluster's steps under both, the fixture's file giving none
// of ADR-0312's keys (S-0814).
func TestBoardViewLanesAreTheWorkflowsColumns(t *testing.T) {
	baseline := []Lane{
		{Name: Backlog, Title: Backlog, Kind: "queue", Ordered: true, Initial: true},
		{Name: Ready, Title: Ready, Kind: "queue", WIPLimit: 5, TakesLimit: true, Ordered: true},
		{Name: InProgress, Title: InProgress, Kind: "active", WIPLimit: 2, TakesLimit: true},
		{Name: Review, Title: Review, Kind: "waiting", WIPLimit: 3, TakesLimit: true, Runs: &BoardRuns{Kluster: []string{workflow.KlusterDeploy, workflow.KlusterChecks}}},
		{Name: Done, Title: Done, Kind: "accepted"},
		{Name: Cancelled, Title: Cancelled, Kind: "cancelled"},
	}
	fixture := slices.Clone(baseline)
	fixture[2] = Lane{Name: fixtureDoing, Title: fixtureDoing, Kind: "active", WIPLimit: 2, TakesLimit: true}
	fixture = slices.Insert(fixture, 3, Lane{Name: fixtureTesting, Title: fixtureTesting, Kind: "active", WIPLimit: 2, TakesLimit: true})
	want := map[string][]Lane{"baseline": baseline, "fixture": fixture}
	for _, f := range boardFlows(t) {
		v := NewBoardView(nil, f.board, time.Now(), true, nil, nil)
		if !reflect.DeepEqual(v.Lanes, want[f.name]) {
			t.Errorf("%s: lanes\n%+v\nwant\n%+v", f.name, v.Lanes, want[f.name])
		}
	}

	// a column with no limit set shows none, and the JSON leaves out what a
	// column does not have
	b := &Board{WIPLimits: map[string]int{}}
	data, err := json.Marshal(NewBoardView(nil, b, time.Now(), true, nil, nil))
	if err != nil {
		t.Fatal(err)
	}
	if lanes := `"lanes":[{"name":"backlog","title":"backlog","kind":"queue","ordered":true,"initial":true},{"name":"ready","title":"ready","kind":"queue","takes_limit":true,"ordered":true},{"name":"in-progress","title":"in-progress","kind":"active","takes_limit":true},`; !strings.Contains(string(data), lanes) {
		t.Errorf("JSON:\n%s\nwant it to hold\n%s", data, lanes)
	}
}

// S-0753, ADR-0301 §3: the view gives the workflow's transitions in its
// order, each with its from, to, types, by, and effects as the workflow
// gives them, whether it needs a reason, and whether a person may make it
// from the board, so a reader needs no list of states, makers, or rules of
// its own; under the fixture the renamed and the added state's moves are
// there in their places.
func TestBoardViewTransitionsAreTheWorkflows(t *testing.T) {
	baseline := []string{
		"backlog > ready, epic story task, by anyone, commit",
		"ready > in-progress, epic story task, by anyone, pull",
		"in-progress > review, epic story task, by anyone",
		"review > done, epic story, by acceptance, accept",
		"review > done, task, by anyone",
		"in-progress > done, task, by anyone",
		"review > in-progress, epic story task, by anyone, send-back, reason",
		"in-progress > ready, epic story task, by anyone",
		"ready > backlog, epic story task, by anyone",
		"backlog ready in-progress > cancelled, epic story task, by anyone, cancel, reason",
		"review > cancelled, epic story task, by cascade, cancel, reason, not the operator's",
		"cancelled > backlog, epic story task, by anyone, reopen",
	}
	fixture := []string{
		"backlog > ready, epic story task, by anyone, commit",
		"ready > doing, epic story task, by anyone, pull",
		"doing > testing, epic story task, by anyone",
		"doing testing > review, epic story task, by anyone",
		"review > done, epic story, by acceptance, accept",
		"review > done, task, by anyone",
		"doing testing > done, task, by anyone",
		"review > doing, epic story task, by anyone, send-back, reason",
		"testing > doing, epic story task, by anyone",
		"doing > ready, epic story task, by anyone",
		"ready > backlog, epic story task, by anyone",
		"backlog ready doing testing > cancelled, epic story task, by anyone, cancel, reason",
		"review > cancelled, epic story task, by cascade, cancel, reason, not the operator's",
		"cancelled > backlog, epic story task, by anyone, reopen",
	}
	want := map[string][]string{"baseline": baseline, "fixture": fixture}
	for _, f := range boardFlows(t) {
		v := NewBoardView(nil, f.board, time.Now(), true, nil, nil)
		if got := moveLines(v.Transitions); !slices.Equal(got, want[f.name]) {
			t.Errorf("%s: transitions\n%s\nwant\n%s", f.name, strings.Join(got, "\n"), strings.Join(want[f.name], "\n"))
		}
		flow := f.board.Flow()
		if len(v.Transitions) != len(flow.Transitions) {
			t.Fatalf("%s: %d transitions, the workflow has %d", f.name, len(v.Transitions), len(flow.Transitions))
		}
		for i, m := range v.Transitions {
			w := flow.Transitions[i]
			if !slices.Equal(m.From, w.From) || m.To != w.To || !slices.Equal(m.Types, w.Types) || !slices.Equal(m.By, w.By) || !slices.Equal(m.Effects, w.Effects) {
				t.Errorf("%s: transition %d %+v, the workflow's %+v", f.name, i, m, w)
			}
		}
		// the view's lists are its own: changing one leaves the workflow
		v.Transitions[0].From[0] = "changed"
		if f.board.Flow().Transitions[0].From[0] == "changed" {
			t.Errorf("%s: the view shares the workflow's lists", f.name)
		}
	}

	// only a move a person may make is the operator's: agent and flai alone
	// are not; a reason-given at warn needs no reason; and the JSON gives
	// every list, empty when the workflow's is
	flow := workflow.Baseline()
	flow.Transitions = []workflow.Transition{
		{From: []string{Backlog}, To: Ready, Types: []string{"story"}, By: []string{workflow.ByAgent, workflow.ByFlai}, Rules: []workflow.RuleRef{{Rule: workflow.RuleReasonGiven, Severity: workflow.SeverityWarn}}, Effects: []string{}},
		{From: []string{Ready}, To: Backlog, Types: []string{"story"}, By: []string{workflow.ByAgent, workflow.ByOperator}},
	}
	v := NewBoardView(nil, &Board{Workflow: &flow}, time.Now(), true, nil, nil)
	if got, want := moveLines(v.Transitions), []string{
		"backlog > ready, story, by agent flai, not the operator's",
		"ready > backlog, story, by agent operator",
	}; !slices.Equal(got, want) {
		t.Errorf("transitions\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	data, err := json.Marshal(v.Transitions)
	if err != nil {
		t.Fatal(err)
	}
	if want := `[{"from":["backlog"],"to":"ready","types":["story"],"by":["agent","flai"],"effects":[],"reason":false,"operator":false},{"from":["ready"],"to":"backlog","types":["story"],"by":["agent","operator"],"effects":[],"reason":false,"operator":true}]`; string(data) != want {
		t.Errorf("JSON:\n%s\nwant\n%s", data, want)
	}
}

// moveLines are moves as one line each: from > to, types, by, effects, and
// whether each needs a reason and is not the operator's to make.
func moveLines(moves []BoardMove) []string {
	var out []string
	for _, m := range moves {
		parts := []string{strings.Join(m.From, " ") + " > " + m.To, strings.Join(m.Types, " "), "by " + strings.Join(m.By, " ")}
		parts = append(parts, m.Effects...)
		if m.Reason {
			parts = append(parts, "reason")
		}
		if !m.Operator {
			parts = append(parts, "not the operator's")
		}
		out = append(out, strings.Join(parts, ", "))
	}
	return out
}

// S-0739: the pull holds, review holds, and breaches read limited states by
// kind, so each case gives the same answer under the fixture as under the
// baseline, with the fixture's name for in-progress.
func TestBoardViewHoldsByKindUnderEitherWorkflow(t *testing.T) {
	for _, tc := range []struct {
		name            string
		active, waiting int
		pull, review    string
		breaches        []string
	}{
		{"room", 1, 2, "", "", nil},
		{"active full", 2, 0, "the in-progress limit is full (2 of 2)", "", nil},
		{"review full", 1, 3, "review is full (3 of 3): accept or send back a story", "review is full (3 of 3): accept or send back a story", nil},
		{"both full, active first", 3, 4, "the in-progress limit is full (3 of 2)", "review is full (4 of 3): accept or send back a story",
			[]string{"in-progress has 3 stories, limit 2", "review has 4 stories, limit 3"}},
	} {
		for _, f := range boardFlows(t) {
			items := append(storiesIn(1, tc.active, f.state(InProgress)), storiesIn(100, tc.waiting, f.state(Review))...)
			v := NewBoardView(items, f.board, time.Now(), false, nil, nil)
			rename := func(s string) string {
				return strings.ReplaceAll(s, InProgress, f.state(InProgress))
			}
			var breaches []string
			for _, b := range tc.breaches {
				breaches = append(breaches, rename(b))
			}
			if got := v.PullHold(); got != rename(tc.pull) {
				t.Errorf("%s, %s: pull hold %q, want %q", tc.name, f.name, got, rename(tc.pull))
			}
			if got := v.ReviewHold(); got != tc.review {
				t.Errorf("%s, %s: review hold %q, want %q", tc.name, f.name, got, tc.review)
			}
			if v.CanPull() != (tc.pull == "") {
				t.Errorf("%s, %s: can pull %v", tc.name, f.name, v.CanPull())
			}
			if !slices.Equal(v.Breaches, breaches) {
				t.Errorf("%s, %s: breaches %v, want %v", tc.name, f.name, v.Breaches, breaches)
			}
		}
	}

	// under the fixture, testing counts against its own limit: full, it
	// holds the pull though doing has room, and over it, it is a breach
	fixture := boardFlows(t)[1].board
	items := append(storiesIn(1, 1, fixtureDoing), storiesIn(10, 2, fixtureTesting)...)
	v := NewBoardView(items, fixture, time.Now(), false, nil, nil)
	if got, want := v.PullHold(), "the testing limit is full (2 of 2)"; got != want {
		t.Errorf("testing full: pull hold %q, want %q", got, want)
	}
	if v.ReviewHold() != "" || v.Breaches != nil || v.Counts[fixtureDoing] != 1 {
		t.Errorf("testing full: review hold %q, breaches %v, doing %d", v.ReviewHold(), v.Breaches, v.Counts[fixtureDoing])
	}
	items = append(items, storiesIn(20, 1, fixtureTesting)...)
	v = NewBoardView(items, fixture, time.Now(), false, nil, nil)
	if want := []string{"testing has 3 stories, limit 2"}; !slices.Equal(v.Breaches, want) {
		t.Errorf("testing over: breaches %v, want %v", v.Breaches, want)
	}
}

// S-0739: the pull's source reads in pull order, the stories held there are
// marked held, and the shares in force show on a story in the pull's source
// or pulled and not closed, the same under the fixture as under the
// baseline, where the fixture's testing is a pulled state like doing.
func TestBoardViewPullSourceAndSharesByKind(t *testing.T) {
	for _, f := range boardFlows(t) {
		items := []*Item{
			{ID: "S-0003", Type: Story, Status: Ready},
			{ID: "S-0001", Type: Story, Status: Ready, After: []string{"S-0009"}},
			{ID: "S-0002", Type: Story, Status: Ready},
			{ID: "E-0001", Type: Epic, Status: Ready},
			{ID: "S-0009", Type: Story, Status: Backlog},
			{ID: "S-0008", Type: Story, Status: Backlog, After: []string{"S-0009"}},
			{ID: "S-0010", Type: Story, Status: f.state(InProgress)},
			{ID: "S-0011", Type: Story, Status: Review},
			{ID: "S-0012", Type: Story, Status: Done},
		}
		shared := []string{"S-0003", "S-0010", "S-0011"}
		if f.name == "fixture" {
			items = append(items, &Item{ID: "S-0013", Type: Story, Status: fixtureTesting})
			shared = append(shared, "S-0013")
		}
		board := *f.board
		board.Order = []string{"S-0002", "S-0003"}
		for _, it := range items {
			it.Touches = []string{"src/" + it.ID} // no overlap holds
		}
		holds := NewHolds(items, nil)
		for _, it := range items {
			holds.shares = append(holds.shares, Share{Holder: "S-0099", Held: it.ID, At: shareAt})
		}
		v := NewBoardView(items, &board, time.Now(), true, nil, holds)

		if got, want := ids(v.ReadyInPullOrder()), []string{"S-0002", "S-0003", "S-0001"}; !slices.Equal(got, want) {
			t.Errorf("%s: ready in pull order %v, want %v", f.name, got, want)
		}
		if c := v.FirstPullable(); c == nil || c.ID != "S-0002" {
			t.Errorf("%s: first pullable %+v", f.name, c)
		}
		var held, sharedOn []string
		for _, col := range v.Columns {
			for _, c := range col {
				if c.Held != nil {
					held = append(held, c.ID)
				}
				if c.Shared != nil {
					sharedOn = append(sharedOn, c.ID)
				}
			}
		}
		slices.Sort(held)
		slices.Sort(sharedOn)
		if want := []string{"S-0001"}; !slices.Equal(held, want) {
			t.Errorf("%s: held %v, want %v: only a story in the pull's source is judged", f.name, held, want)
		}
		if want := append([]string{"S-0001", "S-0002"}, shared...); !slices.Equal(sharedOn, slices.Sorted(slices.Values(want))) {
			t.Errorf("%s: shared on %v, want %v", f.name, sharedOn, want)
		}
	}
}

// S-0739: LoadBoard gives a project running the fixture the default limits
// of its limited states by kind, doing's and testing's among them, and the
// board takes a limit for testing and none for backlog or for a state the
// workflow does not have; Save writes the limit of every limited state.
// ADR-0301 §6, S-0844: a limit wip/kanban/board.md gives a limited state
// under one of its aliases is read as the state's, under its name, and the
// next write of the board keeps it there rather than dropping it; a limit
// given under the name wins over one under an alias.
func TestBoardReadsALimitUnderAnAliasAsTheStates(t *testing.T) {
	r := withTestFlow(t, newProject(t))
	for i := range r.Workflow.States {
		if r.Workflow.States[i].Name == fixtureDoing {
			r.Workflow.States[i].Aliases = []string{InProgress}
		}
	}
	path := filepath.Join(r.KanbanDir(), BoardFile)
	board := "---\ntitle: Board\nupdated: 2026-11-27\nstatus: active\nwip_limits:\n  ready: 4\n  in-progress: 1\n  testing: 2\n  review: 3\norder: []\n---\n\n# Board\n"
	if err := os.WriteFile(path, []byte(board), 0o644); err != nil {
		t.Fatal(err)
	}
	b, err := r.LoadBoard()
	if err != nil {
		t.Fatal(err)
	}
	if want := map[string]int{Ready: 4, fixtureDoing: 1, fixtureTesting: 2, Review: 3}; !reflect.DeepEqual(b.WIPLimits, want) {
		t.Errorf("limits %v, want %v: in-progress is read as doing", b.WIPLimits, want)
	}
	if err := b.Save("2026-11-27"); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "  doing: 1\n") || strings.Contains(string(data), "in-progress") {
		t.Errorf("the write must keep the limit under the state's name:\n%s", data)
	}

	both := strings.Replace(board, "  in-progress: 1\n", "  in-progress: 1\n  doing: 6\n", 1)
	if err := os.WriteFile(path, []byte(both), 0o644); err != nil {
		t.Fatal(err)
	}
	if b, err = r.LoadBoard(); err != nil {
		t.Fatal(err)
	}
	if b.WIPLimits[fixtureDoing] != 6 {
		t.Errorf("a limit under the name wins over one under an alias: %v", b.WIPLimits)
	}
}

// ADR-0394 choice 2: the validating lane starts with the limit 1, not its
// waiting kind's 3, and review keeps its kind's.
func TestTheLaneStartsWithTheLimitOne(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "workflow", "testdata", "validating-board.md"))
	if err != nil {
		t.Fatal(err)
	}
	flow, problem := workflow.Parse("design/workflows/board.md", string(data))
	if problem != nil {
		t.Fatal(problem)
	}
	if got, want := defaultLimits(flow), map[string]int{Ready: 5, InProgress: 2, Review: 3, "validating": 1}; !reflect.DeepEqual(got, want) {
		t.Errorf("the lane's board's default limits %v, want %v", got, want)
	}
}

// S-1013, ADR-0394 choice 2: a board that sets limits but none for the
// lane, one written before the workflow gained it, gives the lane the limit
// 1, as flai serve pulls by, and keeps a limit it sets; a workflow without
// the lane gains no limit for it.
func TestLoadBoardGivesTheLaneTheLimitOneWhenTheBoardSetsNone(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "workflow", "testdata", "validating-board.md"))
	if err != nil {
		t.Fatal(err)
	}
	flow, problem := workflow.Parse("design/workflows/board.md", string(data))
	if problem != nil {
		t.Fatal(problem)
	}
	r := newProject(t)
	r.Workflow = &flow
	path := filepath.Join(r.KanbanDir(), BoardFile)
	limits := "  ready: 4\n  in-progress: 2\n  review: 2\n"
	for _, c := range []struct {
		name, limits string
		want         map[string]int
	}{
		{"none for the lane", limits, map[string]int{Ready: 4, InProgress: 2, Review: 2, "validating": 1}},
		{"the lane's own", limits + "  validating: 2\n", map[string]int{Ready: 4, InProgress: 2, Review: 2, "validating": 2}},
	} {
		t.Run(c.name, func(t *testing.T) {
			if err := os.WriteFile(path, []byte("---\ntitle: Board\nupdated: 2026-12-19\nstatus: active\nwip_limits:\n"+c.limits+"order: []\n---\n\n# Board\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			b, err := r.LoadBoard()
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(b.WIPLimits, c.want) {
				t.Errorf("limits %v, want %v", b.WIPLimits, c.want)
			}
		})
	}
	base := baselineFlow
	r.Workflow = &base
	if err := os.WriteFile(path, []byte("---\ntitle: Board\nupdated: 2026-12-19\nstatus: active\nwip_limits:\n"+limits+"order: []\n---\n\n# Board\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	b, err := r.LoadBoard()
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := b.WIPLimits["validating"]; ok {
		t.Errorf("the baseline, which has no lane, gains a limit for it: %v", b.WIPLimits)
	}
}

func TestBoardLimitsFollowTheWorkflow(t *testing.T) {
	if got, want := defaultLimits(baselineFlow), map[string]int{Ready: 5, InProgress: 2, Review: 3}; !reflect.DeepEqual(got, want) {
		t.Errorf("the baseline's default limits %v, want %v", got, want)
	}
	if got, want := stateNames(limitedStates(baselineFlow)), []string{Ready, InProgress, Review}; !slices.Equal(got, want) {
		t.Errorf("the baseline's limited states %v, want %v", got, want)
	}
	r := withTestFlow(t, newProject(t))
	b, err := r.LoadBoard()
	if err != nil {
		t.Fatal(err)
	}
	if want := map[string]int{Ready: 5, fixtureDoing: 2, fixtureTesting: 2, Review: 3}; !reflect.DeepEqual(b.WIPLimits, want) {
		t.Errorf("limits %v, want %v", b.WIPLimits, want)
	}
	if err := b.SetLimit(fixtureTesting, 4); err != nil {
		t.Errorf("set testing: %v", err)
	}
	for _, st := range []string{Backlog, InProgress} {
		err := b.SetLimit(st, 1)
		if want := st + " has no WIP limit; only ready, doing, testing, review do"; err == nil || err.Error() != want {
			t.Errorf("set %s: %v, want %q", st, err, want)
		}
	}
	if err := b.Save("2026-11-14"); err != nil {
		t.Fatal(err)
	}
	back, err := r.LoadBoard()
	if err != nil {
		t.Fatal(err)
	}
	if want := map[string]int{Ready: 5, fixtureDoing: 2, fixtureTesting: 4, Review: 3}; !reflect.DeepEqual(back.WIPLimits, want) {
		t.Errorf("limits read back %v, want %v", back.WIPLimits, want)
	}
	if back.Flow().Kind(fixtureTesting) != "active" {
		t.Error("the board read back does not run the repository's workflow")
	}
}

// suitesFlowFile is a workflow that renames in-progress doing and adds
// integration, an active state that runs two suites and the cluster's
// steps, and gives verify on three moves, all, a list, and all at warn, and
// verify_at all three points (ADR-0312 §2, §4, §6, D-0637).
const suitesFlowFile = `---
title: Board
updated: 2026-11-27
status: active
states:
  - {name: backlog, kind: queue, initial: true, order: true}
  - {name: ready, kind: queue, order: true, limit: true}
  - {name: doing, kind: active, limit: true}
  - {name: integration, kind: active, limit: true, runs: {suites: [behavior, integration], kluster: [deploy, checks]}}
  - {name: review, kind: waiting, limit: true}
  - {name: done, kind: accepted}
  - {name: cancelled, kind: cancelled}
transitions:
  - {from: backlog, to: ready, effects: [commit]}
  - {from: ready, to: doing, effects: [pull]}
  - {from: doing, to: integration, verify: [static, behavior]}
  - {from: integration, to: review, verify: {suites: all, severity: warn}}
  - {from: review, to: done, types: [epic, story], by: [acceptance], effects: [accept], verify: all}
  - {from: review, to: done, types: [task]}
  - {from: [doing, integration], to: done, types: [task]}
  - {from: review, to: doing, effects: [send-back], rules: [reason-given]}
  - {from: [backlog, ready, doing, integration], to: cancelled, effects: [cancel], rules: [reason-given]}
  - {from: review, to: cancelled, by: [cascade], effects: [cancel], rules: [reason-given]}
  - {from: cancelled, to: backlog, effects: [reopen]}
verify_at: {batch: all, publish: [static], ci: [static, behavior]}
---
`

// suitesLines are the view's suites as one line each: each move's verify,
// each lane's runs, and each point's suites, in the view's order.
func suitesLines(v BoardView) []string {
	suites := func(s *BoardSuites) string {
		if s == nil {
			return "none"
		}
		if s.All {
			return "all"
		}
		return strings.Join(s.Names, " ")
	}
	var out []string
	for _, m := range v.Transitions {
		if m.Verify != nil {
			out = append(out, fmt.Sprintf("verify %s > %s %s: %s, %s", strings.Join(m.From, " "), m.To, strings.Join(m.Types, " "), suites(&m.Verify.Suites), m.Verify.Severity))
		}
	}
	for _, l := range v.Lanes {
		if l.Runs != nil {
			out = append(out, fmt.Sprintf("runs %s: %s, kluster %s", l.Name, suites(l.Runs.Suites), strings.Join(l.Runs.Kluster, " ")))
		}
	}
	if at := v.VerifyAt; at != nil {
		out = append(out, "batch "+suites(at.Batch), "publish "+suites(at.Publish), "ci "+suites(at.CI))
	}
	return out
}

// S-0814, ADR-0312 §2, §4, §6: the view gives each move's verify, its suites
// and its severity, refuse where the file gives none, each column's runs, and
// verify_at's three points, as the workflow's steps read them: on the
// baseline, every suite at warn on the move to review and every suite on the
// acceptance, review's cluster steps, and every suite at the batch and in
// CI; on a workflow with an integration state, what its file gives; on a
// file that gives some of ADR-0312's keys, nothing for those it leaves out;
// and on one that gives none, the baseline's where its moves and states are
// the baseline's. The JSON leaves out what a move, a column, or the board
// does not have.
func TestBoardViewGivesTheSuitesEachStepNeedsAndRuns(t *testing.T) {
	parse := func(t *testing.T, text string) *workflow.Workflow {
		t.Helper()
		w, p := workflow.Parse("design/workflows/board.md", text)
		if p != nil {
			t.Fatalf("the test's workflow does not parse: %s", p)
		}
		return &w
	}
	view := func(w *workflow.Workflow) BoardView {
		return NewBoardView(nil, &Board{Workflow: w}, time.Now(), true, nil, nil)
	}
	marshal := func(t *testing.T, v any) string {
		t.Helper()
		data, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	baseline := workflow.Baseline()
	suitesFlow := parse(t, suitesFlowFile)
	someKeys := parse(t, suitesFlowFile)
	someKeys.VerifyAt = workflow.VerifyAt{}
	for i := range someKeys.Transitions {
		someKeys.Transitions[i].Verify = nil
	}
	for _, tc := range []struct {
		name string
		w    *workflow.Workflow
		want []string
	}{
		{"baseline", &baseline, []string{
			"verify in-progress > review epic story task: all, warn",
			"verify review > done epic story: all, refuse",
			"runs review: none, kluster deploy checks",
			"batch all", "publish none", "ci all",
		}},
		{"integration", suitesFlow, []string{
			"verify doing > integration epic story task: static behavior, refuse",
			"verify integration > review epic story task: all, warn",
			"verify review > done epic story: all, refuse",
			"runs integration: behavior integration, kluster deploy checks",
			"batch all", "publish static", "ci static behavior",
		}},
		{"some keys", someKeys, []string{
			"runs integration: behavior integration, kluster deploy checks",
		}},
		{"no keys", testFlow(t), []string{
			"verify review > done epic story: all, refuse",
			"runs review: none, kluster deploy checks",
			"batch all", "publish none", "ci all",
		}},
	} {
		if got := suitesLines(view(tc.w)); !slices.Equal(got, tc.want) {
			t.Errorf("%s: suites\n%s\nwant\n%s", tc.name, strings.Join(got, "\n"), strings.Join(tc.want, "\n"))
		}
	}

	v := view(suitesFlow)
	data := marshal(t, v)
	for _, want := range []string{
		`{"name":"integration","title":"integration","kind":"active","takes_limit":true,"runs":{"suites":{"names":["behavior","integration"]},"kluster":["deploy","checks"]}}`,
		`{"from":["doing"],"to":"integration","types":["epic","story","task"],"by":["anyone"],"effects":[],"reason":false,"operator":true,"verify":{"suites":{"names":["static","behavior"]},"severity":"refuse"}}`,
		`"verify":{"suites":{"all":true},"severity":"warn"}`,
		`"verify_at":{"batch":{"all":true},"publish":{"names":["static"]},"ci":{"names":["static","behavior"]}}`,
	} {
		if !strings.Contains(data, want) {
			t.Errorf("JSON:\n%s\nwant it to hold\n%s", data, want)
		}
	}
	if got := marshal(t, v.Lanes[2]); strings.Contains(got, `"runs"`) {
		t.Errorf("a column that runs nothing has runs: %s", got)
	}
	if got := marshal(t, v.Transitions[0]); strings.Contains(got, `"verify"`) {
		t.Errorf("a move that needs no suite has verify: %s", got)
	}
	if got := marshal(t, view(&baseline).VerifyAt); got != `{"batch":{"all":true},"ci":{"all":true}}` {
		t.Errorf("baseline verify_at %s", got)
	}
	if data := marshal(t, view(someKeys)); strings.Contains(data, `"verify"`) || strings.Contains(data, `"verify_at"`) {
		t.Errorf("a file that gives no verify and no verify_at has them:\n%s", data)
	}

	// the view's lists are its own: changing one leaves the workflow
	v.Lanes[3].Runs.Kluster[0] = "changed"
	v.Lanes[3].Runs.Suites.Names[0] = "changed"
	v.Transitions[2].Verify.Suites.Names[0] = "changed"
	v.VerifyAt.CI.Names[0] = "changed"
	if r := suitesFlow.States[3].Runs; r.Kluster[0] != workflow.KlusterDeploy || r.Suites.Names[0] != "behavior" ||
		suitesFlow.Transitions[2].Verify.Suites.Names[0] != "static" || suitesFlow.VerifyAt.CI.Names[0] != "static" {
		t.Error("the view shares the workflow's lists")
	}
}

// S-0869: a card names the epic its item belongs to, so the board can be
// filtered by one: a story its parent, a task its story's parent, looked up
// among every item given, archived ones included. An epic, a story with no
// epic, and a task whose story is not given name none, and leave the key out
// of the JSON. OfEpic keeps the epic's card and those that name it, and
// leaves the counts the whole board's.
func TestBoardCardsNameTheirEpic(t *testing.T) {
	items := []*Item{
		{ID: "E-0001", Type: Epic, Title: "Epic", Status: InProgress},
		{ID: "E-0002", Type: Epic, Title: "Other", Status: InProgress},
		{ID: "S-0001", Type: Story, Title: "Of the epic", Parent: "E-0001", Status: InProgress},
		{ID: "S-0002", Type: Story, Title: "Of the other", Parent: "E-0002", Status: InProgress},
		{ID: "S-0003", Type: Story, Title: "Of none", Status: Ready},
		{ID: "S-0004", Type: Story, Title: "Archived", Parent: "E-0001", Status: Done, Archived: true},
		{ID: "T-0001", Type: Task, Title: "Of the epic's story", Parent: "S-0001", Status: InProgress},
		{ID: "T-0002", Type: Task, Title: "Of an archived story", Parent: "S-0004", Status: Ready},
		{ID: "T-0003", Type: Task, Title: "Of a story not given", Parent: "S-0099", Status: Ready},
		{ID: "T-0004", Type: Task, Title: "Of the story of none", Parent: "S-0003", Status: Ready},
	}
	v := NewBoardView(items, &Board{}, time.Now(), true, nil, nil)
	cards := map[string]BoardCard{}
	for _, col := range v.Columns {
		for _, c := range col {
			cards[c.ID] = c
		}
	}
	for id, want := range map[string]string{
		"E-0001": "", "E-0002": "", "S-0001": "E-0001", "S-0002": "E-0002", "S-0003": "",
		"T-0001": "E-0001", "T-0002": "E-0001", "T-0003": "", "T-0004": "",
	} {
		c, ok := cards[id]
		if !ok {
			t.Fatalf("%s: no card", id)
		}
		if c.Epic != want {
			t.Errorf("%s: epic %q, want %q", id, c.Epic, want)
		}
		data, err := json.Marshal(c)
		if err != nil {
			t.Fatalf("%s: marshal: %v", id, err)
		}
		if got := strings.Contains(string(data), `"epic":`); got != (want != "") || (want != "" && !strings.Contains(string(data), `"epic":"`+want+`"`)) {
			t.Errorf("%s: JSON %s", id, data)
		}
	}

	of := v.OfEpic("E-0001")
	var got []string
	for _, st := range []string{Ready, InProgress} {
		got = append(got, ids(of.Columns[st])...)
	}
	slices.Sort(got)
	if want := []string{"E-0001", "S-0001", "T-0001", "T-0002"}; !slices.Equal(got, want) {
		t.Errorf("OfEpic(E-0001): %v, want %v", got, want)
	}
	if len(of.Columns) != 2 {
		t.Errorf("OfEpic leaves out a column with no card: %v", of.Columns)
	}
	if !reflect.DeepEqual(of.Counts, v.Counts) || of.Counts[InProgress] != 2 {
		t.Errorf("OfEpic counts %v, want the whole board's %v", of.Counts, v.Counts)
	}
	if len(v.Columns[InProgress]) != 5 {
		t.Errorf("OfEpic changed the view it was given: %v", ids(v.Columns[InProgress]))
	}
}

// S-0870: an epic's card counts its stories by the kind of each one's state,
// among every item given, archived ones included, so that the accepted ones
// count: every story but a cancelled one in the total, backlog included, then
// those ready, those started and not accepted, and those accepted. An epic
// with no story leaves the key out of the JSON, and no other card carries it.
func TestEpicCardsCountTheirStories(t *testing.T) {
	for _, f := range boardFlows(t) {
		items := []*Item{
			{ID: "E-0001", Type: Epic, Status: f.state(InProgress)},
			{ID: "E-0002", Type: Epic, Status: Backlog},
			{ID: "S-0001", Type: Story, Parent: "E-0001", Status: Backlog},
			{ID: "S-0002", Type: Story, Parent: "E-0001", Status: Ready},
			{ID: "S-0003", Type: Story, Parent: "E-0001", Status: Ready},
			{ID: "S-0004", Type: Story, Parent: "E-0001", Status: f.state(InProgress)},
			{ID: "S-0005", Type: Story, Parent: "E-0001", Status: Review},
			{ID: "S-0006", Type: Story, Parent: "E-0001", Status: Done, Archived: true},
			{ID: "S-0007", Type: Story, Parent: "E-0001", Status: Cancelled, Archived: true},
			{ID: "S-0008", Type: Story, Status: Ready},
			{ID: "T-0001", Type: Task, Parent: "S-0004", Status: Ready},
		}
		want := StorySummary{Total: 6, Ready: 2, InProgress: 2, Done: 1}
		if f.name == "fixture" {
			items = append(items, &Item{ID: "S-0009", Type: Story, Parent: "E-0001", Status: fixtureTesting})
			want = StorySummary{Total: 7, Ready: 2, InProgress: 3, Done: 1}
		}
		v := NewBoardView(items, f.board, time.Now(), true, nil, nil)
		cards := map[string]BoardCard{}
		for _, col := range v.Columns {
			for _, c := range col {
				cards[c.ID] = c
			}
		}
		if got := cards["E-0001"].Stories; got == nil || *got != want {
			t.Errorf("%s: E-0001 stories %+v, want %+v", f.name, got, want)
		}
		for _, id := range []string{"E-0002", "S-0002", "S-0008", "T-0001"} {
			c := cards[id]
			if c.Stories != nil {
				t.Errorf("%s: %s stories %+v, want none", f.name, id, c.Stories)
			}
			data, err := json.Marshal(c)
			if err != nil {
				t.Fatalf("%s: marshal: %v", id, err)
			}
			if strings.Contains(string(data), `"stories":`) {
				t.Errorf("%s: %s JSON %s", f.name, id, data)
			}
		}
		data, err := json.Marshal(cards["E-0001"])
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(data), fmt.Sprintf(`"stories":{"total":%d,"ready":2,"in_progress":%d,"done":1}`, want.Total, want.InProgress)) {
			t.Errorf("%s: E-0001 JSON %s", f.name, data)
		}
	}
}

// ADR-0357 §1: a card gives its running deploy and checks run as deploy and
// checks, each its step, left out before the first, and its start; a card
// with neither leaves both keys out of the JSON.
func TestBoardCardsGiveTheirDeployAndChecksRun(t *testing.T) {
	started := "2026-12-09T10:00:00Z"
	for _, tc := range []struct {
		name string
		card BoardCard
		want []string
		none []string
	}{
		{"neither", BoardCard{ID: "S-0001", Type: Story}, nil, []string{`"deploy"`, `"checks"`}},
		{"a deploy building", BoardCard{ID: "S-0001", Type: Story, Deploy: &CardJob{Step: "build-api", Started: started}},
			[]string{`"deploy":{"step":"build-api","started":"` + started + `"}`}, []string{`"checks"`}},
		{"a deploy before its first step", BoardCard{ID: "S-0001", Type: Story, Deploy: &CardJob{Started: started}},
			[]string{`"deploy":{"started":"` + started + `"}`}, []string{`"checks"`}},
		{"a checks run", BoardCard{ID: "S-0001", Type: Story, Checks: &CardJob{Step: "go-test", Started: started}},
			[]string{`"checks":{"step":"go-test","started":"` + started + `"}`}, []string{`"deploy"`}},
		{"both", BoardCard{ID: "S-0001", Type: Story, Deploy: &CardJob{Step: "load", Started: started}, Checks: &CardJob{Step: "lint", Started: started}},
			[]string{`"deploy":{"step":"load","started":"` + started + `"}`, `"checks":{"step":"lint","started":"` + started + `"}`}, nil},
	} {
		data, err := json.Marshal(tc.card)
		if err != nil {
			t.Fatalf("%s: marshal: %v", tc.name, err)
		}
		for _, w := range tc.want {
			if !strings.Contains(string(data), w) {
				t.Errorf("%s: JSON %s lacks %s", tc.name, data, w)
			}
		}
		for _, n := range tc.none {
			if strings.Contains(string(data), n) {
				t.Errorf("%s: JSON %s has %s", tc.name, data, n)
			}
		}
	}
}

// S-1067, ADR-0205: a card carries its open block's reason, and the thread
// when flai serve's reason names one; a block written with flai block gives
// its reason and no thread, a closed block neither, and AwaitingOperator
// lists the stories in progress awaiting the operator, not one in review.
func TestBoardCardsGiveTheirBlocksReasonAndThread(t *testing.T) {
	items := []*Item{
		{ID: "S-0001", Type: Story, Title: "Asked", Status: InProgress, Blocked: []Block{{From: "2026-12-01T00:00:00Z", Reason: AwaitingOperatorReason("TH-0042")}}},
		{ID: "S-0002", Type: Story, Title: "Blocked by its agent", Status: InProgress, Blocked: []Block{{From: "2026-12-01T00:00:00Z", Reason: "waiting on TH-0042"}}},
		{ID: "S-0003", Type: Story, Title: "Was asked", Status: InProgress, Blocked: []Block{{From: "2026-12-01T00:00:00Z", Until: "2026-12-02T00:00:00Z", Reason: AwaitingOperatorReason("TH-0043")}}},
		{ID: "S-0004", Type: Story, Title: "Resembles", Status: InProgress, Blocked: []Block{{From: "2026-12-01T00:00:00Z", Reason: "awaiting the operator on TH-0044 and more"}}},
		{ID: "S-0005", Type: Story, Title: "In review", Status: Review, Blocked: []Block{{From: "2026-12-01T00:00:00Z", Reason: AwaitingOperatorReason("TH-0045")}}},
	}
	v := NewBoardView(items, &Board{}, time.Now(), false, nil, nil)
	cards := map[string]BoardCard{}
	for _, col := range v.Columns {
		for _, c := range col {
			cards[c.ID] = c
		}
	}
	for _, tc := range []struct {
		id, reason, thread string
	}{
		{"S-0001", "awaiting the operator on TH-0042", "TH-0042"},
		{"S-0002", "waiting on TH-0042", ""},
		{"S-0003", "", ""},
		{"S-0004", "awaiting the operator on TH-0044 and more", ""},
		{"S-0005", "awaiting the operator on TH-0045", "TH-0045"},
	} {
		c := cards[tc.id]
		if c.BlockedReason != tc.reason || c.AwaitingThread != tc.thread || c.Blocked != (tc.reason != "") {
			t.Errorf("%s: blocked %v, reason %q, thread %q; want reason %q, thread %q", tc.id, c.Blocked, c.BlockedReason, c.AwaitingThread, tc.reason, tc.thread)
		}
		data, err := json.Marshal(c)
		if err != nil {
			t.Fatalf("%s: marshal: %v", tc.id, err)
		}
		if got := strings.Contains(string(data), `"blocked_reason"`); got != (tc.reason != "") {
			t.Errorf("%s: blocked_reason only on a blocked card: %s", tc.id, data)
		}
		if got := strings.Contains(string(data), `"awaiting_thread":"`+tc.thread+`"`); got != (tc.thread != "") {
			t.Errorf("%s: awaiting_thread only on a card blocked on a thread: %s", tc.id, data)
		}
	}
	if got := ids(v.AwaitingOperator()); !slices.Equal(got, []string{"S-0001"}) {
		t.Errorf("AwaitingOperator: %v, want the story in progress awaiting the operator", got)
	}
}
