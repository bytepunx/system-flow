package hostapi

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/channel"
)

// budgetHost is a host with the settings action on for every project, which
// journals into journal.
func budgetHost(journal *[]Entry) Host {
	return Host{Enabled: func(a, _ string) bool { return a == ActionSettings }, Record: func(e Entry) { *journal = append(*journal, e) }}
}

// clearBudget calls budget.clear in p through run and host with params.
func clearBudget(t *testing.T, run Runner, host Host, p channel.Project, params string) (any, *channel.Error) {
	t.Helper()
	return methodsFrom(budgetSpecs(), run, time.Now, host)["budget.clear"](context.Background(), p, json.RawMessage(params))
}

// S-1039: budget.clear with a provider runs flai serve budget clear with
// that key as one argument, in the project's folder, answers with what flai
// said, and journals the hold it cleared under the settings action.
func TestBudgetClearClearsTheHoldOfOneProvider(t *testing.T) {
	p := withDocs(t)
	var journal []Entry
	answer := `{"removed":[{"provider":"claude-code meclod","limit":"usage_limit_reached","since":"2026-12-24T08:00:00Z","until":"2026-12-24T13:00:00Z"}]}`
	rec := &recorder{ran: Ran{Stdout: []byte(answer)}}
	res, e := clearBudget(t, rec.run, budgetHost(&journal), p, `{"provider":" claude-code meclod ","request_id":"req-00000001"}`)
	if e != nil {
		t.Fatalf("a clear with settings on everywhere: %+v", e)
	}
	if len(rec.runs) != 1 {
		t.Fatalf("ran %d commands, want one", len(rec.runs))
	}
	if want := []string{"serve", "budget", "clear", "claude-code meclod", "--json"}; !slices.Equal(rec.runs[0].Args, want) || rec.runs[0].Dir != p.Root {
		t.Errorf("ran %q in %s, want %q in %s", rec.runs[0].Args, rec.runs[0].Dir, want, p.Root)
	}
	if w, ok := res.(Written); !ok || string(w.Data) != answer {
		t.Errorf("answer %#v, want flai's %s", res, answer)
	}
	if len(journal) != 1 || journal[0].Method != "budget.clear" || journal[0].Action != ActionSettings || journal[0].Outcome != "done" || journal[0].Detail != "cleared the hold on claude-code meclod" {
		t.Errorf("journal: %+v", journal)
	}
}

// S-1039: budget.clear with no provider, or one that is blank, clears every
// hold, as flai serve budget clear with no key does, and the journal names
// each it cleared, or says there was none.
func TestBudgetClearWithNoProviderClearsEveryHold(t *testing.T) {
	p := withDocs(t)
	for i, c := range []struct{ params, answer, detail string }{
		{`{}`, `{"removed":[{"provider":"anthropic"},{"provider":"claude-code meclod"}]}`, "cleared 2 holds: anthropic, claude-code meclod"},
		{`{"provider":"  "}`, `{"removed":[]}`, "no hold to clear"},
		{`{"provider":""}`, `{"removed":[],"unread":"invalid character"}`, "replaced the budget state that did not parse (invalid character) with none; no hold remains"},
	} {
		var journal []Entry
		rec := &recorder{ran: Ran{Stdout: []byte(c.answer)}}
		params := strings.TrimSuffix(c.params, "}")
		if params != "{" {
			params += ","
		}
		params += fmt.Sprintf(`"request_id":"req-%08d"}`, 10+i)
		if _, e := clearBudget(t, rec.run, budgetHost(&journal), p, params); e != nil {
			t.Fatalf("%s: %+v", params, e)
		}
		if len(rec.runs) != 1 || !slices.Equal(rec.runs[0].Args, []string{"serve", "budget", "clear", "--json"}) {
			t.Errorf("%s ran %v, want serve budget clear --json", params, rec.runs)
		}
		if len(journal) != 1 || journal[0].Outcome != "done" || journal[0].Detail != c.detail {
			t.Errorf("%s journal: %+v, want %q", params, journal, c.detail)
		}
	}
}

