package mdlint

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// The fixtures in testdata/cases are linted with the configuration beside
// them; expected.txt is what markdownlint-cli2 reports for them
// (scripts/mdlint-fixtures.sh). For every rule mdlint implements, it must
// report the same rule on the same lines.
func TestFixturesMatchMarkdownlint(t *testing.T) {
	dir := filepath.Join("testdata", "cases")
	c, err := Load(dir)
	if err != nil || c == nil {
		t.Fatalf("config: %v %v", c, err)
	}
	implemented := map[string]bool{}
	for _, id := range Rules() {
		implemented[id] = true
	}
	data, err := os.ReadFile(filepath.Join(dir, "expected.txt"))
	if err != nil {
		t.Fatal(err)
	}
	var want []string
	for _, l := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		if f := strings.Fields(l); len(f) == 2 && implemented[f[1]] {
			want = append(want, l)
		}
	}
	files, _ := filepath.Glob(filepath.Join(dir, "*.md"))
	var got []string
	for _, f := range files {
		content, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, x := range c.Lint(string(content)) {
			got = append(got, fmt.Sprintf("%s:%d %s", filepath.Base(f), x.Line, x.Rule))
		}
	}
	diff(t, want, got)
}

func diff(t *testing.T, want, got []string) {
	t.Helper()
	count := map[string]int{}
	for _, w := range want {
		count[w]++
	}
	for _, g := range got {
		count[g]--
	}
	var missing, extra []string
	for k, n := range count {
		for ; n > 0; n-- {
			missing = append(missing, k)
		}
		for ; n < 0; n++ {
			extra = append(extra, k)
		}
	}
	sort.Strings(missing)
	sort.Strings(extra)
	if len(missing) > 0 {
		t.Errorf("markdownlint reports, mdlint does not:\n  %s", strings.Join(missing, "\n  "))
	}
	if len(extra) > 0 {
		t.Errorf("mdlint reports, markdownlint does not:\n  %s", strings.Join(extra, "\n  "))
	}
}

func TestConfig(t *testing.T) {
	dir := t.TempDir()
	if c, err := Load(dir); c != nil || err != nil {
		t.Fatalf("no configuration means no lint: %v %v", c, err)
	}
	var none *Config
	if f := none.Lint("# a\n\n# a\n"); f != nil {
		t.Errorf("nil config lints nothing: %v", f)
	}
	jsonc := `{
  // comments are allowed
  "default": false, /* and these */
  "no-trailing-spaces": true,
  "headings": true,
  "MD024": false,
  "MD012": { "maximum": 2 }
}`
	if err := os.WriteFile(filepath.Join(dir, ".markdownlint.jsonc"), []byte(jsonc), 0o644); err != nil {
		t.Fatal(err)
	}
	c, err := Load(dir)
	if err != nil || c.Path != ".markdownlint.jsonc" {
		t.Fatalf("load: %v %v", c, err)
	}
	for id, want := range map[string]bool{"MD009": true, "MD026": true, "MD001": true, "MD024": false, "MD012": true, "MD004": false} {
		if c.Enabled(id) != want {
			t.Errorf("%s enabled %v, want %v", id, c.Enabled(id), want)
		}
	}
	got := c.Lint("# Title.\n\n# Title.\n\n\nend \n")
	var rules []string
	for _, f := range got {
		rules = append(rules, fmt.Sprintf("%d %s", f.Line, f.Rule))
	}
	if strings.Join(rules, ",") != "1 MD026,3 MD025,3 MD026,6 MD009" {
		t.Errorf("findings %v", rules)
	}

	cli2 := t.TempDir()
	_ = os.WriteFile(filepath.Join(cli2, ".markdownlint-cli2.yaml"), []byte("config:\n  default: true\n  MD047: false\nglobs: [\"**/*.md\"]\n"), 0o644)
	_ = os.WriteFile(filepath.Join(cli2, ".markdownlint.yaml"), []byte("default: false\n"), 0o644)
	c, err = Load(cli2)
	if err != nil || c.Path != ".markdownlint.yaml" || c.Enabled("MD047") || c.Enabled("MD009") {
		t.Errorf("the .markdownlint file wins over a cli2 file's config: %+v %v", c, err)
	}
}

