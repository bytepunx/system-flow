package threads

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/bytepunx/system-flow/flai/internal/actions"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// A thread that asks the operator to waive criteria names them, and keeps
// their words in its front matter, so that flai can say at the resolve what
// became of each, and refuse a resolve that settles none of them and says
// nothing (ADR-0408).

// AskedCriterion is one criterion a thread asks the operator to waive, as its
// story has it now. Its keys are those of a criterion of item.show.
type AskedCriterion struct {
	// N is its number, 0 when the story has no criterion of these words any
	// more, which settles it: the thread asked about other words.
	N      int              `json:"n"`
	Text   string           `json:"text"`
	Ticked bool             `json:"ticked"`
	Waived *workitem.Waiver `json:"waived,omitempty"`
}

// Settled reports whether nothing is left to waive: the criterion is ticked,
// waived, or no longer the story's.
func (c AskedCriterion) Settled() bool { return c.N == 0 || c.Ticked || c.Waived != nil }

// WaiverAsk is what a thread asks the operator to waive and what became of it.
type WaiverAsk struct {
	Story    string           `json:"story"`
	Criteria []AskedCriterion `json:"criteria"`
	// Unsettled are the numbers of the criteria neither ticked nor waived.
	Unsettled []int `json:"unsettled"`
	// NeedsReason is whether resolving the thread needs a reason: a criterion
	// is unsettled, and nobody has answered since the opener last wrote.
	NeedsReason bool `json:"needs_reason"`
	// Error is why the story could not be read, when it could not: Criteria
	// then gives each criterion's words alone, and Unsettled is empty.
	Error string `json:"error,omitempty"`

	thread string
	hash   string
}

// WaiverAsk reads what the thread asks the operator to waive from its story as
// it is now, or answers nil when it asks for no waiver.
func (th *Thread) WaiverAsk(r *workitem.Repo) *WaiverAsk {
	if len(th.AsksWaiver) == 0 {
		return nil
	}
	ask := &WaiverAsk{Story: workitem.CanonicalID(StoryOf(r, th)), Criteria: []AskedCriterion{}, Unsettled: []int{}, thread: th.ID}
	it, hash, err := readStory(r, ask.Story)
	if err != nil {
		ask.Error = err.Error()
		for _, words := range th.AsksWaiver {
			ask.Criteria = append(ask.Criteria, AskedCriterion{Text: words})
		}
		return ask
	}
	ask.hash = hash
	boxes := workitem.Boxes(it.Body)
	for _, words := range th.AsksWaiver {
		c := AskedCriterion{Text: words}
		if i := slices.IndexFunc(boxes, func(b workitem.Box) bool { return b.Text == words }); i >= 0 {
			c.N, c.Ticked, c.Waived = boxes[i].N, boxes[i].Ticked, workitem.WaiverOf(it.Waivers, words)
		}
		if !c.Settled() {
			ask.Unsettled = append(ask.Unsettled, c.N)
		}
		ask.Criteria = append(ask.Criteria, c)
	}
	if len(ask.Unsettled) > 0 {
		_, answered := answerOf(r, th, ask.Story)
		ask.NeedsReason = !answered
	}
	return ask
}

// readStory reads a story from its file, with the file's content hash, so that
// the criteria and the hash an action carries are of one reading.
func readStory(r *workitem.Repo, id string) (*workitem.Item, string, error) {
	at, err := r.Get(id)
	if err != nil {
		return nil, "", err
	}
	data, err := os.ReadFile(at.Path)
	if err != nil {
		return nil, "", err
	}
	it, err := workitem.ParseItem(string(data))
	if err != nil {
		return nil, "", fmt.Errorf("%s: %w", id, err)
	}
	sum := sha256.Sum256(data)
	return it, hex.EncodeToString(sum[:]), nil
}

// Actions are the steps the ask leaves the operator: waiving the criteria
// neither ticked nor waived, none when there are none.
func (a *WaiverAsk) Actions() []actions.Action {
	if a == nil || len(a.Unsettled) == 0 {
		return nil
	}
	return []actions.Action{actions.WaiveCriteria(a.Story, a.hash, a.Unsettled, "As asked on "+a.thread)}
}

