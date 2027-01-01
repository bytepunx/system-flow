package storygit

import (
	"bytes"
	"encoding/json"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

const (
	linkImport = "\timport IdLink from './IdLink.svelte';\n"
	reviewFile = "src/Review.svelte"
)

// review is a component's source, as I-0599's Review.svelte, with early and
// late added to its imports at two places far enough apart for git to merge
// an addition at each.
func review(early, late string) string {
	return "<script lang=\"ts\">\n\timport { a } from './a';\n" + early +
		"\timport { b } from './b';\n\timport { c } from './c';\n\timport { d } from './d';\n\timport { e } from './e';\n" + late +
		"\timport { f } from './f';\n\n\tlet x = $state(a + b + c + d + e + f);\n</script>\n\n<p>{x}</p>\n"
}

// I-0599, ADR-0437: an import both sides added with one text is taken out
// where the branch put it, and kept where main has it, whichever comes first.
func TestTakeOutImportKeepsMainsCopy(t *testing.T) {
	block := "import {\n\tone,\n\ttwo\n} from './both';\n"
	top, mid := "import { a } from './a';\n", "import { b } from './b';\nimport { c } from './c';\n"
	code := "\nvi.mock('./x', () => ({ r: /['\"`{]/, t: `${a / 2} import q from './q';` }));\n"
	module := "<script module>\n\timport M from './M.svelte';\n</script>\n\n"
	for name, c := range map[string]struct{ file, old, main, branch, rebased, want string }{
		"main's copy first":     {reviewFile, review("", ""), review(linkImport, ""), review("", linkImport), review(linkImport, linkImport), review(linkImport, "")},
		"the branch's first":    {reviewFile, review("", ""), review("", linkImport), review(linkImport, ""), review(linkImport, linkImport), review("", linkImport)},
		"one beside the other":  {reviewFile, review("", ""), review(linkImport, ""), review(linkImport, ""), review(linkImport+linkImport, ""), review(linkImport, "")},
		"an import on lines":    {"a.ts", top + mid, top + block + mid, top + mid + block, top + block + mid + block, top + block + mid},
		"after other code":      {"a.test.ts", top + code + mid, top + code + block + mid, top + code + mid + block, top + code + block + mid + block, top + code + block + mid},
		"before and after code": {"a.js", top + code + mid, block + top + code + mid, top + code + mid + block, block + top + code + mid + block, block + top + code + mid},
		"one of two scripts":    {reviewFile, module + review("", ""), module + review(linkImport, ""), module + review("", linkImport), module + review(linkImport, linkImport), module + review(linkImport, "")},
		"two imports":           {"a.ts", top + mid, block + "import './z.css'\n" + top + mid, top + mid + "import './z.css'\n" + block, block + "import './z.css'\n" + top + mid + "import './z.css'\n" + block, block + "import './z.css'\n" + top + mid},
		"lines ended by CRLF":   {"a.ts", "import a from 'a';\r\nlet x;\r\n", "import b from 'b';\r\nimport a from 'a';\r\nlet x;\r\n", "import a from 'a';\r\nimport b from 'b';\r\nlet x;\r\n", "import b from 'b';\r\nimport a from 'a';\r\nimport b from 'b';\r\nlet x;\r\n", "import b from 'b';\r\nimport a from 'a';\r\nlet x;\r\n"},
		"between blank lines":   {"a.ts", top + "\n" + mid, block + top + "\n" + mid, top + "\n" + block + "\n" + mid, block + top + "\n" + block + "\n" + mid, block + top + "\n" + mid},
		"last, after a blank":   {"a.ts", top + mid, top + block + mid, top + mid + "\n" + block, top + block + mid + "\n" + block, top + block + mid},
		"spaces end the file":   {"a.ts", top + mid, top + block + mid, top + mid + "\n" + block + "  ", top + block + mid + "\n" + block + "  ", top + block + mid + "\n  "},
		"first, before a blank": {"a.ts", top + mid, top + mid + block, block + "\n" + top + mid, block + "\n" + top + mid + block, top + mid + block},
		"the script's last":     {reviewFile, "<script>\n" + top + mid + "</script>\n", "<script>\n" + block + top + mid + "</script>\n", "<script>\n" + top + mid + "\n" + block + "</script>\n", "<script>\n" + block + top + mid + "\n" + block + "</script>\n", "<script>\n" + block + top + mid + "</script>\n"},
		"the script's first":    {reviewFile, "<script>\n" + top + mid + "</script>\n", "<script>\n" + top + mid + block + "</script>\n", "<script>\n" + block + "\n" + top + mid + "</script>\n", "<script>\n" + block + "\n" + top + mid + block + "</script>\n", "<script>\n" + top + mid + block + "</script>\n"},
		"under a block comment": {"a.ts", top + "/**\n * b\n */\n" + mid + "f();\n", block + top + "/**\n * b\n */\n" + mid + "f();\n", top + "/**\n * b\n */\n" + block + mid + "/**\n * f\n */\nf();\n", block + top + "/**\n * b\n */\n" + block + mid + "/**\n * f\n */\nf();\n", block + top + "/**\n * b\n */\n" + mid + "/**\n * f\n */\nf();\n"},
		"under main's comment":  {"a.ts", "// the header\n" + top + mid, "// the header\n" + top + mid + block, "// the header\n" + block + top + mid, "// the header\n" + block + top + mid + block, "// the header\n" + top + mid + block},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := TakeOutImport(c.file, c.old, c.main, c.branch, c.rebased)
			if err != nil || got != c.want {
				t.Errorf("error %v, got:\n%s\nwant:\n%s", err, got, c.want)
			}
		})
	}
}

