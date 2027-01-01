package serve

import (
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/actions"
	"github.com/bytepunx/system-flow/flai/internal/closeout"
	"github.com/bytepunx/system-flow/flai/internal/hostapi"
	"github.com/bytepunx/system-flow/flai/internal/kluster"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/metrics"
	"github.com/bytepunx/system-flow/flai/internal/sendback"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
	"github.com/bytepunx/system-flow/flai/internal/verify"
	"github.com/bytepunx/system-flow/flai/internal/workflow"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// statesFlow is a board with two states after review that run something on
// entry: integration, which runs the behavior and smoke suites and the
// cluster's deploy and sends a story back to in-progress, and staging, which
// runs every suite and has no send-back transition; review runs nothing.
const statesFlow = `---
title: Board
updated: 2026-11-18
status: active
states:
  - {name: backlog, kind: queue, initial: true, order: true}
  - {name: ready, kind: queue, order: true, limit: true}
  - {name: in-progress, kind: active, limit: true}
  - {name: review, kind: waiting, limit: true}
  - {name: integration, kind: waiting, runs: {suites: [behavior, smoke], kluster: [deploy]}}
  - {name: staging, kind: waiting, runs: {suites: all}}
  - {name: done, kind: accepted}
transitions:
  - {from: backlog, to: ready}
  - {from: ready, to: in-progress, effects: [pull]}
  - {from: in-progress, to: review}
  - {from: review, to: integration}
  - {from: integration, to: staging}
  - {from: staging, to: done, types: [epic, story], by: [acceptance], effects: [accept]}
  - {from: [in-progress, review, integration, staging], to: done, types: [task]}
  - {from: review, to: in-progress, effects: [send-back]}
  - {from: integration, to: in-progress, effects: [send-back]}
---
`

// The states of statesFlow that run something.
const (
	integration = "integration"
	staging     = "staging"
)

// newStateLab is a verify lab on statesFlow whose story is in review, whose
// jobs' processes a fake runner records rather than runs, with this flai at
// hostFlai and resolveGit as its git, and whose pass looks for state jobs at
// every look.
func newStateLab(t *testing.T) (*verifyLab, *fakeCloseOut, *resolveGit) {
	t.Helper()
	return newStateLabOn(t, statesFlow)
}

// newStateLabOn is newStateLab on the board flow.
func newStateLabOn(t *testing.T, flow string) (*verifyLab, *fakeCloseOut, *resolveGit) {
	t.Helper()
	lab := newVerifyLab(t, false)
	w, problem := workflow.Parse("design/workflows/board.md", flow)
	if problem != nil {
		t.Fatalf("the board: %v", problem)
	}
	lab.repo.Workflow, lab.pass.o.Workflow = &w, &w
	lab.toReview()
	fake, git := &fakeCloseOut{}, &resolveGit{}
	lab.pass.run, lab.pass.o.Git, lab.pass.stateEvery = fake.run, git, 0
	lab.pass.exe = func() (string, error) { return hostFlai, nil }
	return lab, fake, git
}

// lookAndTake runs one turn of each of the pass's loops, the looks at the
// project and then the requests, those the looks wrote among them.
func (lab *verifyLab) lookAndTake() {
	lab.pass.look(context.Background())
	lab.pass.takeRequests(context.Background())
}

// lookOnce runs one turn of each of the pass's loops and waits for the jobs
// they started.
func (lab *verifyLab) lookOnce() {
	lab.lookAndTake()
	lab.wg.Wait()
}

// moveAt moves the lab's story to to at at, as by moves it.
func (lab *verifyLab) moveAt(to, by string, at time.Time) {
	lab.t.Helper()
	st, err := lab.repo.Get(lab.story)
	if err != nil {
		lab.t.Fatal(err)
	}
	if _, err := lab.repo.Transition(st, to, by, "the test moves it", at); err != nil {
		lab.t.Fatal(err)
	}
}

// stateJob is the story's last state job, and whether it has had one.
func (lab *verifyLab) stateJob() (closeout.Job, bool) {
	lab.t.Helper()
	j, ok, err := closeout.ReadStateJob(lab.repo.CacheDir(), lab.story)
	if err != nil {
		lab.t.Fatal(err)
	}
	return j, ok
}

// entered is when the lab's story entered its state.
func (lab *verifyLab) entered() time.Time {
	lab.t.Helper()
	st, err := lab.repo.Get(lab.story)
	if err != nil {
		lab.t.Fatal(err)
	}
	return st.EnteredAt().UTC()
}

// stateJournal is the state job's entries journaled so far.
func (lab *verifyLab) stateJournal() []hostapi.Entry {
	lab.mu.Lock()
	defer lab.mu.Unlock()
	var out []hostapi.Entry
	for _, e := range lab.entries {
		if e.Action == closeOutAction && e.Method == stateMethod {
			out = append(out, e)
		}
	}
	return out
}

// outcomes are a state job's steps as label:outcome.
func outcomes(j closeout.Job) []string {
	var out []string
	for _, s := range j.StateSteps {
		out = append(out, s.Label()+":"+s.Outcome)
	}
	return out
}

// suiteArgv is this flai's verify of story limited to suite, as a state job
// runs it.
func suiteArgv(story, suite string) string {
	return hostFlai + " verify " + story + " --all --suite " + suite
}

// passing answers the job's sync by rebasing the worktree's head to head-r
// and every verify by passing.
func passing(lab *verifyLab) func(argv []string, out io.Writer) int {
	return func(argv []string, out io.Writer) int {
		if strings.Join(argv, " ") == syncArgv(lab.story) {
			_, _ = io.WriteString(out, "rebased story/"+lab.story+" onto main\n")
			_ = os.WriteFile(filepath.Join(lab.worktree, "HEAD"), []byte("head-r\n"), 0o644)
		}
		return 0
	}
}

// S-0810 criteria 1 and 2: a story entering a state whose runs name suites
// and a cluster step gets one job for the entry, which rebases its branch,
// then runs flai verify limited to each suite in its worktree with its
// progress written, and records each step as it starts and ends, the cluster
// step skipped with its reason, the project having no kluster: block; a job
// that passes leaves the story in the
// state with nothing sent back, its output and progress lines in its own log,
// journaled apart from the close-outs, and the story's last job as the
// dashboard reads it. A later look runs nothing for the same entry. Before
// S-0810 nothing ran on entering a state.
func TestAStateJobThatPassesLeavesTheStoryInTheState(t *testing.T) {
	t.Parallel()
	lab, fake, _ := newStateLab(t)
	fake.answer = passing(lab)
	lab.moveStory(integration)
	entry := lab.entered()
	lab.lookOnce()
	want := []string{syncArgv(lab.story), suiteArgv(lab.story, "behavior"), suiteArgv(lab.story, "smoke")}
	got := argvs(fake.ran())
	if len(got) != 3 || strings.Join(got[0], " ") != want[0] || strings.Join(got[1], " ") != want[1] || strings.Join(got[2], " ") != want[2] {
		t.Fatalf("the job ran %q, want %q", got, want)
	}
	for _, c := range fake.ran() {
		if c.dir != lab.worktree || !envHas(c.env, closeout.ProgressEnv+"=1") || !envHas(c.env, "FLAI_AGENT="+storygit.SentBackAuthor) {
			t.Errorf("%q ran in %s with %q, want the worktree, %s=1, and flai", c.argv, c.dir, gitEnvSaid(c.env), closeout.ProgressEnv)
		}
	}
	job, ok := lab.stateJob()
	wantSteps := []string{"rebase:passed", "suite behavior:passed", "suite smoke:passed", "kluster deploy:skipped"}
	if !ok || job.Kind != closeout.KindState || job.State != integration || !job.Entry.Equal(entry) || job.Running() || job.Verdict != closeout.VerdictPassed ||
		job.Outcome != closeout.OutcomeStayedInState || job.Thread != "" || job.Commit != "head-r" || !slices.Equal(outcomes(job), wantSteps) {
		t.Fatalf("the state job: %+v, steps %v; want %v", job, outcomes(job), wantSteps)
	}
	for _, s := range job.StateSteps[:3] {
		if s.Started.IsZero() || s.Ended.Before(s.Started) || s.Reason == "" {
			t.Errorf("step %s was not recorded as it started and ended: %+v", s.Label(), s)
		}
	}
	if deploy := job.StateSteps[3]; !deploy.Started.IsZero() || !strings.Contains(deploy.Reason, "no kluster: block") {
		t.Errorf("the cluster step is not skipped with its reason: %+v", deploy)
	}
	if status, by := lab.status(); status != integration || by != "agent-"+lab.story {
		t.Errorf("the story is %s, last moved by %s; want it left in %s", status, by, integration)
	}
	if th := lab.threadsOn(); len(th) != 0 {
		t.Errorf("nothing sent back, yet threads: %+v", th)
	}
	log, err := os.ReadFile(closeout.File(closeout.Dir(lab.repo.CacheDir()), lab.story, closeout.StateLogSuffix))
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"state: " + lab.story + " ", " step started rebase\n", "rebased story/" + lab.story + " onto main\n", " step ended passed rebase\n",
		" step started suite behavior\n", " step ended passed suite smoke\n", " step ended skipped kluster deploy\n"} {
		if !strings.Contains(string(log), s) {
			t.Errorf("the job's log lacks %q:\n%s", s, log)
		}
	}
	if st, ok, err := closeout.Status(lab.repo.CacheDir(), lab.story); err != nil || !ok || st.ID != job.ID || st.Log != closeout.JobLogPath(lab.repo.CacheDir(), job) || len(st.Steps) != 4 {
		t.Errorf("the story's last job as the dashboard reads it: %+v %v %v", st, ok, err)
	}
	if entries := lab.stateJournal(); len(entries) != 2 || entries[0].Outcome != "started" || entries[1].Outcome != "done" || !strings.HasSuffix(entries[1].Detail, "; "+closeout.OutcomeStayedInState) {
		t.Errorf("the state job's journal: %+v", entries)
	}
	if n := len(lab.journal()); n != 0 {
		t.Errorf("a state job is not journaled as a close-out flai stats counts: %d entries", n)
	}
	if n := len(lab.verified()); n != 0 {
		t.Errorf("a state job announced %d verified events, which a close-out's asker waits for", n)
	}

	lab.lookOnce()
	if n := len(fake.ran()); n != 3 {
		t.Errorf("the same entry ran again: %d calls", n)
	}
}

