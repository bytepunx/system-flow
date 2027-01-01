package workitem

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/workflow"
)

var t0 = time.Date(2026, 9, 15, 20, 0, 0, 0, time.UTC)

// newProject writes a minimal conforming repo and returns it opened.
func newProject(t *testing.T) *Repo {
	t.Helper()
	root := t.TempDir()
	manifest := "version: 1\nname: t\nkey: t\nlayout:\n  design: design\n  docs: docs\n  wip: wip\n"
	if err := os.WriteFile(filepath.Join(root, "system-flow.yaml"), []byte(manifest), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, d := range []string{"wip/kanban/epics", "wip/kanban/stories", "wip/kanban/tasks", "wip/agents", "wip/archive"} {
		_ = os.MkdirAll(filepath.Join(root, d), 0o755)
	}
	r, err := Open(filepath.Join(root, "wip"))
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func mustCreate(t *testing.T, r *Repo, typ, title, parent string) *Item {
	t.Helper()
	it, err := r.Create(NewOptions{Type: typ, Title: title, Parent: parent, Now: t0})
	if err != nil {
		t.Fatalf("create %s %q: %v", typ, title, err)
	}
	return it
}

func mustMove(t *testing.T, r *Repo, it *Item, to string, reason string) {
	t.Helper()
	items, _ := r.List(false)
	board, _ := r.LoadBoard()
	if _, err := r.Move(it, to, MoveOptions{Now: t0, Items: items, Board: board, Reason: reason, By: "test"}); err != nil {
		t.Fatalf("move %s to %s: %v", it.ID, to, err)
	}
	if err := r.Save(it); err != nil {
		t.Fatal(err)
	}
	if err := board.Save("2026-09-15"); err != nil {
		t.Fatal(err)
	}
}

func TestRoundTripRepositoryItems(t *testing.T) {
	if testing.Short() {
		t.Skip("integration: reads the monorepo")
	}
	// Every hand-written item in the monorepo must survive parse and marshal
	// byte for byte, so flai edits never churn unrelated lines.
	root := filepath.Join("..", "..", "..")
	if _, err := os.Stat(filepath.Join(root, "system-flow.yaml")); err != nil {
		t.Skip("monorepo not present")
	}
	r, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	items, err := r.List(true)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) < 20 {
		t.Fatalf("expected the bootstrapped items, got %d", len(items))
	}
	for _, p := range roundTripProblems(r.Flow(), items) {
		t.Error(p)
	}
	for _, typ := range Types {
		id, _ := r.NextID(typ)
		if !regexp.MustCompile(`^` + strings.ToUpper(typ[:1]) + `-\d{3,}$`).MatchString(id) {
			t.Errorf("NextID(%s) = %s", typ, id)
		}
	}
}

// roundTripProblems checks that each listed item's file survives parse and
// marshal byte for byte. It parses and compares one read of each file, since
// in a worktree wip/ is the live main checkout, where agents rewrite items
// while the test runs (I-0079): Save writes atomically, so one read is one
// whole version. A file gone since the list was archived or removed, and is
// skipped. Each item is judged against w, the workflow its repository runs.
func roundTripProblems(w workflow.Workflow, items []*Item) []string {
	var problems []string
	for _, listed := range items {
		data, err := os.ReadFile(listed.Path)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			problems = append(problems, fmt.Sprintf("%s: %v", listed.Path, err))
			continue
		}
		it, err := ParseItem(string(data))
		if err != nil {
			problems = append(problems, fmt.Sprintf("%s: %v", listed.Path, err))
			continue
		}
		if err := it.ValidateIn(w); err != nil {
			problems = append(problems, fmt.Sprintf("%s: %v", listed.Path, err))
		}
		if got := it.Marshal(); got != string(data) {
			problems = append(problems, fmt.Sprintf("%s: marshal differs from file\n--- got ---\n%s\n--- want ---\n%s", listed.Path, got, data))
		}
	}
	return problems
}

