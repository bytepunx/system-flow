package hostapi

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/actions"
	"github.com/bytepunx/system-flow/flai/internal/channel"
)

// S-0788, ADR-0302: accept.resolve runs flai accept --resolve as the
// project's owner with every host action off, since it merges nothing and
// reaches no forge, and answers its send back as written; its refusal of a
// story nothing holds, exit 4, is Refused with the refused object as data.
func TestAcceptResolveRunsUngatedAndItsRefusalIsData(t *testing.T) {
	p := withDocs(t) // owner: olive
	off := Host{Enabled: func(string, string) bool { return false }}
	params := json.RawMessage(`{"id":"S-0001",` + rid + `}`)

	sent := `{"id":"S-0001","reason":"S-0001 was sent back to in-progress","sent_back":true,"branch":"story/S-0001","base":"main","conflicts":[],"thread":"TH-0001","blockers":["b"]}`
	rec := &recorder{ran: Ran{Stdout: []byte(sent)}}
	res, e := writeMethods(rec.run, time.Now, off)["accept.resolve"](context.Background(), p, params)
	if e != nil {
		t.Fatalf("accept.resolve must run with every host action off: %+v", e)
	}
	if len(rec.runs) != 1 || strings.Join(rec.runs[0].Args, " ") != "accept S-0001 --resolve --by=olive --json" {
		t.Fatalf("accept.resolve ran %+v", rec.runs)
	}
	if w, ok := res.(Written); !ok || string(w.Data) != sent {
		t.Errorf("the send back is the answer: %#v", res)
	}

	reason := "nothing holds S-0001's acceptance, so its agent has nothing to resolve: accept it with flai accept S-0001"
	rec = &recorder{ran: Ran{Exit: 4, Stdout: []byte(`{"refused":{"id":"S-0001","reason":"` + reason + `"}}`),
		Events: []map[string]any{{"level": "FATAL", "msg": "command failed", "err": reason}}}}
	_, e = writeMethods(rec.run, time.Now, off)["accept.resolve"](context.Background(), p, params)
	if e == nil || e.Code != Refused || e.Message != reason {
		t.Fatalf("exit 4 should be Refused with flai's reason: %+v", e)
	}
	if data, _ := e.Data.(map[string]any); data["id"] != "S-0001" || data["reason"] != reason {
		t.Errorf("the error's data: %+v", e.Data)
	}
}

