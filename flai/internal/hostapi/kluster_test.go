package hostapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/actions"
	"github.com/bytepunx/system-flow/flai/internal/channel"
	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/filelock"
	"github.com/bytepunx/system-flow/flai/internal/kluster"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// fakeCluster is a cluster that runs no kluster: Up and Down write a line to
// their output, wait for release when it is set, and return their error.
type fakeCluster struct {
	name      string
	status    kluster.Status
	statusErr error
	upErr     error
	downErr   error
	readyErr  error
	deployErr error
	services  []KlusterService
	release   chan struct{}
	mu        sync.Mutex
	ran       []string
	// calls are the deploys, teardowns, and promotions run, with what each
	// was given.
	calls       []string
	listedTimes int
	// nodes, namespaces, and workloadsErr are what Workloads answers.
	nodes        []KlusterNode
	namespaces   []KlusterNamespace
	workloadsErr error
}

func (f *fakeCluster) Named() kluster.Status {
	return kluster.Status{Name: f.name, Profile: "full", Provider: "k3d", Context: "k3d-" + f.name}
}

func (f *fakeCluster) job(ctx context.Context, out io.Writer, action string, err error) error {
	f.mu.Lock()
	f.ran = append(f.ran, action)
	f.mu.Unlock()
	_, _ = fmt.Fprintf(out, "kluster %s of %s\n", action, f.name)
	if f.release != nil {
		select {
		case <-f.release:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	return err
}

func (f *fakeCluster) Up(ctx context.Context, out io.Writer) error {
	return f.job(ctx, out, KlusterUp, f.upErr)
}

func (f *fakeCluster) Down(ctx context.Context, out io.Writer) error {
	return f.job(ctx, out, KlusterDown, f.downErr)
}

func (f *fakeCluster) Status(context.Context) (kluster.Status, error) {
	if f.statusErr != nil {
		return kluster.Status{}, f.statusErr
	}
	return f.status, nil
}

func (f *fakeCluster) Ready(manifest.Manifest, bool) error { return f.readyErr }

func (f *fakeCluster) Deploy(ctx context.Context, _ manifest.Manifest, story, status, dir, commit string, out io.Writer) (kluster.Record, error) {
	f.mu.Lock()
	f.calls = append(f.calls, fmt.Sprintf("deploy %s %s %s %s", story, status, dir, commit))
	f.mu.Unlock()
	return kluster.Record{}, f.job(ctx, out, KlusterDeploy, f.deployErr)
}

func (f *fakeCluster) Teardown(ctx context.Context, _ manifest.Manifest, story, dir string, out io.Writer) (kluster.Record, error) {
	f.mu.Lock()
	f.calls = append(f.calls, fmt.Sprintf("teardown %s %s", story, dir))
	f.mu.Unlock()
	return kluster.Record{}, f.job(ctx, out, KlusterTeardown, f.deployErr)
}

func (f *fakeCluster) Promote(ctx context.Context, _ manifest.Manifest, branch string, out io.Writer) (kluster.Record, error) {
	f.mu.Lock()
	f.calls = append(f.calls, "promote "+branch)
	f.mu.Unlock()
	return kluster.Record{}, f.job(ctx, out, KlusterPromote, f.deployErr)
}

func (f *fakeCluster) Services(context.Context) ([]KlusterService, error) {
	f.mu.Lock()
	f.listedTimes++
	f.mu.Unlock()
	return f.services, nil
}

func (f *fakeCluster) Workloads(context.Context) ([]KlusterNode, []KlusterNamespace, error) {
	return f.nodes, f.namespaces, f.workloadsErr
}

func (f *fakeCluster) called() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string{}, f.calls...)
}

func (f *fakeCluster) actions() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string{}, f.ran...)
}

// quayside is a project whose manifest has a kluster: block when block says
// so, with c as its cluster for the test's length.
func quayside(t *testing.T, block bool, c *fakeCluster) channel.Project {
	t.Helper()
	root := t.TempDir()
	m := "version: 1\nname: Harbour\nkey: harbour\nowner: olive\nlayout:\n  design: design\n  docs: docs\n  wip: wip\n"
	if block {
		m += "kluster:\n  config: integration/kluster.yaml\n  deploy: [scripts/kluster-deploy.sh]\n"
	}
	if err := os.WriteFile(filepath.Join(root, manifest.File), []byte(m), 0o644); err != nil {
		t.Fatal(err)
	}
	was := openKluster
	t.Cleanup(func() { openKluster = was })
	openKluster = func(string, manifest.Manifest) (KlusterCluster, error) { return c, nil }
	return channel.Project{Key: "harbour", Name: "Harbour", Root: root}
}

// klusterHost is a host whose kluster action is on when on says so,
// journalling into journal, with jobs running its ups and downs.
func klusterHost(on *bool, journal *[]Entry, jobs *KlusterJobs) Host {
	return Host{
		Enabled: func(action, _ string) bool { return *on && action == ActionKluster },
		Record:  func(e Entry) { *journal = append(*journal, e) },
		Kluster: jobs,
	}
}

// reqID is a request ID of its own for the n-th write of a test.
func reqID(n int) string { return fmt.Sprintf(`{"request_id":"req-%08d"}`, n) }

func runningStatus() kluster.Status {
	return kluster.Status{Name: "harbour", Profile: "full", Provider: "k3d", Context: "k3d-harbour", Exists: true, Running: true, Age: "2h50m39s", AgeSeconds: 10239}
}

func TestKlusterIsAHostActionTheDashboardSees(t *testing.T) {
	if _, ok := Actions[ActionKluster]; !ok || !DashboardSees(ActionKluster) {
		t.Errorf("kluster is a host action the dashboard sees and the operator enables with %s", EnableCommand(ActionKluster))
	}
	for _, name := range []string{"kluster.up", "kluster.down"} {
		if sp := klusterSpecs()[name]; sp.action != ActionKluster || sp.reads || sp.do == nil {
			t.Errorf("%s is a write under the kluster action, answered in flai serve: %+v", name, sp)
		}
	}
	if sp := klusterSpecs()["kluster.status"]; sp.action != "" || !sp.reads || sp.do == nil {
		t.Errorf("kluster.status is a read, answered whatever the action says: %+v", sp)
	}
}

func TestKlusterStatusReportsTheClusterWithTheActionOnOrOff(t *testing.T) {
	c := &fakeCluster{name: "harbour", status: runningStatus()}
	p := quayside(t, true, c)
	for _, on := range []bool{true, false} {
		journal := []Entry{}
		var got KlusterStatus
		if e := ask(t, klusterHost(&on, &journal, NewKlusterJobs(context.Background(), KlusterJobsOptions{})), p, "kluster.status", `{}`, &got); e != nil {
			t.Fatalf("on %v: %+v", on, e)
		}
		if got.Enabled != on || got.Enable != "flai serve enable kluster" || !got.Block || got.NoBlock != "" || got.StatusError != "" {
			t.Errorf("on %v: %+v", on, got)
		}
		if got.Cluster == nil || *got.Cluster != runningStatus() {
			t.Errorf("on %v: the cluster is kluster status's: %+v", on, got.Cluster)
		}
		if got.Running != nil || got.Last != nil {
			t.Errorf("on %v: no job ran: %+v %+v", on, got.Running, got.Last)
		}
		if len(journal) != 0 {
			t.Errorf("a read is not journalled: %v", journal)
		}
	}
}

func TestKlusterStatusWithNoBlockNamesTheBlockToAdd(t *testing.T) {
	on, journal := true, []Entry{}
	p := quayside(t, false, &fakeCluster{name: "harbour"})
	var got KlusterStatus
	if e := ask(t, klusterHost(&on, &journal, nil), p, "kluster.status", `{}`, &got); e != nil {
		t.Fatal(e)
	}
	if got.Block || got.NoBlock != kluster.ErrNoBlock.Error() || got.Cluster != nil {
		t.Errorf("no block: %+v", got)
	}
	if !strings.Contains(got.NoBlock, "kluster:") || !strings.Contains(got.NoBlock, "turn the kluster host action on") {
		t.Errorf("the sentence names the block and how to get one: %q", got.NoBlock)
	}
}

func TestKlusterStatusKeepsTheConfigsNamesWhenKlusterStatusFails(t *testing.T) {
	on, journal := true, []Entry{}
	p := quayside(t, true, &fakeCluster{name: "harbour", statusErr: kluster.ErrNotInstalled})
	var got KlusterStatus
	if e := ask(t, klusterHost(&on, &journal, nil), p, "kluster.status", `{}`, &got); e != nil {
		t.Fatal(e)
	}
	if got.Cluster == nil || got.Cluster.Name != "harbour" || got.Cluster.Profile != "full" || got.Cluster.Exists || got.StatusError != kluster.ErrNotInstalled.Error() {
		t.Errorf("kluster missing: %+v %+v", got, got.Cluster)
	}
}

func TestKlusterWritesAreRefusedWhileTheActionIsOff(t *testing.T) {
	on, journal := false, []Entry{}
	c := &fakeCluster{name: "harbour"}
	p := quayside(t, true, c)
	jobs := NewKlusterJobs(context.Background(), KlusterJobsOptions{})
	host := klusterHost(&on, &journal, jobs)
	for i, method := range []string{"kluster.up", "kluster.down"} {
		e := ask(t, host, p, method, reqID(i+1), nil)
		if e == nil || e.Code != Disabled || !strings.Contains(e.Message, "flai serve enable kluster") {
			t.Errorf("%s with the action off: %+v", method, e)
		}
	}
	jobs.Wait()
	if got := c.actions(); len(got) != 0 {
		t.Errorf("nothing runs while the action is off: %v", got)
	}
	if len(journal) != 2 || journal[0].Outcome != "disabled" || journal[0].Action != ActionKluster {
		t.Errorf("each refusal is journalled as disabled: %+v", journal)
	}
}

func TestKlusterWritesAreRefusedWithNoBlock(t *testing.T) {
	on, journal := true, []Entry{}
	c := &fakeCluster{name: "harbour"}
	p := quayside(t, false, c)
	jobs := NewKlusterJobs(context.Background(), KlusterJobsOptions{})
	for i, method := range []string{"kluster.up", "kluster.down"} {
		e := ask(t, klusterHost(&on, &journal, jobs), p, method, reqID(i+1), nil)
		if e == nil || e.Code != Rule || e.Message != kluster.ErrNoBlock.Error() {
			t.Errorf("%s with no block: %+v", method, e)
		}
	}
	jobs.Wait()
	if got := c.actions(); len(got) != 0 {
		t.Errorf("nothing runs with no block: %v", got)
	}
}

// S-1035, inventory row B29: a flai other than flai serve refuses each
// kluster job, saying flai serve answers the same method, with no command to
// run in a shell.
func TestKlusterWritesAreRefusedByAFlaiThatRunsNoJobs(t *testing.T) {
	on, journal := true, []Entry{}
	p := quayside(t, true, &fakeCluster{name: "harbour"})
	host := klusterHost(&on, &journal, nil)
	for i, m := range []struct{ method, params string }{
		{"kluster.up", reqID(1)},
		{"kluster.down", reqID(2)},
		{"kluster.deploy", `{"story":"S-0001","request_id":"req-00000003"}`},
		{"kluster.teardown", `{"story":"S-0001","request_id":"req-00000004"}`},
		{"kluster.promote", reqID(5)},
	} {
		ownRefusalNotServe(t, fmt.Sprintf("%s (%d) with no jobs here", m.method, i), ask(t, host, p, m.method, m.params, nil), "this flai runs no kluster jobs: ")
	}
}

