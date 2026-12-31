package cmd

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/actions"
	"github.com/bytepunx/system-flow/flai/internal/buildinfo"
	"github.com/bytepunx/system-flow/flai/internal/channel"
	"github.com/bytepunx/system-flow/flai/internal/closeout"
	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/kluster"
	"github.com/bytepunx/system-flow/flai/internal/serve"
	"github.com/bytepunx/system-flow/flai/internal/verify"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// verifyGit answers the git commands flai verify runs for a story whose
// branch changed docs/README.md, has nothing uncommitted, and has no rebase
// left, and refuses every other, as git refuses a repository it is not run
// in. The branch contains main but for commits, the commits of main it
// lacks, which changed paths since the branch left it; none when they are "".
type verifyGit struct {
	commits, paths string
}

func (g verifyGit) Run(_, _ string, args ...string) (string, error) {
	switch strings.Join(args, " ") {
	case "rev-parse --abbrev-ref HEAD":
		return "main", nil
	case "rev-parse HEAD":
		return "0123abc4567\n", nil
	case "diff --name-only --diff-filter=d main...HEAD":
		return "docs/README.md\n", nil
	case "status --porcelain --untracked-files=all":
		return "", nil
	case "diff --no-renames --name-only HEAD...main":
		return g.paths, nil
	case "rev-list --abbrev-commit HEAD..main":
		return g.commits, nil
	}
	return "", errors.New("fatal: not a git repository")
}

func (g verifyGit) RunInput(dir, name, _ string, args ...string) (string, error) {
	return g.Run(dir, name, args...)
}

func (verifyGit) LookPath(name string) (string, error) { return name, nil }

// verifyTier is a manifest tier, unit, that runs script with sh for the
// files under docs/ the branch changed.
func verifyTier(script string) string {
	return "tests:\n  - name: unit\n    command: [sh, -c, '" + script + "', unit, \"{files}\"]\n    paths: [\"docs/**\"]\n"
}

