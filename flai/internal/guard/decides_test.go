package guard

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// decideLine, confirmLine, and overruleLine are the three commands written
// plainly.
const (
	decideLine   = `flai thread decide TH-0001 --confirm --verdict "Build it." --class scope --reason "It comes first."`
	confirmLine  = "flai thread confirm TH-0001"
	overruleLine = `flai thread overrule TH-0001 "Use the standard library."`
)

// S-1136, ADR-0433 §5: a decision is the delegate's alone. It decides by the
// MCP tool and by command in its own session; a story's agent, each other
// role with every permission it can have, a role a project defines, and every
// sub-agent, the delegate's among them, are refused both, with what to do
// instead; and the operator's own session is left to flai's own refusal.
func TestOnlyTheDelegateDecidesAThread(t *testing.T) {
	root, _ := classProject(t, classManifest)
	tool := Call{Kind: FlaiTool, Name: MCPPrefix + ThreadDecide, Tool: ThreadDecide, Args: Args{ID: "TH-0001"}}
	decided := false
	for _, c := range classCallers(t, root) {
		own := c.name == "delegate"
		decided = decided || own
		for _, call := range []Call{tool, shellCall(decideLine), shellCall("scripts/flai.sh --json thread decide --answer x TH-0001")} {
			v := Decide(c.guard, c.makes(call))
			if own {
				if v.Outcome != Allow {
					t.Errorf("the delegate's own %s %s: %q, want it let through", call.Name, call.Command, v.Reason)
				}
				continue
			}
			if v.Outcome != Deny || v.Needs != "" || !strings.Contains(v.Reason, c.who) || !strings.Contains(v.Reason, delegateDecides) || !strings.Contains(v.Reason, c.ask) {
				t.Errorf("%s: %s %s: %+v, want a refusal that says the delegate alone decides, and %s", c.name, call.Name, call.Command, v, c.ask)
			}
			if logged := c.name == "orchestrator"; logged != (v.Call != "") {
				t.Errorf("%s: %s %s: the refusal names the call %q", c.name, call.Name, call.Command, v.Call)
			}
		}
	}
	if !decided {
		t.Error("the delegate is not among the callers")
	}
	operator := Guard{Commands: append(slices.Clone(g.Commands), "hostapi"), Root: root}
	for _, call := range []Call{tool, shellCall(decideLine), shellCall(confirmLine), shellCall(`flai hostapi thread.confirm '{"id":"TH-0001"}'`)} {
		if v := Decide(operator, call); v.Outcome != Allow {
			t.Errorf("the operator's own %s %s: %q", call.Name, call.Command, v.Reason)
		}
	}
}

// S-1136, ADR-0090, ADR-0433 §5: a confirmation is the operator's alone. Every
// session flai serve starts, a story's agent and the delegate among them, and
// every sub-agent is refused it, by flai thread confirm and through flai
// hostapi, which confirms in the operator's name.
func TestNoSessionFlaiServeStartsConfirmsARecommendation(t *testing.T) {
	root, _ := classProject(t, classManifest)
	for _, c := range classCallers(t, root) {
		ask := c.ask
		if c.name == "delegate" {
			ask = "Call thread_decide with confirm true"
		}
		for _, line := range []string{confirmLine, "flai thread confirm --by alex TH-0001", `flai hostapi thread.confirm '{"id":"TH-0001"}'`, "flai hostapi --timing thread.confirm < /tmp/in.json"} {
			v := Decide(c.guard, c.makes(shellCall(line)))
			if v.Outcome != Deny || v.Needs != "" || !strings.Contains(v.Reason, c.who) || !strings.Contains(v.Reason, operatorsConfirm) || !strings.Contains(v.Reason, ask) {
				t.Errorf("%s: %s: %+v, want a refusal that says a confirmation is the operator's, and %s", c.name, line, v, ask)
			}
		}
	}
}

