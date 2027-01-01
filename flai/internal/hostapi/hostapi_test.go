package hostapi

import (
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/actions"
	"github.com/bytepunx/system-flow/flai/internal/channel"
	"github.com/bytepunx/system-flow/flai/internal/docedit"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/messages"
	"github.com/bytepunx/system-flow/flai/internal/roles"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/usage"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

var t0 = time.Date(2026, 9, 20, 8, 0, 0, 0, time.UTC)

// harbour is an epic with a ready story (one task), a backlog story, and an
// archived done story with its task; one open thread on the ready story.
func harbour(t *testing.T) channel.Project {
	t.Helper()
	root := t.TempDir()
	manifest := "version: 1\nname: Harbour\nkey: harbour\nowner: olive\nlayout:\n  design: design\n  docs: docs\n  wip: wip\ndashboard:\n  notify_url: https://example.test/hook\n"
	if err := os.WriteFile(filepath.Join(root, "system-flow.yaml"), []byte(manifest), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, d := range []string{"wip/kanban/epics", "wip/kanban/stories", "wip/kanban/tasks", "wip/agents", "wip/archive", "wip/threads"} {
		_ = os.MkdirAll(filepath.Join(root, d), 0o755)
	}
	repo, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	mk := func(typ, title, parent string) *workitem.Item {
		it, err := repo.Create(workitem.NewOptions{Type: typ, Title: title, Parent: parent, Owner: "olive", Now: t0})
		if err != nil {
			t.Fatal(err)
		}
		if typ == workitem.Story {
			data, _ := os.ReadFile(it.Path)
			_ = os.WriteFile(it.Path, []byte(strings.Replace(string(data), "## Acceptance criteria\n- [ ]\n", "## Acceptance criteria\n- [x] works\n", 1)), 0o644)
			it, _ = repo.Get(it.ID)
		}
		return it
	}
	move := func(it *workitem.Item, states ...string) {
		for i, to := range states {
			if _, err := repo.Transition(it, to, "olive", "", t0.Add(time.Duration(i+1)*time.Minute)); err != nil {
				t.Fatalf("%s to %s: %v", it.ID, to, err)
			}
		}
	}
	mk(workitem.Epic, "Quay", "")
	berths := mk(workitem.Story, "Berths", "E-0001")
	mk(workitem.Task, "Dredge", berths.ID)
	move(berths, workitem.Ready)
	mk(workitem.Story, "Cranes", "E-0001")
	old := mk(workitem.Story, "Survey", "E-0001")
	oldTask := mk(workitem.Task, "Chart", old.ID)
	move(oldTask, workitem.Ready, workitem.InProgress, workitem.Done)
	move(old, workitem.Ready, workitem.InProgress, workitem.Review, workitem.Done)
	all, _ := repo.List(false)
	plan, err := repo.PlanArchive(all, []string{old.ID})
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.Archive(plan); err != nil {
		t.Fatal(err)
	}
	if _, err := threads.New(repo, threads.NewOptions{On: berths.ID, Title: "How deep?", Author: "olive", Text: "Eight metres?", Now: t0}); err != nil {
		t.Fatal(err)
	}
	return channel.Project{Key: "harbour", Name: "Harbour", Root: root}
}

func call(t *testing.T, p channel.Project, method, params string, into any) *channel.Error {
	t.Helper()
	m, ok := Methods("test", func() time.Time { return t0.Add(time.Hour) })[method]
	if !ok {
		t.Fatalf("no method %s", method)
	}
	res, rerr := m(context.Background(), p, json.RawMessage(params))
	if rerr != nil {
		return rerr
	}
	data, err := json.Marshal(res)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, into); err != nil {
		t.Fatalf("%s: %v\n%s", method, err, data)
	}
	if strings.Contains(string(data), p.Root) {
		t.Errorf("%s names a path on the host:\n%s", method, data)
	}
	return nil
}

func TestProjectInfo(t *testing.T) {
	var info ProjectInfo
	if err := call(t, harbour(t), "project.info", `{}`, &info); err != nil {
		t.Fatal(err)
	}
	if info.Name != "Harbour" || info.Key != "harbour" || info.Owner != "olive" || info.Layout["wip"] != "wip" ||
		info.Dashboard.NotifyURL != "https://example.test/hook" || !info.Dashboard.Autocommit || info.Flai != "test" || info.Version != 1 {
		t.Errorf("%+v", info)
	}
}

// ADR-0368: project.info reports the restart limit in effect and where it
// came from: the project's manifest, the host's configuration, or the
// default, as agent_restarts {limit, source}.
func TestProjectInfoReportsTheRestartLimitAndItsSource(t *testing.T) {
	p := harbour(t)
	info := func(host Host) map[string]any {
		t.Helper()
		res, e := MethodsFor("test", time.Now, host)["project.info"](context.Background(), p, json.RawMessage(`{}`))
		if e != nil {
			t.Fatal(e)
		}
		data, err := json.Marshal(res)
		if err != nil {
			t.Fatal(err)
		}
		var out map[string]any
		if err := json.Unmarshal(data, &out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	limit := func(n int) func() *int { return func() *int { return &n } }
	want := func(name string, got map[string]any, n float64, source string) {
		t.Helper()
		r, _ := got["agent_restarts"].(map[string]any)
		if r["limit"] != n || r["source"] != source || len(r) != 2 {
			t.Errorf("%s: agent_restarts = %v, want {limit: %v, source: %s}", name, got["agent_restarts"], n, source)
		}
	}
	want("no host value", info(Host{}), 2, "default")
	want("the host's unset", info(Host{AutoRestarts: func() *int { return nil }}), 2, "default")
	want("the host's", info(Host{AutoRestarts: limit(5)}), 5, "host")
	file := filepath.Join(p.Root, manifest.File)
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, append(data, "agent:\n  auto_restarts: 0\n"...), 0o644); err != nil {
		t.Fatal(err)
	}
	want("the project's over the host's", info(Host{AutoRestarts: limit(5)}), 0, "project")
	want("the project's", info(Host{}), 0, "project")
}

func TestBoardGet(t *testing.T) {
	p := harbour(t)
	var v struct {
		Columns map[string][]struct {
			ID, Type, Status, Parent string
			ParentTitle              string `json:"parent_title"`
			EnteredAt                string `json:"entered_at"`
			AgeSecs                  int64  `json:"age_in_column_seconds"`
			Tasks                    *workitem.TaskSummary
		}
		WIPLimits map[string]int `json:"wip_limits"`
		Order     []string
	}
	if err := call(t, p, "board.get", `{"all":true}`, &v); err != nil {
		t.Fatal(err)
	}
	ready := v.Columns["ready"]
	if len(ready) != 1 || ready[0].ID != "S-0001" || ready[0].Status != "ready" || ready[0].ParentTitle != "Quay" ||
		ready[0].EnteredAt != "2026-09-20T08:01:00Z" || ready[0].AgeSecs != 59*60 ||
		ready[0].Tasks == nil || *ready[0].Tasks != (workitem.TaskSummary{Ready: 1, Layers: 1}) {
		t.Errorf("ready: %+v", ready)
	}
	if len(v.Order) != 1 || v.Order[0] != "S-0001" || v.WIPLimits["ready"] == 0 {
		t.Errorf("order %v limits %v", v.Order, v.WIPLimits)
	}
	types := map[string]int{}
	for _, col := range v.Columns {
		for _, c := range col {
			types[c.Type]++
			if c.ID == "S-0003" || c.ID == "T-0002" {
				t.Errorf("an archived item is on the board: %s", c.ID)
			}
		}
	}
	if types["epic"] != 1 || types["story"] != 2 || types["task"] != 1 {
		t.Errorf("all: %v", types)
	}
	var stories struct {
		Columns map[string][]struct{ Type string }
	}
	_ = call(t, p, "board.get", `{}`, &stories)
	for _, col := range stories.Columns {
		for _, c := range col {
			if c.Type != "story" {
				t.Errorf("without all the board holds a %s", c.Type)
			}
		}
	}
}

// S-0753, ADR-0301 §2, §3: board.get answers the workflow's columns, each
// with its kind, WIP limit, and whether it is ordered and initial, and its
// transitions, each with who may make it and whether it needs a reason, so
// the dashboard draws the board from the answer alone. On the baseline
// these are its six columns and twelve moves; on a project whose workflow
// file adds testing between in-progress and review, renamed
// acceptance-review, testing is a column in its place with the limit the
// board sets it, and its moves are there, the one only the story's agent
// makes not the operator's.
func TestBoardGetAnswersTheWorkflow(t *testing.T) {
	type answer struct {
		Lanes       []workitem.Lane
		Transitions []workitem.BoardMove
	}
	find := func(t *testing.T, v answer, from, to string, types ...string) workitem.BoardMove {
		t.Helper()
		for _, m := range v.Transitions {
			if slices.Contains(m.From, from) && m.To == to && (types == nil || slices.Equal(m.Types, types)) {
				return m
			}
		}
		t.Fatalf("no transition from %s to %s in %+v", from, to, v.Transitions)
		return workitem.BoardMove{}
	}
	names := func(lanes []workitem.Lane) []string {
		var out []string
		for _, l := range lanes {
			out = append(out, l.Name)
		}
		return out
	}

	p := harbour(t)
	var v answer
	if err := call(t, p, "board.get", `{}`, &v); err != nil {
		t.Fatal(err)
	}
	if got, want := names(v.Lanes), []string{"backlog", "ready", "in-progress", "review", "done", "cancelled"}; !slices.Equal(got, want) {
		t.Errorf("baseline lanes %v, want %v", got, want)
	}
	if l := v.Lanes[0]; !l.Initial || !l.Ordered || l.Kind != "queue" {
		t.Errorf("backlog lane %+v", l)
	}
	if l := v.Lanes[2]; l.Initial || l.Kind != "active" || l.WIPLimit != 2 || !l.TakesLimit {
		t.Errorf("in-progress lane %+v", l)
	}
	if len(v.Transitions) != 12 {
		t.Errorf("baseline has %d transitions, want 12", len(v.Transitions))
	}
	if m := find(t, v, "review", "in-progress"); !m.Reason || !m.Operator || !slices.Equal(m.Effects, []string{"send-back"}) {
		t.Errorf("send back %+v", m)
	}
	if m := find(t, v, "review", "cancelled"); !m.Reason || m.Operator || !slices.Equal(m.By, []string{"cascade"}) {
		t.Errorf("review's cancellation %+v", m)
	}
	if m := find(t, v, "review", "done", "epic", "story"); m.Reason || !m.Operator || !slices.Equal(m.By, []string{"acceptance"}) {
		t.Errorf("acceptance %+v", m)
	}
	if m := find(t, v, "ready", "backlog"); m.Reason || !m.Operator || m.Effects == nil {
		t.Errorf("ready to backlog %+v", m)
	}

	p = harbour(t)
	file := filepath.Join(p.Root, "design", "workflows", "board.md")
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(testingWorkflow), 0o644); err != nil {
		t.Fatal(err)
	}
	repo, err := workitem.Open(p.Root)
	if err != nil {
		t.Fatal(err)
	}
	board, err := repo.LoadBoard()
	if err != nil {
		t.Fatal(err)
	}
	if err := board.SetLimit("testing", 4); err != nil {
		t.Fatal(err)
	}
	if err := board.Save("2026-11-16"); err != nil {
		t.Fatal(err)
	}
	v = answer{}
	if err := call(t, p, "board.get", `{}`, &v); err != nil {
		t.Fatal(err)
	}
	if got, want := names(v.Lanes), []string{"backlog", "ready", "in-progress", "testing", "acceptance-review", "shipped", "dropped"}; !slices.Equal(got, want) {
		t.Errorf("the project's lanes %v, want %v", got, want)
	}
	if l := v.Lanes[3]; l.Kind != "active" || l.WIPLimit != 4 || !l.TakesLimit || l.Ordered || l.Initial {
		t.Errorf("testing lane %+v", l)
	}
	if len(v.Transitions) != 13 {
		t.Errorf("the project's workflow has %d transitions, want 13", len(v.Transitions))
	}
	if m := find(t, v, "in-progress", "testing"); m.Reason || !m.Operator {
		t.Errorf("into testing %+v", m)
	}
	if m := find(t, v, "testing", "acceptance-review"); m.Operator || !slices.Equal(m.By, []string{"agent"}) {
		t.Errorf("testing to acceptance-review %+v: only the story's agent makes it", m)
	}
	if m := find(t, v, "testing", "dropped"); !m.Reason || !m.Operator {
		t.Errorf("testing's cancellation %+v", m)
	}
	if m := find(t, v, "acceptance-review", "in-progress"); !m.Reason || !m.Operator {
		t.Errorf("send back %+v", m)
	}
}

// boardSuitesWorkflow is a workflow file that renames in-progress doing and
// adds integration, an active state that runs two suites and the cluster's
// steps, with verify on three moves, a list, all at warn, and all, and
// verify_at's three points (ADR-0312 §2, §4, §6, D-0637).
const boardSuitesWorkflow = `---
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
  - {from: review, to: doing, effects: [send-back], rules: [reason-given]}
  - {from: [backlog, ready, doing, integration], to: cancelled, effects: [cancel], rules: [reason-given]}
  - {from: cancelled, to: backlog, effects: [reopen]}
verify_at: {batch: all, publish: [static], ci: [static, behavior]}
---
`

// boardSuitesAnswer is what board.get answers of the suites: the lanes'
// runs, the moves' verify, and verify_at, and the answer's JSON whole.
type boardSuitesAnswer struct {
	Lanes []struct {
		Name string
		Runs *workitem.BoardRuns
	}
	Transitions []struct {
		From   []string
		To     string
		Types  []string
		Verify *workitem.BoardVerify
	}
	VerifyAt *workitem.BoardVerifyAt `json:"verify_at"`
	raw      string
}

// boardSuitesGet is board.get's answer on p.
func boardSuitesGet(t *testing.T, p channel.Project) boardSuitesAnswer {
	t.Helper()
	var raw json.RawMessage
	if err := call(t, p, "board.get", `{}`, &raw); err != nil {
		t.Fatal(err)
	}
	var v boardSuitesAnswer
	if err := json.Unmarshal(raw, &v); err != nil {
		t.Fatal(err)
	}
	v.raw = string(raw)
	return v
}

// boardSuitesLines are the answer's suites, one line each: each move's
// verify, each lane's runs, and each point's suites.
func boardSuitesLines(v boardSuitesAnswer) []string {
	suites := func(s *workitem.BoardSuites) string {
		switch {
		case s == nil:
			return "none"
		case s.All:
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

// S-0814, ADR-0312 §2, §4, §6: board.get gives the dashboard the suites each
// move's verify needs, at its severity, what each state runs, its suites and
// its cluster steps, and the suites of verify_at's batch, publish, and ci.
// On the baseline that is every suite at warn on the move to review, every
// suite on the acceptance, review's deploy and checks, and every suite at
// the batch and in CI; on a workflow with an integration state that runs
// suites, what its file gives. A column that runs nothing, a move that needs
// no suite, and a point that runs none leave their key out, so a dashboard
// that does not read them reads the board as before.
func TestBoardGetGivesTheSuitesEachStepNeedsAndRuns(t *testing.T) {
	p := harbour(t)
	v := boardSuitesGet(t, p)
	if got, want := boardSuitesLines(v), []string{
		"verify in-progress > review epic story task: all, warn",
		"verify review > done epic story: all, refuse",
		"runs review: none, kluster deploy checks",
		"batch all", "publish none", "ci all",
	}; !slices.Equal(got, want) {
		t.Errorf("baseline suites\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	for _, want := range []string{
		`"runs":{"kluster":["deploy","checks"]}`,
		`"verify":{"suites":{"all":true},"severity":"warn"}`,
		`"verify_at":{"batch":{"all":true},"ci":{"all":true}}`,
	} {
		if !strings.Contains(v.raw, want) {
			t.Errorf("baseline JSON:\n%s\nwant it to hold\n%s", v.raw, want)
		}
	}
	if n := strings.Count(v.raw, `"runs":`); n != 1 {
		t.Errorf("baseline JSON gives runs %d times, want only review's", n)
	}
	if n := strings.Count(v.raw, `"verify":`); n != 2 {
		t.Errorf("baseline JSON gives verify %d times, want the move to review's and the acceptance's", n)
	}

	withWorkflow(t, boardSuitesWorkflow)
	v = boardSuitesGet(t, p)
	if got, want := boardSuitesLines(v), []string{
		"verify doing > integration epic story task: static behavior, refuse",
		"verify integration > review epic story task: all, warn",
		"verify review > done epic story: all, refuse",
		"runs integration: behavior integration, kluster deploy checks",
		"batch all", "publish static", "ci static behavior",
	}; !slices.Equal(got, want) {
		t.Errorf("the project's suites\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	for _, want := range []string{
		`"runs":{"suites":{"names":["behavior","integration"]},"kluster":["deploy","checks"]}`,
		`"verify":{"suites":{"names":["static","behavior"]},"severity":"refuse"}`,
		`"verify_at":{"batch":{"all":true},"publish":{"names":["static"]},"ci":{"names":["static","behavior"]}}`,
	} {
		if !strings.Contains(v.raw, want) {
			t.Errorf("the project's JSON:\n%s\nwant it to hold\n%s", v.raw, want)
		}
	}
}

func TestItemsListAndGet(t *testing.T) {
	p := harbour(t)
	var items []workitem.Item
	if err := call(t, p, "items.list", `{}`, &items); err != nil {
		t.Fatal(err)
	}
	if len(items) != 4 || items[0].Body != "" || !strings.HasPrefix(items[0].Path, "wip/kanban/") {
		t.Errorf("active items without bodies: %d %+v", len(items), items[0])
	}
	_ = call(t, p, "items.list", `{"archived":true,"bodies":true,"type":"story"}`, &items)
	archived := 0
	for _, it := range items {
		if it.Type != "story" || it.Body == "" {
			t.Errorf("%s: type %s body %d", it.ID, it.Type, len(it.Body))
		}
		if it.Archived {
			archived++
			if !strings.HasPrefix(it.Path, "wip/archive/") {
				t.Errorf("archived path: %s", it.Path)
			}
		}
	}
	if len(items) != 3 || archived != 1 {
		t.Errorf("stories with the archive: %d, archived %d", len(items), archived)
	}
	_ = call(t, p, "items.list", `{"status":"ready"}`, &items)
	if len(items) != 1 || items[0].ID != "S-0001" {
		t.Errorf("ready: %+v", items)
	}
	for params, want := range map[string]string{`{"type":"folder"}`: "type must be", `{"status":"finished"}`: "not a state", `{"type":7}`: "params"} {
		if err := call(t, p, "items.list", params, &items); err == nil || err.Code != channel.CodeInvalidParams || !strings.Contains(err.Message, want) {
			t.Errorf("%s: %+v", params, err)
		}
	}

	var n ItemCount
	if err := call(t, p, "items.count", `{}`, &n); err != nil || n.Active != 4 || n.Archived != 2 {
		t.Errorf("items.count: %+v %+v", err, n)
	}
	if err := call(t, p, "items.count", `[]`, &n); err == nil || err.Code != channel.CodeInvalidParams {
		t.Errorf("items.count with params that are not an object: %+v", err)
	}

	var got ItemWithChildren
	for _, id := range []string{"S-0001", "s-1", "S-01"} {
		if err := call(t, p, "item.get", `{"id":"`+id+`"}`, &got); err != nil || got.Item.ID != "S-0001" || len(got.Children) != 1 || got.Children[0].ID != "T-0001" || got.Item.Body == "" {
			t.Errorf("item.get %s: %+v %+v", id, err, got)
		}
	}
	// S-0176: a story with tasks has its task plan; anything else has none
	if got.Plan == nil || len(got.Plan.Tasks) != 1 || got.Plan.Tasks[0].State != workitem.PlanReady || len(got.Plan.Layers) != 1 {
		t.Errorf("item.get's plan: %+v", got.Plan)
	}
	got = ItemWithChildren{}
	if err := call(t, p, "item.get", `{"id":"T-0001"}`, &got); err != nil || got.Plan != nil {
		t.Errorf("a task has no plan: %+v %+v", err, got.Plan)
	}
	if err := call(t, p, "item.get", `{"id":"S-0003"}`, &got); err != nil || !got.Item.Archived || len(got.Children) != 1 {
		t.Errorf("an archived item and its task: %+v %+v", err, got)
	}
	if err := call(t, p, "item.get", `{"id":"S-0099"}`, &got); err == nil || err.Code != NotFound {
		t.Errorf("missing: %+v", err)
	}
	for _, id := range []string{"../../etc/passwd", "S-0001; rm -rf", "", "X-1"} {
		if err := call(t, p, "item.get", `{"id":"`+id+`"}`, &got); err == nil || err.Code != channel.CodeInvalidParams {
			t.Errorf("item.get %q: %+v", id, err)
		}
	}
}

// agedHarbour is harbour with every file's time an hour back, so that the
// item store trusts what it reads at once rather than inside its racy window,
// and its snapshot of each folder stays fresh (S-0606).
func agedHarbour(t *testing.T) channel.Project {
	t.Helper()
	p := harbour(t)
	past := time.Now().Add(-time.Hour)
	_ = filepath.WalkDir(p.Root, func(path string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			_ = os.Chtimes(path, past, past)
		}
		return nil
	})
	return p
}

// itemFile is the path of id's file under root's kanban or archive.
func itemFile(t *testing.T, root, id string) string {
	t.Helper()
	repo, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	it, err := repo.Get(id)
	if err != nil {
		t.Fatal(err)
	}
	return it.Path
}

// rewriteBehind changes the title of the item in path as another process
// would, with its time an hour back, so that only being told shows it.
func rewriteBehind(t *testing.T, path, from, to string) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), from) {
		t.Fatalf("%s has no %q", path, from)
	}
	if err := os.WriteFile(path, []byte(strings.Replace(string(data), from, to, 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	past := time.Now().Add(-time.Hour)
	_ = os.Chtimes(path, past, past)
}

// TestItemGetAnswersFromTheSnapshot: with flai serve's item snapshot on,
// item.get answers as it did with it off, for a story with its task and plan,
// a task, an archived story, and an unknown ID, and it lists the snapshot once
// a call, reading no file: an edit nobody reported is not seen until the
// store is told of it (S-0606).
func TestItemGetAnswersFromTheSnapshot(t *testing.T) {
	p := agedHarbour(t)
	ids := []string{"S-0001", "s-1", "T-0001", "S-0003", "S-0099"}
	answer := func(id string) string {
		var got json.RawMessage
		err := call(t, p, "item.get", `{"id":"`+id+`"}`, &got)
		if err != nil {
			return fmt.Sprintf("error %d %s", err.Code, err.Message)
		}
		return string(got)
	}
	before := map[string]string{}
	for _, id := range ids {
		before[id] = answer(id)
	}
	workitem.SnapshotItems(p.Root)
	t.Cleanup(func() { workitem.StopSnapshotItems(p.Root) })
	for _, id := range ids {
		if got := answer(id); got != before[id] {
			t.Errorf("item.get %s with the snapshot:\n%s\nwithout:\n%s", id, got, before[id])
		}
	}
	if !strings.HasPrefix(before["S-0099"], fmt.Sprintf("error %d", NotFound)) {
		t.Errorf("an unknown ID: %s", before["S-0099"])
	}

	story := itemFile(t, p.Root, "S-0001")
	var got ItemWithChildren
	_ = call(t, p, "item.get", `{"id":"S-0001"}`, &got)
	title := got.Item.Title
	rewriteBehind(t, story, "title: "+title, "title: Renamed behind the store")
	if e := call(t, p, "item.get", `{"id":"S-0001"}`, &got); e != nil || got.Item.Title != title {
		t.Errorf("an edit nobody reported was read: %+v %q", e, got.Item.Title)
	}
	rel, _ := filepath.Rel(p.Root, story)
	workitem.ItemChanged(p.Root, filepath.ToSlash(rel))
	if e := call(t, p, "item.get", `{"id":"S-0001"}`, &got); e != nil || got.Item.Title != "Renamed behind the store" {
		t.Errorf("a reported edit was not seen: %+v %q", e, got.Item.Title)
	}
}

// TestAWriteFlaiRanIsSeenAtOnce: a write the host API runs through flai, in
// another process, makes the snapshot look again when the run returns, so
// that the next item.get sees what it wrote without waiting for the watcher
// (S-0606).
func TestAWriteFlaiRanIsSeenAtOnce(t *testing.T) {
	p := agedHarbour(t)
	workitem.SnapshotItems(p.Root)
	t.Cleanup(func() { workitem.StopSnapshotItems(p.Root) })
	var got ItemWithChildren
	if e := call(t, p, "item.get", `{"id":"S-0001"}`, &got); e != nil {
		t.Fatal(e)
	}
	story := itemFile(t, p.Root, "S-0001")
	title := got.Item.Title
	run := func(_ context.Context, r Run) (Ran, error) {
		rewriteBehind(t, story, "title: "+title, "title: Written by flai")
		return Ran{Stdout: []byte(`{}`)}, nil
	}
	params := `{"id":"S-0001","to":"cancelled","reason":"not needed",` + rid + `}`
	if _, e := writeMethods(run, time.Now, Host{})["item.move"](context.Background(), p, json.RawMessage(params)); e != nil {
		t.Fatal(e)
	}
	if e := call(t, p, "item.get", `{"id":"S-0001"}`, &got); e != nil || got.Item.Title != "Written by flai" {
		t.Errorf("a write flai ran was not seen at once: %+v %q", e, got.Item.Title)
	}
}

func TestThreadsList(t *testing.T) {
	p := harbour(t)
	var list []struct {
		ID, Title, Status, Path, Story string
		Anchor                         struct{ Item string }
		Entries                        []struct{ At, Author, Text string }
	}
	if err := call(t, p, "threads.list", `{}`, &list); err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].ID != "TH-0001" || list[0].Story != "S-0001" || !strings.HasPrefix(list[0].Path, "wip/threads/") ||
		len(list[0].Entries) != 1 || list[0].Entries[0].Author != "olive" || list[0].Entries[0].Text != "Eight metres?" {
		t.Errorf("threads: %+v", list)
	}
	_ = call(t, p, "threads.list", `{"on":"S-0002"}`, &list)
	if len(list) != 0 {
		t.Errorf("threads on another story: %+v", list)
	}
	_ = call(t, p, "threads.list", `{"on":"S-1"}`, &list)
	if len(list) != 1 {
		t.Errorf("threads on the story in short padding: %+v", list)
	}
}

// S-1031 criterion 3, ADR-0402 § 1: threads.list serves each action a flai
// entry carries with the host action its method needs and whether the
// operator has it on for the project, which the thread's file does not hold;
// the entry's text is served as written, without its flai-actions block.
func TestThreadsListServesEachActionWithItsHostAction(t *testing.T) {
	p := harbour(t)
	repo, err := workitem.Open(p.Root)
	if err != nil {
		t.Fatal(err)
	}
	deploy := actions.Action{Method: "kluster.deploy", Params: map[string]any{"id": "S-0001"}, Label: "Deploy", Follow: actions.Follow{Kind: actions.FollowKluster, Story: "S-0001"}}
	th, err := threads.New(repo, threads.NewOptions{On: "S-0001", Title: "Sent back", Author: "flai", Text: "S-0001 conflicts with main.",
		Actions: []actions.Action{actions.RebaseAndResolve("S-0001"), deploy}, Now: t0})
	if err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(th.Path); strings.Contains(string(data), "host_action") || strings.Contains(string(data), `"enabled"`) {
		t.Errorf("the thread's file holds what is only served:\n%s", data)
	}
	for on, want := range map[bool][2]bool{false: {true, false}, true: {true, true}} {
		m := MethodsFor("test", func() time.Time { return t0.Add(time.Hour) }, Host{Enabled: func(action, root string) bool { return on && action == ActionKluster && root == p.Root }})
		res, rerr := m["threads.list"](context.Background(), p, json.RawMessage(`{"on":"S-0001"}`))
		if rerr != nil {
			t.Fatal(rerr)
		}
		data, _ := json.Marshal(res)
		type servedAction struct {
			Method     string         `json:"method"`
			Label      string         `json:"label"`
			Params     map[string]any `json:"params"`
			Follow     actions.Follow `json:"follow"`
			HostAction string         `json:"host_action"`
			Enabled    *bool          `json:"enabled"`
		}
		type entry struct {
			Text    string
			Actions []servedAction
		}
		type thread struct {
			ID      string
			Entries []entry
		}
		var list []thread
		if err := json.Unmarshal(data, &list); err != nil {
			t.Fatal(err)
		}
		i := slices.IndexFunc(list, func(x thread) bool { return x.ID == th.ID })
		if i < 0 || len(list[i].Entries) != 1 {
			t.Fatalf("kluster on %v: %s", on, data)
		}
		e := list[i].Entries[0]
		if e.Text != "S-0001 conflicts with main." {
			t.Errorf("the entry's text: %q", e.Text)
		}
		as := e.Actions
		if len(as) != 2 || as[0].Method != "accept.resolve" || as[0].Label != "Rebase and resolve" || as[0].Params["id"] != "S-0001" ||
			as[0].Follow.Kind != actions.FollowResolve || as[0].HostAction != "" || as[0].Enabled == nil || *as[0].Enabled != want[0] ||
			as[1].Method != "kluster.deploy" || as[1].HostAction != ActionKluster || as[1].Enabled == nil || *as[1].Enabled != want[1] {
			t.Errorf("kluster on %v: %s", on, data)
		}
	}
}

// S-1075, ADR-0408: threads.list serves what a thread asks the operator to
// waive, and beside it, while the thread is not resolved, the action that
// waives what is neither ticked nor waived, whose params item.criteria takes.
func TestThreadsListServesWhatAThreadAsksToWaive(t *testing.T) {
	p := harbour(t)
	repo, err := workitem.Open(p.Root)
	if err != nil {
		t.Fatal(err)
	}
	change := func(f func(*workitem.Item)) {
		t.Helper()
		it, err := repo.Get("S-0001")
		if err != nil {
			t.Fatal(err)
		}
		f(it)
		if err := repo.Save(it); err != nil {
			t.Fatal(err)
		}
	}
	change(func(it *workitem.Item) {
		it.Body = strings.Replace(it.Body, "- [x] works\n", "- [x] works\n- [ ] seen by hand\n- [ ] heard too\n", 1)
	})
	th, err := threads.New(repo, threads.NewOptions{On: "S-0001", Title: "Waive them?", Author: "agent-S-0001", Text: "Only the host shows it.", AskWaiver: []int{2, 3}, Now: t0})
	if err != nil {
		t.Fatal(err)
	}
	type served struct {
		ID  string `json:"id"`
		Ask *struct {
			Criteria  []threads.AskedCriterion `json:"criteria"`
			Unsettled []int                    `json:"unsettled"`
			Actions   []struct {
				Method  string          `json:"method"`
				Label   string          `json:"label"`
				Params  json.RawMessage `json:"params"`
				Enabled bool            `json:"enabled"`
			} `json:"actions"`
		} `json:"waiver_ask"`
	}
	ask := func() served {
		t.Helper()
		var list []served
		if err := call(t, p, "threads.list", `{"on":"S-0001","all":true}`, &list); err != nil {
			t.Fatal(err)
		}
		i := slices.IndexFunc(list, func(x served) bool { return x.ID == th.ID })
		if i < 0 || list[i].Ask == nil || len(list[i].Ask.Criteria) != 2 {
			t.Fatalf("threads.list does not serve the ask: %+v", list)
		}
		for _, x := range list {
			if x.ID != th.ID && x.Ask != nil {
				t.Errorf("%s asks no waiver and is served one", x.ID)
			}
		}
		return list[i]
	}
	waive := func(words string) {
		t.Helper()
		change(func(it *workitem.Item) {
			it.Waivers = append(it.Waivers, workitem.Waiver{Criterion: words, Reason: "r", By: "olive", At: "2026-12-28T20:00:00Z"})
		})
	}

	got := ask().Ask
	if len(got.Actions) != 1 || got.Actions[0].Label != "Waive criteria 2, 3" || !got.Actions[0].Enabled || !slices.Equal(got.Unsettled, []int{2, 3}) {
		t.Fatalf("both unsettled: %+v", got)
	}
	var params map[string]any
	if err := json.Unmarshal(got.Actions[0].Params, &params); err != nil {
		t.Fatal(err)
	}
	params["request_id"] = "waive-0001"
	raw, _ := json.Marshal(params)
	rec := &recorder{ran: Ran{Stdout: []byte(`{}`)}}
	if _, e := writeMethods(rec.run, time.Now, Host{})[got.Actions[0].Method](context.Background(), p, raw); e != nil {
		t.Fatalf("the served action's params are refused: %+v", e)
	}
	data, err := os.ReadFile(filepath.Join(p.Root, th.Anchor.Path))
	if err != nil {
		t.Fatal(err)
	}
	args := strings.Join(rec.runs[0].Args, " ")
	for _, want := range []string{"criteria waive S-0001", "--hash=" + docedit.Hash(string(data)), "--reason=As asked on " + th.ID} {
		if !strings.Contains(args, want) {
			t.Errorf("the served action runs %q, which lacks %q", args, want)
		}
	}

	waive("seen by hand")
	if got := ask().Ask; len(got.Actions) != 1 || got.Actions[0].Label != "Waive criterion 3" || got.Criteria[0].Waived == nil {
		t.Errorf("one waived: %+v", got)
	}
	if _, err := threads.Resolve(repo, th.ID, "olive", "Do the third.", t0.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if got := ask().Ask; len(got.Actions) != 0 || !slices.Equal(got.Unsettled, []int{3}) {
		t.Errorf("resolved: %+v", got)
	}
	if _, err := threads.Reply(repo, th.ID, "olive", "Open again.", t0.Add(2*time.Hour)); err != nil {
		t.Fatal(err)
	}
	waive("heard too")
	if got := ask().Ask; len(got.Actions) != 0 || len(got.Unsettled) != 0 {
		t.Errorf("both waived: %+v", got)
	}
}

// quiet is harbour with S-0001 in progress, S-0002 in review, a new S-0004 in
// progress, and a file to talk about: talking before its conversations.
func quiet(t *testing.T) channel.Project {
	t.Helper()
	p := harbour(t)
	repo, err := workitem.Open(p.Root)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repo.Create(workitem.NewOptions{Type: workitem.Story, Title: "Buoys", Parent: "E-0001", Owner: "olive", Now: t0}); err != nil {
		t.Fatal(err)
	}
	for id, state := range map[string]string{"S-0001": workitem.InProgress, "S-0002": workitem.Review, "S-0004": workitem.InProgress} {
		it, err := repo.Get(id)
		if err != nil {
			t.Fatal(err)
		}
		it.Status = state
		if err := repo.Save(it); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.MkdirAll(filepath.Join(p.Root, "design/system"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(p.Root, "design/system/quay.md"), []byte("# Quay\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

// talking is quiet with three conversations: MS-0001 from S-0001 to S-0002
// about its file, answered, so it awaits S-0001; MS-0002 from S-0002 to
// S-0001, closed; and MS-0003 from S-0002 to S-0004, which awaits S-0004.
func talking(t *testing.T) channel.Project {
	t.Helper()
	p := quiet(t)
	repo, err := workitem.Open(p.Root)
	if err != nil {
		t.Fatal(err)
	}
	send := func(from, to, text string, about ...string) *messages.Conversation {
		c, err := messages.Send(repo, messages.SendOptions{From: from, To: to, Author: "agent-" + from, Text: text, About: about, Now: t0})
		if err != nil {
			t.Fatal(err)
		}
		return c
	}
	first := send("S-0001", "S-0002", "Which berth?", "design/system/quay.md")
	if _, err := messages.Reply(repo, first.ID, "S-0002", "agent-S-0002", "The north one.", t0.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	second := send("S-0002", "S-0001", "Done with the crane?")
	if _, err := messages.Close(repo, second.ID, "olive", "settled on the quay", t0.Add(2*time.Minute)); err != nil {
		t.Fatal(err)
	}
	send("S-0002", "S-0004", "Buoy colours?")
	return p
}

type conversationView struct {
	ID, Title, From, To, Status, Awaiting, Path string
	About                                       []string
	Closed                                      bool
	ClosedReason                                string `json:"closed_reason"`
	Entries                                     []messages.Entry
}

func conversationIDs(list []conversationView) string {
	var out []string
	for _, c := range list {
		out = append(out, c.ID)
	}
	return strings.Join(out, " ")
}

// TestMessagesList: messages.list serves the open conversations of the
// project, or of one story named in any padding, and the closed ones too with
// all.
func TestMessagesList(t *testing.T) {
	p := talking(t)
	for params, want := range map[string]string{
		`{}`:                            "MS-0001 MS-0003",
		`{"all":true}`:                  "MS-0001 MS-0002 MS-0003",
		`{"story":"S-0001"}`:            "MS-0001",
		`{"story":"s-1","all":true}`:    "MS-0001 MS-0002",
		`{"story":"S-04"}`:              "MS-0003",
		`{"story":"S-0003","all":true}`: "",
	} {
		var list []conversationView
		if err := call(t, p, "messages.list", params, &list); err != nil {
			t.Fatalf("%s: %+v", params, err)
		}
		if list == nil {
			t.Errorf("%s: null, not a list", params)
		}
		if got := conversationIDs(list); got != want {
			t.Errorf("%s: %q, want %q", params, got, want)
		}
	}
	var list []conversationView
	_ = call(t, p, "messages.list", `{"all":true}`, &list)
	if c := list[1]; !c.Closed || c.ClosedReason != "settled on the quay" || c.Awaiting != "" || c.Status != "closed" {
		t.Errorf("a closed conversation: %+v", c)
	}
	if c := list[0]; c.Closed || c.Awaiting != "S-0001" || len(c.About) != 1 || c.About[0] != "design/system/quay.md" || len(c.Entries) != 2 {
		t.Errorf("an open conversation: %+v", c)
	}
	for _, params := range []string{`{"story":"../../etc"}`, `{"story":"T-0001"}`, `{"story":7}`} {
		if err := call(t, p, "messages.list", params, &list); err == nil || err.Code != channel.CodeInvalidParams {
			t.Errorf("messages.list %s: %+v", params, err)
		}
	}
}

// TestMessagesGet: messages.get serves one conversation in any padding with
// its entries, its about paths, and its state, and refuses an ID that is
// missing, malformed, or of no conversation.
func TestMessagesGet(t *testing.T) {
	p := talking(t)
	var c conversationView
	for _, id := range []string{"MS-0001", "ms-1", "1"} {
		c = conversationView{}
		if err := call(t, p, "messages.get", `{"id":"`+id+`"}`, &c); err != nil || c.ID != "MS-0001" {
			t.Fatalf("messages.get %s: %+v %+v", id, err, c)
		}
	}
	if c.From != "S-0001" || c.To != "S-0002" || c.Status != "open" || c.Closed || c.Awaiting != "S-0001" ||
		!strings.HasPrefix(c.Path, "wip/messages/MS-0001-") || len(c.About) != 1 || c.About[0] != "design/system/quay.md" {
		t.Errorf("messages.get: %+v", c)
	}
	if len(c.Entries) != 2 || c.Entries[0].Story != "S-0001" || c.Entries[0].Text != "Which berth?" ||
		c.Entries[1].Author != "agent-S-0002" || c.Entries[1].Text != "The north one." {
		t.Errorf("entries: %+v", c.Entries)
	}
	c = conversationView{}
	if err := call(t, p, "messages.get", `{"id":"MS-0002"}`, &c); err != nil || !c.Closed || c.ClosedReason != "settled on the quay" || c.Awaiting != "" || c.About == nil {
		t.Errorf("a closed conversation: %+v %+v", err, c)
	}
	if err := call(t, p, "messages.get", `{"id":"MS-0099"}`, &c); err == nil || err.Code != NotFound {
		t.Errorf("an unknown conversation: %+v", err)
	}
	for _, params := range []string{`{}`, `{"id":""}`, `{"id":"../../etc/passwd"}`, `{"id":"MS-*"}`, `{"id":"TH-0001"}`, `{"id":7}`} {
		if err := call(t, p, "messages.get", params, &c); err == nil || err.Code != channel.CodeInvalidParams {
			t.Errorf("messages.get %s: %+v", params, err)
		}
	}
}

// TestInboxDesignerCountsNoMessage: the operator's inbox, and its badge, which
// is its total, count no conversation between stories (S-0336): with
// conversations open that await either side, it answers as it did on the same
// project before they were written, and none of its entries is a message.
func TestInboxDesignerCountsNoMessage(t *testing.T) {
	answer := func(p channel.Project) (DesignerInbox, string) {
		t.Helper()
		var in DesignerInbox
		if err := call(t, p, "inbox.designer", `{}`, &in); err != nil {
			t.Fatal(err)
		}
		data, err := json.Marshal(in)
		if err != nil {
			t.Fatal(err)
		}
		return in, string(data)
	}
	before, beforeJSON := answer(quiet(t))
	after, afterJSON := answer(talking(t))
	// S-0002 in review: an inbox with something in it (olive wrote the thread last)
	if before.Total != 1 || before.Counts["review"] != 1 {
		t.Fatalf("before the conversations: %s", beforeJSON)
	}
	if afterJSON != beforeJSON {
		t.Errorf("the conversations changed the inbox\nbefore %s\nafter  %s", beforeJSON, afterJSON)
	}
	for _, e := range after.Entries {
		if _, counted := before.Counts[e.Kind]; !counted || strings.Contains(e.Key+e.Title+e.Path+e.Detail, "MS-") || strings.Contains(e.Path, "wip/messages") {
			t.Errorf("an entry from a conversation: %+v", e)
		}
	}
}

// TestItemGetExpectedCost: item.get prices an item's forecast, or else its
// estimate, at the project's cost per agent hour, and gives nothing before a
// story has been measured from its logs (ADR-0083).
func TestItemGetExpectedCost(t *testing.T) {
	p := harbour(t)
	repo, err := workitem.Open(p.Root)
	if err != nil {
		t.Fatal(err)
	}
	set := func(id string, edit func(*workitem.Item)) {
		it, err := repo.Get(id)
		if err != nil {
			t.Fatal(err)
		}
		edit(it)
		if err := repo.Save(it); err != nil {
			t.Fatal(err)
		}
	}
	var got ItemWithChildren
	set("S-0001", func(it *workitem.Item) { it.Estimate = "2h" })
	if err := call(t, p, "item.get", `{"id":"S-0001"}`, &got); err != nil || got.ExpectedCost != nil {
		t.Errorf("no story measured, no expected cost: %+v %+v", err, got.ExpectedCost)
	}
	// $6 over half an hour of agent work: $12 an hour
	set("S-0003", func(it *workitem.Item) {
		it.Usage = &usage.Usage{Source: usage.SourceLog, Seconds: 1800, Models: []usage.Model{{Model: "m", Input: 10, Cost: 6}}}
	})
	got = ItemWithChildren{}
	if err := call(t, p, "item.get", `{"id":"S-0001"}`, &got); err != nil || got.ExpectedCost == nil ||
		got.ExpectedCost.Cost != 24 || got.ExpectedCost.From != "estimate" || !got.ExpectedCost.Estimated {
		t.Errorf("an estimate of 2h at $12 an hour: %+v %+v", err, got.ExpectedCost)
	}
	got = ItemWithChildren{}
	if err := call(t, p, "item.get", `{"id":"T-0001"}`, &got); err != nil || got.ExpectedCost != nil {
		t.Errorf("an item with no duration has no expected cost: %+v %+v", err, got.ExpectedCost)
	}
}

// S-0534: a provider's budget state, as agent.status's state carries it to
// the dashboard's banner, names the provider, the limit, since, and until,
// and leaves out a limit, a status, and probing the state does not have.
func TestBudgetIsTheShapeTheDashboardReads(t *testing.T) {
	for _, c := range []struct {
		b    Budget
		want string
	}{
		{Budget{Provider: "claude-code", Limit: "usage_limit_reached", Status: 429, Since: "2026-10-28T05:30:00Z", Until: "2026-10-28T09:00:00Z", Probing: true},
			`{"provider":"claude-code","limit":"usage_limit_reached","status":429,"since":"2026-10-28T05:30:00Z","until":"2026-10-28T09:00:00Z","probing":true}`},
		{Budget{Provider: "codex", Since: "2026-10-28T07:55:00Z", Until: "2026-10-28T08:00:00Z"},
			`{"provider":"codex","since":"2026-10-28T07:55:00Z","until":"2026-10-28T08:00:00Z"}`},
	} {
		got, err := json.Marshal(c.b)
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != c.want {
			t.Errorf("budget:\n got %s\nwant %s", got, c.want)
		}
	}
}

// S-0420: agent.stream takes the name of any role the project runs as role,
// a role it defines, such as reviewer, and the built-in ones by name, from
// flai's baseline when the project has no file for them, besides orchestrate
// and analyze as before; a name it does not run is refused, naming those it
// does, and reaches no host.
func TestAgentStreamReadsAnyRoleByName(t *testing.T) {
	p := withRoles(t, withDocs(t))
	var asked []string
	host := Host{RoleStream: func(root, role string, after int64) (any, error) {
		asked = append(asked, role)
		return map[string]any{"role": role, "after": after}, nil
	}}
	m := MethodsFor("test", nil, host)["agent.stream"]
	for _, role := range []string{"reviewer", "planner", "orchestrator", "analyzer", "curator", "pusher", "orchestrate", "analyze"} {
		res, e := m(context.Background(), p, json.RawMessage(`{"role":"`+role+`","after":3}`))
		if e != nil {
			t.Fatalf("%s: %+v", role, e)
		}
		if b, _ := json.Marshal(res); string(b) != `{"after":3,"role":"`+role+`"}` {
			t.Errorf("%s answered %s", role, b)
		}
	}
	if len(asked) != 8 {
		t.Errorf("asked the host for %v", asked)
	}
	_, e := m(context.Background(), p, json.RawMessage(`{"role":"auditor"}`))
	if e == nil || e.Code != channel.CodeInvalidParams || !strings.Contains(e.Message, "one of analyzer, assistant, curator, delegate, merger, orchestrator, planner, pusher, reviewer; not \"auditor\"") {
		t.Errorf("a role the project does not run: %+v", e)
	}
	if len(asked) != 8 {
		t.Errorf("a refused read reached the host: %v", asked)
	}
}

// S-0420: ProjectRoles are every role file that loads, by name, and the
// baseline of each built-in role the project has no file for; a project's own
// file for a built-in role takes the baseline's place.
func TestProjectRolesAddTheBaselineOfEachBuiltInRole(t *testing.T) {
	p := withDocs(t)
	names := func() []string {
		var out []string
		for _, f := range ProjectRoles(p.Root) {
			out = append(out, f.Name+":"+f.Action)
		}
		return out
	}
	if got := names(); !slices.Equal(got, []string{"analyzer:analyze", "assistant:assistant", "curator:curate", "delegate:delegate", "merger:template-upgrade", "orchestrator:orchestrate", "planner:plan"}) {
		t.Errorf("with no role files: %v", got)
	}
	withRoles(t, p)
	planner := strings.NewReplacer("name: reviewer", "name: planner", "role: review", "role: plan", "action: review", "action: plan").Replace(reviewerRole)
	if err := os.WriteFile(filepath.Join(p.Root, "design", "workflows", "roles", "planner.md"), []byte(planner), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := names(); !slices.Equal(got, []string{"analyzer:analyze", "assistant:assistant", "curator:curate", "delegate:delegate", "merger:template-upgrade", "orchestrator:orchestrate", "planner:plan", "pusher:push", "reviewer:review"}) {
		t.Errorf("with role files: %v", got)
	}
	for _, f := range ProjectRoles(p.Root) {
		if f.Name == "planner" && !strings.Contains(f.Body, "You are the reviewer") {
			t.Errorf("the project's planner file did not take the baseline's place: %q", f.Body)
		}
	}
}

// S-0875: a project's file for a built-in role that names no indicator, as
// one made from a template before the key existed, takes the baseline's, so
// the planner's runs still show the blue brain; a role the project defines
// keeps none when its file names none.
func TestProjectRolesGiveABuiltInRoleTheBaselineIndicator(t *testing.T) {
	p := withDocs(t)
	withRoles(t, p)
	planner := strings.NewReplacer("name: reviewer", "name: planner", "role: review", "role: plan", "action: review", "action: plan").Replace(reviewerRole)
	if strings.Contains(planner, "indicator") {
		t.Fatal("the fixture names an indicator; the test needs a file that names none")
	}
	if err := os.WriteFile(filepath.Join(p.Root, "design", "workflows", "roles", "planner.md"), []byte(planner), 0o644); err != nil {
		t.Fatal(err)
	}
	want, ok := roles.BaselineFor("design", "plan")
	if !ok || want.Indicator == nil {
		t.Fatal("the baseline planner names no indicator")
	}
	got := map[string]*roles.Indicator{}
	for _, f := range ProjectRoles(p.Root) {
		got[f.Name] = f.Indicator
	}
	if in := got["planner"]; in == nil || *in != *want.Indicator {
		t.Errorf("planner's indicator = %+v, want the baseline's %+v", in, *want.Indicator)
	}
	if in := got["reviewer"]; in != nil {
		t.Errorf("reviewer, a role the project defines, took an indicator its file does not name: %+v", in)
	}
}
