package inbox

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// threadChanges are the changes of kind thread that CatchUp reports to r, read
// in the orchestrator's role with operator, at the fixture's clock.
func (f *fixture) threadChanges(t *testing.T, r Reader, operator bool) []Event {
	t.Helper()
	items, err := f.repo.List(true)
	if err != nil {
		t.Fatal(err)
	}
	events, _, err := CatchUp(f.repo, r, "", operator, f.clock, items)
	if err != nil {
		t.Fatal(err)
	}
	var out []Event
	for _, e := range events {
		if e.Kind == Thread {
			out = append(out, e)
		}
	}
	return out
}

// openAt opens a thread on on by author at at.
func (f *fixture) openAt(t *testing.T, title, on, author string, at time.Time) *threads.Thread {
	t.Helper()
	th, err := threads.New(f.repo, threads.NewOptions{Title: title, On: on, Author: author, Text: "Which way?", Now: at})
	if err != nil {
		t.Fatal(err)
	}
	return th
}

// replyAt adds a plain entry by author to the thread id at at.
func (f *fixture) replyAt(t *testing.T, id, author string, at time.Time) {
	t.Helper()
	if _, err := threads.Reply(f.repo, id, author, "This way.", at); err != nil {
		t.Fatal(err)
	}
}

// ADR-0211 §5: a reply on a thread the reader takes part in is one thread
// event, naming the thread, its story, whom it awaits, and the reply's author
// and time, in words that say what to do; a second read after the cursor
// moved reports it no more.
func TestAReplyOnAThreadTheReaderTakesPartInIsOneThreadEvent(t *testing.T) {
	f := setup(t)
	other := f.storyIn(t, "Other", []string{"docs/other"})
	claude := Reader{Agent: "claude", Own: f.story.ID}
	asked := f.openAt(t, "May I?", other.ID, "claude", t0)
	f.clock = t0.Add(10 * time.Minute)
	if got := f.threadChanges(t, claude, false); len(got) != 0 {
		t.Fatalf("claude's own question is no news to it: %+v", got)
	}

	at := t0.Add(15 * time.Minute)
	f.replyAt(t, asked.ID, "alex", at)
	f.clock = t0.Add(20 * time.Minute)
	got := f.threadChanges(t, claude, false)
	if len(got) != 1 {
		t.Fatalf("one thread event for the reply: %+v", got)
	}
	e := got[0]
	if e.ID != asked.ID || e.Type != Thread || e.Title != "May I?" || e.To != "you" || e.By != "alex" || e.Cause != other.ID || e.At != at.Format(workitem.TimeFormat) {
		t.Errorf("the event names the thread, its story, whom it awaits, and the reply: %+v", e.Change)
	}
	if e.Fields[FieldAwaits] != "claude" || e.Fields[FieldOn] != other.ID {
		t.Errorf("fields say whom it awaits by name and what it is on: %v", e.Fields)
	}
	want := asked.ID + " May I? awaits you: alex wrote on " + other.ID + "; read it with thread_get and answer it with thread_reply"
	if e.Summary != want || Describe(e.Change) != want {
		t.Errorf("summary:\n%s\nwant\n%s\nDescribe: %s", e.Summary, want, Describe(e.Change))
	}
	if again := f.threadChanges(t, claude, false); len(again) != 0 {
		t.Errorf("a second read reports it no more: %+v", again)
	}
	f.clock = t0.Add(30 * time.Minute)
	if later := f.threadChanges(t, claude, false); len(later) != 0 {
		t.Errorf("nor does one after the cursor moved on: %+v", later)
	}
}

