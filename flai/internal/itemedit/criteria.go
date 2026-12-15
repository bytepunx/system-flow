package itemedit

import (
	"fmt"
	"slices"
	"strings"

	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// Criterion is one checkbox of a body's acceptance criteria.
type Criterion struct {
	N      int    `json:"n"`    // 1-based, in the order the boxes appear
	Text   string `json:"text"` // the words after the box
	Ticked bool   `json:"ticked"`
	// Waived is the operator's approval that the story goes to review with it
	// unticked (S-0969, ADR-0379); none on a ticked one, which needs none.
	Waived *workitem.Waiver `json:"waived,omitempty"`
}

// Criteria lists a body's acceptance criteria, numbered from 1; none is an
// empty list. It knows the body alone, so it gives no waiver: CriteriaOf does.
func Criteria(body string) []Criterion {
	return CriteriaOf(body, nil)
}

// CriteriaOf is Criteria with each unticked criterion's waiver, of waivers.
func CriteriaOf(body string, waivers []workitem.Waiver) []Criterion {
	out := []Criterion{}
	for _, b := range workitem.Boxes(body) {
		c := Criterion{N: b.N, Text: b.Text, Ticked: b.Ticked}
		if !c.Ticked {
			c.Waived = workitem.WaiverOf(waivers, c.Text)
		}
		out = append(out, c)
	}
	return out
}

// Tick returns body with the acceptance criteria numbered in tick ticked and
// those in untick unticked, and every other byte as it was. A box already
// ticked as [X] and ticked again keeps its capital.
func Tick(body string, tick, untick []int) (string, error) {
	ms := workitem.Boxes(body)
	if len(ms) == 0 {
		return "", invalid("there are no acceptance criteria with a checkbox to tick: write them under ## Acceptance criteria as lines \"- [ ] what is true when it is done\"")
	}
	if len(tick) == 0 && len(untick) == 0 {
		return "", invalid("name the acceptance criteria to tick or untick by their numbers, which flai criteria list shows")
	}
	set := map[int]bool{}
	for _, l := range []struct {
		ns []int
		to bool
	}{{tick, true}, {untick, false}} {
		for _, n := range l.ns {
			if n < 1 || n > len(ms) {
				return "", invalid("there is no acceptance criterion %d: there are %d, numbered 1 to %d as flai criteria list shows them", n, len(ms), len(ms))
			}
			if to, ok := set[n]; ok && to != l.to {
				return "", invalid("acceptance criterion %d is both to tick and to untick: name it once", n)
			}
			set[n] = l.to
		}
	}
	b := []byte(body)
	for _, m := range ms {
		to, ok := set[m.N]
		switch {
		case !ok || to == m.Ticked:
		case to:
			b[m.At] = 'x'
		default:
			b[m.At] = ' '
		}
	}
	return string(b), nil
}

// WaiversEdit waives acceptance criteria of a story, or ends their waivers,
// by the numbers flai criteria list shows (S-0969, ADR-0379). Who may is the
// caller's to judge: only the operator waives.
type WaiversEdit struct {
	Waive  []int
	Reason string // why, one line, for each in Waive
	// Unwaive ends waivers; a criterion with none stays as it is.
	Unwaive []int
}

// applyWaivers makes the edit on the item and reports whether it changed the
// item's waivers. Waiving a waived criterion again replaces its reason, and
// who gave it and when; a write drops the waivers whose words no criterion
// has any more.
func applyWaivers(it *workitem.Item, e WaiversEdit, by, at string) (bool, error) {
	if !workitem.Carries(it.Type, "waivers") {
		return false, invalid("%s is %s %s; only a story's acceptance criteria are waived, since only a story goes to review", it.ID, article(it.Type), it.Type)
	}
	boxes := workitem.Boxes(it.Body)
	if len(boxes) == 0 {
		return false, invalid("%s has no acceptance criteria with a checkbox to waive", it.ID)
	}
	if len(e.Waive) == 0 && len(e.Unwaive) == 0 {
		return false, invalid("name the acceptance criteria to waive or unwaive by their numbers, which flai criteria list shows")
	}
	reason := strings.TrimSpace(e.Reason)
	if len(e.Waive) > 0 {
		switch {
		case reason == "":
			return false, invalid("a waiver needs a reason: say why %s may go to review with the criterion unticked", it.ID)
		case strings.ContainsAny(reason, "\r\n"):
			return false, invalid("a waiver's reason is one line")
		}
	}
	for _, n := range slices.Concat(e.Waive, e.Unwaive) {
		if n < 1 || n > len(boxes) {
			return false, invalid("there is no acceptance criterion %d: there are %d, numbered 1 to %d as flai criteria list shows them", n, len(boxes), len(boxes))
		}
	}
	next := slices.Clone(it.Waivers)
	drop := func(words string) {
		next = slices.DeleteFunc(next, func(w workitem.Waiver) bool { return w.Criterion == words })
	}
	changed := false
	for _, n := range e.Unwaive {
		if slices.Contains(e.Waive, n) {
			return false, invalid("acceptance criterion %d is both to waive and to unwaive: name it once", n)
		}
		if words := boxes[n-1].Text; workitem.WaiverOf(next, words) != nil {
			drop(words)
			changed = true
		}
	}
	for _, n := range e.Waive {
		b := boxes[n-1]
		if b.Ticked {
			return false, invalid("acceptance criterion %d is ticked, so it needs no waiver", n)
		}
		if was := workitem.WaiverOf(next, b.Text); was != nil && was.Reason == reason {
			continue
		}
		drop(b.Text)
		next = append(next, workitem.Waiver{Criterion: b.Text, Reason: reason, By: by, At: at})
		changed = true
	}
	if !changed {
		return false, nil
	}
	it.Waivers = workitem.LiveWaivers(next, it.Body)
	return true, nil
}

func article(typ string) string {
	if typ == workitem.Epic {
		return "an"
	}
	return "a"
}

// WaivedBy says who waived a criterion, when, and why, for a person.
func WaivedBy(w workitem.Waiver) string {
	return fmt.Sprintf("waived by %s at %s: %s", w.By, w.At, w.Reason)
}
