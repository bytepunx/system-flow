package verify

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/manifest"
)

// installProc is a Proc that records each run and answers the exit status
// or start error its command's program names, printing out first.
type installProc struct {
	ran   [][]string
	dirs  []string
	exits map[string]int
	fails map[string]error
	out   string
}

func (f *installProc) Run(_ context.Context, dir string, argv, _ []string, stdout, _ io.Writer) (int, error) {
	f.ran = append(f.ran, argv)
	f.dirs = append(f.dirs, dir)
	if err := f.fails[argv[0]]; err != nil {
		return 0, err
	}
	_, _ = io.WriteString(stdout, f.out)
	return f.exits[argv[0]], nil
}

// installProjects are three sub-projects, two of which install.
func installProjects() []manifest.Project {
	return []manifest.Project{
		{Name: "web", Path: "web", Install: &manifest.Install{Command: []string{"pnpm", "install"}, Paths: []string{"package.json", "pnpm-lock.yaml"}}},
		{Name: "cli", Path: "cli"},
		{Name: "api", Path: "svc/api", Install: &manifest.Install{Command: []string{"go", "mod", "download"}, Paths: []string{"go.sum"}}},
	}
}

// ADR-0185: each sub-project whose install paths a changed path matches runs
// its command once, in manifest order, in its folder under the checkout,
// with its output on the writer given; the others run nothing.
func TestRunInstallsRunsEachMatchingProjectOnceInOrder(t *testing.T) {
	t.Parallel()
	proc := &installProc{out: "added 1 package\n"}
	var out bytes.Buffer
	changed := []string{"svc/api/go.sum", "web/pnpm-lock.yaml", "web/package.json", "cli/go.sum", "docs/x.md"}

	runs := RunInstalls(context.Background(), proc, installProjects(), "/main", changed, &out)

	want := []InstallRun{
		{Project: "web", Command: []string{"pnpm", "install"}, OK: true, Folder: filepath.Join("/main", "web")},
		{Project: "api", Command: []string{"go", "mod", "download"}, OK: true, Folder: filepath.Join("/main", "svc", "api")},
	}
	if len(runs) != len(want) {
		t.Fatalf("runs %+v, want %+v", runs, want)
	}
	for i := range want {
		if r := runs[i]; r.Project != want[i].Project || !slices.Equal(r.Command, want[i].Command) || r.OK != want[i].OK || r.Folder != want[i].Folder || r.Exit != 0 || r.Error != "" {
			t.Errorf("run %d: %+v, want %+v", i, r, want[i])
		}
	}
	if !slices.Equal(proc.dirs, []string{want[0].Folder, want[1].Folder}) {
		t.Errorf("ran in %v", proc.dirs)
	}
	if got := out.String(); got != "added 1 package\nadded 1 package\n" {
		t.Errorf("the commands' output was not passed on: %q", got)
	}
	if runs := RunInstalls(context.Background(), proc, installProjects(), "/main", []string{"web/src/app.ts", "cli/go.sum"}, io.Discard); len(runs) != 0 {
		t.Errorf("a change to no install path ran %+v", runs)
	}
}

// ADR-0185: a command that exits non-zero or cannot start is recorded with
// why, and the last lines of what it printed; the runs after it still run.
func TestRunInstallsRecordsAFailureAndGoesOn(t *testing.T) {
	t.Parallel()
	proc := &installProc{exits: map[string]int{"pnpm": 3}, fails: map[string]error{"go": errors.New("exec: \"go\": executable file not found in $PATH")}}
	proc.out = strings.Repeat("progress\n", 30) + "\nERR_PNPM_FETCH_404 left-pad\n"

	runs := RunInstalls(context.Background(), proc, installProjects(), "/main", []string{"web/package.json", "svc/api/go.sum"}, io.Discard)

	if len(runs) != 2 {
		t.Fatalf("runs %+v", runs)
	}
	web, api := runs[0], runs[1]
	if web.OK || web.Error != "exit status 3" || web.Exit != 3 {
		t.Errorf("the failing run: %+v", web)
	}
	if lines := strings.Split(web.Output, "\n"); len(lines) != installTailLines || lines[len(lines)-1] != "ERR_PNPM_FETCH_404 left-pad" {
		t.Errorf("the failing run kept %q, want its last %d lines that are not blank", web.Output, installTailLines)
	}
	if api.OK || api.Error != `cannot start: exec: "go": executable file not found in $PATH` || api.Exit != -1 {
		t.Errorf("the run that could not start: %+v", api)
	}
}

