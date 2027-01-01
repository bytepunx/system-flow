package check

import (
	"os"
	"path/filepath"
	"slices"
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

// confirmAfterFindings is res's host.confirm-after findings.
func confirmAfterFindings(res *Result) []Finding {
	return slices.DeleteFunc(slices.Clone(res.Findings), func(f Finding) bool { return f.Rule != "host.confirm-after" })
}

// confirmingProject is scopeProject with permissions, the lines under
// orchestration.permissions, at the end of its manifest, and a host
// configuration with the delegate host action on for it.
func confirmingProject(t *testing.T, permissions string) (*workitem.Repo, config.Config) {
	t.Helper()
	root := scopeProject(t)
	file := filepath.Join(root, manifest.File)
	was, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, append(was, "orchestration:\n  permissions:\n"+permissions...), 0o644); err != nil {
		t.Fatal(err)
	}
	repo, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	return repo, config.Config{HostActions: map[string][]string{delegateAction: {mainRoot(repo)}}}
}

// ADR-0433 § 8: confirm_after beside the delegate host action is advised on
// the orchestration block, a warning --strict passes over; either alone, a
// value that confirms nothing, and a host configuration that cannot be read
// give nothing.
func TestConfirmAfterBesideTheDelegateIsAdvised(t *testing.T) {
	const set = "    confirm_after: 48h\n"
	repo, cfg := confirmingProject(t, set)
	res := &Result{}
	HostChecks(res, repo, hostRead(cfg))
	got := confirmAfterFindings(res)
	if len(got) != 1 {
		t.Fatalf("want one host.confirm-after: %+v", res.Findings)
	}
	f, line := got[0], keyLine(filepath.Join(repo.Root, manifest.File), "orchestration")
	if f.Level != Warning || f.Path != manifest.File || line < 2 || f.Line != line || !f.advisory || !f.unchecked || !res.OK(true) {
		t.Errorf("want an advisory warning on line %d that --strict passes over: %+v", line, f)
	}
	for _, want := range []string{"confirm_after is 48h", "nothing is confirmed by timeout while the delegate host action is on", "--unset orchestration.permissions.confirm_after"} {
		if !strings.Contains(f.Message, want) {
			t.Errorf("the message should say %q: %s", want, f.Message)
		}
	}
	unread := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(unread, []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("FLAI_CONFIG", unread)
	for name, c := range map[string]struct {
		permissions string
		read        func() (config.Config, bool)
	}{
		"the action off":                   {set, hostRead(config.Config{})},
		"the key unset":                    {"    accept_reviews: true\n", hostRead(cfg)},
		"the key 0":                        {"    confirm_after: \"0\"\n", hostRead(cfg)},
		"no duration":                      {"    confirm_after: soon\n", hostRead(cfg)},
		"no host configuration":            {set, func() (config.Config, bool) { return config.Config{}, false }},
		"a configuration that won't parse": {set, HostConfig},
	} {
		t.Run(name, func(t *testing.T) {
			other, on := confirmingProject(t, c.permissions)
			cfg.HostActions[delegateAction] = on.HostActions[delegateAction]
			res := &Result{}
			HostChecks(res, other, c.read)
			if got := confirmAfterFindings(res); len(got) != 0 {
				t.Errorf("want nothing: %+v", got)
			}
		})
	}
}

// A check scoped to a story leaves host.confirm-after out, so that no
// close-out records an issue for it, unless the story changes
// system-flow.yaml.
func TestScopedCheckLeavesOutConfirmAfter(t *testing.T) {
	for changed, inside := range map[string]bool{"flai/main.go": false, manifest.File: true} {
		repo, cfg := confirmingProject(t, "    confirm_after: 48h\n")
		res, err := Run(repo, now)
		if err != nil {
			t.Fatal(err)
		}
		HostChecks(res, repo, hostRead(cfg))
		if err := ScopeToStory(res, repo, "S-004", []string{changed}); err != nil {
			t.Fatal(err)
		}
		got := confirmAfterFindings(res)
		if inside != (len(got) == 1) || inside && (got[0].Outside || !got[0].advisory) {
			t.Errorf("scoped to a story that changes %s: %+v", changed, got)
		}
		assertCountsMatch(t, res)
	}
}

// hostRead gives cfg as a host configuration that was read.
func hostRead(cfg config.Config) func() (config.Config, bool) {
	return func() (config.Config, bool) { return cfg, true }
}

// refusedAgent is an agent on harness name whose explore role sets an effort,
// which claude-code refuses, as the project's default did in I-0586.
func refusedAgent(name string) *manifest.Agent {
	return &manifest.Agent{Harness: name, Roles: map[string]manifest.Role{
		manifest.RoleExplore: {Model: "claude-haiku-5-5", Config: map[string]string{"effort": "medium"}}}}
}

// saveStory adds a story titled title to repo in the state status, with agent
// a as its own.
func saveStory(t *testing.T, repo *workitem.Repo, title, status string, a *manifest.Agent) *workitem.Item {
	t.Helper()
	s := mustItem(t, repo, workitem.Story, title, "")
	s.Status, s.Agent = status, a
	if err := repo.Save(s); err != nil {
		t.Fatal(err)
	}
	return s
}

// S-1091, ADR-0417 § 4: each option the harness of an agent block of the
// manifest refuses is an agent.refused warning --strict passes over, marked
// unchecked, on the line of its block, naming its key, the harness's words,
// and a command that removes it. The default agent's option is not reported
// again for a block that falls back to it.
func TestAManifestsRefusedOptionIsAWarning(t *testing.T) {
	repo := planningProject(t, "agent:\n  harness: Claude Code (Default)\n  config:\n    zeal: high\n  roles:\n    explore:\n      config:\n        effort: medium\n"+
		"planning:\n  agent:\n    roles:\n      verify:\n        config:\n          effort: low\n"+
		"orchestration:\n  agent:\n    config:\n      zeal: high\n"+
		"analysis:\n  agent:\n    model: claude-sonnet-5\n")
	res := &Result{}
	HostChecks(res, repo, hostRead(config.Config{}))
	got := ruleFindings(res, codeAgentRefused)
	if len(got) != 4 || res.Warnings != 4 || res.Advisory != 4 || !res.OK(true) {
		t.Fatalf("want four advisory warnings: %+v, %+v", got, res)
	}
	for i, c := range []struct {
		line         int
		starts, ends string
	}{
		{8, `agent config zeal: claude-code takes no config key "zeal"`, "/settings/agents, or with flai agent set --unset zeal"},
		{8, "agent role explore config effort: claude-code takes no config for role explore; it takes a model. It stops every start that uses it;", "/settings/agents, or with flai agent set --role-config explore.effort="},
		{16, "planning.agent role verify config effort: claude-code takes no config for role verify; it takes a model. It stops every start that uses it;", "remove it with flai manifest set planning.agent=<json>, the block as JSON without it"},
		{22, `orchestration.agent config zeal: claude-code takes no config key "zeal"`, "remove it from system-flow.yaml by hand"},
	} {
		f := got[i]
		if f.Level != Warning || f.Path != manifest.File || f.Line != c.line || !f.advisory || !f.unchecked ||
			!strings.HasPrefix(f.Message, c.starts) || !strings.HasSuffix(f.Message, c.ends) {
			t.Errorf("finding %d: %+v, want an advisory, unchecked warning on line %d from %q to %q", i, f, c.line, c.starts, c.ends)
		}
	}
	if got := findings(t, repo, codeAgentRefused); len(got) != 0 {
		t.Errorf("Run, which reads no host configuration, reports it: %+v", got)
	}
}

// S-1091, ADR-0417 § 4: an open story whose own agent block holds an option
// its harness refuses is an agent.refused warning on its file, naming the
// story and the flai edit that removes the option. A closed or an archived
// story, one that runs elsewhere, one whose harness does not resolve, and one
// that takes its options from the default get none.
func TestAStorysRefusedOptionIsAWarning(t *testing.T) {
	repo := planningProject(t, "")
	var open []*workitem.Item
	for _, status := range []string{"backlog", "ready", "in-progress"} {
		open = append(open, saveStory(t, repo, "Open "+status, status, refusedAgent("claude-code")))
	}
	saveStory(t, repo, "Done", "done", refusedAgent("claude-code"))
	saveStory(t, repo, "Cancelled", "cancelled", refusedAgent("claude-code"))
	saveStory(t, repo, "Elsewhere", "ready", refusedAgent(manifest.HarnessNone))
	saveStory(t, repo, "Unknown harness", "ready", refusedAgent("Work Box"))
	saveStory(t, repo, "No agent", "ready", nil)
	archived := saveStory(t, repo, "Archived", "ready", refusedAgent("claude-code"))
	dir := repo.ItemDir(workitem.Story, true)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(archived.Path, filepath.Join(dir, filepath.Base(archived.Path))); err != nil {
		t.Fatal(err)
	}

	res := &Result{}
	HostChecks(res, repo, hostRead(config.Config{}))
	got := ruleFindings(res, codeAgentRefused)
	if len(got) != len(open) || res.Warnings != len(open) || res.Advisory != len(open) || !res.OK(true) {
		t.Fatalf("want an advisory warning for each open story alone: %+v, %+v", got, res)
	}
	for i, it := range open {
		f := got[i]
		want := it.ID + "'s agent role explore config effort: claude-code takes no config for role explore; it takes a model. flai serve does not start the story with it; remove it in the story's editor on the dashboard, or with flai edit " + it.ID + " --role-config explore.effort="
		if f.Level != Warning || filepath.Join(repo.Root, f.Path) != it.Path || f.Line != keyLine(it.Path, "agent") || f.Line == 1 || !f.advisory || !f.unchecked || f.Message != want {
			t.Errorf("%s: %+v\nwant an advisory, unchecked warning on its agent line saying %q", it.Title, f, want)
		}
	}

	items, err := repo.List(true)
	if err != nil {
		t.Fatal(err)
	}
	var listed []string
	for _, s := range RefusedStories(repo, items, config.AgentStart{}.AdapterTypes(repo.Root)) {
		listed = append(listed, s.Item.ID)
	}
	if want := []string{open[0].ID, open[1].ID, open[2].ID}; !slices.Equal(listed, want) {
		t.Errorf("listed with the archive: %v, want %v", listed, want)
	}
}

// S-1091, ADR-0372 § 1, ADR-0417 § 2: what a harness's name resolves to is the
// host's, by the project's main checkout, so without the host's configuration
// nothing is judged, and a name only the host lists is judged by its type.
func TestARefusedOptionIsJudgedByTheHostsHarness(t *testing.T) {
	repo := planningProject(t, "agent:\n  harness: Work Box\n  roles:\n    explore:\n      config:\n        effort: medium\n")
	saveStory(t, repo, "Named", "ready", refusedAgent("Work Box"))
	saveStory(t, repo, "Default type", "ready", refusedAgent("claude-code"))
	main := repo.Root
	repo.MainRoot, repo.Root = main, filepath.Join(main, ".flai-cache/worktrees/S-0001")
	host := func(typ string) config.Config {
		return config.Config{Agent: config.AgentStart{Projects: map[string]config.ProjectAgent{
			main: {Harnesses: map[string]config.HarnessHost{"Work Box": {Type: typ}}}}}}
	}
	for _, c := range []struct {
		name string
		read func() (config.Config, bool)
		want int
	}{
		{"the name is of type claude-code", hostRead(host("claude-code")), 3},
		{"the name is of type command, which refuses nothing", hostRead(host("command")), 1},
		{"the name does not resolve", hostRead(config.Config{}), 1},
		{"no configuration read", func() (config.Config, bool) { return host("claude-code"), false }, 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			res := &Result{}
			HostChecks(res, repo, c.read)
			if got := ruleFindings(res, codeAgentRefused); len(got) != c.want {
				t.Errorf("want %d: %+v", c.want, got)
			}
		})
	}
}

