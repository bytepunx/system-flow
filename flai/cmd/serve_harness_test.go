package cmd

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/config"
	"github.com/bytepunx/system-flow/flai/internal/harness"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
)

// probeRunner answers a harness's probe as the host would: LookPath finds
// each program but those in missing, --version answers a version, and
// --help lists the flags claude takes. It runs nothing.
type probeRunner struct {
	missing []string
}

func (r probeRunner) LookPath(name string) (string, error) {
	if slices.Contains(r.missing, name) {
		return "", errors.New("executable file not found in $PATH")
	}
	if filepath.IsAbs(name) {
		return name, nil
	}
	return "/usr/bin/" + name, nil
}

func (r probeRunner) Run(_, _ string, args ...string) (string, error) {
	switch {
	case slices.Equal(args, []string{"--version"}):
		return "2.1.0 (Claude Code)\n", nil
	case slices.Equal(args, []string{"--help"}):
		return "Usage: claude [options]\n  --permission-mode <mode>\n  --allowedTools <tools...>\n  --add-dir <dirs...>\n", nil
	}
	return "", errors.New("probeRunner: not asked for")
}

func (r probeRunner) RunInput(dir, name, _ string, args ...string) (string, error) {
	return r.Run(dir, name, args...)
}

// hookedProject is a project whose .claude/settings.json runs flai guard
// as a hook, as the template's does.
func hookedProject(t *testing.T) string {
	t.Helper()
	root := tempProject(t)
	settings := `{"hooks":{"PreToolUse":[{"matcher":"*","hooks":[{"type":"command","command":"flai guard"}]}]}}`
	if err := os.MkdirAll(filepath.Join(root, ".claude"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".claude", "settings.json"), []byte(settings), 0o644); err != nil {
		t.Fatal(err)
	}
	return root
}

// S-0946: flai serve agent harness test checks a listed harness's settings,
// a name with spaces among them, without starting an agent: every check
// printed, exit 0 when none failed.
func TestServeAgentHarnessTestPasses(t *testing.T) {
	t.Parallel()
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	root := hookedProject(t)
	fast := "Claude Code (fast)"
	if _, errOut, code := runIn(t, root, "serve", "agent", "harness", fast, "--add", "--type", "claude-code", "--program", "/opt/fast/claude", "--", "--permission-mode", "acceptEdits"); code != 0 {
		t.Fatalf("add: %s", errOut)
	}
	out, errOut, code := runWithApp(t, &app{configPath: configOf(t), cwd: root, runner: probeRunner{}}, "serve", "agent", "harness", "test", fast)
	if code != 0 {
		t.Fatalf("a harness whose checks pass: %d %s %s", code, out, errOut)
	}
	for _, want := range []string{
		"harness '" + fast + "', type claude-code\n",
		"  passed  program      /opt/fast/claude is /opt/fast/claude\n",
		"  passed  version      /opt/fast/claude --version answers 2.1.0 (Claude Code)\n",
		"  passed  args         /opt/fast/claude --help lists each flag the harness passes: --permission-mode\n",
		"  passed  guard        the hooks in .claude/settings.json run flai guard (/usr/bin/flai)\n",
		"  skipped image        only a container harness runs an image\n",
		"  skipped provider_key the harness carries no provider",
		"4 passed, 0 failed, 3 skipped\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("the output lacks %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "fix:") {
		t.Errorf("a passed check prints no fix:\n%s", out)
	}
}

