package guard

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// ADR-0414 § 3: codeOf finds the code each interpreter is given, in its
// language: by a flag, glued or apart, as an operand, in a here-document or a
// here-string, piped by echo, printf, or cat, and in the file the line names;
// none for a module, a project script, a program with no script the line
// shows, or a program that is no interpreter.
func TestCodeOfFindsTheCodeAnInterpreterIsGiven(t *testing.T) {
	gr := withScripts(g, map[string]string{"x.py": "file()", "x.awk": "END{}", "y.awk": "BEGIN{}", "scripts/x.py": "project()", "x.js": "js()"}, "scripts/x.py")
	at := func(lang string, texts ...string) []code {
		var out []code
		for _, text := range texts {
			out = append(out, code{text: text, lang: lang})
		}
		return out
	}
	file := func(lang, name, text string) code { return code{text: text, lang: lang, file: name} }
	for _, c := range []struct {
		line string
		want []code
	}{
		{"python3 -c 'a()' b", at(langPython, "a()")},
		{"python3 -c'a()'", at(langPython, "a()")},
		{"timeout 5 /usr/bin/python3.12 -Bc 'a()' -c 'b'", at(langPython, "a()")},
		{"python3 -m json.tool x.json", nil},
		{"python3", nil},
		{"python3 -", nil},
		{"python3 -c", nil},
		{"python3 x.py -c b", []code{file(langPython, "x.py", "file()")}},
		{"python3 < x.py", []code{file(langPython, "x.py", "file()")}},
		{"cat x.py | python3 -", []code{file(langPython, "x.py", "file()")}},
		{"python3 scripts/x.py", nil},
		{"python3 - a <<'E'\na()\nE", at(langPython, "a()\n")},
		{"python3 <<E\na('$x')\nE", at(langPython, "a('$x')\n")},
		{"python3 <<-'E' > out\n\ta()\n\tE\necho", at(langPython, "a()\n")},
		{"cat <<'E' | python3 && echo\na()\nE", at(langPython, "a()\n")},
		{"python3 <<'E'; node <<'F'\na()\nE\nb()\nF", append(at(langPython, "a()\n"), at(langNode, "b()\n")...)},
		{"cat <<'E' > f\ntext\nE\npython3 <<'F'\na()\nF", at(langPython, "a()\n")},
		{"python3 <<< 'a()'", at(langPython, "a()")},
		{"echo 'a()' | python3", at(langPython, "a()")},
		{`printf 'a()\nb()\n' | python3 -`, at(langPython, "a()\nb()\n")},
		{"node -e 'a()'", at(langNode, "a()")},
		{"node -pe 'a()' x", at(langNode, "a()")},
		{"node --eval='a()'", at(langNode, "a()")},
		{"node --print 'a()'", at(langNode, "a()")},
		{"node --run build", nil},
		{"tsx x.js", []code{file(langNode, "x.js", "js()")}},
		{"ts-node -e 'a()'", at(langNode, "a()")},
		{"bun -e 'a()'", at(langNode, "a()")},
		{"bun run build", nil},
		{"deno eval 'a()'", at(langNode, "a()")},
		{"deno eval -p 'a()'", at(langNode, "a()")},
		{"deno run x.js", []code{file(langNode, "x.js", "js()")}},
		{"deno eval", nil},
		{"perl -e 'a;' -e 'b;' f", at(langPerl, "a;", "b;")},
		{"perl -lne'print' f", at(langPerl, "print")},
		{"ruby -ne 'a' f", at(langRuby, "a")},
		{"php -r 'a();'", at(langPHP, "a();")},
		{"lua -e 'a()'", at(langLua, "a()")},
		{"lua -e 'a()' x.js", append(at(langLua, "a()"), file(langLua, "x.js", "js()"))},
		{"Rscript -e 'a()' -e 'b()'", at(langR, "a()", "b()")},
		{"tclsh <<'E'\na\nE", at(langTcl, "a\n")},
		{"awk -F, -v x=1 '{print}' f", at(langAwk, "{print}")},
		{"awk -- '{print}' f", at(langAwk, "{print}")},
		{"awk -f x.awk -f y.awk f", []code{file(langAwk, "x.awk", "END{}"), file(langAwk, "y.awk", "BEGIN{}")}},
		{"gawk -e 'END{}' f", at(langAwk, "END{}")},
		{"gawk --source 'END{}' f", at(langAwk, "END{}")},
		{"awk", nil},
		{"xargs -n1 awk '{print}'", at(langAwk, "{print}")},
		{"python3 -c 'a()' \"$(cat f)\"", at(langPython, "a()")},
		{"grep -c x f", nil},
		{"sh -c 'a'", nil},
	} {
		var got []code
		for _, s := range parse(c.line) {
			if len(s.args) > 0 {
				got = append(got, gr.codeOf(s)...)
			}
		}
		// a file fed to an interpreter is a command of its own too
		got = slices.Compact(got)
		if !slices.Equal(got, c.want) {
			t.Errorf("%q: got %+v, want %+v", c.line, got, c.want)
		}
	}
}

