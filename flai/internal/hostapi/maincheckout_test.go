package hostapi

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/channel"
	"github.com/bytepunx/system-flow/flai/internal/execx"
)

// stashAt is the host's clock in main.stash's tests.
var stashAt = time.Date(2026, 12, 25, 1, 20, 0, 0, time.FixedZone("CET", 3600))

// stashGit is a git that answers each command line, its args joined by
// spaces, as given, refuses any other, and records each it is asked.
type stashGit struct {
	answers map[string]string
	asked   []string
}

func (g *stashGit) Run(_, _ string, args ...string) (string, error) {
	line := strings.Join(args, " ")
	g.asked = append(g.asked, line)
	if out, ok := g.answers[line]; ok {
		return out, nil
	}
	return "", errors.New("exit status 1")
}

func (g *stashGit) RunInput(dir, name, _ string, args ...string) (string, error) {
	return g.Run(dir, name, args...)
}

func (*stashGit) LookPath(name string) (string, error) { return name, nil }

// pushed reports whether g was asked to push a stash.
func (g *stashGit) pushed() bool {
	return slices.ContainsFunc(g.asked, func(l string) bool { return strings.Contains(l, "stash push") })
}

// stashMethod is main.stash at stashAt with git g.
func stashMethod(g execx.Runner) channel.Method {
	now := func() time.Time { return stashAt }
	return methodsFrom(map[string]spec{methodMainStash: mainStashSpec(now, func(context.Context) execx.Runner { return g })}, nil, now, Host{})[methodMainStash]
}

// dirtyStatus is git status --porcelain as DirtyFiles asks for it.
const dirtyStatus = "-c core.quotePath=false status --porcelain --no-renames --untracked-files=all"

// cleanMain is a git whose main checkout at root has a.txt changed and
// new.txt untracked, waits on no rebase or merge, and stashes the two for
// S-0123's dirty_main hold.
func cleanMain(root string) *stashGit {
	return &stashGit{answers: map[string]string{
		"rev-parse --git-path rebase-merge": filepath.Join(root, "no-rebase-merge"),
		"rev-parse --git-path rebase-apply": filepath.Join(root, "no-rebase-apply"),
		dirtyStatus:                         " M a.txt\n?? new.txt\n M b.txt\n",
		"--literal-pathspecs stash push --include-untracked --message=flai: dirty_main hold for S-0123 at 2026-12-25T00:20:00Z -- a.txt new.txt": "Saved working directory and index state On main: flai: dirty_main hold for S-0123 at 2026-12-25T00:20:00Z\n",
		"log --walk-reflogs -1 --format=%H%x00%gs refs/stash": "0123abcd\x00On main: flai: dirty_main hold for S-0123 at 2026-12-25T00:20:00Z\n",
	}}
}

const stashParams = `{"paths":["a.txt","new.txt"],"hold":"dirty_main","story":"S-0123",` + rid + `}`

// S-1046 criterion 1: main.stash asks git to stash the paths given alone,
// untracked ones among them, under a name that says which hold and when, in
// UTC, and answers the name and the stash commit.
func TestMainStashPushesOnlyThePathsGivenUnderTheHoldsName(t *testing.T) {
	root := t.TempDir()
	g := cleanMain(root)
	res, e := stashMethod(g)(context.Background(), channel.Project{Root: root}, json.RawMessage(stashParams))
	if e != nil {
		t.Fatal(e)
	}
	var got MainStash
	if err := json.Unmarshal(res.(Written).Data, &got); err != nil {
		t.Fatal(err)
	}
	want := MainStash{Stash: "flai: dirty_main hold for S-0123 at 2026-12-25T00:20:00Z", Commit: "0123abcd", Paths: []string{"a.txt", "new.txt"}}
	if got.Stash != want.Stash || got.Commit != want.Commit || !slices.Equal(got.Paths, want.Paths) {
		t.Errorf("answered %+v, want %+v", got, want)
	}
	for _, l := range g.asked {
		if strings.Contains(l, "stash drop") || strings.Contains(l, "stash pop") || strings.Contains(l, "stash apply") {
			t.Errorf("main.stash asked git %q: it never drops, pops, or applies a stash", l)
		}
	}
	// without a story, the name leaves it out
	if name := stashName(mainStashAsk{Hold: "dirty_main"}, stashAt); name != "flai: dirty_main hold at 2026-12-25T00:20:00Z" {
		t.Errorf("a hold of no story is named %q", name)
	}
}