// ADR-0437: what is not an import both sides added once, with one text, in
// one script, is left alone, and nothing is said of it.
func TestTakeOutImportLeavesWhatIsNotDoubled(t *testing.T) {
	two := "<script module>\n" + linkImport + "</script>\n\n"
	named := func(names string) string { return "\timport { " + names + " } from './names';\n" }
	tmpl := "const t = `\nimport q from './q';\n`;\n"
	comment := "/*\nimport q from './q';\n*/\n// import q from './q';\n"
	q := "import q from './q';\n"
	call := "import('./q');\n"
	for name, c := range map[string]struct{ file, old, main, branch, rebased string }{
		"other text, one module":    {reviewFile, review("", ""), review(named("g"), ""), review("", named("g, h")), review(named("g"), named("g, h"))},
		"a component's two scripts": {reviewFile, review("", ""), two + review("", ""), review(linkImport, ""), two + review(linkImport, "")},
		"held twice before":         {reviewFile, review(linkImport, linkImport), review(linkImport, linkImport), review(linkImport, linkImport), review(linkImport, linkImport)},
		"held once before":          {reviewFile, review(linkImport, ""), review(linkImport, ""), review(linkImport, linkImport), review(linkImport, linkImport)},
		"doubled by the branch":     {"a.ts", "let x;\n", q + "let x;\n", q + "let x;\n" + q, q + "let x;\n" + q},
		"in a template":             {"a.ts", "let x;\n", "let x;\n" + q, tmpl + "let x;\n", tmpl + "let x;\n" + q},
		"in a comment":              {"a.ts", "let x;\n", "let x;\n" + q, comment + "let x;\n", comment + "let x;\n" + q},
		"in a module's declaration": {"a.ts", "let x;\n", "declare module 'm' {\n" + q + "}\nlet x;\n", "let x;\n" + q, "declare module 'm' {\n" + q + "}\nlet x;\n" + q},
		"a call of import":          {"a.ts", "let x;\n", call + "let x;\n", "let x;\n" + call, call + "let x;\n" + call},
		"outside any script":        {reviewFile, "<p>x</p>\n", "<!--\n<script>\n" + q + "</script>\n-->\n<p>x</p>\n", "<p>x</p>\n" + q, "<!--\n<script>\n" + q + "</script>\n-->\n<p>x</p>\n" + q},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := TakeOutImport(c.file, c.old, c.main, c.branch, c.rebased)
			if err != nil || got != c.rebased {
				t.Errorf("error %v, got:\n%s\nwant it unchanged:\n%s", err, got, c.rebased)
			}
		})
	}
}

