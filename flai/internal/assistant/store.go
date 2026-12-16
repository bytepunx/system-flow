// Package assistant keeps the operator's assistant's conversations for one
// project (ADR-0373 § 3): one JSON file per conversation in a folder the
// caller names, <flai serve's state folder>/assistant/<project key>, outside
// every repository and every container's mounts. The files are the
// operator's alone, mode 0600 in folders of mode 0700.
//
// Each write reads the conversation, changes it, and replaces its file in
// one step under the conversation's own lock, <id>.lock, so two writers at
// once never lose a message and a reader never sees half a file. A turn
// holds a second lock, <id>.turn.lock, for as long as it runs (ADR-0373
// § 4), so a message sent meanwhile waits for it while writes go on.
package assistant

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/bytepunx/system-flow/flai/internal/atomicfile"
	"github.com/bytepunx/system-flow/flai/internal/filelock"
)

// The authors of a message.
const (
	// AuthorOperator is the operator, who asks.
	AuthorOperator = "operator"
	// AuthorAssistant is the assistant, whose turn answered.
	AuthorAssistant = "assistant"
	// AuthorFlai is flai, which says that a turn failed.
	AuthorFlai = "flai"
)

// ErrNotFound is the error, under errors.Is, for a conversation that does
// not exist.
var ErrNotFound = errors.New("no such conversation")

// titleRunes is the most runes a title holds, its ellipsis included.
const titleRunes = 80

// writeWait is how long a write waits for another writer of the same
// conversation, whose hold lasts one read and one write.
const writeWait = 10 * time.Second

// Message is one message of a conversation.
type Message struct {
	Author string    `json:"author"`
	Text   string    `json:"text"`
	At     time.Time `json:"at"`
	// Allowed are the permissions the operator allowed the assistant for the
	// turn that answers the message, beyond those on in its settings; none on
	// a message by another author (S-0970).
	Allowed []string `json:"allowed,omitempty"`
}

// Turn is the turn that runs in a conversation.
type Turn struct {
	Started time.Time `json:"started"`
	PID     int       `json:"pid"`
}

// Conversation is one conversation with the assistant.
type Conversation struct {
	ID       string    `json:"id"`
	Title    string    `json:"title"`
	Created  time.Time `json:"created"`
	Updated  time.Time `json:"updated"`
	Messages []Message `json:"messages"`
	// Session is the harness session its turns resume, empty until the
	// first turn starts.
	Session string `json:"session,omitempty"`
	// ReadAt is when the operator last read it, zero when never.
	ReadAt time.Time `json:"read_at,omitzero"`
	// Turn is the turn that runs, nil when none does.
	Turn *Turn `json:"turn,omitempty"`
}

// Unread reports whether its newest message came from the assistant or flai
// after the operator last read it.
func (c Conversation) Unread() bool {
	if len(c.Messages) == 0 {
		return false
	}
	last := c.Messages[len(c.Messages)-1]
	return last.Author != AuthorOperator && last.At.After(c.ReadAt)
}

// Store is the conversations of one project, in one folder.
type Store struct {
	dir string
}

// Open returns the store whose conversations are in dir, which it creates
// on its first write.
func Open(dir string) Store {
	return Store{dir: dir}
}

// Create starts a conversation with the operator's first message, sent at
// now, from which it takes its title; allowed are the permissions they
// allowed for its turn.
func (s Store) Create(text string, now time.Time, allowed ...string) (Conversation, error) {
	if strings.TrimSpace(text) == "" {
		return Conversation{}, fmt.Errorf("start a conversation in %s: the first message is empty: write what to ask", s.dir)
	}
	if err := s.ensureDir(); err != nil {
		return Conversation{}, err
	}
	now = now.UTC()
	for range 5 {
		c := Conversation{
			ID:       newID(now),
			Title:    title(text),
			Created:  now,
			Updated:  now,
			Messages: []Message{{Author: AuthorOperator, Text: text, At: now, Allowed: allowed}},
		}
		created, err := s.createNew(c)
		if err != nil {
			return Conversation{}, err
		}
		if created {
			return c, nil
		}
	}
	return Conversation{}, fmt.Errorf("start a conversation in %s: every new id taken was in use: try again", s.dir)
}

