package threads

import (
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// aPurchase is a decision whose act only the operator can carry out.
func aPurchase() DecideOptions {
	opt := anAnswer()
	opt.Act = "Buy the second host,\nand tell us its name."
	return opt
}

// ADR-0433 § 7: a decision that names an act is made, and until the operator
// writes the thread stays open and theirs, with nobody answered, whoever else
// writes on it.
func TestADecisionWithAnActAwaitsTheOperator(t *testing.T) {
	for _, recommended := range []bool{false, true} {
		p := newDecided(t)
		setStatus(t, p.story, "in-progress")
		th := p.ask()
		if recommended {
			p.recommend(th.ID)
		}
		since := p.at
		if _, err := Decide(p.r, th.ID, aPurchase(), p.next()); err != nil {
			t.Fatal(err)
		}
		decided := p.at.Format(time.RFC3339)
		waits := func(when string) {
			t.Helper()
			back, err := Get(p.r, th.ID)
			if err != nil {
				t.Fatal(err)
			}
			lintClean(t, p.r, back)
			d := back.WaitingAct(p.r)
			if d == nil || d.At != decided || d.Decision.Act != aPurchase().Act || d.Decision.NoAct || View(p.r, back)["waiting_act"] == nil {
				t.Fatalf("%s: the act does not wait: %+v", when, d)
			}
			newest, _ := back.Newest()
			if back.Status != "open" || newest.Decision != nil || !back.AwaitsAnswerTo(p.r, p.agent) || back.AwaitsAnswerTo(p.r, "agent-S-9999") {
				t.Errorf("%s: %s, newest %+v", when, back.Status, newest)
			}
			if got, err := Answered(p.r, p.story.ID, []string{p.agent}); err != nil || len(got) != 0 {
				t.Errorf("%s: the agent is answered: %+v %v", when, got, err)
			}
			if _, e := ReplyToOwner(p.r, back); e != nil {
				t.Errorf("%s: a reply to the owner: %+v", when, e)
			}
			if got, err := OperatorReplies(p.r, p.story.ID, since); err != nil || len(got) != 0 {
				t.Errorf("%s: the operator's reply: %+v %v", when, got, err)
			}
			p.refused(when, th.ID, anAnswer(), "the act it named waits for the operator")
			p.notLeft(when, th.ID, LeaveOptions{Reason: "r"}, "the act it named waits for the operator")
		}
		waits("decided")
		p.reply(th.ID, "flai", "A notice.")
		p.reply(th.ID, Delegate, "That one.")
		waits("after notices")
		p.reply(th.ID, p.agent, "How long will it take?")
		waits("after the agent wrote")
		p.recommend(th.ID)
		if _, err := ConfirmByTimeout(p.r, th.ID, time.Second, p.next()); err == nil {
			t.Error("the timeout confirms over an act that waits")
		}

		p.reply(th.ID, "alex", "Bought.")
		back, _ := Get(p.r, th.ID)
		if back.WaitingAct(p.r) != nil || back.Status != "answered" || back.AwaitsAnswerTo(p.r, p.agent) {
			t.Errorf("after the operator wrote: %s, act %+v", back.Status, back.WaitingAct(p.r))
		}
		if got, err := Answered(p.r, p.story.ID, []string{p.agent}); err != nil || len(got) != 1 || got[0].Entry.Text != "Bought." {
			t.Errorf("after the operator wrote, answered: %+v %v", got, err)
		}
		if _, e := ReplyToOwner(p.r, back); e == nil || e.Author != "alex" {
			t.Errorf("after the operator wrote, the reply to the owner: %+v", e)
		}
		if got, err := OperatorReplies(p.r, p.story.ID, since); err != nil || len(got) != 1 {
			t.Errorf("after the operator wrote, their reply: %+v %v", got, err)
		}

		p.reply(th.ID, p.agent, "And then?")
		p.decide(th.ID, anAnswer())
	}
}

// The operator's resolve ends the wait for an act, and a thread opened again
// after it is a new question.
func TestResolvingAThreadEndsTheWaitForItsAct(t *testing.T) {
	p := newDecided(t)
	th := p.ask()
	if _, err := Decide(p.r, th.ID, aPurchase(), p.next()); err != nil {
		t.Fatal(err)
	}
	if _, err := Resolve(p.r, th.ID, "alex", "", p.next()); err != nil {
		t.Fatal(err)
	}
	back, _ := Get(p.r, th.ID)
	if back.WaitingAct(p.r) != nil {
		t.Error("the act of a resolved thread waits")
	}
	p.reply(th.ID, p.agent, "And then?")
	if back, _ = Get(p.r, th.ID); back.WaitingAct(p.r) != nil {
		t.Error("the act waits on a thread opened again")
	}
	p.decide(th.ID, anAnswer())
}

// ADR-0436: a resolve that ends the wait for an act answers the story with the
// decision, whoever resolves, once, and also on a thread flai opened again
// after it. The story's agent knows, flai does no act, and a resolve of any
// other thread answers nothing.
func TestAResolveThatEndsTheWaitForAnActIsAnAnswerToTheStory(t *testing.T) {
	for name, c := range map[string]struct {
		by   string
		act  bool
		want bool
	}{
		"the operator":            {"alex", true, true},
		"the orchestrator":        {"orchestrator", true, true},
		"the story's agent":       {"", true, false},
		"its sub-agent":           {"-T-0001", true, false},
		"who moved it to start":   {"builder", true, false},
		"flai":                    {"flai", true, false},
		"flai serve":              {TimeoutAuthor, true, false},
		"the operator, of no act": {"alex", false, false},
	} {
		t.Run(name, func(t *testing.T) {
			p := newDecided(t)
			p.story.Transitions = append(p.story.Transitions, workitem.Transition{To: workitem.InProgress, At: p.next().Format(workitem.TimeFormat), By: "builder"})
			p.story.Status = workitem.InProgress
			if err := p.r.Save(p.story); err != nil {
				t.Fatal(err)
			}
			th := p.ask()
			by := c.by
			if by == "" || by[0] == '-' {
				by = p.agent + by
			}
			if c.act {
				if _, err := Decide(p.r, th.ID, aPurchase(), p.next()); err != nil {
					t.Fatal(err)
				}
			}
			decided := p.next()
			if _, err := Resolve(p.r, th.ID, by, "", p.next()); err != nil {
				t.Fatal(err)
			}
			since := decided.Add(-time.Second) // the story came to wait after the decision
			got, err := OperatorReplies(p.r, p.story.ID, since)
			if err != nil || (len(got) == 1) != c.want || c.want && (got[0].Entry.Decision == nil || got[0].FlaiAfter) {
				t.Fatalf("replies %+v %v, want one: %v", got, err, c.want)
			}
			if !c.want {
				return
			}
			if got, err := OperatorReplies(p.r, p.story.ID, p.next()); err != nil || len(got) != 0 {
				t.Errorf("a resolve before the story came to wait is a reply: %+v %v", got, err)
			}
			p.reply(th.ID, "flai", "It is not sent back: it is blocked.")
			if got, err := OperatorReplies(p.r, p.story.ID, since); err != nil || len(got) != 1 || !got[0].FlaiAfter {
				t.Errorf("after flai's note: %+v %v", got, err)
			}
		})
	}
}

// A reply that reads as a resolve would end the wait for an act, so flai
// refuses it from anyone but the operator, whose word ends the wait anyway, and
// takes it once no act waits.
func TestAReplyThatReadsAsAResolveEndsNoWaitForAnAct(t *testing.T) {
	p := newDecided(t)
	th := p.ask()
	p.reply(th.ID, "orchestrator", "Resolved: no act waits here.")
	p.reply(th.ID, p.agent, "No, which?")
	if _, err := Decide(p.r, th.ID, aPurchase(), p.next()); err != nil {
		t.Fatal(err)
	}
	for _, text := range []string{"Resolved.", " Resolved: it was ordered."} {
		if _, err := Reply(p.r, th.ID, "orchestrator", text, p.next()); err == nil || !strings.Contains(err.Error(), "flai thread resolve") {
			t.Errorf("%q: %v", text, err)
		}
	}
	back, _ := Get(p.r, th.ID)
	if back.WaitingAct(p.r) == nil {
		t.Error("the act no longer waits")
	}
	p.reply(th.ID, "alex", "Resolved: it was ordered.")
	if back, _ = Get(p.r, th.ID); back.WaitingAct(p.r) != nil {
		t.Error("the act waits after the operator wrote")
	}
}

// ADR-0433 § 7, ADR-0345: a thread marked for the operator alone, by its
// opener or on its recommendation, is decided when the decision says what act
// it leaves them, or that it leaves none, and a waiver ask needs neither. A
// thread with no mark may say either.
func TestAThreadMarkedForTheOperatorAloneIsDecided(t *testing.T) {
	p := newDecided(t)
	byOpener := func() string {
		th, err := New(p.r, NewOptions{Title: "A second host", On: p.story.ID, Author: p.agent, Text: "Buy one?", Now: p.next(), OperatorOnly: true})
		if err != nil {
			t.Fatal(err)
		}
		return th.ID
	}
	byRecommendation := func() string {
		id := p.ask().ID
		if _, err := ReplyWith(p.r, id, "orchestrator", "Buy it.", p.next(), Marks{Recommendation: true, OperatorOnly: true}); err != nil {
			t.Fatal(err)
		}
		return id
	}
	none := anAnswer()
	none.NoAct = true
	for name, open := range map[string]func() string{"by its opener": byOpener, "by its recommendation": byRecommendation, "unmarked": func() string { return p.ask().ID }} {
		if name != "unmarked" {
			p.refused(name, open(), anAnswer(), "marked for the operator alone", "name the act", "leaves none")
		}
		if e := p.decide(open(), none); e.Decision == nil || !e.Decision.NoAct || e.Decision.Act != "" {
			t.Errorf("%s, with no act: %+v", name, e.Decision)
		}
		id := open()
		if _, err := Decide(p.r, id, aPurchase(), p.next()); err != nil {
			t.Fatal(err)
		}
		if back, _ := Get(p.r, id); back.WaitingAct(p.r) == nil {
			t.Errorf("%s: the act does not wait", name)
		}
	}
	p.manifest("      spend: false\n")
	spend := none
	spend.Classes = []string{"spend"}
	p.refused("its class off", byOpener(), spend, "does not decide")
}

// An act flai cannot record is refused, and so is any on a permission prompt.
func TestAnActThatIsRefused(t *testing.T) {
	p := newDecided(t)
	th := p.ask()
	both := aPurchase()
	both.NoAct = true
	p.refused("an act and none", th.ID, both, "do one of the two")
	secret := aPurchase()
	secret.Act = "Log in with ghp_" + strings.Repeat("a1B2", 9)
	p.refused("a secret", th.ID, secret, "act has a secret's shape")
	line := aPurchase()
	line.Act = "x\nReason: y"
	p.refused("a paragraph", th.ID, line, `begins with "Reason:"`)
	prompt, err := New(p.r, NewOptions{Title: "Allow Write .mcp.json?", On: p.story.ID, Author: p.agent, Text: p.agent + " asks to Write `.mcp.json`", Now: p.next()})
	if err != nil {
		t.Fatal(err)
	}
	act := aPurchase()
	act.Classes = nil
	p.refused("a permission prompt", prompt.ID, act, "is a permission prompt")
}

// ADR-0436: a thread resolved while the act of a decision on it waited for the
// operator replies to its owner with the resolve, with a reason or without; it
// does not when the owner resolved it, once the operator had written on it, or
// when the decision named no act.
func TestAResolveThatEndsTheWaitForAnActIsAReplyToTheOwner(t *testing.T) {
	type step = func(p *decidedProject, id string)
	decides := func(opt DecideOptions) step {
		return func(p *decidedProject, id string) {
			if _, err := Decide(p.r, id, opt, p.next()); err != nil {
				p.t.Fatal(err)
			}
		}
	}
	writes := func(author string) step { return func(p *decidedProject, id string) { p.reply(id, author, "Noted.") } }
	resolves := func(author, reason string) step {
		return func(p *decidedProject, id string) {
			if author == "" {
				author = p.agent
			}
			if _, err := Resolve(p.r, id, author, reason, p.next()); err != nil {
				p.t.Fatal(err)
			}
		}
	}
	acts := decides(aPurchase())
	for name, c := range map[string]struct {
		steps []step
		want  string // the reply's text, "" for none
	}{
		"by the operator, without a word":       {[]step{acts, resolves("alex", "")}, "Resolved."},
		"by the operator, saying why":           {[]step{acts, resolves("alex", "Bought.")}, "Resolved: Bought."},
		"by another agent, after others' words": {[]step{acts, writes("flai"), writes("orchestrator"), resolves("orchestrator", "")}, "Resolved."},
		"by its owner":                          {[]step{acts, resolves("", "")}, ""},
		"once the operator had written":         {[]step{acts, writes("alex"), resolves("alex", "")}, ""},
		"with no act":                           {[]step{decides(anAnswer()), resolves("alex", "")}, ""},
		"never decided":                         {[]step{resolves("alex", "")}, ""},
	} {
		t.Run(name, func(t *testing.T) {
			p := newDecided(t)
			setStatus(t, p.story, "in-progress")
			id := p.ask().ID
			for _, s := range c.steps {
				s(p, id)
			}
			back, err := Get(p.r, id)
			if err != nil {
				t.Fatal(err)
			}
			all, err := RepliesToOwners(p.r)
			if err != nil {
				t.Fatal(err)
			}
			owner, e := ReplyToOwner(p.r, back)
			if c.want == "" {
				if e != nil || len(all) != 0 {
					t.Errorf("a reply: %+v, listed %+v", e, all)
				}
				return
			}
			if e == nil || e.Text != c.want || owner.Name != p.agent || len(all) != 1 || all[0].Thread != id || all[0].Entry.At != e.At {
				t.Errorf("the reply to %+v is %+v, listed %+v, want %q", owner, e, all, c.want)
			}
		})
	}
}
