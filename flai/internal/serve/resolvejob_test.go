package serve

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/actions"
	"github.com/bytepunx/system-flow/flai/internal/closeout"
	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/hostapi"
	"github.com/bytepunx/system-flow/flai/internal/inbox"
	"github.com/bytepunx/system-flow/flai/internal/issues"
	"github.com/bytepunx/system-flow/flai/internal/mergequeue"
	"github.com/bytepunx/system-flow/flai/internal/sendback"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/upgrade"
	"github.com/bytepunx/system-flow/flai/internal/verify"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// resolveGit answers the git a rebase and resolve job runs itself: the
// worktree's head from its HEAD file, the main checkout's branch, main, a
// rebase waiting while the worktree's rebase-merge folder is there, the
// paths in conflict, and git rebase --abort, which removes that folder. It
// records each command. onHead, when not nil, is called with n before the
// n-th git rev-parse HEAD is answered: the job reads its head before its
// body, n 1, and after it, n 2.
type resolveGit struct {
	mu        sync.Mutex
	conflicts []string
	ran       []string
	heads     int
	onHead    func(n int)
}

func (g *resolveGit) Run(dir, name string, args ...string) (string, error) {
	cmd := strings.Join(args, " ")
	g.mu.Lock()
	g.ran = append(g.ran, cmd)
	conflicts := slices.Clone(g.conflicts)
	if name == "git" && cmd == "rev-parse HEAD" {
		g.heads++
	}
	heads, onHead := g.heads, g.onHead
	g.mu.Unlock()
	switch {
	case name != "git":
	case cmd == "rev-parse HEAD":
		if onHead != nil {
			onHead(heads)
		}
		data, err := os.ReadFile(filepath.Join(dir, "HEAD"))
		return string(data), err
	case cmd == "rev-parse --abbrev-ref HEAD":
		return "main", nil
	case strings.HasPrefix(cmd, "rev-parse --git-path "):
		return filepath.Join(dir, args[2]), nil
	case cmd == "diff --name-only --diff-filter=U":
		return strings.Join(conflicts, "\n"), nil
	case cmd == "rebase --abort":
		return "", os.RemoveAll(filepath.Join(dir, "rebase-merge"))
	case cmd == "symbolic-ref --quiet --short HEAD":
		return storygit.Branch(filepath.Base(dir)), nil
	case cmd == "status --porcelain":
		return "", nil
	}
	return "", fmt.Errorf("resolveGit does not answer %s %s", name, cmd)
}

func (g *resolveGit) RunInput(dir, name, _ string, args ...string) (string, error) {
	return g.Run(dir, name, args...)
}

func (*resolveGit) LookPath(name string) (string, error) { return name, nil }

// aborted says whether the job ran git rebase --abort.
func (g *resolveGit) aborted() bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	return slices.Contains(g.ran, "rebase --abort")
}

// newResolveLab is a verify lab whose story is in review, with the stub
// close-out script in its worktree, and whose job's processes a fake runner
// records rather than runs, with this flai at hostFlai and resolveGit as its
// git.
func newResolveLab(t *testing.T) (*verifyLab, *fakeCloseOut, *resolveGit) {
	t.Helper()
	lab := newVerifyLab(t, true)
	lab.release()
	lab.toReview()
	fake, git := &fakeCloseOut{}, &resolveGit{}
	lab.pass.run = fake.run
	lab.pass.exe = func() (string, error) { return hostFlai, nil }
	lab.pass.o.Git = git
	return lab, fake, git
}

// toReview moves the lab's story to review, with a criterion and a task, as
// its agent would.
func (lab *verifyLab) toReview() {
	lab.t.Helper()
	st, err := lab.repo.Get(lab.story)
	if err != nil {
		lab.t.Fatal(err)
	}
	data, _ := os.ReadFile(st.Path)
	if err := os.WriteFile(st.Path, []byte(strings.Replace(string(data), "## Acceptance criteria\n", "## Acceptance criteria\n- [x] works\n", 1)), 0o644); err != nil {
		lab.t.Fatal(err)
	}
	if _, err := lab.repo.Create(workitem.NewOptions{Type: workitem.Task, Title: "Work", Parent: lab.story, Owner: "alex", Now: time.Now()}); err != nil {
		lab.t.Fatal(err)
	}
	for _, to := range []string{workitem.Ready, workitem.InProgress, workitem.Review} {
		lab.moveStory(to)
	}
}

// moveStory moves the lab's story to to, as its agent.
func (lab *verifyLab) moveStory(to string) {
	lab.t.Helper()
	st, err := lab.repo.Get(lab.story)
	if err != nil {
		lab.t.Fatal(err)
	}
	if _, err := lab.repo.Transition(st, to, "agent-"+lab.story, "the test moves it", time.Now()); err != nil {
		lab.t.Fatal(err)
	}
}

// askResolve asks for the story's rebase and resolve, as flai accept
// --resolve does.
func (lab *verifyLab) askResolve() closeout.Answer {
	lab.t.Helper()
	return lab.ask(closeout.Request{Kind: closeout.KindResolve, By: "alex"})
}

// resolveJournal is the resolve job's entries journaled so far.
func (lab *verifyLab) resolveJournal() []hostapi.Entry {
	lab.mu.Lock()
	defer lab.mu.Unlock()
	var out []hostapi.Entry
	for _, e := range lab.entries {
		if e.Action == closeOutAction && e.Method == resolveMethod {
			out = append(out, e)
		}
	}
	return out
}

// endedJob is the story's job once it ended.
func (lab *verifyLab) endedJob() closeout.Job {
	lab.t.Helper()
	lab.awaitVerified(1)
	job, ok, err := closeout.ReadJob(lab.repo.CacheDir(), lab.story)
	if err != nil || !ok || job.Running() {
		lab.t.Fatalf("the ended job: %+v %v %v", job, ok, err)
	}
	return job
}

// status is the story's status and who last moved it.
func (lab *verifyLab) status() (string, string) {
	lab.t.Helper()
	st, err := lab.repo.Get(lab.story)
	if err != nil {
		lab.t.Fatal(err)
	}
	return st.Status, st.Transitions[len(st.Transitions)-1].By
}

// threadsOn are the threads on the lab's story.
func (lab *verifyLab) threadsOn() []*threads.Thread {
	lab.t.Helper()
	all, err := threads.For(lab.repo, lab.story)
	if err != nil {
		lab.t.Fatal(err)
	}
	return all
}

// logged is the job's log.
func (lab *verifyLab) logged() string {
	lab.t.Helper()
	out, err := os.ReadFile(closeout.LogPath(lab.repo.CacheDir(), lab.story))
	if err != nil {
		lab.t.Fatal(err)
	}
	return string(out)
}

// syncArgv is this flai's flai stream sync of story.
func syncArgv(story string) string { return hostFlai + " stream sync " + story }

// holdUntilStopped is a closeOutRunner that runs every command as fake does,
// then holds the one whose argv is held: it closes began and waits for ctx to
// end, answering -1, as a process group stopped does.
func holdUntilStopped(fake *fakeCloseOut, held string, began chan<- struct{}) closeOutRunner {
	return func(ctx context.Context, dir string, env []string, out io.Writer, argv []string) (int, error) {
		code, err := fake.run(ctx, dir, env, out, argv)
		if strings.Join(argv, " ") != held {
			return code, err
		}
		close(began)
		<-ctx.Done()
		return -1, nil
	}
}

// closeOutArgv is the close-out a rebase and resolve of story runs.
func closeOutArgv(story string) string {
	return "sh " + closeOutScript + " " + story + " -m " + resolveMessage(story)
}

// await waits for began to be closed.
func (lab *verifyLab) await(began <-chan struct{}, what string) {
	lab.t.Helper()
	select {
	case <-began:
	case <-time.After(30 * time.Second):
		lab.t.Fatalf("never happened: %s", what)
	}
}

// takeBack moves the lab's story to in-progress at at, as alex taking it
// back from review.
func (lab *verifyLab) takeBack(at time.Time) {
	lab.t.Helper()
	st, err := lab.repo.Get(lab.story)
	if err == nil {
		_, err = lab.repo.Transition(st, workitem.InProgress, "alex", "alex takes it back", at)
	}
	if err != nil {
		lab.t.Fatal(err)
	}
}

// S-0804 criteria 1, 2, 5, 6: a rebase and resolve of a story in review
// starts a job, even when the verify record holds a pass, which rebases with
// this flai's flai stream sync in the worktree and then runs the close-out
// with its own message and FLAI_VERIFY_PROGRESS=1, all of it in the job's log
// between the job's progress lines. A clean rebase and a passing close-out
// leave the story in review with nothing sent back, journaled apart from the
// close-outs flai stats counts. Before S-0804 a request's kind was not read
// and it ran a close-out, or was answered from the record.
func TestARebaseAndResolveThatRebasesCleanlyAndPassesLeavesTheStoryInReview(t *testing.T) {
	t.Parallel()
	lab, fake, _ := newResolveLab(t)
	lab.pass.recorded = func(*workitem.Repo, string, string, bool) (verify.Report, bool, error) {
		return verify.Report{Story: lab.story, Commit: "head-a", Passed: true, RanAt: time.Now()}, true, nil
	}
	fake.answer = func(argv []string, out io.Writer) int {
		if strings.Join(argv, " ") == syncArgv(lab.story) {
			_, _ = io.WriteString(out, "rebased story/"+lab.story+" onto main\n")
			_ = os.WriteFile(filepath.Join(lab.worktree, "HEAD"), []byte("head-r\n"), 0o644)
			return 0
		}
		_, _ = io.WriteString(out, "close-out: "+lab.story+" passed every step; ready to move to review\n")
		return 0
	}
	lab.start()
	a := lab.askResolve()
	if !a.Started || a.Recorded || a.Refused() || !strings.HasPrefix(a.Job, lab.story+"-") {
		t.Fatalf("the answer: %+v", a)
	}
	job := lab.endedJob()
	if job.Kind != closeout.KindResolve || job.Outcome != closeout.OutcomeStayed || job.Thread != "" || job.Verdict != closeout.VerdictPassed ||
		job.Commit != "head-r" || len(job.Conflicts) != 0 || !strings.Contains(job.Reason, "stays in review") {
		t.Errorf("the ended job: %+v", job)
	}
	if status, by := lab.status(); status != workitem.Review || by != "agent-"+lab.story {
		t.Errorf("the story is %s, last moved by %s; want it left in review", status, by)
	}
	if th := lab.threadsOn(); len(th) != 0 {
		t.Errorf("nothing sent back, yet threads: %+v", th)
	}
	calls := fake.ran()
	want := []string{syncArgv(lab.story), "sh " + closeOutScript + " " + lab.story + " -m " + resolveMessage(lab.story)}
	if got := argvs(calls); len(got) != 2 || strings.Join(got[0], " ") != want[0] || strings.Join(got[1], " ") != want[1] {
		t.Fatalf("the job ran %q, want %q", got, want)
	}
	for _, c := range calls {
		if c.dir != lab.worktree || !envHas(c.env, closeout.ProgressEnv+"=1") || !envHas(c.env, "FLAI_AGENT=alex") {
			t.Errorf("%q ran in %s with %q, want the worktree, %s=1, and the asker", c.argv, c.dir, gitEnvSaid(c.env), closeout.ProgressEnv)
		}
	}
	log := lab.logged()
	for _, s := range []string{"resolve: " + lab.story + " ", " step started rebase\n", "rebased story/" + lab.story + " onto main\n", " step ended passed rebase\n",
		" step started close-out\n", "passed every step", " step ended passed close-out\n"} {
		if !strings.Contains(log, s) {
			t.Errorf("the job's log lacks %q:\n%s", s, log)
		}
	}
	st, ok, err := closeout.Status(lab.repo.CacheDir(), lab.story)
	if err != nil || !ok || len(st.Steps) != 2 || st.Steps[0].Name != closeout.StepRebase || st.Steps[0].Outcome != "passed" ||
		st.Steps[1].Name != closeout.StepCloseOut || st.Steps[1].Outcome != "passed" {
		t.Errorf("the job's steps: %+v %v %v", st.Steps, ok, err)
	}
	entries := lab.resolveJournal()
	if len(entries) != 2 || entries[0].Outcome != "started" || entries[1].Outcome != "done" || !strings.HasSuffix(entries[1].Detail, "; "+closeout.OutcomeStayed) {
		t.Errorf("the resolve job's journal: %+v", entries)
	}
	if n := len(lab.journal()); n != 0 {
		t.Errorf("a rebase and resolve is not journaled as a close-out flai stats counts: %d entries", n)
	}
}

