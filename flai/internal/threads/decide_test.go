package threads

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// decidedProject is a project whose operator is alex and one of whose stories is
// sam's, for the delegate's decisions.
type decidedProject struct {
	t     *testing.T
	r     *workitem.Repo
	story *workitem.Item
	sams  *workitem.Item
	agent string
	at    time.Time
}

func newDecided(t *testing.T) *decidedProject {
	t.Helper()
	p := &decidedProject{t: t, r: project(t), at: t0}
	p.manifest("")
	var err error
	if p.story, err = p.r.Create(workitem.NewOptions{Type: workitem.Story, Title: "S", Owner: "alex", Now: t0}); err != nil {
		t.Fatal(err)
	}
	if p.sams, err = p.r.Create(workitem.NewOptions{Type: workitem.Story, Title: "Sam's", Owner: "sam", Now: t0}); err != nil {
		t.Fatal(err)
	}
	p.agent = "agent-" + p.story.ID
	return p
}

// manifest writes the project's manifest with permissions, the lines under
// roles.delegate.permissions, without opening the project again: a decision
// reads the file as it is.
func (p *decidedProject) manifest(permissions string) {
	p.t.Helper()
	text := "version: 1\nname: t\nkey: t\nowner: alex\nlayout:\n  design: design\n  docs: docs\n  wip: wip\n"
	if permissions != "" {
		text += "roles:\n  delegate:\n    permissions:\n" + permissions
	}
	if err := os.WriteFile(filepath.Join(p.r.Root, manifest.File), []byte(text), 0o644); err != nil {
		p.t.Fatal(err)
	}
	p.r.Manifest.Owner = "alex"
}

func (p *decidedProject) next() time.Time {
	p.at = p.at.Add(time.Minute)
	return p.at
}

// ask is a thread the story's agent asks on.
func (p *decidedProject) ask() *Thread {
	p.t.Helper()
	th, err := New(p.r, NewOptions{Title: "Which way", On: p.story.ID, Author: p.agent, Text: "This or that?", Now: p.next()})
	if err != nil {
		p.t.Fatal(err)
	}
	return th
}

func (p *decidedProject) reply(id, author, text string) {
	p.t.Helper()
	if _, err := Reply(p.r, id, author, text, p.next()); err != nil {
		p.t.Fatal(err)
	}
}

// recommend writes the orchestrator's recommendation and answers its time.
func (p *decidedProject) recommend(id string) string {
	p.t.Helper()
	at := p.next()
	if _, err := ReplyWith(p.r, id, "orchestrator", "This.", at, Marks{Recommendation: true}); err != nil {
		p.t.Fatal(err)
	}
	return at.Format(workitem.TimeFormat)
}

// anAnswer is a decision flai takes, for a case to change.
func anAnswer() DecideOptions {
	return DecideOptions{Answer: "That.", Verdict: "That one, for now.", Classes: []string{"routine"}, Reason: "It is easier to undo."}
}

func (p *decidedProject) decide(id string, opt DecideOptions) Entry {
	p.t.Helper()
	was := p.file(id)
	if err := CheckDecide(p.r, id, opt); err != nil || p.file(id) != was {
		p.t.Errorf("the check of a decision that is taken: %v, with the file\n%s", err, p.file(id))
	}
	th, err := Decide(p.r, id, opt, p.next())
	if err != nil {
		p.t.Fatal(err)
	}
	back, err := Read(th.Path)
	if err != nil {
		p.t.Fatal(err)
	}
	lintClean(p.t, p.r, back)
	if back.Status != "answered" || back.PendingRecommendation() != nil || !contains(back.Participants, Delegate) {
		p.t.Errorf("%s is %s, with the recommendation %+v pending, its participants %v", id, back.Status, back.PendingRecommendation(), back.Participants)
	}
	es := back.Entries()
	return es[len(es)-1]
}

