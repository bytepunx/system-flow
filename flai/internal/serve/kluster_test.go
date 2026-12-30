package serve

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/actions"
	"github.com/bytepunx/system-flow/flai/internal/closeout"
	"github.com/bytepunx/system-flow/flai/internal/hostapi"
	"github.com/bytepunx/system-flow/flai/internal/kluster"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workflow"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// fakeKluster is a KlusterRunner that runs no cluster: it records each call,
// answers Absent with absent, fails Up with upErr, and fails each deploy with
// what fail answers for its story and head. A deploy writes the namespace's
// record, as the kluster package does, unless it was refused before its
// first step; a teardown removes it, or fails with teardownErr, and answers
// kluster.ErrNotDeployed without one; a promotion fails with promoteErr.
// While gate is not nil, each deploy says it started on started and waits for
// gate before it ends. With stopCutDeploy, each deploy, and with
// stopCutPromote each promotion, says it started on started and runs until
// its context ends, then fails as the kluster package does when flai serve's
// stop cuts a step: interrupted, wrapping the context's cause. Heal counts
// its calls in heals, apart from calls, and answers what heal does, or that
// the kubeconfig was not stale while heal is nil.
type fakeKluster struct {
	mu          sync.Mutex
	calls       []string // "absent", "up", "deploy S-nnnn <head>", "teardown S-nnnn", or "promote <branch>"
	absent      bool
	upErr       error
	fail        func(story, head string) error
	teardownErr error
	promoteErr  error
	gate        chan struct{}
	started     chan string
	inFlight    int
	most        int
	by          []string // who each deploy and teardown was for, in order
	heal        func() (bool, error)
	heals       int

	stopCutDeploy, stopCutPromote bool
}

// stopCut is a step cut by ctx's end, once ctx has ended, as the kluster
// package's Cluster.step makes it.
func stopCut(ctx context.Context, step string) error {
	<-ctx.Done()
	return &kluster.StepError{Step: step, ExitCode: -1, Err: fmt.Errorf("%w: signal: killed", context.Cause(ctx))}
}

func (f *fakeKluster) note(call string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, call)
}

func (f *fakeKluster) Absent(context.Context, string, manifest.Manifest) (bool, error) {
	f.note("absent")
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.absent, nil
}

func (f *fakeKluster) Up(_ context.Context, _ string, _ manifest.Manifest, out io.Writer) error {
	f.note("up")
	fmt.Fprintln(out, "kluster up")
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.upErr == nil {
		f.absent = false
	}
	return f.upErr
}

func (f *fakeKluster) Deploy(ctx context.Context, root string, _ manifest.Manifest, by, story, _, _, commit string) (kluster.Record, error) {
	f.note("deploy " + story + " " + commit)
	f.mu.Lock()
	f.by = append(f.by, by)
	f.inFlight++
	f.most = max(f.most, f.inFlight)
	gate, started, fail, cut := f.gate, f.started, f.fail, f.stopCutDeploy
	f.mu.Unlock()
	if started != nil {
		started <- story
	}
	if gate != nil {
		<-gate
	}
	if cut {
		fail = func(string, string) error { return stopCut(ctx, kluster.StepDeploy) }
	}
	f.mu.Lock()
	f.inFlight--
	f.mu.Unlock()
	r := kluster.Record{Story: story, Commit: commit, Outcome: kluster.OutcomePassed, AskedBy: by, StartedAt: time.Now().UTC()}
	var err error
	if fail != nil {
		err = fail(story, commit)
	}
	var se *kluster.StepError
	if err != nil && !errors.As(err, &se) {
		return kluster.Record{}, err // refused before its first step: no record
	}
	if err != nil {
		r.Outcome, r.FailedStep, r.ExitCode = kluster.OutcomeFailed, se.Step, se.ExitCode
	}
	if errors.Is(err, kluster.ErrServeStopped) {
		r.Outcome = kluster.OutcomeInterrupted
	}
	writeFakeRecord(root, r)
	return r, err
}

// writeFakeRecord writes r as its namespace's record, as a deploy does.
func writeFakeRecord(root string, r kluster.Record) {
	ns, _ := kluster.StoryNamespace(r.Story)
	r.Namespace = ns
	data, _ := json.Marshal(r)
	_ = os.MkdirAll(filepath.Dir(kluster.RecordPath(root, ns)), 0o755)
	_ = os.WriteFile(kluster.RecordPath(root, ns), data, 0o644)
}

func (f *fakeKluster) Teardown(_ context.Context, root string, _ manifest.Manifest, by, story, _ string) (kluster.Record, error) {
	f.note("teardown " + story)
	f.mu.Lock()
	f.by = append(f.by, by)
	f.mu.Unlock()
	ns, _ := kluster.StoryNamespace(story)
	r, ok, err := kluster.ReadRecord(root, ns)
	if err != nil {
		return kluster.Record{}, err
	}
	if !ok {
		return kluster.Record{}, fmt.Errorf("%s: %w", story, kluster.ErrNotDeployed)
	}
	f.mu.Lock()
	terr := f.teardownErr
	f.mu.Unlock()
	if terr != nil {
		return r, terr
	}
	_ = os.Remove(kluster.RecordPath(root, ns))
	return r, nil
}

func (f *fakeKluster) Promote(ctx context.Context, _ string, _ manifest.Manifest, branch string) (kluster.Record, error) {
	f.note("promote " + branch)
	f.mu.Lock()
	started, cut := f.started, f.stopCutPromote
	f.mu.Unlock()
	if cut {
		if started != nil {
			started <- branch
		}
		return kluster.Record{Namespace: "t", Commit: klHeadC, Outcome: kluster.OutcomeInterrupted}, stopCut(ctx, kluster.StepDeploy)
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	r := kluster.Record{Namespace: "t", Commit: klHeadC, Outcome: kluster.OutcomePassed}
	if f.promoteErr != nil {
		r.Outcome = kluster.OutcomeFailed
		return r, f.promoteErr
	}
	return r, nil
}

func (f *fakeKluster) Heal(context.Context, string, manifest.Manifest) (bool, error) {
	f.mu.Lock()
	f.heals++
	heal := f.heal
	f.mu.Unlock()
	if heal == nil {
		return false, nil
	}
	return heal()
}

// healed is the number of heals so far.
func (f *fakeKluster) healed() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.heals
}

// since are the calls made after the first n.
func (f *fakeKluster) since(n int) []string {
	return f.all()[n:]
}

// deploys are the deploy calls made so far.
func (f *fakeKluster) deploys() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []string
	for _, c := range f.calls {
		if strings.HasPrefix(c, "deploy ") {
			out = append(out, c)
		}
	}
	return out
}

func (f *fakeKluster) all() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.calls...)
}

// klusterHeads answers git rev-parse of a story's branch from heads, by
// story, and git status in a folder from dirty, by folder: clean when it
// names none. Once history sets parent, it answers merge-base --is-ancestor
// by walking parent, and diff --name-only with the files each commit after
// the first up to the second changed, or with what rebased says differs from
// the first, a commit a rebase took out of the history, or diffErr, and
// cat-file -e with every commit there. It answers git show
// <commit>:<path> with the file at path in root, as though every commit held
// the main checkout's files, but for a commit shows names: that one holds
// its files alone, by path, and git show of any other path in it fails as
// git does.
type klusterHeads struct {
	mu      sync.Mutex
	root    string
	heads   map[string]string
	dirty   map[string]string
	parent  map[string]string
	files   map[string][]string
	rebased map[string][]string
	shows   map[string]map[string]string
	diffErr error
}

// holds makes commit hold files alone, by path, for git show.
func (g *klusterHeads) holds(commit string, files map[string]string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.shows == nil {
		g.shows = map[string]map[string]string{}
	}
	g.shows[commit] = files
}

// show answers git show <commit>:<path> as klusterHeads says.
func (g *klusterHeads) show(spec string) (string, error) {
	commit, path, _ := strings.Cut(spec, ":")
	missing := fmt.Errorf("fatal: path '%s' does not exist in '%s'\nexit status 128", path, commit)
	if files, ok := g.shows[commit]; ok {
		if data, ok := files[path]; ok {
			return data, nil
		}
		return "", missing
	}
	if g.root == "" {
		return "", missing
	}
	data, err := os.ReadFile(filepath.Join(g.root, filepath.FromSlash(path)))
	if err != nil {
		return "", missing
	}
	return string(data), nil
}

// history makes each commit's parent the one before it in commits, oldest
// first, and each commit change files[commit].
func (g *klusterHeads) history(files map[string][]string, commits ...string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.parent, g.files = map[string]string{}, files
	for i := 1; i < len(commits); i++ {
		g.parent[commits[i]] = commits[i-1]
	}
}

// ancestry answers merge-base --is-ancestor, diff --name-only, and cat-file
// -e from the history, ok false for any other git command or with no history
// set.
func (g *klusterHeads) ancestry(args []string) (out string, ok bool, err error) {
	switch {
	case g.parent != nil && len(args) == 3 && args[0] == "cat-file":
		return "", true, nil
	case g.parent == nil || len(args) < 4:
		return "", false, nil
	case args[0] == "merge-base" && args[1] == "--is-ancestor":
		for c := args[3]; c != ""; c = g.parent[c] {
			if c == args[2] {
				return "", true, nil
			}
		}
		return "", true, errors.New("exit status 1")
	case args[0] == "diff" && args[1] == "--name-only":
		if g.diffErr != nil {
			return "", true, g.diffErr
		}
		from, to := args[len(args)-2], args[len(args)-1]
		paths, isRebased := g.rebased[from]
		for c := to; c != "" && c != from && !isRebased; c = g.parent[c] {
			paths = append(paths, g.files[c]...)
		}
		if len(paths) == 0 {
			return "", true, nil
		}
		return strings.Join(paths, "\x00") + "\x00", true, nil
	}
	return "", false, nil
}

// setDirty makes git status in dir answer out.
func (g *klusterHeads) setDirty(dir, out string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.dirty == nil {
		g.dirty = map[string]string{}
	}
	g.dirty[dir] = out
}

func (g *klusterHeads) set(story, head string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.heads[story] = head
}

func (g *klusterHeads) Run(dir, name string, args ...string) (string, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if name == "git" && len(args) > 0 && args[0] == "status" {
		return g.dirty[dir], nil
	}
	if name == "git" && len(args) == 2 && args[0] == "show" {
		return g.show(args[1])
	}
	if out, ok, err := g.ancestry(args); name == "git" && ok {
		return out, err
	}
	if name == "git" && len(args) == 3 && args[0] == "rev-parse" && args[1] == "--abbrev-ref" && args[2] == "HEAD" {
		return "main", nil
	}
	if name == "git" && len(args) > 0 && args[0] == "rev-parse" {
		ref := args[len(args)-1]
		story := strings.TrimSuffix(strings.TrimPrefix(ref, "refs/heads/story/"), "^{commit}")
		if head, ok := g.heads[story]; ok {
			return head + "\n", nil
		}
		return "", errors.New("exit status 1")
	}
	return "", fmt.Errorf("unexpected %s %v", name, args)
}

func (g *klusterHeads) RunInput(dir, name, _ string, args ...string) (string, error) {
	return g.Run(dir, name, args...)
}

func (g *klusterHeads) LookPath(name string) (string, error) { return name, nil }

// klusterLab is a project with a kluster: block, flai serve's kluster pass
// over it with the kluster host action on, a fake kluster, and fake heads.
type klusterLab struct {
	t       *testing.T
	root    string
	repo    *workitem.Repo
	on      bool
	git     *klusterHeads
	kluster *fakeKluster
	pass    *klusterPass
	opts    Options
	mu      sync.Mutex
	journal []hostapi.Entry
	clock   time.Time // a minute later at each round, as flai serve's looks are
}

const klusterBlock = "kluster:\n  config: integration/kluster.yaml\n  deploy: [scripts/kluster-deploy.sh]\n"

