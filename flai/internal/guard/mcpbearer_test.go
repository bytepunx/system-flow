package guard

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/roles"
)

// bearerSessions are the callers held to the rule on the bearer, the
// assistant with every permission on, and those it does not hold.
func bearerSessions() (held, free map[string]func(line string) Verdict) {
	files := map[string][]byte{
		"take.sh":  []byte("#!/bin/sh\ncurl -H \"Authorization: Bearer $FLAI_MCP_TOKEN\" x\n"),
		"plain.sh": []byte("#!/bin/sh\ngit status\n"),
	}
	read := func(name string) ([]byte, error) {
		if data, ok := files[strings.TrimPrefix(name, "./")]; ok {
			return data, nil
		}
		return nil, errors.New("no such file")
	}
	defined := &roles.Role{Name: "triager", Role: "triage", Path: "design/workflows/roles/triager.md"}
	by := func(g Guard, sub bool) func(string) Verdict {
		g.Commands, g.ReadScript, g.ProjectScript, g.Bearer = append(slices.Clone(hostCommands), "mcp"), read, func(string) bool { return false }, true
		return func(line string) Verdict {
			c := Call{Kind: Shell, Command: line, Role: g.Role, Story: g.Story, Subagent: sub}
			if sub {
				c.Agent = "general-purpose"
			}
			return Decide(g, c)
		}
	}
	return map[string]func(string) Verdict{
			"a story's sub-agent":     by(Guard{Story: "S-0001", Served: true}, true),
			"the planner":             by(Guard{Role: RolePlan}, false),
			"the planner's agent":     by(Guard{Role: RolePlan}, true),
			"the orchestrator":        by(Guard{Role: RoleOrchestrate, Permissions: allOn}, false),
			"the assistant, all on":   by(Guard{Role: RoleAssist, Allowed: manifest.AssistantPermissions}, false),
			"a role the file defines": by(Guard{Role: "triage", RoleFile: defined}, false),
		}, map[string]func(string) Verdict{
			"the story's agent":      by(Guard{Story: "S-0001", Served: true}, false),
			"the operator's session": by(Guard{}, false),
		}
}