// S-1046 criterion 3: main.stash's run record, which run.status serves and
// the dashboard's Set the changes aside follows, ends done naming the stash
// the changes are in, so the button can show where they went.
func TestMainStashsRunRecordNamesTheStash(t *testing.T) {
	root := t.TempDir()
	now := func() time.Time { return stashAt }
	g := cleanMain(root)
	host := Host{Requests: inMemory()}
	m := methodsFrom(map[string]spec{
		methodMainStash: mainStashSpec(now, func(context.Context) execx.Runner { return g }),
		"run.status": {reads: true, build: func(_ channel.Project, raw json.RawMessage) ([]string, string, *channel.Error) {
			_, e := runStatusOf(raw)
			return nil, "", e
		}, do: runStatus},
	}, nil, now, host)
	p := channel.Project{Root: root}
	if _, e := m[methodMainStash](context.Background(), p, json.RawMessage(stashParams)); e != nil {
		t.Fatal(e)
	}
	a, e := runStatusAsk(t, m, p, "req-00000001")
	if want := "Set aside in the stash flai: dirty_main hold for S-0123 at 2026-12-25T00:20:00Z"; e != nil || a.State != RunEnded || a.Outcome != "done" || a.Detail != want {
		t.Errorf("run.status of main.stash: %+v %+v, want done with detail %q", a, e, want)
	}
	if d := mainStashRan(Written{Data: []byte(`{}`)}); d != "" {
		t.Errorf("an answer naming no stash gives the detail %q, want none", d)
	}
}

// S-1046 criterion 1: a path not among the main checkout's uncommitted
// changes, a rebase waiting there, and a merge waiting there are each
// refused, saying why, and nothing is stashed.
func TestMainStashRefusesAndStashesNothing(t *testing.T) {
	root := t.TempDir()
	cases := map[string]struct {
		git    func(g *stashGit)
		params string
		reason string
		paths  []string
		says   string
	}{
		"a path not changed": {func(*stashGit) {}, `{"paths":["a.txt","c.txt","d.txt"],"hold":"dirty_main",` + rid + `}`, MainStashNotUncommitted, []string{"c.txt", "d.txt"}, "c.txt, d.txt are not among the main checkout's uncommitted changes"},
		"a rebase": {func(g *stashGit) {
			g.answers["rev-parse --git-path rebase-apply"] = root
		}, stashParams, MainStashRebase, nil, "mid-rebase"},
		"a merge": {func(g *stashGit) {
			g.answers["rev-parse -q --verify MERGE_HEAD"] = "abc1234\n"
		}, stashParams, MainStashMerge, nil, "mid-merge"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			g := cleanMain(root)
			c.git(g)
			_, e := stashMethod(g)(context.Background(), channel.Project{Root: root}, json.RawMessage(c.params))
			if e == nil || e.Code != Refused || !strings.Contains(e.Message, c.says) || !strings.HasPrefix(e.Message, "nothing was set aside: ") {
				t.Fatalf("refused with %+v, want Refused saying %q", e, c.says)
			}
			if r, ok := e.Data.(MainStashRefusal); !ok || r.Reason != c.reason || !slices.Equal(r.Paths, c.paths) {
				t.Errorf("the refusal's data is %+v, want reason %s and paths %v", e.Data, c.reason, c.paths)
			}
			if g.pushed() {
				t.Errorf("a refused main.stash stashed: %q", g.asked)
			}
		})
	}
}

