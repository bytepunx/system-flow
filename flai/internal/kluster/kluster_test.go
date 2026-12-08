package kluster

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"math/big"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/manifest"
)

// fakeKluster is a kluster on PATH that logs its working directory and
// arguments, one call a line, to $FAKE_LOG; prints $FAKE_STATUS's file for
// status, or kluster's line for no clusters when there is none; refuses up,
// as kluster v1.3.1 does, for a cluster that file lists by its config's name;
// writes a kubeconfig where kubeconfig --output names, a copy of
// $FAKE_KUBECONFIG's file when it is set; and exits 3 for the subcommand
// $FAKE_FAIL.
const fakeKluster = `#!/bin/sh
echo "$(pwd) $*" >> "$FAKE_LOG"
sub=""
out=""
cfg=""
prev=""
for a in "$@"; do
  case "$prev" in --provider|--name) prev=""; continue ;; --config) cfg="$a"; prev=""; continue ;; --output) out="$a"; prev=""; continue ;; esac
  case "$a" in --config|--provider|--name|--output) prev="$a" ;; --*) ;; *) [ -z "$sub" ] && sub="$a" ;; esac
done
if [ "$sub" = "$FAKE_FAIL" ]; then echo "kluster: $sub broke" >&2; exit 3; fi
name=$(sed -n 's/^name: *//p' "$cfg")
case "$sub" in
  up)
    if [ -f "$FAKE_STATUS" ] && awk -v n="$name" '$1 == n { found = 1 } END { exit !found }' "$FAKE_STATUS"; then
      echo "Error: create cluster: cluster \"$name\" already exists" >&2; exit 1
    fi
    echo "creating cluster"; echo "cluster ready" ;;
  down) echo "deleted" ;;
  status) if [ -f "$FAKE_STATUS" ]; then cat "$FAKE_STATUS"; else echo "No clusters found."; fi ;;
  kubeconfig) if [ -n "$FAKE_KUBECONFIG" ]; then cp "$FAKE_KUBECONFIG" "$out"; else echo "apiVersion: v1" > "$out"; fi ;;
esac
`

// resolvedTempDir is t.TempDir with its symlinks resolved, for a folder a
// fake script runs in: $(pwd) prints the resolved path, which on macOS,
// where /var is a link to /private/var, is not the one t.TempDir names.
func resolvedTempDir(t *testing.T) string {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return dir
}

type fixture struct {
	root, log, status string
	c                 Cluster
}

// setup makes a project with a kluster config and puts the fake kluster
// first on PATH, with nothing else on it.
func setup(t *testing.T, config string) fixture {
	t.Helper()
	root, bin := resolvedTempDir(t), t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "kluster"), []byte(fakeKluster), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "integration"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "integration", "kluster.yaml"), []byte(config), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+"/usr/bin"+string(os.PathListSeparator)+"/bin")
	f := fixture{root: root, log: filepath.Join(t.TempDir(), "log"), status: filepath.Join(t.TempDir(), "status")}
	t.Setenv("FAKE_LOG", f.log)
	t.Setenv("FAKE_STATUS", f.status)
	t.Setenv("FAKE_FAIL", "")
	t.Setenv("FAKE_KUBECONFIG", "")
	m := manifest.Manifest{Name: "authstar", Kluster: &manifest.Kluster{Config: "integration/kluster.yaml", Deploy: []string{"scripts/kluster-deploy.sh"}}}
	c, err := New(root, m, System{})
	if err != nil {
		t.Fatal(err)
	}
	f.c = c
	return f
}

const authstarConfig = "name: authstar-integration\nprofile: authstar\nprovider: k3d\ntrust-domain: authstar.cluster.local\n"

func (f fixture) calls(t *testing.T) []string {
	t.Helper()
	data, err := os.ReadFile(f.log)
	if err != nil {
		return nil
	}
	return strings.Split(strings.TrimSpace(string(data)), "\n")
}

