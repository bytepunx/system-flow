package threads

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// not is an overrule flai takes from alex, for a case to change.
func not() OverruleOptions { return OverruleOptions{By: "alex", Answer: "No, this."} }

// overrule writes the overrule after checking it, and answers the thread as it
// reads back with its last entry.
func (p *decidedProject) overrule(id string, opt OverruleOptions) (*Thread, Entry) {
	p.t.Helper()
	at := p.next()
	was := p.file(id)
	would, err := CheckOverrule(p.r, id, opt, at)
	if err != nil || p.file(id) != was {
		p.t.Fatalf("the check of an overrule that is taken: %v, with the file\n%s", err, p.file(id))
	}
	if _, err := OverruleDecision(p.r, id, opt, at); err != nil {
		p.t.Fatal(err)
	}
	if p.file(id) != would.Marshal() {
		p.t.Errorf("the check answers\n%s\nand the overrule writes\n%s", would.Marshal(), p.file(id))
	}
	back := p.get(id)
	lintClean(p.t, p.r, back)
	if err := back.Validate(); err != nil {
		p.t.Error(err)
	}
	es := back.Entries()
	e := es[len(es)-1]
	if e.Author != opt.By || e.Overrule == nil || e.Decision != nil || e.Recommendation || e.Confirms() || Resolves(e) || !contains(back.Participants, opt.By) {
		p.t.Fatalf("the entry reads back as %+v, with the participants %v", e, back.Participants)
	}
	return back, e
}

// notOverruled checks that the overrule is refused with each of want, by
// CheckOverrule too, and that the thread's file is as it was.
func (p *decidedProject) notOverruled(name, id string, opt OverruleOptions, want ...string) {
	p.t.Helper()
	was := p.file(id)
	at := p.next()
	_, err := OverruleDecision(p.r, id, opt, at)
	th, check := CheckOverrule(p.r, id, opt, at)
	if err == nil || check == nil || check.Error() != err.Error() || th != nil {
		p.t.Errorf("%s: %v, and the check says %v", name, err, check)
		return
	}
	for _, w := range want {
		if !strings.Contains(err.Error(), w) {
			p.t.Errorf("%s: refused with %q, want %q", name, err, w)
		}
	}
	if p.file(id) != was {
		p.t.Errorf("%s: a refused overrule changed the thread:\n%s", name, p.file(id))
	}
}

// get is the thread as its file has it.
func (p *decidedProject) get(id string) *Thread {
	p.t.Helper()
	th, err := Get(p.r, id)
	if err != nil {
		p.t.Fatal(err)
	}
	return th
}

// put gives the item a state, whatever state it is in.
func (p *decidedProject) put(id, to string) {
	p.t.Helper()
	it, err := p.r.Get(id)
	if err != nil {
		p.t.Fatal(err)
	}
	setStatus(p.t, it, to)
}

func (p *decidedProject) resolve(id, by string) {
	p.t.Helper()
	if _, err := Resolve(p.r, id, by, "", p.next()); err != nil {
		p.t.Fatal(err)
	}
}