// S-1140, ADR-0433 §10: an overrule is the operator's alone. Every session flai
// serve starts and every sub-agent is refused it, by command, as a dry run, and
// through flai hostapi, whatever its role or permissions, in a project that has
// no role file of its own for the delegate; each reads the ledger both ways;
// and the operator's own session overrules.
func TestNoSessionFlaiServeStartsOverrulesADecision(t *testing.T) {
	root, _ := classProject(t, classManifest)
	overrules := []string{overruleLine, overruleLine + " --dry-run", "scripts/flai.sh --json thread overrule --by alex TH-0001 x", `flai hostapi thread.overrule '{"id":"TH-0001"}'`, "flai hostapi --timing thread.overrule < /tmp/in.json"}
	reads := []string{"flai ledger", "flai ledger TH-0001", "flai ledger --json", "flai hostapi ledger.get", "flai hostapi --timing ledger.get '{}'", "flai thread overrule --help"}
	callers := classCallers(t, root)
	// a role file that names the overrule, which flai check refuses, opens it
	// to no one
	granted := delegating(root)
	granted.Commands = append(granted.Commands, "ledger")
	granted.RoleFile = builtInFile(t, "delegate", "  - flai thread decide\n", "  - flai thread decide\n  - flai thread overrule\n")
	callers = append(callers, classCaller{name: "delegate", guard: granted, who: "the role delegate"})
	for _, c := range callers {
		c.guard.Commands = append(c.guard.Commands, "ledger")
		instead := askOverrule
		switch {
		case c.sub:
			instead = tellOverrule
		case c.name == "delegate":
			instead = logOverrule
		}
		for _, line := range overrules {
			v := Decide(c.guard, c.makes(shellCall(line)))
			if v.Outcome != Deny || v.Needs != "" || !strings.Contains(v.Reason, c.who+" cannot run ") || !strings.HasSuffix(v.Reason, ": "+operatorsOverrule+". "+instead) {
				t.Errorf("%s: %s: %+v, want a refusal that says an overrule is the operator's, and %s", c.name, line, v, instead)
			}
			if logged := c.name == "orchestrator"; logged != (v.Call != "") {
				t.Errorf("%s: %s: the refusal names the call %q", c.name, line, v.Call)
			}
		}
		for _, line := range reads {
			if v := Decide(c.guard, c.makes(shellCall(line))); v.Outcome != Allow {
				t.Errorf("%s: %s: %q", c.name, line, v.Reason)
			}
		}
	}
	operator := Guard{Commands: append(slices.Clone(g.Commands), "hostapi", "ledger"), Root: root}
	for _, line := range append(overrules, reads...) {
		if v := Decide(operator, shellCall(line)); v.Outcome != Allow {
			t.Errorf("the operator's own %s: %q", line, v.Reason)
		}
	}
}

// S-1140: on both harnesses the hook's own input is refused an overrule, by
// command and through the host API, in the same words.
func TestBothHarnessesRefuseAnOverrule(t *testing.T) {
	root, _ := classProject(t, classManifest)
	agent := Guard{Commands: append(slices.Clone(g.Commands), "hostapi"), Root: root, Story: "S-0001", Served: true}
	for _, line := range []string{"flai thread overrule TH-0001 x", "flai hostapi thread.overrule"} {
		want := fmt.Sprintf("the story's agent cannot run %q: %s. %s", line, operatorsOverrule, askOverrule)
		for harness, in := range map[string]map[string]any{
			ClaudeCode: {"tool_name": "Bash", "tool_input": map[string]any{"command": line}},
			OpenCode:   {"tool": "bash", "args": map[string]any{"command": line}},
		} {
			raw, err := json.Marshal(in)
			if err != nil {
				t.Fatal(err)
			}
			r, _ := ReaderFor(harness)
			h, err := r.Read(raw, agent)
			if err != nil {
				t.Fatalf("%s: %v", raw, err)
			}
			calls := h.Calls()
			for i := range calls {
				calls[i].Story = "S-0001"
			}
			if v := DecideAll(agent, calls); v.Outcome != Deny || v.Reason != want {
				t.Errorf("%s: %s: %+v, want %q", harness, line, v, want)
			}
		}
	}
}