// ADR-0330 §3, I-0398: a rebase and resolve job runs the worktree's close-out
// script with CLOSE_OUT_RESOLVE=1, which has its last check pass over a main
// the acceptance would let through; its rebase's flai stream sync runs
// without it.
func TestARebaseAndResolveRunsItsCloseOutWithResolve(t *testing.T) {
	t.Parallel()
	lab, fake, _ := newResolveLab(t)
	lab.start()
	if a := lab.askResolve(); !a.Started {
		t.Fatalf("the answer: %+v", a)
	}
	lab.endedJob()
	calls := fake.ran()
	if len(calls) != 2 || strings.Join(calls[0].argv, " ") != syncArgv(lab.story) || strings.Join(calls[1].argv, " ") != closeOutArgv(lab.story) {
		t.Fatalf("the job ran %q, want the sync, then the close-out", argvs(calls))
	}
	if envHas(calls[0].env, closeOutResolveEnv+"=1") {
		t.Errorf("the rebase's flai stream sync has %s=1", closeOutResolveEnv)
	}
	if !envHas(calls[1].env, closeOutResolveEnv+"=1") {
		t.Errorf("the close-out lacks %s=1: %q", closeOutResolveEnv, gitEnvSaid(calls[1].env))
	}
	// S-0867: the close-out's flai verify --record-issues judges main's new
	// paths as the acceptance does
	if !envHas(calls[1].env, closeOutReuseEnv+"=1") {
		t.Errorf("the close-out lacks %s=1: %q", closeOutReuseEnv, gitEnvSaid(calls[1].env))
	}
}

// S-0804 criterion 3: a rebase that stops on conflicts is aborted, the
// close-out does not run, and the story is sent back to in-progress by flai
// with the send back's thread naming the paths, the branch, the base, and
// that flai aborted the rebase, which flai serve starts its agent on.
func TestARebaseAndResolveWhoseRebaseConflictsAbortsItAndSendsTheStoryBack(t *testing.T) {
	t.Parallel()
	lab, fake, git := newResolveLab(t)
	git.conflicts = []string{"flai/cmd/a.go", "docs/b.md"}
	fake.answer = func(argv []string, out io.Writer) int {
		if strings.Join(argv, " ") == syncArgv(lab.story) {
			_, _ = io.WriteString(out, "flai stream sync: the rebase stopped on conflicts in flai/cmd/a.go, docs/b.md\n")
			_ = os.MkdirAll(filepath.Join(lab.worktree, "rebase-merge"), 0o755)
			return 1
		}
		return 0
	}
	lab.start()
	lab.askResolve()
	job := lab.endedJob()
	if got := argvs(fake.ran()); len(got) != 1 {
		t.Errorf("the close-out ran after the conflicts: %q", got)
	}
	if !git.aborted() {
		t.Error("the rebase was not aborted")
	}
	if _, err := os.Stat(filepath.Join(lab.worktree, "rebase-merge")); err == nil {
		t.Error("the rebase still waits in the worktree")
	}
	if job.Outcome != closeout.OutcomeSentBack || job.Thread == "" || !slices.Equal(job.Conflicts, git.conflicts) ||
		job.Verdict != closeout.VerdictStopped || job.StoppedAt != closeout.StepRebase || !strings.Contains(job.Reason, "flai/cmd/a.go, docs/b.md") {
		t.Errorf("the ended job: %+v", job)
	}
	if status, by := lab.status(); status != workitem.InProgress || by != storygit.SentBackAuthor {
		t.Errorf("the story is %s, last moved by %s; want it sent back to in-progress by %s", status, by, storygit.SentBackAuthor)
	}
	ths := lab.threadsOn()
	if len(ths) != 1 || ths[0].ID != job.Thread || ths[0].Opener() != storygit.SentBackAuthor || !strings.HasPrefix(ths[0].Title, storygit.SentBackPrefix) {
		t.Fatalf("the send back's thread: %+v", ths)
	}
	text := ths[0].Entries()[0].Text
	for _, s := range []string{"`flai/cmd/a.go`", "`docs/b.md`", "`story/" + lab.story + "`", "`main`", "flai aborted the rebase", "flai stream sync " + lab.story, job.ID} {
		if !strings.Contains(text, s) {
			t.Errorf("the thread's text lacks %q:\n%s", s, text)
		}
	}
	rebaseActionOnEntry(t, ths[0].Entries()[0], lab.story, "`git add` it", "`flai stream sync "+lab.story+"` again")
	started := false
	for _, th := range acceptSentBackThreads(lab.repo) {
		started = started || th.ID == job.Thread
	}
	if !started {
		t.Error("flai serve does not start the story's agent on the send back's thread")
	}
	if !strings.Contains(lab.logged(), " step ended failed rebase\n") {
		t.Errorf("the job's log does not end the rebase failed:\n%s", lab.logged())
	}
}

// resolveGoTests is the Go test file the I-0409 rebase and resolve stops on.
const resolveGoTests = "flai/internal/verify/select_test.go"

// resolveGoTestFile is a Go test file with TestOne, which logs one and then
// two, and then a test of each name in added, each logging its name; two
// sides that each append a test after TestOne stop a rebase on the file.
func resolveGoTestFile(added ...string) string {
	text := "package verify\n\nimport \"testing\"\n\nfunc TestOne(t *testing.T) {\n\tt.Log(\"one\")\n\tt.Log(\"two\")\n}\n"
	for _, name := range added {
		text += "\nfunc " + name + "(t *testing.T) {\n\tt.Log(\"" + name + "\")\n}\n"
	}
	return text
}

