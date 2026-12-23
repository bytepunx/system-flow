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
	"sync"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/closeout"
	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/mergequeue"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/upgrade"
	"github.com/bytepunx/system-flow/flai/internal/verify"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// authstarCI is the file both of authstar's stories change at the same
// places, as its E-0008 client stories each added a language to ci.yml: at
// the end of the LANGUAGES line and after the matrix's last language. A
// rebase of one story over the other stops on it. The three-way merge flai's
// record of the stop makes (ADR-0398 §2) settles the matrix, where each side
// only added a line, and leaves the LANGUAGES line, which both sides
// changed, as a block for the merger; with no merger, git's stop leaves both
// to the story's agent.
const authstarCI = "ci.yml"

// authstarCIText is authstarCI with each language of added after the file's
// own two, on the LANGUAGES line and in the matrix.
func authstarCIText(added ...string) string {
	text := "name: ci\nenv:\n  LANGUAGES: " + strings.Join(append([]string{"typescript", "python"}, added...), " ") + "\n" +
		"jobs:\n  test:\n    strategy:\n      matrix:\n        language:\n          - typescript\n          - python\n"
	for _, l := range added {
		text += "          - " + l + "\n"
	}
	return text + "    steps:\n      - run: scripts/test.sh\n"
}

// authstar is a resolve lab on the validating lane's board, at limit 1, with
// authstar's two stories in review, each approved by alex and verified at its
// branch's head: first, approved first, whose branch adds go to authstarCI,
// and the lab's own story, approved after it, whose branch adds rust at the
// same place. The project is a git repository and the pass's git is the
// system's; the lane's landing is authstarLand, standing in for flai accept
// --lane, and its preflight finds main clean.
type authstar struct {
	*verifyLab
	fake      *fakeCloseOut
	first     string
	firstTree string

	mu       sync.Mutex
	landings []string
}