// file is the thread's file as it is.
func (p *decidedProject) file(id string) string {
	p.t.Helper()
	th, err := Get(p.r, id)
	if err != nil {
		p.t.Fatal(err)
	}
	data, err := os.ReadFile(th.Path)
	if err != nil {
		p.t.Fatal(err)
	}
	return string(data)
}

// refused checks that the decision is refused with each of want, by CheckDecide
// too, and that the thread's file is as it was.
func (p *decidedProject) refused(name, id string, opt DecideOptions, want ...string) {
	p.t.Helper()
	th, err := Get(p.r, id)
	if err != nil {
		p.t.Fatal(err)
	}
	was, _ := os.ReadFile(th.Path)
	_, err = Decide(p.r, id, opt, p.next())
	if err == nil {
		p.t.Errorf("%s: the decision is written", name)
		return
	}
	if check := CheckDecide(p.r, id, opt); check == nil || check.Error() != err.Error() {
		p.t.Errorf("%s: refused with %q, and the check says %v", name, err, check)
	}
	for _, w := range want {
		if !strings.Contains(err.Error(), w) {
			p.t.Errorf("%s: refused with %q, want %q", name, err, w)
		}
	}
	if now, _ := os.ReadFile(th.Path); string(now) != string(was) {
		p.t.Errorf("%s: a refused decision changed the thread:\n%s", name, now)
	}
}

// ADR-0433 §5: a decision confirms a recommendation, and its entry reads back
// with each field.
func TestTheDelegateConfirmsARecommendation(t *testing.T) {
	p := newDecided(t)
	th := p.ask()
	at := p.recommend(th.ID)
	e := p.decide(th.ID, DecideOptions{Confirm: true, Verdict: "This one.", Classes: []string{"scope", "design"}, PassedOver: []string{"That", "Neither,\n  and wait"}, Reason: "It meets the criteria.\n\nIt is also the smaller change.", Source: Source{Path: "design/system/plan.md", Heading: "shape"}})
	want := Decision{
		Verdict: "This one.", Classes: []string{"design", "scope"}, Choice: "the recommendation of " + at + " orchestrator, confirmed.",
		Confirms: &EntryRef{At: at, Author: "orchestrator"}, PassedOver: []string{"That", "Neither, and wait"},
		Reason: "It meets the criteria.\n\nIt is also the smaller change.", Source: &Source{Path: "design/system/plan.md", Heading: "shape"},
	}
	if e.Author != Delegate || e.Decision == nil || !reflect.DeepEqual(*e.Decision, want) || !reflect.DeepEqual(e.Source, want.Source) {
		t.Errorf("read back by %q:\n%+v\nwant\n%+v", e.Author, e.Decision, want)
	}
	if e.Recommendation || e.Confirms() || e.ConfirmsByTimeout() || e.OpensConfirming() || Resolves(e) {
		t.Errorf("a decision reads as another kind of entry: %+v", e)
	}
	data, _ := os.ReadFile(th.Path)
	text := "### " + e.At + " delegate (decision)\nVerdict: This one.\n\nClass: design, scope\n\nChoice: the recommendation of " + at + " orchestrator, confirmed.\n\n" +
		"Passed over:\n\n- That\n- Neither, and wait\n\nReason:\n\nIt meets the criteria.\n\nIt is also the smaller change.\n\nSource: design/system/plan.md § shape\n"
	if !strings.HasSuffix(string(data), "\n\n"+text) {
		t.Errorf("the entry is written as\n%s\nwant it to end\n%s", data, text)
	}
	if strings.Contains(e.Text, "alex") {
		t.Errorf("the operator's name is on the entry: %s", e.Text)
	}
}

