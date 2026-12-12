package harness

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/usage"
)

// OpenCode is OpenCode, run headless (opencode run), as agent-adapters.md
// § OpenCode reads it from OpenCode's source at v1.19.5 (S-0406).
const OpenCode = "opencode"

// openCode runs a story's agent on OpenCode, guarded by the flai-guard
// plugin the project keeps in .opencode/plugins, and with no ask yet, so that
// ADR-0131 refuses its protected writes unless auto-approve is on or the host
// denies the protected paths.
type openCode struct{}

// OpenCodeGuardPlugin is the plugin, from a project's root, that runs flai
// guard --harness opencode on OpenCode's tool.execute.before (S-0407).
const OpenCodeGuardPlugin = ".opencode/plugins/flai-guard.js"

// DefaultHost is opencode with no arguments of flai's: what the agent may do
// is OpenCode's permission configuration, and --auto, which approves every
// ask, is the operator's to add, since ADR-0131 refuses a protected write on
// a harness that cannot ask.
func (openCode) DefaultHost() Host {
	return Host{Program: "opencode", Args: []string{}}
}

// Capabilities are resume and the guard: opencode run --session goes on in a
// session, and the flai-guard plugin runs flai guard --harness opencode on
// each call, telling a sub-agent's by its session's parentID, since the Task
// tool runs a sub-agent in a child session of its caller's (S-0406's finding,
// agent-adapters.md § Read from the source at v1.19.5). flai has no ask, no
// role models, no strategic definitions, and no cost reader for it yet
// (ADR-0131).
func (openCode) Capabilities() Capabilities { return Capabilities{Resume: true, Guard: true} }

// Reader reads nothing yet: usage on OpenCode comes with S-0410.
func (openCode) Reader() usage.Reader { return unread{} }

// openCodeTakes are the config keys opencode takes: effort, as --variant,
// the model variant OpenCode names by its reasoning effort for the model's
// provider (provider/transform.ts at v1.19.5). A variant the model lacks
// leaves its default effort.
var openCodeTakes = map[string]option{
	"effort": {flag: "--variant", value: regexp.MustCompile(`^(none|minimal|low|medium|high|xhigh|max)$`), says: "none, minimal, low, medium, high, xhigh, or max"},
}

// openCodeSession is a session ID OpenCode makes, as --session takes one:
// ses_ and its letters and digits.
var openCodeSession = regexp.MustCompile(`^ses_[0-9A-Za-z]+$`)

