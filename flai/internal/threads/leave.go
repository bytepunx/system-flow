package threads

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// A leave is an entry by which the delegate says that it does not decide a
// thread, and why (ADR-0433 §§ 2, 6, 7). LeaveToOperator alone writes one,
// headed "delegate (left)". It is no answer and no reply: the thread's status,
// its pending recommendation, and whom it awaits stay as they were.

// LeaveKind is which of the three reasons a leave has.
type LeaveKind string

const (
	// LeftForCredential is a thread that needs a credential, which its opener
	// did not mark.
	LeftForCredential LeaveKind = "credential"
	// LeftAboutDelegate is a thread about the delegate itself: its role file,
	// its settings, or its powers.
	LeftAboutDelegate LeaveKind = "delegate"
	// LeftForClass is a thread of a class the operator turned off.
	LeftForClass LeaveKind = "class"
)

// Leave is what an entry of the delegate's that leaves a thread says.
type Leave struct {
	Kind LeaveKind `json:"kind"`
	// Credential is what is needed, in words, for LeftForCredential.
	Credential string `json:"credential,omitempty"`
	// Classes are the classes the thread is of, at least one of them off when
	// it was left, for LeftForClass.
	Classes []string `json:"classes,omitempty"`
	// Reason is why, in the delegate's words.
	Reason string `json:"reason,omitempty"`
}

// The paragraphs of a leave, in the order they are written in; the first names
// its kind by what it says.
const (
	leftName            = "Left to the operator:"
	needsCredentialName = "Needs a credential:"
)

var leaveParagraphs = []string{leftName, className, needsCredentialName, reasonName}

var leftSays = map[LeaveKind]string{
	LeftForCredential: "this thread needs a credential, which the delegate neither gives nor decides on.",
	LeftAboutDelegate: "this thread is about the delegate itself, whose own powers it does not decide on.",
	LeftForClass:      "this thread is of a class of decision that is off, so the operator keeps it.",
}

// leaveOf reads the paragraphs of a leave's text, or answers nil when the text
// is not as LeaveToOperator writes one.
func leaveOf(text string) *Leave {
	fields := paragraphsOf(text, leaveParagraphs)
	l := &Leave{Credential: fields[needsCredentialName], Reason: fields[reasonName]}
	if fields[className] != "" {
		l.Classes = strings.Split(fields[className], ", ")
	}
	for kind, says := range leftSays {
		if fields[leftName] == says {
			l.Kind = kind
		}
	}
	if l.Kind == "" || (l.Kind == LeftForCredential) != (l.Credential != "") || (l.Kind == LeftForClass) != (len(l.Classes) > 0) || l.Kind == LeftAboutDelegate && l.Reason == "" {
		return nil
	}
	return l
}

// text renders the leave's paragraphs, which leaveOf reads back.
func (l Leave) text() string {
	out := []string{leftName + " " + leftSays[l.Kind]}
	if len(l.Classes) > 0 {
		out = append(out, className+" "+strings.Join(l.Classes, ", "))
	}
	if l.Credential != "" {
		out = append(out, paragraph(needsCredentialName, l.Credential))
	}
	if l.Reason != "" {
		out = append(out, paragraph(reasonName, l.Reason))
	}
	return strings.Join(out, "\n\n")
}

// LeaveOptions is why the delegate leaves a thread: Credential alone for one
// that needs a credential; Classes and Reason for one whose class is off,
// neither needed where flai sets the class itself; and Reason alone for one
// about the delegate.
type LeaveOptions struct {
	// Credential is what is needed, in words and never the credential itself.
	Credential string
	// Classes are the classes of decision the thread is of, every one that
	// fits.
	Classes []string
	// Reason is why.
	Reason string
}

// LeaveToOperator leaves a thread to the operator as the delegate, saying why,
// and decides nothing. It writes nothing and says what to do instead on a
// thread that is not the delegate's to decide (decidable), on one it left for
// the same reason already, for what it cannot record, and for a class with
// every class on, which it is to decide. Who may call it is the caller's to
// judge.
func LeaveToOperator(r *workitem.Repo, id string, opt LeaveOptions, now time.Time) (*Thread, error) {
	th, err := Get(r, id)
	if err != nil {
		return nil, err
	}
	if err := decidable(r, th); err != nil {
		return nil, err
	}
	l, err := leaveFor(r, th, opt)
	if err != nil {
		return nil, err
	}
	if was := th.leftFor(r, l.Kind); was != nil {
		return nil, fmt.Errorf("the delegate left %s to the operator for that at %s already, and that stands: write nothing more on it", th.ID, was.At)
	}
	return th, writeDelegates(r, th, leftMark, l.text(), th.Status, now)
}