// S-1136, S-1140: each of the three is found however the line gives it, and
// with the role or the mark of the delegate set or unset on the line itself,
// for a story's agent, its sub-agent, and the orchestrator.
func TestADecisionIsFoundHoweverTheLineGivesIt(t *testing.T) {
	root, _ := classProject(t, classManifest)
	// SUB is the subcommand; each line runs it, or may
	lines := []string{
		"flai thread list && flai thread SUB TH-0001",
		"flai thread show TH-0001; scripts/flai.sh --config c.json thread --json SUB TH-0001",
		"cd /tmp && ~/.flai/bin/flai thread SUB TH-0001 | cat",
		"env FLAI_AGENT=delegate timeout 5 flai thread SUB TH-0001",
		"FLAI_ROLE=decide FLAI_STARTED_BY=flai-serve flai thread SUB TH-0001",
		"export FLAI_ROLE=decide FLAI_STARTED_BY=flai-serve; flai thread SUB TH-0001",
		"env -u FLAI_ROLE -u FLAI_STORY -u FLAI_STARTED_BY flai thread SUB TH-0001",
		"unset FLAI_STORY FLAI_STARTED_BY && flai thread SUB TH-0001",
		"bash -c 'flai thread SUB TH-0001'",
		`bash -c "cd /w; eval 'flai thread SUB TH-0001'"`,
		"bash <<EOF\nflai thread SUB TH-0001\nEOF",
		"echo 'flai thread SUB TH-0001' | sh",
		"bash /tmp/SUB.sh",
		"source /tmp/SUB.sh",
		`x="$(flai thread SUB TH-0001)"`,
		"if true; then flai thread SUB TH-0001; fi",
		"for t in TH-0001; do flai thread SUB $t; done",
		"echo TH-0001 | xargs flai thread SUB",
		"echo TH-0001 | xargs -I{} flai thread SUB {}",
		"find wip/threads -name 'TH-0001*' -exec flai thread SUB TH-0001 ;",
		// the shell, or xargs, makes the word
		"v=SUB; flai thread $v TH-0001",
		"flai thread $VERB TH-0001 # SUB",
		`flai thread "$(echo SUB)" TH-0001`,
		"flai thread {SUB,show} TH-0001",
		"for v in SUB; do flai thread $v TH-0001; done",
		"c=thread; flai $c SUB TH-0001",
		"go run ./flai $c SUB TH-0001",
		"git bisect run flai $c SUB TH-0001",
		"git submodule foreach flai $c SUB TH-0001",
		"find . -name x -exec flai $c SUB TH-0001 ;",
		"flai $C SUB TH-0001",
		"f=flai; $f thread SUB TH-0001",
		"$FLAI thread SUB TH-0001",
		"$(which flai) thread SUB TH-0001",
		`"$(which flai)" thread SUB TH-0001`,
		"echo SUB TH-0001 | xargs flai thread",
		"echo SUB | xargs -I{} flai thread {} TH-0001",
		"echo SUB | xargs -I% flai thread % TH-0001",
		"echo SUB | xargs -I show flai thread show TH-0001",
		"echo SUB | xargs -I{} sh -c 'flai thread {} TH-0001'",
	}
	// the same through the host API, which has a method for two of them
	methods := []string{
		"flai board && flai hostapi thread.SUB '{}'",
		"env -u FLAI_ROLE -u FLAI_STORY -u FLAI_STARTED_BY timeout 5 flai hostapi thread.SUB",
		"bash -c 'flai hostapi --timing thread.SUB'",
		"m=thread.SUB; flai hostapi $m '{}'",
		"flai hostapi thread.$SUB '{}'",
		"$FLAI hostapi thread.SUB '{}'",
		`"$(which flai)" hostapi --timing thread.SUB '{}'`,
		"echo thread.SUB | xargs flai hostapi",
		"echo '{}' | xargs flai hostapi thread.SUB",
	}
	scripts := map[string]string{"/tmp/confirm.sh": "#!/bin/sh\n" + confirmLine + "\n", "/tmp/decide.sh": "#!/bin/sh\nflai board\n" + decideLine + "\n", "/tmp/overrule.sh": "#!/bin/sh\nflai board\n" + overruleLine + "\n"}
	for _, c := range classCallers(t, root) {
		if !slices.Contains([]string{"story's agent", "story's agent's sub-agent", "orchestrator"}, c.name) {
			continue
		}
		c.guard = withScripts(c.guard, scripts)
		c.guard.Root = root
		for _, sub := range []string{"confirm", "decide", "overrule"} {
			forms := lines
			if sub != "decide" {
				forms = slices.Concat(lines, methods)
			}
			for _, line := range forms {
				line = strings.ReplaceAll(line, "SUB", sub)
				v := Decide(c.guard, c.makes(shellCall(line)))
				if v.Outcome != Deny || !strings.Contains(v.Reason, "ADR-0433") && !strings.Contains(v.Reason, unreadThreadWords) {
					t.Errorf("%s: %s: %+v, want the refusal of a decision, a confirmation, or an overrule", c.name, line, v)
				}
			}
		}
	}
}

