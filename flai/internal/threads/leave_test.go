package threads

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/manifest"
)

// A thread that needs a credential awaits it until the operator answers,
// whatever status another's reply sets, and again once an agent writes after.
func TestACredentialIsAwaitedUntilTheOperatorAnswers(t *testing.T) {
	marked := func(p *decidedProject) string {
		th, err := New(p.r, NewOptions{Title: "A token", On: p.story.ID, Author: p.agent, Text: "Make one.", Now: p.next(), NeedsCredential: true})
		if err != nil {
			p.t.Fatal(err)
		}
		return th.ID
	}
	left := func(p *decidedProject) string {
		th, err := New(p.r, NewOptions{Title: "How does it go?", On: p.story.ID, Author: "alex", Text: "Say.", Now: p.next()})
		if err != nil {
			p.t.Fatal(err)
		}
		p.reply(th.ID, p.agent, "It needs a token.") // its status is answered from here
		if _, err := LeaveToOperator(p.r, th.ID, LeaveOptions{Credential: "A token."}, p.next()); err != nil {
			p.t.Fatal(err)
		}
		return th.ID
	}
	for name, open := range map[string]func(*decidedProject) string{"marked by its opener": marked, "left on the operator's thread": left} {
		t.Run(name, func(t *testing.T) {
			p := newDecided(t)
			id := open(p)
			awaits := func(when string, want bool) {
				t.Helper()
				th, err := Get(p.r, id)
				if err != nil {
					t.Fatal(err)
				}
				if got := View(p.r, th)["awaits_credential"] == true; got != want || th.AwaitsCredential(p.r) != want {
					t.Errorf("%s: awaited %v, want %v (%s)", when, got, want, th.Status)
				}
			}
			awaits("at first", true)
			p.reply(id, "agent-S-0002", "I need it too.")
			p.reply(id, "flai", "A notice.")
			awaits("after another agent and flai wrote", true)
			p.reply(id, "alex", "It is in the forge's secrets.")
			p.reply(id, "flai", "A notice.")
			awaits("after the operator wrote", false)
			if _, err := Resolve(p.r, id, "alex", "", p.next()); err != nil {
				t.Fatal(err)
			}
			awaits("once resolved", false)
		})
	}
	p := newDecided(t)
	if th := p.ask(); th.AwaitsCredential(p.r) {
		t.Error("a thread with no mark awaits a credential")
	}
}

// leave leaves the thread and answers the entry as it reads back, checking
// that the status, the pending recommendation, and whom it awaits stay.
func (p *decidedProject) leave(id string, opt LeaveOptions) Entry {
	p.t.Helper()
	was, err := Get(p.r, id)
	if err != nil {
		p.t.Fatal(err)
	}
	th, err := LeaveToOperator(p.r, id, opt, p.next())
	if err != nil {
		p.t.Fatal(err)
	}
	back, err := Read(th.Path)
	if err != nil {
		p.t.Fatal(err)
	}
	lintClean(p.t, p.r, back)
	before, _ := was.Newest()
	after, _ := back.Newest()
	if back.Status != was.Status || !reflect.DeepEqual(back.PendingRecommendation(), was.PendingRecommendation()) || !reflect.DeepEqual(after, before) || !back.AwaitsAnswerTo(p.r, p.agent) {
		p.t.Errorf("%s: a leave changed the thread: %s, pending %+v, newest %+v", id, back.Status, back.PendingRecommendation(), after)
	}
	got, err := Answered(p.r, p.story.ID, []string{p.agent})
	if err != nil || slices.ContainsFunc(got, func(a Answer) bool { return a.Thread.ID == id }) {
		p.t.Errorf("%s: a leave answers the agent: %+v %v", id, got, err)
	}
	if _, e := ReplyToOwner(p.r, back); e != nil {
		p.t.Errorf("%s: a leave is a reply to the owner: %+v", id, e)
	}
	replies, err := OperatorReplies(p.r, p.story.ID, t0)
	if err != nil || slices.ContainsFunc(replies, func(o OperatorReply) bool { return o.Thread == id }) {
		p.t.Errorf("%s: a leave is the operator's reply: %+v %v", id, replies, err)
	}
	es := back.Entries()
	return es[len(es)-1]
}

