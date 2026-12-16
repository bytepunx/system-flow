package guard

import (
	"strings"
	"testing"
)

// S-0972: where an interpreter other than a shell finds its script, by its
// words: the file it names, or its standard input, and neither when the line
// gives the code or the program runs no script.
func TestInterpretedFindsTheScriptAnInterpreterRuns(t *testing.T) {
	for _, c := range []struct {
		line, file string
		stdin      bool
	}{
		{"python3 build.py a", "build.py", false},
		{"/usr/bin/python3.12 -Wignore -X dev build.py", "build.py", false},
		{"python3 -- build.py", "build.py", false},
		{"python3 -c 1 build.py", "", false},
		{"python3 -Bc 1", "", false},
		{"python3 -m pytest x.py", "", false},
		{"python3", "", true},
		{"python -u -", "", true},
		{"node --require ./a.js tool.js", "tool.js", false},
		{"node --import=./a.js tool.js", "tool.js", false},
		{"nodejs -pe 1", "", false},
		{"node --eval=1", "", false},
		{"perl -Mfeature=say x.pl", "x.pl", false},
		{"perl -I lib x.pl", "x.pl", false},
		{"perl -i.bak -pe s/a/b/ x.txt", "", false},
		{"ruby -Ilib x.rb", "x.rb", false},
		{"ruby -ne 1 x.txt", "", false},
		{"php -d a=b artisan", "artisan", false},
		{"php -f x.php", "x.php", false},
		{"php --file=x.php", "x.php", false},
		{"lua -e 1 x.lua", "x.lua", false},
		{"Rscript x.R", "x.R", false},
		{"tsx x.ts", "x.ts", false},
		{"awk '{print}' x.txt", "", false},
		{"awk -F, -f x.awk x.txt", "x.awk", false},
		{"awk -fx.awk x.txt", "x.awk", false},
		{"bun run build", "", false},
		{"bun run ./build", "./build", false},
		{"bun add lodash.merge", "", false},
		{"deno run --config d.json x.ts", "x.ts", false},
		{"make build.py", "", false},
		{"", "", false},
	} {
		if file, stdin := interpreted(strings.Fields(c.line)); file != c.file || stdin != c.stdin {
			t.Errorf("%q: got %q, %v, want %q, %v", c.line, file, stdin, c.file, c.stdin)
		}
	}
}
