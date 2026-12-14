package serve

import (
	"context"
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/closeout"
	"github.com/bytepunx/system-flow/flai/internal/hostapi"
	"github.com/bytepunx/system-flow/flai/internal/mergequeue"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// behindGit is resolveGit with a main branch that moves: the main branch is
// at head, and the story's worktree lacks commits of it, which change paths
// since the worktree left it, while the branch itself changes own.
type behindGit struct {
	*resolveGit
	mu      sync.Mutex
	head    string
	commits []string
	paths   []string
	own     []string
}

func (g *behindGit) Run(dir, name string, args ...string) (string, error) {
	g.mu.Lock()
	head, commits, paths, own := g.head, g.commits, g.paths, g.own
	g.mu.Unlock()
	switch cmd := strings.Join(args, " "); {
	case name != "git":
	case cmd == "rev-parse --verify --quiet main^{commit}":
		return head + "\n", nil
	case cmd == "rev-list --abbrev-commit HEAD..main":
		return strings.Join(commits, "\n"), nil
	case cmd == "diff --no-renames --name-only HEAD...main":
		return strings.Join(paths, "\n"), nil
	case cmd == "diff --name-only --diff-filter=d main...HEAD":
		return strings.Join(own, "\n"), nil
	case cmd == "status --porcelain --untracked-files=all":
		return "", nil
	}
	return g.resolveGit.Run(dir, name, args...)
}

func (g *behindGit) RunInput(dir, name, _ string, args ...string) (string, error) {
	return g.Run(dir, name, args...)
}

// moveMain moves the main branch to head, with commits the worktree lacks
// that change paths.
func (g *behindGit) moveMain(head string, commits, paths []string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.head, g.commits, g.paths = head, commits, paths
}

// newBehindLab is a resolve lab whose story's branch lacks a commit of main,
// at main-1, that changes a path outside the wip folder.
func newBehindLab(t *testing.T) (*verifyLab, *fakeCloseOut, *behindGit) {
	t.Helper()
	lab, fake, rg := newResolveLab(t)
	git := &behindGit{resolveGit: rg, head: "main-1", commits: []string{"c0ffee1"}, paths: []string{"flai/main.go"}, own: []string{"flai/story.go"}}
	lab.pass.o.Git = git
	return lab, fake, git
}

// autoRequest is the request waiting for the lab's story, and whether one is.
func (lab *verifyLab) autoRequest() (closeout.Request, bool) {
	lab.t.Helper()
	data, err := os.ReadFile(closeout.File(lab.pass.dir(), lab.story, closeout.RequestSuffix))
	if os.IsNotExist(err) {
		return closeout.Request{}, false
	}
	var req closeout.Request
	if err == nil {
		err = json.Unmarshal(data, &req)
	}
	if err != nil {
		lab.t.Fatal(err)
	}
	return req, true
}

// takeRequest removes the request waiting for the lab's story, as the pass
// takes it.
func (lab *verifyLab) takeRequest() {
	lab.t.Helper()
	if err := os.Remove(closeout.File(lab.pass.dir(), lab.story, closeout.RequestSuffix)); err != nil {
		lab.t.Fatal(err)
	}
}

// askedEntries are the journal's entries of rebase and resolves flai serve
// asked for on its own.
func (lab *verifyLab) askedEntries() []hostapi.Entry {
	var out []hostapi.Entry
	for _, e := range lab.resolveJournal() {
		if e.Outcome == autoResolveAsked {
			out = append(out, e)
		}
	}
	return out
}

// S-0867 criterion 1: a story in review whose branch lacks a commit of main
// that changes a path outside the wip folder gets one rebase and resolve
// request by flai, journaled with why; it is not asked again while the
// request waits, nor at the same head of main once it was taken, but is at
// main's next head.
func TestAReviewStoryBehindMainIsAskedForItsRebaseAndResolveOncePerMainHead(t *testing.T) {
	t.Parallel()
	lab, _, git := newBehindLab(t)
	ctx := context.Background()
	lab.pass.lookBehind(ctx)
	req, ok := lab.autoRequest()
	if !ok || req.Story != lab.story || req.Kind != closeout.KindResolve || req.By != autoResolveBy || req.At.IsZero() {
		t.Fatalf("the request: %+v %v; want a rebase and resolve of %s by flai", req, ok, lab.story)
	}
	asked := lab.askedEntries()
	if len(asked) != 1 || asked[0].By != autoResolveBy || asked[0].Action != closeOutAction ||
		!strings.Contains(asked[0].Detail, lab.story+"'s branch lacks 1 commit of main, which change paths outside wip/: flai/main.go") {
		t.Fatalf("the journal of what flai serve asked: %+v", asked)
	}

	lab.pass.lookBehind(ctx)
	lab.takeRequest()
	lab.pass.lookBehind(ctx)
	if _, ok := lab.autoRequest(); ok {
		t.Fatal("asked again at the same head of main")
	}
	if n := len(lab.askedEntries()); n != 1 {
		t.Fatalf("asked %d times at one head of main, want once", n)
	}

	git.moveMain("main-2", []string{"c0ffee2", "c0ffee1"}, []string{"flai/main.go", "flai/more.go"})
	lab.pass.lookBehind(ctx)
	if req, ok := lab.autoRequest(); !ok || req.By != autoResolveBy {
		t.Fatalf("not asked at main's next head: %+v %v", req, ok)
	}
	if n := len(lab.askedEntries()); n != 2 {
		t.Fatalf("asked %d times over two heads of main, want twice", n)
	}
}

// S-0867 criterion 1, ADR-0135: a branch level with main, or behind it only
// by commits that change wip paths the branch does not change, is not asked
// for; one behind by a wip path it changes too is.
func TestOnlyABranchTheSyncStepWouldStopIsAskedFor(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name    string
		commits []string
		paths   []string
		own     []string
		asked   bool
	}{
		{name: "level with main"},
		{name: "behind only in wip", commits: []string{"c0ffee1"}, paths: []string{"wip/kanban/board.md", "wip/agents/S-0009.md"}, own: []string{"flai/story.go", "wip/agents/S-0001.md"}},
		{name: "behind in a wip path it changes too", commits: []string{"c0ffee1"}, paths: []string{"wip/agents/S-0001.md"}, own: []string{"flai/story.go", "wip/agents/S-0001.md"}, asked: true},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			lab, _, git := newBehindLab(t)
			git.mu.Lock()
			git.commits, git.paths, git.own = c.commits, c.paths, c.own
			git.mu.Unlock()
			lab.pass.lookBehind(context.Background())
			if _, ok := lab.autoRequest(); ok != c.asked {
				t.Fatalf("asked %v, want %v", ok, c.asked)
			}
			if c.asked && !strings.Contains(lab.askedEntries()[0].Detail, "which change wip/ paths the branch changes too: wip/agents/S-0001.md") {
				t.Errorf("the journal of what flai serve asked: %+v", lab.askedEntries())
			}
		})
	}
}

