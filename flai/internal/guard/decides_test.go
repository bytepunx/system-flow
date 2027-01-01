package guard

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// decideLine and confirmLine are the two commands written plainly.
const (
	decideLine  = `flai thread decide TH-0001 --confirm --verdict "Build it." --class scope --reason "It comes first."`
	confirmLine = "flai thread confirm TH-0001"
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

// S-1136: both are found however the line gives them, and with the role or the
// mark of the delegate set on the line itself, for a story's agent, its
// sub-agent, and the orchestrator.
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
	scripts := map[string]string{"/tmp/confirm.sh": "#!/bin/sh\n" + confirmLine + "\n", "/tmp/decide.sh": "#!/bin/sh\nflai board\n" + decideLine + "\n"}
	for _, c := range classCallers(t, root) {
		if !slices.Contains([]string{"story's agent", "story's agent's sub-agent", "orchestrator"}, c.name) {
			continue
		}
		c.guard = withScripts(c.guard, scripts)
		c.guard.Root = root
		for _, sub := range []string{"confirm", "decide"} {
			for _, line := range lines {
				line = strings.ReplaceAll(line, "SUB", sub)
				v := Decide(c.guard, c.makes(shellCall(line)))
				if v.Outcome != Deny || !strings.Contains(v.Reason, "ADR-0433") && !strings.Contains(v.Reason, unreadThreadWords) {
					t.Errorf("%s: %s: %+v, want the refusal of a decision or a confirmation", c.name, line, v)
				}
			}
		}
	}
}

// S-1136: the rest of flai thread, and a line that only speaks of the two, are
// left to the other rules, for a story's agent, which writes on threads.
func TestAStorysAgentKeepsTheRestOfFlaiThread(t *testing.T) {
	root, _ := classProject(t, classManifest)
	agent := Guard{Commands: append(slices.Clone(g.Commands), "hostapi", "manifest"), Root: root, Story: "S-0001", Served: true}
	for _, line := range []string{
		"flai thread", "flai thread --help", "flai thread confirm --help", "flai thread decide -h",
		"flai thread list --json", "flai thread show $id", "for t in TH-1 TH-2; do flai thread show $t; done",
		`flai thread new "Which" "Should we confirm or decide?" --on S-0001`,
		`flai thread reply TH-0001 "I would confirm it: $(cat /tmp/x)" --recommend`, "flai thread resolve TH-0001",
		"flai thread list --json | jq -r '.[].id' | xargs -n1 flai thread show",
		"flai thread list --json | jq -r '.[].id' | xargs -I{} flai thread show {}",
		`git commit -m "fix: flai thread confirm says why"`, "grep -rn 'flai thread decide' docs", "flai $cmd --json",
		"flai hostapi threads.list", "flai hostapi",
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
