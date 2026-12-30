package config

import (
	"path/filepath"
	"reflect"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/manifest"
)

// ADR-0372 §§ 2, 5: every agent of the project is listed, set or not, under
// the harness its name resolves to: the default agent's, a sub-agent role's
// own, a strategic block's own or the default agent's under it, a defined
// role's, and the fallbacks of one that names none; a disabled agent is
// still under its harness, and none and an unknown name are under none.
func TestAgentUses(t *testing.T) {
	root := filepath.Join(t.TempDir(), "p")
	start, err := AgentStart{}.WithProject(root, ProjectAgent{Harnesses: map[string]HarnessHost{
		"Fast": {Type: "claude-code"}, "Local": {Type: "opencode"},
	}})
	if err != nil {
		t.Fatal(err)
	}
	off := false
	m := manifest.Manifest{
		Agent: &manifest.Agent{Harness: "Fast", Model: "sonnet", Roles: map[string]manifest.Role{
			manifest.RoleVerify: {Harness: "Local", Model: "qwen", Enabled: &off},
		}},
		Planning:      manifest.Planning{Agent: &manifest.Agent{Harness: "claude-code", Model: "opus"}},
		Orchestration: manifest.Orchestration{Agent: &manifest.Agent{Harness: manifest.HarnessNone}},
		Analysis:      manifest.Analysis{Agent: &manifest.Agent{Model: "haiku", Enabled: &off}},
		Digest:        manifest.Digest{Agent: &manifest.Agent{Harness: "Gone"}},
		Assistant:     manifest.Assistant{Agent: &manifest.Agent{Harness: "Local", Enabled: &off}},
		Roles:         map[string]manifest.RoleSettings{"reviewer": {Agent: &manifest.Agent{Harness: "Local"}}},
	}
	got := start.AgentUses(root, m, []string{"reviewer", "planner", "scribe", "reviewer"})
	want := []AgentUse{
		{Key: "agent", Harness: "Fast", Resolved: "Fast", Model: "sonnet", Enabled: true},
		{Key: "agent.roles.explore", Harness: "Fast", Resolved: "Fast", Enabled: true},
		{Key: "agent.roles.verify", Harness: "Local", Resolved: "Local", Model: "qwen", Enabled: false},
		{Key: "planning.agent", Harness: "claude-code", Resolved: DefaultHarness, Model: "opus", Enabled: true},
		{Key: "orchestration.agent", Harness: manifest.HarnessNone, Model: "sonnet", Enabled: true},
		{Key: "analysis.agent", Harness: "Fast", Resolved: "Fast", Model: "haiku", Enabled: false},
		{Key: "digest.agent", Harness: "Gone", Model: "sonnet", Enabled: true},
		{Key: "assistant.agent", Harness: "Local", Resolved: "Local", Model: "sonnet", Enabled: false},
		{Key: "roles.reviewer.agent", Harness: "Local", Resolved: "Local", Model: "sonnet", Enabled: true},
		{Key: "roles.scribe.agent", Harness: "Fast", Resolved: "Fast", Model: "sonnet", Enabled: true},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("the project's agents:\n got %+v\nwant %+v", got, want)
	}
	users := HarnessUsers(got)
	wantUsers := map[string][]string{
		"Fast":         {"agent", "agent.roles.explore", "analysis.agent", "roles.scribe.agent"},
		"Local":        {"agent.roles.verify", "assistant.agent", "roles.reviewer.agent"},
		DefaultHarness: {"planning.agent"},
	}
	if !reflect.DeepEqual(users, wantUsers) {
		t.Errorf("the agents by harness: %v, want %v", users, wantUsers)
	}
}

// ADR-0372 § 2: an agent that names no harness, and no default agent names
// one, runs on Claude Code (Default), or on the host's command where the
// project has one; claude-code resolves to Claude Code (Default).
func TestAgentUsesFallBack(t *testing.T) {
	root := filepath.Join(t.TempDir(), "p")
	none := AgentStart{}.AgentUses(root, manifest.Manifest{}, nil)
	if len(none) != 8 {
		t.Fatalf("the default agent, its two roles, and the five built-in roles' agents, set or not: %+v", none)
	}
	for _, u := range none {
		if u.Harness != DefaultHarness || u.Resolved != DefaultHarness || !u.Enabled {
			t.Errorf("an agent naming no harness: %+v, want it on %s", u, DefaultHarness)
		}
	}
	builtin := AgentStart{}.AgentUses(root, manifest.Manifest{Agent: &manifest.Agent{Harness: manifest.BuiltinHarness}}, nil)
	if users := HarnessUsers(builtin)[DefaultHarness]; len(users) != 8 {
		t.Errorf("claude-code resolves to %s for every agent under it: %v", DefaultHarness, users)
	}
	withCommand, err := AgentStart{}.WithProject(root, ProjectAgent{Command: []string{"/usr/bin/agent"}})
	if err != nil {
		t.Fatal(err)
	}
	for _, u := range withCommand.AgentUses(root, manifest.Manifest{}, nil) {
		if u.Harness != CommandHarness || u.Resolved != CommandHarness {
			t.Errorf("with the host's command set: %+v, want it on %s", u, CommandHarness)
		}
	}
}

// ADR-0417 § 1: a harness's name gives its adapter type as a start resolves
// it, and no name the type an agent that names none starts on: the project's
// command when the host has one, else claude-code.
func TestAdapterTypes(t *testing.T) {
	root := filepath.Join(t.TempDir(), "p")
	start, err := AgentStart{}.WithProject(root, ProjectAgent{Harnesses: map[string]HarnessHost{"Local": {Type: "opencode"}}})
	if err != nil {
		t.Fatal(err)
	}
	types := start.AdapterTypes(root)
	for name, want := range map[string]string{"": "claude-code", "claude-code": "claude-code", DefaultHarness: "claude-code", "Local": "opencode", "container": "container"} {
		if got, ok := types(name); !ok || got != want {
			t.Errorf("%q resolves to %q %t, want %q", name, got, ok, want)
		}
	}
	if got, ok := types("Gone"); ok {
		t.Errorf("a name the project does not list resolves to %q", got)
	}
	start.Command = []string{"run-agent"}
	if got, ok := start.AdapterTypes(root)(""); !ok || got != CommandHarness {
		t.Errorf("no name with a command set resolves to %q %t", got, ok)
	}
}
