package sendback

import (
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/storygit"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// S-0929: a send back of a story finished meanwhile is not lost: its thread
// is on system-flow.yaml, and the next one of the title writes on it.
func TestThreadOfAFinishedStoryIsOnTheManifest(t *testing.T) {
	t.Parallel()
	repo, st := newProject(t)
	st.Status = workitem.Cancelled
	if err := repo.Save(st); err != nil {
		t.Fatal(err)
	}
	title := storygit.SentBackPrefix + "story/" + st.ID + " stopped rebasing onto main"
	at := time.Now()
	first, err := Thread(repo, st.ID, title, "first", at)
	if err != nil {
		t.Fatal(err)
	}
	if first.Anchor != (threads.Anchor{Path: "system-flow.yaml"}) || first.Title != title {
		t.Errorf("the thread: %+v", first)
	}
	second, err := Thread(repo, st.ID, title, "second", at.Add(time.Minute))
	if err != nil || second.ID != first.ID || len(second.Entries()) != 2 {
		t.Errorf("the second: %+v, %v", second, err)
	}
}
