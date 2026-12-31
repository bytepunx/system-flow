package hostapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/channel"
	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/release"
)

func init() {
	coverWrites(writeCover{
		table:   func() map[string]spec { return mainUpdateSpecs(nil) },
		good:    map[string]goodCall{methodMainUpdate: {params: `{"request_id":"req-00000001"}`}},
		refused: map[string][]string{methodMainUpdate: {`"--force"`, `["--force"]`, `{}`}},
	})
}

// clone is a project with a sub-project cli released as cli/v1.0.0, its main
// pushed to the bare repository origin, and other, a second clone of it.
type clone struct {
	t                   *testing.T
	root, origin, other string
	journal             []Entry
	off, forge          bool // push is off, and forge is on
	calls               int
}

func realClone(t *testing.T) *clone {
	t.Helper()
	if testing.Short() {
		t.Skip("integration: runs real git")
	}
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	dir := t.TempDir()
	c := &clone{t: t, root: filepath.Join(dir, "quay"), origin: filepath.Join(dir, "origin.git"), other: filepath.Join(dir, "other")}
	c.write(c.root, "system-flow.yaml", "version: 1\nname: Quay\nkey: quay\nowner: olive\nlayout:\n  design: design\n  docs: docs\n  wip: wip\nprojects:\n  - path: cli\n    name: cli\n    kind: cli\n")
	c.write(c.root, ".gitignore", ".flai-cache/\n")
	c.write(c.root, "a.txt", "one\ntwo\nthree\n")
	gitIn(t, dir, "init", "-q", "--bare", "-b", "main", c.origin)
	gitIn(t, dir, "init", "-q", "-b", "main", c.root)
	identify(t, c.root)
	c.commit(c.root, "one")
	gitIn(t, c.root, "tag", "cli/v1.0.0")
	gitIn(t, c.root, "remote", "add", "origin", c.origin)
	gitIn(t, c.root, "push", "-q", "-u", "origin", "main", "--tags")
	gitIn(t, dir, "clone", "-q", c.origin, c.other)
	identify(t, c.other)
	release.ForgetRemote(c.root)
	return c
}

func identify(t *testing.T, dir string) {
	t.Helper()
	gitIn(t, dir, "config", "user.email", "t@t")
	gitIn(t, dir, "config", "user.name", "t")
	gitIn(t, dir, "config", "commit.gpgsign", "false")
}

func (c *clone) write(dir, rel, content string) {
	c.t.Helper()
	path := filepath.Join(dir, rel)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		c.t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		c.t.Fatal(err)
	}
}

func (c *clone) commit(dir, message string) {
	c.t.Helper()
	gitIn(c.t, dir, "add", "-A")
	gitIn(c.t, dir, "commit", "-q", "-m", message)
}

// theirs commits rel with content from the other clone and pushes it.
func (c *clone) theirs(rel, content string) {
	c.t.Helper()
	c.write(c.other, rel, content)
	c.commit(c.other, "theirs: "+rel)
	gitIn(c.t, c.other, "push", "-q", "origin", "main")
}

func (c *clone) git(args ...string) string {
	c.t.Helper()
	return strings.TrimSpace(gitIn(c.t, c.root, args...))
}

func (c *clone) project() channel.Project {
	return channel.Project{Key: "quay", Name: "Quay", Root: c.root}
}

func (c *clone) host() Host {
	return Host{
		Enabled: func(a, root string) bool {
			return root == c.root && (a == ActionPush && !c.off || a == ActionForge && c.forge)
		},
		Record: func(e Entry) { c.journal = append(c.journal, e) },
	}
}

// update calls main.update with git g.
func (c *clone) update(g execx.Runner) (MainUpdate, *channel.Error) {
	c.t.Helper()
	c.calls++
	m := methodsFrom(mainUpdateSpecs(func(context.Context) execx.Runner { return g }), nil, time.Now, c.host())[methodMainUpdate]
	res, e := m(context.Background(), c.project(), json.RawMessage(fmt.Sprintf(`{"request_id":"req-%08d"}`, c.calls)))
	var got MainUpdate
	if e == nil {
		if err := json.Unmarshal(res.(Written).Data, &got); err != nil {
			c.t.Fatal(err)
		}
	}
	return got, e
}