// main.stash's params are checked before git is asked anything: paths, at
// least one, each a clean path inside the repository; the hold's kind; a
// story's ID when given; and a request ID.
func TestMainStashRefusesWhatIsNotAHoldsPaths(t *testing.T) {
	for _, params := range []string{
		`{"paths":[],"hold":"dirty_main",` + rid + `}`,
		`{"hold":"dirty_main",` + rid + `}`,
		`{"paths":"a.txt","hold":"dirty_main",` + rid + `}`,
		`{"paths":[""],"hold":"dirty_main",` + rid + `}`,
		`{"paths":["."],"hold":"dirty_main",` + rid + `}`,
		`{"paths":["/etc/passwd"],"hold":"dirty_main",` + rid + `}`,
		`{"paths":[".."],"hold":"dirty_main",` + rid + `}`,
		`{"paths":["../x"],"hold":"dirty_main",` + rid + `}`,
		`{"paths":["a/../../x"],"hold":"dirty_main",` + rid + `}`,
		`{"paths":["a//b"],"hold":"dirty_main",` + rid + `}`,
		`{"paths":["dir/"],"hold":"dirty_main",` + rid + `}`,
		`{"paths":["a\nb"],"hold":"dirty_main",` + rid + `}`,
		`{"paths":["a.txt"],` + rid + `}`,
		`{"paths":["a.txt"],"hold":"Dirty Main",` + rid + `}`,
		`{"paths":["a.txt"],"hold":"--force",` + rid + `}`,
		`{"paths":["a.txt"],"hold":"dirty_main","story":"T-0001",` + rid + `}`,
		`{"paths":["a.txt"],"hold":"dirty_main","story":"S-1 --all",` + rid + `}`,
		`{"paths":["a.txt"],"hold":"dirty_main"}`,
		`["a.txt"]`,
	} {
		g := cleanMain(t.TempDir())
		_, e := stashMethod(g)(context.Background(), channel.Project{Root: t.TempDir()}, json.RawMessage(params))
		if e == nil || e.Code != channel.CodeInvalidParams || len(g.asked) != 0 {
			t.Errorf("%s: error %+v, asked git %q", params, e, g.asked)
		}
	}
}

// main.stash is a write the host serves, under no host action, as its spec
// table and the action lookup both see.
func TestMainStashIsAWriteUnderNoHostAction(t *testing.T) {
	if _, ok := writeMethods(nil, time.Now, Host{})[methodMainStash]; !ok {
		t.Fatal("writeMethods makes no main.stash")
	}
	if action, ok := writeAction(methodMainStash); !ok || action != "" {
		t.Errorf("main.stash is a write needing %q (%v), want one needing no host action", action, ok)
	}
	if sp, _ := writeSpec(methodMainStash); sp.reads || sp.do == nil {
		t.Errorf("main.stash is answered in flai serve's process and is not a read: %+v", sp)
	}
}

