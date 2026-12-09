package storygit

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// fakeInstall is an InstallFunc that records each call and, as a package
// manager would, copies web/package.json to web/installed.txt in the
// checkout it runs in when changed holds it, answering a run that fails
// when fail is set.
type fakeInstall struct {
	dirs    []string
	changed [][]string
	fail    bool
}

func (f *fakeInstall) install(dir string, changed []string) []InstallRun {
	f.dirs = append(f.dirs, dir)
	f.changed = append(f.changed, changed)
	if !slices.Contains(changed, "web/package.json") {
		return nil
	}
	r := InstallRun{Project: "web", Command: []string{"pnpm", "install"}, Folder: filepath.Join(dir, "web")}
	if f.fail {
		r.Error, r.Exit, r.Output = "exit status 1", 1, "ERR_PNPM_FETCH"
		return []InstallRun{r}
	}
	data, err := os.ReadFile(filepath.Join(dir, "web", "package.json"))
	if err != nil {
		r.Error, r.Exit = err.Error(), -1
		return []InstallRun{r}
	}
	if err := os.WriteFile(filepath.Join(dir, "web", "installed.txt"), data, 0o644); err != nil {
		r.Error, r.Exit = err.Error(), -1
		return []InstallRun{r}
	}
	r.OK = true
	return []InstallRun{r}
}

// installStory is I-0454's start: a project whose sub-project web holds
// package.json with pg 8.22.0, and S-0001 opened from it, its worktree's
// dependencies installed then, as web/installed.txt, which git ignores.
// Integration: it runs real git.
func installStory(t *testing.T) (*workitem.Repo, *workitem.Item, string) {
	t.Helper()
	repo := syncProject(t)
	r := repo.MainRoot
	if err := os.MkdirAll(filepath.Join(r, "web"), 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, r, ".gitignore", ".flai-cache/\nweb/installed.txt\n")
	write(t, r, "web/package.json", `{"dependencies":{"pg":"8.22.0"}}`+"\n")
	git(t, r, "add", "-A")
	git(t, r, "commit", "-q", "-m", "chore: the web sub-project")
	story, wt := openStory(t, repo, "S-0001", "docs")
	write(t, wt, "web/installed.txt", `{"dependencies":{"pg":"8.22.0"}}`+"\n")
	commitFiles(t, wt, "feat: [S-0001] guide", "docs/guide.md")
	return repo, story, wt
}

// installed is what the worktree's web/installed.txt holds.
func installed(t *testing.T, wt string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(wt, "web", "installed.txt"))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// pg8231 is web/package.json once S-0101's change, accepted on main, adds
// pg 8.23.1 and @types/pg.
const pg8231 = `{"dependencies":{"pg":"8.23.1"},"devDependencies":{"@types/pg":"8.11.0"}}` + "\n"

// I-0454, ADR-0354: another story's acceptance adds a dependency to web's
// package.json on main; the sync that brings it into S-0001's worktree runs
// the install there once, with that path among the paths main brought in, so
// the worktree's dependencies are main's. Without the install step the hook
// is never called and web/installed.txt still holds pg 8.22.0.
func TestSyncInstallsWhatTheRebaseBroughtInFromMain(t *testing.T) {
	repo, story, wt := installStory(t)
	write(t, repo.MainRoot, "web/package.json", pg8231)
	git(t, repo.MainRoot, "commit", "-q", "-am", "feat: [S-0101] pg 8.23.1 and its types")
	f := &fakeInstall{}
	o := syncOptions(repo, story)
	o.Install = f.install

	res, err := Sync(o)
	if err != nil {
		t.Fatal(err)
	}
	if !res.Synced || res.Stopped != "" {
		t.Fatalf("result: %+v", res)
	}
	if len(f.dirs) != 1 || f.dirs[0] != wt || !slices.Equal(f.changed[0], []string{"web/package.json"}) {
		t.Fatalf("install called in %v over %v, want once in %s over web/package.json", f.dirs, f.changed, wt)
	}
	if got := installed(t, wt); got != pg8231 {
		t.Errorf("the worktree's install holds %q, want main's %q", got, pg8231)
	}
	if len(res.Installs) != 1 || res.Installs[0].Project != "web" || !res.Installs[0].OK {
		t.Errorf("installs: %+v", res.Installs)
	}
	data, err := json.Marshal(res)
	if err != nil {
		t.Fatal(err)
	}
	if want := `"installs":[{"project":"web","command":["pnpm","install"],"ok":true}]`; !strings.Contains(string(data), want) {
		t.Errorf("json lacks %s: %s", want, data)
	}
}

// ADR-0354 §1: a rebase that brings in no install path runs nothing; the
// hook sees only the paths main brought in, never the branch's own.
func TestSyncInstallsNothingWhenMainBroughtInNoInstallPath(t *testing.T) {
	repo, story, wt := installStory(t)
	commitFiles(t, repo.MainRoot, "docs: main moves on", "design/note.md")
	f := &fakeInstall{}
	o := syncOptions(repo, story)
	o.Install = f.install

	res, err := Sync(o)
	if err != nil {
		t.Fatal(err)
	}
	if !res.Synced || len(res.Installs) != 0 {
		t.Fatalf("result: %+v", res)
	}
	// main's commit holds design/note.md and the story's file the test saved
	if len(f.changed) != 1 || !slices.Contains(f.changed[0], "design/note.md") || slices.Contains(f.changed[0], "web/package.json") || slices.Contains(f.changed[0], "docs/guide.md") {
		t.Errorf("install called over %v, want what main brought in, design/note.md, and not the branch's docs/guide.md", f.changed)
	}
	if got := installed(t, wt); got != `{"dependencies":{"pg":"8.22.0"}}`+"\n" {
		t.Errorf("the worktree's install changed: %q", got)
	}
	if data, _ := json.Marshal(res); !strings.Contains(string(data), `"installs":[]`) {
		t.Errorf("json: %s", data)
	}
}

