package threads

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/workflow"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

var (
	readCommit = strings.Repeat("c", 40)
	blobA      = strings.Repeat("a", 40)
	blobB      = strings.Repeat("b", 64)
)

// anAgreement is an agreement flai takes, for a case to change.
func anAgreement(files ...AgreedFile) DecideOptions {
	if len(files) == 0 {
		files = []AgreedFile{{Path: ".claude/settings.json", Mode: "100644", Blob: blobA}}
	}
	return DecideOptions{Accept: &Agreement{Commit: readCommit, Files: files}, Verdict: "It may land.", Reason: "I read each of them."}
}

// aNo is an answer to a request that agrees to nothing.
func aNo() DecideOptions {
	return DecideOptions{Answer: "Take the new tool out first.", Verdict: "Not yet.", Reason: "It widens the tools."}
}

// newAcceptAsk is a project with a story in review and the orchestrator's
// request for its acceptance.
func newAcceptAsk(t *testing.T) (*decidedProject, *Thread) {
	t.Helper()
	p := newDecided(t)
	wipLint(t, p.r)
	setStatus(t, p.story, "review")
	return p, p.askAcceptance()
}

func (p *decidedProject) askAcceptance() *Thread {
	p.t.Helper()
	th, err := New(p.r, p.acceptAsk())
	if err != nil {
		p.t.Fatal(err)
	}
	return th
}

// acceptAsk is a request flai opens, for a case to change.
func (p *decidedProject) acceptAsk() NewOptions {
	return NewOptions{Title: "May it land", On: p.story.ID, Author: "orchestrator", Text: "It changes a protected path.", AskAcceptance: true, Now: p.next()}
}

// threadFiles are the names of the thread files there are.
func (p *decidedProject) threadFiles() []string {
	p.t.Helper()
	files, err := filepath.Glob(filepath.Join(Dir(p.r), "*"))
	if err != nil {
		p.t.Fatal(err)
	}
	return files
}

func TestTheRequestForAnAcceptanceIsAMarkOfTheThread(t *testing.T) {
	p, th := newAcceptAsk(t)
	if doc := p.file(th.ID); !strings.Contains(doc, "\nasks_acceptance: true\nstatus: open\n") {
		t.Errorf("the mark is not written:\n%s", doc)
	}
	back, err := Get(p.r, th.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !back.AsksAcceptance || len(back.Unknown) > 0 || back.OpenedForOperatorAlone() {
		t.Errorf("read back: %+v", back)
	}
	plain := p.ask()
	if doc := p.file(plain.ID); plain.AsksAcceptance || strings.Contains(doc, "asks_acceptance") {
		t.Errorf("a thread without the mark has it:\n%s", doc)
	}
}

func TestARequestForAnAcceptanceIsRefused(t *testing.T) {
	p := newDecided(t)
	setStatus(t, p.story, "review")
	for name, c := range map[string]struct {
		change func(*NewOptions)
		want   string
	}{
		"by the story's agent":  {func(o *NewOptions) { o.Author = p.agent }, "only the orchestrator asks"},
		"by the operator":       {func(o *NewOptions) { o.Author = "alex" }, "only the orchestrator asks"},
		"by the delegate":       {func(o *NewOptions) { o.Author = Delegate }, "only the orchestrator asks"},
		"on a document":         {func(o *NewOptions) { o.On = "design/system/plan.md" }, "design/system/plan.md is not a story"},
		"on a story not there":  {func(o *NewOptions) { o.On = "S-0999" }, "S-0999"},
		"in backlog":            {func(o *NewOptions) { o.On = p.sams.ID }, "is backlog, and the orchestrator accepts a story from review"},
		"with a waiver":         {func(o *NewOptions) { o.AskWaiver = []int{1} }, "waive"},
		"with a credential":     {func(o *NewOptions) { o.NeedsCredential = true }, "needs no credential"},
		"for the operator":      {func(o *NewOptions) { o.OperatorOnly = true }, "leave out one of the two"},
		"as a permission title": {func(o *NewOptions) { o.Title = "Allow Write .claude/settings.json?" }, "another title"},
	} {
		opt := p.acceptAsk()
		c.change(&opt)
		if th, err := New(p.r, opt); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %+v and %v, want %q", name, th, err, c.want)
		}
	}
	for _, state := range []string{"in-progress", "done"} {
		p := newDecided(t)
		setStatus(t, p.story, state)
		if _, err := RequestStory(p.r, p.story.ID, "orchestrator"); err == nil || !strings.Contains(err.Error(), " is "+state) {
			t.Errorf("%s: %v", state, err)
		}
	}
	if files := p.threadFiles(); len(files) != 0 {
		t.Errorf("a refused request wrote %v", files)
	}
}

