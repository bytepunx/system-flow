package harness

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/protected"
	"github.com/bytepunx/system-flow/flai/internal/roles"
)

// openCodeAgent is a story's agent on opencode with model.
func openCodeAgent(model string) *manifest.Agent {
	return &manifest.Agent{Harness: OpenCode, Model: model}
}

// S-0406: the opencode adapter is the harness a story names as opencode,
// under the name protected keeps OpenCode's list by.
func TestAStoryOnOpenCodeGetsTheOpenCodeAdapter(t *testing.T) {
	name, ad, err := For(openCodeAgent("anthropic/claude-opus-5-5"), false)
	if err != nil || name != OpenCode || ad != (openCode{}) {
		t.Fatalf("For(opencode) = %q, %T, %v; want opencode's adapter", name, ad, err)
	}
	if OpenCode != protected.OpenCode {
		t.Errorf("harness.OpenCode %q, protected.OpenCode %q: the protected list is kept under another name", OpenCode, protected.OpenCode)
	}
	if h := (openCode{}).DefaultHost(); h.Program != "opencode" || h.Args == nil || len(h.Args) != 0 {
		t.Errorf("default host %+v, want opencode with no arguments, --auto least of all", h)
	}
}

// S-0406: a new run is opencode run with the operator's arguments, its
// events as JSON, the story's model as provider/model, and the prompt last
// as its message; it names no session, since OpenCode makes its own, and its
// environment keeps OpenCode from updating itself and gives it flai's MCP
// server, and without deny_protected no permission.
func TestOpenCodeRunsHeadlessWithTheStorysModelAndJSON(t *testing.T) {
	r := req(openCodeAgent("anthropic/claude-opus-5-5"))
	r.Session = "6f1c2d3e-4f5a-4b6c-8d7e-9f0a1b2c3d4e"
	s, err := (openCode{}).Start(r, Host{})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"opencode", "run", "--format", "json", "--model", "anthropic/claude-opus-5-5", mustPrompt(t, r)}
	if !slices.Equal(s.Argv, want) {
		t.Errorf("argv %q,\nwant %q", s.Argv, want)
	}
	content, err := openCodeConfigContent(r)
	if err != nil {
		t.Fatal(err)
	}
	if s.Harness != OpenCode || !slices.Equal(s.Env, []string{"OPENCODE_DISABLE_AUTOUPDATE=1", "OPENCODE_CONFIG_CONTENT=" + content}) || s.EnvFrom != nil || s.Files != nil || s.Stdin != nil {
		t.Errorf("start %+v, want opencode's with OPENCODE_DISABLE_AUTOUPDATE=1 and flai's MCP server alone in its environment, no OPENCODE_PERMISSION, and no file", s)
	}

	s, err = (openCode{}).Start(r, Host{Program: "/opt/bin/opencode", Args: []string{"--agent", "build"}})
	if err != nil {
		t.Fatal(err)
	}
	want = []string{"/opt/bin/opencode", "run", "--agent", "build", "--format", "json", "--model", "anthropic/claude-opus-5-5", mustPrompt(t, r)}
	if !slices.Equal(s.Argv, want) {
		t.Errorf("the operator's host: argv %q,\nwant %q", s.Argv, want)
	}

	// OpenCode splits at the first /, so the model ID may hold more.
	r.Agent = openCodeAgent("openrouter/anthropic/claude-opus-5-5")
	if s, err = (openCode{}).Start(r, Host{}); err != nil || after(s.Argv, "--model") != "openrouter/anthropic/claude-opus-5-5" {
		t.Errorf("a model ID with a /: %q, %v", s.Argv, err)
	}
	// No model leaves OpenCode's own.
	r.Agent = &manifest.Agent{Harness: OpenCode}
	if s, err = (openCode{}).Start(r, Host{}); err != nil || slices.Contains(s.Argv, "--model") {
		t.Errorf("no model: %q, %v; want no --model", s.Argv, err)
	}
}

