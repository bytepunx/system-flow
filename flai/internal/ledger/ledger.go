// Package ledger works out the decision ledger of ADR-0433 § 10: what needs
// the operator, what the delegate decided for them, and what of that is done.
// Read does so each time from the threads, the items, and the operator's
// preferences, and keeps no store, so the ledger cannot disagree with them. It
// writes nothing. Whom a thread awaits, whether a decision stands, and what an
// overrule would do are the threads, inbox, and overrule packages' to say.
//
// The lists take no git call. Ledger.Card, which builds what opens from a
// line, asks git once for each story at most.
package ledger

import (
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/inbox"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/overrule"
	"github.com/bytepunx/system-flow/flai/internal/preferences"
	"github.com/bytepunx/system-flow/flai/internal/roles"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// Window is how long the done list keeps a decision, and the decided list a
// preference. What is exactly as old is still listed.
const Window = 30 * 24 * time.Hour

// State is whether the delegate host action is on.
type State string

const (
	// On is the host action on.
	On State = "on"
	// Off is the host action off.
	Off State = "off"
	// Unknown is a reader that cannot tell, such as a shell in a role's
	// container. An empty State reads as it.
	Unknown State = "unknown"
)

// Undecided is a thread the delegate was given and did not decide, as flai
// serve knows it.
type Undecided struct {
	Thread string
	// At is when a run that was told of it ended, or the delegate could not be
	// started for it, and Why is why, in the words of flai serve's journal.
	At  string
	Why string
}

// Input is what the caller knows and the project's files do not say.
type Input struct {
	Now      time.Time
	Delegate State
	// Orchestrator is whether the orchestrate host action is on, so that the
	// delegate waits for its recommendation first.
	Orchestrator bool
	// Undecided are the threads the delegate did not decide, and UndecidedErr
	// why they are not known, nil when they are. That flai serve has kept
	// nothing yet (fs.ErrNotExist) is no problem: it has given the delegate no
	// thread.
	Undecided    []Undecided
	UndecidedErr error
}

// Ledger is the three lists, each newest first. It is not for use by several
// goroutines.
type Ledger struct {
	// At is when it was worked out.
	At string `json:"at"`
	// Delegate is whether the delegate is on.
	Delegate State `json:"delegate"`
	// NeedsYouCount is how many lines need the operator.
	NeedsYouCount int `json:"needs_you_count"`
	// ToTake is how many threads await the operator that the delegate is still
	// to take. They are in no list.
	ToTake   int    `json:"to_take"`
	NeedsYou []Line `json:"needs_you"`
	Decided  []Line `json:"decided"`
	Done     []Line `json:"done"`
	// Problems say what could not be read, a sentence each.
	Problems []string `json:"problems"`

	repo    *workitem.Repo
	in      Input
	threads []*threads.Thread
	items   map[string]*workitem.Item
	// tasks are the tasks of each story, by its canonical ID.
	tasks  map[string][]*workitem.Item
	reader *overrule.Reader
	// classes is the manifest as the main checkout has it, and classesErr why
	// it cannot be read.
	classes    manifest.Manifest
	classesErr error
}

// Kind is what a line is about.
type Kind string

const (
	// KindThread is a thread that awaits the operator's answer.
	KindThread Kind = "thread"
	// KindAct is an act a decision left to the operator.
	KindAct Kind = "act"
	// KindDecision is a decision of the delegate's.
	KindDecision Kind = "decision"
	// KindPreference is a preference the delegate inferred.
	KindPreference Kind = "preference"
)

// Line is one line of a list, with the same fields in each.
type Line struct {
	Kind Kind `json:"kind"`
	// Verdict is the decision in one line, or a preference's rule. It is empty
	// in the first list, where Why and Question stand in its place.
	Verdict string   `json:"verdict"`
	Classes []string `json:"classes"`
	// About is what it is about in words: the thread's title, and the title of
	// the item or the path of the document it is on.
	About string `json:"about"`
	// When is what the list goes by: since when it awaits the operator, when it
	// was decided, or when it was done or overruled. A preference has a day
	// alone.
	When string `json:"when"`
	// Thread is the thread's ID, and Title its title. A preference has the
	// first it came from.
	Thread string `json:"thread"`
	Title  string `json:"title"`
	// Anchor is what the thread is on.
	Anchor threads.Anchor `json:"anchor"`
	// Decision is the decision's time, which names it to an overrule.
	Decision string `json:"decision,omitempty"`
	// Item is the item the thread is on, nil for a document.
	Item  *Item  `json:"item"`
	Marks []Mark `json:"marks"`
	// Why is why it needs the operator, and Question what is asked, on one
	// line, in the first list alone.
	Why      *Why   `json:"why,omitempty"`
	Question string `json:"question,omitempty"`
	// Overrulable is whether an overrule of the decision can be made: it is the
	// newest on its thread, and stands.
	Overrulable bool        `json:"overrulable"`
	Overrule    *Overrule   `json:"overrule,omitempty"`
	Preference  *Preference `json:"preference,omitempty"`
	// Card is what opens from the line, nil until AddCards builds it.
	Card *Card `json:"card,omitempty"`

	th *threads.Thread
	// decided is the decision the line is of, nil for none.
	decided *threads.Decided
	// missing is what the card is to say could not be read.
	missing []string
}

// Item is the item a thread is on.
type Item struct {
	ID    string `json:"id"`
	Type  string `json:"type,omitempty"`
	Title string `json:"title,omitempty"`
	State string `json:"state,omitempty"`
	// Standing is open, done, or cancelled, as an overrule goes by. A done task
	// of an open story is open.
	Standing threads.Standing `json:"standing"`
	// Gone is whether there is no such item any more. An item whose file cannot
	// be read is not gone, and has an ID and no title.
	Gone bool `json:"gone,omitempty"`
}

// MarkKind is what a decision lacks behind it.
type MarkKind string

const (
	// NoSource is a decision that rests on no source.
	NoSource MarkKind = "no_source"
	// NoPreference is a decision whose reason says that no preference covers
	// it.
	NoPreference MarkKind = "no_preference"
)

// Mark is why the operator should look at a decision first.
type Mark struct {
	Kind  MarkKind `json:"kind"`
	Words string   `json:"words"`
}

// noPreferenceWords are what the delegate writes in the reason of a decision
// that no preference covers, as its role file tells it to (ADR-0433 § 9).
const noPreferenceWords = "no preference covers this"

// WhyKind is which reason a line needs the operator for.
type WhyKind string

const (
	// WhyAct is an act that is the operator's to carry out.
	WhyAct WhyKind = "act"
	// WhyCredential is a thread that needs a credential.
	WhyCredential WhyKind = "credential"
	// WhyClassOff is a thread of a class of decision that is off.
	WhyClassOff WhyKind = "class_off"
	// WhyAboutDelegate is a thread about the delegate itself.
	WhyAboutDelegate WhyKind = "about_delegate"
	// WhyUndecided is a thread the delegate did not decide.
	WhyUndecided WhyKind = "undecided"
	// WhyDelegateOff is any other thread while the delegate is off.
	WhyDelegateOff WhyKind = "delegate_off"
	// WhyDelegateUnknown is any other thread while it is not known whether the
	// delegate is on.
	WhyDelegateUnknown WhyKind = "delegate_unknown"
)

// Why is why a line needs the operator.
type Why struct {
	Kind WhyKind `json:"kind"`
	// Words say it in full.
	Words string `json:"words"`
	// Credential is which one is needed, where the delegate said. Where the
	// thread's opener marked it, the question says.
	Credential string `json:"credential,omitempty"`
	// Classes are the classes that are off.
	Classes []string `json:"classes,omitempty"`
	// Act is what the operator is to carry out.
	Act string `json:"act,omitempty"`
	// Said is the reason the delegate gave for leaving the thread.
	Said string `json:"said,omitempty"`
}

// Overrule is the operator's overrule of a decision.
type Overrule struct {
	At     string `json:"at"`
	By     string `json:"by"`
	Answer string `json:"answer"`
	// Preference is the number of the one given with it, empty for none.
	Preference string `json:"preference,omitempty"`
}

// Preference is a standing preference the delegate inferred.
type Preference struct {
	ID      string   `json:"id"`
	Rule    string   `json:"rule"`
	Applies string   `json:"applies"`
	Since   string   `json:"since"`
	Threads []string `json:"threads"`
}

// What Read takes from the project, each once; a test counts them.
var (
	listThreads     = threads.List
	listItems       = func(r *workitem.Repo) ([]*workitem.Item, error) { return r.List(true) }
	readPreferences = preferences.ReadAt
	loadManifest    = manifest.Load
)

// Read works the ledger out as of in.Now, with no card. Threads or items that
// cannot be read are an error. Preferences or a manifest that cannot be read,
// and runs of the delegate's that are not known, are among its Problems.
func Read(r execx.Runner, repo *workitem.Repo, in Input) (*Ledger, error) {
	if in.Delegate == "" {
		in.Delegate = Unknown
	}
	in.Now = in.Now.UTC()
	all, err := listThreads(repo)
	if err != nil {
		return nil, fmt.Errorf("the ledger cannot be worked out, since the threads cannot be read: %w", err)
	}
	items, err := listItems(repo)
	if err != nil {
		return nil, fmt.Errorf("the ledger cannot be worked out, since the items cannot be read: %w", err)
	}
	l := &Ledger{
		At: in.Now.Format(workitem.TimeFormat), Delegate: in.Delegate, NeedsYou: []Line{}, Decided: []Line{}, Done: []Line{}, Problems: []string{},
		repo: repo, in: in, threads: all, items: threads.ByID(items), tasks: map[string][]*workitem.Item{}, reader: overrule.NewReader(r, repo, items),
	}
	for _, it := range items {
		if it.Type == workitem.Task {
			story := workitem.CanonicalID(it.Parent)
			l.tasks[story] = append(l.tasks[story], it)
		}
	}
	for _, u := range repo.Unreadable() {
		l.problem("an item cannot be read, so a thread on it is listed as on a document: %s: %v", repo.RelToMain(u.Path), u.Err)
	}
	if l.classes, l.classesErr = loadManifest(filepath.Join(repo.MainRoot, manifest.File)); l.classesErr != nil {
		l.problem("which classes of decision are off cannot be told, since %s cannot be read: %v", manifest.File, l.classesErr)
		l.classes = repo.Manifest
	}
	if in.UndecidedErr != nil && in.Delegate == On && !errors.Is(in.UndecidedErr, fs.ErrNotExist) {
		l.problem("which threads the delegate failed to decide cannot be told, so one is listed only once it has waited longer than the delegate's schedule: %v", in.UndecidedErr)
	}
	l.readThreads()
	l.readPreferences()
	for _, list := range [][]Line{l.NeedsYou, l.Decided, l.Done} {
		slices.SortStableFunc(list, newestFirst)
	}
	l.NeedsYouCount = len(l.NeedsYou)
	return l, nil
}

// Host is what the host knows and the project's files do not say. flai ledger
// asks the host's configuration and the state flai serve keeps, and the host
// API the flai serve it runs in.
type Host struct {
	// Delegate and Orchestrator say whether the host action that starts each is
	// on for the project.
	Delegate, Orchestrator func() (bool, error)
	// Undecided are the threads the delegate did not decide, as Input has them.
	// It is asked only while the delegate is on.
	Undecided func() ([]Undecided, error)
}

// Open works the ledger out as Read does, with what h says. What h cannot tell
// is among the Problems, and the rest stands.
func Open(r execx.Runner, repo *workitem.Repo, now time.Time, h Host) (*Ledger, error) {
	in, problems := Input{Now: now, Delegate: Off}, []string{}
	on, err := h.Delegate()
	if err != nil {
		in.Delegate = Unknown
		problems = append(problems, "whether the delegate is on is not known: "+oneLine(err.Error()))
	} else if on {
		in.Delegate = On
		if in.Orchestrator, err = h.Orchestrator(); err != nil {
			problems = append(problems, "whether the orchestrator is on is not known, so its time to recommend first is not counted: "+oneLine(err.Error()))
		}
		in.Undecided, in.UndecidedErr = h.Undecided()
	}
	l, err := Read(r, repo, in)
	if err != nil {
		return nil, err
	}
	l.Problems = append(problems, l.Problems...)
	return l, nil
}

func (l *Ledger) problem(format string, args ...any) {
	l.Problems = append(l.Problems, oneLine(fmt.Sprintf(format, args...)))
}

func newestFirst(a, b Line) int {
	return cmp.Or(strings.Compare(b.When, a.When), cmp.Compare(len(b.Thread), len(a.Thread)), strings.Compare(b.Thread, a.Thread), strings.Compare(b.Decision, a.Decision))
}

// AddCards builds the card of every line.
func (l *Ledger) AddCards() {
	for _, list := range [][]Line{l.NeedsYou, l.Decided, l.Done} {
		for i := range list {
			list[i].Card = l.Card(&list[i])
		}
	}
}

// Of is the line that says most of the thread id, in any padding: the one by
// which it needs the operator, where nobody has decided what it asks, and else
// the one of its newest decision, whether or not a list has it. A thread with
// neither is refused.
func (l *Ledger) Of(id string) (*Line, error) {
	id = threads.CanonicalID(strings.TrimSpace(id))
	at := slices.IndexFunc(l.threads, func(th *threads.Thread) bool { return threads.CanonicalID(th.ID) == id })
	if at < 0 {
		return nil, fmt.Errorf("%s not found", id)
	}
	th := l.threads[at]
	for _, line := range l.NeedsYou {
		if line.th == th && line.Kind == KindThread {
			return &line, nil
		}
	}
	if line := l.newestDecision(th); line != nil {
		return line, nil
	}
	return nil, fmt.Errorf("%s has no decision of the delegate's, and does not need you", th.ID)
}

// DecidedBefore is the line of the newest decision on the thread of line, which
// needs the operator for what was asked there since; nil for none, and for a
// line that is of a decision itself.
func (l *Ledger) DecidedBefore(line *Line) *Line {
	if line.Kind != KindThread || line.th == nil {
		return nil
	}
	return l.newestDecision(line.th)
}

func (l *Ledger) newestDecision(th *threads.Thread) *Line {
	lines := l.decisions(th)
	if len(lines) == 0 {
		return nil
	}
	return &lines[len(lines)-1].Line
}

// readThreads fills the lists from the threads.
func (l *Ledger) readThreads() {
	given := map[string]Undecided{}
	for _, u := range l.in.Undecided {
		if id := threads.CanonicalID(u.Thread); u.At >= given[id].At {
			given[id] = u
		}
	}
	for _, th := range l.threads {
		if line, needs := l.needing(th, given[threads.CanonicalID(th.ID)]); needs {
			l.NeedsYou = append(l.NeedsYou, line)
		}
		for _, d := range l.decisions(th) {
			switch {
			case d.ended == nil:
				l.Decided = append(l.Decided, d.Line)
			case !d.ended.Before(l.in.Now.Add(-Window)):
				d.When = d.ended.Format(workitem.TimeFormat)
				l.Done = append(l.Done, d.Line)
			}
		}
	}
}

// line is a line on th with what every kind has.
func (l *Ledger) line(kind Kind, th *threads.Thread) Line {
	out := Line{Kind: kind, Classes: []string{}, About: th.Title, Thread: th.ID, Title: th.Title, Anchor: th.Anchor, Marks: []Mark{}, th: th}
	on, it := threads.StandingOf(l.repo, l.items, th)
	where := th.Anchor.Path
	if th.Anchor.Heading != "" {
		where += " § " + th.Anchor.Heading
	}
	switch id := cmp.Or(th.Anchor.Item, th.Story); {
	case it != nil:
		out.Item = &Item{ID: it.ID, Type: it.Type, Title: it.Title, State: it.Status, Standing: on}
		where = it.Title
	case id != "":
		out.Item = &Item{ID: id, Standing: on}
		where = id + ", which cannot be read"
		if _, err := l.repo.Get(id); errors.Is(err, workitem.ErrNotFound) {
			out.Item.Gone = true
			where = id + ", which is no longer there"
		} else if err != nil {
			out.missing = append(out.missing, fmt.Sprintf("the item it is on, %s: %s", id, oneLine(err.Error())))
		}
	}
	if where != "" {
		out.About += ", on " + where
	}
	return out
}

// decision is a line of a decision, and when that decision was done with, nil
// while it is not.
type decision struct {
	Line
	ended *time.Time
}

// decisions are the lines of every decision on th, oldest first.
func (l *Ledger) decisions(th *threads.Thread) []decision {
	ds := th.Decisions()
	if len(ds) == 0 {
		return nil
	}
	base, ended := l.line(KindDecision, th), l.endedOn(th)
	out := make([]decision, len(ds))
	for i := range ds {
		d := decision{Line: base, ended: ended}
		d.take(&ds[i])
		d.Verdict, d.When = ds[i].Entry.Decision.Verdict, ds[i].Entry.At
		d.Overrulable = i == len(ds)-1 && ds[i].OverruledBy == nil
		if d.Overrule != nil {
			at := timeOf(d.Overrule.At)
			d.ended = &at
		}
		out[i] = d
	}
	return out
}

// take gives the line what the decision says that every line of it has.
func (ln *Line) take(d *threads.Decided) {
	ln.decided, ln.Decision, ln.Classes, ln.Marks = d, d.Entry.At, d.Entry.Decision.Classes, marksOf(d.Entry.Decision)
	if by := d.OverruledBy; by != nil {
		ln.Overrule = &Overrule{At: by.At, By: by.Author, Answer: by.Overrule.Answer, Preference: by.Overrule.Preference}
	}
}

func marksOf(d *threads.Decision) []Mark {
	out := []Mark{}
	if d.Source == nil {
		out = append(out, Mark{Kind: NoSource, Words: "rests on no source"})
	}
	if strings.Contains(strings.ToLower(oneLine(d.Reason)), noPreferenceWords) {
		out = append(out, Mark{Kind: NoPreference, Words: noPreferenceWords})
	}
	return out
}

// endedOn is when nobody had to do with a decision on th any more: when its
// item was done or cancelled, or, on a document, when the thread was resolved.
// It is nil before that.
func (l *Ledger) endedOn(th *threads.Thread) *time.Time {
	open := *th
	open.Status = "open"
	var at time.Time
	switch left := threads.LeftOn(l.repo, l.items, &open); {
	case left != nil:
		it := l.items[workitem.CanonicalID(left.Finished)]
		if at = it.CompletedAt(); at.IsZero() {
			at = timeOf(it.Updated) // archived while it was open
		}
	case l.onNoItem(th) && !th.Open():
		at = timeOf(th.Updated)
	default:
		return nil
	}
	return &at
}

func (l *Ledger) onNoItem(th *threads.Thread) bool {
	on, _ := threads.StandingOf(l.repo, l.items, th)
	return on == threads.OnNoItem
}

// readPreferences adds the preferences the delegate inferred lately and that
// still apply. Their day is all the record has, so the whole day the window
// begins on counts.
func (l *Ledger) readPreferences() {
	rec, err := readPreferences(l.repo.MainRoot, l.repo.Manifest)
	if err != nil {
		l.problem("which preferences the delegate inferred cannot be told: %v", err)
		return
	}
	for _, p := range rec.Problems {
		l.problem("the operator's preferences, %s, have a problem on %s", rec.Path, p)
	}
	from := l.in.Now.Add(-Window).Format(time.DateOnly)
	for _, e := range rec.Entries {
		if _, err := time.Parse(time.DateOnly, e.Since); err != nil || e.Kind != preferences.Inferred || e.Since < from {
			continue
		}
		line := Line{Kind: KindPreference, Classes: []string{}, Marks: []Mark{}}
		if len(e.Threads) > 0 {
			line.Thread = threads.CanonicalID(e.Threads[0])
			if at := slices.IndexFunc(l.threads, func(th *threads.Thread) bool { return threads.CanonicalID(th.ID) == line.Thread }); at >= 0 {
				line = l.line(KindPreference, l.threads[at])
			} else {
				line.About = line.Thread + ", which is no longer there"
				line.missing = append(line.missing, "the thread it came from, "+line.Thread+", is no longer there")
			}
		}
		line.Verdict, line.When = e.Rule, e.Since
		line.Preference = &Preference{ID: e.ID, Rule: e.Rule, Applies: e.Applies, Since: e.Since, Threads: append([]string{}, e.Threads...)}
		for _, p := range rec.ProblemsOf(e.ID) {
			line.missing = append(line.missing, fmt.Sprintf("the entry has a problem on %s", p))
		}
		l.Decided = append(l.Decided, line)
	}
}

// reader is who the ledger reads the threads as: a name no author has, so that
// whom a thread awaits is said as it is for nobody in particular.
const reader = "flai ledger (reader)"

// needing is the line by which th needs the operator, and whether it does. A
// thread that awaits them and that the delegate is still to take is counted
// instead. given is what flai serve knows of it, zero for nothing.
func (l *Ledger) needing(th *threads.Thread, given Undecided) (Line, bool) {
	if !th.Open() || inbox.Summarize(l.repo, inbox.Reader{Agent: reader}, th).Awaiting != "operator" && !th.AwaitsCredential(l.repo) {
		return Line{}, false
	}
	line := l.line(KindThread, th)
	if line.Item != nil && line.Item.Standing.Finished() {
		return Line{}, false
	}
	line.When = th.Created
	if e, ok := th.Newest(); ok {
		line.When = e.At
	}
	if line.Why = l.why(&line, given); line.Why == nil {
		l.ToTake++
		return Line{}, false
	}
	line.Question = l.question(&line).first()
	return line, true
}

// why is why the thread of the line needs the operator, nil while it is the
// delegate's to take. What only the operator can do comes first, whether or
// not the delegate is on.
func (l *Ledger) why(line *Line, given Undecided) *Why {
	th := line.th
	if act := th.WaitingAct(l.repo); act != nil {
		ds := th.Decisions()
		line.Kind, line.When = KindAct, act.At
		line.take(&ds[len(ds)-1])
		line.Overrulable = true
		return &Why{Kind: WhyAct, Words: "the decision left an act that is yours to carry out", Act: act.Decision.Act}
	}
	left := th.Left(l.repo)
	switch {
	case th.NeedsCredential(l.repo):
		return needsCredential(th)
	case left != nil && left.Leave.Kind == threads.LeftForClass:
		return l.classOff(line, left.Leave)
	case left != nil:
		return &Why{Kind: WhyAboutDelegate, Words: "it is about the delegate itself, whose own powers it does not decide on", Said: left.Leave.Reason}
	case l.Delegate == Off:
		return &Why{Kind: WhyDelegateOff, Words: "the delegate is off"}
	case l.Delegate != On:
		return &Why{Kind: WhyDelegateUnknown, Words: "it awaits you, and whether the delegate is on to take it is not known here"}
	case th.Opener() == threads.Delegate:
		return undecided("it opened the thread, and does not answer itself")
	case given.Thread != "":
		return undecided(fmt.Sprintf("%s, at %s", cmp.Or(oneLine(given.Why), "its run ended without deciding it"), given.At))
	}
	if since, every := l.sinceDue(th, timeOf(line.When)), l.scheduleAfter(timeOf(line.When)); l.in.Now.Sub(since) > every {
		return undecided(fmt.Sprintf("it could have taken the thread from %s, and has not within the %s its schedule leaves between two looks, so flai serve may be down", since.Format(workitem.TimeFormat), hours(every)))
	}
	return nil
}

func undecided(why string) *Why {
	return &Why{Kind: WhyUndecided, Words: "the delegate did not decide it: " + why}
}

// needsCredential is the reason of a thread marked as needing a credential, by
// its opener, whose question says which, or by the delegate, which named it.
func needsCredential(th *threads.Thread) *Why {
	why := &Why{Kind: WhyCredential, Words: "it needs a credential, which the question names"}
	if th.OpenedNeedingCredential() {
		return why
	}
	for _, e := range slices.Backward(th.Entries()) {
		if e.Leave != nil && e.Leave.Kind == threads.LeftForCredential {
			why.Credential = e.Leave.Credential
			why.Words = "it needs a credential: " + oneLine(e.Leave.Credential)
			break
		}
	}
	return why
}

// classOff is the reason of a thread the delegate left for its class.
func (l *Ledger) classOff(line *Line, left *threads.Leave) *Why {
	line.Classes = left.Classes
	why := &Why{Kind: WhyClassOff, Classes: slices.DeleteFunc(slices.Clone(left.Classes), l.classes.DelegateDecides), Said: left.Reason}
	if l.classesErr != nil {
		why.Classes = left.Classes
		why.Words = fmt.Sprintf("the delegate left it for its %s, and whether that is still off cannot be read", classWords(left.Classes))
		line.missing = append(line.missing, fmt.Sprintf("whether its %s is off, since %s cannot be read: %s", classWords(left.Classes), manifest.File, oneLine(l.classesErr.Error())))
		return why
	}
	is := "is"
	if len(why.Classes) > 1 {
		is = "are"
	}
	why.Words = fmt.Sprintf("the %s %s off, so the delegate leaves it to you", classWords(why.Classes), is)
	return why
}

// classWords names classes of decision in words.
func classWords(classes []string) string {
	words := strings.ReplaceAll(strings.Join(classes, " and "), "_", " ")
	if len(classes) == 1 {
		return "class " + words
	}
	return "classes " + words
}

// sinceDue is when the delegate could take th, whose question is asked since
// asked: at once, or once the orchestrator had its time to recommend.
func (l *Ledger) sinceDue(th *threads.Thread, asked time.Time) time.Time {
	after, err := l.classes.DelegateAfter()
	if err != nil {
		after = manifest.DefaultDelegateAfter // as flai serve reads it
	}
	state := roles.ThreadState{
		PermissionPrompt: th.AsksPermission(), WaiverAsk: len(th.AsksWaiver) > 0, ByOrchestrator: workitem.IsOrchestrator(th.Opener()),
		OrchestratorOn: l.in.Orchestrator, AnswerThreads: l.classes.Orchestration.Permissions.AnswerMode(), After: after,
	}
	if rec := th.PendingRecommendation(); rec != nil {
		state.RecommendedBy = rec.Author
	}
	_, in := roles.DelegateDue(roles.Occurrence{Event: inbox.Thread, Awaits: "operator", Thread: &state})
	return asked.Add(in)
}

// scheduleAfter is how long the delegate's schedule leaves between the first
// two times it comes round after t.
func (l *Ledger) scheduleAfter(t time.Time) time.Duration {
	s, err := l.classes.RoleSchedule(manifest.DelegateRole)
	if err != nil || s == nil {
		return time.Hour // the default's, since one that does not parse starts nothing
	}
	first := s.Next(t)
	return s.Next(first).Sub(first)
}

// hours is d without the parts that are zero, such as 1h or 1h30m.
func hours(d time.Duration) string {
	s := strings.TrimSuffix(d.String(), "0s")
	if strings.HasSuffix(s, "h0m") {
		s = strings.TrimSuffix(s, "0m")
	}
	return cmp.Or(s, "0s")
}

// timeOf is a stamp flai wrote, the zero time for one that does not read.
func timeOf(stamp string) time.Time {
	t, err := time.Parse(workitem.TimeFormat, stamp)
	if err != nil {
		return time.Time{}
	}
	return t
}

func oneLine(s string) string { return strings.Join(strings.Fields(s), " ") }