// writeIn writes the file rel of the checkout dir.
func writeIn(t *testing.T, dir, rel, content string) {
	t.Helper()
	path := filepath.Join(dir, rel)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// goStopLab makes the resolve lab's project a git repository on main with
// the stub close-out and resolveGoTests committed, the story's branch
// checked out from it in its worktree, and then the branch and main each
// appending a test after TestOne in resolveGoTests, TestByTheBranch and
// TestByMain (I-0409). The job's git is the system's.
func goStopLab(t *testing.T) (*verifyLab, *fakeCloseOut) {
	t.Helper()
	if testing.Short() {
		t.Skip("needs git")
	}
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	lab, fake, _ := newResolveLab(t)
	root := lab.repo.Root
	if err := os.RemoveAll(lab.worktree); err != nil {
		t.Fatal(err)
	}
	writeIn(t, root, ".gitignore", ".flai-cache/\n")
	writeIn(t, root, closeOutScript, stubCloseOut)
	writeIn(t, root, resolveGoTests, resolveGoTestFile())
	runGit(t, root, "init", "-q", "-b", "main")
	for _, kv := range [][2]string{{"user.name", "t"}, {"user.email", "t@example.com"}, {"commit.gpgsign", "false"}} {
		runGit(t, root, "config", kv[0], kv[1])
	}
	runGit(t, root, "add", "-A")
	runGit(t, root, "commit", "-q", "-m", "init")
	runGit(t, root, "worktree", "add", "-q", "-b", storygit.Branch(lab.story), lab.worktree, "main")
	writeIn(t, lab.worktree, resolveGoTests, resolveGoTestFile("TestByTheBranch"))
	runGit(t, lab.worktree, "commit", "-q", "-am", "test: ["+lab.story+"] the branch's test")
	writeIn(t, root, resolveGoTests, resolveGoTestFile("TestByMain"))
	runGit(t, root, "commit", "-q", "-am", "test: main's test")
	lab.pass.o.Git = execx.System{}
	return lab, fake
}

// streamSync rebases the lab's story's branch as flai stream sync does in
// its worktree: storygit.Sync of the project opened there, with the files
// issues.SyncFiles has a rebase resolve itself, as the job's own sync, job
// being the closeout.JobEnv in the environment the job ran it with. It writes
// what the sync did to out and answers 0 when it synced, 1 when it did not,
// and 2 when it could not run.
func (lab *verifyLab) streamSync(out io.Writer, job string) int {
	repo, err := workitem.Open(lab.worktree)
	var it *workitem.Item
	if err == nil {
		it, err = repo.Get(lab.story)
	}
	if err != nil {
		fmt.Fprintf(out, "flai stream sync: %v\n", err)
		return 2
	}
	res, err := storygit.Sync(storygit.SyncOptions{Runner: execx.System{}, Repo: repo, Story: it, Now: time.Now(), Files: issues.SyncFiles(repo, it.ID, execx.System{}, time.Now), Job: job})
	if err != nil {
		fmt.Fprintf(out, "flai stream sync: %v\n", err)
		return 2
	}
	fmt.Fprintf(out, "flai stream sync: synced %v, merged at the stop: %s, conflicts: %s\n", res.Synced, strings.Join(res.Merged, ", "), strings.Join(res.Conflicts, ", "))
	if !res.Synced {
		return 1
	}
	return 0
}

// S-0857 criterion 1, ADR-0326, I-0409: a rebase and resolve of a story
// whose branch and main each appended a test after the same test in one Go
// test file rebases clean, for flai stream sync's rebase stops on the file
// and merges it by top-level declarations; its close-out runs, and the story
// stays in review with both tests at the branch's head, main's first. Before
// S-0857 the stop was left for the agent and the story sent back.
func TestARebaseAndResolveWhoseRebaseStopsOnAGoFileBothSidesAppendedATestToLeavesTheStoryInReview(t *testing.T) {
	t.Parallel()
	lab, fake := goStopLab(t)
	before := runGit(t, lab.worktree, "rev-parse", "HEAD")
	fake.answer = func(argv []string, out io.Writer) int {
		if strings.Join(argv, " ") == syncArgv(lab.story) {
			calls := fake.ran()
			return lab.streamSync(out, envValue(calls[len(calls)-1].env, closeout.JobEnv))
		}
		_, _ = io.WriteString(out, "close-out: "+lab.story+" passed every step; ready to move to review\n")
		return 0
	}
	lab.start()
	lab.askResolve()
	job := lab.endedJob()
	log := lab.logged()
	if !strings.Contains(log, "flai stream sync: synced true, merged at the stop: "+resolveGoTests+", conflicts: ") {
		t.Errorf("the sync did not merge %s at its stop and rebase clean:\n%s", resolveGoTests, log)
	}
	head := runGit(t, lab.worktree, "rev-parse", "HEAD")
	if job.Outcome != closeout.OutcomeStayed || job.Verdict != closeout.VerdictPassed || job.Thread != "" || len(job.Conflicts) != 0 ||
		job.Commit != head || head == before || !strings.Contains(job.Reason, "stays in review") {
		t.Errorf("the ended job: %+v, the branch's head %s, before %s", job, head, before)
	}
	if got := argvs(fake.ran()); len(got) != 2 || strings.Join(got[1], " ") != closeOutArgv(lab.story) {
		t.Errorf("the job ran %q, want the sync and then the close-out", got)
	}
	if status, by := lab.status(); status != workitem.Review || by != "agent-"+lab.story {
		t.Errorf("the story is %s, last moved by %s; want it left in review", status, by)
	}
	if th := lab.threadsOn(); len(th) != 0 {
		t.Errorf("nothing sent back, yet threads: %+v", th)
	}
	want := resolveGoTestFile("TestByMain", "TestByTheBranch")
	if got := runGit(t, lab.worktree, "show", "HEAD:"+resolveGoTests); got+"\n" != want {
		t.Errorf("%s at the branch's head:\n%s\nwant:\n%s", resolveGoTests, got, want)
	}
	if storygit.RebaseInProgress(execx.System{}, lab.worktree) {
		t.Error("the rebase is left waiting in the worktree")
	}
}

// S-0922 criterion 2: a rebase and resolve whose rebase stops on a file
// both its branch and main added, which the sync cannot settle, sends the
// story back and commits what the send back wrote to the main checkout, the
// story's file and its thread, on main by a commit of their own, so that the
// agent's sync rebases onto what the next acceptance sees.
func TestARebaseAndResolveSendBackCommitsWhatItWritesToTheMainCheckout(t *testing.T) {
	t.Parallel()
	lab, fake := goStopLab(t)
	root := lab.repo.Root
	writeIn(t, lab.worktree, "notes.txt", "the branch's\n")
	runGit(t, lab.worktree, "add", "notes.txt")
	runGit(t, lab.worktree, "commit", "-q", "-m", "docs: ["+lab.story+"] the branch's notes")
	writeIn(t, root, "notes.txt", "main's\n")
	runGit(t, root, "add", "notes.txt")
	runGit(t, root, "commit", "-q", "-m", "docs: main's notes")
	mainBefore := runGit(t, root, "rev-parse", "main")
	fake.answer = func(argv []string, out io.Writer) int {
		if strings.Join(argv, " ") == syncArgv(lab.story) {
			calls := fake.ran()
			return lab.streamSync(out, envValue(calls[len(calls)-1].env, closeout.JobEnv))
		}
		return 0
	}
	lab.start()
	lab.askResolve()
	job := lab.endedJob()
	if job.Outcome != closeout.OutcomeSentBack || job.Thread == "" || !slices.Contains(job.Conflicts, "notes.txt") {
		t.Fatalf("the ended job: %+v\n%s", job, lab.logged())
	}
	it, err := lab.repo.Get(lab.story)
	if err != nil {
		t.Fatal(err)
	}
	ths := lab.threadsOn()
	if len(ths) != 1 || ths[0].ID != job.Thread {
		t.Fatalf("the send back's thread: %+v", ths)
	}
	status := runGit(t, root, "status", "--porcelain", "--untracked-files=all")
	for what, path := range map[string]string{"the story's file": it.Path, "the send back's thread": ths[0].Path} {
		rel, err := filepath.Rel(root, path)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(status, filepath.ToSlash(rel)) {
			t.Errorf("%s %s is left uncommitted in the main checkout:\n%s", what, rel, status)
		}
	}
	if got := runGit(t, root, "rev-parse", "main~1"); got != mainBefore {
		t.Errorf("main~1 is %s, want %s, where main was before the send back", got, mainBefore)
	}
	if got, want := runGit(t, root, "log", "-1", "--format=%s", "main"), "chore: ["+lab.story+"] send back to its agent"; got != want {
		t.Errorf("main's last commit is %q, want %q", got, want)
	}
}

// S-0922 criterion 3: a rebase and resolve whose rebase stops on the same
// path an acceptance sent the story back over, with main where it was then,
// logs its own line of the conflict log with main's head, asks the operator
// on the send back's thread, and says so in the job's reason.
func TestARebaseAndResolveThatRepeatsASendBackAsksTheOperator(t *testing.T) {
	t.Parallel()
	lab, fake := goStopLab(t)
	root := lab.repo.Root
	writeIn(t, lab.worktree, "notes.txt", "the branch's\n")
	runGit(t, lab.worktree, "add", "notes.txt")
	runGit(t, lab.worktree, "commit", "-q", "-m", "docs: ["+lab.story+"] the branch's notes")
	writeIn(t, root, "notes.txt", "main's\n")
	runGit(t, root, "add", "notes.txt")
	runGit(t, root, "commit", "-q", "-m", "docs: main's notes")
	mainBefore := runGit(t, root, "rev-parse", "main")
	earlier := storygit.Conflict{At: time.Now().Add(-time.Hour), Story: lab.story, Where: storygit.WhereAccept, Paths: []string{"notes.txt"}, Main: mainBefore}
	if err := storygit.AppendConflict(lab.repo.CacheDir(), earlier); err != nil {
		t.Fatal(err)
	}
	fake.answer = func(argv []string, out io.Writer) int {
		if strings.Join(argv, " ") == syncArgv(lab.story) {
			calls := fake.ran()
			return lab.streamSync(out, envValue(calls[len(calls)-1].env, closeout.JobEnv))
		}
		return 0
	}
	lab.start()
	lab.askResolve()
	job := lab.endedJob()
	if job.Outcome != closeout.OutcomeSentBack || job.Thread == "" || !strings.Contains(job.Reason, "repeats the send back at") {
		t.Fatalf("the ended job: %+v\n%s", job, lab.logged())
	}
	lines, err := storygit.ReadConflicts(lab.repo.CacheDir())
	if err != nil {
		t.Fatal(err)
	}
	var resolve []storygit.Conflict
	for _, l := range lines {
		if l.Where == storygit.WhereResolve {
			resolve = append(resolve, l)
		}
	}
	if len(resolve) != 1 || resolve[0].Main != mainBefore || !slices.Equal(resolve[0].Paths, []string{"notes.txt"}) {
		t.Errorf("the job's lines of the conflict log: %+v", resolve)
	}
	ths := lab.threadsOn()
	if len(ths) != 1 || !sendback.IsRepeat(ths[0]) {
		t.Fatalf("the send back's thread does not ask the operator: %+v", ths)
	}
	last := ths[0].Entries()[len(ths[0].Entries())-1]
	for _, want := range []string{sendback.RepeatLine, "flai serve's rebase and resolve job", "an acceptance", "`notes.txt`", mainBefore[:12]} {
		if !strings.Contains(last.Text, want) {
			t.Errorf("the entry for the operator lacks %q:\n%s", want, last.Text)
		}
	}
	if status := runGit(t, root, "status", "--porcelain", "--untracked-files=all"); strings.Contains(status, "wip/") {
		t.Errorf("the send back's writes are left uncommitted in the main checkout:\n%s", status)
	}
}

// S-0804 criterion 4: a close-out after a clean rebase that stops at a step
// sends the story back with the thread naming the step, its first ten
// findings from the job's own verify report, how many more there are, and
// the job's log.
func TestARebaseAndResolveWhoseCloseOutStopsSendsTheStoryBackNamingTheStep(t *testing.T) {
	t.Parallel()
	lab, fake, _ := newResolveLab(t)
	findings := make([]verify.Finding, 12)
	for i := range findings {
		findings[i] = verify.Finding{Name: fmt.Sprintf("TestCase%02d", i), Path: "flai/x_test.go", Line: i + 1, Message: "want 1, got 2"}
	}
	fake.answer = func(argv []string, _ io.Writer) int {
		if strings.Join(argv, " ") == syncArgv(lab.story) {
			return 0
		}
		rep := verify.Report{Story: lab.story, Commit: "head-a", RanAt: time.Now().UTC(), StoppedAt: "go-test",
			Steps: []verify.Step{{Name: "go-test", Tier: true, State: verify.Failed, Findings: findings, Omitted: 3}}}
		if err := verify.SaveReport(lab.repo, rep); err != nil {
			return 2
		}
		return 1
	}
	lab.start()
	lab.askResolve()
	job := lab.endedJob()
	if job.Outcome != closeout.OutcomeSentBack || job.Verdict != closeout.VerdictStopped || job.StoppedAt != "go-test" || len(job.Conflicts) != 0 ||
		!strings.Contains(job.Reason, "stopped at go-test with 15 findings") {
		t.Errorf("the ended job: %+v", job)
	}
	if status, by := lab.status(); status != workitem.InProgress || by != storygit.SentBackAuthor {
		t.Errorf("the story is %s, last moved by %s; want it sent back", status, by)
	}
	ths := lab.threadsOn()
	if len(ths) != 1 || ths[0].ID != job.Thread || !strings.HasPrefix(ths[0].Title, storygit.SentBackPrefix) || !strings.Contains(ths[0].Title, "stopped at go-test") {
		t.Fatalf("the send back's thread: %+v", ths)
	}
	text := ths[0].Entries()[0].Text
	for _, s := range []string{"stopped at go-test", "flai/x_test.go:1 TestCase00: want 1, got 2", "flai/x_test.go:10 TestCase09", "\n\nAnd 5 more.\n\n", closeout.LogPath(lab.repo.CacheDir(), lab.story)} {
		if !strings.Contains(text, s) {
			t.Errorf("the thread's text lacks %q:\n%s", s, text)
		}
	}
	if strings.Contains(text, "TestCase10") {
		t.Errorf("the thread lists more than ten findings:\n%s", text)
	}
	rebaseActionOnEntry(t, ths[0].Entries()[0], lab.story, "run `flai stream sync "+lab.story+"`, fix what stopped it")
}

// I-0386, ADR-0331, S-0845: a story in review whose branch is behind main,
// which gained a commit after the story's close-out, and whose close-out then
// stops at vet, is sent back once the orchestrator asks for its rebase and
// resolve, as flai accept --resolve --by orchestrator writes the request: the
// job rebases the branch onto main, runs the close-out, which stops at vet,
// and sends the story back to in-progress with the send back's thread naming
// the step, its finding, and the orchestrator as who asked; the job, its
// close-out's environment, and both journal entries name the orchestrator.
// Before ADR-0331 only the operator could ask for the job, and such a story
// waited days in review for them.
func TestTheOrchestratorsResolveSendsBackAReviewStoryWhoseCloseOutStopsAfterMainMoved(t *testing.T) {
	t.Parallel()
	lab, fake, _ := newResolveLab(t)
	finding := verify.Finding{Path: "flai/cmd/a.go", Line: 7, Message: "unreachable code"}
	fake.answer = func(argv []string, out io.Writer) int {
		if strings.Join(argv, " ") == syncArgv(lab.story) {
			_, _ = io.WriteString(out, "rebased story/"+lab.story+" onto main\n")
			_ = os.WriteFile(filepath.Join(lab.worktree, "HEAD"), []byte("head-r\n"), 0o644)
			return 0
		}
		rep := verify.Report{Story: lab.story, Commit: "head-r", RanAt: time.Now().UTC(), StoppedAt: "vet",
			Steps: []verify.Step{{Name: "vet", Tier: true, State: verify.Failed, Findings: []verify.Finding{finding}}}}
		if err := verify.SaveReport(lab.repo, rep); err != nil {
			return 2
		}
		return 1
	}
	lab.start()
	a := lab.ask(closeout.Request{Kind: closeout.KindResolve, By: "orchestrator"})
	if !a.Started || a.Refused() {
		t.Fatalf("the orchestrator's request was not taken: %+v", a)
	}
	job := lab.endedJob()
	if job.ID != a.Job || job.Kind != closeout.KindResolve || job.By != "orchestrator" || job.Outcome != closeout.OutcomeSentBack ||
		job.Verdict != closeout.VerdictStopped || job.StoppedAt != "vet" || job.Commit != "head-r" || len(job.Conflicts) != 0 ||
		!strings.Contains(job.Reason, "stopped at vet with 1 finding") {
		t.Errorf("the ended job: %+v", job)
	}
	if got := argvs(fake.ran()); len(got) != 2 || strings.Join(got[0], " ") != syncArgv(lab.story) || strings.Join(got[1], " ") != closeOutArgv(lab.story) {
		t.Errorf("the job ran %q, want the sync and then the close-out", got)
	}
	for _, c := range fake.ran() {
		if !envHas(c.env, "FLAI_AGENT=orchestrator") {
			t.Errorf("%q ran with %q, want the orchestrator as its agent", c.argv, gitEnvSaid(c.env))
		}
	}
	if status, by := lab.status(); status != workitem.InProgress || by != storygit.SentBackAuthor {
		t.Errorf("the story is %s, last moved by %s; want it sent back to in-progress by %s", status, by, storygit.SentBackAuthor)
	}
	ths := lab.threadsOn()
	if len(ths) != 1 || ths[0].ID != job.Thread || ths[0].Opener() != storygit.SentBackAuthor ||
		!strings.HasPrefix(ths[0].Title, storygit.SentBackPrefix) || !strings.Contains(ths[0].Title, "stopped at vet") {
		t.Fatalf("the send back's thread: %+v", ths)
	}
	text := ths[0].Entries()[0].Text
	for _, s := range []string{job.ID + ", which orchestrator asked for,", "onto `main` cleanly", "stopped at vet", "flai/cmd/a.go:7: unreachable code", "flai stream sync " + lab.story} {
		if !strings.Contains(text, s) {
			t.Errorf("the thread's text lacks %q:\n%s", s, text)
		}
	}
	started := false
	for _, th := range acceptSentBackThreads(lab.repo) {
		started = started || th.ID == job.Thread
	}
	if !started {
		t.Error("flai serve does not start the story's agent on the send back's thread")
	}
	entries := lab.resolveJournal()
	if len(entries) != 2 || entries[0].Outcome != "started" || entries[0].By != "orchestrator" || entries[1].By != "orchestrator" ||
		entries[1].Verdict != closeout.VerdictStopped || !strings.HasSuffix(entries[1].Detail, "; "+closeout.OutcomeSentBack+" on "+job.Thread) {
		t.Errorf("the resolve job's journal: %+v", entries)
	}
}

// S-0804, I-0396: a story that left review while its job ran is not sent
// back; the job's outcome is left review, and its reason names the state,
// who moved it there, and when.
//
// The move is made once the job's body ended and before settle reads the
// story, which no look of the pass can stop (ADR-0325 §4).
func TestARebaseAndResolveLeavesAStoryNoLongerInReviewAsItIs(t *testing.T) {
	t.Parallel()
	lab, fake, git := newResolveLab(t)
	fake.answer = func(argv []string, _ io.Writer) int {
		if strings.Join(argv, " ") == syncArgv(lab.story) {
			return 0
		}
		return 1
	}
	git.onHead = func(n int) {
		if n == 2 {
			lab.takeBack(time.Now())
		}
	}
	lab.start()
	lab.askResolve()
	job := lab.endedJob()
	if job.Outcome != closeout.OutcomeLeft || job.Thread != "" || !strings.Contains(job.Reason, "no longer in review, so flai left it as it is") ||
		!strings.Contains(job.Reason, lab.story+" is in in-progress, moved there by alex at ") {
		t.Errorf("the ended job: %+v", job)
	}
	if status, by := lab.status(); status != workitem.InProgress || by != "alex" {
		t.Errorf("the story is %s, last moved by %s; want it as alex left it", status, by)
	}
	if th := lab.threadsOn(); len(th) != 0 {
		t.Errorf("nothing sent back, yet threads: %+v", th)
	}
}

// I-0396, ADR-0325 §4: a story moved out of review once its job's close-out
// passed, and before settle reads it, is recorded as having left review, not
// as staying there, with the state, who moved it there and when, and the move
// that takes it back to review. Before, a passing close-out recorded stayed
// in review without reading the story again.
func TestAPassingRebaseAndResolveOfAStoryThatLeftReviewRecordsItLeft(t *testing.T) {
	t.Parallel()
	lab, fake, git := newResolveLab(t)
	at := time.Date(2026, 11, 28, 9, 30, 0, 0, time.UTC)
	fake.answer = func(argv []string, _ io.Writer) int {
		if strings.Join(argv, " ") == syncArgv(lab.story) {
			_ = os.WriteFile(filepath.Join(lab.worktree, "HEAD"), []byte("head-r\n"), 0o644)
		}
		return 0
	}
	git.onHead = func(n int) {
		if n == 2 {
			lab.takeBack(at)
		}
	}
	lab.start()
	lab.askResolve()
	job := lab.endedJob()
	if job.Verdict != closeout.VerdictPassed || job.Outcome != closeout.OutcomeLeft || job.Thread != "" || strings.Contains(job.Reason, "stays in review") {
		t.Errorf("the ended job: %+v", job)
	}
	for _, s := range []string{lab.story + " is in in-progress, moved there by alex at 2026-11-28T09:30:00Z", "passed at head-r", "flai move " + lab.story + " review"} {
		if !strings.Contains(job.Reason, s) {
			t.Errorf("the job's reason lacks %q: %s", s, job.Reason)
		}
	}
	if status, by := lab.status(); status != workitem.InProgress || by != "alex" {
		t.Errorf("the story is %s, last moved by %s; want it as alex left it", status, by)
	}
	if th := lab.threadsOn(); len(th) != 0 {
		t.Errorf("nothing sent back, yet threads: %+v", th)
	}
	if entries := lab.resolveJournal(); len(entries) != 2 || !strings.HasSuffix(entries[1].Detail, "; "+closeout.OutcomeLeft) {
		t.Errorf("the resolve job's journal: %+v", entries)
	}
}

// I-0396, ADR-0325 §1 and §3: a story moved out of review while its job's
// close-out runs stops the job at the pass's next look, which stops the
// close-out: the job ends stopped at the close-out with the outcome left
// review and a reason naming the state, who moved the story and when; it
// sends nothing back, and its end is journaled and announced stopped. Before,
// the job ran on beside the story's agent, 33 minutes in I-0396.
func TestAMoveOutOfReviewStopsARebaseAndResolveDuringItsCloseOut(t *testing.T) {
	t.Parallel()
	lab, fake, _ := newResolveLab(t)
	fake.answer = func(argv []string, _ io.Writer) int {
		if strings.Join(argv, " ") == syncArgv(lab.story) {
			_ = os.WriteFile(filepath.Join(lab.worktree, "HEAD"), []byte("head-r\n"), 0o644)
		}
		return 0
	}
	began := make(chan struct{})
	lab.pass.run = holdUntilStopped(fake, closeOutArgv(lab.story), began)
	at := time.Date(2026, 11, 28, 9, 30, 0, 0, time.UTC)
	lab.start()
	a := lab.askResolve()
	lab.await(began, "the close-out began")
	lab.takeBack(at)
	job := lab.endedJob()
	if job.ID != a.Job || job.Verdict != closeout.VerdictStopped || job.StoppedAt != closeout.StepCloseOut || job.Outcome != closeout.OutcomeLeft ||
		job.Thread != "" || job.Commit != "head-r" {
		t.Errorf("the ended job: %+v", job)
	}
	for _, s := range []string{lab.story + " is in in-progress, moved there by alex at 2026-11-28T09:30:00Z, no longer in review",
		"flai serve stopped rebase and resolve job " + job.ID + " during its close-out"} {
		if !strings.Contains(job.Reason, s) {
			t.Errorf("the job's reason lacks %q: %s", s, job.Reason)
		}
	}
	if status, by := lab.status(); status != workitem.InProgress || by != "alex" {
		t.Errorf("the story is %s, last moved by %s; want it as alex left it", status, by)
	}
	if th := lab.threadsOn(); len(th) != 0 {
		t.Errorf("nothing sent back, yet threads: %+v", th)
	}
	if e := lab.verified(); len(e) != 1 || e[0].To != closeout.VerdictStopped || e[0].Fields[inbox.FieldStoppedAt] != closeout.StepCloseOut || e[0].Fields[inbox.FieldJob] != job.ID {
		t.Errorf("the verified events: %+v", e)
	}
	if entries := lab.resolveJournal(); len(entries) != 2 || entries[1].Verdict != closeout.VerdictStopped || !strings.HasSuffix(entries[1].Detail, "; "+closeout.OutcomeLeft) {
		t.Errorf("the resolve job's journal: %+v", entries)
	}
	if log := lab.logged(); !strings.Contains(log, " step ended stopped close-out\n") {
		t.Errorf("the job's log does not end the close-out stopped:\n%s", log)
	}
}

// ADR-0325 §2: a story moved out of review while its job's sync rebases
// stops the job at the rebase: a rebase the sync started is aborted, so the
// branch is as it was, and one the job found waiting before its sync is left
// as it found it, which the reason says; no close-out runs and nothing is
// sent back.
func TestAMoveOutOfReviewStopsARebaseAndResolveDuringItsRebase(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name  string
		found bool
	}{{"a rebase the sync started", false}, {"a rebase found waiting", true}} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			lab, fake, git := newResolveLab(t)
			waiting := filepath.Join(lab.worktree, "rebase-merge")
			if c.found {
				if err := os.MkdirAll(waiting, 0o755); err != nil {
					t.Fatal(err)
				}
			}
			fake.answer = func(argv []string, _ io.Writer) int {
				if strings.Join(argv, " ") == syncArgv(lab.story) {
					_ = os.MkdirAll(waiting, 0o755)
				}
				return 0
			}
			began := make(chan struct{})
			lab.pass.run = holdUntilStopped(fake, syncArgv(lab.story), began)
			lab.start()
			lab.askResolve()
			lab.await(began, "the sync began")
			lab.takeBack(time.Now())
			job := lab.endedJob()
			if job.Verdict != closeout.VerdictStopped || job.StoppedAt != closeout.StepRebase || job.Outcome != closeout.OutcomeLeft ||
				job.Thread != "" || len(job.Conflicts) != 0 || !strings.Contains(job.Reason, "during its rebase") {
				t.Errorf("the ended job: %+v", job)
			}
			if got := argvs(fake.ran()); len(got) != 1 {
				t.Errorf("the close-out ran after the stop: %q", got)
			}
			_, err := os.Stat(waiting)
			switch {
			case c.found && (git.aborted() || err != nil || !strings.Contains(job.Reason, "the rebase still waits in the worktree")):
				t.Errorf("the rebase found waiting was not left as it was: aborted %v, %v, %s", git.aborted(), err, job.Reason)
			case !c.found && (!git.aborted() || err == nil):
				t.Errorf("the rebase the sync started still waits: aborted %v, %v", git.aborted(), err)
			}
			if status, by := lab.status(); status != workitem.InProgress || by != "alex" {
				t.Errorf("the story is %s, last moved by %s; want it as alex left it", status, by)
			}
			if th := lab.threadsOn(); len(th) != 0 {
				t.Errorf("nothing sent back, yet threads: %+v", th)
			}
			if !strings.Contains(lab.logged(), " step ended stopped rebase\n") {
				t.Errorf("the job's log does not end the rebase stopped:\n%s", lab.logged())
			}
		})
	}
}

