package taskdone

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/buildinfo"
	"github.com/bytepunx/system-flow/flai/internal/check"
	"github.com/bytepunx/system-flow/flai/internal/closeout"
	ctxpack "github.com/bytepunx/system-flow/flai/internal/context"
	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/gittest"
	"github.com/bytepunx/system-flow/flai/internal/inbox"
	"github.com/bytepunx/system-flow/flai/internal/issues"
	"github.com/bytepunx/system-flow/flai/internal/messages"
	"github.com/bytepunx/system-flow/flai/internal/proc"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workflow"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// clock is the good fixture's check time, a day after S-004 started.
var clock = time.Date(2026, 9, 1, 12, 0, 0, 0, time.UTC)

const fixture = "../metrics/testdata/good"

// copyFixture copies the good fixture, whose S-004 is in progress with its
// narrative and its task T-003 in progress, to a new folder.
func copyFixture(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS(fixture)); err != nil {
		t.Fatal(err)
	}
	return dir
}

// project is the good fixture in a git repository whose main branch holds
// it, with S-004's branch checked out in its worktree, which it returns.
// Integration: it runs real git.
func project(t *testing.T) (*workitem.Repo, string) {
	t.Helper()
	if testing.Short() {
		t.Skip("integration: runs real git")
	}
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	gittest.Identity(t, "t", "t@t")
	dir := copyFixture(t)
	write(t, dir, ".gitignore", ".flai-cache/\n")
	git(t, dir, "init", "-q", "-b", "main")
	git(t, dir, "add", "-A")
	git(t, dir, "commit", "-q", "-m", "project")
	repo, err := workitem.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	wt := repo.WorktreePath("S-004")
	git(t, dir, "worktree", "add", "-q", "-b", storygit.Branch("S-004"), wt, "main")
	return repo, wt
}

func write(t *testing.T, dir, rel, content string) {
	t.Helper()
	p := filepath.Join(dir, rel)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, err := (execx.System{}).Run(dir, "git", args...)
	if err != nil {
		t.Fatal(out, err)
	}
	return out
}

// story writes a story to the main checkout, in progress or in review, whose
// touches are its claim.
func story(t *testing.T, repo *workitem.Repo, id, status string, touches ...string) {
	t.Helper()
	moves := "  - to: ready\n    at: 2026-08-25T10:00:00Z\n    by: agent\n  - to: in-progress\n    at: 2026-08-31T10:00:00Z\n    by: agent\n"
	if status == workitem.Review {
		moves += "  - to: review\n    at: 2026-08-31T11:00:00Z\n    by: agent\n"
	}
	write(t, repo.Root, "wip/kanban/stories/"+id+"-other.md", "---\nid: "+id+"\ntype: story\nnature: feature\ntitle: Other "+id+"\nstatus: "+status+"\nparent: E-001\nowner: agent\ncreated: 2026-08-25T09:00:00Z\nupdated: 2026-08-31T11:00:00Z\ntransitions:\n"+moves+"tags: []\ntouches: ["+strings.Join(touches, ", ")+"]\n---\n\n# "+id+" Other "+id+"\n\n## Goal\ng\n\n## Acceptance criteria\n- [ ] works\n\n## Tasks\n\n## Notes\n")
}

// options close T-003 with message as agent-S-004 at the clock's time.
func options(repo *workitem.Repo, message string) Options {
	return Options{Repo: repo, Runner: execx.System{}, Task: "T-003", Message: message, Agent: "agent-S-004", Session: "s1", Now: func() time.Time { return clock }}
}

func get(t *testing.T, repo *workitem.Repo, id string) *workitem.Item {
	t.Helper()
	it, err := repo.Get(id)
	if err != nil {
		t.Fatal(err)
	}
	return it
}

