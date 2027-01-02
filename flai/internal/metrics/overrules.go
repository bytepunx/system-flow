package metrics

import (
	"slices"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/threads"
)

// Overrules is how often the operator overruled the delegate's decisions of
// the window, for each class of decision and over them all (S-1143,
// ADR-0438).
type Overrules struct {
	// Classes are the classes of manifest.DelegateClasses, in their order, each
	// there whether or not it has a decision.
	Classes []ClassOverrules `json:"classes"`
	// Total counts each decision once. One of several classes is in each of
	// them, and one of no class flai knows is here alone, so the classes need
	// not add up to it.
	Total OverruleCounts `json:"total"`
}

// ClassOverrules is the decisions of one class.
type ClassOverrules struct {
	Class string `json:"class"`
	OverruleCounts
}

// OverruleCounts is a number of decisions and how many of them are overruled.
// Rate is the second over the first, not rounded, and nil with no decision,
// where 0 would say that the operator agreed.
type OverruleCounts struct {
	Decisions int      `json:"decisions"`
	Overruled int      `json:"overruled"`
	Rate      *float64 `json:"rate,omitempty"`
}

// overrules counts the delegate's decisions on ths made from start to now, both
// included, and those of them overruled by now. Each is counted by its own
// time, so an overrule stays with its decision however much later it came.
func overrules(ths []*threads.Thread, start, now time.Time) Overrules {
	var out Overrules
	for _, name := range manifest.DelegateClassNames() {
		out.Classes = append(out.Classes, ClassOverrules{Class: name})
	}
	within := func(e threads.Entry, from time.Time) bool {
		at := parseTime(e.At)
		return !at.IsZero() && !at.Before(from) && !at.After(now)
	}
	for _, th := range ths {
		for _, d := range th.Decisions() {
			if !within(d.Entry, start) {
				continue
			}
			overruled := d.OverruledBy != nil && within(*d.OverruledBy, time.Time{})
			out.Total.add(overruled)
			for i := range out.Classes {
				if c := &out.Classes[i]; slices.Contains(d.Entry.Decision.Classes, c.Class) {
					c.add(overruled)
				}
			}
		}
	}
	return out
}

// add counts one decision more, and works out the rate again.
func (c *OverruleCounts) add(overruled bool) {
	c.Decisions++
	if overruled {
		c.Overruled++
	}
	rate := float64(c.Overruled) / float64(c.Decisions)
	c.Rate = &rate
}
