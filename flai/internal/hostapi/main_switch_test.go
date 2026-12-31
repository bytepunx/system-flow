package hostapi

import (
	"encoding/json"
	"errors"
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
		table:   func() map[string]spec { return mainSwitchSpecs(nil) },
		good:    map[string]goodCall{methodMainSwitch: {params: `{"commits":"take","request_id":"req-00000001"}`}},
		refused: map[string][]string{methodMainSwitch: {`{"commits":"--force","request_id":"req-00000001"}`, `{"commits":["take"],"request_id":"req-00000001"}`, `{"commits":"take"}`}},
	})
}

// authstar is c as I-0490's second instance had authstar's main checkout: left
// on branch with a commit main lacks, and wip files uncommitted there.
func (c *clone) authstar(branch string) {
	c.t.Helper()
	c.write(c.root, "wip/kanban/board.md", "board\n")
	c.commit(c.root, "the board")
	c.git("switch", "-q", "-c", branch)
	c.write(c.root, "docs/upgrade.md", "upgrade\n")
	c.commit(c.root, "docs: the template upgrade")
	c.write(c.root, "wip/kanban/board.md", "board\nmoved\n")
	c.write(c.root, "wip/kanban/stories/S-0009.md", "story\n")
}

const authstarFiles = "M wip/kanban/board.md\n?? wip/kanban/stories/S-0009.md"

func (c *clone) branch() string { return c.git("branch", "--show-current") }

// S-1096 criterion 1, I-0490's second instance: a main checkout left on
// template-upgrade with a commit main lacks and uncommitted wip files, which
// only git in a shell put right. main.status says so and gives both buttons,
// and each ends on main with the uncommitted files as they were, the branch
// still there, and its commit still on it.
func TestMainSwitchPutsAMainCheckoutLeftOnAnotherBranchBackOnMain(t *testing.T) {
	for _, commits := range []string{"take", "leave"} {
		t.Run(commits, func(t *testing.T) {
			c := realClone(t)
			c.authstar("template-upgrade")
			theirs, main := c.git("rev-parse", "template-upgrade"), c.git("rev-parse", "main")
			st := c.status()
			var labels []string
			for _, a := range st.Actions {
				labels = append(labels, a.Label)
			}
			if st.OnMain || !slices.Equal(labels, []string{"Take them to main", "Leave them on the branch"}) {
				t.Fatalf("main.status gives %+v, want both buttons", st)
			}
			button := st.Actions[slices.Index([]string{"take", "leave"}, commits)]
			var got MainSwitched
			if e := c.call(button.Method, button.Params, &got); e != nil {
				t.Fatal(e)
			}
			if want := (MainSwitched{From: "template-upgrade", Main: "main", Commits: 1, Taken: commits == "take"}); got != want {
				t.Errorf("answered %+v, want %+v", got, want)
			}
			if commits == "take" {
				main = theirs
			}
			if c.branch() != "main" || c.git("rev-parse", "main") != main || c.git("rev-parse", "template-upgrade") != theirs {
				t.Errorf("on %s, main at %s, template-upgrade at %s", c.branch(), c.git("rev-parse", "main"), c.git("rev-parse", "template-upgrade"))
			}
			if status := c.git("status", "--porcelain", "--untracked-files=all"); status != authstarFiles {
				t.Errorf("the uncommitted files are %q", status)
			}
			if st = c.status(); !st.OnMain || len(st.Actions) != 0 {
				t.Errorf("afterwards main.status gives %+v", st)
			}
			if e := c.call(methodMainSwitch, nil, &got); e != nil || got != (MainSwitched{From: "main", Main: "main"}) {
				t.Errorf("on main already: %+v %+v", got, e)
			}
		})
	}
}

// S-1096, ADR-0429 § 5: on a story's branch take is refused, main stays where
// it was, and only leave is offered, which goes back on main.
func TestMainSwitchNeverTakesAStorysCommitsToMain(t *testing.T) {
	c := realClone(t)
	c.authstar("story/S-0042")
	before := c.state()
	e := c.call(methodMainSwitch, map[string]any{"commits": "take"}, nil)
	data := refusedAs(t, e, MainSwitchStory)
	if got := carried(data); !slices.Equal(got, []string{"Leave them on the branch (leave)"}) || !strings.Contains(e.Message, "only when the story is accepted") {
		t.Errorf("refused with %q, carrying %q", e.Message, got)
	}
	if after := c.state(); after != before {
		t.Errorf("the main checkout was\n%s\nand is\n%s", before, after)
	}
	if e := c.call(methodMainSwitch, map[string]any{"commits": "leave"}, &MainSwitched{}); e != nil || c.branch() != "main" {
		t.Errorf("leave: %+v, on %s", e, c.branch())
	}
}