// A waiver and an acceptance are two threads, a criterion to waive there or not.
func TestARequestAsksForNoWaiverBeside(t *testing.T) {
	p, _, _ := newWaiverAsk(t, 2)
	setStatus(t, p.story, "review")
	opt := p.acceptAsk()
	opt.AskWaiver = []int{3}
	if _, err := New(p.r, opt); err == nil || !strings.Contains(err.Error(), "open one for each") {
		t.Errorf("both on one thread: %v", err)
	}
}

// The orchestrator accepts from review with the validating lane and without
// it, and never from the lane, which flai serve lands a story from.
func TestARequestIsForTheStateTheOrchestratorAcceptsFrom(t *testing.T) {
	board, err := os.ReadFile("../../../template/root/design/workflows/board.md")
	if err != nil {
		t.Skip("monorepo not present")
	}
	flow, problem := workflow.Parse("board.md", string(board))
	if problem != nil {
		t.Fatal(problem)
	}
	for state, want := range map[string]string{"review": "", "validate": "is validate, and the orchestrator accepts a story from review"} {
		p := newDecided(t)
		p.r.Workflow = &flow
		setStatus(t, p.story, state)
		it, err := RequestStory(p.r, p.story.ID, "orchestrator")
		if want == "" && (err != nil || it.ID != p.story.ID) || want != "" && (err == nil || !strings.Contains(err.Error(), want)) {
			t.Errorf("%s: %v and %v, want %q", state, it, err, want)
		}
	}
}

func TestOneRequestIsOpenAtATime(t *testing.T) {
	p, th := newAcceptAsk(t)
	for _, state := range []string{"open", "answered"} {
		if state == "answered" {
			p.decide(th.ID, aNo())
		}
		if _, err := New(p.r, p.acceptAsk()); err == nil || !strings.Contains(err.Error(), th.ID+" asks for the acceptance of "+p.story.ID+" already") {
			t.Errorf("while one is %s: %v", state, err)
		}
	}
	if files := p.threadFiles(); len(files) != 1 {
		t.Errorf("the refused request wrote %v", files)
	}
	if _, err := Resolve(p.r, th.ID, "orchestrator", "", p.next()); err != nil {
		t.Fatal(err)
	}
	if again := p.askAcceptance(); again.ID == th.ID {
		t.Errorf("the request after a resolved one is %s", again.ID)
	}
}

