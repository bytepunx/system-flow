package cmd

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/guard"
)

// guardedRole is a role file a project defines: the reviewer, role review,
// which may move a story to ready only while its own setting is on.
const guardedRole = `---
title: Reviewer
updated: 2026-10-28
status: active
name: reviewer
role: review
definition:
  description: Reviews.
  tools: [Read, Edit, mcp__flai__thread_open, mcp__flai__item_move]
action: review
trigger: [asked]
item: none
tools:
  - thread_open
  - {call: item_move, when: {to: backlog}}
commands:
  - flai issue new
  - flai digest
files: ["{design}/reviews/"]
permissions:
  - setting: roles.reviewer.permissions.promote_to_ready
    tools: [{call: item_move, when: to-ready}]
  - setting: roles.reviewer.permissions.publish
    tools: [release_publish]
---

The reviewer reviews.

<!-- system-flow:end-of-baseline -->

## Project additions
`

// guardedProject is a temporary project whose design folder is plans, with
// files, by name, under its workflows/roles, and block added to its
// manifest.
func guardedProject(t *testing.T, files map[string]string, block string) string {
	t.Helper()
	root := tempProject(t)
	manifest := filepath.Join(root, "system-flow.yaml")
	data, _ := os.ReadFile(manifest)
	if err := os.WriteFile(manifest, []byte(strings.Replace(string(data), "design: design", "design: plans", 1)+block), 0o644); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(root, "plans", "workflows", "roles")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

// S-0416, ADR-0207: with FLAI_ROLE naming a role a project's file defines,
// flai guard holds the session's own calls to that file: from the
// manifest's design folder, under the role's own roles.<name>.permissions,
// with its command entries matched against flai's command tree.
func TestGuardHoldsADefinedRoleToItsFile(t *testing.T) {
	t.Setenv("FLAI_ROLE", "review")
	root := guardedProject(t, map[string]string{"reviewer.md": guardedRole}, "roles:\n  reviewer:\n    permissions:\n      promote_to_ready: true\norchestration:\n  permissions:\n    publish: true\n")
	edit := func(file string) string {
		in, _ := json.Marshal(map[string]any{"tool_name": "Write", "tool_input": map[string]string{"file_path": file, "content": ""}})
		return string(in)
	}
	for _, c := range []struct {
		in   string
		code int
		err  string
	}{
		{`{"tool_name":"mcp__flai__board","tool_input":{}}`, 0, ""},
		{`{"tool_name":"mcp__flai__thread_open","tool_input":{"on":"S-1"}}`, 0, ""},
		{`{"tool_name":"mcp__flai__item_move","tool_input":{"id":"S-1","to":"backlog"}}`, 0, ""},
		{`{"tool_name":"mcp__flai__item_move","tool_input":{"id":"S-1","to":"ready"}}`, 0, ""},
		{`{"tool_name":"Bash","tool_input":{"command":"flai board --json && flai issue new x --class defect && flai digest"}}`, 0, ""},
		{edit(filepath.Join(root, "plans", "reviews", "r.md")), 0, ""},
		{`{"tool_name":"mcp__flai__item_move","tool_input":{"id":"S-1","to":"review"}}`, 2, "the role reviewer cannot move S-1 to review: it may make it only under {to: backlog} (a move to backlog and nowhere else)"},
		{`{"tool_name":"mcp__flai__release_publish","tool_input":{"reason":"r"}}`, 2, "the role reviewer cannot call release_publish: it needs roles.reviewer.permissions.publish, which is off in " + filepath.Join(root, "system-flow.yaml") + ". Ask the operator with thread_open on the item if it needs doing (plans/workflows/roles/reviewer.md, ADR-0207)."},
		{`{"tool_name":"Bash","tool_input":{"command":"flai digest harvest"}}`, 2, `the role reviewer cannot run "flai digest harvest": its role file lists no such call`},
		{edit(filepath.Join(root, "design", "reviews", "r.md")), 2, "the role reviewer cannot use Write on " + filepath.Join(root, "design", "reviews", "r.md") + ": it edits only a file under plans/reviews/."},
		{`{"tool_name":"mcp__flai__item_new","tool_input":{"type":"epic"},"agent_type":"explorer","agent_id":"a1"}`, 2, "a sub-agent (explorer) cannot call item_new"},
	} {
		_, errOut, code := runStdin(t, root, c.in, "guard")
		if code != c.code || (c.err == "" && errOut != "") || !strings.Contains(errOut, c.err) {
			t.Errorf("%s: code %d, stderr %q", c.in, code, errOut)
		}
	}
	if _, err := os.Stat(filepath.Join(root, "wip", "agents", "orchestrator.md")); err == nil {
		t.Error("a defined role's refusal was logged as the orchestrator's")
	}
}

// S-0416: a role whose file is missing or does not parse, or whose project
// cannot be read, reads and is refused every other call, naming the file or
// the folder and flai check.
func TestGuardRefusesADefinedRoleWithoutAFile(t *testing.T) {
	t.Setenv("FLAI_ROLE", "scout")
	write := `{"tool_name":"mcp__flai__thread_open","tool_input":{"on":"S-1"}}`
	read := `{"tool_name":"Bash","tool_input":{"command":"flai board --json"}}`
	for _, c := range []struct {
		name string
		dir  string
		err  string
	}{
		{"no file", guardedProject(t, map[string]string{"reviewer.md": guardedRole}, ""), "no role file under plans/workflows/roles has role scout; run flai check"},
		{"a file that does not parse", guardedProject(t, map[string]string{"reviewer.md": guardedRole, "scout.md": "---\nname: [scout\n---\n"}, ""), "plans/workflows/roles/scout.md does not parse: "},
		{"no project", t.TempDir(), "the project could not be read for the role file of scout"},
	} {
		_, errOut, code := runStdin(t, c.dir, write, "guard")
		if code != 2 || !strings.Contains(errOut, "the role scout cannot call thread_open: ") || !strings.Contains(errOut, c.err) || !strings.Contains(errOut, "run flai check") {
			t.Errorf("%s: code %d, stderr %q", c.name, code, errOut)
		}
		if _, errOut, code := runStdin(t, c.dir, read, "guard"); code != 0 || strings.Contains(errOut, "cannot") {
			t.Errorf("%s: a read: code %d, stderr %q", c.name, code, errOut)
		}
	}
}

// hookedCall is a Claude Code hook's input for a call of tool with input, by a
// sub-agent of the type who unless who is "".
func hookedCall(t *testing.T, tool string, input map[string]any, who string) string {
	t.Helper()
	call := map[string]any{"tool_name": tool, "tool_input": input}
	if who != "" {
		call["agent_type"], call["agent_id"] = who, "a1"
	}
	in, err := json.Marshal(call)
	if err != nil {
		t.Fatal(err)
	}
	return string(in)
}

// baselineDelegate is the text of the delegate's role file flai carries.
func baselineDelegate(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "internal", "roles", "baseline", "delegate.md"))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// T-4875, ADR-0433: with FLAI_ROLE=decide, flai guard holds the session's own
// calls to the delegate's role file, the project's or else flai's baseline,
// against flai's own command tree: it reads, decides a thread, logs, files and
// counts an issue, and makes a draft story of one, and every other write is refused, its
// sub-agents' too. A project that cannot be read leaves it the baseline file,
// with which it edits no file; a delegate.md that does not parse leaves it
// the reads alone.
func TestGuardHoldsTheDelegateToItsFile(t *testing.T) {
	t.Setenv("CLAUDE_PROJECT_DIR", "") // the test's own session may have one (I-0631)
	t.Setenv("FLAI_ROLE", guard.RoleDecide)
	t.Setenv("FLAI_AGENT", "delegate")
	type call struct {
		tool  string
		input map[string]any
	}
	bash := func(line string) call { return call{"Bash", map[string]any{"command": line}} }
	flai := func(tool string, input map[string]any) call { return call{"mcp__flai__" + tool, input} }
	reads := []call{
		flai("thread_get", map[string]any{"id": "TH-1"}), flai("prime", map[string]any{"role": "decide"}), flai("doc_search", map[string]any{"query": "x"}),
		bash("flai prime --role decide && flai thread show TH-1 && flai issue list --json"), bash("git log -1 && git status"),
		bash("flai release --require-met --evaluate && flai verify S-1 --last --json && flai test --manual"),
	}
	files := []call{
		flai("activity_log", map[string]any{"kind": "delegate", "summary": "Read TH-1."}),
		flai("thread_decide", map[string]any{"id": "TH-1", "confirm": true, "verdict": "x", "classes": []string{"scope"}, "reason": "x"}),
		bash(`flai thread decide TH-1 --confirm --verdict "Build it." --class scope --reason "It comes first."`),
		flai("issue_new", map[string]any{"title": "x", "class": "efficiency"}), flai("issue_bump", map[string]any{"id": "I-1"}), flai("issue_story", map[string]any{"id": "I-1"}),
		bash("flai issue new x --class efficiency --note TH-1"), bash("flai issue bump I-1 --note TH-1"), bash("flai issue story I-1"),
	}
	refused := []call{
		flai("thread_open", map[string]any{"on": "S-1"}), flai("thread_reply", map[string]any{"id": "TH-1", "text": "Yes."}), flai("thread_resolve", map[string]any{"id": "TH-1"}),
		flai("item_new", map[string]any{"type": "story", "draft": true}), flai("item_edit", map[string]any{"id": "S-1", "title": "x"}), flai("item_move", map[string]any{"id": "S-1", "to": "ready"}),
		flai("criteria_tick", map[string]any{"id": "S-1"}), flai("accept", map[string]any{"id": "S-1"}), flai("release_publish", map[string]any{"reason": "x"}), flai("issue_close", map[string]any{"id": "I-1"}),
		bash("flai thread reply TH-1 Yes"), bash("flai thread confirm TH-1"), bash("flai thread resolve TH-1"), bash("flai story new x --draft"), bash("flai edit S-1 --title x"), bash("flai move S-1 ready"),
		bash("flai criteria tick S-1 1"), bash("flai accept S-1"), bash("flai release"), bash("flai push"), bash("flai manifest set roles.delegate.after=1m"), bash("git commit -m x"),
		bash("flai release --pending --deliver --evaluate"), bash("flai verify S-1"), bash("flai test --all"), flai("test", map[string]any{"all": true}),
		// refused to every session flai serve starts
		bash("flai criteria waive S-1 1 --reason x"), bash("flai serve enable delegate"), bash("flai config set author x"),
	}
	edits := []call{
		{"Write", map[string]any{"file_path": "README.md", "content": ""}}, {"Edit", map[string]any{"file_path": "plans/system/x.md"}}, {"NotebookEdit", map[string]any{"notebook_path": "x.ipynb"}},
		bash("echo x > README.md"), bash("flai issue new x --class defect > README.md"),
	}
	unparsed := "plans/workflows/roles/delegate.md does not parse: "
	for _, p := range []struct {
		name string
		dir  string
		// closed is why every write is refused, "" while the role's file holds it
		closed string
	}{
		{"its own file", guardedProject(t, map[string]string{"delegate.md": baselineDelegate(t)}, ""), ""},
		{"no role file", guardedProject(t, nil, ""), ""},
		{"no project", t.TempDir(), ""},
		{"a file that does not parse", guardedProject(t, map[string]string{"delegate.md": "---\nname: [delegate\n---\n"}, ""), unparsed},
	} {
		run := func(c call, who string) (string, int) {
			_, errOut, code := runStdin(t, p.dir, hookedCall(t, c.tool, c.input, who), "guard")
			return errOut, code
		}
		for _, c := range reads {
			for _, who := range []string{"", "explorer"} {
				if said, code := run(c, who); code != 0 {
					t.Errorf("%s: %q reads %+v: code %d, %s", p.name, who, c, code, said)
				}
			}
		}
		for _, c := range files {
			said, code := run(c, "")
			if p.name == "no project" && c.tool == "Bash" {
				// the guard cannot tell where the command would write
				if code != 2 || !strings.Contains(said, "use the flai MCP tool") {
					t.Errorf("%s: %+v: code %d, %s", p.name, c, code, said)
				}
			} else if p.closed == "" && code != 0 || p.closed != "" && (code != 2 || !strings.Contains(said, p.closed) || !strings.Contains(said, "run flai check")) {
				t.Errorf("%s: %+v: code %d, %s", p.name, c, code, said)
			}
			if said, code := run(c, "explorer"); code != 2 || !strings.Contains(said, "a sub-agent (explorer) cannot ") {
				t.Errorf("%s: a sub-agent's %+v: code %d, %s", p.name, c, code, said)
			}
		}
		for _, c := range refused {
			if said, code := run(c, ""); code != 2 || !strings.Contains(said, " cannot ") {
				t.Errorf("%s: %+v: code %d, %s", p.name, c, code, said)
			}
			if said, code := run(c, "explorer"); code != 2 || !strings.Contains(said, "a sub-agent (explorer) cannot ") {
				t.Errorf("%s: a sub-agent's %+v: code %d, %s", p.name, c, code, said)
			}
		}
		for _, c := range edits {
			want := "the role delegate cannot "
			if p.closed == "" {
				want = "Leave the thread to the operator, say so with activity_log"
			}
			if said, code := run(c, ""); code != 2 || !strings.Contains(said, want) || !strings.Contains(said, p.closed) {
				t.Errorf("%s: %+v: code %d, %s", p.name, c, code, said)
			}
			if said, code := run(c, "general-purpose"); code != 2 || !strings.Contains(said, "a sub-agent (general-purpose) cannot ") {
				t.Errorf("%s: a sub-agent's %+v: code %d, %s", p.name, c, code, said)
			}
		}
	}
}

