// Package agreement judges the delegate's agreement to the acceptance of a
// story whose branch changes a protected path (ADR-0433 §7): whether the
// orchestrator may ask for one, whether the delegate may give it at the commit
// it read, and whether one still stands for the commit that is to land. It
// keeps nothing of its own. The request and the agreement are on the thread,
// and the rest is read from git and the manifest each time.
package agreement

import (
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// Ask opens the thread opt describes as a request for the acceptance of its
// story. It writes nothing when threads.RequestStory refuses the request, or
// when Askable does for the head of the story's branch.
func Ask(r execx.Runner, repo *workitem.Repo, opt threads.NewOptions) (*threads.Thread, error) {
	it, err := threads.RequestStory(repo, opt.On, opt.Author)
	if err != nil {
		return nil, err
	}
	head, err := headOf(r, repo, it.ID)
	if err != nil {
		return nil, fmt.Errorf("cannot tell what %s changes, so its acceptance is not asked for: %w", it.ID, err)
	}
	if err := Askable(r, repo, it.ID, head); err != nil {
		return nil, err
	}
	opt.AskAcceptance = true
	return threads.New(repo, opt)
}

// Askable refuses a request for the acceptance of story by what commit, one of
// its branch, changes: no protected path, for which nobody need agree, or
// something only the operator accepts, which are the board's workflow file,
// what defines the delegate, and the delegate's settings.
func Askable(r execx.Runner, repo *workitem.Repo, story, commit string) error {
	c, err := readChanges(r, repo, commit)
	if err != nil {
		return fmt.Errorf("cannot tell what %s changes, so its acceptance is not asked for: %w", story, err)
	}
	if err := c.operatorsAlone(r, repo, story); err != nil {
		return err
	}
	if len(c.guarded) == 0 {
		return fmt.Errorf("the branch of %s changes no protected path, so its acceptance needs no agreement: accept it without asking", story)
	}
	return nil
}

// operatorsAloneError is a story that only the operator accepts, whatever the
// delegate agrees to.
type operatorsAloneError struct{ error }

// OperatorsAlone reports whether err, of Askable, is that only the operator
// accepts the story, and not that something could not be read.
func OperatorsAlone(err error) bool {
	var alone operatorsAloneError
	return errors.As(err, &alone)
}

// operatorsAlone refuses changes of story that only the operator accepts,
// whatever the delegate agrees to.
func (c *changes) operatorsAlone(r execx.Runner, repo *workitem.Repo, story string) error {
	const ends = "only the operator accepts such a story, whatever the delegate agrees to: ask them to accept %s"
	if c.workflowFile != "" {
		return operatorsAloneError{fmt.Errorf("%s changes the board's workflow file, %s, at commit %s, and "+ends+" (ADR-0301 §7)", story, names(c.workflowFile), c.commit, story)}
	}
	if len(c.defining) > 0 {
		return operatorsAloneError{fmt.Errorf("%s changes what defines the delegate, %s, at commit %s, and "+ends+" (ADR-0433 §7)", story, names(c.defining...), c.commit, story)}
	}
	keys, err := storygit.DelegateSettingsChanged(r, repo, story, c.commit)
	if err != nil {
		return err
	}
	if len(keys) > 0 {
		return operatorsAloneError{fmt.Errorf("%s changes the delegate's settings in %s, %s, at commit %s, and "+ends+" (ADR-0433 §7)", story, manifest.File, strings.Join(keys, ", "), c.commit, story)}
	}
	return nil
}

// Agree writes the delegate's decision opt on thread id as an agreement to the
// acceptance it asks for, at commit, the hash the delegate read, and answers
// the thread. flai reads the protected files there itself. It refuses what
// threads.Decide refuses, a commit that is not on the story's branch, a branch
// whose protected files differ at its head, naming them, and one that changes
// what only the operator accepts, at either of the two. A refusal writes
// nothing. Who may call it is the caller's to judge.
func Agree(r execx.Runner, repo *workitem.Repo, id, commit string, opt threads.DecideOptions, now time.Time) (*threads.Thread, error) {
	opt, err := judged(r, repo, id, commit, opt)
	if err != nil {
		return nil, err
	}
	return threads.Decide(repo, id, opt, now)
}

// CheckAgree refuses what Agree would refuse and writes nothing.
func CheckAgree(r execx.Runner, repo *workitem.Repo, id, commit string, opt threads.DecideOptions) error {
	opt, err := judged(r, repo, id, commit, opt)
	if err != nil {
		return err
	}
	return threads.CheckDecide(repo, id, opt)
}

// standIn takes the place of the agreement while the rest of a decision is
// checked, so that a thread that takes none is refused for that, and not for
// the branch of its story. It is never written.
var standIn = threads.Agreement{Commit: strings.Repeat("0", 40), Files: []threads.AgreedFile{{Path: ".claude", Deleted: true}}}

// judged is opt with the agreement to what the story of thread id changes at
// commit.
func judged(r execx.Runner, repo *workitem.Repo, id, commit string, opt threads.DecideOptions) (threads.DecideOptions, error) {
	opt.Accept = &standIn
	if err := threads.CheckDecide(repo, id, opt); err != nil {
		return opt, err
	}
	th, err := threads.Get(repo, id)
	if err != nil {
		return opt, err
	}
	it, err := repo.Get(threads.StoryOf(repo, th))
	if err != nil {
		return opt, fmt.Errorf("cannot read the story %s asks about, so nothing is agreed to: %w", th.ID, err)
	}
	a, err := agreementAt(r, repo, it.ID, commit)
	if err != nil {
		return opt, fmt.Errorf("the agreement on %s is not written: %w", th.ID, err)
	}
	opt.Accept = a
	return opt, nil
}

// agreementAt is the agreement to the acceptance of story at given, the commit
// the delegate read.
func agreementAt(r execx.Runner, repo *workitem.Repo, story, given string) (*threads.Agreement, error) {
	head, err := headOf(r, repo, story)
	if err != nil {
		return nil, err
	}
	commit, err := readOn(r, repo, story, given, head)
	if err != nil {
		return nil, err
	}
	was, err := readChanges(r, repo, commit)
	if err != nil {
		return nil, err
	}
	if err := was.operatorsAlone(r, repo, story); err != nil {
		return nil, err
	}
	if commit != head {
		is, err := readChanges(r, repo, head)
		if err != nil {
			return nil, err
		}
		if err := is.operatorsAlone(r, repo, story); err != nil {
			return nil, err
		}
		if differ := differing(was.guarded, is.guarded); len(differ) > 0 {
			return nil, fmt.Errorf("%s moved on from commit %s to %s since you read it, and protected files differ between them: %s. Read them as they are at %s, and decide on that commit", storygit.Branch(story), commit, head, names(differ...), head)
		}
	}
	if len(was.guarded) == 0 {
		return nil, fmt.Errorf("the branch of %s changes no protected path, so there is nothing to agree to: answer that its acceptance needs no agreement", story)
	}
	return &threads.Agreement{Commit: was.commit, Files: was.guarded}, nil
}

// differing are the paths whose fingerprints differ between a and b, or that
// only one of them has, sorted.
func differing(a, b []threads.AgreedFile) []string {
	var out []string
	for _, pair := range [][2][]threads.AgreedFile{{a, b}, {b, a}} {
		for _, f := range pair[0] {
			if !slices.Contains(pair[1], f) && !slices.Contains(out, f.Path) {
				out = append(out, f.Path)
			}
		}
	}
	slices.Sort(out)
	return out
}

// State is what became of a request for an acceptance.
type State string

const (
	// Stands is an agreement that holds for the commit that is to land.
	Stands State = "stands"
	// NotAsked is a story on which nobody asked.
	NotAsked State = "not_asked"
	// Undecided is a request the delegate has not decided.
	Undecided State = "undecided"
	// Declined is a newest decision that agrees to nothing.
	Declined State = "declined"
	// Fell is an agreement that held once: a file differs, the operator
	// answered, or a newer decision took its place.
	Fell State = "fell"
	// Off is the delegate's host action, or its class, turned off.
	Off State = "off"
	// Ended is a request on a story that is done or cancelled.
	Ended State = "ended"
)

// Standing says whether an agreement to the acceptance of a story stands, and
// who gave it, when, and on which thread.
type Standing struct {
	State State  `json:"state"`
	Story string `json:"story"`
	// Thread is the thread of the decision, or of the request when there is
	// none. By and At are the decision's.
	Thread string `json:"thread,omitempty"`
	By     string `json:"by,omitempty"`
	At     string `json:"at,omitempty"`
	// Commit and Files are what was agreed to, when something was.
	Commit string               `json:"commit,omitempty"`
	Files  []threads.AgreedFile `json:"files,omitempty"`
	// Why says why none stands, as a sentence with no full stop, empty when
	// one does.
	Why string `json:"why,omitempty"`
	// Over are the files an agreement fell over.
	Over []string `json:"over,omitempty"`
	// WorkflowFile is the board's workflow file when the commit judged changes
	// it, which no agreement covers: only the operator accepts the story then.
	WorkflowFile string `json:"-"`
}

// Stands reports whether the agreement stands. Only then may the orchestrator
// accept the story with its protected paths.
func (s *Standing) Stands() bool { return s != nil && s.State == Stands }

// not is s with why it does not stand.
func (s *Standing) not(state State, over []string, why string, args ...any) *Standing {
	s.State, s.Over, s.Why = state, over, fmt.Sprintf(why, args...)
	return s
}

// take fills in s the decision d.
func (s *Standing) take(d *threads.AcceptanceDecision) {
	s.Thread, s.By, s.At = d.Thread, d.Entry.Author, d.Entry.At
	s.Commit, s.Files = "", nil
	if a := d.Entry.Decision.Accepts; a != nil {
		s.Commit, s.Files = a.Commit, a.Files
	}
}

// TurnedOff names what keeps an agreement from counting: the delegate's host
// action, which hostAction says is on or off, and the class of the decision,
// as the manifest of the main checkout has it now. None is named while both
// are on.
func TurnedOff(repo *workitem.Repo, hostAction bool) ([]string, error) {
	var off []string
	if !hostAction {
		off = append(off, "the host action "+threads.Delegate)
	}
	m, err := manifest.Load(filepath.Join(repo.MainRoot, manifest.File))
	if err != nil {
		return nil, fmt.Errorf("cannot tell whether the delegate decides on protected paths: %w", err)
	}
	if !m.DelegateDecides(threads.AcceptanceClass) {
		off = append(off, manifest.DelegateClassKey(threads.AcceptanceClass)+" in "+manifest.File)
	}
	return off, nil
}

// RequestOff names what keeps the orchestrator from asking for an acceptance:
// what TurnedOff names, and accept_reviews, since it could not accept the
// story once it was agreed to. None is named while all are on.
func RequestOff(repo *workitem.Repo, hostAction bool) ([]string, error) {
	off, err := TurnedOff(repo, hostAction)
	if err != nil {
		return nil, err
	}
	m, err := manifest.Load(filepath.Join(repo.MainRoot, manifest.File))
	if err != nil {
		return nil, fmt.Errorf("cannot tell whether the orchestrator accepts stories: %w", err)
	}
	if !m.Orchestration.Permissions.Allows(manifest.PermitAcceptReviews) {
		off = append(off, "orchestration.permissions."+manifest.PermitAcceptReviews+" in "+manifest.File)
	}
	return off, nil
}

// Of says whether an agreement to the acceptance of story stands for commit,
// the one that is to land, which may be a rebased copy. hostAction is whether
// the delegate's host action is on.
//
// The newest decision on the story's requests is the one read, on a resolved
// one too. It stands while it agrees, the operator wrote nothing after it on
// its thread but a resolve, and each protected file the commit changes has the
// content that was agreed to. So has each file agreed to that the commit no
// longer changes, as when main landed the same change: one put back to what
// main had ends it. A file that is not protected takes nothing from it, save
// what defines the delegate, which no agreement covers. What git, the manifest, or a thread does not tell
// is an error, and then none stands.
func Of(r execx.Runner, repo *workitem.Repo, story, commit string, hostAction bool) (*Standing, error) {
	s, err := standing(r, repo, story, commit, hostAction)
	if err != nil {
		return nil, fmt.Errorf("cannot tell whether an agreement to the acceptance of %s stands, so none counts: %w", story, err)
	}
	return s, nil
}

func standing(r execx.Runner, repo *workitem.Repo, story, commit string, hostAction bool) (*Standing, error) {
	// Read first: the operator's names are the story's owner's too.
	it, err := repo.Get(story)
	if err != nil {
		return nil, err
	}
	s := &Standing{Story: it.ID}
	asked, d, err := threads.NewestAcceptanceDecision(repo, it.ID)
	if err != nil {
		return nil, err
	}
	if d != nil {
		s.take(d)
	} else if asked != nil {
		s.Thread = asked.ID
	}
	off, err := TurnedOff(repo, hostAction)
	switch {
	case err != nil:
		return nil, err
	case len(off) > 0:
		return s.not(Off, nil, "%s is off, so no agreement of the delegate's counts", strings.Join(off, " and ")), nil
	case asked == nil:
		return s.not(NotAsked, nil, "nobody asked the delegate for the acceptance of %s on a thread", it.ID), nil
	case d == nil:
		return s.not(Undecided, nil, "the delegate has not decided %s yet", asked.ID), nil
	}
	switch {
	case d.Entry.Decision.Accepts == nil:
		s.not(Declined, nil, "the delegate's newest decision, of %s on %s, does not agree to the acceptance, and ends any agreement before it", s.At, s.Thread)
	case d.Answered != nil:
		s.not(Fell, nil, "the operator (%s) wrote on %s at %s, after the agreement of %s, which ends it", d.Answered.Author, s.Thread, d.Answered.At, s.At)
	default:
		c, err := readChanges(r, repo, commit)
		if err != nil {
			return nil, err
		}
		left, err := fingerprints(r, repo.MainRoot, c.commit, s.unchangedIn(c))
		if err != nil {
			return nil, err
		}
		s.judge(c, left)
	}
	// A request opened since, which the delegate has still to decide, is what
	// the orchestrator waits for.
	if !s.Stands() && asked.ID != s.Thread && asked.Open() {
		if newer, err := asked.AcceptanceDecision(repo); err != nil {
			return nil, err
		} else if newer == nil {
			return (&Standing{Story: it.ID, Thread: asked.ID}).not(Undecided, nil, "the delegate has not decided %s yet, and what it decided on %s does not stand: %s", asked.ID, s.Thread, s.Why), nil
		}
	}
	return s, nil
}

// unchangedIn are the paths of the files agreed to that c does not change.
func (s *Standing) unchangedIn(c *changes) []string {
	var out []string
	for _, f := range s.Files {
		if !slices.ContainsFunc(c.guarded, func(is threads.AgreedFile) bool { return is.Path == f.Path }) {
			out = append(out, f.Path)
		}
	}
	return out
}

// judge compares what was agreed to with what the commit that is to land
// changes, and with left, the files agreed to that it does not change, as it
// has them, and names each file the agreement falls over.
func (s *Standing) judge(c *changes, left []threads.AgreedFile) {
	s.WorkflowFile = c.workflowFile
	var over, why []string
	fall := func(path, how string) {
		over, why = append(over, path), append(why, names(path)+" "+how)
	}
	for _, is := range c.guarded {
		i := slices.IndexFunc(s.Files, func(f threads.AgreedFile) bool { return f.Path == is.Path })
		switch {
		case i < 0:
			fall(is.Path, "is changed too, and was not among them")
		case s.Files[i] == is:
		case is.Deleted:
			fall(is.Path, "is gone")
		case s.Files[i].Deleted:
			fall(is.Path, "was deleted then, and is there now")
		case s.Files[i].Blob != is.Blob:
			fall(is.Path, "has other content")
		default:
			fall(is.Path, "has another mode")
		}
	}
	for _, is := range left {
		if !slices.Contains(s.Files, is) {
			fall(is.Path, "is changed no more, and is not as it was agreed to")
		}
	}
	// Nothing else holds a story that changes the role file, which no harness
	// protects, and an agreement is refused on one.
	for _, p := range c.defining {
		if !slices.Contains(over, p) {
			fall(p, "defines the delegate, whose change only the operator accepts")
		}
	}
	if len(over) > 0 {
		s.not(Fell, over, "the agreement of %s on %s was to the protected files as commit %s has them, and at commit %s %s", s.At, s.Thread, s.Commit, c.commit, strings.Join(why, "; "))
		return
	}
	s.State = Stands
}

// Request says what became of the request on th: no decision, one that agrees
// to nothing, or an agreement that stands for the head of the story's branch,
// or fell, and why. hostAction is as in Of.
func Request(r execx.Runner, repo *workitem.Repo, th *threads.Thread, hostAction bool) (*Standing, error) {
	s, err := request(r, repo, th, hostAction)
	if err != nil {
		return nil, fmt.Errorf("cannot tell what became of the request on %s: %w", th.ID, err)
	}
	return s, nil
}

func request(r execx.Runner, repo *workitem.Repo, th *threads.Thread, hostAction bool) (*Standing, error) {
	if !th.AsksAcceptance {
		return nil, errors.New("it asks for no acceptance")
	}
	it, err := repo.Get(threads.StoryOf(repo, th))
	if err != nil {
		return nil, err
	}
	d, err := th.AcceptanceDecision(repo)
	if err != nil {
		return nil, err
	}
	s := &Standing{Story: it.ID, Thread: th.ID}
	if d != nil {
		s.take(d)
	}
	switch {
	case it.Closed() || it.Archived: // and its branch may be gone
		return s.not(Ended, nil, "%s is %s, so nothing is left to accept", it.ID, it.Status), nil
	case d == nil:
		return s.not(Undecided, nil, "the delegate has not decided it yet"), nil
	case d.Entry.Decision.Accepts == nil:
		return s.not(Declined, nil, "the delegate's decision of %s does not agree to the acceptance", s.At), nil
	}
	head, err := headOf(r, repo, it.ID)
	if err != nil {
		return nil, err
	}
	of, err := standing(r, repo, it.ID, head, hostAction)
	if err != nil {
		return nil, err
	}
	if of.State == Off || of.Thread == th.ID {
		s.State, s.Why, s.Over = of.State, of.Why, of.Over
		return s, nil
	}
	return s.not(Fell, nil, "%s was asked about again on %s, and what was decided here does not stand", it.ID, of.Thread), nil
}

// names writes paths for a sentence, one that a reader could misread in
// quotes.
func names(paths ...string) string {
	out := make([]string, len(paths))
	for i, p := range paths {
		if out[i] = strconv.Quote(p); out[i] == `"`+p+`"` && !strings.ContainsAny(p, " ,;`") {
			out[i] = p
		}
	}
	return strings.Join(out, ", ")
}