func TestNewReadsTheConfig(t *testing.T) {
	f := setup(t, "name: shop\n")
	if f.c.Name != "shop" || f.c.Provider != "k3d" || f.c.Profile != "" || f.c.Context() != "k3d-shop" || f.c.Config != "integration/kluster.yaml" {
		t.Errorf("the cluster is what its config names, k3d by default: %+v", f.c)
	}
	if _, err := New(f.root, manifest.Manifest{Name: "x"}, System{}); !errors.Is(err, ErrNoBlock) || !strings.Contains(err.Error(), "kluster:") || !strings.Contains(err.Error(), "turn the kluster host action on") || strings.Contains(err.Error(), "add one") {
		t.Errorf("no block says to turn the kluster host action on, not to edit the file: %v", err)
	}
	m := manifest.Manifest{Kluster: &manifest.Kluster{Config: "nowhere.yaml"}}
	if _, err := New(f.root, m, System{}); err == nil || !strings.Contains(err.Error(), "nowhere.yaml") {
		t.Errorf("a config that is not there is said: %v", err)
	}
}

// ADR-0319 §2: NewOr reads the config file from the main checkout's root
// when it is there, and from the fallback, the story's worktree, otherwise;
// Root stays the main checkout's.
func TestNewOrReadsTheConfigFromTheFallback(t *testing.T) {
	f := setup(t, "name: shop\n")
	wt := t.TempDir()
	if err := os.MkdirAll(filepath.Join(wt, "integration"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(wt, "integration", "kluster.yaml"), []byte("name: worktree\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	m := manifest.Manifest{Kluster: &manifest.Kluster{Config: "integration/kluster.yaml"}}
	if c, err := NewOr(f.root, wt, m, System{}); err != nil || c.Name != "shop" || c.Root != f.root {
		t.Errorf("the main checkout's config is read first: %+v %v", c, err)
	}
	if err := os.Remove(filepath.Join(f.root, "integration", "kluster.yaml")); err != nil {
		t.Fatal(err)
	}
	if c, err := NewOr(f.root, wt, m, System{}); err != nil || c.Name != "worktree" || c.Root != f.root {
		t.Errorf("with none there, the worktree's: %+v %v", c, err)
	}
	if _, err := New(f.root, m, System{}); err == nil || !strings.Contains(err.Error(), f.root) {
		t.Errorf("New reads the main checkout alone: %v", err)
	}
	if _, err := NewOr(f.root, t.TempDir(), m, System{}); err == nil || !strings.Contains(err.Error(), "integration/kluster.yaml") {
		t.Errorf("a config in neither is said: %v", err)
	}
}

func TestArgs(t *testing.T) {
	c := Cluster{Root: "/r", Config: "integration/kluster.yaml", Name: "a", Provider: "k3d"}
	for _, tc := range []struct {
		got  []string
		want string
	}{
		{c.UpArgs(), "--config integration/kluster.yaml --provider k3d up"},
		{c.DownArgs(), "--config integration/kluster.yaml --provider k3d down --name a --yes"},
		{c.StatusArgs(), "--config integration/kluster.yaml --provider k3d status"},
		{c.KubeconfigArgs(), "--config integration/kluster.yaml --provider k3d kubeconfig --name a --output " + filepath.Join("/r", ".flai-cache", "kluster", "kubeconfig")},
	} {
		if got := strings.Join(tc.got, " "); got != tc.want {
			t.Errorf("args %q, want %q", got, tc.want)
		}
	}
}

func TestUpStreamsAndWritesTheKubeconfig(t *testing.T) {
	f := setup(t, authstarConfig)
	var out bytes.Buffer
	if err := f.c.Up(context.Background(), &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "creating cluster") || !strings.Contains(out.String(), "cluster ready") {
		t.Errorf("kluster's output is streamed: %q", out.String())
	}
	calls := f.calls(t)
	want := []string{
		f.root + " --config integration/kluster.yaml --provider k3d status",
		f.root + " --config integration/kluster.yaml --provider k3d up",
		f.root + " --config integration/kluster.yaml --provider k3d kubeconfig --name authstar-integration --output " + KubeconfigPath(f.root),
	}
	if !slices.Equal(calls, want) {
		t.Errorf("up of a cluster status does not list runs status, kluster up, then kubeconfig, in the root:\n got %q\nwant %q", calls, want)
	}
	if data, err := os.ReadFile(KubeconfigPath(f.root)); err != nil || !strings.Contains(string(data), "apiVersion") {
		t.Errorf("the kubeconfig is kept under .flai-cache/kluster: %v %q", err, data)
	}
}

// TestUpOfARunningClusterWritesItsKubeconfigAgain reproduces I-0367: the
// cluster's k3d containers restarted and its API port moved, so the kept
// kubeconfig named the old one, and flai kluster up, which ran kluster up
// first, failed on kluster's "already exists" and never wrote it again.
func TestUpOfARunningClusterWritesItsKubeconfigAgain(t *testing.T) {
	f := setup(t, authstarConfig)
	if err := os.WriteFile(f.status, []byte("NAME                  RUNNING  AGE\nauthstar-integration  yes      3d2h\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(KubeconfigPath(f.root)), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(KubeconfigPath(f.root), []byte("server: https://127.0.0.1:41600\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := f.c.Up(context.Background(), &out); err != nil {
		t.Fatalf("up of a running cluster writes its kubeconfig again rather than failing on kluster up: %v\n%s", err, out.String())
	}
	if !strings.Contains(out.String(), "the cluster authstar-integration is up already") || !strings.Contains(out.String(), "writes its kubeconfig again") {
		t.Errorf("up says the cluster was up already and its kubeconfig is written again: %q", out.String())
	}
	want := []string{
		f.root + " --config integration/kluster.yaml --provider k3d status",
		f.root + " --config integration/kluster.yaml --provider k3d kubeconfig --name authstar-integration --output " + KubeconfigPath(f.root),
	}
	if calls := f.calls(t); !slices.Equal(calls, want) {
		t.Errorf("up of a running cluster runs status and kubeconfig, and no kluster up:\n got %q\nwant %q", calls, want)
	}
	if data, err := os.ReadFile(KubeconfigPath(f.root)); err != nil || strings.Contains(string(data), "41600") || !strings.Contains(string(data), "apiVersion") {
		t.Errorf("the stale kubeconfig is written again: %v %q", err, data)
	}
}

func TestUpOfAStoppedClusterIsRefused(t *testing.T) {
	f := setup(t, authstarConfig)
	if err := os.WriteFile(f.status, []byte("NAME                  RUNNING  AGE\nauthstar-integration  no       3d2h\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	err := f.c.Up(context.Background(), &out)
	if err == nil {
		t.Fatal("up of a stopped cluster is refused")
	}
	for _, w := range []string{"authstar-integration", "stopped", "docker ps -a --filter name=k3d-authstar-integration", "docker start", "flai kluster up", "flai kluster down"} {
		if !strings.Contains(err.Error(), w) {
			t.Errorf("the refusal names %q: %v", w, err)
		}
	}
	if calls := f.calls(t); len(calls) != 1 || !strings.HasSuffix(calls[0], " status") {
		t.Errorf("only status runs for a stopped cluster: %q", calls)
	}
	if _, err := os.Stat(KubeconfigPath(f.root)); err == nil {
		t.Error("a stopped cluster's kubeconfig is not written")
	}
}

func TestUpWhoseStatusFailsRunsNothingMore(t *testing.T) {
	f := setup(t, authstarConfig)
	t.Setenv("FAKE_FAIL", "status")
	var out bytes.Buffer
	if err := f.c.Up(context.Background(), &out); err == nil || !strings.Contains(err.Error(), "kluster status") {
		t.Errorf("a failed status stops up and says so: %v", err)
	}
	if calls := f.calls(t); len(calls) != 1 {
		t.Errorf("nothing runs after a failed status: %q", calls)
	}
}

func TestUpThatFailsWritesNoKubeconfig(t *testing.T) {
	f := setup(t, authstarConfig)
	t.Setenv("FAKE_FAIL", "up")
	var out bytes.Buffer
	err := f.c.Up(context.Background(), &out)
	if err == nil || !strings.Contains(err.Error(), "kluster up of the cluster authstar-integration") || !strings.Contains(out.String(), "up broke") {
		t.Errorf("a failed up says what failed, and kluster's own words reach out: %v %q", err, out.String())
	}
	if calls := f.calls(t); len(calls) != 2 || !strings.HasSuffix(calls[1], " up") {
		t.Errorf("nothing runs after a failed up: %q", calls)
	}
	if _, err := os.Stat(KubeconfigPath(f.root)); err == nil {
		t.Error("a failed up writes no kubeconfig")
	}
}

func TestDownSkipsKlustersPrompt(t *testing.T) {
	f := setup(t, authstarConfig)
	var out bytes.Buffer
	if err := f.c.Down(context.Background(), &out); err != nil {
		t.Fatal(err)
	}
	if calls := f.calls(t); len(calls) != 1 || calls[0] != f.root+" --config integration/kluster.yaml --provider k3d down --name authstar-integration --yes" {
		t.Errorf("down runs kluster down --yes in the root: %q", calls)
	}
	t.Setenv("FAKE_FAIL", "down")
	if err := f.c.Down(context.Background(), &out); err == nil || !strings.Contains(err.Error(), "kluster down") {
		t.Errorf("a failed down is said: %v", err)
	}
}

func TestStatus(t *testing.T) {
	f := setup(t, authstarConfig)
	for _, tc := range []struct {
		name, table string
		want        Status
	}{
		{"running", "NAME                  RUNNING  AGE\nauthstar-integration  yes      2h50m39s\nmarketeer             yes      1582h7m49s\n",
			Status{Exists: true, Running: true, Age: "2h50m39s", AgeSeconds: 2*3600 + 50*60 + 39, Uptime: 2*time.Hour + 50*time.Minute + 39*time.Second}},
		{"stopped", "NAME                  RUNNING  AGE\nauthstar-integration  no       5m\n",
			Status{Exists: true, Running: false, Age: "5m", AgeSeconds: 300, Uptime: 5 * time.Minute}},
		{"absent", "NAME       RUNNING  AGE\nmarketeer  yes      1h\n", Status{}},
		{"no clusters at all", "No clusters found.\n", Status{}},
		{"a wider table", "NAME                  PROVIDER  RUNNING  NODES  AGE\nauthstar-integration  k3d       yes      1      12m\n",
			Status{Exists: true, Running: true, Age: "12m", AgeSeconds: 720, Uptime: 12 * time.Minute}},
		{"an age that is not a duration", "NAME                  RUNNING  AGE\nauthstar-integration  yes      3d\n",
			Status{Exists: true, Running: true, Age: "3d"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := os.WriteFile(f.status, []byte(tc.table), 0o644); err != nil {
				t.Fatal(err)
			}
			got, err := f.c.Status(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			tc.want.Name, tc.want.Profile, tc.want.Provider, tc.want.Context = "authstar-integration", "authstar", "k3d", "k3d-authstar-integration"
			if got != tc.want {
				t.Errorf("status\n got %+v\nwant %+v", got, tc.want)
			}
		})
	}
}

func TestStatusThatFails(t *testing.T) {
	f := setup(t, authstarConfig)
	t.Setenv("FAKE_FAIL", "status")
	if _, err := f.c.Status(context.Background()); err == nil || !strings.Contains(err.Error(), "kluster status") || !strings.Contains(err.Error(), "status broke") {
		t.Errorf("a failed status says so, with kluster's words: %v", err)
	}
	if err := os.WriteFile(f.status, []byte("NAME  AGE\nauthstar-integration  1h\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("FAKE_FAIL", "")
	if _, err := f.c.Status(context.Background()); err == nil || !strings.Contains(err.Error(), "RUNNING") {
		t.Errorf("a table without RUNNING is an error: %v", err)
	}
}

func TestMissingBinary(t *testing.T) {
	f := setup(t, authstarConfig)
	t.Setenv("PATH", t.TempDir())
	var out bytes.Buffer
	for name, err := range map[string]error{
		"up":   f.c.Up(context.Background(), &out),
		"down": f.c.Down(context.Background(), &out),
	} {
		if !errors.Is(err, ErrNotInstalled) {
			t.Errorf("%s without kluster: %v", name, err)
		}
	}
	_, err := f.c.Status(context.Background())
	if !errors.Is(err, ErrNotInstalled) || !strings.Contains(err.Error(), "install.sh") || !strings.Contains(err.Error(), "go install github.com/bytepunx/kluster/kluster@latest") {
		t.Errorf("the refusal says how to install kluster: %v", err)
	}
}

// authstarKubeconfig is a kubeconfig of the cluster authstar-integration
// whose context names server, and the certificate authority ca, one of
// certificate-authority-data or certificate-authority, with its value.
func authstarKubeconfig(server, ca string) string {
	return "apiVersion: v1\nkind: Config\nclusters:\n- cluster:\n    server: " + server + "\n    " + ca + "\n  name: k3d-authstar-integration\n" +
		"contexts:\n- context:\n    cluster: k3d-authstar-integration\n    user: admin@k3d-authstar-integration\n  name: k3d-authstar-integration\ncurrent-context: k3d-authstar-integration\n"
}

// The servers of a kept kubeconfig whose API port moved, as the k3d
// containers of authstar's cluster restarted (I-0446), and of the one kluster
// kubeconfig writes after.
const (
	staleServer = "https://127.0.0.1:40820"
	freshServer = "https://127.0.0.1:41733"
)

// refused is a probe that finds no server at staleServer, as a moved port
// answers, and answers at any other, recording each server it probed.
func refused(probed *[]string) func(context.Context, kubeCluster) error {
	return func(_ context.Context, e kubeCluster) error {
		*probed = append(*probed, e.Server)
		if e.Server == staleServer {
			return errors.New("dial tcp 127.0.0.1:40820: connect: connection refused")
		}
		return nil
	}
}

// healSetup is setup with a kept kubeconfig naming kept, kluster status
// listing status, and kluster kubeconfig writing one naming freshServer.
func healSetup(t *testing.T, kept, status string) fixture {
	t.Helper()
	f := setup(t, authstarConfig)
	if err := os.MkdirAll(filepath.Dir(KubeconfigPath(f.root)), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(KubeconfigPath(f.root), []byte(kept), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(f.status, []byte(status), 0o644); err != nil {
		t.Fatal(err)
	}
	fresh := filepath.Join(t.TempDir(), "kubeconfig")
	if err := os.WriteFile(fresh, []byte(authstarKubeconfig(freshServer, "certificate-authority-data: RkFLRS1DQQ==")), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("FAKE_KUBECONFIG", fresh)
	return f
}

const (
	runningStatus = "NAME                  RUNNING  AGE\nauthstar-integration  yes      3d2h\n"
	stoppedStatus = "NAME                  RUNNING  AGE\nauthstar-integration  no       3d2h\n"
	absentStatus  = "NAME       RUNNING  AGE\nmarketeer  yes      1h\n"
)

// TestHealWritesAStaleKubeconfigOfARunningClusterAgain reproduces I-0446: the
// cluster's API port moved, so the kept kubeconfig names a server that
// refuses, and only flai kluster up, which a story's agent may not run, wrote
// it again.
func TestHealWritesAStaleKubeconfigOfARunningClusterAgain(t *testing.T) {
	f := healSetup(t, authstarKubeconfig(staleServer, "certificate-authority-data: RkFLRS1DQQ=="), runningStatus)
	var probed []string
	f.c.probe = refused(&probed)
	var out bytes.Buffer
	healed, err := f.c.Heal(context.Background(), &out)
	if err != nil || !healed {
		t.Fatalf("a stale kubeconfig of a running cluster is healed: %v %v\n%s", healed, err, out.String())
	}
	if !slices.Equal(probed, []string{staleServer}) {
		t.Errorf("the kept kubeconfig's server is probed once: %q", probed)
	}
	want := []string{
		f.root + " --config integration/kluster.yaml --provider k3d status",
		f.root + " --config integration/kluster.yaml --provider k3d kubeconfig --name authstar-integration --output " + KubeconfigPath(f.root),
	}
	if calls := f.calls(t); !slices.Equal(calls, want) {
		t.Errorf("a failed probe reads status, then writes the kubeconfig:\n got %q\nwant %q", calls, want)
	}
	for _, w := range []string{KubeconfigPath(f.root), "authstar-integration", staleServer, "connection refused", "writes it again"} {
		if !strings.Contains(out.String(), w) {
			t.Errorf("the heal says %q: %q", w, out.String())
		}
	}
	if data, err := os.ReadFile(KubeconfigPath(f.root)); err != nil || !strings.Contains(string(data), freshServer) || strings.Contains(string(data), staleServer) {
		t.Errorf("the kept kubeconfig names the new server: %v %q", err, data)
	}
}

func TestHealOfAKubeconfigThatAnswersWritesNothing(t *testing.T) {
	kept := authstarKubeconfig(freshServer, "certificate-authority-data: RkFLRS1DQQ==")
	f := healSetup(t, kept, runningStatus)
	var probed []string
	f.c.probe = refused(&probed)
	var out bytes.Buffer
	if healed, err := f.c.Heal(context.Background(), &out); err != nil || healed || out.Len() != 0 {
		t.Errorf("a kubeconfig that answers is not healed: %v %v %q", healed, err, out.String())
	}
	if len(probed) != 1 {
		t.Errorf("its server is probed: %q", probed)
	}
	if calls := f.calls(t); len(calls) != 0 {
		t.Errorf("no kluster runs: %q", calls)
	}
	if data, _ := os.ReadFile(KubeconfigPath(f.root)); string(data) != kept {
		t.Errorf("the kept kubeconfig is unchanged: %q", data)
	}
}

func TestHealOfAStoppedOrAbsentClusterWritesNothing(t *testing.T) {
	for name, status := range map[string]string{"stopped": stoppedStatus, "absent": absentStatus, "no clusters at all": "No clusters found.\n"} {
		t.Run(name, func(t *testing.T) {
			kept := authstarKubeconfig(staleServer, "certificate-authority-data: RkFLRS1DQQ==")
			f := healSetup(t, kept, status)
			var probed []string
			f.c.probe = refused(&probed)
			var out bytes.Buffer
			if healed, err := f.c.Heal(context.Background(), &out); err != nil || healed || out.Len() != 0 {
				t.Errorf("a cluster that does not run is not healed, and the job goes on: %v %v %q", healed, err, out.String())
			}
			if calls := f.calls(t); len(calls) != 1 || !strings.HasSuffix(calls[0], " status") {
				t.Errorf("only status runs: %q", calls)
			}
			if data, _ := os.ReadFile(KubeconfigPath(f.root)); string(data) != kept {
				t.Errorf("the kept kubeconfig is unchanged: %q", data)
			}
		})
	}
}

func TestHealWithoutAKubeconfigDoesNothing(t *testing.T) {
	f := setup(t, authstarConfig)
	var probed []string
	f.c.probe = refused(&probed)
	if healed, err := f.c.Heal(context.Background(), &bytes.Buffer{}); err != nil || healed {
		t.Errorf("with no kubeconfig there is nothing to heal: %v %v", healed, err)
	}
	if len(probed) != 0 || len(f.calls(t)) != 0 {
		t.Errorf("nothing is probed or run: %q %q", probed, f.calls(t))
	}
}

// A kept kubeconfig without the cluster's context does not reach it either,
// so a running cluster's is written again.
func TestHealOfAKubeconfigWithoutTheClustersContext(t *testing.T) {
	f := healSetup(t, "apiVersion: v1\nkind: Config\n", runningStatus)
	var probed []string
	f.c.probe = refused(&probed)
	var out bytes.Buffer
	if healed, err := f.c.Heal(context.Background(), &out); err != nil || !healed || !strings.Contains(out.String(), "no context k3d-authstar-integration") {
		t.Errorf("a kubeconfig without the context is healed, saying why: %v %v %q", healed, err, out.String())
	}
	if len(probed) != 0 {
		t.Errorf("no server is probed: %q", probed)
	}
	if data, _ := os.ReadFile(KubeconfigPath(f.root)); !strings.Contains(string(data), freshServer) {
		t.Errorf("the kept kubeconfig is written again: %q", data)
	}
}

func TestAHealThatFailsSaysWhatToDo(t *testing.T) {
	for _, fail := range []string{"status", "kubeconfig"} {
		t.Run(fail, func(t *testing.T) {
			f := healSetup(t, authstarKubeconfig(staleServer, "certificate-authority-data: RkFLRS1DQQ=="), runningStatus)
			var probed []string
			f.c.probe = refused(&probed)
			t.Setenv("FAKE_FAIL", fail)
			healed, err := f.c.Heal(context.Background(), &bytes.Buffer{})
			if err == nil || healed {
				t.Fatalf("a heal whose %s fails fails: %v %v", fail, healed, err)
			}
			for _, w := range []string{"authstar-integration", KubeconfigPath(f.root), "kluster " + fail, "flai kluster up"} {
				if !strings.Contains(err.Error(), w) {
					t.Errorf("the failure names %q: %v", w, err)
				}
			}
		})
	}
}

// selfSignedCA is the PEM of a certificate authority of its own, which signed
// no certificate any server here presents.
func selfSignedCA(t *testing.T) []byte {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "k3d-other-server-ca"}, NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour), IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
}

// The real probe makes a TLS handshake verified against the kept authority:
// it fails on a refused connection and on a certificate the authority did not
// sign, as when another cluster's API server holds the port (I-0446's
// signet case).
func TestTheProbe(t *testing.T) {
	ts := httptest.NewTLSServer(http.NotFoundHandler())
	defer ts.Close()
	own := base64.StdEncoding.EncodeToString(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: ts.Certificate().Raw}))
	other := base64.StdEncoding.EncodeToString(selfSignedCA(t))
	gone := httptest.NewTLSServer(http.NotFoundHandler())
	gone.Close()
	caFile := filepath.Join(t.TempDir(), "ca.crt")
	if err := os.WriteFile(caFile, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: ts.Certificate().Raw}), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name string
		e    kubeCluster
		want string
	}{
		{"its own authority", kubeCluster{Server: ts.URL, CertificateAuthorityData: own}, ""},
		{"its authority's file", kubeCluster{Server: ts.URL, CertificateAuthority: caFile}, ""},
		{"a tls-server-name its certificate names", kubeCluster{Server: ts.URL, CertificateAuthorityData: own, TLSServerName: "example.com"}, ""},
		{"a tls-server-name it does not", kubeCluster{Server: ts.URL, CertificateAuthorityData: own, TLSServerName: "k3d-other"}, "certificate"},
		{"another cluster's authority", kubeCluster{Server: ts.URL, CertificateAuthorityData: other}, "certificate signed by unknown authority"},
		{"a port no server holds", kubeCluster{Server: gone.URL, CertificateAuthorityData: own}, "refused"},
		{"an authority that is no certificate", kubeCluster{Server: ts.URL, CertificateAuthorityData: "RkFLRS1DQQ=="}, "no PEM certificate"},
		{"a server that is no URL", kubeCluster{Server: "https://", CertificateAuthorityData: own}, "not a URL with a host"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := tlsProbe(context.Background(), tc.e)
			if tc.want == "" && err != nil {
				t.Errorf("the handshake passes: %v", err)
			}
			if tc.want != "" && (err == nil || !strings.Contains(err.Error(), tc.want)) {
				t.Errorf("the probe fails with %q: %v", tc.want, err)
			}
		})
	}

	f := healSetup(t, authstarKubeconfig(ts.URL, "certificate-authority-data: "+own), runningStatus)
	if healed, err := f.c.Heal(context.Background(), &bytes.Buffer{}); err != nil || healed || len(f.calls(t)) != 0 {
		t.Errorf("Heal probes with the real probe by default, and a server that answers is not healed: %v %v %q", healed, err, f.calls(t))
	}
}