// state is what no refusal changes: the branches, the one checked out, the
// working files, the stashes, and the worktrees.
func (c *clone) state() string {
	c.t.Helper()
	return strings.Join([]string{
		gitIn(c.t, c.root, "rev-parse", "HEAD"), gitIn(c.t, c.root, "for-each-ref", "refs/heads"), gitIn(c.t, c.root, "branch", "--show-current"),
		gitIn(c.t, c.root, "status", "--porcelain", "--untracked-files=all"), gitIn(c.t, c.root, "diff", "HEAD"),
		gitIn(c.t, c.root, "stash", "list"), gitIn(c.t, c.root, "worktree", "list"),
	}, "\n--\n")
}

// leftNoScratch fails the test when a scratch worktree is still there.
func (c *clone) leftNoScratch() {
	c.t.Helper()
	left, _ := filepath.Glob(filepath.Join(c.root, ".flai-cache", "main-*"))
	if list := c.git("worktree", "list"); len(left) > 0 || strings.Contains(list, "\n") {
		c.t.Errorf("scratch worktrees are left: %q, %s", left, list)
	}
}

// call asks method of c with params, less their request_id, and gives its
// answer in out.
func (c *clone) call(method string, params map[string]any, out any) *channel.Error {
	c.t.Helper()
	c.calls++
	asked := map[string]any{"request_id": fmt.Sprintf("req-%08d", c.calls)}
	maps.Copy(asked, params)
	raw, err := json.Marshal(asked)
	if err != nil {
		c.t.Fatal(err)
	}
	res, e := MethodsFor("1.0.0", time.Now, c.host())[method](c.t.Context(), c.project(), raw)
	if e == nil {
		if err := json.Unmarshal(res.(Written).Data, out); err != nil {
			c.t.Fatal(err)
		}
	}
	return e
}

// carried are the buttons a refusal's data carries, each its label and, in
// brackets, what becomes of the commits.
func carried(data map[string]any) []string {
	acts, _ := data["actions"].([]any)
	var out []string
	for _, a := range acts {
		act := a.(map[string]any)
		label := act["label"].(string)
		if commits, ok := act["params"].(map[string]any)["commits"]; ok {
			label += " (" + commits.(string) + ")"
		}
		out = append(out, label)
	}
	return out
}

// refusedAs fails the test unless e is a refusal for reason, and gives its
// data.
func refusedAs(t *testing.T, e *channel.Error, reason string) map[string]any {
	t.Helper()
	if e == nil || e.Code != Refused {
		t.Fatalf("answered %+v, want it refused as %s", e, reason)
	}
	raw, err := json.Marshal(e.Data)
	if err != nil {
		t.Fatal(err)
	}
	var data map[string]any
	if err := json.Unmarshal(raw, &data); err != nil || data["reason"] != reason {
		t.Fatalf("refused with %s (%v), want the reason %s", raw, err, reason)
	}
	return data
}

