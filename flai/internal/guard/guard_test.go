package guard

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/workflow"
)

// g knows flai's commands as the cmd package gives them.
var g = Guard{Commands: []string{"accept", "adr", "archive", "block", "board", "check", "cod", "components", "criteria", "doc", "edit", "epic", "forecast", "guard", "help", "issue", "message", "move", "order", "prime", "promote", "push", "release", "show", "stats", "story", "stream", "task", "test", "thread", "touches", "unblock", "verify", "version"}}

func bash(agent, cmd string) Event {
	e := Event{ToolName: "Bash", AgentType: agent}
	if agent != "" {
		e.AgentID = "a1b2"
	}
	e.ToolInput.Command = cmd
	return e
}

// The story's agent's own calls pass, but those that name an author or a
// session other than its own (S-0369, ADR-0143, authors_test.go), its wait on
// its sub-agents (S-0285), and a change of the shared paths (ADR-0096).
func TestTheStorysAgentIsRefusedOnlyAnotherName(t *testing.T) {
	main := Event{ToolName: "mcp__flai__item_move", AgentType: "planner"} // a session started with --agent has a type, not an ID
	for _, gr := range []Guard{g, storysAgent} {
		for _, e := range []Event{main, bash("", "flai move S-0001 review && git commit -m x"), bash("", "flai move S-0001 review --by agent-S-0001")} {
			if why := gr.Check(e); why != "" {
				t.Errorf("%+v refused: %s", e, why)
			}
		}
	}
	if why := storysAgent.Check(bash("", "flai move S-0001 review --by alex")); !strings.Contains(why, "ADR-0143") {
		t.Errorf("another name: %q", why)
	}
}

func TestASubAgentReadsFlaiOverMCP(t *testing.T) {
	for _, tool := range MCPReads {
		if why := g.Check(Event{ToolName: MCPPrefix + tool, AgentID: "a1", AgentType: "explorer"}); why != "" {
			t.Errorf("%s refused: %s", tool, why)
		}
	}
	for _, tool := range []string{"item_move", "item_edit", "item_new", "inbox", "wait_for_work", "wait_for_events", "thread_open", "thread_reply", "thread_resolve", "activity_log"} {
		why := g.Check(Event{ToolName: MCPPrefix + tool, AgentID: "a1", AgentType: "verifier"})
		if !strings.Contains(why, "a sub-agent (verifier) cannot call "+tool) || !strings.Contains(why, "final message") {
			t.Errorf("%s: %q", tool, why)
		}
	}
	if why := g.Check(Event{ToolName: MCPPrefix + "item_move", AgentID: "a1"}); !strings.Contains(why, "a sub-agent (unnamed)") {
		t.Errorf("no agent type: %q", why)
	}
	if why := g.Check(Event{ToolName: "Read", AgentID: "a1", AgentType: "explorer"}); why != "" {
		t.Errorf("Read refused: %s", why)
	}
}

// I-0093, S-0299: a task sub-agent's Write and Edit under .claude/ went to
// permission_prompt, which held them, and the layer, on a thread the absent
// owner never answered. While auto-approve is off the guard refuses them at
// once, naming the file and the final-message route; the story's agent's own
// writes, and a sub-agent's outside a .claude/ folder, pass as before.
func TestASubAgentWritesNoFileUnderClaudeWhileAutoApproveIsOff(t *testing.T) {
	wt := "/home/op/proj/.flai-cache/worktrees/S-0223"
	sub := func(tool, file string) Event {
		e := fileEdit(tool, file)
		e.AgentID, e.AgentType = "a1", "general-purpose"
		return e
	}
	claude := []Event{
		sub("Write", wt+"/template/root/.claude/agents/analyzer.md"),
		sub("Edit", wt+"/.claude/settings.json"),
		sub("MultiEdit", ".claude/hooks/x.sh"),
		sub("NotebookEdit", wt+"/.claude/n.ipynb"),
		// every other path Claude Code protects, too (ADR-0106)
		sub("Write", wt+"/.mcp.json"),
		sub("Edit", wt+"/template/root/.mcp.json"),
		sub("Write", wt+"/.vscode/settings.json"),
	}
	for _, e := range claude {
		file := cmp.Or(e.ToolInput.FilePath, e.ToolInput.NotebookPath)
		why := g.Check(e)
		for _, want := range []string{"a sub-agent (general-purpose) cannot use " + e.ToolName + " on " + file, "operator's approval on a thread", "whole new content in your final message"} {
			if !strings.Contains(why, want) {
				t.Errorf("%s %s: %q lacks %q", e.ToolName, file, why, want)
			}
		}
		if why := (Guard{Commands: g.Commands, AutoApprove: true}).Check(e); why != "" {
			t.Errorf("auto-approve on, %s %s refused: %s", e.ToolName, file, why)
		}
	}
	own := fileEdit("Write", wt+"/.claude/settings.json")
	for _, gr := range []Guard{g, {Commands: g.Commands, Story: "S-0223", Served: true}} {
		if why := gr.Check(own); why != "" {
			t.Errorf("the story's agent's own write refused: %s", why)
		}
	}
	// permission_prompt refuses a path in .git at once, so it holds nothing
	for _, file := range []string{wt + "/flai/cmd/guard.go", wt + "/foo.claude/x.md", wt + "/docs/.claude.md", wt + "/.claude", wt + "/my.mcp.json", wt + "/.git/config"} {
		if why := g.Check(sub("Write", file)); why != "" {
			t.Errorf("%s refused: %s", file, why)
		}
	}
}

func TestASubAgentRunsChecksButNotWrites(t *testing.T) {
	allowed := []string{
		"make test",
		"make flai-test",
		"cd flai && go test -race -short ./... 2>&1 | tail -60",
		"ls flai internal",
		"scripts/flai.sh check --strict",
		"flai board --json",
		"flai --config /tmp/c.json show S-0001",
		"flai doc search 'sub-agents'",
		"flai thread show TH-0042",
		"flai stream diff S-0175",
		"flai stream --help",
		"flai test flai/internal/manifest --json",
		"scripts/flai.sh test --all",
		"git -C /w diff main...HEAD --stat",
		"git log --oneline -5 && git status --short",
		"git",
		"grep -rn 'git commit' .",
		"echo 'flai move S-1 review'",
		"FOO=1 go vet ./...",
		"bash -c 'go test ./...'",
	}
	for _, c := range allowed {
		if why := g.Check(bash("verifier", c)); why != "" {
			t.Errorf("%q refused: %s", c, why)
		}
	}
	refused := []string{
		"flai move S-0175 review",
		"cd /w && scripts/flai.sh block S-1 --reason x",
		"flai board limit in-progress 3",
		"flai thread new --on S-1 'q'",
		"flai --config c.json accept S-1",
		"FLAI_AGENT=x env flai stream log S-1 hi",
		"echo $(flai issue bump I-1)",
		"git commit -am wip",
		"git -C /w stash push -u",
		"true; git checkout main",
		"bash -c 'git reset --hard'",
		"sh -c \"flai move S-1 done\"",
		// found by the verifier before review
		"HOME=/tmp flai move S-1 done",
		"GIT_DIR=/w/.git git commit -m x",
		"env -i git commit -m x",
		"sudo -u me git commit -m x",
		"timeout 30 git commit",
		"git ls-files | xargs git rm",
		`find . -exec git checkout {} ;`,
		"bash -lc 'git commit -m x'",
		"sh -ec 'flai move S-1 done'",
		"eval git push",
	}
	for _, c := range refused {
		why := g.Check(bash("verifier", c))
		if !strings.Contains(why, "a sub-agent (verifier) cannot run") || !strings.Contains(why, "ADR-0060") {
			t.Errorf("%q: %q", c, why)
		}
	}
}

// S-0331, ADR-0121, ADR-0134: a sub-agent reads its story's conversations
// with other stories and writes to none, nor escalates one to the operator
// or shares paths in one, as it reads threads and writes to none; the
// story's agent does both. The planner, the orchestrator, and the analyzer
// have no story, so the guard keeps the MCP tools out of their allowlists;
// the commands that list and show conversations are reads, as flai thread
// list and show are.
func TestASubAgentReadsMessagesButSendsNone(t *testing.T) {
	sub := func(tool string) Event {
		return Event{ToolName: MCPPrefix + tool, AgentID: "a1", AgentType: "general-purpose"}
	}
	sends := []string{
		"flai message send S-0330 'I am changing flai/cmd/root.go' --from S-0331",
		"scripts/flai.sh message reply MS-0004 'Yes, it is yours'",
		"bin/flai --config c.json message reply MS-0004 'Yes'",
		"flai message escalate MS-0004 'We both need root.go this week' --from S-0331",
		"scripts/flai.sh message escalate ms-4 'Who writes the row' --json",
		"flai message share MS-0004 --paths flai/cmd/root.go 'I change the flags; you add a command' --from S-0331",
		"scripts/flai.sh message share ms-4 --paths docs,design 'Apart' --json",
	}
	reads := []string{
		"flai message list --story S-0331 --json",
		"scripts/flai.sh message show MS-0004",
		"bin/flai message list --all",
	}
	for _, tool := range []string{"message_send", "message_reply", "message_escalate", "message_share"} {
		why := g.Check(sub(tool))
		if !strings.Contains(why, "a sub-agent (general-purpose) cannot call "+tool) || !strings.Contains(why, "conversations with other stories") || !strings.Contains(why, "final message") {
			t.Errorf("a sub-agent's %s: %q", tool, why)
		}
	}
	for _, c := range sends {
		why := g.Check(bash("general-purpose", c))
		if !strings.Contains(why, "a sub-agent (general-purpose) cannot run") || !strings.Contains(why, "conversations between stories") || !strings.Contains(why, "ADR-0060") {
			t.Errorf("a sub-agent's %q: %q", c, why)
		}
	}
	if why := g.Check(sub("message_get")); why != "" {
		t.Errorf("a sub-agent's message_get refused: %s", why)
	}
	for _, c := range reads {
		if why := g.Check(bash("general-purpose", c)); why != "" {
			t.Errorf("a sub-agent's %q refused: %s", c, why)
		}
	}
	own := []Event{itemOf("message_send", "", ""), itemOf("message_reply", "", ""), itemOf("message_escalate", "", ""), itemOf("message_share", "", ""), itemOf("message_get", "", "")}
	for _, c := range append(append([]string{}, sends...), reads...) {
		own = append(own, bash("", c))
	}
	for _, gr := range []Guard{g, {Commands: g.Commands, Story: "S-0331", Served: true}} {
		for _, e := range own {
			if why := gr.Check(e); why != "" {
				t.Errorf("the story's agent's %s %q refused: %s", e.ToolName, e.ToolInput.Command, why)
			}
		}
	}
	roles := map[string]Guard{"planner": planGuard, "orchestrator": orchestrator(allOn), "analyzer": analyzerIn(t.TempDir())}
	for who, gr := range roles {
		for _, tool := range []string{"message_send", "message_reply", "message_escalate", "message_share", "message_get"} {
			if why := gr.Check(itemOf(tool, "", "")); !strings.Contains(why, "cannot call "+tool) {
				t.Errorf("the %s's %s: %q", who, tool, why)
			}
		}
		for _, c := range reads {
			if why := gr.Check(bash("", c)); why != "" {
				t.Errorf("the %s's %q refused: %s", who, c, why)
			}
		}
		if why := gr.Check(bash("", sends[0])); why == "" {
			t.Errorf("the %s's %q let through", who, sends[0])
		}
	}
}