// S-0406: a run that goes on in its session, after an answer or a send back,
// passes the ses_ ID OpenCode made before its message; a run that does not
// go on passes none, whatever session it names.
func TestOpenCodeResumesTheSessionItIsGiven(t *testing.T) {
	const ses = "ses_0b1c2d3e4f5aAbCdEfGhIjKlMn"
	answered := req(openCodeAgent("anthropic/claude-opus-5-5"))
	answered.Session, answered.Answered = ses, "TH-0001"
	sentBack := req(openCodeAgent("anthropic/claude-opus-5-5"))
	sentBack.Session, sentBack.SentBack = ses, &SentBack{Thread: "TH-0002", What: "check failed", Resumed: true}
	for _, r := range []Request{answered, sentBack} {
		s, err := (openCode{}).Start(r, Host{})
		if err != nil {
			t.Fatal(err)
		}
		want := []string{"opencode", "run", "--format", "json", "--model", "anthropic/claude-opus-5-5", "--session", ses, mustPrompt(t, r)}
		if !slices.Equal(s.Argv, want) {
			t.Errorf("argv %q,\nwant %q", s.Argv, want)
		}
	}

	fresh := req(openCodeAgent("anthropic/claude-opus-5-5"))
	fresh.Session = ses
	if s, err := (openCode{}).Start(fresh, Host{}); err != nil || slices.Contains(s.Argv, "--session") {
		t.Errorf("a new run: %q, %v; want no --session", s.Argv, err)
	}
}

// S-0406: a resumed run whose session is not one OpenCode made is refused,
// since opencode run --session would not find it, saying how to start anew.
func TestOpenCodeRefusesToResumeASessionItDidNotMake(t *testing.T) {
	for _, session := range []string{"6f1c2d3e-4f5a-4b6c-8d7e-9f0a1b2c3d4e", "ses_", "--auto"} {
		r := req(openCodeAgent("anthropic/claude-opus-5-5"))
		r.Session, r.Answered = session, "TH-0001"
		_, err := (openCode{}).Start(r, Host{})
		if err == nil || !strings.Contains(err.Error(), "by the ses_ ID OpenCode made for it") || !strings.Contains(err.Error(), "flai serve agent restart S-0104") {
			t.Errorf("session %q: %v", session, err)
		}
	}
}

// S-0406: OpenCode splits the model at its first /, so a model without a
// provider before it, or a model after it, is refused, saying the form.
func TestOpenCodeRefusesAModelItCannotSplit(t *testing.T) {
	for _, model := range []string{"claude-opus-5-5", "anthropic/"} {
		_, err := (openCode{}).Start(req(openCodeAgent(model)), Host{})
		if err == nil || !strings.Contains(err.Error(), "opencode takes the model as provider/model") || !strings.Contains(err.Error(), fmt.Sprintf("the agent's model is %q; name its provider and model so, such as anthropic/claude-opus-5-5", model)) {
			t.Errorf("model %q: %v", model, err)
		}
	}
}

// S-0406: what opencode cannot do yet is refused at start, each saying what
// to do: a config key other than effort, a strategic role, and a start in a
// container.
func TestOpenCodeRefusesWhatItCannotDoYet(t *testing.T) {
	config := req(&manifest.Agent{Harness: OpenCode, Model: "anthropic/claude-opus-5-5", Config: map[string]string{"max_budget_usd": "5"}})
	plan := planReq("E-0001", openCodeAgent("anthropic/claude-opus-5-5"))
	defined := Request{Root: "/p/flow", Project: "flow", Agent: openCodeAgent("anthropic/claude-opus-5-5"), Name: "triage", Role: "triage",
		RoleFile: &roles.Role{Name: "triage", Role: "triage", Path: "design/workflows/roles/triage.md"}}
	contained := req(openCodeAgent("anthropic/claude-opus-5-5"))
	contained.MCPURLEnv, contained.MCPTokenEnv, contained.Cache = "FLAI_MCP_URL", "FLAI_MCP_TOKEN", "/cache"
	for _, c := range []struct {
		what string
		r    Request
		says string
	}{
		{"config", config, `opencode takes no config key "max_budget_usd"; it takes effort`},
		{"planner", plan, "opencode cannot run the strategic role plan: flai runs a strategic agent from its definition, and has none for opencode yet; run the role on claude-code"},
		{"defined role", defined, "opencode cannot run the strategic role triage"},
		{"container", contained, "opencode cannot run in a container yet"},
	} {
		if s, err := (openCode{}).Start(c.r, Host{}); err == nil || !strings.Contains(err.Error(), c.says) {
			t.Errorf("%s: %q, %v; want a refusal saying %q", c.what, s.Argv, err, c.says)
		}
	}
}