// S-0867 criterion 1: a story behind main is not asked for while a job of it
// runs, a request of it is held for an upgrade, the merge queue holds it, a
// rebase waits in its worktree, it is not in review, or flai serve holds new
// jobs for an upgrade; nor, under ADR-0376, while a thread on it or one of
// its tasks is open or answered, the orchestrator's own included.
func TestAStoryBehindMainIsNotAskedForWhileSomethingElseHasIt(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name string
		set  func(lab *verifyLab)
	}{
		{name: "a job runs", set: func(lab *verifyLab) {
			if !lab.pass.track(lab.story, lab.story+"-job", "") {
				lab.t.Fatal("the job was not tracked")
			}
		}},
		{name: "a request is held", set: func(lab *verifyLab) {
			lab.writeCache(closeout.File(lab.pass.dir(), lab.story, closeout.HeldSuffix), `{"story":"`+lab.story+`","kind":"resolve","by":"alex"}`)
		}},
		{name: "it is enqueued", set: func(lab *verifyLab) {
			data, err := json.Marshal(mergequeue.State{Enqueued: []mergequeue.Enqueued{{Story: lab.story, By: "alex", At: time.Now()}}})
			if err != nil {
				lab.t.Fatal(err)
			}
			lab.writeCache(mergequeue.StatePath(lab.repo.CacheDir()), string(data))
		}},
		{name: "a rebase waits", set: func(lab *verifyLab) { lab.write(filepath.Join("rebase-merge", "onto"), "main-0\n") }},
		{name: "it is not in review", set: func(lab *verifyLab) { lab.moveStory(workitem.InProgress) }},
		{name: "an upgrade holds new jobs", set: func(lab *verifyLab) { lab.drain.hold("9.9.9") }},
		{name: "a thread on the story is open", set: func(lab *verifyLab) { lab.openThread(lab.story, "alex") }},
		{name: "a thread on a task of it is answered", set: func(lab *verifyLab) {
			th := lab.openThread(lab.task(), "agent-"+lab.story)
			if _, err := threads.Reply(lab.repo, th.ID, "alex", "Yes.", time.Now()); err != nil {
				lab.t.Fatal(err)
			}
		}},
		{name: "the orchestrator's own thread on it is open", set: func(lab *verifyLab) {
			lab.openThread(lab.story, workitem.ActivityOrchestrator)
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			lab, _, _ := newBehindLab(t)
			c.set(lab)
			lab.pass.lookBehind(context.Background())
			if req, ok := lab.autoRequest(); ok {
				t.Fatalf("asked: %+v", req)
			}
			if n := len(lab.askedEntries()); n != 0 {
				t.Fatalf("%d asks journaled, want none", n)
			}
		})
	}
}

