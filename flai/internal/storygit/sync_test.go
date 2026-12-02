package storygit

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/messages"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workflow"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// Integration: these run real git.
func gitRepo(t *testing.T) string {
	t.Helper()
	if testing.Short() {
		t.Skip("integration: runs real git")
	}
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	dir := t.TempDir()
	git(t, dir, "init", "-q", "-b", "main")
	git(t, dir, "config", "user.email", "t@t")
	git(t, dir, "config", "user.name", "t")
	write(t, dir, "a.md", "one\n")
	git(t, dir, "add", "-A")
	git(t, dir, "commit", "-q", "-m", "init")
	return dir
}

func write(t *testing.T, dir, rel, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, rel), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func git(t *testing.T, dir string, args ...string) {
	t.Helper()
	if out, err := (execx.System{}).Run(dir, "git", args...); err != nil {
		t.Fatal(out, err)
	}
}

func TestUncommittedRebaseInProgressAndConflicts(t *testing.T) {
	r, dir := execx.Runner(execx.System{}), gitRepo(t)
	if got, err := Uncommitted(r, dir); err != nil || len(got) != 0 {
		t.Fatalf("clean: %v %v", got, err)
	}
	if RebaseInProgress(r, dir) || len(Conflicts(r, dir)) != 0 {
		t.Fatal("clean repository reports a rebase")
	}

	write(t, dir, "a.md", "changed\n")
	write(t, dir, "new.md", "new\n")
	if got, err := Uncommitted(r, dir); err != nil || strings.Join(got, ",") != "a.md,new.md" {
		t.Fatalf("uncommitted: %v %v", got, err)
	}
	git(t, dir, "checkout", "-q", "--", "a.md")
	_ = os.Remove(filepath.Join(dir, "new.md"))

	// a branch and main change the same line, so the rebase stops
	git(t, dir, "checkout", "-q", "-b", "story/S-0001")
	write(t, dir, "a.md", "story\n")
	git(t, dir, "commit", "-q", "-am", "story")
	git(t, dir, "checkout", "-q", "main")
	write(t, dir, "a.md", "main\n")
	git(t, dir, "commit", "-q", "-am", "main")
	git(t, dir, "checkout", "-q", "story/S-0001")
	if _, err := r.Run(dir, "git", "rebase", "main"); err == nil {
		t.Fatal("rebase did not stop")
	}
	if !RebaseInProgress(r, dir) {
		t.Error("stopped rebase not reported")
	}
	if got := Conflicts(r, dir); strings.Join(got, ",") != "a.md" {
		t.Errorf("conflicts: %v", got)
	}
	git(t, dir, "rebase", "--abort")
	if RebaseInProgress(r, dir) {
		t.Error("aborted rebase still reported")
	}
}

// ContinueRebase continues a resolved stop with no editor, stopping again on
// a later commit's conflict and finishing after the last.
func TestContinueRebase(t *testing.T) {
	r, dir := execx.Runner(execx.System{}), gitRepo(t)
	// no editor can run here: one that did would fail the continue
	git(t, dir, "config", "core.editor", "false")
	git(t, dir, "checkout", "-q", "-b", "story/S-0001")
	write(t, dir, "a.md", "story\n")
	git(t, dir, "commit", "-q", "-am", "story one")
	write(t, dir, "a.md", "story again\n")
	git(t, dir, "commit", "-q", "-am", "story two")
	git(t, dir, "checkout", "-q", "main")
	write(t, dir, "a.md", "main\n")
	git(t, dir, "commit", "-q", "-am", "main")
	git(t, dir, "checkout", "-q", "story/S-0001")
	if _, err := r.Run(dir, "git", "rebase", "main"); err == nil {
		t.Fatal("rebase did not stop")
	}

	// the first commit resolved, the second stops on the same line
	write(t, dir, "a.md", "main and story\n")
	git(t, dir, "add", "a.md")
	if err := ContinueRebase(r, dir); err == nil {
		t.Fatal("the second commit's conflict did not stop the rebase")
	}
	if !RebaseInProgress(r, dir) || strings.Join(Conflicts(r, dir), ",") != "a.md" {
		t.Fatalf("not stopped on a.md: %v", Conflicts(r, dir))
	}
	write(t, dir, "a.md", "main and story again\n")
	git(t, dir, "add", "a.md")
	if err := ContinueRebase(r, dir); err != nil {
		t.Fatalf("continue: %v", err)
	}
	if RebaseInProgress(r, dir) {
		t.Fatal("the rebase is still in progress")
	}
	out, err := r.Run(dir, "git", "log", "--format=%s", "main..HEAD")
	if err != nil || out != "story two\nstory one" {
		t.Errorf("commits after the rebase: %q %v", out, err)
	}
	if got, _ := os.ReadFile(filepath.Join(dir, "a.md")); string(got) != "main and story again\n" {
		t.Errorf("a.md: %q", got)
	}
}

// ADR-0189: AbortRebase puts a branch whose rebase stopped back at its own
// head, clean, and refuses to call a worktree back that is on another
// branch or has no rebase to abort.
func TestAbortRebase(t *testing.T) {
	r, dir := execx.Runner(execx.System{}), gitRepo(t)
	git(t, dir, "checkout", "-q", "-b", "story/S-0001")
	write(t, dir, "a.md", "story\n")
	git(t, dir, "commit", "-q", "-am", "story")
	head, _ := r.Run(dir, "git", "rev-parse", "HEAD")
	git(t, dir, "checkout", "-q", "main")
	write(t, dir, "a.md", "main\n")
	git(t, dir, "commit", "-q", "-am", "main")
	git(t, dir, "checkout", "-q", "story/S-0001")
	if _, err := r.Run(dir, "git", "rebase", "main"); err == nil {
		t.Fatal("rebase did not stop")
	}

	if err := AbortRebase(r, dir, "story/S-0001"); err != nil {
		t.Fatalf("abort: %v", err)
	}
	if RebaseInProgress(r, dir) {
		t.Error("the rebase still waits")
	}
	if got, _ := r.Run(dir, "git", "rev-parse", "HEAD"); got != head {
		t.Errorf("HEAD at %s, want the branch's head %s", got, head)
	}
	if got, err := Uncommitted(r, dir); err != nil || len(got) != 0 {
		t.Errorf("uncommitted after the abort: %v %v", got, err)
	}
	if got, _ := os.ReadFile(filepath.Join(dir, "a.md")); string(got) != "story\n" {
		t.Errorf("a.md: %q", got)
	}

	// no rebase to abort
	if err := AbortRebase(r, dir, "story/S-0001"); err == nil || !strings.Contains(err.Error(), "run git rebase --abort there") {
		t.Errorf("abort with no rebase: %v", err)
	}
	// a stop on another branch than the one named
	if _, err := r.Run(dir, "git", "rebase", "main"); err == nil {
		t.Fatal("rebase did not stop again")
	}
	if err := AbortRebase(r, dir, "story/S-0002"); err == nil || !strings.Contains(err.Error(), `has "story/S-0001" checked out, not story/S-0002`) {
		t.Errorf("abort of another branch: %v", err)
	}
}

// ADR-0189: the send back's thread title names the branch, the base, and at
// most three paths after the prefix flai serve finds it by.
func TestSentBackTitle(t *testing.T) {
	for _, c := range []struct {
		paths []string
		want  string
	}{
		{[]string{"a.md"}, "Acceptance sent back: story/S-0001 stopped rebasing onto main on conflicts in a.md"},
		{[]string{"a.md", "b.md", "c.md", "d.md"}, "Acceptance sent back: story/S-0001 stopped rebasing onto main on conflicts in a.md, b.md, c.md and 1 more"},
		{nil, "Acceptance sent back: story/S-0001 stopped rebasing onto main"},
	} {
		if got := SentBackTitle("story/S-0001", "main", c.paths); got != c.want || !strings.HasPrefix(got, SentBackPrefix) {
			t.Errorf("SentBackTitle(%v) = %q, want %q", c.paths, got, c.want)
		}
	}
}

// syncClock dates what Sync writes.
var syncClock = time.Date(2026, 10, 6, 9, 0, 0, 0, time.UTC)

