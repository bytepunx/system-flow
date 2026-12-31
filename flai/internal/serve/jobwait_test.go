package serve

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/actions"
	"github.com/bytepunx/system-flow/flai/internal/closeout"
	"github.com/bytepunx/system-flow/flai/internal/sendback"
	"github.com/bytepunx/system-flow/flai/internal/threads"
)

// waitThreads are the threads of the lab's story that report a job's wait.
func (lab *verifyLab) waitThreads() []*threads.Thread {
	lab.t.Helper()
	all, err := threads.For(lab.repo, lab.story)
	if err != nil {
		lab.t.Fatal(err)
	}
	var out []*threads.Thread
	for _, th := range all {
		if _, _, ok := sendback.JobWaitOf(th.Title); ok {
			out = append(out, th)
		}
	}
	return out
}

// lastEntry is th's last entry as it stands now.
func lastEntry(t *testing.T, th *threads.Thread) threads.Entry {
	t.Helper()
	th, err := threads.Read(th.Path)
	if err != nil {
		t.Fatal(err)
	}
	entries := th.Entries()
	return entries[len(entries)-1]
}

// S-0923 criterion 3: a state job whose deploy has waited past the limit is
// reported on one thread on its story, by flai serve, for the operator
// alone, naming the job, what it waits on, and for how long; a wait shorter
// than the limit is not, and a look again writes nothing more. Once the
// kluster pass deployed the story and the job ended, the thread is resolved
// saying so. Before S-0923 such a job waited 38 minutes without a word.
// S-1033: the thread carries the operator's Deploy of the story, names it,
// Ops › Deployments, and the review page, and no command to type.
func TestAJobThatWaitsPastTheLimitIsReportedOnItsStorysThread(t *testing.T) {
	t.Parallel()
	lab, fake, git := newStateLab(t)
	fake.answer = passing(lab)
	kp, _ := lab.klusterOn(git, klusterBlock, true, nil)
	lab.moveStory(integration)
	lab.pass.lookStates(context.Background())
	var w closeout.JobWait
	waitFor(t, "the deploy waits", func() bool {
		j, found, err := closeout.ReadStateJob(lab.repo.CacheDir(), lab.story)
		if err != nil || !found || j.WaitsOn == nil {
			return false
		}
		w = *j.WaitsOn
		return true
	})
	job, _ := lab.stateJob()

	lab.pass.watchWaits(w.Since.Add(jobWaitLimit - time.Minute))
	if got := lab.waitThreads(); len(got) != 0 {
		t.Fatalf("threads after a wait shorter than the limit: %d, want none", len(got))
	}

	lab.pass.watchWaits(w.Since.Add(38 * time.Minute))
	got := lab.waitThreads()
	if len(got) != 1 {
		t.Fatalf("threads after a wait past the limit: %d, want one", len(got))
	}
	th := got[0]
	opening := th.Entries()[0]
	if want := sendback.JobWaitTitle(lab.story, "state job", job.ID); th.Title != want || !th.Open() || th.Opener() != "flai serve" || th.Anchor.Item != lab.story {
		t.Errorf("the thread: %q by %s on %s, open %v; want %q by flai serve on %s, open", th.Title, th.Opener(), th.Anchor.Item, th.Open(), want, lab.story)
	}
	if !th.OpenedForOperatorAlone() {
		t.Errorf("the thread is not marked for the operator alone:\n%s", opening.Text)
	}
	for _, want := range []string{job.ID, "run for the state integration", "has waited 38m", w.Describe(),
		"has recorded no such deploy", "Ops › Deployments", "the Checks section of " + lab.story + "'s review page",
		"**Deploy " + lab.story + "** deploys it at its head now", "Sending " + lab.story + " back out of integration, with a reason, from its card on the board"} {
		if !strings.Contains(opening.Text, want) {
			t.Errorf("the thread's text lacks %q:\n%s", want, opening.Text)
		}
	}
	jobWaitActNoCommand(t, opening.Text)
	klusterActSame(t, "the wait's thread", opening.Actions, []actions.Action{actions.Deploy(lab.story)})
	if a := opening.Actions[0]; a.Method != "kluster.deploy" || a.Params["story"] != lab.story || a.Follow.Kind != actions.FollowKluster {
		t.Errorf("the wait's action is %s %v followed by %s, want kluster.deploy of %s followed by kluster", a.Method, a.Params, a.Follow.Kind, lab.story)
	}

	lab.pass.watchWaits(w.Since.Add(39 * time.Minute))
	if again := lab.waitThreads(); len(again) != 1 || len(again[0].Entries()) != len(th.Entries()) {
		t.Fatalf("a look again: %d threads; want the one thread as it was, with %d entries", len(again), len(th.Entries()))
	}

	klusterRound(kp)
	lab.wg.Wait()
	lab.pass.watchWaits(w.Since.Add(40 * time.Minute))
	ended := lab.waitThreads()
	if len(ended) != 1 || ended[0].Open() {
		t.Fatalf("once the job ended: %d threads, want the one resolved", len(ended))
	}
	if last := lastEntry(t, ended[0]); last.Author != "flai serve" || !strings.Contains(last.Text, "the wait ended") || !strings.Contains(last.Text, job.ID+" ended at") {
		t.Errorf("the resolving entry: %+v; want flai serve saying the job ended", last)
	}
}