// Start runs opencode run with the operator's arguments, its events as JSON,
// the story's model as provider/model, its effort as --variant, the session
// it resumes, and the prompt last, as its message. OpenCode makes its own
// session IDs, so a new run passes none, and a resumed one passes the ses_
// ID it is given and refuses any other, which OpenCode would not find. Its
// environment keeps OpenCode from updating the host's binary and gives it
// its configuration (ADR-0260): flai's MCP server in
// OPENCODE_CONFIG_CONTENT, with the provider of the harness it starts on
// beside it, when the harness carries one (openCodeProviderOf, ADR-0369 §
// 2), and, when the host denies the protected paths, their deny rules in
// OPENCODE_PERMISSION, read over the project's own opencode.json and
// opencode.jsonc at r.Root. On a harness with a provider, the agent's model
// is that provider's, and the provider's key is copied from flai serve's
// environment into the variable its key_env names, which the configuration
// reads. It works a story alone: a strategic role, a config key it does not
// take, a model OpenCode cannot split, a provider with no model named or an
// api OpenCode has no package for, a start in a container, and a story whose
// agent names roles in a project at r.Root without OpenCodeGuardPlugin,
// whose sub-agents nothing would guard, are refused, each saying what to do.
func (openCode) Start(r Request, host Host) (Start, error) {
	var model string
	var config map[string]string
	if r.Agent != nil {
		model, config = r.Agent.Model, r.Agent.Config
	}
	role := r.Role
	if r.RoleFile != nil {
		role = r.RoleFile.Name
	}
	switch {
	case role != "":
		return Start{}, fmt.Errorf("opencode cannot run the strategic role %s: flai runs a strategic agent from its definition, and has none for opencode yet; run the role on claude-code", role)
	case r.MCPURLEnv != "":
		return Start{}, fmt.Errorf("opencode cannot run in a container yet: it reaches flai's MCP server on the host alone; run the story on harness opencode on the host, or set config inner to claude-code")
	case r.Agent != nil && len(r.Agent.Roles) > 0 && r.Root != "":
		if _, err := os.Stat(filepath.Join(r.Root, filepath.FromSlash(OpenCodeGuardPlugin))); err != nil {
			return Start{}, fmt.Errorf("opencode cannot run the story's roles in %s: it has no %s, the plugin that runs flai guard on each call, so nothing would hold its sub-agents (ADR-0131); bring it in with flai upgrade, or leave roles out of the story's agent", r.Root, OpenCodeGuardPlugin)
		}
	}
	env, err := roleEnv(r)
	if err != nil {
		return Start{}, err
	}
	flags, err := options(OpenCode, config, openCodeTakes)
	if err != nil {
		return Start{}, err
	}
	content, err := openCodeConfigContent(r)
	if err != nil {
		return Start{}, err
	}
	var from map[string]string
	if p := r.Provider; p != nil {
		id, provider, err := openCodeProviderOf(r.ProviderName, *p, model)
		if err != nil {
			return Start{}, err
		}
		if content, err = withOpenCodeProvider(content, id, provider); err != nil {
			return Start{}, err
		}
		model = openCodeModel(id, model)
		from = map[string]string{p.KeyEnv: p.KeyEnv}
	}
	env = append(env, "OPENCODE_DISABLE_AUTOUPDATE=1", "OPENCODE_CONFIG_CONTENT="+content)
	if host.DenyProtected {
		if r.Root == "" {
			return Start{}, fmt.Errorf("opencode cannot deny the protected paths: the start names no project root, where flai reads the project's opencode.json and opencode.jsonc to keep its permission; name the project's root in the start")
		}
		permission, err := openCodePermission(r.Root, os.DirFS(r.Root))
		if err != nil {
			return Start{}, err
		}
		env = append(env, "OPENCODE_PERMISSION="+permission)
	}
	def := openCode{}.DefaultHost()
	if host.Program == "" {
		host.Program = def.Program
	}
	if host.Args == nil {
		host.Args = def.Args
	}
	argv := append([]string{host.Program, "run"}, host.Args...)
	argv = append(argv, "--format", "json")
	if model != "" {
		if p, id, ok := strings.Cut(model, "/"); !ok || p == "" || id == "" {
			return Start{}, fmt.Errorf("opencode takes the model as provider/model, which it splits at the first /, and the agent's model is %q; name its provider and model so, such as anthropic/claude-opus-5-5", model)
		}
		argv = append(argv, "--model", model)
	}
	argv = append(argv, flags...)
	if r.resumes() {
		if !openCodeSession.MatchString(r.Session) {
			return Start{}, fmt.Errorf("opencode resumes a session by the ses_ ID OpenCode made for it, and the start names %q, which it would not find; restart the story's agent in a new session with flai serve agent restart %s", r.Session, r.Story)
		}
		argv = append(argv, "--session", r.Session)
	}
	prompt, err := Prompt(r)
	if err != nil {
		return Start{}, err
	}
	argv = append(argv, prompt)
	return Start{Harness: OpenCode, Argv: argv, Env: env, EnvFrom: from}, nil
}

// openCodeNPM is the AI SDK package OpenCode reaches a gateway through, by
// the api the gateway speaks (agent-adapters.md § OpenCode).
var openCodeNPM = map[string]string{
	manifest.APIAnthropicMessages: "@ai-sdk/anthropic",
	manifest.APIOpenAIChat:        "@ai-sdk/openai-compatible",
	manifest.APIOpenAIResponses:   "@ai-sdk/openai",
}

// openCodeProvider is a provider of OpenCode's own configuration, as its
// provider.<id> takes one: the AI SDK package, the name it shows, the
// gateway's base URL and key, and the models it may be asked for.
type openCodeProvider struct {
	NPM     string                         `json:"npm"`
	Name    string                         `json:"name"`
	Options openCodeProviderOptions        `json:"options"`
	Models  map[string]openCodeModelConfig `json:"models"`
}

// openCodeProviderOptions are a provider's base URL and its key, given as
// OpenCode's {env:VAR}, which it reads from its environment, never a key.
type openCodeProviderOptions struct {
	BaseURL string `json:"baseURL"`
	APIKey  string `json:"apiKey"`
}

// openCodeModelConfig is one model of a provider: the ID OpenCode sends the
// gateway, where it differs from the model's key, and the name it shows.
type openCodeModelConfig struct {
	ID   string `json:"id,omitempty"`
	Name string `json:"name"`
}