// ADR-0433 §5: an answer overrules the recommendation pending, or stands alone
// on a thread that has none, and the entry says so when it rests on no source.
func TestTheDelegateOverrulesARecommendationOrAnswersWithNone(t *testing.T) {
	p := newDecided(t)
	overruled := p.ask()
	at := p.recommend(overruled.ID)
	e := p.decide(overruled.ID, anAnswer())
	if d := e.Decision; d == nil || d.Choice != "That." || d.Confirms != nil || d.Overrules == nil || *d.Overrules != (EntryRef{At: at, Author: "orchestrator"}) {
		t.Errorf("overruling: %+v", d)
	}
	if !strings.Contains(e.Text, "\n\nOverrules: the recommendation of "+at+" orchestrator.\n\n") {
		t.Errorf("the entry does not name what it overruled: %s", e.Text)
	}

	alone := p.ask()
	opt := anAnswer()
	opt.Answer = "Do that:\n\n1. Here\n2. There\n\n```text\nas is\n```"
	e = p.decide(alone.ID, opt)
	want := Decision{Verdict: opt.Verdict, Classes: []string{"routine"}, Choice: opt.Answer, PassedOver: []string{}, Reason: opt.Reason}
	if e.Decision == nil || !reflect.DeepEqual(*e.Decision, want) || e.Source != nil {
		t.Errorf("read back:\n%+v\nwant\n%+v", e.Decision, want)
	}
	if strings.Contains(e.Text, "Overrules:") || !strings.Contains(e.Text, "Passed over: there was no other option.") || !strings.HasSuffix(e.Text, "\n\nNo source: this decision rests on none.") || strings.Contains(e.Text, "alex") {
		t.Errorf("the entry: %s", e.Text)
	}

	// the agent asks again, and the delegate decides again
	p.reply(alone.ID, p.agent, "And then?")
	p.decide(alone.ID, anAnswer())
	// an operator's own answer after a decision, and a question after that
	p.reply(alone.ID, "alex", "No, this.")
	p.refused("the operator overruled it", alone.ID, anAnswer(), "the operator wrote on "+alone.ID)
}

// Each class is taken, in the order flai lists them; flai sets the one of a
// waiver ask itself, and of a permission prompt.
func TestTheClassesOfADecision(t *testing.T) {
	p := newDecided(t)
	every := manifest.DelegateClassNames()
	for _, class := range every {
		th := p.ask()
		opt := anAnswer()
		opt.Classes = []string{class, class}
		if e := p.decide(th.ID, opt); e.Decision == nil || !reflect.DeepEqual(e.Decision.Classes, []string{class}) {
			t.Errorf("%s: %+v", class, e.Decision)
		}
	}
	th := p.ask()
	opt := anAnswer()
	opt.Classes = nil
	p.refused("no class", th.ID, opt, "names no class", "design, scope, waivers")
	opt.Classes = []string{"routine", "money"}
	p.refused("an unknown class", th.ID, opt, `"money" is no class of decision`, "design, scope, waivers")
	// the manifest is read as it stands at the decision
	for _, value := range []string{"false", "maybe", ""} {
		p.manifest("      spend: " + value + "\n")
		opt.Classes = []string{"design", "spend"}
		p.refused("two classes with one off", th.ID, opt, "roles.delegate.permissions.spend is not on", "leave it to the operator")
	}
	opt.Classes = []string{"design"}
	p.decide(th.ID, opt)

	prompt := permissionThread(t, p.r)
	opt.Answer, opt.Permission = "", PermissionAllow
	opt.Classes = []string{"routine"}
	p.refused("another class on a permission prompt", prompt.ID, opt, "a permission prompt, whose class is protected_paths", "not routine")
	p.manifest("      protected_paths: false\n      waivers: false\n")
	for _, named := range [][]string{nil, {"protected_paths"}} {
		opt.Classes = named
		p.refused("a permission prompt with its class off", prompt.ID, opt, "roles.delegate.permissions.protected_paths is not on")
	}
	p.manifest("")
	if e := p.decide(prompt.ID, opt); !reflect.DeepEqual(e.Decision.Classes, []string{"protected_paths"}) {
		t.Errorf("a permission prompt: %+v", e.Decision)
	}
	opt.Answer, opt.Permission = anAnswer().Answer, ""

	r, story, agent := waiverStory(t)
	w := &decidedProject{t: t, r: r, at: t0}
	ask := askWaiver(t, r, story.ID, agent, 2)
	w.manifest("      waivers: false\n")
	opt.Classes = nil
	w.refused("a waiver ask with its class off", ask.ID, opt, "roles.delegate.permissions.waivers is not on")
	w.manifest("")
	opt.Classes = []string{"waivers", "routine"}
	w.refused("another class on a waiver ask", ask.ID, opt, "a waiver ask, whose class is waivers", "not routine")
	opt.Classes = nil
	if e := w.decide(ask.ID, opt); !reflect.DeepEqual(e.Decision.Classes, []string{"waivers"}) {
		t.Errorf("an answer on a waiver ask: %+v", e.Decision)
	}

	// a manifest that cannot be read decides nothing
	if err := os.WriteFile(filepath.Join(p.r.Root, manifest.File), []byte("version: ["), 0o644); err != nil {
		t.Fatal(err)
	}
	p.refused("no manifest", p.ask().ID, anAnswer(), "cannot be read")
}