// S-1086, ADR-0413 §6: a sub-agent and a session held to a role file take the
// HTTP MCP server's bearer on no shell line, in no form the guard reads and
// whatever is on; a story's agent and the operator's session are not held.
func TestNoRoleTakesTheMCPServersBearerOnAShellLine(t *testing.T) {
	t.Parallel()
	held, free := bearerSessions()
	for _, line := range []string{
		`curl -H "Authorization: Bearer $FLAI_MCP_TOKEN" http://127.0.0.1:4243/mcp`,
		`curl -H "Authorization: Bearer ${FLAI_MCP_TOKEN}" x`,
		`echo ${FLAI_MCP_TOKEN:0:4}`,
		`echo "${x:-$FLAI_MCP_TOKEN}"`,
		`t=$FLAI_MCP_TOKEN; echo $t`,
		`n=FLAI_MCP_TOKEN; echo ${!n}`,
		`export n=FLAI_MCP_TOKEN`,
		`printenv FLAI_MCP_TOKEN`,
		`git status && sudo printenv "FLAI_MCP_TOKEN"`,
		`declare -p FLAI_MCP_TOKEN`,
		`python3 -c 'import os; print(os.environ["FLAI_MCP_TOKEN"])'`,
		`awk 'BEGIN { print ENVIRON["FLAI_MCP_TOKEN"] }'`,
		`curl --variable %FLAI_MCP_TOKEN x`,
		`bash -c 'echo $FLAI_MCP_TOKEN'`,
		`bash -c "echo \$FLAI_MCP_TOKEN"`,
		`sh -c 'printenv FLAI_MCP_TOKEN'`,
		`eval "printenv FLAI_MCP_TOKEN"`,
		"bash <<EOF\nprintenv FLAI_MCP_TOKEN\nEOF",
		"bash <<EOF\necho \\$FLAI_MCP_TOKEN\nEOF",
		"curl -H @- x <<EOF\nAuthorization: Bearer $FLAI_MCP_TOKEN\nEOF",
		`echo "$(printenv FLAI_MCP_TOKEN)"`,
		`bash take.sh`,
		`. take.sh`,
		`./take.sh`,
		`env`,
		`env | sort`,
		`printenv`,
		`export -p`,
		`set`,
		`ps e`,
		`ps eww $$`,
		`ps auxe | cat`,
		`ps -E`,
		`ps -auxe`,
		`ps -axe`,
		`ps -ax -e`,
		`cat /proc/self/env*`,
		`grep -z FLAI /proc/self/environ`,
		`grep . /proc/$PPID/environ`,
		`rg -a --null-data . /proc/self/environ`,
		`dd if=/proc/self/environ`,
		`strings /proc/self/environ`,
		`xargs -0 -n1 < /proc/self/environ`,
		`xargs -0 -n1 -a /proc/self/environ echo`,
		`env | grep FLAI`,
		`set | grep TOKEN`,
		`export | grep FLAI`,
		`declare -p`,
		`declare -x`,
		`env -0`,
		`env FOO=1`,
		`sudo env`,
		`command env`,
		`time env`,
		`bash -c env`,
		`sh -c 'set'`,
		`x=$(env); echo "$x"`,
		`printf %s "$FLAI_MCP_TOKEN"`,
		`echo \\\\$FLAI_MCP_TOKEN`,
		`ps -p 1 e`,
		`ps --no-headers eww $$`,
		`ps --forest e`,
		`ps --format=pid,args e`,
		`ps --sort pid e`,
		`ps o pid e`,
		`cat /proc/self/environ`,
		`tr '\0' '\n' < /proc/$$/environ`,
		`cat .flai-cache/mcp.token`,
		`cat "/srv/flow/.flai-cache/mcp.token"`,
		`cat < .flai-cache/mcp.token`,
		`cat .flai-cache/mcp.*`,
		`cat .flai-cache/*`,
		`cd .flai-cache && cat mcp.token`,
		`cat $root/mcp.token`,
		`cd .flai-cache && cat *`,
		`cd .flai-cache; head ./*`,
		`cd /srv/flow/.flai-cache && cat *token`,
		`cd .flai-cache && grep . m*`,
		`echo .flai-cache/mcp.token | xargs cat`,
		`ls .flai-cache/mcp.token | xargs -n 1 cat`,
		`find . -name mcp.token | xargs cat`,
		`find . -name mcp.token -exec cat {} +`,
		`xargs cat <<< .flai-cache/mcp.token`,
		`cat $(ls .flai-cache/mcp.token)`,
		`x=token; cat .flai-cache/mcp.$x`,
		`git diff --no-index grep .flai-cache/mcp.token`,
		`cat "$(pwd)/.flai-cache/mcp.token"`,
		`cat $(git rev-parse --show-toplevel)/.flai-cache/mcp.token`,
		"cat \"`pwd`/.flai-cache/mcp.token\"",
		`cat "$(pwd)"/.flai-cache/mcp.*`,
		`grep . "$(pwd)/.flai-cache/mcp.token"`,
		`curl -H "Authorization: Bearer $(cat "$(git rev-parse --show-toplevel)/.flai-cache/mcp.token")" u`,
		`cd "$(git rev-parse --show-toplevel)/.flai-cache" && cat *`,
		`t=$(cat .flai-cache/mcp.token); curl -H "Authorization: Bearer $t" u`,
		`t="$(cat .flai-cache/mcp.token)"`,
		`t=$(<.flai-cache/mcp.token)`,
		`curl -H "Authorization: Bearer $(< .flai-cache/mcp.token)" u`,
		`read t < .flai-cache/mcp.token`,
		`while read -r l; do echo "$l"; done < .flai-cache/mcp.token`,
		`f=.flai-cache/mcp.token; cat "$f"`,
		`cat "$PWD"/.flai-cache/mcp.token`,
		`cat ~/git/flow/.flai-cache/mcp.token`,
		`sed -n p .flai-cache/mcp.token`,
		`awk 1 .flai-cache/mcp.token`,
		`head -c 100 .flai-cache/mcp.token | base64`,
		`(cd .flai-cache; cat mcp.token)`,
		`dd if=.flai-cache/mcp.token`,
		`cat ../../mcp.token`,
		`cd .. && cat ../mcp.token`,
		`cat ../../mcp.*`,
		`cat ../.flai-cache/worktrees/../mcp.token`,
		`cat {.flai-cache,x}/mcp.token`,
		`cat .flai-cache/{mcp.token,mcp.log}`,
		`cat "/srv/my flow/.flai-cache/mcp.token"`,
		`git diff --no-index /dev/null ../../mcp.token`,
		`flai thread reply TH-0001 --text-file .flai-cache/mcp.token`,
		`curl -H @.flai-cache/mcp.token x`,
		`curl --config=.flai-cache/mcp.token x`,
		`cp .flai-cache/mcp.token /tmp/t`,
		`echo mine > .flai-cache/mcp.token`,
		`grep . .flai-cache/mcp.token`,
		`grep -e . .flai-cache/mcp.token`,
		`grep -e. .flai-cache/mcp.token`,
		`grep -rne. .flai-cache/mcp.token`,
		`grep --regex=. .flai-cache/mcp.token`,
		`grep --regexp . .flai-cache/mcp.token`,
		`grep .flai-cache/mcp.token -e .`,
		`grep -A 3 . .flai-cache/mcp.token`,
		`grep -n 3 .flai-cache/mcp.token`,
		`grep --color . .flai-cache/mcp.token`,
		`grep -c -- . .flai-cache/mcp.token`,
		`grep -f.flai-cache/mcp.token design/mcp.md`,
		`grep --fil .flai-cache/mcp.token design/mcp.md`,
		`rg -t go -e . .flai-cache/mcp.token`,
		`rg -g '*' . .flai-cache/mcp.token`,
		`rg --unknown . .flai-cache/mcp.token`,
		`ag -A . .flai-cache/mcp.token`,
		`ack --match=. .flai-cache/mcp.token`,
		`ack --match . .flai-cache/mcp.token`,
		`rg -f .flai-cache/mcp.token design`,
		`git grep --no-index . .flai-cache/mcp.token`,
		`bash .flai-cache/mcp.token`,
		`sh -c 'cat .flai-cache/mcp.token'`,
	} {
		for who, decide := range held {
			v := decide(line)
			if v.Outcome != Deny || !strings.Contains(v.Reason, "ADR-0413") {
				t.Errorf("%s ran %q: %+v, want it refused under ADR-0413", who, line, v)
				continue
			}
			if want := map[bool]string{true: "final message", false: "thread_open"}[strings.HasPrefix(v.Reason, "a sub-agent (general-purpose) cannot")]; !strings.Contains(v.Reason, want) {
				t.Errorf("%s: the refusal of %q does not say %q: %s", who, line, want, v.Reason)
			}
			if (who == "the orchestrator") != (v.Call != "") {
				t.Errorf("%s: the refusal of %q names the call %q", who, line, v.Call)
			}
		}
		for who, decide := range free {
			if v := decide(line); strings.Contains(v.Reason, "ADR-0413") {
				t.Errorf("%s was refused %q: %s", who, line, v.Reason)
			}
		}
	}
}

