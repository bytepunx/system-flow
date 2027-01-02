package threads

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/preferences"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// An overrule is an entry by which the operator reverses a decision of the
// delegate's (ADR-0433 § 10). OverruleDecision alone writes one, headed
// "<operator> (overrule)", with fixed paragraphs, each opening with its name,
// which overruleOf reads back. It is the operator's answer to every reader of
// the thread, and the one entry that the thread of a finished item takes.

// Overrule is what an entry of the operator's that reverses a decision says.
type Overrule struct {
	// Of is the decision it reverses.
	Of EntryRef `json:"of"`
	// Verdict is that decision's, on one line.
	Verdict string `json:"verdict"`
	// Answer is the operator's answer, in their words alone.
	Answer string `json:"answer"`
	// Preference is the number of the standing preference they gave with it,
	// such as P-07, empty when they gave none.
	Preference string `json:"preference,omitempty"`
}

// The paragraphs of an overrule beside overrulesName, in the order they are
// written in. A line of the answer may begin with none.
const (
	answerName     = "Answer:"
	preferenceName = "Preference:"
	forAgentName   = "For the agent:"
	fromFlaiName   = "From flai:"
)

var overruleParagraphs = []string{overrulesName, answerName, preferenceName, forAgentName, fromFlaiName}

// forAgentLine is the paragraph that tells the item's agent what to do.
const forAgentLine = forAgentName + " undo what was built on that decision, and go by the answer above."

// namedDecision is how an overrule names the decision it reverses.
var namedDecision = regexp.MustCompile(`^the decision of (\S+) (\S+): (.+)$`)

// overruleOf reads the paragraphs of an overrule's text, or answers nil when
// the text is not as OverruleDecision writes one.
func overruleOf(text string) *Overrule {
	fields := paragraphsOf(text, overruleParagraphs)
	m := namedDecision.FindStringSubmatch(fields[overrulesName])
	if m == nil || fields[answerName] == "" {
		return nil
	}
	preference, given := fields[preferenceName]
	if id, ok := preferences.ParseID(preference); given && (!ok || id != preference) {
		return nil
	}
	return &Overrule{Of: EntryRef{At: m[1], Author: m[2]}, Verdict: m[3], Answer: fields[answerName], Preference: preference}
}

// text renders the overrule's paragraphs, which overruleOf reads back, with
// forAgent the one for the agent, and with notes, flai's own, in the last.
func (o Overrule) text(forAgent bool, notes []string) string {
	out := []string{overrulesName + " the decision of " + o.Of.At + " " + o.Of.Author + ": " + o.Verdict, paragraph(answerName, o.Answer)}
	if o.Preference != "" {
		out = append(out, preferenceName+" "+o.Preference)
	}
	if forAgent {
		out = append(out, forAgentLine)
	}
	if len(notes) > 0 {
		out = append(out, paragraph(fromFlaiName, strings.Join(notes, "\n\n")))
	}
	return strings.Join(out, "\n\n")
}

// Decided is a decision of the delegate's on a thread.
type Decided struct {
	Entry Entry `json:"entry"`
	// OverruledBy is the entry that reversed it, nil while it stands.
	OverruledBy *Entry `json:"overruled_by,omitempty"`
}

// Decisions are the delegate's decisions on the thread, oldest first, each with
// the overrule that reversed it. An answer of the operator's without the mark
// reverses none here (OperatorAnsweredDecision).
func (th *Thread) Decisions() []Decided {
	var out []Decided
	for _, e := range th.Entries() {
		if e.Decision != nil {
			out = append(out, Decided{Entry: e})
			continue
		}
		if e.Overrule == nil {
			continue
		}
		for i := len(out) - 1; i >= 0; i-- {
			if d := &out[i]; d.OverruledBy == nil && e.Overrule.Of == (EntryRef{At: d.Entry.At, Author: d.Entry.Author}) {
				d.OverruledBy = &e
				break
			}
		}
	}
	return out
}

// Standing is how the item a thread is on stands, which says what an overrule
// does to the thread.
type Standing string