// A confirmation on a waiver ask waives nothing, so it is refused until each
// criterion the thread names is ticked or waived.
func TestConfirmingAWaiverAskNeedsItsCriteriaSettled(t *testing.T) {
	r, story, agent := waiverStory(t)
	p := &decidedProject{t: t, r: r, at: t0}
	p.manifest("")
	ask := askWaiver(t, r, story.ID, agent, 2, 3)
	p.recommend(ask.ID)
	opt := DecideOptions{Confirm: true, Verdict: "Waive both.", Reason: "No button can carry them."}
	p.refused("none settled", ask.ID, opt, "criteria 2, 3 are neither ticked nor waived", "waive nothing")
	waive(t, r, story.ID, 2, p.next())
	p.refused("one settled", ask.ID, opt, "criterion 3 is neither ticked nor waived")
	waive(t, r, story.ID, 3, p.next())
	if e := p.decide(ask.ID, opt); e.Decision.Confirms == nil {
		t.Errorf("both settled: %+v", e.Decision)
	}
}

// What the entry cannot record is refused, and nothing is written.
func TestADecisionThatIsIncompleteIsRefused(t *testing.T) {
	p := newDecided(t)
	th := p.ask()
	for name, c := range map[string]struct {
		change func(*DecideOptions)
		want   string
	}{
		"no verdict":             {func(o *DecideOptions) { o.Verdict = " " }, "no verdict"},
		"a verdict of two lines": {func(o *DecideOptions) { o.Verdict = "That.\nFor now." }, "more than one line"},
		"no reason":              {func(o *DecideOptions) { o.Reason = "\n" }, "no reason"},
		"no choice":              {func(o *DecideOptions) { o.Answer = "" }, "no choice"},
		"both choices":           {func(o *DecideOptions) { o.Confirm = true }, "do one of the two"},
		"nothing to confirm":     {func(o *DecideOptions) { o.Confirm, o.Answer = true, "" }, "no recommendation to confirm"},
		"a paragraph's name":     {func(o *DecideOptions) { o.Reason = "Why not.\n\nSource: design/system/plan.md" }, `its reason begins with "Source:"`},
		"a confirmation in words": {func(o *DecideOptions) {
			o.Answer = "the recommendation of 2026-09-17T21:01:00Z orchestrator, confirmed."
		}, "confirm the recommendation"},
		"a source not there":  {func(o *DecideOptions) { o.Source = Source{Path: "design/system/none.md"} }, "design/system/none.md does not exist"},
		"a heading not there": {func(o *DecideOptions) { o.Source = Source{Path: "design/system/plan.md", Heading: "None"} }, `heading "None" is not in`},
		"an item not there":   {func(o *DecideOptions) { o.Source = Source{Path: "S-0999"} }, "the source of the decision"},
	} {
		opt := anAnswer()
		c.change(&opt)
		p.refused(name, th.ID, opt, c.want)
	}
}