// leaveFor is the leave opt asks for on th, or why there is none.
func leaveFor(r *workitem.Repo, th *Thread, opt LeaveOptions) (*Leave, error) {
	l := &Leave{Credential: strings.TrimSpace(opt.Credential), Reason: strings.TrimSpace(opt.Reason)}
	fields := []field{{"credential", l.Credential}, {"reason", l.Reason}, {"class", strings.Join(opt.Classes, "\n")}}
	err := noSecret(fields)
	if err == nil {
		err = noParagraph(fields, leaveParagraphs)
	}
	if err != nil {
		return nil, fmt.Errorf("leaving %s to the operator: %w", th.ID, err)
	}
	if l.Credential != "" {
		if len(opt.Classes) > 0 || l.Reason != "" {
			return nil, fmt.Errorf("leaving %s to the operator: what credential is needed is the whole reason: give it alone", th.ID)
		}
		l.Kind = LeftForCredential
		return l, nil
	}
	classes, set, err := fits(th, opt.Classes)
	if err != nil {
		return nil, err
	}
	if len(classes) == 0 {
		if l.Reason == "" {
			return nil, fmt.Errorf("leaving %s to the operator: say what credential it needs, name the classes it is of when one is off, or say why it is about the delegate itself", th.ID)
		}
		l.Kind = LeftAboutDelegate
		return l, nil
	}
	off, err := classesOff(r, classes)
	if err != nil {
		return nil, fmt.Errorf("which classes the delegate decides cannot be read, so %s is not left for its class: %w", th.ID, err)
	}
	if len(off) == 0 {
		if set && len(opt.Classes) == 0 && l.Reason != "" {
			l.Kind = LeftAboutDelegate
			return l, nil
		}
		if th.AsksPermission() {
			return nil, fmt.Errorf("%s is a permission prompt, whose class, %s, is on in %s, so it is not left for that, and a decision neither allows nor refuses the write: write nothing on it, and the operator answers it", th.ID, strings.Join(classes, ", "), manifest.File)
		}
		return nil, fmt.Errorf("the delegate decides %s, whose classes, %s, are all on in %s: decide it", th.ID, strings.Join(classes, ", "), manifest.File)
	}
	if l.Reason == "" && !set {
		return nil, errors.New("leaving " + th.ID + " to the operator: it has no reason: say why it is of the classes named")
	}
	l.Kind, l.Classes = LeftForClass, classes
	return l, nil
}

// Left is the newest leave of the delegate's that stands on the thread, nil
// when none does. One for a credential, or about the delegate, stands while
// the thread is open; one for a class until every class it names is on in the
// manifest, as the project's checkout has it now. Each ends with a decision after
// it, and once the thread was answered after it, by the operator or by flai
// serve in their absence, and an agent asked again, since that is a new
// question. Nothing else anybody writes ends one. While one stands the delegate decides nothing
// on the thread, and no run of it is started for it.
func (th *Thread) Left(r *workitem.Repo) *Entry {
	if ls := th.leaves(r); len(ls) > 0 {
		return &ls[0]
	}
	return nil
}

// leftFor is the newest leave of a kind that stands, nil when none does.
func (th *Thread) leftFor(r *workitem.Repo, kind LeaveKind) *Entry {
	for _, e := range th.leaves(r) {
		if e.Leave.Kind == kind {
			return &e
		}
	}
	return nil
}

// NeedsCredential reports whether the thread is marked as needing a
// credential, by its opener or by a leave of the delegate's that stands
// (ADR-0433 § 6).
func (th *Thread) NeedsCredential(r *workitem.Repo) bool {
	return th.OpenedNeedingCredential() || th.leftFor(r, LeftForCredential) != nil
}

// AwaitsCredential reports whether the thread needs a credential and nobody
// has answered it for the operator since anyone last wrote: its newest entry,
// past flai's notices and the delegate's entries that answer nothing, is
// neither theirs nor flai serve's confirmation in their absence. Another
// agent's reply gives no credential, whatever status it sets.
func (th *Thread) AwaitsCredential(r *workitem.Repo) bool {
	if !th.Open() || !th.NeedsCredential(r) {
		return false
	}
	es := th.Entries()
	for i := len(es) - 1; i >= 0; i-- {
		e := es[i]
		if e.ConfirmsByTimeout() {
			return false
		}
		if FlaiAuthor(e.Author) || e.answersNothing(es[0].Author) {
			continue
		}
		return !OperatorName(r, StoryOf(r, th), e.Author)
	}
	return true
}

// leaves are the leaves that stand, newest first, as Left says.
func (th *Thread) leaves(r *workitem.Repo) []Entry {
	es := th.Entries()
	if !th.Open() || !slices.ContainsFunc(es, func(e Entry) bool { return e.Leave != nil }) {
		return nil
	}
	story, asks := StoryOf(r, th), asker(r, th)
	var out []Entry
	again := false
	for i := len(es) - 1; i >= 0; i-- {
		switch e := es[i]; {
		case e.Leave != nil:
			if e.Leave.stands(r) {
				out = append(out, e)
			}
		case e.Decision != nil:
			return out
		case e.ConfirmsByTimeout(), OperatorName(r, story, e.Author):
			if again {
				return out
			}
		case FlaiAuthor(e.Author), e.answersNothing(es[0].Author), e.Recommendation:
			// no question and no answer
		case asks(e.Author):
			again = true
		}
	}
	return out
}

// stands reports whether the leave still holds by the classes alone: one for a
// class does until every class it names is on. A manifest that cannot be read
// turns none on.
func (l Leave) stands(r *workitem.Repo) bool {
	if l.Kind != LeftForClass {
		return true
	}
	off, err := classesOff(r, l.Classes)
	return err != nil || len(off) > 0
}
