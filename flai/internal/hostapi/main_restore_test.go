package hostapi

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/channel"
	"github.com/bytepunx/system-flow/flai/internal/execx"
)

func init() {
	coverWrites(writeCover{
		table:   func() map[string]spec { return mainRestoreSpecs(nil) },
		good:    map[string]goodCall{methodMainRestore: {params: `{"commit":"0a1b0a1b0a1b0a1b0a1b0a1b0a1b0a1b0a1b0a1b","request_id":"req-00000001"}`}},
		refused: map[string][]string{methodMainRestore: {`{"commit":"stash@{0}","request_id":"req-00000001"}`, `{"commit":"--index","request_id":"req-00000001"}`, `{"request_id":"req-00000001"}`, `{"commit":"0a1b0a1b0a1b0a1b0a1b0a1b0a1b0a1b0a1b0a1b"}`}},
	})
}

// stashed is c with b.txt committed, and a.txt changed, b.txt deleted, and
// new/ö.txt made and then set aside by main.stash, whose answer it gives.
func (c *clone) stashed() MainStash {
	c.t.Helper()
	c.write(c.root, "b.txt", "b\n")
	c.commit(c.root, "b")
	c.write(c.root, "a.txt", "one\nchanged\nthree\n")
	c.write(c.root, "new/ö.txt", "new\n")
	if err := os.Remove(filepath.Join(c.root, "b.txt")); err != nil {
		c.t.Fatal(err)
	}
	var s MainStash
	if e := c.call(methodMainStash, map[string]any{"paths": []string{"a.txt", "b.txt", "new/ö.txt"}, "hold": "dirty_main", "story": "S-0123"}, &s); e != nil {
		c.t.Fatal(e)
	}
	return s
}

func (c *clone) stashes() []string { return outLines(c.git("stash", "list", "--format=%H")) }

// S-1096: main.restore brings back a stash's changed, deleted, and untracked
// files beside another uncommitted file, over a commit made since, and keeps
// the stash; main.status's own button does it, with the detail in its run.
func TestMainRestoreBringsBackAStashsChanges(t *testing.T) {
	c := realClone(t)
	s := c.stashed()
	c.write(c.root, "a.txt", "one\ntwo\nthree\nfour\nfive\nsix\nseven\n")
	c.write(c.root, "c.txt", "c\n")
	c.commit(c.root, "since")
	c.write(c.root, "apart.txt", "apart\n")
	st := c.status()
	if len(st.Stashes) != 1 || len(st.Stashes[0].Actions) != 1 || !st.Stashes[0].Actions[0].Enabled || st.Stashes[0].Actions[0].HostAction != "" {
		t.Fatalf("main.status lists %+v, want the stash with its button, on under no host action", st.Stashes)
	}
	button := st.Stashes[0].Actions[0]
	c.off = true // no host action gates it
	var got MainRestored
	if e := c.call(button.Method, button.Params, &got); e != nil {
		t.Fatal(e)
	}
	paths := []string{"a.txt", "b.txt", "new/ö.txt"}
	if got.Stash != s.Stash || got.Commit != s.Commit || !slices.Equal(got.Paths, paths) {
		t.Errorf("answered %+v", got)
	}
	if a, _ := os.ReadFile(filepath.Join(c.root, "a.txt")); string(a) != "one\nchanged\nthree\nfour\nfive\nsix\nseven\n" {
		t.Errorf("a.txt is %q, want the stash's change on the commit made since", a)
	}
	if status := c.git("-c", "core.quotePath=false", "status", "--porcelain", "--untracked-files=all"); status != "M a.txt\n D b.txt\n?? apart.txt\n?? new/ö.txt" {
		t.Errorf("the working files are %q", status)
	}
	if !slices.Equal(c.stashes(), []string{s.Commit}) {
		t.Errorf("the stashes are %q, want the one kept", c.stashes())
	}
	raw, _ := json.Marshal(got)
	if d := mainRestoreRan(Written{Data: raw}); d != "Restored a.txt, b.txt, new/ö.txt from the stash "+s.Stash+", which is kept" {
		t.Errorf("the run's detail is %q", d)
	}
	if d := mainRestoreRan(nil); d != "" {
		t.Errorf("no answer gives the detail %q", d)
	}
	c.leftNoScratch()
}

