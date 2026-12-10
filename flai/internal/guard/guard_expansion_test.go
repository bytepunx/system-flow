package guard

import (
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/manifest"
)

// I-0442, ADR-0361: an unquoted $ stays in its word, $e and ${e} as written,
// and a word wholly a variable the line gave a literal value before it, by an
// assignment that stands alone as a command or follows a declarer, is that
// value, split at blanks unless it stands in double quotes. A value a command
// substitution makes, or one that holds an expansion, is not literal; an
// assignment before a program sets nothing after it; and a command that names
// the variable, as read does, may set it, so the word stays as written. $( and
// $(( still split, $'...' and $"..." quote, and in arithmetic a $ still ends
// a word. Each case is the line and its commands, each its words joined by |.
func TestCommandsReadAVariableAsTheLineAssignsIt(t *testing.T) {
	for _, c := range []struct{ line, want string }{
		{"echo $HOME ${HOME} pre$e $1 $@ $", "echo|$HOME|${HOME}|pre$e|$1|$@|$"},
		{"FLAI_AGENT=$X flai board", "FLAI_AGENT=$X|flai|board"},
		{"e=git; $e commit -m x", "e=git; git|commit|-m|x"},
		{"export e=git && ${e} status", "export|e=git; git|status"},
		{`c="git commit"; $c -m x`, "c=git commit; git|commit|-m|x"},
		{`c="git commit"; "$c" x`, "c=git commit; git commit|x"},
		{`e=git; "${e}" log`, "e=git; git|log"},
		{"a=1 b=git; $b log", "a=1|b=git; git|log"},
		{"e=; $e ls", "e=; ls"},
		{"e=git x; $e log", "e=git|x; $e|log"},
		{"e=ls; e=git x; $e log", "e=ls; e=git|x; ls|log"},
		{"e=$(echo git); $e log", "e=; echo|git; $e|log"},
		{"e=`echo git`; $e log", "e=; echo|git; $e|log"},
		{"e=(git log); $e", "e=; git|log; $e"},
		{"a=git; b=$a; $b log", "a=git; b=$a; $b|log"},
		{"e=git; read e; $e log", "e=git; read|e; $e|log"},
		{"e=git; local e; $e log", "e=git; local|e; $e|log"},
		{"e=git; export e; $e log", "e=git; export|e; git|log"},
		{"echo '$e' \\$e", "echo|$e|$e"},
		{`echo $'a b' $"c"`, "echo|a b|c"},
		{"echo $(git log) x", "echo; git|log; x"},
		{"echo $((1 + $n))", "echo; 1|+|n"},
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

// ADR-0361: the program word of a simple command is found past the reserved
// words before it, its assignments, and the wrappers that run the next word,
// with their flags and timeout's duration; unreadProgram names it when it
// holds an expansion, and "" when it holds none or there is no program.
func TestUnreadProgramFindsTheProgramPastWrappers(t *testing.T) {
	for _, c := range []struct {
		words string
		want  string
	}{
		{"$p commit", "$p"},
		{"X=1 ${p} x", "${p}"},
		{"env -u X Y=1 $p", "$p"},
		{"sudo -u root $p", "$p"},
		{"sudo -- $p", "$p"},
		{"timeout -s KILL 5 $p", "$p"},
		{"nice -n 5 $p", "$p"},
		{"stdbuf -oL $p", "$p"},
		{"xargs -I {} $p {}", "$p"},
		{"command $p", "$p"},
		{"exec $p", "$p"},
		{"nohup $p", "$p"},
		{"time $p", "$p"},
		{"sudo env X=1 timeout 5 $p", "$p"},
		{"do $p", "$p"},
		{"then $p", "$p"},
		{"! $p", "$p"},
		{"pre`p`", "pre`p`"},
		{"echo $p", ""},
		{"X=$p go test", ""},
		{"git log $p", ""},
		{"for f in $p", ""},
		{"do echo $f", ""},
		{"env", ""},
		{"timeout 5", ""},
		{"X=$p", ""},
	} {
		if got := unreadProgram(strings.Fields(c.words)); got != c.want {
			t.Errorf("%q: got %q, want %q", c.words, got, c.want)
		}
	}
}

// I-0442, ADR-0361: a sub-agent's line that runs a refused command through a
// variable the line assigns is read as the shell runs it and refused for the
// command; one whose program, past wrappers and reserved words, still holds
// an expansion is refused naming it, an eval's or a shell's script too.
func TestASubAgentIsRefusedAProgramInAVariable(t *testing.T) {
	for _, line := range []string{
		"e=git; $e commit -m x",
		"export e=git && ${e} commit",
		`c="git commit"; $c -m x`,
		`e=git; "$e" commit -m x`,
		"declare -x e=git; $e push",
	} {
		if why := g.Check(bash("general-purpose", line)); !strings.Contains(why, "a sub-agent (general-purpose) cannot run \"git ") || !strings.Contains(why, "ADR-0060") {
			t.Errorf("%q: %q", line, why)
		}
	}
	for _, c := range []struct{ line, word string }{
		{"$X commit -m x", "$X"},
		{"env $X commit", "$X"},
		{"sudo $X commit -m x", "$X"},
		{"sudo -u root ${X} commit", "${X}"},
		{"timeout 5 $X commit", "$X"},
		{"ls | xargs $X", "$X"},
		{`eval "$x"`, "$x"},
		{`sh -c "$x"`, "$x"},
		{"if true; then $X commit; fi", "$X"},
		{"for f in git; do $f commit; done", "$f"},
		{"e=$(echo git); $e commit", "$e"},
		{"e=git x; $e commit", "$e"},
		{"e=git; read e; $e commit", "$e"},
		{`"$ROOT/bin/tool" run`, "$ROOT/bin/tool"},
	} {
		why := g.Check(bash("general-purpose", c.line))
		if !strings.Contains(why, "its program, "+c.word+", is a word the shell expands") || !strings.Contains(why, "ADR-0361") || !strings.Contains(why, "write the program out") {
			t.Errorf("%q: %q", c.line, why)
		}
	}
	for _, line := range []string{
		"echo $HOME",
		`ls "$TMPDIR"`,
		"go test ./... 2>&1 | tail -5",
		"X=1 go test ./...",
		"for f in a b; do echo $f; done",
		`if [ -n "$X" ]; then echo "$X"; else echo none; fi`,
		`while read l; do echo "$l"; done < f`,
		"echo $((1 + $n))",
		"e=ls; $e -la",
		`cd "$(git rev-parse --show-toplevel)" && ls`,
		"git log $REV",
		"export GOFLAGS=-count=1; go test ./...",
		`find . -name '*.go' -exec grep -l x {} \;`,
	} {
		if why := g.Check(bash("general-purpose", line)); why != "" {
			t.Errorf("%q refused: %s", line, why)
		}
	}
}

// ADR-0361: every role's rules refuse a program in a variable the line does
// not assign, naming the word: the planner's, the analyzer's, the curator's,
// the orchestrator's, and a defined role's. The story's agent is held by no
// role's rules, and the rules that find one kind of command for every served
// session do not refuse what they cannot read, so its line passes.
func TestARoleIsRefusedAProgramItCannotRead(t *testing.T) {
	const line = "$X commit -m x"
	for _, gr := range []Guard{itsPlanner, itsAnalyzer, itsCurator} {
		if why := gr.Check(bash("", line)); !strings.Contains(why, `cannot run "$X commit -m x": its program, $X, is a word the shell expands`) {
			t.Errorf("%s: %q", gr.Role, why)
		}
	}
	for _, gr := range []Guard{orchestrating(manifest.Permissions{}, nil), reviewer(t, t.TempDir(), manifest.Permissions{})} {
		if v := Decide(gr, Call{Role: gr.Role, Kind: Shell, Command: line}); v.Outcome != Deny || !strings.Contains(v.Reason, "its program, $X, is a word the shell expands") {
			t.Errorf("%s: %+v", gr.Role, v)
		}
	}
	for _, l := range []string{line, "e=git; $e commit -m x", `eval "$x"`, "sudo $X"} {
		if why := storysAgent.Check(bash("", l)); why != "" {
			t.Errorf("the story's agent, %q refused: %s", l, why)
		}
	}
}

// ADR-0143, ADR-0361: FLAI_AGENT=$X reads as the value $X, which the guard
// cannot read and so is not the agent's own; --by $X names $X; and a name the
// line assigns is read as its value.
func TestAServedAgentIsRefusedANameItCannotRead(t *testing.T) {
	for _, c := range []struct{ line, want string }{
		{"FLAI_AGENT=$X flai move S-0001 review", "it sets FLAI_AGENT to nothing, or to a value the guard cannot read, such as a variable's"},
		{"export FLAI_AGENT=${X}", "it sets FLAI_AGENT to nothing, or to a value the guard cannot read"},
		{"env FLAI_SESSION=$S flai stream log S-0001 x", "it sets FLAI_SESSION to nothing, or to a value the guard cannot read"},
		{"FLAI_AGENT=`whoami` flai board", "it sets FLAI_AGENT to nothing, or to a value the guard cannot read"},
		{"flai move S-0001 review --by=$X", "it names $X as its author with --by"},
		{"a=alex; flai thread reply TH-0001 allow --by $a", "it names alex as its author with --by"},
	} {
		if why := storysAgent.Check(bash("", c.line)); !strings.Contains(why, c.want) || !strings.Contains(why, "ADR-0143") {
			t.Errorf("%q: %q, want %q", c.line, why, c.want)
		}
	}
	if why := storysAgent.Check(bash("", "a=agent-S-0001; flai thread reply TH-0001 allow --by $a")); why != "" {
		t.Errorf("its own name in a variable the line assigns: %q", why)
	}
}
