// Package overrule carries out the operator's overrule of a decision of the
// delegate's, by the state of the work (ADR-0433 § 10). Reader.Would says what
// an overrule would do now and what flai cannot undo, which the ledger's card
// and a dry run show, and Overrule does just that: the entry on the thread,
// the preference the operator gave, a draft story, and the end of the waivers
// the decision gave. It starts no agent and moves no story, which flai serve
// does on the thread. Who may call it is the caller's to judge.
package overrule

import (
	"errors"
	"fmt"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/docedit"
	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/itemedit"
	"github.com/bytepunx/system-flow/flai/internal/itemnew"
	"github.com/bytepunx/system-flow/flai/internal/preferences"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workflow"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// Effects is what an overrule of a thread's newest decision does now, beside
// the entry it writes there, and what flai cannot undo.
type Effects struct {
	Thread string `json:"thread"`
	// Decision is the time of the decision it is about.
	Decision string `json:"decision"`
	// Standing is how the item the thread is on stands, and Item is that
	// item, empty for none.
	Standing threads.Standing `json:"standing"`
	Item     string           `json:"item,omitempty"`
	// Work is the epic or story the item is or belongs to, or a cancelled task
	// of an open story, and State the state it is in.
	Work  string `json:"work,omitempty"`
	State string `json:"state,omitempty"`
	// Reopens is whether the thread is open afterwards. On a finished item it
	// stays resolved.
	Reopens bool `json:"reopens"`
	// Starts is the agent that flai serve starts again for it, by the name it
	// writes as, empty for none. On a story blocked by hand it starts once the
	// block is lifted.
	Starts string `json:"starts,omitempty"`
	// SendsBack is whether flai serve sends the story back to its agent.
	SendsBack bool `json:"sends_back"`
	// Drafts is the nature of the draft story it makes, empty for none.
	Drafts string `json:"drafts,omitempty"`
	// Waivers are the waivers it takes back.
	Waivers []Waived `json:"waivers,omitempty"`
	// Allowed is the write the decision allowed, nil when it allowed none.
	Allowed *Allowed `json:"allowed,omitempty"`
	// EndsAgreement is the story whose acceptance the decision agreed to, when
	// that agreement ends, empty otherwise.
	EndsAgreement string `json:"ends_agreement,omitempty"`
	// Does says all of that in sentences, and CannotUndo what stays done.
	Does       []string `json:"does"`
	CannotUndo []string `json:"cannot_undo"`
}

// Waived is a criterion whose waiver an overrule takes back.
type Waived struct {
	// N is its number, as flai criteria list shows it.
	N         int    `json:"n"`
	Criterion string `json:"criterion"`
	// Ticked is whether it was ticked since, so that it holds nothing.
	Ticked bool `json:"ticked"`
}

// Allowed is a write that a decision let through.
type Allowed struct {
	// Path is the file, from the worktree's root, empty when the thread does
	// not tell it for sure.
	Path string `json:"path,omitempty"`
	// Commits are the story's that changed it since the decision, newest first.
	Commits []Commit `json:"commits"`
	// Error is why they cannot be told.
	Error string `json:"error,omitempty"`
}

// Commit is a commit of a story's.
type Commit struct {
	Hash string `json:"hash"`
	// At is when it was written, which a rebase keeps.
	At      time.Time `json:"at"`
	Subject string    `json:"subject"`
	// Paths are the files it changed, from the repository's root, a renamed
	// one under both names.
	Paths []string `json:"paths"`
}

// Reader says what overrules would do, from one read of the items and at most
// one of each story's commits. It is not for use by several goroutines.
type Reader struct {
	git     execx.Runner
	repo    *workitem.Repo
	items   []*workitem.Item
	byID    map[string]*workitem.Item
	commits map[string]storyCommits
}

type storyCommits struct {
	list []Commit
	err  error
}

// NewReader is a Reader over items, every item of repo with the archived ones,
// as repo.List(true) answers them.
func NewReader(r execx.Runner, repo *workitem.Repo, items []*workitem.Item) *Reader {
	return &Reader{git: r, repo: repo, items: items, byID: threads.ByID(items), commits: map[string]storyCommits{}}
}

// Would says what an overrule of the newest decision on th would do now. It
// writes nothing. at is the time of the decision the caller means, empty for
// the newest. It refuses a thread with no decision, a decision that is not its
// newest, and one that is overruled already.
func (rd *Reader) Would(th *threads.Thread, at string) (*Effects, error) {
	ds := th.Decisions()
	if len(ds) == 0 {
		return nil, fmt.Errorf("%s has no decision of the delegate's to overrule", th.ID)
	}
	d := ds[len(ds)-1]
	if at != "" && at != d.Entry.At {
		return nil, fmt.Errorf("the newest decision on %s is of %s, and not of %s: only the newest can be overruled", th.ID, d.Entry.At, at)
	}
	if d.OverruledBy != nil {
		return nil, fmt.Errorf("%s overruled the decision of %s on %s at %s already", d.OverruledBy.Author, d.Entry.At, th.ID, d.OverruledBy.At)
	}
	return rd.effects(th, ds), nil
}

// effects is what an overrule of the last of ds, the decisions on th, does.
func (rd *Reader) effects(th *threads.Thread, ds []threads.Decided) *Effects {
	d := ds[len(ds)-1].Entry
	on, it := threads.StandingOf(rd.repo, rd.byID, th)
	e := &Effects{Thread: th.ID, Decision: d.At, Standing: on, Reopens: !on.Finished(), CannotUndo: []string{}}
	if it != nil {
		work := rd.workOf(it)
		if on.Finished() && !work.Closed() && !work.Archived {
			work = it // a task cancelled under an open story
		}
		e.Item, e.Work, e.State = it.ID, work.ID, work.Status
	}
	e.onThread(th)
	switch on {
	case threads.OnOpenItem:
		rd.onOpenWork(e, th)
	case threads.OnNoItem:
		e.Drafts = "improvement"
		rd.starts(e, th)
		e.does("A draft story is made for the change the overrule needs.")
	case threads.OnDoneItem:
		e.Drafts = "remediation"
		e.does("A draft remediation story is made, which quotes the decision and the overrule.")
	case threads.OnCancelledItem:
		e.does("Nothing else follows, since no work stands on the decision.")
	}
	if on != threads.OnCancelledItem {
		rd.onForm(e, th, ds)
	}
	e.onAct(rd.repo, th, d.Decision)
	return e
}

func (e *Effects) does(format string, args ...any) {
	e.Does = append(e.Does, fmt.Sprintf(format, args...))
}

// onThread says what the thread becomes, and why.
func (e *Effects) onThread(th *threads.Thread) {
	switch {
	case e.Standing.Finished():
		e.does("%s is %s, so the overrule is written on %s, which stays resolved.", e.Work, e.Standing, th.ID)
	case th.Open():
		e.does("The overrule is written on %s, which is answered by it.", th.ID)
	default:
		e.does("The overrule is written on %s, which it opens again.", th.ID)
	}
}

// starts names the agent that flai serve starts for the overrule, and says what
// holds it.
func (rd *Reader) starts(e *Effects, th *threads.Thread) {
	owner := threads.OwnerOf(rd.repo, th)
	e.Starts = owner.Name
	story := rd.byID[workitem.CanonicalID(owner.Story)]
	switch {
	case e.Starts == "":
	case owner.Kind == threads.OwnerStory && story != nil && story.BlockedByHand():
		e.does("%s is blocked, so flai serve starts %s again only once you lift the block: flai unblock %s. An agent that runs finds the overrule in its inbox.", story.ID, e.Starts, story.ID)
	default:
		e.does("flai serve starts %s again, unless it runs and finds the overrule in its inbox.", e.Starts)
	}
}

// onOpenWork adds what flai serve does for an overrule on work that is not
// finished.
func (rd *Reader) onOpenWork(e *Effects, th *threads.Thread) {
	rd.starts(e, th)
	work := rd.byID[workitem.CanonicalID(e.Work)]
	if work.Type != workitem.Story || rd.repo.Flow().Kind(work.Status) != workflow.KindWaiting {
		return
	}
	if work.IsBlocked() {
		e.does("%s is in %s and blocked, and flai serve sends no blocked story back by itself.", work.ID, work.Status)
		return
	}
	e.SendsBack = true
	e.does("%s is in %s, and flai serve sends it back to its agent.", work.ID, work.Status)
}

// onForm adds what follows from what the decision took effect on by itself: a
// waiver, a write, or an acceptance.
func (rd *Reader) onForm(e *Effects, th *threads.Thread, ds []threads.Decided) {
	d := ds[len(ds)-1].Entry
	open := e.Standing == threads.OnOpenItem
	switch {
	case len(d.Decision.Waives) > 0 && !open:
		e.does("The waivers it gave stay as they are, since the work is not open.")
	case len(d.Decision.Waives) > 0:
		if e.Waivers = given(rd.storyOf(th), th, ds); len(e.Waivers) == 0 {
			e.does("None of the waivers it gave is left to take back.")
			return
		}
		e.does("The waivers it gave are taken back, of %s of %s.", criteria(e.Waivers), e.Work)
	case d.Decision.Permission == threads.PermissionAllow:
		e.Allowed = rd.allowed(th, d)
		e.does("%s", e.Allowed.sentence(e.Work, open))
	case d.Decision.Accepts != nil && open:
		e.EndsAgreement = e.Work
		e.does("The agreement to the acceptance of %s ends, so it lands only once the operator accepts it or the delegate agrees again.", e.Work)
	}
}

// onAct adds what was done outside the repository on the word of the decision,
// which nothing here undoes.
func (e *Effects) onAct(repo *workitem.Repo, th *threads.Thread, d *threads.Decision) {
	if slices.Contains(d.Classes, "outside") {
		e.CannotUndo = append(e.CannotUndo, "flai cannot undo what was done outside the repository on this decision, such as a message sent or a package published.")
	}
	if d.Act == "" {
		return
	}
	if th.WaitingAct(repo) != nil {
		e.does("The act it left to the operator no longer waits for them.")
		return
	}
	e.CannotUndo = append(e.CannotUndo, "flai cannot undo the act the decision left to the operator, where they carried it out: "+oneLine(d.Act))
}

// workOf is the epic or story it is or belongs to, and it itself for a task
// whose story is gone.
func (rd *Reader) workOf(it *workitem.Item) *workitem.Item {
	if it.Type == workitem.Task {
		if story := rd.byID[workitem.CanonicalID(it.Parent)]; story != nil {
			return story
		}
	}
	return it
}

// storyOf is the story th is about, nil for none.
func (rd *Reader) storyOf(th *threads.Thread) *workitem.Item {
	return rd.byID[workitem.CanonicalID(threads.StoryOf(rd.repo, th))]
}

// given are the waivers of story that the last of ds, the decisions on th,
// gave and that are still there. A waiver is written just before its decision,
// or long before it when the thread's write failed then, so it is this
// decision's when it came after the decision before. An older one is, too, when
// this decision waived the same criterion again for the same reason, which
// leaves the waiver as it was. One whose criterion was reworded ended then.
func given(story *workitem.Item, th *threads.Thread, ds []threads.Decided) []Waived {
	if story == nil {
		return nil
	}
	d, before := ds[len(ds)-1].Entry, ""
	if len(ds) > 1 {
		before = ds[len(ds)-2].Entry.At
	}
	var out []Waived
	for _, b := range workitem.Boxes(story.Body) {
		w := workitem.WaiverOf(story.Waivers, b.Text)
		if w == nil || w.By != threads.Delegate || w.Thread != th.ID || w.At > d.At {
			continue
		}
		if w.At > before || w.Reason == d.Decision.Reason && slices.Contains(d.Decision.Waives, b.N) {
			out = append(out, Waived{N: b.N, Criterion: b.Text, Ticked: b.Ticked})
		}
	}
	return out
}

// criteria names waived criteria by their numbers.
func criteria(ws []Waived) string {
	ns := make([]string, len(ws))
	for i, w := range ws {
		ns[i] = strconv.Itoa(w.N)
	}
	if len(ns) == 1 {
		return "criterion " + ns[0]
	}
	return "criteria " + strings.Join(ns[:len(ns)-1], ", ") + " and " + ns[len(ns)-1]
}

// allowed is the write that the decision d on th let through.
func (rd *Reader) allowed(th *threads.Thread, d threads.Entry) *Allowed {
	a := &Allowed{Path: promptPath(th), Commits: []Commit{}}
	if a.Path == "" {
		a.Error = "which file it is cannot be told for sure from the thread"
		return a
	}
	all, err := rd.Commits(threads.StoryOf(rd.repo, th))
	if err != nil {
		a.Error = oneLine(err.Error())
		return a
	}
	since, err := time.Parse(workitem.TimeFormat, d.At)
	if err != nil {
		a.Error = "the decision has no readable time"
		return a
	}
	for _, c := range all {
		if !c.At.Before(since) && slices.Contains(c.Paths, a.Path) {
			a.Commits = append(a.Commits, c)
		}
	}
	return a
}

// promptPath is the file a permission prompt asks to write, which its title
// and its first entry both name, or "" when they do not agree, as for a name
// that the title shortens.
func promptPath(th *threads.Thread) string {
	es := th.Entries()
	_, rest, asks := strings.Cut(th.Title, " ")
	tool, file, named := strings.Cut(rest, " ")
	file, whole := strings.CutSuffix(file, "?")
	if len(es) == 0 || !asks || !named || !whole || !strings.HasPrefix(es[0].Text, fmt.Sprintf("%s asks to %s `%s` in ", es[0].Author, tool, file)) {
		return ""
	}
	return path.Clean(file)
}

// sentence says which file the write changed and where the change is, for the
// story, whose worktree may hold it while it is open.
func (a *Allowed) sentence(story string, open bool) string {
	if a.Path == "" {
		return "The write it allowed is named on the thread, and " + a.Error + "."
	}
	wrote := fmt.Sprintf("It allowed a write of `%s`", a.Path)
	switch {
	case a.Error != "":
		return wrote + ", and which commits changed the file since cannot be read: look for the change yourself."
	case len(a.Commits) == 0 && open:
		return fmt.Sprintf("%s. No commit of %s has changed the file since, so the worktree may hold the change.", wrote, story)
	case len(a.Commits) == 0:
		return fmt.Sprintf("%s. No commit of %s has changed the file since.", wrote, story)
	}
	hashes := make([]string, len(a.Commits))
	for i, c := range a.Commits {
		hashes[i] = "`" + c.short() + "`"
	}
	return fmt.Sprintf("%s. Commits of %s have changed the file since, newest first: %s.", wrote, story, strings.Join(hashes, ", "))
}

func (c Commit) short() string { return c.Hash[:min(len(c.Hash), 10)] }

// Commits are the commits of story, newest first: those of its branch that
// main lacks, and for a finished story those on main that name it. They are
// read from git once.
func (rd *Reader) Commits(story string) ([]Commit, error) {
	id := workitem.CanonicalID(story)
	kept, ok := rd.commits[id]
	if !ok {
		kept.list, kept.err = rd.readCommits(id)
		rd.commits[id] = kept
	}
	return kept.list, kept.err
}

func (rd *Reader) readCommits(id string) ([]Commit, error) {
	it := rd.byID[id]
	if it == nil {
		return nil, fmt.Errorf("the commits of %q cannot be read: there is no such story", id)
	}
	args := []string{"log", "--no-merges", "--no-renames", "--name-only", "-z", "--format=%x01%H%x02%aI%x02%s"}
	if it.Closed() || it.Archived {
		args = append(args, "--fixed-strings", "--grep=["+it.ID+"]", "HEAD")
	} else {
		// As a pattern, its last digit in brackets, a branch that is not there
		// gives no commits and no error.
		branch, last := storygit.Branch(it.ID[:len(it.ID)-1]), it.ID[len(it.ID)-1:]
		args = append(args, "--branches="+branch+"["+last+"]", "--not", "HEAD")
	}
	out, err := rd.git.Run(mainRoot(rd.repo), "git", args...)
	if err != nil {
		return nil, fmt.Errorf("the commits of %s cannot be read: %w", it.ID, err)
	}
	return parseLog(out)
}

// parseLog reads what git log wrote in the format of readCommits. What is
// before the first commit is a warning of git's.
func parseLog(out string) ([]Commit, error) {
	var list []Commit
	for _, record := range strings.Split(out, "\x01")[1:] {
		head, names := record, ""
		if i := strings.IndexAny(record, "\x00\n"); i >= 0 {
			head, names = record[:i], record[i:]
		}
		fields := strings.SplitN(head, "\x02", 3)
		if len(fields) != 3 {
			return nil, fmt.Errorf("git log answered %q", head)
		}
		at, err := time.Parse(time.RFC3339, fields[1])
		if err != nil {
			return nil, fmt.Errorf("git log answered %q: %w", head, err)
		}
		c := Commit{Hash: fields[0], At: at.UTC(), Subject: fields[2], Paths: []string{}}
		for _, name := range strings.Split(names, "\x00") {
			if name = strings.TrimPrefix(name, "\n"); name != "" {
				c.Paths = append(c.Paths, name)
			}
		}
		list = append(list, c)
	}
	return list, nil
}

func mainRoot(repo *workitem.Repo) string {
	if repo.MainRoot != "" {
		return repo.MainRoot
	}
	return repo.Root
}

func oneLine(s string) string { return strings.Join(strings.Fields(s), " ") }

// Options is how the operator overrules a decision.
type Options struct {
	// By is the operator, by one of their names for the thread.
	By string
	// Decision is the time of the decision the caller read, empty for the
	// thread's newest.
	Decision string
	// Answer is what holds in the decision's place.
	Answer string
	// Preference is a rule in one sentence to keep as the operator's stated
	// preference, empty for none.
	Preference string
	// Applies is when it applies. Empty, flai writes the classes of the
	// decision and what the thread is about.
	Applies string
}

// Result is what an overrule did.
type Result struct {
	// Did is what was done, as Check said before it, and what flai cannot undo.
	Did *Effects `json:"did"`
	// Status is the thread's.
	Status     string      `json:"thread_status,omitempty"`
	Preference *Preference `json:"preference,omitempty"`
	Draft      *Draft      `json:"draft,omitempty"`
	// Removed are the waivers that were taken back.
	Removed []Waived `json:"waivers_removed,omitempty"`
	// Changed says that the item was finished while the overrule was made,
	// empty when it was not. Did is for the state it was found in last.
	Changed string `json:"changed,omitempty"`
	// Resumed is whether the thread had the overrule already, so that this
	// call did what one before it left.
	Resumed bool `json:"resumed,omitempty"`
	// Thread is the thread as it was written, nil when it was not. Its mirror
	// in the story's narrative and its digest entry are the caller's to write,
	// as after any answer.
	Thread *threads.Thread `json:"-"`
}

// Written is what became of a file flai made for the overrule.
type Written struct {
	// Found is whether a call before this one made it.
	Found       bool   `json:"found,omitempty"`
	Committed   bool   `json:"committed"`
	Commit      string `json:"commit,omitempty"`
	CommitError string `json:"commit_error,omitempty"`
}

// Preference is the stated preference the operator gave.
type Preference struct {
	ID      string `json:"id"`
	Rule    string `json:"rule"`
	Applies string `json:"applies"`
	Written
}

// Draft is the draft story made for the change.
type Draft struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Nature string `json:"nature"`
	Path   string `json:"path"`
	Written
}

