package serve

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"os"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/hostapi"
	"github.com/bytepunx/system-flow/flai/internal/mergequeue"
	"github.com/bytepunx/system-flow/flai/internal/metrics"
	"github.com/bytepunx/system-flow/flai/internal/statsread"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// laneClock is a clock the test moves by hand, so that each event of the
// lane falls at a second of its own and each job runs for as long as the
// test says.
type laneClock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *laneClock) now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.t
}

func (c *laneClock) advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.t = c.t.Add(d)
}

// nextMonday is 10:00 UTC on the Monday after the week that holds now, so
// that every event of the test falls in one ISO week, after the lab's own
// moves at the real time.
func nextMonday(now time.Time) time.Time {
	day := now.UTC().Truncate(24 * time.Hour)
	return day.AddDate(0, 0, 7-(int(day.Weekday())+6)%7).Add(10 * time.Hour)
}

// writeServeJournal writes entries to path as flai serve's host journal
// holds them, one JSON object a line (cmd's app.journal).
func writeServeJournal(t *testing.T, path string, entries []hostapi.Entry) {
	t.Helper()
	var b strings.Builder
	for _, e := range entries {
		line, err := json.Marshal(e)
		if err != nil {
			t.Fatal(err)
		}
		b.Write(line)
		b.WriteByte('\n')
	}
	if err := os.WriteFile(path, []byte(b.String()), 0o600); err != nil {
		t.Fatal(err)
	}
}

// jobWord is the word after "job" in a journal entry's detail, as the rework
// section reads a job's ID, "" when there is none.
func jobWord(detail string) string {
	words := strings.Fields(detail)
	for i := 0; i+1 < len(words); i++ {
		if words[i] == "job" {
			return strings.TrimSuffix(words[i+1], ":")
		}
	}
	return ""
}

