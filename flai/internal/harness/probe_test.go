package harness

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/manifest"
)

// probeRunner fakes the programs a probe runs: where each is on PATH, and
// what each command line answers.
type probeRunner struct {
	paths map[string]string
	out   map[string]string
	errs  map[string]error
	ran   []string
}

func (f *probeRunner) Run(_, name string, args ...string) (string, error) {
	line := strings.Join(append([]string{name}, args...), " ")
	f.ran = append(f.ran, line)
	out, ok := f.out[line]
	err := f.errs[line]
	if !ok && err == nil {
		return "", fmt.Errorf("%s: not faked", line)
	}
	return out, err
}

func (f *probeRunner) RunInput(dir, name, _ string, args ...string) (string, error) {
	return f.Run(dir, name, args...)
}

func (f *probeRunner) LookPath(name string) (string, error) {
	if p, ok := f.paths[name]; ok {
		return p, nil
	}
	return "", fmt.Errorf("exec: %q: executable file not found in $PATH", name)
}

// templateHook is the template's PreToolUse guard hook, which runs flai
// from PATH.
const templateHook = `out=$(flai guard 2>&1); s=$?; [ "$s" -eq 2 ] && { echo "$out" >&2; exit 2; }; exit 0`

// scriptHook is this repository's guard hook, which runs a script of the
// project's.
const scriptHook = `out=$("$CLAUDE_PROJECT_DIR"/scripts/flai.sh guard 2>&1); s=$?; exit 0`

const claudeHelp = `Usage: claude [options] [command] [prompt]

Options:
  -d, --debug [filter]                 Enable debug mode
  --permission-mode <mode>             Permission mode to use for the session
  --allowedTools, --allowed-tools <tools...>  Tools to allow
  --model-name <model>                 Model for the session
  -h, --help                           Display help for command
`

const openCodeRunHelp = `opencode run [message..]

run opencode with a message

Options:
  -m, --model     model to use in the format of provider/model     [string]
      --auto      approve every permission ask                     [boolean]
  -h, --help      show help                                        [boolean]
`

func writeSettings(t *testing.T, root, command string) {
	t.Helper()
	settings := map[string]any{"hooks": map[string]any{
		"PreToolUse": []any{map[string]any{"matcher": "Bash", "hooks": []any{map[string]any{"type": "command", "command": command}}}},
	}}
	data, err := json.Marshal(settings)
	if err != nil {
		t.Fatal(err)
	}
	writeProbeFile(t, filepath.Join(root, ".claude", "settings.json"), string(data), 0o644)
}

func writeProbeFile(t *testing.T, path, data string, mode os.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(data), mode); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, mode); err != nil {
		t.Fatal(err)
	}
}

func probeEnv(vars map[string]string) func(string) string {
	return func(k string) string { return vars[k] }
}

// claudeProbe is a claude-code harness whose every check passes: claude and
// flai on PATH, the template's guard hook, and a provider whose key is set.
func claudeProbe(t *testing.T) (ProbeInput, *probeRunner) {
	t.Helper()
	root := t.TempDir()
	writeSettings(t, root, templateHook)
	r := &probeRunner{
		paths: map[string]string{"claude": "/bin/claude", "flai": "/bin/flai"},
		out: map[string]string{
			"/bin/claude --version": "\n2.1.0 (Claude Code)\nmore\n",
			"/bin/claude --help":    claudeHelp,
		},
	}
	return ProbeInput{
		Name:   "my claude",
		Type:   ClaudeCode,
		Host:   Host{Program: "claude", Args: []string{"--permission-mode", "acceptEdits", "--allowedTools=Bash"}, Provider: &manifest.Provider{API: manifest.APIAnthropicMessages, BaseURL: "https://litellm.example.com", KeyEnv: "LITELLM_API_KEY"}},
		Root:   root,
		Runner: r,
		Getenv: probeEnv(map[string]string{"LITELLM_API_KEY": "sk-secret-value"}),
	}, r
}

