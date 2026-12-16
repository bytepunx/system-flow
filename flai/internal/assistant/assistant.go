package assistant

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
)

// A turn of the assistant (ADR-0373 § 4): each message the operator sends
// runs one, which answers it. Send keeps the conversation in the order it
// was said, holding its turn lock from before the message is appended until
// the reply is, and leaves the process to a Starter, so that this package
// does no process I/O of its own.

// TurnRequest is one turn to run: the conversation it answers in, the
// operator's message, its prompt word for word, and the harness session it
// resumes, with Resume, or empty on the conversation's first turn, when the
// starter names the session it starts.
type TurnRequest struct {
	Conversation string
	Message      string
	Session      string
	Resume       bool
	// Allowed are the permissions the operator allowed for this turn alone.
	Allowed []string
}

// TurnResult is how a turn ended: its final text, the assistant's reply,
// when it answered; why it failed, when it did; the harness session it ran
// in, empty when that is not known; and its log, empty when it never
// started.
type TurnResult struct {
	Reply   string
	Failed  string
	Session string
	Log     string
}

// Starter runs the assistant's turns.
type Starter interface {
	// Check refuses a turn before anything of it is written, saying why and
	// what would allow it: while the assistant is off, say, or cannot be
	// started. A message it refuses is not appended.
	Check() error
	// Run runs the turn req and waits for it to end, or ctx to, calling
	// started with the turn's process once it runs. Every way the turn can
	// go wrong once Check has passed, a start that fails among them, is in
	// the result's Failed, never an error, so that the conversation says it.
	Run(ctx context.Context, req TurnRequest, started func(pid int)) TurnResult
}

// Send sends the operator's message text to conversation id, or with no id
// starts a conversation with it, and runs one turn of the assistant on
// starter to answer it, waiting, while another turn runs in the
// conversation, for that turn to end before the message is appended. It
// appends the turn's reply as the assistant's message, or, when the turn
// failed or gave no final text, a message by flai that says so and names
// its log, and records the session the turn ran in, which the
// conversation's later turns resume. now is the time each write is made at,
// time.Now when nil. It returns the conversation as the reply left it. A
// turn starter's Check refuses, before the message is sent and again once
// the wait for a running turn is over, writes nothing, and its error is
// returned as it is.
func Send(ctx context.Context, s Store, starter Starter, id, text string, now func() time.Time) (Conversation, error) {
	return SendWith(ctx, s, starter, id, text, SendOptions{Now: now})
}

// ErrTurnHeld is the error, under errors.Is, of a send that waited
// SendOptions.TurnWait for the conversation's turn lock, held by a turn
// that runs there or a message that waits for one, and wrote nothing.
var ErrTurnHeld = errors.New("the conversation's turn lock is held")

// SendOptions are how SendWith sends a message.
type SendOptions struct {
	// Now is the time each write is made at, time.Now when nil.
	Now func() time.Time
	// Allowed are the assistant's permissions the operator allows for the
	// turn that answers the message, and no later one (S-0970). The caller
	// has checked them (manifest.CheckAllowed).
	Allowed []string
	// TurnWait is how long a message to a conversation waits for its turn
	// lock before it is refused with ErrTurnHeld; with 0 it waits until the
	// lock is free.
	TurnWait time.Duration
	// Sent, when set, is called once with the conversation as soon as the
	// operator's message is in it and its turn lock held, before its turn
	// runs; never when the send is refused or fails before.
	Sent func(Conversation)
}

// SendWith is Send with its options: how long a message waits for the turn
// lock, and what is told once the message is in the conversation.
func SendWith(ctx context.Context, s Store, starter Starter, id, text string, opt SendOptions) (Conversation, error) {
	now := opt.Now
	if now == nil {
		now = time.Now
	}
	if strings.TrimSpace(text) == "" {
		return Conversation{}, fmt.Errorf("send a message to the assistant in %s: the message is empty: write what to ask", s.dir)
	}
	if err := starter.Check(); err != nil {
		return Conversation{}, err
	}
	c, unlock, err := sendMessage(s, starter, id, text, opt.Allowed, now, opt.TurnWait)
	if err != nil {
		return Conversation{}, err
	}
	defer unlock()
	if opt.Sent != nil {
		opt.Sent(c)
	}
	req := TurnRequest{Conversation: c.ID, Message: text, Session: c.Session, Resume: c.Session != "", Allowed: opt.Allowed}
	var marked error
	res := starter.Run(ctx, req, func(pid int) {
		_, marked = s.SetTurn(c.ID, &Turn{Started: now(), PID: pid})
	})
	if res.Session != "" && res.Session != c.Session {
		if _, err := s.SetSession(c.ID, res.Session); err != nil {
			return Conversation{}, err
		}
	}
	if _, err := s.SetTurn(c.ID, nil); err != nil {
		return Conversation{}, err
	}
	c, err = s.Append(c.ID, reply(res, now()))
	if err != nil {
		return Conversation{}, err
	}
	if marked != nil {
		return c, fmt.Errorf("the turn answered, but marking it as running in conversation %s failed: %w", c.ID, marked)
	}
	return c, nil
}

// sendMessage appends text, the operator's message, with what they allowed
// for its turn, to conversation id
// under its turn lock, waiting up to wait, or with 0 until it is free, for a
// turn that runs there, and asks starter to Check again once it has waited;
// or with no id starts a conversation with it and takes its turn lock. It
// returns the conversation with the message, and how to release the lock.
func sendMessage(s Store, starter Starter, id, text string, allowed []string, now func() time.Time, wait time.Duration) (Conversation, func(), error) {
	if id == "" {
		c, err := s.Create(text, now(), allowed...)
		if err != nil {
			return Conversation{}, nil, err
		}
		unlock, err := s.LockTurn(c.ID, 0)
		if err != nil {
			return Conversation{}, nil, err
		}
		return c, unlock, nil
	}
	unlock, err := s.LockTurn(id, wait)
	if err != nil && wait > 0 && !errors.Is(err, ErrNotFound) {
		return Conversation{}, nil, fmt.Errorf("%w: %w", ErrTurnHeld, err)
	}
	if err != nil {
		return Conversation{}, nil, err
	}
	// The assistant may have been turned off while the turn before ran.
	if err := starter.Check(); err != nil {
		unlock()
		return Conversation{}, nil, err
	}
	c, err := s.Append(id, Message{Author: AuthorOperator, Text: text, At: now(), Allowed: allowed})
	if err != nil {
		unlock()
		return Conversation{}, nil, err
	}
	return c, unlock, nil
}

// reply is the message that ends a turn that ended as res, at: the
// assistant's final text, or flai's word that the turn failed, why, and its
// log.
func reply(res TurnResult, at time.Time) Message {
	if res.Failed == "" && strings.TrimSpace(res.Reply) != "" {
		return Message{Author: AuthorAssistant, Text: res.Reply, At: at}
	}
	why := res.Failed
	if why == "" {
		why = "it gave no final text"
	}
	text := "The turn failed: " + strings.TrimRight(why, ". ") + "."
	if res.Log != "" {
		text += " Its log is " + res.Log + "."
	}
	return Message{Author: AuthorFlai, Text: text, At: at}
}