// S-1046 criteria 1 and 5, with real git: main.stash sets aside the paths
// given alone, a changed file and an untracked one, while another changed
// file and another untracked one stay in the working tree; the stash holds
// the two named, under the name answered, which git stash list shows. A path
// no longer changed, a rebase waiting, a merge waiting, and no paths at all
// are refused, and stash nothing more.
func TestMainStashSetsAsideOnlyTheHoldsPathsInTheMainCheckout(t *testing.T) {
	if testing.Short() {
		t.Skip("integration: runs real git")
	}
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	root := t.TempDir()
	write := func(rel, content string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(filepath.Join(root, rel)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, rel), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("docs/a.md", "a\n")
	write("b.txt", "b\n")
	gitIn(t, root, "init", "-q", "-b", "main")
	gitIn(t, root, "config", "user.email", "t@t")
	gitIn(t, root, "config", "user.name", "t")
	gitIn(t, root, "config", "commit.gpgsign", "false")
	gitIn(t, root, "add", "-A")
	gitIn(t, root, "commit", "-q", "-m", "one")
	write("docs/a.md", "a changed\n")
	write("b.txt", "b changed\n")
	write("new/c.txt", "c\n")
	write("d.txt", "d\n")

	p := channel.Project{Key: "quay", Name: "Quay", Root: root}
	now := func() time.Time { return stashAt }
	m := writeMethods(nil, now, Host{})[methodMainStash]
	call := func(n int, params string) (any, *channel.Error) {
		return m(context.Background(), p, json.RawMessage(strings.Replace(params, rid, queueRid(n), 1)))
	}

	res, e := call(1, `{"paths":["docs/a.md","new/c.txt"],"hold":"dirty_main","story":"S-0123",`+rid+`}`)
	if e != nil {
		t.Fatal(e)
	}
	var got MainStash
	if err := json.Unmarshal(res.(Written).Data, &got); err != nil {
		t.Fatal(err)
	}
	name := "flai: dirty_main hold for S-0123 at 2026-12-25T00:20:00Z"
	if got.Stash != name || got.Commit != strings.TrimSpace(gitIn(t, root, "rev-parse", "stash@{0}")) {
		t.Errorf("answered %+v, want the stash %q at stash@{0}", got, name)
	}
	if list := gitIn(t, root, "stash", "list"); strings.Count(list, "\n") != 1 || !strings.Contains(list, ": "+name+"\n") {
		t.Errorf("git stash list is %q, want the one stash named %q", list, name)
	}
	if status := gitIn(t, root, "status", "--porcelain", "--untracked-files=all"); status != " M b.txt\n?? d.txt\n" {
		t.Errorf("the working tree keeps %q, want b.txt changed and d.txt untracked alone", status)
	}
	if tracked := gitIn(t, root, "diff", "--name-only", "stash@{0}^1", "stash@{0}"); tracked != "docs/a.md\n" {
		t.Errorf("the stash holds the tracked changes %q, want docs/a.md alone", tracked)
	}
	if untracked := gitIn(t, root, "ls-tree", "-r", "--name-only", "stash@{0}^3"); untracked != "new/c.txt\n" {
		t.Errorf("the stash holds the untracked files %q, want new/c.txt alone", untracked)
	}

	stashes := func() int { return strings.Count(gitIn(t, root, "stash", "list"), "\n") }
	if _, e := call(2, `{"paths":["docs/a.md"],"hold":"dirty_main",`+rid+`}`); e == nil || e.Code != Refused || !strings.Contains(e.Message, "docs/a.md is not among") {
		t.Errorf("a path set aside already: %+v", e)
	}
	if _, e := call(3, `{"paths":[],"hold":"dirty_main",`+rid+`}`); e == nil || e.Code != channel.CodeInvalidParams {
		t.Errorf("no paths: %+v", e)
	}
	if err := os.WriteFile(filepath.Join(root, ".git", "MERGE_HEAD"), []byte(strings.TrimSpace(gitIn(t, root, "rev-parse", "HEAD"))+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, e := call(4, `{"paths":["b.txt"],"hold":"dirty_main",`+rid+`}`); e == nil || e.Code != Refused || !strings.Contains(e.Message, "mid-merge") {
		t.Errorf("a merge waiting: %+v", e)
	}
	if err := os.Remove(filepath.Join(root, ".git", "MERGE_HEAD")); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(root, ".git", "rebase-merge"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, e := call(5, `{"paths":["b.txt"],"hold":"dirty_main",`+rid+`}`); e == nil || e.Code != Refused || !strings.Contains(e.Message, "mid-rebase") {
		t.Errorf("a rebase waiting: %+v", e)
	}
	if n := stashes(); n != 1 {
		t.Errorf("the refusals stashed: %d stashes", n)
	}
	if status := gitIn(t, root, "status", "--porcelain", "--untracked-files=all"); status != " M b.txt\n?? d.txt\n" {
		t.Errorf("the refusals changed the working tree: %q", status)
	}
}