func probeCheck(t *testing.T, res ProbeResult, name string) Check {
	t.Helper()
	for _, c := range res.Checks {
		if c.Name == name {
			return c
		}
	}
	t.Fatalf("no check %s in %+v", name, res.Checks)
	return Check{}
}

// wantCheck fails unless the check named name is in state and its detail
// and fix hold each of says.
func wantCheck(t *testing.T, res ProbeResult, name, state string, says ...string) {
	t.Helper()
	c := probeCheck(t, res, name)
	if c.State != state {
		t.Fatalf("check %s is %s, want %s: %+v", name, c.State, state, c)
	}
	if c.Detail == "" {
		t.Errorf("check %s has no detail", name)
	}
	if (c.Fix != "") != (state == CheckFailed) {
		t.Errorf("check %s, %s, has fix %q: a fix comes with a failure alone", name, state, c.Fix)
	}
	for _, s := range says {
		if !strings.Contains(c.Detail+"\n"+c.Fix, s) {
			t.Errorf("check %s says %q / %q, want it to hold %q", name, c.Detail, c.Fix, s)
		}
	}
}

// wantNoModelCall fails when the probe ran anything but a version, a help,
// or an image's inspection.
func wantNoModelCall(t *testing.T, r *probeRunner) {
	t.Helper()
	for _, line := range r.ran {
		if !strings.HasSuffix(line, " --version") && !strings.HasSuffix(line, " --help") && !strings.Contains(line, " image inspect ") {
			t.Errorf("the probe ran %q", line)
		}
	}
}

func TestProbeHarnessClaudeCodePasses(t *testing.T) {
	in, r := claudeProbe(t)
	res := ProbeHarness(in)
	names := make([]string, 0, len(res.Checks))
	for _, c := range res.Checks {
		names = append(names, c.Name)
	}
	if want := []string{CheckProgram, CheckVersion, CheckArgs, CheckGuard, CheckImage, CheckProviderKey, CheckBaseURL}; !slices.Equal(names, want) {
		t.Fatalf("checks %v, want %v", names, want)
	}
	if !res.Passed || res.Harness != "my claude" || res.Type != ClaudeCode {
		t.Fatalf("result %+v, want my claude, claude-code, passed", res)
	}
	wantCheck(t, res, CheckProgram, CheckPassed, "/bin/claude")
	wantCheck(t, res, CheckVersion, CheckPassed, "2.1.0 (Claude Code)")
	wantCheck(t, res, CheckArgs, CheckPassed, "--permission-mode", "--allowedTools")
	wantCheck(t, res, CheckGuard, CheckPassed, "flai guard", "/bin/flai")
	wantCheck(t, res, CheckImage, CheckSkipped, "container")
	wantCheck(t, res, CheckProviderKey, CheckPassed, "LITELLM_API_KEY is set")
	wantCheck(t, res, CheckBaseURL, CheckPassed, "https://litellm.example.com")
	data, err := json.Marshal(res)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "sk-secret-value") {
		t.Errorf("the result carries the key's value: %s", data)
	}
	for _, field := range []string{`"harness"`, `"type"`, `"passed"`, `"checks"`, `"name"`, `"state"`, `"detail"`} {
		if !strings.Contains(string(data), field) {
			t.Errorf("the result's JSON has no %s: %s", field, data)
		}
	}
	if strings.Contains(string(data), `"fix"`) {
		t.Errorf("a passed result's JSON carries a fix: %s", data)
	}
	wantNoModelCall(t, r)
}

func TestProbeHarnessClaudeCodeProgramNotFound(t *testing.T) {
	in, r := claudeProbe(t)
	delete(r.paths, "claude")
	res := ProbeHarness(in)
	if res.Passed {
		t.Fatal("a probe with a failed check passed")
	}
	wantCheck(t, res, CheckProgram, CheckFailed, "claude is not found", `flai serve agent harness "my claude" --program <path>`)
	wantCheck(t, res, CheckVersion, CheckSkipped, "not found")
	wantCheck(t, res, CheckArgs, CheckSkipped, "not found")
	if len(r.ran) != 0 {
		t.Errorf("the probe ran %v with no program found", r.ran)
	}
}