// S-0810 criterion 2: a rebase that stops on conflicts is aborted, the
// suites after it are skipped, and the story is sent back by flai along the
// state's send-back transition, with the send back's thread naming the
// state, the paths, and the job's log, which flai serve starts its agent on.
func TestAStateJobWhoseRebaseConflictsSendsTheStoryBack(t *testing.T) {
	t.Parallel()
	lab, fake, git := newStateLab(t)
	git.conflicts = []string{"flai/cmd/a.go", "docs/b.md"}
	fake.answer = func(argv []string, out io.Writer) int {
		if strings.Join(argv, " ") == syncArgv(lab.story) {
			_, _ = io.WriteString(out, "flai stream sync: the rebase stopped on conflicts\n")
			_ = os.MkdirAll(filepath.Join(lab.worktree, "rebase-merge"), 0o755)
			return 1
		}
		return 0
	}
	lab.moveStory(integration)
	lab.lookOnce()
	if got := argvs(fake.ran()); len(got) != 1 {
		t.Errorf("a suite ran after the conflicts: %q", got)
	}
	if !git.aborted() {
		t.Error("the rebase was not aborted")
	}
	job, _ := lab.stateJob()
	wantSteps := []string{"rebase:failed", "suite behavior:skipped", "suite smoke:skipped", "kluster deploy:skipped"}
	if job.Verdict != closeout.VerdictStopped || job.StoppedAt != closeout.StepRebase || job.Outcome != closeout.OutcomeSentBack || job.Thread == "" ||
		!slices.Equal(job.Conflicts, git.conflicts) || !slices.Equal(outcomes(job), wantSteps) || !strings.Contains(job.StateSteps[1].Reason, "rebase failed before it") {
		t.Errorf("the state job: %+v, steps %v; want %v", job, outcomes(job), wantSteps)
	}
	if status, by := lab.status(); status != workitem.InProgress || by != storygit.SentBackAuthor {
		t.Errorf("the story is %s, last moved by %s; want it sent back to in-progress by %s", status, by, storygit.SentBackAuthor)
	}
	ths := lab.threadsOn()
	if len(ths) != 1 || ths[0].ID != job.Thread || ths[0].Opener() != storygit.SentBackAuthor ||
		ths[0].Title != sendback.StateJobTitle(lab.story, integration, "the rebase stopped on conflicts in flai/cmd/a.go, docs/b.md") {
		t.Fatalf("the send back's thread: %+v", ths)
	}
	text := ths[0].Entries()[0].Text
	for _, s := range []string{integration, "`flai/cmd/a.go`", "`docs/b.md`", "flai stream sync " + lab.story, closeout.StateLogSuffix, "The move of " + lab.story + " back to review resolves this thread", "once " + lab.story + " is in " + integration + " again"} {
		if !strings.Contains(text, s) {
			t.Errorf("the thread's text lacks %q:\n%s", s, text)
		}
	}
	rebaseActionOnEntry(t, ths[0].Entries()[0], lab.story, "run `flai stream sync "+lab.story+"`", "`flai verify "+lab.story+" --job`")
	started := false
	for _, th := range acceptSentBackThreads(lab.repo) {
		started = started || th.ID == job.Thread
	}
	if !started {
		t.Error("flai serve does not start the story's agent on the send back's thread")
	}
}

// S-1043 criterion 3 (row B60): a state job whose story has no worktree
// stops at its rebase and sends the story back, the thread's words keeping
// flai stream open for the story's agent, and its entry carrying the
// operator's Open the narrative before Rebase and resolve.
func TestStateJobRebaseWithNoWorktreeCarriesOpenTheNarrative(t *testing.T) {
	t.Parallel()
	lab, fake, _ := newStateLab(t)
	if err := os.RemoveAll(lab.worktree); err != nil {
		t.Fatal(err)
	}
	lab.moveStory(integration)
	lab.lookOnce()
	if got := argvs(fake.ran()); len(got) != 0 {
		t.Errorf("the job ran %q with no worktree", got)
	}
	job, _ := lab.stateJob()
	if job.StoppedAt != closeout.StepRebase || job.Outcome != closeout.OutcomeSentBack || len(job.StateSteps) == 0 ||
		!strings.Contains(job.StateSteps[0].Reason, "flai stream open "+lab.story) {
		t.Fatalf("the state job: %+v, steps %v; want it stopped at its rebase naming flai stream open", job, outcomes(job))
	}
	ths := lab.threadsOn()
	if len(ths) != 1 || ths[0].ID != job.Thread {
		t.Fatalf("the send back's thread: %+v", ths)
	}
	e := ths[0].Entries()[0]
	if !strings.Contains(e.Text, "has no worktree") || !strings.Contains(e.Text, "flai stream open "+lab.story) {
		t.Errorf("the thread's words lose the agent's command:\n%s", e.Text)
	}
	want := []actions.Action{actions.OpenNarrative(lab.story), actions.RebaseAndResolve(lab.story)}
	if !reflect.DeepEqual(e.Actions, want) {
		t.Errorf("the send back's entry carries %+v, want %+v", e.Actions, want)
	}
}

// S-0810 criterion 2: a suite that fails skips the suites after it and sends
// the story back, with the thread quoting the last lines it printed, but its
// progress lines, and naming the job's log. So does the integration suite,
// where a test that needs real git first runs in this repository, so that the
// thread names the failing test (S-1085).
func TestAStateJobWhoseSuiteFailsSendsTheStoryBack(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ suite, tier, finding string }{
		{"behavior", "go-test", "x_test.go:12: the answer is not 42"},
		{"integration", "integration", "internal/taskdone/commit_test.go:12 TestRealGit: the merge left no commit"},
	} {
		t.Run(tc.suite, func(t *testing.T) {
			t.Parallel()
			stateSuiteFails(t, tc.suite, tc.tier, tc.finding)
		})
	}
}

// stateSuiteFails enters a story into a state that runs suite and then smoke,
// fails suite's tier with finding, and checks that the story is sent back with
// a thread that quotes it.
func stateSuiteFails(t *testing.T, suite, tier, finding string) {
	t.Helper()
	lab, fake, _ := newStateLabOn(t, strings.Replace(statesFlow, "suites: [behavior, smoke]", "suites: ["+suite+", smoke]", 1))
	pass := passing(lab)
	fake.answer = func(argv []string, out io.Writer) int {
		if strings.Join(argv, " ") == suiteArgv(lab.story, suite) {
			_, _ = io.WriteString(out, "verify: "+lab.story+" 2026-11-18T10:00:00Z tier started "+tier+"\n"+
				"failed tier "+tier+" (3s)\n    "+finding+"\n"+
				"verify: "+lab.story+" stopped at "+tier+" (exit 1)\n")
			return 1
		}
		return pass(argv, out)
	}
	lab.moveStory(integration)
	lab.lookOnce()
	job, _ := lab.stateJob()
	wantSteps := []string{"rebase:passed", "suite " + suite + ":failed", "suite smoke:skipped", "kluster deploy:skipped"}
	if job.StoppedAt != "suite "+suite || job.Outcome != closeout.OutcomeSentBack || !slices.Equal(outcomes(job), wantSteps) ||
		!strings.Contains(job.StateSteps[1].Reason, "exited 1: `verify: "+lab.story+" stopped at "+tier+" (exit 1)`") {
		t.Errorf("the state job: %+v, steps %v; want %v", job, outcomes(job), wantSteps)
	}
	if got := argvs(fake.ran()); len(got) != 2 {
		t.Errorf("the job ran %q; want the sync and the failing suite alone", got)
	}
	if status, by := lab.status(); status != workitem.InProgress || by != storygit.SentBackAuthor {
		t.Errorf("the story is %s, last moved by %s; want it sent back", status, by)
	}
	ths := lab.threadsOn()
	if len(ths) != 1 || ths[0].Title != sendback.StateJobTitle(lab.story, integration, "suite "+suite+" failed") {
		t.Fatalf("the send back's thread: %+v", ths)
	}
	text := ths[0].Entries()[0].Text
	for _, s := range []string{finding, "stopped at its step suite " + suite, closeout.StateLogSuffix} {
		if !strings.Contains(text, s) {
			t.Errorf("the thread's text lacks %q:\n%s", s, text)
		}
	}
	if strings.Contains(text, "tier started "+tier) {
		t.Errorf("the thread quotes a progress line:\n%s", text)
	}
	rebaseActionOnEntry(t, ths[0].Entries()[0], lab.story, "fix what failed", "`flai verify "+lab.story+" --job`")
}

// S-0810 criterion 1: a second entry into the state, after the story left
// it, runs the job again, keyed by the new entry.
func TestAStateJobRunsAgainOnALaterEntry(t *testing.T) {
	t.Parallel()
	lab, fake, _ := newStateLab(t)
	fake.answer = passing(lab)
	at := time.Now().Add(time.Minute)
	lab.moveAt(integration, "agent-"+lab.story, at)
	lab.lookOnce()
	first, _ := lab.stateJob()
	lab.moveAt(workitem.InProgress, "alex", at.Add(time.Minute))
	lab.moveAt(workitem.Review, "agent-"+lab.story, at.Add(2*time.Minute))
	lab.lookOnce()
	if n := len(fake.ran()); n != 3 {
		t.Fatalf("a state with no runs ran something: %d calls", n)
	}
	lab.moveAt(integration, "agent-"+lab.story, at.Add(3*time.Minute))
	lab.lookOnce()
	second, _ := lab.stateJob()
	if n := len(fake.ran()); n != 6 {
		t.Errorf("the second entry ran %d calls in all, want 6", n)
	}
	if second.Entry.Equal(first.Entry) || !second.Entry.Equal(at.Add(3*time.Minute).UTC().Truncate(time.Second)) || second.Verdict != closeout.VerdictPassed {
		t.Errorf("the second entry's job %+v, the first's %+v", second, first)
	}
}

// S-0810 criterion 2: a story that left the state while its job ran is left
// where it is when the job fails, with nothing sent back and the job's
// reason saying so.
func TestAStateJobLeavesAStoryThatLeftTheStateAsItIs(t *testing.T) {
	t.Parallel()
	lab, fake, _ := newStateLab(t)
	pass := passing(lab)
	fake.answer = func(argv []string, out io.Writer) int {
		if strings.Join(argv, " ") == suiteArgv(lab.story, "behavior") {
			st, err := lab.repo.Get(lab.story)
			if err == nil {
				_, err = lab.repo.Transition(st, workitem.InProgress, "alex", "the test moves it", time.Now().Add(time.Minute))
			}
			if err != nil {
				t.Error(err)
			}
			return 1
		}
		return pass(argv, out)
	}
	lab.moveStory(integration)
	lab.lookOnce()
	job, _ := lab.stateJob()
	if job.Outcome != closeout.OutcomeNotSentBack || job.Thread != "" || !strings.Contains(job.Reason, "flai left it as it is") {
		t.Errorf("the state job: %+v", job)
	}
	if status, by := lab.status(); status != workitem.InProgress || by != "alex" {
		t.Errorf("the story is %s, last moved by %s; want it where alex put it", status, by)
	}
	if th := lab.threadsOn(); len(th) != 0 {
		t.Errorf("a story that left the state got a send back's thread: %+v", th)
	}
}

