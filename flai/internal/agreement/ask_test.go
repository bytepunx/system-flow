package agreement

import (
	"errors"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/threads"
)

// AskOn gives what became of a request, nothing for a thread that makes none,
// and why it cannot be told, so that the thread can still be shown.
func TestAskOnNeverHidesTheThread(t *testing.T) {
	l := newLab(t)
	plain, err := threads.New(l.repo, threads.NewOptions{Title: "Which way", On: l.story, Author: "orchestrator", Text: "This one?", Now: l.next()})
	if err != nil {
		t.Fatal(err)
	}
	on := func() (bool, error) { return true, nil }
	if ask := AskOn(l.git, l.repo, plain, on); ask != nil {
		t.Errorf("a thread that makes no request: %+v", ask)
	}
	id := l.ask().ID
	l.agree(id)
	th, err := threads.Get(l.repo, id)
	if err != nil {
		t.Fatal(err)
	}
	for name, c := range map[string]struct {
		action func() (bool, error)
		state  State
		err    string
	}{
		"on":     {on, Stands, ""},
		"off":    {func() (bool, error) { return false, nil }, Off, ""},
		"unread": {func() (bool, error) { return false, errors.New("no configuration") }, Unknown, "no configuration"},
	} {
		ask := AskOn(l.git, l.repo, th, c.action)
		if ask == nil || ask.State != c.state || ask.Story != l.story || ask.Thread != id || (ask.Error != "") != (c.err != "") || !strings.Contains(ask.Error, c.err) || ask.Stands() != (c.state == Stands) {
			t.Errorf("with the host action %s: %+v, want %s", name, ask, c.state)
		}
	}
	run(t, l.repo.MainRoot, "worktree", "remove", "--force", l.wt)
	run(t, l.repo.MainRoot, "branch", "-q", "-D", "story/"+l.story)
	if ask := AskOn(l.git, l.repo, th, on); ask == nil || ask.State != Unknown || !strings.Contains(ask.Error, "has no branch") {
		t.Errorf("with the branch gone: %+v", ask)
	}
}
