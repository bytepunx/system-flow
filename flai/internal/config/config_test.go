package config

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/manifest"
)

func TestLoadCreatesDefaultsOnFirstRun(t *testing.T) {
	t.Setenv(CacheEnvVar, "/tmp/flai-test-cache")
	path := filepath.Join(t.TempDir(), "nested", "config.json")
	cfg, created, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if !created {
		t.Fatal("expected created=true on first run")
	}
	if cfg.Template.Repo != Default().Template.Repo || cfg.Dashboard.Port != 4242 || cfg.CacheDir != "/tmp/flai-test-cache" {
		t.Fatalf("unexpected defaults: %+v", cfg)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("config file not written: %v", err)
	}
	cfg2, created, err := Load(path)
	if err != nil || created {
		t.Fatalf("second Load: created=%v err=%v", created, err)
	}
	if !reflect.DeepEqual(cfg2, cfg) {
		t.Fatalf("round trip mismatch:\n%+v\n%+v", cfg, cfg2)
	}
}

// I-0417: a notify URL may carry a secret, so the file is the owner's alone.
func TestSaveWritesTheConfigReadableByItsOwnerAlone(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows keeps no group or other permission bits")
	}
	path := filepath.Join(t.TempDir(), "config.json")
	if err := Save(path, Default()); err != nil {
		t.Fatalf("Save: %v", err)
	}
	assertMode(t, path, 0o600)
	// a second save replaces the file through a new temporary file
	if err := os.Chmod(path, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := Save(path, Default()); err != nil {
		t.Fatalf("second Save: %v", err)
	}
	assertMode(t, path, 0o600)
}

func TestLoadCreatesTheConfigReadableByItsOwnerAlone(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows keeps no group or other permission bits")
	}
	t.Setenv(CacheEnvVar, "/tmp/flai-test-cache")
	path := filepath.Join(t.TempDir(), "config.json")
	if _, created, err := Load(path); err != nil || !created {
		t.Fatalf("Load: created=%v err=%v", created, err)
	}
	assertMode(t, path, 0o600)
}

// A config an older flai wrote 0644 is narrowed by the next Load, not left
// readable until the next Save.
func TestLoadNarrowsAConfigOthersMayRead(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows keeps no group or other permission bits")
	}
	for _, mode := range []os.FileMode{0o644, 0o640, 0o604, 0o666} {
		path := filepath.Join(t.TempDir(), "config.json")
		if err := os.WriteFile(path, []byte("{}\n"), mode); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(path, mode); err != nil {
			t.Fatal(err)
		}
		if _, created, err := Load(path); err != nil || created {
			t.Fatalf("Load %v: created=%v err=%v", mode, created, err)
		}
		assertMode(t, path, 0o600)
	}
}

// A config already the owner's alone keeps its mode, 0400 included.
func TestLoadLeavesAConfigOnlyItsOwnerMayRead(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows keeps no group or other permission bits")
	}
	for _, mode := range []os.FileMode{0o600, 0o400} {
		path := filepath.Join(t.TempDir(), "config.json")
		if err := os.WriteFile(path, []byte("{}\n"), mode); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(path, mode); err != nil {
			t.Fatal(err)
		}
		if _, _, err := Load(path); err != nil {
			t.Fatalf("Load %v: %v", mode, err)
		}
		assertMode(t, path, mode)
	}
}

func assertMode(t *testing.T, path string, want os.FileMode) {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := info.Mode().Perm(); got != want {
		t.Fatalf("%s mode = %v, want %v", path, got, want)
	}
}

func TestSetAndGetRoundTrip(t *testing.T) {
	cfg := Default()
	cases := map[string]string{
		"template.repo":   "git@github.com:me/my-template.git",
		"template.ref":    "feature/x",
		"dashboard.image": "ghcr.io/me/flaiover",
		"dashboard.tag":   "0.2.0",
		"dashboard.port":  "8080",
		"cache_dir":       "/tmp/cache",
		"author":          "alex",
	}
	for k, v := range cases {
		var err error
		cfg, err = cfg.Set(k, v)
		if err != nil {
			t.Fatalf("Set %s: %v", k, err)
		}
	}
	if cfg.Dashboard.Port != 8080 || cfg.Template.Ref != "feature/x" {
		t.Fatalf("Set did not apply: %+v", cfg)
	}
	got, err := cfg.Get("dashboard.port")
	if err != nil {
		t.Fatal(err)
	}
	if got.(float64) != 8080 {
		t.Fatalf("Get dashboard.port = %v", got)
	}
	if _, err := cfg.Get("template"); err != nil {
		t.Fatalf("Get nested object: %v", err)
	}
	path := filepath.Join(t.TempDir(), "config.json")
	if err := Save(path, cfg); err != nil {
		t.Fatal(err)
	}
	back, _, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(back, cfg) {
		t.Fatalf("save/load mismatch:\n%+v\n%+v", cfg, back)
	}
}

// S-0239: dashboard.allow_unsigned is off on a fresh host and config set turns
// it on and off again as a bool.
func TestAllowUnsigned(t *testing.T) {
	cfg := Default()
	if got, err := cfg.Get("dashboard.allow_unsigned"); err != nil || got != false {
		t.Fatalf("fresh dashboard.allow_unsigned = %v, %v; want false", got, err)
	}
	on, err := cfg.Set("dashboard.allow_unsigned", "true")
	if err != nil {
		t.Fatal(err)
	}
	if got, err := on.Get("dashboard.allow_unsigned"); err != nil || got != true || !on.Dashboard.AllowUnsigned {
		t.Fatalf("after set true: %v, %v, field %v", got, err, on.Dashboard.AllowUnsigned)
	}
	path := filepath.Join(t.TempDir(), "config.json")
	if err := Save(path, on); err != nil {
		t.Fatal(err)
	}
	back, _, err := Load(path)
	if err != nil || !back.Dashboard.AllowUnsigned {
		t.Fatalf("save/load lost allow_unsigned: %+v, %v", back.Dashboard, err)
	}
	off, err := back.Set("dashboard.allow_unsigned", "false")
	if err != nil || off.Dashboard.AllowUnsigned {
		t.Fatalf("after set false: %+v, %v", off.Dashboard, err)
	}
	if _, err := cfg.Set("dashboard.allow_unsigned", "yes please"); err == nil {
		t.Fatal("expected error for a value that is not a bool")
	}
}

// S-0489: dashboard.allowed_hosts is empty on a fresh host, config set takes a
// list of host names as written, which save and load keep, and refuses an
// entry that is no host name with an optional port, naming it.
func TestAllowedHosts(t *testing.T) {
	cfg := Default()
	if got, err := cfg.Get("dashboard.allowed_hosts"); err != nil || got != "" {
		t.Fatalf("fresh dashboard.allowed_hosts = %v, %v; want empty", got, err)
	}
	const list = "Flow.Example.com, board.example.net:8443"
	set, err := cfg.Set("dashboard.allowed_hosts", list)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := set.Get("dashboard.allowed_hosts"); err != nil || got != list || set.Dashboard.AllowedHosts != list {
		t.Fatalf("after set: %v, %v, field %q", got, err, set.Dashboard.AllowedHosts)
	}
	path := filepath.Join(t.TempDir(), "config.json")
	if err := Save(path, set); err != nil {
		t.Fatal(err)
	}
	back, _, err := Load(path)
	if err != nil || back.Dashboard.AllowedHosts != list {
		t.Fatalf("save/load lost allowed_hosts: %+v, %v", back.Dashboard, err)
	}
	cleared, err := back.Set("dashboard.allowed_hosts", "")
	if err != nil || cleared.Dashboard.AllowedHosts != "" {
		t.Fatalf("after set empty: %+v, %v", cleared.Dashboard, err)
	}
	for _, bad := range []string{"https://flow.example.com", "flow.example.com/board", "flow example.com", "flow.example.com:http", "flow.example.com:0", "flow.example.com:70000", ":8443", "::1", "[::1", "[::1]x", "[]:80", "me@flow.example.com"} {
		_, err := cfg.Set("dashboard.allowed_hosts", "ok.example.com, "+bad)
		if err == nil || !strings.Contains(err.Error(), "dashboard.allowed_hosts") || !strings.Contains(err.Error(), strings.ToLower(bad)) || strings.Contains(err.Error(), `"ok.example.com"`) {
			t.Errorf("set %q: %v; want a refusal naming that entry alone", bad, err)
		}
	}
	for _, good := range []string{"localhost", "localhost:4242", "192.168.1.20:4242", "[::1]", "[::1]:4242", "board-1.example.co.uk"} {
		if _, err := cfg.Set("dashboard.allowed_hosts", good); err != nil {
			t.Errorf("set %q: %v; want it taken", good, err)
		}
	}
	if _, err := Parse([]byte(`{"dashboard":{"allowed_hosts":"https://flow.example.com"}}`)); err == nil {
		t.Error("a configuration file with a scheme in allowed_hosts loads")
	}
}

// S-0489: the list flai passes the container is each entry trimmed and
// lower-cased, the empty ones dropped, joined with commas and no spaces.
func TestNormalizeAllowedHosts(t *testing.T) {
	for _, c := range []struct{ raw, want string }{
		{"", ""},
		{" , ,", ""},
		{"flow.example.com", "flow.example.com"},
		{" Flow.Example.COM ", "flow.example.com"},
		{"a.example, B.example:8443", "a.example,b.example:8443"},
		{",a.example,, b.example ,", "a.example,b.example"},
	} {
		if got := NormalizeAllowedHosts(c.raw); got != c.want {
			t.Errorf("NormalizeAllowedHosts(%q) = %q, want %q", c.raw, got, c.want)
		}
	}
	if got := AllowedHostList(" , "); got != nil {
		t.Errorf("AllowedHostList of no entry = %#v, want nil", got)
	}
}

func TestSetRejectsBadInput(t *testing.T) {
	cfg := Default()
	if _, err := cfg.Set("dashboard.port", "http"); err == nil {
		t.Fatal("expected error for non-integer port")
	}
	if _, err := cfg.Set("nope.key", "x"); err == nil {
		t.Fatal("expected error for unknown key")
	}
	if _, err := cfg.Set("template", "x"); err == nil {
		t.Fatal("expected error when setting an object")
	}
	if _, err := cfg.Get("dashboard.nope"); err == nil {
		t.Fatal("expected error for unknown nested key")
	}
}

func TestParseRejectsUnknownKeys(t *testing.T) {
	_, err := Parse([]byte(`{"template":{"repo":"x","ref":"y"},"typo":1}`))
	if err == nil {
		t.Fatal("expected unknown field error")
	}
}

func TestLoadReportsParseErrors(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, _, err := Load(path)
	if err == nil {
		t.Fatal("expected parse error")
	}
	if errors.Is(err, os.ErrNotExist) {
		t.Fatal("parse error should not look like missing file")
	}
}

