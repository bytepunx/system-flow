package mcpserver

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/guard"
	"github.com/bytepunx/system-flow/flai/internal/hostapi"
	"github.com/bytepunx/system-flow/flai/internal/threads"
)

// asDelegate gives the server the session flai serve starts the delegate with,
// whose host action is on.
func asDelegate(o *Options) {
	o.Agent, o.Role, o.StartedBy = threads.Delegate, guard.RoleDecide, guard.StartedByServe
	o.HostAction = func(action, _ string) (bool, error) { return action == hostapi.ActionDelegate, nil }
}

// routineDecision is a decision of the routine class on the thread id.
func routineDecision(id string) map[string]any {
	return map[string]any{"id": id, "answer": "Nine metres.", "verdict": "Nine metres.", "classes": []string{"routine"}, "reason": "It fits."}
}

// S-1136 criterion 3: the delegate's decision ends the wait of the story's
// agent that asked. While its question is open wait_for_events tells it to
// end; once it is decided the agent holds as it does on the operator's
// answer, and its inbox lists the thread as answered.
func TestTheDelegatesDecisionAnswersTheAgentThatAsked(t *testing.T) {
	t.Parallel()
	f, d := storysAgent(t)
	th := f.ask(t, f.story.ID)
	if out := f.endsAtOnce(t, d); !strings.Contains(out["why"].(string), th.ID) {
		t.Fatalf("why does not name %s: %v", th.ID, out)
	}
	*f.clock = f.clock.Add(time.Minute)
	out, failed := f.as(t, asDelegate, asStory("")).call(t, "thread_decide", routineDecision(th.ID))
	if failed != "" || out["status"] != "answered" {
		t.Fatalf("thread_decide: %v %s", out, failed)
	}
	got, _ := f.call(t, "thread_get", map[string]any{"id": th.ID})
	entries := got["entry_list"].([]any)
	last := entries[len(entries)-1].(map[string]any)
	if d, _ := last["decision"].(map[string]any); last["author"] != threads.Delegate || d["verdict"] != "Nine metres." {
		t.Errorf("thread_get's newest entry: %v", last)
	}
	if in, failed := f.call(t, "inbox", map[string]any{}); failed != "" || in["awaiting_you"].(float64) != 1 {
		t.Errorf("the decision does not reach the agent that asked: %v %s", in, failed)
	}
	f.holds(t, d)
}

// ADR-0433 §§ 6, 7: neither a leave nor a decision whose act waits for the
// operator answers the agent that asked: its question stays open, so
// wait_for_events still tells it to end, and its inbox lists no answer.
func TestALeaveAndAWaitingActAnswerNobody(t *testing.T) {
	t.Parallel()
	for form, in := range map[string]map[string]any{
		"left":        {"leave": true, "reason": "It asks to widen my role file."},
		"waiting_act": {"answer": "Buy it.", "verdict": "Buy it.", "classes": []string{"spend"}, "reason": "It fits.", "act": "Order it."},
	} {
		t.Run(form, func(t *testing.T) {
			t.Parallel()
			f, d := storysAgent(t)
			th := f.ask(t, f.story.ID)
			*f.clock = f.clock.Add(time.Minute)
			in["id"] = th.ID
			out, failed := f.as(t, asDelegate, asStory("")).call(t, "thread_decide", in)
			if failed != "" || out["status"] != "open" || out[form] == nil {
				t.Fatalf("thread_decide: %v %s", out, failed)
			}
			if in, failed := f.call(t, "inbox", map[string]any{}); failed != "" || in["awaiting_you"].(float64) != 0 {
				t.Errorf("the agent that asked is told of an answer: %v %s", in, failed)
			}
			if out := f.endsAtOnce(t, d); !strings.Contains(out["why"].(string), th.ID) {
				t.Errorf("why does not name %s: %v", th.ID, out)
			}
		})
	}
}

// S-1136 criterion 5: the classes are read at each decision, so one the
// operator turns off while the server runs refuses the next decision of it,
// and a manifest that does not read refuses every one. Nothing is written.
func TestThreadDecideReadsTheClassesAtEachDecision(t *testing.T) {
	t.Parallel()
	f := setupWith(t, asDelegate)
	path := filepath.Join(f.repo.Root, "system-flow.yaml")
	was, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	ask := func() *threads.Thread {
		th, err := threads.New(f.repo, threads.NewOptions{Title: "How long?", On: f.story.ID, Author: "claude", Text: "How long?", Now: *f.clock})
		if err != nil {
			t.Fatal(err)
		}
		return th
	}
	if _, failed := f.call(t, "thread_decide", routineDecision(ask().ID)); failed != "" {
		t.Fatalf("with every class on: %s", failed)
	}
	th := ask()
	before, _ := os.ReadFile(th.Path)
	for text, want := range map[string]string{
		string(was) + "roles:\n  delegate:\n    permissions:\n      routine: false\n": "roles.delegate.permissions.routine is not on",
		"version: [": "cannot be read",
	} {
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, failed := f.call(t, "thread_decide", routineDecision(th.ID)); !strings.Contains(failed, want) {
			t.Errorf("under the manifest\n%s\nthe decision is answered %q, want %q", text, failed, want)
		}
	}
	if after, _ := os.ReadFile(th.Path); string(after) != string(before) {
		t.Errorf("a refused decision wrote:\n%s", after)
	}
}

// S-1136 criterion 4: the tool takes the session's role and mark from the
// server's options alone: an agent's name makes no delegate, and neither the
// role nor flai serve's mark does alone.
func TestThreadDecideGoesByTheSessionAndNotByItsName(t *testing.T) {
	t.Parallel()
	f := setup(t)
	th := f.ask(t, f.story.ID)
	before, _ := os.ReadFile(th.Path)
	for name, c := range map[string]struct {
		with func(*Options)
		want string
	}{
		"its name":   {func(*Options) {}, "answer " + th.ID + " yourself with flai thread reply"},
		"its role":   {asRole(guard.RoleDecide), "ask on " + th.ID},
		"the mark":   {func(o *Options) { o.StartedBy = guard.StartedByServe }, "ask on " + th.ID},
		"its story":  {asStory(f.story.ID), "ask on " + th.ID},
		"other role": {func(o *Options) { o.Role, o.StartedBy = guard.RoleOrchestrate, guard.StartedByServe }, "ask on " + th.ID},
	} {
		g := f.as(t, func(o *Options) { o.Agent = threads.Delegate }, c.with)
		if _, failed := g.call(t, "thread_decide", routineDecision(th.ID)); !strings.Contains(failed, c.want) {
			t.Errorf("a session with only %s: %q, want it refused with %q", name, failed, c.want)
		}
	}
	if after, _ := os.ReadFile(th.Path); string(after) != string(before) {
		t.Errorf("a refused session wrote:\n%s", after)
	}
}

// The tool's description gives the limits of a decision's summary, as the
// threads package has them, before an agent writes one (ADR-0433 § 11).
func TestThreadDecidesDescriptionGivesTheSummaryLimits(t *testing.T) {
	t.Parallel()
	for _, want := range []string{
		fmt.Sprintf("verdict is one line of at most %d words with no ID in it", threads.VerdictWords),
		fmt.Sprintf("reason has at most %d words", threads.ReasonWords),
	} {
		if !strings.Contains(threadDecideDescription, want) {
			t.Errorf("the description lacks %q:\n%s", want, threadDecideDescription)
		}
	}
}
