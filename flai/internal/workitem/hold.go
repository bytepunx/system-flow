package workitem

import (
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/workflow"
)

// Holds on the stories in the pull's source (S-0128, ADR-0046), each state
// read by its kind in the workflow, never by its name (ADR-0301 §2). A
// story's claim is its touches, each folder among them narrowed to the
// touches its tasks name inside it, and the touches of its open tasks outside
// them (ADR-0096). A story waiting for the pull whose claim overlaps the
// claim of a story in an active state is held, and so is one that names in
// after: a story that is not in the accepted state (S-0130): flai serve does
// not start its agent and wait_for_work does not offer it. A story in a
// waiting state holds nothing (S-0295, ADR-0096): its branch is finished and
// synced, and the notice at acceptance tells an overlapping story what
// changed; nor does one in a queue state, nobody being on it. An overlap that
// lies wholly inside a pattern of the manifest's claims.shared holds nothing
// either (ADR-0096): many stories change those paths in separate sections or
// new files. An overlap between a story waiting for the pull and the active
// story that holds it, on paths that story's agent shared with it in their
// conversation, holds nothing while the share is in force (ADR-0134,
// share.go). A hold on overlap alone names each holding story whose agent
// flai asked about it in their open conversation since the held story last
// entered the pull's source (S-0338). With a trial judge (TrialJudge,
// ADR-0046 as S-0551 refines it), an overlap between a story waiting for the
// pull and an active story holds only when a trial merge of the holder's
// branch at the held story's base conflicts, and the reason names the
// conflicting paths; a clean trial holds nothing, and a trial that cannot run
// holds as an overlap does without one, saying why. A no-touches hold never
// asks the judge. The operator's own moves only warn.

// Hold reason codes.
const (
	HoldOverlap   = "overlap"    // its claim overlaps an open story's
	HoldNoTouches = "no-touches" // its claim or an open story's is empty
	HoldAfter     = "after"      // a story it names in after: is not accepted (S-0130)
)

// Hold is why a story in the pull's source waits: a reason code, and one
// line with the evidence and what clears it.
type Hold struct {
	Code   string `json:"code"`
	Reason string `json:"reason"`
	// Asked is, on a hold on overlap alone, each holding story whose agent
	// flai asked about the hold since the story last entered the pull's
	// source, in ID order (S-0338).
	Asked []HoldAsk `json:"asked,omitempty"`
}

// HoldAsk is the newest message by flai that asked a holding story's agent
// about a hold (S-0338).
type HoldAsk struct {
	By           string `json:"by"`           // the active story whose agent was asked
	Conversation string `json:"conversation"` // the conversation it was asked in
	At           string `json:"at"`           // when, in TimeFormat
}

// TrialJudge answers the paths that conflict when holder's branch merges at
// held's base, none when the merge is clean, and an error when the trial
// cannot run (S-0551).
type TrialJudge func(held, holder string) ([]string, error)

// trialVerdict is what a TrialJudge answered for one pair.
type trialVerdict struct {
	paths []string
	err   error
}

// Holds judges the stories waiting for the pull against the stories open at
// one reading of the repository.
type Holds struct {
	projects []manifest.Project
	shared   manifest.Claims    // an overlap wholly inside these holds nothing
	shares   []Share            // shares in force, IDs canonical (ADR-0134)
	asks     []Ask              // messages by flai asking about a hold, IDs canonical (S-0338)
	tasks    map[string][]*Item // tasks by story, cancelled ones left out
	open     []openClaim
	stories  map[string]*Item // every story given, archived ones included
	// lookup finds a story named in after: that was not given, such as an
	// archived one when only the active items were read.
	lookup func(id string) *Item
	memo   *HoldsMemo
	trial  TrialJudge                 // a trial merge clears an overlap, when set (S-0551)
	trials map[[2]string]trialVerdict // what trial answered, by held and holder
	// wf is the workflow the stories' states are read in (ADR-0301 §2); the
	// zero value is the baseline, as holdsFlow gives it.
	wf workflow.Workflow
}

// holdsFlow is the workflow h reads states in: the one it was made with, else
// the baseline.
func (h *Holds) holdsFlow() workflow.Workflow {
	if len(h.wf.States) == 0 {
		return baselineFlow
	}
	return h.wf
}

