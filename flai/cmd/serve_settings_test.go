package cmd

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/config"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// S-0506, S-0732: flai serve settings prints the host settings settings.get
// gives, its mcp block naming the addresses flai serve mcp bind sets, or
// auto, the default, and what auto resolves to now, as text and as JSON, and
// never the MCP token.
func TestServeSettings(t *testing.T) {
	t.Parallel()
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	root := tempProject(t)
	repo, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	token, _, err := mcpToken(repo, false)
	if err != nil || token == "" {
		t.Fatalf("token: %q %v", token, err)
	}
	native := mcpDocker{engine: "Ubuntu 24.04 LTS"}
	run := func(args ...string) (string, string, int) {
		t.Helper()
		return runWithApp(t, &app{configPath: configOf(t), cwd: root, runner: native}, args...)
	}
	mcpOf := func(js string) map[string]any {
		t.Helper()
		var got struct {
			MCP map[string]any `json:"mcp"`
		}
		if err := json.Unmarshal([]byte(js), &got); err != nil {
			t.Fatalf("--json is not JSON: %v\n%s", err, js)
		}
		return got.MCP
	}
	check := func(bind string, set bool, binds []any, text string) {
		t.Helper()
		out, errOut, code := run("serve", "settings")
		if code != 0 || !strings.Contains(out, text) || !strings.HasPrefix(out, "host settings for t (") {
			t.Errorf("text: %d %q %s", code, out, errOut)
		}
		js, errOut, code := run("serve", "settings", "--json")
		if mcp := mcpOf(js); code != 0 || mcp["bind"] != bind || mcp["bind_set"] != set || !reflect.DeepEqual(mcp["binds"], binds) || mcp["listen"] != nil || mcp["running"] != false {
			t.Errorf("--json: %d %v %s", code, mcp, errOut)
		}
		for _, printed := range []string{out, js} {
			if strings.Contains(printed, token) {
				t.Errorf("the token is printed: %s", printed)
			}
		}
	}
	check("auto", false, []any{"auto"},
		"mcp: not running; bind auto (default; flai serve mcp bind <address> [<address>...] sets others)\n")
	if _, errOut, code := run("serve", "mcp", "bind", "0.0.0.0"); code != 0 {
		t.Fatalf("bind: %d %s", code, errOut)
	}
	check("0.0.0.0", true, []any{"0.0.0.0"}, "mcp: not running; bind 0.0.0.0 (set; flai serve mcp clear goes back to the default, auto)\n")
	if _, errOut, code := run("serve", "mcp", "bind", "10.0.0.5", "auto"); code != 0 {
		t.Fatalf("bind two: %d %s", code, errOut)
	}
	check("10.0.0.5", true, []any{"10.0.0.5", "auto"},
		"mcp: not running; bind 10.0.0.5 auto (set; flai serve mcp clear goes back to the default, auto)\n")
	if _, errOut, code := runIn(t, t.TempDir(), "serve", "settings"); code == 0 || !strings.Contains(errOut, "run flai new or flai import first") {
		t.Errorf("outside a project it says what to do: %d %s", code, errOut)
	}
}

// S-0759, ADR-0295 point 7: flai serve settings shows the project's image
// build command and whether flai serve makes its images by itself, as text
// and in the agent block of its JSON.
func TestServeSettingsShowImageSettings(t *testing.T) {
	t.Parallel()
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	root := tempProject(t)
	settings := func(args ...string) (string, string, int) {
		t.Helper()
		return runWithApp(t, &app{configPath: configOf(t), cwd: root, runner: mcpDocker{engine: "Ubuntu 24.04 LTS"}}, append([]string{"serve", "settings"}, args...)...)
	}
	imageOf := func() map[string]any {
		t.Helper()
		js, errOut, code := settings("--json")
		var got struct {
			Agent struct {
				Image map[string]any `json:"image"`
			} `json:"agent"`
		}
		if err := json.Unmarshal([]byte(js), &got); err != nil || code != 0 {
			t.Fatalf("--json: %d %v %s %s", code, err, js, errOut)
		}
		return got.Agent.Image
	}
	if out, errOut, code := settings(); code != 0 || !strings.Contains(out, "  image: command none, flai's own pull and build, auto on\n") {
		t.Errorf("text, nothing set: %d %q %s", code, out, errOut)
	}
	if got := imageOf(); !reflect.DeepEqual(got, map[string]any{"command": []any{}, "auto": true, "auto_set": false}) {
		t.Errorf("--json, nothing set: %v", got)
	}
	runIn(t, root, "serve", "agent", "image", "command", "--", "scripts/agent-image.sh", "--layer")
	runIn(t, root, "serve", "agent", "image", "auto", "off")
	if out, errOut, code := settings(); code != 0 || !strings.Contains(out, "  image: command scripts/agent-image.sh --layer, auto off\n") {
		t.Errorf("text: %d %q %s", code, out, errOut)
	}
	if got := imageOf(); !reflect.DeepEqual(got, map[string]any{"command": []any{"scripts/agent-image.sh", "--layer"}, "auto": false, "auto_set": true}) {
		t.Errorf("--json: %v", got)
	}
}

