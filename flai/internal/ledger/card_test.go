package ledger

import (
	"encoding/json"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// logged is a commit as git log answers it for the reader of commits.
func logged(hash string, at time.Time, subject, file string) string {
	return "\x01" + hash + "\x02" + at.Format(time.RFC3339) + "\x02" + subject + "\x00\n" + file + "\x00"
}

func TestTheCardOfADecisionSaysWhatItRestsOnAndWhatFollowed(t *testing.T) {
	l := newLab(t)
	early := l.create(workitem.NewOptions{Type: workitem.Task, Title: "Before", Parent: l.story})
	l.move(early, "done")
	dropped := l.create(workitem.NewOptions{Type: workitem.Task, Title: "Dropped", Parent: l.story})
	id := l.ask(threads.NewOptions{})
	rec := l.reply(id, "orchestrator", "Take the second.", threads.Marks{Recommendation: true, Source: threads.Source{Path: document}})
	decided := l.decide(id, choice())
	l.move(l.task, "done")
	l.move(dropped, "cancelled")
	since := timeOf(decided)
	l.git.out = logged("ccc", since.Add(time.Hour), "feat: later", "a.go") + logged("bbb", since, "feat: then", "a.go") + logged("aaa", since.Add(-time.Second), "feat: before", "a.go")

	got := l.read(l.on())
	c := got.Card(&got.Decided[0])
	if c.Question == nil || c.Question.Author != agent || c.Question.Text != "We need\none.\n\nThere are two." {
		t.Errorf("the question is %+v", c.Question)
	}
	if want := []Option{{"Use the first.", true}, {"the second", false}}; !reflect.DeepEqual(c.Options, want) {
		t.Errorf("the options are %+v, want %+v", c.Options, want)
	}
	if c.Recommendation == nil || c.Recommendation.At != rec || !strings.HasPrefix(c.Recommendation.Text, "Take the second.") {
		t.Errorf("the recommendation is %+v", c.Recommendation)
	}
	if c.Verdict != "The first library." || c.Reason != "It fits." || c.Source == nil || c.Source.Path != document || c.Overrule != nil || len(c.Missing) != 0 {
		t.Errorf("the card is %+v", c)
	}
	task, err := l.repo.Get(l.task)
	if err != nil {
		t.Fatal(err)
	}
	want := &Built{Story: l.story, Tasks: []Task{{l.task, "Start", task.CompletedAt().Format(workitem.TimeFormat)}},
		Commits: []Commit{{"ccc", since.Add(time.Hour).Format(workitem.TimeFormat), "feat: later"}, {"bbb", decided, "feat: then"}}}
	if !reflect.DeepEqual(c.Built, want) {
		t.Errorf("what was built is %+v, want %+v", c.Built, want)
	}
	if c.Effects == nil || !c.Effects.Reopens || len(c.Effects.Does) == 0 || c.NotOverrulable != "" {
		t.Errorf("an overrule does %+v, and is refused with %q", c.Effects, c.NotOverrulable)
	}
}

func TestTheCardOfAConfirmedRecommendationHasItsWords(t *testing.T) {
	l := newLab(t)
	id := l.ask(threads.NewOptions{})
	l.reply(id, "orchestrator", "Take the second.", threads.Marks{Recommendation: true, Source: threads.Source{Path: document}})
	opt := choice()
	opt.Confirm, opt.Answer = true, ""
	l.decide(id, opt)
	got := l.read(l.on())
	if c := got.Card(&got.Decided[0]); !c.Options[0].Chosen || !strings.HasPrefix(c.Options[0].Text, "Take the second.") {
		t.Errorf("the options are %+v", c.Options)
	}
}

func TestTheCardNamesTheCriteriaAWaiverIsOf(t *testing.T) {
	l := newLab(t)
	id := l.ask(threads.NewOptions{AskWaiver: []int{1, 2}})
	opt := choice()
	opt.Answer, opt.Classes, opt.Waive = "Leave the host out.", nil, []int{2}
	l.decide(id, opt)
	got := l.read(l.on())
	if c := got.Card(&got.Decided[0]); c.Options[0].Text != "Leave the host out.\n\nIt waives criterion 2.\n\nIt leaves open criterion 1." {
		t.Errorf("the choice is %q", c.Options[0].Text)
	}
}

func TestTheQuestionIsTheOneTheDecisionAnswered(t *testing.T) {
	l := newLab(t)
	id := l.ask(threads.NewOptions{})
	l.decide(id, choice())
	l.reply(id, agent, "And the version?", threads.Marks{})
	l.decide(id, choice())
	l.reply(id, agent, "And the licence?", threads.Marks{})
	got := l.read(Input{Now: l.at, Delegate: Off})
	l.lists("asked three times", got, []string{id}, []string{id, id}, []string{})
	newest, older := got.Card(&got.Decided[0]), got.Card(&got.Decided[1])
	if newest.Question.Text != "And the version?" || !strings.HasPrefix(older.Question.Text, "We need") || got.NeedsYou[0].Question != "And the licence?" {
		t.Errorf("the questions are %q, %q, and %q", newest.Question.Text, older.Question.Text, got.NeedsYou[0].Question)
	}
	if older.Effects != nil || !strings.Contains(older.NotOverrulable, "only the newest can be overruled") {
		t.Errorf("the older card has %+v and says %q", older.Effects, older.NotOverrulable)
	}
}

func TestTheCardOfAnOverruledDecisionHasTheOverrule(t *testing.T) {
	l := newLab(t)
	id := l.decided(l.story)
	l.overrule(id)
	l.prefer(preference(1, "2027-01-01"))
	got := l.read(l.on())
	l.lists("overruled, and a rule inferred", got, []string{}, []string{"P-01"}, []string{id})
	c := got.Card(&got.Done[0])
	if c.Overrule == nil || c.Overrule.Answer != "No, the second." || c.Effects != nil || !strings.Contains(c.NotOverrulable, "already") {
		t.Fatalf("the card is %+v", c)
	}
	inferred := got.Card(&got.Decided[0])
	if inferred.Overrule == nil || *inferred.Overrule != *c.Overrule || inferred.Question == nil || inferred.Effects != nil || inferred.NotOverrulable != "" {
		t.Errorf("the card of the preference it gave is %+v", inferred)
	}
}

func TestTheCardOfAWaitingThreadHasItsRecommendation(t *testing.T) {
	l := newLab(t)
	id := l.ask(threads.NewOptions{})
	l.reply(id, "orchestrator", "Take the second.", threads.Marks{Recommendation: true, Source: threads.Source{Path: document}})
	got := l.read(Input{Now: l.at, Delegate: Off})
	c := got.Card(&got.NeedsYou[0])
	if c.Recommendation == nil || c.Recommendation.Author != "orchestrator" || len(c.Options) != 0 || c.Built != nil || c.Effects != nil || len(l.git.calls) != 0 {
		t.Errorf("the card is %+v, with the git calls %q", c, l.git.calls)
	}
}

func TestTheCardSaysWhatGitCouldNotTell(t *testing.T) {
	l := newLab(t)
	l.git.err = errors.New("git is not there")
	l.decided(l.story)
	prompt := l.ask(threads.NewOptions{Title: "Allow Write .mcp.json?", Text: agent + " asks to Write `.mcp.json` in " + l.story + "'s worktree. The path is protected."})
	l.decide(prompt, threads.DecideOptions{Permission: threads.PermissionAllow, Verdict: "It may.", Reason: "The server is needed."})
	got := l.read(l.on())
	got.AddCards()
	if len(got.Decided) != 2 || len(got.Problems) != 0 {
		t.Fatalf("the ledger is %+v", got)
	}
	for i, missing := range []int{2, 1} {
		c := got.Decided[i].Card
		if len(c.Missing) != missing || !strings.Contains(c.Missing[0], "the commits written since: ") || !strings.Contains(c.Missing[0], "git is not there") || c.Effects == nil || c.Built == nil || c.Reason == "" {
			t.Errorf("card %d misses %q in %+v", i, c.Missing, c)
		}
	}
	if len(l.git.calls) != 1 {
		t.Errorf("git was called %d times for one story", len(l.git.calls))
	}
}

func TestACardSaysWhatFlaiCannotUndo(t *testing.T) {
	l := newLab(t)
	opt := choice()
	opt.Classes = []string{"outside"}
	l.decide(l.ask(threads.NewOptions{}), opt)
	got := l.read(l.on())
	if c := got.Card(&got.Decided[0]); len(c.Effects.CannotUndo) != 1 || !strings.Contains(c.Effects.CannotUndo[0], "outside the repository") {
		t.Errorf("it cannot undo %q", c.Effects.CannotUndo)
	}
}

func TestALineAndItsCardAsJSON(t *testing.T) {
	l := newLab(t)
	l.decided(l.story)
	got := l.read(l.on())
	got.AddCards()
	data, err := json.Marshal(got.Decided[0])
	if err != nil {
		t.Fatal(err)
	}
	var line map[string]any
	if err := json.Unmarshal(data, &line); err != nil {
		t.Fatal(err)
	}
	card, _ := line["card"].(map[string]any)
	for _, c := range []struct {
		in   map[string]any
		want []string
	}{
		{line, []string{"about", "anchor", "card", "classes", "decision", "item", "kind", "marks", "overrulable", "thread", "title", "verdict", "when"}},
		{card, []string{"built", "effects", "missing", "options", "question", "reason", "source", "verdict"}},
	} {
		var keys []string
		for k := range c.in {
			keys = append(keys, k)
		}
		if slices.Sort(keys); !slices.Equal(keys, c.want) {
			t.Errorf("the keys are %v, want %v", keys, c.want)
		}
	}
}
