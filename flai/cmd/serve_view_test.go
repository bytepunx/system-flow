package cmd

import (
	"context"
	"encoding/json"
	"io"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/config"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// S-0943, ADR-0367: settings.get's agent lists the project's harnesses by
// name under named_harnesses, Claude Code (Default) first, each with its
// type, whether it is on, where its settings come from, the settings it sets,
// and its adapter's capabilities; the host-wide list is under everywhere;
// and flai serve settings prints them.
func TestServeSettingsListTheProjectsNamedHarnesses(t *testing.T) {
	t.Parallel()
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	root := tempProject(t)
	for _, args := range [][]string{
		{"Claude Code (fast)", "--add", "--type", "claude-code", "--program", "/opt/claude", "--", "--permission-mode", "default"},
		{"Claude Code (fast)", "--disable"},
	} {
		if _, errOut, code := runIn(t, root, append([]string{"serve", "agent", "harness"}, args...)...); code != 0 {
			t.Fatalf("%q: %s", args, errOut)
		}
	}
	repo, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	type listed struct {
		Name         string    `json:"name"`
		Type         string    `json:"type"`
		Enabled      bool      `json:"enabled"`
		Default      bool      `json:"default"`
		From         string    `json:"from"`
		Program      string    `json:"program"`
		Args         *[]string `json:"args"`
		GuardCapable bool      `json:"guard_capable"`
		AskCapable   bool      `json:"ask_capable"`
		UsedBy       []string  `json:"used_by"`
	}
	raw, err := json.Marshal((&app{configPath: configOf(t), runner: desktopDocker}).hostSettings(context.Background(), mainRootOf(repo)))
	if err != nil {
		t.Fatal(err)
	}
	var got struct {
		Agent struct {
			Harnesses  map[string]any `json:"harnesses"`
			Named      []listed       `json:"named_harnesses"`
			Everywhere struct {
				Named []listed `json:"named_harnesses"`
			} `json:"everywhere"`
			Agents      []config.AgentUse `json:"agents"`
			AgentsCount int               `json:"agents_count"`
		} `json:"agent"`
	}
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("%v\n%s", err, raw)
	}
	named := got.Agent.Named
	if len(named) != 2 {
		t.Fatalf("named_harnesses: want Claude Code (Default) and Claude Code (fast):\n%s", raw)
	}
	if d := named[0]; d.Name != config.DefaultHarness || d.Type != "claude-code" || !d.Enabled || !d.Default || d.From != config.FromDefault || !d.GuardCapable || !d.AskCapable {
		t.Errorf("first is Claude Code (Default), on, from the defaults: %+v", d)
	}
	if f := named[1]; f.Name != "Claude Code (fast)" || f.Type != "claude-code" || f.Enabled || f.Default || f.From != config.FromProject ||
		f.Program != "/opt/claude" || f.Args == nil || strings.Join(*f.Args, " ") != "--permission-mode default" || !f.GuardCapable {
		t.Errorf("the project's own, off, with its settings: %+v", f)
	}
	// ADR-0372 § 5: every agent with no harness falls back to the default
	if d := named[0]; !slices.Contains(d.UsedBy, "agent") || !slices.Contains(d.UsedBy, "planning.agent") || named[1].UsedBy == nil || len(named[1].UsedBy) != 0 {
		t.Errorf("used_by, the default's every agent and the other's none: %+v", named)
	}
	if got.Agent.AgentsCount == 0 || got.Agent.AgentsCount != len(got.Agent.Agents) {
		t.Errorf("the project's agents and their count: %d %+v", got.Agent.AgentsCount, got.Agent.Agents)
	}
	if e := got.Agent.Everywhere.Named; len(e) != 1 || e[0].Name != config.DefaultHarness {
		t.Errorf("every project's lists only Claude Code (Default): %+v", e)
	}
	if _, ok := got.Agent.Harnesses["claude-code"]; !ok {
		t.Errorf("the map by type stays beside the list:\n%s", raw)
	}
	out, errOut, code := runWithApp(t, &app{configPath: configOf(t), cwd: root, runner: desktopDocker}, "serve", "settings")
	for _, want := range []string{
		"    Claude Code (Default): claude-code, on, from the adapter's defaults\n",
		"    Claude Code (fast): claude-code, off, from this project\n",
	} {
		if code != 0 || !strings.Contains(out, want) {
			t.Errorf("flai serve settings lacks %q: %d\n%s%s", want, code, out, errOut)
		}
	}
}

