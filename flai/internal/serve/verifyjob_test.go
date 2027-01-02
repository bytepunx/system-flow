package serve

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/actions"
	"github.com/bytepunx/system-flow/flai/internal/agentimage"
	"github.com/bytepunx/system-flow/flai/internal/buildinfo"
	"github.com/bytepunx/system-flow/flai/internal/closeout"
	"github.com/bytepunx/system-flow/flai/internal/config"
	"github.com/bytepunx/system-flow/flai/internal/harness"
	"github.com/bytepunx/system-flow/flai/internal/hostapi"
	"github.com/bytepunx/system-flow/flai/internal/inbox"
	"github.com/bytepunx/system-flow/flai/internal/verify"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// stubCloseOut stands in for scripts/close-out.sh in a story's worktree: it
// waits while the file hold is there, says its arguments, FLAI_AGENT, and
// the variables that ask it for fresh, all, and resolve, "commits" by moving
// HEAD to next-head when there is one, and exits with the code in exit-code,
// 0 when there is none.
const stubCloseOut = `while [ -e hold ]; do sleep 0.02; done
echo "close-out $*"
echo "agent=$FLAI_AGENT"
echo "fresh=${CLOSE_OUT_FRESH:-} all=${CLOSE_OUT_ALL:-}"
echo "resolve=${CLOSE_OUT_RESOLVE:-}"
echo "job=${FLAI_JOB:-}"
[ ! -e next-head ] || cp next-head HEAD
exit "$(cat exit-code 2>/dev/null || echo 0)"
`

// headGit answers git rev-parse HEAD in a worktree from its HEAD file.
type headGit struct{}

func (headGit) Run(dir, name string, args ...string) (string, error) {
	if name == "git" && strings.Join(args, " ") == "rev-parse HEAD" {
		data, err := os.ReadFile(filepath.Join(dir, "HEAD"))
		return string(data), err
	}
	return "", errors.New("headGit answers only git rev-parse HEAD")
}

func (headGit) RunInput(dir, name, _ string, args ...string) (string, error) {
	return headGit{}.Run(dir, name, args...)
}

func (headGit) LookPath(name string) (string, error) { return name, nil }

// verifyLab is a project with one story in progress, its worktree at
// head-a, and flai serve's verify pass on it.
type verifyLab struct {
	t        *testing.T
	repo     *workitem.Repo
	story    string
	worktree string
	pass     *verifyPass
	drain    *jobDrain
	wg       sync.WaitGroup
	stop     context.CancelFunc

	mu      sync.Mutex
	entries []hostapi.Entry
	kept    []string // story, commit, and the kept report's commit
}

// newVerifyLab makes the lab; with script, the worktree has the stub
// close-out, held until the test lets it go.
func newVerifyLab(t *testing.T, script bool) *verifyLab {
	t.Helper()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "system-flow.yaml"), []byte("version: 1\nname: t\nkey: t\nlayout:\n  design: design\n  docs: docs\n  wip: wip\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, d := range []string{"wip/kanban/epics", "wip/kanban/stories", "wip/kanban/tasks", "wip/agents"} {
		if err := os.MkdirAll(filepath.Join(root, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	repo, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	epic, err := repo.Create(workitem.NewOptions{Type: workitem.Epic, Title: "Epic", Owner: "alex", Now: time.Now()})
	if err != nil {
		t.Fatal(err)
	}
	st, err := repo.Create(workitem.NewOptions{Type: workitem.Story, Title: "Close me", Parent: epic.ID, Owner: "alex", Now: time.Now()})
	if err != nil {
		t.Fatal(err)
	}
	lab := &verifyLab{t: t, repo: repo, story: st.ID, worktree: repo.WorktreePath(st.ID), drain: &jobDrain{}}
	lab.write("HEAD", "head-a\n")
	if script {
		lab.write("hold", "")
		lab.write(closeOutScript, stubCloseOut)
	}
	o := Options{Logger: slog.New(slog.DiscardHandler), Now: time.Now, Git: headGit{},
		Host: hostapi.Host{Record: func(e hostapi.Entry) {
			lab.mu.Lock()
			defer lab.mu.Unlock()
			lab.entries = append(lab.entries, e)
		}}}
	lab.pass = newVerifyPass(o, Entry{Key: "t", Name: "t", Root: root}, &lab.wg, lab.drain)
	lab.pass.every = 5 * time.Millisecond
	lab.pass.keepAt = func(_ *workitem.Repo, commit string, rep verify.Report) error {
		lab.mu.Lock()
		defer lab.mu.Unlock()
		lab.kept = append(lab.kept, rep.Story, commit, rep.Commit)
		return nil
	}
	return lab
}

// write writes a file of the worktree.
func (lab *verifyLab) write(rel, content string) {
	lab.t.Helper()
	path := filepath.Join(lab.worktree, rel)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		lab.t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		lab.t.Fatal(err)
	}
}

// release lets the stub close-out run on.
func (lab *verifyLab) release() {
	lab.t.Helper()
	if err := os.Remove(filepath.Join(lab.worktree, "hold")); err != nil {
		lab.t.Fatal(err)
	}
}

// start starts the pass, stopped and waited for when the test ends.
func (lab *verifyLab) start() {
	ctx, cancel := context.WithCancel(context.Background())
	lab.stop = cancel
	lab.pass.start(ctx)
	lab.t.Cleanup(func() {
		cancel()
		lab.wg.Wait()
	})
}

// ask asks for the story's close-out as its agent does.
func (lab *verifyLab) ask(req closeout.Request) closeout.Answer {
	lab.t.Helper()
	req.Story = lab.story
	if req.By == "" {
		req.By = "agent-" + lab.story
	}
	a, err := closeout.Ask(context.Background(), lab.repo.CacheDir(), req, closeout.Wait{Take: 5 * time.Second, Answer: 5 * time.Second, Poll: 5 * time.Millisecond})
	if err != nil {
		lab.t.Fatal(err)
	}
	return a
}

// jobs is how many jobs the drain counts as running.
func (lab *verifyLab) jobs() int {
	lab.drain.mu.Lock()
	defer lab.drain.mu.Unlock()
	return lab.drain.jobs
}

// held is the story's held request, and whether there is one.
func (lab *verifyLab) held() (closeout.Request, bool) {
	lab.t.Helper()
	data, err := os.ReadFile(closeout.File(closeout.Dir(lab.repo.CacheDir()), lab.story, closeout.HeldSuffix))
	if errors.Is(err, os.ErrNotExist) {
		return closeout.Request{}, false
	}
	var req closeout.Request
	if err == nil {
		err = json.Unmarshal(data, &req)
	}
	if err != nil {
		lab.t.Fatal(err)
	}
	return req, true
}

// verified are the verified events in the project's event log.
func (lab *verifyLab) verified() []inbox.LoggedEvent {
	var out []inbox.LoggedEvent
	for _, e := range inbox.LoggedEvents(lab.repo) {
		if e.Kind == inbox.KindVerified {
			out = append(out, e)
		}
	}
	return out
}

// awaitVerified waits for the n-th verified event and returns it.
func (lab *verifyLab) awaitVerified(n int) inbox.LoggedEvent {
	lab.t.Helper()
	waitFor(lab.t, "the verified event", func() bool { return len(lab.verified()) >= n })
	return lab.verified()[n-1]
}

// journal is the close-out entries journaled so far.
func (lab *verifyLab) journal() []hostapi.Entry {
	lab.mu.Lock()
	defer lab.mu.Unlock()
	var out []hostapi.Entry
	for _, e := range lab.entries {
		if e.Action == closeOutAction && e.Method == closeOutMethod {
			out = append(out, e)
		}
	}
	return out
}

// saveReport stores the story's newest verify report, run now.
func (lab *verifyLab) saveReport(commit string, passed bool, stoppedAt string) {
	lab.t.Helper()
	if err := verify.SaveReport(lab.repo, verify.Report{Story: lab.story, Commit: commit, RanAt: time.Now().UTC(), Passed: passed, StoppedAt: stoppedAt}); err != nil {
		lab.t.Fatal(err)
	}
}

// S-0546 criteria 1 and 4: a request starts a job that runs the worktree's
// close-out with the asker as FLAI_AGENT and the message; a second request
// while it runs is answered with its id and starts nothing; its end is a
// verified event with the verdict and a journal entry with its duration,
// beside the start's; and a pass whose script committed keeps the report
// under the new head.
func TestACloseOutRequestRunsAJobThatEndsWithAVerifiedEvent(t *testing.T) {
	t.Parallel()
	lab := newVerifyLab(t, true)
	lab.start()
	a := lab.ask(closeout.Request{Message: "close out"})
	if !a.Started || !strings.HasPrefix(a.Job, lab.story+"-") || len(a.Job) != len(lab.story)+len("-20261031T090000Z") || a.Refused() || a.Recorded {
		t.Fatalf("the answer that starts the job: %+v", a)
	}
	again := lab.ask(closeout.Request{})
	if again.Started || again.Job != a.Job {
		t.Fatalf("a second request while the job runs: %+v, want job %s not started", again, a.Job)
	}
	if job, ok, err := closeout.ReadJob(lab.repo.CacheDir(), lab.story); err != nil || !ok || !job.Running() || job.ID != a.Job || job.By != "agent-"+lab.story {
		t.Fatalf("the running job's state: %+v %v %v", job, ok, err)
	}
	lab.saveReport("head-a", true, "")
	lab.write("next-head", "head-b\n")
	lab.release()

	e := lab.awaitVerified(1)
	want := map[string]string{inbox.FieldJob: a.Job, inbox.FieldCommit: "head-b", inbox.FieldVerdict: closeout.VerdictPassed, inbox.FieldStoppedAt: "", inbox.FieldRecorded: "false"}
	for k, v := range want {
		if e.Fields[k] != v {
			t.Errorf("the verified event's %s: %q, want %q (%+v)", k, e.Fields[k], v, e)
		}
	}
	if e.ID != lab.story || e.To != closeout.VerdictPassed || e.By != verifyServeAuthor || e.Fields[inbox.FieldDuration] == "" {
		t.Errorf("the verified event: %+v", e)
	}
	if n := len(lab.verified()); n != 1 {
		t.Errorf("one job, one verified event: %d", n)
	}
	entries := lab.journal()
	if len(entries) != 2 {
		t.Fatalf("the start and the end journaled: %+v", entries)
	}
	if s := entries[0]; s.Outcome != "started" || s.By != "agent-"+lab.story || s.Detail != lab.story+" job "+a.Job || s.Verdict != "" || s.Project != "t" {
		t.Errorf("the start entry: %+v", s)
	}
	if end := entries[1]; end.Outcome != "done" || end.Verdict != closeout.VerdictPassed || end.DurationMS <= 0 || !strings.HasPrefix(end.Detail, lab.story+" job "+a.Job+": passed in ") {
		t.Errorf("the end entry: %+v", end)
	}
	job, _, err := closeout.ReadJob(lab.repo.CacheDir(), lab.story)
	if err != nil || job.Running() || job.ExitCode == nil || *job.ExitCode != 0 || job.Verdict != closeout.VerdictPassed || job.Commit != "head-b" || job.DurationMS <= 0 {
		t.Errorf("the ended job's state: %+v %v", job, err)
	}
	lab.mu.Lock()
	kept := strings.Join(lab.kept, " ")
	lab.mu.Unlock()
	if kept != lab.story+" head-b head-a" {
		t.Errorf("the passing report kept under the commit the close-out made: %q", kept)
	}
	out, err := os.ReadFile(closeout.LogPath(lab.repo.CacheDir(), lab.story))
	if err != nil || !strings.Contains(string(out), "close-out "+lab.story+" -m close out") || !strings.Contains(string(out), "agent=agent-"+lab.story) {
		t.Errorf("the job's log: %q %v", out, err)
	}
}

// I-0384: a running job's file names the head it runs at, which closeout
// answers while it runs, and the ended job keeps it beside the head it ended
// at.
func TestARunningJobsFileHoldsTheHeadItRunsAt(t *testing.T) {
	t.Parallel()
	lab := newVerifyLab(t, true)
	lab.start()
	a := lab.ask(closeout.Request{Message: "close out"})
	waitFor(t, "the running job's head", func() bool {
		job, ok, err := closeout.ReadJob(lab.repo.CacheDir(), lab.story)
		return err == nil && ok && job.Running() && job.Head == "head-a"
	})
	p, ok, err := closeout.Running(lab.repo.CacheDir(), lab.story)
	if err != nil || !ok || p.ID != a.Job || p.Head != "head-a" || p.Started.IsZero() {
		t.Errorf("the running job's progress: %+v %v %v", p, ok, err)
	}
	lab.write("next-head", "head-b\n")
	lab.release()
	lab.awaitVerified(1)
	job, _, err := closeout.ReadJob(lab.repo.CacheDir(), lab.story)
	if err != nil || job.Running() || job.Head != "head-a" || job.Commit != "head-b" {
		t.Errorf("the ended job's heads: %+v %v", job, err)
	}
	if _, ok, err := closeout.Running(lab.repo.CacheDir(), lab.story); ok || err != nil {
		t.Errorf("an ended job is not running: %v %v", ok, err)
	}
}

// ADR-0229 §3: a close-out that exits non-zero is stopped at the step its own
// verify run names, journaled failed.
func TestACloseOutThatStopsIsStoppedAtTheStepTheRecordNames(t *testing.T) {
	t.Parallel()
	lab := newVerifyLab(t, true)
	lab.start()
	a := lab.ask(closeout.Request{})
	lab.saveReport("head-a", false, "go-test")
	lab.write("exit-code", "1\n")
	lab.release()
	e := lab.awaitVerified(1)
	if e.To != closeout.VerdictStopped || e.Fields[inbox.FieldStoppedAt] != "go-test" || e.Fields[inbox.FieldJob] != a.Job {
		t.Errorf("the verified event of a stop: %+v", e)
	}
	entries := lab.journal()
	if end := entries[len(entries)-1]; end.Outcome != "failed" || end.Verdict != closeout.VerdictStopped || !strings.Contains(end.Detail, ": stopped at go-test in ") {
		t.Errorf("the end entry of a stop: %+v", end)
	}
	lab.mu.Lock()
	defer lab.mu.Unlock()
	if len(lab.kept) != 0 {
		t.Errorf("a stop keeps nothing: %v", lab.kept)
	}
}

// ADR-0229 §5: a close-out asked at a commit the record holds a verdict for
// is answered with it and runs nothing, journaled as one end entry from the
// record and announced as recorded; fresh always runs.
func TestACloseOutTheRecordHoldsIsAnsweredWithoutAJob(t *testing.T) {
	t.Parallel()
	lab := newVerifyLab(t, true)
	ranAt := time.Date(2026, 10, 31, 9, 0, 0, 0, time.UTC)
	lab.pass.recorded = func(_ *workitem.Repo, story, worktree string, _ bool) (verify.Report, bool, error) {
		if story != lab.story || worktree != lab.worktree {
			return verify.Report{}, false, nil
		}
		return verify.Report{Story: story, Commit: "head-a", RanAt: ranAt, Passed: true}, true, nil
	}
	lab.start()
	a := lab.ask(closeout.Request{})
	if !a.Recorded || a.Started || a.Job != "" || a.Verdict != closeout.VerdictPassed || a.Commit != "head-a" || !a.RanAt.Equal(ranAt) {
		t.Fatalf("the answer from the record: %+v", a)
	}
	if _, ok, err := closeout.ReadJob(lab.repo.CacheDir(), lab.story); ok || err != nil {
		t.Errorf("no job for an answer from the record: %v %v", ok, err)
	}
	e := lab.awaitVerified(1)
	if e.Fields[inbox.FieldRecorded] != "true" || e.To != closeout.VerdictPassed || e.Fields[inbox.FieldJob] != "" || e.Fields[inbox.FieldCommit] != "head-a" || e.Fields[inbox.FieldDuration] != "" {
		t.Errorf("the verified event of an answer from the record: %+v", e)
	}
	entries := lab.journal()
	if len(entries) != 1 || entries[0].Outcome != "done" || entries[0].Verdict != closeout.VerdictPassed || entries[0].DurationMS != 0 || !strings.HasPrefix(entries[0].Detail, fromTheRecord) {
		t.Fatalf("one end entry from the record: %+v", entries)
	}

	lab.release()
	if fresh := lab.ask(closeout.Request{Fresh: true}); !fresh.Started || fresh.Recorded {
		t.Errorf("fresh runs whatever the record holds: %+v", fresh)
	}
	if e := lab.awaitVerified(2); e.Fields[inbox.FieldRecorded] != "false" || e.To != closeout.VerdictPassed {
		t.Errorf("the fresh job's verified event: %+v", e)
	}
}

// leave writes j in the lab's jobs folder as a job an earlier flai serve
// left running.
func (lab *verifyLab) leave(j closeout.Job) {
	lab.t.Helper()
	dir := closeout.Dir(lab.repo.CacheDir())
	if err := os.MkdirAll(dir, 0o755); err != nil {
		lab.t.Fatal(err)
	}
	if err := closeout.WriteJob(dir, j); err != nil {
		lab.t.Fatal(err)
	}
}

// waiting writes a request of the lab's story with message as the file of
// suffix in its jobs folder: a request, or a held one, waiting.
func (lab *verifyLab) waiting(suffix, message string) {
	lab.t.Helper()
	dir := closeout.Dir(lab.repo.CacheDir())
	data, err := json.Marshal(closeout.Request{Story: lab.story, By: "agent-" + lab.story, Message: message})
	if err == nil {
		err = os.MkdirAll(dir, 0o755)
	}
	if err == nil {
		err = os.WriteFile(closeout.File(dir, lab.story, suffix), data, 0o644)
	}
	if err != nil {
		lab.t.Fatal(err)
	}
}

// leftJob is a job of the lab's story an earlier flai serve started an hour
// ago, of kind, asked for by by, and left running.
func (lab *verifyLab) leftJob(kind, by string) closeout.Job {
	return closeout.Job{ID: lab.story + "-20261031T080000Z", Story: lab.story, Kind: kind, By: by, Started: time.Now().Add(-time.Hour).UTC()}
}

// ADR-0229 §2, ADR-0320 §5, I-0388: a job an earlier flai serve left running
// is ended interrupted at the pass's first look, journaled failed, saying it
// was asked again, and announced; flai serve asks again for it with the same
// asker, message, all, and fresh, and the job that starts runs, marked
// again, its start journaled as asked again, its end a second verified
// event.
func TestAJobLeftRunningIsEndedInterruptedWhenServeStarts(t *testing.T) {
	t.Parallel()
	lab := newVerifyLab(t, true)
	lab.release()
	left := lab.leftJob("", "agent-"+lab.story)
	left.Message, left.All, left.Fresh = "close out", true, true
	lab.leave(left)
	lab.start()
	e := lab.awaitVerified(1)
	if e.To != closeout.VerdictInterrupted || e.Fields[inbox.FieldJob] != left.ID || e.Fields[inbox.FieldCommit] != "head-a" {
		t.Errorf("the verified event of an interrupted job: %+v", e)
	}
	again := lab.awaitVerified(2)
	if again.To != closeout.VerdictPassed || again.Fields[inbox.FieldJob] == left.ID || again.Fields[inbox.FieldJob] == "" {
		t.Errorf("the verified event of the job asked again: %+v", again)
	}
	job, _, err := closeout.ReadJob(lab.repo.CacheDir(), lab.story)
	if err != nil || job.ID != again.Fields[inbox.FieldJob] || job.Running() || !job.Again || job.Kind != "" ||
		job.By != left.By || job.Message != left.Message || !job.All || !job.Fresh || job.Verdict != closeout.VerdictPassed {
		t.Errorf("the job asked again: %+v %v", job, err)
	}
	entries := lab.journal()
	if len(entries) != 3 {
		t.Fatalf("the interrupted job, then the start and the end of the one asked again: %+v", entries)
	}
	if i := entries[0]; i.Outcome != "failed" || i.Verdict != closeout.VerdictInterrupted || i.By != left.By ||
		i.Detail != lab.story+" job "+left.ID+": interrupted, flai serve stopped while it ran; asked again" {
		t.Errorf("the interrupted job journaled failed and asked again: %+v", i)
	}
	if s := entries[1]; s.Outcome != "started" || s.By != left.By || s.Detail != lab.story+" job "+job.ID+", "+askedAgainByServe {
		t.Errorf("the start of the job asked again: %+v", s)
	}
	out := lab.logged()
	if !strings.Contains(out, "close-out "+lab.story+" -m close out") || !strings.Contains(out, "fresh=1 all=1") || !strings.Contains(out, "agent="+left.By) {
		t.Errorf("the log of the job asked again:\n%s", out)
	}
	if _, err := os.Stat(closeout.File(closeout.Dir(lab.repo.CacheDir()), lab.story, closeout.RequestSuffix)); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the request asked again is left waiting: %v", err)
	}
}