func TestResolvePath(t *testing.T) {
	t.Setenv(EnvVar, "")
	if got := ResolvePath("/x/y.json"); got != "/x/y.json" {
		t.Fatalf("override: %s", got)
	}
	t.Setenv(EnvVar, "/env/config.json")
	if got := ResolvePath(""); got != "/env/config.json" {
		t.Fatalf("env: %s", got)
	}
	if got := ResolvePath("/flag.json"); got != "/flag.json" {
		t.Fatalf("flag beats env: %s", got)
	}
	t.Setenv(EnvVar, "")
	if got := ResolvePath(""); filepath.Base(got) != "config.json" || filepath.Base(filepath.Dir(got)) != ".flai" {
		t.Fatalf("default: %s", got)
	}
	home, _ := os.UserHomeDir()
	if got := ExpandHome("~/a"); got != filepath.Join(home, "a") {
		t.Fatalf("ExpandHome: %s", got)
	}
}

func TestKeysMatchSchema(t *testing.T) {
	cfg := Default()
	for _, k := range Keys() {
		if _, err := cfg.Get(k); err != nil {
			t.Errorf("Keys() lists %s but Get fails: %v", k, err)
		}
	}
}

// S-0078: host actions are off by default and enabled by name, per project.
func TestHostActions(t *testing.T) {
	c := Default()
	if c.ActionEnabled("push", "/a") || c.HostActions != nil {
		t.Fatal("nothing is enabled by default")
	}
	c = c.WithAction("push", "/a", true)
	if !c.ActionEnabled("push", "/a") || c.ActionEnabled("push", "/b") || c.ActionEnabled("agent", "/a") {
		t.Errorf("enabled for one project and one action: %+v", c.HostActions)
	}
	c = c.WithAction("push", "/a", true) // twice is once
	if len(c.HostActions["push"]) != 1 {
		t.Errorf("not listed twice: %+v", c.HostActions)
	}
	all := c.WithAction("push", AllProjects, true)
	if !all.ActionEnabled("push", "/b") {
		t.Error("every project")
	}
	if off := all.WithAction("push", AllProjects, false); off.ActionEnabled("push", "/a") || off.HostActions != nil {
		t.Errorf("disabling for all leaves none: %+v", off.HostActions)
	}
	if off := all.WithAction("push", "/a", false); !off.ActionEnabled("push", "/a") {
		t.Error("with all projects enabled, one project's entry going changes nothing, and status must say so")
	}
	for _, k := range Keys() {
		if strings.HasPrefix(k, "host_actions") {
			t.Error("flai config set cannot enable an action: only flai serve enable does")
		}
	}
	if _, err := c.Set("host_actions.push", "*"); err == nil {
		t.Error("flai config set refuses the key")
	}
}

// S-0294 (ADR-0108): agent.auto_restarts is 2 while unset, 0 turns the
// automatic restart off and stays apart from unset through a save and a
// load, and a negative count is refused when set and when loaded.
func TestAgentAutoRestarts(t *testing.T) {
	c := Default()
	if got := c.Agent.AutoRestartLimit(); got != 2 || c.Agent.AutoRestarts != nil {
		t.Errorf("unset: limit %d, field %v; want 2 and nil", got, c.Agent.AutoRestarts)
	}
	path := filepath.Join(t.TempDir(), "config.json")
	for _, n := range []int{0, 3} {
		agent, err := c.Agent.WithAutoRestarts(n)
		if err != nil {
			t.Fatalf("WithAutoRestarts(%d): %v", n, err)
		}
		c.Agent = agent
		if err := Save(path, c); err != nil {
			t.Fatal(err)
		}
		back, _, err := Load(path)
		if err != nil {
			t.Fatal(err)
		}
		if back.Agent.AutoRestarts == nil || back.Agent.AutoRestartLimit() != n {
			t.Errorf("set to %d, loaded back as %v", n, back.Agent.AutoRestarts)
		}
	}
	data, err := json.Marshal(Default())
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "auto_restarts") {
		t.Errorf("unset is not written: %s", data)
	}
	if _, err := c.Agent.WithAutoRestarts(-1); err == nil || !strings.Contains(err.Error(), "0 or more") {
		t.Errorf("a negative count is refused, saying what to give: %v", err)
	}
	if _, err := Parse([]byte(`{"agent":{"auto_restarts":-1}}`)); err == nil || !strings.Contains(err.Error(), "agent.auto_restarts is -1") {
		t.Errorf("a negative count in the file is refused on load: %v", err)
	}
	got, err := Parse([]byte(`{"agent":{"auto_restarts":0}}`))
	if err != nil || got.Agent.AutoRestarts == nil || got.Agent.AutoRestartLimit() != 0 {
		t.Errorf("0 read from the file is off, not unset: %v %v", got.Agent.AutoRestarts, err)
	}
}

// S-0349, ADR-0369: the retired agent.providers is read only for flai check
// to report, so an entry, whole or not, loads from the file as it stands and
// round-trips through a save and a load unchanged, refused by nothing.
func TestAgentProvidersAreReadAsTheyStand(t *testing.T) {
	whole := manifest.Provider{API: manifest.APIOpenAIChat, BaseURL: "https://litellm.example.com", KeyEnv: "LITELLM_API_KEY",
		Models: map[string]string{"opus": "anthropic/claude-opus-5-5"}}
	for name, p := range map[string]manifest.Provider{
		"whole":              whole,
		"unknown api":        {API: "bedrock", BaseURL: whole.BaseURL, KeyEnv: whole.KeyEnv},
		"base_url not http":  {API: whole.API, BaseURL: "ftp://x", KeyEnv: whole.KeyEnv},
		"key_env not a name": {API: whole.API, BaseURL: whole.BaseURL, KeyEnv: "sk-123 456"},
		"no key_env":         {API: whole.API, BaseURL: whole.BaseURL},
	} {
		data, err := json.Marshal(map[string]any{"agent": map[string]any{"providers": map[string]manifest.Provider{"litellm": p}}})
		if err != nil {
			t.Fatal(err)
		}
		got, err := Parse(data)
		if err != nil || !reflect.DeepEqual(got.Agent.Providers["litellm"], p) {
			t.Errorf("%s in the file loads as it stands: %+v, %v", name, got.Agent.Providers, err)
			continue
		}
		path := filepath.Join(t.TempDir(), "config.json")
		if err := Save(path, got); err != nil {
			t.Fatalf("%s is saved as it stands: %v", name, err)
		}
		if back, _, err := Load(path); err != nil || !reflect.DeepEqual(back.Agent.Providers, map[string]manifest.Provider{"litellm": p}) {
			t.Errorf("%s round-trips: %+v, %v", name, back.Agent.Providers, err)
		}
	}
}

// S-0392: a forge's token is read from GITHUB_TOKEN while the host names no
// variable; forges round-trips through a save and a load, and is left out of
// the file while unset; an unknown forge or a token_env that is not a
// variable's name is refused when set and when loaded, without quoting it;
// an entry that sets nothing is removed; and forges stays out of Keys.
func TestForges(t *testing.T) {
	c := Default()
	if got := c.ForgeTokenEnv(manifest.ForgeGitHub); got != "GITHUB_TOKEN" {
		t.Errorf("unset, github's token is read from %q; want GITHUB_TOKEN", got)
	}
	if got := c.ForgeTokenEnv("gitlab"); got != "" {
		t.Errorf("a forge flai does not call has no variable: %q", got)
	}
	if got := KnownForges(); !reflect.DeepEqual(got, []string{"github"}) {
		t.Errorf("known forges: %v", got)
	}
	data, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "forges") {
		t.Errorf("unset is not written: %s", data)
	}
	set, err := c.WithForge(manifest.ForgeGitHub, ForgeHost{TokenEnv: "FLAI_GH_TOKEN"})
	if err != nil {
		t.Fatalf("WithForge: %v", err)
	}
	if c.Forges != nil {
		t.Errorf("WithForge copies the map: %+v", c.Forges)
	}
	path := filepath.Join(t.TempDir(), "config.json")
	if err := Save(path, set); err != nil {
		t.Fatal(err)
	}
	back, _, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(back.Forges, map[string]ForgeHost{"github": {TokenEnv: "FLAI_GH_TOKEN"}}) || back.ForgeTokenEnv(manifest.ForgeGitHub) != "FLAI_GH_TOKEN" {
		t.Errorf("round trip: %+v", back.Forges)
	}
	if file, _ := os.ReadFile(path); !strings.Contains(string(file), `"forges": {`) || !strings.Contains(string(file), `"token_env": "FLAI_GH_TOKEN"`) {
		t.Errorf("written as forges.github.token_env: %s", file)
	}
	const pasted = "ghp_pasted0123456789"
	for _, bad := range []struct {
		name, forge, env, want string
	}{
		{"unknown forge", "gitlab", "GITLAB_TOKEN", `forges.gitlab: flai calls no forge "gitlab"; it calls github`},
		{"a token in its place", manifest.ForgeGitHub, pasted + " x", "forges.github.token_env is not the name of an environment variable; write one such as GITHUB_TOKEN"},
		{"a leading digit", manifest.ForgeGitHub, "1TOKEN", "flai serve forge github --token-env <NAME>"},
	} {
		if _, err := back.WithForge(bad.forge, ForgeHost{TokenEnv: bad.env}); err == nil || !strings.Contains(err.Error(), bad.want) || strings.Contains(err.Error(), pasted) {
			t.Errorf("%s is refused when set, saying so: %v", bad.name, err)
		}
		data, err := json.Marshal(map[string]any{"forges": map[string]ForgeHost{bad.forge: {TokenEnv: bad.env}}})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := Parse(data); err == nil || !strings.Contains(err.Error(), bad.want) {
			t.Errorf("%s in the file is refused on load: %v", bad.name, err)
		}
	}
	if cleared, err := back.WithForge(manifest.ForgeGitHub, ForgeHost{}); err != nil || cleared.Forges != nil {
		t.Errorf("an entry that sets nothing is removed: %+v %v", cleared.Forges, err)
	}
	if got := back.WithoutForge(manifest.ForgeGitHub); got.Forges != nil || got.ForgeTokenEnv(manifest.ForgeGitHub) != "GITHUB_TOKEN" || len(back.Forges) != 1 {
		t.Errorf("removed, back to the default, and the map copied: %+v %+v", got.Forges, back.Forges)
	}
	for _, k := range Keys() {
		if strings.HasPrefix(k, "forges") {
			t.Error("flai config set cannot reach forges: only flai serve forge does")
		}
	}
}