// S-1096 criterion 1: commits and a release tag of the remote's are merged
// into a main that has commits of its own, with uncommitted files kept as they
// were, main's own commits still in its history, and the publish preview no
// longer told that the clone lags.
func TestMainUpdateMergesTheRemotesCommitsAndTags(t *testing.T) {
	c := realClone(t)
	c.write(c.root, "ours.txt", "ours\n")
	c.commit(c.root, "ours")
	ours := c.git("rev-parse", "HEAD")
	c.theirs("b.txt", "b\n")
	c.theirs("c.txt", "c\n")
	gitIn(t, c.other, "tag", "cli/v1.1.0")
	gitIn(t, c.other, "tag", "a-tag-of-theirs")
	gitIn(t, c.other, "push", "-q", "origin", "--tags")
	c.write(c.root, "a.txt", "one\nchanged\nthree\n")
	c.write(c.root, "new.txt", "new\n")
	m, err := manifest.Load(filepath.Join(c.root, manifest.File))
	if err != nil {
		t.Fatal(err)
	}
	if lag := release.CheckRemote(execx.System{}, c.root, m); !lag.Lagging() || len(lag.Actions) != 1 || lag.Actions[0].Method != methodMainUpdate {
		t.Fatalf("before: %+v, want a clone that lags, with the button that takes the commits", lag)
	}

	got, e := c.update(execx.System{})
	if e != nil {
		t.Fatal(e)
	}
	head := c.git("rev-parse", "HEAD")
	if got.Upstream != "origin/main" || got.Branch != "main" || got.Commits != 2 || !slices.Equal(got.Tags, []string{"cli/v1.1.0"}) || got.Head != head {
		t.Errorf("answered %+v, want 2 commits of origin/main, cli/v1.1.0, and main at %s", got, head)
	}
	if parents := c.git("log", "-1", "--format=%P"); parents != ours+" "+c.git("rev-parse", "origin/main") {
		t.Errorf("main's head has the parents %q, want main's commit and the remote's", parents)
	}
	if status := c.git("status", "--porcelain", "--untracked-files=all"); status != "M a.txt\n?? new.txt" {
		t.Errorf("the uncommitted files are now %q", status)
	}
	if lag := release.CheckRemote(execx.System{}, c.root, m); lag != nil {
		t.Errorf("after: %+v, want nothing to say at once", lag)
	}
	if len(c.journal) != 1 || c.journal[0].Action != ActionPush || c.journal[0].Outcome != "done" || c.journal[0].Detail != "Took 2 commits of origin/main and the release tag cli/v1.1.0" {
		t.Errorf("journalled %+v", c.journal)
	}
	c.leftNoScratch()

	again, e := c.update(execx.System{})
	if e != nil || again.Commits != 0 || len(again.Tags) != 0 || again.Head != head {
		t.Errorf("a second time: %+v %+v, want nothing taken", again, e)
	}
	if d := c.journal[1].Detail; d != "Nothing to take: main has all of origin/main" {
		t.Errorf("a second time journalled %q", d)
	}
}

// S-1096: a main with no commits of its own goes to the remote's commit with
// no merge commit, and a remote ahead by a release tag alone gives the tag.
func TestMainUpdateFastForwardsAndTakesTagsAlone(t *testing.T) {
	c := realClone(t)
	gitIn(t, c.other, "tag", "cli/v1.0.1")
	gitIn(t, c.other, "push", "-q", "origin", "--tags")
	before := c.git("rev-parse", "HEAD")
	got, e := c.update(execx.System{})
	if e != nil || got.Commits != 0 || !slices.Equal(got.Tags, []string{"cli/v1.0.1"}) || got.Head != before {
		t.Errorf("tags alone: %+v %+v", got, e)
	}
	c.theirs("b.txt", "b\n")
	if got, e = c.update(execx.System{}); e != nil || got.Commits != 1 || got.Head != c.git("rev-parse", "origin/main") {
		t.Errorf("a main with nothing of its own: %+v %+v, want the remote's commit", got, e)
	}
	c.leftNoScratch()
}

