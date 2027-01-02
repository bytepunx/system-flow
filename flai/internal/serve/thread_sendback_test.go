package serve

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/harness"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/metrics"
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

// verdictText is the verdict of the delegate's decisions in these tests.
const verdictText = "Meet criterion 1 in the guide."

// delegateDecides decides the thread id as the delegate at at, with an answer
// of its own.
func delegateDecides(t *testing.T, repo *workitem.Repo, id string, at time.Time) {
	t.Helper()
	th, err := threads.Decide(repo, id, threads.DecideOptions{Answer: "Add a section to the guide.", Verdict: verdictText, Classes: []string{"scope"}, Reason: "The criterion asks for it."}, at)
	if err != nil {
		t.Fatal(err)
	}
	if es := th.Entries(); es[len(es)-1].Decision == nil {
		t.Fatalf("the last entry on %s is no decision: %+v", id, es)
	}
}

// delegateWrites writes an entry on the thread id by an author named delegate
// that flai did not write as a decision, in a decision's own words, at at.
func delegateWrites(t *testing.T, repo *workitem.Repo, id string, at time.Time) {
	t.Helper()
	th, err := threads.Reply(repo, id, threads.Delegate, "Verdict: "+verdictText, at)
	if err != nil {
		t.Fatal(err)
	}
	if es := th.Entries(); es[len(es)-1].Author != threads.Delegate || es[len(es)-1].Decision != nil {
		t.Fatalf("the last entry on %s is not the unmarked delegate's: %+v", id, es)
	}
}

// overruleAnswer is the operator's answer in these tests' overrules, and
// overruleNote the paragraph of flai's own that each carries beside it.
const (
	overruleAnswer = "No: leave the guide alone.\n\nWrite it in the reference instead."
	overruleNote   = "The decision let docs/guide.md through."
)

// operatorOverrules overrules the newest decision on the thread id as the
// operator at at, which leaves the thread open.
func operatorOverrules(t *testing.T, repo *workitem.Repo, id string, at time.Time) {
	t.Helper()
	th, err := threads.OverruleDecision(repo, id, threads.OverruleOptions{By: "alex", Answer: overruleAnswer, Notes: []string{overruleNote}}, at)
	if err != nil {
		t.Fatal(err)
	}
	if es := th.Entries(); es[len(es)-1].Overrule == nil || !th.Open() {
		t.Fatalf("the overrule left %s %s, with the last entry %+v", id, th.Status, es[len(es)-1])
	}
}

