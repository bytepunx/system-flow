package threads

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// leftOpenProject builds threads left open on finished items and threads on
// work still open, as an older flai left them (S-0965):
//
//	TH-0001 on S-0001, cancelled
//	TH-0002 on S-0002, done and not archived
//	TH-0003 on S-0003, done and archived
//	TH-0004 on S-0004's narrative, S-0004 done
//	TH-0005 on T-0001, done, of S-0002
//	TH-0006 on S-0006, open
//	TH-0007 on T-0002, done, of S-0006, open
//	TH-0008 on T-0003, cancelled, of S-0006, open
//	TH-0009 on system-flow.yaml, flai's own, its story S-0005, done
//	TH-0010 on S-0002, resolved already
//	TH-0011 on system-flow.yaml, with no story
func leftOpenProject(t *testing.T) *workitem.Repo {
	t.Helper()
	r := project(t)
	epic, err := r.Create(workitem.NewOptions{Type: workitem.Epic, Title: "E", Owner: "a", Now: t0})
	if err != nil {
		t.Fatal(err)
	}
	stories := map[string]*workitem.Item{}
	for i := 1; i <= 6; i++ {
		s, err := r.Create(workitem.NewOptions{Type: workitem.Story, Title: fmt.Sprintf("S%d", i), Parent: epic.ID, Owner: "a", Now: t0})
		if err != nil {
			t.Fatal(err)
		}
		stories[s.ID] = s
	}
	tasks := map[string]*workitem.Item{}
	for _, parent := range []string{"S-0002", "S-0006", "S-0006"} {
		tk, err := r.Create(workitem.NewOptions{Type: workitem.Task, Title: "T", Parent: parent, Owner: "a", Now: t0})
		if err != nil {
			t.Fatal(err)
		}
		tasks[tk.ID] = tk
	}
	for _, id := range []string{"S-0002", "S-0004"} {
		if _, err := r.OpenStream(stories[id], workitem.StreamOptions{Agent: "claude", Now: t0}); err != nil {
			t.Fatal(err)
		}
	}
	for _, on := range []string{"S-0001", "S-0002", "S-0003", "wip/agents/S-0004.md", "T-0001", "S-0006", "T-0002", "T-0003"} {
		if _, err := New(r, NewOptions{Title: "On " + on, On: on, Author: "alex", Text: "?", Now: t0}); err != nil {
			t.Fatal(err)
		}
	}
	setStatus(t, stories["S-0005"], "done")
	if th, err := NewByFlai(r, NewOptions{Title: "flai's own", On: "S-0005", Author: "flai serve", Text: "?", Now: t0}); err != nil || th.ID != "TH-0009" || th.Story != "S-0005" {
		t.Fatalf("NewByFlai: %+v, %v", th, err)
	}
	if _, err := New(r, NewOptions{Title: "Settled", On: "S-0002", Author: "alex", Text: "?", Now: t0}); err != nil {
		t.Fatal(err)
	}
	if _, err := Resolve(r, "TH-0010", "alex", "settled", t0); err != nil {
		t.Fatal(err)
	}
	if _, err := New(r, NewOptions{Title: "On the manifest", On: "system-flow.yaml", Author: "alex", Text: "?", Now: t0}); err != nil {
		t.Fatal(err)
	}
	if _, err := Reply(r, "TH-0005", "claude", "Yes.", t0.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"S-0002", "S-0004"} {
		if err := MirrorNarrative(r, id); err != nil {
			t.Fatal(err)
		}
	}
	setStatus(t, stories["S-0001"], "cancelled")
	setStatus(t, stories["S-0002"], "done")
	setStatus(t, stories["S-0003"], "done")
	archive(t, r, stories["S-0003"])
	setStatus(t, stories["S-0004"], "done")
	setStatus(t, tasks["T-0001"], "done")
	setStatus(t, tasks["T-0002"], "done")
	setStatus(t, tasks["T-0003"], "cancelled")
	return r
}

// the threads leftOpenProject leaves open on finished items, as OnFinished
// lists them.
var leftOpen = []Left{
	{Thread: "TH-0001", Status: "open", Item: "S-0001", Finished: "S-0001", State: "cancelled", Reason: "S-0001 was cancelled"},
	{Thread: "TH-0002", Status: "open", Item: "S-0002", Finished: "S-0002", State: "done", Reason: "S-0002 was accepted"},
	{Thread: "TH-0003", Status: "open", Item: "S-0003", Finished: "S-0003", State: "archived", Reason: "S-0003 was archived"},
	{Thread: "TH-0004", Status: "open", Item: "S-0004", Finished: "S-0004", State: "done", Reason: "S-0004 was accepted"},
	{Thread: "TH-0005", Status: "answered", Item: "T-0001", Finished: "S-0002", State: "done", Reason: "S-0002 was accepted"},
	{Thread: "TH-0008", Status: "open", Item: "T-0003", Finished: "T-0003", State: "cancelled", Reason: "T-0003 was cancelled"},
	{Thread: "TH-0009", Status: "open", Item: "S-0005", Finished: "S-0005", State: "done", Reason: "S-0005 was accepted"},
}