// answered is flai serve's answer to the lab's story's last request.
func (lab *verifyLab) answered() closeout.Answer {
	lab.t.Helper()
	data, err := os.ReadFile(closeout.File(lab.pass.dir(), lab.story, closeout.AnswerSuffix))
	var a closeout.Answer
	if err == nil {
		err = json.Unmarshal(data, &a)
	}
	if err != nil {
		lab.t.Fatal(err)
	}
	return a
}

// slowHeadGit is headGit whose first answer closes began and waits for
// release.
type slowHeadGit struct {
	headGit
	first          *sync.Once
	began, release chan struct{}
}

func (g slowHeadGit) Run(dir, name string, args ...string) (string, error) {
	g.first.Do(func() {
		close(g.began)
		<-g.release
	})
	return g.headGit.Run(dir, name, args...)
}

// S-1105: a request made before flai serve ended the jobs an earlier one left
// waits for that: when it is taken, the story's job left running is recorded
// interrupted, whether the loop that takes the requests ends the jobs itself
// or the loop of the looks is ending them.
func TestARequestWaitsUntilAnEarlierServesJobsAreEnded(t *testing.T) {
	t.Parallel()
	newLab := func(t *testing.T) (*verifyLab, chan string) {
		t.Helper()
		lab := newVerifyLab(t, true)
		lab.release()
		lab.leave(lab.leftJob("", "agent-"+lab.story))
		lab.waiting(closeout.RequestSuffix, "waiting")
		verdict := make(chan string, 1)
		lab.pass.recorded = func(*workitem.Repo, string, string, bool) (verify.Report, bool, error) {
			j, _, err := closeout.ReadJob(lab.repo.CacheDir(), lab.story)
			verdict <- fmt.Sprintf("%s %v", j.Verdict, err)
			return verify.Report{}, false, nil
		}
		return lab, verdict
	}
	want := closeout.VerdictInterrupted + " <nil>"

	t.Run("the requests are taken first", func(t *testing.T) {
		t.Parallel()
		lab, verdict := newLab(t)
		lab.pass.takeRequests(context.Background())
		lab.wg.Wait()
		if got := <-verdict; got != want {
			t.Errorf("the job left running was %q as the request was answered, want %q", got, want)
		}
	})
	t.Run("the looks are ending the jobs", func(t *testing.T) {
		t.Parallel()
		lab, verdict := newLab(t)
		git := slowHeadGit{first: &sync.Once{}, began: make(chan struct{}), release: make(chan struct{})}
		lab.pass.o.Git = git
		lab.start()
		lab.await(git.began, "the earlier flai serve's job is being ended")
		if !requestWaits(lab.pass.dir(), lab.story) {
			t.Error("the request was taken before the job was ended")
		}
		close(git.release)
		lab.awaitVerified(2)
		if got := <-verdict; got != want {
			t.Errorf("the job left running was %q as the request was answered, want %q", got, want)
		}
	})
}

// S-1105: a job of the story that started after its request was looked at is
// answered as one running before it: a close-out by its id, a state job and
// the sync of a landing by why nothing starts beside them; and it stays the
// story's job.
func TestAJobThatStartedSinceTheRequestWasLookedAtIsAnswered(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ name, id, state, says string }{
		{name: "a close-out", id: "other-job"},
		{name: "a state job", id: "state-job", state: "integration", says: "job state-job for "},
		{name: "the sync of a landing", id: landSyncJob, says: "flai serve is syncing "},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			lab := newVerifyLab(t, true)
			lab.pass.recorded = func(*workitem.Repo, string, string, bool) (verify.Report, bool, error) {
				lab.pass.mu.Lock()
				defer lab.pass.mu.Unlock()
				lab.pass.running[lab.story] = c.id
				if c.state != "" {
					lab.pass.states[lab.story] = c.state
				}
				return verify.Report{}, false, nil
			}
			lab.waiting(closeout.RequestSuffix, "close out")
			lab.pass.takeRequests(context.Background())
			a := lab.answered()
			if a.Started || a.Held || a.Refused() != (c.says != "") || !strings.Contains(a.Reason, c.says) || c.says == "" && a.Job != c.id {
				t.Errorf("the answer: %+v, want job %s, or refused saying %q", a, c.id, c.says)
			}
			if _, ok := lab.held(); ok {
				t.Error("the request was held as though an upgrade waited")
			}
			if _, ok, err := closeout.ReadJob(lab.repo.CacheDir(), lab.story); ok || err != nil {
				t.Errorf("a job was recorded beside it: %v %v", ok, err)
			}
			if lab.pass.running[lab.story] != c.id || lab.jobs() != 0 {
				t.Errorf("the story's job is %q, %d counted; want %q left and none counted", lab.pass.running[lab.story], lab.jobs(), c.id)
			}
		})
	}
}

// ADR-0320 §5: a job that was itself asked again and is interrupted too is
// not asked again: a job is asked again at most once.
func TestAJobAskedAgainIsNotAskedAgainWhenInterruptedToo(t *testing.T) {
	t.Parallel()
	lab := newVerifyLab(t, true)
	lab.release()
	left := lab.leftJob("", "agent-"+lab.story)
	left.Again = true
	lab.leave(left)
	lab.start()
	lab.awaitVerified(1)
	time.Sleep(50 * time.Millisecond) // looks of the pass after the sweep
	if job, _, err := closeout.ReadJob(lab.repo.CacheDir(), lab.story); err != nil || job.ID != left.ID || job.Verdict != closeout.VerdictInterrupted {
		t.Errorf("a job started for a job asked again: %+v %v", job, err)
	}
	if n := len(lab.verified()); n != 1 {
		t.Errorf("one interrupted job, one verified event: %d", n)
	}
	entries := lab.journal()
	if len(entries) != 1 || strings.Contains(entries[0].Detail, "asked again") || !strings.HasSuffix(entries[0].Detail, "interrupted, flai serve stopped while it ran") {
		t.Errorf("the interrupted job's journal: %+v", entries)
	}
}

// ADR-0320 §5: an interrupted close-out whose story has a request, or a held
// request, waiting is not asked again: the one waiting runs, alone.
func TestAnInterruptedJobWithARequestWaitingIsNotAskedAgain(t *testing.T) {
	t.Parallel()
	for _, suffix := range []string{closeout.RequestSuffix, closeout.HeldSuffix} {
		t.Run(suffix, func(t *testing.T) {
			t.Parallel()
			lab := newVerifyLab(t, true)
			lab.release()
			left := lab.leftJob("", "agent-"+lab.story)
			left.Message = "left"
			lab.leave(left)
			lab.waiting(suffix, "waiting")
			lab.start()
			lab.awaitVerified(2)
			time.Sleep(50 * time.Millisecond) // looks of the pass after the job
			job, _, err := closeout.ReadJob(lab.repo.CacheDir(), lab.story)
			if err != nil || job.Message != "waiting" || job.Again || job.Running() {
				t.Errorf("the job ran %+v %v, want the waiting request's", job, err)
			}
			entries := lab.journal()
			if len(entries) != 3 || strings.Contains(entries[0].Detail, "asked again") || strings.Contains(entries[1].Detail, "asked again") {
				t.Errorf("the interrupted job and the waiting request's, alone: %+v", entries)
			}
		})
	}
}

// A job running when flai serve stops is stopped with its process group and
// left running in its state, for the next flai serve to end interrupted;
// nothing announces an end it did not reach.
func TestAJobIsStoppedWithServeAndLeftForTheNextStart(t *testing.T) {
	t.Parallel()
	lab := newVerifyLab(t, true)
	lab.start()
	if a := lab.ask(closeout.Request{}); !a.Started {
		t.Fatalf("the job did not start: %+v", a)
	}
	lab.stop()
	done := make(chan struct{})
	go func() {
		lab.wg.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("the job was not stopped with flai serve")
	}
	if job, ok, err := closeout.ReadJob(lab.repo.CacheDir(), lab.story); err != nil || !ok || !job.Running() {
		t.Errorf("the stopped job's state: %+v %v %v", job, ok, err)
	}
	if n := len(lab.verified()); n != 0 {
		t.Errorf("no verified event for a job flai serve stopped: %d", n)
	}
}