// ADR-0433 §6: a text with a secret's shape is refused in each field, naming
// the rule, the field, and the kind, and no part of the text.
func TestADecisionWithASecretsShapeIsRefused(t *testing.T) {
	p := newDecided(t)
	th := p.ask()
	secret := "ghp_" + strings.Repeat("a1B2", 9)
	assigned := "sesame_password: Tr0ub4dor3xQ9zLmK7pWvB2"
	for _, text := range []string{secret, assigned} {
		for name, change := range map[string]func(*DecideOptions){
			"verdict":            func(o *DecideOptions) { o.Verdict = "Use " + text },
			"answer":             func(o *DecideOptions) { o.Answer = "Use it:\n\n" + text },
			"reason":             func(o *DecideOptions) { o.Reason = "It is " + text },
			"passed-over option": func(o *DecideOptions) { o.PassedOver = []string{"That", "Or\n" + text} },
			"class":              func(o *DecideOptions) { o.Classes = []string{text} },
			"source":             func(o *DecideOptions) { o.Source = Source{Path: "design/system/plan.md", Heading: text} },
		} {
			opt := anAnswer()
			change(&opt)
			kind := "github-token"
			if text == assigned {
				kind = "assigned-secret"
			}
			p.refused(name, th.ID, opt, "its "+name+" has a secret's shape", "kind "+kind, RuleSecret)
			_, err := Decide(p.r, th.ID, opt, p.next())
			for i := 0; i+4 <= len(text); i++ {
				if part := text[i : i+4]; strings.ContainsAny(part, "0123456789") && strings.Contains(err.Error(), part) {
					t.Errorf("%s: the refusal shows %q of the text: %v", name, part, err)
				}
			}
			if strings.Contains(err.Error(), "ghp_") || strings.Contains(err.Error(), "sesame") {
				t.Errorf("%s: the refusal shows the text: %v", name, err)
			}
		}
	}
}

// A thread that is not the delegate's to decide as it stands is refused.
func TestAThreadTheDelegateDoesNotDecide(t *testing.T) {
	p := newDecided(t)
	th := p.ask()
	if _, err := Resolve(p.r, th.ID, "alex", "never mind", p.next()); err != nil {
		t.Fatal(err)
	}
	p.refused("resolved", th.ID, anAnswer(), "is resolved")

	own, err := New(p.r, NewOptions{Title: "Mine", On: p.story.ID, Author: Delegate, Text: "Which?", Now: p.next()})
	if err != nil {
		t.Fatal(err)
	}
	p.refused("its own", own.ID, anAnswer(), "the delegate opened")

	th = p.ask()
	if _, err := ReplyWith(p.r, th.ID, Delegate, "This.", p.next(), Marks{Recommendation: true}); err != nil {
		t.Fatal(err)
	}
	p.refused("its own recommendation", th.ID, DecideOptions{Confirm: true, Verdict: "v", Reason: "r", Classes: []string{"routine"}}, "the delegate's own")
	p.refused("overruling its own", th.ID, anAnswer(), "the delegate's own")

	th = p.ask()
	first := p.decide(th.ID, anAnswer())
	p.refused("decided already", th.ID, anAnswer(), "decided "+th.ID+" at "+first.At)
	p.reply(th.ID, "flai", "A notice.")
	p.refused("decided, with a notice since", th.ID, anAnswer(), "decided "+th.ID+" at "+first.At)
}