// StoppedError is an overrule of which a part was written. The same call made
// again does the rest and writes nothing twice, unless Final.
type StoppedError struct {
	Thread  string
	Written []string
	// Final is whether the same call would be refused, since the thread has the
	// overrule and only the draft story for it is missing: the item was accepted
	// in the moment the thread was written, and then the draft failed.
	Final bool
	Err   error
}

func (e *StoppedError) Error() string {
	then := "Once that is put right, make the same call again: it keeps what is written and does the rest"
	if e.Final {
		then = "The overrule stands, and a second call is refused: make the story for what has to change with flai story new"
	}
	return fmt.Sprintf("the overrule on %s stopped after it had written %s: %v. %s", e.Thread, strings.Join(e.Written, " and "), e.Err, then)
}

func (e *StoppedError) Unwrap() error { return e.Err }

// RefusedError is an overrule that the thread, its decision, or the words given
// do not allow, as against one that failed.
type RefusedError struct{ Err error }

func (e *RefusedError) Error() string { return e.Err.Error() }

func (e *RefusedError) Unwrap() error { return e.Err }

// Check refuses what Overrule would refuse, but for what only flai's check can
// say of a draft story once it is there, and answers what Overrule would do.
// It writes nothing.
func Check(r execx.Runner, repo *workitem.Repo, id string, opt Options, now time.Time) (*Effects, error) {
	repo, err := inMain(repo)
	if err != nil {
		return nil, err
	}
	j, err := judge(r, repo, id, opt, now)
	if err != nil {
		return nil, err
	}
	return j.does, nil
}

