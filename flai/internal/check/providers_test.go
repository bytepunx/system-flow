package check

import (
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/config"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// ADR-0369 §4: a manifest that still has providers loads, and each entry is
// a warning --strict passes over, not an error, on the providers key naming the harness setting
// that replaces it with the entry's own values; a manifest without them gets
// none.
func TestManifestProvidersAreRetired(t *testing.T) {
	if got := findings(t, planningProject(t, ""), "manifest.providers"); len(got) != 0 {
		t.Errorf("no providers: %+v", got)
	}
	repo := planningProject(t, "providers:\n  litellm:\n    api: openai-chat\n    base_url: https://litellm.example.com\n    models:\n      opus: anthropic/claude-opus-5-5\n  openrouter:\n    key_env: OPENROUTER_KEY\n")
	got := findings(t, repo, "manifest.providers")
	if len(got) != 2 {
		t.Fatalf("want one warning per entry: %+v", got)
	}
	for i, want := range []string{
		"providers.litellm is retired (ADR-0369): a harness carries its own provider, and nothing reads this entry; set its values on the harness its agents run on with flai serve agent harness <name> --api openai-chat --base-url https://litellm.example.com --key-env <variable> --model opus=anthropic/claude-opus-5-5, and remove providers.litellm from system-flow.yaml",
		"providers.openrouter is retired (ADR-0369): a harness carries its own provider, and nothing reads this entry; set its values on the harness its agents run on with flai serve agent harness <name> --api <api> --base-url <url> --key-env OPENROUTER_KEY, and remove providers.openrouter from system-flow.yaml",
	} {
		f := got[i]
		if f.Level != Warning || !f.advisory || f.Path != manifest.File || f.Line != 8 || f.Message != want {
			t.Errorf("finding %d: %+v\nwant a warning on line 8 saying %q", i, f, want)
		}
	}
}

// ADR-0369 §4: each agent of the manifest that names a provider, the
// project's, a strategic block's, and a role's, is an advisory warning on its block's
// line naming the harness it runs on, its own or the project agent's, with
// the manifest's values for the provider where it has them.
func TestManifestAgentProvidersAreRetired(t *testing.T) {
	if got := findings(t, planningProject(t, "agent:\n  harness: claude-code\n"), "manifest.provider"); len(got) != 0 {
		t.Errorf("no provider: %+v", got)
	}
	repo := planningProject(t, "agent:\n  harness: claude-code\n  provider: litellm\n"+
		"planning:\n  agent:\n    harness: opencode\n    provider: openrouter\n"+
		"roles:\n  reviewer:\n    agent:\n      provider: litellm\n"+
		"providers:\n  litellm:\n    base_url: https://litellm.example.com\n")
	got := findings(t, repo, "manifest.provider")
	want := []struct {
		line int
		text string
	}{
		{8, "agent.provider litellm is retired (ADR-0369): a harness carries its own provider, and an agent that names one is not started; set the gateway on the harness the agent runs on with flai serve agent harness claude-code --api <api> --base-url https://litellm.example.com --key-env <variable>, and remove agent.provider from system-flow.yaml"},
		{11, "planning.agent.provider openrouter is retired (ADR-0369)"},
		{11, "flai serve agent harness opencode --api <api> --base-url <url> --key-env <variable>"},
		{15, "roles.reviewer.agent.provider litellm is retired (ADR-0369)"},
		{15, "flai serve agent harness claude-code --api <api> --base-url https://litellm.example.com"},
	}
	if len(got) != 3 {
		t.Fatalf("want the project's, the planner's, and the role's: %+v", got)
	}
	for _, w := range want {
		i := map[int]int{8: 0, 11: 1, 15: 2}[w.line]
		if f := got[i]; f.Level != Warning || !f.advisory || f.Line != w.line || !strings.Contains(f.Message, w.text) {
			t.Errorf("finding %d: %+v, want a warning on line %d saying %q", i, f, w.line, w.text)
		}
	}
}

// ADR-0369 §4: an open story whose agent names a provider is an advisory warning on its
// agent key naming the harness setting and the edit that removes it; a done
// story's, history, is not reported, and a work item write, which may copy
// the project's default agent, is not refused for it.
func TestStoryAgentProvidersAreRetired(t *testing.T) {
	repo := planningProject(t, "")
	save := func(title, status string) *workitem.Item {
		t.Helper()
		s := mustItem(t, repo, workitem.Story, title, "")
		s.Status = status
		s.Agent = &manifest.Agent{Harness: "claude-code", Provider: "litellm"}
		if err := repo.Save(s); err != nil {
			t.Fatal(err)
		}
		return s
	}
	open := save("Open", "in-progress")
	save("Done", "done")
	got := findings(t, repo, "item.agent-provider")
	if len(got) != 1 {
		t.Fatalf("want the open story's alone: %+v", got)
	}
	f := got[0]
	want := "agent.provider litellm is retired (ADR-0369): a harness carries its own provider, and an agent that names one is not started; set the gateway on the harness the agent runs on with flai serve agent harness claude-code --api <api> --base-url <url> --key-env <variable>, and remove the provider with flai edit " + open.ID + ` --provider ""`
	if f.Level != Warning || !f.advisory || !strings.HasSuffix(open.Path, f.Path) || f.Line != keyLine(open.Path, "agent") || f.Message != want {
		t.Errorf("finding: %+v\nwant a warning on %s's agent line saying %q", f, open.ID, want)
	}
	res, err := RunItemWrite(repo, now, Write{Paths: []string{open.Path}})
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range res.Findings {
		if f.Rule == "item.agent-provider" {
			t.Errorf("a work item write is not refused for a copied provider: %+v", f)
		}
	}
}

// ADR-0369 §4: a host configuration with agent.providers entries loads, and
// each is an advisory warning on system-flow.yaml, marked unchecked as only
// the host clears it, naming the harness setting with the entry's values,
// never a key pasted in the variable's place; a host without them, or a
// configuration that cannot be read, adds nothing.
func TestHostProvidersAreRetired(t *testing.T) {
	const pasted = "sk-0123456789"
	data := []byte(`{"agent":{"providers":{
		"litellm":{"api":"anthropic-messages","base_url":"http://127.0.0.1:4000","key_env":"LITELLM_API_KEY","spend_key_env":"LITELLM_MASTER_KEY"},
		"pasted":{"key_env":"` + pasted + `"}}}}`)
	cfg, err := config.Parse(data)
	if err != nil {
		t.Fatalf("an old configuration loads: %v", err)
	}
	repo := &workitem.Repo{Root: "/p/main"}
	res := &Result{}
	HostChecks(res, repo, func() (config.Config, bool) { return cfg, true })
	var got []Finding
	for _, f := range res.Findings {
		if f.Rule == "host.providers" {
			got = append(got, f)
		}
	}
	if len(got) != 2 || res.Warnings != 2 || res.Advisory != 2 || !res.OK(true) {
		t.Fatalf("want two advisory warnings: %+v, %+v", got, res)
	}
	for i, want := range []string{
		"agent.providers.litellm in the host configuration is retired (ADR-0369): a harness carries its own provider, and nothing reads this entry; set its values on the harness its agents run on with flai serve agent harness <name> --api anthropic-messages --base-url http://127.0.0.1:4000 --key-env LITELLM_API_KEY --spend-key-env LITELLM_MASTER_KEY, then remove agent.providers.litellm from ",
		"agent.providers.pasted in the host configuration is retired (ADR-0369)",
	} {
		f := got[i]
		if f.Level != Warning || f.Path != manifest.File || f.Line != 1 || !f.advisory || !f.unchecked || !strings.Contains(f.Message, want) || strings.Contains(f.Message, pasted) {
			t.Errorf("finding %d: %+v, want an advisory, unchecked warning saying %q without the pasted key", i, f, want)
		}
	}
	for _, read := range []func() (config.Config, bool){
		func() (config.Config, bool) { return config.Config{}, true },
		func() (config.Config, bool) { return cfg, false },
	} {
		res := &Result{}
		HostChecks(res, repo, read)
		if len(res.Findings) != 0 {
			t.Errorf("want nothing: %+v", res.Findings)
		}
	}
}

// ADR-0372 § 1: an agent block of the manifest, or a role under one, whose
// harness the host does not list for the project and that is not an adapter
// type is an agent.harness warning --strict passes over, marked unchecked,
// on its block's line, naming its key, the Harnesses page, the command that
// adds it, and the names the project has. An adapter type, none, no harness,
// and a name the host lists, the project's own or a host-wide one, get none;
// a configuration that cannot be read lists Claude Code (Default) alone.
// Run, which reads no host configuration, never reports it.
func TestAgentHarnessTheHostDoesNotListIsAWarning(t *testing.T) {
	repo := planningProject(t, "agent:\n  harness: Claude Code (Default)\n  roles:\n    verify:\n      harness: \"Claude Code (slow)\"\n    explore:\n      harness: claude-code\n"+
		"planning:\n  agent:\n    harness: \"Claude Code (fast)\"\n"+
		"orchestration:\n  agent:\n    harness: none\n"+
		"analysis:\n  agent:\n    harness: Work Box\n"+
		"digest:\n  agent:\n    harness: opencode\n"+
		"roles:\n  reviewer:\n    agent:\n      harness: meclod\n      enabled: false\n")
	main := repo.MainRoot
	if main == "" {
		main = repo.Root
	}
	cfg := config.Config{Agent: config.AgentStart{
		Harnesses: map[string]config.HarnessHost{"Work Box": {Type: config.ContainerHarness}},
		Projects:  map[string]config.ProjectAgent{main: {Harnesses: map[string]config.HarnessHost{"Claude Code (fast)": {Type: "claude-code"}}}},
	}}
	res := &Result{}
	HostChecks(res, repo, func() (config.Config, bool) { return cfg, true })
	got := agentHarnessFindings(res)
	if len(got) != 2 || res.Warnings != 2 || res.Advisory != 2 || !res.OK(true) {
		t.Fatalf("want two advisory warnings: %+v, %+v", got, res)
	}
	for i, c := range []struct {
		line int
		want string
	}{
		{8, `agent.roles.verify names harness "Claude Code (slow)", which the host does not list for this project; add it on the dashboard's Harnesses page, /settings/harnesses, or with flai serve agent harness "Claude Code (slow)" --add --type <type>, <type> one of claude-code, command, container, opencode, or name one the project has (Claude Code (Default), Claude Code (fast), Work Box)`},
		{27, `roles.reviewer.agent names harness "meclod", which the host does not list for this project; add it on the dashboard's Harnesses page, /settings/harnesses, or with flai serve agent harness "meclod" --add --type <type>`},
	} {
		f := got[i]
		if f.Level != Warning || f.Path != manifest.File || f.Line != c.line || !f.advisory || !f.unchecked || !strings.HasPrefix(f.Message, c.want) {
			t.Errorf("finding %d: %+v, want an advisory, unchecked warning on line %d saying %q", i, f, c.line, c.want)
		}
	}

	res = &Result{}
	HostChecks(res, repo, func() (config.Config, bool) { return cfg, false })
	got = agentHarnessFindings(res)
	if len(got) != 4 || !strings.HasSuffix(got[0].Message, "or name one the project has (Claude Code (Default))") {
		t.Errorf("an unread configuration lists Claude Code (Default) alone: %+v", got)
	}
	if got := findings(t, repo, codeAgentHarness); len(got) != 0 {
		t.Errorf("Run reports it: %+v", got)
	}
}

// agentHarnessFindings is res's agent.harness findings.
func agentHarnessFindings(res *Result) []Finding {
	var out []Finding
	for _, f := range res.Findings {
		if f.Rule == codeAgentHarness {
			out = append(out, f)
		}
	}
	return out
}
