package hostapi

import (
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/gittest"
	"github.com/bytepunx/system-flow/flai/internal/issues"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// The files a story that adds a host API method adds to, from the
// repository's root.
const (
	actionsPath   = "flai/internal/actions/action.go"
	actionsTests  = "flai/internal/actions/action_test.go"
	contractTests = "flai/internal/hostapi/contract_test.go"
	guardTests    = "flai/internal/hostapi/guardreads_test.go"
	writesPath    = "flai/internal/hostapi/writes_methods.go"
	writesTests   = "flai/internal/hostapi/writes_test.go"
	dashboardPath = "flaiover/src/lib/server/agent.ts"
	cliDesign     = "design/system/flai-cli.md"
)

// addition is a write a story adds to the host API: the story, the method, the
// name in Go of its table, and its action's constructor. Its table is in a
// file of its own, or, with shared, in one that has tables already, and its
// test rows in that file's tests.
type addition struct {
	story, method, table, constructor string

	shared bool
}

// inSharedFile is a with its table in the file that has tables already.
func (a addition) inSharedFile() addition {
	a.shared = true
	return a
}

// The methods three stories added at the same time, each sent back from the
// validating lane by the one before it (I-0551). S-1045 made no action, so its
// constructor is the test's.
var (
	forgePushAdded  = addition{story: "S-1042", method: "forge.push", table: "forgePush", constructor: "PushStory"}
	designInitAdded = addition{story: "S-1045", method: "design.init", table: "design", constructor: "StartDesign"}
	mainStashAdded  = addition{story: "S-1046", method: "main.stash", table: "mainStash", constructor: "SetChangesAside"}
)

// tree is the text of files, by their path from the repository's root.
type tree map[string]string

// Two stories that each add a method to the host API, the second rebased onto
// the first as the validating lane rebases it, leave nothing to settle: the
// lists they both add to are kept so that no two additions meet on a line
// (ADR-0422). It runs on this checkout's own files, with the three methods
// taken out first.
func TestTwoStoriesThatEachAddAHostAPIMethodRebaseWithNothingToSettle(t *testing.T) {
	base := withoutMethods(t, sharedFiles(t), forgePushAdded, designInitAdded, mainStashAdded)
	for _, c := range []struct{ first, second addition }{
		{forgePushAdded, designInitAdded},
		{forgePushAdded, mainStashAdded},
		{designInitAdded, mainStashAdded},
		{forgePushAdded.inSharedFile(), designInitAdded.inSharedFile()},
		{forgePushAdded.inSharedFile(), mainStashAdded.inSharedFile()},
		{designInitAdded.inSharedFile(), mainStashAdded.inSharedFile()},
	} {
		name := c.second.method + " onto " + c.first.method
		if c.first.shared {
			name += " in one file"
		}
		t.Run(name, func(t *testing.T) {
			first, second := withMethod(t, base, c.first), withMethod(t, base, c.second)
			res, got := rebased(t, base, first, second)
			if !res.Synced || len(res.Conflicts) != 0 {
				t.Fatalf("the rebase stopped (%s) on %q", res.Stopped, res.Conflicts)
			}
			for path, want := range withMethod(t, first, c.second) {
				if got[path] != want {
					t.Errorf("%s does not hold both additions as the second story would add its own to the first's; it is\n%s", path, got[path])
				}
			}
		})
	}
}

// Two methods with neighbouring names go between the same two lines of the
// dashboard's table, and of hostAPIWrites, which git cannot order: the
// conflict ADR-0422 leaves possible. Nothing else the two stories add to has
// it. Each list is rebased alone, since the rebase leaves a stop whole, naming
// the files it could merge too, when it cannot settle one of them.
func TestTwoNeighbouringMethodsStopOnTheTwoListsOfCodeKeptByNameAlone(t *testing.T) {
	base := withoutMethods(t, sharedFiles(t), mainStashAdded)
	first := withMethod(t, base, addition{story: "S-0001", method: "main.behind", table: "mainBehind", constructor: "ShowBehind"})
	second := withMethod(t, base, addition{story: "S-0002", method: "main.status", table: "mainStatus", constructor: "ShowStatus"})
	lists := []string{dashboardPath, guardTests}
	for _, path := range lists {
		t.Run(path, func(t *testing.T) {
			res, _ := rebased(t, base, tree{path: first[path]}, tree{path: second[path]})
			if res.Stopped != storygit.StopConflicts || !slices.Equal(res.Conflicts, []string{path}) {
				t.Errorf("the rebase stopped (%s) on %q, not on %s alone", res.Stopped, res.Conflicts, path)
			}
		})
	}
	t.Run("the rest", func(t *testing.T) {
		for _, path := range lists {
			delete(first, path)
			delete(second, path)
		}
		res, _ := rebased(t, base, first, second)
		if !res.Synced || len(res.Conflicts) != 0 {
			t.Errorf("the rebase stopped (%s) on %q", res.Stopped, res.Conflicts)
		}
	})
}

// The control: the same additions to the lists in the shape they had, each
// appended last, stop the rebase on every one of them, as I-0551 records.
func TestTheListsInTheirOldShapeStopTheRebase(t *testing.T) {
	realGit(t)
	base := oldLists()
	res, _ := rebased(t, base, oldLists(forgePushAdded), oldLists(mainStashAdded))
	want := slices.Sorted(maps.Keys(base))
	if got := slices.Sorted(slices.Values(res.Conflicts)); res.Stopped != storygit.StopConflicts || !slices.Equal(got, want) {
		t.Errorf("the rebase stopped (%s) on %q, not on %q", res.Stopped, got, want)
	}
}

// oldLists are the lists before ADR-0422, with added at the end of each.
func oldLists(added ...addition) tree {
	tables, examples := "specs(), usageSpecs()", "\t\tPublish(),\n"
	methods, releases := "\t'board.get',\n\t'usage.measure'", "\t{ method: 'usage.measure', release: '1.136.3' }"
	for _, a := range added {
		tables += ", " + a.table + "Specs()"
		examples += "\t\t" + a.constructor + "(),\n"
		methods += ",\n\t'" + a.method + "'"
		releases += ",\n\t{ method: '" + a.method + "', release: '1.136.3' }"
	}
	return tree{
		"flai/internal/hostapi/action_spec.go": "package hostapi\n\nfunc writeTables() []map[string]spec {\n\treturn []map[string]spec{" + tables + "}\n}\n",
		actionsPath:                            "package actions\n\nfunc Examples() []Action {\n\treturn []Action{\n" + examples + "\t}\n}\n",
		dashboardPath: "export const REQUIRED_METHODS = [\n" + methods + "\n];\n\n" +
			"export const METHOD_RELEASES: readonly { method: string; release: string }[] = [\n" + releases + "\n];\n",
	}
}

func realGit(t *testing.T) {
	t.Helper()
	if testing.Short() {
		t.Skip("integration: runs real git")
	}
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
}

// sharedFiles are this checkout's files a host API story adds to.
func sharedFiles(t *testing.T) tree {
	t.Helper()
	realGit(t)
	root := filepath.Join("..", "..", "..")
	if _, err := os.Stat(filepath.Join(root, dashboardPath)); err != nil {
		t.Skip("flaiover is not beside flai in this checkout: " + err.Error())
	}
	files := tree{}
	for _, path := range []string{actionsPath, actionsTests, contractTests, guardTests, writesPath, writesTests, dashboardPath, cliDesign} {
		data, err := os.ReadFile(filepath.Join(root, path))
		if err != nil {
			t.Fatal(err)
		}
		files[path] = string(data)
	}
	return files
}

// rebased commits base, first on the main branch, and second on a story's
// branch made from base, then rebases that branch as the validating lane
// does, and gives the result and the files as the branch then has them.
func rebased(t *testing.T, base, first, second tree) (storygit.SyncResult, tree) {
	t.Helper()
	gittest.Identity(t, "olive", "olive@example.test")
	root, git := harbour(t).Root, execx.System{}
	run := func(dir string, args ...string) {
		t.Helper()
		if out, err := git.Run(dir, "git", args...); err != nil {
			t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
		}
	}
	commit := func(dir, subject string, files tree) {
		t.Helper()
		for path, text := range files {
			writeFile(t, dir, path, []byte(text))
		}
		run(dir, "add", "-A")
		run(dir, "commit", "-q", "-m", subject)
	}
	run(root, "init", "-q", "-b", "main")
	writeFile(t, root, ".gitignore", []byte(".flai-cache/\n"))
	commit(root, "chore: the project", base)
	repo, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	const id = "S-0099"
	worktree := repo.WorktreePath(id)
	run(root, "worktree", "add", "-q", "-b", storygit.Branch(id), worktree, "main")
	commit(worktree, "feat: ["+id+"] the second method", second)
	commit(root, "feat: the first method", first)

	res, err := storygit.Rebase(storygit.SyncOptions{Runner: git, Repo: repo, Story: &workitem.Item{ID: id}, Now: t0, Files: issues.SyncFiles(repo, id, git, func() time.Time { return t0 })})
	if err != nil {
		t.Fatal(err)
	}
	got := tree{}
	for _, files := range []tree{first, second} {
		for path := range files {
			data, err := os.ReadFile(filepath.Join(worktree, path))
			if err != nil {
				t.Fatal(err)
			}
			got[path] = string(data)
		}
	}
	return res, got
}

// withoutMethods is files with what each of gone adds taken out.
func withoutMethods(t *testing.T, files tree, gone ...addition) tree {
	t.Helper()
	out := maps.Clone(files)
	for _, a := range gone {
		for _, path := range []string{actionsPath, actionsTests, contractTests} {
			out[path] = withoutDecls(t, path, out[path], a)
		}
		for path, l := range nameLists {
			list := l.read(t, path, out[path])
			list.entries = slices.DeleteFunc(list.entries, func(e namedEntry) bool { return e.method == a.method })
			out[path] = list.String()
		}
	}
	return out
}

// withMethod is files with what a story adds for a: its table with its test
// rows, its action's constructor with its example and
// its test, the host action expected of it, and its line of each list kept by
// name.
func withMethod(t *testing.T, files tree, a addition) tree {
	t.Helper()
	out := maps.Clone(files)
	out[dashboardPath] = nameLists[dashboardPath].read(t, dashboardPath, out[dashboardPath]).with(a.method,
		fmt.Sprintf("\t// %s: what %s does\n\t'%s': '1.136.3',", a.story, a.method, a.method))
	out[cliDesign] = nameLists[cliDesign].read(t, cliDesign, out[cliDesign]).with(a.method,
		fmt.Sprintf("- `%s` (`{id}`), since %s: what %s does.", a.method, a.story, a.method))
	writes := nameLists[guardTests].read(t, guardTests, out[guardTests])
	column := strings.Index(writes.entries[0].text, "//")
	out[guardTests] = writes.with(a.method, fmt.Sprintf("%-*s// what %s does", column, "\t"+strconv.Quote(a.method)+",", a.method))

	table := fmt.Sprintf(`// %[1]sAdded are the writes %[2]s adds.
func %[1]sAdded() map[string]spec { return map[string]spec{%[3]q: {}} }

func init() { registerWrites(fixedTable(%[1]sAdded)) }`, a.table, a.story, a.method)
	rows := fmt.Sprintf(`func init() {
	coverWrites(writeCover{
		table:   %[1]sAdded,
		good:    map[string]goodCall{%[2]q: {params: "{}"}},
		refused: map[string][]string{%[2]q: {"[]"}},
	})
}`, a.table, a.method)
	if a.shared {
		out[writesPath] = withDecls(t, writesPath, out[writesPath], "registerWrites", table)
		out[writesTests] = withDecls(t, writesTests, out[writesTests], "coverWrites", rows)
	} else {
		out["flai/internal/hostapi/"+a.table+"_added.go"] = "package hostapi\n\n" + table + "\n"
		out["flai/internal/hostapi/"+a.table+"_added_test.go"] = "package hostapi\n\n" + rows + "\n"
	}
	out[actionsPath] = withDecls(t, actionsPath, out[actionsPath], "example", fmt.Sprintf(`// %[1]s is the operator's %[2]s of story.
func %[1]s(story string) Action {
	return Action{Method: %[2]q, Params: map[string]any{"id": story}, Label: %[1]q, Follow: Follow{Kind: FollowRun}}
}

func init() { example(%[1]s("S-0001")) }`, a.constructor, a.method))
	out[actionsTests] = withDecls(t, actionsTests, out[actionsTests], "gives", fmt.Sprintf(`func Test%[1]s(t *testing.T) {
	gives(t, %[1]s("S-0123"), Action{Method: %[2]q, Params: map[string]any{"id": "S-0123"}, Label: %[1]q, Follow: Follow{Kind: FollowRun}})
}`, a.constructor, a.method))
	out[contractTests] = withDecls(t, contractTests, out[contractTests], "needs", fmt.Sprintf(`// %s: what %s needs
func init() { needs(%q, ActionForge) }`, a.story, a.method, a.method))
	return out
}

// nameLists are the lists kept by method name, by the file each is in.
var nameLists = map[string]nameList{
	dashboardPath: {head: "\nexport const METHODS: Readonly<Record<string, string>> = {\n", tail: "\n};\n", entry: regexp.MustCompile(`^\t'([a-z._]+)': '[0-9.]*',$`)},
	guardTests:    {head: "\nvar hostAPIWrites = []string{\n", tail: "\n}\n", entry: regexp.MustCompile(`^\t"([a-z._]+)", *// `)},
	cliDesign:     {head: "\n### The host API's methods\n", lead: "\n- ", tail: "\n\n", entry: regexp.MustCompile("^- `([a-z._]+)`")},
}

// nameList says where a file keeps a list by method name: after head, and
// after the text up to lead when it has one, until tail, one line an entry,
// each entry matching entry with the method, or the family's first, in its
// group, below the comments about it.
type nameList struct {
	head, lead, tail string
	entry            *regexp.Regexp
}

// listed is a nameList read from its file: its entries and the text around them.
type listed struct {
	before, after string
	entries       []namedEntry
}

type namedEntry struct{ method, text string }

// read is the list in text, the file path, which it fails t for when the
// list is not there, has a line it cannot read, or is not in name order.
func (l nameList) read(t *testing.T, path, text string) listed {
	t.Helper()
	start := strings.Index(text, l.head)
	if start < 0 {
		t.Fatalf("%s has no %q, where ADR-0422 has its list by method name start: change this test with the list", path, strings.TrimSpace(l.head))
	}
	start += len(l.head)
	if l.lead != "" {
		lead := strings.Index(text[start:], l.lead)
		if lead < 0 {
			t.Fatalf("%s has no list after %q", path, strings.TrimSpace(l.head))
		}
		start += lead + 1
	}
	length := strings.Index(text[start:], l.tail)
	if length < 0 {
		t.Fatalf("the list in %s after %q does not end with %q", path, strings.TrimSpace(l.head), l.tail)
	}
	out := listed{before: text[:start], after: text[start+length:]}
	var comments []string
	for line := range strings.SplitSeq(text[start:start+length], "\n") {
		if strings.HasPrefix(line, "\t//") {
			comments = append(comments, line)
			continue
		}
		m := l.entry.FindStringSubmatch(line)
		if m == nil {
			t.Fatalf("a line of the list in %s is not an entry of its own: %s", path, line)
		}
		if n := len(out.entries); n > 0 && out.entries[n-1].method >= m[1] {
			t.Fatalf("the list in %s is not in name order: %s comes after %s", path, m[1], out.entries[n-1].method)
		}
		out.entries = append(out.entries, namedEntry{m[1], strings.Join(append(comments, line), "\n")})
		comments = nil
	}
	return out
}

// with is the file with an entry added where its method goes by name.
func (l listed) with(method, text string) string {
	i, _ := slices.BinarySearchFunc(l.entries, method, func(e namedEntry, m string) int { return strings.Compare(e.method, m) })
	l.entries = slices.Insert(slices.Clone(l.entries), i, namedEntry{method, text})
	return l.String()
}

func (l listed) String() string {
	lines := make([]string, len(l.entries))
	for i, e := range l.entries {
		lines[i] = e.text
	}
	return l.before + strings.Join(lines, "\n") + l.after
}

// goDecls are the function declarations of the Go file path with, for each,
// where it starts, its comment included, and ends in text.
func goDecls(t *testing.T, path, text string) (funcs []*ast.FuncDecl, span func(*ast.FuncDecl) (start, end int)) {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, text, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range f.Decls {
		if fn, ok := d.(*ast.FuncDecl); ok {
			funcs = append(funcs, fn)
		}
	}
	return funcs, func(fn *ast.FuncDecl) (int, int) {
		start := fn.Pos()
		if fn.Doc != nil {
			start = fn.Doc.Pos()
		}
		return fset.Position(start).Offset, fset.Position(fn.End()).Offset
	}
}

// mentions reports whether fn declares or names one of the names, or holds
// one of them as a string.
func mentions(fn *ast.FuncDecl, names ...string) bool {
	found := false
	ast.Inspect(fn, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.Ident:
			found = found || slices.Contains(names, n.Name)
		case *ast.BasicLit:
			s, err := strconv.Unquote(n.Value)
			found = found || (err == nil && slices.Contains(names, s))
		}
		return !found
	})
	return found
}

