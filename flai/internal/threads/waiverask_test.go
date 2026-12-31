package threads

import (
	"errors"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// waiverStory is a story the operator alex owns with four criteria, the first
// ticked, and its agent's name.
func waiverStory(t *testing.T) (*workitem.Repo, *workitem.Item, string) {
	t.Helper()
	r := project(t)
	epic, err := r.Create(workitem.NewOptions{Type: workitem.Epic, Title: "E", Owner: "alex", Now: t0})
	if err != nil {
		t.Fatal(err)
	}
	story, err := r.Create(workitem.NewOptions{Type: workitem.Story, Title: "S", Parent: epic.ID, Owner: "alex", Now: t0})
	if err != nil {
		t.Fatal(err)
	}
	story.Body = "\n# " + story.ID + " S\n\n## Acceptance criteria\n\n- [x] Done already\n- [ ] Each refusal carries its action, `key_env` too: B43, \"B75\"\n- [ ] B46's restart is a button\n- [ ] The guide says so\n"
	if err := r.Save(story); err != nil {
		t.Fatal(err)
	}
	return r, story, "agent-" + story.ID
}

// changeStory rewrites the story's file as another command would.
func changeStory(t *testing.T, r *workitem.Repo, id string, change func(*workitem.Item)) {
	t.Helper()
	it, err := r.Get(id)
	if err != nil {
		t.Fatal(err)
	}
	change(it)
	if err := r.Save(it); err != nil {
		t.Fatal(err)
	}
}

// waive records the operator's waiver of criterion n.
func waive(t *testing.T, r *workitem.Repo, id string, n int, at time.Time) {
	t.Helper()
	changeStory(t, r, id, func(it *workitem.Item) {
		it.Waivers = append(it.Waivers, workitem.Waiver{
			Criterion: workitem.Boxes(it.Body)[n-1].Text, Reason: "No button can carry it", By: "alex", At: at.Format(workitem.TimeFormat),
		})
	})
}

func askWaiver(t *testing.T, r *workitem.Repo, story, agent string, ns ...int) *Thread {
	t.Helper()
	th, err := New(r, NewOptions{Title: "Waive them?", On: story, Author: agent, Text: "No button can carry them.", AskWaiver: ns, Now: t0})
	if err != nil {
		t.Fatal(err)
	}
	return th
}

func lastEntry(th *Thread) string {
	es := th.Entries()
	return es[len(es)-1].Text
}

func TestAThreadKeepsTheWordsOfTheCriteriaItAsksToWaive(t *testing.T) {
	r, story, agent := waiverStory(t)
	th := askWaiver(t, r, story.ID, agent, 2, 3, 2)
	got, err := Read(th.Path)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"Each refusal carries its action, `key_env` too: B43, \"B75\"", "B46's restart is a button"}
	if !slices.Equal(got.AsksWaiver, want) {
		t.Errorf("asks_waiver reads back as %q, want %q", got.AsksWaiver, want)
	}
	if len(got.Unknown) != 0 {
		t.Errorf("asks_waiver is unknown to flai: %v", got.Unknown)
	}
	if !got.OpenedForOperatorAlone() {
		t.Error("a thread that asks for a waiver is not marked for the operator alone")
	}
	c := got.clone()
	c.AsksWaiver[0] = "changed"
	if got.AsksWaiver[0] != want[0] {
		t.Error("a clone shares the words with its thread")
	}
	ask := got.WaiverAsk(r)
	if ask.Story != story.ID || !slices.Equal(ask.Unsettled, []int{2, 3}) || len(ask.Criteria) != 2 || ask.Criteria[1].N != 3 || ask.Criteria[1].Text != want[1] {
		t.Errorf("the ask is %+v", ask)
	}
	if v, ok := View(r, got)["waiver_ask"].(*WaiverAsk); !ok || !slices.Equal(v.Unsettled, []int{2, 3}) {
		t.Errorf("the view's waiver_ask is %+v", View(r, got)["waiver_ask"])
	}
}