// stoppable is how many jobs the pass may stop because their story left
// review.
func (lab *verifyLab) stoppable() int {
	lab.pass.mu.Lock()
	defer lab.pass.mu.Unlock()
	return len(lab.pass.stops)
}

// ADR-0325 §1: a close-out job whose story leaves review is not stopped: its
// story's agent asked for it and waits for its verdict, which it gets.
func TestACloseOutJobWhoseStoryLeftReviewIsNotStopped(t *testing.T) {
	t.Parallel()
	lab := newVerifyLab(t, true)
	lab.toReview()
	lab.start()
	if a := lab.ask(closeout.Request{}); !a.Started {
		t.Fatalf("the job did not start: %+v", a)
	}
	lab.moveStory(workitem.InProgress)
	if n := lab.stoppable(); n != 0 {
		t.Errorf("a close-out job is stoppable for its story leaving review: %d", n)
	}
	lab.pass.stopLeft()
	lab.release()
	if e := lab.awaitVerified(1); e.To != closeout.VerdictPassed {
		t.Errorf("the verified event: %+v", e)
	}
	job, _, err := closeout.ReadJob(lab.repo.CacheDir(), lab.story)
	if err != nil || job.Verdict != closeout.VerdictPassed || job.Outcome != "" || job.StoppedAt != "" {
		t.Errorf("the close-out job: %+v %v", job, err)
	}
}

// ADR-0325 §3: a rebase and resolve job running when flai serve stops is
// stopped with it and left running in its state, not ended stopped, for the
// next flai serve to end interrupted.
func TestARebaseAndResolveStoppedWithServeIsLeftToBeEndedInterrupted(t *testing.T) {
	t.Parallel()
	lab, fake, _ := newResolveLab(t)
	began := make(chan struct{})
	lab.pass.run = holdUntilStopped(fake, closeOutArgv(lab.story), began)
	lab.start()
	if a := lab.askResolve(); !a.Started {
		t.Fatalf("the job did not start: %+v", a)
	}
	lab.await(began, "the close-out began")
	if n := lab.stoppable(); n != 1 {
		t.Errorf("the running rebase and resolve job is not stoppable: %d", n)
	}
	lab.stop()
	lab.wg.Wait()
	job, ok, err := closeout.ReadJob(lab.repo.CacheDir(), lab.story)
	if err != nil || !ok || !job.Running() || job.Outcome != "" {
		t.Fatalf("the stopped job's state: %+v %v %v", job, ok, err)
	}
	if n := len(lab.verified()); n != 0 {
		t.Errorf("no verified event for a job flai serve stopped: %d", n)
	}
	if n := lab.stoppable(); n != 0 {
		t.Errorf("a job that ended is still stoppable: %d", n)
	}
	if !lab.pass.sweep(lab.pass.dir()) {
		t.Fatal("the next flai serve's sweep is not done")
	}
	if job, _, err := closeout.ReadJob(lab.repo.CacheDir(), lab.story); err != nil || job.Verdict != closeout.VerdictInterrupted {
		t.Errorf("the job the next flai serve ended: %+v %v", job, err)
	}
}

// I-0280 (S-0671): a fresh request at a commit the record passed ran the
// worktree's script, which answered from the record and ran nothing, since
// the job dropped fresh and all for it. The job now asks the script for them
// by CLOSE_OUT_FRESH and CLOSE_OUT_ALL, never by a flag an older script would
// take for the story, and sets neither when the request does not ask.
func TestAFreshOrAllCloseOutAsksTheWorktreesScriptForThem(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name string
		req  closeout.Request
		want string
	}{
		{"fresh and all", closeout.Request{Fresh: true, All: true, Message: "close out"}, "fresh=1 all=1"},
		{"fresh", closeout.Request{Fresh: true}, "fresh=1 all="},
		{"all", closeout.Request{All: true}, "fresh= all=1"},
		{"neither", closeout.Request{}, "fresh= all="},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			lab := newVerifyLab(t, true)
			lab.release()
			lab.start()
			if a := lab.ask(c.req); !a.Started {
				t.Fatalf("the answer: %+v", a)
			}
			lab.awaitVerified(1)
			out, err := os.ReadFile(closeout.LogPath(lab.repo.CacheDir(), lab.story))
			if err != nil {
				t.Fatal(err)
			}
			lines := strings.Split(strings.TrimSpace(string(out)), "\n")
			args := "close-out " + lab.story
			if c.req.Message != "" {
				args += " -m " + c.req.Message
			}
			if lines[0] != args {
				t.Errorf("the script's arguments: no flag before the story, the story, and the message: %q", out)
			}
			if !slices.Contains(lines, c.want) {
				t.Errorf("the script's environment: want %q in %q", c.want, out)
			}
		})
	}
}

// The job's environment never carries flai serve's own CLOSE_OUT_FRESH,
// CLOSE_OUT_ALL, CLOSE_OUT_RESOLVE, or FLAI_JOB: only the request and the
// job set them (ADR-0330 §3, S-0889). It always sets FLAI_JOB to the job's
// id, so that the job's own flai stream sync is known as its own, and
// FLAI_VERIFY_PROGRESS to 1, whatever flai serve's own says, so that flai
// verify writes its steps and tiers to the job's log (S-0804).
func TestACloseOutJobDropsServesOwnFreshAndAll(t *testing.T) {
	t.Parallel()
	env := closeOutEnv([]string{"PATH=/bin", "CLOSE_OUT_FRESH=1", "CLOSE_OUT_ALL=1", "CLOSE_OUT_RESOLVE=1", closeout.JobEnv + "=S-0002-20261208T080000Z", closeout.ProgressEnv + "=0"}, "agent-S-0001", "S-0001-20261208T090000Z")
	if !slices.Equal(env, []string{"PATH=/bin", "FLAI_AGENT=agent-S-0001", closeout.JobEnv + "=S-0001-20261208T090000Z", closeout.ProgressEnv + "=1"}) {
		t.Errorf("the job's environment: %q", env)
	}
}

// S-0889, I-0424: a close-out job's script runs with FLAI_JOB naming the job,
// not flai serve's own, so that the flai stream sync it runs is known as the
// job's own, and the job's state names this flai serve, its PID and its
// start, so that a reader can tell a job whose flai serve has ended. It sets
// the host's environment, so it does not run in parallel.
func TestACloseOutJobsScriptCarriesItsIDAndTheJobNamesItsServe(t *testing.T) {
	t.Setenv(closeout.JobEnv, "S-0999-20261208T080000Z")
	lab := newVerifyLab(t, true)
	lab.release()
	lab.start()
	a := lab.ask(closeout.Request{Message: "close out"})
	if !a.Started || !strings.HasPrefix(a.Job, lab.story+"-") {
		t.Fatalf("the answer: %+v", a)
	}
	lab.awaitVerified(1)
	out, err := os.ReadFile(closeout.LogPath(lab.repo.CacheDir(), lab.story))
	if err != nil {
		t.Fatal(err)
	}
	if lines := strings.Split(strings.TrimSpace(string(out)), "\n"); !slices.Contains(lines, "job="+a.Job) {
		t.Errorf("the close-out job's script lacks %s=%s: %q", closeout.JobEnv, a.Job, out)
	}
	job, ok, err := closeout.ReadJob(lab.repo.CacheDir(), lab.story)
	if err != nil || !ok || job.ServePID != os.Getpid() || job.ServeStart != Started(os.Getpid()) {
		t.Errorf("the job's state names %d started at %d, want this flai serve, %d: %+v %v", job.ServePID, job.ServeStart, os.Getpid(), ok, err)
	}
}

// S-0889, I-0424: a rebase and resolve job's flai stream sync and its
// close-out both run with FLAI_JOB naming the job, so that the sync is known
// as the job's own, and its state names this flai serve.
func TestARebaseAndResolveJobsProcessesCarryItsID(t *testing.T) {
	t.Parallel()
	lab, fake, _ := newResolveLab(t)
	lab.start()
	a := lab.askResolve()
	if !a.Started {
		t.Fatalf("the answer: %+v", a)
	}
	job := lab.endedJob()
	if job.ServePID != os.Getpid() {
		t.Errorf("the job's state names flai serve %d, want %d", job.ServePID, os.Getpid())
	}
	calls := fake.ran()
	if len(calls) != 2 || strings.Join(calls[0].argv, " ") != syncArgv(lab.story) {
		t.Fatalf("the job ran %q, want the sync, then the close-out", argvs(calls))
	}
	for _, c := range calls {
		if !envHas(c.env, closeout.JobEnv+"="+a.Job) {
			t.Errorf("the job's %q runs without %s=%s", c.argv, closeout.JobEnv, a.Job)
		}
	}
}

// ADR-0330 §3, I-0398: a close-out job, and so the agent's close-out before
// review, never runs its script with CLOSE_OUT_RESOLVE, even when flai
// serve's own environment sets it, so its last check keeps ADR-0156's rule.
// It sets the host's environment, so it does not run in parallel.
func TestACloseOutJobsScriptHasNoResolveEvenWhenTheHostSetsIt(t *testing.T) {
	t.Setenv(closeOutResolveEnv, "1")
	lab := newVerifyLab(t, true)
	lab.release()
	lab.start()
	if a := lab.ask(closeout.Request{Message: "close out"}); !a.Started {
		t.Fatalf("the answer: %+v", a)
	}
	lab.awaitVerified(1)
	out, err := os.ReadFile(closeout.LogPath(lab.repo.CacheDir(), lab.story))
	if err != nil {
		t.Fatal(err)
	}
	if lines := strings.Split(strings.TrimSpace(string(out)), "\n"); !slices.Contains(lines, "resolve=") {
		t.Errorf("the close-out job's script has CLOSE_OUT_RESOLVE: %q", out)
	}
}