// S-1096: each refusal says why and changes nothing in the main checkout: a
// merge that conflicts, one that would overwrite uncommitted files, a main
// checkout off main, mid-rebase, or mid-merge, no remote, and one that cannot
// be reached.
func TestMainUpdateRefusesAndChangesNothing(t *testing.T) {
	for _, k := range []struct {
		name, reason string
		arrange      func(c *clone)
		says         []string
		paths        []any
	}{
		{"a conflict", MainUpdateConflict, func(c *clone) {
			c.write(c.root, "a.txt", "one\nours\nthree\n")
			c.commit(c.root, "ours")
			c.theirs("a.txt", "one\ntheirs\nthree\n")
		}, []string{"origin/main conflict with main's in a.txt", "in a shell"}, []any{"a.txt"}},
		{"uncommitted files in the way", MainUpdateUncommitted, func(c *clone) {
			c.theirs("a.txt", "one\ntheirs\nthree\n")
			c.theirs("new.txt", "theirs\n")
			c.write(c.root, "a.txt", "one\nours\nthree\n")
			c.write(c.root, "new.txt", "ours\n")
			c.write(c.root, "apart.txt", "apart\n")
		}, []string{"would overwrite a.txt, new.txt", "Set the changes aside"}, []any{"a.txt", "new.txt"}},
		{"off main", MainUpdateOffMain, func(c *clone) {
			c.theirs("b.txt", "b\n")
			c.git("switch", "-q", "-c", "feature/spike")
		}, []string{"on the branch feature/spike, not on the project's main branch main"}, nil},
		{"mid-rebase", MainUpdateRebase, func(c *clone) {
			if err := os.Mkdir(filepath.Join(c.root, ".git", "rebase-merge"), 0o755); err != nil {
				c.t.Fatal(err)
			}
		}, []string{"mid-rebase"}, nil},
		{"mid-merge", MainUpdateMerge, func(c *clone) {
			c.write(filepath.Join(c.root, ".git"), "MERGE_HEAD", c.git("rev-parse", "HEAD")+"\n")
		}, []string{"mid-merge"}, nil},
		{"no remote", MainUpdateNoRemote, func(c *clone) { c.git("remote", "remove", "origin") }, []string{"no remote"}, nil},
		{"a remote that cannot be reached", MainUpdateFetch, func(c *clone) {
			c.git("remote", "set-url", "origin", filepath.Join(c.root, "..", "gone.git"))
		}, []string{"origin could not be fetched from", "gone.git"}, nil},
	} {
		t.Run(k.name, func(t *testing.T) {
			t.Parallel()
			c := realClone(t)
			k.arrange(c)
			before := c.state()
			_, e := c.update(execx.System{})
			data := refusedAs(t, e, k.reason)
			for _, s := range k.says {
				if !strings.Contains(e.Message, s) {
					t.Errorf("the refusal %q lacks %q", e.Message, s)
				}
			}
			if !strings.HasPrefix(e.Message, "nothing was changed: ") {
				t.Errorf("the refusal %q does not say that nothing changed", e.Message)
			}
			if paths, _ := data["paths"].([]any); !slices.Equal(paths, k.paths) {
				t.Errorf("the refusal names %v, want %v", paths, k.paths)
			}
			if after := c.state(); after != before {
				t.Errorf("the main checkout was\n%s\nand is\n%s", before, after)
			}
			if len(c.journal) != 1 || c.journal[0].Outcome != "refused" {
				t.Errorf("journalled %+v, want refused", c.journal)
			}
			c.leftNoScratch()
			if k.reason != MainUpdateUncommitted {
				return
			}
			acts, _ := data["actions"].([]any)
			if len(acts) != 1 {
				t.Fatalf("the refusal carries %v, want Set the changes aside", data["actions"])
			}
			act := acts[0].(map[string]any)
			if params := act["params"].(map[string]any); act["method"] != methodMainStash || act["enabled"] != true || !slices.Equal(params["paths"].([]any), k.paths) {
				t.Errorf("the refusal carries %v, want main.stash of %v", act, k.paths)
			}
			// the button's own params free the way, and the commits are then taken
			params := act["params"].(map[string]any)
			params["request_id"] = "req-00000099"
			raw, _ := json.Marshal(params)
			if _, e := writeMethods(nil, time.Now, Host{})[methodMainStash](context.Background(), c.project(), raw); e != nil {
				t.Fatalf("the refusal's button: %+v", e)
			}
			if got, e := c.update(execx.System{}); e != nil || got.Commits != 2 {
				t.Errorf("once the changes are aside: %+v %+v", got, e)
			}
		})
	}
}

