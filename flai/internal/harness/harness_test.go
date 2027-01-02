package harness

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/config"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/mcphttp"
	"github.com/bytepunx/system-flow/flai/internal/roles"
	"github.com/bytepunx/system-flow/flai/internal/usage"
)

func req(a *manifest.Agent) Request {
	return Request{Story: "S-0104", Root: "/p/flow", Project: "flow", Agent: a, Name: "agent-S-0104", Flai: "/usr/local/bin/flai"}
}

// mustPrompt is r's prompt, failing the test when it does not render.
func mustPrompt(t *testing.T, r Request) string {
	t.Helper()
	p, err := Prompt(r)
	if err != nil {
		t.Fatalf("Prompt: %v", err)
	}
	return p
}

// after is the value that follows flag in argv, empty when flag is not there.
func after(argv []string, flag string) string {
	i := slices.Index(argv, flag)
	if i < 0 || i+1 >= len(argv) {
		return ""
	}
	return argv[i+1]
}

func TestClaudeCodeRunsHeadlessWithTheStorysModelAndFlaisMCP(t *testing.T) {
	a := &manifest.Agent{Harness: ClaudeCode, Model: "claude-opus-5-5", Config: map[string]string{"effort": "high", "max_budget_usd": "12.50"}}
	name, ad, err := For(a, false)
	if err != nil || name != ClaudeCode {
		t.Fatalf("For: %q %v", name, err)
	}
	st, err := ad.Start(req(a), Host{})
	if err != nil {
		t.Fatal(err)
	}
	argv := st.Argv
	if argv[0] != "claude" || argv[1] != "-p" || !strings.Contains(argv[2], "work story S-0104") {
		t.Fatalf("program and prompt: %q", argv[:3])
	}
	for flag, want := range map[string]string{"--model": "claude-opus-5-5", "--effort": "high", "--max-budget-usd": "12.50",
		"--output-format": "stream-json", "--permission-mode": "acceptEdits", "--allowedTools": "Bash,Monitor,mcp__flai", "--name": "flow S-0104"} {
		if got := after(argv, flag); got != want {
			t.Errorf("%s = %q, want %q (%q)", flag, got, want, argv)
		}
	}
	raw := after(argv, "--mcp-config")
	var mcp struct {
		MCPServers map[string]struct {
			Command string   `json:"command"`
			Args    []string `json:"args"`
		} `json:"mcpServers"`
	}
	if !slices.Contains(argv, "--strict-mcp-config") {
		t.Errorf("the agent's MCP servers are flai's alone: %q", argv)
	}
	// the server is told the agent's name as an argument, which no environment
	// a harness sets for it can replace (S-0114, I-0037)
	if err := json.Unmarshal([]byte(raw), &mcp); err != nil || mcp.MCPServers["flai"].Command != "/usr/local/bin/flai" || !slices.Equal(mcp.MCPServers["flai"].Args, []string{"mcp", "--agent", "agent-S-0104"}) {
		t.Fatalf("mcp config %s: %v", raw, err)
	}

	// the operator's program and arguments replace the defaults; the story's stay
	st, err = ad.Start(req(a), Host{Program: "/opt/claude", Args: []string{"--permission-mode", "bypassPermissions"}})
	if err != nil {
		t.Fatal(err)
	}
	if st.Argv[0] != "/opt/claude" || slices.Contains(st.Argv, "--allowedTools") {
		t.Fatalf("host: %q", st.Argv)
	}
	if got := after(st.Argv, "--permission-mode"); got != "bypassPermissions" {
		t.Fatalf("permission mode %q", got)
	}
	// no model: the harness's own default
	st, _ = ad.Start(req(&manifest.Agent{Harness: ClaudeCode}), Host{})
	if slices.Contains(st.Argv, "--model") {
		t.Fatalf("model with none given: %q", st.Argv)
	}
}

// Headless, claude-code refuses a write under .claude/ unless a permission
// handler approves it; flai's permission_prompt is that handler, with the
// default host arguments and with the operator's own, ahead of them (S-0257).
func TestClaudeCodeAsksFlaisPermissionPrompt(t *testing.T) {
	a := &manifest.Agent{Harness: ClaudeCode}
	for _, host := range []Host{{}, {Program: "claude", Args: []string{"--permission-mode", "acceptEdits"}}} {
		st, err := (claudeCode{}).Start(req(a), host)
		if err != nil {
			t.Fatal(err)
		}
		if got := after(st.Argv, "--permission-prompt-tool"); got != "mcp__flai__permission_prompt" {
			t.Errorf("host %v: --permission-prompt-tool = %q (%q)", host, got, st.Argv)
		}
		if i, j := slices.Index(st.Argv, "--permission-prompt-tool"), slices.Index(st.Argv, "--permission-mode"); i < 0 || j < i {
			t.Errorf("host %v: the handler comes before the operator's arguments: %q", host, st.Argv)
		}
	}
}

// I-0265, ADR-0289: a story's agent, and a strategic agent, started with the
// operator's outside folders in its request get each as --add-dir, in order,
// after flai's permission handler and before the operator's arguments, so
// that its sub-agents, which inherit the session's added folders, read and
// write there; a folder in the host alone is not passed, since pilot starts
// the inner harness with an empty Host, and a folder that is not absolute
// is refused. The default arguments allow Monitor, which runs a shell
// command as Bash does.
func TestClaudeCodeAddsTheOperatorsOutsideFolders(t *testing.T) {
	a := &manifest.Agent{Harness: ClaudeCode}
	if def := (claudeCode{}).DefaultHost(); !slices.Equal(def.Args, []string{"--permission-mode", "acceptEdits", "--allowedTools", "Bash,Monitor,mcp__flai"}) {
		t.Errorf("default arguments %q do not allow Monitor", def.Args)
	}
	outside := []string{"/srv/other-repo", "/home/me/src/kluster"}
	story := req(a)
	story.Outside = outside
	planner := Request{Role: "plan", Item: "E-0016", Root: "/p/flow", Project: "flow", Agent: a, Name: "planner-E-0016", Flai: "/usr/local/bin/flai", Outside: outside}
	want := []string{"--permission-prompt-tool", PermissionPromptTool, "--add-dir", "/srv/other-repo", "--add-dir", "/home/me/src/kluster", "--permission-mode", "acceptEdits", "--allowedTools", "Bash,Monitor,mcp__flai"}
	for what, r := range map[string]Request{"story": story, "planner": planner} {
		st, err := (claudeCode{}).Start(r, Host{})
		if err != nil {
			t.Fatalf("%s: %v", what, err)
		}
		i := slices.Index(st.Argv, "--permission-prompt-tool")
		if i < 0 || !slices.Equal(st.Argv[i:], want) {
			t.Errorf("%s: argv ends %q, want %q", what, st.Argv[max(i, 0):], want)
		}
	}
	// the request's folders, not the host's
	st, err := (claudeCode{}).Start(req(a), Host{Outside: outside})
	if err != nil {
		t.Fatal(err)
	}
	if slices.Contains(st.Argv, "--add-dir") {
		t.Errorf("a folder in the host alone is passed: %q", st.Argv)
	}
	for _, bad := range []string{"relative/dir", "--dangerously-skip-permissions"} {
		r := req(a)
		r.Outside = []string{bad}
		if _, err := (claudeCode{}).Start(r, Host{}); err == nil || !strings.Contains(err.Error(), "is not an absolute path") {
			t.Errorf("outside %q: %v", bad, err)
		}
	}
}

func TestAStoryNamesTunablesNeverFlags(t *testing.T) {
	for _, c := range []struct {
		config map[string]string
		says   string
	}{
		{map[string]string{"permission_mode": "bypassPermissions"}, `takes no config key "permission_mode"; it takes effort, fallback_model, max_budget_usd`},
		{map[string]string{"effort": "--dangerously-skip-permissions"}, "must be low, medium, high, xhigh, or max"},
		{map[string]string{"max_budget_usd": "lots"}, "an amount of dollars"},
		{map[string]string{"fallback_model": "-x"}, "a model's name"},
	} {
		a := &manifest.Agent{Harness: ClaudeCode, Config: c.config}
		if _, err := (claudeCode{}).Start(req(a), Host{}); err == nil || !strings.Contains(err.Error(), c.says) {
			t.Errorf("%v: %v", c.config, err)
		}
	}
}

func TestWhichAdapterAStoryGets(t *testing.T) {
	if _, _, err := For(&manifest.Agent{Harness: "cursor"}, true); err == nil || !strings.Contains(err.Error(), `cannot start harness "cursor"; it can start claude-code, command, container, opencode`) {
		t.Fatalf("unknown: %v", err)
	}
	if name, _, err := For(nil, true); err != nil || name != Command {
		t.Fatalf("no agent, a command set: %q %v", name, err)
	}
	if name, _, err := For(&manifest.Agent{Model: "m"}, true); err != nil || name != Command {
		t.Fatalf("a model, no harness: %q %v", name, err)
	}
	// ADR-0261: an agent that names no harness, with no command set, starts
	// on flai's built-in default rather than being refused
	if name, _, err := For(nil, false); err != nil || name != ClaudeCode {
		t.Fatalf("no agent, no command: %q %v", name, err)
	}
	if name, _, err := For(&manifest.Agent{Model: "m"}, false); err != nil || name != ClaudeCode {
		t.Fatalf("a model, no harness, no command: %q %v", name, err)
	}
	if _, _, err := For(&manifest.Agent{Harness: Command}, false); err == nil || !strings.Contains(err.Error(), "none is set for this project: set it on the dashboard's Harnesses page, /settings/harnesses, or with flai serve agent set -- <program> [args...]") {
		t.Fatalf("command harness with no command: %v", err)
	}
	if _, _, err := For(&manifest.Agent{Harness: "cursor"}, true); err == nil || !strings.Contains(err.Error(), "on the dashboard's Agents page, /settings/agents, or with flai agent set --harness <name>") {
		t.Fatalf("unknown harness names no page: %v", err)
	}
	for _, commandSet := range []bool{true, false} {
		name, ad, err := For(&manifest.Agent{Harness: None}, commandSet)
		if err == nil || name != "" || ad != nil || !strings.Contains(err.Error(), "runs elsewhere (harness none), so flai serve starts nothing for it: start it yourself with flai story start") {
			t.Fatalf("harness none, command set %v: %q %v %v", commandSet, name, ad, err)
		}
	}
}

// I-0440: the harnesses manifest lets an agent name are the adapters' names,
// so that what is saved is what flai can start, and its none is None.
func TestManifestNamesTheHarnessesFlaiCanStart(t *testing.T) {
	if got := manifest.StartableHarnesses(); !slices.Equal(got, Names()) {
		t.Errorf("manifest's harnesses %v, the adapters' %v: add or remove the name in manifest's startable", got, Names())
	}
	if manifest.HarnessNone != None {
		t.Errorf("manifest's none %q, harness's %q", manifest.HarnessNone, None)
	}
}

// ADR-0367: the types config takes for a named harness are the adapters'
// names, so that a harness the configuration takes is one flai can start.
func TestConfigHarnessTypesAreTheAdapters(t *testing.T) {
	got := config.HarnessTypes()
	slices.Sort(got)
	if !slices.Equal(got, Names()) {
		t.Errorf("config's harness types %v, the adapters' %v: add or remove the name in config's harnessTypes", got, Names())
	}
	if config.DefaultHarnessType != ClaudeCode || config.ContainerHarness != Container {
		t.Errorf("config's default type %q and container %q", config.DefaultHarnessType, config.ContainerHarness)
	}
}

func TestAnAgentRunsElsewhereOnlyWhenItsHarnessIsNone(t *testing.T) {
	if !Elsewhere(&manifest.Agent{Harness: None, Model: "m"}) {
		t.Fatal("harness none: not elsewhere")
	}
	for _, a := range []*manifest.Agent{nil, {}, {Model: "m"}, {Harness: ClaudeCode}, {Harness: Command}, {Harness: "nonesuch"}} {
		if Elsewhere(a) {
			t.Errorf("%+v: elsewhere", a)
		}
	}
	if _, ok := Adapters[None]; ok || slices.Contains(Names(), None) {
		t.Fatal("none is an adapter")
	}
	if got := ElsewhereRefusal("S-0513"); !strings.HasPrefix(got, "S-0513's agent runs elsewhere (harness none)") || !strings.Contains(got, "flai story start S-0513") {
		t.Fatalf("refusal: %s", got)
	}
}

func TestEachAdapterStatesItsCapabilities(t *testing.T) {
	want := map[string]Capabilities{
		ClaudeCode: {Resume: true, Guard: true, Ask: true, RoleModels: true, StrategicAgents: true, Cost: true},
		Command:    {},
		Container:  {Resume: true, Guard: true, Ask: true, RoleModels: true, StrategicAgents: true, Cost: true},
		OpenCode:   {Resume: true, Guard: true},
	}
	for _, name := range Names() {
		w, ok := want[name]
		if !ok {
			t.Errorf("adapter %q states capabilities no test pins: add it here", name)
			continue
		}
		if got := Adapters[name].Capabilities(); got != w {
			t.Errorf("%s: capabilities %+v, want %+v", name, got, w)
		}
	}
	for name := range want {
		if _, ok := Adapters[name]; !ok {
			t.Errorf("capabilities pinned for %q, which is not an adapter", name)
		}
	}
}

// ADR-0130: claude-code's reader reads its stream-json into events, a fresh
// reader each time; the command's and opencode's read nothing of the same
// log.
func TestEachAdapterGivesItsReader(t *testing.T) {
	wait := []byte(`{"type":"assistant","timestamp":"2026-10-12T10:00:00Z","session_id":"s","message":{"id":"m1","model":"claude-opus-5-5",` +
		`"content":[{"type":"tool_use","id":"w1","name":"mcp__flai__wait_for_events","input":{}}],"usage":{"input_tokens":1,"output_tokens":1}}}`)
	woken := []byte(`{"type":"user","timestamp":"2026-10-12T10:30:00Z","session_id":"s","message":{"content":[{"type":"tool_result","tool_use_id":"w1","content":"{\"timed_out\":true}"}]}}`)
	cc := Adapters[ClaudeCode].Reader()
	events, ok := cc.Read(wait)
	if !ok || len(events) != 2 || events[0].Kind != usage.Call || events[0].MessageID != "m1" || events[1].Kind != usage.ToolCall || events[1].ToolID != "w1" {
		t.Fatalf("claude-code read %+v, %v; want the call and its tool call", events, ok)
	}
	if got, _ := cc.Read(woken); len(got) != 1 || got[0].Result != `{"timed_out":true}` {
		t.Errorf("claude-code read the wait's result as %+v, want its text", got)
	}
	if got, _ := Adapters[ClaudeCode].Reader().Read(woken); len(got) != 1 || got[0].Result != "" {
		t.Errorf("a fresh reader read %+v, want the result of a wait it has not seen unread", got)
	}
	for _, line := range [][]byte{wait, woken} {
		for _, name := range []string{Command, OpenCode} {
			if got, ok := Adapters[name].Reader().Read(line); ok || got != nil {
				t.Errorf("%s's reader read %+v, %v; want nothing", name, got, ok)
			}
		}
	}
}

func TestTheOperatorsCommandGetsTheModelAndTheConfig(t *testing.T) {
	a := &manifest.Agent{Model: "claude-sonnet-5", Config: map[string]string{"anything": "goes here"}}
	st, err := (command{}).Start(req(a), Host{Program: "run-agent", Args: []string{"--story={story}", "{root}", "--model", "{model}", "{harness}"}})
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"run-agent", "--story=S-0104", "/p/flow", "--model", "claude-sonnet-5", "command"}; !slices.Equal(st.Argv, want) {
		t.Fatalf("argv %q, want %q", st.Argv, want)
	}
	if want := []string{"FLAI_MODEL=claude-sonnet-5", "FLAI_HARNESS=command", `FLAI_AGENT_CONFIG={"anything":"goes here"}`}; !slices.Equal(st.Env, want) {
		t.Fatalf("env %q", st.Env)
	}
	if _, err := (command{}).Start(req(nil), Host{}); err == nil {
		t.Fatal("no command set: started")
	}
}

func TestThePromptKeepsTheAgentToItsStoryAndTheInbox(t *testing.T) {
	p := mustPrompt(t, req(nil))
	if strings.Contains(p, "--cat") {
		t.Errorf("an agent with a story primes with its pack, not every convention:\n%s", p)
	}
	for _, want := range []string{"agent-S-0104", "A brief is not the document", "doc_get and its heading", "before relying on it or changing what it describes", "doc_search", "no other story", "thread_open", "wait_for_events", "flai move S-0104 review", "commit everything outstanding in the worktree", "refused while anything is uncommitted", "flai block S-0104"} {
		if !strings.Contains(p, want) {
			t.Errorf("prompt lacks %q", want)
		}
	}
}

// I-0224: a trial of an agent image, a start request with probe set, only
// reads and reports, whatever its story or role, and never works the story
// whose mounts it runs in.
func TestAProbeOnlyReadsAndReports(t *testing.T) {
	r := req(nil)
	r.Probe = true
	p := mustPrompt(t, r)
	for _, want := range []string{
		"You are agent-S-0104, started by hand as a trial of the agent image, not as any story's agent.",
		"You run in the mounts of story S-0104, but S-0104 is not yours to work",
		"Do no work on any item",
		"inbox", "board", "item_get", "doc_get", "doc_search",
		"flai version", "git status", "git log -1",
		"Report one line per check", "Then end.",
	} {
		if !strings.Contains(p, want) {
			t.Errorf("a probe's prompt lacks %q:\n%s", want, p)
		}
	}
	_, never, ok := strings.Cut(p, "Never call the flai MCP tools that write: ")
	if !ok {
		t.Fatalf("a probe's prompt names no tools never to call:\n%s", p)
	}
	never, _, _ = strings.Cut(never, ".")
	for _, tool := range []string{"story_start", "stream_state", "task_done", "item_new", "item_edit", "item_move", "thread_open", "thread_reply", "verify"} {
		if !strings.Contains(never, tool) {
			t.Errorf("a probe is not told never to call %s:\n%s", tool, p)
		}
	}
	for _, story := range []string{"story_start with S-0104", "flai story start", "flai stream open", "flai stream state", "flai prime --story", "Work S-0104 to review", "flai task done", "flai move S-0104"} {
		if strings.Contains(p, story) {
			t.Errorf("a probe's prompt holds the story prompt's %q:\n%s", story, p)
		}
	}

	r.Story = ""
	if p := mustPrompt(t, r); strings.Contains(p, "mounts of story") || !strings.Contains(p, "trial of the agent image") {
		t.Errorf("a probe with no story names none:\n%s", p)
	}

	for _, r := range []Request{planReq("S-0104", nil), orchestrateReq(nil)} {
		r.Probe = true
		if p, want := mustPrompt(t, r), mustPrompt(t, Request{Name: r.Name, Probe: true}); p != want {
			t.Errorf("a probe in role %s does not get the probe's prompt first:\n%s", r.Role, p)
		}
	}
}

// S-0274: an agent for a ready story begins it with one call, story_start or
// flai story start, and reads every part of the pack its answer lacks; one
// for a story already in progress, which story_start refuses, still primes
// and takes it up with flai stream open.
func TestAReadyStoryBeginsWithStoryStart(t *testing.T) {
	p := mustPrompt(t, req(nil))
	for _, want := range []string{
		"Follow CLAUDE.md, or AGENTS.md where there is no CLAUDE.md. Begin with the flai MCP tool story_start with S-0104 (flai story start S-0104 on the host)",
		"moves S-0104 to in-progress, opens its narrative and its branch in a worktree, primes your session, and answers your inbox",
		"Work in the worktree it answers.",
		"read every part",
		"When the answer holds part 1, read part 2 on with the flai MCP tool prime and S-0104; when it holds only the pack's header, read every part with prime.",
		"A brief is not the document",
		"Write the story's tasks if it has none, or review the ones the planner drafted",
	} {
		if !strings.Contains(p, want) {
			t.Errorf("a ready story's prompt lacks %q:\n%s", want, p)
		}
	}
	for _, never := range []string{"flai stream open", "flai prime --story"} {
		if strings.Contains(p, never) {
			t.Errorf("a ready story's prompt still names %q:\n%s", never, p)
		}
	}
	r := req(nil)
	r.Started = true
	if p := mustPrompt(t, r); !strings.Contains(p, "Begin with the flai MCP tool story_start with S-0104") || strings.Contains(p, "flai stream open") {
		t.Errorf("an operator's start of a ready story begins with story_start:\n%s", p)
	}

	r.Past = []string{"held (overlap): touches flai/cmd"}
	p = mustPrompt(t, r)
	for _, want := range []string{"Begin with the flai MCP tool story_start with S-0104", "If story_start refuses S-0104 because the board holds it, start it as the operator asked with flai move S-0104 in-progress, which only warns of the hold, then prime your session with flai prime --story S-0104", "flai stream open S-0104"} {
		if !strings.Contains(p, want) {
			t.Errorf("a start past a hold lacks %q:\n%s", want, p)
		}
	}

	r = req(nil)
	r.Begun = &Begun{By: "alex", At: "2026-10-01T07:40:00Z", Agent: "agent-S-0104"}
	p = mustPrompt(t, r)
	for _, want := range []string{"Follow CLAUDE.md, or AGENTS.md where there is no CLAUDE.md. Prime your session with flai prime --story S-0104 (or the flai MCP tool prime)", "take S-0104 up with flai stream open S-0104", "A brief is not the document"} {
		if !strings.Contains(p, want) {
			t.Errorf("the reconcile prompt lacks %q:\n%s", want, p)
		}
	}
	if strings.Contains(p, "story_start") || strings.Contains(p, "flai story start") {
		t.Errorf("a story in progress is not started with story_start, which refuses it:\n%s", p)
	}

	r = req(nil)
	r.Restart, r.AutoRestart = "ended (exit 1) with S-0104 in in-progress", "1 of 2"
	if p := mustPrompt(t, r); !strings.Contains(p, "Prime your session with flai prime --story S-0104") || !strings.Contains(p, "flai stream open S-0104") || strings.Contains(p, "story_start") {
		t.Errorf("an automatic restart takes the story up:\n%s", p)
	}

	r = req(nil)
	r.Restart = "ended (exit 1) with S-0104 in ready"
	p = mustPrompt(t, r)
	for _, want := range []string{"If S-0104 is still ready, begin with the flai MCP tool story_start with S-0104", "If it is in progress already, prime your session with flai prime --story S-0104", "take S-0104 up with flai stream open S-0104"} {
		if !strings.Contains(p, want) {
			t.Errorf("a restart lacks %q:\n%s", want, p)
		}
	}
}

// S-0116: a restarted agent is told how its last one ended and to go on
// from the story's narrative.
func TestARestartedAgentIsToldHowTheLastOneEnded(t *testing.T) {
	if p := mustPrompt(t, req(nil)); !strings.Contains(p, "because it entered ready.") {
		t.Errorf("first start: %s", p)
	}
	r := req(nil)
	r.Restart = "ended (exit 1) with S-0104 in in-progress"
	p := mustPrompt(t, r)
	for _, want := range []string{"because the operator restarted it: its last agent ended (exit 1) with S-0104 in in-progress.", "Current state and Next steps", "rather than starting over", "flai stream open S-0104", "flai move S-0104 review"} {
		if !strings.Contains(p, want) {
			t.Errorf("restart prompt lacks %q:\n%s", want, p)
		}
	}
}

// S-0534: an agent flai serve started again once the usage limit no longer
// held its provider is told so, and not that the operator restarted it.
func TestAnAgentStartedAgainAfterTheUsageLimitIsToldSo(t *testing.T) {
	r := req(nil)
	r.Restart, r.AfterLimit = "ended on the harness's usage limit (usage_limit_reached, 429); it resets at 2026-10-28T08:00:00Z", true
	p := mustPrompt(t, r)
	for _, want := range []string{"because its last agent ended on the harness's usage limit", "started it again on its own once the host's usage limit no longer held its provider, spending no automatic restart", "rather than starting over"} {
		if !strings.Contains(p, want) {
			t.Errorf("the prompt after the usage limit lacks %q:\n%s", want, p)
		}
	}
	if strings.Contains(p, "the operator restarted it") {
		t.Errorf("the prompt after the usage limit says the operator restarted it:\n%s", p)
	}
}

// S-0177, ADR-0064: an agent started for a story begun on another host is
// told where, when, and by whom, to reconcile rather than start over, and
// which threads to read.
func TestAnAgentForAStoryBegunElsewhereIsToldWhereItWasBegun(t *testing.T) {
	r := req(nil)
	r.Begun = &Begun{By: "agent-S-0104", At: "2026-10-01T07:40:00Z", Agent: "agent-S-0104", Host: "far-away", Threads: []string{"TH-0041"}}
	p := mustPrompt(t, r)
	for _, want := range []string{
		"because the operator started it here, and this host has had no agent for it: it was begun by agent-S-0104, who moved it to in-progress at 2026-10-01T07:40:00Z, on the host far-away.",
		"run flai stream open S-0104",
		"from this clone, else from the remote, else new from the main branch",
		"go on from what is committed rather than starting over",
		"TH-0041, on the story, has an entry by someone else since it was begun: read it with the flai MCP tool thread_get",
		"flai move S-0104 review",
	} {
		if !strings.Contains(p, want) {
			t.Errorf("prompt lacks %q:\n%s", want, p)
		}
	}
	if strings.Contains(p, "entered ready") {
		t.Errorf("a story begun elsewhere did not just enter ready:\n%s", p)
	}
	r.Begun = &Begun{By: "alex", At: "2026-10-01T07:40:00Z", Agent: "agent-S-0104", Threads: []string{"TH-0041", "TH-0042"}}
	p = mustPrompt(t, r)
	for _, want := range []string{"begun by alex, who moved it to in-progress at 2026-10-01T07:40:00Z; its narrative names agent-S-0104, on another host.", "Its threads TH-0041, TH-0042 have entries"} {
		if !strings.Contains(p, want) {
			t.Errorf("prompt lacks %q:\n%s", want, p)
		}
	}
	if p := mustPrompt(t, req(nil)); strings.Contains(p, "begun") {
		t.Errorf("a story that entered ready is not told it was begun elsewhere:\n%s", p)
	}
}

// S-0182, I-0050: an agent the operator started is told so, and what the
// start went past, so that it does not take the start for flai serve's own.
func TestAnAgentTheOperatorStartedIsToldWhatItWentPast(t *testing.T) {
	r := req(nil)
	r.Started = true
	if p := mustPrompt(t, r); !strings.Contains(p, "because the operator started it now, from the story's page or with flai serve agent start.") || strings.Contains(p, "entered ready") || strings.Contains(p, "past what") {
		t.Errorf("a start past nothing: %s", p)
	}
	hold := "held (overlap): touches flai/cmd, which holds flai/cmd/prime.go that S-0138 (in progress) touches; starts when S-0138 is accepted, cancelled, or sent back"
	r.Past = []string{hold, "the in-progress limit was full"}
	p := mustPrompt(t, r)
	for _, want := range []string{
		"because the operator started it now, from the story's page or with flai serve agent start, past what kept flai serve from starting it: " + hold + "; the in-progress limit was full.",
		"pull S-0104 as they asked",
		"do not narrow them only to clear the hold",
		"flai stream open S-0104",
	} {
		if !strings.Contains(p, want) {
			t.Errorf("prompt lacks %q:\n%s", want, p)
		}
	}
	if strings.Contains(p, "entered ready") {
		t.Errorf("an operator's start is not one for entering ready:\n%s", p)
	}
}

// S-0104: an agent that ended waiting for an answer is started again in the
// session it had, told what was answered.
func TestAnAnsweredAgentGoesOnInItsSession(t *testing.T) {
	a := &manifest.Agent{Harness: ClaudeCode, Model: "claude-haiku-4-5"}
	r := req(a)
	r.Session = "5f0c7d0e-1b2a-4c3d-8e9f-0a1b2c3d4e5f"
	st, _ := (claudeCode{}).Start(r, Host{})
	if after(st.Argv, "--session-id") != r.Session || slices.Contains(st.Argv, "--resume") {
		t.Fatalf("first start: %q", st.Argv)
	}
	r.Answered = "TH-0001"
	st, _ = (claudeCode{}).Start(r, Host{})
	if after(st.Argv, "--resume") != r.Session || slices.Contains(st.Argv, "--session-id") {
		t.Fatalf("resumed: %q", st.Argv)
	}
	if p := st.Argv[2]; !strings.Contains(p, "Your question TH-0001 on S-0104 has been answered.") || !strings.Contains(p, "wait_for_events") {
		t.Errorf("resume prompt: %s", p)
	}
	cmd, _ := (command{}).Start(r, Host{Program: "run-agent"})
	if !slices.Contains(cmd.Env, "FLAI_ANSWERED=TH-0001") {
		t.Errorf("command env: %q", cmd.Env)
	}
	// S-0335: one started again on a message is told to read the
	// conversation, not a thread.
	r.Answered = "MS-0002"
	st, _ = (claudeCode{}).Start(r, Host{})
	if p := st.Argv[2]; after(st.Argv, "--resume") != r.Session || !strings.Contains(p, "written to S-0104 on MS-0002") || !strings.Contains(p, "message_reply") || strings.Contains(p, "thread_get") {
		t.Errorf("resume prompt on a message: %s", p)
	}
}

// S-0394, ADR-0167: an agent whose story flai sent back from review goes on
// in its last session, told the thread and what failed; with no session to
// go on in, it is started in a new one and told to take the story up. The
// operator's command is told nothing new: its inbox lists the thread.
func TestASentBackAgentIsToldTheThread(t *testing.T) {
	r := req(&manifest.Agent{Harness: ClaudeCode})
	r.Session = "5f0c7d0e-1b2a-4c3d-8e9f-0a1b2c3d4e5f"
	r.SentBack = &SentBack{Thread: "TH-0009", What: "the required check ci failed on abc1234 of pull request #12", Resumed: true}
	st, err := (claudeCode{}).Start(r, Host{})
	if err != nil {
		t.Fatal(err)
	}
	if after(st.Argv, "--resume") != r.Session || slices.Contains(st.Argv, "--session-id") {
		t.Fatalf("resumed: %q", st.Argv)
	}
	p := st.Argv[2]
	for _, want := range []string{
		"flai sent S-0104 back from review to in-progress, on thread TH-0009: the required check ci failed on abc1234 of pull request #12.",
		"Read the thread with the flai MCP tool thread_get (flai thread show TH-0009 on the host); your inbox lists it, awaiting you.",
		"Fix the branch in S-0104's worktree, close out, and move S-0104 to review again; the move of S-0104 back to review resolves TH-0009 once its branch is at a new commit, refusing at the commit that failed, and flai serve pushes the fix.",
		"Do not hold the flai MCP tool wait_for_events for an answer", // the rules every story's agent has
	} {
		if !strings.Contains(p, want) {
			t.Errorf("resumed prompt lacks %q:\n%s", want, p)
		}
	}
	if strings.Contains(p, "has been answered") || strings.Contains(p, "flai stream open") {
		t.Errorf("resumed prompt says an answer came, or to take the story up:\n%s", p)
	}

	r.SentBack.Resumed = false
	st, err = (claudeCode{}).Start(r, Host{})
	if err != nil {
		t.Fatal(err)
	}
	if after(st.Argv, "--session-id") != r.Session || slices.Contains(st.Argv, "--resume") {
		t.Fatalf("a new session: %q", st.Argv)
	}
	p = st.Argv[2]
	for _, want := range []string{
		"started by flai serve on this host to work story S-0104",
		"because flai sent it back from review to in-progress, on thread TH-0009: the required check ci failed on abc1234 of pull request #12. This host has no session of its last agent to go on in.",
		"your first inbox lists it, awaiting you",
		"flai prime --story S-0104",
		"flai stream open S-0104",
	} {
		if !strings.Contains(p, want) {
			t.Errorf("new session's prompt lacks %q:\n%s", want, p)
		}
	}
	if strings.Contains(p, "entered ready") || strings.Contains(p, "with the flai MCP tool story_start with S-0104") {
		t.Errorf("a story sent back is not one that entered ready:\n%s", p)
	}
	cmd, err := (command{}).Start(r, Host{Program: "run-agent"})
	if err != nil {
		t.Fatal(err)
	}
	for _, kv := range cmd.Env {
		if strings.HasPrefix(kv, "FLAI_ANSWERED=") {
			t.Errorf("command env: %q", cmd.Env)
		}
	}
}

// S-0400, ADR-0176, ADR-0410 §2: an agent whose story the merge queue sent
// back is told that the move back to review resolves the thread once the
// branch is at a new commit, refusing at the one that failed, and the queue
// batches it again once enqueued, not that flai serve pushes the fix, in its
// last session and in a new one.
func TestAnAgentTheMergeQueueSentBackIsToldTheQueueBatchesItAgain(t *testing.T) {
	r := req(&manifest.Agent{Harness: ClaudeCode})
	r.Session = "5f0c7d0e-1b2a-4c3d-8e9f-0a1b2c3d4e5f"
	r.SentBack = &SentBack{Thread: "TH-0011", What: "merge queue batch 20261019-220000 fails with S-0104 at unit", Resumed: true, Queue: true}
	queue := "Fix the branch in S-0104's worktree, close out, and move S-0104 to review again; the move of S-0104 back to review resolves TH-0011 once its branch is at a new commit, refusing at the commit that failed, and the merge queue batches it again once it is enqueued."
	st, err := (claudeCode{}).Start(r, Host{})
	if err != nil {
		t.Fatal(err)
	}
	if after(st.Argv, "--resume") != r.Session {
		t.Fatalf("resumed: %q", st.Argv)
	}
	p := st.Argv[2]
	for _, want := range []string{
		"flai sent S-0104 back from review to in-progress, on thread TH-0011: merge queue batch 20261019-220000 fails with S-0104 at unit.",
		queue,
	} {
		if !strings.Contains(p, want) {
			t.Errorf("resumed prompt lacks %q:\n%s", want, p)
		}
	}
	if strings.Contains(p, "pushes the fix") {
		t.Errorf("resumed prompt says flai serve pushes the fix of a story the merge queue sent back:\n%s", p)
	}

	r.SentBack.Resumed = false
	st, err = (claudeCode{}).Start(r, Host{})
	if err != nil {
		t.Fatal(err)
	}
	if after(st.Argv, "--session-id") != r.Session {
		t.Fatalf("a new session: %q", st.Argv)
	}
	p = st.Argv[2]
	for _, want := range []string{
		"because flai sent it back from review to in-progress, on thread TH-0011: merge queue batch 20261019-220000 fails with S-0104 at unit. This host has no session of its last agent to go on in.",
		"Fix the branch there, close out, and move S-0104 to review again; the move of S-0104 back to review resolves TH-0011 once its branch is at a new commit, refusing at the commit that failed, and the merge queue batches it again once it is enqueued.",
	} {
		if !strings.Contains(p, want) {
			t.Errorf("new session's prompt lacks %q:\n%s", want, p)
		}
	}
	if strings.Contains(p, "pushes the fix") {
		t.Errorf("new session's prompt says flai serve pushes the fix of a story the merge queue sent back:\n%s", p)
	}
}