// ADR-0433 § 10: an overrule of each kind of decision reads back with its
// fields, on an open thread and on one that was resolved, which opens again,
// and is the operator's answer to everyone who asks whether there is one.
func TestTheOperatorOverrulesADecision(t *testing.T) {
	for name, c := range map[string]struct {
		opt       DecideOptions
		recommend bool
	}{
		"a confirmation": {DecideOptions{Confirm: true, Verdict: "This one.", Classes: []string{"routine"}, Reason: "It fits."}, true},
		"an answer":      {anAnswer(), false},
		"an act":         {aPurchase(), false},
	} {
		for _, resolved := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s, resolved %v", name, resolved), func(t *testing.T) {
				p := newDecided(t)
				wipLint(t, p.r)
				p.put(p.story.ID, "in-progress")
				id := p.ask().ID
				if c.recommend {
					p.recommend(id)
				}
				if _, err := Decide(p.r, id, c.opt, p.next()); err != nil {
					t.Fatal(err)
				}
				decided := p.at.Format(workitem.TimeFormat)
				if resolved {
					p.resolve(id, p.agent)
				}
				if (p.get(id).WaitingAct(p.r) != nil) != (c.opt.Act != "" && !resolved) {
					t.Fatal("the act waits, or does not, before the overrule")
				}
				since := p.at
				opt := not()
				opt.Decision, opt.Preference = decided, "p-7"
				th, e := p.overrule(id, opt)
				want := Overrule{Of: EntryRef{At: decided, Author: Delegate}, Verdict: c.opt.Verdict, Answer: "No, this.", Preference: "P-07"}
				if *e.Overrule != want {
					t.Errorf("read back as %+v, want %+v", *e.Overrule, want)
				}
				text := "\n\n### " + e.At + " alex (overrule)\nOverrules: the decision of " + decided + " delegate: " + c.opt.Verdict + "\n\nAnswer: No, this.\n\nPreference: P-07\n\n" + forAgentLine + "\n"
				if !strings.HasSuffix(th.Body, text) {
					t.Errorf("written as\n%s\nwant it to end\n%s", th.Body, text)
				}
				if th.Status != "answered" || th.Updated != e.At {
					t.Errorf("the thread is %s, updated %s", th.Status, th.Updated)
				}

				if th.WaitingAct(p.r) != nil || th.ActResolved(p.r) != nil || th.PendingRecommendation() != nil || th.AwaitsAnswerTo(p.r, p.agent) || !th.OperatorAnsweredDecision(p.r) {
					t.Errorf("the thread is not answered: act %+v", th.WaitingAct(p.r))
				}
				if newest, _ := th.Newest(); newest.At != e.At {
					t.Errorf("the newest entry is %+v", newest)
				}
				if o, reply := ReplyToOwner(p.r, th); reply == nil || reply.At != e.At || reply.Overrule == nil || o.Name != p.agent {
					t.Errorf("the reply to the owner %+v is %+v", o, reply)
				}
				if all, err := RepliesToOwners(p.r); err != nil || len(all) != 1 || all[0].Entry.Overrule == nil || all[0].Decided {
					t.Errorf("the replies to owners: %+v %v", all, err)
				}
				if got, err := Answered(p.r, p.story.ID, []string{p.agent}); err != nil || len(got) != 1 || got[0].Entry.At != e.At || got[0].Describe() != "answered by alex at "+e.At {
					t.Errorf("answered: %+v %v", got, err)
				}
				p.put(p.story.ID, "review")
				if got, err := OperatorReplies(p.r, p.story.ID, since); err != nil || len(got) != 1 || got[0].Entry.Overrule == nil || got[0].Thread != id {
					t.Errorf("the operator's reply on a story in review: %+v %v", got, err)
				}

				p.refused("decided over the overrule", id, anAnswer(), "the operator wrote on "+id)
				p.reply(id, p.agent, "And then?")
				p.decide(id, anAnswer())
			})
		}
	}
}