// I-0062, S-0287, ADR-0127: a sub-agent writes an ADR with flai adr new,
// topics, and accept, or adr_new, in any form flai's commands are found in,
// and is refused the commit, in any form, which is the story's agent's. The
// story's agent runs them all; the planner, the orchestrator, and the
// analyzer are refused flai adr new and adr_new as before.
func TestASubAgentWritesAnADRButDoesNotCommitIt(t *testing.T) {
	sub := func(commit any) Event {
		e := Event{ToolName: MCPPrefix + ADRNew, AgentID: "a1", AgentType: "general-purpose"}
		in := map[string]any{"decision": "x"}
		if commit != nil {
			in["commit"] = commit
		}
		data, _ := json.Marshal(in)
		if err := json.Unmarshal(data, &e.ToolInput); err != nil {
			t.Fatal(err)
		}
		return e
	}
	writes := []string{`flai adr new "x"`, `flai adr new --print-body "x"`, "flai adr topics 7 cli", "flai adr accept 7"}
	var allowed, commits []string
	for _, c := range writes {
		allowed = append(allowed, c, strings.Replace(c, "flai", "scripts/flai.sh", 1), "bash -c '"+c+"'")
		for _, f := range []string{"--commit", "--commit=true", "--autocommit", "--autocommit=false"} {
			commits = append(commits, c+" "+f)
		}
	}
	allowed = append(allowed,
		"flai --config c.json adr new 'x' --body-stdin --refines 60 --supersedes ADR-0007 --status accepted --trailer 'Co-Authored-By: a <b>' < d.md",
		"cd /w && scripts/flai.sh adr topics ADR-0127 cli,template && scripts/flai.sh adr accept 127 && git status",
	)
	commits = append(commits, "scripts/flai.sh adr new --commit --body-stdin 'x' < d.md", "bash -c 'flai adr topics 7 cli --autocommit'")
	for _, c := range allowed {
		if why := g.Check(bash("general-purpose", c)); why != "" {
			t.Errorf("a sub-agent's %q refused: %s", c, why)
		}
	}
	for _, c := range commits {
		why := g.Check(bash("general-purpose", c))
		for _, want := range []string{"a sub-agent (general-purpose) cannot run", "the commit is the story's agent's", "widens the story's touches", "leave the files uncommitted for the story's agent to review and commit", "(ADR-0060, ADR-0127)", "final message"} {
			if !strings.Contains(why, want) {
				t.Errorf("a sub-agent's %q: %q lacks %q", c, why, want)
			}
		}
	}
	for _, c := range []string{"flai adr", "flai adr supersede 7", "flai adr list"} {
		if why := g.Check(bash("general-purpose", c)); !strings.Contains(why, "a sub-agent (general-purpose) cannot run") || !strings.Contains(why, "(ADR-0060)") {
			t.Errorf("a sub-agent's %q: %q", c, why)
		}
	}
	for _, commit := range []any{nil, false} {
		if why := g.Check(sub(commit)); why != "" {
			t.Errorf("a sub-agent's adr_new, commit %v, refused: %s", commit, why)
		}
	}
	why := g.Check(sub(true))
	for _, want := range []string{"a sub-agent (general-purpose) cannot call adr_new with commit true", "the commit is the story's agent's", "call it without commit", "(ADR-0060, ADR-0127)", "final message"} {
		if !strings.Contains(why, want) {
			t.Errorf("a sub-agent's adr_new, commit true: %q lacks %q", why, want)
		}
	}

	own := []Event{itemOf(ADRNew, "", "")}
	own[0].ToolInput.Commit = true
	for _, c := range append(append([]string{}, allowed...), commits...) {
		own = append(own, bash("", c))
	}
	for _, gr := range []Guard{g, {Commands: g.Commands, Story: "S-0287", Served: true}} {
		for _, e := range own {
			if why := gr.Check(e); why != "" {
				t.Errorf("the story's agent's %s %q refused: %s", e.ToolName, e.ToolInput.Command, why)
			}
		}
	}
	roles := map[string]Guard{"planner": planGuard, "orchestrator": orchestrator(allOn), "analyzer": analyzerIn(t.TempDir())}
	for who, gr := range roles {
		if why := gr.Check(itemOf(ADRNew, "", "")); !strings.Contains(why, "cannot call "+ADRNew) {
			t.Errorf("the %s's %s: %q", who, ADRNew, why)
		}
		for _, c := range writes {
			if why := gr.Check(bash("", c)); !strings.Contains(why, "cannot run") {
				t.Errorf("the %s's %q: %q", who, c, why)
			}
		}
	}
}

// S-0282: a sub-agent reads a story's criteria and does not tick them; the
// story's agent ticks one once it has verified it, and neither the planner
// nor the orchestrator ticks any.
func TestOnlyTheStorysAgentTicksCriteria(t *testing.T) {
	if why := g.Check(bash("verifier", "flai criteria list S-0001 --json")); why != "" {
		t.Errorf("a sub-agent lists criteria: %s", why)
	}
	for _, c := range []string{"flai criteria tick S-0001 1", "flai criteria untick S-0001 1,2"} {
		if why := g.Check(bash("verifier", c)); !strings.Contains(why, "a sub-agent (verifier) cannot run") {
			t.Errorf("a sub-agent %q: %q", c, why)
		}
		if why := g.Check(bash("", c)); why != "" {
			t.Errorf("the story's agent %q: %s", c, why)
		}
		if why := planGuard.Check(bash("", c)); !strings.Contains(why, "the planner cannot") {
			t.Errorf("the planner %q: %q", c, why)
		}
		if r := orchestrator(allOn).Decide(bash("", c)); !strings.Contains(r.Why, "the orchestrator never does it, whatever its permissions") || r.Needs != "" {
			t.Errorf("the orchestrator %q: %+v", c, r)
		}
	}
	if why := planGuard.Check(bash("", "flai criteria list S-0001")); why != "" {
		t.Errorf("the planner lists criteria: %s", why)
	}
	if r := orchestrator(allOn).Decide(bash("", "flai criteria list S-0001")); r.Why != "" {
		t.Errorf("the orchestrator lists criteria: %+v", r)
	}
}

// S-0189: a verifier runs a cheaper model than the story's agent, so the
// corrections it finds are the story's agent's to make. Whatever sub-agent
// it is, the guard refuses it the commands that would make or record one.
func TestASubAgentCannotMakeTheCorrectionsItFinds(t *testing.T) {
	for _, who := range []string{"verifier", "explorer", "general-purpose"} {
		for _, c := range []string{"git add -A", "git apply fix.patch", "git restore flai/x.go", "git checkout -- flai/x.go", "git commit -m fix", "flai move T-1 done"} {
			if why := g.Check(bash(who, c)); !strings.Contains(why, "a sub-agent ("+who+") cannot run") {
				t.Errorf("%s %q: %q", who, c, why)
			}
		}
		e := Event{ToolName: MCPPrefix + "item_edit", AgentID: "a1", AgentType: who}
		if why := g.Check(e); !strings.Contains(why, "cannot call item_edit") {
			t.Errorf("%s item_edit: %q", who, why)
		}
	}
}

// planGuard is a guard in a planner session (S-0208).
var planGuard = Guard{Commands: g.Commands, Role: RolePlan}

func mcp(tool, to string) Event {
	e := Event{ToolName: MCPPrefix + tool}
	e.ToolInput.ID, e.ToolInput.To = "S-0001", to
	return e
}

// S-0208: the planner writes work items and threads through flai and moves
// an item to backlog, and nothing further.
func TestThePlannerPlansThroughFlai(t *testing.T) {
	allowed := []Event{mcp("item_move", "backlog"), {ToolName: "Read"}, {ToolName: "Grep"}, {ToolName: "Agent"}}
	for _, tool := range append(append([]string{}, MCPReads...), MCPPlans...) {
		allowed = append(allowed, mcp(tool, ""))
	}
	for _, c := range []string{
		"flai story new --epic E-0001 --draft 'Title'",
		"scripts/flai.sh epic new 'Outcome'",
		"flai edit S-0001 --touches flai/cmd --forecast-duration 4h",
		"flai touches S-0001 flai/internal/guard",
		"flai thread new --on E-0001 'Plan' 'text' && flai thread reply TH-0001 'more'",
		"flai move S-0001 backlog",
		"flai --config c.json move --reason 'back' S-0001 backlog --yes",
		"flai issue new 'friction' && flai issue bump I-0001",
		"flai board --json; flai show S-0001; flai stats",
		"flai move --help",
		"git log --oneline -5 && git diff main",
		"ls design/system",
	} {
		allowed = append(allowed, bash("", c))
	}
	for _, e := range allowed {
		if why := planGuard.Check(e); why != "" {
			t.Errorf("%s %q refused: %s", e.ToolName, e.ToolInput.Command, why)
		}
	}
}

// S-0217: the orchestrator's operations are reads in the form that reads: a
// sub-agent and the planner call their tools and run order --by, promote
// --candidates, and release --evaluate, and neither applies an order,
// places a story, or releases.
func TestTheOrchestrationReadsPassAndTheirWritesDoNot(t *testing.T) {
	reads := []string{
		"flai order --by wsjf",
		"flai order --by=cod --json",
		"flai --json order --by throughput",
		"scripts/flai.sh promote --candidates --limit 3",
		"flai promote --candidates=true --json",
		"flai release --evaluate",
		"flai --config c.json release --evaluate --json",
	}
	writes := []string{
		"flai order --by cod --apply",
		"flai order --apply --by fifo",
		"flai order --by=wsjf --apply=true",
		// --apply refuses whatever its value
		"flai order --by fifo --apply=false",
		"flai order S-0001 --top",
		"flai order S-0001 --by=",
		"flai promote",
		"flai promote --candidates=false",
		"flai release",
		"flai release --pending",
		"flai release S-0001 --apply",
		"flai release --evaluate=false --pending",
		"flai release --evaluate; flai release --pending",
	}
	for _, tool := range []string{"order_by_policy", "promote_candidates", "release_evaluate"} {
		if why := g.Check(Event{ToolName: MCPPrefix + tool, AgentID: "a1", AgentType: "explorer"}); why != "" {
			t.Errorf("sub-agent %s refused: %s", tool, why)
		}
		if why := planGuard.Check(mcp(tool, "")); why != "" {
			t.Errorf("planner %s refused: %s", tool, why)
		}
	}
	for _, c := range reads {
		if why := g.Check(bash("verifier", c)); why != "" {
			t.Errorf("sub-agent %q refused: %s", c, why)
		}
		if why := planGuard.Check(bash("", c)); why != "" {
			t.Errorf("planner %q refused: %s", c, why)
		}
	}
	for _, c := range writes {
		if why := g.Check(bash("verifier", c)); !strings.Contains(why, "a sub-agent (verifier) cannot run") {
			t.Errorf("sub-agent %q: %q", c, why)
		}
		if why := planGuard.Check(bash("", c)); !strings.Contains(why, "the planner cannot run") {
			t.Errorf("planner %q: %q", c, why)
		}
	}
}

// S-0270: a sub-agent reads a story's last verification and runs flai verify
// when asked, which stores only flai's cache, but never records the notes as
// issues; the MCP tool verify records none.
func TestASubAgentRunsFlaiVerifyButRecordsNoIssues(t *testing.T) {
	for _, c := range []string{
		"flai verify S-0001 --last",
		"flai verify S-0001 --last --json",
		"scripts/flai.sh verify S-0001",
		"flai --json verify S-0001 --max 3",
	} {
		if why := g.Check(bash("verifier", c)); why != "" {
			t.Errorf("sub-agent %q refused: %s", c, why)
		}
	}
	for _, c := range []string{
		"flai verify S-0001 --record-issues",
		"flai verify S-0001 --record-issues=false",
		"flai verify S-0001 --last; flai verify S-0001 --record-issues",
		"flai verify S-0001 --job",
		"flai verify S-0001 --job -m x",
		"flai verify S-0001 --job=true",
		"flai verify S-0001 --last; flai verify S-0001 --job",
	} {
		if why := g.Check(bash("verifier", c)); !strings.Contains(why, "a sub-agent (verifier) cannot run") {
			t.Errorf("sub-agent %q: %q", c, why)
		}
	}
}

// I-0240, S-0556: the MCP tool verify asks flai serve for a close-out job that
// commits in the story's worktree, so no sub-agent calls it, and no strategic
// agent but the orchestrator, with a role file held or with none, nor asks for
// the job with flai verify --job. The story's agent's own call passes.
func TestOnlyTheStorysAgentAndTheOrchestratorAskForTheCloseOutJob(t *testing.T) {
	if slices.Contains(MCPReads, "verify") {
		t.Errorf("MCPReads holds verify: %v", MCPReads)
	}
	for _, who := range []string{"verifier", "explorer", "general-purpose"} {
		e := Event{ToolName: MCPPrefix + "verify", AgentID: "a1", AgentType: who}
		if why := g.Check(e); !strings.Contains(why, "a sub-agent ("+who+") cannot call verify") {
			t.Errorf("%s verify: %q", who, why)
		}
	}
	held := func(gd Guard, role string) Guard {
		gd.RoleFile = builtInFile(t, role)
		return gd
	}
	analyzer := analyzerIn(t.TempDir())
	for name, gd := range map[string]Guard{
		"planner":                planGuard,
		"planner with its file":  held(planGuard, "planner"),
		"analyzer":               analyzer,
		"analyzer with its file": held(analyzer, "analyzer"),
		"curator":                itsCurator,
		"curator with its file":  held(itsCurator, "curator"),
	} {
		if why := gd.Check(itemOf("verify", "S-0001", "")); !strings.Contains(why, "cannot call verify") {
			t.Errorf("%s verify: %q", name, why)
		}
		if why := gd.Check(bash("", "flai verify S-0001 --job -m x")); !strings.Contains(why, "cannot run") {
			t.Errorf("%s flai verify --job: %q", name, why)
		}
		if why := gd.Check(bash("", "flai verify S-0001 --last")); why != "" {
			t.Errorf("%s flai verify --last refused: %s", name, why)
		}
	}
	if why := g.Check(itemOf("verify", "S-0001", "")); why != "" {
		t.Errorf("the session's own verify refused: %s", why)
	}
	own := g
	own.Story = "S-0001"
	if why := own.Check(itemOf("verify", "S-0001", "")); why != "" {
		t.Errorf("the story's agent's verify refused: %s", why)
	}
	if why := own.Check(bash("", "flai verify S-0001 --job -m x")); why != "" {
		t.Errorf("the story's agent's flai verify --job refused: %s", why)
	}
}

