// Package itemedit changes a work item after it was created (S-0085): its
// title, nature, tags, touches, a story's or epic's topics (S-0135), a
// story's or a task's after: (S-0130, S-0176), parent, a story's draft
// flag (finalizing a draft records who did, S-0201), an epic's or story's
// cost of delay, a story's forecast (S-0199), and
// the body below its heading, in one step that is checked and committed the
// way a document save is (ADR-0023). What is the item's state stays flai's and
// is not reachable from here: ID, type, status, transitions, blocked
// intervals, owner, and dates.
//
// A title lives in several places. A retitle keeps them in step: the front
// matter, the heading, the file's name, the line in the parent's list, the
// story's narrative, and links to the old file name in other documents.
package itemedit

import (
	"cmp"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/atomicfile"
	"github.com/bytepunx/system-flow/flai/internal/check"
	"github.com/bytepunx/system-flow/flai/internal/docedit"
	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/workflow"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// Change is what to change; a nil field is left as it is.
type Change struct {
	Title   *string
	Nature  *string
	Tags    *[]string
	Touches *[]string
	// Topics replaces what a story or epic is about (S-0135); an empty list
	// removes them.
	Topics *[]string
	// After replaces what a story or a task waits for: a story's stories
	// (S-0130), a task's tasks of its own story (S-0176). An empty list
	// removes them.
	After  *[]string
	Parent *string
	Body   *string // what lies below the heading; the heading is flai's
	// Agent replaces a story's agent (S-0103) when set; ClearAgent removes it.
	Agent      *manifest.Agent
	ClearAgent bool
	// Draft makes a story a draft, or finalizes one (S-0199), which records
	// who finalized it and when (S-0201).
	Draft *bool
	// CostOfDelay changes keys of an epic's or story's cost of delay;
	// ClearCostOfDelay removes it first, so that with both the edit replaces it.
	CostOfDelay      *CostOfDelayEdit
	ClearCostOfDelay bool
	// Forecast changes keys of a story's forecast; ClearForecast removes it
	// first, so that with both the edit replaces it.
	Forecast      *ForecastEdit
	ClearForecast bool
	// Waivers waives a story's acceptance criteria or ends their waivers
	// (S-0969): the operator's alone, so only flai criteria waive and unwaive
	// set it.
	Waivers *WaiversEdit
	// Evidence records what showed ticked criteria met (S-1064, ADR-0404),
	// once the body's ticks are made, so that a tick and its evidence are one
	// checked write.
	Evidence *EvidenceEdit
}

// EvidenceEdit is the evidence of a tick, by the numbers flai criteria list
// shows; a criterion with evidence already has it replaced. Each commit is
// the caller's to resolve, with ResolveCommit or TickEvidence. A pointer to
// it keeps Change comparable.
type EvidenceEdit struct {
	Entries map[int]workitem.Evidence
}

// CostOfDelayEdit changes keys of a cost of delay: a nil key is left as it
// is, an empty one is removed, and any other is its new value. Amounts are
// numbers in the project's currency, time lost a Go duration.
type CostOfDelayEdit struct {
	RevenuePerWeek, PenaltyPerWeek, TimeLostPerCycle, Value *string
}

// ForecastEdit changes keys of a forecast as CostOfDelayEdit does: the
// duration a Go duration, the delivery a UTC timestamp, the basis a sentence.
type ForecastEdit struct {
	Duration, Delivery, Basis *string
}

// Options parameterise an edit.
type Options struct {
	Hash     string // of the file as it was read; empty skips the conflict check
	By       string // who edits, for the notification to agents
	Message  string // commit subject after the prefix; default names what changed
	Trailers []string
	NoCommit bool
	Now      time.Time

	// Role is the editor's FLAI_ROLE. With By it says whether the planner
	// edits, whose folder touch on a story needs its note (ADR-0188).
	Role string

	// RefuseTicks refuses a change of a story's body that leaves an
	// acceptance criterion ticked whose words were not ticked before it: a
	// box ticked by hand, or a ticked criterion reworded (ADR-0404 §3). A
	// tick carries evidence, which an agent gives through criteria_tick or
	// flai criteria tick. An agent's edit sets it: item_edit always, flai
	// edit when an agent runs it. The operator's edit, and the tick of
	// criteria_tick and flai criteria tick, which give Evidence with it,
	// never do. Unticking, and moving or editing around a ticked criterion
	// whose words stay, are not refused.
	RefuseTicks bool
}

// View is an item as an editor loads it.
type View struct {
	ID      string   `json:"id"`
	Type    string   `json:"type"`
	Status  string   `json:"status"`
	Title   string   `json:"title"`
	Nature  string   `json:"nature"`
	Tags    []string `json:"tags"`
	Touches []string `json:"touches"`
	Topics  []string `json:"topics"` // what a story or epic is about (S-0135)
	After   []string `json:"after"`  // what a story or task waits for (S-0130, S-0176)
	Parent  string   `json:"parent,omitempty"`
	// Agent is the story's agent, and DefaultAgent the project's, which a
	// story created now would get (S-0103).
	Agent        *manifest.Agent `json:"agent,omitempty"`
	DefaultAgent *manifest.Agent `json:"default_agent,omitempty"`
	// Draft, CostOfDelay, Forecast, and Finalized are the item's planning
	// data (S-0199, S-0201), and Currency the unit of its amounts.
	Draft       bool                  `json:"draft"`
	CostOfDelay *workitem.CostOfDelay `json:"cost_of_delay,omitempty"`
	Forecast    *workitem.Forecast    `json:"forecast,omitempty"`
	Finalized   *workitem.Finalized   `json:"finalized,omitempty"` // who finalized a story that was a draft (S-0201)
	Waivers     []workitem.Waiver     `json:"waivers,omitempty"`   // the criteria the operator waived (S-0969)
	Evidence    []workitem.Evidence   `json:"evidence,omitempty"`  // what showed each ticked criterion met (S-1064)
	Currency    string                `json:"currency"`
	Body        string                `json:"body"` // below the heading
	Path        string                `json:"path"`
	Hash        string                `json:"hash"`
	Editable    bool                  `json:"editable"`
	Reason      string                `json:"reason,omitempty"` // why not
	// Natures and Parents are what the fields may be set to.
	Natures []string `json:"natures"`
	Parents []Option `json:"parents"`
}

// Option is one value a field may take.
type Option struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

// Result is a successful edit.
type Result struct {
	ID          string          `json:"id"`
	Path        string          `json:"path"`
	Hash        string          `json:"hash"`
	Changed     []string        `json:"changed"` // title, nature, tags, topics, touches, after, agent, draft, cost_of_delay, forecast, waivers, parent, goal, criteria, notes, body, evidence
	Renamed     string          `json:"renamed_from,omitempty"`
	Files       []string        `json:"files"` // every file written or removed, relative to the checkout
	Unchanged   bool            `json:"unchanged,omitempty"`
	Committed   bool            `json:"committed"`
	Commit      string          `json:"commit,omitempty"`
	CommitError string          `json:"commit_error,omitempty"`
	Warnings    []check.Finding `json:"warnings"`
	// Followed are the walks of the epics a story left and joined with a new
	// parent (S-0200).
	Followed []*workitem.Followed `json:"followed,omitempty"`
}

// InvalidError is a change that is not allowed, whatever the repository
// holds: the caller's mistake, not a failure. A command says it as a rule, so
// that a dashboard answers 400 and not 500.
type InvalidError struct{ msg string }

func (e *InvalidError) Error() string { return e.msg }

func invalid(format string, args ...any) error {
	return &InvalidError{msg: fmt.Sprintf(format, args...)}
}

var heading = regexp.MustCompile(`(?m)\A\s*# [^\n]*\n?`)

// below returns the body without its first heading.
func below(body string) string {
	return strings.TrimLeft(heading.ReplaceAllString(body, ""), "\n")
}

func root(repo *workitem.Repo) string {
	if repo.MainRoot != "" {
		return repo.MainRoot
	}
	return repo.Root
}

func rel(repo *workitem.Repo, abs string) string {
	if r, err := filepath.Rel(root(repo), abs); err == nil {
		return filepath.ToSlash(r)
	}
	return abs
}

// editableIn says whether it may be edited, and why not: an archived item
// is not, nor one closed in flow.
func editableIn(flow workflow.Workflow, it *workitem.Item) (bool, string) {
	switch {
	case it.Archived:
		return false, it.ID + " is archived; the archive is not edited"
	case closedIn(flow, it.Status):
		return false, it.ID + " is " + it.Status + "; a closed item is not edited"
	}
	return true, ""
}

// closedIn says whether status is a state of flow of kind accepted or
// cancelled, whatever the board names it (ADR-0301).
func closedIn(flow workflow.Workflow, status string) bool {
	switch flow.Kind(status) {
	case workflow.KindAccepted, workflow.KindCancelled:
		return true
	}
	return false
}

// draftable refuses to make it a draft unless it sits in flow's initial
// state, the backlog on the baseline: a draft is a story not yet committed
// to. A change that makes no story a draft again is not its to judge.
func draftable(flow workflow.Workflow, it *workitem.Item, ch Change) error {
	if ch.Draft == nil || !*ch.Draft || it.Draft || it.Type != workitem.Story {
		return nil
	}
	initial, ok := flow.Initial()
	if st, known := flow.State(it.Status); !ok || !known || st.Name != initial.Name {
		return invalid("%s is %s; only a story in the %s is a draft", it.ID, it.Status, initial.Name)
	}
	return nil
}

// Show loads an item for an editor.
func Show(repo *workitem.Repo, id string) (*View, error) {
	it, err := repo.Get(id)
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(it.Path)
	if err != nil {
		return nil, err
	}
	v := &View{ID: it.ID, Type: it.Type, Status: it.Status, Title: it.Title, Nature: it.Nature, Tags: orEmpty(it.Tags), Touches: orEmpty(it.Touches), Topics: orEmpty(it.Topics), After: orEmpty(it.After),
		Parent: it.Parent, Agent: it.Agent, DefaultAgent: repo.Manifest.Agent, Draft: it.Draft, CostOfDelay: it.CostOfDelay, Forecast: it.Forecast, Finalized: it.Finalized, Waivers: it.Waivers, Evidence: it.Evidence,
		Currency: repo.Manifest.Planning.CurrencyCode(), Body: below(it.Body), Path: rel(repo, it.Path), Hash: docedit.Hash(string(data)), Natures: workitem.Natures, Parents: []Option{}}
	flow := repo.Flow()
	v.Editable, v.Reason = editableIn(flow, it)
	if want := parentType(it.Type); want != "" {
		items, err := repo.List(false)
		if err != nil {
			return nil, err
		}
		for _, p := range items {
			if p.Type == want && !closedIn(flow, p.Status) {
				v.Parents = append(v.Parents, Option{ID: p.ID, Title: p.Title})
			}
		}
	}
	return v, nil
}

func orEmpty(l []string) []string {
	if l == nil {
		return []string{}
	}
	return l
}

func parentType(typ string) string {
	switch typ {
	case workitem.Story:
		return workitem.Epic
	case workitem.Task:
		return workitem.Story
	}
	return ""
}

var listValue = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9 _./@+-]*$`)

// cleanTags trims, drops empties and repeats, and refuses what cannot be a
// tag: a comma would split it in the front matter, a leading dash would read
// as a flag somewhere downstream. A touch is workitem.CleanTouches's.
func cleanTags(in []string) ([]string, error) {
	out := []string{}
	seen := map[string]bool{}
	for _, v := range in {
		v = strings.TrimSuffix(strings.TrimSpace(v), "/")
		if v == "" || seen[v] {
			continue
		}
		if !listValue.MatchString(v) {
			return nil, invalid("tag %q: letters, digits, and _ . / @ + - only, not starting with a dash", v)
		}
		seen[v] = true
		out = append(out, v)
	}
	return out, nil
}

func same(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// section returns the text under a "## name" heading.
func section(body, name string) string {
	re := regexp.MustCompile(`(?ms)^## ` + regexp.QuoteMeta(name) + `[ \t]*\n(.*?)(?:^## |\z)`)
	if m := re.FindStringSubmatch(body); m != nil {
		return strings.TrimSpace(m[1])
	}
	return ""
}

