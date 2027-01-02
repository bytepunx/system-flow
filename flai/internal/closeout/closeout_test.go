package closeout

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/actions"
)

// quick is the wait of the tests where nobody takes the request, which wait
// it out. A test that expects an answer asks with patient.
var quick = Wait{Take: 50 * time.Millisecond, Answer: 5 * time.Second, Poll: 5 * time.Millisecond}

// patient is the wait of the tests that expect an answer. It is there within
// a few polls on a fast host; the 30 seconds are for a loaded one, which may
// run the stand-in for flai serve late (I-0632).
var patient = Wait{Take: 30 * time.Second, Answer: 30 * time.Second, Poll: 5 * time.Millisecond}

// take stands in for flai serve: it waits for S-0001's request in cacheDir,
// takes it by renaming it, and answers with what answer makes of it. The
// request it read arrives on the channel.
func take(t *testing.T, cacheDir string, answer func(Request) Answer) <-chan Request {
	t.Helper()
	return takeAfter(t, cacheDir, 0, answer)
}

// takeAfter is take for a flai serve that first looks after late. It looks
// until its test ends, whose cleanup waits for it to return, so that it never
// gives up on a slow asker and its writes and errors never outlive t (D-0844).
// The channel is closed once it returns.
func takeAfter(t *testing.T, cacheDir string, late time.Duration, answer func(Request) Answer) <-chan Request {
	t.Helper()
	got, stop := make(chan Request, 1), make(chan struct{})
	ended := make(chan struct{})
	dir := Dir(cacheDir)
	go func() {
		defer close(ended)
		defer close(got)
		for wait := late; ; wait = 2 * time.Millisecond {
			select {
			case <-stop:
				return
			case <-time.After(wait):
			}
			taken := File(dir, "S-0001", TakenSuffix)
			if os.Rename(File(dir, "S-0001", RequestSuffix), taken) != nil {
				continue
			}
			data, err := os.ReadFile(taken)
			var req Request
			if err == nil {
				err = json.Unmarshal(data, &req)
			}
			if err != nil {
				t.Errorf("the request taken: %v", err)
			}
			got <- req
			if err := WriteAnswer(dir, answer(req)); err != nil {
				t.Errorf("the answer: %v", err)
			}
			return
		}
	}()
	t.Cleanup(func() {
		close(stop)
		<-ended
	})
	return got
}

// ADR-0229 §1: a request flai serve takes is answered with the job's id, the
// request stamped with when it was asked, and the files left behind are
// cleared.
func TestAskAnswersTheJobFlaiServeStarts(t *testing.T) {
	t.Parallel()
	cache := t.TempDir()
	got := take(t, cache, func(r Request) Answer {
		return Answer{Job: r.Story + "-20261031T090000Z", Story: r.Story, Started: true, Log: LogPath(cache, r.Story)}
	})
	a, err := Ask(context.Background(), cache, Request{Story: "S-0001", By: "agent-S-0001", Message: "close out", Fresh: true, Again: true}, patient)
	if err != nil {
		t.Fatal(err)
	}
	if a.Job != "S-0001-20261031T090000Z" || !a.Started || a.Running() || a.Refused() || a.Log != LogPath(cache, "S-0001") {
		t.Errorf("the answer: %+v", a)
	}
	req := <-got
	if req.Story != "S-0001" || req.By != "agent-S-0001" || req.Message != "close out" || !req.Fresh || !req.Again || req.At.IsZero() {
		t.Errorf("the request flai serve read: %+v", req)
	}
	for _, suffix := range []string{RequestSuffix, TakenSuffix, AnswerSuffix} {
		if _, err := os.Stat(File(Dir(cache), "S-0001", suffix)); !os.IsNotExist(err) {
			t.Errorf("the %s file is left behind: %v", suffix, err)
		}
	}
}

// I-0632: a request is answered though flai serve first looks for it 200ms
// after it is asked, as a stand-in a loaded host runs late does.
func TestAskIsAnsweredByAFlaiServeThatLooksLate(t *testing.T) {
	t.Parallel()
	cache := t.TempDir()
	takeAfter(t, cache, 200*time.Millisecond, func(r Request) Answer { return Answer{Job: "S-0001-x", Story: r.Story, Started: true} })
	a, err := Ask(context.Background(), cache, Request{Story: "S-0001", By: "agent-S-0001"}, patient)
	if err != nil {
		t.Fatal(err)
	}
	if a.Job != "S-0001-x" || !a.Started {
		t.Errorf("the answer: %+v", a)
	}
}

// I-0632: a stand-in for flai serve that nobody asks stops when its test ends.
func TestATakeNobodyAsksStopsWithItsTest(t *testing.T) {
	t.Parallel()
	var got <-chan Request
	t.Run("nobody asks", func(t *testing.T) {
		got = take(t, t.TempDir(), func(r Request) Answer { return Answer{Story: r.Story} })
	})
	select {
	case req, took := <-got:
		if took {
			t.Errorf("the stand-in took %+v, which nobody asked", req)
		}
	default:
		t.Error("the stand-in still looks for a request after its test ended")
	}
}

// ADR-0402 § 2: a refusal's actions reach the asker beside its reason, as
// flai serve wrote them, and an answer with none writes no actions key.
func TestAskAnswersARefusalsActions(t *testing.T) {
	t.Parallel()
	cache := t.TempDir()
	acts := []actions.Action{actions.OpenNarrative("S-0001")}
	take(t, cache, func(r Request) Answer {
		return Answer{Story: r.Story, Reason: "S-0001 has no worktree: open it with flai stream open S-0001", Actions: acts}
	})
	a, err := Ask(context.Background(), cache, Request{Story: "S-0001", By: "agent-S-0001"}, patient)
	if err != nil {
		t.Fatal(err)
	}
	if !a.Refused() || !strings.Contains(a.Reason, "flai stream open S-0001") || !reflect.DeepEqual(a.Actions, acts) {
		t.Errorf("the answer: %+v, want the reason and %+v", a, acts)
	}
	raw, err := json.Marshal(Answer{Story: "S-0001", Job: "S-0001-x", Started: true})
	if err != nil || strings.Contains(string(raw), "actions") {
		t.Errorf("an answer with no actions is %s %v", raw, err)
	}
}

