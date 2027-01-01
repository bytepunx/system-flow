package threads

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// A thread can ask for the acceptance of a story whose branch changes a
// protected path, and a decision on it can agree, for those files as the
// delegate read them (ADR-0433 §7). This file holds the request's mark, the
// agreement's data, and its words. It reads no git: the package agreement
// judges the branch, opens the request, and says whether an agreement stands.

// AcceptanceClass is the class of each decision on a request for an
// acceptance, which flai sets itself.
const AcceptanceClass = "protected_paths"

// The paragraphs of an agreement, which follow the choice.
const (
	acceptsCommitName = "Accepts commit:"
	acceptsFilesName  = "Accepts files:"
)

// Agreement is what a decision agrees to the acceptance of: the protected
// files the story's branch changes, as they are at the commit the delegate
// read.
type Agreement struct {
	// Commit is the full hash of the commit read.
	Commit string `json:"commit"`
	// Files are the protected files the branch changes there, sorted by path,
	// a renamed one under both names.
	Files []AgreedFile `json:"files"`
}

// AgreedFile is one protected file and the fingerprint of its content: git's
// mode and hash of it, or that it is deleted.
type AgreedFile struct {
	Path    string `json:"path"`
	Mode    string `json:"mode,omitempty"`
	Blob    string `json:"blob,omitempty"`
	Deleted bool   `json:"deleted,omitempty"`
}

var (
	// gitHash is the full hash of a git object, in SHA-1 or SHA-256.
	gitHash = regexp.MustCompile(`^([0-9a-f]{40}|[0-9a-f]{64})$`)
	gitMode = regexp.MustCompile(`^[0-7]{6}$`)
	// agreedLine is a file's line of the entry, as AgreedFile.line writes it.
	agreedLine = regexp.MustCompile("^- `(?:(deleted)|([0-7]{6}) ([0-9a-f]+)) (\".+\")`$")
)

// line is the file's line of the entry: its fingerprint and its path, quoted
// as a Go string is, in code marks. A path can hold any byte but NUL, so a
// line break, a byte that is no text, and a backtick are written as escapes,
// and no path can end its line or the code marks.
func (f AgreedFile) line() string {
	print := f.Mode + " " + f.Blob
	if f.Deleted {
		print = "deleted"
	}
	return "- `" + print + " " + strings.ReplaceAll(strconv.Quote(f.Path), "`", `\x60`) + "`"
}

// valid reports whether the agreement is one an entry can hold: full hashes,
// and at least one file, each once and in the order of their paths.
func (a Agreement) valid() bool {
	if !gitHash.MatchString(a.Commit) || len(a.Files) == 0 {
		return false
	}
	for i, f := range a.Files {
		switch {
		case f.Path == "" || i > 0 && f.Path <= a.Files[i-1].Path:
			return false
		case f.Deleted && f.Mode+f.Blob != "":
			return false
		case !f.Deleted && (!gitMode.MatchString(f.Mode) || !gitHash.MatchString(f.Blob)):
			return false
		}
	}
	return true
}

// filesText is the value of the files' paragraph.
func (a Agreement) filesText() string {
	lines := make([]string, len(a.Files))
	for i, f := range a.Files {
		lines[i] = f.line()
	}
	return strings.Join(lines, "\n")
}

// agreementText is the agreement's paragraphs, none for nil. readAgreement
// reads them back.
func agreementText(a *Agreement) []string {
	if a == nil {
		return nil
	}
	return []string{acceptsCommitName + " " + a.Commit, acceptsFilesName + "\n\n" + a.filesText()}
}

// readAgreement reads the agreement from a decision's fields, nil when it
// gives none. It answers false when its paragraphs are not, to the letter, as
// agreementText writes them.
func readAgreement(fields map[string]string) (*Agreement, bool) {
	commit, hasCommit := fields[acceptsCommitName]
	files, hasFiles := fields[acceptsFilesName]
	if !hasCommit && !hasFiles {
		return nil, true
	}
	a := Agreement{Commit: commit}
	for _, line := range strings.Split(files, "\n") {
		m := agreedLine.FindStringSubmatch(line)
		if m == nil {
			return nil, false
		}
		path, err := strconv.Unquote(m[4])
		if err != nil {
			return nil, false
		}
		a.Files = append(a.Files, AgreedFile{Path: path, Mode: m[2], Blob: m[3], Deleted: m[1] != ""})
	}
	if !a.valid() || a.filesText() != files {
		return nil, false
	}
	return &a, true
}