// ADR-0437: a script that cannot be read, or a branch's copy that is more
// than its own lines, leaves the file, with an error that says why.
func TestTakeOutImportSaysWhyItLeavesAFile(t *testing.T) {
	q := "import q from './q';\n"
	with := func(script string) string { return "<script>\n" + script + "</script>\n" }
	for name, c := range map[string]struct{ file, old, main, branch, rebased, says string }{
		"a string not closed":      {"a.ts", "", q, q, q + "let x = 'a;\n", "the string on line 2 is not closed"},
		"a template not closed":    {"a.ts", "", q, q, q + "let x = `a;\n", "the template on line 2 is not closed"},
		"a comment not closed":     {"a.ts", "", q, q, q + "/* a\n", "the comment on line 2 is not closed"},
		"an expression not closed": {"a.ts", "", q, q, q + "x = /a\n", "the regular expression on line 2 is not closed"},
		"a bracket not closed":     {"a.ts", "", q, q, q + "f(\n", `a "(" is open at the end`},
		"a bracket closing none":   {"a.ts", "", q, q, q + "f)\n", `the ")" on line 2 closes nothing`},
		"brackets crossed":         {"a.ts", "", q, q, q + "f(]\n", `the "]" on line 2 closes a "("`},
		"an import cut short":      {"a.ts", "", q, q, q + "import {\n", "the import on line 2 does not end"},
		"an import git marked":     {"a.ts", "", q, q, "import { a\n<<<<<<< x\n", `the import on line 1 holds a "<"`},
		"old's script":             {"a.ts", "f(\n", q, q, q + q, `a "(" is open at the end`},
		"a script not closed":      {reviewFile, "", "", "", "<p/>\n<script>\n" + q, "the script on line 2 is not closed"},
		"a second script":          {reviewFile, "", "", "", with(q) + with(q), "line 4 starts a second instance script"},
		"a comment of its own":     {"a.ts", "let x;\n", q + "let x;\n", "let x;\n// @ts-expect-error no types\n" + q, q + "let x;\n// @ts-expect-error no types\n" + q, "the copy on line 4 stands under a comment of its own"},
		"a block of its own":       {"a.ts", "let x;\n", q + "let x;\n", "let x;\n/* why\n */\n" + q, q + "let x;\n/* why\n */\n" + q, "the copy on line 5 stands under a comment of its own"},
		"other text on its line":   {"a.ts", "let x;\n", q + "let x;\n", "let x;\n" + strings.TrimSpace(q) + " // why\n", q + "let x;\n" + strings.TrimSpace(q) + " // why\n", "the copy on line 3 shares its line with other text"},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := TakeOutImport(c.file, c.old, c.main, c.branch, c.rebased)
			if got != c.rebased || !errors.Is(err, ErrImportLeft) || !strings.Contains(err.Error(), c.says) || !strings.Contains(err.Error(), c.file) {
				t.Errorf("error %v, want one of %s saying %q; got:\n%s", err, c.file, c.says, got)
			}
		})
	}
}

// ADR-0437: an import that cannot be settled stays twice, and another of the
// same file is still taken out.
func TestTakeOutImportSettlesWhatItCanOfAFile(t *testing.T) {
	q, z, why := "import q from './q';\n", "import z from './z';\n", "import q from './q'; // why\n"
	got, err := TakeOutImport("a.ts", "let x;\n", q+z+"let x;\n", "let x;\n"+why+z, q+z+"let x;\n"+why+z)
	if want := q + z + "let x;\n" + why; got != want || !errors.Is(err, ErrImportLeft) || !strings.Contains(err.Error(), "the copy on line 4 shares its line") {
		t.Errorf("error %v, got:\n%s\nwant:\n%s", err, got, want)
	}
}

