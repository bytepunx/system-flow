package manifest

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

// S-0349: an entry's values are checked only where they are set, each refusal
// naming the key and what to write.
func TestProviderProblems(t *testing.T) {
	good := Provider{API: APIAnthropicMessages, BaseURL: "http://127.0.0.1:4000", KeyEnv: "LITELLM_API_KEY", SpendKeyEnv: "LITELLM_MASTER_KEY", Models: map[string]string{"opus": "anthropic/claude-opus-5-5", "haiku": "claude-haiku-4-5@2026"}}
	if errs := good.Problems("providers.litellm"); len(errs) != 0 {
		t.Errorf("good: %v", errs)
	}
	if errs := (Provider{}).Problems("providers.litellm"); len(errs) != 0 {
		t.Errorf("nothing set: %v", errs)
	}
	for _, c := range []struct {
		p    Provider
		want string
	}{
		{Provider{API: "openai"}, `providers.litellm.api "openai" is not an API flai speaks; write anthropic-messages, openai-chat, openai-responses`},
		{Provider{BaseURL: "litellm.example.com"}, `providers.litellm.base_url "litellm.example.com" is not an absolute http or https URL`},
		{Provider{BaseURL: "/v1"}, `providers.litellm.base_url "/v1" is not an absolute http or https URL`},
		{Provider{BaseURL: "ftp://litellm.example.com"}, `providers.litellm.base_url "ftp://litellm.example.com" is not an absolute http or https URL`},
		{Provider{BaseURL: "https://"}, `providers.litellm.base_url "https://" is not an absolute http or https URL`},
		{Provider{BaseURL: "https://me:secret@litellm.example.com"}, `providers.litellm.base_url carries a user or password`},
		{Provider{KeyEnv: "1KEY"}, `providers.litellm.key_env is not the name of an environment variable`},
		{Provider{KeyEnv: "LITELLM-KEY"}, `providers.litellm.key_env is not the name of an environment variable`},
		{Provider{SpendKeyEnv: "1KEY"}, `providers.litellm.spend_key_env is not the name of an environment variable; write one such as LITELLM_MASTER_KEY`},
		{Provider{SpendKeyEnv: "LITELLM MASTER KEY"}, `providers.litellm.spend_key_env is not the name of an environment variable`},
		{Provider{Models: map[string]string{"": "claude-opus-5-5"}}, `providers.litellm.models alias "" is not a name`},
		{Provider{Models: map[string]string{"opus": ""}}, `providers.litellm.models.opus "" is not a model ID`},
		{Provider{Models: map[string]string{"opus": "has space"}}, `providers.litellm.models.opus "has space" is not a model ID`},
	} {
		errs := c.p.Problems("providers.litellm")
		if len(errs) != 1 || !strings.Contains(errs[0], c.want) {
			t.Errorf("%+v: got %q, want %q", c.p, errs, c.want)
		}
	}
	// A key pasted where its variable's name goes, or a password in the URL,
	// is never repeated in the message.
	for _, p := range []Provider{{KeyEnv: "sk-or-v1-0123456789"}, {SpendKeyEnv: "sk-or-v1-0123456789"}, {BaseURL: "https://me:sk-or-v1-0123456789@litellm.example.com"}} {
		if errs := p.Problems("providers.litellm"); len(errs) != 1 || strings.Contains(errs[0], "sk-or-v1-0123456789") {
			t.Errorf("%+v: got %q, want one problem without the secret", p, errs)
		}
	}
}

// ADR-0369 §1: Missing names each of api, base_url, and key_env a provider
// leaves out, with the flag of the command given; IsZero is nothing set.
func TestProviderMissing(t *testing.T) {
	if got := (Provider{API: APIOpenAIChat, BaseURL: "https://x.example", KeyEnv: "K"}).Missing("agent.harnesses.gw", "flai serve agent harness gw"); got != nil {
		t.Errorf("whole: %q", got)
	}
	got := (Provider{Models: map[string]string{"opus": "o"}}).Missing("agent.harnesses.gw", "flai serve agent harness gw")
	want := []string{
		"agent.harnesses.gw has no api; set it with flai serve agent harness gw --api <api> (anthropic-messages, openai-chat, openai-responses)",
		"agent.harnesses.gw has no base_url; set it with flai serve agent harness gw --base-url <base_url> (such as https://litellm.example.com)",
		"agent.harnesses.gw has no key_env; set it with flai serve agent harness gw --key-env <key_env> (the name of the variable that holds the key, such as LITELLM_API_KEY)",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("models alone:\n got %q\nwant %q", got, want)
	}
	if !(Provider{}).IsZero() || (Provider{SpendKeyEnv: "S"}).IsZero() || (Provider{Models: map[string]string{"a": "b"}}).IsZero() {
		t.Error("IsZero is nothing set")
	}
}