// ADR-0433 §5: the operator's word wins: a thread they answered since an agent
// last asked on it is refused, whoever the operator is for its story.
func TestTheOperatorsAnswerIsNotDecidedOver(t *testing.T) {
	p := newDecided(t)
	th := p.ask()
	p.reply(th.ID, "alex", "This.")
	p.refused("answered", th.ID, anAnswer(), "the operator wrote on "+th.ID)
	p.reply(th.ID, "flai", "A notice.")
	p.refused("answered, with a notice since", th.ID, anAnswer(), "the operator wrote on "+th.ID)
	p.recommend(th.ID)
	p.refused("answered, with a recommendation since", th.ID, anAnswer(), "the operator wrote on "+th.ID)
	if _, err := Confirm(p.r, th.ID, "alex", p.next()); err != nil {
		t.Fatal(err)
	}
	p.refused("confirmed", th.ID, anAnswer(), "the operator wrote on "+th.ID)
	for _, other := range []string{"orchestrator", "planner-" + p.sams.ID, "agent-" + p.sams.ID} {
		p.reply(th.ID, other, "Noted.")
		p.refused("answered, with a word of "+other+" since", th.ID, anAnswer(), "the operator wrote on "+th.ID)
	}
	p.reply(th.ID, p.agent+"-T-0001", "And then?")
	p.decide(th.ID, anAnswer())

	// the opener asks again on a thread the story's agent does not own, and
	// where flai serve confirmed a recommendation only the one that asked does
	epics, err := New(p.r, NewOptions{Title: "Which way", On: "design", Author: "planner-" + p.sams.ID, Text: "This or that?", Now: p.next()})
	if err != nil {
		t.Fatal(err)
	}
	p.recommend(epics.ID)
	p.at = p.at.Add(time.Hour)
	if _, err := ConfirmByTimeout(p.r, epics.ID, time.Hour, p.at); err != nil {
		t.Fatal(err)
	}
	p.refused("confirmed by timeout", epics.ID, anAnswer(), "flai serve confirmed a recommendation on "+epics.ID)
	p.reply(epics.ID, "orchestrator", "Noted.")
	p.refused("confirmed by timeout, with another's word since", epics.ID, anAnswer(), "flai serve confirmed a recommendation on "+epics.ID)
	p.reply(epics.ID, "planner-"+p.sams.ID, "And then?")
	p.decide(epics.ID, anAnswer())

	// any agent asks on one the operator opened that no agent owns, on no story
	// or on one that has not started
	for _, on := range []string{"design", p.story.ID} {
		open, err := New(p.r, NewOptions{Title: "Look at this", On: on, Author: "alex", Text: "Look at this.", Now: p.next()})
		if err != nil {
			t.Fatal(err)
		}
		p.reply(open.ID, "orchestrator", "Which part?")
		p.decide(open.ID, anAnswer())
	}

	// but on a started story only its own agent does
	setStatus(t, p.sams, "in-progress")
	started, err := New(p.r, NewOptions{Title: "Look at this", On: p.sams.ID, Author: "sam", Text: "Look at this.", Now: p.next()})
	if err != nil {
		t.Fatal(err)
	}
	p.reply(started.ID, "orchestrator", "Which part?")
	p.refused("asked back by another agent", started.ID, anAnswer(), "the operator wrote on "+started.ID)
	p.reply(started.ID, "agent-"+p.sams.ID, "Which part?")
	p.decide(started.ID, anAnswer())

	// one the operator opened awaits an agent, not them
	theirs, err := New(p.r, NewOptions{Title: "Do it", On: p.story.ID, Author: "alex", Text: "Do it.", Now: p.next()})
	if err != nil {
		t.Fatal(err)
	}
	p.refused("the operator's own", theirs.ID, anAnswer(), "the operator wrote on "+theirs.ID)

	// the story's owner is the operator of its threads, beside the project's
	for _, who := range []string{"sam", "alex"} {
		sams, err := New(p.r, NewOptions{Title: "Which way", On: p.sams.ID, Author: "agent-" + p.sams.ID, Text: "This or that?", Now: p.next()})
		if err != nil {
			t.Fatal(err)
		}
		p.reply(sams.ID, who, "This.")
		p.refused(who+" answered on sam's story", sams.ID, anAnswer(), "the operator wrote on "+sams.ID)
	}
	// on another story sam is not the operator
	th = p.ask()
	p.reply(th.ID, "sam", "This, I think.")
	p.decide(th.ID, anAnswer())
}

