package cmd

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/channel"
	"github.com/bytepunx/system-flow/flai/internal/host"
	"github.com/bytepunx/system-flow/flai/internal/serve"
)

// S-0237: flai host status says under its serve child which projects' flai
// serve was refused as unsigned, and by which side, from flai serve's state;
// a connected project adds nothing, and without a running flai serve no
// refusal is said.
func TestDescribeHostSaysWhichSideRefusedTheOtherAsUnsigned(t *testing.T) {
	t.Parallel()
	cfg := filepath.Join(t.TempDir(), "cfg.json")
	st := host.Status{Children: []host.Child{
		{Name: host.Serve, State: "running", PID: 41, Since: "2026-10-12T17:00:00Z", Version: "1.44.0"},
		{Name: host.MCP, Root: "/p/dock", State: "running", PID: 42, Since: "2026-10-12T17:00:01Z", Version: "1.44.0"},
	}}
	describe := func() string {
		var out bytes.Buffer
		(&app{configPath: cfg, out: &out}).describeHost(st)
		return out.String()
	}
	plain := describe()
	if strings.Contains(plain, "refused") {
		t.Errorf("a refusal said with no flai serve running:\n%s", plain)
	}
	writeServeState(t, cfg, serve.Status{Version: "1.44.0", Connections: refusedConnections})
	want := "  serve: running since 2026-10-12T17:00:00Z (pid 41, flai 1.44.0)\n" +
		"    /p/harbour: the dashboard refused this flai: unsigned (missing stamp)\n" +
		"    /p/quay: flai refused the dashboard: unsigned (wrong component flai, dashboard 1.2.3)\n" +
		"  mcp /p/dock: running since 2026-10-12T17:00:01Z (pid 42, flai 1.44.0)\n"
	if got := describe(); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

// S-0238: flai host status says under its serve child, beside each refusal,
// whether each project's dashboard image is signed, unsigned and not dialled,
// or not measured, from flai serve's state.
func TestDescribeHostSaysEachProjectsImageVerdict(t *testing.T) {
	t.Parallel()
	cfg := filepath.Join(t.TempDir(), "cfg.json")
	st := host.Status{Children: []host.Child{
		{Name: host.Serve, State: "running", PID: 41, Since: "2026-10-12T17:00:00Z", Version: "1.44.0"},
	}}
	writeServeState(t, cfg, serve.Status{Version: "1.44.0", Connections: imageConnections, Images: imageVerdicts})
	var out bytes.Buffer
	(&app{configPath: cfg, out: &out}).describeHost(st)
	want := "  serve: running since 2026-10-12T17:00:00Z (pid 41, flai 1.44.0)\n" +
		"    /p/dock: image: signed, flaiover 1.2.4, sha256:b2b2\n" +
		"    /p/harbour: image: not measured: docker is not on PATH where flai serve runs; the release stamp alone is checked\n" +
		"    /p/quay: flai refused the dashboard: " + unsignedImageReason + "\n" +
		"    /p/quay: image: the dashboard runs an unsigned image sha256:c0c0 (no RepoDigests); flai does not dial it\n"
	if got := out.String(); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

// S-0238: flai host status --json carries flai serve's verdicts by root while
// the host runs, and none when flai serve has no state.
func TestHostStatusJSONCarriesEachProjectsImageVerdict(t *testing.T) {
	t.Parallel()
	home := t.TempDir()
	cfg := filepath.Join(home, "cfg.json")
	useConfig(t, cfg)
	now := time.Now().UTC().Format(time.RFC3339)
	hst, err := json.Marshal(host.Status{PID: os.Getpid(), Version: "1.44.0", Started: now, Updated: now})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(string(host.DirFor(cfg)), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(string(host.DirFor(cfg)), "state.json"), hst, 0o600); err != nil {
		t.Fatal(err)
	}
	status := func() (hostStatus, string) {
		js, _, code := runIn(t, home, "host", "status", "--json")
		var st hostStatus
		if err := json.Unmarshal([]byte(js), &st); err != nil || code != 0 || !st.Running {
			t.Fatalf("json (exit %d): %v %s", code, err, js)
		}
		return st, js
	}
	if st, js := status(); st.Images != nil || strings.Contains(js, `"images"`) {
		t.Errorf("images with no flai serve state:\n%s", js)
	}
	writeServeState(t, cfg, serve.Status{Version: "1.44.0", Connections: imageConnections, Images: imageVerdicts})
	st, js := status()
	if !reflect.DeepEqual(st.Images, imageVerdicts) {
		t.Errorf("images = %+v, want %+v", st.Images, imageVerdicts)
	}
	for _, field := range []string{`"kind": "listed"`, `"kind": "unlisted"`, `"kind": "not-measured"`, `"release": "1.2.4"`, `"digest": "sha256:b2b2"`} {
		if !strings.Contains(js, field) {
			t.Errorf("--json lacks %s:\n%s", field, js)
		}
	}
}

// S-0239: flai host status says under its serve child "unsigned allowed" with
// the side for each project whose connection was admitted unsigned, and
// nothing for a signed pair; --json carries the sides by root.
func TestHostStatusSaysUnsignedAllowedWithTheSide(t *testing.T) {
	t.Parallel()
	home := t.TempDir()
	cfg := filepath.Join(home, "cfg.json")
	useConfig(t, cfg)
	st := host.Status{Children: []host.Child{
		{Name: host.Serve, State: "running", PID: 41, Since: "2026-10-12T17:00:00Z", Version: "1.44.0"},
	}}
	writeServeState(t, cfg, serve.Status{Version: "1.44.0", Connections: unsignedConnections})
	var out bytes.Buffer
	(&app{configPath: cfg, out: &out}).describeHost(st)
	want := "  serve: running since 2026-10-12T17:00:00Z (pid 41, flai 1.44.0)\n" +
		"    /p/dock: unsigned allowed: dashboard\n" +
		"    /p/harbour: unsigned allowed: flai and dashboard\n" +
		"    /p/pier: unsigned allowed: flai\n"
	if got := out.String(); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}

	now := time.Now().UTC().Format(time.RFC3339)
	hst, err := json.Marshal(host.Status{PID: os.Getpid(), Version: "1.44.0", Started: now, Updated: now})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(string(host.DirFor(cfg)), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(string(host.DirFor(cfg)), "state.json"), hst, 0o600); err != nil {
		t.Fatal(err)
	}
	js, _, code := runIn(t, home, "host", "status", "--json")
	var hs hostStatus
	if err := json.Unmarshal([]byte(js), &hs); err != nil || code != 0 || !hs.Running {
		t.Fatalf("json (exit %d): %v %s", code, err, js)
	}
	wantSides := map[string][]string{"/p/dock": {"dashboard"}, "/p/harbour": {"flai", "dashboard"}, "/p/pier": {"flai"}}
	if !reflect.DeepEqual(hs.Unsigned, wantSides) {
		t.Errorf("unsigned = %v, want %v (none for the signed pair)", hs.Unsigned, wantSides)
	}

	writeServeState(t, cfg, serve.Status{Version: "1.44.0", Connections: map[string]channel.State{"/p/quay": unsignedConnections["/p/quay"]}})
	out.Reset()
	(&app{configPath: cfg, out: &out}).describeHost(st)
	if strings.Contains(out.String(), "unsigned") {
		t.Errorf("a signed pair said unsigned:\n%s", out.String())
	}
	if js, _, _ := runIn(t, home, "host", "status", "--json"); strings.Contains(js, `"unsigned"`) {
		t.Errorf("--json carries unsigned for a signed pair:\n%s", js)
	}
}

// I-0243, ADR-0267: flai host status says a dashboard whose port another
// process holds is port held, with what holds it, and --json carries the
// watch's detail.
func TestHostStatusSaysTheDashboardsPortIsHeld(t *testing.T) {
	t.Parallel()
	home := t.TempDir()
	cfg := filepath.Join(home, "cfg.json")
	useConfig(t, cfg)
	watch := &host.DashboardWatch{State: host.DashboardPortHeld, Detail: "docker-proxy (pid 188220) for 172.17.0.2:3000"}
	var out bytes.Buffer
	(&app{configPath: cfg, out: &out}).describeHost(host.Status{Dashboard: watch})
	want := "  dashboard: port held by another process (docker-proxy (pid 188220) for 172.17.0.2:3000); not restarted while it holds the port, and flai dashboard status says how to free it\n"
	if got := out.String(); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}

	now := time.Now().UTC().Format(time.RFC3339)
	hst, err := json.Marshal(host.Status{PID: os.Getpid(), Version: "1.44.0", Started: now, Updated: now, Dashboard: watch})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(string(host.DirFor(cfg)), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(string(host.DirFor(cfg)), "state.json"), hst, 0o600); err != nil {
		t.Fatal(err)
	}
	js, _, code := runIn(t, home, "host", "status", "--json")
	var st hostStatus
	if err := json.Unmarshal([]byte(js), &st); err != nil || code != 0 || !st.Running {
		t.Fatalf("json (exit %d): %v %s", code, err, js)
	}
	if st.Status == nil || st.Status.Dashboard == nil || *st.Status.Dashboard != *watch {
		t.Errorf("--json dashboard: %s", js)
	}
	if !strings.Contains(js, `"detail": "docker-proxy (pid 188220) for 172.17.0.2:3000"`) {
		t.Errorf("--json lacks the detail:\n%s", js)
	}
}