// ADR-0185: a sub-project whose install command is empty runs nothing and is
// recorded as failed, with the check that reports it.
func TestRunInstallsRecordsAnEmptyCommand(t *testing.T) {
	t.Parallel()
	proc := &installProc{}
	projects := []manifest.Project{{Name: "web", Path: "web", Install: &manifest.Install{Paths: []string{"lock.yaml"}}}}

	runs := RunInstalls(context.Background(), proc, projects, "/main", []string{"web/lock.yaml"}, io.Discard)

	if len(runs) != 1 || runs[0].OK || runs[0].Exit != -1 || !strings.Contains(runs[0].Error, "manifest.install") {
		t.Errorf("runs %+v", runs)
	}
	if len(proc.ran) != 0 {
		t.Errorf("ran %v", proc.ran)
	}
}

// ADR-0185: a failed run's line names the reason and the command to run by
// hand, quoted for a shell, and where.
func TestInstallRunFailedLine(t *testing.T) {
	t.Parallel()
	r := InstallRun{Project: "site", Command: []string{"sh", "-c", "it's done"}, Error: "exit status 3", Folder: "/main/site"}
	if got, want := r.FailedLine(), `install for site failed: exit status 3; run sh -c 'it'\''s done' in /main/site`; got != want {
		t.Errorf("FailedLine = %q, want %q", got, want)
	}
}

// ADR-0185: a failed run's warning carries its exit and output only when the
// command ran, and its error last.
func TestInstallRunLogAttrs(t *testing.T) {
	t.Parallel()
	ran := InstallRun{Project: "web", Command: []string{"pnpm", "install"}, Error: "exit status 3", Folder: "/main/web", Exit: 3, Output: "boom"}
	want := []any{"project", "web", "command", "pnpm install", "dir", "/main/web", "exit", 3, "output", "boom", "err", "exit status 3"}
	if got := ran.LogAttrs(); !slices.Equal(got, want) {
		t.Errorf("LogAttrs = %v, want %v", got, want)
	}
	unstarted := InstallRun{Project: "api", Command: []string{"go"}, Error: "cannot start: no go", Folder: "/main/api", Exit: -1}
	want = []any{"project", "api", "command", "go", "dir", "/main/api", "err", "cannot start: no go"}
	if got := unstarted.LogAttrs(); !slices.Equal(got, want) {
		t.Errorf("LogAttrs = %v, want %v", got, want)
	}
}

// installManifest is a manifest whose sub-project web installs with pnpm
// install on its package.json, and cli installs nothing.
const installManifest = `version: 1
name: demo
layout:
  design: design
  docs: docs
  wip: wip
projects:
  - name: cli
    path: cli
    kind: go
  - name: web
    path: web
    kind: node
    install:
      command: [pnpm, install]
      paths: [package.json]
`

// ADR-0354: a sync's install reads the manifest the worktree holds and runs
// each matching sub-project's command in its folder under the worktree.
func TestSyncInstallRunsTheWorktreesManifestInstalls(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, manifest.File), []byte(installManifest), 0o644); err != nil {
		t.Fatal(err)
	}
	proc := &installProc{out: "done\n"}
	var out bytes.Buffer
	install := SyncInstall(context.Background(), proc, &out, slog.New(slog.DiscardHandler))
	runs := install(dir, []string{"cli/go.sum", "web/package.json"})
	if len(runs) != 1 {
		t.Fatalf("runs %+v, want web's alone", runs)
	}
	if r := runs[0]; r.Project != "web" || !slices.Equal(r.Command, []string{"pnpm", "install"}) || !r.OK || r.Folder != filepath.Join(dir, "web") {
		t.Errorf("run: %+v", r)
	}
	if !slices.Equal(proc.dirs, []string{filepath.Join(dir, "web")}) {
		t.Errorf("ran in %v, want the worktree's web folder", proc.dirs)
	}
	if out.String() != "done\n" {
		t.Errorf("output = %q, want the command's", out.String())
	}
}

// ADR-0354: a worktree whose manifest cannot be read runs nothing, and says
// why at warn.
func TestSyncInstallWithNoManifestRunsNothing(t *testing.T) {
	t.Parallel()
	proc := &installProc{}
	var logs bytes.Buffer
	install := SyncInstall(context.Background(), proc, io.Discard, slog.New(slog.NewJSONHandler(&logs, nil)))
	if runs := install(t.TempDir(), []string{"web/package.json"}); len(runs) != 0 {
		t.Errorf("runs = %+v, want none", runs)
	}
	if len(proc.ran) != 0 {
		t.Errorf("ran %v, want nothing", proc.ran)
	}
	if !strings.Contains(logs.String(), `"level":"WARN"`) || !strings.Contains(logs.String(), `"component":"verify"`) {
		t.Errorf("log = %s, want a warning from verify", logs.String())
	}
}
