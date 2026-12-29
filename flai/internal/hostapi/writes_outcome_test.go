package hostapi

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/bytepunx/system-flow/flai/internal/actions"
	"github.com/bytepunx/system-flow/flai/internal/channel"
	"github.com/bytepunx/system-flow/flai/internal/mergequeue"
)

// ADR-0331 §3: Resolve runs flai accept <id> --resolve --by orchestrator
// --json in the project, refused, running nothing, for an ID that is not an
// item's and while accept_reviews is off, naming the permission; it answers
// flai's job, maps exit 4 to Refused with the refusal's data, and journals
// each request it ran with who asked.
func TestAccepterResolveAsksForTheOrchestratorsRebaseAndResolve(t *testing.T) {
	p := withDocs(t)
	var journal []Entry
	at := time.Date(2026, 11, 29, 9, 0, 0, 0, time.UTC)
	rec := &recorder{ran: Ran{Stdout: []byte(`{"id":"S-0001","job":"S-0001-20261129T090000Z","started":true}`)}}
	ac := Accepter{Run: rec.run, Now: func() time.Time { return at }, Host: Host{Record: func(e Entry) { journal = append(journal, e) }}}
	resolve := func(id string) (Written, *channel.Error) {
		return ac.Resolve(context.Background(), p, "mcp.resolve", "orchestrator (claude)", id)
	}

	_, e := resolve("S-0001")
	if e == nil || e.Code != Rule || len(rec.runs) != 0 || len(journal) != 0 {
		t.Fatalf("with accept_reviews off nothing runs and nothing is journalled: %+v, ran %d, journal %+v", e, len(rec.runs), journal)
	}
	if want := "the orchestrator asks for a story's rebase and resolve only with orchestration.permissions.accept_reviews, which is off: ask the operator with thread_open on S-0001"; e.Message != want {
		t.Errorf("the refusal must name the permission:\n got %q\nwant %q", e.Message, want)
	}

	path := filepath.Join(p.Root, "system-flow.yaml")
	m, _ := os.ReadFile(path)
	if err := os.WriteFile(path, append(m, "orchestration:\n  permissions:\n    accept_reviews: true\n"...), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, e := resolve("S-0001; rm"); e == nil || e.Code != channel.CodeInvalidParams || len(rec.runs) != 0 {
		t.Errorf("an ID that is not an item's is refused before flai runs: %+v", e)
	}
	w, e := resolve("S-0001")
	if e != nil || len(rec.runs) != 1 || rec.runs[0].Dir != p.Root || !strings.Contains(string(w.Data), `"job":"S-0001-20261129T090000Z"`) {
		t.Fatalf("with accept_reviews on: %+v %+v %s", e, rec.runs, w.Data)
	}
	if got, want := strings.Join(rec.runs[0].Args, " "), "accept S-0001 --resolve --by=orchestrator --json"; got != want {
		t.Errorf("ran %q, want %q", got, want)
	}

	rec.ran = Ran{Exit: 4, Stdout: []byte(`{"refused":{"id":"S-0001","reason":"nothing holds S-0001's acceptance"}}`),
		Events: []map[string]any{{"level": "FATAL", "err": "nothing holds S-0001's acceptance"}}}
	_, e = resolve("S-0001")
	if e == nil {
		t.Fatal("exit 4 must be refused")
	}
	if data, _ := e.Data.(map[string]any); e.Code != Refused || e.Message != "nothing holds S-0001's acceptance" || data["id"] != "S-0001" {
		t.Errorf("exit 4 is Refused with the refusal as data: %+v", e)
	}

	want := []Entry{
		{At: "2026-11-29T09:00:00Z", Action: ActionOrchestrate, Method: "mcp.resolve", Project: p.Key, Root: p.Root, By: "orchestrator (claude)", Outcome: "done", Detail: "asked for the rebase and resolve of S-0001"},
		{At: "2026-11-29T09:00:00Z", Action: ActionOrchestrate, Method: "mcp.resolve", Project: p.Key, Root: p.Root, By: "orchestrator (claude)", Outcome: "failed", Detail: "nothing holds S-0001's acceptance"},
	}
	if len(journal) != len(want) {
		t.Fatalf("journal: %+v", journal)
	}
	for i := range want {
		if journal[i] != want[i] {
			t.Errorf("entry %d:\n got %+v\nwant %+v", i, journal[i], want[i])
		}
	}
}

// ADR-0402 § 2: outcome passes the actions a failed command emitted into its
// refusal's data, from its refused payload and from its fatal event, each
// once, for a refusal with a payload, a rule, a missing item, and a failure;
// a command that emitted none is refused as before.
func TestOutcomeCarriesTheActionsTheCommandEmitted(t *testing.T) {
	turnOn := map[string]any{"method": "settings.action", "params": map[string]any{"action": "checks", "on": true}, "label": "Turn on checks", "follow": map[string]any{"kind": "answer"}, "stray": "dropped"}
	runChecks := map[string]any{"method": "checks.run", "params": map[string]any{"id": "S-0001"}, "label": "Run the checks", "follow": map[string]any{"kind": "checks", "story": "S-0001"}}
	fatal := func(err string, acts ...any) []map[string]any {
		ev := map[string]any{"level": "FATAL", "err": err}
		if len(acts) > 0 {
			ev["actions"] = acts
		}
		return []map[string]any{ev}
	}
	refused, _ := json.Marshal(map[string]any{"refused": map[string]any{"id": "S-0001", "actions": []any{turnOn}}})

	_, e := outcome(Ran{Exit: 4, Stdout: refused, Events: fatal("refused: checks are off", turnOn, runChecks)}, nil, map[int]int{4: Refused})
	data, _ := e.Data.(map[string]any)
	acts, _ := data["actions"].([]actions.Action)
	if e.Code != Refused || e.Message != "checks are off" || data["id"] != "S-0001" || len(acts) != 2 {
		t.Fatalf("a refusal's payload and fatal event give one list: %+v", e)
	}
	if acts[0].Method != "settings.action" || acts[0].Params["action"] != "checks" || acts[1].Follow != (actions.Follow{Kind: actions.FollowChecks, Story: "S-0001"}) {
		t.Errorf("actions decode as flai wrote them: %+v", acts)
	}

	for _, c := range []struct {
		said string
		code int
	}{{"rule: S-0001 cannot move", Rule}, {"S-9999 not found", NotFound}, {"disk full", channel.CodeInternal}} {
		_, e := outcome(Ran{Exit: 1, Events: fatal(c.said, runChecks)}, nil, nil)
		data, _ := e.Data.(map[string]any)
		if acts, _ := data["actions"].([]actions.Action); e.Code != c.code || len(data) != 1 || len(acts) != 1 || acts[0].Method != "checks.run" {
			t.Errorf("%q carries the fatal event's actions: %+v", c.said, e)
		}
		if _, e := outcome(Ran{Exit: 1, Events: fatal(c.said)}, nil, nil); e.Code != c.code || e.Data != nil {
			t.Errorf("%q with no actions has no data: %+v", c.said, e)
		}
	}

	_, e = outcome(Ran{Exit: 4, Stdout: []byte(`{"refused":{"id":"S-0001"}}`), Events: fatal("refused: no")}, nil, map[int]int{4: Refused})
	if got, _ := json.Marshal(e); string(got) != `{"code":`+strconv.Itoa(Refused)+`,"message":"no","data":{"id":"S-0001"}}` {
		t.Errorf("a refusal with no actions is as before: %s", got)
	}
}

// ADR-0402 § 1: a refusal's actions are served with the host action each
// method's spec names and whether it is on for the project, as a thread
// entry's are; a method that is not a write the dashboard calls is served
// disabled, and the refusal it was given is left as it was.
func TestServedRefusalSetsEachActionsHostActionAndWhetherItIsOn(t *testing.T) {
	root := t.TempDir()
	host := Host{Enabled: func(action, at string) bool { return action == ActionSettings && at == root }}
	emitted := []any{
		map[string]any{"method": "settings.action", "params": map[string]any{"action": "checks", "on": true}, "label": "Turn on checks", "follow": map[string]any{"kind": "answer"}},
		map[string]any{"method": "checks.run", "params": map[string]any{"id": "S-0001"}, "label": "Run the checks", "follow": map[string]any{"kind": "checks"}},
		map[string]any{"method": "no.such", "params": map[string]any{}, "label": "Nothing", "follow": map[string]any{"kind": "answer"}},
	}
	e := &channel.Error{Code: Refused, Message: "no", Data: map[string]any{"id": "S-0001", "actions": emitted}}
	served := servedRefusal(e, host, root)
	data := served.Data.(map[string]any)
	acts, _ := data["actions"].([]ServedAction)
	want := []struct {
		hostAction string
		enabled    bool
	}{{ActionSettings, true}, {ActionChecks, false}, {"", false}}
	if len(acts) != len(want) || data["id"] != "S-0001" {
		t.Fatalf("served: %+v", served)
	}
	for i, w := range want {
		if acts[i].HostAction != w.hostAction || acts[i].Enabled != w.enabled {
			t.Errorf("action %d (%s): host_action %q enabled %v, want %q %v", i, acts[i].Method, acts[i].HostAction, acts[i].Enabled, w.hostAction, w.enabled)
		}
	}
	if _, still := e.Data.(map[string]any)["actions"].([]any); !still {
		t.Error("the refusal given is not changed")
	}
	if again := servedRefusal(served, host, root); len(again.Data.(map[string]any)["actions"].([]ServedAction)) != 3 {
		t.Errorf("serving a served refusal serves it again: %+v", again)
	}
	plain := &channel.Error{Code: Rule, Message: "no"}
	if servedRefusal(plain, host, root) != plain || servedRefusal(nil, host, root) != nil {
		t.Error("a refusal with no actions is itself")
	}
}

// ADR-0402 § 2: refusalWith adds the host API's own actions to a refusal's
// data, served, keeping its keys and any actions it named, and makes data of
// a refusal with none or with a struct of its own.
func TestRefusalWithKeepsTheRefusalsKeys(t *testing.T) {
	root := t.TempDir()
	host := Host{Enabled: func(action, _ string) bool { return action == ActionSettings }}
	off := &channel.Error{Code: Disabled, Message: "checks are off", Data: map[string]any{"action": ActionChecks, "enable": EnableCommand(ActionChecks)}}
	with := refusalWith(off, host, root, actions.TurnOn(ActionChecks))
	data := with.Data.(map[string]any)
	acts, _ := data["actions"].([]ServedAction)
	if with.Code != Disabled || with.Message != off.Message || data["action"] != ActionChecks || data["enable"] != EnableCommand(ActionChecks) || len(acts) != 1 {
		t.Fatalf("refusalWith keeps the refusal: %+v", with)
	}
	if acts[0].Method != "settings.action" || acts[0].HostAction != ActionSettings || !acts[0].Enabled {
		t.Errorf("the action is served: %+v", acts[0])
	}
	if _, had := off.Data.(map[string]any)["actions"]; had {
		t.Error("the refusal given is not changed")
	}
	more := refusalWith(with, host, root, actions.RunChecks("S-0001"), actions.TurnOn(ActionChecks))
	if acts := more.Data.(map[string]any)["actions"].([]ServedAction); len(acts) != 2 || acts[1].Method != "checks.run" {
		t.Errorf("actions it named stay, each once: %+v", acts)
	}
	bare := refusalWith(&channel.Error{Code: Rule, Message: "no"}, host, root, actions.TurnOn(ActionChecks))
	if data, _ := bare.Data.(map[string]any); len(data) != 1 || data["actions"] == nil {
		t.Errorf("a refusal with no data gets data: %+v", bare)
	}
	type reasons struct {
		Reasons []string `json:"reasons"`
	}
	typed := refusalWith(&channel.Error{Code: Refused, Message: "no", Data: reasons{Reasons: []string{"held"}}}, host, root, actions.TurnOn(ActionChecks))
	if data, _ := typed.Data.(map[string]any); data["reasons"] == nil || data["actions"] == nil {
		t.Errorf("a refusal with a struct keeps its keys: %+v", typed)
	}
	if same := refusalWith(off, host, root); same != off {
		t.Error("no actions leave the refusal as it was")
	}
}

func TestOutcomeKeepsTheCommandsStandardErrorOutOfTheAnswersJSON(t *testing.T) {
	ran := Ran{Stdout: []byte(`{"ok":true}`), Events: []map[string]any{
		{"level": "INFO", "msg": "started"},
		{"level": "WARN", "msg": "careful", "detail": "the tier is slow"},
		{"level": "ERROR", "msg": "tier failed", "err": "exit status 2"},
	}}
	res, e := outcome(ran, nil, nil)
	if e != nil {
		t.Fatalf("outcome: %v", e)
	}
	w := res.(Written)
	if want := "started\nthe tier is slow\nexit status 2"; w.stderr != want {
		t.Errorf("stderr = %q, want %q", w.stderr, want)
	}
	raw, err := json.Marshal(w)
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"data":{"ok":true},"warnings":["the tier is slow"]}`; string(raw) != want {
		t.Errorf("JSON = %s, want %s", raw, want)
	}
}

func TestStderrOfKeepsTheTailOnAWholeCharacter(t *testing.T) {
	long := strings.Repeat("é", stderrMax) // two bytes each
	got := stderrOf(Ran{Events: []map[string]any{{"msg": "head"}, {"msg": long}}})
	if len(got) > stderrMax || !utf8.ValidString(got) || !strings.HasSuffix(long, got) {
		t.Errorf("stderrOf kept %d bytes, valid %v, a tail %v", len(got), utf8.ValidString(got), strings.HasSuffix(long, got))
	}
}

// turnOnServed is the one action a refusal of a host action that is off
// carries, served, or fails t.
func turnOnServed(t *testing.T, e *channel.Error) ServedAction {
	t.Helper()
	data, _ := e.Data.(map[string]any)
	acts, _ := data["actions"].([]ServedAction)
	if len(acts) != 1 {
		t.Fatalf("want one served action: %+v", e)
	}
	return acts[0]
}

// ADR-0402 § 2: a host action that is off is refused with the command that
// turns it on in a shell, as enable, and the action settings.action that
// turns it on from the dashboard, served with its host action, settings, and
// whether that is on; the host-wide refusal carries the same and hostwide.
func TestTurnOnNotEnabledCarriesTheActionThatTurnsItOn(t *testing.T) {
	root := t.TempDir()
	settingsOn := Host{Enabled: func(action, at string) bool { return action == ActionSettings && at == root }}
	for _, c := range []struct {
		name     string
		e        *channel.Error
		enable   string
		hostwide bool
		enabled  bool
	}{
		{"this project's, settings on", notEnabled(settingsOn, root, ActionChecks, "this project"), EnableCommand(ActionChecks), false, true},
		{"this project's, settings off", notEnabled(Host{}, root, ActionChecks, "this project"), EnableCommand(ActionChecks), false, false},
		{"every project's", notEnabledEverywhere(settingsOn, root, ActionChecks), EnableEverywhere(ActionChecks), true, true},
	} {
		data, _ := c.e.Data.(map[string]any)
		if c.e.Code != Disabled || data["action"] != ActionChecks || data["enable"] != c.enable || (data["hostwide"] == true) != c.hostwide || data["reason"] != nil {
			t.Errorf("%s: the refusal keeps action and enable: %+v", c.name, c.e)
			continue
		}
		a := turnOnServed(t, c.e)
		if a.Method != "settings.action" || a.Params["action"] != ActionChecks || a.Params["on"] != true || a.HostAction != ActionSettings || a.Enabled != c.enabled {
			t.Errorf("%s: served %+v", c.name, a)
		}
	}
}

// ADR-0385: a host action kept to a shell, settings and each of shellOnly,
// is refused with no action, since no dashboard turns it on, and with the
// operators guide's reason, word for word, and the guide's section.
func TestTurnOnShellOnlyRefusalCarriesTheGuidesReason(t *testing.T) {
	doc, err := os.ReadFile(filepath.Join("..", "..", "..", "docs", "operators", "index.md"))
	if err != nil {
		t.Fatal(err)
	}
	_, section, _ := strings.Cut(strings.ReplaceAll(string(doc), "**", ""), "## What you still do in a shell\n")
	section, _, _ = strings.Cut(section, "\n## ")
	kept := []string{ActionSettings}
	for a := range shellOnly {
		kept = append(kept, a)
	}
	if len(shellReasons) != len(kept) {
		t.Errorf("shellReasons names %d host actions, want settings and shellOnly's %d", len(shellReasons), len(kept)-1)
	}
	root := t.TempDir()
	all := Host{Enabled: func(string, string) bool { return true }}
	for _, a := range kept {
		reason := shellReasons[a]
		if reason == "" || !strings.Contains(section, reason) {
			t.Errorf("%s: the reason %q is not the guide's under What you still do in a shell", a, reason)
		}
		for _, e := range []*channel.Error{notEnabled(all, root, a, "this project"), notEnabledEverywhere(all, root, a)} {
			data, _ := e.Data.(map[string]any)
			if _, has := data["actions"]; has || data["reason"] != reason || data["guide"] != shellGuide || data["action"] != a || data["enable"] == nil {
				t.Errorf("%s: a shell's host action carries the reason and no action: %+v", a, e)
			}
		}
	}
	for _, step := range []actions.ShellStep{actions.ShellAutoApprove, actions.ShellKey} {
		if step.Reason == "" || !strings.Contains(section, step.Reason) || step.Guide != shellGuide {
			t.Errorf("the step %+v is not the guide's under What you still do in a shell", step)
		}
	}
	if !strings.Contains(string(doc), "## What you still do in a shell") || !strings.HasSuffix(shellGuide, "#what-you-still-do-in-a-shell") {
		t.Error("the guide's section is the one shellGuide links")
	}
}

// turnOnQueueRefusal stands for a refusal's struct data, as
// *mergequeue.Refusal is, with the actions it names.
type turnOnQueueRefusal struct {
	Text    string           `json:"text"`
	Actions []actions.Action `json:"actions,omitempty"`
}

// ADR-0402 § 1: struct data that names actions becomes its object, kept key
// for key, with its actions served; struct data that names none is left as
// it was, the same value.
func TestTurnOnServedRefusalServesTheActionsOfStructData(t *testing.T) {
	root := t.TempDir()
	host := Host{Enabled: func(action, _ string) bool { return action == ActionMergeQueue }}
	given := &turnOnQueueRefusal{Text: "held", Actions: []actions.Action{actions.ResumeQueue()}}
	e := &channel.Error{Code: Refused, Message: "held", Data: given}
	served := servedRefusal(e, host, root)
	data, _ := served.Data.(map[string]any)
	acts, _ := data["actions"].([]ServedAction)
	if data["text"] != "held" || len(acts) != 1 || acts[0].Method != "queue.hold" || acts[0].HostAction != ActionMergeQueue || !acts[0].Enabled {
		t.Fatalf("struct data with actions is served: %+v", served)
	}
	if e.Data != any(given) {
		t.Error("the refusal given is not changed")
	}
	for _, d := range []any{&mergequeue.Refusal{Text: "held", Reasons: []mergequeue.Reason{{Kind: "held", Text: "the queue is held"}}}, &turnOnQueueRefusal{Text: "held"}, turnOnQueueRefusal{Text: "held"}, "held", []string{"held"}} {
		plain := &channel.Error{Code: Refused, Message: "held", Data: d}
		if got := servedRefusal(plain, host, root); got != plain || !reflect.DeepEqual(got.Data, d) {
			t.Errorf("data %#v with no actions is left as it was: %+v", d, got)
		}
	}
}

// ADR-0402 § 1: an Accept is served with the host action its acceptance
// needs in the project, none under local acceptance and forge under
// pull-request acceptance, so that the dashboard draws it off while forge is.
func TestServeActionsGivesAcceptTheForgeUnderPullRequestAcceptance(t *testing.T) {
	p := withDocs(t)
	host := Host{Enabled: func(string, string) bool { return false }}
	accept := []actions.Action{actions.Accept("S-0001")}
	if got := serveActions(host, p.Root, accept); got[0].HostAction != "" || !got[0].Enabled {
		t.Errorf("under local acceptance: %+v, want no host action, enabled", got[0])
	}
	m := filepath.Join(p.Root, "system-flow.yaml")
	data, err := os.ReadFile(m)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(m, append(data, "acceptance:\n  mode: pull-request\n"...), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := serveActions(host, p.Root, accept); got[0].HostAction != ActionForge || got[0].Enabled {
		t.Errorf("under pull-request acceptance with forge off: %+v, want forge, disabled", got[0])
	}
}

// I-0562: the reason and guide the fatal event names reach the refusal's
// data, beside its actions, for an exit that carries a payload and for any
// other; both or neither, and never over a payload's own reason.
func TestOutcomeCarriesTheShellStepTheCommandNamed(t *testing.T) {
	why := actions.ShellKey.Reason
	acts := []any{map[string]any{"method": "agent.start", "params": map[string]any{"id": "S-0001"}, "label": "Start its agent"}}
	for _, c := range []struct {
		name          string
		exit          int
		stdout        string
		event         map[string]any
		reason, guide any
		acts          bool
	}{
		{"any other exit", 1, "", map[string]any{"reason": why, "guide": shellGuide}, why, shellGuide, false},
		{"a rule with actions", 1, "", map[string]any{"err": "rule: no", "reason": why, "guide": shellGuide, "actions": acts}, why, shellGuide, true},
		{"a payload", 4, `{"refused":{"story":"S-0001"}}`, map[string]any{"reason": why, "guide": shellGuide}, why, shellGuide, false},
		{"no payload at its exit", 4, "", map[string]any{"reason": why, "guide": shellGuide}, why, shellGuide, false},
		{"a payload's own reason", 4, `{"refused":{"reason":"main moved"}}`, map[string]any{"reason": why, "guide": shellGuide}, "main moved", nil, false},
		{"a reason alone", 1, "", map[string]any{"reason": why, "actions": acts}, nil, nil, true},
		{"a guide alone", 4, `{"refused":{}}`, map[string]any{"guide": shellGuide}, nil, nil, false},
	} {
		ev := map[string]any{"level": "FATAL", "msg": "command failed", "err": "no"}
		for k, v := range c.event {
			ev[k] = v
		}
		_, e := outcome(Ran{Exit: c.exit, Stdout: []byte(c.stdout), Events: []map[string]any{ev}}, nil, map[int]int{4: Refused})
		if e == nil {
			t.Fatalf("%s: not refused", c.name)
		}
		data, _ := e.Data.(map[string]any)
		if data["reason"] != c.reason || data["guide"] != c.guide || (data["actions"] != nil) != c.acts {
			t.Errorf("%s: data %+v", c.name, e.Data)
		}
	}
	if _, e := outcome(Ran{Exit: 1, Events: []map[string]any{{"level": "FATAL", "err": "disk full"}}}, nil, nil); e.Data != nil {
		t.Errorf("a refusal with no step and no action has no data: %+v", e.Data)
	}
}
