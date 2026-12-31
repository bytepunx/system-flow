package serve

import (
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/closeout"
	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/hostapi"
	"github.com/bytepunx/system-flow/flai/internal/kluster"
	"github.com/bytepunx/system-flow/flai/internal/mergequeue"
	"github.com/bytepunx/system-flow/flai/internal/metrics"
	"github.com/bytepunx/system-flow/flai/internal/preview"
	"github.com/bytepunx/system-flow/flai/internal/workflow"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// landLab is a lane lab whose suites pass and whose landing a fake runs in
// place of flai accept --lane: it records each landing, refuses it with
// refusal while that is set, and otherwise lands the story as flai accept
// does, moving it to done and recording its approval landed. What main's
// checkout holds the landing on, it answers from moved, at main's head
// movedTo, and overwritten.
type landLab struct {
	*laneLab
	git *resolveGit

	lmu         sync.Mutex
	landings    []string // dir story by job
	refusal     error
	moved       string
	movedTo     string
	overwritten []string
}

// newLandLab is the lab on the lane's fixture board.
func newLandLab(t *testing.T) *landLab {
	t.Helper()
	lab := &landLab{laneLab: newLaneLab(t, true)}
	lab.git = lab.pass.o.Git.(laneGit).resolveGit
	lab.fake.answer = passing(lab.verifyLab)
	lab.pass.landing.accept = lab.accept
	lab.pass.landing.mainMoved = func(execx.Runner, *workitem.Repo, *workitem.Item, closeout.Job) preview.LaneMove {
		lab.lmu.Lock()
		defer lab.lmu.Unlock()
		if lab.moved == "" {
			return preview.LaneMove{}
		}
		return preview.LaneMove{Main: "main", From: "main-0", To: lab.movedTo, Paths: []string{"flai/x.go"}, Why: lab.moved}
	}
	lab.pass.landing.overwrites = func(execx.Runner, *workitem.Repo, string) ([]string, error) {
		lab.lmu.Lock()
		defer lab.lmu.Unlock()
		return slices.Clone(lab.overwritten), nil
	}
	return lab
}

// accept is the lab's flai accept --lane.
func (lab *landLab) accept(_ context.Context, dir, story, by, job string) error {
	lab.lmu.Lock()
	lab.landings = append(lab.landings, strings.Join([]string{dir, story, by, job}, " "))
	refusal := lab.refusal
	lab.lmu.Unlock()
	if refusal != nil {
		return &laneRefusal{err: refusal}
	}
	it, err := lab.repo.Get(story)
	if err != nil {
		return err
	}
	if _, err := lab.repo.Transition(it, workitem.Done, "alex", "accepted", time.Now()); err != nil {
		return err
	}
	_, err = mergequeue.Update(lab.repo.CacheDir(), func(s *mergequeue.State) error {
		s.Dequeue(story)
		s.RecordOutcome(mergequeue.Outcome{Story: story, Outcome: mergequeue.OutcomeLanded, At: time.Now()})
		return nil
	})
	return err
}

// landed are the landings the lab's flai accept --lane was asked for.
func (lab *landLab) landed() []string {
	lab.lmu.Lock()
	defer lab.lmu.Unlock()
	return slices.Clone(lab.landings)
}

// approved reports whether story's approval is in the queue's state.
func (lab *landLab) approved(story string) bool {
	st := lab.laneState()
	_, ok := st.EnqueuedAs(story)
	return ok
}

// set sets what the lab answers, under its lock.
func (lab *landLab) set(f func()) {
	lab.lmu.Lock()
	defer lab.lmu.Unlock()
	f()
}

// inLaneWithJob approves the lab's story as by, pulls it into the lane, runs
// before, when given, and runs its state job, which lands it, or not, as the
// lab answers.
func (lab *landLab) inLaneWithJob(by string, before func()) closeout.Job {
	lab.t.Helper()
	lab.laneApprove(lab.story, by, time.Date(2026, 12, 18, 9, 0, 0, 0, time.UTC))
	lab.lookOnce()
	if status, _ := lab.laneStatus(lab.story); status != "validating" {
		lab.t.Fatalf("%s is %s, want it pulled into validating:\n%s", lab.story, status, lab.logs.String())
	}
	if before != nil {
		before()
	}
	lab.lookOnce()
	j, ok := lab.stateJob()
	if !ok || j.Running() || j.State != "validating" {
		lab.t.Fatalf("the state job of %s's entry into the lane: %+v %v", lab.story, j, ok)
	}
	return j
}

// laneEntries are the lane's journal entries of method.
func (lab *landLab) laneEntries(method string) []hostapi.Entry {
	var out []hostapi.Entry
	for _, e := range lab.laneJournal() {
		if e.Method == method {
			out = append(out, e)
		}
	}
	return out
}

// ADR-0394 § Decision 2, step 4: a state job that passes in the lane lands
// the story through flai accept --lane on that job, in the main checkout, as
// whoever approved it, the operator by name and the orchestrator as
// orchestrator; the landing is journalled once as lane.landed, by the
// approver, with the job and the commit main is at, after the job's own end.
// Nothing is sent back, and the lane's room frees for the next approved
// story.
func TestALaneJobThatPassesLandsTheStoryAsItsApprover(t *testing.T) {
	t.Parallel()
	for _, by := range []string{"alex", workitem.ActivityOrchestrator} {
		t.Run(by, func(t *testing.T) {
			t.Parallel()
			lab := newLandLab(t)
			next := lab.laneStory("Next")
			j := lab.inLaneWithJob(by, nil)
			lab.laneApprove(next, "alex", time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC))

			want := []string{mainCheckout(lab.repo) + " " + lab.story + " " + by + " " + j.ID}
			if got := lab.landed(); !slices.Equal(got, want) {
				t.Fatalf("the landings = %q, want %q:\n%s", got, want, lab.logs.String())
			}
			if j.Verdict != closeout.VerdictPassed || j.Outcome != closeout.OutcomeStayedInState {
				t.Errorf("the state job = %+v, want it passed and recorded so before the landing", j)
			}
			if status, _ := lab.laneStatus(lab.story); status != workitem.Done {
				t.Fatalf("%s is %s, want it landed", lab.story, status)
			}
			got := lab.laneEntries(laneLandedMethod)
			wantDetail := lab.story + " job " + j.ID + " landed from validating at " + laneMain + ", approved by " + by + " at 2026-12-18T09:00:00Z"
			if len(got) != 1 || got[0].By != by || got[0].Outcome != "done" || got[0].Action != closeOutAction || got[0].Detail != wantDetail {
				t.Fatalf("lane.landed = %+v, want one by %s: %q", got, by, wantDetail)
			}
			states := lab.stateJournal()
			if len(states) != 2 || states[1].Outcome != "done" {
				t.Errorf("the state job's journal = %+v, want its start and its end", states)
			}
			if n := len(lab.laneEntries(laneSentBackMethod)) + len(lab.laneEntries(laneReturnedMethod)); n != 0 {
				t.Errorf("a landing journalled %d send-backs or returns", n)
			}

			lab.laneLook()
			if status, _ := lab.laneStatus(next); status != "validating" {
				t.Errorf("%s is %s, want it pulled once the landing freed the lane", next, status)
			}
			lab.lookOnce()
			if n := len(lab.landed()); n != 1 {
				t.Errorf("a later look landed %d times in all, want the one landing", n)
			}
		})
	}
}

