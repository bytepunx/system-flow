package hostapi

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/agreement"
	"github.com/bytepunx/system-flow/flai/internal/channel"
	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/forge"
	"github.com/bytepunx/system-flow/flai/internal/mergequeue"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/verify"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// readPhase is, per read a command also prints, a valid call and the phase
// its work is timed under (S-0159).
var readPhase = map[string]struct{ params, phase string }{
	"item.show":         {`{"id":"S-0001"}`, "item.show"},
	"item.move.preview": {`{"id":"E-0001"}`, "cancel.preview"},
	"accept.preview":    {`{"id":"S-0001"}`, "accept.preview"},
	"stream.diff":       {`{"id":"S-0001"}`, "stream.diff"},
	"stats.get":         {`{"since":"12w","type":"story","by":"nature","bucket":"week"}`, "stats.compute"},
	"publish.preview":   {`{}`, "release.pending"},
	// S-0217
	"order.by":           {`{"policy":"wsjf"}`, "order.by"},
	"promote.candidates": {`{"limit":3}`, "promote.candidates"},
	"release.evaluate":   {`{}`, "release.evaluate"},
	// S-0394
	"forge.status": {`{"id":"S-0001"}`, "forge.status"},
	// S-1096
	"main.status": {`{}`, "main.status"},
	// S-1140
	"ledger.get": {`{}`, "ledger.get"},
}

// readRefused is, per read, params refused before anything is read.
var readRefused = map[string][]string{
	"item.show":         {`{"id":"--show"}`, `{"id":"../S-0001"}`},
	"item.move.preview": {`{"id":"../x"}`},
	"accept.preview":    {`{"id":"--no-push"}`},
	"stream.diff":       {`{"id":"../../etc"}`},
	"stats.get":         {`{"since":"30d; ls"}`, `{"type":"folder"}`, `{"by":"owner"}`, `{"bucket":"minute"}`, `{"bucket":"--json"}`},
	"publish.preview":   {`"--force"`},
	// S-0217
	"order.by":           {`{"policy":"random"}`, `{"policy":"--apply"}`, `{"policy":3}`},
	"promote.candidates": {`{"limit":-1}`, `{"limit":"3"}`},
	"release.evaluate":   {`"--apply"`, `[1]`},
	// S-0394
	"forge.status": {`{"id":"T-0001"}`, `{"id":"E-0001"}`, `{"id":"../S-0001"}`, `{"id":"S-0001 --json"}`, `{}`, `[]`},
	// S-1096
	"main.status": {`"--all"`, `[1]`},
	// S-1140
	"ledger.get": {`"--json"`, `["TH-0001"]`},
}

func TestEveryReadIsCovered(t *testing.T) {
	reads := readMethods(time.Now, Host{})
	for name := range reads {
		if _, ok := readPhase[name]; !ok {
			t.Errorf("%s has no call in readPhase", name)
		}
		if len(readRefused[name]) == 0 {
			t.Errorf("%s has no refusals in readRefused", name)
		}
		if _, ok := specs()[name]; ok {
			t.Errorf("%s is still in the write table, which starts flai for it", name)
		}
	}
	if len(readPhase) != len(reads) || len(readRefused) != len(reads) {
		t.Errorf("readPhase names %d, readRefused %d, there are %d reads", len(readPhase), len(readRefused), len(reads))
	}
}

func TestAReadRefusesWhatIsNotDataBeforeReadingAnything(t *testing.T) {
	// a root that does not exist: anything past validation fails otherwise
	p := channel.Project{Key: "nowhere", Root: "/nonexistent/flai-test"}
	reads := readMethods(time.Now, Host{})
	for name, all := range readRefused {
		for _, params := range all {
			_, rerr := reads[name](context.Background(), p, json.RawMessage(params))
			if rerr == nil || rerr.Code != channel.CodeInvalidParams {
				t.Errorf("%s %s: %+v, want invalid params", name, params, rerr)
			}
		}
	}
}

func TestAReadIsAnsweredInThisProcess(t *testing.T) {
	p := harbour(t)
	table := Methods("test", func() time.Time { return t0.Add(time.Hour) })
	for name, call := range readPhase {
		got := phases(t, func(ctx context.Context) error {
			// the harbour is not a git repository: stream.diff and
			// publish.preview fail, as flai itself does there
			_, _ = table[name](ctx, p, json.RawMessage(call.params))
			return nil
		})
		if got[call.phase] != 1 {
			t.Errorf("%s: phase %s counted %d times, want once; phases %v", name, call.phase, got[call.phase], got)
		}
		for phase := range got {
			if strings.HasPrefix(phase, "exec.flai") {
				t.Errorf("%s started flai: phases %v", name, got)
			}
		}
	}
}

