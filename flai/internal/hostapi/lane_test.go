package hostapi

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/channel"
	"github.com/bytepunx/system-flow/flai/internal/mergequeue"
	"github.com/bytepunx/system-flow/flai/internal/workflow"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// laneFixture is harbour with S-1011's workflow file, whose validating lane
// S-1012 reads by its role, as the project's design/workflows/board.md.
func laneFixture(t *testing.T) (channel.Project, *workitem.Repo) {
	t.Helper()
	p := harbour(t)
	data, err := os.ReadFile(filepath.Join("..", "workflow", "testdata", "validating-board.md"))
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(p.Root, "design", "workflows", "board.md")
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, data, 0o644); err != nil {
		t.Fatal(err)
	}
	repo, err := workitem.Open(p.Root)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := repo.Flow().Lane(workflow.TypeStory); !ok {
		t.Fatal("the fixture's workflow has no validating lane")
	}
	return p, repo
}

// laneReview creates a story titled title, its criterion ticked and its one
// task done, and moves it to review at at; it answers the story's ID.
func laneReview(t *testing.T, repo *workitem.Repo, title string, at time.Time) string {
	t.Helper()
	it, err := repo.Create(workitem.NewOptions{Type: workitem.Story, Title: title, Parent: "E-0001", Owner: "olive", Now: t0})
	if err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(it.Path)
	if err := os.WriteFile(it.Path, []byte(strings.Replace(string(data), "## Acceptance criteria\n- [ ]\n", "## Acceptance criteria\n- [x] works\n", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	task, err := repo.Create(workitem.NewOptions{Type: workitem.Task, Title: title + " work", Parent: it.ID, Owner: "olive", Now: t0})
	if err != nil {
		t.Fatal(err)
	}
	laneMove(t, repo, task.ID, "", t0.Add(time.Minute), workitem.Ready, workitem.InProgress, workitem.Done)
	laneMove(t, repo, it.ID, "", at.Add(-2*time.Minute), workitem.Ready)
	toReview(t, repo, it.ID, at)
	return it.ID
}

// laneMove moves id through states, one a second from at, as flai, with
// reason.
func laneMove(t *testing.T, repo *workitem.Repo, id, reason string, at time.Time, states ...string) {
	t.Helper()
	for i, to := range states {
		it, err := repo.Get(id)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := repo.Transition(it, to, workflow.MoverFlai, reason, at.Add(time.Duration(i)*time.Second)); err != nil {
			t.Fatalf("%s to %s: %v", id, to, err)
		}
	}
}

// laneState writes the merge queue's state, which holds the approvals and
// the holds, as JSON.
func laneState(t *testing.T, repo *workitem.Repo, state string) {
	t.Helper()
	path := mergequeue.StatePath(repo.CacheDir())
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(state), 0o644); err != nil {
		t.Fatal(err)
	}
}

// laneJournalLines writes lines as flai serve's host journal in a state
// folder of its own, and answers the folder.
func laneJournalLines(t *testing.T, lines ...string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, serveJournalName), []byte(strings.Join(lines, "\n")+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

// laneEntry is a lane.* line of the journal for the project at root.
func laneEntry(t *testing.T, root, method string, at time.Time, detail string) string {
	t.Helper()
	data, err := json.Marshal(Entry{At: at.UTC().Format(time.RFC3339), Action: "close-out", Method: method, Project: "harbour", Root: root, By: "flai serve", Outcome: "done", Detail: detail})
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// laneGet is board.get's answer at p with flai serve's state folder
// serveDir, as its top-level keys and its lane.
func laneGet(t *testing.T, p channel.Project, serveDir string) (map[string]json.RawMessage, *LaneView) {
	t.Helper()
	m := MethodsFor("test", func() time.Time { return t0.Add(24 * time.Hour) }, Host{ServeDir: serveDir})["board.get"]
	res, rerr := m(context.Background(), p, json.RawMessage(`{}`))
	if rerr != nil {
		t.Fatal(rerr)
	}
	data, err := json.Marshal(res)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), p.Root) {
		t.Errorf("board.get names a path on the host:\n%s", data)
	}
	var keys map[string]json.RawMessage
	var v struct {
		Lane *LaneView `json:"lane"`
	}
	if err := json.Unmarshal(data, &keys); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &v); err != nil {
		t.Fatal(err)
	}
	return keys, v.Lane
}

// laneLineIDs are the stories of line in its order.
func laneLineIDs(line []LaneTurn) []string {
	var out []string
	for _, a := range line {
		out = append(out, a.Story)
	}
	return out
}

// laneReasonKinds are the kinds of reasons.
func laneReasonKinds(reasons []mergequeue.Reason) []string {
	var out []string
	for _, r := range reasons {
		out = append(out, r.Kind)
	}
	return out
}

// S-1013: a project whose workflow has no validating lane gets no lane key
// from board.get, even with lane entries in flai serve's journal, so its
// answer is as before; the merge queue's queue is there as it was.
func TestT4298BoardGetHasNoLaneWithoutTheLane(t *testing.T) {
	p := harbour(t)
	dir := laneJournalLines(t, laneEntry(t, p.Root, laneSentBackMethod, t0.Add(time.Hour),
		"S-0001 job sj-1 cause=suite step=suite:integration: sent back from validating to in-progress on TH-0001, no approval to withdraw; log unknown"))
	keys, lane := laneGet(t, p, dir)
	if _, ok := keys["lane"]; ok || lane != nil {
		t.Errorf("board.get on the baseline has lane: %s", keys["lane"])
	}
	if _, ok := keys["queue"]; !ok {
		t.Error("board.get on the baseline lost the merge queue's queue")
	}
}

// S-1013, ADR-0394 choices 2, 3, and 9: board.get gives the lane by its
// role, its limit 1 where board.md gives none, the story in it, and the
// line: the approved stories waiting in review, first approved first, each
// with who approved it and when and its place; a story approved but not
// eligible keeps its place and names every reason the queue gives, and a
// story in review not approved is not in the line.
func TestT4298BoardGetGivesTheLaneLineInApprovalOrder(t *testing.T) {
	p, repo := laneFixture(t)
	toReview(t, repo, "S-0001", t0.Add(time.Hour)) // Berths: its thread is open
	bollards := laneReview(t, repo, "Bollards", t0.Add(2*time.Hour))
	fenders := laneReview(t, repo, "Fenders", t0.Add(3*time.Hour))
	cleats := laneReview(t, repo, "Cleats", t0.Add(4*time.Hour))
	inLane := laneReview(t, repo, "Gantry", t0.Add(5*time.Hour))
	laneMove(t, repo, inLane, "", t0.Add(6*time.Hour), "validating")
	laneState(t, repo, `{"enqueued":[`+
		`{"story":"`+cleats+`","by":"olive","at":"2026-09-20T12:00:00Z"},`+
		`{"story":"S-0001","by":"orchestrator","at":"2026-09-20T13:00:00Z","verified":"abc123","evidence":"Verdict: pass"},`+
		`{"story":"`+bollards+`","by":"olive","at":"2026-09-20T14:00:00Z"}],"outcomes":[]}`)

	keys, lane := laneGet(t, p, "")
	if _, ok := keys["queue"]; !ok || lane == nil {
		t.Fatalf("board.get has no lane or no queue: %v", keys)
	}
	if lane.State != "validating" || lane.Approve != "review" || lane.Limit != 1 || !slices.Equal(lane.Stories, []string{inLane}) {
		t.Errorf("lane %s from %s, limit %d, holding %v", lane.State, lane.Approve, lane.Limit, lane.Stories)
	}
	if lane.Held || len(lane.Holds) != 0 || len(lane.SentBack) != 0 {
		t.Errorf("an unheld lane with no journal: held %v %+v, sent back %+v", lane.Held, lane.Holds, lane.SentBack)
	}
	if got, want := laneLineIDs(lane.Line), []string{cleats, "S-0001", bollards}; !slices.Equal(got, want) {
		t.Fatalf("line %v, want %v: %s not approved stays out", got, want, fenders)
	}
	for i, a := range lane.Line {
		if a.Place != i+1 {
			t.Errorf("%s has place %d, want %d", a.Story, a.Place, i+1)
		}
	}
	berths := lane.Line[1]
	if berths.Approved.By != "orchestrator" || !berths.Approved.At.Equal(t0.Add(5*time.Hour)) || berths.Approved.Verified != "abc123" {
		t.Errorf("S-0001's approval %+v", berths.Approved)
	}
	if kinds := laneReasonKinds(berths.Reasons); berths.Eligible || !slices.Contains(kinds, mergequeue.KindThreadOpen) {
		t.Errorf("S-0001, its thread open, is eligible %v with reasons %v", berths.Eligible, kinds)
	}

	repoBoard, err := repo.LoadBoard()
	if err != nil {
		t.Fatal(err)
	}
	if err := repoBoard.SetLimit("validating", 2); err != nil {
		t.Fatal(err)
	}
	if err := repoBoard.Save("2026-09-21"); err != nil {
		t.Fatal(err)
	}
	if _, lane := laneGet(t, p, ""); lane == nil || lane.Limit != 2 {
		t.Errorf("lane with board.md's limit 2: %+v", lane)
	}
}

// ADR-0394 choice 9: of the approved stories the lane takes the first
// approved first, then the one that entered review first, then by ID; one
// not eligible at its turn keeps its place with its reasons, and is not
// eligible, while those around it are.
func TestT4298TheLineKeepsAnIneligibleStorysPlace(t *testing.T) {
	at := func(h int) time.Time { return t0.Add(time.Duration(h) * time.Hour) }
	eligible := []mergequeue.Entry{{Story: "S-0004", EnteredReview: at(1)}, {Story: "S-0005", EnteredReview: at(2)}, {Story: "S-0007", EnteredReview: at(1)}}
	reasons := []mergequeue.Reason{
		{Kind: mergequeue.KindThreadOpen, Text: "TH-0004 is open on S-0006", Threads: []string{"TH-0004"}},
		{Kind: mergequeue.KindCriteriaUnticked, Text: "criterion 2 of S-0006 is unticked", Criteria: []int{2}},
	}
	ineligible := []mergequeue.Entry{{Story: "S-0006", EnteredReview: at(3), Reasons: reasons}}
	enqueued := []mergequeue.Enqueued{
		{Story: "S-0005", By: "olive", At: at(5)},
		{Story: "S-0006", By: "olive", At: at(6)},
		{Story: "S-0007", By: "olive", At: at(7)},
		{Story: "S-0004", By: "olive", At: at(7)},
		{Story: "S-0009", By: "olive", At: at(4)}, // in the lane already: the queue lists it not
	}
	q := &mergequeue.Queue{Eligible: eligible, Ineligible: ineligible, Enqueued: enqueued}
	data, err := os.ReadFile(filepath.Join("..", "workflow", "testdata", "validating-board.md"))
	if err != nil {
		t.Fatal(err)
	}
	flow, problem := workflow.Parse("design/workflows/board.md", string(data))
	if problem != nil {
		t.Fatal(problem)
	}
	lane, _ := flow.Lane(workflow.TypeStory)
	v := laneView(flow, lane, 0, nil, q, nil, "/p", "")
	if got, want := laneLineIDs(v.Line), []string{"S-0005", "S-0006", "S-0004", "S-0007"}; !slices.Equal(got, want) {
		t.Fatalf("line %v, want %v", got, want)
	}
	for i, eligible := range []bool{true, false, true, true} {
		if a := v.Line[i]; a.Eligible != eligible || a.Place != i+1 {
			t.Errorf("%s eligible %v at %d, want %v at %d", a.Story, a.Eligible, a.Place, eligible, i+1)
		}
	}
	if kinds := laneReasonKinds(v.Line[1].Reasons); !slices.Equal(kinds, []string{mergequeue.KindThreadOpen, mergequeue.KindCriteriaUnticked}) {
		t.Errorf("S-0006's reasons %v", kinds)
	}
	if v.Limit != 1 {
		t.Errorf("a lane board.md gives no limit has %d, want 1", v.Limit)
	}
}

// ADR-0394 choice 5, ADR-0397 §2: while flai queue hold holds the pull, or
// the landing's preflight holds it on a main checkout that is not clean,
// board.get says the lane is held, by whom and since when, and for the
// preflight its thread and the files it found, each once.
func TestT4298BoardGetSaysTheLanesPullIsHeld(t *testing.T) {
	p, repo := laneFixture(t)
	laneState(t, repo, `{"enqueued":[],"outcomes":[],"held":true,"held_by":"olive","held_at":"2026-09-20T10:00:00Z",`+
		`"preflight":{"since":"2026-09-20T11:00:00Z","thread":"TH-0009","findings":[`+
		`{"tier":"lint","checkout":"main","path":"flai/go.mod","line":3},{"tier":"lint","checkout":"main","path":"flai/go.mod","line":9},`+
		`{"tier":"check","checkout":"main","path":"wip/kanban/board.md"}]}}`)
	_, lane := laneGet(t, p, "")
	if lane == nil || !lane.Held || len(lane.Holds) != 2 {
		t.Fatalf("a held lane: %+v", lane)
	}
	hold, pre := lane.Holds[0], lane.Holds[1]
	if hold.Kind != LaneHoldQueue || hold.By != "olive" || !hold.Since.Equal(t0.Add(2*time.Hour)) || !strings.Contains(hold.Text, "flai queue resume") {
		t.Errorf("flai queue hold's hold %+v", hold)
	}
	if pre.Kind != LaneHoldPreflight || pre.Thread != "TH-0009" || !pre.Since.Equal(t0.Add(3*time.Hour)) ||
		!slices.Equal(pre.Paths, []string{"flai/go.mod", "wip/kanban/board.md"}) || !strings.Contains(pre.Text, "TH-0009") {
		t.Errorf("the preflight's hold %+v", pre)
	}

	laneState(t, repo, `{"enqueued":[],"outcomes":[]}`)
	if _, lane := laneGet(t, p, ""); lane == nil || lane.Held || len(lane.Holds) != 0 {
		t.Errorf("a lane no longer held: %+v", lane)
	}
}

// ADR-0394 choice 7, ADR-0397 §7: board.get gives, per story still open,
// the last send-back out of the lane that flai serve journalled, with its
// cause, step, thread, the approval it withdrew, and its log as log.read
// takes it, and the last return to review with the refusal. It leaves out an
// earlier send-back of the same story, one of a story that entered the lane
// since, one of a story no longer open, another project's, and lines that
// are not lane entries or not entries at all.
func TestT4298BoardGetGivesTheLastSendBackOutOfTheLane(t *testing.T) {
	p, repo := laneFixture(t)
	suite := laneReview(t, repo, "Bollards", t0.Add(time.Hour))
	laneMove(t, repo, suite, "", t0.Add(2*time.Hour), "validating")
	laneMove(t, repo, suite, "the integration suite failed", t0.Add(3*time.Hour), workitem.InProgress)
	returned := laneReview(t, repo, "Fenders", t0.Add(time.Hour))
	laneMove(t, repo, returned, "", t0.Add(2*time.Hour), "validating")
	laneMove(t, repo, returned, "a thread is open", t0.Add(4*time.Hour), workitem.Review)
	again := laneReview(t, repo, "Cleats", t0.Add(time.Hour))
	laneMove(t, repo, again, "", t0.Add(2*time.Hour), "validating")
	laneMove(t, repo, again, "the smoke suite failed", t0.Add(3*time.Hour), workitem.InProgress)
	laneMove(t, repo, again, "", t0.Add(4*time.Hour), workitem.Review)
	laneMove(t, repo, again, "", t0.Add(5*time.Hour), "validating")
	kluster := laneReview(t, repo, "Gantry", t0.Add(time.Hour))
	log := filepath.Join(p.Root, ".flai-cache", "closeout", suite+".state.log")
	dir := laneJournalLines(t,
		laneEntry(t, p.Root, laneSentBackMethod, t0.Add(150*time.Minute),
			suite+" job sj-0 cause=conflict step=rebase: sent back from validating to in-progress on TH-0001, approval by olive withdrawn; log "+log),
		`{"at":"2026-09-20T11:00:00Z","action":"close-out","method":"state.job","root":"`+p.Root+`","outcome":"done","detail":"`+suite+` job sj-1 passed"}`,
		laneEntry(t, p.Root, laneSentBackMethod, t0.Add(3*time.Hour),
			suite+" job sj-1 cause=suite step=suite:integration: sent back from validating to in-progress on TH-0002, approval by olive withdrawn; log "+log),
		laneEntry(t, "/elsewhere", laneSentBackMethod, t0.Add(3*time.Hour+30*time.Minute),
			suite+" job sj-9 cause=kluster step=kluster:deploy: sent back from validating to in-progress, no approval to withdraw; log unknown"),
		laneEntry(t, p.Root, laneReturnedMethod, t0.Add(4*time.Hour),
			returned+" job sj-2 returned from validating to review, approval by orchestrator withdrawn: flai accept: TH-0003 is open on "+returned+": resolve it"),
		laneEntry(t, p.Root, laneSentBackMethod, t0.Add(3*time.Hour),
			again+" job sj-3 cause=suite step=suite:smoke: sent back from validating to in-progress on TH-0004, no approval to withdraw; log unknown"),
		laneEntry(t, p.Root, laneSentBackMethod, t0.Add(90*time.Minute),
			kluster+" job none cause=kluster step=kluster:checks: sent back from validating to in-progress, no approval to withdraw; log unknown"),
		laneEntry(t, p.Root, laneSentBackMethod, t0.Add(time.Hour),
			"S-0003 job sj-5 cause=suite step=suite:go-test: sent back from validating to in-progress on TH-0005, no approval to withdraw; log unknown"),
		laneEntry(t, p.Root, laneSentBackMethod, t0.Add(time.Hour), "S-0001 sent back somehow"),
		"not an entry \"lane.sent_back\"",
	)

	_, lane := laneGet(t, p, dir)
	if lane == nil {
		t.Fatal("board.get has no lane")
	}
	var got []string
	for _, x := range lane.SentBack {
		got = append(got, x.Story)
	}
	if want := []string{returned, suite, kluster}; !slices.Equal(got, want) {
		t.Fatalf("sent back %v, want %v, newest first: %+v", got, want, lane.SentBack)
	}
	ret, sb, kl := lane.SentBack[0], lane.SentBack[1], lane.SentBack[2]
	if sb.Kind != LaneExitSentBack || sb.Job != "sj-1" || sb.Cause != "suite" || sb.Step != "suite:integration" || sb.From != "validating" || sb.To != "in-progress" ||
		sb.Thread != "TH-0002" || sb.Withdrawn != "olive" || !sb.At.Equal(t0.Add(3*time.Hour)) || sb.Log != ".flai-cache/closeout/"+suite+".state.log" || sb.Reason != "" {
		t.Errorf("%s's send-back %+v", suite, sb)
	}
	if ret.Kind != LaneExitReturned || ret.Job != "sj-2" || ret.Cause != "" || ret.To != "review" || ret.Withdrawn != "orchestrator" ||
		ret.Reason != "flai accept: TH-0003 is open on "+returned+": resolve it" || ret.Log != "" {
		t.Errorf("%s's return %+v", returned, ret)
	}
	if kl.Cause != "kluster" || kl.Step != "kluster:checks" || kl.Job != "none" || kl.Thread != "" || kl.Withdrawn != "" || kl.Log != "" {
		t.Errorf("%s's send-back %+v", kluster, kl)
	}
}

// ADR-0300: a send-back's log is given as log.read takes it: relative to
// the project's root below it, ~/ below the home folder, and as it is
// elsewhere; none for the journal's unknown.
func TestT4298ASendBacksLogIsAsLogReadTakesIt(t *testing.T) {
	for log, want := range map[string]string{
		"/p/.flai-cache/closeout/S-0004.state.log":  ".flai-cache/closeout/S-0004.state.log",
		"/home/olive/.flai/serve/checks/S-0004.log": "~/.flai/serve/checks/S-0004.log",
		"/var/log/S-0004.log":                       "/var/log/S-0004.log",
		"unknown":                                   "",
		"":                                          "",
	} {
		if got := laneLogAsRead(log, "/p", "/home/olive"); got != want {
			t.Errorf("log %q given as %q, want %q", log, got, want)
		}
	}
}

// TestALaneReturnThatKeptItsApprovalIsRead: a conflicted rebase the merger
// or the story's agent took returns the story to review with its approval
// kept, and board.get reads who approved it (ADR-0401 §5).
func TestALaneReturnThatKeptItsApprovalIsRead(t *testing.T) {
	x, ok := laneExitOf(Entry{At: "2026-12-23T00:00:00Z", Method: laneReturnedMethod,
		Detail: "S-0007 job sj-4 returned from validate to review, approval by alex kept: cause=conflict step=rebase: the merger has its conflicts"})
	if !ok {
		t.Fatal("a return that kept its approval was not read")
	}
	if x.Kind != LaneExitReturned || x.Story != "S-0007" || x.Job != "sj-4" || x.From != "validate" || x.To != "review" ||
		x.Kept != "alex" || x.Withdrawn != "" || x.Reason != "cause=conflict step=rebase: the merger has its conflicts" {
		t.Errorf("return %+v", x)
	}
}