// S-0810: a state job flai serve's restart left running is ended
// interrupted with nothing sent back and no verified event, and its entry
// runs again.
func TestAnInterruptedStateJobSendsNothingBackAndRunsAgain(t *testing.T) {
	t.Parallel()
	lab, fake, _ := newStateLab(t)
	fake.answer = passing(lab)
	lab.moveStory(integration)
	dir := closeout.Dir(lab.repo.CacheDir())
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	left := closeout.Job{ID: lab.story + "-20261118T080000Z", Story: lab.story, Kind: closeout.KindState, By: storygit.SentBackAuthor, Started: time.Now().Add(-time.Hour).UTC(),
		State: integration, Entry: lab.entered(), StateSteps: []closeout.StateStep{{Kind: closeout.StateStepRebase, Name: closeout.StepRebase, Started: time.Now().Add(-time.Hour).UTC()}}}
	if err := closeout.WriteJob(dir, left); err != nil {
		t.Fatal(err)
	}
	lab.lookOnce()
	entries := lab.stateJournal()
	if len(entries) < 1 || entries[0].Verdict != closeout.VerdictInterrupted || !strings.Contains(entries[0].Detail, left.ID) {
		t.Errorf("the interrupted state job's journal: %+v", entries)
	}
	if status, _ := lab.status(); status != integration {
		t.Errorf("the story is %s; want it left in %s", status, integration)
	}
	if th := lab.threadsOn(); len(th) != 0 {
		t.Errorf("an interrupted state job sent the story back: %+v", th)
	}
	if n := len(lab.verified()); n != 0 {
		t.Errorf("an interrupted state job announced %d verified events", n)
	}
	if job, _ := lab.stateJob(); job.ID == left.ID || job.Verdict != closeout.VerdictPassed || len(fake.ran()) != 3 {
		t.Errorf("the interrupted entry did not run again: %+v, %d calls", job, len(fake.ran()))
	}
}

// S-0810: a state with no runs starts nothing and records nothing.
func TestAStateWithNoRunsStartsNothing(t *testing.T) {
	t.Parallel()
	lab, fake, _ := newStateLab(t)
	lab.lookOnce()
	if _, ok := lab.stateJob(); ok || len(fake.ran()) != 0 {
		t.Errorf("review, which runs nothing, started a job: %d calls", len(fake.ran()))
	}
}

// S-0810 criterion 2: a state that runs every suite runs flai verify with no
// suite named, and with no send-back transition records the failure and
// moves nothing.
func TestAStateJobWithNoSendBackTransitionMovesNothing(t *testing.T) {
	t.Parallel()
	lab, fake, _ := newStateLab(t)
	pass := passing(lab)
	every := hostFlai + " verify " + lab.story + " --all"
	fake.answer = func(argv []string, out io.Writer) int {
		if strings.Join(argv, " ") == every {
			return 1
		}
		return pass(argv, out)
	}
	at := time.Now().Add(time.Minute)
	lab.moveAt(integration, "agent-"+lab.story, at)
	lab.lookOnce()
	lab.moveAt(staging, "alex", at.Add(time.Minute))
	lab.lookOnce()
	job, _ := lab.stateJob()
	if job.State != staging || job.StoppedAt != "every suite" || job.Outcome != closeout.OutcomeNotSentBack || job.Thread != "" ||
		!strings.Contains(job.Reason, "no send-back transition out of "+staging) {
		t.Errorf("the state job: %+v", job)
	}
	if got := argvs(fake.ran()); len(got) != 5 || strings.Join(got[4], " ") != every {
		t.Errorf("the job ran %q; want every suite last", got)
	}
	if status, by := lab.status(); status != staging || by != "alex" {
		t.Errorf("the story is %s, last moved by %s; want it left in %s", status, by, staging)
	}
	if th := lab.threadsOn(); len(th) != 0 {
		t.Errorf("a state with no send-back transition opened a thread: %+v", th)
	}
}

// S-0810 criterion 5: on the baseline, a story entering review, whose runs
// name only the cluster's steps, in a project with no cluster, gets its entry
// recorded with every step skipped and why: nothing is rebased, nothing runs,
// nothing is journaled or sent back, and the story's last job, as the
// dashboard reads it, is not this record.
func TestTheBaselinesReviewRebasesNothingAndSendsNothingBack(t *testing.T) {
	t.Parallel()
	lab, fake, git := newResolveLab(t)
	lab.pass.stateEvery = 0
	lab.lookOnce()
	job, ok := lab.stateJob()
	wantSteps := []string{"rebase:skipped", "kluster deploy:skipped", "kluster checks:skipped"}
	if !ok || job.State != workitem.Review || job.Verdict != closeout.VerdictPassed || job.Outcome != closeout.OutcomeStayedInState || !slices.Equal(outcomes(job), wantSteps) {
		t.Fatalf("the baseline's review job: %+v, steps %v; want %v", job, outcomes(job), wantSteps)
	}
	for _, s := range job.StateSteps {
		if s.Reason == "" || !s.Started.IsZero() {
			t.Errorf("step %s is not skipped with its reason: %+v", s.Label(), s)
		}
	}
	if got := argvs(fake.ran()); len(got) != 0 || git.aborted() {
		t.Errorf("the baseline's review ran %q", got)
	}
	if status, by := lab.status(); status != workitem.Review || by != "agent-"+lab.story {
		t.Errorf("the story is %s, last moved by %s; want it left in review", status, by)
	}
	if th := lab.threadsOn(); len(th) != 0 || len(lab.stateJournal()) != 0 {
		t.Errorf("the baseline's review opened threads %+v or journaled %+v", th, lab.stateJournal())
	}
	if _, ok, err := closeout.Status(lab.repo.CacheDir(), lab.story); ok || err != nil {
		t.Errorf("a state job that ran nothing stands as the story's last job: %v %v", ok, err)
	}
}

// S-0910 criterion 1 (I-0421, ADR-0355): a state job that runs something
// tells the dashboard once, with the notification resolve at step state, as
// soon as it is recorded, so that an open review page reads it; a job whose
// steps all skip tells nothing. Before S-0910 a state job told nothing, and
// the page showed it only after a reload.
func TestAStateJobTellsTheDashboardOnceItIsRecorded(t *testing.T) {
	t.Parallel()
	lab, fake, _ := newStateLab(t)
	fake.answer = passing(lab)
	tells := &resolveTells{}
	var (
		mu       sync.Mutex
		recorded []bool
	)
	lab.pass.notify = func(method string, params any) bool {
		j, ok, err := closeout.ReadStateJob(lab.repo.CacheDir(), lab.story)
		mu.Lock()
		recorded = append(recorded, err == nil && ok && j.Running())
		mu.Unlock()
		return tells.notify(method, params)
	}
	lab.moveStory(integration)
	lab.lookOnce()
	want := map[string]string{"project": "t", "story": lab.story, "step": resolveState}
	if notes := tells.all(); len(notes) != 1 || !maps.Equal(notes[0], want) {
		t.Fatalf("the state job told %v; want %v once", notes, want)
	}
	mu.Lock()
	told := slices.Clone(recorded)
	mu.Unlock()
	if len(told) != 1 || !told[0] {
		t.Errorf("the state job told the dashboard before it was recorded running: %v", told)
	}
	lab.lookOnce()
	if n := len(tells.all()); n != 1 {
		t.Errorf("a later look at the same entry told the dashboard again: %d notifications", n)
	}

	idle, _, _ := newResolveLab(t)
	idle.pass.stateEvery = 0
	none := &resolveTells{}
	idle.pass.notify = none.notify
	idle.lookOnce()
	if _, ok := idle.stateJob(); !ok {
		t.Fatal("the baseline's review recorded no state job")
	}
	if notes := none.all(); len(notes) != 0 {
		t.Errorf("a state job that runs nothing told the dashboard %v", notes)
	}
}

// S-0810: a close-out asked for while a state job of the story runs is
// refused, naming the job and its log, rather than started beside it in the
// same worktree.
func TestACloseOutWhileAStateJobRunsIsRefused(t *testing.T) {
	t.Parallel()
	lab, fake, _ := newStateLab(t)
	hold := make(chan struct{})
	pass := passing(lab)
	fake.answer = func(argv []string, out io.Writer) int {
		if strings.Join(argv, " ") == suiteArgv(lab.story, "behavior") {
			<-hold
		}
		return pass(argv, out)
	}
	lab.moveStory(integration)
	lab.pass.lookStates(context.Background())
	waitFor(t, "the first suite runs", func() bool { return len(fake.ran()) == 2 })
	lab.waiting(closeout.RequestSuffix, "")
	lab.pass.takeRequests(context.Background())
	close(hold)
	lab.wg.Wait()
	a := lab.answered()
	if !a.Refused() || a.Job != "" || !strings.Contains(a.Reason, "entry into "+integration+" runs") || !strings.Contains(a.Reason, closeout.StateLogSuffix) {
		t.Errorf("the answer: %+v", a)
	}
	if n := len(fake.ran()); n != 3 {
		t.Errorf("a close-out ran beside the state job: %d calls", n)
	}
}

// S-1105: no state job of a story starts while a close-out asked for it is
// being answered, its request taken and its job not yet recorded, nor while
// that job runs, though the looks and the requests have loops of their own;
// the entry gets its job at the look after.
func TestNoStateJobStartsBesideARequestedJob(t *testing.T) {
	t.Parallel()
	lab, fake, _ := newStateLab(t)
	answering, answer, hold := make(chan struct{}), make(chan struct{}), make(chan struct{})
	lab.pass.recorded = func(*workitem.Repo, string, string, bool) (verify.Report, bool, error) {
		close(answering)
		<-answer
		return verify.Report{}, false, nil
	}
	pass, closingOut := passing(lab), make(chan struct{})
	fake.answer = func(argv []string, out io.Writer) int {
		if slices.Equal(argv, []string{hostFlai, "verify", lab.story, "--record-issues"}) {
			close(closingOut)
			<-hold
		}
		return pass(argv, out)
	}
	ctx := context.Background()
	lab.moveStory(integration)
	lab.waiting(closeout.RequestSuffix, "close out")
	taken := make(chan struct{})
	go func() {
		defer close(taken)
		lab.pass.takeRequests(ctx)
	}()
	lab.await(answering, "the request is being answered")
	if _, ok, err := closeout.ReadJob(lab.repo.CacheDir(), lab.story); ok || err != nil || requestWaits(lab.pass.dir(), lab.story) {
		t.Fatalf("the request is not taken, or its job is recorded already: %v %v", ok, err)
	}
	lab.pass.lookStates(ctx)
	if j, ok := lab.stateJob(); ok {
		t.Fatalf("a state job started while the request was being answered: %+v", j)
	}
	close(answer)
	lab.await(taken, "the request is answered")
	lab.await(closingOut, "the close-out runs")
	if a := lab.answered(); !a.Started {
		t.Errorf("the answer: %+v, want the close-out started", a)
	}
	lab.pass.lookStates(ctx)
	if j, ok := lab.stateJob(); ok {
		t.Fatalf("a state job started beside the close-out: %+v", j)
	}
	if n := lab.jobs(); n != 1 {
		t.Errorf("%d jobs counted, want the close-out alone", n)
	}
	close(hold)
	lab.wg.Wait()
	lab.lookOnce()
	if j, ok := lab.stateJob(); !ok || j.State != integration || j.Verdict != closeout.VerdictPassed {
		t.Errorf("the entry's job once the close-out ended: %+v %v", j, ok)
	}
	if n := lab.jobs(); n != 0 {
		t.Errorf("%d jobs counted once all ended", n)
	}
}