func TestAReadAnswersAsFlaiDid(t *testing.T) {
	p := harbour(t)
	table := Methods("test", func() time.Time { return t0.Add(time.Hour) })
	call := func(name, params string) (Written, *channel.Error) {
		res, rerr := table[name](context.Background(), p, json.RawMessage(params))
		w, _ := res.(Written)
		return w, rerr
	}

	w, rerr := call("item.show", `{"id":"S-1"}`)
	var shown struct{ ID, Hash string }
	if rerr != nil || json.Unmarshal(w.Data, &shown) != nil || shown.ID != "S-0001" || len(shown.Hash) != 64 || w.Warnings == nil {
		t.Errorf("item.show: %s %+v %+v", w.Data, w.Warnings, rerr)
	}

	// an ID that names nothing is the caller's mistake, as it was from flai
	if _, rerr := call("item.show", `{"id":"S-0099"}`); rerr == nil || rerr.Code != NotFound || !strings.Contains(rerr.Message, "S-0099 not found") {
		t.Errorf("item.show of nothing: %+v", rerr)
	}
	// a story not in review cannot be accepted: flai's failure, said as it said it
	if _, rerr := call("accept.preview", `{"id":"S-0001"}`); rerr == nil || rerr.Code != channel.CodeInternal || rerr.Message != "S-0001 is ready; a story is accepted from review" {
		t.Errorf("accept.preview of a ready story: %+v", rerr)
	}

	w, rerr = call("item.move.preview", `{"id":"E-0001"}`)
	var cancel struct {
		DryRun    bool `json:"dry_run"`
		Cancelled []struct{ ID string }
	}
	if rerr != nil || json.Unmarshal(w.Data, &cancel) != nil || !cancel.DryRun || len(cancel.Cancelled) == 0 {
		t.Errorf("item.move.preview: %s %+v", w.Data, rerr)
	}

	// S-0217: no policy is the manifest's, fifo when it names none, and the
	// order is computed, never applied
	w, rerr = call("order.by", `{}`)
	var order struct {
		Policy  string
		Applied bool
		Stories []struct{ ID string }
	}
	if rerr != nil || json.Unmarshal(w.Data, &order) != nil || order.Policy != "fifo" || order.Applied || order.Stories == nil {
		t.Errorf("order.by: %s %+v", w.Data, rerr)
	}
	w, rerr = call("promote.candidates", `{}`)
	var promote struct {
		Policy string
		Others []struct{ ID string }
	}
	if rerr != nil || json.Unmarshal(w.Data, &promote) != nil || promote.Policy != "fifo" {
		t.Errorf("promote.candidates: %s %+v", w.Data, rerr)
	}
}

// S-0394: forge.status answers a story's pull request as flai serve kept
// it, without its events, and null for a story it has read none for.
func TestForgeStatusAnswersTheKeptPullRequest(t *testing.T) {
	p := harbour(t)
	repo, err := workitem.Open(p.Root)
	if err != nil {
		t.Fatal(err)
	}
	kept := forge.Status{
		Story: "S-0001", PullRequest: 7, URL: "https://forge.test/harbour/pull/7", HeadSHA: "abc123", ReadAt: "2026-10-17T10:00:00Z",
		Checks:  []forge.CheckStatus{{Name: "test", State: forge.CheckFailed, URL: "https://forge.test/runs/1", Since: "2026-10-17T09:59:00Z"}},
		Reviews: []forge.ReviewStatus{{Author: "olive", State: forge.ReviewChangesRequested, URL: "https://forge.test/harbour/pull/7#r1", Body: "Deeper."}},
		Events:  []forge.StatusEvent{{At: "2026-10-17T09:59:00Z", Kind: forge.EventCheck, Name: "test", To: "failed", Commit: "abc123"}},
	}
	if err := forge.WriteStatus(repo.CacheDir(), kept); err != nil {
		t.Fatal(err)
	}
	table := Methods("test", func() time.Time { return t0.Add(time.Hour) })
	call := func(params string) (Written, *channel.Error) {
		res, rerr := table["forge.status"](context.Background(), p, json.RawMessage(params))
		w, _ := res.(Written)
		return w, rerr
	}

	// any zero padding names the story
	w, rerr := call(`{"id":"S-1"}`)
	if rerr != nil {
		t.Fatalf("forge.status of a story with kept state: %+v", rerr)
	}
	var got struct {
		Story       string          `json:"story"`
		PullRequest json.RawMessage `json:"pull_request"`
	}
	if err := json.Unmarshal(w.Data, &got); err != nil {
		t.Fatalf("%v\n%s", err, w.Data)
	}
	var pr forge.Status
	if err := json.Unmarshal(got.PullRequest, &pr); err != nil {
		t.Fatalf("%v\n%s", err, w.Data)
	}
	if got.Story != "S-0001" || pr.PullRequest != 7 || pr.URL != kept.URL || pr.HeadSHA != "abc123" ||
		len(pr.Checks) != 1 || pr.Checks[0].State != forge.CheckFailed || len(pr.Reviews) != 1 || pr.Reviews[0].Body != "Deeper." {
		t.Errorf("forge.status: %s", w.Data)
	}
	if strings.Contains(string(w.Data), `"events"`) {
		t.Errorf("forge.status answered the events: %s", w.Data)
	}

	// a story flai serve has read no pull request for
	w, rerr = call(`{"id":"S-0002"}`)
	if rerr != nil || string(w.Data) != `{"story":"S-0002","pull_request":null,"push":null,"push_due":false}` {
		t.Errorf("forge.status of a story without kept state: %s %+v", w.Data, rerr)
	}

	// an ID that names nothing is the caller's mistake, as for every read
	if _, rerr := call(`{"id":"S-0099"}`); rerr == nil || rerr.Code != NotFound || !strings.Contains(rerr.Message, "S-0099 not found") {
		t.Errorf("forge.status of nothing: %+v", rerr)
	}
	// a task or an epic has no pull request: refused, saying what to give
	for _, id := range []string{"T-0001", "E-1"} {
		if _, rerr := call(`{"id":"` + id + `"}`); rerr == nil || rerr.Code != channel.CodeInvalidParams || !strings.Contains(rerr.Message, "give a story's ID") {
			t.Errorf("forge.status of %s: %+v", id, rerr)
		}
	}

	// a corrupt file is a failure that says what to do, with the path in the project
	if err := os.WriteFile(forge.StatusPath(repo.CacheDir(), "S-0002"), []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, rerr := call(`{"id":"S-0002"}`); rerr == nil || rerr.Code != channel.CodeInternal ||
		!strings.Contains(rerr.Message, "delete it") || !strings.Contains(rerr.Message, filepath.Join(".flai-cache", "forge", "status", "S-0002.json")) || strings.Contains(rerr.Message, p.Root) {
		t.Errorf("forge.status of a corrupt file: %+v", rerr)
	}
}

// forgeStatusPush is forge.status's answer for story in p, on a host with
// the forge host action on, as its push keys decode.
type forgeStatusPush struct {
	Story   string          `json:"story"`
	Push    json.RawMessage `json:"push"`
	PushDue bool            `json:"push_due"`
	Actions []ServedAction  `json:"actions"`
}

// forgeStatusOf calls forge.status for story in p with the forge host action
// on, and decodes its answer.
func forgeStatusOf(t *testing.T, p channel.Project, story string) (forgeStatusPush, string, *channel.Error) {
	t.Helper()
	host := Host{Enabled: func(a, root string) bool { return a == ActionForge && root == p.Root }}
	res, rerr := readMethods(time.Now, host)["forge.status"](context.Background(), p, json.RawMessage(`{"id":"`+story+`"}`))
	if rerr != nil {
		return forgeStatusPush{}, "", rerr
	}
	w, _ := res.(Written)
	var got forgeStatusPush
	if err := json.Unmarshal(w.Data, &got); err != nil {
		t.Fatalf("%v\n%s", err, w.Data)
	}
	return got, string(w.Data), nil
}

// keepPush writes state as what flai serve last did for story's branch.
func keepPush(t *testing.T, repo *workitem.Repo, story, state string) {
	t.Helper()
	path := keptPushPath(repo.CacheDir(), story)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(state), 0o644); err != nil {
		t.Fatal(err)
	}
}