// TH-1646: the agent asked for a waiver of criteria 2 and 3, and the operator
// resolved the thread with nothing waived, which held the story (I-0556).
func TestResolvingAnAskWithNothingWaivedIsRefused(t *testing.T) {
	r, story, agent := waiverStory(t)
	th := askWaiver(t, r, story.ID, agent, 2, 3)
	if _, err := Reply(r, th.ID, agent, "Addendum: I now ask for two parts.", t0.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	was, err := os.ReadFile(th.Path)
	if err != nil {
		t.Fatal(err)
	}
	for _, by := range []string{"alex", agent} {
		_, err = Resolve(r, th.ID, by, " ", t0.Add(2*time.Hour))
		var refused *UnsettledWaiverError
		if !errors.As(err, &refused) {
			t.Fatalf("a silent resolve by %s answers %v, not the refusal", by, err)
		}
		if msg := err.Error(); !strings.Contains(msg, "criteria 2, 3 are neither ticked nor waived") || !strings.Contains(msg, story.ID) || strings.Contains(msg, "flai ") {
			t.Errorf("the refusal reads %q", msg)
		}
		acts := refused.Actions()
		if len(acts) != 1 || acts[0].Label != "Waive criteria 2, 3" || acts[0].Params["reason"] != "As asked on "+th.ID || len(acts[0].Params["hash"].(string)) != 64 {
			t.Errorf("the refusal carries %+v", acts)
		}
	}
	if now, _ := os.ReadFile(th.Path); string(now) != string(was) {
		t.Errorf("the refused resolve changed the thread:\n%s", now)
	}
}

// TH-1648: the operator waived both first, and then resolved.
func TestResolvingAnAskNamesTheWaivers(t *testing.T) {
	r, story, agent := waiverStory(t)
	th := askWaiver(t, r, story.ID, agent, 2, 3)
	waive(t, r, story.ID, 2, t0.Add(time.Minute))
	waive(t, r, story.ID, 3, t0.Add(time.Minute))
	got, err := Resolve(r, th.ID, "alex", "", t0.Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if want := "Resolved: of " + story.ID + ", criteria 2, 3 are waived by alex at 2026-09-17T21:01:00Z."; lastEntry(got) != want || got.Status != "resolved" {
		t.Errorf("resolved with %q, %s; want %q", lastEntry(got), got.Status, want)
	}
	if es := got.Entries(); !Resolves(es[len(es)-1]) {
		t.Error("the entry does not read as a resolve")
	}
	if got.WaiverAsk(r).Actions() != nil {
		t.Error("an ask with nothing left to waive still offers an action")
	}
}

// Each case changes the story or the thread after the ask for criteria 2 and
// 3, and then resolves the thread.
func TestWhatAResolveOfAnAskNeeds(t *testing.T) {
	at := t0.Add(time.Minute)
	reword := func(it *workitem.Item) {
		it.Body = strings.Replace(it.Body, "B46's restart is a button", "B46's restart is named", 1)
	}
	cases := []struct {
		name    string
		before  func(t *testing.T, r *workitem.Repo, story, agent, id string)
		reason  string
		refused []int // the criteria the refusal names, none when it resolves
		says    string
	}{
		{"one of two waived", func(t *testing.T, r *workitem.Repo, story, _, _ string) { waive(t, r, story, 2, at) }, "", []int{3}, ""},
		{
			"one of two waived, with a reason", func(t *testing.T, r *workitem.Repo, story, _, _ string) { waive(t, r, story, 2, at) }, "Do criterion 3 as worded.", nil,
			"criterion 2 is waived by alex at 2026-09-17T21:01:00Z; criterion 3 is neither ticked nor waived. Do criterion 3 as worded.",
		},
		{"a reason alone", nil, "Not these.", nil, "criteria 2, 3 are neither ticked nor waived. Not these."},
		{"the operator answered", func(t *testing.T, r *workitem.Repo, _, _, id string) {
			if _, err := Reply(r, id, "alex", "Do them as worded.", at); err != nil {
				t.Fatal(err)
			}
		}, "", nil, "criteria 2, 3 are neither ticked nor waived."},
		{"the agent asked again after the answer", func(t *testing.T, r *workitem.Repo, _, agent, id string) {
			if _, err := Reply(r, id, "alex", "Which button?", at); err != nil {
				t.Fatal(err)
			}
			if _, err := Reply(r, id, agent, "B46's.", at.Add(time.Minute)); err != nil {
				t.Fatal(err)
			}
		}, "", []int{2, 3}, ""},
		{"only flai wrote", func(t *testing.T, r *workitem.Repo, _, _, id string) {
			if _, err := Reply(r, id, "flai", "A notice.", at); err != nil {
				t.Fatal(err)
			}
		}, "", []int{2, 3}, ""},
		{"a recommendation awaits", func(t *testing.T, r *workitem.Repo, _, _, id string) {
			if _, err := ReplyWith(r, id, "orchestrator", "Waive them.", at, Marks{Recommendation: true}); err != nil {
				t.Fatal(err)
			}
		}, "", []int{2, 3}, ""},
		{"ticked and reworded since", func(t *testing.T, r *workitem.Repo, story, _, _ string) {
			changeStory(t, r, story, func(it *workitem.Item) {
				it.Body = strings.Replace(it.Body, "- [ ] Each", "- [x] Each", 1)
				reword(it)
			})
		}, "", nil, "criterion 2 is ticked; 1 criterion it asked about reworded or removed since."},
		{"renumbered since", func(t *testing.T, r *workitem.Repo, story, _, _ string) {
			changeStory(t, r, story, func(it *workitem.Item) { it.Body = strings.Replace(it.Body, "- [x] Done already\n", "", 1) })
		}, "", []int{1, 2}, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r, story, agent := waiverStory(t)
			th := askWaiver(t, r, story.ID, agent, 2, 3)
			if c.before != nil {
				c.before(t, r, story.ID, agent, th.ID)
			}
			got, err := Resolve(r, th.ID, "alex", c.reason, t0.Add(time.Hour))
			if c.refused != nil {
				var refused *UnsettledWaiverError
				if !errors.As(err, &refused) || !slices.Equal(refused.Ask.Unsettled, c.refused) {
					t.Fatalf("the resolve answers %v, want a refusal of %v", err, c.refused)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if want := "Resolved: of " + story.ID + ", " + c.says; lastEntry(got) != want {
				t.Errorf("resolved with %q, want %q", lastEntry(got), want)
			}
		})
	}
}

func TestResolvingAnAskWhoseStoryCannotBeRead(t *testing.T) {
	r, story, agent := waiverStory(t)
	th := askWaiver(t, r, story.ID, agent, 2)
	it, err := r.Get(story.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(it.Path); err != nil {
		t.Fatal(err)
	}
	got, err := Resolve(r, th.ID, "alex", "", t0.Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if want := "Resolved: the waivers this thread asked for could not be read from " + story.ID + "."; lastEntry(got) != want {
		t.Errorf("resolved with %q, want %q", lastEntry(got), want)
	}
	if ask := got.WaiverAsk(r); ask.Error == "" || len(ask.Criteria) != 1 || len(ask.Unsettled) != 0 {
		t.Errorf("the ask is %+v", ask)
	}
}

func TestAnAskThatNamesNothingToWaiveOpensNoThread(t *testing.T) {
	r, story, agent := waiverStory(t)
	task, err := r.Create(workitem.NewOptions{Type: workitem.Task, Title: "T", Parent: story.ID, Owner: "alex", Now: t0})
	if err != nil {
		t.Fatal(err)
	}
	waive(t, r, story.ID, 4, t0)
	for _, c := range []struct {
		name, on string
		ns       []int
		says     string
	}{
		{"on a document", "design/system/plan.md", []int{2}, "is not a story"},
		{"on a task", task.ID, []int{2}, "is not a story"},
		{"no such number", story.ID, []int{2, 5}, "no acceptance criterion 5"},
		{"zero", story.ID, []int{0}, "no acceptance criterion 0"},
		{"ticked", story.ID, []int{1}, "is ticked"},
		{"waived already", story.ID, []int{4}, "is waived already, by alex"},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, err := New(r, NewOptions{Title: "Waive it?", On: c.on, Author: agent, Text: "Please.", AskWaiver: c.ns, Now: t0})
			if err == nil || !strings.Contains(err.Error(), c.says) {
				t.Errorf("opening answers %v, want one saying %q", err, c.says)
			}
			if all, _ := List(r); len(all) != 0 {
				t.Errorf("%d threads were opened", len(all))
			}
		})
	}
}

// A thread that asks for no waiver is written as before the ask existed.
func TestAThreadThatAsksNoWaiverIsAsBefore(t *testing.T) {
	r, story, agent := waiverStory(t)
	th, err := New(r, NewOptions{Title: "Which way", On: story.ID, Author: agent, Text: "Which?", Now: t0})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Resolve(r, th.ID, "alex", "", t0.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(th.Path)
	if err != nil {
		t.Fatal(err)
	}
	want := "---\nid: TH-0001\ntitle: Which way\nanchor:\n  path: " + th.Anchor.Path + "\n  item: " + story.ID +
		"\nstatus: resolved\nparticipants: [" + agent + ", alex]\ncreated: 2026-09-17T21:00:00Z\nupdated: 2026-09-17T22:00:00Z\n---\n" +
		"\n# TH-0001 Which way\n\nOn " + th.Anchor.Path + ".\n\n## Entries\n\n### 2026-09-17T21:00:00Z " + agent + "\nWhich?\n\n### 2026-09-17T22:00:00Z alex\nResolved.\n"
	if string(data) != want {
		t.Errorf("the thread is\n%s\nwant\n%s", data, want)
	}
	if _, has := View(r, th)["waiver_ask"]; has {
		t.Error("the view of a thread that asks no waiver has waiver_ask")
	}
}
