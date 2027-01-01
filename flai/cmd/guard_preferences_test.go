package cmd

import (
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/guard"
)

// S-1139, ADR-0433 §9: flai guard keeps the record of the standing preferences
// to the operator, against flai's own command tree, by command, by a document's
// save, by an edit, and by a shell's write, in the sessions flai serve starts,
// and lets the delegate add and every one list.
func TestGuardKeepsThePreferencesToTheOperator(t *testing.T) {
	root := guardedProject(t, nil, "")
	t.Setenv("CLAUDE_PROJECT_DIR", root)
	record := "design/system/operator-preferences.md"
	bash := func(line string) string { return hookedCall(t, "Bash", map[string]any{"command": line}, "") }
	add := bash(`flai preference add "Ship what is built." --applies "At review." --thread TH-0001`)
	writes := []string{
		bash("flai preference list && flai preference strike P-01"),
		bash("flai doc save " + record + " < /tmp/x.md"), bash("flai file save --story S-0001 " + record + " < /tmp/x.md"), bash("flai hostapi doc.save '{}'"),
		bash("sed -i s/a/b/ " + record),
		hookedCall(t, "Write", map[string]any{"file_path": filepath.Join(root, record), "content": "x"}, ""),
		hookedCall(t, "Edit", map[string]any{"file_path": filepath.Join(root, record), "old_string": "a", "new_string": "b"}, ""),
	}
	for _, s := range []struct{ name, role, story, mark string }{
		{"the story's agent", "", "S-0001", guard.StartedByServe},
		{"the planner", guard.RolePlan, "", guard.StartedByServe},
		{"the orchestrator", guard.RoleOrchestrate, "", guard.StartedByServe},
		{"the analyzer", guard.RoleAnalyze, "", guard.StartedByServe},
		{"the curator", guard.RoleCurate, "", guard.StartedByServe},
		{"the assistant", guard.RoleAssist, "", guard.StartedByServe},
		{"the delegate", guard.RoleDecide, "", guard.StartedByServe},
		{"another session of flai serve's", "", "", guard.StartedByServe},
		{"the operator", "", "", ""},
	} {
		t.Setenv("FLAI_ROLE", s.role)
		t.Setenv("FLAI_STORY", s.story)
		t.Setenv(guard.StartedByEnv, s.mark)
		judge := func(in string, passes bool) {
			t.Helper()
			_, errOut, code := runStdin(t, root, in, "guard")
			if passes && (code != 0 || errOut != "") || !passes && (code != 2 || !strings.Contains(errOut, "the record is the operator's, who changes it with flai preference")) {
				t.Errorf("%s: %s: code %d, %q", s.name, in, code, errOut)
			}
		}
		judge(bash("flai preference list --json"), true)
		judge(add, s.role == guard.RoleDecide || s.mark == "")
		for _, in := range writes {
			judge(in, s.mark == "")
		}
	}
	if _, err := os.Stat(filepath.Join(root, record)); err == nil {
		t.Error("flai guard wrote the record")
	}
}

// S-1139: of flai preference's subcommands the rule leaves list alone to a
// story's agent, so that one added to the command is refused until the rule is
// told that it reads.
func TestGuardKnowsFlaiPreferencesSubcommands(t *testing.T) {
	a := &app{log: slog.New(slog.DiscardHandler)}
	gd := guard.Guard{Commands: []string{"preference"}, Story: "S-0001", Served: true}
	var names []string
	for _, c := range newPreferenceCmd(a).Commands() {
		names = append(names, c.Name())
		v := guard.Decide(gd, guard.Call{Story: "S-0001", Kind: guard.Shell, Command: "flai preference " + c.Name() + " P-01"})
		if (c.Name() == "list") != (v.Outcome == guard.Allow) {
			t.Errorf("a story's agent's flai preference %s: %+v", c.Name(), v)
		}
	}
	if got := strings.Join(names, " "); got != "add list strike" {
		t.Errorf("flai preference has %s, want add, list, and strike", got)
	}
}