// HoldsMemo remembers, for the Holds that share it, the claim of each story,
// whether the shared paths cover a path, and how one claim holds another, for
// a caller that judges the same stories again and again, such as the replay
// of the holds (I-0155). Its Holds must be given the same workflow each time,
// as they are given the same projects and shared paths, and its caller must
// Forget a story's claim when the story's tasks or their states change. The
// claims it gives are shared, not to be changed.
type HoldsMemo struct {
	claims  map[string][]memoClaim // by story ID, one per story item
	covered map[string]bool        // whether the shared paths cover a path
	pairs   map[claimPair]pairHold // how a held story's claim is held by an open one's
	last    int                    // the number of the last claim worked out
}

type memoClaim struct {
	story *Item
	paths []string
	n     int // its number, from 1, a new one each time a claim is worked out
}

// claimPair is a held story's claim and an open story's, by number, and how
// the open one is named.
type claimPair struct {
	held, holder int
	label        string
}

// pairHold is what holdBy says of a pair.
type pairHold struct {
	part, code string
}

// NewHoldsMemo is an empty HoldsMemo.
func NewHoldsMemo() *HoldsMemo {
	return &HoldsMemo{claims: map[string][]memoClaim{}, covered: map[string]bool{}, pairs: map[claimPair]pairHold{}}
}

// Forget has m forget the claim of each story with ID id.
func (m *HoldsMemo) Forget(id string) {
	delete(m.claims, id)
}

// NewHolds is NewHoldsIn under the baseline workflow.
func (m *HoldsMemo) NewHolds(items []*Item, projects []manifest.Project) *Holds {
	return m.NewHoldsIn(baselineFlow, items, projects)
}

// NewHoldsIn is NewHoldsIn with the Holds remembering what they work out in
// m, the claims of the active stories of w among items too (I-0379).
func (m *HoldsMemo) NewHoldsIn(w workflow.Workflow, items []*Item, projects []manifest.Project) *Holds {
	return newHolds(w, items, projects, m)
}

type openClaim struct {
	id    string
	label string // how the reason names its state: its state's label, or its agent started
	paths []string
	n     int // the claim's number in the memo, 0 without one
}

// NewHolds is NewHoldsIn under the baseline workflow.
func NewHolds(items []*Item, projects []manifest.Project) *Holds {
	return newHolds(baselineFlow, items, projects, nil)
}

// NewHoldsIn reads from items the claims of the stories in an active state of
// w, the only stories that hold (ADR-0096, ADR-0301 §2); projects are the
// manifest's sub-projects, whose names and tags a claim reads as their paths.
// The Holds read every state the stories and tasks are in by its kind in w.
func NewHoldsIn(w workflow.Workflow, items []*Item, projects []manifest.Project) *Holds {
	return newHolds(w, items, projects, nil)
}

// newHolds is NewHoldsIn with memo, if any.
func newHolds(w workflow.Workflow, items []*Item, projects []manifest.Project, memo *HoldsMemo) *Holds {
	h := &Holds{projects: projects, tasks: map[string][]*Item{}, stories: map[string]*Item{}, memo: memo, wf: w}
	for _, it := range items {
		if !it.Archived && it.Type == Task && w.Kind(it.Status) != workflow.KindCancelled {
			h.tasks[it.Parent] = append(h.tasks[it.Parent], it)
		}
		if it.Type == Story {
			h.stories[it.ID] = it
		}
	}
	for _, it := range items {
		if !it.Archived && it.Type == Story && w.Kind(it.Status) == workflow.KindActive {
			h.Open(it, holdStateLabel(w, it.Status))
		}
	}
	return h
}

// Holds judges the stories waiting for the pull against items, as NewHoldsIn
// does with the repository's workflow, with the manifest's shared paths as
// SharedClaims reads them, and the shares in force of the open conversations
// (ADR-0134) and their asks about a hold (S-0338), as Conversations reads
// them, and finds a story named in after: or in a share in the archive when
// items do not hold it.
func (r *Repo) Holds(items []*Item) *Holds {
	shares, asks := r.Conversations()
	return r.HoldsFrom(items, shares, asks)
}

