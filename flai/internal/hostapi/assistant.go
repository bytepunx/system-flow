package hostapi

// The operator's assistant's conversations (S-0954, ADR-0374): assistant.list
// and assistant.get, reads under no host action, answer from the project's
// store in flai serve's state folder, listing conversations only while the
// assistant may run; assistant.send, assistant.read, and assistant.delete
// are writes under the assistant host action. send and delete go through
// Host.Assistant, which flai serve implements over its turns; read marks the
// store itself. Neither read is on guard.HostAPIReads: no agent reads the
// operator's conversations through flai hostapi.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/assistant"
	"github.com/bytepunx/system-flow/flai/internal/channel"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/proc"
)

// AssistantHost is the operator's assistant as flai serve offers it to the
// assistant methods; key names the project at root in flai serve's state
// folder, as its store's folder does.
type AssistantHost interface {
	// Check is nil while the assistant may run for the project: the
	// assistant host action on for it and its manifest's assistant.agent not
	// enabled: false. Otherwise its error says which is off and how to turn
	// it on, as serve.CheckAssistant does. It starts nothing and reads no
	// conversation.
	Check(key, root string) error
	// Send sends the operator's text to the project's assistant in
	// conversation id, or with id empty in a new conversation, and answers
	// the conversation's id once the message is in it, before its turn ends:
	// the turn runs on in flai serve's process, under the project's own
	// context and not ctx, which is the request's, as serve.Assist runs it.
	// It is refused, with nothing written, as an *AssistantRefusal, as
	// Assist refuses a turn, and while a turn runs in the conversation or a
	// message sent to it holds its turn lock, saying to wait for its reply;
	// an id the store has no conversation for is an error wrapping
	// assistant.ErrNotFound.
	//
	// allow are the assistant's permissions the operator allows for that
	// turn alone, beyond those on in its settings (S-0970).
	Send(ctx context.Context, key, root, id, text string, allow []string) (string, error)
	// Delete deletes conversation id of the project from the host as
	// serve.DeleteConversation does: its file, its turns' cache folder,
	// logs, and record. It is refused, as an *AssistantRefusal, while Check
	// refuses and while a turn runs in the conversation or a message sent to
	// it holds its turn lock; an id the store has no conversation for is an
	// error wrapping assistant.ErrNotFound.
	Delete(key, root, id string) error
}

// AssistantRefusal is Host.Assistant's refusal of a send or a delete that
// the operator can settle, such as a turn that runs or the assistant turned
// off; Why says what and what to do.
type AssistantRefusal struct{ Why string }

// Error is the refusal's reason.
func (r *AssistantRefusal) Error() string { return r.Why }

// AssistantList is assistant.list's answer.
type AssistantList struct {
	// On is whether the assistant may run for the project.
	On bool `json:"on"`
	// Why says which of the host action and assistant.agent is off and how
	// to turn it on; "" while On.
	Why string `json:"why"`
	// Conversations are the project's conversations, the newest activity
	// first; empty while the assistant is off.
	Conversations []AssistantSummary `json:"conversations"`
	// Permissions are the assistant's permissions, in the order the settings
	// list them, so that the operator can allow one that is off for a
	// message; empty while the assistant is off (S-0970).
	Permissions []AssistantPermission `json:"permissions"`
}

// AssistantPermission is one of the assistant's permissions as
// assistant.list answers it.
type AssistantPermission struct {
	// Name is what assistant.send's allow names it by, and Key its setting in
	// the manifest.
	Name string `json:"name"`
	Key  string `json:"key"`
	// On is whether its setting is on, so that it needs no allowing.
	On bool `json:"on"`
	// Meaning is what it lets the assistant do, and Risk what can go wrong.
	Meaning string `json:"meaning"`
	Risk    string `json:"risk"`
}

// assistantPermissions are the assistant's permissions with m's settings.
func assistantPermissions(m manifest.Manifest) []AssistantPermission {
	on := m.Roles["assistant"].Permissions
	out := make([]AssistantPermission, 0, len(manifest.AssistantPermissions))
	for _, name := range manifest.AssistantPermissions {
		key := manifest.AssistantPermissionKey(name)
		s, _ := manifest.SettingFor(key)
		out = append(out, AssistantPermission{Name: name, Key: key, On: on.Allows(name), Meaning: s.Meaning, Risk: s.Risk})
	}
	return out
}

// AssistantSummary is one conversation as assistant.list answers it.
type AssistantSummary struct {
	ID      string    `json:"id"`
	Title   string    `json:"title"`
	Updated time.Time `json:"updated"`
	// LastAt and LastAuthor are its last message's time and author.
	LastAt     time.Time `json:"last_at"`
	LastAuthor string    `json:"last_author"`
	// Unread is whether its newest message is a reply the operator has not
	// read.
	Unread bool `json:"unread"`
	// Running is whether a turn runs in it: its turn set and its process
	// alive.
	Running bool `json:"running"`
}

