package hostmigrate

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/config"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/serve"
)

const head = "version: 1\nname: demo\nlayout:\n  design: design\n  docs: docs\n  wip: wip\n"

// project writes a project whose manifest is body under parent/name, and
// returns its root.
func project(t *testing.T, parent, name, body string) string {
	t.Helper()
	root := filepath.Join(parent, name)
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, manifest.File), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return root
}

func hostWith(n *int) config.Config {
	var cfg config.Config
	cfg.Agent.AutoRestarts = n
	return cfg
}

func intp(n int) *int { return &n }

func TestRegistryHoldsAutoRestartsFirst(t *testing.T) {
	if got := Keys(); len(got) == 0 || got[0] != "agent.auto_restarts" {
		t.Fatalf("Keys() = %v, want agent.auto_restarts first", got)
	}
	s, err := Lookup("agent.auto_restarts")
	if err != nil {
		t.Fatal(err)
	}
	if v, set := s.Host(hostWith(intp(3))); v != "3" || !set {
		t.Errorf("Host(3) = %q, %v; want \"3\", true", v, set)
	}
	if v, set := s.Host(hostWith(intp(0))); v != "0" || !set {
		t.Errorf("Host(0) = %q, %v; want \"0\", true", v, set)
	}
	if v, set := s.Host(hostWith(nil)); v != "" || set {
		t.Errorf("Host(unset) = %q, %v; want unset", v, set)
	}
	dir := t.TempDir()
	cases := []struct {
		name, body, want string
		set, fails       bool
	}{
		{"unset", head, "", false, false},
		{"other agent fields", head + "agent:\n  harness: claude\n", "", false, false},
		{"five", head + "agent:\n  auto_restarts: 5\n", "5", true, false},
		{"zero", head + "agent:\n  auto_restarts: 0\n", "0", true, false},
		{"negative", head + "agent:\n  auto_restarts: -1\n", "", false, true},
	}
	for _, c := range cases {
		m, err := manifest.Load(filepath.Join(project(t, dir, strings.ReplaceAll(c.name, " ", "-"), c.body), manifest.File))
		if err != nil {
			t.Fatalf("%s: load: %v", c.name, err)
		}
		v, set, err := s.Project(m)
		if v != c.want || set != c.set || (err != nil) != c.fails {
			t.Errorf("%s: Project = %q, %v, %v; want %q, %v, error %v", c.name, v, set, err, c.want, c.set, c.fails)
		}
	}
}

func TestLookupUnknownNamesTheKeys(t *testing.T) {
	_, err := Lookup("agent.harness")
	if err == nil {
		t.Fatal("Lookup(agent.harness) succeeded; want an error")
	}
	if !strings.Contains(err.Error(), "agent.harness") || !strings.Contains(err.Error(), "agent.auto_restarts") {
		t.Errorf("error %q should name the key asked for and the keys held", err)
	}
}

func TestSettingsIsACopy(t *testing.T) {
	got := Settings()
	got[0].Key = "changed"
	if Keys()[0] != "agent.auto_restarts" {
		t.Fatal("changing what Settings returned changed the registry")
	}
}

func TestPlanOutcomes(t *testing.T) {
	dir := t.TempDir()
	unset := project(t, dir, "unset", head)
	own := project(t, dir, "own", head+"agent:\n  auto_restarts: 0\n")
	broken := project(t, dir, "broken", "version: 1\nname: [unclosed\n")
	negative := project(t, dir, "negative", head+"agent:\n  auto_restarts: -2\n")
	missing := filepath.Join(dir, "missing")
	projects := ReadProjects([]string{unset, own, broken, negative, missing})
	s, err := Lookup("agent.auto_restarts")
	if err != nil {
		t.Fatal(err)
	}

	t.Run("host sets it", func(t *testing.T) {
		steps := Plan(s, hostWith(intp(4)), projects)
		want := []Step{
			{Key: "agent.auto_restarts", Root: unset, Outcome: Write, Host: "4"},
			{Key: "agent.auto_restarts", Root: own, Outcome: Keep, Host: "4", Project: "0"},
		}
		if !reflect.DeepEqual(steps[:2], want) {
			t.Errorf("Plan = %+v, want %+v", steps[:2], want)
		}
		for i, root := range []string{broken, negative, missing} {
			st := steps[2+i]
			if st.Root != root || st.Outcome != Refused || st.Host != "4" {
				t.Errorf("step for %s = %+v, want refused with the host's value", root, st)
			}
			if !strings.Contains(st.Reason, root) || !strings.Contains(st.Reason, "agent.auto_restarts") {
				t.Errorf("reason %q should name the project and the setting", st.Reason)
			}
		}
		if !strings.Contains(steps[2].Reason, "flai check") {
			t.Errorf("reason %q should say what to do", steps[2].Reason)
		}
	})

	t.Run("host does not set it", func(t *testing.T) {
		steps := Plan(s, hostWith(nil), projects)
		if got := steps[0]; got.Outcome != Nothing || got.Host != "" {
			t.Errorf("unset project = %+v, want nothing to do", got)
		}
		if got := steps[1]; got.Outcome != Keep || got.Project != "0" {
			t.Errorf("own value = %+v, want keep 0", got)
		}
		if got := steps[2]; got.Outcome != Refused {
			t.Errorf("broken manifest = %+v, want refused", got)
		}
	})

	if got := Plan(s, hostWith(intp(1)), nil); len(got) != 0 {
		t.Errorf("Plan over no projects = %+v, want none", got)
	}
}

func TestServedRoots(t *testing.T) {
	host := t.TempDir()
	dir := serve.Dir(filepath.Join(host, "serve"))
	imports := t.TempDir()
	registered := project(t, t.TempDir(), "registered", head)
	both := project(t, imports, "both", head)
	below := project(t, filepath.Join(imports, "org"), "below", head)
	gone := project(t, imports, "gone", head)
	plain := filepath.Join(imports, "plain")
	for _, repo := range []string{both, below, gone, plain} {
		if err := os.MkdirAll(filepath.Join(repo, ".git"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for i, root := range []string{registered, both} {
		e := serve.Entry{Key: []string{"r", "b"}[i], Root: root, URL: "http://127.0.0.1:4242", KeyFile: filepath.Join(host, "key")}
		if err := dir.Register(e); err != nil {
			t.Fatal(err)
		}
	}
	if err := dir.RemoveRoot(gone); err != nil {
		t.Fatal(err)
	}
	got, err := ServedRoots(dir, []string{imports})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{both, below, registered}
	slices.Sort(want)
	if !reflect.DeepEqual(got, want) {
		t.Errorf("ServedRoots = %v, want %v, each once and sorted", got, want)
	}

	empty, err := ServedRoots(serve.Dir(filepath.Join(t.TempDir(), "serve")), nil)
	if err != nil || len(empty) != 0 {
		t.Errorf("ServedRoots on a fresh host = %v, %v; want none", empty, err)
	}

	bad := serve.Dir(filepath.Join(t.TempDir(), "serve"))
	if err := os.MkdirAll(string(bad), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(string(bad), "projects.json"), []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := ServedRoots(bad, nil); err == nil || !strings.Contains(err.Error(), string(bad)) {
		t.Errorf("ServedRoots over a broken registry = %v, want an error naming %s", err, bad)
	}
}