// bodyChanges names the parts of the body that differ, by the sections an
// agent cares about, else "body".
func bodyChanges(before, after string) []string {
	var out []string
	for _, s := range []struct{ heading, name string }{{"Goal", "goal"}, {"Acceptance criteria", "criteria"}, {"Notes", "notes"}} {
		if section(before, s.heading) != section(after, s.heading) {
			out = append(out, s.name)
		}
	}
	strip := func(b string) string {
		for _, h := range []string{"Goal", "Acceptance criteria", "Notes"} {
			b = strings.Replace(b, section(b, h), "", 1)
		}
		return strings.Join(strings.Fields(b), " ")
	}
	if strip(before) != strip(after) {
		out = append(out, "body")
	}
	return out
}

// newTicks is the numbers, in after, of the acceptance criteria after leaves
// ticked whose words before did not leave ticked (ADR-0404 §3): a box ticked
// by hand, or a ticked criterion reworded. Words ticked twice before cover
// two ticks after, so that moving ticked criteria about ticks nothing.
func newTicks(before, after string) []int {
	was := map[string]int{}
	for _, b := range workitem.Boxes(before) {
		if b.Ticked {
			was[b.Text]++
		}
	}
	var out []int
	for _, b := range workitem.Boxes(after) {
		switch {
		case !b.Ticked:
		case was[b.Text] > 0:
			was[b.Text]--
		default:
			out = append(out, b.N)
		}
	}
	return out
}

