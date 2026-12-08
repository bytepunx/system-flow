package cmd

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/config"
)

// hostWideChecksLab is a host configuration holding the retired host-wide
// checks list and timeout (ADR-0341 §4), and a reader of it as saved.
func hostWideChecksLab(t *testing.T) (load func() config.Config, held config.ChecksConfig) {
	t.Helper()
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	load = func() config.Config {
		t.Helper()
		cfg, _, err := config.Load(configOf(t))
		if err != nil {
			t.Fatal(err)
		}
		return cfg
	}
	cfg := load()
	cfg.Checks.Commands = []config.NamedCommand{{Name: "golden", Command: []string{"scripts/golden.sh", "{story}"}}, {Name: "lint", Command: []string{"make", "lint"}}}
	cfg.Checks.TimeoutMinutes = 25
	if err := config.Save(configOf(t), cfg); err != nil {
		t.Fatal(err)
	}
	return load, cfg.Checks
}

// ADR-0341 §4: flai serve checks move writes the host-wide list and timeout
// into each named project's own checks, keeps and names an override a project
// already has, and removes the host-wide keys, in one save.
func TestServeChecksMoveWritesEachProjectAndRemovesTheHostWideKeys(t *testing.T) {
	t.Parallel()
	load, held := hostWideChecksLab(t)
	one, two, kept := tempProject(t), tempProject(t), tempProject(t)
	if _, errOut, code := runIn(t, kept, "serve", "checks", "set", "--name", "own", "--", "make", "own"); code != 0 {
		t.Fatalf("set: %s", errOut)
	}
	out, errOut, code := runIn(t, one, "serve", "checks", "move", "--to", one, "--to", two, "--to", kept, "--to", one)
	if code != 0 {
		t.Fatalf("move: %d %s", code, errOut)
	}
	for _, want := range []string{one + ": moved the host-wide list into its own checks", two + ": moved the host-wide list into its own checks",
		kept + ": kept its own checks as they are", "checks.timeout_minutes are removed"} {
		if !strings.Contains(out, want) {
			t.Errorf("move says %q: %s", want, out)
		}
	}
	if strings.Count(out, one+":") != 1 {
		t.Errorf("a project named twice is moved into once: %s", out)
	}
	got := load()
	if got.Checks.HostWideHeld() {
		t.Errorf("the host-wide keys are removed: %+v", got.Checks)
	}
	for _, root := range []string{one, two} {
		p := got.Checks.Project(root)
		if len(p.Commands) != 2 || p.Commands[0].Name != "golden" || p.Commands[0].Command[1] != "{story}" || p.Commands[1].Name != "lint" || p.TimeoutMinutes != held.TimeoutMinutes {
			t.Errorf("%s's own checks are the host-wide list and timeout: %+v", root, p)
		}
	}
	if p := got.Checks.Project(kept); len(p.Commands) != 1 || p.Commands[0].Name != "own" || p.TimeoutMinutes != 0 {
		t.Errorf("an override a project already has is kept as it is: %+v", p)
	}
	if out, _, _ := runIn(t, two, "serve", "checks", "show"); !strings.Contains(out, "commands: this project's own, on this host") || strings.Contains(out, "refused") {
		t.Errorf("once moved, the project runs its own and nothing is refused: %s", out)
	}
}

// ADR-0341 §4: move --json says what it did for each project and what it
// removed.
func TestServeChecksMoveJSON(t *testing.T) {
	t.Parallel()
	_, _ = hostWideChecksLab(t)
	root := tempProject(t)
	js, errOut, code := runIn(t, root, "serve", "checks", "move", "--to", root, "--json")
	if code != 0 {
		t.Fatalf("move --json: %d %s", code, errOut)
	}
	var moved struct {
		Projects []struct {
			Project string `json:"project"`
			Outcome string `json:"outcome"`
		} `json:"projects"`
		Removed  bool `json:"host_wide_removed"`
		HostWide struct {
			Commands       []config.NamedCommand `json:"commands"`
			TimeoutMinutes int                   `json:"timeout_minutes"`
		} `json:"host_wide"`
	}
	if err := json.Unmarshal([]byte(js), &moved); err != nil {
		t.Fatalf("%v\n%s", err, js)
	}
	if len(moved.Projects) != 1 || moved.Projects[0].Project != root || moved.Projects[0].Outcome != "moved" || !moved.Removed ||
		len(moved.HostWide.Commands) != 2 || moved.HostWide.TimeoutMinutes != 25 {
		t.Errorf("move --json: %s", js)
	}
}

