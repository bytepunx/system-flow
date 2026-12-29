package serve

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/sendback"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workflow"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// replyText is the operator's reply on a finding's thread in these tests.
const replyText = "Criterion 1 is not met: the guide says nothing of it.\n\nAdd a section."

// inReviewSince makes a story with a task, moved a minute apart from at to
// ready, in-progress, and review, which it entered at at plus two minutes;
// it answers the story and its task.
func (lab *agentLab) inReviewSince(title string, at time.Time) (string, string) {
	lab.t.Helper()
	id := lab.backlog(title, nil)
	task, err := lab.repo.Create(workitem.NewOptions{Type: workitem.Task, Title: "Work", Parent: id, Owner: "builder-" + id, Now: at})
	if err != nil {
		lab.t.Fatal(err)
	}
	for n, to := range []string{workitem.Ready, workitem.InProgress, workitem.Review} {
		lab.moveAt(id, to, at.Add(time.Duration(n)*time.Minute))
	}
	return id, task.ID
}

// moveAt moves the item id to the state to at at, as its agent would.
func (lab *agentLab) moveAt(id, to string, at time.Time) {
	lab.t.Helper()
	it, err := lab.repo.Get(id)
	if err != nil {
		lab.t.Fatal(err)
	}
	if _, err := lab.repo.Transition(it, to, "builder-"+id, "the test moves it", at); err != nil {
		lab.t.Fatal(err)
	}
}

// openFinding opens the orchestrator's thread on the item on, at at, as its
// finding that a criterion is not met.
func (lab *agentLab) openFinding(on string, at time.Time) *threads.Thread {
	lab.t.Helper()
	th, err := threads.New(lab.repo, threads.NewOptions{Title: on + " criterion 1 not met", On: on, Author: "orchestrator", Text: "Criterion 1 is not met at the head.", Now: at})
	if err != nil {
		lab.t.Fatal(err)
	}
	return th
}

// operatorReplies writes the operator's reply on the thread id at at.
func (lab *agentLab) operatorReplies(id string, at time.Time) {
	lab.t.Helper()
	if _, err := threads.Reply(lab.repo, id, "alex", replyText, at); err != nil {
		lab.t.Fatal(err)
	}
}

// storyNow is the story id as it stands on disk.
func (lab *agentLab) storyNow(id string) *workitem.Item {
	lab.t.Helper()
	it, err := lab.repo.Get(id)
	if err != nil {
		lab.t.Fatal(err)
	}
	return it
}

// threadNow is the thread id as it stands on disk.
func (lab *agentLab) threadNow(id string) *threads.Thread {
	lab.t.Helper()
	th, err := threads.Get(lab.repo, id)
	if err != nil {
		lab.t.Fatal(err)
	}
	return th
}

// sentBackOnReply fails the test unless the story id is in in-progress, moved
// there last by flai with the reason that names the thread and quotes the
// reply's first line, which the thread reads back from, and the thread is
// still open.
func (lab *agentLab) sentBackOnReply(id, thread string) {
	lab.t.Helper()
	it := lab.storyNow(id)
	last := it.Transitions[len(it.Transitions)-1]
	if it.Status != workitem.InProgress || last.By != storygit.SentBackAuthor {
		lab.t.Fatalf("%s is %s, moved last by %s; want sent back to in-progress by flai", id, it.Status, last.By)
	}
	reason := sendback.ReplyReason(thread, "alex", replyText)
	if want := `the operator alex replied on ` + thread + `: "Criterion 1 is not met: the guide says nothing of it."`; reason != want {
		lab.t.Errorf("the reason is %s, want %s", reason, want)
	}
	if !strings.Contains(it.Body, ": moved to "+workitem.InProgress+": "+reason+"\n") {
		lab.t.Errorf("%s's notes do not give the send back's reason %q:\n%s", id, reason, it.Body)
	}
	if got, ok := sendback.ReplyThreadOf(reason); !ok || got != thread {
		lab.t.Errorf("the reason reads back as %q, %v; want %s", got, ok, thread)
	}
	if !lab.threadNow(thread).Open() {
		lab.t.Errorf("%s was resolved by the send back", thread)
	}
}