// tickRefusal refuses an agent's edit of story id's body that ticks the
// criteria numbered ticked, by their numbers in the body the edit gave.
func tickRefusal(id string, ticked []int) error {
	ns := make([]string, len(ticked))
	for i, n := range ticked {
		ns[i] = strconv.Itoa(n)
	}
	what := "acceptance criterion " + ns[0]
	if len(ns) > 1 {
		what = "acceptance criteria " + strings.Join(ns[:len(ns)-1], ", ") + " and " + ns[len(ns)-1]
	}
	return invalid("%s: this edit of the body leaves %s ticked, whose words were not ticked before it, and a tick carries evidence (ADR-0404): "+
		"leave each unticked in the body, then tick it with criteria_tick and its evidence, or with flai criteria tick %s %s --commit <rev> --file <path> --test \"<what>\"; nothing was changed",
		id, what, id, strings.Join(ns, " "))
}

// file is one file an edit touches, with what it held before and, for a work
// item the edit saved, what the edit wrote to it.
type file struct {
	path    string
	before  []byte
	wrote   []byte
	existed bool
}

type undo struct {
	repo  *workitem.Repo
	files map[string]*file
}

func (u *undo) note(path string) {
	if _, ok := u.files[path]; ok {
		return
	}
	data, err := os.ReadFile(path)
	u.files[path] = &file{path: path, before: data, existed: err == nil}
}

// saved records what the edit wrote to it, so that restore takes out only
// that and keeps what another writer saved to it since (S-0479, I-0175).
func (u *undo) saved(it *workitem.Item) {
	if f, ok := u.files[it.Path]; ok {
		f.wrote = []byte(it.Marshal())
	}
}

// restore puts back each file as it was before the edit: a work item the
// edit saved without the edit's own change, every other file byte for byte.
func (u *undo) restore() error {
	var first error
	for _, f := range u.files {
		var err error
		if f.existed && f.wrote != nil {
			err = u.repo.Restore(f.path, f.wrote, f.before)
		} else if f.existed {
			err = atomicfile.WriteFile(f.path, f.before, 0o644)
		} else if rmErr := os.Remove(f.path); rmErr != nil && !os.IsNotExist(rmErr) {
			err = rmErr
		}
		if err != nil && first == nil {
			first = err
		}
	}
	return first
}

func (u *undo) paths(repo *workitem.Repo) []string {
	out := make([]string, 0, len(u.files))
	for p := range u.files {
		out = append(out, rel(repo, p))
	}
	sort.Strings(out)
	return out
}

// runCheck is the check Apply runs before and after it writes, the rules a
// work item write can affect (S-0598): a variable so that a test can bring
// another writer's finding between the two runs (I-0182).
var runCheck = check.RunItemWrite