// S-1091, ADR-0255, ADR-0417 § 4: a check scoped to a story leaves out another
// story's agent.refused, with the counts it added, rather than keep it as a
// note, so a close-out records no issue for it. The story's own is inside it,
// whether or not its branch changes its item file, advisory, and passes
// --strict.
func TestScopedCheckLeavesOutAnotherStorysRefusedOption(t *testing.T) {
	const refused = "agent:\n  harness: claude-code\n  roles:\n    explore:\n      config:\n        effort: medium\n"
	const own = "wip/kanban/stories/S-004-four.md"
	root := scopeProject(t)
	edit(t, root, own, "tags: []\n", "tags: []\n"+refused)
	addStory(t, root, "S-006", "E-001", refused)
	repo, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, changed := range [][]string{nil, {own}} {
		res := &Result{}
		HostChecks(res, repo, hostRead(config.Config{}))
		if got := ruleFindings(res, codeAgentRefused); len(got) != 2 {
			t.Fatalf("unscoped, want both stories': %+v", got)
		}
		if err := ScopeToStory(res, repo, "S-004", changed); err != nil {
			t.Fatal(err)
		}
		got := ruleFindings(res, codeAgentRefused)
		if len(got) != 1 || got[0].Path != own || got[0].Outside || !got[0].advisory {
			t.Errorf("scoped to S-004 with %v changed, want its own alone, inside and advisory: %+v", changed, got)
		}
		if res.Warnings != 1 || res.Advisory != 1 || res.Outside != 0 || !res.OK(true) {
			t.Errorf("%v changed: the counts of what was left out stay: %+v", changed, res)
		}
		assertCountsMatch(t, res)
	}
}