// AssistantConversation is assistant.get's answer: a conversation's messages
// from Offset, newest last, of Total.
type AssistantConversation struct {
	ID       string              `json:"id"`
	Title    string              `json:"title"`
	Updated  time.Time           `json:"updated"`
	Unread   bool                `json:"unread"`
	Running  bool                `json:"running"`
	Offset   int                 `json:"offset"`
	Total    int                 `json:"total"`
	Messages []assistant.Message `json:"messages"`
}

// AssistantRead is assistant.read's answer: when the conversation now counts
// as read, and whether it still holds an unread reply.
type AssistantRead struct {
	ID     string    `json:"id"`
	ReadAt time.Time `json:"read_at"`
	Unread bool      `json:"unread"`
}

// noAssistant refuses an assistant method asked of a flai that offers no
// assistant.
func noAssistant() *channel.Error {
	return &channel.Error{Code: Rule, Message: "this flai does not offer the operator's assistant: " + notServe + " and offers it"}
}

// assistantOf is the host's assistant and the project's store, or the
// refusal of a flai that offers none.
func assistantOf(host Host, p channel.Project) (AssistantHost, assistant.Store, *channel.Error) {
	if host.Assistant == nil || host.ServeDir == "" {
		return nil, assistant.Store{}, noAssistant()
	}
	// serve.AssistantStore's folder: assistant/<project key> in flai serve's state folder
	return host.Assistant, assistant.Open(filepath.Join(host.ServeDir, "assistant", p.Key)), nil
}

// assistantOff is the refusal of an assistant method while Check says the
// assistant may not run for the project.
func assistantOff(p channel.Project, err error) *channel.Error {
	return &channel.Error{Code: Rule, Message: hostRelative(p.Root, err.Error())}
}

// assistantErr is a store's or Host.Assistant's error on conversation id as
// the dashboard is answered it: a refusal is a rule, an id with no
// conversation not found, and anything else failed.
func assistantErr(p channel.Project, id string, err error) *channel.Error {
	var refusal *AssistantRefusal
	switch {
	case errors.As(err, &refusal):
		return &channel.Error{Code: Rule, Message: hostRelative(p.Root, refusal.Why)}
	case errors.Is(err, assistant.ErrNotFound):
		return &channel.Error{Code: NotFound, Message: fmt.Sprintf("the project has no conversation %s with its assistant: give one assistant.list lists", id)}
	}
	return failed(errors.New(hostRelative(p.Root, err.Error())))
}

// turnRuns reports whether a turn runs in c: its turn set and its process
// alive.
func turnRuns(c assistant.Conversation) bool {
	return c.Turn != nil && proc.Alive(c.Turn.PID)
}

// assistantListDo answers assistant.list: whether the assistant may run, why
// not, and while it may, the project's conversations.
func assistantListDo(_ context.Context, host Host, p channel.Project, _ json.RawMessage) (any, *channel.Error) {
	a, s, e := assistantOf(host, p)
	if e != nil {
		return nil, e
	}
	out := AssistantList{On: true, Conversations: []AssistantSummary{}, Permissions: []AssistantPermission{}}
	if err := a.Check(p.Key, p.Root); err != nil {
		out.On, out.Why = false, hostRelative(p.Root, err.Error())
		return out, nil
	}
	list, err := s.List()
	if err != nil {
		return nil, failed(fmt.Errorf("list the project's conversations with its assistant: %w; check that flai serve's state folder can be read", err))
	}
	m, err := manifest.Load(filepath.Join(p.Root, manifest.File))
	if err != nil {
		return nil, failed(errors.New(hostRelative(p.Root, err.Error())))
	}
	out.Permissions = assistantPermissions(m)
	for _, c := range list {
		sum := AssistantSummary{ID: c.ID, Title: c.Title, Updated: c.Updated, Unread: c.Unread(), Running: turnRuns(c)}
		if n := len(c.Messages); n > 0 {
			sum.LastAt, sum.LastAuthor = c.Messages[n-1].At, c.Messages[n-1].Author
		}
		out.Conversations = append(out.Conversations, sum)
	}
	return out, nil
}

// assistantGetIn is what assistant.get asks for: a conversation and the
// first of its messages to answer.
type assistantGetIn struct {
	ID     string `json:"id"`
	Offset int    `json:"offset"`
}

