// Package metrics is the reference implementation of design/system/metrics.md.
// flaiover ports these definitions and is fixture-tested against this output.
package metrics

import (
	"math"
	"slices"
	"sort"
	"sync"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/digest"
	"github.com/bytepunx/system-flow/flai/internal/forge"
	"github.com/bytepunx/system-flow/flai/internal/issues"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/mergequeue"
	"github.com/bytepunx/system-flow/flai/internal/messages"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workflow"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// Options select and window the computation.
type Options struct {
	Now   time.Time
	Since time.Duration // window for completed items, default 30 days
	Type  string        // item type to aggregate, default story
	By    string        // optional grouping: nature, type, parent
	// Bucket is what spend over time is laid out in: hour, day, or week,
	// default day (S-0163).
	Bucket string
	// Activities are the strategic agents' activity documents, read by the
	// caller (ADR-0079).
	Activities []*workitem.Activity
	// Roles are the roles the project defines by a role file, each listed
	// under strategic whether or not it has an activity document, read by
	// the caller (ADR-0249).
	Roles []string
	// Threads are the threads the items' agents waited on, read by the caller
	// (S-0205).
	Threads []*threads.Thread
	// Issues are the project's issues, whose strategic usage is reported
	// apart and counted until a story made from one carries it, read by the
	// caller (S-0227).
	Issues []*issues.Issue
	// Projects are the manifest's sub-projects, whose names and tags a touch
	// may name; WIPLimit is the board's in-progress limit, 0 without one; and
	// Commits are the files each story's commits changed, by its canonical
	// ID, nil when git could not be read (S-0205).
	Projects []manifest.Project
	WIPLimit int
	Commits  map[string][]string
	// FlaiFolders are the folders flai writes, storygit.FlaiFolders of the
	// manifest: the touches drift leaves out the committed files and the
	// touches under them, on both sides (ADR-0284). None leaves nothing out.
	FlaiFolders []string
	// Shared is the manifest's claims, whose shared paths an overlap wholly
	// inside holds nothing in the replay of the holds (ADR-0096).
	Shared manifest.Claims
	// Order is the board's pull order, and Fallback planning.default_duration
	// as a duration, 0 for manifest.DefaultDuration: with WIPLimit, what the
	// ready column's cost of delay is projected from (S-0213).
	Order    []string
	Fallback time.Duration
	// Conversations are those between stories under wip/messages, whatever
	// their status; Conflicts are the conflict log's lines; and
	// ConflictsUnreadable says the log could not be read, false when it is
	// missing. Each is read by the caller (S-0337).
	Conversations       []*messages.Conversation
	Conflicts           []storygit.Conflict
	ConflictsUnreadable bool
	// Forge are the events of each story's kept forge state, by its
	// canonical ID, read by the caller under pull-request acceptance only: a
	// story is in it exactly when it has kept forge state, and nil in local
	// mode (ADR-0168).
	Forge map[string][]forge.StatusEvent
	// QueueEvents are the merge queue's event log's lines, oldest first, and
	// QueueLogged says the log exists and could be read: false, for a
	// missing log or one that cannot be read, leaves the queue section out.
	// Each is read by the caller (S-0404).
	QueueEvents []mergequeue.Event
	QueueLogged bool
	// QueueUnreadable says the merge queue's event log exists and could not
	// be read, false when it is missing or was read: the rework section then
	// leaves out its revalidations and its send-backs' causes (ADR-0396 §7).
	// Read by the caller.
	QueueUnreadable bool
	// Owner is the manifest's owner, the operator, whose threads are not
	// opened to the operator and whose entry ends a thread's wait for the act
	// a decision leaves the operator (ADR-0435); Entries are the digest's entries, none without
	// a digest folder; and DigestUnreadable says the digest could not be
	// read, which leaves the digest section out. Each is read by the caller
	// (S-0434).
	Owner            string
	Entries          []digest.Entry
	DigestUnreadable bool
	// CloseOuts is the serve journal the close-outs and the rework's
	// revalidations are counted from, nil when the host has none or it
	// cannot be read, which leaves the close-outs section and the rework's
	// revalidations out. Read by the caller (S-0546, ADR-0396).
	CloseOuts *CloseOutJournal
	// Root is the repository root the items were read from, ItemsGeneration
	// the item store's generation they were listed at, and CommitsKey the key
	// Commits was read at: while all three are the same, the hold replay and
	// the touches drift are kept between calls and only laid out over the
	// window again. Left empty, as by flai stats, nothing is kept (S-0608).
	Root            string
	ItemsGeneration uint64
	CommitsKey      string
	// Workflow is the workflow whose kinds and timers the metrics read; nil
	// is the baseline (ADR-0301).
	Workflow *workflow.Workflow
}

// baselineFlow is the baseline workflow, read once and never changed: every
// Options without a Workflow of its own reads it.
var baselineFlow = workflow.Baseline()

// flow is the workflow the metrics read: Workflow, else the baseline.
func (o Options) flow() workflow.Workflow {
	if o.Workflow != nil {
		return *o.Workflow
	}
	return baselineFlow
}

// ItemMetrics are the per-item derived values.
type ItemMetrics struct {
	ID        string             `json:"id"`
	Type      string             `json:"type"`
	Nature    string             `json:"nature"`
	Title     string             `json:"title"`
	Status    string             `json:"status"`
	Parent    string             `json:"parent,omitempty"`
	Created   string             `json:"created"`
	Committed string             `json:"committed,omitempty"`
	Started   string             `json:"started,omitempty"`
	Completed string             `json:"completed,omitempty"`
	LeadTime  *float64           `json:"lead_time_seconds,omitempty"`
	CycleTime *float64           `json:"cycle_time_seconds,omitempty"`
	QueueTime *float64           `json:"queue_time_seconds,omitempty"`
	Blocked   float64            `json:"blocked_seconds"`
	InState   map[string]float64 `json:"time_in_state_seconds"`
	Estimate  *float64           `json:"estimate_seconds,omitempty"`
	EstError  *float64           `json:"estimate_error,omitempty"`
	Age       *float64           `json:"age_seconds,omitempty"` // active items: now - started
	// EstErrorSeconds is cycle time minus the estimate (S-0205).
	EstErrorSeconds *float64 `json:"estimate_error_seconds,omitempty"`
	// Forecast is the forecast duration; the errors are cycle time minus it
	// and completed minus the forecast delivery (S-0205).
	Forecast      *float64 `json:"forecast_seconds,omitempty"`
	ForecastError *float64 `json:"forecast_error_seconds,omitempty"`
	DeliveryError *float64 `json:"delivery_error_seconds,omitempty"`
	// Model is its agent's model, (none) without one: the model its errors
	// are grouped under in Forecasts (ADR-0111).
	Model string `json:"model"`
	// CostOfDelay is its value per week, and CostIncurred what its time in
	// the states of the queue kind, backlog and ready, cost at that value
	// (S-0205).
	CostOfDelay  *float64 `json:"cost_of_delay,omitempty"`
	CostIncurred *float64 `json:"cost_of_delay_incurred,omitempty"`
	// WaitThreads is the time its agent waited on its threads while it was in
	// progress, and WaitReview the time it spent in review (S-0205).
	WaitThreads *float64 `json:"wait_threads_seconds,omitempty"`
	WaitReview  *float64 `json:"wait_review_seconds,omitempty"`
	// WaitChecks and WaitReviewers are the parts of its time in review it
	// waited on its pull request's required checks and on its reviewers,
	// present exactly when it has kept forge state (ADR-0168).
	WaitChecks    *float64 `json:"wait_checks_seconds,omitempty"`
	WaitReviewers *float64 `json:"wait_reviewers_seconds,omitempty"`
	// WaitThreadsOrchestrator is the part of WaitThreads whose waits the
	// orchestrator ended (S-0220).
	WaitThreadsOrchestrator *float64 `json:"wait_threads_orchestrator_seconds,omitempty"`
	// HeldSeconds is the time a story spent held in ready (S-0205).
	HeldSeconds *float64 `json:"held_seconds,omitempty"`
	// QueueWait is the sum of its merge queue waits that end in the window,
	// absent with none (S-0404).
	QueueWait *float64 `json:"queue_wait_seconds,omitempty"`
	// Usage is what agents spent on it, when it carries any (S-0143), and
	// what strategic agents did (ADR-0083).
	Usage *ItemUsage `json:"usage,omitempty"`
	// ExpectedCost is what it is expected to cost, from its forecast or
	// estimate and the project's cost per agent hour (ADR-0083).
	ExpectedCost *ExpectedCost `json:"expected_cost,omitempty"`
	// Timers is the value in seconds of each of the workflow's own timers
	// that takes its type and has a value for it (ADR-0317 §3).
	Timers map[string]float64 `json:"timers,omitempty"`
	// Rework is a story's revalidations, send-backs, and their time over the
	// window, absent with neither (ADR-0396 §6).
	Rework *ItemRework `json:"rework,omitempty"`
}

// Distribution summarises a set of durations in seconds.
type Distribution struct {
	Count int     `json:"count"`
	P50   float64 `json:"p50_seconds"`
	P85   float64 `json:"p85_seconds"`
	Max   float64 `json:"max_seconds"`
	Mean  float64 `json:"mean_seconds"`
}

// Summary holds the aggregates for one group.
type Summary struct {
	Group            string             `json:"group,omitempty"`
	Completed        int                `json:"completed"`
	Cancelled        int                `json:"cancelled"`
	CancellationRate float64            `json:"cancellation_rate"`
	ThroughputWeek   float64            `json:"throughput_per_week"`
	WIP              int                `json:"wip"`
	CycleTime        Distribution       `json:"cycle_time"`
	LeadTime         Distribution       `json:"lead_time"`
	QueueTime        Distribution       `json:"queue_time"`
	FlowEfficiency   float64            `json:"flow_efficiency"`
	InStateShare     map[string]float64 `json:"time_in_state_share"`
	// Timers is the distribution over the window of each of the workflow's
	// own timers that takes the report's type (ADR-0317 §4).
	Timers map[string]Distribution `json:"timers,omitempty"`
}

// WeekBucket is throughput for one ISO week.
type WeekBucket struct {
	Week  string         `json:"week"` // 2026-W38
	Start string         `json:"start"`
	Done  int            `json:"done"`
	ByKey map[string]int `json:"by_nature"`
}

// DayPoint is one day of a series.
type DayPoint struct {
	Date   string         `json:"date"`
	Scope  int            `json:"scope,omitempty"`
	Done   int            `json:"done,omitempty"`
	Counts map[string]int `json:"counts,omitempty"`
}

// AgingItem is an active item compared with the cycle time p85.
type AgingItem struct {
	ID       string  `json:"id"`
	Title    string  `json:"title"`
	Status   string  `json:"status"`
	Age      float64 `json:"age_seconds"`
	OverP85  bool    `json:"over_p85"`
	Blocked  bool    `json:"blocked"`
	Nature   string  `json:"nature"`
	Parent   string  `json:"parent,omitempty"`
	AgeHuman string  `json:"age"`
}

// Report is the full output of Compute.
type Report struct {
	GeneratedAt string                `json:"generated_at"`
	Type        string                `json:"type"`
	WindowDays  float64               `json:"window_days"`
	WindowStart string                `json:"window_start"`
	Summary     Summary               `json:"summary"`
	Groups      []Summary             `json:"groups,omitempty"`
	Items       []ItemMetrics         `json:"items"`
	Throughput  []WeekBucket          `json:"throughput"`
	Burnup      map[string][]DayPoint `json:"burnup"`
	CFD         []DayPoint            `json:"cfd"`
	Aging       []AgingItem           `json:"aging"`
	// Usage is what agents spent on the items done in the window (S-0143).
	Usage UsageReport `json:"usage"`
	// Strategic is each strategic agent's activity document (ADR-0079).
	Strategic []StrategicAgent `json:"strategic"`
	// StrategicIssues is what strategic agents spent on each issue that
	// carries any (S-0227).
	StrategicIssues []StrategicIssue `json:"strategic_issues"`
	// StrategicDays is the strategic agents' use per day beside delivery
	// (S-0205).
	StrategicDays []StrategicDay `json:"strategic_days"`
	// Forecasts is how far forecasts and estimates were from what happened
	// (S-0205).
	Forecasts Forecasts `json:"forecasts"`
	// CostOfDelay is what waiting for the items cost (S-0205).
	CostOfDelay CostOfDelay `json:"cost_of_delay"`
	// Waiting is how long the items' agents waited on threads and in review
	// (S-0205).
	Waiting Waiting `json:"waiting"`
	// Claims is the items in progress against the limit and the stories'
	// touches drift (S-0205).
	Claims Claims `json:"claims"`
	// Concurrency is the seconds of the window with n items in progress at
	// once, and ReadyWait the queue time at p50 and p85 (S-0551).
	Concurrency Concurrency `json:"concurrency"`
	ReadyWait   ReadyWait   `json:"ready_wait"`
	// Turns is the story agents' turns per class over the window, per day,
	// and per story (S-0293).
	Turns Turns `json:"turns"`
	// Coordination is the conversations between stories, the conflicts
	// found and met, and the stories started on a share, per week (S-0337).
	Coordination Coordination `json:"coordination"`
	// Queue is the merge queue's stories landed and sent back with their
	// wait, its batches with their size, and its bisections, per week; nil
	// when its event log is missing or cannot be read (S-0404).
	Queue *Queue `json:"queue,omitempty"`
	// Digest is the threads opened to the operator against the stories
	// completed, and those that asked what a digest entry already answered,
	// per week, with the digest's entries by status; nil when the digest
	// cannot be read (S-0434).
	Digest *Digest `json:"digest,omitempty"`
	// CloseOuts is the close-outs flai serve ran as jobs, by verdict, with
	// their durations, per week; nil without a serve journal (S-0546).
	CloseOuts *CloseOuts `json:"closeouts,omitempty"`
	// Rework is the revalidations and send-backs of stories waiting for
	// their acceptance, with their time, per week; always present, as the
	// transitions are always read (ADR-0396).
	Rework *Rework `json:"rework"`
	// Overrules is the delegate's decisions of the window and those the
	// operator overruled, per class of decision; always present, as the
	// threads are always read (S-1143, ADR-0438).
	Overrules Overrules `json:"overrules"`
	// Timers are the workflow's own timers, those other than lead, cycle,
	// queue, and review, in file order (ADR-0317 §2).
	Timers []TimerDefinition `json:"timers,omitempty"`
}

// Compute derives every metric from the items.
func Compute(all []*workitem.Item, opt Options) *Report {
	if opt.Now.IsZero() {
		opt.Now = time.Now()
	}
	opt.Now = opt.Now.UTC()
	if opt.Since <= 0 {
		opt.Since = 30 * 24 * time.Hour
	}
	if opt.Type == "" {
		opt.Type = workitem.Story
	}
	if opt.Bucket == "" {
		opt.Bucket = DefaultBucket
	}
	start := opt.Now.Add(-opt.Since)
	flow := opt.flow()

	var items []*workitem.Item
	for _, it := range all {
		if it.Type == opt.Type {
			items = append(items, it)
		}
	}
	rep := &Report{
		GeneratedAt: opt.Now.Format(workitem.TimeFormat), Type: opt.Type,
		WindowDays: opt.Since.Hours() / 24, WindowStart: start.Format(workitem.TimeFormat),
		Timers: timerDefinitions(flow),
	}
	// The sections run at once (S-0607). Each goroutine writes only its own
	// field of rep, or a local the end copies in, and none changes what
	// another reads: items, all, opt, perItem, waits, pulls, and replay are
	// read only once they are built, tl among them. They run in three stages:
	//   - the sections that need only the inputs start at once and run to
	//     the end, beside everything else;
	//   - the per-item loop's inputs are built at once, and claims starts as
	//     soon as the hold replay, which it reads, is done;
	//   - after the per-item loop, the sections that read perItem run at
	//     once, aging and readyWait after summarise, whose figures they read.
	var sections sync.WaitGroup
	var throughputs []WeekBucket
	var burnups map[string][]DayPoint
	var cfds []DayPoint
	var spend UsageReport
	var cod CostOfDelay
	var order CostOrder
	// Each item's transitions are parsed once, for every section laid out by
	// the day (S-0608).
	tl := newTimelines(items)
	sections.Go(func() { throughputs = throughput(flow, items, start, opt.Now) })
	sections.Go(func() { burnups = burnupsByParent(flow, items, tl, start, opt.Now) })
	sections.Go(func() { cfds = cfd(flow, items, tl, start, opt.Now) })
	sections.Go(func() {
		spend = spendReport(flow, items, start, opt.Now)
		spend.Bucket = opt.Bucket
		spend.Spend = spendOverTime(flow, all, start, opt.Now, opt.Bucket)
		spend.Strategic = strategicTotals(flow, items, start, opt.Now)
	})
	sections.Go(func() {
		var onIssues map[string]StrategicAmount
		rep.StrategicIssues, onIssues = strategicIssues(opt.Issues, all)
		rep.Strategic = strategic(opt.Activities, opt.Roles, all, onIssues, start, opt.Now)
	})
	sections.Go(func() { cod = costOfDelay(flow, items, tl, start, opt.Now) })
	sections.Go(func() { order = costOrder(all, opt) })
	sections.Go(func() { rep.Concurrency = concurrency(flow, items, start, opt.Now, opt.WIPLimit) })
	sections.Go(func() { rep.Turns = turns(all, start, opt.Now) })
	sections.Go(func() { rep.Overrules = overrules(opt.Threads, start, opt.Now) })
	sections.Go(func() {
		rep.Coordination = coordination(flow, all, opt.Conversations, opt.Conflicts, !opt.ConflictsUnreadable, start, opt.Now)
	})
	if !opt.DigestUnreadable {
		sections.Go(func() {
			rep.Digest = digestSection(flow, all, opt.Threads, opt.Entries, opt.Activities, opt.Owner, start, opt.Now)
		})
	}
	if opt.CloseOuts != nil {
		sections.Go(func() { rep.CloseOuts = closeOuts(*opt.CloseOuts, start, opt.Now) })
	}
	var reworked map[string]*ItemRework
	sections.Go(func() { rep.Rework, reworked = rework(flow, all, reworkInputsOf(opt), start, opt.Now) })

	var waits map[string][]wait
	var pulls map[string]forgeWait
	var queued map[string]float64
	var rate *float64
	var inputs sync.WaitGroup
	inputs.Go(func() { waits = threadWaits(all, opt.Threads, opt.Owner, opt.Now) })
	inputs.Go(func() { pulls = forgeWaits(opt.Forge, opt.Now) })
	inputs.Go(func() {
		if opt.QueueLogged {
			rep.Queue, queued = mergeQueue(opt.QueueEvents, start, opt.Now)
		}
	})
	inputs.Go(func() { rate = CostPerAgentHour(all) })
	replay := holdsFor(items, all, start, opt)
	sections.Go(func() { rep.Claims = claims(items, all, tl, start, opt, replay) })
	inputs.Wait()

	perItem := map[string]ItemMetrics{}
	held := replay.seconds
	for _, it := range items {
		m := Derive(flow, it, opt.Now)
		m.ExpectedCost = ExpectedCostOf(it, rate)
		deriveWaitThreads(flow, &m, it, waits[workitem.CanonicalID(it.ID)], opt.Now)
		deriveWaitForge(flow, &m, it, pulls, opt.Now)
		m.HeldSeconds = held[it.ID]
		deriveQueueWait(&m, queued)
		perItem[it.ID] = m
		rep.Items = append(rep.Items, m)
	}
	inWindow := func(it *workitem.Item) bool {
		c := completedAt(flow, it)
		return !c.IsZero() && !c.Before(start) && !c.After(opt.Now)
	}
	var after sync.WaitGroup
	after.Go(func() {
		rep.Summary = summarise("", items, perItem, inWindow, opt)
		after.Go(func() { rep.Aging = aging(flow, items, perItem, rep.Summary.CycleTime.P85) })
		after.Go(func() { rep.ReadyWait = readyWait(rep.Summary.QueueTime) })
	})
	if opt.By != "" {
		after.Go(func() { rep.Groups = groups(items, perItem, inWindow, opt) })
	}
	after.Go(func() { rep.Forecasts = forecasts(flow, items, perItem, inWindow) })
	after.Go(func() { rep.Waiting = waiting(flow, items, perItem, waits, pulls, start, opt.Now) })
	after.Go(func() { rep.StrategicDays = strategicDays(flow, opt.Activities, items, perItem, start, opt.Now) })
	after.Wait()
	sections.Wait()
	for i := range rep.Items {
		rep.Items[i].Rework = reworked[rep.Items[i].ID]
	}
	rep.Throughput, rep.CFD, rep.Burnup = throughputs, cfds, burnups
	rep.Usage = spend
	rep.Usage.CostPerAgentHour = rate
	rep.CostOfDelay = cod
	rep.CostOfDelay.Order = order
	// Empty lists serialise as [] rather than null, so consumers can iterate
	// without guarding every field (S-0045).
	if rep.Items == nil {
		rep.Items = []ItemMetrics{}
	}
	if rep.Throughput == nil {
		rep.Throughput = []WeekBucket{}
	}
	if rep.CFD == nil {
		rep.CFD = []DayPoint{}
	}
	if rep.Aging == nil {
		rep.Aging = []AgingItem{}
	}
	return rep
}

// groups summarises the items by opt.By, one summary per key in key order.
func groups(items []*workitem.Item, perItem map[string]ItemMetrics, inWindow func(*workitem.Item) bool, opt Options) []Summary {
	byKey := map[string][]*workitem.Item{}
	var keys []string
	for _, it := range items {
		k := groupKey(it, opt.By)
		if _, ok := byKey[k]; !ok {
			keys = append(keys, k)
		}
		byKey[k] = append(byKey[k], it)
	}
	sort.Strings(keys)
	var out []Summary
	for _, k := range keys {
		out = append(out, summarise(k, byKey[k], perItem, inWindow, opt))
	}
	return out
}

// burnupsByParent is the burn-up of all the items, under all, and of each
// parent's, under the parent's ID.
func burnupsByParent(flow workflow.Workflow, items []*workitem.Item, tl timelines, start, now time.Time) map[string][]DayPoint {
	out := map[string][]DayPoint{"all": burnup(flow, items, tl, start, now)}
	parents := map[string]bool{}
	for _, it := range items {
		if it.Parent == "" || parents[it.Parent] {
			continue
		}
		parents[it.Parent] = true
		var sub []*workitem.Item
		for _, x := range items {
			if x.Parent == it.Parent {
				sub = append(sub, x)
			}
		}
		out[it.Parent] = burnup(flow, sub, tl, start, now)
	}
	return out
}

// Derive computes the per-item values for one item, its lead, cycle, queue,
// and review time, its time in state, and flow's own timers read from flow's
// timers over its history (ADR-0305, ADR-0317).
func Derive(flow workflow.Workflow, it *workitem.Item, now time.Time) ItemMetrics {
	m := ItemMetrics{ID: it.ID, Type: it.Type, Nature: it.Nature, Title: it.Title, Status: it.Status, Parent: it.Parent, Created: it.Created}
	h := history(it)
	first := func(effect string) time.Time {
		return pointAt(flow, workflow.Point{Edge: workflow.EdgeFirst, State: entered(flow, effect)}, h)
	}
	committed, started := first(workflow.EffectCommit), first(workflow.EffectPull)
	completed := pointAt(flow, workflow.Point{At: workflow.PointCompleted}, h)
	set := func(t time.Time) string {
		if t.IsZero() {
			return ""
		}
		return t.Format(workitem.TimeFormat)
	}
	m.Committed, m.Started, m.Completed = set(committed), set(started), set(completed)
	m.InState = flow.InState(h, now)
	m.LeadTime = timed(flow, "lead", h, now)
	m.CycleTime = timed(flow, "cycle", h, now)
	m.QueueTime = timed(flow, "queue", h, now)
	m.WaitReview = timed(flow, "review", h, now)
	m.Timers = itemTimers(flow, h, now)
	for _, b := range it.Blocked {
		from, _ := time.Parse(workitem.TimeFormat, b.From)
		until := now
		if b.Until != "" {
			until, _ = time.Parse(workitem.TimeFormat, b.Until)
		}
		if until.After(from) {
			m.Blocked += until.Sub(from).Seconds()
		}
	}
	if it.Estimate != "" {
		if d, err := time.ParseDuration(it.Estimate); err == nil && d > 0 {
			m.Estimate = secs(d)
			if m.CycleTime != nil {
				e := (*m.CycleTime - d.Seconds()) / d.Seconds()
				m.EstError = &e
			}
		}
	}
	if !closed(flow, it.Status) && !started.IsZero() {
		m.Age = secs(now.Sub(started))
	}
	deriveForecast(&m, it, completed)
	deriveCostOfDelay(flow, &m, it)
	m.Usage = itemUsage(it.Usage)
	return m
}

// history is the item's created and its transitions, as a timer reads them
// (ADR-0305 §1); a time that does not parse is the zero time.
func history(it *workitem.Item) workflow.History {
	h := workflow.History{Type: it.Type, Created: parseTime(it.Created), Steps: make([]workflow.Step, len(it.Transitions))}
	for i, tr := range it.Transitions {
		h.Steps[i] = workflow.Step{To: tr.To, At: parseTime(tr.At)}
	}
	return h
}

// pointAt is the moment of h the point names, zero when h has none.
func pointAt(flow workflow.Workflow, p workflow.Point, h workflow.History) time.Time {
	t, _ := flow.PointAt(p, h)
	return t
}

// timed is the value in seconds of flow's timer named name over h: nil when
// flow has no such timer, it does not take the item's type, or it has no
// value for h.
func timed(flow workflow.Workflow, name string, h workflow.History, now time.Time) *float64 {
	t, ok := flow.Timer(name)
	if !ok || !slices.Contains(t.Types, h.Type) {
		return nil
	}
	v, ok := flow.Measure(t, h, now)
	if !ok {
		return nil
	}
	return &v
}

func summarise(group string, items []*workitem.Item, per map[string]ItemMetrics, inWindow func(*workitem.Item) bool, opt Options) Summary {
	s := Summary{Group: group, InStateShare: map[string]float64{}}
	flow := opt.flow()
	var cycle, lead, queue []float64
	var eff []float64
	inState := map[string]float64{}
	var leadTotal float64
	for _, it := range items {
		if inWork(flow, it.Status) {
			s.WIP++
		}
		if !inWindow(it) {
			continue
		}
		if flow.Kind(it.Status) == workflow.KindCancelled {
			s.Cancelled++
			continue
		}
		s.Completed++
		m := per[it.ID]
		if m.LeadTime != nil {
			lead = append(lead, *m.LeadTime)
			leadTotal += *m.LeadTime
			for st, v := range m.InState {
				inState[st] += v
			}
		}
		if m.CycleTime != nil {
			cycle = append(cycle, *m.CycleTime)
			if *m.CycleTime > 0 {
				eff = append(eff, (*m.CycleTime-m.Blocked) / *m.CycleTime)
			}
		}
		if m.QueueTime != nil {
			queue = append(queue, *m.QueueTime)
		}
	}
	if s.Completed+s.Cancelled > 0 {
		s.CancellationRate = float64(s.Cancelled) / float64(s.Completed+s.Cancelled)
	}
	s.ThroughputWeek = float64(s.Completed) / (opt.Since.Hours() / 24 / 7)
	s.CycleTime, s.LeadTime, s.QueueTime = distribution(cycle), distribution(lead), distribution(queue)
	if len(eff) > 0 {
		s.FlowEfficiency = mean(eff)
	}
	if leadTotal > 0 {
		for st, v := range inState {
			s.InStateShare[st] = v / leadTotal
		}
	}
	s.Timers = timerDistributions(flow, opt.Type, items, per, inWindow)
	return s
}

func distribution(v []float64) Distribution {
	if len(v) == 0 {
		return Distribution{}
	}
	sorted := append([]float64{}, v...)
	sort.Float64s(sorted)
	return Distribution{Count: len(v), P50: percentile(sorted, 50), P85: percentile(sorted, 85), Max: sorted[len(sorted)-1], Mean: mean(v)}
}

// percentile uses nearest-rank on a sorted slice.
func percentile(sorted []float64, p float64) float64 {
	rank := int(math.Ceil(p / 100 * float64(len(sorted))))
	if rank < 1 {
		rank = 1
	}
	return sorted[rank-1]
}

func mean(v []float64) float64 {
	var t float64
	for _, x := range v {
		t += x
	}
	return t / float64(len(v))
}

func secs(d time.Duration) *float64 {
	s := d.Seconds()
	return &s
}

func groupKey(it *workitem.Item, by string) string {
	switch by {
	case "nature":
		return it.Nature
	case "type":
		return it.Type
	case "parent":
		if it.Parent == "" {
			return "(none)"
		}
		return it.Parent
	}
	return ""
}

// throughput has one bucket per ISO week from the one that holds the window's
// start to the one that holds now, a week with nothing done among them (S-0166).
func throughput(flow workflow.Workflow, items []*workitem.Item, start, now time.Time) []WeekBucket {
	var out []WeekBucket
	at := map[string]int{}
	for m := monday(start); !m.After(now); m = m.AddDate(0, 0, 7) {
		y, w := m.ISOWeek()
		at[weekKey(y, w)] = len(out)
		out = append(out, WeekBucket{Week: weekKey(y, w), Start: m.Format("2006-01-02"), ByKey: map[string]int{}})
	}
	for _, it := range items {
		done := firstOfKind(flow, it, workflow.KindAccepted)
		if done.IsZero() || done.Before(start) || done.After(now) {
			continue
		}
		y, w := done.ISOWeek()
		b := &out[at[weekKey(y, w)]]
		b.Done++
		b.ByKey[it.Nature]++
	}
	return out
}

// monday is the start of the ISO week that holds t, at 00:00 UTC.
func monday(t time.Time) time.Time {
	t = t.UTC()
	d := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
	return d.AddDate(0, 0, -((int(d.Weekday()) + 6) % 7))
}

func weekKey(y, w int) string {
	return time.Date(y, 1, 1, 0, 0, 0, 0, time.UTC).Format("2006") + "-W" + pad2(w)
}

func pad2(n int) string {
	if n < 10 {
		return "0" + string(rune('0'+n))
	}
	return string(rune('0'+n/10)) + string(rune('0'+n%10))
}

// dayRange is the days a series over time covers: from the one that holds the
// window's start, or the first item's creation if that is later, to today
// (S-0166).
func dayRange(items []*workitem.Item, tl timelines, start, now time.Time) (time.Time, time.Time) {
	var first time.Time
	for _, it := range items {
		c := tl.of(it).created
		if first.IsZero() || c.Before(first) {
			first = c
		}
	}
	if first.IsZero() {
		return time.Time{}, time.Time{}
	}
	if first.Before(start) {
		first = start
	}
	first = time.Date(first.Year(), first.Month(), first.Day(), 0, 0, 0, 0, time.UTC)
	last := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	return first, last
}

// stateAt returns the item's state at the end of day t, the workflow's
// initial state before any transition, or "" if not yet created.
func stateAt(flow workflow.Workflow, it *workitem.Item, endOfDay time.Time) string {
	created, _ := time.Parse(workitem.TimeFormat, it.Created)
	if created.After(endOfDay) {
		return ""
	}
	state := initial(flow)
	for _, tr := range it.Transitions {
		at, _ := time.Parse(workitem.TimeFormat, tr.At)
		if at.After(endOfDay) {
			break
		}
		state = tr.To
	}
	return state
}

// timeline is an item's creation and its transitions' times, parsed once a
// call (S-0608): a time that does not parse is the zero time, as stateAt
// reads it.
type timeline struct {
	created time.Time
	at      []time.Time
	to      []string
	// first is the earliest time the item records, its creation or a
	// transition's.
	first time.Time
}

// newTimeline parses the item's creation and transitions.
func newTimeline(it *workitem.Item) *timeline {
	created, _ := time.Parse(workitem.TimeFormat, it.Created)
	tl := &timeline{created: created, first: created, at: make([]time.Time, len(it.Transitions)), to: make([]string, len(it.Transitions))}
	for i, tr := range it.Transitions {
		tl.at[i], _ = time.Parse(workitem.TimeFormat, tr.At)
		tl.to[i] = tr.To
		if tl.at[i].Before(tl.first) {
			tl.first = tl.at[i]
		}
	}
	return tl
}

// timelines are the items' timelines, built once a call and only read after,
// so the sections that run at once may share them.
type timelines map[*workitem.Item]*timeline

// newTimelines parses the timeline of each of the items.
func newTimelines(items []*workitem.Item) timelines {
	tl := make(timelines, len(items))
	for _, it := range items {
		if tl[it] == nil {
			tl[it] = newTimeline(it)
		}
	}
	return tl
}

// of is the item's timeline, parsed now when it was not among the items the
// timelines were built from.
func (tl timelines) of(it *workitem.Item) *timeline {
	if t := tl[it]; t != nil {
		return t
	}
	return newTimeline(it)
}

// dayStates is each of a list of items' state at the end of one day after
// another, the days given in order, so that a section laid out by the day
// reads each transition once rather than once a day (S-0608). It reads as
// stateAt does: the state entered by the last of the transitions up to the
// first one after the day's end, the workflow's initial state before any, and
// "" before the item was created.
type dayStates struct {
	lines []*timeline
	next  []int // each item's first transition not yet passed
	// first is the earliest time any of the items records, zero with none.
	first time.Time
	// initial is the workflow's initial state.
	initial string
}

// newDayStates starts the items' states before their first day.
func newDayStates(flow workflow.Workflow, items []*workitem.Item, tl timelines) *dayStates {
	s := &dayStates{lines: make([]*timeline, len(items)), next: make([]int, len(items)), initial: initial(flow)}
	for i, it := range items {
		s.lines[i] = tl.of(it)
		if f := s.lines[i].first; i == 0 || f.Before(s.first) {
			s.first = f
		}
	}
	return s
}

// before reports whether every item was created, and every transition made,
// at or after t, so that a day that ends by t holds no item and no waiting:
// such a day is answered without reading the items.
func (s *dayStates) before(t time.Time) bool {
	return len(s.lines) == 0 || !s.first.Before(t)
}

// at is item i's state at end, the end of a day no earlier than the last one
// asked of it.
func (s *dayStates) at(i int, end time.Time) string {
	tl, k := s.lines[i], s.next[i]
	for k < len(tl.at) && !tl.at[k].After(end) {
		k++
	}
	s.next[i] = k
	switch {
	case tl.created.After(end):
		return ""
	case k == 0:
		return s.initial
	}
	return tl.to[k-1]
}

func burnup(flow workflow.Workflow, items []*workitem.Item, tl timelines, start, now time.Time) []DayPoint {
	first, last := dayRange(items, tl, start, now)
	if first.IsZero() {
		return nil
	}
	states := newDayStates(flow, items, tl)
	var out []DayPoint
	for d := first; !d.After(last); d = d.AddDate(0, 0, 1) {
		end := d.Add(24*time.Hour - time.Second)
		p := DayPoint{Date: d.Format("2006-01-02")}
		for i := range items {
			st := states.at(i, end)
			if st == "" || flow.Kind(st) == workflow.KindCancelled {
				continue
			}
			p.Scope++
			if flow.Kind(st) == workflow.KindAccepted {
				p.Done++
			}
		}
		out = append(out, p)
	}
	return out
}

func cfd(flow workflow.Workflow, items []*workitem.Item, tl timelines, start, now time.Time) []DayPoint {
	first, last := dayRange(items, tl, start, now)
	if first.IsZero() {
		return nil
	}
	states := newDayStates(flow, items, tl)
	columns := flow.Names()
	var out []DayPoint
	for d := first; !d.After(last); d = d.AddDate(0, 0, 1) {
		end := d.Add(24*time.Hour - time.Second)
		p := DayPoint{Date: d.Format("2006-01-02"), Counts: map[string]int{}}
		for _, st := range columns {
			p.Counts[st] = 0
		}
		for i := range items {
			if st := states.at(i, end); st != "" {
				p.Counts[st]++
			}
		}
		out = append(out, p)
	}
	return out
}

func aging(flow workflow.Workflow, items []*workitem.Item, per map[string]ItemMetrics, p85 float64) []AgingItem {
	var out []AgingItem
	for _, it := range items {
		if !inWork(flow, it.Status) {
			continue
		}
		m := per[it.ID]
		age := 0.0
		if m.Age != nil {
			age = *m.Age
		}
		out = append(out, AgingItem{ID: it.ID, Title: it.Title, Status: it.Status, Age: age, OverP85: p85 > 0 && age > p85,
			Blocked: it.IsBlocked(), Nature: it.Nature, Parent: it.Parent, AgeHuman: Human(age)})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Age > out[j].Age })
	return out
}

