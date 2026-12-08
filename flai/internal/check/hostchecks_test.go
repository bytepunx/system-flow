package check

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/config"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// heldConfig is a host configuration that holds the host-wide list golden,
// lint with a timeout of 25 minutes, with the checks host action on for
// main.
func heldConfig(main string) config.Config {
	return config.Config{
		HostActions: map[string][]string{checksAction: {main}},
		Checks: config.ChecksConfig{TimeoutMinutes: 25, Commands: []config.NamedCommand{
			{Name: "golden", Command: []string{"make", "golden"}}, {Name: "lint", Command: []string{"make", "lint"}},
		}},
	}
}

// hostChecksFindings is res's checks.host-wide findings.
func hostChecksFindings(res *Result) []Finding {
	var out []Finding
	for _, f := range res.Findings {
		if f.Rule == "checks.host-wide" {
			out = append(out, f)
		}
	}
	return out
}

// S-0886, ADR-0341 §4: while the host holds a host-wide checks list and the
// checks host action is on for the project's main checkout, flai check
// advises it on system-flow.yaml, a warning --strict passes over, naming the
// list, that it reaches no project, and the commands that move and clear it;
// a host that holds none, the action off for the project, or a configuration
// that cannot be read gives nothing.
func TestHostChecksAdvisesAHostWideList(t *testing.T) {
	const main = "/p/main"
	repo := &workitem.Repo{Root: "/p/main/.flai-cache/worktrees/S-0001", MainRoot: main}
	held := func() (config.Config, bool) { return heldConfig(main), true }

	res := &Result{}
	HostChecks(res, repo, held)
	got := hostChecksFindings(res)
	if len(got) != 1 {
		t.Fatalf("a held list: want one checks.host-wide, got %+v", res.Findings)
	}
	f := got[0]
	if f.Level != Warning || f.Path != manifest.File || !f.advisory || !f.unchecked || res.Warnings != 1 || res.Advisory != 1 || !res.OK(true) {
		t.Errorf("want an advisory warning on %s that --strict passes over: %+v, %+v", manifest.File, f, res)
	}
	for _, want := range []string{"checks.commands: golden, lint", "checks.timeout_minutes: 25", "reaches no project",
		"flai serve checks move --to <root>", "flai serve checks clear --host-wide"} {
		if !strings.Contains(f.Message, want) {
			t.Errorf("the message should name %q: %s", want, f.Message)
		}
	}

	for _, c := range []struct {
		name string
		read func() (config.Config, bool)
	}{
		{"no list held", func() (config.Config, bool) {
			cfg := heldConfig(main)
			cfg.Checks = config.ChecksConfig{Projects: map[string]config.ProjectChecks{main: {TimeoutMinutes: 5}}}
			return cfg, true
		}},
		{"the action off", func() (config.Config, bool) {
			cfg := heldConfig(main)
			cfg.HostActions = nil
			return cfg, true
		}},
		{"the action on for another project", func() (config.Config, bool) {
			cfg := heldConfig(main)
			cfg.HostActions = map[string][]string{checksAction: {"/p/other"}}
			return cfg, true
		}},
		{"no configuration read", func() (config.Config, bool) { return config.Config{}, false }},
	} {
		t.Run(c.name, func(t *testing.T) {
			res := &Result{}
			HostChecks(res, repo, c.read)
			if len(res.Findings) != 0 || res.Warnings != 0 || res.Advisory != 0 {
				t.Errorf("want nothing: %+v", res)
			}
		})
	}

	t.Run("the action on for every project", func(t *testing.T) {
		cfg := heldConfig(main)
		cfg.HostActions = map[string][]string{checksAction: {config.AllProjects}}
		res := &Result{}
		HostChecks(res, repo, func() (config.Config, bool) { return cfg, true })
		if len(hostChecksFindings(res)) != 1 {
			t.Errorf("want one checks.host-wide: %+v", res.Findings)
		}
	})

	t.Run("a checkout with no main root", func(t *testing.T) {
		res := &Result{}
		HostChecks(res, &workitem.Repo{Root: main}, held)
		if len(hostChecksFindings(res)) != 1 {
			t.Errorf("the checkout is its own main: want one checks.host-wide: %+v", res.Findings)
		}
	})
}

// S-0886: HostConfig reads the configuration file FLAI_CONFIG names, gives
// nothing for one that is missing, which it does not write, or that does not
// parse.
func TestHostConfig(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	t.Setenv(config.EnvVar, path)
	if _, ok := HostConfig(); ok {
		t.Error("a missing file read")
	}
	if _, err := os.Stat(path); err == nil {
		t.Error("a missing configuration file was written")
	}
	if err := os.WriteFile(path, []byte(`{"checks": {"commands": [{"name": "golden", "command": ["true"]}]}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if cfg, ok := HostConfig(); !ok || !cfg.Checks.HostWideHeld() {
		t.Errorf("the file's host-wide list: %+v, %v", cfg.Checks, ok)
	}
	if err := os.WriteFile(path, []byte(`{"unknown": true}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, ok := HostConfig(); ok {
		t.Error("a file that does not parse read")
	}
}

// S-0886, ADR-0255, ADR-0341 §4: only the host clears checks.host-wide, so a
// check scoped to a story that does not change system-flow.yaml leaves it out,
// with the counts it added, and the close-out records no issue for it; scoped
// to one that does, it is inside it, advisory, and passes --strict. Unscoped,
// it is reported.
func TestScopedCheckLeavesOutChecksHostWide(t *testing.T) {
	for _, tc := range []struct {
		name    string
		changed []string
		inside  bool
	}{
		{"the manifest unchanged", []string{"flai/main.go"}, false},
		{"no changed path", nil, false},
		{"the manifest changed", []string{manifest.File}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := scopeProject(t)
			repo, err := workitem.Open(root)
			if err != nil {
				t.Fatal(err)
			}
			main := repo.MainRoot
			if main == "" {
				main = repo.Root
			}
			run := func() *Result {
				res, err := Run(repo, now)
				if err != nil {
					t.Fatal(err)
				}
				HostChecks(res, repo, func() (config.Config, bool) { return heldConfig(main), true })
				return res
			}
			whole, scoped := run(), run()
			if got := hostChecksFindings(whole); len(got) != 1 || got[0].Outside {
				t.Fatalf("unscoped, want one checks.host-wide: %+v", got)
			}
			if err := ScopeToStory(scoped, repo, "S-004", tc.changed); err != nil {
				t.Fatal(err)
			}
			got := hostChecksFindings(scoped)
			switch {
			case !tc.inside && len(got) != 0:
				t.Errorf("scoped to S-004, which changes %v, it should be left out: %+v", tc.changed, got)
			case !tc.inside && (scoped.Warnings != whole.Warnings-1-unmerged || scoped.Errors != whole.Errors):
				t.Errorf("scoped warnings %d errors %d, want %d, %d", scoped.Warnings, scoped.Errors, whole.Warnings-1-unmerged, whole.Errors)
			case tc.inside && (len(got) != 1 || got[0].Outside || !got[0].advisory):
				t.Errorf("scoped to S-004, which changes %v, it should be inside, advisory: %+v", tc.changed, got)
			}
			assertCountsMatch(t, scoped)
		})
	}
}