// S-1039: a budget state holds starts on every project, so budget.clear is
// refused while the settings action is off, and while it is on for this
// project alone; either refusal says what the operator runs, runs nothing,
// and is journalled.
func TestBudgetClearNeedsTheSettingsActionOnForEveryProject(t *testing.T) {
	p := withDocs(t)
	for i, c := range []struct {
		name    string
		enabled func(a, root string) bool
		says    string
	}{
		{"off", func(string, string) bool { return false }, "flai serve enable settings"},
		{"on for this project only", func(a, root string) bool { return a == ActionSettings && root == p.Root }, "flai serve enable settings --all-projects"},
	} {
		var journal []Entry
		rec := &recorder{ran: Ran{Stdout: []byte(`{"removed":[]}`)}}
		host := Host{Enabled: c.enabled, Record: func(e Entry) { journal = append(journal, e) }}
		_, e := clearBudget(t, rec.run, host, p, fmt.Sprintf(`{"provider":"anthropic","request_id":"req-%08d"}`, 20+i))
		if e == nil || e.Code != Disabled || !strings.Contains(e.Message, c.says) {
			t.Errorf("settings %s: %+v, want Disabled naming %q", c.name, e, c.says)
		}
		if len(rec.runs) != 0 {
			t.Errorf("settings %s ran %v while refused", c.name, rec.runs)
		}
		if len(journal) != 1 || journal[0].Outcome != "disabled" || journal[0].Action != ActionSettings {
			t.Errorf("settings %s journal: %+v", c.name, journal)
		}
	}
	_, e := clearBudget(t, (&recorder{}).run, Host{Enabled: func(a, root string) bool { return a == ActionSettings && root == p.Root }}, p, `{"request_id":"req-00000029"}`)
	if e == nil || e.Code != Disabled || e.Data.(map[string]any)["hostwide"] != true {
		t.Errorf("a clear of every hold, settings on here only: %+v", e)
	}
}

// S-1039: a provider that has no hold is flai's refusal, exit 1 naming the
// keys there are: budget.clear answers it as a rule with flai's reason, and
// journals it as refused.
func TestBudgetClearOfAProviderWithNoHoldIsARule(t *testing.T) {
	p := withDocs(t)
	var journal []Entry
	reason := `there is no budget state of "anthropic"; there is: "claude-code meclod" (flai serve budget lists them; quote a key of more than one word)`
	rec := &recorder{ran: Ran{Exit: 1, Events: []map[string]any{{"level": "FATAL", "msg": "command failed", "err": reason}}}}
	res, e := clearBudget(t, rec.run, budgetHost(&journal), p, `{"provider":"anthropic","request_id":"req-00000030"}`)
	if res != nil || e == nil || e.Code != Rule || e.Message != reason {
		t.Fatalf("a provider with no hold: %#v, %+v; want a rule with flai's reason", res, e)
	}
	if len(journal) != 1 || journal[0].Outcome != "refused" || journal[0].Detail != reason {
		t.Errorf("journal: %+v", journal)
	}
}

// S-1039: a provider key becomes one argument, so one with a control
// character, a leading dash, or more bytes than any key has is refused
// before flai runs, as is a provider that is not text.
func TestBudgetClearRefusesAProviderThatIsNotAKey(t *testing.T) {
	p := withDocs(t)
	rec := &recorder{}
	for i, provider := range []string{`"claude-code\nmeclod"`, `"anthropic\u0000"`, `"a\u007fb"`, `"--all-projects"`, `" -x"`, `"` + strings.Repeat("k", maxBudgetKey+1) + `"`, `42`, `["anthropic"]`} {
		_, e := clearBudget(t, rec.run, budgetHost(new([]Entry)), p, fmt.Sprintf(`{"provider":%s,"request_id":"req-%08d"}`, provider, 40+i))
		if e == nil || e.Code != channel.CodeInvalidParams {
			t.Errorf("provider %s: %+v, want invalid params", provider, e)
		}
	}
	if len(rec.runs) != 0 {
		t.Errorf("ran %v for providers that are not keys", rec.runs)
	}
	if _, e := clearBudget(t, rec.run, budgetHost(new([]Entry)), p, `{"provider":"anthropic"}`); e == nil || e.Code != channel.CodeInvalidParams || !strings.Contains(e.Message, "request_id") {
		t.Errorf("a clear without a request_id: %+v", e)
	}
	args, _, e := budgetClear(p, json.RawMessage(`{"provider":"`+strings.Repeat("k", maxBudgetKey)+`"}`))
	if e != nil || len(args) != 4 {
		t.Errorf("a key of %d bytes: %v, %+v", maxBudgetKey, args, e)
	}
}
