package threads

import (
	"os"
	"reflect"
	"strings"
	"testing"
)

// words is a text of n words.
func words(n int) string { return strings.TrimSpace(strings.Repeat("word ", n-1)) + " end." }

// ADR-0433 § 11: the longest summary is taken, and one word more is refused,
// naming the field and by how much. What holds no letter or digit is no word.
func TestADecisionsSummaryIsHeldToItsLength(t *testing.T) {
	p := newDecided(t)
	opt := anAnswer()
	opt.Verdict, opt.Reason = "word - "+words(24), words(60)+"\n\n"+words(60)
	if d := p.decide(p.ask().ID, opt).Decision; d == nil || d.Verdict != opt.Verdict || d.Reason != opt.Reason {
		t.Errorf("read back: %+v", d)
	}

	id := p.ask().ID
	opt = anAnswer()
	opt.Verdict = words(26)
	p.refused("a verdict of 26 words", id, opt, "the decision on "+id+": the verdict has 26 words, 1 over the limit of 25")
	opt = anAnswer()
	opt.Reason = words(121)
	p.refused("a reason of 121 words", id, opt, "the decision on "+id+": the reason has 121 words, 1 over the limit of 120")
}

// An ID of each kind of record is refused in a verdict, and what only looks
// like one is taken.
func TestAVerdictNamesNoID(t *testing.T) {
	p := newDecided(t)
	id := p.ask().ID
	for _, named := range []string{"E-0046", "S-39", "T-4939", "I-0636", "TH-1836", "MS-1019", "ADR-0433", "D-0824", "P-03"} {
		for _, verdict := range []string{"Do as " + named + " says.", "(`" + named + "`): do so.", "Read docs/" + named + "-a-name.md first.", named + "_notes come first.", "_" + named + "_ waits for __" + named + "__.", "Keep what was there pre-" + named + "."} {
			opt := anAnswer()
			opt.Verdict = verdict
			p.refused(verdict, id, opt, "the verdict names "+named+": say in words what it is, and leave the ID to the reason or the source")
		}
	}
	opt := anAnswer()
	opt.Verdict = "S-1136 waits for TH-1836, and S-1136 for S-1137."
	p.refused("three IDs", id, opt, "the verdict names S-1136, TH-1836, and S-1137: say in words what they are, and leave the IDs to the reason or the source")

	opt.Verdict = "Write UTF-8 with its SHA-256 from 2027-01-01 on, in version 1.141.0, as GPT-4 and COVID-19 are written."
	p.decide(id, opt)
	opt.Verdict = "Sign releases with ECDSA-P-256, and never with P-384."
	p.decide(p.ask().ID, opt)
}

// Every rule broken is in the one refusal, each on its own line.
func TestASummaryIsRefusedWithEveryRuleItBreaks(t *testing.T) {
	p := newDecided(t)
	opt := anAnswer()
	opt.Verdict, opt.Reason = "Per TH-1836 and S-1136, "+words(27), words(140)
	id := p.ask().ID
	p.refused("three rules", id, opt, "the decision on "+id+": it breaks 3 of the rules for a summary:\n"+
		"the verdict has 31 words, 6 over the limit of 25\n"+
		"the verdict names TH-1836 and S-1136: say in words what they are, and leave the IDs to the reason or the source\n"+
		"the reason has 140 words, 20 over the limit of 120")
	opt = anAnswer()
	opt.Verdict = words(20) + "\n" + words(20)
	p.refused("two lines, too long", id, opt, "it breaks 2 of the rules", "more than one line", "40 words, 15 over")
	for _, none := range []string{"", " \n ", "-", "...", "**!**"} {
		opt.Verdict = none
		p.refused("the verdict "+none, id, opt, "it has no verdict")
	}
}

// A refusal shows nothing of a text with a secret's shape, whatever other rule
// the text breaks.
func TestARefusedSummaryShowsNoSecret(t *testing.T) {
	p := newDecided(t)
	th := p.ask()
	secret := "ghp_" + strings.Repeat("a1B2", 9)
	opt := anAnswer()
	opt.Verdict = "Per S-1136 " + words(30) + " " + secret
	p.refused("a secret", th.ID, opt, "secret's shape", RuleSecret)
	if _, err := Decide(p.r, th.ID, opt, p.next()); err == nil || strings.Contains(err.Error(), secret) || strings.Contains(err.Error(), "S-1136") {
		t.Errorf("the refusal shows the text: %v", err)
	}
}

