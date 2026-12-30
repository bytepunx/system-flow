package kluster

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/workflow"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// fakeDocker is a docker on PATH that logs each call to $FAKE_LOG; lists
// $FAKE_NODES for ps; saves an image as a file naming it; logs what an
// import read on its standard input; and exits 4 for the subcommand
// $FAKE_DOCKER_FAIL.
const fakeDocker = `#!/bin/sh
sub="$1"
if [ "$sub" = "$FAKE_DOCKER_FAIL" ]; then echo "docker: $sub broke" >&2; exit 4; fi
case "$sub" in
  ps) echo "docker $*" >> "$FAKE_LOG"; printf '%b' "$FAKE_NODES" ;;
  save) echo "docker save $4" >> "$FAKE_LOG"; echo "tar of $4" > "$3" ;;
  exec) echo "docker exec $3 $(cat) <- $4 $5 $6 $7 $8 $9" >> "$FAKE_LOG" ;;
esac
`

// fakeStep is a project script: it logs its name, its directory, and its
// arguments to $FAKE_LOG, writes the FLAI_ variables and KUBECONFIG it got to
// $FAKE_ENV/<name>, copies the record $FAKE_RECORD names, when set, to
// $FAKE_ENV/<name>.record, lists acme/<component> in FLAI_KLUSTER_IMAGES for
// a component's build and $FAKE_IMAGES_OUT for the block's build, and exits
// 3 when $FAKE_FAIL names it.
const fakeStep = `#!/bin/sh
name=$(basename "$0" .sh)
echo "$name $(pwd) $*" >> "$FAKE_LOG"
env | grep -E '^(FLAI_|KUBECONFIG=)' | sort > "$FAKE_ENV/$name"
if [ -n "$FAKE_RECORD" ]; then cp "$FAKE_RECORD" "$FAKE_ENV/$name.record"; fi
if [ -n "$FLAI_KLUSTER_COMPONENT" ]; then echo "acme/$FLAI_KLUSTER_COMPONENT:$FLAI_KLUSTER_TAG" > "$FLAI_KLUSTER_IMAGES"
elif [ -n "$FLAI_KLUSTER_IMAGES" ]; then printf '%b' "$FAKE_IMAGES_OUT" > "$FLAI_KLUSTER_IMAGES"; fi
echo "$name ran"
if [ "$name" = "$FAKE_FAIL" ]; then echo "$name broke" >&2; exit 3; fi
`

type deployFixture struct {
	fixture
	worktree, env string
	m             manifest.Manifest
	// branch answers the git show of the story's branch a deploy and a
	// teardown read their kluster: block with (S-0890).
	branch *branchFiles
}

// branchFiles is the Exec of deploySetup's cluster. It answers git show
// <commit>:<path>, as a story's deploy and teardown read the kluster: block
// of their branch (S-0890, I-0447), with what a test committed there, files
// keyed by <commit>:<path> or, for every commit, by <path>; else, for
// system-flow.yaml, with the fixture's manifest as it stands when shown, so
// that a branch's block is main's unless a test says otherwise; else with the
// file of the main checkout, root. It fails for a commit in gone, as git does
// for one it no longer has, and runs every other program as System does.
type branchFiles struct {
	System
	root, name string
	kluster    *manifest.Kluster
	files      map[string]string
	gone       map[string]bool
	// shown is each git show answered, as <dir> <commit>:<path>.
	shown []string
}

func (b *branchFiles) Command(ctx context.Context, c Cmd) error {
	if c.Name != "git" || len(c.Args) != 2 || c.Args[0] != "show" {
		return b.System.Command(ctx, c)
	}
	b.shown = append(b.shown, c.Dir+" "+c.Args[1])
	commit, path, _ := strings.Cut(c.Args[1], ":")
	if b.gone[commit] {
		fmt.Fprintf(c.Out, "fatal: invalid object name '%s'.\n", commit)
		return errors.New("exit status 128")
	}
	data, ok := b.files[c.Args[1]]
	if !ok {
		data, ok = b.files[path]
	}
	if !ok && path == "system-flow.yaml" {
		// JSON is YAML, and the block's JSON keys are its YAML keys
		raw, err := json.Marshal(map[string]any{"version": 1, "name": b.name, "kluster": b.kluster})
		if err != nil {
			return err
		}
		data, ok = string(raw), true
	}
	if !ok {
		raw, err := os.ReadFile(filepath.Join(b.root, filepath.FromSlash(path)))
		if err != nil {
			fmt.Fprintf(c.Out, "fatal: path '%s' does not exist in '%s'\n", path, commit)
			return errors.New("exit status 128")
		}
		data = string(raw)
	}
	_, err := io.WriteString(c.Out, data)
	return err
}

// branchManifest is the authstar manifest on a story's branch, with the
// kluster: block whose config is integration/kluster.yaml and whose other
// keys block gives, each line indented two spaces.
func branchManifest(block string) string {
	return "version: 1\nname: authstar\nkluster:\n  config: integration/kluster.yaml\n" + block
}

const (
	commitA = "0123456789abcdef0123456789abcdef01234567"
	commitB = "fedcba9876543210fedcba9876543210fedcba98"
)

// clusterKubeconfig is flai's kubeconfig of a cluster that is up: another
// cluster's context first and current, then authstar-integration's, whose
// cluster has a server and a certificate authority, and an admin user of
// fake credentials.
const clusterKubeconfig = `apiVersion: v1
kind: Config
clusters:
- cluster:
    server: https://10.0.0.9:6443
  name: k3d-other
- cluster:
    certificate-authority-data: RkFLRS1DQQ==
    server: https://0.0.0.0:6550
  name: k3d-authstar-integration
contexts:
- context:
    cluster: k3d-other
    user: admin@k3d-other
  name: k3d-other
- context:
    cluster: k3d-authstar-integration
    user: admin@k3d-authstar-integration
  name: k3d-authstar-integration
current-context: k3d-other
users:
- name: admin@k3d-authstar-integration
  user:
    client-certificate-data: RkFLRS1DRVJU
    client-key-data: RkFLRS1LRVk=
`

// fakeToken is the token the fake kubectl gives create token, unless a test
// sets $FAKE_TOKEN to another; neither is a real token.
const fakeToken = "fake-token-1"