// HoldsFrom is Holds with the shares and asks of conversations the caller
// has read already, as SharesAndAsks gives them, so that the conversations
// are not read again (S-0603).
func (r *Repo) HoldsFrom(items []*Item, shares []Share, asks []Ask) *Holds {
	h := NewHoldsIn(r.Flow(), items, r.Manifest.Projects).WithShared(r.SharedClaims())
	h.lookup = func(id string) *Item {
		if it, err := r.Get(id); err == nil && it.Type == Story {
			return it
		}
		return nil
	}
	return h.WithShares(shares).WithAsks(asks).WithTrial(r.Trial)
}

// SharedClaims is the manifest's claims as system-flow.yaml has them now,
// with flai's built-in shared set for its design folder appended after them
// (ADR-0334). The manifest is read again rather than taken from the one r was
// opened with: flai mcp keeps one Repo for as long as it runs, and flai
// shared or shared_paths_edit may have changed the list since. The manifest r
// was opened with gives them when the file cannot be read.
func (r *Repo) SharedClaims() manifest.Claims {
	m, err := manifest.Load(filepath.Join(r.Root, manifest.File))
	if err != nil {
		m = r.Manifest
	}
	return m.Claims.WithBuiltin(m.Layout["design"])
}

// WithShared has h treat an overlap wholly inside a pattern of claims as no
// overlap (ADR-0096), and returns h.
func (h *Holds) WithShared(claims manifest.Claims) *Holds {
	h.shared = claims
	return h
}

// WithTrial has h hold a story waiting for the pull on overlap only when j
// finds that a trial merge conflicts (S-0551), nil for the overlap alone, and
// returns h.
func (h *Holds) WithTrial(j TrialJudge) *Holds {
	h.trial = j
	h.trials = map[[2]string]trialVerdict{}
	return h
}

// trialOf is what h.trial answers for held and holder, asked once per pair.
func (h *Holds) trialOf(held, holder string) trialVerdict {
	k := [2]string{held, holder}
	if v, ok := h.trials[k]; ok {
		return v
	}
	paths, err := h.trial(held, holder)
	v := trialVerdict{paths: paths, err: err}
	h.trials[k] = v
	return v
}

// clearedByTrial says whether a trial merge of holder at held's base is
// clean, so that their overlap holds nothing; false without a judge.
func (h *Holds) clearedByTrial(held, holder string) bool {
	if h.trial == nil {
		return false
	}
	v := h.trialOf(held, holder)
	return v.err == nil && len(v.paths) == 0
}

// Overlaps says whether paths a and b, such as entries of two claims, overlap
// where it counts: they cover a common path, as PathsOverlap says, and the
// narrower of the two, the deeper one or either when they are equal, does not
// lie wholly inside a shared path (ADR-0096).
func (h *Holds) Overlaps(a, b string) bool {
	if !PathsOverlap(a, b) {
		return false
	}
	return !h.covers(narrower(a, b))
}

// covers says whether p lies wholly inside a shared path, as Covers says.
func (h *Holds) covers(p string) bool {
	if h.memo == nil {
		_, ok := h.shared.Covers(p)
		return ok
	}
	ok, seen := h.memo.covered[p]
	if !seen {
		_, ok = h.shared.Covers(p)
		h.memo.covered[p] = ok
	}
	return ok
}

// overlapsFor is Overlaps for mine, an entry of held's claim, and theirs, an
// entry of holder's: a pair whose narrower lies inside a path holder shared
// with held does not overlap either (ADR-0134).
func (h *Holds) overlapsFor(held, holder, mine, theirs string) bool {
	return h.Overlaps(mine, theirs) && !h.sharedBy(holder, held, narrower(mine, theirs))
}

// narrower is the deeper of two overlapping paths, the second when they are
// equal: one is the other or lies below it.
func narrower(a, b string) string {
	if len(strings.TrimSuffix(a, "/")) > len(strings.TrimSuffix(b, "/")) {
		return a
	}
	return b
}

// Open counts story as open from now on, named with label: flai serve's
// launcher opens a story whose agent it has started before the agent moves
// it to an active state, so that one look does not start two that overlap.
func (h *Holds) Open(story *Item, label string) {
	paths, n := h.claimOf(story)
	h.open = append(h.open, openClaim{id: story.ID, label: label, paths: paths, n: n})
	sort.SliceStable(h.open, func(i, j int) bool { return h.open[i].id < h.open[j].id })
}