// S-1096, TH-1821: what is refused is the commits a story's branch holds, not
// the name of the branch checked out. At a story's commit on no branch, and on
// another branch with one of them, take is refused, main stays where it was,
// and only leave is offered, whether the story's branch is here or only at the
// remote.
func TestMainSwitchNeverTakesCommitsAStorysBranchHolds(t *testing.T) {
	onBranch, onNone := "Leave them on the branch", "Leave them where they are"
	for _, k := range []struct {
		name, holds, leave string
		arrange            func(c *clone)
	}{
		{"no branch, at a story's commit", "story/S-0042", onNone, func(c *clone) {
			c.git("switch", "-q", "--detach", "story/S-0042")
		}},
		{"a branch made from a story's", "story/S-0042", onBranch, func(c *clone) {
			c.git("switch", "-q", "-c", "spike", "story/S-0042")
		}},
		{"a branch made from a story's, with a commit of its own", "story/S-0042", onBranch, func(c *clone) {
			c.git("switch", "-q", "-c", "spike", "story/S-0042")
			c.git("commit", "-q", "--allow-empty", "-m", "spike's")
		}},
		{"a branch made before the story's last commit", "story/S-0042", onBranch, func(c *clone) {
			c.git("switch", "-q", "-c", "spike", "story/S-0042~1")
		}},
		{"a branch the story's was merged into", "story/S-0042", onBranch, func(c *clone) {
			c.git("switch", "-q", "-c", "spike")
			c.git("commit", "-q", "--allow-empty", "-m", "spike's")
			c.git("merge", "-q", "--no-ff", "-m", "the story's", "story/S-0042")
		}},
		{"no branch, at a commit of a story's branch at the remote", "origin/story/S-0042", onNone, func(c *clone) {
			c.git("push", "-q", "origin", "story/S-0042")
			c.git("branch", "-q", "-D", "story/S-0042")
			c.git("switch", "-q", "--detach", "origin/story/S-0042")
		}},
		{"a branch made from a story's at the remote", "origin/story/S-0042", onBranch, func(c *clone) {
			c.git("push", "-q", "origin", "story/S-0042")
			c.git("branch", "-q", "-D", "story/S-0042")
			c.git("switch", "-q", "--no-track", "-c", "spike", "origin/story/S-0042")
		}},
	} {
		t.Run(k.name, func(t *testing.T) {
			t.Parallel()
			c := realClone(t)
			c.git("switch", "-q", "-c", "story/S-0042")
			c.git("commit", "-q", "--allow-empty", "-m", "the story's first")
			c.git("commit", "-q", "--allow-empty", "-m", "the story's second")
			c.git("switch", "-q", "main")
			k.arrange(c)
			st := c.status()
			if len(st.Actions) != 1 || st.Actions[0].Label != k.leave || st.AheadStory != k.holds || !st.FastForward {
				t.Fatalf("main.status gives %+v, want %q alone, for %s", st, k.leave, k.holds)
			}
			before := c.state()
			e := c.call(methodMainSwitch, map[string]any{"commits": "take"}, nil)
			data := refusedAs(t, e, MainSwitchStory)
			if got := carried(data); !slices.Equal(got, []string{k.leave + " (leave)"}) || !strings.Contains(e.Message, k.holds+" holds at least one") {
				t.Errorf("refused with %q, carrying %q", e.Message, got)
			}
			if after := c.state(); after != before {
				t.Errorf("the main checkout was\n%s\nand is\n%s", before, after)
			}
			main := c.git("rev-parse", "main")
			if e := c.call(st.Actions[0].Method, st.Actions[0].Params, &MainSwitched{}); e != nil || c.branch() != "main" || c.git("rev-parse", "main") != main {
				t.Errorf("leave: %+v, on %q, main at %s, want %s", e, c.branch(), c.git("rev-parse", "main"), main)
			}
		})
	}
}