// I-0165, I-0156, S-0477, ADR-0186: flai components list, and flai
// components alone, which prints its help, are reads for every agent the
// guard holds to reads; a story's task sub-agent serves the component
// library, through bin/flai and scripts/flai.sh alike, but a read-only
// sub-agent does not, since serving writes under .flai-cache and may install
// dependencies (ADR-0141); and no sub-agent writes the manifest's components
// key. Main's guard, with no components entry in cliReads, refused all of it.
func TestASubAgentListsComponentsAndATaskSubAgentServesThem(t *testing.T) {
	gr := Guard{Commands: g.Commands, ReadOnly: func(agentType string) bool { return agentType == "verifier" || agentType == "explorer" }}
	lists := []string{"flai components list", "scripts/flai.sh components list --json", "bin/flai components list --project flaiover", "flai components"}
	serves := []string{"bin/flai components serve --story S-0449", "flai components serve --project flaiover", "scripts/flai.sh components serve --project flaiover --json"}
	for _, gd := range []Guard{g, gr} {
		for _, c := range append(append([]string{}, lists...), serves...) {
			if why := gd.Check(bash("general-purpose", c)); why != "" {
				t.Errorf("task sub-agent %q refused: %s", c, why)
			}
		}
	}
	for _, who := range []string{"verifier", "explorer"} {
		for _, c := range lists {
			if why := gr.Check(bash(who, c)); why != "" {
				t.Errorf("read-only %s, %q refused: %s", who, c, why)
			}
		}
		for _, c := range serves {
			why := gr.Check(bash(who, c))
			if !strings.Contains(why, fmt.Sprintf("a sub-agent (%s) cannot run %q", who, c)) || !strings.Contains(why, "ADR-0141, ADR-0186") || !strings.Contains(why, "ask the story's agent, or a task sub-agent, to run it") {
				t.Errorf("read-only %s, %q: %q", who, c, why)
			}
		}
	}
	for _, gd := range []Guard{g, gr} {
		for _, who := range []string{"general-purpose", "verifier", "explorer"} {
			c := "flai components config flaiover --setup x"
			if why := gd.Check(bash(who, c)); !strings.Contains(why, fmt.Sprintf("a sub-agent (%s) cannot run %q", who, c)) || !strings.Contains(why, "rewrites system-flow.yaml") {
				t.Errorf("%s, %q: %q", who, c, why)
			}
		}
	}
}

// S-0477, ADR-0186: the planner's, the orchestrator's, and the analyzer's own
// calls list the component library, but do not serve it.
func TestTheStrategicAgentsListComponentsButDoNotServeThem(t *testing.T) {
	for _, s := range []struct {
		name string
		gd   Guard
	}{
		{"planner", planGuard},
		{"orchestrator", orchestrator(allOn)},
		{"analyzer", Guard{Commands: g.Commands, Role: RoleAnalyze}},
	} {
		for _, c := range []string{"flai components list", "scripts/flai.sh components list --json", "flai components"} {
			if why := s.gd.Check(bash("", c)); why != "" {
				t.Errorf("the %s, %q refused: %s", s.name, c, why)
			}
		}
		for _, c := range []string{"flai components serve --project flaiover", "bin/flai components serve --story S-0449", "flai components config flaiover --setup x"} {
			if why := s.gd.Check(bash("", c)); !strings.Contains(why, fmt.Sprintf("the %s cannot run %q", s.name, c)) {
				t.Errorf("the %s, %q: %q", s.name, c, why)
			}
		}
	}
}

func TestThePlannerNeverMovesAnItemPastBacklog(t *testing.T) {
	for _, to := range []string{"ready", "in-progress", "review", "done", "cancelled", ""} {
		why := planGuard.Check(mcp("item_move", to))
		if !strings.Contains(why, "the planner cannot move S-0001 to "+to+":") || !strings.Contains(why, "thread_open") {
			t.Errorf("item_move to %q: %q", to, why)
		}
	}
	for _, c := range []string{"flai move S-0001 ready", "flai move S-0001 ready --reason backlog", "flai move S-0001", "flai move --by backlog S-0001 in-progress"} {
		if why := planGuard.Check(bash("", c)); !strings.Contains(why, "moves an item to backlog and no further") {
			t.Errorf("%q: %q", c, why)
		}
	}
}

func TestThePlannerNeitherAcceptsNorPublishesNorEditsCode(t *testing.T) {
	for _, tool := range []string{"thread_resolve", "wait_for_work", "agent_start", "agent_restart", "issue_story"} {
		if why := planGuard.Check(mcp(tool, "")); !strings.Contains(why, "the planner cannot call "+tool+": it plans through flai") {
			t.Errorf("%s: %q", tool, why)
		}
	}
	for _, tool := range fileWrites {
		if why := planGuard.Check(Event{ToolName: tool}); !strings.Contains(why, "the planner cannot use "+tool+":") || !strings.Contains(why, "strategic-agents.md") {
			t.Errorf("%s: %q", tool, why)
		}
	}
	for _, c := range []string{
		"flai accept S-0001",
		"flai release --pending",
		"flai push --pending",
		"flai archive S-0001",
		"flai stream sync S-0001",
		"flai stream open S-0001",
		"flai block S-0001 --reason x",
		"flai thread resolve TH-0001",
		"flai edit S-0001 --no-draft",
		"git commit -m plan",
		"git push",
		"bash -c 'git checkout -b plan'",
	} {
		why := planGuard.Check(bash("", c))
		if !strings.HasPrefix(why, "the planner cannot run ") || !strings.Contains(why, "Ask the operator with thread_open on the item") {
			t.Errorf("%q: %q", c, why)
		}
	}
}

// itemNew is the planner's item_new of an item of a type, a draft or not.
func itemNew(typ string, draft bool) Event {
	e := Event{ToolName: MCPPrefix + "item_new"}
	e.ToolInput.Type, e.ToolInput.Draft = typ, draft
	return e
}

// S-0209: the stories the planner writes are drafts for the operator to
// finalize; a task or an epic it creates as before.
func TestThePlannerCreatesAStoryOnlyAsADraft(t *testing.T) {
	for _, e := range []Event{itemNew("story", true), itemNew("task", false), itemNew("epic", false)} {
		if why := planGuard.Check(e); why != "" {
			t.Errorf("item_new %s draft %v refused: %s", e.ToolInput.Type, e.ToolInput.Draft, why)
		}
	}
	if why := planGuard.Check(itemNew("story", false)); !strings.HasPrefix(why, "the planner cannot create a story that is not a draft: ") || !strings.Contains(why, "give item_new draft true, or flai story new --draft") || !strings.Contains(why, "Ask the operator with thread_open on the item") {
		t.Errorf("item_new story without draft: %q", why)
	}
	for _, c := range []string{
		"flai story new --epic E-0001 'T' --draft",
		"flai story new --draft=true --epic E-0001 'T'",
		"flai story new --draft=false --draft 'T'",
		"scripts/flai.sh --config c.json story new --epic E-0001 --draft 'T'",
		"flai epic new 'Outcome'",
		"flai story new --help",
	} {
		if why := planGuard.Check(bash("", c)); why != "" {
			t.Errorf("%q refused: %s", c, why)
		}
	}
	for _, c := range []string{
		"flai story new --epic E-0001 'T'",
		"flai story new --epic E-0001 'T' --draft=false",
		"flai story new --draft --draft=false 'T'",
		"flai story new --draft=maybe 'T'",
		"scripts/flai.sh story new --epic E-0001 'T'",
		"flai story new --epic E-0001 --draft 'A' && flai story new 'B'",
	} {
		why := planGuard.Check(bash("", c))
		if !strings.HasPrefix(why, "the planner cannot run ") || !strings.Contains(why, ": the stories it writes are drafts for the operator to finalize") || !strings.Contains(why, "Ask the operator with thread_open on the item") {
			t.Errorf("%q: %q", c, why)
		}
	}
	// a sub-agent is held as before, and a session not the planner's not at all
	sub := itemNew("story", true)
	sub.AgentID, sub.AgentType = "a1", "explorer"
	if why := planGuard.Check(sub); !strings.Contains(why, "a sub-agent (explorer) cannot call item_new") {
		t.Errorf("sub-agent item_new: %q", why)
	}
	if why := g.Check(itemNew("story", false)); why != "" {
		t.Errorf("the story's agent's item_new refused: %s", why)
	}
}

// S-0255: the planner drafts a story's tasks with flai task new, and runs
// no other task command.
func TestThePlannerDraftsTasksThroughFlai(t *testing.T) {
	for _, c := range []string{
		`flai task new --story S-0001 "x"`,
		"scripts/flai.sh task new --story S-0001 'x'",
	} {
		if why := planGuard.Check(bash("", c)); why != "" {
			t.Errorf("%q refused: %s", c, why)
		}
	}
	for _, c := range []string{"flai task foo", "flai task", "flai task move T-0001 ready"} {
		why := planGuard.Check(bash("", c))
		if !strings.Contains(why, "it runs only story new with --draft, epic new, task new, edit,") || !strings.Contains(why, "Ask the operator with thread_open on the item") {
			t.Errorf("%q: %q", c, why)
		}
	}
	if why := planGuard.Check(bash("explorer", "flai task new --story S-0001 'x'")); !strings.Contains(why, "a sub-agent (explorer) cannot run") {
		t.Errorf("sub-agent task new: %q", why)
	}
}

// S-0210: touches suggest, forecast, and cod print and write nothing, so a
// sub-agent and the planner run them; flai touches with a story's ID sets its
// touches, which the planner may and a sub-agent may not.
func TestPlanningReadsAreReads(t *testing.T) {
	for _, c := range []string{
		"flai touches suggest S-0001",
		"flai touches suggest S-0001 flai/cmd design/system/flai-cli.md --min 2 --limit 10 --json",
		"scripts/flai.sh --config c.json touches suggest S-0001",
		"flai forecast S-0001 --json",
		"flai cod E-0001 && flai cod S-0001",
	} {
		for _, gr := range []Guard{g, planGuard} {
			if why := gr.Check(bash("explorer", c)); why != "" {
				t.Errorf("role %q sub-agent %q refused: %s", gr.Role, c, why)
			}
		}
		if why := planGuard.Check(bash("", c)); why != "" {
			t.Errorf("planner %q refused: %s", c, why)
		}
	}
	for _, c := range []string{"flai touches S-0001 flai/cmd", "flai touches S-0001 suggest", "flai --config c.json touches S-0001 a/b"} {
		if why := g.Check(bash("verifier", c)); !strings.Contains(why, "a sub-agent (verifier) cannot run") || !strings.Contains(why, "ADR-0060") {
			t.Errorf("sub-agent %q: %q", c, why)
		}
		if why := planGuard.Check(bash("", c)); why != "" {
			t.Errorf("planner %q refused: %s", c, why)
		}
	}
}

// The planner's explorer is a sub-agent like any other.
func TestThePlannersSubAgentIsHeldAsASubAgent(t *testing.T) {
	sub := mcp("item_move", "backlog")
	sub.AgentID, sub.AgentType = "a1", "explorer"
	if why := planGuard.Check(sub); !strings.Contains(why, "a sub-agent (explorer) cannot call item_move") {
		t.Errorf("item_move: %q", why)
	}
	if why := planGuard.Check(bash("explorer", "flai story new 'x'")); !strings.Contains(why, "a sub-agent (explorer) cannot run") {
		t.Errorf("story new: %q", why)
	}
	if why := planGuard.Check(Event{ToolName: "Edit", AgentID: "a1", AgentType: "explorer"}); why != "" {
		t.Errorf("Edit refused: %s", why)
	}
}