// What the operator writes reads back as their words alone, whatever flai
// writes after it, and the entry passes the project's lint.
func TestTheAnswerOfAnOverruleReadsBackAlone(t *testing.T) {
	heading := "### 2026-09-17T21:01:00Z delegate (decision)"
	for name, c := range map[string]struct {
		answer, want string
		notes        []string
	}{
		"one line":                {" No, this.\n", "No, this.", []string{"The write of `.mcp.json` was allowed.", " ", "No commit has it since."}},
		"a list":                  {"No:\n\n- Here\n- There", "", []string{"A draft story follows."}},
		"a list alone":            {"1. Here\n2. There", "", nil},
		"one entry of a list":     {"- Here", "", nil},
		"a heading":               {"# No", "", nil},
		"a heading within":        {"No.\n\n#### Why\n\nIt costs more.", "", nil},
		"the heading of an entry": {"No.\n\n" + heading + "\nVerdict: That.", "No.\n\n\\" + heading + "\nVerdict: That.", []string{"It was:\n\n" + heading}},
		"a confirmation's words":  {"No.\n\n" + confirmPrefix + "2026-09-17T21:01:00Z orchestrator.", "", nil},
		"a resolve's words":       {"Resolved: no.\n\nResolved.", "", nil},
		"a decision's paragraph":  {"No.\n\nReason: it costs more.\n\nSource: design/system/plan.md", "", []string{"n"}},
		"a mark for the operator": {"No.\n\n" + operatorOnlyLine, "", nil},
		"a name of flai's, not a whole line's start": {"No. Answer: this.", "", nil},
	} {
		t.Run(name, func(t *testing.T) {
			if c.want == "" {
				c.want = c.answer
			}
			p := newDecided(t)
			wipLint(t, p.r)
			p.put(p.story.ID, "in-progress")
			id := p.ask().ID
			p.decide(id, anAnswer())
			opt := not()
			opt.Answer, opt.Notes = c.answer, c.notes
			th, e := p.overrule(id, opt)
			if e.Overrule.Answer != c.want || e.Overrule.Preference != "" {
				t.Errorf("read back as %q with the preference %q, want %q", e.Overrule.Answer, e.Overrule.Preference, c.want)
			}
			if n := len(th.Entries()); n != 3 {
				t.Errorf("the thread has %d entries:\n%s", n, th.Body)
			}
			if strings.Contains(e.Text, preferenceName) || strings.Contains(e.Text, fromFlaiName) != (len(c.notes) > 0) {
				t.Errorf("written as:\n%s", e.Text)
			}
			if _, reply := ReplyToOwner(p.r, th); reply == nil || reply.At != e.At {
				t.Errorf("the reply to the owner: %+v", reply)
			}
		})
	}
}

// ADR-0433 § 10, ADR-0365: an overrule on a finished item's thread leaves it
// resolved, one left open there is resolved by it, nobody is told to undo
// anything, and a plain reply is refused still.
func TestAnOverruleOnAFinishedItemLeavesTheThreadResolved(t *testing.T) {
	for name, c := range map[string]struct {
		status   string
		archived bool
		want     Standing
		draft    string
	}{
		"done":                {"done", false, OnDoneItem, "change the draft story"},
		"cancelled":           {"cancelled", false, OnCancelledItem, "is cancelled"},
		"done, archived":      {"done", true, OnDoneItem, "change the draft story"},
		"cancelled, archived": {"cancelled", true, OnCancelledItem, "is cancelled"},
	} {
		for _, open := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s, left open %v", name, open), func(t *testing.T) {
				p := newDecided(t)
				wipLint(t, p.r)
				id := p.ask().ID
				if _, err := Decide(p.r, id, aPurchase(), p.next()); err != nil {
					t.Fatal(err)
				}
				if !open {
					p.resolve(id, "alex")
				}
				p.put(p.story.ID, c.status)
				if c.archived {
					it, err := p.r.Get(p.story.ID)
					if err != nil {
						t.Fatal(err)
					}
					archive(t, p.r, it)
				}
				if on, it, err := p.get(id).Standing(p.r); err != nil || on != c.want || !on.Finished() || it == nil || it.ID != p.story.ID {
					t.Errorf("the item stands %s, %+v, %v", on, it, err)
				}
				th, e := p.overrule(id, not())
				if th.Status != "resolved" || strings.Contains(e.Text, forAgentName) {
					t.Errorf("the thread is %s, with\n%s", th.Status, e.Text)
				}
				if left, err := OnFinished(p.r); err != nil || len(left) != 0 || len(th.SummaryFindings()) != 0 {
					t.Errorf("flai check has left open %+v %v, and %+v", left, err, th.SummaryFindings())
				}
				if th.ActResolved(p.r) != nil || th.WaitingAct(p.r) != nil || !th.OperatorAnsweredDecision(p.r) {
					t.Errorf("the overrule reads as the resolve of an act: %+v", th.ActResolved(p.r))
				}
				if all, err := RepliesToOwners(p.r); err != nil || len(all) != 0 {
					t.Errorf("a reply to an owner: %+v %v", all, err)
				}
				if ds := th.Decisions(); len(ds) != 1 || ds[0].OverruledBy == nil {
					t.Errorf("the decisions: %+v", ds)
				}
				was := p.file(id)
				if _, err := Reply(p.r, id, "alex", "And this.", p.next()); err == nil || !strings.Contains(err.Error(), "finished item") || p.file(id) != was {
					t.Errorf("a plain reply: %v", err)
				}
				p.notOverruled("again", id, not(), "alex overruled the decision of", "at "+e.At+" already", c.draft)
			})
		}
	}
}

