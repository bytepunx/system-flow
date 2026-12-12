package cmd

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/harness"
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
