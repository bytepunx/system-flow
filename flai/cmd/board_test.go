package cmd

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/mergequeue"
)

// S-0195, ADR-0067: flai board says what is accepted and not yet published,
// as information that publishing is the operator's, and tells no one to push.
func TestBoardSaysWhatIsUnpublished(t *testing.T) {
	t.Parallel()
	root, _ := researchProject(t, "feature", true)
	if _, errOut, code := runIn(t, root, "accept", "S-0001"); code != 0 {
		t.Fatalf("accept: %s", errOut)
	}

	board, _, _ := runIn(t, root, "board")
	if !strings.Contains(board, "accepted, not yet published: S-0001 (publishing is the operator's: git fetch, then flai release --pending)") {
		t.Errorf("flai board says what is unpublished and whose it is to publish:\n%s", board)
	}
	for _, never := range []string{"flai push", "not pushed"} {
		if strings.Contains(board, never) {
			t.Errorf("flai board says %q:\n%s", never, board)
		}
	}
	js, _, _ := runIn(t, root, "board", "--json")
	var view map[string]any
	if err := json.Unmarshal([]byte(js), &view); err != nil {
		t.Fatalf("board --json: %v %s", err, js)
	}
	if u, _ := view["unpublished"].([]any); len(u) != 1 || u[0] != "S-0001" {
		t.Errorf("board --json unpublished: %v", view["unpublished"])
	}
	if _, ok := view["unpushed"]; ok {
		t.Errorf("board --json has no unpushed: %v", view["unpushed"])
	}

	if _, errOut, code := runIn(t, root, "release", "--pending"); code != 0 {
		t.Fatalf("publish: %s", errOut)
	}
	if board, _, _ := runIn(t, root, "board"); strings.Contains(board, "not yet published") {
		t.Errorf("once published the board stops saying so:\n%s", board)
	}
}

// S-0398, ADR-0173: flai board carries the merge queue as flai queue gives
// it, in its JSON as queue, and as one line under the review column naming
// the queue's order and the batch; the reasons are flai queue's to give.
func TestBoardCarriesTheMergeQueue(t *testing.T) {
	t.Parallel()
	root := queueProject(t)
	writeQueueState(t, root, mergequeue.State{Batch: &mergequeue.Batch{Stories: []string{"S-0001"}, Step: "verify"}})

	out, errOut, code := runIn(t, root, "board")
	if code != 0 || !strings.Contains(out, "\n         queue: S-0001; batch: S-0001, step verify\ndone [accepted]") {
		t.Errorf("flai board names the queue's order and batch under review: %d %s\n%s", code, errOut, out)
	}
	if strings.Contains(out, "verify_missing") {
		t.Errorf("flai board gives the reasons, which are flai queue's:\n%s", out)
	}

	board, queue := boardAndQueueJSON(t, root)
	if !reflect.DeepEqual(board["queue"], queue) {
		t.Errorf("board --json queue:\n%v\nwant flai queue --json's:\n%v", board["queue"], queue)
	}
	q := queue.(map[string]any)
	if el := q["eligible"].([]any); len(el) != 1 || el[0].(map[string]any)["story"] != "S-0001" {
		t.Errorf("eligible: %v", q["eligible"])
	}
	if in := q["ineligible"].([]any); len(in) != 1 || in[0].(map[string]any)["story"] != "S-0002" || len(in[0].(map[string]any)["reasons"].([]any)) != 3 {
		t.Errorf("ineligible: %v", q["ineligible"])
	}
	if b := q["batch"].(map[string]any); b["step"] != "verify" {
		t.Errorf("batch: %v", b)
	}
}

// S-0398, ADR-0169: under pull-request acceptance flai board says the queue
// is off in its place, and its JSON lists no story as eligible.
func TestBoardSaysTheQueueIsOffUnderPullRequest(t *testing.T) {
	t.Parallel()
	root := queueProject(t)
	m := filepath.Join(root, "system-flow.yaml")
	_ = os.WriteFile(m, []byte(read(t, m)+"acceptance:\n  mode: pull-request\n"), 0o644)

	out, errOut, code := runIn(t, root, "board")
	if code != 0 || !strings.Contains(out, "\n         queue off under acceptance.mode pull-request\ndone [accepted]") || strings.Contains(out, "queue: ") {
		t.Errorf("flai board: %d %s\n%s", code, errOut, out)
	}
	board, queue := boardAndQueueJSON(t, root)
	q, _ := board["queue"].(map[string]any)
	if !reflect.DeepEqual(board["queue"], queue) || q["off"] != true || q["off_reason"] != mergequeue.OffUnderPullRequest || len(q["eligible"].([]any)) != 0 {
		t.Errorf("board --json queue: %v", board["queue"])
	}
}