// notLeft checks that leaving is refused with each of want, and that the
// thread's file is as it was.
func (p *decidedProject) notLeft(name, id string, opt LeaveOptions, want ...string) {
	p.t.Helper()
	th, err := Get(p.r, id)
	if err != nil {
		p.t.Fatal(err)
	}
	was, _ := os.ReadFile(th.Path)
	if _, err = LeaveToOperator(p.r, id, opt, p.next()); err == nil {
		p.t.Errorf("%s: the thread is left", name)
		return
	}
	for _, w := range want {
		if !strings.Contains(err.Error(), w) {
			p.t.Errorf("%s: refused with %q, want %q", name, err, w)
		}
	}
	if now, _ := os.ReadFile(th.Path); string(now) != string(was) {
		p.t.Errorf("%s: a refused leave changed the thread:\n%s", name, now)
	}
}

func (p *decidedProject) left(id string) *Entry {
	p.t.Helper()
	th, err := Get(p.r, id)
	if err != nil {
		p.t.Fatal(err)
	}
	return th.Left(p.r)
}

const (
	hostOff      = "      host: false\n"
	hostSpendOff = "      host: false\n      spend: false\n"
)

// ADR-0433 §§ 6, 7: the delegate leaves a thread for each of three reasons,
// with a recommendation pending and without, and the entry reads back with
// what it says.
func TestTheDelegateLeavesAThreadForEachReason(t *testing.T) {
	p := newDecided(t)
	setStatus(t, p.story, "in-progress")
	p.manifest(hostOff)
	for name, c := range map[string]struct {
		opt  LeaveOptions
		want Leave
	}{
		"a credential":       {LeaveOptions{Credential: " A token that pushes images. "}, Leave{Kind: LeftForCredential, Credential: "A token that pushes images."}},
		"about the delegate": {LeaveOptions{Reason: "It asks to widen\nmy own role file."}, Leave{Kind: LeftAboutDelegate, Reason: "It asks to widen\nmy own role file."}},
		"its class":          {LeaveOptions{Classes: []string{"routine", "host"}, Reason: "It installs a package."}, Leave{Kind: LeftForClass, Classes: []string{"host", "routine"}, Reason: "It installs a package."}},
	} {
		for _, recommended := range []bool{false, true} {
			th := p.ask()
			if recommended {
				p.recommend(th.ID)
			}
			e := p.leave(th.ID, c.opt)
			if e.Author != Delegate || e.Decision != nil || e.Leave == nil || !reflect.DeepEqual(*e.Leave, c.want) {
				t.Errorf("%s: read back as %+v, %+v", name, e, e.Leave)
			}
			if !strings.HasPrefix(e.Text, "Left to the operator: this thread ") {
				t.Errorf("%s: does not say first that the thread is the operator's: %q", name, e.Text)
			}
			back, _ := Get(p.r, th.ID)
			view := View(p.r, back)
			if l, _ := view["left"].(*Entry); l == nil || l.At != e.At || (view["needs_credential"] == true) != (c.want.Kind == LeftForCredential) {
				t.Errorf("%s: the view does not say so: %v", name, view)
			}
			p.notLeft(name+", again", th.ID, c.opt, e.At)
			p.refused(name+", decided after", th.ID, anAnswer(), th.ID)
		}
	}
}

// flai sets the class itself on a waiver ask and on a permission prompt, and
// one of them that is about the delegate is left as that while its class is
// on.
func TestALeaveOnAThreadWhoseClassFlaiSets(t *testing.T) {
	r, story, agent := waiverStory(t)
	p := &decidedProject{t: t, r: r, story: story, agent: agent, at: t0}
	p.manifest("")
	waiver := askWaiver(t, r, story.ID, agent, 2)
	prompt, err := New(p.r, NewOptions{Title: "Allow Write .claude/agents/delegate.md?", On: p.story.ID, Author: p.agent, Text: p.agent + " asks to Write `.claude/agents/delegate.md`", Now: p.next()})
	if err != nil {
		t.Fatal(err)
	}
	for id, class := range map[string]string{waiver.ID: "waivers", prompt.ID: "protected_paths"} {
		p.manifest("")
		if id == prompt.ID { // which no decision settles, so it does not say to decide it
			p.notLeft(class+" on", id, LeaveOptions{}, "protected_paths, is on", "write nothing on it, and the operator answers it")
		} else {
			p.notLeft(class+" on", id, LeaveOptions{}, "all on", "decide it")
		}
		p.notLeft("another class", id, LeaveOptions{Classes: []string{"spend"}, Reason: "r"}, "flai sets itself")
		if e := p.leave(id, LeaveOptions{Reason: "It changes my definition."}); e.Leave == nil || e.Leave.Kind != LeftAboutDelegate {
			t.Errorf("%s, about the delegate: %+v", id, e.Leave)
		}
		p.manifest("      " + class + ": false\n")
		if e := p.leave(id, LeaveOptions{}); e.Leave == nil || !reflect.DeepEqual(*e.Leave, Leave{Kind: LeftForClass, Classes: []string{class}}) {
			t.Errorf("%s, its class off: %+v", id, e.Leave)
		}
	}
}