func TestProbeHarnessDefaultProgram(t *testing.T) {
	in, _ := claudeProbe(t)
	in.Host.Program = ""
	wantCheck(t, ProbeHarness(in), CheckProgram, CheckPassed, "claude is /bin/claude")
}

func TestProbeHarnessVersionFails(t *testing.T) {
	in, r := claudeProbe(t)
	delete(r.out, "/bin/claude --version")
	r.errs = map[string]error{"/bin/claude --version": errors.New("/bin/claude --version: exit status 127")}
	r.out["/bin/claude --version"] = "error while loading shared libraries: libfoo.so"
	res := ProbeHarness(in)
	wantCheck(t, res, CheckVersion, CheckFailed, "libfoo.so", "--program <path>")
	if res.Passed {
		t.Error("a probe whose version failed passed")
	}
}

func TestProbeHarnessClaudeCodeArgs(t *testing.T) {
	cases := []struct {
		name  string
		args  []string
		help  string
		state string
		says  []string
	}{
		{"unknown flag", []string{"--permission-mode", "acceptEdits", "--bogus=1"}, claudeHelp, CheckFailed,
			[]string{"--bogus", `flai serve agent harness "my claude" -- <args...>`, "--reset"}},
		{"a flag only a longer one holds", []string{"--model", "opus"}, claudeHelp, CheckFailed, []string{"lists no flag --model"}},
		{"a short flag", []string{"-d"}, claudeHelp, CheckPassed, []string{"-d"}},
		{"no arguments", []string{}, claudeHelp, CheckPassed, []string{"no flags"}},
		{"values alone", []string{"acceptEdits"}, claudeHelp, CheckPassed, []string{"no flags"}},
		{"help lists no flags", []string{"--permission-mode", "plan"}, "", CheckSkipped, []string{"lists no flags"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			in, r := claudeProbe(t)
			in.Host.Args = c.args
			r.out["/bin/claude --help"] = c.help
			wantCheck(t, ProbeHarness(in), CheckArgs, c.state, c.says...)
		})
	}
}

func TestProbeHarnessClaudeCodeGuard(t *testing.T) {
	cases := []struct {
		name  string
		setup func(t *testing.T, in *ProbeInput, r *probeRunner)
		state string
		says  []string
	}{
		{"guard none", func(_ *testing.T, in *ProbeInput, _ *probeRunner) { in.Guard = "none" }, CheckSkipped, []string{"ADR-0131"}},
		{"no settings", func(t *testing.T, in *ProbeInput, _ *probeRunner) {
			if err := os.Remove(filepath.Join(in.Root, ".claude", "settings.json")); err != nil {
				t.Fatal(err)
			}
		}, CheckFailed, []string{"cannot read", "flai upgrade"}},
		{"not JSON", func(t *testing.T, in *ProbeInput, _ *probeRunner) {
			writeProbeFile(t, filepath.Join(in.Root, ".claude", "settings.json"), "{", 0o644)
		}, CheckFailed, []string{"not valid JSON", "flai upgrade"}},
		{"no guard hook", func(t *testing.T, in *ProbeInput, _ *probeRunner) {
			writeSettings(t, in.Root, "echo hello")
		}, CheckFailed, []string{"no hook", "flai upgrade"}},
		{"flai not on PATH", func(_ *testing.T, _ *ProbeInput, r *probeRunner) { delete(r.paths, "flai") }, CheckFailed,
			[]string{"flai is not found on PATH", "install flai"}},
		{"executable script", func(t *testing.T, in *ProbeInput, _ *probeRunner) {
			writeSettings(t, in.Root, scriptHook)
			writeProbeFile(t, filepath.Join(in.Root, "scripts", "flai.sh"), "#!/bin/sh\n", 0o755)
		}, CheckPassed, []string{"scripts/flai.sh guard"}},
		{"script not executable", func(t *testing.T, in *ProbeInput, _ *probeRunner) {
			writeSettings(t, in.Root, scriptHook)
			writeProbeFile(t, filepath.Join(in.Root, "scripts", "flai.sh"), "#!/bin/sh\n", 0o644)
		}, CheckFailed, []string{"not an executable file", "chmod +x"}},
		{"script missing", func(t *testing.T, in *ProbeInput, _ *probeRunner) {
			writeSettings(t, in.Root, scriptHook)
		}, CheckFailed, []string{"does not exist", "flai upgrade"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			in, r := claudeProbe(t)
			c.setup(t, &in, r)
			res := ProbeHarness(in)
			wantCheck(t, res, CheckGuard, c.state, c.says...)
			if res.Passed != (c.state != CheckFailed) {
				t.Errorf("passed %v with the guard %s", res.Passed, c.state)
			}
		})
	}
}