// S-1061 criteria 1 and 5: the operator's reply on an open thread on a story
// in review sends it back to in-progress at the next look, whether or not
// the agent host action is on, with a reason that names the thread and
// quotes the reply's first line; a second look does nothing more, and once
// the story is back in review the reply sends nothing back again.
func TestTheOperatorsReplyOnAStoryInReviewSendsItBack(t *testing.T) {
	lab := newAgentLab(t)
	lab.cfg.Enabled = false
	at := time.Now().Add(-time.Hour).UTC().Truncate(time.Second)
	id, _ := lab.inReviewSince("Sent back on a reply", at)
	th := lab.openFinding(id, at.Add(3*time.Minute))
	lab.operatorReplies(th.ID, at.Add(4*time.Minute))
	ctx := context.Background()
	lab.l.look(ctx, false)
	lab.sentBackOnReply(id, th.ID)
	if n := lab.logged("story sent back on the operator's reply"); n != 1 {
		t.Errorf("the send back was logged %d times, want once:\n%s", n, lab.logText())
	}
	moves := len(lab.storyNow(id).Transitions)
	lab.l.look(ctx, false)
	if got := lab.storyNow(id); len(got.Transitions) != moves || got.Status != workitem.InProgress {
		t.Errorf("a second look moved %s again: %s, %+v", id, got.Status, got.Transitions)
	}
	lab.moveAt(id, workitem.Review, time.Now().Add(time.Second))
	lab.l.look(ctx, false)
	if got := lab.storyNow(id); got.Status != workitem.Review {
		t.Errorf("%s, back in review after the reply, was sent back on it again: %s", id, got.Status)
	}
	if es := lab.threadNow(th.ID).Entries(); len(es) != 2 {
		t.Errorf("flai wrote on the thread of a send back it made: %+v", es)
	}
}

// validatingLane is the validating lane's state on the board onTheLane writes.
const validatingLane = "validating"

// onTheLane writes the board with the validating lane after review,
// workflow's testdata/validating-board.md, into the lab's project, and has
// the lab's repo read it.
func (lab *agentLab) onTheLane() {
	lab.t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "workflow", "testdata", "validating-board.md"))
	if err != nil {
		lab.t.Fatal(err)
	}
	file := filepath.Join(lab.root, filepath.FromSlash(workflow.Rel("design")))
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		lab.t.Fatal(err)
	}
	if err := os.WriteFile(file, data, 0o644); err != nil {
		lab.t.Fatal(err)
	}
	if err := lab.repo.ReloadFlow(); err != nil {
		lab.t.Fatal(err)
	}
	if !isWaiting(lab.repo.Flow(), validatingLane) {
		lab.t.Fatalf("the lab runs %s; want the validating lane's board", lab.repo.Flow().Names())
	}
}

// intoTheLane closes the task of the story id, in review, moving it a minute
// apart from at to ready, in-progress, and done, takes the story out of its
// epic, which follows it into the lane only with its stories closed, and
// moves the story into the lane a minute after the task is done.
func (lab *agentLab) intoTheLane(id, task string, at time.Time) {
	lab.t.Helper()
	for n, to := range []string{workitem.Ready, workitem.InProgress, workitem.Done} {
		lab.moveAt(task, to, at.Add(time.Duration(n)*time.Minute))
	}
	st := lab.storyNow(id)
	st.Parent = ""
	if err := lab.repo.Save(st); err != nil {
		lab.t.Fatal(err)
	}
	lab.moveAt(id, validatingLane, at.Add(3*time.Minute))
}

// S-1061 criteria 1 and 5: on a board with the validating lane, the
// operator's reply on a thread on a story's task, the story in the lane,
// sends the story back to in-progress too.
func TestTheOperatorsReplyOnATaskOfAStoryInTheLaneSendsItBack(t *testing.T) {
	lab := newAgentLab(t)
	lab.onTheLane()
	at := time.Now().Add(-time.Hour).UTC().Truncate(time.Second)
	id, task := lab.inReviewSince("Sent back from the lane", at)
	th := lab.openFinding(task, at.Add(3*time.Minute))
	lab.intoTheLane(id, task, at.Add(4*time.Minute))
	lab.operatorReplies(th.ID, at.Add(8*time.Minute))
	lab.l.sendBackOnReplies(lab.repo)
	lab.sentBackOnReply(id, th.ID)
}