// Apply makes the change. It runs the rules a work item write can affect
// before and after the write, over the same items and files
// (check.RunItemWrite, S-0598), and refuses the edit, putting every file back,
// on a new finding inside the edited item's story, the story itself or a
// task's parent, or on an error on the item's own file; a new finding outside
// the story is a warning, and one a check scoped to the story leaves out is
// neither (ADR-0197, I-0182).
func Apply(repo *workitem.Repo, r execx.Runner, id string, ch Change, opt Options) (*Result, error) {
	if opt.Now.IsZero() {
		opt.Now = time.Now()
	}
	it, err := repo.Get(id)
	if err != nil {
		return nil, err
	}
	oldData, err := os.ReadFile(it.Path)
	if err != nil {
		return nil, err
	}
	if ok, reason := editableIn(repo.Flow(), it); !ok {
		return nil, &docedit.RefusedError{Path: rel(repo, it.Path), Reason: reason}
	}
	if opt.Hash != "" && docedit.Hash(string(oldData)) != opt.Hash {
		return nil, &docedit.ConflictError{Path: rel(repo, it.Path), Current: string(oldData), Hash: docedit.Hash(string(oldData))}
	}

	// ---- validate and work out what changes ----
	var changed []string
	wasValid := it.ValidateIn(repo.Flow()) == nil
	oldTitle, oldPath := it.Title, it.Path
	if ch.Title != nil {
		t := workitem.CleanTitle(*ch.Title)
		if t == "" {
			return nil, invalid("a title is required")
		}
		if len(t) > 200 {
			return nil, invalid("a title is one line of at most 200 characters; this one has %d", len(t))
		}
		if t != it.Title {
			it.Title = t
			changed = append(changed, "title")
		}
	}
	if ch.Nature != nil && *ch.Nature != it.Nature {
		ok := false
		for _, n := range workitem.Natures {
			ok = ok || n == *ch.Nature
		}
		if !ok {
			return nil, invalid("nature %q must be one of %s", *ch.Nature, strings.Join(workitem.Natures, ", "))
		}
		it.Nature = *ch.Nature
		changed = append(changed, "nature")
	}
	if ch.Tags != nil {
		tags, err := cleanTags(*ch.Tags)
		if err != nil {
			return nil, err
		}
		if !same(tags, orEmpty(it.Tags)) {
			it.Tags = tags
			changed = append(changed, "tags")
		}
	}
	if ch.Topics != nil {
		topics, err := workitem.CleanTopics(*ch.Topics)
		if err != nil {
			return nil, invalid("%s", err)
		}
		if it.Type == workitem.Task && len(topics) > 0 {
			return nil, invalid("%s is a task; topics belong to stories and epics", it.ID)
		}
		if !same(topics, orEmpty(it.Topics)) {
			it.Topics = topics
			changed = append(changed, "topics")
		}
	}
	if ch.Touches != nil {
		if it.Type == workitem.Epic {
			return nil, invalid("%s is an epic; touches belong to stories and tasks", it.ID)
		}
		touches, err := workitem.CleanTouches(*ch.Touches)
		if err != nil {
			return nil, invalid("%s", err)
		}
		if it.Type == workitem.Task {
			// a task takes no folder touch it did not have (ADR-0188)
			if err := repo.CheckTaskTouches(it.ID, it.Touches, touches); err != nil {
				return nil, invalid("%s", err)
			}
		}
		if it.Type == workitem.Story && workitem.IsPlanner(opt.Role, opt.By) {
			// the planner's folder touch needs the story's Planning note,
			// read as the body will be after this edit (ADR-0188)
			after := it.Body
			if ch.Body != nil {
				after = *ch.Body
			}
			if err := repo.CheckStoryTouches(it.ID, after, it.Touches, touches); err != nil {
				return nil, invalid("%s", err)
			}
		}
		if !same(touches, orEmpty(it.Touches)) {
			it.Touches = touches
			if len(touches) == 0 {
				it.Touches = nil
			}
			changed = append(changed, "touches")
		}
	}
	if ch.After != nil {
		after, err := workitem.CleanAfter(it.Type, it.ID, *ch.After)
		if err != nil {
			return nil, invalid("%s: %v", it.ID, err)
		}
		if !same(after, orEmpty(it.After)) {
			it.After = after
			if len(after) == 0 {
				it.After = nil
			}
			changed = append(changed, "after")
		}
	}
	if ch.ClearAgent || ch.Agent != nil {
		if it.Type != workitem.Story {
			return nil, invalid("%s is %s; only a story carries an agent", it.ID, it.Type)
		}
		next := ch.Agent
		if ch.ClearAgent || next.IsZero() {
			next = nil
		} else if err := next.ValidateStory(); err != nil {
			return nil, invalid("%s", err)
		}
		if !it.Agent.Same(next) {
			it.Agent = next
			changed = append(changed, "agent")
		}
	}
	if err := draftable(repo.Flow(), it, ch); err != nil {
		return nil, err
	}
	planned, err := applyPlanning(it, ch, opt, repo.Manifest.Planning.CurrencyCode())
	if err != nil {
		return nil, err
	}
	if ch.Waivers != nil {
		waived, err := applyWaivers(it, *ch.Waivers, cmp.Or(opt.By, "agent"), opt.Now.UTC().Format(workitem.TimeFormat))
		if err != nil {
			return nil, err
		}
		if waived {
			planned = append(planned, "waivers")
		}
	}
	// an item that was valid stays so; one that was not is the check's to
	// judge, by what the change adds
	if len(planned) > 0 && wasValid {
		if err := it.ValidateIn(repo.Flow()); err != nil {
			return nil, invalid("%s: %v", it.ID, err)
		}
	}
	changed = append(changed, planned...)
	var newParent, formerParent *workitem.Item
	var followed []*workitem.Followed
	var skipped []string // the rules the epics' walks skipped (ADR-0427)
	if ch.Parent != nil && workitem.CanonicalID(*ch.Parent) != workitem.CanonicalID(it.Parent) {
		want := parentType(it.Type)
		if want == "" {
			return nil, invalid("%s is an epic; epics have no parent", it.ID)
		}
		p, err := repo.Get(*ch.Parent)
		if err != nil {
			return nil, err
		}
		if p.Type != want {
			return nil, invalid("%s is a %s; a %s's parent must be a %s", p.ID, p.Type, it.Type, want)
		}
		if p.Archived || closedIn(repo.Flow(), p.Status) {
			return nil, invalid("%s is %s; pick an open parent", p.ID, p.Status)
		}
		newParent = p
		if it.Parent != "" {
			if fp, err := repo.Get(it.Parent); err == nil && !fp.Archived {
				formerParent = fp
			}
		}
		former := it.Parent
		it.Parent = p.ID
		changed = append(changed, "parent")
		if it.Type == workitem.Story {
			if followed, skipped, err = followParent(repo, it, former, newParent, formerParent, opt); err != nil {
				return nil, err
			}
		}
	}
	body := below(it.Body)
	if ch.Body != nil {
		nb := strings.TrimSpace(strings.ReplaceAll(*ch.Body, "\r\n", "\n"))
		if nb == "" {
			return nil, invalid("write what the item is for: the body is empty")
		}
		if heading.MatchString(nb) && strings.HasPrefix(strings.TrimSpace(nb), "# ") {
			return nil, invalid("the body starts with a heading of its own; the item's heading is its ID and title, and flai writes it")
		}
		if opt.RefuseTicks && workitem.Carries(it.Type, "evidence") {
			if ticked := newTicks(body, nb); len(ticked) > 0 {
				return nil, tickRefusal(it.ID, ticked)
			}
		}
		if nb != strings.TrimSpace(body) {
			changed = append(changed, bodyChanges(body, nb)...)
			body = nb + "\n"
		}
	}
	if ch.Evidence != nil {
		// judged against the body as this edit leaves it, so that a box this
		// edit ticks takes its evidence in the same write
		was := it.Body
		it.Body = fmt.Sprintf("# %s %s\n\n%s", it.ID, it.Title, strings.TrimLeft(body, "\n"))
		evidenced, err := ApplyEvidence(it, ch.Evidence.Entries, cmp.Or(opt.By, "agent"), opt.Now.UTC().Format(workitem.TimeFormat))
		it.Body = was
		if err != nil {
			return nil, err
		}
		if evidenced {
			changed = append(changed, "evidence")
		}
	}
	res := &Result{ID: it.ID, Path: rel(repo, it.Path), Hash: docedit.Hash(string(oldData)), Changed: []string{}, Files: []string{}, Warnings: []check.Finding{}, Followed: followed}
	if len(changed) == 0 {
		res.Unchanged = true
		return res, nil
	}
	res.Changed = changed
	now := opt.Now.UTC().Format(workitem.TimeFormat)
	it.Body = fmt.Sprintf("# %s %s\n\n%s", it.ID, it.Title, strings.TrimLeft(body, "\n"))
	it.Updated = now
	// unticking or rewording a criterion ends its evidence (ADR-0404 §1)
	it.Evidence = workitem.LiveEvidence(it.Evidence, it.Body)

	// ---- write, keeping what was there ----
	retitled := it.Title != oldTitle
	if retitled {
		it.Path = filepath.Join(filepath.Dir(oldPath), workitem.FileName(it.ID, it.Title))
		if it.Path != oldPath {
			if _, err := os.Stat(it.Path); err == nil {
				return nil, invalid("%s already exists", rel(repo, it.Path))
			}
			res.Renamed = rel(repo, oldPath)
		}
	}
	var links []string
	if it.Path != oldPath {
		if links, err = linking(repo, filepath.Base(oldPath)); err != nil {
			return nil, err
		}
	}
	// the item-write rules, before and after, over the same items and files,
	// so that a finding already on a file the edit writes is known before
	// (ADR-0197, S-0598)
	write := checkWrite(repo, it, oldPath, newParent, formerParent, retitled, links)
	before, err := runCheck(repo, opt.Now, write)
	if err != nil {
		return nil, err
	}
	// From the first save until the edit is kept or put back, under the lock a
	// reader that must not see an edit the check may yet refuse reads under,
	// such as flai serve's look judging holds (I-0328, ADR-0272). Save and
	// Restore take the items lock inside it.
	unlock, err := repo.LockCheckedWrites()
	if err != nil {
		return nil, fmt.Errorf("edit %s: take the checked-write lock: %w; nothing was changed, so try again once the writer holding it is done", it.ID, err)
	}
	locked := true
	release := func() {
		if locked {
			locked = false
			unlock()
		}
	}
	defer release()
	u := &undo{repo: repo, files: map[string]*file{}}
	// fail puts the files back and gives err, with the restore's own failure
	fail := func(err error) error {
		if rerr := u.restore(); rerr != nil {
			return fmt.Errorf("%w; and putting the files back failed: %w", err, rerr)
		}
		return err
	}
	u.note(oldPath)
	u.note(it.Path)
	if err := repo.Save(it); err != nil {
		return nil, fail(err)
	}
	u.saved(it)
	if it.Path != oldPath {
		if err := os.Remove(oldPath); err != nil {
			return nil, fail(err)
		}
	}
	// the parents' lists
	if formerParent != nil {
		u.note(formerParent.Path)
		formerParent.Body = dropChild(formerParent.Body, it.ID)
		formerParent.Updated = now
		if err := repo.Save(formerParent); err != nil {
			return nil, fail(err)
		}
		u.saved(formerParent)
	}
	if newParent != nil {
		u.note(newParent.Path)
		workitem.AppendChild(newParent, it)
		newParent.Updated = now
		if err := repo.Save(newParent); err != nil {
			return nil, fail(err)
		}
		u.saved(newParent)
	} else if retitled && it.Parent != "" {
		if p, err := repo.Get(it.Parent); err == nil && !p.Archived {
			if nb := retitleChild(p.Body, it.ID, it.Title); nb != p.Body {
				u.note(p.Path)
				p.Body, p.Updated = nb, now
				if err := repo.Save(p); err != nil {
					return nil, fail(err)
				}
				u.saved(p)
			}
		}
	}
	if retitled {
		if err := retitleNarrative(repo, u, it, oldTitle); err != nil {
			return nil, fail(err)
		}
		if it.Path != oldPath {
			if err := relink(u, links, filepath.Base(oldPath), filepath.Base(it.Path)); err != nil {
				return nil, fail(err)
			}
		}
	}
	if items, err := repo.List(false); err == nil {
		index := filepath.Join(repo.AgentsDir(), "index.md")
		u.note(index)
		if err := repo.WriteIndex(items, opt.Now); err != nil {
			return nil, fail(err)
		}
	}

	// ---- the item-write rules, with the change in place, scoped to the
	// item's story: another writer's finding refuses nothing (ADR-0197,
	// I-0182) ----
	files := u.paths(repo)
	write.Paths = append(write.Paths, files...)
	after, err := runCheck(repo, opt.Now, write)
	if err != nil {
		return nil, fail(err)
	}
	outside, err := check.ScopeToItem(after, repo, it, files)
	if err != nil {
		return nil, fail(fmt.Errorf("check the edit of %s: %w", it.ID, err))
	}
	// scoping drops findings and marks them, but keeps each one's rule, path,
	// and message, which the known set matches on
	known := map[string]bool{}
	for _, f := range before.Findings {
		known[f.Rule+"\x00"+strings.Replace(f.Path, filepath.Base(oldPath), filepath.Base(it.Path), 1)+"\x00"+f.Message] = true
	}
	var blocking []check.Finding
	own := rel(repo, it.Path)
	for _, f := range after.Findings {
		onPath := filepath.ToSlash(f.Path) == own || strings.HasSuffix(filepath.ToSlash(f.Path), "/"+filepath.Base(it.Path))
		isNew := !known[f.Rule+"\x00"+f.Path+"\x00"+f.Message]
		f.Outside = outside(f)
		switch {
		case isNew && f.Rule == "wip.overlap":
			// touches that reach another story in progress are advisory
			// (ADR-0019): the edit stands, and Grown tells both stories (I-0059)
			res.Warnings = append(res.Warnings, f)
		case isNew && (f.Rule == "touches.folder" || f.Rule == "wip.after-hub" || f.Rule == "wip.after-reason"):
			// a kept folder, an after hub, and an after with no reason are
			// advisory (ADR-0188, ADR-0230): the edit stands, and the
			// warning says so
			res.Warnings = append(res.Warnings, f)
		case onPath && f.Level == check.Error:
			blocking = append(blocking, f)
		case isNew && f.Outside:
			// outside the item's story: another story's or another writer's,
			// so the edit stands, and the warning says so (ADR-0197, I-0182)
			res.Warnings = append(res.Warnings, f)
		case isNew:
			blocking = append(blocking, f)
		case onPath:
			res.Warnings = append(res.Warnings, f)
		}
	}
	if len(blocking) > 0 {
		if err := u.restore(); err != nil {
			return nil, fmt.Errorf("the check refused the edit of %s and putting the files back failed: %w", it.ID, err)
		}
		return nil, &docedit.RefusedError{Path: own, Reason: fmt.Sprintf("flai check has %d finding(s) with this change; nothing was changed", len(blocking)), Findings: blocking}
	}
	data, err := os.ReadFile(it.Path)
	if err != nil {
		return nil, fail(err)
	}
	// the check kept the edit: a reader under the lock may see it now
	release()
	workitem.LogSkipped(it.ID, skipped)
	res.Path, res.Hash, res.Files = own, docedit.Hash(string(data)), files
	note(repo, Notice{At: now, By: opt.By, ID: it.ID, Title: it.Title, Type: it.Type, Changed: changed})

	if opt.NoCommit || !repo.Manifest.Autocommit() {
		return res, nil
	}
	subject := opt.Message
	if subject == "" {
		subject = "edit " + strings.Join(changed, ", ")
	}
	sha, inRepo, err := commit(r, root(repo), res.Files, fmt.Sprintf("chore: [%s] %s", it.ID, subject), opt.Trailers)
	switch {
	case !inRepo:
	case err != nil:
		res.CommitError = err.Error()
	default:
		res.Committed, res.Commit = true, sha
	}
	return res, nil
}