// An epic's thread has the planner that opened it as its owner even when the
// epic is done, and an overrule there tells it nothing: no act was resolved.
func TestAnOverruleOnADoneEpicTellsNobody(t *testing.T) {
	p := newDecided(t)
	epic, err := p.r.Create(workitem.NewOptions{Type: workitem.Epic, Title: "E", Owner: "alex", Now: t0})
	if err != nil {
		t.Fatal(err)
	}
	th, err := New(p.r, NewOptions{Title: "Which way", On: epic.ID, Author: "planner-" + epic.ID, Text: "This or that?", Now: p.next()})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Decide(p.r, th.ID, aPurchase(), p.next()); err != nil {
		t.Fatal(err)
	}
	p.put(epic.ID, "done")
	back, _ := p.overrule(th.ID, not())
	if o, e := ReplyToOwner(p.r, back); back.Status != "resolved" || e != nil {
		t.Errorf("%s, with a reply to %+v: %+v", back.Status, o, e)
	}
}

// A task that is done while its story is open is still worked, so its thread
// opens again; once the story is done it does not.
func TestAnOverruleOnADoneTaskFollowsItsStory(t *testing.T) {
	for story, want := range map[string]struct {
		status string
		on     Standing
	}{"in-progress": {"answered", OnOpenItem}, "done": {"resolved", OnDoneItem}, "cancelled": {"resolved", OnCancelledItem}} {
		t.Run(story, func(t *testing.T) {
			p := newDecided(t)
			task, err := p.r.Create(workitem.NewOptions{Type: workitem.Task, Title: "T", Parent: p.story.ID, Owner: "alex", Now: t0})
			if err != nil {
				t.Fatal(err)
			}
			p.put(p.story.ID, "in-progress")
			asked, err := New(p.r, NewOptions{Title: "Which way", On: task.ID, Author: p.agent, Text: "This or that?", Now: p.next()})
			if err != nil {
				t.Fatal(err)
			}
			p.decide(asked.ID, anAnswer())
			p.resolve(asked.ID, p.agent)
			p.put(task.ID, "done")
			p.put(p.story.ID, story)
			th, _ := p.overrule(asked.ID, not())
			on, it, err := th.Standing(p.r)
			if err != nil || on != want.on || it.ID != task.ID || th.Status != want.status {
				t.Errorf("the task stands %s, %+v, %v, and the thread is %s, want %+v", on, it, err, th.Status, want)
			}
			if _, reply := ReplyToOwner(p.r, th); (reply != nil) != (want.status == "answered") {
				t.Errorf("the reply to the owner: %+v", reply)
			}
		})
	}
}

// StandingOf, over every item at once, and Standing agree with LeftOn on each
// thread, and give a resolved one the standing it had while open.
func TestTheStandingOfTheItemOfAThread(t *testing.T) {
	r := leftOpenProject(t)
	want := map[string]string{
		"TH-0001": "cancelled S-0001", "TH-0002": "done S-0002", "TH-0003": "done S-0003", "TH-0004": "done S-0004",
		"TH-0005": "done T-0001", "TH-0006": "open S-0006", "TH-0007": "open T-0002", "TH-0008": "cancelled T-0003",
		"TH-0009": "done S-0005", "TH-0010": "done S-0002", "TH-0011": "none",
	}
	items, err := r.List(true)
	if err != nil {
		t.Fatal(err)
	}
	all, err := List(r)
	if err != nil || len(all) != len(want) {
		t.Fatalf("%d threads, %v", len(all), err)
	}
	words := func(s Standing, it *workitem.Item) string {
		if it == nil {
			return string(s)
		}
		return string(s) + " " + it.ID
	}
	for _, th := range all {
		status := th.Status
		of := words(StandingOf(r, ByID(items), th))
		on, it, err := th.Standing(r)
		if of != want[th.ID] || words(on, it) != of || err != nil || th.Status != status {
			t.Errorf("%s: %q and %q, %v, want %q", th.ID, of, words(on, it), err, want[th.ID])
		}
	}
}