// movingGit is git that commits to main in the main checkout at root before
// each of the first moves fast-forwards it is asked for.
type movingGit struct {
	execx.System
	c     *clone
	moves int
}

func (g *movingGit) Run(dir, name string, args ...string) (string, error) {
	if dir == g.c.root && slices.Contains(args, "--ff-only") && g.moves > 0 {
		g.moves--
		gitIn(g.c.t, g.c.root, "commit", "-q", "--allow-empty", "-m", fmt.Sprintf("meanwhile %d", g.moves))
	}
	return g.System.Run(dir, name, args...)
}

// S-1096: a main that moves between the trial and the fast-forward has the
// merge made anew on its new head, once; one that moves again is refused with
// main where it moved to.
func TestMainUpdateTriesAgainWhenMainMoves(t *testing.T) {
	c := realClone(t)
	c.theirs("b.txt", "b\n")
	got, e := c.update(&movingGit{c: c, moves: 1})
	if e != nil || got.Commits != 1 {
		t.Fatalf("a main that moved once: %+v %+v", got, e)
	}
	if subjects := c.git("log", "--format=%s", "-3"); !strings.Contains(subjects, "meanwhile 0") || !strings.Contains(subjects, "theirs: b.txt") {
		t.Errorf("main has %q, want the commit made meanwhile and the remote's", subjects)
	}
	c.theirs("d.txt", "d\n")
	_, e = c.update(&movingGit{c: c, moves: 2})
	refusedAs(t, e, MainUpdateMoved)
	if subject := c.git("log", "--format=%s", "-1"); subject != "meanwhile 0" {
		t.Errorf("main is at %q, want the commit made meanwhile", subject)
	}
	c.leftNoScratch()
}

// S-1096, ADR-0429 § 6: main.update is refused while the push host action is
// off, naming what turns it on, and git is asked nothing.
func TestMainUpdateIsRefusedWhilePushIsOff(t *testing.T) {
	g := &stashGit{}
	root := t.TempDir()
	c := &clone{t: t, root: root, off: true}
	_, e := c.update(g)
	if e == nil || e.Code != Disabled || !strings.Contains(e.Message, "flai serve enable push") {
		t.Errorf("with push off: %+v", e)
	}
	if len(g.asked) != 0 {
		t.Errorf("git was asked %q", g.asked)
	}
	if len(c.journal) != 1 || c.journal[0].Outcome != "disabled" || c.journal[0].Action != ActionPush {
		t.Errorf("journalled %+v", c.journal)
	}
	for _, params := range []string{`"--force"`, `["origin"]`} {
		if _, e := writeMethods(nil, time.Now, c.host())[methodMainUpdate](context.Background(), c.project(), json.RawMessage(params)); e == nil || e.Code != channel.CodeInvalidParams {
			t.Errorf("%s: %+v, want invalid params", params, e)
		}
	}
}

