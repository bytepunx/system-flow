package assistant

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf8"
)

var t0 = time.Date(2026, 12, 12, 23, 0, 0, 0, time.UTC)

func newStore(t *testing.T) (Store, string) {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "assistant", "project")
	return Open(dir), dir
}

func mustCreate(t *testing.T, s Store, text string, at time.Time) Conversation {
	t.Helper()
	c, err := s.Create(text, at)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestCreateKeepsTheFirstMessageAndTitlesFromItsFirstLine(t *testing.T) {
	s, _ := newStore(t)
	c := mustCreate(t, s, "  What is in progress?  \nAnd why is it stuck?", t0)
	if c.Title != "What is in progress?" {
		t.Errorf("title = %q, want the first line, trimmed", c.Title)
	}
	if !strings.HasPrefix(c.ID, "c-20261212T230000Z-") {
		t.Errorf("id = %q, want c-<time>-<hex>", c.ID)
	}
	if !c.Created.Equal(t0) || !c.Updated.Equal(t0) {
		t.Errorf("created %v updated %v, want both %v", c.Created, c.Updated, t0)
	}
	if c.Session != "" || !c.ReadAt.IsZero() || c.Turn != nil {
		t.Errorf("new conversation has session %q, read %v, turn %v; want none", c.Session, c.ReadAt, c.Turn)
	}
	got, err := s.Get(c.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Messages) != 1 || got.Messages[0].Author != AuthorOperator || got.Messages[0].Text != "  What is in progress?  \nAnd why is it stuck?" || !got.Messages[0].At.Equal(t0) {
		t.Errorf("messages = %+v, want the operator's message word for word", got.Messages)
	}
}

func TestCreateCutsALongTitleWithAnEllipsis(t *testing.T) {
	s, _ := newStore(t)
	c := mustCreate(t, s, strings.Repeat("é", 200), t0)
	if n := utf8.RuneCountInString(c.Title); n != titleRunes {
		t.Errorf("title has %d runes, want %d", n, titleRunes)
	}
	if !strings.HasSuffix(c.Title, "…") {
		t.Errorf("title = %q, want it to end in an ellipsis", c.Title)
	}
}

func TestCreateRefusesAnEmptyMessage(t *testing.T) {
	s, _ := newStore(t)
	if _, err := s.Create(" \n ", t0); err == nil {
		t.Fatal("Create with an empty message succeeded, want a refusal")
	}
}

func TestAppendKeepsOrderAndMovesUpdated(t *testing.T) {
	s, _ := newStore(t)
	c := mustCreate(t, s, "first", t0)
	for i, m := range []Message{
		{Author: AuthorAssistant, Text: "second", At: t0.Add(time.Minute)},
		{Author: AuthorOperator, Text: "third", At: t0.Add(2 * time.Minute)},
		{Author: AuthorFlai, Text: "fourth", At: t0.Add(3 * time.Minute)},
	} {
		got, err := s.Append(c.ID, m)
		if err != nil {
			t.Fatal(err)
		}
		if len(got.Messages) != i+2 {
			t.Fatalf("after append %d: %d messages", i, len(got.Messages))
		}
	}
	got, err := s.Get(c.ID)
	if err != nil {
		t.Fatal(err)
	}
	var texts []string
	for _, m := range got.Messages {
		texts = append(texts, m.Text)
	}
	if strings.Join(texts, ",") != "first,second,third,fourth" {
		t.Errorf("messages = %v, want them in the order appended", texts)
	}
	if !got.Updated.Equal(t0.Add(3*time.Minute)) || !got.Created.Equal(t0) {
		t.Errorf("created %v updated %v, want created unchanged and updated the last message's time", got.Created, got.Updated)
	}
	if got.Title != "first" {
		t.Errorf("title = %q, want it kept from the first message", got.Title)
	}
}

func TestAppendRefusesAnUnknownAuthor(t *testing.T) {
	s, _ := newStore(t)
	c := mustCreate(t, s, "hi", t0)
	if _, err := s.Append(c.ID, Message{Author: "someone", Text: "x", At: t0}); err == nil {
		t.Fatal("Append by an unknown author succeeded, want a refusal")
	}
}

func TestListIsNewestActivityFirst(t *testing.T) {
	s, _ := newStore(t)
	if list, err := s.List(); err != nil || len(list) != 0 {
		t.Fatalf("List of an empty store = %v, %v; want none and no error", list, err)
	}
	a := mustCreate(t, s, "a", t0)
	b := mustCreate(t, s, "b", t0.Add(time.Hour))
	c := mustCreate(t, s, "c", t0.Add(2*time.Hour))
	if _, err := s.Append(a.ID, Message{Author: AuthorAssistant, Text: "late", At: t0.Add(3 * time.Hour)}); err != nil {
		t.Fatal(err)
	}
	list, err := s.List()
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, x := range list {
		ids = append(ids, x.ID)
	}
	want := []string{a.ID, c.ID, b.ID}
	if strings.Join(ids, ",") != strings.Join(want, ",") {
		t.Errorf("List = %v, want %v", ids, want)
	}
}

func TestMarkReadAndUnread(t *testing.T) {
	s, _ := newStore(t)
	c := mustCreate(t, s, "question", t0)
	if c.Unread() {
		t.Error("a conversation whose last message is the operator's is unread, want read")
	}
	c, err := s.Append(c.ID, Message{Author: AuthorAssistant, Text: "answer", At: t0.Add(time.Minute)})
	if err != nil {
		t.Fatal(err)
	}
	if !c.Unread() {
		t.Error("an answer never read is read, want unread")
	}
	c, err = s.MarkRead(c.ID, t0.Add(2*time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	if !c.ReadAt.Equal(t0.Add(2 * time.Minute)) {
		t.Errorf("read_at = %v, want %v", c.ReadAt, t0.Add(2*time.Minute))
	}
	got, err := s.Get(c.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Unread() || !got.ReadAt.Equal(c.ReadAt) {
		t.Errorf("after MarkRead: unread %v, read_at %v; want read at %v", got.Unread(), got.ReadAt, c.ReadAt)
	}
	got, err = s.Append(c.ID, Message{Author: AuthorFlai, Text: "the turn failed", At: t0.Add(3 * time.Minute)})
	if err != nil {
		t.Fatal(err)
	}
	if !got.Unread() {
		t.Error("a flai message after the read mark is read, want unread")
	}
}

func TestSetSession(t *testing.T) {
	s, _ := newStore(t)
	c := mustCreate(t, s, "hi", t0)
	if _, err := s.SetSession(c.ID, "0b7c5e3a-session"); err != nil {
		t.Fatal(err)
	}
	got, err := s.Get(c.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Session != "0b7c5e3a-session" {
		t.Errorf("session = %q, want the one set", got.Session)
	}
}

func TestSetTurnAndClearIt(t *testing.T) {
	s, _ := newStore(t)
	c := mustCreate(t, s, "hi", t0)
	if _, err := s.SetTurn(c.ID, &Turn{Started: t0.Add(time.Second), PID: 4242}); err != nil {
		t.Fatal(err)
	}
	got, err := s.Get(c.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Turn == nil || got.Turn.PID != 4242 || !got.Turn.Started.Equal(t0.Add(time.Second)) {
		t.Fatalf("turn = %+v, want pid 4242 started a second in", got.Turn)
	}
	if _, err := s.SetTurn(c.ID, nil); err != nil {
		t.Fatal(err)
	}
	got, err = s.Get(c.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Turn != nil {
		t.Errorf("turn = %+v after clearing, want none", got.Turn)
	}
}

func TestDeleteRemovesItFromTheHost(t *testing.T) {
	s, dir := newStore(t)
	c := mustCreate(t, s, "secret", t0)
	unlock, err := s.LockTurn(c.ID, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	unlock()
	if err := s.Delete(c.ID); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		t.Errorf("%s stays in the store's folder after Delete", e.Name())
	}
	if _, err := s.Get(c.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("Get after Delete: %v, want ErrNotFound", err)
	}
	if err := s.Delete(c.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("second Delete: %v, want ErrNotFound", err)
	}
}

func TestAMissingConversationIsNotFound(t *testing.T) {
	s, _ := newStore(t)
	const id = "c-20261212T230000Z-abcdef"
	for name, call := range map[string]func() error{
		"Get":        func() error { _, err := s.Get(id); return err },
		"Append":     func() error { _, err := s.Append(id, Message{Author: AuthorOperator, Text: "x", At: t0}); return err },
		"SetSession": func() error { _, err := s.SetSession(id, "s"); return err },
		"MarkRead":   func() error { _, err := s.MarkRead(id, t0); return err },
		"SetTurn":    func() error { _, err := s.SetTurn(id, nil); return err },
		"Delete":     func() error { return s.Delete(id) },
		"LockTurn":   func() error { _, err := s.LockTurn(id, time.Second); return err },
	} {
		err := call()
		if !errors.Is(err, ErrNotFound) {
			t.Errorf("%s: %v, want ErrNotFound", name, err)
			continue
		}
		if !strings.Contains(err.Error(), "flai assistant list") {
			t.Errorf("%s: %q does not say what to do", name, err)
		}
	}
}

func TestIDsAreValidated(t *testing.T) {
	s, _ := newStore(t)
	for _, id := range []string{"", "..", "../x", "a/b", `a\b`, "a.json", "c d"} {
		if err := ValidateID(id); err == nil {
			t.Errorf("ValidateID(%q) passed, want a refusal", id)
		}
		if _, err := s.Get(id); err == nil || errors.Is(err, ErrNotFound) {
			t.Errorf("Get(%q) = %v, want a refusal of the id", id, err)
		}
		if err := s.Delete(id); err == nil || errors.Is(err, ErrNotFound) {
			t.Errorf("Delete(%q) = %v, want a refusal of the id", id, err)
		}
	}
	c := mustCreate(t, s, "hi", t0)
	if err := ValidateID(c.ID); err != nil {
		t.Errorf("an id Create made fails validation: %v", err)
	}
}

func TestFilesAreTheOperatorsAlone(t *testing.T) {
	s, dir := newStore(t)
	c := mustCreate(t, s, "hi", t0)
	unlock, err := s.LockTurn(c.ID, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	unlock()
	for _, d := range []string{dir, filepath.Dir(dir)} {
		info, err := os.Stat(d)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm() != 0o700 {
			t.Errorf("%s has mode %v, want 0700", d, info.Mode().Perm())
		}
	}
	for _, name := range []string{c.ID + ".json", c.ID + ".lock", c.ID + ".turn.lock"} {
		info, err := os.Stat(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm() != 0o600 {
			t.Errorf("%s has mode %v, want 0600", name, info.Mode().Perm())
		}
	}
}

func TestTwoWritersAtOnceLoseNoMessage(t *testing.T) {
	s, _ := newStore(t)
	c := mustCreate(t, s, "start", t0)
	const writers, each = 4, 20
	var wg sync.WaitGroup
	errs := make(chan error, writers)
	for w := range writers {
		wg.Go(func() {
			for i := range each {
				m := Message{Author: AuthorOperator, Text: fmt.Sprintf("%d-%d", w, i), At: t0.Add(time.Second)}
				if _, err := s.Append(c.ID, m); err != nil {
					errs <- err
					return
				}
			}
		})
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatal(err)
	}
	got, err := s.Get(c.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Messages) != 1+writers*each {
		t.Fatalf("%d messages, want %d: writes were lost", len(got.Messages), 1+writers*each)
	}
	next := make([]int, writers)
	for _, m := range got.Messages[1:] {
		var w, i int
		if _, err := fmt.Sscanf(m.Text, "%d-%d", &w, &i); err != nil {
			t.Fatal(err)
		}
		if i != next[w] {
			t.Fatalf("writer %d's message %d came where %d was due", w, i, next[w])
		}
		next[w]++
	}
}

func TestTurnLockHoldsASecondTurnUntilReleased(t *testing.T) {
	s, _ := newStore(t)
	c := mustCreate(t, s, "hi", t0)
	unlock, err := s.LockTurn(c.ID, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.LockTurn(c.ID, 50*time.Millisecond); err == nil {
		t.Fatal("a second turn took the turn lock while the first held it")
	}
	if _, err := s.Append(c.ID, Message{Author: AuthorAssistant, Text: "written during the turn", At: t0.Add(time.Second)}); err != nil {
		t.Fatalf("Append while a turn holds the turn lock: %v", err)
	}
	got := make(chan error, 1)
	go func() {
		second, err := s.LockTurn(c.ID, 5*time.Second)
		if err == nil {
			second()
		}
		got <- err
	}()
	select {
	case err := <-got:
		t.Fatalf("the second turn returned (%v) before the first released the lock", err)
	case <-time.After(50 * time.Millisecond):
	}
	unlock()
	select {
	case err := <-got:
		if err != nil {
			t.Fatalf("the second turn after release: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the second turn still waits after the first released the lock")
	}
}

func TestListSkipsFilesThatAreNotConversations(t *testing.T) {
	s, dir := newStore(t)
	c := mustCreate(t, s, "hi", t0)
	unlock, err := s.LockTurn(c.ID, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	unlock()
	list, err := s.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].ID != c.ID {
		t.Errorf("List = %+v, want only %s, not its lock files in %s", list, c.ID, dir)
	}
}