// S-0392: the token is read through getenv only when the function is called,
// from the variable the host names at the time the function was made, and an
// unset or empty variable is refused naming it and the setting that renames
// it, never a value.
func TestForgeTokenFunc(t *testing.T) {
	const token = "ghp_sentinel0123456789"
	env := map[string]string{}
	var asked []string
	getenv := func(name string) string {
		asked = append(asked, name)
		return env[name]
	}
	c := Default()
	read := c.ForgeTokenFunc(manifest.ForgeGitHub, getenv)
	if len(asked) != 0 {
		t.Errorf("nothing is read before the call: %v", asked)
	}
	_, err := read()
	if err == nil || !strings.Contains(err.Error(), "the github token is read from the variable GITHUB_TOKEN, which is not set") || !strings.Contains(err.Error(), "flai serve forge github --token-env <NAME>") {
		t.Errorf("an unset variable is refused, naming it and the setting: %v", err)
	}
	env["GITHUB_TOKEN"] = "  \n"
	if _, err := read(); err == nil {
		t.Error("a variable holding only space is refused")
	}
	env["GITHUB_TOKEN"] = token + "\n"
	if got, err := read(); err != nil || got != token {
		t.Errorf("read at the call: %q %v", got, err)
	}
	if !reflect.DeepEqual(asked, []string{"GITHUB_TOKEN", "GITHUB_TOKEN", "GITHUB_TOKEN"}) {
		t.Errorf("read once per call, from GITHUB_TOKEN: %v", asked)
	}
	named, err := c.WithForge(manifest.ForgeGitHub, ForgeHost{TokenEnv: "FLAI_GH_TOKEN"})
	if err != nil {
		t.Fatal(err)
	}
	_, err = named.ForgeTokenFunc(manifest.ForgeGitHub, getenv)()
	if err == nil || !strings.Contains(err.Error(), "FLAI_GH_TOKEN") || strings.Contains(err.Error(), token) {
		t.Errorf("the host's variable is read, not the default's, and its error holds no token: %v", err)
	}
	env["FLAI_GH_TOKEN"] = token
	if got, err := named.ForgeTokenFunc(manifest.ForgeGitHub, getenv)(); err != nil || got != token {
		t.Errorf("the host's variable: %q %v", got, err)
	}
	if _, err := c.ForgeTokenFunc("gitlab", getenv)(); err == nil || !strings.Contains(err.Error(), `flai calls no forge "gitlab"`) {
		t.Errorf("a forge flai does not call is refused: %v", err)
	}
}

// S-0355 (ADR-0131): a harness's guard none and deny_protected round-trip
// through a save and a load, an entry that sets nothing is removed, and a
// guard other than none is refused when set, saved, and loaded, saying what
// sets it.
func TestHarnessGuardAndDenyProtected(t *testing.T) {
	c := Default()
	agent, err := c.Agent.WithHarness("command", HarnessHost{Guard: GuardNone, DenyProtected: true})
	if err != nil {
		t.Fatalf("guard none: %v", err)
	}
	if c.Agent.Harnesses != nil {
		t.Errorf("WithHarness copies the map: %+v", c.Agent.Harnesses)
	}
	c.Agent = agent
	path := filepath.Join(t.TempDir(), "config.json")
	if err := Save(path, c); err != nil {
		t.Fatal(err)
	}
	back, _, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := back.Agent.Harnesses["command"]; !reflect.DeepEqual(got, HarnessHost{Guard: GuardNone, DenyProtected: true}) {
		t.Errorf("round trip: %+v", back.Agent.Harnesses)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `"guard": "none"`) || !strings.Contains(string(data), `"deny_protected": true`) {
		t.Errorf("written as agent.harnesses.command.guard and deny_protected: %s", data)
	}
	if cleared, err := back.Agent.WithHarness("command", HarnessHost{}); err != nil || cleared.Harnesses != nil {
		t.Errorf("an entry that sets nothing is removed: %+v %v", cleared.Harnesses, err)
	}
	want := `agent.harnesses.claude-code.guard is "off"`
	how := `flai serve agent harness claude-code --guard none, or clear it with --guard ""`
	if _, err := back.Agent.WithHarness("claude-code", HarnessHost{Guard: "off"}); err == nil || !strings.Contains(err.Error(), want) || !strings.Contains(err.Error(), how) {
		t.Errorf("a guard other than none is refused when set, saying what sets it: %v", err)
	}
	if _, err := Parse([]byte(`{"agent":{"harnesses":{"claude-code":{"guard":"off"}}}}`)); err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("a guard other than none in the file is refused on load: %v", err)
	}
	bad := back
	bad.Agent.Harnesses = map[string]HarnessHost{"claude-code": {Guard: "off"}}
	if err := Save(path, bad); err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("a guard other than none is refused on save: %v", err)
	}
	if again, _, err := Load(path); err != nil || again.Agent.Harnesses["command"].Guard != GuardNone {
		t.Errorf("a refused save leaves the file: %+v %v", again.Agent.Harnesses, err)
	}
}

