package cmd

import (
	"encoding/json"
	"log/slog"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/config"
	"github.com/bytepunx/system-flow/flai/internal/guard"
	"github.com/bytepunx/system-flow/flai/internal/roles"
)

// S-1136, ADR-0433 §5: flai guard keeps deciding to the delegate and confirming
// to the operator, against flai's own command tree, by command, by tool, and
// through flai hostapi, in the sessions flai serve starts.
func TestGuardKeepsDecidingToTheDelegateAndConfirmingToTheOperator(t *testing.T) {
	t.Setenv("CLAUDE_PROJECT_DIR", "")
	root := guardedProject(t, nil, "")
	bash := func(line string) string { return hookedCall(t, "Bash", map[string]any{"command": line}, "") }
	decisions := []string{
		bash(`flai thread list && flai thread decide TH-1 --confirm --verdict x --class scope --reason x`),
		hookedCall(t, "mcp__flai__thread_decide", map[string]any{"id": "TH-1", "confirm": true}, ""),
	}
	confirmations := []string{bash("flai thread confirm TH-1"), bash(`flai hostapi thread.confirm '{"id":"TH-1"}'`)}
	for _, s := range []struct{ name, role, story, mark string }{
		{"the story's agent", "", "S-0001", guard.StartedByServe},
		{"the planner", guard.RolePlan, "", guard.StartedByServe},
		{"the orchestrator", guard.RoleOrchestrate, "", guard.StartedByServe},
		{"the analyzer", guard.RoleAnalyze, "", guard.StartedByServe},
		{"the curator", guard.RoleCurate, "", guard.StartedByServe},
		{"the delegate", guard.RoleDecide, "", guard.StartedByServe},
		{"another session of flai serve's", "", "", guard.StartedByServe},
		{"the operator", "", "", ""},
	} {
		t.Setenv("FLAI_ROLE", s.role)
		t.Setenv("FLAI_STORY", s.story)
		t.Setenv(guard.StartedByEnv, s.mark)
		judge := func(in, says string, passes bool) {
			t.Helper()
			_, errOut, code := runStdin(t, root, in, "guard")
			if passes && (code != 0 || errOut != "") || !passes && (code != 2 || !strings.Contains(errOut, says)) {
				t.Errorf("%s: %s: code %d, %q", s.name, in, code, errOut)
			}
		}
		for _, in := range decisions {
			judge(in, "only the delegate decides a thread in the operator's place", s.role == guard.RoleDecide || s.mark == "")
		}
		for _, in := range confirmations {
			judge(in, "confirming a recommendation is the operator's alone", s.mark == "")
		}
	}
}

// S-1136, S-1140: of flai thread's subcommands the rule holds decide, confirm,
// and overrule alone, so that one added to the command is judged by the other
// rules and not taken for a word the shell made.
func TestGuardKnowsFlaiThreadsSubcommands(t *testing.T) {
	a := &app{log: slog.New(slog.DiscardHandler)}
	gd := guard.Guard{Commands: []string{"thread"}, Story: "S-0001", Served: true}
	held := 0
	for _, c := range newThreadCmd(a).Commands() {
		v := guard.Decide(gd, guard.Call{Story: "S-0001", Kind: guard.Shell, Command: "flai thread " + c.Name() + " TH-1"})
		own := c.Name() == "decide" || c.Name() == "confirm" || c.Name() == "overrule"
		if own {
			held++
		}
		if own != (v.Outcome == guard.Deny) {
			t.Errorf("a story's agent's flai thread %s: %+v", c.Name(), v)
		}
	}
	if held != 3 {
		t.Errorf("flai thread has %d of decide, confirm, and overrule, want all", held)
	}
}

// S-1136, ADR-0413: over HTTP the delegate's run, known by its credential,
// decides a thread, and the run of every other role is refused in the guard's
// words and writes nothing.
func TestMCPOverHTTPLetsTheDelegatesRunAloneDecide(t *testing.T) {
	t.Parallel()
	lab := newJudgedLab(t)
	actionsOn(t, config.AllProjects, "delegate")
	var th struct {
		ID      string `json:"id"`
		Status  string `json:"status"`
		Entries []struct {
			Author   string         `json:"author"`
			Decision map[string]any `json:"decision"`
		} `json:"entry_list"`
	}
	asked := lab.done("agent-S-0001", "thread_open", map[string]any{"on": "S-0001", "title": "Which first", "text": "Which one first?"})
	if err := json.Unmarshal([]byte(asked), &th); err != nil || th.ID == "" {
		t.Fatalf("thread_open: %s, %v", asked, err)
	}
	decision := map[string]any{"id": th.ID, "answer": "The CLI.", "verdict": "The CLI first.", "classes": []string{"routine"}, "reason": "The dashboard reads it."}
	before := lab.wip()
	for _, who := range []string{"agent-S-0001", "planner-S-0001", "orchestrator", "analyzer", "curator", "triager", "merger", "assistant-c1"} {
		if got := lab.call(who, "thread_decide", decision); !strings.HasPrefix(got, "error: ") || !strings.Contains(got, " cannot call thread_decide: only the delegate decides a thread in the operator's place") {
			t.Errorf("%s: %s", who, got)
		}
	}
	for path, text := range lab.wip() {
		if before[path] != text {
			t.Errorf("a refused call changed %s:\n%s", path, text)
		}
	}
	got := lab.done(roles.Delegate, "thread_decide", decision)
	if err := json.Unmarshal([]byte(got), &th); err != nil || th.Status != "answered" || len(th.Entries) != 2 {
		t.Fatalf("the delegate's decision: %s, %v", got, err)
	}
	if e := th.Entries[1]; e.Author != roles.Delegate || e.Decision["verdict"] != "The CLI first." {
		t.Errorf("the decision reads %+v", e)
	}
}
