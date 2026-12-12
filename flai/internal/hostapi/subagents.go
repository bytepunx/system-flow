package hostapi

import (
	"cmp"
	"context"
	"encoding/json"
	"slices"
	"strings"

	"github.com/bytepunx/system-flow/flai/internal/channel"
	"github.com/bytepunx/system-flow/flai/internal/perf"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// SubagentStories is what usage.subagents answers (S-0958, ADR-0370 §5):
// the sub-agent type asked, and every story, archived ones included, whose
// usage names it, newest first. Stories is empty, never null, when none does.
type SubagentStories struct {
	Type    string          `json:"type"`
	Stories []SubagentStory `json:"stories"`
}

// SubagentStory is one story usage.subagents lists: the story, and its
// usage's entry for the type asked, its runs, calls, cost, and newest run,
// last, empty when the entry has none.
type SubagentStory struct {
	ID     string  `json:"id"`
	Title  string  `json:"title"`
	Status string  `json:"status"`
	Runs   int     `json:"runs"`
	Calls  int     `json:"calls"`
	Cost   float64 `json:"cost"`
	Last   string  `json:"last"`
}

func usageMethods() map[string]channel.Method {
	return map[string]channel.Method{
		// usage.subagents: the stories whose agents handed work to a
		// sub-agent type, for the Explorer and Verifier pages (S-0958,
		// ADR-0370 §5). A read under no host action.
		"usage.subagents": func(ctx context.Context, p channel.Project, raw json.RawMessage) (any, *channel.Error) {
			var in struct {
				Type string `json:"type"`
			}
			if e := params(raw, &in); e != nil {
				return nil, e
			}
			typ := strings.TrimSpace(in.Type)
			if typ == "" {
				return nil, bad(`give type, the sub-agent type whose stories to list, such as {"type":"explorer"}`)
			}
			done := perf.Track(ctx, "repo.open")
			repo, err := openRepo(p.Root)
			done()
			if err != nil {
				return nil, failed(err)
			}
			defer perf.Track(ctx, "repo.list")()
			out := SubagentStories{Type: typ, Stories: []SubagentStory{}}
			// the store's items are shared: read in place, copied into the answer
			err = repo.Visit(true, func(it *workitem.Item, _ bool) {
				if s, ok := subagentStory(it, typ); ok {
					out.Stories = append(out.Stories, s)
				}
			})
			if err != nil {
				return nil, failed(err)
			}
			slices.SortFunc(out.Stories, newestRunFirst)
			return out, nil
		},
	}
}

// subagentStory is it as usage.subagents lists it for typ, and whether it
// is listed: a story whose usage has an entry of that type.
func subagentStory(it *workitem.Item, typ string) (SubagentStory, bool) {
	if it.Type != workitem.Story || it.Usage == nil {
		return SubagentStory{}, false
	}
	for _, s := range it.Usage.Subagents {
		if s.Type == typ {
			return SubagentStory{ID: it.ID, Title: it.Title, Status: it.Status, Runs: s.Runs, Calls: s.Calls, Cost: s.Cost, Last: s.Last}, true
		}
	}
	return SubagentStory{}, false
}

// newestRunFirst orders stories by their newest run, newest first, a story
// with none last, and ties by ID, highest first. last is usage.TimeFormat,
// which compares as a string, and an empty one is the least of all.
func newestRunFirst(a, b SubagentStory) int {
	if c := cmp.Compare(b.Last, a.Last); c != 0 {
		return c
	}
	switch {
	case workitem.LessID(b.ID, a.ID):
		return -1
	case workitem.LessID(a.ID, b.ID):
		return 1
	}
	return 0
}