// S-1096: each refusal of main.restore says why and changes nothing.
func TestMainRestoreRefusesAndChangesNothing(t *testing.T) {
	for _, k := range []struct {
		name, reason string
		arrange      func(c *clone, s MainStash) (commit string)
		says         string
		paths        []any
	}{
		{"a stash that is gone", MainRestoreGone, func(c *clone, s MainStash) string {
			c.git("stash", "drop", "-q")
			return s.Commit
		}, "no stash that flai made", nil},
		{"the operator's own stash", MainRestoreGone, func(c *clone, _ MainStash) string {
			c.write(c.root, "a.txt", "by hand\n")
			c.git("stash", "push", "-q", "-m", "mine")
			return c.git("rev-parse", "stash@{0}")
		}, "no stash that flai made", nil},
		{"a conflict", MainRestoreConflict, func(c *clone, s MainStash) string {
			c.write(c.root, "a.txt", "one\nsomething else\nthree\n")
			c.commit(c.root, "since")
			return s.Commit
		}, "conflicts with what was committed since in a.txt", []any{"a.txt"}},
		{"a file changed since", MainRestoreUncommitted, func(c *clone, s MainStash) string {
			c.write(c.root, "a.txt", "one\ntwo\nthree\nfour\n")
			return s.Commit
		}, "changes of its own to a.txt", []any{"a.txt"}},
		{"an untracked file in the way", MainRestoreUncommitted, func(c *clone, s MainStash) string {
			c.write(c.root, "new/ö.txt", "mine\n")
			return s.Commit
		}, "files of its own at new/ö.txt, which the stash would overwrite: move them away", []any{"new/ö.txt"}},
		{"a new file committed since", MainRestoreConflict, func(c *clone, s MainStash) string {
			c.write(c.root, "new/ö.txt", "landed\n")
			c.commit(c.root, "since")
			return s.Commit
		}, "has had it committed since. No button settles that: in a shell on the host, git show ", []any{"new/ö.txt"}},
		{"an ignored file in the way", MainRestoreUncommitted, func(c *clone, s MainStash) string {
			c.write(c.root, ".gitignore", ".flai-cache/\nnew/\n")
			c.commit(c.root, "ignore new")
			c.write(c.root, "new/ö.txt", "mine\n")
			return s.Commit
		}, "new/ö.txt", []any{"new/ö.txt"}},
		{"an ignored file where the stash has one staged as new", MainRestoreUncommitted, func(c *clone, s MainStash) string {
			c.write(c.root, "made.txt", "made\n")
			c.git("add", "made.txt")
			var staged MainStash
			if e := c.call(methodMainStash, map[string]any{"paths": []string{"made.txt"}, "hold": "dirty_main"}, &staged); e != nil {
				c.t.Fatal(e)
			}
			c.write(c.root, ".gitignore", ".flai-cache/\nmade.txt\n")
			c.commit(c.root, "ignore made.txt")
			c.write(c.root, "made.txt", "mine\n")
			return staged.Commit
		}, "files of its own at made.txt", []any{"made.txt"}},
		{"an ignored file where the stash has a folder", MainRestoreUncommitted, func(c *clone, s MainStash) string {
			c.write(c.root, ".gitignore", ".flai-cache/\nnew\n")
			c.commit(c.root, "ignore new")
			if err := os.RemoveAll(filepath.Join(c.root, "new")); err != nil {
				c.t.Fatal(err)
			}
			c.write(c.root, "new", "mine\n")
			return s.Commit
		}, "files of its own at new, which", []any{"new"}},
		{"a folder of ignored files where the stash has a file", MainRestoreUncommitted, func(c *clone, s MainStash) string {
			c.write(c.root, ".gitignore", ".flai-cache/\n*.log\n")
			c.commit(c.root, "ignore logs")
			c.git("rm", "-q", "b.txt")
			c.git("commit", "-q", "-m", "no b")
			c.write(c.root, "b.txt", "b again\n")
			var again MainStash
			if e := c.call(methodMainStash, map[string]any{"paths": []string{"b.txt"}, "hold": "dirty_main"}, &again); e != nil {
				c.t.Fatal(e)
			}
			c.write(c.root, "b.txt/mine.log", "mine\n")
			return again.Commit
		}, "files of its own at b.txt", []any{"b.txt"}},
		{"mid-rebase", MainRestoreRebase, func(c *clone, s MainStash) string {
			if err := os.Mkdir(filepath.Join(c.root, ".git", "rebase-merge"), 0o755); err != nil {
				c.t.Fatal(err)
			}
			return s.Commit
		}, "mid-rebase", nil},
		{"mid-merge", MainRestoreMerge, func(c *clone, s MainStash) string {
			c.write(filepath.Join(c.root, ".git"), "MERGE_HEAD", c.git("rev-parse", "HEAD")+"\n")
			return s.Commit
		}, "mid-merge", nil},
	} {
		t.Run(k.name, func(t *testing.T) {
			t.Parallel()
			c := realClone(t)
			commit := k.arrange(c, c.stashed())
			before := c.state()
			e := c.call(methodMainRestore, map[string]any{"commit": commit}, nil)
			data := refusedAs(t, e, k.reason)
			if !strings.HasPrefix(e.Message, "nothing was restored: ") || !strings.Contains(e.Message, k.says) {
				t.Errorf("the refusal says %q, want %q in it", e.Message, k.says)
			}
			if paths, _ := data["paths"].([]any); !slices.Equal(paths, k.paths) {
				t.Errorf("the refusal names %v, want %v", paths, k.paths)
			}
			if after := c.state(); after != before {
				t.Errorf("the main checkout was\n%s\nand is\n%s", before, after)
			}
			c.leftNoScratch()
		})
	}
}

