package hostapi

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/channel"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

func init() {
	coverWrites(writeCover{
		table:   func() map[string]spec { return forgeBranchSpecs(nil) },
		good:    map[string]goodCall{methodForgeBranchDelete: {params: `{"id":"S-0001","commit":"0a1b0a1b0a1b0a1b0a1b0a1b0a1b0a1b0a1b0a1b","request_id":"req-00000001"}`}},
		refused: map[string][]string{methodForgeBranchDelete: {`{"id":"--all","commit":"0a1b0a1b0a1b0a1b0a1b0a1b0a1b0a1b0a1b0a1b","request_id":"req-00000001"}`, `{"id":"main","commit":"0a1b0a1b0a1b0a1b0a1b0a1b0a1b0a1b0a1b0a1b","request_id":"req-00000001"}`, `{"id":"S-0001","commit":"HEAD","request_id":"req-00000001"}`, `{"id":"S-0001","commit":"0a1b0a1b0a1b0a1b0a1b0a1b0a1b0a1b0a1b0a1b"}`}},
	})
}

// withStory is a clone whose project has the story S-0001, moved to states,
// and whose origin has its branch at a commit of its own, which it gives.
func withStory(t *testing.T, states ...string) (*clone, string) {
	t.Helper()
	c := realClone(t)
	c.forge = true
	for _, d := range []string{"wip/kanban/epics", "wip/kanban/stories", "wip/kanban/tasks", "wip/archive"} {
		if err := os.MkdirAll(filepath.Join(c.root, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	repo, err := workitem.Open(c.root)
	if err != nil {
		t.Fatal(err)
	}
	it, err := repo.Create(workitem.NewOptions{Type: workitem.Story, Title: "Berths", Owner: "olive", Now: t0})
	if err != nil {
		t.Fatal(err)
	}
	for i, to := range states {
		if _, err := repo.Transition(it, to, "olive", "not needed", t0.Add(time.Duration(i+1)*time.Minute)); err != nil {
			t.Fatal(err)
		}
	}
	return c, c.pushed("S-0001")
}

// pushed commits to story's branch in the other clone, pushes it, and gives
// its commit on origin.
func (c *clone) pushed(story string) string {
	c.t.Helper()
	gitIn(c.t, c.other, "switch", "-q", "-C", "story/"+story)
	gitIn(c.t, c.other, "commit", "-q", "--allow-empty", "-m", "theirs")
	gitIn(c.t, c.other, "push", "-q", "origin", "story/"+story)
	return strings.TrimSpace(gitIn(c.t, c.other, "rev-parse", "HEAD"))
}

// onOrigin is the branches origin has.
func (c *clone) onOrigin() string {
	c.t.Helper()
	return gitIn(c.t, c.origin, "for-each-ref", "--format=%(refname:short) %(objectname)", "refs/heads")
}

// S-1096: main.status's button on a cancelled story's branch deletes it from
// origin at the commit shown, journalled under forge, and the clone forgets
// it; asked again, origin's lack of it is an answer.
func TestForgeBranchDeleteDeletesAFinishedStorysBranch(t *testing.T) {
	c, at := withStory(t, "cancelled")
	c.git("fetch", "-q", "origin")
	st := c.status()
	if len(st.Branches) != 1 || len(st.Branches[0].Actions) != 1 || st.Branches[0].Actions[0].HostAction != ActionForge || !st.Branches[0].Actions[0].Enabled {
		t.Fatalf("main.status lists %+v, want S-0001's branch with its button", st.Branches)
	}
	button := st.Branches[0].Actions[0]
	var got OriginBranchDeleted
	if e := c.call(button.Method, button.Params, &got); e != nil {
		t.Fatal(e)
	}
	if want := (OriginBranchDeleted{Story: "S-0001", Branch: "story/S-0001", Commit: at}); got != want {
		t.Errorf("answered %+v, want %+v", got, want)
	}
	if left := c.onOrigin(); strings.Contains(left, "story/") || !strings.Contains(left, "main ") {
		t.Errorf("origin has %q", left)
	}
	if st = c.status(); len(st.Branches) != 0 {
		t.Errorf("afterwards main.status lists %+v", st.Branches)
	}
	if e := c.call(button.Method, button.Params, &got); e != nil || !got.Gone {
		t.Errorf("asked again: %+v %+v", got, e)
	}
	if len(c.journal) != 2 || c.journal[0].Action != ActionForge || c.journal[0].Detail != "Deleted story/S-0001 on origin, at "+at[:12] || c.journal[1].Detail != "Origin has no story/S-0001 any more" {
		t.Errorf("journalled %+v", c.journal)
	}
}

// S-1096 (row A24): an open story's branch goes when origin's holds commits
// the branch here lacks, which flai's push will not go over; one whose commits
// are all here, or with no branch here, stays.
func TestForgeBranchDeleteOfAnOpenStory(t *testing.T) {
	c, at := withStory(t)
	params := map[string]any{"id": "S-0001", "commit": at}
	before := c.onOrigin()
	if e := c.call(methodForgeBranchDelete, params, nil); refusedAs(t, e, OriginBranchOpen) == nil || !strings.Contains(e.Message, "no branch here") {
		t.Errorf("with no branch here: %+v", e)
	}
	c.git("fetch", "-q", "origin")
	c.git("branch", "-q", "--no-track", "story/S-0001", at)
	if e := c.call(methodForgeBranchDelete, params, nil); refusedAs(t, e, OriginBranchOpen) == nil || !strings.Contains(e.Message, "holds no commit") {
		t.Errorf("with the commits here: %+v", e)
	}
	if after := c.onOrigin(); after != before {
		t.Errorf("origin had %q and has %q", before, after)
	}
	c.git("branch", "-q", "-f", "story/S-0001", "main")
	if e := c.call(methodForgeBranchDelete, params, &OriginBranchDeleted{}); e != nil || strings.Contains(c.onOrigin(), "story/") {
		t.Errorf("with commits origin alone has: %+v, origin has %q", e, c.onOrigin())
	}
}

// movingOrigin is git that has the other clone push to story's branch before
// the deletion is pushed.
type movingOrigin struct {
	movingGit
	at string
}

func (g *movingOrigin) Run(dir, name string, args ...string) (string, error) {
	if g.at == "" && args[0] == "push" {
		g.at = g.c.pushed("S-0001")
	}
	return g.System.Run(dir, name, args...)
}

// S-1096: a branch someone pushed to since it was shown is kept, whether the
// push came before the request or under it; so is every branch when origin
// refuses, cannot be reached, or is not there, or while forge is off.
func TestForgeBranchDeleteKeepsTheBranch(t *testing.T) {
	c, shown := withStory(t, "cancelled")
	params := map[string]any{"id": "S-0001", "commit": shown}
	at := c.pushed("S-0001")
	e := c.call(methodForgeBranchDelete, params, nil)
	if data := refusedAs(t, e, OriginBranchMoved); data["commit"] != at {
		t.Errorf("a branch that moved: %v, want it at %s", data, at)
	}
	if st := c.status(); len(st.Branches) != 1 || st.Branches[0].Commit != at {
		t.Errorf("main.status lists %+v after the refusal, want the branch at %s", st.Branches, at)
	}
	g := &movingOrigin{movingGit: movingGit{c: c}}
	_, e = deleteOnOrigin(g, c.root, forgeBranchAsk{ID: "S-0001", Commit: at})
	if data := refusedAs(t, e, OriginBranchMoved); data["commit"] != g.at || !strings.Contains(c.onOrigin(), "story/S-0001 "+g.at) {
		t.Errorf("a branch that moved under the push: %v, origin has %q", data, c.onOrigin())
	}
	params["commit"] = g.at
	before := c.onOrigin()
	c.write(c.origin, "hooks/pre-receive", "#!/bin/sh\nexit 1\n")
	if err := os.Chmod(filepath.Join(c.origin, "hooks", "pre-receive"), 0o755); err != nil {
		t.Fatal(err)
	}
	refusedAs(t, c.call(methodForgeBranchDelete, params, nil), OriginBranchPush)
	c.git("remote", "set-url", "origin", filepath.Join(c.root, "gone.git"))
	refusedAs(t, c.call(methodForgeBranchDelete, params, nil), OriginBranchFetch)
	c.git("remote", "remove", "origin")
	refusedAs(t, c.call(methodForgeBranchDelete, params, nil), OriginBranchNoRemote)
	c.forge = false
	if e := c.call(methodForgeBranchDelete, params, nil); e == nil || e.Code != Disabled || !strings.Contains(e.Message, "flai serve enable forge") {
		t.Errorf("with forge off: %+v", e)
	}
	if after := c.onOrigin(); after != before {
		t.Errorf("origin had %q and has %q", before, after)
	}
}

// S-1096: only a story's ID and a commit's whole name are taken, and a story
// that is not there is not found.
func TestForgeBranchDeleteRefusesWhatIsNotAStoryOrACommit(t *testing.T) {
	p := harbour(t)
	c := &clone{t: t, root: p.Root, forge: true}
	whole := strings.Repeat("0a1b", 10)
	for _, params := range []map[string]any{{}, {"id": "main", "commit": whole}, {"id": "T-0001", "commit": whole}, {"id": "--all", "commit": whole}, {"id": "S-0001"}, {"id": "S-0001", "commit": "0a1b"}, {"id": "S-0001", "commit": "HEAD"}} {
		if e := c.call(methodForgeBranchDelete, params, nil); e == nil || e.Code != channel.CodeInvalidParams {
			t.Errorf("%v: %+v, want invalid params", params, e)
		}
	}
	if e := c.call(methodForgeBranchDelete, map[string]any{"id": "S-0999", "commit": whole}, nil); e == nil || e.Code != NotFound {
		t.Errorf("a story that is not there: %+v", e)
	}
}

// vanishing is git whose origin loses story/S-0001 as its deletion is pushed;
// the push then fails, or takes longer than it may when slow is set.
type vanishing struct {
	movingGit
	slow, keeps bool
	done        chan struct{}
}

func (g *vanishing) Run(dir, name string, args ...string) (string, error) {
	if args[0] != "push" {
		return g.System.Run(dir, name, args...)
	}
	if !g.keeps {
		gitIn(g.c.t, g.c.origin, "update-ref", "-d", "refs/heads/story/S-0001")
	}
	if g.slow {
		<-g.done
	}
	return "error: failed to push some refs", errors.New("exit status 1")
}

// S-1096: a branch that is gone once its deletion failed is gone, and a
// deletion origin did not answer in time is not said to have done nothing.
func TestForgeBranchDeleteThatOriginDoesNotConfirm(t *testing.T) {
	c, shown := withStory(t, "cancelled")
	ask := forgeBranchAsk{ID: "S-0001", Commit: shown}
	defer func(d time.Duration) { mainFetchTimeout = d }(mainFetchTimeout)
	mainFetchTimeout = 2 * time.Second
	done := make(chan struct{})
	defer close(done)
	_, e := deleteOnOrigin(&vanishing{movingGit: movingGit{c: c}, slow: true, keeps: true, done: done}, c.root, ask)
	refusedAs(t, e, OriginBranchAsked)
	if strings.Contains(e.Message, "nothing was deleted") || !strings.Contains(e.Message, "is not known") {
		t.Errorf("a deletion with no answer: %q", e.Message)
	}
	res, e := deleteOnOrigin(&vanishing{movingGit: movingGit{c: c}}, c.root, ask)
	if e != nil || !strings.Contains(string(res.(Written).Data), `"gone":true`) || len(c.status().Branches) != 0 {
		t.Errorf("a branch gone under the push: %+v %+v", res, e)
	}
}