// S-0804 criterion 8: a second rebase and resolve, or close-out, asked for
// while the job runs is answered with the job under way and starts nothing.
func TestASecondRequestWhileARebaseAndResolveRunsIsAnsweredWithIt(t *testing.T) {
	t.Parallel()
	lab, fake, _ := newResolveLab(t)
	hold := make(chan struct{})
	fake.answer = func(argv []string, _ io.Writer) int {
		if strings.Join(argv, " ") == syncArgv(lab.story) {
			<-hold
		}
		return 0
	}
	lab.start()
	a := lab.askResolve()
	again := lab.askResolve()
	closeOut := lab.ask(closeout.Request{})
	close(hold)
	if !a.Started || again.Started || again.Job != a.Job || closeOut.Started || closeOut.Job != a.Job {
		t.Errorf("the answers: %+v, then %+v and %+v; want the second and the third to name the first's job", a, again, closeOut)
	}
	lab.endedJob()
	if n := len(lab.verified()); n != 1 {
		t.Errorf("one job, one verified event: %d", n)
	}
	syncs := 0
	for _, c := range fake.ran() {
		if strings.Join(c.argv, " ") == syncArgv(lab.story) {
			syncs++
		}
	}
	if syncs != 1 {
		t.Errorf("the branch was synced %d times, want once", syncs)
	}
}

// S-0804: a rebase and resolve of a story not in review is refused, and
// nothing runs or is journaled.
func TestARebaseAndResolveOfAStoryNotInReviewIsRefused(t *testing.T) {
	t.Parallel()
	lab, fake, _ := newResolveLab(t)
	lab.moveStory(workitem.InProgress)
	lab.start()
	a := lab.askResolve()
	if !a.Refused() || a.Job != "" || !strings.Contains(a.Reason, "is in in-progress, not in review") {
		t.Fatalf("the refusal: %+v", a)
	}
	if _, ok, err := closeout.ReadJob(lab.repo.CacheDir(), lab.story); ok || err != nil {
		t.Errorf("a refusal writes no job: %v %v", ok, err)
	}
	if got := fake.ran(); len(got) != 0 {
		t.Errorf("a refusal ran %q", argvs(got))
	}
	if n := len(lab.resolveJournal()); n != 0 {
		t.Errorf("a refusal journals nothing: %d entries", n)
	}
}

// S-1043 criterion 2: a rebase and resolve of a story in review with no
// worktree is refused by the close-out's shared answer, which resolveRefusal
// lets through: its words keep flai stream open for the story's agent, it
// carries Open the narrative for the operator, and nothing runs or is
// journaled. resolveRefusal and the rebase name no flai stream open.
func TestARebaseAndResolveOfAStoryWithNoWorktreeCarriesOpenTheNarrative(t *testing.T) {
	t.Parallel()
	lab, fake, _ := newResolveLab(t)
	if err := os.RemoveAll(lab.worktree); err != nil {
		t.Fatal(err)
	}
	lab.start()
	a := lab.askResolve()
	if !a.Refused() || a.Job != "" || !strings.Contains(a.Reason, "has no worktree") || !strings.Contains(a.Reason, "flai stream open "+lab.story) {
		t.Fatalf("the refusal: %+v", a)
	}
	if len(a.Actions) != 1 || a.Actions[0].Method != "stream.open" || a.Actions[0].Params["id"] != lab.story || a.Actions[0].Label != "Open the narrative" {
		t.Errorf("the refusal's actions %+v, want stream.open for %s alone", a.Actions, lab.story)
	}
	if got := fake.ran(); len(got) != 0 {
		t.Errorf("a refusal ran %q", argvs(got))
	}
	if n := len(lab.resolveJournal()); n != 0 {
		t.Errorf("a refusal journals nothing: %d entries", n)
	}
}

// S-0804 criterion 8, ADR-0320 §5: a rebase and resolve flai serve's restart
// interrupted is ended interrupted, journaled as a resolve job, and sends
// nothing back; its story still in review, flai serve asks again for it,
// and the rebase and resolve that starts, marked again, runs.
func TestAnInterruptedRebaseAndResolveSendsNothingBack(t *testing.T) {
	t.Parallel()
	lab, fake, _ := newResolveLab(t)
	left := lab.leftJob(closeout.KindResolve, "alex")
	lab.leave(left)
	lab.start()
	if e := lab.awaitVerified(1); e.To != closeout.VerdictInterrupted || e.Fields[inbox.FieldJob] != left.ID {
		t.Errorf("the verified event of the interrupted job: %+v", e)
	}
	again := lab.awaitVerified(2)
	job, _, err := closeout.ReadJob(lab.repo.CacheDir(), lab.story)
	if err != nil || job.ID != again.Fields[inbox.FieldJob] || job.Running() || !job.Again || job.Kind != closeout.KindResolve || job.By != "alex" ||
		job.Message != resolveMessage(lab.story) || job.Outcome != closeout.OutcomeStayed || job.Thread != "" {
		t.Errorf("the rebase and resolve asked again: %+v %v", job, err)
	}
	if got := argvs(fake.ran()); len(got) != 2 || strings.Join(got[0], " ") != syncArgv(lab.story) {
		t.Errorf("the job asked again ran %q, want the sync, then the close-out", got)
	}
	if status, _ := lab.status(); status != workitem.Review {
		t.Errorf("the story is %s; want it left in review", status)
	}
	if th := lab.threadsOn(); len(th) != 0 {
		t.Errorf("an interrupted job sent the story back: %+v", th)
	}
	entries := lab.resolveJournal()
	if len(entries) != 3 || entries[0].Verdict != closeout.VerdictInterrupted || !strings.HasSuffix(entries[0].Detail, "; asked again") ||
		entries[1].Outcome != "started" || !strings.HasSuffix(entries[1].Detail, askedAgainByServe) {
		t.Errorf("the resolve jobs' journal: %+v", entries)
	}
}