// S-1096: what is not a stash's commit is refused before git is asked.
func TestMainRestoreRefusesWhatIsNotACommit(t *testing.T) {
	c := &clone{t: t, root: t.TempDir()}
	for _, commit := range []any{"", "stash@{0}", "--index", "HEAD", 7} {
		if e := c.call(methodMainRestore, map[string]any{"commit": commit}, nil); e == nil || e.Code != channel.CodeInvalidParams {
			t.Errorf("commit %v: %+v, want invalid params", commit, e)
		}
	}
}

// committing is git that commits in the main checkout while a scratch worktree
// is made.
type committing struct {
	execx.System
	c *clone
}

func (g committing) Run(dir, name string, args ...string) (string, error) {
	if args[0] == "worktree" && args[1] == "add" {
		g.c.git("commit", "-q", "--allow-empty", "-m", "meanwhile")
	}
	return g.System.Run(dir, name, args...)
}

// S-1096: a stash tried on a commit the main checkout has left is not applied.
func TestMainRestoreIsRefusedWhenTheMainCheckoutMoved(t *testing.T) {
	c := realClone(t)
	s := c.stashed()
	_, e := restoreMain(committing{c: c}, c.root, s.Commit)
	refusedAs(t, e, MainRestoreMoved)
	if status := c.git("status", "--porcelain"); status != "" || c.git("log", "-1", "--format=%s") != "meanwhile" {
		t.Errorf("the working files are %q", status)
	}
	c.leftNoScratch()
}

// S-1096: what stands where a file goes is what no commit has: a file, a file
// in the place of one of its folders, or a folder with such a file in it.
func TestFileAt(t *testing.T) {
	c := &clone{t: t, root: t.TempDir()}
	for _, p := range []string{"kept/a.txt", "mixed/a.txt", "mixed/x.log", "mine", "ours"} {
		c.write(c.root, p, p)
	}
	committed := []string{"kept/a.txt", "mixed/a.txt", "ours"}
	for p, want := range map[string]string{
		"gone.txt": "", "gone/a.txt": "", "kept/a.txt": "", "kept/b.txt": "", "kept": "", "ours": "", "ours/a.txt": "",
		"mine": "mine", "mine/deep/a.txt": "mine", "mixed": "mixed", "mixed/x.log": "mixed/x.log",
	} {
		if got := fileAt(c.root, p, committed); got != want {
			t.Errorf("at %s: %q, want %q", p, got, want)
		}
	}
}