// S-0907, I-0404: flai board's text names each column's kind in its header,
// between the state's name and its WIP count, as --json does, so an operator
// reading the text can tell an active column from a waiting one.
func TestBoardTextNamesEachColumnsKind(t *testing.T) {
	t.Parallel()
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	root := tempProject(t)
	out, errOut, code := runIn(t, root, "board")
	if code != 0 {
		t.Fatalf("flai board: %s", errOut)
	}
	headers := []string{}
	for _, line := range strings.Split(out, "\n") {
		if line != "" && !strings.HasPrefix(line, " ") && !strings.HasPrefix(line, "pull order") {
			headers = append(headers, line)
		}
	}
	want := []string{"backlog [queue]", "ready [queue] (0/5)", "in-progress [active] (0/2)", "review [waiting] (0/3)", "done [accepted]", "cancelled [cancelled]"}
	if !reflect.DeepEqual(headers, want) {
		t.Errorf("flai board's column headers:\n%q\nwant:\n%q", headers, want)
	}
}

// boardAndQueueJSON is flai board --json and flai queue --json at root.
func boardAndQueueJSON(t *testing.T, root string) (board map[string]any, queue any) {
	t.Helper()
	js, errOut, code := runIn(t, root, "board", "--json")
	if code != 0 || json.Unmarshal([]byte(js), &board) != nil {
		t.Fatalf("flai board --json: %d %s %s", code, js, errOut)
	}
	qs, errOut, code := runIn(t, root, "queue", "--json")
	if code != 0 || json.Unmarshal([]byte(qs), &queue) != nil {
		t.Fatalf("flai queue --json: %d %s %s", code, qs, errOut)
	}
	return board, queue
}

// S-0869: flai board --epic keeps the epic's card and the cards of its
// stories and their tasks, in the text and in --json, takes the ID in any
// zero padding, and leaves the counts and the WIP breaches the whole board's;
// it refuses an ID that names no epic, saying how to find one.
func TestBoardShowsOneEpic(t *testing.T) {
	t.Parallel()
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	root := tempProject(t)
	for _, args := range [][]string{
		{"epic", "new", "First epic"},
		{"epic", "new", "Second epic"},
		{"story", "new", "Of the first", "--epic", "E-0001"},
		{"story", "new", "Of the second", "--epic", "E-0002"},
		{"task", "new", "First piece", "--story", "S-0001"},
		{"task", "new", "Second piece", "--story", "S-0002"},
	} {
		if _, errOut, code := runIn(t, root, args...); code != 0 {
			t.Fatalf("%v: %s", args, errOut)
		}
	}
	for _, name := range []string{"S-0001-of-the-first.md", "S-0002-of-the-second.md"} {
		file := filepath.Join(root, "wip/kanban/stories", name)
		s, _ := os.ReadFile(file)
		_ = os.WriteFile(file, []byte(strings.Replace(string(s), "## Acceptance criteria\n- [ ]\n", "## Acceptance criteria\n- [x] ok\n", 1)), 0o644)
	}
	for _, args := range [][]string{{"move", "S-0001", "ready"}, {"move", "S-0002", "ready"}, {"board", "limit", "ready", "1"}} {
		if _, errOut, code := runIn(t, root, args...); code != 0 {
			t.Fatalf("%v: %s", args, errOut)
		}
	}

	js, errOut, code := runIn(t, root, "board", "--all", "--epic", "E-1", "--json")
	if code != 0 {
		t.Fatalf("board --epic --json: %s", errOut)
	}
	var view struct {
		Columns  map[string][]map[string]any `json:"columns"`
		Breaches []string                    `json:"breaches"`
	}
	if err := json.Unmarshal([]byte(js), &view); err != nil {
		t.Fatalf("board --json: %v %s", err, js)
	}
	got := map[string]any{}
	for _, cards := range view.Columns {
		for _, c := range cards {
			got[c["id"].(string)] = c["epic"]
		}
	}
	if want := map[string]any{"E-0001": nil, "S-0001": "E-0001", "T-0001": "E-0001"}; !reflect.DeepEqual(got, want) {
		t.Errorf("board --epic --json cards and their epic: %v, want %v", got, want)
	}
	if len(view.Breaches) != 1 || !strings.Contains(view.Breaches[0], "ready has 2 stories, limit 1") {
		t.Errorf("board --epic --json breaches are the whole board's: %v", view.Breaches)
	}

	out, errOut, code := runIn(t, root, "board", "--epic", "e-0001")
	if code != 0 {
		t.Fatalf("board --epic: %s", errOut)
	}
	if !strings.Contains(out, "Of the first") || strings.Contains(out, "Of the second") || !strings.Contains(out, "ready [queue] (2/1)") {
		t.Errorf("board --epic shows the epic's stories with the whole board's counts:\n%s", out)
	}

	for _, tc := range []struct{ id, says string }{
		{"S-0001", "flai board --epic S-0001: S-0001 is a story, not an epic; give an epic's ID, E-nnnn, as flai board --all lists them"},
		{"E-0009", "flai board --epic E-0009: no epic has that ID; give an epic's ID, E-nnnn, as flai board --all lists them"},
	} {
		if _, errOut, code := runIn(t, root, "board", "--epic", tc.id); code == 0 || !strings.Contains(errOut, tc.says) {
			t.Errorf("board --epic %s: %d %s", tc.id, code, errOut)
		}
	}
}