// S-0508: the container harness's images, network, and login round-trip
// through a save and a load, the image defaults are shown but not written,
// and an entry that sets only them is kept.
func TestContainerHarnessSettings(t *testing.T) {
	c := Default()
	set := HarnessHost{Images: map[string]string{"claude-code": "registry.example/agent:1"}, Network: "flai-net", Login: "/home/op/.claude"}
	agent, err := c.Agent.WithHarness(ContainerHarness, set)
	if err != nil {
		t.Fatalf("container settings: %v", err)
	}
	c.Agent = agent
	path := filepath.Join(t.TempDir(), "config.json")
	if err := Save(path, c); err != nil {
		t.Fatal(err)
	}
	back, _, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := back.Agent.Harnesses[ContainerHarness]; !reflect.DeepEqual(got, set) {
		t.Errorf("round trip: %+v", back.Agent.Harnesses)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"images": {`, `"claude-code": "registry.example/agent:1"`, `"network": "flai-net"`, `"login": "/home/op/.claude"`} {
		if !strings.Contains(string(data), want) {
			t.Errorf("written as agent.harnesses.container: no %s in %s", want, data)
		}
	}
	if got := back.Agent.Harnesses[ContainerHarness].Image("claude-code"); got != "registry.example/agent:1" {
		t.Errorf("the image set: %q", got)
	}
	var unset HarnessHost
	if got := unset.ShownImages(); !reflect.DeepEqual(got, map[string]string{"claude-code": "flai-agent-claude-code:local"}) {
		t.Errorf("the default image is shown: %v", got)
	}
	if !unset.IsZero() || set.IsZero() || (HarnessHost{Network: "n"}).IsZero() || (HarnessHost{Login: "/l"}).IsZero() {
		t.Error("IsZero is whether an entry sets nothing")
	}
	if strings.Contains(string(data), "flai-agent-") {
		t.Errorf("the default image is not written: %s", data)
	}
	if got := ContainerInners(); !reflect.DeepEqual(got, []string{"claude-code"}) {
		t.Errorf("inner harnesses: %v", got)
	}
}

// S-0508: checkHarnesses refuses an image for a harness flai does not run in
// the container, an empty or malformed image reference, a network that is no
// Docker name, a login that is not absolute, and any of them on a harness
// other than the container, each when set, saved, and loaded, saying what to
// do.
func TestContainerHarnessSettingsRefused(t *testing.T) {
	cases := []struct {
		name string
		h    HarnessHost
		json string
		want []string
	}{
		{ContainerHarness, HarnessHost{Images: map[string]string{"codex": "x:1"}}, `{"images":{"codex":"x:1"}}`,
			[]string{`agent.harnesses.container.images.codex`, `flai runs no harness "codex" inside the container, only claude-code`}},
		{ContainerHarness, HarnessHost{Images: map[string]string{"claude-code": ""}}, `{"images":{"claude-code":""}}`,
			[]string{`agent.harnesses.container.images.claude-code is empty`, `--image claude-code=flai-agent-claude-code:local`}},
		{ContainerHarness, HarnessHost{Images: map[string]string{"claude-code": "-v /:/host"}}, `{"images":{"claude-code":"-v /:/host"}}`,
			[]string{`which is no image reference`}},
		{ContainerHarness, HarnessHost{Network: "--privileged"}, `{"network":"--privileged"}`,
			[]string{`agent.harnesses.container.network is "--privileged"`, `--network ""`}},
		{ContainerHarness, HarnessHost{Login: "~/.claude"}, `{"login":"~/.claude"}`,
			[]string{`agent.harnesses.container.login is "~/.claude", which is not an absolute path`, `--login ~/.claude`}},
		{"claude-code", HarnessHost{Network: "flai-net"}, `{"network":"flai-net"}`,
			[]string{`agent.harnesses.claude-code sets images, network, or login, which only a harness of type container takes`}},
	}
	for _, tc := range cases {
		check := func(how string, err error) {
			t.Helper()
			if err == nil {
				t.Errorf("%s %+v: not refused", how, tc.h)
				return
			}
			for _, w := range tc.want {
				if !strings.Contains(err.Error(), w) {
					t.Errorf("%s %+v: %v, want %q", how, tc.h, err, w)
				}
			}
		}
		_, err := Default().Agent.WithHarness(tc.name, tc.h)
		check("set", err)
		_, err = Parse([]byte(`{"agent":{"harnesses":{"` + tc.name + `":` + tc.json + `}}}`))
		check("loaded", err)
		bad := Default()
		bad.Agent.Harnesses = map[string]HarnessHost{tc.name: tc.h}
		check("saved", Save(filepath.Join(t.TempDir(), "config.json"), bad))
	}
}

// S-0701 (ADR-0289): OutsideFolders takes existing folders given absolute or
// under ~/, cleaned and each once, and refuses a relative path, a missing
// folder, a file, home, ~/.flai and what holds it, and a folder that holds
// the project or that the project holds, each naming the folder and the flag.
func TestOutsideFolders(t *testing.T) {
	home := t.TempDir()
	root := filepath.Join(home, "src", "project")
	other := filepath.Join(home, "src", "other")
	scratch := t.TempDir()
	for _, d := range []string{root, other, filepath.Join(root, "sub"), filepath.Join(home, ".flai", "serve")} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	file := filepath.Join(scratch, "file")
	if err := os.WriteFile(file, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(scratch, "link")
	if err := os.Symlink(root, link); err != nil {
		t.Fatal(err)
	}
	got, err := OutsideFolders("claude-code", []string{"~/src/other", scratch + "/./", other}, home, []string{root})
	if err != nil || !reflect.DeepEqual(got, []string{other, scratch}) {
		t.Errorf("a valid list, absolute, cleaned, and each once: %v %v", got, err)
	}
	for _, tc := range []struct {
		dir, want string
	}{
		{"src/other", `--outside "src/other" is not an absolute path`},
		{"~other", `is not an absolute path`},
		{filepath.Join(scratch, "missing"), "is not an existing folder"},
		{file, "is not an existing folder"},
		{"~", "is your home folder"},
		{home, "is your home folder"},
		{"~/.flai", "flai's own configuration and state"},
		{filepath.Join(home, ".flai", "serve"), "flai's own configuration and state"},
		{filepath.Dir(home), "flai's own configuration and state"},
		{filepath.Join(home, "src"), "holds the project at " + root},
		{root, "holds the project at " + root},
		{filepath.Join(root, "sub"), "is inside the project at " + root},
		{link, "holds the project at " + root},
	} {
		got, err := OutsideFolders("claude-code", []string{other, tc.dir}, home, []string{root})
		if err == nil || got != nil {
			t.Errorf("%s: not refused: %v", tc.dir, got)
			continue
		}
		for _, w := range []string{tc.want, "flai serve agent harness claude-code --outside"} {
			if !strings.Contains(err.Error(), w) {
				t.Errorf("%s: %v, want %q", tc.dir, err, w)
			}
		}
	}
	if got, err := OutsideFolders("claude-code", []string{filepath.Join(home, "src")}, home, nil); err != nil || len(got) != 1 {
		t.Errorf("with no project root, only home and ~/.flai are refused: %v %v", got, err)
	}
}

// S-0701 (ADR-0289): every harness keeps outside folders, round-tripped
// through a save and a load; a relative one is refused when set, saved, or
// loaded from a hand-edited file.
func TestHarnessOutside(t *testing.T) {
	set := HarnessHost{Outside: []string{"/srv/other", "/tmp/scratch"}}
	if set.IsZero() {
		t.Error("an entry that sets only outside is not zero")
	}
	c := Default()
	for _, name := range []string{"claude-code", ContainerHarness, "opencode"} {
		agent, err := c.Agent.WithHarness(name, set)
		if err != nil {
			t.Fatalf("%s takes outside: %v", name, err)
		}
		c.Agent = agent
	}
	path := filepath.Join(t.TempDir(), "config.json")
	if err := Save(path, c); err != nil {
		t.Fatal(err)
	}
	back, _, err := Load(path)
	if err != nil || !reflect.DeepEqual(back.Agent.Harnesses["claude-code"], set) || !reflect.DeepEqual(back.Agent.Harnesses[ContainerHarness], set) {
		t.Errorf("round trip: %+v %v", back.Agent.Harnesses, err)
	}
	want := `agent.harnesses.claude-code.outside holds "src/other", which is not an absolute path`
	bad := HarnessHost{Outside: []string{"/srv/other", "src/other"}}
	if _, err := Default().Agent.WithHarness("claude-code", bad); err == nil || !strings.Contains(err.Error(), want) || !strings.Contains(err.Error(), `--outside ""`) {
		t.Errorf("set: %v", err)
	}
	if _, err := Parse([]byte(`{"agent":{"harnesses":{"claude-code":{"outside":["/srv/other","src/other"]}}}}`)); err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("loaded: %v", err)
	}
	if _, err := Parse([]byte(`{"agent":{"projects":{"/p":{"harnesses":{"claude-code":{"outside":["src/other"]}}}}}}`)); err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("loaded under agent.projects: %v", err)
	}
	c = Default()
	c.Agent.Harnesses = map[string]HarnessHost{"claude-code": bad}
	if err := Save(filepath.Join(t.TempDir(), "config.json"), c); err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("saved: %v", err)
	}
}

// S-0082: checks round-trips as a list of named argument lists, and, like
// agent, stays out of Keys() and unreachable by flai config set.
func TestChecksRoundTrip(t *testing.T) {
	c := Default()
	if len(c.Checks.Commands) != 0 || c.Checks.TimeoutMinutes != 0 {
		t.Fatalf("nothing named by default: %+v", c.Checks)
	}
	c.Checks.Commands = []NamedCommand{{Name: "flai", Command: []string{"scripts/flai-test.sh"}}}
	c.Checks.TimeoutMinutes = 20
	data, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	got, err := Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Checks.Commands) != 1 || got.Checks.Commands[0].Name != "flai" || got.Checks.TimeoutMinutes != 20 {
		t.Errorf("round trip: %+v", got.Checks)
	}
	for _, k := range Keys() {
		if strings.HasPrefix(k, "checks") {
			t.Error("flai config set cannot reach checks: only flai serve checks does")
		}
	}
	if _, err := Default().Set("checks.timeout_minutes", "5"); err == nil {
		t.Error("flai config set refuses the key, at least while nothing is named yet")
	}

	// ADR-0341 §1: each project's entry, by its main checkout, round-trips
	// apart from another's and from the host-wide keys.
	c = Default()
	c.Checks, err = c.Checks.WithProject("/srv/one", ProjectChecks{Commands: []NamedCommand{{Name: "one", Command: []string{"make", "one"}}}, TimeoutMinutes: 30})
	if err != nil {
		t.Fatal(err)
	}
	if c.Checks, err = c.Checks.WithProject("/srv/two", ProjectChecks{TimeoutMinutes: 5}); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "config.json")
	if err := Save(path, c); err != nil {
		t.Fatal(err)
	}
	data, err = os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if got, err = Parse(data); err != nil {
		t.Fatal(err)
	}
	one, two := got.Checks.Project("/srv/one"), got.Checks.Project("/srv/two")
	if len(one.Commands) != 1 || one.Commands[0].Name != "one" || one.TimeoutMinutes != 30 {
		t.Errorf("the first project's entry: %+v", one)
	}
	if len(two.Commands) != 0 || two.TimeoutMinutes != 5 {
		t.Errorf("the second project's entry, apart from the first's: %+v", two)
	}
	if len(got.Checks.Commands) != 0 || got.Checks.TimeoutMinutes != 0 || !got.Checks.Project("/srv/three").IsZero() {
		t.Errorf("no project's entry reaches the host-wide keys or another project: %+v", got.Checks)
	}
	if c.Checks, err = c.Checks.WithProject("/srv/two", ProjectChecks{}); err != nil || len(c.Checks.Projects) != 1 {
		t.Errorf("an entry that sets nothing is removed: %+v %v", c.Checks.Projects, err)
	}

	// A file holding only the host-wide keys, as every host's did before
	// ADR-0341, still parses.
	legacy := `{"checks":{"commands":[{"name":"golden","command":["scripts/golden.sh"]}],"timeout_minutes":25}}`
	if got, err = Parse([]byte(legacy)); err != nil || len(got.Checks.Commands) != 1 || got.Checks.TimeoutMinutes != 25 || got.Checks.Projects != nil {
		t.Errorf("the host-wide keys alone: %+v %v", got.Checks, err)
	}

	// ADR-0341 §4: the host holds a host-wide list while either key is set,
	// and a project's own entry is no host-wide list.
	for _, held := range []struct {
		name string
		c    ChecksConfig
		want bool
	}{
		{"nothing", ChecksConfig{}, false},
		{"a project's own entry alone", ChecksConfig{Projects: map[string]ProjectChecks{"/srv/one": {Commands: []NamedCommand{{Name: "one", Command: []string{"true"}}}, TimeoutMinutes: 5}}}, false},
		{"the host-wide commands", ChecksConfig{Commands: []NamedCommand{{Name: "golden", Command: []string{"true"}}}}, true},
		{"the host-wide timeout alone", ChecksConfig{TimeoutMinutes: 25}, true},
		{"the legacy file", got.Checks, true},
	} {
		if got := held.c.HostWideHeld(); got != held.want {
			t.Errorf("HostWideHeld of %s: %v, want %v", held.name, got, held.want)
		}
	}

	// checks.projects is refused as agent.projects is: a key that is not an
	// absolute path, a name the check-name rule refuses, an empty program,
	// and a negative timeout, by Parse, Save, and WithProject alike.
	for _, bad := range []struct{ json, want string }{
		{`{"checks":{"projects":{"one":{"timeout_minutes":5}}}}`, `checks.projects["one"] is keyed by "one", which is not the absolute path`},
		{`{"checks":{"projects":{"/srv/one":{"commands":[{"name":"` + strings.Repeat("a", 33) + `","command":["true"]}]}}}}`, "which is not a check's name"},
		{`{"checks":{"projects":{"/srv/one":{"commands":[{"name":"x","command":[" "]}]}}}}`, "has an empty program"},
		{`{"checks":{"projects":{"/srv/one":{"timeout_minutes":-1}}}}`, "timeout_minutes is -1"},
	} {
		if _, err := Parse([]byte(bad.json)); err == nil || !strings.Contains(err.Error(), bad.want) {
			t.Errorf("Parse(%s): %v, want %q", bad.json, err, bad.want)
		}
	}
	if _, err := c.Checks.WithProject("relative", ProjectChecks{TimeoutMinutes: 1}); err == nil {
		t.Error("WithProject refuses a root that is not an absolute path")
	}
	bad := Default()
	bad.Checks.Projects = map[string]ProjectChecks{"/srv/one": {TimeoutMinutes: -2}}
	if err := Save(filepath.Join(t.TempDir(), "config.json"), bad); err == nil {
		t.Error("Save refuses what Parse would refuse")
	}
}

// The check-name rule: a letter or digit, then up to 31 more of letters,
// digits, dots, underscores, and hyphens.
func TestCheckName(t *testing.T) {
	t.Parallel()
	for name, want := range map[string]bool{
		"flai": true, "flai.v2_x-y": true, "9": true, strings.Repeat("a", 32): true,
		"": false, "-flai": false, ".x": false, "a b": false, "a/b": false, strings.Repeat("a", 33): false,
	} {
		if got := CheckName.MatchString(name); got != want {
			t.Errorf("CheckName(%q) = %v, want %v", name, got, want)
		}
	}
}

// S-0498 (ADR-0205): the reminder channel is unset and unwritten by default,
// set whole and copied, round-trips through the file, is refused when its URL
// is not http or https or its command is only white space, both by WithNotify
// and when the file is read, and stays out of Keys().
func TestNotify(t *testing.T) {
	c := Default()
	data, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "notify") {
		t.Errorf("unset is not written: %s", data)
	}
	want := Notify{URL: "https://ntfy.example/flai?auth=secret", Command: `curl -s -d @- https://ntfy.sh/flai`}
	set, err := c.WithNotify(want)
	if err != nil {
		t.Fatalf("WithNotify: %v", err)
	}
	if c.Notify != (Notify{}) {
		t.Errorf("WithNotify leaves the receiver alone: %+v", c.Notify)
	}
	path := filepath.Join(t.TempDir(), "config.json")
	if err := Save(path, set); err != nil {
		t.Fatal(err)
	}
	back, _, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if back.Notify != want {
		t.Errorf("round trip: %+v, want %+v", back.Notify, want)
	}
	if file, _ := os.ReadFile(path); !strings.Contains(string(file), `"notify": {`) || !strings.Contains(string(file), `"url": "https://ntfy.example/flai?auth=secret"`) {
		t.Errorf("written as notify.url and notify.command: %s", file)
	}
	cleared := back.WithoutNotify()
	if cleared.Notify != (Notify{}) || back.Notify != want {
		t.Errorf("WithoutNotify clears a copy: %+v, %+v", cleared.Notify, back.Notify)
	}
	if err := Save(path, cleared); err != nil {
		t.Fatal(err)
	}
	if file, _ := os.ReadFile(path); strings.Contains(string(file), "notify") {
		t.Errorf("a cleared channel is not written: %s", file)
	}
	for _, bad := range []struct {
		n    Notify
		want string
	}{
		{Notify{URL: "ftp://x"}, "notify.url's scheme is ftp, and flai posts reminders over http or https alone"},
		{Notify{URL: "ntfy.sh/flai"}, "notify.url names no scheme"},
		{Notify{URL: "https:///flai"}, "notify.url names no host"},
		{Notify{URL: "http://a b/%zz"}, "notify.url is not a URL"},
		{Notify{Command: "  \n"}, "notify.command is empty"},
	} {
		if _, err := c.WithNotify(bad.n); err == nil || !strings.Contains(err.Error(), bad.want) {
			t.Errorf("WithNotify(%+v) is refused, saying %q: %v", bad.n, bad.want, err)
		}
		raw, _ := json.Marshal(map[string]any{"notify": bad.n})
		if _, err := Parse(raw); err == nil || !strings.Contains(err.Error(), bad.want) {
			t.Errorf("Parse of %s is refused, saying %q: %v", raw, bad.want, err)
		}
	}
	if _, err := c.WithNotify(Notify{URL: "ftp://user:secret@x"}); err == nil || strings.Contains(err.Error(), "secret") {
		t.Errorf("a refused URL is not repeated, since it may hold a secret: %v", err)
	}
	for _, k := range Keys() {
		if strings.HasPrefix(k, "notify") {
			t.Error("flai config set cannot reach notify: only flai serve notify does")
		}
	}
}

// S-0506: mcp.bind is the addresses flai host starts each project's MCP
// server on, auto when unset (S-0732); each an IP address or a host name,
// with no port.
func TestMCPBind(t *testing.T) {
	c := Default()
	if got := c.MCPBinds(); !slices.Equal(got, DefaultMCPBinds()) {
		t.Errorf("unset: %q, want %q", got, DefaultMCPBinds())
	}
	if data, _ := json.Marshal(c); strings.Contains(string(data), `"mcp"`) {
		t.Errorf("unset is not written: %s", data)
	}
	for _, good := range []string{"0.0.0.0", "172.17.0.1", "::", "::1", "host.docker.internal", "localhost", " 10.0.0.2 "} {
		set, err := c.WithMCPBind(good)
		if err != nil {
			t.Errorf("WithMCPBind(%q): %v", good, err)
			continue
		}
		if got := set.MCPBinds(); !slices.Equal(got, []string{strings.TrimSpace(good)}) {
			t.Errorf("WithMCPBind(%q) binds %q", good, got)
		}
	}
	if c.MCP.Bind != nil {
		t.Errorf("WithMCPBind leaves the receiver alone: %q", c.MCP.Bind)
	}
	for _, bad := range []string{"", "  ", "127.0.0.1:4243", "[::1]", "[::1]:4243", "http://0.0.0.0", "a b", "-bad.example", "bad..example", "host:port"} {
		if _, err := c.WithMCPBind(bad); err == nil {
			t.Errorf("WithMCPBind(%q) is accepted", bad)
		} else if !strings.Contains(err.Error(), "mcp.bind") {
			t.Errorf("WithMCPBind(%q) does not name the setting: %v", bad, err)
		}
	}
	set, err := c.WithMCPBind("0.0.0.0")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "config.json")
	if err := Save(path, set); err != nil {
		t.Fatal(err)
	}
	back, _, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := back.MCPBinds(); !slices.Equal(got, []string{"0.0.0.0"}) {
		t.Errorf("round trip: %q", got)
	}
	if file, _ := os.ReadFile(path); !strings.Contains(string(file), `"bind": "0.0.0.0"`) || !strings.Contains(string(file), `"mcp": {`) {
		t.Errorf("written as mcp.bind: %s", file)
	}
	if cleared := back.WithoutMCPBind(); !slices.Equal(cleared.MCPBinds(), DefaultMCPBinds()) || !slices.Equal(back.MCPBinds(), []string{"0.0.0.0"}) {
		t.Errorf("WithoutMCPBind clears a copy: %q, %q", cleared.MCPBinds(), back.MCPBinds())
	}
	if _, err := Parse([]byte(`{"mcp":{"bind":"127.0.0.1:4243"}}`)); err == nil || !strings.Contains(err.Error(), "mcp.bind") {
		t.Errorf("a file with a port in mcp.bind is refused: %v", err)
	}
	for _, k := range Keys() {
		if strings.HasPrefix(k, "mcp") {
			t.Error("flai config set cannot reach mcp: only flai serve mcp does")
		}
	}
}

// S-0732: mcp.bind holds one address, written as a string as before, or
// several, written as an array; unset it is auto and not written.
func TestMCPBindsReadAndWrite(t *testing.T) {
	roundTrip := func(t *testing.T, file string) (Config, string) {
		t.Helper()
		cfg, err := Parse([]byte(file))
		if err != nil {
			t.Fatalf("Parse(%s): %v", file, err)
		}
		path := filepath.Join(t.TempDir(), "config.json")
		if err := Save(path, cfg); err != nil {
			t.Fatal(err)
		}
		saved, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return cfg, string(saved)
	}
	t.Run("one address", func(t *testing.T) {
		cfg, saved := roundTrip(t, `{"mcp":{"bind":"172.17.0.1"}}`)
		if got := cfg.MCPBinds(); !slices.Equal(got, []string{"172.17.0.1"}) {
			t.Errorf("MCPBinds() = %q", got)
		}
		if !strings.Contains(saved, `"bind": "172.17.0.1"`) {
			t.Errorf("one address is written back as a string: %s", saved)
		}
	})
	t.Run("several", func(t *testing.T) {
		cfg, saved := roundTrip(t, `{"mcp":{"bind":["127.0.0.1","172.17.0.1"]}}`)
		if got := cfg.MCPBinds(); !slices.Equal(got, []string{"127.0.0.1", "172.17.0.1"}) {
			t.Errorf("MCPBinds() = %q", got)
		}
		if !strings.Contains(saved, "\"bind\": [\n      \"127.0.0.1\",\n      \"172.17.0.1\"\n    ]") {
			t.Errorf("several are written back as an array: %s", saved)
		}
		back, err := Parse([]byte(saved))
		if err != nil || !slices.Equal(back.MCPBinds(), cfg.MCPBinds()) {
			t.Errorf("an array reads back: %q, %v", back.MCPBinds(), err)
		}
	})
	for name, file := range map[string]string{"absent": `{}`, "empty string": `{"mcp":{"bind":""}}`, "empty array": `{"mcp":{"bind":[]}}`, "null": `{"mcp":{"bind":null}}`} {
		t.Run("unset, "+name, func(t *testing.T) {
			cfg, saved := roundTrip(t, file)
			if got := cfg.MCPBinds(); !slices.Equal(got, []string{MCPBindAuto}) {
				t.Errorf("MCPBinds() = %q, want [auto]", got)
			}
			if strings.Contains(saved, `"mcp"`) {
				t.Errorf("unset is not written: %s", saved)
			}
		})
	}
	t.Run("a copy", func(t *testing.T) {
		cfg, _ := roundTrip(t, `{"mcp":{"bind":["10.0.0.5","10.0.0.6"]}}`)
		cfg.MCPBinds()[0] = "changed"
		if cfg.MCP.Bind[0] != "10.0.0.5" {
			t.Errorf("MCPBinds hands out its backing slice: %q", cfg.MCP.Bind)
		}
	})
	for name, file := range map[string]string{
		"port in an array":     `{"mcp":{"bind":["127.0.0.1","10.0.0.5:4243"]}}`,
		"brackets in an array": `{"mcp":{"bind":["[::1]"]}}`,
		"empty in an array":    `{"mcp":{"bind":["127.0.0.1",""]}}`,
		"twice in an array":    `{"mcp":{"bind":["127.0.0.1","127.0.0.1"]}}`,
		"not lower-case auto":  `{"mcp":{"bind":"AUTO"}}`,
		"a number":             `{"mcp":{"bind":4243}}`,
		"numbers in an array":  `{"mcp":{"bind":[4243]}}`,
	} {
		t.Run("refused, "+name, func(t *testing.T) {
			if _, err := Parse([]byte(file)); err == nil || !strings.Contains(err.Error(), "mcp.bind") {
				t.Errorf("Parse(%s) is not refused naming mcp.bind: %v", file, err)
			}
		})
	}
}

// S-0732: WithMCPBind takes several addresses, auto among them, dropping
// exact duplicates in first order and refusing a bad entry by name.
func TestWithMCPBindSeveral(t *testing.T) {
	c := Default()
	for _, tc := range []struct {
		in   []string
		want []string
	}{
		{[]string{"127.0.0.1", " 172.17.0.1 "}, []string{"127.0.0.1", "172.17.0.1"}},
		{[]string{MCPBindAuto}, []string{MCPBindAuto}},
		{[]string{MCPBindAuto, "10.0.0.5"}, []string{MCPBindAuto, "10.0.0.5"}},
		{[]string{"10.0.0.5", "127.0.0.1", "10.0.0.5", " 127.0.0.1"}, []string{"10.0.0.5", "127.0.0.1"}},
	} {
		set, err := c.WithMCPBind(tc.in...)
		if err != nil {
			t.Errorf("WithMCPBind(%q): %v", tc.in, err)
			continue
		}
		if got := set.MCPBinds(); !slices.Equal(got, tc.want) {
			t.Errorf("WithMCPBind(%q) binds %q, want %q", tc.in, got, tc.want)
		}
	}
	for _, tc := range []struct {
		in   []string
		name string
	}{
		{nil, "flai serve mcp clear"},
		{[]string{"127.0.0.1", " "}, "flai serve mcp clear"},
		{[]string{"127.0.0.1", "10.0.0.5:4243"}, "10.0.0.5:4243"},
		{[]string{MCPBindAuto, "[::1]"}, "[::1]"},
		{[]string{"Auto"}, "Auto"},
	} {
		if _, err := c.WithMCPBind(tc.in...); err == nil {
			t.Errorf("WithMCPBind(%q) is accepted", tc.in)
		} else if !strings.Contains(err.Error(), "mcp.bind") || !strings.Contains(err.Error(), tc.name) {
			t.Errorf("WithMCPBind(%q) does not name mcp.bind and %q: %v", tc.in, tc.name, err)
		}
	}
	if c.MCP.Bind != nil {
		t.Errorf("WithMCPBind leaves the receiver alone: %q", c.MCP.Bind)
	}
}

// S-0587, ADR-0261: a project's own command, name, and harness entries are
// read over the host-wide ones, each harness entry replacing that harness's
// whole; another project, and a configuration without projects, read the
// host-wide ones as before; the entry round-trips through a save and a load
// as agent.projects; an entry, or a harness entry, that sets nothing is
// removed; and a root that is not absolute, an empty program, and a harness
// entry checkHarnesses refuses are refused, naming the project.
func TestAgentSettingsPerProject(t *testing.T) {
	a, b := filepath.Join(t.TempDir(), "a"), filepath.Join(t.TempDir(), "b")
	args := []string{"--permission-mode", "acceptEdits"}
	host := AgentStart{Command: []string{"run-agent", "{story}"}, Name: "builder",
		Harnesses: map[string]HarnessHost{"claude-code": {Program: "/usr/bin/claude", Args: &args}, "command": {Guard: GuardNone}}}
	if got := host.ForProject(a); !reflect.DeepEqual(got, host) {
		t.Errorf("with no entry a project reads the host-wide settings: %+v", got)
	}
	own := ProjectAgent{Command: []string{"other-agent"}, Harnesses: map[string]HarnessHost{"claude-code": {Program: "/opt/claude"}}}
	set, err := host.WithProject(a, own)
	if err != nil {
		t.Fatal(err)
	}
	if host.Projects != nil {
		t.Errorf("WithProject copies the map: %+v", host.Projects)
	}
	got := set.ForProject(a)
	if !reflect.DeepEqual(got.Command, []string{"other-agent"}) || got.Name != "builder" || got.Projects != nil {
		t.Errorf("the project's command over the host-wide name: %+v", got)
	}
	if h := got.Harnesses["claude-code"]; h.Program != "/opt/claude" || h.Args != nil {
		t.Errorf("the project's harness entry replaces the host-wide one whole: %+v", h)
	}
	if got.Harnesses["command"].Guard != GuardNone {
		t.Errorf("a harness the project does not set reads the host-wide entry: %+v", got.Harnesses)
	}
	if set.Harnesses["claude-code"].Program != "/usr/bin/claude" {
		t.Errorf("ForProject copies the host-wide map: %+v", set.Harnesses)
	}
	if other := set.ForProject(b); !reflect.DeepEqual(other.Command, host.Command) || other.Harnesses["claude-code"].Program != "/usr/bin/claude" {
		t.Errorf("another project is unchanged: %+v", other)
	}
	c := Default()
	c.Agent = set
	path := filepath.Join(t.TempDir(), "config.json")
	if err := Save(path, c); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `"projects": {`) || !strings.Contains(string(data), `"other-agent"`) {
		t.Errorf("written as agent.projects: %s", data)
	}
	back, _, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(back.Agent.Projects, set.Projects) {
		t.Errorf("round trip: %+v", back.Agent.Projects)
	}
	empty, err := set.WithProject(a, ProjectAgent{Harnesses: map[string]HarnessHost{"claude-code": {}}})
	if err != nil || empty.Projects != nil {
		t.Errorf("an entry whose harness entries set nothing is removed: %+v %v", empty.Projects, err)
	}
	if old, err := Parse([]byte(`{"agent":{"command":["run-agent"],"name":"builder"}}`)); err != nil || old.Agent.ForProject(a).Name != "builder" || len(old.Agent.ForProject(b).Command) != 1 {
		t.Errorf("a configuration without projects applies to every project: %+v %v", old.Agent, err)
	}
	for _, c := range []struct {
		root string
		p    ProjectAgent
		want string
	}{
		{"relative/path", ProjectAgent{Name: "x"}, `agent.projects["relative/path"] is keyed by "relative/path", which is not the absolute path`},
		{AllProjects, ProjectAgent{Name: "x"}, "which is not the absolute path of a project's main checkout"},
		{a, ProjectAgent{Command: []string{" ", "x"}}, "command has an empty program: set it with flai serve agent set --project " + a},
		{a, ProjectAgent{Harnesses: map[string]HarnessHost{"claude-code": {Guard: "off"}}}, `agent.projects["` + a + `"]: agent.harnesses.claude-code.guard is "off"`},
	} {
		if _, err := host.WithProject(c.root, c.p); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%q %+v: %v, want %q", c.root, c.p, err, c.want)
		}
	}
	if _, err := Parse([]byte(`{"agent":{"projects":{"relative":{"name":"x"}}}}`)); err == nil || !strings.Contains(err.Error(), "not the absolute path") {
		t.Errorf("a project keyed by a relative path is refused on load: %v", err)
	}
	bad := c
	bad.Agent.Projects = map[string]ProjectAgent{"relative": {Name: "x"}}
	if err := Save(path, bad); err == nil || !strings.Contains(err.Error(), "not the absolute path") {
		t.Errorf("and on save: %v", err)
	}
}