// TestRoundTripJudgesItemsByTheRepositorysOwnWorkflow reproduces I-0504: a
// story accepted through the validating lane, a state its project's workflow
// file adds. The old check judged each item by the baseline workflow, which
// has no such state, so the first such story failed every later run.
func TestRoundTripJudgesItemsByTheRepositorysOwnWorkflow(t *testing.T) {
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
	it := mustCreate(t, r, Story, "Accepted through the lane", "")
	for i, to := range []string{Ready, InProgress, Review, "validating", Done} {
		at := t0.Add(time.Duration(i+1) * time.Minute).Format(TimeFormat)
		it.Transitions = append(it.Transitions, Transition{To: to, At: at, By: "test"})
		it.Status, it.Updated = to, at
	}
	if err := r.Save(it); err != nil {
		t.Fatal(err)
	}
	items, err := r.List(true)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 {
		t.Fatalf("listed %d items, want 1", len(items))
	}
	if problems := roundTripProblems(r.Flow(), items); len(problems) > 0 {
		t.Errorf("judged by the project's workflow, round trip reported %q, want none", problems)
	}
	problems := roundTripProblems(workflow.Baseline(), items)
	if want := `transitions[3].to "validating" is not a state that can be entered`; len(problems) != 1 || !strings.Contains(problems[0], want) {
		t.Errorf("judged by the baseline, round trip reported %q, want one problem with %q", problems, want)
	}
}

// TestRoundTripItemsRewrittenSinceTheList reproduces I-0079: an item rewritten
// and another removed between the list and the check. The old check compared
// the listed item's marshal with a second read of its file, so it reported
// the rewritten item as "marshal differs from file" and ignored the error of
// the removed one.
func TestRoundTripItemsRewrittenSinceTheList(t *testing.T) {
	r := newProject(t)
	mustCreate(t, r, Story, "Rewritten mid-run", "")
	mustCreate(t, r, Story, "Archived mid-run", "")
	mustCreate(t, r, Story, "Left alone", "")
	items, err := r.List(true)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 3 {
		t.Fatalf("listed %d items, want 3", len(items))
	}
	rewritten, err := ReadItem(items[0].Path)
	if err != nil {
		t.Fatal(err)
	}
	rewritten.Updated = "2026-09-16T08:00:00Z"
	rewritten.Tags = append(rewritten.Tags, "planned")
	if err := r.Save(rewritten); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(items[1].Path); err != nil {
		t.Fatal(err)
	}
	if problems := roundTripProblems(r.Flow(), items); len(problems) > 0 {
		t.Errorf("round trip reported %d problems, want none:\n%s", len(problems), strings.Join(problems, "\n"))
	}
}

func TestRoundTripReportsAnUnreadableFile(t *testing.T) {
	r := newProject(t)
	mustCreate(t, r, Story, "Turned into a folder", "")
	items, err := r.List(false)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(items[0].Path); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(items[0].Path, 0o755); err != nil {
		t.Fatal(err)
	}
	if problems := roundTripProblems(r.Flow(), items); len(problems) != 1 {
		t.Errorf("round trip reported %q, want one problem for the unreadable file", problems)
	}
}

func TestScalar(t *testing.T) {
	cases := map[string]string{
		"plain title":         "plain title",
		"":                    `""`,
		"Three: four":         `"Three: four"`,
		"true":                `"true"`,
		"12":                  `"12"`,
		"ends with colon:":    `"ends with colon:"`,
		"has # comment":       `"has # comment"`,
		"flai new from x.y":   "flai new from x.y",
		"Tab\there":           `"Tab\there"`,
		"- leading dash":      `"- leading dash"`,
		"quote \"inside\" it": `"quote \"inside\" it"`,
		"what? really! (yes)": "what? really! (yes)",
	}
	for in, want := range cases {
		if got := Scalar(in); got != want {
			t.Errorf("Scalar(%q) = %s, want %s", in, got, want)
		}
	}
}

func TestValidate(t *testing.T) {
	good := &Item{ID: "S-0001", Type: Story, Nature: "feature", Title: "x", Status: Ready, Parent: "E-0001", Owner: "a",
		Created: "2026-09-15T10:00:00Z", Updated: "2026-09-15T10:00:00Z", Transitions: []Transition{{To: Ready, At: "2026-09-15T10:00:00Z", By: "a"}}}
	if err := good.Validate(); err != nil {
		t.Fatalf("valid item rejected: %v", err)
	}
	bad := *good
	bad.Status = InProgress
	if err := bad.Validate(); err == nil || !strings.Contains(err.Error(), "does not match the last transition") {
		t.Errorf("status mismatch not caught: %v", err)
	}
	bad = *good
	bad.Nature = "bug"
	if err := bad.Validate(); err == nil || !strings.Contains(err.Error(), "nature") {
		t.Errorf("bad nature not caught: %v", err)
	}
	bad = *good
	bad.Parent = "T-0001"
	if err := bad.Validate(); err == nil || !strings.Contains(err.Error(), "parent must be an epic") {
		t.Errorf("wrong parent type not caught: %v", err)
	}
	bad = *good
	bad.Created = "yesterday"
	if err := bad.Validate(); err == nil || !strings.Contains(err.Error(), "created") {
		t.Errorf("bad timestamp not caught: %v", err)
	}
	bad = *good
	bad.Blocked = []Block{{From: "2026-09-15T10:00:00Z", Reason: "a"}, {From: "2026-09-15T11:00:00Z", Reason: "b"}}
	if err := bad.Validate(); err == nil || !strings.Contains(err.Error(), "more than one open") {
		t.Errorf("two open blocks not caught: %v", err)
	}
}