// syncProject is a project in a git repository whose main branch has
// docs/guide.md, for stories to sync. Integration: it runs real git.
func syncProject(t *testing.T) *workitem.Repo {
	t.Helper()
	dir := gitRepo(t)
	write(t, dir, "system-flow.yaml", "version: 1\nname: t\nkey: t\nlayout:\n  design: design\n  docs: docs\n  wip: wip\n")
	write(t, dir, ".gitignore", ".flai-cache/\n")
	for _, d := range []string{"wip/kanban/epics", "wip/kanban/stories", "wip/kanban/tasks", "wip/agents", "docs"} {
		if err := os.MkdirAll(filepath.Join(dir, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	write(t, dir, "docs/guide.md", "line one\n")
	git(t, dir, "add", "-A")
	git(t, dir, "commit", "-q", "-m", "project")
	repo, err := workitem.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	return repo
}

// openStory saves story id in progress with touches and checks its branch
// out from main in its worktree, which it returns.
func openStory(t *testing.T, repo *workitem.Repo, id string, touches ...string) (*workitem.Item, string) {
	t.Helper()
	it := &workitem.Item{ID: id, Type: workitem.Story, Nature: "feature", Title: "Story " + id, Status: workitem.InProgress, Touches: touches}
	if err := repo.Save(it); err != nil {
		t.Fatal(err)
	}
	wt := repo.WorktreePath(id)
	git(t, repo.MainRoot, "worktree", "add", "-q", "-b", Branch(id), wt, "main")
	return it, wt
}

// syncOptions are the options to sync story with, its generated files gen.
func syncOptions(repo *workitem.Repo, story *workitem.Item, gen ...GeneratedFile) SyncOptions {
	return SyncOptions{Runner: execx.System{}, Repo: repo, Story: story, Now: syncClock, Files: Files{Generated: gen}}
}

// A clean sync rebases the branch onto main and lists what it changed
// outside the story's claim; with no other open story there is nothing to
// trial-merge.
func TestSyncRebasesOntoMainAndListsWhatIsOutsideTheClaim(t *testing.T) {
	repo := syncProject(t)
	story, wt := openStory(t, repo, "S-0001", "docs")
	commitFiles(t, wt, "feat: [S-0001] guide", "docs/guide.md", "README.md")
	commitFiles(t, repo.MainRoot, "docs: main moves on", "design/note.md")

	res, err := Sync(syncOptions(repo, story))
	if err != nil {
		t.Fatal(err)
	}
	if !res.Synced || res.Stopped != "" || res.Base != "main" || res.Branch != "story/S-0001" || res.Worktree != ".flai-cache/worktrees/S-0001" {
		t.Fatalf("result: %+v", res)
	}
	if strings.Join(res.Outside, ",") != "README.md" || len(res.Branches) != 0 || res.TrialMergeSkipped != "" || len(res.Conflicts) != 0 || len(res.Regenerated) != 0 {
		t.Errorf("checks: %+v", res)
	}
	if _, err := os.Stat(filepath.Join(wt, "design", "note.md")); err != nil {
		t.Errorf("main's commit is not under the branch: %v", err)
	}
	data, err := json.Marshal(res)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"synced":true`, `"uncommitted":[]`, `"conflicts":[]`, `"branches":[]`, `"outside_touches":["README.md"]`} {
		if !strings.Contains(string(data), want) {
			t.Errorf("json lacks %s: %s", want, data)
		}
	}
}

// ADR-0069: uncommitted changes refuse the sync, touching nothing, and name
// each path and the command to run again.
func TestSyncRefusesUncommittedChanges(t *testing.T) {
	repo := syncProject(t)
	story, wt := openStory(t, repo, "S-0001", "docs")
	commitFiles(t, repo.MainRoot, "docs: main moves on", "design/note.md")
	head, _ := (execx.System{}).Run(wt, "git", "rev-parse", "HEAD")
	write(t, wt, "docs/guide.md", "half done\n")

	o := syncOptions(repo, story)
	o.Again = "flai task done T-0001"
	res, err := Sync(o)
	if err != nil {
		t.Fatal(err)
	}
	if res.Synced || res.Stopped != StopUncommitted || res.RebaseInProgress() || strings.Join(res.Uncommitted, ",") != "docs/guide.md" || res.Abort != "" {
		t.Fatalf("result: %+v", res)
	}
	if want := "commit them on story/S-0001 (or stash them), then run flai task done T-0001 again"; res.Continue != want {
		t.Errorf("continue: %q, want %q", res.Continue, want)
	}
	if now, _ := (execx.System{}).Run(wt, "git", "rev-parse", "HEAD"); now != head {
		t.Errorf("HEAD moved: %s, was %s", now, head)
	}
}

// A rebase stopped on a conflict waits in the worktree with each path and
// how to continue or abort; a sync while it waits is refused the same way,
// touching nothing.
func TestSyncStopsOnConflictsAndRefusesARebaseInProgress(t *testing.T) {
	repo := syncProject(t)
	story, wt := openStory(t, repo, "S-0001", "docs")
	commitFiles(t, wt, "feat: [S-0001] branch's guide", "docs/guide.md")
	commitFiles(t, repo.MainRoot, "docs: main's guide", "docs/guide.md")

	res, err := Sync(syncOptions(repo, story))
	if err != nil {
		t.Fatal(err)
	}
	if res.Synced || res.Stopped != StopConflicts || !res.RebaseInProgress() || strings.Join(res.Conflicts, ",") != "docs/guide.md" || len(res.Uncommitted) != 0 {
		t.Fatalf("result: %+v", res)
	}
	if want := "in .flai-cache/worktrees/S-0001, resolve each conflicting path, git add it, then run flai stream sync S-0001 again"; res.Continue != want {
		t.Errorf("continue: %q", res.Continue)
	}
	if want := "in .flai-cache/worktrees/S-0001, run git rebase --abort, which puts story/S-0001 back as it was before the sync"; res.Abort != want {
		t.Errorf("abort: %q", res.Abort)
	}
	if res.RebaseError != "" || res.AbortUnsafe != "" {
		t.Errorf("a stop on conflicts, with the branch's ref writable, has no git error and a safe abort: %+v", res)
	}
	if !RebaseInProgress(execx.System{}, wt) {
		t.Fatal("the rebase is not left waiting")
	}
	// S-0337: the stop is a line of the conflict log
	stop := []Conflict{{At: syncClock, Story: "S-0001", Where: WhereSync, Paths: []string{"docs/guide.md"}}}
	if got := conflictLog(t, repo.CacheDir()); !reflect.DeepEqual(got, stop) {
		t.Errorf("conflict log: %+v, want %+v", got, stop)
	}

	res, err = Sync(syncOptions(repo, story))
	if err != nil {
		t.Fatal(err)
	}
	if res.Synced || res.Stopped != StopRebaseInProgress || strings.Join(res.Conflicts, ",") != "docs/guide.md" || res.Abort == "" {
		t.Fatalf("in progress: %+v", res)
	}
	if !RebaseInProgress(execx.System{}, wt) || strings.Join(Conflicts(execx.System{}, wt), ",") != "docs/guide.md" {
		t.Error("the refused sync touched the rebase")
	}
	// a rebase found waiting is the same stop, not another line
	if got := conflictLog(t, repo.CacheDir()); !reflect.DeepEqual(got, stop) {
		t.Errorf("conflict log after the refused sync: %+v, want %+v", got, stop)
	}
}

// The issue file and the summary I-0351's stops were on, as this package's
// tests stand them in for the issues package's, which imports it.
const (
	issueFile   = "design/issues/I-0001-a-friction.md"
	issuesIndex = "design/issues/summary.md"
)

// issueFiles is what a sync resolves itself in the worktree wt in I-0351's
// case: an issue file merged by its instances, each a line beginning "- ",
// ours and then those of theirs ours lacks, and the summary written from the
// issue files, each with its instances.
func issueFiles(t *testing.T, wt string) Files {
	t.Helper()
	isIssue := func(p string) bool { return strings.HasPrefix(p, "design/issues/I-") }
	summary := GeneratedFile{Path: issuesIndex, From: isIssue, Regenerate: func() error {
		dir := filepath.Join(wt, "design", "issues")
		names, err := filepath.Glob(filepath.Join(dir, "I-*.md"))
		if err != nil {
			return err
		}
		var b strings.Builder
		for _, n := range names {
			data, err := os.ReadFile(n)
			if err != nil {
				return err
			}
			var instances []string
			for _, l := range strings.Split(string(data), "\n") {
				if i, ok := strings.CutPrefix(l, "- "); ok {
					instances = append(instances, i)
				}
			}
			fmt.Fprintf(&b, "%s: %s\n", filepath.Base(n), strings.Join(instances, ", "))
		}
		return os.WriteFile(filepath.Join(dir, "summary.md"), []byte(b.String()), 0o644)
	}}
	return Files{Generated: []GeneratedFile{summary}, Merged: MergedFiles{Match: isIssue, Merge: func(p string) error {
		_, ours, theirs, err := Stages(execx.System{}, wt, p)
		if err != nil {
			return err
		}
		merged := ours
		for _, l := range strings.SplitAfter(theirs, "\n") {
			if strings.HasPrefix(l, "- ") && !strings.Contains(ours, l) {
				merged += l
			}
		}
		return os.WriteFile(filepath.Join(wt, filepath.FromSlash(p)), []byte(merged), 0o644)
	}}}
}

// i0351 is I-0351's case, stopped: main and the branch both change the same
// line of docs/tool.txt, which no merge of flai's settles, in the branch's
// first commit, and both add an instance to one issue file, and so change
// the summary, in its second. The first sync stops on docs/tool.txt alone,
// and the second commit waits behind it.
func i0351(t *testing.T) (*workitem.Repo, string, SyncOptions) {
	t.Helper()
	repo := syncProject(t)
	r := repo.MainRoot
	commitFiles(t, r, "docs: base", "docs/tool.txt", issueFile, issuesIndex)
	write(t, r, issueFile, md("# I-0001 A friction", "", "- base"))
	write(t, r, issuesIndex, "I-0001-a-friction.md: base\n")
	git(t, r, "commit", "-q", "-am", "docs: the issue")
	story, wt := openStory(t, repo, "S-0001", "docs", "design")
	write(t, wt, "docs/tool.txt", "the branch's tool\n")
	git(t, wt, "commit", "-q", "-am", "feat: [S-0001] the branch's tool")
	write(t, wt, issueFile, md("# I-0001 A friction", "", "- base", "- branch"))
	write(t, wt, issuesIndex, "I-0001-a-friction.md: base, branch\n")
	git(t, wt, "commit", "-q", "-am", "docs: [S-0001] an instance")
	write(t, r, "docs/tool.txt", "main's tool\n")
	write(t, r, issueFile, md("# I-0001 A friction", "", "- base", "- main"))
	write(t, r, issuesIndex, "I-0001-a-friction.md: base, main\n")
	git(t, r, "commit", "-q", "-am", "docs: main's tool and instance")
	o := syncOptions(repo, story)
	o.Files = issueFiles(t, wt)

	res, err := Sync(o)
	if err != nil {
		t.Fatal(err)
	}
	if res.Stopped != StopConflicts || res.Resumed || strings.Join(res.Conflicts, ",") != "docs/tool.txt" {
		t.Fatalf("the first sync: %+v", res)
	}
	return repo, wt, o
}

// I-0351, ADR-0294: once the agent resolves and stages the stop the sync
// left, the sync run again continues the rebase, merges the issue file and
// writes the summary again at the later stop on them, as its own rebase
// does, and finishes it, with no rebase left waiting and nothing to commit.
// git diff --check's whitespace errors are no conflict marker.
func TestSyncContinuesARebaseWhoseStopTheAgentResolvedAndSettlesTheStopsAfterIt(t *testing.T) {
	repo, wt, o := i0351(t)
	r := execx.System{}
	write(t, wt, "docs/tool.txt", "main's and the branch's tool \n")
	git(t, wt, "add", "docs/tool.txt")

	res, err := Sync(o)
	if err != nil {
		t.Fatal(err)
	}
	if !res.Synced || !res.Resumed || res.Stopped != "" || len(res.Conflicts) != 0 {
		t.Fatalf("the second sync: %+v", res)
	}
	if strings.Join(res.Merged, ",") != issueFile || strings.Join(res.Regenerated, ",") != issuesIndex {
		t.Errorf("merged %v and regenerated %v, want %s and %s", res.Merged, res.Regenerated, issueFile, issuesIndex)
	}
	if RebaseInProgress(r, wt) {
		t.Fatal("a rebase still waits")
	}
	if got, _ := r.Run(wt, "git", "show", "HEAD:"+issueFile); got+"\n" != md("# I-0001 A friction", "", "- base", "- main", "- branch") {
		t.Errorf("the issue file is not merged by its instances:\n%s", got)
	}
	if got, _ := r.Run(wt, "git", "show", "HEAD:"+issuesIndex); got != "I-0001-a-friction.md: base, main, branch" {
		t.Errorf("the summary is not written from the merged issue: %q", got)
	}
	if got, _ := r.Run(wt, "git", "log", "--format=%s", "main..HEAD"); got != "docs: [S-0001] an instance\nfeat: [S-0001] the branch's tool" {
		t.Errorf("the branch's commits:\n%s", got)
	}
	if st, _ := Uncommitted(r, wt); len(st) != 0 {
		t.Errorf("the worktree is not clean: %v", st)
	}
	// the stop the agent resolved is the first sync's line, and none is added
	if got := conflictLog(t, repo.CacheDir()); len(got) != 1 {
		t.Errorf("conflict log: %+v, want the first sync's stop alone", got)
	}
	if data, _ := json.Marshal(res); !strings.Contains(string(data), `"resumed":true`) {
		t.Errorf("json: %s", data)
	}
}

// ADR-0294 §1: a sync run again on a stop the agent has not resolved and
// staged, a path left unmerged, one staged with its conflict markers, or a
// tracked file changed and not staged, is refused as before, touching
// nothing, naming the path.
func TestSyncRefusesAStopNotResolvedAndStagedNamingThePath(t *testing.T) {
	_, wt, o := i0351(t)
	r := execx.System{}
	head, _ := r.Run(wt, "git", "rev-parse", "HEAD")
	refused := func(what, path string) {
		t.Helper()
		res, err := Sync(o)
		if err != nil {
			t.Fatalf("%s: %v", what, err)
		}
		if res.Synced || res.Resumed || res.Stopped != StopRebaseInProgress || strings.Join(res.Conflicts, ",") != path || res.Abort == "" {
			t.Fatalf("%s: %+v", what, res)
		}
		if want := "in .flai-cache/worktrees/S-0001, resolve each conflicting path, git add it, then run flai stream sync S-0001 again"; res.Continue != want {
			t.Errorf("%s: continue %q, want %q", what, res.Continue, want)
		}
		if now, _ := r.Run(wt, "git", "rev-parse", "HEAD"); now != head || !RebaseInProgress(r, wt) {
			t.Errorf("%s: the refused sync touched the rebase: HEAD %s, was %s", what, now, head)
		}
	}

	refused("unmerged", "docs/tool.txt")
	git(t, wt, "add", "docs/tool.txt")
	refused("staged with its markers", "docs/tool.txt")
	if got, _ := r.Run(wt, "git", "diff", "--cached", "--name-only"); got != "docs/tool.txt" {
		t.Errorf("the refused sync changed what is staged: %q", got)
	}
	write(t, wt, "docs/tool.txt", "main's and the branch's tool\n")
	git(t, wt, "add", "docs/tool.txt")
	write(t, wt, "docs/guide.md", "changed and not staged\n")
	refused("a tracked file not staged", "docs/guide.md")
	if got, _ := os.ReadFile(filepath.Join(wt, "docs", "guide.md")); string(got) != "changed and not staged\n" {
		t.Errorf("the refused sync changed the unstaged file: %q", got)
	}
}

// ADR-0294 §5: Rebase without Resume, as flai accept and the merge queue run
// it, refuses a rebase in progress whose stop is resolved and staged,
// touching nothing, and says to run the sync again; ResolvedStop finds it
// resolved, and the unresolved stop's path before it.
func TestRebaseAloneRefusesAResolvedStop(t *testing.T) {
	_, wt, o := i0351(t)
	r := execx.System{}
	if got, err := ResolvedStop(r, wt, "story/S-0001"); err != nil || strings.Join(got, ",") != "docs/tool.txt" {
		t.Errorf("ResolvedStop on the unmerged stop: %v %v", got, err)
	}
	write(t, wt, "docs/tool.txt", "main's and the branch's tool\n")
	git(t, wt, "add", "docs/tool.txt")
	if got, err := ResolvedStop(r, wt, "story/S-0001"); err != nil || len(got) != 0 {
		t.Errorf("ResolvedStop on the resolved stop: %v %v", got, err)
	}
	head, _ := r.Run(wt, "git", "rev-parse", "HEAD")
	o.Resume = false

	res, err := Rebase(o)
	if err != nil {
		t.Fatal(err)
	}
	if res.Synced || res.Resumed || res.Stopped != StopRebaseInProgress || len(res.Conflicts) != 0 {
		t.Fatalf("result: %+v", res)
	}
	if want := "in .flai-cache/worktrees/S-0001, git add the resolved paths, then run flai stream sync S-0001 again"; res.Continue != want {
		t.Errorf("continue %q, want %q", res.Continue, want)
	}
	if now, _ := r.Run(wt, "git", "rev-parse", "HEAD"); now != head || !RebaseInProgress(r, wt) {
		t.Errorf("the refused rebase touched the stop: HEAD %s, was %s", now, head)
	}
}

// ADR-0294 §1, §3: a rebase waiting in the worktree that is not of the
// story's branch, or whose state lacks orig-head, is refused, touching
// nothing, naming git rebase --abort and a fresh sync.
func TestSyncRefusesARebaseItCannotContinueAsTheBranchsOwn(t *testing.T) {
	_, wt, o := i0351(t)
	r := execx.System{}
	write(t, wt, "docs/tool.txt", "main's and the branch's tool\n")
	git(t, wt, "add", "docs/tool.txt")
	state, ok := rebaseStateDir(r, wt)
	if !ok {
		t.Fatal("no rebase waits")
	}
	refused := func(what, why string) {
		t.Helper()
		res, err := Sync(o)
		if err != nil {
			t.Fatalf("%s: %v", what, err)
		}
		if res.Synced || res.Resumed || res.Stopped != StopRebaseInProgress || !RebaseInProgress(r, wt) {
			t.Fatalf("%s: %+v", what, res)
		}
		want := "run git rebase --abort there, then run flai stream sync S-0001 again to rebase afresh"
		if !strings.Contains(res.Continue, why) || !strings.HasSuffix(res.Continue, want) {
			t.Errorf("%s: continue %q, want it to say %q and end %q", what, res.Continue, why, want)
		}
		if _, err := ResolvedStop(r, wt, "story/S-0001"); err == nil || !strings.Contains(err.Error(), why) {
			t.Errorf("%s: ResolvedStop: %v, want %q", what, err, why)
		}
	}

	write(t, state, "head-name", "refs/heads/another\n")
	refused("another branch's", "the rebase waiting there is of refs/heads/another, not of story/S-0001")
	write(t, state, "head-name", "refs/heads/story/S-0001\n")
	if err := os.Remove(filepath.Join(state, "orig-head")); err != nil {
		t.Fatal(err)
	}
	refused("no orig-head", "does not record the branch's head before it")
}

// readOnlyCommonDir makes the main checkout's .git read-only but for
// story's registration, as a story's agent container mounts them (ADR-0246),
// and makes it writable again before the test's folders are removed. Root
// ignores file modes, so the test is skipped under root.
func readOnlyCommonDir(t *testing.T, repo *workitem.Repo, story string) {
	t.Helper()
	if os.Geteuid() == 0 {
		t.Skip("root ignores file modes, so the common dir cannot be made read-only")
	}
	common := filepath.Join(repo.MainRoot, ".git")
	// restore before TempDir's own cleanup, which runs after, removes it
	t.Cleanup(func() { chmodTree(t, common, "", 0o755, 0o644) })
	chmodTree(t, common, filepath.Join(common, "worktrees", story), 0o555, 0o444)
}

// I-0272: on a common dir read-only but for the story's registration, the
// rebase's first pick cannot write its objects and git stops the rebase with
// no path in conflict. The sync names git's own error as what stopped it,
// gives nothing to resolve, and, since git cannot lock the branch's ref
// there, does not promise that git rebase --abort puts the branch back: it
// names git symbolic-ref after it. The branch stays at its head, no conflict
// is logged, and the steps it names put the worktree back on the branch,
// clean, with no rebase waiting.
func TestSyncOnAReadOnlyCommonDirStopsOnGitsErrorAndKeepsTheBranch(t *testing.T) {
	isolateGit(t)
	repo := syncProject(t)
	story, wt := openStory(t, repo, "S-0001", "docs")
	commitFiles(t, wt, "feat: [S-0001] guide", "docs/guide.md")
	commitFiles(t, repo.MainRoot, "docs: main moves on", "design/note.md")
	r := execx.Runner(execx.System{})
	head, err := r.Run(wt, "git", "rev-parse", "refs/heads/story/S-0001")
	if err != nil {
		t.Fatal(head, err)
	}
	readOnlyCommonDir(t, repo, "S-0001")

	res, err := Sync(syncOptions(repo, story))
	if err != nil {
		t.Fatal(err)
	}
	if res.Synced || res.Stopped != StopGitError || !res.RebaseInProgress() || len(res.Conflicts) != 0 {
		t.Fatalf("result: %+v", res)
	}
	if !strings.Contains(res.RebaseError, "error: ") || !strings.Contains(strings.ToLower(res.RebaseError), "permission") {
		t.Errorf("the stop should name git's own error: %q", res.RebaseError)
	}
	if want := "in .flai-cache/worktrees/S-0001 nothing conflicts, so there is nothing to resolve: once what git said is cleared, run flai stream sync S-0001 again"; res.Continue != want {
		t.Errorf("continue: %q, want %q", res.Continue, want)
	}
	if !strings.Contains(res.AbortUnsafe, "refs/heads/story/S-0001") {
		t.Errorf("the abort should be unsafe for git's failure to lock the branch's ref: %q", res.AbortUnsafe)
	}
	want := "in .flai-cache/worktrees/S-0001, run git rebase --abort and then git symbolic-ref HEAD refs/heads/story/S-0001: git cannot update refs/heads/story/S-0001 there (" +
		res.AbortUnsafe + "), so the abort alone leaves HEAD detached; story/S-0001 stays at its head " + head[:12]
	if res.Abort != want {
		t.Errorf("abort: %q, want %q", res.Abort, want)
	}
	if now, _ := r.Run(wt, "git", "rev-parse", "refs/heads/story/S-0001"); now != head {
		t.Errorf("the branch moved from %s to %s", head, now)
	}
	if got := conflictLog(t, repo.CacheDir()); len(got) != 0 {
		t.Errorf("a stop with no conflict is no line of the conflict log: %+v", got)
	}

	// the way back the stop names, with the common dir still read-only
	_, _ = r.Run(wt, "git", "rebase", "--abort")
	git(t, wt, "symbolic-ref", "HEAD", "refs/heads/story/S-0001")
	if RebaseInProgress(r, wt) {
		t.Error("a rebase still waits after the way back")
	}
	if got := headOf(t, wt); got != "story/S-0001" {
		t.Errorf("after the way back %s is checked out", got)
	}
	if now, _ := r.Run(wt, "git", "rev-parse", "HEAD"); now != head {
		t.Errorf("after the way back HEAD is %s, want the branch's head %s", now, head)
	}
	if dirty, err := Uncommitted(r, wt); err != nil || len(dirty) != 0 {
		t.Errorf("uncommitted after the way back: %v %v", dirty, err)
	}
}

// I-0272: on a common dir read-only but for the story's registration, with
// main not ahead, the rebase has nothing to do and the sync stands, but git
// cannot write the trial merge's objects: the result says the trial merge did
// not run to its end, and why, rather than reading clean.
func TestSyncOnAReadOnlyCommonDirSaysTheTrialMergeDidNotRun(t *testing.T) {
	isolateGit(t)
	repo, story, _, _ := conflictingPair(t)
	readOnlyCommonDir(t, repo, "S-0001")

	res, err := Sync(syncOptions(repo, story))
	if err != nil {
		t.Fatal(err)
	}
	if res.TrialMergeSkipped != "" {
		t.Skip(res.TrialMergeSkipped)
	}
	if !res.Synced || res.Stopped != "" || len(res.Branches) != 0 {
		t.Fatalf("result: %+v", res)
	}
	gits := strings.Contains(res.TrialMergeFailed, "error: ") || strings.Contains(res.TrialMergeFailed, "fatal: ")
	if !gits || !strings.HasPrefix(res.TrialMergeFailed, "git could not trial-merge story/S-0001 with story/S-0002: ") {
		t.Errorf("the trial merge should be reported not run, with git's error: %q", res.TrialMergeFailed)
	}
	data, err := json.Marshal(res)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `"trial_merge_failed":"git could not trial-merge story/S-0001 with story/S-0002: `) {
		t.Errorf("json lacks trial_merge_failed: %s", data)
	}
}

// gitSaid keeps git's error and fatal lines, each once, and falls back to
// the error's first line when git printed none.
func TestGitSaidIsGitsErrorAndFatalLines(t *testing.T) {
	for _, c := range []struct{ err, want string }{
		{"git rebase main: exit status 1\nerror: a\nhint: resolve\nerror: a\nfatal: b", "error: a; fatal: b"},
		{"git x: exit status 1\nsomething else", "git x: exit status 1"},
	} {
		if got := gitSaid(errors.New(c.err)); got != c.want {
			t.Errorf("gitSaid(%q) = %q, want %q", c.err, got, c.want)
		}
	}
}

// ADR-0098: a stop on generated files alone is resolved by writing them
// again and continued, for each commit that stops on them.
func TestSyncRegeneratesGeneratedFilesItStopsOnAlone(t *testing.T) {
	repo := syncProject(t)
	story, wt := openStory(t, repo, "S-0001", "docs")
	commitFiles(t, wt, "feat: [S-0001] one", "docs/gen.md")
	commitFiles(t, wt, "feat: [S-0001] two", "docs/gen.md", "docs/two.md")
	commitFiles(t, repo.MainRoot, "docs: main's gen", "docs/gen.md")
	gen := GeneratedFile{Path: "docs/gen.md", Regenerate: func() error {
		return os.WriteFile(filepath.Join(wt, "docs", "gen.md"), []byte("regenerated\n"), 0o644)
	}}

	res, err := Sync(syncOptions(repo, story, gen))
	if err != nil {
		t.Fatal(err)
	}
	if !res.Synced || strings.Join(res.Regenerated, ",") != "docs/gen.md,docs/gen.md" {
		t.Fatalf("result: %+v", res)
	}
	if got, _ := os.ReadFile(filepath.Join(wt, "docs", "gen.md")); string(got) != "regenerated\n" {
		t.Errorf("docs/gen.md: %q", got)
	}
	// S-0337: a stop settled by generated files alone is no conflict
	if got := conflictLog(t, repo.CacheDir()); len(got) != 0 {
		t.Errorf("conflict log: %+v", got)
	}
}

// listing is the generated file docs/gen.md that lists the files under
// docs/items in the worktree wt, as the issues summary lists the issue files.
func listing(wt string) GeneratedFile {
	return GeneratedFile{Path: "docs/gen.md", Regenerate: func() error {
		items, err := os.ReadDir(filepath.Join(wt, "docs", "items"))
		if err != nil {
			return err
		}
		var b strings.Builder
		for _, it := range items {
			b.WriteString(it.Name() + "\n")
		}
		return os.WriteFile(filepath.Join(wt, "docs", "gen.md"), []byte(b.String()), 0o644)
	}}
}

// I-0266, ADR-0286: a later commit that adds a file the generated file is
// written from, and leaves the generated file alone, replays cleanly over
// the file written at a stop, so once the rebase finishes the sync writes it
// again at the branch's head and commits it.
func TestSyncWritesTheGeneratedFilesAgainAtTheHeadAfterAStopOnThem(t *testing.T) {
	repo := syncProject(t)
	story, wt := openStory(t, repo, "S-0001", "docs")
	commitFiles(t, wt, "feat: [S-0001] one", "docs/items/a.md", "docs/gen.md")
	commitFiles(t, wt, "feat: [S-0001] two", "docs/items/b.md")
	commitFiles(t, repo.MainRoot, "docs: main's", "docs/items/m.md", "docs/gen.md")

	res, err := Sync(syncOptions(repo, story, listing(wt)))
	if err != nil {
		t.Fatal(err)
	}
	if !res.Synced || strings.Join(res.Regenerated, ",") != "docs/gen.md" || strings.Join(res.RegeneratedAtHead, ",") != "docs/gen.md" {
		t.Fatalf("result: %+v", res)
	}
	r := execx.System{}
	if got, _ := r.Run(wt, "git", "show", "HEAD:docs/gen.md"); got != "a.md\nb.md\nm.md" {
		t.Errorf("the head's docs/gen.md does not list every file under docs/items: %q", got)
	}
	if got, _ := r.Run(wt, "git", "log", "--format=%s", "main..HEAD"); got != "docs: [S-0001] write the generated files again at the branch's head\nfeat: [S-0001] two\nfeat: [S-0001] one" {
		t.Errorf("the branch's commits:\n%s", got)
	}
	if got, _ := r.Run(wt, "git", "show", "--name-only", "--format=", "HEAD"); got != "docs/gen.md" {
		t.Errorf("the commit at the head changed %q", got)
	}
	if st, _ := Uncommitted(r, wt); len(st) != 0 {
		t.Errorf("the worktree is not clean: %v", st)
	}
	if data, _ := json.Marshal(res); !strings.Contains(string(data), `"regenerated_at_head":["docs/gen.md"]`) {
		t.Errorf("json: %s", data)
	}
}

// ADR-0286 §1: a rebase that met no stop writes no generated file again at
// the head and adds no commit, even where the head's would render otherwise.
func TestSyncWhoseRebaseDidNotStopWritesNothingAgainAtTheHead(t *testing.T) {
	repo := syncProject(t)
	story, wt := openStory(t, repo, "S-0001", "docs")
	commitFiles(t, wt, "feat: [S-0001] item", "docs/items/b.md")
	commitFiles(t, repo.MainRoot, "docs: main moves on", "design/note.md")
	r := execx.System{}

	res, err := Sync(syncOptions(repo, story, listing(wt)))
	if err != nil {
		t.Fatal(err)
	}
	if !res.Synced || len(res.Regenerated) != 0 || len(res.RegeneratedAtHead) != 0 {
		t.Fatalf("result: %+v", res)
	}
	if got, _ := r.Run(wt, "git", "log", "--format=%s", "main..HEAD"); got != "feat: [S-0001] item" {
		t.Errorf("the branch's commits:\n%s", got)
	}
	if _, err := os.Stat(filepath.Join(wt, "docs", "gen.md")); !os.IsNotExist(err) {
		t.Errorf("docs/gen.md was written: %v", err)
	}
	if data, _ := json.Marshal(res); !strings.Contains(string(data), `"regenerated_at_head":[]`) {
		t.Errorf("json: %s", data)
	}
}

// ADR-0286 §3: a generated file written again at the head that equals the
// head's by its Same, as a summary whose updated line alone changed, is put
// back as the head has it, and nothing is committed.
func TestSyncCommitsNoGeneratedFileTheHeadsEqualsBySame(t *testing.T) {
	repo := syncProject(t)
	story, wt := openStory(t, repo, "S-0001", "docs")
	commitFiles(t, wt, "feat: [S-0001] one", "docs/gen.md")
	commitFiles(t, repo.MainRoot, "docs: main's gen", "docs/gen.md")
	writes := 0
	gen := GeneratedFile{Path: "docs/gen.md", Regenerate: func() error {
		writes++
		return os.WriteFile(filepath.Join(wt, "docs", "gen.md"), []byte(fmt.Sprintf("written %d\nbody\n", writes)), 0o644)
	}, Same: func(head, written string) bool {
		_, h, _ := strings.Cut(head, "\n")
		_, w, _ := strings.Cut(written, "\n")
		return h == w
	}}

	res, err := Sync(syncOptions(repo, story, gen))
	if err != nil {
		t.Fatal(err)
	}
	if !res.Synced || strings.Join(res.Regenerated, ",") != "docs/gen.md" || len(res.RegeneratedAtHead) != 0 || writes != 2 {
		t.Fatalf("result: %+v, written %d times", res, writes)
	}
	r := execx.System{}
	if got, _ := r.Run(wt, "git", "log", "--format=%s", "main..HEAD"); got != "feat: [S-0001] one" {
		t.Errorf("the branch's commits:\n%s", got)
	}
	if got, _ := os.ReadFile(filepath.Join(wt, "docs", "gen.md")); string(got) != "written 1\nbody\n" {
		t.Errorf("docs/gen.md is not put back as the head has it: %q", got)
	}
	if st, _ := Uncommitted(r, wt); len(st) != 0 {
		t.Errorf("the worktree is not clean: %v", st)
	}
}

// ADR-0286 §6: a generated file written again at the head and not committed,
// because another's write failed, is given back with an error naming what to
// add and the subject to commit it with; a write that fails with nothing to
// commit gives back none.
func TestRegenerateAtHeadNamesWhatItWroteAndDidNotCommit(t *testing.T) {
	r, dir := execx.Runner(execx.System{}), gitRepo(t)
	commitFiles(t, dir, "docs: gen", "docs/gen.md", "docs/other.md")
	changed := GeneratedFile{Path: "docs/gen.md", Regenerate: func() error {
		return os.WriteFile(filepath.Join(dir, "docs", "gen.md"), []byte("new\n"), 0o644)
	}}
	broken := GeneratedFile{Path: "docs/other.md", Regenerate: func() error { return errors.New("unreadable") }}
	// a generated file the head does not have is not written there, so a
	// project without one does not gain it
	absent := GeneratedFile{Path: "docs/absent.md", Regenerate: func() error {
		return os.WriteFile(filepath.Join(dir, "docs", "absent.md"), []byte("new\n"), 0o644)
	}}

	written, err := RegenerateAtHead(r, dir, Files{Generated: []GeneratedFile{absent, changed, broken}}, "S-0001")
	if _, serr := os.Stat(filepath.Join(dir, "docs", "absent.md")); serr == nil {
		t.Errorf("docs/absent.md, which the head does not have, was written")
	}
	want := `git add -- docs/gen.md and commit it as "docs: [S-0001] write the generated files again at the branch's head"`
	if !reflect.DeepEqual(written, []string{"docs/gen.md"}) || err == nil || !strings.Contains(err.Error(), want) || !strings.Contains(err.Error(), "unreadable") {
		t.Fatalf("written %v, error %v; want docs/gen.md and an error naming %s", written, err, want)
	}
	git(t, dir, "checkout", "HEAD", "--", "docs/gen.md")

	written, err = RegenerateAtHead(r, dir, Files{Generated: []GeneratedFile{broken}}, "S-0001")
	if len(written) != 0 || err == nil || !strings.Contains(err.Error(), "write docs/other.md again at the branch's head") {
		t.Errorf("written %v, error %v; want none and the write's error", written, err)
	}
	if got, _ := r.Run(dir, "git", "log", "-1", "--format=%s"); got != "docs: gen" {
		t.Errorf("a commit was made: %q", got)
	}
}

// S-0337: a stop on a generated file and another path is left for the agent,
// and its line of the conflict log leaves the generated file out.
func TestSyncLogsAStopWithoutItsGeneratedFiles(t *testing.T) {
	repo := syncProject(t)
	story, wt := openStory(t, repo, "S-0001", "docs")
	commitFiles(t, wt, "feat: [S-0001] both", "docs/gen.md", "docs/guide.md")
	commitFiles(t, repo.MainRoot, "docs: main's both", "docs/gen.md", "docs/guide.md")
	gen := GeneratedFile{Path: "docs/gen.md", Regenerate: func() error { return nil }}

	res, err := Sync(syncOptions(repo, story, gen))
	if err != nil {
		t.Fatal(err)
	}
	if res.Stopped != StopConflicts || strings.Join(res.Conflicts, ",") != "docs/gen.md,docs/guide.md" {
		t.Fatalf("result: %+v", res)
	}
	want := []Conflict{{At: syncClock, Story: "S-0001", Where: WhereSync, Paths: []string{"docs/guide.md"}}}
	if got := conflictLog(t, repo.CacheDir()); !reflect.DeepEqual(got, want) {
		t.Errorf("conflict log: %+v, want %+v", got, want)
	}
}

// mergedFiles merges docs/m.md, at a stop, into its three versions in turn,
// read from the index of the worktree wt.
func mergedFiles(t *testing.T, wt string) MergedFiles {
	t.Helper()
	return MergedFiles{
		Match: func(p string) bool { return p == "docs/m.md" },
		Merge: func(p string) error {
			base, ours, theirs, err := Stages(execx.System{}, wt, p)
			if err != nil {
				return err
			}
			return os.WriteFile(filepath.Join(wt, filepath.FromSlash(p)), []byte(base+ours+theirs), 0o644)
		},
	}
}

// ADR-0126: a stop on a file flai merges and a generated file is continued:
// the file is merged from the stop's three versions, and then every generated
// file is written again, the one that did not conflict too, from the merge.
func TestSyncMergesTheFilesItMergesAndRegeneratesFromThem(t *testing.T) {
	repo := syncProject(t)
	commitFiles(t, repo.MainRoot, "docs: base", "docs/m.md")
	story, wt := openStory(t, repo, "S-0001", "docs")
	commitFiles(t, wt, "feat: [S-0001] ours", "docs/m.md")
	commitFiles(t, repo.MainRoot, "docs: main's", "docs/m.md")
	gen := GeneratedFile{Path: "docs/gen.md", Regenerate: func() error {
		m, err := os.ReadFile(filepath.Join(wt, "docs", "m.md"))
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(wt, "docs", "gen.md"), []byte("from "+string(m)), 0o644)
	}, From: func(p string) bool { return p == "docs/m.md" }}
	o := syncOptions(repo, story, gen)
	o.Files.Merged = mergedFiles(t, wt)

	res, err := Sync(o)
	if err != nil {
		t.Fatal(err)
	}
	if !res.Synced || strings.Join(res.Merged, ",") != "docs/m.md" || strings.Join(res.Regenerated, ",") != "docs/gen.md" {
		t.Fatalf("result: %+v", res)
	}
	merged := "docs: base\ndocs: main's\nfeat: [S-0001] ours\n"
	if got, _ := (execx.System{}).Run(wt, "git", "show", "HEAD:docs/m.md"); got+"\n" != merged {
		t.Errorf("docs/m.md: %q", got)
	}
	if got, _ := (execx.System{}).Run(wt, "git", "show", "HEAD:docs/gen.md"); got+"\n" != "from "+merged {
		t.Errorf("docs/gen.md is not written from the merge: %q", got)
	}
	if st, _ := Uncommitted(execx.System{}, wt); len(st) != 0 {
		t.Errorf("the worktree is not clean: %v", st)
	}
	data, _ := json.Marshal(res)
	if !strings.Contains(string(data), `"merged":["docs/m.md"]`) || !strings.Contains(string(data), `"folded":[]`) {
		t.Errorf("json: %s", data)
	}
}

// S-0306: a generated file is written again only from the merged files it
// is written from, so a merge of another file leaves it as the branch has it.
func TestSyncRegeneratesNoFileTheMergedFilesDoNotFeed(t *testing.T) {
	repo := syncProject(t)
	commitFiles(t, repo.MainRoot, "docs: base", "docs/m.md")
	story, wt := openStory(t, repo, "S-0001", "docs")
	commitFiles(t, wt, "feat: [S-0001] ours", "docs/m.md")
	commitFiles(t, repo.MainRoot, "docs: main's", "docs/m.md")
	gen := GeneratedFile{Path: "docs/gen.md", Regenerate: func() error {
		return os.WriteFile(filepath.Join(wt, "docs", "gen.md"), []byte("regenerated\n"), 0o644)
	}, From: func(p string) bool { return p == "docs/other.md" }}
	o := syncOptions(repo, story, gen)
	o.Files.Merged = mergedFiles(t, wt)

	res, err := Sync(o)
	if err != nil {
		t.Fatal(err)
	}
	if !res.Synced || strings.Join(res.Merged, ",") != "docs/m.md" || len(res.Regenerated) != 0 {
		t.Fatalf("result: %+v", res)
	}
	if _, err := os.Stat(filepath.Join(wt, "docs", "gen.md")); !os.IsNotExist(err) {
		t.Errorf("docs/gen.md was written: %v", err)
	}
}

// A merge that fails leaves the stop to the agent, as a stop on any other
// path is.
func TestSyncLeavesAStopWhoseMergeFailsToTheAgent(t *testing.T) {
	repo := syncProject(t)
	commitFiles(t, repo.MainRoot, "docs: base", "docs/m.md")
	story, wt := openStory(t, repo, "S-0001", "docs")
	commitFiles(t, wt, "feat: [S-0001] ours", "docs/m.md")
	commitFiles(t, repo.MainRoot, "docs: main's", "docs/m.md")
	o := syncOptions(repo, story)
	o.Files.Merged = MergedFiles{Match: func(p string) bool { return p == "docs/m.md" }, Merge: func(string) error { return errors.New("not merged") }}

	res, err := Sync(o)
	if err != nil {
		t.Fatal(err)
	}
	if res.Synced || res.Stopped != StopConflicts || strings.Join(res.Conflicts, ",") != "docs/m.md" || len(res.Merged) != 0 {
		t.Fatalf("result: %+v", res)
	}
	if !RebaseInProgress(execx.System{}, wt) {
		t.Error("the rebase is not left waiting")
	}
}

// I-0407: a merge or a writing that panics at a stop leaves the stop to the
// agent with its paths, as one that fails does, and the sync answers it
// instead of crashing.
func TestSyncLeavesAStopWhoseResolverPanicsToTheAgent(t *testing.T) {
	for _, tc := range []struct {
		name  string
		files func(wt string) Files
	}{
		{"a merge", func(string) Files {
			return Files{Merged: MergedFiles{Match: func(p string) bool { return p == "docs/m.md" }, Merge: func(string) error { panic("index out of range") }}}
		}},
		{"a generated file's writing", func(wt string) Files {
			gen := GeneratedFile{Path: "docs/gen.md", Regenerate: func() error { panic("index out of range") }, From: func(p string) bool { return p == "docs/m.md" }}
			return Files{Generated: []GeneratedFile{gen}, Merged: mergedFiles(t, wt)}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := syncProject(t)
			commitFiles(t, repo.MainRoot, "docs: base", "docs/m.md")
			story, wt := openStory(t, repo, "S-0001", "docs")
			commitFiles(t, wt, "feat: [S-0001] ours", "docs/m.md")
			commitFiles(t, repo.MainRoot, "docs: main's", "docs/m.md")
			o := syncOptions(repo, story)
			o.Files = tc.files(wt)

			res, err := Sync(o)
			if err != nil {
				t.Fatal(err)
			}
			if res.Synced || res.Stopped != StopConflicts || strings.Join(res.Conflicts, ",") != "docs/m.md" {
				t.Fatalf("result: %+v", res)
			}
			if !RebaseInProgress(execx.System{}, wt) {
				t.Error("the rebase is not left waiting")
			}
		})
	}
}

// I-0407: a resolver's panic is an error naming what panicked and the path,
// and a resolver's own error passes through as it is.
func TestUnpanickedTurnsAPanicIntoAnErrorNamingThePath(t *testing.T) {
	err := unpanicked("merge", "docs/m.md", func() error { panic("index out of range") })
	if err == nil || !strings.Contains(err.Error(), "merge docs/m.md panicked") || !strings.Contains(err.Error(), "index out of range") {
		t.Errorf("panic: %v", err)
	}
	failed := errors.New("not merged")
	if err := unpanicked("merge", "docs/m.md", func() error { return failed }); !errors.Is(err, failed) {
		t.Errorf("error: %v", err)
	}
	if err := unpanicked("merge", "docs/m.md", func() error { return nil }); err != nil {
		t.Errorf("no error: %v", err)
	}
}

// ADR-0175: the stops a sync resolves are continued in any worktree, as the
// merge queue's batch worktree continues a story's rebase stopped there: a
// stop on files it merges and generated files alone is merged, written
// again, and continued; a stop on any other path is left waiting with its
// conflicts.
func TestContinueOverResolvedContinuesARebaseInAnyWorktree(t *testing.T) {
	r, dir := execx.Runner(execx.System{}), gitRepo(t)
	commitFiles(t, dir, "docs: base", "docs/m.md")
	git(t, dir, "branch", "topic")
	commitFiles(t, dir, "docs: main's", "docs/m.md", "a.md")
	wt := filepath.Join(t.TempDir(), "elsewhere")
	git(t, dir, "worktree", "add", "-q", "--detach", wt, "topic")
	commitFiles(t, wt, "feat: ours", "docs/m.md")
	commitFiles(t, wt, "feat: ours again", "a.md")
	gen := GeneratedFile{Path: "docs/gen.md", Regenerate: func() error {
		return os.WriteFile(filepath.Join(wt, "docs", "gen.md"), []byte("regenerated\n"), 0o644)
	}, From: func(p string) bool { return p == "docs/m.md" }}
	files := Files{Generated: []GeneratedFile{gen}, Merged: mergedFiles(t, wt)}
	if _, err := r.Run(wt, "git", "rebase", "main"); err == nil {
		t.Fatal("the rebase did not stop")
	}

	s, err := ContinueOverResolved(r, wt, files, nil, "S-0001")
	if err != nil {
		t.Fatal(err)
	}
	want := Settled{Merged: []string{"docs/m.md"}, Regenerated: []string{"docs/gen.md"}, Waits: true, Conflicts: []string{"a.md"}}
	if !reflect.DeepEqual(s, want) {
		t.Fatalf("settled %+v, want %+v", s, want)
	}
	if !RebaseInProgress(r, wt) {
		t.Fatal("the stop on a.md is not left waiting")
	}
	if got, _ := r.Run(wt, "git", "show", "HEAD:docs/m.md"); got+"\n" != "docs: base\ndocs: main's\nfeat: ours\n" {
		t.Errorf("docs/m.md is not merged on the commit continued: %q", got)
	}
	if got, _ := r.Run(wt, "git", "show", "HEAD:docs/gen.md"); got != "regenerated" {
		t.Errorf("docs/gen.md is not written again on the commit continued: %q", got)
	}
}

// ADR-0175: a stop on a shared markdown file is flai's to resolve, merged by
// Shared, Merged taking a path both match; a stop with any other path is
// not; and the trial merge and the conflict log still report the shared
// file, unlike the files Merged merges.
func TestSharedFilesAreResolvedAtAStopButStillReportedAsConflicts(t *testing.T) {
	var calls []string
	files := Files{
		Merged: MergedFiles{Match: func(p string) bool { return p == "docs/m.md" }, Merge: func(p string) error {
			calls = append(calls, "merged "+p)
			return nil
		}},
		Shared: MergedFiles{Match: func(p string) bool { return strings.HasSuffix(p, ".md") }, Merge: func(p string) error {
			calls = append(calls, "shared "+p)
			return nil
		}},
	}
	merge, _, ok := resolvable([]string{"docs/s.md", "docs/m.md"}, files)
	if !ok || !reflect.DeepEqual(merge, []string{"docs/s.md", "docs/m.md"}) {
		t.Fatalf("resolvable: %v %v, want both merged", merge, ok)
	}
	for _, p := range merge {
		if err := files.merge(p); err != nil {
			t.Fatal(err)
		}
	}
	if want := []string{"shared docs/s.md", "merged docs/m.md"}; !reflect.DeepEqual(calls, want) {
		t.Errorf("merged with %v, want %v", calls, want)
	}
	if _, _, ok := resolvable([]string{"docs/s.md", "x.txt"}, files); ok {
		t.Error("a stop on x.txt beside a shared file is resolvable")
	}
	want := []string{"docs/s.md", "x.txt"}
	if got := withoutResolved([]string{"docs/m.md", "docs/s.md", "x.txt"}, files); !reflect.DeepEqual(got, want) {
		t.Errorf("the trial merge reports %v, want %v", got, want)
	}
	if got := files.Unresolved([]string{"docs/m.md", "docs/s.md", "x.txt"}); !reflect.DeepEqual(got, want) {
		t.Errorf("unresolved %v, want %v", got, want)
	}
}

// sharedGuide merges docs/guide.md, at a stop, by sections with
// MergeMarkdown from its three versions in the index of the worktree wt.
func sharedGuide(wt string) MergedFiles {
	return stagedMerge(wt, func(p string) bool { return p == "docs/guide.md" }, MergeMarkdown)
}

// stagedMerge merges each path match takes, at a stop, with merge from its
// three versions in the index of the worktree wt.
func stagedMerge(wt string, match func(string) bool, merge func(base, ours, theirs string) (string, error)) MergedFiles {
	return MergedFiles{
		Match: match,
		Merge: func(p string) error {
			base, ours, theirs, err := Stages(execx.System{}, wt, p)
			if err != nil {
				return err
			}
			merged, err := merge(base, ours, theirs)
			if err != nil {
				return err
			}
			return os.WriteFile(filepath.Join(wt, filepath.FromSlash(p)), []byte(merged), 0o644)
		},
	}
}

// ADR-0175: a sync whose rebase stops on a shared markdown file both sides
// added a section to merges it by sections and continues; one whose sides
// change the same line of a section stops for the agent, and the stop is a
// line of the conflict log with the file.
func TestSyncMergesASharedMarkdownFileBySectionsAndStopsOnOneItCannotSettle(t *testing.T) {
	repo := syncProject(t)
	guide := md("# Guide", "", "## Use", "", "line one")
	write(t, repo.MainRoot, "docs/guide.md", guide)
	git(t, repo.MainRoot, "commit", "-q", "-am", "docs: guide")
	story, wt := openStory(t, repo, "S-0001", "docs")
	write(t, wt, "docs/guide.md", guide+md("", "## Branch", "", "branch text"))
	git(t, wt, "commit", "-q", "-am", "feat: [S-0001] branch's section")
	write(t, repo.MainRoot, "docs/guide.md", guide+md("", "## Main", "", "main text"))
	git(t, repo.MainRoot, "commit", "-q", "-am", "docs: main's section")
	o := syncOptions(repo, story)
	o.Files.Shared = sharedGuide(wt)

	res, err := Sync(o)
	if err != nil {
		t.Fatal(err)
	}
	if !res.Synced || strings.Join(res.Merged, ",") != "docs/guide.md" {
		t.Fatalf("result: %+v", res)
	}
	want := md("# Guide", "", "## Use", "", "line one", "", "## Main", "", "main text", "", "## Branch", "", "branch text")
	if got, _ := (execx.System{}).Run(wt, "git", "show", "HEAD:docs/guide.md"); got+"\n" != want {
		t.Errorf("docs/guide.md:\n%s\nwant:\n%s", got, want)
	}

	merged, _ := os.ReadFile(filepath.Join(wt, "docs", "guide.md"))
	write(t, wt, "docs/guide.md", strings.Replace(string(merged), "line one", "line one by the branch", 1))
	git(t, wt, "commit", "-q", "-am", "feat: [S-0001] branch's line")
	write(t, repo.MainRoot, "docs/guide.md", strings.Replace(guide+md("", "## Main", "", "main text"), "line one", "line one by main", 1))
	git(t, repo.MainRoot, "commit", "-q", "-am", "docs: main's line")

	res, err = Sync(o)
	if err != nil {
		t.Fatal(err)
	}
	if res.Synced || res.Stopped != StopConflicts || strings.Join(res.Conflicts, ",") != "docs/guide.md" || len(res.Merged) != 0 {
		t.Fatalf("result: %+v", res)
	}
	if !RebaseInProgress(execx.System{}, wt) {
		t.Error("the rebase is not left waiting")
	}
	stop := []Conflict{{At: syncClock, Story: "S-0001", Where: WhereSync, Paths: []string{"docs/guide.md"}}}
	if got := conflictLog(t, repo.CacheDir()); !reflect.DeepEqual(got, stop) {
		t.Errorf("conflict log: %+v, want %+v", got, stop)
	}
}

// ADR-0175: the trial merge still reports a conflict on a shared markdown
// file between two stories, since its section merge can fail.
func TestSyncTrialMergeStillReportsASharedMarkdownFile(t *testing.T) {
	repo, story, one, _ := conflictingPair(t)
	o := syncOptions(repo, story)
	o.Files.Shared = sharedGuide(one)

	res, err := Sync(o)
	if err != nil {
		t.Fatal(err)
	}
	if res.TrialMergeSkipped != "" {
		t.Skip(res.TrialMergeSkipped)
	}
	if len(res.Branches) != 1 || res.Branches[0].Clean || strings.Join(res.Branches[0].Conflicts, ",") != "docs/guide.md" {
		t.Errorf("branches: %+v, want docs/guide.md reported", res.Branches)
	}
}

// goTests is the Go test file the I-0409 tests stop on.
const goTests = "pkg/select_test.go"

// selectTest is a Go test file with TestOne, which logs one and then two,
// and then a test of each name in added. TestOne's last lines are the same
// whatever one is, so that a change to one is a hunk of its own and the
// tests appended after TestOne stop the rebase.
func selectTest(one string, added ...string) string {
	text := "package pkg\n\nimport \"testing\"\n\nfunc TestOne(t *testing.T) {\n\tt.Log(\"" + one + "\")\n\tt.Log(\"two\")\n}\n"
	for _, name := range added {
		text += "\nfunc " + name + "(t *testing.T) {\n\tt.Log(\"" + name + "\")\n}\n"
	}
	return text
}

// goStop is the worktree of story S-0001 in a project whose main branch and
// the story each appended a test after TestOne in goTests, the story's
// TestOne logging branchOne, and the options to sync it with every Go file
// merged by its top-level declarations (I-0409).
func goStop(t *testing.T, branchOne string) (string, SyncOptions) {
	t.Helper()
	repo := syncProject(t)
	if err := os.MkdirAll(filepath.Join(repo.MainRoot, "pkg"), 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, repo.MainRoot, goTests, selectTest("one"))
	git(t, repo.MainRoot, "add", "-A")
	git(t, repo.MainRoot, "commit", "-q", "-m", "test: one")
	story, wt := openStory(t, repo, "S-0001", "pkg")
	write(t, wt, goTests, selectTest(branchOne, "TestByTheBranch"))
	git(t, wt, "commit", "-q", "-am", "test: [S-0001] the branch's test")
	write(t, repo.MainRoot, goTests, selectTest("one", "TestByMain"))
	git(t, repo.MainRoot, "commit", "-q", "-am", "test: main's test")
	o := syncOptions(repo, story)
	o.Files.Shared = stagedMerge(wt, func(p string) bool { return strings.HasSuffix(p, ".go") }, MergeGo)
	return wt, o
}

// ADR-0326, I-0409: a sync whose rebase stops on a Go test file main and the
// branch each appended a test to, after the same test, merges it by
// top-level declarations and continues, main's test first.
func TestSyncMergesAGoFileBothSidesAppendedATestToByDeclarations(t *testing.T) {
	wt, o := goStop(t, "one")

	res, err := Sync(o)
	if err != nil {
		t.Fatal(err)
	}
	if !res.Synced || strings.Join(res.Merged, ",") != goTests {
		t.Fatalf("result: %+v, want synced with %s merged at the stop", res, goTests)
	}
	want := selectTest("one", "TestByMain", "TestByTheBranch")
	if got, _ := (execx.System{}).Run(wt, "git", "show", "HEAD:"+goTests); got+"\n" != want {
		t.Errorf("%s:\n%s\nwant:\n%s", goTests, got, want)
	}
	if RebaseInProgress(execx.System{}, wt) {
		t.Error("the rebase is left waiting")
	}
}

// ADR-0326 §3: a sync whose rebase stops on a Go test file the branch both
// appended a test to and changed a test of main's in leaves the stop for the
// agent, as for a shared markdown file its section merge does not settle.
func TestSyncLeavesAGoFileWhoseSideChangesADeclarationToTheAgent(t *testing.T) {
	wt, o := goStop(t, "one by the branch")

	res, err := Sync(o)
	if err != nil {
		t.Fatal(err)
	}
	if res.Synced || res.Stopped != StopConflicts || strings.Join(res.Conflicts, ",") != goTests || len(res.Merged) != 0 {
		t.Fatalf("result: %+v, want a stop on %s with nothing merged", res, goTests)
	}
	if !RebaseInProgress(execx.System{}, wt) {
		t.Error("the rebase is not left waiting")
	}
}

// ADR-0126: after a clean rebase the fold runs with the base branch's commit
// the rebase took (I-0338); what it
// folds is committed on the branch with the generated files written again,
// a deleted file included.
func TestSyncCommitsTheFoldAfterACleanRebase(t *testing.T) {
	repo := syncProject(t)
	story, wt := openStory(t, repo, "S-0001", "docs")
	commitFiles(t, wt, "feat: [S-0001] dup", "docs/dup.md")
	commitFiles(t, repo.MainRoot, "docs: main's keep", "docs/keep.md")
	r := execx.System{}
	mainHead, err := r.Run(repo.MainRoot, "git", "rev-parse", "main")
	if err != nil {
		t.Fatal(mainHead, err)
	}
	gen := GeneratedFile{Path: "docs/gen.md", Regenerate: func() error {
		return os.WriteFile(filepath.Join(wt, "docs", "gen.md"), []byte("after the fold\n"), 0o644)
	}}
	o := syncOptions(repo, story, gen)
	var gotBase string
	o.Files.Fold = func(base string) ([]Folded, []string, error) {
		gotBase = base
		if err := os.Remove(filepath.Join(wt, "docs", "dup.md")); err != nil {
			return nil, nil, err
		}
		if err := os.WriteFile(filepath.Join(wt, "docs", "keep.md"), []byte("kept both\n"), 0o644); err != nil {
			return nil, nil, err
		}
		return []Folded{{From: "I-0002", Into: "I-0001"}, {From: "I-0003", Into: "I-0001"}}, []string{"docs/keep.md", "docs/dup.md"}, nil
	}

	res, err := Sync(o)
	if err != nil {
		t.Fatal(err)
	}
	if !res.Synced || res.Base != "main" || gotBase != mainHead || len(res.Folded) != 2 || res.Folded[0] != (Folded{From: "I-0002", Into: "I-0001"}) {
		t.Fatalf("result: %+v, base %q, want main's head %s", res, gotBase, mainHead)
	}
	if got, _ := r.Run(wt, "git", "log", "-1", "--format=%s"); got != "docs: [S-0001] fold I-0002 into I-0001, I-0003 into I-0001" {
		t.Errorf("the fold's commit: %q", got)
	}
	if got, _ := r.Run(wt, "git", "show", "--name-status", "--format=", "HEAD"); got != "D\tdocs/dup.md\nA\tdocs/gen.md\nM\tdocs/keep.md" {
		t.Errorf("the fold's commit changed:\n%s", got)
	}
	if st, _ := Uncommitted(r, wt); len(st) != 0 {
		t.Errorf("the worktree is not clean: %v", st)
	}
	data, _ := json.Marshal(res)
	if !strings.Contains(string(data), `"folded":[{"from":"I-0002","into":"I-0001"},{"from":"I-0003","into":"I-0001"}]`) {
		t.Errorf("json: %s", data)
	}
}

// A fold that fails is logged and the sync stands, with nothing committed;
// one that folds nothing commits nothing.
func TestSyncStandsWhenTheFoldFailsOrFoldsNothing(t *testing.T) {
	repo := syncProject(t)
	story, wt := openStory(t, repo, "S-0001", "docs")
	commitFiles(t, wt, "feat: [S-0001] guide", "docs/guide.md")
	r := execx.System{}
	head, _ := r.Run(wt, "git", "rev-parse", "HEAD")
	for _, fold := range []FoldFunc{
		func(string) ([]Folded, []string, error) { return nil, nil, errors.New("unreadable") },
		func(string) ([]Folded, []string, error) { return []Folded{}, []string{}, nil },
	} {
		o := syncOptions(repo, story)
		o.Files.Fold = fold
		res, err := Sync(o)
		if err != nil || !res.Synced || len(res.Folded) != 0 {
			t.Fatalf("result: %+v %v", res, err)
		}
		if now, _ := r.Run(wt, "git", "rev-parse", "HEAD"); now != head {
			t.Errorf("a commit was made: %s, was %s", now, head)
		}
	}
}

// conflictingPair is a project with S-0001 and S-0002 in progress, whose
// branches change docs/guide.md each its own way. It returns S-0001 and the
// two worktrees.
func conflictingPair(t *testing.T) (repo *workitem.Repo, story *workitem.Item, one, two string) {
	t.Helper()
	repo = syncProject(t)
	story, one = openStory(t, repo, "S-0001", "docs")
	_, two = openStory(t, repo, "S-0002", "docs")
	commitFiles(t, one, "feat: [S-0001] guide", "docs/guide.md")
	commitFiles(t, two, "feat: [S-0002] guide", "docs/guide.md")
	return repo, story, one, two
}

// syncAt syncs story minutes after syncClock, so that each sync's entries
// carry a time of their own, and returns its one trial-merged branch.
func syncAt(t *testing.T, repo *workitem.Repo, story *workitem.Item, minutes int) BranchCheck {
	t.Helper()
	o := syncOptions(repo, story)
	o.Now = syncClock.Add(time.Duration(minutes) * time.Minute)
	res, err := Sync(o)
	if err != nil {
		t.Fatal(err)
	}
	if res.TrialMergeSkipped != "" {
		t.Skip(res.TrialMergeSkipped)
	}
	if len(res.Branches) != 1 {
		t.Fatalf("branches: %+v", res.Branches)
	}
	return res.Branches[0]
}

// conversation reads the conversation id.
func conversation(t *testing.T, repo *workitem.Repo, id string) *messages.Conversation {
	t.Helper()
	c, err := messages.Get(repo, id)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// noThreads fails the test when the project has any thread.
func noThreads(t *testing.T, repo *workitem.Repo) {
	t.Helper()
	if all, err := threads.List(repo); err != nil || len(all) != 0 {
		t.Errorf("threads: %v %+v", err, all)
	}
}

// ADR-0121: another open story's branch that changes the same path
// conflicts in the trial merge, which writes nothing to either worktree and
// tells the other story in the pair's conversation, about the path, which
// then awaits it. A sync that finds the same paths adds nothing, new paths
// add a message, and the sync that finds the two merging cleanly closes it.
func TestSyncTrialMergeConflictIsAMessageBetweenThePair(t *testing.T) {
	repo, story, one, two := conflictingPair(t)

	b := syncAt(t, repo, story, 1)
	if b.Story != "S-0002" || b.Branch != "story/S-0002" || b.Status != workitem.InProgress || b.Clean || strings.Join(b.Conflicts, ",") != "docs/guide.md" || b.Conversation != "MS-0001" || b.Thread != "" {
		t.Errorf("pair: %+v", b)
	}
	for _, wt := range []string{one, two} {
		if dirty, _ := Uncommitted(execx.System{}, wt); len(dirty) != 0 {
			t.Errorf("%s is not clean: %v", wt, dirty)
		}
	}
	noThreads(t, repo)
	c := conversation(t, repo, "MS-0001")
	e := c.Entries()
	if c.From != "S-0001" || c.To != "S-0002" || strings.Join(c.About, ",") != "docs/guide.md" || c.Status != messages.StatusOpen || c.Awaiting() != "S-0002" {
		t.Errorf("conversation: %+v", c)
	}
	if len(e) != 1 || e[0].Author != ConflictAuthor || e[0].Story != "S-0001" || e[0].Text != ConflictText("S-0002", "S-0001", []string{"docs/guide.md"}) {
		t.Fatalf("entries: %+v", e)
	}
	for _, want := range []string{"story/S-0001 and story/S-0002 conflict when merged.", "- `docs/guide.md`", "`flai message escalate`", "`message_escalate`"} {
		if !strings.Contains(e[0].Text, want) {
			t.Errorf("message lacks %q:\n%s", want, e[0].Text)
		}
	}

	// the same paths add nothing
	if b := syncAt(t, repo, story, 2); b.Conversation != "MS-0001" || len(conversation(t, repo, "MS-0001").Entries()) != 1 {
		t.Errorf("same paths: %+v %+v", b, conversation(t, repo, "MS-0001").Entries())
	}

	// other paths add a message to the same conversation
	commitFiles(t, one, "feat: [S-0001] more", "docs/more.md")
	commitFiles(t, two, "feat: [S-0002] more", "docs/more.md")
	if b := syncAt(t, repo, story, 3); b.Conversation != "MS-0001" || strings.Join(b.Conflicts, ",") != "docs/guide.md,docs/more.md" {
		t.Errorf("new paths: %+v", b)
	}
	c = conversation(t, repo, "MS-0001")
	if e := c.Entries(); len(e) != 2 || !strings.Contains(e[1].Text, "- `docs/guide.md`\n- `docs/more.md`") || strings.Join(c.About, ",") != "docs/guide.md,docs/more.md" {
		t.Fatalf("new paths: %+v %+v", c, e)
	}

	// S-0002 takes S-0001's lines, so the two merge cleanly
	write(t, two, "docs/guide.md", "feat: [S-0001] guide\n")
	write(t, two, "docs/more.md", "feat: [S-0001] more\n")
	git(t, two, "commit", "-q", "-am", "feat: [S-0002] take S-0001's lines")
	if b := syncAt(t, repo, story, 4); !b.Clean || b.Conversation != "" || b.Thread != "" {
		t.Errorf("clean: %+v", b)
	}
	c = conversation(t, repo, "MS-0001")
	if closed, why := c.Closed(repo); !closed || why != "story/S-0001 and story/S-0002 merge cleanly at the sync of S-0001" {
		t.Errorf("not closed on a clean merge: %v %q", closed, why)
	}
	noThreads(t, repo)
}

// S-0337: each conflict message the trial merge sends or changes is a line of
// the conflict log; a sync that finds the same conflict sends nothing and
// logs nothing, and a clean merge logs nothing.
func TestSyncLogsEachTrialMergeConflictItTells(t *testing.T) {
	repo, story, one, two := conflictingPair(t)
	at := func(minutes int) time.Time { return syncClock.Add(time.Duration(minutes) * time.Minute) }
	want := []Conflict{{At: at(1), Story: "S-0001", Other: "S-0002", Where: WhereTrial, Paths: []string{"docs/guide.md"}}}

	syncAt(t, repo, story, 1)
	if got := conflictLog(t, repo.CacheDir()); !reflect.DeepEqual(got, want) {
		t.Fatalf("first sync: %+v, want %+v", got, want)
	}
	syncAt(t, repo, story, 2)
	if got := conflictLog(t, repo.CacheDir()); !reflect.DeepEqual(got, want) {
		t.Fatalf("the same conflict again: %+v, want %+v", got, want)
	}
	commitFiles(t, one, "feat: [S-0001] more", "docs/more.md")
	commitFiles(t, two, "feat: [S-0002] more", "docs/more.md")
	syncAt(t, repo, story, 3)
	want = append(want, Conflict{At: at(3), Story: "S-0001", Other: "S-0002", Where: WhereTrial, Paths: []string{"docs/guide.md", "docs/more.md"}})
	if got := conflictLog(t, repo.CacheDir()); !reflect.DeepEqual(got, want) {
		t.Fatalf("new paths: %+v, want %+v", got, want)
	}
	write(t, two, "docs/guide.md", "feat: [S-0001] guide\n")
	write(t, two, "docs/more.md", "feat: [S-0001] more\n")
	git(t, two, "commit", "-q", "-am", "feat: [S-0002] take S-0001's lines")
	if b := syncAt(t, repo, story, 4); !b.Clean {
		t.Fatalf("not clean: %+v", b)
	}
	if got := conflictLog(t, repo.CacheDir()); !reflect.DeepEqual(got, want) {
		t.Errorf("clean merge: %+v, want %+v", got, want)
	}
}

// A clean merge leaves open a conversation of the pair that tells of no
// conflict: one the agents started, or one whose newest message by flai is
// another notice.
func TestSyncCleanMergeLeavesAConversationWithoutAConflictOpen(t *testing.T) {
	repo := syncProject(t)
	story, _ := openStory(t, repo, "S-0001", "docs")
	openStory(t, repo, "S-0002", "design")
	agents, err := messages.Send(repo, messages.SendOptions{From: "S-0002", To: "S-0001", Author: "agent-S-0002", Text: "Which of us changes the guide?", Now: syncClock})
	if err != nil {
		t.Fatal(err)
	}
	if b := syncAt(t, repo, story, 1); !b.Clean || b.Conversation != "" {
		t.Errorf("pair: %+v", b)
	}
	if c := conversation(t, repo, agents.ID); c.Status != messages.StatusOpen || len(c.Entries()) != 1 {
		t.Errorf("the agents' conversation was touched: %+v %+v", c, c.Entries())
	}

	// a conflict message followed by another of flai's notices
	text := ConflictText("S-0001", "S-0002", []string{"docs/guide.md"})
	for i, m := range []string{text, "S-0001 renamed a path S-0002's claim covers."} {
		if _, err := messages.Notify(repo, messages.SendOptions{From: "S-0001", To: "S-0002", Author: ConflictAuthor, Text: m, Now: syncClock.Add(time.Duration(2+i) * time.Minute)}); err != nil {
			t.Fatal(err)
		}
	}
	syncAt(t, repo, story, 4)
	if c := conversation(t, repo, agents.ID); c.Status != messages.StatusOpen {
		t.Errorf("closed though flai's newest message tells of no conflict: %+v", c.Entries())
	}
}

// A pair's conversation that tells of a conflict is closed by the next sync
// once the other story is sent back out of in progress, though it has no
// branch to trial-merge then.
func TestSyncClosesAConflictConversationWhenTheOtherStoryIsNoLongerOpen(t *testing.T) {
	repo, story, _, _ := conflictingPair(t)
	if b := syncAt(t, repo, story, 1); b.Conversation != "MS-0001" {
		t.Fatalf("pair: %+v", b)
	}
	other, err := repo.Get("S-0002")
	if err != nil {
		t.Fatal(err)
	}
	other.Status = workitem.Ready
	if err := repo.Save(other); err != nil {
		t.Fatal(err)
	}

	o := syncOptions(repo, story)
	o.Now = syncClock.Add(2 * time.Minute)
	res, err := Sync(o)
	if err != nil || len(res.Branches) != 0 {
		t.Fatalf("sync: %v %+v", err, res)
	}
	c := conversation(t, repo, "MS-0001")
	if closed, why := c.Closed(repo); c.Status != messages.StatusClosed || !closed || why != "S-0002 is ready, no longer open, at the sync of S-0001" {
		t.Errorf("not closed: %v %q", closed, why)
	}
	noThreads(t, repo)
}

// syncOtherWorkflow is a board unlike the baseline: review is renamed
// acceptance-review, keeping review as its alias, and testing, of kind
// active, sits between in-progress and it (ADR-0301 §6).
const syncOtherWorkflow = `---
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

// runSyncWorkflow makes repo run the workflow file text in place of the
// baseline (ADR-0301).
func runSyncWorkflow(t *testing.T, repo *workitem.Repo, text string) {
	t.Helper()
	w, p := workflow.Parse("design/workflows/board.md", text)
	if p != nil {
		t.Fatalf("the test's workflow does not parse: %s", p)
	}
	repo.Workflow = &w
}

// S-0746: under a board with a state renamed and one added, the trial merge
// takes the branch of a story in testing or in acceptance-review, both open
// by their kinds, and keeps the pair's conversation, begun while the other
// story was in progress, open; the sync that finds the other story in a
// state of kind queue closes it, naming the state.
func TestSyncTrialMergesTheStoriesOpenByTheWorkflowsKinds(t *testing.T) {
	repo, story, _, _ := conflictingPair(t)
	runSyncWorkflow(t, repo, syncOtherWorkflow)
	other, err := repo.Get("S-0002")
	if err != nil {
		t.Fatal(err)
	}
	for i, state := range []string{"in-progress", "testing", "acceptance-review"} {
		other.Status = state
		if err := repo.Save(other); err != nil {
			t.Fatal(err)
		}
		if b := syncAt(t, repo, story, 1+i); b.Story != "S-0002" || b.Status != state || b.Clean || b.Conversation != "MS-0001" {
			t.Errorf("%s: %+v", state, b)
		}
		if c := conversation(t, repo, "MS-0001"); c.Status != messages.StatusOpen {
			t.Errorf("%s: the conversation was closed: %+v", state, c.Entries())
		}
	}

	other.Status = workitem.Ready
	if err := repo.Save(other); err != nil {
		t.Fatal(err)
	}
	o := syncOptions(repo, story)
	o.Now = syncClock.Add(4 * time.Minute)
	res, err := Sync(o)
	if err != nil || len(res.Branches) != 0 {
		t.Fatalf("sync: %v %+v", err, res)
	}
	c := conversation(t, repo, "MS-0001")
	if closed, why := c.Closed(repo); !closed || why != "S-0002 is ready, no longer open, at the sync of S-0001" {
		t.Errorf("not closed: %v %q", closed, why)
	}
}

// ADR-0121: a conflict thread an older flai opened gets no entry while the
// pair conflicts, which is told in a conversation instead, and is resolved
// once the two merge cleanly, naming it on the branch; no thread is opened.
func TestSyncResolvesAnOldConflictThreadAndOpensNone(t *testing.T) {
	repo, story, _, two := conflictingPair(t)
	th, err := threads.New(repo, threads.NewOptions{Title: ConflictTitle("S-0001", "S-0002"), On: "S-0001", Author: ConflictAuthor, Text: "An old conflict thread.", Now: syncClock})
	if err != nil {
		t.Fatal(err)
	}

	if b := syncAt(t, repo, story, 1); b.Conversation != "MS-0001" || b.Thread != "" {
		t.Errorf("conflict: %+v", b)
	}
	if th, err = threads.Get(repo, th.ID); err != nil || !th.Open() || len(th.Entries()) != 1 {
		t.Fatalf("the old thread changed: %v %+v", err, th.Entries())
	}

	write(t, two, "docs/guide.md", "feat: [S-0001] guide\n")
	git(t, two, "commit", "-q", "-am", "feat: [S-0002] take S-0001's guide")
	if b := syncAt(t, repo, story, 2); !b.Clean || b.Thread != th.ID || b.Conversation != "" {
		t.Errorf("clean: %+v", b)
	}
	if th, err = threads.Get(repo, th.ID); err != nil || th.Open() {
		t.Errorf("the old thread is still open: %v", err)
	}
	if all, err := threads.List(repo); err != nil || len(all) != 1 {
		t.Errorf("threads: %v %+v", err, all)
	}
	if c := conversation(t, repo, "MS-0001"); c.Status != messages.StatusClosed {
		t.Errorf("the conversation is still open: %+v", c.Entries())
	}
}

// I-0124, ADR-0155: a branch that changed a path and reverted it, synced
// after main made the same change, loses its first commit, now empty, and
// replays the revert cleanly over main's: the sync reports the path main's
// lines are removed from and records it. A later sync, whose rebase starts
// past main's change, finds nothing itself, and the record still holds the
// path until the branch no longer removes main's lines.
func TestSyncFindsAndRecordsARevertReplayedOverMainsChange(t *testing.T) {
	repo := syncProject(t)
	r := execx.System{}
	story, wt := openStory(t, repo, "S-0001", "docs")
	oldBase, _ := r.Run(wt, "git", "rev-parse", "HEAD")
	write(t, wt, "docs/guide.md", "line one\nline two\n")
	git(t, wt, "commit", "-q", "-am", "feat: [S-0001] line two")
	write(t, wt, "docs/guide.md", "line one\n")
	git(t, wt, "commit", "-q", "-am", "revert: [S-0001] line two, as main of the time")
	write(t, repo.MainRoot, "docs/guide.md", "line one\nline two\n")
	git(t, repo.MainRoot, "commit", "-q", "-am", "feat: [S-0002] line two")

	res, err := Sync(syncOptions(repo, story))
	if err != nil {
		t.Fatal(err)
	}
	if !res.Synced || res.Stopped != "" {
		t.Fatalf("the rebase is not clean: %+v", res)
	}
	if got, _ := os.ReadFile(filepath.Join(wt, "docs", "guide.md")); string(got) != "line one\n" {
		t.Fatalf("the revert was not replayed over main's change: %q", got)
	}
	want := []Undone{{Path: "docs/guide.md", Lines: []string{"line two"}, OldBase: oldBase}}
	if !reflect.DeepEqual(res.UndoesMain, want) {
		t.Fatalf("undoes main: %+v, want %+v", res.UndoesMain, want)
	}
	data, _ := json.Marshal(res)
	if !strings.Contains(string(data), `"undoes_main":[{"path":"docs/guide.md","lines":["line two"],"old_base":"`+oldBase+`"}]`) {
		t.Errorf("json: %s", data)
	}
	recorded := UndoneRecord{Story: "S-0001", Paths: []UndoneEntry{{Undone: want[0], FoundAt: syncClock}}}
	if got := readRecord(t, repo, "S-0001"); !reflect.DeepEqual(got, recorded) {
		t.Errorf("record: %+v, want %+v", got, recorded)
	}

	commitFiles(t, repo.MainRoot, "docs: main moves on", "design/note.md")
	// this rebase starts past main's change and finds nothing itself; the
	// sync gives the path through the record
	res, err = Sync(syncOptions(repo, story))
	if err != nil || !res.Synced || !reflect.DeepEqual(res.UndoesMain, want) {
		t.Fatalf("second sync: %+v %v, want undoes_main %+v", res, err, want)
	}
	if got, err := RecordedUndone(r, repo, "S-0001"); err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("recorded after the second sync: %+v %v, want %+v", got, err, want)
	}

	write(t, wt, "docs/guide.md", "line one\nline two\n")
	git(t, wt, "commit", "-q", "-am", "fix: [S-0001] restore main's line two")
	if got, err := RecordedUndone(r, repo, "S-0001"); err != nil || len(got) != 0 {
		t.Errorf("recorded after the restore: %+v %v", got, err)
	}
}

// A branch that removes nothing main added since it left main undoes
// nothing, and has no record.
func TestSyncFindsNothingUndoneOnABranchThatKeepsMainsChanges(t *testing.T) {
	repo := syncProject(t)
	story, wt := openStory(t, repo, "S-0001", "docs")
	write(t, wt, "docs/guide.md", "line one\nthe branch's line\n")
	git(t, wt, "commit", "-q", "-am", "feat: [S-0001] the branch's line")
	write(t, repo.MainRoot, "docs/main.md", "main's\n")
	write(t, repo.MainRoot, "docs/guide.md", "main's line\nline one\n")
	git(t, repo.MainRoot, "add", "-A")
	git(t, repo.MainRoot, "commit", "-q", "-m", "docs: main's lines")

	res, err := Sync(syncOptions(repo, story))
	if err != nil || !res.Synced {
		t.Fatalf("sync: %+v %v", res, err)
	}
	if res.UndoesMain == nil || len(res.UndoesMain) != 0 {
		t.Errorf("undoes main: %+v", res.UndoesMain)
	}
	if data, _ := json.Marshal(res); !strings.Contains(string(data), `"undoes_main":[]`) {
		t.Errorf("json: %s", data)
	}
	if _, err := os.Stat(UndoneRecordPath(repo.CacheDir(), "S-0001")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a record was written: %v", err)
	}
}

// I-0385, ADR-0309: a branch that replaces a loop in board/board.go, so
// removing its closing "\t}", rebased onto a main that added a function to
// the end of the same file, with an if block closing in "\t}", undoes
// nothing: the branch removes no line at the number main added it at, and
// the text compare before ADR-0309 found main's "\t}" undone. The sync reports
// none and records none, and a record the text compare wrote for the path,
// as S-0739's holds, drops out of RecordedUndone and the record.
func TestSyncFindsNothingUndoneWhenTheBranchRemovesALineOfTheTextMainAddedElsewhere(t *testing.T) {
	const (
		path  = "board/board.go"
		count = "func count(xs []int) int {\n\tn := 0\n\tfor _, x := range xs {\n\t\tn += x\n\t}\n\treturn n\n}\n"
		name  = "\n// name is the board's name.\nfunc name() string {\n\treturn \"board\"\n}\n"
		ready = "\n// ready reports whether xs holds any.\nfunc ready(xs []int) bool {\n\tif len(xs) == 0 {\n\t\treturn false\n\t}\n\treturn true\n}\n"
	)
	repo := syncProject(t)
	r := execx.System{}
	if err := os.MkdirAll(filepath.Join(repo.MainRoot, "board"), 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, repo.MainRoot, path, "package board\n\n"+count+name)
	git(t, repo.MainRoot, "add", "-A")
	git(t, repo.MainRoot, "commit", "-q", "-m", "feat: the board")
	story, wt := openStory(t, repo, "S-0001", "board")
	oldBase, _ := r.Run(wt, "git", "rev-parse", "HEAD")
	write(t, wt, path, "package board\n\nfunc count(xs []int) int {\n\treturn len(xs)\n}\n"+name)
	git(t, wt, "commit", "-q", "-am", "refactor: [S-0001] count without the loop")
	write(t, repo.MainRoot, path, "package board\n\n"+count+name+ready)
	git(t, repo.MainRoot, "commit", "-q", "-am", "feat: [S-0002] ready")

	res, err := Sync(syncOptions(repo, story))
	if err != nil {
		t.Fatal(err)
	}
	if !res.Synced || res.Stopped != "" {
		t.Fatalf("the rebase is not clean: %+v", res)
	}
	if got, _ := os.ReadFile(filepath.Join(wt, "board", "board.go")); !strings.Contains(string(got), "\treturn len(xs)\n") || !strings.HasSuffix(string(got), ready) {
		t.Fatalf("the branch does not hold both changes: %q", got)
	}
	if res.UndoesMain == nil || len(res.UndoesMain) != 0 {
		t.Errorf("undoes main: %+v", res.UndoesMain)
	}
	if _, err := os.Stat(UndoneRecordPath(repo.CacheDir(), "S-0001")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a record was written: %v", err)
	}

	// the record the text compare before ADR-0309 wrote for the path
	if err := recordUndone(repo.CacheDir(), "S-0001", []Undone{{Path: path, Lines: []string{"\t}"}, OldBase: oldBase}}, syncClock); err != nil {
		t.Fatal(err)
	}
	if got, err := RecordedUndone(r, repo, "S-0001"); err != nil || len(got) != 0 {
		t.Errorf("recorded: %+v %v, want none", got, err)
	}
	if _, err := os.Stat(UndoneRecordPath(repo.CacheDir(), "S-0001")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the record still holds the path: %v", err)
	}
}

// The table I-0360's stop was on, as one long row on one line: in
// notes/table.md, a markdown file outside the design and docs folders, so
// that no section merge settles the stop (ADR-0175, ADR-0276).
const (
	i0360Path   = "notes/table.md"
	i0360Head   = "| Issue | What | State |\n|-------|------|-------|\n"
	i0360Base   = "| I-0360 | The sync counts a line main added as undone. | open |"
	i0360Branch = "| I-0360 | The sync counts a line main added as undone. The branch adds its sentence. | open |"
	i0360Main   = "| I-0360 | The sync counts a line main added as undone. | closed |"
)

// i0360 is I-0360's case, stopped: notes/table.md's one row, which the
// branch extends with a sentence and main changes another word of, after the
// branch left main. The sync stops on it, and returns the story, its
// worktree, and the branch's base before the sync.
func i0360(t *testing.T) (*workitem.Repo, *workitem.Item, string, string) {
	t.Helper()
	repo := syncProject(t)
	r := repo.MainRoot
	if err := os.MkdirAll(filepath.Join(r, "notes"), 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, r, i0360Path, i0360Head+i0360Base+"\n")
	git(t, r, "add", "-A")
	git(t, r, "commit", "-q", "-m", "docs: the table")
	story, wt := openStory(t, repo, "S-0001", "notes")
	oldBase, _ := (execx.System{}).Run(wt, "git", "rev-parse", "HEAD")
	write(t, wt, i0360Path, i0360Head+i0360Branch+"\n")
	git(t, wt, "commit", "-q", "-am", "docs: [S-0001] the branch's sentence")
	write(t, r, i0360Path, i0360Head+i0360Main+"\n")
	git(t, r, "commit", "-q", "-am", "docs: [S-0002] main closes the row")

	res, err := Sync(syncOptions(repo, story))
	if err != nil {
		t.Fatal(err)
	}
	if res.Stopped != StopConflicts || strings.Join(res.Conflicts, ",") != i0360Path {
		t.Fatalf("the first sync: %+v", res)
	}
	return repo, story, wt, oldBase
}

// I-0360, ADR-0294: a stop on one long markdown table row, resolved as
// S-0761 resolved it, main's row with the branch's sentence added, keeps
// every word of main's row, so the sync that resumes the rebase
// reports nothing undone and records nothing. Resolved with the branch's row
// alone, which drops main's word, the path is still undone and recorded.
func TestSyncFindsNothingUndoneWhenAResolvedStopKeepsMainsMarkdownRowsWords(t *testing.T) {
	for _, c := range []struct {
		name, resolved string
		undone         bool
	}{
		{"main's row with the branch's sentence", "| I-0360 | The sync counts a line main added as undone. The branch adds its sentence. | closed |", false},
		{"the branch's row alone", i0360Branch, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			repo, story, wt, oldBase := i0360(t)
			write(t, wt, i0360Path, i0360Head+c.resolved+"\n")
			git(t, wt, "add", i0360Path)

			res, err := Sync(syncOptions(repo, story))
			if err != nil || !res.Synced || !res.Resumed || res.Stopped != "" {
				t.Fatalf("the resumed sync: %+v %v", res, err)
			}
			if RebaseInProgress(execx.System{}, wt) {
				t.Fatal("a rebase still waits")
			}
			want := []Undone{}
			if c.undone {
				want = []Undone{{Path: i0360Path, Lines: []string{i0360Main}, OldBase: oldBase}}
			}
			if !reflect.DeepEqual(res.UndoesMain, want) {
				t.Errorf("undoes main: %+v, want %+v", res.UndoesMain, want)
			}
			if _, err := os.Stat(UndoneRecordPath(repo.CacheDir(), "S-0001")); errors.Is(err, os.ErrNotExist) == c.undone {
				t.Errorf("record written is %v, want %v: %v", !c.undone, c.undone, err)
			}
			if got, err := RecordedUndone(execx.System{}, repo, "S-0001"); err != nil || !reflect.DeepEqual(got, want) {
				t.Errorf("recorded: %+v %v, want %+v", got, err, want)
			}
		})
	}
}

// i0437Manifest is the project's system-flow.yaml with one test tier, its
// paths the flow list paths on one line, as authstar's scripts tier is.
func i0437Manifest(paths string) string {
	return md("version: 1", "name: t", "key: t", "layout:", "  design: design", "  docs: docs", "  wip: wip",
		"tests:", "  - name: scripts", "    command: [sh, scripts/test.sh]", "    paths: ["+paths+"]")
}

// I-0437, ADR-0294: main and the branch each append two scripts to the
// scripts tier's paths, one flow list on one line of system-flow.yaml, so
// the sync stops on it. Resolved as S-0065 resolved it, main's paths then
// the branch's, the branch's line keeps every element of main's, so the sync
// that resumes the rebase reports nothing undone and records nothing.
// Resolved with the branch's paths alone, which drops main's, the path is
// still undone and recorded.
func TestSyncFindsNothingUndoneWhenAResolvedStopKeepsMainsFlowListElements(t *testing.T) {
	const manifestPath = "system-flow.yaml"
	for _, c := range []struct {
		name, resolved string
		undone         bool
	}{
		{"main's paths then the branch's", "a.sh, b.sh, c.sh, d.sh, e.sh", false},
		{"the branch's paths alone", "a.sh, d.sh, e.sh", true},
	} {
		t.Run(c.name, func(t *testing.T) {
			if !c.undone {
				t.Skip("I-0437: notKept keeps a line only in markdown, so main's flow list the branch extends in system-flow.yaml is undone")
			}
			repo := syncProject(t)
			r := repo.MainRoot
			write(t, r, manifestPath, i0437Manifest("a.sh"))
			git(t, r, "commit", "-q", "-am", "chore: the scripts tier")
			story, wt := openStory(t, repo, "S-0001", manifestPath)
			oldBase, _ := (execx.System{}).Run(wt, "git", "rev-parse", "HEAD")
			write(t, wt, manifestPath, i0437Manifest("a.sh, d.sh, e.sh"))
			git(t, wt, "commit", "-q", "-am", "test: [S-0001] the release scripts' test")
			write(t, r, manifestPath, i0437Manifest("a.sh, b.sh, c.sh"))
			git(t, r, "commit", "-q", "-am", "test: [S-0002] the build scripts' test")
			res, err := Sync(syncOptions(repo, story))
			if err != nil || res.Stopped != StopConflicts || strings.Join(res.Conflicts, ",") != manifestPath {
				t.Fatalf("the first sync: %+v %v", res, err)
			}

			write(t, wt, manifestPath, i0437Manifest(c.resolved))
			git(t, wt, "add", manifestPath)
			res, err = Sync(syncOptions(repo, story))
			if err != nil || !res.Synced || !res.Resumed || res.Stopped != "" {
				t.Fatalf("the resumed sync: %+v %v", res, err)
			}
			if RebaseInProgress(execx.System{}, wt) {
				t.Fatal("a rebase still waits")
			}
			want := []Undone{}
			if c.undone {
				want = []Undone{{Path: manifestPath, Lines: []string{"    paths: [a.sh, b.sh, c.sh]"}, OldBase: oldBase}}
			}
			if !reflect.DeepEqual(res.UndoesMain, want) {
				t.Errorf("undoes main: %+v, want %+v", res.UndoesMain, want)
			}
			if _, err := os.Stat(UndoneRecordPath(repo.CacheDir(), "S-0001")); errors.Is(err, os.ErrNotExist) == c.undone {
				t.Errorf("record written is %v, want %v: %v", !c.undone, c.undone, err)
			}
			if got, err := RecordedUndone(execx.System{}, repo, "S-0001"); err != nil || !reflect.DeepEqual(got, want) {
				t.Errorf("recorded: %+v %v, want %+v", got, err, want)
			}
		})
	}
}

// i0428Issue is the issue file at i0428Path with count, the dates
// last_reported and updated are on, and the instances, each a heading and a
// line.
func i0428Issue(count, at string, instances ...string) string {
	lines := []string{"---", "id: I-0001", "title: A friction", "status: open"}
	if count != "" {
		lines = append(lines, "count: "+count)
	}
	lines = append(lines, "last_reported: "+at+"T08:00:00Z", "updated: "+at+"T08:00:05Z", "---", "", "# I-0001 A friction", "", "## Instances")
	for _, i := range instances {
		lines = append(lines, "", "### "+i+"T08:00:00Z", "In "+i+".")
	}
	return md(lines...)
}

// I-0428, ADR-0294: main and the branch each bump one issue file, which no
// merge of the sync's settles, so it stops on it. The agent resolves it as
// the issue merge would: the count main's plus the branch's bump, the later
// dates, and both instances; the sync that resumes the rebase reports
// nothing undone and records nothing, since the branch's tally lines replace
// main's. Resolved with no count line, main's count line is undone.
func TestSyncFindsNothingUndoneWhenAResolvedStopRecountsAnIssueFile(t *testing.T) {
	for _, c := range []struct {
		name, count string
		want        []string
	}{
		{"recounted", "3", nil},
		{"count line dropped", "", []string{"count: 2"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			repo := syncProject(t)
			r := repo.MainRoot
			if err := os.MkdirAll(filepath.Join(r, "design", "issues"), 0o755); err != nil {
				t.Fatal(err)
			}
			write(t, r, i0428Path, i0428Issue("1", "2026-11-15", "2026-11-15"))
			git(t, r, "add", "-A")
			git(t, r, "commit", "-q", "-m", "docs: the issue")
			story, wt := openStory(t, repo, "S-0001", "design")
			oldBase, _ := (execx.System{}).Run(wt, "git", "rev-parse", "HEAD")
			write(t, wt, i0428Path, i0428Issue("2", "2026-11-21", "2026-11-15", "2026-11-21"))
			git(t, wt, "commit", "-q", "-am", "docs: [S-0001] bump I-0001")
			write(t, r, i0428Path, i0428Issue("2", "2026-11-20", "2026-11-15", "2026-11-20"))
			git(t, r, "commit", "-q", "-am", "docs: [S-0002] bump I-0001")
			res, err := Sync(syncOptions(repo, story))
			if err != nil || res.Stopped != StopConflicts || strings.Join(res.Conflicts, ",") != i0428Path {
				t.Fatalf("the first sync: %+v %v", res, err)
			}

			write(t, wt, i0428Path, i0428Issue(c.count, "2026-11-21", "2026-11-15", "2026-11-20", "2026-11-21"))
			git(t, wt, "add", i0428Path)
			res, err = Sync(syncOptions(repo, story))
			if err != nil || !res.Synced || !res.Resumed || res.Stopped != "" {
				t.Fatalf("the resumed sync: %+v %v", res, err)
			}
			want := []Undone{}
			if c.want != nil {
				want = []Undone{{Path: i0428Path, Lines: c.want, OldBase: oldBase}}
			}
			if !reflect.DeepEqual(res.UndoesMain, want) {
				t.Errorf("undoes main: %+v, want %+v", res.UndoesMain, want)
			}
			if _, err := os.Stat(UndoneRecordPath(repo.CacheDir(), "S-0001")); errors.Is(err, os.ErrNotExist) == (c.want != nil) {
				t.Errorf("record written is %v, want %v: %v", c.want == nil, c.want != nil, err)
			}
			if got, err := RecordedUndone(execx.System{}, repo, "S-0001"); err != nil || !reflect.DeepEqual(got, want) {
				t.Errorf("recorded: %+v %v, want %+v", got, err, want)
			}
		})
	}
}

// gainingRunner is the real runner, running gain once, right after the
// sync's first git rebase onto a base returns: main gaining commits while
// the sync runs (I-0338, I-0335).
type gainingRunner struct {
	execx.System
	gain   func()
	gained bool
}

func (g *gainingRunner) Run(dir, name string, args ...string) (string, error) {
	out, err := g.System.Run(dir, name, args...)
	if name == "git" && len(args) == 2 && args[0] == "rebase" && !strings.HasPrefix(args[1], "--") && !g.gained {
		g.gained = true
		g.gain()
	}
	return out, err
}

// gainedAfterTheRebase fails t unless the runner's gain ran and the rebased
// worktree wt lacks path, which only main's gained commits hold.
func gainedAfterTheRebase(t *testing.T, g *gainingRunner, wt, path string) {
	t.Helper()
	if !g.gained {
		t.Fatal("main gained nothing during the sync: no git rebase onto a base ran")
	}
	if _, err := os.Stat(filepath.Join(wt, filepath.FromSlash(path))); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the branch holds %s, which main gained after the rebase: %v", path, err)
	}
}

// I-0338, I-0335: two commits main gains while the sync runs, after its
// rebase, one to a path main changed since the branch left it and one to a
// new path, neither of which the branch changes, are no lines the branch
// undoes: the sync reports none and records none.
func TestSyncFindsNothingUndoneWhenMainGainsCommitsWhileItRuns(t *testing.T) {
	repo := syncProject(t)
	story, wt := openStory(t, repo, "S-0001", "docs")
	commitFiles(t, wt, "feat: [S-0001] the branch's own", "docs/branch.md")
	commitFiles(t, repo.MainRoot, "docs: main moves on", "design/note.md")
	o := syncOptions(repo, story)
	g := &gainingRunner{gain: func() {
		commitFiles(t, repo.MainRoot, "docs: [S-0002] accepted during the sync", "design/adr.md")
		commitFiles(t, repo.MainRoot, "docs: [S-0003] main's note again during the sync", "design/note.md")
	}}
	o.Runner = g

	res, err := Sync(o)
	if err != nil || !res.Synced || res.Stopped != "" {
		t.Fatalf("sync: %+v %v", res, err)
	}
	gainedAfterTheRebase(t, g, wt, "design/adr.md")
	if res.UndoesMain == nil || len(res.UndoesMain) != 0 {
		t.Errorf("undoes main: %+v", res.UndoesMain)
	}
	if _, err := os.Stat(UndoneRecordPath(repo.CacheDir(), "S-0001")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a record was written: %v", err)
	}
}

// releasedChangelog is a changelog as flai release leaves it, its top
// "## Unreleased" empty above the version it named, with older sections
// below, main's duplicate "## 1.1.3" heading among them (I-0251).
func releasedChangelog(sections string) string {
	return "# Changelog\n\n## Unreleased\n\n" + sections +
		"## 1.1.14 - 2026-10-30\n\n- S-0300 Old line (patch).\n\n" +
		"## 1.1.3 - 2026-10-28\n\n- S-0200 One (patch).\n\n## 1.1.3 - 2026-10-28\n\n- S-0201 Two (patch).\n"
}

// changelogProject is syncProject with .gitattributes giving CHANGELOG.md
// merge=union on main and a changelog whose "## Unreleased" holds S-0400's
// line, and story S-0518 in progress, whose branch adds its line under it.
func changelogProject(t *testing.T) (*workitem.Repo, *workitem.Item, string) {
	t.Helper()
	repo := syncProject(t)
	write(t, repo.MainRoot, ".gitattributes", "CHANGELOG.md merge=union\n")
	write(t, repo.MainRoot, "CHANGELOG.md", releasedChangelog("- S-0400 An earlier line (patch).\n\n"))
	git(t, repo.MainRoot, "add", "-A")
	git(t, repo.MainRoot, "commit", "-q", "-m", "docs: changelog")
	story, wt := openStory(t, repo, "S-0518", "CHANGELOG.md")
	write(t, wt, "CHANGELOG.md", releasedChangelog("- S-0400 An earlier line (patch).\n- S-0518 A story's line (patch).\n\n"))
	git(t, wt, "commit", "-q", "-am", "docs: [S-0518] changelog line")
	return repo, story, wt
}

// release names main's "## Unreleased" version, as flai release does,
// with lines its body held, and commits it.
func releaseOnMain(t *testing.T, repo *workitem.Repo, version, lines string) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(repo.MainRoot, "CHANGELOG.md"))
	if err != nil {
		t.Fatal(err)
	}
	s := strings.Replace(string(data), "## Unreleased\n\n"+lines, "## Unreleased\n\n## "+version+" - 2026-11-02\n\n"+lines, 1)
	if s == string(data) {
		t.Fatalf("main's changelog has no ## Unreleased holding %q:\n%s", lines, data)
	}
	write(t, repo.MainRoot, "CHANGELOG.md", s)
	git(t, repo.MainRoot, "commit", "-q", "-am", "chore: publish "+version)
}

// settledAs fails t unless the rebased worktree wt holds want as its
// changelog, with one "## Unreleased", the sync named the changelog and
// undoes nothing of main, and the settle commit is on top with nothing left
// uncommitted.
func settledAs(t *testing.T, wt, want string, res SyncResult) {
	t.Helper()
	got, err := os.ReadFile(filepath.Join(wt, "CHANGELOG.md"))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != want || strings.Count(string(got), "## Unreleased") != 1 {
		t.Errorf("changelog:\n%s\nwant:\n%s", got, want)
	}
	if strings.Join(res.Changelogs, ",") != "CHANGELOG.md" || len(res.UndoesMain) != 0 {
		t.Errorf("changelogs %q, undoes main %+v", res.Changelogs, res.UndoesMain)
	}
	if subject, _ := (execx.System{}).Run(wt, "git", "log", "-1", "--format=%s"); subject != "docs: [S-0518] put the changelog lines under ## Unreleased" {
		t.Errorf("head: %q", subject)
	}
	if dirty, err := Uncommitted(execx.System{}, wt); err != nil || len(dirty) != 0 {
		t.Errorf("uncommitted: %v %v", dirty, err)
	}
}

// I-0251, ADR-0257: a branch rebased across a release that named the
// "## Unreleased" its line is under keeps its line under main's new top
// "## Unreleased", where union kept the old heading with the released lines
// too; and across a second release, which would rebase the line into the
// version's section and drop main's second "## 1.1.3", it keeps it there
// again, undoing nothing of main.
func TestSyncPutsTheBranchsChangelogLinesUnderMainsTopUnreleased(t *testing.T) {
	repo, story, wt := changelogProject(t)
	releaseOnMain(t, repo, "1.1.17", "- S-0400 An earlier line (patch).\n")

	res, err := Sync(syncOptions(repo, story))
	if err != nil || !res.Synced {
		t.Fatalf("sync: %+v %v", res, err)
	}
	settledAs(t, wt, releasedChangelog("- S-0518 A story's line (patch).\n\n## 1.1.17 - 2026-11-02\n\n- S-0400 An earlier line (patch).\n\n"), res)
	data, _ := json.Marshal(res)
	if !strings.Contains(string(data), `"changelogs":["CHANGELOG.md"]`) {
		t.Errorf("json: %s", data)
	}

	main, err := os.ReadFile(filepath.Join(repo.MainRoot, "CHANGELOG.md"))
	if err != nil {
		t.Fatal(err)
	}
	write(t, repo.MainRoot, "CHANGELOG.md", strings.Replace(string(main), "## Unreleased\n\n", "## Unreleased\n\n- S-0422 Another story's line (patch).\n\n", 1))
	git(t, repo.MainRoot, "commit", "-q", "-am", "feat: [S-0422] accepted")
	res, err = Sync(syncOptions(repo, story))
	if err != nil || !res.Synced {
		t.Fatalf("sync over S-0422: %+v %v", res, err)
	}
	releaseOnMain(t, repo, "1.1.18", "- S-0422 Another story's line (patch).\n")

	res, err = Sync(syncOptions(repo, story))
	if err != nil || !res.Synced {
		t.Fatalf("sync across 1.1.18: %+v %v", res, err)
	}
	settledAs(t, wt, releasedChangelog("- S-0518 A story's line (patch).\n\n## 1.1.18 - 2026-11-02\n\n- S-0422 Another story's line (patch).\n\n## 1.1.17 - 2026-11-02\n\n- S-0400 An earlier line (patch).\n\n"), res)
}

// I-0338, ADR-0257: a line another story adds to main's changelog while the
// sync runs, after its rebase across a release, is not settled into the
// branch's changelog: the branch holds main's changelog as the rebase took
// it with its own line under the top "## Unreleased", and undoes nothing.
func TestSyncSettlesTheChangelogAgainstMainAsTheRebaseTookIt(t *testing.T) {
	repo, story, wt := changelogProject(t)
	releaseOnMain(t, repo, "1.1.17", "- S-0400 An earlier line (patch).\n")
	o := syncOptions(repo, story)
	g := &gainingRunner{gain: func() {
		main, err := os.ReadFile(filepath.Join(repo.MainRoot, "CHANGELOG.md"))
		if err != nil {
			t.Fatal(err)
		}
		write(t, repo.MainRoot, "CHANGELOG.md", strings.Replace(string(main), "## Unreleased\n\n", "## Unreleased\n\n- S-0422 Another story's line (patch).\n\n", 1))
		write(t, repo.MainRoot, "docs/note.md", "S-0422's\n")
		git(t, repo.MainRoot, "add", "--", "CHANGELOG.md", "docs/note.md")
		git(t, repo.MainRoot, "commit", "-q", "-m", "feat: [S-0422] accepted during the sync")
	}}
	o.Runner = g

	res, err := Sync(o)
	if err != nil || !res.Synced {
		t.Fatalf("sync: %+v %v", res, err)
	}
	gainedAfterTheRebase(t, g, wt, "docs/note.md")
	settledAs(t, wt, releasedChangelog("- S-0518 A story's line (patch).\n\n## 1.1.17 - 2026-11-02\n\n- S-0400 An earlier line (patch).\n\n"), res)
}

// A branch that does not change the changelog gets no commit across a
// release, and the sync names no changelog.
func TestSyncLeavesAChangelogTheBranchDidNotChange(t *testing.T) {
	repo, _, _ := changelogProject(t)
	story, wt := openStory(t, repo, "S-0519", "docs")
	commitFiles(t, wt, "feat: [S-0519] guide", "docs/guide.md")
	releaseOnMain(t, repo, "1.1.17", "- S-0400 An earlier line (patch).\n")

	res, err := Sync(syncOptions(repo, story))
	if err != nil || !res.Synced {
		t.Fatalf("sync: %+v %v", res, err)
	}
	if len(res.Changelogs) != 0 {
		t.Errorf("changelogs: %q", res.Changelogs)
	}
	if subject, _ := (execx.System{}).Run(wt, "git", "log", "-1", "--format=%s"); subject != "feat: [S-0519] guide" {
		t.Errorf("head: %q", subject)
	}
	got, _ := os.ReadFile(filepath.Join(wt, "CHANGELOG.md"))
	main, _ := os.ReadFile(filepath.Join(repo.MainRoot, "CHANGELOG.md"))
	if string(got) != string(main) {
		t.Errorf("changelog:\n%s\nmain's:\n%s", got, main)
	}
}