// inMain is the project in its main checkout, where the preferences, the work
// items, and the threads are written.
func inMain(repo *workitem.Repo) (*workitem.Repo, error) {
	if !repo.IsWorktree() {
		return repo, nil
	}
	return workitem.Open(repo.MainRoot)
}

// judged is an overrule that nothing refuses, and not yet written.
type judged struct {
	th   *threads.Thread
	does *Effects
	// preference is the one to add, nil for none, and kept the one a call
	// before this one added.
	preference *preferences.AddOptions
	kept       *preferences.Entry
	// draft is the story to make, nil for none, and made the one a call
	// before this one made.
	draft *workitem.NewOptions
	made  *workitem.Item
	// resumed is whether the thread has the overrule already.
	resumed bool
}

// judge refuses what an overrule may be refused for, and writes nothing.
func judge(r execx.Runner, repo *workitem.Repo, id string, opt Options, now time.Time) (*judged, error) {
	items, err := repo.List(true)
	if err != nil {
		return nil, fmt.Errorf("the items cannot be read, so nothing is overruled: %w", err)
	}
	rd := NewReader(r, repo, items)
	th, err := threads.Get(repo, id)
	if err != nil {
		return nil, err
	}
	if j := rd.rest(th, opt); j != nil {
		return j, nil
	}
	if strings.TrimSpace(opt.Preference) == "" && strings.TrimSpace(opt.Applies) != "" {
		return nil, &RefusedError{errors.New("when a preference applies is given, and no preference: give the rule too, or leave it out")}
	}
	entry := threads.OverruleOptions{By: opt.By, Decision: opt.Decision, Answer: opt.Answer}
	if _, err := threads.CheckOverrule(repo, id, entry, now); err != nil {
		return nil, &RefusedError{err}
	}
	j := &judged{th: th}
	if j.does, err = rd.Would(th, strings.TrimSpace(opt.Decision)); err != nil {
		return nil, &RefusedError{err}
	}
	d := newest(th)
	if strings.TrimSpace(opt.Preference) != "" {
		if entry.Preference, err = j.takePreference(repo, d, opt, now); err != nil {
			return nil, err
		}
	}
	draftID := ""
	if j.does.Drafts != "" {
		if draftID, err = rd.takeDraft(j, d, opt, now); err != nil {
			return nil, err
		}
	}
	entry.Notes = j.does.notes(draftID)
	if _, err := threads.CheckOverrule(repo, id, entry, now); err != nil {
		return nil, &RefusedError{err}
	}
	return j, nil
}