// An item in a state the project's workflow file adds is valid in that
// workflow and not in the baseline's, so flai check and flai edit, which
// validate in the project's, take a story in it (S-0815).
func TestValidateInTakesTheStatesOfTheProjectsWorkflow(t *testing.T) {
	board, err := os.ReadFile("../workflow/testdata/e2e-board.md")
	if err != nil {
		t.Fatal(err)
	}
	w, prob := workflow.Parse("design/workflows/board.md", string(board))
	if prob != nil {
		t.Fatalf("the fixture: %s", prob)
	}
	it := &Item{ID: "S-0001", Type: Story, Nature: "feature", Title: "x", Status: "testing", Parent: "E-0001", Owner: "a",
		Created: "2026-09-15T10:00:00Z", Updated: "2026-09-15T12:00:00Z", Transitions: []Transition{
			{To: Ready, At: "2026-09-15T10:00:00Z", By: "a"},
			{To: InProgress, At: "2026-09-15T11:00:00Z", By: "a"},
			{To: "testing", At: "2026-09-15T12:00:00Z", By: "a"},
		}}
	if err := it.ValidateIn(w); err != nil {
		t.Errorf("a story in testing is invalid in the workflow that adds testing: %v", err)
	}
	err = it.Validate()
	if err == nil || !strings.Contains(err.Error(), `status "testing" must be one of`) || !strings.Contains(err.Error(), `transitions[2].to "testing" is not a state`) {
		t.Errorf("the baseline must refuse the status and the transition to testing: %v", err)
	}
}

func TestCreateAndLinkParents(t *testing.T) {
	r := newProject(t)
	e := mustCreate(t, r, Epic, "Ship it: now", "")
	if e.ID != "E-0001" || e.Status != Backlog || !strings.HasSuffix(e.Path, "E-0001-ship-it-now.md") {
		t.Fatalf("epic: %+v", e)
	}
	s := mustCreate(t, r, Story, "First slice", "E-0001")
	tk := mustCreate(t, r, Task, "Do a thing", "S-0001")
	if tk.Stream != "S-0001" || tk.Parent != "S-0001" {
		t.Errorf("task: %+v", tk)
	}
	e2, _ := r.Get("E-0001")
	if !strings.Contains(e2.Body, "## Stories\n- S-0001 First slice\n") {
		t.Errorf("epic body not linked:\n%s", e2.Body)
	}
	s2, _ := r.Get("S-0001")
	if !strings.Contains(s2.Body, "## Tasks\n- T-0001 Do a thing\n") {
		t.Errorf("story body not linked:\n%s", s2.Body)
	}
	mustCreate(t, r, Task, "Second thing", "S-0001")
	s3, _ := r.Get("S-0001")
	if !strings.Contains(s3.Body, "- T-0001 Do a thing\n- T-0002 Second thing\n\n## Notes") {
		t.Errorf("second task not appended cleanly:\n%s", s3.Body)
	}
	orig, _ := os.ReadFile(s3.Path)
	if s3.Marshal() != string(orig) {
		t.Error("created story does not round-trip")
	}
	if _, err := r.Create(NewOptions{Type: Task, Title: "orphan", Parent: "E-0001", Now: t0}); err == nil {
		t.Error("task under epic should fail")
	}
	// a story need not belong to an epic (S-0092)
	orphan, err := r.Create(NewOptions{Type: Story, Title: "x", Now: t0})
	if err != nil {
		t.Fatalf("story without an epic: %v", err)
	}
	if orphan.Parent != "" {
		t.Errorf("orphan story got a parent: %q", orphan.Parent)
	}
	if err := orphan.Validate(); err != nil {
		t.Errorf("orphan story is invalid: %v", err)
	}
	if _, err := r.Create(NewOptions{Type: Task, Title: "x", Now: t0}); err == nil {
		t.Error("task without a parent story should still fail")
	}
	if _, err := r.Create(NewOptions{Type: Story, Title: "x", Parent: "E-0001", Nature: "bug", Now: t0}); err == nil {
		t.Error("bad nature should fail")
	}
	_ = s
}

