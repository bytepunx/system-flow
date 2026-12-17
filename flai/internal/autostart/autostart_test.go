package autostart

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// fakeRunner records each command it is given as one line, and answers it
// from answers, or with nothing and no error.
type fakeRunner struct {
	ran     []string
	answers map[string]fakeAnswer
}

type fakeAnswer struct {
	out string
	err error
}

func (f *fakeRunner) Run(dir, name string, args ...string) (string, error) {
	return f.RunInput(dir, name, "", args...)
}

func (f *fakeRunner) RunInput(_, name, _ string, args ...string) (string, error) {
	cmd := strings.Join(append([]string{name}, args...), " ")
	f.ran = append(f.ran, cmd)
	a := f.answers[cmd]
	return a.out, a.err
}

func (f *fakeRunner) LookPath(name string) (string, error) {
	return "/usr/bin/" + name, nil
}

// take is what ran since the last take.
func (f *fakeRunner) take() []string {
	ran := f.ran
	f.ran = nil
	return ran
}

// changing is the commands of ran that change the service manager's state.
func changing(ran []string) []string {
	var out []string
	for _, c := range ran {
		for _, verb := range []string{"daemon-reload", "enable --now", "disable --now", "enable-linger", "bootstrap", "bootout"} {
			if strings.Contains(c, verb) {
				out = append(out, c)
				break
			}
		}
	}
	return out
}

const (
	exe    = "/opt/flai/bin/flai"
	config = "/home/op/.flai/config.json"
	path   = "/home/op/.local/bin:/usr/local/bin:/usr/bin"
)

func linux(t *testing.T) (*Manager, *fakeRunner) {
	t.Helper()
	r := &fakeRunner{answers: map[string]fakeAnswer{"id -un": {out: "op\n"}}}
	return &Manager{Runner: r, Home: t.TempDir(), GOOS: "linux"}, r
}

func darwin(t *testing.T) (*Manager, *fakeRunner) {
	t.Helper()
	r := &fakeRunner{answers: map[string]fakeAnswer{
		"id -u": {out: "501\n"},
		"launchctl print gui/501/dev.system-flow.flai-host": {err: errors.New("could not find service")},
	}}
	return &Manager{Runner: r, Home: t.TempDir(), GOOS: "darwin"}, r
}