// ADR-0320 §5: an interrupted rebase and resolve of a story that left review
// is not asked again, and nothing runs.
func TestAnInterruptedRebaseAndResolveOfAStoryThatLeftReviewIsNotAskedAgain(t *testing.T) {
	t.Parallel()
	lab, fake, _ := newResolveLab(t)
	lab.moveStory(workitem.InProgress)
	left := lab.leftJob(closeout.KindResolve, "alex")
	lab.leave(left)
	lab.start()
	lab.awaitVerified(1)
	time.Sleep(50 * time.Millisecond) // looks of the pass after the sweep
	if job, _, err := closeout.ReadJob(lab.repo.CacheDir(), lab.story); err != nil || job.ID != left.ID || job.Verdict != closeout.VerdictInterrupted {
		t.Errorf("a job started for a story out of review: %+v %v", job, err)
	}
	if got := fake.ran(); len(got) != 0 {
		t.Errorf("nothing runs, yet %q ran", argvs(got))
	}
	if _, err := os.Stat(closeout.File(closeout.Dir(lab.repo.CacheDir()), lab.story, closeout.RequestSuffix)); !os.IsNotExist(err) {
		t.Errorf("a request was written: %v", err)
	}
	if entries := lab.resolveJournal(); len(entries) != 1 || strings.Contains(entries[0].Detail, "asked again") {
		t.Errorf("the interrupted resolve job's journal: %+v", entries)
	}
}

// validatingLaneResolveBoard makes the workflow package's validating lane
// fixture the lab's workflow file, read again into the lab's repository: its
// acceptance leaves from validating alone, a waiting state after review
// (ADR-0394). It keeps the pass's state jobs, which validating's runs would
// start, out of the lab, so that only the rebase and resolve runs.
func (lab *verifyLab) validatingLaneResolveBoard() {
	lab.t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "workflow", "testdata", "validating-board.md"))
	if err != nil {
		lab.t.Fatal(err)
	}
	lab.writeMain(filepath.Join("design", "workflows", "board.md"), string(data))
	if err := lab.repo.ReloadFlow(); err != nil {
		lab.t.Fatal(err)
	}
	if flow := lab.repo.Flow(); !flow.AwaitsAcceptance(workitem.Story, "validating") || flow.AwaitsAcceptance(workitem.Story, workitem.Review) {
		lab.t.Fatalf("the lab runs %s; want the validating lane's board", flow.Names())
	}
	lab.pass.statesAt, lab.pass.stateEvery = time.Now(), time.Hour
}

// validatingLaneResolveValidate closes the task of the lab's story, in
// review, takes the story out of its epic, which the fixture's
// review→validating lets follow only with its stories closed, and moves the
// story into validating, as its approval does.
func (lab *verifyLab) validatingLaneResolveValidate() {
	lab.t.Helper()
	st, err := lab.repo.Get(lab.story)
	if err != nil {
		lab.t.Fatal(err)
	}
	st.Parent = ""
	if err := lab.repo.Save(st); err != nil {
		lab.t.Fatal(err)
	}
	task := lab.task()
	for _, to := range []string{workitem.Ready, workitem.InProgress, workitem.Done} {
		it, err := lab.repo.Get(task)
		if err == nil {
			_, err = lab.repo.Transition(it, to, "agent-"+lab.story, "the test closes it", time.Now())
		}
		if err != nil {
			lab.t.Fatal(err)
		}
	}
	lab.moveStory("validating")
}

// ADR-0401 §1, S-1029 criterion 1: on a board whose acceptance leaves only
// from validating, a lane after review, a rebase and resolve of a story in
// review, which waits before the lane, runs its rebase and its close-out,
// and, both passing, leaves the story in review, which its reason names. On
// the baseline the same story in review runs too. Before S-1029 a story in
// review was refused there (ADR-0394 choice 8).
func TestValidatingLaneResolveRunsForAStoryInReviewAndLeavesItThere(t *testing.T) {
	t.Parallel()
	lab, fake, _ := newResolveLab(t)
	if why := resolveRefusal(lab.repo, lab.story); why != "" {
		t.Fatalf("on the baseline a story in review is refused: %s", why)
	}
	lab.validatingLaneResolveBoard()
	if why := resolveRefusal(lab.repo, lab.story); why != "" {
		t.Fatalf("before the lane a story in review is refused: %s", why)
	}
	lab.start()
	if a := lab.askResolve(); !a.Started || a.Refused() {
		t.Fatalf("the answer: %+v", a)
	}
	job := lab.endedJob()
	if job.Verdict != closeout.VerdictPassed || job.Outcome != closeout.OutcomeStayed || job.Thread != "" ||
		!strings.Contains(job.Reason, "so "+lab.story+" stays in review, ready to accept") {
		t.Errorf("the ended job: %+v", job)
	}
	if got := argvs(fake.ran()); len(got) != 2 || strings.Join(got[0], " ") != syncArgv(lab.story) || strings.Join(got[1], " ") != closeOutArgv(lab.story) {
		t.Errorf("the job ran %q, want the sync, then the close-out", got)
	}
	if status, _ := lab.status(); status != workitem.Review {
		t.Errorf("the story is %s; want it left in review", status)
	}
}

// ADR-0401 §1: on a board whose acceptance leaves only from validating, a
// rebase and resolve of a story in validating, the lane, is refused with
// words naming review, where it runs, and nothing runs or is journaled: the
// lane's state job rebases a story in the lane. Before S-1029 it ran there
// (ADR-0394 choice 8).
func TestValidatingLaneResolveRefusesAStoryInTheLane(t *testing.T) {
	t.Parallel()
	lab, fake, _ := newResolveLab(t)
	lab.validatingLaneResolveBoard()
	lab.validatingLaneResolveValidate()
	want := lab.story + " is in validating, not in review: rebase and resolve runs only for a story in review, so nothing runs"
	if why := resolveRefusal(lab.repo, lab.story); why != want {
		t.Errorf("the refusal: %q, want %q", why, want)
	}
	lab.start()
	a := lab.askResolve()
	if !a.Refused() || a.Job != "" || a.Reason != want {
		t.Fatalf("the answer: %+v; want the refusal %q", a, want)
	}
	if got := fake.ran(); len(got) != 0 {
		t.Errorf("a refusal ran %q", argvs(got))
	}
	if n := len(lab.resolveJournal()); n != 0 {
		t.Errorf("a refusal journals nothing: %d entries", n)
	}
	if status, _ := lab.status(); status != "validating" {
		t.Errorf("the story is %s; want it left in validating", status)
	}
}

// stoppedSync answers the job's sync as one whose rebase stopped on
// conflicts, leaving it waiting in the worktree, and every other command by
// passing.
func stoppedSync(lab *verifyLab) func(argv []string, out io.Writer) int {
	return func(argv []string, out io.Writer) int {
		if strings.Join(argv, " ") == syncArgv(lab.story) {
			_, _ = io.WriteString(out, "flai stream sync: the rebase stopped on conflicts\n")
			_ = os.MkdirAll(filepath.Join(lab.worktree, "rebase-merge"), 0o755)
			return 1
		}
		return 0
	}
}

// mergerOn has the lab's pass find the merger able to run and record a
// stop as a rebase merge of round 1 whose every path in paths is pending,
// counting each record in *recorded.
func (lab *verifyLab) mergerOn(recorded *int, paths ...string) {
	lab.pass.mergerCan = func() (bool, string) { return true, "" }
	lab.pass.recordMerge = func(story, worktree string) (*upgrade.RebaseMerge, error) {
		*recorded++
		if story != lab.story || worktree != lab.worktree {
			lab.t.Errorf("recorded %s's stop in %s, want %s's in %s", story, worktree, lab.story, lab.worktree)
		}
		m := &upgrade.RebaseMerge{Story: story, Worktree: worktree, Round: 1}
		for _, p := range paths {
			m.Files = append(m.Files, upgrade.File{Path: p, Status: upgrade.StatusPending})
		}
		return m, nil
	}
}

// mergerOff has the lab's pass find the merger unable to run, saying why,
// and fails the test on a record.
func (lab *verifyLab) mergerOff(why string) {
	lab.pass.mergerCan = func() (bool, string) { return false, why }
	lab.pass.recordMerge = func(string, string) (*upgrade.RebaseMerge, error) {
		lab.t.Error("a stop was recorded for a merger that cannot run")
		return nil, errors.New("the merger cannot run")
	}
}

// ADR-0401 §3, S-1029 criterion 3: while the merger can run, a rebase and
// resolve whose rebase stops on conflicts records the stop as the story's
// rebase merge and does not abort it: the rebase waits in the worktree, the
// close-out does not run, and the story stays in review with its approval,
// no thread opened and nobody started on one; the job's outcome is stayed in
// review, and its reason and its journal entry name the merge. Before
// S-1029 the story was sent back to in-progress with a thread (ADR-0400 §5).
func TestARebaseAndResolveHandsItsConflictsToTheMergerWhileItCanRun(t *testing.T) {
	t.Parallel()
	lab, fake, git := newResolveLab(t)
	git.conflicts = []string{"flai/cmd/a.go", "docs/b.md"}
	fake.answer = stoppedSync(lab)
	recorded := 0
	lab.mergerOn(&recorded, git.conflicts...)
	staysInReviewApprove(lab)
	lab.start()
	lab.askResolve()
	job := lab.endedJob()
	if got := argvs(fake.ran()); len(got) != 1 {
		t.Errorf("the close-out ran after the conflicts: %q", got)
	}
	if git.aborted() || recorded != 1 {
		t.Errorf("aborted %v, recorded %d; want the stop recorded once and not aborted", git.aborted(), recorded)
	}
	if _, err := os.Stat(filepath.Join(lab.worktree, "rebase-merge")); err != nil {
		t.Error("the rebase does not wait in the worktree for the merger")
	}
	merge := "which the merger has: " + lab.story + "'s rebase merge, round 1, 2 of 2 files wait: flai/cmd/a.go, docs/b.md"
	if job.Outcome != closeout.OutcomeStayed || job.Thread != "" || job.Verdict != closeout.VerdictStopped || job.StoppedAt != closeout.StepRebase ||
		!slices.Equal(job.Conflicts, git.conflicts) || !strings.Contains(job.Reason, merge) || !strings.Contains(job.Reason, "so "+lab.story+" stays in review, held from the validating lane") {
		t.Errorf("the ended job: %+v", job)
	}
	if status, by := lab.status(); status != workitem.Review || by != "agent-"+lab.story {
		t.Errorf("the story is %s, last moved by %s; want it left in review", status, by)
	}
	if th := lab.threadsOn(); len(th) != 0 {
		t.Errorf("a conflict the merger has opens no thread, yet: %+v", th)
	}
	if !staysInReviewApproved(lab) {
		t.Error("the story's approval was not kept")
	}
	var handed, done bool
	for _, e := range lab.resolveJournal() {
		handed = handed || (e.Outcome == resolveToMerger && strings.Contains(e.Detail, merge) && strings.HasSuffix(e.Detail, "; "+closeout.OutcomeStayed))
		done = done || (e.Outcome != "started" && strings.HasSuffix(e.Detail, "; "+closeout.OutcomeStayed))
	}
	if !handed || !done {
		t.Errorf("the resolve job's journal does not name the merge and end stayed in review: %+v", lab.resolveJournal())
	}
	if !strings.Contains(lab.logged(), "resolve: the merger has the conflicts: ") {
		t.Errorf("the job's log does not say the merger has the conflicts:\n%s", lab.logged())
	}
}

// staysInReviewApprove approves the lab's story, as flai queue add enqueues
// it, by alex.
func staysInReviewApprove(lab *verifyLab) {
	lab.t.Helper()
	if _, err := mergequeue.Update(lab.repo.CacheDir(), func(st *mergequeue.State) error {
		st.Enqueued = append(st.Enqueued, mergequeue.Enqueued{Story: lab.story, By: "alex", At: time.Now().UTC()})
		return nil
	}); err != nil {
		lab.t.Fatal(err)
	}
}

