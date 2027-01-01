package inbox

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	ctxpack "github.com/bytepunx/system-flow/flai/internal/context"
	"github.com/bytepunx/system-flow/flai/internal/itemedit"
	"github.com/bytepunx/system-flow/flai/internal/messages"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workflow"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

var t0 = time.Date(2026, 9, 18, 9, 0, 0, 0, time.UTC)

type fixture struct {
	repo  *workitem.Repo
	epic  *workitem.Item
	story *workitem.Item // in progress, touching flai/internal/inbox
	clock time.Time
}

func setup(t *testing.T) *fixture {
	t.Helper()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "system-flow.yaml"), []byte("version: 1\nname: t\nkey: t\nlayout:\n  design: design\n  docs: docs\n  wip: wip\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, d := range []string{"design/system", "docs/users", "wip/kanban/epics", "wip/kanban/stories", "wip/kanban/tasks", "wip/agents", "wip/archive"} {
		if err := os.MkdirAll(filepath.Join(root, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	repo, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	f := &fixture{repo: repo, clock: t0.Add(time.Minute)}
	if f.epic, err = repo.Create(workitem.NewOptions{Type: workitem.Epic, Title: "Epic", Owner: "alex", Now: t0}); err != nil {
		t.Fatal(err)
	}
	f.story = f.storyIn(t, "Story", []string{"flai/internal/inbox"}, workitem.Ready, workitem.InProgress)
	return f
}

// storyIn creates a story with one criterion and moves it through states.
func (f *fixture) storyIn(t *testing.T, title string, touches []string, states ...string) *workitem.Item {
	t.Helper()
	s, err := f.repo.Create(workitem.NewOptions{Type: workitem.Story, Title: title, Parent: f.epic.ID, Owner: "alex", Touches: touches, Now: t0})
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(s.Path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(s.Path, []byte(strings.Replace(string(data), "## Acceptance criteria\n", "## Acceptance criteria\n- [ ] works\n", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	if s, err = f.repo.Get(s.ID); err != nil {
		t.Fatal(err)
	}
	for _, st := range states {
		if _, err := f.repo.Transition(s, st, "alex", "", t0); err != nil {
			t.Fatal(err)
		}
	}
	return s
}

func (f *fixture) read(t *testing.T, opt Options) Inbox {
	t.Helper()
	opt.Repo = f.repo
	opt.Now = func() time.Time { return f.clock }
	out, err := Read(context.Background(), opt)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func threadIDs(in Inbox) []string {
	var ids []string
	for _, th := range in.Threads {
		ids = append(ids, th.ID)
	}
	return ids
}

// newThread opens a thread on on by author.
func (f *fixture) newThread(t *testing.T, title, on, author, text string) *threads.Thread {
	t.Helper()
	th, err := threads.New(f.repo, threads.NewOptions{Title: title, On: on, Author: author, Text: text, Now: t0})
	if err != nil {
		t.Fatal(err)
	}
	return th
}

// reply adds an entry by author to the thread id, a recommendation when rec.
func (f *fixture) reply(t *testing.T, id, author, text string, rec bool) *threads.Thread {
	t.Helper()
	th, err := threads.ReplyWith(f.repo, id, author, text, t0.Add(time.Minute), threads.Marks{Recommendation: rec})
	if err != nil {
		t.Fatal(err)
	}
	return th
}

// ADR-0181: a thread on the agent's own story whose last entry is someone
// else's awaits the agent; its own question there awaits the operator, listed
// with Operator or All; a thread on another story that it takes no part in
// awaits it not at all, listed only with All; Story keeps the threads on that
// story.
func TestThreadsAwaitingTheAgent(t *testing.T) {
	f := setup(t)
	other := f.storyIn(t, "Other", []string{"docs/other"})
	asked := f.newThread(t, "Which way?", f.story.ID, "alex", "A or B?")
	mine := f.newThread(t, "May I?", f.story.ID, "claude", "Shall I?")
	elsewhere := f.newThread(t, "There?", other.ID, "alex", "And there?")

	in := f.read(t, Options{Agent: "claude", Own: f.story.ID})
	if in.Agent != "claude" || in.AwaitingYou != 1 || strings.Join(threadIDs(in), " ") != asked.ID {
		t.Errorf("awaiting claude: %d %v, want %s", in.AwaitingYou, threadIDs(in), asked.ID)
	}
	if in.Threads[0].Awaiting != "you" || in.Threads[0].LastBy != "alex" || in.Threads[0].Story != f.story.ID {
		t.Errorf("summary: %+v", in.Threads[0])
	}
	op := f.read(t, Options{Agent: "claude", Own: f.story.ID, Operator: true})
	if strings.Join(threadIDs(op), " ") != asked.ID+" "+mine.ID || op.AwaitingYou != 1 || op.Threads[1].Awaiting != "operator" {
		t.Errorf("operator lists claude's own question too, awaiting the operator, without all: %v, awaiting %d", threadIDs(op), op.AwaitingYou)
	}
	all := f.read(t, Options{Agent: "claude", Own: f.story.ID, All: true})
	if got := threadIDs(all); len(got) != 3 || all.AwaitingYou != 1 || all.Threads[2].Awaiting != "other" {
		t.Errorf("all lists the thread on another story too, awaiting another: %v, awaiting %d", got, all.AwaitingYou)
	}
	if none := f.read(t, Options{Agent: "claude"}); len(none.Threads) != 0 || none.AwaitingYou != 0 {
		t.Errorf("with no story of its own, claude takes part only in its question, which awaits the operator: %v", threadIDs(none))
	}
	if got := threadIDs(f.read(t, Options{Agent: "claude", Story: other.ID, Own: other.ID})); len(got) != 1 || got[0] != elsewhere.ID {
		t.Errorf("story keeps its own threads: %v", got)
	}
}

// ADR-0181: awaiting is "you" for a participant, on another story too, and on
// the agent's own story or a task of it; "operator" for an opener whose
// recommendation awaits the operator, and for a thread whose last entry is by
// none of the operator's names, the project's owner, the story's owner, or
// "designer" when neither is named; else "other".
func TestSummarizeAwaitingByTheRule(t *testing.T) {
	f := setup(t)
	f.repo.Manifest.Owner = "alex"
	bobs, err := f.repo.Create(workitem.NewOptions{Type: workitem.Story, Title: "Bob's", Parent: f.epic.ID, Owner: "bob", Now: t0})
	if err != nil {
		t.Fatal(err)
	}
	task, err := f.repo.Create(workitem.NewOptions{Type: workitem.Task, Title: "A task", Parent: f.story.ID, Owner: "alex", Now: t0})
	if err != nil {
		t.Fatal(err)
	}
	claude := Reader{Agent: "claude", Own: f.story.ID}
	awaiting := func(r Reader, th *threads.Thread) string {
		t.Helper()
		return Summarize(f.repo, r, th).Awaiting
	}

	// a participant on another story's thread is awaited when another wrote last
	there := f.newThread(t, "There?", bobs.ID, "claude", "May I?")
	if got := awaiting(claude, there); got != "operator" {
		t.Errorf("claude's own question on another story awaits the operator: %s", got)
	}
	there = f.reply(t, there.ID, "bob", "Yes.", false)
	if got := awaiting(claude, there); got != "you" {
		t.Errorf("a participant is awaited on another story's thread: %s", got)
	}
	if got := awaiting(Reader{Agent: "codex"}, there); got != "other" {
		t.Errorf("the story owner's name counts as the operator's: bob wrote last, so it awaits another: %s", got)
	}
	carol := f.reply(t, f.newThread(t, "Carol's", bobs.ID, "planner", "Q?").ID, "carol", "Hm.", false)
	if got := awaiting(Reader{Agent: "codex"}, carol); got != "operator" {
		t.Errorf("a thread whose last entry is by none of the operator's names awaits the operator: %s", got)
	}

	// the agent's own story and a task of it, in any zero padding
	onTask := f.newThread(t, "On the task", task.ID, "alex", "And this?")
	if got := awaiting(Reader{Agent: "claude", Own: strings.Replace(f.story.ID, "S-", "S-0", 1)}, onTask); got != "you" {
		t.Errorf("a thread on a task of the agent's own story awaits it: %s", got)
	}
	if got := awaiting(Reader{Agent: "claude"}, onTask); got != "other" {
		t.Errorf("without its own story claude takes no part in it, and alex wrote last: %s", got)
	}

	// ADR-0090: the opener's question with a recommendation pending awaits
	// the operator, who confirms it, and so does it for anyone else
	rec := f.newThread(t, "Which?", f.story.ID, "claude", "A or B?")
	rec = f.reply(t, rec.ID, "codex", "A, because.", true)
	if Summarize(f.repo, claude, rec).PendingRecommendation == nil {
		t.Fatal("the recommendation is pending")
	}
	if got := awaiting(claude, rec); got != "operator" {
		t.Errorf("an opener with a pending recommendation reads operator: %s", got)
	}
	if got := awaiting(Reader{Agent: "alex"}, rec); got != "operator" {
		t.Errorf("a pending recommendation awaits the operator: %s", got)
	}

	// with no owner named anywhere the operator is "designer"
	f.repo.Manifest.Owner = ""
	onPath := f.newThread(t, "On a path", "design/system", "designer", "Look here.")
	if got := awaiting(claude, onPath); got != "other" {
		t.Errorf("with no owner named, designer is the operator: %s", got)
	}
	onPath = f.reply(t, onPath.ID, "planner", "Looked.", false)
	if got := awaiting(claude, onPath); got != "operator" {
		t.Errorf("with no owner named, a planner's last entry awaits the operator: %s", got)
	}
	if got := awaiting(Reader{Agent: "planner"}, onPath); got != "operator" {
		t.Errorf("the planner wrote last, so it awaits the operator, not the planner: %s", got)
	}
}

// ADR-0181 reproduces the measurement of 2026-10-20: a new story's agent read
// 31 threads awaiting it, none on its story, all planners' questions, the
// orchestrator's escalations, and flai serve's notices awaiting the operator.
// Its inbox, story-scoped or not, lists none and counts none, while the
// orchestrator's role lists them all, and a thread on the agent's story or a
// task of it whose last entry is the operator's awaits the agent.
func TestTheOperatorsThreadsDoNotAwaitAStorysAgent(t *testing.T) {
	f := setup(t)
	f.repo.Manifest.Owner = "alex"
	other := f.storyIn(t, "Other", []string{"docs/other"})
	agent := "agent-" + f.story.ID
	authors := []string{"planner-" + other.ID, "orchestrator", "flai"}
	for i := range 31 {
		on := []string{other.ID, f.epic.ID, "design/system"}[i%3]
		th := f.newThread(t, fmt.Sprintf("Question %d", i), on, authors[i%3], "Operator, which way?")
		if i%5 == 0 {
			f.reply(t, th.ID, "alex", "Tell me more.", false)
			f.reply(t, th.ID, authors[i%3], "Here is more.", false)
		}
	}

	scoped := Options{Agent: agent, Story: f.story.ID, Own: f.story.ID}
	unscoped := Options{Agent: agent, Own: f.story.ID}
	for name, opt := range map[string]Options{"story-scoped": scoped, "unscoped": unscoped} {
		in := f.read(t, opt)
		if len(in.Threads) != 0 || in.AwaitingYou != 0 || in.ThreadsOmitted != 0 {
			t.Errorf("the %s inbox lists and counts none of the operator's threads: %d listed, awaiting %d, omitted %d", name, len(in.Threads), in.AwaitingYou, in.ThreadsOmitted)
		}
	}
	orch := f.read(t, Options{Agent: "orchestrator", Operator: true})
	if len(orch.Threads) != 31 {
		t.Fatalf("the orchestrator's role lists the 31 threads awaiting the operator: %d", len(orch.Threads))
	}
	for _, th := range orch.Threads {
		if th.Awaiting != "operator" {
			t.Errorf("%s awaits the operator, as the orchestrator reads it: %s", th.ID, th.Awaiting)
		}
	}

	task, err := f.repo.Create(workitem.NewOptions{Type: workitem.Task, Title: "A task", Parent: f.story.ID, Owner: "alex", Now: t0})
	if err != nil {
		t.Fatal(err)
	}
	onStory := f.newThread(t, "Which way here?", f.story.ID, "alex", "A or B?")
	onTask := f.reply(t, f.newThread(t, "And on the task?", task.ID, "planner-"+f.story.ID, "Split it?").ID, "alex", "Yes, split it.", false)
	for name, opt := range map[string]Options{"story-scoped": scoped, "unscoped": unscoped} {
		in := f.read(t, opt)
		if strings.Join(threadIDs(in), " ") != onStory.ID+" "+onTask.ID || in.AwaitingYou != 2 || in.ThreadsOmitted != 0 {
			t.Errorf("the %s inbox lists the story's two threads, awaiting the agent: %v, awaiting %d, omitted %d", name, threadIDs(in), in.AwaitingYou, in.ThreadsOmitted)
			continue
		}
		for _, th := range in.Threads {
			if th.Awaiting != "you" || th.LastBy != "alex" || th.Story != f.story.ID {
				t.Errorf("%s awaits the agent on its story: %+v", th.ID, th)
			}
		}
	}
}

// ADR-0407 § 6, I-0515: a pending recommendation on a planner's thread on the
// agent's story awaits the operator, not the story's agent, though the agent
// took part in it; a participant that is not the story's agent is still
// awaited, as ADR-0181 says; and once the recommendation is answered, the
// thread awaits the story's agent again.
func TestAPendingRecommendationOnAPlannersThreadOnTheStoryAwaitsTheOperator(t *testing.T) {
	f := setup(t)
	f.repo.Manifest.Owner = "alex"
	agent := "agent-" + f.story.ID
	th := f.newThread(t, "Split it?", f.story.ID, "planner-"+f.story.ID, "Split the story?")
	f.reply(t, th.ID, agent, "Waiting on the operator.", false)
	f.reply(t, th.ID, "codex", "I would split it.", false)
	th = f.reply(t, th.ID, "orchestrator", "Split it, because.", true)
	if th.PendingRecommendation() == nil {
		t.Fatal("the recommendation is pending")
	}

	in := f.read(t, Options{Agent: agent, Own: f.story.ID})
	if len(in.Threads) != 0 || in.AwaitingYou != 0 {
		t.Errorf("the pending recommendation does not await the story's agent: %v, awaiting %d", threadIDs(in), in.AwaitingYou)
	}
	op := f.read(t, Options{Agent: agent, Own: f.story.ID, Operator: true})
	if len(op.Threads) != 1 || op.Threads[0].Awaiting != "operator" {
		t.Errorf("it awaits the operator: %+v", op.Threads)
	}
	if got := Summarize(f.repo, Reader{Agent: "codex"}, th).Awaiting; got != "you" {
		t.Errorf("a participant that is not the story's agent is still awaited: %s", got)
	}

	th = f.reply(t, th.ID, "alex", "No, keep it whole.", false)
	if got := Summarize(f.repo, Reader{Agent: agent, Own: f.story.ID}, th).Awaiting; got != "you" {
		t.Errorf("the operator's answer awaits the story's agent: %s", got)
	}
}

// decideAt decides the thread id as the delegate at at, with an answer of its
// own, which overrules the recommendation pending on it if there is one.
func (f *fixture) decideAt(t *testing.T, id string, at time.Time) *threads.Thread {
	t.Helper()
	th, err := threads.Decide(f.repo, id, threads.DecideOptions{Answer: "That way.", Verdict: "That way, for now.", Classes: []string{"routine"}, Reason: "It is easier to undo."}, at)
	if err != nil {
		t.Fatal(err)
	}
	return th
}

// S-1136 criterion 3, ADR-0433 §5: a thread the delegate decided, with a
// recommendation pending or with none, on a story or on a document, awaits
// the agent that asked, which is told to resolve it, and not the operator; and
// it awaits the operator again once that agent asks again.
func TestADecidedThreadAwaitsTheAgentThatAskedAndNotTheOperator(t *testing.T) {
	for _, on := range []string{"story", "document"} {
		for _, recommended := range []bool{false, true} {
			t.Run(fmt.Sprintf("on a %s, recommended %t", on, recommended), func(t *testing.T) {
				f := setup(t)
				f.repo.Manifest.Owner = "alex"
				asker := Options{Agent: "agent-" + f.story.ID, Own: f.story.ID}
				operators := Options{Agent: "orchestrator", Operator: true}
				anchor := f.story.ID
				if on == "document" {
					anchor = "design/system"
				}
				awaiting := func(opt Options) string {
					t.Helper()
					in := f.read(t, opt)
					if len(in.Threads) == 0 {
						return "nobody"
					}
					return in.Threads[0].Awaiting
				}
				th := f.openAt(t, "Which way?", anchor, asker.Agent, t0)
				if recommended {
					f.recommendAt(t, th.ID, "codex", t0.Add(time.Minute))
				}
				if got := awaiting(operators); got != "operator" {
					t.Fatalf("the question awaits the operator before the decision: %s", got)
				}

				f.decideAt(t, th.ID, t0.Add(2*time.Minute))
				if got := awaiting(operators); got != "nobody" {
					t.Errorf("the decided thread is listed in the orchestrator's role, awaiting %s", got)
				}
				if got := awaiting(asker); got != "you" {
					t.Errorf("the decided thread awaits the agent that asked: %s", got)
				}
				if got := Summarize(f.repo, Reader{Agent: "claude"}, mustThread(t, f, th.ID)); got.Awaiting != "other" || got.LastBy != threads.Delegate || got.PendingRecommendation != nil {
					t.Errorf("to an agent with no part in it the decided thread awaits another: %+v", got)
				}
				if got := Summarize(f.repo, Reader{Agent: threads.Delegate}, mustThread(t, f, th.ID)).Awaiting; got != "other" {
					t.Errorf("the delegate's own decision awaits another than it: %s", got)
				}
				if on == "story" {
					if a := f.read(t, asker).Answered; len(a) != 1 || !strings.HasPrefix(a[0].Line, th.ID+" is decided by delegate for the operator at 2026-09-18T09:02:00Z") {
						t.Errorf("the agent is told to resolve it once carried out: %+v", a)
					}
				}

				f.replyAt(t, th.ID, asker.Agent, t0.Add(3*time.Minute))
				if got := awaiting(operators); got != "operator" {
					t.Errorf("the agent asked again, which awaits the operator: %s", got)
				}
				if got := awaiting(asker); got != "nobody" {
					t.Errorf("the agent's own question does not await it: %s", got)
				}
			})
		}
	}
}

// ADR-0181, ADR-0433 §5: the orchestrator whose recommendation the delegate
// decided on takes part in the thread, so that the decision awaits it as the
// operator's answer does, and no longer as the operator's.
func TestADecisionOnTheOrchestratorsRecommendationAwaitsNoOperator(t *testing.T) {
	f := setup(t)
	f.repo.Manifest.Owner = "alex"
	answered := f.openAt(t, "Which way?", f.story.ID, "agent-"+f.story.ID, t0)
	decided := f.openAt(t, "And then?", f.story.ID, "agent-"+f.story.ID, t0)
	for _, id := range []string{answered.ID, decided.ID} {
		f.recommendAt(t, id, "orchestrator", t0.Add(time.Minute))
	}
	f.replyAt(t, answered.ID, "alex", t0.Add(2*time.Minute))
	f.decideAt(t, decided.ID, t0.Add(2*time.Minute))
	orch := Reader{Agent: "orchestrator"}
	byOperator := Summarize(f.repo, orch, mustThread(t, f, answered.ID)).Awaiting
	byDelegate := Summarize(f.repo, orch, mustThread(t, f, decided.ID)).Awaiting
	if byOperator != "you" || byDelegate != byOperator {
		t.Errorf("the operator's answer awaits %q and the delegate's %q, want you for both", byOperator, byDelegate)
	}
}

// S-1136 criterion 3: an entry by an author named delegate that flai did not
// write as a decision leaves a thread awaiting whom it did, whoever reads it.
func TestAnUnmarkedEntryByDelegateLeavesWhomAThreadAwaits(t *testing.T) {
	agent := "agent-S-0001"
	for name, before := range map[string]func(f *fixture, t *testing.T, id string){
		"a question":               func(*fixture, *testing.T, string) {},
		"a recommendation pending": func(f *fixture, t *testing.T, id string) { f.recommendAt(t, id, "codex", t0.Add(time.Minute)) },
		"the operator's answer":    func(f *fixture, t *testing.T, id string) { f.replyAt(t, id, "alex", t0.Add(time.Minute)) },
		"a decision":               func(f *fixture, t *testing.T, id string) { f.decideAt(t, id, t0.Add(time.Minute)) },
	} {
		for _, on := range []string{"story", "document"} {
			t.Run(name+" on a "+on, func(t *testing.T) {
				f := setup(t)
				f.repo.Manifest.Owner = "alex"
				anchor := "design/system"
				if on == "story" {
					anchor = f.story.ID
				}
				th := f.openAt(t, "Which way?", anchor, agent, t0)
				before(f, t, th.ID)
				readers := []Reader{{Agent: agent, Own: f.story.ID}, {Agent: "orchestrator"}, {Agent: "codex"}}
				was := map[string]string{}
				for _, r := range readers {
					was[r.Agent] = Summarize(f.repo, r, mustThread(t, f, th.ID)).Awaiting
				}
				f.replyAt(t, th.ID, threads.Delegate, t0.Add(2*time.Minute))
				for _, r := range readers {
					got := Summarize(f.repo, r, mustThread(t, f, th.ID))
					if got.Awaiting != was[r.Agent] || got.LastBy != threads.Delegate {
						t.Errorf("to %s it awaited %s, and now %s, with the last entry by %s", r.Agent, was[r.Agent], got.Awaiting, got.LastBy)
					}
				}
				if got := Summarize(f.repo, Reader{Agent: threads.Delegate}, mustThread(t, f, th.ID)).Awaiting; got == "you" {
					t.Error("the delegate's own entry makes the thread await the delegate")
				}
			})
		}
	}
}

// On a thread the delegate opened, its later entry is the opener asking
// again, which awaits the operator as any opener's does.
func TestTheDelegatesOwnQuestionAwaitsTheOperatorEachTimeItAsks(t *testing.T) {
	f := setup(t)
	f.repo.Manifest.Owner = "alex"
	th := f.openAt(t, "Which way?", "design/system", threads.Delegate, t0)
	f.replyAt(t, th.ID, "alex", t0.Add(time.Minute))
	orch := Reader{Agent: "orchestrator"}
	if got := Summarize(f.repo, orch, mustThread(t, f, th.ID)).Awaiting; got != "other" {
		t.Fatalf("the operator answered the delegate: %s", got)
	}
	f.replyAt(t, th.ID, threads.Delegate, t0.Add(2*time.Minute))
	if got := Summarize(f.repo, orch, mustThread(t, f, th.ID)).Awaiting; got != "operator" {
		t.Errorf("the delegate asked again: %s", got)
	}
}

// leaves are the three reasons the delegate leaves a thread for.
var leaves = map[string]threads.LeaveOptions{
	"a credential":       {Credential: "A token that pushes images."},
	"about the delegate": {Reason: "It asks to widen my role file."},
	"its class":          {Classes: []string{"host"}, Reason: "It installs a package."},
}

// hostOff turns off the class of decision host in the project's manifest.
func (f *fixture) hostOff(t *testing.T) {
	t.Helper()
	path := filepath.Join(f.repo.MainRoot, "system-flow.yaml")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, append(data, "roles:\n  delegate:\n    permissions:\n      host: false\n"...), 0o644); err != nil {
		t.Fatal(err)
	}
}

// leaveAt leaves the thread id to the operator as the delegate at at.
func (f *fixture) leaveAt(t *testing.T, id string, opt threads.LeaveOptions, at time.Time) {
	t.Helper()
	if _, err := threads.LeaveToOperator(f.repo, id, opt, at); err != nil {
		t.Fatal(err)
	}
}

const purchase = "Buy the second host,\nand tell us its name."

// decideWithActAt decides the thread id as the delegate at at, leaving the
// operator purchase to carry out.
func (f *fixture) decideWithActAt(t *testing.T, id string, at time.Time) {
	t.Helper()
	if _, err := threads.Decide(f.repo, id, threads.DecideOptions{Answer: "A second host.", Act: purchase, Verdict: "A second host.", Classes: []string{"routine"}, Reason: "One is full."}, at); err != nil {
		t.Fatal(err)
	}
}

// ADR-0433 §§ 2, 6, 7: a thread the delegate left, for each of its reasons,
// with a recommendation pending or with none, on a story or on a document,
// awaits the operator as it did, and the agent that asked is not told that it
// is answered; nor does any of it change once the story cannot be read.
func TestAThreadTheDelegateLeftAwaitsTheOperatorAsItDid(t *testing.T) {
	for reason, opt := range leaves {
		for _, on := range []string{"story", "document"} {
			for _, recommended := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s, on a %s, recommended %t", reason, on, recommended), func(t *testing.T) {
					f := setup(t)
					f.repo.Manifest.Owner = "alex"
					f.hostOff(t)
					asker := Options{Agent: "agent-" + f.story.ID, Own: f.story.ID}
					anchor := f.story.ID
					if on == "document" {
						anchor = "design/system"
					}
					th := f.openAt(t, "Which way?", anchor, asker.Agent, t0)
					if recommended {
						f.recommendAt(t, th.ID, "codex", t0.Add(time.Minute))
					}
					f.leaveAt(t, th.ID, opt, t0.Add(2*time.Minute))
					check := func(when string) {
						t.Helper()
						for _, r := range []Reader{{Agent: asker.Agent, Own: f.story.ID}, {Agent: "orchestrator"}, {Agent: "codex"}, {Agent: threads.Delegate}} {
							got := Summarize(f.repo, r, mustThread(t, f, th.ID))
							if got.Awaiting != "operator" || got.Act != "" || got.LastBy != threads.Delegate || (got.PendingRecommendation != nil) != recommended {
								t.Errorf("%s, to %s: %+v", when, r.Agent, got)
							}
						}
					}
					check("left")
					if in := f.read(t, asker); len(in.Threads) != 0 || in.AwaitingYou != 0 || len(in.Answered) != 0 {
						t.Errorf("the agent that asked is told of the thread: %+v, answered %+v", in.Threads, in.Answered)
					}
					if in := f.read(t, Options{Agent: "orchestrator", Operator: true}); !slices.Equal(threadIDs(in), []string{th.ID}) {
						t.Errorf("the threads awaiting the operator: %v", threadIDs(in))
					}

					if err := os.Remove(f.story.Path); err != nil {
						t.Fatal(err)
					}
					check("with no story to read")
				})
			}
		}
	}
}

// ADR-0433 § 7: while the act of a decision waits, the thread awaits the
// operator and nobody else, whoever reads it and whoever writes there, and the
// inbox gives the act; once the operator writes, it awaits the agent that
// asked, with no act.
func TestADecisionWhoseActWaitsAwaitsTheOperatorWithTheAct(t *testing.T) {
	for _, on := range []string{"story", "document"} {
		for _, recommended := range []bool{false, true} {
			t.Run(fmt.Sprintf("on a %s, recommended %t", on, recommended), func(t *testing.T) {
				f := setup(t)
				f.repo.Manifest.Owner = "alex"
				asker := Options{Agent: "agent-" + f.story.ID, Own: f.story.ID}
				operators := Options{Agent: "orchestrator", Operator: true}
				anchor := f.story.ID
				if on == "document" {
					anchor = "design/system"
				}
				th := f.openAt(t, "Which way?", anchor, asker.Agent, t0)
				if recommended {
					f.recommendAt(t, th.ID, "orchestrator", t0.Add(time.Minute))
				}
				f.decideWithActAt(t, th.ID, t0.Add(2*time.Minute))
				waits := func(when string) {
					t.Helper()
					for _, r := range []Reader{{Agent: asker.Agent, Own: f.story.ID}, {Agent: "orchestrator"}, {Agent: "codex"}, {Agent: threads.Delegate}} {
						if got := Summarize(f.repo, r, mustThread(t, f, th.ID)); got.Awaiting != "operator" || got.Act != purchase {
							t.Errorf("%s, to %s: awaiting %s, act %q", when, r.Agent, got.Awaiting, got.Act)
						}
					}
					if in := f.read(t, asker); len(in.Threads) != 0 || in.AwaitingYou != 0 || len(in.Answered) != 0 {
						t.Errorf("%s: the agent that asked is told of the thread: %+v, answered %+v", when, in.Threads, in.Answered)
					}
					if in := f.read(t, operators); len(in.Threads) != 1 || in.Threads[0].Act != purchase || in.AwaitingYou != 0 {
						t.Errorf("%s: the threads awaiting the operator: %+v", when, in.Threads)
					}
				}
				waits("decided")
				f.replyAt(t, th.ID, "codex", t0.Add(3*time.Minute))
				waits("after another agent wrote")
				f.recommendAt(t, th.ID, "codex", t0.Add(4*time.Minute))
				waits("after another agent recommended")

				f.replyAt(t, th.ID, "alex", t0.Add(5*time.Minute))
				if in := f.read(t, asker); len(in.Threads) != 1 || in.Threads[0].Awaiting != "you" || in.Threads[0].Act != "" || len(in.Answered) != map[string]int{"story": 1, "document": 0}[on] {
					t.Errorf("the operator wrote, which answers the agent: %+v, answered %+v", in.Threads, in.Answered)
				}
				if got := Summarize(f.repo, Reader{Agent: "claude"}, mustThread(t, f, th.ID)); got.Awaiting != "other" {
					t.Errorf("the operator wrote, and the thread still awaits them: %+v", got)
				}
			})
		}
	}
}

// ADR-0433 § 7: an act waits on a thread whose story cannot be read too, and
// the operator who resolves the thread without a word takes it, with its act,
// out of every inbox.
func TestAnActWaitsWithNoStoryToReadAndNotOnAResolvedThread(t *testing.T) {
	f := setup(t)
	f.repo.Manifest.Owner = "alex"
	asker := Reader{Agent: "agent-" + f.story.ID, Own: f.story.ID}
	th := f.openAt(t, "Which way?", f.story.ID, asker.Agent, t0)
	f.decideWithActAt(t, th.ID, t0.Add(time.Minute))
	resolved := f.openAt(t, "And then?", f.story.ID, asker.Agent, t0)
	f.decideWithActAt(t, resolved.ID, t0.Add(time.Minute))
	if _, err := threads.Resolve(f.repo, resolved.ID, "alex", "", t0.Add(2*time.Minute)); err != nil {
		t.Fatal(err)
	}
	for _, opt := range []Options{{Agent: asker.Agent, Own: asker.Own, All: true}, {Agent: "orchestrator", Operator: true}} {
		if in := f.read(t, opt); !slices.Equal(threadIDs(in), []string{th.ID}) || len(in.Answered) != 0 {
			t.Errorf("%s's inbox lists %v, answered %+v, want %s alone", opt.Agent, threadIDs(in), in.Answered, th.ID)
		}
	}
	if err := os.Remove(f.story.Path); err != nil {
		t.Fatal(err)
	}
	if got := Summarize(f.repo, asker, mustThread(t, f, th.ID)); got.Awaiting != "operator" || got.Act != purchase {
		t.Errorf("with no story to read: awaiting %s, act %q", got.Awaiting, got.Act)
	}
}

// Ready stories come in the board's pull order, a held one keeping its place
// with why it is held.
func TestReadyStoriesInPullOrderWithAHeldOne(t *testing.T) {
	f := setup(t)
	held := f.storyIn(t, "Overlaps", []string{"flai/internal/inbox/inbox.go"}, workitem.Ready)
	clear := f.storyIn(t, "Clear", []string{"docs/clear"}, workitem.Ready)
	board, err := f.repo.LoadBoard()
	if err != nil {
		t.Fatal(err)
	}
	board.Order = []string{clear.ID, held.ID}
	if err := board.Save("2026-09-18"); err != nil {
		t.Fatal(err)
	}

	in := f.read(t, Options{Agent: "claude"})
	if len(in.Ready) != 2 || in.Ready[0].ID != clear.ID || in.Ready[1].ID != held.ID {
		t.Fatalf("ready in pull order: %+v", in.Ready)
	}
	if in.Ready[0].Held != nil || in.Ready[1].Held == nil || !strings.Contains(in.Ready[1].Held.Reason, f.story.ID) {
		t.Errorf("the overlapping story is held by %s: %+v, %+v", f.story.ID, in.Ready[0].Held, in.Ready[1].Held)
	}
	if !in.CanPull || in.PullHold != "" {
		t.Errorf("no limit is full: can_pull %v, pull_hold %q", in.CanPull, in.PullHold)
	}
}

// A change is reported once: a second reader of the same agent's inbox, here
// the changes alone as wait_for_events reads them, does not report it again,
// while another agent's cursor is its own.
func TestAChangeIsReportedOnceAcrossCalls(t *testing.T) {
	f := setup(t)
	f.read(t, Options{Agent: "claude"}) // the first look sets the cursor

	f.clock = t0.Add(10 * time.Minute)
	moved := f.storyIn(t, "Moved", []string{"docs/moved"})
	if _, err := f.repo.Transition(moved, workitem.Ready, "alex", "", t0.Add(5*time.Minute)); err != nil {
		t.Fatal(err)
	}
	first := f.read(t, Options{Agent: "claude"})
	if len(first.Changes) != 1 || first.Changes[0].ID != moved.ID || first.Changes[0].Summary != moved.ID+" Moved moved to ready by alex" {
		t.Fatalf("the move is reported: %+v", first.Changes)
	}

	items, err := f.repo.List(true)
	if err != nil {
		t.Fatal(err)
	}
	again, omitted, err := CatchUp(f.repo, Reader{Agent: "claude"}, "", false, f.clock, items)
	if err != nil {
		t.Fatal(err)
	}
	if len(again) != 0 || omitted != 0 {
		t.Errorf("a change already reported is not reported again: %+v, %d omitted", again, omitted)
	}
	if other := f.read(t, Options{Agent: "codex"}); len(other.Changes) == 0 {
		t.Error("another agent's cursor is its own: it hears of the move")
	}
}

// inboxOtherWorkflow is a board unlike the baseline: review is renamed
// acceptance-review, keeping review as its alias, and testing, of kind
// active, sits between in-progress and it (ADR-0301 §6).
const inboxOtherWorkflow = `---
title: Board
updated: 2026-11-14
status: active
states:
  - {name: backlog, kind: queue, initial: true, order: true}
  - {name: ready, kind: queue, order: true, limit: true}
  - {name: in-progress, kind: active, limit: true}
  - {name: testing, kind: active, limit: true}
  - {name: acceptance-review, kind: waiting, limit: true, aliases: [review]}
  - {name: done, kind: accepted}
  - {name: cancelled, kind: cancelled}
transitions:
  - {from: backlog, to: ready, effects: [commit]}
  - {from: ready, to: in-progress, effects: [pull]}
  - {from: in-progress, to: testing}
  - {from: testing, to: acceptance-review}
  - {from: acceptance-review, to: done, types: [epic, story], by: [acceptance], effects: [accept]}
  - {from: acceptance-review, to: done, types: [task]}
  - {from: in-progress, to: done, types: [task]}
  - {from: acceptance-review, to: in-progress, effects: [send-back]}
  - {from: in-progress, to: ready}
  - {from: ready, to: backlog}
  - {from: [backlog, ready, in-progress, testing], to: cancelled, effects: [cancel]}
  - {from: acceptance-review, to: cancelled, by: [cascade], effects: [cancel]}
  - {from: cancelled, to: backlog, effects: [reopen]}
---
`

// S-0746: under a board with a state renamed and one added, the inbox tells
// of a story's moves in the workflow's names: to testing, and to
// acceptance-review when the move names review, its alias.
func TestTheInboxTellsOfMovesInTheWorkflowsNames(t *testing.T) {
	f := setup(t)
	w, p := workflow.Parse("design/workflows/board.md", inboxOtherWorkflow)
	if p != nil {
		t.Fatalf("the test's workflow does not parse: %s", p)
	}
	f.repo.Workflow = &w
	f.read(t, Options{Agent: "claude"}) // the first look sets the cursor

	f.clock = t0.Add(10 * time.Minute)
	moved := f.storyIn(t, "Moved", []string{"docs/moved"}, workitem.Ready, workitem.InProgress)
	for i, to := range []string{"testing", workitem.Review} {
		if _, err := f.repo.Transition(moved, to, "alex", "", t0.Add(time.Duration(5+i)*time.Minute)); err != nil {
			t.Fatal(err)
		}
	}
	var got []string
	for _, c := range f.read(t, Options{Agent: "claude"}).Changes {
		if c.ID == moved.ID {
			got = append(got, c.Summary)
		}
	}
	// the moves to ready and in-progress, before the first look, are not news
	want := []string{
		moved.ID + " Moved moved to testing by alex",
		moved.ID + " Moved moved to acceptance-review by alex",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("the moves are told as\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// S-0746: a move a cancellation took along is told in the baseline's words
// when it went to the baseline's cancelled state, and names the state it
// went to when the workflow names it otherwise.
func TestDescribeNamesTheStateACascadeMovedTo(t *testing.T) {
	for _, tc := range []struct{ to, want string }{
		{workitem.Cancelled, "S-0002 Story was cancelled with E-0001 by alex"},
		{"dropped", "S-0002 Story moved to dropped with E-0001 by alex"},
	} {
		c := workitem.Change{ID: "S-0002", Type: workitem.Story, Title: "Story", Kind: workitem.Moved, To: tc.to, By: "alex", Cause: "E-0001"}
		if got := Describe(c); got != tc.want {
			t.Errorf("to %s: %q, want %q", tc.to, got, tc.want)
		}
	}
}

// ADR-0209: a reader's Cursor names a cursor of its own, so that flai serve
// reads as the orchestrator without moving the orchestrator's cursor: each of
// the two advances on its own, and each hears of a change once.
func TestTwoCursorsOnOneReaderAdvanceEachOnItsOwn(t *testing.T) {
	f := setup(t)
	items := func() []*workitem.Item {
		t.Helper()
		items, err := f.repo.List(true)
		if err != nil {
			t.Fatal(err)
		}
		return items
	}
	own := Reader{Agent: "orchestrator"}
	serve := Reader{Agent: "orchestrator", Cursor: "flai-serve-orchestrator"}
	for _, r := range []Reader{own, serve} { // the first looks set the cursors
		if _, _, err := CatchUp(f.repo, r, "", true, f.clock, items()); err != nil {
			t.Fatal(err)
		}
	}
	f.clock = t0.Add(10 * time.Minute)
	moved := f.storyIn(t, "Moved", []string{"docs/moved"})
	if _, err := f.repo.Transition(moved, workitem.Ready, "alex", "", t0.Add(5*time.Minute)); err != nil {
		t.Fatal(err)
	}
	hears := func(r Reader) []Event {
		t.Helper()
		got, _, err := CatchUp(f.repo, r, "", true, f.clock, items())
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	if got := hears(serve); len(got) != 1 || got[0].ID != moved.ID {
		t.Fatalf("serve's cursor: %+v, want the move", got)
	}
	if got := hears(serve); len(got) != 0 {
		t.Errorf("serve's cursor heard the move again: %+v", got)
	}
	if got := hears(own); len(got) != 1 || got[0].ID != moved.ID {
		t.Fatalf("the orchestrator's own cursor: %+v, want the move, which serve's reads did not take from it", got)
	}
	if got := hears(own); len(got) != 0 {
		t.Errorf("the orchestrator's own cursor heard the move again: %+v", got)
	}
	for _, name := range []string{"orchestrator", "flai-serve-orchestrator"} {
		if _, err := os.Stat(filepath.Join(f.repo.CacheDir(), "mcp", name+".json")); err != nil {
			t.Errorf("cursor %s: %v", name, err)
		}
	}
}

// send starts a conversation from one story to another, by from's agent.
func (f *fixture) send(t *testing.T, from, to *workitem.Item, text string, at time.Time) *messages.Conversation {
	t.Helper()
	c, err := messages.Send(f.repo, messages.SendOptions{From: from.ID, To: to.ID, Author: "agent-" + from.ID, Text: text, About: []string{"design/system"}, Now: at})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// S-0331: the inbox lists the open conversations of the agent's own story,
// each with the other story, its about, its last entry, and whether it awaits
// this story; a closed one, and one between two other stories, are left out;
// awaiting_you counts threads only; and with no story there are none.
func TestTheInboxListsTheOpenConversationsOfTheAgentsStory(t *testing.T) {
	f := setup(t)
	other := f.storyIn(t, "Other", []string{"docs/other"}, workitem.Ready, workitem.InProgress)
	third := f.storyIn(t, "Third", []string{"docs/third"}, workitem.Ready, workitem.InProgress)
	toMe := f.send(t, other, f.story, "Will you leave plan.md to me?", t0)
	fromMe := f.send(t, f.story, third, "I am changing the inbox.", t0)
	f.send(t, other, third, "Not ours.", t0)
	closed := f.send(t, f.story, other, "Done with this.", t0)
	if _, err := messages.Close(f.repo, closed.ID, "alex", "settled", t0); err != nil {
		t.Fatal(err)
	}

	in := f.read(t, Options{Agent: "claude", Own: f.story.ID})
	if len(in.Messages) != 2 || in.Messages[0].ID != toMe.ID || in.Messages[1].ID != fromMe.ID {
		t.Fatalf("the story's two open conversations, in ID order: %+v", in.Messages)
	}
	mine, sent := in.Messages[0], in.Messages[1]
	if mine.Awaiting != "you" || mine.With != other.ID || len(mine.About) != 1 || mine.About[0] != "design/system" || mine.Entries != 1 {
		t.Errorf("a message to the story awaits it, with the other story and about: %+v", mine)
	}
	if mine.Last.Author != "agent-"+other.ID || mine.Last.Story != other.ID || mine.Last.Text != "Will you leave plan.md to me?" || mine.Last.At != t0.Format(workitem.TimeFormat) {
		t.Errorf("the last entry: %+v", mine.Last)
	}
	if sent.Awaiting != "other" || sent.With != third.ID {
		t.Errorf("a message the story sent awaits the other: %+v", sent)
	}
	if in.AwaitingYou != 0 || len(in.Threads) != 0 {
		t.Errorf("awaiting_you counts threads only: %d %v", in.AwaitingYou, in.Threads)
	}
	if none := f.read(t, Options{Agent: "claude"}); none.Messages != nil {
		t.Errorf("an agent with no story of its own has no messages: %+v", none.Messages)
	}
}

// S-0331: a message to the agent's story is a change of kind message, told
// once per conversation and look, naming the conversation and the sender's
// story; the story's own entries are not told back, nor are any without a
// story.
func TestAMessageToTheStoryIsToldOnce(t *testing.T) {
	f := setup(t)
	other := f.storyIn(t, "Other", []string{"docs/other"}, workitem.Ready, workitem.InProgress)
	catchUp := func(story string) []Event {
		t.Helper()
		items, err := f.repo.List(true)
		if err != nil {
			t.Fatal(err)
		}
		events, _, err := CatchUp(f.repo, Reader{Agent: "claude", Own: story}, story, false, f.clock, items)
		if err != nil {
			t.Fatal(err)
		}
		var out []Event
		for _, e := range events {
			if e.Kind == Message {
				out = append(out, e)
			}
		}
		return out
	}
	catchUp(f.story.ID) // the first look sets the cursor

	f.clock = t0.Add(10 * time.Minute)
	c := f.send(t, other, f.story, "Will you leave plan.md to me?", t0.Add(5*time.Minute))
	got := catchUp(f.story.ID)
	if len(got) != 1 || got[0].ID != c.ID || got[0].Type != Message || got[0].Cause != other.ID || got[0].By != "agent-"+other.ID || got[0].To != "design/system" || got[0].Title != c.Title {
		t.Fatalf("one message event naming the conversation and the sender's story: %+v", got)
	}
	if s := got[0].Summary; !strings.Contains(s, other.ID+"'s agent, agent-"+other.ID+", wrote in "+c.ID) || !strings.Contains(s, "about design/system") || !strings.Contains(s, "message_reply") {
		t.Errorf("summary: %s", s)
	}
	if again := catchUp(f.story.ID); len(again) != 0 {
		t.Errorf("told once: %+v", again)
	}

	f.clock = t0.Add(20 * time.Minute)
	if _, err := messages.Reply(f.repo, c.ID, f.story.ID, "claude", "Yes.", t0.Add(15*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if mine := catchUp(f.story.ID); len(mine) != 0 {
		t.Errorf("the story's own reply is not told back: %+v", mine)
	}

	f.clock = t0.Add(30 * time.Minute)
	if _, err := messages.Reply(f.repo, c.ID, other.ID, "agent-"+other.ID, "Thanks.", t0.Add(25*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if none := catchUp(""); len(none) != 0 {
		t.Errorf("no story, no messages: %+v", none)
	}
	f.clock = t0.Add(40 * time.Minute)
	if _, err := messages.Reply(f.repo, c.ID, other.ID, "agent-"+other.ID, "And one more.", t0.Add(35*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if reply := catchUp(f.story.ID); len(reply) != 1 || reply[0].At != t0.Add(35*time.Minute).Format(workitem.TimeFormat) {
		t.Errorf("a reply is told too, as the newest entry: %+v", reply)
	}
}

// S-0372, ADR-0154: a conversation whose newest entry from a story is settled
// awaits neither story, so its summary's awaiting is empty for both, and the
// settled entry is told as a message whose summary says no reply is owed.
func TestASettledConversationAwaitsNeitherStory(t *testing.T) {
	f := setup(t)
	other := f.storyIn(t, "Other", []string{"docs/other"}, workitem.Ready, workitem.InProgress)
	messageChanges := func() []Event {
		t.Helper()
		items, err := f.repo.List(true)
		if err != nil {
			t.Fatal(err)
		}
		events, _, err := CatchUp(f.repo, Reader{Agent: "claude", Own: f.story.ID}, f.story.ID, false, f.clock, items)
		if err != nil {
			t.Fatal(err)
		}
		var out []Event
		for _, e := range events {
			if e.Kind == Message {
				out = append(out, e)
			}
		}
		return out
	}
	messageChanges() // the first look sets the cursor

	f.clock = t0.Add(10 * time.Minute)
	c := f.send(t, f.story, other, "I changed the inbox.", t0.Add(time.Minute))
	if _, err := messages.ReplyWith(f.repo, c.ID, other.ID, "agent-"+other.ID, "Agreed; nothing breaks here.", t0.Add(5*time.Minute), messages.Marks{Settled: true}); err != nil {
		t.Fatal(err)
	}
	got := messageChanges()
	want := other.ID + "'s agent, agent-" + other.ID + ", wrote in " + c.ID + " " + c.Title + " about design/system, settled: read it with message_get; no reply is owed"
	if len(got) != 1 || got[0].ID != c.ID || got[0].Summary != want {
		t.Fatalf("one message event saying no reply is owed:\n%+v\nwant summary %q", got, want)
	}

	for _, as := range []struct{ agent, story string }{{"claude", f.story.ID}, {"agent-" + other.ID, other.ID}} {
		in := f.read(t, Options{Agent: as.agent, Own: as.story})
		if len(in.Messages) != 1 || in.Messages[0].Awaiting != "" || !in.Messages[0].Last.Settled {
			t.Errorf("a settled conversation awaits neither story, as %s's agent sees it: %+v", as.story, in.Messages)
		}
	}
}

// jsonSize is how many bytes v encodes to as JSON.
func jsonSize(t *testing.T, v any) int {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return len(b)
}

// ADR-0179: a story-scoped read lists the threads on the story and counts,
// not lists, those on other items that it would otherwise have listed;
// awaiting_you counts the listed ones. A thread elsewhere that does not await
// the agent is not counted (ADR-0181). Without a story the same repository
// lists both, and threads_omitted is zero and absent from the JSON.
func TestAStoryScopedReadCountsTheThreadsOnOtherItems(t *testing.T) {
	f := setup(t)
	other := f.storyIn(t, "Other", []string{"docs/other"})
	own := f.newThread(t, "Which way?", f.story.ID, "alex", "A or B?")
	f.newThread(t, "There?", other.ID, "alex", "And there?")
	answered := f.reply(t, f.newThread(t, "Mine there", other.ID, "claude", "Shall I?").ID, "alex", "Yes.", false)
	f.newThread(t, "Asked there", other.ID, "claude", "May I?")

	in := f.read(t, Options{Agent: "claude", Story: f.story.ID, Own: f.story.ID})
	if got := threadIDs(in); len(got) != 1 || got[0] != own.ID || in.AwaitingYou != 1 || in.ThreadsOmitted != 1 {
		t.Errorf("the story's thread listed, the one awaiting claude elsewhere counted: %v, awaiting %d, omitted %d", got, in.AwaitingYou, in.ThreadsOmitted)
	}
	if op := f.read(t, Options{Agent: "claude", Story: f.story.ID, Own: f.story.ID, Operator: true}); op.ThreadsOmitted != 2 {
		t.Errorf("with operator, claude's question awaiting the operator elsewhere is counted too: %d", op.ThreadsOmitted)
	}
	if all := f.read(t, Options{Agent: "claude", Story: f.story.ID, Own: f.story.ID, All: true}); all.ThreadsOmitted != 3 {
		t.Errorf("with all, every open thread elsewhere is counted: %d", all.ThreadsOmitted)
	}

	whole := f.read(t, Options{Agent: "claude", Own: f.story.ID})
	if got := threadIDs(whole); strings.Join(got, " ") != own.ID+" "+answered.ID || whole.ThreadsOmitted != 0 {
		t.Errorf("without a story both are listed and none counted: %v, omitted %d", got, whole.ThreadsOmitted)
	}
	b, err := json.Marshal(whole)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), "threads_omitted") || strings.Contains(string(b), "entries_shortened") {
		t.Errorf("the standalone inbox's JSON is as before: %s", b)
	}
}

// ADR-0179, ADR-0211 §5: a story's inbox reports as a change only a thread on
// that story coming to await the agent; one on another item is counted among
// the threads, not listed as a change either.
func TestAStoryScopedReadReportsOnlyItsStorysThreadChanges(t *testing.T) {
	f := setup(t)
	other := f.storyIn(t, "Other", []string{"docs/other"})
	f.read(t, Options{Agent: "claude", Own: f.story.ID}) // a cursor
	own := f.openAt(t, "Which way?", f.story.ID, "alex", t0.Add(time.Minute))
	there := f.openAt(t, "Shall I?", other.ID, "claude", t0.Add(time.Minute))
	f.replyAt(t, there.ID, "alex", t0.Add(2*time.Minute))
	f.clock = t0.Add(3 * time.Minute)

	in := f.read(t, Options{Agent: "claude", Story: f.story.ID, Own: f.story.ID})
	var got []string
	for _, e := range in.Changes {
		if e.Kind == Thread {
			got = append(got, e.ID)
		}
	}
	if len(got) != 1 || got[0] != own.ID || in.ThreadsOmitted != 1 {
		t.Errorf("only the story's thread is a change, the other counted: %v, omitted %d", got, in.ThreadsOmitted)
	}
}

// I-0167: an inbox with 33 threads awaiting the agent on other items, none on
// the story, each with a long last entry, and 50 changes, was over Claude
// Code's tool-output limit. Read for the story, it lists none of the 33 and
// counts them, and fitted it is at most ctxpack.PartLimit bytes of JSON. The
// agent takes part in each, as ADR-0181 has a thread elsewhere await it.
func TestTheStorysInboxWithManyThreadsElsewhereFitsThePartLimit(t *testing.T) {
	f := setup(t)
	other := f.storyIn(t, "Other", []string{"docs/other"})
	long := strings.Repeat("The operator's question, at length. ", 42) // about 1,500 bytes
	for i := range 33 {
		on := other.ID
		if i%2 == 1 {
			on = f.epic.ID
		}
		f.reply(t, f.newThread(t, fmt.Sprintf("Question %d", i), on, "claude", "Which way?").ID, "alex", long, false)
	}
	changes := make([]Event, 0, MaxEvents)
	for i := range MaxEvents {
		c := workitem.Change{ID: fmt.Sprintf("S-%04d", 1000+i), Type: workitem.Story, Title: "A story with a long title", Kind: Edited, To: "body", By: "alex", At: t0.Add(time.Duration(i) * time.Second).Format(workitem.TimeFormat)}
		changes = append(changes, Event{Change: c, Summary: Describe(c) + " " + strings.Repeat("x", 700)})
	}

	whole := f.read(t, Options{Agent: "claude"})
	whole.Changes = changes
	if len(whole.Threads) != 33 || jsonSize(t, whole) <= ctxpack.PartLimit {
		t.Fatalf("the agent's whole inbox reproduces I-0167: %d threads, %d bytes", len(whole.Threads), jsonSize(t, whole))
	}

	in := f.read(t, Options{Agent: "claude", Story: f.story.ID})
	if len(in.Threads) != 0 || in.AwaitingYou != 0 || in.ThreadsOmitted != 33 {
		t.Fatalf("the story's inbox lists none of the 33 and counts them: %d listed, awaiting %d, omitted %d", len(in.Threads), in.AwaitingYou, in.ThreadsOmitted)
	}
	in.Changes = changes
	if !Fit(&in, ctxpack.PartLimit, func() int { return jsonSize(t, &in) }) {
		t.Fatal("the story's inbox fits")
	}
	if n := jsonSize(t, in); n > ctxpack.PartLimit || len(in.Changes) == 0 || in.Omitted != MaxEvents-len(in.Changes) {
		t.Errorf("fitted to %d bytes with %d changes, %d omitted", n, len(in.Changes), in.Omitted)
	}
}

// fitFixture is an inbox of ten changes of about 1,000 bytes each and two
// threads, one with a long last entry and a long pending recommendation.
func fitFixture() Inbox {
	in := Inbox{Agent: "claude", Omitted: 3, Ready: []workitem.BoardCard{}}
	for i := range 10 {
		in.Changes = append(in.Changes, Event{Change: workitem.Change{ID: fmt.Sprintf("S-%04d", i), Kind: "moved", At: t0.Add(time.Duration(i) * time.Second).Format(workitem.TimeFormat)}, Summary: strings.Repeat("c", 1000)})
	}
	rec := &threads.Entry{Author: "codex", Text: "x" + strings.Repeat("é", 1500), Recommendation: true}
	in.Threads = []ThreadSummary{
		{ID: "TH-0001", LastEntry: strings.Repeat("e", 3000), PendingRecommendation: rec},
		{ID: "TH-0002", LastEntry: "short"},
	}
	return in
}

// ADR-0179: Fit drops the fewest changes that fit, oldest first, counting
// them, and leaves the threads whole while that is enough.
func TestFitDropsTheOldestChangesFirst(t *testing.T) {
	in := fitFixture()
	want := in
	want.Changes, want.Omitted = in.Changes[4:], in.Omitted+4
	limit := jsonSize(t, want)

	kept := in
	if !Fit(&in, limit, func() int { return jsonSize(t, &in) }) {
		t.Fatal("dropping four changes fits")
	}
	if len(in.Changes) != 6 || in.Changes[0].ID != "S-0004" || in.Omitted != 7 || in.EntriesShortened != 0 {
		t.Errorf("the four oldest dropped and counted: %d changes from %s, omitted %d, shortened %d", len(in.Changes), in.Changes[0].ID, in.Omitted, in.EntriesShortened)
	}
	if in.Threads[0].LastEntry != kept.Threads[0].LastEntry {
		t.Error("the threads are whole while dropping changes is enough")
	}
	if len(kept.Changes) != 10 || kept.Omitted != 3 {
		t.Errorf("a copy of the inbox kept before stays whole: %d changes, %d omitted", len(kept.Changes), kept.Omitted)
	}
}

// ADR-0179: when dropping every change is not enough, Fit shortens each
// listed thread's last entry and pending recommendation at a rune boundary
// with an ellipsis, counting each thread once, and never the caller's
// entries; it says false when even that does not fit.
func TestFitShortensEntriesOnlyWhenTheChangesAreNotEnough(t *testing.T) {
	in := fitFixture()
	none := in
	none.Changes = []Event{}
	limit := jsonSize(t, none) - 100

	kept := in
	rec := in.Threads[0].PendingRecommendation
	recText := rec.Text
	if !Fit(&in, limit, func() int { return jsonSize(t, &in) }) {
		t.Fatal("shortening the entries fits")
	}
	if len(in.Changes) != 0 || in.Omitted != 13 || in.EntriesShortened != 1 {
		t.Errorf("every change dropped, one thread shortened: %d changes, omitted %d, shortened %d", len(in.Changes), in.Omitted, in.EntriesShortened)
	}
	th := in.Threads[0]
	if th.LastEntry != strings.Repeat("e", ShortEntry)+"…" {
		t.Errorf("last entry shortened to %d bytes: %q", len(th.LastEntry), th.LastEntry)
	}
	if s := th.PendingRecommendation.Text; !utf8.ValidString(s) || !strings.HasSuffix(s, "…") || len(s) > ShortEntry+len("…") || !strings.HasPrefix(recText, strings.TrimSuffix(s, "…")) {
		t.Errorf("recommendation shortened at a rune boundary: %d bytes, valid %v", len(s), utf8.ValidString(s))
	}
	if th.PendingRecommendation.Author != "codex" || !th.PendingRecommendation.Recommendation {
		t.Errorf("the recommendation keeps the rest of its entry: %+v", th.PendingRecommendation)
	}
	if in.Threads[1].LastEntry != "short" {
		t.Errorf("a short entry is kept: %q", in.Threads[1].LastEntry)
	}
	if rec.Text != recText || kept.Threads[0].LastEntry != strings.Repeat("e", 3000) || len(kept.Changes) != 10 {
		t.Error("the caller's threads, entries, and changes are not written to")
	}

	tiny := fitFixture()
	if Fit(&tiny, 100, func() int { return jsonSize(t, &tiny) }) {
		t.Error("an inbox that cannot fit 100 bytes says so")
	}
	if tiny.EntriesShortened != 1 || len(tiny.Changes) != 0 {
		t.Errorf("it is cut as far as it goes: %d changes, %d shortened", len(tiny.Changes), tiny.EntriesShortened)
	}
}

// ADR-0179, ADR-0433 § 7: Fit shortens a long act as it does a last entry,
// counting its thread once.
func TestFitShortensALongAct(t *testing.T) {
	in := Inbox{Changes: []Event{}, Threads: []ThreadSummary{{ID: "TH-0001", LastEntry: strings.Repeat("e", 3000), Act: strings.Repeat("a", 3000)}}}
	if !Fit(&in, 3000, func() int { return jsonSize(t, &in) }) || in.EntriesShortened != 1 || in.Threads[0].Act != strings.Repeat("a", ShortEntry)+"…" {
		t.Errorf("shortened %d, the act to %d bytes", in.EntriesShortened, len(in.Threads[0].Act))
	}
}

// S-0534: the inbox carries the host's budget state that Options.Budget
// reads, read afresh at each call, and says nothing of it, not even the key,
// once none is set or with no reader.
func TestTheInboxCarriesTheHostsBudgetWhileItIsSet(t *testing.T) {
	f := setup(t)
	if in := f.read(t, Options{Agent: "claude"}); in.Budget != nil {
		t.Errorf("no reader, no budget: %+v", in.Budget)
	}
	set := []Budget{{Provider: "anthropic", Limit: "usage_limit_reached", Status: 429, Since: "2026-09-18T09:00:00Z", Until: "2026-09-18T14:00:00Z"}}
	state := set
	read := func() []Budget { return state }
	in := f.read(t, Options{Agent: "claude", Budget: read})
	if len(in.Budget) != 1 || in.Budget[0] != set[0] {
		t.Fatalf("the state set: %+v", in.Budget)
	}
	data, err := json.Marshal(in)
	if err != nil {
		t.Fatal(err)
	}
	if want := `"budget":[{"provider":"anthropic","limit":"usage_limit_reached","status":429,"since":"2026-09-18T09:00:00Z","until":"2026-09-18T14:00:00Z"}]`; !strings.Contains(string(data), want) {
		t.Errorf("the JSON shape, %s, in %s", want, data)
	}
	state = nil
	in = f.read(t, Options{Agent: "claude", Budget: read})
	if data, err = json.Marshal(in); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), `"budget"`) {
		t.Errorf("a cleared state leaves budget out: %s", data)
	}
}

// ADR-0229 §4: a verified event is news to the agent of its story, whether
// its reader or CatchUp names the story, and to readers with no story of
// their own, the orchestrator among them; never to another story's agent.
func TestAVerifiedEventIsToldToItsStorysAgentAndToReadersWithNoStory(t *testing.T) {
	f := setup(t)
	other := f.storyIn(t, "Other", []string{"docs"}, workitem.Ready, workitem.InProgress)
	type reader struct {
		r     Reader
		story string
		want  []string
	}
	readers := []reader{
		{Reader{Agent: "agent-own", Own: f.story.ID}, "", []string{f.story.ID}},
		{Reader{Agent: "agent-given"}, other.ID, []string{other.ID}},
		{Reader{Agent: "orchestrator"}, "", []string{f.story.ID, other.ID}},
	}
	catchUp := func(rd reader) []Event {
		t.Helper()
		items, err := f.repo.List(true)
		if err != nil {
			t.Fatal(err)
		}
		events, _, err := CatchUp(f.repo, rd.r, rd.story, false, f.clock, items)
		if err != nil {
			t.Fatal(err)
		}
		return events
	}
	for _, rd := range readers {
		catchUp(rd) // the first look sets the cursor
	}
	f.clock = t0.Add(10 * time.Minute)
	at := t0.Add(5 * time.Minute)
	f.appendAt(t, VerifiedEvent(f.story.ID, "Story", "flai serve", Verification{Job: f.story.ID + "-20260918T090500Z", Verdict: "passed", Duration: 4 * time.Minute}), at)
	f.appendAt(t, VerifiedEvent(other.ID, "Other", "flai serve", Verification{Commit: "abc", Verdict: "failed", Recorded: true}), at.Add(time.Second))
	for _, rd := range readers {
		var got []string
		for _, e := range catchUp(rd) {
			if e.Kind == KindVerified {
				got = append(got, e.ID)
			}
		}
		if strings.Join(got, ",") != strings.Join(rd.want, ",") {
			t.Errorf("%s with story %q was told of %v, want %v", rd.r.Agent, rd.story, got, rd.want)
		}
	}
}

// ADR-0292 §5: a kluster event is news, as a verified event is, to the agent
// of its story and to readers with no story of their own; never to another
// story's agent. It comes with its summary and its fields.
func TestAKlusterEventIsToldToItsStorysAgentAndToReadersWithNoStory(t *testing.T) {
	f := setup(t)
	other := f.storyIn(t, "Other", []string{"docs"}, workitem.Ready, workitem.InProgress)
	type reader struct {
		r     Reader
		story string
		want  []string
	}
	readers := []reader{
		{Reader{Agent: "agent-own", Own: f.story.ID}, "", []string{f.story.ID}},
		{Reader{Agent: "agent-given"}, other.ID, []string{other.ID}},
		{Reader{Agent: "orchestrator"}, "", []string{f.story.ID, other.ID}},
	}
	catchUp := func(rd reader) []Event {
		t.Helper()
		items, err := f.repo.List(true)
		if err != nil {
			t.Fatal(err)
		}
		events, _, err := CatchUp(f.repo, rd.r, rd.story, false, f.clock, items)
		if err != nil {
			t.Fatal(err)
		}
		return events
	}
	for _, rd := range readers {
		catchUp(rd) // the first look sets the cursor
	}
	f.clock = t0.Add(10 * time.Minute)
	at := t0.Add(5 * time.Minute)
	f.appendAt(t, KlusterEvent(f.story.ID, "Story", "flai serve", KlusterOutcome{Job: f.story.ID + "-deploy-20260918T090500Z", Kind: "deploy", Commit: "0123456789abcdef", Outcome: "passed"}), at)
	f.appendAt(t, KlusterEvent(other.ID, "Other", "flai serve", KlusterOutcome{Kind: "teardown", Outcome: "interrupted"}), at.Add(time.Second))
	for _, rd := range readers {
		var got []string
		for _, e := range catchUp(rd) {
			if e.Kind != KindKluster {
				continue
			}
			got = append(got, e.ID)
			if e.ID == f.story.ID {
				if want := f.story.ID + " Story's kluster deploy passed at 0123456789ab (job " + f.story.ID + "-deploy-20260918T090500Z). flai kluster deployments shows the namespace's record"; e.Summary != want {
					t.Errorf("%s was told %q, want %q", rd.r.Agent, e.Summary, want)
				}
				if e.Fields[FieldOutcome] != "passed" || e.Fields[FieldKind] != "deploy" {
					t.Errorf("%s was told the fields %v", rd.r.Agent, e.Fields)
				}
			}
		}
		if strings.Join(got, ",") != strings.Join(rd.want, ",") {
			t.Errorf("%s with story %q was told of %v, want %v", rd.r.Agent, rd.story, got, rd.want)
		}
	}
}

// ADR-0401 §4: what flai serve's sync of a story in progress did as main's
// head moved by paths its branch changes is a change of kind synced on the
// story, news to its agent and to readers with no story of their own, never
// to another story's agent, with main's head as its cause, the paths, and
// the notice's own words; and it is told once.
func TestASyncNoticeIsToldToItsStorysAgentAsAChangeOnTheStory(t *testing.T) {
	f := setup(t)
	other := f.storyIn(t, "Other", []string{"docs"}, workitem.Ready, workitem.InProgress)
	type reader struct {
		r     Reader
		story string
		want  []string
	}
	readers := []reader{
		{Reader{Agent: "agent-own", Own: f.story.ID}, "", []string{f.story.ID}},
		{Reader{Agent: "agent-given"}, other.ID, nil},
		{Reader{Agent: "orchestrator"}, "", []string{f.story.ID}},
	}
	catchUp := func(rd reader) []Event {
		t.Helper()
		items, err := f.repo.List(true)
		if err != nil {
			t.Fatal(err)
		}
		events, _, err := CatchUp(f.repo, rd.r, rd.story, false, f.clock, items)
		if err != nil {
			t.Fatal(err)
		}
		return events
	}
	for _, rd := range readers {
		catchUp(rd)
	}
	f.clock = t0.Add(10 * time.Minute)
	n := itemedit.SyncNotice{At: t0.Add(5 * time.Minute).Format(workitem.TimeFormat), By: "flai", ID: f.story.ID, Title: "Story", Main: "main", Head: "0123456789abcdef",
		Landed: []string{"S-0099"}, Paths: []string{"ci.yml", "docs/a.md"}, Outcome: itemedit.SyncClean, Onto: "0123456789abcdef"}
	itemedit.RecordSync(f.repo, n)
	for _, rd := range readers {
		var got []string
		for _, e := range catchUp(rd) {
			if e.Kind != Synced {
				continue
			}
			got = append(got, e.ID)
			if e.Type != workitem.Story || e.Cause != n.Head || e.To != "ci.yml,docs/a.md" || e.By != "flai" || e.Summary != n.Summary() {
				t.Errorf("%s was told %+v", rd.r.Agent, e)
			}
		}
		if strings.Join(got, ",") != strings.Join(rd.want, ",") {
			t.Errorf("%s with story %q was told of %v, want %v", rd.r.Agent, rd.story, got, rd.want)
		}
	}
	if again := catchUp(readers[0]); len(again) != 0 {
		t.Errorf("told once: %+v", again)
	}
}

// S-1062: the story's agent's inbox lists each thread it opened on its story
// or a task of it that is answered and not resolved, the TH-1620 replay (its
// question, the orchestrator's recommendation, the operator's confirmation)
// and a plain answer, with the line that says to resolve it; each is still
// listed in threads, awaiting it. A planner's answered thread, one with a
// pending recommendation, one the agent asked again on, a resolved one, and
// one on another story are not listed; nor is any thread to a reader that is
// not the story's agent, or to a read scoped to another story; and an empty
// list adds nothing to the JSON.
func TestTheStorysAgentIsToldToResolveEachAnsweredThreadItOpened(t *testing.T) {
	f := setup(t)
	agent, planner := "agent-"+f.story.ID, "planner-"+f.story.ID
	other := f.storyIn(t, "Other", []string{"docs/other"})
	task, err := f.repo.Create(workitem.NewOptions{Type: workitem.Task, Title: "A task", Parent: f.story.ID, Owner: "alex", Now: t0})
	if err != nil {
		t.Fatal(err)
	}
	replay := f.reply(t, f.newThread(t, "Which way", f.story.ID, agent, "Which way?").ID, "orchestrator", "This way.", true)
	if _, err := threads.Confirm(f.repo, replay.ID, "alex", t0.Add(2*time.Minute)); err != nil {
		t.Fatal(err)
	}
	plain := f.reply(t, f.newThread(t, "On the task", task.ID, agent, "Split it?").ID, "alex", "Yes.", false)
	f.reply(t, f.newThread(t, "The planner's", f.story.ID, planner, "Which way?").ID, "alex", "Yes.", false)
	f.reply(t, f.newThread(t, "Pending", f.story.ID, agent, "Which way?").ID, "orchestrator", "This way.", true)
	asked := f.reply(t, f.newThread(t, "Asked again", f.story.ID, agent, "Which way?").ID, "alex", "Yes.", false)
	f.reply(t, asked.ID, agent, "And then?", false)
	resolved := f.reply(t, f.newThread(t, "Resolved", f.story.ID, agent, "Which way?").ID, "alex", "Yes.", false)
	if _, err := threads.Resolve(f.repo, resolved.ID, agent, "done", t0.Add(2*time.Minute)); err != nil {
		t.Fatal(err)
	}
	f.reply(t, f.newThread(t, "Elsewhere", other.ID, agent, "Which way?").ID, "alex", "Yes.", false)
	ids := func(in Inbox) string {
		var out []string
		for _, a := range in.Answered {
			out = append(out, a.ID)
		}
		return strings.Join(out, " ")
	}

	for name, opt := range map[string]Options{
		"unscoped":     {Agent: agent, Own: f.story.ID},
		"story-scoped": {Agent: agent, Story: f.story.ID, Own: f.story.ID},
	} {
		in := f.read(t, opt)
		if got := ids(in); got != replay.ID+" "+plain.ID {
			t.Errorf("the %s inbox lists the replay and the plain answer: %q", name, got)
			continue
		}
		confirmed := in.Answered[0]
		describe := "answered by alex's confirmation at 2026-09-18T09:02:00Z of the recommendation by orchestrator at 2026-09-18T09:01:00Z"
		want := replay.ID + " is " + describe + ": once you have carried the answer out, resolve it with thread_resolve and a reason naming the answer and what you did; the move to review resolves it otherwise"
		if confirmed.On != f.story.ID || confirmed.Line != want || !strings.Contains(confirmed.Line, describe) {
			t.Errorf("the %s inbox's replay: %+v, want the line %q", name, confirmed, want)
		}
		if a := in.Answered[1]; a.On != task.ID || !strings.HasPrefix(a.Line, plain.ID+" is answered by alex at 2026-09-18T09:01:00Z: ") {
			t.Errorf("the %s inbox's plain answer: %+v", name, a)
		}
		for _, id := range []string{replay.ID, plain.ID} {
			i := slices.IndexFunc(in.Threads, func(s ThreadSummary) bool { return s.ID == id })
			if i < 0 || in.Threads[i].Awaiting != "you" {
				t.Errorf("the %s inbox lists %s in threads too, awaiting the agent: %v", name, id, threadIDs(in))
			}
		}
	}

	for name, opt := range map[string]Options{
		"a planner":                   {Agent: planner, Own: f.story.ID},
		"the orchestrator":            {Agent: "orchestrator", Operator: true},
		"the agent with no story":     {Agent: agent},
		"a read of another story":     {Agent: agent, Story: other.ID, Own: f.story.ID},
		"another story's agent":       {Agent: "agent-" + other.ID, Own: other.ID},
		"the agent of a story absent": {Agent: "agent-S-999", Own: "S-999"},
	} {
		in := f.read(t, opt)
		if len(in.Answered) != 0 {
			t.Errorf("%s gets no answered threads: %q", name, ids(in))
		}
		b, err := json.Marshal(in)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(b), `"answered":`) {
			t.Errorf("an empty list adds nothing to %s's inbox: %s", name, b)
		}
	}
}

// S-1067, ADR-0205: the inbox lists each story in progress whose open block
// says it awaits the operator on a thread, with the thread; a story blocked
// with any other reason, one whose block is closed, and one blocked with a
// reason that only resembles flai serve's are not listed, and a
// story-scoped read lists only its story.
func TestTheInboxListsTheStoriesAwaitingTheOperator(t *testing.T) {
	f := setup(t)
	th := f.newThread(t, "Which way?", f.story.ID, "agent-"+f.story.ID, "A or B?")
	block := func(it *workitem.Item, reason string) {
		t.Helper()
		if err := workitem.BlockItem(it, reason, t0); err != nil {
			t.Fatal(err)
		}
		if err := f.repo.Save(it); err != nil {
			t.Fatal(err)
		}
	}
	block(f.story, workitem.AwaitingOperatorReason(th.ID))
	block(f.storyIn(t, "Blocked by its agent", []string{"docs/a"}, workitem.Ready, workitem.InProgress), "waiting on "+th.ID)
	block(f.storyIn(t, "Resembles", []string{"docs/b"}, workitem.Ready, workitem.InProgress), workitem.AwaitingOperatorReason(th.ID)+" and more")
	closed := f.storyIn(t, "Was asked", []string{"docs/c"}, workitem.Ready, workitem.InProgress)
	block(closed, workitem.AwaitingOperatorReason("TH-0099"))
	if err := workitem.UnblockItem(closed, t0.Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	if err := f.repo.Save(closed); err != nil {
		t.Fatal(err)
	}
	other := f.storyIn(t, "Other", []string{"docs/d"}, workitem.Ready, workitem.InProgress)

	in := f.read(t, Options{Agent: "claude"})
	if want := []AwaitingStory{{ID: f.story.ID, Title: "Story", Thread: th.ID}}; !slices.Equal(in.AwaitingOperator, want) {
		t.Errorf("awaiting the operator: %+v, want %+v", in.AwaitingOperator, want)
	}
	b, err := json.Marshal(in)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), `"awaiting_operator":[{"id":"`+f.story.ID+`","title":"Story","thread":"`+th.ID+`"}]`) {
		t.Errorf("inbox JSON: %s", b)
	}
	if own := f.read(t, Options{Agent: "claude", Story: f.story.ID}); len(own.AwaitingOperator) != 1 {
		t.Errorf("the story's own read lists it: %+v", own.AwaitingOperator)
	}
	elsewhere := f.read(t, Options{Agent: "claude", Story: other.ID})
	if b, _ := json.Marshal(elsewhere); len(elsewhere.AwaitingOperator) != 0 || strings.Contains(string(b), "awaiting_operator") {
		t.Errorf("another story's read lists none and leaves the key out: %s", b)
	}
}