// initial is the name of the workflow's initial state, the one items are
// created in.
func initial(flow workflow.Workflow) string {
	s, _ := flow.Initial()
	return s.Name
}

// entered is the state the first transition of a story that gives effect
// moves it to, empty with none: for the commit effect, the state a story is
// committed to, ready; for the pull effect, the one it is started in,
// in-progress.
func entered(flow workflow.Workflow, effect string) string {
	t, _ := flow.WithEffect(workflow.TypeStory, effect)
	return t.To
}

// sameState reports whether name is state, or an alias of it.
func sameState(flow workflow.Workflow, name, state string) bool {
	s, ok := flow.State(name)
	return ok && s.Name == state
}

// inWork reports whether state is of the active or the waiting kind: the
// item is in progress or in review.
func inWork(flow workflow.Workflow, state string) bool {
	k := flow.Kind(state)
	return k == workflow.KindActive || k == workflow.KindWaiting
}

// closed reports whether state is of the accepted or the cancelled kind.
func closed(flow workflow.Workflow, state string) bool {
	k := flow.Kind(state)
	return k == workflow.KindAccepted || k == workflow.KindCancelled
}

// completedAt is when the item closed: its last transition while its state
// is closed, zero while it is open, so an item moved back out of a closed
// state is not completed (ADR-0055).
func completedAt(flow workflow.Workflow, it *workitem.Item) time.Time {
	if !closed(flow, it.Status) || len(it.Transitions) == 0 {
		return time.Time{}
	}
	return parseTime(it.Transitions[len(it.Transitions)-1].At)
}