// newest is the newest decision on th, which has one.
func newest(th *threads.Thread) threads.Entry {
	ds := th.Decisions()
	return ds[len(ds)-1].Entry
}

// rest is what is left to do of the overrule opt that th has already, nil when
// it has another or none, or when nothing is left. The thread is written after
// the preference and the draft, so only waivers can be.
func (rd *Reader) rest(th *threads.Thread, opt Options) *judged {
	ds := th.Decisions()
	if len(ds) == 0 {
		return nil
	}
	d := ds[len(ds)-1]
	at, by := strings.TrimSpace(opt.Decision), d.OverruledBy
	if by == nil || at != "" && at != d.Entry.At || by.Author != opt.By || by.Overrule.Answer != threads.EscapeHeadings(strings.TrimSpace(opt.Answer)) {
		return nil
	}
	e := rd.effects(th, ds)
	if len(e.Waivers) == 0 {
		return nil
	}
	return &judged{th: th, does: e, resumed: true}
}

// takePreference judges the preference that opt gives, and answers the number
// it has or will have.
func (j *judged) takePreference(repo *workitem.Repo, d threads.Entry, opt Options, now time.Time) (string, error) {
	rec, err := preferences.Read(repo)
	if err != nil {
		return "", err
	}
	if e, ok := rec.Stating(opt.Preference, j.th.ID); ok && e.Since >= d.At[:len(time.DateOnly)] {
		j.kept = &e
		j.does.does("The preference is kept as %s, which the record has already.", e.ID)
		return e.ID, nil
	}
	applies := strings.TrimSpace(opt.Applies)
	if applies == "" {
		applies = fmt.Sprintf("a decision of the class %s, as on %q", strings.ReplaceAll(strings.Join(d.Decision.Classes, " and "), "_", " "), j.th.Title)
	}
	j.preference = &preferences.AddOptions{Rule: opt.Preference, Applies: applies, Threads: []string{j.th.ID}, Kind: preferences.Stated, Now: now}
	e, err := preferences.Check(repo, *j.preference)
	if err != nil {
		return "", fmt.Errorf("the preference given with the overrule on %s: %w", j.th.ID, err)
	}
	j.does.does("The preference is kept as %s, stated by the operator. It applies to: %s.", e.ID, strings.TrimRight(e.Applies, "."))
	return e.ID, nil
}