// S-0407: a story whose agent names roles starts on opencode only in a
// project that keeps the flai-guard plugin, which guards its sub-agents; the
// refusal names the plugin and flai upgrade. A story without roles needs none.
func TestOpenCodeRunsRolesOnlyWhereTheGuardPluginIs(t *testing.T) {
	root := t.TempDir()
	agent := openCodeAgent("anthropic/claude-opus-5-5")
	agent.Roles = map[string]manifest.Role{manifest.RoleExplore: {Model: "anthropic/claude-haiku-5-5"}}
	r := req(agent)
	r.Root = root
	_, err := (openCode{}).Start(r, Host{})
	if err == nil || !strings.Contains(err.Error(), OpenCodeGuardPlugin) || !strings.Contains(err.Error(), "flai upgrade") {
		t.Fatalf("roles without the plugin: %v; want refused naming %s and flai upgrade", err, OpenCodeGuardPlugin)
	}
	r.Agent = openCodeAgent("anthropic/claude-opus-5-5")
	if _, err := (openCode{}).Start(r, Host{}); err != nil {
		t.Errorf("no roles, no plugin: %v; want started", err)
	}
	plugin := filepath.Join(root, filepath.FromSlash(OpenCodeGuardPlugin))
	if err := os.MkdirAll(filepath.Dir(plugin), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(plugin, []byte("export const FlaiGuard = async () => ({})\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r.Agent = agent
	if _, err := (openCode{}).Start(r, Host{}); err != nil {
		t.Errorf("roles with the plugin: %v; want started", err)
	}
}

// ADR-0369: on a harness with a provider, OpenCode is given the gateway as a
// provider of its own configuration, kept under flai- and the harness's
// name, beside flai's MCP server in OPENCODE_CONFIG_CONTENT: its package by
// the api, its base URL, its key read from the variable key_env names, which
// flai serve copies into the child, and the harness's aliases as models,
// each sending the name it maps to, with the agent's model added; the
// agent's model is that provider's, whether it names the provider or not,
// and a model with a / of the gateway's own stays whole after it. The start
// holds the key's name, never the key.
func TestOpenCodeCallsTheHarnesssProviderThroughItsConfiguration(t *testing.T) {
	t.Setenv("LITELLM_VIRTUAL_KEY", "sk-sentinel-never-in-a-start")
	for _, c := range []struct {
		api, npm, model, flag string
		models                map[string]openCodeModelConfig
	}{
		{manifest.APIAnthropicMessages, "@ai-sdk/anthropic", "opus", "flai-litellm-gateway/opus", map[string]openCodeModelConfig{
			"opus": {ID: "anthropic/claude-opus-5-5", Name: "anthropic/claude-opus-5-5"}, "sonnet": {ID: "anthropic/claude-sonnet-5", Name: "anthropic/claude-sonnet-5"}}},
		{manifest.APIOpenAIChat, "@ai-sdk/openai-compatible", "anthropic/claude-haiku-5", "flai-litellm-gateway/anthropic/claude-haiku-5", map[string]openCodeModelConfig{
			"opus": {ID: "anthropic/claude-opus-5-5", Name: "anthropic/claude-opus-5-5"}, "sonnet": {ID: "anthropic/claude-sonnet-5", Name: "anthropic/claude-sonnet-5"},
			"anthropic/claude-haiku-5": {Name: "anthropic/claude-haiku-5"}}},
		{manifest.APIOpenAIResponses, "@ai-sdk/openai", "flai-litellm-gateway/sonnet", "flai-litellm-gateway/sonnet", map[string]openCodeModelConfig{
			"opus": {ID: "anthropic/claude-opus-5-5", Name: "anthropic/claude-opus-5-5"}, "sonnet": {ID: "anthropic/claude-sonnet-5", Name: "anthropic/claude-sonnet-5"}}},
	} {
		r := withProvider(req(openCodeAgent(c.model)))
		r.ProviderName = "LiteLLM (gateway)"
		r.Provider.API = c.api
		s, err := (openCode{}).Start(r, Host{})
		if err != nil {
			t.Fatalf("%s: %v", c.api, err)
		}
		if got := after(s.Argv, "--model"); got != c.flag {
			t.Errorf("%s: --model %q, want %q", c.api, got, c.flag)
		}
		if len(s.EnvFrom) != 1 || s.EnvFrom["LITELLM_VIRTUAL_KEY"] != "LITELLM_VIRTUAL_KEY" {
			t.Errorf("%s: EnvFrom %v, want the key's variable copied by its own name", c.api, s.EnvFrom)
		}
		content, ok := envOf(s.Env, "OPENCODE_CONFIG_CONTENT")
		if !ok {
			t.Fatalf("%s: no OPENCODE_CONFIG_CONTENT in %q", c.api, s.Env)
		}
		var config struct {
			MCP      map[string]json.RawMessage  `json:"mcp"`
			Provider map[string]openCodeProvider `json:"provider"`
		}
		if err := json.Unmarshal([]byte(content), &config); err != nil {
			t.Fatalf("%s: %v in %s", c.api, err, content)
		}
		want := openCodeProvider{NPM: c.npm, Name: "LiteLLM (gateway)", Options: openCodeProviderOptions{BaseURL: "http://127.0.0.1:4000", APIKey: "{env:LITELLM_VIRTUAL_KEY}"}, Models: c.models}
		got, ok := config.Provider["flai-litellm-gateway"]
		if len(config.Provider) != 1 || !ok || got.NPM != want.NPM || got.Name != want.Name || got.Options != want.Options || !maps.Equal(got.Models, want.Models) {
			t.Errorf("%s: provider %+v,\nwant flai-litellm-gateway %+v", c.api, config.Provider, want)
		}
		if _, ok := config.MCP["flai"]; !ok {
			t.Errorf("%s: flai's MCP server is not beside the provider: %s", c.api, content)
		}
		for _, v := range append(slices.Clone(s.Argv), s.Env...) {
			if strings.Contains(v, "sk-sentinel") {
				t.Fatalf("%s: the key is in the start: %q", c.api, v)
			}
		}
	}
}

// ADR-0369: on a harness with a provider, opencode refuses an agent that
// names no model, which OpenCode would send to a provider of its own, and an
// api it has no package for, each naming the harness and the fix.
func TestOpenCodeRefusesAProviderItCannotCall(t *testing.T) {
	none := withProvider(req(openCodeAgent("")))
	odd := withProvider(req(openCodeAgent("opus")))
	odd.Provider.API = "grpc"
	for _, c := range []struct {
		what string
		r    Request
		says string
	}{
		{"no model", none, "opencode sends the agent's model to the provider of harness litellm, and the agent names none"},
		{"unknown api", odd, `opencode has no package for the api "grpc" the provider of harness litellm speaks`},
	} {
		if s, err := (openCode{}).Start(c.r, Host{}); err == nil || !strings.Contains(err.Error(), c.says) {
			t.Errorf("%s: %q, %v; want a refusal saying %q", c.what, s.Argv, err, c.says)
		}
	}
}