// An ID stands alone when nothing beside it in its sentence or its list entry
// says what it is.
func TestAnIDThatStandsAloneIsFound(t *testing.T) {
	for _, c := range []struct {
		text string
		want []string
	}{
		{"Per ADR-0433.", []string{"ADR-0433"}},
		{"S-1136", []string{"S-1136"}},
		{"See the story `S-1136` and, as in the thread **TH-1836**!", []string{"S-1136", "TH-1836"}},
		{"It is smaller. See S-1136 and S-1137. It is also cheaper.", []string{"S-1136", "S-1137"}},
		{"It is smaller (see it all). (Per ADR-0433.) Also cheaper.", []string{"ADR-0433"}},
		{"Do both:\n- S-1136\n- the smaller one, S-1137\n- S-1138", []string{"S-1136", "S-1138"}},
		{"1. S-1136\n2. Then merge S-1137", []string{"S-1136"}},
		{"Cf. ADR-0433, section 11.", []string{"ADR-0433"}},
		{"Per [ADR-0433](../adrs/0433-a-delegate-role-decides.md).", []string{"ADR-0433"}},
		{"As ADR-0433's. The order is open.", []string{"ADR-0433"}},
		{"The order is open.\n\nADR-0433\n\nIt costs less.", []string{"ADR-0433"}},
		{"ADR-0433 leaves the order open.", nil},
		{"The order is left open by ADR-0433.", nil},
		{"The order is left open\nby ADR-0433, and\nS-1136.", nil},
		{"The order is left open, e.g. by ADR-0433.", nil},
		{"It is smaller. Nothing is named.", nil},
		{"As in __S-1136__ and _S-1137_.", []string{"S-1136", "S-1137"}},
		{"```flai check``` passes.\n\nPer S-1136.", []string{"S-1136"}},
		{"Run this:\n\n```bash\nS-1136\n```\n\nThen wait.", nil},
		{"Use UTF-8.", nil},
		{"", nil},
	} {
		if got := idsAlone(c.text); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%q: %v stand alone, want %v", c.text, got, c.want)
		}
	}
}

// An ID that stands alone is found in each field the delegate wrote, and keeps
// no decision from being written.
func TestAnIDThatStandsAloneIsWrittenAndFound(t *testing.T) {
	p := newDecided(t)
	th := p.ask()
	opt := anAnswer()
	opt.Answer, opt.Act, opt.PassedOver, opt.Reason = "Per S-0001.", "As in T-0002.", []string{"Wait a week", "S-0003", "TH-0004."}, "It is easier to undo. See ADR-0005 and D-0006."
	if _, err := Decide(p.r, th.ID, opt, p.next()); err != nil {
		t.Fatal(err)
	}
	back, err := Read(th.Path)
	if err != nil {
		t.Fatal(err)
	}
	found := back.SummaryFindings()
	if len(found) != 1 {
		t.Fatalf("found %+v", found)
	}
	const says = " with no words beside it that say what it is"
	want := []SummaryBreak{
		{"the choice names S-0001" + says, true}, {"the act names T-0002" + says, true},
		{"an option passed over names S-0003 and TH-0004" + says, true}, {"the reason names ADR-0005 and D-0006" + says, true},
	}
	if !reflect.DeepEqual(found[0].Breaks, want) {
		t.Errorf("breaks %+v\nwant %+v", found[0].Breaks, want)
	}
	data, err := os.ReadFile(th.Path)
	if err != nil {
		t.Fatal(err)
	}
	if line := strings.Split(string(data), "\n")[found[0].Line-1]; line != "### "+found[0].At+" delegate (decision)" {
		t.Errorf("line %d is %q", found[0].Line, line)
	}
}

// What flai writes in a decision breaks no rule: a confirmation's choice, the
// class, the source, and the recommendation overruled.
func TestTheWordsFlaiWritesBreakNoSummaryRule(t *testing.T) {
	p := newDecided(t)
	confirmed, overruled := p.ask(), p.ask()
	p.recommend(confirmed.ID)
	p.recommend(overruled.ID)
	opt := anAnswer()
	opt.NoAct = true
	opt.Source = Source{Path: "design/system/plan.md", Heading: "shape"}
	p.decide(overruled.ID, opt)
	opt.Confirm, opt.Answer = true, ""
	p.decide(confirmed.ID, opt)
	for _, id := range []string{confirmed.ID, overruled.ID} {
		th, err := Get(p.r, id)
		if err != nil {
			t.Fatal(err)
		}
		if found := th.SummaryFindings(); len(found) != 0 {
			t.Errorf("%s: %+v", id, found)
		}
	}
}

