package assistant

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

// fakeStarter runs each turn as its run says, recording the requests it was
// given; refuse, when set, is what Check refuses with.
type fakeStarter struct {
	mu     sync.Mutex
	refuse error
	reqs   []TurnRequest
	run    func(req TurnRequest, started func(pid int)) TurnResult
}

func (f *fakeStarter) Check() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.refuse
}

func (f *fakeStarter) Run(_ context.Context, req TurnRequest, started func(pid int)) TurnResult {
	f.mu.Lock()
	f.reqs = append(f.reqs, req)
	run := f.run
	f.mu.Unlock()
	return run(req, started)
}

func (f *fakeStarter) requests() []TurnRequest {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.reqs)
}

// answering is a starter whose turns answer "re: <message>" in the session
// "s-1" a first turn starts, or the one they resume.
func answering() *fakeStarter {
	return &fakeStarter{run: func(req TurnRequest, started func(pid int)) TurnResult {
		started(4242)
		session := req.Session
		if session == "" {
			session = "s-1"
		}
		return TurnResult{Reply: "re: " + req.Message, Session: session, Log: "/logs/turn.log"}
	}}
}

func clock() func() time.Time {
	var mu sync.Mutex
	at := t0
	return func() time.Time {
		mu.Lock()
		defer mu.Unlock()
		at = at.Add(time.Second)
		return at
	}
}

func authors(c Conversation) []string {
	var out []string
	for _, m := range c.Messages {
		out = append(out, m.Author+": "+m.Text)
	}
	return out
}