func TestMoveRules(t *testing.T) {
	r := newProject(t)
	mustCreate(t, r, Epic, "E", "")
	s := mustCreate(t, r, Story, "S", "E-0001")
	items, _ := r.List(false)
	board, _ := r.LoadBoard()
	if _, err := r.Move(s, Ready, MoveOptions{Now: t0, Items: items, Board: board}); err == nil || !strings.Contains(err.Error(), "Acceptance criteria") {
		t.Errorf("ready without criteria: %v", err)
	}
	s.Body = strings.Replace(s.Body, "## Acceptance criteria\n- [ ]\n", "## Acceptance criteria\n- [ ] works\n", 1)
	_ = r.Save(s)
	mustMove(t, r, s, Ready, "") // no tasks: the pulling agent writes them (ADR-0021)
	board, _ = r.LoadBoard()
	if len(board.Order) != 1 || board.Order[0] != "S-0001" {
		t.Errorf("ready story not added to pull order: %v", board.Order)
	}
	if _, err := r.Move(s, Done, MoveOptions{Now: t0, Items: items}); err == nil {
		t.Error("ready to done must be refused")
	}
	if _, err := r.Move(s, Cancelled, MoveOptions{Now: t0, Items: items}); err == nil || !strings.Contains(err.Error(), "--reason") {
		t.Errorf("cancel without reason: %v", err)
	}
	mustMove(t, r, s, InProgress, "") // still no tasks
	items, _ = r.List(false)
	if _, err := r.Move(s, Review, MoveOptions{Now: t0, Items: items}); err == nil || !strings.Contains(err.Error(), "needs at least one task before it goes to review") {
		t.Errorf("review without tasks: %v", err)
	}
	mustCreate(t, r, Task, "T", "S-0001")
	s, _ = r.Get("S-0001")
	// waived, so that it goes to review, and to done, unticked (S-0969, S-1070)
	s.Waivers = []Waiver{{Criterion: "works", Reason: "seen in review", By: "alex", At: t0.UTC().Format(TimeFormat)}}
	mustMove(t, r, s, Review, "")
	items, _ = r.List(false)
	if _, err := r.Move(s, Done, MoveOptions{Now: t0, Items: items}); err == nil || !strings.Contains(err.Error(), "T-0001 is backlog") {
		t.Errorf("done with open task: %v", err)
	}
	tk, _ := r.Get("T-0001")
	mustMove(t, r, tk, Ready, "")
	mustMove(t, r, tk, InProgress, "")
	mustMove(t, r, tk, Done, "") // tasks may skip review
	items, _ = r.List(false)
	s, _ = r.Get("S-0001")
	waivers := s.Waivers
	s.Waivers = nil
	if _, err := r.Move(s, Done, MoveOptions{Now: t0, Items: items}); err == nil || !strings.Contains(err.Error(), "unchecked") {
		t.Errorf("done with a criterion neither ticked nor waived: %v", err)
	}
	s.Waivers = waivers
	mustMove(t, r, s, Done, "")
	if s.Status != Done || len(s.Transitions) != 4 || s.Transitions[3].By != "test" {
		t.Errorf("history: %+v", s.Transitions)
	}
	if err := s.Validate(); err != nil {
		t.Errorf("moved item invalid: %v", err)
	}
	// review -> in-progress needs a reason and records it in Notes
	mustCreate(t, r, Story, "S2", "E-0001")
	mustCreate(t, r, Task, "T2", "S-0002")
	s2, _ := r.Get("S-0002")
	s2.Body = strings.Replace(s2.Body, "- [ ]\n", "- [x] ok\n", 1)
	_ = r.Save(s2)
	mustMove(t, r, s2, Ready, "")
	mustMove(t, r, s2, InProgress, "")
	mustMove(t, r, s2, Review, "")
	mustMove(t, r, s2, InProgress, "tests missing")
	if !strings.Contains(s2.Body, "moved to in-progress: tests missing") {
		t.Errorf("reason not recorded:\n%s", s2.Body)
	}
}