// S-1041: settings.get's host block says what reminder channel is set, the
// webhook's scheme and host and the command's program, and never the URL's
// path or query or the command whole, which may hold a secret.
func TestServeSettingsShowTheReminderChannelWithNoSecret(t *testing.T) {
	t.Parallel()
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	root := tempProject(t)
	notify := func() (string, map[string]any) {
		t.Helper()
		// the first read creates the configuration, and logs that it did
		raw, err := json.Marshal((&app{configPath: configOf(t), runner: desktopDocker, out: io.Discard, errOut: io.Discard}).hostSettings(context.Background(), root))
		if err != nil {
			t.Fatal(err)
		}
		var got struct {
			Notify map[string]any `json:"notify"`
		}
		if err := json.Unmarshal(raw, &got); err != nil {
			t.Fatalf("%v\n%s", err, raw)
		}
		return string(raw), got.Notify
	}
	if _, n := notify(); n["url_set"] != false || n["url_host"] != "" || n["command_set"] != false || n["command_program"] != "" {
		t.Errorf("no channel set: %+v", n)
	}
	if _, errOut, code := runIn(t, root, "serve", "notify", "set", "--url", "https://me:pw@ntfy.sh/topic-s3cret?auth=abc123",
		"--command", "TOKEN=abc123 /usr/bin/curl -d @- https://ntfy.sh/topic-s3cret"); code != 0 {
		t.Fatalf("flai serve notify set: %s", errOut)
	}
	raw, n := notify()
	if n["url_set"] != true || n["url_host"] != "https://ntfy.sh" || n["command_set"] != true || n["command_program"] != "curl" {
		t.Errorf("the channel as set, with no secret: %+v", n)
	}
	for _, secret := range []string{"topic-s3cret", "abc123", "me:pw"} {
		if strings.Contains(raw, secret) {
			t.Errorf("settings.get holds %q:\n%s", secret, raw)
		}
	}
}

// S-0963: settings.get's agents each name the host action flai serve needs
// on before it starts the agent, and whether it is on for the project: the
// assistant's assistant, off and then on; the planner's plan; none for a
// role under agent.roles, which runs in the story's session; and a role
// file's agent the action its file names.
func TestServeSettingsGiveEachAgentItsHostAction(t *testing.T) {
	t.Parallel()
	root := usedProject(t)
	agents := func() map[string]config.AgentUse {
		t.Helper()
		raw, err := json.Marshal((&app{configPath: configOf(t), runner: desktopDocker}).hostSettings(context.Background(), root))
		if err != nil {
			t.Fatal(err)
		}
		var got struct {
			Agent struct {
				Agents []config.AgentUse `json:"agents"`
			} `json:"agent"`
		}
		if err := json.Unmarshal(raw, &got); err != nil {
			t.Fatalf("%v\n%s", err, raw)
		}
		out := map[string]config.AgentUse{}
		for _, u := range got.Agent.Agents {
			out[u.Key] = u
		}
		return out
	}
	before := agents()
	for key, want := range map[string]string{
		"agent": "agent", "agent.roles.explore": "", "agent.roles.verify": "", "planning.agent": "plan",
		"orchestration.agent": "orchestrate", "analysis.agent": "analyze", "digest.agent": "curate",
		"assistant.agent": "assistant", "roles.reviewer.agent": "review",
	} {
		if u, ok := before[key]; !ok || u.Action != want || u.ActionOn {
			t.Errorf("%s: want action %q, off: %+v", key, want, u)
		}
	}
	if !before["assistant.agent"].Enabled {
		t.Errorf("the assistant's own block stays enabled whatever its action: %+v", before["assistant.agent"])
	}
	for _, action := range []string{"assistant", "review"} {
		if _, errOut, code := runIn(t, root, "serve", "enable", action); code != 0 {
			t.Fatalf("enable %s: %s", action, errOut)
		}
	}
	after := agents()
	if a := after["assistant.agent"]; a.Action != "assistant" || !a.ActionOn {
		t.Errorf("the assistant, its action on: %+v", a)
	}
	if r := after["roles.reviewer.agent"]; r.Action != "review" || !r.ActionOn {
		t.Errorf("the reviewer, its file's action on: %+v", r)
	}
	if p := after["planning.agent"]; p.Action != "plan" || p.ActionOn {
		t.Errorf("the planner, its action still off: %+v", p)
	}
}