// followParent moves in memory the epics story left and joined, the very
// items the edit saves with their lists of stories, so that each follows its
// stories (S-0200). It answers their walks, and the warnings of the rules the
// walks skipped.
func followParent(repo *workitem.Repo, story *workitem.Item, former string, joined, left *workitem.Item, opt Options) ([]*workitem.Followed, []string, error) {
	all, err := repo.List(true)
	if err != nil {
		return nil, nil, err
	}
	for i, x := range all {
		switch {
		case x.ID == joined.ID:
			all[i] = joined
		case left != nil && x.ID == left.ID:
			all[i] = left
		}
	}
	epics, walks, err := repo.FollowParent(all, story, former, opt.By, opt.Now)
	if err != nil {
		return nil, nil, err
	}
	var skipped []string
	for i, epic := range epics {
		skipped = append(skipped, repo.SkippedFollowing(epic, walks[i])...)
	}
	return walks, skipped, nil
}

// applyPlanning makes the change's draft flag, cost of delay, and forecast
// on the item, and names what changed. A block that changes records who
// changed it and when; a cost of delay records it for its inputs and its
// value apart (ADR-0080).
func applyPlanning(it *workitem.Item, ch Change, opt Options, currency string) ([]string, error) {
	var changed []string
	by := opt.By
	if by == "" {
		by = "agent"
	}
	at := opt.Now.UTC().Format(workitem.TimeFormat)
	if ch.Draft != nil && *ch.Draft != it.Draft {
		if *ch.Draft {
			if it.Type != workitem.Story {
				return nil, invalid("%s is not a story; only a story is a draft", it.ID)
			}
			// that it sits in the workflow's initial state is draftable's
			// to judge, before the change is planned
			// a draft again: who finalized it before no longer says anything
			it.Draft, it.Finalized = true, nil
		} else {
			it.Finalize(by, opt.Now)
		}
		changed = append(changed, "draft")
	}
	if ch.ClearCostOfDelay || ch.CostOfDelay != nil {
		if !workitem.Carries(it.Type, "cost_of_delay") {
			return nil, invalid("%s is a task; a cost of delay belongs to stories and epics", it.ID)
		}
		next, err := editCostOfDelay(it.CostOfDelay, ch.ClearCostOfDelay, ch.CostOfDelay, currency)
		if err != nil {
			return nil, err
		}
		if !sameCost(it.CostOfDelay, next) {
			stampCost(it.CostOfDelay, next, by, at)
			it.CostOfDelay = next
			changed = append(changed, "cost_of_delay")
		}
	}
	if ch.ClearForecast || ch.Forecast != nil {
		if !workitem.Carries(it.Type, "forecast") {
			return nil, invalid("%s is not a story; a forecast belongs to stories", it.ID)
		}
		next := editForecast(it.Forecast, ch.ClearForecast, ch.Forecast)
		if !sameForecast(it.Forecast, next) {
			if next != nil {
				next.By, next.At = by, at
			}
			it.Forecast = next
			changed = append(changed, "forecast")
		}
	}
	return changed, nil
}