// decidedAndResolved opens a finding on the item on, which the delegate
// decides and the story's agent resolves, a second apart from at; it answers
// the thread's ID.
func decidedAndResolved(t *testing.T, repo *workitem.Repo, on string, at time.Time) string {
	t.Helper()
	th, err := threads.New(repo, threads.NewOptions{Title: "Where does " + on + " say it?", On: on, Author: "orchestrator", Text: "In the guide, or in the reference?", Now: at})
	if err != nil {
		t.Fatal(err)
	}
	delegateDecides(t, repo, th.ID, at.Add(time.Second))
	if th, err = threads.Resolve(repo, th.ID, "builder-"+on, "done as decided", at.Add(2*time.Second)); err != nil || th.Open() {
		t.Fatalf("the decided thread is not resolved: %+v, %v", th, err)
	}
	return th.ID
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

// sentBackOnDecision fails the test unless the story id is in in-progress,
// moved there last by flai with the reason that names the delegate, the thread,
// and the verdict, and no operator's name, and the thread is still open.
func (lab *agentLab) sentBackOnDecision(id, thread string) {
	lab.t.Helper()
	it := lab.storyNow(id)
	last := it.Transitions[len(it.Transitions)-1]
	if it.Status != workitem.InProgress || last.By != storygit.SentBackAuthor {
		lab.t.Fatalf("%s is %s, moved last by %s; want sent back to in-progress by flai", id, it.Status, last.By)
	}
	want := `the delegate decided ` + thread + ` in place of the operator: "` + verdictText + `"`
	if !strings.Contains(it.Body, ": moved to "+workitem.InProgress+": "+want+"\n") {
		lab.t.Errorf("%s's notes do not give the send back's reason %q:\n%s", id, want, it.Body)
	}
	if strings.Contains(it.Body, "alex") {
		lab.t.Errorf("%s's notes give the operator's name:\n%s", id, it.Body)
	}
	if b, ok := replySentBackOf(lab.repo.Flow(), it); !ok || b.thread != thread {
		lab.t.Errorf("the send back reads back as %+v, %v; want on %s", b, ok, thread)
	}
	if !lab.threadNow(thread).Open() {
		lab.t.Errorf("%s was resolved by the send back", thread)
	}
}

// sentBackOnOverrule fails the test unless the story id is in in-progress,
// moved there last by flai with the reason that names the operator, the thread,
// and the overrule, and quotes the first line of their answer and nothing of
// flai's, which the thread reads back from, and the thread is still open.
func (lab *agentLab) sentBackOnOverrule(id, thread string) {
	lab.t.Helper()
	it := lab.storyNow(id)
	last := it.Transitions[len(it.Transitions)-1]
	if it.Status != workitem.InProgress || last.By != storygit.SentBackAuthor {
		lab.t.Fatalf("%s is %s, moved last by %s; want sent back to in-progress by flai", id, it.Status, last.By)
	}
	want := `the operator alex overruled the delegate's decision on ` + thread + `: "No: leave the guide alone."`
	if !strings.Contains(it.Body, ": moved to "+workitem.InProgress+": "+want+"\n") {
		lab.t.Errorf("%s's notes do not give the send back's reason %q:\n%s", id, want, it.Body)
	}
	if strings.Contains(it.Body, overruleNote) || strings.Contains(it.Body, "Overrules:") {
		lab.t.Errorf("%s's notes quote flai's own paragraphs:\n%s", id, it.Body)
	}
	if b, ok := replySentBackOf(lab.repo.Flow(), it); !ok || b.thread != thread {
		lab.t.Errorf("the send back reads back as %+v, %v; want on %s", b, ok, thread)
	}
	if !lab.threadNow(thread).Open() {
		lab.t.Errorf("%s was resolved by the send back", thread)
	}
}

// S-1136 criterion 3, ADR-0433 §5: the delegate's decision on an open thread on
// a story in review sends it back to in-progress at the next look, as the
// operator's reply does, with a reason that names the delegate and not the
// operator; a second look does nothing more, and neither does one once the
// story is back in review.
func TestTheDelegatesDecisionOnAStoryInReviewSendsItBackOnce(t *testing.T) {
	lab := newAgentLab(t)
	lab.cfg.Enabled = false
	at := time.Now().Add(-time.Hour).UTC().Truncate(time.Second)
	id, _ := lab.inReviewSince("Sent back on a decision", at)
	th := lab.openFinding(id, at.Add(3*time.Minute))
	delegateDecides(t, lab.repo, th.ID, at.Add(4*time.Minute))
	ctx := context.Background()
	lab.l.look(ctx, false)
	lab.sentBackOnDecision(id, th.ID)
	if d, o := lab.logged("story sent back on the delegate's decision"), lab.logged("story sent back on the operator's reply"); d != 1 || o != 0 {
		t.Errorf("the send back was logged %d times as the delegate's and %d as the operator's, want once and none:\n%s", d, o, lab.logText())
	}
	moves := len(lab.storyNow(id).Transitions)
	lab.l.look(ctx, false)
	if got := lab.storyNow(id); len(got.Transitions) != moves {
		t.Errorf("a second look moved %s again: %s, %+v", id, got.Status, got.Transitions)
	}
	lab.moveAt(id, workitem.Review, time.Now().Add(time.Second))
	lab.l.look(ctx, false)
	if got := lab.storyNow(id); got.Status != workitem.Review {
		t.Errorf("%s, back in review after the decision, was sent back on it again: %s", id, got.Status)
	}
	if es := lab.threadNow(th.ID).Entries(); len(es) != 2 {
		t.Errorf("flai wrote on the thread of a send back it made: %+v", es)
	}
}

// S-1136 criterion 3: an entry by an author named delegate that flai did not
// write as a decision sends nothing back, and flai says nothing of it.
func TestAnUnmarkedDelegateEntrySendsNoStoryBack(t *testing.T) {
	lab := newAgentLab(t)
	at := time.Now().Add(-time.Hour).UTC().Truncate(time.Second)
	id, _ := lab.inReviewSince("Not decided", at)
	th := lab.openFinding(id, at.Add(3*time.Minute))
	delegateWrites(t, lab.repo, th.ID, at.Add(4*time.Minute))
	moves := len(lab.storyNow(id).Transitions)
	lab.l.sendBackOnReplies(lab.repo)
	if got := lab.storyNow(id); got.Status != workitem.Review || len(got.Transitions) != moves {
		t.Errorf("%s was moved to %s: %+v", id, got.Status, got.Transitions)
	}
	if es := lab.threadNow(th.ID).Entries(); len(es) != 2 {
		t.Errorf("flai wrote on the thread: %+v", es[2:])
	}
}

// refusedOnDecision is refusedOnce for the delegate's decision, whose note
// names no operator.
func (lab *agentLab) refusedOnDecision(id, thread, why string) {
	lab.t.Helper()
	lab.refusedOnce(id, thread, "the delegate's decision", "the delegate's decision", why)
	if es := lab.threadNow(thread).Entries(); strings.Contains(es[len(es)-1].Text, "alex") {
		lab.t.Errorf("flai's note names the operator: %+v", es[len(es)-1])
	}
}

// refusedOnce fails the test unless looks at the story id, in review, leave it
// there and have flai say why once on the thread, naming whose entry it was,
// and log it once as not sent back on on.
func (lab *agentLab) refusedOnce(id, thread, on, whose, why string) {
	lab.t.Helper()
	before := len(lab.threadNow(thread).Entries())
	for range 2 {
		lab.l.sendBackOnReplies(lab.repo)
	}
	if got := lab.storyNow(id); got.Status != workitem.Review {
		lab.t.Fatalf("%s was moved to %s", id, got.Status)
	}
	th := lab.threadNow(thread)
	es := th.Entries()
	if !th.Open() || len(es) != before+1 {
		lab.t.Fatalf("the thread after two looks: %s %+v", th.Status, es)
	}
	said := es[before]
	if !isRefusedText(said.Text) || said.Author != storygit.SentBackAuthor ||
		!strings.Contains(said.Text, "flai could not send "+id+" back from review to in-progress on "+whose+" here: ") || !strings.Contains(said.Text, why) {
		lab.t.Errorf("flai's note is %+v; want it to name %s and %q", said, whose, why)
	}
	if n := lab.logged("story not sent back on " + on); n != 1 {
		lab.t.Errorf("the refusal was logged %d times, want once:\n%s", n, lab.logText())
	}
}

// S-1136 criterion 3: flai sends no story blocked by hand back on a decision,
// says why on the thread once, and sends it back once the block is lifted.
func TestABlockedStoryIsNotSentBackOnADecisionAndItsThreadSaysWhyOnce(t *testing.T) {
	lab := newAgentLab(t)
	at := time.Now().Add(-time.Hour).UTC().Truncate(time.Second)
	id, _ := lab.inReviewSince("Blocked and decided", at)
	it := lab.storyNow(id)
	if err := workitem.BlockItem(it, "the CI runner", at.Add(3*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err := lab.repo.Save(it); err != nil {
		t.Fatal(err)
	}
	th := lab.openFinding(id, at.Add(4*time.Minute))
	delegateDecides(t, lab.repo, th.ID, at.Add(5*time.Minute))
	lab.refusedOnDecision(id, th.ID, id+" is blocked (the CI runner)")

	it = lab.storyNow(id)
	if err := workitem.UnblockItem(it, time.Now()); err != nil {
		t.Fatal(err)
	}
	if err := lab.repo.Save(it); err != nil {
		t.Fatal(err)
	}
	lab.l.sendBackOnReplies(lab.repo)
	lab.sentBackOnDecision(id, th.ID)
}

// onABoardThatRefuses writes the board of onTheLane with a rule on the send
// back out of review that refuses it while a task of the story is open.
func (lab *agentLab) onABoardThatRefuses() {
	lab.t.Helper()
	lab.onTheLane()
	file := filepath.Join(lab.root, filepath.FromSlash(workflow.Rel("design")))
	data, err := os.ReadFile(file)
	if err != nil {
		lab.t.Fatal(err)
	}
	const sendsBack = "{from: review, to: in-progress, effects: [send-back], rules: [reason-given, not-blocked, task-after]}"
	if !strings.Contains(string(data), sendsBack) {
		lab.t.Fatalf("the board has no transition %s", sendsBack)
	}
	stricter := strings.Replace(string(data), sendsBack, strings.Replace(sendsBack, "task-after", "children-closed", 1), 1)
	if err := os.WriteFile(file, []byte(stricter), 0o644); err != nil {
		lab.t.Fatal(err)
	}
	if err := lab.repo.ReloadFlow(); err != nil {
		lab.t.Fatal(err)
	}
}

// S-1136 criterion 3: a send back on a decision that a rule of the project's
// workflow refuses moves nothing, and flai writes the workflow's reason on the
// thread once.
func TestASendBackOnADecisionTheWorkflowRefusesSaysWhyOnce(t *testing.T) {
	lab := newAgentLab(t)
	lab.onABoardThatRefuses()
	at := time.Now().Add(-time.Hour).UTC().Truncate(time.Second)
	id, task := lab.inReviewSince("Its task is open", at)
	th := lab.openFinding(id, at.Add(3*time.Minute))
	delegateDecides(t, lab.repo, th.ID, at.Add(4*time.Minute))
	lab.refusedOnDecision(id, th.ID, task)
}

// S-1136, S-1140, ADR-0396 §4: the rework figures count a send back on the
// delegate's decision, and one on the operator's overrule of it, as one by hand,
// as they count one on the operator's reply.
func TestTheReworkFiguresCountADecisionsSendBackAsByHand(t *testing.T) {
	lab := newAgentLab(t)
	at := time.Now().Add(-time.Hour).UTC().Truncate(time.Second)
	replied, _ := lab.inReviewSince("Sent back on a reply", at)
	decided, _ := lab.inReviewSince("Sent back on a decision", at)
	lab.operatorReplies(lab.openFinding(replied, at.Add(3*time.Minute)).ID, at.Add(4*time.Minute))
	on := lab.openFinding(decided, at.Add(3*time.Minute))
	delegateDecides(t, lab.repo, on.ID, at.Add(4*time.Minute))
	overruled, _ := lab.inReviewSince("Sent back on an overrule", at)
	reversed := decidedAndResolved(t, lab.repo, overruled, at.Add(time.Minute))
	operatorOverrules(t, lab.repo, reversed, at.Add(4*time.Minute))
	lab.l.sendBackOnReplies(lab.repo)
	lab.sentBackOnDecision(decided, on.ID)
	lab.sentBackOnOverrule(overruled, reversed)
	items, err := lab.repo.List(true)
	if err != nil {
		t.Fatal(err)
	}
	found := map[string]metrics.SentBackCauses{}
	for _, it := range metrics.Compute(items, metrics.Options{Now: time.Now().Add(time.Minute), Since: 24 * time.Hour}).Items {
		if it.Rework != nil && it.Rework.SentBack != nil {
			found[it.ID] = *it.Rework.SentBack
		}
	}
	for _, id := range []string{replied, decided, overruled} {
		if got := found[id]; got.Total != 1 || got.Hand != 1 {
			t.Errorf("%s's send backs are counted as %+v, want one by hand", id, got)
		}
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
	if got, decided := b.replier(lab.repo); got != "alex" || decided {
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

// S-1138 criterion 4, ADR-0433 §§ 6, 7: a story in review stays there when the
// delegate leaves a thread on it, and when its decision leaves the operator an
// act; the operator's entry then sends it back, as their reply does.
func TestALeaveOrAnActSendsNoStoryBackUntilTheOperatorWrites(t *testing.T) {
	for name, waits := range map[string]func(*testing.T, *workitem.Repo, string, time.Time){"a leave": leavesForACredential, "an act": decidesWithAnAct} {
		t.Run(name, func(t *testing.T) {
			lab := newAgentLab(t)
			lab.cfg.Enabled = false
			at := time.Now().Add(-time.Hour).UTC().Truncate(time.Second)
			id, _ := lab.inReviewSince("Waits for the operator", at)
			th := lab.openFinding(id, at.Add(3*time.Minute))
			waits(t, lab.repo, th.ID, at.Add(4*time.Minute))
			ctx := context.Background()
			for range 2 {
				lab.l.look(ctx, false)
				if got := lab.storyNow(id); got.Status != workitem.Review {
					t.Fatalf("%s was moved to %s", id, got.Status)
				}
			}
			if es := lab.threadNow(th.ID).Entries(); len(es) != 2 {
				t.Errorf("flai wrote on the thread: %+v", es[2:])
			}
			lab.operatorReplies(th.ID, at.Add(5*time.Minute))
			lab.l.look(ctx, false)
			lab.sentBackOnReply(id, th.ID)
		})
	}
}

// ADR-0436: the resolve of a thread whose act waited sends a story in review
// back for the decision, and starts its agent once. The decision was made
// while the story was still in progress, so only the resolve is new.
func TestAResolveThatEndsTheWaitForAnActSendsTheStoryBack(t *testing.T) {
	for _, session := range []string{"", "earlier"} {
		t.Run("with the session "+strconv.Quote(session), func(t *testing.T) { resolvedActSendsBack(t, session) })
	}
}

// resolvedActSendsBack is that test for a story whose last run has session,
// or that has no run when it is empty.
func resolvedActSendsBack(t *testing.T, session string) {
	t.Helper()
	lab := newAgentLab(t)
	ctx := context.Background()
	lab.claudeStub()
	lab.cfg.AutoRestarts = 0
	lab.hold()
	at := time.Now().Add(-time.Hour).UTC().Truncate(time.Second)
	id, _ := lab.inReviewSince("The act is done in review", at)
	lab.setAgent(id, &manifest.Agent{Harness: harness.ClaudeCode})
	if session != "" {
		lab.l.dir.updateAgent(lab.root, func(s *AgentState) {
			s.put(&AgentRun{Story: id, Agent: "agent-" + id, Session: session, Started: at.Format(time.RFC3339), Ended: at.Add(2 * time.Minute).Format(time.RFC3339), Outcome: OutcomeWorked})
		})
	}
	th := lab.replyStartOpens(id, "orchestrator", at.Add(-3*time.Minute))
	decidesWithAnAct(t, lab.repo, th.ID, at.Add(-2*time.Minute))
	lab.l.look(ctx, false)
	if got := lab.storyNow(id); got.Status != workitem.Review {
		t.Fatalf("%s was moved to %s while the act waits", id, got.Status)
	}
	if _, err := threads.Resolve(lab.repo, th.ID, "alex", "", at.Add(5*time.Minute)); err != nil {
		t.Fatal(err)
	}
	lab.l.look(ctx, false)
	it := lab.storyNow(id)
	if want := ": moved to " + workitem.InProgress + ": " + sendback.DecisionReason(th.ID, verdictText) + "\n"; it.Status != workitem.InProgress || !strings.Contains(it.Body, want) {
		t.Fatalf("%s is %s, want it sent back with %q:\n%s", id, it.Status, want, it.Body)
	}
	waitFor(t, "it runs for the decision", func() bool { r := lab.run(id); return r != nil && r.live() && r.SentBack == th.ID })
	got := lab.replyStartGiven(id, th.ID)
	for _, want := range []string{"while it waited in review, the delegate decided thread " + th.ID + " on it, in place of the operator, and flai sent ", "back to in-progress for that decision.", "it is resolved, which says that the act the decision left the operator is done", "Then close out, and move " + id + " to review again."} {
		if !strings.Contains(strings.ToLower(got), strings.ToLower(strings.ReplaceAll(want, "it waited", waiting(session, id)))) {
			t.Errorf("the agent was given\n%s\nwithout %q", got, want)
		}
	}
	for _, not := range []string{"flai did not send", "awaiting you", "thread_resolve"} {
		if b, _, _ := strings.Cut(got, "move "+id+" to review again."); strings.Contains(b, not) {
			t.Errorf("the agent was given\n%s\nwith %q", got, not)
		}
	}
	lab.release(id)
	waitFor(t, "it ends", func() bool { return !lab.run(id).live() })
	started := lab.run(id).Started
	lab.l.look(ctx, false)
	if r := lab.run(id); r.live() || r.Started != started {
		t.Errorf("a second look started the agent again: %+v", r)
	}
}

// waiting is how a prompt says that the story id waited: a resumed session's
// names it.
func waiting(session, id string) string {
	if session == "" {
		return "it waited"
	}
	return id + " waited"
}

// ADR-0436, S-1061: the resolve of an act on a story blocked by hand sends it
// back only once the block is lifted. Until then flai says why on the thread
// once, which opens it again.
func TestABlockedStoryIsNotSentBackOnAResolvedActAndItsThreadSaysWhyOnce(t *testing.T) {
	lab := newAgentLab(t)
	at := time.Now().Add(-time.Hour).UTC().Truncate(time.Second)
	id, _ := lab.inReviewSince("Blocked and the act is done", at)
	it := lab.storyNow(id)
	if err := workitem.BlockItem(it, "the CI runner", at.Add(3*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err := lab.repo.Save(it); err != nil {
		t.Fatal(err)
	}
	th := lab.openFinding(id, at.Add(4*time.Minute))
	decidesWithAnAct(t, lab.repo, th.ID, at.Add(5*time.Minute))
	if _, err := threads.Resolve(lab.repo, th.ID, "alex", "", at.Add(6*time.Minute)); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		lab.l.sendBackOnReplies(lab.repo)
		if got := lab.storyNow(id); got.Status != workitem.Review {
			t.Fatalf("the blocked %s was moved to %s", id, got.Status)
		}
		es := lab.threadNow(th.ID).Entries()
		if len(es) != 4 || es[3].Author != storygit.SentBackAuthor || !strings.Contains(es[3].Text, "on the delegate's decision here: ") || !strings.Contains(es[3].Text, id+" is blocked (the CI runner)") {
			t.Fatalf("flai's note on the held send back: %+v", es)
		}
	}

	it = lab.storyNow(id)
	if err := workitem.UnblockItem(it, time.Now()); err != nil {
		t.Fatal(err)
	}
	if err := lab.repo.Save(it); err != nil {
		t.Fatal(err)
	}
	lab.l.sendBackOnReplies(lab.repo)
	lab.sentBackOnDecision(id, th.ID)
}

// S-1137, ADR-0433 §5: the delegate's waiver of every criterion a thread asks
// about leaves the story in review, since it asks nothing more of the work. One
// that leaves a criterion open sends the story back, in the delegate's name.
func TestTheDelegatesWaiverSendsAStoryBackOnlyWhenItLeavesACriterionOpen(t *testing.T) {
	for _, c := range []struct {
		name  string
		waive []int
		sent  bool
	}{
		{"in full", []int{2, 3}, false},
		{"in part", []int{2}, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			lab := newAgentLab(t)
			lab.cfg.Enabled = false
			at := time.Now().Add(-time.Hour).UTC().Truncate(time.Second)
			id, _ := lab.inReviewSince("Asks for a waiver", at)
			it := lab.storyNow(id)
			words := []string{"the docs say so", "seen by hand"}
			it.Body = strings.Replace(it.Body, "- [x] works\n", "- [x] works\n- [ ] "+words[0]+"\n- [ ] "+words[1]+"\n", 1)
			if err := lab.repo.Save(it); err != nil {
				t.Fatal(err)
			}
			th, err := threads.New(lab.repo, threads.NewOptions{Title: "Waive them?", On: id, Author: "builder-" + id, Text: "No button can carry them.", AskWaiver: []int{2, 3}, Now: at.Add(3 * time.Minute)})
			if err != nil {
				t.Fatal(err)
			}
			// as flai does, the waivers are written before the decision
			it = lab.storyNow(id)
			for _, n := range c.waive {
				it.Waivers = append(it.Waivers, workitem.Waiver{Criterion: words[n-2], Reason: "no button can carry it", By: threads.Delegate, At: at.Add(4 * time.Minute).Format(workitem.TimeFormat), Thread: th.ID})
			}
			if err := lab.repo.Save(it); err != nil {
				t.Fatal(err)
			}
			if _, err := threads.Decide(lab.repo, th.ID, threads.DecideOptions{Waive: c.waive, Verdict: verdictText, Reason: "No button can carry it."}, at.Add(4*time.Minute)); err != nil {
				t.Fatal(err)
			}
			moves := len(lab.storyNow(id).Transitions)
			for range 2 {
				lab.l.look(context.Background(), false)
			}
			if c.sent {
				lab.sentBackOnDecision(id, th.ID)
				return
			}
			if got := lab.storyNow(id); got.Status != workitem.Review || len(got.Transitions) != moves {
				t.Errorf("%s, its waiver granted in full, was moved to %s: %+v", id, got.Status, got.Transitions)
			}
			if es := lab.threadNow(th.ID).Entries(); len(es) != 2 {
				t.Errorf("flai wrote on the thread: %+v", es[2:])
			}
		})
	}
}

// ADR-0433 § 10: the operator's overrule of a decision sends a story blocked by
// hand back only once the block is lifted, and until then flai says why on the
// thread once.
func TestABlockedStoryIsNotSentBackOnAnOverruleAndItsThreadSaysWhyOnce(t *testing.T) {
	lab := newAgentLab(t)
	at := time.Now().Add(-time.Hour).UTC().Truncate(time.Second)
	id, _ := lab.inReviewSince("Blocked and overruled", at)
	on := decidedAndResolved(t, lab.repo, id, at.Add(time.Minute))
	it := lab.storyNow(id)
	if err := workitem.BlockItem(it, "the CI runner", at.Add(3*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err := lab.repo.Save(it); err != nil {
		t.Fatal(err)
	}
	operatorOverrules(t, lab.repo, on, at.Add(4*time.Minute))
	lab.refusedOnce(id, on, "the operator's overrule", "alex's overrule of the delegate's decision", id+" is blocked (the CI runner)")

	it = lab.storyNow(id)
	if err := workitem.UnblockItem(it, time.Now()); err != nil {
		t.Fatal(err)
	}
	if err := lab.repo.Save(it); err != nil {
		t.Fatal(err)
	}
	lab.l.sendBackOnReplies(lab.repo)
	lab.sentBackOnOverrule(id, on)
}

// ADR-0433 § 10: a send back on an overrule that a rule of the project's
// workflow refuses moves nothing, and flai writes the workflow's reason on the
// thread once.
func TestASendBackOnAnOverruleTheWorkflowRefusesSaysWhyOnce(t *testing.T) {
	lab := newAgentLab(t)
	lab.onABoardThatRefuses()
	at := time.Now().Add(-time.Hour).UTC().Truncate(time.Second)
	id, task := lab.inReviewSince("Its task is open still", at)
	on := decidedAndResolved(t, lab.repo, id, at.Add(time.Minute))
	operatorOverrules(t, lab.repo, on, at.Add(4*time.Minute))
	lab.refusedOnce(id, on, "the operator's overrule", "alex's overrule of the delegate's decision", task)
}

// ADR-0433 § 10: a story whose landing out of the validating lane began before
// the operator overruled a decision on it does not land while the overrule's
// thread is open, though the operator approved it: not where its state job
// still runs, nor where it waits for the main checkout, nor while a block by
// hand holds its send back. flai serve's look sends it back once nothing does.
func TestALandingThatBeganBeforeAnOverruleDoesNotLand(t *testing.T) {
	for _, c := range []struct {
		name  string
		lands func(lab *landLab, overrule func())
	}{
		{"its state job runs", func(lab *landLab, overrule func()) {
			var once sync.Once
			passes := passing(lab.verifyLab)
			lab.fake.answer = func(argv []string, out io.Writer) int {
				once.Do(overrule)
				return passes(argv, out)
			}
			lab.inLaneWithJob("alex", nil)
		}},
		{"it waits for the main checkout", func(lab *landLab, overrule func()) {
			lab.inLaneWithJob("alex", func() { lab.set(func() { lab.overwritten = []string{"docs/guide.md"} }) })
			overrule()
			lab.set(func() { lab.overwritten = nil })
			lab.lookOnce()
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			lab := newLandLab(t)
			on := decidedAndResolved(t, lab.repo, lab.story, time.Now().Add(-time.Hour))
			story := func() *workitem.Item {
				it, err := lab.repo.Get(lab.story)
				if err != nil {
					t.Fatal(err)
				}
				return it
			}
			c.lands(lab, func() {
				it := story()
				if err := workitem.BlockItem(it, "the CI runner", time.Now()); err != nil {
					t.Error(err)
				}
				if err := lab.repo.Save(it); err != nil {
					t.Error(err)
				}
				// after the second the story came to wait in
				if _, err := threads.OverruleDecision(lab.repo, on, threads.OverruleOptions{By: "alex", Answer: overruleAnswer}, time.Now().Add(2*time.Second)); err != nil {
					t.Error(err)
				}
			})
			o := lab.pass.o
			o.Now = func() time.Time { return time.Now().Add(3 * time.Second) } // after the overrule
			l := newLauncher(o, lab.pass.e)
			l.sendBackOnReplies(lab.repo)
			lab.lookOnce()
			if got := story(); got.Status != validatingLane || len(lab.landed()) != 0 {
				t.Fatalf("%s is %s after %d landings, with the overrule's thread open; want it in the lane, not landed:\n%s", lab.story, got.Status, len(lab.landed()), lab.logs.String())
			}
			if n := strings.Count(lab.logs.String(), "reason="+landReplied); n != 1 {
				t.Errorf("the landing's wait was logged %d times, want once:\n%s", n, lab.logs.String())
			}

			it := story()
			if err := workitem.UnblockItem(it, time.Now()); err != nil {
				t.Fatal(err)
			}
			if err := lab.repo.Save(it); err != nil {
				t.Fatal(err)
			}
			l.sendBackOnReplies(lab.repo)
			lab.lookOnce()
			if got := story(); got.Status != workitem.InProgress || len(lab.landed()) != 0 {
				t.Errorf("%s is %s after %d landings; want it sent back, not landed", lab.story, got.Status, len(lab.landed()))
			}
		})
	}
}