func TestKlusterUpStartsAtOnceAndStatusSeesItRunThenEnd(t *testing.T) {
	on, journal := true, []Entry{}
	c := &fakeCluster{name: "harbour", status: runningStatus(), release: make(chan struct{})}
	p := quayside(t, true, c)
	jobs := NewKlusterJobs(context.Background(), KlusterJobsOptions{Now: func() time.Time { return t0 }})
	host := klusterHost(&on, &journal, jobs)

	var w struct {
		Data KlusterJob `json:"data"`
	}
	if e := ask(t, host, p, "kluster.up", reqID(1), &w); e != nil {
		t.Fatal(e)
	}
	started := w.Data
	want := KlusterJob{Action: "up", Cluster: "harbour", StartedAt: "2026-09-20T08:00:00Z", Log: ".flai-cache/kluster/up.log"}
	if started != want {
		t.Errorf("kluster.up answers the job it started: %+v, want %+v", started, want)
	}
	if len(journal) != 1 || journal[0].Outcome != "done" || !strings.Contains(journal[0].Detail, "started kluster up of the cluster harbour") {
		t.Errorf("the start is journalled: %+v", journal)
	}

	// while it runs, status says so, with its output so far
	var mid KlusterStatus
	for range 200 {
		if e := ask(t, host, p, "kluster.status", `{}`, &mid); e != nil {
			t.Fatal(e)
		}
		if mid.Running != nil && mid.Running.LogTail != "" {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if mid.Running == nil || mid.Running.Action != "up" || mid.Running.Outcome != "" || mid.Running.LogTail != "kluster up of harbour\n" || mid.Last != nil {
		t.Errorf("status while up runs: %+v %+v", mid.Running, mid.Last)
	}

	// a second job is refused while one runs
	e := ask(t, host, p, "kluster.down", reqID(2), nil)
	if e == nil || e.Code != Rule || !strings.Contains(e.Message, "kluster up of the cluster harbour runs since 2026-09-20T08:00:00Z") {
		t.Errorf("down while up runs: %+v", e)
	}

	close(c.release)
	jobs.Wait()
	var end KlusterStatus
	if e := ask(t, host, p, "kluster.status", `{}`, &end); e != nil {
		t.Fatal(e)
	}
	if end.Running != nil || end.Last == nil || end.Last.Outcome != "done" || end.Last.Error != "" || end.Last.EndedAt == "" || end.Last.LogTail != "kluster up of harbour\n" {
		t.Errorf("status once up ended: %+v %+v", end.Running, end.Last)
	}
	if got := c.actions(); len(got) != 1 || got[0] != "up" {
		t.Errorf("only the up ran: %v", got)
	}
}

func TestKlusterDownThatFailsIsSeenByStatusWithItsError(t *testing.T) {
	on, journal := true, []Entry{}
	c := &fakeCluster{name: "harbour", status: runningStatus()}
	p := quayside(t, true, c)
	c.downErr = errors.New("kluster down of the cluster harbour, from integration/kluster.yaml in " + p.Root + ", failed: exit status 1")
	jobs := NewKlusterJobs(context.Background(), KlusterJobsOptions{})
	host := klusterHost(&on, &journal, jobs)
	var w struct {
		Data KlusterJob `json:"data"`
	}
	if e := ask(t, host, p, "kluster.down", reqID(1), &w); e != nil {
		t.Fatal(e)
	}
	started := w.Data
	if started.Action != "down" || started.Log != ".flai-cache/kluster/down.log" {
		t.Errorf("kluster.down answers the job it started: %+v", started)
	}
	jobs.Wait()
	var got KlusterStatus
	if e := ask(t, host, p, "kluster.status", `{}`, &got); e != nil {
		t.Fatal(e)
	}
	if got.Last == nil || got.Last.Outcome != "failed" || got.Last.Error != "kluster down of the cluster harbour, from integration/kluster.yaml in the project's main checkout, failed: exit status 1" {
		t.Errorf("the failed down: %+v", got.Last)
	}
	// a job may start again once the last ended
	if e := ask(t, host, p, "kluster.up", reqID(2), nil); e != nil {
		t.Errorf("up after the down ended: %+v", e)
	}
	jobs.Wait()
}

func TestKlusterJobsEndWhenTheirContextEnds(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	c := &fakeCluster{name: "harbour", release: make(chan struct{})}
	root := t.TempDir()
	jobs := NewKlusterJobs(ctx, KlusterJobsOptions{})
	if _, err := jobs.Start(root, KlusterUp, c, time.Hour); err != nil {
		t.Fatal(err)
	}
	cancel()
	jobs.Wait()
	if _, last := jobs.State(root); last == nil || last.Outcome != "failed" || !strings.Contains(last.Error, "context canceled") {
		t.Errorf("a job cut short by flai serve's stop: %+v", last)
	}
}

func TestTailKeepsWholeLinesFromTheEnd(t *testing.T) {
	path := filepath.Join(t.TempDir(), "up.log")
	if err := os.WriteFile(path, []byte("one\ntwo\nthree\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := tail(path, 7); got != "three\n" {
		t.Errorf("tail 7: %q", got)
	}
	if got := tail(path, 100); got != "one\ntwo\nthree\n" {
		t.Errorf("tail 100: %q", got)
	}
	if got := tail(filepath.Join(t.TempDir(), "none"), 10); got != "" {
		t.Errorf("no file: %q", got)
	}
}

// berth is quayside with work items: S-0001 Gantry and S-0002 Bollards in
// review, S-0003 Fenders in backlog; S-0001 has a worktree. The story
// branches' and main's heads are those heads names.
func berth(t *testing.T, c *fakeCluster) (channel.Project, map[string]string) {
	t.Helper()
	p := quayside(t, true, c)
	for _, d := range []string{"wip/kanban/epics", "wip/kanban/stories", "wip/kanban/tasks", "wip/agents", "wip/archive", "wip/threads"} {
		if err := os.MkdirAll(filepath.Join(p.Root, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	repo, err := workitem.Open(p.Root)
	if err != nil {
		t.Fatal(err)
	}
	mk := func(typ, title, parent string) *workitem.Item {
		it, err := repo.Create(workitem.NewOptions{Type: typ, Title: title, Parent: parent, Owner: "olive", Now: t0})
		if err != nil {
			t.Fatal(err)
		}
		if typ == workitem.Story {
			data, _ := os.ReadFile(it.Path)
			_ = os.WriteFile(it.Path, []byte(strings.Replace(string(data), "## Acceptance criteria\n- [ ]\n", "## Acceptance criteria\n- [x] works\n", 1)), 0o644)
			it, _ = repo.Get(it.ID)
		}
		return it
	}
	move := func(it *workitem.Item, states ...string) {
		for i, to := range states {
			if _, err := repo.Transition(it, to, "olive", "", t0.Add(time.Duration(i+1)*time.Minute)); err != nil {
				t.Fatalf("%s to %s: %v", it.ID, to, err)
			}
		}
	}
	mk(workitem.Epic, "Quay", "")
	for _, title := range []string{"Gantry", "Bollards"} {
		s := mk(workitem.Story, title, "E-0001")
		task := mk(workitem.Task, "Rig "+title, s.ID)
		move(task, workitem.Ready, workitem.InProgress, workitem.Done)
		move(s, workitem.Ready, workitem.InProgress, workitem.Review)
	}
	mk(workitem.Story, "Fenders", "E-0001")
	if err := os.MkdirAll(repo.WorktreePath("S-0001"), 0o755); err != nil {
		t.Fatal(err)
	}
	heads := map[string]string{
		"refs/heads/main":           strings.Repeat("a", 40),
		"refs/heads/story/S-0001":   strings.Repeat("b", 40),
		"refs/heads/story/S-0002":   strings.Repeat("c", 40),
		repo.WorktreePath("S-0001"): strings.Repeat("b", 40),
	}
	wasGit, wasBranch := klusterGit, klusterMainBranch
	t.Cleanup(func() { klusterGit, klusterMainBranch = wasGit, wasBranch })
	klusterGit = func() execx.Runner { return headsGit(heads) }
	klusterMainBranch = func(context.Context, string) (string, error) { return "main", nil }
	return p, heads
}

// headsGit answers git rev-parse --verify --quiet <rev>^{commit} from the
// heads it holds by ref, and HEAD of a folder by the folder.
type headsGit map[string]string

func (g headsGit) Run(dir, name string, args ...string) (string, error) {
	if name != "git" || len(args) != 4 || args[0] != "rev-parse" || !strings.HasSuffix(args[3], "^{commit}") {
		return "", fmt.Errorf("unexpected %s %v", name, args)
	}
	rev := strings.TrimSuffix(args[3], "^{commit}")
	if rev == "HEAD" {
		rev = dir
	}
	if h, ok := g[rev]; ok {
		return h + "\n", nil
	}
	return "", errors.New("exit status 1")
}

func (g headsGit) RunInput(dir, name, _ string, args ...string) (string, error) {
	return g.Run(dir, name, args...)
}

func (g headsGit) LookPath(name string) (string, error) { return name, nil }

// inProgress adds to berth's project the story title under E-0001, moved to
// in-progress, and answers its ID.
func inProgress(t *testing.T, root, title string) string {
	t.Helper()
	repo, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	it, err := repo.Create(workitem.NewOptions{Type: workitem.Story, Title: title, Parent: "E-0001", Owner: "olive", Now: t0})
	if err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(it.Path)
	_ = os.WriteFile(it.Path, []byte(strings.Replace(string(data), "## Acceptance criteria\n- [ ]\n", "## Acceptance criteria\n- [x] works\n", 1)), 0o644)
	for i, to := range []string{workitem.Ready, workitem.InProgress} {
		it, _ = repo.Get(it.ID)
		if _, err := repo.Transition(it, to, "olive", "", t0.Add(time.Duration(i+1)*time.Minute)); err != nil {
			t.Fatalf("%s to %s: %v", it.ID, to, err)
		}
	}
	return it.ID
}

// recordAt writes r as its namespace's record under root, with a log for
// each step holding its name.
func recordAt(t *testing.T, root string, r kluster.Record) {
	t.Helper()
	for i, st := range r.Steps {
		path := kluster.LogPath(root, r.Namespace, st.Name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(st.Name+" of "+r.Namespace+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		r.Steps[i].Log = path
	}
	data, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	path := kluster.RecordPath(root, r.Namespace)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
}

// kubeconfigAt writes a kubeconfig for the cluster run from root.
func kubeconfigAt(t *testing.T, root string) {
	t.Helper()
	path := kluster.KubeconfigPath(root)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("apiVersion: v1\n"), 0o600); err != nil {
		t.Fatal(err)
	}
}

func passedSteps(names ...string) []kluster.Step {
	out := []kluster.Step{}
	for _, n := range names {
		out = append(out, kluster.Step{Name: n, StartedAt: t0, EndedAt: t0.Add(time.Minute), Outcome: kluster.OutcomePassed})
	}
	return out
}

func TestKlusterDeploymentMethodsAreAReadAndWritesUnderTheAction(t *testing.T) {
	for _, name := range []string{"kluster.deploy", "kluster.checks", "kluster.teardown", "kluster.promote"} {
		if sp := klusterSpecs()[name]; sp.action != ActionKluster || sp.reads || sp.do == nil || sp.describe == nil {
			t.Errorf("%s is a write under the kluster action, answered in flai serve: %+v", name, sp)
		}
	}
	if sp := klusterSpecs()["kluster.deployments"]; sp.action != "" || !sp.reads || sp.do == nil {
		t.Errorf("kluster.deployments is a read, answered whatever the action says: %+v", sp)
	}
}

func TestKlusterDeploymentsListsMainFirstThenEachStoryWithItsLogsAndAccess(t *testing.T) {
	c := &fakeCluster{name: "harbour", services: []KlusterService{
		{Namespace: "s-0001", Name: "web", Ports: []KlusterPort{{Name: "http", Port: 8080, Protocol: "TCP"}, {Name: "admin", Port: 9090, Protocol: "TCP"}}},
		{Namespace: "harbour", Name: "web", Ports: []KlusterPort{{Port: 8080, Protocol: "TCP"}}},
		{Namespace: "kube-system", Name: "kube-dns", Ports: []KlusterPort{{Port: 53, Protocol: "UDP"}}},
	}}
	p, heads := berth(t, c)
	kubeconfigAt(t, p.Root)
	recordAt(t, p.Root, kluster.Record{Story: "S-0001", Namespace: "s-0001", Commit: strings.Repeat("9", 40), Tag: "s-0001-999999999999", Checkout: filepath.Join(p.Root, ".flai-cache", "worktrees", "S-0001"), Images: []string{"harbour/web:s-0001-999999999999"}, StartedAt: t0, EndedAt: t0.Add(3 * time.Minute), Outcome: kluster.OutcomePassed, Steps: passedSteps(kluster.StepBuild, kluster.StepLoad, kluster.StepDeploy)})
	recordAt(t, p.Root, kluster.Record{Namespace: "harbour", Commit: heads["refs/heads/main"], Tag: "main-aaaaaaaaaaaa", Checkout: kluster.MainWorktree(p.Root), Images: []string{}, StartedAt: t0, EndedAt: t0.Add(2 * time.Minute), Outcome: kluster.OutcomeFailed, FailedStep: kluster.StepDeploy, ExitCode: 2, Error: "the deploy step for the namespace harbour failed; read its log " + kluster.LogPath(p.Root, "harbour", "deploy"), Steps: passedSteps(kluster.StepBuild, kluster.StepLoad, kluster.StepDeploy)})
	for _, on := range []bool{true, false} {
		journal := []Entry{}
		var got KlusterDeployments
		if e := ask(t, klusterHost(&on, &journal, NewKlusterJobs(context.Background(), KlusterJobsOptions{})), p, "kluster.deployments", `{}`, &got); e != nil {
			t.Fatalf("on %v: %+v", on, e)
		}
		if got.Enabled != on || got.Enable != "flai serve enable kluster" || !got.Block || got.Cluster != "harbour" || got.DefaultNamespace != "harbour" || got.Running != nil || len(journal) != 0 {
			t.Errorf("on %v: %+v", on, got)
		}
		if len(got.Deployments) != 2 {
			t.Fatalf("two deployments: %+v", got.Deployments)
		}
		main, story := got.Deployments[0], got.Deployments[1]
		if !main.Default || main.Namespace != "harbour" || main.Head != heads["refs/heads/main"] || main.Outcome != kluster.OutcomeFailed || main.FailedStep != kluster.StepDeploy || main.Checkout != ".flai-cache/kluster/main" || main.Error != "the deploy step for the namespace harbour failed; read its log .flai-cache/kluster/logs/harbour/deploy.log" {
			t.Errorf("main's namespace comes first, at main's head: %+v", main)
		}
		if story.Default || story.Story != "S-0001" || story.Title != "Gantry" || story.Status != workitem.Review || story.Head != heads["refs/heads/story/S-0001"] || story.Commit != strings.Repeat("9", 40) || story.Checkout != ".flai-cache/worktrees/S-0001" || story.HeadError != "" {
			t.Errorf("the story's namespace, deployed at an older commit than its head: %+v", story)
		}
		if len(story.Steps) != 3 || story.Steps[2].Name != "deploy" || story.Steps[2].Log != ".flai-cache/kluster/logs/s-0001/deploy.log" || story.Steps[2].LogTail != "deploy of s-0001\n" {
			t.Errorf("each step with its log and its end: %+v", story.Steps)
		}
		a := story.Access
		base := "kubectl --kubeconfig .flai-cache/kluster/kubeconfig --context k3d-harbour --namespace s-0001"
		if a.Kubeconfig != ".flai-cache/kluster/kubeconfig" || a.Context != "k3d-harbour" || a.Namespace != "s-0001" || a.List != base+" get services" || a.ServicesError != "" {
			t.Errorf("the story's access: %+v", a)
		}
		if len(a.Services) != 1 || a.Services[0].Name != "web" || a.Services[0].Namespace != "" || a.Services[0].Host != "web.s-0001.svc.cluster.local" || a.Services[0].PortForward != base+" port-forward service/web 8080:8080 9090:9090" || len(a.Services[0].Ports) != 2 {
			t.Errorf("the story's own services, each with its port-forward: %+v", a.Services)
		}
		if len(main.Access.Services) != 1 || main.Access.Services[0].Host != "web.harbour.svc.cluster.local" {
			t.Errorf("main's own services: %+v", main.Access.Services)
		}
		if len(got.Review) != 1 || got.Review[0] != (KlusterReview{Story: "S-0002", Title: "Bollards", Head: heads["refs/heads/story/S-0002"]}) {
			t.Errorf("the story in review with no deployment: %+v", got.Review)
		}
		if !main.AtHead || main.Column != "" || main.Log != ".flai-cache/kluster/logs/harbour/deploy.log" {
			t.Errorf("main's namespace at main's head, its log the failed step's: %+v", main.Deployment)
		}
		if story.AtHead || story.Column != workitem.Review || story.Log != ".flai-cache/kluster/logs/s-0001" {
			t.Errorf("the story's namespace in its column, not at its head, its log its folder: %+v", story.Deployment)
		}
		if len(got.Undeployed) != 1 || got.Undeployed[0] != (KlusterUndeployed{KlusterReview: got.Review[0], Column: workitem.Review}) {
			t.Errorf("the story in review with no deployment, with its column: %+v", got.Undeployed)
		}
		if got.Live != 0 || got.Limit != manifest.DefaultKlusterAgentNamespaces || got.Holding == nil || len(got.Holding) != 0 || got.Refusals == nil || len(got.Refusals) != 0 {
			t.Errorf("no story in progress holds a namespace, against the default limit: %+v %+v %+v %+v", got.Live, got.Limit, got.Holding, got.Refusals)
		}
	}
	if c.listedTimes != 2 {
		t.Errorf("one kubectl call per list, for every namespace at once: %d", c.listedTimes)
	}
}

func TestKlusterDeploymentsOfAnEmptyClusterListsTheStoriesInReview(t *testing.T) {
	c := &fakeCluster{name: "harbour"}
	p, heads := berth(t, c)
	on, journal := true, []Entry{}
	var got KlusterDeployments
	if e := ask(t, klusterHost(&on, &journal, nil), p, "kluster.deployments", `{}`, &got); e != nil {
		t.Fatal(e)
	}
	if got.Deployments == nil || len(got.Deployments) != 0 || got.Running != nil || got.Last != nil {
		t.Errorf("no deployments: %+v", got)
	}
	want := []KlusterReview{{Story: "S-0001", Title: "Gantry", Head: heads["refs/heads/story/S-0001"]}, {Story: "S-0002", Title: "Bollards", Head: heads["refs/heads/story/S-0002"]}}
	if len(got.Review) != 2 || got.Review[0] != want[0] || got.Review[1] != want[1] {
		t.Errorf("both stories in review can be deployed: %+v", got.Review)
	}
	if len(got.Undeployed) != 2 || got.Undeployed[0] != (KlusterUndeployed{KlusterReview: want[0], Column: workitem.Review}) || got.Undeployed[1] != (KlusterUndeployed{KlusterReview: want[1], Column: workitem.Review}) {
		t.Errorf("both stories in review are undeployed: %+v", got.Undeployed)
	}
	if c.listedTimes != 0 {
		t.Errorf("no namespace, no kubectl: %d", c.listedTimes)
	}
}

func TestKlusterDeploymentsListsAStoryInProgressWithItsColumnHeadChecksAndWhoAsked(t *testing.T) {
	c := &fakeCluster{name: "harbour"}
	p, heads := berth(t, c)
	kubeconfigAt(t, p.Root)
	capstan, winch := inProgress(t, p.Root, "Capstan"), inProgress(t, p.Root, "Winch")
	head := strings.Repeat("d", 40)
	heads["refs/heads/story/"+capstan] = head
	checksLog := filepath.Join(p.Root, ".flai-cache", "serve", "checks", capstan+"-20260920T081000Z.log")
	if err := os.MkdirAll(filepath.Dir(checksLog), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(checksLog, []byte("check web passed\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	recordAt(t, p.Root, kluster.Record{Story: capstan, Namespace: "s-0004", Commit: head, Tag: "s-0004-dddddddddddd", Checkout: filepath.Join(p.Root, ".flai-cache", "worktrees", capstan), Images: []string{}, StartedAt: t0, EndedAt: t0.Add(3 * time.Minute), Outcome: kluster.OutcomePassed, Steps: passedSteps(kluster.StepBuild, kluster.StepLoad, kluster.StepDeploy),
		AskedBy: "agent-" + capstan, ChecksCommit: head, ChecksOutcome: kluster.OutcomePassed, ChecksLog: checksLog, ChecksAskedBy: "flai serve"})
	reason := winch + " has no namespace yet, and 1 story in progress hold one already, the most kluster.agent_namespaces allows (1): " + capstan + ", deployed at dddddddddddd, started 2026-09-20T08:00:00Z."
	for i, by := range []string{"agent-" + winch, "agent-" + winch + "-again"} {
		if err := kluster.KeepRefusal(p.Root, kluster.Refusal{Story: winch, By: by, At: t0.Add(time.Duration(i) * time.Hour), Limit: 1, Reason: reason}); err != nil {
			t.Fatal(err)
		}
	}
	on, journal := true, []Entry{}
	var got KlusterDeployments
	if e := ask(t, klusterHost(&on, &journal, nil), p, "kluster.deployments", `{}`, &got); e != nil {
		t.Fatal(e)
	}
	if len(got.Deployments) != 1 {
		t.Fatalf("the story in progress's namespace: %+v", got.Deployments)
	}
	d := got.Deployments[0]
	if d.Story != capstan || d.Title != "Capstan" || d.Column != workitem.InProgress || d.Status != workitem.InProgress || d.Commit != head || d.Head != head || !d.AtHead || d.HeadError != "" {
		t.Errorf("the namespace with its story's column, at its branch's head: %+v", d.Deployment)
	}
	if d.Outcome != kluster.OutcomePassed || d.AskedBy != "agent-"+capstan || d.Log != ".flai-cache/kluster/logs/s-0004" || len(d.Steps) != 3 || d.Steps[2].Log != ".flai-cache/kluster/logs/s-0004/deploy.log" || d.Steps[2].LogTail != "deploy of s-0004\n" {
		t.Errorf("its last deploy, its logs, and who asked: %+v", d)
	}
	wantLog := ".flai-cache/serve/checks/" + capstan + "-20260920T081000Z.log"
	if d.ChecksOutcome != kluster.OutcomePassed || d.ChecksCommit != head || d.ChecksLog != wantLog || d.ChecksLogTail != "check web passed\n" || d.ChecksAskedBy != "flai serve" {
		t.Errorf("its last checks run, its log, and who asked: %+v", d)
	}
	if len(got.Review) != 2 || got.Review[0].Story != "S-0001" || got.Review[1].Story != "S-0002" {
		t.Errorf("review keeps only the stories in review: %+v", got.Review)
	}
	if len(got.Undeployed) != 3 || got.Undeployed[0].Story != "S-0001" || got.Undeployed[1].Story != "S-0002" || got.Undeployed[2].Column != workitem.InProgress {
		t.Fatalf("the stories in progress or in review with no record, in ID order: %+v", got.Undeployed)
	}
	if u := got.Undeployed[2]; u.Story != winch || u.Title != "Winch" || u.Head != "" || !strings.Contains(u.HeadError, "refs/heads/story/"+winch) {
		t.Errorf("the story in progress with no record, its branch not there: %+v", u)
	}
	if got.Live != 1 || len(got.Holding) != 1 || got.Holding[0] != capstan || got.Limit != manifest.DefaultKlusterAgentNamespaces {
		t.Errorf("one story in progress holds a namespace, of the default limit: %d %v of %d", got.Live, got.Holding, got.Limit)
	}
	if len(got.Refusals) != 2 || got.Refusals[0].By != "agent-"+winch+"-again" || !got.Refusals[0].At.Equal(t0.Add(time.Hour)) || got.Refusals[1].By != "agent-"+winch ||
		got.Refusals[0].Story != winch || got.Refusals[0].Limit != 1 || got.Refusals[0].Reason != reason {
		t.Errorf("the requests refused for the limit, newest first: %+v", got.Refusals)
	}

	// the field names flaiover reads
	var raw struct {
		Deployments []map[string]any `json:"deployments"`
		Undeployed  []map[string]any `json:"undeployed"`
	}
	var whole map[string]any
	if e := ask(t, klusterHost(&on, &journal, nil), p, "kluster.deployments", `{}`, &whole); e != nil {
		t.Fatal(e)
	}
	for _, k := range []string{"live", "holding", "kept", "limit", "refusals", "undeployed", "review"} {
		if _, ok := whole[k]; !ok {
			t.Errorf("kluster.deployments answers %s: %v", k, whole)
		}
	}
	if e := ask(t, klusterHost(&on, &journal, nil), p, "kluster.deployments", `{}`, &raw); e != nil {
		t.Fatal(e)
	}
	for _, k := range []string{"column", "head", "at_head", "log", "asked_by", "checks_outcome", "checks_log", "checks_log_tail", "checks_commit", "checks_asked_by"} {
		if _, ok := raw.Deployments[0][k]; !ok {
			t.Errorf("a namespace's row has %s: %v", k, raw.Deployments[0])
		}
	}
	for _, k := range []string{"story", "title", "column", "head_error"} {
		if _, ok := raw.Undeployed[2][k]; !ok {
			t.Errorf("an undeployed row has %s: %v", k, raw.Undeployed[2])
		}
	}
}

// I-0453, ADR-0349: kluster.deployments counts a namespace kept from review,
// made in review before its story was sent back to in-progress, apart from
// the limit and names its story in kept; one made again after the send-back,
// and one of a story never in review, count.
func TestKlusterDeploymentsKeepsANamespaceKeptFromReviewOutOfTheCount(t *testing.T) {
	c := &fakeCluster{name: "harbour"}
	p, _ := berth(t, c)
	kubeconfigAt(t, p.Root)
	repo, err := workitem.Open(p.Root)
	if err != nil {
		t.Fatal(err)
	}
	move := func(id string, at time.Duration, states ...string) {
		for i, to := range states {
			it, _ := repo.Get(id)
			if _, err := repo.Transition(it, to, "olive", "checks failed", t0.Add(at+time.Duration(i)*time.Minute)); err != nil {
				t.Fatalf("%s to %s: %v", id, to, err)
			}
		}
	}
	// sentBack is a story in progress that went to review at t0+5m and was
	// sent back to in-progress at t0+10m
	sentBack := func(title string) string {
		id := inProgress(t, p.Root, title)
		task, err := repo.Create(workitem.NewOptions{Type: workitem.Task, Title: "Rig " + title, Parent: id, Owner: "olive", Now: t0})
		if err != nil {
			t.Fatal(err)
		}
		move(task.ID, 2*time.Minute, workitem.Ready, workitem.InProgress, workitem.Done)
		move(id, 5*time.Minute, workitem.Review)
		move(id, 10*time.Minute, workitem.InProgress)
		return id
	}
	kept, again, pulled := sentBack("Capstan"), sentBack("Winch"), inProgress(t, p.Root, "Bollard")
	for story, held := range map[string]time.Time{kept: t0.Add(6 * time.Minute), again: t0.Add(20 * time.Minute), pulled: t0.Add(3 * time.Minute)} {
		ns, err := kluster.StoryNamespace(story)
		if err != nil {
			t.Fatal(err)
		}
		recordAt(t, p.Root, kluster.Record{Story: story, Namespace: ns, Commit: strings.Repeat("d", 40), Images: []string{}, StartedAt: held.Add(time.Hour), HeldSince: held,
			EndedAt: held.Add(time.Hour + time.Minute), Outcome: kluster.OutcomePassed, Steps: passedSteps(kluster.StepDeploy)})
	}
	var got KlusterDeployments
	on, journal := true, []Entry{}
	if e := ask(t, klusterHost(&on, &journal, nil), p, "kluster.deployments", `{}`, &got); e != nil {
		t.Fatal(e)
	}
	if want := []string{again, pulled}; got.Live != 2 || !slices.Equal(got.Holding, want) || got.Limit != manifest.DefaultKlusterAgentNamespaces {
		t.Errorf("live %d %v of %d, want 2 %v: the one kept from review is not counted", got.Live, got.Holding, got.Limit, want)
	}
	if !slices.Equal(got.Kept, []string{kept}) {
		t.Errorf("kept = %v, want [%s]", got.Kept, kept)
	}
	var raw map[string]any
	if e := ask(t, klusterHost(&on, &journal, nil), p, "kluster.deployments", `{}`, &raw); e != nil {
		t.Fatal(e)
	}
	if k, ok := raw["kept"].([]any); !ok || len(k) != 1 || k[0] != kept {
		t.Errorf("the answer's kept = %v", raw["kept"])
	}
}

// ADR-0349 §3: kluster.deployments answers kept as an empty list when no
// namespace is kept from review.
func TestKlusterDeploymentsAnswersAnEmptyKeptWithNoneKept(t *testing.T) {
	c := &fakeCluster{name: "harbour"}
	p, _ := berth(t, c)
	var raw map[string]any
	on, journal := true, []Entry{}
	if e := ask(t, klusterHost(&on, &journal, nil), p, "kluster.deployments", `{}`, &raw); e != nil {
		t.Fatal(e)
	}
	if k, ok := raw["kept"].([]any); !ok || len(k) != 0 {
		t.Errorf("kept with none kept is an empty list: %#v", raw["kept"])
	}
}

func TestKlusterDeploymentsSaysWhyServicesCannotBeReadWithNoKubeconfig(t *testing.T) {
	c := &fakeCluster{name: "harbour"}
	p, _ := berth(t, c)
	recordAt(t, p.Root, kluster.Record{Story: "S-0001", Namespace: "s-0001", Commit: strings.Repeat("b", 40), StartedAt: t0, Outcome: kluster.OutcomePassed, Steps: passedSteps(kluster.StepDeploy)})
	on, journal := true, []Entry{}
	var got KlusterDeployments
	if e := ask(t, klusterHost(&on, &journal, nil), p, "kluster.deployments", `{}`, &got); e != nil {
		t.Fatal(e)
	}
	if len(got.Deployments) != 1 || !strings.Contains(got.Deployments[0].Access.ServicesError, "bring it up on the Klusters page or with Start the cluster") || got.Deployments[0].Access.List == "" || len(got.Deployments[0].Access.Services) != 0 || c.listedTimes != 0 {
		t.Fatalf("no kubeconfig: %+v", got.Deployments)
	}
	// S-1035, inventory row B30: the step is Start the cluster, kluster.up,
	// served under the kluster host action, not a command in a shell
	a := got.Deployments[0].Access
	if strings.Contains(a.ServicesError, "flai kluster up") {
		t.Errorf("no kubeconfig names no command to run in a shell: %q", a.ServicesError)
	}
	if want := []ServedAction{{Action: actions.StartCluster(), HostAction: ActionKluster, Enabled: true}}; !reflect.DeepEqual(a.ServicesActions, want) {
		t.Errorf("no kubeconfig carries Start the cluster, served: %+v, want %+v", a.ServicesActions, want)
	}
	on = false
	if e := ask(t, klusterHost(&on, &journal, nil), p, "kluster.deployments", `{}`, &got); e != nil {
		t.Fatal(e)
	}
	if acts := got.Deployments[0].Access.ServicesActions; len(acts) != 1 || acts[0].Method != "kluster.up" || acts[0].HostAction != ActionKluster || acts[0].Enabled {
		t.Errorf("with the kluster host action off, Start the cluster is served disabled: %+v", acts)
	}
}

func TestKlusterDeploymentsWithNoBlockNamesTheBlockToAdd(t *testing.T) {
	on, journal := true, []Entry{}
	p := quayside(t, false, &fakeCluster{name: "harbour"})
	for _, d := range []string{"wip/kanban/epics", "wip/kanban/stories", "wip/kanban/tasks"} {
		_ = os.MkdirAll(filepath.Join(p.Root, d), 0o755)
	}
	var got KlusterDeployments
	if e := ask(t, klusterHost(&on, &journal, nil), p, "kluster.deployments", `{}`, &got); e != nil {
		t.Fatal(e)
	}
	if got.Block || got.NoBlock != kluster.ErrNoBlock.Error() || len(got.Deployments) != 0 {
		t.Errorf("no block: %+v", got)
	}
}

func TestKlusterDeploymentWritesAreRefusedWhileTheActionIsOff(t *testing.T) {
	on, journal := false, []Entry{}
	c := &fakeCluster{name: "harbour"}
	p, _ := berth(t, c)
	jobs := NewKlusterJobs(context.Background(), KlusterJobsOptions{})
	host := klusterHost(&on, &journal, jobs)
	for i, call := range []struct{ method, params string }{
		{"kluster.deploy", `{"story":"S-0001","request_id":"req-00000001"}`},
		{"kluster.teardown", `{"story":"S-0001","request_id":"req-00000002"}`},
		{"kluster.promote", reqID(3)},
		{"kluster.checks", `{"story":"S-0001","request_id":"req-00000004"}`},
	} {
		e := ask(t, host, p, call.method, call.params, nil)
		if e == nil || e.Code != Disabled || !strings.Contains(e.Message, "flai serve enable kluster") {
			t.Errorf("%d %s with the action off: %+v", i, call.method, e)
		}
	}
	jobs.Wait()
	if got := c.called(); len(got) != 0 {
		t.Errorf("nothing runs while the action is off: %v", got)
	}
	if len(journal) != 4 || journal[0].Outcome != "disabled" || journal[0].Action != ActionKluster {
		t.Errorf("each refusal is journalled as disabled: %+v", journal)
	}
}

func TestKlusterDeployStartsTheStorysDeployFromItsWorktreeAtItsHead(t *testing.T) {
	on, journal := true, []Entry{}
	c := &fakeCluster{name: "harbour", release: make(chan struct{})}
	p, heads := berth(t, c)
	jobs := NewKlusterJobs(context.Background(), KlusterJobsOptions{Now: func() time.Time { return t0 }})
	host := klusterHost(&on, &journal, jobs)
	// a story in review's deploy runs here, as it did before S-0663
	asked := fakeAsk(t, kluster.Answer{}, errors.New("a story in review's deploy is not asked of flai serve"))

	var w struct {
		Data KlusterJob `json:"data"`
	}
	if e := ask(t, host, p, "kluster.deploy", `{"story":"s-1","request_id":"req-00000001"}`, &w); e != nil {
		t.Fatal(e)
	}
	want := KlusterJob{Action: "deploy", Cluster: "harbour", Story: "S-0001", Namespace: "s-0001", StartedAt: "2026-09-20T08:00:00Z", Log: ".flai-cache/kluster/deploy.log", Logs: ".flai-cache/kluster/logs/s-0001"}
	if w.Data != want {
		t.Errorf("kluster.deploy answers the job it started: %+v, want %+v", w.Data, want)
	}
	if len(journal) != 1 || journal[0].Outcome != "done" || !strings.Contains(journal[0].Detail, "started kluster deploy of S-0001 in the namespace s-0001") {
		t.Errorf("the start is journalled: %+v", journal)
	}

	// while it runs, the list shows it, with its progress so far
	var mid KlusterDeployments
	for range 200 {
		if e := ask(t, host, p, "kluster.deployments", `{}`, &mid); e != nil {
			t.Fatal(e)
		}
		if mid.Running != nil && mid.Running.LogTail != "" {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if mid.Running == nil || mid.Running.Action != "deploy" || mid.Running.Story != "S-0001" || mid.Running.LogTail != "kluster deploy of harbour\n" || mid.Last != nil {
		t.Errorf("the list while the deploy runs: %+v %+v", mid.Running, mid.Last)
	}
	var st KlusterStatus
	if e := ask(t, host, p, "kluster.status", `{}`, &st); e != nil {
		t.Fatal(e)
	}
	if st.Last != nil {
		t.Errorf("a deploy is not the last up or down: %+v", st.Last)
	}

	// every other job is refused while it runs
	recordAt(t, p.Root, kluster.Record{Story: "S-0001", Namespace: "s-0001", Commit: strings.Repeat("b", 40), StartedAt: t0, Outcome: kluster.OutcomeRunning, Steps: []kluster.Step{}})
	for i, call := range []struct{ method, params string }{
		{"kluster.teardown", `{"story":"S-0001","request_id":"req-00000002"}`},
		{"kluster.promote", reqID(3)},
		{"kluster.up", reqID(4)},
	} {
		e := ask(t, host, p, call.method, call.params, nil)
		if e == nil || e.Code != Rule || !strings.Contains(e.Message, "kluster deploy of the cluster harbour runs since 2026-09-20T08:00:00Z") {
			t.Errorf("%d %s while the deploy runs: %+v", i, call.method, e)
		}
	}

	close(c.release)
	jobs.Wait()
	if got := c.called(); len(got) != 1 || got[0] != "deploy S-0001 review "+filepath.Join(p.Root, ".flai-cache", "worktrees", "S-0001")+" "+heads["refs/heads/story/S-0001"] {
		t.Errorf("the deploy ran as flai kluster deploy runs it: %v", got)
	}
	var end KlusterDeployments
	if e := ask(t, host, p, "kluster.deployments", `{}`, &end); e != nil {
		t.Fatal(e)
	}
	if end.Running != nil || end.Last == nil || end.Last.Outcome != "done" || end.Last.Action != "deploy" {
		t.Errorf("the list once the deploy ended: %+v %+v", end.Running, end.Last)
	}
	if got := asked(); len(got) != 0 {
		t.Errorf("nothing was asked of flai serve: %+v", got)
	}
}

func TestKlusterDeployRefusesWhatFlaiKlusterDeployRefuses(t *testing.T) {
	on, journal := true, []Entry{}
	c := &fakeCluster{name: "harbour"}
	p, _ := berth(t, c)
	jobs := NewKlusterJobs(context.Background(), KlusterJobsOptions{})
	host := klusterHost(&on, &journal, jobs)
	cases := []struct{ params, want string }{
		{`{"story":"S-0003","request_id":"req-00000001"}`, "S-0003 is backlog, and flai deploys only a story in progress or in review"},
		{`{"story":"S-0002","request_id":"req-00000002"}`, "S-0002 has no worktree at .flai-cache/worktrees/S-0002 to build and deploy from; open it with flai stream open S-0002"},
	}
	for _, tc := range cases {
		e := ask(t, host, p, "kluster.deploy", tc.params, nil)
		if e == nil || e.Code != Rule || !strings.Contains(e.Message, tc.want) {
			t.Errorf("%s: %+v", tc.params, e)
		}
	}
	if e := ask(t, host, p, "kluster.deploy", `{"story":"E-0001","request_id":"req-00000003"}`, nil); e == nil || e.Code != channel.CodeInvalidParams {
		t.Errorf("an epic's ID: %+v", e)
	}
	c.readyErr = errors.New("the cluster harbour has no kubeconfig at " + kluster.KubeconfigPath(p.Root) + "; bring it up with flai kluster up, then run this again")
	if e := ask(t, host, p, "kluster.deploy", `{"story":"S-0001","request_id":"req-00000004"}`, nil); e == nil || e.Code != Rule || e.Message != "the cluster harbour has no kubeconfig at .flai-cache/kluster/kubeconfig; bring it up with flai kluster up, then run this again" {
		t.Errorf("no kubeconfig: %+v", e)
	}
	jobs.Wait()
	if got := c.called(); len(got) != 0 {
		t.Errorf("nothing ran: %v", got)
	}
}

func TestKlusterDeploymentWritesAreRefusedByAFlaiThatRunsNoJobs(t *testing.T) {
	on, journal := true, []Entry{}
	p, _ := berth(t, &fakeCluster{name: "harbour"})
	ownRefusalNotServe(t, "a promotion with no jobs here", ask(t, klusterHost(&on, &journal, nil), p, "kluster.promote", reqID(1), nil), "this flai runs no kluster jobs: ")
	ownRefusalNotServe(t, "a deploy with no jobs here", ask(t, klusterHost(&on, &journal, nil), p, "kluster.deploy", `{"story":"S-0001","request_id":"req-00000002"}`, nil), "this flai runs no kluster jobs: ")
}

func TestKlusterTeardownStartsOnlyForARecordedDeployment(t *testing.T) {
	on, journal := true, []Entry{}
	c := &fakeCluster{name: "harbour"}
	p, _ := berth(t, c)
	jobs := NewKlusterJobs(context.Background(), KlusterJobsOptions{})
	host := klusterHost(&on, &journal, jobs)
	if e := ask(t, host, p, "kluster.teardown", `{"story":"S-0002","request_id":"req-00000001"}`, nil); e == nil || e.Code != Rule || e.Message != "S-0002 has no deployment recorded; nothing to tear down" {
		t.Errorf("no record: %+v", e)
	}
	recordAt(t, p.Root, kluster.Record{Story: "S-0001", Namespace: "s-0001", Commit: strings.Repeat("b", 40), StartedAt: t0, Outcome: kluster.OutcomePassed, Steps: passedSteps(kluster.StepDeploy)})
	var w struct {
		Data KlusterJob `json:"data"`
	}
	if e := ask(t, host, p, "kluster.teardown", `{"story":"S-0001","request_id":"req-00000002"}`, &w); e != nil {
		t.Fatal(e)
	}
	if w.Data.Action != "teardown" || w.Data.Story != "S-0001" || w.Data.Namespace != "s-0001" || w.Data.Log != ".flai-cache/kluster/teardown.log" {
		t.Errorf("kluster.teardown answers the job it started: %+v", w.Data)
	}
	jobs.Wait()
	if got := c.called(); len(got) != 1 || got[0] != "teardown S-0001 "+filepath.Join(p.Root, ".flai-cache", "worktrees", "S-0001") {
		t.Errorf("the teardown ran in the story's worktree: %v", got)
	}
}

// fakeAsk answers every request asked of flai serve's kluster pass with a
// and err, and keeps what was asked.
func fakeAsk(t *testing.T, a kluster.Answer, err error) func() []kluster.Request {
	t.Helper()
	was := klusterAsk
	t.Cleanup(func() { klusterAsk = was })
	var mu sync.Mutex
	var asked []kluster.Request
	klusterAsk = func(_ context.Context, _ string, req kluster.Request, _ kluster.Wait) (kluster.Answer, error) {
		mu.Lock()
		defer mu.Unlock()
		asked = append(asked, req)
		return a, err
	}
	return func() []kluster.Request {
		mu.Lock()
		defer mu.Unlock()
		return slices.Clone(asked)
	}
}

// servesRequests stands in for flai serve's kluster pass, taking each
// request under root's .flai-cache/kluster/requests as kluster.Ask writes it
// and answering it with answer, and keeps what it took.
func servesRequests(t *testing.T, root string, answer func(kluster.Request) kluster.Answer) func() []kluster.Request {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	var mu sync.Mutex
	var took []kluster.Request
	done := make(chan struct{})
	go func() {
		defer close(done)
		for ctx.Err() == nil {
			pending, _ := kluster.Pending(root)
			for _, f := range pending {
				req, ok, err := kluster.Take(root, f.Story, f.Kind)
				if err != nil || !ok {
					continue
				}
				mu.Lock()
				took = append(took, req)
				mu.Unlock()
				if err := kluster.WriteAnswer(root, answer(req)); err != nil {
					t.Error(err)
				}
			}
			select {
			case <-ctx.Done():
			case <-time.After(10 * time.Millisecond):
			}
		}
	}()
	t.Cleanup(func() { cancel(); <-done })
	return func() []kluster.Request {
		mu.Lock()
		defer mu.Unlock()
		return slices.Clone(took)
	}
}

// capstanAt adds to berth's project S-0004 Capstan, in progress, with a
// worktree at head, its branch's head, and answers its ID and head.
func capstanAt(t *testing.T, p channel.Project, heads map[string]string) (string, string) {
	t.Helper()
	id := inProgress(t, p.Root, "Capstan")
	repo, err := workitem.Open(p.Root)
	if err != nil {
		t.Fatal(err)
	}
	wt := repo.WorktreePath(id)
	if err := os.MkdirAll(wt, 0o755); err != nil {
		t.Fatal(err)
	}
	head := strings.Repeat("d", 40)
	heads["refs/heads/story/"+id], heads[wt] = head, head
	return id, head
}

// holdKlusterLock holds the project's kluster lock for j, as a job flai
// kluster runs in a shell does, until the test ends.
func holdKlusterLock(t *testing.T, root string, j kluster.Job) {
	t.Helper()
	data, err := json.Marshal(j)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(kluster.Dir(root), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(kluster.Dir(root), "job.json"), data, 0o644); err != nil {
		t.Fatal(err)
	}
	unlock, err := filelock.Lock(filepath.Join(kluster.Dir(root), "job.lock"), time.Second)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(unlock)
}

// klusterChecksHost is klusterHost with the checks host action on when
// checks says so.
func klusterChecksHost(on, checks *bool, journal *[]Entry, jobs *KlusterJobs) Host {
	h := klusterHost(on, journal, jobs)
	h.Enabled = func(action, _ string) bool {
		return (*on && action == ActionKluster) || (*checks && action == ActionChecks)
	}
	return h
}

// S-0663: the operator's deploy of a story in progress is asked of flai
// serve's kluster pass, as its agent's is (S-0660), naming the operator as
// who asks, and is answered at once with the job queued, or the story's job
// that waits or runs; nothing runs here, and kluster's lock held by another
// job does not refuse it, since it waits in the pass's queue.
func TestKlusterDeployOfAStoryInProgressIsAskedOfFlaiServeAsTheOperator(t *testing.T) {
	on, journal := true, []Entry{}
	c := &fakeCluster{name: "harbour"}
	p, heads := berth(t, c)
	id, _ := capstanAt(t, p, heads)
	holdKlusterLock(t, p.Root, kluster.Job{Kind: KlusterDeploy, Story: "S-0001", Namespace: "s-0001", StartedAt: t0})
	jobs := NewKlusterJobs(context.Background(), KlusterJobsOptions{Now: func() time.Time { return t0 }})
	host := klusterHost(&on, &journal, jobs)
	n := 0
	took := servesRequests(t, p.Root, func(r kluster.Request) kluster.Answer {
		n++
		return kluster.Answer{Job: kluster.JobID(r.Story, r.Kind, t0), Kind: r.Kind, Story: r.Story, Ahead: 1, Started: n == 1, Log: kluster.LogDir(p.Root, "s-0004")}
	})

	var w struct {
		Data KlusterAsked `json:"data"`
	}
	if e := ask(t, host, p, "kluster.deploy", `{"story":"`+id+`","request_id":"req-00000001"}`, &w); e != nil {
		t.Fatal(e)
	}
	want := KlusterAsked{KlusterJob: KlusterJob{Action: "deploy", Cluster: "harbour", Story: id, Namespace: "s-0004", StartedAt: "2026-09-20T08:00:00Z", Log: ".flai-cache/kluster/logs/s-0004", Logs: ".flai-cache/kluster/logs/s-0004"},
		Job: id + "-deploy-20260920T080000Z", Ahead: 1, Queued: true, AskedBy: "olive"}
	if w.Data != want {
		t.Errorf("kluster.deploy answers the job flai serve queued: %+v, want %+v", w.Data, want)
	}
	if got := took(); len(got) != 1 || got[0] != (kluster.Request{Story: id, Kind: kluster.KindDeploy, By: "olive", At: t0}) {
		t.Errorf("the request names the operator as who asks: %+v", got)
	}
	if len(journal) != 1 || journal[0].Outcome != "done" || journal[0].Detail != "kluster deploy of "+id+" in the namespace s-0004, asked by olive: queued in flai serve's kluster queue as "+id+"-deploy-20260920T080000Z with 1 ahead, its output in .flai-cache/kluster/logs/s-0004" {
		t.Errorf("the request is journalled: %+v", journal)
	}

	// asked again while it waits: the story's job is answered, not queued
	var raw map[string]any
	if e := ask(t, host, p, "kluster.deploy", `{"story":"`+id+`","request_id":"req-00000002"}`, &raw); e != nil {
		t.Fatal(e)
	}
	data, _ := raw["data"].(map[string]any)
	for _, k := range []string{"action", "cluster", "story", "namespace", "started_at", "log", "logs", "job", "ahead", "queued", "asked_by"} {
		if _, ok := data[k]; !ok {
			t.Errorf("the answer has %s: %v", k, data)
		}
	}
	if data["queued"] != false || data["job"] != id+"-deploy-20260920T080000Z" {
		t.Errorf("the story's job that waits: %v", data)
	}
	if len(journal) != 2 || !strings.Contains(journal[1].Detail, "answered with "+id+"'s job "+id+"-deploy-20260920T080000Z, which waits or runs") {
		t.Errorf("the second request is journalled: %+v", journal)
	}

	// a story in review's deploy is still refused while the lock is held
	if e := ask(t, host, p, "kluster.deploy", `{"story":"S-0001","request_id":"req-00000003"}`, nil); e == nil || e.Code != Rule || !strings.Contains(e.Message, "kluster deploy of S-0001 in the namespace s-0001 runs since 2026-09-20T08:00:00Z") {
		t.Errorf("a review deploy while kluster's lock is held: %+v", e)
	}
	jobs.Wait()
	if got := c.called(); len(got) != 0 {
		t.Errorf("nothing ran here: %v", got)
	}
}

// S-0663, S-0660: flai serve refuses the operator's deploy of a story in
// progress with no namespace over kluster.agent_namespaces, in its own
// sentence, which kluster.deploy answers as a rule; nothing is queued.
func TestKlusterDeployOfAStoryInProgressOverTheLimitIsRefusedInFlaiServesWords(t *testing.T) {
	on, journal := true, []Entry{}
	c := &fakeCluster{name: "harbour"}
	p, heads := berth(t, c)
	id, _ := capstanAt(t, p, heads)
	reason := id + " has no namespace yet, and 1 story in progress hold one already, the most kluster.agent_namespaces allows (1): S-0005, deployed at eeeeeeeeeeee, started 2026-09-20T08:00:00Z. A namespace frees only when its story is accepted, cancelled, moved back to ready or backlog, or torn down, so nothing is queued"
	asked := fakeAsk(t, kluster.Answer{Kind: kluster.KindDeploy, Story: id, Reason: reason}, nil)
	host := klusterHost(&on, &journal, NewKlusterJobs(context.Background(), KlusterJobsOptions{Now: func() time.Time { return t0 }}))
	e := ask(t, host, p, "kluster.deploy", `{"story":"`+id+`","request_id":"req-00000001"}`, nil)
	if e == nil || e.Code != Rule || e.Message != reason {
		t.Errorf("over the limit: %+v", e)
	}
	if got := asked(); len(got) != 1 || got[0].By != "olive" || got[0].Kind != kluster.KindDeploy {
		t.Errorf("the request flai serve refused names the operator: %+v", got)
	}
	if len(journal) != 1 || journal[0].Outcome != "failed" || journal[0].Detail != reason {
		t.Errorf("the refusal is journalled: %+v", journal)
	}
	if got := c.called(); len(got) != 0 {
		t.Errorf("nothing ran: %v", got)
	}
}

// ADR-0335 §4: a deploy or checks request flai serve holds until it has
// restarted on a newer flai is answered held with its reason, its paths
// relative to the project, queuing nothing, and journalled as held, not
// refused.
func TestKlusterDeployAndChecksAnswerARequestFlaiServeHolds(t *testing.T) {
	on, checks, journal := true, true, []Entry{}
	c := &fakeCluster{name: "harbour"}
	p, heads := berth(t, c)
	id, head := capstanAt(t, p, heads)
	recordAt(t, p.Root, kluster.Record{Story: id, Namespace: "s-0004", Commit: head, StartedAt: t0, Outcome: kluster.OutcomePassed, Steps: passedSteps(kluster.StepDeploy)})
	why := "flai serve upgrades to flai 1.116.0 once the jobs it runs end, at most 45 minutes from now, so it holds " + id + "'s kluster deploy and queues it once it has restarted on it"
	asked := fakeAsk(t, kluster.Answer{Story: id, Held: true, Reason: why}, nil)
	host := klusterChecksHost(&on, &checks, &journal, NewKlusterJobs(context.Background(), KlusterJobsOptions{Now: func() time.Time { return t0 }}))
	for i, method := range []string{"kluster.deploy", "kluster.checks"} {
		var w struct {
			Data KlusterAsked `json:"data"`
		}
		if e := ask(t, host, p, method, fmt.Sprintf(`{"story":"%s","request_id":"req-0000000%d"}`, id, i+1), &w); e != nil {
			t.Fatalf("%s: a held request: %+v", method, e)
		}
		if !w.Data.Held || w.Data.Reason != why || w.Data.Queued || w.Data.Job != "" || w.Data.AskedBy != "olive" {
			t.Errorf("%s answers held: %+v", method, w.Data)
		}
		if len(journal) != i+1 || journal[i].Outcome != "done" || !strings.Contains(journal[i].Detail, "held by flai serve until it has restarted: "+why) {
			t.Errorf("%s: the held request is journalled: %+v", method, journal)
		}
	}
	if got := asked(); len(got) != 2 || got[0].Kind != kluster.KindDeploy || got[1].Kind != kluster.KindChecks {
		t.Errorf("both were asked of flai serve: %+v", got)
	}
	if got := c.called(); len(got) != 0 {
		t.Errorf("nothing ran here: %v", got)
	}
}

// S-0663: kluster.checks asks flai serve's kluster pass for a checks run
// against a story in progress's namespace deployed at its head (S-0661),
// naming the operator as who asks, and answers the run at once.
func TestKlusterChecksOfAStoryInProgressIsAskedOfFlaiServeAsTheOperator(t *testing.T) {
	on, checks, journal := true, true, []Entry{}
	c := &fakeCluster{name: "harbour"}
	p, heads := berth(t, c)
	id, head := capstanAt(t, p, heads)
	recordAt(t, p.Root, kluster.Record{Story: id, Namespace: "s-0004", Commit: head, StartedAt: t0, Outcome: kluster.OutcomePassed, Steps: passedSteps(kluster.StepDeploy)})
	checksDir := filepath.Join(p.Root, ".flai-cache", "serve", "checks")
	took := servesRequests(t, p.Root, func(r kluster.Request) kluster.Answer {
		return kluster.Answer{Job: kluster.JobID(r.Story, r.Kind, t0), Kind: r.Kind, Story: r.Story, Started: true, Log: checksDir}
	})
	host := klusterChecksHost(&on, &checks, &journal, NewKlusterJobs(context.Background(), KlusterJobsOptions{Now: func() time.Time { return t0 }}))
	var w struct {
		Data KlusterAsked `json:"data"`
	}
	if e := ask(t, host, p, "kluster.checks", `{"story":"`+strings.ToLower(id)+`","request_id":"req-00000001"}`, &w); e != nil {
		t.Fatal(e)
	}
	want := KlusterAsked{KlusterJob: KlusterJob{Action: "checks", Cluster: "harbour", Story: id, Namespace: "s-0004", StartedAt: "2026-09-20T08:00:00Z", Log: ".flai-cache/serve/checks", Logs: ".flai-cache/kluster/logs/s-0004"},
		Job: id + "-checks-20260920T080000Z", Queued: true, AskedBy: "olive"}
	if w.Data != want {
		t.Errorf("kluster.checks answers the run flai serve queued: %+v, want %+v", w.Data, want)
	}
	if got := took(); len(got) != 1 || got[0] != (kluster.Request{Story: id, Kind: kluster.KindChecks, By: "olive", At: t0}) {
		t.Errorf("the checks request names the operator as who asks: %+v", got)
	}
	if len(journal) != 1 || journal[0].Action != ActionKluster || journal[0].Method != "kluster.checks" || journal[0].Outcome != "done" ||
		!strings.Contains(journal[0].Detail, "kluster checks of "+id+" in the namespace s-0004, asked by olive: queued in flai serve's kluster queue as "+id+"-checks-20260920T080000Z") {
		t.Errorf("the request is journalled under the kluster action: %+v", journal)
	}
	if got := c.called(); len(got) != 0 {
		t.Errorf("nothing ran here: %v", got)
	}
}

// I-0448: kluster.checks answered with the story's deploy that waits or runs
// names the deploy as the job's kind and the checks runs' log folder as its
// output, and the journal says the checks run as the deploy's tail.
func TestKlusterChecksAnsweredWithTheStorysDeployNamesTheDeploy(t *testing.T) {
	on, checks, journal := true, true, []Entry{}
	c := &fakeCluster{name: "harbour"}
	p, heads := berth(t, c)
	id, head := capstanAt(t, p, heads)
	recordAt(t, p.Root, kluster.Record{Story: id, Namespace: "s-0004", Commit: head, StartedAt: t0, Outcome: kluster.OutcomePassed, Steps: passedSteps(kluster.StepDeploy)})
	checksDir := filepath.Join(p.Root, ".flai-cache", "serve", "checks")
	deploy := kluster.JobID(id, kluster.KindDeploy, t0)
	servesRequests(t, p.Root, func(r kluster.Request) kluster.Answer {
		return kluster.Answer{Job: deploy, JobKind: kluster.KindDeploy, Kind: r.Kind, Story: r.Story, Log: checksDir}
	})
	host := klusterChecksHost(&on, &checks, &journal, NewKlusterJobs(context.Background(), KlusterJobsOptions{Now: func() time.Time { return t0 }}))
	var w struct {
		Data KlusterAsked `json:"data"`
	}
	if e := ask(t, host, p, "kluster.checks", `{"story":"`+id+`","request_id":"req-00000001"}`, &w); e != nil {
		t.Fatal(e)
	}
	want := KlusterAsked{KlusterJob: KlusterJob{Action: "checks", Cluster: "harbour", Story: id, Namespace: "s-0004", StartedAt: "2026-09-20T08:00:00Z", Log: ".flai-cache/serve/checks", Logs: ".flai-cache/kluster/logs/s-0004"},
		Job: deploy, JobKind: "deploy", AskedBy: "olive"}
	if w.Data != want {
		t.Errorf("kluster.checks answers the story's deploy: %+v, want %+v", w.Data, want)
	}
	detail := "kluster checks of " + id + " in the namespace s-0004, asked by olive: answered with " + id + "'s deploy job " + deploy + ", which waits or runs, with 0 ahead, whose checks run as its tail, its output in .flai-cache/serve/checks"
	if len(journal) != 1 || journal[0].Outcome != "done" || journal[0].Detail != detail {
		t.Errorf("the journal names the deploy: %+v, want %q", journal, detail)
	}
}

// S-0663: kluster.checks refuses in kluster.deploy's order: the kluster host
// action off, a story that is not an ID, a flai that runs no kluster jobs, no
// kluster: block, the namespace not deployed at the story branch's head with
// a deploy that passed, then the checks host action off; flai serve refuses
// the rest, such as no checks named, in its own words. Only what flai serve
// refuses is asked of it.
func TestKlusterChecksRefusesInKlusterDeploysOrder(t *testing.T) {
	on, checks, journal := true, false, []Entry{}
	c := &fakeCluster{name: "harbour"}
	p, heads := berth(t, c)
	id, head := capstanAt(t, p, heads)
	noChecks := "no checks are named for this project: naming them with flai serve checks set, or checks: in the manifest, is the operator's, so flai serve runs no checks against " + id + "'s namespace"
	asked := fakeAsk(t, kluster.Answer{Kind: kluster.KindChecks, Story: id, Reason: noChecks}, nil)
	jobs := NewKlusterJobs(context.Background(), KlusterJobsOptions{Now: func() time.Time { return t0 }})
	host := klusterChecksHost(&on, &checks, &journal, jobs)
	checksOf := func(story string, n int) *channel.Error {
		return ask(t, host, p, "kluster.checks", fmt.Sprintf(`{"story":%q,"request_id":"req-%08d"}`, story, n), nil)
	}
	rule := func(what string, e *channel.Error, want ...string) {
		t.Helper()
		if e == nil || e.Code != Rule {
			t.Errorf("%s: %+v", what, e)
			return
		}
		for _, w := range want {
			if !strings.Contains(e.Message, w) {
				t.Errorf("%s says %q: %q", what, w, e.Message)
			}
		}
	}

	// the kluster action off comes first, before anything is read
	on = false
	if e := checksOf(id, 1); e == nil || e.Code != Disabled || !strings.Contains(e.Message, "flai serve enable kluster") {
		t.Errorf("the kluster action off: %+v", e)
	}
	on = true
	if e := checksOf("E-0001", 2); e == nil || e.Code != channel.CodeInvalidParams || !strings.Contains(e.Message, "is not a story's ID") {
		t.Errorf("an epic's ID: %+v", e)
	}
	none := klusterChecksHost(&on, &checks, &journal, nil)
	noJobs := ask(t, none, p, "kluster.checks", `{"story":"`+id+`","request_id":"req-00000003"}`, nil)
	rule("no kluster jobs", noJobs, "this flai runs no kluster jobs", "runs a checks run against a story's namespace")
	ownRefusalNotServe(t, "no kluster jobs", noJobs, "this flai runs no kluster jobs: ")
	bare := quayside(t, false, c)
	rule("no block", ask(t, host, bare, "kluster.checks", `{"story":"`+id+`","request_id":"req-00000004"}`, nil), kluster.ErrNoBlock.Error())

	// nothing deployed at the head to check, which comes before the checks action
	deployFirst := "so " + id + "'s checks have nothing deployed at its head to run against and nothing is queued: deploy it first, with kluster.deploy or flai kluster deploy " + id
	rule("never deployed", checksOf(id, 5), id+"'s namespace s-0004 was never deployed: it has no record", deployFirst)
	recordAt(t, p.Root, kluster.Record{Story: id, Namespace: "s-0004", Commit: head, StartedAt: t0, Outcome: kluster.OutcomeFailed, Steps: []kluster.Step{}})
	rule("its deploy failed", checksOf(id, 6), "the last deploy of "+id+"'s namespace s-0004, at dddddddddddd, ended failed, not passed", deployFirst)
	recordAt(t, p.Root, kluster.Record{Story: id, Namespace: "s-0004", Commit: strings.Repeat("e", 40), StartedAt: t0, Outcome: kluster.OutcomePassed, Steps: []kluster.Step{}})
	rule("deployed at another commit", checksOf(id, 7), id+"'s namespace s-0004 was deployed at eeeeeeeeeeee, not at the story branch's head dddddddddddd", deployFirst)
	delete(heads, "refs/heads/story/"+id)
	rule("no branch", checksOf(id, 8), id+" has no branch story/"+id+" whose head its namespace s-0004 could be deployed at", deployFirst)
	heads["refs/heads/story/"+id] = head
	recordAt(t, p.Root, kluster.Record{Story: id, Namespace: "s-0004", Commit: head, StartedAt: t0, Outcome: kluster.OutcomePassed, Steps: []kluster.Step{}})

	// deployed at its head: the checks action off, then flai serve's refusals
	off := checksOf(id, 9)
	rule("the checks action off", off, "the checks host action is off for this project, so flai serve runs no checks against "+id+"'s namespace s-0004", "flai serve enable checks")
	// S-1035, inventory row B32: it carries Turn on checks, settings.action,
	// served under the settings host action, off here
	if acts := ownRefusalActions(t, off); !reflect.DeepEqual(acts, []ServedAction{{Action: actions.TurnOn(ActionChecks), HostAction: ActionSettings}}) {
		t.Errorf("the checks action off carries Turn on checks: %+v", acts)
	}
	if got := asked(); len(got) != 0 {
		t.Errorf("nothing was asked of flai serve while hostapi refused: %+v", got)
	}
	checks = true
	if e := checksOf(id, 10); e == nil || e.Code != Rule || e.Message != noChecks {
		t.Errorf("no checks named, in flai serve's words: %+v", e)
	}
	if got := asked(); len(got) != 1 || got[0].By != "olive" || got[0].Kind != kluster.KindChecks || got[0].Story != id {
		t.Errorf("the request flai serve refused: %+v", got)
	}
	fakeAsk(t, kluster.Answer{}, fmt.Errorf("flai serve did not take the request for %s's checks within 10s, so nothing is queued: %w", id, kluster.ErrServeNotTaking))
	rule("flai serve not taking it", checksOf(id, 11), "flai serve's kluster pass did not take the request for "+id+"'s checks in time, so nothing is queued")
	jobs.Wait()
	if got := c.called(); len(got) != 0 {
		t.Errorf("nothing ran: %v", got)
	}
}

// S-0663: the operator tears down a story in progress's namespace from the
// page as one in review's: here, in its worktree, with no request.
func TestKlusterTeardownOfAStoryInProgressStartsInItsWorktree(t *testing.T) {
	on, journal := true, []Entry{}
	c := &fakeCluster{name: "harbour"}
	p, heads := berth(t, c)
	id, head := capstanAt(t, p, heads)
	recordAt(t, p.Root, kluster.Record{Story: id, Namespace: "s-0004", Commit: head, StartedAt: t0, Outcome: kluster.OutcomePassed, Steps: passedSteps(kluster.StepDeploy), AskedBy: "agent-" + id})
	asked := fakeAsk(t, kluster.Answer{}, errors.New("a teardown is not asked of flai serve"))
	jobs := NewKlusterJobs(context.Background(), KlusterJobsOptions{Now: func() time.Time { return t0 }})
	host := klusterHost(&on, &journal, jobs)
	var w struct {
		Data KlusterJob `json:"data"`
	}
	if e := ask(t, host, p, "kluster.teardown", `{"story":"`+id+`","request_id":"req-00000001"}`, &w); e != nil {
		t.Fatal(e)
	}
	want := KlusterJob{Action: "teardown", Cluster: "harbour", Story: id, Namespace: "s-0004", StartedAt: "2026-09-20T08:00:00Z", Log: ".flai-cache/kluster/teardown.log", Logs: ".flai-cache/kluster/logs/s-0004"}
	if w.Data != want {
		t.Errorf("kluster.teardown answers the job it started: %+v, want %+v", w.Data, want)
	}
	jobs.Wait()
	if got := c.called(); len(got) != 1 || got[0] != "teardown "+id+" "+filepath.Join(p.Root, ".flai-cache", "worktrees", id) {
		t.Errorf("the teardown ran in the story's worktree: %v", got)
	}
	if got := asked(); len(got) != 0 {
		t.Errorf("nothing was asked of flai serve: %+v", got)
	}
	if len(journal) != 1 || journal[0].Outcome != "done" || !strings.Contains(journal[0].Detail, "started kluster teardown of "+id+" in the namespace s-0004") {
		t.Errorf("the teardown is journalled: %+v", journal)
	}
}

func TestKlusterPromoteStartsMainsDeployIntoTheDefaultNamespace(t *testing.T) {
	on, journal := true, []Entry{}
	c := &fakeCluster{name: "harbour"}
	p, _ := berth(t, c)
	c.deployErr = errors.New("the deploy step for the namespace harbour failed with exit code 2; read its log " + kluster.LogPath(p.Root, "harbour", "deploy"))
	jobs := NewKlusterJobs(context.Background(), KlusterJobsOptions{})
	host := klusterHost(&on, &journal, jobs)
	var w struct {
		Data KlusterJob `json:"data"`
	}
	if e := ask(t, host, p, "kluster.promote", reqID(1), &w); e != nil {
		t.Fatal(e)
	}
	if w.Data.Action != "promote" || w.Data.Story != "" || w.Data.Namespace != "harbour" || w.Data.Logs != ".flai-cache/kluster/logs/harbour" {
		t.Errorf("kluster.promote answers the job it started: %+v", w.Data)
	}
	jobs.Wait()
	if got := c.called(); len(got) != 1 || got[0] != "promote main" {
		t.Errorf("main was promoted: %v", got)
	}
	var end KlusterDeployments
	if e := ask(t, host, p, "kluster.deployments", `{}`, &end); e != nil {
		t.Fatal(e)
	}
	if end.Last == nil || end.Last.Outcome != "failed" || end.Last.Error != "the deploy step for the namespace harbour failed with exit code 2; read its log .flai-cache/kluster/logs/harbour/deploy.log" {
		t.Errorf("the failed promotion, its error from the root: %+v", end.Last)
	}
}

func TestParseServicesReadsKubectlsJSON(t *testing.T) {
	got, err := parseServices([]byte(`{"items":[{"metadata":{"name":"web","namespace":"s-0001"},"spec":{"ports":[{"name":"http","port":8080,"protocol":"TCP","targetPort":3000}]}},{"metadata":{"name":"headless","namespace":"s-0001"},"spec":{}}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Name != "web" || got[0].Namespace != "s-0001" || len(got[0].Ports) != 1 || got[0].Ports[0] != (KlusterPort{Name: "http", Port: 8080, Protocol: "TCP"}) || got[1].Ports == nil {
		t.Errorf("services: %+v", got)
	}
	a := klusterAccess("k3d-harbour", "s-0001", got, "")
	if len(a.Services) != 2 || a.Services[1].PortForward != "" || a.Services[0].PortForward == "" {
		t.Errorf("a service with no port has no port-forward: %+v", a.Services)
	}
	if _, err := parseServices([]byte("no")); err == nil {
		t.Error("JSON that is not kubectl's is an error")
	}
}

// setupProject is a project named Harbour whose manifest ends with block,
// with files written under its root, and c as its cluster for the test's
// length; the host's tools are found at /usr/bin unless missing names them.
func setupProject(t *testing.T, block string, files map[string]string, c *fakeCluster, missing ...string) channel.Project {
	t.Helper()
	p := quayside(t, false, c)
	m := "version: 1\nname: Harbour\nkey: harbour\nowner: olive\nlayout:\n  design: design\n  docs: docs\n  wip: wip\n" + block
	files[manifest.File] = m
	for rel, text := range files {
		path := filepath.Join(p.Root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	was := klusterLookPath
	t.Cleanup(func() { klusterLookPath = was })
	klusterLookPath = func(name string) (string, error) {
		if slices.Contains(missing, name) {
			return "", errors.New("not found")
		}
		return "/usr/bin/" + name, nil
	}
	return p
}

// setupHost is a host whose kluster and settings actions are on as they say.
func setupHost(kluster, settings bool) Host {
	return Host{Enabled: func(action, _ string) bool {
		return (action == ActionKluster && kluster) || (action == ActionSettings && settings)
	}}
}

// settingKeys are the keys of values, in order.
func settingKeys(values []manifest.SettingValue) []string {
	out := []string{}
	for _, v := range values {
		out = append(out, v.Key)
	}
	return out
}

var klusterSettingKeys = []string{"kluster.config", "kluster.namespace", "kluster.build", "kluster.components", "kluster.deploy", "kluster.teardown", "kluster.timeout", "kluster.agent_namespaces"}

// S-0586: with no block, kluster.status still lists the block's keys with
// their defaults, the host's tools, and whether settings is on, so the
// Klusters page can lead the operator to the toggle that writes the block.
func TestKlusterStatusWithNoBlockListsTheKeysAndTheTools(t *testing.T) {
	p := setupProject(t, "", map[string]string{}, &fakeCluster{name: "harbour"})
	var got KlusterStatus
	if e := ask(t, setupHost(false, true), p, "kluster.status", `{}`, &got); e != nil {
		t.Fatal(e)
	}
	if got.Block || got.Deployable || got.Config != "" || got.ConfigFile != nil || len(got.Findings) != 0 || got.Findings == nil {
		t.Errorf("no block: %+v", got)
	}
	if !got.SettingsOn || got.SettingsEnable != "flai serve enable settings" {
		t.Errorf("settings is on, and the page names its command: %+v", got)
	}
	if keys := settingKeys(got.Settings); !slices.Equal(keys, klusterSettingKeys) {
		t.Errorf("the block's keys: %q", keys)
	}
	for _, s := range got.Settings {
		if s.Set {
			t.Errorf("%s is unset with no block: %+v", s.Key, s)
		}
		if s.Key == "kluster.timeout" && s.Default != "30m" {
			t.Errorf("timeout's default is 30m: %+v", s)
		}
	}
	if len(got.Tools) != 3 {
		t.Fatalf("three tools: %+v", got.Tools)
	}
	for i, name := range []string{"kluster", "docker", "kubectl"} {
		if tl := got.Tools[i]; tl.Name != name || !tl.Found || tl.Path != "/usr/bin/"+name || tl.Need == "" || tl.Docs == "" {
			t.Errorf("tool %d: %+v", i, tl)
		}
	}
}

// S-0586: the block enabling kluster writes names only its config, so the
// cluster can come up but nothing is deployable, and its config's profile is
// read from the file.
func TestKlusterStatusOfTheScaffoldsBlockIsNotDeployable(t *testing.T) {
	p := setupProject(t, "kluster:\n  config: kluster.yaml\n", map[string]string{
		"kluster.yaml": kluster.ScaffoldText("Harbour"),
	}, &fakeCluster{name: "harbour-local", status: runningStatus()})
	var got KlusterStatus
	if e := ask(t, setupHost(true, false), p, "kluster.status", `{}`, &got); e != nil {
		t.Fatal(e)
	}
	if !got.Block || got.Deployable || got.SettingsOn || got.Config != "kluster.yaml" || len(got.Findings) != 0 {
		t.Errorf("the scaffold's block: %+v", got)
	}
	f := got.ConfigFile
	if f == nil || !f.Exists || f.Name != "harbour-local" || f.Provider != "k3d" || f.Profile != kluster.ScaffoldProfile || f.DefaultProfile != "spire" || f.Error != "" || len(f.Addons) != 0 || f.Addons == nil {
		t.Errorf("the scaffold's config: %+v", f)
	}
	if !slices.Equal(f.Profiles, []string{"spire", "signet", "authstar"}) {
		t.Errorf("kluster's profiles: %q", f.Profiles)
	}
	for _, s := range got.Settings {
		if s.Set != (s.Key == "kluster.config") {
			t.Errorf("only config is set: %+v", s)
		}
	}
}

// S-0586: a full block is deployable, its commands read back as lists, and
// its config's addons are reported.
func TestKlusterStatusOfAFullBlockIsDeployable(t *testing.T) {
	p := setupProject(t, "kluster:\n  config: integration/kluster.yaml\n  namespace: harbour\n  build: [scripts/kluster-build.sh]\n  deploy: [scripts/kluster-deploy.sh, --wait]\n  teardown: [scripts/kluster-teardown.sh]\n  timeout: 20m\n", map[string]string{
		"integration/kluster.yaml": "name: harbour-integration\nprofile: authstar\naddons: [observability, tracing]\n",
	}, &fakeCluster{name: "harbour-integration", status: runningStatus()})
	var got KlusterStatus
	if e := ask(t, setupHost(true, true), p, "kluster.status", `{}`, &got); e != nil {
		t.Fatal(e)
	}
	if !got.Block || !got.Deployable || got.Config != "integration/kluster.yaml" || len(got.Findings) != 0 {
		t.Errorf("a full block: %+v", got)
	}
	if f := got.ConfigFile; f == nil || f.Profile != "authstar" || f.Provider != "k3d" || !slices.Equal(f.Addons, []string{"observability", "tracing"}) {
		t.Errorf("its config: %+v", f)
	}
	raw, err := json.Marshal(got.Settings)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"value":["scripts/kluster-deploy.sh","--wait"]`) || !strings.Contains(string(raw), `"value":"20m"`) {
		t.Errorf("the block's values: %s", raw)
	}
}

// S-0586: what flai check finds wrong with the block is listed, one
// sentence each beginning with its key, and a config file that is not there
// is reported, not an error.
func TestKlusterStatusListsWhatFlaiCheckFindsInTheBlock(t *testing.T) {
	p := setupProject(t, "kluster:\n  config: integration/kluster.yaml\n  timeout: soon\n", map[string]string{}, &fakeCluster{name: "harbour"})
	var got KlusterStatus
	if e := ask(t, setupHost(true, true), p, "kluster.status", `{}`, &got); e != nil {
		t.Fatal(e)
	}
	keys := []string{}
	for _, f := range got.Findings {
		keys = append(keys, strings.Fields(f)[0])
	}
	if !slices.Contains(keys, "kluster.config") || !slices.Contains(keys, "kluster.timeout") {
		t.Errorf("the findings name config, whose file is missing, and timeout: %q", got.Findings)
	}
	if f := got.ConfigFile; f == nil || f.Exists || f.Error != "" {
		t.Errorf("a missing config file: %+v", f)
	}
}

// S-0586: each tool missing from the host's PATH is reported with how to
// install it; flai installs none.
func TestKlusterStatusSaysHowToInstallEachMissingTool(t *testing.T) {
	for _, name := range []string{"kluster", "docker", "kubectl"} {
		p := setupProject(t, "", map[string]string{}, &fakeCluster{name: "harbour"}, name)
		var got KlusterStatus
		if e := ask(t, setupHost(true, true), p, "kluster.status", `{}`, &got); e != nil {
			t.Fatal(e)
		}
		for _, tl := range got.Tools {
			if tl.Found == (tl.Name == name) {
				t.Errorf("%s missing: %+v", name, tl)
			}
			if tl.Name == name && tl.Path != "" {
				t.Errorf("a missing tool has no path: %+v", tl)
			}
		}
		want := map[string]string{"kluster": "install.sh | bash", "docker": "", "kubectl": "kluster setup"}[name]
		for _, tl := range got.Tools {
			if tl.Name == name && (!strings.Contains(tl.Install, want) || (want == "" && tl.Install != "") || !strings.HasPrefix(tl.Docs, "https://")) {
				t.Errorf("how to install %s: %+v", name, tl)
			}
		}
	}
}

func TestKlusterWorkloadsIsARead(t *testing.T) {
	if sp := klusterSpecs()["kluster.workloads"]; sp.action != "" || !sp.reads || sp.do == nil {
		t.Errorf("kluster.workloads is a read, answered whatever the action says: %+v", sp)
	}
}

// S-0586: kluster.workloads lists the cluster's nodes and pods once flai has
// its kubeconfig, and says why not before.
func TestKlusterWorkloadsListsNodesAndPodsOnceTheKubeconfigIsThere(t *testing.T) {
	c := &fakeCluster{name: "harbour",
		nodes:      []KlusterNode{{Name: "k3d-harbour-server-0", Ready: true, Roles: []string{"control-plane", "master"}, Version: "v1.31.5+k3s1"}},
		namespaces: []KlusterNamespace{{Namespace: "kube-system", Pods: []KlusterPod{{Name: "coredns-1", Phase: "Running", Ready: 1, Containers: 1}}}},
	}
	p := quayside(t, true, c)
	off := false
	var got KlusterWorkloads
	if e := ask(t, klusterHost(&off, &[]Entry{}, nil), p, "kluster.workloads", `{}`, &got); e != nil {
		t.Fatal(e)
	}
	if !got.Block || got.Cluster != "harbour" || got.Context != "k3d-harbour" || len(got.Nodes) != 0 || got.Nodes == nil || got.Namespaces == nil || !strings.Contains(got.WorkloadsError, "no kubeconfig") {
		t.Errorf("no kubeconfig yet: %+v", got)
	}
	kubeconfigAt(t, p.Root)
	got = KlusterWorkloads{}
	if e := ask(t, klusterHost(&off, &[]Entry{}, nil), p, "kluster.workloads", `{}`, &got); e != nil {
		t.Fatal(e)
	}
	if got.WorkloadsError != "" || len(got.Nodes) != 1 || got.Nodes[0].Name != "k3d-harbour-server-0" || len(got.Namespaces) != 1 || got.Namespaces[0].Pods[0].Name != "coredns-1" {
		t.Errorf("with the kubeconfig, while the action is off: %+v", got)
	}
	c.workloadsErr = errors.New("kubectl get nodes of the cluster harbour failed: exit status 1")
	got = KlusterWorkloads{}
	if e := ask(t, klusterHost(&off, &[]Entry{}, nil), p, "kluster.workloads", `{}`, &got); e != nil {
		t.Fatal(e)
	}
	if got.WorkloadsError != c.workloadsErr.Error() || len(got.Nodes) != 0 {
		t.Errorf("kubectl failed: %+v", got)
	}
}

func TestKlusterWorkloadsWithNoBlockNamesTheBlockToAdd(t *testing.T) {
	p := quayside(t, false, &fakeCluster{name: "harbour"})
	on := true
	var got KlusterWorkloads
	if e := ask(t, klusterHost(&on, &[]Entry{}, nil), p, "kluster.workloads", `{}`, &got); e != nil {
		t.Fatal(e)
	}
	if got.Block || got.NoBlock != kluster.ErrNoBlock.Error() || got.WorkloadsError != "" {
		t.Errorf("no block: %+v", got)
	}
}

// kubectlExec is a kluster.Exec that answers kubectl get nodes and get pods
// with canned JSON, and finds kubectl on PATH unless missing.
type kubectlExec struct {
	missing bool
	nodes   string
	pods    string
	args    [][]string
}

func (x *kubectlExec) LookPath(name string) (string, error) {
	if x.missing {
		return "", errors.New("not found")
	}
	return "/usr/bin/" + name, nil
}

func (x *kubectlExec) Run(_ context.Context, _ string, out io.Writer, name string, args ...string) error {
	x.args = append(x.args, append([]string{name}, args...))
	switch {
	case slices.Contains(args, "nodes"):
		_, _ = io.WriteString(out, x.nodes)
	case slices.Contains(args, "pods"):
		_, _ = io.WriteString(out, x.pods)
	default:
		return errors.New("unexpected")
	}
	return nil
}

func (x *kubectlExec) Command(context.Context, kluster.Cmd) error { return errors.New("unexpected") }

const kubectlNodes = `{"items":[
 {"metadata":{"name":"k3d-harbour-server-0","labels":{"node-role.kubernetes.io/master":"true","node-role.kubernetes.io/control-plane":"true","kubernetes.io/os":"linux"}},
  "status":{"conditions":[{"type":"MemoryPressure","status":"False"},{"type":"Ready","status":"True"}],"nodeInfo":{"kubeletVersion":"v1.31.5+k3s1"}}},
 {"metadata":{"name":"k3d-harbour-agent-0","labels":{}},"status":{"conditions":[{"type":"Ready","status":"False"}],"nodeInfo":{"kubeletVersion":"v1.31.5+k3s1"}}}]}`

const kubectlPods = `{"items":[
 {"metadata":{"name":"web-2","namespace":"s-0586"},"spec":{"containers":[{},{}]},"status":{"phase":"Running","containerStatuses":[{"ready":true,"restartCount":2},{"ready":false,"restartCount":1}]}},
 {"metadata":{"name":"coredns-1","namespace":"kube-system"},"spec":{"containers":[{}]},"status":{"phase":"Running","containerStatuses":[{"ready":true,"restartCount":0}]}},
 {"metadata":{"name":"web-1","namespace":"s-0586"},"spec":{"containers":[{}]},"status":{"phase":"Pending"}}]}`

// S-0586: the real cluster reads kubectl's JSON with flai's kubeconfig and
// the cluster's context, and says when kubectl is missing.
func TestSystemClusterWorkloadsReadsKubectl(t *testing.T) {
	x := &kubectlExec{nodes: kubectlNodes, pods: kubectlPods}
	c := systemCluster{kluster.Cluster{Root: "/repo", Name: "harbour", Exec: x}}
	nodes, namespaces, err := c.Workloads(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(x.args) != 2 || !slices.Equal(x.args[0], []string{"kubectl", "--kubeconfig", kluster.KubeconfigPath("/repo"), "--context", "k3d-harbour", "get", "nodes", "--output", "json"}) ||
		!slices.Equal(x.args[1], []string{"kubectl", "--kubeconfig", kluster.KubeconfigPath("/repo"), "--context", "k3d-harbour", "get", "pods", "--all-namespaces", "--output", "json"}) {
		t.Errorf("kubectl's calls: %q", x.args)
	}
	wantNodes := []KlusterNode{
		{Name: "k3d-harbour-agent-0", Ready: false, Roles: []string{}, Version: "v1.31.5+k3s1"},
		{Name: "k3d-harbour-server-0", Ready: true, Roles: []string{"control-plane", "master"}, Version: "v1.31.5+k3s1"},
	}
	if !reflect.DeepEqual(nodes, wantNodes) {
		t.Errorf("nodes %+v\nwant %+v", nodes, wantNodes)
	}
	wantNS := []KlusterNamespace{
		{Namespace: "kube-system", Pods: []KlusterPod{{Name: "coredns-1", Phase: "Running", Ready: 1, Containers: 1}}},
		{Namespace: "s-0586", Pods: []KlusterPod{{Name: "web-1", Phase: "Pending", Containers: 1}, {Name: "web-2", Phase: "Running", Ready: 1, Containers: 2, Restarts: 3}}},
	}
	if !reflect.DeepEqual(namespaces, wantNS) {
		t.Errorf("namespaces %+v\nwant %+v", namespaces, wantNS)
	}
	x.missing = true
	if _, _, err := c.Workloads(context.Background()); err == nil || !strings.Contains(err.Error(), "kubectl is not on the host's PATH") || !strings.Contains(err.Error(), "kluster setup") {
		t.Errorf("kubectl missing: %v", err)
	}
	if _, err := parseNodes([]byte("no")); err == nil {
		t.Error("JSON that is not kubectl's is an error")
	}
	if _, err := parsePods([]byte("no")); err == nil {
		t.Error("JSON that is not kubectl's is an error")
	}
}

func TestKlusterLogIsARead(t *testing.T) {
	if sp := klusterSpecs()["kluster.log"]; sp.action != "" || !sp.reads || sp.do == nil {
		t.Errorf("kluster.log is a read, answered whatever the action says: %+v", sp)
	}
}

// logAt writes text as the log of step in namespace ns under root.
func logAt(t *testing.T, root, ns, step, text string) {
	t.Helper()
	path := kluster.LogPath(root, ns, step)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestKlusterLogReadsAStepsLogFromAnOffset(t *testing.T) {
	p := quayside(t, true, &fakeCluster{name: "harbour"})
	steps := passedSteps(kluster.StepBuild+"-api", kluster.StepLoad)
	steps[1].Outcome = kluster.OutcomeRunning
	recordAt(t, p.Root, kluster.Record{Story: "S-0001", Namespace: "s-0001", Outcome: kluster.OutcomeRunning, StartedAt: t0, Steps: steps})
	logAt(t, p.Root, "s-0001", "build-api", "one\ntwo\n")
	for _, on := range []bool{true, false} {
		journal := []Entry{}
		host := klusterHost(&on, &journal, nil)
		var got KlusterLog
		if e := ask(t, host, p, "kluster.log", `{"namespace":"s-0001","step":"build-api","offset":0}`, &got); e != nil {
			t.Fatalf("on %v: %v", on, e)
		}
		want := KlusterLog{Namespace: "s-0001", Step: "build-api", Log: ".flai-cache/kluster/logs/s-0001/build-api.log", Exists: true, Offset: 0, Next: 8, Size: 8, Text: "one\ntwo\n", Outcome: kluster.OutcomePassed}
		if got != want {
			t.Errorf("on %v: from 0\n got %+v\nwant %+v", on, got, want)
		}
		if e := ask(t, host, p, "kluster.log", `{"namespace":"s-0001","step":"build-api","offset":4}`, &got); e != nil {
			t.Fatal(e)
		}
		if got.Text != "two\n" || got.Offset != 4 || got.Next != 8 || got.Reset {
			t.Errorf("from the middle: %+v", got)
		}
		if e := ask(t, host, p, "kluster.log", `{"namespace":"s-0001","step":"build-api","offset":8}`, &got); e != nil {
			t.Fatal(e)
		}
		if got.Text != "" || got.Next != 8 || got.Reset {
			t.Errorf("at the end: %+v", got)
		}
	}
	var running KlusterLog
	on := true
	journal := []Entry{}
	logAt(t, p.Root, "s-0001", "load", "loading\n")
	if e := ask(t, klusterHost(&on, &journal, nil), p, "kluster.log", `{"namespace":"s-0001","step":"load"}`, &running); e != nil {
		t.Fatal(e)
	}
	if running.Outcome != kluster.OutcomeRunning || running.Text != "loading\n" {
		t.Errorf("the running step's log: %+v", running)
	}
	if len(journal) != 0 {
		t.Errorf("a read journals nothing: %+v", journal)
	}
}

func TestKlusterLogAnswersAtMost64KBEndingOnAWholeCharacter(t *testing.T) {
	p := quayside(t, true, &fakeCluster{name: "harbour"})
	text := strings.Repeat("a", klusterLogRead-1) + "é" + strings.Repeat("b", 10)
	logAt(t, p.Root, "s-0001", "deploy", text)
	on := true
	journal := []Entry{}
	host := klusterHost(&on, &journal, nil)
	var got KlusterLog
	if e := ask(t, host, p, "kluster.log", `{"namespace":"s-0001","step":"deploy","offset":0}`, &got); e != nil {
		t.Fatal(e)
	}
	if int64(len(got.Text)) != klusterLogRead-1 || got.Next != klusterLogRead-1 || got.Size != int64(len(text)) {
		t.Fatalf("the first read stops before the character it would cut: len %d, next %d, size %d", len(got.Text), got.Next, got.Size)
	}
	var rest KlusterLog
	if e := ask(t, host, p, "kluster.log", fmt.Sprintf(`{"namespace":"s-0001","step":"deploy","offset":%d}`, got.Next), &rest); e != nil {
		t.Fatal(e)
	}
	if got.Text+rest.Text != text || rest.Next != int64(len(text)) {
		t.Errorf("two reads give the whole log: next %d, rest %q", rest.Next, rest.Text)
	}
}

func TestKlusterLogStartsAgainWhenTheLogWasCleared(t *testing.T) {
	p := quayside(t, true, &fakeCluster{name: "harbour"})
	logAt(t, p.Root, "harbour", "build", "new\n")
	on := false
	journal := []Entry{}
	var got KlusterLog
	if e := ask(t, klusterHost(&on, &journal, nil), p, "kluster.log", `{"namespace":"harbour","step":"build","offset":100}`, &got); e != nil {
		t.Fatal(e)
	}
	if !got.Reset || got.Offset != 0 || got.Text != "new\n" || got.Next != 4 {
		t.Errorf("a log shorter than the offset is read again from 0: %+v", got)
	}
}

func TestKlusterLogOfAMissingLogIsEmpty(t *testing.T) {
	p := quayside(t, false, &fakeCluster{name: "harbour"})
	on := false
	journal := []Entry{}
	var got KlusterLog
	if e := ask(t, klusterHost(&on, &journal, nil), p, "kluster.log", `{"namespace":"s-0009","step":"teardown","offset":0}`, &got); e != nil {
		t.Fatal(e)
	}
	want := KlusterLog{Namespace: "s-0009", Step: "teardown", Log: ".flai-cache/kluster/logs/s-0009/teardown.log"}
	if got != want {
		t.Errorf("no log\n got %+v\nwant %+v", got, want)
	}
}

func TestKlusterLogRefusesWhatIsNotANamespaceAStepOrAnOffset(t *testing.T) {
	p := quayside(t, true, &fakeCluster{name: "harbour"})
	on := true
	journal := []Entry{}
	host := klusterHost(&on, &journal, nil)
	for _, params := range []string{
		`{"namespace":"../x","step":"build","offset":0}`,
		`{"namespace":"S-0001","step":"build","offset":0}`,
		`{"namespace":"s-0001","step":"../x","offset":0}`,
		`{"namespace":"s-0001","step":"build/../../kubeconfig","offset":0}`,
		`{"namespace":"s-0001","step":"images","offset":0}`,
		`{"namespace":"s-0001","step":"build-","offset":0}`,
		`{"namespace":"s-0001","step":"build","offset":-1}`,
	} {
		e := ask(t, host, p, "kluster.log", params, nil)
		if e == nil || e.Code != channel.CodeInvalidParams {
			t.Errorf("%s: want invalid params, got %v", params, e)
		}
	}
}

// S-0747: the kluster reads take a state's meaning from the project's
// workflow (ADR-0301): on a board where testing sits between in-progress
// and review, renamed acceptance-review, a story in testing is undeployed in
// its column and its deploy is asked of flai serve as one in progress is,
// and a story in acceptance-review is in review, beside those still in the
// alias review.
func TestKlusterReadsFollowTheProjectsWorkflow(t *testing.T) {
	on, journal := true, []Entry{}
	c := &fakeCluster{name: "harbour"}
	p, heads := berth(t, c)
	withWorkflow(t, testingWorkflow)
	capstan, _ := capstanAt(t, p, heads)
	winch := inProgress(t, p.Root, "Winch")
	repo, err := openRepo(p.Root)
	if err != nil {
		t.Fatal(err)
	}
	for i, m := range []struct{ id, to string }{{capstan, "testing"}, {winch, "testing"}, {winch, "acceptance-review"}} {
		it, _ := repo.Get(m.id)
		if _, err := repo.Transition(it, m.to, "olive", "", t0.Add(time.Duration(10+i)*time.Minute)); err != nil {
			t.Fatalf("%s to %s: %v", m.id, m.to, err)
		}
	}
	jobs := NewKlusterJobs(context.Background(), KlusterJobsOptions{Now: func() time.Time { return t0 }})
	host := klusterHost(&on, &journal, jobs)

	var got KlusterDeployments
	if e := ask(t, host, p, "kluster.deployments", `{}`, &got); e != nil {
		t.Fatal(e)
	}
	var review, columns []string
	for _, r := range got.Review {
		review = append(review, r.Story)
	}
	for _, u := range got.Undeployed {
		columns = append(columns, u.Story+" "+u.Column)
	}
	if want := []string{"S-0001", "S-0002", winch}; !slices.Equal(review, want) {
		t.Errorf("the stories in review: %v, want %v", review, want)
	}
	if want := []string{"S-0001 review", "S-0002 review", capstan + " testing", winch + " acceptance-review"}; !slices.Equal(columns, want) {
		t.Errorf("the undeployed stories in their columns: %v, want %v", columns, want)
	}

	took := servesRequests(t, p.Root, func(r kluster.Request) kluster.Answer {
		return kluster.Answer{Job: kluster.JobID(r.Story, r.Kind, t0), Kind: r.Kind, Story: r.Story, Started: true, Log: kluster.LogDir(p.Root, "s-0004")}
	})
	var w struct {
		Data KlusterAsked `json:"data"`
	}
	if e := ask(t, host, p, "kluster.deploy", `{"story":"`+capstan+`","request_id":"req-00000001"}`, &w); e != nil || !w.Data.Queued {
		t.Errorf("the deploy of a story in testing is asked of flai serve: %+v %+v", e, w.Data)
	}
	if got := took(); len(got) != 1 || got[0].Story != capstan {
		t.Errorf("flai serve was asked for %s: %+v", capstan, got)
	}
	jobs.Wait()
}

// ownRefusalActions is the served actions e's data holds, failing when it
// holds none.
func ownRefusalActions(t *testing.T, e *channel.Error) []ServedAction {
	t.Helper()
	if e == nil {
		t.Fatal("no refusal")
	}
	data, _ := e.Data.(map[string]any)
	acts, ok := data["actions"].([]ServedAction)
	if !ok || len(acts) == 0 {
		t.Fatalf("%q carries no served actions: %#v", e.Message, e.Data)
	}
	return acts
}

// I-0531: a refusal flai serve's kluster pass answers a request with carries
// its actions to the host API's refusal, served for the project, beside its
// words; one with none carries no data.
func TestKlusterChecksRefusedByFlaiServeCarriesItsActions(t *testing.T) {
	on, checks, journal := true, true, []Entry{}
	c := &fakeCluster{name: "harbour"}
	p, heads := berth(t, c)
	id, head := capstanAt(t, p, heads)
	recordAt(t, p.Root, kluster.Record{Story: id, Namespace: "s-0004", Commit: head, StartedAt: t0, Outcome: kluster.OutcomePassed, Steps: []kluster.Step{}})
	jobs := NewKlusterJobs(context.Background(), KlusterJobsOptions{Now: func() time.Time { return t0 }})
	host := klusterChecksHost(&on, &checks, &journal, jobs)
	why := "deploy " + id + " first, then run the checks again"
	fakeAsk(t, kluster.Answer{Kind: kluster.KindChecks, Story: id, Reason: why, Actions: []actions.Action{actions.Deploy(id), actions.RunChecks(id)}}, nil)
	e := ask(t, host, p, "kluster.checks", `{"story":"`+id+`","request_id":"req-00000001"}`, nil)
	if e == nil || e.Code != Rule || e.Message != why {
		t.Fatalf("flai serve's refusal, in its words: %+v", e)
	}
	want := []ServedAction{{Action: actions.Deploy(id), HostAction: ActionKluster, Enabled: true}, {Action: actions.RunChecks(id), HostAction: ActionChecks, Enabled: true}}
	if acts := ownRefusalActions(t, e); !reflect.DeepEqual(acts, want) {
		t.Errorf("flai serve's refusal carries its actions, served: %+v, want %+v", acts, want)
	}
	raw, err := json.Marshal(e.Data)
	if err != nil || !strings.Contains(string(raw), `"method":"kluster.deploy","params":{"story":"`+id+`"}`) || !strings.Contains(string(raw), `"host_action":"checks","enabled":true`) {
		t.Errorf("the actions encode as the dashboard reads them: %s %v", raw, err)
	}

	fakeAsk(t, kluster.Answer{Kind: kluster.KindChecks, Story: id, Reason: why}, nil)
	if e := ask(t, host, p, "kluster.checks", `{"story":"`+id+`","request_id":"req-00000002"}`, nil); e == nil || e.Message != why || e.Data != nil {
		t.Errorf("a refusal with no actions carries no data: %+v", e)
	}
	jobs.Wait()
}

// B31, ADR-0402: kluster.deploy's refusal of a story with no worktree carries
// Open the narrative for the story, served for the project under no host
// action, beside words that keep flai stream open.
func TestKlusterDeployNoWorktreeCarriesOpenTheNarrative(t *testing.T) {
	on, journal := true, []Entry{}
	c := &fakeCluster{name: "harbour"}
	p, _ := berth(t, c)
	jobs := NewKlusterJobs(context.Background(), KlusterJobsOptions{})
	host := klusterHost(&on, &journal, jobs)
	e := ask(t, host, p, "kluster.deploy", `{"story":"S-0002","request_id":"req-00000001"}`, nil)
	if e == nil || e.Code != Rule || e.Message != "S-0002 has no worktree at .flai-cache/worktrees/S-0002 to build and deploy from; open it with flai stream open S-0002, then deploy again" {
		t.Fatalf("a story with no worktree: %+v", e)
	}
	if acts := ownRefusalActions(t, e); !reflect.DeepEqual(acts, []ServedAction{{Action: actions.OpenNarrative("S-0002"), Enabled: true}}) {
		t.Errorf("a story with no worktree carries %+v, want Open the narrative for S-0002, served", acts)
	}
	// a story refused for its state carries none
	if e := ask(t, host, p, "kluster.deploy", `{"story":"S-0003","request_id":"req-00000002"}`, nil); e == nil || e.Data != nil {
		t.Errorf("a backlog story's refusal carries no action: %+v", e)
	}
	jobs.Wait()
	if got := c.called(); len(got) != 0 {
		t.Errorf("nothing ran: %v", got)
	}
}