// fakeGit answers git by its arguments, joined by spaces, and fails one it
// has no answer for, so that SettleImports is tested without git.
type fakeGit struct {
	execx.Runner
	out map[string]string
	ran []string
}

func (g *fakeGit) Run(_, _ string, args ...string) (string, error) {
	call := strings.Join(args, " ")
	g.ran = append(g.ran, call)
	out, ok := g.out[call]
	if !ok {
		return "", errors.New("git said no to " + call)
	}
	return out, nil
}

// fakeDoubled is a folder whose reviewFile a rebase doubled an import in,
// and a git that shows its versions old, main, and branch.
func fakeDoubled(t *testing.T) (string, *fakeGit) {
	t.Helper()
	dir := t.TempDir()
	writeText(t, dir, reviewFile, review(linkImport, linkImport))
	diff := "-c core.quotePath=false diff --name-only --no-renames old "
	return dir, &fakeGit{out: map[string]string{
		diff + "branch": "README.md\n" + reviewFile, diff + "main": reviewFile,
		"show old:" + reviewFile: review("", ""), "show main:" + reviewFile: review(linkImport, ""), "show branch:" + reviewFile: review("", linkImport),
		"add -- " + reviewFile: "", "commit -q -m fix: [S-1053] take out the import main added too": "",
	}}
}

// ADR-0437: a file both sides changed is written, added, and committed; one
// only one side changed is not read.
func TestSettleImportsCommitsWhatItTookOut(t *testing.T) {
	dir, g := fakeDoubled(t)
	written, left, err := SettleImports(g, dir, "main", "old", "branch", "S-1053")
	if err != nil || len(left) != 0 || !slices.Equal(written, []string{reviewFile}) {
		t.Fatalf("written %v, left %v, error %v", written, left, err)
	}
	if got, _ := os.ReadFile(filepath.Join(dir, reviewFile)); string(got) != review(linkImport, "") {
		t.Errorf("the file:\n%s", got)
	}
	if last := g.ran[len(g.ran)-1]; !strings.HasPrefix(last, "commit ") {
		t.Errorf("last ran git %s", last)
	}

	dir, g = fakeDoubled(t)
	g.out["-c core.quotePath=false diff --name-only --no-renames old main"] = "README.md"
	written, left, err = SettleImports(g, dir, "main", "old", "branch", "S-1053")
	if err != nil || len(left) != 0 || len(written) != 0 || len(g.ran) != 2 {
		t.Errorf("a file main did not change: written %v, left %v, error %v, ran %q", written, left, err, g.ran)
	}
}

// ADR-0437: what git or the file refuses leaves the file as the rebase made
// it, and a file written and not committed is an error naming what to commit.
func TestSettleImportsSaysWhatFailed(t *testing.T) {
	for name, c := range map[string]struct {
		fail  string // the git call that fails
		file  string // the file's content, when not doubled's
		left  string // what left says
		err   string // what the error says
		wrote bool
	}{
		"the branch's paths":   {fail: "-c core.quotePath=false diff --name-only --no-renames old branch", err: "list the paths the branch in"},
		"main's paths":         {fail: "-c core.quotePath=false diff --name-only --no-renames old main", err: "list the paths main changed since old"},
		"a version":            {fail: "show main:" + reviewFile, left: "git cannot show it at main: git said no to show main:"},
		"a script not read":    {file: "<script>\n" + linkImport, left: "the script on line 1 is not closed"},
		"what it wrote, added": {fail: "add -- " + reviewFile, err: `git add -- src/Review.svelte and commit it as "fix: [S-1053] take out the import main added too"`, wrote: true},
		"its commit":           {fail: "commit -q -m fix: [S-1053] take out the import main added too", err: "commit src/Review.svelte without the import main added too", wrote: true},
	} {
		t.Run(name, func(t *testing.T) {
			dir, g := fakeDoubled(t)
			delete(g.out, c.fail)
			before := review(linkImport, linkImport)
			if c.file != "" {
				before = c.file
				writeText(t, dir, reviewFile, before)
			}
			written, left, err := SettleImports(g, dir, "main", "old", "branch", "S-1053")
			if c.err == "" && err != nil || c.err != "" && (err == nil || !strings.Contains(err.Error(), c.err)) {
				t.Errorf("error %v, want %q", err, c.err)
			}
			if c.left == "" && len(left) != 0 || c.left != "" && (len(left) != 1 || !strings.Contains(left[0].Error(), c.left)) {
				t.Errorf("left %v, want %q", left, c.left)
			}
			if (len(written) == 1) != c.wrote {
				t.Errorf("written %v", written)
			}
			if got, _ := os.ReadFile(filepath.Join(dir, reviewFile)); !c.wrote && string(got) != before {
				t.Errorf("the file is changed:\n%s", got)
			}
		})
	}
	if written, left, err := SettleImports(&fakeGit{}, t.TempDir(), "main", "", "branch", "S-1053"); err != nil || written != nil || left != nil {
		t.Errorf("with no old base: %v %v %v", written, left, err)
	}
}