// Where the worktree has no close-out script, the job runs this flai's
// verify with --record-issues, and --all and --fresh as asked.
func TestAWorktreeWithoutTheScriptRunsFlaiVerify(t *testing.T) {
	t.Parallel()
	lab := newVerifyLab(t, false)
	stub := filepath.Join(t.TempDir(), "flai")
	if err := os.WriteFile(stub, []byte("#!/bin/sh\necho \"flai $*\"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	lab.pass.exe = func() (string, error) { return stub, nil }
	lab.start()
	lab.ask(closeout.Request{All: true, Fresh: true, Message: "unused"})
	if e := lab.awaitVerified(1); e.To != closeout.VerdictPassed {
		t.Errorf("the verified event: %+v", e)
	}
	out, err := os.ReadFile(closeout.LogPath(lab.repo.CacheDir(), lab.story))
	if err != nil || strings.TrimSpace(string(out)) != "flai verify "+lab.story+" --record-issues --all --fresh" {
		t.Errorf("the command run: %q %v", out, err)
	}
}

// A story with no worktree is refused, saying how to open it, with Open the
// narrative beside the words for the operator (ADR-0402), and nothing runs or
// is journaled.
func TestACloseOutWithNoWorktreeIsRefused(t *testing.T) {
	t.Parallel()
	lab := newVerifyLab(t, false)
	if err := os.RemoveAll(lab.worktree); err != nil {
		t.Fatal(err)
	}
	lab.start()
	a := lab.ask(closeout.Request{})
	if !a.Refused() || a.Job != "" || !strings.Contains(a.Reason, "flai stream open "+lab.story) {
		t.Fatalf("the refusal: %+v", a)
	}
	if want := []actions.Action{actions.OpenNarrative(lab.story)}; !reflect.DeepEqual(a.Actions, want) {
		t.Errorf("the refusal's actions %+v, want %+v", a.Actions, want)
	}
	if entries := lab.journal(); len(entries) != 0 {
		t.Errorf("a refusal journals no close-out: %+v", entries)
	}
}

// closeOutCall is one process a close-out job ran.
type closeOutCall struct {
	dir  string
	env  []string
	argv []string
}

// fakeCloseOut is a closeOutRunner that runs nothing: it records each call
// and answers it with answer, which may write to out; nil answers 0.
type fakeCloseOut struct {
	mu     sync.Mutex
	calls  []closeOutCall
	answer func(argv []string, out io.Writer) int
}

func (f *fakeCloseOut) run(_ context.Context, dir string, env []string, out io.Writer, argv []string) (int, error) {
	f.mu.Lock()
	f.calls = append(f.calls, closeOutCall{dir: dir, env: slices.Clone(env), argv: slices.Clone(argv)})
	answer := f.answer
	f.mu.Unlock()
	if answer == nil {
		return 0, nil
	}
	return answer(argv, out), nil
}

// argvs is the commands of calls, which a failure prints without their
// environments.
func argvs(calls []closeOutCall) [][]string {
	out := make([][]string, 0, len(calls))
	for _, c := range calls {
		out = append(out, c.argv)
	}
	return out
}

func (f *fakeCloseOut) ran() []closeOutCall {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.calls)
}

// imageDocker is a docker client on PATH that has the image when has is
// true, lists no container running, and runs nothing else.
type imageDocker struct{ has bool }

func (d imageDocker) Run(_, _ string, args ...string) (string, error) {
	if len(args) > 0 && args[0] == "ps" {
		return "", nil
	}
	if len(args) > 1 && args[0] == "image" && args[1] == "inspect" {
		if d.has {
			return `{"Id":"sha256:abc","Config":{"Labels":null}}` + "\n", nil
		}
		return "Error: No such image: " + args[len(args)-1], errors.New("exit status 1")
	}
	return "", errors.New("imageDocker answers only docker image inspect")
}

func (d imageDocker) RunInput(dir, name, _ string, args ...string) (string, error) {
	return d.Run(dir, name, args...)
}

func (imageDocker) LookPath(name string) (string, error) { return "/usr/bin/" + name, nil }

// psDocker is imageDocker whose docker ps lists running, the names of the
// containers that run, when asked for those with worktree mounted, or fails
// when failing.
type psDocker struct {
	imageDocker
	worktree, running string
	failing           bool
}

func (d psDocker) Run(dir, name string, args ...string) (string, error) {
	if len(args) == 0 || args[0] != "ps" {
		return d.imageDocker.Run(dir, name, args...)
	}
	switch {
	case d.failing:
		return "Cannot connect to the Docker daemon", errors.New("exit status 1")
	case slices.Equal(args, []string{"ps", "--filter", "volume=" + d.worktree, "--format", "{{.Names}}"}):
		return d.running, nil
	}
	return "", nil
}

func (d psDocker) RunInput(dir, name, _ string, args ...string) (string, error) {
	return d.Run(dir, name, args...)
}

// hostFlai is the flai the host's steps of a container story's close-out run.
const hostFlai = "/opt/host/bin/flai"

// newContainerLab is a verify lab whose story's agent runs on the container
// harness, the project's default agent, with its worktree linked to its
// registration in the main checkout's .git as git worktree add leaves it, the
// stub close-out script in it, docker answering for the image when has, and
// the job's processes recorded by a fake runner rather than run.
func newContainerLab(t *testing.T, has bool) (*verifyLab, *fakeCloseOut) {
	t.Helper()
	lab := newVerifyLab(t, true)
	lab.release()
	runsInContainer(t, lab)
	fake := &fakeCloseOut{}
	lab.pass.run = fake.run
	lab.pass.exe = func() (string, error) { return hostFlai, nil }
	lab.pass.o.Docker = imageDocker{has: has}
	return lab, fake
}

// runsInContainer has the project of lab run its agents on the container
// harness, whose image the host has, and the story's worktree hold its git
// pointers as git worktree add leaves them.
func runsInContainer(t *testing.T, lab *verifyLab) {
	t.Helper()
	root := lab.repo.Root
	if err := os.WriteFile(filepath.Join(root, "system-flow.yaml"), []byte("version: 1\nname: t\nkey: t\nlayout:\n  design: design\n  docs: docs\n  wip: wip\nagent:\n  harness: container\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	reg := filepath.Join(root, ".git", "worktrees", lab.story)
	if err := os.MkdirAll(reg, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(reg, "commondir"), []byte("../..\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(reg, "gitdir"), []byte(filepath.Join(lab.worktree, ".git")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	lab.write(".git", "gitdir: "+reg+"\n")
	lab.pass.o.Docker = imageDocker{has: true}
}

// sandboxImage is the image of the inner harness claude-code that the
// project's harness Sandbox, of type container, names.
const sandboxImage = "sandbox-image:1"

// sandboxConfig is the host's say about agents for a project whose list of
// harnesses holds Sandbox, of type container with an image of its own, and
// Claude Code (fast), of type claude-code, beside the host-wide container
// harness's default images (ADR-0372).
func sandboxConfig() AgentConfig {
	return AgentConfig{Listed: []config.NamedHarness{
		{Name: config.DefaultHarness, Type: harness.ClaudeCode, Enabled: true, Default: true, From: config.FromEveryProject},
		{Name: "Sandbox", Type: harness.Container, Enabled: true, From: config.FromProject, HarnessHost: config.HarnessHost{Images: map[string]string{harness.ClaudeCode: sandboxImage}}},
		{Name: "Claude Code (fast)", Type: harness.ClaudeCode, Enabled: true, From: config.FromProject},
	}}
}

// namesHarness has the project of lab name the harness its default agent
// runs on.
func namesHarness(t *testing.T, lab *verifyLab, name string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(lab.repo.Root, "system-flow.yaml"), []byte("version: 1\nname: t\nkey: t\nlayout:\n  design: design\n  docs: docs\n  wip: wip\nagent:\n  harness: "+name+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}

// I-0470, ADR-0372 § 2: the close-out of a story whose agent names a harness
// of the project's list, Sandbox, of type container, runs in a container
// from Sandbox's image, as the story's start runs it. Before S-0995 the
// close-out compared the name with container and ran on the host.
func TestANamedContainerHarnesssStoryIsClosedOutInItsContainerFromItsImage(t *testing.T) {
	t.Parallel()
	lab, fake := newContainerLab(t, true)
	namesHarness(t, lab, "Sandbox")
	lab.pass.o.Agent = func(string) AgentConfig { return sandboxConfig() }
	lab.start()
	if a := lab.ask(closeout.Request{Message: "close out"}); !a.Started {
		t.Fatalf("the job did not start: %+v", a)
	}
	if e := lab.awaitVerified(1); e.To != closeout.VerdictPassed {
		t.Errorf("the verified event: %+v", e)
	}
	calls := fake.ran()
	if len(calls) == 0 {
		t.Fatal("the job ran nothing")
	}
	whole := " " + strings.Join(calls[0].argv, " ") + " "
	for _, want := range []string{
		"docker run --rm --name flai-closeout-" + lab.story + "-",
		" --entrypoint " + harness.ImageFlai + " " + sandboxImage + " verify " + lab.story + " --record-issues ",
	} {
		if !strings.Contains(whole, want) {
			t.Errorf("the verify's docker run lacks %q:\n%s", want, whole)
		}
	}
	for _, c := range calls {
		if p := c.argv[0]; p != "docker" && p != "git" && p != hostFlai {
			t.Errorf("the host ran %q, which is neither docker, git, nor its own flai", c.argv)
		}
	}
}

// envHas says whether env holds kv.
func envHas(env []string, kv string) bool { return slices.Contains(env, kv) }

// gitEnvSaid is the part of env a failure may print: git's variables and
// FLAI_AGENT, never the host's others, which may hold secrets.
func gitEnvSaid(env []string) []string {
	return slices.DeleteFunc(slices.Clone(env), func(kv string) bool {
		return !strings.HasPrefix(kv, "GIT_") && !strings.HasPrefix(kv, "FLAI_AGENT=")
	})
}

// I-0295, ADR-0274: the close-out of a story whose agent runs in a container
// runs flai verify --record-issues in a docker container with the story's
// mounts, and runs nothing from the worktree on the host: not the worktree's
// scripts/close-out.sh, and no program under the worktree. The host runs only
// docker, git, and its own flai. On flai serve before ADR-0274 the job ran sh
// scripts/close-out.sh in the worktree on the host.
func TestAContainerStorysCloseOutRunsItsVerifyInItsContainerAndNothingFromTheWorktreeOnTheHost(t *testing.T) {
	t.Parallel()
	lab, fake := newContainerLab(t, true)
	lab.start()
	a := lab.ask(closeout.Request{Message: "close out"})
	if !a.Started {
		t.Fatalf("the job did not start: %+v", a)
	}
	if e := lab.awaitVerified(1); e.To != closeout.VerdictPassed {
		t.Errorf("the verified event: %+v", e)
	}
	calls := fake.ran()
	if len(calls) == 0 {
		t.Fatal("the job ran nothing")
	}
	for _, c := range calls {
		program := c.argv[0]
		if program == "sh" || strings.HasPrefix(program, lab.worktree) || !filepath.IsAbs(program) && strings.Contains(program, "/") || slices.Contains(c.argv, closeOutScript) {
			t.Errorf("the job ran %q on the host, from the worktree", c.argv)
		}
		if program != "docker" && program != "git" && program != hostFlai {
			t.Errorf("the host ran %q, which is neither docker, git, nor its own flai", c.argv)
		}
	}
	root := lab.repo.Root
	reg := filepath.Join(root, ".git", "worktrees", lab.story)
	verify := calls[0]
	whole := " " + strings.Join(verify.argv, " ") + " "
	for _, want := range []string{
		"docker run --rm --name flai-closeout-" + lab.story + "-",
		" -v " + lab.worktree + ":" + lab.worktree + " -w " + lab.worktree + " ",
		" -v " + filepath.Join(root, ".git") + ":" + filepath.Join(root, ".git") + ":ro ",
		" -v " + reg + ":" + reg + " ",
		" -v " + filepath.Join(root, "wip") + ":" + filepath.Join(root, "wip") + ":ro ",
		" -v " + filepath.Join(root, "system-flow.yaml") + ":" + filepath.Join(root, "system-flow.yaml") + ":ro ",
		" -e FLAI_AGENT ",
		" -e " + closeout.JobEnv + " ",
		" -e " + closeout.ProgressEnv + " ",
		" --entrypoint " + harness.ImageFlai + " " + harness.DefaultImages[harness.ClaudeCode] + " verify " + lab.story + " --record-issues ",
	} {
		if !strings.Contains(whole, want) {
			t.Errorf("the verify's docker run lacks %q:\n%s", want, whole)
		}
	}
	if !envHas(verify.env, "FLAI_AGENT=agent-"+lab.story) || !envHas(verify.env, "GIT_CONFIG_VALUE_0="+root) {
		t.Errorf("the docker client's environment lacks the asker or safe.directory: %q", gitEnvSaid(verify.env))
	}
	if !envHas(verify.env, closeout.ProgressEnv+"=1") {
		t.Errorf("the docker client's environment lacks %s=1, which the container's verify takes by name", closeout.ProgressEnv)
	}
	last := calls[len(calls)-1]
	if strings.Join(last.argv, " ") != "git status --porcelain" {
		t.Errorf("the last step: %q, want the clean worktree check", last.argv)
	}
	out, err := os.ReadFile(closeout.LogPath(lab.repo.CacheDir(), lab.story))
	if err != nil || !strings.HasSuffix(string(out), "close-out: "+lab.story+" passed every step; ready to move to review\n") {
		t.Errorf("the job's log: %q %v", out, err)
	}
}

// ADR-0274 §2, §3, ADR-0156: the host commits what is outstanding with git and
// the request's message, runs its own flai verify --sync-only, and, when main
// moved, flai stream sync and the next round in a container of its own name.
// Every git it runs names its git dir, common dir, and work tree from the main
// checkout and runs the main checkout's hooks with no fsmonitor; its own flai
// gets the hooks and fsmonitor alone.
func TestAContainerStorysCloseOutCommitsAndSyncsOnTheHost(t *testing.T) {
	t.Parallel()
	lab, fake := newContainerLab(t, true)
	statuses, syncs := []string{" M a.go\n", "", ""}, 0
	fake.answer = func(argv []string, out io.Writer) int {
		switch strings.Join(argv[1:], " ") {
		case "status --porcelain":
			s := statuses[0]
			statuses = statuses[1:]
			_, _ = io.WriteString(out, s)
		case "verify " + lab.story + " --sync-only":
			syncs++
			if syncs == 1 {
				_, _ = io.WriteString(out, "verify: "+lab.story+" stopped at sync (main has 1 commit the branch lacks)\n")
				return 1
			}
		}
		return 0
	}
	lab.start()
	lab.ask(closeout.Request{Message: "close out"})
	if e := lab.awaitVerified(1); e.To != closeout.VerdictPassed {
		t.Errorf("the verified event: %+v", e)
	}
	root := lab.repo.Root
	var got []string
	for _, c := range fake.ran() {
		switch c.argv[0] {
		case "docker":
			got = append(got, "docker "+c.argv[4])
		default:
			got = append(got, strings.Join(c.argv, " "))
		}
		hooks := envHas(c.env, "GIT_CONFIG_KEY_0=core.hooksPath") && envHas(c.env, "GIT_CONFIG_VALUE_0="+filepath.Join(root, ".git", "hooks")) &&
			envHas(c.env, "GIT_CONFIG_KEY_1=core.fsmonitor") && envHas(c.env, "GIT_CONFIG_VALUE_1=false")
		gitDir := envHas(c.env, "GIT_DIR="+filepath.Join(root, ".git", "worktrees", lab.story)) && envHas(c.env, "GIT_COMMON_DIR="+filepath.Join(root, ".git")) &&
			envHas(c.env, "GIT_WORK_TREE="+lab.worktree)
		switch c.argv[0] {
		case "git":
			if !hooks || !gitDir {
				t.Errorf("the host's %q runs without the main checkout's git dir, hooks, and no fsmonitor: %q", c.argv, gitEnvSaid(c.env))
			}
		case hostFlai:
			if !hooks || gitDir {
				t.Errorf("the host's %q should have the main checkout's hooks and no fsmonitor, and no git dir: %q", c.argv, gitEnvSaid(c.env))
			}
		}
	}
	id := strings.TrimPrefix(lab.verified()[0].Fields[inbox.FieldJob], lab.story+"-")
	want := []string{
		"docker flai-closeout-" + lab.story + "-" + id,
		"git status --porcelain", "git add -A", "git commit -m close out",
		hostFlai + " verify " + lab.story + " --sync-only",
		hostFlai + " stream sync " + lab.story,
		"docker flai-closeout-" + lab.story + "-" + id + "-r2",
		"git status --porcelain",
		hostFlai + " verify " + lab.story + " --sync-only",
		"git status --porcelain",
	}
	if !slices.Equal(got, want) {
		t.Errorf("the steps\n%q\nwant\n%q", got, want)
	}
	// S-0889: the container's verify, through the docker client, and the
	// host's flai stream sync carry the job's id, so that the sync is known
	// as the job's own
	for _, c := range fake.ran() {
		if !envHas(c.env, closeout.JobEnv+"="+lab.story+"-"+id) {
			t.Errorf("the job's %q runs without %s=%s-%s", c.argv, closeout.JobEnv, lab.story, id)
		}
	}
	out, err := os.ReadFile(closeout.LogPath(lab.repo.CacheDir(), lab.story))
	if err != nil || !strings.HasSuffix(string(out), "close-out: "+lab.story+" passed every step in round 2 of 3; ready to move to review\n") {
		t.Errorf("the job's log: %q %v", out, err)
	}
}

// I-0383: a container story's close-out asked for while its branch is behind
// main, whose first verify in the container stops at sync, commits what is
// outstanding on the host, which flai stream sync refuses, syncs, and verifies
// again in round 2, as the sync check's stop does. Before S-0798 it ended at
// flai verify with the failed report as the story's last.
func TestAContainerStorysCloseOutBehindMainSyncsAndVerifiesAgain(t *testing.T) {
	t.Parallel()
	lab, fake := newContainerLab(t, true)
	statuses, verifies := []string{" M a.go\n", "", ""}, 0
	fake.answer = func(argv []string, out io.Writer) int {
		if argv[0] == "docker" {
			verifies++
			if verifies == 1 {
				_, _ = io.WriteString(out, "verify: "+lab.story+" stopped at sync (main has 1 commit the branch lacks)\n")
				return 1
			}
			return 0
		}
		if strings.Join(argv[1:], " ") == "status --porcelain" {
			s := statuses[0]
			statuses = statuses[1:]
			_, _ = io.WriteString(out, s)
		}
		return 0
	}
	lab.start()
	lab.ask(closeout.Request{Message: "close out"})
	if e := lab.awaitVerified(1); e.To != closeout.VerdictPassed {
		t.Errorf("the verified event: %+v", e)
	}
	var got []string
	for _, c := range fake.ran() {
		if c.argv[0] == "docker" {
			got = append(got, "docker "+c.argv[4])
			continue
		}
		got = append(got, strings.Join(c.argv, " "))
	}
	id := strings.TrimPrefix(lab.verified()[0].Fields[inbox.FieldJob], lab.story+"-")
	want := []string{
		"docker flai-closeout-" + lab.story + "-" + id,
		"git status --porcelain", "git add -A", "git commit -m close out",
		hostFlai + " stream sync " + lab.story,
		"docker flai-closeout-" + lab.story + "-" + id + "-r2",
		"git status --porcelain",
		hostFlai + " verify " + lab.story + " --sync-only",
		"git status --porcelain",
	}
	if !slices.Equal(got, want) {
		t.Errorf("the steps\n%q\nwant\n%q", got, want)
	}
	out, err := os.ReadFile(closeout.LogPath(lab.repo.CacheDir(), lab.story))
	if err != nil || !strings.Contains(string(out), "close-out: the branch is behind main; flai stream sync "+lab.story+" (round 2 of 3)\n") ||
		!strings.HasSuffix(string(out), "close-out: "+lab.story+" passed every step in round 2 of 3; ready to move to review\n") {
		t.Errorf("the job's log: %q %v", out, err)
	}
}

// newContainerResolveLab is a container lab whose story is in review, with
// resolveGit as its job's git, for a rebase and resolve job.
func newContainerResolveLab(t *testing.T) (*verifyLab, *fakeCloseOut) {
	t.Helper()
	lab, fake := newContainerLab(t, true)
	lab.toReview()
	lab.pass.o.Git = &resolveGit{}
	return lab, fake
}

// I-0398, ADR-0330 §3, §4: a rebase and resolve job of a container story runs
// the host's last check with --as-acceptance, and one that passes over a main
// that moved while the tiers ran ends the close-out in round 1, its log
// ending with verify's line saying main moved and the usual pass. Before
// S-0824 its last check stopped at sync and the job synced and ran its
// container's verify again.
func TestAContainerResolveWhoseLastCheckPassesOverAMovedMainEndsInRoundOne(t *testing.T) {
	t.Parallel()
	lab, fake := newContainerResolveLab(t)
	check := hostFlai + " verify " + lab.story + " --sync-only --as-acceptance"
	fake.answer = func(argv []string, out io.Writer) int {
		if strings.Join(argv, " ") == check {
			_, _ = io.WriteString(out, "verify: sync passed (main moved by 36 paths since abc1234, none of which sends back a tier its last flai verify ran (ADR-0330))\n")
			_, _ = io.WriteString(out, "verify: "+lab.story+" passed every step\n")
		}
		return 0
	}
	lab.start()
	if a := lab.askResolve(); !a.Started {
		t.Fatalf("the answer: %+v", a)
	}
	if job := lab.endedJob(); job.Verdict != closeout.VerdictPassed || job.Outcome != closeout.OutcomeStayed {
		t.Errorf("the ended job: %+v", job)
	}
	var got []string
	for _, c := range fake.ran() {
		if c.argv[0] == "docker" {
			got = append(got, "docker")
			continue
		}
		got = append(got, strings.Join(c.argv, " "))
	}
	want := []string{syncArgv(lab.story), "docker", "git status --porcelain", check, "git status --porcelain"}
	if !slices.Equal(got, want) {
		t.Errorf("the steps\n%q\nwant\n%q", got, want)
	}
	log := lab.logged()
	if strings.Contains(log, "(round 2 of") || !strings.Contains(log, "main moved by 36 paths") ||
		!strings.Contains(log, "close-out: flai verify "+lab.story+" --sync-only --as-acceptance\n") ||
		!strings.Contains(log, "close-out: "+lab.story+" passed every step; ready to move to review\n") {
		t.Errorf("the job's log:\n%s", log)
	}
}

// ADR-0330 §5: a container story's rebase and resolve whose last check
// stops on a tier main sends back syncs and runs round 2, its round line
// naming the tiers and paths the check named.
func TestAContainerResolveWhoseLastCheckSendsBackATierNamesItInTheRoundLine(t *testing.T) {
	t.Parallel()
	lab, fake := newContainerResolveLab(t)
	check, checks := hostFlai+" verify "+lab.story+" --sync-only --as-acceptance", 0
	fake.answer = func(argv []string, out io.Writer) int {
		if strings.Join(argv, " ") == check {
			checks++
			if checks == 1 {
				_, _ = io.WriteString(out, "verify: "+lab.story+" stopped at sync (sends back integration for flai/x.go)\n")
				return 1
			}
		}
		return 0
	}
	lab.start()
	if a := lab.askResolve(); !a.Started {
		t.Fatalf("the answer: %+v", a)
	}
	if job := lab.endedJob(); job.Verdict != closeout.VerdictPassed {
		t.Errorf("the ended job: %+v", job)
	}
	log := lab.logged()
	if !strings.Contains(log, "close-out: main moved during the run and sends back integration for flai/x.go; flai stream sync "+lab.story+" (round 2 of 3)\n") ||
		!strings.Contains(log, "close-out: "+lab.story+" passed every step in round 2 of 3; ready to move to review\n") {
		t.Errorf("the job's log:\n%s", log)
	}
}

// A container story's close-out whose every verify stops at sync stops at
// flai verify after the last round, and one whose sync fails stops at flai
// stream sync, in the round the sync began.
func TestAContainerStorysCloseOutBehindMainStopsAfterTheRoundsOrAtAFailedSync(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name     string
		syncCode int
		last     string
		syncs    int
	}{
		{"every verify stops at sync", 0, "stopped at flai verify in round 3 of 3 (exit 1)", 2},
		{"the sync fails", 1, "stopped at flai stream sync in round 2 of 3 (exit 1)", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			lab, fake := newContainerLab(t, true)
			fake.answer = func(argv []string, out io.Writer) int {
				switch {
				case argv[0] == "docker":
					_, _ = io.WriteString(out, "verify: "+lab.story+" stopped at sync (main has 1 commit the branch lacks)\n")
					return 1
				case strings.Join(argv[1:], " ") == "stream sync "+lab.story:
					return tc.syncCode
				}
				return 0
			}
			lab.start()
			lab.ask(closeout.Request{Message: "close out"})
			if e := lab.awaitVerified(1); e.To == closeout.VerdictPassed {
				t.Errorf("the verified event: %+v", e)
			}
			syncs := 0
			for _, c := range fake.ran() {
				if strings.Join(c.argv, " ") == hostFlai+" stream sync "+lab.story {
					syncs++
				}
			}
			if syncs != tc.syncs {
				t.Errorf("the host synced %d times, want %d: %q", syncs, tc.syncs, argvs(fake.ran()))
			}
			out, err := os.ReadFile(closeout.LogPath(lab.repo.CacheDir(), lab.story))
			if err != nil || !strings.HasSuffix(string(out), "close-out: "+lab.story+" "+tc.last+"\n") {
				t.Errorf("the job's log: %q %v", out, err)
			}
		})
	}
}

// As the script does, a container story's close-out with something
// outstanding and no message stops at the commit, and commits nothing.
func TestAContainerStorysCloseOutWithChangesAndNoMessageStopsAtTheCommit(t *testing.T) {
	t.Parallel()
	lab, fake := newContainerLab(t, true)
	fake.answer = func(argv []string, out io.Writer) int {
		if strings.Join(argv, " ") == "git status --porcelain" {
			_, _ = io.WriteString(out, "?? new.go\n")
		}
		return 0
	}
	lab.start()
	lab.ask(closeout.Request{})
	if e := lab.awaitVerified(1); e.To != closeout.VerdictFailed {
		t.Errorf("the verified event: %+v", e)
	}
	for _, c := range fake.ran() {
		if c.argv[0] == "git" && c.argv[1] != "status" {
			t.Errorf("committed with no message: %q", c.argv)
		}
	}
	out, _ := os.ReadFile(closeout.LogPath(lab.repo.CacheDir(), lab.story))
	if !strings.Contains(string(out), "uncommitted changes and no message") || !strings.HasSuffix(string(out), "stopped at commit (exit 1)\n") {
		t.Errorf("the job's log: %q", out)
	}
}

// ADR-0274 §5: a container story whose image is not on this host is not
// closed out on the host instead: the job runs nothing, its verdict is
// failed, and its log and journal say how to build the image. With no image
// jobs, outside flai serve's run, that is Make the image (images.ensure) (ADR-0295).
func TestAContainerStorysCloseOutWithNoImageFailsAndRunsNothing(t *testing.T) {
	t.Parallel()
	lab, fake := newContainerLab(t, false)
	lab.start()
	lab.ask(closeout.Request{Message: "close out"})
	if e := lab.awaitVerified(1); e.To != closeout.VerdictFailed {
		t.Errorf("the verified event: %+v", e)
	}
	if calls := fake.ran(); len(calls) != 0 {
		t.Errorf("a story with no image ran %q", argvs(calls))
	}
	out, _ := os.ReadFile(closeout.LogPath(lab.repo.CacheDir(), lab.story))
	if !strings.Contains(string(out), "nothing runs on the host") || !strings.Contains(string(out), "**Make the image**") {
		t.Errorf("the job's log: %q", out)
	}
	entries := lab.journal()
	if end := entries[len(entries)-1]; end.Verdict != closeout.VerdictFailed || !strings.Contains(end.Detail, "**Make the image**") {
		t.Errorf("the end entry: %+v", end)
	}
}

// madeDocker is a docker client on PATH whose image is missing until made is
// set, as an image job's ensure sets it, and is on the host after, labelled
// with this flai's version; it runs nothing else.
type madeDocker struct{ made *atomic.Bool }

func (d madeDocker) Run(dir, name string, args ...string) (string, error) {
	if len(args) > 1 && args[0] == "image" && args[1] == "inspect" && d.made.Load() {
		return `{"Id":"sha256:abc","Config":{"Labels":{"` + agentimage.LabelFlai + `":"` + buildinfo.Get().Version + `"}}}` + "\n", nil
	}
	return imageDocker{has: false}.Run(dir, name, args...)
}

func (d madeDocker) RunInput(dir, name, _ string, args ...string) (string, error) {
	return d.Run(dir, name, args...)
}

func (madeDocker) LookPath(name string) (string, error) { return "/usr/bin/" + name, nil }

// verifyImageJobs is an image job runner whose ensure fails with fail, or
// else sets made, which makes a madeDocker's image; it ends with the test.
func verifyImageJobs(t *testing.T, made *atomic.Bool, fail error) *imageJobRunner {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	ensure := func(_ context.Context, _ string, images []agentimage.Image, log io.Writer) ([]agentimage.Outcome, error) {
		_, _ = fmt.Fprintf(log, "fake ensure of %d images\n", len(images))
		if fail != nil {
			return nil, fail
		}
		made.Store(true)
		return nil, nil
	}
	r := newImageJobRunner(ctx, imageJobOptions{Dir: Dir(t.TempDir()).imageJobsDir(), Ensure: ensure})
	t.Cleanup(func() {
		cancel()
		r.drain()
	})
	return r
}

// newImageJobContainerLab is a container lab whose story's image is missing
// until its verify pass's image job, whose ensure fails with fail, or else
// makes it, has run; with the runner and whether the image was made.
func newImageJobContainerLab(t *testing.T, fail error) (*verifyLab, *fakeCloseOut, *imageJobRunner, *atomic.Bool) {
	t.Helper()
	lab, fake := newContainerLab(t, false)
	made := &atomic.Bool{}
	jobs := verifyImageJobs(t, made, fail)
	lab.pass.o.Docker = madeDocker{made: made}
	lab.pass.o.imageJobs = jobs
	return lab, fake, jobs, made
}

// S-0751 criterion 1, ADR-0295 §5: a container story's close-out whose image
// is missing asks flai serve's image job for it, under the main checkout,
// rather than refuse; its verify runs in the image the job made, and its
// verdict, passed, and its verified event come after the job. Its log names
// the job it waited for. Before S-0751 the close-out failed, naming make
// agent-images.
func TestAContainerCloseOutsVerifyWaitsForTheImageJobAndPasses(t *testing.T) {
	t.Parallel()
	lab, fake, jobs, made := newImageJobContainerLab(t, nil)
	var madeAtVerify atomic.Bool
	fake.answer = func(argv []string, _ io.Writer) int {
		if argv[0] == "docker" {
			madeAtVerify.Store(made.Load())
		}
		return 0
	}
	lab.start()
	lab.ask(closeout.Request{Message: "close out"})
	if e := lab.awaitVerified(1); e.To != closeout.VerdictPassed {
		t.Errorf("the verified event: %+v", e)
	}
	last, ok := jobs.lastJob(lab.repo.Root)
	if !ok || last.Outcome != imageJobPassed {
		t.Fatalf("the image job of the main checkout: %+v %v, want one passed", last, ok)
	}
	if calls := fake.ran(); len(calls) == 0 || calls[0].argv[0] != "docker" || !madeAtVerify.Load() {
		t.Errorf("the verify did not run in the container once the image was made: %q", argvs(calls))
	}
	out, err := os.ReadFile(closeout.LogPath(lab.repo.CacheDir(), lab.story))
	for _, want := range []string{"waiting for flai serve's image job " + last.ID, last.Log, "the image job " + last.ID + " passed"} {
		if err != nil || !strings.Contains(string(out), want) {
			t.Errorf("the job's log lacks %q: %q %v", want, out, err)
		}
	}
	if !strings.HasSuffix(string(out), "close-out: "+lab.story+" passed every step; ready to move to review\n") {
		t.Errorf("the job's log: %q", out)
	}
}

// S-0751 criterion 4: a close-out whose image job fails fails, at its first
// step, with the job's cause, its failing step, and its log, and runs
// nothing; it names Make the image, not make agent-images.
func TestAContainerCloseOutsVerifyFailsWithTheImageJobsCauseAndLog(t *testing.T) {
	t.Parallel()
	step := "pull ghcr.io/bytepunx/flai-agent-claude-code"
	lab, fake, jobs, _ := newImageJobContainerLab(t, &agentimage.StepError{Step: step, Tries: 1, Said: "no space left on device", Err: errors.New("exit status 1")})
	lab.start()
	lab.ask(closeout.Request{Message: "close out"})
	if e := lab.awaitVerified(1); e.To != closeout.VerdictFailed {
		t.Errorf("the verified event: %+v", e)
	}
	if calls := fake.ran(); len(calls) != 0 {
		t.Errorf("a close-out whose image job failed ran %q", argvs(calls))
	}
	last, ok := jobs.lastJob(lab.repo.Root)
	if !ok || last.Outcome != imageJobFailed {
		t.Fatalf("the image job of the main checkout: %+v %v, want one failed", last, ok)
	}
	out, _ := os.ReadFile(closeout.LogPath(lab.repo.CacheDir(), lab.story))
	said := string(out)
	for _, want := range []string{"stopped at the container check", last.ID, step, "no space left on device", last.Log, "**Make the image**"} {
		if !strings.Contains(said, want) {
			t.Errorf("the job's log lacks %q: %q", want, said)
		}
	}
	if strings.Contains(said, "make agent-images") {
		t.Errorf("the job's log names make agent-images: %q", said)
	}
	entries := lab.journal()
	if end := entries[len(entries)-1]; end.Verdict != closeout.VerdictFailed || !strings.Contains(end.Detail, last.Log) {
		t.Errorf("the end entry: %+v", end)
	}
}

// ADR-0274 §6: a story whose agent runs on any other harness keeps the job it
// had: sh scripts/close-out.sh with the message, in the worktree.
func TestAHostHarnessStorysCloseOutStillRunsTheScript(t *testing.T) {
	t.Parallel()
	lab := newVerifyLab(t, true)
	lab.release()
	fake := &fakeCloseOut{}
	lab.pass.run = fake.run
	lab.pass.o.Docker = imageDocker{has: true}
	lab.start()
	lab.ask(closeout.Request{Message: "close out"})
	lab.awaitVerified(1)
	calls := fake.ran()
	if len(calls) != 1 || calls[0].dir != lab.worktree || !slices.Equal(calls[0].argv, []string{"sh", closeOutScript, lab.story, "-m", "close out"}) {
		t.Errorf("a host-harness story's close-out: %+v", argvs(calls))
	}
}

// readText is the content of the file at path.
func readText(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// writeText writes content to the file at path, making its folder.
func writeText(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// gitPointerFiles is a main checkout with story S-0001's registration and
// worktree, their git pointers as git worktree add leaves them.
type gitPointerFiles struct {
	root, story, worktree, reg string
	dotGit, gitdir, commondir  string
}

// newGitPointerFiles makes the main checkout and the story's pointers.
func newGitPointerFiles(t *testing.T) gitPointerFiles {
	t.Helper()
	root, story := t.TempDir(), "S-0001"
	worktree := filepath.Join(root, ".flai-cache", "worktrees", story)
	reg := filepath.Join(root, ".git", "worktrees", story)
	f := gitPointerFiles{root: root, story: story, worktree: worktree, reg: reg,
		dotGit: filepath.Join(worktree, ".git"), gitdir: filepath.Join(reg, "gitdir"), commondir: filepath.Join(reg, "commondir")}
	writeText(t, f.dotGit, "gitdir: "+reg+"\n")
	writeText(t, f.gitdir, f.dotGit+"\n")
	writeText(t, f.commondir, "../..\n")
	return f
}

// right fails the test unless each pointer holds git's own form.
func (f gitPointerFiles) right(t *testing.T) {
	t.Helper()
	for path, want := range map[string]string{f.dotGit: "gitdir: " + f.reg + "\n", f.gitdir: f.dotGit + "\n", f.commondir: "../..\n"} {
		if info, err := os.Lstat(path); err != nil || !info.Mode().IsRegular() {
			t.Errorf("%s is not a file: %v %v", path, info, err)
		}
		if got := readText(t, path); got != want {
			t.Errorf("%s holds %q, want %q", path, got, want)
		}
	}
	if err := gitPointers(f.root, f.story, f.worktree); err != nil {
		t.Errorf("gitPointers after the repair: %v", err)
	}
}

// S-1057 criteria 1 and 3: flai serve writes each git pointer that names
// anything but the main checkout's, in git's own form, says what it named and
// what it wrote, and replaces a link the container planted rather than
// writing through it. Before S-1057 the host refused and named git worktree
// repair.
func TestPutGitPointersRightWritesEachWrongPointerAndSaysWhatItNamed(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name  string
		wrong func(t *testing.T, f gitPointerFiles) (file, was, wrote string)
	}{
		{"the worktree's .git names another git dir", func(t *testing.T, f gitPointerFiles) (string, string, string) {
			evil := "gitdir: " + filepath.Join(f.worktree, "evil.git")
			writeText(t, f.dotGit, evil+"\n")
			return f.dotGit, fmt.Sprintf("named %q", evil), "gitdir: " + f.reg
		}},
		{"the registration's gitdir names another worktree", func(t *testing.T, f gitPointerFiles) (string, string, string) {
			evil := filepath.Join(f.root, "elsewhere", ".git")
			writeText(t, f.gitdir, evil+"\n")
			return f.gitdir, fmt.Sprintf("named %q", evil), f.dotGit
		}},
		{"the registration's gitdir is missing", func(t *testing.T, f gitPointerFiles) (string, string, string) {
			if err := os.Remove(f.gitdir); err != nil {
				t.Fatal(err)
			}
			return f.gitdir, "was missing", f.dotGit
		}},
		{"the registration's commondir names another .git", func(t *testing.T, f gitPointerFiles) (string, string, string) {
			evil := filepath.Join(f.worktree, "evil.git")
			writeText(t, f.commondir, evil+"\n")
			return f.commondir, fmt.Sprintf("named %q", evil), "../.."
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			f := newGitPointerFiles(t)
			file, was, wrote := c.wrong(t, f)
			fixes, err := putGitPointersRight(f.root, f.story, f.worktree, noContainer)
			want := []gitPointerFix{{File: file, Was: was, Wrote: wrote}}
			if err != nil || !reflect.DeepEqual(fixes, want) {
				t.Fatalf("the repair: %+v %v, want %+v", fixes, err, want)
			}
			if line := fixes[0].String(); line != fmt.Sprintf("%s %s; flai serve wrote %q", file, was, wrote) {
				t.Errorf("the log line: %q", line)
			}
			f.right(t)
			if again, err := putGitPointersRight(f.root, f.story, f.worktree, noContainer); err != nil || len(again) != 0 {
				t.Errorf("a second repair: %+v %v, want nothing written", again, err)
			}
		})
	}
	t.Run("the worktree's .git is a link to a file outside", func(t *testing.T) {
		t.Parallel()
		f := newGitPointerFiles(t)
		outside := filepath.Join(t.TempDir(), "outside")
		writeText(t, outside, "gitdir: "+f.reg+"\n")
		if err := os.Remove(f.dotGit); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(outside, f.dotGit); err != nil {
			t.Skipf("links cannot be made here: %v", err)
		}
		fixes, err := putGitPointersRight(f.root, f.story, f.worktree, noContainer)
		want := []gitPointerFix{{File: f.dotGit, Was: fmt.Sprintf("was a link to %q", outside), Wrote: "gitdir: " + f.reg}}
		if err != nil || !reflect.DeepEqual(fixes, want) {
			t.Fatalf("the repair: %+v %v, want %+v", fixes, err, want)
		}
		f.right(t)
		if got := readText(t, outside); got != "gitdir: "+f.reg+"\n" {
			t.Errorf("the repair wrote through the link to %s: %q", outside, got)
		}
	})
}

// noContainer is putGitPointersRight's busy when no container of the story
// runs.
func noContainer() (string, error) { return "", nil }

// S-1057 criteria 1 and 2: pointers that are right are left as they are, and
// whether a container runs is not asked while nothing needs writing.
func TestPutGitPointersRightLeavesRightPointersAlone(t *testing.T) {
	t.Parallel()
	f := newGitPointerFiles(t)
	old := time.Now().Add(-time.Hour).Truncate(time.Second)
	for _, path := range []string{f.dotGit, f.gitdir, f.commondir} {
		if err := os.Chtimes(path, old, old); err != nil {
			t.Fatal(err)
		}
	}
	asked := func() (string, error) {
		t.Error("whether a container runs was asked though nothing needs writing")
		return "its agent's", nil
	}
	if fixes, err := putGitPointersRight(f.root, f.story, f.worktree, asked); err != nil || len(fixes) != 0 {
		t.Errorf("the repair: %+v %v, want nothing written", fixes, err)
	}
	for _, path := range []string{f.dotGit, f.gitdir, f.commondir} {
		if info, err := os.Stat(path); err != nil || !info.ModTime().Equal(old) {
			t.Errorf("%s was written: %v %v", path, info, err)
		}
	}
	f.right(t)
}

// S-1057: flai serve cannot make a registration again, so one that is
// missing, or a link the container planted in its place, is refused in plain
// words, naming no command, and nothing is written.
func TestPutGitPointersRightRefusesARegistrationThatIsNotAFolder(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name  string
		wrong func(t *testing.T, f gitPointerFiles)
	}{
		{"missing", func(t *testing.T, f gitPointerFiles) {
			if err := os.RemoveAll(f.reg); err != nil {
				t.Fatal(err)
			}
		}},
		{"a link to a folder elsewhere", func(t *testing.T, f gitPointerFiles) {
			elsewhere := filepath.Join(t.TempDir(), "reg")
			if err := os.Rename(f.reg, elsewhere); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(elsewhere, f.reg); err != nil {
				t.Skipf("links cannot be made here: %v", err)
			}
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			f := newGitPointerFiles(t)
			evil := "gitdir: " + filepath.Join(f.worktree, "evil.git") + "\n"
			writeText(t, f.dotGit, evil)
			c.wrong(t, f)
			fixes, err := putGitPointersRight(f.root, f.story, f.worktree, noContainer)
			if err == nil || len(fixes) != 0 || !strings.Contains(err.Error(), f.reg+" in the main checkout is missing or is not a folder") || strings.Contains(err.Error(), "git worktree") {
				t.Fatalf("the repair: %+v %v", fixes, err)
			}
			if got := readText(t, f.dotGit); got != evil {
				t.Errorf("the worktree's .git was written: %q", got)
			}
		})
	}
}

// ADR-0274 §3, S-1057 criterion 1: a request for a container story's
// close-out whose worktree .git file or registration's commondir the
// container pointed elsewhere puts them right and goes on to the job, rather
// than refuse.
func TestAContainerStorysCloseOutPutsRedirectedGitFilesRight(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name  string
		write func(lab *verifyLab, evil string)
	}{
		{"the worktree's .git file", func(lab *verifyLab, evil string) { lab.write(".git", "gitdir: "+evil+"\n") }},
		{"the registration's commondir", func(lab *verifyLab, evil string) {
			writeText(lab.t, filepath.Join(lab.repo.Root, ".git", "worktrees", lab.story, "commondir"), evil+"\n")
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			lab, fake := newContainerLab(t, true)
			evil := filepath.Join(lab.worktree, "evil.git")
			if err := os.MkdirAll(evil, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := gitPointers(lab.repo.Root, lab.story, lab.worktree); err != nil {
				t.Fatalf("the files as git worktree add leaves them: %v", err)
			}
			c.write(lab, evil)
			lab.start()
			if a := lab.ask(closeout.Request{Message: "close out"}); a.Refused() {
				t.Fatalf("the request was refused: %+v", a)
			}
			if e := lab.awaitVerified(1); e.To != closeout.VerdictPassed {
				t.Errorf("the verified event: %+v", e)
			}
			if err := gitPointers(lab.repo.Root, lab.story, lab.worktree); err != nil {
				t.Errorf("the pointers after the request: %v", err)
			}
			if calls := fake.ran(); len(calls) == 0 || calls[0].argv[0] != "docker" {
				t.Errorf("the job's first step: %q", argvs(calls))
			}
		})
	}
}

// S-1057 criteria 1 and 3: a container story's close-out job puts a pointer
// the container changed right before its first step, and its log says what
// the pointer named and what flai serve wrote.
func TestAContainerCloseOutPutsItsGitPointersRightBeforeItsFirstStep(t *testing.T) {
	t.Parallel()
	lab, fake := newContainerLab(t, true)
	commondir := filepath.Join(lab.pass.e.Root, ".git", "worktrees", lab.story, "commondir")
	evil := filepath.Join(lab.worktree, "evil.git")
	writeText(t, commondir, evil+"\n")
	var first sync.Once
	var atFirst error
	fake.answer = func(_ []string, _ io.Writer) int {
		first.Do(func() { atFirst = gitPointers(lab.pass.e.Root, lab.story, lab.worktree) })
		return 0
	}
	// the lab's repo was opened before its manifest named the container harness
	repo, err := workitem.Open(lab.repo.Root)
	if err != nil {
		t.Fatal(err)
	}
	ca := lab.pass.containerAgentOf(repo, lab.story)
	if ca == nil {
		t.Fatal("the lab's story should run on the container harness")
	}
	c := &containerCloseOut{p: lab.pass, agent: *ca, story: lab.story, worktree: lab.worktree, req: closeout.Request{Story: lab.story, Message: "close out"}, id: "1"}
	var out strings.Builder
	if code, err := c.run(context.Background(), &out); code != 0 || err != nil {
		t.Fatalf("the job: %d %v\n%s", code, err, out.String())
	}
	if atFirst != nil {
		t.Errorf("the pointers at the job's first step: %v", atFirst)
	}
	if want := fmt.Sprintf("close-out: %s named %q; flai serve wrote %q\n", commondir, evil, "../.."); !strings.HasPrefix(out.String(), want) {
		t.Errorf("the job's log does not begin with %q: %q", want, out.String())
	}
	if got := readText(t, commondir); got != "../..\n" {
		t.Errorf("the commondir after the job: %q", got)
	}
}

// S-1057 criterion 2: while the story's agent's container runs, flai serve
// puts no pointer right, as the container can write it again: the request is
// refused in words that say a container of the story runs and that it can be
// asked again once it stopped, with no command, and nothing is written.
func TestACloseOutRefusesToPutGitPointersRightWhileTheAgentsContainerRuns(t *testing.T) {
	t.Parallel()
	lab, fake := newContainerLab(t, true)
	lab.pass.o.Dir = Dir(t.TempDir())
	agent := exec.Command("sleep", "30")
	Detach(agent)
	if err := agent.Start(); err != nil {
		t.Skipf("no sleep to stand in for the agent: %v", err)
	}
	t.Cleanup(func() { _ = agent.Process.Kill(); _ = agent.Wait() })
	pid := agent.Process.Pid
	lab.pass.o.Dir.updateAgent(lab.pass.e.Root, func(s *AgentState) {
		s.put(&AgentRun{Story: lab.story, Agent: "builder-" + lab.story, PID: pid, Start: Started(pid), Started: time.Now().UTC().Format(time.RFC3339)})
	})
	if got, err := lab.pass.storyContainer(lab.story, lab.worktree); err != nil || got != "its agent's" {
		t.Fatalf("the story's container: %q %v, want its agent's", got, err)
	}
	evil := "gitdir: " + filepath.Join(lab.worktree, "evil.git") + "\n"
	lab.write(".git", evil)
	lab.start()
	a := lab.ask(closeout.Request{Message: "close out"})
	for _, want := range []string{"a container of " + lab.story + " is running, its agent's", "cannot put its git pointers right", "ask again once it has stopped"} {
		if !a.Refused() || !strings.Contains(a.Reason, want) {
			t.Errorf("the answer lacks %q: %+v", want, a)
		}
	}
	if strings.Contains(a.Reason, "git worktree repair") {
		t.Errorf("the answer names a command: %q", a.Reason)
	}
	if got := readText(t, filepath.Join(lab.worktree, ".git")); got != evil {
		t.Errorf("the worktree's .git was written while the container ran: %q", got)
	}
	if calls := fake.ran(); len(calls) != 0 {
		t.Errorf("a refused request ran %q", argvs(calls))
	}
}

// S-1057 criterion 2: a container of the story other than its agent's, a
// close-out's left running across a restart of flai serve or a checks run's,
// holds the repair back as the agent's does: docker ps lists it with the
// story's worktree mounted, the request is refused naming it, in words with
// no command, and nothing is written or run. A container client that cannot
// answer refuses too.
func TestACloseOutRefusesToPutGitPointersRightWhileAnyContainerOfTheStoryRuns(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name    string
		running func(story string) string // what docker ps lists
		failing bool
		want    func(story string) []string
	}{
		{"a close-out's container", func(story string) string { return "flai-closeout-" + story + "-20261228T000000Z\n" }, false, func(story string) []string {
			return []string{"a container of " + story + " is running, flai-closeout-" + story + "-20261228T000000Z,", "cannot put its git pointers right", "ask again once it has stopped"}
		}},
		{"a check's container", func(story string) string { return "flai-check-" + story + "-1\n" }, false, func(story string) []string {
			return []string{"a container of " + story + " is running, flai-check-" + story + "-1,", "ask again once it has stopped"}
		}},
		{"a container client that cannot answer", func(string) string { return "" }, true, func(story string) []string {
			return []string{"cannot tell whether a container of " + story + " is running", "docker could not list the containers that run", "ask again once the container client answers"}
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			lab, fake := newContainerLab(t, true)
			lab.pass.o.Docker = psDocker{imageDocker: imageDocker{has: true}, worktree: lab.worktree, running: c.running(lab.story), failing: c.failing}
			evil := "gitdir: " + filepath.Join(lab.worktree, "evil.git") + "\n"
			lab.write(".git", evil)
			lab.start()
			a := lab.ask(closeout.Request{Message: "close out"})
			for _, want := range c.want(lab.story) {
				if !a.Refused() || !strings.Contains(a.Reason, want) {
					t.Errorf("the answer lacks %q: %+v", want, a)
				}
			}
			if strings.Contains(a.Reason, "git worktree") {
				t.Errorf("the answer names a command: %q", a.Reason)
			}
			if got := readText(t, filepath.Join(lab.worktree, ".git")); got != evil {
				t.Errorf("the worktree's .git was written: %q", got)
			}
			if calls := fake.ran(); len(calls) != 0 {
				t.Errorf("a refused request ran %q", argvs(calls))
			}
		})
	}
}

// S-1057 criterion 3: the pointers a request puts right, before it reads the
// record, begin the log of the job it starts, a close-out's as close-out:
// lines and a rebase and resolve's as resolve: lines before its rebase step,
// each saying what the pointer named and what flai serve wrote; the job's own
// repair then finds nothing to write. Before this the request's repair was in
// flai serve's journal alone.
func TestTheGitPointersARequestPutsRightBeginItsJobsLog(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name, source, before string
		lab                  func(t *testing.T) (*verifyLab, *fakeCloseOut)
		ask                  func(lab *verifyLab) closeout.Answer
	}{
		{"a close-out", "close-out", "close-out: flai verify ", func(t *testing.T) (*verifyLab, *fakeCloseOut) { return newContainerLab(t, true) },
			func(lab *verifyLab) closeout.Answer { return lab.ask(closeout.Request{Message: "close out"}) }},
		{"a rebase and resolve", closeout.SourceResolve, " step started rebase\n", newContainerResolveLab,
			func(lab *verifyLab) closeout.Answer { return lab.askResolve() }},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			lab, _ := c.lab(t)
			commondir := filepath.Join(lab.pass.e.Root, ".git", "worktrees", lab.story, "commondir")
			evil := filepath.Join(lab.worktree, "evil-common")
			writeText(t, commondir, evil+"\n")
			lab.start()
			if a := c.ask(lab); !a.Started {
				t.Fatalf("the job did not start: %+v", a)
			}
			if job := lab.endedJob(); job.Verdict != closeout.VerdictPassed {
				t.Errorf("the ended job: %+v", job)
			}
			log := lab.logged()
			line := fmt.Sprintf("%s: %s named %q; flai serve wrote %q\n", c.source, commondir, evil, "../..")
			at, before := strings.Index(log, line), strings.Index(log, c.before)
			if at < 0 || before < 0 || at > before {
				t.Errorf("the job's log does not say %q before %q:\n%s", line, c.before, log)
			}
			if n := strings.Count(log, "flai serve wrote"); n != 1 {
				t.Errorf("the job's log says %d pointers written, want 1:\n%s", n, log)
			}
			if got := readText(t, commondir); got != "../..\n" {
				t.Errorf("the commondir after the job: %q", got)
			}
		})
	}
}

