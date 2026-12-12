package usage

import (
	"math"
	"slices"
	"strings"
)

// A story's sub-agent runs (S-0958, ADR-0370). A run is one Agent tool call,
// or Task as older Claude Code names it, in the story's agents' logs, each
// counted once by its tool call ID; its type is the call's subagent_type, or
// DefaultSubagentType when it names none. The runs are counted per type into
// Usage.Subagents, each type with:
//
//   - its calls: the model calls, each message once, whose ParentCall is one
//     of its runs;
//   - its cost: those calls' share of their session's reported totals by
//     weight, and those no End covered estimated, as a task is given its
//     sub-agents' calls (ADR-0071);
//   - its last: the time of its newest run's tool call.
//
// A sub-agent whose run was not seen, only its calls, is no type's.

// DefaultSubagentType is the type of a sub-agent whose Agent call names none,
// as Claude Code defaults it.
const DefaultSubagentType = "general-purpose"

// TimeFormat is the layout of a Subagent's last run, as front matter writes
// times: UTC to the second.
const TimeFormat = "2006-01-02T15:04:05Z"

// Subagent is what the sub-agent runs of one type spent on a story (S-0958):
// measured on a story from its agents' logs, summed per type on an epic, none
// on a task.
type Subagent struct {
	// Type is the runs' subagent_type.
	Type string `yaml:"type" json:"type"`
	// Runs counts the Agent calls of the type.
	Runs int `yaml:"runs" json:"runs"`
	// Calls counts the model calls of those runs' sub-agents.
	Calls int `yaml:"calls" json:"calls"`
	// Cost is those calls' apportioned cost, in US dollars.
	Cost float64 `yaml:"cost" json:"cost"`
	// Last is when the newest run was started, in TimeFormat; empty when no
	// run's log gave a time.
	Last string `yaml:"last,omitempty" json:"last,omitempty"`
}

// subagents are the record's sub-agent runs by type, in order of type, their
// cost apportioned at rates; nil when it has none.
func (rec *Record) subagents(rates Rates) []Subagent {
	byType := map[string]*Subagent{}
	typeOf := map[string]string{} // a run's tool call ID to its type
	for id, s := range rec.started {
		if s.kind == "" {
			continue
		}
		typeOf[id] = s.kind
		e := byType[s.kind]
		if e == nil {
			e = &Subagent{Type: s.kind}
			byType[s.kind] = e
		}
		e.Runs++
		if !s.at.IsZero() {
			e.Last = max(e.Last, s.at.UTC().Format(TimeFormat))
		}
	}
	if len(byType) == 0 {
		return nil
	}
	for _, c := range rec.calls {
		if kind, ok := typeOf[c.agent]; ok {
			byType[kind].Calls++
		}
	}
	spent := rec.apportion(rates, func(c call) []string {
		if kind, ok := typeOf[c.agent]; ok {
			return []string{kind}
		}
		return nil
	})
	out := make([]Subagent, 0, len(byType))
	for kind, e := range byType {
		e.Cost = spent[kind].Cost()
		out = append(out, *e)
	}
	return tidySubagents(out)
}

// mergeSubagents is a and b added type by type, runs, calls, and cost summed
// and last the newest, in order of type, sharing neither's array; nil when
// both have none.
func mergeSubagents(a, b []Subagent) []Subagent {
	if len(a)+len(b) == 0 {
		return nil
	}
	out := slices.Clone(a)
	for _, s := range b {
		i := slices.IndexFunc(out, func(x Subagent) bool { return x.Type == s.Type })
		if i < 0 {
			out = append(out, s)
			continue
		}
		out[i].Runs += s.Runs
		out[i].Calls += s.Calls
		out[i].Cost += s.Cost
		out[i].Last = max(out[i].Last, s.Last)
	}
	return tidySubagents(out)
}

// tidySubagents sorts entries by type, drops those with no runs, calls, or
// cost, and rounds each cost to a hundredth of a cent; nil when none is
// left.
func tidySubagents(entries []Subagent) []Subagent {
	entries = slices.DeleteFunc(entries, func(s Subagent) bool { return s.Runs == 0 && s.Calls == 0 && s.Cost == 0 })
	if len(entries) == 0 {
		return nil
	}
	for i := range entries {
		entries[i].Cost = math.Round(entries[i].Cost*1e4) / 1e4
	}
	slices.SortFunc(entries, func(a, b Subagent) int { return strings.Compare(a.Type, b.Type) })
	return entries
}