// An answer naming a job flai serve did not start says it was running; one
// with a reason is a refusal, unless it is held (ADR-0320).
func TestAnAnswerSaysWhetherItsJobWasRunningOrItWasRefused(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		a                Answer
		running, refused bool
	}{
		{Answer{Job: "S-0001-x", Started: true}, false, false},
		{Answer{Job: "S-0001-x"}, true, false},
		{Answer{Recorded: true, Verdict: VerdictPassed}, false, false},
		{Answer{Reason: "no worktree"}, false, true},
		{Answer{Held: true, Reason: "flai serve upgrades first"}, false, false},
	} {
		if c.a.Running() != c.running || c.a.Refused() != c.refused {
			t.Errorf("%+v: running %v refused %v, want %v %v", c.a, c.a.Running(), c.a.Refused(), c.running, c.refused)
		}
	}
}

// ADR-0229 §1: a request no flai serve takes in time is withdrawn, and the
// error is ErrServeNotTaking, saying to run the close-out yourself.
func TestAskNotTakenIsWithdrawn(t *testing.T) {
	t.Parallel()
	cache := t.TempDir()
	_, err := Ask(context.Background(), cache, Request{Story: "S-0001", By: "agent-S-0001"}, quick)
	if !errors.Is(err, ErrServeNotTaking) || !strings.Contains(err.Error(), "run the close-out script") {
		t.Fatalf("a request no one took: %v", err)
	}
	if _, err := os.Stat(File(Dir(cache), "S-0001", RequestSuffix)); !os.IsNotExist(err) {
		t.Errorf("the request was not withdrawn: %v", err)
	}
}

// I-0572, ADR-0430: a request not taken by a flai serve that runs for the
// project is withdrawn, and the error names its process and says to ask
// again, not that flai serve is not running nor to run the close-out by hand.
func TestAskNotTakenByAFlaiServeThatRunsSaysToAskAgain(t *testing.T) {
	t.Parallel()
	cache := t.TempDir()
	w := quick
	w.Serving = func() (int, bool) {
		if _, err := os.Stat(File(Dir(cache), "S-0001", RequestSuffix)); !os.IsNotExist(err) {
			t.Errorf("asked whether flai serve runs before the request was withdrawn: %v", err)
		}
		return 4242, true
	}
	_, err := Ask(context.Background(), cache, Request{Story: "S-0001", By: "agent-S-0001"}, w)
	var busy *ServeBusyError
	if !errors.As(err, &busy) || busy.PID != 4242 || busy.Story != "S-0001" || busy.Waited != quick.Take || errors.Is(err, ErrServeNotTaking) {
		t.Fatalf("a request a running flai serve did not take: %v", err)
	}
	const want = "flai serve (pid 4242) runs for this project but did not take the request for S-0001's close-out within 50ms: the request is withdrawn and nothing runs for it, so ask again"
	if err.Error() != want {
		t.Errorf("the error is %q, want %q", err, want)
	}
	if _, err := os.Stat(File(Dir(cache), "S-0001", RequestSuffix)); !os.IsNotExist(err) {
		t.Errorf("the request was not withdrawn: %v", err)
	}
}

// ADR-0430: a caller that says flai serve does not run for the project, or
// that it cannot tell, keeps ADR-0229 §1's words.
func TestAskNotTakenKeepsItsWordsWhenFlaiServeIsNotKnownToRun(t *testing.T) {
	t.Parallel()
	w := quick
	w.Serving = func() (int, bool) { return 0, false }
	_, err := Ask(context.Background(), t.TempDir(), Request{Story: "S-0001"}, w)
	const want = "flai serve did not take the request for S-0001's close-out within 50ms, so nothing runs: flai serve is not running for this project: run the close-out script, or flai verify where the project has none, yourself"
	if !errors.Is(err, ErrServeNotTaking) || err.Error() != want {
		t.Errorf("a request not taken with no flai serve known: %v", err)
	}
}

// A request flai serve takes is answered without asking whether it runs.
func TestAskTakenDoesNotAskWhetherFlaiServeRuns(t *testing.T) {
	t.Parallel()
	cache := t.TempDir()
	take(t, cache, func(r Request) Answer { return Answer{Job: "S-0001-x", Story: r.Story, Started: true} })
	w := patient
	w.Serving = func() (int, bool) {
		t.Error("asked whether flai serve runs for a request it took")
		return 0, false
	}
	if a, err := Ask(context.Background(), cache, Request{Story: "S-0001"}, w); err != nil || a.Job != "S-0001-x" {
		t.Errorf("a request taken: %+v %v", a, err)
	}
}

// A context that ends before flai serve takes the request withdraws it.
func TestAskStoppedBeforeItIsTakenWithdrawsTheRequest(t *testing.T) {
	t.Parallel()
	cache := t.TempDir()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := Ask(ctx, cache, Request{Story: "S-0001"}, Wait{Take: time.Minute, Poll: 5 * time.Millisecond})
	if !errors.Is(err, context.Canceled) || !strings.Contains(err.Error(), "withdrew it") {
		t.Fatalf("a request stopped: %v", err)
	}
	if _, err := os.Stat(File(Dir(cache), "S-0001", RequestSuffix)); !os.IsNotExist(err) {
		t.Errorf("the request was not withdrawn: %v", err)
	}
}

