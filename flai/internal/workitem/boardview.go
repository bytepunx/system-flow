package workitem

import (
	"fmt"
	"slices"
	"sort"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/workflow"
)

// BoardCard is one item on the board as flai board --json and the MCP board
// tool print it.
type BoardCard struct {
	ID     string `json:"id"`
	Type   string `json:"type"`
	Title  string `json:"title"`
	Nature string `json:"nature"`
	Parent string `json:"parent,omitempty"`
	// Epic is the epic the item belongs to, so the board can be filtered by
	// one (S-0869): a story's parent, a task's story's parent. It is empty for
	// an epic, for a story with no epic, and for a task whose story is not
	// among the items read.
	Epic string `json:"epic,omitempty"`
	// ParentTitle, Status, and EnteredAt are what the dashboard's board shows
	// beyond the CLI's (S-0073): a card names its parent without a second
	// request, and its age is counted from EnteredAt in the browser.
	ParentTitle string `json:"parent_title,omitempty"`
	Status      string `json:"status"`
	EnteredAt   string `json:"entered_at"`
	Blocked     bool   `json:"blocked"`
	// BlockedReason is the reason of the open blocked interval, and
	// AwaitingThread the thread it names when flai serve opened it because a
	// thread on the story awaits the operator (AwaitingThread, S-1067); both
	// are left out when the item is not blocked, so an older reader reads the
	// card as before.
	BlockedReason  string   `json:"blocked_reason,omitempty"`
	AwaitingThread string   `json:"awaiting_thread,omitempty"`
	Age            string   `json:"age_in_column"`
	AgeSecs        int64    `json:"age_in_column_seconds"`
	Touches        []string `json:"touches,omitempty"`
	// Archived marks an accepted card shown only because its release is
	// pending (S-0087): the dashboard leaves it out while the clone's release
	// tags lag the remote's, when pending cannot be told from published
	// (S-0174).
	Archived bool `json:"archived,omitempty"`
	// Held is why a story in the pull's source is not started or offered
	// (S-0128), and on a hold on overlap alone, whose agent flai asked about
	// it (S-0338).
	Held *Hold `json:"held,omitempty"`
	// Shared is, for a story in the pull's source or pulled and not yet
	// closed, each share in force on which it is the held story: the paths
	// the story that held it shared, the split, and the conversation
	// (S-0338).
	Shared []Share `json:"shared,omitempty"`
	// Tasks is a story's task plan in counts, when it has tasks (S-0176).
	Tasks *TaskSummary `json:"tasks,omitempty"`
	// Stories is an epic's stories in counts, when it has any (S-0870).
	Stories *StorySummary `json:"stories,omitempty"`
	// Draft marks a story an agent wrote that the operator has not finalized,
	// so the board can say so on its card (S-0201).
	Draft bool `json:"draft,omitempty"`
	// Rebase is, for a story whose rebase and resolve is under way, the step
	// it is on, for its card to say (S-0867). NewBoardView leaves it nil; the
	// host's board.get fills it.
	Rebase *CardRebase `json:"rebase,omitempty"`
	// Merge is, for a story whose rebase stopped on conflicts and is kept as
	// a rebase merge (ADR-0400), that merge's round and what waits in it, for
	// its card to link the merge page (S-1028). NewBoardView leaves it nil;
	// the host's board.get fills it.
	Merge *CardMerge `json:"merge,omitempty"`
	// CloseOut is, for a story whose own close-out job runs, that job and
	// the tier it runs, for its card to say (S-0874). NewBoardView leaves it
	// nil; the host's board.get fills it.
	CloseOut *CardCloseOut `json:"closeout,omitempty"`
	// Deploy is, for a story whose namespace's deploy runs, its step and
	// start, for its card to say (ADR-0357 §1). NewBoardView leaves it nil;
	// the host's board.get fills it.
	Deploy *CardJob `json:"deploy,omitempty"`
	// Checks is, for a story whose checks run runs, its check and start, for
	// its card to say (ADR-0357 §1). NewBoardView leaves it nil; the host's
	// board.get fills it.
	Checks *CardJob `json:"checks,omitempty"`
	// LaneStep is, for a story in its workflow's validating lane, the step
	// of its state job it is on, for its card to say (S-1013). NewBoardView
	// leaves it nil; the host's board.get fills it.
	LaneStep *CardLaneStep `json:"lane_step,omitempty"`
}