// newAuthstar makes the lab, its stories' syncs real: the lab's story's
// through the merger while merger is set, as staysInReviewSync, and
// otherwise as lab.streamSync, with the merger unable to run and the story's
// agent able to be started.
func newAuthstar(t *testing.T, merger bool) *authstar {
	t.Helper()
	if testing.Short() {
		t.Skip("needs git")
	}
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	lab, fake, _ := newResolveLab(t)
	a := &authstar{verifyLab: lab, fake: fake}
	a.first = a.authstarStory("Add go to the CI matrix")
	a.firstTree = lab.repo.WorktreePath(a.first)
	lab.validatingLaneResolveBoard()
	for _, story := range []string{a.first, lab.story} {
		a.authstarReady(story)
	}

	root := lab.repo.Root
	// the lab's worktree held its stub HEAD; git's checkout takes its place
	if err := os.RemoveAll(lab.worktree); err != nil {
		t.Fatal(err)
	}
	writeIn(t, root, ".gitignore", ".flai-cache/\n")
	writeIn(t, root, closeOutScript, stubCloseOut)
	writeIn(t, root, authstarCI, authstarCIText())
	runGit(t, root, "init", "-q", "-b", "main")
	for _, kv := range [][2]string{{"user.name", "t"}, {"user.email", "t@example.com"}, {"commit.gpgsign", "false"}} {
		runGit(t, root, "config", kv[0], kv[1])
	}
	runGit(t, root, "add", "-A")
	runGit(t, root, "commit", "-q", "-m", "init")
	for _, s := range []struct{ story, tree, lang string }{{a.first, a.firstTree, "go"}, {lab.story, lab.worktree, "rust"}} {
		runGit(t, root, "worktree", "add", "-q", "-b", storygit.Branch(s.story), s.tree, "main")
		writeIn(t, s.tree, authstarCI, authstarCIText(s.lang))
		runGit(t, s.tree, "commit", "-q", "-am", "ci: ["+s.story+"] add "+s.lang+" to the matrix")
		if err := a.authstarVerified(s.story, s.tree); err != nil {
			t.Fatal(err)
		}
	}
	approved := time.Now().UTC().Add(-time.Hour)
	if _, err := mergequeue.Update(lab.repo.CacheDir(), func(s *mergequeue.State) error {
		s.EnqueueEntry(mergequeue.Enqueued{Story: a.first, By: "alex", At: approved})
		s.EnqueueEntry(mergequeue.Enqueued{Story: lab.story, By: "alex", At: approved.Add(time.Minute)})
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	lab.pass.o.Git = execx.System{}
	lab.pass.lane.preflight = func(context.Context, *workitem.Repo) (mergequeue.PreflightReport, error) {
		return mergequeue.PreflightReport{}, nil
	}
	lab.pass.landing.accept = a.authstarLand
	if merger {
		lab.pass.mergerCan = func() (bool, string) { return true, "" }
	} else {
		lab.agentFallbackOn()
	}
	fake.answer = func(argv []string, out io.Writer) int {
		cmd := strings.Join(argv, " ")
		switch {
		case cmd == syncArgv(lab.story):
			calls := fake.ran()
			job := envValue(calls[len(calls)-1].env, closeout.JobEnv)
			if merger {
				return staysInReviewSync(lab, out, job)
			}
			return lab.streamSync(out, job)
		case strings.HasPrefix(cmd, "sh "+closeOutScript+" "+lab.story):
			// the close-out's flai verify records its pass at the head
			if err := a.authstarVerified(lab.story, lab.worktree); err != nil {
				_, _ = fmt.Fprintf(out, "close-out: %v\n", err)
				return 1
			}
			_, _ = io.WriteString(out, "close-out: "+lab.story+" passed every step; ready to move to review\n")
			return 0
		}
		// the first story's sync, level with main, and every suite's flai verify
		return 0
	}
	return a
}

// authstarStory is a new story of no epic in review, its criterion ticked
// and a task of it open, as its agent leaves it.
func (a *authstar) authstarStory(title string) string {
	a.t.Helper()
	st, err := a.repo.Create(workitem.NewOptions{Type: workitem.Story, Title: title, Owner: "alex", Now: time.Now()})
	if err != nil {
		a.t.Fatal(err)
	}
	st.Body = strings.Replace(st.Body, "## Acceptance criteria\n", "## Acceptance criteria\n- [x] works\n", 1)
	if err := a.repo.Save(st); err != nil {
		a.t.Fatal(err)
	}
	if _, err := a.repo.Create(workitem.NewOptions{Type: workitem.Task, Title: "Work", Parent: st.ID, Owner: "alex", Now: time.Now()}); err != nil {
		a.t.Fatal(err)
	}
	for _, to := range []string{workitem.Ready, workitem.InProgress, workitem.Review} {
		it, err := a.repo.Get(st.ID)
		if err == nil {
			_, err = a.repo.Transition(it, to, "agent-"+st.ID, "the test moves it", time.Now())
		}
		if err != nil {
			a.t.Fatal(err)
		}
	}
	return st.ID
}

// authstarReady closes each task of story, in review, and takes it out of
// its epic, so that the lane's move of it passes children-closed and takes no
// epic along.
func (a *authstar) authstarReady(story string) {
	a.t.Helper()
	st, err := a.repo.Get(story)
	if err != nil {
		a.t.Fatal(err)
	}
	st.Parent = ""
	if err := a.repo.Save(st); err != nil {
		a.t.Fatal(err)
	}
	items, err := a.repo.List(false)
	if err != nil {
		a.t.Fatal(err)
	}
	for _, it := range items {
		if it.Type != workitem.Task || workitem.CanonicalID(it.Parent) != story {
			continue
		}
		for _, to := range []string{workitem.Ready, workitem.InProgress, workitem.Done} {
			task, err := a.repo.Get(it.ID)
			if err == nil {
				_, err = a.repo.Transition(task, to, "agent-"+story, "the test closes it", time.Now())
			}
			if err != nil {
				a.t.Fatal(err)
			}
		}
	}
}

// authstarGit runs git in dir and answers what it printed, trimmed.
func authstarGit(dir string, args ...string) (string, error) {
	out, err := execx.System{}.Run(dir, "git", args...)
	return strings.TrimSpace(out), err
}

// authstarVerified records a passing flai verify of story at the head of its
// checkout tree, over its change to authstarCI and from where its branch
// left main, as flai verify stores it and keeps it at the head of a clean
// worktree.
func (a *authstar) authstarVerified(story, tree string) error {
	head, err := authstarGit(tree, "rev-parse", "HEAD")
	if err != nil {
		return err
	}
	main, err := authstarGit(a.repo.Root, "rev-parse", "main")
	if err != nil {
		return err
	}
	base, err := authstarGit(tree, "merge-base", "HEAD", "main")
	if err != nil {
		return err
	}
	rep := verify.Report{Story: story, Commit: head, Base: "main", BaseCommit: main, MergeBase: base, Passed: true, Clean: true,
		RanAt: time.Now().UTC(), Paths: []string{authstarCI}}
	if err := verify.SaveReport(a.repo, rep); err != nil {
		return err
	}
	return verify.KeepAt(a.repo, head, rep)
}

// authstarLand is the lab's flai accept --lane: it lands story on main in
// the main checkout dir, by a fast-forward of main to its branch, which it
// refuses when the branch is not over main's head, moves the story to done,
// and records its approval landed.
func (a *authstar) authstarLand(_ context.Context, dir, story, by, job string) error {
	a.mu.Lock()
	a.landings = append(a.landings, story)
	a.mu.Unlock()
	if out, err := authstarGit(dir, "merge", "-q", "--ff-only", storygit.Branch(story)); err != nil {
		return &laneRefusal{err: fmt.Errorf("%s does not land on main: %w: %s", story, err, out)}
	}
	it, err := a.repo.Get(story)
	if err == nil {
		_, err = a.repo.Transition(it, workitem.Done, by, "accepted from the validating lane on "+job, time.Now())
	}
	if err != nil {
		return err
	}
	_, err = mergequeue.Update(a.repo.CacheDir(), func(s *mergequeue.State) error {
		s.Dequeue(story)
		s.RecordOutcome(mergequeue.Outcome{Story: story, Outcome: mergequeue.OutcomeLanded, At: time.Now()})
		return nil
	})
	return err
}

// authstarLanded are the stories the lab's flai accept --lane landed or was
// asked to.
func (a *authstar) authstarLanded() []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return slices.Clone(a.landings)
}

// authstarLook runs one look of the pass and waits for the jobs it started,
// with the look for state jobs and the lane's pull and landing due when lane
// is set, and the look for stories behind main due when behind is set.
func (a *authstar) authstarLook(lane, behind bool) {
	a.t.Helper()
	a.pass.statesAt, a.pass.auto.at = time.Now(), time.Now()
	if lane {
		a.pass.statesAt = time.Time{}
	}
	if behind {
		a.pass.auto.at = time.Time{}
	}
	a.lookOnce()
}

// authstarStatus is story's state.
func (a *authstar) authstarStatus(story string) string {
	a.t.Helper()
	it, err := a.repo.Get(story)
	if err != nil {
		a.t.Fatal(err)
	}
	return it.Status
}

// authstarNeverInProgress fails the test when story moved to in-progress
// once it first entered review, and answers the states it moved to since.
func (a *authstar) authstarNeverInProgress(story string) []string {
	a.t.Helper()
	it, err := a.repo.Get(story)
	if err != nil {
		a.t.Fatal(err)
	}
	var since []string
	reviewed := false
	for _, tr := range it.Transitions {
		if reviewed {
			since = append(since, tr.To)
			if tr.To == workitem.InProgress {
				a.t.Errorf("%s moved to in-progress at %s by %s once in review: %+v", story, tr.At, tr.By, it.Transitions)
			}
		}
		reviewed = reviewed || tr.To == workitem.Review
	}
	return since
}

// authstarBehindAndStopped runs authstar's case up to the stop: the lane
// pulls the first story, approved first, the lab's story waiting in review
// though eligible, as the lane's limit is 1; the first story's state job
// passes and lands it on main; then the next look whose lane's pull is due
// finds main's head moved and asks the lab's story's rebase and resolve at
// it before the lane's pull, which passes over the story, and the request,
// taken in the same look, stops on authstarCI. It answers the job.
func (a *authstar) authstarBehindAndStopped() closeout.Job {
	t := a.t
	t.Helper()
	ctx := context.Background()
	// the first look pulls the first story into the lane, and finds nothing
	// behind main
	a.authstarLook(true, true)
	if got := a.authstarStatus(a.first); got != "validating" {
		t.Fatalf("%s is %s, want it pulled into the lane", a.first, got)
	}
	if got := a.authstarStatus(a.story); got != workitem.Review {
		t.Fatalf("%s is %s, want it waiting in review behind %s", a.story, got, a.first)
	}
	if kinds, _ := staysInReviewKinds(a.verifyLab); len(kinds) != 0 {
		t.Fatalf("%s is held by %v before %s lands; want it eligible", a.story, kinds, a.first)
	}
	// the first story's state job, which lands it: driven alone, as the
	// lane's pull in the same look would race the job's landing
	a.pass.lookStates(ctx)
	a.wg.Wait()
	if got, landed := a.authstarStatus(a.first), a.authstarLanded(); got != workitem.Done || !slices.Equal(landed, []string{a.first}) {
		t.Fatalf("%s is %s, landings %v; want it landed", a.first, got, landed)
	}
	main := runGit(t, a.repo.Root, "rev-parse", "main")
	if got := runGit(t, a.repo.Root, "show", "main:"+authstarCI); got+"\n" != authstarCIText("go") {
		t.Fatalf("%s on main once %s landed:\n%s", authstarCI, a.first, got)
	}

	// the next look whose lane's pull is due, the look for stories behind
	// main not due on its own, finds main's head moved and asks the story's
	// rebase and resolve at it before the lane's pull, which passes over the
	// story its request holds; the look takes the request after the pull
	pull := a.pass.lane.queue
	var atPull []mergequeue.Reason
	pulled := 0
	a.pass.lane.queue = func(r execx.Runner, repo *workitem.Repo, now time.Time) (mergequeue.Queue, error) {
		q, err := pull(r, repo, now)
		pulled++
		for _, e := range q.Ineligible {
			if e.Story == a.story {
				atPull = append(atPull, e.Reasons...)
			}
		}
		return q, err
	}
	a.authstarLook(true, false)
	a.pass.lane.queue = pull
	if pulled != 1 || !slices.ContainsFunc(atPull, func(r mergequeue.Reason) bool { return r.Kind == mergequeue.KindRebaseUnsettled }) {
		t.Fatalf("the lane worked out its pull %d times, %s held by %+v then; want once, with %s held as rebase_unsettled by its request", pulled, a.story, atPull, a.story)
	}
	if got := a.authstarStatus(a.story); got != workitem.Review {
		t.Fatalf("the lane pulled %s, %s, in the look that asked its rebase", a.story, got)
	}
	asked := a.askedEntries()
	if len(asked) != 1 || !strings.Contains(asked[0].Detail, a.story+"'s branch lacks 1 commit of main, which change paths the branch changes too, so its rebase could stop: "+authstarCI) ||
		!strings.HasSuffix(asked[0].Detail, "asked for its rebase and resolve at "+short(main)) {
		t.Fatalf("the journal of what flai serve asked: %+v", asked)
	}
	job, ok, err := closeout.ReadJob(a.repo.CacheDir(), a.story)
	if err != nil || !ok || job.Running() || job.Kind != closeout.KindResolve || job.By != autoResolveBy {
		t.Fatalf("the rebase and resolve flai asked: %+v %v %v", job, ok, err)
	}
	if job.Outcome != closeout.OutcomeStayed || job.StoppedAt != closeout.StepRebase || !slices.Equal(job.Conflicts, []string{authstarCI}) ||
		!strings.Contains(job.Reason, "so "+a.story+" stays in review, held from the validating lane") {
		t.Fatalf("the job: %+v\n%s", job, a.logged())
	}
	if got := a.authstarStatus(a.story); got != workitem.Review {
		t.Errorf("%s is %s once its rebase stopped; want it left in review", a.story, got)
	}
	if !staysInReviewApproved(a.verifyLab) {
		t.Error("the story's approval was not kept")
	}
	if len(acceptSentBackThreads(a.repo)) != 0 {
		t.Errorf("a send back's thread was opened: %+v", acceptSentBackThreads(a.repo))
	}
	if !storygit.RebaseInProgress(execx.System{}, a.worktree) {
		t.Fatal("the rebase does not wait in the worktree")
	}
	if kinds, unsettled := staysInReviewKinds(a.verifyLab); !slices.Contains(kinds, mergequeue.KindRebaseUnsettled) || unsettled != mergequeue.UnsettledRebaseWaits {
		t.Errorf("the queue holds %s by %v, %q; want rebase_unsettled, its rebase waiting", a.story, kinds, unsettled)
	}
	// the lane, empty now, passes over the story while its rebase waits
	a.authstarLook(true, false)
	if got := a.authstarStatus(a.story); got != workitem.Review {
		t.Fatalf("the lane pulled %s, %s, while its rebase waits", a.story, got)
	}
	return job
}

// authstarEntersRebased runs the rest of authstar's case once the lab's
// story's conflict is settled and its close-out has passed at the head, the
// story still in review and approved: it is eligible, the lane pulls it, and
// its state job's entry rebase finds its branch over main's head already,
// with nothing to replay; the job passes and lands it, main then holding
// both stories' languages, and the story never moved to in-progress.
func (a *authstar) authstarEntersRebased() {
	t := a.t
	t.Helper()
	root, git := a.repo.Root, execx.System{}
	if got := a.authstarStatus(a.story); got != workitem.Review {
		t.Fatalf("%s is %s once settled; want it still in review", a.story, got)
	}
	if !staysInReviewApproved(a.verifyLab) {
		t.Error("the story's approval was not kept")
	}
	if kinds, _ := staysInReviewKinds(a.verifyLab); len(kinds) != 0 {
		t.Fatalf("%s is held by %v once settled; want it eligible", a.story, kinds)
	}
	main := runGit(t, root, "rev-parse", "main")
	head := runGit(t, a.worktree, "rev-parse", "HEAD")
	if _, err := authstarGit(a.worktree, "merge-base", "--is-ancestor", main, "HEAD"); err != nil {
		t.Fatalf("%s's branch at %s is not over main's head %s: %v", a.story, head, main, err)
	}
	if got := runGit(t, a.worktree, "show", "HEAD:"+authstarCI); got+"\n" != authstarCIText("go", "rust") {
		t.Errorf("%s at the branch's head:\n%s\nwant both languages", authstarCI, got)
	}
	syncs := func() int {
		n := 0
		for _, c := range a.fake.ran() {
			if strings.Join(c.argv, " ") == syncArgv(a.story) {
				n++
			}
		}
		return n
	}
	before := syncs()

	// the lane pulls it, and its next look runs the state job of its entry
	a.authstarLook(true, false)
	if got := a.authstarStatus(a.story); got != "validating" {
		t.Fatalf("%s is %s, want it pulled into the lane", a.story, got)
	}
	a.authstarLook(true, false)
	j, ok := a.stateJob()
	if !ok || j.Running() || j.State != "validating" || j.Verdict != closeout.VerdictPassed || j.Outcome != closeout.OutcomeStayedInState {
		t.Fatalf("the state job of %s's entry into the lane: %+v %v", a.story, j, ok)
	}
	if len(j.StateSteps) == 0 || j.StateSteps[0].Kind != closeout.StateStepRebase || j.StateSteps[0].Outcome != closeout.StepPassed ||
		j.StateSteps[0].Reason != "rebased "+storygit.Branch(a.story)+" onto main" {
		t.Errorf("the entry's rebase step: %+v", j.StateSteps)
	}
	if syncs() != before+1 {
		t.Errorf("the entry synced the branch %d times, want once", syncs()-before)
	}
	if j.Commit != head || j.Head != head || j.Base != main {
		t.Errorf("the entry's job ran at %s, ended at %s, over %s; want the branch's head %s, nothing replayed, over main's %s", j.Head, j.Commit, j.Base, head, main)
	}
	if got, landed := a.authstarStatus(a.story), a.authstarLanded(); got != workitem.Done || !slices.Equal(landed, []string{a.first, a.story}) {
		t.Errorf("%s is %s, landings %v; want it landed after %s", a.story, got, landed, a.first)
	}
	if got := runGit(t, root, "show", "main:"+authstarCI); got+"\n" != authstarCIText("go", "rust") {
		t.Errorf("%s on main once both landed:\n%s", authstarCI, got)
	}
	if storygit.RebaseInProgress(git, a.worktree) {
		t.Error("a rebase waits in the worktree")
	}
	if since := a.authstarNeverInProgress(a.story); !slices.Equal(since, []string{"validating", workitem.Done}) {
		t.Errorf("%s moved to %v once in review; want validating, then done", a.story, since)
	}
	a.authstarNeverInProgress(a.first)
	if len(acceptSentBackThreads(a.repo)) != 0 {
		t.Errorf("a send back's thread was opened: %+v", acceptSentBackThreads(a.repo))
	}
}

// S-1029 criterion 6, ADR-0401 §1, §3, and §5: authstar's case on
// 2026-12-22, two stories in review, both approved, each adding a language
// at the same place in ci.yml, on a board with the validating lane at limit
// 1. The lane pulls the first, approved first, while the second waits in
// review; the first's state job passes and lands it on main. flai serve's
// next look whose lane's pull is due finds main's head moved and asks the
// second's rebase and resolve at it before the lane's pull, which passes over
// the second its request holds; the rebase, taken in the same look, stops on
// ci.yml. The second stays in review with its approval, no thread to the
// operator and no send back, and the lane passes over it while its rebase is
// unsettled. The merger, while it
// can run, or else the story's agent on a thread of the story's own,
// settles the file keeping both languages; once the rebase is continued and
// a close-out has passed at its head, the lane pulls the second, its entry
// rebase finds it over the first already, and it lands. Neither story moves
// to in-progress. Before S-1029 the second entered the lane in the second
// the first landed, its rebase stopped there, and it was sent back to
// in-progress (authstar TH-0294, I-0125).
//
// The pass's look is run in turn, with what is due set per look: the first
// story's state job is run by lookStates alone, as the lane's pull of the
// same look would race the job's landing of it; the merger's watch looks
// once the merger settles the file, as TestARebaseAndResolveOfAStoryInReview
// IsContinuedOnceItsMergeIsApproved drives it; and the agent's own steps,
// git add, flai stream sync, and its close-out's request, are made by the
// test, the close-out then taken by the pass's look.
func TestAuthstarTwoStoriesInReviewAddingAtTheSamePlace(t *testing.T) {
	t.Parallel()
	t.Run("the merger settles the conflict", func(t *testing.T) {
		t.Parallel()
		a := newAuthstar(t, true)
		root := a.repo.Root
		a.authstarBehindAndStopped()
		if th, err := threads.List(a.repo); err != nil || len(th) != 0 {
			t.Errorf("a conflict the merger has opens no thread, yet: %+v %v", th, err)
		}
		m, err := upgrade.LoadRebase(root, a.story)
		if err != nil || m.Round != 1 || !slices.Equal(m.Pending(), []string{authstarCI}) {
			t.Fatalf("the rebase merge: %+v, %v; want round 1 with %s pending", m, err, authstarCI)
		}
		// the record's merge kept both sides' matrix lines and left the
		// LANGUAGES line to the merger
		if got, err := os.ReadFile(a.worktree + "/" + authstarCI); err != nil || !strings.Contains(string(got), "          - python\n          - go\n          - rust\n") ||
			strings.Contains(string(got), "LANGUAGES: typescript python go rust\n") {
			t.Errorf("%s in the worktree as the merger finds it: %v\n%s", authstarCI, err, got)
		}
		w := newMergerWatch(a.pass.o, a.pass.e, newLauncher(a.pass.o, a.pass.e), &sync.WaitGroup{})
		w.look(context.Background())
		if requestWaits(a.pass.dir(), a.story) {
			t.Fatal("the continuation was asked before the merge's file was approved")
		}

		// the merger settles the block, keeping both sides' lines, which
		// approves the file; its watch asks the continuation, which the
		// pass's next look takes
		writeIn(t, a.worktree, authstarCI, authstarCIText("go", "rust"))
		if _, err := upgrade.ResolveIn(upgrade.RebaseStore(root, a.story), authstarCI, 1, "kept both languages", false, "merger", time.Now()); err != nil {
			t.Fatal(err)
		}
		w.look(context.Background())
		if !requestWaits(a.pass.dir(), a.story) {
			t.Fatal("the continuation was not asked once the merge's file was approved")
		}
		a.authstarLook(false, false)
		again, ok, err := closeout.ReadJob(a.repo.CacheDir(), a.story)
		if err != nil || !ok || again.Running() || again.By != autoResolveBy || again.Outcome != closeout.OutcomeStayed || again.Verdict != closeout.VerdictPassed ||
			again.Commit != runGit(t, a.worktree, "rev-parse", "HEAD") || !strings.Contains(again.Reason, "stays in review, ready to accept") {
			t.Fatalf("the continuation's job: %+v %v %v\n%s", again, ok, err, a.logged())
		}
		if _, err := upgrade.LoadRebase(root, a.story); !errors.Is(err, upgrade.ErrNoRebaseMerge) {
			t.Errorf("the rebase merge is still open: %v", err)
		}
		a.authstarEntersRebased()
		if th, err := threads.List(a.repo); err != nil || len(th) != 0 {
			t.Errorf("threads were opened: %+v %v", th, err)
		}
	})
	t.Run("its agent settles the conflict while the merger cannot run", func(t *testing.T) {
		t.Parallel()
		a := newAuthstar(t, false)
		job := a.authstarBehindAndStopped()
		th := agentFallbackThread(a.verifyLab)
		if job.Thread != th.ID || th.Entries()[0].OperatorOnly || !strings.Contains(th.Entries()[0].Text, "`"+authstarCI+"`") {
			t.Errorf("the job's thread %q, the story's thread %+v", job.Thread, th)
		}
		started := false
		for _, s := range rebaseStoppedThreads(a.repo) {
			started = started || s.ID == th.ID
		}
		it, err := a.repo.Get(a.story)
		if err != nil {
			t.Fatal(err)
		}
		if !started || !isWaitingBeforeLane(a.repo.Flow(), it.Status) || it.IsBlocked() {
			t.Errorf("flai serve does not start %s's agent on %s: listed %v, %s, blocked %v", a.story, th.ID, started, it.Status, it.IsBlocked())
		}

		// its agent keeps both sides' lines, git adds the file, syncs, which
		// continues the rebase, and asks for its close-out, which the pass's
		// next look takes
		writeIn(t, a.worktree, authstarCI, authstarCIText("go", "rust"))
		runGit(t, a.worktree, "add", authstarCI)
		var out strings.Builder
		if code := a.streamSync(&out, ""); code != 0 {
			t.Fatalf("the agent's sync answered %d:\n%s", code, out.String())
		}
		if kinds, unsettled := staysInReviewKinds(a.verifyLab); unsettled != "" || !slices.Contains(kinds, mergequeue.KindThreadOpen) {
			t.Errorf("once the agent continued the rebase the queue holds %s by %v, %q; want its thread alone, and no rebase_unsettled", a.story, kinds, unsettled)
		}
		if err := writeNewRequest(a.pass.dir(), closeout.Request{Story: a.story, By: "agent-" + a.story, At: time.Now().UTC()}); err != nil {
			t.Fatal(err)
		}
		a.authstarLook(false, false)
		closed, ok, err := closeout.ReadJob(a.repo.CacheDir(), a.story)
		if err != nil || !ok || closed.Running() || closed.Kind == closeout.KindResolve || closed.Verdict != closeout.VerdictPassed ||
			closed.Commit != runGit(t, a.worktree, "rev-parse", "HEAD") {
			t.Fatalf("the agent's close-out: %+v %v %v", closed, ok, err)
		}
		// flai serve resolves the thread once a close-out passed at the head
		newLauncher(a.pass.o, a.pass.e).resolveRebaseStopped(a.repo)
		got, err := threads.Get(a.repo, th.ID)
		if err != nil {
			t.Fatal(err)
		}
		if got.Open() {
			t.Fatalf("%s is still open once a close-out passed at the head", th.ID)
		}
		a.authstarEntersRebased()
	})
}