// ADR-0394 choice 7: a landing flai accept refuses for the story's own
// reason, with main's checkout clean and main not moved, returns the story
// from the lane to review, as flai, saying why, withdraws its approval, and
// is journalled once as lane.returned; nothing is sent back, and a later
// look neither lands it nor pulls it again.
func TestALandingRefusedForTheStorysOwnReasonReturnsItToReview(t *testing.T) {
	t.Parallel()
	lab := newLandLab(t)
	lab.set(func() { lab.refusal = errors.New("flai accept: exit status 4: a thread on the story is open") })
	j := lab.inLaneWithJob("alex", nil)

	status, last := lab.laneStatus(lab.story)
	if status != workitem.Review || last.By != workflow.MoverFlai {
		t.Fatalf("%s is %s, moved by %s; want it returned to review by flai", lab.story, status, last.By)
	}
	it, err := lab.repo.Get(lab.story)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(it.Body, "refused for the story's own reason: flai accept: exit status 4: a thread on the story is open; flai returned it to review and withdrew its approval") {
		t.Errorf("the move's note does not say why:\n%s", it.Body)
	}
	if lab.approved(lab.story) {
		t.Error("the approval was not withdrawn")
	}
	got := lab.laneEntries(laneReturnedMethod)
	want := lab.story + " job " + j.ID + " returned from validating to review, approval by alex withdrawn: flai accept: exit status 4: a thread on the story is open"
	if len(got) != 1 || got[0].By != queueAuthor || got[0].Outcome != "done" || got[0].Detail != want {
		t.Fatalf("lane.returned = %+v, want one: %q", got, want)
	}
	if n := lab.preflights.Load(); n != 2 {
		t.Errorf("%d preflights ran, want the pull's and one after the refusal to tell main's from the story's", n)
	}
	if n := len(lab.laneEntries(laneSentBackMethod)); n != 0 {
		t.Errorf("a return journalled %d send-backs", n)
	}
	lab.set(func() { lab.refusal = nil })
	lab.lookOnce()
	if status, _ := lab.laneStatus(lab.story); status != workitem.Review || len(lab.landed()) != 1 {
		t.Errorf("%s is %s after %d landings; want it left in review, unapproved", lab.story, status, len(lab.landed()))
	}
}