// The steps of the validating lane a story's card shows, as
// CardLaneStep.Step names them (S-1013).
const (
	// LaneRebase is the lane's state job rebasing the story's branch onto
	// the main branch.
	LaneRebase = "rebase"
	// LaneSuites is the state job running one of the lane's suites, or
	// every suite.
	LaneSuites = "suites"
	// LaneCluster is the state job running a cluster step, the deploy or
	// the checks.
	LaneCluster = "cluster"
	// LaneLanding is a state job that passed, with the story still in the
	// lane, waiting for flai serve to land it.
	LaneLanding = "landing"
	// LaneRestarting is a state job that main's move ended with the
	// approval kept (ADR-0397 §4), before flai serve starts the next job
	// for the same entry.
	LaneRestarting = "restarting"
)

// CardLaneStep is the step of its validating lane's state job a story is
// on, as its board card shows it (S-1013).
type CardLaneStep struct {
	// Step is LaneRebase, LaneSuites, LaneCluster, LaneLanding, or
	// LaneRestarting.
	Step string `json:"step"`
	// Name is, for LaneSuites, the suite's name, or all for every suite, and
	// for LaneCluster the cluster step's, deploy or checks; "" for any other
	// step.
	Name string `json:"name,omitempty"`
	// Job is the id of the state job the step is of.
	Job string `json:"job"`
	// Started is when the step started, in RFC 3339, and for LaneLanding and
	// LaneRestarting when the job ended; "" when it is not known.
	Started string `json:"started,omitempty"`
}

// CardJob is a story's running deploy or checks run, as its board card shows
// it (ADR-0357 §1).
type CardJob struct {
	// Step is the step that runs: a deploy's build, build-<component>, load,
	// or deploy, as its record says, or the check a checks run runs; "" before
	// the first starts.
	Step string `json:"step,omitempty"`
	// Started is when the job or the run started, in RFC 3339, UTC.
	Started string `json:"started"`
}

// CardCloseOut is a story's running close-out job, as its board card shows
// it (S-0874).
type CardCloseOut struct {
	// Job is the id of the close-out job.
	Job string `json:"job"`
	// Tier is the tier the job runs; "" before its first and when its log
	// cannot say.
	Tier string `json:"tier,omitempty"`
}

// StorySummary is an epic's stories counted for its card on the board
// (S-0870), each by the kind of its state, so that a renamed state counts as
// the one it stands for. Archived stories count, so that the accepted ones
// do; cancelled ones do not.
type StorySummary struct {
	// Total is every story of the epic but a cancelled one, those in the
	// backlog included.
	Total int `json:"total"`
	// Ready is those in the pull's source.
	Ready int `json:"ready"`
	// InProgress is those started and not yet accepted: in a state of kind
	// active or waiting.
	InProgress int `json:"in_progress"`
	// Done is those in a state of kind accepted.
	Done int `json:"done"`
}

// storySummaries counts the stories among items by their epic, under w.
func storySummaries(w workflow.Workflow, items []*Item) map[string]*StorySummary {
	source := pullSource(w)
	out := map[string]*StorySummary{}
	for _, it := range items {
		if it.Type != Story || it.Parent == "" {
			continue
		}
		kind := w.Kind(it.Status)
		if kind == workflow.KindCancelled {
			continue
		}
		s := out[it.Parent]
		if s == nil {
			s = &StorySummary{}
			out[it.Parent] = s
		}
		s.Total++
		switch {
		case it.Status == source:
			s.Ready++
		case underwayKind(kind):
			s.InProgress++
		case kind == workflow.KindAccepted:
			s.Done++
		}
	}
	return out
}