// TestProjectImageSettings: the operator's build command and the automatic
// image job's switch are kept per project under agent.projects.<root>.image
// (ADR-0295 point 7): absent, the command is nil and the job on; set, they
// round-trip through a save and a load and apply to that project alone; an
// entry holding only them is kept and one cleared of them is removed; an
// empty program and a NUL byte are refused, naming the key and the command
// that sets it; and a configuration that names neither round-trips byte for
// byte.
func TestProjectImageSettings(t *testing.T) {
	a, b := filepath.Join(t.TempDir(), "a"), filepath.Join(t.TempDir(), "b")
	var host AgentStart
	if host.ImageCommand(a) != nil || !host.AutoImage(a) {
		t.Errorf("absent: no command and the job on: %v %v", host.ImageCommand(a), host.AutoImage(a))
	}
	off := false
	set, err := host.WithProject(a, ProjectAgent{Image: ProjectImage{Command: []string{"scripts/agent-image.sh", "--layer"}, Auto: &off}})
	if err != nil {
		t.Fatal(err)
	}
	if got := set.ImageCommand(a); !reflect.DeepEqual(got, []string{"scripts/agent-image.sh", "--layer"}) || set.AutoImage(a) {
		t.Errorf("set: %v %v", got, set.AutoImage(a))
	}
	set.ImageCommand(a)[0] = "changed"
	if set.Projects[a].Image.Command[0] != "scripts/agent-image.sh" {
		t.Errorf("ImageCommand copies: %v", set.Projects[a].Image.Command)
	}
	if set.ImageCommand(b) != nil || !set.AutoImage(b) {
		t.Errorf("another project is unchanged: %v %v", set.ImageCommand(b), set.AutoImage(b))
	}
	c := Default()
	c.Agent = set
	path := filepath.Join(t.TempDir(), "config.json")
	if err := Save(path, c); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `"image": {`) || !strings.Contains(string(data), `"auto": false`) {
		t.Errorf("written as agent.projects.<root>.image: %s", data)
	}
	back, _, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(back.Agent.Projects, set.Projects) {
		t.Errorf("round trip: %+v", back.Agent.Projects)
	}
	cleared, err := set.WithProject(a, ProjectAgent{})
	if err != nil || cleared.Projects != nil {
		t.Errorf("an entry cleared of its image settings is removed: %+v %v", cleared.Projects, err)
	}
	for _, c := range []struct {
		cmd  []string
		want string
	}{
		{[]string{" ", "x"}, `agent.projects["` + a + `"].image.command has an empty program: set it with flai serve agent image command --project ` + a},
		{[]string{"build", "a\x00b"}, `agent.projects["` + a + `"].image.command has a word holding a NUL byte`},
	} {
		if _, err := host.WithProject(a, ProjectAgent{Image: ProjectImage{Command: c.cmd}}); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%q: %v, want %q", c.cmd, err, c.want)
		}
	}
	plain := Default()
	plain.Agent, err = AgentStart{}.WithProject(a, ProjectAgent{Name: "builder"})
	if err != nil {
		t.Fatal(err)
	}
	if err := Save(path, plain); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(before), `"image": {`) {
		t.Errorf("an entry with no image settings writes none: %s", before)
	}
	again, _, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := Save(path, again); err != nil {
		t.Fatal(err)
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(after) != string(before) {
		t.Errorf("a configuration naming neither round-trips unchanged:\n%s\n---\n%s", before, after)
	}
}