// writeConfigs writes each file, by its path below a new project root, and
// returns the root.
func writeConfigs(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for name, body := range files {
		p := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

// titled has a front matter title and text right below its heading, which
// markdownlint's default rules refuse as MD022 and MD025.
const titled = "---\ntitle: T\n---\n# H\nText\n"

// titledRules allow what titled does.
const titledRules = "MD022:\n  lines_below: 0\nMD025:\n  front_matter_title: \"\"\n"

// The expectations here are what the pinned markdownlint-cli2 0.24.2 reports
// for titled on the same files, but for the script, whose rules flai cannot
// read and so lints nothing with (I-0603).
func TestRulesComeFromTheFileMarkdownlintCli2TakesThemFrom(t *testing.T) {
	const ignores = "ignores: [\"node_modules/**\"]\n"
	cases := []struct {
		name, path, want string
		files            map[string]string
	}{
		{"I-0603, a cli2 file with no config beside a .markdownlint file", ".markdownlint.yaml", "",
			map[string]string{".markdownlint-cli2.yaml": ignores, ".markdownlint.yaml": titledRules}},
		{"a cli2 file's config that extends a file", ".markdownlint-cli2.yaml", "",
			map[string]string{".markdownlint-cli2.yaml": ignores + "config:\n  extends: base.yaml\n", "base.yaml": titledRules}},
		{"a cli2 file with a config beside a .markdownlint file", ".markdownlint.yaml", "MD025",
			map[string]string{".markdownlint-cli2.yaml": "config:\n  default: false\n", ".markdownlint.yaml": "MD022: false\n"}},
		{"a cli2 file with a config alone", ".markdownlint-cli2.jsonc", "MD025",
			map[string]string{".markdownlint-cli2.jsonc": "{\n  // rules\n  \"config\": {\"MD022\": false}\n}\n"}},
		{"a cli2 file with no config alone", ".markdownlint-cli2.yaml", "MD022,MD025",
			map[string]string{".markdownlint-cli2.yaml": ignores}},
		{"a script beside a .markdownlint file", ".markdownlint.yaml", "MD025",
			map[string]string{".markdownlint.cjs": "module.exports = {};\n", ".markdownlint.yaml": "MD022: false\n"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c, err := Load(writeConfigs(t, tc.files))
			if err != nil || c == nil {
				t.Fatalf("load: %v %v", c, err)
			}
			if got := foundRules(c, titled); c.Path != tc.path || got != tc.want {
				t.Errorf("rules from %s find %q, want %s and %q", c.Path, got, tc.path, tc.want)
			}
		})
	}
	for _, script := range []string{".markdownlint.cjs", ".markdownlint.mjs"} {
		c, err := Load(writeConfigs(t, map[string]string{script: "export default {};\n", ".markdownlint-cli2.yaml": "config:\n  default: true\n"}))
		if c != nil || err != nil {
			t.Errorf("%s gives the rules and flai cannot run it, so nothing is linted: %+v %v", script, c, err)
		}
	}
}

// foundRules is the rules content breaks under c, in order.
func foundRules(c *Config, content string) string {
	var out []string
	for _, f := range c.Lint(content) {
		out = append(out, f.Rule)
	}
	return strings.Join(out, ",")
}

func TestExtendsIsFollowedFromFileToFile(t *testing.T) {
	home := writeConfigs(t, map[string]string{"shared/base.yaml": titledRules})
	t.Setenv("HOME", home)
	cases := []struct {
		name, want string
		files      map[string]string
	}{
		{"a chain across folders, each path relative to the file naming it", "",
			map[string]string{
				".markdownlint.yaml":  "extends: config/a.yaml\n",
				"config/a.yaml":       "extends: deep/b.jsonc\nMD025: false\n",
				"config/deep/b.jsonc": "{\n  // the base\n  \"MD022\": false, \"MD025\": true\n}\n",
			}},
		{"a key the naming file overrides, its options replaced whole", "MD022",
			map[string]string{".markdownlint.yaml": "extends: base.yaml\nMD022:\n  lines_above: 1\n", "base.yaml": titledRules}},
		{"a tag of the extended file, applied before the naming file's rule", "",
			map[string]string{".markdownlint.yaml": "extends: base.yaml\nMD022: false\nMD025: false\n", "base.yaml": "default: true\nheadings: true\n"}},
		{"the same under a cli2 file's config, whose keys come first", "MD022,MD025",
			map[string]string{".markdownlint-cli2.yaml": "config:\n  extends: base.yaml\n  MD022: false\n  MD025: false\n", "base.yaml": "default: true\nheadings: true\n"}},
		{"a file below the home folder", "",
			map[string]string{".markdownlint.yaml": "extends: ~/shared/base.yaml\n"}},
		{"an absolute path", "",
			map[string]string{".markdownlint.yaml": "extends: " + filepath.ToSlash(filepath.Join(home, "shared", "base.yaml")) + "\n"}},
		{"JSONC under another name", "MD025",
			map[string]string{".markdownlint.yaml": "extends: .markdownlintrc\n", ".markdownlintrc": "{\n  // it's shared, see https://example.com\n  \"MD022\": false\n}\n"}},
		{"YAML under another name, with what would open a JSONC comment", "MD025",
			map[string]string{".markdownlint.yaml": "extends: .markdownlintrc\n", ".markdownlintrc": "# as for docs/*\n$schema: https://example.com/s.json\nMD022: false\n"}},
		{"a YAML file whose value holds two slashes", "MD025",
			map[string]string{".markdownlint.yaml": "extends: base.yaml\n", "base.yaml": "$schema: https://example.com/s.json\nMD022: false\n"}},
		{"a tag without options, which puts the extended rule's options back to the defaults", "MD022,MD025",
			map[string]string{".markdownlint.yaml": "extends: base.yaml\nheadings: true\n", "base.yaml": titledRules}},
		{"no value", "MD025",
			map[string]string{".markdownlint.yaml": "extends: null\nMD022: false\n"}},
		{"false", "MD025",
			map[string]string{".markdownlint.yaml": "extends: false\nMD022: false\n"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c, err := Load(writeConfigs(t, tc.files))
			if err != nil {
				t.Fatal(err)
			}
			if got := foundRules(c, titled); got != tc.want {
				t.Errorf("found %q, want %q", got, tc.want)
			}
		})
	}
}

func TestAnExtendsThatCannotBeFollowedNamesTheFiles(t *testing.T) {
	cases := []struct {
		name  string
		files map[string]string
		want  []string
	}{
		{"missing", map[string]string{".markdownlint.yaml": "extends: config/none.yaml\n"},
			[]string{".markdownlint.yaml", "no file config/none.yaml", "never as the name of a package"}},
		{"missing further down the chain", map[string]string{".markdownlint.yaml": "extends: config/a.yaml\n", "config/a.yaml": "extends: none.yaml\n"},
			[]string{"config/a.yaml extends", "no file config/none.yaml"}},
		{"missing under a cli2 file's config", map[string]string{".markdownlint-cli2.yaml": "config:\n  extends: markdownlint-config-x\n"},
			[]string{".markdownlint-cli2.yaml", "markdownlint-config-x"}},
		{"a folder", map[string]string{".markdownlint.yaml": "extends: config\n", "config/a.yaml": ""},
			[]string{".markdownlint.yaml extends config, which cannot be read"}},
		{"malformed", map[string]string{".markdownlint.yaml": "extends: base.yaml\n", "base.yaml": "default: [oops\n"},
			[]string{".markdownlint.yaml extends base.yaml, which cannot be parsed"}},
		{"not a path", map[string]string{".markdownlint.yaml": "extends: [base.yaml]\n", "base.yaml": ""},
			[]string{".markdownlint.yaml", "not the path of a file"}},
		{"a file that extends itself", map[string]string{".markdownlint.yaml": "extends: .markdownlint.yaml\n"},
			[]string{".markdownlint.yaml extends .markdownlint.yaml", "cycle"}},
		{"a cycle of two", map[string]string{".markdownlint.yaml": "extends: config/a.yaml\n", "config/a.yaml": "extends: ../.markdownlint.yaml\n"},
			[]string{"config/a.yaml extends .markdownlint.yaml", "cycle"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c, err := Load(writeConfigs(t, tc.files))
			if c != nil || err == nil {
				t.Fatalf("want an error and no configuration: %+v %v", c, err)
			}
			for _, w := range tc.want {
				if !strings.Contains(err.Error(), w) {
					t.Errorf("error %q does not say %q", err, w)
				}
			}
		})
	}
	// A folder linked into itself gives the one file ever longer paths.
	root := writeConfigs(t, map[string]string{".markdownlint.yaml": "extends: a.yaml\n", "a.yaml": "extends: loop/a.yaml\n"})
	if err := os.Symlink(".", filepath.Join(root, "loop")); err != nil {
		t.Skipf("no symbolic links here: %v", err)
	}
	if _, err := Load(root); err == nil || !strings.Contains(err.Error(), "cycle") {
		t.Errorf("a cycle through a symbolic link: %v", err)
	}
}

func TestIntroducedAndGuard(t *testing.T) {
	c, err := Parse([]byte("MD022: false\n"), false, false)
	if err != nil {
		t.Fatal(err)
	}
	before := "# T\n\n## Log\n\n### 2026-09-29T07:00:00Z\nOne.\n\n### 2026-09-29T07:00:00Z\nTwo.\n"
	if f := c.Lint(before); len(f) != 1 || f[0].Rule != "MD024" || f[0].Line != 8 {
		t.Fatalf("fixture: %v", f)
	}
	// the known duplicate moves down a line; a trailing space is new
	after := "# T\n\nIntro.\n\n## Log\n\n### 2026-09-29T07:00:00Z\nOne.\n\n### 2026-09-29T07:00:00Z\nTwo.\n\nThree. \n"
	f := c.Introduced(before, after)
	if len(f) != 1 || f[0].Rule != "MD009" || f[0].Line != 13 {
		t.Fatalf("introduced: %v", f)
	}
	if !strings.Contains(f[0].String(), "MD009/no-trailing-spaces Trailing spaces [Expected: 0 or 2; Actual: 1]") {
		t.Errorf("string: %s", f[0])
	}

	dir := t.TempDir()
	if err := Guard(dir, "x.md", before, after); err != nil {
		t.Errorf("no configuration, no guard: %v", err)
	}
	_ = os.WriteFile(filepath.Join(dir, ".markdownlint.yaml"), []byte("MD022: false\n"), 0o644)
	err = Guard(dir, "wip/x.md", before, after)
	var le *Error
	if !errors.As(err, &le) || len(le.Findings) != 1 || !strings.Contains(err.Error(), "wip/x.md") || !strings.Contains(err.Error(), "line 13: MD009") {
		t.Errorf("guard: %v", err)
	}
	if err := Guard(dir, "wip/x.md", before, before+"\nFour.\n"); err != nil {
		t.Errorf("a clean change passes: %v", err)
	}
}

// S-0231's body as written indents a top-level list by one space, which
// markdownlint reports as MD007 on each item.
func TestUnorderedListIndentOfS0231(t *testing.T) {
	c, err := Load(filepath.Join("testdata", "cases"))
	if err != nil || c == nil {
		t.Fatalf("config: %v %v", c, err)
	}
	content, err := os.ReadFile(filepath.Join("testdata", "cases", "license-story.md"))
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, f := range c.Lint(string(content)) {
		got = append(got, fmt.Sprintf("%d %s", f.Line, f))
	}
	want := []string{
		"23 MD007/ul-indent Unordered list indentation [Expected: 0; Actual: 1]",
		"24 MD007/ul-indent Unordered list indentation [Expected: 0; Actual: 1]",
		"25 MD007/ul-indent Unordered list indentation [Expected: 0; Actual: 1]",
		"26 MD007/ul-indent Unordered list indentation [Expected: 0; Actual: 1]",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("findings:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// markdownlint's MD007 options, with what markdownlint-cli2 0.20.0 reports
// for each.
func TestUnorderedListIndentOptions(t *testing.T) {
	doc := "# T\n\n- top\n  - two\n    - four\n\n  - two again\n"
	for _, tc := range []struct{ config, want string }{
		{"default: true\n", ""},
		{"MD007:\n  indent: 4\n", "4 Expected: 4; Actual: 2|5 Expected: 8; Actual: 4|7 Expected: 4; Actual: 2"},
		{"MD007:\n  start_indented: true\n", "3 Expected: 2; Actual: 0|4 Expected: 4; Actual: 2|5 Expected: 6; Actual: 4|7 Expected: 4; Actual: 2"},
		{"MD007:\n  start_indented: true\n  start_indent: 1\n  indent: 1\n", "3 Expected: 1; Actual: 0|5 Expected: 3; Actual: 4"},
		{"MD007:\n  start_indent: 3\n", ""}, // start_indent counts only with start_indented
		{"ul-indent: false\n", ""},
	} {
		c, err := Parse([]byte(tc.config), false, false)
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, f := range c.Lint(doc) {
			if f.Rule == "MD007" {
				got = append(got, fmt.Sprintf("%d %s", f.Line, f.Detail))
			}
		}
		if strings.Join(got, "|") != tc.want {
			t.Errorf("%q:\n got  %s\n want %s", tc.config, strings.Join(got, "|"), tc.want)
		}
	}
}

// I-0072: a task body's code span with a space before its closing backtick
// reached main, and markdownlint-cli2 0.20.0 stopped a close-out on it.
// mdlint reports it as markdownlint does, and lets CommonMark's one-space
// padding through.
func TestSpaceInCodeSpanOfI0072(t *testing.T) {
	c, err := Parse([]byte("default: true\n"), false, false)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ doc, want string }{
		{"# T\n\n- Run `- Trigger: ` here.\n", "3 MD038/no-space-in-code Spaces inside code span elements [Context: \"`- Trigger: `\"]"},
		{"# T\n\nPadded ` a ` and `` `x` `` and `   ` pass.\n", ""},
		{"# T\n\nTwo `  a  ` here.\n", "3 MD038/no-space-in-code Spaces inside code span elements [Context: \"`  a  `\"]|" +
			"3 MD038/no-space-in-code Spaces inside code span elements [Context: \"`  a  `\"]"},
		{"# T\n\nAcross `a\nb ` lines.\n", "4 MD038/no-space-in-code Spaces inside code span elements [Context: \"`a b `\"]"},
		{"# T\n\nA long `code span that runs past thirty characters ` here.\n", "3 MD038/no-space-in-code Spaces inside code span elements [Context: \"... runs past thirty characters `\"]"},
		{"# T\n\n```text\n`x ` in a fence\n```\n", ""},
	} {
		var got []string
		for _, f := range c.Lint(tc.doc) {
			got = append(got, fmt.Sprintf("%d %s", f.Line, f))
		}
		if strings.Join(got, "|") != tc.want {
			t.Errorf("%q:\n got  %s\n want %s", tc.doc, strings.Join(got, "|"), tc.want)
		}
	}
}

// I-0077: a row of flai-cli.md's commands table wrote the merge-base marker
// as a code span of seven unescaped pipes, which split the row into nine
// cells; markdownlint-cli2 0.20.0 stopped a close-out on it and mdlint
// passed it. mdlint now reports the row as markdownlint does, and lets the
// escaped pipes through.
func TestTableColumnCountOfI0077(t *testing.T) {
	c, err := Parse([]byte("default: true\n"), false, false)
	if err != nil {
		t.Fatal(err)
	}
	head := "# T\n\n| Command | What |\n|---|---|\n"
	for _, tc := range []struct{ row, want string }{
		{"| `flai check` | a line that begins with `<<<<<<<`, `|||||||`, or `>>>>>>>` |\n",
			"5 MD038/no-space-in-code Spaces inside code span elements [Context: \"`, or `\"]|" +
				"5 MD056/table-column-count Table column count [Expected: 2; Actual: 9; Too many cells, extra data will be missing]"},
		{"| `flai check` | a line that begins with `<<<<<<<`, `\\|\\|\\|\\|\\|\\|\\|`, or `>>>>>>>` |\n", ""},
		{"| `flai check` |\n", "5 MD056/table-column-count Table column count [Expected: 2; Actual: 1; Too few cells, row will be missing data]"},
		{"a row without a pipe\n", "5 MD056/table-column-count Table column count [Expected: 2; Actual: 1; Too few cells, row will be missing data]"},
		{"- a list item ends the table | a | b |\n", ""},
	} {
		var got []string
		for _, f := range c.Lint(head + tc.row) {
			got = append(got, fmt.Sprintf("%d %s", f.Line, f))
		}
		if strings.Join(got, "|") != tc.want {
			t.Errorf("%q:\n got  %s\n want %s", tc.row, strings.Join(got, "|"), tc.want)
		}
	}
	off, err := Parse([]byte("default: true\ntable-column-count: false\n"), false, false)
	if err != nil {
		t.Fatal(err)
	}
	if f := off.Lint(head + "| `flai check` |\n"); len(f) != 0 {
		t.Errorf("the rule's alias turns it off: %v", f)
	}
}

// I-0056: TH-0067's entries carried a bare email address, which
// markdownlint-cli2 0.20.0 reports as MD034, and they reached main because
// mdlint knew only http and https literals. A thread entry that brings one
// is now refused; one in a code span or an autolink is not.
func TestBareEmailOfI0056(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".markdownlint.yaml"), []byte("default: true\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	before := "# TH-0067\n\n## Entries\n\n### 2026-10-02T15:35:00Z alex\n\nThe invoice goes to:\n"
	err := Guard(dir, "wip/threads/TH-0067.md", before, before+"alex@example.com, copied to <alex@example.com>.\n")
	var le *Error
	if !errors.As(err, &le) || len(le.Findings) != 1 || !strings.Contains(err.Error(), "line 8: MD034/no-bare-urls") {
		t.Errorf("guard: %v", err)
	}
	if err := Guard(dir, "wip/threads/TH-0067.md", before, before+"`alex@example.com`, copied to <alex@example.com>.\n"); err != nil {
		t.Errorf("a code span and an autolink are not bare: %v", err)
	}
}

// S-0926: markdownlint-cli2 0.24.2 parses directives without text
// directives, so an address right after a word and a colon is a bare email
// it reports as MD034, where 0.20.0 took the word's colon as a directive.
// mdlint reports it too.
func TestBareEmailAfterAColonOfS0926(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".markdownlint.yaml"), []byte("default: true\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	before := "# TH-0067\n\n## Entries\n\n### 2026-12-10T03:45:00Z agent\n\n"
	for _, line := range []string{"Write to:alex@example.com today.", "Write mailto:alex@example.com today.", "Write a:1alex@example.com today."} {
		err := Guard(dir, "wip/threads/TH-0067.md", before, before+line+"\n")
		var le *Error
		if !errors.As(err, &le) || len(le.Findings) != 1 || !strings.Contains(err.Error(), "line 7: MD034/no-bare-urls") {
			t.Errorf("%q: %v", line, err)
		}
	}
}

// I-0110: mdlint skipped a bare www. literal, which markdownlint-cli2 0.20.0
// reports as MD034, so a thread entry carrying one passed flai and failed a
// close-out. A thread entry that brings one is now refused; one in a code
// span or link text is not.
func TestBareWwwOfI0110(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".markdownlint.yaml"), []byte("default: true\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	before := "# TH-0300\n\n## Entries\n\n### 2026-10-07T08:55:00Z agent\n\nThe docs are at:\n"
	err := Guard(dir, "wip/threads/TH-0300.md", before, before+"www.example.com, mirrored at [www.example.org](https://www.example.org).\n")
	var le *Error
	if !errors.As(err, &le) || len(le.Findings) != 1 || !strings.Contains(err.Error(), "line 8: MD034/no-bare-urls") {
		t.Errorf("guard: %v", err)
	}
	if err := Guard(dir, "wip/threads/TH-0300.md", before, before+"`www.example.com`, mirrored at [www.example.org](https://www.example.org).\n"); err != nil {
		t.Errorf("a code span and link text are not bare: %v", err)
	}
}

// I-0070: TH-0101's entry quoted step 3 of a list as "> 3.", which
// markdownlint-cli2 0.20.0 reports as MD029, and it reached main because
// mdlint did not parse blockquotes. A thread entry that brings one is now
// refused.
func TestQuotedOrderedListOfI0070(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".markdownlint.yaml"), []byte("default: true\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	before := "# TH-0101\n\n## Entries\n\n### 2026-10-04T04:00:00Z agent\n\nStep 3 now begins:\n"
	err := Guard(dir, "wip/threads/TH-0101.md", before, before+"\n> 3. Plan what your item's state calls for.\n")
	var le *Error
	if !errors.As(err, &le) || len(le.Findings) != 1 || !strings.Contains(err.Error(), "line 9: MD029/ol-prefix Ordered list item prefix [Expected: 1; Actual: 3; Style: 1/1/1]") {
		t.Errorf("guard: %v", err)
	}
	if err := Guard(dir, "wip/threads/TH-0101.md", before, before+"\n> 3\\. Plan what your item's state calls for.\n"); err != nil {
		t.Errorf("an escaped number is text: %v", err)
	}
}

// I-0473: a planner wrote [Keys](#keys) in a task body that had no Keys
// heading, flai's guard passed it for want of MD051, and markdownlint-cli2
// 0.24.2 refused the acceptances that followed. A write that brings such a
// link is now refused, with the link as markdownlint's context; one that
// brings the heading too passes.
func TestLinkFragmentOfI0473(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".markdownlint.yaml"), []byte("default: true\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	before := "# T-0001 Configure the keys\n\n## Work\n\nWrite the configuration.\n"
	err := Guard(dir, "wip/kanban/tasks/T-0001.md", before, before+"\nSee [Keys](#keys).\n")
	var le *Error
	if !errors.As(err, &le) || len(le.Findings) != 1 ||
		!strings.Contains(err.Error(), `line 7: MD051/link-fragments Link fragments should be valid [Context: "[Keys](#keys)"]`) {
		t.Errorf("guard: %v", err)
	}
	if err := Guard(dir, "wip/kanban/tasks/T-0001.md", before, before+"\nSee [Keys](#keys).\n\n## Keys\n\nThe keys.\n"); err != nil {
		t.Errorf("a link to a heading the change adds passes: %v", err)
	}
	err = Guard(dir, "wip/kanban/tasks/T-0001.md", before, before+"\nSee [Work](#Work).\n")
	if !errors.As(err, &le) || len(le.Findings) != 1 || le.Findings[0].Detail != "Expected: #work; Actual: #Work" {
		t.Errorf("mixed case: %v", err)
	}
}

// MD051's options, with what markdownlint-cli2 0.24.2 reports for each.
func TestLinkFragmentOptions(t *testing.T) {
	doc := "# T\n\n## Figure One\n\n[a](#Figure-One) [b](#figure-2) [c](#figure-one)\n"
	for _, tc := range []struct{ config, want string }{
		{"default: true\n", "5 Expected: #figure-one; Actual: #Figure-One|5 "},
		{"MD051:\n  ignore_case: true\n", "5 "},
		{"MD051:\n  ignored_pattern: ^figure-\\d\n", "5 Expected: #figure-one; Actual: #Figure-One"},
		{"MD051:\n  ignored_pattern: \"(?<=x)\"\n", ""}, // a pattern Go cannot read leaves the rule to markdownlint
		{"link-fragments: false\n", ""},
	} {
		c, err := Parse([]byte(tc.config), false, false)
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, f := range c.Lint(doc) {
			if f.Rule == "MD051" {
				got = append(got, fmt.Sprintf("%d %s", f.Line, f.Detail))
			}
		}
		if strings.Join(got, "|") != tc.want {
			t.Errorf("%q:\n got  %s\n want %s", tc.config, strings.Join(got, "|"), tc.want)
		}
	}
}

// I-0473: five digest entries quoted two paragraphs of a narrative as two
// block quotes with a blank line between, flai's guard passed them for want
// of MD028, and markdownlint-cli2 0.24.2 refused the acceptance that
// followed. A write that splits a quote so is now refused, on the blank
// line; one that joins the paragraphs with a quoted blank line passes.
func TestBlankLineInBlockquoteOfI0473(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".markdownlint.yaml"), []byte("default: true\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	path := "design/digest/D-0001-the-board-keeps-its-order.md"
	before := "# D-0001 The board keeps its order\n\nS-0057's narrative records it:\n"
	err := Guard(dir, path, before, before+"\n> The operator orders the board.\n\n> Agents pull from the top.\n")
	var le *Error
	if !errors.As(err, &le) || len(le.Findings) != 1 || !strings.Contains(err.Error(), "line 6: MD028/no-blanks-blockquote Blank line inside blockquote") {
		t.Errorf("guard: %v", err)
	}
	if err := Guard(dir, path, before, before+"\n> The operator orders the board.\n>\n> Agents pull from the top.\n"); err != nil {
		t.Errorf("a quoted blank line joins the paragraphs: %v", err)
	}
	if err := Guard(dir, path, before, before+"\n> The operator orders the board.\n\nAnd:\n\n> Agents pull from the top.\n"); err != nil {
		t.Errorf("a paragraph between two quotes: %v", err)
	}
}