// S-1061 criterion 5: the operator's reply on a blocked story in review,
// which flai holds and says why of once, is found again once the story has
// moved into the lane, still blocked, and the block is lifted: the next look
// sends the story back on it, since the story has waited ever since the
// reply.
func TestAReplyHeldInReviewSendsTheStoryBackFromTheLaneOnceUnblocked(t *testing.T) {
	lab := newAgentLab(t)
	lab.onTheLane()
	at := time.Now().Add(-time.Hour).UTC().Truncate(time.Second)
	id, task := lab.inReviewSince("Blocked in review and then in the lane", at)
	it := lab.storyNow(id)
	if err := workitem.BlockItem(it, "the CI runner", at.Add(3*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err := lab.repo.Save(it); err != nil {
		t.Fatal(err)
	}
	th := lab.openFinding(id, at.Add(4*time.Minute))
	lab.operatorReplies(th.ID, at.Add(5*time.Minute))
	lab.l.sendBackOnReplies(lab.repo)
	if got := lab.storyNow(id); got.Status != workitem.Review {
		t.Fatalf("the blocked %s was moved to %s", id, got.Status)
	}
	if es := lab.threadNow(th.ID).Entries(); len(es) != 3 || es[2].Author != storygit.SentBackAuthor {
		t.Fatalf("flai's note on the held send back: %+v", es)
	}

	lab.intoTheLane(id, task, at.Add(6*time.Minute))
	if got := lab.storyNow(id); got.Status != validatingLane || !got.IsBlocked() {
		t.Fatalf("%s is %s, blocked %v; want it blocked in %s", id, got.Status, got.IsBlocked(), validatingLane)
	}
	lab.l.sendBackOnReplies(lab.repo)
	if got := lab.storyNow(id); got.Status != validatingLane {
		t.Fatalf("the blocked %s was moved from the lane to %s", id, got.Status)
	}
	if es := lab.threadNow(th.ID).Entries(); len(es) != 3 {
		t.Errorf("flai wrote on the thread again once the story was in the lane: %+v", es[3:])
	}

	it = lab.storyNow(id)
	if err := workitem.UnblockItem(it, time.Now()); err != nil {
		t.Fatal(err)
	}
	if err := lab.repo.Save(it); err != nil {
		t.Fatal(err)
	}
	lab.l.sendBackOnReplies(lab.repo)
	lab.sentBackOnReply(id, th.ID)
	if last := lab.storyNow(id).Transitions; last[len(last)-2].To != validatingLane {
		t.Errorf("%s was not sent back from %s: %+v", id, validatingLane, last)
	}
	// the agent's start finds the reply written in review too, so that the
	// agent is told who replied
	b, ok := replySentBackOf(lab.repo.Flow(), lab.storyNow(id))
	if !ok || b.thread != th.ID || b.from != validatingLane {
		t.Fatalf("the send back the agent's start reads: %+v, %v", b, ok)
	}
	if got := b.replier(lab.repo); got != "alex" {
		t.Errorf("the agent is told the reply is %q's; want alex's", got)
	}
}

// S-1061 criteria 3 and 5: resolving the thread with no reply, waiving a
// criterion, and the operator's reply on a story in progress move nothing.
func TestAResolveAWaiverOrAReplyOnAStoryInProgressSendsNothingBack(t *testing.T) {
	lab := newAgentLab(t)
	at := time.Now().Add(-time.Hour).UTC().Truncate(time.Second)

	resolved, _ := lab.inReviewSince("Its finding resolved", at)
	th := lab.openFinding(resolved, at.Add(3*time.Minute))
	if _, err := threads.Resolve(lab.repo, th.ID, "alex", "fine as it is", at.Add(4*time.Minute)); err != nil {
		t.Fatal(err)
	}

	waived, _ := lab.inReviewSince("Its criterion waived", at)
	lab.openFinding(waived, at.Add(3*time.Minute))
	// what flai criteria waive writes: the waiver in the story's front matter
	it := lab.storyNow(waived)
	it.Body = strings.Replace(it.Body, "- [x] works\n", "- [x] works\n- [ ] the docs say so\n", 1)
	it.Waivers = []workitem.Waiver{{Criterion: "the docs say so", Reason: "no docs folder in this project", By: "alex", At: at.Add(4 * time.Minute).Format(workitem.TimeFormat)}}
	if err := lab.repo.Save(it); err != nil {
		t.Fatal(err)
	}
	if w := lab.storyNow(waived).Waivers; len(w) != 1 {
		t.Fatalf("the waiver was not written: %+v", w)
	}

	working := lab.backlog("Still in progress", nil)
	lab.moveAt(working, workitem.Ready, at)
	lab.moveAt(working, workitem.InProgress, at.Add(time.Minute))
	asked := lab.openFinding(working, at.Add(2*time.Minute))
	lab.operatorReplies(asked.ID, at.Add(3*time.Minute))

	lab.l.sendBackOnReplies(lab.repo)
	for id, want := range map[string]string{resolved: workitem.Review, waived: workitem.Review, working: workitem.InProgress} {
		if got := lab.storyNow(id); got.Status != want || got.Transitions[len(got.Transitions)-1].By == storygit.SentBackAuthor {
			t.Errorf("%s is %s, moved last by %s; want %s, not moved by flai", id, got.Status, got.Transitions[len(got.Transitions)-1].By, want)
		}
	}
	if n := lab.logged("story sent back on the operator's reply"); n != 0 {
		t.Errorf("%d send backs logged, want none:\n%s", n, lab.logText())
	}
}

// S-1061 criterion 5: the workflow refuses the send back of a blocked story,
// so the operator's reply moves nothing; flai says why on the thread, which
// stays open, once for the reply, and sends the story back at the first look
// after the block is lifted.
func TestABlockedStoryIsNotSentBackAndItsThreadSaysWhyOnce(t *testing.T) {
	lab := newAgentLab(t)
	at := time.Now().Add(-time.Hour).UTC().Truncate(time.Second)
	id, _ := lab.inReviewSince("Blocked in review", at)
	it := lab.storyNow(id)
	if err := workitem.BlockItem(it, "the CI runner", at.Add(3*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err := lab.repo.Save(it); err != nil {
		t.Fatal(err)
	}
	th := lab.openFinding(id, at.Add(4*time.Minute))
	lab.operatorReplies(th.ID, at.Add(5*time.Minute))

	lab.l.sendBackOnReplies(lab.repo)
	if got := lab.storyNow(id); got.Status != workitem.Review {
		t.Fatalf("the blocked %s was moved to %s", id, got.Status)
	}
	got := lab.threadNow(th.ID)
	es := got.Entries()
	last := es[len(es)-1]
	if !got.Open() || len(es) != 3 || last.Author != storygit.SentBackAuthor ||
		!strings.Contains(last.Text, "flai could not send "+id+" back from review to in-progress on alex's reply here: "+id+" is blocked (the CI runner)") ||
		!strings.Contains(last.Text, "sends it back once nothing stops the move") {
		t.Fatalf("the thread after the refused send back: %s %+v", got.Status, es)
	}

	lab.l.sendBackOnReplies(lab.repo)
	if es := lab.threadNow(th.ID).Entries(); len(es) != 3 {
		t.Errorf("a second look wrote on the thread again: %+v", es[3:])
	}
	if n := lab.logged("story not sent back on the operator's reply"); n != 1 {
		t.Errorf("the refusal was logged %d times, want once:\n%s", n, lab.logText())
	}

	it = lab.storyNow(id)
	if err := workitem.UnblockItem(it, time.Now()); err != nil {
		t.Fatal(err)
	}
	if err := lab.repo.Save(it); err != nil {
		t.Fatal(err)
	}
	lab.l.sendBackOnReplies(lab.repo)
	lab.sentBackOnReply(id, th.ID)
}
