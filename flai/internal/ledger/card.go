package ledger

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/bytepunx/system-flow/flai/internal/overrule"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workflow"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// Card is what opens from a line.
type Card struct {
	// Question is the entry that asks, whole.
	Question *Said `json:"question"`
	// Options are the options there were, the one chosen first. A thread with
	// no decision has none.
	Options []Option `json:"options"`
	// Recommendation is the one that awaits the operator, or that the decision
	// confirmed or was given in place of, nil for none.
	Recommendation *Said `json:"recommendation,omitempty"`
	// Verdict is the decision in one line, also where its line has none.
	Verdict string `json:"verdict,omitempty"`
	// Reason is why it was decided so, and Source what that rests on, nil for
	// nothing.
	Reason string          `json:"reason,omitempty"`
	Source *threads.Source `json:"source"`
	// Act is what the decision left to the operator, whether or not they have
	// carried it out.
	Act string `json:"act,omitempty"`
	// Overrule is the operator's overrule of the decision, or, for a
	// preference, of the decision it was inferred from.
	Overrule *Overrule `json:"overrule,omitempty"`
	// Built is what was built on the decision since, nil where the thread is
	// about no story.
	Built *Built `json:"built"`
	// Effects are what an overrule would do now and what flai cannot undo, and
	// NotOverrulable is why there are none for a decision.
	Effects        *overrule.Effects `json:"effects"`
	NotOverrulable string            `json:"not_overrulable,omitempty"`
	// Missing says what could not be read, a phrase each.
	Missing []string `json:"missing"`
}

// Said is an entry of a thread.
type Said struct {
	At     string `json:"at"`
	Author string `json:"author"`
	Text   string `json:"text"`
}

func said(e threads.Entry) *Said { return &Said{At: e.At, Author: e.Author, Text: e.Text} }

// first is the first paragraph on one line, empty for no entry.
func (s *Said) first() string {
	if s == nil {
		return ""
	}
	p, _, _ := strings.Cut(strings.TrimSpace(s.Text), "\n\n")
	return oneLine(p)
}

// Option is an answer the question had.
type Option struct {
	Text   string `json:"text"`
	Chosen bool   `json:"chosen"`
}

// Built is what a story did since a decision.
type Built struct {
	Story string `json:"story"`
	// Tasks are those done since, and Commits those written since, each newest
	// first.
	Tasks   []Task   `json:"tasks"`
	Commits []Commit `json:"commits"`
}

// Task is a task that is done.
type Task struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Done  string `json:"done"`
}

// Commit is a commit of a story's.
type Commit struct {
	Hash    string `json:"hash"`
	At      string `json:"at"`
	Subject string `json:"subject"`
}

// Card builds the card of a line of this ledger. What it cannot read is among
// its Missing, and the rest stands.
func (l *Ledger) Card(line *Line) *Card {
	c := &Card{Options: []Option{}, Overrule: line.Overrule, Missing: append([]string{}, line.missing...)}
	if line.th == nil {
		return c // a preference whose thread is gone
	}
	c.Question = l.question(line)
	if line.Kind == KindPreference {
		for _, d := range slices.Backward(l.decisions(line.th)) {
			if d.Overrule != nil {
				c.Overrule = d.Overrule
				break
			}
		}
		return c
	}
	if line.decided == nil {
		if rec := line.th.PendingRecommendation(); rec != nil {
			c.Recommendation = said(*rec)
		}
		return c
	}
	l.decidedCard(c, line)
	return c
}

// decidedCard adds what the decision of the line says, what was built on it,
// and what an overrule of it would do.
func (l *Ledger) decidedCard(c *Card, line *Line) {
	e := line.decided.Entry
	d := e.Decision
	c.Verdict, c.Reason, c.Source, c.Act = d.Verdict, d.Reason, d.Source, d.Act
	if ref := cmp.Or(d.Confirms, d.Overrules); ref != nil {
		if c.Recommendation = recommended(line.th, *ref); c.Recommendation == nil {
			c.Missing = append(c.Missing, fmt.Sprintf("the recommendation of %s by %s, which is not on the thread", ref.At, ref.Author))
		}
	}
	c.Options = append(c.Options, Option{Text: chosen(d, c.Recommendation), Chosen: true})
	for _, o := range d.PassedOver {
		c.Options = append(c.Options, Option{Text: o})
	}
	if story := workitem.CanonicalID(threads.StoryOf(l.repo, line.th)); l.items[story] != nil {
		c.Built = l.built(c, l.items[story], e.At)
	}
	effects, err := l.reader.Would(line.th, e.At)
	if err != nil {
		c.NotOverrulable = err.Error()
		return
	}
	if c.Effects = effects; effects.Allowed != nil && effects.Allowed.Error != "" {
		c.Missing = append(c.Missing, "which commits changed the file it allowed to write: "+effects.Allowed.Error)
	}
}

