package threads

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// answeredStory builds a story the operator alex owns, with a narrative and a
// task, another story, and threads on them, each step a minute after the
// last:
//
//   - TH-0001 replays TH-1620: the story's agent asks on the story, the
//     orchestrator recommends, the operator confirms, and the agent does its
//     work, writing nothing on the thread.
//   - TH-0002: the agent asks on the task and the operator answers.
//   - TH-0003: the agent asks on the narrative, the operator answers, and the
//     agent asks a further question.
//   - TH-0004: a planner asks on the story and the operator answers.
//   - TH-0005: the agent asks and the orchestrator's recommendation awaits
//     the operator.
//   - TH-0006: the agent asks and only a notice of flai's follows.
//   - TH-0007: the agent asks on the other story and the operator answers.
//   - TH-0008: the agent asks, the orchestrator recommends, and flai serve
//     confirms after confirm_after.
//   - TH-0009: the agent asks on the narrative and the operator answers.
func answeredStory(t *testing.T) (r *workitem.Repo, story *workitem.Item) {
	t.Helper()
	r = project(t)
	epic, err := r.Create(workitem.NewOptions{Type: workitem.Epic, Title: "E", Owner: "alex", Now: t0})
	if err != nil {
		t.Fatal(err)
	}
	story, _ = r.Create(workitem.NewOptions{Type: workitem.Story, Title: "S", Parent: epic.ID, Owner: "alex", Now: t0})
	task, _ := r.Create(workitem.NewOptions{Type: workitem.Task, Title: "T", Parent: story.ID, Owner: "alex", Now: t0})
	other, _ := r.Create(workitem.NewOptions{Type: workitem.Story, Title: "O", Parent: epic.ID, Owner: "alex", Now: t0})
	if _, err := r.OpenStream(story, workitem.StreamOptions{Agent: "claude", Now: t0}); err != nil {
		t.Fatal(err)
	}
	narrative, err := filepath.Rel(r.MainRoot, r.NarrativePath(story.ID))
	if err != nil {
		t.Fatal(err)
	}
	agent, planner := "agent-"+story.ID, "planner-"+story.ID
	at := t0
	next := func() time.Time { at = at.Add(time.Minute); return at }
	must := func(_ *Thread, err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	for _, o := range []NewOptions{
		{Title: "Which way", On: story.ID, Author: agent},
		{Title: "On the task", On: task.ID, Author: agent},
		{Title: "On the narrative", On: filepath.ToSlash(narrative), Author: agent},
		{Title: "The planner's", On: story.ID, Author: planner},
		{Title: "Pending", On: story.ID, Author: agent},
		{Title: "Only a notice", On: story.ID, Author: agent},
		{Title: "On the other story", On: other.ID, Author: agent},
		{Title: "Confirmed by timeout", On: story.ID, Author: agent},
	} {
		o.Text, o.Now = "Which way?", next()
		must(New(r, o))
	}
	must(ReplyWith(r, "TH-0001", "orchestrator", "This way.", next(), Marks{Recommendation: true}))
	must(Confirm(r, "TH-0001", "alex", next()))
	must(Reply(r, "TH-0002", "alex", "Yes.", next()))
	must(Reply(r, "TH-0003", "alex", "Yes.", next()))
	must(Reply(r, "TH-0003", agent, "And then?", next()))
	must(Reply(r, "TH-0004", "alex", "Yes.", next()))
	must(ReplyWith(r, "TH-0005", "orchestrator", "This way.", next(), Marks{Recommendation: true}))
	must(Reply(r, "TH-0006", "flai", "A notice.", next()))
	must(Reply(r, "TH-0007", "alex", "Yes.", next()))
	must(ReplyWith(r, "TH-0008", "orchestrator", "This way.", next(), Marks{Recommendation: true}))
	must(ConfirmByTimeout(r, "TH-0008", time.Hour, at.Add(2*time.Hour)))
	must(New(r, NewOptions{Title: "Answered on the narrative", On: filepath.ToSlash(narrative), Author: agent, Text: "Which way?", Now: next()}))
	must(Reply(r, "TH-0009", "alex", "Yes.", next()))
	if err := MirrorNarrative(r, story.ID); err != nil {
		t.Fatal(err)
	}
	return r, story
}

func answerIDs(list []Answer) string {
	var out []string
	for _, a := range list {
		out = append(out, a.Thread.ID)
	}
	return strings.Join(out, " ")
}

// threadFiles reads every thread file and the story's narrative, by path.
func threadFiles(t *testing.T, r *workitem.Repo, story string) map[string]string {
	t.Helper()
	out := map[string]string{r.NarrativePath(story): readFile(t, r.NarrativePath(story))}
	matches, err := filepath.Glob(filepath.Join(Dir(r), "TH-*.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range matches {
		out[m] = readFile(t, m)
	}
	return out
}

func sameFiles(t *testing.T, want, got map[string]string) {
	t.Helper()
	for path, w := range want {
		if g, ok := got[path]; !ok || g != w {
			t.Errorf("%s changed:\n--- want\n%s\n--- got\n%s", filepath.Base(path), w, g)
		}
	}
	if len(got) != len(want) {
		t.Errorf("got %d files, want %d", len(got), len(want))
	}
}

// S-1062: the threads the story's agent opened on the story, its task, or
// its narrative that someone else answered, or whose recommendation the
// operator or flai serve confirmed, are listed; one the agent wrote on since,
// a planner's, one awaiting the operator, one with only flai's notice since,
// and one on another story are not.
func TestAnsweredListsTheAgentsAnsweredThreadsOnTheStory(t *testing.T) {
	r, story := answeredStory(t)
	list, err := Answered(r, strings.Replace(story.ID, "-000", "-", 1), []string{"agent-" + story.ID})
	if err != nil {
		t.Fatal(err)
	}
	if got := answerIDs(list); got != "TH-0001 TH-0002 TH-0008 TH-0009" {
		t.Fatalf("Answered: got %q, want the confirmed, answered, confirmed-by-timeout, and narrative threads in ID order", got)
	}
	confirmed := list[0]
	if confirmed.Entry.Author != "alex" || !confirmed.Entry.Confirms() || confirmed.Recommendation == nil || confirmed.Recommendation.Author != "orchestrator" {
		t.Errorf("TH-0001's answer: got %+v, want alex's confirmation of the orchestrator's recommendation", confirmed)
	}
	if plain := list[1]; plain.Entry.Author != "alex" || plain.Recommendation != nil {
		t.Errorf("TH-0002's answer: got %+v, want alex's plain answer", plain)
	}
	if byTimeout := list[2]; !byTimeout.Entry.ConfirmsByTimeout() {
		t.Errorf("TH-0008's answer: got %+v, want flai serve's confirmation", byTimeout)
	}
	if got := confirmed.Describe(); got != "answered by alex's confirmation at 2026-09-17T21:10:00Z of the recommendation by orchestrator at 2026-09-17T21:09:00Z" {
		t.Errorf("Describe: got %q", got)
	}

	for _, agents := range [][]string{nil, {"someone-else"}} {
		if list, err := Answered(r, story.ID, agents); err != nil || len(list) != 0 {
			t.Errorf("Answered for %v: got %q, %v, want none", agents, answerIDs(list), err)
		}
	}
	// the planner's own thread is the planner's, when it is asked for
	if list, _ := Answered(r, story.ID, []string{"planner-" + story.ID}); answerIDs(list) != "TH-0004" {
		t.Errorf("Answered for the planner: got %q, want TH-0004", answerIDs(list))
	}
}

// The agent's names are agent-<ID> and who last moved the story to an active
// state, read from its transitions, unless that is the operator, a planner,
// the orchestrator, or flai.
func TestStoryAgentsNamesTheAgentThatStartedTheStory(t *testing.T) {
	r, story := answeredStory(t)
	if got := StoryAgents(r, story); !slices.Equal(got, []string{"agent-" + story.ID}) {
		t.Errorf("a story never started: got %v", got)
	}
	moves := func(steps ...string) []workitem.Transition {
		var out []workitem.Transition
		for i := 0; i < len(steps); i += 2 {
			out = append(out, workitem.Transition{To: steps[i], By: steps[i+1], At: t0.Format(workitem.TimeFormat)})
		}
		return out
	}
	for _, c := range []struct {
		name string
		tr   []workitem.Transition
		want []string
	}{
		{"started by system-flow, then in review", moves("ready", "orchestrator", "in-progress", "alex", "ready", "alex", "in-progress", "system-flow", "review", "system-flow"), []string{"agent-" + story.ID, "system-flow"}},
		{"started by its own agent", moves("ready", "orchestrator", "in-progress", "agent-"+story.ID), []string{"agent-" + story.ID}},
		{"started last by the operator", moves("in-progress", "system-flow", "ready", "alex", "in-progress", "alex"), []string{"agent-" + story.ID}},
		{"started by the orchestrator", moves("in-progress", "orchestrator"), []string{"agent-" + story.ID}},
		{"started by a planner", moves("in-progress", "planner-"+story.ID), []string{"agent-" + story.ID}},
		{"started by flai serve", moves("in-progress", TimeoutAuthor), []string{"agent-" + story.ID}},
		{"started by nobody named", moves("in-progress", " "), []string{"agent-" + story.ID}},
	} {
		it := *story
		it.Transitions = c.tr
		if got := StoryAgents(r, &it); !slices.Equal(got, c.want) {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
	short := *story
	short.ID = "S-004"
	short.Transitions = nil
	if got := StoryAgents(r, &short); !slices.Equal(got, []string{"agent-S-0004", "agent-S-004"}) {
		t.Errorf("a story kept under a three-digit ID: got %v", got)
	}
}

// TH-1620 replayed: at the move to review the answered threads are resolved,
// each with a reason naming its answer and the move, the narrative's mirror
// drops them, no other thread changes, and the undo puts every file back.
func TestResolveAnsweredResolvesEachAndUndoRestoresThem(t *testing.T) {
	r, story := answeredStory(t)
	list, err := Answered(r, story.ID, []string{"agent-" + story.ID})
	if err != nil {
		t.Fatal(err)
	}
	before := threadFiles(t, r, story.ID)
	cause := "resolved at " + story.ID + "'s move to review"
	got, undo, err := ResolveAnswered(r, list, "flai", cause+"\n", t0.Add(3*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(got, " ") != "TH-0001 TH-0002 TH-0008 TH-0009" {
		t.Fatalf("resolved: got %v", got)
	}
	th, err := Get(r, "TH-0001")
	if err != nil {
		t.Fatal(err)
	}
	es := th.Entries()
	want := "Resolved: answered by alex's confirmation at 2026-09-17T21:10:00Z of the recommendation by orchestrator at 2026-09-17T21:09:00Z and carried out; " + cause
	if th.Status != "resolved" || es[len(es)-1].Author != "flai" || es[len(es)-1].Text != want {
		t.Errorf("TH-0001: status %s, last entry %+v, want resolved with %q", th.Status, es[len(es)-1], want)
	}
	plain, _ := Get(r, "TH-0002")
	if pe := plain.Entries(); plain.Status != "resolved" || !strings.HasPrefix(pe[len(pe)-1].Text, "Resolved: answered by alex at 2026-09-17T21:11:00Z and carried out; ") {
		t.Errorf("TH-0002: status %s, last entry %q", plain.Status, pe[len(pe)-1].Text)
	}
	after := threadFiles(t, r, story.ID)
	for path, was := range before {
		changed := after[path] != was
		resolved := slices.ContainsFunc(got, func(id string) bool { return strings.HasPrefix(filepath.Base(path), id+"-") })
		if changed != (resolved || path == r.NarrativePath(story.ID)) {
			t.Errorf("%s: changed %v, want a change only to the resolved threads and the narrative", filepath.Base(path), changed)
		}
	}
	if mirror := after[r.NarrativePath(story.ID)]; strings.Contains(mirror, "TH-0001") || !strings.Contains(mirror, "TH-0003") {
		t.Errorf("the narrative's mirror should drop TH-0001 and keep TH-0003:\n%s", mirror)
	}

	if err := undo(); err != nil {
		t.Fatal(err)
	}
	sameFiles(t, before, threadFiles(t, r, story.ID))
	if list, _ := Answered(r, story.ID, []string{"agent-" + story.ID}); answerIDs(list) != "TH-0001 TH-0002 TH-0008 TH-0009" {
		t.Errorf("after the undo: got %q, want the four answered again", answerIDs(list))
	}
}

// A resolve that fails part way names the thread and leaves every thread and
// the narrative as they were, byte for byte.
func TestResolveAnsweredThatFailsLeavesEveryThreadAsItWas(t *testing.T) {
	r, story := answeredStory(t)
	list, err := Answered(r, story.ID, []string{"agent-" + story.ID})
	if err != nil {
		t.Fatal(err)
	}
	gone, err := Get(r, "TH-0002")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(gone.Path); err != nil {
		t.Fatal(err)
	}
	before := threadFiles(t, r, story.ID)
	got, undo, err := ResolveAnswered(r, list, "flai", "resolved at the move", t0.Add(3*time.Hour))
	if err == nil || !strings.Contains(err.Error(), "resolve TH-0002") || !strings.Contains(err.Error(), "no thread was resolved") {
		t.Fatalf("err: got %v, want one naming TH-0002 and saying no thread was resolved", err)
	}
	if got != nil || undo != nil {
		t.Errorf("a failed resolve answers no IDs and no undo: got %v, undo %v", got, undo != nil)
	}
	sameFiles(t, before, threadFiles(t, r, story.ID))
	th, _ := Get(r, "TH-0001")
	if th.Status != "answered" {
		t.Errorf("TH-0001 status %s, want answered as it was", th.Status)
	}
}

// Nothing to resolve resolves nothing, and its undo does nothing.
func TestResolveAnsweredOfNoneDoesNothing(t *testing.T) {
	r, story := answeredStory(t)
	before := threadFiles(t, r, story.ID)
	got, undo, err := ResolveAnswered(r, nil, "flai", "resolved at the move", t0.Add(3*time.Hour))
	if err != nil || len(got) != 0 {
		t.Fatalf("got %v, %v", got, err)
	}
	if err := undo(); err != nil {
		t.Fatal(err)
	}
	sameFiles(t, before, threadFiles(t, r, story.ID))
}

// ADR-0410 §2: a send back that asked for a new commit is resolved with a
// reason naming the move and the new commit, and the thread at the limit of
// the agent's restarts with one naming the move and the agent gone on.
func TestResolveAnsweredSaysWhatSettledASendBackAtANewCommitAndTheRestartLimit(t *testing.T) {
	r, story := answeredStory(t)
	id := story.ID
	open := func(title string) Answer {
		t.Helper()
		th, err := New(r, NewOptions{Title: title, On: id, Author: "flai serve", Text: "It failed.", Now: t0.Add(time.Hour)})
		if err != nil {
			t.Fatal(err)
		}
		return Answer{Thread: th, Entry: th.Entries()[0]}
	}
	check := open("Merge queue batch 1 fails with " + id + " at unit")
	check.SentBack, check.Head = true, "bbbbbbbbbbbb2222222222222222222222222222"
	limit := open(id + "'s agent ended 3 times with the story in progress; restart it when it should go on")
	limit.Restarted = true
	cause := "resolved at " + id + "'s move to review"
	if _, _, err := ResolveAnswered(r, []Answer{check, limit}, "agent-"+id, cause, t0.Add(2*time.Hour)); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ id, want string }{
		{check.Thread.ID, "Resolved: sent back by flai serve at 2026-09-17T22:00:00Z, and " + id + "'s agent moved " + id + " back to review with the fix at bbbbbbbbbbbb, a new commit; " + cause},
		{limit.Thread.ID, "Resolved: opened by flai serve at 2026-09-17T22:00:00Z on its agent's limit of automatic restarts, and an agent of " + id + " went on and moved " + id + " to review; " + cause},
	} {
		th, err := Get(r, c.id)
		if err != nil {
			t.Fatal(err)
		}
		es := th.Entries()
		if th.Open() || es[len(es)-1].Text != c.want {
			t.Errorf("%s: %s, last entry %q, want %q", c.id, th.Status, es[len(es)-1].Text, c.want)
		}
	}
}