// ADR-0437: after the sync's rebase, what could not be read is logged and the
// sync stands, and a file written and not committed is an error that says to
// sync again.
func TestSettleImportsInASync(t *testing.T) {
	story := &workitem.Item{ID: "S-1053"}
	for name, c := range map[string]struct{ fail, file, logs, err string }{
		"a script":  {file: "<script>\n" + linkImport, logs: "the script on line 1 is not closed"},
		"a version": {fail: "show old:" + reviewFile, logs: "git cannot show it at old"},
		"the paths": {fail: "-c core.quotePath=false diff --name-only --no-renames old main", logs: "imports both sides added not taken out"},
		"a commit":  {fail: "add -- " + reviewFile, err: "then run flai stream sync S-1053 again"},
	} {
		t.Run(name, func(t *testing.T) {
			dir, g := fakeDoubled(t)
			delete(g.out, c.fail)
			if c.file != "" {
				writeText(t, dir, reviewFile, c.file)
			}
			var logged bytes.Buffer
			res := SyncResult{Imports: []string{}}
			err := settleImports(SyncOptions{Runner: g, Story: story, Log: slog.New(slog.NewTextHandler(&logged, nil))}, dir, "main", "old", "branch", &res)
			if c.err == "" && err != nil || c.err != "" && (err == nil || !strings.Contains(err.Error(), c.err)) {
				t.Errorf("error %v, want %q", err, c.err)
			}
			if !strings.Contains(logged.String(), c.logs) || c.logs != "" && !strings.Contains(logged.String(), "level=WARN") {
				t.Errorf("logged %s, want %q", logged.String(), c.logs)
			}
			if len(res.Imports) != 0 {
				t.Errorf("imports %v", res.Imports)
			}
		})
	}
}

// reviewProject is syncProject with reviewFile on main, and story S-1053 in
// progress, whose branch imports IdLink late in it.
func reviewProject(t *testing.T) (*workitem.Repo, *workitem.Item, string) {
	t.Helper()
	repo := syncProject(t)
	writeText(t, repo.MainRoot, reviewFile, review("", ""))
	git(t, repo.MainRoot, "add", "-A")
	git(t, repo.MainRoot, "commit", "-q", "-m", "feat: a review")
	story, wt := openStory(t, repo, "S-1053", reviewFile, "docs")
	writeText(t, wt, reviewFile, review("", linkImport))
	git(t, wt, "commit", "-q", "-am", "feat: [S-1053] link the ID")
	return repo, story, wt
}

// importOnMain commits main's copy of the import early in reviewFile.
func importOnMain(t *testing.T, repo *workitem.Repo) {
	t.Helper()
	writeText(t, repo.MainRoot, reviewFile, review(linkImport, ""))
	git(t, repo.MainRoot, "commit", "-q", "-am", "feat: [S-1082] link the ID")
}

