package serve

import (
	"context"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/closeout"
	"github.com/bytepunx/system-flow/flai/internal/config"
	"github.com/bytepunx/system-flow/flai/internal/gittest"
	flaiguard "github.com/bytepunx/system-flow/flai/internal/guard"
	"github.com/bytepunx/system-flow/flai/internal/host"
	"github.com/bytepunx/system-flow/flai/internal/hostapi"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/sendback"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// suitesE2EBoard is S-0815's workflow file, which flai/cmd's end-to-end
// test writes over the template's too: review runs nothing, and integration,
// between review and done, runs the integration and smoke suites and the
// cluster's deploy and checks, and sends a story back to in-progress.
const suitesE2EBoard = "../../cmd/testdata/e2e-suites-board.md"

// suitesE2EState is the fixture's state whose runs name the slow suites.
const suitesE2EState = "integration"

// suitesE2EStub is the script each of the project's tiers runs in place of
// the template's: it appends its first argument, the tier's suite, to the
// file ran beside it, and fails when the file fail-<suite> is there.
const suitesE2EStub = `#!/bin/sh
dir=$(dirname "$0")
echo "$1" >> "$dir/ran"
if [ -e "$dir/fail-$1" ]; then
  echo "suite $1 failed: $dir/fail-$1 is there"
  exit 1
fi
echo "suite $1 passed"
`

// suitesE2ECheck is the project's one check, which flai serve's kluster pass
// runs against the story's namespace: it appends a line to the file
// checks-ran beside it.
const suitesE2ECheck = `#!/bin/sh
echo "checks $FLAI_KLUSTER_NAMESPACE" >> "$(dirname "$0")/checks-ran"
`

// suitesE2EKluster is the manifest's kluster: block of a project with a
// cluster whose deploy is set up.
const suitesE2EKluster = "kluster:\n  config: app/kluster.yaml\n  deploy: [scripts/kluster-deploy.sh]\n"

// suitesE2EProject is a project rendered from the template with the
// fixture as its workflow file, its tiers the stub, a story S-0001 in
// review with its branch, worktree, and close-out of the fast suites, and
// flai serve's verify pass over it in process, as verifyLab has it, running
// this tree's flai; with a cluster, flai serve's kluster pass too, over a
// fake kluster.
type suitesE2EProject struct {
	lab     *verifyLab
	root    string
	stubs   string
	flai    string
	ran     *suitesE2ERuns
	logs    *syncBuffer
	kluster *klusterPass
	fake    *fakeKluster
}

// suitesE2ERuns records the processes flai serve's verify pass runs, each as
// its arguments after the executable, and runs them as flai serve does.
type suitesE2ERuns struct {
	mu    sync.Mutex
	calls []string
}

// run records argv and runs it as runCloseOut does.
func (r *suitesE2ERuns) run(ctx context.Context, dir string, env []string, out io.Writer, argv []string) (int, error) {
	r.mu.Lock()
	r.calls = append(r.calls, strings.Join(argv[1:], " "))
	r.mu.Unlock()
	return runCloseOut(ctx, dir, env, out, argv)
}

// taken is what the pass ran since the last call, in order, and forgets it.
func (r *suitesE2ERuns) taken() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := r.calls
	r.calls = nil
	return out
}

// suitesE2EOnce is s with old replaced by new once, failing the test when s
// does not hold old exactly once, so that a template or fixture change the
// test no longer matches is seen rather than edited past.
func suitesE2EOnce(t *testing.T, what, s, old, new string) string {
	t.Helper()
	if n := strings.Count(s, old); n != 1 {
		t.Fatalf("%s holds %q %d times, want once", what, old, n)
	}
	return strings.Replace(s, old, new, 1)
}

// suitesE2EGit runs git in dir and is its output, trimmed.
func suitesE2EGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	c := exec.Command("git", args...)
	c.Dir = dir
	out, err := c.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v in %s: %v\n%s", args, dir, err, out)
	}
	return strings.TrimSpace(string(out))
}