func TestGuardPrograms(t *testing.T) {
	cases := []struct {
		command string
		want    []string
	}{
		{templateHook, []string{"flai"}},
		{scriptHook, []string{`"$CLAUDE_PROJECT_DIR"/scripts/flai.sh`}},
		{`[ -n "$FLAI_STORY" ] || exit 0; flai guard >/dev/null 2>&1; exit 0`, []string{"flai"}},
		{`flai guard --harness opencode`, []string{"flai"}},
		{`sentry guard`, nil},
		{`flai guardian`, nil},
	}
	for _, c := range cases {
		if got := guardPrograms(c.command); !slices.Equal(got, c.want) {
			t.Errorf("guardPrograms(%q) = %q, want %q", c.command, got, c.want)
		}
	}
}

func TestProbeHarnessProvider(t *testing.T) {
	cases := []struct {
		name     string
		provider *manifest.Provider
		check    string
		state    string
		says     []string
		notSays  string
	}{
		{"no provider key", nil, CheckProviderKey, CheckSkipped, []string{"no provider"}, ""},
		{"no provider url", nil, CheckBaseURL, CheckSkipped, []string{"no provider"}, ""},
		{"key unset", &manifest.Provider{BaseURL: "http://127.0.0.1:4000", KeyEnv: "OTHER_KEY"}, CheckProviderKey, CheckFailed,
			[]string{"OTHER_KEY is not set", `flai serve agent harness "my claude" --key-env <variable>`}, ""},
		{"no key variable", &manifest.Provider{BaseURL: "http://127.0.0.1:4000"}, CheckProviderKey, CheckFailed, []string{"--key-env"}, ""},
		{"key pasted in", &manifest.Provider{BaseURL: "http://127.0.0.1:4000", KeyEnv: "sk-pasted key"}, CheckProviderKey, CheckFailed,
			[]string{"not the name of an environment variable", "--key-env"}, "sk-pasted"},
		{"http url", &manifest.Provider{BaseURL: "http://127.0.0.1:4000", KeyEnv: "LITELLM_API_KEY"}, CheckBaseURL, CheckPassed, []string{"absolute http URL"}, ""},
		{"no url", &manifest.Provider{KeyEnv: "LITELLM_API_KEY"}, CheckBaseURL, CheckFailed, []string{"no base_url", `"my claude" --base-url <url>`}, ""},
		{"relative url", &manifest.Provider{BaseURL: "litellm.example.com", KeyEnv: "LITELLM_API_KEY"}, CheckBaseURL, CheckFailed,
			[]string{"not an absolute http or https URL", "--base-url"}, ""},
		{"other scheme", &manifest.Provider{BaseURL: "ftp://litellm.example.com", KeyEnv: "LITELLM_API_KEY"}, CheckBaseURL, CheckFailed, []string{"--base-url"}, ""},
		{"user info", &manifest.Provider{BaseURL: "https://me:hunter2@litellm.example.com", KeyEnv: "LITELLM_API_KEY"}, CheckBaseURL, CheckFailed,
			[]string{"user or password", "--base-url"}, "hunter2"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			in, _ := claudeProbe(t)
			in.Host.Provider = c.provider
			res := ProbeHarness(in)
			wantCheck(t, res, c.check, c.state, c.says...)
			if c.state == CheckFailed && res.Passed {
				t.Error("a probe with a failed check passed")
			}
			data, err := json.Marshal(res)
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(string(data), "sk-secret-value") || c.notSays != "" && strings.Contains(string(data), c.notSays) {
				t.Errorf("the result repeats a secret: %s", data)
			}
		})
	}
}

