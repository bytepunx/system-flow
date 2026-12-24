package serve

import (
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/closeout"
	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/hostapi"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/mergequeue"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/verify"
	"github.com/bytepunx/system-flow/flai/internal/workflow"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// laneBoardPath is the workflow package's fixture board: the baseline with
// ADR-0394's validating lane, validating, after review.
var laneBoardPath = filepath.Join("..", "workflow", "testdata", "validating-board.md")

// laneMain is the head of the main branch laneGit answers.
const laneMain = "0123456789abcdef"

// laneGit is resolveGit that also answers the head of the main branch, which
// the preflight records its hold at.
type laneGit struct{ *resolveGit }

func (g laneGit) Run(dir, name string, args ...string) (string, error) {
	if name == "git" && strings.Join(args, " ") == "rev-parse --verify --quiet refs/heads/main^{commit}" {
		return laneMain, nil
	}
	return g.resolveGit.Run(dir, name, args...)
}

func (g laneGit) RunInput(dir, name, _ string, args ...string) (string, error) {
	return g.Run(dir, name, args...)
}

// laneLab is a verify lab whose project runs laneBoardPath, its story in
// review with its task done and a story of its epic in backlog, with a
// merge queue that finds each story in review eligible but those in
// ineligible, and a preflight that finds laneFindings while dirty is set.
type laneLab struct {
	*verifyLab
	fake       *fakeCloseOut
	ineligible map[string]bool
	dirty      atomic.Bool
	preflights atomic.Int32
	queues     atomic.Int32
	logs       *syncBuffer
}

// laneFindings are what the lab's preflight finds on the main checkout while
// it is dirty.
var laneFindings = []verify.FileFinding{
	{Tier: mergequeue.PreflightCheckTier, Checkout: verify.CheckoutMain, Path: "wip/kanban/stories/S-0009-x.md", Rule: "item.front-matter", Message: "status is not one of the statuses"},
}

// newLaneLab is the lab, on the baseline with flow false.
func newLaneLab(t *testing.T, flow bool) *laneLab {
	t.Helper()
	lab := &laneLab{verifyLab: newVerifyLab(t, false), ineligible: map[string]bool{}}
	lab.toReview()
	lab.laneCloseTasks(lab.story)
	first, err := lab.repo.Get(lab.story)
	if err != nil {
		t.Fatal(err)
	}
	// a story of the epic left in backlog, so that the epic follows none of
	// its stories into the lane, which the fixture's rules for an epic's
	// move into it refuse while a story of the epic is open
	if _, err := lab.repo.Create(workitem.NewOptions{Type: workitem.Story, Title: "Kept open", Parent: first.Parent, Owner: "alex", Now: time.Now()}); err != nil {
		t.Fatal(err)
	}
	if flow {
		data, err := os.ReadFile(laneBoardPath)
		if err != nil {
			t.Fatal(err)
		}
		w, problem := workflow.Parse("design/workflows/board.md", string(data))
		if problem != nil {
			t.Fatalf("the board: %v", problem)
		}
		lab.repo.Workflow, lab.pass.o.Workflow = &w, &w
	}
	lab.fake, lab.logs = &fakeCloseOut{}, &syncBuffer{}
	lab.pass.o.Logger = slog.New(slog.NewTextHandler(lab.logs, nil))
	lab.pass.run, lab.pass.o.Git, lab.pass.stateEvery = lab.fake.run, laneGit{&resolveGit{}}, 0
	lab.pass.exe = func() (string, error) { return hostFlai, nil }
	lab.pass.lane.queue = lab.queue
	lab.pass.lane.preflight = func(context.Context, *workitem.Repo) (mergequeue.PreflightReport, error) {
		lab.preflights.Add(1)
		if lab.dirty.Load() {
			return mergequeue.PreflightReport{Findings: laneFindings}, nil
		}
		return mergequeue.PreflightReport{}, nil
	}
	return lab
}

// queue is the merge queue as the lab has it: each story in review, eligible
// unless ineligible names it, with the state's approvals.
func (lab *laneLab) queue(_ execx.Runner, repo *workitem.Repo, _ time.Time) (mergequeue.Queue, error) {
	lab.queues.Add(1)
	st, err := mergequeue.ReadState(repo.CacheDir())
	if err != nil {
		return mergequeue.Queue{}, err
	}
	items, err := repo.List(false)
	if err != nil {
		return mergequeue.Queue{}, err
	}
	q := mergequeue.Queue{Enqueued: st.Enqueued}
	for _, it := range items {
		if it.Type != workitem.Story || it.Status != workitem.Review {
			continue
		}
		e := mergequeue.Entry{Story: it.ID, Title: it.Title, EnteredReview: it.EnteredAt().UTC()}
		if lab.ineligible[it.ID] {
			e.Reasons = []mergequeue.Reason{{Kind: mergequeue.KindThreadOpen, Text: "a thread on " + it.ID + " is open"}}
			q.Ineligible = append(q.Ineligible, e)
			continue
		}
		q.Eligible = append(q.Eligible, e)
	}
	return q, nil
}

// laneStory is a new story of the lab's epic in review, its criterion
// ticked and its task done, as its agent leaves it.
func (lab *laneLab) laneStory(title string) string {
	lab.t.Helper()
	first, err := lab.repo.Get(lab.story)
	if err != nil {
		lab.t.Fatal(err)
	}
	st, err := lab.repo.Create(workitem.NewOptions{Type: workitem.Story, Title: title, Parent: first.Parent, Owner: "alex", Now: time.Now()})
	if err != nil {
		lab.t.Fatal(err)
	}
	// toReview moves the lab's story; it moves this one for the while
	lab.story = st.ID
	lab.toReview()
	lab.story = first.ID
	lab.laneCloseTasks(st.ID)
	return st.ID
}

// laneCloseTasks moves each task of story to done, so that the move into the
// lane passes children-closed.
func (lab *laneLab) laneCloseTasks(story string) {
	lab.t.Helper()
	items, err := lab.repo.List(false)
	if err != nil {
		lab.t.Fatal(err)
	}
	for _, it := range items {
		if it.Type != workitem.Task || it.Parent != story {
			continue
		}
		for _, to := range []string{workitem.Ready, workitem.InProgress, workitem.Done} {
			task, err := lab.repo.Get(it.ID)
			if err != nil {
				lab.t.Fatal(err)
			}
			if _, err := lab.repo.Transition(task, to, "agent-"+story, "the test moves it", time.Now()); err != nil {
				lab.t.Fatal(err)
			}
		}
	}
}

// laneApprove approves story as by at at, with what an orchestrator's
// approval carries when by is the orchestrator.
func (lab *laneLab) laneApprove(story, by string, at time.Time) {
	lab.t.Helper()
	e := mergequeue.Enqueued{Story: story, By: by, At: at}
	if by == "orchestrator" {
		e.Verified, e.Evidence = "c0ffee"+story, "Verdict: pass\n- 1: flai/x.go"
	}
	if _, err := mergequeue.Update(lab.repo.CacheDir(), func(s *mergequeue.State) error {
		s.EnqueueEntry(e)
		return nil
	}); err != nil {
		lab.t.Fatal(err)
	}
}

// laneState is the merge queue's state.
func (lab *laneLab) laneState() mergequeue.State {
	lab.t.Helper()
	st, err := mergequeue.ReadState(lab.repo.CacheDir())
	if err != nil {
		lab.t.Fatal(err)
	}
	return st
}

// laneStatus is story's state and its last transition.
func (lab *laneLab) laneStatus(story string) (string, workitem.Transition) {
	lab.t.Helper()
	it, err := lab.repo.Get(story)
	if err != nil {
		lab.t.Fatal(err)
	}
	return it.Status, it.Transitions[len(it.Transitions)-1]
}

// laneMove moves story to to, as alex, with a reason.
func (lab *laneLab) laneMove(story, to string) {
	lab.t.Helper()
	it, err := lab.repo.Get(story)
	if err != nil {
		lab.t.Fatal(err)
	}
	if _, err := lab.repo.Transition(it, to, "alex", "the test moves it", time.Now()); err != nil {
		lab.t.Fatal(err)
	}
}

// laneLook runs the lane's look alone.
func (lab *laneLab) laneLook() { lab.pass.lookLane(context.Background()) }

// laneJournal are the lane's entries journalled so far.
func (lab *laneLab) laneJournal() []hostapi.Entry {
	lab.mu.Lock()
	defer lab.mu.Unlock()
	var out []hostapi.Entry
	for _, e := range lab.entries {
		if strings.HasPrefix(e.Method, "lane.") {
			out = append(out, e)
		}
	}
	return out
}

// laneHoldThreads are the threads on the manifest.
func (lab *laneLab) laneHoldThreads() []*threads.Thread {
	lab.t.Helper()
	all, err := threads.For(lab.repo, manifest.File)
	if err != nil {
		lab.t.Fatal(err)
	}
	return all
}

// ADR-0394 § Decision 2 step 1, choices 3 and 9: with room for one, the
// verify pass's look moves the first approved, eligible story from review
// into the lane, as flai, saying who approved it, and no other: neither the
// story approved after it nor one not approved. The approval stays in the
// queue's state, with who approved it, the commit verified, and the
// evidence, for the landing to read; the entry is journalled as
// lane.entered, with the story, the approver, and the lane's room, and as no
// close-out or state job. The next look starts the state job of the entry.
func TestTheLanePullsTheFirstApprovedEligibleStoryAndRecordsWhoApprovedIt(t *testing.T) {
	t.Parallel()
	lab := newLaneLab(t, true)
	lab.fake.answer = passing(lab.verifyLab)
	later := lab.laneStory("Approved later")
	unapproved := lab.laneStory("Not approved")
	approvedAt := time.Date(2026, 12, 18, 9, 0, 0, 0, time.UTC)
	lab.laneApprove(later, "alex", approvedAt.Add(time.Hour))
	lab.laneApprove(lab.story, "orchestrator", approvedAt)

	lab.lookOnce()
	status, last := lab.laneStatus(lab.story)
	it, err := lab.repo.Get(lab.story)
	if err != nil {
		t.Fatal(err)
	}
	if status != "validating" || last.By != workflow.MoverFlai || !strings.Contains(it.Body, "moved to validating: approved by orchestrator at 2026-12-18T09:00:00Z; flai serve pulled it") {
		t.Fatalf("%s is %s, last moved %+v; want it in validating, moved by flai, its note saying who approved it:\n%s", lab.story, status, last, it.Body)
	}
	for _, s := range []string{later, unapproved} {
		if status, _ := lab.laneStatus(s); status != workitem.Review {
			t.Errorf("%s is %s, want it left in review: the lane has room for one", s, status)
		}
	}
	st := lab.laneState()
	en, ok := st.EnqueuedAs(lab.story)
	if !ok || en.By != "orchestrator" || !en.At.Equal(approvedAt) || en.Verified != "c0ffee"+lab.story || en.Evidence == "" {
		t.Errorf("the approval of %s in the queue's state = %+v, %v; want it kept, with the orchestrator, its commit, and its evidence", lab.story, en, ok)
	}
	got := lab.laneJournal()
	want := lab.story + " entered validating from review, approved by orchestrator at 2026-12-18T09:00:00Z; the lane holds 1 of its limit of 1, room for 0 more"
	if len(got) != 1 || got[0].Method != laneEnteredMethod || got[0].Action != closeOutAction || got[0].By != "orchestrator" || got[0].Outcome != "done" || got[0].Detail != want {
		t.Fatalf("the lane's journal = %+v, want one entry %q by the orchestrator", got, want)
	}
	if n, m := len(lab.journal()), len(lab.stateJournal()); n != 0 || m != 0 {
		t.Errorf("the entry journalled %d close-outs and %d state job entries, want none", n, m)
	}
	if _, ok := lab.stateJob(); ok {
		t.Errorf("a state job started on the look that pulled %s, want it at the next", lab.story)
	}

	lab.lookOnce()
	if j, ok := lab.stateJob(); !ok || j.State != "validating" || j.Kind != closeout.KindState {
		t.Fatalf("the look after the entry started no state job of it: %+v %v", j, ok)
	}
	if status, _ := lab.laneStatus(later); status != workitem.Review {
		t.Errorf("%s is %s, want it in review: the lane is full", later, status)
	}
}

// ADR-0394 choice 2: a full lane moves nothing, and runs no preflight; once
// board.md gives it a limit of 2 it pulls the next approved story. Its limit
// is 1 while board.md gives it none, though the board's default for a
// waiting state is 3.
func TestAFullLaneMovesNothing(t *testing.T) {
	t.Parallel()
	lab := newLaneLab(t, true)
	next := lab.laneStory("Next")
	lab.laneMove(lab.story, "validating")
	lab.laneApprove(next, "alex", time.Now())

	if limit, err := laneLimit(lab.repo, workflow.Lane{State: "validating"}); err != nil || limit != 1 {
		t.Fatalf("the lane's limit with none in board.md = %d, %v; want 1", limit, err)
	}
	lab.laneLook()
	if status, _ := lab.laneStatus(next); status != workitem.Review {
		t.Fatalf("%s is %s, want it in review: the lane is full", next, status)
	}
	if n, m := lab.preflights.Load(), lab.queues.Load(); n != 0 || m != 0 {
		t.Errorf("a full lane ran %d preflights and read the queue %d times, want none", n, m)
	}
	if got := lab.laneJournal(); len(got) != 0 {
		t.Errorf("a full lane journalled %+v", got)
	}

	if err := lab.repo.UpdateBoard("2026-12-18", func(b *workitem.Board, _ []*workitem.Item) error { return b.SetLimit("validating", 2) }); err != nil {
		t.Fatal(err)
	}
	lab.laneLook()
	if status, last := lab.laneStatus(next); status != "validating" || last.By != workflow.MoverFlai {
		t.Fatalf("%s is %s, moved by %s; want it pulled by flai once the limit is 2:\n%s", next, status, last.By, lab.logs.String())
	}
	if got := lab.laneJournal(); len(got) != 1 || !strings.HasSuffix(got[0].Detail, "the lane holds 2 of its limit of 2, room for 0 more") {
		t.Errorf("the lane's journal = %+v, want the entry with the lane holding 2 of 2", got)
	}
}

// ADR-0394 choice 9: an approved story that is not eligible is passed over
// for the next, and keeps its place: once it is eligible and the lane has
// room, it is pulled before a story approved after it.
func TestAnIneligibleApprovedStoryIsPassedOverAndKeepsItsPlace(t *testing.T) {
	t.Parallel()
	lab := newLaneLab(t, true)
	second := lab.laneStory("Approved second")
	at := time.Date(2026, 12, 18, 9, 0, 0, 0, time.UTC)
	lab.laneApprove(lab.story, "alex", at)
	lab.laneApprove(second, "alex", at.Add(time.Minute))
	lab.ineligible[lab.story] = true

	lab.laneLook()
	if status, _ := lab.laneStatus(second); status != "validating" {
		t.Fatalf("%s is %s, want it pulled past the ineligible %s", second, status, lab.story)
	}
	if status, _ := lab.laneStatus(lab.story); status != workitem.Review {
		t.Fatalf("%s is %s, want it left in review", lab.story, status)
	}
	if en := lab.laneState().Enqueued; len(en) != 2 || en[0].Story != lab.story {
		t.Fatalf("the approvals = %+v, want %s still first", en, lab.story)
	}

	lab.laneMove(second, workitem.Review)
	delete(lab.ineligible, lab.story)
	lab.laneLook()
	if status, _ := lab.laneStatus(lab.story); status != "validating" {
		t.Fatalf("%s is %s, want it pulled first in approval order once eligible", lab.story, status)
	}
	if status, _ := lab.laneStatus(second); status != workitem.Review {
		t.Errorf("%s is %s, want it in review behind %s", second, status, lab.story)
	}
}

// ADR-0394 choice 5: while flai queue hold holds the pull, the lane moves
// nothing and runs no preflight; once resumed it pulls.
func TestAHeldPullMovesNothing(t *testing.T) {
	t.Parallel()
	lab := newLaneLab(t, true)
	lab.laneApprove(lab.story, "alex", time.Now())
	if _, err := mergequeue.Update(lab.repo.CacheDir(), func(s *mergequeue.State) error {
		s.Hold("alex", time.Now())
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	lab.laneLook()
	if status, _ := lab.laneStatus(lab.story); status != workitem.Review {
		t.Fatalf("%s is %s, want it in review while the pull is held", lab.story, status)
	}
	if n := lab.preflights.Load(); n != 0 {
		t.Errorf("a held pull ran %d preflights", n)
	}
	if _, err := mergequeue.Update(lab.repo.CacheDir(), func(s *mergequeue.State) error {
		s.Held, s.HeldBy, s.HeldAt = false, "", time.Time{}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	lab.laneLook()
	if status, _ := lab.laneStatus(lab.story); status != "validating" {
		t.Errorf("%s is %s, want it pulled once the pull is resumed:\n%s", lab.story, status, lab.logs.String())
	}
}

// ADR-0394 choice 7, ADR-0234: a preflight that finds something on the main
// checkout holds the lane: it pulls nothing, and keeps one thread to the
// operator, as flai serve, recorded on the hold and journalled once; the look
// that finds main clean resolves the thread, journals the clearing, and
// pulls.
func TestAPreflightFindingHoldsTheLaneWithOneThreadUntilMainIsClean(t *testing.T) {
	t.Parallel()
	lab := newLaneLab(t, true)
	lab.laneApprove(lab.story, "alex", time.Now())
	lab.dirty.Store(true)

	lab.laneLook()
	lab.laneLook()
	if status, _ := lab.laneStatus(lab.story); status != workitem.Review {
		t.Fatalf("%s is %s, want it in review while the preflight holds the lane", lab.story, status)
	}
	all := lab.laneHoldThreads()
	if len(all) != 1 || !all[0].Open() || all[0].Opener() != queueAuthor || all[0].Title != laneHoldTitle {
		t.Fatalf("threads on the manifest = %+v, want one open, from flai serve, titled %q", all, laneHoldTitle)
	}
	body := all[0].Marshal()
	for _, says := range []string{"The validating lane's preflight found", "`wip/kanban/stories/S-0009-x.md`", "at main's head `0123456789ab`", "The lane pulls no approved story into it until these are fixed", "pulls approved stories again"} {
		if !strings.Contains(body, says) {
			t.Errorf("the thread does not say %q:\n%s", says, body)
		}
	}
	if hold := lab.laneState().Preflight; hold == nil || hold.Thread != all[0].ID || hold.Main != laneMain {
		t.Fatalf("the hold = %+v, want it at main's head with its thread %s", hold, all[0].ID)
	}
	got := lab.laneJournal()
	if len(got) != 1 || got[0].Method != laneHoldMethod || got[0].By != queueAuthor ||
		!strings.HasPrefix(got[0].Detail, "validating lane held by its preflight, so it pulls no story until the main checkout is clean: wip/kanban/stories/S-0009-x.md (item.front-matter)") {
		t.Fatalf("the lane's journal = %+v, want the hold once", got)
	}

	lab.dirty.Store(false)
	lab.laneLook()
	if status, _ := lab.laneStatus(lab.story); status != "validating" {
		t.Fatalf("%s is %s, want it pulled on the look that finds main clean:\n%s", lab.story, status, lab.logs.String())
	}
	if all := lab.laneHoldThreads(); len(all) != 1 || all[0].Open() || !strings.Contains(all[0].Marshal(), "the validating lane's preflight found nothing") {
		t.Fatalf("threads on the manifest = %+v, want the one resolved as main is clean", all)
	}
	if lab.laneState().Preflight != nil {
		t.Error("the hold is still recorded once main is clean")
	}
	got = lab.laneJournal()
	if len(got) != 3 || got[1].Method != laneHoldMethod || !strings.Contains(got[1].Detail, "validating lane preflight hold cleared") || got[2].Method != laneEnteredMethod {
		t.Fatalf("the lane's journal = %+v, want the hold, its clearing, and the entry", got)
	}
}

// S-1034 criteria 1, 6, and 7, ADR-0402: the lane's hold thread on files the
// operator fixes carries no button; one whose findings may be the installed
// flai's carries Publish and Upgrade flai, and names neither command for the
// operator to type.
func TestTheLanesHoldThreadCarriesPublishAndUpgradeWhenFlaiMayBeBehind(t *testing.T) {
	t.Parallel()
	lab := newLaneLab(t, true)
	lab.laneApprove(lab.story, "alex", time.Now())
	lab.dirty.Store(true)
	lab.laneLook()
	all := lab.laneHoldThreads()
	if len(all) != 1 {
		t.Fatalf("threads on the manifest = %+v, want the lane's hold thread", all)
	}
	if acts := all[0].Entries()[0].Actions; len(acts) != 0 {
		t.Errorf("the lane's thread on files the operator fixes carries %+v, want no button", acts)
	}

	behind := behindHold().FlaiBehind
	other := newLaneLab(t, true)
	other.laneApprove(other.story, "alex", time.Now())
	other.pass.lane.preflight = func(context.Context, *workitem.Repo) (mergequeue.PreflightReport, error) {
		return mergequeue.PreflightReport{Findings: laneFindings, Behind: behind}, nil
	}
	other.laneLook()
	all = other.laneHoldThreads()
	if len(all) != 1 || all[0].Title != laneHoldTitle {
		t.Fatalf("threads on the manifest = %+v, want the lane's hold thread:\n%s", all, other.logs.String())
	}
	opening := all[0].Entries()[0]
	if !strings.Contains(opening.Text, "These findings may be the installed flai's") || !strings.Contains(opening.Text, "The lane pulls no approved story into it until then") {
		t.Errorf("the lane's thread does not say its flai may be behind main, in the lane's words:\n%s", opening.Text)
	}
	holdNoCommand(t, opening.Text)
	holdBehindActions(t, opening.Actions)
}

// ADR-0394 choice 10: a project whose workflow has no lane pulls nothing,
// reads no queue, and runs no preflight.
func TestAProjectWithNoLanePullsNothing(t *testing.T) {
	t.Parallel()
	lab := newLaneLab(t, false)
	lab.laneApprove(lab.story, "alex", time.Now())
	lab.laneLook()
	if status, _ := lab.laneStatus(lab.story); status != workitem.Review {
		t.Fatalf("%s is %s, want it left in review", lab.story, status)
	}
	if n, m := lab.preflights.Load(), lab.queues.Load(); n != 0 || m != 0 || len(lab.laneJournal()) != 0 {
		t.Errorf("with no lane: %d preflights, %d queue reads, journal %+v; want none", n, m, lab.laneJournal())
	}
}

// ADR-0394 choice 2: the lane's limit is the one board.md gives it, and 1
// where it gives 0.
func TestTheLanesLimitIsBoardsOrOne(t *testing.T) {
	t.Parallel()
	lab := newLaneLab(t, true)
	lane, ok := lab.repo.Flow().Lane(workflow.TypeStory)
	if !ok {
		t.Fatal("the fixture board has no lane")
	}
	for _, c := range []struct{ set, want int }{{3, 3}, {0, 1}} {
		if err := lab.repo.UpdateBoard("2026-12-18", func(b *workitem.Board, _ []*workitem.Item) error { return b.SetLimit(lane.State, c.set) }); err != nil {
			t.Fatal(err)
		}
		if got, err := laneLimit(lab.repo, lane); err != nil || got != c.want {
			t.Errorf("board.md gives %d: limit %d, %v; want %d", c.set, got, err, c.want)
		}
	}
}