// S-1096: publish.preview serves the button that takes the remote's commits
// with its host action while the clone lags, off when push is, and none once
// it does not.
func TestPublishPreviewServesTheButtonThatTakesTheRemotesCommits(t *testing.T) {
	c := realClone(t)
	for _, d := range []string{"wip/kanban/epics", "wip/kanban/stories", "wip/kanban/tasks"} {
		if err := os.MkdirAll(filepath.Join(c.root, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	c.theirs("b.txt", "b\n")
	ask := func() map[string]any {
		t.Helper()
		res, e := MethodsFor("1.0.0", time.Now, c.host())["publish.preview"](context.Background(), c.project(), json.RawMessage(`{}`))
		if e != nil {
			t.Fatal(e)
		}
		raw, err := json.Marshal(res)
		if err != nil {
			t.Fatal(err)
		}
		var got struct {
			Data map[string]any `json:"data"`
		}
		if err := json.Unmarshal(raw, &got); err != nil {
			t.Fatal(err)
		}
		return got.Data
	}
	for _, off := range []bool{false, true} {
		c.off = off
		remote, _ := ask()["remote"].(map[string]any)
		acts, _ := remote["actions"].([]any)
		if len(acts) != 1 || remote["fix"] == "" || remote["message"] == "" {
			t.Fatalf("a lagging clone's remote is %v, want its message, its fix, and one action", remote)
		}
		if act := acts[0].(map[string]any); act["method"] != methodMainUpdate || act["host_action"] != ActionPush || act["enabled"] != !off {
			t.Errorf("with push off %t it serves %v", off, act)
		}
	}
	c.off = false
	if _, e := c.update(execx.System{}); e != nil {
		t.Fatal(e)
	}
	if remote, ok := ask()["remote"]; ok {
		t.Errorf("once the commits are taken the remote is %v, want none", remote)
	}
}

// S-1096: what git said is the line that says what went wrong, with no
// credentials of a URL.
func TestGitSaidLeavesCredentialsOut(t *testing.T) {
	for out, want := range map[string]string{
		"": "exit status 1",
		"From https://example.test/r\n ! [rejected] cli/v1.0.0 -> cli/v1.0.0  (would clobber existing tag)": "! [rejected] cli/v1.0.0 -> cli/v1.0.0  (would clobber existing tag)",
		"hint: x\nfatal: unable to access 'https://olive:s3cret@example.test/r/': refused":                  "unable to access 'https://example.test/r/': refused",
		"something else": "something else",
		"fatal: unable to access 'https://olive:s3@cret@example.test/r?token=s3cret': refused": "unable to access 'https://example.test/r': refused",
	} {
		if got := gitSaid(out, errors.New("exit status 1")); got != want {
			t.Errorf("gitSaid(%q) is %q, want %q", out, got, want)
		}
	}
}

// S-1096: a tag the remote has at another commit is kept here and named, and
// holds back neither the remote's commits nor its other tags.
func TestMainUpdateKeepsATagTheRemoteHasElsewhere(t *testing.T) {
	c := realClone(t)
	c.git("tag", "latest")
	mine := c.git("rev-parse", "latest")
	c.theirs("b.txt", "b\n")
	gitIn(t, c.other, "tag", "latest")
	gitIn(t, c.other, "tag", "cli/v1.1.0")
	gitIn(t, c.other, "push", "-q", "origin", "latest", "cli/v1.1.0")
	got, e := c.update(execx.System{})
	if e != nil || got.Commits != 1 || !slices.Equal(got.Tags, []string{"cli/v1.1.0"}) || !slices.Equal(got.Kept, []string{"latest"}) || c.git("rev-parse", "latest") != mine {
		t.Fatalf("answered %+v %+v, with latest at %s", got, e, c.git("rev-parse", "latest"))
	}
	if d := c.journal[0].Detail; !strings.HasSuffix(d, ". Kept this clone's tag latest, which the remote has at another commit") {
		t.Errorf("journalled %q", d)
	}
}

// S-1096: a fetch that fails for more than a clashing tag is a failure.
func TestFetchAllFails(t *testing.T) {
	const clash = " ! [rejected]        latest     -> latest  (would clobber existing tag)\n"
	for out, want := range map[string]string{
		"fatal: no\n":              "no",
		clash + "fatal: the end\n": "the end",
		clash + " ! [rejected] a -> b (non-fast-forward)\n": "! [rejected]",
		"": "exit status 128",
	} {
		kept, err := fetchAll(&remoteGitFake{fails: map[string]string{"fetch": out}}, "/srv/quay", "origin")
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: kept %q, %v", out, kept, err)
		}
	}
	if kept, err := fetchAll(&remoteGitFake{fails: map[string]string{"fetch": "From x\n" + clash}}, "/srv/quay", "origin"); err != nil || !slices.Equal(kept, []string{"latest"}) {
		t.Errorf("a clashing tag alone: %q, %v", kept, err)
	}
}
