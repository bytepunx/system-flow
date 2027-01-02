package threads

import (
	"errors"
	"fmt"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/preferences"
	"github.com/bytepunx/system-flow/flai/internal/secretshape"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// A decision is an entry the delegate answers a thread with in the operator's
// place (ADR-0433 §5). Decide alone writes one, headed "delegate (decision)",
// with fixed paragraphs, each opening with its name, which decisionOf reads
// back. It ends a pending recommendation and answers the agent that asked, as
// the operator's answer does, unless it names an act that only the operator can
// carry out: then nobody is answered until they write on the thread
// (WaitingAct). An entry by an author named delegate that is no decision
// answers nothing.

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
	actName        = "Act:"
	noActName      = "No act:"
	overrulesName  = "Overrules:"
	passedOverName = "Passed over:"
	reasonName     = "Reason:"
	sourceName     = "Source:"
	noSourceName   = "No source:"
)

var decisionParagraphs = []string{verdictName, className, choiceName, permissionName, waivesName, leavesOpenName, acceptsCommitName, acceptsFilesName, actName, noActName, overrulesName, passedOverName, reasonName, sourceName, noSourceName}

const (
	// noOther is the Passed over paragraph of a decision with no other option.
	noOther = "there was no other option."
	// noSourceLine is the last paragraph of a decision that cites nothing. It
	// does not begin as a source line does, which sourceOf would read.
	noSourceLine = noSourceName + " this decision rests on none."
	// noActLine is the paragraph of a decision that says it leaves the
	// operator nothing to carry out.
	noActLine = noActName + " nothing is left for the operator to carry out."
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
	// Act is what only the operator can carry out, in words, empty when it
	// leaves them nothing (ADR-0433 § 7). Until they write on the thread, the
	// decision answers nobody.
	Act string `json:"act,omitempty"`
	// NoAct is whether it says that it leaves the operator nothing to carry
	// out, which a decision on a thread marked for them alone says when it
	// names no act.
	NoAct bool `json:"no_act,omitempty"`
	// Permission is PermissionAllow or PermissionDeny on a permission prompt,
	// empty on any other thread. Every reader of the answer takes it from
	// here, never from words.
	Permission string `json:"permission,omitempty"`
	// Waives are the numbers of the criteria it waives, in order, as the story
	// had them then.
	Waives []int `json:"waives,omitempty"`
	// LeavesOpen are those of the other criteria the thread asks about that
	// were neither ticked nor waived then.
	LeavesOpen []int `json:"leaves_open,omitempty"`
	// Accepts is the agreement to the acceptance the thread asks for, nil on a
	// decision that agrees to none.
	Accepts *Agreement `json:"accepts,omitempty"`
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
// and past a decision whose act is the operator's, so that the thread awaits
// whom it did before (ADR-0433 §§ 5, 7).
func (th *Thread) Newest() (Entry, bool) {
	es := th.Entries()
	for i := len(es) - 1; i >= 0; i-- {
		if d := es[i].Decision; es[i].answersNothing(es[0].Author) || d != nil && d.Act != "" {
			continue
		}
		return es[i], true
	}
	return Entry{}, false
}

// AwaitsAnswerTo reports whether the thread is open and awaits an answer to
// agent's question: its last entry, as Newest gives it, is agent's, agent
// opened it and a recommendation on it awaits confirmation, which is no answer
// yet (ADR-0090), or agent wrote on it and the act of a decision waits for the
// operator (WaitingAct).
func (th *Thread) AwaitsAnswerTo(r *workitem.Repo, agent string) bool {
	if !th.Open() {
		return false
	}
	if e, ok := th.Newest(); ok && e.Author == agent {
		return true
	}
	if th.PendingRecommendation() != nil && th.Opener() == agent {
		return true
	}
	return th.WaitingAct(r) != nil && slices.ContainsFunc(th.Entries(), func(e Entry) bool { return e.Author == agent })
}

// WaitingAct is the delegate's decision whose act waits for the operator, nil
// when none does: the newest decision, when it names an act only they can
// carry out, until they write on the thread or anybody resolves it. Until then
// nobody it answers is answered, whoever else writes (ADR-0433 § 7).
func (th *Thread) WaitingAct(r *workitem.Repo) *Entry {
	if !th.Open() {
		return nil
	}
	return th.actIn(r, th.Entries())
}

// ActResolved is the entry that resolved the thread while the act of a
// decision on it waited for the operator, nil for any other thread: with it
// the act is done or no longer wanted, and the decision answers the agent that
// asked, which nothing told of it before (ADR-0433 § 7). An overrule, which a
// finished item's resolved thread takes, is no such entry: it reverses the
// decision.
func (th *Thread) ActResolved(r *workitem.Repo) *Entry {
	if th.Status != "resolved" || !strings.Contains(th.Body, decisionMark) {
		return nil
	}
	es := th.Entries()
	if len(es) < 2 || es[len(es)-1].Overrule != nil || th.actIn(r, es[:len(es)-1]) == nil {
		return nil
	}
	return &es[len(es)-1]
}

// actIn is WaitingAct after the entries es of the thread, open then.
func (th *Thread) actIn(r *workitem.Repo, es []Entry) *Entry {
	if !slices.ContainsFunc(es, func(e Entry) bool { return e.Decision != nil && e.Decision.Act != "" }) {
		return nil
	}
	story := StoryOf(r, th)
	for i := len(es) - 1; i >= 0; i-- {
		switch e := es[i]; {
		case e.Decision != nil:
			if e.Decision.Act == "" {
				return nil
			}
			return &e
		case Resolves(e), OperatorName(r, story, e.Author):
			return nil
		}
	}
	return nil
}

// paragraphsOf reads text as the paragraphs flai writes, each opening with one
// of names, into what follows each name, or answers nil when it does not open
// with one or has one twice.
func paragraphsOf(text string, names []string) map[string]string {
	fields := map[string]string{}
	name := ""
	for _, line := range strings.Split(text, "\n") {
		if at := slices.IndexFunc(names, func(p string) bool { return strings.HasPrefix(line, p) }); at >= 0 {
			name = names[at]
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
	return fields
}

// paragraph is the one that opens with name and says v, below it when v has
// more than one line.
func paragraph(name, v string) string {
	if strings.Contains(v, "\n") {
		return name + "\n\n" + v
	}
	return name + " " + v
}

// decisionOf reads the paragraphs of a decision's text, with the source its
// last one cites, or answers nil when the text is not as Decide writes one.
func decisionOf(text string, source *Source) *Decision {
	fields := paragraphsOf(text, decisionParagraphs)
	for _, needed := range []string{verdictName, className, choiceName, passedOverName, reasonName} {
		if fields[needed] == "" {
			return nil
		}
	}
	if _, none := fields[noSourceName]; none == (source != nil) {
		return nil
	}
	act, named := fields[actName]
	_, noAct := fields[noActName]
	if named && (act == "" || noAct) {
		return nil
	}
	d := &Decision{Verdict: fields[verdictName], Classes: strings.Split(fields[className], ", "), Choice: fields[choiceName], Act: act, NoAct: noAct, PassedOver: []string{}, Reason: fields[reasonName], Source: source}
	if !d.readForm(fields) {
		return nil
	}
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
	out := []string{verdictName + " " + d.Verdict, className + " " + strings.Join(d.Classes, ", "), paragraph(choiceName, d.Choice)}
	out = append(out, d.formText()...)
	switch {
	case d.Act != "":
		out = append(out, paragraph(actName, d.Act))
	case d.NoAct:
		out = append(out, noActLine)
	}
	if d.Overrules != nil {
		out = append(out, overrulesName+" the recommendation of "+d.Overrules.At+" "+d.Overrules.Author+".")
	}
	if len(d.PassedOver) == 0 {
		out = append(out, passedOverName+" "+noOther)
	} else {
		out = append(out, passedOverName+"\n\n- "+strings.Join(d.PassedOver, "\n- "))
	}
	out = append(out, paragraph(reasonName, d.Reason))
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
	// Confirm and Answer is given, but for Permission, Waive, and Accept.
	Confirm bool
	// Answer is the delegate's own answer, in place of the pending
	// recommendation when there is one.
	Answer string
	// Act is what the decision leaves the operator to carry out, in words,
	// because only they can: a purchase, a login, a settings page, an install
	// on the host. The thread then stays open and awaits them.
	Act string
	// NoAct says that it leaves them nothing. One of the two is given on a
	// thread marked for the operator alone, and never both.
	NoAct bool
	// Permission is PermissionAllow or PermissionDeny, given alone on a
	// permission prompt and nowhere else.
	Permission string
	// Waive are the numbers of the criteria to waive, of those the thread asks
	// about. With it Answer is optional, and says what to do about the rest.
	Waive []int
	// Accept agrees to the acceptance the thread asks for, given alone, and
	// on such a thread only. The package agreement gives it, once it judged
	// what the story's branch changes; nothing here does.
	Accept *Agreement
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
	// empty Path cites nothing, which the entry says. Its Path may be the
	// number of one of the operator's standing preferences, such as P-03.
	Source Source
}

// decided is the thread with the decision on it, which Decide writes: it
// confirms the pending recommendation, or gives an answer, overruling the one
// pending if any, and sets the status to answered, or, when it names an act
// only the operator can carry out, to open. It refuses and says what to do
// instead on a thread that is not the delegate's to decide (decidable) or that
// it left to the operator (Left), for a form the thread does not take
// (formFits), for what it cannot record (clean), on a thread marked for the
// operator alone when it says nothing of an act (ADR-0433 § 7), for a class it
// may not decide (classesOf), for a criterion it cannot waive (takeForm), for a
// source that is not there, and for markdown the project's lint rejects.
func decided(r *workitem.Repo, id string, opt DecideOptions, now time.Time) (*Thread, error) {
	th, err := Get(r, id)
	if err != nil {
		return nil, err
	}
	if err := decidable(r, th); err != nil {
		return nil, err
	}
	if l := th.Left(r); l != nil {
		return nil, fmt.Errorf("the delegate left %s to the operator at %s, and that stands: decide nothing on it", th.ID, l.At)
	}
	if err := formFits(r, th, opt); err != nil {
		return nil, err
	}
	if opt, err = clean(opt); err != nil {
		return nil, fmt.Errorf("the decision on %s: %w", th.ID, err)
	}
	pending := th.PendingRecommendation()
	if marked := th.OpenedForOperatorAlone() || pending != nil && pending.OperatorOnly; marked && !opt.hasForm() && len(th.AsksWaiver) == 0 && opt.Act == "" && !opt.NoAct {
		return nil, fmt.Errorf("%s is marked for the operator alone, whose answer may be an act only they can carry out: name the act the decision leaves them, or say that it leaves none", th.ID)
	}
	if opt.Confirm && pending == nil {
		return nil, fmt.Errorf("%s has no recommendation to confirm: give an answer of your own", th.ID)
	}
	d := Decision{Verdict: opt.Verdict, Choice: opt.Answer, Act: opt.Act, NoAct: opt.NoAct, PassedOver: opt.PassedOver, Reason: opt.Reason}
	if d.Classes, err = classesOf(r, th, opt.Classes); err != nil {
		return nil, err
	}
	if err := d.takeForm(r, th, opt); err != nil {
		return nil, err
	}
	if opt.Source.Path != "" {
		source, err := preferenceSource(r, opt.Source)
		if err != nil {
			return nil, fmt.Errorf("the source of the decision on %s: %w; cite another source, or none, and the decision says that it rests on none", th.ID, err)
		}
		a, err := ResolveAnchor(r, source.Path, source.Heading)
		if err != nil {
			return nil, fmt.Errorf("the source of the decision on %s: %w; name one that exists, or none, and the decision says that it rests on none", th.ID, err)
		}
		d.Source = &Source{Path: a.Path, Heading: a.Heading}
	}
	if pending != nil {
		ref := &EntryRef{At: pending.At, Author: pending.Author}
		if opt.Confirm || follows(pending, opt.Permission) {
			d.Confirms, d.Choice = ref, "the recommendation of "+ref.At+" "+ref.Author+", confirmed."
		} else {
			d.Overrules = ref
		}
	}
	status := "answered"
	if d.Act != "" {
		status = "open"
	}
	return th, enterDelegates(r, th, decisionMark, d.text(), status, now)
}

// writeDelegates writes an entry of the delegate's with mark and text, and
// sets the thread's status.
func writeDelegates(r *workitem.Repo, th *Thread, mark, text, status string, now time.Time) error {
	if err := enterDelegates(r, th, mark, text, status, now); err != nil {
		return err
	}
	return th.Save()
}

// enterDelegates is writeDelegates but for the write: the entry is on th alone,
// and markdown the project's lint rejects is refused.
func enterDelegates(r *workitem.Repo, th *Thread, mark, text, status string, now time.Time) error {
	was := th.Marshal()
	stamp := now.UTC().Format(workitem.TimeFormat)
	th.Body = appendEntry(th.Body, stamp, Delegate+mark, text)
	th.Status = status
	if !contains(th.Participants, Delegate) {
		th.Participants = append(th.Participants, Delegate)
	}
	th.Updated = stamp
	return r.LintGuard(th.Path, was, th.Marshal())
}

// preferenceSource is the source that cites an entry of the operator's
// standing preferences (ADR-0433 §9), by its number or by the record's path
// with the entry's number as the heading: the record's path and that heading.
// Any other source is answered as it is. It refuses a number the record, as
// it stands in the main checkout, does not have or has struck, and an entry a
// problem is on; a problem elsewhere in the record refuses nothing.
func preferenceSource(r *workitem.Repo, s Source) (Source, error) {
	record := preferences.Path(r.Manifest)
	id, byNumber := preferences.ParseID(s.Path)
	switch {
	case byNumber && s.Heading != "":
		return s, fmt.Errorf("%s is a preference's number, which takes no heading after it", id)
	case !byNumber:
		var entry bool
		if id, entry = preferences.ParseID(s.Heading); !entry || path.Clean(filepath.ToSlash(s.Path)) != record {
			return s, nil
		}
	}
	rec, err := preferences.ReadAt(r.MainRoot, r.Manifest)
	if err != nil {
		return s, err
	}
	if !rec.Exists {
		return s, fmt.Errorf("this project has no preferences, so there is no %s", id)
	}
	e, ok := rec.Find(id)
	switch problems := rec.ProblemsOf(id); {
	case !ok:
		return s, fmt.Errorf("the operator's preferences have no %s", id)
	case e.Struck:
		return s, fmt.Errorf("%s was struck on %s and no longer applies", id, e.On)
	case len(problems) > 0:
		return s, fmt.Errorf("%s cannot be cited while it has a problem in %s, %s", id, record, problems[0])
	}
	return Source{Path: record, Heading: id}, nil
}

// OperatorAnsweredDecision reports whether the operator wrote an answer on
// the thread after a decision of the delegate's, which is how they reverse
// one: an overrule, a reply, or a confirmation of a recommendation, by a name
// that is the operator's. flai serve's confirmation in their absence is none,
// and neither is a recommendation.
func (th *Thread) OperatorAnsweredDecision(r *workitem.Repo) bool {
	story, decided := StoryOf(r, th), false
	for _, e := range th.Entries() {
		switch {
		case e.Decision != nil:
			decided = true
		case decided && !e.Recommendation && !FlaiAuthor(e.Author) && OperatorName(r, story, e.Author):
			return true
		}
	}
	return false
}

// leaveIt ends a refusal of a thread the delegate has no part in.
const leaveIt = "leave it to the operator"

// decidable refuses a thread that is not the delegate's to decide as it
// stands: a resolved one, its own, one marked as needing a credential, one it
// decided whose act waits for the operator, one where a recommendation of its
// own is pending, one it decided with nothing written since, and one answered since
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
	if l := th.leftFor(r, LeftForCredential); l != nil {
		return fmt.Errorf("the delegate marked %s as needing a credential at %s, and neither gives one nor decides on it: %s", th.ID, l.At, leaveIt)
	}
	if d := th.WaitingAct(r); d != nil {
		return fmt.Errorf("the delegate decided %s at %s, and the act it named waits for the operator: that decision stands until they write on the thread or resolve it", th.ID, d.At)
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
// line, or why the entry cannot record it, a summary rule it breaks included
// (ADR-0433 § 11). The shape of a secret is looked for first, since any later
// refusal may quote what it refuses.
func clean(opt DecideOptions) (DecideOptions, error) {
	opt.Answer, opt.Act, opt.Verdict, opt.Reason = strings.TrimSpace(opt.Answer), strings.TrimSpace(opt.Act), strings.TrimSpace(opt.Verdict), strings.TrimSpace(opt.Reason)
	fields := []field{{"verdict", opt.Verdict}, {"answer", opt.Answer}, {"act", opt.Act}, {"reason", opt.Reason}, {"class", strings.Join(opt.Classes, "\n")}, {"source", opt.Source.Path + "\n" + opt.Source.Heading}}
	var passed []string
	for _, o := range opt.PassedOver {
		if o = strings.Join(strings.Fields(o), " "); o != "" {
			passed = append(passed, o)
			fields = append(fields, field{"passed-over option", o})
		}
	}
	opt.PassedOver = passed
	if err := noSecret(fields); err != nil {
		return opt, err
	}
	switch {
	case opt.Act != "" && opt.NoAct:
		return opt, errors.New("it both names an act and says that there is none: do one of the two")
	case opt.Confirm && opt.Answer != "":
		return opt, errors.New("it both confirms the recommendation and gives an answer: do one of the two")
	case !opt.Confirm && opt.Answer == "" && opt.Permission == "" && len(opt.Waive) == 0 && opt.Accept == nil:
		return opt, errors.New("it has no choice: confirm the recommendation, or give an answer")
	}
	if err := refuseSummary(summary{verdict: opt.Verdict, choice: opt.Answer, act: opt.Act, reason: opt.Reason, passedOver: opt.PassedOver}); err != nil {
		return opt, err
	}
	switch {
	case opt.Reason == "":
		return opt, errors.New("it has no reason: say why this and not another option")
	case namedRecommendation.MatchString(opt.Answer):
		return opt, errors.New("its answer reads as a recommendation named, not as an answer: confirm the recommendation, or say what is to be done")
	}
	return opt, noParagraph(fields, decisionParagraphs)
}

// field is one of the texts the delegate gives for an entry, by its name.
type field struct{ name, text string }

// noSecret refuses a field that holds what has a secret's shape, without
// quoting it.
func noSecret(fields []field) error {
	for _, f := range fields {
		if found := secretshape.Find(f.text); len(found) > 0 {
			return fmt.Errorf("its %s has a secret's shape, of the kind %s (rule %s): a thread never holds a secret's value, so say where it is kept instead", f.name, found[0].Kind, RuleSecret)
		}
	}
	return nil
}

// noParagraph refuses a field with a line that begins as one of names, the
// paragraphs of the entry, does.
func noParagraph(fields []field, names []string) error {
	for _, f := range fields {
		for _, line := range strings.Split(f.text, "\n") {
			if at := slices.IndexFunc(names, func(p string) bool { return strings.HasPrefix(line, p) }); at >= 0 {
				return fmt.Errorf("a line of its %s begins with %q, which is how flai begins a paragraph of the entry: begin it with another word", f.name, names[at])
			}
		}
	}
	return nil
}

// classesOf are the classes a decision on the thread is of (fits). It refuses
// none, and a class that the manifest, as the project's checkout has it now,
// turns off.
func classesOf(r *workitem.Repo, th *Thread, named []string) ([]string, error) {
	classes, _, err := fits(th, named)
	if err != nil {
		return nil, err
	}
	if len(classes) == 0 {
		return nil, fmt.Errorf("the decision on %s names no class: name every one that fits of %s", th.ID, strings.Join(manifest.DelegateClassNames(), ", "))
	}
	off, err := classesOff(r, classes)
	if err != nil {
		return nil, fmt.Errorf("which classes the delegate decides cannot be read, so %s is not decided: %w", th.ID, err)
	}
	if len(off) > 0 {
		return nil, fmt.Errorf("the delegate does not decide %s, since %s is not on in %s: %s, and do not name another class in its place", th.ID, strings.Join(off, " and "), manifest.File, leaveIt)
	}
	return classes, nil
}

// classesOff are the manifest's keys of those of classes that the manifest, as
// the project's checkout has it now, turns off.
func classesOff(r *workitem.Repo, classes []string) ([]string, error) {
	m, err := manifest.Load(filepath.Join(r.MainRoot, manifest.File))
	if err != nil {
		return nil, err
	}
	var off []string
	for _, c := range classes {
		if !m.DelegateDecides(c) {
			off = append(off, manifest.DelegateClassKey(c))
		}
	}
	return off, nil
}

// fits are the classes the thread is of, in the order of
// manifest.DelegateClasses: the one flai sets itself on a permission prompt, a
// waiver ask, or a request for an acceptance, and then set is true, else those
// named, none when none is. It refuses another class on the first three, and a
// class that is unknown.
func fits(th *Thread, named []string) (classes []string, set bool, err error) {
	known := manifest.DelegateClassNames()
	given := map[string]bool{}
	for _, c := range named {
		if c = strings.TrimSpace(c); !slices.Contains(known, c) {
			return nil, false, fmt.Errorf("%q is no class of decision: name every one that fits of %s", c, strings.Join(known, ", "))
		}
		given[c] = true
	}
	own, what := "", ""
	switch {
	case th.AsksAcceptance:
		own, what = AcceptanceClass, "a request for an acceptance"
	case th.AsksPermission():
		own, what = "protected_paths", "a permission prompt"
	case len(th.AsksWaiver) > 0:
		own, what = "waivers", "a waiver ask"
	}
	for _, c := range known {
		if own != "" && given[c] && c != own {
			return nil, false, fmt.Errorf("%s is %s, whose class is %s, which flai sets itself, and not %s: name no class", th.ID, what, own, c)
		}
		if given[c] || c == own {
			classes = append(classes, c)
		}
	}
	return classes, own != "", nil
}