// S-0623, I-0289: git tag, git branch, and git worktree write in some forms
// and only list in others. Every agent the guard holds to git's reads runs
// the forms that list, and is refused the others as before; the
// orchestrator's git tag that makes a tag is still refused as publishing.
// Main's guard judged git by its subcommand alone and refused every form.
func TestGitTagBranchAndWorktreeListAsReads(t *testing.T) {
	lists := []string{
		"git tag --list",
		"git tag -l 'flai/v*'",
		"git tag",
		"git tag --sort=-v:refname",
		"git tag --sort -creatordate",
		"git tag --contains HEAD",
		"git tag --points-at HEAD",
		"git tag -n",
		"git tag -ln5 'v*'",
		"git -C /w tag --list 'flai/v*' --sort=-v:refname 2>/dev/null",
		"git worktree list",
		"git worktree list --porcelain",
		"git -C /x worktree list",
		"git branch",
		"git branch -a",
		"git branch -vv",
		"git branch --show-current",
		"git branch --list 'story/*'",
		"git branch --contains HEAD",
		"git branch --merged main",
		"git branch --format '%(refname:short)' --sort -committerdate",
		"git tag --list && git worktree list && git log -1",
	}
	writes := []string{
		"git tag v1.2.3",
		"git tag -a v1 -m msg",
		"git tag -d v1",
		"git tag -f v1",
		"git tag -l -d v1",
		"git tag --sort=-v:refname v1",
		"git worktree add ../x",
		"git worktree remove x",
		"git worktree prune",
		"git worktree",
		"git branch new",
		"git branch -d x",
		"git branch -D x",
		"git branch -m a b",
		"git branch -f x HEAD",
		"git branch -u origin/main",
		"git branch --set-upstream-to=origin/main",
		"git branch -dr origin/x",
		"git branch --list -D x",
		"git branch --sort x new",
		"git tag --list && git push",
	}
	analyzer := analyzerIn(t.TempDir())
	for name, gd := range map[string]Guard{
		"sub-agent":    g,
		"planner":      planGuard,
		"orchestrator": orchestrator(allOn),
		"analyzer":     analyzer,
		"curator":      itsCurator,
	} {
		agent := ""
		if name == "sub-agent" {
			agent = "verifier"
		}
		for _, c := range lists {
			if why := gd.Check(bash(agent, c)); why != "" {
				t.Errorf("%s: %q refused: %s", name, c, why)
			}
		}
		for _, c := range writes {
			if why := gd.Check(bash(agent, c)); why == "" {
				t.Errorf("%s: %q passed", name, c)
			}
		}
	}
	for _, c := range []string{"git tag v1.2.3", "git tag -a v1 -m msg", "git tag -d v1", "git -C /w tag -l -f v1"} {
		r := orchestrator(allOn).Decide(bash("", c))
		if r.Why != fmt.Sprintf("the orchestrator cannot run %q: %s. %s", r.Call, nevers(publishesThrough), askOperator) {
			t.Errorf("orchestrator %q: %+v", c, r)
		}
	}
}

// orchestrator is a guard in an orchestrator session with permissions p
// (S-0218).
func orchestrator(p manifest.Permissions) Guard {
	return Guard{Commands: append(append([]string{}, g.Commands...), "plan"), Role: RoleOrchestrate, Permissions: p}
}

// allOn are every permission on; except turns one of them off.
var allOn = manifest.Permissions{PlanBacklogEpics: true, PlanBacklogStories: true, SetCostOfDelay: true, FinalizeDrafts: true, PromoteToReady: true, OrderReady: true, AnswerThreads: manifest.AnswerAutonomous, AcceptReviews: true, Publish: true, EditSubprojects: true}

func except(name string) manifest.Permissions {
	p := allOn
	switch name {
	case manifest.PermitPlanBacklogEpics:
		p.PlanBacklogEpics = false
	case manifest.PermitPlanBacklogStories:
		p.PlanBacklogStories = false
	case manifest.PermitSetCostOfDelay:
		p.SetCostOfDelay = false
	case manifest.PermitFinalizeDrafts:
		p.FinalizeDrafts = false
	case manifest.PermitPromoteToReady:
		p.PromoteToReady = false
	case manifest.PermitOrderReady:
		p.OrderReady = false
	case manifest.PermitAnswerThreads:
		p.AnswerThreads = manifest.AnswerOff
	case manifest.PermitAcceptReviews:
		p.AcceptReviews = false
	case manifest.PermitPublish:
		p.Publish = false
	case manifest.PermitEditSubprojects:
		p.EditSubprojects = false
	}
	return p
}

// itemOf is the orchestrator's call of an MCP tool on an item.
func itemOf(tool, id, to string) Event {
	e := Event{ToolName: MCPPrefix + tool}
	e.ToolInput.ID, e.ToolInput.To = id, to
	return e
}

// S-0218: each of the orchestrator's calls that a permission allows passes
// while the permission is on, and is refused, naming it, while it is off,
// whatever the other permissions are.
func TestTheOrchestratorsPermissionsAllowItsCalls(t *testing.T) {
	for _, c := range []struct {
		permit string
		on     manifest.Permissions
		calls  []Event
	}{
		{manifest.PermitPlanBacklogEpics, manifest.Permissions{PlanBacklogEpics: true}, []Event{itemOf("plan", "E-0016", ""), itemOf("plan", "e-16", ""), bash("", "flai plan E-0016"), bash("", "scripts/flai.sh --config c.json plan E-1 --json")}},
		{manifest.PermitPlanBacklogStories, manifest.Permissions{PlanBacklogStories: true}, []Event{itemOf("plan", "S-0001", ""), itemOf("plan", "s-1", ""), bash("", "flai plan S-0001")}},
		{manifest.PermitSetCostOfDelay, manifest.Permissions{SetCostOfDelay: true}, []Event{bash("", "flai edit E-0001 --time-lost-per-cycle 4h"), bash("", "flai edit e-24 --revenue-per-week 500 --time-lost-per-cycle=4h")}},
		{manifest.PermitFinalizeDrafts, manifest.Permissions{FinalizeDrafts: true}, []Event{bash("", "flai edit S-0001 --no-draft"), bash("", "flai edit --by orchestrator S-0001 --no-draft=true --hash=abc --json")}},
		{manifest.PermitPromoteToReady, manifest.Permissions{PromoteToReady: true}, []Event{itemOf("item_move", "S-0001", "ready"), bash("", "flai move S-0001 ready"), bash("", "flai move --reason 'top of the backlog' S-0001 ready")}},
		{manifest.PermitOrderReady, manifest.Permissions{OrderReady: true}, []Event{bash("", "flai order --by wsjf --apply")}},
		{manifest.PermitAnswerThreads, manifest.Permissions{AnswerThreads: manifest.AnswerRecommend}, []Event{recommendation(itemOf("thread_reply", "TH-0001", "")), bash("", "flai thread reply --recommend TH-0001 'I recommend S-0002'")}},
		{manifest.PermitAnswerThreads, manifest.Permissions{AnswerThreads: manifest.AnswerAutonomous}, []Event{recommendation(itemOf("thread_reply", "TH-0001", ""))}},
		{manifest.PermitAcceptReviews, manifest.Permissions{AcceptReviews: true}, []Event{bash("", "flai accept S-0001 --by orchestrator --verified abc --evidence -"), bash("", "flai move S-0001 done --by orchestrator")}},
		{manifest.PermitPublish, manifest.Permissions{Publish: true}, []Event{itemOf(ReleasePublish, "", "")}},
	} {
		needs := "orchestration.permissions." + c.permit
		for _, e := range c.calls {
			for _, on := range []manifest.Permissions{c.on, allOn} {
				if r := orchestrator(on).Decide(e); r.Why != "" {
					t.Errorf("%s on: %s %q %s refused: %s", c.permit, e.ToolName, e.ToolInput.Command, e.ToolInput.ID, r.Why)
				}
			}
			for _, off := range []manifest.Permissions{{}, {AnswerThreads: manifest.AnswerOff}, except(c.permit)} {
				r := orchestrator(off).Decide(e)
				if !strings.HasPrefix(r.Why, "the orchestrator cannot ") || !strings.Contains(r.Why, ": it needs "+needs+", which is off. Ask the operator with thread_open on the item") || r.Needs != needs || r.Call == "" {
					t.Errorf("%s off: %s %q %s: %+v", c.permit, e.ToolName, e.ToolInput.Command, e.ToolInput.ID, r)
				}
			}
		}
	}
}

// S-0221: with accept_reviews on, the orchestrator accepts a story, with flai
// accept or flai move to done, only as itself; without it, it does not
// accept at all; and item_move to done names flai accept as the way.
func TestTheOrchestratorAcceptsOnlyAsItself(t *testing.T) {
	on, off := orchestrator(manifest.Permissions{AcceptReviews: true}), orchestrator(except(manifest.PermitAcceptReviews))
	needs := "orchestration.permissions." + manifest.PermitAcceptReviews
	for _, c := range []string{
		"flai accept S-0001 --by orchestrator --verified abc --evidence -",
		"flai accept --by=orchestrator S-0001 --verified=abc --evidence=evidence.md",
		"flai accept S-0001 --by alex --by orchestrator --dry-run",
		"flai move S-0001 done --by orchestrator",
		"scripts/flai.sh --config c.json move --by=orchestrator s-1 done",
	} {
		if r := on.Decide(bash("", c)); r.Why != "" {
			t.Errorf("on %q refused: %+v", c, r)
		}
		r := off.Decide(bash("", c))
		if !strings.Contains(r.Why, "it needs "+needs+", which is off") || r.Needs != needs {
			t.Errorf("off %q: %+v", c, r)
		}
	}
	for _, c := range []string{
		"flai accept S-0001 --verified abc --evidence -",
		"flai accept S-0001 --by alex --verified abc --evidence -",
		"flai accept S-0001 --by orchestrator --by=alex",
		"flai accept S-0001 --by=",
		"flai move S-0001 done",
		"flai move S-0001 done --by alex",
	} {
		r := on.Decide(bash("", c))
		if r.Why != fmt.Sprintf("the orchestrator cannot run %q: %s. %s", c, acceptsAsSelf, askOperator) || r.Needs != needs || r.Call != c {
			t.Errorf("on %q: %+v", c, r)
		}
	}
	for _, c := range []string{"flai move E-0001 done --by orchestrator", "flai move T-0001 done --by orchestrator", "flai move S-0001 review --by orchestrator"} {
		if r := on.Decide(bash("", c)); !strings.Contains(r.Why, "the orchestrator never does it, whatever its permissions: "+movesTo) || r.Needs != "" {
			t.Errorf("on %q: %+v", c, r)
		}
	}
	for _, gr := range []Guard{on, orchestrator(allOn)} {
		r := gr.Decide(itemOf("item_move", "S-0001", "done"))
		if !strings.Contains(r.Why, "the orchestrator cannot move S-0001 to done: the orchestrator never does it, whatever its permissions: item_move never moves an item to done; it accepts a story with flai accept <id> --by orchestrator --verified <commit> --evidence <file>, while "+needs+" is on") || r.Needs != "" {
			t.Errorf("item_move done: %+v", r)
		}
	}
	for _, c := range []string{"flai accept S-0001 --by orchestrator --verified abc --evidence -", "flai move S-0001 done --by orchestrator"} {
		if why := planGuard.Check(bash("", c)); !strings.HasPrefix(why, "the planner cannot run ") {
			t.Errorf("planner %q: %q", c, why)
		}
		if why := orchestrator(allOn).Check(bash("verifier", c)); !strings.Contains(why, "a sub-agent (verifier) cannot run") {
			t.Errorf("sub-agent %q: %q", c, why)
		}
		if why := g.Check(bash("", c)); why != "" {
			t.Errorf("story's agent %q refused: %s", c, why)
		}
	}
}

// S-0222: the orchestrator publishes through release_publish alone, while
// publish is on; its other routes to the remote it never takes, whatever its
// permissions, and no other session calls release_publish.
func TestTheOrchestratorPublishesOnlyThroughReleasePublish(t *testing.T) {
	on, off := orchestrator(manifest.Permissions{Publish: true}), orchestrator(except(manifest.PermitPublish))
	needs := "orchestration.permissions." + manifest.PermitPublish
	publish := itemOf(ReleasePublish, "", "")
	for _, gr := range []Guard{on, orchestrator(allOn)} {
		if r := gr.Decide(publish); r.Why != "" {
			t.Errorf("on: release_publish refused: %+v", r)
		}
	}
	if r := off.Decide(publish); r.Why != "the orchestrator cannot publish a release: it needs "+needs+", which is off. "+askOperator || r.Needs != needs || r.Call != ReleasePublish {
		t.Errorf("off: release_publish: %+v", r)
	}
	for _, c := range []string{
		"flai release --pending",
		"flai release --dry-run",
		"flai release S-0001 --apply",
		"flai release --evaluate=false --pending",
		"flai release --evaluate; flai release --pending",
		"flai push",
		"flai push --pending",
		"scripts/flai.sh --config c.json push --pending",
		"git push",
		"git push origin v1.2.3",
		"git -C /w tag v1.2.3",
		"git tag -a v1.2.3 -m release",
		"bash -c 'git push --tags'",
	} {
		for _, gr := range []Guard{on, orchestrator(allOn)} {
			r := gr.Decide(bash("", c))
			if r.Why != fmt.Sprintf("the orchestrator cannot run %q: %s. %s", r.Call, nevers(publishesThrough), askOperator) || r.Needs != "" {
				t.Errorf("%q: %+v", c, r)
			}
		}
	}
	for _, c := range []string{"flai release --evaluate", "flai --config c.json release --evaluate --json"} {
		if r := on.Decide(bash("", c)); r.Why != "" {
			t.Errorf("%q refused: %+v", c, r)
		}
	}
	if why := planGuard.Check(publish); !strings.HasPrefix(why, "the planner cannot call release_publish: ") || !strings.Contains(why, "publishes") {
		t.Errorf("planner: %q", why)
	}
	for _, role := range []string{"", "verify", "story"} {
		gr := Guard{Commands: g.Commands, Role: role, Story: "S-0001"}
		if why := gr.Check(publish); why != "only the orchestrator and the assistant call release_publish: "+orchestratorPublishes {
			t.Errorf("role %q: %q", role, why)
		}
	}
	sub := itemOf(ReleasePublish, "", "")
	sub.AgentID, sub.AgentType = "a1", "explorer"
	for _, gr := range []Guard{g, planGuard, orchestrator(allOn)} {
		if why := gr.Check(sub); !strings.Contains(why, "a sub-agent (explorer) cannot call release_publish") {
			t.Errorf("sub-agent under role %q: %q", gr.Role, why)
		}
	}
}