// verifyFixture is scopeFixture, whose S-004 is in progress with its
// narrative written and whose E-001 is behind its stories, a note outside
// S-004, with S-004's worktree under .flai-cache/worktrees: a copy
// of the project whose manifest declares the unit tier running script. It
// answers the project's main checkout and the worktree.
func verifyFixture(t *testing.T, script string) (root, worktree string) {
	t.Helper()
	if _, err := exec.LookPath("sh"); err != nil {
		t.Skip("sh not installed")
	}
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	root = scopeFixture(t)
	worktree = filepath.Join(root, ".flai-cache", "worktrees", "S-004")
	if err := os.CopyFS(worktree, os.DirFS("../internal/metrics/testdata/good")); err != nil {
		t.Fatal(err)
	}
	manifest, err := os.ReadFile(filepath.Join(worktree, "system-flow.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]string{
		"system-flow.yaml": string(manifest) + verifyTier(script),
		// a linked worktree names its main checkout's git directory
		".git": "gitdir: " + filepath.Join(root, ".git", "worktrees", "S-004") + "\n",
	}
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(worktree, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root, worktree
}

// verifyReport runs flai verify --json in dir and decodes its answer.
func verifyReport(t *testing.T, dir string, wantCode int, args ...string) verify.Report {
	t.Helper()
	out, errOut, code := runVerify(t, dir, verifyGit{}, append([]string{"verify", "--json"}, args...)...)
	if code != wantCode {
		t.Fatalf("flai verify %v: exit %d, want %d\n%s%s", args, code, wantCode, out, errOut)
	}
	var rep verify.Report
	if err := json.Unmarshal([]byte(out), &rep); err != nil {
		t.Fatalf("flai verify %v: not JSON: %v\n%s", args, err, out)
	}
	return rep
}

// stepStates are the report's steps as name:state, a tier's name after
// "tier ".
func stepStates(rep verify.Report) string {
	var out []string
	for _, s := range rep.Steps {
		name := s.Name
		if s.Tier {
			name = "tier " + name
		}
		out = append(out, name+":"+string(s.State))
	}
	return strings.Join(out, ",")
}

// runVerify runs the CLI in dir with git answered by git and the clock
// fixed, and logs a refusal's message on stderr as the command boundary
// does.
func runVerify(t *testing.T, dir string, git execx.Runner, args ...string) (string, string, int) {
	t.Helper()
	return runVerifyContext(t, context.Background(), dir, git, args...)
}

// runVerifyContext is runVerify with the command run under ctx, so that a
// test can interrupt the run as the close-out job's cancel does.
func runVerifyContext(t *testing.T, ctx context.Context, dir string, git execx.Runner, args ...string) (string, string, int) {
	t.Helper()
	var out, errOut bytes.Buffer
	a := &app{configPath: configOf(t), out: &out, errOut: &errOut, cwd: dir, runner: git, clock: func() time.Time { return time.Date(2026, 9, 17, 1, 0, 0, 0, time.UTC) }}
	root := testRoot(t, a)
	root.SetArgs(args)
	code := 0
	if err := root.ExecuteContext(ctx); err != nil {
		var ee *exitError
		switch {
		case errors.As(err, &ee):
			code = ee.code
			if ee.msg != "" {
				a.fail(err)
			}
		default:
			a.fail(err)
			code = 1
		}
	}
	return out.String(), errOut.String(), code
}

// openProject opens the project at root.
func openProject(t *testing.T, root string) *workitem.Repo {
	t.Helper()
	repo, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	return repo
}

// lastLine is the text's last line.
func lastLine(text string) string {
	lines := strings.Split(strings.TrimRight(text, "\n"), "\n")
	return lines[len(lines)-1]
}

func TestVerifyPassesEveryStepAndSaysSoLast(t *testing.T) {
	t.Parallel()
	root, worktree := verifyFixture(t, "test -f \"$1\"")

	out, errOut, code := runVerify(t, root, verifyGit{}, "verify", "S-4")
	if code != 0 {
		t.Fatalf("exit %d\n%s%s", code, out, errOut)
	}
	for _, want := range []string{"passed rebase (", "passed sync (", "passed narrative (", "passed check (", "passed tier unit ("} {
		if !strings.Contains(out, "\n"+want) && !strings.HasPrefix(out, want) {
			t.Errorf("text lacks a line %q:\n%s", want, out)
		}
	}
	if got := lastLine(out); got != "verify: S-004 passed every step" {
		t.Errorf("last line %q:\n%s", got, out)
	}

	// from the story's worktree, as data
	rep := verifyReport(t, worktree, 0, "S-004")
	want := "rebase:passed,sync:passed,narrative:passed,check:passed,tier unit:passed"
	if got := stepStates(rep); got != want || !rep.Passed || rep.StoppedAt != "" || rep.Story != "S-004" || rep.Commit != "0123abc4567" || rep.Base != "main" {
		t.Errorf("report %+v, steps %s, want %s", rep, got, want)
	}
	if strings.Join(rep.Paths, ",") != "docs/README.md" || rep.Steps[4].Duration == "" || rep.Steps[4].ExitCode == nil || *rep.Steps[4].ExitCode != 0 {
		t.Errorf("report %+v, unit %+v", rep, rep.Steps[4])
	}
}

func TestVerifyStopsAtAFailingStepWithItsFindingsAndExitsOne(t *testing.T) {
	t.Parallel()
	root, _ := verifyFixture(t, "echo \"docs/README.md is broken\" >&2; exit 3")

	out, errOut, code := runVerify(t, root, verifyGit{}, "verify", "S-004")
	if code != 1 {
		t.Fatalf("a failing tier: exit %d, want 1\n%s%s", code, out, errOut)
	}
	if !strings.Contains(out, "\nfailed tier unit (") || !strings.Contains(out, "\n    ") || !strings.Contains(out, "docs/README.md is broken") {
		t.Errorf("text should give the failing tier and its finding indented under it:\n%s", out)
	}
	if got := lastLine(out); got != "verify: S-004 stopped at unit (exit 3)" {
		t.Errorf("last line %q:\n%s", got, out)
	}
	rep := verifyReport(t, root, 1, "S-004")
	unit := rep.Steps[len(rep.Steps)-1]
	if rep.Passed || rep.StoppedAt != "unit" || unit.State != verify.Failed || len(unit.Findings) == 0 || unit.ExitCode == nil || *unit.ExitCode != 3 {
		t.Errorf("report %+v, unit %+v", rep, unit)
	}

	// a step before the tiers: the narrative's Current state is empty
	narrative := filepath.Join(root, "wip", "agents", "S-004.md")
	data, err := os.ReadFile(narrative)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(narrative, []byte(strings.Replace(string(data), "## Current state\ns\n", "## Current state\n- \n", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	out, errOut, code = runVerify(t, root, verifyGit{}, "verify", "S-004")
	if code != 1 {
		t.Fatalf("an empty narrative: exit %d, want 1\n%s%s", code, out, errOut)
	}
	for _, want := range []string{"\nfailed narrative (", "\n    wip/agents/S-004.md:", "## Current state is empty", "\nnot-reached check\n", "\nnot-reached tier unit\n"} {
		if !strings.Contains(out, want) {
			t.Errorf("text lacks %q:\n%s", want, out)
		}
	}
	if got := lastLine(out); got != "verify: S-004 stopped at narrative (failed)" {
		t.Errorf("last line %q:\n%s", got, out)
	}
}

// S-0342: a tier that another selected tier covers is skipped, its line
// naming the tier that covers it, in the text, in --json, and in --last.
func TestVerifySkipsATierThatASelectedTierCovers(t *testing.T) {
	t.Parallel()
	root, worktree := verifyFixture(t, "exit 0")
	manifest := filepath.Join(worktree, "system-flow.yaml")
	data, err := os.ReadFile(manifest)
	if err != nil {
		t.Fatal(err)
	}
	whole := "  - name: whole\n    command: [sh, -c, 'exit 0']\n    paths: [\"docs/**\"]\n    covers: [unit]\n"
	if err := os.WriteFile(manifest, append(data, whole...), 0o644); err != nil {
		t.Fatal(err)
	}

	out, errOut, code := runVerify(t, root, verifyGit{}, "verify", "S-004")
	if code != 0 || !strings.Contains(out, "\nskipped tier unit: covered by whole\npassed tier whole (") || lastLine(out) != "verify: S-004 passed every step" {
		t.Errorf("exit %d, want 0 and unit skipped, covered by whole\n%s%s", code, out, errOut)
	}
	for _, args := range [][]string{{"S-004"}, {"S-004", "--last"}} {
		rep := verifyReport(t, root, 0, args...)
		want := "rebase:passed,sync:passed,narrative:passed,check:passed,tier unit:skipped,tier whole:passed"
		if got := stepStates(rep); got != want || !rep.Passed || rep.Steps[4].CoveredBy != "whole" || rep.Steps[4].Duration != "" || rep.Steps[5].CoveredBy != "" {
			t.Errorf("verify %v: steps %s, want %s; unit %+v, whole %+v", args, got, want, rep.Steps[4], rep.Steps[5])
		}
	}
}

// S-0249: the check's findings outside the story are notes that do not fail
// it, given after the steps and in --json.
func TestVerifyGivesTheNotesOutsideTheStory(t *testing.T) {
	t.Parallel()
	root, _ := verifyFixture(t, "exit 0")
	// S-002's unmerged branch is left out (ADR-0299); E-001 behind its
	// stories is the note.
	note := "    wip/kanban/epics/E-001-epic.md:6: warning: epic.lags-stories: E-001 is "

	out, errOut, code := runVerify(t, root, verifyGit{}, "verify", "S-004")
	if code != 0 || !strings.Contains(out, "\noutside S-004, notes that do not fail it:\n") || !strings.Contains(out, note) {
		t.Fatalf("exit %d, text should give the note %q:\n%s%s", code, note, out, errOut)
	}
	if strings.Index(out, note) > strings.Index(out, "verify: S-004 passed every step") {
		t.Errorf("the notes should come before the last line:\n%s", out)
	}

	rep := verifyReport(t, root, 0, "S-004")
	found := false
	for _, n := range rep.Notes {
		found = found || n.Rule == "epic.lags-stories" && n.Level == "warning" && n.Path == "wip/kanban/epics/E-001-epic.md"
	}
	if !found {
		t.Errorf("notes %+v lack E-001 behind its stories", rep.Notes)
	}
}

// A run interrupted while a tier runs, under --record-issues as the close-out
// runs it, reports the stop and the error that stopped it, and exits
// unusable: recordNotes' nil error no longer takes the run's error's place,
// which made the stopped case call Error on nil and panic (I-0430).
func TestVerifyInterruptedUnderRecordIssuesReportsTheStop(t *testing.T) {
	t.Parallel()
	started := filepath.Join(t.TempDir(), "started")
	root, _ := verifyFixture(t, "touch "+started+"; exec sleep 30")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		// cancel once the tier has started, as the close-out job's cancel does
		for ctx.Err() == nil {
			if _, err := os.Stat(started); err == nil {
				cancel()
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
	}()
	var out, errOut string
	code := 0
	func() {
		defer func() {
			if r := recover(); r != nil {
				t.Fatalf("flai verify panicked on an interrupted run: %v", r)
			}
		}()
		out, errOut, code = runVerifyContext(t, ctx, root, verifyGit{}, "verify", "S-004", "--record-issues")
	}()
	if code != exitVerifyUnusable || !strings.Contains(errOut, "the run was stopped before it finished: ") || !strings.Contains(errOut, context.Canceled.Error()) {
		t.Errorf("exit %d, want %d with the error that stopped the run\n%s", code, exitVerifyUnusable, errOut)
	}
	if !strings.HasSuffix(lastLine(out), " (interrupted)") {
		t.Errorf("the last line should say the run was interrupted:\n%s", out)
	}
}

// --record-issues records the notes in design/issues of the story's
// worktree through flai check's recorder, once per story and notes.
func TestVerifyRecordIssuesRecordsTheNotesInTheWorktree(t *testing.T) {
	t.Parallel()
	root, worktree := verifyFixture(t, "exit 0")
	finding := "`wip/kanban/epics/E-001-epic.md`: `E-001 is "

	out, errOut, code := runVerify(t, root, verifyGit{}, "verify", "S-004", "--record-issues")
	if code != 0 {
		t.Fatalf("exit %d\n%s%s", code, out, errOut)
	}
	var issue string
	for _, name := range issueFiles(t, worktree) {
		if strings.Contains(name, "epic-lags-stories") {
			issue = filepath.Join(worktree, "design", "issues", name)
		}
	}
	if issue == "" {
		t.Fatalf("no epic.lags-stories issue in the worktree: %v\n%s", issueFiles(t, worktree), out)
	}
	doc, err := os.ReadFile(issue)
	if err != nil || !strings.Contains(string(doc), finding) || !strings.Contains(string(doc), "Story: S-0004.\n") {
		t.Errorf("issue %v:\n%s", err, doc)
	}
	if names := issueFiles(t, root); names != nil {
		t.Errorf("the main checkout should have no issue written, got %v", names)
	}
	if !strings.Contains(out, "\nrecorded epic.lags-stories outside S-004 in I-") || !strings.Contains(out, " (opened)\n") ||
		lastLine(out) != "verify: S-004 passed every step" {
		t.Errorf("text should say what it recorded, then the outcome:\n%s", out)
	}

	out, errOut, code = runVerify(t, root, verifyGit{}, "verify", "S-004", "--record-issues", "--json")
	var res struct {
		Passed   bool `json:"passed"`
		Recorded []struct {
			Rule, Issue, Outcome string
		} `json:"recorded"`
	}
	if err := json.Unmarshal([]byte(out), &res); err != nil || code != 0 {
		t.Fatalf("again: exit %d %v\n%s%s", code, err, out, errOut)
	}
	already := false
	for _, r := range res.Recorded {
		already = already || r.Rule == "epic.lags-stories" && r.Outcome == "already recorded"
	}
	if !res.Passed || !already {
		t.Errorf("an identical run should record nothing again: %s", out)
	}
	if again, _ := os.ReadFile(issue); string(again) != string(doc) {
		t.Errorf("an identical run changed the issue:\n%s", again)
	}
}

// --last prints the stored report and runs nothing, or says there is none,
// and exits 0 whatever the report holds.
func TestVerifyLastPrintsTheStoredReport(t *testing.T) {
	t.Parallel()
	root, _ := verifyFixture(t, "exit 3")

	out, errOut, code := runVerify(t, root, verifyGit{}, "verify", "S-4", "--last")
	if code != 0 || out != "verify: S-004 has no stored result; run flai verify S-004\n" {
		t.Errorf("none stored: exit %d %q %s", code, out, errOut)
	}
	out, errOut, code = runVerify(t, root, verifyGit{}, "verify", "S-004", "--last", "--json")
	if code != 0 || out != "null\n" {
		t.Errorf("none stored, as data: exit %d %q %s", code, out, errOut)
	}

	ran := verifyReport(t, root, 1, "S-004")
	// what --last reads is what was stored, not a new run: no git answers
	out, errOut, code = runVerify(t, root, gitScript{}, "verify", "S-004", "--last")
	if code != 0 || !strings.HasPrefix(out, "last verified ") || lastLine(out) != "verify: S-004 stopped at unit (exit 3)" {
		t.Errorf("stored: exit %d\n%s%s", code, out, errOut)
	}
	out, errOut, code = runVerify(t, root, gitScript{}, "verify", "S-004", "--last", "--json")
	var last verify.Report
	if err := json.Unmarshal([]byte(out), &last); err != nil || code != 0 {
		t.Fatalf("stored, as data: exit %d %v\n%s%s", code, err, out, errOut)
	}
	if last.Passed || last.StoppedAt != "unit" || !last.RanAt.Equal(ran.RanAt) || stepStates(last) != stepStates(ran) {
		t.Errorf("stored %+v, ran %+v", last, ran)
	}

	_, errOut, code = runVerify(t, root, verifyGit{}, "verify", "S-004", "--last", "--record-issues")
	if code != exitVerifyUnusable || !strings.Contains(errOut, "drop --record-issues") {
		t.Errorf("--last with --record-issues: exit %d %s", code, errOut)
	}
}

// I-0384: after a sync moved a story's head, flai verify --last says, after
// the verdict, that the stored report is from before the head moved, naming
// both commits, and names the close-out job running at the head, its step,
// and since when; --json carries them as moved and running. With no stored
// result, the story and the job alone; at the head, with no job, neither.
func TestVerifyLastSaysTheReportIsFromBeforeTheHeadMovedAndTheCloseOutRunning(t *testing.T) {
	t.Parallel()
	root, _ := verifyFixture(t, "exit 3")
	const head = "fedcba9876543210fedcba9876543210fedcba98"
	moved := verifyKlusterGit{head: head}
	cache := openProject(t, root).CacheDir()
	dir := closeout.Dir(cache)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	started := time.Date(2026, 11, 15, 3, 0, 0, 0, time.UTC)
	job := closeout.Job{ID: "job-7", Story: "S-004", By: "agent-S-004", Started: started, Head: head}
	if err := closeout.WriteJob(dir, job); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(closeout.LogPath(cache, "S-004"), []byte("close-out: flai verify S-004 --message \"sync\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runningLine := "close-out running: job job-7 at fedcba9, at its step flai verify, since 2026-11-15T03:00:00Z\n"

	out, errOut, code := runVerify(t, root, moved, "verify", "S-004", "--last")
	if code != 0 || out != "verify: S-004 has no stored result yet\n"+runningLine {
		t.Errorf("none stored while a close-out runs: exit %d %q %s", code, out, errOut)
	}
	out, errOut, code = runVerify(t, root, moved, "verify", "S-004", "--last", "--json")
	if code != 0 || !strings.Contains(out, `"story": "S-004"`) || !strings.Contains(out, `"running": {`) || strings.Contains(out, `"commit"`) {
		t.Errorf("none stored while a close-out runs, as data: exit %d\n%s%s", code, out, errOut)
	}

	verifyReport(t, root, 1, "S-004")
	out, errOut, code = runVerify(t, root, moved, "verify", "S-004", "--last")
	want := "verify: S-004 stopped at unit (exit 3)\n" +
		"from before the head moved: this report is at 0123abc, the head of story/S-004 is fedcba9\n" + runningLine
	if code != 0 || !strings.HasSuffix(out, want) {
		t.Errorf("--last after the head moved: exit %d, want it to end\n%s\ngot\n%s%s", code, want, out, errOut)
	}
	out, errOut, code = runVerify(t, root, moved, "verify", "S-004", "--last", "--json")
	var last verify.Report
	if err := json.Unmarshal([]byte(out), &last); err != nil || code != 0 {
		t.Fatalf("--last --json: exit %d %v\n%s%s", code, err, out, errOut)
	}
	wantRunning := closeout.Progress{ID: "job-7", Started: started, Head: head, Step: closeout.StepVerify}
	if last.Commit != "0123abc4567" || !last.Moved || last.Running == nil || *last.Running != wantRunning {
		t.Errorf("--last --json: commit %s, moved %v, running %+v; want moved and %+v", last.Commit, last.Moved, last.Running, wantRunning)
	}

	// a job that has not written its head yet is taken as running at the
	// branch's head: named while the report is not at the head, and not once
	// the head is the report's commit
	job.Head = ""
	if err := closeout.WriteJob(dir, job); err != nil {
		t.Fatal(err)
	}
	if out, _, _ = runVerify(t, root, moved, "verify", "S-004", "--last"); !strings.HasSuffix(out, runningLine) {
		t.Errorf("a job with no head yet must be named at the branch's head: want it to end %q\n%s", runningLine, out)
	}
	out, errOut, code = runVerify(t, root, verifyKlusterGit{head: "0123abc4567"}, "verify", "S-004", "--last")
	if code != 0 || strings.Contains(out, "from before the head moved") || strings.Contains(out, "close-out running") || lastLine(out) != "verify: S-004 stopped at unit (exit 3)" {
		t.Errorf("--last at the head: exit %d\n%s%s", code, out, errOut)
	}
}

// roleTierEnv, set to 1, has the test binary run as roleTier's command.
const roleTierEnv = "FLAI_TEST_ROLE_TIER"

// roleTier is a tier script that passes only under the verify role and when
// a story's move to ready, made in process as TH-0260's go-test tier made
// it, is not refused: it runs TestRoleTierMovesAStoryToReady in this test
// binary.
func roleTier(t *testing.T) string {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	return `test "$FLAI_ROLE" = verify || { echo "FLAI_ROLE is $FLAI_ROLE, not verify"; exit 1; }; ` +
		roleTierEnv + `=1 exec "` + exe + `" -test.run=^TestRoleTierMovesAStoryToReady$`
}

// TestRoleTierMovesAStoryToReady is roleTier's command, not a test of its
// own: in a tier it makes a project and moves its story to ready in process,
// under the role the tier gave it, and fails when flai refuses the move.
func TestRoleTierMovesAStoryToReady(t *testing.T) {
	if os.Getenv(roleTierEnv) != "1" {
		t.Skip("roleTier's command; it runs only in a tier")
	}
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	t.Setenv("FLAI_AGENT", "tester")
	root := tempProject(t)
	for _, args := range [][]string{{"epic", "new", "Epic"}, {"story", "new", "Moved", "--epic", "E-0001"}} {
		if _, errOut, code := runIn(t, root, args...); code != 0 {
			t.Fatalf("flai %v: %s", args, errOut)
		}
	}
	file := filepath.Join(root, "wip/kanban/stories/S-0001-moved.md")
	story, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(strings.Replace(string(story), "## Acceptance criteria\n- [ ]\n", "## Acceptance criteria\n- [ ] ok\n", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, errOut, code := runIn(t, root, "move", "S-0001", "ready"); code != 0 {
		t.Fatalf("flai move S-0001 ready under FLAI_ROLE=%s: exit %d %s", os.Getenv("FLAI_ROLE"), code, errOut)
	}
}

// S-0311: flai verify run as the orchestrator runs its tiers under the
// verify role, so a tier whose tests make flai's writes is not refused as
// the orchestrator (TH-0260).
func TestVerifyRunsItsTiersUnderTheVerifyRoleForTheOrchestrator(t *testing.T) {
	root, _ := verifyFixture(t, roleTier(t))
	t.Setenv("FLAI_ROLE", "orchestrate")

	out, errOut, code := runVerify(t, root, verifyGit{}, "verify", "S-004")
	if code != 0 || lastLine(out) != "verify: S-004 passed every step" {
		t.Errorf("exit %d\n%s%s", code, out, errOut)
	}
}

func TestVerifyRefusesAStoryWithNoWorktree(t *testing.T) {
	t.Parallel()
	root, worktree := verifyFixture(t, "exit 0")
	if err := os.RemoveAll(worktree); err != nil {
		t.Fatal(err)
	}
	cases := map[string]struct {
		args []string
		want string
	}{
		"no worktree":      {[]string{"verify", "S-004"}, "it has no worktree at " + worktree + "; open it with flai stream open S-004"},
		"not a story":      {[]string{"verify", "T-003"}, "it is a task; name a story"},
		"no such story":    {[]string{"verify", "S-099"}, "name a story of this project"},
		"no story named":   {[]string{"verify"}, "name the story to verify"},
		"a cap of nothing": {[]string{"verify", "S-004", "--max", "0"}, "--max 0 is not a count of findings"},
		"sync-only last":   {[]string{"verify", "S-004", "--sync-only", "--last"}, "--sync-only runs the rebase and sync steps and --last runs nothing; drop one of them"},
		"sync-only record": {[]string{"verify", "S-004", "--sync-only", "--record-issues"}, "--sync-only runs no check, so it has no notes to record; drop --record-issues"},
		"as-acceptance":    {[]string{"verify", "S-004", "--as-acceptance"}, "it has no worktree at " + worktree},
		"acceptance last":  {[]string{"verify", "S-004", "--as-acceptance", "--last"}, "--last prints the stored result and runs nothing, so it judges nothing as the acceptance does; drop --as-acceptance"},
		"acceptance job":   {[]string{"verify", "S-004", "--as-acceptance", "--job"}, "--job asks flai serve for the close-out, whose runs only a rebase and resolve job judges as the acceptance does; drop --as-acceptance"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			out, errOut, code := runVerify(t, root, verifyGit{}, tc.args...)
			if code != exitVerifyUnusable || out != "" || !strings.Contains(errOut, tc.want) {
				t.Errorf("exit %d, want %d\nout %q\nerr %q, want %q", code, exitVerifyUnusable, out, errOut, tc.want)
			}
		})
	}
	if _, err := os.Stat(verify.ReportPath(openProject(t, root), "S-004")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a refused run should store no report: %v", err)
	}
}

// B17, ADR-0402: the refusal of a story with no worktree carries Open the
// narrative for the story in its fatal event, for flai verify and flai verify
// --job alike, which refuses before it asks flai serve; its words keep the
// command the story's agent runs.
func TestVerifyRefusalOfAStoryWithNoWorktreeCarriesOpenTheNarrative(t *testing.T) {
	t.Parallel()
	root, worktree := verifyFixture(t, "exit 0")
	if err := os.RemoveAll(worktree); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"verify", "S-004"}, {"verify", "S-004", "--job"}} {
		out, errOut, code := runVerify(t, root, verifyGit{}, args...)
		if code != exitVerifyUnusable || out != "" || !strings.Contains(errOut, "open it with flai stream open S-004, then verify it") {
			t.Fatalf("%v: exit %d\nout %q\nerr %q", args, code, out, errOut)
		}
		acts := fatalActionsT4404(t, errOut)
		if len(acts) != 1 || acts[0]["method"] != "stream.open" || acts[0]["label"] != "Open the narrative" {
			t.Errorf("%v: actions %v, want stream.open alone", args, acts)
			continue
		}
		if params, _ := acts[0]["params"].(map[string]any); params["id"] != "S-004" {
			t.Errorf("%v: stream.open's params %v, want id S-004", args, acts[0]["params"])
		}
	}
	// a story that is not one is refused with no action
	_, errOut, _ := runVerify(t, root, verifyGit{}, "verify", "T-003")
	if acts := fatalActionsT4404(t, errOut); len(acts) != 0 {
		t.Errorf("a task's refusal carries %v", acts)
	}
}

// I-0219: in an agent container only the story's worktree is mounted, so
// flai opened there took the worktree for the project and looked for the
// story's worktree inside it, at <worktree>/.flai-cache/worktrees/S-004.
// With the main checkout's files absent, flai verify refuses, naming the
// main checkout and the MCP tool verify, and stores no report.
func TestVerifyRefusesAWorktreeWhoseMainCheckoutIsAbsent(t *testing.T) {
	t.Parallel()
	root, worktree := verifyFixture(t, "exit 0")
	for _, p := range []string{"system-flow.yaml", "wip"} {
		if err := os.RemoveAll(filepath.Join(root, p)); err != nil {
			t.Fatal(err)
		}
	}
	want := "flai verify needs the main checkout " + root + ", which is not here: " + worktree + " is a story worktree mounted without it, as in an agent container; run it on the host, or call the MCP tool verify"
	for _, args := range [][]string{{"verify", "S-004"}, {"verify", "S-004", "--last"}, {"verify", "S-004", "--sync-only"}} {
		out, errOut, code := runVerify(t, worktree, verifyGit{}, args...)
		if code != exitVerifyUnusable || out != "" || !strings.Contains(errOut, want) {
			t.Errorf("%v: exit %d, want %d\nout %q\nerr %q, want %q", args, code, exitVerifyUnusable, out, errOut, want)
		}
		if doubled := filepath.Join(".flai-cache", "worktrees", "S-004", ".flai-cache"); strings.Contains(errOut, doubled) {
			t.Errorf("%v: the refusal names the worktree inside itself, %s: %q", args, doubled, errOut)
		}
	}
	if _, err := os.Stat(verify.ReportPath(openProject(t, worktree), "S-004")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a refused run should store no report: %v", err)
	}
}

// I-0218, ADR-0253: an agent container mounts of the main checkout only its
// .git, wip/, and system-flow.yaml, read-only, and its .flai-cache/verify,
// read-write, beside the worktree. flai verify run in the worktree over such a
// main checkout passes, --sync-only too, linting wip/ with the worktree's
// markdownlint configuration, and writes nothing in the main checkout but its
// report, which --last reads. A new read of anything else there fails here.
func TestVerifyRunsWithAMainCheckoutOfOnlyGitWipAndManifest(t *testing.T) {
	t.Parallel()
	root, worktree := verifyFixture(t, "test -f \"$1\"")
	mounted := map[string]bool{".git": true, "wip": true, "system-flow.yaml": true, ".flai-cache": true}
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if !mounted[e.Name()] {
			if err := os.RemoveAll(filepath.Join(root, e.Name())); err != nil {
				t.Fatal(err)
			}
		}
	}
	// .flai-cache stays only as the worktree's parent: nothing else of it is mounted
	cache := filepath.Join(root, ".flai-cache")
	if entries, err = os.ReadDir(cache); err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.Name() != "worktrees" {
			if err := os.RemoveAll(filepath.Join(cache, e.Name())); err != nil {
				t.Fatal(err)
			}
		}
	}
	// the worktree's tracked configuration, which the root no longer has
	lint := "default: true\nMD022:\n  lines_below: 0\nMD024:\n  siblings_only: true\nMD025:\n  front_matter_title: \"\"\n"
	if err := os.WriteFile(filepath.Join(worktree, ".markdownlint.yaml"), []byte(lint), 0o644); err != nil {
		t.Fatal(err)
	}
	narrative, err := os.ReadFile(filepath.Join(root, "wip", "agents", "S-004.md"))
	if err != nil || !strings.Contains(string(narrative), "## Current state\ns\n") || !strings.Contains(string(narrative), "## Next steps\n1. n\n") {
		t.Fatalf("the main checkout's narrative should have its current state and next steps written: %v\n%s", err, narrative)
	}

	out, errOut, code := runVerify(t, worktree, verifyGit{}, "verify", "S-004", "--sync-only")
	if code != 0 || lastLine(out) != "verify: S-004 passed every step" {
		t.Fatalf("--sync-only: exit %d\n%s%s", code, out, errOut)
	}
	rep := verifyReport(t, worktree, 0, "S-004")
	if want := "rebase:passed,sync:passed,narrative:passed,check:passed,tier unit:passed"; stepStates(rep) != want || !rep.Passed {
		t.Fatalf("report %+v, steps %s, want %s", rep, stepStates(rep), want)
	}
	report := filepath.Join(root, ".flai-cache", "verify", "S-004.json")
	if got := verify.ReportPath(openProject(t, worktree), "S-004"); got != report {
		t.Errorf("the report is stored at %s, want %s", got, report)
	}
	if _, err := os.Stat(report); err != nil {
		t.Errorf("no report in the main checkout's verify folder: %v", err)
	}
	out, errOut, code = runVerify(t, worktree, gitScript{}, "--json", "verify", "S-004", "--last")
	var last verify.Report
	if err := json.Unmarshal([]byte(out), &last); err != nil || code != 0 {
		t.Fatalf("--last: exit %d %v\n%s%s", code, err, out, errOut)
	}
	if !last.Passed || !last.RanAt.Equal(rep.RanAt) || stepStates(last) != stepStates(rep) {
		t.Errorf("--last read %+v, ran %+v", last, rep)
	}

	if entries, err = os.ReadDir(cache); err != nil {
		t.Fatal(err)
	}
	var wrote []string
	for _, e := range entries {
		if keptParse(e.Name()) {
			continue // the parses and lint findings flai keeps (S-0600), rebuilt from wip
		}
		wrote = append(wrote, e.Name())
	}
	if strings.Join(wrote, ",") != "verify,worktrees" {
		t.Errorf("flai verify wrote in the main checkout's .flai-cache %v, want only verify beside worktrees", wrote)
	}
	if entries, err = os.ReadDir(root); err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if !mounted[e.Name()] {
			t.Errorf("flai verify wrote %s in the main checkout, which the container does not mount", e.Name())
		}
	}
}

// I-0119, ADR-0135: the close-out's last check, flai verify --sync-only,
// passes over commits flai made on main's wip/ while the close-out ran, and
// says so under the sync step; a commit outside flai's folders still fails
// it, naming
// flai stream sync. Neither touches the stored report.
func TestVerifySyncOnlyPassesOverWipCommitsAndStoresNoReport(t *testing.T) {
	t.Parallel()
	root, _ := verifyFixture(t, "exit 3")
	report := verify.ReportPath(openProject(t, root), "S-004")
	replan := verifyGit{commits: "a1a1a1a", paths: "wip/kanban/board.md"}
	flaiFolders := "flai's folders (wip/, design/digest/, design/analysis/, design/issues/)"
	note := "\npassed sync (0s)\n    passed over 1 commit of main that changes only paths under " + flaiFolders + " the branch does not change: a1a1a1a\n"

	out, errOut, code := runVerify(t, root, replan, "verify", "S-004", "--sync-only")
	if code != 0 || !strings.HasPrefix(out, "passed rebase (") || !strings.Contains(out, note) || lastLine(out) != "verify: S-004 passed every step" {
		t.Errorf("a branch behind main by a replan: exit %d, want 0 and the note %q\n%s%s", code, note, out, errOut)
	}
	if strings.Contains(out, "narrative") || strings.Contains(out, "tier unit") {
		t.Errorf("--sync-only ran more than the rebase and sync steps:\n%s", out)
	}
	if _, err := os.Stat(report); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("--sync-only stored a report where there was none: %v", err)
	}

	// a full run, whose unit tier fails, stores the report --sync-only keeps
	if out, errOut, code = runVerify(t, root, replan, "verify", "S-004"); code != 1 || !strings.Contains(out, note) {
		t.Fatalf("a full run: exit %d, want 1 and the note %q\n%s%s", code, note, out, errOut)
	}
	stored, err := os.ReadFile(report)
	if err != nil {
		t.Fatal(err)
	}

	out, errOut, code = runVerify(t, root, replan, "--json", "verify", "S-004", "--sync-only")
	var rep verify.Report
	if err := json.Unmarshal([]byte(out), &rep); err != nil || code != 0 {
		t.Fatalf("as data: exit %d %v\n%s%s", code, err, out, errOut)
	}
	if !rep.Passed || stepStates(rep) != "rebase:passed,sync:passed" || !strings.HasSuffix(rep.Steps[1].Note, ": a1a1a1a") {
		t.Errorf("report %+v", rep)
	}

	release := verifyGit{commits: "b2b2b2b\na1a1a1a", paths: "flai/go.mod\nwip/kanban/board.md"}
	out, errOut, code = runVerify(t, root, release, "verify", "S-004", "--sync-only")
	if code != 1 || !strings.Contains(out, "\nfailed sync (") || !strings.Contains(out, "\n    ") || !strings.Contains(out, "outside "+flaiFolders+": flai/go.mod; run flai stream sync S-004") ||
		strings.Contains(out, "passed over") || lastLine(out) != "verify: S-004 stopped at sync (failed)" {
		t.Errorf("a branch behind main by a release: exit %d, want 1 naming flai stream sync\n%s%s", code, out, errOut)
	}
	if again, err := os.ReadFile(report); err != nil || !bytes.Equal(again, stored) {
		t.Errorf("--sync-only changed the stored report: %v\n%s\nwas\n%s", err, again, stored)
	}
}

// A step's note is printed indented under its line, on one line, as a
// failing step's findings are; --last prints it with the same text.
func TestVerifyTextPrintsAStepsNoteUnderIt(t *testing.T) {
	t.Parallel()
	rep := verify.Report{Story: "S-004", Passed: true, Steps: []verify.Step{
		{Name: verify.StepRebase, State: verify.Passed, Duration: "0s"},
		{Name: verify.StepSync, State: verify.Passed, Duration: "1ms", Note: "passed over 2 commits of main that change only wip/\npaths the branch does not change: b2b2b2b, a1a1a1a"},
		{Name: verify.StepNarrative, State: verify.Passed, Duration: "0s"},
	}}
	want := "passed rebase (0s)\n" +
		"passed sync (1ms)\n" +
		"    passed over 2 commits of main that change only wip/ paths the branch does not change: b2b2b2b, a1a1a1a\n" +
		"passed narrative (0s)\n" +
		"verify: S-004 passed every step\n"
	if got := verifyText(rep, nil, false, verify.DefaultMax); got != want {
		t.Errorf("text\n%s\nwant\n%s", got, want)
	}
}

// resumeGit is verifyGit with the main branch's commit answered as well, so
// a story's run can resume from its last record.
type resumeGit struct{ verifyGit }

func (g resumeGit) Run(dir, name string, args ...string) (string, error) {
	if strings.Join(args, " ") == "rev-parse --verify --quiet main^{commit}" {
		return "89abcdef0123\n", nil
	}
	return g.verifyGit.Run(dir, name, args...)
}

func (g resumeGit) RunInput(dir, name, _ string, args ...string) (string, error) {
	return g.Run(dir, name, args...)
}

// resumeFixture is verifyFixture with two tiers for docs/: unit, which
// passes, then lint, which fails with exit 4 until the file marker exists.
func resumeFixture(t *testing.T) (root, marker string) {
	t.Helper()
	root, worktree := verifyFixture(t, "exit 0")
	marker = filepath.Join(t.TempDir(), "lint-passes")
	path := filepath.Join(worktree, "system-flow.yaml")
	manifest, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	lint := "  - name: lint\n    command: [sh, -c, 'test -f \"" + marker + "\" || { echo \"docs/README.md does not lint\" >&2; exit 4; }', lint, \"{files}\"]\n    paths: [\"docs/**\"]\n"
	if err := os.WriteFile(path, []byte(string(manifest)+lint), 0o644); err != nil {
		t.Fatal(err)
	}
	return root, marker
}

// resumeReport runs flai verify --json in dir with resumeGit, wants it to
// pass, and decodes its answer, and answers it raw too.
func resumeReport(t *testing.T, dir string, args ...string) (verify.Report, string) {
	t.Helper()
	out, errOut, code := runVerify(t, dir, resumeGit{}, append([]string{"verify", "--json"}, args...)...)
	if code != 0 {
		t.Fatalf("flai verify %v: exit %d, want 0\n%s%s", args, code, out, errOut)
	}
	var rep verify.Report
	if err := json.Unmarshal([]byte(out), &rep); err != nil {
		t.Fatalf("flai verify %v: not JSON: %v\n%s", args, err, out)
	}
	return rep, out
}

// S-0341: a run at the same head, base, and tiers as the story's last
// resumes at the tier that failed, prints the tiers it reused with the time
// of the run they come from, and says so on its last line.
func TestVerifyResumesAtTheTierThatFailedAndSaysWhatItReused(t *testing.T) {
	t.Parallel()
	root, marker := resumeFixture(t)

	out, errOut, code := runVerify(t, root, resumeGit{}, "verify", "S-004")
	if code != 1 || lastLine(out) != "verify: S-004 stopped at lint (exit 4)" {
		t.Fatalf("first run: exit %d\n%s%s", code, out, errOut)
	}
	// the first run began an hour before the clock runVerify gives
	project := openProject(t, root)
	first, ok, err := verify.LastReport(project, "S-004")
	if err != nil || !ok {
		t.Fatalf("no stored report: %v", err)
	}
	first.RanAt = time.Date(2026, 9, 17, 0, 0, 0, 0, time.UTC)
	if err := verify.SaveReport(project, first); err != nil {
		t.Fatal(err)
	}

	// lint fails again: unit is reused, and the stop says so
	out, errOut, code = runVerify(t, root, resumeGit{}, "verify", "S-004")
	if code != 1 {
		t.Fatalf("second run: exit %d\n%s%s", code, out, errOut)
	}
	for _, want := range []string{"\npassed check (", "\nreused tier unit (from 2026-09-17T00:00:00Z)\n", "\nfailed tier lint (", "docs/README.md does not lint"} {
		if !strings.Contains(out, want) {
			t.Errorf("second run's text lacks %q:\n%s", want, out)
		}
	}
	if got := lastLine(out); got != "verify: S-004 stopped at lint (exit 4) (reused 1 tier from 2026-09-17T00:00:00Z)" {
		t.Errorf("second run's last line %q:\n%s", got, out)
	}

	// lint passes: unit is still reused from the first run
	if err := os.WriteFile(marker, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	out, errOut, code = runVerify(t, root, resumeGit{}, "verify", "S-004")
	if code != 0 || !strings.Contains(out, "\nreused tier unit (from 2026-09-17T00:00:00Z)\n") || !strings.Contains(out, "\npassed tier lint (") {
		t.Fatalf("third run: exit %d\n%s%s", code, out, errOut)
	}
	if got := lastLine(out); got != "verify: S-004 passed every step (reused 1 tier from 2026-09-17T00:00:00Z)" {
		t.Errorf("third run's last line %q:\n%s", got, out)
	}

	// every tier passed: both are reused, and --json carries it; the record
	// would answer the third run's verdict at the same commit and run nothing
	// (ADR-0229), so it is cleared for the run to resume
	if err := os.RemoveAll(filepath.Dir(verify.RecordPath(project, "S-004", "0123abc4567"))); err != nil {
		t.Fatal(err)
	}
	out, errOut, code = runVerify(t, root, resumeGit{}, "verify", "S-004")
	if got := lastLine(out); code != 0 || got != "verify: S-004 passed every step (reused 2 tiers from 2026-09-17T00:00:00Z)" {
		t.Errorf("fourth run: exit %d, last line %q\n%s%s", code, got, out, errOut)
	}
	rep, raw := resumeReport(t, root, "S-004")
	if want := "rebase:passed,sync:passed,narrative:passed,check:passed,tier unit:reused,tier lint:reused"; stepStates(rep) != want {
		t.Errorf("steps %s, want %s", stepStates(rep), want)
	}
	if !strings.Contains(raw, `"state": "reused"`) || !strings.Contains(raw, `"reused_from": "2026-09-17T00:00:00Z"`) || !strings.Contains(raw, `"reused_from": "2026-09-17T01:00:00Z"`) {
		t.Errorf("--json should carry the reused states and when each tier ran:\n%s", raw)
	}
	if rep.BaseCommit != "89abcdef0123" {
		t.Errorf("base commit %q", rep.BaseCommit)
	}
}

// commitGit is resumeGit with the branch at head, which descends from
// 0123abc4567 by commits that changed since, and its whole change paths.
type commitGit struct {
	resumeGit
	head, since, paths string
}

func (g commitGit) Run(dir, name string, args ...string) (string, error) {
	switch strings.Join(args, " ") {
	case "rev-parse HEAD":
		return g.head, nil
	case "diff --name-only --diff-filter=d main...HEAD":
		return g.paths, nil
	case "merge-base --is-ancestor 0123abc4567 " + g.head:
		return "", nil
	case "diff --no-renames --name-only 0123abc4567 " + g.head:
		return g.since, nil
	}
	return g.resumeGit.Run(dir, name, args...)
}

func (g commitGit) RunInput(dir, name, _ string, args ...string) (string, error) {
	return g.Run(dir, name, args...)
}

// ADR-0415 §7: after a commit on the branch, the text and --json say of each
// tier that ran again which of the commit's paths selected it, of the first
// reused one which commit it is reused from, and of each which run ran it,
// also when a tier run again fails.
func TestVerifyAfterANewCommitSaysWhyEachTierRanOrDidNot(t *testing.T) {
	t.Parallel()
	root, worktree := verifyFixture(t, "exit 0")
	path := filepath.Join(worktree, "system-flow.yaml")
	manifest, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	marker := filepath.Join(t.TempDir(), "app-fails")
	app := "  - name: app\n    command: [sh, -c, 'test ! -f \"" + marker + "\" || exit 3', app, \"{files}\"]\n    paths: [\"app/**\"]\n"
	if err := os.WriteFile(path, []byte(string(manifest)+app), 0o644); err != nil {
		t.Fatal(err)
	}
	const paths = "app/a.txt\ndocs/README.md"
	out, errOut, code := runVerify(t, root, commitGit{head: "0123abc4567", paths: paths}, "verify", "S-004")
	if code != 0 || !strings.Contains(out, "\npassed tier unit (") || !strings.Contains(out, "\npassed tier app (") {
		t.Fatalf("first run: exit %d\n%s%s", code, out, errOut)
	}

	// the commit changes app/ alone, and its tier fails
	if err := os.WriteFile(marker, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	git := commitGit{head: "89abcde4567", since: "app/a.txt", paths: paths}
	const (
		reusedNote = "reused from 0123abc: the 1 path the branch's new commits since changed selects none of the tiers reused"
		ranNote    = "run again: 1 path the branch's new commits since 0123abc changed selects it: app/a.txt"
	)
	out, errOut, code = runVerify(t, root, git, "verify", "S-004")
	if code != 1 || !strings.Contains(out, "\nreused tier unit (from 2026-09-17T01:00:00Z)\n    "+reusedNote+"\n") ||
		!strings.Contains(out, "\nfailed tier app (") || !strings.Contains(out, ")\n    "+ranNote+"\n") {
		t.Errorf("the run whose tier fails: exit %d\n%s%s", code, out, errOut)
	}
	if got := lastLine(out); got != "verify: S-004 stopped at app (exit 3) (reused 1 tier from 2026-09-17T01:00:00Z)" {
		t.Errorf("last line %q", got)
	}

	// from the first run again, the tier passes, and --json says the same
	if err := os.Remove(marker); err != nil {
		t.Fatal(err)
	}
	if out, errOut, code = runVerify(t, root, commitGit{head: "0123abc4567", paths: paths}, "verify", "S-004", "--fresh"); code != 0 {
		t.Fatalf("the first commit again: exit %d\n%s%s", code, out, errOut)
	}
	out, errOut, code = runVerify(t, root, git, "verify", "S-004", "--json")
	var rep verify.Report
	if err := json.Unmarshal([]byte(out), &rep); err != nil || code != 0 {
		t.Fatalf("--json: exit %d, %v\n%s%s", code, err, out, errOut)
	}
	unit, ran := rep.Steps[4], rep.Steps[5]
	if unit.Name != "unit" || unit.State != verify.Reused || !unit.Carried || unit.ReusedFrom == nil || unit.Note != reusedNote {
		t.Errorf("the reused tier is %+v", unit)
	}
	if ran.Name != "app" || ran.State != verify.Passed || ran.Carried || ran.ReusedFrom != nil || ran.Note != ranNote {
		t.Errorf("the tier run again is %+v", ran)
	}
	if !strings.Contains(out, `"carried": true`) {
		t.Errorf("--json does not mark the reused tier carried:\n%s", out)
	}
}

// --fresh reaches the story's run: it runs every selected tier where a run
// without it reuses them.
func TestVerifyFreshRunsEveryTier(t *testing.T) {
	t.Parallel()
	root, marker := resumeFixture(t)
	if err := os.WriteFile(marker, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if rep, _ := resumeReport(t, root, "S-004"); stepStates(rep) != "rebase:passed,sync:passed,narrative:passed,check:passed,tier unit:passed,tier lint:passed" {
		t.Fatalf("first run: steps %s", stepStates(rep))
	}

	// lint would fail now, but a run without --fresh does not run it: the
	// record answers the first run's verdict at the same commit (ADR-0229)
	if err := os.Remove(marker); err != nil {
		t.Fatal(err)
	}
	if rep, _ := resumeReport(t, root, "S-004"); !rep.FromRecord || stepStates(rep) != "rebase:passed,sync:passed,narrative:passed,check:passed,tier unit:passed,tier lint:passed" {
		t.Errorf("without --fresh: from the record %v, steps %s", rep.FromRecord, stepStates(rep))
	}
	out, errOut, code := runVerify(t, root, resumeGit{}, "verify", "S-004", "--fresh")
	if code != 1 || !strings.Contains(out, "\npassed tier unit (") || strings.Contains(out, "reused") {
		t.Errorf("--fresh: exit %d, want 1 with every tier run\n%s%s", code, out, errOut)
	}
	if got := lastLine(out); got != "verify: S-004 stopped at lint (exit 4)" {
		t.Errorf("--fresh: last line %q:\n%s", got, out)
	}
}

// queueFixture is verifyFixture whose worktree's manifest adds two tiers
// marked queue for the files under docs/, integration, which covers unit,
// and smoke; whose main checkout's manifest has accept_reviews as given; and
// whose configuration turns the merge-queue host action on for the roots
// given. It answers the main checkout.
func queueFixture(t *testing.T, acceptReviews bool, roots func(root string) []string) string {
	t.Helper()
	root, worktree := verifyFixture(t, "exit 0")
	tiers := "  - name: integration\n    command: [sh, -c, 'exit 0']\n    paths: [\"docs/**\"]\n    covers: [unit]\n    queue: true\n" +
		"  - name: smoke\n    command: [sh, -c, 'exit 0']\n    paths: [\"docs/**\"]\n    queue: true\n"
	appendFile(t, filepath.Join(worktree, "system-flow.yaml"), tiers)
	if acceptReviews {
		appendFile(t, filepath.Join(root, "system-flow.yaml"), "orchestration:\n  permissions:\n    accept_reviews: true\n")
	}
	cfg, err := json.Marshal(map[string]any{"host_actions": map[string][]string{"merge-queue": roots(root)}})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(configOf(t), cfg, 0o644); err != nil {
		t.Fatal(err)
	}
	return root
}

// appendFile appends text to the file at path.
func appendFile(t *testing.T, path, text string) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, append(data, text...), 0o644); err != nil {
		t.Fatal(err)
	}
}

// ADR-0174: while the merge queue can batch for the project, flai verify
// leaves the tiers marked queue to it, naming each in its step and on the
// last line, and passes; unit, which a queue tier covers, runs. With --all,
// or with the host action or accept_reviews off, every tier runs as before.
func TestVerifyLeavesTheQueueTiersToTheMergeQueueWhileItCanBatch(t *testing.T) {
	t.Parallel()
	this := func(root string) []string { return []string{root} }
	root := queueFixture(t, true, this)
	out, errOut, code := runVerify(t, root, verifyGit{}, "verify", "S-004")
	if code != 0 {
		t.Fatalf("exit %d\n%s%s", code, out, errOut)
	}
	for _, want := range []string{"\npassed tier unit (", "\nqueued tier integration: left to the merge queue\n", "\nqueued tier smoke: left to the merge queue\n"} {
		if !strings.Contains(out, want) {
			t.Errorf("text lacks %q:\n%s", want, out)
		}
	}
	if got := lastLine(out); got != "verify: S-004 passed every step, integration and smoke left to the merge queue" {
		t.Errorf("last line %q:\n%s", got, out)
	}
	queued := "rebase:passed,sync:passed,narrative:passed,check:passed,tier unit:passed,tier integration:queued,tier smoke:queued"
	for _, args := range [][]string{{"S-004"}, {"S-004", "--last"}} {
		rep := verifyReport(t, root, 0, args...)
		if got := stepStates(rep); got != queued || !rep.Passed || rep.Steps[4].CoveredBy != "" {
			t.Errorf("verify %v: steps %s, want %s; unit %+v", args, got, queued, rep.Steps[4])
		}
		if rep.QueueOff != "" {
			t.Errorf("verify %v: queue_off %q, want none while the queue batches", args, rep.QueueOff)
		}
	}
	if strings.Contains(out, "ran here") {
		t.Errorf("text says the queue tiers ran here while the queue batches:\n%s", out)
	}
	if acts := verifyActionsT4493(t, root, "S-004"); acts != nil {
		t.Errorf("actions %+v while the queue batches, want none", acts)
	}

	ran := "rebase:passed,sync:passed,narrative:passed,check:passed,tier unit:skipped,tier integration:passed,tier smoke:passed"
	out, errOut, code = runVerify(t, root, verifyGit{}, "verify", "S-004", "--all")
	if code != 0 || strings.Contains(out, "merge queue") || lastLine(out) != "verify: S-004 passed every step" {
		t.Errorf("--all: exit %d, want 0 with every tier run\n%s%s", code, out, errOut)
	}
	if rep := verifyReport(t, root, 0, "S-004", "--all"); stepStates(rep) != ran || rep.QueueOff != "" {
		t.Errorf("--all: steps %s, want %s; queue_off %q, want none", stepStates(rep), ran, rep.QueueOff)
	}

	// S-0466: I-0148's cause, a configuration without the host action, runs
	// the queue tiers; the run says so, and why, before its last line
	ranHere := "\ntiers integration and smoke ran here, not left to the merge queue: "
	for _, tc := range []struct {
		name          string
		acceptReviews bool
		roots         func(root string) []string
		why           func(t *testing.T, root string) string
		// acts are the actions the report carries, B18's Turn on for the
		// host action, and none for what no button changes (ADR-0402)
		acts []actions.Action
	}{
		{"the host action off", true, func(string) []string { return nil }, hostActionOff, []actions.Action{actions.TurnOn("merge-queue")}},
		{"the host action on for another project", true, func(string) []string { return []string{"/elsewhere"} }, hostActionOff, []actions.Action{actions.TurnOn("merge-queue")}},
		{"accept_reviews off", false, this, func(*testing.T, string) string {
			return "orchestration.permissions.accept_reviews is off in the main checkout's system-flow.yaml"
		}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := queueFixture(t, tc.acceptReviews, tc.roots)
			want := ranHere + tc.why(t, root) + "\n"
			out, errOut, code := runVerify(t, root, verifyGit{}, "verify", "S-004")
			if code != 0 || !strings.Contains(out, want) {
				t.Errorf("exit %d, want 0 with the line %q\n%s%s", code, want, out, errOut)
			}
			if got := lastLine(out); got != "verify: S-004 passed every step" {
				t.Errorf("last line %q:\n%s", got, out)
			}
			for _, args := range [][]string{{"S-004"}, {"S-004", "--last"}} {
				rep := verifyReport(t, root, 0, args...)
				if stepStates(rep) != ran {
					t.Errorf("verify %v: steps %s, want %s", args, stepStates(rep), ran)
				}
				if got := "\n" + rep.QueueOff + "\n"; got != want {
					t.Errorf("verify %v: queue_off %q, want %q", args, got, want)
				}
			}
			if out, _, _ := runVerify(t, root, verifyGit{}, "verify", "S-004", "--all"); strings.Contains(out, "ran here") {
				t.Errorf("--all says why the queue tiers ran:\n%s", out)
			}
			if got := verifyActionsT4493(t, root, "S-004"); !reflect.DeepEqual(got, tc.acts) {
				t.Errorf("actions %+v, want %+v", got, tc.acts)
			}
			if got := verifyActionsT4493(t, root, "S-004", "--record-issues"); !reflect.DeepEqual(got, tc.acts) {
				t.Errorf("--record-issues: actions %+v, want %+v", got, tc.acts)
			}
			if got := verifyActionsT4493(t, root, "S-004", "--all"); got != nil {
				t.Errorf("--all: actions %+v, want none, since no tier ran here for the queue's sake", got)
			}
		})
	}
}

// verifyActionsT4493 are the actions flai verify --json prints beside the
// story's report in dir, run with args, re-made from their method and
// params, so that they compare with what a constructor makes; nil when the
// output has no actions key.
func verifyActionsT4493(t *testing.T, dir string, args ...string) []actions.Action {
	t.Helper()
	out, errOut, code := runVerify(t, dir, verifyGit{}, append([]string{"verify", "--json"}, args...)...)
	if code != 0 {
		t.Fatalf("flai verify %v: exit %d\n%s%s", args, code, out, errOut)
	}
	var got struct {
		Steps   []json.RawMessage `json:"steps"`
		Actions []actions.Action  `json:"actions"`
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil || got.Steps == nil {
		t.Fatalf("flai verify %v: not the report: %v\n%s", args, err, out)
	}
	for i, a := range got.Actions {
		if a.Method == "settings.action" {
			got.Actions[i] = actions.TurnOn(fmt.Sprint(a.Params["action"]))
			if !reflect.DeepEqual(a.Params, map[string]any{"action": a.Params["action"], "on": true}) || a.Label != got.Actions[i].Label || a.Follow != got.Actions[i].Follow {
				t.Errorf("flai verify %v: action %+v is not Turn on's", args, a)
			}
		}
	}
	return got.Actions
}

// hostActionOff is why the merge queue cannot batch for the project at root
// whose configuration, t's, lacks the merge-queue host action for it
// (S-0466).
func hostActionOff(t *testing.T, root string) string {
	return "the merge-queue host action is off for " + root + " in the configuration " + configOf(t) +
		"; turn it on there with flai serve enable merge-queue in a shell on the host, or run flai with --config naming the configuration flai serve reads"
}

// ADR-0174: the last line names the tiers left to the merge queue before
// what it reused, which the close-out reads from the line's end.
func TestVerifyOutcomeNamesTheQueuedTiersBeforeTheReused(t *testing.T) {
	t.Parallel()
	from := time.Date(2026, 9, 17, 1, 0, 0, 0, time.UTC)
	tier := func(name string, state verify.State) verify.Step {
		s := verify.Step{Name: name, Tier: true, State: state}
		if state == verify.Reused {
			s.ReusedFrom = &from
		}
		return s
	}
	for _, tc := range []struct {
		steps []verify.Step
		want  string
	}{
		{[]verify.Step{tier("unit", verify.Passed)}, "verify: S-004 passed every step"},
		{[]verify.Step{tier("unit", verify.Passed), tier("smoke", verify.Queued)}, "verify: S-004 passed every step, smoke left to the merge queue"},
		{[]verify.Step{tier("unit", verify.Reused), tier("a", verify.Queued), tier("b", verify.Queued), tier("c", verify.Queued)},
			"verify: S-004 passed every step, a, b and c left to the merge queue (reused 1 tier from 2026-09-17T01:00:00Z)"},
	} {
		if got := verifyOutcome(verify.Report{Story: "S-004", Passed: true, Steps: tc.steps}, false); got != tc.want {
			t.Errorf("outcome %q, want %q", got, tc.want)
		}
	}
}

// ADR-0330: the last check judged as the acceptance does ends, when main
// sends tiers back, with the line the close-out reads them from, and every
// other stop at sync as before.
func TestVerifyOutcomeNamesWhatAMovedMainSendsBack(t *testing.T) {
	t.Parallel()
	sync := []verify.Step{{Name: verify.StepRebase, State: verify.Passed}, {Name: verify.StepSync, State: verify.Failed}}
	for _, tc := range []struct {
		rep  verify.Report
		want string
	}{
		{verify.Report{Story: "S-004", StoppedAt: verify.StepSync, Steps: sync, SentBack: "sends back go-test, markdown for flai/z.go, design/a.md"},
			"verify: S-004 stopped at sync (sends back go-test, markdown for flai/z.go, design/a.md)"},
		{verify.Report{Story: "S-004", StoppedAt: verify.StepSync, Steps: sync}, "verify: S-004 stopped at sync (failed)"},
		{verify.Report{Story: "S-004", Passed: true, Steps: []verify.Step{{Name: verify.StepRebase, State: verify.Passed}, {Name: verify.StepSync, State: verify.Passed}}},
			"verify: S-004 passed every step"},
	} {
		if got := verifyOutcome(tc.rep, false); got != tc.want {
			t.Errorf("outcome %q, want %q", got, tc.want)
		}
	}
}

// ADR-0233: a tier marked queue that ran here, or was reused, says after its
// duration why it was not left to the merge queue; one left to it, and a
// tier that is not marked queue, say nothing of it; the help says when such
// a tier runs here.
func TestVerifyTextNamesWhyAQueueTierRanHere(t *testing.T) {
	t.Parallel()
	from := time.Date(2026, 10, 31, 9, 0, 0, 0, time.UTC)
	rep := verify.Report{Story: "S-004", Passed: true, Steps: []verify.Step{
		{Name: "go-test", Tier: true, State: verify.Passed, Duration: "2s"},
		{Name: "integration", Tier: true, State: verify.Passed, Duration: "12m0s", RanFor: "its when flai/** matches flai/internal/verify"},
		{Name: "lint", Tier: true, State: verify.Reused, ReusedFrom: &from, RanFor: "its when **/*.go matches flai/cmd/verify.go"},
		{Name: "smoke", Tier: true, State: verify.Queued},
	}}
	want := "passed tier go-test (2s)\n" +
		"passed tier integration (12m0s): ran here, its when flai/** matches flai/internal/verify\n" +
		"reused tier lint (from 2026-10-31T09:00:00Z): ran here, its when **/*.go matches flai/cmd/verify.go\n" +
		"queued tier smoke: left to the merge queue\n" +
		"verify: S-004 passed every step, smoke left to the merge queue (reused 1 tier from 2026-10-31T09:00:00Z)\n"
	if got := verifyText(rep, nil, false, verify.DefaultMax); got != want {
		t.Errorf("text\n%s\nwant\n%s", got, want)
	}
	long := strings.Join(strings.Fields(newVerifyCmd(&app{}).Long), " ")
	for _, said := range []string{"whose when matches one of the story's touches", "the batch runs it again", "ran_for (ADR-0233)"} {
		if !strings.Contains(long, said) {
			t.Errorf("the help does not say %q", said)
		}
	}
}

// taggedGit is verifyGit in a project whose history holds the flai release
// tags given.
type taggedGit struct {
	verifyGit
	tags string
}

func (g taggedGit) Run(dir, name string, args ...string) (string, error) {
	if strings.Join(args, " ") == "tag --merged HEAD --list flai/v*" {
		return g.tags, nil
	}
	return g.verifyGit.Run(dir, name, args...)
}

func (g taggedGit) RunInput(dir, name, _ string, args ...string) (string, error) {
	return g.Run(dir, name, args...)
}

// I-0141, ADR-0158: flai verify refuses tiers its flai does not take, in the
// story's worktree, naming both versions and the upgrade when the history
// holds a newer flai release, and the manifest's fix when it does not.
func TestVerifySaysTheFlaiIsOlderThanTheProjectWhenTheTiersRefuse(t *testing.T) {
	root, worktree := verifyFixture(t, "exit 0")
	path := filepath.Join(worktree, "system-flow.yaml")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(strings.Replace(string(data), `"{files}"]`, `"{dependents}"]`, 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	was := buildinfo.Version
	t.Cleanup(func() { buildinfo.Version = was })
	// the log line quotes the tier's name, so the problem is matched without it
	const problem = "argument {dependents} is not a placeholder flai fills"
	// each case its own running version, as FlaiOutdated keeps an answer per
	// root and version for a minute
	for _, c := range []struct {
		version string
		want    []string
		not     string
	}{
		{"1.40.1", []string{"verify S-004: ", "tests[0].command", problem, "this flai is 1.40.1, older than flai 1.49.0 in the project's history", "upgrade it with flai host upgrade"}, "flai manifest set tests="},
		{"1.49.0", []string{"verify S-004: ", "tests[0].command", problem, "flai manifest set tests="}, "upgrade it"},
	} {
		buildinfo.Version = c.version
		out, errOut, code := runVerify(t, root, taggedGit{tags: "flai/v1.40.1\nflai/v1.49.0\n"}, "verify", "S-004")
		if code != exitVerifyUnusable || out != "" {
			t.Errorf("flai %s: exit %d, want %d\nout %q\nerr %q", c.version, code, exitVerifyUnusable, out, errOut)
		}
		for _, want := range c.want {
			if !strings.Contains(errOut, want) {
				t.Errorf("flai %s: %q, want it to say %q", c.version, errOut, want)
			}
		}
		if strings.Contains(errOut, c.not) {
			t.Errorf("flai %s: %q, want it not to say %q", c.version, errOut, c.not)
		}
	}
}

// S-0546 criterion 2, ADR-0229 §5: a run at a commit the record holds a
// passing verdict for answers it and runs nothing, saying so on the last
// line, which keeps the close-out's wording before it; --record-issues
// records nothing for it, and --fresh runs.
func TestVerifyAnswersAPassingVerdictFromTheRecordAndSaysSo(t *testing.T) {
	fail := filepath.Join(t.TempDir(), "fail")
	root, worktree := verifyFixture(t, `test ! -e "`+fail+`"`)
	out, errOut, code := runVerify(t, root, resumeGit{}, "verify", "S-004", "--record-issues")
	if code != 0 || !strings.Contains(out, "\nrecorded epic.lags-stories outside S-004 in I-") || strings.Contains(out, "the record") {
		t.Fatalf("the run that records: exit %d\n%s%s", code, out, errOut)
	}
	issues := issueFiles(t, worktree)
	// the tier would fail now, but the record answers and nothing runs
	if err := os.WriteFile(fail, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	out, errOut, code = runVerify(t, root, resumeGit{}, "verify", "S-004", "--record-issues")
	if want := "verify: S-004 passed every step (answered from the record of 2026-09-17T01:00:00Z at 0123abc; ran nothing)"; code != 0 || lastLine(out) != want {
		t.Errorf("the answer from the record: exit %d, last line %q, want %q\n%s%s", code, lastLine(out), want, out, errOut)
	}
	if strings.Contains(out, "\nrecorded ") || strings.Join(issueFiles(t, worktree), ",") != strings.Join(issues, ",") {
		t.Errorf("an answer from the record recorded notes:\n%s", out)
	}
	if rep, _ := resumeReport(t, root, "S-004"); !rep.FromRecord || !rep.Passed {
		t.Errorf("--json carries from_record: %+v", rep)
	}
	out, errOut, code = runVerify(t, root, resumeGit{}, "verify", "S-004", "--fresh")
	if code != 1 || strings.Contains(out, "the record") || lastLine(out) != "verify: S-004 stopped at unit (exit 1)" {
		t.Errorf("--fresh runs: exit %d\n%s%s", code, out, errOut)
	}
}

// suitesFixture is verifyFixture whose worktree's unit tier is in the suite
// behavior beside a lint tier in static, each for docs/, and whose main
// checkout's workflow file is the baseline with the move to review verifying
// review instead of every suite. It answers the main checkout, and sets the
// move's verify.
func suitesFixture(t *testing.T, review string) (root string, setReview func(string)) {
	t.Helper()
	root, worktree := verifyFixture(t, "exit 0")
	path := filepath.Join(worktree, "system-flow.yaml")
	manifest, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	lint := "  - name: lint\n    suite: static\n    command: [sh, -c, 'exit 0']\n    paths: [\"docs/**\"]\n"
	suited := strings.Replace(string(manifest), "  - name: unit\n", "  - name: unit\n    suite: behavior\n", 1) + lint
	if err := os.WriteFile(path, []byte(suited), 0o644); err != nil {
		t.Fatal(err)
	}
	baseline, err := os.ReadFile("../internal/workflow/baseline/board.md")
	if err != nil {
		t.Fatal(err)
	}
	const toReview = "    verify: {suites: all, severity: warn}\n"
	if !strings.Contains(string(baseline), toReview) {
		t.Fatalf("the baseline board has no %q", toReview)
	}
	board := filepath.Join(root, "design", "workflows", "board.md")
	setReview = func(verify string) {
		t.Helper()
		if err := os.WriteFile(board, []byte(strings.Replace(string(baseline), toReview, "    verify: "+verify+"\n", 1)), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	setReview(review)
	return root, setReview
}

// S-0807 criterion 2, ADR-0312 §2: flai verify runs the tiers of the suites
// the moves out of the story's state need, names them on a line before the
// outcome and in --json, and with --all runs every suite's and names none.
func TestVerifyRunsTheSuitesTheMovesOutOfTheStorysStateNeed(t *testing.T) {
	t.Parallel()
	root, _ := suitesFixture(t, "[behavior]")
	out, errOut, code := runVerify(t, root, verifyGit{}, "verify", "S-004")
	if code != 0 || !strings.Contains(out, "\npassed tier unit (") || strings.Contains(out, "tier lint") {
		t.Fatalf("the needed suite: exit %d, want unit alone\n%s%s", code, out, errOut)
	}
	if want := "\npassed tier unit (0s)\nsuites behavior: those the moves out of the story's state need\n"; !strings.Contains(out, want) || lastLine(out) != "verify: S-004 passed every step" {
		t.Errorf("text should name the suites after the steps and before the outcome, %q:\n%s", want, out)
	}
	if rep := verifyReport(t, root, 0, "S-004"); strings.Join(rep.Suites, ",") != "behavior" || !strings.HasSuffix(stepStates(rep), ",check:passed,tier unit:passed") {
		t.Errorf("--json: suites %q, steps %s", rep.Suites, stepStates(rep))
	}
	out, errOut, code = runVerify(t, root, verifyGit{}, "verify", "S-004", "--all")
	if code != 0 || !strings.Contains(out, "\npassed tier unit (") || !strings.Contains(out, "\npassed tier lint (") || strings.Contains(out, "suites ") {
		t.Errorf("--all: exit %d, want every suite and no suites line\n%s%s", code, out, errOut)
	}
	if rep := verifyReport(t, root, 0, "S-004", "--all"); rep.Suites != nil {
		t.Errorf("--all names the suites %q", rep.Suites)
	}
}

// S-0807 criteria 2 and 4: a workflow file whose move to review verifies all,
// as the baseline does, runs every suite and prints what it printed before
// suites, with no suites line and none in --json.
func TestVerifyOnTheBaselineRunsEverySuiteAsBefore(t *testing.T) {
	t.Parallel()
	root, _ := suitesFixture(t, "{suites: all, severity: warn}")
	out, errOut, code := runVerify(t, root, verifyGit{}, "verify", "S-004")
	if code != 0 || !strings.Contains(out, "\npassed tier unit (") || !strings.Contains(out, "\npassed tier lint (") || strings.Contains(out, "suites ") {
		t.Errorf("the baseline: exit %d, want every suite and no suites line\n%s%s", code, out, errOut)
	}
	if rep := verifyReport(t, root, 0, "S-004"); rep.Suites != nil {
		t.Errorf("the baseline names the suites %q", rep.Suites)
	}
}

// S-0807 criterion 2, ADR-0229 §5: flai verify answers from the record only
// when it holds a passing verdict at the head for every suite the run
// selects tiers of: a run of behavior answers behavior again, but not
// behavior and static, which runs lint; then --all answers from the record.
func TestVerifyAnswersFromTheRecordOnlyWhenEveryNeededSuitePassedThere(t *testing.T) {
	t.Parallel()
	root, setReview := suitesFixture(t, "[behavior]")
	if out, errOut, code := runVerify(t, root, resumeGit{}, "verify", "S-004"); code != 0 || strings.Contains(out, "the record") {
		t.Fatalf("the run of behavior: exit %d\n%s%s", code, out, errOut)
	}
	if rep, _ := resumeReport(t, root, "S-004"); !rep.FromRecord || strings.Join(rep.Suites, ",") != "behavior" {
		t.Errorf("behavior again: from the record %v, suites %q; want it answered, naming behavior", rep.FromRecord, rep.Suites)
	}
	setReview("[behavior, static]")
	rep, _ := resumeReport(t, root, "S-004")
	if rep.FromRecord || strings.Join(rep.Suites, ",") != "behavior,static" || !strings.HasSuffix(stepStates(rep), ",tier unit:reused,tier lint:passed") {
		t.Errorf("behavior and static: from the record %v, suites %q, steps %s; want lint run and unit reused", rep.FromRecord, rep.Suites, stepStates(rep))
	}
	if rep, _ := resumeReport(t, root, "S-004", "--all"); !rep.FromRecord || rep.Suites != nil {
		t.Errorf("--all after both: from the record %v, suites %q; want every suite answered", rep.FromRecord, rep.Suites)
	}
}

// takeCloseOut stands in for flai serve: it waits for the close-out request
// of the fixture's S-004 in the project's cache dir, takes it, and answers
// with what answer makes of it. The request it read arrives on the channel,
// which is closed when none came within five seconds. It ends before t does,
// as standIn says.
func takeCloseOut(t *testing.T, cacheDir string, answer func(closeout.Request) closeout.Answer) <-chan closeout.Request {
	t.Helper()
	return takeCloseOutOf(t, cacheDir, "S-004", answer)
}

// takeCloseOutOf is takeCloseOut for story's request.
func takeCloseOutOf(t *testing.T, cacheDir, story string, answer func(closeout.Request) closeout.Answer) <-chan closeout.Request {
	t.Helper()
	dir := closeout.Dir(cacheDir)
	return standIn(t, func() (req closeout.Request, ok bool, err error) {
		taken := closeout.File(dir, story, closeout.TakenSuffix)
		if err := os.Rename(closeout.File(dir, story, closeout.RequestSuffix), taken); errors.Is(err, os.ErrNotExist) {
			return req, false, nil
		} else if err != nil {
			return req, false, err
		}
		data, err := os.ReadFile(taken)
		if err == nil {
			err = json.Unmarshal(data, &req)
		}
		return req, err == nil, err
	}, func(req closeout.Request) {
		if err := closeout.WriteAnswer(dir, answer(req)); err != nil {
			t.Errorf("the answer: %v", err)
		}
	})
}

// S-0546 criterion 1, ADR-0229 §1: flai verify --job runs nothing here: it
// asks flai serve for the close-out as this agent, with the message, --all,
// and --fresh, and prints the job's id at once, what to wait for, and where
// its output is; a job of the story already running is answered with its
// id, and --json prints the answer.
func TestVerifyJobAsksFlaiServeAndPrintsTheJobAtOnce(t *testing.T) {
	root, _ := verifyFixture(t, "exit 7")
	t.Setenv("FLAI_AGENT", "agent-S-0004")
	cache := openProject(t, root).CacheDir()
	log := closeout.LogPath(cache, "S-004")
	got := takeCloseOut(t, cache, func(r closeout.Request) closeout.Answer {
		return closeout.Answer{Job: r.Story + "-20261031T090000Z", Story: r.Story, Started: true, Log: log}
	})
	out, errOut, code := runVerify(t, root, verifyGit{}, "verify", "S-4", "--job", "-m", "feat: close out", "--all", "--fresh")
	want := "close-out job S-004-20261031T090000Z started for S-004: wait for its verified event (wait_for_events), then read it with flai verify S-004 --last; its output is in " + log + "\n"
	if code != 0 || out != want {
		t.Errorf("the job started: exit %d\n%q\nwant %q\n%s", code, out, want, errOut)
	}
	if req := <-got; req.Story != "S-004" || req.By != "agent-S-0004" || req.Message != "feat: close out" || !req.All || !req.Fresh {
		t.Errorf("the request flai serve read: %+v", req)
	}
	if _, ok, err := verify.LastReport(openProject(t, root), "S-004"); ok || err != nil {
		t.Errorf("--job ran a verify here: %v %v", ok, err)
	}

	takeCloseOut(t, cache, func(r closeout.Request) closeout.Answer {
		return closeout.Answer{Job: r.Story + "-20261031T090000Z", Story: r.Story, Log: log}
	})
	out, errOut, code = runVerify(t, root, verifyGit{}, "verify", "S-004", "--job")
	if code != 0 || !strings.HasPrefix(out, "close-out job S-004-20261031T090000Z is already running for S-004: wait for its verified event") {
		t.Errorf("the job already running: exit %d\n%s%s", code, out, errOut)
	}

	takeCloseOut(t, cache, func(r closeout.Request) closeout.Answer {
		return closeout.Answer{Job: r.Story + "-20261031T090000Z", Story: r.Story, Started: true, Log: log}
	})
	out, errOut, code = runVerify(t, root, verifyGit{}, "verify", "S-004", "--job", "--json")
	var ans closeout.Answer
	if err := json.Unmarshal([]byte(out), &ans); err != nil || code != 0 || ans.Job != "S-004-20261031T090000Z" || !ans.Started {
		t.Errorf("--json: exit %d %v\n%s%s", code, err, out, errOut)
	}
}

// S-0546 criterion 2: flai verify --job at a commit the record holds a
// verdict for prints it, saying it came from the record, and exits as a
// verify that passed does.
func TestVerifyJobAnsweredFromTheRecordSaysSo(t *testing.T) {
	root, _ := verifyFixture(t, "exit 0")
	ranAt := time.Date(2026, 10, 31, 9, 0, 0, 0, time.UTC)
	takeCloseOut(t, openProject(t, root).CacheDir(), func(r closeout.Request) closeout.Answer {
		return closeout.Answer{Story: r.Story, Recorded: true, Verdict: closeout.VerdictPassed, Commit: "0123abc4567", RanAt: ranAt}
	})
	out, errOut, code := runVerify(t, root, verifyGit{}, "verify", "S-004", "--job")
	if code != 0 || out != "S-004 passed from the record of 2026-10-31T09:00:00Z at 0123abc; ran nothing\n" {
		t.Errorf("the answer from the record: exit %d %q\n%s", code, out, errOut)
	}
}

// I-0388, ADR-0320 §2: a request flai serve holds until it has restarted on
// a newer flai is printed with its reason and exits 0, as a job started.
func TestVerifyJobHeldPrintsWhyAndExitsZero(t *testing.T) {
	root, _ := verifyFixture(t, "exit 7")
	why := "flai serve upgrades flai once the jobs it runs end, and starts S-004's close-out once it has restarted"
	takeCloseOut(t, openProject(t, root).CacheDir(), func(r closeout.Request) closeout.Answer {
		return closeout.Answer{Story: r.Story, Held: true, Reason: why}
	})
	out, errOut, code := runVerify(t, root, verifyGit{}, "verify", "S-004", "--job")
	if code != 0 || out != why+"\n" {
		t.Errorf("a held request: exit %d %q\n%s", code, out, errOut)
	}
}

// ADR-0229 §1: with no flai serve to take the request, flai verify --job
// withdraws it and exits 2, saying to run the close-out yourself; a request
// flai serve refuses exits 2 with its reason.
func TestVerifyJobWithoutFlaiServeIsRefused(t *testing.T) {
	root, _ := verifyFixture(t, "exit 0")
	was := verifyJobWait
	verifyJobWait = closeout.Wait{Take: 50 * time.Millisecond, Poll: 5 * time.Millisecond}
	t.Cleanup(func() { verifyJobWait = was })
	out, errOut, code := runVerify(t, root, verifyGit{}, "verify", "S-004", "--job")
	if code != exitVerifyUnusable || out != "" || !strings.Contains(errOut, "flai serve is not running") || !strings.Contains(errOut, "run the close-out script") {
		t.Errorf("no flai serve: exit %d %q\n%s", code, out, errOut)
	}
	cache := openProject(t, root).CacheDir()
	if _, err := os.Stat(closeout.File(closeout.Dir(cache), "S-004", closeout.RequestSuffix)); !os.IsNotExist(err) {
		t.Errorf("the request was not withdrawn: %v", err)
	}

	verifyJobWait = was
	takeCloseOut(t, cache, func(r closeout.Request) closeout.Answer {
		return closeout.Answer{Story: r.Story, Reason: "S-004 has no worktree here, so its close-out cannot run"}
	})
	out, errOut, code = runVerify(t, root, verifyGit{}, "verify", "S-004", "--job")
	if code != exitVerifyUnusable || out != "" || !strings.Contains(errOut, "so its close-out cannot run") {
		t.Errorf("a refusal: exit %d %q\n%s", code, out, errOut)
	}
}

// I-0572, ADR-0430: when flai serve runs for the project, flai verify --job,
// from the main checkout or the story's worktree, withdraws the request it
// did not take and exits 2 naming its process and saying to ask again, not
// to run the close-out by hand; one that serves another project keeps the
// words of none.
func TestVerifyJobNotTakenByARunningFlaiServeSaysToAskAgain(t *testing.T) {
	root, worktree := verifyFixture(t, "exit 0")
	was := verifyJobWait
	verifyJobWait = closeout.Wait{Take: 50 * time.Millisecond, Poll: 5 * time.Millisecond}
	t.Cleanup(func() { verifyJobWait = was })
	writeServeState(t, configOf(t), serve.Status{Connections: map[string]channel.State{root: {}}})
	want := fmt.Sprintf("flai serve (pid %d) runs for this project but did not take the request for S-004's close-out within 50ms: the request is withdrawn and nothing runs for it, so ask again", os.Getpid())
	for _, dir := range []string{root, worktree} {
		out, errOut, code := runVerify(t, dir, verifyGit{}, "verify", "S-004", "--job")
		if code != exitVerifyUnusable || out != "" || !strings.Contains(errOut, want) || strings.Contains(errOut, "not running") || strings.Contains(errOut, "run the close-out") {
			t.Errorf("a running flai serve, asked in %s: exit %d %q\n%s", dir, code, out, errOut)
		}
	}
	if _, err := os.Stat(closeout.File(closeout.Dir(openProject(t, root).CacheDir()), "S-004", closeout.RequestSuffix)); !os.IsNotExist(err) {
		t.Errorf("the request was not withdrawn: %v", err)
	}

	writeServeState(t, configOf(t), serve.Status{Connections: map[string]channel.State{t.TempDir(): {}}})
	if _, errOut, code := runVerify(t, root, verifyGit{}, "verify", "S-004", "--job"); code != exitVerifyUnusable || !strings.Contains(errOut, "flai serve is not running") || !strings.Contains(errOut, "run the close-out script") {
		t.Errorf("a flai serve of another project: exit %d\n%s", code, errOut)
	}
}

// ADR-0430: the MCP server over HTTP reads whether flai serve runs for a
// project from the state beside the host's configuration.
func TestMCPOverHTTPSaysWhetherFlaiServeRunsForTheProject(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	a := &app{configPath: configOf(t), out: io.Discard, errOut: io.Discard, cwd: root}
	opt := a.mcpHTTPOptions(nil, "claude", nil, "")
	if pid, ok := opt.Serves(root); ok {
		t.Errorf("with no flai serve: pid %d runs", pid)
	}
	writeServeState(t, configOf(t), serve.Status{Connections: map[string]channel.State{root: {}}})
	if pid, ok := opt.Serves(root); !ok || pid != os.Getpid() {
		t.Errorf("with flai serve serving the project: %d %v, want %d", pid, ok, os.Getpid())
	}
}

// B17, ADR-0402: the actions flai serve's refusal carries, such as Open the
// narrative of a story whose worktree went while the request was asked, reach
// flai verify --job's fatal event beside the reason, and its JSON answer.
func TestVerifyJobRefusalCarriesFlaiServesActions(t *testing.T) {
	root, _ := verifyFixture(t, "exit 0")
	cache := openProject(t, root).CacheDir()
	why := "S-004 has no worktree at x, so its close-out cannot run: open it with flai stream open S-004, or start the story with flai story start S-004, and ask again"
	refuse := func(r closeout.Request) closeout.Answer {
		return closeout.Answer{Story: r.Story, Reason: why, Actions: []actions.Action{actions.OpenNarrative(r.Story)}}
	}
	takeCloseOut(t, cache, refuse)
	out, errOut, code := runVerify(t, root, verifyGit{}, "verify", "S-004", "--job")
	if code != exitVerifyUnusable || out != "" || !strings.Contains(errOut, "open it with flai stream open S-004") {
		t.Fatalf("a refusal: exit %d %q\n%s", code, out, errOut)
	}
	if acts := fatalActionsT4404(t, errOut); len(acts) != 1 || acts[0]["method"] != "stream.open" {
		t.Errorf("the fatal event's actions %v, want stream.open alone", acts)
	}

	takeCloseOut(t, cache, refuse)
	out, errOut, code = runVerify(t, root, verifyGit{}, "verify", "S-004", "--job", "--json")
	var ans closeout.Answer
	if err := json.Unmarshal([]byte(out), &ans); err != nil || code != exitVerifyUnusable {
		t.Fatalf("--json: exit %d %v\n%s%s", code, err, out, errOut)
	}
	if !reflect.DeepEqual(ans.Actions, []actions.Action{actions.OpenNarrative("S-004")}) || ans.Reason != why {
		t.Errorf("--json's answer %+v, want the reason and stream.open for S-004", ans)
	}
}

// --job goes with neither --last, --sync-only, nor --record-issues, and
// --message only with --job; each is refused with exit 2 and asks nothing.
func TestVerifyRefusesJobFlagsThatDoNotGoTogether(t *testing.T) {
	root, _ := verifyFixture(t, "exit 0")
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"-m", "x"}, "--message is the commit message of the close-out job"},
		{[]string{"--job", "--last"}, "--job asks flai serve for a close-out and --last"},
		{[]string{"--job", "--sync-only"}, "--sync-only runs only the rebase and sync steps"},
		{[]string{"--job", "--record-issues"}, "records the notes outside the story itself"},
	} {
		out, errOut, code := runVerify(t, root, verifyGit{}, append([]string{"verify", "S-004"}, c.args...)...)
		if code != exitVerifyUnusable || out != "" || !strings.Contains(errOut, c.want) {
			t.Errorf("%v: exit %d %q\n%s", c.args, code, out, errOut)
		}
	}
	if _, err := os.Stat(closeout.Dir(openProject(t, root).CacheDir())); !os.IsNotExist(err) {
		t.Errorf("a refusal asked flai serve: %v", err)
	}
}

// I-0256, ADR-0278 §5: run as the orchestrator with its configuration in a
// role's cache folder, as its container runs it, flai verify refuses to run
// the story's tiers, before it runs any, naming the MCP tools verify and
// accept and flai verify --last; --last still reads the record and --job
// still asks flai serve. A story's agent with the same configuration runs
// its tiers as before.
func TestVerifyRefusesTheOrchestratorsTiersInARolesContainer(t *testing.T) {
	root, _ := verifyFixture(t, "exit 0")
	roleCacheConfig(t, root, "orchestrate")
	t.Setenv("FLAI_ROLE", "orchestrate")
	for _, args := range [][]string{{"verify", "S-004"}, {"verify", "S-004", "--all"}, {"verify", "S-004", "--fresh", "--json"}} {
		_, errOut, code := runVerify(t, root, verifyGit{}, args...)
		if code != exitVerifyUnusable {
			t.Errorf("flai %v in the orchestrator's container: exit %d, want %d\n%s", args, code, exitVerifyUnusable, errOut)
		}
		for _, want := range []string{"the host's actions cannot be read in a role's container", "the MCP tool verify", "flai verify S-004 --last", "the MCP tool accept", "ADR-0278"} {
			if !strings.Contains(errOut, want) {
				t.Errorf("flai %v: the refusal must say %q:\n%s", args, want, errOut)
			}
		}
	}
	if _, ok, err := verify.LastReport(openProject(t, root), "S-004"); ok || err != nil {
		t.Errorf("a refused verify ran: %v %v", ok, err)
	}

	out, errOut, code := runVerify(t, root, verifyGit{}, "verify", "S-004", "--last")
	if code != 0 || out != "verify: S-004 has no stored result; run flai verify S-004\n" {
		t.Errorf("--last reads the record in the container: exit %d %q %s", code, out, errOut)
	}
	cache := openProject(t, root).CacheDir()
	takeCloseOut(t, cache, func(r closeout.Request) closeout.Answer {
		return closeout.Answer{Job: r.Story + "-20261110T090000Z", Story: r.Story, Started: true, Log: closeout.LogPath(cache, r.Story)}
	})
	out, errOut, code = runVerify(t, root, verifyGit{}, "verify", "S-004", "--job")
	if code != 0 || !strings.HasPrefix(out, "close-out job S-004-20261110T090000Z started for S-004") {
		t.Errorf("--job asks flai serve from the container: exit %d %q %s", code, out, errOut)
	}

	t.Setenv("FLAI_ROLE", "")
	out, errOut, code = runVerify(t, root, verifyGit{}, "verify", "S-004")
	if code != 0 || lastLine(out) != "verify: S-004 passed every step" {
		t.Errorf("a story's agent with that configuration runs its tiers: exit %d\n%s%s", code, out, errOut)
	}
}

// pathWithin counts only a path below the folder, not the folder itself, a
// sibling sharing its prefix, or a path that climbs out of it.
func TestPathWithinTheRolesCacheFolders(t *testing.T) {
	t.Parallel()
	dir := filepath.Join(t.TempDir(), ".flai-cache", "agents")
	for path, want := range map[string]bool{
		filepath.Join(dir, "orchestrate", "flai", "config.json"): true,
		filepath.Join(dir, "plan", "config.json"):                true,
		dir:                                     false,
		dir + "-other/orchestrate/config.json":  false,
		filepath.Join(dir, "..", "config.json"): false,
		filepath.Join(dir, "orchestrate", "..", "..", "x", "config.json"): false,
		filepath.Join(t.TempDir(), "config.json"):                         false,
	} {
		if got := pathWithin(dir, path); got != want {
			t.Errorf("pathWithin(%s, %s) = %v, want %v", dir, path, got, want)
		}
	}
}

// A path below the folder counts whichever of the two is named through a
// symbolic link, as a folder below macOS's /var is; one that only leads to
// another folder does not (S-0928).
func TestPathWithinFollowsSymbolicLinks(t *testing.T) {
	t.Parallel()
	real, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(real, link); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"agents/S-0001/config.json", "other/config.json"} {
		path := filepath.Join(real, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("{}\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, c := range []struct {
		dir, path string
		want      bool
	}{
		{filepath.Join(real, "agents"), filepath.Join(link, "agents", "S-0001", "config.json"), true},
		{filepath.Join(link, "agents"), filepath.Join(real, "agents", "S-0001", "config.json"), true},
		{filepath.Join(real, "agents"), filepath.Join(link, "other", "config.json"), false},
		{filepath.Join(link, "agents"), filepath.Join(real, "agents"), false},
	} {
		if got := pathWithin(c.dir, c.path); got != c.want {
			t.Errorf("pathWithin(%s, %s) = %v, want %v", c.dir, c.path, got, c.want)
		}
	}
}

// verifyKlusterGit is verifyGit with S-004's branch at head, which the
// kluster step judges the namespace's record against.
type verifyKlusterGit struct {
	verifyGit
	head string
}

func (g verifyKlusterGit) Run(dir, name string, args ...string) (string, error) {
	if strings.Join(args, " ") == "rev-parse --verify --quiet refs/heads/story/S-004^{commit}" {
		return g.head + "\n", nil
	}
	return g.verifyGit.Run(dir, name, args...)
}

func (g verifyKlusterGit) RunInput(dir, name, _ string, args ...string) (string, error) {
	return g.Run(dir, name, args...)
}

// verifyKlusterFixture is verifyFixture whose main checkout's manifest has
// a kluster: block naming a deploy, with the kluster and checks host actions
// on for it. It answers the main checkout.
func verifyKlusterFixture(t *testing.T) string {
	t.Helper()
	root, _ := verifyFixture(t, "exit 0")
	appendFile(t, filepath.Join(root, "system-flow.yaml"), "kluster:\n  config: integration/kluster.yaml\n  deploy: [scripts/deploy.sh]\n")
	cfg, err := json.Marshal(map[string]any{"host_actions": map[string][]string{"kluster": {root}, "checks": {root}}})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(configOf(t), cfg, 0o644); err != nil {
		t.Fatal(err)
	}
	return root
}

// verifyKlusterRecord writes S-004's namespace's record under root: a
// deploy at commit that ended outcome, asked for by its agent, with a checks
// run at the same commit that ended checks when it is set.
func verifyKlusterRecord(t *testing.T, root, commit, outcome, checks string) {
	t.Helper()
	ended := time.Date(2026, 11, 13, 9, 30, 0, 0, time.UTC)
	r := kluster.Record{Story: "S-004", Namespace: "s-004", Commit: commit, Outcome: outcome, AskedBy: "agent-S-004",
		StartedAt: ended.Add(-2 * time.Minute), EndedAt: ended,
		Steps: []kluster.Step{{Name: kluster.StepDeploy, Outcome: outcome, Log: kluster.LogPath(root, "s-004", kluster.StepDeploy)}}}
	if outcome == kluster.OutcomeFailed {
		r.FailedStep, r.ExitCode, r.Error = kluster.StepDeploy, 2, "deploy: exit status 2"
	}
	if checks != "" {
		r.ChecksCommit, r.ChecksOutcome, r.ChecksLog = commit, checks, "/logs/checks.log"
	}
	data, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	path := kluster.RecordPath(root, "s-004")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
}

// ADR-0292 §6: in a project whose kluster: block names a deploy, the
// close-out's kluster step reads the namespace's record against the head and
// keeps it in the report, which --last prints after the verdict and --json
// carries; a deploy that failed at the head stops the run there, and one at
// an older commit passes, not at the head.
func TestVerifyLastPrintsTheNamespacesDeployAndChecksRun(t *testing.T) {
	t.Parallel()
	root := verifyKlusterFixture(t)
	git := verifyKlusterGit{head: "0123abc4567"}
	verifyKlusterRecord(t, root, "0123abc4567", kluster.OutcomePassed, kluster.OutcomePassed)

	out, errOut, code := runVerify(t, root, git, "verify", "S-004")
	if code != 0 || !strings.Contains(out, "\npassed check (") || !strings.Contains(out, "\npassed kluster (") ||
		!strings.Contains(out, "\n    S-004's namespace s-004 is deployed and checked at the head 0123abc4567\npassed tier unit (") {
		t.Fatalf("exit %d, want 0 with the kluster step after the check\n%s%s", code, out, errOut)
	}
	out, errOut, code = runVerify(t, root, git, "verify", "S-004", "--last")
	want := "verify: S-004 passed every step\n" +
		"kluster: S-004's namespace s-004 is deployed and checked at the head 0123abc4567\n" +
		"    deploy at 0123abc: passed, asked by agent-S-004, ended 2026-11-13T09:30:00Z, at the head\n" +
		"    checks at 0123abc: passed, log /logs/checks.log, at the head\n"
	if code != 0 || !strings.HasSuffix(out, want) {
		t.Errorf("--last: exit %d, want it to end\n%s\ngot\n%s%s", code, want, out, errOut)
	}
	out, errOut, code = runVerify(t, root, git, "verify", "S-004", "--last", "--json")
	var last verify.Report
	if err := json.Unmarshal([]byte(out), &last); err != nil || code != 0 {
		t.Fatalf("--last --json: exit %d %v\n%s%s", code, err, out, errOut)
	}
	if k := last.Kluster; k == nil || !k.Passed || k.Deploy == nil || k.Deploy.Commit != "0123abc4567" || k.Deploy.Outcome != kluster.OutcomePassed ||
		k.Deploy.AskedBy != "agent-S-004" || !k.Deploy.Head.AtHead || k.Checks == nil || k.Checks.Outcome != kluster.OutcomePassed || k.Checks.Log != "/logs/checks.log" {
		t.Errorf("--last --json kluster part %+v", last.Kluster)
	}
	if !strings.Contains(out, `"kluster": {`) || !strings.Contains(out, `"checks_on": true`) {
		t.Errorf("--last --json lacks the kluster part:\n%s", out)
	}

	verifyKlusterRecord(t, root, "0123abc4567", kluster.OutcomeFailed, "")
	out, errOut, code = runVerify(t, root, git, "verify", "S-004", "--fresh")
	if code != 1 || !strings.Contains(out, "\nfailed kluster (") || !strings.Contains(out, "flai kluster log S-004 --step deploy") ||
		!strings.Contains(out, "\nnot-reached tier unit\n") || lastLine(out) != "verify: S-004 stopped at kluster (failed)" {
		t.Errorf("failed at the head: exit %d, want 1 stopped at kluster\n%s%s", code, out, errOut)
	}
	out, _, _ = runVerify(t, root, git, "verify", "S-004", "--last")
	want = "verify: S-004 stopped at kluster (failed)\n" +
		"kluster: S-004's namespace s-004 is not deployed at the head 0123abc4567: its last deploy there failed at the deploy step\n" +
		"    deploy at 0123abc: failed at the deploy step (exit 2), asked by agent-S-004, ended 2026-11-13T09:30:00Z, log " + kluster.LogPath(root, "s-004", kluster.StepDeploy) + ", at the head\n" +
		"    checks: none ended since the deploy\n"
	if !strings.HasSuffix(out, want) {
		t.Errorf("--last after a failure at the head: want it to end\n%s\ngot\n%s", want, out)
	}

	verifyKlusterRecord(t, root, "fedcba9876543", kluster.OutcomeFailed, "")
	out, errOut, code = runVerify(t, root, git, "verify", "S-004", "--fresh")
	if code != 0 || !strings.Contains(out, "\npassed kluster (") || lastLine(out) != "verify: S-004 passed every step" {
		t.Errorf("failed at an older commit: exit %d, want 0\n%s%s", code, out, errOut)
	}
	out, _, _ = runVerify(t, root, git, "verify", "S-004", "--last")
	if want := "    deploy at fedcba9: failed at the deploy step (exit 2), asked by agent-S-004, ended 2026-11-13T09:30:00Z, log " + kluster.LogPath(root, "s-004", kluster.StepDeploy) +
		", not at the head: git no longer has fedcba987654, so what changed from it to the head 0123abc4567 cannot be told\n"; !strings.Contains(out, want) {
		t.Errorf("--last at an older commit lacks\n%s\n%s", want, out)
	}
}

// S-0804: with FLAI_VERIFY_PROGRESS=1 flai verify writes a line to stderr as
// each step and tier starts and ends, in the shape closeout reads from a job's log,
// and its stdout, whose last line the close-out script reads, is the same
// as without it, when it writes no such line.
func TestVerifyWritesItsProgressToStderrOnlyWhenAsked(t *testing.T) {
	root, _ := verifyFixture(t, "test -f \"$1\"")
	// progress is stderr's lines of the story's flai verify, beside the
	// log's events
	progress := func(stderr string) string {
		var lines strings.Builder
		for line := range strings.Lines(stderr) {
			if strings.HasPrefix(line, "verify: S-004 ") {
				lines.WriteString(line)
			}
		}
		return lines.String()
	}
	// A close-out job runs the tests with the variable set (I-0395).
	t.Setenv(closeout.ProgressEnv, "")
	plain, plainErr, code := runVerify(t, root, verifyGit{}, "verify", "--fresh", "S-004")
	if code != 0 || progress(plainErr) != "" {
		t.Fatalf("without the variable: exit %d, stderr\n%s\n%s", code, plainErr, plain)
	}
	t.Setenv(closeout.ProgressEnv, "1")
	out, errOut, code := runVerify(t, root, verifyGit{}, "verify", "--fresh", "S-004")
	if code != 0 || out != plain {
		t.Fatalf("with the variable: exit %d, stdout\n%s\nwant it as without\n%s", code, out, plain)
	}
	var want strings.Builder
	for _, step := range []string{"rebase", "sync", "narrative", "check"} {
		want.WriteString("verify: S-004 2026-09-17T01:00:00Z step started " + step + "\n")
		want.WriteString("verify: S-004 2026-09-17T01:00:00Z step ended passed " + step + "\n")
	}
	want.WriteString("verify: S-004 2026-09-17T01:00:00Z tier started unit\n")
	want.WriteString("verify: S-004 2026-09-17T01:00:00Z tier ended passed unit\n")
	if got := progress(errOut); got != want.String() {
		t.Errorf("stderr's progress\n%s\nwant\n%s", got, want.String())
	}
}

// ADR-0312 §4: --suite runs only the tiers of the suites it names, after the
// steps before the tiers, names them in the report, and stores the report
// neither as the story's last nor in the record; --suite all runs every
// suite and stores it as before; a suite no tier is in is refused naming
// those there are, and --suite with --last, --sync-only, or --job, or naming
// no suite, is refused before anything runs.
func TestVerifySuiteRunsOnlyThoseSuitesAndStoresNoReport(t *testing.T) {
	root, worktree := verifyFixture(t, "exit 0")
	manifest, err := os.ReadFile("../internal/metrics/testdata/good/system-flow.yaml")
	if err != nil {
		t.Fatal(err)
	}
	tiers := "tests:\n" +
		"  - name: unit\n    suite: behavior\n    command: [sh, -c, 'exit 0', unit, \"{files}\"]\n    paths: [\"docs/**\"]\n" +
		"  - name: lint\n    suite: static\n    command: [sh, -c, 'exit 0', lint, \"{files}\"]\n    paths: [\"docs/**\"]\n"
	if err := os.WriteFile(filepath.Join(worktree, "system-flow.yaml"), append(manifest, tiers...), 0o644); err != nil {
		t.Fatal(err)
	}
	repo := openProject(t, root)
	rep := verifyReport(t, root, 0, "S-004", "--suite", " behavior ")
	if got, want := stepStates(rep), "rebase:passed,sync:passed,narrative:passed,check:passed,tier unit:passed"; got != want || strings.Join(rep.Suites, ",") != "behavior" {
		t.Errorf("--suite behavior: steps %s, suites %q; want %s naming behavior", got, rep.Suites, want)
	}
	if _, ok, err := verify.LastReport(repo, "S-004"); err != nil || ok {
		t.Errorf("--suite stored the report as the story's last (%v, %v)", ok, err)
	}
	if _, err := os.Stat(verify.RecordPath(repo, "S-004", "0123abc4567")); !os.IsNotExist(err) {
		t.Errorf("--suite kept the report in the record: %v", err)
	}
	rep = verifyReport(t, root, 0, "S-004", "--suite", "behavior", "--suite", "all")
	if got := stepStates(rep); !strings.Contains(got, "tier unit:passed") || !strings.Contains(got, "tier lint:passed") || rep.Suites != nil {
		t.Errorf("--suite all: steps %s, suites %q; want every tier and no suites named", got, rep.Suites)
	}
	if last, ok, err := verify.LastReport(repo, "S-004"); err != nil || !ok || last.Suites != nil {
		t.Errorf("--suite all did not store the report as the story's last: %+v (%v, %v)", last, ok, err)
	}
	out, errOut, code := runVerify(t, root, verifyGit{}, "verify", "S-004", "--suite", "slow")
	if code != exitVerifyUnusable || !strings.Contains(errOut, "no tier of the manifest's tests is in it") || !strings.Contains(errOut, "behavior, static") {
		t.Errorf("--suite slow: exit %d %q\n%s", code, out, errOut)
	}
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"--suite", "behavior", "--last"}, "--last prints the stored result and runs nothing, and --suite"},
		{[]string{"--suite", "behavior", "--sync-only"}, "--sync-only runs only the rebase and sync steps, no tier"},
		{[]string{"--suite", "behavior", "--job"}, "--job asks flai serve for the whole close-out, every suite"},
		{[]string{"--suite", " "}, "--suite names no suite"},
	} {
		out, errOut, code := runVerify(t, root, verifyGit{}, append([]string{"verify", "S-004"}, c.args...)...)
		if code != exitVerifyUnusable || out != "" || !strings.Contains(errOut, c.want) {
			t.Errorf("%v: exit %d %q\n%s", c.args, code, out, errOut)
		}
	}
}

// overGit is verifyGit with main at headOfMain, two commits after rebasedOver,
// which it contains and the story's branch does; stray is a commit main does
// not contain, and any other name is no commit.
type overGit struct{ verifyGit }

const (
	headOfMain  = "bbbb0000000000000000000000000000000000bb"
	rebasedOver = "aaaa0000000000000000000000000000000000aa"
	strayCommit = "cccc0000000000000000000000000000000000cc"
)

func (g overGit) Run(dir, name string, args ...string) (string, error) {
	switch strings.Join(args, " ") {
	case "rev-parse --verify --quiet main^{commit}":
		return headOfMain + "\n", nil
	case "rev-parse --verify --quiet aaaa000^{commit}":
		return rebasedOver + "\n", nil
	case "rev-parse --verify --quiet stray^{commit}":
		return strayCommit + "\n", nil
	case "merge-base --is-ancestor " + rebasedOver + " " + headOfMain:
		return "", nil
	case "merge-base --is-ancestor " + strayCommit + " " + headOfMain:
		return "", errors.New("exit status 1")
	case "rev-list --count " + rebasedOver + ".." + headOfMain:
		return "2\n", nil
	case "diff --no-renames --name-only HEAD..." + rebasedOver, "rev-list --abbrev-commit HEAD.." + rebasedOver:
		return "", nil
	}
	return g.verifyGit.Run(dir, name, args...)
}

func (g overGit) RunInput(dir, name, _ string, args ...string) (string, error) {
	return g.Run(dir, name, args...)
}

// ADR-0426: --over judges the branch over the commit it names, so that a
// main that moved outside flai's folders since does not stop the sync step,
// which says how many commits the caller judges; --json gives the commit.
// Without it the same main stops the step.
func TestVerifyOverPassesAMainThatMovedSinceTheCommit(t *testing.T) {
	root, _ := verifyFixture(t, "exit 0")
	git := overGit{verifyGit{commits: "b2b2b2b\na1a1a1a", paths: "system-flow.yaml"}}
	args := []string{"verify", "S-004", "--all", "--suite", "unit"}
	out, errOut, code := runVerify(t, root, git, args...)
	if code != 1 || lastLine(out) != "verify: S-004 stopped at sync (failed)" {
		t.Errorf("without --over: exit %d, want it stopped at sync\n%s%s", code, out, errOut)
	}
	args = append(args, "--over", "aaaa000")
	out, errOut, code = runVerify(t, root, git, args...)
	note := "\n    judged the branch over main at aaaa000, as the caller asked: main has 2 commits after it, which the caller judges\n"
	if code != 0 || !strings.Contains(out, note) || !strings.Contains(out, "\npassed tier unit (") || lastLine(out) != "verify: S-004 passed every step" {
		t.Errorf("--over: exit %d, want 0, the note %q, and the tier run\n%s%s", code, note, out, errOut)
	}
	out, errOut, code = runVerify(t, root, git, append([]string{"--json"}, args...)...)
	var rep verify.Report
	if err := json.Unmarshal([]byte(out), &rep); err != nil || code != 0 || rep.Base != "main" || rep.BaseCommit != rebasedOver {
		t.Errorf("as data: exit %d %v, base %q at %q; want main at %s\n%s", code, err, rep.Base, rep.BaseCommit, rebasedOver, errOut)
	}
}

// ADR-0426: --over is refused with each flag it does not go with, and for a
// commit git cannot read, one main does not contain, or none, before any
// step runs: exit 2, nothing printed, and no report stored.
func TestVerifyRefusesOverWithFlagsAndCommitsItDoesNotGoWith(t *testing.T) {
	root, _ := verifyFixture(t, "exit 0")
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"--over", "aaaa000", "--last"}, "so it judges the branch over no commit; drop --over"},
		{[]string{"--over", "aaaa000", "--job"}, "--job asks flai serve for the close-out, which judges the branch over the main branch's head"},
		{[]string{"--over", "aaaa000", "--sync-only"}, "--sync-only is a close-out's last check"},
		{[]string{"--over", "aaaa000", "--as-acceptance"}, "--as-acceptance judges here what the main branch brought in"},
		{[]string{"--over", " "}, "--over names no commit"},
		{[]string{"--over", "nowhere"}, "git cannot read it as a commit"},
		{[]string{"--over", "stray"}, "it is not a commit of main"},
	} {
		out, errOut, code := runVerify(t, root, overGit{}, append([]string{"verify", "S-004"}, c.args...)...)
		if code != exitVerifyUnusable || out != "" || !strings.Contains(errOut, c.want) {
			t.Errorf("%v: exit %d %q, want %d and %q\n%s", c.args, code, out, exitVerifyUnusable, c.want, errOut)
		}
	}
	repo := openProject(t, root)
	if _, ok, err := verify.LastReport(repo, "S-004"); err != nil || ok {
		t.Errorf("a refusal stored a report (%v, %v)", ok, err)
	}
	if _, err := os.Stat(closeout.Dir(repo.CacheDir())); !os.IsNotExist(err) {
		t.Errorf("a refusal asked flai serve: %v", err)
	}
}

// verifyWhenFixture is queueFixture with no tier marked queue but an
// integration tier, all_only, for the files under docs/ and for
// scripts/integration.sh, as this repository's is (I-0429), in a project
// whose workflow file's move to review gives when: {integration: ["docs/**"]}
// and whose merge queue can batch. It answers the main checkout.
func verifyWhenFixture(t *testing.T) string {
	t.Helper()
	root := queueFixture(t, true, func(root string) []string { return []string{root} })
	worktree := filepath.Join(root, ".flai-cache", "worktrees", "S-004")
	good, err := os.ReadFile("../internal/metrics/testdata/good/system-flow.yaml")
	if err != nil {
		t.Fatal(err)
	}
	tiers := verifyTier("exit 0") + "  - name: integration\n    command: [sh, -c, 'exit 0']\n    paths: [\"docs/**\", \"scripts/integration.sh\"]\n    all_only: true\n"
	if err := os.WriteFile(filepath.Join(worktree, "system-flow.yaml"), append(good, tiers...), 0o644); err != nil {
		t.Fatal(err)
	}
	baseline, err := os.ReadFile("../internal/workflow/baseline/board.md")
	if err != nil {
		t.Fatal(err)
	}
	const toReview = "    verify: {suites: all, severity: warn}\n"
	if !strings.Contains(string(baseline), toReview) {
		t.Fatalf("the baseline board has no %q", toReview)
	}
	board := strings.Replace(string(baseline), toReview, "    verify: {suites: all, severity: warn, when: {integration: [\"docs/**\"]}}\n", 1)
	if err := os.WriteFile(filepath.Join(root, "design", "workflows", "board.md"), []byte(board), 0o644); err != nil {
		t.Fatal(err)
	}
	return root
}

// ADR-0359 §2, I-0429: while the merge queue can batch, flai verify runs
// integration, which the move to review's verify names with when docs/**,
// for a story that changed docs/README.md, saying why; for one that changed
// only scripts/integration.sh it leaves integration to the queue, saying why
// under its line, and passes. --all runs it either way.
func TestVerifyRunsASuiteVerifysWhenNamesOnlyForAStoryItMatches(t *testing.T) {
	t.Parallel()
	root := verifyWhenFixture(t)
	out, errOut, code := runVerify(t, root, verifyGit{}, "verify", "S-004")
	if code != 0 || !strings.Contains(out, "\npassed tier integration (0s): ran here, its when docs/** matches docs/README.md\n") {
		t.Fatalf("docs/README.md: exit %d, want integration run for its when\n%s%s", code, out, errOut)
	}
	if lastLine(out) != "verify: S-004 passed every step" {
		t.Errorf("docs/README.md: last line %q", lastLine(out))
	}

	root = verifyWhenFixture(t)
	git := changedGit{changed: "scripts/integration.sh\n"}
	out, errOut, code = runVerify(t, root, git, "verify", "S-004")
	want := "\nqueued tier integration: left to the merge queue\n    its when docs/** matches neither the story's claim nor a path its branch changed\n"
	if code != 0 || !strings.Contains(out, want) || lastLine(out) != "verify: S-004 passed every step, integration left to the merge queue" {
		t.Fatalf("scripts/integration.sh: exit %d, want integration left to the queue with %q\n%s%s", code, want, out, errOut)
	}
	out, _, _ = runVerify(t, root, git, "verify", "S-004", "--json", "--last")
	if rep := decodeReport(t, out); !strings.HasSuffix(stepStates(rep), ",check:passed,tier integration:queued") || !rep.Passed {
		t.Errorf("scripts/integration.sh: passed %v, steps %s", rep.Passed, stepStates(rep))
	}
	out, errOut, code = runVerify(t, root, git, "verify", "S-004", "--all")
	if code != 0 || !strings.Contains(out, "\npassed tier integration (") || strings.Contains(out, "merge queue") {
		t.Errorf("--all: exit %d, want integration run\n%s%s", code, out, errOut)
	}
}