// editCostOfDelay is cur with the edit merged in, or nil when neither inputs
// nor a value are left.
func editCostOfDelay(cur *workitem.CostOfDelay, clear bool, e *CostOfDelayEdit, currency string) (*workitem.CostOfDelay, error) {
	var next workitem.CostOfDelay
	var in workitem.CostInputs
	if cur != nil && !clear {
		next = *cur
		if cur.Inputs != nil {
			in = *cur.Inputs
		}
	}
	if e != nil {
		for _, a := range []struct {
			key  string
			to   **float64
			edit *string
		}{
			{"cost_of_delay.inputs.revenue_per_week", &in.RevenuePerWeek, e.RevenuePerWeek},
			{"cost_of_delay.inputs.penalty_per_week", &in.PenaltyPerWeek, e.PenaltyPerWeek},
			{"cost_of_delay.value", &next.Value, e.Value},
		} {
			if err := setAmount(a.to, a.key, a.edit, currency); err != nil {
				return nil, err
			}
		}
		setString(&in.TimeLostPerCycle, e.TimeLostPerCycle)
	}
	next.Inputs = nil
	if !in.IsZero() {
		next.Inputs = &in
	}
	if next.Inputs == nil && next.Value == nil {
		return nil, nil
	}
	return &next, nil
}