// ADR-0181, ADR-0211 §5: a new thread on the reader's own story awaits it, in
// which it takes no part yet; another reader with no story of its own hears
// nothing of it.
func TestANewThreadOnTheReadersOwnStoryIsOneThreadEvent(t *testing.T) {
	f := setup(t)
	claude := Reader{Agent: "claude", Own: f.story.ID}
	f.threadChanges(t, claude, false) // the first look sets the cursor
	f.threadChanges(t, Reader{Agent: "codex"}, false)

	f.clock = t0.Add(10 * time.Minute)
	th := f.openAt(t, "Which way here?", f.story.ID, "alex", t0.Add(5*time.Minute))
	got := f.threadChanges(t, claude, false)
	if len(got) != 1 || got[0].ID != th.ID || got[0].To != "you" || got[0].By != "alex" || got[0].Cause != f.story.ID || got[0].Fields[FieldAwaits] != "claude" {
		t.Fatalf("one thread event for the new thread on claude's story: %+v", got)
	}
	if none := f.threadChanges(t, Reader{Agent: "codex"}, false); len(none) != 0 {
		t.Errorf("a reader with no part in it hears nothing: %+v", none)
	}
}

// ADR-0211 §5: read in the orchestrator's role, a planner's question that
// awaits the operator is one thread event saying so; read outside it, it is
// none; and the orchestrator's own entry on it is no news to it.
func TestAPlannersQuestionAwaitsTheOperatorInTheOrchestratorsRole(t *testing.T) {
	f := setup(t)
	f.repo.Manifest.Owner = "alex"
	other := f.storyIn(t, "Other", []string{"docs/other"})
	orch := Reader{Agent: "orchestrator"}
	f.threadChanges(t, orch, true) // the first look sets the cursor
	f.threadChanges(t, Reader{Agent: "claude"}, false)

	f.clock = t0.Add(10 * time.Minute)
	planner := "planner-" + other.ID
	th := f.openAt(t, "Split it?", other.ID, planner, t0.Add(5*time.Minute))
	got := f.threadChanges(t, orch, true)
	if len(got) != 1 || got[0].ID != th.ID || got[0].To != "operator" || got[0].By != planner || got[0].Fields[FieldAwaits] != "operator" || got[0].Fields[FieldOn] != other.ID {
		t.Fatalf("one thread event awaiting the operator: %+v", got)
	}
	want := th.ID + " Split it? awaits the operator: " + planner + " wrote on " + other.ID + "; read it with thread_get and answer it with thread_reply"
	if got[0].Summary != want {
		t.Errorf("summary:\n%s\nwant\n%s", got[0].Summary, want)
	}
	if none := f.threadChanges(t, Reader{Agent: "claude"}, false); len(none) != 0 {
		t.Errorf("outside the orchestrator's role the operator's thread is none of the reader's: %+v", none)
	}

	f.clock = t0.Add(20 * time.Minute)
	f.replyAt(t, th.ID, "orchestrator", t0.Add(15*time.Minute))
	if Summarize(f.repo, orch, mustThread(t, f, th.ID)).Awaiting != "operator" {
		t.Fatal("the orchestrator's escalation still awaits the operator")
	}
	if own := f.threadChanges(t, orch, true); len(own) != 0 {
		t.Errorf("the orchestrator's own entry is no news to it: %+v", own)
	}
}

// ADR-0211 §5: no thread event for the reader's own entry, a resolved
// thread, or a thread that awaits another agent.
func TestNoThreadEventForTheReadersOwnEntryAResolvedThreadOrAnothers(t *testing.T) {
	f := setup(t)
	f.repo.Manifest.Owner = "alex"
	other := f.storyIn(t, "Other", []string{"docs/other"})
	claude := Reader{Agent: "claude", Own: f.story.ID}
	f.threadChanges(t, claude, false) // the first look sets the cursor

	f.clock = t0.Add(20 * time.Minute)
	answered := f.openAt(t, "Answered", f.story.ID, "alex", t0.Add(11*time.Minute))
	f.replyAt(t, answered.ID, "claude", t0.Add(12*time.Minute))
	resolved := f.openAt(t, "Resolved", f.story.ID, "alex", t0.Add(13*time.Minute))
	if _, err := threads.Resolve(f.repo, resolved.ID, "alex", "settled", t0.Add(14*time.Minute)); err != nil {
		t.Fatal(err)
	}
	another := f.openAt(t, "Another's", other.ID, "alex", t0.Add(15*time.Minute))
	f.replyAt(t, f.openAt(t, "Codex's", other.ID, "codex", t0.Add(16*time.Minute)).ID, "alex", t0.Add(17*time.Minute))
	if got := Summarize(f.repo, claude, mustThread(t, f, another.ID)).Awaiting; got != "other" {
		t.Fatalf("the thread on another story awaits another: %s", got)
	}

	if got := f.threadChanges(t, claude, false); len(got) != 0 {
		t.Errorf("no thread event for claude's own entry, a resolved thread, or another's: %+v", got)
	}
}