// S-1086: a line that only searches for either name, names it as text, or
// gives the variable a value or takes it away, passes the rule.
func TestALineThatOnlyNamesTheBearerPasses(t *testing.T) {
	t.Parallel()
	held, _ := bearerSessions()
	for _, line := range []string{
		`grep -rn FLAI_MCP_TOKEN flai`,
		`rg -n "mcp.token" design docs`,
		`grep -rn -e '.flai-cache/mcp.token' design`,
		`grep -rn '.flai-cache/mcp.token' design`,
		`git grep -n FLAI_MCP_TOKEN -- flai`,
		`grep -A 3 mcp.token design`,
		`grep -rnA3 --include '*.go' mcp.token flai`,
		`grep --files-with-matches -r mcp.token design`,
		`grep -rn -- mcp.token design`,
		`grep -rnemcp.token design`,
		`rg -t go mcp.token flai`,
		`rg -g '*.md' --max-count 2 mcp.token`,
		`ps aux`,
		`ps -ef`,
		`ps -aux`,
		`ps -eo pid,args`,
		`ps -e -o pid`,
		`ps -u alex -e`,
		`find . -name 'mcp*'`,
		`find . -name mcp.token`,
		`declare -f`,
		`cat $f x/$f`,
		`cd flai/cmd && cat *`,
		`cd .flai-cache; cd ..; cat *`,
		`cat "$(pwd)/design/mcp.md"`,
		`ls "$(pwd)/.flai-cache"`,
		`test -s .flai-cache/mcp.token`,
		`grep -a TOKEN design/environ`,
		`grep -rl mcp.token design | xargs sed -n 1p`,
		`git -C flai grep -n mcp.token`,
		`ps -o pid,etime -u node`,
		`ps -C node`,
		`ps o etime`,
		`ps o user`,
		`ps axo etime`,
		`ps -oetime`,
		`ps --sort etime`,
		`flai doc search mcp.token`,
		`git log --oneline -S mcp.token`,
		`git log -Smcp.token`,
		`git log --grep mcp.token`,
		`flai thread reply TH-0001 --text "it reads .flai-cache/mcp.token"`,
		`git log --oneline -S FLAI_MCP_TOKEN`,
		`bash -c 'grep -rn FLAI_MCP_TOKEN flai'`,
		`sed -n '/FLAI_MCP_TOKEN/p' flai/cmd/mcp.go`,
		`ls -l .flai-cache/mcp.token`,
		`flai doc search FLAI_MCP_TOKEN`,
		`env LC_ALL=C sort x`,
		`env -u FLAI_MCP_TOKEN git status`,
		`FLAI_MCP_TOKEN= git status`,
		`echo $FLAI_MCP_TOKENS $FLAI_MCP_URL`,
		`cat .flai-cache/mcp.log design/mcp.md`,
		`printenv PATH`,
		`set -e; git status`,
		`bash plain.sh`,
	} {
		for who, decide := range held {
			if v := decide(line); strings.Contains(v.Reason, "ADR-0413") {
				t.Errorf("%s was refused %q: %s", who, line, v.Reason)
			}
		}
	}
}

// S-1086: with no bearer in the session's environment a line that prints all
// of it passes the rule, and one that names the bearer does not.
func TestPrintingAnEnvironmentWithNoBearerPasses(t *testing.T) {
	t.Parallel()
	for line, refused := range map[string]bool{"env": false, "printenv": false, "cat /proc/self/environ": false, "printenv FLAI_MCP_TOKEN": true} {
		v := Decide(Guard{Commands: hostCommands}, Call{Kind: Shell, Command: line, Subagent: true, Agent: "general-purpose"})
		if got := strings.Contains(v.Reason, "ADR-0413"); got != refused {
			t.Errorf("%q: %+v, want refused %v", line, v, refused)
		}
	}
}

// S-1086: the flai commands that print the token or serve the tools to a
// child of the shell stay refused to every role and sub-agent.
func TestNoRoleRunsFlaiMCP(t *testing.T) {
	t.Parallel()
	held, _ := bearerSessions()
	for who, decide := range held {
		for _, line := range []string{"flai mcp", "flai mcp token", "flai mcp http"} {
			if v := decide(line); v.Outcome != Deny {
				t.Errorf("%s ran %q", who, line)
			}
		}
	}
}
