package serve

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/itemedit"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
	"github.com/bytepunx/system-flow/flai/internal/upgrade"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// landSyncShared is the file the land sync lab's branch and main both
// change, five lines long at first.
const landSyncShared = "shared.txt"

// landSyncLines is landSyncShared's text with line i (1-based) replaced by
// by, for each pair in edits.
func landSyncLines(edits ...string) string {
	lines := []string{"one", "two", "three", "four", "five"}
	for i := 0; i+1 < len(edits); i += 2 {
		var n int
		_, _ = fmt.Sscanf(edits[i], "%d", &n)
		lines[n-1] = edits[i+1]
	}
	return strings.Join(lines, "\n") + "\n"
}

// landSyncLab makes the verify lab's story in progress, the project a git
// repository on main holding landSyncShared, and the story's branch checked
// out from it in its worktree, where it changes the file's first line by a
// commit of its own. The land sync pass beside the lab's verify pass runs
// the system's git, and its flai stream sync is the lab's in-process sync
// (streamSync), which, when stop is set, is called as the sync stops on
// conflicts, as a merger's record would follow it.
func landSyncLab(t *testing.T) (*verifyLab, *fakeCloseOut, *landSyncPass) {
	t.Helper()
	if testing.Short() {
		t.Skip("needs git")
	}
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	lab := newVerifyLab(t, false)
	st, err := lab.repo.Get(lab.story)
	if err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(st.Path)
	if err := os.WriteFile(st.Path, []byte(strings.Replace(string(data), "## Acceptance criteria\n", "## Acceptance criteria\n- [ ] works\n", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	lab.moveStory(workitem.Ready)
	lab.moveStory(workitem.InProgress)
	root := lab.repo.Root
	if err := os.RemoveAll(lab.worktree); err != nil {
		t.Fatal(err)
	}
	writeIn(t, root, ".gitignore", ".flai-cache/\n")
	writeIn(t, root, landSyncShared, landSyncLines())
	runGit(t, root, "init", "-q", "-b", "main")
	// I-0558: the lab's in-process flai stream sync rebases with git's own
	// configuration, so the repository carries the identity runGit passes
	// on its command line, or a host with none has no committer.
	for _, kv := range [][2]string{{"user.name", "t"}, {"user.email", "t@example.com"}, {"commit.gpgsign", "false"}} {
		runGit(t, root, "config", kv[0], kv[1])
	}
	runGit(t, root, "add", "-A")
	runGit(t, root, "commit", "-q", "-m", "init")
	runGit(t, root, "worktree", "add", "-q", "-b", storygit.Branch(lab.story), lab.worktree, "main")
	landSyncCommit(t, lab.worktree, landSyncShared, landSyncLines("1", "the branch's one"), "feat: ["+lab.story+"] the branch's line")
	fake := &fakeCloseOut{}
	fake.answer = func(argv []string, out io.Writer) int {
		if strings.Join(argv, " ") != syncArgv(lab.story) {
			return 2
		}
		return lab.streamSync(out, "")
	}
	lab.pass.run = fake.run
	lab.pass.exe = func() (string, error) { return hostFlai, nil }
	lab.pass.o.Git = execx.System{}
	return lab, fake, newLandSync(lab.pass)
}

// landSyncCommit writes content to rel in dir and commits it with msg.
func landSyncCommit(t *testing.T, dir, rel, content, msg string) string {
	t.Helper()
	writeIn(t, dir, rel, content)
	runGit(t, dir, "add", rel)
	runGit(t, dir, "commit", "-q", "-m", msg)
	return runGit(t, dir, "rev-parse", "HEAD")
}

// landSyncNotices are the sync notices on the lab's story.
func landSyncNotices(lab *verifyLab) []itemedit.SyncNotice {
	var out []itemedit.SyncNotice
	for _, n := range itemedit.SyncNotices(lab.repo) {
		if n.ID == lab.story {
			out = append(out, n)
		}
	}
	return out
}

// landSyncJournal are the journal entries the land sync pass wrote.
func landSyncJournal(lab *verifyLab) []string {
	lab.mu.Lock()
	defer lab.mu.Unlock()
	var out []string
	for _, e := range lab.entries {
		if e.Method == landSyncMethod {
			out = append(out, e.Outcome+": "+e.Detail)
		}
	}
	return out
}

// ADR-0401 §4, S-1029 criterion 4: a story in progress, clean and idle,
// whose branch changes a path main's new head brought in, is synced once by
// flai stream sync as flai, cleanly onto main's head, its agent told what
// landed and what the sync did, and the sync journalled; a second look at
// the same head does nothing, and a later head whose paths the branch does
// not change syncs nothing and tells nothing.
func TestALandingSyncsACleanIdleStoryInProgressItOverlapsOncePerHead(t *testing.T) {
	t.Parallel()
	lab, fake, s := landSyncLab(t)
	root := lab.repo.Root
	head := landSyncCommit(t, root, landSyncShared, landSyncLines("5", "main's five"), "feat: [S-0099] main's line")
	s.look(context.Background())
	calls := fake.ran()
	if len(calls) != 1 || strings.Join(calls[0].argv, " ") != syncArgv(lab.story) || calls[0].dir != lab.worktree || envValue(calls[0].env, "FLAI_AGENT") != "flai" {
		t.Fatalf("the pass ran %v", argvs(calls))
	}
	if got := runGit(t, lab.worktree, "merge-base", "HEAD", "main"); got != head {
		t.Errorf("the branch is on %s, want main's head %s", got, head)
	}
	if got := runGit(t, lab.worktree, "show", "HEAD:"+landSyncShared); got+"\n" != landSyncLines("1", "the branch's one", "5", "main's five") {
		t.Errorf("%s at the branch's head:\n%s", landSyncShared, got)
	}
	notices := landSyncNotices(lab)
	if len(notices) != 1 {
		t.Fatalf("notices: %+v", notices)
	}
	n := notices[0]
	if n.Outcome != itemedit.SyncClean || n.Onto != head || n.Head != head || n.Main != "main" || n.By != "flai" ||
		!slices.Equal(n.Paths, []string{landSyncShared}) || !slices.Equal(n.Landed, []string{"S-0099"}) {
		t.Errorf("the notice: %+v", n)
	}
	if !strings.Contains(n.Summary(), "flai synced "+lab.story+" cleanly onto "+short(head)) {
		t.Errorf("the notice says %q", n.Summary())
	}
	if j := landSyncJournal(lab); len(j) != 1 || !strings.HasPrefix(j[0], itemedit.SyncClean+": "+lab.story+": ") || !strings.Contains(j[0], landSyncShared) {
		t.Errorf("the journal: %q", j)
	}

	s.look(context.Background())
	if len(fake.ran()) != 1 || len(landSyncNotices(lab)) != 1 {
		t.Errorf("a second look at the same head ran %v and told %+v", argvs(fake.ran()), landSyncNotices(lab))
	}

	landSyncCommit(t, root, "other.txt", "main's own\n", "feat: [S-0098] a path the story does not change")
	s.look(context.Background())
	if len(fake.ran()) != 1 || len(landSyncNotices(lab)) != 1 {
		t.Errorf("a head the branch does not overlap ran %v and told %+v", argvs(fake.ran()), landSyncNotices(lab))
	}
}

// ADR-0401 §4: a story in progress whose worktree has uncommitted changes,
// or for which a job of flai serve's runs, is not synced, and its agent is
// told why, once per head; once clean and idle at a later head, it is
// synced.
func TestALandingLeavesADirtyOrBusyStoryInProgressAloneAndSaysWhy(t *testing.T) {
	t.Parallel()
	lab, fake, s := landSyncLab(t)
	root := lab.repo.Root
	before := runGit(t, lab.worktree, "rev-parse", "HEAD")
	head := landSyncCommit(t, root, landSyncShared, landSyncLines("5", "main's five"), "feat: main's line")
	writeIn(t, lab.worktree, "notes.txt", "the agent's work\n")
	s.look(context.Background())
	s.look(context.Background())
	if len(fake.ran()) != 0 || runGit(t, lab.worktree, "rev-parse", "HEAD") != before {
		t.Fatalf("a dirty worktree was synced: %v", argvs(fake.ran()))
	}
	notices := landSyncNotices(lab)
	if len(notices) != 1 || notices[0].Outcome != itemedit.SyncNotRun || notices[0].Head != head || !strings.Contains(notices[0].Why, "uncommitted changes: notes.txt") {
		t.Fatalf("notices: %+v", notices)
	}
	if !strings.Contains(notices[0].Summary(), "flai did not sync "+lab.story+", as its worktree has uncommitted changes: notes.txt") {
		t.Errorf("the notice says %q", notices[0].Summary())
	}
	if err := os.Remove(lab.worktree + "/notes.txt"); err != nil {
		t.Fatal(err)
	}

	lab.pass.mu.Lock()
	lab.pass.running[lab.story] = "job-landsync"
	lab.pass.mu.Unlock()
	landSyncCommit(t, root, landSyncShared, landSyncLines("4", "main's four", "5", "main's five"), "feat: main's other line")
	s.look(context.Background())
	notices = landSyncNotices(lab)
	if len(fake.ran()) != 0 || len(notices) != 2 || notices[1].Outcome != itemedit.SyncNotRun || !strings.Contains(notices[1].Why, "job job-landsync runs") {
		t.Fatalf("a busy story: ran %v, notices %+v", argvs(fake.ran()), notices)
	}

	lab.pass.mu.Lock()
	delete(lab.pass.running, lab.story)
	lab.pass.mu.Unlock()
	head = landSyncCommit(t, root, landSyncShared, landSyncLines("3", "main's three", "4", "main's four", "5", "main's five"), "feat: main's third line")
	s.look(context.Background())
	notices = landSyncNotices(lab)
	if len(fake.ran()) != 1 || len(notices) != 3 || notices[2].Outcome != itemedit.SyncClean || notices[2].Onto != head {
		t.Errorf("once clean and idle: ran %v, notices %+v", argvs(fake.ran()), notices)
	}
}

// ADR-0401 §4: a sync that stops on conflicts is aborted, so that no rebase
// waits under the working agent, and the rebase merge recorded for the
// merger at the stop is finished as aborted; the branch is as it was, and
// the agent is told the paths it stopped on.
func TestALandingSyncThatStopsOnConflictsIsAbortedAndNamesThePaths(t *testing.T) {
	t.Parallel()
	lab, fake, s := landSyncLab(t)
	root := lab.repo.Root
	before := runGit(t, lab.worktree, "rev-parse", "HEAD")
	head := landSyncCommit(t, root, landSyncShared, landSyncLines("1", "main's one"), "feat: [S-0099] main's first line")
	recorded := false
	fake.answer = func(argv []string, out io.Writer) int {
		code := lab.streamSync(out, "")
		if storygit.RebaseInProgress(execx.System{}, lab.worktree) {
			_, err := upgrade.RecordRebase(upgrade.RebaseOptions{Runner: execx.System{}, Root: root, Story: lab.story, Worktree: lab.worktree, By: "flai", Now: time.Now()})
			recorded = err == nil
		}
		return code
	}
	s.look(context.Background())
	if len(fake.ran()) != 1 || !recorded {
		t.Fatalf("the sync ran %v, its stop recorded for the merger %v", argvs(fake.ran()), recorded)
	}
	if storygit.RebaseInProgress(execx.System{}, lab.worktree) {
		t.Error("a rebase waits under the working agent")
	}
	if got := runGit(t, lab.worktree, "rev-parse", "HEAD"); got != before {
		t.Errorf("the branch is at %s, want %s as it was", got, before)
	}
	if dirty, _ := storygit.Uncommitted(execx.System{}, lab.worktree); len(dirty) != 0 {
		t.Errorf("the abort left uncommitted changes: %v", dirty)
	}
	if _, err := upgrade.LoadRebase(root, lab.story); !errors.Is(err, upgrade.ErrNoRebaseMerge) {
		t.Errorf("the rebase merge is left open: %v", err)
	}
	notices := landSyncNotices(lab)
	if len(notices) != 1 || notices[0].Outcome != itemedit.SyncStopped || notices[0].Head != head || !slices.Equal(notices[0].Conflicts, []string{landSyncShared}) || notices[0].Why != "" {
		t.Fatalf("notices: %+v", notices)
	}
	if !strings.Contains(notices[0].Summary(), "stopped on conflicts in "+landSyncShared+" and flai aborted it") {
		t.Errorf("the notice says %q", notices[0].Summary())
	}
	s.look(context.Background())
	if len(fake.ran()) != 1 {
		t.Errorf("a second look at the same head ran %v", argvs(fake.ran()))
	}
}

// landSyncGit answers the git commands the land sync pass's overlap judges
// by from answers, keyed by the command's arguments joined by spaces; any
// other command fails.
type landSyncGit struct{ answers map[string]string }

func (g landSyncGit) Run(_, _ string, args ...string) (string, error) {
	if out, ok := g.answers[strings.Join(args, " ")]; ok {
		return out, nil
	}
	return "", fmt.Errorf("landSyncGit: no answer for git %s", strings.Join(args, " "))
}

func (landSyncGit) LookPath(string) (string, error) { return "git", nil }

func (g landSyncGit) RunInput(dir, name, _ string, args ...string) (string, error) {
	return g.Run(dir, name, args...)
}

// ADR-0401 §4: with no passing flai verify, a story in progress overlaps
// main's move only by the paths main brought in that its branch changes
// too; the stories main's commits name are what landed, each once.
func TestALandingOverlapsAStoryWithNoVerifyOnlyByPathsItsBranchChanges(t *testing.T) {
	t.Parallel()
	lab := newVerifyLab(t, false)
	branch := storygit.Branch(lab.story)
	answers := map[string]string{
		"diff --no-renames --name-only -z " + branch + "...main": "ci.yml\x00docs/a.md\x00scripts/test.sh\x00",
		"diff --no-renames --name-only -z main..." + branch:      "ci.yml\x00scripts/test.sh\x00flai/x.go\x00",
		"log --format=%s " + branch + "..main":                   "feat: [S-0136] two\nchore: replan\nfeat: [S-0135] one [S-0136]\n",
	}
	s := newLandSync(lab.pass)
	ov, ok := s.overlap(lab.repo, landSyncGit{answers}, lab.story, behindLook{base: "main"})
	if !ok || !slices.Equal(ov.paths, []string{"ci.yml", "scripts/test.sh"}) || !slices.Equal(ov.landed, []string{"S-0136", "S-0135"}) || !strings.Contains(ov.why, "ci.yml, scripts/test.sh") {
		t.Errorf("the overlap: %+v %v", ov, ok)
	}
	answers["diff --no-renames --name-only -z main..."+branch] = "flai/x.go\x00"
	if ov, ok := s.overlap(lab.repo, landSyncGit{answers}, lab.story, behindLook{base: "main"}); ok {
		t.Errorf("a branch that changes none of main's paths overlaps: %+v", ov)
	}
	answers["diff --no-renames --name-only -z "+branch+"...main"] = ""
	if ov, ok := s.overlap(lab.repo, landSyncGit{answers}, lab.story, behindLook{base: "main"}); ok {
		t.Errorf("a branch level with main overlaps: %+v", ov)
	}
}

// A refusing sync's last words are its last line that is not blank, cut to
// 300 bytes.
func TestALandSyncRefusalSaysTheSyncsLastLine(t *testing.T) {
	t.Parallel()
	if got := landSyncLast("first\nS-0001's close-out job runs in its worktree\n\n"); got != "S-0001's close-out job runs in its worktree" {
		t.Errorf("last line: %q", got)
	}
	if got := landSyncLast(""); got != "it said nothing" {
		t.Errorf("nothing: %q", got)
	}
	if got := landSyncLast(strings.Repeat("x", 400)); len(got) != 300+len("…") {
		t.Errorf("cut: %d bytes", len(got))
	}
}

// ADR-0401 §4: the sync of a landing claims its story's worktree among the
// verify pass's running jobs, so that no job starts beside it, and gives the
// claim back; it claims nothing while a job of the story runs.
func TestLandSyncClaimsTheWorktreeWhileItSyncs(t *testing.T) {
	s := &landSyncPass{p: &verifyPass{running: map[string]string{"S-0002": "S-0002-job"}}}
	if id, ok := s.claim("S-0002"); ok || id != "S-0002-job" {
		t.Errorf("claimed a worktree a job runs in: %q %v", id, ok)
	}
	if _, ok := s.claim("S-0001"); !ok || s.p.running["S-0001"] != landSyncJob {
		t.Fatalf("the sync did not claim S-0001: %v", s.p.running)
	}
	if !s.p.busy("S-0001") {
		t.Error("a story the sync claims is not busy to the verify pass")
	}
	if _, ok := s.claim("S-0001"); ok {
		t.Error("claimed S-0001 twice")
	}
	s.release("S-0001")
	s.release("S-0002")
	if s.p.busy("S-0001") || !s.p.busy("S-0002") {
		t.Errorf("release gave back the wrong claims: %v", s.p.running)
	}
}