// withoutDecls is the Go file path without the functions that are about a:
// its constructor, its example, its test, and its expected host action.
func withoutDecls(t *testing.T, path, text string, a addition) string {
	t.Helper()
	funcs, span := goDecls(t, path, text)
	for _, fn := range slices.Backward(funcs) {
		if mentions(fn, a.method, a.constructor, "Test"+a.constructor) {
			start, end := span(fn)
			text = strings.TrimRight(text[:start], "\n") + "\n" + strings.TrimPrefix(text[end:], "\n")
		}
	}
	return formatted(t, path, text)
}

// withDecls is the Go file path with decls added after the last function that
// calls helper, the function each addition to the file calls.
func withDecls(t *testing.T, path, text, helper, decls string) string {
	t.Helper()
	funcs, span := goDecls(t, path, text)
	end := 0
	for _, fn := range funcs {
		if fn.Name.Name != helper && mentions(fn, helper) {
			_, end = span(fn)
		}
	}
	if end == 0 {
		t.Fatalf("%s has no function that calls %s, which ADR-0422 has each addition to it call: change this test with the file", path, helper)
	}
	rest := strings.TrimLeft(text[end:], "\n")
	if rest != "" {
		rest = "\n" + rest
	}
	return formatted(t, path, text[:end]+"\n\n"+decls+"\n"+rest)
}

// formatted is text as gofmt writes it, which it fails t for when it does not parse.
func formatted(t *testing.T, path, text string) string {
	t.Helper()
	out, err := format.Source([]byte(text))
	if err != nil {
		t.Fatalf("%s with a method added or taken out does not parse: %v", path, err)
	}
	return string(out)
}