// S-0218: the orchestrator reads, opens threads, records issues, and logs its
// activities with no permission at all, as a sub-agent reads.
func TestTheOrchestratorAlwaysReadsAndAsks(t *testing.T) {
	none := orchestrator(manifest.Permissions{})
	allowed := []Event{{ToolName: "Read"}, {ToolName: "Grep"}, {ToolName: "Agent"}}
	for _, tool := range append(append([]string{}, MCPReads...), MCPOrchestrates...) {
		allowed = append(allowed, itemOf(tool, "", ""))
	}
	for _, c := range []string{
		"flai order --by wsjf",
		"flai promote --candidates --json",
		"flai release --evaluate",
		"flai thread new --on S-0001 'Ready?' 'S-0001 has no forecast'",
		"flai thread new --on S-0001 --ask-acceptance --by orchestrator 'May it land?' 'It changes an agent'",
		"flai issue new 'friction' && flai issue bump I-0001",
		"flai board --json; flai show S-0001; flai stats",
		"flai move --help",
		"git log --oneline -5 && git status --short",
		"ls wip/agents",
	} {
		allowed = append(allowed, bash("", c))
	}
	for _, e := range allowed {
		if why := none.Check(e); why != "" {
			t.Errorf("%s %q refused: %s", e.ToolName, e.ToolInput.Command, why)
		}
	}
}

// S-0218: what no permission allows the orchestrator never does, and its
// refusal says so and names no permission.
func TestTheOrchestratorNeverEditsFilesOrWritesBeyondItsPermissions(t *testing.T) {
	all := orchestrator(allOn)
	refused := []Event{itemOf("plan", "T-0001", ""), itemOf("item_move", "S-0001", "in-progress"), itemOf("item_move", "S-0001", "backlog"), itemOf("item_move", "S-0001", "done")}
	for _, tool := range []string{"item_new", "item_edit", "thread_resolve", "wait_for_work", "agent_start", "agent_restart", "issue_story"} {
		refused = append(refused, itemOf(tool, "", ""))
	}
	for _, tool := range fileWrites {
		refused = append(refused, Event{ToolName: tool})
	}
	for _, c := range []string{
		"flai plan T-0001",
		"flai move S-0001 in-progress",
		"flai move S-0001 backlog",
		"flai edit S-0001 --no-draft --title 'Better'",
		"flai edit S-0001 --no-draft --autocommit",
		"flai edit S-0001 --draft",
		"flai story new --epic E-0001 --draft 'x'",
		"flai thread resolve TH-0001",
		"flai release S-0001 --apply",
		"flai stream open S-0001",
		"flai archive S-0001",
		"flai touches S-0001 flai/cmd",
		"git commit -m order",
		"git push",
		"bash -c 'git checkout main'",
	} {
		refused = append(refused, bash("", c))
	}
	for _, e := range refused {
		r := all.Decide(e)
		if !strings.HasPrefix(r.Why, "the orchestrator cannot ") || !strings.Contains(r.Why, ": the orchestrator never does it, whatever its permissions: ") || !strings.Contains(r.Why, "thread_open on the item") || r.Needs != "" || r.Call == "" {
			t.Errorf("%s %q %s: %+v", e.ToolName, e.ToolInput.Command, e.ToolInput.ID, r)
		}
	}
	if r := all.Decide(itemOf("plan", "T-0001", "")); !strings.Contains(r.Why, "the orchestrator cannot plan T-0001: ") || !strings.Contains(r.Why, plansCandidates) {
		t.Errorf("plan a task: %q", r.Why)
	}
}

// S-0218: a refusal carries the call, in one line, for the orchestrator's
// activity document.
func TestTheOrchestratorsRefusalNamesTheCall(t *testing.T) {
	edit := Event{ToolName: "Edit"}
	edit.ToolInput.FilePath = "flai/cmd/x.go"
	for _, c := range []struct {
		e    Event
		call string
	}{
		{itemOf("item_move", "S-0001", "ready"), "item_move S-0001 ready"},
		{itemOf("thread_reply", "", ""), "thread_reply"},
		{bash("", "cd /w &&\n  flai move S-0001 ready"), "flai move S-0001 ready"},
		{edit, "Edit flai/cmd/x.go"},
	} {
		if r := orchestrator(manifest.Permissions{}).Decide(c.e); r.Call != c.call {
			t.Errorf("%s: call %q, want %q", c.e.ToolName, r.Call, c.call)
		}
	}
	if r := orchestrator(manifest.Permissions{}).Decide(bash("", "flai move S-0001 ready")); r.Why != `the orchestrator cannot run "flai move S-0001 ready": it needs orchestration.permissions.promote_to_ready, which is off. `+askOperator {
		t.Errorf("message: %q", r.Why)
	}
}

// S-0218: the orchestrator's sub-agents are held as every sub-agent is,
// whatever the orchestrator's permissions.
func TestTheOrchestratorsSubAgentIsHeldAsASubAgent(t *testing.T) {
	all := orchestrator(allOn)
	sub := itemOf("item_move", "S-0001", "ready")
	sub.AgentID, sub.AgentType = "a1", "explorer"
	if why := all.Check(sub); !strings.Contains(why, "a sub-agent (explorer) cannot call item_move") {
		t.Errorf("item_move: %q", why)
	}
	if why := all.Check(bash("explorer", "flai accept S-0001")); !strings.Contains(why, "a sub-agent (explorer) cannot run") {
		t.Errorf("accept: %q", why)
	}
	if r := all.Decide(Event{ToolName: "Edit", AgentID: "a1", AgentType: "explorer"}); r.Why != "" || r.Call != "" {
		t.Errorf("Edit refused: %+v", r)
	}
}

// Without the role plan, orchestrate, or analyze the guard decides as it
// did before the planner.
func TestOtherRolesAreDecidedAsBefore(t *testing.T) {
	for _, role := range []string{"", "verify", "story"} {
		gr := Guard{Commands: g.Commands, Role: role}
		for _, e := range []Event{{ToolName: "Edit"}, {ToolName: "Write"}, mcp("item_move", "review"), bash("", "flai accept S-1 && git commit -m x"), {ToolName: "Edit", AgentID: "a1", AgentType: "verifier"}} {
			if why := gr.Check(e); why != "" {
				t.Errorf("role %q %s refused: %s", role, e.ToolName, why)
			}
		}
		if why := gr.Check(bash("verifier", "flai move S-1 backlog")); !strings.Contains(why, "a sub-agent (verifier) cannot run") || !strings.Contains(why, "story's agent's") {
			t.Errorf("role %q sub-agent move: %q", role, why)
		}
	}
}

func TestCommands(t *testing.T) {
	got := commands(`a "b c" 'd'; e|f && g $(h i) ` + "`j`")
	want := [][]string{{"a", "b c", "d"}, {"e"}, {"f"}, {"g"}, {"h", "i"}, {"j"}}
	if len(got) != len(want) {
		t.Fatalf("got %q", got)
	}
	for i := range want {
		if strings.Join(got[i], "|") != strings.Join(want[i], "|") {
			t.Errorf("%d: got %q want %q", i, got[i], want[i])
		}
	}
}

// S-0368: a redirection's operator stays in its word, so that 2>&1, &>f, and
// >|f split no command, while &, |, &&, and || still do; find's {} is a word,
// and a group's braces still split.
func TestCommandsKeepARedirectionWhole(t *testing.T) {
	for _, c := range []struct{ line, want string }{
		{"a & b", "a; b"},
		{"a | b", "a; b"},
		{"a && b", "a; b"},
		{"a || b", "a; b"},
		{"a|&b", "a; b"},
		{"go test ./... 2>&1 | tail", "go test ./... 2>&1; tail"},
		{"cmd > /dev/null 2>&1", "cmd > /dev/null 2>&1"},
		{"cmd &>f && ls", "cmd &>f; ls"},
		{"cmd&>>f", "cmd &>>f"},
		{"echo x >|f; ls", "echo x >|f; ls"},
		{"echo x >&2 & wait", "echo x >&2; wait"},
		{"cat <&3", "cat <&3"},
		{"find . -exec rm {} ;", "find . -exec rm {}"},
		{"{ a; b; }", "a; b"},
		{"{ a; b;}", "a; b"},
		{"{ a && b; } | c", "a; b; c"},
		{"(a; { b; })", "a; b"},
		{"{\na\n}", "a"},
		{"wc -l x/{a.go,b.go} y/kluster/{c.go,d.go}", "wc -l x/{a.go,b.go} y/kluster/{c.go,d.go}"},
		{"ls {a,b}.go; c", "ls {a,b}.go; c"},
		{"echo a{b}c", "echo a{b}c"},
	} {
		var got []string
		for _, words := range commands(c.line) {
			got = append(got, strings.Join(words, " "))
		}
		if strings.Join(got, "; ") != c.want {
			t.Errorf("%q: got %q, want %q", c.line, strings.Join(got, "; "), c.want)
		}
	}
}

// I-0052, S-0368, ADR-0141: a read-only sub-agent, the verifier here, is
// refused a shell command that writes a file outside the temporary folder,
// naming the command and the file; a write under /tmp or /dev, a descriptor
// duplication, and a heredoc's text that reads like a redirection pass. A
// sub-agent that is not read-only writes through the shell as before, and so
// does every sub-agent when ReadOnly is nil.
func TestAReadOnlySubAgentWritesNoFileThroughTheShell(t *testing.T) {
	gr := Guard{Commands: g.Commands, ReadOnly: func(agentType string) bool { return agentType == "verifier" }}
	for _, c := range []struct{ line, run, file string }{
		{"sed -i s/a/b/ x.go", "sed -i s/a/b/ x.go", "x.go"},
		{"perl -pi -e s/a/b/ x.go", "perl -pi -e s/a/b/ x.go", "x.go"},
		{"echo hi | tee x.md", "tee x.md", "x.md"},
		{"echo x > f", "echo x > f", "f"},
		{"echo x >>f", "echo x >>f", "f"},
		{"go test ./... 2> out.txt", "go test ./... 2> out.txt", "out.txt"},
		{"cat > f <<EOF\nbody\nEOF", "cat > f", "f"},
		{"gofmt -w x.go", "gofmt -w x.go", "x.go"},
		{"rm x", "rm x", "x"},
		{"bash -c 'echo x > f'", "bash -c echo x > f", "f"},
		{`echo x > "$TMPDIR/x"`, "echo x > $TMPDIR/x", "$TMPDIR/x"},
		{"git diff > d.patch", "git diff > d.patch", "d.patch"},
	} {
		why := gr.Check(bash("verifier", c.line))
		want := fmt.Sprintf("a sub-agent (verifier) cannot run %q: it reads, and it writes no file but under the temporary folder (ADR-0141); this writes %s. Put the correction in your final message; the story's agent makes it.", c.run, c.file)
		if why != want {
			t.Errorf("%q: got %q, want %q", c.line, why, want)
		}
		if why := gr.Check(bash("general-purpose", c.line)); why != "" {
			t.Errorf("general-purpose, %q refused: %s", c.line, why)
		}
		if why := g.Check(bash("verifier", c.line)); why != "" {
			t.Errorf("nil ReadOnly, %q refused: %s", c.line, why)
		}
	}
	for _, line := range []string{
		"go test ./... > /tmp/out",
		"go test ./... 2>&1 | tail",
		"cmd > /dev/null 2>&1",
		"git diff",
		"cat <<EOF\n> not a redirect\nEOF",
		"grep -r '>' .",
		"echo hi | tee /tmp/log >/dev/null",
		"mkdir -p /tmp/v && cp x.go /tmp/v/",
		"scripts/flai.sh verify S-0368 --last",
		"sed -n 's/a/b/p' x.go",
	} {
		if why := gr.Check(bash("verifier", line)); why != "" {
			t.Errorf("%q refused: %s", line, why)
		}
	}
	// the git and flai rules come first, as before
	if why := gr.Check(bash("verifier", "git commit -m x > /tmp/log")); !strings.Contains(why, "ADR-0060") {
		t.Errorf("git commit: %q", why)
	}
}