// A job's state reads back as written; a story with none reads false, and
// one whose state is not JSON is an error saying what to do.
func TestReadJobReadsWhatWriteJobWrote(t *testing.T) {
	t.Parallel()
	cache := t.TempDir()
	if _, ok, err := ReadJob(cache, "S-0001"); ok || err != nil {
		t.Fatalf("no job yet: %v %v", ok, err)
	}
	dir := Dir(cache)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	started := time.Date(2026, 10, 31, 9, 0, 0, 0, time.UTC)
	if err := WriteJob(dir, Job{ID: "S-0001-20261031T090000Z", Story: "S-0001", By: "agent-S-0001", Again: true, Started: started}); err != nil {
		t.Fatal(err)
	}
	j, ok, err := ReadJob(cache, "S-0001")
	if err != nil || !ok || !j.Running() || j.ID != "S-0001-20261031T090000Z" || !j.Again || !j.Started.Equal(started) {
		t.Fatalf("the running job: %+v %v %v", j, ok, err)
	}
	code := 0
	j.Ended, j.ExitCode, j.Verdict, j.Commit = started.Add(time.Minute), &code, VerdictPassed, "abc"
	if err := WriteJob(dir, j); err != nil {
		t.Fatal(err)
	}
	if j, _, err := ReadJob(cache, "S-0001"); err != nil || j.Running() || j.Verdict != VerdictPassed || j.ExitCode == nil || *j.ExitCode != 0 {
		t.Errorf("the ended job: %+v %v", j, err)
	}
	if err := os.WriteFile(File(dir, "S-0002", JobSuffix), []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, ok, err := ReadJob(cache, "S-0002"); ok || err == nil || !strings.Contains(err.Error(), "delete it and ask for the close-out again") {
		t.Errorf("a job that does not read: %v %v", ok, err)
	}
}

// S-0923: what a running job waits on reads back as written, and is gone
// from its record once cleared; before S-0923 a job recorded no wait.
func TestAJobsWaitReadsBackAsWritten(t *testing.T) {
	t.Parallel()
	cache := t.TempDir()
	dir := Dir(cache)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	since := time.Date(2026, 12, 9, 17, 24, 4, 0, time.UTC)
	want := JobWait{Kind: WaitKlusterDeploy, Story: "S-0001", Commit: "90fea6956561aa", Since: since, Held: "1.2.3"}
	job := Job{ID: "S-0001-20261209T172400Z", Story: "S-0001", Kind: KindState, By: "flai", Started: since, WaitsOn: &want}
	if err := WriteJob(dir, job); err != nil {
		t.Fatal(err)
	}
	j, ok, err := ReadStateJob(cache, "S-0001")
	if err != nil || !ok || j.WaitsOn == nil || *j.WaitsOn != want {
		t.Fatalf("the waiting job: %+v %v %v; want it waiting on %+v", j, ok, err, want)
	}
	job.WaitsOn = nil
	if err := WriteJob(dir, job); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(File(dir, "S-0001", StateSuffix))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "waits_on") {
		t.Errorf("a job that waits on nothing records a wait: %s", data)
	}
}

// S-0923: a wait describes itself in one phrase, naming the upgrade that
// holds it only when one does.
func TestAWaitDescribesItself(t *testing.T) {
	t.Parallel()
	w := JobWait{Kind: WaitKlusterDeploy, Story: "S-0079", Commit: "90fea6956561aabbccdd", Since: time.Date(2026, 12, 9, 17, 24, 4, 0, time.UTC)}
	if got, want := w.Describe(), "the kluster deploy of S-0079 at 90fea6956561 since 17:24:04Z"; got != want {
		t.Errorf("Describe() = %q, want %q", got, want)
	}
	w.Kind, w.Held = WaitKlusterChecks, "1.115.43"
	if got, want := w.Describe(), "the kluster checks of S-0079 at 90fea6956561 since 17:24:04Z, held for the upgrade to flai 1.115.43"; got != want {
		t.Errorf("Describe() = %q, want %q", got, want)
	}
}

// closeOutLog is the log of S-0001's close-out script so far: a round whose
// flai verify passed, printing its steps at its end, a commit, and a sync
// check that stopped at sync, naming the tier main sends back; a second
// round whose verify stopped at sync, the branch behind main again; then a
// third round whose verify has begun.
var closeOutLog = []string{
	"close-out: flai verify S-0001 --record-issues",
	"passed rebase (1s)",
	"passed sync (2s)",
	"passed narrative (0s)",
	"passed check (3s)",
	"passed tier go-test (40s)",
	"verify: S-0001 passed every step",
	"close-out: commit",
	" flai/x.go | 2 +-",
	"close-out: flai verify S-0001 --sync-only",
	"passed rebase (1s)",
	"failed sync (1s)",
	"verify: S-0001 stopped at sync (failed)",
	"close-out: main moved during the run and sends back integration for flai/internal/verify/story.go; flai stream sync S-0001 (round 2 of 3)",
	"close-out: flai verify S-0001 --record-issues",
	"failed sync (1s)",
	"verify: S-0001 stopped at sync (failed)",
	"close-out: the branch is behind main; flai stream sync S-0001 (round 3 of 3)",
	"Successfully rebased and updated refs/heads/story/S-0001.",
	"close-out: flai verify S-0001 --record-issues",
}

// closeOutReasons are why closeOutLog's second and third rounds started.
var closeOutReasons = []RoundReason{
	{Round: 2, Why: "main moved during the run and sends back integration for flai/internal/verify/story.go"},
	{Round: 3, Why: "the branch is behind main"},
}