// ADR-0312 §4, ADR-0410 §2: an agent whose story a state's job sent back is
// told the state it was sent back from, that the move back to review
// resolves the thread, and that the job runs again once the story is back
// in the state, not that it is accepted again, in its last session and in a
// new one.
func TestAnAgentAStateJobSentBackIsToldTheState(t *testing.T) {
	r := req(&manifest.Agent{Harness: ClaudeCode})
	r.Session = "5f0c7d0e-1b2a-4c3d-8e9f-0a1b2c3d4e5f"
	r.SentBack = &SentBack{Thread: "TH-0013", What: "flai serve's job on entering integration found that suite smoke failed", Acceptance: true, State: "integration"}
	for _, resumed := range []bool{true, false} {
		r.SentBack.Resumed = resumed
		st, err := (claudeCode{}).Start(r, Host{})
		if err != nil {
			t.Fatal(err)
		}
		p := st.Argv[2]
		for _, want := range []string{"back from integration to in-progress", "the move of S-0104 back to review resolves TH-0013, and the state's job runs again once S-0104 is in integration again."} {
			if !strings.Contains(p, want) {
				t.Errorf("resumed %v: the prompt lacks %q:\n%s", resumed, want, p)
			}
		}
		for _, not := range []string{"accepted again", "back from review"} {
			if strings.Contains(p, not) {
				t.Errorf("resumed %v: the prompt says %q of a story a state job sent back:\n%s", resumed, not, p)
			}
		}
	}
}

// ADR-0432 §4: an agent whose story a job sent back with no thread is told
// the job, its reason, and its log, that there is no thread to read, and what
// follows the move back to review, in its last session and in a new one, and
// is sent to no thread.
func TestAnAgentSentBackWithNoThreadIsToldTheJobsRecord(t *testing.T) {
	r := req(&manifest.Agent{Harness: ClaudeCode})
	r.Session = "5f0c7d0e-1b2a-4c3d-8e9f-0a1b2c3d4e5f"
	for _, tc := range []struct{ state, from, again string }{
		{"", "back from review to in-progress", "it is accepted again after that move"},
		{"integration", "back from integration to in-progress", "the state's job runs again once S-0104 is in integration again"},
	} {
		for _, resumed := range []bool{true, false} {
			r.SentBack = &SentBack{Job: "S-0104-20261224T100000Z", Log: "/p/.flai-cache/S-0104.log", What: "its close-out stopped at web-lint", Acceptance: true, State: tc.state, Resumed: resumed}
			st, err := (claudeCode{}).Start(r, Host{})
			if err != nil {
				t.Fatal(err)
			}
			p := st.Argv[2]
			for _, want := range []string{tc.from, "flai serve's job S-0104-20261224T100000Z sent it back", "there is no thread to read", "its close-out stopped at web-lint. The job's whole output is in /p/.flai-cache/S-0104.log", "flai stream sync S-0104", "move S-0104 to review again; " + tc.again} {
				if !strings.Contains(p, want) {
					t.Errorf("state %q, resumed %v: the prompt lacks %q:\n%s", tc.state, resumed, want, p)
				}
			}
			if strings.Contains(p, "on thread") || strings.Contains(p, "flai thread show ") || strings.Contains(p, "%!") {
				t.Errorf("state %q, resumed %v: the prompt sends the agent to a thread there is none of:\n%s", tc.state, resumed, p)
			}
			if got := strings.Contains(p, "no session of its last agent"); got == resumed {
				t.Errorf("state %q, resumed %v: told there is no last session: %v", tc.state, resumed, got)
			}
		}
	}
}

// ADR-0189, ADR-0248: an agent whose story an acceptance sent back over a
// rebase it could not settle is told that the move back to review resolves
// the thread (ADR-0410 §2) and the story is accepted again, not
// that flai serve pushes the fix or the queue batches it, in its last
// session and in a new one.
func TestAnAgentAnAcceptanceSentBackIsToldItIsAcceptedAgain(t *testing.T) {
	r := req(&manifest.Agent{Harness: ClaudeCode})
	r.Session = "5f0c7d0e-1b2a-4c3d-8e9f-0a1b2c3d4e5f"
	r.SentBack = &SentBack{Thread: "TH-0012", What: "the acceptance of S-0104 found that story/S-0104 stopped rebasing onto main on conflicts in cli/x.go", Resumed: true, Acceptance: true}
	tail := "move S-0104 to review again; the move of S-0104 back to review resolves TH-0012, and it is accepted again."
	for _, resumed := range []bool{true, false} {
		r.SentBack.Resumed = resumed
		st, err := (claudeCode{}).Start(r, Host{})
		if err != nil {
			t.Fatal(err)
		}
		p := st.Argv[2]
		if !strings.Contains(p, tail) {
			t.Errorf("resumed %v: the prompt lacks %q:\n%s", resumed, tail, p)
		}
		for _, not := range []string{"pushes the fix", "merge queue", "at a new commit"} {
			if strings.Contains(p, not) {
				t.Errorf("resumed %v: the prompt says %q of a story an acceptance sent back:\n%s", resumed, not, p)
			}
		}
	}
}

// I-0397: an agent whose story the operator sent back by hand is told, in
// its last session and in a new one, who sent it back, that the thread holds
// why, to ask them on it when it must, and that the move back to review
// resolves the thread (ADR-0410 §2), with no words of an acceptance's, a
// queue's, or a pull request's send back.
func TestAnAgentSentBackByHandIsToldWhoSentItBack(t *testing.T) {
	r := req(&manifest.Agent{Harness: ClaudeCode})
	r.Session = "5f0c7d0e-1b2a-4c3d-8e9f-0a1b2c3d4e5f"
	r.SentBack = &SentBack{Thread: "TH-0012", ByHand: "alex"}
	for _, resumed := range []bool{true, false} {
		r.SentBack.Resumed = resumed
		st, err := (claudeCode{}).Start(r, Host{})
		if err != nil {
			t.Fatal(err)
		}
		p := st.Argv[2]
		for _, want := range []string{
			"alex sent", "back from review to in-progress by hand; thread TH-0012 holds why",
			"thread_get (flai thread show TH-0012 on the host)",
			"ask on TH-0012 with the flai MCP tool thread_reply",
			"move S-0104 to review again; the move of S-0104 back to review resolves TH-0012.",
		} {
			if !strings.Contains(p, want) {
				t.Errorf("resumed %v: the prompt lacks %q:\n%s", resumed, want, p)
			}
		}
		for _, not := range []string{"pushes the fix", "merge queue", "accepted again", "flai sent S-0104"} {
			if strings.Contains(p, not) {
				t.Errorf("resumed %v: the prompt says %q of a story sent back by hand:\n%s", resumed, not, p)
			}
		}
	}
}

// S-1061, ADR-0410 §2: an agent whose story flai sent back on the
// operator's reply on a thread is told, in its last session and in a new
// one, who replied on which thread in which state, to read the thread, to
// work what the reply asks, to reply there with what it changed and the
// commit, to resolve the thread, a planner's left to the orchestrator or
// the operator, and to move the story to review again, which refuses while
// the thread is open, and that the orchestrator checks the finding at the
// new head, with no words of another send back's.
func TestAnAgentSentBackOnTheOperatorsReplyIsToldTheThread(t *testing.T) {
	r := req(&manifest.Agent{Harness: ClaudeCode})
	r.Session = "5f0c7d0e-1b2a-4c3d-8e9f-0a1b2c3d4e5f"
	r.SentBack = &SentBack{Thread: "TH-0012", RepliedIn: "validating", Reply: "alex"}
	for _, resumed := range []bool{true, false} {
		r.SentBack.Resumed = resumed
		st, err := (claudeCode{}).Start(r, Host{})
		if err != nil {
			t.Fatal(err)
		}
		p := st.Argv[2]
		for _, want := range []string{
			"waited in validating, the operator alex replied on thread TH-0012 on it, and flai sent",
			"back to in-progress for that reply.",
			"thread_get (flai thread show TH-0012 on the host)",
			"Work what the reply asks in ",
			"ask the operator alex what it means, ask on TH-0012 with the flai MCP tool thread_reply.",
			"reply on TH-0012 with thread_reply, saying what you changed and the commit that holds it.",
			"Then resolve TH-0012 with the flai MCP tool thread_resolve (flai thread resolve TH-0012 --reason \"<reason>\" on the host), with a reason naming the fix and the commit.",
			"If a planner opened TH-0012, leave it to the orchestrator or the operator instead, and ask there when it holds the move.",
			"Then close out, and move S-0104 to review again: the move refuses while TH-0012 is open.",
			"Once S-0104 is back in review, the orchestrator checks the finding at its new head, and opens a new thread if it still stands.",
		} {
			if !strings.Contains(p, want) {
				t.Errorf("resumed %v: the prompt lacks %q:\n%s", resumed, want, p)
			}
		}
		for _, not := range []string{"pushes the fix", "merge queue", "accepted again", "to in-progress by hand", "flai serve resolves TH-0012", "flai serve does not resolve TH-0012", "leave TH-0012 to the operator"} {
			if strings.Contains(p, not) {
				t.Errorf("resumed %v: the prompt says %q of a story sent back on the operator's reply:\n%s", resumed, not, p)
			}
		}
	}
	r.SentBack = &SentBack{Thread: "TH-0012", RepliedIn: "review"}
	if got := r.SentBack.Replier(); got != "the operator" {
		t.Errorf("with no name, the replier is %q; want the operator", got)
	}
}

// ADR-0410 §2: an agent sent back on the operator's reply on a thread the
// operator opened is told to reply with the fix and the commit and to leave
// the thread to them, since it holds the move to review until they resolve
// it; it is not told to resolve it.
func TestAnAgentSentBackOnTheOperatorsOwnThreadLeavesItToThem(t *testing.T) {
	r := req(&manifest.Agent{Harness: ClaudeCode})
	r.Session = "5f0c7d0e-1b2a-4c3d-8e9f-0a1b2c3d4e5f"
	r.SentBack = &SentBack{Thread: "TH-0012", RepliedIn: "review", Reply: "alex", Theirs: true}
	for _, resumed := range []bool{true, false} {
		r.SentBack.Resumed = resumed
		st, err := (claudeCode{}).Start(r, Host{})
		if err != nil {
			t.Fatal(err)
		}
		p := st.Argv[2]
		for _, want := range []string{
			"reply on TH-0012 with thread_reply, saying what you changed and the commit that holds it.",
			"TH-0012 is the thread of the operator alex, so leave it to them to resolve: do not resolve it yourself.",
			"The move of S-0104 to review refuses while TH-0012 is open, and flai serve shows S-0104 as awaiting the operator on it until they do.",
			"Once they have resolved it, move S-0104 to review again.",
		} {
			if !strings.Contains(p, want) {
				t.Errorf("resumed %v: the prompt lacks %q:\n%s", resumed, want, p)
			}
		}
		if strings.Contains(p, "Then resolve TH-0012") {
			t.Errorf("resumed %v: the prompt tells the agent to resolve the operator's own thread:\n%s", resumed, p)
		}
	}
}

// S-1136 criterion 3, ADR-0433 §5: an agent started on a decision of the
// delegate's, its story sent back on it or in progress, is told, in its last
// session and in a new one, that the delegate decided which thread in place of
// the operator and that the decision stands as the operator's answer, and is
// never given the operator's reply; on a thread the operator opened it is told
// to leave it to the operator.
func TestAnAgentStartedOnADecisionIsToldTheDelegateDecided(t *testing.T) {
	r := req(&manifest.Agent{Harness: ClaudeCode})
	r.Session = "5f0c7d0e-1b2a-4c3d-8e9f-0a1b2c3d4e5f"
	const stands = "Its decision stands as the operator's answer does, so go on as on that. "
	for _, c := range []struct {
		name         string
		b            SentBack
		resumed, new []string
		both         []string
	}{
		{"sent back", SentBack{RepliedIn: "review"},
			[]string{"While S-0104 waited in review, the delegate decided thread TH-0012 on it, in place of the operator, and flai sent S-0104 back to in-progress for that decision."},
			[]string{"because, while it waited in review, the delegate decided thread TH-0012 on it, in place of the operator, and flai sent it back to in-progress for that decision."},
			[]string{stands + "Work what the decision asks in ", "Then resolve TH-0012 with"}},
		{"sent back on the operator's own thread", SentBack{RepliedIn: "review", Theirs: true}, nil, nil,
			[]string{stands + "Work what the decision asks in ", "TH-0012 is the thread of the operator, so leave it to them to resolve"}},
		{"in progress", SentBack{Replied: true},
			[]string{"The delegate decided thread TH-0012 on S-0104, in place of the operator, and your last run ended without having read the decision. flai did not send S-0104 back"},
			[]string{"because the delegate decided thread TH-0012 on it, in place of the operator, and its last agent ended without having read the decision."},
			[]string{stands + "Do what the decision asks in ", "Then go on working S-0104 to review as before."}},
	} {
		for _, resumed := range []bool{true, false} {
			b := c.b
			b.Thread, b.Reply, b.Decided, b.Resumed = "TH-0012", "delegate", true, resumed
			r.SentBack = &b
			p := mustPrompt(t, r)
			want := append(slices.Clone(c.both), c.new...)
			if resumed {
				want = append(slices.Clone(c.both), c.resumed...)
			}
			for _, w := range want {
				if !strings.Contains(p, w) {
					t.Errorf("%s, resumed %v: the prompt lacks %q:\n%s", c.name, resumed, w, p)
				}
			}
			for _, not := range []string{"replied on thread", "the operator delegate", "what the reply asks"} {
				if strings.Contains(p, not) {
					t.Errorf("%s, resumed %v: the prompt says %q of a decision:\n%s", c.name, resumed, not, p)
				}
			}
		}
	}
}

// S-1136 criterion 3: an agent started again on the delegate's decision of the
// question it ended on is told that the delegate decided it, in place of the
// operator, and to go on as on the operator's answer, and, on an instance of a
// formula, how it goes on with the step that failed.
func TestAnAgentWhoseQuestionTheDelegateDecidedIsToldSo(t *testing.T) {
	r := req(&manifest.Agent{Harness: ClaudeCode})
	r.Session, r.Answered, r.Formula = "5f0c7d0e-1b2a-4c3d-8e9f-0a1b2c3d4e5f", "TH-0012", "upgrade"
	r.SentBack = &SentBack{Thread: "TH-0012", Replied: true, Reply: "delegate", Decided: true, Resumed: true}
	p := mustPrompt(t, r)
	if want := "The delegate has decided your question TH-0012 on S-0104, in place of the operator. Its decision stands as the operator's answer does, so go on as on that. Read the decision with the flai MCP tool thread_get (or flai thread show TH-0012), then go on working S-0104 to review as before." + answeredStep(r) + "\n\n"; !strings.HasPrefix(p, want) || answeredStep(r) == "" {
		t.Errorf("the prompt does not begin with %q:\n%s", want, p)
	}
}

// ADR-0410 §4: an agent whose story an acceptance or a state job sent back
// in a repeat of an earlier send back is told, in its last session and in a
// new one, to leave the thread to the operator and to move the story to
// review once they have resolved it, and not that the move resolves it; one
// sent back the first time is told that the move resolves it.
func TestARepeatedSendBackLeavesTheThreadToTheOperator(t *testing.T) {
	r := req(&manifest.Agent{Harness: ClaudeCode})
	r.Session = "5f0c7d0e-1b2a-4c3d-8e9f-0a1b2c3d4e5f"
	for _, b := range []SentBack{
		{Thread: "TH-0012", What: "the rebase stopped", Acceptance: true, Repeat: true},
		{Thread: "TH-0012", What: "the rebase stopped", Acceptance: true, State: "validate", Repeat: true},
	} {
		for _, resumed := range []bool{true, false} {
			b.Resumed = resumed
			r.SentBack = &b
			st, err := (claudeCode{}).Start(r, Host{})
			if err != nil {
				t.Fatal(err)
			}
			p := st.Argv[2]
			want := "the move of S-0104 back to review does not resolve TH-0012, which awaits the operator: that move refuses while TH-0012 is open, so leave TH-0012 to the operator and make the move once they have resolved it"
			if !strings.Contains(p, want) {
				t.Errorf("state %q, resumed %v: the prompt lacks %q:\n%s", b.State, resumed, want, p)
			}
			for _, not := range []string{"back to review resolves TH-0012", "accepted again", "the state's job runs again"} {
				if strings.Contains(p, not) {
					t.Errorf("state %q, resumed %v: the prompt says %q of a repeated send back:\n%s", b.State, resumed, not, p)
				}
			}
		}
	}
	r.SentBack = &SentBack{Thread: "TH-0012", What: "the rebase stopped", Acceptance: true}
	st, err := (claudeCode{}).Start(r, Host{})
	if err != nil {
		t.Fatal(err)
	}
	if p := st.Argv[2]; !strings.Contains(p, "the move of S-0104 back to review resolves TH-0012, and it is accepted again") || strings.Contains(p, "leave TH-0012 to the operator") {
		t.Errorf("a first send back's prompt does not say the move resolves its thread:\n%s", p)
	}
}

// S-1063, ADR-0407 § 3: an agent whose story in progress gained a reply on
// a thread on it that its last run had not read is told, in its last session and
// in a new one, who replied on which thread, that flai did not send the
// story back, to read the thread, to do what the reply asks, answering on the
// thread where it asks something, and to go on working the story to review,
// with no words of an answered question or of a send back; a new session is
// told to take the story up. With no name, the reply is someone's.
func TestAnAgentStartedOnAReplyIsToldTheThreadAndWhoReplied(t *testing.T) {
	r := req(&manifest.Agent{Harness: ClaudeCode})
	r.Session = "5f0c7d0e-1b2a-4c3d-8e9f-0a1b2c3d4e5f"
	r.SentBack = &SentBack{Thread: "TH-0012", Replied: true, Reply: "orchestrator"}
	for _, resumed := range []bool{true, false} {
		r.SentBack.Resumed = resumed
		st, err := (claudeCode{}).Start(r, Host{})
		if err != nil {
			t.Fatal(err)
		}
		p := st.Argv[2]
		want := []string{
			"thread_get (flai thread show TH-0012 on the host)",
			"Where it asks you something, or you need to ask orchestrator what it means, reply on TH-0012 with the flai MCP tool thread_reply. Then go on working S-0104 to review as before.",
		}
		if resumed {
			want = append(want,
				"orchestrator replied on thread TH-0012 on S-0104, and your last run ended without having read the reply. flai did not send S-0104 back: it is in progress.",
				"your inbox lists it, awaiting you, with any other thread that awaits you.",
				"Do what the reply asks in S-0104's worktree.")
		} else {
			want = append(want,
				"because orchestrator replied on thread TH-0012 on it, and its last agent ended without having read the reply. This host has no session of its last agent to go on in.",
				"read the narrative's Current state and Next steps, reconcile them with git status in the worktree",
				"your first inbox lists it, awaiting you, with any other thread that awaits you.",
				"Do what the reply asks in the worktree.",
				"flai prime --story S-0104")
		}
		for _, w := range want {
			if !strings.Contains(p, w) {
				t.Errorf("resumed %v: the prompt lacks %q:\n%s", resumed, w, p)
			}
		}
		for _, not := range []string{"Your question", "flai sent S-0104 back", "sent it back", "pushes the fix", "merge queue", "accepted again", "to in-progress by hand"} {
			if strings.Contains(p, not) {
				t.Errorf("resumed %v: the prompt says %q of a story started on a reply:\n%s", resumed, not, p)
			}
		}
	}
	r.SentBack = &SentBack{Thread: "TH-0012", Replied: true, Resumed: true}
	if p := mustPrompt(t, r); !strings.HasPrefix(p, "someone replied on thread TH-0012 on S-0104") {
		t.Errorf("with no name, the prompt begins:\n%s", p)
	}
}

// I-0357, ADR-0292 §1, §3: an agent whose story its kluster namespace sent
// back is told, in its last session and in a new one, that it may ask for its
// own deploy before review and wait for the story's kluster event, that a
// passing deploy and checks at the head resolve the thread, and that the
// review deploys again only what has not passed at the head, not that flai
// serve always deploys it again.
func TestAnAgentItsKlusterSentBackIsToldItMayDeployBeforeReview(t *testing.T) {
	r := req(&manifest.Agent{Harness: ClaudeCode})
	r.Session = "5f0c7d0e-1b2a-4c3d-8e9f-0a1b2c3d4e5f"
	r.SentBack = &SentBack{Thread: "TH-0013", What: "flai serve's kluster deploy of S-0104 failed at the deploy step, at commit abc1234", Kluster: true}
	for _, resumed := range []bool{true, false} {
		r.SentBack.Resumed = resumed
		st, err := (claudeCode{}).Start(r, Host{})
		if err != nil {
			t.Fatal(err)
		}
		p := st.Argv[2]
		for _, want := range []string{
			"move S-0104 to review again; before that move, you may ask flai serve to deploy S-0104 at its committed head with the flai MCP tool kluster_deploy (flai kluster deploy S-0104 --job on the host), which runs its checks once the deploy passes while the checks host action is on,",
			"hold wait_for_events for S-0104's kluster event",
			"a deploy and its checks that pass at the head resolve TH-0013, and so does the move of S-0104 back to review, at a new commit or the same one.",
			"flai serve deploys S-0104 again in place only when its deploy, and its checks while the checks host action is on, have not passed at its head, and opens a new thread if they fail.",
			"say so on TH-0013 rather than change the branch for it.",
		} {
			if !strings.Contains(p, want) {
				t.Errorf("resumed %v: the prompt lacks %q:\n%s", resumed, want, p)
			}
		}
		for _, not := range []string{"pushes the fix", "merge queue", "deploys S-0104 again in place once it is back in review"} {
			if strings.Contains(p, not) {
				t.Errorf("resumed %v: the prompt says %q of a story its kluster sent back:\n%s", resumed, not, p)
			}
		}
	}
}