// takenOut fails t unless the rebased worktree wt holds want as reviewFile,
// its newest commits have the subjects given, and it is clean.
func takenOut(t *testing.T, wt, want string, subjects ...string) {
	t.Helper()
	if got, _ := os.ReadFile(filepath.Join(wt, reviewFile)); string(got) != want {
		t.Errorf("the component:\n%s\nwant:\n%s", got, want)
	}
	if got, _ := (execx.System{}).Run(wt, "git", "log", "--format=%s", "main..HEAD"); got != strings.Join(subjects, "\n") {
		t.Errorf("the branch's commits:\n%s\nwant:\n%s", got, strings.Join(subjects, "\n"))
	}
	if dirty, err := Uncommitted(execx.System{}, wt); err != nil || len(dirty) != 0 {
		t.Errorf("uncommitted: %v %v", dirty, err)
	}
}

// I-0599, ADR-0437: S-1053 and S-1082 each added one import to
// Review.svelte, on different lines. The rebase over S-1082's applies
// cleanly with both; the sync takes the branch's out in one commit and names
// the file. A sync over a newer main then finds nothing doubled.
func TestSyncTakesOutTheImportMainAddedToo(t *testing.T) {
	repo, story, wt := reviewProject(t)
	importOnMain(t, repo)

	res, err := Sync(syncOptions(repo, story))
	if err != nil || !res.Synced || !slices.Equal(res.Imports, []string{reviewFile}) {
		t.Fatalf("sync: %+v %v", res, err)
	}
	subjects := []string{"fix: [S-1053] take out the import main added too", "feat: [S-1053] link the ID"}
	takenOut(t, wt, review(linkImport, ""), subjects...)
	if data, _ := json.Marshal(res); !strings.Contains(string(data), `"imports":["src/Review.svelte"]`) {
		t.Errorf("json: %s", data)
	}

	writeText(t, repo.MainRoot, reviewFile, strings.Replace(review(linkImport, ""), "<p>", "<p class=\"x\">", 1))
	git(t, repo.MainRoot, "commit", "-q", "-am", "feat: [S-1090] a class")
	res, err = Sync(syncOptions(repo, story))
	if err != nil || !res.Synced || len(res.Imports) != 0 || res.Imports == nil {
		t.Fatalf("the second sync: %+v %v", res, err)
	}
	takenOut(t, wt, strings.Replace(review(linkImport, ""), "<p>", "<p class=\"x\">", 1), subjects...)
}

// ADR-0437, ADR-0294: a rebase that stopped and that the agent resolved takes
// the doubled import out once the sync run again has finished it.
func TestSyncTakesOutTheImportAfterARebaseItContinued(t *testing.T) {
	repo, story, wt := reviewProject(t)
	write(t, wt, "docs/guide.md", "the branch's\n")
	git(t, wt, "commit", "-q", "-am", "docs: [S-1053] the guide")
	write(t, repo.MainRoot, "docs/guide.md", "main's\n")
	importOnMain(t, repo)

	res, err := Sync(syncOptions(repo, story))
	if err != nil || res.Stopped != StopConflicts || len(res.Imports) != 0 {
		t.Fatalf("the first sync: %+v %v", res, err)
	}
	write(t, wt, "docs/guide.md", "both\n")
	git(t, wt, "add", "docs/guide.md")
	res, err = Sync(syncOptions(repo, story))
	if err != nil || !res.Synced || !res.Resumed || !slices.Equal(res.Imports, []string{reviewFile}) {
		t.Fatalf("the second sync: %+v %v", res, err)
	}
	takenOut(t, wt, review(linkImport, ""), "fix: [S-1053] take out the import main added too", "docs: [S-1053] the guide", "feat: [S-1053] link the ID")
}

// ADR-0437: a sync that doubles no import makes no commit, a file main did
// not change among them.
func TestSyncLeavesAnImportTheBranchAloneAdded(t *testing.T) {
	repo, story, wt := reviewProject(t)
	commitFiles(t, repo.MainRoot, "docs: main's", "docs/main.md")
	res, err := Sync(syncOptions(repo, story))
	if err != nil || !res.Synced || len(res.Imports) != 0 {
		t.Fatalf("sync: %+v %v", res, err)
	}
	takenOut(t, wt, review("", linkImport), "feat: [S-1053] link the ID")
}