// deploySetup makes a project with a cluster that is up, whose kept
// kubeconfig the probe finds answering, a story's worktree with build and
// deploy scripts, and a fake docker and kubectl first on PATH, with two nodes
// of the cluster and one other container.
func deploySetup(t *testing.T) deployFixture {
	t.Helper()
	f := deployFixture{fixture: setup(t, authstarConfig), worktree: resolvedTempDir(t), env: t.TempDir()}
	f.c.probe = func(context.Context, kubeCluster) error { return nil }
	bin := t.TempDir()
	for name, script := range map[string]string{"docker": fakeDocker, "kubectl": fakeKubectl} {
		if err := os.WriteFile(filepath.Join(bin, name), []byte(script), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	if err := os.MkdirAll(filepath.Join(f.worktree, "scripts"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"build", "deploy"} {
		if err := os.WriteFile(filepath.Join(f.worktree, "scripts", s+".sh"), []byte(fakeStep), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.MkdirAll(filepath.Dir(KubeconfigPath(f.root)), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(KubeconfigPath(f.root), []byte(clusterKubeconfig), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("FAKE_ENV", f.env)
	t.Setenv("FAKE_KUBECTL_FAIL", "")
	t.Setenv("FAKE_TOKEN", fakeToken)
	t.Setenv("FAKE_NODES", `k3d-authstar-integration-server-0 server\nk3d-authstar-integration-agent-0 agent\nk3d-authstar-integration-serverlb loadbalancer\n`)
	t.Setenv("FAKE_IMAGES_OUT", `authstar/tower:s-0578-0123456789ab\n\nauthstar/gate:s-0578-0123456789ab\n`)
	t.Setenv("FAKE_DOCKER_FAIL", "")
	f.m = manifest.Manifest{Name: "authstar", Kluster: &manifest.Kluster{
		Config: "integration/kluster.yaml",
		Build:  []string{"scripts/build.sh", "--all"},
		Deploy: []string{"scripts/deploy.sh"},
	}}
	f.branch = &branchFiles{root: f.root, name: f.m.Name, kluster: f.m.Kluster, files: map[string]string{}, gone: map[string]bool{}}
	f.c.Exec = f.branch
	return f
}

func (f deployFixture) envOf(t *testing.T, step string) map[string]string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(f.env, step))
	if err != nil {
		t.Fatalf("%s did not run: %v", step, err)
	}
	m := map[string]string{}
	for _, l := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		k, v, _ := strings.Cut(l, "=")
		m[k] = v
	}
	return m
}

func TestDeployBuildsLoadsAndDeploysIntoTheStorysNamespace(t *testing.T) {
	f := deploySetup(t)
	var out bytes.Buffer
	r, err := f.c.Deploy(context.Background(), f.m, "S-0578", "review", f.worktree, commitA, &out)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"build " + f.worktree + " --all",
		"docker ps --filter label=k3d.cluster=authstar-integration --format {{.Names}} {{.Label \"k3d.role\"}}",
		"docker save authstar/tower:s-0578-0123456789ab",
		"docker exec k3d-authstar-integration-server-0 tar of authstar/tower:s-0578-0123456789ab <- ctr -n k8s.io images import -",
		"docker exec k3d-authstar-integration-agent-0 tar of authstar/tower:s-0578-0123456789ab <- ctr -n k8s.io images import -",
		"docker save authstar/gate:s-0578-0123456789ab",
		"docker exec k3d-authstar-integration-server-0 tar of authstar/gate:s-0578-0123456789ab <- ctr -n k8s.io images import -",
		"docker exec k3d-authstar-integration-agent-0 tar of authstar/gate:s-0578-0123456789ab <- ctr -n k8s.io images import -",
		"deploy " + f.worktree + " ", // no longer the last line, so its arguments' space is kept
		applyS0578 + KubeconfigPath(f.root),
		tokenS0578 + KubeconfigPath(f.root),
	}
	if got := f.calls(t); !slices.Equal(got, want) {
		t.Errorf("build, then each image into each node, then deploy, in the worktree, then the namespace's kubeconfig made:\n got %q\nwant %q", got, want)
	}
	env := f.envOf(t, "deploy")
	wantEnv := map[string]string{
		"FLAI_STORY":             "S-0578",
		"FLAI_KLUSTER_NAME":      "authstar-integration",
		"FLAI_KLUSTER_NAMESPACE": "s-0578",
		"FLAI_KLUSTER_PREFIX":    "s0578_",
		"FLAI_KLUSTER_COMMIT":    commitA,
		"FLAI_KLUSTER_TAG":       "s-0578-0123456789ab",
		"FLAI_KLUSTER_STATE":     StatePath(f.root, "s-0578"),
		"KUBECONFIG":             KubeconfigPath(f.root),
		"FLAI_KLUSTER_CONTEXT":   "k3d-authstar-integration",
	}
	for k, v := range wantEnv {
		if env[k] != v {
			t.Errorf("deploy gets %s=%q, got %q", k, v, env[k])
		}
	}
	if _, ok := env["FLAI_KLUSTER_IMAGES"]; ok {
		t.Error("only build gets FLAI_KLUSTER_IMAGES")
	}
	if b := f.envOf(t, "build"); b["FLAI_KLUSTER_IMAGES"] == "" || b["FLAI_KLUSTER_TAG"] != "s-0578-0123456789ab" {
		t.Errorf("build gets the images file and the variables: %v", b)
	}
	if fi, err := os.Stat(StatePath(f.root, "s-0578")); err != nil || !fi.IsDir() {
		t.Errorf("the namespace's state folder is made: %v", err)
	}

	if r.Outcome != OutcomePassed || r.Story != "S-0578" || r.Namespace != "s-0578" || r.Commit != commitA || r.Tag != "s-0578-0123456789ab" || r.Checkout != f.worktree || r.EndedAt.IsZero() || r.FailedStep != "" {
		t.Errorf("the record says what was deployed and that it passed: %+v", r)
	}
	if !slices.Equal(r.Images, []string{"authstar/tower:s-0578-0123456789ab", "authstar/gate:s-0578-0123456789ab"}) {
		t.Errorf("the record names the images: %q", r.Images)
	}
	var names []string
	for _, s := range r.Steps {
		names = append(names, s.Name+"="+s.Outcome)
		if s.Log != LogPath(f.root, "s-0578", s.Name) {
			t.Errorf("step %s logs to %s, got %s", s.Name, LogPath(f.root, "s-0578", s.Name), s.Log)
		}
	}
	if !slices.Equal(names, []string{"build=passed", "load=passed", "deploy=passed"}) {
		t.Errorf("the record has the three steps: %q", names)
	}
	if data, _ := os.ReadFile(LogPath(f.root, "s-0578", StepBuild)); !strings.Contains(string(data), "build ran") {
		t.Errorf("build's output is in its log: %q", data)
	}
	if data, _ := os.ReadFile(LogPath(f.root, "s-0578", StepLoad)); !strings.Contains(string(data), "loading authstar/gate:s-0578-0123456789ab into k3d-authstar-integration-agent-0") {
		t.Errorf("the load is logged: %q", data)
	}
	if !strings.Contains(out.String(), "s-0578: deploy, log "+LogPath(f.root, "s-0578", StepDeploy)) {
		t.Errorf("each step is named as it starts: %q", out.String())
	}

	kept, ok, err := ReadRecord(f.root, "s-0578")
	if err != nil || !ok || kept.Outcome != OutcomePassed || kept.Commit != commitA || len(kept.Steps) != 3 {
		t.Errorf("the record is kept: %+v %v %v", kept, ok, err)
	}
	data, err := os.ReadFile(RecordPath(f.root, "s-0578"))
	if err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{`"story": "S-0578"`, `"namespace": "s-0578"`, `"commit":`, `"images":`, `"started_at":`, `"ended_at":`, `"outcome": "passed"`, `"steps":`, `"log":`} {
		if !strings.Contains(string(data), field) {
			t.Errorf("the record's JSON has %s:\n%s", field, data)
		}
	}
	if _, ok := Running(f.root); ok {
		t.Error("no job runs once the deploy ends")
	}
}

func TestADeployStopsAtTheStepThatFails(t *testing.T) {
	for _, tc := range []struct {
		step, fail, dockerFail string
		code                   int
		ran                    string
	}{
		{step: StepBuild, fail: "build", code: 3, ran: "build"},
		{step: StepLoad, dockerFail: "save", code: 4, ran: "build,docker"},
		{step: StepDeploy, fail: "deploy", code: 3, ran: "build,docker,docker,docker,docker,docker,docker,docker,deploy"},
	} {
		t.Run(tc.step, func(t *testing.T) {
			f := deploySetup(t)
			t.Setenv("FAKE_FAIL", tc.fail)
			t.Setenv("FAKE_DOCKER_FAIL", tc.dockerFail)
			r, err := f.c.Deploy(context.Background(), f.m, "S-0578", "in-progress", f.worktree, commitA, &bytes.Buffer{})
			var se *StepError
			if !errors.As(err, &se) || se.Step != tc.step {
				t.Fatalf("the %s step's failure is a StepError naming it: %v", tc.step, err)
			}
			log := LogPath(f.root, "s-0578", tc.step)
			if !strings.Contains(err.Error(), "the "+tc.step+" step") || !strings.Contains(err.Error(), log) {
				t.Errorf("the error names the step and its log: %v", err)
			}
			if se.ExitCode != tc.code || !strings.Contains(err.Error(), "exit code "+strconv.Itoa(tc.code)) {
				t.Errorf("the error names the exit code %d: %v", tc.code, err)
			}
			var ran []string
			for _, c := range f.calls(t) {
				ran = append(ran, strings.Fields(c)[0])
			}
			if strings.Join(ran, ",") != tc.ran {
				t.Errorf("nothing runs after the failing step: %q", ran)
			}
			if r.Outcome != OutcomeFailed || r.FailedStep != tc.step || r.Error == "" {
				t.Errorf("the record says the deploy failed at %s: %+v", tc.step, r)
			}
			kept, _, _ := ReadRecord(f.root, "s-0578")
			if kept.Outcome != OutcomeFailed || kept.FailedStep != tc.step || kept.ExitCode != se.ExitCode {
				t.Errorf("the kept record says so too: %+v", kept)
			}
			var after bool
			for _, s := range kept.Steps {
				switch {
				case s.Name == tc.step:
					after = true
					if s.Outcome != OutcomeFailed {
						t.Errorf("the failing step is recorded failed: %+v", s)
					}
				case after && s.Outcome != OutcomeSkipped:
					t.Errorf("a step after the failing one is recorded skipped: %+v", s)
				case !after && s.Outcome != OutcomePassed:
					t.Errorf("a step before the failing one is recorded passed: %+v", s)
				}
			}
			if len(kept.Steps) != 3 {
				t.Errorf("the record keeps every step of the plan: %+v", kept.Steps)
			}
		})
	}
}

func TestALoadFailsWhenNoNodeRuns(t *testing.T) {
	f := deploySetup(t)
	t.Setenv("FAKE_NODES", `k3d-other-serverlb loadbalancer\n`)
	_, err := f.c.Deploy(context.Background(), f.m, "S-0578", "review", f.worktree, commitA, &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "the load step") || !strings.Contains(err.Error(), "flai kluster up") {
		t.Errorf("a load with no node says to bring the cluster up: %v", err)
	}
}

func TestADeployRefusesAStoryNotInProgressOrReview(t *testing.T) {
	f := deploySetup(t)
	for _, status := range []string{"backlog", "ready", "done", "cancelled"} {
		_, err := f.c.Deploy(context.Background(), f.m, "S-0578", status, f.worktree, commitA, &bytes.Buffer{})
		if err == nil || !strings.Contains(err.Error(), "S-0578 is "+status) || !strings.Contains(err.Error(), "in progress or in review") {
			t.Errorf("a story that is %s is refused: %v", status, err)
		}
	}
	if calls := f.calls(t); len(calls) != 0 {
		t.Errorf("nothing runs for a refused story: %q", calls)
	}
	if _, ok, _ := ReadRecord(f.root, "s-0578"); ok {
		t.Error("a refused story is not recorded")
	}
	if _, err := f.c.Deploy(context.Background(), f.m, "T-0578", "review", f.worktree, commitA, &bytes.Buffer{}); err == nil || !strings.Contains(err.Error(), "not a story ID") {
		t.Errorf("a task's ID is refused: %v", err)
	}
	if _, err := f.c.Deploy(context.Background(), f.m, "S-0578", "review", f.worktree, "main", &bytes.Buffer{}); err == nil || !strings.Contains(err.Error(), "whole hash") {
		t.Errorf("a commit that is not a hash is refused: %v", err)
	}
	if err := os.Remove(KubeconfigPath(f.root)); err != nil {
		t.Fatal(err)
	}
	if _, err := f.c.Deploy(context.Background(), f.m, "S-0578", "review", f.worktree, commitA, &bytes.Buffer{}); err == nil || !strings.Contains(err.Error(), "flai kluster up") {
		t.Errorf("a cluster with no kubeconfig says to bring it up: %v", err)
	}
}

func TestADeployRefusesWhileAnotherJobRuns(t *testing.T) {
	f := deploySetup(t)
	started := time.Date(2026, 11, 7, 2, 0, 0, 0, time.UTC)
	release, err := acquire(f.root, Job{Kind: "promote", Namespace: "authstar", StartedAt: started, PID: 4242})
	if err != nil {
		t.Fatal(err)
	}
	if j, ok := Running(f.root); !ok || j.Kind != "promote" || j.Namespace != "authstar" {
		t.Errorf("the running job is seen: %+v %v", j, ok)
	}
	_, err = f.c.Deploy(context.Background(), f.m, "S-0578", "review", f.worktree, commitA, &bytes.Buffer{})
	if !errors.Is(err, ErrBusy) || !strings.Contains(err.Error(), "a promote of the namespace authstar") || !strings.Contains(err.Error(), "2026-11-07T02:00:00Z") || !strings.Contains(err.Error(), "4242") {
		t.Errorf("a second job is refused, naming the one that runs: %v", err)
	}
	if calls := f.calls(t); len(calls) != 0 {
		t.Errorf("nothing runs while another job holds the lock: %q", calls)
	}
	release()
	if _, ok := Running(f.root); ok {
		t.Error("no job runs once it is released")
	}
	if _, err := f.c.Deploy(context.Background(), f.m, "S-0578", "review", f.worktree, commitA, &bytes.Buffer{}); err != nil {
		t.Errorf("a deploy runs once the lock is free: %v", err)
	}
}

func TestAJobFileLeftBehindIsNotRunning(t *testing.T) {
	f := deploySetup(t)
	if err := os.MkdirAll(Dir(f.root), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(jobPath(f.root), []byte(`{"kind":"deploy","namespace":"s-0001"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, ok := Running(f.root); ok {
		t.Error("a job file no process holds the lock for is not a running job")
	}
}

func TestADeployWithoutABuildLoadsNothing(t *testing.T) {
	f := deploySetup(t)
	f.m.Kluster.Build = nil
	r, err := f.c.Deploy(context.Background(), f.m, "S-0578", "review", f.worktree, commitA, &bytes.Buffer{})
	if err != nil {
		t.Fatal(err)
	}
	if got := f.calls(t); !slices.Equal(got, []string{"deploy " + f.worktree + " ", applyS0578 + KubeconfigPath(f.root), tokenS0578 + KubeconfigPath(f.root)}) {
		t.Errorf("only deploy runs, then the namespace's kubeconfig is made: %q", got)
	}
	if len(r.Images) != 0 || r.Steps[0].Outcome != OutcomeSkipped || r.Steps[1].Outcome != OutcomeSkipped || r.Steps[2].Outcome != OutcomePassed {
		t.Errorf("build and load are skipped, and no image is recorded: %+v", r)
	}
}

// componentSetup is deploySetup with three components, a, b, and c, each
// built by its own script, scripts/build-<name>.sh, in place of the block's
// build.
func componentSetup(t *testing.T) deployFixture {
	t.Helper()
	f := deploySetup(t)
	f.m.Kluster.Build = nil
	for _, name := range []string{"a", "b", "c"} {
		script := filepath.Join(f.worktree, "scripts", "build-"+name+".sh")
		if err := os.WriteFile(script, []byte(fakeStep), 0o755); err != nil {
			t.Fatal(err)
		}
		f.m.Kluster.Components = append(f.m.Kluster.Components, manifest.KlusterComponent{Name: name, Build: []string{"scripts/build-" + name + ".sh", name}})
	}
	return f
}

func stepNames(steps []Step) []string {
	var names []string
	for _, s := range steps {
		names = append(names, s.Name+"="+s.Outcome)
	}
	return names
}

// S-0595: each component builds as its own step, build-<name>, with its own
// log and images file and FLAI_KLUSTER_COMPONENT, and one load takes every
// image they listed (ADR-0263).
func TestADeployBuildsEachComponentAsItsOwnStep(t *testing.T) {
	f := componentSetup(t)
	r, err := f.c.Deploy(context.Background(), f.m, "S-0578", "review", f.worktree, commitA, &bytes.Buffer{})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := stepNames(r.Steps), []string{"build-a=passed", "build-b=passed", "build-c=passed", "load=passed", "deploy=passed"}; !slices.Equal(got, want) {
		t.Errorf("one build step per component, then load and deploy:\n got %q\nwant %q", got, want)
	}
	for _, name := range []string{"a", "b", "c"} {
		step := ComponentStep(name)
		data, err := os.ReadFile(LogPath(f.root, "s-0578", step))
		if err != nil || !strings.Contains(string(data), step+" ran") {
			t.Errorf("%s's output is in its own log: %q %v", step, data, err)
		}
		env := f.envOf(t, step)
		if env["FLAI_KLUSTER_COMPONENT"] != name || env["FLAI_KLUSTER_IMAGES"] != filepath.Join(LogDir(f.root, "s-0578"), "images-"+name) {
			t.Errorf("%s gets its component and its own images file: %v", step, env)
		}
	}
	if _, ok := f.envOf(t, "deploy")["FLAI_KLUSTER_COMPONENT"]; ok {
		t.Error("only a component's build gets FLAI_KLUSTER_COMPONENT")
	}
	want := []string{"acme/a:s-0578-0123456789ab", "acme/b:s-0578-0123456789ab", "acme/c:s-0578-0123456789ab"}
	if !slices.Equal(r.Images, want) {
		t.Errorf("the record names every component's images: %q", r.Images)
	}
	var saved []string
	for _, c := range f.calls(t) {
		if strings.HasPrefix(c, "docker save ") {
			saved = append(saved, strings.TrimPrefix(c, "docker save "))
		}
	}
	if !slices.Equal(saved, want) {
		t.Errorf("one load takes every component's images: %q", saved)
	}
}

// S-0595: a component whose build fails stops the deploy, and the steps after
// it are recorded skipped.
func TestAComponentThatFailsSkipsTheStepsAfterIt(t *testing.T) {
	f := componentSetup(t)
	t.Setenv("FAKE_FAIL", "build-b")
	r, err := f.c.Deploy(context.Background(), f.m, "S-0578", "review", f.worktree, commitA, &bytes.Buffer{})
	var se *StepError
	if !errors.As(err, &se) || se.Step != "build-b" || se.ExitCode != 3 {
		t.Fatalf("build-b's failure is a StepError naming it: %v", err)
	}
	if got, want := stepNames(r.Steps), []string{"build-a=passed", "build-b=failed", "build-c=skipped", "load=skipped", "deploy=skipped"}; !slices.Equal(got, want) {
		t.Errorf("the steps after the failing component are skipped:\n got %q\nwant %q", got, want)
	}
	kept, _, _ := ReadRecord(f.root, "s-0578")
	if kept.FailedStep != "build-b" || kept.Outcome != OutcomeFailed || !slices.Equal(stepNames(kept.Steps), stepNames(r.Steps)) {
		t.Errorf("the kept record says so too: %+v", kept)
	}
	var ran []string
	for _, c := range f.calls(t) {
		ran = append(ran, strings.Fields(c)[0])
	}
	if !slices.Equal(ran, []string{"build-a", "build-b"}) {
		t.Errorf("nothing runs after build-b: %q", ran)
	}
}

// S-0595: the record lists every step as pending before the first runs, and
// the step that runs as running, with its start and its log, while it runs
// (ADR-0263).
func TestTheRecordListsEveryStepPendingAndTheOneThatRuns(t *testing.T) {
	f := componentSetup(t)
	t.Setenv("FAKE_RECORD", RecordPath(f.root, "s-0578"))
	if _, err := f.c.Deploy(context.Background(), f.m, "S-0578", "review", f.worktree, commitA, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	read := func(step string) Record {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(f.env, step+".record"))
		if err != nil {
			t.Fatalf("%s saw no record: %v", step, err)
		}
		var r Record
		if err := json.Unmarshal(data, &r); err != nil {
			t.Fatal(err)
		}
		return r
	}
	first := read("build-a")
	if got, want := stepNames(first.Steps), []string{"build-a=running", "build-b=pending", "build-c=pending", "load=pending", "deploy=pending"}; !slices.Equal(got, want) {
		t.Errorf("while the first step runs:\n got %q\nwant %q", got, want)
	}
	if s := first.Steps[0]; s.StartedAt.IsZero() || s.Log != LogPath(f.root, "s-0578", "build-a") || !s.EndedAt.IsZero() {
		t.Errorf("the running step has its start and its log and no end: %+v", s)
	}
	if s := first.Steps[1]; !s.StartedAt.IsZero() || s.Log != "" {
		t.Errorf("a pending step has no start and no log: %+v", s)
	}
	if first.Outcome != OutcomeRunning {
		t.Errorf("the deployment runs: %+v", first)
	}
	if got, want := stepNames(read("deploy").Steps), []string{"build-a=passed", "build-b=passed", "build-c=passed", "load=passed", "deploy=running"}; !slices.Equal(got, want) {
		t.Errorf("while deploy runs:\n got %q\nwant %q", got, want)
	}
	data, err := os.ReadFile(filepath.Join(f.env, "build-a.record"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(data), `"started_at"`) != 2 {
		t.Errorf("only the deployment and the running step have a start in the JSON:\n%s", data)
	}
}

// S-0595: the block's single build keeps its step, build, in the plan.
func TestASingleBuildIsPlannedAsBuildLoadDeploy(t *testing.T) {
	f := deploySetup(t)
	t.Setenv("FAKE_RECORD", RecordPath(f.root, "s-0578"))
	if _, err := f.c.Deploy(context.Background(), f.m, "S-0578", "review", f.worktree, commitA, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(f.env, "build.record"))
	if err != nil {
		t.Fatal(err)
	}
	var r Record
	if err := json.Unmarshal(data, &r); err != nil {
		t.Fatal(err)
	}
	if got, want := stepNames(r.Steps), []string{"build=running", "load=pending", "deploy=pending"}; !slices.Equal(got, want) {
		t.Errorf("while build runs:\n got %q\nwant %q", got, want)
	}
	if e := f.envOf(t, "build"); e["FLAI_KLUSTER_IMAGES"] != filepath.Join(LogDir(f.root, "s-0578"), "images") || e["FLAI_KLUSTER_COMPONENT"] != "" {
		t.Errorf("the block's build keeps its images file and names no component: %v", e)
	}
}

func TestARedeployAtANewCommitReplacesTheRecord(t *testing.T) {
	f := deploySetup(t)
	if _, err := f.c.Deploy(context.Background(), f.m, "S-0578", "review", f.worktree, commitA, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	t.Setenv("FAKE_FAIL", "deploy")
	if _, err := f.c.Deploy(context.Background(), f.m, "S-0578", "review", f.worktree, commitB, &bytes.Buffer{}); err == nil {
		t.Fatal("the second deploy fails at deploy")
	}
	r, ok, err := ReadRecord(f.root, "s-0578")
	if err != nil || !ok {
		t.Fatal(ok, err)
	}
	if r.Commit != commitB || r.Tag != "s-0578-fedcba987654" || r.Outcome != OutcomeFailed || len(r.Steps) != 3 {
		t.Errorf("the record is the second deploy's alone: %+v", r)
	}
	if e := f.envOf(t, "deploy"); e["FLAI_KLUSTER_TAG"] != "s-0578-fedcba987654" {
		t.Errorf("the second deploy is tagged with its commit: %v", e)
	}
}

func TestTheChecksOutcomeIsKeptInTheRecordUntilTheNextDeploy(t *testing.T) {
	f := deploySetup(t)
	log := filepath.Join(f.root, "checks", "S-0578.log")
	if err := RecordChecks(f.root, "s-0578", commitA, OutcomePassed, log, "agent-S-0578"); err == nil || !strings.Contains(err.Error(), "no deployment record") {
		t.Errorf("checks kept for a namespace never deployed: %v", err)
	}
	if _, err := f.c.Deploy(context.Background(), f.m, "S-0578", "review", f.worktree, commitA, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	if err := RecordChecks(f.root, "s-0578", commitB, OutcomePassed, log, "agent-S-0578"); err == nil || !strings.Contains(err.Error(), "deployed again, at 0123456789ab") {
		t.Errorf("checks at another commit than the deploy's were kept: %v", err)
	}
	if err := RecordChecks(f.root, "s-0578", commitA, OutcomeFailed, log, "agent-S-0578"); err != nil {
		t.Fatal(err)
	}
	r, _, err := ReadRecord(f.root, "s-0578")
	if err != nil || r.ChecksCommit != commitA || r.ChecksOutcome != OutcomeFailed || r.ChecksLog != log || r.ChecksAskedBy != "agent-S-0578" || r.Outcome != OutcomePassed || len(r.Steps) != 3 {
		t.Errorf("the record keeps the deploy and the checks' outcome: %+v %v", r, err)
	}
	if _, err := f.c.Deploy(context.Background(), f.m, "S-0578", "review", f.worktree, commitA, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	if r, _, _ := ReadRecord(f.root, "s-0578"); r.ChecksCommit != "" || r.ChecksOutcome != "" || r.ChecksLog != "" || r.ChecksAskedBy != "" {
		t.Errorf("a deploy clears the checks' outcome: %+v", r)
	}
}

func TestAcceptGate(t *testing.T) {
	deployed := Record{Story: "S-0578", Namespace: "s-0578", Commit: commitA, Outcome: OutcomePassed}
	with := func(edit func(*Record)) *Record {
		r := deployed
		edit(&r)
		return &r
	}
	cases := []struct {
		name     string
		record   *Record
		checksOn bool
		want     []string // the reason holds each; none when the gate passes
	}{
		{"deploy and checks passed at the head", with(func(r *Record) { r.ChecksCommit, r.ChecksOutcome = commitA, OutcomePassed }), true, nil},
		{"checks off", &deployed, false, nil},
		{"checks off, their failure aside", with(func(r *Record) { r.ChecksCommit, r.ChecksOutcome = commitA, OutcomeFailed }), false, nil},
		{"no record", nil, true, []string{"s-0578 was never deployed"}},
		{"deploy at another commit", with(func(r *Record) {
			r.Commit, r.ChecksCommit, r.ChecksOutcome = commitB, commitB, OutcomePassed
		}), true, []string{"last deploy", "at fedcba987654", "not at the story's head 0123456789ab", "it passed", "git no longer has fedcba987654"}},
		{"deploy failed", with(func(r *Record) { r.Outcome, r.FailedStep = OutcomeFailed, StepDeploy }), false, []string{"the deploy of S-0578", "at 0123456789ab failed at the deploy step"}},
		{"deploy failed before its first step", with(func(r *Record) { r.Outcome = OutcomeFailed }), true, []string{"the deploy of S-0578", "failed before its first step"}},
		{"deploy interrupted", with(func(r *Record) { r.Outcome = OutcomeRunning }), true, []string{"the deploy of S-0578", "was interrupted"}},
		{"teardown failed", with(func(r *Record) { r.Outcome, r.FailedStep = OutcomeFailed, StepTeardown }), true, []string{"the teardown of S-0578", "failed at the teardown step"}},
		{"checks failed", with(func(r *Record) { r.ChecksCommit, r.ChecksOutcome = commitA, OutcomeFailed }), true, []string{"deploy of S-0578", "at 0123456789ab passed", "checks run against it there ended failed"}},
		{"checks timed out", with(func(r *Record) { r.ChecksCommit, r.ChecksOutcome = commitA, "timed-out" }), true, []string{"checks run against it there ended timed-out"}},
		{"checks not run", &deployed, true, []string{"deploy of S-0578", "at 0123456789ab passed", "no checks run against it has ended there yet"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			root := t.TempDir()
			if c.record != nil {
				if err := writeRecord(root, *c.record); err != nil {
					t.Fatal(err)
				}
			}
			ok, reason, err := AcceptGate(newGraphGit(""), root, evManifest(), "s-0578", commitA, c.checksOn)
			if err != nil {
				t.Fatal(err)
			}
			if ok != (c.want == nil) {
				t.Fatalf("ok = %v, reason %q", ok, reason)
			}
			if ok && reason != "" {
				t.Errorf("a gate that passes gives the reason %q", reason)
			}
			for _, w := range c.want {
				if !strings.Contains(reason, w) {
					t.Errorf("reason %q does not say %q", reason, w)
				}
			}
		})
	}
}

func TestAcceptGateRefusesAStoryWithNoBranchOrNoID(t *testing.T) {
	root := t.TempDir()
	if ok, reason, err := AcceptGate(newGraphGit(""), root, evManifest(), "S-0578", "", true); ok || err != nil || !strings.Contains(reason, "no branch story/S-0578") {
		t.Errorf("no head: %v %q %v", ok, reason, err)
	}
	if _, _, err := AcceptGate(newGraphGit(""), root, evManifest(), "main", commitA, true); err == nil {
		t.Error("a name that is no story ID was gated")
	}
}

// ADR-0292 §3: the gate takes a deploy and a checks run at a commit followed
// only by changes under the design, docs, and wip folders, such as the
// issues a close-out commits, as at the head; one followed by a change
// outside them is not, and the reason says which path; a diff git cannot
// take is an error.
func TestAcceptGateTakesARecordFollowedOnlyByDesignDocsAndWipAsAtTheHead(t *testing.T) {
	cases := []struct {
		name             string
		commit, checksAt string
		head             string
		want             []string // the reason holds each; none when the gate passes
	}{
		{"deploy and checks at the head", evC3, evC3, evC3, nil},
		{"deploy and checks followed by design/issues", evC2, evC2, evC3, nil},
		{"deploy followed by a code commit", evC2, evC2, evC4, []string{"last deploy", "not at the story's head 444444444444", "it passed", "flai/internal/kluster/deploy.go"}},
		{"checks at an older commit followed by code", evC3, evC1, evC3, []string{"no checks run against it has ended there yet", "its last, at 111111111111, ended passed", "flai/internal/kluster/evidence.go"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			root := t.TempDir()
			evRecord(t, root, c.commit, OutcomePassed, c.checksAt, OutcomePassed)
			ok, reason, err := AcceptGate(newGraphGit(c.head), root, evManifest(), "S-0662", c.head, true)
			if err != nil {
				t.Fatal(err)
			}
			if ok != (c.want == nil) {
				t.Fatalf("ok = %v, reason %q", ok, reason)
			}
			for _, w := range c.want {
				if !strings.Contains(reason, w) {
					t.Errorf("reason %q does not say %q", reason, w)
				}
			}
		})
	}

	root := t.TempDir()
	evRecord(t, root, evC2, OutcomePassed, evC2, OutcomePassed)
	git := newGraphGit(evC3)
	git.diffErr = errors.New("exit status 128")
	if ok, _, err := AcceptGate(git, root, evManifest(), "S-0662", evC3, true); ok || err == nil || !strings.Contains(err.Error(), "exit status 128") {
		t.Errorf("a diff git cannot take: ok %v, err %v", ok, err)
	}
}

// I-0362, ADR-0292 §3: a story entering review needs nothing when its deploy
// passed at the head, with its checks while they are on; the checks alone
// when its deploy passed at the head and its checks did not, never ran, or
// ran at a commit not at the head; and a deploy otherwise. A record followed
// only by design, docs, and wip changes is at the head.
func TestReviewNeeds(t *testing.T) {
	cases := []struct {
		name            string
		record          bool
		commit, outcome string
		checksAt        string
		checksOutcome   string
		head            string
		checksOn        bool
		want            ReviewNeed
		reason          string // the reason holds it; empty for nothing
	}{
		{"deploy and checks passed at the head", true, evC3, OutcomePassed, evC3, OutcomePassed, evC3, true, NeedNothing, ""},
		{"checks failed at the head", true, evC3, OutcomePassed, evC3, OutcomeFailed, evC3, true, NeedChecks, "checks run against it there ended failed"},
		{"checks failed, checks off", true, evC3, OutcomePassed, evC3, OutcomeFailed, evC3, false, NeedNothing, ""},
		{"checks never ran", true, evC3, OutcomePassed, "", "", evC3, true, NeedChecks, "no checks run against it has ended there yet"},
		{"checks never ran, checks off", true, evC3, OutcomePassed, "", "", evC3, false, NeedNothing, ""},
		{"checks at an older commit followed by code", true, evC3, OutcomePassed, evC1, OutcomePassed, evC3, true, NeedChecks, "its last, at 111111111111, ended passed"},
		{"deploy followed only by design/issues, checks failed", true, evC2, OutcomePassed, evC2, OutcomeFailed, evC3, true, NeedChecks, "ended failed"},
		{"deploy followed only by design/issues, checks never ran", true, evC2, OutcomePassed, "", "", evC3, true, NeedChecks, "no checks run"},
		{"deploy followed only by design/issues, checks passed", true, evC2, OutcomePassed, evC2, OutcomePassed, evC3, true, NeedNothing, ""},
		{"deploy followed by a code commit", true, evC2, OutcomePassed, evC2, OutcomePassed, evC4, true, NeedDeploy, "not at the story's head 444444444444"},
		{"deploy failed at the head", true, evC3, OutcomeFailed, "", "", evC3, true, NeedDeploy, "failed"},
		{"deploy failed at the head, checks off", true, evC3, OutcomeFailed, "", "", evC3, false, NeedDeploy, "failed"},
		// ADR-0335 §2: what flai serve's stop cut is needed again, and does not pass the gate
		{"deploy interrupted at the head", true, evC3, OutcomeInterrupted, "", "", evC3, true, NeedDeploy, "interrupted"},
		{"deploy interrupted at the head, checks off", true, evC3, OutcomeInterrupted, "", "", evC3, false, NeedDeploy, "interrupted"},
		{"checks interrupted at the head", true, evC3, OutcomePassed, evC3, OutcomeInterrupted, evC3, true, NeedChecks, "ended interrupted"},
		// I-0528, ADR-0423: a rebase over wip/ alone leaves the deploy at the head
		{"deployed and checked before a rebase over wip", true, evOld, OutcomePassed, evOld, OutcomePassed, evC3, true, NeedNothing, ""},
		{"checks failed before a rebase over wip", true, evOld, OutcomePassed, evOld, OutcomeFailed, evC3, true, NeedChecks, "ended failed"},
		{"no record", false, "", "", "", "", evC3, true, NeedDeploy, "was never deployed"},
		{"no record, checks off", false, "", "", "", "", evC3, false, NeedDeploy, "was never deployed"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			root := t.TempDir()
			if c.record {
				evRecord(t, root, c.commit, c.outcome, c.checksAt, c.checksOutcome)
			}
			git := newGraphGit(c.head)
			git.rebased = map[string][]string{evOld: {"wip/kanban/board.md"}}
			need, reason, err := ReviewNeeds(git, root, evManifest(), "S-0662", c.head, c.checksOn)
			if err != nil {
				t.Fatal(err)
			}
			if need != c.want {
				t.Fatalf("need = %s, want %s; reason %q", need, c.want, reason)
			}
			if c.reason == "" && reason != "" {
				t.Errorf("nothing needed gives the reason %q", reason)
			}
			if !strings.Contains(reason, c.reason) {
				t.Errorf("reason %q does not say %q", reason, c.reason)
			}
			ok, _, _ := AcceptGate(git, root, evManifest(), "S-0662", c.head, c.checksOn)
			if ok != (need == NeedNothing) {
				t.Errorf("AcceptGate ok = %v where ReviewNeeds answers %s", ok, need)
			}
		})
	}

	if need, reason, err := ReviewNeeds(newGraphGit(""), t.TempDir(), evManifest(), "S-0662", "", true); need != NeedDeploy || err != nil || !strings.Contains(reason, "no branch story/S-0662") {
		t.Errorf("no head: %s %q %v", need, reason, err)
	}
	root := t.TempDir()
	evRecord(t, root, evC2, OutcomePassed, evC2, OutcomeFailed)
	git := newGraphGit(evC3)
	git.diffErr = errors.New("exit status 128")
	if need, _, err := ReviewNeeds(git, root, evManifest(), "S-0662", evC3, true); need != NeedDeploy || err == nil {
		t.Errorf("a diff git cannot take: need %s, err %v", need, err)
	}
}

// headsGit is an execx.Runner whose git rev-parse answers head, or fails
// when head is empty, and records the arguments it was given.
type headsGit struct {
	head string
	args []string
}

func (g *headsGit) Run(_, _ string, args ...string) (string, error) {
	g.args = args
	if g.head == "" {
		return "", errors.New("exit status 1")
	}
	return g.head + "\n", nil
}

func (g *headsGit) RunInput(dir, name, _ string, args ...string) (string, error) {
	return g.Run(dir, name, args...)
}

func (g *headsGit) LookPath(name string) (string, error) { return name, nil }

func TestStoryHeadResolvesTheStorysBranch(t *testing.T) {
	g := &headsGit{head: commitA}
	head, err := StoryHead(g, "/main", "s-0578")
	if err != nil || head != commitA {
		t.Fatalf("head = %q, %v", head, err)
	}
	if want := []string{"rev-parse", "--verify", "--quiet", "refs/heads/story/S-0578^{commit}"}; !slices.Equal(g.args, want) {
		t.Errorf("git %q, want %q", g.args, want)
	}
	g.head = ""
	if _, err := StoryHead(g, "/main", "S-0578"); err == nil || !strings.Contains(err.Error(), "refs/heads/story/S-0578") {
		t.Errorf("a story with no branch: %v", err)
	}
}

func TestTargets(t *testing.T) {
	tg, err := StoryTarget("s-0042", "/w", commitA)
	if err != nil || tg.Story != "S-0042" || tg.Namespace != "s-0042" || tg.Prefix != "s0042_" || tg.Tag() != "s-0042-0123456789ab" {
		t.Errorf("a story's target: %+v %v", tg, err)
	}
	m := manifest.Manifest{Name: "Auth Star", Kluster: &manifest.Kluster{}}
	d, err := DefaultTarget(m, "/main", commitB)
	if err != nil || d.Story != "" || d.Namespace != "auth-star" || d.Prefix != "" || d.Tag() != "main-fedcba987654" {
		t.Errorf("the default namespace's target: %+v %v", d, err)
	}
}

// fakeKubectl is a kubectl on PATH that logs its arguments and the
// KUBECONFIG it got to $FAKE_LOG; exits 5 when $FAKE_KUBECTL_FAIL is set;
// copies what an apply reads on its standard input to $FAKE_ENV/kubectl.apply;
// and answers create token with $FAKE_TOKEN.
const fakeKubectl = `#!/bin/sh
echo "kubectl $* KUBECONFIG=$KUBECONFIG" >> "$FAKE_LOG"
if [ -n "$FAKE_KUBECTL_FAIL" ]; then echo "kubectl broke" >&2; exit 5; fi
case "$*" in
  *" apply -f -") cat > "$FAKE_ENV/kubectl.apply"; echo "serviceaccount/flai-agent configured" ;;
  *" create token "*) echo "$FAKE_TOKEN" ;;
  *) echo "namespace deleted" ;;
esac
`

// The kubectl calls that make a namespace's kubeconfig, each followed by the
// KUBECONFIG it got.
const (
	applyS0578 = "kubectl --context k3d-authstar-integration --namespace s-0578 apply -f - KUBECONFIG="
	tokenS0578 = "kubectl --context k3d-authstar-integration --namespace s-0578 create token flai-agent --duration 24h KUBECONFIG="
)

// fakeGit is a git on PATH that logs its directory and arguments to
// $FAKE_LOG; answers rev-parse with $FAKE_HEAD, or fails it when
// $FAKE_GIT_FAIL is set; and makes the worktree worktree add names, with a
// .git file and a copy of $FAKE_SCRIPTS as its scripts.
const fakeGit = `#!/bin/sh
echo "git $(pwd) $*" >> "$FAKE_LOG"
case "$1" in
  rev-parse) if [ -n "$FAKE_GIT_FAIL" ]; then echo "fatal: bad revision" >&2; exit 128; fi; echo "$FAKE_HEAD" ;;
  worktree) if [ "$2" = "add" ]; then mkdir -p "$5"; echo "gitdir: x" > "$5/.git"; cp -r "$FAKE_SCRIPTS" "$5/scripts"; fi ;;
esac
`

// teardownSetup is deploySetup with a fake git on PATH and a teardown
// script in the story's worktree.
func teardownSetup(t *testing.T) deployFixture {
	t.Helper()
	f := deploySetup(t)
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "git"), []byte(fakeGit), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(f.worktree, "scripts", "teardown.sh"), []byte(fakeStep), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("FAKE_GIT_FAIL", "")
	t.Setenv("FAKE_HEAD", commitA)
	t.Setenv("FAKE_SCRIPTS", filepath.Join(f.worktree, "scripts"))
	return f
}

// reset forgets the calls logged so far.
func (f deployFixture) reset(t *testing.T) {
	t.Helper()
	if err := os.Remove(f.log); err != nil && !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
}

func (f deployFixture) deployed(t *testing.T, story string) {
	t.Helper()
	if _, err := f.c.Deploy(context.Background(), f.m, story, "review", f.worktree, commitA, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
}

const deleteS0578 = "kubectl --context k3d-authstar-integration delete namespace s-0578 --wait --ignore-not-found KUBECONFIG="

func TestATeardownRunsTheTeardownCommandThenDeletesTheNamespace(t *testing.T) {
	f := teardownSetup(t)
	f.deployed(t, "S-0578")
	for _, p := range []string{AgentKubeconfigPath(f.root, "S-0578"), AgentCopyDir(f.root, "S-0578")} {
		if _, err := os.Stat(p); err != nil {
			t.Fatalf("the deploy wrote %s: %v", p, err)
		}
	}
	f.reset(t)
	f.m.Kluster.Teardown = []string{"scripts/teardown.sh", "--purge"}
	r, err := f.c.Teardown(context.Background(), f.m, "S-0578", f.worktree, &bytes.Buffer{})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"teardown " + f.worktree + " --purge", deleteS0578 + KubeconfigPath(f.root)}
	if got := f.calls(t); !slices.Equal(got, want) {
		t.Errorf("the teardown command, then the namespace deleted:\n got %q\nwant %q", got, want)
	}
	env := f.envOf(t, "teardown")
	if env["FLAI_KLUSTER_NAMESPACE"] != "s-0578" || env["FLAI_KLUSTER_PREFIX"] != "s0578_" || env["FLAI_KLUSTER_COMMIT"] != commitA || env["FLAI_STORY"] != "S-0578" {
		t.Errorf("the teardown command gets the namespace's variables at the recorded commit: %v", env)
	}
	if r.Namespace != "s-0578" || r.Commit != commitA {
		t.Errorf("the record torn down is returned: %+v", r)
	}
	for _, p := range []string{RecordPath(f.root, "s-0578"), StatePath(f.root, "s-0578"), LogDir(f.root, "s-0578"), AgentKubeconfigPath(f.root, "S-0578"), AgentCopyDir(f.root, "S-0578")} {
		if _, err := os.Stat(p); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("%s is removed once the namespace is torn down: %v", p, err)
		}
	}
	if _, ok := Running(f.root); ok {
		t.Error("no job runs once the teardown ends")
	}
}

func TestATeardownWithoutATeardownCommandDeletesOnlyTheNamespace(t *testing.T) {
	f := teardownSetup(t)
	f.deployed(t, "S-0578")
	f.reset(t)
	if _, err := f.c.Teardown(context.Background(), f.m, "s-0578", "", &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	if got := f.calls(t); !slices.Equal(got, []string{deleteS0578 + KubeconfigPath(f.root)}) {
		t.Errorf("only the namespace is deleted: %q", got)
	}
	if _, ok, _ := ReadRecord(f.root, "s-0578"); ok {
		t.Error("the record is removed")
	}
}

func TestATeardownOfAStoryNeverDeployedRunsNothing(t *testing.T) {
	f := teardownSetup(t)
	_, err := f.c.Teardown(context.Background(), f.m, "S-0578", f.worktree, &bytes.Buffer{})
	if !errors.Is(err, ErrNotDeployed) || !strings.Contains(err.Error(), "S-0578") {
		t.Errorf("a story never deployed says so: %v", err)
	}
	if calls := f.calls(t); len(calls) != 0 {
		t.Errorf("nothing runs: %q", calls)
	}
}

func TestATeardownThatFailsKeepsTheRecord(t *testing.T) {
	for _, tc := range []struct {
		name, fail, kubectl string
		code                int
		calls               int
	}{
		{name: "command", fail: "teardown", code: 3, calls: 1},
		{name: "kubectl", kubectl: "yes", code: 5, calls: 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := teardownSetup(t)
			f.deployed(t, "S-0578")
			f.reset(t)
			f.m.Kluster.Teardown = []string{"scripts/teardown.sh"}
			t.Setenv("FAKE_FAIL", tc.fail)
			t.Setenv("FAKE_KUBECTL_FAIL", tc.kubectl)
			r, err := f.c.Teardown(context.Background(), f.m, "S-0578", f.worktree, &bytes.Buffer{})
			var se *StepError
			if !errors.As(err, &se) || se.Step != StepTeardown || se.ExitCode != tc.code || !strings.Contains(err.Error(), LogPath(f.root, "s-0578", StepTeardown)) {
				t.Fatalf("the failure names the teardown step, its exit code %d, and its log: %v", tc.code, err)
			}
			if n := len(f.calls(t)); n != tc.calls {
				t.Errorf("nothing runs after the failure: %q", f.calls(t))
			}
			kept, ok, _ := ReadRecord(f.root, "s-0578")
			if !ok || kept.Outcome != OutcomeFailed || kept.FailedStep != StepTeardown || kept.ExitCode != tc.code || kept.Commit != commitA {
				t.Errorf("the record is kept, failed at the teardown: %+v", kept)
			}
			if last := kept.Steps[len(kept.Steps)-1]; last.Name != StepTeardown || last.Outcome != OutcomeFailed {
				t.Errorf("the teardown is the record's last step: %+v", kept.Steps)
			}
			if r.FailedStep != StepTeardown {
				t.Errorf("the record returned says so too: %+v", r)
			}
			if _, err := os.Stat(StatePath(f.root, "s-0578")); err != nil {
				t.Errorf("the state folder stays: %v", err)
			}
			if _, err := os.Stat(AgentKubeconfigPath(f.root, "S-0578")); err != nil {
				t.Errorf("the namespace's kubeconfig stays: %v", err)
			}
			if r, ok, err := Folder(AgentCopyDir(f.root, "S-0578")).ReadRecord("s-0578"); err != nil || !ok || r.FailedStep != StepTeardown {
				t.Errorf("the copy in the story's agent cache folder stays, its record the failed teardown's: %+v %v %v", r, ok, err)
			}
		})
	}
}

func TestPromoteDeploysMainsHeadIntoTheDefaultNamespace(t *testing.T) {
	f := teardownSetup(t)
	wt := MainWorktree(f.root)
	r, err := f.c.Promote(context.Background(), f.m, "main", &bytes.Buffer{})
	if err != nil {
		t.Fatal(err)
	}
	calls := f.calls(t)
	want := []string{
		"git " + f.root + " rev-parse --verify main^{commit}",
		"git " + f.root + " worktree prune",
		"git " + f.root + " worktree add --detach --force " + wt + " " + commitA,
		"build " + wt + " --all",
	}
	if len(calls) < len(want)+1 || !slices.Equal(calls[:len(want)], want) || calls[len(calls)-1] != "deploy "+wt {
		t.Errorf("the worktree of main's head is made, then built and deployed there:\n got %q\nwant %q then deploy", calls, want)
	}
	env := f.envOf(t, "deploy")
	if env["FLAI_STORY"] != "" || env["FLAI_KLUSTER_NAMESPACE"] != "authstar" || env["FLAI_KLUSTER_PREFIX"] != "" || env["FLAI_KLUSTER_TAG"] != "main-0123456789ab" || env["FLAI_KLUSTER_COMMIT"] != commitA {
		t.Errorf("deploy gets the default namespace's variables: %v", env)
	}
	if r.Outcome != OutcomePassed || r.Story != "" || r.Namespace != "authstar" || r.Checkout != wt || r.Commit != commitA {
		t.Errorf("the promotion is recorded under the default namespace: %+v", r)
	}
	for _, c := range calls {
		if strings.HasPrefix(c, "kubectl ") {
			t.Errorf("a promotion makes no kubeconfig for the default namespace: %q", c)
		}
	}
	if _, err := os.Stat(filepath.Join(Dir(f.root), "agents")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a promotion writes no namespace's kubeconfig: %v", err)
	}

	f.reset(t)
	t.Setenv("FAKE_HEAD", commitB)
	r, err = f.c.Promote(context.Background(), f.m, "main", &bytes.Buffer{})
	if err != nil {
		t.Fatal(err)
	}
	if got := f.calls(t); len(got) < 2 || got[1] != "git "+f.root+" -C "+wt+" checkout --detach --force "+commitB {
		t.Errorf("a second promotion moves the worktree to the new head: %q", got)
	}
	if r.Commit != commitB || r.Tag != "main-fedcba987654" {
		t.Errorf("the record is the new head's: %+v", r)
	}
}

func TestAPromotionThatFails(t *testing.T) {
	f := teardownSetup(t)
	t.Setenv("FAKE_FAIL", "deploy")
	r, err := f.c.Promote(context.Background(), f.m, "main", &bytes.Buffer{})
	var se *StepError
	if !errors.As(err, &se) || se.Step != StepDeploy || se.Namespace != "authstar" {
		t.Fatalf("a failed deploy of main names the step: %v", err)
	}
	if kept, _, _ := ReadRecord(f.root, "authstar"); kept.Outcome != OutcomeFailed || kept.FailedStep != StepDeploy || r.FailedStep != StepDeploy {
		t.Errorf("the failure is recorded under the default namespace: %+v", kept)
	}

	g := teardownSetup(t)
	t.Setenv("FAKE_FAIL", "")
	t.Setenv("FAKE_GIT_FAIL", "yes")
	if _, err := g.c.Promote(context.Background(), g.m, "trunk", &bytes.Buffer{}); err == nil || !strings.Contains(err.Error(), "trunk") || !strings.Contains(err.Error(), "bad revision") {
		t.Errorf("a branch git cannot resolve is named, with git's words: %v", err)
	}
	for _, c := range g.calls(t) {
		if !strings.HasPrefix(c, "git ") {
			t.Errorf("nothing but git runs when the head cannot be resolved: %q", c)
		}
	}
	if _, ok := Running(g.root); ok {
		t.Error("the lock is released")
	}
}

func TestDeploymentsListsTheDefaultNamespaceFirst(t *testing.T) {
	f := teardownSetup(t)
	if list, err := Deployments(f.root, "authstar"); err != nil || list == nil || len(list) != 0 {
		t.Errorf("no records is an empty list: %v %v", list, err)
	}
	f.deployed(t, "S-0578")
	f.deployed(t, "S-0012")
	f.deployed(t, "S-1000")
	if _, err := f.c.Promote(context.Background(), f.m, "main", &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	list, err := Deployments(f.root, "authstar")
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, d := range list {
		got = append(got, d.Namespace)
		if d.Job != nil {
			t.Errorf("no job runs: %+v", d)
		}
	}
	if !slices.Equal(got, []string{"authstar", "s-0012", "s-0578", "s-1000"}) {
		t.Errorf("the default namespace first, then the stories by number: %q", got)
	}
	if !list[0].Default || list[1].Default {
		t.Errorf("only the default namespace is marked default: %+v", list[:2])
	}

	release, err := acquire(f.root, Job{Kind: "teardown", Story: "S-0578", Namespace: "s-0578", StartedAt: time.Now().UTC(), PID: 7})
	if err != nil {
		t.Fatal(err)
	}
	defer release()
	stale, _, _ := ReadRecord(f.root, "s-0012")
	stale.Outcome, stale.EndedAt = OutcomeRunning, time.Time{}
	if err := writeRecord(f.root, stale); err != nil {
		t.Fatal(err)
	}
	list, err = Deployments(f.root, "authstar")
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range list {
		switch d.Namespace {
		case "s-0578":
			if d.Job == nil || d.Job.Kind != "teardown" {
				t.Errorf("the namespace a job acts on carries it: %+v", d)
			}
		case "s-0012":
			if d.Outcome != OutcomeInterrupted || d.Job != nil {
				t.Errorf("a record left running with no job is interrupted: %+v", d)
			}
		default:
			if d.Job != nil {
				t.Errorf("a namespace no job acts on carries none: %+v", d)
			}
		}
	}
}

// jobSeen is the lock's job as the step step saw it while it ran, which the
// fake step copied from $FAKE_RECORD.
func (f deployFixture) jobSeen(t *testing.T, step string) (Job, string) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(f.env, step+".record"))
	if err != nil {
		t.Fatalf("%s saw no job file: %v", step, err)
	}
	var j Job
	if err := json.Unmarshal(data, &j); err != nil {
		t.Fatal(err)
	}
	return j, string(data)
}

// ADR-0292 §6: a deploy asked for by an agent names it in the namespace's
// record and in the running job; one run in a shell names no one, and leaves
// the keys out.
func TestARecordAndItsRunningJobNameWhoAsked(t *testing.T) {
	f := deploySetup(t)
	t.Setenv("FAKE_RECORD", jobPath(f.root))
	r, err := f.c.DeployBy(context.Background(), f.m, "agent-S-0578", "S-0578", "in-progress", f.worktree, commitA, &bytes.Buffer{})
	if err != nil {
		t.Fatal(err)
	}
	if j, _ := f.jobSeen(t, "build"); j.By != "agent-S-0578" || j.Kind != "deploy" || j.Namespace != "s-0578" {
		t.Errorf("the running job names who asked: %+v", j)
	}
	kept, ok, err := ReadRecord(f.root, "s-0578")
	if err != nil || !ok || kept.AskedBy != "agent-S-0578" || r.AskedBy != "agent-S-0578" {
		t.Errorf("the record names who asked: %+v %+v %v %v", kept, r, ok, err)
	}
	if data, _ := os.ReadFile(RecordPath(f.root, "s-0578")); !strings.Contains(string(data), `"asked_by": "agent-S-0578"`) {
		t.Errorf("the record's JSON has asked_by:\n%s", data)
	}

	if _, err := f.c.Deploy(context.Background(), f.m, "S-0578", "review", f.worktree, commitB, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	if j, data := f.jobSeen(t, "build"); j.By != "" || strings.Contains(data, `"by"`) {
		t.Errorf("a job run in a shell names no one: %s", data)
	}
	data, err := os.ReadFile(RecordPath(f.root, "s-0578"))
	if err != nil {
		t.Fatal(err)
	}
	if kept, _, _ := ReadRecord(f.root, "s-0578"); kept.AskedBy != "" || strings.Contains(string(data), "asked_by") {
		t.Errorf("a deploy run in a shell names no one:\n%s", data)
	}
}

// A record and a job file written before who asked was kept read with no one.
func TestARecordAndAJobWrittenBeforeNameNoOne(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Dir(RecordPath(root, "s-0001")), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(RecordPath(root, "s-0001"), []byte(`{"story":"S-0001","namespace":"s-0001","commit":"`+commitA+`","outcome":"passed","steps":[]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if r, ok, err := ReadRecord(root, "s-0001"); err != nil || !ok || r.AskedBy != "" || r.Outcome != OutcomePassed {
		t.Errorf("a record written before: %+v %v %v", r, ok, err)
	}
	if err := os.WriteFile(jobPath(root), []byte(`{"kind":"deploy","story":"S-0001","namespace":"s-0001","pid":42}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if j, ok := readJob(root); !ok || j.By != "" || j.PID != 42 {
		t.Errorf("a job file written before: %+v %v", j, ok)
	}
}

// A teardown asked for names who asked in its running job, and in the record
// a failed teardown keeps, whose last job it is.
func TestATeardownNamesWhoAsked(t *testing.T) {
	f := teardownSetup(t)
	f.deployed(t, "S-0578")
	f.reset(t)
	f.m.Kluster.Teardown = []string{"scripts/teardown.sh"}
	t.Setenv("FAKE_RECORD", jobPath(f.root))
	t.Setenv("FAKE_FAIL", "teardown")
	if _, err := f.c.TeardownBy(context.Background(), f.m, "agent-S-0578", "S-0578", f.worktree, &bytes.Buffer{}); err == nil {
		t.Fatal("the teardown was to fail")
	}
	if j, _ := f.jobSeen(t, "teardown"); j.By != "agent-S-0578" || j.Kind != "teardown" {
		t.Errorf("the running teardown names who asked: %+v", j)
	}
	if kept, _, _ := ReadRecord(f.root, "s-0578"); kept.AskedBy != "agent-S-0578" || kept.FailedStep != StepTeardown {
		t.Errorf("the record a failed teardown keeps names who asked: %+v", kept)
	}
}

// branchGit is an execx.Runner whose git rev-parse answers the head heads
// gives a story branch's ref, and fails for one it does not name.
type branchGit map[string]string

func (g branchGit) Run(_, _ string, args ...string) (string, error) {
	ref := strings.TrimSuffix(args[len(args)-1], "^{commit}")
	if head, ok := g[ref]; ok {
		return head + "\n", nil
	}
	return "", errors.New("exit status 1")
}

func (g branchGit) RunInput(dir, name, _ string, args ...string) (string, error) {
	return g.Run(dir, name, args...)
}

func (g branchGit) LookPath(name string) (string, error) { return name, nil }

// S-0663: List gives each story namespace its story's column, its branch's
// head and whether the record's commit is it, its last deploy and checks run
// with their outcomes, logs, and who asked, and counts against the limit the
// stories in progress with a record or a waiting asked-for deploy, never one
// in review or one whose deploy ended; it lists the refusals kept, newest
// first.
func TestListGivesEachStoryNamespaceItsColumnHeadAndTheCountAgainstTheLimit(t *testing.T) {
	f := teardownSetup(t)
	if _, err := f.c.DeployBy(context.Background(), f.m, "agent-S-0578", "S-0578", "in-progress", f.worktree, commitA, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	checksLog := filepath.Join(f.root, "checks", "S-0578.log")
	if err := RecordChecks(f.root, "s-0578", commitA, OutcomePassed, checksLog, "agent-S-0578"); err != nil {
		t.Fatal(err)
	}
	if _, err := f.c.DeployBy(context.Background(), f.m, "flai serve", "S-0012", "review", f.worktree, commitA, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	t.Setenv("FAKE_FAIL", "deploy")
	if _, err := f.c.DeployBy(context.Background(), f.m, "agent-S-1000", "S-1000", "in-progress", f.worktree, commitA, &bytes.Buffer{}); err == nil {
		t.Fatal("S-1000's deploy fails at deploy")
	}
	t.Setenv("FAKE_FAIL", "")
	queued := time.Date(2026, 11, 13, 9, 0, 0, 0, time.UTC)
	for _, j := range []AskedJob{
		{ID: "S-0020-deploy", Kind: KindDeploy, Story: "S-0020", By: "agent-S-0020", QueuedAt: queued},
		{ID: "S-0030-deploy", Kind: KindDeploy, Story: "S-0030", By: "agent-S-0030", QueuedAt: queued, EndedAt: queued.Add(time.Minute), Outcome: OutcomeFailed},
		{ID: "S-0040-deploy", Kind: KindDeploy, Story: "S-0040", By: "agent-S-0040", QueuedAt: queued},
		{ID: "S-0050-checks", Kind: KindChecks, Story: "S-0050", By: "agent-S-0050", QueuedAt: queued},
	} {
		if err := WriteAskedJob(f.root, j); err != nil {
			t.Fatal(err)
		}
	}
	refused := Refusal{Story: "S-0060", By: "agent-S-0060", At: queued, Limit: 2, Reason: "S-0060 has no namespace yet"}
	if err := KeepRefusal(f.root, refused); err != nil {
		t.Fatal(err)
	}
	columns := map[string]string{"S-0578": "in-progress", "S-0012": "review", "S-1000": "in-progress", "S-0020": "in-progress", "S-0030": "in-progress", "S-0040": "review", "S-0050": "in-progress", "S-0060": "in-progress"}
	git := branchGit{"refs/heads/story/S-0578": commitA, "refs/heads/story/S-1000": commitB}

	l, err := List(f.root, ListOptions{DefaultNamespace: "authstar", Limit: 2, Column: func(s string) string { return columns[s] }, Git: git})
	if err != nil {
		t.Fatal(err)
	}
	if len(l.Deployments) != 3 {
		t.Fatalf("deployments = %+v, want S-0012's, S-0578's, and S-1000's", l.Deployments)
	}
	byNS := map[string]Deployment{}
	for _, d := range l.Deployments {
		byNS[d.Namespace] = d
	}
	if d := byNS["s-0578"]; d.Column != "in-progress" || d.Head != commitA || !d.AtHead || d.HeadError != "" || d.Outcome != OutcomePassed || d.AskedBy != "agent-S-0578" || d.Log != LogDir(f.root, "s-0578") ||
		d.ChecksCommit != commitA || d.ChecksOutcome != OutcomePassed || d.ChecksLog != checksLog || d.ChecksAskedBy != "agent-S-0578" {
		t.Errorf("S-0578, in progress, deployed and checked at its head: %+v", d)
	}
	if d := byNS["s-1000"]; d.Column != "in-progress" || d.Head != commitB || d.AtHead || d.Outcome != OutcomeFailed || d.AskedBy != "agent-S-1000" || d.Log != LogPath(f.root, "s-1000", StepDeploy) || d.ChecksOutcome != "" {
		t.Errorf("S-1000, in progress, its deploy failed behind its head: %+v", d)
	}
	if d := byNS["s-0012"]; d.Column != "review" || d.Head != "" || d.AtHead || !strings.Contains(d.HeadError, "refs/heads/story/S-0012") || d.AskedBy != "flai serve" {
		t.Errorf("S-0012, in review, with no branch: %+v", d)
	}
	if l.Live != 3 || l.Limit != 2 || !slices.Equal(l.Holding, []string{"S-0020", "S-0578", "S-1000"}) {
		t.Errorf("held = %d of %d, %q, want S-0020's waiting deploy, S-0578, and S-1000 of 2", l.Live, l.Limit, l.Holding)
	}
	if len(l.Refusals) != 1 || l.Refusals[0].Story != refused.Story || l.Refusals[0].By != refused.By || !l.Refusals[0].At.Equal(refused.At) || l.Refusals[0].Limit != 2 || l.Refusals[0].Reason != refused.Reason {
		t.Errorf("refusals = %+v, want %+v", l.Refusals, refused)
	}

	bare, err := List(f.root, ListOptions{DefaultNamespace: "authstar", Limit: 2})
	if err != nil {
		t.Fatal(err)
	}
	if bare.Live != 0 || len(bare.Holding) != 0 || bare.Holding == nil || bare.Deployments[0].Column != "" || bare.Deployments[0].Head != "" {
		t.Errorf("with no columns and no git, nothing is counted or resolved: %+v", bare)
	}
}

// S-0663: KeepRefusal keeps the newest RefusalsKept refusals, newest first;
// none kept is an empty list.
func TestKeepRefusalKeepsTheNewest(t *testing.T) {
	root := t.TempDir()
	if got, err := Refusals(root); err != nil || got == nil || len(got) != 0 {
		t.Fatalf("none kept: %v %v", got, err)
	}
	at := time.Date(2026, 11, 13, 9, 0, 0, 0, time.UTC)
	for i := range RefusalsKept + 2 {
		if err := KeepRefusal(root, Refusal{Story: "S-0001", By: "agent-S-0001", At: at.Add(time.Duration(i) * time.Minute), Limit: 1, Reason: strconv.Itoa(i)}); err != nil {
			t.Fatal(err)
		}
	}
	got, err := Refusals(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != RefusalsKept || got[0].Reason != strconv.Itoa(RefusalsKept+1) || got[len(got)-1].Reason != "2" {
		t.Errorf("kept = %+v, want the newest %d, newest first", got, RefusalsKept)
	}
	if err := os.WriteFile(RefusalsPath(root), []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Refusals(root); err == nil || !strings.Contains(err.Error(), "delete it") {
		t.Errorf("a file that does not parse: %v", err)
	}
}

// klRenamedFlow is a workflow with in-progress renamed doing and review
// renamed awaiting, and testing, of the active kind, between them (S-0743).
const klRenamedFlow = `---
title: Board
updated: 2026-11-15
status: active
states:
  - {name: backlog, kind: queue, initial: true, order: true}
  - {name: ready, kind: queue, order: true, limit: true}
  - {name: doing, kind: active, limit: true}
  - {name: testing, kind: active, limit: true}
  - {name: awaiting, kind: waiting, limit: true}
  - {name: done, kind: accepted}
  - {name: cancelled, kind: cancelled}
transitions:
  - {from: backlog, to: ready}
  - {from: ready, to: doing}
  - {from: doing, to: testing}
  - {from: testing, to: awaiting}
  - {from: awaiting, to: done, effects: [accept]}
  - {from: awaiting, to: doing, effects: [send-back]}
  - {from: [backlog, ready, doing, testing, awaiting], to: cancelled, effects: [cancel]}
---
`

// S-0743: a deploy judges a story's state by its kind in the cluster's
// workflow, a state of the active or the waiting kind, and words its refusal
// from that workflow's states, the baseline's exactly as before; List counts
// against the limit the stories whose column is of the active kind.
func TestADeployAndTheListJudgeAStorysStateByItsKind(t *testing.T) {
	f := teardownSetup(t)
	_, err := f.c.DeployBy(context.Background(), f.m, "", "S-0101", "backlog", f.worktree, commitA, &bytes.Buffer{})
	if want := "S-0101 is backlog, and flai deploys only a story in progress or in review into its namespace; move it to in-progress or review first"; err == nil || err.Error() != want {
		t.Errorf("the baseline's refusal = %v, want %q", err, want)
	}
	w, p := workflow.Parse("design/workflows/board.md", klRenamedFlow)
	if p != nil {
		t.Fatalf("the test's workflow does not parse: %s", p)
	}
	f.c.Workflow = &w
	for _, status := range []string{"in-progress", "review", "ready", "done"} {
		_, err := f.c.DeployBy(context.Background(), f.m, "", "S-0101", status, f.worktree, commitA, &bytes.Buffer{})
		if want := "S-0101 is " + status + ", and flai deploys only a story in doing, in testing, or in awaiting into its namespace; move it to doing, testing, or awaiting first"; err == nil || err.Error() != want {
			t.Errorf("a story that is %s under the renamed workflow: %v, want %q", status, err, want)
		}
	}
	for story, status := range map[string]string{"S-0101": "doing", "S-0102": "testing", "S-0103": "awaiting"} {
		if _, err := f.c.DeployBy(context.Background(), f.m, "", story, status, f.worktree, commitA, &bytes.Buffer{}); err != nil {
			t.Errorf("a story that is %s is deployed: %v", status, err)
		}
	}
	columns := map[string]string{"S-0101": "doing", "S-0102": "testing", "S-0103": "awaiting"}
	column := func(s string) string { return columns[s] }
	l, err := List(f.root, ListOptions{DefaultNamespace: "authstar", Limit: 2, Column: column, Workflow: &w})
	if err != nil {
		t.Fatal(err)
	}
	if l.Live != 2 || !slices.Equal(l.Holding, []string{"S-0101", "S-0102"}) {
		t.Errorf("held = %d, %q, want S-0101 in doing and S-0102 in testing, not S-0103 awaiting", l.Live, l.Holding)
	}
	if baseline, err := List(f.root, ListOptions{DefaultNamespace: "authstar", Limit: 2, Column: column}); err != nil || baseline.Live != 0 {
		t.Errorf("under the baseline, which has none of these states, held = %+v, %v; want none", baseline.Holding, err)
	}
}

// stopCutScript is a project script that marks that it started in
// $FAKE_ENV/<name>.started, then sleeps until it is ended.
const stopCutScript = `#!/bin/sh
touch "$FAKE_ENV/$(basename "$0" .sh).started"
exec sleep 30
`

// stopCutWhenStarted ends ctx with flai serve's stop, kluster.ErrServeStopped
// as its cause, once the script step has marked that it started, as flai
// serve's stop ends its kluster pass (ADR-0335 §1).
func stopCutWhenStarted(t *testing.T, f deployFixture, step string, stop context.CancelCauseFunc) {
	t.Helper()
	marker := filepath.Join(f.env, step+".started")
	go func() {
		deadline := time.Now().Add(10 * time.Second)
		for time.Now().Before(deadline) {
			if _, err := os.Stat(marker); err == nil {
				break
			}
			time.Sleep(20 * time.Millisecond)
		}
		stop(ErrServeStopped)
	}()
}

// ADR-0335 §2: a deploy step flai serve's stop cuts is recorded interrupted,
// and so is the record, the steps after it skipped; the error wraps
// ErrServeStopped and says the step was interrupted, not that it failed.
func TestADeployStepTheStopCutsIsInterruptedAndTheStepsAfterItSkipped(t *testing.T) {
	f := deploySetup(t)
	if err := os.WriteFile(filepath.Join(f.worktree, "scripts", "build.sh"), []byte(stopCutScript), 0o755); err != nil {
		t.Fatal(err)
	}
	ctx, stop := context.WithCancelCause(context.Background())
	defer stop(nil)
	stopCutWhenStarted(t, f, "build", stop)
	r, err := f.c.Deploy(ctx, f.m, "S-0578", "review", f.worktree, commitA, &bytes.Buffer{})
	var se *StepError
	if !errors.As(err, &se) || se.Step != StepBuild || !errors.Is(err, ErrServeStopped) {
		t.Fatalf("the cut build step is a StepError wrapping ErrServeStopped: %v", err)
	}
	if !strings.Contains(err.Error(), "the build step for the namespace s-0578 was interrupted") || strings.Contains(err.Error(), "failed") {
		t.Errorf("the error says the step was interrupted, not that it failed: %v", err)
	}
	kept, _, _ := ReadRecord(f.root, "s-0578")
	for _, got := range []Record{r, kept} {
		if got.Outcome != OutcomeInterrupted || got.FailedStep != StepBuild {
			t.Errorf("the record says the deploy was interrupted at the build step: %+v", got)
		}
		var outcomes []string
		for _, s := range got.Steps {
			outcomes = append(outcomes, s.Name+"="+s.Outcome)
		}
		if want := []string{"build=interrupted", "load=skipped", "deploy=skipped"}; !slices.Equal(outcomes, want) {
			t.Errorf("the steps = %q, want %q", outcomes, want)
		}
	}
	if _, why := lastJob(f.root, kept); why != "was interrupted at the build step as flai serve stopped" {
		t.Errorf("the record's last job is said %q", why)
	}
}

// ADR-0335 §1: a deploy step whose own time, kluster.timeout, runs out is
// failed, as before, though its context ends too.
func TestADeployStepPastKlusterTimeoutStaysFailed(t *testing.T) {
	f := deploySetup(t)
	if err := os.WriteFile(filepath.Join(f.worktree, "scripts", "build.sh"), []byte(stopCutScript), 0o755); err != nil {
		t.Fatal(err)
	}
	f.m.Kluster.Timeout = "300ms"
	r, err := f.c.Deploy(context.Background(), f.m, "S-0578", "review", f.worktree, commitA, &bytes.Buffer{})
	var se *StepError
	if !errors.As(err, &se) || se.Step != StepBuild || errors.Is(err, ErrServeStopped) || !strings.Contains(err.Error(), "kluster.timeout") {
		t.Fatalf("the build step past kluster.timeout fails naming it: %v", err)
	}
	if r.Outcome != OutcomeFailed || r.FailedStep != StepBuild || r.Steps[0].Outcome != OutcomeFailed {
		t.Errorf("the record says the deploy failed at the build step: %+v", r)
	}
}

// ADR-0335 §2: a teardown flai serve's stop cuts keeps the record,
// interrupted at the teardown step, not failed.
func TestATeardownTheStopCutsIsInterruptedAtTheTeardownStep(t *testing.T) {
	f := teardownSetup(t)
	f.deployed(t, "S-0578")
	if err := os.WriteFile(filepath.Join(f.worktree, "scripts", "teardown.sh"), []byte(stopCutScript), 0o755); err != nil {
		t.Fatal(err)
	}
	f.m.Kluster.Teardown = []string{"scripts/teardown.sh"}
	ctx, stop := context.WithCancelCause(context.Background())
	defer stop(nil)
	stopCutWhenStarted(t, f, "teardown", stop)
	_, err := f.c.Teardown(ctx, f.m, "S-0578", f.worktree, &bytes.Buffer{})
	if !errors.Is(err, ErrServeStopped) {
		t.Fatalf("the cut teardown wraps ErrServeStopped: %v", err)
	}
	kept, ok, _ := ReadRecord(f.root, "s-0578")
	if !ok || kept.Outcome != OutcomeInterrupted || kept.FailedStep != StepTeardown {
		t.Fatalf("the record is kept, interrupted at the teardown: %+v", kept)
	}
	if last := kept.Steps[len(kept.Steps)-1]; last.Name != StepTeardown || last.Outcome != OutcomeInterrupted {
		t.Errorf("the teardown is the record's last step, interrupted: %+v", kept.Steps)
	}
	if job, _ := lastJob(f.root, kept); job != StepTeardown {
		t.Errorf("the record's last job is %s, want the teardown", job)
	}
}

// staleDeploy makes f's kept kubeconfig name staleServer, the probe refuse
// it, kluster status list the cluster running, and kluster kubeconfig write
// one naming freshServer.
func (f *deployFixture) staleDeploy(t *testing.T) {
	t.Helper()
	stale := strings.Replace(clusterKubeconfig, "https://0.0.0.0:6550", staleServer, 1)
	if err := os.WriteFile(KubeconfigPath(f.root), []byte(stale), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(f.status, []byte(runningStatus), 0o644); err != nil {
		t.Fatal(err)
	}
	fresh := filepath.Join(t.TempDir(), "kubeconfig")
	if err := os.WriteFile(fresh, []byte(strings.Replace(clusterKubeconfig, "https://0.0.0.0:6550", freshServer, 1)), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("FAKE_KUBECONFIG", fresh)
	var probed []string
	f.c.probe = refused(&probed)
}

// The kluster calls of a heal, as the fake logs them.
func healCalls(root string) []string {
	return []string{
		root + " --config integration/kluster.yaml --provider k3d status",
		root + " --config integration/kluster.yaml --provider k3d kubeconfig --name authstar-integration --output " + KubeconfigPath(root),
	}
}

// TestADeployHealsAStaleKubeconfigBeforeItsFirstStep reproduces I-0446: the
// k3d containers restarted and the API port moved, so the deploy script
// passed but the flai-agent step made the namespace's kubeconfig from the
// kept one, naming the dead port.
func TestADeployHealsAStaleKubeconfigBeforeItsFirstStep(t *testing.T) {
	f := deploySetup(t)
	f.staleDeploy(t)
	var out bytes.Buffer
	r, err := f.c.Deploy(context.Background(), f.m, "S-0578", "review", f.worktree, commitA, &out)
	if err != nil || r.Outcome != OutcomePassed {
		t.Fatalf("the deploy passes once its kubeconfig is healed: %v %+v\n%s", err, r, out.String())
	}
	calls := f.calls(t)
	if len(calls) < 3 || !slices.Equal(calls[:2], healCalls(f.root)) || calls[2] != "build "+f.worktree+" --all" {
		t.Errorf("the heal runs before the first step: %q", calls)
	}
	if !strings.Contains(out.String(), staleServer) || !strings.Contains(out.String(), "writes it again") {
		t.Errorf("the job's output says the kubeconfig is written again: %q", out.String())
	}
	data, err := os.ReadFile(AgentKubeconfigPath(f.root, "S-0578"))
	if err != nil || !strings.Contains(string(data), freshServer) || strings.Contains(string(data), staleServer) {
		t.Errorf("the namespace's kubeconfig names the cluster's new server: %v %q", err, data)
	}
}

func TestAHealThatCannotWriteTheKubeconfigFailsTheDeployBeforeItsFirstStep(t *testing.T) {
	f := deploySetup(t)
	f.staleDeploy(t)
	t.Setenv("FAKE_FAIL", "kubeconfig")
	_, err := f.c.Deploy(context.Background(), f.m, "S-0578", "review", f.worktree, commitA, &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "kluster kubeconfig") || !strings.Contains(err.Error(), "flai kluster up") {
		t.Fatalf("a heal that fails fails the deploy, naming flai kluster up: %v", err)
	}
	if calls := f.calls(t); !slices.Equal(calls, healCalls(f.root)) {
		t.Errorf("no step runs after the heal fails: %q", calls)
	}
	if _, ok, _ := ReadRecord(f.root, "s-0578"); ok {
		t.Error("no record is written")
	}
	if _, ok := Running(f.root); ok {
		t.Error("the lock is released")
	}
}

func TestATeardownAndAPromotionHealAStaleKubeconfigFirst(t *testing.T) {
	for _, tc := range []struct {
		job   string
		run   func(f deployFixture, out *bytes.Buffer) error
		first string
	}{
		{"teardown", func(f deployFixture, out *bytes.Buffer) error {
			_, err := f.c.Teardown(context.Background(), f.m, "S-0578", f.worktree, out)
			return err
		}, deleteS0578},
		{"promote", func(f deployFixture, out *bytes.Buffer) error {
			_, err := f.c.Promote(context.Background(), f.m, "main", out)
			return err
		}, "git "},
	} {
		t.Run(tc.job, func(t *testing.T) {
			f := teardownSetup(t)
			f.deployed(t, "S-0578")
			f.reset(t)
			f.staleDeploy(t)
			var out bytes.Buffer
			if err := tc.run(f, &out); err != nil {
				t.Fatalf("the %s passes once its kubeconfig is healed: %v\n%s", tc.job, err, out.String())
			}
			calls := f.calls(t)
			if len(calls) < 3 || !slices.Equal(calls[:2], healCalls(f.root)) || !strings.HasPrefix(calls[2], tc.first) {
				t.Errorf("the heal runs before the %s's first command: %q", tc.job, calls)
			}
			if !strings.Contains(out.String(), "writes it again") {
				t.Errorf("the job's output says the kubeconfig is written again: %q", out.String())
			}
			if data, _ := os.ReadFile(KubeconfigPath(f.root)); !strings.Contains(string(data), freshServer) {
				t.Errorf("the kept kubeconfig names the new server: %q", data)
			}
		})
	}
}

// writeScripts writes each script named, the fake step, into the story's
// worktree's scripts folder.
func (f deployFixture) writeScripts(t *testing.T, names ...string) {
	t.Helper()
	for _, name := range names {
		if err := os.WriteFile(filepath.Join(f.worktree, "scripts", name+".sh"), []byte(fakeStep), 0o755); err != nil {
			t.Fatal(err)
		}
	}
}

// S-0890, I-0447: a story's deploy builds the component its branch adds to
// kluster.components, as a step of its own with the command the branch's
// block gives it, and loads the images it lists, though main's block, the
// one the deploy is given, does not list it yet. Before S-0890 the deploy
// built main's components alone: build-a, load, and deploy.
func TestAStoryDeploysTheComponentItsBranchAdds(t *testing.T) {
	f := deploySetup(t)
	f.m.Kluster.Build = nil
	f.m.Kluster.Components = []manifest.KlusterComponent{{Name: "a", Build: []string{"scripts/build-a.sh", "a"}}}
	f.writeScripts(t, "build-a", "build-b")
	f.branch.files["system-flow.yaml"] = branchManifest("  deploy: [scripts/deploy.sh]\n  components:\n    - {name: a, build: [scripts/build-a.sh, a]}\n    - {name: b, build: [scripts/build-b.sh, b, --branch]}\n")
	r, err := f.c.Deploy(context.Background(), f.m, "S-0578", "in-progress", f.worktree, commitA, &bytes.Buffer{})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := stepNames(r.Steps), []string{"build-a=passed", "build-b=passed", "load=passed", "deploy=passed"}; !slices.Equal(got, want) {
		t.Errorf("the branch's components are built, each as its own step:\n got %q\nwant %q", got, want)
	}
	if calls := f.calls(t); !slices.Contains(calls, "build-b "+f.worktree+" b --branch") {
		t.Errorf("b is built with the command the branch's block gives it, in the worktree: %q", calls)
	}
	if env := f.envOf(t, "build-b"); env["FLAI_KLUSTER_COMPONENT"] != "b" {
		t.Errorf("b's build gets its component: %v", env)
	}
	want := []string{"acme/a:s-0578-0123456789ab", "acme/b:s-0578-0123456789ab"}
	var saved []string
	for _, c := range f.calls(t) {
		if s, ok := strings.CutPrefix(c, "docker save "); ok {
			saved = append(saved, s)
		}
	}
	if !slices.Equal(saved, want) || !slices.Equal(r.Images, want) {
		t.Errorf("the load takes b's images too, and the record names them:\n saved %q\nrecord %q\n  want %q", saved, r.Images, want)
	}
	if kept, _, _ := ReadRecord(f.root, "s-0578"); !slices.Equal(stepNames(kept.Steps), stepNames(r.Steps)) {
		t.Errorf("the kept record has b's build step: %q", stepNames(kept.Steps))
	}
	if got, want := f.branch.shown, []string{f.worktree + " " + commitA + ":system-flow.yaml", f.worktree + " " + commitA + ":integration/kluster.yaml"}; !slices.Equal(got, want) {
		t.Errorf("the block and its config are read at the deployed commit, in the worktree:\n got %q\nwant %q", got, want)
	}
}

// S-0890, I-0447: a story's deploy runs with the rest of its branch's block
// too, whole: its deploy command, its timeout, and the cluster its config
// file names at the commit.
func TestAStoryDeploysWithItsBranchsDeployTimeoutAndCluster(t *testing.T) {
	t.Run("deploy", func(t *testing.T) {
		f := deploySetup(t)
		f.writeScripts(t, "deploy-next")
		f.branch.files["system-flow.yaml"] = branchManifest("  build: [scripts/build.sh, --all]\n  deploy: [scripts/deploy-next.sh, --next]\n")
		if _, err := f.c.Deploy(context.Background(), f.m, "S-0578", "review", f.worktree, commitA, &bytes.Buffer{}); err != nil {
			t.Fatal(err)
		}
		calls := f.calls(t)
		if !slices.Contains(calls, "deploy-next "+f.worktree+" --next") {
			t.Errorf("the branch's deploy command runs: %q", calls)
		}
		for _, c := range calls {
			if strings.HasPrefix(c, "deploy ") {
				t.Errorf("main's deploy command runs: %q", c)
			}
		}
	})
	t.Run("timeout", func(t *testing.T) {
		f := deploySetup(t)
		if err := os.WriteFile(filepath.Join(f.worktree, "scripts", "build.sh"), []byte(stopCutScript), 0o755); err != nil {
			t.Fatal(err)
		}
		f.branch.files["system-flow.yaml"] = branchManifest("  build: [scripts/build.sh]\n  deploy: [scripts/deploy.sh]\n  timeout: 300ms\n")
		_, err := f.c.Deploy(context.Background(), f.m, "S-0578", "review", f.worktree, commitA, &bytes.Buffer{})
		var se *StepError
		if !errors.As(err, &se) || se.Step != StepBuild || !strings.Contains(err.Error(), "kluster.timeout") {
			t.Fatalf("the build step past the branch's kluster.timeout, not main's 30m, fails naming it: %v", err)
		}
	})
	t.Run("cluster", func(t *testing.T) {
		f := deploySetup(t)
		f.branch.files["integration/kluster.yaml"] = "name: authstar-next\nprofile: authstar\nprovider: k3d\n"
		// the deploy's last part, the namespace's kubeconfig, finds no
		// k3d-authstar-next in flai's kubeconfig: what ran before is the test
		_, _ = f.c.Deploy(context.Background(), f.m, "S-0578", "review", f.worktree, commitA, &bytes.Buffer{})
		if env := f.envOf(t, "deploy"); env["FLAI_KLUSTER_NAME"] != "authstar-next" || env["FLAI_KLUSTER_CONTEXT"] != "k3d-authstar-next" {
			t.Errorf("the steps get the cluster the branch's config names: %v", env)
		}
		if calls := f.calls(t); !slices.Contains(calls, `docker ps --filter label=k3d.cluster=authstar-next --format {{.Names}} {{.Label "k3d.role"}}`) {
			t.Errorf("the load lists the nodes of the branch's cluster: %q", calls)
		}
	})
}

// S-0890: a story's deploy refuses, before any step runs and with no record
// written, a branch whose system-flow.yaml at the commit git cannot show, has
// no kluster: block, or has one flai check would fault, naming the fault.
func TestAStoryDeployRefusesABranchWithNoValidBlock(t *testing.T) {
	for _, c := range []struct {
		name, manifest string
		gone           bool
		want           []string
	}{
		{name: "invalid", manifest: branchManifest("  build: [scripts/build.sh]\n  deploy: [scripts/deploy.sh]\n  components:\n    - {name: a, build: [scripts/build-a.sh]}\n"), want: []string{"is not valid", "kluster.components and kluster.build are both set", "fix it on the story's branch"}},
		{name: "no block", manifest: "version: 1\nname: authstar\n", want: []string{"system-flow.yaml at 0123456789ab has no kluster: block"}},
		{name: "commit gone", gone: true, want: []string{"read system-flow.yaml at 0123456789ab", "invalid object name"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := deploySetup(t)
			if c.manifest != "" {
				f.branch.files["system-flow.yaml"] = c.manifest
			}
			f.branch.gone[commitA] = c.gone
			_, err := f.c.Deploy(context.Background(), f.m, "S-0578", "review", f.worktree, commitA, &bytes.Buffer{})
			for _, w := range c.want {
				if err == nil || !strings.Contains(err.Error(), w) {
					t.Errorf("the deploy is refused, saying %q: %v", w, err)
				}
			}
			if calls := f.calls(t); len(calls) != 0 {
				t.Errorf("nothing runs: %q", calls)
			}
			if _, ok, _ := ReadRecord(f.root, "s-0578"); ok {
				t.Error("a refused deploy writes no record")
			}
			if _, err := os.Stat(LogDir(f.root, "s-0578")); !errors.Is(err, os.ErrNotExist) {
				t.Errorf("a refused deploy clears and makes no logs: %v", err)
			}
		})
	}
}

// S-0890: a teardown runs the teardown command of the block at the commit
// the namespace was deployed at, and main's, saying so, when git cannot show
// that commit, so that a namespace can always be torn down.
func TestATeardownRunsTheBlockAtTheRecordsCommit(t *testing.T) {
	branch := branchManifest("  deploy: [scripts/deploy.sh]\n  teardown: [scripts/teardown.sh, --branch]\n")
	t.Run("the record's commit", func(t *testing.T) {
		f := teardownSetup(t)
		f.m.Kluster.Teardown = []string{"scripts/teardown.sh", "--main"}
		f.branch.files[commitA+":system-flow.yaml"] = branch
		f.deployed(t, "S-0578")
		f.reset(t)
		f.branch.shown = nil
		var out bytes.Buffer
		if _, err := f.c.Teardown(context.Background(), f.m, "S-0578", f.worktree, &out); err != nil {
			t.Fatal(err)
		}
		if got, want := f.calls(t), []string{"teardown " + f.worktree + " --branch", deleteS0578 + KubeconfigPath(f.root)}; !slices.Equal(got, want) {
			t.Errorf("the teardown command of the block at the record's commit runs:\n got %q\nwant %q", got, want)
		}
		if len(f.branch.shown) == 0 || f.branch.shown[0] != f.worktree+" "+commitA+":system-flow.yaml" {
			t.Errorf("the block is read at the record's commit: %q", f.branch.shown)
		}
		if strings.Contains(out.String(), "main's") {
			t.Errorf("a teardown that read its block says nothing of main's: %q", out.String())
		}
	})
	t.Run("main's when the commit cannot be read", func(t *testing.T) {
		f := teardownSetup(t)
		f.m.Kluster.Teardown = []string{"scripts/teardown.sh", "--main"}
		f.branch.files[commitA+":system-flow.yaml"] = branch
		f.deployed(t, "S-0578")
		f.reset(t)
		f.branch.gone[commitA] = true
		var out bytes.Buffer
		if _, err := f.c.Teardown(context.Background(), f.m, "S-0578", f.worktree, &out); err != nil {
			t.Fatal(err)
		}
		if got, want := f.calls(t), []string{"teardown " + f.worktree + " --main", deleteS0578 + KubeconfigPath(f.root)}; !slices.Equal(got, want) {
			t.Errorf("main's teardown command runs:\n got %q\nwant %q", got, want)
		}
		if s := out.String(); !strings.Contains(s, "s-0578: tearing down with main's kluster: block") || !strings.Contains(s, "invalid object name") {
			t.Errorf("the teardown says it runs with main's block, and why: %q", s)
		}
		if _, ok, _ := ReadRecord(f.root, "s-0578"); ok {
			t.Error("the namespace is torn down and its record removed")
		}
	})
}

// showsGit is an execx.Runner whose git show <commit>:<path> answers files,
// by commit:path, and fails as git does for any other, recording each.
type showsGit struct {
	files map[string]string
	shown []string
}

func (g *showsGit) Run(dir, _ string, args ...string) (string, error) {
	g.shown = append(g.shown, dir+" "+strings.Join(args, " "))
	if data, ok := g.files[args[len(args)-1]]; ok && args[0] == "show" {
		return data, nil
	}
	return "fatal: invalid object name", errors.New("exit status 128")
}

func (g *showsGit) RunInput(dir, name, _ string, args ...string) (string, error) {
	return g.Run(dir, name, args...)
}

func (g *showsGit) LookPath(name string) (string, error) { return name, nil }

// ADR-0353, S-0901: AtCommitIn reads the block and the cluster its config
// names at the commit with the git it is given, in the folder it is given,
// and refuses what AtCommit refuses, in its words, naming the commit.
func TestAtCommitInReadsTheBlockWithTheGitItIsGiven(t *testing.T) {
	git := &showsGit{files: map[string]string{
		commitA + ":system-flow.yaml":         branchManifest("  deploy: [scripts/deploy.sh]\n"),
		commitA + ":integration/kluster.yaml": "name: authstar-next\nprovider: k3d\n",
	}}
	c, m, err := Cluster{Root: "/root"}.AtCommitIn(git, "/wt", commitA)
	if err != nil {
		t.Fatal(err)
	}
	if c.Name != "authstar-next" || c.Root != "/root" || c.Config != "integration/kluster.yaml" || m.Kluster == nil || m.Name != "authstar" {
		t.Errorf("the cluster and block at the commit: %+v %+v", c, m)
	}
	want := []string{"/wt show " + commitA + ":system-flow.yaml", "/wt show " + commitA + ":integration/kluster.yaml"}
	if !slices.Equal(git.shown, want) {
		t.Errorf("read with git show in the folder given:\n got %q\nwant %q", git.shown, want)
	}
	for _, c := range []struct {
		name  string
		files map[string]string
		want  string
	}{
		{"commit gone", nil, "read system-flow.yaml at 0123456789ab with git show " + commitA + ":system-flow.yaml in /wt"},
		{"no block", map[string]string{commitA + ":system-flow.yaml": "version: 1\nname: authstar\n"}, "system-flow.yaml at 0123456789ab has no kluster: block"},
		{"no config", map[string]string{commitA + ":system-flow.yaml": branchManifest("  deploy: [scripts/deploy.sh]\n")}, "read integration/kluster.yaml at 0123456789ab"},
	} {
		if _, _, err := (Cluster{Root: "/root"}).AtCommitIn(&showsGit{files: c.files}, "/wt", commitA); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: refused with %v, want %q", c.name, err, c.want)
		}
	}
}

// git reads a story's commits in its worktree, else in the checkout its
// namespace was deployed from, else in the main checkout.
func TestCommitsDir(t *testing.T) {
	wt, checkout := t.TempDir(), t.TempDir()
	gone := filepath.Join(wt, "gone")
	for _, tc := range []struct{ worktree, checkout, want string }{
		{wt, checkout, wt},
		{gone, checkout, checkout},
		{"", checkout, checkout},
		{gone, "", "/root"},
		{gone, gone, "/root"},
	} {
		if got := CommitsDir("/root", tc.worktree, tc.checkout); got != tc.want {
			t.Errorf("CommitsDir(%q, %q) = %q, want %q", tc.worktree, tc.checkout, got, tc.want)
		}
	}
}

// S-0890: a promotion deploys main's head with main's block, the one it is
// given, and reads no branch's.
func TestPromoteBuildsMainsBlock(t *testing.T) {
	f := teardownSetup(t)
	f.branch.files["system-flow.yaml"] = branchManifest("  deploy: [scripts/deploy.sh]\n  components:\n    - {name: z, build: [scripts/build-z.sh, z]}\n")
	r, err := f.c.Promote(context.Background(), f.m, "main", &bytes.Buffer{})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := stepNames(r.Steps), []string{"build=passed", "load=passed", "deploy=passed"}; !slices.Equal(got, want) {
		t.Errorf("main's build runs:\n got %q\nwant %q", got, want)
	}
	if calls := f.calls(t); !slices.Contains(calls, "build "+MainWorktree(f.root)+" --all") {
		t.Errorf("main's build command runs: %q", calls)
	}
	if len(f.branch.shown) != 0 {
		t.Errorf("a promotion reads no branch's block: %q", f.branch.shown)
	}
}

// ADR-0349 §2: a namespace's first deploy holds it from its start, a deploy
// in place carries the time it reads on, a record written before held_since
// was kept gives its started_at, and a record with no time at all is held
// from the deploy.
func TestHeldSince(t *testing.T) {
	start := time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)
	held := start.Add(-3 * time.Hour)
	started := start.Add(-time.Hour)
	for _, c := range []struct {
		name string
		prev Record
		had  bool
		want time.Time
	}{
		{"a first deploy", Record{}, false, start},
		{"a deploy in place", Record{HeldSince: held, StartedAt: started}, true, held},
		{"a deploy in place over a record written before held_since", Record{StartedAt: started}, true, started},
		{"a deploy over a record with no time", Record{}, true, start},
	} {
		if got := heldSince(c.prev, c.had, start); !got.Equal(c.want) {
			t.Errorf("%s: held since %v, want %v", c.name, got, c.want)
		}
	}
	if got := (Record{StartedAt: started}).Held(); !got.Equal(started) {
		t.Errorf("a record with no held_since is held since its started_at: %v", got)
	}
	if got := (Record{HeldSince: held, StartedAt: started}).Held(); !got.Equal(held) {
		t.Errorf("a record is held since its held_since: %v", got)
	}
}

// ADR-0349 §2: a deploy in place keeps the namespace's held_since, and a
// teardown drops it with the record, so the next deploy holds the namespace
// afresh; a deploy in place over a record written before held_since was kept
// carries its started_at on.
func TestADeployInPlaceKeepsHeldSinceAndATeardownDropsIt(t *testing.T) {
	f := teardownSetup(t)
	f.deployed(t, "S-0578")
	first, _, err := ReadRecord(f.root, "s-0578")
	if err != nil || first.HeldSince.IsZero() || !first.HeldSince.Equal(first.StartedAt) {
		t.Fatalf("the first deploy holds the namespace from its start: %+v %v", first, err)
	}
	if _, err := f.c.Deploy(context.Background(), f.m, "S-0578", "in-progress", f.worktree, commitB, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	again, _, err := ReadRecord(f.root, "s-0578")
	if err != nil || again.Commit != commitB || !again.HeldSince.Equal(first.HeldSince) {
		t.Errorf("a deploy in place keeps held_since %v: %+v %v", first.HeldSince, again, err)
	}
	if _, err := f.c.Teardown(context.Background(), f.m, "S-0578", f.worktree, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	f.deployed(t, "S-0578")
	fresh, _, err := ReadRecord(f.root, "s-0578")
	if err != nil || !fresh.HeldSince.Equal(fresh.StartedAt) || !fresh.HeldSince.After(first.HeldSince) {
		t.Errorf("a deploy after a teardown holds the namespace afresh, after %v: %+v %v", first.HeldSince, fresh, err)
	}

	old := fresh
	old.HeldSince, old.StartedAt = time.Time{}, time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	if err := putRecord(f.root, old); err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(RecordPath(f.root, "s-0578")); err != nil || strings.Contains(string(data), "held_since") {
		t.Fatalf("a record with no held_since writes none: %s %v", data, err)
	}
	f.deployed(t, "S-0578")
	if r, _, err := ReadRecord(f.root, "s-0578"); err != nil || !r.HeldSince.Equal(old.StartedAt) {
		t.Errorf("a deploy in place over a record written before held_since carries its started_at %v: %+v %v", old.StartedAt, r, err)
	}
}

// moves are a story's transitions into states at the times given, oldest
// first.
func moves(steps ...string) []workitem.Transition {
	var out []workitem.Transition
	for i := 0; i+1 < len(steps); i += 2 {
		out = append(out, workitem.Transition{To: steps[i], At: steps[i+1], By: "agent"})
	}
	return out
}

// ADR-0349 §1: a namespace is kept from review when its story last entered
// its active state from a waiting one after the namespace was first deployed.
func TestKeptFromReview(t *testing.T) {
	flow := workflow.Baseline()
	before := Record{HeldSince: time.Date(2026, 12, 8, 9, 0, 0, 0, time.UTC)}
	after := Record{HeldSince: time.Date(2026, 12, 8, 11, 0, 0, 0, time.UTC)}
	legacy := Record{StartedAt: before.HeldSince}
	sentBack := moves("ready", "2026-12-08T07:00:00Z", "in-progress", "2026-12-08T08:00:00Z", "review", "2026-12-08T08:30:00Z", "in-progress", "2026-12-08T10:00:00Z")
	for _, c := range []struct {
		name   string
		r      Record
		moves  []workitem.Transition
		status string
		kept   bool
		counts bool
	}{
		{"sent back after the namespace was made", before, sentBack, "in-progress", true, false},
		{"sent back, a record written before held_since", legacy, sentBack, "in-progress", true, false},
		{"sent back, the namespace made again since", after, sentBack, "in-progress", false, true},
		{"pulled from ready", before, moves("ready", "2026-12-08T07:00:00Z", "in-progress", "2026-12-08T10:00:00Z"), "in-progress", false, true},
		{"in review", before, sentBack[:3], "review", false, false},
		{"no record, its asked deploy waiting", Record{}, sentBack, "in-progress", false, true},
		{"no moves", before, nil, "in-progress", false, true},
		{"an entry whose time cannot be read", before, moves("review", "2026-12-08T08:30:00Z", "in-progress", "yesterday"), "in-progress", false, true},
		{"moved into in-progress twice after review", before, append(slices.Clone(sentBack), workitem.Transition{To: "in-progress", At: "2026-12-08T12:00:00Z"}), "in-progress", true, false},
	} {
		if got := KeptFromReview(c.r, c.moves, flow); got != c.kept {
			t.Errorf("%s: kept from review = %t, want %t", c.name, got, c.kept)
		}
		if got := Counts(c.status, c.r, c.moves, flow); got != c.counts {
			t.Errorf("%s: counts = %t, want %t", c.name, got, c.counts)
		}
	}
}

// ADR-0349 §1, §3, I-0453: List names apart, and leaves out of the count, a
// story in progress whose namespace is kept from review: sent back after its
// namespace was made, by held_since or, in a record written before it, by
// started_at. A story pulled into in-progress, and one sent back that made its
// namespace again since, count; with no transitions none is kept.
func TestListLeavesANamespaceKeptFromReviewOutOfTheCount(t *testing.T) {
	root := t.TempDir()
	sentBackAt := time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)
	sentBack := moves("ready", "2026-12-08T07:00:00Z", "in-progress", "2026-12-08T08:00:00Z", "review", "2026-12-08T08:30:00Z", "in-progress", sentBackAt.Format(time.RFC3339))
	pulled := moves("ready", "2026-12-08T07:00:00Z", "in-progress", sentBackAt.Format(time.RFC3339))
	inReview := sentBack[:3]
	for _, r := range []Record{
		{Story: "S-0097", HeldSince: sentBackAt.Add(-time.Hour), StartedAt: sentBackAt.Add(time.Hour)},
		{Story: "S-0093", StartedAt: sentBackAt.Add(-time.Hour)},
		{Story: "S-0092", HeldSince: sentBackAt.Add(time.Hour), StartedAt: sentBackAt.Add(time.Hour)},
		{Story: "S-0094", HeldSince: sentBackAt.Add(time.Minute), StartedAt: sentBackAt.Add(time.Minute)},
		{Story: "S-0095", StartedAt: sentBackAt.Add(time.Minute)},
		{Story: "S-0096", HeldSince: sentBackAt.Add(-2 * time.Hour), StartedAt: sentBackAt.Add(-2 * time.Hour)},
	} {
		r.Namespace, r.Outcome, r.Steps = strings.ToLower(r.Story), OutcomePassed, []Step{}
		if err := putRecord(root, r); err != nil {
			t.Fatal(err)
		}
	}
	queued := time.Date(2026, 12, 8, 11, 0, 0, 0, time.UTC)
	if err := WriteAskedJob(root, AskedJob{ID: "S-0098-deploy", Kind: KindDeploy, Story: "S-0098", By: "agent-S-0098", QueuedAt: queued}); err != nil {
		t.Fatal(err)
	}
	history := map[string][]workitem.Transition{
		"S-0097": sentBack, // sent back, its namespace made before
		"S-0093": sentBack, // the same, its record written before held_since
		"S-0092": sentBack, // sent back, torn down and deployed again since
		"S-0094": pulled,   // pulled, deployed since
		"S-0095": sentBack, // a record written before held_since, deployed since
		"S-0096": inReview, // in review
		"S-0098": sentBack, // no record, its asked deploy waiting
	}
	column := func(s string) string { return history[s][len(history[s])-1].To }
	l, err := List(root, ListOptions{Limit: 2, Column: column, Transitions: func(s string) []workitem.Transition { return history[s] }})
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"S-0092", "S-0094", "S-0095", "S-0098"}; l.Live != 4 || !slices.Equal(l.Holding, want) {
		t.Errorf("held = %d, %q, want %q", l.Live, l.Holding, want)
	}
	if want := []string{"S-0093", "S-0097"}; !slices.Equal(l.Kept, want) {
		t.Errorf("kept from review = %q, want %q", l.Kept, want)
	}

	bare, err := List(root, ListOptions{Limit: 2, Column: column})
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"S-0092", "S-0093", "S-0094", "S-0095", "S-0097", "S-0098"}; bare.Live != 6 || !slices.Equal(bare.Holding, want) || bare.Kept == nil || len(bare.Kept) != 0 {
		t.Errorf("with no transitions none is kept: held %q, kept %q", bare.Holding, bare.Kept)
	}
	data, err := json.Marshal(bare)
	if err != nil || !strings.Contains(string(data), `"kept":[]`) {
		t.Errorf("a listing with none kept says so with an empty list: %s %v", data, err)
	}
}