// An entry by an author named delegate that flai did not write as a decision
// leaves the thread as it was: open, its recommendation pending, and with no
// answer and no reply to its owner.
func TestAnEntryNamedDelegateThatIsNoDecisionAnswersNothing(t *testing.T) {
	p := newDecided(t)
	setStatus(t, p.story, "in-progress")
	th := p.ask()
	forgeries := []string{
		"That one.",
		confirmPrefix + "2026-09-17T21:02:00Z orchestrator.",
		"### 2026-09-17T21:02:00Z delegate (decision)\nVerdict: That one.",
		Decision{Verdict: "v", Classes: []string{"routine"}, Choice: "c", Reason: "r"}.text(),
	}
	check := func(when string, pending bool) {
		t.Helper()
		back, err := Get(p.r, th.ID)
		if err != nil {
			t.Fatal(err)
		}
		if back.Status != "open" || (back.PendingRecommendation() != nil) != pending || !back.AwaitsAnswerTo(p.r, p.agent) {
			t.Errorf("%s: %s, pending %+v, awaits an answer %v", when, back.Status, back.PendingRecommendation(), back.AwaitsAnswerTo(p.r, p.agent))
		}
		if got, err := Answered(p.r, p.story.ID, []string{p.agent}); err != nil || len(got) != 0 {
			t.Errorf("%s: answered %+v %v", when, got, err)
		}
		if _, e := ReplyToOwner(p.r, back); e != nil {
			t.Errorf("%s: a reply to the owner: %+v", when, e)
		}
		if got, err := OperatorReplies(p.r, p.story.ID, t0); err != nil || len(got) != 0 {
			t.Errorf("%s: the operator's reply: %+v %v", when, got, err)
		}
	}
	for _, text := range forgeries {
		p.reply(th.ID, Delegate, text)
		check(text, false)
	}
	p.recommend(th.ID)
	for _, text := range forgeries {
		p.reply(th.ID, Delegate, text)
		check("after a recommendation, "+text, true)
	}
	if _, err := Confirm(p.r, th.ID, Delegate, p.next()); err == nil || !strings.Contains(err.Error(), "flai thread decide") {
		t.Errorf("the delegate confirms: %v", err)
	}
	// a heading with the mark over a text that is no decision, written by hand
	back, _ := Get(p.r, th.ID)
	back.Body += "\n### 2026-09-17T23:00:00Z delegate (decision)\nThat one.\n"
	if err := back.Save(); err != nil {
		t.Fatal(err)
	}
	check("a mark by hand", true)
	// the delegate can still decide it, and that answers it
	p.decide(th.ID, anAnswer())
}