func read(t *testing.T, file string) string {
	t.Helper()
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// I-0492: nothing started flai host when the machine started. Enabling
// writes a user unit that runs this flai's host with this config and PATH,
// and enables and starts it with linger, so the user manager starts it at boot.
func TestEnableInstallsAUnitThatStartsFlaiHostAtBoot(t *testing.T) {
	m, r := linux(t)
	st, err := m.Enable(exe, config, path)
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(m.Home, ".config", "systemd", "user", "flai-host.service")
	unit := read(t, file)
	for _, want := range []string{
		"\nExecStart=" + exe + " host --config " + config + "\n",
		"\nEnvironment=\"PATH=" + path + "\"\n",
		"\nRestart=on-failure\n",
		"\nRestartSec=5\n",
		"[Install]\nWantedBy=default.target\n",
	} {
		if !strings.Contains(unit, want) {
			t.Errorf("unit lacks %q:\n%s", want, unit)
		}
	}
	want := []string{
		"systemctl --user show-environment",
		"systemctl --user daemon-reload",
		"systemctl --user enable --now flai-host.service",
		"id -un",
		"loginctl enable-linger op",
		"systemctl --user show-environment",
		"systemctl --user is-enabled flai-host.service",
		"systemctl --user is-active flai-host.service",
		"id -un",
		"loginctl show-user op --property=Linger",
	}
	if got := r.take(); !reflect.DeepEqual(got, want) {
		t.Errorf("enable ran\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if !st.Supported || !st.Installed || st.File != file || st.LingerRefused != "" {
		t.Errorf("status = %+v", st)
	}
	if want := []string{exe, "host", "--config", config}; !reflect.DeepEqual(st.Command, want) {
		t.Errorf("command = %q, want %q", st.Command, want)
	}
}

func TestEnableHonoursXDGConfigHomeAndQuotesPaths(t *testing.T) {
	m, _ := linux(t)
	m.ConfigHome = filepath.Join(m.Home, "xdg")
	odd := `/opt/my flai/100%/$HOME/"q"\b/flai`
	st, err := m.Enable(odd, config, "/a b:/c%d")
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(m.ConfigHome, "systemd", "user", "flai-host.service")
	unit := read(t, file)
	for _, want := range []string{
		`ExecStart="/opt/my flai/100%%/$$HOME/\"q\"\\b/flai" host --config ` + config + "\n",
		`Environment="PATH=/a b:/c%%d"` + "\n",
	} {
		if !strings.Contains(unit, want) {
			t.Errorf("unit lacks %q:\n%s", want, unit)
		}
	}
	if st.File != file || len(st.Command) == 0 || st.Command[0] != odd {
		t.Errorf("status = %+v, want file %s and command from %q", st, file, odd)
	}
}

func TestEnableAndDisableTwiceAreIdempotent(t *testing.T) {
	m, r := linux(t)
	if _, err := m.Enable(exe, config, path); err != nil {
		t.Fatal(err)
	}
	first := changing(r.take())
	unit := read(t, filepath.Join(m.Home, ".config", "systemd", "user", "flai-host.service"))
	st, err := m.Enable(exe, config, path)
	if err != nil {
		t.Fatalf("enable again: %v", err)
	}
	if again := changing(r.take()); !reflect.DeepEqual(again, first) {
		t.Errorf("enable again ran %q, want %q", again, first)
	}
	if got := read(t, st.File); got != unit {
		t.Errorf("enable again wrote\n%s\nwant\n%s", got, unit)
	}

	st, err = m.Disable()
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"systemctl --user disable --now flai-host.service", "systemctl --user daemon-reload"}
	if got := changing(r.take()); !reflect.DeepEqual(got, want) {
		t.Errorf("disable ran %q, want %q", got, want)
	}
	if _, err := os.Stat(st.File); !errors.Is(err, os.ErrNotExist) || st.Installed {
		t.Errorf("disable left the unit: stat %v, status %+v", err, st)
	}
	st, err = m.Disable()
	if err != nil {
		t.Fatalf("disable again: %v", err)
	}
	if got := changing(r.take()); len(got) != 0 || st.Installed {
		t.Errorf("disable again ran %q, status %+v; want nothing", got, st)
	}
}

func TestEnableWithoutAUserManagerIsRefused(t *testing.T) {
	for _, wsl := range []bool{true, false} {
		m, r := linux(t)
		m.WSL = wsl
		r.answers["systemctl --user show-environment"] = fakeAnswer{err: errors.New("System has not been booted with systemd as init system (PID 1). Can't operate.")}
		st, err := m.Enable(exe, config, path)
		var refusal *Refusal
		if !errors.As(err, &refusal) {
			t.Fatalf("wsl %v: enable = %v, want a refusal", wsl, err)
		}
		if !strings.Contains(refusal.Reason, "no systemd user manager") || !strings.Contains(refusal.Reason, "not been booted with systemd") {
			t.Errorf("wsl %v: reason = %q", wsl, refusal.Reason)
		}
		names := strings.Contains(refusal.Remains, "systemd=true under [boot] in /etc/wsl.conf") && strings.Contains(refusal.Remains, "wsl --shutdown")
		if names != wsl {
			t.Errorf("wsl %v: remains = %q", wsl, refusal.Remains)
		}
		if st.Supported || st.Refused != refusal.Reason || st.Remains != refusal.Remains || st.Installed {
			t.Errorf("wsl %v: status = %+v", wsl, st)
		}
		if got := changing(r.take()); len(got) != 0 {
			t.Errorf("wsl %v: a refused enable ran %q", wsl, got)
		}
		if _, err := os.Stat(st.File); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("wsl %v: a refused enable wrote %s", wsl, st.File)
		}
		if st, err := m.Status(); err != nil || st.Supported || st.Refused == "" {
			t.Errorf("wsl %v: status = %+v, %v; want refused, no error", wsl, st, err)
		}
	}
}