// S-0140: an agent started to commit a story's worktree is told to do that
// and nothing else; the operator's command is told the worktree.
func TestAnAgentStartedToCommitIsToldToDoOnlyThat(t *testing.T) {
	r := req(nil)
	r.Commit = "/repo/.flai-cache/worktrees/S-0104"
	p := mustPrompt(t, r)
	for _, want := range []string{"agent-S-0104", "work left uncommitted in story S-0104's worktree, /repo/.flai-cache/worktrees/S-0104", "Do only this", "on story/S-0104", "Do not move S-0104", "flai stream log S-0104", "thread_open on S-0104"} {
		if !strings.Contains(p, want) {
			t.Errorf("commit prompt lacks %q:\n%s", want, p)
		}
	}
	if strings.Contains(p, "flai move S-0104 review") {
		t.Errorf("a commit run is not told to work the story to review:\n%s", p)
	}
	st, err := command{}.Start(r, Host{Program: "run"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(strings.Join(st.Env, "\n"), "FLAI_COMMIT=/repo/.flai-cache/worktrees/S-0104") {
		t.Errorf("env: %v", st.Env)
	}
}

// S-0272: a story's agent, started, answered, or committing, asks on a
// thread, writes the narrative's state, and ends rather than holding
// wait_for_events for the answer, and ends when wait_for_events answers end;
// flai serve starts it again on the answer. The planner, the analyzer, and
// the curator, whom flai serve does not start again, still hold. The
// orchestrator holds neither: it ends when its reasons are done (ADR-0209).
func TestAStorysAgentEndsOnAnOpenQuestion(t *testing.T) {
	ends := []string{
		"write the narrative's Current state and Next steps with flai stream state, saying what you asked",
		"and end: flai serve starts you again in this session when the thread is answered, and your first inbox holds the answer",
		"Do not hold the flai MCP tool wait_for_events for an answer; when it answers end: true",
	}
	answered := req(nil)
	answered.Answered = "TH-0001"
	commit := req(nil)
	commit.Commit = "/repo/.flai-cache/worktrees/S-0104"
	for name, r := range map[string]Request{"story": req(nil), "answered": answered, "commit": commit} {
		p := mustPrompt(t, r)
		for _, want := range ends {
			if !strings.Contains(p, want) {
				t.Errorf("the %s run's prompt lacks %q:\n%s", name, want, p)
			}
		}
		if strings.Contains(p, "until the thread has an answer") || strings.Contains(p, "If you end while the question is open") {
			t.Errorf("the %s run's prompt still holds wait_for_events for an answer:\n%s", name, p)
		}
	}
	p := mustPrompt(t, req(nil))
	for _, want := range []string{
		"ask with the flai MCP tool thread_open on S-0104, and go on with the work of S-0104 that does not wait on the answer. When nothing is left but the answer, write the narrative's Current state and Next steps with flai stream state, saying what you asked and what you will do with each answer, and end",
		"when it answers end: true, do as its why says: write the narrative's Current state and Next steps with flai stream state, and end.",
		// S-0285: still never ends nor waits on wait_for_events while a sub-agent runs
		"Never end your turn while a sub-agent runs in the background",
		"Never wait for a sub-agent with the flai MCP tool wait_for_events either",
	} {
		if !strings.Contains(p, want) {
			t.Errorf("the story run's prompt lacks %q:\n%s", want, p)
		}
	}
	if p := mustPrompt(t, commit); !strings.Contains(p, "ask with the flai MCP tool thread_open on S-0104, and commit what does not wait on the answer. Then write the narrative's Current state and Next steps with flai stream state, saying what you asked and what is left to commit, and end") {
		t.Errorf("the commit run's prompt:\n%s", p)
	}
	for name, c := range map[string]struct {
		r    Request
		hold string
	}{
		"planner":      {planReq("E-0016", nil), "and hold the flai MCP tool wait_for_events, again each time it returns, until the thread is answered; then go on"},
		"analyzer":     {analyzeReq("risk", nil), "and hold the flai MCP tool wait_for_events, again each time it returns, until the thread is answered; then go on"},
		"curator":      {curateReq("", nil), "and hold the flai MCP tool wait_for_events, again each time it returns, until the thread is answered; then go on"},
		"orchestrator": {orchestrateReq(nil), "log each action, then end: flai serve starts you again when there is more"},
	} {
		p := mustPrompt(t, c.r)
		if !strings.Contains(p, c.hold) {
			t.Errorf("the %s's prompt lacks %q:\n%s", name, c.hold, p)
		}
		for _, w := range ends {
			if strings.Contains(p, w) {
				t.Errorf("the %s's prompt says %q, a story agent's rule:\n%s", name, w, p)
			}
		}
	}
}

// S-0175, ADR-0059: the claude-code prompt says when to delegate, what to
// give a sub-agent, and to verify before review; the operator's command gets
// no prompt, and an answered or commit run is not told again.
func TestThePromptHandsNoisyWorkToSubAgents(t *testing.T) {
	want := []string{"hand noisy work to sub-agents with the Agent tool", "to the explorer", "to the verifier", "the worktree's path, S-0104 and the task's ID, the question", "a summary with paths and lines, not raw output", "a question it returns for the designer is yours to ask with thread_open", "Before you move S-0104 to review, commit everything, run flai stream sync S-0104 again and resolve what it lists, then ask flai serve for the close-out with the flai MCP tool verify", "the review of S-0104's diff against each acceptance criterion and the conventions to the verifier"}
	r := req(&manifest.Agent{Harness: ClaudeCode})
	st, err := (claudeCode{}).Start(r, Host{})
	if err != nil {
		t.Fatal(err)
	}
	restarted := r
	restarted.Restart = "ended (exit 1)"
	for _, p := range []string{st.Argv[2], mustPrompt(t, restarted)} {
		for _, w := range want {
			if !strings.Contains(p, w) {
				t.Errorf("prompt lacks %q:\n%s", w, p)
			}
		}
	}
	answered, commit := r, r
	answered.Answered, commit.Commit = "TH-0001", "/w"
	for _, p := range []string{mustPrompt(t, answered), mustPrompt(t, commit)} {
		if strings.Contains(p, "sub-agents") {
			t.Errorf("told again:\n%s", p)
		}
	}
	cmd, err := (command{}).Start(r, Host{Program: "run-agent", Args: []string{"{story}"}})
	if err != nil {
		t.Fatal(err)
	}
	if all := strings.Join(append(cmd.Argv, cmd.Env...), "\n"); strings.Contains(all, "sub-agent") || strings.Contains(all, "explorer") {
		t.Errorf("the operator's command is told about sub-agents: %s", all)
	}
}

// S-0195, ADR-0067: publishing is the operator's, so no prompt, however the
// agent was started, tells it to push accepted work.
func TestThePromptNeverTellsTheAgentToPush(t *testing.T) {
	r := req(&manifest.Agent{Harness: ClaudeCode})
	restarted, answered, commit, begun, started := r, r, r, r, r
	restarted.Restart = "ended (exit 1)"
	answered.Answered = "TH-0001"
	commit.Commit = "/w"
	begun.Begun = &Begun{By: "alex", At: "2026-10-01T07:40:00Z", Agent: "agent-S-0104", Threads: []string{"TH-0041"}}
	started.Started, started.Past = true, []string{"the in-progress limit was full"}
	for _, x := range []Request{r, restarted, answered, commit, begun, started} {
		p := mustPrompt(t, x)
		for _, never := range []string{"flai push", "git push", "unpushed", "push --pending", "publish"} {
			if strings.Contains(p, never) {
				t.Errorf("prompt says %q:\n%s", never, p)
			}
		}
	}
}

// S-0198: an agent working its story, fresh or answered, records issues for
// it and leaves to the operator, at acceptance, which become stories; one
// started only to commit is not told. S-0275: it records them, and its ADRs,
// with --commit in one call.
func TestThePromptSaysTheOperatorTurnsIssuesIntoStories(t *testing.T) {
	r := req(&manifest.Agent{Harness: ClaudeCode})
	answered, commit := r, r
	answered.Answered = "TH-0001"
	commit.Commit = "/w"
	for _, x := range []Request{r, answered} {
		p := mustPrompt(t, x)
		for _, w := range []string{
			"flai issue new --commit, or flai issue bump --commit when the issue exists, run in the worktree (or the flai MCP tools issue_new and issue_bump with commit): each instance names " + r.Story,
			// S-0275: the one call commits the issue on the story's branch and widens its touches, and records an ADR the same way
			"the one call commits the issue on " + r.Story + "'s branch and adds it to " + r.Story + "'s touches, so follow it with no git add, git commit, or flai touches",
			"Record an ADR the same way, with flai adr new --commit (or the flai MCP tool adr_new with commit)",
			"Make no story for them yourself: " + r.Story + "'s review page lists them, checked, so the operator chooses at acceptance which become backlog stories",
			"flai issue story or the flai MCP tool issue_story only when the operator asks, or when flai check warns issues.no-story",
		} {
			if !strings.Contains(p, w) {
				t.Errorf("prompt lacks %q:\n%s", w, p)
			}
		}
	}
	if strings.Contains(mustPrompt(t, commit), "flai issue") {
		t.Errorf("the commit prompt mentions issues:\n%s", mustPrompt(t, commit))
	}
}

// S-0189, S-0270: the story's agent runs only the tests for what it changed
// while it works, and before review runs the close-out, which runs flai
// verify, itself, fixing what it finds and running it again; the verifier is
// kept for the review of the diff against each criterion and the
// conventions, which runs no suite and leaves the close-out's result out,
// before every move to review (ADR-0405, ADR-0416 §3).
func TestThePromptRunsTheCloseOutItselfAndKeepsTheVerifierForTheReview(t *testing.T) {
	p := mustPrompt(t, req(&manifest.Agent{Harness: ClaudeCode}))
	for _, w := range []string{
		"run only the tests for what you changed",
		"Leave the whole suite, the whole lint, and flai check to the close-out before review",
		"the job runs the project's close-out script in the worktree, which runs flai verify S-0104 --record-issues and then commits",
		"or flai verify S-0104 where it has none",
		"fix all that both found yourself, never through a sub-agent, in one commit",
		"Never hand the close-out to a sub-agent.",
		"The passing run, the job's or yours, is the story's run before review: do not repeat it, and read it again with flai verify S-0104 --last",
		"Tell it the run has not ended, so to leave its result out and run no suite",
		"the review of S-0104's diff against each acceptance criterion and the conventions to the verifier",
	} {
		if !strings.Contains(p, w) {
			t.Errorf("prompt lacks %q:\n%s", w, p)
		}
	}
	for _, old := range []string{
		"Leave the whole suite, the whole lint, and flai check to the verifier",
		"have one fresh verifier run the whole suite",
		"have one more fresh verifier run the same and confirm the fixes",
		"A verifier's passing run",
		"runs of the whole suite, the whole lint, and flai check, and long logs, to the verifier",
	} {
		if strings.Contains(p, old) {
			t.Errorf("prompt still hands the run before review to the verifier (%q):\n%s", old, p)
		}
	}
}

// storyStarts are the starts of a story's agent whose prompt holds the whole
// of the work, the delegation included, each a change to req's request.
var storyStarts = map[string]func(*Request){
	"new":       func(*Request) {},
	"restarted": func(r *Request) { r.Restart = "ended (exit 1)" },
	"auto":      func(r *Request) { r.Restart, r.AutoRestart = "ended (exit 1)", "1 of 2" },
	"sent back": func(r *Request) { r.SentBack = &SentBack{Thread: "TH-0002", What: "a check failed"} },
	"replied":   func(r *Request) { r.SentBack = &SentBack{Thread: "TH-0002", Replied: true, Reply: "alex"} },
	"begun":     func(r *Request) { r.Begun = &Begun{By: "alex", At: "2026-10-01T07:40:00Z", Agent: "agent-S-0104"} },
	"started":   func(r *Request) { r.Started, r.Past = true, []string{"the in-progress limit was full"} },
}

// inOrder reports each of want that p lacks after the one before it.
func inOrder(t *testing.T, name, p string, want []string) {
	t.Helper()
	at := 0
	for _, w := range want {
		i := strings.Index(p[at:], w)
		if i < 0 {
			t.Errorf("%s: prompt lacks %q after what comes before it:\n%s", name, w, p)
			continue
		}
		at += i + len(w)
	}
}

// staleReview are the words of the order before ADR-0416: a first review of
// the head the close-out passed at, and a whole review after every fix.
var staleReview = []string{"at the head the close-out passed at", "tell it the run passed", "again at the new head", "ask for the close-out again, and check again"}

// S-1090, ADR-0416, ADR-0405 §2, §3: the prompt of every story agent, on the
// host and in a container, reads in the order the agent works: it asks for the
// close-out, launches one fresh verifier on the diff at the commit it asked
// at, waits for verified, editing nothing until then, unticks what is unmet,
// fixes what both found in one commit, closes out again with a review of the
// fix beside it, bounded, and moves once a close-out has passed at the head
// and the reviews cover it.
func TestEveryStoryAgentsPromptAsksForTheVerifiersReviewBeforeReview(t *testing.T) {
	const handed = "the review of S-0104's diff against each acceptance criterion and the conventions to the verifier"
	for name, set := range storyStarts {
		for where, inner := range map[string]string{"host": "", "container": ClaudeCode} {
			r := req(&manifest.Agent{Harness: ClaudeCode})
			set(&r)
			r.Inner = inner
			commit := "in one commit, or ask the operator to waive an unmet criterion,"
			if inner != "" {
				commit = "in one commit, made by calling task_done again, or ask the operator to waive an unmet criterion,"
			}
			p := mustPrompt(t, r)
			inOrder(t, name+", "+where, p, []string{
				handed,
				"then ask flai serve for the close-out with the flai MCP tool verify",
				"Then, every time, whatever the diff's size, launch one fresh verifier in the foreground (run_in_background false) while the close-out runs.",
				"Give it the commit you asked at (git rev-parse HEAD, read just before you ask), the diff main...<commit> at it, and each acceptance criterion.",
				"Tell it the run has not ended, so to leave its result out and run no suite, and to read a file with git show <commit>:<path>",
				"Ask it to name for each criterion the files that meet it or what is missing, and to check the diff against the conventions.",
				"Edit nothing in the worktree until the close-out has ended",
				"Once the review is back, wait for the close-out, which flai guard lets you do then: one that ended meanwhile is reported at that look.",
				"hold the flai MCP tool wait_for_events, again each time it returns, until it reports verified for S-0104",
				"Untick each criterion the review finds unmet with the flai MCP tool criteria_tick and its untick (flai criteria untick S-0104 <n> on the host), which drops its evidence.",
				"When the review or the close-out found something, fix all that both found yourself, never through a sub-agent, " + commit,
				"then ask for the close-out again, and while it runs have a fresh verifier review the fix: the fix's diff from the reviewed commit to the new one (git range-diff main <reviewed> <new> shows which commits are the fix's when a sync rebased the branch in between)",
				"each criterion found unmet, each other finding, the close-out's among them, and each criterion found met whose named files the fix changed.",
				"That review answers for each whether it is now met or settled, naming the files, and names anything the fix broke, which is fixed and reviewed in the same way.",
				"The whole diff is reviewed again only when the fix changed a file that no finding named or asked for, the files flai writes itself aside.",
				"When a close-out stops with nothing to fix in the branch, such as on a test that fails at random, ask for it again with no new review.",
				"Only when verify says flai serve is not running, run the close-out yourself",
				"Launch the verifier and that command in one message where the harness runs them at once, else one after the other",
				"Before the move to review, a close-out has passed at the branch's head, a review has found every criterion met or the operator has waived it, and the reviews together cover the branch's own change at that head: compare them with git range-diff main <last reviewed commit> HEAD, and have any difference reviewed as a fix is, save in main's lines around a change and in the files flai writes itself.",
				"Tick each criterion again with the files its review named as the evidence.",
				"Where the harness gives you no sub-agents, review the diff, and each fix, yourself while the close-out runs, in the same order.",
			})
			for _, old := range staleReview {
				if strings.Contains(p, old) {
					t.Errorf("%s, %s: prompt still says %q:\n%s", name, where, old, p)
				}
			}
		}
	}
}

// S-1090: a session resumed on an answer, a message, or a sent-back story
// keeps its first prompt, so it is told the review's order no second time.
func TestAResumedAgentIsNotToldTheReviewAgain(t *testing.T) {
	for name, set := range map[string]func(*Request){
		"answered":   func(r *Request) { r.Answered = "TH-0001" },
		"written to": func(r *Request) { r.Answered = "MS-0001" },
		"resumed":    func(r *Request) { r.SentBack = &SentBack{Thread: "TH-0002", What: "a check failed", Resumed: true} },
	} {
		for _, inner := range []string{"", ClaudeCode} {
			r := req(&manifest.Agent{Harness: ClaudeCode})
			set(&r)
			r.Inner = inner
			p := mustPrompt(t, r)
			for _, never := range []string{"fresh verifier", "main...<commit>", "range-diff", "Edit nothing in the worktree"} {
				if strings.Contains(p, never) {
					t.Errorf("%s, inner %q: told the review again (%q):\n%s", name, inner, never, p)
				}
			}
		}
	}
}

// S-1069, ADR-0405: no sentence of any prompt still makes the verifier's
// review depend on the size of the diff, on the host or in a container, with
// or without a verifier, for a story or a formula's instance.
func TestNoPromptMakesTheReviewDependOnTheDiffsSize(t *testing.T) {
	variants := map[string]func(*Request){
		"answered":     func(r *Request) { r.Answered = "TH-0001" },
		"written to":   func(r *Request) { r.Answered = "MS-0001" },
		"resumed":      func(r *Request) { r.SentBack = &SentBack{Thread: "TH-0002", What: "a check failed", Resumed: true} },
		"instance":     func(r *Request) { r.Formula = "release" },
		"verifier off": func(r *Request) { r.DisabledRoles = []string{manifest.RoleVerify} },
	}
	for name, set := range storyStarts {
		variants[name] = set
	}
	for name, set := range variants {
		for _, inner := range []string{"", ClaudeCode} {
			r := req(&manifest.Agent{Harness: ClaudeCode})
			set(&r)
			r.Inner = inner
			p := mustPrompt(t, r)
			for _, old := range []string{"too large", "large diff", "only when the diff", "when the review pays"} {
				if strings.Contains(p, old) {
					t.Errorf("%s, inner %q: prompt still says %q:\n%s", name, inner, old, p)
				}
			}
		}
	}
}

// S-1069, S-1090, ADR-0405 §7, ADR-0416 §9: an agent whose project turned its
// verifier off (agent.roles.verify.enabled false) is told to review the diff
// itself while the close-out runs, and each fix after it, in the same order,
// on every start, on the host and in a container, and is handed no verifier;
// one whose explorer alone is off still asks the verifier.
func TestAnAgentWithNoVerifierChecksEachCriterionItself(t *testing.T) {
	for name, set := range storyStarts {
		for _, inner := range []string{"", ClaudeCode} {
			r := req(&manifest.Agent{Harness: ClaudeCode})
			set(&r)
			r.Inner = inner
			r.DisabledRoles = []string{manifest.RoleVerify}
			at := fmt.Sprintf("verifier off, %s, inner %q", name, inner)
			p := mustPrompt(t, r)
			inOrder(t, at, p, []string{
				"hand noisy work to sub-agents with the Agent tool: code, document, and log search across many files to the explorer. A sub-agent",
				"then ask flai serve for the close-out with the flai MCP tool verify",
				"Then, every time, whatever the diff's size, review the diff yourself while the close-out runs, since the project has turned its verifier off.",
				"Check the diff main...<commit>, at the commit you asked at (git rev-parse HEAD, read just before you ask), against each acceptance criterion and the conventions",
				"name for each criterion the files that meet it or what is missing.",
				"Edit nothing in the worktree until the close-out has ended",
				"Once your review is done, wait for the close-out",
				"until it reports verified for S-0104",
				"Untick each criterion the review finds unmet",
				"fix all that both found yourself, never through a sub-agent, in one commit",
				"then ask for the close-out again, and while it runs review the fix yourself: the fix's diff from the reviewed commit to the new one (git range-diff main <reviewed> <new> shows which commits are the fix's when a sync rebased the branch in between)",
				"each criterion found unmet, each other finding, the close-out's among them, and each criterion found met whose named files the fix changed.",
				"names anything the fix broke, which is fixed and reviewed in the same way.",
				"The whole diff is reviewed again only when the fix changed a file that no finding named or asked for, the files flai writes itself aside.",
				"ask for it again with no new review.",
				"Run that command and review the diff one after the other",
				"Before the move to review, a close-out has passed at the branch's head, a review has found every criterion met or the operator has waived it, and the reviews together cover the branch's own change at that head: compare them with git range-diff main <last reviewed commit> HEAD, and have any difference reviewed as a fix is, save in main's lines around a change and in the files flai writes itself.",
				"Tick each criterion again with the files its review named as the evidence.",
			})
			for _, never := range append([]string{"fresh verifier", "to the verifier", "the verifier and that command", "gives you no sub-agents"}, staleReview...) {
				if strings.Contains(p, never) {
					t.Errorf("%s: the prompt with no verifier says %q:\n%s", at, never, p)
				}
			}
			r.DisabledRoles = []string{manifest.RoleExplore}
			if p := mustPrompt(t, r); !strings.Contains(p, "launch one fresh verifier in the foreground") {
				t.Errorf("%s, inner %q: an agent with its explorer off is not asked for the verifier's review:\n%s", name, inner, p)
			}
		}
	}
}

// S-1069, ADR-0405 §6: the agent of a formula's instance, whose steps are
// flai commands, scripts, or roles and which has no diff, is not asked for the
// verifier's review, on the host or in a container, and closes out alone.
func TestAFormulasInstanceIsNotAskedForTheReview(t *testing.T) {
	for _, inner := range []string{"", ClaudeCode} {
		r := req(&manifest.Agent{Harness: ClaudeCode})
		r.Inner = inner
		r.Formula = "release"
		p := mustPrompt(t, r)
		if w := "S-0104 is a formula's instance, so it needs no verifier's review before the move to review: its steps are flai commands, scripts, or roles, and it has no diff to review."; !strings.Contains(p, w) {
			t.Errorf("inner %q: an instance's prompt lacks %q:\n%s", inner, w, p)
		}
		inOrder(t, fmt.Sprintf("instance, inner %q", inner), p, []string{
			"then ask flai serve for the close-out with the flai MCP tool verify",
			"until it reports verified for S-0104",
			"When the verdict is not passed, fix what it names yourself, commit, and ask again.",
			"When it stops, fix what it names yourself, commit, and run it again.",
		})
		for _, never := range []string{"fresh verifier", "to the verifier", "main...", "range-diff", "Edit nothing in the worktree", "Untick each criterion"} {
			if strings.Contains(p, never) {
				t.Errorf("inner %q: an instance's prompt says %q:\n%s", inner, never, p)
			}
		}
	}
}

// S-1115, ADR-0439: every first prompt of a story's agent, on the host and in
// a container, with its verifier on or off, asks for a cold read of each
// thread entry before it is posted and of the report once the last close-out
// has passed, the text alone handed over, and says that the read refuses
// nothing.
func TestEveryStoryAgentsPromptAsksForTheColdReadOfWhatTheOperatorReads(t *testing.T) {
	for name, set := range storyStarts {
		for _, inner := range []string{"", ClaudeCode} {
			for _, off := range [][]string{nil, {manifest.RoleVerify}, {manifest.RoleExplore, manifest.RoleVerify}} {
				r := req(&manifest.Agent{Harness: ClaudeCode})
				set(&r)
				r.Inner, r.DisabledRoles = inner, off
				p := mustPrompt(t, r)
				inOrder(t, fmt.Sprintf("%s, inner %q, off %v", name, inner, off), p, []string{
					"Before the move to review, a close-out has passed at the branch's head",
					"Have a fresh cold-reader sub-agent, in the foreground, read each text you write for them:",
					"each thread entry, title included, before you post it,",
					"and the report, the narrative's Current state and Next steps, once the last close-out has passed, just before the move to review.",
					"Give it the text, whole, and nothing else about the story, whatever you give any other sub-agent: no worktree, ID, title, goal, criteria, narrative, diff, or conversation.",
					"It says what it understood was done, what is true now, and what the operator has to do next, and lists each ID, term, or sentence it could not follow.",
					"Start with that list, then compare its account with what you meant, revise the text,",
					"record in the narrative's Decisions that the read was done, what the reader missed, and what you changed.",
					"it refuses nothing: move the story to review whatever the reader said.",
					"When you can start no sub-agents, read the text yourself with the same questions, and record that no cold read was done.",
				})
			}
		}
	}
}

// S-1115, ADR-0439 §8: a formula's instance is told that it needs no cold
// read, and not how one is done; a resumed session keeps its first prompt and
// is not told again; and the operator's own command is given no prompt, and so
// nothing of the read.
func TestTheColdReadIsAskedOnlyOfAStoryAgentsFirstPrompt(t *testing.T) {
	for _, inner := range []string{"", ClaudeCode} {
		r := req(&manifest.Agent{Harness: ClaudeCode})
		r.Inner, r.Formula = inner, "release"
		p := mustPrompt(t, r)
		if w := "S-0104 is a formula's instance, so nothing it writes for the operator needs a cold read."; !strings.Contains(p, w) {
			t.Errorf("inner %q: an instance's prompt lacks %q:\n%s", inner, w, p)
		}
		if strings.Contains(p, "cold-reader") {
			t.Errorf("inner %q: an instance's prompt asks for a cold read:\n%s", inner, p)
		}
		for name, set := range map[string]func(*Request){
			"answered":   func(r *Request) { r.Answered = "TH-0001" },
			"written to": func(r *Request) { r.Answered = "MS-0001" },
			"resumed":    func(r *Request) { r.SentBack = &SentBack{Thread: "TH-0002", What: "a check failed", Resumed: true} },
			"commit":     func(r *Request) { r.Commit = "/w" },
		} {
			r := req(&manifest.Agent{Harness: ClaudeCode})
			set(&r)
			r.Inner = inner
			if p := mustPrompt(t, r); strings.Contains(p, "cold-reader") || strings.Contains(p, "cold read") {
				t.Errorf("%s, inner %q: told of the cold read again:\n%s", name, inner, p)
			}
		}
	}
	st, err := (command{}).Start(req(&manifest.Agent{Harness: Command}), Host{Program: "run-agent", Args: []string{"{story}"}})
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(append(slices.Clone(st.Argv), st.Env...), "\n"); strings.Contains(got, "cold") {
		t.Errorf("the operator's command is told of the cold read:\n%s", got)
	}
}

// S-1069, ADR-0405 §4: every run working a story, fresh, answered, written
// to, sent back, in a container, or a formula's instance, is told that a
// criterion met only in part is never ticked, that it works the rest or asks
// the operator to waive the part, and that an issue filed for a part meets
// nothing.
func TestThePromptNeverTicksACriterionMetOnlyInPart(t *testing.T) {
	w := "A criterion met only in part is never ticked: work the rest, or ask the operator to waive the part with thread_open and ask_waiver, the criterion's number, naming the part; an issue filed for part of a criterion does not meet that part."
	variants := map[string]func(*Request){
		"answered":   func(r *Request) { r.Answered = "TH-0001" },
		"written to": func(r *Request) { r.Answered = "MS-0001" },
		"resumed":    func(r *Request) { r.SentBack = &SentBack{Thread: "TH-0002", What: "a check failed", Resumed: true} },
		"instance":   func(r *Request) { r.Formula = "release" },
	}
	for name, set := range storyStarts {
		variants[name] = set
	}
	for name, set := range variants {
		for _, inner := range []string{"", ClaudeCode} {
			r := req(&manifest.Agent{Harness: ClaudeCode})
			set(&r)
			r.Inner = inner
			if p := mustPrompt(t, r); !strings.Contains(p, w) {
				t.Errorf("%s, inner %q: prompt lacks %q:\n%s", name, inner, w, p)
			}
		}
	}
}

// S-0273: the story's agent runs the tests for what it changed itself, with
// flai test or the MCP tool test on the paths it changed, not the test and
// lint tools by hand and not through a sub-agent; the whole suite and lint
// stay the close-out's (S-0270).
func TestThePromptRunsTheTestsForWhatChangedWithFlaiTest(t *testing.T) {
	r := req(&manifest.Agent{Harness: ClaudeCode})
	restarted := r
	restarted.Restart = "ended (exit 1)"
	for _, p := range []string{mustPrompt(t, r), mustPrompt(t, restarted)} {
		for _, w := range []string{
			"run only the tests for what you changed, yourself, with flai test and the paths you changed, or the flai MCP tool test with them",
			"it runs the test and lint tiers the manifest's tests declare that those paths select, cheapest first, and answers pass or the first findings",
			"Do not run go test, vitest, golangci-lint, or gofmt by hand and read their logs, and do not hand that run to a sub-agent",
			"Leave the whole suite, the whole lint, and flai check to the close-out before review",
		} {
			if !strings.Contains(p, w) {
				t.Errorf("prompt lacks %q:\n%s", w, p)
			}
		}
		if strings.Contains(p, "test, lint, and flai check runs and long logs to the verifier") {
			t.Errorf("the prompt still hands every test run to the verifier:\n%s", p)
		}
	}
	answered, commit := r, r
	answered.Answered, commit.Commit = "TH-0001", "/w"
	for _, p := range []string{mustPrompt(t, answered), mustPrompt(t, commit)} {
		if strings.Contains(p, "flai test") {
			t.Errorf("told about flai test again:\n%s", p)
		}
	}
}

// S-0266, S-0270, S-0546: only when flai serve is not running does the
// story's agent run the close-out itself, once, in one command with the
// longest timeout and without a pipe or a file, read its last line, and fix
// what it names, with what the review beside it found (ADR-0416 §8), before
// running it again; an answered or commit run is not told again.
func TestThePromptSaysHowTheAgentRunsTheCloseOut(t *testing.T) {
	r := req(&manifest.Agent{Harness: ClaudeCode})
	restarted := r
	restarted.Restart = "ended (exit 1)"
	want := []string{
		"Only when verify says flai serve is not running, run the close-out yourself, once, in the worktree",
		`as one Bash call with a timeout of 600000 ms, its exit status echoed after it, such as scripts/close-out.sh S-0104 -m "<message>"; echo "exit $?", never piping its output or redirecting it into a file`,
		"read its last line, which names the outcome and the step it stopped at, and the findings of the step that failed",
		"Launch the verifier and that command in one message where the harness runs them at once, else one after the other, then fix what both found and run it again as above",
	}
	for _, p := range []string{mustPrompt(t, r), mustPrompt(t, restarted)} {
		at := 0
		for _, w := range want {
			i := strings.Index(p[at:], w)
			if i < 0 {
				t.Errorf("prompt lacks %q after what comes before it:\n%s", w, p)
				continue
			}
			at += i + len(w)
		}
	}
	answered, commit := r, r
	answered.Answered, commit.Commit = "TH-0001", "/w"
	for _, p := range []string{mustPrompt(t, answered), mustPrompt(t, commit)} {
		if strings.Contains(p, "run the close-out yourself") {
			t.Errorf("told how to run the close-out again:\n%s", p)
		}
	}
}

// S-0546, ADR-0229: before review the story's agent asks flai serve for the
// close-out job with the MCP tool verify, or flai verify --job on the host,
// and holds wait_for_events until it reports verified for its story, never
// running the close-out script in a turn; it reads the verdict with flai
// verify --last, fixes what it names and asks again, and takes an answer from
// the record as the passing run. An answered or commit run is not told again.
func TestThePromptAsksForTheCloseOutJobAndWaitsForVerified(t *testing.T) {
	r := req(&manifest.Agent{Harness: ClaudeCode})
	restarted := r
	restarted.Restart = "ended (exit 1)"
	want := []string{
		"then ask flai serve for the close-out with the flai MCP tool verify, with S-0104 and its commit message",
		`(flai verify S-0104 --job -m "<message>" on the host)`,
		"it answers the close-out job's id at once",
		"Never run the close-out script in a turn: hold the flai MCP tool wait_for_events, again each time it returns, until it reports verified for S-0104",
		"then read the verdict and the findings of the step that failed with flai verify S-0104 --last",
		"When the review or the close-out found something, fix all that both found yourself, never through a sub-agent, in one commit",
		"then ask for the close-out again",
		"When verify answers from the record, that is the passing run",
		"Only when verify says flai serve is not running, run the close-out yourself",
	}
	for _, p := range []string{mustPrompt(t, r), mustPrompt(t, restarted)} {
		at := 0
		for _, w := range want {
			i := strings.Index(p[at:], w)
			if i < 0 {
				t.Errorf("prompt lacks %q after what comes before it:\n%s", w, p)
				continue
			}
			at += i + len(w)
		}
	}
	answered, commit := r, r
	answered.Answered, commit.Commit = "TH-0001", "/w"
	for _, p := range []string{mustPrompt(t, answered), mustPrompt(t, commit)} {
		if strings.Contains(p, "verified for") || strings.Contains(p, "--job") {
			t.Errorf("told how to ask for the close-out again:\n%s", p)
		}
	}
}

// S-0268: the story's agent makes independent edits and commands in one turn,
// and moves a task it has just written through ready to in-progress in one
// command, since flai move refuses it straight from backlog; an answered or
// commit run is not told again.
func TestThePromptSaysToBatchIndependentCalls(t *testing.T) {
	r := req(&manifest.Agent{Harness: ClaudeCode})
	restarted := r
	restarted.Restart = "ended (exit 1)"
	want := []string{
		"Make independent edits and commands in one turn, as several tool calls in one message",
		"consecutive edits to one file, reads of files you already know, and commands that do not wait on each other",
		"Move a task you have just written to ready and in-progress in one command",
		"flai move T-nnnn ready && flai move T-nnnn in-progress",
		"flai move refuses a task straight from backlog to in-progress",
	}
	for _, p := range []string{mustPrompt(t, r), mustPrompt(t, restarted)} {
		for _, w := range want {
			if !strings.Contains(p, w) {
				t.Errorf("prompt lacks %q:\n%s", w, p)
			}
		}
	}
	answered, commit := r, r
	answered.Answered, commit.Commit = "TH-0001", "/w"
	for _, p := range []string{mustPrompt(t, answered), mustPrompt(t, commit)} {
		if strings.Contains(p, "in one turn") || strings.Contains(p, "ready && flai move") {
			t.Errorf("told to batch its calls again:\n%s", p)
		}
	}
}

// S-0176: the story's agent plans its tasks in layers as it writes them,
// records why in Decisions, and hands each task to a task sub-agent, a layer
// at once when its tasks are long, whose work it reviews and commits itself,
// launching each in the foreground and never waiting for one by ending its
// turn or with wait_for_events (S-0285); an answered or commit run is not told
// again.
func TestThePromptAsksForThePlan(t *testing.T) {
	r := req(&manifest.Agent{Harness: ClaudeCode})
	restarted := r
	restarted.Restart = "ended (exit 1)"
	for _, p := range []string{mustPrompt(t, r), mustPrompt(t, restarted)} {
		for _, w := range []string{
			"Plan S-0104's tasks as you write them",
			"the paths it touches (--touches)",
			"the tasks of S-0104 it must wait for (--after)",
			"tasks with no after between them and no path in common form layers that can run together",
			"record the layers and why each task waits in the narrative's Decisions",
			"Work the plan layer by layer, handing each task to a task sub-agent",
			"A task sub-agent edits only what its task touches, runs only its own tests with flai test, and never commits, syncs, or writes through flai",
			"Name the task's ID in each task sub-agent's description, so that flai measures the task by its calls",
			// S-0285: a sub-agent is launched in the foreground, the
			// session is not left to end under a running one, and
			// wait_for_events is for a thread awaiting the designer or,
			// since S-0546, the close-out job's verified event.
			"Launch every sub-agent with the Agent tool's run_in_background set to false, a layer's in one message, so that each result comes back as the tool's result however long the sub-agent runs",
			"Never end your turn while a sub-agent runs in the background: Claude Code ends this session ten minutes after the turn ends, and the sub-agent with it",
			"Never wait for a sub-agent with the flai MCP tool wait_for_events either, which reports work items and threads, not sub-agents, and which flai guard refuses while one runs: wait_for_events is for a thread awaiting the designer or the close-out job's verified event",
			"Review each one's work yourself, fix what falls short, close the task with flai task done and test it as above",
			"only you close tasks, commit, sync the stream, move items, and talk to the designer",
		} {
			if !strings.Contains(p, w) {
				t.Errorf("prompt lacks %q:\n%s", w, p)
			}
		}
		if strings.Contains(p, "through the harness's notice that it has finished") {
			t.Errorf("still told to wait for a background sub-agent's notice (S-0285):\n%s", p)
		}
	}
	answered, commit := r, r
	answered.Answered, commit.Commit = "TH-0001", "/w"
	for _, p := range []string{mustPrompt(t, answered), mustPrompt(t, commit)} {
		if strings.Contains(p, "layer") {
			t.Errorf("told the plan again:\n%s", p)
		}
	}
}

// S-0299, I-0093, S-0309, I-0103, ADR-0124: the story's agent is told before
// it launches a layer that a write under a .claude/ folder is never a
// sub-agent's, that it makes such writes itself once the layer is back, that
// permission_prompt refuses one unanswered after at most four minutes and
// leaves its thread open, and that it goes on, makes the same write again once
// the thread is answered, and ends when nothing else is left; it is no longer
// told to stage the files in .flai-cache/ with cp commands. An answered or
// commit run is not told again.
func TestThePromptKeepsClaudeWritesFromSubAgents(t *testing.T) {
	r := req(&manifest.Agent{Harness: ClaudeCode})
	restarted := r
	restarted.Restart = "ended (exit 1)"
	for _, p := range []string{mustPrompt(t, r), mustPrompt(t, restarted)} {
		for _, w := range []string{
			"A write to a path Claude Code protects, such as a file in a .claude/ folder or .mcp.json, is never a sub-agent's: flai guard refuses it unless the operator has turned on auto-approve",
			"say so in the prompt of every sub-agent whose task changes such a file, and ask it to return the file's whole new content in its final message",
			"Make those writes yourself once the layer's sub-agents are back, never while a layer runs: permission_prompt opens a thread on S-0104 and holds the write at most four minutes, then refuses it, naming the thread, which stays open",
			"Go on with the work that does not need the write, and once the thread is answered make the same write again, with the same content: an allow lets it through, a refusal refuses it, and with no answer yet it holds the write at most four minutes again",
			"When nothing is left but the answer, write the narrative's Current state and Next steps with flai stream state, naming the thread, and end",
		} {
			if !strings.Contains(p, w) {
				t.Errorf("prompt lacks %q:\n%s", w, p)
			}
		}
		// ADR-0124 retired the staging workaround: no file is left in
		// .flai-cache/ for the operator to copy in, and the call no longer
		// waits for as long as the operator is away.
		for _, w := range []string{
			"ignored .flai-cache/ folder",
			"cp commands",
			"holds the call until the operator answers",
			"end rather than wait",
		} {
			if strings.Contains(p, w) {
				t.Errorf("prompt still says %q:\n%s", w, p)
			}
		}
		// Told before the agent launches anything: ahead of the review
		// of each task sub-agent's work.
		if strings.Index(p, ".claude/ folder") > strings.Index(p, "Review each one's work yourself") {
			t.Errorf("the .claude/ warning comes after the review of a layer:\n%s", p)
		}
	}
	answered, commit := r, r
	answered.Answered, commit.Commit = "TH-0001", "/w"
	for _, p := range []string{mustPrompt(t, answered), mustPrompt(t, commit)} {
		if strings.Contains(p, ".claude/") {
			t.Errorf("told about .claude/ writes again:\n%s", p)
		}
	}
}

// S-0197, ADR-0069, S-0269, ADR-0107: at each task the story's agent closes
// the task with flai task done, or the MCP tool task_done, which commits,
// syncs, moves, logs, widens touches, checks, and answers the inbox; it
// resolves what a stopped sync lists and calls it again, then runs the task's
// tests and closes a fix by calling it again, never rebasing or merging by
// hand; and before review it commits everything and syncs again before the
// close-out run. The prompt no longer lists the per-task steps one by one.
func TestThePromptSaysThePerTaskCycle(t *testing.T) {
	r := req(&manifest.Agent{Harness: ClaudeCode})
	restarted := r
	restarted.Restart = "ended (exit 1)"
	for _, p := range []string{mustPrompt(t, r), mustPrompt(t, restarted)} {
		cycle := []string{
			`When a task is done, close it with flai task done T-nnnn -m "<message>" in the worktree (or the flai MCP tool task_done), with its docs and work-item updates in the change`,
			"it commits on story/S-0104, runs flai stream sync S-0104, moves the task to done, logs it in the narrative, widens the touches, runs flai check, and answers your inbox, stopping at the first step that fails",
			"When the sync stops on conflicts, resolve each path it lists in the worktree, git add it, then call it again, which continues the rebase",
			"when the check stops, fix what it found and call it again",
			"Then run the task's tests with flai test and the paths it changed (or the flai MCP tool test with them), and close any fix they need by calling flai task done again",
			"Before you move S-0104 to review, commit everything, run flai stream sync S-0104 again and resolve what it lists, then ask flai serve for the close-out with the flai MCP tool verify",
			"the project's close-out script in the worktree, which runs flai verify S-0104 --record-issues and then commits (it refuses a branch that does not contain the main branch)",
		}
		at := 0
		for _, w := range cycle {
			i := strings.Index(p[at:], w)
			if i < 0 {
				t.Errorf("prompt lacks %q after what comes before it:\n%s", w, p)
				continue
			}
			at += i + len(w)
		}
		if w := "refuses while anything is uncommitted: never start a rebase or merge by hand"; !strings.Contains(p, w) {
			t.Errorf("prompt lacks %q:\n%s", w, p)
		}
		for _, old := range []string{
			"commit its changes",
			"commit any fix they need",
			"call the flai MCP tool inbox at every task transition",
			"sync and test as above, and move the task",
		} {
			if strings.Contains(p, old) {
				t.Errorf("prompt still lists the per-task steps one by one (%q):\n%s", old, p)
			}
		}
	}
	answered := r
	answered.Answered = "TH-0001"
	if p := mustPrompt(t, answered); !strings.Contains(p, "commit everything outstanding in the worktree, so that git status there is clean, run flai stream sync S-0104 again and resolve what it lists, then move S-0104 to review") {
		t.Errorf("an answered agent is not told to sync before review:\n%s", p)
	}
}

// I-0272: in the container harness's container, whose main checkout's .git
// is read-only (ADR-0246), the story's agent is told to close each task with
// the MCP tool task_done and the story with verify, whose commit and sync run
// on the host, and that flai stream sync, the shell's flai task done, and git
// rebase cannot write there; it is told to run none of them, on any start.
// A start on the host keeps its prompt.
func TestTheContainersPromptClosesWithTaskDoneAndVerify(t *testing.T) {
	host := req(&manifest.Agent{Harness: ClaudeCode})
	readOnly := "You run in a container, where the main checkout's .git is read-only: flai stream sync, the shell's flai task done, and git rebase cannot write there, so never run them, and never start a rebase or merge by hand."
	starts := map[string]func(*Request){
		"new":        func(*Request) {},
		"restarted":  func(r *Request) { r.Restart = "ended (exit 1)" },
		"answered":   func(r *Request) { r.Answered = "TH-0001" },
		"written to": func(r *Request) { r.Answered = "MS-0001" },
		"sent back":  func(r *Request) { r.SentBack = &SentBack{Thread: "TH-0002", What: "a check failed"} },
		"resumed":    func(r *Request) { r.SentBack = &SentBack{Thread: "TH-0002", What: "a check failed", Resumed: true} },
		"instance":   func(r *Request) { r.Formula = "release" },
	}
	for name, set := range starts {
		h := host
		set(&h)
		c := h
		c.Inner = ClaudeCode
		hp, cp := mustPrompt(t, h), mustPrompt(t, c)
		if strings.Contains(hp, "You run in a container") || strings.Contains(hp, "sync run on the host") || strings.Contains(hp, "sync on the host") {
			t.Errorf("%s: the host's prompt speaks of the container:\n%s", name, hp)
		}
		if w := "commit everything outstanding in the worktree, so that git status there is clean, run flai stream sync S-0104 again and resolve what it lists, then move S-0104 to review"; !strings.Contains(hp, w) {
			t.Errorf("%s: the host's prompt lacks %q:\n%s", name, w, hp)
		}
		if w := "then move S-0104 to review with flai move S-0104 review and end"; !strings.Contains(hp, w) {
			t.Errorf("%s: the host's prompt lacks %q:\n%s", name, w, hp)
		}
		want := []string{"close every task with the flai MCP tool task_done and S-0104 out with the flai MCP tool verify, which commit and sync on the host, so that git status in the worktree is clean, then move S-0104 to review with the flai MCP tool item_move and end"}
		if name == "new" || name == "restarted" || name == "sent back" || name == "instance" {
			want = append(want,
				"When a task is done, close it with the flai MCP tool task_done, with its docs and work-item updates in the change: it commits on story/S-0104, syncs S-0104's branch, moves the task to done",
				"Its commit and its sync run on the host.",
				"When the sync stops on conflicts, ask the designer with the flai MCP tool thread_open on S-0104, naming each path it lists",
				"close any fix they need by calling task_done again.",
				readOnly,
				"close the task with task_done and test it as above",
				"Move a task you have just written to ready and in-progress with the flai MCP tool item_move, to ready and then to in-progress",
				"Before you move S-0104 to review, close every task with task_done, then ask flai serve for the close-out with the flai MCP tool verify, whose commit and sync run on the host, with S-0104 and its commit message",
			)
		}
		for _, w := range want {
			if !strings.Contains(cp, w) {
				t.Errorf("%s: the container's prompt lacks %q:\n%s", name, w, cp)
			}
		}
		rest := strings.ReplaceAll(cp, readOnly, "")
		for _, never := range []string{"flai stream sync", "flai task done", "git rebase", "git add it", "flai move T-nnnn", "flai move S-0104 review"} {
			if strings.Contains(rest, never) {
				t.Errorf("%s: the container's prompt tells the agent to use %q:\n%s", name, never, cp)
			}
		}
	}
}

// ADR-0428 §4, I-0520: the agent of a story that stays in review on its
// rebase's stop is told in a container to settle the paths with file edits and
// ask for the close-out with verify, which stages them and continues the
// rebase on the host, and to do so for each later stop; it is given no command
// that refuses there. On the host its prompt is, byte for byte, what it was
// before S-1102.
func TestTheContainersPromptOfAStoryThatStaysCloseOutContinuesTheRebase(t *testing.T) {
	const host = "flai serve's rebase of S-0104's branch onto the main branch stopped on conflicts that the merger cannot take, and the rebase waits in S-0104's worktree; flai did not send S-0104 back: it stays in review, and the validating lane holds it until the rebase is finished and a close-out has passed at its head. Thread TH-0003 names the conflicting paths, the commit of the main branch, and the job's log: read it with the flai MCP tool thread_get (flai thread show TH-0003 on the host); your inbox lists it, awaiting you. In the worktree, resolve each path, git add it, and run flai stream sync S-0104, which continues the rebase; then ask for S-0104's close-out with the flai MCP tool verify (flai verify S-0104 --job on the host), wait for its verified event, and end. Do not move S-0104 to in-progress for the conflict alone, and do not move it to review: it is there already. If you cannot settle the conflicts, send S-0104 back yourself with flai move S-0104 in-progress --reason \"<why>\", and then work it to review again. flai serve resolves TH-0003 once no rebase waits in the worktree and a close-out has passed at the branch's head."
	const neither = "You run in a container, where the main checkout's .git is read-only: run neither git add nor flai stream sync, which cannot write there."
	for _, resumed := range []bool{false, true} {
		h := req(&manifest.Agent{Harness: ClaudeCode})
		h.SentBack = &SentBack{Thread: "TH-0003", Stays: "review", Resumed: resumed}
		c := h
		c.Inner = ClaudeCode
		if p := mustPrompt(t, h); !strings.Contains(p, " work only its rebase's conflicts") || !strings.Contains(p, ". "+host+"\n\n") {
			t.Errorf("resumed %v: the host's prompt changed:\n%s", resumed, p)
		}
		p := mustPrompt(t, c)
		for _, w := range []string{
			"work only its rebase's conflicts",
			"In the worktree, resolve each path by editing it, delete a file the resolution drops, and leave no conflict marker in any.",
			neither,
			"Ask for S-0104's close-out with the flai MCP tool verify instead: that says you settled the stop, so flai serve stages the paths and continues the rebase on the host, then closes S-0104 out.",
			"Hold the flai MCP tool wait_for_events until it reports verified for S-0104.",
			"When it stopped at rebase, read TH-0003 again: settle what its newest entry names and ask with verify again",
			"send S-0104 back yourself with the flai MCP tool item_move, to in-progress with the reason",
		} {
			if !strings.Contains(p, w) {
				t.Errorf("resumed %v: the container's prompt lacks %q:\n%s", resumed, w, p)
			}
		}
		rest := strings.ReplaceAll(p, neither, "")
		for _, never := range []string{"git add it", "run git add", "flai stream sync", "git rebase", "flai verify", "flai thread", "flai move", "flai task done"} {
			if strings.Contains(rest, never) {
				t.Errorf("resumed %v: the container's prompt names %q, which refuses there:\n%s", resumed, never, p)
			}
		}
	}
}

// S-0422: the agent of a formula's instance is told, in a paragraph of its
// own between the work and the delegation, that its story is an instance of
// the formula and how its steps are worked; a story with no formula gets the
// prompt it got before, which the instance's is with that paragraph taken out
// and the words of the review and the cold read, which an instance needs not,
// put back (ADR-0405 §6, ADR-0439 §8).
func TestAnInstancesPromptSaysHowItsStepsAreWorked(t *testing.T) {
	r := req(&manifest.Agent{Harness: ClaudeCode})
	plain := mustPrompt(t, r)
	in := r
	in.Formula = "release"
	p := mustPrompt(t, in)
	for _, w := range []string{
		"S-0104 is an instance of the formula release, which flai formula run made from design/workflows/formulas/release.md: its tasks are the formula's steps, written already, so write, review, add, rewrite, or cancel none of them.",
		"Work them in their layers, a layer only once every task of the one before is done, and in no other order, each as its task's ## Work names it, and run each step yourself rather than through a task sub-agent.",
		"Run a flai command or a script under scripts/ from the root of S-0104's worktree, and read its output.",
		"Start a role step with the flai MCP tool role_run (flai role run on the host), with the role the step names, the step's prompt and inputs, and S-0104 as the run's item, then hold the flai MCP tool wait_for_events until the run ends.",
		`When a step exits 0, or its role run ends worked, write its exit in the task's ## Notes and close the task with the flai MCP tool task_done (flai task done T-nnnn -m "<message>" in the worktree).`,
		"The end of a role run you started for a step reaches wait_for_events as a change of kind agent on S-0104 by the role's agent: to failed when the run failed, and to ended when it asked, its why waiting for an answer to a thread, or when it worked, its why ended with its work done.",
		"That change is the step's exit: do not let it pass, though its summary says a story's agent may.",
		"When a command or script exits with an exit its formula lists in the step's stop, as its task's ## Done when names it, the step stops the run cleanly: run nothing after it, and run flai formula stop S-0104 --step <id> --exit <n> in the worktree with the step's output on standard input, which closes its task and cancels the steps after it.",
		"Then close S-0104 out with verify and move it to review, asking nothing and opening no thread.",
		"When a step fails, a command or script that exits other than 0 and with no exit its stop lists, or a role run that ends failed or asked, run nothing after it.",
		`Block its task with flai block T-nnnn --reason "<the step and its exit>" in the worktree, write the exit and the last 40 lines of the step's output in the task's ## Notes with the flai MCP tool item_edit, or by editing the task's body, and open a thread on S-0104 with the flai MCP tool thread_open naming the step and its exit.`,
		"Then write the narrative's Current state and Next steps with the flai MCP tool stream_state, and end the session, as for any question: flai serve starts you again when the thread is answered.",
		"When every task is done, close S-0104 out with verify and move it to review as any story.",
		"A step's task is the evidence of the criteria it meets: give criteria_tick an entry naming the task in place of a commit, files, and a test, and flai formula stop records as evidence, for each criterion it ticks, the stopping step's task and the task of each step it cancels.",
		"Invent no step, and change no step's words.",
	} {
		if !strings.Contains(p, w) {
			t.Errorf("an instance's prompt lacks %q:\n%s", w, p)
		}
	}
	para := instance(in)
	if !strings.HasPrefix(para, "\n\nS-0104 is an instance") {
		t.Fatalf("the instance's paragraph is not a paragraph of its own: %q", para)
	}
	work := strings.Index(p, "never by editing the narrative.\n\nS-0104 is an instance")
	if work < 0 || work > strings.Index(p, "Keep your own context for decisions and edits") {
		t.Errorf("the instance's paragraph does not follow the work and come before the delegation:\n%s", p)
	}
	got := strings.Replace(p, para, "", 1)
	of, none := review(r), review(in)
	want := strings.NewReplacer(of.beside, none.beside, of.fix, none.fix, of.alone, none.alone, of.move, none.move, coldRead(r), coldRead(in),
		", and, before every move to review, the review of S-0104's diff against each acceptance criterion and the conventions to the verifier", "").Replace(plain)
	if got != want {
		t.Errorf("an instance's prompt is not the story's with its paragraph added and the review taken out:\n%s\nwant:\n%s", got, want)
	}
	if instance(r) != "" || strings.Contains(plain, "formula") {
		t.Errorf("a story with no formula is told of one:\n%s", plain)
	}
}

// S-0701, ADR-0289 §6, I-0265: a story's start prompt names the folders
// outside the project the operator grants, after the work and before the
// delegation, and says that every other outside path is refused Read, Grep,
// Glob, Edit, and Write, so that work there goes through Bash with its files
// under bin/<story>/; the agent names the folders to a sub-agent beside the
// worktree's path. With none granted, the refusal stands alone, and a
// sub-agent is given the worktree's path only.
func TestThePromptNamesTheOutsideFolders(t *testing.T) {
	r := req(&manifest.Agent{Harness: ClaudeCode})
	r.Outside = []string{"/srv/other", "/tmp/scratch"}
	p := mustPrompt(t, r)
	para := "\n\nThe operator grants you and your sub-agents these folders outside the project: `/srv/other`, `/tmp/scratch`. You and your sub-agents may read and write there. Read, Grep, Glob, Edit, and Write are refused on any other path outside the project. Do work on such a path yourself, not through a sub-agent. Do it with Bash, and keep the files it writes under the worktree's git-ignored bin/S-0104/."
	if !strings.Contains(p, "never by editing the narrative."+para+"\n\nKeep your own context for decisions and edits") {
		t.Errorf("the prompt does not name the outside folders after the work and before the delegation:\n%s", p)
	}
	if w := "give it the worktree's path and the folders outside the project the operator grants, S-0104 and the task's ID,"; !strings.Contains(p, w) {
		t.Errorf("prompt lacks %q:\n%s", w, p)
	}

	r.Outside = nil
	none := mustPrompt(t, r)
	refusal := "\n\nThe operator grants you and your sub-agents no folder outside the project. Read, Grep, Glob, Edit, and Write are refused on any path outside the project. Do work on such a path yourself, not through a sub-agent. Do it with Bash, and keep the files it writes under the worktree's git-ignored bin/S-0104/."
	if !strings.Contains(none, "never by editing the narrative."+refusal+"\n\nKeep your own context for decisions and edits") {
		t.Errorf("the prompt with no outside folders does not say every outside path is refused:\n%s", none)
	}
	if strings.Contains(none, "`/srv/other`") || strings.Contains(none, "folders outside the project the operator grants") {
		t.Errorf("the prompt with no outside folders names some:\n%s", none)
	}
	if w := "give it the worktree's path, S-0104 and the task's ID,"; !strings.Contains(none, w) {
		t.Errorf("prompt lacks %q:\n%s", w, none)
	}

	in := r
	in.Formula = "release"
	if p := mustPrompt(t, in); !strings.Contains(p, "Invent no step, and change no step's words."+refusal+"\n\n") {
		t.Errorf("an instance's prompt does not tell the outside folders after its paragraph:\n%s", p)
	}
}

// S-0422, T-1776: the agent of a formula's instance started again on the
// answer to its question is told, after the answer, that when it asked
// because a step failed it unblocks that step's task, runs the step again as
// the answer says, and goes on with the layers; a story with no formula gets
// the answered prompt it got before, and one started on a message is told
// nothing of a step.
func TestAnAnsweredInstanceRunsItsBlockedStepAgain(t *testing.T) {
	r := req(&manifest.Agent{Harness: ClaudeCode})
	r.Answered = "TH-0001"
	plain := mustPrompt(t, r)
	if want := "Your question TH-0001 on S-0104 has been answered. Read the answer with the flai MCP tool thread_get (or flai thread show TH-0001), then go on working S-0104 to review as before.\n\n" + rules(r); plain != want {
		t.Errorf("a story with no formula is told something new when answered:\n%s\nwant:\n%s", plain, want)
	}
	in := r
	in.Formula = "release"
	p := mustPrompt(t, in)
	step := " S-0104 is an instance of the formula release: if you asked TH-0001 because a step failed, unblock its task with flai unblock T-nnnn in the worktree, run that step again as the answer says, and go on with the layers from there, closing its task with task_done when it passes."
	if !strings.Contains(p, "go on working S-0104 to review as before."+step+"\n\n") {
		t.Errorf("an answered instance is not told to run its blocked step again:\n%s", p)
	}
	if got := strings.Replace(p, step, "", 1); got != plain {
		t.Errorf("an answered instance's prompt is not the story's with the step's sentence added:\n%s\nwant:\n%s", got, plain)
	}
	in.Answered = "MS-0002"
	if p := mustPrompt(t, in); strings.Contains(p, "unblock") || strings.Contains(p, "formula") {
		t.Errorf("an instance started on a message is told of a blocked step:\n%s", p)
	}
}

// S-0282, ADR-0089: every run working a story is told to tick each acceptance
// criterion through flai once it has verified it, never by editing the
// story's file, and to ask the operator to waive one it cannot (S-0969,
// ADR-0379); the tick carries its evidence, the commit, the files, and the
// test, and after the passing close-out the agent ticks each again with
// evidence from the branch's head, on the host, in a container, and for a
// formula's instance (S-1064, ADR-0404 §6), and is told where the operator's
// waivers are read and that a waived criterion needs no tick (S-1074); a full
// run is also told to ask
// each task sub-agent which criteria its task meets and to tick them after its
// review.
func TestThePromptSaysHowCriteriaAreTicked(t *testing.T) {
	r := req(&manifest.Agent{Harness: ClaudeCode})
	answered := r
	answered.Answered = "TH-0001"
	contained := r
	contained.Inner = ClaudeCode
	inst := r
	inst.Formula = "release"
	for name, q := range map[string]Request{"host": r, "answered": answered, "container": contained, "instance": inst} {
		p := mustPrompt(t, q)
		for _, w := range []string{
			`Tick each acceptance criterion with flai criteria tick S-0104 <n> --commit <rev> --file <path> --test "<what>" (or the flai MCP tool criteria_tick with evidence) as soon as you have verified it, giving the commit, the changed files that meet it, and the test or check that shows it, never by editing S-0104's file`,
			"leave one you cannot verify here unticked, say why in S-0104's notes, and ask the operator to waive it, with the flai MCP tool thread_open on S-0104 with ask_waiver, the criterion's number, saying why",
			"the move to review refuses a criterion neither ticked nor waived, and only the operator waives one",
			"Before you ask, and when your thread is answered, read which criteria the operator waived in waivers of the flai MCP tool item_get, or beside each criterion in flai criteria list S-0104.",
			"A waived criterion needs no tick from you: leave it unticked unless you verified it, and do not ask for its waiver again.",
			"When the thread is resolved with a criterion neither ticked nor waived, do not ask the same again: read the reason in the entry that resolved it, or the answer before it, and work the criterion as it says.",
			"After the passing close-out, and before the move to review, tick each criterion again with evidence from the branch's head, since the close-out's sync renames the commits: the move to review refuses evidence that names a commit not on the branch or a file it no longer changes.",
		} {
			if !strings.Contains(p, w) {
				t.Errorf("%s: prompt lacks %q:\n%s", name, w, p)
			}
		}
		for _, w := range []string{"--commit <rev>", "--file <path>", `--test "<what>"`, "again with evidence from the branch's head"} {
			if !strings.Contains(p, w) {
				t.Errorf("%s: prompt does not name %q:\n%s", name, w, p)
			}
		}
		if strings.Contains(p, "criteria tick S-0104 <n> (or") {
			t.Errorf("%s: prompt still tells a tick with its number alone:\n%s", name, p)
		}
	}
	p := mustPrompt(t, r)
	for _, w := range []string{
		"ask each to name in its final message the acceptance criteria its task meets, by their numbers in flai criteria list S-0104",
		"close the task with flai task done and test it as above, then tick the criteria your review verified it meets",
	} {
		if !strings.Contains(p, w) {
			t.Errorf("prompt lacks %q:\n%s", w, p)
		}
	}
}

// S-0271: a story's agent is told to write the narrative's Current state and
// Next steps with flai stream state, never by editing the narrative, and to
// write them so when it ends on an open question.
func TestThePromptSaysHowTheNarrativesStateIsWritten(t *testing.T) {
	p := mustPrompt(t, req(&manifest.Agent{Harness: ClaudeCode}))
	for _, w := range []string{
		`Keep the narrative's Current state and Next steps true: rewrite them at every task transition with flai stream state S-0104 --current "<text>" --next "<text>" (or the flai MCP tool stream_state), never by editing the narrative.`,
		"write the narrative's Current state and Next steps with flai stream state, saying what you asked",
	} {
		if !strings.Contains(p, w) {
			t.Errorf("prompt lacks %q:\n%s", w, p)
		}
	}
}

// S-0189: a story whose agent gives its roles a model starts claude-code
// with --agents: the project's definition of each role's sub-agent, with the
// role's model over the definition's; what claude-code cannot run is
// refused; the operator's command is told the roles.
func TestClaudeCodeRunsEachRolesModel(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, ".claude", "agents")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	verifier := "---\nname: verifier\ndescription: Runs the checks.\ntools: Read, Bash, mcp__flai__prime\nmodel: sonnet\n---\n\nYou are the verifier.\n"
	if err := os.WriteFile(filepath.Join(dir, "verifier.md"), []byte(verifier), 0o644); err != nil {
		t.Fatal(err)
	}
	r := req(&manifest.Agent{Harness: ClaudeCode, Model: "claude-opus-5-5", Roles: map[string]manifest.Role{
		"verify":  {Model: "claude-haiku-4-5"},
		"explore": {Harness: ClaudeCode},
	}})
	r.Root = root
	st, err := (claudeCode{}).Start(r, Host{})
	if err != nil {
		t.Fatal(err)
	}
	var agents map[string]map[string]any
	if err := json.Unmarshal([]byte(after(st.Argv, "--agents")), &agents); err != nil {
		t.Fatalf("--agents: %v in %v", err, st.Argv)
	}
	v := agents["verifier"]
	if v["model"] != "claude-haiku-4-5" || v["description"] != "Runs the checks." || v["prompt"] != "You are the verifier." || v["name"] != nil {
		t.Errorf("verifier: %v", v)
	}
	if tools, _ := v["tools"].([]any); len(tools) != 3 || tools[2] != "mcp__flai__prime" {
		t.Errorf("tools: %v", v["tools"])
	}
	if _, ok := agents["explorer"]; ok {
		t.Errorf("a role with no model of its own was passed: %v", agents)
	}
	if i, j := slices.Index(st.Argv, "--agents"), slices.Index(st.Argv, "--permission-mode"); i < 0 || j < i {
		t.Errorf("--agents comes before the operator's arguments: %v", st.Argv)
	}

	// no roles, no flag
	plain := req(&manifest.Agent{Harness: ClaudeCode})
	plain.Root = root
	if st, _ := (claudeCode{}).Start(plain, Host{}); slices.Contains(st.Argv, "--agents") {
		t.Errorf("--agents with no roles: %v", st.Argv)
	}

	for _, c := range []struct {
		role manifest.Role
		want string
	}{
		{manifest.Role{Harness: "codex", Model: "m"}, "cannot run role verify on harness"},
		{manifest.Role{Model: "m", Config: map[string]string{"effort": "x"}}, "takes no config for role verify"},
	} {
		role, want := c.role, c.want
		bad := req(&manifest.Agent{Harness: ClaudeCode, Roles: map[string]manifest.Role{"verify": role}})
		bad.Root = root
		if _, err := (claudeCode{}).Start(bad, Host{}); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%+v: %v", role, err)
		}
	}
	for name, want := range map[string]string{"plan": `no sub-agent for role "plan"`, "explore": "explorer, and its definition could not be read"} {
		bad := req(&manifest.Agent{Harness: ClaudeCode, Roles: map[string]manifest.Role{name: {Model: "m"}}})
		bad.Root = root
		if _, err := (claudeCode{}).Start(bad, Host{}); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v", name, err)
		}
	}

	cmd, err := (command{}).Start(r, Host{Program: "run-agent"})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(cmd.Env, `FLAI_AGENT_ROLES={"explore":{"harness":"claude-code"},"verify":{"model":"claude-haiku-4-5"}}`) {
		t.Errorf("command env: %v", cmd.Env)
	}
}

