package guard

import (
	"strings"
	"testing"
)

// ADR-0361, I-0442: a command substitution inside a double quote is split
// into commands as it is outside quotes, and a backslash is removed, so a
// refused command written in either form is refused a sub-agent and a
// strategic role.
func TestAQuotedSubstitutionAndABackslashHideNoCommand(t *testing.T) {
	for _, c := range []struct{ line, run string }{
		{`echo "$(git commit -m x)"`, "git commit -m x"},
		{"echo \"`flai move S-1 done`\"", "flai move S-1 done"},
		{`\git commit -m x`, "git commit -m x"},
		{`g\it commit -m x`, "git commit -m x"},
		{`echo "log: $(echo "$(git push)")"`, "git push"},
		{"git com\\\nmit -m x", "git commit -m x"},
	} {
		why := g.Check(bash("verifier", c.line))
		if !strings.Contains(why, "a sub-agent (verifier) cannot run "+`"`+c.run+`"`) || !strings.Contains(why, "ADR-0060") {
			t.Errorf("sub-agent, %q: %q", c.line, why)
		}
	}
	for _, line := range []string{
		`echo "$(git commit -m x)"`,
		"echo \"`git commit -m x`\"",
		`\git commit -m x`,
	} {
		if why := planGuard.Check(bash("", line)); !strings.HasPrefix(why, `the planner cannot run "git commit -m x"`) {
			t.Errorf("planner, %q: %q", line, why)
		}
	}
}

// ADR-0361: lines that passed before the quoted substitution and the
// backslash were read still pass.
func TestQuotedTextAndEscapedSubstitutionsStillPass(t *testing.T) {
	for _, line := range []string{
		`echo "hello world"`,
		`git log --format="%H %s"`,
		`grep -n "foo(" file`,
		`grep -n 'git commit' .`,
		`echo "$(git log -1)"`,
		`echo "\$(git commit -m x)"`,
		`echo '$(git commit -m x)'`,
		"echo '`flai move S-1 done`'",
		`echo "$((1+2))"`,
		`find . -name '*.go' -exec gofmt -l {} \;`,
	} {
		if why := g.Check(bash("verifier", line)); why != "" {
			t.Errorf("%q refused: %s", line, why)
		}
	}
}

// ADR-0361: the words of each command parse reads, joined with | and the
// commands with ; .
func TestParseReadsSubstitutionsInQuotesAndBackslashes(t *testing.T) {
	for _, c := range []struct{ line, want string }{
		{`echo "$(a "$(b)")"`, "echo; a; b"},
		{`echo "x$(a "y$(b)z")w"`, "echo|x; a|y; b; z; w"},
		{"echo \"x`a b`y\"", "echo|x; a|b; y"},
		{`echo "$(a $(b) c)" d`, "echo; a; b; c; d"},
		{`echo "$(a "(b)")"`, "echo; a|(b)"},
		{`echo "$(echo $((1+2)))"`, "echo; echo; 1+2"},
		{"git com\\\nmit -m x", "git|commit|-m|x"},
		{"ls \\\n  -l", "ls|-l"},
		{`find . -exec rm {} \;`, "find|.|-exec|rm|{}|;"},
		{`echo \"a b\"`, `echo|"a|b"`},
		{`echo "a\"b"`, `echo|a"b`},
		{`echo 'a\b'`, `echo|a\b`},
		{`echo "\$x"`, "echo|$x"},
		{`echo "a\b"`, `echo|a\b`},
		{`echo "a\\b"`, `echo|a\b`},
		{"echo \"a\\\nb\"", "echo|ab"},
		{`echo a\`, `echo|a\`},
		{`echo a\ b`, "echo|a b"},
		{`echo "$((1+2))"`, "echo|$((1+2))"},
		{`echo "\$(a)"`, "echo|$(a)"},
		{`a \| b`, "a|||b"},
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

// ADR-0361: an escaped > starts no redirection, so it writes no file and
// stays among the command's arguments.
func TestAnEscapedRedirectionIsAWord(t *testing.T) {
	s := parse(`echo \> f`)
	if len(s) != 1 || strings.Join(s[0].args, "|") != "echo|>|f" || len(s[0].targets) != 0 {
		t.Errorf("got %+v", s)
	}
}
