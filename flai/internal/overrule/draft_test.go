package overrule

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/decide"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// A draft takes what its item had, and links what it came from. lab.overrule
// finds that flai check has nothing to say of it.
func TestTheDraftOfEachItem(t *testing.T) {
	for _, c := range []struct {
		name   string
		on     func(l *lab) string
		then   func(l *lab)
		parent bool
		tags   []string
		topics []string
		touch  []string
		link   string
	}{
		{"a done story", func(l *lab) string { return l.story }, func(l *lab) {}, true, []string{"cli"}, []string{"threads"}, nil, "[S-0001](S-0001-build-it.md)"},
		{"a done task of a done story", func(l *lab) string { return l.task }, func(l *lab) {}, true, []string{"cli"}, []string{"threads"}, nil, "[T-0001](../tasks/T-0001-start.md)"},
		{"an archived story", func(l *lab) string { return l.story }, func(l *lab) { l.archive(l.story) }, true, []string{"cli"}, []string{"threads"}, nil, "[S-0001](../../archive/kanban/stories/S-0001-build-it.md)"},
		{"a story of a done epic", func(l *lab) string { return l.story }, func(l *lab) { l.move(l.epic, "done") }, false, []string{"cli"}, []string{"threads"}, nil, "[S-0001]("},
		{"a done epic", func(l *lab) string { return l.epic }, func(l *lab) { l.move(l.epic, "done") }, false, []string{"template"}, []string{"roles"}, nil, "[E-0001](../epics/E-0001-all-of-it.md)"},
		{"a document", func(*lab) string { return document }, func(l *lab) {}, false, nil, nil, []string{document}, "[`" + document + "`](../../../" + document + ")"},
		{"a folder", func(*lab) string { return "design/system" }, func(l *lab) {}, false, nil, nil, nil, "[`design/system`](../../../design/system)"},
	} {
		byLab(t, c.name, func(t *testing.T, l *lab) {
			id := l.decided(c.on(l))
			l.move(l.task, "done")
			l.move(l.story, "done")
			c.then(l)
			res := l.overrule(id, not())
			it := l.item(res.Draft.ID)
			if (it.Parent == l.epic) != c.parent || !slices.Equal(it.Tags, c.tags) || !slices.Equal(it.Topics, c.topics) || !slices.Equal(it.Touches, c.touch) || it.Owner != "alex" || it.Title != "Follow the operator's answer to: Which library?" {
				t.Errorf("the draft is\n%s", it.Marshal())
			}
			says(t, []string{it.Body}, c.link, "[TH-0001](../../threads/TH-0001-which-library.md)", "\n> The first library.\n", "\n> Use the first.\n", "\n> No, the second.\n", "the decision of "+res.Did.Decision+" on TH-0001.")
			if boxes := workitem.Boxes(it.Body); len(boxes) != 1 || boxes[0].Ticked {
				t.Errorf("its criteria are %+v", boxes)
			}
			if c.parent && !strings.Contains(l.item(l.epic).Body, it.ID) {
				t.Errorf("the epic does not list it:\n%s", l.item(l.epic).Body)
			}
			if res.Draft.Committed != (res.Draft.Commit != "") || res.Draft.CommitError != "" || res.Draft.Path != l.repo.RelToMain(it.Path) {
				t.Errorf("the result says %+v", res.Draft)
			}
			if !res.Draft.Committed {
				return
			}
			names := strings.Fields(l.git(l.repo.Root, "show", "--name-only", "--format=", "HEAD"))
			if c.parent && len(names) != 2 || !c.parent && len(names) != 1 || !slices.Contains(names, res.Draft.Path) {
				t.Errorf("its commit has %v", names)
			}
		})
	}
}

// What others wrote is quoted whole, and none of it reads as a part of the
// story.
func TestADraftQuotesAnyAnswer(t *testing.T) {
	for name, answer := range map[string]string{
		"a list":             "No:\n\n- here\n- there",
		"a heading":          "No.\n\n## Acceptance criteria\n\n- [ ] the second is used\n\n## Tasks",
		"a first heading":    "# No",
		"a block of code":    "No:\n\n```go\nx := 1\n```\n\nAnd so on.",
		"a line of brackets": "No.\n\n- [x] not this",
	} {
		t.Run(name, func(t *testing.T) {
			l := newLab(t)
			id := l.decided(l.story)
			l.move(l.story, "done")
			opt := not()
			opt.Answer = answer
			body := l.item(l.overrule(id, opt).Draft.ID).Body
			if boxes := workitem.Boxes(body); len(boxes) != 1 || !strings.Contains(boxes[0].Text, "follows the operator's answer") {
				t.Errorf("its criteria are %+v", boxes)
			}
			for _, line := range strings.Split(answer, "\n") {
				if line != "" && !strings.Contains(body, "\n> "+line+"\n") {
					t.Errorf("the line %q is not quoted in\n%s", line, body)
				}
			}
		})
	}
}

// The goal quotes the recommendation that a decision confirmed, since the
// decision's own words only name it.
func TestADraftQuotesAConfirmedRecommendation(t *testing.T) {
	l := newLab(t)
	id := l.ask(threads.NewOptions{Title: strings.Repeat("Which long library ", 12) + "is it?", On: l.story, Text: "We need one."})
	if _, err := threads.ReplyWith(l.repo, id, "orchestrator", "Take the third.", l.next(), threads.Marks{Recommendation: true}); err != nil {
		t.Fatal(err)
	}
	opt := choice()
	opt.Answer, opt.Confirm = "", true
	l.decide(id, decide.Form{}, opt)
	l.move(l.story, "done")
	it := l.item(l.overrule(id, not()).Draft.ID)
	says(t, []string{it.Body}, "\n> Take the third.\n")
	if len(it.Title) > 200 || !strings.HasSuffix(it.Title, "library") && !strings.HasSuffix(it.Title, "long") && !strings.HasSuffix(it.Title, "Which") {
		t.Errorf("its title is cut to %q", it.Title)
	}
}

// A thread whose item is no longer there is on no item, and its draft links
// nothing that is gone.
func TestTheDraftOfAnItemThatIsGone(t *testing.T) {
	l := newLab(t)
	id := l.decided(l.task)
	file := l.item(l.task).Path
	if err := os.Remove(file); err != nil {
		t.Fatal(err)
	}
	res := l.overrule(id, not())
	it := l.item(res.Draft.ID)
	if res.Did.Standing != threads.OnNoItem || len(it.Touches) != 0 || strings.Contains(it.Body, filepath.Base(file)+")") {
		t.Errorf("it did %+v, with the draft\n%s", res.Did, it.Marshal())
	}
}