// S-0944, ADR-0372 § 4: a role the project turned off is denied the session
// as Agent(<definition>) in a --disallowedTools of its own, beside any the
// operator's arguments hold, and its definition is not passed, whatever its
// model; a role on is passed as before. The command adapter, which has no
// sub-agents, is given no such flag.
func TestClaudeCodeDeniesADisabledRolesSubAgent(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, ".claude", "agents")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	explorer := "---\nname: explorer\ndescription: Finds code.\ntools: Read\n---\n\nYou are the explorer.\n"
	if err := os.WriteFile(filepath.Join(dir, "explorer.md"), []byte(explorer), 0o644); err != nil {
		t.Fatal(err)
	}
	r := req(&manifest.Agent{Harness: ClaudeCode, Roles: map[string]manifest.Role{
		manifest.RoleVerify:  {Model: "claude-haiku-4-5"},
		manifest.RoleExplore: {Model: "claude-haiku-4-5"},
	}})
	r.Root, r.DisabledRoles = root, []string{manifest.RoleVerify}
	st, err := (claudeCode{}).Start(r, Host{Args: []string{"--disallowedTools", "WebFetch"}})
	if err != nil {
		t.Fatal(err)
	}
	if i := slices.Index(st.Argv, "--disallowedTools"); i < 0 || !slices.Equal(st.Argv[i:i+2], []string{"--disallowedTools", "Agent(verifier)"}) || st.Argv[i+2] == "WebFetch" {
		t.Errorf("the verifier is not denied in a flag of its own: %q", st.Argv)
	}
	if i := slices.Index(st.Argv, "WebFetch"); i < 1 || st.Argv[i-1] != "--disallowedTools" {
		t.Errorf("the operator's --disallowedTools was not kept: %q", st.Argv)
	}
	var agents map[string]map[string]any
	if err := json.Unmarshal([]byte(after(st.Argv, "--agents")), &agents); err != nil {
		t.Fatalf("--agents: %v in %v", err, st.Argv)
	}
	if _, ok := agents["verifier"]; ok {
		t.Errorf("the disabled role's definition was passed: %v", agents)
	}
	if _, ok := agents["explorer"]; !ok {
		t.Errorf("the role still on lost its definition: %v", agents)
	}

	// a disabled role the agent names no model for is denied all the same,
	// since the project's own definition would otherwise run it
	plain := req(&manifest.Agent{Harness: ClaudeCode})
	plain.Root, plain.DisabledRoles = root, []string{manifest.RoleExplore, manifest.RoleVerify}
	st, err = (claudeCode{}).Start(plain, Host{})
	if err != nil {
		t.Fatal(err)
	}
	if i := slices.Index(st.Argv, "--disallowedTools"); i < 0 || !slices.Equal(st.Argv[i:i+3], []string{"--disallowedTools", "Agent(explorer)", "Agent(verifier)"}) {
		t.Errorf("both roles not denied: %q", st.Argv)
	}

	cmd, err := (command{}).Start(r, Host{Program: "run-agent"})
	if err != nil {
		t.Fatal(err)
	}
	if slices.Contains(cmd.Argv, "--disallowedTools") {
		t.Errorf("the command adapter was given the flag: %q", cmd.Argv)
	}
}

// S-0944: the start-time refusals of an agent's harness name the harness,
// the Harnesses page, and the command that fixes it, the name quoted for the
// shell (ADR-0372 §§ 2, 3).
func TestTheRefusalsOfAnUnlistedOrDisabledHarness(t *testing.T) {
	got := UnlistedRefusal("S-0042", "Claude Code (fast)")
	for _, w := range []string{`S-0042's harness "Claude Code (fast)" is not one of the project's harnesses`, HarnessesPage, `flai serve agent harness 'Claude Code (fast)' --add --type <type>`, "claude-code, command, container, opencode"} {
		if !strings.Contains(got, w) {
			t.Errorf("unlisted: %q lacks %q", got, w)
		}
	}
	got = DisabledRefusal("the planner", "Claude Code (fast)")
	for _, w := range []string{`the planner's harness "Claude Code (fast)" is disabled`, HarnessesPage, `flai serve agent harness 'Claude Code (fast)' --enable`} {
		if !strings.Contains(got, w) {
			t.Errorf("disabled: %q lacks %q", got, w)
		}
	}
}

func planReq(item string, a *manifest.Agent) Request {
	return Request{Role: "plan", Item: item, Root: "/p/flow", Project: "flow", Agent: a, Name: "planner-" + item, Flai: "/usr/local/bin/flai"}
}

// S-0208: the planner is asked to plan its item as its state calls for,
// through flai alone, to ask the operator on the item for a missing input,
// and to end with the summary flai serve logs; never to work a story.
func TestThePlannersPromptPlansItsItem(t *testing.T) {
	common := func(id, flag string) []string {
		return []string{
			"You are planner-" + id + ", the planner",
			"Plan " + id + ", and nothing else, as design/conventions/strategic-agents.md says under As the planner",
			"flai prime --role plan --" + flag + " " + id + " (or the flai MCP tool prime with role plan and " + flag + " " + id + ")",
			"A brief is not the document", "doc_get and its heading", "doc_search",
			"Call the flai MCP tool inbox", "Read " + id + " with item_get, and what it links with item_get and doc_get",
			"to the explorer with the Agent tool",
			"write only through flai: the flai MCP tools item_new and item_edit, or the flai CLI",
			"Never edit a file yourself, code or anything else, never move an item past backlog, and never finalize a draft",
			"Never overwrite the operator's inputs",
			"ask with the flai MCP tool thread_open on " + id + ", your recommended answer first, plan what needs no answer meanwhile, and hold the flai MCP tool wait_for_events",
			// I-0475: no cost of delay question on a story that has left ready
			"Ask for a story's cost of delay input only while the story is in the backlog or ready: read its status with item_get just before you ask, since it may have moved on while you planned, and on a story that has left ready ask nothing.",
			"A cost of delay orders only the stories that wait in the backlog and ready: on a story that has left ready, such as one in progress or in review, flai cod says it needs no cost of delay input now, so write no cost of delay value and ask for no input, and record under its ### Planning heading that the story is under way, so a value would order nothing.",
			"flai serve logs the run's activity in wip/agents/planner.md",
		}
	}
	for _, c := range []struct {
		id, flag string
		want     []string
	}{
		{"E-0016", "epic", []string{
			"If it has no stories, draft the stories that deliver its outcome",
			"create each with draft true in the backlog (item_new's draft, or flai story new --draft)",
			"If it has stories, revisit each one not done or cancelled against the epic's outcome.",
			// S-0300: each story it drafts is enriched as a story's planner would
			"Enrich each story you draft, and again each one you revisit, as you would a story, S-nnnn being its ID: its predicted touches, a forecast, and a cost of delay value",
			"Run flai touches suggest S-nnnn, adding", "Run flai forecast S-nnnn and flai cod S-nnnn", "under a ### Planning heading",
			// S-0295: file-level touches, a folder kept only for files no task can name yet
			"Name files, not folders, in the touches you write for the story and for each of its tasks: keep a folder touch only where the story may add files there that no task can name yet",
			// S-0468 (ADR-0188): flai refuses the folder touches
			"flai refuses the folder touches this asks you not to write, writing nothing: a task's always, and a story's unless the story's Notes name the folder under ### Planning",
			// S-0551 (ADR-0230): after names a story whose output this one reads, with the reason in its Notes
			"Name in a story's after only a story whose output it reads: a file, a command, a schema, or a decision the named story writes and this one builds on",
			"Give the reason in the story's Notes under ### Planning, naming that story by its ID and what this one reads from it; flai check warns of an after the Notes do not name (wip.after-reason)",
			"Never name one for an order of preference, which the pull order sets, nor to keep two stories off one file, which a trial merge judges (ADR-0230)",
			"make each one you write pass flai check --strict",
			// S-0300: and its tasks drafted, in layers, with no draft flag of their own
			"For each story you draft, and each one you revisit that is a draft with no tasks, draft the tasks that deliver its outcome",
			"A task carries no draft flag: it is a draft because its story is one",
			// S-0209: one thread holds the plan and what the planner proposes
			"Open one thread on E-0016 that summarises the plan: the stories, their order, each story's after and what it reads from the story it names, each story's tasks and their layers, and the assumptions you made",
			"In that same thread, propose each story you would split, merge, add, or drop, and create drafts for the additions only",
			"never cancel a finalized story or rewrite its words without asking",
			"End with a one-line summary that names by ID the stories and tasks you created and the stories you revisited: flai serve logs",
		}},
		{"S-0208", "story", []string{
			"It is a story: enrich it with its predicted touches, a forecast, and a cost of delay value worked out from the operator's inputs",
			// S-0210: from flai's three planning reads, reviewed, with its reasoning in the Notes
			"Run flai touches suggest S-0208, adding the paths its goal, criteria, and linked design name when it declares no touches",
			"predict its touches from what that lists, its goal and criteria, the design documents it links, and the code layout, keeping every touch it already declares",
			// S-0295 (ADR-0096): file-level touches, and why a folder was kept
			"Name files, not folders, in the touches you write for the story and for each of its tasks: keep a folder touch only where the story may add files there that no task can name yet, since a folder touch claims every file below it and, while the story is in progress, holds every ready story that touches one until a trial merge of its branch at that story's base is clean; record each folder touch you kept, and why, under the story's ### Planning heading",
			// S-0468 (ADR-0188): flai refuses the folder touches it asks against
			"flai refuses the folder touches this asks you not to write, writing nothing: a task's always, and a story's unless the story's Notes name the folder under ### Planning, which one item_edit may add with the touch (ADR-0188)",
			// S-0551 (ADR-0230): after names a story whose output this one reads, with the reason in its Notes
			"Name in a story's after only a story whose output it reads: a file, a command, a schema, or a decision the named story writes and this one builds on",
			"Give the reason in the story's Notes under ### Planning, naming that story by its ID and what this one reads from it; flai check warns of an after the Notes do not name (wip.after-reason)",
			"Never name one for an order of preference, which the pull order sets, nor to keep two stories off one file, which a trial merge judges (ADR-0230)",
			"Run flai forecast S-0208 and flai cod S-0208",
			"Review each figure, adjust it where you have a reason and state the reason",
			"write the touches, the forecast (duration, delivery, and basis), and the cost of delay value through flai: item_edit, or flai edit and flai touches",
			"In the story's Notes, under a ### Planning heading that is yours to rewrite, record where each touch came from (declared, co-change, design, or layout) and why each figure stands or was adjusted, and leave the rest of the Notes as it was. If it has no tasks",
			"Make each task you write pass flai check --strict and the markdown lint",
			"Open one thread on S-0208 that summarises the plan",
			"End with a one-line summary that names by ID the tasks you created and the tasks you revisited: flai serve logs",
		}},
	} {
		p := mustPrompt(t, planReq(c.id, nil))
		for _, w := range append(common(c.id, c.flag), c.want...) {
			if !strings.Contains(p, w) {
				t.Errorf("%s: prompt lacks %q:\n%s", c.id, w, p)
			}
		}
		for _, never := range []string{"flai stream open", "flai move", "worktree", "work story", "publish", "accepted change it needs on main", "their order (their after)"} {
			if strings.Contains(p, never) {
				t.Errorf("%s: the planner's prompt says %q:\n%s", c.id, never, p)
			}
		}
	}
	if p := mustPrompt(t, planReq("S-0208", nil)); strings.Contains(p, "draft the stories") || strings.Contains(p, "split, merge, add, or drop") {
		t.Errorf("a story's planner is told to plan an epic's stories:\n%s", p)
	}
}

// S-0524, ADR-0222, S-1063: the planner started again for a reply on a
// thread since the item was planned before, whether the orchestrator asked
// for it or flai serve started it on the reply, is told so in its first
// paragraph, in place of the operator's asking, naming neither who replied
// nor who asked; it reads the thread with thread_get, plans what the replies
// ask for, and when they ask for no change says so and ends. The rest of its
// prompt is the operator's run's, and the operator's run is told as before
// that the operator asked.
func TestThePlannerAskedForAgainIsToldTheThread(t *testing.T) {
	for _, id := range []string{"E-0024", "S-0419"} {
		asked := mustPrompt(t, planReq(id, nil))
		r := planReq(id, nil)
		r.AskedOn = "TH-0579"
		again := mustPrompt(t, r)
		first := "You are planner-" + id + ", the planner, started by flai serve on this host "
		if want := first + "because the operator asked for " + id + " to be planned, in the project at /p/flow.\n\n"; !strings.HasPrefix(asked, want) {
			t.Errorf("%s: the operator's run does not begin %q:\n%s", id, want, asked)
		}
		for _, never := range []string{"TH-0579", "thread_get", "planned again", "has had a reply", "the orchestrator"} {
			if strings.Contains(asked, never) {
				t.Errorf("%s: the operator's run says %q:\n%s", id, never, asked)
			}
		}
		want := first + "in the project at /p/flow, to plan " + id + " again: it was planned before, and TH-0579 has had a reply since " + id + " was last planned. " +
			"Read TH-0579 with the flai MCP tool thread_get (flai thread show TH-0579 on the host) and plan what the replies since then ask for, drafting the additions and revisiting the rest as design/conventions/strategic-agents.md says. " +
			"If they ask for no change to the plan, say so in your one-line summary and end.\n\n"
		if !strings.HasPrefix(again, want) {
			t.Errorf("%s: the run asked for again does not begin %q:\n%s", id, want, again)
		}
		paragraph, _, _ := strings.Cut(again, "\n\n")
		for _, never := range []string{"because the operator asked", "the orchestrator asked", "the operator wrote"} {
			if strings.Contains(paragraph, never) {
				t.Errorf("%s: the run asked for again says %q:\n%s", id, never, paragraph)
			}
		}
		_, restAsked, _ := strings.Cut(asked, "\n\n")
		_, restAgain, _ := strings.Cut(again, "\n\n")
		if restAgain != restAsked {
			t.Errorf("%s: the rest of the prompt differs from the operator's run's:\n%s\n---\n%s", id, restAgain, restAsked)
		}
	}
}

// S-0255: a story's planner drafts its tasks into the backlog in layers, or
// revisits the open ones without cancelling or rewriting them unasked, sums
// up the plan in one thread, and names the tasks it created and revisited in
// the summary flai serve logs. An epic's planner drafts the tasks of each
// story it drafts in the same words (S-0300), but is told nothing of
// revisiting a story's tasks or of the story's own thread and summary.
func TestAStorysPlannerDraftsAndRevisitsItsTasks(t *testing.T) {
	shared := []string{
		"draft the tasks that deliver its outcome, each with ## Work and ## Done when in its body, a nature, tags, touches (the paths it changes), and after (the tasks of the story it waits for)",
		"so that they form layers as work-management.md says",
		"create each in the backlog with the flai MCP tool item_new, type task and parent the story, or flai task new",
		"Tasks carry no topics: when a task reaches a topic the story lacks, add the topic to the story",
		"Make each task you write pass flai check --strict and the markdown lint: flai refuses one that does not, so fix what the refusal names",
	}
	storyOnly := []string{
		"If it has no tasks, draft the tasks that deliver its outcome",
		"If it has tasks, revisit each one not done or cancelled against the story's outcome: re-enrich its touches and after with item_edit, create the tasks the outcome still lacks",
		"propose in the plan's thread any task you would split, merge, or drop",
		"Never cancel a task, or rewrite the title, Work, or Done when of a task you did not write, without asking on that thread",
		"Open one thread on S-0255 that summarises the plan",
		"In the plan's thread, name the tasks, their order and layers, and the assumptions you made",
		"End with a one-line summary that names by ID the tasks you created and the tasks you revisited",
	}
	p := mustPrompt(t, planReq("S-0255", nil))
	for _, w := range append(slices.Clone(shared), storyOnly...) {
		if !strings.Contains(p, w) {
			t.Errorf("a story's planner prompt lacks %q:\n%s", w, p)
		}
	}
	e := mustPrompt(t, planReq("E-0016", nil))
	for _, w := range shared {
		if !strings.Contains(e, w) {
			t.Errorf("an epic's planner is not told %q:\n%s", w, e)
		}
	}
	for _, w := range storyOnly {
		if strings.Contains(e, w) {
			t.Errorf("an epic's planner is told %q:\n%s", w, e)
		}
	}
}