func TestARefusedLingerIsReportedNotAnError(t *testing.T) {
	m, r := linux(t)
	r.answers["loginctl enable-linger op"] = fakeAnswer{err: errors.New("Could not enable linger: Access denied")}
	st, err := m.Enable(exe, config, path)
	if err != nil {
		t.Fatalf("enable = %v, want the refused linger in the status", err)
	}
	if !strings.Contains(st.LingerRefused, "Access denied") || !strings.Contains(st.LingerRefused, "first login") {
		t.Errorf("linger refused = %q", st.LingerRefused)
	}
	if st.Linger == nil || *st.Linger {
		t.Errorf("linger = %v, want off", st.Linger)
	}
}

func TestStatusReadsTheSystemdUnitsState(t *testing.T) {
	m, r := linux(t)
	st, err := m.Status()
	if err != nil {
		t.Fatal(err)
	}
	if !st.Supported || st.Installed || st.Enabled || st.Running || st.Command != nil {
		t.Errorf("status before enable = %+v", st)
	}
	if _, err := m.Enable(exe, config, path); err != nil {
		t.Fatal(err)
	}
	r.answers["systemctl --user is-enabled flai-host.service"] = fakeAnswer{out: "enabled"}
	r.answers["systemctl --user is-active flai-host.service"] = fakeAnswer{out: "active"}
	r.answers["loginctl show-user op --property=Linger"] = fakeAnswer{out: "Linger=yes"}
	st, err = m.Status()
	if err != nil {
		t.Fatal(err)
	}
	if !st.Installed || !st.Enabled || !st.Running || st.Linger == nil || !*st.Linger || st.Manager != "systemd" {
		t.Errorf("status = %+v", st)
	}
	r.answers["systemctl --user is-active flai-host.service"] = fakeAnswer{out: "inactive", err: errors.New("exit status 3")}
	if st, _ := m.Status(); st.Running {
		t.Errorf("status with the unit inactive = %+v", st)
	}
}

func TestLaunchdEnableWritesAPlistAndBootstrapsIt(t *testing.T) {
	m, r := darwin(t)
	amp := "/Applications/A&B <x>/flai"
	st, err := m.Enable(amp, config, path)
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(m.Home, "Library", "LaunchAgents", "dev.system-flow.flai-host.plist")
	got := read(t, file)
	for _, want := range []string{
		"<key>Label</key>\n\t<string>dev.system-flow.flai-host</string>",
		"<array>\n\t\t<string>/Applications/A&amp;B &lt;x&gt;/flai</string>\n\t\t<string>host</string>\n\t\t<string>--config</string>\n\t\t<string>" + config + "</string>\n\t</array>",
		"<key>PATH</key>\n\t\t<string>" + path + "</string>",
		"<key>RunAtLoad</key>\n\t<true/>",
		"<key>KeepAlive</key>\n\t<dict>\n\t\t<key>SuccessfulExit</key>\n\t\t<false/>\n\t</dict>",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("plist lacks %q:\n%s", want, got)
		}
	}
	want := []string{
		"id -u",
		"launchctl bootout gui/501/dev.system-flow.flai-host",
		"launchctl bootstrap gui/501 " + file,
		"launchctl print gui/501/dev.system-flow.flai-host",
	}
	if ran := r.take(); !reflect.DeepEqual(ran, want) {
		t.Errorf("enable ran\n%s\nwant\n%s", strings.Join(ran, "\n"), strings.Join(want, "\n"))
	}
	if wantCmd := []string{amp, "host", "--config", config}; !st.Installed || st.File != file || !reflect.DeepEqual(st.Command, wantCmd) {
		t.Errorf("status = %+v, want command %q", st, wantCmd)
	}

	r.answers["launchctl print gui/501/dev.system-flow.flai-host"] = fakeAnswer{out: "gui/501/dev.system-flow.flai-host = {\n\tstate = running\n}"}
	st, err = m.Status()
	if err != nil || !st.Enabled || !st.Running || st.Manager != "launchd" || st.Linger != nil {
		t.Errorf("status = %+v, %v; want enabled and running", st, err)
	}
}