// S-0946: a check that fails exits 1, its fix printed on the line after it;
// with --json the result is printed on stdout all the same, passed false.
func TestServeAgentHarnessTestFails(t *testing.T) {
	t.Parallel()
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	root := hookedProject(t)
	noClaude := &app{configPath: configOf(t), cwd: root, runner: probeRunner{missing: []string{"claude"}}}
	out, errOut, code := runWithApp(t, noClaude, "serve", "agent", "harness", "test", "Claude Code (Default)")
	if code != 1 {
		t.Fatalf("a failed check exits 1: %d %s %s", code, out, errOut)
	}
	for _, want := range []string{
		"  failed  program      claude is not found on PATH",
		"\n          fix: install it, or point the harness at it with flai serve agent harness \"Claude Code (Default)\" --program <path>\n",
		"  skipped version      the program was not found\n",
		"1 failed",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("the output lacks %q:\n%s", want, out)
		}
	}
	noClaude = &app{configPath: configOf(t), cwd: root, runner: probeRunner{missing: []string{"claude"}}}
	out, errOut, code = runWithApp(t, noClaude, "serve", "agent", "harness", "test", "Claude Code (Default)", "--json")
	if code != 1 {
		t.Fatalf("a failed check exits 1 with --json too: %d %s", code, errOut)
	}
	var res harness.ProbeResult
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("--json prints the result on stdout: %v\n%s", err, out)
	}
	if res.Harness != "Claude Code (Default)" || res.Type != "claude-code" || res.Passed || len(res.Checks) != 7 {
		t.Fatalf("the result: %+v", res)
	}
	if c := res.Checks[0]; c.Name != harness.CheckProgram || c.State != harness.CheckFailed || !strings.Contains(c.Fix, "--program <path>") {
		t.Errorf("the program check: %+v", c)
	}
}

// S-0946: a name the project does not list is refused, naming those it
// does, and no name at all is refused saying how to name one; neither prints
// on stdout.
func TestServeAgentHarnessTestRefuses(t *testing.T) {
	t.Parallel()
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	root := hookedProject(t)
	if _, errOut, code := runIn(t, root, "serve", "agent", "harness", "Sandbox", "--add", "--type", "container"); code != 0 {
		t.Fatalf("add: %s", errOut)
	}
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"Cursor"}, "to test; it lists 'Claude Code (Default)', Sandbox: test one of those"},
		{nil, "name one harness to test"},
		{[]string{"Sandbox", "Cursor"}, "name one harness to test"},
	} {
		a := &app{configPath: configOf(t), cwd: root, runner: probeRunner{}}
		out, errOut, code := runWithApp(t, a, append([]string{"serve", "agent", "harness", "test"}, tc.args...)...)
		if code != 1 || out != "" || !strings.Contains(errOut, tc.want) {
			t.Errorf("%q: %d %q %s", tc.args, code, out, errOut)
		}
	}
}

// S-0946: the test subcommand leaves flai serve agent harness <name> to the
// harness command: a setting on a named harness is still set and shown.
func TestServeAgentHarnessTestLeavesTheParent(t *testing.T) {
	t.Parallel()
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	root := tempProject(t)
	out, errOut, code := runIn(t, root, "serve", "agent", "harness", "Claude Code (Default)", "--program", "/opt/claude")
	if code != 0 || !strings.Contains(out, "/opt/claude") {
		t.Fatalf("a setting on a named harness: %d %s %s", code, out, errOut)
	}
	if out, errOut, code := runIn(t, root, "serve", "agent", "harness"); code != 0 || !strings.Contains(out, "Claude Code (Default)") {
		t.Errorf("no name shows the harnesses: %d %s %s", code, out, errOut)
	}
}

// usedProject is a project whose agents name the harnesses Fast and Careful
// (ADR-0372): the default agent Fast, its explore role Careful, the planner
// Careful and turned off, and the reviewer, a role its role file defines,
// Careful; the rest name none and run on Fast under the default agent. The
// host lists Fast, Careful, and Spare for it.
func usedProject(t *testing.T) string {
	t.Helper()
	root := rolesProject(t, map[string]string{"reviewer.md": "---\ntitle: Reviewer\nupdated: 2026-12-12\nstatus: active\nname: reviewer\nrole: review\naction: review\nitem: none\n---\n\nReviews what is in review.\n"})
	agents := "agent:\n  harness: Fast\n  roles:\n    explore:\n      harness: Careful\nplanning:\n  agent:\n    harness: Careful\n    enabled: false\nroles:\n  reviewer:\n    agent:\n      harness: Careful\n"
	f, err := os.OpenFile(filepath.Join(root, manifest.File), os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteString(agents); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"Fast", "Careful", "Spare"} {
		if _, errOut, code := runIn(t, root, "serve", "agent", "harness", name, "--add", "--type", "claude-code"); code != 0 {
			t.Fatalf("add %s: %s", name, errOut)
		}
	}
	return root
}