// S-1027: flai accept --lane whose rebase stops on conflicts sends the story
// back to in-progress itself and exits refusing (sendBackUnsettled). The
// landing reads the story again, so it never returns that story to review:
// it stays in in-progress, its approval withdrawn, journalled once as
// lane.sent_back with cause conflict at the rebase, and nothing returned.
func TestALandingWhoseAcceptSentTheStoryBackLeavesItInProgress(t *testing.T) {
	t.Parallel()
	lab := newLandLab(t)
	lab.pass.landing.accept = func(_ context.Context, _, story, _, _ string) error {
		it, err := lab.repo.Get(story)
		if err != nil {
			return err
		}
		if _, err := lab.repo.Transition(it, workitem.InProgress, sendBackBy, "the rebase of story/"+story+" onto main stopped on conflicts in flai/x.go", time.Now()); err != nil {
			return err
		}
		return &laneRefusal{err: errors.New("flai accept: exit status 4: " + story + " was sent back to in-progress")}
	}
	j := lab.inLaneWithJob("alex", nil)

	status, last := lab.laneStatus(lab.story)
	if status != workitem.InProgress || last.By != sendBackBy {
		t.Fatalf("%s is %s, moved by %s; want it left in in-progress as accept sent it back:\n%s", lab.story, status, last.By, lab.logs.String())
	}
	if lab.approved(lab.story) {
		t.Error("the approval of a story accept sent back was not withdrawn")
	}
	if n := len(lab.laneEntries(laneReturnedMethod)); n != 0 {
		t.Errorf("a story accept sent back was journalled returned %d times", n)
	}
	got := lab.laneEntries(laneSentBackMethod)
	want := lab.story + " job " + j.ID + " cause=" + metrics.CauseConflict + " step=" + closeout.StepRebase + ": sent back from validating to in-progress, approval by alex withdrawn"
	if len(got) != 1 || got[0].By != queueAuthor || !strings.HasPrefix(got[0].Detail, want) {
		t.Fatalf("lane.sent_back = %+v, want one starting %q", got, want)
	}
	lab.lookOnce()
	if status, _ := lab.laneStatus(lab.story); status != workitem.InProgress {
		t.Errorf("%s is %s after a later look, want it left in in-progress", lab.story, status)
	}
}