func TestLaunchdEnableAndDisableTwiceAreIdempotent(t *testing.T) {
	m, r := darwin(t)
	if _, err := m.Enable(exe, config, path); err != nil {
		t.Fatal(err)
	}
	first := changing(r.take())
	if _, err := m.Enable(exe, config, path); err != nil {
		t.Fatalf("enable again: %v", err)
	}
	if again := changing(r.take()); !reflect.DeepEqual(again, first) {
		t.Errorf("enable again ran %q, want %q", again, first)
	}

	r.answers["launchctl print gui/501/dev.system-flow.flai-host"] = fakeAnswer{out: "state = running"}
	st, err := m.Disable()
	if err != nil {
		t.Fatal(err)
	}
	if got := changing(r.take()); !slices.Equal(got, []string{"launchctl bootout gui/501/dev.system-flow.flai-host"}) {
		t.Errorf("disable ran %q", got)
	}
	if _, err := os.Stat(st.File); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("disable left %s", st.File)
	}
	r.answers["launchctl print gui/501/dev.system-flow.flai-host"] = fakeAnswer{err: errors.New("could not find service")}
	st, err = m.Disable()
	if err != nil {
		t.Fatalf("disable again: %v", err)
	}
	if got := changing(r.take()); len(got) != 0 || st.Installed || st.Enabled {
		t.Errorf("disable again ran %q, status %+v; want nothing", got, st)
	}
}

func TestOtherPlatformsAreRefused(t *testing.T) {
	r := &fakeRunner{}
	m := &Manager{Runner: r, Home: t.TempDir(), GOOS: "windows"}
	st, err := m.Enable(`/c/flai.exe`, config, path)
	var refusal *Refusal
	if !errors.As(err, &refusal) || !strings.Contains(refusal.Remains, "flai dashboard") || !strings.Contains(refusal.Reason, "windows") {
		t.Fatalf("enable = %v, want a refusal naming windows and flai dashboard", err)
	}
	if st.Supported || st.Remains != refusal.Remains {
		t.Errorf("status = %+v", st)
	}
	if st, err := m.Disable(); err != nil || st.Supported {
		t.Errorf("disable = %+v, %v; want unsupported, no error", st, err)
	}
	if st, err := m.Status(); err != nil || st.Supported || st.Refused == "" {
		t.Errorf("status = %+v, %v", st, err)
	}
	if len(r.ran) != 0 {
		t.Errorf("an unsupported platform ran %q", r.ran)
	}
}

func TestEnableNeedsAbsolutePaths(t *testing.T) {
	m, r := linux(t)
	for _, args := range [][2]string{{"flai", config}, {exe, "config.json"}, {exe, "/a\nb"}} {
		if _, err := m.Enable(args[0], args[1], path); err == nil {
			t.Errorf("enable %q = nil, want an error", args)
		}
	}
	if len(r.ran) != 0 {
		t.Errorf("a refused enable ran %q", r.ran)
	}
}

func TestIsWSL(t *testing.T) {
	for release, want := range map[string]bool{
		"6.18.33.2-microsoft-standard-WSL2\n": true,
		"4.4.0-19041-Microsoft":               true,
		"6.8.0-49-generic":                    false,
	} {
		if got := isWSL(release); got != want {
			t.Errorf("isWSL(%q) = %v, want %v", release, got, want)
		}
	}
}