// writeRunningHost writes the state of a host running for cfg, this process.
func writeRunningHost(t *testing.T, cfg string) {
	t.Helper()
	now := time.Now().UTC().Format(time.RFC3339)
	hst, err := json.Marshal(host.Status{PID: os.Getpid(), Version: "1.44.0", Started: now, Updated: now})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(string(host.DirFor(cfg)), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(string(host.DirFor(cfg)), "state.json"), hst, 0o600); err != nil {
		t.Fatal(err)
	}
}

// hostStatusIn is flai host status --json in dir.
func hostStatusIn(t *testing.T, dir string) (hostStatus, string) {
	t.Helper()
	js, errOut, code := runIn(t, dir, "host", "status", "--json")
	var st hostStatus
	if err := json.Unmarshal([]byte(js), &st); err != nil || code != 0 {
		t.Fatalf("host status --json (exit %d): %v\n%s%s", code, err, js, errOut)
	}
	return st, js
}

// ADR-0390 §1: flai host status reports the flai host service under
// autostart beside the host's processes, with no unit and with one, in its
// text and its JSON, which the dashboard reads.
func TestHostStatusReportsAutostart(t *testing.T) {
	t.Parallel()
	home := t.TempDir()
	cfg := filepath.Join(home, "cfg.json")
	useConfig(t, cfg)
	writeRunningHost(t, cfg)
	svc := useAutostart(t, cfg, &serviceRunner{})

	st, js := hostStatusIn(t, home)
	if !st.Running || st.Autostart.Platform != "linux" || !st.Autostart.Supported || st.Autostart.Installed || st.Autostart.Error != "" {
		t.Errorf("no unit: %s", js)
	}
	if !strings.Contains(js, `"autostart": {`) || !strings.Contains(js, `"installed": false`) {
		t.Errorf("--json lacks autostart:\n%s", js)
	}
	out, _, code := runIn(t, home, "host", "status")
	if want := "  autostart: off: no systemd service at " + unitFile(svc) + " (flai host autostart enable turns it on)\n"; code != 0 || !strings.Contains(out, want) {
		t.Errorf("no unit (exit %d), want %q:\n%s", code, want, out)
	}

	if _, errOut, code := runIn(t, home, "host", "autostart", "enable"); code != 0 {
		t.Fatalf("enable exit %d: %s", code, errOut)
	}
	st, js = hostStatusIn(t, home)
	a := st.Autostart
	if !a.Installed || !a.Enabled || !a.Running || a.File != unitFile(svc) || !reflect.DeepEqual(a.Command, []string{thisFlai(t), "host", "--config", cfg}) {
		t.Errorf("with the unit: %s", js)
	}
	out, _, _ = runIn(t, home, "host", "status")
	for _, want := range []string{"flai host 1.44.0 running since ", "  autostart: enabled, running (systemd, " + unitFile(svc) + ")\n", "    runs: " + thisFlai(t) + " host --config " + cfg + "\n"} {
		if !strings.Contains(out, want) {
			t.Errorf("with the unit, want %q:\n%s", want, out)
		}
	}
}