// ADR-0354 §4: a failed install is warned of with its project and exit, and
// recorded; the sync stands, the branch rebased.
func TestSyncStandsWhenAnInstallFails(t *testing.T) {
	repo, story, wt := installStory(t)
	write(t, repo.MainRoot, "web/package.json", pg8231)
	git(t, repo.MainRoot, "commit", "-q", "-am", "feat: [S-0101] pg 8.23.1 and its types")
	var logs bytes.Buffer
	o := syncOptions(repo, story)
	o.Install = (&fakeInstall{fail: true}).install
	o.Log = slog.New(slog.NewJSONHandler(&logs, nil))

	res, err := Sync(o)
	if err != nil {
		t.Fatal(err)
	}
	if !res.Synced || res.Stopped != "" {
		t.Fatalf("result: %+v", res)
	}
	if len(res.Installs) != 1 || res.Installs[0].OK || res.Installs[0].Error != "exit status 1" {
		t.Errorf("installs: %+v", res.Installs)
	}
	if got, _ := (execx.System{}).Run(wt, "git", "show", "HEAD:web/package.json"); got+"\n" != pg8231 {
		t.Errorf("the branch is not rebased onto main's package.json: %q", got)
	}
	var warned bool
	for _, line := range strings.Split(strings.TrimSpace(logs.String()), "\n") {
		var e map[string]any
		if json.Unmarshal([]byte(line), &e) != nil {
			continue
		}
		if e["level"] == "WARN" && e["component"] == "git" && e["story"] == "S-0001" && e["project"] == "web" && e["exit"] == float64(1) && e["output"] == "ERR_PNPM_FETCH" {
			warned = true
		}
	}
	if !warned {
		t.Errorf("no warning of the failed install with its project, exit, and output:\n%s", logs.String())
	}
}

// ADR-0354 §3, ADR-0294: a sync that continues a rebase the agent resolved
// installs what that rebase brought in from main, as one it started does.
func TestSyncThatContinuesAResolvedRebaseInstallsToo(t *testing.T) {
	repo, story, wt := installStory(t)
	r := repo.MainRoot
	// the branch's commit changed docs/guide.md's one line, so main's change
	// of it stops the rebase there
	write(t, r, "docs/guide.md", "main's guide\n")
	write(t, r, "web/package.json", pg8231)
	git(t, r, "commit", "-q", "-am", "feat: [S-0101] pg 8.23.1, and main's guide")
	f := &fakeInstall{}
	o := syncOptions(repo, story)
	o.Install = f.install

	res, err := Sync(o)
	if err != nil {
		t.Fatal(err)
	}
	if res.Stopped != StopConflicts || len(f.dirs) != 0 {
		t.Fatalf("the first sync: %+v, installs called %d times", res, len(f.dirs))
	}
	write(t, wt, "docs/guide.md", "main's and the branch's guide\n")
	git(t, wt, "add", "docs/guide.md")

	res, err = Sync(o)
	if err != nil {
		t.Fatal(err)
	}
	if !res.Synced || !res.Resumed {
		t.Fatalf("the second sync: %+v", res)
	}
	if len(f.changed) != 1 || !slices.Contains(f.changed[0], "web/package.json") {
		t.Fatalf("install called over %v, want once over what main brought in, web/package.json among it", f.changed)
	}
	if got := installed(t, wt); got != pg8231 {
		t.Errorf("the worktree's install holds %q, want main's %q", got, pg8231)
	}
}

// ADR-0354 §5: Rebase without Install, as flai accept and the merge queue
// call it, runs no install in the worktree.
func TestRebaseWithoutInstallRunsNone(t *testing.T) {
	repo, story, wt := installStory(t)
	write(t, repo.MainRoot, "web/package.json", pg8231)
	git(t, repo.MainRoot, "commit", "-q", "-am", "feat: [S-0101] pg 8.23.1 and its types")

	res, err := Rebase(syncOptions(repo, story))
	if err != nil {
		t.Fatal(err)
	}
	if !res.Synced || len(res.Installs) != 0 {
		t.Fatalf("result: %+v", res)
	}
	if got := installed(t, wt); got != `{"dependencies":{"pg":"8.22.0"}}`+"\n" {
		t.Errorf("the worktree's install changed: %q", got)
	}
}

// CommandLine leaves a plain word as it is and single quotes any other,
// an empty one too.
func TestCommandLine(t *testing.T) {
	t.Parallel()
	got := CommandLine([]string{"go", "mod", "download", "-x=1", "a b", "", "it's"})
	if want := `go mod download -x=1 'a b' '' 'it'\''s'`; got != want {
		t.Errorf("CommandLine = %q, want %q", got, want)
	}
}