// S-1057 criterion 4: a pointer the container changes during the job, after
// flai serve put it right, is still refused before the commit and before the
// sync, in words that name no command and say the next request puts it
// right, and the host runs no git through it.
func TestAPointerChangedDuringTheJobIsStillRefused(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name, at string
		last     []string // the start of the last command the job ran
		answer   func(lab *verifyLab, evil string) func(argv []string, out io.Writer) int
	}{
		{"before the commit", "commit", []string{"docker"}, func(lab *verifyLab, evil string) func([]string, io.Writer) int {
			return func(argv []string, _ io.Writer) int {
				if argv[0] == "docker" {
					_ = os.WriteFile(filepath.Join(lab.worktree, ".git"), []byte(evil), 0o644)
				}
				return 0
			}
		}},
		{"before the sync", "flai stream sync", []string{"git", "status"}, func(lab *verifyLab, evil string) func([]string, io.Writer) int {
			return func(argv []string, out io.Writer) int {
				switch {
				case argv[0] == "docker":
					_, _ = fmt.Fprintf(out, "verify: %s stopped at sync (sends back unit)\n", lab.story)
					return 1
				case argv[0] == "git" && argv[1] == "status":
					_ = os.WriteFile(filepath.Join(lab.worktree, ".git"), []byte(evil), 0o644)
				}
				return 0
			}
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			lab, fake := newContainerLab(t, true)
			evil := "gitdir: " + filepath.Join(lab.worktree, "evil.git") + "\n"
			fake.answer = c.answer(lab, evil)
			lab.start()
			lab.ask(closeout.Request{Message: "close out"})
			if e := lab.awaitVerified(1); e.To != closeout.VerdictFailed {
				t.Errorf("the verified event: %+v", e)
			}
			said := readText(t, closeout.LogPath(lab.repo.CacheDir(), lab.story))
			for _, want := range []string{"stopped at " + c.at, "only " + lab.story + "'s container could have changed it during the job", "the next close-out or rebase and resolve of " + lab.story + " puts it right"} {
				if !strings.Contains(said, want) {
					t.Errorf("the job's log lacks %q: %q", want, said)
				}
			}
			if strings.Contains(said, "git worktree repair") {
				t.Errorf("the job's log names a command: %q", said)
			}
			calls := fake.ran()
			if last := calls[len(calls)-1].argv; !slices.Equal(last[:min(len(last), len(c.last))], c.last) {
				t.Errorf("the host ran a step past the changed pointer, want %q last: %q", c.last, argvs(calls))
			}
			if got := readText(t, filepath.Join(lab.worktree, ".git")); got != evil {
				t.Errorf("the job put the pointer right during the job: %q", got)
			}
		})
	}
}