// S-0246, I-0058: a heredoc's body is input to the command that opens it,
// not commands, so its text is left out, unless a shell on its line reads
// it. Each case is the line and the commands it splits into, joined.
func TestCommandsLeaveOutAHeredocsBody(t *testing.T) {
	for _, c := range []struct{ line, want string }{
		{"python3 - <<'EOF'\nprint(\"it's flai move S-1 done\")\nEOF\necho ok", "python3 -; echo ok"},
		{"cat > f.go <<EOF\n// flai story new x\nEOF", "cat > f.go"},
		{"cat <<\"EOF\" >> f\n# flai accept --by orchestrator S-1\nEOF", "cat >> f"},
		{"cat <<\\EOF\nflai move S-1 done\nEOF", "cat"},
		{"cat << EOF\nflai move S-1 done\nEOF\nls", "cat; ls"},
		{"cat <<-EOF\n\tflai move S-1 done\n\tEOF\nls", "cat; ls"},
		{"cat <<A <<B\nflai move\nA\nflai accept\nB\nls", "cat; ls"},
		{"cat <<EOF\nit's\nEOF\nflai move S-1 done", "cat; flai move S-1 done"},
		{"cat <<EOF\nflai move S-1 done", "cat"},
		{"x=$(cat <<EOF\nflai move S-1 done\nEOF\n)\necho y", "x=; cat; echo y"},
		{"bash <<'EOF'\nflai move S-1 done\nEOF\nls", "bash; flai move S-1 done; ls"},
		{"cat <<EOF | sh\nflai move S-1 done\nEOF", "cat; sh; flai move S-1 done"},
		{"sudo /bin/bash -s <<EOF\nflai accept S-1\nEOF", "sudo /bin/bash -s; flai accept S-1"},
		{"cat <<< 'flai move S-1 done'", "cat <<< flai move S-1 done"},
		{"echo $((1<<2))\nflai move S-1 done", "echo; 1<<2; flai move S-1 done"},
		{"echo '<<EOF'\nflai move S-1 done", "echo <<EOF; flai move S-1 done"},
		{"echo a <<\nflai move S-1 done", "echo a <<; flai move S-1 done"},
	} {
		var got []string
		for _, words := range commands(c.line) {
			got = append(got, strings.Join(words, " "))
		}
		if strings.Join(got, "; ") != c.want {
			t.Errorf("%q: got %q, want %q", c.line, strings.Join(got, "; "), c.want)
		}
	}
}

// S-0246, I-0058: a sub-agent's heredoc that names a flai write in its text
// is let through, and one a shell runs is refused.
func TestSubAgentsHeredocTextIsNotACommand(t *testing.T) {
	for _, line := range []string{
		"python3 - <<'EOF'\nimport re\n# written as having spent nothing: flai story new\nEOF",
		"cat > x_test.go <<'EOF'\n// flai guard records flai accept --by orchestrator S-1\nEOF",
	} {
		if why := g.Check(bash("general-purpose", line)); why != "" {
			t.Errorf("%q refused: %s", line, why)
		}
	}
	if why := g.Check(bash("general-purpose", "bash <<EOF\nflai move S-1 done\nEOF")); !strings.Contains(why, `cannot run "flai move S-1 done"`) {
		t.Errorf("heredoc a shell runs: %q", why)
	}
}

// analyzerIn is a guard in an analyzer session in a project at root, whose
// reports folder is design/analysis (S-0223).
func analyzerIn(root string) Guard {
	return Guard{Commands: append(append([]string{}, g.Commands...), "analyze", "plan"), Role: RoleAnalyze, Root: root, Reports: "design/analysis"}
}

// fileEdit is the analyzer's own call of tool, Edit, Write, or
// NotebookEdit, on file.
func fileEdit(tool, file string) Event {
	e := Event{ToolName: tool}
	if tool == "NotebookEdit" {
		e.ToolInput.NotebookPath = file
	} else {
		e.ToolInput.FilePath = file
	}
	return e
}

