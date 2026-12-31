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
	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/hostapi"
	"github.com/bytepunx/system-flow/flai/internal/mergequeue"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/verify"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// behindGit is resolveGit with a main branch that moves: the main branch is
// at head, and the story's worktree lacks commits of it, which change paths
// since the worktree left it, and since any commit a flai verify report of
// the story ran over, while the branch itself changes own.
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
	case strings.HasPrefix(cmd, "diff --no-renames --name-only ") && strings.HasSuffix(cmd, " main"):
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
		!strings.Contains(asked[0].Detail, lab.story+"'s branch lacks 1 commit of main and has no passing flai verify to judge them by, and they change paths outside flai's folders: flai/main.go") {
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
// for; one behind by a wip path it changes too is. S-1010 criterion 1,
// ADR-0342 §4: with no passing flai verify to judge them by, the digest and
// issues folders are left out as the wip folder is.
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
		{name: "behind only in the digest and issues", commits: []string{"c0ffee1"}, paths: []string{"design/digest/D-0001-x.md", "design/issues/I-0001-x.md"}, own: []string{"flai/story.go"}},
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
			if c.asked && !strings.Contains(lab.askedEntries()[0].Detail, "they change paths under flai's folders the branch changes too: wip/agents/S-0001.md") {
				t.Errorf("the journal of what flai serve asked: %+v", lab.askedEntries())
			}
		})
	}
}

// S-1010 criteria 1, 2, and 3: a story in review whose last flai verify
// passed over flai/story.go is asked for by the acceptance's
// verify_behind_main: not when main gains only a digest entry, only an issue,
// or only a file of a Go package the story neither changes nor imports; once,
// naming the path, when main changes flai/story.go, which its rebase could
// stop on; and once, naming the path and the tier, when main changes a file
// of its package that sends back a tier its verify ran, unless the
// operator's acceptance would enqueue it, whose batch runs the tier again
// (ADR-0308), and then again while the queue is held.
func TestAReviewStoryIsAskedForOnlyWhenItsAcceptanceWouldStop(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name  string
		paths []string
		queue string // the merge queue: "" off, batches, held
		asked string // what the journal's ask names; "" for none
	}{
		{name: "a digest entry", paths: []string{"design/digest/D-0001-x.md"}},
		{name: "an issue", paths: []string{"design/issues/I-0001-x.md"}},
		{name: "a package it neither changes nor imports", paths: []string{"flai/other/y.go"}},
		{name: "a path it changes", paths: []string{"flai/story.go"},
			asked: "lacks 1 commit of main, which change paths the branch changes too, so its rebase could stop: flai/story.go"},
		{name: "a path of its package", paths: []string{"flai/helper.go"},
			asked: "lacks 1 commit of main, whose paths overlapping its change set send back go-test at its acceptance: flai/helper.go"},
		{name: "a path of its package with an acceptance that enqueues it", paths: []string{"flai/helper.go"}, queue: "batches"},
		{name: "a path of its package with the queue held", paths: []string{"flai/helper.go"}, queue: "held",
			asked: "send back go-test at its acceptance: flai/helper.go"},
		{name: "a path it changes with an acceptance that enqueues it", paths: []string{"flai/story.go"}, queue: "batches",
			asked: "so its rebase could stop: flai/story.go"},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			lab, _, git := newBehindLab(t)
			lab.verifiedOverStory()
			switch c.queue {
			case "held":
				data, err := json.Marshal(mergequeue.State{Held: true, HeldBy: "alex"})
				if err != nil {
					t.Fatal(err)
				}
				lab.writeCache(mergequeue.StatePath(lab.repo.CacheDir()), string(data))
				fallthrough
			case "batches":
				lab.turnQueueOn()
			}
			git.moveMain("main-2", []string{"c0ffee2"}, c.paths)
			ctx := context.Background()
			lab.pass.lookBehind(ctx)
			lab.pass.lookBehind(ctx)
			asked := lab.askedEntries()
			if c.asked == "" {
				if len(asked) != 0 {
					t.Fatalf("asked: %+v", asked)
				}
				return
			}
			if len(asked) != 1 || !strings.Contains(asked[0].Detail, c.asked) {
				t.Fatalf("the journal of what flai serve asked: %+v; want one ask naming %q", asked, c.asked)
			}
			if _, ok := lab.autoRequest(); !ok {
				t.Fatal("no request written")
			}
		})
	}
}

