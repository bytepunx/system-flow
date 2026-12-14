package threads

import (
	"fmt"
	"sort"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// OnItems returns the threads still open or answered on one of the items, in
// thread ID order: those whose anchor is the item, by its ID in any padding
// or its file's path, or a story's narrative, and those whose story field
// names it, as NewByFlai's on system-flow.yaml does (S-0965).
func OnItems(r *workitem.Repo, ids []string) ([]*Thread, error) {
	want := idSet(ids)
	all, err := List(r)
	if err != nil {
		return nil, err
	}
	var out []*Thread
	for _, th := range all {
		if th.Open() && onOneOf(r, th, want) != "" {
			out = append(out, th)
		}
	}
	return out, nil
}

// idSet is the items' canonical IDs.
func idSet(ids []string) map[string]bool {
	want := map[string]bool{}
	for _, id := range ids {
		want[workitem.CanonicalID(id)] = true
	}
	return want
}

// onOneOf is the canonical ID of the item in want the thread is on, by its
// anchor or its story field, or empty when it is on none.
func onOneOf(r *workitem.Repo, th *Thread, want map[string]bool) string {
	if id := itemOf(r, th.Anchor); id != "" && want[id] {
		return id
	}
	if id := workitem.CanonicalID(th.Story); th.Story != "" && want[id] {
		return id
	}
	return ""
}

// ResolveOnItems resolves the threads OnItems returns for the items, each
// with a dated entry giving the reason, mirrors the narratives of their
// stories, and returns the resolved threads' IDs.
func ResolveOnItems(r *workitem.Repo, ids []string, author, reason string, now time.Time) ([]string, error) {
	open, err := OnItems(r, ids)
	if err != nil {
		return nil, err
	}
	want := idSet(ids)
	var resolved []string
	stories := map[string]bool{}
	for _, th := range open {
		if _, err := Resolve(r, th.ID, author, reason, now); err != nil {
			return resolved, fmt.Errorf("resolve %s on %s: %w; resolve it with flai thread resolve %s", th.ID, onOneOf(r, th, want), err, th.ID)
		}
		resolved = append(resolved, th.ID)
		if s := StoryOf(r, th); s != "" {
			stories[s] = true
		}
	}
	// An archived story's narrative has left wip/agents, and MirrorNarrative
	// skips it; a task archived alone may leave its story's narrative live.
	var ss []string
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