func TestSendStartsAConversationWhoseFirstTurnStartsTheSession(t *testing.T) {
	s, _ := newStore(t)
	st := answering()
	c, err := Send(context.Background(), s, st, "", "What is in progress?", clock())
	if err != nil {
		t.Fatal(err)
	}
	if got := st.requests(); len(got) != 1 || !reflect.DeepEqual(got[0], TurnRequest{Conversation: c.ID, Message: "What is in progress?"}) {
		t.Fatalf("requests = %+v, want one first turn with no session and no resume", got)
	}
	want := []string{"operator: What is in progress?", "assistant: re: What is in progress?"}
	if got := authors(c); !slices.Equal(got, want) {
		t.Errorf("messages = %q, want %q", got, want)
	}
	got, err := s.Get(c.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Session != "s-1" {
		t.Errorf("session = %q, want the one the first turn started, s-1", got.Session)
	}
	if got.Turn != nil {
		t.Errorf("turn = %+v once it ended, want none", got.Turn)
	}
}

func TestSendResumesTheConversationsSession(t *testing.T) {
	s, _ := newStore(t)
	st := answering()
	now := clock()
	c, err := Send(context.Background(), s, st, "", "First", now)
	if err != nil {
		t.Fatal(err)
	}
	c, err = Send(context.Background(), s, st, c.ID, "Second", now)
	if err != nil {
		t.Fatal(err)
	}
	reqs := st.requests()
	if len(reqs) != 2 || !reflect.DeepEqual(reqs[1], TurnRequest{Conversation: c.ID, Message: "Second", Session: "s-1", Resume: true}) {
		t.Fatalf("requests = %+v, want the second to resume session s-1", reqs)
	}
	want := []string{"operator: First", "assistant: re: First", "operator: Second", "assistant: re: Second"}
	if got := authors(c); !slices.Equal(got, want) {
		t.Errorf("messages = %q, want %q", got, want)
	}
}

func TestSendRecordsANewSessionATurnRanIn(t *testing.T) {
	s, _ := newStore(t)
	c := mustCreate(t, s, "First", t0)
	if _, err := s.SetSession(c.ID, "s-1"); err != nil {
		t.Fatal(err)
	}
	st := &fakeStarter{run: func(TurnRequest, func(int)) TurnResult {
		return TurnResult{Reply: "ok", Session: "s-2"}
	}}
	if _, err := Send(context.Background(), s, st, c.ID, "Again", clock()); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.Get(c.ID); got.Session != "s-2" {
		t.Errorf("session = %q, want s-2, the one the turn ran in", got.Session)
	}
}

func TestSendMarksTheTurnWhileItRuns(t *testing.T) {
	s, _ := newStore(t)
	var during *Turn
	st := &fakeStarter{}
	st.run = func(req TurnRequest, started func(pid int)) TurnResult {
		started(77)
		c, err := s.Get(req.Conversation)
		if err != nil {
			t.Error(err)
		}
		during = c.Turn
		return TurnResult{Reply: "done"}
	}
	c, err := Send(context.Background(), s, st, "", "Hello", clock())
	if err != nil {
		t.Fatal(err)
	}
	if during == nil || during.PID != 77 || during.Started.IsZero() {
		t.Errorf("turn while it ran = %+v, want pid 77 and its start", during)
	}
	if c.Turn != nil {
		t.Errorf("turn after = %+v, want none", c.Turn)
	}
}

func TestAMessageSentWhileATurnRunsWaitsForIt(t *testing.T) {
	s, _ := newStore(t)
	now := clock()
	first, err := Send(context.Background(), s, answering(), "", "Start", now)
	if err != nil {
		t.Fatal(err)
	}
	running, release := make(chan struct{}), make(chan struct{})
	st := &fakeStarter{}
	st.run = func(req TurnRequest, started func(pid int)) TurnResult {
		if req.Message == "One" {
			close(running)
			<-release
		}
		return TurnResult{Reply: "re: " + req.Message, Session: req.Session}
	}
	done := make(chan error, 2)
	go func() {
		_, err := Send(context.Background(), s, st, first.ID, "One", now)
		done <- err
	}()
	<-running
	go func() {
		_, err := Send(context.Background(), s, st, first.ID, "Two", now)
		done <- err
	}()
	// The second waits on the turn lock: its message is not appended yet.
	time.Sleep(200 * time.Millisecond)
	c, err := s.Get(first.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got := authors(c); slices.Contains(got, "operator: Two") {
		t.Fatalf("the second message was appended while the first turn ran: %q", got)
	}
	close(release)
	for range 2 {
		if err := <-done; err != nil {
			t.Fatal(err)
		}
	}
	c, err = s.Get(first.ID)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"operator: Start", "assistant: re: Start", "operator: One", "assistant: re: One", "operator: Two", "assistant: re: Two"}
	if got := authors(c); !slices.Equal(got, want) {
		t.Errorf("messages = %q, want %q", got, want)
	}
}

func TestAFailedTurnIsSaidByFlaiNamingItsLog(t *testing.T) {
	for name, res := range map[string]TurnResult{
		"failed":        {Failed: "ended (exit 1)", Log: "/logs/t.log"},
		"no final text": {Log: "/logs/t.log"},
	} {
		t.Run(name, func(t *testing.T) {
			s, _ := newStore(t)
			st := &fakeStarter{run: func(TurnRequest, func(int)) TurnResult { return res }}
			c, err := Send(context.Background(), s, st, "", "Hello", clock())
			if err != nil {
				t.Fatal(err)
			}
			last := c.Messages[len(c.Messages)-1]
			if len(c.Messages) != 2 || last.Author != AuthorFlai || !strings.Contains(last.Text, "failed") || !strings.Contains(last.Text, "/logs/t.log") {
				t.Errorf("messages = %+v, want the operator's then flai's word that the turn failed, naming its log", c.Messages)
			}
			if res.Failed != "" && !strings.Contains(last.Text, res.Failed) {
				t.Errorf("flai's message %q does not say why: %q", last.Text, res.Failed)
			}
			if c.Session != "" {
				t.Errorf("session = %q after a turn that named none, want none", c.Session)
			}
		})
	}
}

func TestARefusedSendWritesNothing(t *testing.T) {
	refusal := errors.New("the assistant host action is off for this project: flai serve enable assistant")
	s, dir := newStore(t)
	st := answering()
	st.refuse = refusal
	if _, err := Send(context.Background(), s, st, "", "Hello", clock()); !errors.Is(err, refusal) {
		t.Fatalf("err = %v, want the refusal", err)
	}
	if list, err := s.List(); err != nil || len(list) != 0 {
		t.Fatalf("conversations after a refused start = %+v, %v; want none", list, err)
	}

	st.refuse = nil
	c, err := Send(context.Background(), s, st, "", "Hello", clock())
	if err != nil {
		t.Fatal(err)
	}
	st.refuse = refusal
	if _, err := Send(context.Background(), s, st, c.ID, "Again", clock()); !errors.Is(err, refusal) {
		t.Fatalf("err = %v, want the refusal", err)
	}
	got, err := s.Get(c.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Messages) != 2 || len(st.requests()) != 1 {
		t.Errorf("a refused message was written or run: messages %+v, turns %d (in %s)", got.Messages, len(st.requests()), dir)
	}
}

func TestSendRefusesAnEmptyMessageAndAMissingConversation(t *testing.T) {
	s, _ := newStore(t)
	st := answering()
	if _, err := Send(context.Background(), s, st, "", "  \n", clock()); err == nil {
		t.Error("an empty message was sent")
	}
	if _, err := Send(context.Background(), s, st, "c-20261212T230000Z-abcdef", "Hello", clock()); !errors.Is(err, ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
	if len(st.requests()) != 0 {
		t.Errorf("turns run = %d, want none", len(st.requests()))
	}
}

func TestSendWithTellsSentOnceTheMessageIsInBeforeItsTurnRuns(t *testing.T) {
	s, _ := newStore(t)
	st := answering()
	now := clock()
	var told []Conversation
	sent := func(c Conversation) {
		told = append(told, c)
		stored, err := s.Get(c.ID)
		if err != nil {
			t.Fatal(err)
		}
		if last := stored.Messages[len(stored.Messages)-1]; last.Author != AuthorOperator || len(st.requests()) != len(told)-1 {
			t.Errorf("told before the message was in or after its turn ran: last %+v, turns %d", last, len(st.requests()))
		}
		if unlock, err := s.LockTurn(c.ID, 50*time.Millisecond); err == nil {
			unlock()
			t.Error("told while the turn lock was free")
		}
	}
	first, err := SendWith(context.Background(), s, st, "", "First", SendOptions{Now: now, Sent: sent})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := SendWith(context.Background(), s, st, first.ID, "Second", SendOptions{Now: now, Sent: sent}); err != nil {
		t.Fatal(err)
	}
	if len(told) != 2 || told[0].ID != first.ID || told[1].ID != first.ID || authors(told[1])[2] != "operator: Second" {
		t.Errorf("told %+v, want the new conversation, then it with the second message", told)
	}
}

func TestSendWithRefusesAHeldTurnLockOnceTurnWaitIsOver(t *testing.T) {
	s, _ := newStore(t)
	c := mustCreate(t, s, "First", t0)
	unlock, err := s.LockTurn(c.ID, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer unlock()
	st := answering()
	told := false
	opt := SendOptions{Now: clock(), TurnWait: 50 * time.Millisecond, Sent: func(Conversation) { told = true }}
	if _, err := SendWith(context.Background(), s, st, c.ID, "Again", opt); !errors.Is(err, ErrTurnHeld) {
		t.Fatalf("err = %v, want ErrTurnHeld", err)
	}
	if got, _ := s.Get(c.ID); len(got.Messages) != 1 || told || len(st.requests()) != 0 {
		t.Errorf("a refused message was written, told, or run: messages %+v, told %v, turns %d", got.Messages, told, len(st.requests()))
	}
	if _, err := SendWith(context.Background(), s, st, "c-20261212T230000Z-abcdef", "Hello", opt); !errors.Is(err, ErrNotFound) || errors.Is(err, ErrTurnHeld) {
		t.Errorf("err = %v, want ErrNotFound alone", err)
	}
}

// S-0970: what the operator allows for a message reaches the turn that
// answers it and is kept on their message, not on the reply; the next
// message, which allows nothing, gives its turn nothing.
func TestAnAllowanceIsForTheTurnThatAnswersItsMessage(t *testing.T) {
	s, _ := newStore(t)
	st := answering()
	c, err := SendWith(context.Background(), s, st, "", "Deploy it", SendOptions{Now: clock(), Allowed: []string{"manage_deployments"}})
	if err != nil {
		t.Fatal(err)
	}
	if c, err = SendWith(context.Background(), s, st, c.ID, "And S-0002?", SendOptions{Now: clock()}); err != nil {
		t.Fatal(err)
	}
	if _, err = SendWith(context.Background(), s, st, c.ID, "Yes", SendOptions{Now: clock(), Allowed: []string{"use_kluster", "run_scripts"}}); err != nil {
		t.Fatal(err)
	}
	var given [][]string
	for _, r := range st.requests() {
		given = append(given, r.Allowed)
	}
	if want := [][]string{{"manage_deployments"}, nil, {"use_kluster", "run_scripts"}}; !reflect.DeepEqual(given, want) {
		t.Errorf("the turns were allowed %q, want %q", given, want)
	}
	if c, err = s.Get(c.ID); err != nil {
		t.Fatal(err)
	}
	var kept [][]string
	for _, m := range c.Messages {
		kept = append(kept, m.Allowed)
	}
	if want := [][]string{{"manage_deployments"}, nil, nil, nil, {"use_kluster", "run_scripts"}, nil}; !reflect.DeepEqual(kept, want) {
		t.Errorf("the messages keep %q as allowed, want %q", kept, want)
	}
}