// S-1042: forge.status answers what flai last did for a story's branch, and
// a push is due, with Push to the forge served under the forge host action,
// for a story in review under pull-request acceptance that flai has pushed
// nothing for, or whose last push failed or was skipped; none is due once
// it pushed, under local acceptance, or for a story not in review.
func TestForgeStatusAnswersWhetherAPushIsDue(t *testing.T) {
	p := underPullRequest(t, harbour(t))
	repo, err := workitem.Open(p.Root)
	if err != nil {
		t.Fatal(err)
	}
	toReview(t, repo, "S-0001", t0.Add(time.Hour))
	due := func(what string, got forgeStatusPush, data string) {
		t.Helper()
		if !got.PushDue || len(got.Actions) != 1 {
			t.Fatalf("%s: %s, want a push due with one action", what, data)
		}
		a := got.Actions[0]
		if a.Method != "forge.push" || a.Params["id"] != "S-0001" || a.Label != "Push to the forge" || a.HostAction != ActionForge || !a.Enabled {
			t.Errorf("%s: served %+v, want forge.push for S-0001 under forge, on", what, a)
		}
	}

	// nothing pushed yet
	got, data, rerr := forgeStatusOf(t, p, "S-0001")
	if rerr != nil {
		t.Fatalf("forge.status with no push kept: %+v", rerr)
	}
	if string(got.Push) != "null" {
		t.Errorf("no push kept: push is %s, want null", got.Push)
	}
	due("no push kept", got, data)

	// a push that failed, or one that was skipped, is due again
	for _, outcome := range []string{"failed", "skipped"} {
		keepPush(t, repo, "S-0001", `{"story":"S-0001","outcome":"`+outcome+`","reason":"git push origin story/S-0001 failed: rejected; fetch and push again","at":"2026-12-24T10:00:00Z","local_head":"abc1234","thread":"TH-0009"}`)
		got, data, rerr = forgeStatusOf(t, p, "S-0001")
		if rerr != nil {
			t.Fatalf("forge.status after a %s push: %+v", outcome, rerr)
		}
		var push keptPush
		if err := json.Unmarshal(got.Push, &push); err != nil || push.Outcome != outcome || !strings.Contains(push.Reason, "rejected") || push.Thread != "TH-0009" {
			t.Errorf("a %s push: push is %s, want its outcome, reason, and thread", outcome, got.Push)
		}
		due("a "+outcome+" push", got, data)
	}

	// a pushed story is not due, and its push is given without the keys the
	// page does not need
	keepPush(t, repo, "S-0001", `{"story":"S-0001","outcome":"pushed","at":"2026-12-24T10:00:00Z","local_head":"abc1234","remote_head":"abc1234","last_pushed":"abc1234","pushed_at":"2026-12-24T10:00:00Z","forced":true,"pull_request":7,"url":"https://github.com/o/r/pull/7","request":"opened"}`)
	got, data, rerr = forgeStatusOf(t, p, "S-0001")
	if rerr != nil {
		t.Fatalf("forge.status after a push: %+v", rerr)
	}
	var push keptPush
	if err := json.Unmarshal(got.Push, &push); err != nil || push.Outcome != "pushed" || push.LastPushed != "abc1234" || push.PushedAt == "" || !push.Forced || push.PullRequest != 7 || push.URL != "https://github.com/o/r/pull/7" {
		t.Errorf("a pushed story: push is %s", got.Push)
	}
	if got.PushDue || strings.Contains(data, `"actions"`) || strings.Contains(data, "remote_head") {
		t.Errorf("a pushed story: %s, want no push due, no actions, and only the page's keys", data)
	}

	// a story not in review is not due under pull-request acceptance
	if got, data, rerr = forgeStatusOf(t, p, "S-0002"); rerr != nil || got.PushDue || strings.Contains(data, `"actions"`) {
		t.Errorf("a story in backlog: %s %+v, want no push due", data, rerr)
	}

	// a malformed push file is a failure that says what to do, with the path in the project
	keepPush(t, repo, "S-0001", "{")
	if _, _, rerr := forgeStatusOf(t, p, "S-0001"); rerr == nil || rerr.Code != channel.CodeInternal ||
		!strings.Contains(rerr.Message, "delete it") || !strings.Contains(rerr.Message, filepath.Join(".flai-cache", "forge", "S-0001.json")) || strings.Contains(rerr.Message, p.Root) {
		t.Errorf("forge.status of a malformed push file: %+v", rerr)
	}

	// under local acceptance a story in review is not due
	local := harbour(t)
	lrepo, err := workitem.Open(local.Root)
	if err != nil {
		t.Fatal(err)
	}
	toReview(t, lrepo, "S-0001", t0.Add(time.Hour))
	if got, data, rerr = forgeStatusOf(t, local, "S-0001"); rerr != nil || got.PushDue || strings.Contains(data, `"actions"`) {
		t.Errorf("under local acceptance: %s %+v, want no push due", data, rerr)
	}
}