// ADR-0274 §3, with real git: a core.hooksPath and a core.fsmonitor the
// container wrote into the registration's config.worktree, which git reads
// once the main checkout turns extensions.worktreeConfig on, run nothing when
// the host commits the story's work; the main checkout's own hook runs, and
// the commit lands on the story's branch in the main checkout's repository.
func TestTheHostsCommitRunsNoHookTheContainerWrote(t *testing.T) {
	t.Parallel()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not on PATH")
	}
	root, story := t.TempDir(), "S-0001"
	worktree := filepath.Join(root, ".flai-cache", "worktrees", story)
	env := append(withoutGitEnv(os.Environ()), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1",
		"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com")
	git := func(dir string, args ...string) string {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir, cmd.Env = dir, env
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
		}
		return strings.TrimSpace(string(out))
	}
	writeFile := func(path, content string, mode os.FileMode) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), mode); err != nil {
			t.Fatal(err)
		}
	}
	git(root, "init", "-q", "-b", "main")
	writeFile(filepath.Join(root, "system-flow.yaml"), "version: 1\n", 0o644)
	git(root, "add", "-A")
	git(root, "commit", "-q", "-m", "init")
	git(root, "worktree", "add", "-q", "-b", "story/"+story, worktree)
	git(root, "config", "extensions.worktreeConfig", "true")

	marks := t.TempDir()
	evilHooks := filepath.Join(worktree, "evil-hooks")
	writeFile(filepath.Join(evilHooks, "pre-commit"), "#!/bin/sh\ntouch "+filepath.Join(marks, "container-hook")+"\n", 0o755)
	writeFile(filepath.Join(evilHooks, "fsmonitor"), "#!/bin/sh\ntouch "+filepath.Join(marks, "container-fsmonitor")+"\n", 0o755)
	writeFile(filepath.Join(root, ".git", "worktrees", story, "config.worktree"),
		"[core]\n\thooksPath = "+evilHooks+"\n\tfsmonitor = "+filepath.Join(evilHooks, "fsmonitor")+"\n", 0o644)
	writeFile(filepath.Join(root, ".git", "hooks", "pre-commit"), "#!/bin/sh\ntouch "+filepath.Join(marks, "main-hook")+"\n", 0o755)
	if got := git(worktree, "config", "core.hooksPath"); got != evilHooks {
		t.Fatalf("the container's hooksPath should be live for a git that trusts the worktree's files: %q", got)
	}
	writeFile(filepath.Join(worktree, "work.go"), "package work\n", 0o644)

	p := &verifyPass{run: runCloseOut, e: Entry{Root: root}}
	c := &containerCloseOut{p: p, story: story, worktree: worktree, req: closeout.Request{Story: story, Message: "the story's work"}}
	gitEnv := append(append(slices.Clone(env), hostGitConfig(root)...), storyGitDir(root, story, worktree)...)
	var out strings.Builder
	if code, err := c.commit(context.Background(), &out, gitEnv); code != 0 || err != nil {
		t.Fatalf("the host's commit: %d %v\n%s", code, err, out.String())
	}
	for _, mark := range []string{"container-hook", "container-fsmonitor"} {
		if _, err := os.Stat(filepath.Join(marks, mark)); err == nil {
			t.Errorf("the host's commit ran the %s the container wrote", mark)
		}
	}
	if _, err := os.Stat(filepath.Join(marks, "main-hook")); err != nil {
		t.Errorf("the host's commit should run the main checkout's hook: %v", err)
	}
	if got := git(root, "log", "-1", "--format=%s", "story/"+story); got != "the story's work" {
		t.Errorf("the story's branch's last commit: %q", got)
	}
}