// A leave for a class stands until every class it names is on; no leave is
// ended by what an agent recommends or adds, and each is by the operator's
// answer and a new question after it.
func TestWhenALeaveStands(t *testing.T) {
	p := newDecided(t)
	setStatus(t, p.story, "in-progress")
	p.manifest(hostSpendOff)
	th := p.ask()
	e := p.leave(th.ID, LeaveOptions{Classes: []string{"host", "spend"}, Reason: "It buys a host."})
	stands := func(when string, want bool) {
		t.Helper()
		if l := p.left(th.ID); (l != nil) != want || want && l.At != e.At {
			t.Errorf("%s: stands %+v, want %v", when, l, want)
		}
	}
	stands("both off", true)
	p.manifest(hostOff)
	stands("one on", true)
	p.manifest("")
	stands("both on", false)
	if err := os.WriteFile(filepath.Join(p.r.Root, manifest.File), []byte("version: ["), 0o644); err != nil {
		t.Fatal(err)
	}
	stands("the manifest unreadable", true)
	p.notLeft("the manifest unreadable", p.ask().ID, LeaveOptions{Classes: []string{"host"}, Reason: "r"}, "cannot be read")

	// turned on, the delegate decides it, and may leave it for another class
	p.manifest("")
	p.decide(th.ID, anAnswer())
	p.manifest(hostOff)
	stands("decided, with the class off again", false)

	for _, opt := range []LeaveOptions{{Credential: "A token."}, {Reason: "It is about my settings."}, {Classes: []string{"host"}, Reason: "An install."}} {
		th = p.ask()
		e = p.leave(th.ID, opt)
		p.recommend(th.ID)
		stands("after a recommendation", true)
		p.reply(th.ID, p.agent, "And?")
		p.reply(th.ID, "orchestrator", "Noted.")
		p.reply(th.ID, Delegate, "That one.")
		stands("after others wrote", true)
		p.reply(th.ID, "alex", "Done.")
		stands("after the operator's answer", true)
		p.reply(th.ID, p.agent, "And then?")
		stands("after a new question", false)
		p.manifest("")
		p.decide(th.ID, anAnswer())
		p.manifest(hostOff)
	}

	th = p.ask()
	e = p.leave(th.ID, LeaveOptions{Classes: []string{"host"}, Reason: "An install."})
	e = p.leave(th.ID, LeaveOptions{Credential: "The host's login."})
	stands("left for a second reason", true)
	if _, err := Resolve(p.r, th.ID, "alex", "", p.next()); err != nil {
		t.Fatal(err)
	}
	stands("resolved", false)
}