// staysInReviewApproved says whether the lab's story is still approved, by
// alex, in the queue's state.
func staysInReviewApproved(lab *verifyLab) bool {
	lab.t.Helper()
	st, err := mergequeue.ReadState(lab.repo.CacheDir())
	if err != nil {
		lab.t.Fatal(err)
	}
	en, ok := st.EnqueuedAs(lab.story)
	return ok && en.By == "alex"
}

// ADR-0400 §6: while the merger cannot run, a rebase and resolve aborts its
// stopped rebase and sends the story back as before, recording nothing, and
// its log says why the merger does not take the conflicts.
func TestARebaseAndResolveAbortsItsConflictsWhileTheMergerCannotRun(t *testing.T) {
	t.Parallel()
	lab, fake, git := newResolveLab(t)
	git.conflicts = []string{"flai/cmd/a.go"}
	fake.answer = stoppedSync(lab)
	lab.mergerOff("the rebase-merge host action is off")
	lab.start()
	lab.askResolve()
	job := lab.endedJob()
	if !git.aborted() || job.Outcome != closeout.OutcomeSentBack || strings.Contains(job.Reason, "merger") {
		t.Errorf("aborted %v; the ended job: %+v", git.aborted(), job)
	}
	if text := lab.threadsOn()[0].Entries()[0].Text; !strings.Contains(text, "flai aborted the rebase") {
		t.Errorf("the thread does not say the rebase was aborted:\n%s", text)
	}
	if !strings.Contains(lab.logged(), "resolve: the merger does not take the conflicts: the rebase-merge host action is off") {
		t.Errorf("the job's log does not say why the merger does not take them:\n%s", lab.logged())
	}
}

// rebaseActionOnEntry checks that e, an entry of the thread a rebase and
// resolve job's send back of story writes, carries the operator's Rebase and
// resolve of story as its one action (ADR-0402, S-1031), read out of its
// text, which still names agent, the agent's commands, and the operator's
// step by its label, and gives the operator no command to type.
func rebaseActionOnEntry(t *testing.T, e threads.Entry, story string, agent ...string) {
	t.Helper()
	if len(e.Actions) != 1 {
		t.Fatalf("the send back's entry carries %d actions, want Rebase and resolve alone: %+v", len(e.Actions), e.Actions)
	}
	a := e.Actions[0]
	if a.Method != "accept.resolve" || a.Label != "Rebase and resolve" || a.Params["id"] != story || a.Follow != (actions.Follow{Kind: actions.FollowResolve, Story: story}) {
		t.Errorf("the send back's action: %+v, want accept.resolve of %s followed by resolve", a, story)
	}
	if strings.Contains(e.Text, "flai-actions") {
		t.Errorf("the entry's text keeps the actions block:\n%s", e.Text)
	}
	for _, want := range append([]string{"the operator's **Rebase and resolve**"}, agent...) {
		if !strings.Contains(e.Text, want) {
			t.Errorf("the entry's text lacks %q:\n%s", want, e.Text)
		}
	}
	for _, no := range []string{"flai accept", "flai resolve"} {
		if strings.Contains(e.Text, no) {
			t.Errorf("the entry's text gives the operator %q to type:\n%s", no, e.Text)
		}
	}
}

// staysInReviewNotes is the file the rebase of staysInReviewLab's story
// stops on, its base, and its first line as main, the story, and the merger
// write it.
const staysInReviewNotes = "notes.txt"

func staysInReviewNotesText(first string) string {
	return first + "\nthe second line\nthe third line\nthe fourth line\nthe fifth line\nthe sixth line\n"
}

// staysInReviewLab makes the resolve lab's project a git repository on main
// with the stub close-out and staysInReviewNotes committed, the story's
// branch checked out from it in its worktree, and then the branch and main
// each rewriting the file's first line, so that the story's rebase stops on
// it with a conflict no merge of flai's settles. The story is in review,
// approved; the pass finds the merger able to run and records the stop with
// upgrade.RecordRebase, and the job's sync is staysInReviewSync. The job's
// git is the system's.
func staysInReviewLab(t *testing.T) (*verifyLab, *fakeCloseOut) {
	t.Helper()
	if testing.Short() {
		t.Skip("needs git")
	}
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	lab, fake, _ := newResolveLab(t)
	root := lab.repo.Root
	if err := os.RemoveAll(lab.worktree); err != nil {
		t.Fatal(err)
	}
	writeIn(t, root, ".gitignore", ".flai-cache/\n")
	writeIn(t, root, closeOutScript, stubCloseOut)
	writeIn(t, root, staysInReviewNotes, staysInReviewNotesText("the first line"))
	runGit(t, root, "init", "-q", "-b", "main")
	for _, kv := range [][2]string{{"user.name", "t"}, {"user.email", "t@example.com"}, {"commit.gpgsign", "false"}} {
		runGit(t, root, "config", kv[0], kv[1])
	}
	runGit(t, root, "add", "-A")
	runGit(t, root, "commit", "-q", "-m", "init")
	runGit(t, root, "worktree", "add", "-q", "-b", storygit.Branch(lab.story), lab.worktree, "main")
	writeIn(t, lab.worktree, staysInReviewNotes, staysInReviewNotesText("the story rewrote the first line"))
	runGit(t, lab.worktree, "commit", "-q", "-am", "docs: ["+lab.story+"] the story's first line")
	writeIn(t, root, staysInReviewNotes, staysInReviewNotesText("main rewrote the first line"))
	runGit(t, root, "commit", "-q", "-am", "docs: main's first line")
	lab.pass.o.Git = execx.System{}
	lab.pass.mergerCan = func() (bool, string) { return true, "" }
	staysInReviewApprove(lab)
	fake.answer = func(argv []string, out io.Writer) int {
		if strings.Join(argv, " ") == syncArgv(lab.story) {
			calls := fake.ran()
			return staysInReviewSync(lab, out, envValue(calls[len(calls)-1].env, closeout.JobEnv))
		}
		_, _ = io.WriteString(out, "close-out: "+lab.story+" passed every step; ready to move to review\n")
		return 0
	}
	return lab, fake
}

// staysInReviewSync is lab.streamSync with the merger flai stream sync hands
// a stop to while it can run, and continues the rebase through once every
// file of the story's rebase merge is approved (upgrade.SyncMerger, ADR-0400).
func staysInReviewSync(lab *verifyLab, out io.Writer, job string) int {
	repo, err := workitem.Open(lab.worktree)
	var it *workitem.Item
	if err == nil {
		it, err = repo.Get(lab.story)
	}
	if err != nil {
		fmt.Fprintf(out, "flai stream sync: %v\n", err)
		return 2
	}
	git := execx.System{}
	merger := upgrade.SyncMerger(git, lab.repo.Root, lab.story, lab.worktree, storygit.SentBackAuthor, time.Now, func() (bool, string) { return true, "" })
	res, err := storygit.Sync(storygit.SyncOptions{Runner: git, Repo: repo, Story: it, Now: time.Now(), Files: issues.SyncFiles(repo, it.ID, git, time.Now), Job: job, Merger: merger})
	if err != nil {
		fmt.Fprintf(out, "flai stream sync: %v\n", err)
		return 2
	}
	fmt.Fprintf(out, "flai stream sync: synced %v, resumed %v, merge finished %q, conflicts: %s\n", res.Synced, res.Resumed, res.MergeFinished, strings.Join(res.Conflicts, ", "))
	if !res.Synced {
		return 1
	}
	return 0
}

// staysInReviewKinds are the kinds of the reasons the merge queue holds the
// lab's story by, and what holds it as rebase_unsettled.
func staysInReviewKinds(lab *verifyLab) ([]string, string) {
	lab.t.Helper()
	q, err := mergequeue.Compute(execx.System{}, lab.repo)
	if err != nil {
		lab.t.Fatal(err)
	}
	var kinds []string
	unsettled := ""
	for _, e := range q.Ineligible {
		if e.Story != lab.story {
			continue
		}
		for _, r := range e.Reasons {
			kinds = append(kinds, r.Kind)
			if r.Kind == mergequeue.KindRebaseUnsettled {
				unsettled = r.Unsettled
			}
		}
	}
	return kinds, unsettled
}

// ADR-0401 §3, S-1029 criterion 3: a story in review whose rebase and resolve
// stops on a conflict, with the merger able to run, stays in review, its
// approval kept and no thread opened, with its rebase merge recorded and the
// rebase waiting, and the merge queue holds it as rebase_unsettled. Once the
// merger settles the file, which approves it, the merger's watch asks the
// rebase and resolve again, as flai, once: its sync continues the rebase,
// finishing the merge, and its close-out passes, with the story still in
// review and approved, and the hold gone.
func TestARebaseAndResolveOfAStoryInReviewIsContinuedOnceItsMergeIsApproved(t *testing.T) {
	t.Parallel()
	lab, fake := staysInReviewLab(t)
	root, git := lab.repo.Root, execx.System{}
	lab.start()
	lab.askResolve()
	job := lab.endedJob()
	if job.Outcome != closeout.OutcomeStayed || job.Thread != "" || job.StoppedAt != closeout.StepRebase ||
		!strings.Contains(job.Reason, "which the merger has: "+lab.story+"'s rebase merge, round 1, 1 of 1 files wait: "+staysInReviewNotes) {
		t.Fatalf("the first job: %+v\n%s", job, lab.logged())
	}
	if status, by := lab.status(); status != workitem.Review || by != "agent-"+lab.story {
		t.Errorf("the story is %s, last moved by %s; want it left in review", status, by)
	}
	if th := lab.threadsOn(); len(th) != 0 || !staysInReviewApproved(lab) {
		t.Errorf("threads %+v, approved %v; want none and the approval kept", th, staysInReviewApproved(lab))
	}
	if !storygit.RebaseInProgress(git, lab.worktree) {
		t.Fatal("the rebase does not wait in the worktree for the merger")
	}
	m, err := upgrade.LoadRebase(root, lab.story)
	if err != nil || m.Round != 1 || len(m.Pending()) != 1 {
		t.Fatalf("the rebase merge: %+v, %v; want round 1 with %s pending", m, err, staysInReviewNotes)
	}
	if kinds, unsettled := staysInReviewKinds(lab); !slices.Contains(kinds, mergequeue.KindRebaseUnsettled) || unsettled != mergequeue.UnsettledRebaseWaits {
		t.Errorf("the queue holds %s by %v, %q; want rebase_unsettled, its rebase waiting", lab.story, kinds, unsettled)
	}
	w := newMergerWatch(lab.pass.o, lab.pass.e, newLauncher(lab.pass.o, lab.pass.e), &sync.WaitGroup{})
	w.look(context.Background())
	if requestWaits(lab.pass.dir(), lab.story) || len(lab.verified()) != 1 {
		t.Fatal("the continuation was asked before the merge's file was approved")
	}

	// the merger settles the block, which approves the file
	resolved := staysInReviewNotesText("main and the story rewrote the first line")
	writeIn(t, lab.worktree, staysInReviewNotes, resolved)
	if _, err := upgrade.ResolveIn(upgrade.RebaseStore(root, lab.story), staysInReviewNotes, 1, "kept both", false, "merger", time.Now()); err != nil {
		t.Fatal(err)
	}
	w.look(context.Background())
	lab.awaitVerified(2)
	waitFor(t, "the continuation's job ended", func() bool {
		j, ok, err := closeout.ReadJob(lab.repo.CacheDir(), lab.story)
		// the first was asked by alex; its id may be the same, as both may
		// start in the same second
		return err == nil && ok && j.By == storygit.SentBackAuthor && !j.Running()
	})
	again, _, _ := closeout.ReadJob(lab.repo.CacheDir(), lab.story)
	head := runGit(t, lab.worktree, "rev-parse", "HEAD")
	if again.By != storygit.SentBackAuthor || again.Outcome != closeout.OutcomeStayed || again.Verdict != closeout.VerdictPassed || again.Thread != "" ||
		again.Commit != head || !strings.Contains(again.Reason, "stays in review, ready to accept") {
		t.Errorf("the continuation's job: %+v\n%s", again, lab.logged())
	}
	if got := argvs(fake.ran()); len(got) != 3 || strings.Join(got[1], " ") != syncArgv(lab.story) || strings.Join(got[2], " ") != closeOutArgv(lab.story) {
		t.Errorf("the jobs ran %q, want the first's sync, then the continuation's sync and close-out", got)
	}
	if storygit.RebaseInProgress(git, lab.worktree) {
		t.Error("the continuation left the rebase waiting")
	}
	if _, err := upgrade.LoadRebase(root, lab.story); !errors.Is(err, upgrade.ErrNoRebaseMerge) {
		t.Errorf("the rebase merge is still open: %v", err)
	}
	if got := runGit(t, lab.worktree, "show", "HEAD:"+staysInReviewNotes); got+"\n" != resolved {
		t.Errorf("%s at the branch's head:\n%s\nwant:\n%s", staysInReviewNotes, got, resolved)
	}
	if status, by := lab.status(); status != workitem.Review || by != "agent-"+lab.story {
		t.Errorf("the story is %s, last moved by %s; want it left in review", status, by)
	}
	if th := lab.threadsOn(); len(th) != 0 || !staysInReviewApproved(lab) {
		t.Errorf("threads %+v, approved %v; want none and the approval kept", th, staysInReviewApproved(lab))
	}
	if _, unsettled := staysInReviewKinds(lab); unsettled != "" {
		t.Errorf("the queue still holds %s as rebase_unsettled: %s", lab.story, unsettled)
	}
	asked := 0
	for _, e := range lab.resolveJournal() {
		if e.Outcome == autoResolveAsked && strings.Contains(e.Detail, "ADR-0401 §3") {
			asked++
		}
	}
	w.look(context.Background())
	if asked != 1 || requestWaits(lab.pass.dir(), lab.story) {
		t.Errorf("the continuation was asked %d times, a request waiting %v; want it asked once", asked, requestWaits(lab.pass.dir(), lab.story))
	}
}