// suitesE2ERun runs the built flai in dir with args, failing the test with
// what it printed on a non-zero exit.
func suitesE2ERun(t *testing.T, flai, dir string, args ...string) {
	t.Helper()
	c := exec.Command(flai, args...)
	c.Dir = dir
	if out, err := c.CombinedOutput(); err != nil {
		t.Fatalf("flai %s in %s: %v\n%s", strings.Join(args, " "), dir, err, out)
	}
}

// suitesE2ECommitMain commits whatever the main checkout at root holds
// uncommitted, as the operator's and flai's moves leave it, with msg.
func suitesE2ECommitMain(t *testing.T, root, msg string) {
	t.Helper()
	if suitesE2EGit(t, root, "status", "--porcelain") == "" {
		return
	}
	suitesE2EGit(t, root, "add", "-A")
	suitesE2EGit(t, root, "commit", "-q", "-m", msg)
}

// suitesE2ERan is the suites the stub tiers in dir ran since the last call,
// in the order they ran, and empties the record.
func suitesE2ERan(t *testing.T, dir string) []string {
	t.Helper()
	return suitesE2ETake(t, filepath.Join(dir, "ran"))
}

// suitesE2EChecksRan is the checks runs the project's check recorded in dir
// since the last call, and empties the record.
func suitesE2EChecksRan(t *testing.T, dir string) []string {
	t.Helper()
	b := suitesE2ETake(t, filepath.Join(dir, "checks-ran"))
	var runs []string
	for i := 0; i+1 < len(b); i += 2 {
		runs = append(runs, b[i]+" "+b[i+1])
	}
	return runs
}

// suitesE2ETake is the words of file, nil when it is not there, and removes
// it.
func suitesE2ETake(t *testing.T, file string) []string {
	t.Helper()
	b, err := os.ReadFile(file)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		t.Fatalf("read %s: %v", file, err)
	}
	if err := os.Remove(file); err != nil {
		t.Fatalf("empty %s: %v", file, err)
	}
	return strings.Fields(string(b))
}

// suitesE2EEnv gives the built flai, for the rest of t, a configuration and
// cache of t's own, git an identity of its own, and no mark of a story's
// agent, a role, or a host, so that it runs as the operator olive.
func suitesE2EEnv(t *testing.T) {
	t.Helper()
	gittest.Identity(t, "t", "t@t")
	t.Setenv(config.EnvVar, filepath.Join(t.TempDir(), "cfg.json"))
	t.Setenv(config.CacheEnvVar, t.TempDir())
	t.Setenv("FLAI_AGENT", "olive")
	for _, k := range []string{"FLAI_SESSION", "FLAI_ROLE", "FLAI_STORY", flaiguard.StartedByEnv, host.URLEnv, host.TokenEnv} {
		t.Setenv(k, "")
	}
}

// suitesE2EOptions is how one project of the test is made and served.
type suitesE2EOptions struct {
	// board is the workflow file written over the template's.
	board string
	// block is the manifest's kluster: block, "" for none.
	block string
	// on is whether the kluster and checks host actions are on.
	on bool
}