// notes are flai's own paragraphs of the entry, draft the ID of the draft
// story.
func (e *Effects) notes(draft string) []string {
	var out []string
	if e.Standing.Finished() {
		out = append(out, fmt.Sprintf("%s was %s when this was written, so this thread stays resolved.", e.Work, e.Standing))
	}
	if e.Allowed != nil {
		out = append(out, e.Allowed.sentence(e.Work, e.Standing == threads.OnOpenItem))
	}
	if len(e.Waivers) > 0 {
		out = append(out, fmt.Sprintf("The waivers that decision gave are taken back, of %s of %s: each holds the story again until it is ticked or the operator waives it.", criteria(e.Waivers), e.Work))
	}
	if e.EndsAgreement != "" {
		out = append(out, fmt.Sprintf("No agreement to the acceptance of %s stands on that decision any more.", e.EndsAgreement))
	}
	if draft != "" {
		out = append(out, fmt.Sprintf("%s is the draft story for what has to change.", draft))
	}
	return append(out, e.CannotUndo...)
}

// writeOverrule writes the entry on the thread; a test sees through it what
// follows when the item is finished meanwhile.
var writeOverrule = threads.OverruleDecision

// Overrule reverses the newest decision on thread id with the operator's
// answer, and does what Check says. Everything that can be refused is judged
// before the first write, and a refusal writes nothing. The writes are the
// preference, the draft story, the thread, which names both, and the waivers,
// which hold nothing up while the thread is open. flai's check judges a draft
// with its file there, so the preference is written once the check has kept
// it, and the draft is taken out again when the preference cannot be written.
//
// The preference and the draft are each committed alone, unless the project
// sets dashboard.autocommit: false. The thread and the waivers are not, as
// after flai thread reply and flai criteria unwaive.
//
// A write that fails after another is a *StoppedError, whose Result says what
// was written. The same call made again finds that, by the thread and the
// decision, and does the rest, unless the error is Final. An item accepted or
// cancelled meanwhile is judged again as it is then, which Changed says.
func Overrule(r execx.Runner, repo *workitem.Repo, id string, opt Options, now time.Time) (*Result, error) {
	repo, err := inMain(repo)
	if err != nil {
		return nil, err
	}
	w := &writer{r: r, repo: repo, opt: opt, now: now, res: &Result{}}
	j, err := judge(r, repo, id, opt, now)
	if err != nil {
		return nil, err
	}
	first := j.does
	for {
		if err := w.before(j); err != nil {
			return w.stopped(j, err)
		}
		on, _, err := j.th.Standing(repo)
		if err != nil {
			return w.stopped(j, err)
		}
		if on == j.does.Standing {
			break
		}
		next, err := judge(r, repo, id, opt, now)
		if err != nil {
			return w.stopped(j, err)
		}
		j = next
		w.changed(first, j.does)
	}
	if err := w.after(j); err != nil {
		return w.stopped(j, err)
	}
	return w.res, nil
}