// S-0167, ADR-0055: every column but done has a way back one column.
func TestMoveBack(t *testing.T) {
	r := newProject(t)
	mustCreate(t, r, Epic, "E", "")
	s := mustCreate(t, r, Story, "S", "E-0001")
	s.Body = strings.Replace(s.Body, "## Acceptance criteria\n- [ ]\n", "## Acceptance criteria\n- [ ] works\n", 1)
	_ = r.Save(s)

	mustMove(t, r, s, Ready, "")
	mustMove(t, r, s, Backlog, "")
	if board, _ := r.LoadBoard(); len(board.Order) != 0 {
		t.Errorf("a story back in backlog keeps its place in the ready order: %v", board.Order)
	}
	mustMove(t, r, s, Ready, "")
	mustMove(t, r, s, InProgress, "")
	mustMove(t, r, s, Ready, "")
	if board, _ := r.LoadBoard(); len(board.Order) != 1 || board.Order[0] != "S-0001" {
		t.Errorf("a story back in ready is not in the pull order: %v", board.Order)
	}
	mustMove(t, r, s, Cancelled, "not now")
	mustMove(t, r, s, Backlog, "")
	want := []string{Ready, Backlog, Ready, InProgress, Ready, Cancelled, Backlog}
	if len(s.Transitions) != len(want) {
		t.Fatalf("history: %+v", s.Transitions)
	}
	for i, to := range want {
		if s.Transitions[i].To != to {
			t.Errorf("transition %d is to %s, want %s", i, s.Transitions[i].To, to)
		}
	}
	if err := s.Validate(); err != nil {
		t.Errorf("moved item invalid: %v", err)
	}

	// backlog has no way back, and cancelled goes back only to backlog
	items, _ := r.List(false)
	if _, err := r.Move(s, Cancelled, MoveOptions{Now: t0, Items: items, Reason: "x"}); err != nil {
		t.Fatal(err)
	}
	for _, to := range []string{Ready, InProgress, Review, Done} {
		if _, err := r.Move(s, to, MoveOptions{Now: t0, Items: items}); err == nil || !strings.Contains(err.Error(), "allowed: backlog") {
			t.Errorf("cancelled to %s: %v", to, err)
		}
	}
}

func TestDoneIsFinal(t *testing.T) {
	r := newProject(t)
	s := mustCreate(t, r, Story, "S", "")
	s.Status = Done
	s.Transitions = []Transition{{To: Done, At: t0.Format(TimeFormat), By: "test"}}
	items, _ := r.List(false)
	for _, to := range []string{Backlog, Ready, InProgress, Review, Cancelled} {
		if _, err := r.Move(s, to, MoveOptions{Now: t0, Items: items, Reason: "x"}); err == nil || !strings.Contains(err.Error(), "done is terminal") {
			t.Errorf("done to %s: %v", to, err)
		}
	}
}

func TestReopenUnderCancelledParent(t *testing.T) {
	r := newProject(t)
	e := mustCreate(t, r, Epic, "E", "")
	s := mustCreate(t, r, Story, "S", "E-0001")
	mustMove(t, r, s, Cancelled, "gone")
	mustMove(t, r, e, Cancelled, "gone")
	items, _ := r.List(false)
	if _, err := r.Move(s, Backlog, MoveOptions{Now: t0, Items: items}); err == nil || !strings.Contains(err.Error(), "parent E-0001 is cancelled") {
		t.Errorf("reopened under a cancelled epic: %v", err)
	}
	mustMove(t, r, e, Backlog, "")
	mustMove(t, r, s, Backlog, "")
}

