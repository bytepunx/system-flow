package threads

import (
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// prompt is a permission prompt of the story's agent to write path, showing
// content, worded as ask.Asker.Hold opens one.
func (p *decidedProject) prompt(path, content string) *Thread {
	p.t.Helper()
	return p.promptTitled("Allow Write "+path+"?", path, content)
}

func (p *decidedProject) promptTitled(title, path, content string) *Thread {
	p.t.Helper()
	text := p.agent + " asks to Write `" + path + "` in " + p.story.ID + "'s worktree. The path is protected.\n\nReply `allow` to let it write.\n\nThe whole content it would write:\n\n```text\n" + content + "\n```"
	th, err := New(p.r, NewOptions{Title: title, On: p.story.ID, Author: p.agent, Text: text, Now: p.next()})
	if err != nil {
		p.t.Fatal(err)
	}
	return th
}

// aPermission is an allow or a deny flai takes, for a case to change.
func aPermission(permission string) DecideOptions {
	return DecideOptions{Permission: permission, Verdict: "The write, decided.", Reason: "It is what the story asks for."}
}

// aWaiver is a waiver of the criteria ns flai takes, for a case to change.
func aWaiver(ns ...int) DecideOptions {
	return DecideOptions{Waive: ns, Verdict: "They are waived.", Reason: "No button can carry them."}
}

// newWaiverAsk is a project whose story's agent asks to waive criteria ns,
// with the story.
func newWaiverAsk(t *testing.T, ns ...int) (*decidedProject, *workitem.Item, *Thread) {
	t.Helper()
	r, story, agent := waiverStory(t)
	p := &decidedProject{t: t, r: r, story: story, agent: agent, at: t0}
	p.manifest("")
	return p, story, askWaiver(t, r, story.ID, agent, ns...)
}

// waiveAs records by's waiver of criterion n, decided on thread.
func (p *decidedProject) waiveAs(by, thread string, n int) {
	p.t.Helper()
	changeStory(p.t, p.r, p.story.ID, func(it *workitem.Item) {
		it.Waivers = append(it.Waivers, workitem.Waiver{
			Criterion: workitem.Boxes(it.Body)[n-1].Text, Reason: "No button can carry it", By: by, At: p.next().Format(workitem.TimeFormat), Thread: thread,
		})
	})
}

// ADR-0433 §5: an allow and a deny read back as data, and the entry says
// whether it followed or overruled the recommendation pending.
func TestTheDelegateAllowsOrDeniesAPermissionPrompt(t *testing.T) {
	for _, c := range []struct {
		permission, recommended string
		follows                 bool
	}{
		{PermissionAllow, "", false},
		{PermissionDeny, "", false},
		{PermissionAllow, "allow: the tools are unchanged.", true},
		{PermissionDeny, "`refuse`, it widens the tools.", true},
		{PermissionAllow, "refuse: it widens the tools.", false},
		{PermissionDeny, "allow", false},
	} {
		p := newDecided(t)
		wipLint(t, p.r)
		th := p.prompt(".claude/settings.json", "{}")
		opt := aPermission(c.permission)
		want := Decision{Verdict: opt.Verdict, Classes: []string{"protected_paths"}, Permission: c.permission, PassedOver: []string{}, Reason: opt.Reason}
		want.Choice = map[string]string{PermissionAllow: "the write is allowed, for the one path and call it asks about.", PermissionDeny: "the write is denied."}[c.permission]
		if c.recommended != "" {
			at := p.next()
			if _, err := ReplyWith(p.r, th.ID, "orchestrator", c.recommended, at, Marks{Recommendation: true}); err != nil {
				t.Fatal(err)
			}
			ref := &EntryRef{At: at.Format(workitem.TimeFormat), Author: "orchestrator"}
			if c.follows {
				want.Confirms, want.Choice = ref, "the recommendation of "+ref.At+" orchestrator, confirmed."
			} else {
				want.Overrules = ref
			}
		}
		e := p.decide(th.ID, opt)
		if e.Decision == nil || !reflect.DeepEqual(*e.Decision, want) {
			t.Errorf("%s on %q reads back\n%+v\nwant\n%+v", c.permission, c.recommended, e.Decision, want)
		}
		if !strings.Contains(e.Text, "\n\nPermission: "+c.permission+"\n\n") {
			t.Errorf("the entry does not give the permission: %s", e.Text)
		}
	}
}

// An allow or a deny is the only form on a permission prompt, and is taken
// nowhere else.
func TestEachKindOfThreadTakesItsOwnForm(t *testing.T) {
	p := newDecided(t)
	th := p.prompt(".claude/settings.json", "{}")
	if _, err := ReplyWith(p.r, th.ID, "orchestrator", "allow", p.next(), Marks{Recommendation: true}); err != nil {
		t.Fatal(err)
	}
	for name, change := range map[string]func(*DecideOptions){
		"an answer":                   func(o *DecideOptions) { o.Permission, o.Answer = "", "allow" },
		"a confirmation":              func(o *DecideOptions) { o.Permission, o.Confirm = "", true },
		"a waiver":                    func(o *DecideOptions) { o.Permission, o.Waive = "", []int{1} },
		"no form":                     func(o *DecideOptions) { o.Permission = "" },
		"an allow with an answer":     func(o *DecideOptions) { o.Answer = "Go on." },
		"an allow and a confirmation": func(o *DecideOptions) { o.Confirm = true },
		"an allow and a waiver":       func(o *DecideOptions) { o.Waive = []int{1} },
		"another word":                func(o *DecideOptions) { o.Permission = "yes" },
	} {
		opt := aPermission(PermissionAllow)
		change(&opt)
		p.refused(name, th.ID, opt, th.ID+" is a permission prompt", "allow it or deny it")
	}
	// a value that is neither may be a secret, which the refusal never shows
	opt := aPermission("ghp_" + strings.Repeat("a1B2", 9))
	if err := CheckDecide(p.r, th.ID, opt); err == nil || strings.Contains(err.Error(), "a1B2") {
		t.Errorf("the refusal of an unknown permission: %v", err)
	}

	plain := p.ask()
	p.recommend(plain.ID)
	for _, permission := range []string{PermissionAllow, PermissionDeny, "yes"} {
		p.refused(permission+" on a question", plain.ID, aPermission(permission), plain.ID+" is no permission prompt", "give an answer")
	}
	waiver := aWaiver(1)
	waiver.Classes = []string{"routine"}
	p.refused("a waiver on a question", plain.ID, waiver, plain.ID+" asks for no waiver")

	w, _, ask := newWaiverAsk(t, 2)
	w.refused("an allow on a waiver ask", ask.ID, aPermission(PermissionAllow), "is no permission prompt")

	// A form takes effect at once, so it leaves the operator no act first.
	allow, waive := aPermission(PermissionAllow), aWaiver(2)
	allow.Act, waive.Act = "Turn the setting on.", "Look at it on the host."
	p.refused("an allow that leaves an act", th.ID, allow, "leaves the operator no act to carry out first")
	w.refused("a waiver that leaves an act", ask.ID, waive, "leaves the operator no act to carry out first")
}

// ADR-0433 §7: the delegate decides no prompt to write what defines it, nor
// one whose path cannot be told for sure.
func TestAPromptForWhatDefinesTheDelegateIsLeftToTheOperator(t *testing.T) {
	p := newDecided(t)
	both := func(name, id string, want ...string) {
		t.Helper()
		for _, permission := range []string{PermissionAllow, PermissionDeny} {
			p.refused(permission+", "+name, id, aPermission(permission), append(want, leaveIt)...)
		}
	}
	for _, path := range []string{
		".claude/agents/delegate.md",
		".claude/agents/my  agents/delegate.md", // the title has one space
		".opencode/agents/delegate.md",
		"opencode.json",
		"design/workflows/roles/delegate.md",
		"template/root/.claude/agents/delegate.md",
		"/w/.flai-cache/worktrees/S-0001/.claude/agents/delegate.md",
	} {
		both(path, p.prompt(path, "{}").ID, "can define the delegate")
	}
	p.r.Manifest.Layout["design"] = "docs/plan"
	both("another design folder", p.prompt("docs/plan/workflows/roles/delegate.md", "{}").ID, "can define the delegate")

	const marker = "` in S-0001's worktree. "
	for name, th := range map[string]*Thread{
		"a title of another path":             p.promptTitled("Allow Write .claude/settings.json?", ".claude/agents/delegate.md", "{}"),
		"an entry of another path":            p.promptTitled("Allow Write .claude/agents/delegate.md?", ".claude/settings.json", "{}"),
		"a path that holds the words' end":    p.promptTitled("Allow Write .claude/agents/x?", ".claude/agents/x"+marker+"/delegate.md", "{}"),
		"the words' end in what it shows":     p.prompt(".claude/settings.json", "a"+marker+"b"),
		"a title that reaches into its entry": p.promptTitled("Allow Write .claude/agents/delegate.md"+marker+"The path is protected. Reply?", ".claude/agents/delegate.md", "Reply"+marker),
	} {
		if !th.AsksPermission() {
			t.Fatalf("%s: not a permission prompt", name)
		}
		both(name, th.ID, "cannot be told for sure")
	}

	// others are decided, with odd characters in the path and the delegate's
	// path in what is shown
	for _, path := range []string{".claude/agents/planner.md", ".claude/a  b`c?/x.json", ".mcp.json", "/w/S-0001/.claude/settings.json"} {
		p.decide(p.prompt(path, "see `.claude/agents/delegate.md`").ID, aPermission(PermissionAllow))
	}
}

// What a prompt shows can hold lines like a decision, which decide nothing.
func TestAPromptThatShowsADecisionIsNotDecided(t *testing.T) {
	p := newDecided(t)
	setStatus(t, p.story, "in-progress")
	shown := Decision{Verdict: "v", Classes: []string{"protected_paths"}, Choice: "c", Permission: PermissionAllow, Reason: "r"}.text()
	for _, heading := range []string{"", "### 2026-09-17T21:02:00Z delegate (decision)\n"} {
		th := p.prompt(".claude/settings.json", heading+shown)
		back, err := Get(p.r, th.ID)
		if err != nil {
			t.Fatal(err)
		}
		if es := back.Entries(); len(es) != 1 || es[0].Decision != nil || back.Status != "open" || !back.AsksPermission() {
			t.Errorf("the prompt reads as decided: %s %+v", back.Status, es)
		}
		if got, err := Answered(p.r, p.story.ID, []string{p.agent}); err != nil || len(got) != 0 {
			t.Errorf("answered: %+v %v", got, err)
		}
		if e := p.decide(th.ID, aPermission(PermissionDeny)); e.Decision.Permission != PermissionDeny {
			t.Errorf("decided after it: %+v", e.Decision)
		}
		if _, err := Resolve(p.r, th.ID, p.agent, "denied", p.next()); err != nil {
			t.Fatal(err)
		}
	}
}

// ADR-0433 §5: a waiver names the criteria it waives, and those the thread asks
// about that it leaves open.
func TestTheDelegateWaivesWhatAThreadAsksAbout(t *testing.T) {
	type numbers = []int
	for name, c := range map[string]struct {
		waive, waives, leaves numbers
		answer                string
		recommended, confirm  bool
		paragraphs            string
	}{
		"every one":              {waive: numbers{3, 2, 4, 2}, waives: numbers{2, 3, 4}, paragraphs: "\n\nWaives: 2, 3, 4\n\nPassed over:"},
		"some":                   {waive: numbers{3}, waives: numbers{3}, leaves: numbers{2, 4}, paragraphs: "\n\nWaives: 3\n\nLeaves open: 2, 4\n\n"},
		"some, with an answer":   {waive: numbers{2, 4}, waives: numbers{2, 4}, leaves: numbers{3}, answer: "Show 3 on the host."},
		"a confirmation":         {waive: numbers{2, 3, 4}, waives: numbers{2, 3, 4}, recommended: true, confirm: true},
		"over a recommendation":  {waive: numbers{2}, waives: numbers{2}, leaves: numbers{3, 4}, recommended: true},
		"a confirmation in part": {waive: numbers{2, 3}, waives: numbers{2, 3}, leaves: numbers{4}, recommended: true, confirm: true},
	} {
		p, story, ask := newWaiverAsk(t, 4, 2, 3)
		wipLint(t, p.r)
		was := readFile(t, story.Path)
		opt := aWaiver(c.waive...)
		opt.Answer, opt.Confirm = c.answer, c.confirm
		want := Decision{Verdict: opt.Verdict, Classes: []string{"waivers"}, Choice: "the waiver of what it names below, of " + story.ID + ".", Waives: c.waives, LeavesOpen: c.leaves, PassedOver: []string{}, Reason: opt.Reason}
		if c.answer != "" {
			want.Choice = c.answer
		}
		if c.recommended {
			ref := &EntryRef{At: p.recommend(ask.ID), Author: "orchestrator"}
			if c.confirm {
				want.Confirms, want.Choice = ref, "the recommendation of "+ref.At+" orchestrator, confirmed."
			} else {
				want.Overrules = ref
			}
		}
		e := p.decide(ask.ID, opt)
		if e.Decision == nil || !reflect.DeepEqual(*e.Decision, want) {
			t.Errorf("%s reads back\n%+v\nwant\n%+v", name, e.Decision, want)
		}
		if !strings.Contains(e.Text, c.paragraphs) {
			t.Errorf("%s: the entry is %s\nwant %q in it", name, e.Text, c.paragraphs)
		}
		if readFile(t, story.Path) != was {
			t.Errorf("%s: the decision wrote the story, whose waiver is the caller's", name)
		}
	}
}

// A criterion is waived only when the thread asks about it and it is open.
func TestACriterionThatCannotBeWaivedIsRefused(t *testing.T) {
	p, story, ask := newWaiverAsk(t, 2, 3)
	for _, n := range []int{1, 4, 5, 0, -1} {
		p.refused("one not asked about", ask.ID, aWaiver(2, n), ask.ID+" does not ask about criterion ", " of "+story.ID+": waive only those it asks about")
	}
	opt := aWaiver(2)
	opt.Confirm = true
	p.refused("a confirmation with no recommendation", ask.ID, opt, "no recommendation to confirm")
	p.manifest("      waivers: false\n")
	p.refused("the class off", ask.ID, aWaiver(2), "roles.delegate.permissions.waivers is not on", leaveIt)
	p.manifest("")

	p.waiveAs("alex", "", 2)
	p.refused("one waived", ask.ID, aWaiver(2, 3), "criterion 2 of "+story.ID+" is waived already, by alex at ")
	changeStory(t, p.r, story.ID, func(it *workitem.Item) {
		it.Body = strings.Replace(it.Body, "- [ ] B46's", "- [x] B46's", 1)
	})
	p.refused("one ticked", ask.ID, aWaiver(3), "criterion 3 of "+story.ID+" is ticked, so it needs no waiver")
	changeStory(t, p.r, story.ID, func(it *workitem.Item) {
		it.Body = strings.Replace(it.Body, "- [x] B46's restart is a button", "- [ ] B46's restart is a link", 1)
	})
	p.refused("one reworded since", ask.ID, aWaiver(3), ask.ID+" does not ask about criterion 3 of "+story.ID+" as it is worded now", "1 of those it asked about changed or went since")
	if err := os.Remove(story.Path); err != nil {
		t.Fatal(err)
	}
	p.refused("a story that is gone", ask.ID, aWaiver(3), "its criteria could not be read", leaveIt)
}

// The caller writes the waiver first, so the same call is taken again when the
// decision was not written after it: on this thread, and by the delegate.
func TestACriterionTheDelegateWaivedOnTheThreadIsTaken(t *testing.T) {
	p, story, ask := newWaiverAsk(t, 2, 3, 4)
	p.waiveAs(Delegate, ask.ID, 2)
	p.waiveAs(Delegate, "TH-0009", 3)
	p.refused("waived on another thread", ask.ID, aWaiver(2, 3), "criterion 3 of "+story.ID+" is waived already, by delegate at ", " on TH-0009: leave it out")
	if e := p.decide(ask.ID, aWaiver(2)); !reflect.DeepEqual(e.Decision.Waives, []int{2}) || !reflect.DeepEqual(e.Decision.LeavesOpen, []int{4}) {
		t.Errorf("the same call again: %+v", e.Decision)
	}
}

// Every refusal of Decide is the check's too, the one of the entry's markdown
// included, which comes last.
func TestTheCheckRefusesMarkdownTheLintRejects(t *testing.T) {
	p := newDecided(t)
	wipLint(t, p.r)
	opt := anAnswer()
	opt.Answer = "This.\n\n\n\nThat."
	p.refused("two blank lines", p.ask().ID, opt, "MD012")
	if err := CheckDecide(p.r, "TH-0999", anAnswer()); err == nil {
		t.Error("the check finds a thread that is not there")
	}
}

// S-1061, ADR-0433 §5: an allow, a deny, and a waiver that leaves nothing open
// send no story in review back, and a waiver in part does.
func TestWhichDecisionsAreTheOperatorsReply(t *testing.T) {
	replies := func(p *decidedProject) []OperatorReply {
		t.Helper()
		got, err := OperatorReplies(p.r, p.story.ID, t0)
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	for _, permission := range []string{PermissionAllow, PermissionDeny} {
		p := newDecided(t)
		setStatus(t, p.story, "review")
		p.decide(p.prompt(".claude/settings.json", "{}").ID, aPermission(permission))
		if got := replies(p); len(got) != 0 {
			t.Errorf("%s: %+v", permission, got)
		}
	}
	answered := aWaiver(2, 3)
	answered.Answer = "Go on without them."
	for name, c := range map[string]struct {
		opt  DecideOptions
		want int
	}{
		"every criterion":                 {aWaiver(2, 3), 0},
		"every criterion, with an answer": {answered, 0},
		"one of two":                      {aWaiver(2), 1},
		"none":                            {DecideOptions{Answer: "Build them.", Verdict: "v", Reason: "r"}, 1},
	} {
		p, story, ask := newWaiverAsk(t, 2, 3)
		setStatus(t, story, "review")
		e := p.decide(ask.ID, c.opt)
		got := replies(p)
		if len(got) != c.want || c.want == 1 && got[0].Entry.At != e.At {
			t.Errorf("%s: %+v, want %d", name, got, c.want)
		}
	}
	// the operator's own reply before it still is one
	p, story, ask := newWaiverAsk(t, 2)
	setStatus(t, story, "review")
	p.reply(ask.ID, "alex", "Which one?")
	p.reply(ask.ID, p.agent, "Criterion 2.")
	p.decide(ask.ID, aWaiver(2))
	if got := replies(p); len(got) != 1 || got[0].Entry.Text != "Which one?" {
		t.Errorf("the operator's reply before a waiver: %+v", got)
	}
}

// A form's paragraph that flai did not write so makes the entry no decision.
func TestAMalformedFormIsNoDecision(t *testing.T) {
	read := func(form string) *Decision {
		return decisionOf("Verdict: v\n\nClass: waivers\n\nChoice: c\n\n"+form+"\n\nPassed over: "+noOther+"\n\nReason: r\n\n"+noSourceLine, nil)
	}
	for _, form := range []string{"Permission: allow", "Permission: deny", "Waives: 2", "Waives: 2, 10\n\nLeaves open: 3"} {
		if read(form) == nil {
			t.Errorf("%q is not read", form)
		}
	}
	for _, form := range []string{
		"Permission:", "Permission: yes", "Permission: Allow", "Permission: allow\n\nand more", "Permission: allow\n\nWaives: 2", "Permission: allow\n\nPermission: deny",
		"Waives:", "Waives: all", "Waives: 0", "Waives: -2", "Waives: 02", "Waives: +2", "Waives: 2,3", "Waives: 3, 2", "Waives: 2, 2", "Waives: 2, ", "Waives: 2\n\n3",
		"Leaves open: 2", "Waives: 2\n\nLeaves open:", "Waives: 2\n\nLeaves open: none", "Waives: 2\n\nLeaves open: 2, 3",
	} {
		if d := read(form); d != nil {
			t.Errorf("%q is read as %+v", form, d)
		}
	}
}