// S-1137: nor do the words flai writes for a permission prompt, a waiver, and
// an agreement, which name the story.
func TestTheWordsOfTheThreeFormsBreakNoSummaryRule(t *testing.T) {
	decided := func(t *testing.T, p *decidedProject, th *Thread, opt DecideOptions) {
		t.Helper()
		got, err := Decide(p.r, th.ID, opt, p.next())
		if err != nil {
			t.Fatal(err)
		}
		if found := got.SummaryFindings(); len(found) != 0 {
			t.Errorf("flai's own words are found: %+v\n%s", found, got.Body)
		}
	}
	for _, permission := range []string{PermissionAllow, PermissionDeny} {
		p := newDecided(t)
		decided(t, p, p.prompt(".claude/settings.json", "{}"), aPermission(permission))
	}
	p, _, th := newWaiverAsk(t, 2)
	decided(t, p, th, aWaiver(2))
	p, th = newAcceptAsk(t)
	decided(t, p, th, anAgreement())
}

// Only an entry headed as a decision is judged, one with a field missing or no
// text included, and never the entry that leaves a thread to the operator.
func TestOnlyADecisionIsJudgedAsASummary(t *testing.T) {
	p := newDecided(t)
	left := p.ask()
	if _, err := LeaveToOperator(p.r, left.ID, LeaveOptions{Credential: "S-1136 " + words(130)}, p.next()); err != nil {
		t.Fatal(err)
	}
	if th, err := Get(p.r, left.ID); err != nil || len(th.SummaryFindings()) != 0 {
		t.Errorf("a leave is judged: %v %+v", err, th.SummaryFindings())
	}

	const at = "### 2027-01-01T10:00:00Z "
	for name, c := range map[string]struct {
		entry string
		want  []string
	}{
		"no mark":                {"delegate\nVerdict: S-1136\n", nil},
		"another's mark":         {"alex (decision)\nVerdict: S-1136\n", nil},
		"the operator":           {"alex\nS-1136\n", nil},
		"a recommendation":       {"delegate (recommendation)\nS-1136\n", nil},
		"no text":                {"delegate (decision)\n", []string{"it has no verdict"}},
		"prose":                  {"delegate (decision)\nS-1136\n", []string{"it has no verdict"}},
		"no class and no reason": {"delegate (decision)\nVerdict: Per S-1136.\n\nChoice: That.\n", []string{"the verdict names S-1136"}},
		"two verdicts":           {"delegate (decision)\nVerdict: This.\n\nVerdict: S-1136\n", nil},
		"all fields":             {"delegate (decision)\n" + Decision{Verdict: words(26) + "\nS-1136", Classes: []string{"scope"}, Choice: "S-1", Reason: words(121)}.text(), []string{"more than one line", "27 words, 2 over", "names S-1136", "121 words, 1 over", "the choice names S-1 "}},
	} {
		th := &Thread{Body: "\n## Entries\n\n" + at + "agent-S-0001\nWhich?\n\n" + at + c.entry}
		found := th.SummaryFindings()
		if len(c.want) == 0 {
			if len(found) != 0 {
				t.Errorf("%s: found %+v", name, found)
			}
			continue
		}
		if len(found) != 1 || found[0].Line != 7 || len(found[0].Breaks) != len(c.want) {
			t.Errorf("%s: found %+v, want one on line 7 with %q", name, found, c.want)
			continue
		}
		for i, b := range found[0].Breaks {
			if !strings.Contains(b.Says, c.want[i]) {
				t.Errorf("%s: %q, want %q", name, b.Says, c.want[i])
			}
		}
	}
}

// A confirmation is held to the rules as an answer is, and nothing is written.
func TestAConfirmationsSummaryIsHeldToTheRules(t *testing.T) {
	p := newDecided(t)
	th := p.ask()
	p.recommend(th.ID)
	was, _ := os.ReadFile(th.Path)
	opt := anAnswer()
	opt.Confirm, opt.Answer, opt.Verdict = true, "", "S-1136 as it is."
	p.refused("a confirmation", th.ID, opt, "the verdict names S-1136")
	if now, _ := os.ReadFile(th.Path); string(now) != string(was) {
		t.Error("the refused confirmation is written")
	}
}