// The steps of rebase and resolve a story's card shows, as CardRebase.Step
// names them (S-0867).
const (
	// RebaseRebasing is a job rebasing the story's branch onto the main
	// branch.
	RebaseRebasing = "rebasing"
	// RebaseClosingOut is a rebase and resolve job running the story's
	// close-out at the rebased head.
	RebaseClosingOut = "closing out"
	// RebaseResolvingConflicts is the story's agent settling the conflicts
	// rebase and resolve's rebase stopped on, which sent it back.
	RebaseResolvingConflicts = "resolving conflicts"
	// RebaseFixing is the story's agent fixing the step rebase and resolve
	// stopped at after its rebase, which sent it back.
	RebaseFixing = "fixing"
)

// CardRebase is the step of rebase and resolve a story is on, as its board
// card shows it (S-0867).
type CardRebase struct {
	// Step is RebaseRebasing, RebaseClosingOut, RebaseResolvingConflicts, or
	// RebaseFixing.
	Step string `json:"step"`
	// Tier is, while closing out, the tier running, and for RebaseFixing the
	// tier or step the job stopped at; "" when there is none to name.
	Tier string `json:"tier,omitempty"`
	// Round is the round of its close-out the job is on, and Rounds the most
	// it may run; both 0 while it is on its first (ADR-0330 §6).
	Round  int `json:"round,omitempty"`
	Rounds int `json:"rounds,omitempty"`
	// Job is the id of the job the step is of.
	Job string `json:"job,omitempty"`
}

// CardMerge is a story's open rebase merge, as its board card shows it
// (ADR-0400, S-1028).
type CardMerge struct {
	// Round is the stop of the story's rebase the merge is on, from 1.
	Round int `json:"round"`
	// Pending is how many of the round's files are not approved.
	Pending int `json:"pending"`
	// Open is how many of the round's blocks are open: left by the merger,
	// or not yet settled, waiting for the operator.
	Open int `json:"open"`
}

// Lane is one column of the board as its workflow defines it (ADR-0301 §2):
// what a reader of the view needs to draw it and judge it without a list of
// states of its own.
type Lane struct {
	Name string `json:"name"`
	// Title is the state's heading, its name when the workflow gives none.
	Title string `json:"title,omitempty"`
	Kind  string `json:"kind"`
	// WIPLimit is the column's limit on stories, 0 for none.
	WIPLimit int `json:"wip_limit,omitempty"`
	// TakesLimit says the column may carry a WIP limit, so one may be set.
	TakesLimit bool `json:"takes_limit,omitempty"`
	// Ordered says the column reads in the pull order.
	Ordered bool `json:"ordered,omitempty"`
	// Initial says the column is the workflow's initial state, the one a new
	// item is made in (ADR-0301 §2, S-0753).
	Initial bool `json:"initial,omitempty"`
	// Runs is what flai runs when a story enters the column's state, as
	// workflow.StateRuns reads it, nil for nothing (ADR-0312 §4, S-0814).
	Runs *BoardRuns `json:"runs,omitempty"`
}

// BoardSuites are suites as the board shows them: every suite (All), or the
// suites Names lists (ADR-0312 §2).
type BoardSuites struct {
	All   bool     `json:"all,omitempty"`
	Names []string `json:"names,omitempty"`
}

// BoardVerify is what a move needs its last flai verify to have passed: the
// suites, and the rule's severity, refuse or warn (ADR-0312 §2).
type BoardVerify struct {
	Suites   BoardSuites `json:"suites"`
	Severity string      `json:"severity"`
}

// BoardRuns is what a state runs when a story enters it: suites, the
// cluster's steps in the order they run, or both (ADR-0312 §4).
type BoardRuns struct {
	Suites  *BoardSuites `json:"suites,omitempty"`
	Kluster []string     `json:"kluster,omitempty"`
}

