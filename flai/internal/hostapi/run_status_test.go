package hostapi

import (
	"context"
	"encoding/json"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/channel"
)

// notified collects the notifications a host sends.
type notified struct {
	mu   sync.Mutex
	sent []map[string]string
}

func (n *notified) notify(method string, params any) bool {
	n.mu.Lock()
	defer n.mu.Unlock()
	m, _ := params.(map[string]string)
	if method != RunChanged {
		m = map[string]string{"method": method}
	}
	n.sent = append(n.sent, m)
	return true
}

func (n *notified) states() []string {
	n.mu.Lock()
	defer n.mu.Unlock()
	var out []string
	for _, m := range n.sent {
		out = append(out, m["state"])
	}
	return out
}

func runStatusAsk(t *testing.T, m map[string]channel.Method, p channel.Project, id string) (runStatusAnswer, *channel.Error) {
	t.Helper()
	res, e := m["run.status"](context.Background(), p, json.RawMessage(`{"request_id":"`+id+`"}`))
	a, _ := res.(runStatusAnswer)
	return a, e
}

// S-1031, ADR-0402 § 5: a write keeps a run record by its request ID, begun
// before it acts and announced running, and ended with its outcome and
// announced ended; run.status serves the record while it runs and after.
func TestAWriteKeepsARunRecordThatRunStatusServes(t *testing.T) {
	p := withDocs(t)
	sent := &notified{}
	host := Host{Requests: inMemory(), Notify: sent.notify}
	var m map[string]channel.Method
	var during runStatusAnswer
	var duringErr *channel.Error
	run := func(_ context.Context, _ Run) (Ran, error) {
		during, duringErr = runStatusAsk(t, m, p, "req-00000001")
		return Ran{Stdout: []byte(`{"id":"S-0001"}`)}, nil
	}
	m = writeMethods(run, time.Now, host)
	if _, e := m["item.move"](context.Background(), p, json.RawMessage(`{"id":"S-0001","to":"cancelled","reason":"x",`+rid+`}`)); e != nil {
		t.Fatalf("item.move: %+v", e)
	}
	if duringErr != nil || during.State != RunRunning || during.Method != "item.move" || during.RequestID != "req-00000001" || during.Started == "" || during.Ended != "" || during.Outcome != "" {
		t.Fatalf("run.status while it ran: %+v %+v", during, duringErr)
	}
	after, e := runStatusAsk(t, m, p, "req-00000001")
	if e != nil || after.State != RunEnded || after.Outcome != "done" || after.Ended == "" || after.Started != during.Started || after.Method != "item.move" {
		t.Fatalf("run.status after it ended: %+v %+v", after, e)
	}
	if got := sent.states(); !slices.Equal(got, []string{RunRunning, RunEnded}) {
		t.Fatalf("run notifications: %v", got)
	}
	if n := sent.sent[0]; n["project"] != p.Key || n["request_id"] != "req-00000001" {
		t.Errorf("the notification names the project and the request: %+v", n)
	}
	// a repeat answers from the journal and neither begins nor ends a run again
	if _, e := m["item.move"](context.Background(), p, json.RawMessage(`{"id":"S-0001","to":"cancelled","reason":"x",`+rid+`}`)); e != nil {
		t.Fatalf("repeat: %+v", e)
	}
	if got := sent.states(); len(got) != 2 {
		t.Fatalf("a repeat announced a run: %v", got)
	}
}

// A write flai refuses ends its run refused, with the refusal as its detail.
func TestARefusedWriteEndsItsRunRefused(t *testing.T) {
	p := withDocs(t)
	host := Host{Requests: inMemory()}
	rec := &recorder{ran: Ran{Exit: 4, Stdout: []byte(`{"refused":{"id":"S-0001","reason":"not yet"}}`)}}
	m := writeMethods(rec.run, time.Now, host)
	if _, e := m["item.move"](context.Background(), p, json.RawMessage(`{"id":"S-0001","to":"done",`+rid+`}`)); e == nil || e.Code != Refused {
		t.Fatalf("item.move should be refused: %+v", e)
	}
	a, e := runStatusAsk(t, m, p, "req-00000001")
	if e != nil || a.State != RunEnded || a.Outcome != "refused" || a.Detail == "" {
		t.Fatalf("run.status of a refused write: %+v %+v", a, e)
	}
}

// A write refused while its host action is off ends its run disabled before
// it acts; with the action on, the run ends with the journal's outcome.
func TestADisabledWriteEndsItsRunDisabled(t *testing.T) {
	p := withDocs(t)
	sent := &notified{}
	on := false
	host := Host{Requests: inMemory(), Notify: sent.notify, Enabled: func(string, string) bool { return on }}
	rec := &recorder{ran: Ran{Stdout: []byte(`{}`)}}
	m := writeMethods(rec.run, time.Now, host)
	if _, e := m["publish.run"](context.Background(), p, json.RawMessage(`{`+rid+`}`)); e == nil || e.Code != Disabled {
		t.Fatalf("publish.run should be disabled: %+v", e)
	}
	a, e := runStatusAsk(t, m, p, "req-00000001")
	if e != nil || a.State != RunEnded || a.Outcome != "disabled" || a.Detail == "" || len(rec.runs) != 0 {
		t.Fatalf("run.status of a disabled write: %+v %+v %d", a, e, len(rec.runs))
	}
	if got := sent.states(); !slices.Equal(got, []string{RunRunning, RunEnded}) {
		t.Fatalf("run notifications: %v", got)
	}
	on = true
	if _, e := m["publish.run"](context.Background(), p, json.RawMessage(`{"request_id":"req-00000002"}`)); e != nil {
		t.Fatalf("publish.run enabled: %+v", e)
	}
	if a, e := runStatusAsk(t, m, p, "req-00000002"); e != nil || a.State != RunEnded || a.Outcome != "done" {
		t.Fatalf("run.status of an enabled write: %+v %+v", a, e)
	}
}

// run.status answers NotFound for a request with no record, refuses what is
// not a request ID, and is a read: it needs no request ID of its own and no
// host action.
func TestRunStatusOfAnUnknownRequestIsNotFound(t *testing.T) {
	p := withDocs(t)
	m := writeMethods(nil, time.Now, Host{Enabled: func(string, string) bool { return false }})
	if _, e := runStatusAsk(t, m, p, "req-99999999"); e == nil || e.Code != NotFound {
		t.Fatalf("an unknown request: %+v", e)
	}
	if _, e := m["run.status"](context.Background(), p, json.RawMessage(`{"request_id":"no"}`)); e == nil || e.Code != channel.CodeInvalidParams {
		t.Fatalf("a bad request ID: %+v", e)
	}
	if _, e := runStatus(context.Background(), Host{}, p, json.RawMessage(`{"request_id":"req-00000001"}`)); e == nil || e.Code != NotFound {
		t.Fatalf("a host with no store: %+v", e)
	}
}

// runOutcome names how a write with no journal entry ended.
func TestRunOutcomeNamesHowAWriteEnded(t *testing.T) {
	for _, c := range []struct {
		err  *channel.Error
		want string
	}{
		{nil, "done"},
		{&channel.Error{Code: Refused, Message: "no"}, "refused"},
		{&channel.Error{Code: Rule, Message: "no"}, "refused"},
		{&channel.Error{Code: Disabled, Message: "no"}, "disabled"},
		{&channel.Error{Code: channel.CodeInternal, Message: "no"}, "failed"},
	} {
		if got, _ := runOutcome(c.err); got != c.want {
			t.Errorf("runOutcome(%+v) = %q, want %q", c.err, got, c.want)
		}
	}
}