// createNew writes c under its lock unless a conversation with its id
// exists, and reports whether it did.
func (s Store) createNew(c Conversation) (bool, error) {
	unlock, err := filelock.Lock(s.lockPath(c.ID), writeWait)
	if err != nil {
		return false, fmt.Errorf("start conversation %s: %w", c.ID, err)
	}
	defer unlock()
	if _, err := os.Stat(s.path(c.ID)); err == nil {
		return false, nil
	} else if !errors.Is(err, fs.ErrNotExist) {
		return false, fmt.Errorf("start conversation %s: look for %s: %w", c.ID, s.path(c.ID), err)
	}
	if err := s.write(c); err != nil {
		return false, fmt.Errorf("start conversation %s: %w", c.ID, err)
	}
	return true, nil
}

// Get returns the conversation id.
func (s Store) Get(id string) (Conversation, error) {
	if err := ValidateID(id); err != nil {
		return Conversation{}, err
	}
	return s.read(id)
}

// List returns every conversation, the newest activity first, and of two
// with the same, the later id first.
func (s Store) List() ([]Conversation, error) {
	entries, err := os.ReadDir(s.dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("list the conversations in %s: %w", s.dir, err)
	}
	var list []Conversation
	for _, e := range entries {
		id, ok := strings.CutSuffix(e.Name(), ".json")
		if !ok || e.IsDir() || ValidateID(id) != nil {
			continue
		}
		c, err := s.read(id)
		if errors.Is(err, ErrNotFound) {
			continue
		}
		if err != nil {
			return nil, err
		}
		list = append(list, c)
	}
	slices.SortFunc(list, func(a, b Conversation) int {
		if c := b.Updated.Compare(a.Updated); c != 0 {
			return c
		}
		return strings.Compare(b.ID, a.ID)
	})
	return list, nil
}

// Append adds m to the end of conversation id.
func (s Store) Append(id string, m Message) (Conversation, error) {
	switch m.Author {
	case AuthorOperator, AuthorAssistant, AuthorFlai:
	default:
		return Conversation{}, fmt.Errorf("add a message to conversation %s: author %q is none of %s, %s, or %s: name one of them", id, m.Author, AuthorOperator, AuthorAssistant, AuthorFlai)
	}
	m.At = m.At.UTC()
	return s.update(id, func(c *Conversation) {
		c.Messages = append(c.Messages, m)
		c.Updated = m.At
	})
}

// SetSession records the harness session that the turns of conversation id
// resume.
func (s Store) SetSession(id, session string) (Conversation, error) {
	return s.update(id, func(c *Conversation) { c.Session = session })
}

// MarkRead records that the operator read conversation id at now.
func (s Store) MarkRead(id string, now time.Time) (Conversation, error) {
	return s.update(id, func(c *Conversation) { c.ReadAt = now.UTC() })
}

// SetTurn records the turn that runs in conversation id, or with nil that
// none does.
func (s Store) SetTurn(id string, turn *Turn) (Conversation, error) {
	if turn != nil {
		t := Turn{Started: turn.Started.UTC(), PID: turn.PID}
		turn = &t
	}
	return s.update(id, func(c *Conversation) { c.Turn = turn })
}

// Delete removes conversation id, with its lock files, from the host.
func (s Store) Delete(id string) error {
	if err := ValidateID(id); err != nil {
		return err
	}
	unlock, err := filelock.Lock(s.lockPath(id), writeWait)
	if err != nil {
		return fmt.Errorf("delete conversation %s: %w", id, err)
	}
	err = os.Remove(s.path(id))
	unlock()
	if errors.Is(err, fs.ErrNotExist) {
		return s.notFound(id)
	}
	if err != nil {
		return fmt.Errorf("delete conversation %s: remove %s: %w", id, s.path(id), err)
	}
	for _, lock := range []string{s.lockPath(id), s.turnLockPath(id)} {
		if err := os.Remove(lock); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("delete conversation %s: its messages are gone, but removing its lock file %s failed: %w: remove it by hand", id, lock, err)
		}
	}
	return nil
}