// S-1105: a story's second job is not tracked, whichever kind either is, and
// the answer names the first; what forgets the second leaves the first and
// the drain's count as they are. A claimed story tracks the job of its
// request alone, and the drain's refusal is one of its own.
func TestAStorysSecondJobIsNotTrackedAndLeavesTheFirst(t *testing.T) {
	t.Parallel()
	lab := newVerifyLab(t, false)
	p, story := lab.pass, lab.story
	for _, c := range []struct{ first, second string }{{"", integration}, {integration, ""}, {integration, staging}, {"", ""}} {
		if err := p.track(story, "one", c.first); err != nil {
			t.Fatalf("the first job, for %q: %v", c.first, err)
		}
		err := p.track(story, "two", c.second)
		var busy *storyBusy
		if !errors.As(err, &busy) || busy.id != "one" || busy.state != c.first {
			t.Errorf("a second job for %q beside one for %q: %v, want it refused naming the first", c.second, c.first, err)
		}
		p.forgetState(story, "two")
		p.forget(story, "two")
		if p.running[story] != "one" || p.states[story] != c.first || lab.jobs() != 1 {
			t.Errorf("the first job once the second was forgotten: %v, %v, %d counted", p.running, p.states, lab.jobs())
		}
		p.forgetState(story, "one")
		if p.busy(story) || len(p.states) != 0 || lab.jobs() != 0 {
			t.Errorf("once the first was forgotten: %v, %v, %d counted", p.running, p.states, lab.jobs())
		}
	}

	if !p.claim(story, claimRequest) || p.claim(story, claimLane) {
		t.Fatal("a story is claimed once, not twice")
	}
	var busy *storyBusy
	if err := p.track(story, "state", integration); !errors.As(err, &busy) || busy.claim != claimRequest || lab.jobs() != 0 {
		t.Errorf("a state job of a claimed story: %v, %d counted", err, lab.jobs())
	}
	if err := p.track(story, "asked", ""); err != nil {
		t.Errorf("the job of the claim's own request: %v", err)
	}
	p.forget(story, "asked")
	p.unclaim(story)

	lab.drain.hold("9.9.9")
	if err := p.track(story, "late", integration); !errors.Is(err, errDrainHolds) || p.busy(story) || lab.jobs() != 0 {
		t.Errorf("a job while an upgrade waits: %v, busy %v, %d counted", err, p.busy(story), lab.jobs())
	}
}

// branchGit is resolveGit answering, too, git rev-parse of a story's branch
// in the main checkout, as kluster.StoryHead asks it, with the head of the
// story's worktree, which the state job's rebase moves, and git show
// <commit>:<path> with the file at path in the main checkout, as though every
// commit held its files.
type branchGit struct {
	*resolveGit
	repo *workitem.Repo
}

func (g branchGit) Run(dir, name string, args ...string) (string, error) {
	if name == "git" && len(args) == 4 && args[0] == "rev-parse" && args[1] == "--verify" {
		story := strings.TrimSuffix(strings.TrimPrefix(args[3], "refs/heads/story/"), "^{commit}")
		return g.resolveGit.Run(g.repo.WorktreePath(story), "git", "rev-parse", "HEAD")
	}
	if name == "git" && len(args) == 2 && args[0] == "show" {
		_, path, _ := strings.Cut(args[1], ":")
		data, err := os.ReadFile(filepath.Join(mainCheckout(g.repo), filepath.FromSlash(path)))
		return string(data), err
	}
	return g.resolveGit.Run(dir, name, args...)
}

func (g branchGit) RunInput(dir, name, _ string, args ...string) (string, error) {
	return g.Run(dir, name, args...)
}

// klusterOn gives the lab's project block as its manifest's kluster: block
// and the cluster's config, the kluster host action on while on, checks as
// its checks host action gives them, none when nil, and branchGit over git,
// and answers flai serve's kluster pass over the project, with a fake
// kluster.
func (lab *verifyLab) klusterOn(git *resolveGit, block string, on bool, checks *ChecksConfig) (*klusterPass, *fakeKluster) {
	lab.t.Helper()
	root := lab.pass.e.Root
	files := map[string]string{
		"system-flow.yaml":         "version: 1\nname: t\nkey: t\nlayout:\n  design: design\n  docs: docs\n  wip: wip\n" + block,
		"integration/kluster.yaml": "name: t-int\nprovider: k3d\n",
	}
	for rel, content := range files {
		path := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			lab.t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			lab.t.Fatal(err)
		}
	}
	o := &lab.pass.o
	o.Git = branchGit{resolveGit: git, repo: lab.repo}
	o.Host.Enabled = func(action, r string) bool { return on && action == hostapi.ActionKluster && r == root }
	if checks != nil {
		cfg := *checks
		o.Dir = Dir(lab.t.TempDir())
		o.Checks = func(*workitem.Repo) (ChecksConfig, error) { return cfg, nil }
	}
	fk := &fakeKluster{}
	ko := *o
	ko.Kluster = fk
	return newKlusterPass(ko, lab.pass.e, &sync.WaitGroup{}), fk
}

// klusterRound looks once with the kluster pass kp and runs what it queued.
func klusterRound(kp *klusterPass) {
	kp.look(context.Background())
	kp.drain(context.Background())
}

// stepOf is the state job's step labelled label, and whether it has one.
func stepOf(j closeout.Job, label string) (closeout.StateStep, bool) {
	for _, s := range j.StateSteps {
		if s.Label() == label {
			return s, true
		}
	}
	return closeout.StateStep{}, false
}

// awaitStep waits until the story's state job has started its step label.
func (lab *verifyLab) awaitStep(label string) {
	lab.t.Helper()
	waitFor(lab.t, "the state job's "+label+" starts", func() bool {
		j, ok, err := closeout.ReadStateJob(lab.repo.CacheDir(), lab.story)
		s, found := stepOf(j, label)
		return err == nil && ok && found && !s.Started.IsZero()
	})
}

// sendBacks counts the story's moves by flai.
func (lab *verifyLab) sendBacks() int {
	lab.t.Helper()
	st, err := lab.repo.Get(lab.story)
	if err != nil {
		lab.t.Fatal(err)
	}
	n := 0
	for _, tr := range st.Transitions {
		if tr.By == sendBackBy {
			n++
		}
	}
	return n
}

// klusterChecksFlow is statesFlow whose integration runs the cluster's
// deploy and checks and no suite.
var klusterChecksFlow = strings.Replace(statesFlow, "runs: {suites: [behavior, smoke], kluster: [deploy]}", "runs: {kluster: [deploy, checks]}", 1)

// S-0810 criteria 3 and 5: each reason flai serve's kluster pass runs
// nothing for a story is recorded as its state job's cluster step skipped,
// with that reason, a skipped deploy skipping the checks, and the story
// stays in its state with nothing sent back: no kluster: block, a block
// naming no deploy, the kluster host action off, no agent namespace for a
// state of the active kind, and, for the checks alone, the checks host
// action off or no checks named. With every cluster step skipped and no
// suite, nothing runs, not even the rebase. Before S-0810 each step was
// skipped saying only that the kluster pass ran apart.
func TestAStateJobSkipsAClusterStepTheKlusterPassWouldNotRun(t *testing.T) {
	t.Parallel()
	activeFlow := strings.Replace(klusterChecksFlow, "{name: integration, kind: waiting,", "{name: integration, kind: active,", 1)
	for _, c := range []struct {
		name, flow, block string
		on, deployed      bool // deployed: the namespace's record passed at the rebased head
		checks            *ChecksConfig
		deploy, check     string // the outcome and a word of the reason of each
		ran               int
	}{
		{name: "no kluster block", flow: klusterChecksFlow, on: true,
			deploy: "skipped:no kluster: block", check: "skipped:kluster deploy is skipped before it"},
		{name: "no deploy", flow: klusterChecksFlow, block: "kluster:\n  config: integration/kluster.yaml\n", on: true,
			deploy: "skipped:names no deploy command", check: "skipped:kluster deploy is skipped before it"},
		{name: "kluster off", flow: klusterChecksFlow, block: klusterBlock,
			deploy: "skipped:kluster host action is off", check: "skipped:kluster deploy is skipped before it"},
		{name: "no agent namespace", flow: activeFlow, block: klusterBlock + "  agent_namespaces: 0\n", on: true,
			deploy: "skipped:kluster.agent_namespaces is 0", check: "skipped:kluster deploy is skipped before it"},
		{name: "checks off", flow: klusterChecksFlow, block: klusterBlock, on: true, deployed: true,
			deploy: "passed:deployed", check: "skipped:checks host action is off", ran: 1},
		{name: "no checks named", flow: klusterChecksFlow, block: klusterBlock, on: true, deployed: true, checks: &ChecksConfig{Enabled: true},
			deploy: "passed:deployed", check: "skipped:no checks are named", ran: 1},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			lab, fake, git := newStateLabOn(t, c.flow)
			fake.answer = passing(lab)
			lab.klusterOn(git, c.block, c.on, c.checks)
			if c.deployed {
				writeFakeRecord(lab.pass.e.Root, kluster.Record{Story: lab.story, Commit: "head-r", Outcome: kluster.OutcomePassed})
			}
			lab.moveStory(integration)
			lab.lookOnce()
			job, _ := lab.stateJob()
			for label, want := range map[string]string{"kluster deploy": c.deploy, "kluster checks": c.check} {
				outcome, word, _ := strings.Cut(want, ":")
				if s, ok := stepOf(job, label); !ok || s.Outcome != outcome || !strings.Contains(s.Reason, word) {
					t.Errorf("the step %s: %+v; want it %s saying %q", label, s, outcome, word)
				}
			}
			if job.Verdict != closeout.VerdictPassed || job.Outcome != closeout.OutcomeStayedInState || len(fake.ran()) != c.ran {
				t.Errorf("the state job: %+v, %d calls; want it passed with %d", job, len(fake.ran()), c.ran)
			}
			if status, by := lab.status(); status != integration || by != "agent-"+lab.story {
				t.Errorf("the story is %s, last moved by %s; want it left in %s", status, by, integration)
			}
			if th := lab.threadsOn(); len(th) != 0 {
				t.Errorf("a skipped cluster step opened threads: %+v", th)
			}
		})
	}
}

