package inbox

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/threads"
)

// ADR-0412: an agent's last look is the time of its newest CatchUp, and it
// passed a reply on a thread that awaits the agent when it came in a later
// second, or in the reply's own and reported it; asking changes nothing of
// the cursor, so that the agent is told next what it would have been.
func TestLastLookTellsWhatTheAgentsNewestLookPassed(t *testing.T) {
	f := setup(t)
	agent := "builder-" + f.story.ID
	look := func(at time.Time) Look {
		t.Helper()
		items, err := f.repo.List(true)
		if err != nil {
			t.Fatal(err)
		}
		if _, _, err := CatchUp(f.repo, Reader{Agent: agent, Own: f.story.ID}, f.story.ID, false, at, items); err != nil {
			t.Fatal(err)
		}
		path := cursorPath(f.repo, agent)
		before, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		got, ok := LastLook(f.repo, agent)
		if !ok || !got.At.Equal(at) {
			t.Fatalf("last look %v, %v, want one at %v", got.At, ok, at)
		}
		if after, _ := os.ReadFile(path); string(after) != string(before) {
			t.Errorf("asking changed the cursor:\n%s\nto\n%s", before, after)
		}
		return got
	}
	at := t0.Add(time.Hour)
	if look(at.Add(-time.Second)).PassedReply("TH-0001", at) {
		t.Error("a look before the reply passed it")
	}
	silent := look(at) // in the reply's second, before the reply was written
	th, err := threads.New(f.repo, threads.NewOptions{Title: "Which port?", On: f.story.ID, Author: "alex", Text: "Eight or nine?", Now: at})
	if err != nil {
		t.Fatal(err)
	}
	if silent.PassedReply(th.ID, at) {
		t.Error("a look in the reply's second that did not report it passed it")
	}
	told := look(at)
	if !told.PassedReply(th.ID, at) {
		t.Error("the look in the reply's second that reported it did not pass it")
	}
	if told.PassedReply("TH-9999", at) {
		t.Error("the look passed a reply on another thread in its second")
	}
	if !look(at.Add(time.Second)).PassedReply(th.ID, at) {
		t.Error("a look after the reply did not pass it")
	}
}

// ADR-0412: an agent with no name, no cursor, or a damaged one has no look on
// record.
func TestLastLookFindsNoneInAMissingOrDamagedCursor(t *testing.T) {
	f := setup(t)
	if l, ok := LastLook(f.repo, "builder"); ok {
		t.Errorf("no cursor: %+v", l)
	}
	if err := os.MkdirAll(filepath.Join(f.repo.CacheDir(), "mcp"), 0o755); err != nil {
		t.Fatal(err)
	}
	for name, data := range map[string]string{
		"empty file": "", "not JSON": "{", "no seen": `{"keys":{}}`, "an empty seen": `{"seen":""}`, "a seen that is no time": `{"seen":"yesterday"}`,
	} {
		if err := os.WriteFile(cursorPath(f.repo, "builder"), []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
		if l, ok := LastLook(f.repo, "builder"); ok {
			t.Errorf("%s: %+v", name, l)
		}
	}
	// the name every nameless reader's cursor is kept under is no agent's look
	if err := os.WriteFile(cursorPath(f.repo, ""), []byte(`{"seen":"2026-09-18T09:00:00Z"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if l, ok := LastLook(f.repo, ""); ok {
		t.Errorf("no name: %+v", l)
	}
}