// BoardVerifyAt is the suites each point outside an item's moves runs: the
// merge queue's batch, the publish, and flai test --at ci, nil for a point
// that runs none (ADR-0312 §6).
type BoardVerifyAt struct {
	Batch   *BoardSuites `json:"batch,omitempty"`
	Publish *BoardSuites `json:"publish,omitempty"`
	CI      *BoardSuites `json:"ci,omitempty"`
}

// boardSuites is s as the board shows it, nil for nil.
func boardSuites(s *workflow.Suites) *BoardSuites {
	if s == nil {
		return nil
	}
	return &BoardSuites{All: s.All, Names: slices.Clone(s.Names)}
}

// boardRuns is what w runs when a story enters state, nil for nothing.
func boardRuns(w workflow.Workflow, state string) *BoardRuns {
	r := w.StateRuns(state)
	if r == nil {
		return nil
	}
	return &BoardRuns{Suites: boardSuites(r.Suites), Kluster: slices.Clone(r.Kluster)}
}

// boardVerify is the verify a move by t needs in w, as workflow.VerifyOf
// reads it for the first of t's types that gives one, nil when none does;
// an empty severity is refuse's.
func boardVerify(w workflow.Workflow, t workflow.Transition) *BoardVerify {
	for _, typ := range t.Types {
		v := w.VerifyOf(typ, t)
		if v == nil {
			continue
		}
		severity := v.Severity
		if severity == "" {
			severity = workflow.SeverityRefuse
		}
		return &BoardVerify{Suites: *boardSuites(&v.Suites), Severity: severity}
	}
	return nil
}

// boardVerifyAt is the suites each of w's points runs, as
// workflow.SuitesAt reads them, nil when no point runs any.
func boardVerifyAt(w workflow.Workflow) *BoardVerifyAt {
	at := BoardVerifyAt{
		Batch:   boardSuites(w.SuitesAt(workflow.VerifyAtBatch)),
		Publish: boardSuites(w.SuitesAt(workflow.VerifyAtPublish)),
		CI:      boardSuites(w.SuitesAt(workflow.VerifyAtCI)),
	}
	if at == (BoardVerifyAt{}) {
		return nil
	}
	return &at
}

// BoardMove is one of the workflow's transitions as the board offers it
// (ADR-0301 §3, S-0753): the states it leaves and the one it enters, the
// item types that make it, who may, and what flai does at it, as the
// workflow gives them, with whether it needs a reason and whether a person
// may make it from the board, so that a reader of the view draws its moves
// with no list of states, makers, or rules of its own.
type BoardMove struct {
	From    []string `json:"from"`
	To      string   `json:"to"`
	Types   []string `json:"types"`
	By      []string `json:"by"`
	Effects []string `json:"effects"`
	// Reason says the move is refused without a reason: its rules name
	// reason-given at the refuse severity.
	Reason bool `json:"reason"`
	// Operator says a person may make the move: its by names anyone, the
	// operator, or an acceptance, which the dashboard's accept makes.
	Operator bool `json:"operator"`
	// Verify is the suites the move needs its last flai verify to have
	// passed, and at what severity, nil for none (ADR-0312 §2, S-0814).
	Verify *BoardVerify `json:"verify,omitempty"`
}

// boardMove is t as the board offers it in w.
func boardMove(w workflow.Workflow, t workflow.Transition) BoardMove {
	m := BoardMove{
		From: slices.Clone(t.From), To: t.To, Types: slices.Clone(t.Types), By: slices.Clone(t.By), Effects: slices.Clone(t.Effects),
		Reason: slices.ContainsFunc(t.Rules, func(r workflow.RuleRef) bool {
			return r.Rule == workflow.RuleReasonGiven && r.SeverityOf() == workflow.SeverityRefuse
		}),
		Operator: t.Allows(workflow.ByAnyone) || t.Allows(workflow.ByOperator) || t.Allows(workflow.ByAcceptance),
		Verify:   boardVerify(w, t),
	}
	for _, list := range []*[]string{&m.From, &m.Types, &m.By, &m.Effects} {
		if *list == nil {
			*list = []string{}
		}
	}
	return m
}