// S-1134: in a checkout that tracks this repository's own scripts/flai.sh, the
// delegate and its sub-agents run flai by it, and no other script of it.
func TestGuardLetsTheDelegateRunFlaiByTheProjectsScript(t *testing.T) {
	t.Setenv("FLAI_ROLE", guard.RoleDecide)
	t.Setenv("FLAI_AGENT", "delegate")
	script, err := os.ReadFile(filepath.Join("..", "..", "scripts", "flai.sh"))
	if err != nil {
		t.Fatal(err)
	}
	root := guardedProject(t, map[string]string{"delegate.md": baselineDelegate(t)}, "")
	if err := os.MkdirAll(filepath.Join(root, "scripts"), 0o755); err != nil {
		t.Fatal(err)
	}
	for name, text := range map[string]string{"flai.sh": string(script), "other.sh": "#!/bin/sh\nflai board\n"} {
		if err := os.WriteFile(filepath.Join(root, "scripts", name), []byte(text), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	gitIn(t, root, "init", "-q", "-b", "main")
	gitIn(t, root, "add", "-A")
	gitIn(t, root, "commit", "-q", "-m", "x")
	t.Chdir(root)
	for line, want := range map[string][2]int{
		"scripts/flai.sh board --json":                           {0, 0},
		"./scripts/flai.sh thread show TH-1":                     {0, 0},
		root + "/scripts/flai.sh board":                          {0, 0},
		"scripts/flai.sh issue new x --class defect --note TH-1": {0, 2},
		"scripts/flai.sh thread resolve TH-1":                    {2, 2},
		"scripts/other.sh":                                       {2, 2},
	} {
		for i, who := range []string{"", "explorer"} {
			if _, said, code := runStdin(t, root, hookedCall(t, "Bash", map[string]any{"command": line}, who), "guard"); code != want[i] {
				t.Errorf("%q runs %s: code %d, want %d, %s", who, line, code, want[i], said)
			}
		}
	}
}

// ADR-0433 §7: the delegate is held to the main checkout's delegate.md even
// once its session stands in a story's worktree whose copy lists more, so
// that a story's branch gives it nothing before the story is accepted. The
// project's folder is resolved, since git names it so and the guard compares
// paths as text, and the temporary folder is a symbolic link on macOS (I-0642).
func TestGuardHoldsTheDelegateToTheMainCheckoutsFile(t *testing.T) {
	t.Setenv("FLAI_ROLE", guard.RoleDecide)
	t.Setenv("FLAI_AGENT", "delegate")
	root, err := filepath.EvalSymlinks(guardedProject(t, map[string]string{"delegate.md": baselineDelegate(t)}, ""))
	if err != nil {
		t.Fatal(err)
	}
	gitIn(t, root, "init", "-q", "-b", "main")
	gitIn(t, root, "add", "-A")
	gitIn(t, root, "commit", "-q", "-m", "x")
	wt := filepath.Join(root, ".flai-cache", "worktrees", "S-0001")
	gitIn(t, root, "worktree", "add", "-q", "-b", "story/S-0001", wt)
	wider := strings.Replace(baselineDelegate(t), "  - issue_story\n", "  - issue_story\n  - thread_resolve\n", 1)
	if err := os.WriteFile(filepath.Join(wt, "plans", "workflows", "roles", "delegate.md"), []byte(wider), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{root, wt} {
		if _, said, code := runStdin(t, dir, hookedCall(t, "mcp__flai__thread_resolve", map[string]any{"id": "TH-1"}, ""), "guard"); code != 2 || !strings.Contains(said, "the role delegate cannot call thread_resolve") {
			t.Errorf("in %s: code %d, %s", dir, code, said)
		}
		if _, said, code := runStdin(t, dir, hookedCall(t, "mcp__flai__issue_new", map[string]any{"title": "x", "class": "defect"}, ""), "guard"); code != 0 {
			t.Errorf("in %s, an issue its file lists: code %d, %s", dir, code, said)
		}
		for line, want := range map[string]int{
			"flai issue new x --class defect":                       map[string]int{root: 0, wt: 2}[dir],
			"cd " + root + " && flai issue new x --class defect":    0,
			"cd " + wt + " && flai issue new x --class defect":      2,
			"cd /srv/other-project && flai issue bump I-1 --note x": 2,
		} {
			if _, said, code := runStdin(t, dir, hookedCall(t, "Bash", map[string]any{"command": line}, ""), "guard"); code != want || want == 2 && !strings.Contains(said, "begins with cd "+root+" &&") {
				t.Errorf("in %s, %s: code %d, want %d, %s", dir, line, code, want, said)
			}
		}
	}
}