// An entry stamped after the reader's now, by a writer whose clock is ahead,
// is told once, when the reader's clock reaches it, not on every look before.
func TestAThreadEntryAheadOfTheReadersClockIsToldOnceItsTimeComes(t *testing.T) {
	f := setup(t)
	claude := Reader{Agent: "claude", Own: f.story.ID}
	f.clock = t0.Add(10 * time.Minute)
	f.threadChanges(t, claude, false) // the first look sets the cursor
	th := f.openAt(t, "Ahead", f.story.ID, "alex", t0.Add(12*time.Minute))
	for range 2 {
		if early := f.threadChanges(t, claude, false); len(early) != 0 {
			t.Fatalf("not yet: %+v", early)
		}
	}
	f.clock = t0.Add(13 * time.Minute)
	if got := f.threadChanges(t, claude, false); len(got) != 1 || got[0].ID != th.ID {
		t.Fatalf("told once its time has come: %+v", got)
	}
	if again := f.threadChanges(t, claude, false); len(again) != 0 {
		t.Errorf("and not again: %+v", again)
	}
}

// recommendAt adds a recommendation by author to the thread id at at.
func (f *fixture) recommendAt(t *testing.T, id, author string, at time.Time) {
	t.Helper()
	if _, err := threads.ReplyWith(f.repo, id, author, "B, because.", at, threads.Marks{Recommendation: true}); err != nil {
		t.Fatal(err)
	}
}

// awaitingYou are the thread changes among events that await the reader.
func awaitingYou(events []Event) []Event {
	var out []Event
	for _, e := range events {
		if e.To == "you" {
			out = append(out, e)
		}
	}
	return out
}