// Claim is what story claims (ADR-0096), each entry read as a path first, a
// sub-project's when it names the sub-project or one of its tags, without
// duplicates. A story touch that holds touches of its tasks, done or open, is
// replaced by them; one that no task names inside, or that a task names whole,
// stays whole; and a touch of an open task outside every story touch is added.
// A done task's touch counts only where it narrows: the branch changed it.
func (h *Holds) Claim(story *Item) []string {
	paths, _ := h.claimOf(story)
	return paths
}

// claimOf is Claim and the claim's number in the memo, 0 without one.
func (h *Holds) claimOf(story *Item) ([]string, int) {
	if h.memo == nil {
		return h.claim(story), 0
	}
	for _, c := range h.memo.claims[story.ID] {
		if c.story == story {
			return c.paths, c.n
		}
	}
	h.memo.last++
	c := memoClaim{story: story, paths: h.claim(story), n: h.memo.last}
	h.memo.claims[story.ID] = append(h.memo.claims[story.ID], c)
	return c.paths, c.n
}

// claim is Claim worked out.
func (h *Holds) claim(story *Item) []string {
	var out []string
	seen := map[string]bool{}
	add := func(p string) {
		if p != "" && !seen[p] {
			seen[p] = true
			out = append(out, p)
		}
	}
	var mine, theirs, open []string // the story's touches, its tasks', its open tasks'
	for _, e := range story.Touches {
		mine = append(mine, h.path(e))
	}
	for _, t := range h.tasks[story.ID] {
		for _, e := range t.Touches {
			p := h.path(e)
			theirs = append(theirs, p)
			if !closedKind(h.holdsFlow().Kind(t.Status)) {
				open = append(open, p)
			}
		}
	}
	for _, s := range mine {
		var inside []string
		whole := false
		for _, p := range theirs {
			switch {
			case p == "" || !PathsOverlap(p, s):
			case strings.HasPrefix(p, s+"/"):
				inside = append(inside, p)
			default:
				whole = true // the task names the touch itself, or a folder around it
			}
		}
		if whole || len(inside) == 0 {
			add(s)
			continue
		}
		for _, p := range inside {
			add(p)
		}
	}
	for _, p := range open {
		if !within(p, mine) {
			add(p)
		}
	}
	return out
}

// within says whether p is one of entries or lies below one.
func within(p string, entries []string) bool {
	for _, e := range entries {
		if e != "" && (p == e || strings.HasPrefix(p, e+"/")) {
			return true
		}
	}
	return false
}

// path is a touches entry as it is compared: a component's name or tag
// becomes its path, and anything else is taken as it is.
func (h *Holds) path(entry string) string {
	return touchPath(h.projects, entry)
}

// touchPath is a touches entry read as a path, as Holds.path reads it with
// the manifest's sub-projects.
func touchPath(projects []manifest.Project, entry string) string {
	e := strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(entry), "./"), "/")
	for _, p := range projects {
		if e == p.Name || contains(p.Tags, e) {
			return strings.TrimSuffix(p.Path, "/")
		}
	}
	return e
}

// notCounted are the folders whose files FolderTouch does not count, at any
// depth: version control, flai's cache with its worktrees, and installed
// dependencies, none of them files a story changes.
var notCounted = map[string]bool{".git": true, ".flai-cache": true, "node_modules": true}

// FolderTouch says whether a touches entry is a folder touch (ADR-0188), and
// how many files the folder holds when it is. The entry is read as a claim
// reads it: a sub-project's name or tag among projects is its path. It is a
// folder touch when it names a folder of the tree at root holding at least
// one file, counted at any depth. A path absent from the tree is a file to be
// made, and a folder lying wholly inside a pattern of shared, by ADR-0096's
// rule, holds nothing: neither is a folder touch.
func FolderTouch(root string, projects []manifest.Project, shared manifest.Claims, entry string) (files int, folder bool) {
	p := touchPath(projects, entry)
	if p == "" || strings.HasPrefix(p, "/") || slices.Contains(strings.Split(p, "/"), "..") {
		return 0, false
	}
	dir := filepath.Join(root, filepath.FromSlash(p))
	if fi, err := os.Lstat(dir); err != nil || !fi.IsDir() {
		return 0, false
	}
	if sharedFolder(shared, p) {
		return 0, false
	}
	_ = filepath.WalkDir(dir, func(_ string, d fs.DirEntry, err error) error {
		switch {
		case err != nil, d.IsDir() && notCounted[d.Name()]:
			// a folder that cannot be read is passed over, as one not counted
			return filepath.SkipDir
		case !d.IsDir():
			files++
		}
		return nil
	})
	return files, files > 0
}