// acceptRunServed is the actions e's data serves, each checked to reach the
// dashboard with host_action and enabled as JSON keys.
func acceptRunServed(t *testing.T, e *channel.Error) []ServedAction {
	t.Helper()
	data, _ := e.Data.(map[string]any)
	acts, ok := data["actions"].([]ServedAction)
	if !ok {
		t.Fatalf("the refusal's actions are not served: %+v", e.Data)
	}
	raw, err := json.Marshal(e)
	if err != nil {
		t.Fatal(err)
	}
	var wire struct {
		Data struct {
			Actions []map[string]any `json:"actions"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &wire); err != nil || len(wire.Data.Actions) != len(acts) {
		t.Fatalf("the refusal on the wire: %s", raw)
	}
	for _, a := range wire.Data.Actions {
		if _, ok := a["host_action"]; !ok {
			t.Errorf("an action without host_action: %s", raw)
		}
		if _, ok := a["enabled"].(bool); !ok {
			t.Errorf("an action without enabled: %s", raw)
		}
	}
	return acts
}

// acceptRunJSON is v as JSON, for a refusal's payload or event.
func acceptRunJSON(t *testing.T, v any) map[string]any {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

// ADR-0402 § 2, S-1035: flai accept's refusals reach the dashboard with
// their actions served, whichever way flai emitted them: its refused object
// on exit 4, which also names them in its fatal event, as one list, and a
// rule's fatal event alone; accept.run streams progress, and its refusal
// still carries them, as does the orchestrator's Accepter.Accept.
func TestAcceptRunRefusalCarriesItsActionsServed(t *testing.T) {
	p := withDocs(t) // owner: olive; no pull-request acceptance, so no host action gates it
	params := json.RawMessage(`{"id":"S-0001",` + rid + `}`)
	again := acceptRunJSON(t, actions.Accept("S-0001"))
	reason := "S-0001 cannot be accepted yet: run flai accept S-0001 again"

	refused, _ := json.Marshal(map[string]any{"refused": map[string]any{"id": "S-0001", "reason": reason, "actions": []any{again}}})
	rec := &recorder{ran: Ran{Exit: 4, Stdout: refused, Events: []map[string]any{
		{"level": "INFO", "msg": "acceptance step"},
		{"level": "FATAL", "msg": "command failed", "err": "refused: " + reason, "actions": []any{again}},
	}}}
	var steps []string
	ctx := channel.WithProgress(context.Background(), func(v any) { steps = append(steps, v.(map[string]any)["msg"].(string)) })
	_, e := writeMethods(rec.run, time.Now, Host{})["accept.run"](ctx, p, params)
	if e == nil || e.Code != Refused || e.Message != reason {
		t.Fatalf("exit 4 is Refused with flai's reason: %+v", e)
	}
	if data, _ := e.Data.(map[string]any); data["id"] != "S-0001" || data["reason"] != reason {
		t.Errorf("the refused object stays the data: %+v", e.Data)
	}
	acts := acceptRunServed(t, e)
	if len(acts) != 1 || acts[0].Method != "accept.run" || acts[0].Params["id"] != "S-0001" || acts[0].HostAction != "" || !acts[0].Enabled {
		t.Errorf("the refused object's and fatal event's Accept again is served once, enabled: %+v", acts)
	}
	if strings.Join(steps, "|") != "acceptance step|command failed" {
		t.Errorf("progress still streams the steps and the error event: %v", steps)
	}

	rule := "S-0001's close-out has not passed at its branch's head: close it out and accept it again"
	rec = &recorder{ran: Ran{Exit: 1, Events: []map[string]any{{"level": "FATAL", "msg": "command failed", "err": "rule: " + rule, "actions": []any{again}}}}}
	_, e = writeMethods(rec.run, time.Now, Host{})["accept.run"](ctx, p, params)
	if e == nil || e.Code != Rule || e.Message != rule {
		t.Fatalf("a rule is Rule with flai's words: %+v", e)
	}
	if acts := acceptRunServed(t, e); len(acts) != 1 || acts[0].Method != "accept.run" || !acts[0].Enabled {
		t.Errorf("a rule's fatal event's actions are served: %+v", acts)
	}

	path := filepath.Join(p.Root, "system-flow.yaml")
	m, _ := os.ReadFile(path)
	if err := os.WriteFile(path, append(m, "orchestration:\n  permissions:\n    accept_reviews: true\n"...), 0o644); err != nil {
		t.Fatal(err)
	}
	_, e = Accepter{Run: rec.run}.Accept(context.Background(), p, "mcp.accept", "orchestrator (claude)", "S-0001", "", "", false)
	if e == nil || e.Code != Rule {
		t.Fatalf("the orchestrator's acceptance is refused as accept.run is: %+v", e)
	}
	if acts := acceptRunServed(t, e); len(acts) != 1 || acts[0].Method != "accept.run" {
		t.Errorf("Accepter.Accept serves the refusal's actions: %+v", acts)
	}
}

// ADR-0402 § 2, S-1035: accept.resolve's refusal, exit 4, carries the
// actions its refused object names, Upgrade flai among them, served with the
// host action each needs and whether it is on.
func TestAcceptResolveRefusalCarriesItsActionsServed(t *testing.T) {
	p := withDocs(t)
	params := json.RawMessage(`{"id":"S-0001",` + rid + `}`)
	host := Host{Enabled: func(a, _ string) bool { return a == ActionHost }}
	reason := "flai serve on this host does not take a rebase and resolve: upgrade flai, or accept S-0001 with flai accept S-0001"
	upgrade, again := acceptRunJSON(t, actions.UpgradeFlai("v9.9.9")), acceptRunJSON(t, actions.Accept("S-0001"))
	refused, _ := json.Marshal(map[string]any{"refused": map[string]any{"id": "S-0001", "reason": reason, "actions": []any{upgrade, again}}})
	rec := &recorder{ran: Ran{Exit: 4, Stdout: refused, Events: []map[string]any{{"level": "FATAL", "msg": "command failed", "err": reason}}}}

	_, e := writeMethods(rec.run, time.Now, host)["accept.resolve"](context.Background(), p, params)
	if e == nil || e.Code != Refused || e.Message != reason {
		t.Fatalf("exit 4 is Refused with flai's reason: %+v", e)
	}
	acts := acceptRunServed(t, e)
	if len(acts) != 2 {
		t.Fatalf("both actions are served: %+v", acts)
	}
	if acts[0].Method != "host.upgrade" || acts[0].Params["version"] != "9.9.9" || acts[0].HostAction != ActionHost || !acts[0].Enabled {
		t.Errorf("Upgrade flai is served with the host action, on: %+v", acts[0])
	}
	if acts[1].Method != "accept.run" || acts[1].HostAction != "" || !acts[1].Enabled {
		t.Errorf("Accept is served enabled: %+v", acts[1])
	}

	_, e = writeMethods(rec.run, time.Now, Host{})["accept.resolve"](context.Background(), p, params)
	if acts := acceptRunServed(t, e); acts[0].HostAction != ActionHost || acts[0].Enabled {
		t.Errorf("with the host action off, Upgrade flai is served disabled: %+v", acts[0])
	}

	path := filepath.Join(p.Root, "system-flow.yaml")
	m, _ := os.ReadFile(path)
	if err := os.WriteFile(path, append(m, "orchestration:\n  permissions:\n    accept_reviews: true\n"...), 0o644); err != nil {
		t.Fatal(err)
	}
	_, e = Accepter{Run: rec.run, Host: host}.Resolve(context.Background(), p, "mcp.resolve", "orchestrator (claude)", "S-0001")
	if acts := acceptRunServed(t, e); e.Code != Refused || len(acts) != 2 || acts[0].Method != "host.upgrade" || !acts[0].Enabled {
		t.Errorf("Accepter.Resolve serves the refusal's actions: %+v", e)
	}
}