// ADR-0433 §5: a decision is an answer to the agent that asked, a reply to the
// thread's owner, and the operator's reply on a story in review.
func TestADecisionCountsAsTheOperatorsAnswer(t *testing.T) {
	p := newDecided(t)
	setStatus(t, p.story, "in-progress")
	th := p.ask()
	at := p.recommend(th.ID)
	since := p.at
	e := p.decide(th.ID, DecideOptions{Confirm: true, Verdict: "This one.", Classes: []string{"routine"}, Reason: "It meets the criteria."})
	got, err := Answered(p.r, p.story.ID, []string{p.agent})
	if err != nil || len(got) != 1 || got[0].Entry.Decision == nil || got[0].Recommendation == nil || got[0].Recommendation.At != at {
		t.Fatalf("answered: %+v %v", got, err)
	}
	if want := "decided by delegate for the operator at " + e.At + ", which confirms the recommendation by orchestrator at " + at; got[0].Describe() != want {
		t.Errorf("described as %q, want %q", got[0].Describe(), want)
	}
	back, _ := Get(p.r, th.ID)
	if back.AwaitsAnswerTo(p.r, p.agent) {
		t.Error("a decided thread still awaits an answer")
	}
	if o, reply := ReplyToOwner(p.r, back); reply == nil || reply.Decision == nil || o.Name != p.agent {
		t.Errorf("the reply to the owner %+v: %+v", o, reply)
	}
	replies, err := OperatorReplies(p.r, p.story.ID, since)
	if err != nil || len(replies) != 1 || replies[0].Entry.Decision == nil || replies[0].Thread != th.ID {
		t.Errorf("the operator's replies: %+v %v", replies, err)
	}
	if back.WroteSince(Entry{At: at, Author: "orchestrator"}, func(name string) bool { return OperatorName(p.r, p.story.ID, name) }) {
		t.Error("a decision reads as written by the operator")
	}
	// an entry named delegate after it takes nothing back
	p.reply(th.ID, Delegate, "And more.")
	if back, _ = Get(p.r, th.ID); back.Status != "answered" || back.AwaitsAnswerTo(p.r, p.agent) {
		t.Errorf("after an entry that decides nothing: %s", back.Status)
	}

	plain := p.ask()
	e = p.decide(plain.ID, anAnswer())
	got, _ = Answered(p.r, p.story.ID, []string{p.agent})
	if len(got) != 2 || got[1].Recommendation != nil || got[1].Describe() != "decided by delegate for the operator at "+e.At {
		t.Errorf("an answer: %+v", got)
	}
	p.reply(plain.ID, p.agent, "And then?")
	if back, _ = Get(p.r, plain.ID); back.Status != "open" || !back.AwaitsAnswerTo(p.r, p.agent) {
		t.Errorf("asked again after a decision: %s", back.Status)
	}
}

// Newest says whom a thread awaits: an entry named delegate that decides
// nothing is passed over, but on a thread the delegate opened, where it asks.
func TestNewestPassesOverAnEntryThatAnswersNothing(t *testing.T) {
	p := newDecided(t)
	setStatus(t, p.story, "in-progress")
	if _, ok := (&Thread{}).Newest(); ok {
		t.Error("a thread with no entries has a newest one")
	}
	th := p.ask()
	p.reply(th.ID, Delegate, "That one.")
	back, _ := Get(p.r, th.ID)
	if e, ok := back.Newest(); !ok || e.Author != p.agent {
		t.Errorf("the newest is %+v", e)
	}
	e := p.decide(th.ID, anAnswer())
	back, _ = Get(p.r, th.ID)
	if got, _ := back.Newest(); got.At != e.At || got.Decision == nil {
		t.Errorf("after a decision the newest is %+v", got)
	}

	own, err := New(p.r, NewOptions{Title: "Mine", On: p.story.ID, Author: Delegate, Text: "Which?", Now: p.next()})
	if err != nil {
		t.Fatal(err)
	}
	p.reply(own.ID, p.agent, "This one.")
	p.reply(own.ID, Delegate, "And then?")
	back, _ = Get(p.r, own.ID)
	if e, _ := back.Newest(); e.Text != "And then?" || !back.AwaitsAnswerTo(p.r, Delegate) || back.Status != "open" {
		t.Errorf("the delegate's own question: %+v, %s", e, back.Status)
	}
	if _, reply := ReplyToOwner(p.r, back); reply == nil || reply.Text != "And then?" {
		t.Errorf("the story's agent is not told of the delegate's question: %+v", reply)
	}
}

// ADR-0433 § 6: no form of a decision is written on a thread its opener
// marked as needing a credential.
func TestAThreadThatNeedsACredentialIsNotDecided(t *testing.T) {
	p := newDecided(t)
	th, err := New(p.r, NewOptions{Title: "A token", On: p.story.ID, Author: p.agent, Text: "Create one.", Now: p.next(), NeedsCredential: true})
	if err != nil {
		t.Fatal(err)
	}
	const why = "marked it as needing a credential"
	p.refused("an answer", th.ID, anAnswer(), why, leaveIt)
	p.recommend(th.ID)
	p.refused("an answer over a recommendation", th.ID, anAnswer(), why)
	confirm := anAnswer()
	confirm.Answer, confirm.Confirm = "", true
	p.refused("a confirmation", th.ID, confirm, why)
}