// BoardView is the board with its cards: one reading of the repository for
// the command line and for agents over MCP (S-0058).
type BoardView struct {
	// Lanes are the board's columns in the workflow's order, each with its
	// kind and WIP limit (ADR-0301 §2).
	Lanes []Lane `json:"lanes"`
	// Transitions are the workflow's moves in its order, each with who may
	// make it and whether it needs a reason (ADR-0301 §3, S-0753).
	Transitions []BoardMove            `json:"transitions"`
	Columns     map[string][]BoardCard `json:"columns"`
	WIPLimits   map[string]int         `json:"wip_limits"`
	Order       []string               `json:"order"`
	Breaches    []string               `json:"breaches"`
	// VerifyAt is the suites the merge queue's batch, the publish, and CI
	// run, nil when none of them runs any (ADR-0312 §6, S-0814).
	VerifyAt *BoardVerifyAt `json:"verify_at,omitempty"`
	// Unpublished names the accepted items no release has covered yet, by ID:
	// what publishing would send to the remote, which is the operator's to
	// do or to ask for (ADR-0067).
	Unpublished []string `json:"unpublished,omitempty"`
	// Counts are stories per column, which is what the limits apply to.
	Counts map[string]int `json:"-"`
	// flow is the workflow the view was laid out by; the zero value, as in
	// a view built by hand, reads as the baseline.
	flow workflow.Workflow
}

// boardFlow is the workflow the view was laid out by, the baseline when none
// was given.
func (v BoardView) boardFlow() workflow.Workflow {
	if len(v.flow.States) == 0 {
		return baselineFlow
	}
	return v.flow
}