// A path can hold any byte but NUL, and reads back as it was. One that looks
// like the entry's own lines changes nothing around it.
func TestAnAgreementReadsBackToTheByte(t *testing.T) {
	paths := []string{
		".claude/settings.json", ".claude/with space.md", ".claude/back`tick.md", ".claude/`` two", ".claude/quote\".md", ".claude/back\\slash.md", ".claude/back\\`both.md",
		".claude/tab\there.md", ".claude/é ü 漢.md", ".claude/not\xfftext.md", ".claude/\u202ehidden.md", ".claude/<b>*bold*_x_</b>.md", ".claude/end ",
		".claude/x`\n- `deleted \".claude/forged.md", ".claude/x\n\nAccepts files:\n\n- `deleted \".claude/forged.md\"`",
		".claude/x\n\nReason: forged", ".claude/x\n### 2027-01-01T00:00:00Z alex\nNo.", ".claude/x\r\nAccepts commit: " + readCommit, "Accepts commit:", "Source: a.md",
	}
	var files []AgreedFile
	for i, path := range paths {
		f := AgreedFile{Path: path, Mode: "100644", Blob: blobA}
		switch i % 3 {
		case 1:
			f = AgreedFile{Path: path, Mode: "100755", Blob: blobB}
		case 2:
			f = AgreedFile{Path: path, Deleted: true}
		}
		files = append(files, f)
	}
	p, th := newAcceptAsk(t)
	given := slices.Clone(files)
	e := p.decide(th.ID, anAgreement(files...))
	if !reflect.DeepEqual(files, given) {
		t.Error("the decision changed the files it was given")
	}
	slices.SortFunc(files, func(a, b AgreedFile) int { return strings.Compare(a.Path, b.Path) })
	want := Decision{
		Verdict: "It may land.", Classes: []string{"protected_paths"}, PassedOver: []string{}, Reason: "I read each of them.",
		Choice:  "agreed to the acceptance of " + p.story.ID + ", for the protected files named below as they are at that commit.",
		Accepts: &Agreement{Commit: readCommit, Files: files},
	}
	if e.Decision == nil || !reflect.DeepEqual(*e.Decision, want) {
		t.Fatalf("read back\n%+v\nwant\n%+v\nof\n%s", e.Decision, want, e.Text)
	}
	if back, _ := Get(p.r, th.ID); len(back.Entries()) != 2 {
		t.Errorf("a path reads as an entry: %+v", back.Entries())
	}
}

func TestTheWordsOfAnAgreement(t *testing.T) {
	p, th := newAcceptAsk(t)
	e := p.decide(th.ID, anAgreement(AgreedFile{Path: ".claude/b.md", Deleted: true}, AgreedFile{Path: ".claude/a.md", Mode: "100644", Blob: blobA}))
	want := "Accepts commit: " + readCommit + "\n\nAccepts files:\n\n- `100644 " + blobA + " \".claude/a.md\"`\n- `deleted \".claude/b.md\"`\n\nPassed over:"
	if !strings.Contains(e.Text, want) {
		t.Errorf("the entry has not\n%s\nin\n%s", want, e.Text)
	}
}

// What flai did not write to the letter is no decision, so that nothing reads
// as an agreement to something else.
func TestAMalformedAgreementIsNoDecision(t *testing.T) {
	read := func(form string) *Decision {
		return decisionOf("Verdict: v\n\nClass: protected_paths\n\nChoice: c\n\n"+form+"\n\nPassed over: "+noOther+"\n\nReason: r\n\n"+noSourceLine, nil)
	}
	commit, a, b := "Accepts commit: "+readCommit, "- `100644 "+blobA+" \"a\"`", "- `deleted \"b\"`"
	good := commit + "\n\nAccepts files:\n\n" + a + "\n" + b
	if d := read(good); d == nil || d.Accepts == nil {
		t.Fatalf("%q is not read", good)
	}
	for name, form := range map[string]string{
		"no files":             commit,
		"no commit":            "Accepts files:\n\n" + a,
		"an empty list":        commit + "\n\nAccepts files:",
		"a short commit":       strings.Replace(good, readCommit, "ccccccc", 1),
		"a short blob":         strings.Replace(good, blobA, "aaaaaaa", 1),
		"another order":        commit + "\n\nAccepts files:\n\n" + b + "\n" + a,
		"a file twice":         commit + "\n\nAccepts files:\n\n" + a + "\n" + a,
		"an empty path":        strings.Replace(good, `"b"`, `""`, 1),
		"a path not quoted so": strings.Replace(good, `"b"`, `"\x62"`, 1),
		"a broken escape":      strings.Replace(good, `"b"`, `"\q"`, 1),
		"a line of words":      good + "\nand the rest",
		"a blank line between": commit + "\n\nAccepts files:\n\n" + a + "\n\n" + b,
		"a permission too":     "Permission: allow\n\n" + good,
		"a waiver too":         "Waives: 1\n\n" + good,
		"the commit twice":     good + "\n\n" + commit,
	} {
		if d := read(form); d != nil {
			t.Errorf("%s is read as %+v", name, d)
		}
	}
}