func narrative(t *testing.T, repo *workitem.Repo) string {
	t.Helper()
	data, err := os.ReadFile(repo.NarrativePath("S-004"))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// ADR-0107: one call commits, syncs, moves the task to done, logs the
// subject, widens the task's and the story's touches with what each does
// not cover, checks the story clean, and answers the inbox. Called again on
// the done task, it commits nothing, skips the move, and runs the rest.
func TestRunClosesATaskInOneCall(t *testing.T) {
	repo, wt := project(t)
	task := get(t, repo, "T-003")
	task.Touches = []string{"README.md"}
	if err := repo.Save(task); err != nil {
		t.Fatal(err)
	}
	write(t, wt, "README.md", "# good\n\nChanged on the story's branch.\n")
	write(t, wt, "docs/README.md", "# Docs\n\nChanged too.\n")

	res, err := Run(context.Background(), options(repo, "feat: [S-004] T-003 the readmes\n\nWhy, at length."))
	if err != nil {
		t.Fatal(err)
	}
	if res.Stopped != "" || res.Error != "" || res.ExitCode() != 0 || res.Task != "T-003" || res.Story != "S-004" {
		t.Fatalf("stopped at %q: %s; check %+v", res.Stopped, res.Error, res.Check)
	}
	if res.Commit == nil || res.Commit.Subject != "feat: [S-004] T-003 the readmes" || strings.Join(res.Commit.Paths, ",") != "README.md,docs/README.md" {
		t.Fatalf("commit: %+v", res.Commit)
	}
	if head := git(t, wt, "rev-parse", "HEAD"); res.Commit.Hash != head {
		t.Errorf("commit hash %s, HEAD %s", res.Commit.Hash, head)
	}
	t.Error("S-1078: broken on purpose, to be put back")
	if dirty := git(t, wt, "status", "--porcelain"); dirty != "" {
		t.Errorf("the worktree is not clean: %s", dirty)
	}
	if res.Sync == nil || !res.Sync.Synced {
		t.Errorf("sync: %+v", res.Sync)
	}
	if res.Move == nil || res.Move.State != workitem.Done || res.Move.Skipped || get(t, repo, "T-003").Status != workitem.Done {
		t.Errorf("move: %+v", res.Move)
	}
	if res.Log == nil || res.Log.Entry != "feat: [S-004] T-003 the readmes" || res.Log.Stream != "S-004" {
		t.Errorf("log: %+v", res.Log)
	}
	if n := narrative(t, repo); !strings.Contains(n, "### 2026-09-01T12:00:00Z\nfeat: [S-004] T-003 the readmes\n") || strings.Contains(n, "Why, at length") {
		t.Errorf("narrative:\n%s", n)
	}
	// the task covered README.md already; the story covered nothing
	if res.Touches == nil || strings.Join(res.Touches.Task, ",") != "docs/README.md" || strings.Join(res.Touches.Story, ",") != "README.md,docs/README.md" {
		t.Errorf("touches: %+v", res.Touches)
	}
	if got := get(t, repo, "T-003").Touches; strings.Join(got, ",") != "README.md,docs/README.md" {
		t.Errorf("T-003 touches %v", got)
	}
	if got := get(t, repo, "S-004").Touches; strings.Join(got, ",") != "README.md,docs/README.md" {
		t.Errorf("S-004 touches %v", got)
	}
	if res.Check == nil || !res.Check.Passed || res.Inbox == nil || res.Inbox.Agent != "agent-S-004" {
		t.Errorf("check %+v, inbox %+v", res.Check, res.Inbox)
	}
	data, err := json.Marshal(res)
	if err != nil {
		t.Fatal(err)
	}
	// no other story is open: nobody is told, and no conversation is written
	if res.Told == nil || len(res.Told) != 0 {
		t.Errorf("told: %+v", res.Told)
	}
	if _, err := os.Stat(messages.Dir(repo)); !os.IsNotExist(err) {
		t.Errorf("a conversation was written: %v", err)
	}
	for _, want := range []string{`"stopped":""`, `"left":[]`, `"told":[]`, `"followed":[]`, `"warnings":[]`, `"unchanged":[]`, `"overlaps":[]`, `"notes":[`} {
		if !strings.Contains(string(data), want) {
			t.Errorf("json lacks %s: %s", want, data)
		}
	}

	again, err := Run(context.Background(), options(repo, "fix: [S-004] T-003 nothing left"))
	if err != nil {
		t.Fatal(err)
	}
	if again.Stopped != "" || again.Commit != nil || again.Move == nil || !again.Move.Skipped || again.Move.State != workitem.Done {
		t.Fatalf("again: stopped %q %s, commit %+v, move %+v", again.Stopped, again.Error, again.Commit, again.Move)
	}
	if len(again.Touches.Task) != 0 || len(again.Touches.Story) != 0 || again.Inbox == nil {
		t.Errorf("again: touches %+v, inbox %+v", again.Touches, again.Inbox)
	}
	if !strings.Contains(narrative(t, repo), "\nfix: [S-004] T-003 nothing left\n") {
		t.Error("the second call did not log")
	}
}

// A sync that stops on a conflict with the main branch stops the run before
// the move, with the paths and how to continue; the task stays in progress
// and nothing is logged, but the other open stories have been told of the
// commit, which a second call would not make again. Called again with the
// rebase unfinished, the commit step refuses.
func TestRunStopsAtARefusedSyncBeforeTheMove(t *testing.T) {
	repo, wt := project(t)
	write(t, repo.Root, "README.md", "# good\n\nChanged on main.\n")
	git(t, repo.Root, "commit", "-q", "-am", "docs: main's readme")
	story(t, repo, "S-006", workitem.InProgress)
	write(t, wt, "README.md", "# good\n\nChanged on the story's branch.\n")
	before := narrative(t, repo)

	res, err := Run(context.Background(), options(repo, "feat: [S-004] T-003 the readme"))
	if err != nil {
		t.Fatal(err)
	}
	if res.Stopped != StepSync || res.ExitCode() != 3 || res.Commit == nil {
		t.Fatalf("stopped at %q: %s, commit %+v", res.Stopped, res.Error, res.Commit)
	}
	if res.Sync == nil || res.Sync.Stopped != storygit.StopConflicts || strings.Join(res.Sync.Conflicts, ",") != "README.md" || !strings.Contains(res.Sync.Continue, "flai task done T-003 again") {
		t.Errorf("sync: %+v", res.Sync)
	}
	if !strings.Contains(res.Error, "README.md") || !strings.Contains(res.Error, "git add it, then run flai task done T-003 again") || strings.Contains(res.Error, "rebase --continue") {
		t.Errorf("error: %s", res.Error)
	}
	if res.Move != nil || res.Log != nil || res.Touches != nil || res.Check != nil || res.Inbox != nil {
		t.Errorf("steps after the sync ran: %+v", res)
	}
	if len(res.Told) != 1 || res.Told[0].Story != "S-006" || res.Told[0].Conversation != "MS-0001" {
		t.Errorf("told before the sync: %+v", res.Told)
	}
	if st := get(t, repo, "T-003").Status; st != workitem.InProgress {
		t.Errorf("T-003 is %s", st)
	}
	if narrative(t, repo) != before {
		t.Error("the narrative was logged to")
	}
	data, err := json.Marshal(res)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"stopped":"sync"`, `"move":null`, `"inbox":null`} {
		if !strings.Contains(string(data), want) {
			t.Errorf("json lacks %s: %s", want, data)
		}
	}

	res, err = Run(context.Background(), options(repo, "feat: [S-004] T-003 the readme"))
	if err != nil {
		t.Fatal(err)
	}
	if res.Stopped != StepCommit || res.ExitCode() != 1 || res.Commit != nil || res.Told != nil || res.Sync != nil ||
		!strings.Contains(res.Error, "on README.md: resolve each of them, git add it, then run flai task done T-003 again") || strings.Contains(res.Error, "rebase --continue") {
		t.Errorf("with the rebase unfinished: stopped %q: %s", res.Stopped, res.Error)
	}
	if st := get(t, repo, "T-003").Status; st != workitem.InProgress {
		t.Errorf("T-003 is %s", st)
	}
	if !storygit.RebaseInProgress(execx.System{}, wt) {
		t.Fatal("the refused call touched the rebase")
	}
}

// I-0424: while another job of the story runs in its worktree, the close
// stops at the commit step before it commits anything, naming the job and
// saying to close the task again once it ended; the task stays as it was.
func TestRunStopsBeforeItCommitsWhileAJobOfTheStoryRuns(t *testing.T) {
	repo, wt := project(t)
	write(t, repo.Root, "README.md", "# good\n\nChanged on main.\n")
	git(t, repo.Root, "commit", "-q", "-am", "docs: main's readme")
	write(t, wt, "docs/T-003.md", "the task's work\n")
	head := git(t, wt, "rev-parse", "HEAD")
	before := narrative(t, repo)
	dir := closeout.Dir(repo.CacheDir())
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	job := closeout.Job{ID: "S-004-20260901T115000Z", Story: "S-004", By: "agent-S-004", Started: clock.Add(-10 * time.Minute),
		ServePID: os.Getpid(), ServeStart: proc.Started(os.Getpid())}
	if err := closeout.WriteJob(dir, job); err != nil {
		t.Fatal(err)
	}

	res, err := Run(context.Background(), options(repo, "feat: [S-004] T-003 the task's work"))
	if err != nil {
		t.Fatal(err)
	}
	if res.Stopped != StepCommit || res.ExitCode() != 1 || res.Commit != nil || res.Sync != nil {
		t.Fatalf("stopped at %q: %s, commit %+v, sync %+v", res.Stopped, res.Error, res.Commit, res.Sync)
	}
	for _, want := range []string{"S-004's close-out job S-004-20260901T115000Z runs", ".flai-cache/verify/jobs/S-004.log", "then run flai task done T-003 again"} {
		if !strings.Contains(res.Error, want) {
			t.Errorf("the stop lacks %q: %s", want, res.Error)
		}
	}
	if now := git(t, wt, "rev-parse", "HEAD"); now != head {
		t.Errorf("HEAD moved: %s, was %s", now, head)
	}
	if status := git(t, wt, "status", "--porcelain"); !strings.Contains(status, "docs/") {
		t.Errorf("the task's work is not left uncommitted: %q", status)
	}
	if st := get(t, repo, "T-003").Status; st != workitem.InProgress {
		t.Errorf("T-003 is %s", st)
	}
	if narrative(t, repo) != before {
		t.Error("the narrative was logged to")
	}
}

// ADR-0294, I-0351: called again once the stop is resolved and staged, the
// commit step commits nothing and the sync step continues the rebase, so the
// task closes with the resolution on the branch and no rebase left waiting;
// a resolution not staged is refused at the commit step, naming its path.
func TestRunContinuesARebaseWhoseStopIsResolvedAndStaged(t *testing.T) {
	repo, wt := project(t)
	write(t, repo.Root, "README.md", "# good\n\nChanged on main.\n")
	git(t, repo.Root, "commit", "-q", "-am", "docs: main's readme")
	write(t, wt, "README.md", "# good\n\nChanged on the story's branch.\n")
	res, err := Run(context.Background(), options(repo, "feat: [S-004] T-003 the readme"))
	if err != nil {
		t.Fatal(err)
	}
	if res.Stopped != StepSync || res.Sync == nil || res.Sync.Stopped != storygit.StopConflicts {
		t.Fatalf("stopped at %q: %s", res.Stopped, res.Error)
	}
	// the stop resolved with main's line and the branch's
	resolved := "# good\n\nChanged on main.\n\nChanged on the story's branch.\n"
	write(t, wt, "README.md", resolved)

	res, err = Run(context.Background(), options(repo, ""))
	if err != nil {
		t.Fatal(err)
	}
	if res.Stopped != StepCommit || !strings.Contains(res.Error, "on README.md: resolve each of them, git add it") || res.Sync != nil {
		t.Fatalf("with the resolution not staged: stopped %q: %s", res.Stopped, res.Error)
	}

	git(t, wt, "add", "README.md")
	res, err = Run(context.Background(), options(repo, ""))
	if err != nil {
		t.Fatal(err)
	}
	if res.Stopped != "" || res.Commit != nil {
		t.Fatalf("with the resolution staged: stopped %q: %s, commit %+v", res.Stopped, res.Error, res.Commit)
	}
	if res.Sync == nil || !res.Sync.Resumed || !res.Sync.Synced || res.Sync.Stopped != "" {
		t.Errorf("sync: %+v", res.Sync)
	}
	if storygit.RebaseInProgress(execx.System{}, wt) {
		t.Error("a rebase still waits")
	}
	if got := git(t, wt, "show", "HEAD:README.md"); got != strings.TrimSpace(resolved) {
		t.Errorf("README.md on the branch: %q", got)
	}
	if ahead := git(t, wt, "rev-list", "--count", "main..HEAD"); ahead != "1" {
		t.Errorf("the branch is %s commits ahead of main", ahead)
	}
	if res.Move == nil || res.Move.State != workitem.Done || get(t, repo, "T-003").Status != workitem.Done {
		t.Errorf("move: %+v", res.Move)
	}
}

// A check that fails inside the story stops the run with its findings after
// the move and the log: the task is done, and the inbox is not read.
func TestRunStopsAtAFailedCheckAfterTheMoveAndTheLog(t *testing.T) {
	repo, wt := project(t)
	write(t, wt, "docs/notes.md", "# Notes\n\nNo front matter.\n")

	res, err := Run(context.Background(), options(repo, "docs: [S-004] T-003 notes"))
	if err != nil {
		t.Fatal(err)
	}
	if res.Stopped != StepCheck || res.ExitCode() != 4 {
		t.Fatalf("stopped at %q: %s", res.Stopped, res.Error)
	}
	if res.Move == nil || res.Move.State != workitem.Done || get(t, repo, "T-003").Status != workitem.Done {
		t.Errorf("move: %+v", res.Move)
	}
	if res.Log == nil || !strings.Contains(narrative(t, repo), "\ndocs: [S-004] T-003 notes\n") {
		t.Errorf("log: %+v", res.Log)
	}
	if res.Touches == nil || !slices.Contains(res.Touches.Task, "docs/notes.md") {
		t.Errorf("touches: %+v", res.Touches)
	}
	if res.Check == nil || res.Check.Passed {
		t.Fatalf("check: %+v", res.Check)
	}
	found := slices.ContainsFunc(res.Check.Findings, func(f check.Finding) bool {
		return f.Rule == "doc.front-matter" && strings.HasSuffix(filepath.ToSlash(f.Path), "docs/notes.md")
	})
	if !found {
		t.Errorf("findings: %+v", res.Check.Findings)
	}
	if res.Inbox != nil || !strings.Contains(res.Error, "flai task done T-003 again") {
		t.Errorf("inbox %+v, error %s", res.Inbox, res.Error)
	}
}

// treeFlai writes a fake of the tree's flai, a POSIX sh script, to the
// worktree at scripts/fake-flai and names it in the worktree's manifest as
// flai.command (ADR-0201). Asked for its version --json, it prints flai
// 1.70.0's; asked anything else, it records its arguments and the folder it
// ran in under the folder it returns, prints a build line to standard error
// as scripts/flai.sh does, then output, and exits with exit.
func treeFlai(t *testing.T, wt, output string, exit int) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the fake tree's flai is a POSIX sh script")
	}
	rec := t.TempDir()
	write(t, rec, "output", output)
	script := "#!/bin/sh\nrec='" + rec + "'\n" +
		"if [ \"$1\" = version ]; then\n" +
		"  printf '{\\n  \"version\": \"1.70.0\",\\n  \"task_done_rules\": 2\\n}\\n'\n" +
		"  exit 0\n" +
		"fi\n" +
		"printf '%s\\n' \"$@\" > \"$rec/args\"\n" +
		"pwd -P > \"$rec/cwd\"\n" +
		"echo 'building bin/flai' >&2\n" +
		"cat \"$rec/output\"\n" +
		"exit " + strconv.Itoa(exit) + "\n"
	write(t, wt, "scripts/fake-flai", script)
	if err := os.Chmod(filepath.Join(wt, "scripts/fake-flai"), 0o755); err != nil {
		t.Fatal(err)
	}
	manifest, err := os.ReadFile(filepath.Join(wt, "system-flow.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	write(t, wt, "system-flow.yaml", string(manifest)+"flai:\n  command: scripts/fake-flai\n")
	return rec
}

// checkJSON is flai check --json's result holding findings, indented as it
// prints it.
func checkJSON(t *testing.T, findings ...check.Finding) string {
	t.Helper()
	data, err := json.MarshalIndent(check.Result{Findings: findings, Items: 12}, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	return string(data) + "\n"
}

// recordedArgs is what the fake tree's flai recorded in rec: its arguments
// and the folder it ran in, "" each when it did not run.
func recordedArgs(t *testing.T, rec string) (args, cwd string) {
	t.Helper()
	read := func(name string) string {
		data, err := os.ReadFile(filepath.Join(rec, name))
		if errors.Is(err, os.ErrNotExist) {
			return ""
		}
		if err != nil {
			t.Fatal(err)
		}
		return strings.TrimSpace(string(data))
	}
	return read("args"), read("cwd")
}

// note is a finding outside the story, a note the close lists and passes.
var note = check.Finding{Level: "warning", Rule: "doc.updated", Path: "design/system/overview.md", Line: 1, Message: "updated is behind the file's last change", Outside: true}

// I-0194, ADR-0201: the running flai's check stops on a finding the tree's
// flai does not report, as an installed flai older than the branch's format
// did. Once the worktree's manifest names the tree's flai as flai.command,
// the close runs that command's check in the worktree, scoped to the story,
// passes on its exit 0, lists its notes, and names it and its version.
func TestRunChecksWithTheTreesFlaiWhenTheManifestNamesIt(t *testing.T) {
	repo, wt := project(t)
	write(t, wt, "docs/notes.md", "# Notes\n\nNo front matter.\n")

	res, err := Run(context.Background(), options(repo, "docs: [S-004] T-003 notes"))
	if err != nil {
		t.Fatal(err)
	}
	if res.Stopped != StepCheck || res.Check == nil || res.Check.Passed || res.Check.CheckedBy != "" {
		t.Fatalf("the running flai's check: stopped at %q: %s; check %+v", res.Stopped, res.Error, res.Check)
	}
	if !slices.ContainsFunc(res.Check.Findings, func(f check.Finding) bool { return f.Rule == "doc.front-matter" }) {
		t.Fatalf("the running flai's findings: %+v", res.Check.Findings)
	}

	rec := treeFlai(t, wt, checkJSON(t, note), 0)
	res, err = Run(context.Background(), options(repo, "chore: [S-004] T-003 the tree's flai checks the story"))
	if err != nil {
		t.Fatal(err)
	}
	if res.Stopped != "" || res.Error != "" || res.ExitCode() != 0 {
		t.Fatalf("the tree's flai's check: stopped at %q: %s; check %+v", res.Stopped, res.Error, res.Check)
	}
	if res.Commit == nil || strings.Join(res.Commit.Paths, ",") != "scripts/fake-flai,system-flow.yaml" || res.Move == nil || !res.Move.Skipped {
		t.Errorf("commit %+v, move %+v", res.Commit, res.Move)
	}
	c := res.Check
	if c == nil || !c.Passed || len(c.Findings) != 0 || len(c.Notes) != 1 || !reflect.DeepEqual(c.Notes[0], note) || c.CheckedBy != "scripts/fake-flai (flai 1.70.0)" {
		t.Fatalf("check: %+v", c)
	}
	args, cwd := recordedArgs(t, rec)
	if args != "check\n--strict\n--story\nS-004\n--json" {
		t.Errorf("the tree's flai ran with %q", args)
	}
	if want, err := filepath.EvalSymlinks(wt); err != nil || cwd != want {
		t.Errorf("the tree's flai ran in %q, want %q (%v)", cwd, want, err)
	}
	if res.Inbox == nil {
		t.Error("no inbox after the check passed")
	}
	data, err := json.Marshal(res)
	if err != nil || !strings.Contains(string(data), `"checked_by":"scripts/fake-flai (flai 1.70.0)"`) {
		t.Errorf("json lacks checked_by: %s %v", data, err)
	}
}

// ADR-0201: a finding inside the story that the tree's flai reports, exiting
// 1, stops the run at the check after the commit, the sync, and the move,
// listing it and naming which flai checked.
func TestRunStopsWhenTheTreesFlaiFindsAFinding(t *testing.T) {
	repo, wt := project(t)
	inside := check.Finding{Level: "error", Rule: "components.examples", Path: "design/components/notes.examples.json", Line: 3, Message: "unknown key answers"}
	treeFlai(t, wt, checkJSON(t, inside, note), 1)
	write(t, wt, "docs/README.md", "# Docs\n\nChanged.\n")

	res, err := Run(context.Background(), options(repo, "docs: [S-004] T-003 docs"))
	if err != nil {
		t.Fatal(err)
	}
	if res.Stopped != StepCheck || res.ExitCode() != 4 {
		t.Fatalf("stopped at %q: %s", res.Stopped, res.Error)
	}
	if res.Commit == nil || res.Sync == nil || res.Move == nil || res.Move.State != workitem.Done || res.Log == nil {
		t.Errorf("commit %+v, sync %+v, move %+v, log %+v", res.Commit, res.Sync, res.Move, res.Log)
	}
	c := res.Check
	if c == nil || c.Passed || len(c.Findings) != 1 || !reflect.DeepEqual(c.Findings[0], inside) || len(c.Notes) != 1 || c.CheckedBy != "scripts/fake-flai (flai 1.70.0)" {
		t.Fatalf("check: %+v", c)
	}
	want := "flai check --strict, run by scripts/fake-flai (flai 1.70.0), fails on 1 finding in S-004: fix them, then run flai task done T-003 again"
	if res.Inbox != nil || !strings.Contains(res.Error, want) {
		t.Errorf("inbox %+v, error %s", res.Inbox, res.Error)
	}
}

// ADR-0201: a tree's flai that prints no check result, such as one whose
// build fails, stops the run at the check with its output and what to do,
// and no check is answered as passed.
func TestRunStopsWhenTheTreesFlaiGivesNoResult(t *testing.T) {
	repo, wt := project(t)
	treeFlai(t, wt, "go: build failed\n", 2)

	res, err := Run(context.Background(), options(repo, "chore: [S-004] T-003 a flai that does not build"))
	if err != nil {
		t.Fatal(err)
	}
	if res.Stopped != StepCheck || res.ExitCode() != 4 || res.Check != nil {
		t.Fatalf("stopped at %q: %s; check %+v", res.Stopped, res.Error, res.Check)
	}
	if res.Move == nil || res.Move.State != workitem.Done {
		t.Errorf("move: %+v", res.Move)
	}
	for _, want := range []string{"scripts/fake-flai check --strict --story S-004 --json", "gave no check result", "exit status 2", "fix the tree's flai so that it builds and runs, then run flai task done T-003 again", "building bin/flai", "go: build failed"} {
		if !strings.Contains(res.Error, want) {
			t.Errorf("error lacks %q: %s", want, res.Error)
		}
	}
}

// outputTail quotes a long output's last lines, from a line's start. The
// check result it is quoted beside is read by check.ResultFromOutput, tested
// in the check package.
func TestOutputTailQuotesTheLastLines(t *testing.T) {
	if got := outputTail(strings.Repeat("line\n", 1000)); len(got) > maxOutput+4 || !strings.HasPrefix(got, "…\nline\n") {
		t.Errorf("tail of %d bytes: %.40q", len(got), got)
	}
}

// Run refuses, before any step, what it cannot close: an item that is not a
// task, and a task whose story has no worktree.
func TestRunRefusesWhatItCannotStart(t *testing.T) {
	repo, err := workitem.Open(copyFixture(t))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, task, message, want string
	}{
		{"a story", "S-004", "m", "S-004 is a story"},
		{"no worktree", "T-003", "m", "S-004 has no worktree at .flai-cache/worktrees/S-004; open one with flai stream open S-004"},
	} {
		o := options(repo, tc.message)
		o.Task = tc.task
		res, err := Run(context.Background(), o)
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: %v, want %q", tc.name, err, tc.want)
		}
		if res.Stopped != "" || res.Commit != nil {
			t.Errorf("%s: a step ran: %+v", tc.name, res)
		}
	}
	if get(t, repo, "T-003").Status != workitem.InProgress {
		t.Error("T-003 moved")
	}
}

// I-0219: in S-004's worktree mounted without its main checkout, as in an
// agent container, flai task done refuses before any step, naming the main
// checkout and the MCP tool task_done, and the task stays where it was.
func TestRunRefusesAWorktreeWhoseMainCheckoutIsAbsent(t *testing.T) {
	dir := t.TempDir()
	wt, main := filepath.Join(dir, "S-004"), filepath.Join(dir, "main")
	if err := os.CopyFS(wt, os.DirFS(fixture)); err != nil {
		t.Fatal(err)
	}
	write(t, wt, ".gitignore", ".flai-cache/\n")
	write(t, wt, ".git", "gitdir: "+filepath.Join(main, ".git", "worktrees", "S-004")+"\n")
	repo, err := workitem.Open(wt)
	if err != nil {
		t.Fatal(err)
	}
	before := narrative(t, repo)
	res, err := Run(context.Background(), options(repo, "fix: [S-004] m"))
	want := "flai task done needs the main checkout " + main + ", which is not here: " + wt + " is a story worktree mounted without it, as in an agent container; run it on the host, or call the MCP tool verify or task_done"
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("%v, want %q", err, want)
	}
	if res.Stopped != "" || res.Commit != nil {
		t.Errorf("a step ran: %+v", res)
	}
	if get(t, repo, "T-003").Status != workitem.InProgress || narrative(t, repo) != before {
		t.Error("the refused close changed T-003 or the narrative")
	}
}

// ADR-0107's exit statuses: 3 for the sync, 4 for the check, 1 for any other
// step, and 0 when every step ran.
func TestExitCode(t *testing.T) {
	for stopped, want := range map[string]int{"": 0, StepCommit: 1, StepSync: 3, StepMove: 1, StepLog: 1, StepTouches: 1, StepCheck: 4, StepInbox: 1} {
		if got := (Result{Stopped: stopped}).ExitCode(); got != want {
			t.Errorf("stopped at %q: %d, want %d", stopped, got, want)
		}
	}
}

// newTask creates an in-progress task of S-004 in the main checkout whose
// touches are touches, and returns its ID.
func newTask(t *testing.T, repo *workitem.Repo, title string, touches ...string) string {
	t.Helper()
	it, err := repo.Create(workitem.NewOptions{Type: workitem.Task, Title: title, Parent: "S-004", Touches: touches, Now: clock})
	if err != nil {
		t.Fatal(err)
	}
	for _, to := range []string{workitem.Ready, workitem.InProgress} {
		if _, err := repo.TransitionAll(it, to, "agent", "", clock, false); err != nil {
			t.Fatal(err)
		}
	}
	return it.ID
}

// setTouches sets id's touches in the main checkout.
func setTouches(t *testing.T, repo *workitem.Repo, id string, touches ...string) {
	t.Helper()
	it := get(t, repo, id)
	it.Touches = touches
	if err := repo.Save(it); err != nil {
		t.Fatal(err)
	}
}

// committed is the paths the commit hash changed, joined with commas.
func committed(t *testing.T, dir, hash string) string {
	t.Helper()
	return strings.ReplaceAll(git(t, dir, "show", "--name-only", "--no-renames", "--format=", hash), "\n", ",")
}

// I-0104, ADR-0128: two open tasks of one story, each with its own touches
// and its own changes in the worktree, close apart. The first close commits
// its own paths, a staged deletion among them, leaves the second's
// uncommitted and lists them, goes on past the sync they refuse, and does
// not widen any touches with them; the second close commits the rest and
// syncs.
func TestRunClosesTwoTasksOfOneStoryApart(t *testing.T) {
	repo, wt := project(t)
	setTouches(t, repo, "T-003", "src/one", "docs")
	second := newTask(t, repo, "Second", "src/two.go", "README.md")
	write(t, wt, "src/one/a.go", "package one\n")
	git(t, wt, "rm", "-q", "docs/README.md")
	write(t, wt, "src/two.go", "package two\n")
	write(t, wt, "README.md", "# good\n\nThe second task's.\n")

	res, err := Run(context.Background(), options(repo, "feat: [S-004] T-003 one"))
	if err != nil {
		t.Fatal(err)
	}
	if res.Stopped != "" || res.ExitCode() != 0 {
		t.Fatalf("stopped at %q: %s; sync %+v, check %+v", res.Stopped, res.Error, res.Sync, res.Check)
	}
	if res.Commit == nil || strings.Join(res.Commit.Paths, ",") != "docs/README.md,src/one/a.go" || committed(t, wt, res.Commit.Hash) != "docs/README.md,src/one/a.go" {
		t.Fatalf("commit: %+v", res.Commit)
	}
	if strings.Join(res.Left, ",") != "README.md,src/two.go" {
		t.Errorf("left: %v", res.Left)
	}
	if modified, untracked := git(t, wt, "diff", "--name-only"), git(t, wt, "ls-files", "--others", "--exclude-standard"); modified != "README.md" || untracked != "src/two.go" {
		t.Errorf("uncommitted: modified %q, untracked %q", modified, untracked)
	}
	if res.Sync == nil || res.Sync.Synced || res.Sync.Stopped != storygit.StopUncommitted || !strings.Contains(res.Sync.Continue, "the close that leaves none syncs story/S-004") {
		t.Errorf("sync: %+v", res.Sync)
	}
	if res.Move == nil || res.Move.State != workitem.Done || res.Log == nil || res.Log.Entry != "feat: [S-004] T-003 one" {
		t.Errorf("move %+v, log %+v", res.Move, res.Log)
	}
	if res.Touches == nil || len(res.Touches.Task) != 0 || strings.Join(res.Touches.Story, ",") != "docs/README.md,src/one/a.go" {
		t.Errorf("touches: %+v", res.Touches)
	}
	if got := get(t, repo, "T-003").Touches; strings.Join(got, ",") != "src/one,docs" {
		t.Errorf("T-003 touches %v", got)
	}
	data, err := json.Marshal(res)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `"left":["README.md","src/two.go"]`) {
		t.Errorf("json: %s", data)
	}

	o := options(repo, "feat: [S-004] second")
	o.Task = second
	res, err = Run(context.Background(), o)
	if err != nil {
		t.Fatal(err)
	}
	if res.Stopped != "" || res.Commit == nil || strings.Join(res.Commit.Paths, ",") != "README.md,src/two.go" || len(res.Left) != 0 {
		t.Fatalf("second: stopped at %q: %s, commit %+v, left %v", res.Stopped, res.Error, res.Commit, res.Left)
	}
	if res.Sync == nil || !res.Sync.Synced {
		t.Errorf("second: sync %+v", res.Sync)
	}
	if dirty := git(t, wt, "status", "--porcelain"); dirty != "" {
		t.Errorf("the worktree is not clean: %s", dirty)
	}
	if got := get(t, repo, second).Touches; strings.Join(got, ",") != "src/two.go,README.md" {
		t.Errorf("%s touches %v", second, got)
	}
}

// I-0108, ADR-0128: three open tasks of one layer, each with its file in the
// worktree, close in turn, each in a commit of its own file alone under its
// own message, and no task's touches widen with another's file.
func TestRunClosesALayerOfThreeTasksInACommitEach(t *testing.T) {
	repo, wt := project(t)
	setTouches(t, repo, "T-003", "src/a.go")
	ids := []string{"T-003", newTask(t, repo, "B", "src/b.go"), newTask(t, repo, "C", "src/c.go")}
	files := []string{"src/a.go", "src/b.go", "src/c.go"}
	for _, f := range files {
		write(t, wt, f, "package src\n")
	}
	base := git(t, wt, "rev-parse", "HEAD")

	var subjects []string
	for i, id := range ids {
		o := options(repo, "feat: [S-004] "+id+" its file")
		o.Task = id
		res, err := Run(context.Background(), o)
		if err != nil {
			t.Fatal(err)
		}
		if res.Stopped != "" {
			t.Fatalf("%s: stopped at %q: %s", id, res.Stopped, res.Error)
		}
		if res.Commit == nil || strings.Join(res.Commit.Paths, ",") != files[i] || committed(t, wt, res.Commit.Hash) != files[i] {
			t.Errorf("%s: commit %+v", id, res.Commit)
		}
		if strings.Join(res.Left, ",") != strings.Join(files[i+1:], ",") {
			t.Errorf("%s: left %v", id, res.Left)
		}
		if got := get(t, repo, id).Touches; strings.Join(got, ",") != files[i] {
			t.Errorf("%s touches %v", id, got)
		}
		subjects = append([]string{o.Message}, subjects...)
	}
	if log := git(t, wt, "log", "--format=%s", base+"..HEAD"); log != strings.Join(subjects, "\n") {
		t.Errorf("the branch's commits:\n%s", log)
	}
}

// I-0126, ADR-0128: a sibling task open in any state, ready and backlog as
// much as in progress, keeps its changed paths out of the closing task's
// commit, left for its own close; a done or cancelled sibling is not open,
// so its paths go with the closing task's commit and widen its touches.
func TestRunLeavesOnlyAnOpenSiblingsPaths(t *testing.T) {
	for _, tc := range []struct {
		status string
		open   bool
	}{
		{workitem.Backlog, true},
		{workitem.Ready, true},
		{workitem.Done, false},
		{workitem.Cancelled, false},
	} {
		t.Run(tc.status, func(t *testing.T) {
			repo, wt := project(t)
			setTouches(t, repo, "T-003", "src/one")
			it, err := repo.Create(workitem.NewOptions{Type: workitem.Task, Title: "Sibling", Parent: "S-004", Now: clock})
			if err != nil {
				t.Fatal(err)
			}
			path := map[string][]string{
				workitem.Backlog:   nil,
				workitem.Ready:     {workitem.Ready},
				workitem.Done:      {workitem.Ready, workitem.InProgress, workitem.Done},
				workitem.Cancelled: {workitem.Cancelled},
			}[tc.status]
			for _, to := range path {
				reason := ""
				if to == workitem.Cancelled {
					reason = "not needed"
				}
				if _, err := repo.TransitionAll(it, to, "agent", reason, clock, false); err != nil {
					t.Fatal(err)
				}
			}
			setTouches(t, repo, it.ID, "design/conventions/git.md", "template/CHANGELOG.md")
			if got := get(t, repo, it.ID).Status; got != tc.status {
				t.Fatalf("%s is %s, want %s", it.ID, got, tc.status)
			}
			write(t, wt, "src/one/a.go", "package one\n")
			write(t, wt, "design/conventions/git.md", "---\ntitle: Git\nupdated: 2026-09-01\naudience: agent\norder: 20\nstatus: active\n---\n\n# Git\n\n## Rules\n- Commit at landing.\n- Close each task apart.\n\n<!-- system-flow:end-of-baseline -->\n\n## Project additions\n- Tags are prefixed.\n")
			write(t, wt, "template/CHANGELOG.md", "# Changelog\n\n## Unreleased\n\n- Close each task apart.\n")

			res, err := Run(context.Background(), options(repo, "feat: [S-004] T-003 one"))
			if err != nil {
				t.Fatal(err)
			}
			if res.Stopped != "" {
				t.Fatalf("stopped at %q: %s; check %+v", res.Stopped, res.Error, res.Check)
			}
			commit, left, widened := "design/conventions/git.md,src/one/a.go,template/CHANGELOG.md", "", "design/conventions/git.md,template/CHANGELOG.md"
			if tc.open {
				commit, left, widened = "src/one/a.go", "design/conventions/git.md,template/CHANGELOG.md", ""
			}
			if res.Commit == nil || strings.Join(res.Commit.Paths, ",") != commit || committed(t, wt, res.Commit.Hash) != commit {
				t.Errorf("commit: %+v, want %s", res.Commit, commit)
			}
			if strings.Join(res.Left, ",") != left {
				t.Errorf("left: %v, want %s", res.Left, left)
			}
			if dirty := git(t, wt, "status", "--porcelain", "--untracked-files=all"); (dirty == "") == tc.open {
				t.Errorf("uncommitted: %q", dirty)
			}
			if res.Touches == nil || strings.Join(res.Touches.Task, ",") != widened || strings.Join(res.Touches.Story, ",") != commit {
				t.Errorf("touches: %+v, want task %s, story %s", res.Touches, widened, commit)
			}
			if got := get(t, repo, it.ID).Touches; strings.Join(got, ",") != "design/conventions/git.md,template/CHANGELOG.md" {
				t.Errorf("%s touches %v", it.ID, got)
			}
		})
	}
}

// doneOtherWorkflow is a board unlike the baseline: review is renamed
// acceptance-review, keeping review as its alias, and testing, of kind
// active, sits between in-progress and it (ADR-0301 §6).
const doneOtherWorkflow = `---
title: Board
updated: 2026-11-14
status: active
states:
  - {name: backlog, kind: queue, initial: true, order: true}
  - {name: ready, kind: queue, order: true, limit: true}
  - {name: in-progress, kind: active, limit: true}
  - {name: testing, kind: active, limit: true}
  - {name: acceptance-review, kind: waiting, limit: true, aliases: [review]}
  - {name: done, kind: accepted}
  - {name: cancelled, kind: cancelled}
transitions:
  - {from: backlog, to: ready, effects: [commit]}
  - {from: ready, to: in-progress, effects: [pull]}
  - {from: in-progress, to: testing}
  - {from: testing, to: acceptance-review}
  - {from: acceptance-review, to: done, types: [epic, story], by: [acceptance], effects: [accept]}
  - {from: acceptance-review, to: done, types: [task]}
  - {from: in-progress, to: done, types: [task]}
  - {from: acceptance-review, to: in-progress, effects: [send-back]}
  - {from: in-progress, to: ready}
  - {from: ready, to: backlog}
  - {from: [backlog, ready, in-progress, testing], to: cancelled, effects: [cancel]}
  - {from: acceptance-review, to: cancelled, by: [cascade], effects: [cancel]}
  - {from: cancelled, to: backlog, effects: [reopen]}
---
`

// runDoneWorkflow makes repo run doneOtherWorkflow in place of the baseline.
func runDoneWorkflow(t *testing.T, repo *workitem.Repo) {
	t.Helper()
	w, p := workflow.Parse("design/workflows/board.md", doneOtherWorkflow)
	if p != nil {
		t.Fatalf("the test's workflow does not parse: %s", p)
	}
	repo.Workflow = &w
}

// moveTask moves the task id through the states tos.
func moveTask(t *testing.T, repo *workitem.Repo, id string, tos ...string) {
	t.Helper()
	it := get(t, repo, id)
	for _, to := range tos {
		if _, err := repo.TransitionAll(it, to, "agent", "", clock, false); err != nil {
			t.Fatal(err)
		}
	}
}

// S-0746: under a board with a state renamed and one added, a task in
// acceptance-review closes along its transition to done, the workflow's
// state of kind accepted, and a sibling task in testing is open by its kind,
// so its paths are left for its own close.
func TestRunClosesATaskAlongTheWorkflowsTransitionToAccepted(t *testing.T) {
	repo, wt := project(t)
	runDoneWorkflow(t, repo)
	setTouches(t, repo, "T-003", "src/one")
	moveTask(t, repo, "T-003", "testing", workitem.Review)
	sibling := newTask(t, repo, "Sibling", "src/two.go")
	moveTask(t, repo, sibling, "testing")
	write(t, wt, "src/one/a.go", "package one\n")
	write(t, wt, "src/two.go", "package two\n")

	res, err := Run(context.Background(), options(repo, "feat: [S-004] T-003 one"))
	if err != nil {
		t.Fatal(err)
	}
	if res.Stopped != "" && res.Stopped != StepCheck {
		t.Fatalf("stopped at %q: %s", res.Stopped, res.Error)
	}
	if res.Commit == nil || strings.Join(res.Commit.Paths, ",") != "src/one/a.go" || strings.Join(res.Left, ",") != "src/two.go" {
		t.Errorf("commit %+v, left %v", res.Commit, res.Left)
	}
	if res.Move == nil || res.Move.Skipped || res.Move.State != workitem.Done || get(t, repo, "T-003").Status != workitem.Done {
		t.Errorf("move: %+v", res.Move)
	}
	if got := get(t, repo, sibling).Status; got != "testing" {
		t.Errorf("%s is %s", sibling, got)
	}
}

// S-0746: a task in a state the workflow gives no move to a state of kind
// accepted, testing on this board, is not closed: the move step refuses,
// naming the state and the moves it has, and the task stays where it is.
func TestRunRefusesATaskTheWorkflowGivesNoWayToClose(t *testing.T) {
	repo, _ := project(t)
	runDoneWorkflow(t, repo)
	moveTask(t, repo, "T-003", "testing")

	res, err := Run(context.Background(), options(repo, "feat: [S-004] T-003 nothing"))
	if err != nil {
		t.Fatal(err)
	}
	want := "T-003 is testing, and the workflow has no move for a task from testing to a state of kind accepted (done); its moves from testing: acceptance-review, cancelled"
	if res.Stopped != StepMove || res.ExitCode() != 1 || res.Error != want {
		t.Fatalf("stopped at %q: %s\nwant %s", res.Stopped, res.Error, want)
	}
	if got := get(t, repo, "T-003").Status; got != "testing" {
		t.Errorf("T-003 is %s", got)
	}
}

// I-0121, ADR-0144: a story whose first close changed README.md narrows its
// touches and the task's, and its second close reverts README.md to main's
// version. The touches step leaves README.md out of the touches, the branch
// no longer changing it against main, and lists it as unchanged; the paths
// the branch still changes widen them as before.
func TestRunWidensTouchesOnlyWithPathsTheBranchStillChanges(t *testing.T) {
	repo, wt := project(t)
	setTouches(t, repo, "T-003", "src/one")
	second := newTask(t, repo, "Revert", "src/two.go")
	write(t, wt, "src/one/a.go", "package one\n")
	write(t, wt, "README.md", "# good\n\nChanged on the story's branch.\n")
	first, err := Run(context.Background(), options(repo, "feat: [S-004] T-003 one"))
	if err != nil {
		t.Fatal(err)
	}
	if first.Stopped != "" || first.Touches == nil || strings.Join(first.Touches.Story, ",") != "README.md,src/one/a.go" || len(first.Touches.Unchanged) != 0 {
		t.Fatalf("first: stopped at %q: %s, touches %+v", first.Stopped, first.Error, first.Touches)
	}
	// the story leaves README.md to another story: it narrows the touches and
	// reverts the file in the next task's close
	setTouches(t, repo, "T-003", "src/one")
	setTouches(t, repo, "S-004", "src/one/a.go")
	git(t, wt, "checkout", "main", "--", "README.md")
	write(t, wt, "docs/README.md", "# Docs\n\nChanged too.\n")
	write(t, wt, "src/two.go", "package two\n")

	o := options(repo, "fix: [S-004] leave README.md to main")
	o.Task = second
	res, err := Run(context.Background(), o)
	if err != nil {
		t.Fatal(err)
	}
	if res.Stopped != "" || res.Commit == nil || strings.Join(res.Commit.Paths, ",") != "README.md,docs/README.md,src/two.go" {
		t.Fatalf("stopped at %q: %s, commit %+v", res.Stopped, res.Error, res.Commit)
	}
	if diff := git(t, wt, "diff", "--name-only", "main...HEAD"); diff != "docs/README.md\nsrc/one/a.go\nsrc/two.go" {
		t.Fatalf("the branch changes %q against main", diff)
	}
	if res.Touches == nil || strings.Join(res.Touches.Unchanged, ",") != "README.md" || strings.Join(res.Touches.Task, ",") != "docs/README.md" || strings.Join(res.Touches.Story, ",") != "docs/README.md,src/two.go" {
		t.Errorf("touches: %+v", res.Touches)
	}
	if got := get(t, repo, second).Touches; strings.Join(got, ",") != "src/two.go,docs/README.md" {
		t.Errorf("%s touches %v", second, got)
	}
	if got := get(t, repo, "S-004").Touches; strings.Join(got, ",") != "src/one/a.go,docs/README.md,src/two.go" {
		t.Errorf("S-004 touches %v", got)
	}
	if got := get(t, repo, "T-003").Touches; strings.Join(got, ",") != "src/one" {
		t.Errorf("T-003 touches %v", got)
	}
	data, err := json.Marshal(res)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `"unchanged":["README.md"]`) {
		t.Errorf("json: %s", data)
	}
}

// I-0286, ADR-0284: a task's predicted files that its work never changed
// leave its touches when it closes, and the story's when no other open task
// names them; a file another open task names stays on the story, and a
// folder in the worktree stays on the task.
func TestRunNarrowsTheTouchesToWhatTheBranchChanges(t *testing.T) {
	repo, wt := project(t)
	setTouches(t, repo, "T-003", "src/a.go", "src/never.go", "src/shared.go", "src")
	setTouches(t, repo, "S-004", "src/never.go", "src/shared.go")
	second := newTask(t, repo, "Shared", "src/shared.go")
	write(t, wt, "src/a.go", "package src\n")

	res, err := Run(context.Background(), options(repo, "feat: [S-004] T-003 a"))
	if err != nil {
		t.Fatal(err)
	}
	if res.Stopped != "" || res.Touches == nil {
		t.Fatalf("stopped at %q: %s", res.Stopped, res.Error)
	}
	if n := res.Touches.Narrowed; strings.Join(n.Task, ",") != "src/never.go,src/shared.go" || strings.Join(n.Story, ",") != "src/never.go" {
		t.Errorf("narrowed %+v", n)
	}
	if got := get(t, repo, "T-003").Touches; strings.Join(got, ",") != "src/a.go,src" {
		t.Errorf("T-003 touches %v", got)
	}
	if got := get(t, repo, "S-004").Touches; strings.Join(got, ",") != "src/shared.go,src/a.go" {
		t.Errorf("S-004 touches %v", got)
	}
	if got := get(t, repo, second).Touches; strings.Join(got, ",") != "src/shared.go" {
		t.Errorf("%s touches %v", second, got)
	}
	data, err := json.Marshal(res)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `"narrowed":{"task":["src/never.go","src/shared.go"],"story":["src/never.go"]}`) {
		t.Errorf("json: %s", data)
	}
}

// ADR-0284: a task closed with nothing to commit still narrows its touches,
// and the story's, to what the branch changes.
func TestRunNarrowsWithNothingToCommit(t *testing.T) {
	repo, _ := project(t)
	setTouches(t, repo, "T-003", "src/never.go")
	setTouches(t, repo, "S-004", "src/never.go", "README.md")

	res, err := Run(context.Background(), options(repo, ""))
	if err != nil {
		t.Fatal(err)
	}
	if res.Stopped != "" || res.Commit != nil || res.Touches == nil {
		t.Fatalf("stopped at %q: %s, commit %+v", res.Stopped, res.Error, res.Commit)
	}
	if n := res.Touches.Narrowed; strings.Join(n.Task, ",") != "src/never.go" || strings.Join(n.Story, ",") != "src/never.go" {
		t.Errorf("narrowed %+v", n)
	}
	if got := get(t, repo, "T-003").Touches; len(got) != 0 {
		t.Errorf("T-003 touches %v", got)
	}
	if got := get(t, repo, "S-004").Touches; strings.Join(got, ",") != "README.md" {
		t.Errorf("S-004 touches %v", got)
	}
}

// ADR-0128: a changed file no task declares goes with the task closed first,
// whichever it is, and widens that task's touches.
func TestRunCommitsAnUndeclaredFileWithTheTaskClosedFirst(t *testing.T) {
	repo, wt := project(t)
	setTouches(t, repo, "T-003", "src/a.go")
	second := newTask(t, repo, "B", "src/b.go")
	for _, f := range []string{"src/a.go", "src/b.go", "src/extra.go"} {
		write(t, wt, f, "package src\n")
	}

	o := options(repo, "feat: [S-004] B")
	o.Task = second
	res, err := Run(context.Background(), o)
	if err != nil {
		t.Fatal(err)
	}
	if res.Stopped != "" || res.Commit == nil || strings.Join(res.Commit.Paths, ",") != "src/b.go,src/extra.go" || strings.Join(res.Left, ",") != "src/a.go" {
		t.Fatalf("stopped at %q: %s, commit %+v, left %v", res.Stopped, res.Error, res.Commit, res.Left)
	}
	if got := get(t, repo, second).Touches; strings.Join(got, ",") != "src/b.go,src/extra.go" {
		t.Errorf("%s touches %v", second, got)
	}
	if got := get(t, repo, "T-003").Touches; strings.Join(got, ",") != "src/a.go" {
		t.Errorf("T-003 touches %v", got)
	}
}

// ADR-0128: a close with nothing to commit needs no message: it runs to the
// end and logs that the task was closed.
func TestRunClosesWithNothingToCommitAndNoMessage(t *testing.T) {
	repo, _ := project(t)

	res, err := Run(context.Background(), options(repo, ""))
	if err != nil {
		t.Fatal(err)
	}
	if res.Stopped != "" || res.Commit != nil || res.Left == nil || len(res.Left) != 0 {
		t.Fatalf("stopped at %q: %s, commit %+v, left %v", res.Stopped, res.Error, res.Commit, res.Left)
	}
	if res.Move == nil || res.Move.State != workitem.Done || res.Log == nil || res.Log.Entry != "Closed T-003: T3" {
		t.Errorf("move %+v, log %+v", res.Move, res.Log)
	}
	if !strings.Contains(narrative(t, repo), "\nClosed T-003: T3\n") {
		t.Error("the close was not logged")
	}
}

// ADR-0128: a close with something to commit and no message stops at the
// commit step, asking for one, and leaves the worktree, its index, and the
// task as they were.
func TestRunStopsForAMessageWhenThereIsSomethingToCommit(t *testing.T) {
	repo, wt := project(t)
	write(t, wt, "README.md", "# good\n\nChanged on the story's branch.\n")
	head := git(t, wt, "rev-parse", "HEAD")

	res, err := Run(context.Background(), options(repo, " "))
	if err != nil {
		t.Fatal(err)
	}
	if res.Stopped != StepCommit || res.ExitCode() != 1 || !strings.Contains(res.Error, `a commit message is needed to commit README.md: flai task done T-003 -m "<message>"`) {
		t.Fatalf("stopped at %q: %s", res.Stopped, res.Error)
	}
	if res.Commit != nil || res.Sync != nil || res.Move != nil || res.Log != nil {
		t.Errorf("steps ran: %+v", res)
	}
	if git(t, wt, "rev-parse", "HEAD") != head || git(t, wt, "diff", "--name-only") != "README.md" || git(t, wt, "diff", "--cached", "--name-only") != "" {
		t.Error("the worktree changed")
	}
	if st := get(t, repo, "T-003").Status; st != workitem.InProgress {
		t.Errorf("T-003 is %s", st)
	}
}

// S-0331: the inbox a closed task answers lists the open conversations of the
// task's story under messages, as the MCP tool inbox does for its agent.
func TestRunAnswersTheStorysMessages(t *testing.T) {
	repo, _ := project(t)
	write(t, repo.Root, "wip/kanban/stories/S-006-six.md", "---\nid: S-006\ntype: story\nnature: feature\ntitle: Six\nstatus: in-progress\nparent: E-001\nowner: agent\ncreated: 2026-08-25T09:00:00Z\nupdated: 2026-08-31T10:00:00Z\ntransitions:\n  - to: ready\n    at: 2026-08-25T10:00:00Z\n    by: agent\n  - to: in-progress\n    at: 2026-08-31T10:00:00Z\n    by: agent\ntags: []\n---\n\n# S-006 Six\n\n## Goal\ng\n\n## Acceptance criteria\n- [ ] works\n\n## Tasks\n\n## Notes\n")
	if _, err := messages.Send(repo, messages.SendOptions{From: "S-006", To: "S-004", Author: "agent-S-006", Text: "Who changes the readme?", Now: clock}); err != nil {
		t.Fatal(err)
	}

	res, err := Run(context.Background(), options(repo, "fix: [S-004] T-003 nothing to commit"))
	if err != nil {
		t.Fatal(err)
	}
	if res.Inbox == nil || len(res.Inbox.Messages) != 1 {
		t.Fatalf("stopped %q %s, check %+v, inbox %+v", res.Stopped, res.Error, res.Check, res.Inbox)
	}
	if m := res.Inbox.Messages[0]; m.With != "S-006" || m.Awaiting != "you" || m.Last.Text != "Who changes the readme?" {
		t.Errorf("message %+v", m)
	}
}

// longEntry is a thread's text of about 1,500 bytes, as I-0167's were.
var longEntry = strings.Repeat("The operator's question, at length. ", 42)

// openThreads opens n threads awaiting S-004's agent, on each of on in
// turn: each S-004's agent asked, so that it takes part in it on another
// item too (ADR-0181), and the operator answered with a long entry.
func openThreads(t *testing.T, repo *workitem.Repo, n int, on ...string) {
	t.Helper()
	for i := range n {
		th, err := threads.New(repo, threads.NewOptions{Title: fmt.Sprintf("Question %d", i), On: on[i%len(on)], Author: "agent-S-004", Text: "Which way?", Now: clock})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := threads.Reply(repo, th.ID, "alex", longEntry, clock); err != nil {
			t.Fatal(err)
		}
	}
}

// jsonSizes are the bytes v encodes to compact, as the MCP tool answers it,
// and indented, as flai task done --json prints it.
func jsonSizes(t *testing.T, v any) (compact, indented int) {
	t.Helper()
	c, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	i, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	return len(c), len(i) + 1
}

// I-0167, ADR-0179: S-0398's instance, 33 open threads awaiting the agent on
// other items, each with a long last entry, and none on the story but the
// fixture's own, with a path left for an open sibling. The close answers as before, stopped and
// error empty and the sibling's path left, and its inbox lists none of the
// 33 and counts them, so that the answer is at most ctxpack.PartLimit bytes
// of JSON, where the agent's whole inbox alone is over it.
func TestRunAnswersTheStorysInboxWithManyThreadsElsewhere(t *testing.T) {
	repo, wt := project(t)
	story(t, repo, "S-006", workitem.InProgress, "docs/other")
	openThreads(t, repo, 33, "S-006", "E-001")
	setTouches(t, repo, "T-003", "src/one")
	newTask(t, repo, "Second", "src/two.go")
	write(t, wt, "src/one/a.go", "package one\n")
	write(t, wt, "src/two.go", "package two\n")

	res, err := Run(context.Background(), options(repo, "feat: [S-004] T-003 one"))
	if err != nil {
		t.Fatal(err)
	}
	if res.Stopped != "" || res.Error != "" || strings.Join(res.Left, ",") != "src/two.go" {
		t.Fatalf("stopped at %q: %s; left %v", res.Stopped, res.Error, res.Left)
	}
	in := res.Inbox
	if in == nil || in.ThreadsOmitted != 33 || in.AwaitingYou != len(in.Threads) || in.EntriesShortened != 0 {
		t.Fatalf("inbox lists none of the 33 and counts them: %+v", in)
	}
	for _, th := range in.Threads {
		if th.Story != "S-004" {
			t.Errorf("%s on %s is listed", th.ID, th.Story)
		}
	}
	if compact, indented := jsonSizes(t, res); compact > ctxpack.PartLimit || indented > ctxpack.PartLimit {
		t.Errorf("the answer is %d bytes compact, %d indented, over %d", compact, indented, ctxpack.PartLimit)
	}
	whole, err := inbox.Read(context.Background(), inbox.Options{Repo: repo, Agent: "agent-S-004", Own: "S-004", Now: func() time.Time { return clock }})
	if err != nil {
		t.Fatal(err)
	}
	if compact, _ := jsonSizes(t, whole); len(whole.Threads) != len(in.Threads)+33 || compact <= ctxpack.PartLimit {
		t.Errorf("the agent's whole inbox does not reproduce I-0167: %d threads, %d bytes", len(whole.Threads), compact)
	}
}

// ADR-0179: a close whose story's own threads are over ctxpack.PartLimit,
// 30 on its task each with a long last entry, lists them all and shortens
// each last entry, counting them in entries_shortened, until the whole
// answer fits.
func TestRunFitsTheAnswerByShorteningTheStorysThreads(t *testing.T) {
	repo, _ := project(t)
	openThreads(t, repo, 30, "T-003")

	res, err := Run(context.Background(), options(repo, ""))
	if err != nil {
		t.Fatal(err)
	}
	if res.Stopped != "" || res.Error != "" {
		t.Fatalf("stopped at %q: %s", res.Stopped, res.Error)
	}
	in := res.Inbox
	if in == nil || in.ThreadsOmitted != 0 || in.EntriesShortened != 30 {
		t.Fatalf("inbox lists the 30 and shortens them: %+v", in)
	}
	questions := 0
	for _, th := range in.Threads {
		if !strings.HasPrefix(th.Title, "Question ") {
			continue // the fixture's own thread on S-004, short already
		}
		questions++
		if th.Story != "S-004" || len(th.LastEntry) > inbox.ShortEntry+len("…") || !strings.HasSuffix(th.LastEntry, "…") {
			t.Errorf("%s on %s, last entry of %d bytes", th.ID, th.Story, len(th.LastEntry))
		}
	}
	if questions != 30 {
		t.Errorf("%d of the 30 listed", questions)
	}
	if compact, indented := jsonSizes(t, res); compact > ctxpack.PartLimit || indented > ctxpack.PartLimit {
		t.Errorf("the answer is %d bytes compact, %d indented, over %d", compact, indented, ctxpack.PartLimit)
	}
}

// I-0202, ADR-0198: S-0491's check found 399 notes outside the story, 382
// doc.updated and 17 components.examples, and its close answered about
// 90,500 bytes. The close lists every finding inside the story, the first
// MaxNotes notes, and counts the rest, so the answer fits.
func TestNewCheckListsAtMostMaxNotesAndCountsTheRest(t *testing.T) {
	res := &check.Result{}
	for i := range 2 {
		res.Findings = append(res.Findings, check.Finding{Rule: "narrative.state", Level: "warning", Path: "wip/agents/S-004.md", Line: 14 + i, Message: "S-004 is in-progress and its narrative's ## Current state is empty"})
	}
	for i := range 399 {
		rule, path := "doc.updated", fmt.Sprintf("design/system/document-%03d.md", i)
		if i >= 382 {
			rule, path = "components.examples", fmt.Sprintf("design/components/flaiover/src/lib/component-%02d.examples.json", i)
		}
		res.Findings = append(res.Findings, check.Finding{Rule: rule, Level: "warning", Path: path, Line: 1, Message: "updated is 2026-09-01 but the file last changed 2026-10-23 in git; bump updated to the day of the change", Outside: true})
	}

	c := newCheck(res.Findings, res.OK(true))
	if len(c.Findings) != 2 || len(c.Notes) != MaxNotes || c.NotesOmitted != 399-MaxNotes {
		t.Fatalf("%d findings, %d notes, %d omitted", len(c.Findings), len(c.Notes), c.NotesOmitted)
	}
	if c.Notes[0].Path != "design/system/document-000.md" || c.Notes[MaxNotes-1].Path != fmt.Sprintf("design/system/document-%03d.md", MaxNotes-1) {
		t.Errorf("the notes kept are not the check's first: %s … %s", c.Notes[0].Path, c.Notes[MaxNotes-1].Path)
	}
	answer := Result{Task: "T-003", Story: "S-004", Check: c, Inbox: &inbox.Inbox{}}
	if compact, indented := jsonSizes(t, answer); compact > ctxpack.PartLimit/4 || indented > ctxpack.PartLimit/4 {
		t.Errorf("the answer is %d bytes compact, %d indented, over a quarter of %d", compact, indented, ctxpack.PartLimit)
	}
	if data, err := json.Marshal(newCheck(nil, true)); err != nil || strings.Contains(string(data), "notes_omitted") {
		t.Errorf("a check with no notes left out says notes_omitted: %s %v", data, err)
	}
}

// operatorsThreads resolves the fixture's own thread on S-004 and opens the
// 2026-10-20 measurement's 31 threads awaiting the operator, none on S-004
// (ADR-0181): planners' questions, the orchestrator's escalations, and flai
// serve's notices, on S-006, the epic, and a design folder, every fifth
// answered by alex, the project's owner, and asked again.
func operatorsThreads(t *testing.T, repo *workitem.Repo) {
	t.Helper()
	repo.Manifest.Owner = "alex"
	if _, err := threads.Resolve(repo, "TH-0001", "alex", "ticked", clock); err != nil {
		t.Fatal(err)
	}
	story(t, repo, "S-006", workitem.InProgress, "docs/other")
	authors := []string{"planner-S-006", "orchestrator", "flai"}
	for i := range 31 {
		by := authors[i%3]
		th, err := threads.New(repo, threads.NewOptions{Title: fmt.Sprintf("Question %d", i), On: []string{"S-006", "E-001", "design/system"}[i%3], Author: by, Text: "Operator, which way?", Now: clock})
		if err != nil {
			t.Fatal(err)
		}
		if i%5 != 0 {
			continue
		}
		for _, who := range []string{"alex", by} {
			if _, err := threads.Reply(repo, th.ID, who, "More.", clock); err != nil {
				t.Fatal(err)
			}
		}
	}
}

// I-0154, ADR-0181: with the 31 threads awaiting the operator open and none on
// the story, the inbox a close answers lists no thread and counts none,
// awaiting the agent or omitted.
func TestRunCarriesNoneOfTheOperatorsThreads(t *testing.T) {
	repo, _ := project(t)
	operatorsThreads(t, repo)

	res, err := Run(context.Background(), options(repo, ""))
	if err != nil {
		t.Fatal(err)
	}
	if res.Stopped != "" || res.Error != "" {
		t.Fatalf("stopped at %q: %s", res.Stopped, res.Error)
	}
	if in := res.Inbox; in == nil || len(in.Threads) != 0 || in.AwaitingYou != 0 || in.ThreadsOmitted != 0 {
		t.Errorf("the inbox carries the operator's threads: %+v", in)
	}
}

// ADR-0181: beside the operator's threads, a thread on the story and one on
// its task, each with the operator's last entry, await the story's agent:
// the inbox lists the two alone, awaiting it.
func TestRunCarriesTheStorysThreadsAwaitingItsAgent(t *testing.T) {
	repo, _ := project(t)
	operatorsThreads(t, repo)
	onStory, err := threads.New(repo, threads.NewOptions{Title: "Which way here?", On: "S-004", Author: "alex", Text: "A or B?", Now: clock})
	if err != nil {
		t.Fatal(err)
	}
	onTask, err := threads.New(repo, threads.NewOptions{Title: "And on the task?", On: "T-003", Author: "planner-S-004", Text: "Split it?", Now: clock})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := threads.Reply(repo, onTask.ID, "alex", "Yes, split it.", clock); err != nil {
		t.Fatal(err)
	}

	res, err := Run(context.Background(), options(repo, ""))
	if err != nil {
		t.Fatal(err)
	}
	in := res.Inbox
	if res.Stopped != "" || in == nil || len(in.Threads) != 2 || in.AwaitingYou != 2 || in.ThreadsOmitted != 0 {
		t.Fatalf("stopped at %q: %s; the inbox lists the story's two threads alone: %+v", res.Stopped, res.Error, in)
	}
	for i, want := range []string{onStory.ID, onTask.ID} {
		if th := in.Threads[i]; th.ID != want || th.Awaiting != "you" || th.LastBy != "alex" || th.Story != "S-004" {
			t.Errorf("thread %d: %+v, want %s awaiting the agent", i, th, want)
		}
	}
}

// S-1062: the close's inbox lists the thread the story's agent opened on its
// task that the operator answered, with the line that says to resolve it, and
// not the one it asked again on, nor the one it resolved.
func TestRunListsTheAnsweredThreadsTheStorysAgentOpened(t *testing.T) {
	repo, _ := project(t)
	open := func(title string, replies ...string) string {
		t.Helper()
		th, err := threads.New(repo, threads.NewOptions{Title: title, On: "T-003", Author: "agent-S-004", Text: "Which way?", Now: clock})
		if err != nil {
			t.Fatal(err)
		}
		for i := 0; i < len(replies); i += 2 {
			if _, err := threads.Reply(repo, th.ID, replies[i], replies[i+1], clock); err != nil {
				t.Fatal(err)
			}
		}
		return th.ID
	}
	answered := open("Answered", "alex", "This way.")
	open("Asked again", "alex", "This way.", "agent-S-004", "And then?")
	resolved := open("Resolved", "alex", "This way.")
	if _, err := threads.Resolve(repo, resolved, "agent-S-004", "done", clock); err != nil {
		t.Fatal(err)
	}

	res, err := Run(context.Background(), options(repo, ""))
	if err != nil {
		t.Fatal(err)
	}
	in := res.Inbox
	if res.Stopped != "" || in == nil || len(in.Answered) != 1 {
		t.Fatalf("stopped at %q: %s; the inbox lists the answered thread alone: %+v", res.Stopped, res.Error, in)
	}
	if a := in.Answered[0]; a.ID != answered || a.On != "T-003" || !strings.HasPrefix(a.Line, answered+" is answered by alex at ") || !strings.Contains(a.Line, "resolve it with thread_resolve and a reason") {
		t.Errorf("the answered thread: %+v", a)
	}
}

// S-0333: the commit is told to each other story in progress or in review
// whose claim covers a path it changed, a shared path included, on one
// conversation per pair, which a later commit's notice reuses, its about
// growing; a story whose claim is empty is told of every path, and one whose
// claim covers none of them is not told.
func TestRunTellsEachOpenStoryWhoseClaimCoversTheCommit(t *testing.T) {
	repo, wt := project(t)
	write(t, repo.Root, "system-flow.yaml", "version: 1\nname: good\nkey: g\nlayout:\n  design: design\n  docs: docs\n  wip: wip\nclaims:\n  shared: [README.md]\n")
	// the repository's lint, so that a notice it rejects is not told
	write(t, repo.Root, ".markdownlint.yaml", "default: true\nMD013: false\nMD022:\n  lines_below: 0\nMD024:\n  siblings_only: true\nMD025:\n  front_matter_title: \"\"\nMD032: false\nMD033: false\nMD041: false\nMD060: false\n")
	story(t, repo, "S-006", workitem.InProgress, "README.md", "docs")
	story(t, repo, "S-007", workitem.Review)
	story(t, repo, "S-008", workitem.InProgress, "design")
	repo, err := workitem.Open(repo.Root)
	if err != nil {
		t.Fatal(err)
	}
	if shared := repo.Manifest.Claims.Shared; len(shared) != 1 || shared[0] != "README.md" {
		t.Fatalf("README.md is not a shared path: %v", shared)
	}
	write(t, wt, "README.md", "# good\n\nChanged on the story's branch.\n")
	write(t, wt, "src/main.go", "package main\n")

	res, err := Run(context.Background(), options(repo, "feat: [S-004] T-003 the readme\n\nWhy."))
	if err != nil {
		t.Fatal(err)
	}
	if res.Stopped != "" || res.Commit == nil {
		t.Fatalf("stopped at %q: %s", res.Stopped, res.Error)
	}
	want := []Told{
		{Story: "S-006", Title: "Other S-006", Paths: []string{"README.md"}, Conversation: "MS-0001"},
		{Story: "S-007", Title: "Other S-007", Paths: []string{"README.md", "src/main.go"}, Conversation: "MS-0002"},
	}
	if !toldAs(res.Told, want) {
		t.Fatalf("told %+v, want %+v", res.Told, want)
	}
	c, err := messages.Get(repo, "MS-0001")
	if err != nil {
		t.Fatal(err)
	}
	hash := res.Commit.Hash[:7]
	text := "T-003 of S-004 changed paths S-006's claim covers.\n\nT-003, T3, committed " + hash + " on story/S-004, `feat: [S-004] T-003 the readme`, changing `README.md`. It reaches the main branch when S-004 is accepted; `git show " + hash + "` shows it until then. Reply here if it breaks your work, or adjust to it early."
	if es := c.Entries(); c.From != "S-004" || c.To != "S-006" || strings.Join(c.About, ",") != "README.md" || len(es) != 1 || es[0].Author != "agent-S-004" || es[0].Text != text {
		t.Errorf("MS-0001: %+v\n%s", c, c.Body)
	}
	// ADR-0252: the notice is marked a notice, and awaits the told story
	if es := c.Entries(); len(es) != 1 || !es[0].Notice || es[0].Settled || c.Awaiting() != "S-006" || !strings.Contains(c.Body, " agent-S-004 S-004 (notice)\n") {
		t.Errorf("MS-0001's entry is not a notice awaiting S-006: %+v\n%s", es, c.Body)
	}
	if err := c.Validate(); err != nil {
		t.Error(err)
	}

	write(t, wt, "docs/README.md", "# Docs\n\nChanged later.\n")
	res, err = Run(context.Background(), options(repo, "docs: [S-004] T-003 the docs"))
	if err != nil {
		t.Fatal(err)
	}
	want = []Told{
		{Story: "S-006", Title: "Other S-006", Paths: []string{"docs/README.md"}, Conversation: "MS-0001"},
		{Story: "S-007", Title: "Other S-007", Paths: []string{"docs/README.md"}, Conversation: "MS-0002"},
	}
	if res.Stopped != "" || !toldAs(res.Told, want) {
		t.Fatalf("again: stopped %q %s, told %+v", res.Stopped, res.Error, res.Told)
	}
	if c, err = messages.Get(repo, "MS-0001"); err != nil {
		t.Fatal(err)
	}
	// the same agent at the same second joins the entry before it
	if strings.Join(c.About, ",") != "README.md,docs/README.md" || strings.Count(c.Body, "T-003 of S-004 changed paths S-006's claim covers.") != 2 || !strings.Contains(c.Body, "`docs: [S-004] T-003 the docs`, changing `docs/README.md`.") {
		t.Errorf("the pair's conversation is reused: %+v\n%s", c, c.Body)
	}
	if all, _ := messages.List(repo); len(all) != 2 {
		t.Errorf("one conversation per pair: %d", len(all))
	}
}

// ADR-0154, I-0125: the paths sync regenerates are told to no one, not even a
// story whose claim covers them or whose claim is empty, and a commit that
// changes only them writes no notice.
func TestRunTellsNoOneOfThePathsSyncRegenerates(t *testing.T) {
	repo, wt := project(t)
	story(t, repo, "S-006", workitem.InProgress, "design")
	story(t, repo, "S-007", workitem.Review)
	write(t, wt, "design/issues/summary.md", "# Open issues\n\nChanged on the story's branch.\n")
	write(t, wt, "design/system/flow.md", "---\ntitle: Flow\nupdated: 2026-08-31\ntopics: [all]\n---\n\n# Flow\n\nChanged on the story's branch.\n")

	res, err := Run(context.Background(), options(repo, "fix: [S-004] T-003 the flow"))
	if err != nil {
		t.Fatal(err)
	}
	if res.Stopped != "" || res.Commit == nil || !slices.Contains(res.Commit.Paths, "design/issues/summary.md") {
		t.Fatalf("stopped at %q: %s, commit %+v", res.Stopped, res.Error, res.Commit)
	}
	want := []Told{
		{Story: "S-006", Title: "Other S-006", Paths: []string{"design/system/flow.md"}, Conversation: "MS-0001"},
		{Story: "S-007", Title: "Other S-007", Paths: []string{"design/system/flow.md"}, Conversation: "MS-0002"},
	}
	if !toldAs(res.Told, want) {
		t.Fatalf("told %+v, want %+v", res.Told, want)
	}
	c, err := messages.Get(repo, "MS-0001")
	if err != nil {
		t.Fatal(err)
	}
	// the widened claims' overlap note joins the entry and may name the summary
	if !strings.Contains(c.Body, "`fix: [S-004] T-003 the flow`, changing `design/system/flow.md`. It reaches") {
		t.Errorf("the notice names the flow alone: %+v\n%s", c, c.Body)
	}

	write(t, wt, "design/issues/summary.md", "# Open issues\n\nChanged again.\n")
	res, err = Run(context.Background(), options(repo, "fix: [S-004] T-003 the summary"))
	if err != nil {
		t.Fatal(err)
	}
	if res.Stopped != "" || res.Commit == nil || !slices.Equal(res.Commit.Paths, []string{"design/issues/summary.md"}) || res.Told == nil || len(res.Told) != 0 {
		t.Fatalf("again: stopped at %q: %s, commit %+v, told %+v", res.Stopped, res.Error, res.Commit, res.Told)
	}
	if all, _ := messages.List(repo); len(all) != 2 {
		t.Errorf("a commit of the summary alone writes no notice: %d conversations", len(all))
	}
	if c, err = messages.Get(repo, "MS-0001"); err != nil || strings.Count(c.Body, "changed paths S-006's claim covers.") != 1 {
		t.Errorf("MS-0001 after the summary's commit: %v\n%s", err, c.Body)
	}
}

// ADR-0334, I-0432: a commit that records or bumps an issue tells no one, not
// even a story whose claim covers the issues folder or whose claim is empty,
// since a rebase merges an issue file by its instances (ADR-0126); with the
// issues folder in flai's built-in shared set, the claim it grows onto the
// other story's opens no conversation either.
func TestRunTellsNoOneOfAnIssueFile(t *testing.T) {
	repo, wt := project(t)
	story(t, repo, "S-006", workitem.InProgress, "design")
	story(t, repo, "S-007", workitem.Review)
	// the issue and its summary as flai issue new --commit writes them, dated
	// now, so that the check does not find it open too long with no story
	now := time.Now().UTC().Truncate(time.Second)
	wr := *repo
	wr.Root = wt
	is, err := issues.New(&wr, issues.NewOptions{Title: "A bump", Class: "efficiency", Cost: "5m", Story: "S-004", Note: "S-004 met it.", Now: now, Runner: execx.System{}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := issues.WriteSummary(&wr, now); err != nil {
		t.Fatal(err)
	}
	issuePath, err := filepath.Rel(wt, is.Path)
	if err != nil {
		t.Fatal(err)
	}
	issuePath = filepath.ToSlash(issuePath)

	res, err := Run(context.Background(), options(repo, "docs: [S-004] record I-0001 A bump"))
	if err != nil {
		t.Fatal(err)
	}
	if res.Stopped != "" || res.Commit == nil || !slices.Contains(res.Commit.Paths, issuePath) {
		t.Fatalf("stopped at %q: %s, check %+v, commit %+v", res.Stopped, res.Error, res.Check, res.Commit)
	}
	if res.Told == nil || len(res.Told) != 0 {
		t.Errorf("an issue's commit tells no one: told %+v", res.Told)
	}
	if all, _ := messages.List(repo); len(all) != 0 {
		t.Errorf("an issue's commit opens no conversation: %+v", all)
	}
}

// S-0333: a notice that cannot be written is logged, is not in told, and does
// not stop the close.
func TestRunGoesOnWhenANoticeCannotBeWritten(t *testing.T) {
	repo, wt := project(t)
	story(t, repo, "S-006", workitem.InProgress)
	write(t, repo.Root, "wip/messages", "a file where the folder goes\n")
	write(t, wt, "README.md", "# good\n\nChanged on the story's branch.\n")
	var logs strings.Builder
	o := options(repo, "feat: [S-004] T-003 the readme")
	o.Logger = slog.New(slog.NewTextHandler(&logs, nil))

	res, err := Run(context.Background(), o)
	if err != nil {
		t.Fatal(err)
	}
	if res.Stopped != "" || res.Told == nil || len(res.Told) != 0 || get(t, repo, "T-003").Status != workitem.Done {
		t.Fatalf("stopped at %q: %s, told %+v", res.Stopped, res.Error, res.Told)
	}
	if !strings.Contains(logs.String(), "change notice not sent") || !strings.Contains(logs.String(), "item=S-006") {
		t.Errorf("logs:\n%s", logs.String())
	}
}

// toldAs reports whether told is want, in order.
func toldAs(told, want []Told) bool {
	return slices.EqualFunc(told, want, func(a, b Told) bool {
		return a.Story == b.Story && a.Title == b.Title && a.Conversation == b.Conversation && slices.Equal(a.Paths, b.Paths)
	})
}

// S-0367: the commit step runs the fix over the paths it commits before it
// commits them, so the commit holds what the fix wrote, and the sync after it
// runs the fix again over what the branch changes, which finds nothing left.
func TestRunCommitsWhatTheFixWrote(t *testing.T) {
	repo, wt := project(t)
	write(t, wt, "README.md", "# good\n\n\n\nChanged on the story's branch.\n")
	const fixed = "# good\n\nChanged on the story's branch.\n"
	var calls [][]string
	o := options(repo, "docs: change the readme")
	o.Fix = func(dir string, paths []string) ([]string, error) {
		calls = append(calls, slices.Clone(paths))
		if dir != wt {
			t.Errorf("the fix ran in %s, not the worktree %s", dir, wt)
		}
		p := filepath.Join(dir, "README.md")
		data, err := os.ReadFile(p)
		if err != nil || string(data) == fixed {
			return nil, err
		}
		return []string{"README.md"}, os.WriteFile(p, []byte(fixed), 0o644)
	}

	res, err := Run(context.Background(), o)
	if err != nil {
		t.Fatal(err)
	}
	if res.Stopped != "" || res.Commit == nil {
		t.Fatalf("stopped at %q: %s, commit %+v", res.Stopped, res.Error, res.Commit)
	}
	if got := git(t, wt, "show", res.Commit.Hash+":README.md"); got+"\n" != fixed {
		t.Errorf("the commit holds %q, not what the fix wrote", got)
	}
	if len(calls) != 2 || !slices.Equal(calls[0], []string{"README.md"}) || !slices.Contains(calls[1], "README.md") {
		t.Errorf("the fix was called with %v; want the commit's paths, then the branch's after the sync", calls)
	}
	if res.Sync == nil || len(res.Sync.Fixed) != 0 || git(t, wt, "status", "--porcelain") != "" {
		t.Errorf("the sync fixed %v or left the worktree changed", res.Sync)
	}
}

// S-0367: a fix that fails leaves the paths as they are, and the close goes
// on and commits them.
func TestRunCommitsWhenTheFixFails(t *testing.T) {
	repo, wt := project(t)
	write(t, wt, "README.md", "# good\n\nChanged on the story's branch.\n")
	o := options(repo, "docs: change the readme")
	o.Fix = func(string, []string) ([]string, error) { return nil, os.ErrPermission }

	res, err := Run(context.Background(), o)
	if err != nil {
		t.Fatal(err)
	}
	if res.Stopped != "" || res.Commit == nil || !slices.Equal(res.Commit.Paths, []string{"README.md"}) {
		t.Fatalf("stopped at %q: %s, commit %+v", res.Stopped, res.Error, res.Commit)
	}
}

// layerUnder is I-0127's case: T-003 and a second open task of S-004 with
// disjoint touches, each with its file changed in the worktree, and the main
// checkout's HEAD tagged tag. It returns the project, the worktree, and the
// second task's ID.
func layerUnder(t *testing.T, tag string) (*workitem.Repo, string, string) {
	t.Helper()
	repo, wt := project(t)
	git(t, repo.Root, "tag", tag)
	setTouches(t, repo, "T-003", "src/one")
	second := newTask(t, repo, "Second", "src/two.go")
	write(t, wt, "src/one/a.go", "package one\n")
	write(t, wt, "src/two.go", "package two\n")
	return repo, wt, second
}

// I-0127, ADR-0142: a flai a minor or major version behind the newest flai
// release in the project's history refuses the close before any step, naming
// both versions and the upgrade, and changes nothing: no commit, the
// worktree's changes as they were, the task in progress, no touches widened,
// and nothing logged.
func TestRunRefusesAMinorOrMajorVersionBehind(t *testing.T) {
	for _, tc := range []struct{ version, running, behind string }{
		{"1.9.3", "1.9.3", "minor"},
		{"v1.9.3", "1.9.3", "minor"},
		{"0.12.0", "0.12.0", "major"},
	} {
		t.Run(tc.version, func(t *testing.T) {
			repo, wt, second := layerUnder(t, "flai/v1.10.0")
			head, status := git(t, wt, "rev-parse", "HEAD"), git(t, wt, "status", "--porcelain", "--untracked-files=all")
			before := narrative(t, repo)
			touches := map[string]string{}
			for _, id := range []string{"T-003", second, "S-004"} {
				touches[id] = strings.Join(get(t, repo, id).Touches, ",")
			}
			o := options(repo, "feat: [S-004] T-003 one")
			o.Version = tc.version

			res, err := Run(context.Background(), o)
			if err == nil {
				t.Fatalf("the close went ahead: stopped %q, commit %+v", res.Stopped, res.Commit)
			}
			for _, want := range []string{"flai task done refuses to close T-003", "this flai is " + tc.running + ", a " + tc.behind + " version behind flai 1.10.0", "ADR-0142", "upgrade it with " + buildinfo.UpgradeCommand} {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("error lacks %q: %v", want, err)
				}
			}
			var outdated *OutdatedError
			if !errors.As(err, &outdated) {
				t.Fatalf("the refusal is not an *OutdatedError: %T", err)
			}
			if want := (OutdatedError{Task: "T-003", Running: tc.running, Newest: "1.10.0", Behind: tc.behind, RunningRules: buildinfo.TaskDoneRules, Upgrade: buildinfo.UpgradeCommand}); *outdated != want {
				t.Errorf("refusal %+v, want %+v", *outdated, want)
			}
			if res.Task != "T-003" || res.Commit != nil || res.Move != nil || res.Log != nil || res.Touches != nil {
				t.Errorf("a step ran: %+v", res)
			}
			if git(t, wt, "rev-parse", "HEAD") != head || git(t, wt, "status", "--porcelain", "--untracked-files=all") != status {
				t.Error("the worktree changed")
			}
			if st := get(t, repo, "T-003").Status; st != workitem.InProgress {
				t.Errorf("T-003 is %s", st)
			}
			for id, want := range touches {
				if got := strings.Join(get(t, repo, id).Touches, ","); got != want {
					t.Errorf("%s touches %s, want %s", id, got, want)
				}
			}
			if narrative(t, repo) != before {
				t.Error("the narrative was logged to")
			}
		})
	}
}

// ADR-0142: a flai of the newest release, one a patch behind it, whose inbox
// warns, and a build that is not a release close I-0127's case as before:
// the task's own file committed, the sibling's left.
func TestRunClosesWithinAPatchOfTheNewestRelease(t *testing.T) {
	for _, tc := range []struct {
		version, tag string
		warned       bool
	}{
		{"1.10.0", "flai/v1.10.0", false},
		{"1.10.0", "flai/v1.10.2", true},
		{"dev", "flai/v1.10.0", false},
	} {
		t.Run(tc.version+" under "+tc.tag, func(t *testing.T) {
			repo, _, _ := layerUnder(t, tc.tag)
			o := options(repo, "feat: [S-004] T-003 one")
			o.Version = tc.version

			res, err := Run(context.Background(), o)
			if err != nil {
				t.Fatal(err)
			}
			if res.Stopped != "" || res.Commit == nil || strings.Join(res.Commit.Paths, ",") != "src/one/a.go" || strings.Join(res.Left, ",") != "src/two.go" {
				t.Fatalf("stopped at %q: %s, commit %+v, left %v", res.Stopped, res.Error, res.Commit, res.Left)
			}
			if st := get(t, repo, "T-003").Status; st != workitem.Done {
				t.Errorf("T-003 is %s", st)
			}
			if res.Inbox == nil {
				t.Fatal("the inbox was not read")
			}
			if warned := res.Inbox.FlaiOutdated != nil; warned != tc.warned {
				t.Errorf("the inbox warns %v (%+v), want %v", warned, res.Inbox.FlaiOutdated, tc.warned)
			}
		})
	}
}

// layerUnderRules is layerUnder with the newest flai release tagged on a
// commit of main whose task-done rules file holds rules (ADR-0180).
func layerUnderRules(t *testing.T, tag string, rules int) (*workitem.Repo, string) {
	t.Helper()
	repo, wt := project(t)
	write(t, repo.Root, buildinfo.TaskDoneRulesPath, fmt.Sprintf("%d\n", rules))
	git(t, repo.Root, "add", buildinfo.TaskDoneRulesPath)
	git(t, repo.Root, "commit", "-q", "-m", "flai "+tag)
	git(t, repo.Root, "tag", "-a", tag, "-m", tag)
	setTouches(t, repo, "T-003", "src/one")
	newTask(t, repo, "Second", "src/two.go")
	write(t, wt, "src/one/a.go", "package one\n")
	write(t, wt, "src/two.go", "package two\n")
	return repo, wt
}

// I-0157, ADR-0180: a flai a minor version behind the newest release closes
// the task when that release kept its task-done rules number, as each of
// I-0157's instances should have, and the inbox it answers still warns.
func TestRunClosesAMinorVersionBehindAReleaseThatKeptTheRules(t *testing.T) {
	repo, _ := layerUnderRules(t, "flai/v1.10.0", 4)
	o := options(repo, "feat: [S-004] T-003 one")
	o.Version, o.Rules = "1.9.3", 4

	res, err := Run(context.Background(), o)
	if err != nil {
		t.Fatal(err)
	}
	if res.Stopped != "" || res.Commit == nil || strings.Join(res.Commit.Paths, ",") != "src/one/a.go" {
		t.Fatalf("stopped at %q: %s, commit %+v", res.Stopped, res.Error, res.Commit)
	}
	if st := get(t, repo, "T-003").Status; st != workitem.Done {
		t.Errorf("T-003 is %s", st)
	}
	if res.Inbox == nil || res.Inbox.FlaiOutdated == nil || res.Inbox.FlaiOutdated.NewestRules != 4 {
		t.Errorf("the inbox does not warn of 1.10.0 with rules 4: %+v", res.Inbox)
	}
}

// ADR-0180: a release that raised the task-done rules number refuses a flai
// below it, a minor or only a patch behind, and one a major version behind
// is refused whatever its number; the refusal names both numbers and
// changes nothing.
func TestRunRefusesAFlaiBelowTheNewestRules(t *testing.T) {
	for _, tc := range []struct {
		version, tag  string
		rules, newest int
		behind, says  string
	}{
		{"1.9.3", "flai/v1.10.0", 4, 5, "rules", "this flai is 1.9.3, older than flai 1.10.0 in the project's history, which raised task done's rules from 4 to 5"},
		{"1.10.0", "flai/v1.10.1", 4, 5, "rules", "this flai is 1.10.0, older than flai 1.10.1 in the project's history, which raised task done's rules from 4 to 5"},
		{"0.12.0", "flai/v1.10.0", 5, 5, "major", "this flai is 0.12.0, a major version behind flai 1.10.0"},
	} {
		t.Run(tc.version+" under "+tc.tag, func(t *testing.T) {
			repo, wt := layerUnderRules(t, tc.tag, tc.newest)
			head := git(t, wt, "rev-parse", "HEAD")
			o := options(repo, "feat: [S-004] T-003 one")
			o.Version, o.Rules = tc.version, tc.rules

			res, err := Run(context.Background(), o)
			var outdated *OutdatedError
			if !errors.As(err, &outdated) {
				t.Fatalf("not refused: %v, stopped %q, commit %+v", err, res.Stopped, res.Commit)
			}
			if outdated.Behind != tc.behind || outdated.RunningRules != tc.rules || outdated.NewestRules != tc.newest {
				t.Errorf("refusal %+v", *outdated)
			}
			for _, want := range []string{tc.says, "ADR-0180", "upgrade it with " + buildinfo.UpgradeCommand} {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("error lacks %q: %v", want, err)
				}
			}
			if res.Commit != nil || git(t, wt, "rev-parse", "HEAD") != head || get(t, repo, "T-003").Status != workitem.InProgress {
				t.Errorf("a step ran: %+v", res)
			}
		})
	}
}

// ADR-0180: BehindRules compares task-done rules numbers when both sides
// carry one, keeps a major version behind as behind, and falls back to
// BehindRelease when either carries none.
func TestBehindRules(t *testing.T) {
	for _, tc := range []struct {
		version     string
		rules       int
		newest      string
		newestRules int
		want        string
	}{
		{"1.9.3", 1, "1.10.0", 1, ""},
		{"1.9.3", 2, "1.10.0", 1, ""},
		{"1.9.3", 1, "1.10.0", 2, "rules"},
		{"1.10.0", 1, "1.10.2", 2, "rules"},
		{"0.12.0", 1, "1.10.0", 1, "major"},
		{"1.9.3", 1, "1.10.0", 0, "minor"},
		{"1.9.3", 0, "1.10.0", 1, "minor"},
		{"1.10.0", 1, "1.10.2", 0, ""},
		{"dev", 1, "1.10.0", 2, "rules"},
		{"dev", 0, "1.10.0", 2, ""},
	} {
		if got := BehindRules(tc.version, tc.rules, tc.newest, tc.newestRules); got != tc.want {
			t.Errorf("BehindRules(%q, %d, %q, %d) = %q, want %q", tc.version, tc.rules, tc.newest, tc.newestRules, got, tc.want)
		}
	}
}

// ADR-0142, ADR-0160: BehindRelease is the refusal's rule, which the MCP
// tool task_done applies to the installed flai too: a major or a minor
// version behind is behind; a patch behind, the same, a newer version, or a
// build that is not a release is not.
func TestBehindRelease(t *testing.T) {
	for _, tc := range []struct{ version, newest, want string }{
		{"1.9.3", "1.10.0", "minor"},
		{"v1.9.3", "1.10.0", "minor"},
		{"0.12.0", "1.10.0", "major"},
		{"1.10.0", "1.10.0", ""},
		{"1.10.0", "1.10.2", ""},
		{"1.11.0", "1.10.2", ""},
		{"2.0.0", "1.10.2", ""},
		{"dev", "1.10.0", ""},
		{"1.9.3", "dev", ""},
	} {
		if got := BehindRelease(tc.version, tc.newest); got != tc.want {
			t.Errorf("BehindRelease(%q, %q) = %q, want %q", tc.version, tc.newest, got, tc.want)
		}
	}
}

// I-0272: a sync that git stopped with no path in conflict says what git
// said, with no conflicts to resolve, and the abort's way back; a stop on
// conflicts still names them.
func TestARebaseGitStoppedSaysWhatGitSaid(t *testing.T) {
	res := storygit.SyncResult{
		Branch: "story/S-004", Base: "main", Stopped: storygit.StopGitError,
		RebaseError: "error: unable to write object", Continue: "in wt nothing conflicts", Abort: "in wt, run git rebase --abort and then git symbolic-ref HEAD refs/heads/story/S-004",
	}
	err := rebaseStopped(res).Error()
	want := "the rebase of story/S-004 onto main stopped with no path in conflict; git said: error: unable to write object; in wt nothing conflicts; to abort: in wt, run git rebase --abort and then git symbolic-ref HEAD refs/heads/story/S-004"
	if err != want {
		t.Errorf("got %q\nwant %q", err, want)
	}
	res.Stopped, res.RebaseError, res.Conflicts = storygit.StopConflicts, "", []string{"a.md"}
	if err := rebaseStopped(res).Error(); !strings.HasPrefix(err, "the rebase of story/S-004 onto main stopped on conflicts in a.md; ") {
		t.Errorf("a stop on conflicts says %q", err)
	}
}