// recommended is the recommendation ref names on th, nil when it has none.
func recommended(th *threads.Thread, ref threads.EntryRef) *Said {
	for _, e := range th.Entries() {
		if e.Recommendation && e.At == ref.At && e.Author == ref.Author {
			return said(e)
		}
	}
	return nil
}

// chosen is the choice of d in words: the text of the recommendation rec that
// it confirmed, or its own, with the criteria it waives.
func chosen(d *threads.Decision, rec *Said) string {
	text := d.Choice
	if d.Confirms != nil && rec != nil {
		text = rec.Text
	}
	if len(d.Waives) > 0 {
		text += "\n\nIt waives " + criteria(d.Waives) + "."
	}
	if len(d.LeavesOpen) > 0 {
		text += "\n\nIt leaves open " + criteria(d.LeavesOpen) + "."
	}
	return text
}

// criteria names criteria by their numbers.
func criteria(ns []int) string {
	words := make([]string, len(ns))
	for i, n := range ns {
		words[i] = strconv.Itoa(n)
	}
	if len(words) == 1 {
		return "criterion " + words[0]
	}
	return "criteria " + strings.Join(words, ", ")
}

// built is what story did since the decision of the time decided. A commit's
// time is when it was written, which a rebase keeps.
func (l *Ledger) built(c *Card, story *workitem.Item, decided string) *Built {
	b := &Built{Story: story.ID, Tasks: []Task{}, Commits: []Commit{}}
	since := timeOf(decided)
	if since.IsZero() {
		c.Missing = append(c.Missing, "what was built on it since, as its time, "+decided+", does not read")
		return b
	}
	for _, t := range l.tasks[workitem.CanonicalID(story.ID)] {
		if at := t.CompletedAt(); l.repo.Flow().Kind(t.Status) == workflow.KindAccepted && !at.Before(since) {
			b.Tasks = append(b.Tasks, Task{ID: t.ID, Title: t.Title, Done: at.Format(workitem.TimeFormat)})
		}
	}
	slices.SortStableFunc(b.Tasks, func(x, y Task) int { return cmp.Or(strings.Compare(y.Done, x.Done), strings.Compare(y.ID, x.ID)) })
	commits, err := l.reader.Commits(story.ID)
	if err != nil {
		c.Missing = append(c.Missing, "the commits written since: "+oneLine(err.Error()))
	}
	for _, x := range commits {
		if !x.At.Before(since) {
			b.Commits = append(b.Commits, Commit{Hash: x.Hash, At: x.At.Format(workitem.TimeFormat), Subject: x.Subject})
		}
	}
	slices.SortStableFunc(b.Commits, func(x, y Commit) int { return strings.Compare(y.At, x.At) })
	return b
}

// question is the entry that asks what the line is about: before its decision,
// or before the end of the thread for none, the newest by the thread's opener
// or by the agent that owns it, and the opening one when neither asked again.
func (l *Ledger) question(line *Line) *Said {
	es := line.th.Entries()
	if len(es) == 0 {
		return nil
	}
	if line.decided != nil {
		if at := slices.IndexFunc(es, func(e threads.Entry) bool {
			return e.Decision != nil && e.At == line.decided.Entry.At
		}); at > 0 {
			es = es[:at]
		}
	}
	opener, owner := es[0].Author, threads.OwnerOf(l.repo, line.th).Name
	for _, e := range slices.Backward(es) {
		if (e.Author == opener || e.Author == owner) && !e.Recommendation && e.Decision == nil && e.Leave == nil && e.Overrule == nil && !e.Confirms() && !threads.Resolves(e) {
			return said(e)
		}
	}
	return said(es[0])
}