func TestARequestTakesAnAgreementOrAnAnswer(t *testing.T) {
	p, th := newAcceptAsk(t)
	if _, err := ReplyWith(p.r, th.ID, "analyzer", "Accept it.", p.next(), Marks{Recommendation: true}); err != nil {
		t.Fatal(err)
	}
	for name, c := range map[string]struct {
		change func(*DecideOptions)
		want   string
	}{
		"a confirmation":                 {func(o *DecideOptions) { o.Accept, o.Confirm = nil, true }, "read as an agreement and agree to nothing"},
		"an agreement and confirmation":  {func(o *DecideOptions) { o.Confirm = true }, "read as an agreement and agree to nothing"},
		"an agreement and an answer":     {func(o *DecideOptions) { o.Answer = "Yes." }, "takes one form"},
		"an agreement and an allow":      {func(o *DecideOptions) { o.Permission = PermissionAllow }, "no write on it to allow"},
		"an allow":                       {func(o *DecideOptions) { o.Accept, o.Permission = nil, PermissionAllow }, "no write on it to allow"},
		"a waiver":                       {func(o *DecideOptions) { o.Accept, o.Waive = nil, []int{1} }, "no criterion to waive"},
		"nothing":                        {func(o *DecideOptions) { o.Accept = nil }, "has no choice"},
		"another class":                  {func(o *DecideOptions) { o.Classes = []string{"routine"} }, "is a request for an acceptance, whose class is protected_paths"},
		"another class with its own":     {func(o *DecideOptions) { o.Classes = []string{"protected_paths", "design"} }, "and not design"},
		"no verdict":                     {func(o *DecideOptions) { o.Verdict = "" }, "no verdict"},
		"a short commit":                 {func(o *DecideOptions) { o.Accept = &Agreement{Commit: "ccccccc", Files: o.Accept.Files} }, "does not give one full commit hash"},
		"no files":                       {func(o *DecideOptions) { o.Accept = &Agreement{Commit: readCommit} }, "does not give one full commit hash"},
		"a file with no fingerprint":     {func(o *DecideOptions) { *o = anAgreement(AgreedFile{Path: "a"}) }, "does not give one full commit hash"},
		"a file deleted that is there":   {func(o *DecideOptions) { *o = anAgreement(AgreedFile{Path: "a", Blob: blobA, Deleted: true}) }, "does not give one full commit hash"},
		"a reason that forges the files": {func(o *DecideOptions) { o.Reason = "Good.\nAccepts files: all" }, `begins with "Accepts files:"`},
	} {
		opt := anAgreement()
		c.change(&opt)
		p.refused(name, th.ID, opt, c.want)
	}

	plain := p.ask()
	p.refused("an agreement on another thread", plain.ID, anAgreement(), "does not ask for the acceptance of a story")
	prompt := p.prompt(".claude/settings.json", "{}")
	p.refused("an agreement on a permission prompt", prompt.ID, anAgreement(), "does not ask for the acceptance of a story")

	p.manifest("      protected_paths: false\n")
	p.refused("an agreement with the class off", th.ID, anAgreement(), "roles.delegate.permissions.protected_paths is not on")
	p.refused("an answer with the class off", th.ID, aNo(), "roles.delegate.permissions.protected_paths is not on")
	p.manifest("")

	e := p.decide(th.ID, aNo())
	if e.Decision == nil || e.Decision.Accepts != nil || !slices.Equal(e.Decision.Classes, []string{"protected_paths"}) {
		t.Errorf("an answer reads back as %+v", e.Decision)
	}
	p.refused("an agreement right after a decision", th.ID, anAgreement(), "the delegate decided")
}

// An agreement asks nothing more of the story, so it does not go back. A no
// does, as S-1136 has it.
func TestOnlyANoSendsTheStoryBack(t *testing.T) {
	for name, c := range map[string]struct {
		opt  DecideOptions
		want int
	}{"an agreement": {anAgreement(), 0}, "a no": {aNo(), 1}} {
		p, th := newAcceptAsk(t)
		p.decide(th.ID, c.opt)
		got, err := OperatorReplies(p.r, p.story.ID, t0)
		if err != nil || len(got) != c.want {
			t.Errorf("%s: %+v and %v, want %d", name, got, err, c.want)
		}
	}
}