// ADR-0401 §5, S-1029 criterion 5: flai accept --lane whose rebase stops on
// conflicts the merger or the story's agent takes returns the story from the
// lane to review itself, its approval kept, and exits refusing
// (returnLaneStop). The landing reads the story again: it neither returns it
// again nor withdraws its approval, journals lane.returned once with the
// approval kept and cause conflict at the rebase, and sends nothing back;
// the lane's room frees at once, and the story, held by the merge queue
// until its stop is settled, is not landed meanwhile.
func TestALandingWhoseAcceptReturnedTheStoryToReviewKeepsItsApproval(t *testing.T) {
	t.Parallel()
	lab := newLandLab(t)
	next := lab.laneStory("Next")
	said := "flai accept: exit status 4: " + lab.story + " was returned to review with its approval kept: the rebase of story/" + lab.story + " onto main at its landing from validating stopped on conflicts in flai/x.go, which the merger has"
	lab.pass.landing.accept = func(_ context.Context, _, story, _, _ string) error {
		it, err := lab.repo.Get(story)
		if err != nil {
			return err
		}
		if _, err := lab.repo.Transition(it, workitem.Review, workflow.MoverFlai, "the rebase of story/"+story+" onto main at its landing from validating stopped on conflicts in flai/x.go, which the merger has", time.Now()); err != nil {
			return err
		}
		return &laneRefusal{err: errors.New(said)}
	}
	j := lab.inLaneWithJob("alex", nil)
	lab.laneApprove(next, "alex", time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC))

	status, last := lab.laneStatus(lab.story)
	if status != workitem.Review || last.By != workflow.MoverFlai {
		t.Fatalf("%s is %s, moved by %s; want it left in review as accept returned it:\n%s", lab.story, status, last.By, lab.logs.String())
	}
	if !lab.approved(lab.story) {
		t.Error("the approval of a story accept returned to review was withdrawn")
	}
	if n := len(lab.laneEntries(laneSentBackMethod)); n != 0 || lab.sentBackFromLane() != 0 {
		t.Errorf("a story accept returned to review was sent back: %d lane.sent_back", n)
	}
	got := lab.laneEntries(laneReturnedMethod)
	want := lab.story + " job " + j.ID + " returned from validating to review, approval by alex kept: cause=" + metrics.CauseConflict + " step=" + closeout.StepRebase + ": " + said
	if len(got) != 1 || got[0].By != queueAuthor || got[0].Outcome != "done" || got[0].Detail != want {
		t.Fatalf("lane.returned = %+v, want one: %q", got, want)
	}
	lab.ineligible[lab.story] = true
	lab.laneLook()
	if status, _ := lab.laneStatus(next); status != "validating" {
		t.Errorf("%s is %s, want it pulled once the return freed the lane", next, status)
	}
	if status, _ := lab.laneStatus(lab.story); status != workitem.Review {
		t.Errorf("%s is %s; want it left in review while the merge queue holds it", lab.story, status)
	}
}

// ADR-0394 choice 7, ADR-0234: a landing flai accept refuses while the
// landing's preflight finds the main checkout not clean leaves the story in
// the lane, its approval kept, and holds the lane with one thread to the
// operator; while held nothing lands; the look that finds main clean
// resolves the thread and lands the story again, on the same job, without a
// new state job.
func TestALandingHeldByMainStaysInTheLaneAndLandsOnTheCleanLookWithoutANewJob(t *testing.T) {
	t.Parallel()
	lab := newLandLab(t)
	lab.set(func() { lab.refusal = errors.New("flai accept: exit status 4: lint fails on the main checkout") })
	j := lab.inLaneWithJob("alex", func() { lab.dirty.Store(true) })
	ran := len(lab.fake.ran())

	if status, _ := lab.laneStatus(lab.story); status != "validating" {
		t.Fatalf("%s is %s, want it held in the lane", lab.story, status)
	}
	if !lab.approved(lab.story) {
		t.Fatal("the approval of a story the main checkout holds was withdrawn")
	}
	if lab.laneState().Preflight == nil {
		t.Fatal("the preflight's hold is not recorded")
	}
	lab.lookOnce()
	lab.lookOnce()
	if n := len(lab.landed()); n != 1 {
		t.Errorf("%d landings while the preflight holds the lane, want the first alone", n)
	}
	held := lab.laneHoldThreads()
	if len(held) != 1 || !held[0].Open() || held[0].Title != laneHoldTitle {
		t.Fatalf("threads on the manifest = %+v, want the lane's one hold thread", held)
	}
	if n := len(lab.laneEntries(laneHoldMethod)); n != 1 {
		t.Errorf("the hold journalled %d times, want once", n)
	}

	lab.set(func() { lab.refusal = nil })
	lab.dirty.Store(false)
	lab.lookOnce()
	if status, _ := lab.laneStatus(lab.story); status != workitem.Done {
		t.Fatalf("%s is %s, want it landed on the look that finds main clean:\n%s", lab.story, status, lab.logs.String())
	}
	got := lab.landed()
	if len(got) != 2 || got[0] != got[1] || !strings.HasSuffix(got[1], " "+j.ID) {
		t.Errorf("the landings = %q, want the same landing on job %s twice", got, j.ID)
	}
	if again, _ := lab.stateJob(); again.ID != j.ID || len(lab.fake.ran()) != ran {
		t.Errorf("the story was verified again: job %s, %d runs; want job %s and %d runs", again.ID, len(lab.fake.ran()), j.ID, ran)
	}
	if all := lab.laneHoldThreads(); len(all) != 1 || all[0].Open() {
		t.Errorf("threads on the manifest = %+v, want the hold's resolved", all)
	}
	if n := len(lab.laneEntries(laneLandedMethod)); n != 1 {
		t.Errorf("lane.landed journalled %d times, want once", n)
	}
	if n := len(lab.laneEntries(laneReturnedMethod)) + len(lab.laneEntries(laneSentBackMethod)); n != 0 {
		t.Errorf("a held landing journalled %d returns or send-backs", n)
	}
}