func TestWIPWarningAndBlocks(t *testing.T) {
	r := newProject(t)
	mustCreate(t, r, Epic, "E", "")
	var stories []*Item
	for i := 0; i < 3; i++ {
		s := mustCreate(t, r, Story, "S", "E-0001")
		mustCreate(t, r, Task, "T", s.ID)
		s, _ = r.Get(s.ID)
		s.Body = strings.Replace(s.Body, "- [ ]\n", "- [ ] ok\n", 1)
		_ = r.Save(s)
		mustMove(t, r, s, Ready, "")
		stories = append(stories, s)
	}
	var warned bool
	for _, s := range stories {
		items, _ := r.List(false)
		board, _ := r.LoadBoard()
		w, err := r.Move(s, InProgress, MoveOptions{Now: t0, Items: items, Board: board})
		if err != nil {
			t.Fatal(err)
		}
		_ = r.Save(s)
		if len(w) > 0 {
			warned = true
		}
	}
	if !warned {
		t.Error("third in-progress story should warn about the WIP limit of 2")
	}
	s := stories[0]
	if err := BlockItem(s, "waiting", t0); err != nil {
		t.Fatal(err)
	}
	if err := BlockItem(s, "again", t0); err == nil {
		t.Error("double block should fail")
	}
	if !s.IsBlocked() {
		t.Error("should be blocked")
	}
	if err := UnblockItem(s, t0.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if s.IsBlocked() || s.Blocked[0].Until == "" {
		t.Error("unblock did not close interval")
	}
	if err := UnblockItem(s, t0); err == nil {
		t.Error("unblock when not blocked should fail")
	}
	_ = r.Save(s)
	back, _ := r.Get(s.ID)
	if len(back.Blocked) != 1 || back.Blocked[0].Reason != "waiting" {
		t.Errorf("blocked not persisted: %+v", back.Blocked)
	}
}

func TestStreamsAndIndex(t *testing.T) {
	r := newProject(t)
	mustCreate(t, r, Epic, "E", "")
	s := mustCreate(t, r, Story, "Stream me", "E-0001")
	n, err := r.OpenStream(s, StreamOptions{Agent: "bot", Session: "abc", Now: t0})
	if err != nil {
		t.Fatal(err)
	}
	if n.Stream != "S-0001" || n.Agent != "bot" || !strings.Contains(n.Body, "# S-0001 Stream me") || !strings.Contains(n.Body, "## Log\n\n### 2026-09-15T20:00:00Z\nStream opened.") {
		t.Errorf("narrative: %+v\n%s", n, n.Body)
	}
	if _, err := r.OpenStream(s, StreamOptions{Now: t0}); err == nil {
		t.Error("second open should fail")
	}
	later := t0.Add(30 * time.Minute)
	n2, err := r.LogStream("S-0001", "did a thing", StreamOptions{Agent: "bot2", Now: later})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(n2.Body, "### 2026-09-15T20:30:00Z\ndid a thing\n") || n2.Updated != "2026-09-15T20:30:00Z" || n2.Agent != "bot2" {
		t.Errorf("log: %+v\n%s", n2, n2.Body)
	}
	n3, err := r.LogStream("S-0001", "same second", StreamOptions{Now: later})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(n3.Body, "### 2026-09-15T20:30:00Z\ndid a thing\n\nsame second\n") || strings.Count(n3.Body, "### 2026-09-15T20:30:00Z") != 1 {
		t.Errorf("same-second log should share the heading:\n%s", n3.Body)
	}
	if _, err := r.LogStream("S-0009", "x", StreamOptions{Now: t0}); err == nil {
		t.Error("log to missing stream should fail")
	}
	items, _ := r.List(false)
	if err := r.WriteIndex(items, later); err != nil {
		t.Fatal(err)
	}
	idx, _ := os.ReadFile(filepath.Join(r.AgentsDir(), "index.md"))
	if !strings.Contains(string(idx), "| [S-0001](S-0001.md) | Stream me | backlog | bot2 | 2026-09-15T20:30:00Z |") {
		t.Errorf("index:\n%s", idx)
	}
}

func TestArchive(t *testing.T) {
	r := newProject(t)
	mustCreate(t, r, Epic, "E", "")
	s := mustCreate(t, r, Story, "S", "E-0001")
	mustCreate(t, r, Task, "T", "S-0001")
	_, _ = r.OpenStream(s, StreamOptions{Now: t0})
	items, _ := r.List(false)
	if _, err := r.PlanArchive(items, []string{"S-0001"}); err == nil {
		t.Error("archiving an open story should fail")
	}
	plan, _ := r.PlanArchive(items, nil)
	if len(plan.Items) != 0 {
		t.Errorf("nothing should be eligible yet: %v", plan.Items)
	}
	s, _ = r.Get("S-0001")
	s.Body = strings.Replace(s.Body, "- [ ]\n", "- [x] ok\n", 1)
	_ = r.Save(s)
	for _, st := range []string{Ready, InProgress, Done} {
		tk, _ := r.Get("T-0001")
		mustMove(t, r, tk, st, "")
	}
	for _, st := range []string{Ready, InProgress, Review, Done} {
		s, _ = r.Get("S-0001")
		mustMove(t, r, s, st, "")
	}
	items, _ = r.List(false)
	plan, err := r.PlanArchive(items, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Items) != 2 || len(plan.Narratives) != 1 {
		t.Fatalf("plan: %d items %d narratives", len(plan.Items), len(plan.Narratives))
	}
	if err := r.Archive(plan); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(r.ArchiveDir(), "kanban", "stories", "S-0001-s.md")); err != nil {
		entries, _ := os.ReadDir(filepath.Join(r.ArchiveDir(), "kanban", "stories"))
		names := []string{}
		for _, e := range entries {
			names = append(names, e.Name())
		}
		ids := []string{}
		for _, it := range plan.Items {
			ids = append(ids, it.ID+"@"+it.Path)
		}
		t.Errorf("story not archived; archive has %v, plan was %v", names, ids)
	}
	if _, err := os.Stat(filepath.Join(r.ArchiveDir(), "agents", "S-0001.md")); err != nil {
		t.Error("narrative not archived")
	}
	got, _ := r.Get("S-0001")
	if !got.Archived {
		t.Error("Get should find archived items")
	}
	for _, typ := range Types {
		if got := Folder(typ); got != map[string]string{Epic: "epics", Story: "stories", Task: "tasks"}[typ] {
			t.Errorf("Folder(%s) = %s", typ, got)
		}
	}
	if id, _ := r.NextID(Story); id != "S-0002" {
		t.Errorf("NextID must count archived items: %s", id)
	}
	items, _ = r.List(false)
	if _, err := r.PlanArchive(items, []string{"E-0001"}); err == nil {
		t.Error("open epic should not archive")
	}
}