// S-0810 criteria 4 and 5: the state job's deploy waits for flai serve's
// kluster pass, which deploys nothing while the job rebases and runs its
// suites, then deploys the head the job left once it reaches its cluster
// step, and the step passes with the deploy at that head; the story stays
// in its state. Before S-0810 the pass deployed only on the state the
// acceptance leaves from, and the step was skipped.
func TestAStateJobsDeployPassesOnceThePassDeployedTheRebasedHead(t *testing.T) {
	t.Parallel()
	lab, fake, git := newStateLab(t)
	kp, fk := lab.klusterOn(git, klusterBlock, true, nil)
	hold := make(chan struct{})
	pass := passing(lab)
	fake.answer = func(argv []string, out io.Writer) int {
		if strings.Join(argv, " ") == suiteArgv(lab.story, "behavior") {
			<-hold
		}
		return pass(argv, out)
	}
	lab.moveStory(integration)
	lab.pass.lookStates(context.Background())
	waitFor(t, "the first suite runs", func() bool { return len(fake.ran()) == 2 })
	klusterRound(kp)
	if got := fk.deploys(); len(got) != 0 {
		t.Fatalf("the kluster pass deployed %v while the state job ran its suites", got)
	}
	close(hold)
	lab.awaitStep("kluster deploy")
	klusterRound(kp)
	lab.wg.Wait()
	if got := strings.Join(fk.deploys(), ";"); got != "deploy "+lab.story+" head-r" {
		t.Fatalf("deploys = %q, want one at the rebased head head-r", got)
	}
	job, _ := lab.stateJob()
	wantSteps := []string{"rebase:passed", "suite behavior:passed", "suite smoke:passed", "kluster deploy:passed"}
	if !slices.Equal(outcomes(job), wantSteps) || job.Outcome != closeout.OutcomeStayedInState || !strings.Contains(job.StateSteps[3].Reason, "at the head head-r") {
		t.Fatalf("the state job: %+v, steps %v; want %v", job, outcomes(job), wantSteps)
	}
	if status, _ := lab.status(); status != integration {
		t.Errorf("the story is %s; want it left in %s", status, integration)
	}
	if th := lab.threadsOn(); len(th) != 0 {
		t.Errorf("a passing deploy opened threads: %+v", th)
	}
}

// S-0923: while the state job's deploy waits for flai serve's kluster pass,
// its record says it waits on the kluster deploy of the story at the head
// the job left, since when, and the upgrade that holds the kluster pass's
// jobs while one does; once the pass recorded the deploy, the record waits
// on nothing. Before S-0923 only the job's log said what it waited on.
func TestAStateJobRecordsWhatItsClusterStepWaitsOn(t *testing.T) {
	t.Parallel()
	lab, fake, git := newStateLab(t)
	fake.answer = passing(lab)
	kp, _ := lab.klusterOn(git, klusterBlock, true, nil)
	lab.moveStory(integration)
	lab.pass.lookStates(context.Background())
	waits := func(what string, ok func(w closeout.JobWait) bool) closeout.JobWait {
		t.Helper()
		var w closeout.JobWait
		waitFor(t, what, func() bool {
			j, found, err := closeout.ReadStateJob(lab.repo.CacheDir(), lab.story)
			if err != nil || !found || j.WaitsOn == nil {
				return false
			}
			w = *j.WaitsOn
			return ok(w)
		})
		return w
	}
	w := waits("the deploy waits", func(closeout.JobWait) bool { return true })
	job, _ := lab.stateJob()
	if w.Kind != closeout.WaitKlusterDeploy || w.Story != lab.story || w.Commit != "head-r" || w.Since.Before(job.Started) || w.Held != "" {
		t.Errorf("the wait: %+v; want the kluster deploy of %s at head-r since the job started, held by nothing", w, lab.story)
	}
	lab.drain.hold("1.2.3")
	if held := waits("the wait names the upgrade", func(w closeout.JobWait) bool { return w.Held != "" }); held.Held != "1.2.3" || !held.Since.Equal(w.Since) {
		t.Errorf("the wait while the drain holds: %+v; want it held for 1.2.3 since %s", held, w.Since)
	}
	lab.drain.lift()
	waits("the wait no longer names the upgrade", func(w closeout.JobWait) bool { return w.Held == "" })
	klusterRound(kp)
	lab.wg.Wait()
	job, _ = lab.stateJob()
	if s, _ := stepOf(job, "kluster deploy"); s.Outcome != closeout.StepPassed || job.WaitsOn != nil {
		t.Errorf("the ended job: %+v; want its deploy passed and its record waiting on nothing", job)
	}
}

// ancestorGit is branchGit answering that the commit from is in the history
// of the commit to, as git merge-base --is-ancestor from to answers of a
// fast-forward.
type ancestorGit struct {
	branchGit
	from, to string
}

func (g ancestorGit) Run(dir, name string, args ...string) (string, error) {
	if name == "git" && slices.Equal(args, []string{"merge-base", "--is-ancestor", g.from, g.to}) {
		return "", nil
	}
	return g.branchGit.Run(dir, name, args...)
}

func (g ancestorGit) RunInput(dir, name, _ string, args ...string) (string, error) {
	return g.Run(dir, name, args...)
}

// S-0923 criterion 2: a state job whose deploy waits at the rebased head,
// whose story's branch then moves to another head, rewritten or
// fast-forwarded, ends at its deploy saying so, naming both heads, its
// checks skipped, with nothing sent back and no thread; the next look starts
// a state job for the same entry, which waits at the new head and passes
// once flai serve's kluster pass deployed it there. Before S-0923 the job
// waited for a deploy at the old head, which the pass, deploying the
// branch's head, never made, until the operator sent the story back.
func TestAStateJobWhoseBranchMovesEndsAndOneStartsAtTheNewHead(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name        string
		fastForward bool
		says        string
	}{
		{name: "rewritten", says: "which does not contain it, so this job no longer waits for the deploy"},
		{name: "fast-forward", fastForward: true, says: "which contains it, so this job no longer waits for the deploy"},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			lab, fake, git := newStateLabOn(t, klusterChecksFlow)
			checks, _ := nsCheck(t, 0)
			kp, fk := lab.klusterOn(git, klusterBlock, true, &checks)
			if c.fastForward {
				lab.pass.o.Git = ancestorGit{branchGit: lab.pass.o.Git.(branchGit), from: "head-r", to: "head-n"}
			}
			pass := passing(lab)
			fake.answer = func(argv []string, out io.Writer) int {
				// the rebase of the moved branch leaves it at head-n
				if data, _ := os.ReadFile(filepath.Join(lab.worktree, "HEAD")); strings.TrimSpace(string(data)) == "head-n" {
					return 0
				}
				return pass(argv, out)
			}
			waitsAt := func(head string) {
				t.Helper()
				waitFor(t, "the deploy waits at "+head, func() bool {
					j, found, err := closeout.ReadStateJob(lab.repo.CacheDir(), lab.story)
					return err == nil && found && j.WaitsOn != nil && j.WaitsOn.Commit == head
				})
			}
			lab.moveStory(integration)
			lab.pass.lookStates(context.Background())
			waitsAt("head-r")
			first, _ := lab.stateJob()
			lab.moveBranch("head-n")
			lab.wg.Wait()

			ended, _ := lab.stateJob()
			wantSteps := []string{"rebase:passed", "kluster deploy:skipped", "kluster checks:skipped"}
			if ended.ID != first.ID || !slices.Equal(outcomes(ended), wantSteps) || ended.Outcome != closeout.OutcomeMoved ||
				ended.Verdict != closeout.VerdictStopped || ended.StoppedAt != "kluster deploy" || ended.WaitsOn != nil || ended.Thread != "" {
				t.Fatalf("the moved job: %+v, steps %v; want %v, stopped at the deploy as %q", ended, outcomes(ended), wantSteps, closeout.OutcomeMoved)
			}
			deploy, _ := stepOf(ended, "kluster deploy")
			wantWhy := "story/" + lab.story + " moved from head-r to head-n, " + c.says
			if !strings.Contains(deploy.Reason, wantWhy) || !strings.Contains(ended.Reason, wantWhy) {
				t.Errorf("the deploy's reason %q, the job's %q; want both saying %q", deploy.Reason, ended.Reason, wantWhy)
			}
			if check, _ := stepOf(ended, "kluster checks"); !strings.Contains(check.Reason, "kluster deploy ended before it") {
				t.Errorf("the checks' reason %q; want it saying the deploy ended before it", check.Reason)
			}
			if j := lab.stateJournal(); len(j) != 2 || !strings.Contains(j[1].Detail, closeout.OutcomeMoved) {
				t.Errorf("the state job's journal: %+v; want its start and its end as %q", j, closeout.OutcomeMoved)
			}
			if status, _ := lab.status(); status != integration || lab.sendBacks() != 0 {
				t.Errorf("the story is %s after %d send backs; want it left in %s", status, lab.sendBacks(), integration)
			}
			if th := lab.threadsOn(); len(th) != 0 {
				t.Errorf("a job whose branch moved opened threads: %+v", th)
			}

			lab.pass.lookStates(context.Background())
			waitsAt("head-n")
			klusterRound(kp)
			lab.wg.Wait()
			if got := strings.Join(fk.deploys(), ";"); got != "deploy "+lab.story+" head-n" {
				t.Fatalf("deploys = %q, want one at the new head head-n", got)
			}
			again, _ := lab.stateJob()
			wantSteps = []string{"rebase:passed", "kluster deploy:passed", "kluster checks:passed"}
			if !slices.Equal(outcomes(again), wantSteps) || again.Outcome != closeout.OutcomeStayedInState || !again.Entry.Equal(first.Entry) ||
				!strings.Contains(again.StateSteps[1].Reason, "at the head head-n") {
				t.Fatalf("the job at the new head: %+v, steps %v; want %v", again, outcomes(again), wantSteps)
			}
			if status, _ := lab.status(); status != integration || len(lab.threadsOn()) != 0 {
				t.Errorf("the story is %s with threads %+v; want it left in %s with none", status, lab.threadsOn(), integration)
			}
		})
	}
}