// sharedFolder says whether the folder p lies wholly inside one pattern of
// shared. Covers reads an entry whose last segment has an extension as a
// file, so for a folder named like one, such as conf.d, the pattern must
// also cover a folder below it: docs/* matches docs/conf.d, but not all of it.
func sharedFolder(shared manifest.Claims, p string) bool {
	if _, ok := shared.Covers(p); !ok {
		return false
	}
	base := path.Base(p)
	if i := strings.LastIndex(base, "."); i <= 0 || i == len(base)-1 {
		return true // Covers read it as a folder already
	}
	for _, pattern := range shared.Shared {
		one := manifest.Claims{Shared: []string{pattern}}
		if _, ok := one.Covers(p); !ok {
			continue
		}
		if _, ok := one.Covers(p + "/x"); ok {
			return true
		}
	}
	return false
}

// FolderTouchError refuses a task's folder touch (ADR-0188). Its message is
// the one every write path gives.
type FolderTouchError struct {
	ID     string // the task
	Touch  string // the entry as given
	Folder string // the folder it names, a sub-project's path for its name or tag
	Files  int    // how many files the folder holds
}

// Error names the folder, its file count, and what to do instead.
func (e *FolderTouchError) Error() string {
	what := e.Touch + " is a folder"
	if e.Folder != e.Touch {
		what = e.Touch + " is the folder " + e.Folder + ","
	}
	return fmt.Sprintf("%s's touch %s holding %d %s: a task takes no folder touch (ADR-0188); name the files the task changes, or leave the folder to the story's touches with a ### Planning note",
		e.ID, what, e.Files, oneOrMany(e.Files, "file", "files"))
}

// CheckTaskTouches refuses the task id a folder touch (ADR-0188): the first
// entry of touches that before does not hold and that FolderTouch finds a
// folder of r's checkout, as a *FolderTouchError, or nil. before is the
// task's touches before the write, nil for a new task: an entry the task
// already had stays, so that a task written before the rule can still be
// edited, and a path made a folder since it was named is not refused.
func (r *Repo) CheckTaskTouches(id string, before, touches []string) error {
	if e, folder, n, ok := r.addedFolder(before, touches, nil); ok {
		return &FolderTouchError{ID: id, Touch: e, Folder: folder, Files: n}
	}
	return nil
}

// addedFolder is the first entry of touches that before does not hold, that
// FolderTouch finds a folder of r's checkout, and that admit, when given,
// does not admit: the entry, the folder it names, and its file count.
func (r *Repo) addedFolder(before, touches []string, admit func(entry, folder string) bool) (entry, folder string, files int, ok bool) {
	had := map[string]bool{}
	for _, e := range before {
		had[touchPath(nil, e)] = true
	}
	var shared *manifest.Claims
	for _, e := range touches {
		if had[touchPath(nil, e)] {
			continue
		}
		if shared == nil {
			c := r.SharedClaims()
			shared = &c
		}
		n, isFolder := FolderTouch(r.Root, r.Manifest.Projects, *shared, e)
		if !isFolder {
			continue
		}
		if f := touchPath(r.Manifest.Projects, e); admit == nil || !admit(e, f) {
			return e, f, n, true
		}
	}
	return "", "", 0, false
}

// rolePlan is the planner's role as flai serve sets it in FLAI_ROLE
// (conventions.RolePlan, which imports this package).
const rolePlan = "plan"

// IsPlanner says whether the writer of an item is the planner (ADR-0188):
// role, the writer's FLAI_ROLE, is plan, or else author's name starts with
// planner-. Every write path that holds the planner's story touches to their
// note asks it.
func IsPlanner(role, author string) bool {
	return strings.TrimSpace(role) == rolePlan || strings.HasPrefix(strings.TrimSpace(author), "planner-")
}