// acceptFits refuses a form of decision that a request for an acceptance does
// not take, and an agreement on any other thread. To agree at a commit is the
// one way to say yes there. An answer says no, or what is to be done first. It
// quotes nothing of opt, which nothing has looked for a secret in yet.
func acceptFits(r *workitem.Repo, th *Thread, opt DecideOptions) error {
	if !th.AsksAcceptance {
		return fmt.Errorf("%s does not ask for the acceptance of a story, so there is nothing on it to agree to: decide it in the form its question takes", th.ID)
	}
	asks := fmt.Sprintf("%s asks for the acceptance of %s", th.ID, orDefault(StoryOf(r, th), "no story"))
	const how = "agree to it at the commit you read, or give an answer that says what is to be done first"
	switch {
	case opt.Confirm:
		return fmt.Errorf("%s, and a confirmed recommendation would read as an agreement and agree to nothing: %s", asks, how)
	case opt.Permission != "" || len(opt.Waive) > 0:
		return fmt.Errorf("%s, so there is no write on it to allow or deny and no criterion to waive: %s", asks, how)
	case opt.Accept != nil && strings.TrimSpace(opt.Answer) != "":
		return fmt.Errorf("%s, and a decision takes one form: %s, and not both", asks, how)
	case opt.Accept == nil && strings.TrimSpace(opt.Answer) == "":
		return fmt.Errorf("%s, and the decision has no choice: %s", asks, how)
	}
	return nil
}

// takeAgreement gives the decision the agreement a and the words of its
// choice.
func (d *Decision) takeAgreement(r *workitem.Repo, th *Thread, a Agreement) error {
	story := StoryOf(r, th)
	if story == "" {
		return fmt.Errorf("which story %s asks the acceptance of cannot be told: %s", th.ID, leaveIt)
	}
	a.Files = slices.Clone(a.Files)
	slices.SortFunc(a.Files, func(x, y AgreedFile) int { return strings.Compare(x.Path, y.Path) })
	if !a.valid() {
		return fmt.Errorf("the agreement on %s does not give one full commit hash and each protected file once with its fingerprint, so flai does not write it", th.ID)
	}
	d.Accepts = &a
	d.Choice = fmt.Sprintf("agreed to the acceptance of %s, for the protected files named below as they are at that commit.", story)
	return nil
}

// RequestStory is the story a request by author for an acceptance, opened on
// on, would be about, or why it may not be opened: only the orchestrator asks,
// for a story that waits where the orchestrator accepts it, and with no such
// request on it that is not resolved. What the branch changes is for the
// package agreement to judge.
func RequestStory(r *workitem.Repo, on, author string) (*workitem.Item, error) {
	anchor, err := ResolveAnchor(r, on, "")
	if err != nil {
		return nil, err
	}
	if err := finished(r, anchor); err != nil {
		return nil, err
	}
	return requestOn(r, anchor, author)
}

func requestOn(r *workitem.Repo, anchor Anchor, author string) (*workitem.Item, error) {
	if !workitem.IsOrchestrator(author) {
		return nil, fmt.Errorf("only the orchestrator asks the delegate for the acceptance of a story that changes a protected path, and %s is not the orchestrator: ask the operator on a thread without the mark", author)
	}
	if workitem.TypeOfID(workitem.CanonicalID(anchor.Item)) != workitem.Story {
		return nil, fmt.Errorf("only a story's acceptance is asked for, and %s is not a story: open the thread on the story", orDefault(anchor.Item, anchor.Path))
	}
	it, err := r.Get(anchor.Item)
	if err != nil {
		return nil, err
	}
	// Where the orchestrator's acceptance takes a story, which is not the
	// validating lane: flai serve lands it from there.
	if flow := r.Flow(); !flow.WaitsBeforeLane(it.Type, it.Status) {
		return nil, fmt.Errorf("%s is %s, and the orchestrator accepts a story from %s: ask once it waits there", it.ID, it.Status, strings.Join(flow.BeforeLane(it.Type), " or "))
	}
	open, err := Unresolved(r, it.ID)
	if err != nil {
		return nil, err
	}
	for _, th := range open {
		if th.AsksAcceptance {
			return nil, fmt.Errorf("%s asks for the acceptance of %s already and is not resolved: wait for the decision on it or reply on it, or resolve it before you ask again", th.ID, it.ID)
		}
	}
	return it, nil
}

