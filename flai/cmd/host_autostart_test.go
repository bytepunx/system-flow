package cmd

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/autostart"
	"github.com/bytepunx/system-flow/flai/internal/config"
)

// autostarts are the autostart Managers tests gave their config files with
// useAutostart.
var autostarts sync.Map

// init answers newAutostart, for every command the tests run, with the
// Manager the test gave its config file, or one for a platform flai knows no
// service manager on, which runs nothing: no test reads or changes the
// service of the user who runs them.
func init() {
	newAutostart = func(a *app) (*autostart.Manager, error) {
		if m, ok := autostarts.Load(config.ResolvePath(a.configPath)); ok {
			return m.(*autostart.Manager), nil
		}
		return &autostart.Manager{GOOS: "plan9"}, nil
	}
}

// useAutostart has the commands t runs with cfg manage the service with a
// systemd user manager that r fakes, under a home of t's own, and answers
// that home.
func useAutostart(t *testing.T, cfg string, r *serviceRunner) string {
	t.Helper()
	home := t.TempDir()
	autostarts.Store(cfg, &autostart.Manager{Runner: r, Home: home, GOOS: "linux", WSL: true})
	t.Cleanup(func() { autostarts.Delete(cfg) })
	return home
}

// serviceRunner fakes systemctl --user, loginctl, and id for one user, op:
// the unit is enabled and active from enable --now to disable --now.
type serviceRunner struct {
	mu            sync.Mutex
	ran           []string
	on, linger    bool
	noManager     bool // no systemd user manager answers
	lingerRefused bool // loginctl enable-linger is refused
}

func (r *serviceRunner) Run(dir, name string, args ...string) (string, error) {
	return r.RunInput(dir, name, "", args...)
}

func (r *serviceRunner) RunInput(_, name, _ string, args ...string) (string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	cmd := strings.Join(append([]string{name}, args...), " ")
	r.ran = append(r.ran, cmd)
	state := func(on bool, yes, no string) (string, error) {
		if on {
			return yes, nil
		}
		return no, errors.New("exit status 1")
	}
	switch cmd {
	case "systemctl --user show-environment":
		if r.noManager {
			return "", errors.New("Failed to connect to bus: No medium found")
		}
	case "systemctl --user enable --now flai-host.service":
		r.on = true
	case "systemctl --user disable --now flai-host.service":
		r.on = false
	case "systemctl --user is-enabled flai-host.service":
		return state(r.on, "enabled", "disabled")
	case "systemctl --user is-active flai-host.service":
		return state(r.on, "active", "inactive")
	case "id -un":
		return "op\n", nil
	case "loginctl enable-linger op":
		if r.lingerRefused {
			return "", errors.New("Could not enable linger: Access denied")
		}
		r.linger = true
	case "loginctl show-user op --property=Linger":
		return "Linger=" + either(r.linger, "yes", "no"), nil
	}
	return "", nil
}

func (r *serviceRunner) LookPath(name string) (string, error) { return "/usr/bin/" + name, nil }

// changed is the commands that ran which change the user manager's state.
func (r *serviceRunner) changed() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []string
	for _, c := range r.ran {
		if strings.Contains(c, "daemon-reload") || strings.Contains(c, "--now") || strings.Contains(c, "enable-linger") {
			out = append(out, c)
		}
	}
	return out
}

func unitFile(home string) string {
	return filepath.Join(home, ".config", "systemd", "user", "flai-host.service")
}

// autostartStatus is flai host autostart status --json in dir.
func autostartStatus(t *testing.T, dir string) autostart.Status {
	t.Helper()
	js, errOut, code := runIn(t, dir, "host", "autostart", "status", "--json")
	var st autostart.Status
	if err := json.Unmarshal([]byte(js), &st); err != nil || code != 0 {
		t.Fatalf("status --json (exit %d): %v\n%s%s", code, err, js, errOut)
	}
	return st
}

// thisFlai is the flai enable writes into the unit: the test binary, its
// links resolved.
func thisFlai(t *testing.T) string {
	t.Helper()
	exe, err := executablePath()
	if err != nil {
		t.Fatal(err)
	}
	return exe
}