// openThread opens a thread on on, an item of the lab's, by author.
func (lab *verifyLab) openThread(on, author string) *threads.Thread {
	lab.t.Helper()
	th, err := threads.New(lab.repo, threads.NewOptions{Title: "What is its cost of delay?", On: on, Author: author, Text: "Which figure?", Now: time.Now()})
	if err != nil {
		lab.t.Fatal(err)
	}
	return th
}

// task is the ID of the lab's story's task.
func (lab *verifyLab) task() string {
	lab.t.Helper()
	items, err := lab.repo.List(false)
	if err != nil {
		lab.t.Fatal(err)
	}
	for _, it := range items {
		if it.Type == workitem.Task && workitem.CanonicalID(it.Parent) == lab.story {
			return it.ID
		}
	}
	lab.t.Fatalf("%s has no task", lab.story)
	return ""
}

// S-0961 criterion 1, I-0474, ADR-0376: S-0940 waited in review on the
// operator's answer on a thread while main moved six times, and flai serve
// asked a rebase and resolve at each head. A story a thread holds is asked
// for at no head of main; once the thread is resolved it is asked once, at
// main's head then, and not again at that head.
func TestAStoryAThreadHoldsIsAskedForOnceTheThreadIsResolved(t *testing.T) {
	t.Parallel()
	lab, _, git := newBehindLab(t)
	ctx := context.Background()
	th := lab.openThread(lab.story, "agent-"+lab.story)
	lab.pass.lookBehind(ctx)
	git.moveMain("main-2", []string{"c0ffee2", "c0ffee1"}, []string{"flai/main.go", "flai/more.go"})
	lab.pass.lookBehind(ctx)
	if req, ok := lab.autoRequest(); ok {
		t.Fatalf("asked while a thread holds the story: %+v", req)
	}
	if n := len(lab.askedEntries()); n != 0 {
		t.Fatalf("%d asks journaled while a thread holds the story, want none", n)
	}

	if _, err := threads.Resolve(lab.repo, th.ID, "alex", "the figure stands", time.Now()); err != nil {
		t.Fatal(err)
	}
	lab.pass.lookBehind(ctx)
	if req, ok := lab.autoRequest(); !ok || req.By != autoResolveBy {
		t.Fatalf("not asked once the thread is resolved: %+v %v", req, ok)
	}
	asked := lab.askedEntries()
	if len(asked) != 1 || !strings.HasSuffix(asked[0].Detail, "asked for its rebase and resolve at main-2") {
		t.Fatalf("the journal of what flai serve asked: %+v; want one ask at main-2", asked)
	}
	lab.takeRequest()
	lab.pass.lookBehind(ctx)
	if req, ok := lab.autoRequest(); ok {
		t.Fatalf("asked again at the same head of main: %+v", req)
	}
	if n := len(lab.askedEntries()); n != 1 {
		t.Fatalf("asked %d times, want once", n)
	}
}

