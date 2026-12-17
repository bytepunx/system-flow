package serve

import (
	"fmt"
	"slices"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/itemedit"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// planRetry is how long after a planner run that failed its item is a
// planning candidate again, though it has not changed since.
const planRetry = time.Hour

// PlanCandidates are the epics and stories the planner should plan in repo's
// project at now, as flai plan --candidates lists them, with those st, what
// flai serve's runs on this host left, keeps back.
func PlanCandidates(repo *workitem.Repo, st AgentState, now time.Time) (workitem.PlanCandidates, error) {
	items, err := repo.List(true)
	if err != nil {
		return workitem.PlanCandidates{}, err
	}
	return planCandidates(repo, items, st, now)
}

// planCandidates is PlanCandidates among items, repo's, archived included.
func planCandidates(repo *workitem.Repo, items []*workitem.Item, st AgentState, now time.Time) (workitem.PlanCandidates, error) {
	asked, err := operatorWroteSince(repo, items, st)
	if err != nil {
		return workitem.PlanCandidates{}, err
	}
	return workitem.PlanCandidatesIn(repo.Flow(), items, planHeld(repo, items, st, asked, now), asked), nil
}

// planHeld is why each epic and story st's planner runs keep from being a
// candidate at now, judged among items: a planner runs for it now, or its
// start waits for its agent image or for the project's HTTP MCP server, which
// its harness reaches flai through, or its newest planner run ended asking on
// a thread whose last word is still the planner's. A story is kept back too
// while a planner runs for its epic. Each is kept back as well when its newest
// planner run has ended and it has not changed since (changedSince), so that
// a planner that could not finish is not started again until something changes
// (S-0328, ADR-0119); for an epic, a change of a story under it is one. A run
// that failed, as one that could not be started or that the harness's usage
// limit ended, keeps its item back so for planRetry alone. An entry of the
// operator's since, in asked, is a change too (S-0524, ADR-0222). A run that
// has not ended but whose process is gone is neither running nor ended: flai
// serve settles it at its next look.
func planHeld(repo *workitem.Repo, items []*workitem.Item, st AgentState, asked map[string]workitem.PlanAsked, now time.Time) map[string]string {
	out := map[string]string{}
	byID := itemsByID(items)
	under := map[string][]*workitem.Item{}
	for _, it := range items {
		if it.Type == workitem.Story && it.Parent != "" {
			under[it.Parent] = append(under[it.Parent], it)
		}
	}
	notices := itemedit.Notices(repo)
	running := map[string]string{}
	for id, run := range st.Plans {
		typ := workitem.TypeOfID(id)
		if run == nil || (typ != workitem.Epic && typ != workitem.Story) {
			continue
		}
		if run.running() {
			running[id] = fmt.Sprintf("(pid %d, started %s)", run.PID, run.Started)
			out[id] = "a planner runs for it now " + running[id]
			continue
		}
		if run.startHeld() {
			out[id] = "its planner's start waits for its agent image"
			if run.mcpHeld() {
				out[id] = "its planner's start waits for the project's HTTP MCP server, which its harness reaches flai through"
			}
			continue
		}
		if asked := plannerAsked(repo, run); asked != "" {
			out[id] = asked
			continue
		}
		if _, wrote := asked[id]; wrote || run.Ended == "" || byID[id] == nil {
			continue
		}
		if slices.ContainsFunc(append([]*workitem.Item{byID[id]}, under[id]...), func(it *workitem.Item) bool { return changedSince(it, run.Ended, notices) }) {
			continue
		}
		if run.Outcome == OutcomeFailed {
			if end, err := time.Parse(time.RFC3339, run.Ended); err == nil && now.Before(end.Add(planRetry)) {
				out[id] = fmt.Sprintf("its planner failed at %s: a planner is not started on it again before %s, or it changes", run.Ended, end.Add(planRetry).UTC().Format(time.RFC3339))
			}
			continue
		}
		out[id] = fmt.Sprintf("its planner ran until %s and it has not changed since: a planner is not started on it again until it does", run.Ended)
	}
	for _, it := range items {
		if _, held := out[it.ID]; held || it.Type != workitem.Story {
			continue
		}
		if pid, ok := running[it.Parent]; ok {
			out[it.ID] = fmt.Sprintf("a planner runs for its epic %s now %s", it.Parent, pid)
		}
	}
	return out
}

// plannerAsked says that run ended asking on a thread whose last word is
// still the planner's, or nothing when it did not.
func plannerAsked(repo *workitem.Repo, run *AgentRun) string {
	if run.Outcome != OutcomeAsked || run.Thread == "" {
		return ""
	}
	th, err := threads.Get(repo, run.Thread)
	if err != nil {
		return ""
	}
	if e := th.Entries(); th.Open() && len(e) > 0 && e[len(e)-1].Author == run.Agent {
		return fmt.Sprintf("its planner asked on %s, which awaits the operator: %s", th.ID, th.Title)
	}
	return ""
}

// operatorWroteSince is, for each epic and story whose newest planner run in
// st has ended, the operator's newest entry after that end on a thread
// anchored on the item or on an item under it, among items: for an epic its
// stories and their tasks, for a story its tasks (S-0524, ADR-0222). An entry
// is the operator's when threads.OperatorName takes its author for the story
// the thread's item is or belongs to. Each names the thread and says who
// wrote there, on what, and when, after the run's end. An entry or an end
// whose time does not read counts for nothing.
func operatorWroteSince(repo *workitem.Repo, items []*workitem.Item, st AgentState) (map[string]workitem.PlanAsked, error) {
	ends := map[string]time.Time{}
	for id, run := range st.Plans {
		if typ := workitem.TypeOfID(id); run == nil || run.Ended == "" || (typ != workitem.Epic && typ != workitem.Story) {
			continue
		}
		if end, err := time.Parse(time.RFC3339, run.Ended); err == nil {
			ends[id] = end
		}
	}
	out := map[string]workitem.PlanAsked{}
	if len(ends) == 0 {
		return out, nil
	}
	byID := map[string]*workitem.Item{}
	for _, it := range items {
		byID[it.ID] = it
	}
	all, err := threads.List(repo)
	if err != nil {
		return nil, err
	}
	newest := map[string]time.Time{}
	for _, th := range all {
		if th.Anchor.Item == "" {
			continue
		}
		on := workitem.CanonicalID(th.Anchor.Item)
		over := []string{on}
		for it := byID[on]; it != nil && it.Parent != ""; it = byID[it.Parent] {
			over = append(over, it.Parent)
		}
		if !slices.ContainsFunc(over, func(id string) bool { _, ok := ends[id]; return ok }) {
			continue
		}
		story := threads.StoryOf(repo, th)
		for _, e := range th.Entries() {
			at, err := time.Parse(time.RFC3339, e.At)
			if err != nil || !threads.OperatorName(repo, story, e.Author) {
				continue
			}
			for _, id := range over {
				end, ok := ends[id]
				if !ok || !at.After(end) {
					continue
				}
				if was, ok := newest[id]; ok && at.Before(was) {
					continue
				}
				newest[id] = at
				out[id] = workitem.PlanAsked{Thread: th.ID, Reason: fmt.Sprintf("planned before; %s wrote on %s (%s) at %s, after its planner ran until %s", e.Author, th.ID, on, e.At, st.Plans[id].Ended)}
			}
		}
	}
	return out, nil
}

// changedSince says whether it was updated after ended, a run's end, by
// anything but flai's own replay of its forecast, which changes no plan
// (ADR-0084). An update the forecast's stamp accounts for is the replay's,
// unless the item also moved or someone else edited it since, as notices tell.
// An item or an end whose time does not read counts as changed, so that it
// is not held for want of a time.
func changedSince(it *workitem.Item, ended string, notices []itemedit.Notice) bool {
	end, err := time.Parse(time.RFC3339, ended)
	if err != nil {
		return true
	}
	after := func(at string) bool {
		t, err := time.Parse(time.RFC3339, at)
		return err != nil || t.After(end)
	}
	if !after(it.Updated) {
		return false
	}
	if it.Forecast.IsZero() || it.Forecast.By != replanBy || it.Forecast.At != it.Updated {
		return true
	}
	return after(it.Created) ||
		slices.ContainsFunc(it.Transitions, func(t workitem.Transition) bool { return after(t.At) }) ||
		slices.ContainsFunc(notices, func(n itemedit.Notice) bool { return n.ID == it.ID && n.By != replanBy && after(n.At) })
}

// unplanned are the IDs of the epics and stories among got, the planning
// candidates, that flai serve starts the planner for on its own under the
// orchestrator's permissions: those that lack a plan, of a type p permits,
// epics first, left unedited for quiet before now, so that one still being
// written is not planned half written. One planned before, for what the
// operator wrote since, is not among them: whether their words ask for
// another plan is the orchestrator's to judge (ADR-0222). Nor is a story whose
// epic's planner waits on the operator, whose answer its plan needs too.
func unplanned(repo *workitem.Repo, got workitem.PlanCandidates, byID map[string]*workitem.Item, st AgentState, p manifest.Permissions, quiet time.Duration, now time.Time) []string {
	var out []string
	for _, c := range got.Candidates {
		it := byID[c.ID]
		switch {
		case it == nil, c.Thread != "":
		case c.Type == workitem.Epic && !p.Allows(manifest.PermitPlanBacklogEpics):
		case c.Type == workitem.Story && !p.Allows(manifest.PermitPlanBacklogStories):
		case c.Type == workitem.Story && st.Plans[it.Parent] != nil && plannerAsked(repo, st.Plans[it.Parent]) != "":
		default:
			if at, err := time.Parse(time.RFC3339, it.Updated); err == nil && now.Before(at.Add(quiet)) {
				continue
			}
			out = append(out, c.ID)
		}
	}
	return out
}