// S-1096, TH-1821: a story's branch that holds none of the commits main lacks,
// and a branch only named like one, leave the taking as it is.
func TestMainSwitchTakesCommitsNoStorysBranchHolds(t *testing.T) {
	c := realClone(t)
	c.pushed("S-0041")
	c.git("fetch", "-q", "origin")
	c.git("switch", "-q", "-c", "story/S-0042")
	c.git("commit", "-q", "--allow-empty", "-m", "the story's")
	c.git("switch", "-q", "-c", "spike", "main")
	c.git("commit", "-q", "--allow-empty", "-m", "spike's")
	c.git("branch", "story/notes")
	c.git("branch", "mine/story/S-0042")
	head := c.git("rev-parse", "HEAD")
	st := c.status()
	if len(st.Actions) != 2 || st.Actions[0].Label != "Take them to main" || st.AheadStory != "" {
		t.Fatalf("main.status gives %+v, want both buttons", st)
	}
	if e := c.call(methodMainSwitch, st.Actions[0].Params, &MainSwitched{}); e != nil || c.branch() != "main" || c.git("rev-parse", "main") != head {
		t.Errorf("take: %+v, on %q", e, c.branch())
	}
}

// movedOn is git whose main checkout goes on to a story's commit once the
// story's branches were looked for.
type movedOn struct {
	execx.System
	c *clone
}

func (g movedOn) Run(dir, name string, args ...string) (string, error) {
	out, err := g.System.Run(dir, name, args...)
	if slices.Contains(args, "refs/heads/story") {
		g.c.git("switch", "-q", "--detach", "story/S-0042")
	}
	return out, err
}

// S-1096, TH-1821: main is brought only to the commit that was looked at, so a
// main checkout that something else moved meanwhile leaves main where it was.
func TestMainSwitchTakesOnlyTheCommitItLookedAt(t *testing.T) {
	c := realClone(t)
	c.git("switch", "-q", "-c", "story/S-0042")
	c.git("commit", "-q", "--allow-empty", "-m", "the story's")
	c.git("switch", "-q", "-c", "spike", "main")
	c.git("commit", "-q", "--allow-empty", "-m", "spike's")
	main := c.git("rev-parse", "main")
	_, e := switchToMain(movedOn{c: c}, c.root, "take")
	if e == nil || !strings.Contains(e.Message, "moved the main checkout to another commit meanwhile") {
		t.Errorf("answered %+v", e)
	}
	if got := c.git("rev-parse", "main"); got != main {
		t.Errorf("main is at %s, want %s", got, main)
	}
}

// S-1096: a branch whose every commit main has needs no word on them, and
// neither does a detached HEAD at such a commit.
func TestMainSwitchWithNothingToTakeOrLeave(t *testing.T) {
	c := realClone(t)
	for _, args := range [][]string{{"switch", "-q", "-c", "spike"}, {"switch", "-q", "--detach"}} {
		c.git(args...)
		st := c.status()
		if len(st.Actions) != 1 || st.Actions[0].Label != "Go back on main" {
			t.Fatalf("after git %v main.status gives %+v", args, st)
		}
		if e := c.call(methodMainSwitch, st.Actions[0].Params, &MainSwitched{}); e != nil || c.branch() != "main" {
			t.Errorf("after git %v: %+v, on %q", args, e, c.branch())
		}
	}
}

// S-1096: commits checked out on no branch can be taken to main; leaving them
// is refused, since nothing would hold them.
func TestMainSwitchFromADetachedHead(t *testing.T) {
	c := realClone(t)
	c.git("switch", "-q", "--detach")
	c.git("commit", "-q", "--allow-empty", "-m", "on no branch")
	head := c.git("rev-parse", "HEAD")
	before := c.state()
	data := refusedAs(t, c.call(methodMainSwitch, map[string]any{"commits": "leave"}, nil), MainSwitchNoBranch)
	if got := carried(data); !slices.Equal(got, []string{"Take them to main (take)"}) {
		t.Errorf("leaving them carries %q, want the taking alone", got)
	}
	if after := c.state(); after != before {
		t.Errorf("the main checkout was\n%s\nand is\n%s", before, after)
	}
	if e := c.call(methodMainSwitch, map[string]any{"commits": "take"}, &MainSwitched{}); e != nil || c.branch() != "main" || c.git("rev-parse", "main") != head {
		t.Errorf("take: %+v, on %q", e, c.branch())
	}
}