// S-0944, ADR-0372 § 5: settings.get's agent gives each harness used_by, the
// agents whose harness resolves to it, a disabled one among them and an
// empty list for none, and the project's agents with their count.
func TestHarnessUseGivesEachHarnessItsAgents(t *testing.T) {
	t.Parallel()
	root := usedProject(t)
	cfg, _, err := (&app{configPath: configOf(t)}).loadConfig()
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(harnessUse(cfg.Agent, root))
	if err != nil {
		t.Fatal(err)
	}
	var got struct {
		Named []struct {
			Name   string   `json:"name"`
			UsedBy []string `json:"used_by"`
		} `json:"named_harnesses"`
		Agents      []config.AgentUse `json:"agents"`
		AgentsCount int               `json:"agents_count"`
		Error       string            `json:"agents_error"`
	}
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	users := map[string][]string{}
	for _, h := range got.Named {
		if h.UsedBy == nil {
			t.Errorf("%s: used_by is null, want a list:\n%s", h.Name, raw)
		}
		users[h.Name] = h.UsedBy
	}
	want := map[string][]string{
		config.DefaultHarness: {},
		"Careful":             {"agent.roles.explore", "planning.agent", "roles.reviewer.agent"},
		"Fast":                {"agent", "agent.roles.verify", "analysis.agent", "assistant.agent", "digest.agent", "orchestration.agent", "roles.delegate.agent", "roles.merger.agent"},
		"Spare":               {},
	}
	if !reflect.DeepEqual(users, want) {
		t.Errorf("used_by: %v, want %v", users, want)
	}
	if got.AgentsCount != 11 || len(got.Agents) != 11 || got.Error != "" {
		t.Fatalf("the project's agents and their count: %d %+v %s", got.AgentsCount, got.Agents, got.Error)
	}
	if p := got.Agents[3]; p != (config.AgentUse{Key: "planning.agent", Harness: "Careful", Resolved: "Careful", Enabled: false}) {
		t.Errorf("the planner, turned off, still on its harness: %+v", p)
	}
}

// S-0944, ADR-0372 § 5: flai serve agent harness --remove, and the host
// API's settings.harness with remove, which runs it, refuse a harness any
// agent uses, a disabled one too, listing them and writing nothing; a
// harness no agent uses is still removed.
func TestServeAgentHarnessRemoveRefusesAHarnessInUse(t *testing.T) {
	root := usedProject(t)
	_, errOut, code := runIn(t, root, "serve", "agent", "harness", "Careful", "--remove")
	if code == 0 || !strings.Contains(errOut, `is used by agent.roles.explore, planning.agent, roles.reviewer.agent, so it is not removed: point each at another harness first`) {
		t.Errorf("--remove of a harness in use: %d %s", code, errOut)
	}
	if _, ok := ownHarnesses(t, root)["Careful"]; !ok {
		t.Errorf("a refused --remove wrote the configuration")
	}
	if _, errOut, code := runIn(t, root, "serve", "enable", "settings", "--all-projects"); code != 0 {
		t.Fatalf("enable settings: %s", errOut)
	}
	inProcess(t)
	out, errOut, code := runIn(t, root, "hostapi", "settings.harness", `{"name":"Fast","remove":true,"request_id":"3f0c1a52-7d3b-4f0e-9a51-0c2d4e6f8a44"}`)
	if code == 0 || !strings.Contains(out+errOut, "is used by agent, agent.roles.verify, analysis.agent, assistant.agent, digest.agent, orchestration.agent, roles.delegate.agent, roles.merger.agent, so it is not removed") {
		t.Errorf("settings.harness remove of a harness in use: %d %s %s", code, out, errOut)
	}
	if _, ok := ownHarnesses(t, root)["Fast"]; !ok {
		t.Errorf("a refused settings.harness remove wrote the configuration")
	}
	if out, errOut, code := runIn(t, root, "hostapi", "settings.harness", `{"name":"Spare","remove":true,"request_id":"3f0c1a52-7d3b-4f0e-9a51-0c2d4e6f8a45"}`); code != 0 {
		t.Errorf("settings.harness remove of a harness no agent uses: %d %s %s", code, out, errOut)
	}
	if _, ok := ownHarnesses(t, root)["Spare"]; ok {
		t.Errorf("a harness no agent uses is removed")
	}
}
