package hostapi

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/channel"
	"github.com/bytepunx/system-flow/flai/internal/usage"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// subagentHarbour is harbour with sub-agent runs in its usage: Berths
// (S-0001) ran explorer and verifier, Cranes (S-0002) explorer at an older
// time, the archived Survey (S-0003) explorer between the two, Moorings
// (S-0004) has usage and no sub-agent runs, and the epic and Berths' task
// carry explorer runs that are not a story's.
func subagentHarbour(t *testing.T) channel.Project {
	t.Helper()
	p := harbour(t)
	repo, err := workitem.Open(p.Root)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repo.Create(workitem.NewOptions{Type: workitem.Story, Title: "Moorings", Parent: "E-0001", Owner: "olive", Now: t0}); err != nil {
		t.Fatal(err)
	}
	set := func(id string, subagents ...usage.Subagent) {
		t.Helper()
		it, err := repo.Get(id)
		if err != nil {
			t.Fatal(err)
		}
		it.Usage = &usage.Usage{Source: usage.SourceLog, Seconds: 600, Models: []usage.Model{{Model: "m", Input: 10, Cost: 2}}, Subagents: subagents}
		if err := repo.Save(it); err != nil {
			t.Fatal(err)
		}
	}
	set("S-0001",
		usage.Subagent{Type: "explorer", Runs: 3, Calls: 40, Cost: 1.5, Last: "2026-12-10T10:00:00Z"},
		usage.Subagent{Type: "verifier", Runs: 1, Calls: 12, Cost: 0.75, Last: "2026-12-10T11:00:00Z"})
	set("S-0002", usage.Subagent{Type: "explorer", Runs: 1, Calls: 5, Cost: 0.25, Last: "2026-12-01T09:00:00Z"})
	set("S-0003", usage.Subagent{Type: "explorer", Runs: 2, Calls: 20, Cost: 1, Last: "2026-12-05T08:00:00Z"})
	set("S-0004")
	set("E-0001", usage.Subagent{Type: "explorer", Runs: 9, Calls: 90, Cost: 9, Last: "2026-12-11T00:00:00Z"})
	set("T-0001", usage.Subagent{Type: "explorer", Runs: 9, Calls: 90, Cost: 9, Last: "2026-12-11T00:00:00Z"})
	return p
}

// S-0958, ADR-0370 §5: usage.subagents answers every story, archived ones
// included, whose usage names the type, newest first, with that type's
// runs, calls, cost, and newest run; not an epic or a task, and not a story
// whose usage names no sub-agent.
func TestUsageSubagentsListsTheStoriesThatRanAType(t *testing.T) {
	p := subagentHarbour(t)
	var got SubagentStories
	if e := call(t, p, "usage.subagents", `{"type":"explorer"}`, &got); e != nil {
		t.Fatal(e)
	}
	want := SubagentStories{Type: "explorer", Stories: []SubagentStory{
		{ID: "S-0001", Title: "Berths", Status: workitem.Ready, Runs: 3, Calls: 40, Cost: 1.5, Last: "2026-12-10T10:00:00Z"},
		{ID: "S-0003", Title: "Survey", Status: workitem.Done, Runs: 2, Calls: 20, Cost: 1, Last: "2026-12-05T08:00:00Z"},
		{ID: "S-0002", Title: "Cranes", Status: workitem.Backlog, Runs: 1, Calls: 5, Cost: 0.25, Last: "2026-12-01T09:00:00Z"},
	}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("explorer:\n got %+v\nwant %+v", got, want)
	}

	got = SubagentStories{}
	if e := call(t, p, "usage.subagents", `{"type":"verifier"}`, &got); e != nil {
		t.Fatal(e)
	}
	want = SubagentStories{Type: "verifier", Stories: []SubagentStory{
		{ID: "S-0001", Title: "Berths", Status: workitem.Ready, Runs: 1, Calls: 12, Cost: 0.75, Last: "2026-12-10T11:00:00Z"},
	}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("verifier:\n got %+v\nwant %+v", got, want)
	}
}

// An unknown type answers an empty list, never null, so the page shows none.
func TestUsageSubagentsAnswersAnEmptyListForATypeNoStoryRan(t *testing.T) {
	p := subagentHarbour(t)
	var raw map[string]any
	if e := call(t, p, "usage.subagents", `{"type":"general-purpose"}`, &raw); e != nil {
		t.Fatal(e)
	}
	stories, ok := raw["stories"].([]any)
	if !ok || len(stories) != 0 || raw["type"] != "general-purpose" {
		t.Errorf("a type no story ran answers its type and an empty array: %#v", raw)
	}
}

// A call that names no type, or a blank one, is refused as invalid params
// with what to give.
func TestUsageSubagentsRefusesACallWithNoType(t *testing.T) {
	p := subagentHarbour(t)
	for _, params := range []string{``, `{}`, `{"type":""}`, `{"type":"  "}`, `[]`, `{"type":3}`} {
		var got SubagentStories
		e := call(t, p, "usage.subagents", params, &got)
		if e == nil || e.Code != channel.CodeInvalidParams {
			t.Errorf("%q: want invalid params, got %+v %+v", params, e, got)
			continue
		}
		if params != `[]` && params != `{"type":3}` && !strings.Contains(e.Message, `{"type":"explorer"}`) {
			t.Errorf("%q: the refusal names no example of a type: %s", params, e.Message)
		}
	}
}

// Newest first by last, an empty last after every other, ties by ID, the
// highest first.
func TestNewestRunFirst(t *testing.T) {
	stories := []SubagentStory{
		{ID: "S-0009", Last: ""},
		{ID: "S-0002", Last: "2026-12-01T09:00:00Z"},
		{ID: "S-0010", Last: "2026-12-01T09:00:00Z"},
		{ID: "S-0003", Last: ""},
		{ID: "S-0001", Last: "2026-12-02T00:00:00Z"},
	}
	slices.SortFunc(stories, newestRunFirst)
	var ids []string
	for _, s := range stories {
		ids = append(ids, s.ID)
	}
	if want := []string{"S-0001", "S-0010", "S-0002", "S-0009", "S-0003"}; !slices.Equal(ids, want) {
		t.Errorf("order: got %v, want %v", ids, want)
	}
}
