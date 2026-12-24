package hostapi

import (
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/channel"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// storyInProgress is the story withStoryInProgress adds, in progress.
const storyInProgress = "S-0004"

// withStoryInProgress is withDocs's project with one more story, Moorings,
// moved to in-progress, whose narrative stream.open may open.
func withStoryInProgress(t *testing.T) channel.Project {
	t.Helper()
	p := withDocs(t)
	repo, err := workitem.Open(p.Root)
	if err != nil {
		t.Fatal(err)
	}
	it, err := repo.Create(workitem.NewOptions{Type: workitem.Story, Title: "Moorings", Parent: "E-0001", Owner: "olive", Now: t0})
	if err != nil {
		t.Fatal(err)
	}
	if it.ID != storyInProgress {
		t.Fatalf("the fixture's new story is %s, not %s", it.ID, storyInProgress)
	}
	data, _ := os.ReadFile(it.Path)
	if err := os.WriteFile(it.Path, []byte(strings.Replace(string(data), "## Acceptance criteria\n- [ ]\n", "## Acceptance criteria\n- [x] works\n", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	moveItem(t, p, it.ID, workitem.Ready, workitem.InProgress)
	return p
}

// moveItem moves the item id in p through states, in order.
func moveItem(t *testing.T, p channel.Project, id string, states ...string) {
	t.Helper()
	repo, err := workitem.Open(p.Root)
	if err != nil {
		t.Fatal(err)
	}
	for i, to := range states {
		it, err := repo.Get(id)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := repo.Transition(it, to, "olive", "", t0.Add(time.Duration(i+1)*time.Minute)); err != nil {
			t.Fatalf("%s to %s: %v", id, to, err)
		}
	}
}

// openNarrative calls stream.open on id in p with every host action off.
func openNarrative(p channel.Project, id string) (*recorder, *channel.Error) {
	rec := &recorder{ran: Ran{Stdout: []byte(`{"stream":"` + id + `","reopened":false}`)}}
	off := Host{Enabled: func(string, string) bool { return false }}
	_, e := writeMethods(rec.run, time.Now, off)["stream.open"](context.Background(), p, json.RawMessage(`{"id":"`+id+`",`+rid+`}`))
	return rec, e
}

// S-1043: stream.open runs flai stream open in the main checkout for a story
// in progress or in review, whether its narrative is missing (an open) or
// there without its worktree (a reopen, which flai tells apart), and no host
// action gates it: it runs with every one off.
func TestStreamOpenOpensAStoryInProgressOrInReview(t *testing.T) {
	if action, ok := writeAction("stream.open"); !ok || action != "" {
		t.Errorf("stream.open is the host action %q (a write: %v), want none, as the other stream writes", action, ok)
	}
	reopened := withStoryInProgress(t)
	repo, err := workitem.Open(reopened.Root)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(repo.NarrativePath(storyInProgress), []byte("# S-0004 Moorings\n\n## Current state\n\nbegun elsewhere\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	review := withStoryInProgress(t)
	reviewRepo, err := workitem.Open(review.Root)
	if err != nil {
		t.Fatal(err)
	}
	task, err := reviewRepo.Create(workitem.NewOptions{Type: workitem.Task, Title: "Bollards", Parent: storyInProgress, Owner: "olive", Now: t0})
	if err != nil {
		t.Fatal(err)
	}
	moveItem(t, review, task.ID, workitem.Ready, workitem.InProgress, workitem.Done)
	moveItem(t, review, storyInProgress, workitem.Review)
	for name, p := range map[string]channel.Project{"an open": withStoryInProgress(t), "a reopen": reopened, "a story in review": review} {
		rec, e := openNarrative(p, storyInProgress)
		if e != nil {
			t.Errorf("%s: %+v", name, e)
			continue
		}
		if len(rec.runs) != 1 || strings.Join(rec.runs[0].Args, " ") != "stream open S-0004 --json" || rec.runs[0].Dir != p.Root || rec.runs[0].Stdin != "" {
			t.Errorf("%s ran %+v, want flai stream open S-0004 --json in the main checkout %s", name, rec.runs, p.Root)
		}
	}
}

// S-1043: stream.open refuses, before flai runs, a story in the backlog,
// ready, or done, since flai stream open would start a ready one rather than
// open it, and a story no item has; an ID that is not a story's is the
// params' own refusal.
func TestStreamOpenRefusesAStoryNotInProgressOrInReview(t *testing.T) {
	p := withStoryInProgress(t)
	for id, c := range map[string]struct {
		code int
		says string
	}{
		"S-0001": {Rule, "S-0001 is ready"}, // withDocs: Berths
		"S-0002": {Rule, "S-0002 is backlog"},
		"S-0003": {Rule, "S-0003 is done"}, // archived
		"S-9999": {NotFound, "S-9999 is not a work item here"},
		"T-0001": {channel.CodeInvalidParams, "T-0001 is not a story"},
		"":       {channel.CodeInvalidParams, `"" is not an item ID`},
	} {
		rec, e := openNarrative(p, id)
		if e == nil || e.Code != c.code || !strings.HasPrefix(e.Message, c.says) || len(rec.runs) != 0 {
			t.Errorf("%q: error %+v, ran %d command(s); want code %d saying %q", id, e, len(rec.runs), c.code, c.says)
		}
	}
}