// ADR-0396, metrics.md § Rework (E-0041), ADR-0394 choice 11: what the
// validating lane journals and how it moves a story is what flai stats'
// rework section counts. One story is driven through the lane: it enters
// (job 1), main moves by a path of its change and its job restarts (job 2,
// the same entry), the restarted job's suite fails and sends it back, its
// agent brings it back to review after 5 minutes, it is approved and enters
// again (job 3), and it passes and lands. The host journal the run recorded
// is written as journal.jsonl holds it and read as flai stats reads it, with
// the items, through statsread and metrics.Compute.
func TestTheLanesJournalCountsWhereTheReworkSectionSays(t *testing.T) {
	t.Parallel()
	const (
		entryJob   = 40 * time.Second // job 1, the entry's, ended by main's move
		restartJob = 25 * time.Second // job 2, the restart, whose suite fails
		againJob   = 70 * time.Second // job 3, the second entry's, which passes
		rework     = 5 * time.Minute  // from the send-back to the return to review
		look       = 10 * time.Second // between the looks
	)
	lab, git, during := newMainLab(t)
	clock := &laneClock{t: nextMonday(time.Now())}
	lab.pass.o.Now = clock.now
	during(func() { git.move("main-1", laneStoryChange) })
	pass := lab.fake.answer
	var suites atomic.Int32
	lab.fake.answer = func(argv []string, out io.Writer) int {
		if strings.HasPrefix(strings.Join(argv, " "), suiteArgv(lab.story, "integration")) {
			switch suites.Add(1) {
			case 1:
				clock.advance(entryJob)
			case 2:
				clock.advance(restartJob)
				_, _ = io.WriteString(out, "failed tier go-test\n")
				return 1
			default:
				clock.advance(againJob)
			}
		}
		return pass(argv, out)
	}
	// flai accept --lane, landing the story at the test's clock
	lab.pass.landing.accept = func(_ context.Context, dir, story, by, job string) error {
		lab.set(func() { lab.landings = append(lab.landings, strings.Join([]string{dir, story, by, job}, " ")) })
		it, err := lab.repo.Get(story)
		if err != nil {
			return err
		}
		if _, err := lab.repo.Transition(it, workitem.Done, by, "accepted", clock.now()); err != nil {
			return err
		}
		_, err = mergequeue.Update(lab.repo.CacheDir(), func(s *mergequeue.State) error {
			s.Dequeue(story)
			s.RecordOutcome(mergequeue.Outcome{Story: story, Outcome: mergequeue.OutcomeLanded, At: clock.now()})
			return nil
		})
		return err
	}
	status := func(want string) {
		t.Helper()
		if got, _ := lab.laneStatus(lab.story); got != want {
			t.Fatalf("%s is %s, want %s:\n%s", lab.story, got, want, lab.logs.String())
		}
	}

	lab.laneApprove(lab.story, "alex", clock.now())
	lab.lookOnce() // enters the lane
	status("validating")
	clock.advance(look)
	lab.lookOnce() // job 1 runs; main moves by the story's path; it restarts
	status("validating")
	clock.advance(look)
	lab.lookOnce() // job 2 runs; its suite fails; it is sent back
	status(workitem.InProgress)
	clock.advance(rework)
	lab.moveAt(workitem.Review, "agent-"+lab.story, clock.now()) // as its agent would after a fix
	lab.laneApprove(lab.story, "alex", clock.now())
	clock.advance(look)
	lab.lookOnce() // enters the lane again
	status("validating")
	clock.advance(look)
	lab.lookOnce() // job 3 runs, passes, and lands the story
	status(workitem.Done)

	lab.mu.Lock()
	entries := append([]hostapi.Entry(nil), lab.entries...)
	lab.mu.Unlock()
	serveDir := Dir(t.TempDir())
	writeServeJournal(t, serveDir.Journal(), entries)

	log := slog.New(slog.DiscardHandler)
	items, opt, err := statsread.Read(noGitRun{}, lab.repo, log)
	if err != nil {
		t.Fatal(err)
	}
	opt.CloseOuts = statsread.CloseOuts(serveDir.Journal(), lab.repo, log)
	if opt.CloseOuts == nil {
		t.Fatal("flai stats read no serve journal")
	}
	opt.Now, opt.Since, opt.Type = clock.now().Add(time.Hour), 28*24*time.Hour, workitem.Story

	// The journal holds each lane event, in order, as the rework section
	// reads an entry: action close-out, the project's root, the story its
	// first word, and the job the word after "job"; and state.job's start and
	// end for each of the three jobs, the end with its verdict, each saying it
	// was started on entering the lane, which tells the entry's job from a
	// revalidation. The section counts the state jobs and the story's
	// transitions; the lane.* entries it reads as no validation, so their
	// form is held here, each tied to the job the section counts or leaves
	// out: lane.restarted to job 1, lane.sent_back, with its cause, to job 2,
	// and lane.landed to job 3.
	type event struct{ method, job, verdict string }
	var got []event
	jobs := map[string]bool{}
	for _, e := range opt.CloseOuts.Entries {
		if !strings.HasPrefix(e.Method, "lane.") && e.Method != stateMethod {
			continue
		}
		if e.Action != closeOutAction || e.Root != opt.CloseOuts.Root || !strings.HasPrefix(e.Detail, lab.story+" ") {
			t.Errorf("journal entry %+v is not one of %s's close-outs in %s", e, lab.story, opt.CloseOuts.Root)
		}
		ev := event{method: e.Method, job: jobWord(e.Detail), verdict: e.Verdict}
		if e.Method == stateMethod {
			ev.method += " " + e.Outcome
			if !strings.Contains(e.Detail, " on entering validating") {
				t.Errorf("state job entry %q does not say it was started on entering validating", e.Detail)
			}
			jobs[ev.job] = true
		}
		if e.Method == laneSentBackMethod && !strings.Contains(e.Detail, " cause="+metrics.CauseSuite+" ") {
			t.Errorf("lane.sent_back %q does not name cause %s", e.Detail, metrics.CauseSuite)
		}
		got = append(got, ev)
	}
	if len(jobs) != 3 {
		t.Errorf("the journal names state jobs %v, want three", jobs)
	}
	var job [4]string // job[n] is job n's ID, as its start names it
	n := 0
	for _, ev := range got {
		if ev.method == stateMethod+" started" {
			n++
			if n < len(job) {
				job[n] = ev.job
			}
		}
	}
	want := []event{
		{method: laneEnteredMethod},
		{method: stateMethod + " started", job: job[1]},
		{method: stateMethod + " failed", job: job[1], verdict: "stopped"}, // main moved
		{method: laneRestartedMethod, job: job[1]},
		{method: stateMethod + " started", job: job[2]},
		// the send-back is journalled as the job settles, before its end
		{method: laneSentBackMethod, job: job[2]},
		{method: stateMethod + " failed", job: job[2], verdict: "stopped"}, // its suite failed
		{method: laneEnteredMethod},
		{method: stateMethod + " started", job: job[3]},
		{method: stateMethod + " done", job: job[3], verdict: "passed"},
		{method: laneLandedMethod, job: job[3]},
	}
	if !slices.Equal(got, want) {
		t.Errorf("the lane's and its state jobs' journal = %+v, want %+v", got, want)
	}

	rep := metrics.Compute(items, opt)
	if rep.Rework == nil {
		t.Fatal("the report has no rework")
	}
	week := clock.now().AddDate(0, 0, -((int(clock.now().Weekday()) + 6) % 7)).Format("2006-01-02")
	var wk *metrics.ReworkWeek
	for i := range rep.Rework.Weeks {
		w := &rep.Rework.Weeks[i]
		if w.Start == week {
			wk = w
			continue
		}
		if w.Landed != 0 || w.ReworkSeconds != 0 || (w.SentBack != nil && w.SentBack.Total != 0) || (w.Revalidations != nil && w.Revalidations.Total != 0) {
			t.Errorf("week %s counts rework: %+v; want all of it in %s", w.Start, *w, week)
		}
	}
	if wk == nil {
		t.Fatalf("rework.weeks[] has no week starting %s: %+v", week, rep.Rework.Weeks)
	}

	// One landing: the move into done, of the accepted kind.
	if wk.Landed != 1 {
		t.Errorf("landed = %d, want 1", wk.Landed)
	}
	// One revalidation, job 2: it started while the story waited in
	// validating, the state the acceptance leaves from, and was the second
	// state job of that stretch, so not the one the story entered with
	// (ADR-0396 §3: "such as the lane's restart"). Job 1 was the first of the
	// stretch, though main's move ended it; job 3 is the first of the second
	// entry's stretch, so the second entry makes none. State jobs are asked
	// by flai (storygit.SentBackAuthor), and job 2 ended stopped at its suite.
	wantRev := metrics.Revalidations{Total: 1, By: metrics.RequesterCounts{Flai: 1}, Outcome: metrics.OutcomeCounts{Stopped: 1}}
	if wk.Revalidations == nil || *wk.Revalidations != wantRev {
		t.Errorf("revalidations = %+v, want %+v", wk.Revalidations, wantRev)
	}
	if wk.RevalidationsPerLanded == nil || *wk.RevalidationsPerLanded != 1 {
		t.Errorf("revalidations_per_landed = %v, want 1: one revalidation over one landing", wk.RevalidationsPerLanded)
	}
	// One send-back, validating → in-progress, which has the send-back
	// effect, out of a waiting state; its move note begins "state job", so
	// its cause is suite.
	wantBack := metrics.SentBackCauses{Total: 1, Suite: 1}
	if wk.SentBack == nil || *wk.SentBack != wantBack {
		t.Errorf("sent_back = %+v, want %+v", wk.SentBack, wantBack)
	}
	// From the send-back to the return into review, a waiting state.
	if wk.ReworkSeconds != int64(rework.Seconds()) {
		t.Errorf("rework_seconds = %d, want %d", wk.ReworkSeconds, int64(rework.Seconds()))
	}
	// The job time of the one revalidation, job 2's duration_ms; not job 1's
	// or job 3's, which are no revalidations. Each job runs for a time of its
	// own, so that a job counted in another's place shows here even where the
	// counts by who asked and how it ended come out the same.
	if wk.JobSeconds == nil || *wk.JobSeconds != int64(restartJob.Seconds()) {
		t.Errorf("job_seconds = %v, want %d, job 2's duration alone", wk.JobSeconds, int64(restartJob.Seconds()))
	}
	// One revalidation is under the three a repeated story has.
	if wk.Repeated == nil || len(*wk.Repeated) != 0 {
		t.Errorf("repeated = %v, want none", wk.Repeated)
	}

	var item *metrics.ItemRework
	for _, m := range rep.Items {
		if m.ID == lab.story {
			item = m.Rework
		}
	}
	if item == nil {
		t.Fatalf("items[] has no rework for %s", lab.story)
	}
	if item.Revalidations == nil || *item.Revalidations != 1 || item.SentBack == nil || *item.SentBack != wantBack ||
		item.ReworkSeconds != int64(rework.Seconds()) || item.JobSeconds == nil || *item.JobSeconds != int64(restartJob.Seconds()) {
		t.Errorf("%s's rework = revalidations %v, sent_back %+v, rework_seconds %d, job_seconds %v; want 1, %+v, %d, %d",
			lab.story, item.Revalidations, item.SentBack, item.ReworkSeconds, item.JobSeconds, wantBack, int64(rework.Seconds()), int64(restartJob.Seconds()))
	}
}