// S-0923 criterion 3: a job that waits on something else resolves the
// thread of its last wait, and its new wait past the limit gets a thread of
// its own; a wait whose thread the operator resolved gets no other; a job
// that no longer runs resolves its wait's thread. S-1033: a wait an upgrade
// holds, and a wait on the checks, carry no action, and a deploy's wait that
// none holds carries the operator's Deploy.
func TestAJobsWaitThreadIsOneForEachWaitAndEndsWithIt(t *testing.T) {
	t.Parallel()
	lab := newVerifyLab(t, false)
	since := time.Date(2026, 12, 9, 17, 24, 4, 0, time.UTC)
	job := closeout.Job{ID: lab.story + "-20261209T172000Z", Story: lab.story, Kind: closeout.KindState, State: "integration", Started: since.Add(-4 * time.Minute),
		WaitsOn: &closeout.JobWait{Kind: closeout.WaitKlusterDeploy, Story: lab.story, Commit: "head-r", Since: since, Held: "1.2.3"}}
	if err := os.MkdirAll(lab.pass.dir(), 0o755); err != nil {
		t.Fatal(err)
	}
	write := func(j closeout.Job) {
		t.Helper()
		if err := closeout.WriteJob(lab.pass.dir(), j); err != nil {
			t.Fatal(err)
		}
	}
	write(job)
	if err := lab.pass.track(lab.story, job.ID, job.State); err != nil {
		t.Fatalf("the job is not tracked: %v", err)
	}

	lab.pass.watchWaits(since.Add(20 * time.Minute))
	first := lab.waitThreads()
	if len(first) != 1 || !strings.Contains(first[0].Entries()[0].Text, "flai serve waits to upgrade to flai 1.2.3") {
		t.Fatalf("threads of the held wait: %d; want one naming the upgrade that holds it", len(first))
	}
	klusterActSame(t, "the held wait's thread", first[0].Entries()[0].Actions, nil)
	jobWaitActNoCommand(t, first[0].Entries()[0].Text)

	checks := closeout.JobWait{Kind: closeout.WaitKlusterChecks, Story: lab.story, Commit: "head-r", Since: since.Add(10 * time.Minute)}
	job.WaitsOn = &checks
	write(job)
	lab.pass.watchWaits(since.Add(21 * time.Minute))
	if last := lastEntry(t, first[0]); !strings.Contains(last.Text, "waits on "+checks.Describe()+" now") {
		t.Errorf("the first wait's thread once the job waits on its checks: %+v; want it resolved naming the new wait", last)
	}
	if got := lab.waitThreads(); len(got) != 1 {
		t.Fatalf("threads while the checks have waited less than the limit: %d, want the first alone", len(got))
	}

	lab.pass.watchWaits(since.Add(26 * time.Minute))
	got := lab.waitThreads()
	if len(got) != 2 || !got[1].Open() || !strings.Contains(got[1].Entries()[0].Text, checks.Describe()) {
		t.Fatalf("threads once the checks waited past the limit: %d; want a second, open, on the checks", len(got))
	}
	klusterActSame(t, "the checks' wait's thread", got[1].Entries()[0].Actions, nil)
	if _, err := threads.Resolve(lab.repo, got[1].ID, "alex", "seen", since.Add(27*time.Minute)); err != nil {
		t.Fatal(err)
	}
	lab.pass.watchWaits(since.Add(28 * time.Minute))
	if again := lab.waitThreads(); len(again) != 2 {
		t.Errorf("threads once the operator resolved the checks' wait's: %d, want no other", len(again))
	}

	redeploy := closeout.JobWait{Kind: closeout.WaitKlusterDeploy, Story: lab.story, Commit: "head-n", Since: since.Add(30 * time.Minute)}
	job.WaitsOn = &redeploy
	write(job)
	lab.pass.watchWaits(since.Add(46 * time.Minute))
	got = lab.waitThreads()
	if len(got) != 3 || !got[2].Open() || !strings.Contains(got[2].Entries()[0].Text, redeploy.Describe()) {
		t.Fatalf("threads once the deploy at the new head waited past the limit: %d; want a third, open, on it", len(got))
	}
	klusterActSame(t, "the new deploy's wait's thread", got[2].Entries()[0].Actions, []actions.Action{actions.Deploy(lab.story)})

	lab.pass.forgetState(lab.story, job.ID)
	job.WaitsOn, job.Ended, job.Verdict, job.Outcome = nil, since.Add(47*time.Minute), closeout.VerdictStopped, closeout.OutcomeMoved
	write(job)
	lab.pass.watchWaits(since.Add(48 * time.Minute))
	if last := lastEntry(t, got[2]); !strings.Contains(last.Text, job.ID+" ended at 18:11:04Z, "+closeout.VerdictStopped+", "+closeout.OutcomeMoved) {
		t.Errorf("the third wait's thread once the job ended: %+v; want it resolved saying how the job ended", last)
	}
	for _, th := range lab.waitThreads() {
		if th.Open() {
			t.Errorf("%s %q is open once the job ended", th.ID, th.Title)
		}
	}
}

// jobWaitActNoCommand fails the test when text, a wait's thread for the
// operator alone, names a command to type (ADR-0402 § 3).
func jobWaitActNoCommand(t *testing.T, text string) {
	t.Helper()
	for _, cmd := range []string{"`flai ", "flai move", "flai kluster", "flai checks"} {
		if strings.Contains(text, cmd) {
			t.Errorf("the wait's thread names the command %q:\n%s", cmd, text)
		}
	}
}