// S-0176: a task carries after:, the tasks it waits for, written as
// canonical IDs; a story's names stories, a task's tasks, and an epic has
// none.
func TestCreateWithAfter(t *testing.T) {
	r := newProject(t)
	s, err := r.Create(NewOptions{Type: Story, Title: "S", Now: t0})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.Create(NewOptions{Type: Task, Title: "First", Parent: s.ID, Now: t0}); err != nil {
		t.Fatal(err)
	}
	second, err := r.Create(NewOptions{Type: Task, Title: "Second", Parent: s.ID, After: []string{" t-1", "T-0001", ""}, Now: t0})
	if err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(second.Path)
	if !strings.Contains(string(data), "\nafter: [T-0001]\n") {
		t.Errorf("a task's after in the front matter:\n%s", data)
	}
	back, err := ReadItem(second.Path)
	if err != nil {
		t.Fatal(err)
	}
	if err := back.Validate(); err != nil || back.Marshal() != string(data) {
		t.Errorf("a task with after does not round-trip: %v\n%s", err, back.Marshal())
	}
	for _, c := range []struct {
		opt  NewOptions
		want string
	}{
		{NewOptions{Type: Task, Title: "T", Parent: s.ID, After: []string{"S-0001"}}, `after "S-0001": name tasks of the same story, such as T-0001`},
		{NewOptions{Type: Story, Title: "S2", After: []string{"T-0001"}}, `after "T-0001": name stories, such as S-0001`},
		{NewOptions{Type: Epic, Title: "E", After: []string{"E-0001"}}, "only a story or a task waits for others in after, not an epic"},
	} {
		c.opt.Now = t0
		if _, err := r.Create(c.opt); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s with after %v: %v, want %q", c.opt.Type, c.opt.After, err, c.want)
		}
	}
	if _, err := CleanAfter(Task, "T-0003", []string{"T-3"}); err == nil || !strings.Contains(err.Error(), "a task cannot wait for itself") {
		t.Errorf("a task waiting for itself: %v", err)
	}

	it := *back
	it.After = []string{"S-0001"}
	if err := it.Validate(); err == nil || !strings.Contains(err.Error(), `after[0] "S-0001" is not a task ID like T-0001`) {
		t.Errorf("a story in a task's after: %v", err)
	}
	it.Type, it.ID, it.Parent, it.After = Epic, "E-0001", "", []string{"S-0001"}
	if err := it.Validate(); err == nil || !strings.Contains(err.Error(), "after is for stories and tasks, and this is an epic") {
		t.Errorf("an epic's after: %v", err)
	}
}