// ADR-0394 choice 7, ADR-0178: a story whose change would overwrite files the
// main checkout has not committed is not landed, nor returned, and its wait
// is logged once; once they are clean a later look lands it without a new
// state job.
func TestALandingHeldByUncommittedFilesLandsOnceTheyAreClean(t *testing.T) {
	t.Parallel()
	lab := newLandLab(t)
	lab.set(func() { lab.overwritten = []string{"flai/x.go"} })
	j := lab.inLaneWithJob("alex", nil)
	lab.lookOnce()
	lab.lookOnce()
	if status, _ := lab.laneStatus(lab.story); status != "validating" || len(lab.landed()) != 0 {
		t.Fatalf("%s is %s after %d landings, want it waiting in the lane, flai accept not run", lab.story, status, len(lab.landed()))
	}
	if n := strings.Count(lab.logs.String(), "reason="+landDirtyMain); n != 1 {
		t.Errorf("the wait was logged %d times, want once:\n%s", n, lab.logs.String())
	}
	lab.set(func() { lab.overwritten = nil })
	lab.lookOnce()
	if got := lab.landed(); len(got) != 1 || !strings.HasSuffix(got[0], " "+j.ID) {
		t.Fatalf("the landings = %q, want one on job %s", got, j.ID)
	}
	if again, _ := lab.stateJob(); again.ID != j.ID {
		t.Errorf("a new state job %s ran, want %s's landing alone", again.ID, j.ID)
	}
}

// ADR-0394 choice 6: a landing main's move by paths that overlap the story
// refuses restarts the job that passed: its record ends main moved, its
// approval kept, nothing sent back, returned, or landed, no thread, and
// lane.restarted journalled once; the next look runs a new job for the same
// entry. Main's move restarts the entry once per head of main: the new job's
// landing, refused at the same head, restarts nothing and is logged once,
// and a later look neither restarts nor runs a job again; a move to a new
// head restarts it once more, and once main no longer refuses it, it lands.
func TestALandingMainsMoveRestartsItsJobOncePerHeadOfMain(t *testing.T) {
	t.Parallel()
	lab := newLandLab(t)
	lab.set(func() { lab.moved, lab.movedTo = "main moved since the job verified the story by flai/x.go", "main-1" })
	first := lab.inLaneWithJob("alex", nil)
	restarted := func(want int) []hostapi.Entry {
		t.Helper()
		got := lab.laneEntries(laneRestartedMethod)
		if len(got) != want {
			t.Fatalf("lane.restarted = %+v, want %d:\n%s", got, want, lab.logs.String())
		}
		return got
	}
	got := restarted(1)
	wantDetail := lab.story + " job " + first.ID + " step=landing: restarted in validating, approval kept: main moved from main-0 to main-1 by paths that overlap " + lab.story + "'s change: flai/x.go"
	if got[0].By != queueAuthor || got[0].Outcome != "done" || got[0].Action != closeOutAction || got[0].Detail != wantDetail {
		t.Errorf("lane.restarted = %+v, want by %s: %q", got[0], queueAuthor, wantDetail)
	}
	if first.Verdict != closeout.VerdictPassed || first.Outcome != closeout.OutcomeMainMoved || !strings.Contains(first.Reason, "main moved from main-0 to main-1") {
		t.Errorf("the restarted job = %+v, want it passed and ended %q", first, closeout.OutcomeMainMoved)
	}
	stays := func() {
		t.Helper()
		if status, _ := lab.laneStatus(lab.story); status != "validating" || len(lab.landed()) != 0 {
			t.Fatalf("%s is %s after %d landings, want it left in the lane", lab.story, status, len(lab.landed()))
		}
		if !lab.approved(lab.story) {
			t.Error("the approval was withdrawn")
		}
		if n := lab.sentBackFromLane() + len(lab.laneEntries(laneSentBackMethod)) + len(lab.laneEntries(laneReturnedMethod)); n != 0 {
			t.Errorf("main's move sent back or returned the story %d times", n)
		}
		if th := lab.threadsOn(); len(th) != 0 {
			t.Errorf("main's move opened threads: %+v", th)
		}
	}
	stays()

	lab.lookOnce()
	again, _ := lab.stateJob()
	if again.Running() || !again.Entry.Equal(first.Entry) || again.Outcome != closeout.OutcomeStayedInState {
		t.Fatalf("the job after the restart: %+v, want one for the same entry that passed", again)
	}
	restarted(1)
	if n := len(lab.stateJournal()); n != 4 {
		t.Errorf("the state jobs' journal has %d entries, want two jobs' starts and ends", n)
	}
	lab.lookOnce()
	restarted(1)
	if n := len(lab.stateJournal()); n != 4 {
		t.Errorf("a later look at the same head of main ran a job again: %d entries", n)
	}
	if n := strings.Count(lab.logs.String(), "reason="+landMainMoved); n != 1 {
		t.Errorf("main's move to a head restarted at already was logged %d times, want once:\n%s", n, lab.logs.String())
	}
	stays()

	lab.set(func() { lab.movedTo = "main-2" })
	lab.lookOnce()
	restarted(2)
	lab.lookOnce()
	restarted(2)
	stays()

	lab.set(func() { lab.moved = "" })
	lab.lookOnce()
	if status, _ := lab.laneStatus(lab.story); status != workitem.Done || len(lab.landed()) != 1 {
		t.Fatalf("%s is %s after %d landings, want it landed once main no longer refuses it", lab.story, status, len(lab.landed()))
	}
	restarted(2)
}