// agentFallbackOn has the lab's pass find the merger unable to run, saying
// why, and the story's agent able to be started.
func (lab *verifyLab) agentFallbackOn() {
	lab.mergerOff("the rebase-merge host action is off for this project: flai serve enable rebase-merge")
	lab.pass.agentCan = func(story string) error {
		if story != lab.story {
			lab.t.Errorf("asked whether %s's agent can run, want %s's", story, lab.story)
		}
		return nil
	}
}

// agentFallbackThread is the lab's story's open thread for its rebase's stop
// its agent settles, failing the test when there is not exactly one thread
// on the story, and that one.
func agentFallbackThread(lab *verifyLab) *threads.Thread {
	lab.t.Helper()
	ths := lab.threadsOn()
	if len(ths) != 1 || !isRebaseStopped(ths[0]) || ths[0].Title != "Rebase stopped: "+lab.story || ths[0].Opener() != storygit.SentBackAuthor {
		lab.t.Fatalf("want one open thread %q by %s on %s, got %+v", "Rebase stopped: "+lab.story, storygit.SentBackAuthor, lab.story, ths)
	}
	return ths[0]
}

// ADR-0401 §3, S-1029 criterion 3: while the merger cannot run and flai
// serve can start the story's agent, a rebase and resolve whose rebase stops
// on conflicts leaves the rebase waiting, does not run the close-out, and
// keeps the story in review with its approval; it opens one thread of the
// story's own, Rebase stopped: S-nnnn, for its agent, naming the paths, the
// job's log, and what the agent does, which no send back's handling takes and
// the operator is not asked on; the job's outcome is stayed in review, its
// reason names the thread, and its journal says the agent has it. Before
// S-1029 the rebase was aborted and the story sent back (ADR-0400 §6).
func TestAgentFallbackLeavesAConflictedRebaseForTheStorysAgentAndTheStoryInReview(t *testing.T) {
	t.Parallel()
	lab, fake, git := newResolveLab(t)
	git.conflicts = []string{"flai/cmd/a.go", "docs/b.md"}
	fake.answer = stoppedSync(lab)
	lab.agentFallbackOn()
	staysInReviewApprove(lab)
	lab.start()
	lab.askResolve()
	job := lab.endedJob()
	if got := argvs(fake.ran()); len(got) != 1 {
		t.Errorf("the close-out ran after the conflicts: %q", got)
	}
	if git.aborted() {
		t.Error("the rebase was aborted; want it left for the story's agent")
	}
	if _, err := os.Stat(filepath.Join(lab.worktree, "rebase-merge")); err != nil {
		t.Error("the rebase does not wait in the worktree for the story's agent")
	}
	th := agentFallbackThread(lab)
	if job.Outcome != closeout.OutcomeStayed || job.Thread != th.ID || job.Verdict != closeout.VerdictStopped || job.StoppedAt != closeout.StepRebase ||
		!slices.Equal(job.Conflicts, git.conflicts) || !strings.Contains(job.Reason, "which the merger cannot take, so the rebase waits in the worktree for "+lab.story+"'s agent, which flai serve starts on "+th.ID) ||
		!strings.Contains(job.Reason, "so "+lab.story+" stays in review, held from the validating lane") {
		t.Errorf("the ended job: %+v", job)
	}
	if status, by := lab.status(); status != workitem.Review || by != "agent-"+lab.story {
		t.Errorf("the story is %s, last moved by %s; want it left in review", status, by)
	}
	if !staysInReviewApproved(lab) {
		t.Error("the story's approval was not kept")
	}
	text := th.Entries()[0].Text
	for _, s := range []string{"`flai/cmd/a.go`", "`docs/b.md`", "`story/" + lab.story + "`", "`main`", job.ID, "stays in review", "`flai stream sync " + lab.story + "`",
		"`flai verify " + lab.story + " --job`", "Do not move " + lab.story + " to in-progress for the conflict alone", "`flai move " + lab.story + " in-progress --reason",
		closeout.File(lab.pass.dir(), lab.story, closeout.LogSuffix), "the operator does not"} {
		if !strings.Contains(text, s) {
			t.Errorf("the thread's text lacks %q:\n%s", s, text)
		}
	}
	if th.Entries()[0].OperatorOnly || strings.Contains(text, "awaits the operator") || len(acceptSentBackThreads(lab.repo)) != 0 {
		t.Errorf("the thread is for the story's agent, not the operator, nor a send back's: send backs %d\n%s", len(acceptSentBackThreads(lab.repo)), text)
	}
	handed := false
	for _, e := range lab.resolveJournal() {
		handed = handed || (e.Outcome == resolveToAgent && strings.Contains(e.Detail, th.ID) && strings.HasSuffix(e.Detail, "; "+closeout.OutcomeStayed))
	}
	if !handed {
		t.Errorf("the resolve job's journal does not say the agent has the stop: %+v", lab.resolveJournal())
	}
	log := lab.logged()
	for _, s := range []string{"resolve: the merger does not take the conflicts: the rebase-merge host action is off", "resolve: " + lab.story + "'s agent has the conflicts, on a thread of its own"} {
		if !strings.Contains(log, s) {
			t.Errorf("the job's log lacks %q:\n%s", s, log)
		}
	}
}

// ADR-0401 §5: while neither the merger can run nor the story's agent can be
// started, a rebase and resolve whose rebase stops on conflicts aborts it and
// sends the story back with the send back's thread, as before S-1029, and
// opens no thread for the agent; its log says why neither takes them, and
// the thread's entry says why the agent cannot be started and carries the
// operator's step that lets it before Rebase and resolve, on a thread still
// open from an earlier send back too (I-0564).
func TestAgentFallbackSendsTheStoryBackWhileItsAgentCannotBeStarted(t *testing.T) {
	t.Parallel()
	for _, tc := range agentRefusals {
		for _, open := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s, thread open %v", tc.name, open), func(t *testing.T) {
				t.Parallel()
				lab, fake, git := newResolveLab(t)
				git.conflicts = []string{"flai/cmd/a.go"}
				fake.answer = stoppedSync(lab)
				lab.mergerOff("the rebase-merge host action is off for this project")
				steps, why := tc.refusal(lab.story)
				lab.pass.agentCan = func(string) error { return why }
				entry := 0
				if open {
					if _, err := sendback.Thread(lab.repo, lab.story, storygit.SentBackPrefix+"an earlier one", "The earlier send back.", time.Now().Add(-time.Hour), actions.RebaseAndResolve(lab.story)); err != nil {
						t.Fatal(err)
					}
					entry = 1
				}
				lab.start()
				lab.askResolve()
				job := lab.endedJob()
				if !git.aborted() || job.Outcome != closeout.OutcomeSentBack {
					t.Errorf("aborted %v; the ended job: %+v", git.aborted(), job)
				}
				if status, by := lab.status(); status != workitem.InProgress || by != storygit.SentBackAuthor {
					t.Errorf("the story is %s, last moved by %s; want it sent back", status, by)
				}
				ths := lab.threadsOn()
				if len(ths) != 1 || !strings.HasPrefix(ths[0].Title, storygit.SentBackPrefix) || ths[0].ID != job.Thread || len(ths[0].Entries()) <= entry {
					t.Fatalf("want the send back's thread alone, got %+v", ths)
				}
				agentRefusedOnEntry(t, ths[0].Entries()[entry], lab.story, why, steps)
				if !strings.Contains(lab.logged(), "resolve: "+lab.story+"'s agent cannot be started for the conflicts either: "+why.Error()) {
					t.Errorf("the job's log does not say why the agent does not take them:\n%s", lab.logged())
				}
			})
		}
	}
}

// agentRefusals are reasons flai serve cannot start a story's agent on its
// rebase's stop, as StoryAgentCanRun gives them, each with the operator's
// steps it carries: a host action off, a stopped agent, and one with none.
var agentRefusals = []struct {
	name    string
	refusal func(story string) ([]actions.Action, error)
}{
	{"the agent host action off", func(string) ([]actions.Action, error) {
		return []actions.Action{actions.TurnOn(hostapi.ActionAgent)}, hostActionOff("the agent host action", hostapi.ActionAgent)
	}},
	{"its agent stopped", func(story string) ([]actions.Action, error) {
		restart := actions.RestartAgent(story)
		return []actions.Action{restart}, withActions(refused("the operator stopped %s's agent: the operator's **%s** starts a new one", story, restart.Label), restart)
	}},
	{"its agent turned off in the manifest", func(story string) ([]actions.Action, error) {
		return nil, refused("%s's agent is turned off: agent.enabled is false in system-flow.yaml", story)
	}},
}

// agentRefusedOnEntry checks that e, an entry of a send back's thread on
// story, says that flai serve cannot start the story's agent on it and why,
// and carries steps, then Rebase and resolve, naming no command that turns
// the agent on or restarts it.
func agentRefusedOnEntry(t *testing.T, e threads.Entry, story string, why error, steps []actions.Action) {
	t.Helper()
	if says := "flai serve cannot start " + story + "'s agent on this thread: " + why.Error() + "."; !strings.Contains(e.Text, says) {
		t.Errorf("the entry lacks %q:\n%s", says, e.Text)
	}
	if want := slices.Concat(steps, []actions.Action{actions.RebaseAndResolve(story)}); !reflect.DeepEqual(e.Actions, want) {
		t.Errorf("the entry carries %+v, want %+v", e.Actions, want)
	}
	for _, no := range []string{"flai serve enable", "flai serve agent"} {
		if strings.Contains(e.Text, no) {
			t.Errorf("the entry gives the operator %q to type:\n%s", no, e.Text)
		}
	}
}