// The newest decision counts, and after an agreement the operator's word ends
// it, in the order they were written within one second too.
func TestTheNewestDecisionOnTheRequestsIsRead(t *testing.T) {
	type lab struct {
		*decidedProject
		th *Thread
	}
	decide := func(l lab, id string, opt DecideOptions, at time.Time) {
		l.t.Helper()
		if _, err := Decide(l.r, id, opt, at); err != nil {
			l.t.Fatal(err)
		}
	}
	reply := func(l lab, author, text string, at time.Time) {
		l.t.Helper()
		if _, err := Reply(l.r, l.th.ID, author, text, at); err != nil {
			l.t.Fatal(err)
		}
	}
	resolve := func(l lab, author, reason string, at time.Time) {
		l.t.Helper()
		if _, err := Resolve(l.r, l.th.ID, author, reason, at); err != nil {
			l.t.Fatal(err)
		}
	}
	// again resolves the request and opens a second one.
	again := func(l lab) *Thread {
		resolve(l, "orchestrator", "", l.next())
		return l.askAcceptance()
	}
	for _, c := range []struct {
		name     string
		then     func(l lab)
		agrees   bool
		answered string // the operator's entry that ends it
		thread   string
	}{
		{"nothing more", func(lab) {}, true, "", "TH-0001"},
		{"the operator answers", func(l lab) { reply(l, "alex", "No.", l.next()) }, true, "No.", "TH-0001"},
		{"the operator answers in the same second", func(l lab) { reply(l, "alex", "No.", l.at) }, true, "No.", "TH-0001"},
		{"the orchestrator writes", func(l lab) { reply(l, "orchestrator", "Thanks.", l.next()) }, true, "", "TH-0001"},
		{"the orchestrator resolves", func(l lab) { resolve(l, "orchestrator", "Accepted.", l.next()) }, true, "", "TH-0001"},
		{"the operator resolves", func(l lab) { resolve(l, "alex", "", l.next()) }, true, "", "TH-0001"},
		{"the operator resolves with a long reason", func(l lab) { resolve(l, "alex", "Fine.\n\nGo on.", l.next()) }, true, "", "TH-0001"},
		{"the operator resolves and answers", func(l lab) {
			resolve(l, "alex", "", l.next())
			reply(l, "alex", "No, wait.", l.next())
		}, true, "No, wait.", "TH-0001"},
		{"the operator resolves and answers in one second", func(l lab) {
			resolve(l, "alex", "", l.next())
			reply(l, "alex", "No, wait.", l.at)
		}, true, "Resolved.\n\nNo, wait.", "TH-0001"},
		{"the operator resolves with a reason and answers in one second", func(l lab) {
			resolve(l, "alex", "fine", l.next())
			reply(l, "alex", "No, wait.", l.at)
		}, true, "Resolved: fine\n\nNo, wait.", "TH-0001"},
		{"the operator answers and resolves in one second", func(l lab) {
			reply(l, "alex", "No.", l.next())
			resolve(l, "alex", "", l.at)
		}, true, "No.\n\nResolved.", "TH-0001"},
		{"a plain entry by delegate", func(l lab) { reply(l, Delegate, "I take it back.", l.next()) }, true, "", "TH-0001"},
		{"a later no on the thread", func(l lab) {
			reply(l, "orchestrator", "And now?", l.next())
			decide(l, l.th.ID, aNo(), l.next())
		}, false, "", "TH-0001"},
		{"a later no on a second request", func(l lab) { decide(l, again(l).ID, aNo(), l.next()) }, false, "", "TH-0002"},
		{"a second request not decided", func(l lab) { again(l) }, true, "", "TH-0001"},
		{"a later agreement on a second request", func(l lab) { decide(l, again(l).ID, anAgreement(), l.next()) }, true, "", "TH-0002"},
		{"a no in the same second on a second request", func(l lab) { decide(l, again(l).ID, aNo(), t0.Add(time.Hour)) }, false, "", "TH-0002"},
	} {
		t.Run(c.name, func(t *testing.T) {
			p, th := newAcceptAsk(t)
			p.at = t0.Add(time.Hour)
			l := lab{p, th}
			decide(l, th.ID, anAgreement(), p.at)
			c.then(l)
			_, d, err := NewestAcceptanceDecision(p.r, p.story.ID)
			if err != nil || d == nil {
				t.Fatalf("%+v and %v", d, err)
			}
			answered := ""
			if d.Answered != nil {
				answered = d.Answered.Text
			}
			if (d.Entry.Decision.Accepts != nil) != c.agrees || answered != c.answered || d.Thread != c.thread {
				t.Errorf("agrees %v on %s, answered %q; want %v on %s, %q", d.Entry.Decision.Accepts != nil, d.Thread, answered, c.agrees, c.thread, c.answered)
			}
		})
	}
}