// S-0965: OnFinished lists the threads open or answered on a cancelled, a
// done, or an archived story, on a story's narrative, on a task whose story
// finished or that was cancelled, and on system-flow.yaml by its story field,
// each with its item and reason, and writes nothing. It leaves out a thread
// on an open story, on a done task of an open story, one resolved already,
// and one on system-flow.yaml with no story.
func TestOnFinishedListsTheThreadsLeftOpenOnFinishedItems(t *testing.T) {
	r := leftOpenProject(t)
	all, err := List(r)
	if err != nil {
		t.Fatal(err)
	}
	before := map[string]string{}
	for _, th := range all {
		before[th.ID] = readFile(t, th.Path)
	}
	got, err := OnFinished(r)
	if err != nil {
		t.Fatal(err)
	}
	if fmt.Sprint(got) != fmt.Sprint(leftOpen) {
		t.Errorf("OnFinished:\n got %+v\nwant %+v", got, leftOpen)
	}
	for _, th := range all {
		if readFile(t, th.Path) != before[th.ID] {
			t.Errorf("OnFinished wrote %s", th.ID)
		}
	}
}

// S-0965: ResolveFinished resolves each thread OnFinished lists with a dated
// entry giving its reason, mirrors the narratives of their stories, and
// leaves every other thread as it was.
func TestResolveFinishedResolvesTheThreadsLeftOpenOnFinishedItems(t *testing.T) {
	r := leftOpenProject(t)
	if n := readFile(t, r.NarrativePath("S-0004")); !strings.Contains(n, "TH-0004") {
		t.Fatalf("the narrative lists TH-0004 before the sweep:\n%s", n)
	}
	untouched := map[string]string{}
	for _, id := range []string{"TH-0006", "TH-0007", "TH-0010", "TH-0011"} {
		th, err := Get(r, id)
		if err != nil {
			t.Fatal(err)
		}
		untouched[id] = readFile(t, th.Path)
	}
	got, err := ResolveFinished(r, "alex", t0.Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	var want []string
	for _, l := range leftOpen {
		want = append(want, l.Thread)
	}
	if strings.Join(got, " ") != strings.Join(want, " ") {
		t.Fatalf("ResolveFinished: %v, want %v", got, want)
	}
	for _, l := range leftOpen {
		th, err := Get(r, l.Thread)
		if err != nil {
			t.Fatal(err)
		}
		es := th.Entries()
		last := es[len(es)-1]
		if th.Open() || last.Author != "alex" || last.Text != "Resolved: "+l.Reason || last.At != "2026-09-17T22:00:00Z" {
			t.Errorf("%s: status %s, last entry %+v, want Resolved: %s", l.Thread, th.Status, last, l.Reason)
		}
	}
	for id, was := range untouched {
		th, _ := Get(r, id)
		if readFile(t, th.Path) != was {
			t.Errorf("%s must be left byte for byte", id)
		}
	}
	for _, id := range []string{"S-0002", "S-0004"} {
		if n := readFile(t, r.NarrativePath(id)); strings.Contains(n, "threads:start") {
			t.Errorf("the mirror of %s must drop the resolved threads:\n%s", id, n)
		}
	}
	if left, err := OnFinished(r); err != nil || len(left) != 0 {
		t.Errorf("nothing is left open on a finished item: %+v, %v", left, err)
	}
	if again, err := ResolveFinished(r, "alex", t0.Add(2*time.Hour)); err != nil || len(again) != 0 {
		t.Errorf("a second sweep resolves nothing: %v, %v", again, err)
	}
}

// S-0965: a thread on a story's narrative stays on the story once archiving
// moves the narrative, and NarrativeFile finds it there; another path names
// no narrative.
func TestNarrativeFileFollowsTheNarrativeIntoTheArchive(t *testing.T) {
	r, story, _ := onItems(t)
	live := r.NarrativePath(story.ID)
	rel := relPath(t, r, live)
	if got := NarrativeFile(r, rel); got != live {
		t.Errorf("live: %q, want %q", got, live)
	}
	archived := filepath.Join(r.ArchiveDir(), "agents", filepath.Base(live))
	if err := os.MkdirAll(filepath.Dir(archived), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(live, archived); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{rel, "wip/archive/agents/" + story.ID + ".md"} {
		if got := NarrativeFile(r, p); got != archived {
			t.Errorf("%s: %q, want %q", p, got, archived)
		}
	}
	for _, p := range []string{"design/system/plan.md", "wip/agents/S-0099.md"} {
		if got := NarrativeFile(r, p); got != "" {
			t.Errorf("%s: %q, want none", p, got)
		}
	}
}