// flai host status reports autostart while the host does not run, and a
// service it cannot read as autostart's error, without failing.
func TestHostStatusReportsAutostartWithNoHostAndItsError(t *testing.T) {
	t.Parallel()
	home := t.TempDir()
	cfg := filepath.Join(home, "cfg.json")
	useConfig(t, cfg)
	svc := useAutostart(t, cfg, &serviceRunner{})
	if _, errOut, code := runIn(t, home, "host", "autostart", "enable"); code != 0 {
		t.Fatalf("enable exit %d: %s", code, errOut)
	}
	st, js := hostStatusIn(t, home)
	if st.Running || !st.Autostart.Installed || !st.Autostart.Enabled {
		t.Errorf("no host, with the unit: %s", js)
	}
	out, _, code := runIn(t, home, "host", "status")
	if code != 0 || !strings.Contains(out, "  autostart: enabled, running (systemd, ") {
		t.Errorf("no host (exit %d):\n%s", code, out)
	}

	// a folder where the unit should be cannot be read as one
	if err := os.Remove(unitFile(svc)); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(unitFile(svc), 0o700); err != nil {
		t.Fatal(err)
	}
	st, js = hostStatusIn(t, home)
	if !strings.Contains(st.Autostart.Error, "reading the flai host service") || st.Autostart.File != unitFile(svc) {
		t.Errorf("unreadable unit: %s", js)
	}
	out, _, code = runIn(t, home, "host", "status")
	if code != 0 || !strings.Contains(out, "  autostart: not read: reading the flai host service") {
		t.Errorf("unreadable unit (exit %d):\n%s", code, out)
	}
}