// asksAcceptance refuses a thread opt opens on anchor with the mark of a
// request for an acceptance, where it may not have it. Without the mark it
// refuses nothing.
func asksAcceptance(r *workitem.Repo, anchor Anchor, opt NewOptions) error {
	if !opt.AskAcceptance {
		return nil
	}
	switch {
	case len(opt.AskWaiver) > 0:
		return errors.New("a thread asks for an acceptance or for a waiver, and not for both: open one for each")
	case opt.NeedsCredential:
		return errors.New("a request for an acceptance needs no credential: give one of the two, and ask for the credential on a thread of its own")
	case opt.OperatorOnly:
		return errors.New("a request for an acceptance is the delegate's to decide, and a mark for the operator alone would say that it is not: leave out one of the two")
	case permissionTitle.MatchString(opt.Title):
		return errors.New("the title reads as a permission prompt's, which is allowed or denied and agrees to no acceptance: give the thread another title")
	}
	_, err := requestOn(r, anchor, opt.Author)
	return err
}

// AcceptanceDecision is a decision of the delegate's on a request for an
// acceptance. It agrees when its Entry.Decision.Accepts is not nil.
type AcceptanceDecision struct {
	Thread string
	Entry  Entry
	// Answered is the operator's first entry on the thread after the decision,
	// which ends an agreement, or nil. A resolve is none, whoever wrote it.
	Answered *Entry
}

// AcceptanceDecision is the newest decision on the thread, or nil. Only an
// entry flai wrote as a decision is one. An entry with the mark that does not
// read as one is an error, since what it decided cannot be told.
func (th *Thread) AcceptanceDecision(r *workitem.Repo) (*AcceptanceDecision, error) {
	es, story := th.Entries(), StoryOf(r, th)
	headings := entryHeading.FindAllStringSubmatch(th.Body, -1)
	for i := len(es) - 1; i >= 0; i-- {
		if headings[i][2] != Delegate+decisionMark {
			continue
		}
		if es[i].Decision == nil {
			return nil, fmt.Errorf("the decision of %s on %s does not read as flai writes one, so what it decided cannot be told", es[i].At, th.ID)
		}
		d := &AcceptanceDecision{Thread: th.ID, Entry: es[i]}
		// The order in the file is the order they were written in, within one
		// second too.
		for j := i + 1; j < len(es); j++ {
			if OperatorName(r, story, es[j].Author) && !th.onlyResolves(es, j) {
				d.Answered = &es[j]
				break
			}
		}
		return d, nil
	}
	return nil, nil
}

// onlyResolves reports whether es[i] is a resolve and nothing more. An answer
// its author wrote in the same second joins the entry and opens the thread
// again. A resolve's reason can have more than one paragraph too, which looks
// the same, so such an entry is a resolve alone only while the thread is
// resolved by it.
func (th *Thread) onlyResolves(es []Entry, i int) bool {
	return Resolves(es[i]) && (!strings.Contains(es[i].Text, "\n\n") || i == len(es)-1 && !th.Open())
}

// NewestAcceptanceDecision reads the threads that ask for the acceptance of
// story, resolved ones too: the newest such thread, nil when nobody asked, and
// the newest decision on any of them, nil when there is none. Of two decisions
// in one second, one that does not agree counts as the newer. A thread that
// cannot be read is an error, as it may be one of them.
func NewestAcceptanceDecision(r *workitem.Repo, story string) (*Thread, *AcceptanceDecision, error) {
	all, err := List(r)
	if err != nil {
		return nil, nil, err
	}
	var asked *Thread
	var newest *AcceptanceDecision
	for _, th := range all {
		if !th.AsksAcceptance || workitem.CanonicalID(StoryOf(r, th)) != workitem.CanonicalID(story) {
			continue
		}
		asked = th
		d, err := th.AcceptanceDecision(r)
		if err != nil {
			return nil, nil, err
		}
		if d != nil && (newest == nil || d.Entry.At > newest.Entry.At || d.Entry.At == newest.Entry.At && newest.Entry.Decision.Accepts != nil) {
			newest = d
		}
	}
	return asked, newest, nil
}