const (
	// OnNoItem is a thread on a document, or on an item that is no longer
	// there.
	OnNoItem Standing = "none"
	// OnOpenItem is a thread on an item still worked. A task that is done
	// while its story is open is one.
	OnOpenItem Standing = "open"
	// OnDoneItem is a thread on an item that is done, archived or not.
	OnDoneItem Standing = "done"
	// OnCancelledItem is a thread on an item that is cancelled, archived or
	// not.
	OnCancelledItem Standing = "cancelled"
)

// Finished reports whether nobody works the item any more.
func (s Standing) Finished() bool { return s == OnDoneItem || s == OnCancelledItem }

// StandingOf is how the item th is on stands, and the item, nil for none. byID
// is ByID of every item, archived ones included. Which item it is and when it
// is finished are as LeftOn has them, whatever the thread's status.
func StandingOf(r *workitem.Repo, byID map[string]*workitem.Item, th *Thread) (Standing, *workitem.Item) {
	it := byID[onItem(r, th)]
	if it == nil {
		return OnNoItem, nil
	}
	open := th.clone()
	open.Status = "open"
	l := LeftOn(r, byID, open)
	switch {
	case l == nil:
		return OnOpenItem, it
	case isCancelled(r, byID[workitem.CanonicalID(l.Finished)]):
		return OnCancelledItem, it
	}
	return OnDoneItem, it
}

// Standing is StandingOf for one thread, reading its item and a task's story
// alone. An item that is there and cannot be read is an error.
func (th *Thread) Standing(r *workitem.Repo) (Standing, *workitem.Item, error) {
	var items []*workitem.Item
	for id := onItem(r, th); id != ""; {
		it, err := r.Get(id)
		if errors.Is(err, workitem.ErrNotFound) {
			break
		}
		if err != nil {
			return "", nil, fmt.Errorf("how the item %s is on stands cannot be told: %w", th.ID, err)
		}
		items = append(items, it)
		if id = ""; it.Type == workitem.Task {
			id = it.Parent
		}
	}
	s, it := StandingOf(r, ByID(items), th)
	return s, it, nil
}

// onItem is the canonical ID of the item the thread is on, by its anchor, else
// by its story field, empty for none.
func onItem(r *workitem.Repo, th *Thread) string {
	if id := itemOf(r, th.Anchor); id != "" || th.Story == "" {
		return id
	}
	return workitem.CanonicalID(th.Story)
}

// OverruleOptions is how the operator reverses a decision.
type OverruleOptions struct {
	// By is the operator, by one of their names for the thread (OperatorName).
	By string
	// Decision is the time of the decision the caller read, which must be the
	// thread's newest still; empty for the newest, whichever it is.
	Decision string
	// Answer is what holds in the decision's place.
	Answer string
	// Preference is the number of the standing preference given with it, empty
	// for none. Whether the record has it is the caller's to see to.
	Preference string
	// Notes are paragraphs of flai's own to add, such as the files an allow let
	// through or the draft story that follows.
	Notes []string
}

// OverruleDecision reverses the thread's newest decision with the operator's
// answer (ADR-0433 § 10). On an item still worked, and on a document, the
// thread is answered then, opened again when it was resolved. On a finished
// item it is resolved, and stays so. A refused overrule writes nothing. Who may
// call it, and what else an overrule does, are the caller's.
func OverruleDecision(r *workitem.Repo, id string, opt OverruleOptions, now time.Time) (*Thread, error) {
	th, err := overruled(r, id, opt, now)
	if err != nil {
		return nil, err
	}
	return th, th.Save()
}

// CheckOverrule refuses what OverruleDecision would refuse, and answers the thread
// as it would write it, writing nothing, so that a caller can ask it before it
// writes what goes with an overrule.
func CheckOverrule(r *workitem.Repo, id string, opt OverruleOptions, now time.Time) (*Thread, error) {
	return overruled(r, id, opt, now)
}