// changed notes that the item was finished since first was judged.
func (w *writer) changed(first, now *Effects) {
	if now.Standing != first.Standing {
		w.res.Changed = fmt.Sprintf("%s was in %s when the overrule began, and is %s now.", now.Work, first.State, now.State)
	}
}

// writer writes an overrule part by part and keeps what it wrote.
type writer struct {
	r    execx.Runner
	repo *workitem.Repo
	opt  Options
	now  time.Time
	res  *Result
	// wrote names what was written, and final is whether a second call would be
	// refused, for a StoppedError.
	wrote []string
	final bool
}

// stopped is err, with what was written before it when anything was.
func (w *writer) stopped(j *judged, err error) (*Result, error) {
	if len(w.wrote) == 0 {
		return nil, err
	}
	w.res.Did = j.does
	return w.res, &StoppedError{Thread: j.th.ID, Written: w.wrote, Final: w.final, Err: err}
}

// before writes what the entry on the thread names: the preference and the
// draft story.
func (w *writer) before(j *judged) error {
	if j.kept != nil && w.res.Preference == nil {
		w.res.Preference = &Preference{ID: j.kept.ID, Rule: j.kept.Rule, Applies: j.kept.Applies, Written: Written{Found: true}}
		w.wrote = append(w.wrote, "the preference "+j.kept.ID)
	}
	if j.made != nil && w.res.Draft == nil {
		w.res.Draft = &Draft{ID: j.made.ID, Title: j.made.Title, Nature: j.made.Nature, Path: w.repo.RelToMain(j.made.Path), Written: Written{Found: true}}
		w.wrote = append(w.wrote, "the draft story "+j.made.ID)
	}
	if j.draft == nil {
		return w.addPreference(j)
	}
	res, err := itemnew.Create(w.repo, w.r, itemnew.Options{New: *j.draft, Autocommit: true, By: w.opt.By, Then: func(*workitem.Item) ([]string, error) {
		return nil, w.addPreference(j)
	}})
	if err != nil {
		return fmt.Errorf("the draft story for the overrule on %s is not made: %w", j.th.ID, err)
	}
	w.res.Draft = &Draft{ID: res.Item.ID, Title: res.Item.Title, Nature: res.Item.Nature, Path: res.Path, Written: Written{Committed: res.Committed, Commit: res.Commit, CommitError: res.CommitError}}
	w.wrote = append(w.wrote, "the draft story "+res.Item.ID)
	return nil
}