// NewBoardView lays the active items out by column, the columns and their
// kinds, limits, and orders the board's workflow's (ADR-0301 §2), with the
// suites each move's verify needs, what each state runs, and the suites of
// verify_at's points, as the workflow's steps read them, so a file with none
// of ADR-0312's keys shows the baseline's (ADR-0312 §8, S-0814). Stories
// only unless all. A story in the pull's source that holds judges held is
// marked so (S-0128): Repo.Holds of the same items, which reads the
// manifest's sub-projects and shared paths (ADR-0096), the shares in force,
// the asks about a hold (S-0338), and the repository's trial merge, by which
// an overlap with a started story holds only when it conflicts (Repo.Trial,
// ADR-0230); nil judges with none of them. A story in the pull's source, or
// in an active or waiting state, carries the shares in force on which it is
// the held story (S-0338). A story with tasks carries its task plan in
// counts (S-0176), and an epic with stories its stories in counts, archived
// ones included (S-0870). Acceptance archives a story the moment it merges
// (S-0087); pendingPublish names the stories a release has not yet covered,
// so an accepted, archived story stays on its column until it is published,
// instead of vanishing the instant it is accepted, before anyone has had the
// chance to see it there; the view lists them as unpublished too.
func NewBoardView(items []*Item, board *Board, now time.Time, all bool, pendingPublish map[string]bool, holds *Holds) BoardView {
	w := board.Flow()
	v := BoardView{Columns: map[string][]BoardCard{}, WIPLimits: board.WIPLimits, Order: board.Order, Counts: map[string]int{}, flow: w}
	for _, s := range w.States {
		lane := Lane{Name: s.Name, Title: s.Title, Kind: s.Kind, TakesLimit: s.Limit, Ordered: s.Order, Initial: s.Initial, Runs: boardRuns(w, s.Name)}
		if s.Limit {
			lane.WIPLimit = board.WIPLimits[s.Name]
		}
		v.Lanes = append(v.Lanes, lane)
	}
	v.Transitions = make([]BoardMove, 0, len(w.Transitions))
	for _, t := range w.Transitions {
		v.Transitions = append(v.Transitions, boardMove(w, t))
	}
	v.VerifyAt = boardVerifyAt(w)
	source := pullSource(w)
	if holds == nil {
		holds = NewHoldsIn(w, items, nil)
	}
	for id, ok := range pendingPublish {
		if ok {
			v.Unpublished = append(v.Unpublished, id)
		}
	}
	sort.Strings(v.Unpublished)
	// A parent is looked up among every item given, archived ones included.
	titles := map[string]string{}
	parents := map[string]string{}
	tasks := map[string][]*Item{} // by story, for its plan
	for _, it := range items {
		titles[it.ID] = it.Title
		parents[it.ID] = it.Parent
		if it.Type == Task {
			tasks[it.Parent] = append(tasks[it.Parent], it)
		}
	}
	stories := storySummaries(w, items)
	for _, it := range items {
		kind := w.Kind(it.Status)
		archivedButPending := it.Archived && kind == workflow.KindAccepted && pendingPublish[it.ID]
		if (it.Archived && !archivedButPending) || (!all && it.Type != Story) {
			continue
		}
		age := now.Sub(it.EnteredAt())
		card := BoardCard{
			ID: it.ID, Type: it.Type, Title: it.Title, Nature: it.Nature, Parent: it.Parent,
			ParentTitle: titles[it.Parent], Status: it.Status, EnteredAt: it.EnteredAt().UTC().Format(TimeFormat),
			Blocked: it.IsBlocked(), Age: HumanDuration(age), AgeSecs: int64(age.Seconds()),
			Touches: it.Touches, Archived: it.Archived, Draft: it.Type == Story && it.Draft,
		}
		if reason, open := it.OpenBlock(); open {
			card.BlockedReason, card.AwaitingThread = reason, AwaitingThread(reason)
		}
		switch it.Type {
		case Story:
			card.Epic = it.Parent
		case Task:
			card.Epic = parents[it.Parent]
		}
		if it.Type == Story && it.Status == source && !it.Archived {
			card.Held = holds.Of(it)
		}
		if it.Type == Story && !it.Archived && (it.Status == source || underwayKind(kind)) {
			card.Shared = holds.SharesWith(it.ID)
		}
		if it.Type == Story {
			if p := PlanOfIn(w, tasks[it.ID], it.ID); p != nil {
				card.Tasks = p.Summary()
			}
		}
		if it.Type == Epic {
			card.Stories = stories[it.ID]
		}
		v.Columns[it.Status] = append(v.Columns[it.Status], card)
		if it.Type == Story {
			v.Counts[it.Status]++
		}
	}
	// The ordered states read in pull order: the stories take the sequence, in
	// the places stories already hold, and epics and tasks stay where they are.
	for _, st := range orderedStates(w) {
		rank := map[string]int{}
		for i, id := range PullSequence(board.Order, items, st) {
			rank[id] = i
		}
		cards := v.Columns[st]
		var slots []int
		var stories []BoardCard
		for i, c := range cards {
			if c.Type == Story {
				slots = append(slots, i)
				stories = append(stories, c)
			}
		}
		sort.SliceStable(stories, func(i, j int) bool { return rank[stories[i].ID] < rank[stories[j].ID] })
		for i, slot := range slots {
			cards[slot] = stories[i]
		}
	}
	for _, st := range stateNames(limitedStates(w)) {
		if limit, ok := board.WIPLimits[st]; ok && limit > 0 && v.Counts[st] > limit {
			v.Breaches = append(v.Breaches, fmt.Sprintf("%s has %d stories, limit %d", st, v.Counts[st], limit))
		}
	}
	return v
}

// OfEpic is the view with only the cards of epic left on its columns: the
// epic's own card and those whose Epic is it, in the order they had (S-0869).
// A column left with no card is left out, as NewBoardView leaves out one
// with none. The lanes, counts, breaches, and the rest stay the whole
// board's.
func (v BoardView) OfEpic(epic string) BoardView {
	columns := map[string][]BoardCard{}
	for st, cards := range v.Columns {
		for _, c := range cards {
			if c.ID == epic || c.Epic == epic {
				columns[st] = append(columns[st], c)
			}
		}
	}
	v.Columns = columns
	return v
}