// ADR-0341 §4: move refuses, writing nothing, with no --to, with a --to that
// is not a project, and when the host holds no host-wide list.
func TestServeChecksMoveRefusesWritingNothing(t *testing.T) {
	t.Parallel()
	_, _ = hostWideChecksLab(t)
	root := tempProject(t)
	before, err := os.ReadFile(configOf(t))
	if err != nil {
		t.Fatal(err)
	}
	notProject := t.TempDir()
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"serve", "checks", "move"}, "--to <root>"},
		{[]string{"serve", "checks", "move", "--to", root, "--to", notProject}, "name the main checkout of a system-flow project; nothing is moved"},
	} {
		if _, errOut, code := runIn(t, root, c.args...); code == 0 || !strings.Contains(errOut, c.want) {
			t.Errorf("%v: %d %s, want a refusal naming %q", c.args, code, errOut, c.want)
		}
		if after, _ := os.ReadFile(configOf(t)); string(after) != string(before) {
			t.Errorf("%v wrote the configuration:\n%s", c.args, after)
		}
	}

	if _, errOut, code := runIn(t, root, "serve", "checks", "clear", "--host-wide"); code != 0 {
		t.Fatalf("clear --host-wide: %s", errOut)
	}
	cleared, err := os.ReadFile(configOf(t))
	if err != nil {
		t.Fatal(err)
	}
	if _, errOut, code := runIn(t, root, "serve", "checks", "move", "--to", root); code == 0 || !strings.Contains(errOut, "holds no host-wide checks list") {
		t.Errorf("nothing held: %d %s", code, errOut)
	}
	if after, _ := os.ReadFile(configOf(t)); string(after) != string(cleared) {
		t.Errorf("a move with nothing held wrote the configuration:\n%s", after)
	}
}

// ADR-0341 §4: clear --host-wide removes the host-wide keys and leaves each
// project's own; with nothing held it says so and writes nothing; it takes
// neither a name nor --project.
func TestServeChecksClearHostWide(t *testing.T) {
	t.Parallel()
	load, _ := hostWideChecksLab(t)
	root := tempProject(t)
	if _, errOut, code := runIn(t, root, "serve", "checks", "set", "--name", "own", "--", "make", "own"); code != 0 {
		t.Fatalf("set: %s", errOut)
	}
	for _, args := range [][]string{{"serve", "checks", "clear", "--host-wide", "golden"}, {"serve", "checks", "clear", "--host-wide", "--project", root}} {
		if _, errOut, code := runIn(t, root, args...); code == 0 || !strings.Contains(errOut, "--host-wide removes the host-wide list alone") {
			t.Errorf("%v: %d %s", args, code, errOut)
		}
	}
	if !load().Checks.HostWideHeld() {
		t.Fatal("a refused clear removed the host-wide keys")
	}
	out, errOut, code := runIn(t, root, "serve", "checks", "clear", "--host-wide")
	if code != 0 || !strings.Contains(out, "checks.timeout_minutes are removed") {
		t.Fatalf("clear --host-wide: %d %s %s", code, out, errOut)
	}
	got := load()
	if got.Checks.HostWideHeld() {
		t.Errorf("the host-wide keys are removed: %+v", got.Checks)
	}
	if p := got.Checks.Project(root); len(p.Commands) != 1 || p.Commands[0].Name != "own" {
		t.Errorf("the project's own checks are left: %+v", p)
	}
	before, err := os.ReadFile(configOf(t))
	if err != nil {
		t.Fatal(err)
	}
	if out, _, code := runIn(t, root, "serve", "checks", "clear", "--host-wide"); code != 0 || !strings.Contains(out, "holds no host-wide checks list: nothing is removed") {
		t.Errorf("nothing held: %d %s", code, out)
	}
	if after, _ := os.ReadFile(configOf(t)); string(after) != string(before) {
		t.Errorf("a clear with nothing held wrote the configuration:\n%s", after)
	}
}