// baselineAgent is the --agents definition flai generates from the baseline
// role file of role, with model over the file's, as it reads back from JSON.
func baselineAgent(t *testing.T, role, model string) map[string]any {
	t.Helper()
	f, ok := roles.BaselineFor("design", role)
	if !ok {
		t.Fatalf("no baseline role %s", role)
	}
	g, err := roles.Generate(f)
	if err != nil {
		t.Fatal(err)
	}
	js, err := json.Marshal(g.Agent(model))
	if err != nil {
		t.Fatal(err)
	}
	var out map[string]any
	if err := json.Unmarshal(js, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

// S-0208, S-0553: claude-code runs the planner's session as the definition
// flai generates from its role file, passed with --agents beside the
// explorer and the verifier, with the planner's model over the file's, and
// tells it its role and item in its environment; a project with no
// .claude/agents/planner.md starts it; what is not a planner's request is
// refused.
func TestClaudeCodeStartsThePlanner(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, ".claude", "agents")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, def := range map[string]string{
		"explorer": "---\nname: explorer\ndescription: Searches.\ntools: Read\nmodel: haiku\n---\n\nYou are the explorer.\n",
		"verifier": "---\nname: verifier\ndescription: Runs the checks.\ntools: Read, Bash\nmodel: sonnet\n---\n\nYou are the verifier.\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name+".md"), []byte(def), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	r := planReq("E-0016", &manifest.Agent{Harness: ClaudeCode, Model: "claude-opus-5-5", Roles: map[string]manifest.Role{
		"explore": {Model: "claude-haiku-4-5"},
		"verify":  {Model: "claude-sonnet-5"},
	}})
	r.Root = root
	st, err := (claudeCode{}).Start(r, Host{})
	if err != nil {
		t.Fatal(err)
	}
	if p := st.Argv[2]; !strings.Contains(p, "asked for E-0016 to be planned") || !strings.Contains(p, "--role plan --epic E-0016") {
		t.Errorf("prompt: %s", p)
	}
	for flag, want := range map[string]string{"--agent": "planner", "--model": "claude-opus-5-5", "--name": "flow plan E-0016"} {
		if got := after(st.Argv, flag); got != want {
			t.Errorf("%s = %q, want %q (%q)", flag, got, want, st.Argv)
		}
	}
	var agents map[string]map[string]any
	if err := json.Unmarshal([]byte(after(st.Argv, "--agents")), &agents); err != nil {
		t.Fatalf("--agents: %v in %v", err, st.Argv)
	}
	for def, want := range map[string]string{"planner": "claude-opus-5-5", "explorer": "claude-haiku-4-5", "verifier": "claude-sonnet-5"} {
		if got := agents[def]; got["model"] != want || got["prompt"] == "" || got["name"] != nil {
			t.Errorf("%s: %v", def, got)
		}
	}
	if want := baselineAgent(t, "plan", "claude-opus-5-5"); !reflect.DeepEqual(agents["planner"], want) {
		t.Errorf("planner: %v, want the baseline role file's %v", agents["planner"], want)
	}
	if i, j := slices.Index(st.Argv, "--agent"), slices.Index(st.Argv, "--permission-mode"); i < 0 || j < i {
		t.Errorf("--agent comes before the operator's arguments: %v", st.Argv)
	}
	// the planner has flai's permission handler too, which denies anything
	// outside a story's worktree (S-0257)
	if got := after(st.Argv, "--permission-prompt-tool"); got != PermissionPromptTool {
		t.Errorf("planner: --permission-prompt-tool = %q (%v)", got, st.Argv)
	}
	if want := []string{"FLAI_ROLE=plan", "FLAI_ITEM=E-0016"}; !slices.Equal(st.Env, want) {
		t.Errorf("env %q, want %q", st.Env, want)
	}
	// the project's settings have flai guard judge the planner's file edits
	if slices.Contains(st.Argv, "--settings") {
		t.Errorf("a planner run is passed --settings: %v", st.Argv)
	}

	// a planner's agent with no model and no roles, in a project with no
	// .claude folder: the file's model, inherit, left to the session, and the
	// planner alone
	plain := planReq("S-0208", &manifest.Agent{Harness: ClaudeCode})
	plain.Root = t.TempDir()
	st, err = (claudeCode{}).Start(plain, Host{})
	if err != nil {
		t.Fatal(err)
	}
	agents = nil
	if err := json.Unmarshal([]byte(after(st.Argv, "--agents")), &agents); err != nil || len(agents) != 1 || !reflect.DeepEqual(agents["planner"], baselineAgent(t, "plan", "")) {
		t.Errorf("--agents %v: %v", agents, err)
	}
	if _, ok := agents["planner"]["model"]; ok {
		t.Errorf("an inherited model is passed: %v", agents["planner"])
	}
	if slices.Contains(st.Argv, "--model") || !slices.Contains(st.Env, "FLAI_ITEM=S-0208") {
		t.Errorf("argv %q, env %q", st.Argv, st.Env)
	}

	// a story's agent is not the planner
	story := req(&manifest.Agent{Harness: ClaudeCode})
	story.Root = root
	if st, _ := (claudeCode{}).Start(story, Host{}); slices.Contains(st.Argv, "--agent") || slices.Contains(st.Argv, "--settings") || st.Env != nil {
		t.Errorf("a story's agent: argv %q, env %q", st.Argv, st.Env)
	}

	bad := map[string]Request{}
	for want, mod := range map[string]func(*Request){
		`flai cannot start an agent in role "review"`: func(r *Request) { r.Role = "review" },
		"was given story S-0104 to work":              func(r *Request) { r.Story = "S-0104" },
		`"T-0784" is neither`:                         func(r *Request) { r.Item = "T-0784" },
		`"" is neither`:                               func(r *Request) { r.Item = "" },
		"only the analyzer takes a focus":             func(r *Request) { r.Focus = "risk" },
	} {
		x := planReq("E-0016", nil)
		x.Root = root
		mod(&x)
		bad[want] = x
	}
	for want, x := range bad {
		if _, err := (claudeCode{}).Start(x, Host{}); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%+v: %v, want %q", x, err, want)
		}
		if _, err := (command{}).Start(x, Host{Program: "run"}); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("command %+v: %v, want %q", x, err, want)
		}
	}

	// the operator's command is told the role and the item, with no prompt
	cmd, err := (command{}).Start(planReq("E-0016", nil), Host{Program: "run-agent", Args: []string{"{story}"}})
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"run-agent", ""}; !slices.Equal(cmd.Argv, want) {
		t.Errorf("argv %q, want %q", cmd.Argv, want)
	}
	if !slices.Contains(cmd.Env, "FLAI_ROLE=plan") || !slices.Contains(cmd.Env, "FLAI_ITEM=E-0016") {
		t.Errorf("command env: %q", cmd.Env)
	}
}

// S-0419, S-0553: the planner's definition is the one flai generates from
// the role file a built-in role runs from: its description and tools, and
// its body as its prompt, the text a project writes below the marker
// included and the marker left out, while its start prompt stays as it was;
// given none, the baseline flai carries. A project's .claude/agents/
// planner.md, with another description, tools, and prompt, is ignored.
func TestClaudeCodeGivesTheBuiltinRoleItsRoleFilesDefinition(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, ".claude", "agents")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	def := "---\nname: planner\ndescription: Plans one item.\ntools: Read, mcp__flai__item_new\nmodel: haiku\n---\n\nYou are the planner.\n"
	if err := os.WriteFile(filepath.Join(dir, "planner.md"), []byte(def), 0o644); err != nil {
		t.Fatal(err)
	}
	f, ok := roles.BaselineFor("design", "plan")
	if !ok {
		t.Fatal("no baseline planner")
	}
	const addition = "- Name a reviewer for each task you draft."
	f.Body = strings.TrimRight(f.Body, "\n") + "\n\n" + addition + "\n"
	f.Definition.Description = "Plans this project's items."
	f.Definition.Tools = []string{"Read", "mcp__flai__item_edit"}
	definitionOf := func(r Request) (map[string]any, string) {
		t.Helper()
		r.Root = root
		st, err := (claudeCode{}).Start(r, Host{})
		if err != nil {
			t.Fatal(err)
		}
		var agents map[string]map[string]any
		if err := json.Unmarshal([]byte(after(st.Argv, "--agents")), &agents); err != nil {
			t.Fatalf("--agents: %v in %v", err, st.Argv)
		}
		return agents["planner"], st.Argv[2]
	}

	plain, start := definitionOf(planReq("E-0016", nil))
	if want := baselineAgent(t, "plan", ""); !reflect.DeepEqual(plain, want) {
		t.Errorf("with no role file, the definition is not the baseline's: %v, want %v", plain, want)
	}
	r := planReq("E-0016", nil)
	r.Builtin = &f
	got, withFile := definitionOf(r)
	prompt, _ := got["prompt"].(string)
	if !strings.Contains(prompt, addition) || !strings.HasPrefix(prompt, strings.TrimSpace(strings.SplitN(f.Body, "\n\n", 2)[0])) || strings.Contains(prompt, roles.Marker) {
		t.Errorf("prompt is not the role file's body with its addition and without the marker:\n%s", prompt)
	}
	if got["description"] != "Plans this project's items." || !reflect.DeepEqual(got["tools"], []any{"Read", "mcp__flai__item_edit"}) {
		t.Errorf("description or tools are not the role file's: %v", got)
	}
	if _, ok := got["model"]; ok {
		t.Errorf("the .claude/agents file's model is passed: %v", got)
	}
	if withFile != start {
		t.Errorf("the start prompt changed with the role file:\n%s\nwas:\n%s", withFile, start)
	}
}

// S-0554, ADR-0250 §1: a project changes what its planner is told with no
// change to flai. The planner file under its design folder, read as flai
// serve reads it (roles.Builtin), ends the start prompt with its Start
// prompt section below the marker, rendered over the run's fields, which the
// definition's prompt does not carry; its own start replaces the baseline's;
// and a start that does not render stops the start, naming the file and
// flai check.
func TestAProjectsPlannerFileChangesItsStartPrompt(t *testing.T) {
	baseline, err := os.ReadFile(filepath.Join("..", "roles", "baseline", "planner.md"))
	if err != nil {
		t.Fatal(err)
	}
	fm, body, ok := strings.Cut(string(baseline), "\nstart: |\n")
	_, body, found := strings.Cut(body, "\n---\n")
	if !ok || !found {
		t.Fatal("the baseline planner has no start field ending its front matter")
	}
	withStart := func(start string) string { return fm + "\nstart: |\n" + start + "\n---\n" + body }
	// start starts the planner on S-0208 in a project whose planner file is
	// file, returning the start prompt and the definition's prompt, and the
	// start prompt flai gives a project with no file.
	start := func(t *testing.T, file string) (got, def, plain string, err error) {
		t.Helper()
		root := t.TempDir()
		dir := filepath.Join(root, "design", "workflows", "roles")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "planner.md"), []byte(file), 0o644); err != nil {
			t.Fatal(err)
		}
		f, fromBaseline, err := roles.Builtin(root, "design", "planner")
		if err != nil || fromBaseline {
			t.Fatalf("the project's planner file is not read: %v, from the baseline %v", err, fromBaseline)
		}
		r := planReq("S-0208", nil)
		r.Root = root
		plain = mustPrompt(t, r)
		r.Builtin = &f
		st, err := (claudeCode{}).Start(r, Host{})
		if err != nil {
			return "", "", plain, err
		}
		var agents map[string]map[string]any
		if err := json.Unmarshal([]byte(after(st.Argv, "--agents")), &agents); err != nil {
			t.Fatalf("--agents: %v in %v", err, st.Argv)
		}
		def, _ = agents["planner"]["prompt"].(string)
		return st.Argv[2], def, plain, nil
	}

	got, _, plain, err := start(t, string(baseline))
	if err != nil || got != plain {
		t.Errorf("the baseline's own file changes the start prompt: %v\n%s\nwas:\n%s", err, got, plain)
	}

	added := strings.TrimRight(string(baseline), "\n") + "\n\n" + roles.StartHeading + "\n\nWhen you plan {{.Item}}, name a reviewer for each task you draft.\n"
	got, def, plain, err := start(t, added)
	if want := plain + "\n\nWhen you plan S-0208, name a reviewer for each task you draft."; err != nil || got != want {
		t.Errorf("the additions do not end the start prompt: %v\n%s\nwant:\n%s", err, got, want)
	}
	if strings.Contains(def, "name a reviewer") || strings.Contains(def, roles.StartHeading) {
		t.Errorf("the definition's prompt carries the start prompt's additions:\n%s", def)
	}

	got, _, _, err = start(t, withStart("  You are {{.Name}}: plan {{.Item}}, a {{.Kind}}, in {{.Root}}."))
	if err != nil || !strings.HasPrefix(got, "You are planner-S-0208: plan S-0208, a story, in ") || strings.Contains(got, "Plan S-0208, and nothing else") {
		t.Errorf("the file's own start does not replace the baseline's: %v\n%s", err, got)
	}

	_, _, _, err = start(t, withStart("  Plan {{.Itme}}."))
	if err == nil || !strings.Contains(err.Error(), "design/workflows/roles/planner.md") || !strings.Contains(err.Error(), "Itme") || !strings.Contains(err.Error(), "flai check") {
		t.Errorf("a start that does not render: %v, want an error naming the file, the field, and flai check", err)
	}
}

func orchestrateReq(a *manifest.Agent) Request {
	return Request{Role: "orchestrate", Root: "/p/flow", Project: "flow", Agent: a, Name: "orchestrator", Flai: "/usr/local/bin/flai"}
}

// S-0218: the orchestrator is asked to keep the project's work moving within
// the operator's permissions, with flai's figures, logging each decision;
// never to edit a file, work a story, or work around flai guard.
func TestTheOrchestratorsPromptKeepsWorkMovingWithinItsPermissions(t *testing.T) {
	p := mustPrompt(t, orchestrateReq(nil))
	for _, w := range []string{
		"You are orchestrator, the orchestrator, started on this host for the project at /p/flow with no reasons",
		"as design/conventions/strategic-agents.md says under As the orchestrator",
		"flai prime --role orchestrate (or the flai MCP tool prime with role orchestrate)",
		"A brief is not the document", "doc_get and its heading", "doc_search",
		"Call the flai MCP tool inbox, and read the board with the flai MCP tool board",
		"to the explorer with the Agent tool",
		"Act only within the permissions the operator sets in system-flow.yaml under orchestration.permissions, each off by default, and by its policy, orchestration.policy",
		"with the flai MCP tool plan, only while plan_backlog_epics is on", "only while finalize_drafts is on", "only while promote_to_ready is on",
		"only while order_ready is on", "only as answer_threads says", "only while accept_reviews is on", "publish a release only while publish is on",
		"if a permission is unclear, ask; do not act",
		"never do the arithmetic yourself",
		"flai order --by (the flai MCP tool order_by_policy)", "flai promote --candidates (promote_candidates)", "flai release --evaluate (release_evaluate)",
		"Log each action when you have taken it with the flai MCP tool activity_log, kind orchestrator: what you did, to which item, why, and the policy figure that justified it",
		"write only through flai",
		"Never edit code or documents, and never work a story yourself",
		"flai guard refuses a call outside your permissions and names the permission it needs: never work around a refusal",
		"When a decision needs the operator, ask with the flai MCP tool thread_open on the item it concerns, or, when that is done, cancelled, or archived, on the document the answer would change or on system-flow.yaml, since no thread opens on a finished item, your recommended answer first",
	} {
		if !strings.Contains(p, w) {
			t.Errorf("the orchestrator's prompt lacks %q:\n%s", w, p)
		}
	}
	// it names a story's worktree only to hand it to the verifier (S-0221)
	for _, never := range []string{"flai stream open", "flai stream sync", "flai move", "Work it in the worktree", "As the planner", "End with"} {
		if strings.Contains(p, never) {
			t.Errorf("the orchestrator's prompt says %q:\n%s", never, p)
		}
	}
}

// ADR-0209 §3, §4: the orchestrator's prompt says flai serve started it for
// the reasons it lists, one a markdown list item, while the orchestrate host
// action is on, and tells it to act on each, log each action, and end, as
// wait_for_events tells it once its reasons are done; with no reasons, a run
// by hand, it looks at the inbox and the board once and ends. It is no
// longer told to hold wait_for_events and run without ending.
func TestTheOrchestratorsPromptListsItsReasonsAndEnds(t *testing.T) {
	r := orchestrateReq(nil)
	r.Reasons = []string{"moved S-0123 to review: Add the thing", "asked: the operator asked"}
	withNone := mustPrompt(t, orchestrateReq(nil))
	for name, c := range map[string]struct {
		p    string
		want []string
	}{
		"with reasons": {mustPrompt(t, r), []string{
			"You are orchestrator, the orchestrator, started by flai serve on this host for the project at /p/flow, while the orchestrate host action is on, for the reasons listed here:\n\n- moved S-0123 to review: Add the thing\n- asked: the operator asked\n\nKeep the project's work moving",
			"Act on each reason listed above, log each action, then end: flai serve starts you again when there is more.",
		}},
		"with none": {withNone, []string{
			"started on this host for the project at /p/flow with no reasons, as a run by hand is: look at the inbox and the board once, act on what they show, and then end.\n\nKeep the project's work moving",
			"Act on what the inbox and the board show, once, log each action, then end: flai serve starts you again when there is more.",
		}},
	} {
		for _, w := range append(c.want, "The flai MCP tool wait_for_events answers you end: true, why: reasons done, once your reasons are done: end then.") {
			if !strings.Contains(c.p, w) {
				t.Errorf("%s: the orchestrator's prompt lacks %q:\n%s", name, w, c.p)
			}
		}
		for _, never := range []string{"Repeat without ending", "Then hold the flai MCP tool wait_for_events", "for as long as the orchestrate host action is on", "because the operator turned on the orchestrate host action"} {
			if strings.Contains(c.p, never) {
				t.Errorf("%s: the orchestrator's prompt still says %q:\n%s", name, never, c.p)
			}
		}
	}
	if strings.Contains(withNone, "started by flai serve") || strings.Contains(withNone, "reasons listed here") {
		t.Errorf("a run with no reasons is told it has some:\n%s", withNone)
	}
}

// ADR-0217 §6: when flai serve gives each reason the form prime takes, the
// orchestrator's prompt writes each beside its line and tells it to prime
// with them, each once, as flai prime --reason flags and as MCP prime's
// reasons, reading every part, in place of the general pack's sentence.
func TestTheOrchestratorsPromptPrimesWithItsReasons(t *testing.T) {
	r := orchestrateReq(nil)
	r.Reasons = []string{"thread TH-0007 awaits the orchestrator: A question", "moved S-0123 to review: Add the thing", "ready-empty: the ready column holds 1, below the in-progress room", "reordered: the pull order changed"}
	r.PrimeReasons = []string{"thread:TH-0007", "review:S-0123", "ready", "ready"}
	p := mustPrompt(t, r)
	for _, w := range []string{
		"for the reasons listed here, each with the form flai prime takes it in:\n\n- thread TH-0007 awaits the orchestrator: A question (prime: thread:TH-0007)\n- moved S-0123 to review: Add the thing (prime: review:S-0123)\n- ready-empty: the ready column holds 1, below the in-progress room (prime: ready)\n- reordered: the pull order changed (prime: ready)\n\nKeep the project's work moving",
		`Prime your session with flai prime --role orchestrate --reason thread:TH-0007 --reason review:S-0123 --reason ready (or the flai MCP tool prime with role orchestrate and reasons ["thread:TH-0007", "review:S-0123", "ready"]), reading every part.`,
		"with the sections those reasons do not need left out, and per reason what it needs: the thread and its item, the story in review and its last flai verify result, the plan, the draft, the release figures, or the board",
		"ranked against the reasons' threads (ADR-0217)",
		"doc_search", "doc_get and its heading",
		"Act on each reason listed above",
	} {
		if !strings.Contains(p, w) {
			t.Errorf("the orchestrator's prompt lacks %q:\n%s", w, p)
		}
	}
	for _, never := range []string{"flai prime --role orchestrate (or", "briefs the design your role's topic selects", "--reason ready --reason ready"} {
		if strings.Contains(p, never) {
			t.Errorf("the orchestrator's prompt for reasons with forms says %q:\n%s", never, p)
		}
	}
	// a reason with no form, asked here, and so no forms: the general pack
	r.Reasons, r.PrimeReasons = []string{"moved S-0123 to review: Add the thing", "asked: the operator asked"}, nil
	p = mustPrompt(t, r)
	for _, w := range []string{
		"for the reasons listed here:\n\n- moved S-0123 to review: Add the thing\n- asked: the operator asked\n\n",
		"Prime your session with flai prime --role orchestrate (or the flai MCP tool prime with role orchestrate), which prints the conventions you work by, briefs the design your role's topic selects",
	} {
		if !strings.Contains(p, w) {
			t.Errorf("without forms, the orchestrator's prompt lacks %q:\n%s", w, p)
		}
	}
	if strings.Contains(p, "--reason") || strings.Contains(p, "(prime: ") {
		t.Errorf("without forms, the orchestrator's prompt names some:\n%s", p)
	}
}

// ADR-0217 §6: forms for prime that are not one for each reason are
// refused, since the prompt writes each beside its line.
func TestTheOrchestratorTakesOneFormForEachReason(t *testing.T) {
	r := orchestrateReq(nil)
	r.Reasons, r.PrimeReasons = []string{"moved S-0123 to review: Add the thing", "reordered: the pull order changed"}, []string{"review:S-0123"}
	if _, err := roleEnv(r); err == nil || !strings.Contains(err.Error(), "1 forms for prime for 2 reasons") {
		t.Errorf("roleEnv with 1 form for 2 reasons: %v", err)
	}
	r.PrimeReasons = []string{"review:S-0123", "ready"}
	env, err := roleEnv(r)
	if err != nil || !slices.Contains(env, ReasonsEnv+"=moved S-0123 to review: Add the thing\nreordered: the pull order changed") {
		t.Errorf("roleEnv with a form for each reason: %q, %v", env, err)
	}
}

// S-0229: the orchestrator is told that the operator may change its
// permissions, policy, and release policy while it runs, that it reads them
// again before each decision, and that the guard's verdict on a call holds.
// No other agent is told it.
func TestTheOrchestratorsPromptSaysItsPermissionsMayChangeWhileItRuns(t *testing.T) {
	const w = "The operator may change your permissions, your policy, and the release policy, orchestration.release, while you run: read them again in system-flow.yaml in the main checkout before each decision rather than keep what you read at the start, and when flai guard's verdict on a call differs from what you read, the guard's verdict holds"
	if p := mustPrompt(t, orchestrateReq(nil)); !strings.Contains(p, w) {
		t.Errorf("the orchestrator's prompt lacks %q:\n%s", w, p)
	}
	others := map[string]string{"a story's agent": mustPrompt(t, req(nil)), "an epic's planner": mustPrompt(t, planReq("E-0016", nil)), "a story's planner": mustPrompt(t, planReq("S-0208", nil))}
	for who, o := range others {
		if strings.Contains(o, "The operator may change your permissions") {
			t.Errorf("%s's prompt says its permissions may change while it runs:\n%s", who, o)
		}
	}
}

// S-0219: the orchestrator is told, for each of plan_backlog_epics,
// finalize_drafts, promote_to_ready, and order_ready, which flai command
// gives it the work and what it does with it; to log each action with the
// policy figure that justified it; and that a refusal ends the attempt,
// which it logs and does not retry until something changes.
func TestTheOrchestratorsPromptSaysWhatEachPermissionDoes(t *testing.T) {
	p := mustPrompt(t, orchestrateReq(nil))
	for _, w := range []string{
		// plan_backlog_epics
		"While plan_backlog_epics is on for an epic, or plan_backlog_stories for a story, flai serve itself starts the planner, one at a time, for each one flai plan --candidates lists as lacking a plan: leave those to it",
		// finalize_drafts
		"While finalize_drafts is on, run flai promote --drafts",
		"finalize a draft it lists as complete, and whose criteria, touches, forecast, and value you judge consistent, with the flai MCP tool item_edit giving only its id and draft false",
		"for any other draft, open one thread on the story saying what it lacks or what is inconsistent, once, and leave the draft as it is",
		// promote_to_ready
		"While promote_to_ready is on, run flai promote --candidates and move its candidates to ready in its order with the flai MCP tool item_move while the ready column's limit has room",
		"never a draft, and never a held story",
		// order_ready
		"While order_ready is on, run flai order --by <policy> --apply, with the policy orchestration.policy names, after each change to the ready column, yours or another's",
		"it keeps in place a story placed by hand within the last day",
		"Never place a story by hand yourself",
		// the figures, the log, and a refusal
		"the epics to plan from flai plan --candidates", "the drafts complete enough to finalize from flai promote --drafts",
		"the policy figure that justified it, as flai gave it: the story's value, its value over its duration, its forecast, or the candidate's rank",
		"A refusal from flai guard or from flai ends that attempt: log it with activity_log, with the refusal, and do not try it again until something it depends on changes",
	} {
		if !strings.Contains(p, w) {
			t.Errorf("the orchestrator's prompt lacks %q:\n%s", w, p)
		}
	}
}

// S-0220, ADR-0181: the orchestrator is told what to do with the threads
// inbox marks awaiting "operator", which it lists in the orchestrator's role
// without all, under each value of answer_threads, which it reads afresh since
// the operator may change it while it runs: nothing while it is off, a
// sourced recommendation while it is recommend, and while it is autonomous
// a sourced answer, or a recommendation escalating to the operator when no
// source settles the question or it asks for the operator's judgement. Its
// pack carries the digest's answers ranked against those threads, and it
// cites an entry that answers one as the source, by its path and its
// D-nnnn (ADR-0194). It never resolves a thread it did not open, answers its
// own, or confirms a recommendation. No other agent is told any of it.
func TestTheOrchestratorsPromptSaysWhatToDoWithThreads(t *testing.T) {
	rules := map[string][]string{
		"each value": {
			"Reply on threads only as answer_threads says, and read it in system-flow.yaml in the main checkout each time before you act on threads: the operator may change it while you run",
			"Take from inbox the threads it marks awaiting \"operator\", which it lists in your role without all true, leaving out the threads you opened, those whose last entry is yours, those whose pending_recommendation is not null, and those whose last entry is by neither a story's agent nor a planner, such as flai serve's notices",
			"thread_reply logs the reply and its source in your decision log",
			"Never resolve a thread you did not open, but a story's planner's while plan_backlog_stories is on, never answer a thread you opened, and never confirm a recommendation: the operator does",
		},
		"off": {"While answer_threads is off, leave them alone"},
		"recommend": {
			"While it is recommend, reply to each with the flai MCP tool thread_reply, recommendation true, and a source: the ADR, design section, or convention your answer rests on, as <path> or <path>#<heading>, read with doc_get first",
		},
		"a digest entry": {
			"loads the digest's answers and recommendations ranked against the threads awaiting the operator (ADR-0194)",
			"When a digest entry in your pack answers a thread's question, it is the answer the operator gave last time: cite it, with the entry's path, design/digest/D-nnnn-<slug>.md, as the source, and name its D-nnnn in the reply",
		},
		"autonomous": {
			"While it is autonomous, answer with thread_reply and a source when a source settles the question",
			"post a recommendation instead, citing what it draws on, which escalates it to the operator, when no source settles it, or when it asks for the operator's judgement: a decision not yet recorded, a change of scope, or money, such as a cost of delay input, an estimate, or spend",
		},
	}
	p := mustPrompt(t, orchestrateReq(nil))
	others := map[string]string{"a story's agent": mustPrompt(t, req(nil)), "an epic's planner": mustPrompt(t, planReq("E-0016", nil)), "a story's planner": mustPrompt(t, planReq("S-0208", nil))}
	for value, ws := range rules {
		for _, w := range ws {
			if !strings.Contains(p, w) {
				t.Errorf("the orchestrator's prompt lacks, for %s, %q:\n%s", value, w, p)
			}
			for who, o := range others {
				if strings.Contains(o, w) {
					t.Errorf("%s's prompt says %q", who, w)
				}
			}
		}
	}
	for who, o := range others {
		if strings.Contains(o, "answer_threads") || strings.Contains(o, "pending_recommendation") {
			t.Errorf("%s's prompt names answer_threads or pending_recommendation:\n%s", who, o)
		}
	}
}

// ADR-0206, I-0195: the orchestrator marks a recommendation on money or a
// change to the host operator_only, and, since ADR-0345 and I-0441, one whose
// act only the operator can carry out, such as an edit of a setting in
// system-flow.yaml that is the operator's, or one in which it changes nothing
// itself and asks the operator to act. It is told that while
// orchestration.permissions.confirm_after is set flai serve confirms its
// other recommendations on a thread a story's agent or a planner opened, so
// it recommends there only what it would stand behind as the answer. The
// paragraph is there whatever the permissions, which the orchestrator reads
// afresh. No other agent is told it.
func TestTheOrchestratorsPromptMarksARecommendationForTheOperatorAlone(t *testing.T) {
	wants := []string{
		"Wherever you post a recommendation, under answer_threads or plan_backlog_stories, give thread_reply operator_only true with it when it is about money, such as spend, a paid service, or a price, or about a change to the host, such as installing or upgrading software, configuration outside the repository, or credentials: that answer is the operator's alone.",
		"While orchestration.permissions.confirm_after is set and the delegate host action is off, flai serve confirms your other recommendations on a thread a story's agent or a planner opened once they have waited that long with no answer from the operator.",
		"Mark it so too when its act is one only the operator can carry out, one that neither you nor the asking agent will make once it is confirmed: a setting in system-flow.yaml that is the operator's, such as analysis, an agent, a permission, or a host action, a settings page, a login, a purchase, or anything outside the repository.",
		"A recommendation in which you change nothing yourself and ask the operator to act is one of these.",
		"Recommend only an answer you would stand behind as the answer (ADR-0206, ADR-0345, ADR-0433).",
		// ADR-0433 §§ 6, 7, 8: while the delegate is on
		"While that action is on, flai serve confirms none: the delegate decides in the operator's place, and your mark then says that the act is the operator's to carry out, and not that the decision is.",
		"Never answer a thread that needs a credential, whatever answer_threads says: one where answering means giving, creating, renewing, revoking, or widening a key, a token, a password, or a login, as needs_credential in thread_get marks it. Using one the project already has is no such question.",
		"You may post a recommendation there, with operator_only true, and never write a credential on a thread.",
	}
	queued := orchestrateReq(nil)
	queued.Queue = true
	for name, r := range map[string]Request{"plain": orchestrateReq(nil), "with the merge queue": queued} {
		p := mustPrompt(t, r)
		for _, w := range wants {
			if !strings.Contains(p, w) {
				t.Errorf("%s: the orchestrator's prompt lacks %q:\n%s", name, w, p)
			}
		}
	}
	for who, o := range map[string]string{"a story's agent": mustPrompt(t, req(nil)), "an epic's planner": mustPrompt(t, planReq("E-0016", nil)), "a story's planner": mustPrompt(t, planReq("S-0208", nil))} {
		if strings.Contains(o, "give thread_reply operator_only") || strings.Contains(o, "confirm_after") {
			t.Errorf("%s's prompt tells it to mark a recommendation operator_only, or names confirm_after:\n%s", who, o)
		}
	}
}

// S-0523, ADR-0224, I-0187: while set_cost_of_delay is on, the orchestrator
// sets the cost of delay inputs the operator decided on a thread on the epic
// or open story it concerns, inputs alone, and no other agent is told it.
func TestTheOrchestratorsPromptSaysWhatSetCostOfDelayDoes(t *testing.T) {
	p := mustPrompt(t, orchestrateReq(nil))
	for _, w := range []string{
		"set on an epic or a story the cost of delay inputs the operator decided, with item_edit, only while set_cost_of_delay is on",
		"While set_cost_of_delay is on, set a cost of delay input the operator decided on a thread, as their answer or a recommendation they confirmed, on the epic or the story it concerns, while that is not done, cancelled, or archived, whether or not it or its epic has inputs",
		"giving the inputs only, revenue_per_week, penalty_per_week, or time_lost_per_cycle, never a value, a removal, or a figure of your own (ADR-0224)",
		"Log it with activity_log, naming the thread",
	} {
		if !strings.Contains(p, w) {
			t.Errorf("the orchestrator's prompt lacks %q:\n%s", w, p)
		}
	}
	others := map[string]string{"a story's agent": mustPrompt(t, req(nil)), "an epic's planner": mustPrompt(t, planReq("E-0016", nil)), "a story's planner": mustPrompt(t, planReq("S-0208", nil))}
	for who, o := range others {
		if strings.Contains(o, "set_cost_of_delay") {
			t.Errorf("%s's prompt says set_cost_of_delay", who)
		}
	}
}

// S-0328, ADR-0119, ADR-0366: while plan_backlog_stories is on, the
// orchestrator leaves the stories that lack a plan to flai serve, starts the
// planner for one planned before that the operator's words ask to change, and
// settles the threads a story's planner opens whatever
// answer_threads says: it approves a plan that fits, answers questions, and
// chooses a cost of delay input, the planner's recommended figure unless a
// reason favours an alternative, setting the inputs alone with item_edit;
// it replies, resolves, and logs each, and never confirms a recommendation.
// A cost of delay input is the operator's judgement under answer_threads
// save on a story planner's thread under this permission. No other agent is
// told any of it.
func TestTheOrchestratorsPromptSaysWhatPlanBacklogStoriesDoes(t *testing.T) {
	p := mustPrompt(t, orchestrateReq(nil))
	for _, w := range []string{
		// the permission
		"ask it to plan a backlog story, with plan, and settle the threads a story's planner opens, giving a backlog story its first cost of delay inputs with item_edit, only while plan_backlog_stories is on",
		"the epics to plan from flai plan --candidates, and after them the stories",
		// planning
		"plan_backlog_stories for a story, flai serve itself starts the planner",
		"start the planner with the flai MCP tool plan only when the operator's words there ask for a change to the plan, and for no other",
		// a story planner's threads
		"While plan_backlog_stories is on, settle the threads a story's planner opened, those whose opener is planner-S-nnnn, whatever answer_threads says",
		"Approve a plan whose tasks, touches, and figures fit the story: reply so with thread_reply, and resolve the thread with the flai MCP tool thread_resolve",
		"Answer its questions with thread_reply, with a source when one settles them",
		// a cost of delay question on a story that has left ready is resolved,
		// setting nothing and escalating nothing, whenever it was asked (I-0475)
		"A cost of delay orders only the stories that wait in the backlog and ready: read the story's status with item_get, and when it has left ready, as one in progress or in review has, answer a cost of delay question on it with thread_reply, saying the figure orders nothing now that the story is under way, and resolve the thread with thread_resolve, setting no input, whatever state the story was in when the planner asked",
		"For a cost of delay input it asks for on a story still in the backlog or ready, take the figure it recommends unless the thread or the story gives a reason for one of the alternatives it lists",
		"Set it with the flai MCP tool item_edit, cost_of_delay on the story, giving the inputs only, revenue_per_week, penalty_per_week, or time_lost_per_cycle, never a value and nothing else: the planner works the value out on its next run",
		"Then reply naming what you set, and resolve the thread",
		"Log each approval, answer, and cost of delay you set with activity_log",
		// on a story that waits, any input but a backlog story's first is the
		// operator's (S-0523); one on a story under way is not escalated (I-0475)
		"When a question asks for a change of scope or a decision not yet recorded, or, on a story still in the backlog or ready, for a cost of delay input other than a backlog story's first, while neither it nor its epic has any, post a recommendation instead, which escalates it to the operator, and leave the thread open",
		"Never confirm a recommendation: the operator does",
		"While plan_backlog_stories is off, a story's planner's threads are the operator's, as answer_threads says",
		// the exceptions to answer_threads
		"or money, such as a cost of delay input, an estimate, or spend, save the cost of delay inputs a story's planner asks for while plan_backlog_stories is on",
		"Never resolve a thread you did not open, but a story's planner's while plan_backlog_stories is on",
	} {
		if !strings.Contains(p, w) {
			t.Errorf("the orchestrator's prompt lacks %q:\n%s", w, p)
		}
	}
	// I-0475: TH-1445 asked S-0940's first input after it had moved to in
	// progress, and the orchestrator escalated it as one other than a backlog
	// story's first, holding S-0940 in review
	if strings.Contains(p, "or for a cost of delay input other than a backlog story's first") {
		t.Errorf("the orchestrator escalates a cost of delay question on a story under way:\n%s", p)
	}
	others := map[string]string{"a story's agent": mustPrompt(t, req(nil)), "an epic's planner": mustPrompt(t, planReq("E-0016", nil)), "a story's planner": mustPrompt(t, planReq("S-0208", nil))}
	for who, o := range others {
		for _, w := range []string{"plan_backlog_stories", "planner-S-nnnn", "thread_resolve"} {
			if strings.Contains(o, w) {
				t.Errorf("%s's prompt says %q", who, w)
			}
		}
	}
}