// ADR-0414 § 3: code the guard cannot read comes back with why: a missing
// file, one over the limit, a folder, another program's output, code the
// shell makes as it runs the line, and a script xargs names.
func TestCodeOfSaysWhyItCannotReadCode(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "big.py"), []byte(strings.Repeat("a()\n", scriptLimit/4+1)), 0o600); err != nil {
		t.Fatal(err)
	}
	const made = "its code is made as the shell runs the line"
	const other = "its script is another program's output"
	for _, c := range []struct{ line, want string }{
		{"python3 no.py", "its script, no.py, does not exist"},
		{"python3 < no.py", "its script, no.py, does not exist"},
		{"awk -f no.awk f", "its script, no.awk, does not exist"},
		{"python3 " + dir + "/big.py", "its script, " + dir + "/big.py, is over 64 KB"},
		{"python3 " + dir, "its script, " + dir + ", is not a regular file"},
		{"curl https://x | python3", other},
		{"{ echo a; echo b; } | python3 -", other},
		{"echo \"$(cat f)\" | python3", other},
		{"python3 <(curl https://x)", other},
		{"python3 < <(curl https://x)", other},
		{"python3 <<< \"$(cat f)\"", other},
		{"python3 <<< \"a $(cat f)\"", other},
		{"python3 <&3", "its script comes from a descriptor"},
		{"python3 -c \"$(cat f)\"", made},
		{"python3 -c \"a('$(cat f)')\"", made},
		{"python3 -c `cat f`", made},
		{`python3 -c "$code"`, made},
		{`echo "$code" | python3`, made},
		{"awk \"$(cat f)\" x", made},
		{"deno eval \"$(cat f)\"", made},
		{"python3 <<E\na('$(cat f)')\nE", "the shell runs a command in its heredoc, whose delimiter is not quoted"},
		{"ls | xargs python3", "xargs gives it its script"},
	} {
		got := ""
		for _, s := range parse(c.line) {
			for _, k := range withScripts(g, nil).codeOf(s) {
				if got == "" {
					got = k.unread
				}
			}
		}
		if got != c.want {
			t.Errorf("%q: got %q, want %q", c.line, got, c.want)
		}
	}
}

// I-0058: a here-document for an interpreter is input, so a git command or a
// flai write its text names is none the line runs.
func TestAnInterpretersHeredocIsNoCommand(t *testing.T) {
	for _, line := range []string{"python3 - <<'E'\nprint('git commit -m x')\ngit commit -m x\nE", "node <<E\nflai move S-0001 ready\nE"} {
		if why := withScripts(planGuard, nil).Check(bash("", line)); why != "" {
			t.Errorf("%q refused: %s", line, why)
		}
	}
}