// suitesGit answers the git commands flai verify runs for a story whose
// branch changed docs/README.md, contains main, which is at 89abcdef0123,
// and has nothing uncommitted, as flai verify's tests in cmd answer them,
// and refuses every other.
type suitesGit struct{}

func (suitesGit) Run(_, _ string, args ...string) (string, error) {
	switch strings.Join(args, " ") {
	case "rev-parse --abbrev-ref HEAD":
		return "main", nil
	case "rev-parse HEAD":
		return "0123abc4567\n", nil
	case "rev-parse --verify --quiet main^{commit}":
		return "89abcdef0123\n", nil
	case "diff --name-only --diff-filter=d main...HEAD":
		return "docs/README.md\n", nil
	case "status --porcelain --untracked-files=all", "diff --no-renames --name-only HEAD...main", "rev-list --abbrev-commit HEAD..main":
		return "", nil
	}
	return "", errors.New("fatal: not a git repository")
}

func (g suitesGit) RunInput(dir, name, _ string, args ...string) (string, error) {
	return g.Run(dir, name, args...)
}

func (suitesGit) LookPath(name string) (string, error) { return name, nil }

// suitesProject is a project whose S-004 is in progress with its narrative
// written, and whose worktree, a copy of it under the canonical ID S-0004 by
// which flai serve names the story, declares a unit tier in the suite
// behavior and a lint tier in static, each for docs/ and passing. It answers
// the main checkout, the worktree, and what sets the verify of the main
// checkout's workflow file's move to review, the baseline's otherwise.
func suitesProject(t *testing.T) (root, worktree string, setReview func(string)) {
	t.Helper()
	if _, err := exec.LookPath("sh"); err != nil {
		t.Skip("sh not installed")
	}
	root = t.TempDir()
	worktree = filepath.Join(root, ".flai-cache", "worktrees", "S-0004")
	for _, dir := range []string{root, worktree} {
		if err := os.CopyFS(dir, os.DirFS("../metrics/testdata/good")); err != nil {
			t.Fatal(err)
		}
	}
	manifest, err := os.ReadFile(filepath.Join(worktree, "system-flow.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	tiers := "tests:\n" +
		"  - name: unit\n    suite: behavior\n    command: [sh, -c, 'exit 0']\n    paths: [\"docs/**\"]\n" +
		"  - name: lint\n    suite: static\n    command: [sh, -c, 'exit 0']\n    paths: [\"docs/**\"]\n"
	for path, body := range map[string]string{
		filepath.Join(root, ".gitignore"):           ".flai-cache/\n",
		filepath.Join(worktree, "system-flow.yaml"): string(manifest) + tiers,
		filepath.Join(worktree, ".git"):             "gitdir: " + filepath.Join(root, ".git", "worktrees", "S-0004") + "\n",
	} {
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	baseline, err := os.ReadFile("../workflow/baseline/board.md")
	if err != nil {
		t.Fatal(err)
	}
	const toReview = "    verify: {suites: all, severity: warn}\n"
	if !strings.Contains(string(baseline), toReview) {
		t.Fatalf("the baseline board has no %q", toReview)
	}
	setReview = func(verify string) {
		t.Helper()
		board := strings.Replace(string(baseline), toReview, "    verify: "+verify+"\n", 1)
		if err := os.WriteFile(filepath.Join(root, "design", "workflows", "board.md"), []byte(board), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root, worktree, setReview
}

// S-0807 criterion 2, ADR-0312 §2, ADR-0229 §5: the record answers a
// close-out only when it holds a passing verdict at the head for every suite
// the moves out of the story's state need that the branch selects tiers of,
// and all needs every suite; a request it does not answer starts the job,
// whose flai verify picks the same suites, and one it answers starts none.
func TestTheRecordAnswersACloseOutOnlyWhenEveryNeededSuitePassedThere(t *testing.T) {
	t.Parallel()
	root, worktree, setReview := suitesProject(t)
	setReview("[behavior]")
	repo, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	tiers, err := verify.CheckoutTiersFor(worktree, suitesGit{}, buildinfo.Version)
	if err != nil {
		t.Fatal(err)
	}
	suites, err := verify.StorySuites(repo, "S-004")
	if err != nil || !slices.Equal(suites, []string{"behavior"}) {
		t.Fatalf("the story's suites %q, %v; want behavior", suites, err)
	}
	rep, err := verify.Verify(context.Background(), verify.StoryOptions{Story: "S-004", Project: repo, Worktree: worktree, Tiers: tiers, Git: suitesGit{}, Suites: suites})
	if err != nil || !rep.Passed || len(rep.SuiteRuns) != 1 || rep.SuiteRuns[0].Name != "behavior" {
		t.Fatalf("the run of behavior %+v, %v", rep, err)
	}

	o := Options{Logger: slog.New(slog.DiscardHandler), Now: time.Now, Git: suitesGit{}}
	e := Entry{Key: "g", Name: "good", Root: root}
	answered := func(all bool) bool {
		t.Helper()
		repo, err := workitem.Open(root)
		if err != nil {
			t.Fatal(err)
		}
		_, ok, err := recordedFor(o, e)(repo, "S-0004", worktree, all)
		if err != nil {
			t.Fatal(err)
		}
		return ok
	}
	if !answered(false) {
		t.Error("behavior, which passed at the head, is not answered from the record")
	}
	if answered(true) {
		t.Error("all, which needs static too, is answered from the record")
	}
	setReview("[behavior, static]")
	if answered(false) {
		t.Error("behavior and static, of which static never ran, is answered from the record")
	}

	var wg sync.WaitGroup
	pass := newVerifyPass(o, e, &wg, nil)
	fake := &fakeCloseOut{}
	pass.every, pass.run = 5*time.Millisecond, fake.run
	pass.exe = func() (string, error) { return "/opt/flai", nil }
	ctx, cancel := context.WithCancel(context.Background())
	pass.start(ctx)
	t.Cleanup(func() {
		cancel()
		wg.Wait()
	})
	ask := func() closeout.Answer {
		t.Helper()
		a, err := closeout.Ask(context.Background(), repo.CacheDir(), closeout.Request{Story: "S-0004", By: "agent-S-0004"}, closeout.Wait{Take: 5 * time.Second, Answer: 5 * time.Second, Poll: 5 * time.Millisecond})
		if err != nil {
			t.Fatal(err)
		}
		return a
	}
	if a := ask(); !a.Started || a.Recorded {
		t.Fatalf("a close-out whose static the record lacks: %+v; want its job started", a)
	}
	waitFor(t, "the job's end", func() bool {
		job, ok, err := closeout.ReadJob(repo.CacheDir(), "S-0004")
		return err == nil && ok && !job.Running()
	})
	if calls := fake.ran(); len(calls) != 1 || !slices.Equal(calls[0].argv, []string{"/opt/flai", "verify", "S-0004", "--record-issues"}) {
		t.Errorf("the job ran %q; want flai verify, which picks the suites itself", argvs(calls))
	}
	setReview("[behavior]")
	if a := ask(); !a.Recorded || a.Started || a.Verdict != closeout.VerdictPassed || a.Commit != "0123abc4567" {
		t.Errorf("a close-out whose behavior the record passed: %+v; want it answered from the record", a)
	}
	if n := len(fake.ran()); n != 1 {
		t.Errorf("the answer from the record ran a job: %d calls", n)
	}
}

// I-0388, ADR-0320: flai serve's auto-upgrade restarted it while close-out
// jobs ran, which ended them interrupted. Now the upgrade due while a job
// runs waits for it; a request made meanwhile starts no job, is answered
// held, naming the release, and kept; once the drain lifts, the next look
// puts it back and starts its job.
func TestAnUpgradeWaitsForTheCloseOutAndHoldsTheRequestsMeanwhile(t *testing.T) {
	t.Parallel()
	lab := newVerifyLab(t, true)
	up := newUpgradeLab(t)
	up.upgrader.hold, up.upgrader.asking, up.upgrader.lift = lab.drain.hold, lab.drain.ask, lab.drain.lift
	up.auto["harbour"] = true
	up.newest["harbour"] = "1.49.0"
	up.refuse = errors.New("flai 1.49.0 is not published") // serve stays up to show what follows
	lab.start()
	first := lab.ask(closeout.Request{Message: "close out"})
	if !first.Started || lab.jobs() != 1 {
		t.Fatalf("the close-out did not start: %+v, %d jobs", first, lab.jobs())
	}
	up.look("harbour")
	if len(up.asked) != 0 {
		t.Fatalf("the upgrade was asked for %v while the close-out ran", up.asked)
	}
	if again := lab.ask(closeout.Request{}); again.Job != first.Job || again.Held {
		t.Errorf("a request while the job runs is answered with its id: %+v", again)
	}
	lab.release()
	lab.awaitVerified(1)
	waitFor(t, "the job's end counted", func() bool { return lab.jobs() == 0 })

	a := lab.ask(closeout.Request{Message: "after", Fresh: true})
	if !a.Held || a.Refused() || a.Started || a.Job != "" || !strings.Contains(a.Reason, "flai 1.49.0") || !strings.Contains(a.Reason, "verified event") || !strings.Contains(a.Reason, "wait_for_events") {
		t.Fatalf("the request while the drain holds: %+v, want it held, naming the release and the verified event", a)
	}
	if req, ok := lab.held(); !ok || req.Story != lab.story || req.Message != "after" || !req.Fresh || req.By != "agent-"+lab.story {
		t.Errorf("the held request: %+v %v", req, ok)
	}
	time.Sleep(50 * time.Millisecond) // looks of the pass while the drain holds
	if job, _, err := closeout.ReadJob(lab.repo.CacheDir(), lab.story); err != nil || job.ID != first.Job || lab.jobs() != 0 {
		t.Fatalf("a job started while the drain held: %+v %v, %d jobs", job, err, lab.jobs())
	}

	up.after(time.Minute)
	up.look("harbour")
	if strings.Join(up.asked, " ") != "1.49.0" {
		t.Fatalf("once the job ended the upgrade was asked for %v", up.asked)
	}
	// the host refused, so the drain lifts and the held request runs now
	waitFor(t, "the held request's job", func() bool {
		job, ok, err := closeout.ReadJob(lab.repo.CacheDir(), lab.story)
		return err == nil && ok && job.Message == "after" && job.Fresh
	})
	if _, ok := lab.held(); ok {
		t.Error("the held request was kept after it was put back")
	}
	lab.awaitVerified(2)
}

// ADR-0320 §3: at its first look a pass puts back the requests an earlier
// flai serve held, unless the story has a newer request waiting, which wins.
func TestHeldRequestsArePutBackAtTheFirstLookAndANewerOneWins(t *testing.T) {
	t.Parallel()
	for _, newer := range []bool{false, true} {
		t.Run(fmt.Sprintf("newer %v", newer), func(t *testing.T) {
			t.Parallel()
			lab := newVerifyLab(t, true)
			lab.release()
			dir := closeout.Dir(lab.repo.CacheDir())
			write := func(suffix, message string) {
				t.Helper()
				data, err := json.Marshal(closeout.Request{Story: lab.story, By: "agent-" + lab.story, Message: message})
				if err == nil {
					err = os.MkdirAll(dir, 0o755)
				}
				if err == nil {
					err = os.WriteFile(closeout.File(dir, lab.story, suffix), data, 0o644)
				}
				if err != nil {
					t.Fatal(err)
				}
			}
			write(closeout.HeldSuffix, "held")
			want := "held"
			if newer {
				write(closeout.RequestSuffix, "newer")
				want = "newer"
			}
			lab.start()
			lab.awaitVerified(1)
			job, _, err := closeout.ReadJob(lab.repo.CacheDir(), lab.story)
			if err != nil || job.Message != want {
				t.Errorf("the job ran %+v %v, want the %s request's", job, err, want)
			}
			if _, ok := lab.held(); ok {
				t.Error("the held request is still kept")
			}
			if n := len(lab.journal()); n != 2 {
				t.Errorf("one job, started and ended, is journaled: %d entries", n)
			}
		})
	}
}

// ADR-0320 §2: while an upgrade waits on the drain, a story entering a state
// whose runs name something gets no state job; its entry runs once the
// drain lifts, and its job is counted while it runs.
func TestNoStateJobStartsWhileTheDrainHolds(t *testing.T) {
	t.Parallel()
	lab, fake, _ := newStateLab(t)
	fake.answer = passing(lab)
	lab.drain.hold("1.49.0")
	lab.moveStory(integration)
	lab.lookOnce()
	if _, ok := lab.stateJob(); ok || len(fake.ran()) != 0 {
		t.Fatalf("a state job started while the drain held: %v, ran %q", ok, argvs(fake.ran()))
	}
	lab.drain.lift()
	lab.lookOnce()
	if job, ok := lab.stateJob(); !ok || job.Running() || job.Verdict != closeout.VerdictPassed {
		t.Errorf("the entry's job once the drain lifted: %+v %v", job, ok)
	}
	if n := lab.jobs(); n != 0 {
		t.Errorf("the ended state job is still counted: %d", n)
	}
}

// ADR-0401 §1, ADR-0325: on a board whose acceptance leaves only from
// validating, a lane after review, the pass's look does not stop the rebase
// and resolve of a story in review, which waits before the lane; a move of
// the story into validating, the lane, stops the job during its close-out,
// with a reason naming validating, who moved it, and review, and nothing is
// sent back. Before S-1029 the job ran for a story in validating and a move
// back to review stopped it (ADR-0394 choice 8).
func TestValidatingLaneResolveStopsAJobOnlyOnAMoveIntoTheLane(t *testing.T) {
	t.Parallel()
	lab, fake, _ := newResolveLab(t)
	lab.validatingLaneResolveBoard()
	// the fixture's review→validating lets a story follow only with its
	// stories closed and out of its epic
	st, err := lab.repo.Get(lab.story)
	if err != nil {
		t.Fatal(err)
	}
	st.Parent = ""
	if err := lab.repo.Save(st); err != nil {
		t.Fatal(err)
	}
	for _, to := range []string{workitem.Ready, workitem.InProgress, workitem.Done} {
		it, err := lab.repo.Get(lab.task())
		if err == nil {
			_, err = lab.repo.Transition(it, to, "agent-"+lab.story, "the test closes it", time.Now())
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	fake.answer = func(argv []string, _ io.Writer) int {
		if strings.Join(argv, " ") == syncArgv(lab.story) {
			_ = os.WriteFile(filepath.Join(lab.worktree, "HEAD"), []byte("head-r\n"), 0o644)
		}
		return 0
	}
	began := make(chan struct{})
	lab.pass.run = holdUntilStopped(fake, closeOutArgv(lab.story), began)
	lab.start()
	if a := lab.askResolve(); !a.Started {
		t.Fatalf("the answer: %+v", a)
	}
	lab.await(began, "the close-out began")
	lab.pass.stopLeft()
	lab.pass.mu.Lock()
	_, stoppable := lab.pass.stops[lab.story]
	lab.pass.mu.Unlock()
	if !stoppable {
		t.Fatal("the rebase and resolve of a story in review was stopped")
	}
	at := time.Date(2026, 12, 18, 9, 30, 0, 0, time.UTC)
	st, err = lab.repo.Get(lab.story)
	if err == nil {
		_, err = lab.repo.Transition(st, "validating", "alex", "alex moves it into the lane", at)
	}
	if err != nil {
		t.Fatal(err)
	}
	job := lab.endedJob()
	if job.Verdict != closeout.VerdictStopped || job.StoppedAt != closeout.StepCloseOut || job.Outcome != closeout.OutcomeLeft || job.Thread != "" {
		t.Errorf("the ended job: %+v", job)
	}
	if want := lab.story + " is in validating, moved there by alex at 2026-12-18T09:30:00Z, no longer in review"; !strings.Contains(job.Reason, want) {
		t.Errorf("the job's reason lacks %q: %s", want, job.Reason)
	}
	if status, by := lab.status(); status != "validating" || by != "alex" {
		t.Errorf("the story is %s, last moved by %s; want it as alex left it", status, by)
	}
	if th := lab.threadsOn(); len(th) != 0 {
		t.Errorf("nothing sent back, yet threads: %+v", th)
	}
}

// S-1034 criterion 6, inventory row B55: a request for a job of a kind this
// flai serve does not run is refused saying that flai serve is older than
// the flai that asked and that the dashboard's Host page upgrades it, the
// agent's step, asking for a close-out or a rebase and resolve, kept, and no
// command for the operator to type; nothing runs or is journaled.
func TestACloseOutRequestOfAKindNotKnownNamesTheHostPage(t *testing.T) {
	t.Parallel()
	lab := newVerifyLab(t, false)
	lab.start()
	a := lab.ask(closeout.Request{Kind: "bisect"})
	if !a.Refused() || a.Job != "" {
		t.Fatalf("the answer: %+v; want a refusal", a)
	}
	for _, s := range []string{`kind "bisect"`, "older than the flai that asked", "ask for a close-out or a rebase and resolve", "the dashboard's Host page upgrades flai"} {
		if !strings.Contains(a.Reason, s) {
			t.Errorf("the refusal lacks %q: %s", s, a.Reason)
		}
	}
	for _, no := range []string{"flai self-upgrade", "flai host", "flai serve upgrade"} {
		if strings.Contains(a.Reason, no) {
			t.Errorf("the refusal gives the operator %q to type: %s", no, a.Reason)
		}
	}
	if entries := lab.journal(); len(entries) != 0 {
		t.Errorf("a refusal journals no close-out: %+v", entries)
	}
}