// writeCache writes a file under the project's cache.
func (lab *verifyLab) writeCache(path, content string) {
	lab.t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		lab.t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		lab.t.Fatal(err)
	}
}

// resolveTells records the resolve notifications the pass tells the
// dashboard.
type resolveTells struct {
	mu    sync.Mutex
	notes []map[string]string
}

func (t *resolveTells) notify(method string, params any) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	if p, ok := params.(map[string]string); ok && method == ResolveChanged {
		t.notes = append(t.notes, p)
	}
	return true
}

func (t *resolveTells) all() []map[string]string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return append([]map[string]string(nil), t.notes...)
}

// S-0867 criteria 1 and 5: the verify pass looks for stories behind main no
// more often than every autoResolveEvery; once it looks, the request it
// writes is taken in the same look and runs a rebase and resolve by flai,
// which tells the dashboard as it starts its rebase, starts its close-out,
// and ends, with its verdict and outcome.
func TestTheVerifyPassAsksForARebaseAndResolveOnItsOwnAndTellsTheDashboardItsSteps(t *testing.T) {
	t.Parallel()
	lab, fake, _ := newBehindLab(t)
	tells := &resolveTells{}
	lab.pass.notify = tells.notify
	t.Cleanup(lab.wg.Wait)
	ctx := context.Background()
	lab.pass.auto.at = time.Now()
	lab.pass.look(ctx)
	if n := len(lab.askedEntries()); n != 0 || len(fake.ran()) != 0 {
		t.Fatalf("looked within %s of the last look: %d asks, ran %q", autoResolveEvery, n, argvs(fake.ran()))
	}

	lab.pass.auto.at = time.Now().Add(-autoResolveEvery)
	lab.pass.look(ctx)
	job := lab.endedJob()
	if job.Kind != closeout.KindResolve || job.By != autoResolveBy || job.Verdict != closeout.VerdictPassed || job.Outcome != closeout.OutcomeStayed {
		t.Fatalf("the ended job: %+v", job)
	}
	if got := argvs(fake.ran()); len(got) != 2 || strings.Join(got[0], " ") != syncArgv(lab.story) || strings.Join(got[1], " ") != closeOutArgv(lab.story) {
		t.Fatalf("the job ran %q", got)
	}
	if n := len(lab.askedEntries()); n != 1 {
		t.Fatalf("%d asks journaled, want one", n)
	}
	waitFor(t, "the job's end told", func() bool { return len(tells.all()) == 3 })
	notes := tells.all()
	want := []map[string]string{
		{"project": "t", "story": lab.story, "step": closeout.StepRebase},
		{"project": "t", "story": lab.story, "step": closeout.StepCloseOut},
		{"project": "t", "story": lab.story, "step": resolveEnded, "verdict": closeout.VerdictPassed, "outcome": closeout.OutcomeStayed},
	}
	for i := range want {
		if !maps.Equal(notes[i], want[i]) {
			t.Errorf("notification %d: %v, want %v", i+1, notes[i], want[i])
		}
	}
}