// S-0885, ADR-0341: settings.get, and flai serve settings from it, give the
// project's own checks and timeout on this host as checks, the shape
// settings.check writes, its manifest's beside them, the host-wide list
// while the host holds one, and which its runs take and where each came
// from; one project's own reach no other's view.
func TestServeSettingsShowTheProjectsOwnChecks(t *testing.T) {
	t.Parallel()
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	mine, theirs := tempProject(t), tempProject(t)
	if err := os.WriteFile(filepath.Join(theirs, "system-flow.yaml"), []byte("version: 1\nname: t\nkey: t\nlayout:\n  design: design\n  docs: docs\n  wip: wip\n"+
		"checks:\n  - name: own\n    command: [make, test]\nchecks_timeout_minutes: 40\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	type list struct {
		Commands       []config.NamedCommand `json:"commands"`
		TimeoutMinutes int                   `json:"timeout_minutes"`
	}
	type view struct {
		Checks          list                  `json:"checks"`
		HostWide        *list                 `json:"checks_hostwide"`
		Manifest        []config.NamedCommand `json:"manifest_checks"`
		ManifestTimeout int                   `json:"manifest_checks_timeout_minutes"`
		Applies         struct {
			Source         string                `json:"source"`
			Commands       []config.NamedCommand `json:"commands"`
			TimeoutMinutes int                   `json:"timeout_minutes"`
			TimeoutFrom    string                `json:"timeout_from"`
		} `json:"checks_applies"`
	}
	settings := func(root string, args ...string) string {
		t.Helper()
		out, errOut, code := runWithApp(t, &app{configPath: configOf(t), cwd: root, runner: mcpDocker{engine: "Ubuntu 24.04 LTS"}}, append([]string{"serve", "settings"}, args...)...)
		if code != 0 {
			t.Fatalf("flai serve settings %v in %s: %d %s", args, root, code, errOut)
		}
		return out
	}
	viewOf := func(root string) view {
		t.Helper()
		js := settings(root, "--json")
		var v view
		if err := json.Unmarshal([]byte(js), &v); err != nil {
			t.Fatalf("--json: %v\n%s", err, js)
		}
		if strings.Contains(js, `"commands":null`) {
			t.Errorf("a list is [] when empty, never null: %s", js)
		}
		return v
	}

	// nothing named anywhere: an empty list and no timeout of the project's
	// own, the default timeout applies, and no host-wide list is shown
	if v := viewOf(mine); len(v.Checks.Commands) != 0 || v.Checks.TimeoutMinutes != 0 || v.HostWide != nil ||
		v.Applies.Source != "" || v.Applies.TimeoutMinutes != 15 || v.Applies.TimeoutFrom != "default" {
		t.Errorf("nothing named: %+v", v)
	}
	if out := settings(mine); !strings.Contains(out, "checks: none named for this project\n  timeout 15 minutes (the default)\n"+
		"  this project's own on this host: none, timeout unset\n  the manifest's: none, timeout unset\n") {
		t.Errorf("text, nothing named: %s", out)
	}

	// the project's own, set from the other project's folder, reach its view alone
	for _, args := range [][]string{{"set", "--project", mine, "--name", "unit", "--", "go", "test", "./..."}, {"timeout", "--project", mine, "30"}} {
		if _, errOut, code := runIn(t, theirs, append([]string{"serve", "checks"}, args...)...); code != 0 {
			t.Fatalf("flai serve checks %v: %d %s", args, code, errOut)
		}
	}
	v := viewOf(mine)
	if len(v.Checks.Commands) != 1 || v.Checks.Commands[0].Name != "unit" || v.Checks.TimeoutMinutes != 30 ||
		v.Applies.Source != "project" || len(v.Applies.Commands) != 1 || v.Applies.TimeoutMinutes != 30 || v.Applies.TimeoutFrom != "project" {
		t.Errorf("the project's own: %+v", v)
	}
	if out := settings(mine); !strings.Contains(out, "checks: this project's own, on this host\n  unit: go test ./...\n  timeout 30 minutes (this project's own, on this host)\n"+
		"  this project's own on this host: unit, timeout 30 minutes\n") {
		t.Errorf("text, the project's own: %s", out)
	}
	v = viewOf(theirs)
	if len(v.Checks.Commands) != 0 || v.Checks.TimeoutMinutes != 0 || len(v.Manifest) != 1 || v.ManifestTimeout != 40 ||
		v.Applies.Source != "manifest" || len(v.Applies.Commands) != 1 || v.Applies.Commands[0].Name != "own" || v.Applies.TimeoutMinutes != 40 || v.Applies.TimeoutFrom != "manifest" {
		t.Errorf("another project runs its manifest's, untouched by the first's: %+v", v)
	}
	if out := settings(theirs); !strings.Contains(out, "checks: the manifest's checks:\n  own: make test\n  timeout 40 minutes (the manifest's checks_timeout_minutes)\n"+
		"  this project's own on this host: none, timeout unset\n  the manifest's: own, timeout 40 minutes\n") {
		t.Errorf("text, the manifest's: %s", out)
	}

	// a host-wide list the host still holds is shown beside each project's,
	// and is never the one that applies
	cfg, _, err := config.Load(configOf(t))
	if err != nil {
		t.Fatal(err)
	}
	cfg.Checks.Commands = []config.NamedCommand{{Name: "golden", Command: []string{"scripts/golden.sh"}}}
	if err := config.Save(configOf(t), cfg); err != nil {
		t.Fatal(err)
	}
	if v := viewOf(mine); v.HostWide == nil || len(v.HostWide.Commands) != 1 || v.HostWide.TimeoutMinutes != 0 || v.Applies.Source != "project" {
		t.Errorf("the host-wide list beside the project's own: %+v", v)
	}
	if v := viewOf(theirs); v.HostWide == nil || v.Applies.Source != "manifest" || v.Applies.Commands[0].Name != "own" || v.Applies.TimeoutFrom != "manifest" {
		t.Errorf("the host-wide list is read for no project, not one with none of its own (ADR-0341 §4): %+v", v)
	}
	if out := settings(theirs); !strings.Contains(out, "  the host-wide list, which reaches no project and refuses every checks run on this host until flai serve checks move or clear --host-wide removes it: golden, timeout unset\n") {
		t.Errorf("text, the host-wide list: %s", out)
	}
}
