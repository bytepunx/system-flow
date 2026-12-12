package cmd

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/config"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/serve"
)

// migrateLab is a host configuration of t's own, setting agent.auto_restarts
// to host unless host is negative, and a reader of the host's value as saved.
func migrateLab(t *testing.T, host int) (hostValue func() *int) {
	t.Helper()
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	load := func() config.Config {
		t.Helper()
		cfg, _, err := config.Load(configOf(t))
		if err != nil {
			t.Fatal(err)
		}
		return cfg
	}
	cfg := load()
	if host >= 0 {
		agent, err := cfg.Agent.WithAutoRestarts(host)
		if err != nil {
			t.Fatal(err)
		}
		cfg.Agent = agent
	}
	if err := config.Save(configOf(t), cfg); err != nil {
		t.Fatal(err)
	}
	return func() *int { return load().Agent.AutoRestarts }
}

// needGit skips t under -short, as the integration tier's tests that run
// real git do, and where git is not installed.
func needGit(t *testing.T) {
	t.Helper()
	if testing.Short() {
		t.Skip("integration: runs real git")
	}
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
}

// migrationProject is a system-flow project at root whose manifest ends with
// extra, registered with flai serve under key, committed in a git
// repository of its own unless plain.
func migrationProject(t *testing.T, root, key, extra string, register, repo bool) string {
	t.Helper()
	body := "version: 1\nname: " + key + "\nkey: " + key + "\nlayout:\n  design: design\n  docs: docs\n  wip: wip\n" + extra
	for _, d := range []string{"wip/kanban/epics", "wip/kanban/stories", "wip/kanban/tasks", "wip/agents"} {
		if err := os.MkdirAll(filepath.Join(root, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(root, manifest.File), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	if repo {
		for _, args := range [][]string{{"init", "-q", "-b", "main"}, {"config", "user.email", "t@t"}, {"config", "user.name", "t"}, {"add", "-A"}, {"commit", "-q", "-m", "start"}} {
			git(t, root, args...)
		}
	}
	if register {
		if err := serve.DirFor(configOf(t)).Register(serve.Entry{Key: key, Name: key, Root: root, URL: "http://127.0.0.1:4242", KeyFile: filepath.Join(root, "k")}); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

// importFolder names a folder for import in t's host configuration.
func importFolder(t *testing.T, dir string) {
	t.Helper()
	cfg, _, err := config.Load(configOf(t))
	if err != nil {
		t.Fatal(err)
	}
	cfg.ImportRoots = append(cfg.ImportRoots, dir)
	if err := config.Save(configOf(t), cfg); err != nil {
		t.Fatal(err)
	}
}

// ADR-0371 part 1: the listing shows each host setting a project now holds,
// the host's value, and the value of each served project, registered or
// below a folder named for import, or unset, or why its manifest cannot be
// read.
func TestMigrateSettingsListsTheHostsValueAndEachProjects(t *testing.T) {
	t.Parallel()
	needGit(t)
	_ = migrateLab(t, 3)
	plain := migrationProject(t, t.TempDir(), "plain", "", true, true)
	imports := t.TempDir()
	importFolder(t, imports)
	own := migrationProject(t, filepath.Join(imports, "own"), "own", "agent:\n  auto_restarts: 5\n", false, true)
	broken := migrationProject(t, t.TempDir(), "broken", "agent:\n  auto_restarts: -1\n", true, false)

	out, errOut, code := runIn(t, plain, "migrate", "settings")
	if code != 0 {
		t.Fatalf("list: %d %s", code, errOut)
	}
	for _, want := range []string{"agent.auto_restarts: host 3\n", "  " + plain + ": unset\n", "  " + own + ": 5\n",
		"  " + broken + ": cannot be read: ", "flai migrate settings agent.auto_restarts writes the host's 3 into each project that leaves it unset"} {
		if !strings.Contains(out, want) {
			t.Errorf("the listing says %q:\n%s", want, out)
		}
	}

	js, errOut, code := runIn(t, plain, "migrate", "settings", "--json")
	if code != 0 {
		t.Fatalf("list --json: %d %s", code, errOut)
	}
	var listed struct {
		Settings []hostSetting `json:"settings"`
	}
	if err := json.Unmarshal([]byte(js), &listed); err != nil {
		t.Fatalf("%v\n%s", err, js)
	}
	if len(listed.Settings) != 1 {
		t.Fatalf("one setting is listed: %s", js)
	}
	s := listed.Settings[0]
	if s.Key != "agent.auto_restarts" || s.Host != "3" || !s.HostSet || len(s.Projects) != 3 {
		t.Fatalf("the setting and the host's value: %s", js)
	}
	byRoot := map[string]projectSetting{}
	for _, p := range s.Projects {
		byRoot[p.Root] = p
	}
	if p := byRoot[plain]; p.Set || p.Value != "" || p.Error != "" {
		t.Errorf("plain is unset: %+v", p)
	}
	if p := byRoot[own]; !p.Set || p.Value != "5" || p.Error != "" {
		t.Errorf("own sets 5: %+v", p)
	}
	if p := byRoot[broken]; p.Set || !strings.Contains(p.Error, "-1 is not a whole number of 0 or more") {
		t.Errorf("broken says why it cannot be read: %+v", p)
	}
}

// ADR-0371 part 2: the migration writes the host's value into a project that
// leaves it unset and commits system-flow.yaml alone there, whatever else is
// staged, leaves a project that sets its own value as it is, and leaves the
// host's value as it is.
func TestMigrateSettingsWritesAndCommitsAndLeavesAnOwnValue(t *testing.T) {
	t.Parallel()
	needGit(t)
	hostValue := migrateLab(t, 3)
	plain := migrationProject(t, t.TempDir(), "plain", "", true, true)
	own := migrationProject(t, t.TempDir(), "own", "agent:\n  auto_restarts: 5\n", true, true)
	if err := os.WriteFile(filepath.Join(plain, "staged.md"), []byte("staged\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	git(t, plain, "add", "staged.md")
	plainHead, ownHead, ownBefore := git(t, plain, "rev-parse", "HEAD"), git(t, own, "rev-parse", "HEAD"), readManifest(t, own)

	out, errOut, code := runIn(t, plain, "migrate", "settings", "agent.auto_restarts")
	if code != 0 {
		t.Fatalf("migrate: %d %s %s", code, out, errOut)
	}
	short := git(t, plain, "rev-parse", "--short", "HEAD")
	const msg = "chore: set agent.auto_restarts to 3 from the host configuration (flai migrate settings)"
	for _, want := range []string{"  " + plain + ": written agent.auto_restarts: 3, committed " + short + ": " + msg,
		"  " + own + ": left as it is: it sets its own agent.auto_restarts, 5", "written 1, left 1, nothing to do 0, refused 0"} {
		if !strings.Contains(out, want) {
			t.Errorf("migrate says %q:\n%s", want, out)
		}
	}
	m, err := manifest.Load(filepath.Join(plain, manifest.File))
	if err != nil || m.Agent == nil || m.Agent.AutoRestarts == nil || *m.Agent.AutoRestarts != 3 {
		t.Fatalf("plain's manifest holds the host's 3: %v %+v", err, m.Agent)
	}
	if got := git(t, plain, "rev-parse", "HEAD^"); got != plainHead {
		t.Errorf("one commit on plain's HEAD: parent %s, want %s", got, plainHead)
	}
	if got := git(t, plain, "log", "-1", "--format=%s"); got != msg {
		t.Errorf("the commit's message: %q", got)
	}
	if got := git(t, plain, "show", "--name-only", "--format=", "HEAD"); got != manifest.File {
		t.Errorf("the commit holds system-flow.yaml alone: %q", got)
	}
	if got := git(t, plain, "status", "--porcelain"); got != "A  staged.md" {
		t.Errorf("what else was staged stays staged and uncommitted: %q", got)
	}
	if git(t, own, "rev-parse", "HEAD") != ownHead || readManifest(t, own) != ownBefore {
		t.Error("a project that sets its own value is left as it is")
	}
	if v := hostValue(); v == nil || *v != 3 {
		t.Errorf("the host's value is left as it is: %v", v)
	}
	if out, _, _ := runIn(t, plain, "migrate", "settings"); !strings.Contains(out, "  "+plain+": 3\n") {
		t.Errorf("the listing shows plain's own 3 now:\n%s", out)
	}
}

// ADR-0371 part 2: a project whose system-flow.yaml has uncommitted changes,
// or that is not a git repository, is refused and named, nothing is written
// there, the others go on, and the command exits non-zero.
func TestMigrateSettingsRefusesAProjectWithUncommittedChanges(t *testing.T) {
	t.Parallel()
	needGit(t)
	_ = migrateLab(t, 3)
	dirty := migrationProject(t, t.TempDir(), "dirty", "", true, true)
	notRepo := migrationProject(t, t.TempDir(), "norepo", "", true, false)
	plain := migrationProject(t, t.TempDir(), "plain", "", true, true)
	edited := readManifest(t, dirty) + "description: edited by hand\n"
	if err := os.WriteFile(filepath.Join(dirty, manifest.File), []byte(edited), 0o644); err != nil {
		t.Fatal(err)
	}
	dirtyHead, notRepoBefore, plainHead := git(t, dirty, "rev-parse", "HEAD"), readManifest(t, notRepo), git(t, plain, "rev-parse", "HEAD")

	out, errOut, code := runIn(t, plain, "migrate", "settings", "agent.auto_restarts")
	if code == 0 {
		t.Fatalf("a refusal exits non-zero: %s", out)
	}
	if !strings.Contains(errOut, "refused 2 of 3 served project(s)") {
		t.Errorf("the error counts the refusals: %s", errOut)
	}
	for _, want := range []string{"  " + dirty + ": refused: system-flow.yaml in " + dirty + " has uncommitted changes", "as git status shows",
		"  " + notRepo + ": refused: read the git status of system-flow.yaml in " + notRepo,
		"  " + plain + ": written agent.auto_restarts: 3", "written 1, left 0, nothing to do 0, refused 2"} {
		if !strings.Contains(out, want) {
			t.Errorf("migrate says %q:\n%s", want, out)
		}
	}
	if readManifest(t, dirty) != edited || git(t, dirty, "rev-parse", "HEAD") != dirtyHead {
		t.Error("nothing is written or committed in the refused project")
	}
	if readManifest(t, notRepo) != notRepoBefore {
		t.Error("nothing is written in a project that is not a git repository")
	}
	if git(t, plain, "rev-parse", "HEAD") == plainHead {
		t.Error("the other projects go on")
	}
}

// ADR-0371 part 2: --dry-run names every write and commit it would make and
// changes nothing: no manifest, no commit.
func TestMigrateSettingsDryRunChangesNothing(t *testing.T) {
	t.Parallel()
	needGit(t)
	_ = migrateLab(t, 3)
	plain := migrationProject(t, t.TempDir(), "plain", "", true, true)
	own := migrationProject(t, t.TempDir(), "own", "agent:\n  auto_restarts: 5\n", true, true)
	before, head := readManifest(t, plain), git(t, plain, "rev-parse", "HEAD")

	out, errOut, code := runIn(t, plain, "migrate", "settings", "agent.auto_restarts", "--dry-run")
	if code != 0 {
		t.Fatalf("dry run: %d %s", code, errOut)
	}
	for _, want := range []string{"  " + plain + ": would write agent.auto_restarts: 3 into system-flow.yaml and commit it alone: chore: set agent.auto_restarts to 3 from the host configuration (flai migrate settings)",
		"  " + own + ": left as it is", "would write 1, left 1, nothing to do 0, refused 0; nothing is changed (--dry-run)"} {
		if !strings.Contains(out, want) {
			t.Errorf("the dry run says %q:\n%s", want, out)
		}
	}

	js, errOut, code := runIn(t, plain, "migrate", "settings", "agent.auto_restarts", "--dry-run", "--json")
	if code != 0 {
		t.Fatalf("dry run --json: %d %s", code, errOut)
	}
	var planned struct {
		Key      string             `json:"key"`
		Host     string             `json:"host"`
		HostSet  bool               `json:"host_set"`
		DryRun   bool               `json:"dry_run"`
		Projects []settingMigration `json:"projects"`
	}
	if err := json.Unmarshal([]byte(js), &planned); err != nil {
		t.Fatalf("%v\n%s", err, js)
	}
	if planned.Key != "agent.auto_restarts" || planned.Host != "3" || !planned.HostSet || !planned.DryRun || len(planned.Projects) != 2 {
		t.Fatalf("dry run --json: %s", js)
	}
	for _, p := range planned.Projects {
		switch p.Root {
		case plain:
			if p.Outcome != "write" || p.Commit != "" || !strings.HasPrefix(p.Message, "chore: set agent.auto_restarts to 3") {
				t.Errorf("plain would be written, with no commit made: %+v", p)
			}
		case own:
			if p.Outcome != "keep" || p.Project != "5" {
				t.Errorf("own is kept: %+v", p)
			}
		}
	}
	if readManifest(t, plain) != before || git(t, plain, "rev-parse", "HEAD") != head {
		t.Error("--dry-run changes nothing")
	}
}

// ADR-0371 part 2: with the host not setting the key there is nothing to
// write, and an unknown key is refused naming the keys there are.
func TestMigrateSettingsRefusesAnUnknownKeyAndWritesNothingTheHostLeavesUnset(t *testing.T) {
	t.Parallel()
	_ = migrateLab(t, -1)
	root := migrationProject(t, t.TempDir(), "plain", "", true, false)
	before := readManifest(t, root)

	_, errOut, code := runIn(t, root, "migrate", "settings", "agent.restarts")
	if code == 0 || !strings.Contains(errOut, "agent.restarts") || !strings.Contains(errOut, "give one of agent.auto_restarts") {
		t.Errorf("an unknown key is refused naming agent.auto_restarts: %d %s", code, errOut)
	}

	out, errOut, code := runIn(t, root, "migrate", "settings", "agent.auto_restarts")
	if code != 0 {
		t.Fatalf("nothing to write: %d %s", code, errOut)
	}
	for _, want := range []string{"agent.auto_restarts: host unset", "  " + root + ": nothing to do: the host does not set agent.auto_restarts", "written 0, left 0, nothing to do 1, refused 0"} {
		if !strings.Contains(out, want) {
			t.Errorf("migrate says %q:\n%s", want, out)
		}
	}
	if readManifest(t, root) != before {
		t.Error("nothing is written while the host leaves the key unset")
	}
}