// ADR-0401 §3, S-1029 criterion 3, on real git: while the merger cannot run,
// a story in review whose rebase and resolve stops on a conflict stays in
// review with the rebase waiting and its thread for its agent open, and the
// merge queue holds it as rebase_unsettled. flai serve leaves the thread
// open. Once its agent resolves the file, git adds it, and runs flai stream
// sync, which continues the rebase, the hold is gone but the story is still
// not eligible, its last verify not of the new head; flai serve still leaves
// the thread open until a close-out has passed at the head, and then
// resolves it.
func TestAgentFallbackRebaseWaitsForTheStorysAgentHeldUntilItsCloseOutPasses(t *testing.T) {
	t.Parallel()
	lab, fake := staysInReviewLab(t)
	lab.agentFallbackOn()
	fake.answer = func(argv []string, out io.Writer) int {
		if strings.Join(argv, " ") == syncArgv(lab.story) {
			calls := fake.ran()
			return lab.streamSync(out, envValue(calls[len(calls)-1].env, closeout.JobEnv))
		}
		return 0
	}
	git := execx.System{}
	lab.start()
	lab.askResolve()
	job := lab.endedJob()
	th := agentFallbackThread(lab)
	if job.Outcome != closeout.OutcomeStayed || job.Thread != th.ID || job.StoppedAt != closeout.StepRebase || !slices.Equal(job.Conflicts, []string{staysInReviewNotes}) {
		t.Fatalf("the job: %+v\n%s", job, lab.logged())
	}
	if status, by := lab.status(); status != workitem.Review || by != "agent-"+lab.story {
		t.Errorf("the story is %s, last moved by %s; want it left in review", status, by)
	}
	if !storygit.RebaseInProgress(git, lab.worktree) {
		t.Fatal("the rebase does not wait in the worktree for the story's agent")
	}
	if !staysInReviewApproved(lab) {
		t.Error("the story's approval was not kept")
	}
	if kinds, unsettled := staysInReviewKinds(lab); !slices.Contains(kinds, mergequeue.KindRebaseUnsettled) || unsettled != mergequeue.UnsettledRebaseWaits {
		t.Errorf("the queue holds %s by %v, %q; want rebase_unsettled, its rebase waiting", lab.story, kinds, unsettled)
	}
	l := newLauncher(lab.pass.o, lab.pass.e)
	stillOpen := func(when string) {
		t.Helper()
		l.resolveRebaseStopped(lab.repo)
		got, err := threads.Get(lab.repo, th.ID)
		if err != nil {
			t.Fatal(err)
		}
		if !got.Open() {
			t.Fatalf("the thread was resolved %s", when)
		}
	}
	stillOpen("with the rebase waiting")

	// its agent resolves the file, git adds it, and syncs, which continues
	// the rebase
	resolved := staysInReviewNotesText("main and the story rewrote the first line")
	writeIn(t, lab.worktree, staysInReviewNotes, resolved)
	runGit(t, lab.worktree, "add", staysInReviewNotes)
	var out strings.Builder
	if code := lab.streamSync(&out, ""); code != 0 {
		t.Fatalf("the agent's sync answered %d:\n%s", code, out.String())
	}
	if storygit.RebaseInProgress(git, lab.worktree) {
		t.Fatal("the agent's sync left the rebase waiting")
	}
	head := runGit(t, lab.worktree, "rev-parse", "HEAD")
	if got := runGit(t, lab.worktree, "show", "HEAD:"+staysInReviewNotes); got+"\n" != resolved {
		t.Errorf("%s at the branch's head:\n%s\nwant:\n%s", staysInReviewNotes, got, resolved)
	}
	kinds, unsettled := staysInReviewKinds(lab)
	verifyHold := slices.ContainsFunc(kinds, func(k string) bool { return strings.HasPrefix(k, "verify_") })
	if unsettled != "" || !verifyHold {
		t.Errorf("once the rebase is continued the queue holds %s by %v, %q; want no rebase_unsettled, and a verify reason until a close-out passes at the head", lab.story, kinds, unsettled)
	}
	stillOpen("with no close-out passed at the head")

	// a close-out from before the thread, at the head, resolves nothing
	if err := verify.KeepAt(lab.repo, head, verify.Report{Story: lab.story, Commit: head, Passed: true, RanAt: time.Now().Add(-time.Hour)}); err != nil {
		t.Fatal(err)
	}
	stillOpen("by a close-out that began before it was opened")
	if err := verify.KeepAt(lab.repo, head, verify.Report{Story: lab.story, Commit: head, Passed: true, RanAt: time.Now().Add(time.Second)}); err != nil {
		t.Fatal(err)
	}
	l.resolveRebaseStopped(lab.repo)
	got, err := threads.Get(lab.repo, th.ID)
	if err != nil {
		t.Fatal(err)
	}
	entries := got.Entries()
	if got.Open() || entries[len(entries)-1].Author != storygit.SentBackAuthor || !strings.Contains(entries[len(entries)-1].Text, "its close-out passed at its branch's head "+short(head)) {
		t.Errorf("the thread once a close-out passed at the head: %s %+v", got.Status, entries)
	}
	if status, _ := lab.status(); status != workitem.Review {
		t.Errorf("the story is %s; want it still in review", status)
	}
}

// S-1034 criteria 5, 6, rows B58 and B59: a rebase and resolve of a story flai
// serve cannot read is refused, and a rebase whose flai executable is not
// known fails, each with words that say what happened and name no command for
// the operator.
func TestARebaseAndResolvesRefusalsNameNoCommand(t *testing.T) {
	t.Parallel()
	lab, _, _ := newResolveLab(t)
	why := resolveRefusal(lab.repo, "S-9999")
	if !strings.HasPrefix(why, "flai serve could not read S-9999 (") || !strings.HasSuffix(why, "so its rebase and resolve does not run; ask again once its file reads") {
		t.Errorf("the refusal of a story not read: %q", why)
	}
	lab.pass.exe = func() (string, error) { return "", errors.New("no executable") }
	r := &branchRebase{p: lab.pass, story: lab.story, worktree: lab.repo.WorktreePath(lab.story), source: closeout.SourceResolve}
	code, err := r.rebase(context.Background(), io.Discard)
	if code != -1 || err == nil || err.Error() != "this flai's executable is not known, so flai serve could not rebase "+lab.story+"'s branch: no executable" {
		t.Errorf("the rebase with no executable: %d, %v", code, err)
	}
	for _, words := range []string{why, fmt.Sprint(err)} {
		for _, command := range []string{"flai check", "flai stream sync"} {
			if strings.Contains(words, command) {
				t.Errorf("the words give %q to type: %s", command, words)
			}
		}
	}
}

// agentContainerRuns has the lab's pass find the story's agent run running,
// a process that sleeps standing in for its container, as flai serve records
// an agent it started.
func (lab *verifyLab) agentContainerRuns() {
	lab.t.Helper()
	lab.pass.o.Dir = Dir(lab.t.TempDir())
	agent := exec.Command("sleep", "30")
	Detach(agent)
	if err := agent.Start(); err != nil {
		lab.t.Skipf("no sleep to stand in for the agent: %v", err)
	}
	lab.t.Cleanup(func() { _ = agent.Process.Kill(); _ = agent.Wait() })
	pid := agent.Process.Pid
	lab.pass.o.Dir.updateAgent(lab.pass.e.Root, func(s *AgentState) {
		s.put(&AgentRun{Story: lab.story, Agent: "builder-" + lab.story, PID: pid, Start: Started(pid), Started: time.Now().UTC().Format(time.RFC3339)})
	})
	if got, err := lab.pass.storyContainer(lab.story, lab.worktree); err != nil || got != "its agent's" {
		lab.t.Fatalf("the story's container: %q %v, want its agent's", got, err)
	}
}

// S-1057 criteria 1 and 3: a rebase and resolve job of a container story
// puts the git pointers the container changed right before its sync, its log
// saying, within the rebase step, what each named and what flai serve wrote,
// and goes on to the close-out. The request puts them right too, so the job
// is run here as flai serve starts it, after the request. Before S-1057 the
// job refused and named git worktree repair.
func TestAContainerResolvePutsItsGitPointersRightBeforeItsSync(t *testing.T) {
	t.Parallel()
	lab, fake := newContainerResolveLab(t)
	dotGit := filepath.Join(lab.worktree, ".git")
	commondir := filepath.Join(lab.pass.e.Root, ".git", "worktrees", lab.story, "commondir")
	evilGit, evilCommon := "gitdir: "+filepath.Join(lab.worktree, "evil.git"), filepath.Join(lab.worktree, "evil-common")
	writeText(t, dotGit, evilGit+"\n")
	writeText(t, commondir, evilCommon+"\n")
	atSync := errors.New("the sync did not run")
	fake.answer = func(argv []string, _ io.Writer) int {
		if strings.Join(argv, " ") == syncArgv(lab.story) {
			atSync = gitPointers(lab.pass.e.Root, lab.story, lab.worktree)
		}
		return 0
	}
	closedOut := false
	r := newResolveJob(lab.pass, lab.story, lab.story+"-1", lab.worktree, "", true, func(context.Context, io.Writer) (int, error) {
		closedOut = true
		return 0, nil
	})
	var out strings.Builder
	if code, err := r.run(context.Background(), &out); code != 0 || err != nil {
		t.Fatalf("the job: %d %v\n%s", code, err, out.String())
	}
	if atSync != nil {
		t.Errorf("the pointers at the sync: %v", atSync)
	}
	if !r.rebased || !closedOut {
		t.Errorf("the job did not go on: rebased %v, closed out %v", r.rebased, closedOut)
	}
	log := out.String()
	fixes := fmt.Sprintf("resolve: %s named %q; flai serve wrote %q\nresolve: %s named %q; flai serve wrote %q\n",
		dotGit, evilGit, "gitdir: "+filepath.Join(lab.pass.e.Root, ".git", "worktrees", lab.story), commondir, evilCommon, "../..")
	started, at, ended := strings.Index(log, " step started rebase\n"), strings.Index(log, fixes), strings.Index(log, " step ended passed rebase\n")
	if started < 0 || at < started || ended < at {
		t.Errorf("the job's log does not say %q within its rebase step:\n%s", fixes, log)
	}
	if calls := fake.ran(); len(calls) != 1 || strings.Join(calls[0].argv, " ") != syncArgv(lab.story) {
		t.Errorf("the job ran %q, want only its sync", argvs(calls))
	}
	if err := gitPointers(lab.pass.e.Root, lab.story, lab.worktree); err != nil {
		t.Errorf("the pointers after the job: %v", err)
	}
	if got := readText(t, commondir); got != "../..\n" {
		t.Errorf("the commondir after the job: %q", got)
	}
}

// S-1057 criterion 2: while the story's agent's container runs, a rebase and
// resolve job puts no pointer right, as the container can write it again: it
// ends before its sync in words that say a container of the story runs and
// that it can be asked again once it stopped, with no command, and nothing
// is written.
func TestAContainerResolveRefusesToPutGitPointersRightWhileTheAgentsContainerRuns(t *testing.T) {
	t.Parallel()
	lab, fake := newContainerResolveLab(t)
	lab.agentContainerRuns()
	evil := "gitdir: " + filepath.Join(lab.worktree, "evil.git") + "\n"
	lab.write(".git", evil)
	r := newResolveJob(lab.pass, lab.story, lab.story+"-1", lab.worktree, "", true, func(context.Context, io.Writer) (int, error) {
		t.Error("the close-out ran")
		return 0, nil
	})
	var out strings.Builder
	code, err := r.rebase(context.Background(), &out)
	if code != -1 || err == nil {
		t.Fatalf("the rebase: %d %v", code, err)
	}
	for _, want := range []string{"a container of " + lab.story + " is running, its agent's", "cannot put its git pointers right", "ask again once it has stopped"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the refusal lacks %q: %v", want, err)
		}
	}
	if strings.Contains(err.Error(), "git worktree repair") {
		t.Errorf("the refusal names a command: %v", err)
	}
	if strings.Contains(out.String(), "flai serve wrote") {
		t.Errorf("the job's log says a pointer was written: %q", out.String())
	}
	if got := readText(t, filepath.Join(lab.worktree, ".git")); got != evil {
		t.Errorf("the worktree's .git was written while the container ran: %q", got)
	}
	if calls := fake.ran(); len(calls) != 0 {
		t.Errorf("a refused job ran %q", argvs(calls))
	}
}

// S-1057 criterion 4: a pointer that changes during a container story's
// rebase and resolve, after the job put the pointers right before its sync,
// is still refused before the job aborts the rebase the sync left waiting: the
// rebase waits, saying why in words that name no command, and the host runs
// no git through the pointer nor puts it right during the job.
func TestAPointerChangedDuringAResolvesSyncIsStillRefused(t *testing.T) {
	t.Parallel()
	lab, fake := newContainerResolveLab(t)
	git := lab.pass.o.Git.(*resolveGit)
	git.conflicts = []string{"flai/cmd/a.go"}
	commondir := filepath.Join(lab.pass.e.Root, ".git", "worktrees", lab.story, "commondir")
	writeText(t, commondir, filepath.Join(lab.worktree, "evil-common")+"\n")
	evil := "gitdir: " + filepath.Join(lab.worktree, "evil.git") + "\n"
	stopped := stoppedSync(lab)
	fake.answer = func(argv []string, out io.Writer) int {
		if strings.Join(argv, " ") == syncArgv(lab.story) {
			_ = os.WriteFile(filepath.Join(lab.worktree, ".git"), []byte(evil), 0o644)
		}
		return stopped(argv, out)
	}
	r := newResolveJob(lab.pass, lab.story, lab.story+"-1", lab.worktree, "", true, func(context.Context, io.Writer) (int, error) {
		t.Error("the close-out ran")
		return 0, nil
	})
	var out strings.Builder
	code, err := r.rebase(context.Background(), &out)
	if code != 1 || err != nil {
		t.Fatalf("the rebase: %d %v\n%s", code, err, out.String())
	}
	if got := readText(t, commondir); got != "../..\n" {
		t.Errorf("the commondir was not put right before the sync: %q", got)
	}
	for _, want := range []string{"only " + lab.story + "'s container could have changed it during the job", "the next close-out or rebase and resolve of " + lab.story + " puts it right"} {
		if !strings.Contains(r.waits, want) {
			t.Errorf("why the rebase waits lacks %q: %q", want, r.waits)
		}
	}
	if !strings.Contains(out.String(), "resolve: the rebase was not aborted: ") || strings.Contains(out.String(), "git worktree repair") {
		t.Errorf("the job's log:\n%s", out.String())
	}
	if git.aborted() || len(r.conflicts) != 0 {
		t.Errorf("the host ran git through the changed pointer: aborted %v, conflicts read %q", git.aborted(), r.conflicts)
	}
	if _, err := os.Stat(filepath.Join(lab.worktree, "rebase-merge")); err != nil {
		t.Errorf("the rebase does not wait in the worktree: %v", err)
	}
	if got := readText(t, filepath.Join(lab.worktree, ".git")); got != evil {
		t.Errorf("the job put the pointer right during the job: %q", got)
	}
}