// ADR-0390 §6: a host the service manager started while another host holds
// the address exits 0, which neither systemd nor launchd restarts; a host
// started otherwise answers the error, as before.
func TestSecondHostExitsZeroUnderTheServiceManager(t *testing.T) {
	t.Parallel()
	held := &host.AlreadyRunningError{Addr: "127.0.0.1:4243", Health: host.Health{PID: 7, Version: "1.44.0", Config: "/home/op/.flai/config.json"}}
	for _, c := range []struct {
		name string
		env  map[string]string
		ok   bool
	}{
		{"systemd", map[string]string{"INVOCATION_ID": "0f3c"}, true},
		{"launchd", map[string]string{"XPC_SERVICE_NAME": "dev.system-flow.flai-host"}, true},
		{"another launchd job", map[string]string{"XPC_SERVICE_NAME": "com.apple.Terminal"}, false},
		{"a shell", map[string]string{}, false},
	} {
		var logs bytes.Buffer
		a := &app{out: &bytes.Buffer{}, errOut: &logs}
		err := a.secondHost(held, func(k string) string { return c.env[k] })
		if c.ok && err != nil {
			t.Errorf("%s: %v, want nil", c.name, err)
		}
		if !c.ok && !errors.Is(err, held) {
			t.Errorf("%s: %v, want the AlreadyRunningError", c.name, err)
		}
		if l := logs.String(); c.ok && !strings.Contains(l, `"pid":7`) && !strings.Contains(l, "pid=7") {
			t.Errorf("%s: no info event naming the holder: %q", c.name, l)
		}
	}
}
