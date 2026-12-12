package manifest

import (
	"fmt"
	"maps"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Provider is where an agent's model calls go: the API a gateway speaks, its
// base URL, the name of the host's environment variable that holds its key,
// the name of the one that holds a key that can read the gateway's spend log
// where the agent's own key cannot (ADR-0132), and the harness's model aliases
// on it. A named harness carries one, whose name is the harness's (ADR-0369
// §1). The host configuration's agent.providers and the manifest's providers,
// each a map of them by name (ADR-0129), are retired: they are parsed only so
// that flai check can report them. It never holds a key.
type Provider struct {
	API         string            `yaml:"api,omitempty" json:"api,omitempty"`
	BaseURL     string            `yaml:"base_url,omitempty" json:"base_url,omitempty"`
	KeyEnv      string            `yaml:"key_env,omitempty" json:"key_env,omitempty"`
	SpendKeyEnv string            `yaml:"spend_key_env,omitempty" json:"spend_key_env,omitempty"`
	Models      map[string]string `yaml:"models,omitempty" json:"models,omitempty"`
}

// The APIs a provider may speak.
const (
	APIAnthropicMessages = "anthropic-messages"
	APIOpenAIChat        = "openai-chat"
	APIOpenAIResponses   = "openai-responses"
)

// ProviderAPIs are the values of a provider's api, in the order they are
// listed to the operator.
var ProviderAPIs = []string{APIAnthropicMessages, APIOpenAIChat, APIOpenAIResponses}

var envNamePattern = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// IsEnvName reports whether s is the name of an environment variable:
// letters, digits, and _, not beginning with a digit.
func IsEnvName(s string) bool {
	return envNamePattern.MatchString(s)
}

// IsZero reports whether p sets nothing.
func (p Provider) IsZero() bool {
	return p.API == "" && p.BaseURL == "" && p.KeyEnv == "" && p.SpendKeyEnv == "" && len(p.Models) == 0
}

// Problems are what is wrong with the values p sets, one phrase each, each
// beginning with what, the entry's key such as providers.litellm: an api flai
// does not know, a base_url that is not an absolute http or https URL, a
// key_env or spend_key_env that is not a variable's name, and a model alias
// or name that is not one. What p leaves out is not checked.
func (p Provider) Problems(what string) []string {
	var errs []string
	if p.API != "" && !slices.Contains(ProviderAPIs, p.API) {
		errs = append(errs, fmt.Sprintf("%s.api %q is not an API flai speaks; write %s", what, p.API, strings.Join(ProviderAPIs, ", ")))
	}
	if p.BaseURL != "" {
		if r := baseURLProblem(p.BaseURL); r != "" {
			errs = append(errs, fmt.Sprintf("%s.base_url %s", what, r))
		}
	}
	// The value is not quoted: one that is not a variable's name may be the
	// key itself, pasted in its place.
	for _, v := range []struct{ key, value, example string }{
		{"key_env", p.KeyEnv, "LITELLM_API_KEY"},
		{"spend_key_env", p.SpendKeyEnv, "LITELLM_MASTER_KEY"},
	} {
		if v.value != "" && !envNamePattern.MatchString(v.value) {
			errs = append(errs, fmt.Sprintf("%s.%s is not the name of an environment variable; write one such as %s (letters, digits, _, not beginning with a digit), never the key", what, v.key, v.example))
		}
	}
	for _, alias := range sortedKeys(p.Models) {
		switch model := p.Models[alias]; {
		case !configKeyPattern.MatchString(alias):
			errs = append(errs, fmt.Sprintf("%s.models alias %q is not a name such as opus or sonnet (lower case letters, digits, . _ -)", what, alias))
		case !modelPattern.MatchString(model):
			errs = append(errs, fmt.Sprintf("%s.models.%s %q is not a model ID on the provider, such as anthropic/claude-opus-5-5", what, alias, model))
		}
	}
	return errs
}

// baseURLProblem says what is wrong with a base URL, or "" when it is an
// absolute http or https URL with a host and no user or password in it. It
// quotes the URL only when it carries no user or password.
func baseURLProblem(s string) string {
	u, err := url.Parse(s)
	switch {
	case err == nil && u.User != nil:
		return "carries a user or password; write the URL without it, and put the key in the variable key_env names"
	case err != nil || u.Host == "" || u.Scheme != "http" && u.Scheme != "https":
		return fmt.Sprintf("%q is not an absolute http or https URL; write one such as https://litellm.example.com or http://127.0.0.1:4000", s)
	}
	return ""
}

// providerNameProblem is what is wrong with a provider's name, under what such
// as providers, or "" when it is a name of a harness's shape.
func providerNameProblem(what, name string) string {
	if harnessPattern.MatchString(name) {
		return ""
	}
	return fmt.Sprintf("%s %q is not a provider name such as litellm or openrouter (lower case letters, digits, . _ -)", what, name)
}

// HostProviderProblems are what is wrong with the host's providers, the
// configuration's agent.providers, one sentence each: a name that is not one,
// a value Problems refuses, and an entry without the api, base_url, or key_env
// every host entry sets; its spend_key_env is optional.
func HostProviderProblems(providers map[string]Provider) []string {
	var errs []string
	for _, name := range sortedKeys(providers) {
		if r := providerNameProblem("agent.providers", name); r != "" {
			errs = append(errs, r)
			continue
		}
		what := "agent.providers." + name
		errs = append(errs, incomplete(what, name, providers[name])...)
		errs = append(errs, providers[name].Problems(what)...)
	}
	return errs
}

// incomplete are the fields a whole entry sets and p leaves out, each naming
// the flag of flai serve agent provider that sets it.
func incomplete(what, name string, p Provider) []string {
	return p.Missing(what, "flai serve agent provider "+name)
}

// Missing are the fields a provider sets together, api, base_url, and
// key_env, that p leaves out, one sentence each beginning with what, the
// entry's key, and naming the flag of command, the command that sets the
// entry, such as flai serve agent harness litellm.
func (p Provider) Missing(what, command string) []string {
	var errs []string
	for _, f := range []struct{ key, flag, value, example string }{
		{"api", "api", p.API, strings.Join(ProviderAPIs, ", ")},
		{"base_url", "base-url", p.BaseURL, "such as https://litellm.example.com"},
		{"key_env", "key-env", p.KeyEnv, "the name of the variable that holds the key, such as LITELLM_API_KEY"},
	} {
		if strings.TrimSpace(f.value) == "" {
			errs = append(errs, fmt.Sprintf("%s has no %s; set it with %s --%s <%s> (%s)", what, f.key, command, f.flag, f.key, f.example))
		}
	}
	return errs
}

// ResolveProvider is the provider name stands for: a copy of the host's entry
// with the project's override for it laid over, its api and base_url where
// the project sets them and its models merged alias by alias, the project's
// winning; its key_env and spend_key_env are the host's. Nil for no name. It refuses a name the host has no entry for, and
// an entry that, merged, lacks what a whole entry sets or sets a value
// Problems refuses. Neither map is changed.
func ResolveProvider(name string, host, project map[string]Provider) (*Provider, error) {
	if name == "" {
		return nil, nil
	}
	h, ok := host[name]
	if !ok {
		return nil, fmt.Errorf("provider %q has no entry on this host: add it with flai serve agent provider %s --api <api> --base-url <url> --key-env <variable>, or name another provider in the agent", name, name)
	}
	out := h
	out.Models = maps.Clone(h.Models)
	if over, ok := project[name]; ok {
		if over.API != "" {
			out.API = over.API
		}
		if over.BaseURL != "" {
			out.BaseURL = over.BaseURL
		}
		for alias, model := range over.Models {
			if out.Models == nil {
				out.Models = map[string]string{}
			}
			out.Models[alias] = model
		}
	}
	what := "provider " + name
	if errs := append(incomplete(what, name, out), out.Problems(what)...); len(errs) > 0 {
		return nil, fmt.Errorf("start with provider %s: %s", name, strings.Join(errs, "; "))
	}
	return &out, nil
}

// HarnessAdvice is the command that sets p's values on the harness named
// harness, which replaces a retired provider (ADR-0369 §4): flai serve agent
// harness <harness> --api <api> --base-url <url> --key-env <variable>, each
// value p leaves out a placeholder, then --spend-key-env and a --model
// alias=name for each alias where p sets them. A harness of "" is written
// <name>. A variable name that is not one, which may be a key pasted in its
// place, and a base URL carrying a user or password are written as their
// placeholders, never repeated.
func HarnessAdvice(harness string, p Provider) string {
	value := func(v string, ok bool, placeholder string) string {
		if v == "" || !ok {
			return placeholder
		}
		return ShellWord(v)
	}
	parts := []string{"flai serve agent harness", value(harness, true, "<name>"),
		"--api", value(p.API, true, "<api>"),
		"--base-url", value(p.BaseURL, baseURLProblem(p.BaseURL) == "", "<url>"),
		"--key-env", value(p.KeyEnv, IsEnvName(p.KeyEnv), "<variable>")}
	if IsEnvName(p.SpendKeyEnv) {
		parts = append(parts, "--spend-key-env", p.SpendKeyEnv)
	}
	for _, alias := range sortedKeys(p.Models) {
		parts = append(parts, "--model", ShellWord(alias+"="+p.Models[alias]))
	}
	return strings.Join(parts, " ")
}

// ShellWord is s as one word of a shell command, quoted when it holds
// anything but letters, digits, and . _ - / : @ + =.
func ShellWord(s string) string {
	if s != "" && !strings.ContainsFunc(s, func(r rune) bool {
		plain := r < utf8.RuneSelf && (unicode.IsLetter(r) || unicode.IsDigit(r) || strings.ContainsRune("._-/:@+=", r))
		return !plain
	}) {
		return s
	}
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// AgentProvider is an agent of the manifest that names a provider, which
// ADR-0369 retires: the agent's key, such as planning.agent, the harness it
// runs on, its own or else the project agent's, and the provider's name.
type AgentProvider struct {
	Key      string
	Harness  string
	Provider string
}

// AgentProviders are the manifest's agents that name a provider, which
// ADR-0369 retires: agent, planning.agent, orchestration.agent,
// analysis.agent, digest.agent, and each roles.<name>.agent by name, in that
// order.
func (m Manifest) AgentProviders() []AgentProvider {
	type keyed struct {
		key string
		a   *Agent
	}
	agents := []keyed{
		{"agent", m.Agent},
		{"planning.agent", m.Planning.Agent},
		{"orchestration.agent", m.Orchestration.Agent},
		{"analysis.agent", m.Analysis.Agent},
		{"digest.agent", m.Digest.Agent},
	}
	for _, name := range sortedKeys(m.Roles) {
		agents = append(agents, keyed{"roles." + name + ".agent", m.Roles[name].Agent})
	}
	var out []AgentProvider
	for _, x := range agents {
		if x.a == nil || x.a.Provider == "" {
			continue
		}
		harness := x.a.Harness
		if harness == "" && m.Agent != nil {
			harness = m.Agent.Harness
		}
		out = append(out, AgentProvider{Key: x.key, Harness: harness, Provider: x.a.Provider})
	}
	return out
}