// ADR-0369 §4: the advice for a retired provider is the harness command with
// the values known and placeholders for the rest, quoting a harness name
// that needs it, and never repeating a key pasted for a variable's name or a
// URL carrying a password.
func TestHarnessAdvice(t *testing.T) {
	for _, c := range []struct {
		harness string
		p       Provider
		want    string
	}{
		{"", Provider{}, "flai serve agent harness <name> --api <api> --base-url <url> --key-env <variable>"},
		{"claude-code", Provider{API: APIAnthropicMessages, BaseURL: "http://127.0.0.1:4000", KeyEnv: "LITELLM_API_KEY", SpendKeyEnv: "LITELLM_MASTER_KEY", Models: map[string]string{"sonnet": "anthropic/claude-sonnet-5", "opus": "anthropic/claude-opus-5-5"}},
			"flai serve agent harness claude-code --api anthropic-messages --base-url http://127.0.0.1:4000 --key-env LITELLM_API_KEY --spend-key-env LITELLM_MASTER_KEY --model opus=anthropic/claude-opus-5-5 --model sonnet=anthropic/claude-sonnet-5"},
		{"Claude Code (Default)", Provider{BaseURL: "https://me:secret@gw.example", KeyEnv: "sk-pasted key", SpendKeyEnv: "sk-other key"},
			"flai serve agent harness 'Claude Code (Default)' --api <api> --base-url <url> --key-env <variable>"},
	} {
		if got := HarnessAdvice(c.harness, c.p); got != c.want {
			t.Errorf("HarnessAdvice(%q, %+v):\n got %s\nwant %s", c.harness, c.p, got, c.want)
		}
	}
	for in, want := range map[string]string{"litellm": "litellm", "": "''", "a b": "'a b'", "it's": `'it'\''s'`} {
		if got := ShellWord(in); got != want {
			t.Errorf("ShellWord(%q) = %s, want %s", in, got, want)
		}
	}
}

// ADR-0369 §4: an agent's provider is refused naming the field that gave
// it and the harness setting, on the agent's harness or a placeholder; an
// empty one is none, and is not.
func TestRetiredProvider(t *testing.T) {
	if err := RetiredProvider("--provider", "claude-code", ""); err != nil {
		t.Errorf("an empty provider is none: %v", err)
	}
	for harness, want := range map[string]string{
		"claude-code": `--provider litellm: an agent's provider is retired (ADR-0369), since a harness carries its own; set the gateway on the harness the agent runs on with flai serve agent harness claude-code --api <api> --base-url <url> --key-env <variable> and name that harness as the agent's, and give --provider empty, or leave it out, for none`,
		"":            "with flai serve agent harness <name> --api <api>",
	} {
		if err := RetiredProvider("--provider", harness, "litellm"); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("harness %q: %v, want %q", harness, err, want)
		}
	}
}

// ADR-0369 §4: flai manifest set refuses an agent that names a provider, the
// manifest's providers, and an agent's provider key, each naming the harness
// setting; an agent without a provider is written, and so is one over an
// agent that names one, which drops it.
func TestManifestSetRefusesRetiredProviders(t *testing.T) {
	base := "version: 1\nname: demo\nlayout:\n  design: d\n  docs: docs\n  wip: wip\nplanning:\n  agent:\n    harness: claude-code\n    provider: litellm\nproviders:\n  litellm:\n    base_url: https://litellm.example.com\n"
	for _, a := range []Assignment{
		{"planning.agent", `{"harness":"opencode","provider":"litellm"}`},
		{"providers.litellm.base_url", "https://x.example"},
		{"agent.provider", "litellm"},
		{"roles.reviewer.agent.provider", "litellm"},
	} {
		_, err := EditSettings([]byte(base), []Assignment{a}, nil)
		var refused *RefusedError
		if !errors.As(err, &refused) || len(refused.Problems) != 1 || refused.Problems[0].Field != a.Key ||
			!strings.Contains(refused.Problems[0].Reason, "ADR-0369") || !strings.Contains(refused.Problems[0].Reason, "flai serve agent harness ") {
			t.Errorf("%s=%s: %v, want one refusal naming the harness setting", a.Key, a.Value, err)
		}
	}
	got, err := EditSettings([]byte(base), []Assignment{{"planning.agent", `{"harness":"opencode","provider":""}`}}, nil)
	if err != nil {
		t.Fatalf("an agent without a provider, over one with: %v", err)
	}
	if strings.Contains(string(got), "provider: litellm") || !strings.Contains(string(got), "harness: opencode") {
		t.Errorf("the provider is dropped:\n%s", got)
	}
}
