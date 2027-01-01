package workitem

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// Waiver is the operator's approval of a story with a criterion unticked, on
// its way to review (S-0969, ADR-0379) and to done (S-1070, ADR-0406). It
// ticks nothing. It names the criterion by its words, so that rewording the
// criterion ends it, and lives in the story's front matter, which no edit of
// the body reaches.
type Waiver struct {
	// Criterion is the words after the criterion's box.
	Criterion string `yaml:"criterion" json:"criterion"`
	// Reason is why the story passes with it unticked, one line.
	Reason string `yaml:"reason" json:"reason"`
	// By and At are who waived it and when.
	By string `yaml:"by" json:"by"`
	At string `yaml:"at" json:"at"`
	// Thread is the thread it was decided on, for one the delegate gives
	// (ADR-0433 §5), empty for the operator's own.
	Thread string `yaml:"thread,omitempty" json:"thread,omitempty"`
}

// threadID is a thread's ID as its file has it.
var threadID = regexp.MustCompile(`^TH-\d{4,}$`)

// IsThreadID reports whether id is a thread's ID in its full form.
func IsThreadID(id string) bool { return threadID.MatchString(id) }

// Box is one checkbox of a body's acceptance criteria.
type Box struct {
	N      int    // 1-based, in the order the boxes appear
	Text   string // the words after the box
	Ticked bool
	At     int // the offset of its mark in the body
}

var (
	boxesHeading = regexp.MustCompile(`(?m)^## Acceptance criteria[ \t\r]*$`)
	nextSection  = regexp.MustCompile(`(?m)^## `)
	// box is flai's checkbox, the one check and the rules count, on one line;
	// the mark is its second group
	box = regexp.MustCompile(`^(\s*- \[)([ xX])\] (\S.*)$`)
)

// Boxes finds the checkboxes under a body's "## Acceptance criteria", up to
// the next "## " heading or the end, nested ones included, in document order.
func Boxes(body string) []Box {
	loc := boxesHeading.FindStringIndex(body)
	if loc == nil {
		return nil
	}
	start, end := loc[1], len(body)
	if next := nextSection.FindStringIndex(body[start:]); next != nil {
		end = start + next[0]
	}
	var out []Box
	for off := start; off < end; {
		line := body[off:end]
		if i := strings.IndexByte(line, '\n'); i >= 0 {
			line = line[:i]
		}
		if m := box.FindStringSubmatchIndex(line); m != nil {
			out = append(out, Box{N: len(out) + 1, Text: strings.TrimSpace(line[m[6]:m[7]]), Ticked: line[m[4]] != ' ', At: off + m[4]})
		}
		off += len(line) + 1
	}
	return out
}

// WaiverOf is the waiver of the criterion with these words, nil when it has
// none.
func WaiverOf(waivers []Waiver, criterion string) *Waiver {
	i := slices.IndexFunc(waivers, func(w Waiver) bool { return w.Criterion == criterion })
	if i < 0 {
		return nil
	}
	w := waivers[i]
	return &w
}

// Unsatisfied is the criteria of body that hold a story, in order: those
// neither ticked nor waived by their words as they are now (ADR-0406). Every
// reader of a story's criteria on its way to review or done asks it.
func Unsatisfied(body string, waivers []Waiver) []Box {
	var out []Box
	for _, b := range Boxes(body) {
		if !b.Ticked && WaiverOf(waivers, b.Text) == nil {
			out = append(out, b)
		}
	}
	return out
}

// LiveWaivers is waivers without those whose words no criterion of body has
// any more.
func LiveWaivers(waivers []Waiver, body string) []Waiver {
	boxes := Boxes(body)
	var out []Waiver
	for _, w := range waivers {
		if slices.ContainsFunc(boxes, func(b Box) bool { return b.Text == w.Criterion }) {
			out = append(out, w)
		}
	}
	return out
}

// waiversBlock is a story's waivers as front matter, "" without any.
func waiversBlock(waivers []Waiver) string {
	if len(waivers) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("waivers:\n")
	for _, w := range waivers {
		fmt.Fprintf(&b, "  - criterion: %s\n", Scalar(w.Criterion))
		writeString(&b, "    reason", w.Reason)
		writeString(&b, "    by", w.By)
		writeTime(&b, "    at", w.At)
		writeString(&b, "    thread", w.Thread)
	}
	return b.String()
}

// waiverErrors are what is wrong with an item's waivers.
func waiverErrors(it *Item) []string {
	if len(it.Waivers) == 0 {
		return nil
	}
	var errs []string
	if !Carries(it.Type, "waivers") {
		errs = append(errs, "waivers are for stories, and this is "+articled(it.Type))
	}
	for i, w := range it.Waivers {
		key := fmt.Sprintf("waivers[%d]", i)
		if strings.TrimSpace(w.Criterion) == "" {
			errs = append(errs, key+".criterion is required: the words of the criterion waived")
		}
		switch {
		case strings.TrimSpace(w.Reason) == "":
			errs = append(errs, key+".reason is required: why the story passes with the criterion unticked")
		case strings.ContainsAny(w.Reason, "\r\n"):
			errs = append(errs, key+".reason is more than one line: write it as one")
		}
		errs = append(errs, setByErrors(key, w.By, w.At)...)
		if w.Thread != "" && !IsThreadID(w.Thread) {
			errs = append(errs, fmt.Sprintf("%s.thread %q must be a thread's ID, such as TH-0001", key, w.Thread))
		}
	}
	return errs
}