// ADR-0407 § 3, S-1063 criterion 2: a reply on a thread reaches its owner as
// one thread change, for each kind of owner: the story's agent on a thread on
// its story that its planner opened, the orchestrator, a planner on a story
// not yet started, and a project role's run, each on a thread it opened. The
// owner's own entry is no news to it, and a recommendation that awaits the
// operator reaches no owner, read in the orchestrator's role or not.
func TestAReplyReachesTheThreadsOwnerOfEachKind(t *testing.T) {
	for _, owner := range []string{"story", "orchestrator", "planner", "role"} {
		t.Run(owner, func(t *testing.T) {
			f := setup(t)
			f.repo.Manifest.Owner = "alex"
			roles := filepath.Join(f.repo.Root, "design", "workflows", "roles")
			if err := os.MkdirAll(roles, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(roles, "reviewer.md"), []byte("---\nname: reviewer\n---\n\n# Reviewer\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			planned := f.storyIn(t, "Planned", []string{"docs/planned"})
			var r Reader
			var on, opener string
			operator := false
			switch owner {
			case "story":
				r, on, opener = Reader{Agent: "agent-" + f.story.ID, Own: f.story.ID}, f.story.ID, "planner-"+f.story.ID
			case "orchestrator":
				r, on, opener, operator = Reader{Agent: "orchestrator"}, f.epic.ID, "orchestrator", true
			case "planner":
				r, on, opener = Reader{Agent: "planner-" + planned.ID}, planned.ID, "planner-"+planned.ID
			case "role":
				r, on, opener = Reader{Agent: "reviewer-" + f.epic.ID}, f.epic.ID, "reviewer-"+f.epic.ID
			}
			th := f.openAt(t, "Which way?", on, opener, t0.Add(5*time.Minute))
			if r.Agent != opener {
				f.replyAt(t, th.ID, r.Agent, t0.Add(6*time.Minute))
			}
			if o := threads.OwnerOf(f.repo, mustThread(t, f, th.ID)); !r.is(o) {
				t.Fatalf("%s owns the thread: %+v", r.Agent, o)
			}
			f.clock = t0.Add(10 * time.Minute)
			if got := awaitingYou(f.threadChanges(t, r, operator)); len(got) != 0 {
				t.Fatalf("the owner's own entry is no news to it: %+v", got)
			}

			at := t0.Add(15 * time.Minute)
			f.replyAt(t, th.ID, "alex", at)
			f.clock = t0.Add(20 * time.Minute)
			got := awaitingYou(f.threadChanges(t, r, operator))
			if len(got) != 1 || got[0].ID != th.ID || got[0].By != "alex" || got[0].At != at.Format(workitem.TimeFormat) || got[0].Fields[FieldAwaits] != r.Agent || got[0].Fields[FieldOn] != on {
				t.Fatalf("one thread change for the reply, awaiting the owner: %+v", got)
			}

			f.replyAt(t, th.ID, r.Agent, t0.Add(25*time.Minute))
			f.recommendAt(t, th.ID, "codex", t0.Add(30*time.Minute))
			f.clock = t0.Add(35 * time.Minute)
			if got := awaitingYou(f.threadChanges(t, r, operator)); len(got) != 0 {
				t.Errorf("a pending recommendation reaches no owner: %+v", got)
			}
			if got := Summarize(f.repo, r, mustThread(t, f, th.ID)).Awaiting; got != "operator" {
				t.Errorf("the pending recommendation awaits the operator: %s", got)
			}
		})
	}
}

// ADR-0407 § 1: the opener that owns a thread takes part in it even when its
// participants do not name it, and an opener that owns none, flai, does not.
func TestAnOpenerThatOwnsTheThreadTakesPartInIt(t *testing.T) {
	f := setup(t)
	f.repo.Manifest.Owner = "alex"
	th := f.openAt(t, "Which way?", f.epic.ID, "orchestrator", t0)
	f.replyAt(t, th.ID, "alex", t0.Add(time.Minute))
	th = mustThread(t, f, th.ID)
	th.Participants = []string{"alex"}
	if got := Summarize(f.repo, Reader{Agent: "orchestrator"}, th).Awaiting; got != "you" {
		t.Errorf("the orchestrator owns the thread it opened: %s", got)
	}
	notice := f.openAt(t, "Notice", f.epic.ID, "flai", t0)
	f.replyAt(t, notice.ID, "alex", t0.Add(time.Minute))
	notice = mustThread(t, f, notice.ID)
	notice.Participants = []string{"alex"}
	if got := Summarize(f.repo, Reader{Agent: "flai"}, notice).Awaiting; got == "you" {
		t.Errorf("flai's own thread has no owner: %s", got)
	}
}

// S-1136 criterion 3, ADR-0433 §5: the delegate's decision is one thread event
// for the agent that asked, with a recommendation pending or with none, and
// none for the orchestrator, which reads for the operator.
func TestADecisionIsOneThreadEventForTheAgentThatAsked(t *testing.T) {
	for _, recommended := range []bool{false, true} {
		for _, on := range []string{"story", "document"} {
			t.Run(fmt.Sprintf("on a %s, recommended %t", on, recommended), func(t *testing.T) {
				f := setup(t)
				f.repo.Manifest.Owner = "alex"
				anchor := f.story.ID
				if on == "document" {
					anchor = "design/system"
				}
				asker, orch := Reader{Agent: "agent-" + f.story.ID, Own: f.story.ID}, Reader{Agent: "orchestrator"}
				th := f.openAt(t, "Which way?", anchor, asker.Agent, t0.Add(time.Minute))
				if recommended {
					f.recommendAt(t, th.ID, "codex", t0.Add(2*time.Minute))
				}
				f.clock = t0.Add(5 * time.Minute)
				if got := f.threadChanges(t, orch, true); len(got) != 1 || got[0].To != "operator" {
					t.Fatalf("the question awaits the operator: %+v", got)
				}
				f.threadChanges(t, asker, false)

				at := t0.Add(6 * time.Minute)
				f.decideAt(t, th.ID, at)
				f.clock = t0.Add(10 * time.Minute)
				if got := f.threadChanges(t, orch, true); len(got) != 0 {
					t.Errorf("the decided thread is told to the orchestrator: %+v", got)
				}
				got := f.threadChanges(t, asker, false)
				if len(got) != 1 || got[0].ID != th.ID || got[0].To != "you" || got[0].By != threads.Delegate || got[0].At != at.Format(workitem.TimeFormat) || got[0].Fields[FieldAwaits] != asker.Agent {
					t.Fatalf("one thread event for the agent that asked: %+v", got)
				}
				f.clock = t0.Add(15 * time.Minute)
				if again := f.threadChanges(t, asker, false); len(again) != 0 {
					t.Errorf("a second read reports it no more: %+v", again)
				}

				f.replyAt(t, th.ID, asker.Agent, t0.Add(16*time.Minute))
				f.clock = t0.Add(20 * time.Minute)
				if got := f.threadChanges(t, orch, true); len(got) != 1 || got[0].To != "operator" || got[0].By != asker.Agent {
					t.Errorf("the agent asked again, which awaits the operator: %+v", got)
				}
			})
		}
	}
}

// S-1136 criterion 3: an entry by an author named delegate that is no decision
// is an event for nobody, and one written before the question was told does
// not take the question's place.
func TestAnUnmarkedEntryByDelegateIsNoThreadEvent(t *testing.T) {
	for _, recommended := range []bool{false, true} {
		t.Run(fmt.Sprintf("recommended %t", recommended), func(t *testing.T) {
			f := setup(t)
			f.repo.Manifest.Owner = "alex"
			asker, orch := Reader{Agent: "agent-" + f.story.ID, Own: f.story.ID}, Reader{Agent: "orchestrator"}
			for _, r := range []Reader{asker, orch} {
				f.threadChanges(t, r, r == orch) // the first look sets the cursor
			}
			by, at := asker.Agent, t0.Add(2*time.Minute)
			th := f.openAt(t, "Which way?", f.story.ID, asker.Agent, at)
			if recommended {
				by, at = "codex", t0.Add(3*time.Minute)
				f.recommendAt(t, th.ID, by, at)
			}
			f.replyAt(t, th.ID, threads.Delegate, t0.Add(4*time.Minute))
			f.clock = t0.Add(5 * time.Minute)
			if got := f.threadChanges(t, orch, true); len(got) != 1 || got[0].To != "operator" || got[0].By != by || got[0].At != at.Format(workitem.TimeFormat) {
				t.Errorf("the entry before the delegate's is the one told: %+v", got)
			}

			f.replyAt(t, th.ID, threads.Delegate, t0.Add(6*time.Minute))
			f.clock = t0.Add(10 * time.Minute)
			for _, r := range []Reader{asker, orch} {
				if got := f.threadChanges(t, r, r == orch); len(got) != 0 {
					t.Errorf("the delegate's unmarked entry is told to %s: %+v", r.Agent, got)
				}
			}
		})
	}
}

// ADR-0433 §§ 2, 7: a leave, for each of its reasons, and a decision whose act
// waits are no thread event for the agent that asked, with a recommendation
// pending or with none, and the operator's entry after it is one.
func TestALeaveAndAnActThatWaitsAreNoThreadEventUntilTheOperatorWrites(t *testing.T) {
	entries := map[string]func(f *fixture, t *testing.T, id string, at time.Time){
		"an act that waits": func(f *fixture, t *testing.T, id string, at time.Time) { f.decideWithActAt(t, id, at) },
	}
	for reason, opt := range leaves {
		entries["a leave for "+reason] = func(f *fixture, t *testing.T, id string, at time.Time) { f.leaveAt(t, id, opt, at) }
	}
	for name, write := range entries {
		for _, recommended := range []bool{false, true} {
			for _, on := range []string{"story", "document"} {
				t.Run(fmt.Sprintf("%s, on a %s, recommended %t", name, on, recommended), func(t *testing.T) {
					f := setup(t)
					f.repo.Manifest.Owner = "alex"
					f.hostOff(t)
					anchor := f.story.ID
					if on == "document" {
						anchor = "design/system"
					}
					asker, orch := Reader{Agent: "agent-" + f.story.ID, Own: f.story.ID}, Reader{Agent: "orchestrator"}
					th := f.openAt(t, "Which way?", anchor, asker.Agent, t0.Add(time.Minute))
					if recommended {
						f.recommendAt(t, th.ID, "codex", t0.Add(2*time.Minute))
					}
					f.clock = t0.Add(5 * time.Minute)
					for _, r := range []Reader{asker, orch} {
						f.threadChanges(t, r, r == orch)
					}

					write(f, t, th.ID, t0.Add(6*time.Minute))
					f.clock = t0.Add(10 * time.Minute)
					for _, r := range []Reader{asker, orch} {
						if got := f.threadChanges(t, r, r == orch); len(got) != 0 {
							t.Errorf("it is told to %s: %+v", r.Agent, got)
						}
					}

					at := t0.Add(11 * time.Minute)
					f.replyAt(t, th.ID, "alex", at)
					f.clock = t0.Add(15 * time.Minute)
					got := f.threadChanges(t, asker, false)
					if len(got) != 1 || got[0].ID != th.ID || got[0].To != "you" || got[0].By != "alex" || got[0].At != at.Format(workitem.TimeFormat) {
						t.Errorf("one thread event once the operator wrote: %+v", got)
					}
					if got := f.threadChanges(t, orch, true); len(got) != 0 {
						t.Errorf("the operator's own entry awaits them: %+v", got)
					}
				})
			}
		}
	}
}

// mustThread reads the thread id again.
func mustThread(t *testing.T, f *fixture, id string) *threads.Thread {
	t.Helper()
	th, err := threads.Get(f.repo, id)
	if err != nil {
		t.Fatal(err)
	}
	return th
}

// ADR-0436: a thread resolved while the act of a decision on it waited for the
// operator is told its owner once, in words that say that it is resolved, and
// nobody else; the owner's own resolve is no news to it.
func TestAResolveThatEndsTheWaitForAnActIsToldTheOwnerOnce(t *testing.T) {
	f := setup(t)
	owner := Reader{Agent: workitem.ActivityOrchestrator}
	story := f.storyIn(t, "Not started", []string{"docs/not-started"})
	f.clock = t0.Add(time.Minute)
	f.threadChanges(t, owner, true)
	asks := func(title string, resolver string, at time.Time) string {
		th := f.openAt(t, title, story.ID, owner.Agent, at)
		f.decideWithActAt(t, th.ID, at.Add(time.Minute))
		if _, err := threads.Resolve(f.repo, th.ID, resolver, "", at.Add(2*time.Minute)); err != nil {
			t.Fatal(err)
		}
		return th.ID
	}
	id := asks("Buy a host?", "alex", t0.Add(2*time.Minute))
	asks("Buy another?", owner.Agent, t0.Add(6*time.Minute))
	f.clock = t0.Add(10 * time.Minute)
	if got := f.threadChanges(t, Reader{Agent: "claude", Own: f.story.ID}, false); len(got) != 0 {
		t.Errorf("another agent is told: %+v", got)
	}
	got := f.threadChanges(t, owner, true)
	if len(got) != 1 {
		t.Fatalf("one event for its owner: %+v", got)
	}
	e := got[0]
	if e.ID != id || e.To != "you" || e.By != "alex" || e.Cause != story.ID || e.Fields[FieldAwaits] != owner.Agent || e.Fields[FieldOn] != story.ID ||
		!strings.Contains(e.Summary, "was decided and is resolved now, by alex") || strings.Contains(e.Summary, "awaits") {
		t.Errorf("the event: %+v %v %q", e.Change, e.Fields, e.Summary)
	}
	f.clock = t0.Add(11 * time.Minute)
	if again := f.threadChanges(t, owner, true); len(again) != 0 {
		t.Errorf("told again: %+v", again)
	}
}