// Outcome says in one sentence what became of each criterion, with no
// criterion's words or waiver's reason, whose markdown an entry may not hold.
func (a *WaiverAsk) Outcome() string {
	if a.Error != "" {
		return "the waivers this thread asked for could not be read from " + a.Story + "."
	}
	var parts []string
	var ticked, open []int
	gone := 0
	type stamp struct{ by, at string }
	waived := map[stamp][]int{}
	var stamps []stamp
	for _, c := range a.Criteria {
		switch {
		case c.N == 0:
			gone++
		case c.Ticked:
			ticked = append(ticked, c.N)
		case c.Waived != nil:
			s := stamp{c.Waived.By, c.Waived.At}
			if waived[s] == nil {
				stamps = append(stamps, s)
			}
			waived[s] = append(waived[s], c.N)
		default:
			open = append(open, c.N)
		}
	}
	for _, s := range stamps {
		parts = append(parts, fmt.Sprintf("%s waived by %s at %s", criteriaAre(waived[s]), s.by, s.at))
	}
	if len(ticked) > 0 {
		parts = append(parts, criteriaAre(ticked)+" ticked")
	}
	if len(open) > 0 {
		parts = append(parts, criteriaAre(open)+" neither ticked nor waived")
	}
	if gone > 0 {
		what := "criterion"
		if gone > 1 {
			what = "criteria"
		}
		parts = append(parts, fmt.Sprintf("%d %s it asked about reworded or removed since", gone, what))
	}
	return "of " + a.Story + ", " + strings.Join(parts, "; ") + "."
}

// criteriaAre is "criterion 2 is", or "criteria 2, 3 are".
func criteriaAre(ns []int) string {
	if len(ns) == 1 {
		return "criterion " + numbers(ns) + " is"
	}
	return "criteria " + numbers(ns) + " are"
}

func numbers(ns []int) string {
	words := make([]string, len(ns))
	for i, n := range ns {
		words[i] = strconv.Itoa(n)
	}
	return strings.Join(words, ", ")
}

// UnsettledWaiverError refuses a resolve with no reason on a thread nobody has
// answered whose criteria are not all ticked or waived (ADR-0408). The
// dashboard shows its words, so they name no command.
type UnsettledWaiverError struct {
	Thread string
	Ask    *WaiverAsk
}

func (e *UnsettledWaiverError) Error() string {
	return fmt.Sprintf("%s asks the operator to waive acceptance criteria of %s, and %s neither ticked nor waived, so %s could not go to review: waive what it asks for, or resolve it with a reason that says what to do instead",
		e.Thread, e.Ask.Story, criteriaAre(e.Ask.Unsettled), e.Ask.Story)
}

// Actions are the steps the refusal names for the operator.
func (e *UnsettledWaiverError) Actions() []actions.Action { return e.Ask.Actions() }

// waiverNote is what Resolve's entry says first of the criteria the thread
// asks to waive, "" when it asks for none; the resolve is refused when it
// leaves one unsettled with no reason and no answer before it.
func waiverNote(r *workitem.Repo, th *Thread, reason string) (string, error) {
	ask := th.WaiverAsk(r)
	if ask == nil {
		return "", nil
	}
	if ask.NeedsReason && reason == "" {
		return "", &UnsettledWaiverError{Thread: th.ID, Ask: ask}
	}
	return ask.Outcome(), nil
}

// askedWords are the words of the criteria ns of the story a thread is opened
// on, refusing an anchor that is not a story and a number that names nothing
// to waive.
func askedWords(r *workitem.Repo, anchor Anchor, ns []int) ([]string, error) {
	if len(ns) == 0 {
		return nil, nil
	}
	if workitem.TypeOfID(workitem.CanonicalID(anchor.Item)) != workitem.Story {
		return nil, fmt.Errorf("only a story's acceptance criteria are waived, and %s is not a story: open the thread on the story", orDefault(anchor.Item, anchor.Path))
	}
	it, _, err := readStory(r, anchor.Item)
	if err != nil {
		return nil, err
	}
	boxes := workitem.Boxes(it.Body)
	if len(boxes) == 0 {
		return nil, fmt.Errorf("%s has no acceptance criteria with a checkbox to waive", it.ID)
	}
	var out []string
	for _, n := range ns {
		if n < 1 || n > len(boxes) {
			return nil, fmt.Errorf("there is no acceptance criterion %d of %s to waive: there are %d, numbered from 1", n, it.ID, len(boxes))
		}
		b := boxes[n-1]
		if b.Ticked {
			return nil, fmt.Errorf("acceptance criterion %d of %s is ticked, so it needs no waiver: leave it out, or untick it first", n, it.ID)
		}
		if w := workitem.WaiverOf(it.Waivers, b.Text); w != nil {
			return nil, fmt.Errorf("acceptance criterion %d of %s is waived already, by %s at %s: leave it out", n, it.ID, w.By, w.At)
		}
		if !slices.Contains(out, b.Text) {
			out = append(out, b.Text)
		}
	}
	return out, nil
}