// S-0221, S-0270: while accept_reviews is on, the orchestrator reads the
// story's last flai verify result, or runs flai verify when it did not pass
// or is not at the branch's head, hands the worktree and the result to its
// verifier, which checks the diff against each criterion without running the
// suite, reads flai accept --dry-run's blockers at the commit verified, and accepts with --verified and evidence for every
// criterion, passed on standard input since it cannot write a file, logging
// the acceptance; otherwise it leaves the story in review and says on a
// thread what is missing. It never moves a story to done with item_move. It
// is told of dirty_main and own_thread_open, that a story flai accept sent
// back needs nothing more of it, and that it finishes an acceptance of its
// own that stopped (ADR-0189). No other agent is told any of it (ADR-0093).
func TestTheOrchestratorsPromptSaysHowItAcceptsAStory(t *testing.T) {
	p := mustPrompt(t, orchestrateReq(nil))
	for _, w := range []string{
		"While accept_reviews is on, take each story in review in turn",
		// flai verify at the branch's head
		"Verify it at the head of its branch, story/<S-nnnn>: read its last result with flai verify <S-nnnn> --last --json",
		"when it did not pass or its commit is not the branch's head (git rev-parse story/<S-nnnn>), ask flai serve for its close-out with the flai MCP tool verify",
		"When it starts a job instead, the verdict is not there yet: log that and leave the story in review for a later run",
		"A run that did not pass is a blocker",
		// the verifier
		"Then hand its worktree, /p/flow/.flai-cache/worktrees/<S-nnnn>, and that result to the verifier with the Agent tool",
		"it reads the result with flai verify <S-nnnn> --last rather than running the suite, checks the diff against each ticked acceptance criterion, naming for each the changed files that meet it, and names the commit it verified",
		// the preview
		"Call the flai MCP tool accept with the story, that commit as verified, and dry_run, and read the blockers in the preview it answers",
		// the acceptance and its evidence
		"A criterion the operator waived, as flai criteria list shows, stays unticked and needs no item in the evidence: it is no reason to leave the story in review, or to open a thread asking for a tick (ADR-0406)",
		"With no blocker and every ticked criterion matched to changed files, write the evidence, a Verdict: line from the verifier's report and one list item per ticked criterion, - <n>: <files>",
		"call accept with the story, the commit as verified, and the evidence: it runs flai accept --by orchestrator on the host, with the host's configuration, wherever you run (ADR-0278)",
		"Then log the acceptance with activity_log, naming the story and the commit",
		// what is missing
		"Otherwise leave the story in review, open a thread on it with the flai MCP tool thread_open saying what is missing, each blocker and each ticked criterion you could not check against the diff, unless a thread of yours on it says so already, and log that decision",
		"A commit added after the verifier's run makes flai refuse: verify again",
		// a dirty main, a thread of its own, a send back, a stopped
		// acceptance of its own (ADR-0189)
		"Files the main checkout has not committed stop nothing: flai commits those under wip, design, and the shared paths with the acceptance and leaves the rest out of it (ADR-0248), and the blocker dirty_main appears only while the story's change would overwrite one of the rest",
		"A thread you opened on the story or one of its tasks that nobody else wrote on is the blocker own_thread_open, apart from thread_open: once its concern is gone, resolve it with the flai MCP tool thread_resolve and a reason, then accept",
		"You accept on flai's blockers and the story's criteria: open a thread on a story in review only for a reason not to accept it, and resolve it with thread_resolve and a reason once that reason is gone",
		"When accept says it sent the story back, its rebase stopped on conflicts flai cannot settle: flai aborted the rebase, moved the story back to in-progress, and opened a thread on which flai serve starts the story's agent",
		"Log that with activity_log and do nothing more for the story: open no thread and move nothing",
		"When an acceptance of yours stops after its move to done, before its archive or its commit, call accept again with the story alone, no verified and no evidence",
		"one whose move to done anyone else made is the operator's to finish, and flai's refusal names who made it",
		"Never move a story to done with item_move, and never accept a story while accept_reviews is off",
	} {
		if !strings.Contains(p, w) {
			t.Errorf("the orchestrator's prompt lacks %q:\n%s", w, p)
		}
	}
	others := map[string]string{"a story's agent": mustPrompt(t, req(nil)), "an epic's planner": mustPrompt(t, planReq("E-0016", nil)), "a story's planner": mustPrompt(t, planReq("S-0208", nil))}
	for who, o := range others {
		for _, w := range []string{"accept_reviews", "--by orchestrator", "--verified", "--evidence", "own_thread_open", "dirty_main"} {
			if strings.Contains(o, w) {
				t.Errorf("%s's prompt says %q", who, w)
			}
		}
	}
}

// S-0403, ADR-0173: while the merge queue runs for the project, the
// orchestrator is told, after how it accepts a story, to enqueue each story
// it has verified with queue_add instead of calling accept, to log each
// enqueue, and to leave the queue's own work and blockers to it. Without the
// queue it is told none of it.
func TestTheOrchestratorsPromptSaysToEnqueueWhileTheQueueRuns(t *testing.T) {
	r := orchestrateReq(nil)
	r.Queue = true
	p := mustPrompt(t, r)
	for _, w := range []string{
		"The merge queue runs for this project: enqueue each story you have verified with the flai MCP tool queue_add, with the commit and the evidence, instead of calling accept",
		"log each enqueue with activity_log naming the story, its place in the queue, and the policy figure",
		"Never land, bisect, hold, resume, or dequeue by hand",
		"open no thread for a blocker the queue settles: a verify not at the branch's head, a dirty main checkout, or a rebase that stops inside the shared paths",
	} {
		if !strings.Contains(p, w) {
			t.Errorf("the orchestrator's prompt with the queue lacks %q:\n%s", w, p)
		}
	}
	accept, queue := strings.Index(p, "While accept_reviews is on"), strings.Index(p, "The merge queue runs")
	if publish := strings.Index(p, "While publish is on"); accept < 0 || queue < accept || publish < queue {
		t.Errorf("the queue's paragraph is not between accept_reviews (%d) and publish (%d), at %d", accept, publish, queue)
	}
	if p := mustPrompt(t, orchestrateReq(nil)); strings.Contains(p, "queue_add") || strings.Contains(p, "merge queue") {
		t.Errorf("the orchestrator's prompt without the queue speaks of it:\n%s", p)
	}
}

// S-0222, S-0837: while publish is on, the orchestrator evaluates the release
// policy after each acceptance and publishes with release_publish alone
// (ADR-0316), when a threshold or theme is met, or under judgement when it
// judges the batch coherent and complete, never a batch whole_epics holds
// back; it logs each release from what release_publish returned, or which
// release covers each component, each decision not to publish, and each
// refusal, which it raises on a thread to the operator. It runs no formula
// and publishes no other way. No other agent is told any of it.
func TestTheOrchestratorsPromptSaysHowItPublishes(t *testing.T) {
	p := mustPrompt(t, orchestrateReq(nil))
	for _, w := range []string{
		"While publish is on, after each acceptance, yours or one wait_for_events reports as a story moved to done, call the flai MCP tool release_evaluate",
		// threshold and theme
		"Under the threshold or theme policy, publish when the evaluation is met, with the figure that was met as the reason",
		// judgement
		"Under judgement, publish only when you judge the unreleased work coherent and complete, with that reasoning as the reason",
		// release_publish, which makes no story (ADR-0316)
		"To publish, call the flai MCP tool release_publish with the reason",
		"It makes no story: it fetches the remote's branch and tags, evaluates the policy again, and publishes only what is pending",
		"When another publish got there first, it says which release covers each component and changes nothing",
		// whole_epics
		"Under any policy, never publish a batch the evaluation holds back under whole_epics, the stories it names in held_by_epic",
		// the log of a release and of a decision not to publish
		"Log each release with activity_log: the policy, its figures or your reasoning, the versions and tags, and the items bundled, all as release_publish returned them, or which release covers each component when it published nothing",
		"Log a decision not to publish too, with the evaluation's figures",
		// a refusal: its log and its thread
		"When release_publish refuses, log the refusal with activity_log",
		"open a thread to the operator with the flai MCP tool thread_open on system-flow.yaml, with the refusal's words, the batch's stories, and what fixes it",
		"do not try again until that thread is answered or the next acceptance",
		// off, and no other route
		"While publish is off, neither evaluate nor publish",
		"Publish only through release_publish: flai refuses you every formula, and flai guard refuses you flai release other than --evaluate, flai push, git push, and git tag, whatever your permissions",
	} {
		if !strings.Contains(p, w) {
			t.Errorf("the orchestrator's prompt lacks %q:\n%s", w, p)
		}
	}
	// no formula, no instance story, no judgement input (ADR-0316)
	for _, never := range []string{"flai release --pending", "flai push --pending", "flai formula", "publish formula", "instance", "judgement input", "judgement="} {
		if strings.Contains(p, never) {
			t.Errorf("the orchestrator's prompt says %q:\n%s", never, p)
		}
	}
	others := map[string]string{"a story's agent": mustPrompt(t, req(nil)), "an epic's planner": mustPrompt(t, planReq("E-0016", nil)), "a story's planner": mustPrompt(t, planReq("S-0208", nil))}
	for who, o := range others {
		for _, w := range []string{"release_publish", "release_evaluate", "whole_epics", "held_by_epic"} {
			if strings.Contains(o, w) {
				t.Errorf("%s's prompt says %q", who, w)
			}
		}
	}
}

// S-0218, S-0553: claude-code runs the orchestrator's session as the
// definition flai generates from its role file, passed with --agents beside
// the explorer and the verifier, named for the project and the role, and
// tells it its role alone; a project with no .claude/agents/orchestrator.md
// starts it, and an orchestrator given a story or an item is refused.
func TestClaudeCodeStartsTheOrchestrator(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, ".claude", "agents")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, def := range map[string]string{
		"explorer": "---\nname: explorer\ndescription: Searches.\ntools: Read\nmodel: haiku\n---\n\nYou are the explorer.\n",
		"verifier": "---\nname: verifier\ndescription: Runs the checks.\ntools: Read, Bash\nmodel: sonnet\n---\n\nYou are the verifier.\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name+".md"), []byte(def), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	r := orchestrateReq(&manifest.Agent{Harness: ClaudeCode, Model: "claude-opus-5-5", Roles: map[string]manifest.Role{
		"explore": {Model: "claude-haiku-4-5"},
		"verify":  {Model: "claude-sonnet-5"},
	}})
	r.Root = root
	r.Reasons = []string{"asked: the operator asked"}
	st, err := (claudeCode{}).Start(r, Host{})
	if err != nil {
		t.Fatal(err)
	}
	if p := st.Argv[2]; !strings.Contains(p, "the orchestrator, started by flai serve") || !strings.Contains(p, "flai prime --role orchestrate") {
		t.Errorf("prompt: %s", p)
	}
	for flag, want := range map[string]string{"--agent": "orchestrator", "--model": "claude-opus-5-5", "--name": "flow orchestrate"} {
		if got := after(st.Argv, flag); got != want {
			t.Errorf("%s = %q, want %q (%q)", flag, got, want, st.Argv)
		}
	}
	var agents map[string]map[string]any
	if err := json.Unmarshal([]byte(after(st.Argv, "--agents")), &agents); err != nil {
		t.Fatalf("--agents: %v in %v", err, st.Argv)
	}
	for def, want := range map[string]string{"orchestrator": "claude-opus-5-5", "explorer": "claude-haiku-4-5", "verifier": "claude-sonnet-5"} {
		if got := agents[def]; got["model"] != want || got["prompt"] == "" || got["name"] != nil {
			t.Errorf("%s: %v", def, got)
		}
	}
	if want := baselineAgent(t, "orchestrate", "claude-opus-5-5"); !reflect.DeepEqual(agents["orchestrator"], want) {
		t.Errorf("orchestrator: %v, want the baseline role file's %v", agents["orchestrator"], want)
	}
	if _, ok := agents["planner"]; ok {
		t.Errorf("the orchestrator is passed the planner: %v", agents)
	}
	if got := after(st.Argv, "--permission-prompt-tool"); got != PermissionPromptTool {
		t.Errorf("orchestrator: --permission-prompt-tool = %q (%v)", got, st.Argv)
	}
	if want := []string{"FLAI_ROLE=orchestrate", "FLAI_REASONS=asked: the operator asked"}; !slices.Equal(st.Env, want) {
		t.Errorf("env %q, want %q", st.Env, want)
	}

	// an orchestrator with no agent of its own, in a project with no .claude
	// folder: the file's model, inherit, left to the session, and the
	// orchestrator alone
	plain := orchestrateReq(nil)
	plain.Root = t.TempDir()
	st, err = (claudeCode{}).Start(plain, Host{})
	if err != nil {
		t.Fatalf("a project with no orchestrator.md: %v", err)
	}
	agents = nil
	if err := json.Unmarshal([]byte(after(st.Argv, "--agents")), &agents); err != nil || len(agents) != 1 || !reflect.DeepEqual(agents["orchestrator"], baselineAgent(t, "orchestrate", "")) {
		t.Errorf("--agents %v: %v", agents, err)
	}
	for want, mod := range map[string]func(*Request){
		"the orchestrator was given story S-0104 to work": func(r *Request) { r.Story = "S-0104" },
		"the orchestrator was given E-0016":               func(r *Request) { r.Item = "E-0016" },
	} {
		x := orchestrateReq(nil)
		x.Root = root
		mod(&x)
		for name, ad := range map[string]Adapter{ClaudeCode: claudeCode{}, Command: command{}} {
			if _, err := ad.Start(x, Host{Program: "run"}); err == nil || !strings.Contains(err.Error(), want) {
				t.Errorf("%s %+v: %v, want %q", name, x, err, want)
			}
		}
	}

	// the operator's command is told the role and no item, with no prompt
	cmd, err := (command{}).Start(orchestrateReq(nil), Host{Program: "run-agent", Args: []string{"{story}"}})
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"run-agent", ""}; !slices.Equal(cmd.Argv, want) {
		t.Errorf("argv %q, want %q", cmd.Argv, want)
	}
	if !slices.Contains(cmd.Env, "FLAI_ROLE=orchestrate") || slices.ContainsFunc(cmd.Env, func(e string) bool {
		return strings.HasPrefix(e, "FLAI_ITEM=") || strings.HasPrefix(e, "FLAI_STORY=")
	}) {
		t.Errorf("command env: %q", cmd.Env)
	}
}

// generatedDefinition is the Claude Code agent file flai generates from the
// role file name.md under the roles folder of the project at root
// (ADR-0236).
func generatedDefinition(t *testing.T, root, name string) []byte {
	t.Helper()
	rel := "design/workflows/roles/" + name + ".md"
	data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
	if err != nil {
		t.Fatal(err)
	}
	r, p := roles.Parse(rel, string(data))
	if p != nil {
		t.Fatalf("%s: %s", rel, p.Message)
	}
	g, err := roles.Generate(r)
	if err != nil {
		t.Fatal(err)
	}
	return g.File()
}

// The template's own definitions read as --agents takes them: the
// explorer's and the verifier's in .claude/agents, and the strategic
// agents' as flai generates them from the template's role files, which ship
// no copy under .claude/agents (ADR-0236).
func TestTheTemplatesDefinitionsRead(t *testing.T) {
	template := filepath.Join("..", "..", "..", "template", "root")
	for _, def := range []string{"explorer", "verifier", "planner", "orchestrator", "analyzer", "curator", "assistant", "merger", "delegate"} {
		var data []byte
		switch def {
		case "explorer", "verifier":
			var err error
			if data, err = os.ReadFile(filepath.Join(template, ".claude", "agents", def+".md")); err != nil {
				t.Fatal(err)
			}
		default:
			data = generatedDefinition(t, template, def)
		}
		got, err := definition(data)
		if err != nil {
			t.Fatalf("%s: %v", def, err)
		}
		if got["model"] == nil || got["prompt"] == "" || len(got["tools"].([]string)) == 0 {
			t.Errorf("%s: %v", def, got)
		}
	}
	// a definition with no prompt, ending at its front matter's last line
	if got, err := definition([]byte("---\ndescription: d\n---")); err != nil || got["prompt"] != "" {
		t.Errorf("no prompt and no last newline: %v %v", got, err)
	}
	for _, bad := range []string{"description: d\n", "---\ndescription: d\n", "---\nname: x\n---\nbody\n"} {
		if _, err := definition([]byte(bad)); err == nil {
			t.Errorf("accepted %q", bad)
		}
	}
}

// The orchestrator's definition, the project's and the template's alike, as
// flai generates them from their role files (ADR-0236), says what it does
// with each permission S-0219 gives work to, logs each action with its
// policy figure, and ends an attempt on a refusal.
func TestTheOrchestratorsDefinitionSaysWhatEachPermissionDoes(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	var copies []string
	for _, p := range []string{root, filepath.Join(root, "template", "root")} {
		data := generatedDefinition(t, p, "orchestrator")
		copies = append(copies, string(data))
		for _, want := range []string{
			"With `plan_backlog_epics` for an epic, or `plan_backlog_stories` for a story, `flai serve` itself starts the planner for each one `flai plan --candidates` lists as lacking a plan, one at a time: leave those to it.",
			// plan_backlog_stories (S-0328, ADR-0119)
			"ask it to plan a story with `plan` (`plan_backlog_stories`)",
			"One it lists with a `thread` was planned before: read the thread, and start the planner with `plan` only when the operator's words there ask for a change to the plan.",
			"With `plan_backlog_stories`, settle the threads a story's planner opened (its opener is `planner-S-nnnn`), whatever `answer_threads` says.",
			"Approve a plan whose tasks, touches, and figures fit the story: reply so with `thread_reply`, and resolve the thread with `thread_resolve`.",
			// a cost of delay question on a story under way is resolved (I-0475)
			"A cost of delay orders only the stories that wait in the backlog and ready: read the story's status with `item_get`, and when it has left ready, as one in progress or in review has, answer a cost of delay question on it with `thread_reply`, saying the figure orders nothing now that the story is under way, and resolve the thread with `thread_resolve`, setting no input, whatever state the story was in when the planner asked.",
			"For a cost of delay input it asks for on a story still in the backlog or ready, take the figure it recommends unless the thread or the story gives a reason for one of the alternatives it lists.",
			"or, on a story still in the backlog or ready, for a cost of delay input other than a backlog story's first, while neither it nor its epic has any, post a recommendation instead and leave the thread open.",
			"Set it with `item_edit` `cost_of_delay` on the story, giving the inputs only, never a value: the planner works the value out on its next run.",
			"Then reply naming what you set, and resolve the thread.",
			"Log each with `activity_log`.",
			"save the cost of delay inputs a story's planner asks for under `plan_backlog_stories`",
			"Never resolve a thread you did not open, but a story planner's under `plan_backlog_stories`",
			// the operator-alone mark and the confirmation by timeout (ADR-0206),
			// widened to an act only the operator can carry out (ADR-0345, I-0441)
			"give `thread_reply` `operator_only: true` with it when it is about money (spend, a paid service, a price) or a change to the host (installing or upgrading software, configuration outside the repository, credentials)",
			"Mark it so too when its act is one only the operator can carry out, one that neither you nor the asking agent will make once it is confirmed: a setting in `system-flow.yaml` that is the operator's (`analysis`, an agent, a permission, a host action), a settings page, a login, a purchase, or anything outside the repository.",
			"A recommendation in which you change nothing yourself and ask the operator to act is one of these.",
			"While `orchestration.permissions.confirm_after` is set and the `delegate` host action is off, flai serve confirms your other recommendations on a thread a story's agent or a planner opened once they have waited that long with no answer from the operator.",
			"Recommend only an answer you would stand behind as the answer.",
			"While that action is on, flai serve confirms none: the delegate decides in the operator's place, and your mark then says that the act is the operator's to carry out, and not that the decision is.",
			"Never answer a thread that needs a credential, whatever `answer_threads` says:",
			"You may post a recommendation there, with `operator_only: true`, and never write a credential on a thread.",
			"mcp__flai__thread_reply, mcp__flai__thread_resolve",
			"With `finalize_drafts`, run `flai promote --drafts`",
			"with `item_edit` giving only its id and `draft: false`",
			"With `promote_to_ready`, run `flai promote --candidates`",
			"Never a draft, never a held story.",
			"With `order_ready`, run `flai order --by <policy> --apply`",
			"Never place a story by hand yourself.",
			"With `accept_reviews`, take each story in review in turn.",
			"Call the MCP tool `accept` with the story, the commit as `verified`, and `dry_run`",
			"call `accept` with the story, the commit as `verified`, and the evidence",
			"open a thread on it with `thread_open` saying what is missing",
			// a dirty main, a thread of its own, a send back, a stopped
			// acceptance of its own (ADR-0189)
			"lists the blocker `dirty_main` only while the story's change would overwrite one of them",
			"that nobody else wrote on is the blocker `own_thread_open`, apart from `thread_open`: once its concern is gone, resolve it with `thread_resolve` and a reason, then accept.",
			"open a thread on a story in review only for a reason not to accept it, and resolve it with `thread_resolve` and a reason once that reason is gone.",
			"When `accept` says it sent the story back",
			"do nothing more for the story: open no thread and move nothing.",
			"call `accept` again with the story alone once what stopped it is cleared, with no `verified` and no evidence, to finish it",
			"Never move a story to done with `item_move`.",
			"mcp__flai__queue_add, mcp__flai__accept",
			"With `publish`, after each acceptance",
			"call `release_evaluate`",
			// release_publish alone, which makes no story (ADR-0316)
			"When it is met, call `release_publish`, with the figure that was met, or your reasoning under `judgement`, as its reason.",
			"It makes no story: it fetches the remote's branch and tags, evaluates the policy again, and publishes only what is pending.",
			"When another publish got there first, it says which release covers each component and changes nothing.",
			"Under `judgement`, it is met only when you judge the unreleased work coherent and complete",
			"it is never met for a batch the evaluation holds back under `whole_epics` (its `held_by_epic`)",
			"Log the release with `activity_log`: the policy, its figures or your reasoning, the versions and tags, and the items bundled, as `release_publish` returned them, or which release covers each component.",
			"Log a decision not to publish too, with the figures.",
			"When `release_publish` refuses, log the refusal with `activity_log`, and open a thread to the operator with `thread_open` on `system-flow.yaml`, with the refusal's words, the batch's stories, and what fixes it.",
			"You reach the remote only through `release_publish`: flai refuses you every formula",
			"Without `publish`, neither evaluate nor publish.",
			"mcp__flai__release_evaluate, mcp__flai__release_publish",
			"the policy figure that justified it",
			"ends that attempt: log it with the refusal",
		} {
			if !strings.Contains(string(data), want) {
				t.Errorf("%s does not say %q", p, want)
			}
		}
		// no formula, no instance story, no judgement input (ADR-0316)
		for _, never := range []string{"flai formula", "publish formula", "instance", "judgement input", "judgement="} {
			if strings.Contains(string(data), never) {
				t.Errorf("%s says %q", p, never)
			}
		}
	}
	if copies[0] != copies[1] {
		t.Error("the definitions the project's and the template's orchestrator.md generate differ")
	}
}

func analyzeReq(focus string, a *manifest.Agent) Request {
	return Request{Role: "analyze", Focus: focus, Root: "/p/flow", Project: "flow", Agent: a, Name: "analyzer", Flai: "/usr/local/bin/flai"}
}

// S-0223: the analyzer is asked for one report on its focus, or on all three
// with none: primed with its role, reading flai stats --json, the design with
// doc_search and doc_get, and the issues, handing search of the code to the
// explorer; the report's path, front matter, and findings with their evidence,
// severity, and impact; its entry in the README; each actionable finding filed
// as an issue, or the open one that records it bumped, with its class,
// impact, evidence, and the report, and linked from the report (S-0224);
// nothing else edited and no story authored; and a summary that names the
// report, for the run's log.
func TestTheAnalyzersPromptAsksForOneReport(t *testing.T) {
	common := func(focus string) []string {
		return []string{
			"You are analyzer, the analyzer, started by flai serve on this host because the operator asked for an analysis, focus " + focus + ", of the project at /p/flow",
			"as design/conventions/strategic-agents.md says under As the analyzer",
			"flai prime --role analyze (or the flai MCP tool prime with role analyze)",
			"Call the flai MCP tool inbox",
			"Read the metrics with flai stats --json, and take every figure from it",
			"doc_search, which finds sections by their words, and doc_get and its heading", "a brief is not the document",
			"Read the issues under design/issues, design/issues/summary.md first",
			"Hand wide search of the code to the explorer with the Agent tool",
			"Write one report, design/analysis/<date>-" + focus + ".md, where <date> is today's date in UTC as YYYY-MM-DD",
			"front matter with title, updated, status draft while you write it and active once it is done, focus " + focus + ", and the window its metrics cover, from and to, as dates",
			"one section per finding, with its evidence (the metric figures as flai gave them, the file paths, and the design sections quoted), its severity, and its estimated impact: the time it loses per cycle, or the revenue or penalty it puts at stake where the design states them",
			"Add the report to design/analysis/README.md",
			"File each actionable finding as an issue, and make no story of it",
			"List the open issues with flai issue list --json, or read design/issues/summary.md",
			"When one already records the finding, under whatever title, bump it with flai issue bump <id> --report design/analysis/<date>-" + focus + ".md and the finding's impact (or the flai MCP tool issue_bump)",
			`Otherwise file one with flai issue new "<title>" --class <class> --report design/analysis/<date>-` + focus + ".md --json (or the flai MCP tool issue_new)",
			"the class from the finding, defect, efficiency, or impression for a risk with no measured instance",
			"its impact as --time-lost-per-cycle (a duration such as 4h), or --revenue-per-week or --penalty-per-week (an amount in planning.currency)",
			"--evidence, the evidence behind them",
			"flai bumps an open issue of the same title rather than opening a second",
			"the issue's Remediation section links your report",
			"Link each issue you filed or bumped from its finding in the report, as [I-nnnn](../issues/<file>), the file name of the path flai returns",
			"Never run flai issue story or flai issue close",
			"Edit nothing else: no code, no design, no issue, and no work item, and author no stories; the issues you file and bump, flai writes",
			"flai guard refuses an edit outside design/analysis and any write to a work item: never work around a refusal",
			"ask with the flai MCP tool thread_open on your report, your recommended answer first",
			"hold the flai MCP tool wait_for_events",
			"End with a one-line summary that names the report, design/analysis/<date>-" + focus + ".md with its date",
			"logs the run's activity in wip/agents/analyzer.md with it",
		}
	}
	finding := map[string]string{
		"bottlenecks": "bottlenecks in the flow of work, from the cumulative flow, the time items spend in each state, the time they wait, and the holds on them",
		"intent":      "gaps between what design/system says and what the code does",
		"risk":        "technical and security risks",
	}
	for _, focus := range append([]string{""}, Focuses...) {
		p := mustPrompt(t, analyzeReq(focus, nil))
		want := append(common(focus), "Look for "+finding[focus], ", and for nothing else.")
		if focus == "" {
			want = append(common(AllFocus), "Look for three kinds of finding: ")
		}
		for _, w := range want {
			if !strings.Contains(p, w) {
				t.Errorf("focus %q: the analyzer's prompt lacks %q:\n%s", focus, w, p)
			}
		}
		for f, w := range finding {
			if looks := strings.Contains(p, w); looks != (focus == "" || focus == f) {
				t.Errorf("focus %q: the prompt looks for %s: %v\n%s", focus, f, looks, p)
			}
		}
		for _, never := range []string{"flai stream open", "flai move", "worktree", "item_new", "item_edit", "As the planner", "As the orchestrator", "publish"} {
			if strings.Contains(p, never) {
				t.Errorf("focus %q: the analyzer's prompt says %q:\n%s", focus, never, p)
			}
		}
	}
}

// S-0223, S-0553: claude-code runs the analyzer's session as the definition
// flai generates from its role file, beside the explorer, even in a project
// with no .claude/agents/analyzer.md, named for the project, the role, and the
// focus, and tells it its role alone in its environment; the operator's
// command is told the role and the focus. An analyzer given a story, an
// item, or a focus it does not take is refused, as is a focus for a story.
func TestClaudeCodeStartsTheAnalyzer(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, ".claude", "agents")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, def := range map[string]string{
		"explorer": "---\nname: explorer\ndescription: Searches.\ntools: Read\nmodel: haiku\n---\n\nYou are the explorer.\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name+".md"), []byte(def), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	r := analyzeReq("risk", &manifest.Agent{Harness: ClaudeCode, Model: "claude-opus-5-5", Roles: map[string]manifest.Role{"explore": {Model: "claude-haiku-4-5"}}})
	r.Root = root
	st, err := (claudeCode{}).Start(r, Host{})
	if err != nil {
		t.Fatal(err)
	}
	if p := st.Argv[2]; !strings.Contains(p, "the analyzer, started by flai serve") || !strings.Contains(p, "design/analysis/<date>-risk.md") {
		t.Errorf("prompt: %s", p)
	}
	for flag, want := range map[string]string{"--agent": "analyzer", "--model": "claude-opus-5-5", "--name": "flow analyze risk", "--permission-prompt-tool": PermissionPromptTool} {
		if got := after(st.Argv, flag); got != want {
			t.Errorf("%s = %q, want %q (%q)", flag, got, want, st.Argv)
		}
	}
	var agents map[string]map[string]any
	if err := json.Unmarshal([]byte(after(st.Argv, "--agents")), &agents); err != nil {
		t.Fatalf("--agents: %v in %v", err, st.Argv)
	}
	if len(agents) != 2 || !reflect.DeepEqual(agents["analyzer"], baselineAgent(t, "analyze", "claude-opus-5-5")) || agents["explorer"]["model"] != "claude-haiku-4-5" {
		t.Errorf("--agents %v", agents)
	}
	if want := []string{"FLAI_ROLE=analyze"}; !slices.Equal(st.Env, want) {
		t.Errorf("env %q, want %q", st.Env, want)
	}

	// with no focus: all of them, and the definition alone
	plain := analyzeReq("", nil)
	plain.Root = root
	st, err = (claudeCode{}).Start(plain, Host{})
	if err != nil {
		t.Fatal(err)
	}
	if got := after(st.Argv, "--name"); got != "flow analyze" || !strings.Contains(st.Argv[2], "design/analysis/<date>-all.md") {
		t.Errorf("--name %q, prompt %s", got, st.Argv[2])
	}
	if want := []string{"FLAI_ROLE=analyze"}; !slices.Equal(st.Env, want) {
		t.Errorf("env %q, want %q", st.Env, want)
	}

	missing := analyzeReq("", nil)
	missing.Root = t.TempDir()
	if st, err := (claudeCode{}).Start(missing, Host{}); err != nil || after(st.Argv, "--agent") != "analyzer" {
		t.Errorf("a project with no analyzer.md: %v", err)
	}
	for want, mod := range map[string]func(*Request){
		"the analyzer was given story S-0104 to work": func(r *Request) { r.Story = "S-0104" },
		"the analyzer was given E-0016":               func(r *Request) { r.Item = "E-0016" },
		`the analyzer takes the focus bottlenecks, intent, risk, or none for all of them, and "all" is none of them`: func(r *Request) { r.Focus = "all" },
	} {
		x := analyzeReq("", nil)
		x.Root = root
		mod(&x)
		for name, ad := range map[string]Adapter{ClaudeCode: claudeCode{}, Command: command{}} {
			if _, err := ad.Start(x, Host{Program: "run"}); err == nil || !strings.Contains(err.Error(), want) {
				t.Errorf("%s %+v: %v, want %q", name, x, err, want)
			}
		}
	}
	story := req(nil)
	story.Focus = "risk"
	if _, err := (command{}).Start(story, Host{Program: "run"}); err == nil || !strings.Contains(err.Error(), "only the analyzer takes a focus") {
		t.Errorf("a story's agent with a focus: %v", err)
	}

	// the operator's command is told the role and the focus, with no prompt
	cmd, err := (command{}).Start(analyzeReq("intent", nil), Host{Program: "run-agent", Args: []string{"{story}"}})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(cmd.Env, "FLAI_ROLE=analyze") || !slices.Contains(cmd.Env, "FLAI_FOCUS=intent") || slices.ContainsFunc(cmd.Env, func(e string) bool {
		return strings.HasPrefix(e, "FLAI_ITEM=") || strings.HasPrefix(e, "FLAI_STORY=")
	}) {
		t.Errorf("command env: %q", cmd.Env)
	}
	if cmd, _ := (command{}).Start(analyzeReq("", nil), Host{Program: "run-agent"}); slices.ContainsFunc(cmd.Env, func(e string) bool { return strings.HasPrefix(e, "FLAI_FOCUS=") }) {
		t.Errorf("command env with no focus: %q", cmd.Env)
	}
}