// verifiedOverStory gives the lab's story a passing flai verify over its
// branch's change, flai/story.go, which ran the tier go-test, selected by
// flai's Go files; the module flai holds the packages flai, of story.go and
// helper.go, and flai/other, of y.go, in the main checkout and the worktree
// alike.
func (lab *verifyLab) verifiedOverStory() {
	lab.t.Helper()
	files := map[string]string{
		"flai/go.mod":     "module example.com/flai\n",
		"flai/story.go":   "package flai\n",
		"flai/helper.go":  "package flai\n",
		"flai/other/y.go": "package other\n",
	}
	for rel, content := range files {
		lab.write(rel, content)
		lab.writeMain(rel, content)
	}
	lab.write("system-flow.yaml", "version: 1\nname: t\nkey: t\nlayout:\n  design: design\n  docs: docs\n  wip: wip\n"+
		"tests:\n  - name: go-test\n    command: [scripts/test.sh]\n    paths: [\"flai/**\"]\n")
	rep := verify.Report{Story: lab.story, Commit: "head-a", Base: "main", BaseCommit: "main-1", MergeBase: "main-0", Passed: true,
		Paths: []string{"flai/story.go"}, Steps: []verify.Step{{Name: "go-test", Tier: true, State: verify.Passed}}}
	if err := verify.SaveReport(lab.repo, rep); err != nil {
		lab.t.Fatal(err)
	}
}

// writeMain writes a file of the main checkout.
func (lab *verifyLab) writeMain(rel, content string) {
	lab.t.Helper()
	path := filepath.Join(lab.repo.Root, rel)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		lab.t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		lab.t.Fatal(err)
	}
}

// turnQueueOn turns the merge queue on for the lab, the orchestrator
// allowed to accept, so that the operator's acceptance enqueues a story.
func (lab *verifyLab) turnQueueOn() {
	lab.t.Helper()
	path := filepath.Join(lab.repo.Root, "system-flow.yaml")
	data, err := os.ReadFile(path)
	if err != nil {
		lab.t.Fatal(err)
	}
	if err := os.WriteFile(path, append(data, "orchestration:\n  permissions:\n    accept_reviews: true\n"...), 0o644); err != nil {
		lab.t.Fatal(err)
	}
	lab.pass.o.Host.Enabled = func(action, _ string) bool { return action == hostapi.ActionMergeQueue }
}