// S-1096: each other refusal of main.switch says why, carries the buttons that
// go on, and changes nothing.
func TestMainSwitchRefusesAndChangesNothing(t *testing.T) {
	both := []string{"Take them to main (take)", "Leave them on the branch (leave)"}
	for _, k := range []struct {
		name, reason, commits string
		arrange               func(c *clone)
		says                  []string
		buttons               []string
		paths                 []any
	}{
		{"neither word", MainSwitchCommits, "", func(c *clone) { c.authstar("spike") },
			[]string{"spike has 1 commit that main lacks (docs: the template upgrade)"}, both, nil},
		{"main has diverged", MainSwitchDiverged, "take", func(c *clone) {
			c.git("switch", "-q", "-c", "spike")
			c.git("commit", "-q", "--allow-empty", "-m", "spike's")
			c.git("switch", "-q", "main")
			c.git("commit", "-q", "--allow-empty", "-m", "main's own")
			c.git("switch", "-q", "spike")
		}, []string{"spike has 1 commit that main lacks (spike's)", "main has 1 of its own"}, []string{"Leave them on the branch (leave)"}, nil},
		{"main has diverged from a commit on no branch", MainSwitchDiverged, "take", func(c *clone) {
			c.git("switch", "-q", "--detach")
			c.git("commit", "-q", "--allow-empty", "-m", "on no branch")
			c.git("update-ref", "refs/heads/main", c.git("commit-tree", "-p", "main", "-m", "main's own", "main^{tree}"))
		}, []string{"give them a branch, and merge them there"}, nil, nil},
		{"a story's commit under one that nothing holds", MainSwitchStory, "take", func(c *clone) {
			c.git("switch", "-q", "-c", "story/S-0042")
			c.git("commit", "-q", "--allow-empty", "-m", "the story's")
			c.git("switch", "-q", "--detach")
			c.git("commit", "-q", "--allow-empty", "-m", "on no branch")
		}, []string{"the story's branch story/S-0042 holds at least one", "give them a branch, then go back on main"}, nil, nil},
		{"uncommitted files in the way", MainSwitchUncommitted, "leave", func(c *clone) {
			c.authstar("spike")
			c.write(c.root, "docs/upgrade.md", "changed\n")
		}, []string{"would overwrite docs/upgrade.md", "Set the changes aside"}, []string{"Set the changes aside"}, []any{"docs/upgrade.md"}},
		{"main in another worktree", MainSwitchElsewhere, "take", func(c *clone) {
			c.authstar("spike")
			c.git("worktree", "add", "-q", filepath.Join(c.root, "..", "elsewhere"), "main")
		}, []string{"main is checked out in another worktree", "elsewhere"}, nil, nil},
		{"nothing names main", MainSwitchNoMain, "leave", func(c *clone) {
			c.git("switch", "-q", "--detach") // on a branch, that branch would be main
			c.git("branch", "-q", "-m", "main", "trunk")
		}, []string{"no branch main or master"}, nil, nil},
		{"mid-rebase", MainSwitchRebase, "take", func(c *clone) {
			c.authstar("spike")
			if err := os.Mkdir(filepath.Join(c.root, ".git", "rebase-merge"), 0o755); err != nil {
				c.t.Fatal(err)
			}
		}, []string{"mid-rebase"}, nil, nil},
		{"mid-merge", MainSwitchMerge, "leave", func(c *clone) {
			c.authstar("spike")
			c.write(filepath.Join(c.root, ".git"), "MERGE_HEAD", c.git("rev-parse", "HEAD")+"\n")
		}, []string{"mid-merge"}, nil, nil},
	} {
		t.Run(k.name, func(t *testing.T) {
			t.Parallel()
			c := realClone(t)
			k.arrange(c)
			before := c.state()
			params := map[string]any{}
			if k.commits != "" {
				params["commits"] = k.commits
			}
			e := c.call(methodMainSwitch, params, nil)
			data := refusedAs(t, e, k.reason)
			for _, s := range append(k.says, "nothing was changed: ") {
				if !strings.Contains(e.Message, s) {
					t.Errorf("the refusal %q lacks %q", e.Message, s)
				}
			}
			if got := carried(data); !slices.Equal(got, k.buttons) {
				t.Errorf("the refusal carries %q, want %q", got, k.buttons)
			}
			if paths, _ := data["paths"].([]any); !slices.Equal(paths, k.paths) {
				t.Errorf("the refusal names %v, want %v", paths, k.paths)
			}
			if after := c.state(); after != before {
				t.Errorf("the main checkout was\n%s\nand is\n%s", before, after)
			}
		})
	}
}

