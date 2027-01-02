package serve

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/assistant"
	"github.com/bytepunx/system-flow/flai/internal/hostapi"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
)

// The operator's assistant as flai serve offers it to the dashboard's host
// methods (ADR-0374 § 2): assistant.send answers once the operator's message
// is in its conversation, while the turn runs on in flai serve's process,
// under the context of the project it was sent to, which ends when flai
// serve stops serving the project, and not under the request's. A send is
// refused while a turn runs in the conversation or a message waits for one,
// rather than queued behind it, since the dashboard's request would hang on
// the wait. flai serve waits for every turn the host started before it
// stops, once each project's context has ended and so stopped its turn.
//
// An auto-upgrade waits for these turns, which the host counts in the drain,
// and a send is refused from the moment flai host is asked for the release
// until it refuses. A turn whose context ends says that flai serve cut it
// off, and why: the operator stops none of these (ADR-0441).

// sendWait is how long a send from the dashboard waits for a conversation's
// turn lock before it says that a message there waits for or runs its turn,
// as long as a delete waits.
const sendWait = deleteWait

// servedProject is how the assistant host finds a project flai serve serves
// by its key and root: the options it is served with, its entry, and its
// context, which ends when flai serve stops serving it; ok is false for a
// project it does not serve.
type servedProject func(key, root string) (o Options, e Entry, life context.Context, ok bool)

// assistantHost is hostapi.AssistantHost over the projects flai serve
// serves, keeping the turns it starts so that flai serve waits for them.
type assistantHost struct {
	served servedProject
	drain  *jobDrain       // counts the turns for the auto-upgrade
	stops  <-chan struct{} // closed once flai serve stops
	mu     sync.Mutex
	closed bool
	turns  sync.WaitGroup
}

// newAssistantHost is the assistant host over the projects served finds,
// which counts its turns in drain; stops is closed once flai serve stops.
func newAssistantHost(stops <-chan struct{}, drain *jobDrain, served servedProject) *assistantHost {
	return &assistantHost{served: served, drain: drain, stops: stops}
}

// cut is why a turn whose project's context ended was cut off at a time: flai
// serve stopped, for the release flai host was asked for when it was asked
// for one, or stopped serving the project.
func (h *assistantHost) cut(at string) string {
	select {
	case <-h.stops:
	default:
		return fmt.Sprintf("flai serve cut it off at %s, when it stopped serving this project: send the message again once it serves the project", at)
	}
	when := "when it stopped"
	if release := h.drain.askedFor(); release != "" {
		when += " to upgrade flai to " + strings.TrimPrefix(release, "v")
	}
	return fmt.Sprintf("flai serve cut it off at %s, %s: send the message again", at, when)
}

// project is the served project named key at root, or an error saying flai
// serve does not serve it.
func (h *assistantHost) project(key, root string) (Options, Entry, context.Context, error) {
	o, e, life, ok := h.served(key, root)
	if !ok {
		return Options{}, Entry{}, nil, fmt.Errorf("flai serve does not serve project %s at %s: register it with flai serve add, or reload the dashboard once flai serve serves it", key, root)
	}
	return o, e, life, nil
}

// Check is nil while the assistant may run for the project; otherwise it
// says which of the host action and assistant.agent is off, as
// CheckAssistant does.
func (h *assistantHost) Check(key, root string) error {
	o, e, _, err := h.project(key, root)
	if err != nil {
		return err
	}
	return CheckAssistant(o, e)
}