func curateReq(since string, a *manifest.Agent) Request {
	return Request{Role: "curate", Since: since, Root: "/p/flow", Project: "flow", Agent: a, Name: "curator", Flai: "/usr/local/bin/flai"}
}

// S-0431, ADR-0196: the curator is asked to keep the digest and nothing
// else: primed with its role first, then its inbox; the harvest since the
// run's since, or everything on its first run; the digest read before it
// writes; an entry written for a fact no entry holds, merged into the one
// that holds it, and a thread that asked again recorded in asked_again; no
// secret's value; no file and no work item written; the operator asked only
// for their judgement; and a summary naming the entries, for the run's log.
// S-0432, ADR-0199: started after an acceptance, on the schedule, or on the
// operator's word, it looks for absorption in every run, with doc_search on
// each active entry's title, absorbs an entry a document states, runs flai
// digest compact once after, and names what it absorbed and compacted.
func TestTheCuratorsPromptKeepsTheDigest(t *testing.T) {
	common := []string{
		"You are curator, the curator, started by flai serve on this host to curate the digest of the project at /p/flow: after a story's acceptance, when the digest's schedule came round, or because the operator asked.",
		"Keep the digest, one fact per file under design/digest, and do nothing else, as design/conventions/strategic-agents.md says under As the curator",
		"Before anything else, prime your session with the flai MCP tool prime with role curate (flai prime --role curate on the host)",
		"Call the flai MCP tool inbox",
		"Read the digest as it is with flai digest list --json, and an entry whole with flai digest show <id>, before you write",
		`When no entry holds that fact, write one with flai digest new "<fact>" --kind <kind> --source <id>`,
		"When an entry already holds it, merge the candidate into that entry with flai digest edit <id>",
		"When a thread asked what an entry already answered, add the thread to that entry's asked_again with flai digest edit <id> --asked-again",
		"Each list flag of flai digest edit replaces that list, so give the entry's own with what you add",
		"--body-file - and a heredoc in the shell, since you cannot write a file",
		"Then, in every run, look for absorption",
		"List the active entries with flai digest list --status active --json",
		"search the design with the flai MCP tool doc_search on the entry's title, and read what it finds with the flai MCP tool doc_get",
		"When a design document, a convention, or an ADR states the entry's fact, mark the entry absorbed by it with flai digest absorb <id> --by <path>",
		"Absorb an entry only when a document states its fact",
		"After the absorptions, run flai digest compact once",
		"Never write a secret's value in an entry, only where the operator said it lives",
		"Edit nothing else: no file, and no work item; write entries only with flai digest new, edit, absorb, cited, and compact",
		"flai guard refuses Edit and Write on every file, flai digest seed, and any write to a work item: never work around a refusal",
		"When an entry would need the operator's judgement, ask with the flai MCP tool thread_open",
		"End with a one-line summary that names by ID the entries you wrote, those you merged, those you absorbed, and those flai digest compact compacted, or says that you found nothing to take in",
		"logs the run's activity in wip/agents/curator.md with it",
	}
	for _, c := range []struct{ since, harvest string }{
		{"2026-10-20T08:30:00Z", "Take in what the archive and the threads gained since 2026-10-20T08:30:00Z, your last run or the time the operator gave: list the candidates with flai digest harvest --json --since 2026-10-20T08:30:00Z."},
		{"2026-10-01", "list the candidates with flai digest harvest --json --since 2026-10-01."},
		{"", "This is your first run: no run of yours is logged in wip/agents/curator.md, so take in everything the archive and the threads hold: list the candidates with flai digest harvest --json, with no --since."},
	} {
		since, harvest := c.since, c.harvest
		p := mustPrompt(t, curateReq(since, nil))
		for _, w := range append(common, harvest) {
			if !strings.Contains(p, w) {
				t.Errorf("since %q: the curator's prompt lacks %q:\n%s", since, w, p)
			}
		}
		if first := strings.Contains(p, "This is your first run"); first != (since == "") {
			t.Errorf("since %q: the prompt says it is the first run: %v\n%s", since, first, p)
		}
		for _, never := range []string{"flai stream open", "flai move", "worktree", "item_new", "item_edit", "As the planner", "As the analyzer", "design/analysis", "issue_new", "publish"} {
			if strings.Contains(p, never) {
				t.Errorf("since %q: the curator's prompt says %q:\n%s", since, never, p)
			}
		}
	}
}

// S-0431, ADR-0196, S-0553: claude-code runs the curator's session as the
// definition flai generates from its role file, beside the explorer, named for the project and the
// role, its MCP server told its name, and tells it its role alone in its
// environment; the operator's command is told the role and the since. A
// curator given a story, an item, a focus, or a since that does not read is
// refused, as is a since for any other agent; a project with no
// .claude/agents/curator.md starts it.
func TestClaudeCodeStartsTheCurator(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, ".claude", "agents")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, def := range map[string]string{
		"explorer": "---\nname: explorer\ndescription: Searches.\ntools: Read\nmodel: haiku\n---\n\nYou are the explorer.\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name+".md"), []byte(def), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	r := curateReq("2026-10-20", &manifest.Agent{Harness: ClaudeCode, Model: "claude-opus-5-5", Roles: map[string]manifest.Role{"explore": {Model: "claude-haiku-4-5"}}})
	r.Root = root
	st, err := (claudeCode{}).Start(r, Host{})
	if err != nil {
		t.Fatal(err)
	}
	if p := st.Argv[2]; !strings.Contains(p, "the curator, started by flai serve") || !strings.Contains(p, "flai digest harvest --json --since 2026-10-20") {
		t.Errorf("prompt: %s", p)
	}
	for flag, want := range map[string]string{"--agent": "curator", "--model": "claude-opus-5-5", "--name": "flow curate", "--permission-prompt-tool": PermissionPromptTool} {
		if got := after(st.Argv, flag); got != want {
			t.Errorf("%s = %q, want %q (%q)", flag, got, want, st.Argv)
		}
	}
	if mcp := after(st.Argv, "--mcp-config"); !strings.Contains(mcp, `["mcp","--agent","curator"]`) {
		t.Errorf("--mcp-config %s", mcp)
	}
	var agents map[string]map[string]any
	if err := json.Unmarshal([]byte(after(st.Argv, "--agents")), &agents); err != nil {
		t.Fatalf("--agents: %v in %v", err, st.Argv)
	}
	if len(agents) != 2 || !reflect.DeepEqual(agents["curator"], baselineAgent(t, "curate", "claude-opus-5-5")) || agents["explorer"]["model"] != "claude-haiku-4-5" {
		t.Errorf("--agents %v", agents)
	}
	if want := []string{"FLAI_ROLE=curate"}; !slices.Equal(st.Env, want) {
		t.Errorf("env %q, want %q", st.Env, want)
	}

	// a first run: everything, the definition alone, and the same name
	first := curateReq("", nil)
	first.Root = root
	st, err = (claudeCode{}).Start(first, Host{})
	if err != nil {
		t.Fatal(err)
	}
	if got := after(st.Argv, "--name"); got != "flow curate" || !strings.Contains(st.Argv[2], "This is your first run") {
		t.Errorf("--name %q, prompt %s", got, st.Argv[2])
	}
	if want := []string{"FLAI_ROLE=curate"}; !slices.Equal(st.Env, want) {
		t.Errorf("env %q, want %q", st.Env, want)
	}

	missing := curateReq("", nil)
	missing.Root = t.TempDir()
	if st, err := (claudeCode{}).Start(missing, Host{}); err != nil || after(st.Argv, "--agent") != "curator" {
		t.Errorf("a project with no curator.md: %v", err)
	}
	for _, c := range []struct {
		want string
		mod  func(*Request)
	}{
		{"the curator was given story S-0104 to work; it works no story of its own, so start it with none", func(r *Request) { r.Story = "S-0104" }},
		{"the curator was given E-0025; it curates the whole project's digest, so start it with no item", func(r *Request) { r.Item = "E-0025" }},
		{`only the analyzer takes a focus; start this agent without "risk"`, func(r *Request) { r.Focus = "risk" }},
		{`the curator takes a since as a YYYY-MM-DD day in UTC or an RFC 3339 time, or none on its first run, and "last week" is neither`, func(r *Request) { r.Since = "last week" }},
	} {
		want := c.want
		x := curateReq("", nil)
		x.Root = root
		c.mod(&x)
		for name, ad := range map[string]Adapter{ClaudeCode: claudeCode{}, Command: command{}} {
			if _, err := ad.Start(x, Host{Program: "run"}); err == nil || !strings.Contains(err.Error(), want) {
				t.Errorf("%s %+v: %v, want %q", name, x, err, want)
			}
		}
	}
	for name, x := range map[string]Request{"story": req(nil), "analyzer": analyzeReq("risk", nil)} {
		x.Since = "2026-10-20"
		if _, err := (command{}).Start(x, Host{Program: "run"}); err == nil || !strings.Contains(err.Error(), `only the curator takes a since; start this agent without "2026-10-20"`) {
			t.Errorf("a %s with a since: %v", name, err)
		}
	}

	// the operator's command is told the role and the since, with no prompt
	cmd, err := (command{}).Start(curateReq("2026-10-20T08:30:00Z", nil), Host{Program: "run-agent", Args: []string{"{story}"}})
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"run-agent", ""}; !slices.Equal(cmd.Argv, want) {
		t.Errorf("argv %q, want %q", cmd.Argv, want)
	}
	if !slices.Contains(cmd.Env, "FLAI_ROLE=curate") || !slices.Contains(cmd.Env, "FLAI_SINCE=2026-10-20T08:30:00Z") || slices.ContainsFunc(cmd.Env, func(e string) bool {
		return strings.HasPrefix(e, "FLAI_ITEM=") || strings.HasPrefix(e, "FLAI_STORY=") || strings.HasPrefix(e, "FLAI_FOCUS=")
	}) {
		t.Errorf("command env: %q", cmd.Env)
	}
	if cmd, _ := (command{}).Start(curateReq("", nil), Host{Program: "run-agent"}); !slices.Contains(cmd.Env, "FLAI_ROLE=curate") || slices.ContainsFunc(cmd.Env, func(e string) bool { return strings.HasPrefix(e, "FLAI_SINCE=") }) {
		t.Errorf("command env on a first run: %q", cmd.Env)
	}
}

// assistReq is a turn of the operator's assistant on conversation c1, with
// the operator's message, its first unless Resume is set.
func assistReq(message string, a *manifest.Agent) Request {
	return Request{Role: "assist", Message: message, Session: "0f6c2a51-assistant-c1", Root: "/p/flow", Project: "flow", Agent: a, Name: "assistant-c1", Flai: "/usr/local/bin/flai"}
}

// ADR-0373 § 4: an assistant's turn is asked the operator's message word for
// word, with nothing of flai's around it, and a turn with no message, or
// one of blanks alone, is refused.
func TestTheAssistantIsAskedTheOperatorsMessage(t *testing.T) {
	msg := "  What is S-0104 waiting on?\n\nAnd who touches flai/cmd?  "
	if p := mustPrompt(t, assistReq(msg, nil)); p != msg {
		t.Errorf("prompt %q, want the message %q", p, msg)
	}
	for _, empty := range []string{"", " \n\t"} {
		if _, err := Prompt(assistReq(empty, nil)); err == nil || !strings.Contains(err.Error(), "the assistant's turn was given no message to answer") {
			t.Errorf("message %q: %v", empty, err)
		}
	}
}

// ADR-0373 § 5: the assistant's turn is told its role alone, FLAI_ROLE=assist,
// which flai guard holds to its role file; a turn given a story, an item, a
// focus, a since, inputs, or reasons is refused, as is a message for any
// agent but the assistant.
func TestTheAssistantsTurnIsToldItsRoleAlone(t *testing.T) {
	env, err := roleEnv(assistReq("hi", nil))
	if want := []string{"FLAI_ROLE=assist"}; err != nil || !slices.Equal(env, want) {
		t.Errorf("env %q, %v; want %q", env, err, want)
	}
	// S-0970: and what the operator allowed for the message
	allowed := assistReq("hi", nil)
	allowed.Allowed = []string{"use_kluster", "run_scripts"}
	env, err = roleEnv(allowed)
	if want := []string{"FLAI_ROLE=assist", "FLAI_ALLOW=use_kluster,run_scripts"}; err != nil || !slices.Equal(env, want) {
		t.Errorf("env %q, %v; want %q", env, err, want)
	}
	// S-0973: and the host's import folders, for import_projects
	allowed.ImportRoots = []string{"/srv/repos", "/srv/more"}
	env, err = roleEnv(allowed)
	if want := []string{"FLAI_ROLE=assist", "FLAI_ALLOW=use_kluster,run_scripts", "FLAI_IMPORT_ROOTS=/srv/repos:/srv/more"}; err != nil || !slices.Equal(env, want) {
		t.Errorf("env %q, %v; want %q", env, err, want)
	}
	for name, x := range map[string]Request{"story": req(nil), "curator": curateReq("", nil)} {
		x.Allowed = []string{"use_kluster"}
		if _, err := roleEnv(x); err == nil || !strings.Contains(err.Error(), "only the assistant is allowed a permission for one message") {
			t.Errorf("a %s with an allowance: %v", name, err)
		}
	}
	for _, c := range []struct {
		want string
		mod  func(*Request)
	}{
		{"the assistant was given story S-0104 to work; it answers the operator and works no story of its own, so start its turn with none", func(r *Request) { r.Story = "S-0104" }},
		{"the assistant was given E-0025; it answers the operator about the whole project, so start its turn with no item", func(r *Request) { r.Item = "E-0025" }},
		{`only the analyzer takes a focus; start this agent without "risk"`, func(r *Request) { r.Focus = "risk" }},
		{`only the curator takes a since; start this agent without "2026-10-20"`, func(r *Request) { r.Since = "2026-10-20" }},
		{"only a role a project defines, and the merger on a story's rebase merge, take inputs", func(r *Request) { r.Inputs = []Input{{Name: "x", Value: "y"}} }},
		{"only the orchestrator, the delegate, and a role the project defines are started for reasons", func(r *Request) { r.Reasons = []string{"asked"} }},
	} {
		x := assistReq("hi", nil)
		c.mod(&x)
		for name, ad := range map[string]Adapter{ClaudeCode: claudeCode{}, Command: command{}} {
			if _, err := ad.Start(x, Host{Program: "run"}); err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("%s %+v: %v, want %q", name, x, err, c.want)
			}
		}
	}
	for name, x := range map[string]Request{"story": req(nil), "curator": curateReq("", nil)} {
		x.Message = "hi"
		if _, err := roleEnv(x); err == nil || !strings.Contains(err.Error(), "only the assistant is started with the operator's message; start this agent without one") {
			t.Errorf("a %s with a message: %v", name, err)
		}
	}
	if _, err := roleEnv(Request{Role: "review"}); err == nil || !strings.Contains(err.Error(), "the assistant, role assist") {
		t.Errorf("a role flai does not start names the assistant among those it does: %v", err)
	}
}

// ADR-0373 § 4: claude-code runs the assistant's turn as the definition flai
// generates from its role file, the message as its prompt, named for the
// project and the role: its first turn starts the session flai names with
// --session-id, and every later one resumes it with --resume. On the host
// with no MCP variables it reaches flai on stdio, as every host start does.
func TestClaudeCodeStartsAndResumesTheAssistantsSession(t *testing.T) {
	a := &manifest.Agent{Harness: ClaudeCode, Model: "claude-opus-5-5"}
	first := assistReq("What is S-0104 waiting on?", a)
	st, err := (claudeCode{}).Start(first, Host{})
	if err != nil {
		t.Fatal(err)
	}
	for flag, want := range map[string]string{"-p": "What is S-0104 waiting on?", "--agent": "assistant", "--model": "claude-opus-5-5", "--name": "flow assist", "--session-id": first.Session, "--permission-prompt-tool": PermissionPromptTool} {
		if got := after(st.Argv, flag); got != want {
			t.Errorf("%s = %q, want %q (%q)", flag, got, want, st.Argv)
		}
	}
	if slices.Contains(st.Argv, "--resume") {
		t.Errorf("a first turn resumes: %q", st.Argv)
	}
	var agents map[string]map[string]any
	if err := json.Unmarshal([]byte(after(st.Argv, "--agents")), &agents); err != nil {
		t.Fatalf("--agents: %v in %v", err, st.Argv)
	}
	if len(agents) != 1 || !reflect.DeepEqual(agents["assistant"], baselineAgent(t, "assist", "claude-opus-5-5")) {
		t.Errorf("--agents %v", agents)
	}
	if mcp := after(st.Argv, "--mcp-config"); !strings.Contains(mcp, `["mcp","--agent","assistant-c1"]`) {
		t.Errorf("--mcp-config %s", mcp)
	}
	if want := []string{"FLAI_ROLE=assist"}; !slices.Equal(st.Env, want) || st.Files != nil {
		t.Errorf("env %q, files %v; want %q and none", st.Env, st.Files, want)
	}

	later := assistReq("And S-0105?", a)
	later.Resume = true
	st, err = (claudeCode{}).Start(later, Host{})
	if err != nil {
		t.Fatal(err)
	}
	if got := after(st.Argv, "--resume"); got != later.Session || slices.Contains(st.Argv, "--session-id") || after(st.Argv, "-p") != "And S-0105?" || after(st.Argv, "--agent") != "assistant" {
		t.Errorf("a later turn: %q", st.Argv)
	}
}

// S-0975: a turn of the assistant is told, beside the operator's message and
// not in it, the permissions on in its settings, those allowed for the
// message alone, and those that are off; no other agent takes them.
func TestTheAssistantsTurnIsToldItsPermissions(t *testing.T) {
	const flag = "--append-system-prompt"
	a := &manifest.Agent{Harness: ClaudeCode, Model: "claude-opus-5-5"}
	rest := func(told ...string) string {
		var off []string
		for _, p := range manifest.AssistantPermissions {
			if !slices.Contains(told, p) {
				off = append(off, p)
			}
		}
		return strings.Join(off, ", ")
	}
	for _, c := range []struct {
		name               string
		permitted, allowed []string
		want               []string
	}{
		{"none", nil, nil, []string{"On in your settings: none.", "for this message alone: none.", "Off: " + rest() + "."}},
		{"both", []string{"run_scripts", "publish_repos"}, []string{"use_kluster"}, []string{"On in your settings: run_scripts, publish_repos.", "for this message alone: use_kluster.", "Off: " + rest("run_scripts", "publish_repos", "use_kluster") + "."}},
		{"allowed and on already", []string{"run_scripts"}, []string{"run_scripts"}, []string{"On in your settings: run_scripts.", "for this message alone: none."}},
		{"all", manifest.AssistantPermissions, nil, []string{"Off: none."}},
	} {
		x := assistReq("Deploy it", a)
		x.Resume, x.Permitted, x.Allowed = true, c.permitted, c.allowed
		st, err := (claudeCode{}).Start(x, Host{})
		if err != nil {
			t.Fatal(err)
		}
		note := after(st.Argv, flag)
		for _, want := range append(c.want, "not the operator's words", "an earlier message is off again") {
			if !strings.Contains(note, want) {
				t.Errorf("%s: the note does not say %q:\n%s", c.name, want, note)
			}
		}
		if got := after(st.Argv, "-p"); got != "Deploy it" {
			t.Errorf("%s: the prompt is %q, want the message alone", c.name, got)
		}
	}
	for name, x := range map[string]Request{"story": req(a), "curator": curateReq("", a)} {
		st, err := (claudeCode{}).Start(x, Host{})
		if err != nil || slices.Contains(st.Argv, flag) {
			t.Errorf("a %s's start: %v, %q", name, err, st.Argv)
		}
		x.Permitted = []string{"use_kluster"}
		if _, err := roleEnv(x); err == nil || !strings.Contains(err.Error(), "only the assistant is told the permissions on in its settings") {
			t.Errorf("a %s told permissions: %v", name, err)
		}
	}
}

// S-0975: every turn of the assistant, its first and each later one, has
// claude send the definition the turn is given rather than the one its
// session recorded, so that a conversation follows the assistant's current
// instructions; no other agent's session is told so.
func TestClaudeCodeSendsTheAssistantsDefinitionFreshOnEveryTurn(t *testing.T) {
	a := &manifest.Agent{Harness: ClaudeCode, Model: "claude-opus-5-5"}
	const flag = "--system-prompt-snapshot"
	for _, resume := range []bool{false, true} {
		x := assistReq("hi", a)
		x.Resume = resume
		st, err := (claudeCode{}).Start(x, Host{})
		if err != nil {
			t.Fatal(err)
		}
		if got := after(st.Argv, flag); got != "off" {
			t.Errorf("resume %v: %s = %q, want off: %q", resume, flag, got, st.Argv)
		}
	}
	resumed := req(a)
	resumed.Session, resumed.Resume = "s-1", true
	for name, x := range map[string]Request{"story": req(a), "resumed story": resumed, "curator": curateReq("", a)} {
		st, err := (claudeCode{}).Start(x, Host{})
		if err != nil {
			t.Fatal(err)
		}
		if slices.Contains(st.Argv, flag) {
			t.Errorf("a %s's start has %s: %q", name, flag, st.Argv)
		}
	}
}

// ADR-0373 § 5: an assistant's turn on the host that names the HTTP MCP
// server's variables and a cache reaches the server through an MCP file
// under the cache that names the URL and the token by their variables, so
// that the turn acts with its own run's credential, which is never in the
// start; and it keeps the operator's own claude configuration, with no
// CLAUDE_CONFIG_DIR, so that their login holds and a later turn finds its
// session. A relative cache or no token's variable is refused.
func TestTheAssistantsTurnOnTheHostReachesTheHTTPServer(t *testing.T) {
	t.Setenv("FLAI_MCP_TOKEN", "tok-sentinel-never-in-a-start")
	r := assistReq("hi", &manifest.Agent{Harness: ClaudeCode})
	r.MCPURLEnv, r.MCPTokenEnv, r.Cache = "FLAI_MCP_URL", "FLAI_MCP_TOKEN", "/home/op/.flai/serve/agents/assistant-c1"
	st, err := (claudeCode{}).Start(r, Host{})
	if err != nil {
		t.Fatal(err)
	}
	path := "/home/op/.flai/serve/agents/assistant-c1/mcp.json"
	if got := after(st.Argv, "--mcp-config"); got != path || !slices.Contains(st.Argv, "--strict-mcp-config") {
		t.Errorf("--mcp-config = %q: %q", got, st.Argv)
	}
	if want := []string{"FLAI_ROLE=assist"}; !slices.Equal(st.Env, want) {
		t.Errorf("env %q, want %q: the host's claude configuration is the operator's", st.Env, want)
	}
	if len(st.Files) != 1 || st.Files[0].Path != path || st.Files[0].Mode != 0o600 {
		t.Fatalf("files %+v", st.Files)
	}
	var mcp struct {
		MCPServers map[string]struct {
			Type    string            `json:"type"`
			URL     string            `json:"url"`
			Headers map[string]string `json:"headers"`
		} `json:"mcpServers"`
	}
	if err := json.Unmarshal(st.Files[0].Data, &mcp); err != nil || len(mcp.MCPServers) != 1 {
		t.Fatalf("mcp file %s: %v", st.Files[0].Data, err)
	}
	flai := mcp.MCPServers["flai"]
	if want := map[string]string{"Authorization": "Bearer ${FLAI_MCP_TOKEN}", "X-Flai-Agent": "assistant-c1"}; flai.Type != "http" || flai.URL != "${FLAI_MCP_URL}" || !maps.Equal(flai.Headers, want) {
		t.Errorf("mcp server %+v", flai)
	}
	for _, s := range append(append(slices.Clone(st.Argv), st.Env...), string(st.Files[0].Data)) {
		if strings.Contains(s, "tok-sentinel") {
			t.Fatalf("the credential is in the start: %q", s)
		}
	}
	for _, c := range []struct {
		want string
		mod  func(*Request)
	}{
		{"set cache to the absolute path of the run's own folder on the host that the MCP file is written in", func(r *Request) { r.Cache = "runs/c1" }},
		{"set cache to the run's own folder on the host that the MCP file is written in", func(r *Request) { r.Cache = "" }},
		{"set mcp_token_env to the variable that holds the HTTP server's bearer token", func(r *Request) { r.MCPTokenEnv = "" }},
	} {
		x := r
		c.mod(&x)
		if _, err := (claudeCode{}).Start(x, Host{}); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%+v: %v, want %q", x, err, c.want)
		}
	}
}

// S-0223: the template's analyzer definition has the reads, its report's
// edits, the shell, the explorer, and flai's reads, activity log, threads,
// and events, and no item write; S-0224 gives it issue_new and issue_bump,
// and has it file each actionable finding as an issue, bump the open one
// that records it, and link each from its report, but make no story of one,
// so it has no issue_story; the template's settings run flai guard on
// the analyzer's file edits as they do on the planner's and the
// orchestrator's.
func TestTheTemplatesAnalyzerIsHeldToItsReport(t *testing.T) {
	root := filepath.Join("..", "..", "..", "template", "root", ".claude")
	def, err := definition(generatedDefinition(t, filepath.Dir(root), "analyzer"))
	if err != nil {
		t.Fatal(err)
	}
	tools, _ := def["tools"].([]string)
	for _, want := range []string{"Read", "Grep", "Glob", "Edit", "Write", "Bash", "Agent",
		"mcp__flai__prime", "mcp__flai__inbox", "mcp__flai__board", "mcp__flai__item_get", "mcp__flai__doc_get", "mcp__flai__doc_search",
		"mcp__flai__thread_get", "mcp__flai__who_touches", "mcp__flai__activity_log", "mcp__flai__thread_open", "mcp__flai__thread_reply", "mcp__flai__wait_for_events",
		"mcp__flai__issue_new", "mcp__flai__issue_bump"} {
		if !slices.Contains(tools, want) {
			t.Errorf("analyzer.md lacks the tool %s: %v", want, tools)
		}
	}
	for _, never := range []string{"mcp__flai__item_new", "mcp__flai__item_edit", "mcp__flai__item_move", "mcp__flai__issue_story", "mcp__flai__plan", "NotebookEdit"} {
		if slices.Contains(tools, never) {
			t.Errorf("analyzer.md has the tool %s", never)
		}
	}
	prompt, _ := def["prompt"].(string)
	for _, want := range []string{"role `analyze`", "`flai stats --json`", "`design/analysis/<date>-<focus>.md`", "`design/analysis/README.md`", "author no stories",
		// S-0224: each actionable finding filed as an issue, a duplicate bumped, and each linked from the report
		"File each actionable finding as an issue, and make no story of it", "`flai issue list --json`",
		"bump it with `flai issue bump <id> --report <your report>`", "`flai issue new \"<title>\" --class <class> --report <your report> --json`",
		"`impression` for a risk with no measured instance", "`--time-lost-per-cycle`", "`--revenue-per-week` or `--penalty-per-week`", "`--evidence`",
		"`[I-nnnn](../issues/<file>)`", "Never run `flai issue story` or `flai issue close`"} {
		if !strings.Contains(prompt, want) {
			t.Errorf("analyzer.md does not say %q", want)
		}
	}
	data, err := os.ReadFile(filepath.Join(root, "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	var settings struct {
		Hooks map[string][]struct {
			Matcher string `json:"matcher"`
			Hooks   []struct {
				Command string `json:"command"`
			} `json:"hooks"`
		} `json:"hooks"`
	}
	if err := json.Unmarshal(data, &settings); err != nil {
		t.Fatal(err)
	}
	for _, h := range settings.Hooks["PreToolUse"] {
		if h.Matcher != "Edit|MultiEdit|Write|NotebookEdit" {
			continue
		}
		if c := h.Hooks[0].Command; !strings.HasPrefix(c, `[ -n "$FLAI_ROLE" ] || [ -n "$FLAI_STORY" ] || exit 0; `) || !strings.Contains(c, "flai guard 2>&1") {
			t.Errorf("the analyzer's file edits are not guarded: %q", c)
		}
		return
	}
	t.Error("the template's settings have no Edit|MultiEdit|Write|NotebookEdit hook")
}

// ADR-0134: an agent started on a share is told, for each, the conversation,
// the story that shared, the paths, and the split, to keep to it, and to
// answer on the conversation when it no longer fits; one started on none is
// told of none.
func TestAnAgentStartedOnAShareIsToldTheSplit(t *testing.T) {
	if p := mustPrompt(t, req(nil)); strings.Contains(p, "works on a share") || strings.Contains(p, "message_get") {
		t.Errorf("a story started on no share is told of one:\n%s", p)
	}
	r := req(nil)
	r.Shares = []Share{{Conversation: "MS-0007", Holder: "S-0100", Paths: []string{"flai/cmd/serve.go", "docs/guide.md"}, Split: "S-0100 changes the flags;\nS-0104 adds the command."}}
	p := mustPrompt(t, r)
	for _, want := range []string{
		"S-0104 works on a share (ADR-0134): its claim overlaps the claim of another story, whose agent shared the overlapping paths with it and split the work, so the overlap no longer holds it.",
		"On MS-0007, S-0100's agent shared `flai/cmd/serve.go`, `docs/guide.md` with S-0104, split so: \"S-0100 changes the flags; S-0104 adds the command.\".",
		"Keep to the split: in the paths shared, change only what it gives S-0104",
		"Your first inbox lists MS-0007 under messages: read it with the flai MCP tool message_get (flai message show MS-0007 on the host).",
		"If the split no longer fits the work, say so there with message_reply (flai message reply MS-0007 on the host)",
		"Begin with the flai MCP tool story_start with S-0104",
	} {
		if !strings.Contains(p, want) {
			t.Errorf("prompt lacks %q:\n%s", want, p)
		}
	}
	r.Shares = append(r.Shares, Share{Conversation: "MS-0009", Holder: "S-0101", Paths: []string{"design"}, Split: "Each its own section."})
	p = mustPrompt(t, r)
	for _, want := range []string{
		"On MS-0009, S-0101's agent shared `design` with S-0104",
		"Keep to each split",
		"Your first inbox lists MS-0007, MS-0009 under messages: read each with the flai MCP tool message_get (flai message show <MS-nnnn> on the host).",
		"If a split no longer fits the work, say so on its conversation with message_reply (flai message reply <MS-nnnn> on the host)",
	} {
		if !strings.Contains(p, want) {
			t.Errorf("prompt with two shares lacks %q:\n%s", want, p)
		}
	}
}

// litellm is a provider as a harness carries one (ADR-0369): an Anthropic-shaped
// gateway with models for opus and sonnet, and none for haiku.
func litellm() *manifest.Provider {
	return &manifest.Provider{API: manifest.APIAnthropicMessages, BaseURL: "http://127.0.0.1:4000", KeyEnv: "LITELLM_VIRTUAL_KEY",
		Models: map[string]string{"opus": "anthropic/claude-opus-5-5", "sonnet": "anthropic/claude-sonnet-5"}}
}

// withProvider is r on a harness named litellm that carries the provider
// litellm(), as flai serve puts it in the request (ADR-0369 § 2).
func withProvider(r Request) Request {
	r.ProviderName, r.Provider = "litellm", litellm()
	return r
}

// ADR-0129, ADR-0369: on a harness with a provider, claude-code calls the
// gateway at its base URL, with the aliases its models name and an empty
// Anthropic key, and has flai serve copy the key from the variable key_env
// names; the Start holds the name, never the key. With none, it sets
// nothing of the kind.
func TestClaudeCodeCallsTheHarnesssProvider(t *testing.T) {
	t.Setenv("LITELLM_VIRTUAL_KEY", "sk-sentinel-never-in-a-start")
	a := &manifest.Agent{Harness: ClaudeCode, Model: "opus"}
	st, err := (claudeCode{}).Start(req(a), Host{})
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range st.Env {
		if strings.HasPrefix(e, "ANTHROPIC_") {
			t.Errorf("no provider, yet %q is set", e)
		}
	}
	if st.EnvFrom != nil {
		t.Errorf("no provider, yet EnvFrom %v", st.EnvFrom)
	}

	st, err = (claudeCode{}).Start(withProvider(req(a)), Host{})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"ANTHROPIC_BASE_URL=http://127.0.0.1:4000", "ANTHROPIC_API_KEY=", "ANTHROPIC_DEFAULT_OPUS_MODEL=anthropic/claude-opus-5-5", "ANTHROPIC_DEFAULT_SONNET_MODEL=anthropic/claude-sonnet-5"}
	if !slices.Equal(st.Env, want) {
		t.Errorf("env %q, want %q", st.Env, want)
	}
	if len(st.EnvFrom) != 1 || st.EnvFrom["ANTHROPIC_AUTH_TOKEN"] != "LITELLM_VIRTUAL_KEY" {
		t.Errorf("EnvFrom %v, want ANTHROPIC_AUTH_TOKEN from LITELLM_VIRTUAL_KEY", st.EnvFrom)
	}
	if got := after(st.Argv, "--model"); got != "opus" {
		t.Errorf("--model = %q, want the agent's own", got)
	}
	for _, s := range append(slices.Clone(st.Argv), st.Env...) {
		if strings.Contains(s, "sk-sentinel") {
			t.Fatalf("the key is in the start: %q", s)
		}
	}
	for _, e := range st.Env {
		if strings.Contains(e, "LITELLM_VIRTUAL_KEY") {
			t.Errorf("the key's variable is assigned in Env: %q", e)
		}
	}
}

// ADR-0129, ADR-0369: claude speaks anthropic-messages alone, so a harness
// whose provider speaks another api is refused, naming the harness and the
// fix.
func TestClaudeCodeRefusesAProviderItCannotSpeak(t *testing.T) {
	r := withProvider(req(&manifest.Agent{Harness: ClaudeCode}))
	r.ProviderName = "Claude Code (LiteLLM)"
	r.Provider.API = manifest.APIOpenAIChat
	_, err := (claudeCode{}).Start(r, Host{})
	if err == nil {
		t.Fatal("an openai-chat provider: started")
	}
	for _, want := range []string{"the provider of harness Claude Code (LiteLLM) speaks openai-chat", "claude-code speaks anthropic-messages", "flai serve agent harness 'Claude Code (LiteLLM)' --api anthropic-messages", "run the agent on a harness whose provider speaks it"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("refusal lacks %q: %v", want, err)
		}
	}
}

// ADR-0129, ADR-0369: a strategic agent's session goes through the same
// Start, and so calls its harness's provider the same way.
func TestClaudeCodeStartsAStrategicAgentOnItsProvider(t *testing.T) {
	root := t.TempDir()
	r := withProvider(planReq("E-0016", &manifest.Agent{Harness: ClaudeCode}))
	r.Root = root
	st, err := (claudeCode{}).Start(r, Host{})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"FLAI_ROLE=plan", "FLAI_ITEM=E-0016", "ANTHROPIC_BASE_URL=http://127.0.0.1:4000", "ANTHROPIC_API_KEY=", "ANTHROPIC_DEFAULT_OPUS_MODEL=anthropic/claude-opus-5-5", "ANTHROPIC_DEFAULT_SONNET_MODEL=anthropic/claude-sonnet-5"}
	if !slices.Equal(st.Env, want) {
		t.Errorf("env %q, want %q", st.Env, want)
	}
	if st.EnvFrom["ANTHROPIC_AUTH_TOKEN"] != "LITELLM_VIRTUAL_KEY" {
		t.Errorf("EnvFrom %v", st.EnvFrom)
	}
}