// firstInto is the time of the item's first move into a state match reports
// true for, zero when it has none.
func firstInto(it *workitem.Item, match func(state string) bool) time.Time {
	for _, tr := range it.Transitions {
		if match(tr.To) {
			return parseTime(tr.At)
		}
	}
	return time.Time{}
}

// firstOfKind is the time of the item's first move into a state of kind,
// zero when it has none.
func firstOfKind(flow workflow.Workflow, it *workitem.Item, kind string) time.Time {
	return firstInto(it, func(s string) bool { return flow.Kind(s) == kind })
}

// firstIn is the time of the item's first move into state, zero when it has
// none.
func firstIn(flow workflow.Workflow, it *workitem.Item, state string) time.Time {
	return firstInto(it, func(s string) bool { return sameState(flow, s, state) })
}

// Human renders seconds as a short duration: 45m, 3h, 2d5h.
func Human(seconds float64) string {
	d := time.Duration(seconds * float64(time.Second))
	switch {
	case d < time.Minute:
		return "0m"
	case d < time.Hour:
		return itoa(int(d.Minutes())) + "m"
	case d < 24*time.Hour:
		h := int(d.Hours())
		mm := int(d.Minutes()) % 60
		if mm == 0 {
			return itoa(h) + "h"
		}
		return itoa(h) + "h" + itoa(mm) + "m"
	default:
		days := int(d.Hours()) / 24
		h := int(d.Hours()) % 24
		if h == 0 {
			return itoa(days) + "d"
		}
		return itoa(days) + "d" + itoa(h) + "h"
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var b []byte
	for n > 0 {
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
	}
	if neg {
		b = append([]byte{'-'}, b...)
	}
	return string(b)
}