// sentBackFromLane counts the lab's story's moves to in-progress by flai.
func (lab *landLab) sentBackFromLane() int {
	lab.t.Helper()
	it, err := lab.repo.Get(lab.story)
	if err != nil {
		lab.t.Fatal(err)
	}
	n := 0
	for _, tr := range it.Transitions {
		if tr.To == workitem.InProgress && tr.By == sendBackBy {
			n++
		}
	}
	return n
}

// laneSentBackDetail is the start of the detail of lane.sent_back for the
// lab's story on job j, for cause at step, to in-progress.
func (lab *landLab) laneSentBackDetail(j closeout.Job, cause, step string) string {
	return lab.story + " job " + j.ID + " cause=" + cause + " step=" + step + ": sent back from validating to in-progress on "
}

// checkSentBack checks that the lab's story was sent back out of the lane
// once, its approval withdrawn, journalled once as lane.sent_back with
// cause and step, and that the lane then pulls next.
func (lab *landLab) checkSentBack(next, cause, step string) {
	t := lab.t
	t.Helper()
	j, _ := lab.stateJob()
	if status, _ := lab.laneStatus(lab.story); status != workitem.InProgress {
		t.Fatalf("%s is %s, want it sent back to in-progress:\n%s", lab.story, status, lab.logs.String())
	}
	if lab.approved(lab.story) {
		t.Error("the approval of a story sent back was not withdrawn")
	}
	got := lab.laneEntries(laneSentBackMethod)
	want := lab.laneSentBackDetail(j, cause, step)
	if len(got) != 1 || got[0].By != queueAuthor || got[0].Outcome != "done" || got[0].Action != closeOutAction ||
		!strings.HasPrefix(got[0].Detail, want) || !strings.Contains(got[0].Detail, ", approval by alex withdrawn; log ") {
		t.Fatalf("lane.sent_back = %+v, want one starting %q", got, want)
	}
	if n := len(lab.landed()); n != 0 {
		t.Errorf("a story sent back was landed %d times", n)
	}
	lab.laneLook()
	if status, _ := lab.laneStatus(next); status != "validating" {
		t.Errorf("%s is %s, want it pulled once the send-back freed the lane", next, status)
	}
}