// LockTurn holds the turn lock of conversation id until unlock is called,
// waiting up to wait while another turn holds it, or with wait <= 0 until
// it is free.
func (s Store) LockTurn(id string, wait time.Duration) (unlock func(), err error) {
	if _, err := s.Get(id); err != nil {
		return nil, err
	}
	unlock, err = filelock.Lock(s.turnLockPath(id), wait)
	if err != nil {
		return nil, fmt.Errorf("wait for the turn that runs in conversation %s: %w", id, err)
	}
	// The conversation may have been deleted while this waited.
	if _, err := s.read(id); err != nil {
		unlock()
		return nil, err
	}
	return unlock, nil
}

// ValidateID refuses an id that is not one Create makes the shape of: only
// letters, digits, - and _, so that it names a file in the store's folder.
func ValidateID(id string) error {
	if id == "" {
		return errors.New("conversation id is empty: give the id flai assistant list shows")
	}
	for _, r := range id {
		if (r < 'a' || r > 'z') && (r < 'A' || r > 'Z') && (r < '0' || r > '9') && r != '-' && r != '_' {
			return fmt.Errorf("conversation id %q holds %q: give the id flai assistant list shows, which has only letters, digits, - and _", id, r)
		}
	}
	return nil
}

// update changes conversation id with change and writes it, under its lock.
func (s Store) update(id string, change func(*Conversation)) (Conversation, error) {
	if err := ValidateID(id); err != nil {
		return Conversation{}, err
	}
	if err := s.ensureDir(); err != nil {
		return Conversation{}, err
	}
	unlock, err := filelock.Lock(s.lockPath(id), writeWait)
	if err != nil {
		return Conversation{}, fmt.Errorf("update conversation %s: %w", id, err)
	}
	defer unlock()
	c, err := s.read(id)
	if err != nil {
		return Conversation{}, err
	}
	change(&c)
	if err := s.write(c); err != nil {
		return Conversation{}, fmt.Errorf("update conversation %s: %w", id, err)
	}
	return c, nil
}

// read reads conversation id from its file.
func (s Store) read(id string) (Conversation, error) {
	b, err := os.ReadFile(s.path(id))
	if errors.Is(err, fs.ErrNotExist) {
		return Conversation{}, s.notFound(id)
	}
	if err != nil {
		return Conversation{}, fmt.Errorf("read conversation %s: %w", id, err)
	}
	var c Conversation
	if err := json.Unmarshal(b, &c); err != nil {
		return Conversation{}, fmt.Errorf("read conversation %s from %s: it is not a conversation (%w): delete it with flai assistant delete %s", id, s.path(id), err, id)
	}
	return c, nil
}

// write replaces the file of c in one step.
func (s Store) write(c Conversation) error {
	b, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return fmt.Errorf("encode it: %w", err)
	}
	if err := atomicfile.WriteFile(s.path(c.ID), append(b, '\n'), 0o600); err != nil {
		return fmt.Errorf("write %s: %w", s.path(c.ID), err)
	}
	return nil
}

// ensureDir creates the store's folder, mode 0700, before filelock would
// create it with a wider mode.
func (s Store) ensureDir() error {
	if err := os.MkdirAll(s.dir, 0o700); err != nil {
		return fmt.Errorf("create the conversations folder %s: %w", s.dir, err)
	}
	return nil
}

func (s Store) notFound(id string) error {
	return fmt.Errorf("conversation %s in %s: %w: see the project's conversations with flai assistant list", id, s.dir, ErrNotFound)
}

func (s Store) path(id string) string { return filepath.Join(s.dir, id+".json") }

func (s Store) lockPath(id string) string { return filepath.Join(s.dir, id+".lock") }

func (s Store) turnLockPath(id string) string { return filepath.Join(s.dir, id+".turn.lock") }

// newID makes an id from now, to the second, and six random hex digits:
// safe in a file name, sorted by when it was made.
func newID(now time.Time) string {
	var b [3]byte
	// rand.Read never returns an error: it ends the program instead.
	_, _ = rand.Read(b[:])
	return "c-" + now.UTC().Format("20060102T150405Z") + "-" + hex.EncodeToString(b[:])
}

// title is the first line of text, trimmed, cut to titleRunes runes with an
// ellipsis when longer.
func title(text string) string {
	line, _, _ := strings.Cut(strings.TrimSpace(text), "\n")
	line = strings.TrimSpace(line)
	if utf8.RuneCountInString(line) <= titleRunes {
		return line
	}
	r := []rune(line)
	return strings.TrimSpace(string(r[:titleRunes-1])) + "…"
}