// ADR-0129, ADR-0369: the operator's command is told its harness's
// provider, by the harness's name, its api, base URL, and the name of its
// key's variable, and gets the harness's name as {provider} in its
// arguments, whatever the api; it reads the key itself. With no provider it
// is told nothing of one.
func TestTheOperatorsCommandGetsTheProvider(t *testing.T) {
	t.Setenv("LITELLM_VIRTUAL_KEY", "sk-sentinel-never-in-a-start")
	host := Host{Program: "run-agent", Args: []string{"--provider={provider}", "{story}"}}
	st, err := (command{}).Start(req(nil), host)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"run-agent", "--provider=", "S-0104"}; !slices.Equal(st.Argv, want) {
		t.Errorf("no provider: argv %q, want %q", st.Argv, want)
	}
	for _, e := range st.Env {
		if strings.HasPrefix(e, "FLAI_PROVIDER") {
			t.Errorf("no provider, yet %q is set", e)
		}
	}
	r := withProvider(req(nil))
	r.ProviderName = "gateway"
	r.Provider.API = manifest.APIOpenAIChat
	st, err = (command{}).Start(r, host)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"run-agent", "--provider=gateway", "S-0104"}; !slices.Equal(st.Argv, want) {
		t.Errorf("argv %q, want %q", st.Argv, want)
	}
	for _, want := range []string{"FLAI_PROVIDER=gateway", "FLAI_PROVIDER_API=openai-chat", "FLAI_PROVIDER_BASE_URL=http://127.0.0.1:4000", "FLAI_PROVIDER_KEY_ENV=LITELLM_VIRTUAL_KEY"} {
		if !slices.Contains(st.Env, want) {
			t.Errorf("env lacks %q: %q", want, st.Env)
		}
	}
	if st.EnvFrom != nil {
		t.Errorf("the command reads its key itself, yet EnvFrom %v", st.EnvFrom)
	}
	for _, s := range append(slices.Clone(st.Argv), st.Env...) {
		if strings.Contains(s, "sk-sentinel") {
			t.Fatalf("the key is in the start: %q", s)
		}
	}
}

// containerReq is a story's request as pilot reads it in a container: the
// host's HTTP MCP server by its variables' names, and the mounted cache.
func containerReq(a *manifest.Agent) Request {
	r := req(a)
	r.Inner, r.MCPURLEnv, r.MCPTokenEnv, r.Cache = ClaudeCode, "FLAI_MCP_URL", "FLAI_MCP_TOKEN", "/cache"
	return r
}

// S-0507: in a container, claude-code reaches the host's HTTP MCP server
// through a file under the cache that the starter writes, naming the URL and
// the token by their variables, so that no token is ever in the start, and
// keeps its configuration in the cache; on the host nothing changes.
func TestClaudeCodeInAContainerReachesTheHostsHTTPServer(t *testing.T) {
	t.Setenv("FLAI_MCP_TOKEN", "tok-sentinel-never-in-a-start")
	t.Setenv("FLAI_MCP_URL", "http://host.docker.internal:4242/mcp")
	a := &manifest.Agent{Harness: ClaudeCode, Model: "claude-opus-5-5"}
	host, err := (claudeCode{}).Start(req(a), Host{})
	if err != nil {
		t.Fatal(err)
	}
	if host.Files != nil || slices.ContainsFunc(host.Env, func(e string) bool { return strings.HasPrefix(e, "CLAUDE_CONFIG_DIR=") }) {
		t.Fatalf("a start on the host writes no file and keeps claude's own configuration: %v %q", host.Files, host.Env)
	}
	// over stdio no 60-second limit applies, so the host's configuration names no timeout
	if stdio := after(host.Argv, "--mcp-config"); stdio == "" || strings.Contains(stdio, "timeout") {
		t.Errorf("the stdio MCP configuration %q names a timeout, or is missing", stdio)
	}
	for _, mcpHost := range []string{"", "FLAI_MCP_HOST"} {
		r := containerReq(a)
		r.MCPHostEnv = mcpHost
		st, err := (claudeCode{}).Start(r, Host{})
		if err != nil {
			t.Fatal(err)
		}
		if got := after(st.Argv, "--mcp-config"); got != "/cache/mcp.json" || !slices.Contains(st.Argv, "--strict-mcp-config") {
			t.Errorf("--mcp-config = %q: %q", got, st.Argv)
		}
		// past the MCP configuration and the prompt, which closes tasks with
		// task_done there (I-0272), the argv is the host's
		if p := after(st.Argv, "-p"); !strings.Contains(p, "close it with the flai MCP tool task_done") {
			t.Errorf("the container's prompt does not close tasks with task_done: %q", p)
		}
		cargv, hargv := slices.Clone(st.Argv), slices.Clone(host.Argv)
		cargv[slices.Index(cargv, "-p")+1], hargv[slices.Index(hargv, "-p")+1] = "", ""
		i, j := slices.Index(cargv, "--mcp-config"), slices.Index(hargv, "--mcp-config")
		if !slices.Equal(cargv[:i], hargv[:j]) || !slices.Equal(cargv[i+2:], hargv[j+2:]) {
			t.Errorf("container argv %q\nhost argv %q", st.Argv, host.Argv)
		}
		if !slices.Contains(st.Env, "CLAUDE_CONFIG_DIR=/cache/claude") {
			t.Errorf("env lacks CLAUDE_CONFIG_DIR: %q", st.Env)
		}
		if len(st.Files) != 1 || st.Files[0].Path != "/cache/mcp.json" || st.Files[0].Mode != 0o600 {
			t.Fatalf("files %+v", st.Files)
		}
		var mcp struct {
			MCPServers map[string]struct {
				Type    string            `json:"type"`
				URL     string            `json:"url"`
				Headers map[string]string `json:"headers"`
				Timeout int64             `json:"timeout"`
			} `json:"mcpServers"`
		}
		if err := json.Unmarshal(st.Files[0].Data, &mcp); err != nil || len(mcp.MCPServers) != 1 {
			t.Fatalf("mcp file %s: %v", st.Files[0].Data, err)
		}
		flai := mcp.MCPServers["flai"]
		// ADR-0258: the per-server timeout lifts Claude Code's 60 seconds for a call that does work
		if flai.Timeout != 1800000 || flai.Timeout != mcphttp.ClientTimeout.Milliseconds() {
			t.Errorf("the MCP file's timeout is %d ms, want mcphttp.ClientTimeout, 1800000: %s", flai.Timeout, st.Files[0].Data)
		}
		want := map[string]string{"Authorization": "Bearer ${FLAI_MCP_TOKEN}", "X-Flai-Agent": "agent-S-0104"}
		if mcpHost != "" {
			want["Host"] = "${FLAI_MCP_HOST}"
		}
		if flai.Type != "http" || flai.URL != "${FLAI_MCP_URL}" || !maps.Equal(flai.Headers, want) {
			t.Errorf("host env %q: server %+v, want headers %v", mcpHost, flai, want)
		}
		for _, s := range append(append(slices.Clone(st.Argv), st.Env...), string(st.Files[0].Data)) {
			if strings.Contains(s, "tok-sentinel") || strings.Contains(s, "host.docker.internal") {
				t.Fatalf("a variable's value is in the start: %q", s)
			}
		}
	}
	// no agent's name, no X-Flai-Agent
	r := containerReq(a)
	r.Name = ""
	st, err := (claudeCode{}).Start(r, Host{})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(st.Files[0].Data), "X-Flai-Agent") {
		t.Errorf("X-Flai-Agent with no name: %s", st.Files[0].Data)
	}
	// the operator's command ignores the container fields
	cmdHost, _ := (command{}).Start(req(a), Host{Program: "run-agent"})
	cmd, _ := (command{}).Start(containerReq(a), Host{Program: "run-agent"})
	if !slices.Equal(cmd.Argv, cmdHost.Argv) || !slices.Equal(cmd.Env, cmdHost.Env) || cmd.Files != nil {
		t.Errorf("command in a container %+v, on the host %+v", cmd, cmdHost)
	}
}

// S-0507: pilot resumes the session its cache records, and starts it anew
// otherwise; Resume without a session starts none.
func TestPilotResumesTheSessionItsCacheRecords(t *testing.T) {
	r := containerReq(&manifest.Agent{Harness: ClaudeCode})
	r.Session = "5f0c7d0e-1b2a-4c3d-8e9f-0a1b2c3d4e5f"
	st, _ := (claudeCode{}).Start(r, Host{})
	if after(st.Argv, "--session-id") != r.Session || slices.Contains(st.Argv, "--resume") {
		t.Fatalf("first start: %q", st.Argv)
	}
	r.Resume = true
	st, _ = (claudeCode{}).Start(r, Host{})
	if after(st.Argv, "--resume") != r.Session || slices.Contains(st.Argv, "--session-id") {
		t.Fatalf("resumed: %q", st.Argv)
	}
	r.Session = ""
	st, _ = (claudeCode{}).Start(r, Host{})
	if slices.Contains(st.Argv, "--resume") || slices.Contains(st.Argv, "--session-id") {
		t.Fatalf("no session: %q", st.Argv)
	}
}

// S-0507: a container start that cannot reach the host's server is refused
// with what to set.
func TestClaudeCodeRefusesAContainerStartItCannotConnect(t *testing.T) {
	for name, c := range map[string]struct {
		change func(*Request)
		want   string
	}{
		"no token":       {func(r *Request) { r.MCPTokenEnv = "" }, "set mcp_token_env"},
		"no cache":       {func(r *Request) { r.Cache = "" }, "set cache"},
		"relative cache": {func(r *Request) { r.Cache = "cache" }, "absolute path"},
		"not a variable": {func(r *Request) { r.MCPHostEnv = "HOST}" }, "mcp_host_env"},
	} {
		r := containerReq(&manifest.Agent{Harness: ClaudeCode})
		c.change(&r)
		_, err := (claudeCode{}).Start(r, Host{})
		if err == nil || !strings.Contains(err.Error(), c.want) || strings.Contains(err.Error(), "\n") {
			t.Errorf("%s: %v, want one line with %q", name, err, c.want)
		}
	}
}

// S-0507: pilot's start request is a Request, its container fields under
// their own names; Resume is pilot's to set, never the request's.
func TestAStartRequestDecodesTheContainerFields(t *testing.T) {
	in := `{"Story":"S-0104","Name":"agent-S-0104","inner":"claude-code","mcp_url_env":"FLAI_MCP_URL","mcp_token_env":"FLAI_MCP_TOKEN","mcp_host_env":"FLAI_MCP_HOST","cache":"/cache","Resume":true}`
	var r Request
	if err := json.Unmarshal([]byte(in), &r); err != nil {
		t.Fatal(err)
	}
	if r.Story != "S-0104" || r.Name != "agent-S-0104" || r.Inner != ClaudeCode || r.MCPURLEnv != "FLAI_MCP_URL" || r.MCPTokenEnv != "FLAI_MCP_TOKEN" || r.MCPHostEnv != "FLAI_MCP_HOST" || r.Cache != "/cache" || r.Resume {
		t.Fatalf("decoded %+v", r)
	}
	out, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	var back Request
	if err := json.Unmarshal(out, &back); err != nil || back.Inner != r.Inner || back.MCPURLEnv != r.MCPURLEnv || back.MCPTokenEnv != r.MCPTokenEnv || back.MCPHostEnv != r.MCPHostEnv || back.Cache != r.Cache {
		t.Fatalf("round trip %s: %+v %v", out, back, err)
	}
	if strings.Contains(string(out), "Resume") {
		t.Errorf("Resume is encoded: %s", out)
	}
	// a host request encodes none of them
	host, _ := json.Marshal(req(nil))
	for _, k := range []string{"inner", "mcp_url_env", "mcp_token_env", "mcp_host_env", "cache"} {
		if strings.Contains(string(host), `"`+k+`"`) {
			t.Errorf("a host request encodes %s: %s", k, host)
		}
	}
}

// reviewerFile is a role a project defines (ADR-0207): reviewer, in role
// review, on a story, with a baseline and the project's additions.
const reviewerFile = `---
title: Reviewer
updated: 2026-10-28
status: active
name: reviewer
role: review
definition:
  description: Reviews a story against the conventions, for flai serve.
  tools: [Read, Grep, mcp__flai__item_get]
  model: inherit
action: review
trigger:
  - asked
item: [story]
topics: [planning]
works_story: false
charge: none
tools: []
commands: []
files: []
permissions: []
---

You are the reviewer: read the story and say what it lacks.

<!-- system-flow:end-of-baseline -->

## Project additions

Review its touches too.
`

// reviewerBody is reviewerFile's body as its definition's prompt: the
// baseline and the additions, without the marker's line.
const reviewerBody = "You are the reviewer: read the story and say what it lacks.\n\n## Project additions\n\nReview its touches too."

// reviewer is reviewerFile, read as flai reads a role file.
func reviewer(t *testing.T) *roles.Role {
	t.Helper()
	f, p := roles.Parse("design/workflows/roles/reviewer.md", reviewerFile)
	if p != nil {
		t.Fatal(p)
	}
	return &f
}

// reviewReq starts reviewer on item, with two inputs.
func reviewReq(t *testing.T, item string, a *manifest.Agent) Request {
	return Request{Role: "review", RoleFile: reviewer(t), Item: item, Root: "/p/flow", Project: "flow", Agent: a, Name: RoleAgent("reviewer", item), Flai: "/usr/local/bin/flai",
		Inputs: []Input{{Name: "depth", Value: "thorough"}, {Name: "scope", Value: "touches\n  and criteria"}}}
}

// S-0417, ADR-0207 §2: a defined role's run works under its name, or
// <name>-<item> on an item.
func TestADefinedRoleWorksUnderItsNameAndItem(t *testing.T) {
	if got := RoleAgent("reviewer", "S-0001"); got != "reviewer-S-0001" {
		t.Errorf("on an item: %q", got)
	}
	if got := RoleAgent("reviewer", ""); got != "reviewer" {
		t.Errorf("on none: %q", got)
	}
}

// S-0417, ADR-0207 §4: a defined role's prompt is its file's body, without
// the marker's line, with its item, read with item_get, and the run's inputs
// in the order given; it primes with its verb and its item, keeps to what
// its file allows, asks on a thread, and ends with a summary for its
// activity document. On no item it primes with its verb alone.
func TestADefinedRolesPromptIsItsBodyWithItsItemAndInputs(t *testing.T) {
	p := mustPrompt(t, reviewReq(t, "S-0001", nil))
	for _, w := range []string{
		"You are reviewer-S-0001, the reviewer role this project defines in design/workflows/roles/reviewer.md, started by flai serve on this host because the operator asked for a run of it on S-0001, in the project at /p/flow.",
		reviewerBody,
		"This run is on S-0001: read it with the flai MCP tool item_get",
		"Prime your session with flai prime --role review --story S-0001 (or the flai MCP tool prime with role review and story S-0001), which prints the conventions you work by and what S-0001 names whole",
		"Call the flai MCP tool inbox",
		"The run's inputs, in the order given:\n\n- depth: thorough\n- scope: touches and criteria",
		"flai guard holds every call you make to what your role file allows: never work around a refusal",
		"ask with the flai MCP tool thread_open on S-0001, your recommended answer first",
		"End with a one-line summary of what you did: flai serve logs the run's activity in wip/agents/reviewer.md with it",
	} {
		if !strings.Contains(p, w) {
			t.Errorf("the reviewer's prompt lacks %q:\n%s", w, p)
		}
	}
	for _, never := range []string{roles.Marker, "story_start", "flai stream open", "worktree", "As the planner", "close-out"} {
		if strings.Contains(p, never) {
			t.Errorf("the reviewer's prompt says %q:\n%s", never, p)
		}
	}

	none := reviewReq(t, "", nil)
	none.Inputs = nil
	p = mustPrompt(t, none)
	for _, w := range []string{
		"You are reviewer, the reviewer role this project defines in design/workflows/roles/reviewer.md, started by flai serve on this host because the operator asked for a run of it, in the project at /p/flow.",
		"This run is on no item",
		"Prime your session with flai prime --role review (or the flai MCP tool prime with role review), which prints the conventions you work by, and briefs",
		"The run has no inputs.",
		"thread_open on the item it concerns",
	} {
		if !strings.Contains(p, w) {
			t.Errorf("on no item, the reviewer's prompt lacks %q:\n%s", w, p)
		}
	}
}

// S-0417, ADR-0207 §4, TH-0471 answer 6: claude-code runs a defined role's
// session as the definition flai generates from its file, passed in
// --agents under its name beside the sub-agents' and selected with
// --agent, named for the project, the role, and the item, its MCP server
// told its name; its environment is its name, its verb, and its item. It
// reads and writes nothing under .claude/ for it: a project with no .claude
// folder starts it, and is left without one.
func TestClaudeCodeStartsADefinedRole(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, ".claude", "agents")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "explorer.md"), []byte("---\nname: explorer\ndescription: Searches.\ntools: Read\nmodel: haiku\n---\n\nYou are the explorer.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := reviewReq(t, "S-0001", &manifest.Agent{Harness: ClaudeCode, Model: "claude-opus-5-5", Roles: map[string]manifest.Role{"explore": {Model: "claude-haiku-4-5"}}})
	r.Root = root
	st, err := (claudeCode{}).Start(r, Host{})
	if err != nil {
		t.Fatal(err)
	}
	if p := st.Argv[2]; !strings.Contains(p, "You are reviewer-S-0001, the reviewer role") || !strings.Contains(p, reviewerBody) {
		t.Errorf("prompt: %s", p)
	}
	for flag, want := range map[string]string{"--agent": "reviewer", "--model": "claude-opus-5-5", "--name": "flow reviewer S-0001", "--permission-prompt-tool": PermissionPromptTool} {
		if got := after(st.Argv, flag); got != want {
			t.Errorf("%s = %q, want %q (%q)", flag, got, want, st.Argv)
		}
	}
	if mcp := after(st.Argv, "--mcp-config"); !strings.Contains(mcp, `["mcp","--agent","reviewer-S-0001"]`) {
		t.Errorf("--mcp-config %s", mcp)
	}
	var agents map[string]map[string]any
	if err := json.Unmarshal([]byte(after(st.Argv, "--agents")), &agents); err != nil {
		t.Fatalf("--agents: %v in %v", err, st.Argv)
	}
	want := map[string]any{"description": "Reviews a story against the conventions, for flai serve.", "tools": []any{"Read", "Grep", "mcp__flai__item_get"}, "prompt": reviewerBody, "model": "claude-opus-5-5"}
	if len(agents) != 2 || agents["explorer"]["model"] != "claude-haiku-4-5" || !reflect.DeepEqual(agents["reviewer"], want) {
		t.Errorf("--agents %v, want reviewer %v", agents, want)
	}
	if want := []string{"FLAI_AGENT=reviewer-S-0001", "FLAI_ROLE=review", "FLAI_ITEM=S-0001"}; !slices.Equal(st.Env, want) {
		t.Errorf("env %q, want %q", st.Env, want)
	}

	// no .claude folder, no item, and no model of the agent's: the file's
	// inherit leaves the model to the session, and nothing is written
	bare := reviewReq(t, "", nil)
	bare.Root = t.TempDir()
	st, err = (claudeCode{}).Start(bare, Host{})
	if err != nil {
		t.Fatal(err)
	}
	agents = nil
	if err := json.Unmarshal([]byte(after(st.Argv, "--agents")), &agents); err != nil {
		t.Fatalf("--agents: %v in %v", err, st.Argv)
	}
	if _, ok := agents["reviewer"]["model"]; len(agents) != 1 || ok || slices.Contains(st.Argv, "--model") {
		t.Errorf("an inherited model: --agents %v, argv %q", agents, st.Argv)
	}
	if got := after(st.Argv, "--name"); got != "flow reviewer" || after(st.Argv, "--agent") != "reviewer" {
		t.Errorf("--name %q, argv %q", got, st.Argv)
	}
	if want := []string{"FLAI_AGENT=reviewer", "FLAI_ROLE=review"}; !slices.Equal(st.Env, want) {
		t.Errorf("env %q, want %q", st.Env, want)
	}
	if _, err := os.Stat(filepath.Join(bare.Root, ".claude")); !os.IsNotExist(err) {
		t.Errorf("a .claude folder was made: %v", err)
	}

	// the file's own model holds when the agent names none
	sonnet := reviewReq(t, "S-0001", nil)
	sonnet.RoleFile.Definition.Model = "sonnet"
	if def, err := roleDefinition(sonnet.RoleFile, sonnet.Agent); err != nil || def["model"] != "sonnet" {
		t.Errorf("the file's model: %v, %v", def, err)
	}

	// the operator's command is told its name, its verb, its item, and its
	// inputs, with no prompt
	cmd, err := (command{}).Start(reviewReq(t, "S-0001", nil), Host{Program: "run-agent", Args: []string{"{story}"}})
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"run-agent", ""}; !slices.Equal(cmd.Argv, want) {
		t.Errorf("argv %q, want %q", cmd.Argv, want)
	}
	for _, w := range []string{"FLAI_AGENT=reviewer-S-0001", "FLAI_ROLE=review", "FLAI_ITEM=S-0001", `FLAI_INPUTS=[{"name":"depth","value":"thorough"},{"name":"scope","value":"touches\n  and criteria"}]`} {
		if !slices.Contains(cmd.Env, w) {
			t.Errorf("command env %q lacks %q", cmd.Env, w)
		}
	}
}

// S-0417: a defined role is refused a story to work, an item its file does
// not take, a run in another role or under another name, a focus, a since,
// and a sub-agent's name or verb; claude-code refuses one whose definition
// lacks a description, tools, or a body, naming flai check. Inputs are
// refused to every other agent.
func TestADefinedRoleIsRefusedWhatItsFileDoesNotTake(t *testing.T) {
	for _, c := range []struct {
		want   string
		claude bool // claude-code alone refuses it
		mod    func(*Request)
	}{
		{"the role reviewer was given story S-0104 to work; flai starts a role a project defines on its item, never to work a story", false, func(r *Request) { r.Story = "S-0104" }},
		{`the role reviewer takes story, as its file design/workflows/roles/reviewer.md says, and "E-0001" is none`, false, func(r *Request) { r.Item, r.Name = "E-0001", "reviewer-E-0001" }},
		{"the role reviewer was given S-0001, and its file design/workflows/roles/reviewer.md says it takes no item", false, func(r *Request) { r.RoleFile.Item = roles.Kinds{} }},
		{`the role reviewer runs in role review, as its file design/workflows/roles/reviewer.md says, and was started in role "plan"`, false, func(r *Request) { r.Role = "plan" }},
		{`the role reviewer's run works under the name reviewer-S-0001, and was started as "reviewer"; start it as reviewer-S-0001`, false, func(r *Request) { r.Name = "reviewer" }},
		{`only the analyzer takes a focus; start this agent without "risk"`, false, func(r *Request) { r.Focus = "risk" }},
		{`only the curator takes a since; start this agent without "2026-10-20"`, false, func(r *Request) { r.Since = "2026-10-20" }},
		{"is named explorer, a sub-agent's definition", false, func(r *Request) { r.RoleFile.Name, r.Name = "explorer", "explorer-S-0001" }},
		{`gives reviewer no role of its own, "verify"`, false, func(r *Request) { r.RoleFile.Role, r.Role = "verify", "verify" }},
		{"the role reviewer runs as the agent reviewer, which flai generates from its file design/workflows/roles/reviewer.md, and the file has no definition.description; flai check reports what it lacks", true, func(r *Request) { r.RoleFile.Definition.Description = " " }},
		{"and the file has no definition.tools; flai check", true, func(r *Request) { r.RoleFile.Definition.Tools = []string{} }},
		{"and the file has no definition.description and no definition.tools and no body", true, func(r *Request) {
			r.RoleFile.Definition = roles.Definition{Model: "inherit"}
			r.RoleFile.Body = "\n" + roles.Marker + "\n"
		}},
	} {
		x := reviewReq(t, "S-0001", nil)
		x.Root = t.TempDir()
		c.mod(&x)
		if _, err := (claudeCode{}).Start(x, Host{}); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("claude-code: %v, want %q", err, c.want)
		}
		_, err := (command{}).Start(x, Host{Program: "run"})
		if c.claude && err != nil {
			t.Errorf("command: %v, want none", err)
		}
		if !c.claude && (err == nil || !strings.Contains(err.Error(), c.want)) {
			t.Errorf("command: %v, want %q", err, c.want)
		}
	}
	for name, x := range map[string]Request{"story": req(nil), "planner": planReq("E-0016", nil)} {
		x.Inputs = []Input{{Name: "depth", Value: "thorough"}}
		for an, ad := range map[string]Adapter{ClaudeCode: claudeCode{}, Command: command{}} {
			if _, err := ad.Start(x, Host{Program: "run"}); err == nil || !strings.Contains(err.Error(), "only a role a project defines, and the merger on a story's rebase merge, take inputs") {
				t.Errorf("%s: a %s with inputs: %v", an, name, err)
			}
		}
	}
}

// ADR-0398 §4: claude-code starts the merger as its own definition, the
// baseline's when the start gives no role file, with its start prompt
// rendered over the run, in role merge alone; a merger given a story or an
// item is refused.
func TestClaudeCodeStartsTheMerger(t *testing.T) {
	r := Request{Role: "merge", Root: t.TempDir(), Project: "flow", Agent: &manifest.Agent{Harness: ClaudeCode, Model: "claude-opus-5-5"}, Name: "merger", Flai: "/usr/local/bin/flai"}
	st, err := (claudeCode{}).Start(r, Host{})
	if err != nil {
		t.Fatal(err)
	}
	if p := st.Argv[2]; !strings.Contains(p, "You are merger, the merger, started by flai serve") || !strings.Contains(p, "in the project at "+r.Root) {
		t.Errorf("prompt: %s", p)
	}
	if got := after(st.Argv, "--agent"); got != "merger" {
		t.Errorf("--agent = %q (%q)", got, st.Argv)
	}
	var agents map[string]map[string]any
	if err := json.Unmarshal([]byte(after(st.Argv, "--agents")), &agents); err != nil {
		t.Fatalf("--agents: %v in %v", err, st.Argv)
	}
	if len(agents) != 1 || !reflect.DeepEqual(agents["merger"], baselineAgent(t, "merge", "claude-opus-5-5")) {
		t.Errorf("--agents %v", agents)
	}
	if want := []string{"FLAI_ROLE=merge"}; !slices.Equal(st.Env, want) {
		t.Errorf("env %q, want %q", st.Env, want)
	}
	for _, bad := range []Request{{Role: "merge", Story: "S-0104"}, {Role: "merge", Item: "S-0104"}} {
		if _, err := roleEnv(bad); err == nil || !strings.Contains(err.Error(), "the merger was given") {
			t.Errorf("roleEnv(%+v) = %v, want refused", bad, err)
		}
	}
}

// ADR-0433: claude-code starts the delegate as its own definition, the
// baseline's when the start gives no role file, in role decide, with its
// reasons in its environment and, each a line, in its start prompt; with none
// it is told none. A delegate given a story or an item is refused.
func TestClaudeCodeStartsTheDelegateForItsReasons(t *testing.T) {
	reasons := []string{"thread TH-0007 awaits the operator: Which way", "thread TH-0009 awaits the operator: And then"}
	r := Request{Role: "decide", Root: t.TempDir(), Project: "flow", Agent: &manifest.Agent{Harness: ClaudeCode, Model: "claude-opus-5-5"}, Name: "delegate", Flai: "/usr/local/bin/flai", Reasons: reasons}
	st, err := (claudeCode{}).Start(r, Host{})
	if err != nil {
		t.Fatal(err)
	}
	if p := st.Argv[2]; !strings.Contains(p, "You are delegate, the delegate, started by flai serve") || !strings.Contains(p, "\n- "+reasons[0]+"\n- "+reasons[1]+"\n") {
		t.Errorf("prompt: %s", p)
	}
	if got := after(st.Argv, "--agent"); got != "delegate" {
		t.Errorf("--agent = %q (%q)", got, st.Argv)
	}
	var agents map[string]map[string]any
	if err := json.Unmarshal([]byte(after(st.Argv, "--agents")), &agents); err != nil {
		t.Fatalf("--agents: %v in %v", err, st.Argv)
	}
	if len(agents) != 1 || !reflect.DeepEqual(agents["delegate"], baselineAgent(t, "decide", "claude-opus-5-5")) {
		t.Errorf("--agents %v", agents)
	}
	if want := []string{"FLAI_ROLE=decide", ReasonsEnv + "=" + strings.Join(reasons, "\n")}; !slices.Equal(st.Env, want) {
		t.Errorf("env %q, want %q", st.Env, want)
	}
	if env, err := roleEnv(Request{Role: "decide"}); err != nil || !slices.Equal(env, []string{"FLAI_ROLE=decide"}) {
		t.Errorf("with no reasons: %q, %v", env, err)
	}
	for _, bad := range []Request{{Role: "decide", Story: "S-0104"}, {Role: "decide", Item: "S-0104"}} {
		if _, err := roleEnv(bad); err == nil || !strings.Contains(err.Error(), "the delegate was given") {
			t.Errorf("roleEnv(%+v) = %v, want refused", bad, err)
		}
	}
}

// ADR-0400 §3: the merger started for a story's rebase merge is told the
// story, its worktree, the round, and its conflicting paths as its inputs,
// which its start prompt names with --story, and its environment names the
// story to flai guard in FLAI_MERGE_STORY; no other agent is started for a
// story's merge, and the merger takes inputs only for one.
func TestClaudeCodeStartsTheMergerOnAStorysRebaseMerge(t *testing.T) {
	r := Request{Role: "merge", Root: t.TempDir(), Project: "flow", Agent: &manifest.Agent{Harness: ClaudeCode, Model: "claude-opus-5-5"}, Name: "merger", Flai: "/usr/local/bin/flai",
		MergeStory: "S-0007", Inputs: []Input{{Name: "story", Value: "S-0007"}, {Name: "worktree", Value: ".flai-cache/worktrees/S-0007"}, {Name: "round", Value: "1"}, {Name: "paths", Value: "flai/a.go (pending)"}}}
	st, err := (claudeCode{}).Start(r, Host{})
	if err != nil {
		t.Fatal(err)
	}
	p := st.Argv[2]
	for _, want := range []string{"You are merger, the merger, started by flai serve on this host because a story's rebase onto main stopped on conflicts", "- story: S-0007\n", "- worktree: .flai-cache/worktrees/S-0007\n", "- paths: flai/a.go (pending)", "flai upgrade resolve --story <story> <path> <block> --note"} {
		if !strings.Contains(p, want) {
			t.Errorf("prompt without %q:\n%s", want, p)
		}
	}
	if strings.Contains(p, "a template upgrade session is open") {
		t.Errorf("the story's prompt names the template upgrade session:\n%s", p)
	}
	if want := []string{"FLAI_ROLE=merge", "FLAI_MERGE_STORY=S-0007"}; !slices.Equal(st.Env, want) {
		t.Errorf("env %q, want %q", st.Env, want)
	}
	for _, c := range []struct {
		r    Request
		want string
	}{
		{Request{Role: "curate", MergeStory: "S-0007"}, "only the merger is started for a story's rebase merge"},
		{Request{Role: "merge", Inputs: []Input{{Name: "story", Value: "S-0007"}}}, "only a role a project defines, and the merger on a story's rebase merge, take inputs"},
		{Request{Role: "merge", MergeStory: "S-7; rm"}, "which is not a story's ID"},
	} {
		if _, err := roleEnv(c.r); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("roleEnv(%+v) = %v, want %q", c.r, err, c.want)
		}
	}
}

// S-1063 criterion 4, ADR-0407 §3: a role the project defines that flai
// serve starts for its events, a reply on a thread its run owns among them,
// is told the reasons: its environment holds FLAI_REASONS, one a line, on the
// operator's command and on claude-code alike, and its start prompt's fields
// carry them, so that a start that names .Reasons writes each. A run with
// none is told none, and a story's agent is still refused them.
func TestADefinedRoleStartedForAReplyIsToldItsThread(t *testing.T) {
	reasons := []string{"thread TH-0007 has a reply to reviewer-S-0001: Which way", "moved S-0001 to review: Reviewed"}
	env := ReasonsEnv + "=" + strings.Join(reasons, "\n")
	r := reviewReq(t, "S-0001", nil)
	r.Inputs = nil
	r.Reasons = reasons
	cmd, err := (command{}).Start(r, Host{Program: "run-agent"})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(cmd.Env, env) {
		t.Errorf("command env %q lacks %q", cmd.Env, env)
	}
	r.Root = t.TempDir()
	st, err := (claudeCode{}).Start(r, Host{})
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"FLAI_AGENT=reviewer-S-0001", "FLAI_ROLE=review", "FLAI_ITEM=S-0001", env}; !slices.Equal(st.Env, want) {
		t.Errorf("claude-code env %q, want %q", st.Env, want)
	}
	if f := startFields(r, *r.RoleFile); len(f.Reasons) != 2 || f.Reasons[0].Line != reasons[0] || f.Reasons[1].Line != reasons[1] || f.Primed {
		t.Errorf("start fields' reasons %+v, primed %t; want both lines, unprimed", f.Reasons, f.Primed)
	}
	file := *r.RoleFile
	file.Start = "You are {{.Name}}, started for:{{range .Reasons}}\n- {{.Line}}{{end}}"
	told := r
	told.RoleFile = &file
	if p := mustPrompt(t, told); !strings.Contains(p, "started for:\n- "+reasons[0]+"\n- "+reasons[1]) {
		t.Errorf("a start naming .Reasons does not write them:\n%s", p)
	}

	none := reviewReq(t, "S-0001", nil)
	none.Inputs = nil
	cmd, err = (command{}).Start(none, Host{Program: "run-agent"})
	if err != nil {
		t.Fatal(err)
	}
	if slices.ContainsFunc(cmd.Env, func(e string) bool { return strings.HasPrefix(e, ReasonsEnv+"=") }) {
		t.Errorf("a run with no reasons was told some: %q", cmd.Env)
	}
	story := req(nil)
	story.Reasons = reasons
	if _, err := roleEnv(story); err == nil || !strings.Contains(err.Error(), "only the orchestrator, the delegate, and a role the project defines are started for reasons") {
		t.Errorf("a story's agent given reasons: %v", err)
	}
}
