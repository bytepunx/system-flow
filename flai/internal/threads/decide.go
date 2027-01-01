package threads

import (
	"errors"
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/secretshape"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// A decision is an entry the delegate answers a thread with in the operator's
// place (ADR-0433 §5). Decide alone writes one, headed "delegate (decision)",
// with fixed paragraphs, each opening with its name, which decisionOf reads
// back. It ends a pending recommendation and answers the agent that asked, as
// the operator's answer does; an entry by an author named delegate that is no
// decision answers nothing.

// Delegate is the author name of the delegate's entries.
const Delegate = manifest.DelegateRole

// RuleSecret is the rule Decide refuses a text with a secret's shape under.
const RuleSecret = "threads.secret"

// The names of a decision's paragraphs, in the order they are written in. A
// line of what the delegate gives may begin with none, so that each paragraph
// reads back as it was written.
const (
	verdictName    = "Verdict:"
	className      = "Class:"
	choiceName     = "Choice:"
	overrulesName  = "Overrules:"
	passedOverName = "Passed over:"
	reasonName     = "Reason:"
	sourceName     = "Source:"
	noSourceName   = "No source:"
)

var decisionParagraphs = []string{verdictName, className, choiceName, overrulesName, passedOverName, reasonName, sourceName, noSourceName}

const (
	// noOther is the Passed over paragraph of a decision with no other option.
	noOther = "there was no other option."
	// noSourceLine is the last paragraph of a decision that cites nothing. It
	// does not begin as a source line does, which sourceOf would read.
	noSourceLine = noSourceName + " this decision rests on none."
)

// namedRecommendation is how a decision names a recommendation: the one it
// overrules, or, with ", confirmed", the one it confirms.
var namedRecommendation = regexp.MustCompile(`^the recommendation of (\S+) (.+?)(, confirmed)?\.$`)

// EntryRef names an entry by its time and author.
type EntryRef struct {
	At     string `json:"at"`
	Author string `json:"author"`
}

// Decision is what an entry of the delegate's decides, a field for each of
// its paragraphs.
type Decision struct {
	// Verdict is the decision in one line.
	Verdict string `json:"verdict"`
	// Classes are the classes of decision it is of, in the order of
	// manifest.DelegateClasses.
	Classes []string `json:"classes"`
	// Choice is the answer given, or the recommendation confirmed in words.
	Choice string `json:"choice"`
	// Confirms is the recommendation it makes the answer, nil for an answer of
	// the delegate's own.
	Confirms *EntryRef `json:"confirms,omitempty"`
	// Overrules is the recommendation its answer was given in place of, nil
	// when none was pending.
	Overrules *EntryRef `json:"overrules,omitempty"`
	// PassedOver are the options not taken, empty when there was no other.
	PassedOver []string `json:"passed_over"`
	// Reason is why.
	Reason string `json:"reason"`
	// Source is what it rests on, nil when it says that it rests on none.
	Source *Source `json:"source,omitempty"`
}

// answersNothing reports whether the entry, on a thread opener opened, is by
// an author named delegate and is neither a decision nor a recommendation:
// whoever wrote it, the thread is as it was without it (ADR-0433 §5). On a
// thread the delegate opened such an entry is the opener asking, and counts.
func (e Entry) answersNothing(opener string) bool {
	return e.Author == Delegate && opener != Delegate && e.Decision == nil && !e.Recommendation
}

// Newest is the entry that says whom the thread awaits, false when it has
// none: its newest, past any by an author named delegate that answers nothing,
// so that the thread awaits whom it did before (ADR-0433 §5).
func (th *Thread) Newest() (Entry, bool) {
	es := th.Entries()
	for i := len(es) - 1; i >= 0; i-- {
		if !es[i].answersNothing(es[0].Author) {
			return es[i], true
		}
	}
	return Entry{}, false
}

// AwaitsAnswerTo reports whether the thread is open and awaits an answer to
// agent's question: its last entry, as Newest gives it, is agent's, or agent
// opened it and a recommendation on it awaits confirmation, which is no answer
// yet (ADR-0090).
func (th *Thread) AwaitsAnswerTo(agent string) bool {
	if !th.Open() {
		return false
	}
	if e, ok := th.Newest(); ok && e.Author == agent {
		return true
	}
	return th.PendingRecommendation() != nil && th.Opener() == agent
}

// decisionOf reads the paragraphs of a decision's text, with the source its
// last one cites, or answers nil when the text is not as Decide writes one.
func decisionOf(text string, source *Source) *Decision {
	fields := map[string]string{}
	name := ""
	for _, line := range strings.Split(text, "\n") {
		if at := slices.IndexFunc(decisionParagraphs, func(p string) bool { return strings.HasPrefix(line, p) }); at >= 0 {
			name = decisionParagraphs[at]
			if _, twice := fields[name]; twice {
				return nil
			}
			fields[name] = strings.TrimPrefix(line, name)
			continue
		}
		if name == "" {
			return nil
		}
		fields[name] += "\n" + line
	}
	for name, v := range fields {
		fields[name] = strings.TrimSpace(v)
	}
	for _, needed := range []string{verdictName, className, choiceName, passedOverName, reasonName} {
		if fields[needed] == "" {
			return nil
		}
	}
	if _, none := fields[noSourceName]; none == (source != nil) {
		return nil
	}
	d := &Decision{Verdict: fields[verdictName], Classes: strings.Split(fields[className], ", "), Choice: fields[choiceName], PassedOver: []string{}, Reason: fields[reasonName], Source: source}
	if m := namedRecommendation.FindStringSubmatch(d.Choice); m != nil && m[3] != "" {
		d.Confirms = &EntryRef{At: m[1], Author: m[2]}
	}
	if m := namedRecommendation.FindStringSubmatch(fields[overrulesName]); m != nil {
		d.Overrules = &EntryRef{At: m[1], Author: m[2]}
	}
	if fields[passedOverName] != noOther {
		for _, line := range strings.Split(fields[passedOverName], "\n") {
			d.PassedOver = append(d.PassedOver, strings.TrimPrefix(line, "- "))
		}
	}
	return d
}

// text renders the decision's paragraphs, which decisionOf reads back.
func (d Decision) text() string {
	block := func(name, v string) string {
		if strings.Contains(v, "\n") {
			return name + "\n\n" + v
		}
		return name + " " + v
	}
	out := []string{verdictName + " " + d.Verdict, className + " " + strings.Join(d.Classes, ", "), block(choiceName, d.Choice)}
	if d.Overrules != nil {
		out = append(out, overrulesName+" the recommendation of "+d.Overrules.At+" "+d.Overrules.Author+".")
	}
	if len(d.PassedOver) == 0 {
		out = append(out, passedOverName+" "+noOther)
	} else {
		out = append(out, passedOverName+"\n\n- "+strings.Join(d.PassedOver, "\n- "))
	}
	out = append(out, block(reasonName, d.Reason))
	if d.Source != nil {
		out = append(out, sourceLine(*d.Source))
	} else {
		out = append(out, noSourceLine)
	}
	return strings.Join(out, "\n\n")
}

// DecideOptions is what the delegate decides and why.
type DecideOptions struct {
	// Confirm makes the pending recommendation the answer. Exactly one of
	// Confirm and Answer is given.
	Confirm bool
	// Answer is the delegate's own answer, in place of the pending
	// recommendation when there is one.
	Answer string
	// Verdict is the decision in one line.
	Verdict string
	// Classes are the classes of decision it is of, every one that fits; none
	// is needed where flai sets the class itself.
	Classes []string
	// PassedOver are the options not taken, each on one line.
	PassedOver []string
	// Reason is why.
	Reason string
	// Source is what the decision rests on, validated as an anchor is; an
	// empty Path cites nothing, which the entry says.
	Source Source
}

// Decide answers a thread for the operator as the delegate (ADR-0433 §5): it
// confirms the pending recommendation, or gives an answer, overruling the one
// pending if any, and sets the status to answered. It writes nothing and says
// what to do instead on a thread that is not the delegate's to decide
// (decidable), for what it cannot record (clean), for a class it may not
// decide (classesOf), for a source that is not there, and on the two kinds of
// thread whose answer takes more than words: a permission prompt, and a
// confirmation of a waiver that nobody has written. Who may call it is the
// caller's to judge.
func Decide(r *workitem.Repo, id string, opt DecideOptions, now time.Time) (*Thread, error) {
	th, err := Get(r, id)
	if err != nil {
		return nil, err
	}
	if err := decidable(r, th); err != nil {
		return nil, err
	}
	if opt, err = clean(opt); err != nil {
		return nil, fmt.Errorf("the decision on %s: %w", th.ID, err)
	}
	pending := th.PendingRecommendation()
	if opt.Confirm && pending == nil {
		return nil, fmt.Errorf("%s has no recommendation to confirm: give an answer of your own", th.ID)
	}
	d := Decision{Verdict: opt.Verdict, Choice: opt.Answer, PassedOver: opt.PassedOver, Reason: opt.Reason}
	if d.Classes, err = classesOf(r, th, opt.Classes); err != nil {
		return nil, err
	}
	if err := needsMoreThanWords(r, th, opt.Confirm); err != nil {
		return nil, err
	}
	if opt.Source.Path != "" {
		a, err := ResolveAnchor(r, opt.Source.Path, opt.Source.Heading)
		if err != nil {
			return nil, fmt.Errorf("the source of the decision on %s: %w; name one that exists, or none, and the decision says that it rests on none", th.ID, err)
		}
		d.Source = &Source{Path: a.Path, Heading: a.Heading}
	}
	if pending != nil {
		ref := &EntryRef{At: pending.At, Author: pending.Author}
		if opt.Confirm {
			d.Confirms, d.Choice = ref, "the recommendation of "+ref.At+" "+ref.Author+", confirmed."
		} else {
			d.Overrules = ref
		}
	}
	was := th.Marshal()
	stamp := now.UTC().Format(workitem.TimeFormat)
	th.Body = appendEntry(th.Body, stamp, Delegate+decisionMark, d.text())
	th.Status = "answered"
	if !contains(th.Participants, Delegate) {
		th.Participants = append(th.Participants, Delegate)
	}
	th.Updated = stamp
	return th, save(r, th, was)
}

// leaveIt ends a refusal of a thread the delegate has no part in.
const leaveIt = "leave it to the operator"

// decidable refuses a thread that is not the delegate's to decide as it
// stands: a resolved one, its own, one its opener marked as needing a
// credential, one where a recommendation of its own is pending, one it decided with nothing written since, and one answered since
// an agent whose question it is (asker) last wrote on it, by the operator or
// by flai serve's confirmation in their absence. What another agent adds after
// the answer asks nothing again.
func decidable(r *workitem.Repo, th *Thread) error {
	if !th.Open() {
		return fmt.Errorf("%s is resolved: there is nothing on it to decide", th.ID)
	}
	if th.Opener() == Delegate {
		return fmt.Errorf("the delegate opened %s and does not answer itself: %s", th.ID, leaveIt)
	}
	if th.OpenedNeedingCredential() {
		return fmt.Errorf("%s's opener %s marked it as needing a credential, which the delegate neither gives nor decides on: %s", th.ID, th.Opener(), leaveIt)
	}
	if p := th.PendingRecommendation(); p != nil && p.Author == Delegate {
		return fmt.Errorf("the recommendation of %s on %s is the delegate's own, which it does not decide on: %s", p.At, th.ID, leaveIt)
	}
	story, asks := StoryOf(r, th), asker(r, th)
	es := th.Entries()
	newest := true
	for i := len(es) - 1; i >= 0; i-- {
		e := es[i]
		switch {
		case e.ConfirmsByTimeout():
			return fmt.Errorf("flai serve confirmed a recommendation on %s at %s in the operator's absence, and the agent that asked has not written on it since: that answer stands, so decide nothing on it", th.ID, e.At)
		case FlaiAuthor(e.Author) || e.answersNothing(th.Opener()):
			continue
		case e.Decision != nil:
			if newest {
				return fmt.Errorf("the delegate decided %s at %s, and nobody has written on it since: that decision stands until the operator overrules it", th.ID, e.At)
			}
		case e.Recommendation:
			// no question and no answer
		case OperatorName(r, story, e.Author):
			return fmt.Errorf("the operator wrote on %s at %s, and the agent that asked has not written on it since: their word stands, so decide nothing on it", th.ID, e.At)
		case asks(e.Author):
			return nil
		}
		newest = false
	}
	return nil
}

// asker reports whether an author's entry on th asks its question, again when
// it was answered: its opener's, its owner's (OwnerOf), and on a thread of a
// story's that story's agent's and its sub-agents'. A thread the operator
// opened that none of these owns has no one agent asking, so any may.
func asker(r *workitem.Repo, th *Thread) func(author string) bool {
	story, opener, o := StoryOf(r, th), th.Opener(), OwnerOf(r, th)
	if o.Kind == OwnerNone {
		switch {
		case OperatorName(r, story, opener):
			return func(string) bool { return true }
		case story == "":
			return func(author string) bool { return author == opener }
		}
		o = Owner{Kind: OwnerStory, Name: "agent-" + story, Story: story}
	}
	own := ownerNames(r, o)
	return func(author string) bool { return author == opener || own(author) }
}

// clean is opt with each field trimmed, and each option passed over on one
// line, or why the entry cannot record it. The shape of a secret is looked
// for first, since any later refusal may quote what it refuses.
func clean(opt DecideOptions) (DecideOptions, error) {
	opt.Answer, opt.Verdict, opt.Reason = strings.TrimSpace(opt.Answer), strings.TrimSpace(opt.Verdict), strings.TrimSpace(opt.Reason)
	type field struct{ name, text string }
	fields := []field{{"verdict", opt.Verdict}, {"answer", opt.Answer}, {"reason", opt.Reason}, {"class", strings.Join(opt.Classes, "\n")}, {"source", opt.Source.Path + "\n" + opt.Source.Heading}}
	var passed []string
	for _, o := range opt.PassedOver {
		if o = strings.Join(strings.Fields(o), " "); o != "" {
			passed = append(passed, o)
			fields = append(fields, field{"passed-over option", o})
		}
	}
	opt.PassedOver = passed
	for _, f := range fields {
		if found := secretshape.Find(f.text); len(found) > 0 {
			return opt, fmt.Errorf("its %s has a secret's shape, of the kind %s (rule %s): a thread never holds a secret's value, so say where it is kept instead", f.name, found[0].Kind, RuleSecret)
		}
	}
	switch {
	case opt.Confirm && opt.Answer != "":
		return opt, errors.New("it both confirms the recommendation and gives an answer: do one of the two")
	case !opt.Confirm && opt.Answer == "":
		return opt, errors.New("it has no choice: confirm the recommendation, or give an answer")
	case opt.Verdict == "":
		return opt, errors.New("it has no verdict: say in one line what was decided")
	case strings.ContainsAny(opt.Verdict, "\r\n"):
		return opt, errors.New("its verdict has more than one line: say in one line what was decided, and the rest in the reason")
	case opt.Reason == "":
		return opt, errors.New("it has no reason: say why this and not another option")
	case namedRecommendation.MatchString(opt.Answer):
		return opt, errors.New("its answer reads as a recommendation named, not as an answer: confirm the recommendation, or say what is to be done")
	}
	for _, f := range fields {
		for _, line := range strings.Split(f.text, "\n") {
			if at := slices.IndexFunc(decisionParagraphs, func(p string) bool { return strings.HasPrefix(line, p) }); at >= 0 {
				return opt, fmt.Errorf("a line of its %s begins with %q, which is how flai begins a paragraph of the entry: begin it with another word", f.name, decisionParagraphs[at])
			}
		}
	}
	return opt, nil
}

// classesOf are the classes a decision on the thread is of, in the order of
// manifest.DelegateClasses: the one flai sets itself on a permission prompt or
// a waiver ask, else those named. It refuses another class on the first two,
// none on any other thread, and a class that is unknown or that the manifest,
// as the project's checkout has it now, turns off.
func classesOf(r *workitem.Repo, th *Thread, named []string) ([]string, error) {
	known := manifest.DelegateClassNames()
	given := map[string]bool{}
	for _, c := range named {
		if c = strings.TrimSpace(c); !slices.Contains(known, c) {
			return nil, fmt.Errorf("%q is no class of decision: name every one that fits of %s", c, strings.Join(known, ", "))
		}
		given[c] = true
	}
	set, what := "", ""
	switch {
	case th.AsksPermission():
		set, what = "protected_paths", "a permission prompt"
	case len(th.AsksWaiver) > 0:
		set, what = "waivers", "a waiver ask"
	}
	var classes []string
	for _, c := range known {
		if set != "" && given[c] && c != set {
			return nil, fmt.Errorf("%s is %s, whose class is %s, which flai sets itself, and not %s: name no class", th.ID, what, set, c)
		}
		if given[c] || c == set {
			classes = append(classes, c)
		}
	}
	if len(classes) == 0 {
		return nil, fmt.Errorf("the decision on %s names no class: name every one that fits of %s", th.ID, strings.Join(known, ", "))
	}
	m, err := manifest.Load(filepath.Join(r.MainRoot, manifest.File))
	if err != nil {
		return nil, fmt.Errorf("which classes the delegate decides cannot be read, so %s is not decided: %w", th.ID, err)
	}
	var off []string
	for _, c := range classes {
		if !m.DelegateDecides(c) {
			off = append(off, manifest.DelegateClassKey(c))
		}
	}
	if len(off) > 0 {
		return nil, fmt.Errorf("the delegate does not decide %s, since %s is not on in %s: %s, and do not name another class in its place", th.ID, strings.Join(off, " and "), manifest.File, leaveIt)
	}
	return classes, nil
}

// needsMoreThanWords refuses the decisions that an entry alone does not carry
// out. An answer on a permission prompt neither allows nor refuses the write
// its agent is held on, and a confirmation on a waiver ask reads as a waiver
// while it waives nothing. An answer on a waiver ask passes: it says what the
// agent is to do instead.
func needsMoreThanWords(r *workitem.Repo, th *Thread, confirm bool) error {
	if th.AsksPermission() {
		return fmt.Errorf("%s is a permission prompt, whose agent is held until the write is allowed or refused, and a decision does neither: %s", th.ID, leaveIt)
	}
	ask := th.WaiverAsk(r)
	if !confirm || ask == nil {
		return nil
	}
	if ask.Error != "" {
		return fmt.Errorf("%s asks for a waiver, and whether its criteria still need one could not be read (%s): %s", th.ID, ask.Error, leaveIt)
	}
	if len(ask.Unsettled) > 0 {
		return fmt.Errorf("%s asks for a waiver, and %s neither ticked nor waived, so a confirmation would read as a waiver and waive nothing: give an answer that says what the agent is to do instead, or %s", th.ID, criteriaAre(ask.Unsettled), leaveIt)
	}
	return nil
}