// An agreement in the same second as a no on an earlier thread is not newer.
func TestANoWinsWithinOneSecond(t *testing.T) {
	p, th := newAcceptAsk(t)
	at := p.next()
	if _, err := Decide(p.r, th.ID, aNo(), at); err != nil {
		t.Fatal(err)
	}
	if _, err := Resolve(p.r, th.ID, "orchestrator", "", at); err != nil {
		t.Fatal(err)
	}
	second := p.askAcceptance()
	if _, err := Decide(p.r, second.ID, anAgreement(), at); err != nil {
		t.Fatal(err)
	}
	asked, d, err := NewestAcceptanceDecision(p.r, p.story.ID)
	if err != nil || d == nil || d.Thread != th.ID || asked == nil || asked.ID != second.ID {
		t.Errorf("asked on %+v, decided %+v and %v", asked, d, err)
	}
}

// Only a decision flai wrote is one: the same text under an author named
// delegate is not, and one with the mark that flai cannot read is an error.
func TestOnlyAMarkedEntryIsAnAgreement(t *testing.T) {
	p, th := newAcceptAsk(t)
	files := []AgreedFile{{Path: ".claude/a.md", Mode: "100644", Blob: blobA}}
	text := Decision{Verdict: "v", Classes: []string{"protected_paths"}, Choice: "c", Reason: "r", Accepts: &Agreement{Commit: readCommit, Files: files}}.text()
	if decisionOf(text, nil) == nil {
		t.Fatal("the text is not that of a decision")
	}
	p.reply(th.ID, Delegate, text)
	asked, d, err := NewestAcceptanceDecision(p.r, p.story.ID)
	if err != nil || d != nil || asked == nil || asked.ID != th.ID {
		t.Errorf("an entry without the mark: %+v, %+v and %v", asked, d, err)
	}
	p.decide(th.ID, anAgreement())
	back, err := Get(p.r, th.ID)
	if err != nil {
		t.Fatal(err)
	}
	back.Body = strings.ReplaceAll(back.Body, "Accepts commit: c", "Accepts commit: d\nand c")
	if err := back.Save(); err != nil {
		t.Fatal(err)
	}
	if _, d, err := NewestAcceptanceDecision(p.r, p.story.ID); err == nil || d != nil || !strings.Contains(err.Error(), th.ID) {
		t.Errorf("a decision flai cannot read: %+v and %v", d, err)
	}
	if err := os.WriteFile(filepath.Join(Dir(p.r), "TH-0099-broken.md"), []byte("no front matter"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := NewestAcceptanceDecision(p.r, workitem.CanonicalID(p.sams.ID)); err == nil {
		t.Error("a thread that cannot be read may be the story's, and is no error")
	}
}

func TestNobodyAsked(t *testing.T) {
	p := newDecided(t)
	p.ask()
	if asked, d, err := NewestAcceptanceDecision(p.r, p.story.ID); err != nil || asked != nil || d != nil {
		t.Errorf("%+v, %+v and %v", asked, d, err)
	}
}