func TestProbeHarnessCommand(t *testing.T) {
	r := &probeRunner{paths: map[string]string{"my-agent": "/opt/my-agent"}}
	in := ProbeInput{Name: "mine", Type: Command, Command: []string{"my-agent", "--yes"}, Root: t.TempDir(), Runner: r, Getenv: probeEnv(nil)}
	res := ProbeHarness(in)
	if !res.Passed {
		t.Fatalf("a command harness whose program is found failed: %+v", res)
	}
	wantCheck(t, res, CheckProgram, CheckPassed, "/opt/my-agent")
	wantCheck(t, res, CheckVersion, CheckSkipped, "command's program")
	wantCheck(t, res, CheckArgs, CheckSkipped, "command's program")
	wantCheck(t, res, CheckGuard, CheckSkipped, "cannot run flai guard")
	wantCheck(t, res, CheckImage, CheckSkipped, "container")
	wantCheck(t, res, CheckProviderKey, CheckSkipped, "no provider")
	if len(r.ran) != 0 {
		t.Errorf("the probe ran %v for a command harness", r.ran)
	}

	delete(r.paths, "my-agent")
	wantCheck(t, ProbeHarness(in), CheckProgram, CheckFailed, "my-agent is not found", "flai serve agent set -- <program> [args...]")

	in.Command = nil
	res = ProbeHarness(in)
	wantCheck(t, res, CheckProgram, CheckFailed, "none is set", "flai serve agent set -- <program> [args...]", HarnessesPage)
	if res.Passed {
		t.Error("a command harness with no command passed")
	}
}

func containerProbe(t *testing.T) (ProbeInput, *probeRunner) {
	t.Helper()
	r := &probeRunner{
		paths: map[string]string{"docker": "/usr/bin/docker"},
		out: map[string]string{
			"/usr/bin/docker --version": "Docker version 28.0.1, build abc",
			"/usr/bin/docker image inspect --format {{.Id}} flai-agent-claude-code:local": "sha256:0123",
		},
	}
	return ProbeInput{Name: "box", Type: Container, Host: Host{Program: "docker", Login: "/home/me/.claude"}, Root: t.TempDir(), Runner: r, Getenv: probeEnv(nil)}, r
}

func TestProbeHarnessContainer(t *testing.T) {
	in, r := containerProbe(t)
	res := ProbeHarness(in)
	if !res.Passed {
		t.Fatalf("a container harness whose image is here failed: %+v", res)
	}
	wantCheck(t, res, CheckProgram, CheckPassed, "/usr/bin/docker")
	wantCheck(t, res, CheckVersion, CheckPassed, "Docker version 28.0.1")
	wantCheck(t, res, CheckArgs, CheckSkipped, "cannot say")
	wantCheck(t, res, CheckGuard, CheckSkipped, "ADR-0235")
	wantCheck(t, res, CheckImage, CheckPassed, "flai-agent-claude-code:local")
	wantNoModelCall(t, r)
}