// Send sends the operator's text to the project's assistant in conversation
// id, or with id empty in a new conversation, and answers the conversation's
// id once the message is in it, while its turn runs on under the project's
// context, with the permissions allow names allowed for that turn (S-0970). It is refused, as an *hostapi.AssistantRefusal with nothing
// written, as Assist refuses a turn, while a turn runs in the conversation
// or a message sent to it holds its turn lock, and while flai host is asked
// for an upgrade (ADR-0441); an id the store has no conversation for is an
// error wrapping assistant.ErrNotFound. An error the turn ends with once the
// id is answered is logged.
func (h *assistantHost) Send(_ context.Context, key, root, id, text string, allow []string) (string, error) {
	allowed, err := manifest.CheckAllowed(allow)
	if err != nil {
		return "", &hostapi.AssistantRefusal{Why: err.Error()}
	}
	o, e, life, err := h.project(key, root)
	if err != nil {
		return "", err
	}
	s := AssistantStore(o, e)
	if id != "" {
		c, err := s.Get(id)
		if err != nil {
			return "", err
		}
		if c.Turn != nil && Alive(c.Turn.PID) {
			return "", &hostapi.AssistantRefusal{Why: fmt.Sprintf("a turn runs in conversation %s (pid %d, since %s): wait for its reply, then send the message again", id, c.Turn.PID, c.Turn.Started.UTC().Format(time.RFC3339))}
		}
	}
	if why := h.begin(); why != "" {
		return "", &hostapi.AssistantRefusal{Why: why}
	}
	sent, failed := make(chan string, 1), make(chan error, 1)
	go func() {
		defer h.end()
		in, conversation := false, id
		starter := &assistantStarter{l: newLauncher(o, e), o: o, e: e, cut: h.cut}
		_, err := assistant.SendWith(life, s, starter, id, text, assistant.SendOptions{Now: o.Now, TurnWait: sendWait, Allowed: allowed, Sent: func(c assistant.Conversation) {
			in, conversation = true, c.ID
			sent <- c.ID
		}})
		switch {
		case !in:
			failed <- err
		case err != nil:
			o.Logger.Warn("assistant turn ended on an error", "component", "serve", "root", e.Root, "key", e.Key, "conversation", conversation, "err", err.Error())
		}
	}()
	select {
	case got := <-sent:
		return got, nil
	case err := <-failed:
		return "", assistantRefusal(id, err)
	}
}

// Delete deletes conversation id of the project from the host as
// DeleteConversation does, its refusals as *hostapi.AssistantRefusal.
func (h *assistantHost) Delete(key, root, id string) error {
	o, e, _, err := h.project(key, root)
	if err != nil {
		return err
	}
	return assistantRefusal(id, DeleteConversation(o, e, id))
}

// begin counts a turn about to start and answers "", or counts none and
// answers why none starts: flai serve stops, or flai host is asked for an
// upgrade, which restarts it.
func (h *assistantHost) begin() (why string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		return "flai serve is stopping, so it starts no turn: send the message again once it serves the project"
	}
	if release, ok := h.drain.beginTurn(); !ok {
		return fmt.Sprintf("flai serve is upgrading flai to %s and is about to restart, so it starts no turn: send the message again once flai serve is back", strings.TrimPrefix(release, "v"))
	}
	h.turns.Add(1)
	return ""
}

// end counts a turn begin counted as ended.
func (h *assistantHost) end() {
	h.drain.endTurn()
	h.turns.Done()
}

// wait starts no turn after it is called, and waits for those that run.
func (h *assistantHost) wait() {
	h.mu.Lock()
	h.closed = true
	h.mu.Unlock()
	h.turns.Wait()
}

// assistantRefusal is err, from a send or a delete in conversation id, with
// a *Refused and a held turn lock as a *hostapi.AssistantRefusal; any other
// error, nil among them, as it is.
func assistantRefusal(id string, err error) error {
	var no *Refused
	switch {
	case errors.As(err, &no):
		return &hostapi.AssistantRefusal{Why: no.Why}
	case errors.Is(err, assistant.ErrTurnHeld):
		return &hostapi.AssistantRefusal{Why: fmt.Sprintf("a message sent to conversation %s waits for its turn or runs one (%v): wait for its reply, then send the message again", id, err)}
	}
	return err
}