// PlanningNote is what a story's body says under the heading "### Planning"
// in its "## Notes" section, up to the next heading of that level or above,
// or "" when it has none.
func PlanningNote(body string) string {
	var out []string
	inNotes, inPlanning := false, false
	for _, l := range strings.Split(strings.ReplaceAll(body, "\r\n", "\n"), "\n") {
		t := strings.TrimSpace(l)
		switch {
		case strings.HasPrefix(t, "## ") || t == "##":
			inNotes, inPlanning = t == "## Notes", false
			continue
		case inNotes && strings.HasPrefix(t, "### "):
			inPlanning = t == "### Planning"
			continue
		}
		if inPlanning {
			out = append(out, l)
		}
	}
	return strings.TrimSpace(strings.Join(out, "\n"))
}

// notesName says whether note names p as a whole path: a run of path
// characters in it, without a leading ./ or a trailing slash or full stop,
// is p. So naming flai/cmd names neither flai/c nor flai.
func notesName(note, p string) bool {
	p = touchPath(nil, p)
	if p == "" {
		return false
	}
	pathChar := func(r rune) bool {
		return r == '/' || r == '.' || r == '_' || r == '-' || (r >= '0' && r <= '9') || (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')
	}
	for _, tok := range strings.FieldsFunc(note, func(r rune) bool { return !pathChar(r) }) {
		tok = strings.TrimRight(tok, ".")
		if touchPath(nil, tok) == p {
			return true
		}
	}
	return false
}

// PlanningTouchError refuses the planner's folder touch on a story whose
// Planning note does not name the folder (ADR-0188). Its message is the one
// every write path gives.
type PlanningTouchError struct {
	ID     string // the story
	Touch  string // the entry as given
	Folder string // the folder it names, a sub-project's path for its name or tag
	Files  int    // how many files the folder holds
}

// Error names the story, the folder, its file count, and what to do instead.
func (e *PlanningTouchError) Error() string {
	what := e.Touch + " is a folder"
	if e.Folder != e.Touch {
		what = e.Touch + " is the folder " + e.Folder + ","
	}
	return fmt.Sprintf("%s's touch %s holding %d %s: the planner's folder touch on a story needs the story's Planning note to name it (ADR-0188); name the files the story changes, or name %s under ### Planning in the story's Notes with why files may be added there",
		e.ID, what, e.Files, oneOrMany(e.Files, "file", "files"), e.Folder)
}

// CheckStoryTouches refuses the planner's folder touch on the story id
// (ADR-0188): the first entry of touches that before does not hold, that
// FolderTouch finds a folder of r's checkout, and that the Planning note of
// body names neither as given nor as its folder's path, as a
// *PlanningTouchError, or nil. body is the story's body as it will be after
// the write, so that one write may add the note and the touch together;
// before is the story's touches before it, nil for a new story. Only the
// planner's writes are held to it: the caller asks IsPlanner first.
func (r *Repo) CheckStoryTouches(id, body string, before, touches []string) error {
	note := PlanningNote(body)
	admit := func(entry, folder string) bool { return notesName(note, entry) || notesName(note, folder) }
	if e, folder, n, ok := r.addedFolder(before, touches, admit); ok {
		return &PlanningTouchError{ID: id, Touch: e, Folder: folder, Files: n}
	}
	return nil
}

// Of is why story is held, or nil when it is not. Every story that holds it
// is named, in ID order. A story held both by after: and by an overlap is
// held (after), and its reason says both. A hold on overlap alone names each
// holding story whose agent was asked about it (S-0338).
func (h *Holds) Of(story *Item) *Hold {
	hold := h.of(story)
	if hold != nil && hold.Code == HoldOverlap && len(h.asks) > 0 {
		hold.Asked = h.asked(story, h.overlapsBy(story, hold))
	}
	return hold
}

// of is Of without the asks.
func (h *Holds) of(story *Item) *Hold {
	after, overlap := h.after(story), h.overlap(story)
	switch {
	case after == nil:
		return overlap
	case overlap == nil:
		return after
	}
	return &Hold{Code: HoldAfter, Reason: after.Reason + "; also " + overlap.Reason}
}

// after is why story waits for the stories it names in after:, or nil when
// each of them is in the accepted state (ADR-0301 §2). One that was cancelled
// keeps the hold, and so does one that does not exist: flai check reports it,
// and the operator decides. The reason names each state by its label and the
// accepted state by its name.
func (h *Holds) after(story *Item) *Hold {
	w := h.holdsFlow()
	var waits, ids, notes []string
	seen := map[string]bool{}
	for _, e := range story.After {
		id := CanonicalID(e)
		if id == story.ID || seen[id] {
			continue
		}
		seen[id] = true
		it := h.story(id)
		switch {
		case it == nil:
			waits = append(waits, id+" (no such story)")
			notes = append(notes, id+" names no story, so fix after:")
		case w.Kind(it.Status) == workflow.KindAccepted:
			continue
		case w.Kind(it.Status) == workflow.KindCancelled:
			waits = append(waits, id+" ("+holdStateLabel(w, it.Status)+")")
			notes = append(notes, id+" was cancelled, so drop it from after: if "+story.ID+" no longer needs it")
		default:
			waits = append(waits, id+" ("+holdStateLabel(w, it.Status)+")")
		}
		ids = append(ids, id)
	}
	if len(waits) == 0 {
		return nil
	}
	reason := fmt.Sprintf("held (after): waits for %s; starts when %s %s %s", and(waits), and(ids), oneOrMany(len(ids), "is", "are"), acceptedState(w))
	if len(notes) > 0 {
		reason += "; " + strings.Join(notes, "; ")
	}
	return &Hold{Code: HoldAfter, Reason: reason}
}

// story finds a story by ID among those given, else through lookup.
func (h *Holds) story(id string) *Item {
	if it, ok := h.stories[id]; ok {
		return it
	}
	if h.lookup == nil {
		return nil
	}
	it := h.lookup(id)
	h.stories[id] = it
	return it
}

// holdStateLabel is how a reason names the state of w a story's status is,
// by the state's kind (ADR-0301 §2): its name with each hyphen a space, after
// "in" for the initial state and a waiting state, where a story sits, and
// alone for any other. A status that names no state of w is given as it is.
func holdStateLabel(w workflow.Workflow, status string) string {
	s, ok := w.State(status)
	if !ok {
		return status
	}
	label := strings.ReplaceAll(s.Name, "-", " ")
	if s.Initial || s.Kind == workflow.KindWaiting {
		return "in " + label
	}
	return label
}

// holdActiveLabels are the labels of w's active states, in board order, as
// one phrase: in progress, or doing or testing.
func holdActiveLabels(w workflow.Workflow) string {
	var labels []string
	for _, s := range w.OfKind(workflow.KindActive) {
		labels = append(labels, holdStateLabel(w, s.Name))
	}
	switch len(labels) {
	case 0:
		return ""
	case 1:
		return labels[0]
	}
	return strings.Join(labels[:len(labels)-1], ", ") + " or " + labels[len(labels)-1]
}

// overlap is why story's claim is held by the open stories', or nil.
func (h *Holds) overlap(story *Item) *Hold {
	claim, n := h.claimOf(story)
	var others []openClaim
	for _, o := range h.open {
		if o.id != story.ID {
			others = append(others, o)
		}
	}
	if len(others) == 0 {
		return nil
	}
	if len(claim) == 0 {
		var named []string
		for _, o := range others {
			named = append(named, o.id+" ("+o.label+")")
		}
		return &Hold{Code: HoldNoTouches, Reason: fmt.Sprintf("held (no-touches): declares no touches, so it may change what %s %s; starts when it declares touches that overlap no story's %s, or when %s", and(named), oneOrMany(len(others), "changes", "change"), holdActiveLabels(h.holdsFlow()), h.clears(others))}
	}
	var code string
	var parts []string
	var by []openClaim
	for _, o := range others {
		part, c := h.heldBy(story.ID, claim, n, o)
		if part == "" {
			continue
		}
		if code == "" {
			code = c
		}
		parts = append(parts, part)
		by = append(by, o)
	}
	if len(parts) == 0 {
		return nil
	}
	return &Hold{Code: code, Reason: fmt.Sprintf("held (%s): %s; starts when %s", code, strings.Join(parts, "; "), h.clears(by))}
}

// heldBy is holdBy, remembered in the memo for claim, numbered n, and o's
// while no share is in force and no trial judge is set: branches move
// between looks.
func (h *Holds) heldBy(held string, claim []string, n int, o openClaim) (part, code string) {
	if n == 0 || o.n == 0 || len(h.shares) > 0 || h.trial != nil {
		return h.holdBy(held, claim, o)
	}
	k := claimPair{held: n, holder: o.n, label: o.label}
	if r, ok := h.memo.pairs[k]; ok {
		return r.part, r.code
	}
	part, code = h.holdBy(held, claim, o)
	h.memo.pairs[k] = pairHold{part: part, code: code}
	return part, code
}

// holdBy says how claim, held's, overlaps o's, if it does, naming the first
// pair that holds: a pair whose overlap lies wholly inside a shared path, or
// inside a path o shared with held, does not, so the pair named is one still
// held. With a trial judge, an overlap holds only when the trial merge
// conflicts, naming the conflicting paths, or cannot run, saying why.
func (h *Holds) holdBy(held string, claim []string, o openClaim) (part, code string) {
	who := o.id + " (" + o.label + ")"
	if len(o.paths) == 0 {
		return who + " declares no touches, so it may change anything", HoldNoTouches
	}
	mine, theirs, ok := h.firstHolding(held, claim, o)
	if !ok {
		return "", ""
	}
	switch {
	case mine == theirs:
		part = fmt.Sprintf("touches %s, which %s touches too", mine, who)
	case strings.HasPrefix(mine, theirs+"/"):
		part = fmt.Sprintf("touches %s, inside %s which %s touches", mine, theirs, who)
	default:
		part = fmt.Sprintf("touches %s, which holds %s that %s touches", mine, theirs, who)
	}
	if h.trial == nil {
		return part, HoldOverlap
	}
	switch v := h.trialOf(held, o.id); {
	case v.err != nil:
		part += "; the trial merge could not run: " + v.err.Error()
	case len(v.paths) == 0:
		return "", ""
	default:
		part += fmt.Sprintf(", and a trial merge of story/%s at %s's base conflicts in %s", o.id, held, and(v.paths))
	}
	return part, HoldOverlap
}

// holding is every pair of an entry of claim, held's, and one of o's that
// holds, in claim order, then o's.
func (h *Holds) holding(held string, claim []string, o openClaim) [][2]string {
	var out [][2]string
	for _, mine := range claim {
		for _, theirs := range o.paths {
			if h.overlapsFor(held, o.id, mine, theirs) {
				out = append(out, [2]string{mine, theirs})
			}
		}
	}
	return out
}

// firstHolding is the first pair holding gives, mine and theirs, and whether
// there is one.
func (h *Holds) firstHolding(held string, claim []string, o openClaim) (string, string, bool) {
	for _, mine := range claim {
		for _, theirs := range o.paths {
			if h.overlapsFor(held, o.id, mine, theirs) {
				return mine, theirs, true
			}
		}
	}
	return "", "", false
}

// clears says what ends a hold by these stories: each leaving the active
// states, to the first waiting state, whose claim holds nothing (ADR-0301 §2),
// to the cancelled state, or back to a queue.
func (h *Holds) clears(by []openClaim) string {
	ids := make([]string, len(by))
	for i, o := range by {
		ids[i] = o.id
	}
	waiting := firstOfKind(h.holdsFlow(), workflow.KindWaiting)
	if len(ids) == 1 {
		return ids[0] + " moves to " + waiting + ", is cancelled, or is sent back"
	}
	return and(ids) + " move to " + waiting + ", are cancelled, or are sent back"
}

// PathsOverlap says whether two touches entries cover a common path: equal,
// or one a /-bounded prefix of the other (ADR-0019).
func PathsOverlap(a, b string) bool {
	a, b = strings.TrimSuffix(a, "/"), strings.TrimSuffix(b, "/")
	if len(a) > len(b) {
		a, b = b, a
	}
	return strings.HasPrefix(b, a) && (len(a) == len(b) || b[len(a)] == '/')
}

func and(xs []string) string {
	switch len(xs) {
	case 0:
		return ""
	case 1:
		return xs[0]
	default:
		return strings.Join(xs[:len(xs)-1], ", ") + " and " + xs[len(xs)-1]
	}
}

func oneOrMany(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}