// reviewing is harbour with Berths, S-0001, in review, the thread on it
// open and no flai verify result, and a batch in the merge queue's state.
func reviewing(t *testing.T) (channel.Project, *workitem.Repo) {
	t.Helper()
	p := harbour(t)
	repo, err := workitem.Open(p.Root)
	if err != nil {
		t.Fatal(err)
	}
	toReview(t, repo, "S-0001", t0.Add(time.Hour))
	state := mergequeue.StatePath(repo.CacheDir())
	_ = os.MkdirAll(filepath.Dir(state), 0o755)
	if err := os.WriteFile(state, []byte(`{"enqueued":[],"batch":{"stories":["S-0001"],"step":"verify"},"outcomes":[]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	return p, repo
}

// toReview moves story, ready, to in-progress and then to review at at.
func toReview(t *testing.T, repo *workitem.Repo, story string, at time.Time) {
	t.Helper()
	for _, st := range []string{workitem.InProgress, workitem.Review} {
		it, err := repo.Get(story)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := repo.Transition(it, st, "olive", "", at); err != nil {
			t.Fatalf("%s to %s: %v", story, st, err)
		}
	}
}

// boardQueue is board.get's queue at p, and the queue mergequeue.Compute
// gives for repo, both as JSON decodes them.
func boardQueue(t *testing.T, p channel.Project, repo *workitem.Repo) (got map[string]any, want any) {
	t.Helper()
	var v struct {
		Queue map[string]any `json:"queue"`
	}
	if err := call(t, p, "board.get", `{}`, &v); err != nil {
		t.Fatal(err)
	}
	q, err := mergequeue.Compute(execx.System{}, repo)
	if err != nil {
		t.Fatal(err)
	}
	data, _ := json.Marshal(q)
	_ = json.Unmarshal(data, &want)
	return v.Queue, want
}

// S-0398, ADR-0173: board.get carries the merge queue as flai queue gives
// it: the reasons of a story in review that is not eligible, and the batch
// and its step. Under pull-request acceptance the queue is off, with the
// reason, and lists no story.
func TestBoardGetCarriesTheMergeQueue(t *testing.T) {
	p, repo := reviewing(t)
	got, want := boardQueue(t, p, repo)
	if !reflect.DeepEqual(got, want) {
		t.Errorf("board.get queue:\n%v\nwant flai queue's:\n%v", got, want)
	}
	in, _ := got["ineligible"].([]any)
	if el, _ := got["eligible"].([]any); got["mode"] != "local" || el == nil || len(el) != 0 || len(in) != 1 {
		t.Fatalf("queue: %v", got)
	}
	var kinds []string
	for _, r := range in[0].(map[string]any)["reasons"].([]any) {
		kinds = append(kinds, r.(map[string]any)["kind"].(string))
	}
	if strings.Join(kinds, " ") != "verify_missing thread_open" {
		t.Errorf("S-0001's reasons: %v", kinds)
	}
	if b, _ := got["batch"].(map[string]any); b["step"] != "verify" || !reflect.DeepEqual(b["stories"], []any{"S-0001"}) {
		t.Errorf("batch: %v", got["batch"])
	}

	m := filepath.Join(p.Root, "system-flow.yaml")
	data, _ := os.ReadFile(m)
	_ = os.WriteFile(m, append(data, "acceptance:\n  mode: pull-request\n"...), 0o644)
	got, _ = boardQueue(t, p, repo)
	if el, _ := got["eligible"].([]any); got["off"] != true || got["off_reason"] != mergequeue.OffUnderPullRequest || len(el) != 0 || got["batch"] != nil {
		t.Errorf("under pull-request: %v", got)
	}
}

// S-0398: board.get lists a story in review whose last flai verify passed
// at its branch's head, with every criterion ticked and no thread open, as
// eligible, ahead of none, and the other with its reasons.
func TestBoardGetListsTheEligibleStories(t *testing.T) {
	if testing.Short() {
		t.Skip("integration: runs real git")
	}
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	p, repo := reviewing(t)
	r := execx.System{}
	for _, args := range [][]string{{"init", "-q", "-b", "main"}, {"config", "user.email", "t@t"}, {"config", "user.name", "t"}, {"add", "-A"}, {"commit", "-q", "-m", "one"}, {"branch", storygit.Branch("S-0002")}} {
		if out, err := r.Run(p.Root, "git", args...); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	head, err := r.Run(p.Root, "git", "rev-parse", storygit.Branch("S-0002"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repo.Create(workitem.NewOptions{Type: workitem.Task, Title: "Lift", Parent: "S-0002", Owner: "olive", Now: t0}); err != nil {
		t.Fatal(err)
	}
	cranes, _ := repo.Get("S-0002")
	if _, err := repo.Transition(cranes, workitem.Ready, "olive", "", t0.Add(2*time.Hour)); err != nil {
		t.Fatal(err)
	}
	toReview(t, repo, "S-0002", t0.Add(2*time.Hour))
	if err := verify.SaveReport(repo, verify.Report{Story: "S-0002", Commit: strings.TrimSpace(head), Passed: true}); err != nil {
		t.Fatal(err)
	}

	got, want := boardQueue(t, p, repo)
	if !reflect.DeepEqual(got, want) {
		t.Errorf("board.get queue:\n%v\nwant flai queue's:\n%v", got, want)
	}
	el, _ := got["eligible"].([]any)
	in, _ := got["ineligible"].([]any)
	if len(el) != 1 || el[0].(map[string]any)["story"] != "S-0002" || len(in) != 1 || in[0].(map[string]any)["story"] != "S-0001" {
		t.Errorf("queue: %v", got)
	}
}

// ADR-0221: while the merge queue batches, with the merge-queue host action
// on and accept_reviews on under local acceptance, accept.preview lists the
// blocker queue_tiers for a story whose last flai verify left a tier marked
// queue at its branch's head, as flai accept --dry-run does; with the host
// action off it lists none.
func TestAcceptPreviewListsTheQueueTiersWhileTheQueueBatches(t *testing.T) {
	if testing.Short() {
		t.Skip("integration: runs real git")
	}
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	p, repo := reviewing(t)
	m := filepath.Join(p.Root, "system-flow.yaml")
	data, _ := os.ReadFile(m)
	if err := os.WriteFile(m, append(data, "orchestration:\n  permissions:\n    accept_reviews: true\n"...), 0o644); err != nil {
		t.Fatal(err)
	}
	r := execx.System{}
	for _, args := range [][]string{{"init", "-q", "-b", "main"}, {"config", "user.email", "t@t"}, {"config", "user.name", "t"}, {"add", "-A"}, {"commit", "-q", "-m", "one"}, {"branch", storygit.Branch("S-0001")}} {
		if out, err := r.Run(p.Root, "git", args...); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	head, err := r.Run(p.Root, "git", "rev-parse", storygit.Branch("S-0001"))
	if err != nil {
		t.Fatal(err)
	}
	if err := verify.SaveReport(repo, verify.Report{Story: "S-0001", Commit: strings.TrimSpace(head), Passed: true, Steps: []verify.Step{
		{Name: "integration", Tier: true, State: verify.Queued},
	}}); err != nil {
		t.Fatal(err)
	}
	got := acceptPreview(t, p, true)
	if b, _ := got["queue_tiers_blocker"].(map[string]any); b["code"] != "queue_tiers" || !reflect.DeepEqual(got["queue_tiers"], []any{"integration"}) {
		t.Errorf("with the queue batching, accept.preview lists queue_tiers naming integration: %v", got)
	}
	if got := acceptPreview(t, p, false); got["queue_tiers_blocker"] != nil || got["queue_tiers"] != nil {
		t.Errorf("with the merge-queue host action off, accept.preview lists no queue tiers: %v", got)
	}
}

// ADR-0399, S-1026: with the validating lane, accept.preview of a story in
// review previews the operator's approval, naming the lane, which the review
// page enables its button from, with the kluster host action on and no flai
// verify run; while flai queue hold holds the lane's pull it has that
// blocker.
func TestAcceptPreviewOfAStoryBeforeTheLaneIsItsApproval(t *testing.T) {
	p, repo := laneFixture(t)
	id := laneReview(t, repo, "Bollards", t0.Add(2*time.Hour))
	preview := func() (got struct {
		Data struct {
			Approves string   `json:"approves"`
			Blockers []string `json:"blockers"`
			Waits    []string `json:"approval_waits"`
		} `json:"data"`
	}) {
		t.Helper()
		host := Host{Enabled: func(action, _ string) bool { return action == ActionKluster || action == ActionChecks }}
		out, rerr := readMethods(time.Now, host)["accept.preview"](context.Background(), p, json.RawMessage(`{"id":"`+id+`"}`))
		if rerr != nil {
			t.Fatalf("accept.preview: %+v", rerr)
		}
		data, err := json.Marshal(out)
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(data, &got); err != nil {
			t.Fatal(err)
		}
		return got
	}
	if got := preview().Data; got.Approves != "validating" || len(got.Blockers) != 0 || len(got.Waits) != 1 || !strings.Contains(got.Waits[0], "has no flai verify result") {
		t.Errorf("the approval of a story with no verify yet: %+v", got)
	}
	laneState(t, repo, `{"enqueued":[],"outcomes":[],"held":true,"held_by":"olive","held_at":"2026-09-20T10:00:00Z"}`)
	if got := preview().Data; len(got.Blockers) != 1 || !strings.Contains(got.Blockers[0], "flai queue hold by olive") {
		t.Errorf("the approval while the lane's pull is held: %+v", got)
	}
}

// S-1137, ADR-0433 §7: accept.preview names who agreed to the protected paths
// the story changes, on which thread, while the delegate host action is on,
// and the delegate's settings it changes, which the operator alone accepts.
func TestAcceptPreviewNamesTheAgreementAndTheDelegatesSettings(t *testing.T) {
	if testing.Short() {
		t.Skip("integration: runs real git")
	}
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	p, repo := reviewing(t)
	r := execx.System{}
	git := func(args ...string) string {
		t.Helper()
		out, err := r.Run(p.Root, "git", args...)
		if err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
		return out
	}
	for _, args := range [][]string{{"init", "-q", "-b", "main"}, {"config", "user.email", "t@t"}, {"config", "user.name", "t"}, {"add", "-A"}, {"commit", "-q", "-m", "one"}, {"checkout", "-q", "-b", storygit.Branch("S-0001")}} {
		git(args...)
	}
	m, err := os.ReadFile(filepath.Join(p.Root, "system-flow.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	change := func(rel, text string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(p.Root, rel), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		git("add", "--", rel)
		git("commit", "-q", "-m", "change "+rel, "--", rel)
	}
	change(".mcp.json", "{}\n")
	head := git("rev-parse", "HEAD")
	git("checkout", "-q", "main")
	get := func(action string) map[string]any {
		t.Helper()
		host := Host{Enabled: func(a, root string) bool { return a == action && root == p.Root }}
		out, rerr := readMethods(time.Now, host)["accept.preview"](context.Background(), p, json.RawMessage(`{"id":"S-0001"}`))
		if rerr != nil {
			t.Fatalf("accept.preview: %+v", rerr)
		}
		data, err := json.Marshal(out)
		if err != nil {
			t.Fatal(err)
		}
		var got struct {
			Data map[string]any `json:"data"`
		}
		if err := json.Unmarshal(data, &got); err != nil {
			t.Fatal(err)
		}
		return got.Data
	}
	th, err := agreement.Ask(r, repo, threads.NewOptions{Title: "May it land?", On: "S-0001", Author: "orchestrator", Text: "It adds a server.", Now: t0})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := agreement.Agree(r, repo, th.ID, head, threads.DecideOptions{Verdict: "It may land.", Reason: "I read it."}, t0.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	got := get(ActionDelegate)
	if g, _ := got["agreement"].(map[string]any); g["by"] != "delegate" || g["thread"] != th.ID || g["commit"] != head || got["operator_only"] != nil || got["delegate_settings"] != nil {
		t.Errorf("with the delegate on: %v, %v, %v", got["agreement"], got["operator_only"], got["delegate_settings"])
	}
	if got := get(""); got["agreement"] != nil || got["operator_only"] == nil {
		t.Errorf("with it off: %v, %v", got["agreement"], got["operator_only"])
	}
	git("checkout", "-q", storygit.Branch("S-0001"))
	change("system-flow.yaml", string(m)+"roles:\n  delegate:\n    after: 1h\n")
	git("checkout", "-q", "main")
	got = get(ActionDelegate)
	if !reflect.DeepEqual(got["delegate_settings"], []any{"roles.delegate.after"}) || got["agreement"] == nil || !strings.Contains(got["operator_only"].(string), "the delegate's settings roles.delegate.after") {
		t.Errorf("with the settings changed: %v, %v", got["delegate_settings"], got["operator_only"])
	}
}

// acceptPreview is accept.preview's answer for S-0001 at p, with the
// merge-queue host action on or off.
func acceptPreview(t *testing.T, p channel.Project, on bool) map[string]any {
	t.Helper()
	host := Host{Enabled: func(action, root string) bool { return on && action == ActionMergeQueue && root == p.Root }}
	out, rerr := readMethods(time.Now, host)["accept.preview"](context.Background(), p, json.RawMessage(`{"id":"S-0001"}`))
	if rerr != nil {
		t.Fatalf("accept.preview: %+v", rerr)
	}
	data, err := json.Marshal(out)
	if err != nil {
		t.Fatal(err)
	}
	var got struct {
		Data map[string]any `json:"data"`
	}
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	return got.Data
}

// I-0381, ADR-0308: while the merge queue batches and is not held, the
// operator's Accept enqueues the story, so accept.preview lists no
// verify_behind_main for a story whose last passing flai verify ran a tier
// that a path main brought in since sends back, and names the stale tiers the
// batch runs instead. A held queue, a queue state that cannot be read, and a
// queue that does not batch land the story by hand, and keep the blocker.
func TestAcceptPreviewLeavesAVerifyBehindMainToTheBatchUnlessTheQueueIsHeld(t *testing.T) {
	if testing.Short() {
		t.Skip("integration: runs real git")
	}
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	p, repo := reviewing(t)
	m := filepath.Join(p.Root, "system-flow.yaml")
	data, _ := os.ReadFile(m)
	if err := os.WriteFile(m, append(data, "orchestration:\n  permissions:\n    accept_reviews: true\ntests:\n  - name: docs-lint\n    command: [lint-md, \"{files}\"]\n    paths: [\"docs/**\"]\n"...), 0o644); err != nil {
		t.Fatal(err)
	}
	r := execx.System{}
	git := func(args ...string) string {
		t.Helper()
		out, err := r.Run(p.Root, "git", args...)
		if err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
		return strings.TrimSpace(out)
	}
	for _, args := range [][]string{{"init", "-q", "-b", "main"}, {"config", "user.email", "t@t"}, {"config", "user.name", "t"}, {"add", "-A"}, {"commit", "-q", "-m", "one"}, {"branch", storygit.Branch("S-0001")}} {
		git(args...)
	}
	head := git("rev-parse", storygit.Branch("S-0001"))
	if err := os.MkdirAll(filepath.Join(p.Root, "docs"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(p.Root, "docs", "guide.md"), []byte("# Guide\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	git("add", "-A")
	git("commit", "-q", "-m", "two")
	if err := verify.SaveReport(repo, verify.Report{Story: "S-0001", Commit: head, MergeBase: head, Passed: true, Steps: []verify.Step{
		{Name: "docs-lint", Tier: true, State: verify.Passed},
	}}); err != nil {
		t.Fatal(err)
	}
	blocked := func(name string, on bool) {
		t.Helper()
		got := acceptPreview(t, p, on)
		if b, _ := got["verify_behind_main_blocker"].(map[string]any); b["code"] != "verify_behind_main" || got["stale_tiers_queued"] != nil {
			t.Errorf("%s lands S-0001 by hand, so accept.preview lists verify_behind_main: %v", name, got)
		}
	}

	got := acceptPreview(t, p, true)
	if got["verify_behind_main_blocker"] != nil || !reflect.DeepEqual(got["stale_tiers"], []any{"docs-lint"}) {
		t.Errorf("with the queue batching and not held, accept.preview lists no verify_behind_main and names docs-lint stale: %v", got)
	}
	if q, _ := got["stale_tiers_queued"].(string); !strings.Contains(q, "docs/guide.md") || !strings.Contains(q, "the merge queue's batch runs every tier again") {
		t.Errorf("with the queue batching and not held, accept.preview says the batch runs the stale tiers: %q", q)
	}
	if _, err := mergequeue.Hold(repo, "olive", t0); err != nil {
		t.Fatal(err)
	}
	blocked("a held queue", true)
	if err := os.WriteFile(mergequeue.StatePath(repo.CacheDir()), []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	blocked("a queue state that cannot be read", true)
	blocked("a queue that does not batch", false)
}

// statsAnswer is one stats.get call's answer.
type statsAnswer struct {
	v   any
	err *channel.Error
}

// TestStatsGetAnswersIdenticalRequestsInFlightOnce: two stats.get requests
// with the same parameters while one is computed get that computation's
// answer; different parameters compute apart, and a request after the
// computation ends computes again (S-0607).
func TestStatsGetAnswersIdenticalRequestsInFlightOnce(t *testing.T) {
	p := harbour(t)
	stats := readMethods(func() time.Time { return t0.Add(time.Hour) }, Host{})["stats.get"]
	var computed atomic.Int32
	started, joined := make(chan struct{}, 8), make(chan struct{}, 8)
	release := make(chan struct{}, 8)
	flightHook = func(j bool) {
		if j {
			joined <- struct{}{}
			return
		}
		computed.Add(1)
		started <- struct{}{}
		<-release
	}
	t.Cleanup(func() { flightHook = nil })
	call := func(ctx context.Context, params string) <-chan statsAnswer {
		out := make(chan statsAnswer, 1)
		go func() {
			v, err := stats(ctx, p, json.RawMessage(params))
			out <- statsAnswer{v, err}
		}()
		return out
	}
	month := `{"since":"30d","type":"story"}`

	// the same parameters, the second asked while the first is computed
	a := call(context.Background(), month)
	<-started
	b := call(context.Background(), `{"type":"story","since":"30d"}`)
	<-joined
	release <- struct{}{}
	first, second := <-a, <-b
	if first.err != nil || second.err != nil {
		t.Fatalf("stats.get: %+v %+v", first.err, second.err)
	}
	if !reflect.DeepEqual(first.v, second.v) {
		t.Errorf("the request that joined got another answer:\n%+v\n%+v", first.v, second.v)
	}
	if n := computed.Load(); n != 1 {
		t.Errorf("two identical requests in flight computed %d times, want once", n)
	}

	// different parameters, asked together, compute apart
	c, d := call(context.Background(), `{"since":"7d"}`), call(context.Background(), month)
	<-started
	<-started
	release <- struct{}{}
	release <- struct{}{}
	if got := <-c; got.err != nil {
		t.Errorf("stats.get 7d: %+v", got.err)
	}
	if got := <-d; got.err != nil {
		t.Errorf("stats.get 30d: %+v", got.err)
	}
	if n := computed.Load(); n != 3 {
		t.Errorf("two different requests computed %d times in all, want 3", n)
	}

	// once it ended, the same parameters compute again
	e := call(context.Background(), month)
	<-started
	release <- struct{}{}
	if got := <-e; got.err != nil || !reflect.DeepEqual(got.v, first.v) {
		t.Errorf("stats.get after the first ended: %+v %+v", got.v, got.err)
	}
	if n := computed.Load(); n != 4 {
		t.Errorf("a request after the computation ended computed %d times in all, want 4", n)
	}
}

// TestAStatsGetThatJoinedStopsWaitingOnItsOwnContext: a request that joined
// a computation stops when its own context ends, and the computation goes
// on for the request that started it (S-0607).
func TestAStatsGetThatJoinedStopsWaitingOnItsOwnContext(t *testing.T) {
	p := harbour(t)
	stats := readMethods(func() time.Time { return t0.Add(time.Hour) }, Host{})["stats.get"]
	started, joined, release := make(chan struct{}, 2), make(chan struct{}, 2), make(chan struct{})
	flightHook = func(j bool) {
		if j {
			joined <- struct{}{}
			return
		}
		started <- struct{}{}
		<-release
	}
	t.Cleanup(func() { flightHook = nil })

	a := make(chan statsAnswer, 1)
	go func() {
		v, err := stats(context.Background(), p, json.RawMessage(`{}`))
		a <- statsAnswer{v, err}
	}()
	<-started
	ctx, cancel := context.WithCancel(context.Background())
	b := make(chan statsAnswer, 1)
	go func() {
		v, err := stats(ctx, p, json.RawMessage(`{}`))
		b <- statsAnswer{v, err}
	}()
	<-joined
	cancel()
	if got := <-b; got.err == nil || got.err.Code != channel.CodeInternal || !strings.Contains(got.err.Message, "canceled") {
		t.Errorf("the request whose context ended: %+v %+v, want its context's error", got.v, got.err)
	}
	close(release)
	if got := <-a; got.err != nil || got.v == nil {
		t.Errorf("the request that started the computation: %+v %+v", got.v, got.err)
	}
}

// S-0752 criterion 4: stats.get on a project whose workflow file adds
// timers of its own answers the report flai stats --json prints with them:
// their definitions, each item's seconds, and the summary's distribution,
// read from the transitions the items had before the timers were added
// (ADR-0317 §6).
func TestStatsGetCarriesTheWorkflowsOwnTimers(t *testing.T) {
	p := harbour(t)
	data, err := os.ReadFile(filepath.Join("..", "workflow", "baseline", "board.md"))
	if err != nil {
		t.Fatal(err)
	}
	last := "  - {name: review, title: Review time, sum: [review]}\n"
	if !strings.Contains(string(data), last) {
		t.Fatalf("the baseline workflow file has no line %q", last)
	}
	flow := strings.Replace(string(data), last, last+
		"  - {name: acceptance-wait, title: Acceptance wait, from: {first: review}, to: completed}\n"+
		"  - {name: in-work, title: In work, sum: [in-progress, review]}\n", 1)
	if err := os.MkdirAll(filepath.Join(p.Root, "design", "workflows"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(p.Root, "design", "workflows", "board.md"), []byte(flow), 0o644); err != nil {
		t.Fatal(err)
	}
	var got struct {
		Data struct {
			Timers []struct {
				Name  string `json:"name"`
				Title string `json:"title"`
			} `json:"timers"`
			Items []struct {
				ID     string             `json:"id"`
				Timers map[string]float64 `json:"timers"`
			} `json:"items"`
			Summary struct {
				Timers map[string]struct {
					Count int     `json:"count"`
					P50   float64 `json:"p50_seconds"`
				} `json:"timers"`
			} `json:"summary"`
		} `json:"data"`
	}
	if rerr := call(t, p, "stats.get", `{}`, &got); rerr != nil {
		t.Fatalf("stats.get: %+v", rerr)
	}
	if len(got.Data.Timers) != 2 || got.Data.Timers[0].Name != "acceptance-wait" || got.Data.Timers[0].Title != "Acceptance wait" ||
		got.Data.Timers[1].Name != "in-work" || got.Data.Timers[1].Title != "In work" {
		t.Errorf("timers = %+v, want acceptance-wait and in-work by their titles", got.Data.Timers)
	}
	// S-0003, Survey, went to review a minute after in progress and was
	// accepted a minute later
	var survey map[string]float64
	for _, it := range got.Data.Items {
		if it.ID == "S-0003" {
			survey = it.Timers
		}
	}
	if want := map[string]float64{"acceptance-wait": 60, "in-work": 120}; !reflect.DeepEqual(survey, want) {
		t.Errorf("S-0003's timers = %v, want %v", survey, want)
	}
	if aw, iw := got.Data.Summary.Timers["acceptance-wait"], got.Data.Summary.Timers["in-work"]; aw.Count != 1 || aw.P50 != 60 || iw.Count != 1 || iw.P50 != 120 {
		t.Errorf("summary.timers = %+v, want one of 60s and one of 120s", got.Data.Summary.Timers)
	}
}