// ReadyInPullOrder returns the stories in the pull's source, those named in
// the pull order first and in that order, the rest after them by ID. The
// view's columns are already in that sequence.
func (v BoardView) ReadyInPullOrder() []BoardCard {
	var out []BoardCard
	for _, c := range v.Columns[pullSource(v.boardFlow())] {
		if c.Type == Story {
			out = append(out, c)
		}
	}
	return out
}

// AwaitingOperator is the stories in the board's active states, in column
// and pull order, whose open block says they await the operator on a thread
// (AwaitingThread, S-1067).
func (v BoardView) AwaitingOperator() []BoardCard {
	var out []BoardCard
	for _, st := range v.boardFlow().OfKind(workflow.KindActive) {
		for _, c := range v.Columns[st.Name] {
			if c.Type == Story && c.AwaitingThread != "" {
				out = append(out, c)
			}
		}
	}
	return out
}

// FirstPullable is the first story in the pull's source, in pull order,
// that is neither held nor blocked, or nil when every one is (S-0128,
// S-1094).
func (v BoardView) FirstPullable() *BoardCard { return FirstClear(v.ReadyInPullOrder()) }

// FirstClear is the first of cards that is neither held nor blocked, or nil:
// the pull refuses a blocked story (the rule not-blocked), so none is offered.
func FirstClear(cards []BoardCard) *BoardCard {
	for _, c := range cards {
		if c.Held == nil && !c.Blocked {
			return &c
		}
	}
	return nil
}

// CanPull reports whether a story may be pulled now: every active state's
// limit leaves room for one more, and every waiting state is under its limit
// (S-0243, ADR-0301 §2).
func (v BoardView) CanPull() bool { return v.PullHold() == "" }

// PullHold says why no story may be pulled now, or "" when one may: an
// active state's limit is full, or a waiting state is full and waits on the
// operator's acceptance (S-0243, I-0007, ADR-0301 §2), a full active state
// first, the first in board order. Stories already started still finish;
// only the pull stops.
func (v BoardView) PullHold() string {
	if st, n, limit, full := v.fullOfKind(workflow.KindActive); full {
		return fmt.Sprintf("the %s limit is full (%d of %d)", st, n, limit)
	}
	return v.ReviewHold()
}

// ReviewHold says that a waiting state is at or over its limit, so that no
// story is pulled until one is accepted or sent back, or "" when every
// waiting state has room or no limit (S-0243). flai serve, which counts the
// agents it started against the active limit itself, asks it on its own.
func (v BoardView) ReviewHold() string {
	if st, n, limit, full := v.fullOfKind(workflow.KindWaiting); full {
		return fmt.Sprintf("%s is full (%d of %d): accept or send back a story", st, n, limit)
	}
	return ""
}

// fullOfKind is the first state of kind, in board order, that takes a limit
// and holds at least as many stories as it allows: its name, its count, and
// its limit.
func (v BoardView) fullOfKind(kind string) (state string, n, limit int, full bool) {
	for _, s := range limitedStates(v.boardFlow()) {
		if s.Kind != kind {
			continue
		}
		if l, ok := v.WIPLimits[s.Name]; ok && l > 0 && v.Counts[s.Name] >= l {
			return s.Name, v.Counts[s.Name], l, true
		}
	}
	return "", 0, 0, false
}

// HumanDuration is an age for people: now, 12m, 5h, 3d.
func HumanDuration(d time.Duration) string {
	switch {
	case d < time.Minute:
		return "now"
	case d < time.Hour:
		return fmt.Sprintf("%dm", int(d.Minutes()))
	case d < 48*time.Hour:
		return fmt.Sprintf("%dh", int(d.Hours()))
	default:
		return fmt.Sprintf("%dd", int(d.Hours()/24))
	}
}