// ADR-0367 § 1: a configuration an older flai wrote, keyed by type
// host-wide and per project, loads unchanged and lists as harnesses of the
// same names and types, enabled, after Claude Code (Default), which reads the
// host-wide claude-code entry.
func TestTypeKeyedHarnessesListByName(t *testing.T) {
	root := filepath.Join(t.TempDir(), "p")
	old := `{"agent":{"harnesses":{"claude-code":{"program":"/usr/bin/claude"},"command":{"guard":"none"}},` +
		`"projects":{"` + root + `":{"harnesses":{"opencode":{"program":"/opt/opencode"},"command":{"deny_protected":true}}}}}}`
	c, err := Parse([]byte(old))
	if err != nil {
		t.Fatalf("an older type-keyed configuration loads: %v", err)
	}
	type row struct {
		name, typ, from string
		on, isDefault   bool
		program         string
	}
	list := func(root string) []row {
		var out []row
		for _, h := range c.Agent.ProjectHarnesses(root) {
			out = append(out, row{h.Name, h.Type, h.From, h.Enabled, h.Default, h.Program})
		}
		return out
	}
	for _, tc := range []struct {
		root string
		want []row
	}{
		{root, []row{
			{DefaultHarness, "claude-code", FromEveryProject, true, true, "/usr/bin/claude"},
			{"command", "command", FromProject, true, false, ""},
			{"opencode", "opencode", FromProject, true, false, "/opt/opencode"},
		}},
		{"", []row{
			{DefaultHarness, "claude-code", FromEveryProject, true, true, "/usr/bin/claude"},
			{"command", "command", FromEveryProject, true, false, ""},
		}},
	} {
		if got := list(tc.root); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("root %q:\n got %+v\nwant %+v", tc.root, got, tc.want)
		}
	}
	if h, ok := c.Agent.ProjectHarness(root, "command"); !ok || !h.DenyProtected || h.Guard != "" {
		t.Errorf("the project's entry replaces the host-wide one whole: %+v %v", h, ok)
	}
	if _, ok := c.Agent.ProjectHarness(root, "claude-code"); ok {
		t.Error("the host-wide claude-code entry is listed as the default, not under its own name")
	}
	if got := Default().Agent.ProjectHarnesses(root); len(got) != 1 || got[0].Name != DefaultHarness || got[0].From != FromDefault || !got[0].Enabled || got[0].Type != DefaultHarnessType {
		t.Errorf("with no entries, the default alone, from the adapter's defaults: %+v", got)
	}
	data, err := json.Marshal(c.Agent)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), `"type"`) || strings.Contains(string(data), `"enabled"`) {
		t.Errorf("nothing is migrated: %s", data)
	}
}