// editForecast is cur with the edit merged in. A forecast left with neither
// a duration nor a delivery by removals is removed; one the edit gives only a
// basis is kept for the item's validation to refuse.
func editForecast(cur *workitem.Forecast, clear bool, e *ForecastEdit) *workitem.Forecast {
	var next workitem.Forecast
	if cur != nil && !clear {
		next = *cur
	}
	sets := false
	if e != nil {
		for _, f := range []struct {
			to   *string
			edit *string
		}{{&next.Duration, e.Duration}, {&next.Delivery, e.Delivery}, {&next.Basis, e.Basis}} {
			setString(f.to, f.edit)
			sets = sets || (f.edit != nil && *f.to != "")
		}
	}
	if next.Duration == "" && next.Delivery == "" && !sets {
		return nil
	}
	return &next
}

// setAmount sets *to from an edit: nil leaves it, empty removes it, anything
// else must be a number.
func setAmount(to **float64, key string, edit *string, currency string) error {
	if edit == nil {
		return nil
	}
	v := strings.TrimSpace(*edit)
	if v == "" {
		*to = nil
		return nil
	}
	f, err := strconv.ParseFloat(v, 64)
	if err != nil {
		return invalid("%s %q is not a number: write an amount in %s such as 1200 or 99.5, or nothing to remove it", key, *edit, currency)
	}
	*to = &f
	return nil
}

// setString sets *to from an edit: nil leaves it, anything else, trimmed,
// replaces it, and empty removes it.
func setString(to *string, edit *string) {
	if edit != nil {
		*to = strings.TrimSpace(*edit)
	}
}

func sameAmount(a, b *float64) bool {
	return (a == nil) == (b == nil) && (a == nil || *a == *b)
}

// stampCost records by at at on what next changes of cur: the inputs when an
// input is added, changed, or removed and inputs remain, and the value when
// it is added or changed. What it leaves keeps who set it; a value removed
// takes its stamp with it.
func stampCost(cur, next *workitem.CostOfDelay, by, at string) {
	if next == nil {
		return
	}
	var was workitem.CostOfDelay
	if cur != nil {
		was = *cur
	}
	if in := next.Inputs; in != nil {
		if sameInputs(was.Inputs, in) {
			in.By, in.At = was.Inputs.By, was.Inputs.At
		} else {
			in.By, in.At = by, at
		}
	}
	switch {
	case next.Value == nil:
		next.By, next.At = "", ""
	case sameAmount(was.Value, next.Value):
		next.By, next.At = was.By, was.At
	default:
		next.By, next.At = by, at
	}
}

// sameCost compares what two costs of delay say, not who set them.
func sameCost(a, b *workitem.CostOfDelay) bool {
	if a.IsZero() || b.IsZero() {
		return a.IsZero() == b.IsZero()
	}
	return sameInputs(a.Inputs, b.Inputs) && sameAmount(a.Value, b.Value)
}

// sameInputs compares what two sets of inputs say, not who set them.
func sameInputs(a, b *workitem.CostInputs) bool {
	if a.IsZero() || b.IsZero() {
		return a.IsZero() == b.IsZero()
	}
	return sameAmount(a.RevenuePerWeek, b.RevenuePerWeek) && sameAmount(a.PenaltyPerWeek, b.PenaltyPerWeek) && a.TimeLostPerCycle == b.TimeLostPerCycle
}

// sameForecast compares what two forecasts say, not who set them.
func sameForecast(a, b *workitem.Forecast) bool {
	if a.IsZero() || b.IsZero() {
		return a.IsZero() == b.IsZero()
	}
	return a.Duration == b.Duration && a.Delivery == b.Delivery && a.Basis == b.Basis
}

var childLine = func(id string) *regexp.Regexp {
	return regexp.MustCompile(`(?m)^- ` + regexp.QuoteMeta(id) + `\b[^\n]*\n?`)
}

func dropChild(body, id string) string { return childLine(id).ReplaceAllString(body, "") }

func retitleChild(body, id, title string) string {
	return childLine(id).ReplaceAllStringFunc(body, func(line string) string {
		nl := ""
		if strings.HasSuffix(line, "\n") {
			nl = "\n"
		}
		return "- " + id + " " + title + nl
	})
}

var narrativeTitle = regexp.MustCompile(`(?m)^title: .*$`)