func newKlusterLab(t *testing.T, block string) *klusterLab {
	t.Helper()
	root := t.TempDir()
	m := "version: 1\nname: t\nkey: t\nlayout:\n  design: design\n  docs: docs\n  wip: wip\n" + block
	if err := os.WriteFile(filepath.Join(root, "system-flow.yaml"), []byte(m), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, d := range []string{"wip/kanban/epics", "wip/kanban/stories", "wip/kanban/tasks", "wip/agents"} {
		if err := os.MkdirAll(filepath.Join(root, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	repo, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	lab := &klusterLab{t: t, root: root, repo: repo, on: true, git: &klusterHeads{root: root, heads: map[string]string{}}, kluster: &fakeKluster{}}
	lab.clock = time.Now()
	o := Options{Logger: slog.New(slog.DiscardHandler), Git: lab.git, Kluster: lab.kluster,
		Now: func() time.Time {
			lab.mu.Lock()
			defer lab.mu.Unlock()
			return lab.clock
		},
		Host: hostapi.Host{
			Enabled: func(action, r string) bool {
				lab.mu.Lock()
				defer lab.mu.Unlock()
				return lab.on && action == hostapi.ActionKluster && r == root
			},
			Record: func(e hostapi.Entry) {
				lab.mu.Lock()
				defer lab.mu.Unlock()
				lab.journal = append(lab.journal, e)
			},
		},
	}
	lab.opts = o
	lab.pass = newKlusterPass(o, Entry{Key: "t", Name: "t", Root: root}, &sync.WaitGroup{})
	return lab
}

// restart is flai serve started again: a new pass, which counts no
// acceptance from before it.
func (lab *klusterLab) restart() {
	lab.mu.Lock()
	lab.clock = lab.clock.Add(time.Hour)
	lab.mu.Unlock()
	lab.pass = newKlusterPass(lab.opts, Entry{Key: "t", Name: "t", Root: lab.root}, &sync.WaitGroup{})
}

// accept moves a story to done a second after the lab's clock, so that the
// pass's next look sees it as an acceptance since its last.
func (lab *klusterLab) accept(id string) {
	lab.t.Helper()
	lab.mu.Lock()
	at := lab.clock.Add(time.Second)
	lab.mu.Unlock()
	items, err := lab.repo.List(false)
	if err != nil {
		lab.t.Fatal(err)
	}
	for _, task := range items {
		if task.Type != workitem.Task || task.Parent != id {
			continue
		}
		for _, to := range []string{workitem.Ready, workitem.InProgress, workitem.Done} {
			if _, err := lab.repo.Transition(task, to, "alex", "the test finishes it", at); err != nil {
				lab.t.Fatal(err)
			}
		}
	}
	it, err := lab.repo.Get(id)
	if err != nil {
		lab.t.Fatal(err)
	}
	data, _ := os.ReadFile(it.Path)
	if err := os.WriteFile(it.Path, []byte(strings.Replace(string(data), "- [ ] deploys", "- [x] deploys", 1)), 0o644); err != nil {
		lab.t.Fatal(err)
	}
	if it, err = lab.repo.Get(id); err != nil {
		lab.t.Fatal(err)
	}
	if _, err := lab.repo.Transition(it, workitem.Done, "alex", "accepted", at); err != nil {
		lab.t.Fatal(err)
	}
}

func (lab *klusterLab) setOn(on bool) {
	lab.mu.Lock()
	defer lab.mu.Unlock()
	lab.on = on
}

// inReview makes a story with a worktree folder, its branch at head, and
// moves it to review.
func (lab *klusterLab) inReview(title, head string) string {
	lab.t.Helper()
	epic, err := lab.repo.Create(workitem.NewOptions{Type: workitem.Epic, Title: "Epic " + title, Owner: "alex", Now: time.Now()})
	if err != nil {
		lab.t.Fatal(err)
	}
	st, err := lab.repo.Create(workitem.NewOptions{Type: workitem.Story, Title: title, Parent: epic.ID, Owner: "alex", Now: time.Now()})
	if err != nil {
		lab.t.Fatal(err)
	}
	data, _ := os.ReadFile(st.Path)
	if err := os.WriteFile(st.Path, []byte(strings.Replace(string(data), "## Acceptance criteria\n", "## Acceptance criteria\n- [x] deploys\n", 1)), 0o644); err != nil {
		lab.t.Fatal(err)
	}
	lab.move(st.ID, workitem.Ready)
	lab.move(st.ID, workitem.InProgress)
	if _, err := lab.repo.Create(workitem.NewOptions{Type: workitem.Task, Title: "Work", Parent: st.ID, Owner: "builder", Now: time.Now()}); err != nil {
		lab.t.Fatal(err)
	}
	lab.move(st.ID, workitem.Review)
	if err := os.MkdirAll(lab.repo.WorktreePath(st.ID), 0o755); err != nil {
		lab.t.Fatal(err)
	}
	lab.git.set(st.ID, head)
	return st.ID
}

func (lab *klusterLab) move(id, to string) {
	lab.t.Helper()
	it, err := lab.repo.Get(id)
	if err != nil {
		lab.t.Fatal(err)
	}
	if _, err := lab.repo.Transition(it, to, "alex", "the test moves it", time.Now()); err != nil {
		lab.t.Fatal(err)
	}
}

// round looks once and runs what the look queued, in this goroutine.
func (lab *klusterLab) round() {
	lab.t.Helper()
	lab.mu.Lock()
	lab.clock = lab.clock.Add(klusterEvery)
	lab.mu.Unlock()
	ctx := context.Background()
	lab.pass.look(ctx)
	lab.pass.drain(ctx)
}

// threadsOn are the deploy failure threads flai serve opened on story, open
// or not.
func (lab *klusterLab) threadsOn(story string) []*threads.Thread {
	return lab.titled(story, klusterFailureTitle(story))
}

// titled are the threads titled title that flai serve opened on on, open or
// not.
func (lab *klusterLab) titled(on, title string) []*threads.Thread {
	lab.t.Helper()
	all, err := threads.For(lab.repo, on)
	if err != nil {
		lab.t.Fatal(err)
	}
	var out []*threads.Thread
	for _, th := range all {
		if th.Opener() == forgeAuthor && th.Title == workitem.CleanTitle(title) {
			out = append(out, th)
		}
	}
	return out
}

// klusterActLast fails the test unless the newest entry of th, read back
// from its file, carries want, each with its method, params, label, and
// follow (ADR-0402 § 2).
func klusterActLast(t *testing.T, th *threads.Thread, want ...actions.Action) {
	t.Helper()
	entries := th.Entries()
	if len(entries) == 0 {
		t.Fatalf("thread %s has no entry", th.ID)
	}
	klusterActSame(t, "the newest entry of "+th.ID, entries[len(entries)-1].Actions, want)
}

// klusterActSame fails the test unless got is want, naming what carried it
// and each action's method and params.
func klusterActSame(t *testing.T, what string, got, want []actions.Action) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%s carries %d actions %+v, want %d %+v", what, len(got), got, len(want), want)
	}
	for i := range want {
		g, w := got[i], want[i]
		if g.Method != w.Method || !reflect.DeepEqual(g.Params, w.Params) {
			t.Errorf("%s: action %d is %s %v, want %s %v", what, i, g.Method, g.Params, w.Method, w.Params)
		}
		if !reflect.DeepEqual(g, w) {
			t.Errorf("%s: action %d = %+v, want %+v", what, i, g, w)
		}
	}
}

func (lab *klusterLab) entries() []hostapi.Entry {
	lab.mu.Lock()
	defer lab.mu.Unlock()
	return append([]hostapi.Entry(nil), lab.journal...)
}

func (lab *klusterLab) status(id string) string {
	lab.t.Helper()
	it, err := lab.repo.Get(id)
	if err != nil {
		lab.t.Fatal(err)
	}
	return it.Status
}

const (
	klHeadA = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	klHeadB = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	klHeadC = "cccccccccccccccccccccccccccccccccccccccc"
)

func TestAStoryEnteringReviewIsDeployedOnceAndAgainAtANewHead(t *testing.T) {
	lab := newKlusterLab(t, klusterBlock)
	story := lab.inReview("Deployed", klHeadA)

	lab.round()
	want := []string{"deploy " + story + " " + klHeadA}
	if got := lab.kluster.deploys(); strings.Join(got, ";") != strings.Join(want, ";") {
		t.Fatalf("deploys after entering review = %v, want %v", got, want)
	}
	journal := lab.entries()
	if len(journal) != 2 || journal[0].Outcome != "started" || journal[1].Outcome != "done" {
		t.Fatalf("journal = %+v, want a started entry and a done entry", journal)
	}
	for _, e := range journal {
		if e.Action != hostapi.ActionKluster || e.Method != klusterMethod || !strings.Contains(e.Detail, story) || !strings.Contains(e.Detail, "s-") {
			t.Errorf("journal entry %+v does not name the kluster action, its method, the story, and its namespace", e)
		}
	}

	lab.round()
	if got := lab.kluster.deploys(); len(got) != 1 {
		t.Fatalf("a second look at the same head deployed again: %v", got)
	}

	lab.git.set(story, klHeadB)
	lab.round()
	want = append(want, "deploy "+story+" "+klHeadB)
	if got := lab.kluster.deploys(); strings.Join(got, ";") != strings.Join(want, ";") {
		t.Fatalf("deploys after a new head = %v, want %v", got, want)
	}
}

func TestAStoryDeployedFromAShellAtItsHeadIsNotDeployedAgain(t *testing.T) {
	lab := newKlusterLab(t, klusterBlock)
	story := lab.inReview("Shell", klHeadA)
	ns, _ := kluster.StoryNamespace(story)
	record := filepath.Join(kluster.Dir(lab.root), "deployments", ns+".json")
	if err := os.MkdirAll(filepath.Dir(record), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(record, []byte(`{"story":"`+story+`","namespace":"`+ns+`","commit":"`+klHeadA+`","outcome":"passed"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	lab.round()
	if got := lab.kluster.all(); len(got) != 0 {
		t.Fatalf("a story whose record is at its head was deployed again: %v", got)
	}
}

// ADR-0292 §3: a story in review whose record passed at a commit followed
// only by wip and design commits, its checks too while they are on, is not
// deployed again; a code commit after it is deployed, and so is a head whose
// diff git cannot take, as not at the head.
func TestAStoryWhoseRecordPassedBeforeOnlyWipAndDesignCommitsIsNotDeployedAgain(t *testing.T) {
	const deployed, closeOut, code = klHeadA, klHeadB, klHeadC
	files := map[string][]string{
		closeOut: {"wip/agents/S-0001-x.md", "design/issues/I-0001-x.md"},
		code:     {"flai/main.go"},
	}
	for _, checks := range []bool{false, true} {
		t.Run(fmt.Sprintf("checks %v", checks), func(t *testing.T) {
			lab := newKlusterLab(t, klusterBlock)
			if checks {
				cfg, _ := nsCheck(t, 0)
				lab.withChecks(cfg)
			}
			lab.git.history(files, deployed, closeOut, code)
			story := lab.inReview("Closed out", closeOut)
			writeFakeRecord(lab.root, kluster.Record{Story: story, Commit: deployed, Outcome: kluster.OutcomePassed, ChecksCommit: deployed, ChecksOutcome: kluster.OutcomePassed})

			lab.round()
			if got := lab.kluster.deploys(); len(got) != 0 {
				t.Fatalf("a story whose record passed before only wip and design commits was deployed again: %v", got)
			}

			lab.git.set(story, code)
			lab.round()
			want := "deploy " + story + " " + code
			if got := lab.kluster.deploys(); strings.Join(got, ";") != want {
				t.Fatalf("deploys after a code commit = %v, want %s", got, want)
			}
		})
	}

	lab := newKlusterLab(t, klusterBlock)
	lab.git.history(files, deployed, closeOut)
	lab.git.diffErr = errors.New("exit status 128")
	story := lab.inReview("Unreadable", closeOut)
	writeFakeRecord(lab.root, kluster.Record{Story: story, Commit: deployed, Outcome: kluster.OutcomePassed})
	lab.round()
	if got, want := strings.Join(lab.kluster.deploys(), ";"), "deploy "+story+" "+closeOut; got != want {
		t.Fatalf("a head whose diff git cannot take: deploys %q, want %q", got, want)
	}
}

// I-0528, ADR-0423: a story in review, deployed and checked by flai serve,
// whose branch is then rebased over a commit of main that changed only wip/
// is neither deployed nor checked again; one rebased over main's code is
// deployed again. Before S-1101 every rebase deployed it again, its commit
// being out of the head's history.
func TestAStoryRebasedOverOnlyWipIsNotDeployedAgain(t *testing.T) {
	const deployed, rebased = klHeadA, klHeadB
	for _, c := range []struct {
		name    string
		changed []string
		again   bool
	}{
		{name: "over wip", changed: []string{"wip/kanban/board.md"}},
		{name: "over code", changed: []string{"wip/kanban/board.md", "flai/main.go"}, again: true},
	} {
		t.Run(c.name, func(t *testing.T) {
			lab := newKlusterLab(t, klusterBlock)
			cfg, out := nsCheck(t, 0)
			lab.withChecks(cfg)
			lab.git.history(nil, deployed)
			story := lab.inReview("Rebased", deployed)
			lab.round()
			reviewChecked(t, lab, story, deployed, out)
			if err := os.Remove(out); err != nil {
				t.Fatal(err)
			}

			lab.git.rebased = map[string][]string{deployed: c.changed}
			lab.git.set(story, rebased)
			lab.round()
			lab.round()
			want := "deploy " + story + " " + deployed
			if c.again {
				want += ";deploy " + story + " " + rebased
			}
			if got := strings.Join(lab.kluster.deploys(), ";"); got != want {
				t.Errorf("deploys = %q, want %q", got, want)
			}
			if _, err := os.Stat(out); (err == nil) != c.again {
				t.Errorf("the checks ran again: %v, want %v", err == nil, c.again)
			}
		})
	}
}

// ADR-0423, ADR-0335 §2: a checks run alone that a killed flai serve left said
// to be running at the head runs again at the next serve's first look, and
// once it ended is not run again there.
func TestAChecksRunAKilledServeLeftRunningRunsAgain(t *testing.T) {
	lab := newKlusterLab(t, klusterBlock)
	cfg, out := nsCheck(t, 0)
	lab.withChecks(cfg)
	story := lab.inReview("Killed", klHeadA)
	writeFakeRecord(lab.root, kluster.Record{Story: story, Commit: klHeadA, Outcome: kluster.OutcomePassed})
	lab.pass.tried(lab.repo, klusterTried{Story: story, Head: klHeadA, State: workitem.Review, Outcome: kluster.OutcomeRunning})

	lab.round()
	if got := lab.kluster.deploys(); len(got) != 0 {
		t.Errorf("the story was deployed again: %v", got)
	}
	reviewChecked(t, lab, story, klHeadA, out)
	ns, _ := kluster.StoryNamespace(story)
	if tried, ok := readKlusterTried(lab.root, ns); !ok || tried.Head != klHeadA || tried.Outcome != kluster.OutcomePassed {
		t.Errorf("what the pass tried: %+v; want the run ended at the head", tried)
	}
}

func TestAProjectsDeploysRunOneAtATimeInReviewOrder(t *testing.T) {
	lab := newKlusterLab(t, klusterBlock)
	first := lab.inReview("First", klHeadA)
	second := lab.inReview("Second", klHeadB)
	lab.kluster.gate = make(chan struct{})
	lab.kluster.started = make(chan string, 2)

	ctx, cancel := context.WithCancel(context.Background())
	var wg sync.WaitGroup
	lab.pass.wg = &wg
	lab.pass.start(ctx)
	defer func() {
		cancel()
		wg.Wait()
	}()

	if got := <-lab.kluster.started; got != first {
		t.Fatalf("first deploy was %s, want %s", got, first)
	}
	// a look while the first runs queues nothing twice
	lab.pass.look(ctx)
	lab.kluster.gate <- struct{}{}
	if got := <-lab.kluster.started; got != second {
		t.Fatalf("second deploy was %s, want %s", got, second)
	}
	lab.kluster.gate <- struct{}{}
	lab.kluster.mu.Lock()
	most := lab.kluster.most
	lab.kluster.mu.Unlock()
	if most != 1 {
		t.Fatalf("%d deploys ran at once, want one at a time", most)
	}
	cancel()
	wg.Wait()
	if got := lab.kluster.deploys(); len(got) != 2 {
		t.Fatalf("deploys = %v, want one for each story", got)
	}
}

// ADR-0254 §5a: a failed deploy opens one thread, sends the story back to
// in-progress as flai with a reason naming the job, the step, and the
// commit, and keeps the send back for the agent's start; a look while it is
// in progress tries nothing again. A failure at its next head in review adds
// to the one thread and sends it back again, and a pass resolves it.
func TestAFailedDeployOpensOneThreadSendsTheStoryBackAndAPassResolvesIt(t *testing.T) {
	lab := newKlusterLab(t, klusterBlock)
	story := lab.inReview("Broken", klHeadA)
	ns, _ := kluster.StoryNamespace(story)
	log := filepath.Join(kluster.LogDir(lab.root, ns), "deploy.log")
	lab.kluster.fail = func(_, head string) error {
		if head == klHeadC {
			return nil
		}
		return &kluster.StepError{Namespace: ns, Step: kluster.StepDeploy, ExitCode: 3, Log: log, Err: errors.New("exit status 3")}
	}

	lab.round()
	ths := lab.threadsOn(story)
	if len(ths) != 1 || !ths[0].Open() {
		t.Fatalf("threads after a failed deploy = %d, want 1 open", len(ths))
	}
	for _, want := range []string{"deploy step", "exit code 3", log, klHeadA, ns, "sent " + story + " back to in-progress", "keeps its namespace",
		// I-0357: the agent may deploy before review, and the review deploys
		// again only what has not passed at the head
		"its agent may ask flai serve to deploy it at its committed head, with the MCP tool kluster_deploy or flai kluster deploy " + story + " --job",
		"flai serve deploys it again in place only when its deploy, and its checks while the checks host action is on, have not passed at its head",
		"resolves this thread once a deploy passes at the agent's asking",
		// ADR-0410 §2: the move back to review resolves it, at any head
		"the move of " + story + " back to review resolves it, at a new head or the same one"} {
		if !strings.Contains(ths[0].Body, want) {
			t.Errorf("the failure thread does not name %q:\n%s", want, ths[0].Body)
		}
	}
	// S-1033: the thread carries the operator's Deploy, named beside the
	// agent's command, and says where each sees the record
	klusterActLast(t, ths[0], actions.Deploy(story))
	if got := ths[0].Entries()[0].Actions[0]; got.Method != "kluster.deploy" || got.Params["story"] != story {
		t.Errorf("the failure thread's action is %s %v, want kluster.deploy for %s", got.Method, got.Params, story)
	}
	for _, want := range []string{"the operator's **Deploy " + story + "** does the same", "Its agent sees the namespace's record with flai kluster deployments, and the operator on Ops › Deployments"} {
		if !strings.Contains(ths[0].Body, want) {
			t.Errorf("the failure thread does not say %q:\n%s", want, ths[0].Body)
		}
	}
	lab.sentBackBy(story, ths[0].ID, "flai serve's kluster deploy of "+story+" failed at the deploy step, at commit "+short(klHeadA))
	if journal := lab.entries(); journal[len(journal)-1].Outcome != "done" || !strings.Contains(journal[len(journal)-1].Detail, "sent "+story+" back to in-progress on "+ths[0].ID) {
		t.Errorf("the journal's last entry is %+v, want the send back", journal[len(journal)-1])
	}

	n := len(lab.kluster.all())
	lab.round()
	if got := lab.kluster.since(n); len(got) != 0 {
		t.Fatalf("a look at the sent back story ran %v, want nothing: no deploy, and no teardown", got)
	}
	if ths := lab.threadsOn(story); len(ths) != 1 || len(ths[0].Entries()) != 1 {
		t.Fatalf("a second look at the failed head changed the threads: %d", len(ths))
	}

	lab.git.set(story, klHeadB)
	lab.move(story, workitem.Review)
	lab.round()
	ths = lab.threadsOn(story)
	if len(ths) != 1 || len(ths[0].Entries()) != 2 || !ths[0].Open() {
		t.Fatalf("a failure at a new head should add an entry to the one open thread; threads %d", len(ths))
	}
	klusterActLast(t, ths[0], actions.Deploy(story))
	lab.sentBackBy(story, ths[0].ID, "flai serve's kluster deploy of "+story+" failed at the deploy step, at commit "+short(klHeadB))

	lab.git.set(story, klHeadC)
	lab.move(story, workitem.Review)
	lab.round()
	ths = lab.threadsOn(story)
	if len(ths) != 1 || ths[0].Open() {
		t.Fatalf("a passing deploy should resolve the failure thread; threads %d", len(ths))
	}
	if got := lab.status(story); got != workitem.Review {
		t.Fatalf("the story is %s after its deploy passed, want it left in review", got)
	}
	if tr, _ := readKlusterTried(lab.root, ns); tr.SentBack != nil {
		t.Errorf("the passing deploy kept the old send back: %+v", tr.SentBack)
	}
}

// S-1067, ADR-0410 §2: the story's move back to review resolves the failed
// deploy's thread at any head; flai serve's next look neither fails on that
// thread nor writes on it: a deploy that fails again in review, at the same
// head, opens a new thread beside it, and one that passes, at a new head,
// leaves the thread the move resolved as it was and opens none.
func TestTheKlusterPassLeavesAThreadTheMoveResolvedAsItIs(t *testing.T) {
	lab := newKlusterLab(t, klusterBlock)
	story := lab.inReview("Broken", klHeadA)
	ns, _ := kluster.StoryNamespace(story)
	fails := 2
	lab.kluster.fail = func(_, _ string) error {
		if fails == 0 {
			return nil
		}
		fails--
		return &kluster.StepError{Namespace: ns, Step: kluster.StepDeploy, ExitCode: 3, Err: errors.New("exit status 3")}
	}
	resolveAtTheMove := func(th *threads.Thread) *threads.Thread {
		t.Helper()
		if _, err := threads.Resolve(lab.repo, th.ID, "agent-"+story, "resolved at "+story+"'s move to review", time.Now()); err != nil {
			t.Fatal(err)
		}
		got, err := threads.Get(lab.repo, th.ID)
		if err != nil {
			t.Fatal(err)
		}
		lab.move(story, workitem.Review)
		return got
	}
	lab.round()
	ths := lab.threadsOn(story)
	if len(ths) != 1 || !ths[0].Open() || lab.status(story) != workitem.InProgress {
		t.Fatalf("threads after a failed deploy = %d, the story %s; want one open, in progress", len(ths), lab.status(story))
	}
	first := resolveAtTheMove(ths[0])
	lab.round()
	ths = lab.threadsOn(story)
	if len(ths) != 2 || ths[0].Open() || ths[0].Body != first.Body || !ths[1].Open() || lab.status(story) != workitem.InProgress {
		t.Fatalf("a deploy failing again at the same head: %d threads, the first %s, the story %s; want the first as the move left it and a new one open", len(ths), ths[0].Status, lab.status(story))
	}
	lab.git.set(story, klHeadB)
	second := resolveAtTheMove(ths[1])
	lab.round()
	ths = lab.threadsOn(story)
	if len(ths) != 2 || ths[0].Body != first.Body || ths[1].Body != second.Body || lab.status(story) != workitem.Review {
		t.Fatalf("a deploy passing at a new head: %d threads, the story %s; want both as the move left them, in review", len(ths), lab.status(story))
	}
}

// S-1043 criterion 3 (row B71): a deploy of a story whose worktree is gone
// fails, its words keeping flai stream open for the agent, and carries the
// operator's Open the narrative: on the failure thread, before Deploy, for a
// deploy the looks queued, and in the job's state for one its agent asked
// for.
func TestKlusterDeployOfAStoryWithNoWorktreeCarriesOpenTheNarrative(t *testing.T) {
	lab := newKlusterLab(t, klusterBlock)
	story := lab.inReview("Gone", klHeadA)
	if err := os.RemoveAll(lab.repo.WorktreePath(story)); err != nil {
		t.Fatal(err)
	}
	lab.round()
	ths := lab.threadsOn(story)
	if len(ths) != 1 || !ths[0].Open() {
		t.Fatalf("threads after a deploy with no worktree = %d, want 1 open", len(ths))
	}
	if !strings.Contains(ths[0].Body, "has no worktree") || !strings.Contains(ths[0].Body, "flai stream open "+story) {
		t.Errorf("the failure thread loses the agent's command:\n%s", ths[0].Body)
	}
	klusterActLast(t, ths[0], actions.OpenNarrative(story), actions.Deploy(story))
	if got := lab.kluster.deploys(); len(got) != 0 {
		t.Errorf("a story with no worktree was deployed: %v", got)
	}

	lab = newKlusterLab(t, klusterBlock)
	story = lab.inProgress("Asked gone", klHeadA)
	a := lab.ask(story, kluster.KindDeploy, klAgent)
	if a.Refused() || !a.Started {
		t.Fatalf("answer = %+v, want a deploy queued", a)
	}
	if err := os.RemoveAll(lab.repo.WorktreePath(story)); err != nil {
		t.Fatal(err)
	}
	lab.drain()
	j := lab.asked(story)
	if j.ID != a.Job || j.Outcome != kluster.OutcomeFailed || !strings.Contains(j.Error, "flai stream open "+story) {
		t.Fatalf("the job's state = %+v, want it failed naming flai stream open", j)
	}
	klusterActSame(t, "the asked deploy's state", j.Actions, []actions.Action{actions.OpenNarrative(story)})
	if ths := lab.threadsOn(story); len(ths) != 0 {
		t.Errorf("an asked deploy with no worktree opened %d threads", len(ths))
	}
}

// sentBackBy fails the test unless story stands in progress, moved there by
// flai as its newest move, and what the pass tried for its namespace keeps
// the send back on thread for reason.
func (lab *klusterLab) sentBackBy(story, thread, reason string) {
	lab.t.Helper()
	it, err := lab.repo.Get(story)
	if err != nil {
		lab.t.Fatal(err)
	}
	if last := it.Transitions[len(it.Transitions)-1]; it.Status != workitem.InProgress || last.By != sendBackBy {
		lab.t.Fatalf("%s is %s, last moved by %s; want it sent back to in-progress by %s", story, it.Status, last.By, sendBackBy)
	}
	ns, _ := kluster.StoryNamespace(story)
	tr, ok := readKlusterTried(lab.root, ns)
	if !ok || tr.SentBack == nil || tr.SentBack.Thread != thread || tr.SentBack.Reason != reason || !klusterKept(it, tr) {
		lab.t.Fatalf("the send back kept for %s is %+v, want one on %s for %q that keeps the story", ns, tr.SentBack, thread, reason)
	}
}

// ADR-0254 §5a: a story sent back after a failed deploy keeps its
// namespace while it stands in progress, however many looks pass, and is torn
// down once it is cancelled, its failure thread resolved.
func TestASentBackStoryKeepsItsNamespaceUntilItIsCancelled(t *testing.T) {
	lab := newKlusterLab(t, klusterBlock)
	story := lab.inReview("Kept", klHeadA)
	ns, _ := kluster.StoryNamespace(story)
	lab.kluster.fail = func(string, string) error {
		return &kluster.StepError{Namespace: ns, Step: kluster.StepDeploy, ExitCode: 1, Err: errors.New("exit status 1")}
	}
	lab.round()
	if got := lab.status(story); got != workitem.InProgress {
		t.Fatalf("the story is %s after a failed deploy, want it sent back to in-progress", got)
	}
	n := len(lab.kluster.all())
	lab.round()
	lab.round()
	if got := lab.kluster.since(n); len(got) != 0 {
		t.Fatalf("looks at a sent back story ran %v, want its namespace kept", got)
	}
	if _, ok, _ := kluster.ReadRecord(lab.root, ns); !ok {
		t.Fatalf("the sent back story's namespace %s has no record", ns)
	}

	lab.move(story, workitem.Cancelled)
	lab.round()
	if got := lab.kluster.since(n); strings.Join(got, ";") != "teardown "+story {
		t.Fatalf("calls once the sent back story was cancelled = %v, want one teardown", got)
	}
	if _, ok := readKlusterTried(lab.root, ns); ok {
		t.Errorf("what flai serve tried for %s is kept after its teardown passed", ns)
	}
	if ths := lab.threadsOn(story); len(ths) != 1 || ths[0].Open() {
		t.Errorf("the cancelled story's deploy failure thread should be resolved by its teardown")
	}
}

// ADR-0254 §5a: a sent back story that returns to review is deployed again
// in place, at the same head or a new one, with no teardown between, and a
// pass resolves the thread. Once it has passed, a move back to in-progress
// by its agent keeps its namespace too (ADR-0292 §3), and a move to ready
// tears it down.
func TestASentBackStorysReturnToReviewDeploysAgainInPlace(t *testing.T) {
	for _, c := range []struct{ name, head string }{{"same head", klHeadA}, {"new head", klHeadB}} {
		t.Run(c.name, func(t *testing.T) {
			lab := newKlusterLab(t, klusterBlock)
			story := lab.inReview("Returns", klHeadA)
			ns, _ := kluster.StoryNamespace(story)
			failing := true
			lab.kluster.fail = func(string, string) error {
				if failing {
					return &kluster.StepError{Namespace: ns, Step: kluster.StepBuild, ExitCode: 2, Err: errors.New("exit status 2")}
				}
				return nil
			}
			lab.round()
			if got := lab.status(story); got != workitem.InProgress {
				t.Fatalf("the story is %s after a failed deploy, want it sent back", got)
			}
			failing = false
			n := len(lab.kluster.all())
			lab.git.set(story, c.head)
			lab.move(story, workitem.Review)
			lab.round()
			if got := lab.kluster.since(n); strings.Join(got, ";") != "absent;deploy "+story+" "+c.head {
				t.Fatalf("calls once the story was back in review = %v, want one deploy at %s and no teardown", got, short(c.head))
			}
			if ths := lab.threadsOn(story); len(ths) != 1 || ths[0].Open() {
				t.Fatalf("the deploy that passed should resolve the failure thread")
			}
			if got := lab.status(story); got != workitem.Review {
				t.Fatalf("the story is %s after its deploy passed, want it in review", got)
			}
			n = len(lab.kluster.all())
			lab.round()
			if got := lab.kluster.since(n); len(got) != 0 {
				t.Fatalf("a look after the deploy in place ran %v", got)
			}

			lab.move(story, workitem.InProgress)
			lab.round()
			if got := lab.kluster.since(n); len(got) != 0 {
				t.Fatalf("calls once its agent moved it back to in-progress = %v, want its namespace kept", got)
			}
			lab.move(story, workitem.Ready)
			lab.round()
			if got := lab.kluster.since(n); strings.Join(got, ";") != "teardown "+story {
				t.Fatalf("calls once it moved to ready = %v, want one teardown", got)
			}
		})
	}
}

func TestNoKlusterCommandRunsWithTheActionOffOrNoBlock(t *testing.T) {
	off := newKlusterLab(t, klusterBlock)
	off.inReview("Off", klHeadA)
	off.setOn(false)
	off.round()
	if got := off.kluster.all(); len(got) != 0 {
		t.Fatalf("the action off ran %v", got)
	}

	none := newKlusterLab(t, "")
	none.inReview("None", klHeadA)
	none.round()
	if got := none.kluster.all(); len(got) != 0 {
		t.Fatalf("a project with no kluster: block ran %v", got)
	}

	late := newKlusterLab(t, klusterBlock)
	late.inReview("Late", klHeadA)
	late.pass.look(context.Background())
	late.setOn(false)
	late.pass.drain(context.Background())
	if got := late.kluster.all(); len(got) != 0 {
		t.Fatalf("a job queued before the action was turned off ran %v", got)
	}
}

// klusterNoDeploy is the block enabling the action writes (S-0586): a config
// and no deploy.
const klusterNoDeploy = "kluster:\n  config: kluster.yaml\n"

// setBlock rewrites the manifest's kluster: block, as a save from the
// dashboard does between two looks.
func (lab *klusterLab) setBlock(block string) {
	lab.t.Helper()
	m := "version: 1\nname: t\nkey: t\nlayout:\n  design: design\n  docs: docs\n  wip: wip\n" + block
	if err := os.WriteFile(filepath.Join(lab.root, "system-flow.yaml"), []byte(m), 0o644); err != nil {
		lab.t.Fatal(err)
	}
}

func TestABlockWithNoDeployDeploysNothingUntilOneIsSet(t *testing.T) {
	lab := newKlusterLab(t, klusterNoDeploy)
	lab.kluster.absent = true
	accepted := lab.inReview("Accepted", klHeadA)
	review := lab.inReview("Review", klHeadB)
	lab.accept(accepted)
	lab.round()
	if got := lab.kluster.all(); len(got) != 0 {
		t.Fatalf("a block with no deploy ran %v, want no job, no bring-up, no promotion", got)
	}
	for _, story := range []string{accepted, review} {
		if ths := lab.threadsOn(story); len(ths) != 0 {
			t.Fatalf("a block with no deploy opened %d threads on %s", len(ths), story)
		}
	}
	if ths := lab.titled(manifest.File, promoteFailureTitle()); len(ths) != 0 {
		t.Fatalf("a block with no deploy opened %d promotion threads", len(ths))
	}
	ns, _ := kluster.StoryNamespace(review)
	if _, ok := readKlusterTried(lab.root, ns); ok {
		t.Fatalf("a block with no deploy recorded a try for %s, which would keep it from deploying once deploy is set", ns)
	}

	lab.setBlock("kluster:\n  config: kluster.yaml\n  deploy: [\"\"]\n")
	lab.round()
	if got := lab.kluster.all(); len(got) != 0 {
		t.Fatalf("a deploy whose program is empty ran %v", got)
	}

	lab.setBlock("kluster:\n  config: kluster.yaml\n  deploy: [scripts/kluster-deploy.sh]\n")
	lab.round()
	want := "absent;up;deploy " + review + " " + klHeadB
	if got := strings.Join(lab.kluster.all(), ";"); got != want {
		t.Fatalf("calls once deploy is set = %s, want %s: the story in review deployed, and the acceptance before it not promoted", got, want)
	}
}

func TestAJobQueuedBeforeDeployWasRemovedDoesNotRun(t *testing.T) {
	lab := newKlusterLab(t, klusterBlock)
	lab.inReview("Removed", klHeadA)
	lab.pass.look(context.Background())
	lab.setBlock(klusterNoDeploy)
	lab.pass.drain(context.Background())
	if got := lab.kluster.all(); len(got) != 0 {
		t.Fatalf("a deploy queued before deploy was removed ran %v", got)
	}
}

func TestADeployedStoryThatLeftReviewIsTornDownWithNoDeploySet(t *testing.T) {
	lab := newKlusterLab(t, klusterBlock)
	story := lab.inReview("Leaves", klHeadA)
	lab.round()
	lab.setBlock(klusterNoDeploy)
	n := len(lab.kluster.all())
	lab.move(story, workitem.InProgress)
	lab.move(story, workitem.Ready)
	lab.round()
	if got := lab.kluster.since(n); strings.Join(got, ";") != "teardown "+story {
		t.Fatalf("calls after %s left review for ready with no deploy set = %v, want one teardown", story, got)
	}
}

func TestABusyClusterOpensNoThreadAndTheNextLookTriesAgain(t *testing.T) {
	lab := newKlusterLab(t, klusterBlock)
	story := lab.inReview("Busy", klHeadA)
	busy := true
	lab.kluster.fail = func(string, string) error {
		if busy {
			busy = false
			return fmt.Errorf("%w: a deploy of the namespace s-0001, started by process 1", kluster.ErrBusy)
		}
		return nil
	}
	lab.round()
	if ths := lab.threadsOn(story); len(ths) != 0 {
		t.Fatalf("a busy cluster opened %d threads", len(ths))
	}
	lab.round()
	if got := lab.kluster.deploys(); len(got) != 2 {
		t.Fatalf("deploys = %v, want the busy one tried again at the next look", got)
	}
}

func TestAnAbsentClusterIsBroughtUpBeforeTheDeploy(t *testing.T) {
	lab := newKlusterLab(t, klusterBlock)
	story := lab.inReview("Up", klHeadA)
	lab.kluster.absent = true
	lab.round()
	want := "absent;up;deploy " + story + " " + klHeadA
	if got := strings.Join(lab.kluster.all(), ";"); got != want {
		t.Fatalf("calls = %s, want %s", got, want)
	}
	if data, err := os.ReadFile(klusterUpLog(lab.root)); err != nil || !strings.Contains(string(data), "kluster up") {
		t.Fatalf("the bring-up's output is not in %s: %q, %v", klusterUpLog(lab.root), data, err)
	}

	failing := newKlusterLab(t, klusterBlock)
	other := failing.inReview("Down", klHeadA)
	failing.kluster.absent = true
	failing.kluster.upErr = errors.New("kluster up of the cluster c failed: exit status 1")
	failing.round()
	if got := failing.kluster.deploys(); len(got) != 0 {
		t.Fatalf("a failed bring-up still deployed: %v", got)
	}
	ths := failing.threadsOn(other)
	if len(ths) != 1 || !strings.Contains(ths[0].Body, "up step") || !strings.Contains(ths[0].Body, klusterUpLog(failing.root)) {
		t.Fatalf("a failed bring-up should open one thread naming the up step and its log; got %d", len(ths))
	}
}

// ADR-0292 §3: a story that leaves review keeps its namespace while it is in
// progress, whoever moved it there, and is torn down once, when it moves on
// to ready or is cancelled.
func TestAStoryThatLeavesReviewIsTornDownOnce(t *testing.T) {
	for _, to := range []string{workitem.Ready, workitem.Cancelled} {
		t.Run(to, func(t *testing.T) {
			lab := newKlusterLab(t, klusterBlock)
			story := lab.inReview("Leaves", klHeadA)
			lab.round()
			n := len(lab.kluster.all())
			lab.move(story, workitem.InProgress)
			lab.round()
			if got := lab.kluster.since(n); len(got) != 0 {
				t.Fatalf("calls after %s left review for in-progress = %v, want its namespace kept", story, got)
			}
			lab.move(story, to)
			lab.round()
			if got := lab.kluster.since(n); strings.Join(got, ";") != "teardown "+story {
				t.Fatalf("calls after %s left review for %s = %v, want one teardown", story, to, got)
			}
			ns, _ := kluster.StoryNamespace(story)
			if _, ok := readKlusterTried(lab.root, ns); ok {
				t.Errorf("what flai serve tried for %s is kept after its teardown passed", ns)
			}
			journal := lab.entries()
			if last := journal[len(journal)-1]; last.Outcome != "done" || !strings.Contains(last.Detail, "tore down") {
				t.Errorf("the journal's last entry is %+v, want the teardown done", last)
			}
			n = len(lab.kluster.all())
			lab.round()
			if got := lab.kluster.since(n); len(got) != 0 {
				t.Fatalf("a second look after the teardown ran %v", got)
			}
		})
	}
}

func TestAStoryNeverDeployedIsNotTornDown(t *testing.T) {
	lab := newKlusterLab(t, klusterBlock)
	never := lab.inReview("Never", klHeadA)
	lab.setOn(false)
	lab.round()
	lab.move(never, workitem.InProgress)
	lab.setOn(true)

	refused := lab.inReview("Refused", klHeadB)
	lab.kluster.fail = func(story, _ string) error {
		if story == refused {
			return errors.New("the cluster has no kubeconfig")
		}
		return nil
	}
	lab.round()
	ns, _ := kluster.StoryNamespace(refused)
	if _, ok := readKlusterTried(lab.root, ns); !ok {
		t.Fatalf("a refused deploy left no record of what flai serve tried")
	}
	if got := lab.status(refused); got != workitem.InProgress {
		t.Fatalf("the refused story is %s, want it sent back to in-progress", got)
	}
	n := len(lab.kluster.all())
	lab.round()
	if got := lab.kluster.since(n); len(got) != 0 {
		t.Fatalf("stories with no deployment were torn down: %v", got)
	}
	if tr, ok := readKlusterTried(lab.root, ns); !ok || tr.SentBack == nil {
		t.Errorf("what flai serve tried for %s is not kept while its send back holds it: %+v", ns, tr)
	}
	lab.move(refused, workitem.Cancelled)
	lab.round()
	if got := lab.kluster.since(n); len(got) != 0 {
		t.Fatalf("a cancelled story with no deployment was torn down: %v", got)
	}
	if _, ok := readKlusterTried(lab.root, ns); ok {
		t.Errorf("what flai serve tried for %s is kept though it was cancelled with nothing deployed", ns)
	}
}

func TestAnAcceptedStoryIsTornDownThenMainPromoted(t *testing.T) {
	lab := newKlusterLab(t, klusterBlock)
	story := lab.inReview("Accepted", klHeadA)
	lab.round()
	n := len(lab.kluster.all())
	lab.accept(story)
	lab.round()
	want := "teardown " + story + ";promote main"
	if got := strings.Join(lab.kluster.since(n), ";"); got != want {
		t.Fatalf("calls after the acceptance = %s, want %s", got, want)
	}
	journal := lab.entries()
	if last := journal[len(journal)-1]; last.Outcome != "done" || !strings.Contains(last.Detail, "promoted main") {
		t.Errorf("the journal's last entry is %+v, want the promotion done", last)
	}
	n = len(lab.kluster.all())
	lab.round()
	if got := lab.kluster.since(n); len(got) != 0 {
		t.Fatalf("a second look after the promotion ran %v", got)
	}
}

func TestTwoAcceptancesAtOneLookPromoteOnce(t *testing.T) {
	lab := newKlusterLab(t, klusterBlock)
	first := lab.inReview("First", klHeadA)
	second := lab.inReview("Second", klHeadB)
	lab.round()
	n := len(lab.kluster.all())
	lab.accept(first)
	lab.accept(second)
	lab.round()
	want := "teardown " + first + ";teardown " + second + ";promote main"
	if got := strings.Join(lab.kluster.since(n), ";"); got != want {
		t.Fatalf("calls after two acceptances = %s, want %s", got, want)
	}
}

func TestAnAcceptanceBeforeThePassStartedPromotesNothing(t *testing.T) {
	lab := newKlusterLab(t, klusterBlock)
	story := lab.inReview("Earlier", klHeadA)
	lab.round()
	lab.accept(story)
	lab.restart()
	n := len(lab.kluster.all())
	lab.round()
	if got := strings.Join(lab.kluster.since(n), ";"); got != "teardown "+story {
		t.Fatalf("calls after a restart = %s, want only the teardown of the story that left review", got)
	}
}

func TestAFailedTeardownOpensOneThreadAndIsNotTriedAgainUntilTheStoryMoves(t *testing.T) {
	lab := newKlusterLab(t, klusterBlock)
	story := lab.inReview("Stuck", klHeadA)
	lab.round()
	ns, _ := kluster.StoryNamespace(story)
	log := kluster.LogPath(lab.root, ns, kluster.StepTeardown)
	lab.kluster.teardownErr = &kluster.StepError{Namespace: ns, Step: kluster.StepTeardown, ExitCode: 2, Log: log, Err: errors.New("exit status 2")}
	lab.move(story, workitem.InProgress)
	lab.move(story, workitem.Ready)
	lab.round()
	ths := lab.titled(story, teardownFailureTitle(story))
	if len(ths) != 1 {
		t.Fatalf("threads after a failed teardown = %d, want 1", len(ths))
	}
	for _, want := range []string{"teardown step", "exit code 2", log, klHeadA, ns, "**Tear down " + story + "'s namespace** tears it down now"} {
		if !strings.Contains(ths[0].Body, want) {
			t.Errorf("the teardown failure thread does not name %q:\n%s", want, ths[0].Body)
		}
	}
	// S-1033: the operator reads it, so it carries Tear down and names no
	// command to type
	klusterActLast(t, ths[0], actions.TearDown(story))
	if strings.Contains(ths[0].Body, "flai kluster teardown") {
		t.Errorf("the teardown failure thread names a command for the operator:\n%s", ths[0].Body)
	}
	if got := lab.status(story); got != workitem.Ready {
		t.Fatalf("the story is %s after a failed teardown, want it left ready", got)
	}
	n := len(lab.kluster.all())
	lab.round()
	if got := lab.kluster.since(n); len(got) != 0 {
		t.Fatalf("a failed teardown was tried again at the next look: %v", got)
	}

	lab.kluster.teardownErr = nil
	lab.move(story, workitem.Cancelled)
	lab.round()
	if got := lab.kluster.since(n); strings.Join(got, ";") != "teardown "+story {
		t.Fatalf("calls once the story moved again = %v, want the teardown tried again", got)
	}
	if ths := lab.titled(story, teardownFailureTitle(story)); len(ths) != 1 || ths[0].Open() {
		t.Fatalf("a passing teardown should resolve the one failure thread")
	}
}

// S-0929: a teardown that fails once its story is cancelled opens its thread
// on the manifest, since none opens on a finished story; a second failure
// adds to it, and a passing teardown resolves it.
func TestACancelledStorysFailedTeardownOpensOneThreadOnTheManifest(t *testing.T) {
	lab := newKlusterLab(t, klusterBlock)
	story := lab.inReview("Stuck", klHeadA)
	lab.round()
	ns, _ := kluster.StoryNamespace(story)
	lab.kluster.teardownErr = &kluster.StepError{Namespace: ns, Step: kluster.StepTeardown, ExitCode: 2, Log: kluster.LogPath(lab.root, ns, kluster.StepTeardown), Err: errors.New("exit status 2")}
	lab.move(story, workitem.InProgress)
	lab.move(story, workitem.Cancelled)
	lab.round()
	if ths := lab.titled(story, teardownFailureTitle(story)); len(ths) != 0 {
		t.Fatalf("a failed teardown opened %d threads on a cancelled story, want none", len(ths))
	}
	ths := lab.titled(manifest.File, teardownFailureTitle(story))
	if len(ths) != 1 || !strings.Contains(ths[0].Body, "because "+story+" is cancelled") {
		t.Fatalf("threads on %s after a failed teardown of a cancelled story: %+v", manifest.File, ths)
	}

	lab.move(story, workitem.Backlog)
	lab.round()
	ths = lab.titled(manifest.File, teardownFailureTitle(story))
	if len(ths) != 1 || len(ths[0].Entries()) != 2 {
		t.Fatalf("a second failure should add to the one thread: %+v", ths)
	}
	klusterActLast(t, ths[0], actions.TearDown(story))
	if ths := lab.titled(story, teardownFailureTitle(story)); len(ths) != 0 {
		t.Fatalf("a second failure opened another thread on %s", story)
	}

	lab.kluster.teardownErr = nil
	lab.move(story, workitem.Ready)
	lab.round()
	if ths := lab.titled(manifest.File, teardownFailureTitle(story)); len(ths) != 1 || ths[0].Open() {
		t.Fatalf("a passing teardown should resolve the one failure thread: %+v", ths)
	}
}

func TestAFailedPromotionOpensOneThreadOnTheManifestAndAPassResolvesIt(t *testing.T) {
	lab := newKlusterLab(t, klusterBlock)
	first := lab.inReview("First", klHeadA)
	second := lab.inReview("Second", klHeadB)
	lab.round()
	log := kluster.LogPath(lab.root, "t", kluster.StepDeploy)
	lab.kluster.promoteErr = &kluster.StepError{Namespace: "t", Step: kluster.StepDeploy, ExitCode: 4, Log: log, Err: errors.New("exit status 4")}
	lab.accept(first)
	lab.round()
	ths := lab.titled(manifest.File, promoteFailureTitle())
	if len(ths) != 1 {
		t.Fatalf("threads on %s after a failed promotion = %d, want 1", manifest.File, len(ths))
	}
	for _, want := range []string{"deploy step", "exit code 4", log, klHeadC, "`t`", "**Promote main** promotes main's head now"} {
		if !strings.Contains(ths[0].Body, want) {
			t.Errorf("the promotion failure thread does not name %q:\n%s", want, ths[0].Body)
		}
	}
	// S-1033: the operator reads it, so it carries Promote main and names no
	// command to type
	klusterActLast(t, ths[0], actions.Promote())
	if strings.Contains(ths[0].Body, "flai kluster promote") {
		t.Errorf("the promotion failure thread names a command for the operator:\n%s", ths[0].Body)
	}
	n := len(lab.kluster.all())
	lab.round()
	if got := lab.kluster.since(n); len(got) != 0 {
		t.Fatalf("a failed promotion was tried again with no new acceptance: %v", got)
	}
	if ths := lab.titled(manifest.File, promoteFailureTitle()); len(ths) != 1 || len(ths[0].Entries()) != 1 {
		t.Fatalf("a second look changed the promotion's threads")
	}

	lab.kluster.promoteErr = nil
	lab.accept(second)
	lab.round()
	if got := strings.Join(lab.kluster.since(n), ";"); got != "teardown "+second+";promote main" {
		t.Fatalf("calls after the next acceptance = %s, want its teardown and a promotion", got)
	}
	if ths := lab.titled(manifest.File, promoteFailureTitle()); len(ths) != 1 || ths[0].Open() {
		t.Fatalf("a passing promotion should resolve the one failure thread")
	}
}

func TestNoTeardownOrPromotionRunsWithTheActionOff(t *testing.T) {
	lab := newKlusterLab(t, klusterBlock)
	left := lab.inReview("Left", klHeadA)
	accepted := lab.inReview("Accepted", klHeadB)
	lab.round()
	n := len(lab.kluster.all())
	lab.setOn(false)
	lab.move(left, workitem.InProgress)
	lab.accept(accepted)
	lab.round()
	if got := lab.kluster.since(n); len(got) != 0 {
		t.Fatalf("the action off ran %v", got)
	}
	lab.setOn(true)
	lab.round()
	for _, c := range lab.kluster.since(n) {
		if strings.HasPrefix(c, "promote") {
			t.Fatalf("an acceptance while the action was off promoted main: %v", lab.kluster.since(n))
		}
	}
}

// withConfig writes the kluster config file the lab's block names, so that
// the cluster can be named, as KlusterEnv needs.
func (lab *klusterLab) withConfig() {
	lab.t.Helper()
	path := filepath.Join(lab.root, "integration", "kluster.yaml")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		lab.t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("name: t-int\nprovider: k3d\n"), 0o644); err != nil {
		lab.t.Fatal(err)
	}
}

// envOf is KlusterEnv for story in the lab, failing the test on an error.
func (lab *klusterLab) envOf(story string) (string, []string) {
	lab.t.Helper()
	ns, env, err := KlusterEnv(lab.repo, story, lab.git, lab.opts.Host.Enabled)
	if err != nil {
		lab.t.Fatal(err)
	}
	return ns, env
}

func TestAStoryDeployedAtItsHeadGetsItsNamespacesVariablesForItsChecks(t *testing.T) {
	lab := newKlusterLab(t, klusterBlock)
	lab.withConfig()
	story := lab.inReview("Checked", klHeadA)
	if _, env := lab.envOf(story); env != nil {
		t.Fatalf("a story not deployed yet got %v", env)
	}

	lab.round()
	ns, env := lab.envOf(story)
	want := map[string]string{
		"FLAI_STORY":             story,
		"FLAI_KLUSTER_NAMESPACE": ns,
		"FLAI_KLUSTER_NAME":      "t-int",
		"FLAI_KLUSTER_COMMIT":    klHeadA,
		"FLAI_KLUSTER_CONTEXT":   "k3d-t-int",
		"KUBECONFIG":             kluster.KubeconfigPath(lab.root),
	}
	if ns != strings.ToLower(story) {
		t.Errorf("namespace = %q, want %q", ns, strings.ToLower(story))
	}
	for name, value := range want {
		if got := envValue(env, name); got != value {
			t.Errorf("%s = %q, want %q (env %v)", name, got, value, env)
		}
	}

	lab.git.set(story, klHeadB) // a new head, not deployed yet
	if _, env := lab.envOf(story); env != nil {
		t.Errorf("a story at a head its namespace was not deployed at got %v", env)
	}
	lab.git.set(story, klHeadA)
	lab.setOn(false)
	if _, env := lab.envOf(story); env != nil {
		t.Errorf("with the kluster action off a story got %v", env)
	}
}

func TestAStoryWhoseDeployFailedGetsNoNamespaceForItsChecks(t *testing.T) {
	lab := newKlusterLab(t, klusterBlock)
	lab.withConfig()
	lab.kluster.fail = func(string, string) error {
		return &kluster.StepError{Step: "deploy", ExitCode: 2, Err: errors.New("exit status 2")}
	}
	story := lab.inReview("Broken", klHeadA)
	lab.round()
	if _, env := lab.envOf(story); env != nil {
		t.Errorf("a story whose deploy failed got %v", env)
	}
}

// clusterCheck is a check that writes the cluster and the context it sees to
// a file, and passes.
func clusterCheck(t *testing.T) (ChecksConfig, string) {
	out := filepath.Join(t.TempDir(), "cluster.txt")
	return ChecksConfig{
		Enabled:  true,
		Commands: []manifest.NamedCommand{{Name: "cluster", Command: []string{"sh", "-c", `printf '%s %s' "$FLAI_KLUSTER_NAME" "$FLAI_KLUSTER_CONTEXT" > ` + out}}},
		Timeout:  time.Minute,
	}, out
}

// I-0451, ADR-0353, S-0901: a story whose branch's kluster: block names a
// config file naming another cluster than main's, as its deploy ran with
// since S-0890, has its checks run against that cluster: the namespace's
// variables are those of the block at the commit it was deployed at. Before
// S-0901 they were main's, and the check saw t-int.
func TestAStorysChecksRunGetsTheClusterOfTheBlockItsNamespaceWasDeployedWith(t *testing.T) {
	lab := newKlusterLab(t, klusterBlock)
	cfg, out := clusterCheck(t)
	lab.withChecks(cfg) // main's config names t-int
	story := lab.inReview("Next cluster", klHeadA)
	lab.git.holds(klHeadA, map[string]string{
		"system-flow.yaml":      strings.Replace(labManifest(""), "integration/kluster.yaml", "integration/next.yaml", 1),
		"integration/next.yaml": "name: t-next\nprovider: k3d\n",
	})

	lab.round()
	if got := lab.kluster.deploys(); len(got) != 1 {
		t.Fatalf("deploys = %v, want one", got)
	}
	if data, _ := os.ReadFile(out); string(data) != "t-next k3d-t-next" {
		t.Fatalf("the checks saw the cluster %q, want the branch's t-next and its context", data)
	}
	if run, ok := lab.checks().State(story); !ok || run.Outcome != kluster.OutcomePassed {
		t.Errorf("checks state = %+v, %v; want a passed run", run, ok)
	}
	if _, env := lab.envOf(story); envValue(env, "FLAI_KLUSTER_NAME") != "t-next" || envValue(env, "FLAI_KLUSTER_CONTEXT") != "k3d-t-next" {
		t.Errorf("KlusterEnv gives %v, want the branch's cluster t-next", env)
	}
}

// ADR-0353 §3, S-0901: a namespace whose kluster: block, or the config file
// it names, cannot be read at the commit its record names has its checks run
// refused, naming the commit and the fault, rather than run against main's
// cluster: the review's job fails at the checks step and sends the story
// back with a thread that names the commit, and KlusterEnv, for flai checks
// run and flai kluster env and exec, is an error that names it.
func TestAStorysChecksAreRefusedNamingTheCommitWhenItsBlockCannotBeRead(t *testing.T) {
	for _, c := range []struct {
		name  string
		files map[string]string
		fault string
	}{
		{name: "no manifest", files: map[string]string{}, fault: "read system-flow.yaml at " + short(klHeadA)},
		{name: "no config file", files: map[string]string{"system-flow.yaml": labManifest("")}, fault: "read integration/kluster.yaml at " + short(klHeadA)},
		{name: "no block", files: map[string]string{"system-flow.yaml": "version: 1\nname: t\n"}, fault: "system-flow.yaml at " + short(klHeadA) + " has no kluster: block"},
	} {
		t.Run(c.name, func(t *testing.T) {
			lab := newKlusterLab(t, klusterBlock)
			cfg, out := clusterCheck(t)
			lab.withChecks(cfg)
			story := lab.inReview("Unread block", klHeadA)
			lab.git.holds(klHeadA, c.files)

			lab.round()
			if got := lab.kluster.deploys(); len(got) != 1 {
				t.Fatalf("deploys = %v, want one", got)
			}
			if data, err := os.ReadFile(out); err == nil {
				t.Fatalf("the checks ran, against %q", data)
			}
			if run, ok := lab.checks().State(story); ok {
				t.Errorf("a checks run started: %+v", run)
			}
			ths := lab.threadsOn(story)
			if len(ths) != 1 {
				t.Fatalf("threads on %s = %d, want one", story, len(ths))
			}
			for _, want := range []string{"at the checks step", "cannot be read at " + short(klHeadA), c.fault} {
				if !strings.Contains(ths[0].Body, want) {
					t.Errorf("the thread does not say %q:\n%s", want, ths[0].Body)
				}
			}
			if got := lab.status(story); got != workitem.InProgress {
				t.Errorf("the story is %s, want it sent back to in-progress", got)
			}
			_, env, err := KlusterEnv(lab.repo, story, lab.git, lab.opts.Host.Enabled)
			if err == nil || env != nil || !strings.Contains(err.Error(), "cannot be read at "+short(klHeadA)) || !strings.Contains(err.Error(), c.fault) {
				t.Errorf("KlusterEnv = %v, %v; want an error naming the commit and %q", env, err, c.fault)
			}
		})
	}
}

func TestAChecksRunAgainstANamespaceKeepsItsOutcomeAndCommitInTheRecord(t *testing.T) {
	lab := newKlusterLab(t, klusterBlock)
	failing, _ := nsCheck(t, 1)
	lab.withChecks(failing)
	story := lab.inReview("Checked", klHeadA)
	ns := strings.ToLower(story)

	lab.round()
	r, ok, err := kluster.ReadRecord(lab.root, ns)
	if err != nil || !ok {
		t.Fatal(ok, err)
	}
	if r.Commit != klHeadA || r.Outcome != kluster.OutcomePassed || r.ChecksCommit != klHeadA || r.ChecksOutcome != kluster.OutcomeFailed || r.ChecksAskedBy != forgeAuthor {
		t.Fatalf("a failed checks run at the deployed head is kept in the record, asked for by flai serve: %+v", r)
	}
	if got := lab.titled(story, checksFailureTitle(story)); len(got) != 1 {
		t.Errorf("the failed run opens one thread, got %d", len(got))
	}
	if ok, reason, err := kluster.AcceptGate(lab.git, lab.root, lab.repo.Manifest, story, klHeadA, true); ok || err != nil || !strings.Contains(reason, "ended failed") {
		t.Errorf("the gate after the failed run: %v %q %v", ok, reason, err)
	}

	passing, _ := nsCheck(t, 0)
	lab.withChecks(passing)
	lab.git.set(story, klHeadB)
	lab.move(story, workitem.Review) // the failed run sent it back (ADR-0254 §5a)
	lab.round()
	if r, _, _ = kluster.ReadRecord(lab.root, ns); r.Commit != klHeadB || r.ChecksCommit != klHeadB || r.ChecksOutcome != kluster.OutcomePassed {
		t.Fatalf("the passed run at the new head is kept in the record: %+v", r)
	}
	if ok, reason, err := kluster.AcceptGate(lab.git, lab.root, lab.repo.Manifest, story, klHeadB, true); !ok || err != nil {
		t.Errorf("the gate after the passed run: %v %q %v", ok, reason, err)
	}
}

// ADR-0254 §5a, §8: a checks run against the namespace that fails sends the
// story back as a failed deploy does, and keeps its namespace; back in review
// at the same head, whose deploy passed, its checks run again alone against
// the namespace as deployed (ADR-0292 §3, I-0362), and a passing run
// resolves the checks' thread.
func TestFailingChecksAgainstTheNamespaceSendTheStoryBack(t *testing.T) {
	lab := newKlusterLab(t, klusterBlock)
	failing, _ := nsCheck(t, 3)
	lab.withChecks(failing)
	story := lab.inReview("Failing", klHeadA)

	lab.round()
	ths := lab.titled(story, checksFailureTitle(story))
	if len(ths) != 1 || !ths[0].Open() {
		t.Fatalf("checks failure threads = %d, want one open", len(ths))
	}
	for _, want := range []string{"ended failed", "golden", klHeadA, "sent " + story + " back to in-progress",
		// I-0357: the agent may deploy, and so check, before review
		"its agent may ask flai serve to deploy it at its committed head, with the MCP tool kluster_deploy or flai kluster deploy " + story + " --job, which runs the checks once the deploy passes",
		"resolves this thread once a checks run against it passes at the agent's asking",
		"the move of " + story + " back to review resolves it, at a new head or the same one"} {
		if !strings.Contains(ths[0].Body, want) {
			t.Errorf("the thread does not name %q:\n%s", want, ths[0].Body)
		}
	}
	// S-1033: the thread carries Run the checks and Deploy, and names them
	klusterActLast(t, ths[0], actions.RunChecks(story), actions.Deploy(story))
	for _, want := range []string{"The operator's **Run the checks** runs them again", "the operator's **Deploy " + story + "** does the same",
		"Its agent sees the run with flai checks status " + story + ", and the operator in the Checks section of " + story + "'s review page"} {
		if !strings.Contains(ths[0].Body, want) {
			t.Errorf("the thread does not say %q:\n%s", want, ths[0].Body)
		}
	}
	lab.sentBackBy(story, ths[0].ID, "flai serve's checks of "+story+" against its kluster namespace ended failed, at the check golden, at commit "+short(klHeadA))

	n := len(lab.kluster.all())
	lab.round()
	if got := lab.kluster.since(n); len(got) != 0 {
		t.Fatalf("a look at the story the checks sent back ran %v, want its namespace kept", got)
	}

	passing, out := nsCheck(t, 0)
	lab.withChecks(passing)
	lab.move(story, workitem.Review)
	lab.round()
	if got := lab.kluster.since(n); len(got) != 0 {
		t.Fatalf("calls once the story was back in review at the same head = %v, want none: the checks run alone", got)
	}
	reviewChecked(t, lab, story, klHeadA, out)
	if ths := lab.titled(story, checksFailureTitle(story)); len(ths) != 1 || ths[0].Open() {
		t.Fatalf("the passing checks run should resolve the checks failure thread")
	}
	if got := lab.status(story); got != workitem.Review {
		t.Errorf("the story is %s after its checks passed, want it in review", got)
	}
}

// S-0663: a deploy request refused for kluster.agent_namespaces is kept
// under the project's .flai-cache/kluster, the newest first and only the
// newest kluster.RefusalsKept, and kluster.List lists it with the stories in
// progress that hold a namespace against the limit.
func TestARefusalForTheLimitIsKeptAndListed(t *testing.T) {
	lab := newKlusterLab(t, klusterBlock)
	one := lab.inProgress("One", klHeadA)
	two := lab.inProgress("Two", klHeadB)
	three := lab.inProgress("Three", klHeadC)
	lab.ask(one, kluster.KindDeploy, "agent-"+one)
	lab.ask(two, kluster.KindDeploy, "agent-"+two)
	lab.drain()

	for i := range kluster.RefusalsKept + 1 {
		lab.tick()
		a, queued := lab.pass.refuseOverLimit(kluster.Request{Story: three, Kind: kluster.KindDeploy, By: "agent-" + three}, 2, "%s refused, time %d", three, i)
		if !a.Refused() || queued || a.Reason != fmt.Sprintf("%s refused, time %d", three, i) || a.Story != three || a.Kind != kluster.KindDeploy {
			t.Fatalf("the refusal's answer = %+v, %v", a, queued)
		}
	}
	column := func(story string) string {
		it, err := lab.repo.Get(story)
		if err != nil {
			return ""
		}
		return it.Status
	}
	l, err := kluster.List(lab.root, kluster.ListOptions{Limit: 2, Column: column})
	if err != nil {
		t.Fatal(err)
	}
	if l.Live != 2 || l.Limit != 2 || strings.Join(l.Holding, ",") != one+","+two {
		t.Errorf("the count against the limit = %d of %d, %q, want 2 of 2, %s and %s", l.Live, l.Limit, l.Holding, one, two)
	}
	if len(l.Refusals) != kluster.RefusalsKept {
		t.Fatalf("refusals kept = %d, want the newest %d", len(l.Refusals), kluster.RefusalsKept)
	}
	newest := l.Refusals[0]
	if newest.Story != three || newest.By != "agent-"+three || newest.Limit != 2 || !newest.At.Equal(lab.opts.Now().UTC()) || newest.Reason != fmt.Sprintf("%s refused, time %d", three, kluster.RefusalsKept) {
		t.Errorf("the newest refusal = %+v", newest)
	}
	if oldest := l.Refusals[len(l.Refusals)-1]; oldest.Reason != fmt.Sprintf("%s refused, time 1", three) {
		t.Errorf("the oldest kept = %+v, want the first dropped", oldest)
	}
}

// klRenamedLab is a kluster lab whose repository and pass run renamedFlow
// (S-0743): doing and testing of the active kind, awaiting of the waiting
// kind, the acceptance leaving from awaiting and the send back going to
// doing.
func klRenamedLab(t *testing.T) *klusterLab {
	t.Helper()
	lab := newKlusterLab(t, klusterBlock)
	w := renamedWorkflow(t)
	lab.repo.Workflow = w
	lab.opts.Workflow = w
	lab.pass = newKlusterPass(lab.opts, Entry{Key: "t", Name: "t", Root: lab.root}, &sync.WaitGroup{})
	return lab
}

// klStory makes a story with a worktree folder and its branch at head, and
// moves it from backlog through each of states in turn. It has no epic,
// whose walk after its story's moves follows the baseline's states.
func (lab *klusterLab) klStory(title, head string, states ...string) string {
	lab.t.Helper()
	st, err := lab.repo.Create(workitem.NewOptions{Type: workitem.Story, Title: title, Owner: "alex", Now: time.Now()})
	if err != nil {
		lab.t.Fatal(err)
	}
	data, _ := os.ReadFile(st.Path)
	if err := os.WriteFile(st.Path, []byte(strings.Replace(string(data), "## Acceptance criteria\n", "## Acceptance criteria\n- [x] deploys\n", 1)), 0o644); err != nil {
		lab.t.Fatal(err)
	}
	for _, to := range states {
		lab.move(st.ID, to)
	}
	if err := os.MkdirAll(lab.repo.WorktreePath(st.ID), 0o755); err != nil {
		lab.t.Fatal(err)
	}
	lab.git.set(st.ID, head)
	return st.ID
}

// klMoveAt moves a story to to a second after the lab's clock, so that the
// pass's next look sees the move as news.
func (lab *klusterLab) klMoveAt(id, to string) {
	lab.t.Helper()
	lab.mu.Lock()
	at := lab.clock.Add(time.Second)
	lab.mu.Unlock()
	it, err := lab.repo.Get(id)
	if err != nil {
		lab.t.Fatal(err)
	}
	if _, err := lab.repo.Transition(it, to, "alex", "the test moves it", at); err != nil {
		lab.t.Fatal(err)
	}
}

// S-0743: under a workflow with in-progress and review renamed and a state
// of the active kind between them, the review pass deploys the story in the
// state the acceptance leaves from, awaiting, and not the one in testing,
// which is in progress and keeps no namespace it has not asked for.
func TestKlusterDeploysTheStoryInTheStateTheAcceptanceLeavesFrom(t *testing.T) {
	lab := klRenamedLab(t)
	inTesting := lab.klStory("Testing", klHeadA, "ready", "doing", "testing")
	awaiting := lab.klStory("Awaiting", klHeadB, "ready", "doing", "testing", "awaiting")
	lab.round()
	if got := lab.kluster.deploys(); strings.Join(got, ";") != "deploy "+awaiting+" "+klHeadB {
		t.Fatalf("deploys = %v, want only %s's, which awaits its acceptance, and not %s's in testing", got, awaiting, inTesting)
	}
	n := len(lab.kluster.all())
	lab.round()
	if got := lab.kluster.since(n); len(got) != 0 {
		t.Errorf("a second look ran %v, want nothing: the awaiting story was tried at its head", got)
	}
	if sk, ok := klusterOf(Options{Workflow: lab.opts.Workflow}).(SystemKluster); !ok || sk.Workflow != lab.opts.Workflow {
		t.Errorf("the system kluster does not deploy by the options' workflow: %+v", sk)
	}
}

// S-0743: a failed deploy sends the story back along the workflow's
// transition with the send-back effect, awaiting to doing, with today's
// reason and thread; it keeps its namespace through testing, an active
// state, and is deployed again in place once it awaits its acceptance again.
func TestKlusterSendsAFailedDeployBackAlongTheSendBackTransition(t *testing.T) {
	lab := klRenamedLab(t)
	story := lab.klStory("Broken", klHeadA, "ready", "doing", "testing", "awaiting")
	ns, _ := kluster.StoryNamespace(story)
	lab.kluster.fail = func(_, head string) error {
		if head == klHeadB {
			return nil
		}
		return &kluster.StepError{Namespace: ns, Step: kluster.StepDeploy, ExitCode: 3, Err: errors.New("exit status 3")}
	}
	lab.round()
	it, err := lab.repo.Get(story)
	if err != nil {
		t.Fatal(err)
	}
	reason := "flai serve's kluster deploy of " + story + " failed at the deploy step, at commit " + short(klHeadA)
	last := it.Transitions[len(it.Transitions)-1]
	if it.Status != "doing" || last.By != sendBackBy {
		t.Fatalf("%s is %s, last moved by %s; want it sent back to doing by %s", story, it.Status, last.By, sendBackBy)
	}
	ths := lab.threadsOn(story)
	if len(ths) != 1 || !ths[0].Open() || !strings.Contains(ths[0].Body, "sent "+story+" back to doing") {
		t.Fatalf("the failure thread should say the story was sent back to doing: %d threads", len(ths))
	}
	tr, ok := readKlusterTried(lab.root, ns)
	if !ok || tr.SentBack == nil || tr.SentBack.Thread != ths[0].ID || tr.SentBack.Reason != reason || tr.SentBack.To != "doing" || !klusterKept(it, tr) {
		t.Fatalf("the send back kept is %+v, want one to doing on %s for %q that keeps the story", tr.SentBack, ths[0].ID, reason)
	}
	if journal := lab.entries(); !strings.Contains(journal[len(journal)-1].Detail, "sent "+story+" back to doing on "+ths[0].ID+": "+reason) {
		t.Errorf("the journal's last entry is %+v, want the send back to doing", journal[len(journal)-1])
	}

	n := len(lab.kluster.all())
	lab.move(story, "testing")
	lab.round()
	if got := lab.kluster.since(n); len(got) != 0 {
		t.Fatalf("a look at the sent back story in testing ran %v, want its namespace kept", got)
	}
	if it, _ = lab.repo.Get(story); klusterKept(it, tr) {
		t.Error("a story its agent moved on from where the send back put it is still kept by it")
	}
	lab.git.set(story, klHeadB)
	lab.move(story, "awaiting")
	lab.round()
	if got := strings.Join(lab.kluster.since(n), ";"); got != "absent;deploy "+story+" "+klHeadB {
		t.Fatalf("calls once the story awaits its acceptance again = %v, want one deploy in place", got)
	}
	if got := lab.status(story); got != "awaiting" {
		t.Errorf("the story is %s after its deploy passed, want it left awaiting", got)
	}
}

// S-0743: a story whose state has no transition with the send-back effect
// out of it is not sent back after a failed deploy: the thread says the
// workflow names nowhere to send it, and the story stays where it is.
func TestKlusterSendsNothingBackWhenTheWorkflowHasNoSendBack(t *testing.T) {
	lab := newKlusterLab(t, klusterBlock)
	text := strings.Replace(renamedFlow, "  - {from: awaiting, to: doing, effects: [send-back]}\n", "  - {from: awaiting, to: doing}\n", 1)
	w, p := workflow.Parse("design/workflows/board.md", text)
	if p != nil {
		t.Fatalf("the test's workflow does not parse: %s", p)
	}
	lab.repo.Workflow, lab.opts.Workflow = &w, &w
	lab.pass = newKlusterPass(lab.opts, Entry{Key: "t", Name: "t", Root: lab.root}, &sync.WaitGroup{})
	story := lab.klStory("Stuck", klHeadA, "ready", "doing", "testing", "awaiting")
	lab.kluster.fail = func(string, string) error {
		return &kluster.StepError{Step: kluster.StepDeploy, ExitCode: 3, Err: errors.New("exit status 3")}
	}
	lab.round()
	if got := lab.status(story); got != "awaiting" {
		t.Fatalf("the story is %s, want it left awaiting with no send back to take", got)
	}
	ths := lab.threadsOn(story)
	if len(ths) != 1 || !strings.Contains(ths[0].Body, "no transition with the send-back effect out of awaiting") {
		t.Fatalf("the failure thread should say the workflow has no send back: %d threads", len(ths))
	}
	// S-1033: a deploy failure not sent back carries Deploy too, and says
	// what it does
	klusterActLast(t, ths[0], actions.Deploy(story))
	if want := "The operator's **Deploy " + story + "** deploys it at its committed head before then."; !strings.Contains(ths[0].Body, want) {
		t.Errorf("the failure thread does not say %q:\n%s", want, ths[0].Body)
	}
}

// S-0743: the transitions with the acceptance and the cancellation effects
// tear a story's namespace down, an acceptance promotes main, and a story
// moved back to a state of the active kind keeps its namespace until then.
func TestKlusterTearsDownOnTheAcceptanceAndTheCancellation(t *testing.T) {
	lab := klRenamedLab(t)
	accepted := lab.klStory("Accepted", klHeadA, "ready", "doing", "testing", "awaiting")
	cancelled := lab.klStory("Cancelled", klHeadB, "ready", "doing", "testing", "awaiting")
	lab.round()
	if got := len(lab.kluster.deploys()); got != 2 {
		t.Fatalf("deploys = %v, want both awaiting stories'", lab.kluster.deploys())
	}
	n := len(lab.kluster.all())
	lab.klMoveAt(accepted, "done")
	lab.round()
	if got := strings.Join(lab.kluster.since(n), ";"); got != "teardown "+accepted+";promote main" {
		t.Fatalf("calls once %s was accepted = %q, want its teardown and main promoted", accepted, got)
	}
	n = len(lab.kluster.all())
	lab.move(cancelled, "doing") // from awaiting only a parent's cancellation cancels it
	lab.round()
	if got := lab.kluster.since(n); len(got) != 0 {
		t.Fatalf("calls once %s was back in doing = %v, want its namespace kept", cancelled, got)
	}
	lab.klMoveAt(cancelled, "cancelled")
	lab.round()
	if got := strings.Join(lab.kluster.since(n), ";"); got != "teardown "+cancelled {
		t.Fatalf("calls once %s was cancelled = %q, want its teardown alone", cancelled, got)
	}
}

// S-0743: a deploy a story's agent asks for runs while the story is in
// either state of the active kind, doing or testing, and both hold a
// namespace against kluster.agent_namespaces; a deploy a look queued for a
// story that left the state the acceptance leaves from is refused.
func TestKlusterAnAskedDeployRunsInEveryActiveStateAndCountsAgainstTheLimit(t *testing.T) {
	lab := klRenamedLab(t)
	doing := lab.klStory("Doing", klHeadA, "ready", "doing")
	inTesting := lab.klStory("Testing", klHeadB, "ready", "doing", "testing")
	awaiting := lab.klStory("Awaiting", klHeadC, "ready", "doing", "testing", "awaiting")
	repo, err := openRepo(lab.opts, lab.root)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ story, head string }{{doing, klHeadA}, {inTesting, klHeadB}} {
		end := lab.pass.runIn(context.Background(), repo, klusterJob{kind: klusterDeploy, story: c.story, head: c.head, by: "agent-" + c.story})
		if end.outcome != kluster.OutcomePassed {
			t.Errorf("the asked deploy of %s ended %s: %s", c.story, end.outcome, end.fail.err)
		}
	}
	if got := strings.Join(lab.kluster.deploys(), ";"); got != "deploy "+doing+" "+klHeadA+";deploy "+inTesting+" "+klHeadB {
		t.Fatalf("deploys = %q, want the asked deploys of %s and %s", got, doing, inTesting)
	}
	end := lab.pass.runIn(context.Background(), repo, klusterJob{kind: klusterDeploy, story: inTesting, head: klHeadB})
	if end.outcome != kluster.OutcomeRefused {
		t.Errorf("a deploy a look queued for %s in testing ended %s, want refused", inTesting, end.outcome)
	}
	lab.round() // deploys the awaiting story, which does not count against the limit
	column := func(story string) string {
		it, err := lab.repo.Get(story)
		if err != nil {
			return ""
		}
		return it.Status
	}
	l, err := kluster.List(lab.root, kluster.ListOptions{Limit: 2, Column: column, Workflow: lab.opts.Workflow})
	if err != nil {
		t.Fatal(err)
	}
	if l.Live != 2 || strings.Join(l.Holding, ",") != doing+","+inTesting || len(l.Deployments) != 3 {
		t.Errorf("held = %d, %q of %d deployments, want %s and %s, and not %s, which awaits its acceptance", l.Live, l.Holding, len(l.Deployments), doing, inTesting, awaiting)
	}
}

// integrationFlow is a board whose review runs nothing, whose integration
// state runs the cluster's deploy and checks and sends a story back to
// review, and whose staging, which the acceptance leaves from, runs every
// suite and no cluster step (ADR-0312 §4).
const integrationFlow = `---
title: Board
updated: 2026-11-18
status: active
states:
  - {name: backlog, kind: queue, initial: true, order: true}
  - {name: ready, kind: queue, order: true, limit: true}
  - {name: in-progress, kind: active, limit: true}
  - {name: review, kind: waiting, limit: true}
  - {name: integration, kind: waiting, runs: {kluster: [deploy, checks]}}
  - {name: staging, kind: waiting, runs: {suites: all}}
  - {name: done, kind: accepted}
transitions:
  - {from: backlog, to: ready}
  - {from: ready, to: in-progress, effects: [pull]}
  - {from: in-progress, to: review}
  - {from: review, to: integration}
  - {from: integration, to: staging}
  - {from: staging, to: done, types: [epic, story], by: [acceptance], effects: [accept]}
  - {from: [in-progress, review, integration, staging], to: done, types: [task]}
  - {from: review, to: in-progress, effects: [send-back]}
  - {from: integration, to: review, effects: [send-back]}
---
`

// klIntegrationLab is a kluster lab whose repository and pass run
// integrationFlow.
func klIntegrationLab(t *testing.T) *klusterLab {
	t.Helper()
	lab := newKlusterLab(t, klusterBlock)
	w, p := workflow.Parse("design/workflows/board.md", integrationFlow)
	if p != nil {
		t.Fatalf("the test's workflow does not parse: %s", p)
	}
	lab.repo.Workflow, lab.opts.Workflow = &w, &w
	lab.pass = newKlusterPass(lab.opts, Entry{Key: "t", Name: "t", Root: lab.root}, &sync.WaitGroup{})
	return lab
}

// S-0810 criterion 4: the cluster deploys a story where a state's runs name
// the deploy, integration, and on no other state: not in review, whose runs
// name nothing, nor in staging, which the acceptance leaves from and whose
// runs name suites alone; the story keeps its namespace there. Before
// S-0810 the pass deployed on the state the acceptance leaves from.
func TestKlusterDeploysWhereAStatesRunsNameTheDeployAndOnNoOtherState(t *testing.T) {
	lab := klIntegrationLab(t)
	story := lab.klStory("Integrated", klHeadA, "ready", "in-progress", "review")
	lab.round()
	if got := lab.kluster.all(); len(got) != 0 {
		t.Fatalf("calls with the story in review, whose runs name nothing = %v, want none", got)
	}
	lab.move(story, "integration")
	lab.round()
	if got := strings.Join(lab.kluster.deploys(), ";"); got != "deploy "+story+" "+klHeadA {
		t.Fatalf("deploys once the story is in integration = %q, want one at its head", got)
	}
	ns, _ := kluster.StoryNamespace(story)
	if tr, ok := readKlusterTried(lab.root, ns); !ok || tr.State != "integration" || tr.Head != klHeadA {
		t.Errorf("what the pass tried = %+v, want %s tried in integration", tr, klHeadA)
	}
	n := len(lab.kluster.all())
	lab.round()
	if got := lab.kluster.since(n); len(got) != 0 {
		t.Fatalf("a second look at the same head ran %v", got)
	}
	lab.move(story, "staging")
	lab.git.set(story, klHeadB)
	lab.round()
	if got := lab.kluster.since(n); len(got) != 0 {
		t.Errorf("calls with the story in staging, whose runs name no cluster step, at a new head = %v, want none and its namespace kept", got)
	}
}

// S-0810 criteria 2 and 4: a failed deploy, and failing checks after a
// deploy that passed, in a state whose runs name them send the story back by
// that state's send-back transition, integration to review, once, with one
// thread, and keep the send back with its state. Before S-0810 the pass
// deployed only on the state the acceptance leaves from.
func TestKlusterSendsAFailureBackByTheStatesSendBackTransition(t *testing.T) {
	for _, c := range []struct {
		name  string
		check int // the check's exit code; -1 for no checks
		fail  bool
		title func(string) string
	}{
		{name: "deploy", check: -1, fail: true, title: klusterFailureTitle},
		{name: "checks", check: 3, title: checksFailureTitle},
	} {
		t.Run(c.name, func(t *testing.T) {
			lab := klIntegrationLab(t)
			if c.check >= 0 {
				cfg, _ := nsCheck(t, c.check)
				lab.withChecks(cfg)
			}
			story := lab.klStory("Broken", klHeadA, "ready", "in-progress", "review", "integration")
			if c.fail {
				lab.kluster.fail = func(string, string) error {
					return &kluster.StepError{Step: kluster.StepDeploy, ExitCode: 3, Err: errors.New("exit status 3")}
				}
			}
			lab.round()
			it, err := lab.repo.Get(story)
			if err != nil {
				t.Fatal(err)
			}
			sent := 0
			for _, tr := range it.Transitions {
				if tr.By == sendBackBy {
					sent++
				}
			}
			if it.Status != workitem.Review || sent != 1 {
				t.Fatalf("%s is %s, sent back %d times; want it sent back to review once", story, it.Status, sent)
			}
			ths := lab.titled(story, c.title(story))
			if len(ths) != 1 || !strings.Contains(ths[0].Body, "sent "+story+" back to review") {
				t.Fatalf("the failure threads = %d, want one saying it was sent back to review", len(ths))
			}
			ns, _ := kluster.StoryNamespace(story)
			if tr, ok := readKlusterTried(lab.root, ns); !ok || tr.SentBack == nil || tr.SentBack.To != workitem.Review || tr.SentBack.Thread != ths[0].ID {
				t.Errorf("the send back kept = %+v, want one to review on %s", tr.SentBack, ths[0].ID)
			}
			n := len(lab.kluster.all())
			lab.round()
			if got := lab.kluster.since(n); len(got) != 0 {
				t.Errorf("a look at the story sent back to review ran %v, want nothing", got)
			}
		})
	}
}

// stopCutLab is a kluster lab whose checks run one check that sleeps until
// it is ended.
func stopCutLab(t *testing.T) *klusterLab {
	t.Helper()
	lab := newKlusterLab(t, klusterBlock)
	lab.withChecks(ChecksConfig{Enabled: true, Timeout: time.Minute, Commands: []manifest.NamedCommand{{Name: "slow", Command: []string{"sleep", "30"}}}})
	return lab
}

// stopCutStart starts lab's pass on its own loops, as flai serve starts it,
// and answers flai serve's stop, which cancels the context the pass was
// started with as serve.go's does, and wait, which waits for the pass to end.
func stopCutStart(lab *klusterLab) (stop, wait func()) {
	ctx, cancel := context.WithCancel(context.Background())
	var wg sync.WaitGroup
	lab.pass.wg = &wg
	lab.pass.start(ctx)
	lab.t.Cleanup(cancel)
	return cancel, wg.Wait
}

// stopCutSaid reports whether the lab's journal has an entry of a job that
// ended because flai serve stopped while it ran.
func stopCutSaid(lab *klusterLab) bool {
	for _, e := range lab.entries() {
		if e.Outcome == "failed" && strings.Contains(e.Detail, kluster.ErrServeStopped.Error()) {
			return true
		}
	}
	return false
}

// I-0431, ADR-0335 §2: a review checks run that flai serve's own stop cuts
// ends interrupted, not cancelled: it sends nothing back and opens no thread,
// and the next serve's first look runs the checks again, alone, at the same
// head. Before S-0862 it ended cancelled and sent a healthy story back.
func TestAReviewChecksRunServesStopCutsSendsNothingBackAndRunsAgain(t *testing.T) {
	lab := stopCutLab(t)
	story := lab.inReview("Cut", klHeadB)
	stop, wait := stopCutStart(lab)
	waitForRunning(t, lab.checks(), story)
	stop()
	wait()

	if got := lab.status(story); got != workitem.Review {
		t.Fatalf("the story is %s after flai serve's stop cut its checks, want it kept in review", got)
	}
	if ths := lab.titled(story, checksFailureTitle(story)); len(ths) != 0 {
		t.Fatalf("flai serve's stop opened %d checks failure threads, want none", len(ths))
	}
	ns, _ := kluster.StoryNamespace(story)
	if r, _, _ := kluster.ReadRecord(lab.root, ns); r.Outcome != kluster.OutcomePassed || r.ChecksCommit != klHeadB || r.ChecksOutcome != kluster.OutcomeInterrupted {
		t.Errorf("the record = %+v, want the deploy passed and the checks interrupted at %s", r, short(klHeadB))
	}
	if run, ok := lab.checks().State(story); !ok || run.Outcome != kluster.OutcomeInterrupted {
		t.Errorf("the checks status = %+v, want the run interrupted", run)
	}
	if _, tried := readKlusterTried(lab.root, ns); tried {
		t.Errorf("what the pass tried keeps a head for a job the stop cut")
	}
	if !stopCutSaid(lab) {
		t.Errorf("no journal entry says flai serve stopped while the checks ran: %+v", lab.entries())
	}

	passing, out := nsCheck(t, 0)
	lab.withChecks(passing) // flai serve starts again
	lab.round()
	if got := lab.kluster.deploys(); len(got) != 1 {
		t.Fatalf("deploys = %v, want only the first: the checks run again alone", got)
	}
	reviewChecked(t, lab, story, klHeadB, out)
}

// ADR-0335 §2: a review deploy flai serve's stop cuts is recorded
// interrupted, opens no thread, sends nothing back, and keeps no head in what
// the pass tried, so the next serve's first look deploys it again at the same
// head.
func TestAReviewDeployServesStopCutsIsDeployedAgainAtTheSameHead(t *testing.T) {
	lab := newKlusterLab(t, klusterBlock)
	story := lab.inReview("Cut deploy", klHeadA)
	lab.kluster.stopCutDeploy = true
	lab.kluster.started = make(chan string, 1)
	stop, wait := stopCutStart(lab)
	<-lab.kluster.started
	stop()
	wait()

	if got := lab.status(story); got != workitem.Review {
		t.Fatalf("the story is %s after flai serve's stop cut its deploy, want it kept in review", got)
	}
	if ths := lab.threadsOn(story); len(ths) != 0 {
		t.Fatalf("flai serve's stop opened %d deploy failure threads, want none", len(ths))
	}
	ns, _ := kluster.StoryNamespace(story)
	if r, _, _ := kluster.ReadRecord(lab.root, ns); r.Outcome != kluster.OutcomeInterrupted {
		t.Errorf("the record = %+v, want the deploy interrupted", r)
	}
	if _, tried := readKlusterTried(lab.root, ns); tried {
		t.Errorf("what the pass tried keeps a head for a deploy the stop cut")
	}
	if !stopCutSaid(lab) {
		t.Errorf("no journal entry says flai serve stopped while the deploy ran: %+v", lab.entries())
	}

	lab.kluster.stopCutDeploy = false
	lab.kluster.started = nil
	lab.restart()
	lab.round()
	want := "deploy " + story + " " + klHeadA
	if got := strings.Join(lab.kluster.deploys(), ";"); got != want+";"+want {
		t.Fatalf("deploys = %q, want the cut one and one again at the same head", got)
	}
}

// ADR-0335 §2: a promotion of main flai serve's stop cuts, or one waiting in
// the queue when the stop comes, is kept owed in promote.json, and the next
// serve's first look queues it; one that passes removes it, and a later look
// promotes nothing more.
func TestAPromotionServesStopCutsOrLeavesQueuedIsOwedToTheNextServe(t *testing.T) {
	for _, c := range []struct {
		name string
		stop func(t *testing.T, lab *klusterLab)
	}{
		{name: "cut", stop: func(t *testing.T, lab *klusterLab) {
			story := lab.inReview("Accepted", klHeadA)
			lab.round()
			lab.accept(story)
			lab.mu.Lock()
			lab.clock = lab.clock.Add(klusterEvery) // the pass's first look sees the acceptance
			lab.mu.Unlock()
			lab.kluster.stopCutPromote = true
			lab.kluster.started = make(chan string, 1)
			stop, wait := stopCutStart(lab)
			<-lab.kluster.started
			stop()
			wait()
			lab.kluster.stopCutPromote, lab.kluster.started = false, nil
			if !stopCutSaid(lab) {
				t.Errorf("no journal entry says flai serve stopped while the promotion ran: %+v", lab.entries())
			}
		}},
		{name: "queued", stop: func(t *testing.T, lab *klusterLab) {
			lab.pass.enqueue(klusterJob{kind: klusterPromote})
			lab.pass.keepOwedPromotion() // as the pass's loops end
			if got := lab.kluster.all(); len(got) != 0 {
				t.Errorf("the queued promotion ran: %v", got)
			}
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			lab := newKlusterLab(t, klusterBlock)
			c.stop(t, lab)
			if _, err := os.Stat(klusterOwedPath(lab.root)); err != nil {
				t.Fatalf("no promotion kept owed: %v", err)
			}

			lab.restart() // flai serve starts again, and counts no acceptance from before
			n := len(lab.kluster.all())
			lab.round()
			if got := strings.Join(lab.kluster.since(n), ";"); got != "promote main" {
				t.Fatalf("the next serve's first look ran %q, want the owed promotion", got)
			}
			if _, err := os.Stat(klusterOwedPath(lab.root)); !errors.Is(err, os.ErrNotExist) {
				t.Errorf("the promotion that passed left what was owed: %v", err)
			}
			n = len(lab.kluster.all())
			lab.round()
			if got := lab.kluster.since(n); len(got) != 0 {
				t.Errorf("a later look ran %v, want nothing", got)
			}
		})
	}
}

// ADR-0335 §5: an operator's flai checks cancel of a review checks run, and
// a run past its timeout, still end cancelled and timed-out and send the
// story back with the checks' thread, as before.
func TestAReviewChecksRunCancelledOrTimedOutIsStillSentBack(t *testing.T) {
	for _, c := range []struct {
		name    string
		timeout time.Duration
		want    string
	}{
		{name: "an operator's cancel", timeout: time.Minute, want: "cancelled"},
		{name: "its timeout", timeout: 300 * time.Millisecond, want: "timed-out"},
	} {
		t.Run(c.name, func(t *testing.T) {
			lab := newKlusterLab(t, klusterBlock)
			lab.withChecks(ChecksConfig{Enabled: true, Timeout: c.timeout, Commands: []manifest.NamedCommand{{Name: "slow", Command: []string{"sleep", "30"}}}})
			story := lab.inReview("Ended", klHeadA)
			done := make(chan struct{})
			go func() {
				defer close(done)
				lab.round()
			}()
			if c.want == "cancelled" {
				waitForRunning(t, lab.checks(), story)
				if err := lab.checks().Cancel(story, 10*time.Second, func(d time.Duration) { time.Sleep(d) }); err != nil {
					t.Fatal(err)
				}
			}
			<-done
			ns, _ := kluster.StoryNamespace(story)
			if r, _, _ := kluster.ReadRecord(lab.root, ns); r.ChecksOutcome != c.want {
				t.Errorf("the record = %+v, want the checks %s", r, c.want)
			}
			if got := lab.status(story); got != workitem.InProgress {
				t.Errorf("the story is %s, want it sent back to in-progress", got)
			}
			if ths := lab.titled(story, checksFailureTitle(story)); len(ths) != 1 || !strings.Contains(ths[0].Body, "ended "+c.want) {
				t.Errorf("the checks failure threads = %d, want one saying the run ended %s", len(ths), c.want)
			}
		})
	}
}

// I-0446, S-0891: a checks run its agent asks for heals the cluster's kept
// kubeconfig before it runs the checks with it, so a k3d API port that moved
// fails no check, and flai serve logs the heal, the operator's only trace.
func TestAnAskedChecksRunHealsTheKubeconfigBeforeItRunsTheChecks(t *testing.T) {
	lab := newKlusterLab(t, klusterBlock)
	cfg, out := nsCheck(t, 0)
	lab.withChecks(cfg)
	story := lab.deployed("Healed")
	_ = os.Remove(out)
	var log strings.Builder
	lab.pass.o.Logger = slog.New(slog.NewTextHandler(&log, nil))
	checked := true
	lab.kluster.heal = func() (bool, error) {
		_, err := os.Stat(out)
		checked = err == nil
		return true, nil
	}

	lab.ask(story, kluster.KindChecks, klAgent)
	lab.drain()
	if n := lab.kluster.healed(); n != 1 {
		t.Fatalf("the checks run healed the kubeconfig %d times, want once", n)
	}
	if checked {
		t.Error("the checks ran before the heal")
	}
	if j := lab.asked(story); j.Outcome != kluster.OutcomePassed {
		t.Fatalf("the job's state = %+v, want the checks passed after the heal", j)
	}
	if data, _ := os.ReadFile(out); len(data) == 0 {
		t.Error("the checks did not run after the heal")
	}
	if got := log.String(); !strings.Contains(got, "kluster kubeconfig healed before a checks run") || !strings.Contains(got, "story="+story) {
		t.Errorf("flai serve's log does not name the heal for %s:\n%s", story, got)
	}
}

// S-0891: a checks run whose heal fails runs no checks and ends refused,
// naming the heal's error and flai kluster up, which writes the kubeconfig
// again.
func TestAChecksRunWhoseHealFailsRunsNoChecksAndNamesKlusterUp(t *testing.T) {
	lab := newKlusterLab(t, klusterBlock)
	cfg, out := nsCheck(t, 0)
	lab.withChecks(cfg)
	story := lab.deployed("Unhealed")
	_ = os.Remove(out)
	lab.kluster.heal = func() (bool, error) { return false, errors.New("kluster status: exit status 1") }

	lab.ask(story, kluster.KindChecks, klAgent)
	lab.drain()
	if _, err := os.Stat(out); err == nil {
		t.Error("the checks ran though the heal failed")
	}
	j := lab.asked(story)
	if j.Outcome != kluster.OutcomeRefused || !strings.Contains(j.Error, "kluster status: exit status 1") || !strings.Contains(j.Error, "flai kluster up") ||
		!strings.Contains(j.Error, "the operator's **Start the cluster**") {
		t.Fatalf("the job's state = %+v, want it refused naming the heal's error, flai kluster up, and the operator's Start the cluster", j)
	}
	klusterActSame(t, "the refused job's state", j.Actions, []actions.Action{actions.StartCluster()})
	// S-1033: the refused end carries the operator's Start the cluster
	end, ok := lab.pass.healFor(context.Background(), lab.repo, klusterJob{kind: kluster.KindChecks, story: story, head: klHeadA, by: klAgent})
	if ok {
		t.Fatal("the heal that fails answered ok")
	}
	klusterActSame(t, "the refused heal's end", end.actions, []actions.Action{actions.StartCluster()})
}

// S-1033: an asked checks run refused because its namespace is not deployed
// at the head says to deploy first, the agent's command beside the
// operator's buttons, and its end carries Deploy then Run the checks.
func TestKlusterActAChecksRunNotDeployedAtTheHeadCarriesDeployThenRunTheChecks(t *testing.T) {
	lab := newKlusterLab(t, klusterBlock)
	cfg, _ := nsCheck(t, 0)
	lab.withChecks(cfg)
	story := lab.deployed("Moved")
	lab.git.set(story, klHeadB)

	end := lab.pass.checksJob(context.Background(), lab.repo, klusterJob{kind: kluster.KindChecks, story: story, head: klHeadB, by: klAgent})
	if end.outcome != kluster.OutcomeRefused {
		t.Fatalf("the end = %+v, want it refused", end)
	}
	for _, want := range []string{"not at the story branch's head", "flai kluster deploy " + story + " --job", "kluster_deploy", "the operator's **Deploy " + story + "** and **Run the checks** do the same"} {
		if !strings.Contains(end.fail.err, want) {
			t.Errorf("the refusal does not say %q: %s", want, end.fail.err)
		}
	}
	klusterActSame(t, "the refused checks run's end", end.actions, []actions.Action{actions.Deploy(story), actions.RunChecks(story)})
	if a := end.actions[1]; a.Method != "checks.run" || a.Params["id"] != story {
		t.Errorf("the second action is %s %v, want checks.run for %s", a.Method, a.Params, story)
	}
}

// S-0891: a checks run refused because its namespace is no longer deployed at
// the head heals nothing.
func TestAChecksRunRefusedBeforeItRunsHealsNothing(t *testing.T) {
	lab := newKlusterLab(t, klusterBlock)
	cfg, out := nsCheck(t, 0)
	lab.withChecks(cfg)
	story := lab.deployed("Moved")
	_ = os.Remove(out)
	if a := lab.ask(story, kluster.KindChecks, klAgent); !a.Started {
		t.Fatalf("answer = %+v, want a checks job queued", a)
	}
	lab.git.set(story, klHeadB)

	lab.drain()
	if n := lab.kluster.healed(); n != 0 {
		t.Errorf("a refused checks run healed the kubeconfig %d times", n)
	}
	j := lab.asked(story)
	if j.Outcome != kluster.OutcomeRefused || !strings.Contains(j.Error, "not at the story branch's head") {
		t.Fatalf("the job's state = %+v, want it refused for the moved head", j)
	}
	// S-1033: the job's state keeps the operator's Deploy then Run the checks
	klusterActSame(t, "the refused job's state", j.Actions, []actions.Action{actions.Deploy(story), actions.RunChecks(story)})
}

// S-1033 (B66): an asked job refused because the kluster host action was
// turned off, or the kluster: block removed, while it waited keeps the
// operator's Turn on kluster in its state; the agent reads its end, so its
// words keep the command beside the button.
func TestKlusterRefActAJobTurnedOffWhileItWaitedCarriesTurnOnKluster(t *testing.T) {
	for _, c := range []struct {
		name string
		off  func(lab *klusterLab)
		says []string
	}{
		{"the action off", func(lab *klusterLab) { lab.setOn(false) }, []string{"turned off while the job waited", "**Turn on kluster**", "flai serve enable kluster"}},
		{"the block removed", func(lab *klusterLab) { lab.setBlock("") }, []string{"was removed while the job waited", "**Turn on kluster**", "flai serve enable kluster", "which writes one"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			lab := newKlusterLab(t, klusterBlock)
			story := lab.inProgress("Off", klHeadA)
			if a := lab.ask(story, kluster.KindDeploy, klAgent); !a.Started {
				t.Fatalf("answer = %+v, want a deploy queued", a)
			}
			c.off(lab)
			lab.drain()
			j := lab.asked(story)
			if j.Outcome != kluster.OutcomeRefused {
				t.Fatalf("the job's state = %+v, want it refused", j)
			}
			for _, want := range c.says {
				if !strings.Contains(j.Error, want) {
					t.Errorf("the refusal does not say %q: %s", want, j.Error)
				}
			}
			klusterActSame(t, "the refused job's state", j.Actions, []actions.Action{actions.TurnOn("kluster")})
			if a := j.Actions[0]; a.Method != "settings.action" || a.Params["action"] != "kluster" || a.Params["on"] != true {
				t.Errorf("the action is %s %v, want settings.action turning kluster on", a.Method, a.Params)
			}
		})
	}
}

// S-1033 (B69): an asked checks run refused because the checks host action
// went off while it waited carries the operator's Turn on checks, not the
// deploy the namespace does not need, in its end and its state.
func TestKlusterRefActAChecksRunWithTheChecksOffCarriesTurnOnChecks(t *testing.T) {
	lab := newKlusterLab(t, klusterBlock)
	cfg, _ := nsCheck(t, 0)
	lab.withChecks(cfg)
	story := lab.deployed("ChecksOff")
	if a := lab.ask(story, kluster.KindChecks, klAgent); !a.Started {
		t.Fatalf("answer = %+v, want a checks job queued", a)
	}
	off := cfg
	off.Enabled = false
	lab.pass.o.Checks = func(*workitem.Repo) (ChecksConfig, error) { return off, nil }
	lab.drain()
	j := lab.asked(story)
	if j.Outcome != kluster.OutcomeRefused {
		t.Fatalf("the job's state = %+v, want it refused", j)
	}
	for _, want := range []string{"checks host action is off", "**Turn on checks**", "flai serve enable checks", "ran no checks for " + story} {
		if !strings.Contains(j.Error, want) {
			t.Errorf("the refusal does not say %q: %s", want, j.Error)
		}
	}
	if strings.Contains(j.Error, "deploy it first") {
		t.Errorf("the refusal tells the agent to deploy first though the namespace is deployed: %s", j.Error)
	}
	klusterActSame(t, "the refused job's state", j.Actions, []actions.Action{actions.TurnOn("checks")})
}

// S-1033 (B66, B69, B70): the reason a state job's cluster step is skipped
// is the operator's to read: the kluster or the checks host action off names
// its Turn on button, which klusterSkipped gives, and no checks named names
// the Features page, with no action, since naming a check needs its command;
// none names a command to type.
func TestKlusterRefActASkippedClusterStepNamesTheOperatorsButton(t *testing.T) {
	cfg, _ := nsCheck(t, 0)
	off, none := cfg, cfg
	off.Enabled, none.Commands = false, nil
	for _, c := range []struct {
		name string
		on   bool
		cfg  ChecksConfig
		step string
		says []string
		acts []actions.Action
	}{
		{"the kluster action off", false, cfg, workflow.KlusterDeploy, []string{"kluster host action is off", "**Turn on kluster**", "Features page"}, []actions.Action{actions.TurnOn("kluster")}},
		{"the checks action off", true, off, workflow.KlusterChecks, []string{"checks host action is off", "**Turn on checks**", "Features page"}, []actions.Action{actions.TurnOn("checks")}},
		{"no checks named", true, none, workflow.KlusterChecks, []string{"no checks are named", "the Checks section of the Features page", "checks: in the manifest"}, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			lab := newKlusterLab(t, klusterBlock)
			lab.withChecks(c.cfg)
			story := lab.inReview("Skipped", klHeadA)
			lab.setOn(c.on)
			it, err := lab.repo.Get(story)
			if err != nil {
				t.Fatal(err)
			}
			why, acts := klusterSkipped(lab.opts, lab.root, lab.repo, it, c.step)
			for _, want := range c.says {
				if !strings.Contains(why, want) {
					t.Errorf("the skip does not say %q: %s", want, why)
				}
			}
			if strings.Contains(why, "flai serve enable") || strings.Contains(why, "checks set") {
				t.Errorf("the operator's skip names a command to type: %s", why)
			}
			klusterActSame(t, "the skip", acts, c.acts)
			if got := klusterSkip(lab.opts, lab.root, lab.repo, it, c.step); got != why {
				t.Errorf("klusterSkip says %q, klusterSkipped %q", got, why)
			}
		})
	}
}

// stateJob writes story's state job for its entry into its state, running
// unless ended, its cluster step started and waiting on wait, as a state
// job's awaitKluster records it, nil while it waits on nothing yet (S-0923);
// it answers the job's id.
func (lab *klusterLab) stateJob(story string, wait *closeout.JobWait, ended bool) string {
	lab.t.Helper()
	it, err := lab.repo.Get(story)
	if err != nil {
		lab.t.Fatal(err)
	}
	started := time.Now().UTC()
	job := closeout.Job{ID: story + "-20261209T080000Z", Story: story, Kind: closeout.KindState, Started: started, State: it.Status, Entry: it.EnteredAt().UTC(),
		StateSteps: []closeout.StateStep{{Kind: closeout.StateStepKluster, Name: workflow.KlusterDeploy, Started: started}}, WaitsOn: wait}
	if ended {
		job.Ended, job.WaitsOn = time.Now().UTC(), nil
	}
	dir := closeout.Dir(filepath.Join(lab.root, ".flai-cache"))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		lab.t.Fatal(err)
	}
	if err := closeout.WriteJob(dir, job); err != nil {
		lab.t.Fatal(err)
	}
	return job.ID
}

// S-0923 criterion 1: in signet a state job waited on the review deploy of
// its story while an upgrade waited on the drain, which held that deploy, so
// each waited on the other until the drain's bound. While an upgrade waits on
// the drain, the worker starts the queued deploy a running state job waits on
// at its head, counts it in the drain, and logs it; the upgrade waits for it,
// and once it and the state job ended, it is asked for.
func TestAnUpgradeWaitsForTheDeployAStateJobWaitsOnWhichRuns(t *testing.T) {
	lab := newKlusterLab(t, klusterBlock)
	logs := &syncBuffer{}
	lab.pass.o.Logger = slog.New(slog.NewTextHandler(logs, nil))
	up := newUpgradeLab(t)
	up.auto["signet"] = true
	up.newest["signet"] = "1.49.0"
	lab.pass.upgrade = up.drain
	ctx := context.Background()
	story := lab.inReview("Awaited", klHeadA)

	// the verify pass's state job of the entry into review runs, counted in
	// the drain, and has reached its cluster step
	if !up.drain.begin() {
		t.Fatal("the state job could not start before any upgrade was due")
	}
	lab.stateJob(story, nil, false)
	up.look("signet")
	if got := up.draining(); got != "1.49.0" || len(up.asked) != 0 {
		t.Fatalf("the drain holds for %q and the host was asked for %v while the state job runs; want 1.49.0 held, nothing asked", got, up.asked)
	}
	lab.round()
	if got := lab.kluster.deploys(); len(got) != 0 || lab.queued() != 1 {
		t.Fatalf("deploys = %v with %d queued before the state job waits on the deploy; want it queued and held", got, lab.queued())
	}

	id := lab.stateJob(story, &closeout.JobWait{Kind: closeout.WaitKlusterDeploy, Story: story, Commit: klHeadA, Since: time.Now().UTC(), Held: "1.49.0"}, false)
	lab.woken()
	lab.pass.look(ctx)
	if !lab.woken() {
		t.Fatal("the look did not wake the worker for the jobs waiting while the drain holds")
	}
	lab.kluster.gate = make(chan struct{})
	lab.kluster.started = make(chan string, 1)
	worked := make(chan struct{})
	go func() {
		defer close(worked)
		lab.pass.drain(ctx)
	}()
	<-lab.kluster.started
	if jobs, kl := counted(up.drain); jobs != 2 || kl != 1 {
		t.Fatalf("the drain counts %d jobs, %d of them kluster jobs, while the awaited deploy runs; want the state job and the deploy, 2 and 1", jobs, kl)
	}
	up.after(time.Minute)
	up.look("signet")
	if len(up.asked) != 0 {
		t.Fatalf("the host was asked for %v while the awaited deploy ran", up.asked)
	}
	lab.kluster.gate <- struct{}{}
	<-worked
	if got := lab.kluster.deploys(); strings.Join(got, ";") != "deploy "+story+" "+klHeadA {
		t.Fatalf("deploys = %v, want the review deploy of %s at its head", got, story)
	}
	if jobs, kl := counted(up.drain); jobs != 1 || kl != 0 {
		t.Fatalf("the drain counts %d jobs, %d of them kluster jobs, once the deploy ended; want the state job alone", jobs, kl)
	}
	ns, _ := kluster.StoryNamespace(story)
	if r, _, _ := kluster.ReadRecord(lab.root, ns); r.Outcome != kluster.OutcomePassed || r.Commit != klHeadA {
		t.Fatalf("the namespace's record = %+v, want a deploy that passed at %s for the state job to read", r, klHeadA)
	}
	want := []string{`level=INFO msg="kluster job started during the upgrade's drain"`, "component=serve", "kind=deploy", "story=" + story, "head=" + klHeadA, "state_job=" + id}
	for _, w := range want {
		if !strings.Contains(logs.String(), w) {
			t.Errorf("the start during the drain is not logged with %s:\n%s", w, logs.String())
		}
	}

	// the state job reads the deploy at its head and ends
	lab.stateJob(story, nil, true)
	up.drain.end()
	up.after(time.Minute)
	up.look("signet")
	if strings.Join(up.asked, " ") != "1.49.0" {
		t.Fatalf("once the deploy and the state job ended the host was asked for %v, want 1.49.0", up.asked)
	}
}

// S-0923, ADR-0335 §4: while an upgrade waits on the drain, the worker starts
// only a queued deploy or checks run a running state job of its story waits
// on at its head, a deploy for a wait on the deploy or the checks, a checks
// run alone for a wait on the checks; every other job stays queued.
func TestOnlyAKlusterJobARunningStateJobWaitsOnStartsDuringTheDrain(t *testing.T) {
	wait := func(kind, story, commit string) *closeout.JobWait {
		return &closeout.JobWait{Kind: kind, Story: story, Commit: commit, Since: time.Now().UTC()}
	}
	for _, c := range []struct {
		name   string
		kind   string
		state  bool // the story has a state job
		wait   func(story string) *closeout.JobWait
		ended  bool
		starts bool
	}{
		{name: "no state job", kind: klusterDeploy},
		{name: "a state job that waits on nothing", kind: klusterDeploy, state: true},
		{name: "a state job that waits at another commit", kind: klusterDeploy, state: true,
			wait: func(s string) *closeout.JobWait { return wait(closeout.WaitKlusterDeploy, s, klHeadB) }},
		{name: "a state job that waits on another story", kind: klusterDeploy, state: true,
			wait: func(string) *closeout.JobWait { return wait(closeout.WaitKlusterDeploy, "S-0999", klHeadA) }},
		{name: "a state job that ended", kind: klusterDeploy, state: true, ended: true,
			wait: func(s string) *closeout.JobWait { return wait(closeout.WaitKlusterDeploy, s, klHeadA) }},
		{name: "a checks run alone the deploy is awaited for", kind: klusterChecks, state: true,
			wait: func(s string) *closeout.JobWait { return wait(closeout.WaitKlusterDeploy, s, klHeadA) }},
		{name: "a deploy awaited", kind: klusterDeploy, state: true, starts: true,
			wait: func(s string) *closeout.JobWait { return wait(closeout.WaitKlusterDeploy, s, klHeadA) }},
		{name: "a deploy the checks are awaited for", kind: klusterDeploy, state: true, starts: true,
			wait: func(s string) *closeout.JobWait { return wait(closeout.WaitKlusterChecks, s, klHeadA) }},
		{name: "a checks run alone awaited", kind: klusterChecks, state: true, starts: true,
			wait: func(s string) *closeout.JobWait { return wait(closeout.WaitKlusterChecks, s, klHeadA) }},
	} {
		t.Run(c.name, func(t *testing.T) {
			lab := newKlusterLab(t, klusterBlock)
			d := lab.drained()
			d.hold("1.116.0")
			other := lab.inReview("Not awaited", klHeadC)
			story := lab.inReview("Queued", klHeadA)
			lab.pass.enqueue(klusterJob{kind: klusterDeploy, story: other, head: klHeadC})
			lab.pass.enqueue(klusterJob{kind: c.kind, story: story, head: klHeadA})
			if c.state {
				var w *closeout.JobWait
				if c.wait != nil {
					w = c.wait(story)
				}
				lab.stateJob(story, w, c.ended)
			}
			j, ok := lab.pass.next()
			if !c.starts {
				if ok {
					t.Fatalf("the worker took the %s of %s while the drain holds", j.kind, j.story)
				}
				if jobs, kl := counted(d); jobs != 0 || kl != 0 || lab.queued() != 2 {
					t.Fatalf("the drain counts %d jobs, %d kluster jobs, with %d queued; want none and both jobs held", jobs, kl, lab.queued())
				}
				return
			}
			if !ok || j.kind != c.kind || j.story != story || j.head != klHeadA {
				t.Fatalf("the worker took %+v (%v), want the awaited %s of %s at its head", j, ok, c.kind, story)
			}
			if jobs, kl := counted(d); jobs != 1 || kl != 1 || lab.queued() != 1 {
				t.Fatalf("the drain counts %d jobs, %d kluster jobs, with %d queued; want the awaited job counted and the other held", jobs, kl, lab.queued())
			}
			if _, ok := lab.pass.next(); ok {
				t.Fatal("the worker took the job no state job waits on while the drain holds")
			}
			lab.pass.done()
			if jobs, kl := counted(d); jobs != 0 || kl != 0 {
				t.Errorf("the drain counts %d jobs, %d kluster jobs, once the awaited job ended; want none", jobs, kl)
			}
		})
	}
}

// I-0481: a look that finds a story in review needing its checks at its head
// queues none while a deploy of the story at that head runs or waits, whoever
// asked for it, since the deploy runs the checks once it passes; a deploy at
// another head, or of another story, does not stop it.
func TestALookQueuesNoChecksWhileTheStorysDeployAtItsHeadRunsOrWaits(t *testing.T) {
	cases := []struct {
		name    string
		deploy  func(story string) klusterJob
		running bool
		queued  bool
	}{
		{"its agent's deploy at the head runs", func(story string) klusterJob {
			return klusterJob{kind: klusterDeploy, story: story, head: klHeadA, by: "agent-" + story}
		}, true, false},
		{"a look's deploy at the head waits", func(story string) klusterJob {
			return klusterJob{kind: klusterDeploy, story: story, head: klHeadA}
		}, false, false},
		{"its agent's deploy at an older head runs", func(story string) klusterJob {
			return klusterJob{kind: klusterDeploy, story: story, head: klHeadC, by: "agent-" + story}
		}, true, true},
		{"another story's deploy at the head runs", func(string) klusterJob {
			return klusterJob{kind: klusterDeploy, story: "S-9999", head: klHeadA, by: "agent-S-9999"}
		}, true, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			lab := newKlusterLab(t, klusterBlock)
			cfg, _ := nsCheck(t, 0)
			lab.withChecks(cfg)
			story := lab.inReview("Checked by the deploy", klHeadA)
			writeFakeRecord(lab.root, kluster.Record{Story: story, Commit: klHeadA, Outcome: kluster.OutcomePassed})
			d := c.deploy(story)
			lab.pass.mu.Lock()
			if c.running {
				lab.pass.running = &d
			} else {
				lab.pass.queue = append(lab.pass.queue, d)
			}
			lab.pass.mu.Unlock()

			lab.pass.look(context.Background())
			var checks []klusterJob
			for _, q := range lab.waitingOf(story) {
				if q.kind == klusterChecks {
					checks = append(checks, q)
				}
			}
			switch {
			case !c.queued && len(checks) != 0:
				t.Fatalf("the look queued %+v while the deploy %+v would run the checks", checks, d)
			case c.queued && (len(checks) != 1 || checks[0].head != klHeadA || checks[0].asked()):
				t.Fatalf("the look queued %+v, want the look's checks of %s at its head", checks, story)
			}
		})
	}
}

// I-0481: a look's job refused because its story left the state that queued
// it since is logged once, naming the story, the kind, the job's id, and why,
// for no agent is told its end.
func TestALooksJobRefusedForItsStoryLeavingTheStateIsLoggedWithWhy(t *testing.T) {
	for _, kind := range []string{klusterDeploy, klusterChecks} {
		t.Run(kind, func(t *testing.T) {
			lab := newKlusterLab(t, klusterBlock)
			story := lab.inReview("Sent back", klHeadA)
			j := lab.lookQueues(story, kind, klHeadA)
			lab.move(story, workitem.InProgress)
			logs := &syncBuffer{}
			lab.pass.o.Logger = slog.New(slog.NewTextHandler(logs, nil))

			lab.drain()
			if got := lab.kluster.all(); len(got) != 0 {
				t.Fatalf("the refused %s ran %v", kind, got)
			}
			var lines []string
			for _, line := range strings.Split(logs.String(), "\n") {
				if strings.Contains(line, `msg="kluster job not run"`) {
					lines = append(lines, line)
				}
			}
			if len(lines) != 1 {
				t.Fatalf("the refusal is logged %d times, want once:\n%s", len(lines), logs.String())
			}
			for _, want := range []string{"level=INFO", "story=" + story, "kind=" + kind, "job_id=" + j.id, `why="` + story + " is " + workitem.InProgress + " now"} {
				if !strings.Contains(lines[0], want) {
					t.Errorf("the log line does not name %q:\n%s", want, lines[0])
				}
			}
		})
	}
}