// ADR-0367 § 2: a project's own Claude Code (Default) entry replaces the
// host-wide claude-code entry whole in its list, other projects keep reading
// the host-wide one, and a project's entry of a host-wide name replaces it.
// The list is a copy.
func TestDefaultHarnessProjectOverride(t *testing.T) {
	a, b := filepath.Join(t.TempDir(), "a"), filepath.Join(t.TempDir(), "b")
	args := []string{"--model", "opus"}
	host := AgentStart{Harnesses: map[string]HarnessHost{
		"claude-code": {Program: "/usr/bin/claude", Args: &args},
		"fast":        {Type: "claude-code", Program: "/usr/bin/claude-fast"},
	}}
	off := false
	set, err := host.WithProject(a, ProjectAgent{Harnesses: map[string]HarnessHost{
		DefaultHarness:       {Program: "/opt/claude", Enabled: &off},
		"Claude Code (fast)": {Type: "claude-code", Outside: []string{"/srv"}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	got := set.ProjectHarnesses(a)
	var names []string
	for _, h := range got {
		names = append(names, h.Name)
	}
	if want := []string{DefaultHarness, "Claude Code (fast)", "fast"}; !slices.Equal(names, want) {
		t.Fatalf("the default first, then the rest by name: %v", names)
	}
	d := got[0]
	if !d.Default || d.From != FromProject || d.Program != "/opt/claude" || d.Args != nil || d.Enabled || d.Type != "claude-code" {
		t.Errorf("the project's default replaces the host-wide claude-code entry whole: %+v", d)
	}
	if got[1].From != FromProject || got[1].Type != "claude-code" || !got[1].Enabled || got[2].From != FromEveryProject || got[2].Program != "/usr/bin/claude-fast" {
		t.Errorf("the project's own and the host-wide entries: %+v", got[1:])
	}
	if other := set.ProjectHarnesses(b)[0]; other.From != FromEveryProject || other.Program != "/usr/bin/claude" || !other.Enabled {
		t.Errorf("another project reads the host-wide default: %+v", other)
	}
	listed := set.ProjectHarnesses(b)[0]
	(*listed.Args)[0] = "changed"
	if (*set.Harnesses["claude-code"].Args)[0] != "--model" {
		t.Error("the list shares the configuration's arguments")
	}
	got[1].Outside[0] = "/changed"
	if set.Projects[a].Harnesses["Claude Code (fast)"].Outside[0] != "/srv" {
		t.Error("the list shares the configuration's folders")
	}
	data, err := json.Marshal(d)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"name":"Claude Code (Default)"`, `"type":"claude-code"`, `"enabled":false`, `"default":true`, `"from":"project"`, `"program":"/opt/claude"`} {
		if !strings.Contains(string(data), want) {
			t.Errorf("listed as JSON with its settings inline: no %s in %s", want, data)
		}
	}
	if strings.Count(string(data), `"type"`) != 1 || strings.Count(string(data), `"enabled"`) != 1 {
		t.Errorf("type and enabled once: %s", data)
	}
}

// ADR-0372 § 2: an agent's harness name resolves to the project's harness of
// that name; claude-code, when the project lists none of that name, to
// Claude Code (Default); another adapter type to a harness of its own type
// with the adapter's defaults; and any other name to nothing.
func TestResolveHarness(t *testing.T) {
	a := filepath.Join(t.TempDir(), "a")
	off := false
	set, err := AgentStart{Harnesses: map[string]HarnessHost{"claude-code": {Program: "/usr/bin/claude"}}}.WithProject(a, ProjectAgent{Harnesses: map[string]HarnessHost{
		"Claude Code (fast)": {Type: "claude-code", Program: "/opt/fast", Enabled: &off},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if h, ok := set.ResolveHarness(a, "Claude Code (fast)"); !ok || h.Name != "Claude Code (fast)" || h.Type != "claude-code" || h.Enabled || h.Program != "/opt/fast" {
		t.Errorf("a listed name: %+v %v", h, ok)
	}
	if h, ok := set.ResolveHarness(a, "claude-code"); !ok || h.Name != DefaultHarness || !h.Default || h.Program != "/usr/bin/claude" {
		t.Errorf("claude-code reads Claude Code (Default): %+v %v", h, ok)
	}
	if h, ok := set.ResolveHarness(a, DefaultHarness); !ok || h.Name != DefaultHarness {
		t.Errorf("the default by its name: %+v %v", h, ok)
	}
	if h, ok := set.ResolveHarness(a, "opencode"); !ok || h.Name != "opencode" || h.Type != "opencode" || !h.Enabled || h.From != FromDefault {
		t.Errorf("an adapter type the list lacks: %+v %v", h, ok)
	}
	if h, ok := set.ResolveHarness(a, "meclod"); ok {
		t.Errorf("an unlisted name resolved: %+v", h)
	}
}

// I-0470, ADR-0372 § 2: ContainerImages resolves a named harness of type
// container to its own images, the literal container to the project's entry
// of that name, else the host-wide one, else none, and a harness of another
// type or a name that does not resolve to no container.
func TestContainerImages(t *testing.T) {
	a := filepath.Join(t.TempDir(), "a")
	b := filepath.Join(t.TempDir(), "b")
	set, err := AgentStart{Harnesses: map[string]HarnessHost{
		ContainerHarness: {Images: map[string]string{"claude-code": "wide:1"}},
	}}.WithProject(a, ProjectAgent{Harnesses: map[string]HarnessHost{
		"Sandbox":          {Type: ContainerHarness, Images: map[string]string{"claude-code": "sandbox:1"}},
		"Claude Code (me)": {Type: "claude-code"},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if set, err = set.WithProject(b, ProjectAgent{Harnesses: map[string]HarnessHost{
		ContainerHarness: {Images: map[string]string{"claude-code": "own:1"}},
	}}); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		root, name string
		want       map[string]string
		container  bool
	}{
		{a, "Sandbox", map[string]string{"claude-code": "sandbox:1"}, true},
		{a, ContainerHarness, map[string]string{"claude-code": "wide:1"}, true},
		{b, ContainerHarness, map[string]string{"claude-code": "own:1"}, true},
		{b, "Sandbox", nil, false},
		{a, "Claude Code (me)", nil, false},
		{a, "claude-code", nil, false},
		{a, "meclod", nil, false},
	} {
		got, container := set.ContainerImages(c.root, c.name)
		if container != c.container || !reflect.DeepEqual(got, c.want) {
			t.Errorf("ContainerImages(%s, %q) = %v %v, want %v %v", filepath.Base(c.root), c.name, got, container, c.want, c.container)
		}
	}
	if got, container := (AgentStart{}).ContainerImages(a, ContainerHarness); !container || got != nil {
		t.Errorf("container with no entry = %v %v, want no images and a container", got, container)
	}
	got, _ := set.ContainerImages(a, "Sandbox")
	got["claude-code"] = "changed"
	if again, _ := set.ContainerImages(a, "Sandbox"); again["claude-code"] != "sandbox:1" {
		t.Errorf("changing the images changed the entry's: %v", again)
	}
}

// ADR-0367 § 1: a named harness with a type and enabled false round-trips
// through a save and a load; enabled true is written as nothing, and an entry
// that sets only a type or only enabled false is kept.
func TestNamedHarnessRoundTrip(t *testing.T) {
	root := filepath.Join(t.TempDir(), "p")
	off, on := false, true
	if (HarnessHost{Type: "opencode"}).IsZero() || (HarnessHost{Enabled: &off}).IsZero() {
		t.Error("an entry setting only a type or only enabled sets something")
	}
	c := Default()
	agent, err := c.Agent.WithHarness("Claude Code (fast)", HarnessHost{Type: "claude-code", Enabled: &off})
	if err != nil {
		t.Fatal(err)
	}
	if agent, err = agent.WithProject(root, ProjectAgent{Harnesses: map[string]HarnessHost{"mine": {Type: "opencode"}, "lit": {Type: "command", Enabled: &on}}}); err != nil {
		t.Fatal(err)
	}
	if e := agent.Projects[root].Harnesses["lit"].Enabled; e != nil {
		t.Errorf("enabled true is written as nothing: %v", *e)
	}
	c.Agent = agent
	path := filepath.Join(t.TempDir(), "config.json")
	if err := Save(path, c); err != nil {
		t.Fatal(err)
	}
	back, _, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(back.Agent.Harnesses, c.Agent.Harnesses) || !reflect.DeepEqual(back.Agent.Projects, c.Agent.Projects) {
		t.Errorf("round trip: %+v %+v", back.Agent.Harnesses, back.Agent.Projects)
	}
	h, ok := back.Agent.ProjectHarness(root, "Claude Code (fast)")
	if !ok || h.Type != "claude-code" || h.Enabled || h.IsEnabled() || h.From != FromEveryProject {
		t.Errorf("listed off: %+v %v", h, ok)
	}
	if h, ok := back.Agent.ProjectHarness(root, "mine"); !ok || h.Type != "opencode" || !h.Enabled {
		t.Errorf("listed on: %+v %v", h, ok)
	}
	if cleared, err := back.Agent.WithHarness("Claude Code (fast)", HarnessHost{Type: "", Enabled: &on}); err == nil {
		t.Errorf("an entry of no adapter's name that drops its type is refused: %+v", cleared.Harnesses)
	}
	for name, want := range map[string]string{"claude-code": "claude-code", DefaultHarness: "claude-code", "x": "x"} {
		if got := (HarnessHost{}).TypeFor(name); got != want {
			t.Errorf("TypeFor(%q) = %q, want %q", name, got, want)
		}
	}
	if got := (HarnessHost{Type: "container"}).TypeFor("box"); got != "container" {
		t.Errorf("a set type: %q", got)
	}
}

// ADR-0367 § 1: a bad name, a type no adapter has, no type on a name that is
// no adapter's, a type that differs from the adapter an entry's name names,
// container settings on a harness whose type is not container, and a
// host-wide Claude Code (Default) are refused when set, loaded, and saved,
// host-wide and per project, each saying what fixes it; container settings
// on a named harness of type container are taken.
func TestNamedHarnessRefused(t *testing.T) {
	root := filepath.Join(t.TempDir(), "p")
	cases := []struct {
		name     string
		h        HarnessHost
		json     string
		projects bool // also refused under agent.projects
		want     []string
	}{
		{"", HarnessHost{Type: "command"}, `{"type":"command"}`, true, []string{`harness name "" is empty`, "1 to 64 characters", "rename it in the configuration file"}},
		{" lead", HarnessHost{Type: "command"}, `{"type":"command"}`, true, []string{`harness name " lead" starts or ends with a space`}},
		{"trail ", HarnessHost{Type: "command"}, `{"type":"command"}`, true, []string{`starts or ends with a space`}},
		{"-x", HarnessHost{Type: "command"}, `{"type":"command"}`, true, []string{`starts with "-"`}},
		{"tab\there", HarnessHost{Type: "command"}, `{"type":"command"}`, true, []string{`holds a control character`}},
		{strings.Repeat("é", 65), HarnessHost{Type: "command"}, `{"type":"command"}`, true, []string{`is 65 characters long`}},
		{"fast", HarnessHost{Type: "codex"}, `{"type":"codex"}`, true, []string{`agent.harnesses.fast.type is "codex", which no adapter is`, "claude-code, command, container, opencode"}},
		{"Claude Code (fast)", HarnessHost{Program: "/c"}, `{"program":"/c"}`, true, []string{`agent.harnesses.Claude Code (fast) names no type`, `add "type"`, `flai serve agent harness 'Claude Code (fast)' --add --type <type>`}},
		{"opencode", HarnessHost{Type: "claude-code"}, `{"type":"claude-code"}`, true, []string{`agent.harnesses.opencode.type is "claude-code", but the harness named opencode runs opencode`, `remove "type"`}},
		{DefaultHarness, HarnessHost{Type: "command"}, `{"type":"command"}`, true, []string{`agent.harnesses.Claude Code (Default)`}},
		{"fast", HarnessHost{Type: "claude-code", Network: "flai-net"}, `{"type":"claude-code","network":"flai-net"}`, true, []string{`agent.harnesses.fast sets images, network, or login, which only a harness of type container takes`}},
		{"box", HarnessHost{Type: "container", Login: "rel"}, `{"type":"container","login":"rel"}`, true, []string{`agent.harnesses.box.login is "rel"`, `flai serve agent harness box --login`}},
		{DefaultHarness, HarnessHost{Program: "/c"}, `{"program":"/c"}`, false, []string{`every project's Claude Code (Default) reads the host-wide agent.harnesses.claude-code`}},
	}
	for _, tc := range cases {
		check := func(how string, err error) {
			t.Helper()
			if err == nil {
				t.Errorf("%s %q %+v: not refused", how, tc.name, tc.h)
				return
			}
			for _, w := range tc.want {
				if !strings.Contains(err.Error(), w) {
					t.Errorf("%s %q: %v, want %q", how, tc.name, err, w)
				}
			}
		}
		key, err := json.Marshal(tc.name)
		if err != nil {
			t.Fatal(err)
		}
		_, err = Default().Agent.WithHarness(tc.name, tc.h)
		check("set", err)
		_, err = Parse([]byte(`{"agent":{"harnesses":{` + string(key) + `:` + tc.json + `}}}`))
		check("loaded", err)
		bad := Default()
		bad.Agent.Harnesses = map[string]HarnessHost{tc.name: tc.h}
		check("saved", Save(filepath.Join(t.TempDir(), "config.json"), bad))
		_, err = Default().Agent.WithProject(root, ProjectAgent{Harnesses: map[string]HarnessHost{tc.name: tc.h}})
		if tc.projects {
			check("set for a project", err)
			_, err = Parse([]byte(`{"agent":{"projects":{"` + root + `":{"harnesses":{` + string(key) + `:` + tc.json + `}}}}}`))
			check("loaded for a project", err)
		} else if err != nil {
			t.Errorf("a project's own %q is taken: %v", tc.name, err)
		}
	}
	if _, err := Default().Agent.WithProject(root, ProjectAgent{Harnesses: map[string]HarnessHost{DefaultHarness: {Type: "command"}}}); err == nil || !strings.Contains(err.Error(), `the harness named Claude Code (Default) runs claude-code`) {
		t.Errorf("a project's default of another type: %v", err)
	}
	box := HarnessHost{Type: "container", Images: map[string]string{"claude-code": "registry.example/agent:1"}, Network: "flai-net", Login: "/home/op/.claude"}
	if _, err := Default().Agent.WithHarness("Box (ci)", box); err != nil {
		t.Errorf("container settings on a named harness of type container: %v", err)
	}
	if _, err := Default().Agent.WithProject(root, ProjectAgent{Harnesses: map[string]HarnessHost{"Box (ci)": box}}); err != nil {
		t.Errorf("and for a project: %v", err)
	}
	for _, name := range []string{"Claude Code (fast)", "add", "a", strings.Repeat("x", 64), "ünï cödé"} {
		if err := CheckHarnessName(name); err != nil {
			t.Errorf("%q is taken: %v", name, err)
		}
	}
}

// ADR-0367 § 3: a project's claude-code agents read its Claude Code
// (Default) entry when it sets no claude-code entry of its own, and its own
// claude-code entry when it sets both.
func TestForProjectReadsTheProjectsDefault(t *testing.T) {
	a, b := filepath.Join(t.TempDir(), "a"), filepath.Join(t.TempDir(), "b")
	host := AgentStart{Harnesses: map[string]HarnessHost{"claude-code": {Program: "/usr/bin/claude"}}}
	set, err := host.WithProject(a, ProjectAgent{Harnesses: map[string]HarnessHost{DefaultHarness: {Program: "/opt/default"}}})
	if err != nil {
		t.Fatal(err)
	}
	if set, err = set.WithProject(b, ProjectAgent{Harnesses: map[string]HarnessHost{DefaultHarness: {Program: "/opt/default"}, "claude-code": {Program: "/opt/own"}}}); err != nil {
		t.Fatal(err)
	}
	if got := set.ForProject(a).Harnesses["claude-code"]; got.Program != "/opt/default" {
		t.Errorf("the project's default, with no claude-code entry: %+v", got)
	}
	if got := set.ForProject(b).Harnesses["claude-code"]; got.Program != "/opt/own" {
		t.Errorf("the project's own claude-code entry over its default: %+v", got)
	}
	if got := set.ForProject(filepath.Join(t.TempDir(), "c")).Harnesses["claude-code"]; got.Program != "/usr/bin/claude" {
		t.Errorf("another project reads the host-wide entry: %+v", got)
	}
	if set.Harnesses["claude-code"].Program != "/usr/bin/claude" {
		t.Errorf("ForProject leaves the host-wide map: %+v", set.Harnesses)
	}
}

// ADR-0369 § 1: a named harness of any type, host-wide or a project's,
// carries a provider that round-trips through a save and a load; an entry
// setting only provider fields sets something and is kept, and the
// project's entry replaces the host-wide one whole. Provider is nil without
// a base_url and a copy with one.
func TestHarnessProvider(t *testing.T) {
	root := filepath.Join(t.TempDir(), "p")
	gateway := HarnessHost{Type: "claude-code", API: manifest.APIAnthropicMessages, BaseURL: "https://litellm.example.com", KeyEnv: "LITELLM_API_KEY",
		SpendKeyEnv: "LITELLM_MASTER_KEY", Models: map[string]string{"opus": "anthropic/claude-opus-5-5"}}
	for _, h := range []HarnessHost{{API: "openai-chat"}, {BaseURL: "https://x.example"}, {KeyEnv: "K"}, {SpendKeyEnv: "K"}, {Models: map[string]string{"opus": "o"}}} {
		if h.IsZero() {
			t.Errorf("an entry setting only %+v sets something", h)
		}
	}
	c := Default()
	agent, err := c.Agent.WithHarness("Claude Code (gateway)", gateway)
	if err != nil {
		t.Fatal(err)
	}
	own := HarnessHost{Type: "opencode", API: manifest.APIOpenAIChat, BaseURL: "http://127.0.0.1:4000", KeyEnv: "LOCAL_KEY"}
	if agent, err = agent.WithProject(root, ProjectAgent{Harnesses: map[string]HarnessHost{
		"Claude Code (gateway)": own,
		DefaultHarness:          {API: manifest.APIAnthropicMessages, BaseURL: "https://gw.example", KeyEnv: "GW_KEY"},
	}}); err != nil {
		t.Fatal(err)
	}
	if agent, err = agent.WithHarness("cmd", HarnessHost{Type: "command", Program: "/bin/agent", API: manifest.APIOpenAIResponses, BaseURL: "https://x.example", KeyEnv: "X_KEY"}); err != nil {
		t.Errorf("a command harness takes a provider: %v", err)
	}
	c.Agent = agent
	path := filepath.Join(t.TempDir(), "config.json")
	if err := Save(path, c); err != nil {
		t.Fatal(err)
	}
	back, _, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(back.Agent, c.Agent) {
		t.Errorf("round trip: %+v", back.Agent)
	}
	p := back.Agent.Harnesses["Claude Code (gateway)"].Provider()
	want := &manifest.Provider{API: gateway.API, BaseURL: gateway.BaseURL, KeyEnv: gateway.KeyEnv, SpendKeyEnv: gateway.SpendKeyEnv, Models: gateway.Models}
	if !reflect.DeepEqual(p, want) {
		t.Errorf("provider: %+v, want %+v", p, want)
	}
	p.Models["opus"] = "changed"
	if back.Agent.Harnesses["Claude Code (gateway)"].Models["opus"] != "anthropic/claude-opus-5-5" {
		t.Error("Provider shares the entry's models")
	}
	if p := (HarnessHost{Type: "claude-code", Program: "/c"}).Provider(); p != nil {
		t.Errorf("no base_url, no provider: %+v", p)
	}
	mine := back.Agent.ForProject(root)
	if got := mine.Harnesses["Claude Code (gateway)"]; !reflect.DeepEqual(got, own) {
		t.Errorf("the project's entry replaces the host-wide one whole: %+v", got)
	}
	if got := mine.Harnesses[DefaultHarnessType].Provider(); got == nil || got.BaseURL != "https://gw.example" {
		t.Errorf("the project's default carries its provider to its claude-code agents: %+v", got)
	}
	if h, ok := back.Agent.ProjectHarness(root, DefaultHarness); !ok || h.KeyEnv != "GW_KEY" || h.Provider() == nil {
		t.Errorf("listed with its provider: %+v", h)
	}
}

// ADR-0369 § 1: a harness's provider is checked as ADR-0129 checked a
// provider: api, base_url, and key_env together, spend_key_env and models
// only with them, a known api, an http or https URL without a user or
// password, variable names that are names and never the key; refused when
// set, loaded, and for a project, each naming the key and the flag that
// fixes it.
func TestHarnessProviderRefused(t *testing.T) {
	root := filepath.Join(t.TempDir(), "p")
	const pasted = "sk-0123456789 abc"
	whole := HarnessHost{Type: "claude-code", API: manifest.APIAnthropicMessages, BaseURL: "https://gw.example", KeyEnv: "GW_KEY"}
	with := func(f func(*HarnessHost)) HarnessHost { h := whole; f(&h); return h }
	cases := []struct {
		h    HarnessHost
		want []string
	}{
		{with(func(h *HarnessHost) { h.KeyEnv = "" }), []string{"agent.harnesses.gw has no key_env; set it with flai serve agent harness gw --key-env <key_env>"}},
		{with(func(h *HarnessHost) { h.API = "" }), []string{"agent.harnesses.gw has no api; set it with flai serve agent harness gw --api"}},
		{HarnessHost{Type: "opencode", SpendKeyEnv: "SPEND"}, []string{"agent.harnesses.gw has no api", "has no base_url", "has no key_env"}},
		{HarnessHost{Type: "opencode", Models: map[string]string{"opus": "o"}}, []string{"agent.harnesses.gw has no base_url"}},
		{with(func(h *HarnessHost) { h.API = "grpc" }), []string{`agent.harnesses.gw.api "grpc" is not an API flai speaks`}},
		{with(func(h *HarnessHost) { h.BaseURL = "gw.example" }), []string{`agent.harnesses.gw.base_url "gw.example" is not an absolute http or https URL`}},
		{with(func(h *HarnessHost) { h.BaseURL = "https://me:pw@gw.example" }), []string{"agent.harnesses.gw.base_url carries a user or password"}},
		{with(func(h *HarnessHost) { h.KeyEnv = pasted }), []string{"agent.harnesses.gw.key_env is not the name of an environment variable", "never the key"}},
		{with(func(h *HarnessHost) { h.SpendKeyEnv = pasted }), []string{"agent.harnesses.gw.spend_key_env is not the name of an environment variable"}},
		{with(func(h *HarnessHost) { h.Models = map[string]string{"Opus": "o"} }), []string{`agent.harnesses.gw.models alias "Opus" is not a name`}},
	}
	for _, tc := range cases {
		data, err := json.Marshal(tc.h)
		if err != nil {
			t.Fatal(err)
		}
		_, setErr := Default().Agent.WithHarness("gw", tc.h)
		_, loadErr := Parse([]byte(`{"agent":{"harnesses":{"gw":` + string(data) + `}}}`))
		_, projectErr := Default().Agent.WithProject(root, ProjectAgent{Harnesses: map[string]HarnessHost{"gw": tc.h}})
		for how, err := range map[string]error{"set": setErr, "loaded": loadErr, "set for a project": projectErr} {
			if err == nil {
				t.Errorf("%s %+v: not refused", how, tc.h)
				continue
			}
			if strings.Contains(err.Error(), pasted) {
				t.Errorf("%s: the refusal repeats the pasted key: %v", how, err)
			}
			for _, w := range tc.want {
				if !strings.Contains(err.Error(), w) {
					t.Errorf("%s %+v: %v, want %q", how, tc.h, err, w)
				}
			}
		}
	}
	if _, err := Default().Agent.WithHarness("Claude Code (gw)", with(func(h *HarnessHost) { h.KeyEnv = "" })); err == nil || !strings.Contains(err.Error(), "flai serve agent harness 'Claude Code (gw)' --key-env") {
		t.Errorf("the fix quotes a name with spaces: %v", err)
	}
}
