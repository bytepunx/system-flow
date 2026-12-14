package threads

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/workflow"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// A thread left open or answered on a finished item is read by nobody
// (ADR-0365). flai accept, flai move … cancelled, and flai archive resolve
// those they leave; flai thread resolve --finished sweeps those left before
// they did, and flai check's threads.archived names them (S-0965).

// Left is a thread left open or answered on a finished item.
type Left struct {
	Thread string `json:"thread"`
	Status string `json:"status"` // open or answered
	// Item is the item the thread is on, by its anchor or its story field.
	Item string `json:"item"`
	// Finished is the item whose finish leaves the thread unread: Item, or
	// the story of a task that is itself neither cancelled nor archived.
	Finished string `json:"finished"`
	// State is Finished's state, or archived when its file is in the archive.
	State string `json:"state"`
	// Reason is the resolving entry's, "<Finished> was accepted", "was
	// cancelled", or "was archived", the words flai accept, a cancellation,
	// and flai archive resolve with.
	Reason string `json:"reason"`
}

// ByID indexes items by their canonical IDs, for LeftOn.
func ByID(items []*workitem.Item) map[string]*workitem.Item {
	out := make(map[string]*workitem.Item, len(items))
	for _, it := range items {
		out[workitem.CanonicalID(it.ID)] = it
	}
	return out
}

// LeftOn is the finished item th is left open on, or nil when th is resolved,
// on no item, or on one still worked. byID is ByID of every item, archived
// ones included. Its item is the anchor's (its ID, its file's path, or a
// story's narrative), else the story its story field names. An epic or a
// story is finished when it is done, cancelled, or archived; a task when it is
// cancelled or archived, or when its story is finished. A task done while its
// story is open is not: its story's acceptance resolves the thread.
func LeftOn(r *workitem.Repo, byID map[string]*workitem.Item, th *Thread) *Left {
	if !th.Open() {
		return nil
	}
	id := itemOf(r, th.Anchor)
	if id == "" && th.Story != "" {
		id = workitem.CanonicalID(th.Story)
	}
	it := byID[id]
	if it == nil {
		return nil
	}
	fin := it
	if it.Type == workitem.Task && !it.Archived && !isCancelled(r, it) {
		fin = byID[workitem.CanonicalID(it.Parent)]
	}
	if fin == nil || (!fin.Closed() && !fin.Archived) {
		return nil
	}
	state, word := fin.Status, "accepted"
	switch {
	case fin.Archived:
		state, word = "archived", "archived"
	case isCancelled(r, fin):
		word = "cancelled"
	}
	return &Left{Thread: th.ID, Status: th.Status, Item: it.ID, Finished: fin.ID, State: state, Reason: fin.ID + " was " + word}
}

// isCancelled says whether the item is in the workflow's cancelled state.
func isCancelled(r *workitem.Repo, it *workitem.Item) bool {
	return r.Flow().Kind(it.Status) == workflow.KindCancelled
}

// OnFinished lists the threads left open or answered on finished items, in
// thread ID order, each with its item and the reason ResolveFinished gives.
// It writes nothing.
func OnFinished(r *workitem.Repo) ([]Left, error) {
	items, err := r.List(true)
	if err != nil {
		return nil, err
	}
	byID := ByID(items)
	all, err := List(r)
	if err != nil {
		return nil, err
	}
	out := []Left{}
	for _, th := range all {
		if l := LeftOn(r, byID, th); l != nil {
			out = append(out, *l)
		}
	}
	return out, nil
}

// ResolveFinished resolves the threads OnFinished lists, each with a dated
// entry "Resolved: <reason>", mirrors the narratives of their stories, and
// returns the resolved threads' IDs.
func ResolveFinished(r *workitem.Repo, author string, now time.Time) ([]string, error) {
	left, err := OnFinished(r)
	if err != nil {
		return nil, err
	}
	resolved := []string{}
	stories := map[string]bool{}
	for _, l := range left {
		th, err := Resolve(r, l.Thread, author, l.Reason, now)
		if err != nil {
			return resolved, fmt.Errorf("resolve %s on %s: %w; resolve it with flai thread resolve %s", l.Thread, l.Item, err, l.Thread)
		}
		resolved = append(resolved, l.Thread)
		if s := StoryOf(r, th); s != "" {
			stories[s] = true
		}
	}
	ss := make([]string, 0, len(stories))
	for s := range stories {
		ss = append(ss, s)
	}
	sort.Strings(ss)
	for _, s := range ss {
		if err := MirrorNarrative(r, s); err != nil {
			return resolved, fmt.Errorf("mirror the threads into the narrative of %s: %w", s, err)
		}
	}
	return resolved, nil
}

// NarrativeFile is the file a story's narrative named by rel, a repository
// path under wip/agents or wip/archive/agents, is in now, live or archived:
// archiving a story moves its narrative, and a thread on it stays anchored
// (ADR-0365 §2). Empty when rel names no narrative or neither file exists.
func NarrativeFile(r *workitem.Repo, rel string) string {
	if narrativeAt(r, rel) == "" {
		return ""
	}
	name := path.Base(filepath.ToSlash(strings.TrimSpace(rel)))
	for _, dir := range []string{r.AgentsDir(), filepath.Join(r.ArchiveDir(), "agents")} {
		if f := filepath.Join(dir, name); fileExists(f) {
			return f
		}
	}
	return ""
}

func fileExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && !st.IsDir()
}
