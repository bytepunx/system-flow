package metrics

import (
	"math"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/mergequeue"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
	"github.com/bytepunx/system-flow/flai/internal/workflow"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// The serve journal's job methods a validation is read from (ADR-0396 §2).
const (
	resolveJobMethod = "resolve.job"
	stateJobMethod   = "state.job"
)

// The send-back causes, in the order they are judged (ADR-0396 §4).
const (
	CauseConflict = "conflict"
	CauseQueue    = "queue"
	CauseKluster  = "kluster"
	CauseReview   = "review"
	CauseSuite    = "suite"
	CauseHand     = "hand"
)

// causeWindow is how long before a send-back a conflict log or queue log
// line of its story names its cause.
const causeWindow = 60 * time.Second

// Rework is, per ISO week of the window, the stories landed, the
// revalidations of stories waiting for their acceptance by who asked and how
// they ended, the send-backs out of waiting by cause, the agent time from each
// send-back to the story's return, and the job time of the revalidations
// (ADR-0396, metrics.md § Rework (E-0041)).
type Rework struct {
	Weeks []ReworkWeek `json:"weeks"`
}

// ReworkWeek is the rework counted in one ISO week. Revalidations,
// RevalidationsPerLanded, JobSeconds, and Repeated are nil when the journal
// or the queue log could not be read, or the host has no journal; SentBack is
// nil when the conflict log or the queue log could not be read.
// RevalidationsPerLanded is nil too in a week with nothing landed.
type ReworkWeek struct {
	Week                   string           `json:"week"`
	Start                  string           `json:"start"`
	Landed                 int              `json:"landed"`
	Revalidations          *Revalidations   `json:"revalidations,omitempty"`
	RevalidationsPerLanded *float64         `json:"revalidations_per_landed,omitempty"`
	SentBack               *SentBackCauses  `json:"sent_back,omitempty"`
	ReworkSeconds          int64            `json:"rework_seconds"`
	JobSeconds             *int64           `json:"job_seconds,omitempty"`
	Repeated               *[]RepeatedStory `json:"repeated,omitempty"`
}

// Revalidations counts revalidations, in all, by who asked, and by how they
// ended.
type Revalidations struct {
	Total   int             `json:"total"`
	By      RequesterCounts `json:"by"`
	Outcome OutcomeCounts   `json:"outcome"`
}

// RequesterCounts counts revalidations by who asked: flai on its own, the
// orchestrator, the operator (the manifest's owner), and any other name.
type RequesterCounts struct {
	Flai         int `json:"flai"`
	Orchestrator int `json:"orchestrator"`
	Operator     int `json:"operator"`
	Agent        int `json:"agent"`
}

// OutcomeCounts counts revalidations by their verdict.
type OutcomeCounts struct {
	Passed      int `json:"passed"`
	Stopped     int `json:"stopped"`
	Failed      int `json:"failed"`
	Interrupted int `json:"interrupted"`
}

// SentBackCauses counts send-backs, in all and by cause.
type SentBackCauses struct {
	Total    int `json:"total"`
	Conflict int `json:"conflict"`
	Suite    int `json:"suite"`
	Kluster  int `json:"kluster"`
	Queue    int `json:"queue"`
	Review   int `json:"review"`
	Hand     int `json:"hand"`
}

// RepeatedStory is a story landed in a week with three or more
// revalidations over its whole history.
type RepeatedStory struct {
	ID            string `json:"id"`
	Revalidations int    `json:"revalidations"`
}

// ItemRework is a story's rework over the events of the window.
// Revalidations and JobSeconds are nil where the week's are, and SentBack
// where the week's is.
type ItemRework struct {
	Revalidations *int            `json:"revalidations,omitempty"`
	SentBack      *SentBackCauses `json:"sent_back,omitempty"`
	ReworkSeconds int64           `json:"rework_seconds"`
	JobSeconds    *int64          `json:"job_seconds,omitempty"`
}

// add counts one send-back of cause.
func (s *SentBackCauses) add(cause string) {
	s.Total++
	switch cause {
	case CauseConflict:
		s.Conflict++
	case CauseSuite:
		s.Suite++
	case CauseKluster:
		s.Kluster++
	case CauseQueue:
		s.Queue++
	case CauseReview:
		s.Review++
	default:
		s.Hand++
	}
}

// add counts one revalidation asked for by requester that ended with verdict.
func (r *Revalidations) add(requester, verdict string) {
	r.Total++
	switch requester {
	case "flai":
		r.By.Flai++
	case "orchestrator":
		r.By.Orchestrator++
	case "operator":
		r.By.Operator++
	default:
		r.By.Agent++
	}
	switch verdict {
	case "passed":
		r.Outcome.Passed++
	case "stopped":
		r.Outcome.Stopped++
	case "failed":
		r.Outcome.Failed++
	case "interrupted":
		r.Outcome.Interrupted++
	}
}

// validation is one verification job of one story: the story's canonical
// ID, when it started and ended, who asked and how it ended, its seconds of
// job time for the story and for its week, and, for a state job, the state
// its detail says it was started on entering.
type validation struct {
	story          string
	start, end     time.Time
	requester      string
	verdict        string
	storySeconds   float64
	weekSeconds    float64
	run            string // a queue run's key, so that its week counts its time once
	enteringState  string
	stateJobMethod bool
}

// reworkInputs are what the rework section reads beside the items.
type reworkInputs struct {
	journal         *CloseOutJournal
	owner           string
	conflicts       []storygit.Conflict
	conflictsBroken bool
	queue           []mergequeue.Event
	queueBroken     bool
}

// reworkInputsOf takes the rework section's inputs from opt.
func reworkInputsOf(opt Options) reworkInputs {
	in := reworkInputs{journal: opt.CloseOuts, owner: opt.Owner, conflicts: opt.Conflicts, conflictsBroken: opt.ConflictsUnreadable, queueBroken: opt.QueueUnreadable}
	if opt.QueueLogged {
		in.queue = opt.QueueEvents
	}
	return in
}

// waitingStates are the states where a story waits for its acceptance: those
// the acceptance leaves from, and those of the waiting kind before one of
// them in the workflow's order (ADR-0396 §1).
func waitingStates(flow workflow.Workflow) (waiting, acceptFrom map[string]bool) {
	waiting, acceptFrom = map[string]bool{}, map[string]bool{}
	last := -1
	for _, s := range flow.AcceptFrom(workitem.Story) {
		acceptFrom[s] = true
		waiting[s] = true
		for i, st := range flow.States {
			if st.Name == s {
				last = max(last, i)
			}
		}
	}
	for i, st := range flow.States {
		if i < last && st.Kind == workflow.KindWaiting {
			waiting[st.Name] = true
		}
	}
	return waiting, acceptFrom
}

// storyStep is one transition of a story, its state canonical.
type storyStep struct {
	to string
	at time.Time
}

// storyLine is a story's transitions, oldest first, and its move notes'
// reasons by time and state.
type storyLine struct {
	id      string
	steps   []storyStep
	reasons map[string]string
}

// moveNote is a move note a move with a reason appends to an item's Notes.
var moveNote = regexp.MustCompile(`(?m)^- (\S+): moved to (\S+): (.*)$`)

// newStoryLine reads its transitions and move notes, each state named by
// its canonical name in flow.
func newStoryLine(flow workflow.Workflow, it *workitem.Item) storyLine {
	l := storyLine{id: workitem.CanonicalID(it.ID), reasons: map[string]string{}}
	canon := func(s string) string {
		if st, ok := flow.State(s); ok {
			return st.Name
		}
		return s
	}
	for _, tr := range it.Transitions {
		l.steps = append(l.steps, storyStep{to: canon(tr.To), at: parseTime(tr.At)})
	}
	for _, m := range moveNote.FindAllStringSubmatch(it.Body, -1) {
		l.reasons[m[1]+" "+canon(m[2])] = strings.TrimSpace(m[3])
	}
	return l
}

// stateAt is the story's state at t, its last transition at or before t,
// and when it moved there; empty before its first.
func (l storyLine) stateAt(t time.Time) (string, time.Time) {
	state, since := "", time.Time{}
	for _, s := range l.steps {
		if s.at.After(t) {
			break
		}
		state, since = s.to, s.at
	}
	return state, since
}

// sendBack is one send-back of a story: when, its cause, and its rework
// seconds, with returned false when the story has not come back yet.
type sendBack struct {
	story    string
	at       time.Time
	cause    string
	seconds  float64
	returned bool
}

// sendBacks are the send-backs of l out of a waiting state, each with its
// cause and its rework time (ADR-0396 §4, §5).
func (l storyLine) sendBacks(flow workflow.Workflow, waiting map[string]bool, conflicts []storygit.Conflict, queue []mergequeue.Event) []sendBack {
	var out []sendBack
	for i := 1; i < len(l.steps); i++ {
		from, s := l.steps[i-1].to, l.steps[i]
		if !waiting[from] || !flow.Gives(workitem.Story, from, s.to, workflow.EffectSendBack) {
			continue
		}
		b := sendBack{story: l.id, at: s.at}
		b.cause = sendBackCause(l.id, s.at, l.reasons[s.at.Format(workitem.TimeFormat)+" "+s.to], conflicts, queue)
		for _, n := range l.steps[i+1:] {
			if waiting[n.to] {
				b.seconds, b.returned = n.at.Sub(s.at).Seconds(), true
				break
			}
		}
		out = append(out, b)
	}
	return out
}

// rebaseStopped is a reason that says a rebase stopped.
var rebaseStopped = regexp.MustCompile(`rebase of .* stopped`)

// sendBackCause is the cause of story's send-back at at with reason, the
// first of ADR-0396 §4's table that holds.
func sendBackCause(story string, at time.Time, reason string, conflicts []storygit.Conflict, queue []mergequeue.Event) string {
	near := func(t time.Time) bool { return !t.After(at) && at.Sub(t) <= causeWindow }
	if strings.Contains(reason, "stopped on conflicts") || strings.Contains(reason, "could not rebase") || rebaseStopped.MatchString(reason) {
		return CauseConflict
	}
	for _, c := range conflicts {
		if (c.Where == storygit.WhereAccept || c.Where == storygit.WhereResolve) && workitem.CanonicalID(c.Story) == story && near(c.At.UTC()) {
			return CauseConflict
		}
	}
	if strings.HasPrefix(reason, "merge queue batch") {
		return CauseQueue
	}
	for _, e := range queue {
		if e.Event == mergequeue.EventSentBack && near(e.At.UTC()) && slices.ContainsFunc(e.Stories, func(s string) bool { return workitem.CanonicalID(s) == story }) {
			return CauseQueue
		}
	}
	switch {
	case strings.HasPrefix(reason, "flai serve's kluster") || strings.HasPrefix(reason, "flai serve's checks of"):
		return CauseKluster
	case strings.Contains(reason, "required check") || strings.Contains(reason, "requested changes"):
		return CauseReview
	case strings.HasPrefix(reason, "rebase and resolve job") || strings.HasPrefix(reason, "state job"):
		return CauseSuite
	}
	return CauseHand
}

// requester is who asked for a job with by: flai, the orchestrator, the
// operator when by is owner, or an agent.
func requester(by, owner string) string {
	switch {
	case by == "flai", by == "orchestrator":
		return by
	case owner != "" && by == owner:
		return "operator"
	}
	return "agent"
}

// jobFields are the story and the job's ID a journal entry's detail names:
// its first word, and the word after job.
func jobFields(detail string) (story, job string) {
	words := strings.Fields(detail)
	if len(words) == 0 {
		return "", ""
	}
	story = strings.TrimSuffix(words[0], ":")
	for i, w := range words[:len(words)-1] {
		if w == "job" {
			job = strings.TrimSuffix(words[i+1], ":")
			break
		}
	}
	return workitem.CanonicalID(story), job
}

// enteringState is the state a state job's detail says it was started on
// entering, empty when it says none.
func enteringState(detail string) string {
	_, rest, ok := strings.Cut(detail, " on entering ")
	if !ok {
		return ""
	}
	if f := strings.Fields(rest); len(f) > 0 {
		return strings.TrimSuffix(f[0], ":")
	}
	return ""
}

// journalValidations are the validations of the journal's project, those
// answered from the record left out (ADR-0396 §3).
func journalValidations(j CloseOutJournal, owner string) []validation {
	root := filepath.Clean(j.Root)
	methods := []string{closeOutMethod, resolveJobMethod, stateJobMethod}
	ours := func(e JournalEntry) bool {
		return e.Action == closeOutAction && slices.Contains(methods, e.Method) && filepath.Clean(e.Root) == root
	}
	started := map[string]time.Time{}
	for _, e := range j.Entries {
		if ours(e) && e.Outcome == "started" {
			if _, job := jobFields(e.Detail); job != "" {
				started[e.Method+" "+job] = e.At.UTC()
			}
		}
	}
	var out []validation
	for _, e := range j.Entries {
		if !ours(e) || (e.Outcome != "done" && e.Outcome != "failed") || strings.HasPrefix(e.Detail, closeOutFromRecord) {
			continue
		}
		story, job := jobFields(e.Detail)
		if story == "" {
			continue
		}
		end := e.At.UTC()
		v := validation{story: story, end: end, start: end, requester: requester(e.By, owner), verdict: e.Verdict, stateJobMethod: e.Method == stateJobMethod}
		if e.DurationMS != nil {
			v.storySeconds = float64(*e.DurationMS) / 1000
			v.weekSeconds = v.storySeconds
			v.start = end.Add(-time.Duration(*e.DurationMS) * time.Millisecond)
		}
		if t, ok := started[e.Method+" "+job]; ok && job != "" {
			v.start = t
		}
		if v.stateJobMethod {
			v.enteringState = enteringState(e.Detail)
		}
		out = append(out, v)
	}
	return out
}

// queueValidations are the merge queue's verification runs, one validation
// for each story a run holds (ADR-0396 §3, §5).
func queueValidations(events []mergequeue.Event, owner string) []validation {
	var out []validation
	lastOf := map[string]time.Time{}  // a batch's line a run starts at
	enqueuedBy := map[string]string{} // a story's latest enqueuer
	for i, e := range events {
		at := e.At.UTC()
		switch e.Event {
		case mergequeue.EventEnqueued:
			for _, s := range e.Stories {
				enqueuedBy[workitem.CanonicalID(s)] = e.By
			}
		case mergequeue.EventBatchBuilt, mergequeue.EventBisected:
			lastOf[e.Batch] = at
		case mergequeue.EventVerified, mergequeue.EventStepVerified:
			start, ok := lastOf[e.Batch]
			if !ok {
				start = at
			}
			verdict := "failed"
			if e.Passed != nil && *e.Passed {
				verdict = "passed"
			}
			secs := at.Sub(start).Seconds()
			run := e.Batch + " " + at.Format(time.RFC3339) + " " + itoa(i)
			for _, s := range e.Stories {
				id := workitem.CanonicalID(s)
				out = append(out, validation{story: id, start: start, end: at, requester: requester(enqueuedBy[id], owner), verdict: verdict,
					storySeconds: secs / float64(len(e.Stories)), weekSeconds: secs, run: run})
			}
			if e.Event == mergequeue.EventStepVerified {
				lastOf[e.Batch] = at
			}
		}
	}
	return out
}

// revalidations are the validations that start while their story waits for
// its acceptance, save the state job a story enters a state the acceptance
// leaves from with, the first of that stretch (ADR-0396 §3).
func revalidations(vs []validation, lines map[string]storyLine, waiting, acceptFrom map[string]bool) []validation {
	sort.SliceStable(vs, func(i, j int) bool { return vs[i].start.Before(vs[j].start) })
	entered := map[string]bool{} // story and stretch whose entry job is seen
	var out []validation
	for _, v := range vs {
		l, ok := lines[v.story]
		if !ok {
			continue
		}
		state, since := l.stateAt(v.start)
		if !waiting[state] {
			continue
		}
		if v.stateJobMethod && acceptFrom[state] && v.enteringState == state {
			key := v.story + " " + since.Format(time.RFC3339)
			if !entered[key] {
				entered[key] = true
				continue
			}
		}
		out = append(out, v)
	}
	return out
}

// rework counts the rework section over the stories of all, in the ISO weeks
// from the one that holds start to the one that holds now, and returns beside
// it each story's rework over the window, by its ID as the items name it
// (ADR-0396, metrics.md § Rework (E-0041)).
func rework(flow workflow.Workflow, all []*workitem.Item, in reworkInputs, start, now time.Time) (*Rework, map[string]*ItemRework) {
	out := &Rework{Weeks: []ReworkWeek{}}
	at := map[string]int{}
	for i, m := 0, monday(start); !m.After(now); i, m = i+1, m.AddDate(0, 0, 7) {
		y, w := m.ISOWeek()
		at[weekKey(y, w)] = i
		out.Weeks = append(out.Weeks, ReworkWeek{Week: weekKey(y, w), Start: m.Format("2006-01-02")})
	}
	week := func(t time.Time) int {
		t = t.UTC()
		if t.IsZero() || t.Before(start) || t.After(now) {
			return -1
		}
		y, w := t.ISOWeek()
		if i, ok := at[weekKey(y, w)]; ok {
			return i
		}
		return -1
	}
	waiting, acceptFrom := waitingStates(flow)
	lines := map[string]storyLine{}
	ids := map[string]string{}
	for _, it := range all {
		if it.Type != workitem.Story {
			continue
		}
		l := newStoryLine(flow, it)
		lines[l.id], ids[l.id] = l, it.ID
	}
	revalidated := in.journal != nil && !in.queueBroken
	causes := !in.conflictsBroken && !in.queueBroken
	items := map[string]*ItemRework{}
	item := func(story string) *ItemRework {
		r, ok := items[story]
		if !ok {
			r = &ItemRework{}
			if revalidated {
				r.Revalidations, r.JobSeconds = new(int), new(int64)
			}
			if causes {
				r.SentBack = &SentBackCauses{}
			}
			items[story] = r
		}
		return r
	}

	// landed
	landedIn := map[int][]string{}
	for id, l := range lines {
		for _, s := range l.steps {
			if flow.Kind(s.to) == workflow.KindAccepted {
				if i := week(s.at); i >= 0 {
					out.Weeks[i].Landed++
					landedIn[i] = append(landedIn[i], id)
				}
				break
			}
		}
	}

	// send-backs
	for _, l := range lines {
		for _, b := range l.sendBacks(flow, waiting, in.conflicts, in.queue) {
			i := week(b.at)
			if i < 0 {
				continue
			}
			wk, r := &out.Weeks[i], item(b.story)
			if causes {
				if wk.SentBack == nil {
					wk.SentBack = &SentBackCauses{}
				}
				wk.SentBack.add(b.cause)
				r.SentBack.add(b.cause)
			}
			if b.returned {
				wk.ReworkSeconds += int64(math.Round(b.seconds))
				r.ReworkSeconds += int64(math.Round(b.seconds))
			}
		}
	}
	if causes {
		for i := range out.Weeks {
			if out.Weeks[i].SentBack == nil {
				out.Weeks[i].SentBack = &SentBackCauses{}
			}
		}
	}
	if !revalidated {
		return out, byItemID(items, ids)
	}

	// revalidations
	vs := journalValidations(*in.journal, in.owner)
	vs = append(vs, queueValidations(in.queue, in.owner)...)
	revs := revalidations(vs, lines, waiting, acceptFrom)
	ever := map[string]int{}
	weekSecs := make([]float64, len(out.Weeks))
	storySecs := map[string]float64{}
	runSeen := map[string]bool{}
	for i := range out.Weeks {
		out.Weeks[i].Revalidations = &Revalidations{}
	}
	for _, v := range revs {
		ever[v.story]++
		i := week(v.end)
		if i < 0 {
			continue
		}
		out.Weeks[i].Revalidations.add(v.requester, v.verdict)
		if v.run == "" || !runSeen[v.run] {
			weekSecs[i] += v.weekSeconds
			runSeen[v.run] = v.run != ""
		}
		r := item(v.story)
		*r.Revalidations++
		storySecs[v.story] += v.storySeconds
	}
	for story, s := range storySecs {
		*items[story].JobSeconds = int64(math.Round(s))
	}
	for i := range out.Weeks {
		wk := &out.Weeks[i]
		js := int64(math.Round(weekSecs[i]))
		wk.JobSeconds = &js
		if wk.Landed > 0 {
			per := float64(wk.Revalidations.Total) / float64(wk.Landed)
			wk.RevalidationsPerLanded = &per
		}
		rep := []RepeatedStory{}
		for _, id := range landedIn[i] {
			if n := ever[id]; n >= 3 {
				rep = append(rep, RepeatedStory{ID: id, Revalidations: n})
			}
		}
		sort.Slice(rep, func(a, b int) bool {
			if rep[a].Revalidations != rep[b].Revalidations {
				return rep[a].Revalidations > rep[b].Revalidations
			}
			return rep[a].ID < rep[b].ID
		})
		wk.Repeated = &rep
	}
	return out, byItemID(items, ids)
}

// byItemID keys each story's rework by its ID as the items name it.
func byItemID(items map[string]*ItemRework, ids map[string]string) map[string]*ItemRework {
	out := make(map[string]*ItemRework, len(items))
	for story, r := range items {
		out[ids[story]] = r
	}
	return out
}