// S-1105: requests are taken beside the look for stories behind main, so
// something may have the story by the time the look has read git and asks: a
// job that started, or a request that waits, is held, or is being answered.
// The look then writes no request and does not remember that it asked, and the
// look after that is over asks.
func TestAStoryTakenWhileTheLookReadsGitIsNotAskedFor(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name string
		take func(lab *verifyLab) (settle func())
	}{
		{name: "a job started", take: func(lab *verifyLab) func() {
			if err := lab.pass.track(lab.story, "other-job", ""); err != nil {
				lab.t.Fatal(err)
			}
			return func() { lab.pass.forget(lab.story, "other-job") }
		}},
		{name: "a request is being answered", take: func(lab *verifyLab) func() {
			if !lab.pass.claim(lab.story, claimRequest) {
				lab.t.Fatal("the story was not claimed")
			}
			return func() { lab.pass.unclaim(lab.story) }
		}},
		{name: "a request is held", take: func(lab *verifyLab) func() {
			held := closeout.File(lab.pass.dir(), lab.story, closeout.HeldSuffix)
			lab.writeCache(held, `{"story":"`+lab.story+`","kind":"resolve","by":"alex"}`)
			return func() {
				if err := os.Remove(held); err != nil {
					lab.t.Fatal(err)
				}
			}
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			lab, _, _ := newBehindLab(t)
			settle := c.take(lab)
			// what lookBehind does once it read git, having found the story
			// free before that
			lab.pass.askBehind(lab.pass.dir(), lab.story, "main-1", "main moved")
			if req, ok := lab.autoRequest(); ok {
				t.Errorf("asked: %+v", req)
			}
			if n := len(lab.askedEntries()); n != 0 || lab.pass.auto.asked[lab.story] != "" {
				t.Errorf("%d asks journaled, remembered %q; want none", n, lab.pass.auto.asked[lab.story])
			}
			settle()
			lab.pass.lookBehind(context.Background())
			if _, ok := lab.autoRequest(); !ok || lab.pass.busy(lab.story) {
				t.Errorf("the look after: asked %v, the story busy %v; want it asked and its claim given back", ok, lab.pass.busy(lab.story))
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
			if err := lab.pass.track(lab.story, lab.story+"-job", ""); err != nil {
				lab.t.Fatalf("the job was not tracked: %v", err)
			}
		}},
		{name: "a request of it is being answered", set: func(lab *verifyLab) {
			if !lab.pass.claim(lab.story, claimRequest) {
				lab.t.Fatal("the story was not claimed")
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
// writes is taken and runs a rebase and resolve by flai,
// which tells the dashboard as it starts its rebase, starts its close-out,
// and ends, with its verdict and outcome.
func TestTheVerifyPassAsksForARebaseAndResolveOnItsOwnAndTellsTheDashboardItsSteps(t *testing.T) {
	t.Parallel()
	lab, fake, _ := newBehindLab(t)
	tells := &resolveTells{}
	lab.pass.notify = tells.notify
	t.Cleanup(lab.wg.Wait)
	// main's head is where the pass last read it, so the look asks no
	// rebase ahead of the interval (mainMoved)
	lab.pass.auto.at, lab.pass.auto.seen = time.Now(), "main-1"
	lab.lookAndTake()
	if n := len(lab.askedEntries()); n != 0 || len(fake.ran()) != 0 {
		t.Fatalf("looked within %s of the last look: %d asks, ran %q", autoResolveEvery, n, argvs(fake.ran()))
	}

	lab.pass.auto.at = time.Now().Add(-autoResolveEvery)
	lab.lookAndTake()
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

// beforeLaneApprove puts the lab's story on the merge queue's list, by alex:
// with the validating lane its approval (ADR-0394 §1), without it its place
// in the queue.
func (lab *verifyLab) beforeLaneApprove() {
	lab.t.Helper()
	data, err := json.Marshal(mergequeue.State{Enqueued: []mergequeue.Enqueued{{Story: lab.story, By: "alex", At: time.Now()}}})
	if err != nil {
		lab.t.Fatal(err)
	}
	lab.writeCache(mergequeue.StatePath(lab.repo.CacheDir()), string(data))
}

// S-1029 criteria 1 and 2, ADR-0401 §1: on a board with the validating lane
// after review, a story in review that is approved, behind main by a path
// its branch changes, gets one rebase and resolve request by flai, journaled
// with why; it is not asked again at the same head of main, but is at main's
// next head. A landing whose paths do not overlap the branch asks for
// nothing.
func TestBeforeLaneAnApprovedStoryInReviewIsAskedForOncePerMainHead(t *testing.T) {
	t.Parallel()
	t.Run("overlapping", func(t *testing.T) {
		t.Parallel()
		lab, _, git := newBehindLab(t)
		lab.verifiedOverStory()
		lab.validatingLaneResolveBoard()
		lab.beforeLaneApprove()
		git.moveMain("main-2", []string{"c0ffee2"}, []string{"flai/story.go"})
		ctx := context.Background()
		lab.pass.lookBehind(ctx)
		req, ok := lab.autoRequest()
		if !ok || req.Story != lab.story || req.Kind != closeout.KindResolve || req.By != autoResolveBy {
			t.Fatalf("the request: %+v %v; want a rebase and resolve of %s in review by flai", req, ok, lab.story)
		}
		asked := lab.askedEntries()
		if len(asked) != 1 || !strings.Contains(asked[0].Detail, "so its rebase could stop: flai/story.go") {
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
		git.moveMain("main-3", []string{"c0ffee3", "c0ffee2"}, []string{"flai/story.go", "flai/more.go"})
		lab.pass.lookBehind(ctx)
		if req, ok := lab.autoRequest(); !ok || req.By != autoResolveBy {
			t.Fatalf("not asked at main's next head: %+v %v", req, ok)
		}
		if n := len(lab.askedEntries()); n != 2 {
			t.Fatalf("asked %d times over two heads of main, want twice", n)
		}
	})
	t.Run("not overlapping", func(t *testing.T) {
		t.Parallel()
		lab, _, git := newBehindLab(t)
		lab.verifiedOverStory()
		lab.validatingLaneResolveBoard()
		lab.beforeLaneApprove()
		git.moveMain("main-2", []string{"c0ffee2"}, []string{"design/digest/D-0001-x.md"})
		lab.pass.lookBehind(context.Background())
		if req, ok := lab.autoRequest(); ok {
			t.Fatalf("asked for a landing that does not overlap the branch: %+v", req)
		}
		if n := len(lab.askedEntries()); n != 0 {
			t.Fatalf("%d asks journaled, want none", n)
		}
	})
}

// S-1029 criterion 1, ADR-0401 §1: a story in the validating lane, behind
// main by a path its branch changes, is left to the lane's state job and
// gets no rebase and resolve request from the look.
func TestBeforeLaneAStoryInTheLaneIsNotAskedFor(t *testing.T) {
	t.Parallel()
	lab, _, git := newBehindLab(t)
	lab.verifiedOverStory()
	lab.validatingLaneResolveBoard()
	lab.validatingLaneResolveValidate()
	git.moveMain("main-2", []string{"c0ffee2"}, []string{"flai/story.go"})
	lab.pass.lookBehind(context.Background())
	if req, ok := lab.autoRequest(); ok {
		t.Fatalf("asked for a story in the validating lane: %+v", req)
	}
	if n := len(lab.askedEntries()); n != 0 {
		t.Fatalf("%d asks journaled for a story in the lane, want none", n)
	}
}

// S-1029, ADR-0401 §1, ADR-0395 §2: a story in review on the merge queue's
// list, behind main by a path its branch changes, is asked for with the
// validating lane, where the list holds approvals, and not without it, where
// the queue's batch rebases it.
func TestBeforeLaneTheEnqueueSkipHoldsOnlyWithoutTheLane(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name  string
		lane  bool
		asked int
	}{
		{name: "with the lane", lane: true, asked: 1},
		{name: "without the lane"},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			lab, _, git := newBehindLab(t)
			lab.verifiedOverStory()
			if c.lane {
				lab.validatingLaneResolveBoard()
			}
			lab.beforeLaneApprove()
			git.moveMain("main-2", []string{"c0ffee2"}, []string{"flai/story.go"})
			lab.pass.lookBehind(context.Background())
			if n := len(lab.askedEntries()); n != c.asked {
				t.Fatalf("%d asks journaled, want %d", n, c.asked)
			}
			if _, ok := lab.autoRequest(); ok != (c.asked > 0) {
				t.Fatalf("a request written: %v, want %v", ok, c.asked > 0)
			}
		})
	}
}

// mainMovedLook runs one look of the lab's pass on the validating lane's
// board, the lab's story approved in review and behind main, at main-2, by a
// path its branch changes, with the look for state jobs, and so the lane's
// pull, due and the look for stories behind main not due on its own; seen is
// the head of main the pass last read. It answers whether a request of the
// story waited when the lane worked out which approved stories it may pull,
// and how many asks the journal held then and holds once the look ends.
func mainMovedLook(t *testing.T, seen string) (waited bool, askedAtPull, asked int) {
	t.Helper()
	lab, _, git := newBehindLab(t)
	lab.verifiedOverStory()
	lab.validatingLaneResolveBoard()
	lab.beforeLaneApprove()
	git.moveMain("main-2", []string{"c0ffee2"}, []string{"flai/story.go"})
	pulls := 0
	lab.pass.lane.queue = func(execx.Runner, *workitem.Repo, time.Time) (mergequeue.Queue, error) {
		pulls++
		waited, askedAtPull = requestWaits(lab.pass.dir(), lab.story), len(lab.askedEntries())
		return mergequeue.Queue{}, nil
	}
	lab.pass.lane.preflight = func(context.Context, *workitem.Repo) (mergequeue.PreflightReport, error) {
		return mergequeue.PreflightReport{}, nil
	}
	t.Cleanup(lab.wg.Wait)
	lab.pass.auto.seen = seen
	lab.pass.statesAt, lab.pass.auto.at = time.Time{}, time.Now()
	lab.lookOnce()
	if pulls != 1 {
		t.Fatalf("the lane worked out its pull %d times in the look, want once", pulls)
	}
	return waited, askedAtPull, len(lab.askedEntries())
}

// S-1029 criterion 1, ADR-0401 §1, §3: a look in which the lane's pull is
// due, and in which main's head moved since the pass last read it, asks the
// rebase and resolve of a story waiting before the lane that the landing
// overlaps before the lane works out its pull, though the look for stories
// behind main is not due on its own, so that the request holds the story as
// rebase_unsettled while the lane looks.
func TestMainMovedAsksTheRebaseBeforeTheLanePulls(t *testing.T) {
	t.Parallel()
	waited, atPull, asked := mainMovedLook(t, "main-1")
	if !waited || atPull != 1 {
		t.Fatalf("when the lane looked, a request waited %v, %d asks journaled; want the story's request asked before it", waited, atPull)
	}
	if asked != 1 {
		t.Fatalf("%d asks journaled in the look, want one", asked)
	}
}

// S-1029, ADR-0401 §1: a look in which the lane's pull is due and main's
// head has not moved since the pass last read it does not look for stories
// behind main ahead of its own interval.
func TestMainMovedNotLeavesTheLookForStoriesBehindMainToItsInterval(t *testing.T) {
	t.Parallel()
	waited, atPull, asked := mainMovedLook(t, "main-2")
	if waited || atPull != 0 || asked != 0 {
		t.Fatalf("with main where the pass last read it: a request waited %v at the lane's pull, %d asks then, %d once the look ended; want none", waited, atPull, asked)
	}
}