func TestProbeHarnessContainerImageMissing(t *testing.T) {
	in, r := containerProbe(t)
	delete(r.out, "/usr/bin/docker image inspect --format {{.Id}} flai-agent-claude-code:local")
	res := ProbeHarness(in)
	wantCheck(t, res, CheckImage, CheckFailed, "flai-agent-claude-code:local is not on this host", "flai image ensure", `flai serve agent harness "box" --image claude-code=<image>`)
	if res.Passed {
		t.Error("a container harness with no image passed")
	}

	in.Host.Images = map[string]string{ClaudeCode: "registry.example.com/agent:1"}
	res = ProbeHarness(in)
	wantCheck(t, res, CheckImage, CheckFailed, "registry.example.com/agent:1 is not on this host", "pull or build registry.example.com/agent:1", "--image claude-code=<image>")
	if strings.Contains(probeCheck(t, res, CheckImage).Fix, "flai image ensure") {
		t.Error("the fix for the operator's own image names flai image ensure")
	}

	delete(r.paths, "docker")
	wantCheck(t, ProbeHarness(in), CheckImage, CheckSkipped, "not found")
}

func openCodeProbe(t *testing.T) (ProbeInput, *probeRunner) {
	t.Helper()
	root := t.TempDir()
	writeProbeFile(t, filepath.Join(root, OpenCodeGuardPlugin), "export {}\n", 0o644)
	r := &probeRunner{
		paths: map[string]string{"opencode": "/bin/opencode", "flai": "/bin/flai"},
		out: map[string]string{
			"/bin/opencode --version":  "1.19.5",
			"/bin/opencode run --help": openCodeRunHelp,
		},
	}
	return ProbeInput{Name: "oc", Type: OpenCode, Host: Host{Program: "opencode", Args: []string{"--auto"}}, Root: root, Runner: r, Getenv: probeEnv(nil)}, r
}

func TestProbeHarnessOpenCode(t *testing.T) {
	in, r := openCodeProbe(t)
	res := ProbeHarness(in)
	if !res.Passed {
		t.Fatalf("an opencode harness whose checks hold failed: %+v", res)
	}
	wantCheck(t, res, CheckVersion, CheckPassed, "1.19.5")
	wantCheck(t, res, CheckArgs, CheckPassed, "opencode run --help", "--auto")
	wantCheck(t, res, CheckGuard, CheckPassed, OpenCodeGuardPlugin, "/bin/flai")
	wantCheck(t, res, CheckImage, CheckSkipped, "container")
	wantNoModelCall(t, r)

	in.Host.Args = []string{"--yolo"}
	wantCheck(t, ProbeHarness(in), CheckArgs, CheckFailed, "opencode run --help lists no flag --yolo", `"oc" -- <args...>`)
}

func TestProbeHarnessOpenCodeGuard(t *testing.T) {
	in, r := openCodeProbe(t)
	delete(r.paths, "flai")
	wantCheck(t, ProbeHarness(in), CheckGuard, CheckFailed, "flai is not found on PATH", "install flai")

	in, _ = openCodeProbe(t)
	if err := os.Remove(filepath.Join(in.Root, OpenCodeGuardPlugin)); err != nil {
		t.Fatal(err)
	}
	res := ProbeHarness(in)
	wantCheck(t, res, CheckGuard, CheckFailed, OpenCodeGuardPlugin+" is not in the project", "flai upgrade")
	if res.Passed {
		t.Error("an opencode harness with no guard plugin passed")
	}

	in.Guard = "none"
	wantCheck(t, ProbeHarness(in), CheckGuard, CheckSkipped, "unguarded")
}

func TestProbeHarnessUnknownType(t *testing.T) {
	res := ProbeHarness(ProbeInput{Name: "odd", Type: "vim", Runner: &probeRunner{}})
	if res.Passed || len(res.Checks) != 1 {
		t.Fatalf("result %+v, want one failed check", res)
	}
	wantCheck(t, res, CheckType, CheckFailed, `"vim"`, ClaudeCode, `flai serve agent harness "odd" --remove`)
}

func TestQuoteName(t *testing.T) {
	cases := map[string]string{
		"plain":       `"plain"`,
		"with spaces": `"with spaces"`,
		`a"b$c`:       `"a\"b\$c"`,
	}
	for in, want := range cases {
		if got := quoteName(in); got != want {
			t.Errorf("quoteName(%q) = %s, want %s", in, got, want)
		}
	}
}
