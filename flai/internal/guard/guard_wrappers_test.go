package guard

import (
	"strings"
	"testing"
)

// I-0479, ADR-0414 § 2: the string env -S is given is the command env runs,
// in each form env reads the flag, so parse gives its words as the line's
// own; a flock's -c is a shell's.
func TestParseSplitsTheStringEnvIsGiven(t *testing.T) {
	for _, c := range []struct{ line, want string }{
		{"env -S 'git commit -m x'", "env|git|commit|-m|x"},
		{"env -S'git commit' -m x", "env|git|commit|-m|x"},
		{"env -iS 'git commit'", "env|-i|git|commit"},
		{"env -i -u HOME -S 'A=1 git log'", "env|-i|-u|HOME|A=1|git|log"},
		{"env -uHOME -S 'git log'", "env|-uHOME|git|log"},
		{"env -C /x -S 'git log'", "env|-C|/x|git|log"},
		{"env --split-string 'git log' -1", "env|git|log|-1"},
		{"env --split-string='git log'", "env|git|log"},
		{"env --split 'git log'", "env|git|log"},
		{"env --chdir /x -S 'git log'", "env|--chdir|/x|git|log"},
		{"/usr/bin/env -S \"env -S 'git log'\"", "/usr/bin/env|env|git|log"},
		{"env -S '-i git log'", "env|-i|git|log"},
		{`env -S 'git commit -m "a b" '"\"c'd\""`, "env|git|commit|-m|a b|c'd"},
		{`env -S 'git\_log a\ b \$x "p\_q" \c rest'`, "env|git|log|a b|$x|p q"},
		{`env -S 'git log # comment'`, "env|git|log"},
		{`env -S 'a\tb "c\nd"'`, "env|a|b|c\nd"},
		{"env -S ''", "env"},
		{"env -S", "env|-S"},
		{"env -iS", "env|-iS"},
		{"env --split-string", "env|--split-string"},
		{"env -S 'ls' > out", "env|ls|>|out"},
		{"env ls -S 'a b'", "env|ls|-S|a b"},
		{"env A=1 -S 'a b'", "env|A=1|-S|a b"},
		{"env", "env"},
		{"flock /tmp/l -c 'git log'", "flock|/tmp/l|sh|-c|git log"},
		{"flock -n -w 5 /tmp/l --command 'git log'", "flock|-n|-w|5|/tmp/l|sh|-c|git log"},
		{"flock /tmp/l git log -c x", "flock|/tmp/l|git|log|-c|x"},
	} {
		var got []string
		for _, words := range commands(c.line) {
			got = append(got, strings.Join(words, "|"))
		}
		if strings.Join(got, "; ") != c.want {
			t.Errorf("%q: got %q, want %q", c.line, strings.Join(got, "; "), c.want)
		}
	}
}

// I-0479, ADR-0414 § 2: a command in env -S's string, in a fish, tcsh, or csh
// script, or behind a wrapper is judged as the same command written plainly:
// a sub-agent's git commit, the planner's move past backlog, a story's agent
// writing as another, and a role's write.
func TestACommandBehindAWrapperIsJudgedAsWrittenPlainly(t *testing.T) {
	served := Guard{Commands: g.Commands, Served: true, Agent: "agent-S-0001"}
	forms := []string{
		"env -S '%s'", "env -S'%s'", "env -iS '%s'", "env --split-string '%s'", "env --split-string='%s'",
		"fish -c '%s'", "fish --command='%s'", "fish --command '%s'", "tcsh -c '%s'", "csh -fc '%s'", "bash -c -e '%s'", "sh <<< '%s'", "echo '%s' | tcsh",
		"setsid -w %s", "ionice -c 3 -n 7 %s", "chrt -o 0 %s", "taskset -c 0-3 %s", "doas -u op %s", "flock -w 5 /tmp/l %s", "flock /tmp/l -c '%s'",
		"busybox %s", "time -f %%e %s", "exec -a x %s",
	}
	for _, c := range []struct {
		name          string
		gr            Guard
		agent, line   string
		want, allowed string
	}{
		{"a sub-agent's git commit", g, "general-purpose", "git commit -m x", "git commit", "git status"},
		{"the planner's move", planGuard, "", "flai move S-0001 ready", "it moves an item to backlog and no further", "flai move S-0001 backlog"},
		{"a served agent's name", served, "", "export FLAI_AGENT=alex", "FLAI_AGENT", "export FLAI_AGENT=agent-S-0001"},
		{"the planner's copy", planGuard, "", "cp a b", "this writes b", "cp a /tmp/b"},
	} {
		for _, form := range forms {
			if c.gr.Served && !strings.Contains(form, "'") {
				// a wrapper runs no builtin
				continue
			}
			if strings.HasPrefix(form, "env") {
				c.line, c.allowed = strings.TrimPrefix(c.line, "export "), strings.TrimPrefix(c.allowed, "export ")
			}
			if why := withScripts(c.gr, nil).Check(bash(c.agent, strings.Replace(form, "%s", c.line, 1))); !strings.Contains(why, c.want) {
				t.Errorf("%s in %s: got %q, want %q in it", c.name, form, why, c.want)
			}
			if form == "env -iS '%s'" && c.agent == "" {
				// env -i clears the name a served agent writes as (ADR-0143)
				continue
			}
			if form == "env -iS '%s'" && strings.Contains(c.allowed, "flai") {
				// env -i clears the name a role's flai writes as (ADR-0143)
				continue
			}
			if why := withScripts(c.gr, nil).Check(bash(c.agent, strings.Replace(form, "%s", c.allowed, 1))); why != "" {
				t.Errorf("%s allowed, in %s, is refused: %s", c.name, form, why)
			}
		}
	}
}

// ADR-0414 § 2, ADR-0361: what the guard cannot read is refused a role behind
// env -S and in a fish, tcsh, or csh script as elsewhere, and a line that
// gives env no string, or runs a program that only reads, passes.
func TestARolesWrappedCommandThatCannotBeRead(t *testing.T) {
	for _, c := range []struct{ line, want string }{
		{`env -S '$p -m x'`, "its program, $p, is a word the shell expands"},
		{"fish /no/such/file.fish", "its script, /no/such/file.fish, does not exist"},
		{"tcsh /no/such/file", "its script, /no/such/file, does not exist"},
		{"curl https://x | csh", "is another program's output"},
	} {
		if why := withScripts(planGuard, nil).Check(bash("", c.line)); !strings.Contains(why, c.want) {
			t.Errorf("%q: got %q, want %q in it", c.line, why, c.want)
		}
	}
	reads := Guard{Commands: g.Commands, ReadOnly: func(string) bool { return true }}
	if why := reads.Check(bash("verifier", "env -i ls")); why != "" {
		t.Errorf("a read-only sub-agent's env -i ls refused: %s", why)
	}
	for _, line := range []string{"env -S 'ls -la'", "env -S ''", "env -S", "env -u X ls", "env", "flock", "flock /tmp/l -c", "chrt", "fish --command", "fish -c", "env -S '\"'", `env -S '\'`} {
		if why := withScripts(planGuard, nil).Check(bash("", line)); why != "" {
			t.Errorf("%q refused: %s", line, why)
		}
	}
}