// openCodeProviderOf is the provider of OpenCode's configuration that
// reaches p, the provider of the harness named harness (ADR-0369 § 2), and
// the ID it is kept under (openCodeProviderID): its package by p's api, its
// base URL as p gives it, its key read from the variable p's key_env names,
// and its models, each of p's aliases sending the name it maps to, and the
// agent's model, model, when no alias is named so. It refuses an api
// OpenCode has no package for, and no model, since OpenCode would then call
// a model of its own default provider rather than the harness's.
func openCodeProviderOf(harness string, p manifest.Provider, model string) (string, openCodeProvider, error) {
	id := openCodeProviderID(harness)
	npm, ok := openCodeNPM[p.API]
	if !ok {
		return "", openCodeProvider{}, fmt.Errorf("opencode has no package for the api %q the provider of harness %s speaks: set it to one of %s with flai serve agent harness %s --api <api>", p.API, harness, strings.Join(manifest.ProviderAPIs, ", "), manifest.ShellWord(harness))
	}
	if model == "" {
		return "", openCodeProvider{}, fmt.Errorf("opencode sends the agent's model to the provider of harness %s, and the agent names none, so OpenCode would call a model of its own default provider: name the model in the agent, such as one of the harness's models set with flai serve agent harness %s --model <alias>=<name>", harness, manifest.ShellWord(harness))
	}
	models := map[string]openCodeModelConfig{}
	for alias, name := range p.Models {
		models[alias] = openCodeModelConfig{ID: name, Name: name}
	}
	own := strings.TrimPrefix(model, id+"/")
	if _, ok := models[own]; !ok {
		models[own] = openCodeModelConfig{Name: own}
	}
	return id, openCodeProvider{NPM: npm, Name: harness, Options: openCodeProviderOptions{BaseURL: p.BaseURL, APIKey: "{env:" + p.KeyEnv + "}"}, Models: models}, nil
}

// openCodeProviderID is the ID the provider of the harness named harness is
// kept under in OpenCode's configuration: flai- and the name in lower case,
// each run of characters other than letters, digits, . and _ one -, such as
// flai-claude-code-fast for "Claude Code (fast)". The prefix keeps it from
// merging into a provider OpenCode has built in or the project's own
// opencode.json names, and it holds no /, at which OpenCode splits a model.
func openCodeProviderID(harness string) string {
	var b strings.Builder
	b.WriteString("flai-")
	dash := true
	for _, r := range strings.ToLower(harness) {
		if r < utf8.RuneSelf && (unicode.IsLetter(r) || unicode.IsDigit(r)) || r == '.' || r == '_' {
			b.WriteRune(r)
			dash = false
			continue
		}
		if !dash {
			b.WriteByte('-')
			dash = true
		}
	}
	return strings.TrimSuffix(b.String(), "-")
}

// openCodeModel is model as OpenCode's --model names a model of the provider
// kept under id: id, a /, and model, unless model begins with them already.
func openCodeModel(id, model string) string {
	if strings.HasPrefix(model, id+"/") {
		return model
	}
	return id + "/" + model
}

// withOpenCodeProvider is content, OpenCode's configuration as JSON, with p
// as its provider id, the one provider it names.
func withOpenCodeProvider(content, id string, p openCodeProvider) (string, error) {
	var config map[string]json.RawMessage
	if err := json.Unmarshal([]byte(content), &config); err != nil {
		return "", fmt.Errorf("the OpenCode configuration to add provider %s to: %w", id, err)
	}
	provider, err := json.Marshal(map[string]openCodeProvider{id: p})
	if err != nil {
		return "", fmt.Errorf("the OpenCode configuration of provider %s: %w", id, err)
	}
	config["provider"] = provider
	data, err := json.Marshal(config)
	if err != nil {
		return "", fmt.Errorf("the OpenCode configuration with provider %s: %w", id, err)
	}
	return string(data), nil
}

// Session is the ses_ ID of the session an opencode run --format json ran
// in: the sessionID of its first event, the log's first line that is a JSON
// object with a type, since each event names the run's root session. It is
// false when no line is an event, or the first names no ID OpenCode makes.
func (openCode) Session(log []byte) (string, bool) {
	for line := range bytes.Lines(log) {
		var event struct {
			Type      string `json:"type"`
			SessionID string `json:"sessionID"`
		}
		if json.Unmarshal(line, &event) != nil || event.Type == "" {
			continue
		}
		if !openCodeSession.MatchString(event.SessionID) {
			return "", false
		}
		return event.SessionID, true
	}
	return "", false
}
