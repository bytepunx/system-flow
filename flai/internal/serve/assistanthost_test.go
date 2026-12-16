//go:build !windows

package serve

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/assistant"
	"github.com/bytepunx/system-flow/flai/internal/hostapi"
)

// hostOf is an assistant host serving the lab's project, key t, under life.
func hostOf(lab *agentLab, life context.Context) *assistantHost {
	return newAssistantHost(func(key, root string) (Options, Entry, context.Context, bool) {
		if key != "t" || root != lab.root {
			return Options{}, Entry{}, nil, false
		}
		return lab.o, Entry{Key: "t", Name: "t", Root: lab.root}, life, true
	})
}

// turnRunning waits until conversation id's turn is marked as running.
func (lab *agentLab) turnRunning(id string) {
	lab.t.Helper()
	s := AssistantStore(lab.o, Entry{Key: "t", Root: lab.root})
	waitFor(lab.t, "the turn in conversation "+id+" marked as running", func() bool {
		c, err := s.Get(id)
		return err == nil && c.Turn != nil
	})
}

// releaseTurn lets the assistant stub's held turns end.
func (lab *agentLab) releaseTurn() {
	_ = os.WriteFile(filepath.Join(lab.outDir, "release"), nil, 0o644)
}

// ADR-0374 § 2: assistant.send answers the conversation's id once the
// operator's message is in it, before its turn ends; the turn runs on under
// the project's context, not the request's, and flai serve waits for it.
func TestAssistantHostSendAnswersOnceTheMessageIsIn(t *testing.T) {
	lab := assistantLab(t)
	lab.hold()
	h := hostOf(lab, context.Background())
	request, cancel := context.WithCancel(context.Background())
	id, err := h.Send(request, "t", lab.root, "", "What is in progress?", nil)
	cancel()
	if err != nil {
		t.Fatal(err)
	}
	s := AssistantStore(lab.o, Entry{Key: "t", Root: lab.root})
	c, err := s.Get(id)
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Messages) != 1 || c.Messages[0].Author != assistant.AuthorOperator {
		t.Fatalf("messages once answered = %+v, want the operator's alone", c.Messages)
	}
	lab.turnGiven(1)
	lab.releaseTurn()
	h.wait()
	c, err = s.Get(id)
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Messages) != 2 || lastMessage(c).Text != "The answer." || c.Turn != nil {
		t.Errorf("conversation once the turn ended = %+v, want its reply and no turn", c)
	}
}

// ADR-0374 § 2: a send the assistant refuses writes nothing and starts no
// turn, its refusal an *AssistantRefusal saying what to turn on; a project
// flai serve does not serve is an error.
func TestAssistantHostRefusedSendWritesNothing(t *testing.T) {
	lab := assistantLab(t)
	lab.cfg.Assistant = false
	h := hostOf(lab, context.Background())
	_, err := h.Send(context.Background(), "t", lab.root, "", "Hello", nil)
	var no *hostapi.AssistantRefusal
	if !errors.As(err, &no) || !strings.Contains(no.Why, "flai serve enable assistant") {
		t.Fatalf("err = %v, want a refusal saying flai serve enable assistant", err)
	}
	if err := h.Check("t", lab.root); err == nil || !strings.Contains(err.Error(), "flai serve enable assistant") {
		t.Errorf("Check = %v, want the same refusal", err)
	}
	h.wait()
	if list, err := AssistantStore(lab.o, Entry{Key: "t", Root: lab.root}).List(); err != nil || len(list) != 0 {
		t.Errorf("conversations = %+v, %v; want none", list, err)
	}
	if _, err := os.Stat(filepath.Join(lab.outDir, "turn-1.txt")); err == nil {
		t.Error("the assistant's harness was started")
	}
	if _, err := h.Send(context.Background(), "other", lab.root, "", "Hello", nil); err == nil || !strings.Contains(err.Error(), "does not serve project other") {
		t.Errorf("a project not served: %v, want an error saying so", err)
	}
}