// assistantGetParams checks assistant.get's params.
func assistantGetParams(raw json.RawMessage) (assistantGetIn, *channel.Error) {
	in, e := decode[assistantGetIn](raw)
	if e != nil {
		return in, e
	}
	if err := assistant.ValidateID(in.ID); err != nil {
		return in, bad("%v", err)
	}
	if in.Offset < 0 {
		return in, bad("%d is not an offset; give 0 to read from the first message, or the total of the last read", in.Offset)
	}
	return in, nil
}

// assistantGetDo answers assistant.get: a conversation's messages from an
// offset, refused while the assistant may not run.
func assistantGetDo(_ context.Context, host Host, p channel.Project, raw json.RawMessage) (any, *channel.Error) {
	in, e := assistantGetParams(raw)
	if e != nil {
		return nil, e
	}
	a, s, e := assistantOf(host, p)
	if e != nil {
		return nil, e
	}
	if err := a.Check(p.Key, p.Root); err != nil {
		return nil, assistantOff(p, err)
	}
	c, err := s.Get(in.ID)
	if err != nil {
		return nil, assistantErr(p, in.ID, err)
	}
	total := len(c.Messages)
	if in.Offset > total {
		return nil, bad("conversation %s holds %d messages, so %d is past its end: give an offset from 0 to %d", in.ID, total, in.Offset, total)
	}
	msgs := append([]assistant.Message{}, c.Messages[in.Offset:]...)
	return AssistantConversation{ID: c.ID, Title: c.Title, Updated: c.Updated, Unread: c.Unread(), Running: turnRuns(c),
		Offset: in.Offset, Total: total, Messages: msgs}, nil
}

// assistantSendIn is what assistant.send asks for: the conversation, or none
// for a new one, the operator's message, and what they allow for its turn.
type assistantSendIn struct {
	ID   string `json:"id"`
	Text string `json:"text"`
	// Allow are the assistant's permissions allowed for the turn that
	// answers the message, by name.
	Allow []string `json:"allow"`
}

// assistantSendParams checks assistant.send's params.
func assistantSendParams(raw json.RawMessage) (assistantSendIn, *channel.Error) {
	in, e := decode[assistantSendIn](raw)
	if e != nil {
		return in, e
	}
	if in.ID != "" {
		if err := assistant.ValidateID(in.ID); err != nil {
			return in, bad("%v", err)
		}
	}
	if strings.TrimSpace(in.Text) == "" {
		return in, bad("text is the message to send the assistant, and it is empty: write what to ask")
	}
	allowed, err := manifest.CheckAllowed(in.Allow)
	if err != nil {
		return in, bad("%v", err)
	}
	in.Allow = allowed
	return in, nil
}

// assistantSendDo answers assistant.send: the operator's message in a
// conversation, its turn started in flai serve, refused while a turn runs
// in the conversation.
func assistantSendDo(ctx context.Context, host Host, p channel.Project, raw json.RawMessage) (any, *channel.Error) {
	in, e := assistantSendParams(raw)
	if e != nil {
		return nil, e
	}
	a, s, e := assistantOf(host, p)
	if e != nil {
		return nil, e
	}
	if in.ID != "" {
		c, err := s.Get(in.ID)
		if err != nil {
			return nil, assistantErr(p, in.ID, err)
		}
		if turnRuns(c) {
			return nil, &channel.Error{Code: Rule, Message: fmt.Sprintf("a turn runs in conversation %s, since %s: wait for its reply, then send the message again", in.ID, c.Turn.Started.UTC().Format(time.RFC3339))}
		}
	}
	id, err := a.Send(ctx, p.Key, p.Root, in.ID, in.Text, in.Allow)
	if err != nil {
		return nil, assistantErr(p, in.ID, err)
	}
	return written(struct {
		ID string `json:"id"`
	}{id})
}

// assistantReadIn is what assistant.read asks for: the conversation and the
// time of the newest message the operator saw, now when empty.
type assistantReadIn struct {
	ID string `json:"id"`
	At string `json:"at"`
}

// assistantReadParams checks assistant.read's params and answers the time to
// mark it read at, zero for now.
func assistantReadParams(raw json.RawMessage) (string, time.Time, *channel.Error) {
	in, e := decode[assistantReadIn](raw)
	if e != nil {
		return "", time.Time{}, e
	}
	if err := assistant.ValidateID(in.ID); err != nil {
		return "", time.Time{}, bad("%v", err)
	}
	if in.At == "" {
		return in.ID, time.Time{}, nil
	}
	at, err := time.Parse(time.RFC3339, in.At)
	if err != nil {
		return "", time.Time{}, bad("at %q is not an RFC 3339 time: give the at of the newest message seen, such as 2026-12-13T09:30:00Z, or leave it out for now", in.At)
	}
	return in.ID, at, nil
}