// A thread that is not the delegate's, and a leave that says too little or what
// an entry may not hold, is refused, writing nothing.
func TestALeaveThatIsRefused(t *testing.T) {
	p := newDecided(t)
	p.manifest(hostOff)
	token := "ghp_" + strings.Repeat("a1B2", 9)
	th := p.ask()
	for name, c := range map[string]struct {
		opt  LeaveOptions
		want string
	}{
		"nothing":                       {LeaveOptions{}, "say what credential it needs"},
		"a blank credential":            {LeaveOptions{Credential: " \n "}, "say what credential it needs"},
		"every class on":                {LeaveOptions{Classes: []string{"spend", "design"}, Reason: "r"}, "design, spend, are all on"},
		"no reason":                     {LeaveOptions{Classes: []string{"host"}}, "has no reason"},
		"an unknown class":              {LeaveOptions{Classes: []string{"money"}, Reason: "r"}, "is no class of decision"},
		"a credential and a class":      {LeaveOptions{Credential: "A token.", Classes: []string{"host"}}, "give it alone"},
		"a secret as the credential":    {LeaveOptions{Credential: "Use " + token}, "credential has a secret's shape"},
		"a secret in the reason":        {LeaveOptions{Reason: token}, "reason has a secret's shape"},
		"a secret as a class":           {LeaveOptions{Classes: []string{token}, Reason: "r"}, "class has a secret's shape"},
		"a paragraph in the reason":     {LeaveOptions{Reason: "x\nNeeds a credential: y"}, `begins with "Needs a credential:"`},
		"a paragraph in the credential": {LeaveOptions{Credential: "x\nClass: host"}, `begins with "Class:"`},
	} {
		p.notLeft(name, th.ID, c.opt, c.want)
	}

	about := LeaveOptions{Reason: "It is about me."}
	p.reply(th.ID, "alex", "This.")
	p.notLeft("answered", th.ID, about, "the operator wrote on")
	if _, err := Resolve(p.r, th.ID, "alex", "", p.next()); err != nil {
		t.Fatal(err)
	}
	p.notLeft("resolved", th.ID, about, "is resolved")
	own, err := New(p.r, NewOptions{Title: "Mine", On: p.story.ID, Author: Delegate, Text: "Which?", Now: p.next()})
	if err != nil {
		t.Fatal(err)
	}
	p.notLeft("its own", own.ID, about, "the delegate opened")
	marked, err := New(p.r, NewOptions{Title: "A token", On: p.story.ID, Author: p.agent, Text: "Create one.", Now: p.next(), NeedsCredential: true})
	if err != nil {
		t.Fatal(err)
	}
	p.notLeft("marked already", marked.ID, LeaveOptions{Credential: "A token."}, "marked it as needing a credential")
	if _, err := LeaveToOperator(p.r, "TH-9999", about, p.next()); err == nil {
		t.Error("a thread that is not there is left")
	}
}

// A heading with the mark that flai did not write is no leave, and no author
// takes a name that ends in it.
func TestAnEntryThatOnlyLooksLikeALeaveIsNone(t *testing.T) {
	p := newDecided(t)
	setStatus(t, p.story, "in-progress")
	th := p.ask()
	p.reply(th.ID, Delegate, Leave{Kind: LeftAboutDelegate, Reason: "r"}.text())
	if _, err := Reply(p.r, th.ID, Delegate+leftMark, "x", p.next()); err == nil || !strings.Contains(err.Error(), "(left)") {
		t.Errorf("an author named with the mark: %v", err)
	}
	back, _ := Get(p.r, th.ID)
	for i, text := range []string{
		"That one.",
		"Left to the operator: because.",
		Leave{Kind: LeftForCredential}.text(),
		Leave{Kind: LeftForClass, Reason: "r"}.text(),
		Leave{Kind: LeftAboutDelegate}.text(),
		Leave{Kind: LeftAboutDelegate, Reason: "r", Credential: "c"}.text(),
	} {
		back.Body += "\n### 2026-09-17T23:0" + string(rune('0'+i)) + ":00Z delegate (left)\n" + text + "\n"
	}
	if err := back.Save(); err != nil {
		t.Fatal(err)
	}
	back, _ = Get(p.r, th.ID)
	for _, e := range back.Entries() {
		if e.Leave != nil {
			t.Errorf("read as a leave: %q", e.Text)
		}
	}
	if es := back.Entries(); len(es) != 8 || es[7].Author != Delegate || back.Left(p.r) != nil || !back.AwaitsAnswerTo(p.r, p.agent) {
		t.Errorf("the thread is not as it was: %+v", es)
	}
}

// A recommendation on a thread the delegate marked as needing a credential is
// not confirmed by timeout once the delegate is off.
func TestTheTimeoutConfirmsNothingOnAThreadLeftForACredential(t *testing.T) {
	p := newDecided(t)
	th := p.ask()
	p.recommend(th.ID)
	p.leave(th.ID, LeaveOptions{Credential: "A token."})
	if _, err := ConfirmByTimeout(p.r, th.ID, 1, p.next()); err == nil || !strings.Contains(err.Error(), "the delegate marked "+th.ID+" as needing a credential") {
		t.Errorf("confirmed by timeout: %v", err)
	}
	if _, err := Confirm(p.r, th.ID, "alex", p.next()); err != nil {
		t.Errorf("the operator confirms it: %v", err)
	}
}