// treeGit is branchGit answering, too, git diff --name-only -z of the commits
// each key of differs names, "<from> <to>", with the paths that differ
// between their trees, whatever their history.
type treeGit struct {
	branchGit
	differs map[string][]string
}

func (g treeGit) Run(dir, name string, args ...string) (string, error) {
	if n := len(args); name == "git" && n == 6 && strings.Join(args[:4], " ") == "diff --name-only --no-renames -z" {
		if paths, ok := g.differs[args[4]+" "+args[5]]; ok {
			return strings.Join(paths, "\x00") + "\x00", nil
		}
	}
	return g.branchGit.Run(dir, name, args...)
}

func (g treeGit) RunInput(dir, name, _ string, args ...string) (string, error) {
	return g.Run(dir, name, args...)
}

// moveBranch moves the story's branch to head, as a rebase in its worktree
// leaves it, in one step for a job that reads it meanwhile.
func (lab *verifyLab) moveBranch(head string) {
	lab.t.Helper()
	moved := filepath.Join(lab.worktree, "HEAD.moved")
	if err := os.WriteFile(moved, []byte(head+"\n"), 0o644); err != nil {
		lab.t.Fatal(err)
	}
	if err := os.Rename(moved, filepath.Join(lab.worktree, "HEAD")); err != nil {
		lab.t.Fatal(err)
	}
}

// I-0528, ADR-0423: a story deployed and checked at its head, whose state job
// rebases it over a commit of main that changed only wip/, passes its cluster
// steps with the deploy and checks it has: the kluster pass runs neither
// again. Before S-1101 the rebase alone deployed and checked it again.
func TestAStateJobsRebaseOverOnlyWipDeploysNothingAgain(t *testing.T) {
	t.Parallel()
	lab, fake, git := newStateLabOn(t, klusterChecksFlow)
	fake.answer = passing(lab)
	checks, out := nsCheck(t, 0)
	kp, fk := lab.klusterOn(git, klusterBlock, true, &checks)
	lab.pass.o.Git = treeGit{lab.pass.o.Git.(branchGit), map[string][]string{"head-0 head-r": {"wip/kanban/board.md"}}}
	kp.o.Git = lab.pass.o.Git
	writeFakeRecord(lab.pass.e.Root, kluster.Record{Story: lab.story, Commit: "head-0", Outcome: kluster.OutcomePassed, AskedBy: forgeAuthor,
		ChecksCommit: "head-0", ChecksOutcome: kluster.OutcomePassed, ChecksAskedBy: forgeAuthor})
	lab.moveStory(integration)
	lab.pass.lookStates(context.Background())
	lab.awaitStep("kluster deploy")
	klusterRound(kp)
	lab.wg.Wait()
	klusterRound(kp)
	if got := fk.deploys(); len(got) != 0 {
		t.Errorf("the rebase over wip/ alone deployed the story again: %v", got)
	}
	if _, err := os.Stat(out); err == nil {
		t.Error("the rebase over wip/ alone ran the checks again")
	}
	job, _ := lab.stateJob()
	want := []string{"rebase:passed", "kluster deploy:passed", "kluster checks:passed"}
	if !slices.Equal(outcomes(job), want) || job.Outcome != closeout.OutcomeStayedInState {
		t.Fatalf("the state job: %+v, steps %v; want %v", job, outcomes(job), want)
	}
	if s, _ := stepOf(job, "kluster deploy"); !strings.Contains(s.Reason, "at head-0, at the head head-r") {
		t.Errorf("the deploy's reason %q; want it naming the commit deployed and the head", s.Reason)
	}
}

// ADR-0358 §3, ADR-0423: a state job whose branch moved to a head that
// differs from its own only in wip/, and was deployed there, ends as head
// moved all the same: its rebase and suites ran at the head it left.
func TestAStateJobWhoseBranchMovedOverOnlyWipStillEndsAsMoved(t *testing.T) {
	t.Parallel()
	lab, fake, git := newStateLab(t)
	fake.answer = passing(lab)
	lab.klusterOn(git, klusterBlock, true, nil)
	lab.pass.o.Git = treeGit{lab.pass.o.Git.(branchGit), map[string][]string{"head-n head-r": {"wip/kanban/board.md"}}}
	lab.moveStory(integration)
	lab.pass.lookStates(context.Background())
	lab.awaitStep("kluster deploy")
	lab.moveBranch("head-n")
	writeFakeRecord(lab.pass.e.Root, kluster.Record{Story: lab.story, Commit: "head-n", Outcome: kluster.OutcomePassed, AskedBy: forgeAuthor})
	lab.wg.Wait()
	job, _ := lab.stateJob()
	if s, _ := stepOf(job, "kluster deploy"); s.Outcome != closeout.StepSkipped || job.Outcome != closeout.OutcomeMoved || !strings.Contains(s.Reason, "moved from head-r to head-n") {
		t.Fatalf("the state job: %+v, steps %v; want it ended as %q", job, outcomes(job), closeout.OutcomeMoved)
	}
}

// staleChecksLab is a state lab whose story was deployed at head-0, where the
// checks flai serve ran failed, and whose state job rebased it over wip/ alone
// to head-r and waits at its checks step: that failure stands at head-r, and
// the kluster pass is to run checks again, alone. It answers the job as the
// lab's story has it, for what klusterSaid tells it.
func staleChecksLab(t *testing.T, checks ChecksConfig) (*verifyLab, *klusterPass, *fakeKluster, *stateJob) {
	t.Helper()
	lab, fake, git := newStateLabOn(t, klusterChecksFlow)
	fake.answer = passing(lab)
	kp, fk := lab.klusterOn(git, klusterBlock, true, &checks)
	lab.pass.o.Git = treeGit{lab.pass.o.Git.(branchGit), map[string][]string{"head-0 head-r": {"wip/kanban/board.md"}}}
	kp.o.Git = lab.pass.o.Git
	writeFakeRecord(lab.pass.e.Root, kluster.Record{Story: lab.story, Commit: "head-0", Outcome: kluster.OutcomePassed, AskedBy: forgeAuthor,
		ChecksCommit: "head-0", ChecksOutcome: kluster.OutcomeFailed, ChecksAskedBy: forgeAuthor})
	lab.moveStory(integration)
	lab.pass.lookStates(context.Background())
	lab.awaitStep("kluster checks")
	return lab, kp, fk, &stateJob{branchRebase: branchRebase{p: lab.pass, story: lab.story, worktree: lab.worktree}, state: integration, entry: lab.entered()}
}

// ADR-0423: a story sent back for checks that failed and rebased over wip/
// alone keeps that failure at its head, so the review runs the checks again,
// alone. While that run is under way, the state job waits for it rather than
// taking the failure the record still holds for its outcome, and then ends
// with the run's own: it passes, or fails with the pass's one send-back.
func TestAStateJobWaitsForTheChecksRunUnderWayNotTheFailureBeforeIt(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name, exit, step, outcome string
		sendBacks                 int
	}{
		{name: "passes", exit: "0", step: "passed", outcome: closeout.OutcomeStayedInState},
		{name: "fails again", exit: "3", step: "failed", outcome: closeout.OutcomeNotSentBack, sendBacks: 1},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			gate := filepath.Join(t.TempDir(), "gate")
			lab, kp, fk, j := staleChecksLab(t, ChecksConfig{Enabled: true, Timeout: time.Minute,
				Commands: []manifest.NamedCommand{{Name: "held", Command: []string{"sh", "-c", "until [ -e " + gate + " ]; do sleep 0.05; done; exit " + c.exit}}}})
			ran := make(chan struct{})
			go func() {
				defer close(ran)
				klusterRound(kp)
			}()
			waitForRunning(t, ChecksOf(lab.pass.e.Root), lab.story)
			if outcome, reason := j.klusterSaid(workflow.KlusterChecks, "head-r", true); outcome != "" {
				t.Errorf("while the checks run, the checks step is %s: %s; want it to wait", outcome, reason)
			}
			if err := os.WriteFile(gate, nil, 0o644); err != nil {
				t.Fatal(err)
			}
			<-ran
			lab.wg.Wait()
			if got := fk.deploys(); len(got) != 0 {
				t.Errorf("the story was deployed again: %v", got)
			}
			job, _ := lab.stateJob()
			want := []string{"rebase:passed", "kluster deploy:passed", "kluster checks:" + c.step}
			if !slices.Equal(outcomes(job), want) || job.Outcome != c.outcome || lab.sendBacks() != c.sendBacks {
				t.Fatalf("the state job: %+v, steps %v, %d send-backs; want %v, %q, and %d", job, outcomes(job), lab.sendBacks(), want, c.outcome, c.sendBacks)
			}
		})
	}
}

// ADR-0423: a checks run alone that is refused before a check ran, here since
// the cluster's kubeconfig cannot be healed, leaves the failure of the run
// before it in the record at the head. The state job does not take that
// failure for its own, and nothing is sent back for it.
func TestAStateJobDoesNotTakeAnOlderFailureForARefusedChecksRun(t *testing.T) {
	t.Parallel()
	checks, out := nsCheck(t, 0)
	lab, kp, fk, j := staleChecksLab(t, checks)
	fk.heal = func() (bool, error) { return false, errors.New("the cluster is down") }
	klusterRound(kp)
	if _, err := os.Stat(out); err == nil || fk.healed() != 1 {
		t.Fatalf("the checks ran: %v, after %d heals; want the run refused at its one heal", err == nil, fk.healed())
	}
	ns, _ := kluster.StoryNamespace(lab.story)
	if tried, ok := readKlusterTried(lab.pass.e.Root, ns); !ok || tried.Head != "head-r" || tried.Outcome != kluster.OutcomeRefused {
		t.Errorf("what the pass tried: %+v; want a refused run at head-r", tried)
	}
	if outcome, reason := j.klusterSaid(workflow.KlusterChecks, "head-r", true); outcome != "" {
		t.Errorf("after a refused run, the checks step is %s: %s; want it to take nothing from the failure before", outcome, reason)
	}
	if n := lab.sendBacks(); n != 0 {
		t.Errorf("a refused checks run sent the story back %d times", n)
	}
	lab.moveBranch("head-n") // ends the job
	lab.wg.Wait()
}

