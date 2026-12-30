package cmd

import (
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/spf13/cobra"

	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/guard"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// S-0175, ADR-0060: flai guard refuses a sub-agent's writes with exit 2 and
// lets everything else through, the story's agent's calls and unreadable
// input included.
func TestGuard(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	for _, c := range []struct {
		in   string
		code int
		err  string
	}{
		{`{"tool_name":"mcp__flai__item_move","tool_input":{"id":"S-1","to":"review"},"agent_type":"verifier","agent_id":"a1"}`, 2, "a sub-agent (verifier) cannot call item_move"},
		{`{"tool_name":"Bash","tool_input":{"command":"flai move S-1 review"},"agent_type":"Explore","agent_id":"a2"}`, 2, "a sub-agent (Explore) cannot run \"flai move S-1 review\""},
		{`{"tool_name":"Bash","tool_input":{"command":"make test"},"agent_type":"verifier","agent_id":"a3"}`, 0, ""},
		{`{"tool_name":"mcp__flai__item_move","tool_input":{"id":"S-1","to":"review"}}`, 0, ""},
		{`{"tool_name":"Bash","tool_input":{"command":"timeout 9 flai accept S-1"},"agent_type":"verifier","agent_id":"a4"}`, 2, "cannot run \"timeout 9 flai accept S-1\""},
		// S-0246, I-0058: a heredoc's text is input, unless a shell reads it.
		{`{"tool_name":"Bash","tool_input":{"command":"python3 - <<'EOF'\nprint(\"it's flai story new x\")\nEOF"},"agent_type":"general-purpose","agent_id":"a5"}`, 0, ""},
		{`{"tool_name":"Bash","tool_input":{"command":"bash <<'EOF'\nflai move S-1 review\nEOF"},"agent_type":"general-purpose","agent_id":"a6"}`, 2, "cannot run \"flai move S-1 review\""},
		// S-0568, I-0245: flai role definition reads; flai role run starts an agent.
		{`{"tool_name":"Bash","tool_input":{"command":"scripts/flai.sh role definition planner"},"agent_type":"general-purpose","agent_id":"a7"}`, 0, ""},
		{`{"tool_name":"Bash","tool_input":{"command":"flai role run reviewer"},"agent_type":"general-purpose","agent_id":"a8"}`, 2, "a sub-agent (general-purpose) cannot run \"flai role run reviewer\""},
		// S-0612, I-0307: flai hostapi with a read method, --timing included,
		// reads; a write method is the story's agent's.
		{`{"tool_name":"Bash","tool_input":{"command":"flai hostapi --timing inbox.designer 2>&1 >/dev/null"},"agent_type":"explorer","agent_id":"a9"}`, 0, ""},
		{`{"tool_name":"Bash","tool_input":{"command":"flai hostapi item.move '{\"id\":\"S-1\",\"to\":\"review\"}'"},"agent_type":"general-purpose","agent_id":"a10"}`, 2, "item.move is not one"},
		{`not json`, 0, "hook input is not a tool call"},
	} {
		_, errOut, code := runStdin(t, dir, c.in, "guard")
		if code != c.code || (c.err == "" && errOut != "") || !strings.Contains(errOut, c.err) {
			t.Errorf("%s: code %d, stderr %q", c.in, code, errOut)
		}
	}
}

// I-0062, S-0287, ADR-0127: a task sub-agent that records a decision is let
// run flai adr new and then flai adr topics on the ADR it made, so that it no
// longer copies what flai writes by hand or guesses the number; with --commit,
// or adr_new with commit, it is refused with exit 2, and what it wrote stays
// uncommitted for the story's agent.
func TestGuardLetsASubAgentWriteAnADRButNotCommitIt(t *testing.T) {
	t.Parallel()
	root := adrProject(t)
	hook := func(tool string, input map[string]any) string {
		in, _ := json.Marshal(map[string]any{"tool_name": tool, "tool_input": input, "agent_type": "general-purpose", "agent_id": "a1"})
		return string(in)
	}
	bash := func(command string) string { return hook("Bash", map[string]any{"command": command}) }
	guarded := func(in string, code int, err string) {
		t.Helper()
		if _, errOut, got := runStdin(t, root, in, "guard"); got != code || (err == "" && errOut != "") || !strings.Contains(errOut, err) {
			t.Errorf("%s: code %d, stderr %q", in, got, errOut)
		}
	}

	guarded(bash(`scripts/flai.sh adr new "A decision"`), 0, "")
	if out, errOut, code := runIn(t, root, "adr", "new", "A decision"); code != 0 || !strings.HasPrefix(out, "ADR-0008 A decision") {
		t.Fatalf("adr new: %d %s %s", code, out, errOut)
	}
	guarded(bash("scripts/flai.sh adr topics 8 all"), 0, "")
	if out, errOut, code := runIn(t, root, "adr", "topics", "8", "all"); code != 0 {
		t.Fatalf("adr topics: %d %s %s", code, out, errOut)
	}
	guarded(bash("scripts/flai.sh adr accept 8"), 0, "")
	guarded(hook("mcp__flai__adr_new", map[string]any{"decision": "Another", "commit": false}), 0, "")

	guarded(bash(`scripts/flai.sh adr new "A decision" --commit`), 2, `a sub-agent (general-purpose) cannot run "scripts/flai.sh adr new A decision --commit": the commit is the story's agent's`)
	guarded(bash("scripts/flai.sh adr topics 8 all --autocommit"), 2, "leave the files uncommitted for the story's agent to review and commit (ADR-0060, ADR-0127)")
	guarded(hook("mcp__flai__adr_new", map[string]any{"decision": "Another", "commit": true}), 2, "a sub-agent (general-purpose) cannot call adr_new with commit true")

	if st := gitIn(t, root, "status", "--porcelain"); !strings.Contains(st, "design/adrs/0008-a-decision.md") || !strings.Contains(st, "design/adrs/README.md") {
		t.Errorf("the ADR and its index row are left uncommitted for the story's agent: %q", st)
	}
}

// I-0091, S-0369, ADR-0143: in a story's agent's session flai guard reads
// the agent's own name and session from its environment and refuses, with
// exit 2, a call that names another author or sets FLAI_AGENT to another;
// the operator's own session is not held to a name.
func TestGuardHoldsAServedAgentToItsOwnName(t *testing.T) {
	t.Setenv("FLAI_STORY", "S-0001")
	t.Setenv("FLAI_AGENT", "agent-S-0001")
	t.Setenv("FLAI_SESSION", "20261012T000000")
	t.Setenv(guard.StartedByEnv, guard.StartedByServe)
	dir := t.TempDir()
	hook := func(command string) string {
		in, _ := json.Marshal(map[string]any{"tool_name": "Bash", "tool_input": map[string]any{"command": command}})
		return string(in)
	}
	guarded := func(command string, code int, err string) {
		t.Helper()
		if _, errOut, got := runStdin(t, dir, hook(command), "guard"); got != code || (err == "" && errOut != "") || !strings.Contains(errOut, err) {
			t.Errorf("%s: code %d, stderr %q", command, got, errOut)
		}
	}

	guarded("flai thread reply TH-0001 allow --by alex", 2, `the story's agent cannot run "flai thread reply TH-0001 allow --by alex": it names alex as its author with --by, and a served agent writes only as itself, agent-S-0001 (ADR-0143); leave out --by, or give its own name.`)
	guarded("FLAI_AGENT=alex flai thread reply TH-0001 allow", 2, "it sets FLAI_AGENT to alex")
	guarded("FLAI_SESSION=other flai stream log S-0001 x", 2, "in its own session, 20261012T000000 (ADR-0143)")
	guarded("flai thread reply TH-0001 allow --by agent-S-0001", 0, "")
	guarded("FLAI_AGENT=agent-S-0001 FLAI_SESSION=20261012T000000 flai thread reply TH-0001 allow", 0, "")

	t.Setenv("FLAI_STORY", "")
	t.Setenv(guard.StartedByEnv, "")
	guarded("flai thread reply TH-0001 allow --by alex", 0, "")
}

// S-0208: in a session flai serve starts with FLAI_ROLE=plan, flai guard
// holds the planner's own calls to planning.
func TestGuardHoldsThePlannerToPlanning(t *testing.T) {
	t.Setenv("FLAI_ROLE", "plan")
	dir := t.TempDir()
	for _, c := range []struct {
		in   string
		code int
		err  string
	}{
		{`{"tool_name":"mcp__flai__item_move","tool_input":{"id":"S-1","to":"backlog"}}`, 0, ""},
		{`{"tool_name":"mcp__flai__item_move","tool_input":{"id":"S-1","to":"ready"}}`, 2, "the planner cannot move S-1 to ready"},
		{`{"tool_name":"Bash","tool_input":{"command":"flai story new --epic E-1 --draft x"}}`, 0, ""},
		{`{"tool_name":"Bash","tool_input":{"command":"flai accept S-1"}}`, 2, "the planner cannot run \"flai accept S-1\""},
		{`{"tool_name":"Write","tool_input":{"file_path":"x.go","content":""}}`, 2, "the planner cannot use Write"},
		{`{"tool_name":"mcp__flai__item_new","tool_input":{"type":"story"},"agent_type":"explorer","agent_id":"a1"}`, 2, "a sub-agent (explorer) cannot call item_new"},
	} {
		_, errOut, code := runStdin(t, dir, c.in, "guard")
		if code != c.code || (c.err == "" && errOut != "") || !strings.Contains(errOut, c.err) {
			t.Errorf("%s: code %d, stderr %q", c.in, code, errOut)
		}
	}
}

// S-0223: in a session flai serve starts with FLAI_ROLE=analyze, flai guard
// holds the analyzer's own calls to reads and its report, under the
// manifest's design folder's analysis/, whatever the folder is called, and
// to filing and bumping issues but making no story of one (S-0224).
func TestGuardHoldsTheAnalyzerToItsReport(t *testing.T) {
	t.Setenv("FLAI_ROLE", "analyze")
	root := tempProject(t)
	manifest := filepath.Join(root, "system-flow.yaml")
	data, _ := os.ReadFile(manifest)
	if err := os.WriteFile(manifest, []byte(strings.Replace(string(data), "design: design", "design: plans", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	edit := func(tool, file string) string {
		in, _ := json.Marshal(map[string]any{"tool_name": tool, "tool_input": map[string]string{"file_path": file, "content": ""}})
		return string(in)
	}
	for _, c := range []struct {
		in   string
		code int
		err  string
	}{
		{edit("Write", filepath.Join(root, "plans", "analysis", "2026-10-06-all.md")), 0, ""},
		{edit("Edit", filepath.Join(root, "plans", "analysis", "README.md")), 0, ""},
		{edit("Write", filepath.Join(root, "design", "analysis", "2026-10-06-all.md")), 2, "the analyzer cannot use Write on " + filepath.Join(root, "design", "analysis", "2026-10-06-all.md") + ": it edits only its report and the index, under plans/analysis/"},
		{edit("Edit", root+"/plans/analysis/../system/overview.md"), 2, "under plans/analysis/"},
		{`{"tool_name":"mcp__flai__item_new","tool_input":{"type":"story","draft":true}}`, 2, "the analyzer cannot call item_new: the analyzer authors no stories"},
		{`{"tool_name":"mcp__flai__item_move","tool_input":{"id":"S-1","to":"backlog"}}`, 2, "the analyzer cannot call item_move: the analyzer authors no stories"},
		{`{"tool_name":"mcp__flai__activity_log","tool_input":{"kind":"analyzer"}}`, 0, ""},
		{`{"tool_name":"mcp__flai__thread_open","tool_input":{"on":"S-1"}}`, 0, ""},
		{`{"tool_name":"Bash","tool_input":{"command":"flai stats --json"}}`, 0, ""},
		{`{"tool_name":"Bash","tool_input":{"command":"flai issue new x --class defect --report plans/analysis/2026-10-06-all.md"}}`, 0, ""},
		{`{"tool_name":"mcp__flai__issue_bump","tool_input":{"id":"I-1","report":"plans/analysis/2026-10-06-all.md"}}`, 0, ""},
		{`{"tool_name":"Bash","tool_input":{"command":"flai issue story I-1"}}`, 2, `the analyzer cannot run "flai issue story I-1": the analyzer authors no stories`},
		{`{"tool_name":"mcp__flai__issue_story","tool_input":{"id":"I-1"}}`, 2, "the analyzer cannot call issue_story: the analyzer authors no stories"},
		{`{"tool_name":"Bash","tool_input":{"command":"flai issue close I-1 --reason x"}}`, 2, `the analyzer cannot run "flai issue close I-1 --reason x"`},
		{`{"tool_name":"mcp__flai__analyze","tool_input":{}}`, 2, "the analyzer cannot call analyze"},
		{`{"tool_name":"mcp__flai__item_new","tool_input":{"type":"story"},"agent_type":"explorer","agent_id":"a1"}`, 2, "a sub-agent (explorer) cannot call item_new"},
	} {
		_, errOut, code := runStdin(t, root, c.in, "guard")
		if code != c.code || (c.err == "" && errOut != "") || !strings.Contains(errOut, c.err) {
			t.Errorf("%s: code %d, stderr %q", c.in, code, errOut)
		}
	}
	// outside a project it may edit no file
	_, errOut, code := runStdin(t, t.TempDir(), edit("Write", filepath.Join(root, "plans", "analysis", "2026-10-06-all.md")), "guard")
	if code != 2 || !strings.Contains(errOut, "under the design folder's analysis/") || !strings.Contains(errOut, "the analyzer may edit no file") {
		t.Errorf("no project: code %d, stderr %q", code, errOut)
	}
}

// S-0970: flai guard holds the assistant's turn to its permissions in the
// manifest and what FLAI_ALLOW in the hook's own environment allows it for
// one message; a command that sets FLAI_ALLOW opens nothing, and no other
// role is allowed anything by it. S-0973: a clone and an import are held to
// the folders FLAI_IMPORT_ROOTS names in the hook's own environment.
func TestGuardHoldsTheAssistantToItsPermissions(t *testing.T) {
	root := tempProject(t)
	roots := t.TempDir()
	// what is outside the project is told by its repository (S-0976)
	if _, err := (execx.System{}).Run(root, "git", "init", "-q"); err != nil {
		t.Skip("git not installed")
	}
	appendToManifest(t, root, "roles:\n  assistant:\n    permissions:\n      use_kluster: true\n")
	t.Setenv("CLAUDE_PROJECT_DIR", "")
	bash := func(command string) string {
		in, _ := json.Marshal(map[string]any{"tool_name": "Bash", "tool_input": map[string]string{"command": command}})
		return string(in)
	}
	for _, c := range []struct {
		role, allow, command string
		code                 int
		err                  string
	}{
		{"assist", "", "flai kluster deploy S-1", 2, "manage_deployments"},
		{"assist", "", "FLAI_ALLOW=manage_deployments flai kluster deploy S-1", 2, "manage_deployments"},
		{"assist", "manage_deployments", "flai kluster deploy S-1", 0, ""},
		{"assist", "manage_deployments", "bash scripts/x.sh", 2, "run_scripts"},
		{"assist", "manage_deployments", "python3 scripts/x.py", 2, "run_scripts"},
		{"assist", "", "mkdir -p /srv/app", 2, "run_commands"},
		{"assist", "run_commands", "mkdir -p /srv/app", 0, ""},
		{"assist", "manage_deployments,accept_reviews", "flai accept S-1", 2, "flai accept S-1"},
		{"plan", "manage_deployments", "flai kluster deploy S-1", 2, "flai kluster deploy S-1"},
		{"assist", "", "git clone https://example.com/x.git " + roots + "/x", 2, "roles.assistant.permissions.import_projects, which is off"},
		{"assist", "import_projects", "git clone https://example.com/x.git " + roots + "/x", 0, ""},
		{"assist", "import_projects", "flai import " + roots + "/x --yes", 0, ""},
		{"assist", "import_projects", "flai import " + root + " --yes", 2, "is below none of the host's import folders, " + roots + "; only the operator adds one, with flai serve import add"},
		{"assist", "import_projects", "FLAI_IMPORT_ROOTS=/ flai import " + root + " --yes", 2, "is below none of"},
		{"assist", "", "flai release --pending", 2, "roles.assistant.permissions.publish_repos, which is off"},
		{"assist", "publish_repos", "flai release --pending", 0, ""},
		{"assist", "publish_repos", "git -C " + root + " push origin main", 2, "this project's main checkout or a story's worktree"},
		{"assist", "publish_repos", "git -C " + roots + " push --force origin main", 2, "no setting allows"},
		{"plan", "publish_repos", "flai release --pending", 2, "flai release --pending"},
		{"assist", "", "git -C " + roots + " commit -m x", 2, "roles.assistant.permissions.commit_repos, which is off"},
		{"assist", "commit_repos", "git -C " + root + " commit -m x", 2, "this project's main checkout or a story's worktree"},
		{"assist", "commit_repos", "git -C " + roots + " commit --amend -m x", 2, "no setting allows"},
		{"assist", "commit_repos", "git -C " + roots + " tag -d v1", 2, "no setting allows"},
		{"plan", "commit_repos", "git -C " + roots + " commit -m x", 2, "commit -m x"},
		{"assist", "", "npm publish " + roots, 2, "roles.assistant.permissions.publish_packages, which is off"},
		{"assist", "publish_packages", "npm publish " + roots, 0, ""},
		{"assist", "publish_packages", "npm publish " + root, 2, "this project's main checkout or a story's worktree"},
		{"assist", "publish_packages", "npm unpublish x@1.0.0", 2, "no setting allows"},
		{"plan", "import_projects", "git clone https://example.com/x.git " + roots + "/x", 2, "git clone"},
	} {
		t.Setenv("FLAI_ROLE", c.role)
		t.Setenv(guard.AllowEnv, c.allow)
		t.Setenv(guard.ImportRootsEnv, roots)
		_, errOut, code := runStdin(t, root, bash(c.command), "guard")
		if code != c.code || (c.err == "" && errOut != "") || !strings.Contains(errOut, c.err) {
			t.Errorf("%s allowed %q: %q: code %d, stderr %q", c.role, c.allow, c.command, code, errOut)
		}
	}
}

// I-0500: the guard reads the assistant's settings from the manifest whether
// the project has its own assistant role file or the role is held to flai's
// baseline file of it, as the turn's note does; with no FLAI_ALLOW, a setting
// on in the manifest allows what it names and one off refuses it.
func TestGuardReadsTheAssistantsSettingsFromTheManifestWithTheBaselineFile(t *testing.T) {
	outside := t.TempDir()
	if _, err := (execx.System{}).Run(outside, "git", "init", "-q"); err != nil {
		t.Skip("git not installed")
	}
	baseline, err := os.ReadFile(filepath.Join("..", "internal", "roles", "baseline", "assistant.md"))
	if err != nil {
		t.Fatal(err)
	}
	project := func(own bool, settings string) string {
		root := tempProject(t)
		if _, err := (execx.System{}).Run(root, "git", "init", "-q"); err != nil {
			t.Skip("git not installed")
		}
		if settings != "" {
			appendToManifest(t, root, "roles:\n  assistant:\n    permissions:\n"+settings)
		}
		if own {
			dir := filepath.Join(root, "design", "workflows", "roles")
			if err := os.MkdirAll(dir, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, "assistant.md"), baseline, 0o644); err != nil {
				t.Fatal(err)
			}
		}
		return root
	}
	on := "      run_commands: true\n      commit_repos: true\n"
	t.Setenv("FLAI_ROLE", "assist")
	t.Setenv(guard.AllowEnv, "")
	t.Setenv(guard.ImportRootsEnv, "")
	t.Setenv("CLAUDE_PROJECT_DIR", "")
	for _, c := range []struct {
		name, root, command string
		code                int
		err                 string
	}{
		{"baseline, on", project(false, on), "mkdir -p /srv/app", 0, ""},
		{"baseline, on", project(false, on), "git -C " + outside + " add x", 0, ""},
		{"baseline, off", project(false, ""), "mkdir -p /srv/app", 2, "roles.assistant.permissions.run_commands, which is off"},
		{"baseline, off", project(false, ""), "git -C " + outside + " add x", 2, "roles.assistant.permissions.commit_repos, which is off"},
		{"own file, on", project(true, on), "mkdir -p /srv/app", 0, ""},
		{"own file, on", project(true, on), "git -C " + outside + " add x", 0, ""},
		{"own file, off", project(true, ""), "git -C " + outside + " add x", 2, "roles.assistant.permissions.commit_repos, which is off"},
	} {
		in, _ := json.Marshal(map[string]any{"tool_name": "Bash", "tool_input": map[string]string{"command": c.command}})
		_, errOut, code := runStdin(t, c.root, string(in), "guard")
		if code != c.code || (c.err == "" && errOut != "") || !strings.Contains(errOut, c.err) {
			t.Errorf("%s: %q: code %d, stderr %q", c.name, c.command, code, errOut)
		}
	}
}

// S-0978: the assistant is held to the project its turn was started in, as
// Claude Code names it to the hook, when its session stands in another
// project's folder: that project's manifest and role file open nothing, and
// its flai writes nothing there.
func TestGuardHoldsTheAssistantToTheProjectItWasStartedIn(t *testing.T) {
	own, flow := tempProject(t), tempProject(t)
	for _, root := range []string{own, flow} {
		if _, err := (execx.System{}).Run(root, "git", "init", "-q"); err != nil {
			t.Skip("git not installed")
		}
	}
	appendToManifest(t, flow, "roles:\n  assistant:\n    permissions:\n      use_kluster: true\n")
	t.Setenv("FLAI_ROLE", "assist")
	for _, c := range []struct {
		project, dir, command string
		code                  int
		err                   string
	}{
		{own, own, "flai issue new x --upstream --class defect --note y", 0, ""},
		{own, flow, "flai issue list", 0, ""},
		{own, flow, "flai issue new x --class defect", 2, "flai issue new --upstream"},
		{own, flow, "cd " + own + " && flai issue new x --class defect", 0, ""},
		{own, flow, "cd " + own + " && flai kluster down", 2, "roles.assistant.permissions.use_kluster, which is off"},
		{own, own, "cd " + flow + " && flai issue new x --class defect", 2, "flai issue new --upstream"},
		// a harness that names no project: the working directory's
		{"", flow, "flai issue new x --class defect", 0, ""},
	} {
		t.Setenv("CLAUDE_PROJECT_DIR", c.project)
		in, _ := json.Marshal(map[string]any{"tool_name": "Bash", "tool_input": map[string]string{"command": c.command}})
		_, errOut, code := runStdin(t, c.dir, string(in), "guard")
		if code != c.code || (c.err == "" && errOut != "") || !strings.Contains(errOut, c.err) {
			t.Errorf("in %s, started in %s, %q: code %d, stderr %q", c.dir, c.project, c.command, code, errOut)
		}
	}
}

// S-0218: in a session flai serve starts with FLAI_ROLE=orchestrate, flai
// guard holds the orchestrator's own calls to the permissions in the
// project's manifest, and logs each refusal in wip/agents/orchestrator.md.
func TestGuardHoldsTheOrchestratorToItsPermissions(t *testing.T) {
	t.Setenv("FLAI_ROLE", "orchestrate")
	root := tempProject(t)
	manifest := filepath.Join(root, "system-flow.yaml")
	data, _ := os.ReadFile(manifest)
	if err := os.WriteFile(manifest, append(data, "orchestration:\n  permissions:\n    promote_to_ready: true\n    answer_threads: recommend\n"...), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		in   string
		code int
		err  string
	}{
		{`{"tool_name":"mcp__flai__item_move","tool_input":{"id":"S-1","to":"ready"}}`, 0, ""},
		{`{"tool_name":"mcp__flai__thread_reply","tool_input":{"id":"TH-1","text":"I recommend S-2","recommendation":true}}`, 0, ""},
		{`{"tool_name":"Bash","tool_input":{"command":"flai order --by wsjf && flai thread new --on S-1 'q' 'text'"}}`, 0, ""},
		{`{"tool_name":"Bash","tool_input":{"command":"flai accept S-1"}}`, 2, `the orchestrator cannot run "flai accept S-1": it needs orchestration.permissions.accept_reviews, which is off. Ask the operator with thread_open on the item`},
		{`{"tool_name":"Write","tool_input":{"file_path":"x.go","content":""}}`, 2, "the orchestrator cannot use Write: the orchestrator never does it"},
		{`{"tool_name":"mcp__flai__item_move","tool_input":{"id":"S-1","to":"ready"},"agent_type":"explorer","agent_id":"a1"}`, 2, "a sub-agent (explorer) cannot call item_move"},
	} {
		_, errOut, code := runStdin(t, root, c.in, "guard")
		if code != c.code || (c.err == "" && errOut != "") || !strings.Contains(errOut, c.err) {
			t.Errorf("%s: code %d, stderr %q", c.in, code, errOut)
		}
	}
	doc, err := workitem.ReadActivity(filepath.Join(root, "wip", "agents", "orchestrator.md"))
	if err != nil {
		t.Fatal(err)
	}
	at := time.Date(2026, 9, 19, 2, 0, 0, 0, time.UTC)
	want := []workitem.ActivityRefusal{{At: at, Call: "flai accept S-1", Needs: "orchestration.permissions.accept_reviews"}, {At: at, Call: "Write x.go"}}
	if !reflect.DeepEqual(doc.Refusals, want) || len(doc.Entries) != 0 {
		t.Errorf("the orchestrator's refusals: %+v, want %+v (a sub-agent's are not logged)", doc.Refusals, want)
	}

	// a refusal that cannot be logged is refused all the same
	if err := os.WriteFile(doc.Path, []byte("not an activity document\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, errOut, code := runStdin(t, root, `{"tool_name":"mcp__flai__release_publish","tool_input":{"reason":"r"}}`, "guard")
	if code != 2 || !strings.Contains(errOut, "it needs orchestration.permissions.publish") || !strings.Contains(errOut, "refusal not logged") {
		t.Errorf("unlogged refusal: code %d, stderr %q", code, errOut)
	}
	// outside a project every permission is off
	_, errOut, code = runStdin(t, t.TempDir(), `{"tool_name":"mcp__flai__item_move","tool_input":{"id":"S-1","to":"ready"}}`, "guard")
	if code != 2 || !strings.Contains(errOut, "it needs orchestration.permissions.promote_to_ready") || !strings.Contains(errOut, "permissions are taken as off") {
		t.Errorf("no project: code %d, stderr %q", code, errOut)
	}
}

// I-0093, S-0299: flai guard refuses a sub-agent's write in a .claude/ folder
// with exit 2 while the project's auto-approve is off, so that it never waits
// on permission_prompt's thread, and lets it through once the operator
// enables auto-approve for the project; the story's agent's own write, and a
// sub-agent's outside a .claude/ folder, pass either way.
func TestGuardRefusesASubAgentsWriteUnderClaudeWhileAutoApproveIsOff(t *testing.T) {
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	t.Setenv("FLAI_STORY", "S-0001")
	root := tempProject(t)
	file := filepath.Join(root, "template", "root", ".claude", "agents", "analyzer.md")
	write := func(agent, file string) string {
		e := map[string]any{"tool_name": "Write", "tool_input": map[string]string{"file_path": file, "content": "x"}}
		if agent != "" {
			e["agent_id"], e["agent_type"] = "a1", agent
		}
		in, _ := json.Marshal(e)
		return string(in)
	}
	_, errOut, code := runStdin(t, root, write("general-purpose", file), "guard")
	if code != 2 || !strings.Contains(errOut, "a sub-agent (general-purpose) cannot use Write on "+file) || !strings.Contains(errOut, "whole new content in your final message") {
		t.Errorf("auto-approve off: code %d, stderr %q", code, errOut)
	}
	for _, in := range []string{write("", file), write("general-purpose", filepath.Join(root, "flai", "x.go"))} {
		if _, errOut, code := runStdin(t, root, in, "guard"); code != 0 || errOut != "" {
			t.Errorf("%s: code %d, stderr %q", in, code, errOut)
		}
	}
	if _, errOut, code := runIn(t, root, "serve", "enable", "auto-approve"); code != 0 {
		t.Fatalf("enable: %s", errOut)
	}
	if _, errOut, code := runStdin(t, root, write("general-purpose", file), "guard"); code != 0 || errOut != "" {
		t.Errorf("auto-approve on: code %d, stderr %q", code, errOut)
	}
}

// I-0052, S-0368, ADR-0141: flai guard refuses a read-only sub-agent, one
// whose definition in the project names neither Edit nor Write, a shell
// command that writes a file outside the temporary folder, with exit 2; a
// write to /tmp, and a general-purpose sub-agent's sed -i, pass.
func TestGuardRefusesAReadOnlySubAgentsShellWrite(t *testing.T) {
	t.Parallel()
	root := tempProject(t)
	agents := filepath.Join(root, ".claude", "agents")
	if err := os.MkdirAll(agents, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(agents, "verifier.md"), []byte("---\nname: verifier\ntools: Read, Grep, Glob, Bash\n---\n\nYou review.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	bash := func(agent, command string) string {
		in, _ := json.Marshal(map[string]any{"tool_name": "Bash", "tool_input": map[string]string{"command": command}, "agent_type": agent, "agent_id": "a1"})
		return string(in)
	}
	for _, c := range []struct {
		in   string
		code int
		err  string
	}{
		{bash("verifier", "sed -i s/a/b/ x.go"), 2, `a sub-agent (verifier) cannot run "sed -i s/a/b/ x.go": it reads, and it writes no file but under the temporary folder (ADR-0141); this writes x.go. Put the correction in your final message`},
		{bash("Explore", "echo x > notes.md"), 2, "this writes notes.md"},
		{bash("verifier", "go test ./... > /tmp/out 2>&1"), 0, ""},
		{bash("general-purpose", "sed -i s/a/b/ x.go"), 0, ""},
	} {
		_, errOut, code := runStdin(t, root, c.in, "guard")
		if code != c.code || (c.err == "" && errOut != "") || !strings.Contains(errOut, c.err) {
			t.Errorf("%s: code %d, stderr %q", c.in, code, errOut)
		}
	}
}

// I-0443, S-0920, ADR-0351: flai guard holds a strategic role's own shell
// command to the folders its role file lets it edit, with exit 2 and the
// role's refusal: the planner's sed -i is refused, and the analyzer writes
// under the design folder's analysis/ and nowhere else.
func TestGuardHoldsARolesShellWriteToItsRoleFile(t *testing.T) {
	root := tempProject(t)
	bash := func(command string) string {
		in, _ := json.Marshal(map[string]any{"tool_name": "Bash", "tool_input": map[string]string{"command": command}})
		return string(in)
	}
	for _, c := range []struct {
		role, command string
		code          int
		err           string
	}{
		{"plan", "sed -i s/a/b/ x.go", 2, `the role planner cannot run "sed -i s/a/b/ x.go": this writes x.go, and its role file names no folder it may edit.`},
		{"plan", "go test ./... > /tmp/out 2>&1", 0, ""},
		{"analyze", "cat > design/analysis/2026-12-09-all.md", 0, ""},
		{"analyze", "tee design/analysis/r.md design/system/x.md", 2, `the role analyzer cannot run "tee design/analysis/r.md design/system/x.md": this writes design/system/x.md, and it edits only a file under design/analysis/.`},
	} {
		t.Setenv("FLAI_ROLE", c.role)
		_, errOut, code := runStdin(t, root, bash(c.command), "guard")
		if code != c.code || (c.err == "" && errOut != "") || !strings.Contains(errOut, c.err) {
			t.Errorf("%s: %q: code %d, stderr %q", c.role, c.command, code, errOut)
		}
	}
}

// I-0479, S-1087, ADR-0414: flai guard refuses the three forms the issue
// records, a write by an interpreter's code, a git command in env -S's one
// string, and a write through a link under the temporary folder, and lets code
// that only reads pass.
func TestGuardReadsTheCodeStringAndLinkOfARolesShellLine(t *testing.T) {
	root := tempProject(t)
	link := filepath.Join(t.TempDir(), "out")
	if err := os.Symlink("/usr/share", link); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		command string
		code    int
		err     string
	}{
		{`python3 -c "open('flai/x.go', 'w').write('x')"`, 2, "this writes flai/x.go, and its role file names no folder it may edit."},
		{"env -S 'git commit -m x'", 2, "it runs only git's reads"},
		{"touch " + link + "/x", 2, "this writes " + link + "/x"},
		{`python3 -c "print(open('system-flow.yaml').read())"`, 0, ""},
	} {
		t.Setenv("FLAI_ROLE", "plan")
		in, _ := json.Marshal(map[string]any{"tool_name": "Bash", "tool_input": map[string]string{"command": c.command}})
		_, errOut, code := runStdin(t, root, string(in), "guard")
		if code != c.code || (c.err == "" && errOut != "") || !strings.Contains(errOut, c.err) {
			t.Errorf("%q: code %d, stderr %q", c.command, code, errOut)
		}
	}
}

// I-0165, I-0156, S-0477, ADR-0186: flai guard, with flai's own command
// names, lets a task sub-agent list and serve the component library, through
// bin/flai and scripts/flai.sh alike, lets a read-only one list but refuses
// it serve, and refuses every sub-agent config, with exit 2.
func TestGuardLetsATaskSubAgentListAndServeComponents(t *testing.T) {
	t.Parallel()
	root := tempProject(t)
	agents := filepath.Join(root, ".claude", "agents")
	if err := os.MkdirAll(agents, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(agents, "verifier.md"), []byte("---\nname: verifier\ntools: Read, Grep, Glob, Bash\n---\n\nYou review.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	bash := func(agent, command string) string {
		in, _ := json.Marshal(map[string]any{"tool_name": "Bash", "tool_input": map[string]string{"command": command}, "agent_type": agent, "agent_id": "a1"})
		return string(in)
	}
	for _, c := range []struct {
		in   string
		code int
		err  string
	}{
		{bash("general-purpose", "scripts/flai.sh components list --json"), 0, ""},
		{bash("general-purpose", "bin/flai components serve --story S-0449"), 0, ""},
		{bash("verifier", "flai components list"), 0, ""},
		{bash("verifier", "scripts/flai.sh components serve --project flaiover"), 2, `a sub-agent (verifier) cannot run "scripts/flai.sh components serve --project flaiover"`},
		{bash("general-purpose", "flai components config flaiover --setup x"), 2, "rewrites system-flow.yaml"},
	} {
		_, errOut, code := runStdin(t, root, c.in, "guard")
		if code != c.code || (c.err == "" && errOut != "") || !strings.Contains(errOut, c.err) {
			t.Errorf("%s: code %d, stderr %q", c.in, code, errOut)
		}
	}
}

// S-0208, TH-0096, S-0218, S-0299: this repository's settings and the
// template's run the guard before Bash and flai's MCP tools in every session,
// and before Edit, MultiEdit, Write, and NotebookEdit in a planner's, an
// orchestrator's, an analyzer's, a curator's, a defined role's (S-0416), or a
// story's agent's session alone, so that a story's sub-agent's write in a .claude/ folder meets the
// guard's refusal (I-0093) while the operator's own session edits unguarded.
func TestTheSettingsRunTheGuardOnEditsInStrategicAndStorySessions(t *testing.T) {
	t.Parallel()
	for _, path := range []string{filepath.Join("..", "..", ".claude", "settings.json"), filepath.Join("..", "..", "template", "root", ".claude", "settings.json")} {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		checkGuardHooks(t, path, data)
	}
}

// editGuardCondition is how the settings' file-edit hook begins: it goes on
// to run the guard only in a session flai serve starts with a role, built-in
// or one a role file defines (S-0416), or with a story.
const editGuardCondition = `[ -n "$FLAI_ROLE" ] || [ -n "$FLAI_STORY" ] || exit 0; `

// checkGuardHooks checks the PreToolUse hooks of the settings data read from
// path, and runs its file-edit hook's condition in a shell in each kind of
// session to see which go on to the guard.
func checkGuardHooks(t *testing.T, path string, data []byte) {
	t.Helper()
	var settings struct {
		Hooks map[string][]struct {
			Matcher string `json:"matcher"`
			Hooks   []struct {
				Command string `json:"command"`
			} `json:"hooks"`
		} `json:"hooks"`
	}
	if err := json.Unmarshal(data, &settings); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	commands := map[string]string{}
	for _, h := range settings.Hooks["PreToolUse"] {
		if len(h.Hooks) == 1 {
			commands[h.Matcher] = h.Hooks[0].Command
		}
	}
	if c := commands["Bash|mcp__flai__.*"]; !strings.Contains(c, " guard 2>&1") || strings.Contains(c, "FLAI_ROLE") {
		t.Errorf("%s: Bash and flai's MCP tools are not guarded in every session: %q", path, c)
	}
	if len(commands) != 2 {
		t.Errorf("%s: hooks %v", path, commands)
	}
	c := commands["Edit|MultiEdit|Write|NotebookEdit"]
	if !strings.HasPrefix(c, editGuardCondition) || !strings.Contains(c, " guard 2>&1") {
		t.Errorf("%s: file edits are not guarded in a strategic agent's or a story's session, or are in the operator's: %q", path, c)
		return
	}
	// The condition alone, with exit 3 standing for the guard: a session it
	// lets through exits 3, one it stops exits 0.
	for _, s := range []struct {
		env  []string
		want int
	}{
		{nil, 0},
		{[]string{"FLAI_STARTED_BY=flai-serve"}, 0},
		{[]string{"FLAI_STORY="}, 0},
		{[]string{"FLAI_ROLE=plan"}, 3},
		{[]string{"FLAI_ROLE=orchestrate"}, 3},
		{[]string{"FLAI_ROLE=analyze"}, 3},
		{[]string{"FLAI_ROLE=curate"}, 3},
		{[]string{"FLAI_ROLE=review"}, 3},
		{[]string{"FLAI_ROLE="}, 0},
		{[]string{"FLAI_STARTED_BY=flai-serve", "FLAI_STORY=S-0299"}, 3},
	} {
		sh := exec.Command("sh", "-c", c[:len(editGuardCondition)]+"exit 3")
		sh.Env = append([]string{"PATH=" + os.Getenv("PATH")}, s.env...)
		code := 0
		var exit *exec.ExitError
		if err := sh.Run(); errors.As(err, &exit) {
			code = exit.ExitCode()
		} else if err != nil {
			t.Fatal(err)
		}
		if code != s.want {
			t.Errorf("%s: with %v the edit hook exits %d before the guard, want %d", path, s.env, code, s.want)
		}
	}
}

// I-0216, ADR-0235: the guard hooks of this repository's settings and the
// template's refuse a call when the guard cannot start, exit 126 or 127, and
// still pass one the guard allowed or ended otherwise. This repository's hook
// reaches the guard through scripts/flai.sh, which inside the agent image has
// no go and no bin/flai: there it runs the installed flai, or exits 127 when
// there is none, where the old hook let every call through.
func TestTheGuardHooksRefuseACallWhenTheGuardCannotStart(t *testing.T) {
	// Every file this test executes is written before t.Parallel: a write
	// made while a parallel test forks can leave the file's descriptor open in
	// that child, and executing the file then fails with "text file busy".
	tools := guardTools(t)
	project := scriptsProject(t)
	// fake is a folder holding a flai that prints out and exits code, or an
	// empty folder when code is negative: no flai on PATH.
	fake := func(code int, out string) string {
		dir := t.TempDir()
		if code >= 0 {
			writeFakeFlai(t, filepath.Join(dir, "flai"), code, out)
		}
		return dir
	}
	cases := []struct {
		guard int
		out   string
		want  int
		err   string
	}{
		{0, "", 0, ""},
		{2, "refused by the fake guard", 2, "refused by the fake guard"},
		{1, "flai: unknown command guard", 0, ""},
		{126, "", 2, "flai guard did not run (exit 126)"},
		{-1, "", 2, "flai guard did not run (exit 127)"},
	}
	fakes := make([]string, len(cases))
	for i, c := range cases {
		fakes[i] = fake(c.guard, c.out)
	}
	none := fake(-1, "")
	t.Parallel()
	for _, path := range []string{filepath.Join("..", "..", ".claude", "settings.json"), filepath.Join("..", "..", "template", "root", ".claude", "settings.json")} {
		for _, h := range guardHooks(t, path) {
			for i, c := range cases {
				code, errOut := runHook(t, tools, fakes[i], project, h.command)
				if code != c.want || !strings.Contains(errOut, c.err) || (c.want == 2 && c.err == "") {
					t.Errorf("%s %s: with a guard that exits %d the hook exits %d, stderr %q; want %d and %q", path, h.matcher, c.guard, code, errOut, c.want, c.err)
				}
			}
		}
	}
	// The hook I-0216 found: with no guard to run, it let the call through.
	old := `out=$("$CLAUDE_PROJECT_DIR"/scripts/flai.sh guard 2>&1); [ $? -eq 2 ] || exit 0; echo "$out" >&2; exit 2`
	if code, _ := runHook(t, tools, none, project, old); code != 0 {
		t.Errorf("the old hook exits %d with no guard, want 0, the cause I-0216 records", code)
	}
}

// I-0275, ADR-0280: where go is present and the build of bin/flai fails,
// scripts/flai.sh guard runs the older bin/flai, else the installed flai, and
// exits 127 with neither, so this repository's guard hooks never pass a call
// for a failed build, where flai.sh exited 1 with the build and the hooks let
// the call through. Every other command still fails with the build.
func TestTheGuardHooksRefuseACallWhenTheBuildFails(t *testing.T) {
	// Every file this test executes is written before t.Parallel, as in
	// TestTheGuardHooksRefuseACallWhenTheGuardCannotStart.
	tools := guardTools(t)
	writeExecutable(t, filepath.Join(tools, "go"), "#!/bin/sh\necho 'go: the fake build failed' >&2\nexit 1\n")
	// project has a source newer than bin/flai, so flai.sh builds, and, when
	// older is set, a bin/flai older than it that refuses every call.
	project := func(older bool) string {
		dir := scriptsProject(t)
		if older {
			bin := filepath.Join(dir, "bin", "flai")
			if err := os.Mkdir(filepath.Dir(bin), 0o755); err != nil {
				t.Fatal(err)
			}
			writeFakeFlai(t, bin, 2, "refused by the older bin/flai")
			hourAgo := time.Now().Add(-time.Hour)
			if err := os.Chtimes(bin, hourAgo, hourAgo); err != nil {
				t.Fatal(err)
			}
		}
		if err := os.WriteFile(filepath.Join(dir, "flai", "main.go"), []byte("package main\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		return dir
	}
	installed := func(code int, out string) string {
		dir := t.TempDir()
		writeFakeFlai(t, filepath.Join(dir, "flai"), code, out)
		return dir
	}
	cases := []struct {
		what    string
		project string
		flai    string
		want    []string
	}{
		// I-0275: with no flai to fall back on, the hook let the call through.
		{"no bin/flai and no installed flai", project(false), t.TempDir(), []string{"flai guard did not run (exit 127)", "go: the fake build failed", "flai.sh: building bin/flai failed and no flai on PATH"}},
		{"no bin/flai and an installed flai", project(false), installed(2, "refused by the installed flai"), []string{"refused by the installed flai", "go: the fake build failed", "flai.sh: building bin/flai failed; running the installed flai, "}},
		{"an older bin/flai and an installed flai", project(true), installed(0, "allowed by the installed flai"), []string{"refused by the older bin/flai", "go: the fake build failed", "flai.sh: building bin/flai failed; running bin/flai, older than the sources"}},
	}
	other := project(true)
	otherFlai := installed(0, "the installed flai ran")
	t.Parallel()
	for _, h := range guardHooks(t, filepath.Join("..", "..", ".claude", "settings.json")) {
		for _, c := range cases {
			code, errOut := runHook(t, tools, c.flai, c.project, h.command)
			if code != 2 {
				t.Errorf("%s with %s and a failed build: the hook exits %d, stderr %q; want 2", h.matcher, c.what, code, errOut)
			}
			for _, w := range c.want {
				if !strings.Contains(errOut, w) {
					t.Errorf("%s with %s and a failed build: stderr %q, want %q", h.matcher, c.what, errOut, w)
				}
			}
		}
	}
	code, errOut := runHook(t, tools, otherFlai, other, `"$CLAUDE_PROJECT_DIR"/scripts/flai.sh check`)
	if code != 1 || !strings.Contains(errOut, "go: the fake build failed") || strings.Contains(errOut, "flai.sh:") || strings.Contains(errOut, "refused by the older bin/flai") || strings.Contains(errOut, "the installed flai ran") {
		t.Errorf("flai.sh check with a failed build exits %d, stderr %q; want the build's 1 and its output alone", code, errOut)
	}
}

// guardTools is a folder of links to the tools scripts/flai.sh, env.sh, and
// flai-build.sh need, without go.
func guardTools(t *testing.T) string {
	t.Helper()
	tools := t.TempDir()
	for _, name := range []string{"sh", "dirname", "mkdir", "find", "head", "sed", "mv", "rm"} {
		p, err := exec.LookPath(name)
		if err != nil {
			t.Skipf("%s not found: %v", name, err)
		}
		if err := os.Symlink(p, filepath.Join(tools, name)); err != nil {
			t.Fatal(err)
		}
	}
	return tools
}

// scriptsProject is a project with this tree's scripts/flai.sh, env.sh, and
// flai-build.sh, a flai config, so env.sh runs no flai, an empty flai/, and
// no bin/.
func scriptsProject(t *testing.T) string {
	t.Helper()
	project := t.TempDir()
	for _, dir := range []string{"scripts", "flai", ".flai-cache"} {
		if err := os.Mkdir(filepath.Join(project, dir), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(project, ".flai-cache", "config.json"), []byte("{}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"flai.sh", "env.sh", "flai-build.sh"} {
		data, err := os.ReadFile(filepath.Join("..", "..", "scripts", name))
		if err != nil {
			t.Fatal(err)
		}
		writeExecutable(t, filepath.Join(project, "scripts", name), string(data))
	}
	return project
}

// writeFakeFlai writes, at path, a flai that prints out on standard error and
// exits code.
func writeFakeFlai(t *testing.T, path string, code int, out string) {
	t.Helper()
	writeExecutable(t, path, "#!/bin/sh\necho '"+out+"' >&2\nexit "+strconv.Itoa(code)+"\n")
}

func writeExecutable(t *testing.T, path, text string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(text), 0o755); err != nil {
		t.Fatal(err)
	}
}

// guardHook is a PreToolUse hook of a settings file.
type guardHook struct{ matcher, command string }

// guardHooks reads the PreToolUse hooks of the settings file at path.
func guardHooks(t *testing.T, path string) []guardHook {
	t.Helper()
	data, err := os.ReadFile(path)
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
		t.Fatalf("%s: %v", path, err)
	}
	var hooks []guardHook
	for _, h := range settings.Hooks["PreToolUse"] {
		hooks = append(hooks, guardHook{h.Matcher, h.Hooks[0].Command})
	}
	return hooks
}

// runHook runs command with sh in a story's agent's session in project, with
// tools and then flaiDir on PATH and a Bash call on standard input, and
// returns its exit code and standard error.
func runHook(t *testing.T, tools, flaiDir, project, command string) (int, string) {
	t.Helper()
	sh := exec.Command(filepath.Join(tools, "sh"), "-c", command)
	sh.Env = []string{
		"PATH=" + tools + string(os.PathListSeparator) + flaiDir,
		"HOME=" + t.TempDir(),
		"CLAUDE_PROJECT_DIR=" + project,
		"FLAI_STORY=S-0518",
	}
	sh.Stdin = strings.NewReader(`{"tool_name":"Bash","tool_input":{"command":"ls"}}`)
	var errOut strings.Builder
	sh.Stderr = &errOut
	code := 0
	var exit *exec.ExitError
	if err := sh.Run(); errors.As(err, &exit) {
		code = exit.ExitCode()
	} else if err != nil {
		t.Fatal(err)
	}
	return code, errOut.String()
}

// subAgentHook is a SubagentStart's or SubagentStop's input, as Claude Code
// 2.1.290 gives it, for the sub-agent id of type typ in session s1.
func subAgentHook(event, id, typ string) string {
	return `{"session_id":"s1","transcript_path":"/t.jsonl","cwd":"/tmp/x","prompt_id":"p1","agent_id":"` + id + `","agent_type":"` + typ + `","hook_event_name":"` + event + `","stop_hook_active":false}`
}

// waitHook is the story's agent's own wait_for_events in session s1.
const waitHook = `{"session_id":"s1","hook_event_name":"PreToolUse","tool_name":"mcp__flai__wait_for_events","tool_input":{"timeout_seconds":600}}`

// S-0285: the guard records each sub-agent SubagentStart reports as running
// in its session, in the main checkout's .flai-cache, and removes it on
// SubagentStop, saying nothing.
func TestGuardRecordsASessionsSubAgents(t *testing.T) {
	t.Parallel()
	root := tempProject(t)
	dir := filepath.Join(root, ".flai-cache", "guard")
	for _, c := range []struct {
		in   string
		want []string
	}{
		{subAgentHook("SubagentStart", "ac73f87145abc4315", "general-purpose"), []string{"ac73f87145abc4315 general-purpose"}},
		{subAgentHook("SubagentStart", "b2", "verifier"), []string{"ac73f87145abc4315 general-purpose", "b2 verifier"}},
		{subAgentHook("SubagentStop", "ac73f87145abc4315", "general-purpose"), []string{"b2 verifier"}},
		{subAgentHook("SubagentStop", "b2", "verifier"), nil},
	} {
		out, errOut, code := runStdin(t, root, c.in, "guard")
		if code != 0 || out != "" || errOut != "" {
			t.Errorf("%s: code %d, stdout %q, stderr %q", c.in, code, out, errOut)
		}
		running, err := guard.Running(dir, "s1")
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, s := range running {
			got = append(got, s.ID+" "+s.Type)
		}
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("after %s: running %v, want %v", c.in, got, c.want)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "s1.json")); !os.IsNotExist(err) {
		t.Errorf("a record with no sub-agent running is left: %v", err)
	}
	// a session ID that is not a file name is ignored
	if _, errOut, code := runStdin(t, root, strings.Replace(subAgentHook("SubagentStart", "c3", "x"), `"s1"`, `"../s1"`, 1), "guard"); code != 0 || errOut != "" {
		t.Errorf("unsafe session: code %d, stderr %q", code, errOut)
	}
	// s1's lock file stays once freed (S-0377); nothing else is written
	if entries, _ := os.ReadDir(dir); len(entries) != 1 || entries[0].Name() != "s1.json.lock" {
		t.Errorf("unsafe session recorded: %v", entries)
	}
	// outside a project it warns and fails open
	if _, errOut, code := runStdin(t, t.TempDir(), subAgentHook("SubagentStart", "c3", "x"), "guard"); code != 0 || !strings.Contains(errOut, "sub-agent not recorded") {
		t.Errorf("no project: code %d, stderr %q", code, errOut)
	}
}

// S-0285: in a story's agent's session the guard refuses the agent's own
// wait_for_events while a sub-agent of the session runs and no thread on the
// story or its tasks is open, naming the sub-agent and how to wait instead;
// a wait for the designer, with a thread open, passes.
func TestGuardRefusesTheStorysAgentsWaitOnItsSubAgents(t *testing.T) {
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	t.Setenv("FLAI_AGENT", "agent-S-0001")
	t.Setenv("FLAI_STORY", "S-0001")
	root := tempProject(t)
	for _, args := range [][]string{{"story", "new", "Slice"}, {"story", "new", "Other"}, {"task", "new", "--story", "S-0001", "Piece"}} {
		if _, errOut, code := runIn(t, root, args...); code != 0 {
			t.Fatalf("%v: %s", args, errOut)
		}
	}
	wait := func(what string, code int, err string) {
		t.Helper()
		_, errOut, got := runStdin(t, root, waitHook, "guard")
		if got != code || (err == "" && errOut != "") || !strings.Contains(errOut, err) {
			t.Errorf("%s: code %d, stderr %q", what, got, errOut)
		}
	}
	hook := func(in string) {
		t.Helper()
		if _, errOut, code := runStdin(t, root, in, "guard"); code != 0 {
			t.Fatalf("%s: code %d, stderr %q", in, code, errOut)
		}
	}
	thread := func(args ...string) {
		t.Helper()
		if _, errOut, code := runIn(t, root, append([]string{"thread"}, args...)...); code != 0 {
			t.Fatalf("thread %v: %s", args, errOut)
		}
	}

	wait("no sub-agent started", 0, "")
	hook(subAgentHook("SubagentStart", "ac73f87145abc4315", "general-purpose"))
	wait("a sub-agent running", 2, "the story's agent cannot call wait_for_events while its sub-agents run (general-purpose ac73f87145abc4315) and no thread on S-0001 awaits the designer: wait_for_events reports work items and threads, not sub-agents, so it would run to its timeout. Wait for a sub-agent by launching it with the Agent tool's run_in_background set to false")
	thread("new", "--on", "S-0002", "Elsewhere?", "On another story.")
	wait("a thread open on another story", 2, "general-purpose ac73f87145abc4315")
	thread("new", "--on", "S-0001", "Which first?", "Say which.")
	wait("a thread open on the story", 0, "")
	thread("resolve", "TH-0002")
	wait("the story's thread resolved", 2, "general-purpose ac73f87145abc4315")
	thread("new", "--on", "T-0001", "Which piece?", "Say which.")
	wait("a thread open on the story's task", 0, "")
	thread("resolve", "TH-0003")
	wait("the task's thread resolved", 2, "general-purpose ac73f87145abc4315")

	// a sub-agent's own wait_for_events is refused as before
	_, errOut, code := runStdin(t, root, `{"session_id":"s1","hook_event_name":"PreToolUse","tool_name":"mcp__flai__wait_for_events","tool_input":{},"agent_id":"ac73f87145abc4315","agent_type":"general-purpose"}`, "guard")
	if code != 2 || !strings.Contains(errOut, "a sub-agent (general-purpose) cannot call wait_for_events") {
		t.Errorf("a sub-agent's wait: code %d, stderr %q", code, errOut)
	}
	// the orchestrator and a session outside a story wait as they did
	t.Setenv("FLAI_ROLE", "orchestrate")
	wait("the orchestrator", 0, "")
	t.Setenv("FLAI_ROLE", "")
	t.Setenv("FLAI_STORY", "")
	wait("outside a story's agent's session", 0, "")
	t.Setenv("FLAI_STORY", "S-0001")

	hook(subAgentHook("SubagentStop", "ac73f87145abc4315", "general-purpose"))
	wait("the sub-agent stopped", 0, "")
}

// I-0376, ADR-0315: a foreground sub-agent that ended on an API error fires
// no SubagentStop, so the record kept it and the guard refused the story's
// agent every later wait_for_events. Once the launch's result is in the
// session transcript the hook input names, the guard drops it from the
// record and lets the wait through; a sub-agent whose result is not there,
// one launched in the background, and a transcript it cannot read still hold
// the wait.
func TestGuardLetsTheStorysAgentWaitOnceAForegroundSubAgentEndedOnAnError(t *testing.T) {
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	t.Setenv("FLAI_AGENT", "agent-S-0001")
	t.Setenv("FLAI_STORY", "S-0001")
	root := tempProject(t)
	if _, errOut, code := runIn(t, root, "story", "new", "Slice"); code != 0 {
		t.Fatal(errOut)
	}
	record := filepath.Join(root, ".flai-cache", "guard", "s1.json")
	// the session's transcript and the sub-agents' meta files beside it, as
	// Claude Code 2.1.325 wrote them for S-0738's T-3202 sub-agent
	transcript := filepath.Join(t.TempDir(), "s1.jsonl")
	meta := func(id, launch, shape string) {
		t.Helper()
		dir := filepath.Join(strings.TrimSuffix(transcript, ".jsonl"), "subagents")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		content := `{"agentType":"general-purpose","toolUseId":"` + launch + `","spawnDepth":1,"requestShape":"` + shape + `","finished":true}`
		if err := os.WriteFile(filepath.Join(dir, "agent-"+id+".meta.json"), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	appendLines := func(lines ...string) {
		t.Helper()
		f, err := os.OpenFile(transcript, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = f.Close() }()
		for _, l := range lines {
			if _, err := f.WriteString(l + "\n"); err != nil {
				t.Fatal(err)
			}
		}
	}
	launch := func(id string) string {
		return `{"type":"assistant","message":{"role":"assistant","content":[{"type":"tool_use","id":"` + id + `","name":"Agent","input":{"description":"T-3202","run_in_background":false}}]}}`
	}
	waitIn := func(path string) string {
		return `{"session_id":"s1","transcript_path":"` + path + `","hook_event_name":"PreToolUse","tool_name":"mcp__flai__wait_for_events","tool_input":{"timeout_seconds":600}}`
	}
	wait := func(what, path string, code int, err string) {
		t.Helper()
		_, errOut, got := runStdin(t, root, waitIn(path), "guard")
		if got != code || (err == "" && errOut != "") || !strings.Contains(errOut, err) {
			t.Errorf("%s: code %d, stderr %q", what, got, errOut)
		}
	}
	hook := func(in string) {
		t.Helper()
		if _, errOut, code := runStdin(t, root, in, "guard"); code != 0 {
			t.Fatalf("%s: code %d, stderr %q", in, code, errOut)
		}
	}

	hook(subAgentHook("SubagentStart", "ac8d9be303813c862", "general-purpose"))
	meta("ac8d9be303813c862", "toolu_01Jb", "foreground")
	appendLines(launch("toolu_01Jb"))
	wait("the launch has no result yet", transcript, 2, "general-purpose ac8d9be303813c862")
	// the sub-agent ends on an API error: its result is an error string with
	// no agentId, and no SubagentStop comes
	appendLines(`{"type":"user","message":{"role":"user","content":[{"type":"tool_result","content":"Agent terminated early due to an API error: API Error: Unable to connect to API: SSL certificate hostname mismatch (error type server_error)","is_error":true,"tool_use_id":"toolu_01Jb"}]},"toolUseResult":"Error: Agent terminated early due to an API error"}`)
	wait("the launch's result is in the transcript", transcript, 0, "")
	if _, err := os.Stat(record); !os.IsNotExist(err) {
		t.Errorf("the ended sub-agent's record is left: %v", err)
	}

	// a background launch's notice is no result: the sub-agent still runs
	hook(subAgentHook("SubagentStart", "acf8eff006f041f85", "general-purpose"))
	meta("acf8eff006f041f85", "toolu_02Bg", "background")
	appendLines(launch("toolu_02Bg"), `{"type":"user","message":{"role":"user","content":[{"type":"tool_result","content":[{"type":"text","text":"Async agent launched successfully."}],"tool_use_id":"toolu_02Bg"}]},"toolUseResult":{"isAsync":true,"status":"async_launched","agentId":"acf8eff006f041f85"}}`)
	wait("a background sub-agent running", transcript, 2, "general-purpose acf8eff006f041f85")
	// a transcript the guard cannot read, or none named, prunes nothing
	wait("an unreadable transcript", filepath.Join(t.TempDir(), "gone.jsonl"), 2, "session transcript unreadable")
	if _, errOut, code := runStdin(t, root, waitHook, "guard"); code != 2 || !strings.Contains(errOut, "general-purpose acf8eff006f041f85") {
		t.Errorf("no transcript named: code %d, stderr %q", code, errOut)
	}
	hook(subAgentHook("SubagentStop", "acf8eff006f041f85", "general-purpose"))
	wait("the background sub-agent stopped", transcript, 0, "")
}

// S-0353: flai guard reads the input with the reader --harness names,
// claude-code by default; a harness with no reader passes the call, with a
// warning on standard error naming the readers there are.
func TestGuardReadsTheInputWithTheHarnessesReader(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	const refused = `{"tool_name":"mcp__flai__item_move","tool_input":{"id":"S-1","to":"review"},"agent_type":"verifier","agent_id":"a1"}`
	for _, args := range [][]string{{"guard"}, {"guard", "--harness", "claude-code"}} {
		if _, errOut, code := runStdin(t, dir, refused, args...); code != exitGuardRefused || !strings.Contains(errOut, "a sub-agent (verifier) cannot call item_move") {
			t.Errorf("%v: code %d, stderr %q", args, code, errOut)
		}
	}
	_, errOut, code := runStdin(t, dir, refused, "guard", "--harness", "codex")
	if code != 0 || !strings.Contains(errOut, "no reader for the harness, the call passes") || !strings.Contains(errOut, "codex") || !strings.Contains(errOut, "claude-code") {
		t.Errorf("no reader: code %d, stderr %q", code, errOut)
	}
}

// S-0407: flai guard --harness opencode reads the OpenCode plugin's input: a
// sub-agent's flai write, through flai's MCP tool or the shell, and its
// write in a .claude/ folder are refused with exit 2 and why on standard
// error, as with --harness claude-code; the story's agent's own calls pass
// with exit 0 and nothing written; a patch is refused when any file it writes
// is; and a sub-agent's session is recorded from its creation to its task's
// end.
func TestGuardReadsAnOpenCodePluginsCall(t *testing.T) {
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	t.Setenv("FLAI_STORY", "S-0001")
	root := tempProject(t)
	child := map[string]string{"id": "ses_2", "parentID": "ses_1", "agent": "explorer"}
	own := map[string]string{"id": "ses_1", "agent": "build"}
	call := func(event, tool string, args any, session map[string]string) string {
		in, _ := json.Marshal(map[string]any{"event": event, "tool": tool, "sessionID": session["id"], "callID": "c1", "args": args, "session": session})
		return string(in)
	}
	claude := filepath.Join(root, ".claude", "settings.json")
	for _, c := range []struct {
		in   string
		code int
		err  string
	}{
		{call("tool.execute.before", "flai_item_move", map[string]string{"id": "S-1", "to": "review"}, child), exitGuardRefused, "a sub-agent (explorer) cannot call item_move"},
		{call("tool.execute.before", "bash", map[string]string{"command": "flai move S-1 review"}, child), exitGuardRefused, `a sub-agent (explorer) cannot run "flai move S-1 review"`},
		{call("tool.execute.before", "write", map[string]string{"filePath": claude, "content": "{}"}, child), exitGuardRefused, "a sub-agent (explorer) cannot use write on " + claude},
		{call("tool.execute.before", "apply_patch", map[string]string{"patchText": "*** Begin Patch\n*** Update File: flai/a.go\n*** Add File: .claude/agents/x.md\n*** End Patch"}, child), exitGuardRefused, "cannot use apply_patch on .claude/agents/x.md"},
		{call("tool.execute.before", "bash", map[string]string{"command": "make test"}, child), 0, ""},
		{call("tool.execute.before", "flai_item_move", map[string]string{"id": "S-1", "to": "review"}, own), 0, ""},
		{call("", "bash", map[string]string{"command": "flai move S-1 review"}, own), 0, ""},
		{call("tool.execute.before", "write", map[string]string{"filePath": filepath.Join(root, "flai", "a.go")}, child), 0, ""},
	} {
		_, errOut, code := runStdin(t, root, c.in, "guard", "--harness", "opencode")
		if code != c.code || (c.err == "" && errOut != "") || !strings.Contains(errOut, c.err) {
			t.Errorf("%s: code %d, stderr %q", c.in, code, errOut)
		}
	}
	dir := filepath.Join(root, ".flai-cache", "guard")
	running := func() []string {
		t.Helper()
		subs, err := guard.Running(dir, "ses_1")
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, s := range subs {
			got = append(got, s.ID+" "+s.Type)
		}
		return got
	}
	for _, c := range []struct {
		in   string
		want []string
	}{
		{call("session.created", "", nil, child), []string{"ses_2 explorer"}},
		{call("tool.execute.after", "task", nil, child), nil},
	} {
		if out, errOut, code := runStdin(t, root, c.in, "guard", "--harness", "opencode"); code != 0 || out != "" || errOut != "" {
			t.Errorf("%s: code %d, stdout %q, stderr %q", c.in, code, out, errOut)
		}
		if got := running(); !reflect.DeepEqual(got, c.want) {
			t.Errorf("after %s: running %v, want %v", c.in, got, c.want)
		}
	}
}

// I-0358: the guard reads flai's command and subcommand from a line whose
// flags come before the command as cobra's Find does on flai's own command
// tree, with the flags that take no value that tree defines.
func TestGuardReadsFlaisCommandAsCobraFindsIt(t *testing.T) {
	t.Parallel()
	root := newRootCmd(io.Discard, io.Discard)
	nv := noValueFlags(root)
	for _, line := range []string{
		"--wait 5m kluster deploy S-0001",
		"--by alex thread reply TH-0001",
		"--reason x move S-0001 cancelled",
		"--config c.json --json kluster deploy S-0001",
		"-y kluster deploy S-0001",
		"--wait=5m checks run S-0001",
		"kluster --json deploy S-0001",
		"-v --config=c.json thread list",
		"--job j kluster teardown S-0001",
	} {
		words := strings.Fields(line)
		found, _, err := root.Find(words)
		if err != nil {
			t.Fatalf("%s: cobra's Find: %v", line, err)
		}
		var path []string
		for c := found; c != root; c = c.Parent() {
			path = append([]string{c.Name()}, path...)
		}
		if len(path) == 0 {
			t.Fatalf("%s: cobra's Find found no command below flai", line)
		}
		cmd, sub := guard.FlaiCommand(words, nv)
		if cmd != path[0] {
			t.Errorf("%s: command %q, cobra finds %q", line, cmd, path[0])
		}
		if len(path) > 1 && sub != path[1] {
			t.Errorf("%s: subcommand %q, cobra finds %q", line, sub, path[1])
		}
	}
}

// I-0358: the guard flai guard builds holds the flags of flai's command tree
// that take no value, its root's --json among them.
func TestTheGuardFlaiGuardBuildsHoldsTheTreesNoValueFlags(t *testing.T) {
	t.Parallel()
	g := guardFor(newRootCmd(io.Discard, io.Discard))
	if g.NoValue == nil || !slices.Contains(g.NoValue[""], "--json") {
		t.Errorf("NoValue %v, want root's --json in it", g.NoValue)
	}
	if !slices.Contains(g.Commands, "kluster") {
		t.Errorf("Commands %v, want kluster in it", g.Commands)
	}
}

// noValueFlags takes each command's own and inherited flags whose NoOptDefVal
// is set, with their shorthands and the help flag, and no flag that takes a
// value.
func TestNoValueFlagsWalksTheCommandTree(t *testing.T) {
	t.Parallel()
	root := &cobra.Command{Use: "flai"}
	root.PersistentFlags().BoolP("yes", "y", false, "")
	root.PersistentFlags().String("config", "", "")
	child := &cobra.Command{Use: "kluster"}
	child.PersistentFlags().Bool("all", false, "")
	child.Flags().CountP("verbose", "v", "")
	child.Flags().String("by", "", "")
	grandchild := &cobra.Command{Use: "deploy", Run: func(*cobra.Command, []string) {}}
	grandchild.Flags().Bool("wait", false, "")
	child.AddCommand(grandchild)
	root.AddCommand(child)
	want := guard.NoValue{
		"":        {"--help", "--yes", "-h", "-y"},
		"kluster": {"--all", "--help", "--verbose", "--yes", "-h", "-v", "-y"},
	}
	if got := noValueFlags(root); !reflect.DeepEqual(got, want) {
		t.Errorf("noValueFlags %v, want %v", got, want)
	}
}