// retitleNarrative keeps a story's narrative in step: its title in the front
// matter and its heading.
func retitleNarrative(repo *workitem.Repo, u *undo, it *workitem.Item, oldTitle string) error {
	path := filepath.Join(repo.AgentsDir(), it.ID+".md")
	data, err := os.ReadFile(path)
	if err != nil {
		return nil //nolint:nilerr // no narrative yet, nothing to keep in step
	}
	doc := string(data)
	fm, body, err := workitem.SplitFrontMatter(doc)
	if err != nil {
		return nil //nolint:nilerr // not a narrative flai wrote; left alone
	}
	newFM := narrativeTitle.ReplaceAllLiteralString(fm, "title: "+workitem.Scalar(it.Title))
	newBody := strings.Replace(body, "# "+it.ID+" "+oldTitle, "# "+it.ID+" "+it.Title, 1)
	if newFM == fm && newBody == body {
		return nil
	}
	u.note(path)
	return atomicfile.WriteFile(path, []byte("---\n"+newFM+"---\n"+newBody), 0o644)
}

// checkWrite is what an edit's two runs of the check cover (S-0598): the
// item, its parent, and on a reparent its former and new parent, and the
// files the edit may write, the item's old and new file, the parents', a
// retitled story's narrative, the files links names, and the index; with the
// story's own item files and narrative, as the story's files a check scoped
// to it holds inside, so that a new finding on them still refuses the edit
// whoever brought it (ADR-0197). The after run adds the files the edit wrote.
func checkWrite(repo *workitem.Repo, it *workitem.Item, oldPath string, newParent, formerParent *workitem.Item, retitled bool, links []string) check.Write {
	w := check.Write{Items: []string{it.ID}, Paths: []string{oldPath, it.Path, filepath.Join(repo.AgentsDir(), "index.md")}}
	if it.Parent != "" {
		w.Items = append(w.Items, it.Parent)
		if p, err := repo.Get(it.Parent); err == nil && !p.Archived {
			w.Paths = append(w.Paths, p.Path)
		}
	}
	for _, p := range []*workitem.Item{newParent, formerParent} {
		if p != nil {
			w.Items = append(w.Items, p.ID)
			w.Paths = append(w.Paths, p.Path)
		}
	}
	if retitled && it.Type == workitem.Story {
		w.Paths = append(w.Paths, repo.NarrativePath(it.ID))
	}
	w.Paths = append(w.Paths, links...)
	story := ""
	switch {
	case it.Type == workitem.Story:
		story = it.ID
	case it.Type == workitem.Task && it.Parent != "":
		story = it.Parent
	}
	if st, err := repo.Get(story); story != "" && err == nil && st.Type == workitem.Story {
		w.Paths = append(w.Paths, st.Path, repo.NarrativePath(st.ID))
		if items, err := repo.List(false); err == nil {
			for _, t := range workitem.Children(items, st.ID) {
				w.Paths = append(w.Paths, t.Path)
			}
		}
	}
	return w
}

// relinkDirs is the folders whose Markdown a retitle keeps in step, the
// manifest's three folders, or only wip in a story's worktree: design and docs
// are the worktree's own, on another branch, and one commit cannot span two
// checkouts.
func relinkDirs(repo *workitem.Repo) []string {
	keys := []string{"wip", "design", "docs"}
	if repo.IsWorktree() {
		keys = keys[:1]
	}
	dirs := make([]string, 0, len(keys))
	for _, key := range keys {
		dirs = append(dirs, repo.Manifest.Dir(root(repo), key))
	}
	return dirs
}

// linking is the Markdown files of relinkDirs, the archive excepted, which is
// not edited, that name oldName: the files a retitle's relink rewrites, found
// before the edit writes anything so that its first check covers them.
func linking(repo *workitem.Repo, oldName string) ([]string, error) {
	archive := repo.ArchiveDir()
	var out []string
	for _, dir := range relinkDirs(repo) {
		err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
			if err != nil {
				return nil //nolint:nilerr // a folder that is not there has no links
			}
			if d.IsDir() {
				if path == archive || strings.HasPrefix(d.Name(), ".") {
					return filepath.SkipDir
				}
				return nil
			}
			if !strings.HasSuffix(path, ".md") {
				return nil
			}
			data, err := os.ReadFile(path)
			if err != nil || !strings.Contains(string(data), oldName) {
				return nil //nolint:nilerr // unreadable files are the check's to report
			}
			out = append(out, path)
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	return out, nil
}

// relink rewrites links to the old file name in files, as linking found them,
// reading each again, so that what was saved to it since is kept.
func relink(u *undo, files []string, oldName, newName string) error {
	for _, path := range files {
		data, err := os.ReadFile(path)
		if err != nil || !strings.Contains(string(data), oldName) {
			continue // gone or no longer linking since linking read it
		}
		u.note(path)
		if err := atomicfile.WriteFile(path, []byte(strings.ReplaceAll(string(data), oldName, newName)), 0o644); err != nil {
			return err
		}
	}
	return nil
}

// commit records the files of one edit, removals included, on the current
// branch of the checkout.
func commit(r execx.Runner, dir string, files []string, msg string, trailers []string) (sha string, inRepo bool, err error) {
	if _, err := r.Run(dir, "git", "rev-parse", "--is-inside-work-tree"); err != nil {
		return "", false, nil //nolint:nilerr // no repository means nothing to commit to, by design
	}
	if len(trailers) > 0 {
		msg += "\n\n" + strings.Join(trailers, "\n")
	}
	if _, err := r.Run(dir, "git", append([]string{"add", "-A", "--"}, files...)...); err != nil {
		return "", true, err
	}
	if _, err := r.Run(dir, "git", append([]string{"commit", "-q", "-m", msg, "--"}, files...)...); err != nil {
		return "", true, err
	}
	out, err := r.Run(dir, "git", "rev-parse", "--short", "HEAD")
	return strings.TrimSpace(out), true, err
}