// ADR-0394 choice 7 and 11: a suite that fails in the lane sends the story
// back with cause suite, naming the suite as its step.
func TestALaneSuiteThatFailsSendsBackWithCauseSuite(t *testing.T) {
	t.Parallel()
	lab := newLandLab(t)
	next := lab.laneStory("Next")
	pass := passing(lab.verifyLab)
	lab.fake.answer = func(argv []string, out io.Writer) int {
		if strings.Join(argv, " ") == suiteArgv(lab.story, "integration") {
			_, _ = io.WriteString(out, "failed tier go-test\n")
			return 1
		}
		return pass(argv, out)
	}
	lab.laneApprove(lab.story, "alex", time.Now())
	lab.laneApprove(next, "alex", time.Now().Add(time.Minute))
	lab.laneLook()
	lab.pass.lookStates(context.Background())
	lab.wg.Wait()
	lab.checkSentBack(next, metrics.CauseSuite, "suite:integration")
}

// ADR-0394 choice 7 and 11: a kluster deploy that fails in the lane is sent
// back by the kluster pass, once, with cause kluster, and the state job
// sends nothing back itself.
func TestALaneKlusterDeployThatFailsSendsBackWithCauseKluster(t *testing.T) {
	t.Parallel()
	lab := newLandLab(t)
	next := lab.laneStory("Next")
	kp, fk := lab.klusterOn(lab.git, klusterBlock, true, nil)
	fk.fail = func(string, string) error {
		return &kluster.StepError{Step: kluster.StepDeploy, ExitCode: 3, Err: errors.New("exit status 3")}
	}
	lab.laneApprove(lab.story, "alex", time.Now())
	lab.laneApprove(next, "alex", time.Now().Add(time.Minute))
	lab.laneLook()
	lab.pass.lookStates(context.Background())
	waitFor(t, "the state job waits on its kluster deploy", func() bool {
		j, ok, err := closeout.ReadStateJob(lab.repo.CacheDir(), lab.story)
		return err == nil && ok && j.WaitsOn != nil
	})
	klusterRound(kp)
	lab.wg.Wait()
	if n := lab.sentBackFromLane(); n != 1 {
		t.Errorf("the story was sent back %d times, want once", n)
	}
	if j, _ := lab.stateJob(); j.Outcome != closeout.OutcomeNotSentBack {
		t.Errorf("the state job = %+v, want it to leave the send-back to the kluster pass", j)
	}
	lab.checkSentBack(next, metrics.CauseKluster, "kluster:"+workflow.KlusterDeploy)
}

// e2eSuitesBoard is flai's end-to-end fixture board, whose integration
// state runs suites and the cluster's steps but is no lane: it has no limit.
var e2eSuitesBoard = filepath.Join("..", "..", "cmd", "testdata", "e2e-suites-board.md")

// ADR-0394 choice 10: in a state that runs suites but is not the lane, as
// integration on e2e-suites-board.md, a state job that passes leaves the
// story where it is, approved or not: nothing lands, nothing is withdrawn,
// and nothing of the lane is journalled.
func TestAPassInAStateThatIsNoLaneLeavesTheStoryInPlace(t *testing.T) {
	t.Parallel()
	lab := newLandLab(t)
	data, err := os.ReadFile(e2eSuitesBoard)
	if err != nil {
		t.Fatal(err)
	}
	w, problem := workflow.Parse("design/workflows/board.md", string(data))
	if problem != nil {
		t.Fatalf("the board: %v", problem)
	}
	lab.repo.Workflow, lab.pass.o.Workflow = &w, &w
	if _, ok := w.Lane(workflow.TypeStory); ok {
		t.Fatal("e2e-suites-board.md has a lane")
	}
	lab.laneApprove(lab.story, "alex", time.Now())
	lab.laneMove(lab.story, integration)
	lab.lookOnce()
	lab.lookOnce()
	j, ok := lab.stateJob()
	if !ok || j.State != integration || j.Verdict != closeout.VerdictPassed || j.Outcome != closeout.OutcomeStayedInState {
		t.Fatalf("the state job = %+v %v, want it passed in integration", j, ok)
	}
	if status, _ := lab.laneStatus(lab.story); status != integration {
		t.Errorf("%s is %s, want it left in integration", lab.story, status)
	}
	if n := len(lab.landed()); n != 0 {
		t.Errorf("%d landings outside a lane", n)
	}
	if !lab.approved(lab.story) {
		t.Error("the approval was withdrawn outside a lane")
	}
	if got := lab.laneJournal(); len(got) != 0 {
		t.Errorf("the lane's journal = %+v, want nothing", got)
	}
}

