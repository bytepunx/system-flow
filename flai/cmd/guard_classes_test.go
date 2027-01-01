package cmd

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/guard"
)

// S-1135, ADR-0433 §4: in a real project, flai guard refuses a story's agent,
// its sub-agent, the orchestrator, and the delegate each way of changing a
// class of the delegate's, an edit read against the manifest as it stands in
// the main checkout or the story's worktree, on both harnesses; any other edit
// and setting pass for the story's agent, and the operator's own session makes
// them all.
func TestGuardKeepsTheDelegatesClassesTheOperators(t *testing.T) {
	root := tempProject(t)
	appendToManifest(t, root, "roles:\n  delegate:\n    permissions:\n      spend: false\n")
	manifest := filepath.Join(root, "system-flow.yaml")
	data, err := os.ReadFile(manifest)
	if err != nil {
		t.Fatal(err)
	}
	worktree := filepath.Join(root, ".flai-cache", "worktrees", "S-0001")
	if err := os.MkdirAll(worktree, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(worktree, "system-flow.yaml"), data, 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CLAUDE_PROJECT_DIR", root)
	const key = "roles.delegate.permissions.spend"
	edit := func(file, old, next string) map[string]any {
		return map[string]any{"file_path": file, "old_string": old, "new_string": next}
	}
	open := func(tool string, args map[string]any) string {
		in, err := json.Marshal(map[string]any{"event": "tool.execute.before", "tool": tool, "sessionID": "s", "args": args, "session": map[string]string{"id": "s"}})
		if err != nil {
			t.Fatal(err)
		}
		return string(in)
	}
	claude := []string{"guard"}
	opencode := []string{"guard", "--harness", "opencode"}
	changes := []struct {
		name, dir, in string
		args          []string
		says          string
	}{
		{"flai manifest set", root, hookedCall(t, "Bash", map[string]any{"command": "flai manifest set " + key + "=true"}, ""), claude, key},
		{"--unset", root, hookedCall(t, "Bash", map[string]any{"command": "flai manifest set --unset " + key}, ""), claude, key},
		{"a key the shell makes", root, hookedCall(t, "Bash", map[string]any{"command": "flai manifest set $KEY=true"}, ""), claude, "the shell may make another key"},
		{"the host API", root, hookedCall(t, "Bash", map[string]any{"command": "flai hostapi --timing settings.manifest '{}'"}, ""), claude, "settings.manifest"},
		{"an edit", root, hookedCall(t, "Edit", edit(manifest, "spend: false", "spend: true"), ""), claude, key},
		{"an edit in the worktree", worktree, hookedCall(t, "Edit", edit(filepath.Join(worktree, "system-flow.yaml"), "spend: false", "spend: true"), ""), claude, key},
		{"a relative path", filepath.Join(root, "wip"), hookedCall(t, "Edit", edit("../system-flow.yaml", "spend: false", "spend: true"), ""), claude, key},
		{"a whole write", root, hookedCall(t, "Write", map[string]any{"file_path": manifest, "content": "version: 1\n"}, ""), claude, key},
		{"OpenCode's edit", root, open("edit", map[string]any{"filePath": "system-flow.yaml", "oldString": "spend: false", "newString": "spend: true"}), opencode, key},
		{"OpenCode's patch", worktree, open("apply_patch", map[string]any{"patchText": "*** Begin Patch\n*** Update File: system-flow.yaml\n@@\n-      spend: false\n*** End Patch"}), opencode, key},
	}
	others := []string{
		hookedCall(t, "Bash", map[string]any{"command": "flai manifest set planning.replan=agent planning.agent='{\"model\":\"$x\"}'"}, ""),
		hookedCall(t, "Edit", edit(manifest, "name: t", "name: other"), ""),
		hookedCall(t, "Write", map[string]any{"file_path": manifest, "content": string(data) + "planning:\n  replan: agent\n"}, ""),
	}
	for _, s := range []struct{ name, role, story, who string }{
		{"the story's agent", "", "S-0001", "the story's agent cannot "},
		{"the orchestrator", guard.RoleOrchestrate, "", "the orchestrator cannot "},
		{"the delegate", guard.RoleDecide, "", " cannot "},
		{"the operator", "", "", ""},
	} {
		t.Setenv("FLAI_ROLE", s.role)
		t.Setenv("FLAI_STORY", s.story)
		t.Setenv(guard.StartedByEnv, "")
		for _, c := range changes {
			_, errOut, code := runStdin(t, c.dir, c.in, c.args...)
			if s.who == "" {
				if code != 0 || errOut != "" {
					t.Errorf("%s, %s: code %d, %s", s.name, c.name, code, errOut)
				}
				continue
			}
			for _, want := range []string{s.who, c.says, "on the delegate's settings page on the dashboard or with flai manifest set in their own shell", "thread_open"} {
				if code != 2 || !strings.Contains(errOut, want) {
					t.Errorf("%s, %s: code %d, %q, want %q", s.name, c.name, code, errOut, want)
				}
			}
		}
		if s.role != "" {
			continue // its role file decides on the rest
		}
		for _, in := range others {
			if _, errOut, code := runStdin(t, root, in, "guard"); code != 0 || errOut != "" {
				t.Errorf("%s: %s: code %d, %s", s.name, in, code, errOut)
			}
		}
	}
	log, err := os.ReadFile(filepath.Join(root, "wip", "agents", "orchestrator.md"))
	if err != nil || !strings.Contains(string(log), "flai manifest set "+key+"=true") {
		t.Errorf("the orchestrator's refusal is not logged: %v\n%s", err, log)
	}

	t.Setenv("FLAI_STORY", "S-0001")
	in := hookedCall(t, "Edit", edit(manifest, "spend: false", "spend: true"), "general-purpose")
	if _, errOut, code := runStdin(t, root, in, "guard"); code != 2 || !strings.Contains(errOut, "a sub-agent (general-purpose) cannot use Edit on "+manifest) || !strings.Contains(errOut, "final message") {
		t.Errorf("the story's sub-agent: code %d, %s", code, errOut)
	}
}