// S-1096: main.switch takes take, leave, or neither, and its run's detail says
// what became of the commits.
func TestMainSwitchsParamsAndDetail(t *testing.T) {
	c := &clone{t: t, root: t.TempDir()}
	for _, commits := range []any{"drop", "--force", 1} {
		if e := c.call(methodMainSwitch, map[string]any{"commits": commits}, nil); e == nil || e.Code != channel.CodeInvalidParams {
			t.Errorf("commits %v: %+v, want invalid params", commits, e)
		}
	}
	for want, a := range map[string]MainSwitched{
		"The main checkout is on main already":                                                    {From: "main", Main: "main"},
		"The main checkout is on main, which has the 2 commits checked out before, on spike":      {From: "spike", Main: "main", Commits: 2, Taken: true},
		"The main checkout is on main, and the 1 commit it lacks stays where it was, on spike":    {From: "spike", Main: "main", Commits: 1},
		"The main checkout is on main, and the 2 commits it lacks stay where they were, on spike": {From: "spike", Main: "main", Commits: 2},
		"The main checkout is on main, which has the 1 commit checked out before, on no branch":   {Main: "main", Commits: 1, Taken: true},
		"The main checkout is back on main":                                                       {Main: "main"},
	} {
		raw, _ := json.Marshal(a)
		if got := mainSwitchRan(Written{Data: raw}); got != want {
			t.Errorf("%+v gives %q, want %q", a, got, want)
		}
	}
	if d := mainSwitchRan(nil); d != "" {
		t.Errorf("no answer gives the detail %q", d)
	}
}

// S-1096: a post-checkout hook that fails makes git switch fail once it has
// switched. The main checkout is on main then, with what was asked done.
func TestMainSwitchWithAHookThatFails(t *testing.T) {
	for _, commits := range []string{"take", "leave"} {
		c := realClone(t)
		c.authstar("spike")
		want := c.git("rev-parse", map[string]string{"take": "spike", "leave": "main"}[commits])
		c.write(c.root, ".git/hooks/post-checkout", "#!/bin/sh\nexit 1\n")
		if err := os.Chmod(filepath.Join(c.root, ".git", "hooks", "post-checkout"), 0o755); err != nil {
			t.Fatal(err)
		}
		e := c.call(methodMainSwitch, map[string]any{"commits": commits}, &MainSwitched{})
		if e != nil || c.branch() != "main" || c.git("rev-parse", "main") != want {
			t.Errorf("%s: %+v, on %s at %s, want main at %s", commits, e, c.branch(), c.git("rev-parse", "main"), want)
		}
		if status := c.git("status", "--porcelain", "--untracked-files=all"); status != authstarFiles {
			t.Errorf("%s: the uncommitted files are %q", commits, status)
		}
	}
}

// switchless is git that will not switch branches, and that moves main on
// first when moves says so.
type switchless struct {
	execx.System
	c     *clone
	moves bool
}

func (g switchless) Run(dir, name string, args ...string) (string, error) {
	if args[0] != "switch" {
		return g.System.Run(dir, name, args...)
	}
	if g.moves {
		g.c.git("update-ref", "refs/heads/main", g.c.git("commit-tree", "-p", "main", "-m", "meanwhile", "main^{tree}"))
	}
	return "error: no switch", errors.New("exit status 1")
}

// S-1096: when git cannot switch, main goes back to where it was, unless
// something else moved it meanwhile: no commit made there is dropped.
func TestMainSwitchThatGitCannotMake(t *testing.T) {
	for _, moves := range []bool{false, true} {
		c := realClone(t)
		c.authstar("spike")
		before := c.state()
		_, e := switchToMain(switchless{c: c, moves: moves}, c.root, "take")
		if e == nil || e.Code != channel.CodeInternal || !strings.Contains(e.Message, "no switch") {
			t.Errorf("moves %t: answered %+v", moves, e)
		}
		if after := c.state(); !moves && after != before {
			t.Errorf("the main checkout was\n%s\nand is\n%s", before, after)
		}
		if subject := c.git("log", "-1", "--format=%s", "main"); moves && subject != "meanwhile" {
			t.Errorf("main is at %q, want the commit made meanwhile", subject)
		}
	}
}

// S-1096: commits checked out on no branch that a tag holds can be left.
func TestMainSwitchLeavesCommitsATagHolds(t *testing.T) {
	c := realClone(t)
	c.git("switch", "-q", "--detach")
	c.git("commit", "-q", "--allow-empty", "-m", "tagged")
	c.git("tag", "kept")
	st := c.status()
	if len(st.Actions) != 2 || st.Actions[1].Label != "Leave them where they are" || strings.Contains(st.Actions[1].Confirm, "on the branch") {
		t.Fatalf("main.status gives %+v", st.Actions)
	}
	if e := c.call(methodMainSwitch, st.Actions[1].Params, &MainSwitched{}); e != nil || c.branch() != "main" {
		t.Errorf("leave: %+v, on %q", e, c.branch())
	}
}