// S-0810 criteria 2 and 4: a deploy, or the checks after it, that fails in
// a state that names them sends the story back by that state's send-back
// transition once, with the kluster pass's one thread, and the state job
// records its cluster step failed and sends nothing back itself. Before
// S-0810 the pass deployed only on the state the acceptance leaves from.
// I-0362: a story whose agent's deploy passed at the rebased head and whose
// agent's checks failed there gets the checks alone, no deploy, and their
// failure fails the checks step and sends it back the same way.
func TestAStateJobsFailedClusterStepSendsTheStoryBackOnce(t *testing.T) {
	t.Parallel()
	failing, _ := nsCheck(t, 3)
	for _, c := range []struct {
		name   string
		checks *ChecksConfig
		fail   func(story, head string) error
		alone  bool // the agent's deploy passed at the rebased head, its checks failed there
		steps  []string
		title  func(story string) string
	}{
		{name: "checks alone", checks: &failing, alone: true,
			steps: []string{"rebase:passed", "kluster deploy:passed", "kluster checks:failed"}, title: checksFailureTitle},
		{name: "deploy", fail: func(string, string) error {
			return &kluster.StepError{Step: kluster.StepDeploy, ExitCode: 3, Err: errors.New("exit status 3")}
		}, steps: []string{"rebase:passed", "kluster deploy:failed", "kluster checks:skipped"}, title: klusterFailureTitle},
		{name: "checks", checks: &failing,
			steps: []string{"rebase:passed", "kluster deploy:passed", "kluster checks:failed"}, title: checksFailureTitle},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			lab, fake, git := newStateLabOn(t, klusterChecksFlow)
			fake.answer = passing(lab)
			kp, fk := lab.klusterOn(git, klusterBlock, true, c.checks)
			fk.fail = c.fail
			if c.alone {
				writeFakeRecord(lab.pass.e.Root, kluster.Record{Story: lab.story, Commit: "head-r", Outcome: kluster.OutcomePassed, AskedBy: "agent-" + lab.story,
					ChecksCommit: "head-r", ChecksOutcome: kluster.OutcomeFailed, ChecksAskedBy: "agent-" + lab.story})
			}
			lab.moveStory(integration)
			lab.pass.lookStates(context.Background())
			lab.awaitStep("kluster deploy")
			klusterRound(kp)
			lab.wg.Wait()
			if got := fk.deploys(); c.alone && len(got) != 0 {
				t.Errorf("a story whose deploy passed at the head was deployed again: %v", got)
			}
			job, _ := lab.stateJob()
			if !slices.Equal(outcomes(job), c.steps) || job.Outcome != closeout.OutcomeNotSentBack || job.Thread != "" ||
				!strings.Contains(job.Reason, "kluster pass's to send "+lab.story+" back") {
				t.Fatalf("the state job: %+v, steps %v; want %v", job, outcomes(job), c.steps)
			}
			if status, by := lab.status(); status != workitem.InProgress || by != sendBackBy {
				t.Errorf("the story is %s, last moved by %s; want it sent back to in-progress by %s", status, by, sendBackBy)
			}
			if n := lab.sendBacks(); n != 1 {
				t.Errorf("the story was sent back %d times, want once", n)
			}
			ths := lab.threadsOn()
			if len(ths) != 1 || ths[0].Title != workitem.CleanTitle(c.title(lab.story)) {
				t.Errorf("the threads on the story: %+v; want the kluster pass's one", ths)
			}
		})
	}
}

// ADR-0400 §5: while the merger can run, a state job whose rebase stops on
// conflicts records the stop as the story's rebase merge and does not abort
// it; the suites after it are skipped, and the story is sent back along the
// state's send-back transition with a thread saying the merger has the
// conflicts and naming the merge.
func TestAStateJobHandsItsConflictsToTheMergerWhileItCanRun(t *testing.T) {
	t.Parallel()
	lab, fake, git := newStateLab(t)
	git.conflicts = []string{"flai/cmd/a.go", "docs/b.md"}
	fake.answer = stoppedSync(lab)
	recorded := 0
	lab.mergerOn(&recorded, git.conflicts...)
	lab.moveStory(integration)
	lab.lookOnce()
	if got := argvs(fake.ran()); len(got) != 1 {
		t.Errorf("a suite ran after the conflicts: %q", got)
	}
	if git.aborted() || recorded != 1 {
		t.Errorf("aborted %v, recorded %d; want the stop recorded once and not aborted", git.aborted(), recorded)
	}
	if _, err := os.Stat(filepath.Join(lab.worktree, "rebase-merge")); err != nil {
		t.Error("the rebase does not wait in the worktree for the merger")
	}
	job, _ := lab.stateJob()
	if job.Outcome != closeout.OutcomeSentBack || job.Thread == "" || job.StoppedAt != closeout.StepRebase || !slices.Equal(job.Conflicts, git.conflicts) ||
		!strings.Contains(job.StateSteps[0].Reason, "which the merger has: "+lab.story+"'s rebase merge, round 1, 2 of 2 files wait") {
		t.Errorf("the state job: %+v", job)
	}
	if status, by := lab.status(); status != workitem.InProgress || by != storygit.SentBackAuthor {
		t.Errorf("the story is %s, last moved by %s; want it sent back to in-progress by %s", status, by, storygit.SentBackAuthor)
	}
	ths := lab.threadsOn()
	if len(ths) != 1 || ths[0].ID != job.Thread ||
		ths[0].Title != sendback.StateJobTitle(lab.story, integration, "the rebase stopped on conflicts in flai/cmd/a.go, docs/b.md, which the merger has") {
		t.Fatalf("the send back's thread: %+v", ths)
	}
	text := ths[0].Entries()[0].Text
	for _, s := range []string{"The merger has them: " + lab.story + "'s rebase merge", "flai upgrade status --story " + lab.story, "`flai stream sync " + lab.story + "` refuses",
		"the move back to review resolves this thread", "once " + lab.story + " is in " + integration + " again", closeout.StateLogSuffix} {
		if !strings.Contains(text, s) {
			t.Errorf("the thread's text lacks %q:\n%s", s, text)
		}
	}
	rebaseActionOnEntry(t, ths[0].Entries()[0], lab.story, "`flai stream sync "+lab.story+"` continues the rebase")
}

// ADR-0400 §6: while the merger cannot run, a state job aborts its stopped
// rebase and sends the story back as before, recording nothing. Outside the
// validating lane it asks nothing of the story's agent, so the send back
// carries Rebase and resolve alone (ADR-0401 §5).
func TestAStateJobAbortsItsConflictsWhileTheMergerCannotRun(t *testing.T) {
	t.Parallel()
	lab, fake, git := newStateLab(t)
	git.conflicts = []string{"flai/cmd/a.go"}
	fake.answer = stoppedSync(lab)
	lab.mergerOff("flai serve is not running on this host")
	lab.pass.agentCan = func(string) error {
		t.Error("the story's agent was asked about outside the validating lane")
		return hostActionOff("the agent host action", hostapi.ActionAgent)
	}
	lab.moveStory(integration)
	lab.lookOnce()
	job, _ := lab.stateJob()
	if !git.aborted() || job.Outcome != closeout.OutcomeSentBack || strings.Contains(job.Reason, "merger") || !strings.Contains(job.StateSteps[0].Reason, "which flai aborted") {
		t.Errorf("aborted %v; the state job: %+v", git.aborted(), job)
	}
	rebaseActionOnEntry(t, lab.threadsOn()[0].Entries()[0], lab.story)
}

// laneConflictLab is a lane lab whose story and a second, next, are approved
// by alex in that order, and whose story's entry rebase stops on conflicts
// in flai/cmd/a.go, leaving the rebase waiting in its worktree; it answers
// the lab and next.
func laneConflictLab(t *testing.T) (*landLab, string) {
	t.Helper()
	lab := newLandLab(t)
	next := lab.laneStory("Next")
	lab.git.conflicts = []string{"flai/cmd/a.go"}
	lab.fake.answer = stoppedSync(lab.verifyLab)
	lab.laneApprove(lab.story, "alex", time.Now())
	lab.laneApprove(next, "alex", time.Now().Add(time.Minute))
	return lab, next
}

// laneConflictEnter pulls the lab's story into the lane and runs its state
// job, answering the job once it ended.
func laneConflictEnter(lab *landLab) closeout.Job {
	lab.t.Helper()
	lab.laneLook()
	if status, _ := lab.laneStatus(lab.story); status != "validating" {
		lab.t.Fatalf("%s is %s, want it pulled into validating:\n%s", lab.story, status, lab.logs.String())
	}
	lab.pass.lookStates(context.Background())
	lab.wg.Wait()
	j, ok := lab.stateJob()
	if !ok || j.Running() || j.State != "validating" {
		lab.t.Fatalf("the state job of %s's entry into the lane: %+v %v", lab.story, j, ok)
	}
	return j
}

// laneConflictReturned fails the test unless the lab's story, whose entry
// rebase stopped, is back in review, moved there by flai along the lane's
// move with no effect, its approval kept and nothing sent back nor landed;
// its job j stayed in review, stopped at its rebase, its reason saying has,
// who has the conflicts; lane.returned is journalled once, naming the cause
// and has, and no lane.sent_back; the rebase still waits in the worktree;
// and the lane's room is free: with the story held, as the merge queue holds
// a story whose rebase is unsettled, the lane pulls next.
func laneConflictReturned(lab *landLab, j closeout.Job, next, has string) {
	t := lab.t
	t.Helper()
	status, last := lab.laneStatus(lab.story)
	if status != workitem.Review || last.By != workflow.MoverFlai {
		t.Fatalf("%s is %s, last moved by %s; want it returned to review by flai:\n%s", lab.story, status, last.By, lab.logs.String())
	}
	if !lab.approved(lab.story) {
		t.Error("the approval of a story returned to review with its stop was withdrawn")
	}
	if j.Outcome != closeout.OutcomeStayed || j.StoppedAt != closeout.StepRebase || !slices.Equal(j.Conflicts, lab.git.conflicts) ||
		!strings.Contains(j.Reason, has) || !strings.Contains(j.Reason, "so flai returned "+lab.story+" to review with its approval kept") {
		t.Errorf("the state job: %+v; want it stayed in review, saying %q", j, has)
	}
	it, err := lab.repo.Get(lab.story)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(it.Body, "moved to review: state job "+j.ID+" on entering validating: the rebase of story/"+lab.story+" onto main stopped on conflicts in flai/cmd/a.go, "+has) {
		t.Errorf("the move's reason does not name who has the conflicts:\n%s", it.Body)
	}
	if n := lab.sentBackFromLane(); n != 0 || len(acceptSentBackThreads(lab.repo)) != 0 {
		t.Errorf("the story was sent back %d times, with send back threads %+v", n, acceptSentBackThreads(lab.repo))
	}
	if lab.git.aborted() {
		t.Error("the rebase was aborted")
	}
	if _, err := os.Stat(filepath.Join(lab.worktree, "rebase-merge")); err != nil {
		t.Error("the rebase does not wait in the worktree")
	}
	got := lab.laneEntries(laneReturnedMethod)
	want := lab.story + " job " + j.ID + " returned from validating to review, approval by alex kept: cause=" + metrics.CauseConflict + " step=" + closeout.StepRebase + ": " + has
	if len(got) != 1 || got[0].By != queueAuthor || got[0].Outcome != "done" || got[0].Action != closeOutAction || !strings.HasPrefix(got[0].Detail, want) {
		t.Errorf("lane.returned = %+v, want one starting %q", got, want)
	}
	if n := len(lab.laneEntries(laneSentBackMethod)); n != 0 {
		t.Errorf("a return to review journalled %d send-backs", n)
	}
	if n := len(lab.landed()); n != 0 {
		t.Errorf("a story whose rebase stopped was landed %d times", n)
	}
	lab.ineligible[lab.story] = true
	lab.laneLook()
	if status, _ := lab.laneStatus(next); status != "validating" {
		t.Errorf("%s is %s, want it pulled once the return freed the lane", next, status)
	}
}