// newSuitesE2EProject renders the template with flai into a project whose
// workflow file is o.board, whose manifest has the template's four tiers
// running the stub, each with its suite, the behaviour tier leaving tests/
// to the slow suites, a sub-project app, and o.block; makes it a git
// repository with an origin; and takes a story S-0001 through flai to
// review, with a task done, its narrative written, a commit to app/ and
// tests/ on its branch, and the close-out of the fast suites the move to
// review needs. Then it serves the project in process: flai serve's verify
// pass running this flai and recording what it runs, and, with a block, its
// kluster pass over a fake kluster with the project's one check, the
// kluster and checks host actions on while o.on.
func newSuitesE2EProject(t *testing.T, flai string, o suitesE2EOptions) *suitesE2EProject {
	t.Helper()
	tpl, err := filepath.Abs(filepath.Join("..", "..", "..", "template"))
	if err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(t.TempDir(), "suites")
	stubs := t.TempDir()
	for name, body := range map[string]string{"stub.sh": suitesE2EStub, "check.sh": suitesE2ECheck} {
		if err := os.WriteFile(filepath.Join(stubs, name), []byte(body), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	suitesE2ERun(t, flai, filepath.Dir(root), "new", root, "--template", tpl, "--defaults", "--no-git", "--var", "description=Suites end to end", "--var", "owner=olive")
	if err := os.WriteFile(filepath.Join(root, "design", "workflows", "board.md"), []byte(o.board), 0o644); err != nil {
		t.Fatal(err)
	}
	// the template's validating lane (ADR-0394) is not on o.board, so its
	// limit leaves the project's wip/kanban/board.md with it (S-1013)
	bpath := filepath.Join(root, "wip", "kanban", "board.md")
	b, err := os.ReadFile(bpath)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(bpath, []byte(strings.Replace(string(b), "  validate: 1\n", "", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	mpath := filepath.Join(root, manifest.File)
	m, err := os.ReadFile(mpath)
	if err != nil {
		t.Fatal(err)
	}
	ms := string(m)
	stub := filepath.Join(stubs, "stub.sh")
	for script, suite := range map[string]string{"lint-md": "static", "test": "behavior", "integration": "integration", "smoke": "smoke"} {
		ms = suitesE2EOnce(t, "the template's manifest", ms, "command: [scripts/"+script+".sh]", "command: [sh, \""+stub+"\", "+suite+"]")
	}
	ms = suitesE2EOnce(t, "the template's manifest", ms, `paths: ["**"]`, `paths: ["**", "!tests/**"]`)
	ms = suitesE2EOnce(t, "the template's manifest", ms, "projects: []\n", "projects:\n  - name: app\n    path: app\n    kind: go\n")
	if !strings.HasSuffix(ms, "\n") {
		ms += "\n"
	}
	ms += o.block
	cases := filepath.Join("tests", "integration", "cases.txt")
	files := map[string]string{manifest.File: ms, filepath.Join("app", "README.md"): "# App\n", cases: "case 1\ncase 2\ncase 3\n"}
	if o.block != "" {
		files[filepath.Join("app", "kluster.yaml")] = "name: suites-int\nprovider: k3d\n"
	}
	for rel, content := range files {
		path := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	remote := filepath.Join(t.TempDir(), "origin.git")
	suitesE2EGit(t, filepath.Dir(remote), "init", "-q", "--bare", "-b", "main", remote)
	suitesE2EGit(t, root, "init", "-q", "-b", "main")
	suitesE2EGit(t, root, "remote", "add", "origin", remote)
	suitesE2ECommitMain(t, root, "chore: render the template with integration added")
	suitesE2EGit(t, root, "push", "-q", "origin", "main")

	// S-0001, through flai, to review: the close-out runs the fast suites
	run := func(args ...string) { t.Helper(); suitesE2ERun(t, flai, root, args...) }
	run("config", "set", "author", "olive")
	run("story", "new", "Suites", "--nature", "feature")
	suitesE2ETick(t, root, "S-0001")
	run("move", "S-0001", "ready")
	run("move", "S-0001", "in-progress")
	run("stream", "open", "S-0001")
	run("task", "new", "--story", "S-0001", "Step")
	for _, to := range []string{"ready", "in-progress", "done"} {
		run("move", "T-0001", to)
	}
	run("stream", "state", "S-0001", "--current", "T-0001 is done.", "--next", "1. Move S-0001 to review.")
	suitesE2ECommitMain(t, root, "chore: S-0001 in progress")
	repo, err := workitem.Open(root)
	if err != nil {
		t.Fatalf("the project does not open on the fixture: %v", err)
	}
	wt := repo.WorktreePath("S-0001")
	for rel, content := range map[string]string{filepath.Join("app", "feature.md"): "# Feature\n", cases: "case 1, by the story\ncase 2\ncase 3\n"} {
		if err := os.WriteFile(filepath.Join(wt, rel), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	suitesE2EGit(t, wt, "add", "-A")
	suitesE2EGit(t, wt, "commit", "-q", "-m", "feat: [S-0001] the feature and its case")
	run("verify", "S-0001")
	if got := suitesE2ERan(t, stubs); !slices.Equal(got, []string{"static", "behavior"}) {
		t.Fatalf("the close-out ran the suites %v, want static and behavior alone", got)
	}
	run("move", "S-0001", "review")
	suitesE2ECommitMain(t, root, "chore: S-0001 in review")

	// flai serve over it, in process, as verifyLab serves its project
	logs := &syncBuffer{}
	lab := &verifyLab{t: t, repo: repo, story: "S-0001", worktree: wt, drain: &jobDrain{}}
	on := func(action, r string) bool {
		return o.on && r == root && (action == hostapi.ActionKluster || action == hostapi.ActionChecks)
	}
	opts := Options{Logger: slog.New(slog.NewTextHandler(logs, &slog.HandlerOptions{Level: slog.LevelDebug})), Now: time.Now,
		Host: hostapi.Host{Enabled: on, Record: func(e hostapi.Entry) {
			lab.mu.Lock()
			defer lab.mu.Unlock()
			lab.entries = append(lab.entries, e)
		}}}
	if o.on {
		cfg := ChecksConfig{Enabled: true, Commands: []manifest.NamedCommand{{Name: "golden", Command: []string{"sh", filepath.Join(stubs, "check.sh")}}}, Timeout: time.Minute}
		opts.Dir = Dir(t.TempDir())
		opts.Checks = func(*workitem.Repo) (ChecksConfig, error) { return cfg, nil }
	}
	p := &suitesE2EProject{lab: lab, root: root, stubs: stubs, flai: flai, ran: &suitesE2ERuns{}, logs: logs}
	lab.pass = newVerifyPass(opts, Entry{Key: "suites", Name: "suites", Root: root}, &lab.wg, lab.drain)
	lab.pass.run, lab.pass.stateEvery = p.ran.run, 0
	lab.pass.exe = func() (string, error) { return flai, nil }
	if o.block != "" {
		p.fake = &fakeKluster{}
		ko := opts
		ko.Kluster = p.fake
		p.kluster = newKlusterPass(ko, Entry{Key: "suites", Name: "suites", Root: root}, &sync.WaitGroup{})
	}
	t.Cleanup(func() {
		if t.Failed() {
			t.Logf("flai serve's log:\n%s", logs.String())
		}
	})
	return p
}

// suitesE2ETick ticks the story id's acceptance criterion, as its agent
// does before the move to review.
func suitesE2ETick(t *testing.T, root, id string) {
	t.Helper()
	files, _ := filepath.Glob(filepath.Join(root, "wip", "kanban", "stories", id+"-*.md"))
	if len(files) != 1 {
		t.Fatalf("%s's file: %v", id, files)
	}
	b, err := os.ReadFile(files[0])
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	i := strings.Index(s, "## Acceptance criteria\n")
	j := strings.Index(s[max(i, 0):], "- [ ]")
	if i < 0 || j < 0 {
		t.Fatalf("%s has no checkbox under its acceptance criteria:\n%s", id, s)
	}
	j += i
	end := strings.IndexByte(s[j:], '\n') + j
	if err := os.WriteFile(files[0], []byte(s[:j]+"- [x] it works"+s[end:]), 0o644); err != nil {
		t.Fatal(err)
	}
}

// enter moves S-0001 from review to integration with flai, as its agent or
// the operator does, and commits what the move wrote on main.
func (p *suitesE2EProject) enter(t *testing.T) {
	t.Helper()
	suitesE2ERun(t, p.flai, p.root, "move", "S-0001", suitesE2EState)
	if status, _ := p.lab.status(); status != suitesE2EState {
		t.Fatalf("S-0001 is %s after its move, want %s", status, suitesE2EState)
	}
	suitesE2ECommitMain(t, p.root, "chore: S-0001 in integration")
	if got := suitesE2ERan(t, p.stubs); got != nil {
		t.Fatalf("the move ran the suites %v; only flai serve's state job runs integration's", got)
	}
}

// round is one pass of flai serve's loops over the project: the verify pass
// looks and takes the requests, and the kluster pass, when there is one, looks and runs what it
// queued; then it waits for the state jobs started.
func (p *suitesE2EProject) round() {
	p.lab.lookAndTake()
	if p.kluster != nil {
		klusterRound(p.kluster)
	}
	p.lab.wg.Wait()
}

// wantRan fails t unless the state job ran the rebase, then flai verify
// limited to each of suites, and nothing else, and the stub tiers ran those
// suites once each, in order.
func (p *suitesE2EProject) wantRan(t *testing.T, suites ...string) {
	t.Helper()
	want := []string{"stream sync S-0001"}
	for _, s := range suites {
		want = append(want, "verify S-0001 --all --suite "+s)
	}
	if got := p.ran.taken(); !slices.Equal(got, want) {
		t.Errorf("the state job ran %q, want %q", got, want)
	}
	if got := suitesE2ERan(t, p.stubs); !slices.Equal(got, suites) {
		t.Errorf("the project's tiers ran the suites %v, want %v once each", got, suites)
	}
}

// wantNothingAgain fails t when a further pass of flai serve's loop, with
// the story where it is, runs a suite, a deploy, or a check again, deploys
// being the deploys made so far.
func (p *suitesE2EProject) wantNothingAgain(t *testing.T, deploys int) {
	t.Helper()
	p.round()
	if got := p.ran.taken(); len(got) != 0 {
		t.Errorf("a second pass of flai serve's loop ran %q again for the same entry", got)
	}
	if got := suitesE2ERan(t, p.stubs); len(got) != 0 {
		t.Errorf("a second pass of flai serve's loop ran the suites %v again", got)
	}
	if p.fake != nil {
		if got := p.fake.deploys(); len(got) != deploys {
			t.Errorf("a second pass of flai serve's loop deployed again: %v", got)
		}
		if got := suitesE2EChecksRan(t, p.stubs); len(got) != 0 {
			t.Errorf("a second pass of flai serve's loop ran the checks again: %v", got)
		}
	}
}

// S-0815 criteria 2 and 3, flai serve's part (ADR-0312 §4 and §5): in a
// project rendered from the template with S-0815's workflow file, a story
// moved from review to integration gets the state's job, the one S-0810
// starts, from flai serve's verify pass, which rebases the branch and runs
// this flai's flai verify of the integration and smoke suites once, the
// project's tiers of those suites running once and the fast ones not at
// all. With no kluster: block, and with the kluster host action off, the
// deploy and checks are recorded skipped with the reason and the story stays
// in integration; a failing integration tier sends it back by the state's
// send-back transition with the thread its agent is started on; and with a
// kluster: block, a deploy, checks, and the host action on, entering
// integration deploys the story and runs its checks once, which review and
// in-progress never do, even with no agent namespace free, which bounds
// only the stories in a state of the active kind. A further pass of the
// loop with the story where it is runs nothing again. It builds flai and
// needs real git and the template, so it skips under -short and runs in the
// integration tier.
func TestSuitesE2EEnteringIntegrationRunsTheSlowSuitesAndTheClusterOnce(t *testing.T) {
	if testing.Short() {
		t.Skip("integration: builds flai and renders the template into projects with real git")
	}
	for _, tool := range []string{"git", "sh", "go"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skip(tool + " not installed")
		}
	}
	if _, err := os.Stat(filepath.Join("..", "..", "..", "template", "template.yaml")); err != nil {
		t.Skip("template not present")
	}
	data, err := os.ReadFile(suitesE2EBoard)
	if err != nil {
		t.Fatal(err)
	}
	board := string(data)
	suitesE2EEnv(t)
	flai := buildFlai(t)

	// the steps a job that ran its suites and skipped the cluster records
	skippedCluster := []string{"rebase:passed", "suite integration:passed", "suite smoke:passed", "kluster deploy:skipped", "kluster checks:skipped"}
	for _, c := range []struct {
		name   string
		o      suitesE2EOptions
		deploy string // a word of the skipped deploy's reason
	}{
		{name: "no kluster block", o: suitesE2EOptions{board: board, on: true}, deploy: "no kluster: block"},
		{name: "kluster host action off", o: suitesE2EOptions{board: board, block: suitesE2EKluster}, deploy: "kluster host action is off"},
	} {
		t.Run("the slow suites run once and the cluster is skipped with "+c.name, func(t *testing.T) {
			p := newSuitesE2EProject(t, flai, c.o)
			lab := p.lab
			p.enter(t)
			entry := lab.entered()
			p.round()
			job, ok := lab.stateJob()
			if !ok || job.Kind != closeout.KindState || job.State != suitesE2EState || !job.Entry.Equal(entry) || job.Running() {
				t.Fatalf("the entry into integration had no ended state job: %+v %v", job, ok)
			}
			if !slices.Equal(outcomes(job), skippedCluster) || job.Verdict != closeout.VerdictPassed || job.Outcome != closeout.OutcomeStayedInState {
				t.Errorf("the state job: verdict %s, outcome %s, steps %v; want passed, %s, %v\n%s", job.Verdict, job.Outcome, outcomes(job), closeout.OutcomeStayedInState, skippedCluster, job.Reason)
			}
			p.wantRan(t, "integration", "smoke")
			for label, word := range map[string]string{"kluster deploy": c.deploy, "kluster checks": "kluster deploy is skipped before it"} {
				if s, ok := stepOf(job, label); !ok || !s.Started.IsZero() || !strings.Contains(s.Reason, word) {
					t.Errorf("the step %s: %+v; want it skipped from the start saying %q", label, s, word)
				}
			}
			if status, _ := lab.status(); status != suitesE2EState || lab.sendBacks() != 0 {
				t.Errorf("S-0001 is %s, sent back %d times; a skipped cluster step must leave it in %s", status, lab.sendBacks(), suitesE2EState)
			}
			if th := lab.threadsOn(); len(th) != 0 {
				t.Errorf("a skipped cluster step opened threads: %+v", th)
			}
			if p.fake != nil {
				if got := p.fake.all(); len(got) != 0 {
					t.Errorf("the kluster pass ran %v for a story whose cluster steps are skipped", got)
				}
			}
			p.wantNothingAgain(t, 0)
		})
	}

	t.Run("a failing integration tier sends the story back by integration's send-back transition", func(t *testing.T) {
		p := newSuitesE2EProject(t, flai, suitesE2EOptions{board: board})
		lab := p.lab
		if err := os.WriteFile(filepath.Join(p.stubs, "fail-integration"), nil, 0o644); err != nil {
			t.Fatal(err)
		}
		p.enter(t)
		p.round()
		job, _ := lab.stateJob()
		want := []string{"rebase:passed", "suite integration:failed", "suite smoke:skipped", "kluster deploy:skipped", "kluster checks:skipped"}
		if !slices.Equal(outcomes(job), want) || job.Verdict != closeout.VerdictStopped || job.StoppedAt != "suite integration" || job.Outcome != closeout.OutcomeSentBack || job.Thread == "" {
			t.Errorf("the state job: verdict %s at %q, outcome %s, thread %q, steps %v; want stopped at suite integration, %s, with a thread, %v\n%s",
				job.Verdict, job.StoppedAt, job.Outcome, job.Thread, outcomes(job), closeout.OutcomeSentBack, want, job.Reason)
		}
		p.wantRan(t, "integration")
		if status, by := lab.status(); status != workitem.InProgress || by != storygit.SentBackAuthor || lab.sendBacks() != 1 {
			t.Errorf("S-0001 is %s, last moved by %s, sent back %d times; want it sent back to in-progress once, by %s", status, by, lab.sendBacks(), storygit.SentBackAuthor)
		}
		ths := lab.threadsOn()
		if len(ths) != 1 || ths[0].ID != job.Thread || ths[0].Title != sendback.StateJobTitle("S-0001", suitesE2EState, "suite integration failed") {
			t.Fatalf("the send back's thread: %+v; want one, %q", ths, sendback.StateJobTitle("S-0001", suitesE2EState, "suite integration failed"))
		}
		if text := ths[0].Entries()[0].Text; !strings.Contains(text, "stopped at its step suite integration") || !strings.Contains(text, closeout.StateLogSuffix) {
			t.Errorf("the thread does not name the failing step and the job's log:\n%s", text)
		}
		started := false
		for _, th := range acceptSentBackThreads(lab.repo) {
			started = started || th.ID == job.Thread
		}
		if !started {
			t.Error("flai serve does not start the story's agent on the send back's thread")
		}
		p.wantNothingAgain(t, 0)
	})

	for _, c := range []struct{ name, block string }{
		{name: "", block: suitesE2EKluster},
		// kluster.agent_namespaces bounds only the stories in a state of the
		// active kind (ADR-0292 §4); integration is of the waiting kind, as
		// the acceptance must leave one (ADR-0301 §3), so a story there always
		// has a namespace, and none being free for stories in progress skips
		// nothing of its job
		{name: ", even with no agent namespace free", block: suitesE2EKluster + "  agent_namespaces: 0\n"},
	} {
		t.Run("a configured cluster deploys the story and runs its checks once on entering integration and in no other state"+c.name, func(t *testing.T) {
			p := newSuitesE2EProject(t, flai, suitesE2EOptions{board: board, block: c.block, on: true})
			lab := p.lab

			// in review, which runs nothing, nothing is deployed, checked, or run
			p.round()
			if got := p.fake.all(); len(got) != 0 {
				t.Errorf("the kluster pass ran %v for a story in review, whose state runs nothing", got)
			}
			if _, ok := lab.stateJob(); ok {
				t.Error("review, which runs nothing, started a state job")
			}
			if got := p.ran.taken(); len(got) != 0 {
				t.Errorf("flai serve ran %q for a story in review", got)
			}
			if got := suitesE2EChecksRan(t, p.stubs); len(got) != 0 {
				t.Errorf("the checks ran for a story in review: %v", got)
			}

			p.enter(t)
			lab.pass.lookStates(context.Background())
			lab.awaitStep("kluster deploy")
			klusterRound(p.kluster)
			lab.wg.Wait()
			job, _ := lab.stateJob()
			want := []string{"rebase:passed", "suite integration:passed", "suite smoke:passed", "kluster deploy:passed", "kluster checks:passed"}
			if !slices.Equal(outcomes(job), want) || job.Verdict != closeout.VerdictPassed || job.Outcome != closeout.OutcomeStayedInState {
				t.Errorf("the state job: verdict %s, outcome %s, steps %v; want passed, %s, %v\n%s", job.Verdict, job.Outcome, outcomes(job), closeout.OutcomeStayedInState, want, job.Reason)
			}
			p.wantRan(t, "integration", "smoke")
			head := suitesE2EGit(t, lab.worktree, "rev-parse", "HEAD")
			if got := p.fake.deploys(); !slices.Equal(got, []string{"deploy S-0001 " + head}) {
				t.Errorf("the kluster pass deployed %v, want one deploy of S-0001 at the head the job rebased to, %s", got, head)
			}
			if got := suitesE2EChecksRan(t, p.stubs); !slices.Equal(got, []string{"checks s-0001"}) {
				t.Errorf("the checks ran %v, want once against S-0001's namespace", got)
			}
			if status, _ := lab.status(); status != suitesE2EState || lab.sendBacks() != 0 {
				t.Errorf("S-0001 is %s, sent back %d times; want it left in %s", status, lab.sendBacks(), suitesE2EState)
			}
			if th := lab.threadsOn(); len(th) != 0 {
				t.Errorf("a deploy and checks that passed opened threads: %+v", th)
			}
			p.wantNothingAgain(t, 1)

			// back in progress, which runs nothing, nothing is deployed or checked
			lab.moveAt(workitem.InProgress, "olive", time.Now().Add(time.Second))
			p.round()
			if got := p.fake.deploys(); len(got) != 1 {
				t.Errorf("the kluster pass deployed a story in progress, whose state runs nothing: %v", got)
			}
			if got := suitesE2EChecksRan(t, p.stubs); len(got) != 0 {
				t.Errorf("the checks ran for a story in progress: %v", got)
			}
			if got := p.ran.taken(); len(got) != 0 {
				t.Errorf("flai serve ran %q for a story in progress", got)
			}
		})
	}
}