// overruled is the thread with the overrule on it, not saved.
func overruled(r *workitem.Repo, id string, opt OverruleOptions, now time.Time) (*Thread, error) {
	if strings.TrimSpace(opt.By) == "" {
		return nil, errors.New("an author is required")
	}
	if err := checkAuthor(opt.By); err != nil {
		return nil, err
	}
	th, err := Get(r, id)
	if err != nil {
		return nil, err
	}
	if FlaiAuthor(opt.By) || opt.By == Delegate || !OperatorName(r, StoryOf(r, th), opt.By) {
		return nil, fmt.Errorf("%s is none of the operator's names for %s, and only the operator overrules a decision of the delegate's", opt.By, th.ID)
	}
	on, it, err := th.Standing(r)
	if err != nil {
		return nil, err
	}
	d, err := th.overrulable(strings.TrimSpace(opt.Decision), on, it)
	if err != nil {
		return nil, err
	}
	o := Overrule{Of: EntryRef{At: d.At, Author: d.Author}, Verdict: strings.Join(strings.Fields(d.Decision.Verdict), " ")}
	notes, err := o.take(opt)
	if err != nil {
		return nil, fmt.Errorf("the overrule on %s: %w", th.ID, err)
	}
	was := th.Marshal()
	stamp := now.UTC().Format(workitem.TimeFormat)
	th.Body = appendEntry(th.Body, stamp, opt.By+overruleMark, o.text(!on.Finished(), notes))
	th.Status = "answered"
	if on.Finished() {
		th.Status = "resolved"
	}
	if !contains(th.Participants, opt.By) {
		th.Participants = append(th.Participants, opt.By)
	}
	th.Updated = stamp
	if err := r.LintGuard(th.Path, was, th.Marshal()); err != nil {
		return nil, err
	}
	return th, nil
}

// take gives the overrule the words of opt, and answers flai's own paragraphs,
// or why the entry cannot record them. The shape of a secret is looked for
// first, and no refusal quotes what was given.
func (o *Overrule) take(opt OverruleOptions) ([]string, error) {
	o.Answer = strings.TrimSpace(opt.Answer)
	fields := []field{{"answer", o.Answer}, {"preference", opt.Preference}}
	var notes []string
	for _, n := range opt.Notes {
		if n = strings.TrimSpace(n); n != "" {
			notes = append(notes, n)
			fields = append(fields, field{"note", n})
		}
	}
	if err := noSecret(fields); err != nil {
		return nil, err
	}
	if o.Answer == "" {
		return nil, errors.New("it has no answer: say what holds in the decision's place")
	}
	if strings.TrimSpace(opt.Preference) != "" {
		number, ok := preferences.ParseID(opt.Preference)
		if !ok {
			return nil, errors.New("its preference is no number of one: give it as the record does, such as P-07")
		}
		o.Preference = number
	}
	return notes, noParagraph(fields, overruleParagraphs)
}

// overrulable is the decision an overrule on the thread, whose item it stands
// as on, reverses: its newest, or why there is none to reverse. at is the time
// of the one the caller read, empty for the newest.
func (th *Thread) overrulable(at string, on Standing, it *workitem.Item) (Entry, error) {
	ds := th.Decisions()
	if len(ds) == 0 {
		for _, e := range th.Entries() {
			if e.Leave != nil {
				return Entry{}, fmt.Errorf("the delegate left %s to the operator at %s and decided nothing on it, so there is no decision to overrule", th.ID, e.At)
			}
		}
		return Entry{}, fmt.Errorf("%s has no decision of the delegate's to overrule", th.ID)
	}
	d := ds[len(ds)-1]
	if at != "" && at != d.Entry.At {
		for _, older := range ds {
			if older.Entry.At == at {
				return Entry{}, fmt.Errorf("the decision of %s is no longer the newest on %s: the delegate decided again at %s, so read that decision and overrule it", at, th.ID, d.Entry.At)
			}
		}
		return Entry{}, fmt.Errorf("%s has no decision of the time given: its newest is of %s", th.ID, d.Entry.At)
	}
	by := d.OverruledBy
	if by == nil {
		return d.Entry, nil
	}
	already := fmt.Sprintf("%s overruled the decision of %s on %s at %s already", by.Author, d.Entry.At, th.ID, by.At)
	switch on {
	case OnDoneItem:
		return Entry{}, fmt.Errorf("%s, and %s is done: change the draft story that overrule made, or write a story where it made none", already, it.ID)
	case OnCancelledItem:
		return Entry{}, fmt.Errorf("%s, and %s is cancelled, so no work stands on the decision", already, it.ID)
	}
	return Entry{}, fmt.Errorf("%s: to say more, reply on the thread", already)
}