// flaiLaneLander runs this flai's flai accept <story> --by=<by>
// --lane=<job> in the main checkout, with FLAI_AGENT naming flai serve and no
// session, as the merge queue's landing runs it; an exit that is not zero is
// a refusal, carrying its last lines on standard error, and one that could
// not run is not.
func TestFlaiLaneLanderRunsFlaiAcceptLane(t *testing.T) {
	t.Parallel()
	exitErr := exec.Command("sh", "-c", "exit 4").Run()
	for _, c := range []struct {
		name    string
		err     error
		refusal bool
	}{
		{name: "lands"},
		{name: "refused", err: exitErr, refusal: true},
		{name: "not run", err: errors.New("no such file")},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			var dir, name string
			var args, env []string
			run := func(_ context.Context, d string, e []string, n string, a ...string) ([]byte, error) {
				dir, env, name, args = d, e, n, a
				return []byte("a thread on S-0001 is open\n"), c.err
			}
			err := flaiLaneLander(run, func() (string, error) { return "/bin/flai", nil })(context.Background(), "/main", "S-0001", "orchestrator", "S-0001-20261218T090000Z")
			if dir != "/main" || name != "/bin/flai" || strings.Join(args, " ") != "accept S-0001 --by=orchestrator --lane=S-0001-20261218T090000Z" {
				t.Errorf("ran %s %q in %s", name, args, dir)
			}
			if !slices.Contains(env, "FLAI_AGENT="+queueAgent) || !slices.Contains(env, "FLAI_SESSION=") {
				t.Errorf("the environment lacks FLAI_AGENT=%s and an empty session: %q", queueAgent, env)
			}
			var refusal *laneRefusal
			switch {
			case c.err == nil && err != nil:
				t.Errorf("a landing that ran answered %v", err)
			case c.err != nil && (err == nil || errors.As(err, &refusal) != c.refusal || !strings.Contains(err.Error(), "a thread on S-0001 is open")):
				t.Errorf("answered %v, want a refusal %v with the last lines", err, c.refusal)
			}
		})
	}
}

// S-1105: a story the main checkout held is not landed while a request of it
// is being answered; while its landing runs, a close-out asked for is refused
// with its reason, and no second landing starts; the landing is counted in
// the drain until it ends.
func TestALandingAndARequestedJobNeverRunSideBySide(t *testing.T) {
	t.Parallel()
	lab := newLandLab(t)
	lab.set(func() { lab.overwritten = []string{"flai/x.go"} })
	j := lab.inLaneWithJob("alex", nil)
	lab.set(func() { lab.overwritten = nil })
	ctx := context.Background()

	if !lab.pass.claim(lab.story, claimRequest) {
		t.Fatal("the story was not claimed")
	}
	lab.pass.lookLanding(ctx)
	lab.wg.Wait()
	if got := lab.landed(); len(got) != 0 {
		t.Fatalf("landed %q while a request of the story was being answered", got)
	}
	lab.pass.unclaim(lab.story)

	landing, release := make(chan struct{}), make(chan struct{})
	lab.pass.landing.accept = func(ctx context.Context, dir, story, by, job string) error {
		close(landing)
		<-release
		return lab.accept(ctx, dir, story, by, job)
	}
	lab.pass.lookLanding(ctx)
	lab.await(landing, "the landing runs")
	lab.pass.lookLanding(ctx)
	lab.waiting(closeout.RequestSuffix, "close out")
	lab.pass.takeRequests(ctx)
	if a := lab.answered(); !a.Refused() || !strings.Contains(a.Reason, "job "+j.ID+" for "+lab.story+"'s entry into validating runs") {
		t.Errorf("a close-out asked for while the landing runs: %+v", a)
	}
	if n := lab.jobs(); n != 1 {
		t.Errorf("%d jobs counted, want the landing alone", n)
	}
	close(release)
	lab.wg.Wait()
	if got := lab.landed(); len(got) != 1 {
		t.Errorf("the landings: %q, want one", got)
	}
	if n := lab.jobs(); n != 0 || lab.pass.busy(lab.story) {
		t.Errorf("once landed, %d jobs counted, busy %v", n, lab.pass.busy(lab.story))
	}
}