// ADR-0374 § 2: a send to a conversation whose turn runs, or whose turn lock
// a message waiting holds, is refused with nothing written, saying to wait
// for its reply, rather than queued behind it; an unknown conversation is
// not found.
func TestAssistantHostSendIsRefusedWhileATurnRuns(t *testing.T) {
	lab := assistantLab(t)
	lab.hold()
	h := hostOf(lab, context.Background())
	id, err := h.Send(context.Background(), "t", lab.root, "", "Hold on", nil)
	if err != nil {
		t.Fatal(err)
	}
	lab.turnRunning(id)
	var no *hostapi.AssistantRefusal
	if _, err := h.Send(context.Background(), "t", lab.root, id, "And now?", nil); !errors.As(err, &no) || !strings.Contains(no.Why, "a turn runs in conversation "+id) || !strings.Contains(no.Why, "wait for its reply") {
		t.Errorf("a send while the turn runs: %v, want a refusal saying to wait for its reply", err)
	}

	s := AssistantStore(lab.o, Entry{Key: "t", Root: lab.root})
	waiting, err := s.Create("Waiting", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	unlock, err := s.LockTurn(waiting.ID, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.Send(context.Background(), "t", lab.root, waiting.ID, "Me too", nil); !errors.As(err, &no) || !strings.Contains(no.Why, "waits for its turn or runs one") {
		t.Errorf("a send while a message holds the turn lock: %v, want a refusal saying a message waits", err)
	}
	unlock()
	if c, _ := s.Get(waiting.ID); len(c.Messages) != 1 {
		t.Errorf("a refused message was written: %+v", c.Messages)
	}
	if _, err := h.Send(context.Background(), "t", lab.root, "c-20261212T230000Z-abcdef", "Hello", nil); !errors.Is(err, assistant.ErrNotFound) {
		t.Errorf("an unknown conversation: %v, want ErrNotFound", err)
	}
	lab.releaseTurn()
	h.wait()
	if c, _ := s.Get(id); len(c.Messages) != 2 {
		t.Errorf("messages = %+v, want the first message and its reply alone", c.Messages)
	}
}

// ADR-0374 § 2: a delete is refused while a turn runs in the conversation,
// and deletes it once the turn ended.
func TestAssistantHostDeleteIsRefusedWhileATurnRuns(t *testing.T) {
	lab := assistantLab(t)
	lab.hold()
	h := hostOf(lab, context.Background())
	id, err := h.Send(context.Background(), "t", lab.root, "", "Hold on", nil)
	if err != nil {
		t.Fatal(err)
	}
	lab.turnRunning(id)
	var no *hostapi.AssistantRefusal
	if err := h.Delete("t", lab.root, id); !errors.As(err, &no) || !strings.Contains(no.Why, "a turn runs in conversation "+id) {
		t.Errorf("a delete while the turn runs: %v, want a refusal", err)
	}
	lab.releaseTurn()
	h.wait()
	if err := h.Delete("t", lab.root, id); err != nil {
		t.Fatalf("a delete once the turn ended: %v", err)
	}
	if err := h.Delete("t", lab.root, id); !errors.Is(err, assistant.ErrNotFound) {
		t.Errorf("a delete again: %v, want ErrNotFound", err)
	}
}

// ADR-0374 § 2: a turn ends with its project's context, and once flai serve
// waited for the turns, a send starts none.
func TestAssistantHostTurnEndsWithItsProject(t *testing.T) {
	lab := assistantLab(t)
	lab.hold()
	life, stop := context.WithCancel(context.Background())
	h := hostOf(lab, life)
	id, err := h.Send(context.Background(), "t", lab.root, "", "Hold on", nil)
	if err != nil {
		t.Fatal(err)
	}
	lab.turnRunning(id)
	stop()
	h.wait()
	c, err := AssistantStore(lab.o, Entry{Key: "t", Root: lab.root}).Get(id)
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Messages) != 2 || lastMessage(c).Author != assistant.AuthorFlai || c.Turn != nil {
		t.Errorf("conversation once its project stopped = %+v, want flai's word that the turn ended", c)
	}
	var no *hostapi.AssistantRefusal
	if _, err := h.Send(context.Background(), "t", lab.root, id, "Again", nil); !errors.As(err, &no) || !strings.Contains(no.Why, "flai serve is stopping") {
		t.Errorf("a send once flai serve stopped: %v, want a refusal saying it is stopping", err)
	}
}

// S-0970: the dashboard's send allows permissions for its turn as the
// command does, and one that is no permission of the assistant's is refused.
func TestAssistantHostSendAllowsForItsTurn(t *testing.T) {
	lab := assistantLab(t)
	h := hostOf(lab, context.Background())
	var no *hostapi.AssistantRefusal
	if _, err := h.Send(context.Background(), "t", lab.root, "", "Publish", []string{"publish_releases"}); !errors.As(err, &no) || !strings.Contains(no.Why, "publish_releases") {
		t.Errorf("err = %v, want a refusal naming publish_releases", err)
	}
	if _, err := h.Send(context.Background(), "t", lab.root, "", "Run it", []string{"run_scripts"}); err != nil {
		t.Fatal(err)
	}
	if given := lab.turnGiven(1); !strings.Contains(given, "\nallow: run_scripts\n") {
		t.Errorf("the turn was not told what its message allows:\n%s", given)
	}
	h.wait()
}