// addPreference writes the preference, if there is one to add, and commits the
// record alone.
func (w *writer) addPreference(j *judged) error {
	if j.preference == nil {
		return nil
	}
	e, err := preferences.Add(w.repo, *j.preference)
	if err != nil {
		return fmt.Errorf("the preference given with the overrule on %s is not written: %w", j.th.ID, err)
	}
	w.res.Preference = &Preference{ID: e.ID, Rule: e.Rule, Applies: e.Applies, Written: w.commit(preferences.Path(w.repo.Manifest), "docs: add the operator's preference "+e.ID)}
	w.wrote = append(w.wrote, "the preference "+e.ID)
	return nil
}

// commit commits the file at rel alone, unless the project commits nothing by
// itself. A commit that fails leaves the file written.
func (w *writer) commit(rel, message string) Written {
	if !w.repo.Manifest.Autocommit() || !storygit.InWorkTree(w.r, w.repo.Root) {
		return Written{}
	}
	for _, args := range [][]string{{"add", "--", rel}, {"commit", "--quiet", "-m", message, "--", rel}} {
		if _, err := storygit.RunPastIndexLock(w.r, w.repo.Root, args...); err != nil {
			return Written{CommitError: err.Error()}
		}
	}
	sha, err := w.r.Run(w.repo.Root, "git", "rev-parse", "--short", "HEAD")
	if err != nil {
		return Written{Committed: true, CommitError: err.Error()}
	}
	return Written{Committed: true, Commit: strings.TrimSpace(sha)}
}