// S-1067, ADR-0205: flai board prints an open block's reason on a line of
// its own under the card, and --json gives the thread a reason in flai
// serve's words names; a block with any other reason names no thread, and
// once the block is closed neither is shown.
func TestBoardShowsWhatABlockedStoryWaitsOn(t *testing.T) {
	t.Parallel()
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	root := tempProject(t)
	for _, args := range [][]string{{"epic", "new", "Epic"}, {"story", "new", "Asked", "--epic", "E-0001"}, {"story", "new", "Blocked", "--epic", "E-0001"}} {
		if _, errOut, code := runIn(t, root, args...); code != 0 {
			t.Fatalf("%v: %s", args, errOut)
		}
	}
	for _, name := range []string{"S-0001-asked.md", "S-0002-blocked.md"} {
		file := filepath.Join(root, "wip/kanban/stories", name)
		s, _ := os.ReadFile(file)
		_ = os.WriteFile(file, []byte(strings.Replace(string(s), "## Acceptance criteria\n- [ ]\n", "## Acceptance criteria\n- [x] ok\n", 1)), 0o644)
	}
	for _, args := range [][]string{
		{"move", "S-0001", "ready"}, {"move", "S-0001", "in-progress"}, {"move", "S-0002", "ready"}, {"move", "S-0002", "in-progress"},
		{"block", "S-0001", "--reason", "awaiting the operator on TH-0007"},
		{"block", "S-0002", "--reason", "waiting on TH-0007"},
	} {
		if _, errOut, code := runIn(t, root, args...); code != 0 {
			t.Fatalf("%v: %s", args, errOut)
		}
	}

	out, errOut, code := runIn(t, root, "board")
	if code != 0 {
		t.Fatalf("flai board: %s", errOut)
	}
	for _, want := range []string{"BLOCKED\n         blocked: awaiting the operator on TH-0007\n", "BLOCKED\n         blocked: waiting on TH-0007\n"} {
		if !strings.Contains(out, want) {
			t.Errorf("flai board prints %q under the card:\n%s", want, out)
		}
	}
	cards := boardCards(t, root)
	if c := cards["S-0001"]; c["blocked_reason"] != "awaiting the operator on TH-0007" || c["awaiting_thread"] != "TH-0007" {
		t.Errorf("S-0001's card: %v", c)
	}
	if c := cards["S-0002"]; c["blocked_reason"] != "waiting on TH-0007" || c["awaiting_thread"] != nil {
		t.Errorf("S-0002's card names no thread: %v", c)
	}

	if _, errOut, code := runIn(t, root, "unblock", "S-0001"); code != 0 {
		t.Fatalf("unblock: %s", errOut)
	}
	if out, _, _ := runIn(t, root, "board"); strings.Contains(out, "awaiting the operator on TH-0007") || !strings.Contains(out, "blocked: waiting on TH-0007") {
		t.Errorf("a closed block is not shown:\n%s", out)
	}
	if c := boardCards(t, root)["S-0001"]; c["blocked_reason"] != nil || c["awaiting_thread"] != nil {
		t.Errorf("S-0001's card once unblocked: %v", c)
	}
}

// boardCards is flai board --json's cards at root, by ID.
func boardCards(t *testing.T, root string) map[string]map[string]any {
	t.Helper()
	js, errOut, code := runIn(t, root, "board", "--json")
	var view struct {
		Columns map[string][]map[string]any `json:"columns"`
	}
	if code != 0 || json.Unmarshal([]byte(js), &view) != nil {
		t.Fatalf("flai board --json: %d %s %s", code, js, errOut)
	}
	cards := map[string]map[string]any{}
	for _, col := range view.Columns {
		for _, c := range col {
			cards[c["id"].(string)] = c
		}
	}
	return cards
}