// I-0384: a running job answers its id, start, the head it runs at, and the
// step its log says it is on; an ended job answers false; a job written
// before S-0799, with no head, still reads.
func TestRunningSaysTheHeadAndTheStepOfARunningJob(t *testing.T) {
	t.Parallel()
	cache := t.TempDir()
	dir := Dir(cache)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if _, ok, err := Running(cache, "S-0001"); ok || err != nil {
		t.Fatalf("no job yet: %v %v", ok, err)
	}
	started := time.Date(2026, 11, 16, 2, 0, 0, 0, time.UTC)
	job := Job{ID: "S-0001-20261116T020000Z", Story: "S-0001", By: "agent-S-0001", Started: started, Head: "head-b"}
	if err := WriteJob(dir, job); err != nil {
		t.Fatal(err)
	}
	p, ok, err := Running(cache, "S-0001")
	if err != nil || !ok || p != (Progress{ID: job.ID, Started: started, Head: "head-b"}) {
		t.Fatalf("a running job with no log yet: %+v %v %v", p, ok, err)
	}
	data, err := json.Marshal(p)
	if err != nil || string(data) != `{"id":"S-0001-20261116T020000Z","started":"2026-11-16T02:00:00Z","head":"head-b"}` {
		t.Errorf("the progress as JSON: %s %v", data, err)
	}
	// ADR-0330 §6: the round is 0 while the first runs, and every round
	// line's sync is the step StepSync, whatever its why
	for _, c := range []struct {
		lines         int
		want          string
		round, rounds int
	}{
		{0, "", 0, 0},
		{1, StepVerify, 0, 0},
		{6, StepVerify, 0, 0}, // verify's own steps are no step of the close-out's
		{7, StepCommit, 0, 0}, // verify passed: the commit is next
		{9, StepCommit, 0, 0}, // what the commit printed
		{10, StepSyncCheck, 0, 0},
		{13, StepSyncCheck, 0, 0},
		{14, StepSync, 2, 3}, // main moved during the run
		{15, StepVerify, 2, 3},
		{17, StepVerify, 2, 3}, // the verify stopped at sync
		{18, StepSync, 3, 3},   // the branch is behind main
		{19, StepSync, 3, 3},   // what flai stream sync printed
		{20, StepVerify, 3, 3}, // the last round
	} {
		log := strings.Join(closeOutLog[:c.lines], "\n")
		if c.lines > 0 {
			log += "\n"
		}
		if err := os.WriteFile(LogPath(cache, "S-0001"), []byte(log), 0o644); err != nil {
			t.Fatal(err)
		}
		if p, ok, err := Running(cache, "S-0001"); err != nil || !ok || p.Step != c.want || p.Head != "head-b" || p.Round != c.round || p.Rounds != c.rounds {
			t.Errorf("after %d lines of the log: %+v %v %v, want the step %q in round %d of %d", c.lines, p, ok, err, c.want, c.round, c.rounds)
		}
	}
	// Status gives each later round's why with the round, running and once
	// the job ended on it
	st, ok, err := Status(cache, "S-0001")
	if err != nil || !ok || st.Round != 3 || st.Rounds != 3 || !reflect.DeepEqual(st.RoundReasons, closeOutReasons) {
		t.Errorf("the status of a job in its third round: %+v %v %v, want round 3 of 3 for %+v", st, ok, err, closeOutReasons)
	}
	data, err = json.Marshal(st)
	if err != nil || !strings.Contains(string(data), `"round":3,"rounds":3,"round_reasons":[{"round":2,"why":"main moved during the run and sends back integration for flai/internal/verify/story.go"},{"round":3,"why":"the branch is behind main"}]`) {
		t.Errorf("the status as JSON: %s %v", data, err)
	}
	ended := job
	code := 1
	ended.Ended, ended.ExitCode, ended.Verdict = started.Add(time.Hour), &code, VerdictStopped
	if err := WriteJob(dir, ended); err != nil {
		t.Fatal(err)
	}
	if st, ok, err := Status(cache, "S-0001"); err != nil || !ok || st.Running() || st.Round != 3 || st.Rounds != 3 || !reflect.DeepEqual(st.RoundReasons, closeOutReasons) {
		t.Errorf("an ended job keeps the round it ended on: %+v %v %v", st, ok, err)
	}
	if err := WriteJob(dir, job); err != nil {
		t.Fatal(err)
	}
	// a verify that stopped leaves the close-out at it until its last line
	stopped := "close-out: flai verify S-0001 --record-issues\nfailed rebase (0s)\nverify: S-0001 stopped at rebase (failed)\n"
	if err := os.WriteFile(LogPath(cache, "S-0001"), []byte(stopped), 0o644); err != nil {
		t.Fatal(err)
	}
	if p, _, err := Running(cache, "S-0001"); err != nil || p.Step != StepVerify {
		t.Errorf("a verify that stopped: %+v %v", p, err)
	}
	// another story's lines are not this one's
	if err := os.WriteFile(LogPath(cache, "S-0001"), []byte("close-out: flai verify S-0002 --sync-only\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if p, _, err := Running(cache, "S-0001"); err != nil || p.Step != "" {
		t.Errorf("another story's line: %+v %v", p, err)
	}

	before := `{"id":"S-0001-20261116T020000Z","story":"S-0001","by":"agent-S-0001","started":"2026-11-16T02:00:00Z"}`
	if err := os.WriteFile(File(dir, "S-0001", JobSuffix), []byte(before), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(LogPath(cache, "S-0001"), []byte(closeOutLog[0]+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if p, ok, err := Running(cache, "S-0001"); err != nil || !ok || p != (Progress{ID: job.ID, Started: started, Step: StepVerify}) {
		t.Errorf("a job written before S-0799: %+v %v %v", p, ok, err)
	}

	job.Ended, job.ExitCode, job.Verdict, job.Commit = started.Add(time.Minute), &code, VerdictFailed, "head-c"
	if err := WriteJob(dir, job); err != nil {
		t.Fatal(err)
	}
	if p, ok, err := Running(cache, "S-0001"); ok || err != nil || p != (Progress{}) {
		t.Errorf("an ended job: %+v %v %v", p, ok, err)
	}
	if j, _, err := ReadJob(cache, "S-0001"); err != nil || j.Head != "head-b" || j.Commit != "head-c" {
		t.Errorf("the ended job keeps the head it ran at beside the one it ended at: %+v %v", j, err)
	}
}

// S-0804: the progress lines are exactly the shape the task names, the time
// in RFC 3339 UTC, and each reads back as the step or tier it says started or
// ended; a line of another story's, another source's, or another shape is
// none.
func TestProgressLinesReadBackAsTheyAreWritten(t *testing.T) {
	t.Parallel()
	at := time.Date(2026, 11, 16, 23, 30, 5, 0, time.FixedZone("CET", 3600))
	utc := at.UTC()
	for _, c := range []struct {
		line string
		want StepProgress
	}{
		{StartedLine(SourceVerify, "S-0001", LineStep, "rebase", at), StepProgress{Name: "rebase", Kind: LineStep, Source: SourceVerify, Started: utc}},
		{EndedLine(SourceVerify, "S-0001", LineTier, "reused", "go test", at), StepProgress{Name: "go test", Kind: LineTier, Source: SourceVerify, Ended: utc, Outcome: "reused"}},
		{StartedLine(SourceResolve, "S-0001", LineStep, StepCloseOut, at), StepProgress{Name: StepCloseOut, Kind: LineStep, Source: SourceResolve, Started: utc}},
	} {
		got, ok := parseLine(c.line, "S-0001")
		if !ok || !reflect.DeepEqual(got, c.want) {
			t.Errorf("%q reads %+v %v, want %+v", c.line, got, ok, c.want)
		}
	}
	for _, c := range [][2]string{
		{StartedLine(SourceVerify, "S-0001", LineTier, "unit", at), "verify: S-0001 2026-11-16T22:30:05Z tier started unit"},
		{EndedLine(SourceVerify, "S-0001", LineStep, "passed", "check", at), "verify: S-0001 2026-11-16T22:30:05Z step ended passed check"},
		{StartedLine(SourceResolve, "S-0001", LineStep, StepRebase, at), "resolve: S-0001 2026-11-16T22:30:05Z step started rebase"},
		{EndedLine(SourceResolve, "S-0001", LineStep, "failed", StepRebase, at), "resolve: S-0001 2026-11-16T22:30:05Z step ended failed rebase"},
	} {
		if c[0] != c[1] {
			t.Errorf("line %q, want %q", c[0], c[1])
		}
	}
	for _, line := range []string{
		StartedLine(SourceVerify, "S-0002", LineStep, "rebase", at),
		"close-out: " + strings.TrimPrefix(StartedLine(SourceVerify, "S-0001", LineStep, "rebase", at), "verify: "),
		"verify: S-0001 yesterday step started rebase",
		"verify: S-0001 2026-11-16T22:30:05Z stage started rebase",
		"verify: S-0001 2026-11-16T22:30:05Z step began rebase",
		"verify: S-0001 2026-11-16T22:30:05Z step ended passed",
		"verify: S-0001 passed every step",
	} {
		if got, ok := parseLine(line, "S-0001"); ok {
			t.Errorf("%q reads as progress: %+v", line, got)
		}
	}
}

// resolveLog is the log of S-0001's resolve job so far, a line per minute
// from 03:00: its rebase, then its close-out, whose flai verify writes its
// progress lines on stderr, reusing one tier and running two at once.
var resolveLog = []string{
	"resolve: S-0001 2026-11-16T03:00:00Z step started rebase",
	"Successfully rebased and updated refs/heads/story/S-0001.",
	"resolve: S-0001 2026-11-16T03:01:00Z step ended passed rebase",
	"resolve: S-0001 2026-11-16T03:02:00Z step started close-out",
	"close-out: flai verify S-0001 --record-issues",
	"verify: S-0001 2026-11-16T03:03:00Z step started rebase",
	"verify: S-0001 2026-11-16T03:04:00Z step ended passed rebase",
	"verify: S-0001 2026-11-16T03:05:00Z step started check",
	"verify: S-0001 2026-11-16T03:06:00Z step ended passed check",
	"verify: S-0001 2026-11-16T03:07:00Z tier ended reused gofmt",
	"verify: S-0001 2026-11-16T03:08:00Z tier started go-test",
	"verify: S-0001 2026-11-16T03:09:00Z tier started lint",
	"verify: S-0001 2026-11-16T03:10:00Z tier ended passed lint",
	"verify: S-0001 2026-11-16T03:11:00Z tier ended passed go-test",
	"passed rebase (1m0s)",
	"verify: S-0001 passed every step",
	"close-out: commit",
	"resolve: S-0001 2026-11-16T03:12:00Z step ended passed close-out",
}

// minute is 03:00 on 2026-11-16 and n minutes, as resolveLog stamps it.
func minute(n int) time.Time { return time.Date(2026, 11, 16, 3, n, 0, 0, time.UTC) }

// S-0804: a resolve job's progress, running and once ended, is read from its
// log: the step, StepRebase while its rebase runs, then the close-out's; the
// tier running, the last started of two at once; and, from Status, every
// step and tier in the order they began, a reused tier with no start, with
// the job, its end, and its log, for the dashboard.
func TestRunningAndStatusReadAResolveJobsProgressFromItsLog(t *testing.T) {
	t.Parallel()
	cache := t.TempDir()
	dir := Dir(cache)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if _, ok, err := Status(cache, "S-0001"); ok || err != nil {
		t.Fatalf("no job yet: %v %v", ok, err)
	}
	job := Job{ID: "S-0001-20261116T030000Z", Story: "S-0001", Kind: KindResolve, By: "operator", Started: minute(0), Head: "head-a"}
	if err := WriteJob(dir, job); err != nil {
		t.Fatal(err)
	}
	step := func(source, kind, name string, started, ended int, outcome string) StepProgress {
		s := StepProgress{Name: name, Kind: kind, Source: source, Outcome: outcome}
		if started >= 0 {
			s.Started = minute(started)
		}
		if ended >= 0 {
			s.Ended = minute(ended)
		}
		return s
	}
	rebase := step(SourceResolve, LineStep, StepRebase, 0, 1, "passed")
	closeOut := step(SourceResolve, LineStep, StepCloseOut, 2, 12, "passed")
	verifyRebase := step(SourceVerify, LineStep, "rebase", 3, 4, "passed")
	check := step(SourceVerify, LineStep, "check", 5, 6, "passed")
	gofmt := step(SourceVerify, LineTier, "gofmt", -1, 7, "reused")
	goTest := step(SourceVerify, LineTier, "go-test", 8, 11, "passed")
	lint := step(SourceVerify, LineTier, "lint", 9, 10, "passed")
	open := func(s StepProgress) StepProgress {
		s.Ended, s.Outcome = time.Time{}, ""
		return s
	}
	for _, c := range []struct {
		lines      int
		step, tier string
		steps      []StepProgress
	}{
		{0, "", "", nil},
		{1, StepRebase, "", []StepProgress{open(rebase)}},
		{2, StepRebase, "", []StepProgress{open(rebase)}}, // what git printed
		{3, "", "", []StepProgress{rebase}},
		{4, "", "", []StepProgress{rebase, open(closeOut)}},
		{6, StepVerify, "", []StepProgress{rebase, open(closeOut), open(verifyRebase)}},
		{10, StepVerify, "", []StepProgress{rebase, open(closeOut), verifyRebase, check, gofmt}},
		{12, StepVerify, "lint", []StepProgress{rebase, open(closeOut), verifyRebase, check, gofmt, open(goTest), open(lint)}},
		{13, StepVerify, "go-test", []StepProgress{rebase, open(closeOut), verifyRebase, check, gofmt, open(goTest), lint}},
		{14, StepVerify, "", []StepProgress{rebase, open(closeOut), verifyRebase, check, gofmt, goTest, lint}},
		{17, StepCommit, "", []StepProgress{rebase, open(closeOut), verifyRebase, check, gofmt, goTest, lint}},
		{18, StepCommit, "", []StepProgress{rebase, closeOut, verifyRebase, check, gofmt, goTest, lint}},
	} {
		log := strings.Join(resolveLog[:c.lines], "\n")
		if c.lines > 0 {
			log += "\n"
		}
		if err := os.WriteFile(LogPath(cache, "S-0001"), []byte(log), 0o644); err != nil {
			t.Fatal(err)
		}
		want := Progress{ID: job.ID, Started: minute(0), Head: "head-a", Kind: KindResolve, Step: c.step, Tier: c.tier}
		if p, ok, err := Running(cache, "S-0001"); err != nil || !ok || p != want {
			t.Errorf("after %d lines, running: %+v %v %v\nwant %+v", c.lines, p, ok, err, want)
		}
		wantStatus := JobStatus{Job: job, Step: c.step, Tier: c.tier, Steps: c.steps, Log: LogPath(cache, "S-0001")}
		if st, ok, err := Status(cache, "S-0001"); err != nil || !ok || !reflect.DeepEqual(st, wantStatus) {
			t.Errorf("after %d lines, the status: %+v %v %v\nwant %+v", c.lines, st, ok, err, wantStatus)
		}
	}

	// a job sent back after a tier began: Running answers false, Status the
	// job's end and no tier running
	cut := strings.Join(resolveLog[:12], "\n") + "\n"
	if err := os.WriteFile(LogPath(cache, "S-0001"), []byte(cut), 0o644); err != nil {
		t.Fatal(err)
	}
	code := 1
	job.Ended, job.ExitCode, job.Verdict, job.StoppedAt = minute(20), &code, VerdictStopped, "go-test"
	job.Outcome, job.Thread, job.Reason = OutcomeSentBack, "TH-0042", "the close-out stopped at go-test"
	if err := WriteJob(dir, job); err != nil {
		t.Fatal(err)
	}
	if p, ok, err := Running(cache, "S-0001"); ok || err != nil || p != (Progress{}) {
		t.Errorf("an ended job is not running: %+v %v %v", p, ok, err)
	}
	st, ok, err := Status(cache, "S-0001")
	if err != nil || !ok || st.Running() || st.Tier != "" || st.Step != StepVerify || st.Outcome != OutcomeSentBack || st.Thread != "TH-0042" || len(st.Steps) != 7 {
		t.Fatalf("the ended job's status: %+v %v %v", st, ok, err)
	}
	data, err := json.Marshal(st)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`"id":"S-0001-20261116T030000Z"`, `"kind":"resolve"`, `"outcome":"sent back"`, `"thread":"TH-0042"`,
		`"reason":"the close-out stopped at go-test"`, `"step":"flai verify"`, `"log":"` + LogPath(cache, "S-0001") + `"`,
		`{"name":"gofmt","kind":"tier","source":"verify","ended":"2026-11-16T03:07:00Z","outcome":"reused"}`,
		`{"name":"go-test","kind":"tier","source":"verify","started":"2026-11-16T03:08:00Z"}`,
	} {
		if !strings.Contains(string(data), want) {
			t.Errorf("the status as JSON lacks %s:\n%s", want, data)
		}
	}
	if strings.Contains(string(data), `"tier":`) || strings.Contains(string(data), `"conflicts"`) || strings.Contains(string(data), `"round`) {
		t.Errorf("the status as JSON names a tier running, conflicts, or rounds it had none of:\n%s", data)
	}

	// a job whose story left review while it ran: Status reads its outcome
	job.ExitCode, job.Verdict, job.StoppedAt, job.Thread = new(int), VerdictPassed, "", ""
	job.Outcome, job.Reason = OutcomeLeft, "S-0001 is in in-progress, moved there by alex at 2026-11-16T03:15:00Z"
	if err := WriteJob(dir, job); err != nil {
		t.Fatal(err)
	}
	if st, ok, err := Status(cache, "S-0001"); err != nil || !ok || st.Running() || st.Outcome != OutcomeLeft || st.Reason != job.Reason {
		t.Errorf("the status of a job whose story left review: %+v %v %v", st, ok, err)
	}
	if data, err := json.Marshal(job); err != nil || !strings.Contains(string(data), `"outcome":"left review"`) {
		t.Errorf("the job as JSON: %s %v", data, err)
	}

	// a rebase that stopped on conflicts: the job names them
	job.StoppedAt, job.Conflicts, job.Thread = StepRebase, []string{"flai/x.go", "docs/y.md"}, "TH-0043"
	if err := WriteJob(dir, job); err != nil {
		t.Fatal(err)
	}
	if j, _, err := ReadJob(cache, "S-0001"); err != nil || !reflect.DeepEqual(j.Conflicts, job.Conflicts) || j.Kind != KindResolve {
		t.Errorf("the conflicts read back: %+v %v", j, err)
	}

	// ADR-0330 §6: a resolve job whose close-out syncs for a second round
	// reads its round and why as a close-out does, and the sync is its step
	job = Job{ID: "S-0001-20261116T040000Z", Story: "S-0001", Kind: KindResolve, By: "operator", Started: minute(0), Head: "head-a"}
	if err := WriteJob(dir, job); err != nil {
		t.Fatal(err)
	}
	why := "main moved during the run and sends back integration for flai/internal/verify/story.go"
	second := strings.Join(resolveLog[:17], "\n") + "\nclose-out: flai verify S-0001 --sync-only\nverify: S-0001 stopped at sync (failed)\n" +
		"close-out: " + why + "; flai stream sync S-0001 (round 2 of 3)\n"
	if err := os.WriteFile(LogPath(cache, "S-0001"), []byte(second), 0o644); err != nil {
		t.Fatal(err)
	}
	if p, ok, err := Running(cache, "S-0001"); err != nil || !ok || p.Step != StepSync || p.Round != 2 || p.Rounds != 3 {
		t.Errorf("a resolve job syncing for its second round: %+v %v %v", p, ok, err)
	}
	if st, ok, err := Status(cache, "S-0001"); err != nil || !ok || st.Step != StepSync || st.Round != 2 || st.Rounds != 3 || !reflect.DeepEqual(st.RoundReasons, []RoundReason{{Round: 2, Why: why}}) {
		t.Errorf("the status of a resolve job in its second round: %+v %v %v", st, ok, err)
	}
}

// ADR-0330 §5: a round line reads into the round it starts, the most the
// close-out may run, and its why, all before the last sync of the story's,
// so that a why holding "; " reads whole; a line of another story's, of the
// first round, past the rounds, or of another shape is none.
func TestARoundLineReadsTheRoundItStartsAndWhy(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		line   string
		want   RoundReason
		rounds int
	}{
		{"close-out: the branch is behind main; flai stream sync S-0001 (round 2 of 3)", RoundReason{Round: 2, Why: "the branch is behind main"}, 3},
		{"close-out: main moved during the run; flai stream sync S-0001 (round 3 of 3)", RoundReason{Round: 3, Why: "main moved during the run"}, 3},
		{"close-out: main moved during the run and sends back unit; integration for a.go; b.go; flai stream sync S-0001 (round 2 of 5)",
			RoundReason{Round: 2, Why: "main moved during the run and sends back unit; integration for a.go; b.go"}, 5},
	} {
		got, rounds, ok := roundLine(c.line, "S-0001")
		if !ok || got != c.want || rounds != c.rounds {
			t.Errorf("%q reads %+v of %d %v, want %+v of %d", c.line, got, rounds, ok, c.want, c.rounds)
		}
	}
	for _, line := range []string{
		"close-out: the branch is behind main; flai stream sync S-0002 (round 2 of 3)",
		"close-out: the branch is behind main; flai stream sync S-00011 (round 2 of 3)",
		"close-out: the branch is behind main; flai stream sync S-0001 (round 1 of 3)",
		"close-out: the branch is behind main; flai stream sync S-0001 (round 4 of 3)",
		"close-out: the branch is behind main; flai stream sync S-0001 (round two of 3)",
		"close-out: the branch is behind main; flai stream sync S-0001 (round 2 of 3",
		"close-out: the branch is behind main; flai stream sync S-0001 (round 2)",
		"close-out: ; flai stream sync S-0001 (round 2 of 3)",
		"verify: the branch is behind main; flai stream sync S-0001 (round 2 of 3)",
		"close-out: S-0001 passed every step in round 2 of 3; ready to move to review",
	} {
		if got, rounds, ok := roundLine(line, "S-0001"); ok {
			t.Errorf("%q reads as a round line: %+v of %d", line, got, rounds)
		}
	}
}

// ADR-0312 §4: a state job is written to and read from its own file, apart
// from the close-out's, with its state, entry, and steps; its steps are
// labelled as its log names them; Status and Running read it as the story's
// last job, with its own log and its rebase as its step, only once it ran a
// step and started after the close-out, and never one that skipped every
// step.
func TestAStateJobIsKeptApartAndStandsAsTheLastJobOnlyOnceItRanAStep(t *testing.T) {
	t.Parallel()
	cache := t.TempDir()
	dir := Dir(cache)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	closeOut := Job{ID: "S-0001-20261116T030000Z", Story: "S-0001", By: "agent-S-0001", Started: minute(0)}
	if err := WriteJob(dir, closeOut); err != nil {
		t.Fatal(err)
	}
	skipped := Job{ID: "S-0001-20261116T030500Z", Story: "S-0001", Kind: KindState, By: "flai", Started: minute(5), Ended: minute(5), State: "review", Entry: minute(4),
		StateSteps: []StateStep{{Kind: StateStepRebase, Name: StepRebase, Outcome: StepSkipped, Reason: "no step after it runs"}, {Kind: StateStepKluster, Name: "deploy", Outcome: StepSkipped}}}
	if err := WriteJob(dir, skipped); err != nil {
		t.Fatal(err)
	}
	if j, ok, err := ReadJob(cache, "S-0001"); err != nil || !ok || j.ID != closeOut.ID {
		t.Fatalf("a state job wrote over the close-out's: %+v %v %v", j, ok, err)
	}
	s, ok, err := ReadStateJob(cache, "S-0001")
	if err != nil || !ok || !reflect.DeepEqual(s, skipped) || s.RanAny() {
		t.Fatalf("the state job read back: %+v %v %v", s, ok, err)
	}
	if st, ok, err := Status(cache, "S-0001"); err != nil || !ok || st.ID != closeOut.ID || st.Log != LogPath(cache, "S-0001") {
		t.Errorf("a state job that skipped every step stands as the last job: %+v %v %v", st, ok, err)
	}
	ran := Job{ID: "S-0001-20261116T031000Z", Story: "S-0001", Kind: KindState, By: "flai", Started: minute(10), State: "integration", Entry: minute(9),
		StateSteps: []StateStep{{Kind: StateStepRebase, Name: StepRebase, Started: minute(10)}, {Kind: StateStepSuite, Name: "smoke"}, {Kind: StateStepSuite, Name: "all"}, {Kind: StateStepKluster, Name: "checks"}}}
	if err := WriteJob(dir, ran); err != nil {
		t.Fatal(err)
	}
	var labels []string
	for _, step := range ran.StateSteps {
		labels = append(labels, step.Label())
	}
	if want := []string{"rebase", "suite smoke", "every suite", "kluster checks"}; !reflect.DeepEqual(labels, want) || !ran.RanAny() {
		t.Errorf("the steps' labels %q, want %q", labels, want)
	}
	log := StartedLine(SourceState, "S-0001", LineStep, StepRebase, minute(10)) + "\n"
	if err := os.WriteFile(File(dir, "S-0001", StateLogSuffix), []byte(log), 0o644); err != nil {
		t.Fatal(err)
	}
	if p, ok, err := Running(cache, "S-0001"); err != nil || !ok || p.ID != ran.ID || p.Kind != KindState || p.Step != StepRebase {
		t.Errorf("the running state job: %+v %v %v", p, ok, err)
	}
	st, ok, err := Status(cache, "S-0001")
	if err != nil || !ok || st.ID != ran.ID || st.Log != JobLogPath(cache, ran) || st.Log != File(dir, "S-0001", StateLogSuffix) ||
		len(st.Steps) != 1 || st.Steps[0].Source != SourceState || st.Steps[0].Name != StepRebase {
		t.Errorf("the state job as the last job: %+v %v %v", st, ok, err)
	}
	later := closeOut
	later.ID, later.Started = "S-0001-20261116T032000Z", minute(20)
	if err := WriteJob(dir, later); err != nil {
		t.Fatal(err)
	}
	if st, ok, err := Status(cache, "S-0001"); err != nil || !ok || st.ID != later.ID {
		t.Errorf("a close-out after the state job is not the last job: %+v %v %v", st, ok, err)
	}
}

// S-0889, I-0424: RunningJob is the story's job that runs now, its close-out
// or its state job, even a state job that has run no step yet; never an
// ended job, another story's, one whose flai serve has ended, or one that
// names no flai serve, as a flai serve older than S-0889 wrote it (ADR-0346).
func TestRunningJobIsTheStorysJobThatRunsNow(t *testing.T) {
	t.Parallel()
	// the one flai serve alive is PID 100, started at 7
	alive := func(pid int, start int64) bool { return pid == 100 && start == 7 }
	code := 0
	closeOut := Job{ID: "S-0001-20261208T090000Z", Story: "S-0001", By: "agent-S-0001", Started: minute(0), ServePID: 100, ServeStart: 7}
	ended := closeOut
	ended.Ended, ended.ExitCode, ended.Verdict = minute(1), &code, VerdictPassed
	state := Job{ID: "S-0001-20261208T090500Z", Story: "S-0001", Kind: KindState, By: "flai", Started: minute(5), State: "review", Entry: minute(4), ServePID: 100, ServeStart: 7,
		StateSteps: []StateStep{{Kind: StateStepRebase, Name: StepRebase}, {Kind: StateStepSuite, Name: "smoke"}}}
	dead := closeOut
	dead.ServePID = 200
	reused := closeOut
	reused.ServeStart = 8
	unnamed := closeOut
	unnamed.ServePID, unnamed.ServeStart = 0, 0
	other := closeOut
	other.ID, other.Story = "S-0002-20261208T090000Z", "S-0002"
	for _, c := range []struct {
		name string
		jobs []Job
		want string
	}{
		{"no job", nil, ""},
		{"an ended job", []Job{ended}, ""},
		{"a running close-out", []Job{closeOut}, closeOut.ID},
		{"a running state job that has run no step", []Job{ended, state}, state.ID},
		{"a running job whose flai serve has ended", []Job{dead}, ""},
		{"a running job whose flai serve's PID another process has", []Job{reused}, ""},
		{"a running job a flai serve older than S-0889 wrote", []Job{unnamed}, ""},
		{"another story's running job", []Job{other}, ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			cache := t.TempDir()
			dir := Dir(cache)
			if err := os.MkdirAll(dir, 0o755); err != nil {
				t.Fatal(err)
			}
			for _, j := range c.jobs {
				if err := WriteJob(dir, j); err != nil {
					t.Fatal(err)
				}
			}
			j, ok, err := RunningJob(cache, "S-0001", alive)
			if err != nil || ok != (c.want != "") || j.ID != c.want {
				t.Errorf("the running job: %+v %v %v, want %q", j, ok, err, c.want)
			}
		})
	}
}