// after writes the thread, and then ends the waivers.
func (w *writer) after(j *judged) error {
	w.res.Did, w.res.Resumed = j.does, j.resumed
	th := j.th
	if !j.resumed {
		entry := threads.OverruleOptions{By: w.opt.By, Decision: j.does.Decision, Answer: w.opt.Answer}
		if w.res.Preference != nil {
			entry.Preference = w.res.Preference.ID
		}
		draft := ""
		if w.res.Draft != nil {
			draft = w.res.Draft.ID
		}
		entry.Notes = j.does.notes(draft)
		var err error
		if th, err = writeOverrule(w.repo, j.th.ID, entry, w.now); err != nil {
			return err
		}
	}
	w.res.Thread, w.res.Status = th, th.Status
	w.wrote = append(w.wrote, "the entry on "+th.ID)
	if th.Status == "resolved" && j.does.Reopens {
		return w.late(th, j.does)
	}
	if len(j.does.Waivers) == 0 {
		return nil
	}
	return w.unwaive(th, j.does.Work)
}

// late makes the draft story for work that was accepted in the moment between
// the last look and the write of th, which took the overrule as a finished
// item's thread does. That entry names no draft.
func (w *writer) late(th *threads.Thread, first *Effects) error {
	w.final = true
	items, err := w.repo.List(true)
	if err != nil {
		return err
	}
	rd := NewReader(w.r, w.repo, items)
	ds := th.Decisions()
	j := &judged{th: th, does: rd.effects(th, ds)}
	w.res.Did = j.does
	w.changed(first, j.does)
	if j.does.Drafts == "" {
		return nil
	}
	if _, err := rd.takeDraft(j, ds[len(ds)-1].Entry, w.opt, w.now); err != nil {
		return err
	}
	return w.before(j)
}

// unwaive ends the waivers of story that the overruled decision on th gave, by
// their numbers as the story has them now. One that was changed while this
// looked is refused, so that no other waiver ends.
func (w *writer) unwaive(th *threads.Thread, story string) error {
	v, err := itemedit.Show(w.repo, story)
	if err != nil {
		return fmt.Errorf("%s cannot be read, so the waivers stand: %w", story, err)
	}
	it, err := w.repo.Get(story)
	if err != nil {
		return fmt.Errorf("%s cannot be read, so the waivers stand: %w", story, err)
	}
	left := given(it, th, th.Decisions())
	if len(left) == 0 {
		return nil
	}
	edit := itemedit.WaiversEdit{}
	for _, x := range left {
		edit.Unwaive = append(edit.Unwaive, x.N)
	}
	_, err = itemedit.Apply(w.repo, w.r, story, itemedit.Change{Waivers: &edit}, itemedit.Options{Hash: v.Hash, By: w.opt.By, NoCommit: true, Now: w.now})
	if _, changed := docedit.IsConflict(err); changed {
		return fmt.Errorf("%s changed meanwhile, so the waivers stand: %w", story, err)
	}
	if err != nil {
		return fmt.Errorf("the waivers of %s of %s stand: %w", criteria(left), story, err)
	}
	w.res.Removed = left
	return nil
}