// S-0223: the analyzer edits its report and the folder's index, under the
// design folder's analysis/, and no other file, however the path is put:
// with .., outside the root, or through a symbolic link out of the folder.
func TestTheAnalyzerEditsOnlyItsReport(t *testing.T) {
	root := t.TempDir()
	for _, dir := range []string{"design/analysis", "design/system"} {
		if err := os.MkdirAll(filepath.Join(root, dir), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(filepath.Join(root, "design", "system"), filepath.Join(root, "design", "analysis", "out")); err != nil {
		t.Fatal(err)
	}
	an := analyzerIn(root)
	in := func(p string) string { return filepath.Join(root, filepath.FromSlash(p)) }
	for _, e := range []Event{
		fileEdit("Write", in("design/analysis/2026-10-06-all.md")),
		fileEdit("Edit", in("design/analysis/README.md")),
		fileEdit("Write", "design/analysis/2026-10-06-risk.md"),
		fileEdit("Write", in("design/analysis/notes/2026-10-06-intent.md")),
		fileEdit("NotebookEdit", in("design/analysis/figures.ipynb")),
		fileEdit("Write", root+"/design/system/../analysis/2026-10-07-all.md"),
	} {
		if why := an.Check(e); why != "" {
			t.Errorf("%s %s refused: %s", e.ToolName, e.ToolInput.FilePath+e.ToolInput.NotebookPath, why)
		}
	}
	for _, e := range []Event{
		fileEdit("Write", in("design/system/overview.md")),
		fileEdit("Edit", root+"/design/analysis/../system/overview.md"),
		fileEdit("Write", "design/analysis/../../flai/main.go"),
		fileEdit("Write", in("design/analysis")),
		fileEdit("Write", in("design/analysisx/2026-10-06-all.md")),
		fileEdit("Write", in("design/analysis/out/overview.md")),
		fileEdit("Edit", "/etc/hosts"),
		fileEdit("NotebookEdit", in("flai/x.ipynb")),
		fileEdit("Write", ""),
	} {
		file := cmp.Or(e.ToolInput.FilePath, e.ToolInput.NotebookPath, "no file")
		why := an.Check(e)
		if !strings.HasPrefix(why, "the analyzer cannot use "+e.ToolName+" on "+file+": it edits only its report and the index, under design/analysis/; ") || !strings.Contains(why, "strategic-agents.md") {
			t.Errorf("%s %s: %q", e.ToolName, file, why)
		}
	}
	// a project it cannot read leaves it no folder to write
	for _, gr := range []Guard{{Role: RoleAnalyze}, {Role: RoleAnalyze, Root: root}} {
		if why := gr.Check(fileEdit("Write", in("design/analysis/2026-10-06-all.md"))); !strings.Contains(why, "under the design folder's analysis/;") {
			t.Errorf("no reports folder: %q", why)
		}
	}
}

// S-0223: the analyzer reads, flai stats among its reads, logs its
// activities, and opens and replies to threads; it authors no stories, and
// writes nothing else through flai or git but the issues S-0224 lets it file.
func TestTheAnalyzerReadsAndAuthorsNoStories(t *testing.T) {
	an := analyzerIn(t.TempDir())
	allowed := []Event{{ToolName: "Read"}, {ToolName: "Grep"}, {ToolName: "Glob"}, {ToolName: "Agent"}}
	for _, tool := range append(append([]string{}, MCPReads...), MCPAnalyzes...) {
		allowed = append(allowed, itemOf(tool, "", ""))
	}
	for _, c := range []string{
		"flai stats --json",
		"scripts/flai.sh --config c.json stats --json --since 2026-09-01",
		"flai doc search 'cycle time' && flai doc show design/system/metrics.md --heading 'Flow'",
		"flai board --json; flai show S-0001; flai issue list --json; flai forecast S-0001",
		"flai thread list && flai thread show TH-0001",
		"flai analyze --help",
		"git log --oneline -20 && git diff main --stat",
		"ls design/analysis",
	} {
		allowed = append(allowed, bash("", c))
	}
	for _, e := range allowed {
		if why := an.Check(e); why != "" {
			t.Errorf("%s %q refused: %s", e.ToolName, e.ToolInput.Command, why)
		}
	}
	for _, e := range []Event{itemNew("story", true), itemNew("task", false), itemOf("item_edit", "S-0001", ""), itemOf("item_move", "S-0001", "backlog"), itemOf("item_move", "S-0001", "ready")} {
		tool := strings.TrimPrefix(e.ToolName, MCPPrefix)
		why := an.Check(e)
		if !strings.HasPrefix(why, "the analyzer cannot call "+tool+": the analyzer authors no stories; ") || !strings.Contains(why, "in its report") {
			t.Errorf("%s: %q", tool, why)
		}
	}
	for _, tool := range []string{"analyze", "plan", "release_publish", "thread_resolve", "criteria_tick", "wait_for_work", "agent_start"} {
		if why := an.Check(itemOf(tool, "S-0001", "")); !strings.HasPrefix(why, "the analyzer cannot call "+tool+": it reads the project") {
			t.Errorf("%s: %q", tool, why)
		}
	}
	for _, c := range []string{
		"flai story new --epic E-0001 --draft 'T'",
		"flai task new --story S-0001 'T'",
		"flai edit S-0001 --touches flai/cmd",
		"flai move S-0001 backlog",
		"flai issue close I-0001 --reason fixed",
		"flai issue summary",
		"flai thread new --on S-0001 'q' 'text'",
		"flai analyze --focus risk",
		"flai plan E-0001",
		"flai accept S-0001",
		"flai order --by wsjf --apply",
		"flai release --pending",
		"git commit -m report",
		"git push",
		"bash -c 'flai stats --json && git add design/analysis'",
	} {
		if why := an.Check(bash("", c)); !strings.HasPrefix(why, "the analyzer cannot run ") || !strings.Contains(why, "ask the operator with thread_open") {
			t.Errorf("%q: %q", c, why)
		}
	}
	if why := an.Check(bash("", "flai stats --json; flai issue close I-0001 --reason x")); !strings.Contains(why, `"flai issue close I-0001 --reason x": of flai's commands it runs only those that read, flai stats among them, and issue new and bump`) {
		t.Errorf("issue close: %q", why)
	}
}

// S-0224: the analyzer files an issue for each actionable finding and bumps
// the open one that records it, with flai issue new, bump, and list or the
// MCP tools issue_new and issue_bump, but makes no story of it: issue_story,
// flai issue story, and flai story, epic, and task are refused it as authoring
// stories, and the issue files themselves are flai's to write, never its
// Edit's or Write's. Its sub-agents file none.
func TestTheAnalyzerFilesIssuesButAuthorsNoStories(t *testing.T) {
	root := t.TempDir()
	an := analyzerIn(root)
	report := "design/analysis/2026-10-06-bottlenecks.md"
	allowed := []Event{itemOf("issue_new", "", ""), itemOf("issue_bump", "I-0001", "")}
	for _, c := range []string{
		"flai issue list --json",
		"flai issue new 'Review waits a day for the operator' --class efficiency --time-lost-per-cycle 6h --evidence '12 stories waited 18h in review' --report " + report + " --json",
		"flai issue new 'Secrets in the release log' --class impression --penalty-per-week 300 --evidence 'release.sh echoes the token' --report " + report,
		"flai issue bump I-0001 --report " + report + " --revenue-per-week 1200 --evidence 'two releases slipped' --json",
		"scripts/flai.sh --config c.json issue bump I-0002 --report " + report,
		"flai issue list --json && flai issue new 'x' --class defect --report " + report,
	} {
		allowed = append(allowed, bash("", c))
	}
	for _, e := range allowed {
		if why := an.Check(e); why != "" {
			t.Errorf("%s %q refused: %s", e.ToolName, e.ToolInput.Command, why)
		}
	}
	for _, e := range []Event{itemOf("issue_story", "I-0001", ""), itemNew("story", true), itemOf("item_edit", "S-0001", "")} {
		tool := strings.TrimPrefix(e.ToolName, MCPPrefix)
		if why := an.Check(e); !strings.HasPrefix(why, "the analyzer cannot call "+tool+": the analyzer authors no stories; ") || !strings.Contains(why, "flai issue new and bump") {
			t.Errorf("%s: %q", tool, why)
		}
	}
	for _, c := range []string{
		"flai issue story I-0001",
		"flai issue new 'x' --class defect --report " + report + " && flai issue story I-0001 --json",
		"flai story new --epic E-0001 --draft 'T'",
		"flai epic new 'T'",
		"flai task new --story S-0001 'T'",
		"bash -c 'flai issue story I-0001'",
	} {
		if why := an.Check(bash("", c)); !strings.HasPrefix(why, "the analyzer cannot run ") || !strings.Contains(why, ": the analyzer authors no stories; ") {
			t.Errorf("%q: %q", c, why)
		}
	}
	if why := an.Check(bash("", "flai issue close I-0001 --reason done")); !strings.Contains(why, "it runs only those that read, flai stats among them, and issue new and bump") {
		t.Errorf("issue close: %q", why)
	}
	for _, file := range []string{"design/issues/I-0001-review-waits.md", "design/issues/summary.md", filepath.Join(root, "design", "issues", "I-0002-x.md")} {
		if why := an.Check(fileEdit("Write", file)); !strings.HasPrefix(why, "the analyzer cannot use Write on "+file+": it edits only its report") {
			t.Errorf("Write %s: %q", file, why)
		}
	}
	for _, e := range []Event{itemOf("issue_new", "", ""), itemOf("issue_bump", "I-0001", "")} {
		e.AgentID, e.AgentType = "a1", "explorer"
		if why := an.Check(e); !strings.Contains(why, "a sub-agent (explorer) cannot call") {
			t.Errorf("a sub-agent's %s: %q", e.ToolName, why)
		}
	}
	if why := an.Check(bash("explorer", "flai issue bump I-0001 --report "+report)); !strings.Contains(why, "a sub-agent (explorer) cannot run") {
		t.Errorf("a sub-agent's issue bump: %q", why)
	}
}

// S-0223: the analyzer's sub-agents, the explorer it hands search to among
// them, are held as every sub-agent is.
func TestTheAnalyzersSubAgentIsHeldAsASubAgent(t *testing.T) {
	an := analyzerIn(t.TempDir())
	for _, tool := range []string{"item_new", "activity_log", "thread_open", "thread_reply", "inbox", "analyze"} {
		e := itemOf(tool, "", "")
		e.AgentID, e.AgentType = "a1", "explorer"
		if why := an.Check(e); !strings.Contains(why, "a sub-agent (explorer) cannot call "+tool) {
			t.Errorf("%s: %q", tool, why)
		}
	}
	if why := an.Check(bash("explorer", "flai stats --json && git log -5")); why != "" {
		t.Errorf("a sub-agent's reads refused: %s", why)
	}
	if why := an.Check(bash("explorer", "flai issue new x")); !strings.Contains(why, "a sub-agent (explorer) cannot run") {
		t.Errorf("a sub-agent's issue: %q", why)
	}
}

// S-0223: the MCP tool analyze and flai analyze start the analyzer, which
// no sub-agent and no strategic agent, the analyzer included, does; the
// story's agent and the operator's own session may.
func TestOnlyTheOperatorsSessionStartsTheAnalyzer(t *testing.T) {
	commands := append(append([]string{}, g.Commands...), "analyze")
	call := itemOf("analyze", "", "")
	sub := call
	sub.AgentID, sub.AgentType = "a1", "explorer"
	planner, orchestrating := planGuard, orchestrator(allOn)
	planner.Commands, orchestrating.Commands = commands, append(orchestrating.Commands, "analyze")
	for _, c := range []struct {
		name string
		gr   Guard
		e    Event
		want string
	}{
		{"sub-agent", Guard{Commands: commands}, sub, "a sub-agent (explorer) cannot call analyze"},
		{"sub-agent", Guard{Commands: commands}, bash("explorer", "flai analyze --focus risk"), "a sub-agent (explorer) cannot run"},
		{"planner", planner, call, "the planner cannot call analyze"},
		{"planner", planner, bash("", "flai analyze"), `the planner cannot run "flai analyze"`},
		{"orchestrator", orchestrating, call, "the orchestrator cannot call analyze: the orchestrator never does it, whatever its permissions"},
		{"orchestrator", orchestrating, bash("", "flai analyze --focus intent"), `the orchestrator cannot run "flai analyze --focus intent": the orchestrator never does it`},
		{"analyzer", analyzerIn(t.TempDir()), call, "the analyzer cannot call analyze"},
		{"analyzer", analyzerIn(t.TempDir()), bash("", "flai analyze"), `the analyzer cannot run "flai analyze"`},
	} {
		if why := c.gr.Check(c.e); !strings.Contains(why, c.want) {
			t.Errorf("%s %s %q: %q", c.name, c.e.ToolName, c.e.ToolInput.Command, why)
		}
	}
	for _, gr := range []Guard{{Commands: commands}, {Commands: commands, Story: "S-0001"}} {
		for _, e := range []Event{call, bash("", "flai analyze --focus risk")} {
			if why := gr.Check(e); why != "" {
				t.Errorf("story %q %s refused: %s", gr.Story, e.ToolName, why)
			}
		}
	}
}

// S-0393: flai forge push is the operator's. Every session flai serve
// starts, and every sub-agent, is refused it, however the command line runs
// flai, with a reason naming the forge host action; flai forge check and
// status read and pass; the operator's own session runs all three.
func TestFlaiForgePushIsTheOperators(t *testing.T) {
	commands := append(append([]string{}, g.Commands...), "forge")
	sub := func(e Event) Event { e.AgentID, e.AgentType = "a1", "verifier"; return e }
	sessions := []struct {
		name  string
		guard Guard
		sub   bool   // the calls are a sub-agent's
		who   string // how the refusal names the caller
		ask   string // what the refusal says to do instead
	}{
		{"story's agent", Guard{Commands: commands, Story: "S-0001", Served: true}, false, "the story's agent cannot", "Move the story to review"},
		{"story's agent's sub-agent", Guard{Commands: commands, Story: "S-0001", Served: true}, true, "a sub-agent (verifier) cannot", "final message"},
		{"planner", Guard{Commands: commands, Role: RolePlan}, false, "the planner cannot", "thread_open"},
		{"planner's sub-agent", Guard{Commands: commands, Role: RolePlan}, true, "a sub-agent (verifier) cannot", "final message"},
		{"orchestrator", Guard{Commands: commands, Role: RoleOrchestrate, Permissions: allOn}, false, "the orchestrator cannot", "thread_open"},
		{"analyzer", Guard{Commands: commands, Role: RoleAnalyze}, false, "the analyzer cannot", "thread_open"},
		{"session flai serve started", Guard{Commands: commands, Served: true}, false, "a session flai serve started cannot", "thread_open"},
		{"operator's sub-agent", Guard{Commands: commands}, true, "a sub-agent (verifier) cannot", "final message"},
	}
	pushes := []Event{
		bash("", "flai forge push S-0001"),
		bash("", "cd /w && scripts/flai.sh forge push S-0001"),
		bash("", "/home/alex/.flai/bin/flai forge push S-0001 --json"),
		bash("", "bin/flai --config c.json forge push S-0001"),
		bash("", "GITHUB_TOKEN=x env flai forge push S-0001"),
		bash("", "bash -c 'flai forge push S-0001'"),
		bash("", "flai board --json; flai forge push S-0001"),
	}
	reads := []Event{
		bash("", "flai forge check --json"),
		bash("", "scripts/flai.sh forge status S-0001"),
		bash("", "flai forge push --help"),
	}
	for _, s := range sessions {
		as := func(e Event) Event {
			if s.sub {
				return sub(e)
			}
			return e
		}
		for _, e := range pushes {
			r := s.guard.Decide(as(e))
			if !strings.Contains(r.Why, s.who) || !strings.Contains(r.Why, "forge host action") || !strings.Contains(r.Why, "flai forge push is the operator's") || !strings.Contains(r.Why, s.ask) {
				t.Errorf("%s: %q: %q", s.name, e.ToolInput.Command, r.Why)
			}
			if r.Needs != "" {
				t.Errorf("%s: no permission allows it, yet the refusal needs %s", s.name, r.Needs)
			}
		}
		for _, e := range reads {
			r := s.guard.Decide(as(e))
			if strings.Contains(r.Why, "flai forge push is the operator's") {
				t.Errorf("%s: %q refused as a push: %s", s.name, e.ToolInput.Command, r.Why)
			}
		}
	}
	// a story's agent, which reads and writes through flai freely, is let
	// through the reads altogether
	for _, e := range reads {
		if why := (Guard{Commands: commands, Story: "S-0001", Served: true}).Check(e); why != "" {
			t.Errorf("the story's agent: %q refused: %s", e.ToolInput.Command, why)
		}
	}
	operator := Guard{Commands: commands}
	for _, e := range append(append([]Event{}, pushes...), reads...) {
		if why := operator.Check(e); why != "" {
			t.Errorf("the operator's session: %q refused: %s", e.ToolInput.Command, why)
		}
	}
	// the orchestrator's refusal names the call, so that its activity
	// document logs it; a story's agent's does not
	if r := (Guard{Commands: commands, Role: RoleOrchestrate, Permissions: allOn}).Decide(bash("", "flai forge push S-0001")); r.Call != "flai forge push S-0001" {
		t.Errorf("the orchestrator's refusal: %+v", r)
	}
	if r := (Guard{Commands: commands, Story: "S-0001", Served: true}).Decide(bash("", "flai forge push S-0001")); r.Call != "" {
		t.Errorf("a story's agent's refusal is logged as the orchestrator's: %+v", r)
	}
}

// S-0969, ADR-0379: a waiver is the operator's approval, so no sub-agent and
// no session flai serve starts, the orchestrator with every permission
// included, gives or ends one, however the command line runs flai; list
// passes, and the operator's own session runs all three.
func TestFlaiCriteriaWaiveIsTheOperators(t *testing.T) {
	waives := []string{
		`flai criteria waive S-0001 2 --reason "the host shows it"`,
		"cd /w && scripts/flai.sh criteria unwaive S-0001 2",
		"bash -c 'flai criteria waive S-0001 1,2 --reason r'",
	}
	for _, s := range []struct {
		name  string
		guard Guard
		agent string
		who   string
		ask   string
	}{
		{"story's agent", Guard{Commands: g.Commands, Story: "S-0001", Served: true}, "", "the story's agent cannot", "ask_waiver"},
		{"story's agent's sub-agent", Guard{Commands: g.Commands, Story: "S-0001", Served: true}, "task", "a sub-agent (task) cannot", "final message"},
		{"planner", planGuard, "", "the planner cannot", "ask_waiver"},
		{"orchestrator", orchestrator(allOn), "", "the orchestrator cannot", "ask_waiver"},
		{"a session flai serve started", Guard{Commands: g.Commands, Served: true}, "", "a session flai serve started cannot", "ask_waiver"},
		{"operator's sub-agent", Guard{Commands: g.Commands}, "verifier", "a sub-agent (verifier) cannot", "final message"},
	} {
		for _, c := range waives {
			r := s.guard.Decide(bash(s.agent, c))
			if !strings.Contains(r.Why, s.who) || !strings.Contains(r.Why, "flai criteria waive and unwaive are the operator's") || !strings.Contains(r.Why, s.ask) || r.Needs != "" {
				t.Errorf("%s: %q: %+v", s.name, c, r)
			}
		}
		if r := s.guard.Decide(bash(s.agent, "flai criteria list S-0001")); r.Why != "" {
			t.Errorf("%s lists criteria: %s", s.name, r.Why)
		}
	}
	for _, c := range waives {
		if why := (Guard{Commands: g.Commands}).Check(bash("", c)); why != "" {
			t.Errorf("the operator's session: %q refused: %s", c, why)
		}
	}
}

// guardOtherWorkflow is a board unlike the baseline: review is renamed
// acceptance-review, keeping review as its alias, and testing, of kind
// active, sits between in-progress and it (ADR-0301 §6).
const guardOtherWorkflow = `---
title: Board
updated: 2026-11-15
status: active
states:
  - {name: backlog, kind: queue, initial: true, order: true}
  - {name: ready, kind: queue, order: true, limit: true}
  - {name: in-progress, kind: active, limit: true}
  - {name: testing, kind: active, limit: true}
  - {name: acceptance-review, kind: waiting, limit: true, aliases: [review]}
  - {name: done, kind: accepted}
  - {name: cancelled, kind: cancelled}
transitions:
  - {from: backlog, to: ready, effects: [commit]}
  - {from: ready, to: in-progress, effects: [pull]}
  - {from: in-progress, to: testing}
  - {from: testing, to: acceptance-review}
  - {from: acceptance-review, to: done, types: [epic, story], by: [acceptance], effects: [accept]}
  - {from: acceptance-review, to: done, types: [task]}
  - {from: in-progress, to: done, types: [task]}
  - {from: acceptance-review, to: in-progress, effects: [send-back]}
  - {from: in-progress, to: ready}
  - {from: ready, to: backlog}
  - {from: [backlog, ready, in-progress, testing], to: cancelled, effects: [cancel]}
  - {from: acceptance-review, to: cancelled, by: [cascade], effects: [cancel]}
  - {from: cancelled, to: backlog, effects: [reopen]}
---
`

// guardWorkflow is content parsed as a project's workflow file.
func guardWorkflow(t *testing.T, content string) *workflow.Workflow {
	t.Helper()
	w, p := workflow.Parse("design/workflows/board.md", content)
	if p != nil {
		t.Fatalf("the test's workflow does not parse: %s", p)
	}
	return &w
}

// S-0749: under a board with review renamed and testing added, the planner
// and the orchestrator are refused a move into either, in the baseline's
// words, and allowed the moves the workflow's transitions give them: the
// initial state, the state a commit moves an item into, and a story's
// acceptance.
func TestTheMoveRefusalsFollowTheWorkflow(t *testing.T) {
	w := guardWorkflow(t, guardOtherWorkflow)
	pg := planGuard
	pg.Workflow = w
	orch := orchestrator(allOn)
	orch.Workflow = w
	for _, to := range []string{"testing", "acceptance-review", "review", "in-progress", "done"} {
		if why, want := pg.Check(mcp("item_move", to)), "the planner cannot move S-0001 to "+to+": "+planner; why != want {
			t.Errorf("the planner's item_move to %s:\n got %q\nwant %q", to, why, want)
		}
		c := "flai move S-0001 " + to
		if why, want := pg.Check(bash("", c)), fmt.Sprintf("the planner cannot run %q: it moves an item to backlog and no further; %s", c, planner); why != want {
			t.Errorf("the planner's %q:\n got %q\nwant %q", c, why, want)
		}
		if to == "done" {
			continue
		}
		r := orch.Decide(itemOf("item_move", "S-0001", to))
		if want := fmt.Sprintf("the orchestrator cannot move S-0001 to %s: %s. %s", to, nevers("it moves an item to ready and no further"), askOperator); r.Why != want || r.Needs != "" {
			t.Errorf("the orchestrator's item_move to %s:\n got %+v\nwant %q", to, r, want)
		}
		c += " --by orchestrator"
		if r := orch.Decide(bash("", c)); r.Why != fmt.Sprintf("the orchestrator cannot run %q: %s. %s", c, nevers(movesTo), askOperator) || r.Needs != "" {
			t.Errorf("the orchestrator's %q: %+v", c, r)
		}
	}
	for _, e := range []Event{mcp("item_move", "backlog"), bash("", "flai move S-0001 backlog")} {
		if why := pg.Check(e); why != "" {
			t.Errorf("the planner's move to backlog refused: %s", why)
		}
	}
	for _, e := range []Event{itemOf("item_move", "S-0001", "ready"), bash("", "flai move S-0001 ready"), bash("", "flai move S-0001 done --by orchestrator")} {
		if r := orch.Decide(e); r.Why != "" {
			t.Errorf("the orchestrator's %s %q refused: %s", e.ToolName, e.ToolInput.Command, r.Why)
		}
	}
	r := orch.Decide(itemOf("item_move", "S-0001", "done"))
	if want := fmt.Sprintf("the orchestrator cannot move S-0001 to done: %s. %s", nevers(acceptsWithFlai), askOperator); r.Why != want {
		t.Errorf("the orchestrator's item_move to done:\n got %q\nwant %q", r.Why, want)
	}
}

// S-0749: the guard's own rules read a move's target from the workflow, not
// its name: on a board whose ready is committed and whose done is accepted,
// they let the orchestrator promote into committed and accept a story into
// accepted, and refuse it ready and done, which are no state there.
func TestTheGuardsRulesReadTheTransitionNotTheName(t *testing.T) {
	renamed := strings.NewReplacer("ready", "committed", "done", "accepted").Replace(guardOtherWorkflow)
	w := *guardWorkflow(t, renamed)
	for _, c := range []struct {
		args         []string
		needs, never string
	}{
		{[]string{"move", "S-0001", "committed"}, manifest.PermitPromoteToReady, ""},
		{[]string{"move", "S-0001", "accepted", "--by", "orchestrator"}, manifest.PermitAcceptReviews, ""},
		{[]string{"move", "T-0001", "accepted"}, "", movesTo},
		{[]string{"move", "S-0001", "ready"}, "", movesTo},
		{[]string{"move", "S-0001", "done"}, "", movesTo},
		{[]string{"move", "S-0001", "testing"}, "", movesTo},
	} {
		if needs, never := orchestrated(w, c.args[0], "", c.args, allOn); needs != c.needs || never != c.never {
			t.Errorf("%v: needs %q never %q", c.args, needs, never)
		}
	}
	orch := orchestrator(allOn)
	orch.Workflow = &w
	for to, want := range map[string]string{"committed": "", "accepted": nevers(acceptsWithFlai), "done": nevers("it moves an item to ready and no further"), "ready": nevers("it moves an item to ready and no further")} {
		v := orch.orchestrate(Call{Kind: FlaiTool, Tool: "item_move", Args: Args{ID: "S-0001", To: to}})
		if want == "" && v.Reason != "" || want != "" && !strings.Contains(v.Reason, want) {
			t.Errorf("item_move to %s: %q", to, v.Reason)
		}
	}
	pg := planGuard
	pg.Workflow = &w
	if why := pg.plan(Call{Kind: FlaiTool, Tool: "item_move", Args: Args{ID: "S-0001", To: "committed"}}); !strings.Contains(why, "the planner cannot move S-0001 to committed") {
		t.Errorf("the planner's item_move to committed: %q", why)
	}
}

// S-0749: a protected write is asked for in a story of any active state, such
// as testing, and refused in a story waiting in acceptance-review in the
// baseline's words.
func TestHoldAsksInAnyActiveState(t *testing.T) {
	repo, story, asker := holdFixture(t)
	repo.Workflow = guardWorkflow(t, guardOtherWorkflow)
	at := time.Date(2026, 10, 12, 10, 0, 0, 0, time.UTC)
	if _, err := repo.Transition(story, "testing", "alex", "", at); err != nil {
		t.Fatal(err)
	}
	gd := Guard{Commands: g.Commands, Story: story.ID, Served: true, Workflow: repo.Workflow}
	r := holder{path: filepath.Join(repo.WorktreePath(story.ID), ".claude", "settings.json")}
	h, err := r.Read(nil, gd)
	if err != nil {
		t.Fatal(err)
	}
	var stderr bytes.Buffer
	if code := r.Answer(Hold(context.Background(), gd, asker, h.Call, 50*time.Millisecond), &stderr); code != 1 || !strings.Contains(stderr.String(), "No answer on ") {
		t.Errorf("testing: exit %d, stderr %q", code, stderr.String())
	}
	if _, err := repo.Transition(story, "acceptance-review", "alex", "", at); err != nil {
		t.Fatal(err)
	}
	want := fmt.Sprintf("%s is acceptance-review, not in progress, so .claude/settings.json was not written: a path flai protects is asked for only in an in-progress story's worktree", story.ID)
	if v := Hold(context.Background(), gd, asker, h.Call, 50*time.Millisecond); v.Outcome != Deny || v.Reason != want {
		t.Errorf("acceptance-review: %+v", v)
	}
}

// I-0358: the guard reads flai's command and subcommand as cobra's
// Command.Find finds them: before each, a flag with no = takes the next word
// unless it is one that takes no value, -- ends the flags, and --x=v or a
// cluster of shorthands takes nothing. The command's own flags join flai's at
// the subcommand.
func TestFlaiCommandReadsAsCobraFinds(t *testing.T) {
	cases := []struct {
		words    string
		cmd, sub string
	}{
		{"kluster deploy S-0001", "kluster", "deploy"},
		{"--by alex kluster deploy S-0001", "kluster", "deploy"},
		{"--reason x kluster deploy S-0001", "kluster", "deploy"},
		{"--wait 5m thread reply TH-0001", "thread", "reply"},
		{"--wait=5m kluster deploy S-0001", "kluster", "deploy"},
		{"--json kluster deploy S-0001", "kluster", "deploy"},
		{"-y kluster deploy S-0001", "kluster", "deploy"},
		{"-v --help kluster deploy", "kluster", "deploy"},
		{"-n 3 kluster deploy", "kluster", "deploy"},
		{"-yv kluster deploy", "kluster", "deploy"},
		{"kluster --wait 5m deploy S-0001", "kluster", "deploy"},
		{"kluster --job deploy S-0001", "kluster", "S-0001"},
		{"kluster --json deploy", "kluster", "deploy"},
		{"--config kluster thread reply", "thread", "reply"},
		{"-- kluster deploy", "", ""},
		{"kluster -- deploy", "kluster", ""},
		{"--by", "", ""},
		{"", "", ""},
	}
	for _, c := range cases {
		if cmd, sub := FlaiCommand(strings.Fields(c.words), flaiNoValue); cmd != c.cmd || sub != c.sub {
			t.Errorf("flai %s: %q %q, want %q %q", c.words, cmd, sub, c.cmd, c.sub)
		}
	}
	// a command's own flag that takes no value takes no word before its
	// subcommand, and another command's does
	tree := NoValue{"": flaiNoValue[""], "kluster": {"--job"}}
	for words, want := range map[string]string{"kluster --job deploy S-0001": "deploy", "thread --job reply TH-0001": "TH-0001"} {
		if _, sub := FlaiCommand(strings.Fields(words), tree); sub != want {
			t.Errorf("flai %s: %q, want %q", words, sub, want)
		}
	}
}

// I-0358: a flag that takes a value before flai's command takes its value
// with it, so the guard reads the command flai runs: the kluster rule refuses
// a deploy whatever flag stands before kluster, a served agent is refused
// another author after flai --wait 5m, and the planner's move to backlog is
// read past one.
func TestAFlagBeforeFlaisCommandTakesItsValue(t *testing.T) {
	agent := Guard{Commands: append(append([]string{}, g.Commands...), "kluster"), Story: "S-0001", Served: true}
	for _, line := range []string{
		"flai --by alex kluster deploy S-0001",
		"flai --reason x kluster deploy S-0001",
		"flai --json kluster deploy S-0001",
		"flai -y kluster deploy S-0001",
		"flai --wait=5m kluster deploy S-0001",
	} {
		if why := agent.Check(bash("", line)); !strings.Contains(why, "shared infrastructure on the operator's machine") {
			t.Errorf("%q: %q", line, why)
		}
	}
	if why := storysAgent.Check(bash("", "flai --wait 5m thread reply TH-0001 --by other")); !strings.Contains(why, "it names other as its author with --by") {
		t.Errorf("another author after --wait 5m: %q", why)
	}
	planner := Guard{Commands: g.Commands, Role: RolePlan}
	if why := planner.Check(bash("", "flai --reason x move T-0001 backlog")); why != "" {
		t.Errorf("the planner's move to backlog: %q", why)
	}
	if why := planner.Check(bash("", "flai --reason backlog move T-0001 review")); !strings.Contains(why, "backlog and no further") {
		t.Errorf("the planner's move to review: %q", why)
	}
}

// I-0426: the words after flai run with one of its commands are flai's
// arguments, so the word git among them, with more words after it, is not
// git run with a subcommand, for the planner, the analyzer, or a sub-agent.
// A git write in another simple command, after find -exec's ;, in a command
// substitution, or in what flai kluster exec runs is still refused.
func TestAFlaiCommandsArgumentGitIsNotAProgram(t *testing.T) {
	cmds := append(slices.Clone(g.Commands), "kluster")
	sub := Guard{Commands: cmds, ReadOnly: func(agentType string) bool { return agentType == "verifier" }}
	reads := []string{
		"flai doc search git push --json",
		"scripts/flai.sh doc search --heading git commit history",
		"flai board --json && flai show S-0001 --topic git --json",
	}
	for _, s := range []struct {
		name string
		gd   Guard
		who  string
	}{
		{"planner", itsPlanner, ""},
		{"analyzer", itsAnalyzer, ""},
		{"verifier", sub, "verifier"},
	} {
		for _, c := range reads {
			if why := s.gd.Check(bash(s.who, c)); why != "" {
				t.Errorf("the %s, %q refused: %s", s.name, c, why)
			}
		}
	}
	for _, c := range []string{
		"flai show S-0001; git push",
		"flai show S-0001 && git commit -m x",
		`find . -exec flai show {} \; -exec git commit -m x \;`,
		"flai show $(git commit -m x)",
		"flai kluster exec S-0001 -- git push",
		"flai kluster exec S-0001 -- flai move S-0001 done",
		"flai doc search x | xargs git rm",
	} {
		if why := sub.Check(bash("general-purpose", c)); !strings.Contains(why, "a sub-agent (general-purpose) cannot run") {
			t.Errorf("%q: %q", c, why)
		}
	}
}