// assistantReadDo answers assistant.read: the conversation marked read at
// the time given, or now, and never earlier than it was read before.
func assistantReadDo(now func() time.Time) func(context.Context, Host, channel.Project, json.RawMessage) (any, *channel.Error) {
	return func(_ context.Context, host Host, p channel.Project, raw json.RawMessage) (any, *channel.Error) {
		id, at, e := assistantReadParams(raw)
		if e != nil {
			return nil, e
		}
		a, s, e := assistantOf(host, p)
		if e != nil {
			return nil, e
		}
		if err := a.Check(p.Key, p.Root); err != nil {
			return nil, assistantOff(p, err)
		}
		if at.IsZero() {
			at = now()
		}
		c, err := s.Get(id)
		if err != nil {
			return nil, assistantErr(p, id, err)
		}
		// a tab that saw less than another does not mark the newer messages unread again
		if at.After(c.ReadAt) {
			if c, err = s.MarkRead(id, at); err != nil {
				return nil, assistantErr(p, id, err)
			}
		}
		return written(AssistantRead{ID: c.ID, ReadAt: c.ReadAt, Unread: c.Unread()})
	}
}

// assistantID is the conversation assistant.delete names.
func assistantID(raw json.RawMessage) (string, *channel.Error) {
	in, e := decode[struct {
		ID string `json:"id"`
	}](raw)
	if e != nil {
		return "", e
	}
	if err := assistant.ValidateID(in.ID); err != nil {
		return "", bad("%v", err)
	}
	return in.ID, nil
}

// assistantDeleteDo answers assistant.delete: the conversation deleted from
// the host through flai serve, refused while its turn runs.
func assistantDeleteDo(_ context.Context, host Host, p channel.Project, raw json.RawMessage) (any, *channel.Error) {
	id, e := assistantID(raw)
	if e != nil {
		return nil, e
	}
	a, _, e := assistantOf(host, p)
	if e != nil {
		return nil, e
	}
	if err := a.Delete(p.Key, p.Root, id); err != nil {
		return nil, assistantErr(p, id, err)
	}
	return written(struct {
		ID string `json:"id"`
	}{id})
}

// describeAssistant says for the journal what an assistant write did to
// which conversation, did with %s for its id, never what the operator wrote.
func describeAssistant(did string) func(res any, err *channel.Error) (outcome, detail string) {
	return func(res any, err *channel.Error) (string, string) {
		if err != nil {
			return "failed", err.Message
		}
		w, _ := res.(Written)
		var c struct {
			ID string `json:"id"`
		}
		_ = json.Unmarshal(w.Data, &c)
		return "done", fmt.Sprintf(did, c.ID)
	}
}

func init() {
	registerWrites(func(now func() time.Time, _ gitFor) map[string]spec { return assistantSpecs(now) })
}

// assistantSpecs are the assistant methods, each answered in flai serve's
// process with no flai command, its build checking the params: two reads
// answered whatever the host action says, and three writes refused while
// the assistant host action is off. assistant.read marks read at now when
// it is not told when.
func assistantSpecs(now func() time.Time) map[string]spec {
	none := func(channel.Project, json.RawMessage) ([]string, string, *channel.Error) { return nil, "", nil }
	return map[string]spec{
		// assistant.list: whether the assistant may run, why not, and while
		// it may, the conversations, newest activity first.
		"assistant.list": {reads: true, build: none, do: assistantListDo},
		// assistant.get: a conversation's messages from an offset.
		"assistant.get": {reads: true, build: func(_ channel.Project, raw json.RawMessage) ([]string, string, *channel.Error) {
			_, e := assistantGetParams(raw)
			return nil, "", e
		}, do: assistantGetDo},
		// assistant.send: the operator's message, in a new conversation or
		// one named, answered once it is in it.
		"assistant.send": {action: ActionAssistant, describe: describeAssistant("sent a message to the assistant in conversation %s"),
			build: func(_ channel.Project, raw json.RawMessage) ([]string, string, *channel.Error) {
				_, e := assistantSendParams(raw)
				return nil, "", e
			}, do: assistantSendDo},
		// assistant.read: a conversation marked read.
		"assistant.read": {action: ActionAssistant, describe: describeAssistant("marked conversation %s with the assistant read"),
			build: func(_ channel.Project, raw json.RawMessage) ([]string, string, *channel.Error) {
				_, _, e := assistantReadParams(raw)
				return nil, "", e
			}, do: assistantReadDo(now)},
		// assistant.delete: a conversation deleted from the host.
		"assistant.delete": {action: ActionAssistant, describe: describeAssistant("deleted conversation %s with the assistant"),
			build: func(_ channel.Project, raw json.RawMessage) ([]string, string, *channel.Error) {
				_, e := assistantID(raw)
				return nil, "", e
			}, do: assistantDeleteDo},
	}
}