// S-1136: the rest of flai thread, and a line that only speaks of the three, are
// left to the other rules, for a story's agent, which writes on threads.
func TestAStorysAgentKeepsTheRestOfFlaiThread(t *testing.T) {
	root, _ := classProject(t, classManifest)
	agent := Guard{Commands: append(slices.Clone(g.Commands), "hostapi", "manifest"), Root: root, Story: "S-0001", Served: true}
	for _, line := range []string{
		"flai thread", "flai thread --help", "flai thread confirm --help", "flai thread decide -h", "flai thread overrule -h",
		"flai thread list --json", "flai thread show $id", "for t in TH-1 TH-2; do flai thread show $t; done",
		`flai thread new "Which" "Should we confirm or decide?" --on S-0001`,
		`flai thread reply TH-0001 "I would confirm it: $(cat /tmp/x)" --recommend`, "flai thread resolve TH-0001",
		"flai thread list --json | jq -r '.[].id' | xargs -n1 flai thread show",
		"flai thread list --json | jq -r '.[].id' | xargs -I{} flai thread show {}",
		`git commit -m "fix: flai thread confirm says why"`, "grep -rn 'flai thread decide' docs", "flai $cmd --json",
		"flai hostapi threads.list", "flai hostapi", "flai thread reply TH-0001 'I would overrule it, with flai thread overrule.'", "grep -rn overrule flai docs/users/*.md",
		// the folder flai, given to a program that runs no flai
		"grep -rn confirm flai docs/users/*.md", "git grep -n decide -- flai '*.go'", "find flai $dir -name confirm",
	} {
		if v := Decide(agent, Call{Story: "S-0001", Kind: Shell, Name: "Bash", Command: line}); v.Outcome != Allow {
			t.Errorf("%s: %q", line, v.Reason)
		}
	}
}

// S-1136, ADR-0433: the delegate decides by command in the main checkout's
// root alone, where the threads of its own project are, and with the words of
// the command written out; with no project read it decides by the tool, and
// with a role file that does not parse, or one that lists no decision, it
// decides nothing.
func TestTheDelegatesDecisionIsHeldToItsProjectAndItsFile(t *testing.T) {
	root := t.TempDir()
	own := delegating(root)
	for _, tc := range [][2]string{
		{"cd " + root + " && " + decideLine, ""},
		{"cd /other && " + decideLine, ownThreads},
		{"cd " + filepath.Join(root, "x") + ";" + decideLine, ownThreads},
		{"FLAI_AGENT=alex " + decideLine, delegateConfig},
		{decideLine + " --config /tmp/c.json", delegateConfig},
		{"flai thread decide TH-0001 --answer $ANSWER", "the shell may make other words of"},
		{`flai thread decide TH-0001 --answer "$(cat)"`, "the line substitutes a command's output"},
		{"flai thread $VERB TH-0001", unreadThreadWords},
	} {
		line, why := tc[0], tc[1]
		v := Decide(own, delegateShell(line))
		if (why == "") != (v.Outcome == Allow) || !strings.Contains(v.Reason, why) {
			t.Errorf("%s: %+v, want %q", line, v, why)
		}
	}
	nowhere := own
	nowhere.Root = ""
	if v := Decide(nowhere, delegateShell(decideLine)); v.Outcome != Deny || !strings.Contains(v.Reason, "use the flai MCP tool thread_decide") {
		t.Errorf("with no project: %+v", v)
	}
	tool := delegateTool(ThreadDecide, Args{ID: "TH-0001"})
	if v := Decide(nowhere, tool); v.Outcome != Allow {
		t.Errorf("with no project, the tool: %q", v.Reason)
	}
	broken := own
	broken.RoleProblem = "design/workflows/roles/delegate.md does not parse; run flai check"
	silent := own
	silent.RoleFile = builtInFile(t, "delegate", "  - thread_decide\n", "", "  - flai thread decide\n", "", "mcp__flai__thread_decide, ", "")
	for _, call := range []Call{tool, delegateShell(decideLine)} {
		if v := Decide(broken, call); v.Outcome != Deny || !strings.Contains(v.Reason, "does not parse; run flai check") {
			t.Errorf("with a file that does not parse, %s%s: %+v", call.Tool, call.Command, v)
		}
		if v := Decide(silent, call); v.Outcome != Deny || !strings.Contains(v.Reason, noSuchCall) {
			t.Errorf("with a file that lists no decision, %s%s: %+v", call.Tool, call.Command, v)
		}
	}
}