// A thread whose item is gone stands on none, and one whose item cannot be read
// is not overruled, since whether it is finished cannot be told.
func TestAnOverruleWhereTheItemIsGoneOrCannotBeRead(t *testing.T) {
	p := newDecided(t)
	id := p.ask().ID
	p.decide(id, anAnswer())
	was := readFile(t, p.story.Path)
	if err := os.WriteFile(p.story.Path, []byte("---\nid: ["), 0o644); err != nil {
		t.Fatal(err)
	}
	p.notOverruled("an item that cannot be read", id, not(), "how the item "+id+" is on stands cannot be told")
	if err := os.WriteFile(p.story.Path, []byte(was), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(p.story.Path); err != nil {
		t.Fatal(err)
	}
	if on, it, err := p.get(id).Standing(p.r); on != OnNoItem || it != nil || err != nil {
		t.Errorf("an item that is gone stands %s, %+v, %v", on, it, err)
	}
	if th, _ := p.overrule(id, not()); th.Status != "answered" {
		t.Errorf("the thread is %s", th.Status)
	}
}

// On a document the thread opens again, and the agent that asked is told.
func TestAnOverruleOnADocumentsThreadOpensIt(t *testing.T) {
	p := newDecided(t)
	th, err := New(p.r, NewOptions{Title: "Which way", On: "design/system/plan.md", Author: "planner-" + p.sams.ID, Text: "This or that?", Now: p.next()})
	if err != nil {
		t.Fatal(err)
	}
	p.decide(th.ID, anAnswer())
	p.resolve(th.ID, "planner-"+p.sams.ID)
	if on, it, err := p.get(th.ID).Standing(p.r); on != OnNoItem || on.Finished() || it != nil || err != nil {
		t.Errorf("a document stands %s, %+v, %v", on, it, err)
	}
	back, e := p.overrule(th.ID, not())
	if _, reply := ReplyToOwner(p.r, back); back.Status != "answered" || reply == nil || !strings.Contains(e.Text, forAgentLine) {
		t.Errorf("%s, with the reply %+v", back.Status, reply)
	}
	p.notOverruled("again", th.ID, not(), "already: to say more, reply on the thread")
}

// An overrule that is not the operator's to write, or has nothing to reverse,
// or says what the entry cannot record, writes nothing.
func TestAnOverruleThatIsRefused(t *testing.T) {
	p := newDecided(t)
	wipLint(t, p.r)
	p.notOverruled("no decision", p.ask().ID, not(), "has no decision of the delegate's to overrule")
	left := p.ask().ID
	l := p.leave(left, LeaveOptions{Credential: "A token."})
	p.notOverruled("left", left, not(), "the delegate left "+left+" to the operator at "+l.At, "no decision to overrule")
	if _, err := OverruleDecision(p.r, "TH-9999", not(), p.next()); err == nil {
		t.Error("a thread that is not there is overruled")
	}

	id := p.ask().ID
	p.decide(id, anAnswer())
	secret := "ghp_" + strings.Repeat("a1B2", 9)
	for name, c := range map[string]struct {
		change func(*OverruleOptions)
		want   string
	}{
		"no author":              {func(o *OverruleOptions) { o.By = " " }, "an author is required"},
		"an agent":               {func(o *OverruleOptions) { o.By = p.agent }, "none of the operator's names"},
		"the owner of another":   {func(o *OverruleOptions) { o.By = "sam" }, "none of the operator's names"},
		"the delegate":           {func(o *OverruleOptions) { o.By = Delegate }, "none of the operator's names"},
		"an author with a mark":  {func(o *OverruleOptions) { o.By = "alex (overrule)" }, "a mark flai writes"},
		"an author of two lines": {func(o *OverruleOptions) { o.By = "alex\nsam" }, "line break"},
		"no answer":              {func(o *OverruleOptions) { o.Answer = " \n" }, "it has no answer"},
		"a time of no decision":  {func(o *OverruleOptions) { o.Decision = "2026-01-01T00:00:00Z" }, "no decision of the time given"},
		"a preference in words":  {func(o *OverruleOptions) { o.Preference = "Keep it small." }, "no number of one"},
		"a paragraph's name":     {func(o *OverruleOptions) { o.Answer = "No.\n\nPreference: small ones." }, `its answer begins with "Preference:"`},
		"a name in a note":       {func(o *OverruleOptions) { o.Notes = []string{"Answer: yes."} }, `its note begins with "Answer:"`},
		"a secret":               {func(o *OverruleOptions) { o.Answer = "Use " + secret }, "its answer has a secret's shape"},
		"a secret in a note":     {func(o *OverruleOptions) { o.Notes = []string{secret} }, "its note has a secret's shape"},
		"a secret as preference": {func(o *OverruleOptions) { o.Preference = secret }, "its preference has a secret's shape"},
		"markdown the lint has":  {func(o *OverruleOptions) { o.Answer = "No.\n\n# Do this.\n\nNow." }, "MD026"},
	} {
		opt := not()
		c.change(&opt)
		p.notOverruled(name, id, opt, c.want)
		if _, err := OverruleDecision(p.r, id, opt, p.next()); err != nil && strings.Contains(err.Error(), "ghp_") {
			t.Errorf("%s: the refusal shows the secret: %v", name, err)
		}
	}

	// the owner of the thread's story is its operator
	sams, err := New(p.r, NewOptions{Title: "Which way", On: p.sams.ID, Author: "agent-" + p.sams.ID, Text: "This or that?", Now: p.next()})
	if err != nil {
		t.Fatal(err)
	}
	p.decide(sams.ID, anAnswer())
	opt := not()
	opt.By = "sam"
	p.overrule(sams.ID, opt)
}

// A decision after one that was overruled stands on its own, and is overruled
// by its own time.
func TestTheDecisionsOfAThread(t *testing.T) {
	p := newDecided(t)
	id := p.ask().ID
	if ds := p.get(id).Decisions(); len(ds) != 0 {
		t.Errorf("before any: %+v", ds)
	}
	first := p.decide(id, anAnswer())
	_, one := p.overrule(id, not())
	p.notOverruled("twice", id, not(), "alex overruled the decision of "+first.At+" on "+id+" at "+one.At+" already", "reply on the thread")
	p.reply(id, p.agent, "And then?")
	second := p.decide(id, anAnswer())
	want := []Decided{{Entry: first, OverruledBy: &one}, {Entry: second}}
	if ds := p.get(id).Decisions(); !reflect.DeepEqual(ds, want) {
		t.Errorf("the decisions:\n%+v\nwant\n%+v", ds, want)
	}
	opt := not()
	opt.Decision = first.At
	p.notOverruled("one no longer the newest", id, opt, "the decision of "+first.At+" is no longer the newest", "decided again at "+second.At)
	opt.Decision = second.At
	_, two := p.overrule(id, opt)
	want[1].OverruledBy = &two
	if ds := p.get(id).Decisions(); !reflect.DeepEqual(ds, want) {
		t.Errorf("after the second overrule:\n%+v\nwant\n%+v", ds, want)
	}
}

// Without the mark the operator's entry overrules nothing, whatever it says,
// and still answers the decision; with the mark over a text flai did not write
// it overrules nothing either.
func TestAnEntryThatOnlyLooksLikeAnOverruleIsNone(t *testing.T) {
	p := newDecided(t)
	id := p.ask().ID
	d := p.decide(id, anAnswer())
	good := Overrule{Of: EntryRef{At: d.At, Author: Delegate}, Verdict: "v", Answer: "No."}
	p.reply(id, "alex", good.text(true, nil))
	th := p.get(id)
	if ds := th.Decisions(); len(ds) != 1 || ds[0].OverruledBy != nil || !th.OperatorAnsweredDecision(p.r) {
		t.Errorf("a plain reply overrules: %+v", ds)
	}
	other := good
	other.Of.At = "2026-01-01T00:00:00Z"
	for i, text := range []string{
		"No.",
		"Overrules: that one.\n\nAnswer: No.",
		strings.TrimSuffix(good.text(false, nil), " No."),
		good.text(false, nil) + "\n\nAnswer: Yes.",
		good.text(false, nil) + "\n\nPreference: small ones",
		good.text(false, nil) + "\n\nPreference:",
		other.text(false, nil),
	} {
		th.Body += fmt.Sprintf("\n### 2026-09-17T23:0%d:00Z alex (overrule)\n%s\n", i, text)
	}
	if err := th.Save(); err != nil {
		t.Fatal(err)
	}
	th = p.get(id)
	es := th.Entries()
	for i, e := range es[3:] {
		if e.Author != "alex" || (e.Overrule != nil) != (i == 6) {
			t.Errorf("entry %d, by %s, reads as %+v: %q", i, e.Author, e.Overrule, e.Text)
		}
	}
	if ds := th.Decisions(); len(es) != 10 || ds[0].OverruledBy != nil {
		t.Errorf("%d entries, with the decisions %+v", len(es), ds)
	}
	p.overrule(id, not())
}

// On a thread the operator opened, where their own entry is the opener's, an
// overrule answers it too and ends a recommendation made since the decision.
func TestAnOverruleOnAThreadTheOperatorOpened(t *testing.T) {
	p := newDecided(t)
	p.put(p.story.ID, "in-progress")
	th, err := New(p.r, NewOptions{Title: "Look at this", On: p.story.ID, Author: "alex", Text: "Look at this.", Now: p.next()})
	if err != nil {
		t.Fatal(err)
	}
	p.reply(th.ID, p.agent, "Which part?")
	p.decide(th.ID, anAnswer())
	p.recommend(th.ID)
	back, e := p.overrule(th.ID, not())
	if _, reply := ReplyToOwner(p.r, back); back.Status != "answered" || back.PendingRecommendation() != nil || reply == nil || reply.At != e.At {
		t.Errorf("%s, with %+v pending and the reply %+v", back.Status, back.PendingRecommendation(), reply)
	}
}

// An overrule ends an agreement to an acceptance and answers a waiver ask, so
// the one no longer stands and the other resolves with no reason.
func TestAnOverruleOfAnAgreementAndOfAWaiver(t *testing.T) {
	p, ask := newAcceptAsk(t)
	if _, err := Decide(p.r, ask.ID, anAgreement(AgreedFile{Path: ".mcp.json", Deleted: true}), p.next()); err != nil {
		t.Fatal(err)
	}
	th, e := p.overrule(ask.ID, not())
	if d, err := th.AcceptanceDecision(p.r); err != nil || d == nil || d.Answered == nil || d.Answered.At != e.At {
		t.Errorf("the agreement stands: %+v %v", d, err)
	}

	w, _, waiver := newWaiverAsk(t, 2)
	if _, err := Decide(w.r, waiver.ID, aWaiver(2), w.next()); err != nil {
		t.Fatal(err)
	}
	th, _ = w.overrule(waiver.ID, not())
	if a := th.WaiverAsk(w.r); len(a.Unsettled) != 1 || a.NeedsReason {
		t.Errorf("the ask is not answered: %+v", a)
	}
}

// A file that cannot be written is an error, and the thread is as it was.
func TestAnOverruleThatCannotBeWritten(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("root writes to any folder")
	}
	p := newDecided(t)
	id := p.ask().ID
	p.decide(id, anAnswer())
	was := p.file(id)
	dir := filepath.Dir(p.get(id).Path)
	if err := os.Chmod(dir, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })
	if _, err := OverruleDecision(p.r, id, not(), t0.Add(time.Hour)); err == nil {
		t.Error("the overrule is written")
	}
	if p.file(id) != was || p.get(id).Decisions()[0].OverruledBy != nil {
		t.Errorf("the thread changed:\n%s", p.file(id))
	}
}