// I-0492: after the machine restarted nothing started flai host, so the
// board, the agents, and the MCP servers stayed down until the operator ran
// flai dashboard in a shell. Before flai host autostart enable no unit would
// start flai host at boot; after it the user unit that runs this flai's host
// with this config file is written, enabled, and started, with linger on so
// the user manager starts it at boot without a login.
func TestAutostartEnableWritesTheUnitThatStartsFlaiHostAtBoot(t *testing.T) {
	t.Parallel()
	cfg := configOf(t)
	r := &serviceRunner{}
	home := useAutostart(t, cfg, r)
	dir := t.TempDir()

	before := autostartStatus(t, dir)
	if before.Installed || before.Enabled || before.Running || !before.Supported {
		t.Fatalf("before enable: %+v", before)
	}
	if _, err := os.Stat(unitFile(home)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("a unit before enable: %v", err)
	}
	if changed := r.changed(); len(changed) != 0 {
		t.Fatalf("status changed the user manager: %v", changed)
	}

	out, errOut, code := runIn(t, dir, "host", "autostart", "enable")
	if code != 0 {
		t.Fatalf("enable exit %d:\n%s%s", code, out, errOut)
	}
	unit, err := os.ReadFile(unitFile(home))
	if err != nil {
		t.Fatalf("no unit after enable: %v", err)
	}
	exe := thisFlai(t)
	for _, want := range []string{"\nExecStart=" + exe + " host --config " + cfg + "\n", "\nRestart=on-failure\n", "\nWantedBy=default.target\n"} {
		if !strings.Contains(string(unit), want) {
			t.Errorf("unit lacks %q:\n%s", want, unit)
		}
	}
	if p := os.Getenv("PATH"); !strings.ContainsAny(p, `%"\`) && !strings.Contains(string(unit), "\nEnvironment=\"PATH="+p+"\"\n") {
		t.Errorf("unit lacks the PATH enable ran with:\n%s", unit)
	}
	wantRan := []string{"systemctl --user daemon-reload", "systemctl --user enable --now flai-host.service", "loginctl enable-linger op"}
	if got := r.changed(); !reflect.DeepEqual(got, wantRan) {
		t.Errorf("ran %v, want %v", got, wantRan)
	}
	for _, want := range []string{
		"flai host autostart is on: wrote " + unitFile(home) + " and started it\n",
		"autostart: enabled, running (systemd, " + unitFile(home) + ")\n",
		"  runs: " + exe + " host --config " + cfg + "\n",
		"  linger: on: the user manager, and the service, start at boot without a login\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("enable said no %q:\n%s", want, out)
		}
	}

	after := autostartStatus(t, dir)
	if !after.Installed || !after.Enabled || !after.Running || after.Linger == nil || !*after.Linger {
		t.Errorf("after enable: %+v", after)
	}
	if want := []string{exe, "host", "--config", cfg}; !reflect.DeepEqual(after.Command, want) {
		t.Errorf("command %q, want %q", after.Command, want)
	}
}

// ADR-0390 §3: a refused linger is reported, not a failure; the unit then
// starts at the first login.
func TestAutostartEnableReportsARefusedLinger(t *testing.T) {
	t.Parallel()
	cfg := configOf(t)
	useAutostart(t, cfg, &serviceRunner{lingerRefused: true})
	dir := t.TempDir()
	out, errOut, code := runIn(t, dir, "host", "autostart", "enable")
	if code != 0 {
		t.Fatalf("enable exit %d:\n%s%s", code, out, errOut)
	}
	for _, want := range []string{"  linger: off: the service starts at your first login, not at boot\n", "  linger refused: ", "Access denied"} {
		if !strings.Contains(out, want) {
			t.Errorf("enable said no %q:\n%s", want, out)
		}
	}
	js, _, code := runIn(t, dir, "host", "autostart", "enable", "--json")
	var st autostart.Status
	if err := json.Unmarshal([]byte(js), &st); err != nil || code != 0 || st.LingerRefused == "" || st.Linger == nil || *st.Linger {
		t.Errorf("enable --json (exit %d): %v\n%s", code, err, js)
	}
}

// ADR-0390 §3: with no systemd user manager answering, enable is refused,
// exits 1, writes nothing, and names the step that remains, on WSL its
// wsl.conf; --json prints the refused status.
func TestAutostartEnableIsRefusedWithNoUserManager(t *testing.T) {
	t.Parallel()
	cfg := configOf(t)
	r := &serviceRunner{noManager: true}
	home := useAutostart(t, cfg, r)
	dir := t.TempDir()
	out, errOut, code := runIn(t, dir, "host", "autostart", "enable")
	if code != 1 {
		t.Fatalf("enable exit %d, want 1:\n%s%s", code, out, errOut)
	}
	if !strings.Contains(out, "autostart: refused: no systemd user manager answers") || !strings.Contains(errOut, "systemd=true under [boot] in /etc/wsl.conf") {
		t.Errorf("refusal not said with its step:\n%s%s", out, errOut)
	}
	if _, err := os.Stat(unitFile(home)); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a refused enable wrote the unit: %v", err)
	}
	if changed := r.changed(); len(changed) != 0 {
		t.Errorf("a refused enable ran %v", changed)
	}
	js, _, code := runIn(t, dir, "host", "autostart", "enable", "--json")
	var st autostart.Status
	if err := json.Unmarshal([]byte(js), &st); err != nil || code != 1 || st.Supported || st.Refused == "" || !strings.Contains(st.Remains, "wsl --shutdown") {
		t.Errorf("enable --json (exit %d): %v\n%s", code, err, js)
	}
	if st := autostartStatus(t, dir); st.Supported || st.Refused == "" {
		t.Errorf("status of a refused machine: %+v", st)
	}
}

// ADR-0390 §1: disable stops the unit and removes it; it runs only systemctl
// on the unit, so a host started otherwise keeps running. With nothing
// installed it does nothing and succeeds.
func TestAutostartDisableRemovesTheUnit(t *testing.T) {
	t.Parallel()
	cfg := configOf(t)
	r := &serviceRunner{}
	home := useAutostart(t, cfg, r)
	dir := t.TempDir()
	if _, errOut, code := runIn(t, dir, "host", "autostart", "enable"); code != 0 {
		t.Fatalf("enable exit %d: %s", code, errOut)
	}
	out, errOut, code := runIn(t, dir, "host", "autostart", "disable")
	if code != 0 {
		t.Fatalf("disable exit %d:\n%s%s", code, out, errOut)
	}
	if _, err := os.Stat(unitFile(home)); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("unit left after disable: %v", err)
	}
	if !slices.Contains(r.changed(), "systemctl --user disable --now flai-host.service") {
		t.Errorf("disable did not stop the unit: %v", r.changed())
	}
	for _, want := range []string{"flai host autostart is off; a flai host started otherwise keeps running\n", "autostart: off: no systemd service at " + unitFile(home)} {
		if !strings.Contains(out, want) {
			t.Errorf("disable said no %q:\n%s", want, out)
		}
	}
	if st := autostartStatus(t, dir); st.Installed || st.Enabled || st.Running {
		t.Errorf("after disable: %+v", st)
	}
	r.ran = nil
	if _, errOut, code := runIn(t, dir, "host", "autostart", "disable"); code != 0 {
		t.Errorf("disable with nothing installed exit %d: %s", code, errOut)
	}
	if changed := r.changed(); len(changed) != 0 {
		t.Errorf("disable with nothing installed ran %v", changed)
	}
}

// ADR-0390 §5: a platform with no service manager flai knows is refused by
// enable, and reported by status, which succeeds.
func TestAutostartElsewhereIsRefused(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	if st := autostartStatus(t, dir); st.Supported || !strings.Contains(st.Refused, "plan9") || st.Remains == "" {
		t.Errorf("status on plan9: %+v", st)
	}
	out, errOut, code := runIn(t, dir, "host", "autostart", "enable")
	if code != 1 || !strings.Contains(out, "autostart: refused: ") || !strings.Contains(errOut, "flai host autostart is refused") {
		t.Errorf("enable on plan9 exit %d:\n%s%s", code, out, errOut)
	}
}