// ADR-0401 §5, S-1029 criterion 5: while the merger can run, a lane entry
// whose rebase stops on conflicts records the stop as the story's rebase
// merge and leaves it waiting; the story goes back from the lane to review
// with its approval kept, its reason naming the merge, and no thread is
// opened, to its agent or the operator; the lane frees at once. Before
// S-1029 the story was sent back to in-progress, its approval withdrawn.
func TestALaneEntryRebaseHandedToTheMergerReturnsTheStoryToReview(t *testing.T) {
	t.Parallel()
	lab, next := laneConflictLab(t)
	recorded := 0
	lab.mergerOn(&recorded, lab.git.conflicts...)
	j := laneConflictEnter(lab)
	if recorded != 1 {
		t.Errorf("the stop was recorded %d times, want once", recorded)
	}
	if !strings.Contains(j.StateSteps[0].Reason, "which the merger has: "+lab.story+"'s rebase merge, round 1") || j.Thread != "" {
		t.Errorf("the rebase step: %+v, the job's thread %q", j.StateSteps[0], j.Thread)
	}
	if th := lab.threadsOn(); len(th) != 0 {
		t.Errorf("threads were opened on the story: %+v", th)
	}
	laneConflictReturned(lab, j, next, "which the merger has: "+lab.story+"'s rebase merge, round 1, 1 of 1 files wait")
}

// ADR-0401 §5, S-1029 criterion 5: while the merger cannot run and flai
// serve can start the story's agent, a lane entry whose rebase stops on
// conflicts leaves the rebase waiting for the agent and opens the story's
// thread of its own for it, Rebase stopped: S-nnnn, naming the paths and the
// job's log, which flai serve starts the agent on; the story goes back to
// review with its approval kept, its reason naming the thread, and the lane
// frees at once. No send back's thread is opened, nor one to the operator.
func TestALaneEntryRebaseLeftForTheAgentReturnsTheStoryToReview(t *testing.T) {
	t.Parallel()
	lab, next := laneConflictLab(t)
	lab.agentFallbackOn()
	j := laneConflictEnter(lab)
	th := agentFallbackThread(lab.verifyLab)
	if j.Thread != th.ID || !strings.Contains(j.StateSteps[0].Reason, "so "+lab.story+"'s agent settles them on a thread of its own, Rebase stopped: "+lab.story) {
		t.Errorf("the job: %+v; want its thread %s and its rebase step saying the agent has the conflicts", j, th.ID)
	}
	text := th.Entries()[0].Text
	for _, s := range []string{"`flai/cmd/a.go`", "`story/" + lab.story + "`", j.ID, "stays in review", "`flai stream sync " + lab.story + "`",
		"Do not move " + lab.story + " to in-progress for the conflict alone", closeout.StateLogSuffix, "the operator does not"} {
		if !strings.Contains(text, s) {
			t.Errorf("the thread's text lacks %q:\n%s", s, text)
		}
	}
	if th.Entries()[0].OperatorOnly || strings.Contains(text, "awaits the operator") {
		t.Errorf("the thread is for the story's agent, not the operator:\n%s", text)
	}
	laneConflictReturned(lab, j, next, "which the merger cannot take, so "+lab.story+"'s agent settles them on "+th.ID+", Rebase stopped: "+lab.story)
	started := false
	for _, s := range rebaseStoppedThreads(lab.repo) {
		started = started || s.ID == th.ID
	}
	if !started {
		t.Error("flai serve does not start the story's agent on the thread")
	}
}

// ADR-0401 §5, S-1029 criterion 5, ADR-0394 choice 7 and 11: while neither
// the merger can run nor the story's agent can be started, a lane entry
// whose rebase stops on conflicts aborts it and sends the story back to
// in-progress along the lane's send-back, with the send back's thread, its
// approval withdrawn, journalled once as lane.sent_back with cause conflict;
// no thread for the agent is opened, and the lane frees at once. The entry
// says why the agent cannot be started and carries the operator's step that
// lets it before Rebase and resolve (I-0564).
func TestALaneEntryRebaseNeitherCanTakeSendsTheStoryBack(t *testing.T) {
	t.Parallel()
	for _, tc := range agentRefusals {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			lab, next := laneConflictLab(t)
			lab.mergerOff("the rebase-merge host action is off for this project")
			steps, why := tc.refusal(lab.story)
			lab.pass.agentCan = func(string) error { return why }
			j := laneConflictEnter(lab)
			if !lab.git.aborted() || j.Outcome != closeout.OutcomeSentBack || !strings.Contains(j.StateSteps[0].Reason, "which flai aborted") {
				t.Errorf("aborted %v; the state job: %+v", lab.git.aborted(), j)
			}
			ths := lab.threadsOn()
			if len(ths) != 1 || ths[0].ID != j.Thread || isRebaseStopped(ths[0]) ||
				ths[0].Title != sendback.StateJobTitle(lab.story, "validating", "the rebase stopped on conflicts in flai/cmd/a.go") {
				t.Fatalf("want the send back's thread alone, got %+v", ths)
			}
			agentRefusedOnEntry(t, ths[0].Entries()[0], lab.story, why, steps)
			if n := len(lab.laneEntries(laneReturnedMethod)); n != 0 {
				t.Errorf("a send-back journalled %d returns", n)
			}
			lab.checkSentBack(next, metrics.CauseConflict, closeout.StepRebase)
		})
	}
}

// S-1034 criteria 4 and 6, inventory row A6: a state job's send back that
// could not be written says so in the job's reason, to the operator, in
// words that name no command to type: the thread on the story the dashboard
// opens tells its agent.
func TestAStateJobsUnwrittenSendBackNamesNoCommand(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		story string
		repo  bool
		want  string
	}{
		{name: "the project could not be opened", story: "S-0001", want: "could not open the project"},
		{name: "the story could not be read", story: "S-9999", repo: true, want: "could not read S-9999"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			lab, _, _ := newStateLab(t)
			var repo *workitem.Repo
			if tc.repo {
				repo = lab.repo
			}
			j := &stateJob{branchRebase: branchRebase{p: lab.pass, story: tc.story}, state: integration,
				steps: []stateStep{{StateStep: closeout.StateStep{Kind: closeout.StateStepSuite, Name: "behavior", Outcome: closeout.StepFailed, Reason: "exited 1"}}}}
			job := closeout.Job{ID: tc.story + "-20261224T100000Z", Story: tc.story}
			j.settle(repo, &job, 0)
			if job.Outcome != closeout.OutcomeNotSentBack || job.Thread != "" {
				t.Errorf("the job: %+v; want nothing sent back", job)
			}
			for _, s := range []string{tc.want, "nothing was sent back", tc.story + "'s agent has not been told", "a thread on " + tc.story + " from the dashboard"} {
				if !strings.Contains(job.Reason, s) {
					t.Errorf("the job's reason lacks %q: %s", s, job.Reason)
				}
			}
			for _, no := range []string{"flai thread", "flai move", "--on"} {
				if strings.Contains(job.Reason, no) {
					t.Errorf("the job's reason gives the operator %q to type: %s", no, job.Reason)
				}
			}
		})
	}
}

// newContainerStateLab is newStateLab for a story whose agent runs on the
// container harness, its worktree's git pointers as git worktree add leaves
// them (newContainerLab).
func newContainerStateLab(t *testing.T) (*verifyLab, *fakeCloseOut) {
	t.Helper()
	lab, fake := newContainerLab(t, true)
	w, problem := workflow.Parse("design/workflows/board.md", statesFlow)
	if problem != nil {
		t.Fatalf("the board: %v", problem)
	}
	lab.repo.Workflow, lab.pass.o.Workflow = &w, &w
	lab.toReview()
	lab.pass.o.Git, lab.pass.stateEvery = &resolveGit{}, 0
	return lab, fake
}

// S-1057 criteria 1 and 3: a state job of a container story rebases its
// branch as the Rebase and resolve job does, so it puts the git pointers the
// container changed right before its sync, its log saying, within the rebase
// step, what each named and what flai serve wrote, and the rebase passes.
// Before S-1057 its rebase refused and named git worktree repair.
func TestAContainerStateJobPutsItsGitPointersRightBeforeItsRebase(t *testing.T) {
	t.Parallel()
	lab, fake := newContainerStateLab(t)
	commondir := filepath.Join(lab.pass.e.Root, ".git", "worktrees", lab.story, "commondir")
	evil := filepath.Join(lab.worktree, "evil-common")
	writeText(t, commondir, evil+"\n")
	atSync := errors.New("the sync did not run")
	pass := passing(lab)
	fake.answer = func(argv []string, out io.Writer) int {
		if strings.Join(argv, " ") == syncArgv(lab.story) {
			atSync = gitPointers(lab.pass.e.Root, lab.story, lab.worktree)
		}
		return pass(argv, out)
	}
	lab.moveStory(integration)
	lab.lookOnce()
	job, ok := lab.stateJob()
	if !ok || len(job.StateSteps) == 0 || job.StateSteps[0].Label() != "rebase" || job.StateSteps[0].Outcome != "passed" {
		t.Fatalf("the state job: %+v, steps %v; want its rebase passed", job, outcomes(job))
	}
	if atSync != nil {
		t.Errorf("the pointers at the sync: %v", atSync)
	}
	data, err := os.ReadFile(closeout.File(closeout.Dir(lab.repo.CacheDir()), lab.story, closeout.StateLogSuffix))
	if err != nil {
		t.Fatal(err)
	}
	log := string(data)
	fix := fmt.Sprintf("state: %s named %q; flai serve wrote %q\n", commondir, evil, "../..")
	started, at, synced := strings.Index(log, " step started rebase\n"), strings.Index(log, fix), strings.Index(log, "rebased story/"+lab.story+" onto main\n")
	if started < 0 || at < started || synced < at {
		t.Errorf("the job's log does not say %q before its sync within its rebase step:\n%s", fix, log)
	}
	if got := readText(t, commondir); got != "../..\n" {
		t.Errorf("the commondir after the job: %q", got)
	}
}
