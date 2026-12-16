package hostapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/assistant"
	"github.com/bytepunx/system-flow/flai/internal/channel"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
)

// fakeAssistant is Host.Assistant over fixed answers: off is Check's, sendID
// and sendErr Send's, deleteErr Delete's, with each Send and Delete asked.
type fakeAssistant struct {
	off       error
	sendID    string
	sendErr   error
	deleteErr error
	sent      []string // each Send, as key, root, id, text, and what it allows
	deleted   []string // each Delete, as key, root, and id
}

func (f *fakeAssistant) Check(string, string) error { return f.off }

func (f *fakeAssistant) Send(_ context.Context, key, root, id, text string, allow []string) (string, error) {
	f.sent = append(f.sent, strings.Join(append([]string{key, root, id, text}, allow...), " "))
	return f.sendID, f.sendErr
}

func (f *fakeAssistant) Delete(key, root, id string) error {
	f.deleted = append(f.deleted, strings.Join([]string{key, root, id}, " "))
	return f.deleteErr
}

// assistantHost is a host whose assistant action is on when on says so,
// journalling into journal, with a as its assistant and serve as flai
// serve's state folder.
func assistantHost(on *bool, journal *[]Entry, a AssistantHost, serve string) Host {
	return Host{
		Enabled:   func(action, _ string) bool { return *on && action == ActionAssistant },
		Record:    func(e Entry) { *journal = append(*journal, e) },
		Assistant: a,
		ServeDir:  serve,
	}
}

// assistantStore is the store of p's conversations in flai serve's state
// folder serve, where serve.AssistantStore keeps them.
func assistantStore(serve string, p channel.Project) assistant.Store {
	return assistant.Open(filepath.Join(serve, "assistant", p.Key))
}

// newConversation starts a conversation in s with the operator's text at at,
// adds the assistant's reply a minute later when reply is not empty, and
// sets its turn when turn is not nil.
func newConversation(t *testing.T, s assistant.Store, text string, at time.Time, reply string, turn *assistant.Turn) assistant.Conversation {
	t.Helper()
	c, err := s.Create(text, at)
	if err != nil {
		t.Fatal(err)
	}
	if reply != "" {
		if c, err = s.Append(c.ID, assistant.Message{Author: assistant.AuthorAssistant, Text: reply, At: at.Add(time.Minute)}); err != nil {
			t.Fatal(err)
		}
	}
	if turn != nil {
		if c, err = s.SetTurn(c.ID, turn); err != nil {
			t.Fatal(err)
		}
	}
	return c
}

// assistantWrite is params of an assistant write with request ID n.
func assistantWrite(n int, fields string) string {
	if fields != "" {
		fields += ","
	}
	return fmt.Sprintf(`{%s"request_id":"req-%08d"}`, fields, n)
}

// liveTurn is a turn whose process runs: this test's.
func liveTurn() *assistant.Turn {
	return &assistant.Turn{Started: t0.Add(-time.Minute), PID: os.Getpid()}
}

func TestAssistantMethodsAreTwoReadsAndThreeWritesUnderTheAssistantAction(t *testing.T) {
	specs := assistantSpecs(time.Now)
	for _, name := range []string{"assistant.list", "assistant.get"} {
		if sp := specs[name]; sp.action != "" || !sp.reads || sp.do == nil {
			t.Errorf("%s is a read, answered in flai serve whatever the action says: %+v", name, sp)
		}
	}
	for _, name := range []string{"assistant.send", "assistant.read", "assistant.delete"} {
		if sp := specs[name]; sp.action != ActionAssistant || sp.reads || sp.do == nil || sp.describe == nil {
			t.Errorf("%s is a write under the assistant action, answered in flai serve: %+v", name, sp)
		}
	}
}

func TestAssistantMethodsRefuseWhereFlaiServeOffersNoAssistant(t *testing.T) {
	p := shipyard(t)
	on := true
	journal := []Entry{}
	for _, host := range []Host{assistantHost(&on, &journal, nil, t.TempDir()), assistantHost(&on, &journal, &fakeAssistant{}, "")} {
		for method, params := range map[string]string{"assistant.list": `{}`, "assistant.get": `{"id":"c-1"}`,
			"assistant.send": assistantWrite(1, `"text":"hi"`), "assistant.read": assistantWrite(2, `"id":"c-1"`), "assistant.delete": assistantWrite(3, `"id":"c-1"`)} {
			e := ask(t, host, p, method, params, nil)
			if e == nil || e.Code != Rule || !strings.Contains(e.Message, "does not offer the operator's assistant") {
				t.Errorf("%s with no assistant (dir %q): %v, want a refusal saying flai serve offers it", method, host.ServeDir, e)
			}
		}
	}
}

func TestAssistantListWhileOffSaysWhyAndListsNothing(t *testing.T) {
	p, serve := shipyard(t), t.TempDir()
	newConversation(t, assistantStore(serve, p), "What is next?", t0.Add(-time.Hour), "S-0002.", nil)
	on := true
	journal := []Entry{}
	why := "the assistant host action is off for this project: flai serve enable assistant"
	var raw json.RawMessage
	if e := ask(t, assistantHost(&on, &journal, &fakeAssistant{off: errors.New(why)}, serve), p, "assistant.list", `{}`, &raw); e != nil {
		t.Fatal(e)
	}
	var got map[string]json.RawMessage
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	if string(got["on"]) != "false" || string(got["why"]) != `"`+why+`"` || string(got["conversations"]) != "[]" {
		t.Errorf("off: %s, want on false, why, and no conversations", raw)
	}
	if len(journal) != 0 {
		t.Errorf("a read journals nothing: %+v", journal)
	}
}

func TestAssistantListWhileOnListsEachConversationNewestFirst(t *testing.T) {
	p, serve := shipyard(t), t.TempDir()
	s := assistantStore(serve, p)
	answered := newConversation(t, s, "What is next?", t0.Add(-2*time.Hour), "S-0002.", nil)
	running := newConversation(t, s, "Plan the epic", t0.Add(-time.Hour), "", liveTurn())
	on := false
	journal := []Entry{}
	var got AssistantList
	if e := ask(t, assistantHost(&on, &journal, &fakeAssistant{}, serve), p, "assistant.list", `{}`, &got); e != nil {
		t.Fatal(e)
	}
	if !got.On || got.Why != "" || len(got.Conversations) != 2 {
		t.Fatalf("on: %+v, want on, no why, and both conversations", got)
	}
	first, second := got.Conversations[0], got.Conversations[1]
	if first.ID != running.ID || first.Title != "Plan the epic" || !first.Running || first.Unread || first.LastAuthor != assistant.AuthorOperator || !first.LastAt.Equal(t0.Add(-time.Hour)) {
		t.Errorf("the newest, whose turn runs: %+v", first)
	}
	if second.ID != answered.ID || second.Running || !second.Unread || second.LastAuthor != assistant.AuthorAssistant || !second.LastAt.Equal(t0.Add(-2*time.Hour+time.Minute)) || !second.Updated.Equal(second.LastAt) {
		t.Errorf("the older, with an unread reply: %+v", second)
	}
}

func TestAssistantGetAnswersFromAnOffsetAndIsRefusedWhileOff(t *testing.T) {
	p, serve := shipyard(t), t.TempDir()
	c := newConversation(t, assistantStore(serve, p), "What is next?", t0.Add(-time.Hour), "S-0002.", nil)
	on := true
	journal := []Entry{}
	a := &fakeAssistant{}
	host := assistantHost(&on, &journal, a, serve)
	var got AssistantConversation
	if e := ask(t, host, p, "assistant.get", `{"id":"`+c.ID+`","offset":1}`, &got); e != nil {
		t.Fatal(e)
	}
	if got.ID != c.ID || got.Title != "What is next?" || got.Offset != 1 || got.Total != 2 || !got.Unread || got.Running ||
		len(got.Messages) != 1 || got.Messages[0].Author != assistant.AuthorAssistant || got.Messages[0].Text != "S-0002." {
		t.Errorf("from offset 1: %+v, want the reply alone of two messages", got)
	}
	if e := ask(t, host, p, "assistant.get", `{"id":"`+c.ID+`","offset":2}`, &got); e != nil || got.Total != 2 || len(got.Messages) != 0 {
		t.Errorf("from the end: %+v %v, want no messages of two", got, e)
	}
	if e := ask(t, host, p, "assistant.get", `{"id":"`+c.ID+`","offset":3}`, nil); e == nil || e.Code != channel.CodeInvalidParams {
		t.Errorf("past the end: %v, want invalid params", e)
	}
	if e := ask(t, host, p, "assistant.get", `{"id":"c-none"}`, nil); e == nil || e.Code != NotFound || !strings.Contains(e.Message, "assistant.list") || strings.Contains(e.Message, serve) {
		t.Errorf("an unknown id: %v, want not found, naming assistant.list and no folder of the host", e)
	}
	a.off = errors.New("the assistant is turned off in system-flow.yaml (assistant.agent enabled: false)")
	if e := ask(t, host, p, "assistant.get", `{"id":"`+c.ID+`"}`, nil); e == nil || e.Code != Rule || e.Message != a.off.Error() {
		t.Errorf("off: %v, want the refusal saying why", e)
	}
}

func TestAssistantSendIsRefusedWhileATurnRunsAndAnswersTheID(t *testing.T) {
	p, serve := shipyard(t), t.TempDir()
	s := assistantStore(serve, p)
	busy := newConversation(t, s, "Plan the epic", t0.Add(-time.Hour), "", liveTurn())
	idle := newConversation(t, s, "What is next?", t0.Add(-2*time.Hour), "S-0002.", nil)
	on := true
	journal := []Entry{}
	a := &fakeAssistant{sendID: idle.ID}
	host := assistantHost(&on, &journal, a, serve)
	if e := ask(t, host, p, "assistant.send", assistantWrite(1, `"id":"`+busy.ID+`","text":"and then?"`), nil); e == nil || e.Code != Rule || !strings.Contains(e.Message, "wait for its reply") || len(a.sent) != 0 {
		t.Errorf("while a turn runs: %v, sent %v, want a refusal saying to wait for its reply and nothing sent", e, a.sent)
	}
	var got struct{ Data struct{ ID string } }
	if e := ask(t, host, p, "assistant.send", assistantWrite(2, `"id":"`+idle.ID+`","text":"and then?"`), &got); e != nil || got.Data.ID != idle.ID {
		t.Fatalf("in an idle conversation: %+v %v", got, e)
	}
	a.sendID = "c-new"
	if e := ask(t, host, p, "assistant.send", assistantWrite(3, `"text":"a new question"`), &got); e != nil || got.Data.ID != "c-new" {
		t.Fatalf("a new conversation: %+v %v", got, e)
	}
	want := []string{"shipyard " + p.Root + " " + idle.ID + " and then?", "shipyard " + p.Root + "  a new question"}
	if strings.Join(a.sent, "\n") != strings.Join(want, "\n") {
		t.Errorf("sent:\n%s\nwant\n%s", strings.Join(a.sent, "\n"), strings.Join(want, "\n"))
	}
	a.sendErr = &AssistantRefusal{Why: "the project's HTTP MCP server is not running: run flai mcp start"}
	if e := ask(t, host, p, "assistant.send", assistantWrite(4, `"text":"again"`), nil); e == nil || e.Code != Rule || e.Message != a.sendErr.Error() {
		t.Errorf("refused by flai serve: %v, want its refusal as a rule", e)
	}
	if e := ask(t, host, p, "assistant.send", assistantWrite(5, `"id":"c-none","text":"hi"`), nil); e == nil || e.Code != NotFound {
		t.Errorf("an unknown conversation: %v, want not found", e)
	}
	for _, entry := range journal {
		if entry.Action != ActionAssistant || entry.Method != "assistant.send" || strings.Contains(entry.Detail, "and then?") || strings.Contains(entry.Detail, "a new question") {
			t.Errorf("a send is journalled under the assistant action, never with what was written: %+v", entry)
		}
	}
	if len(journal) != 5 || journal[1].Outcome != "done" || journal[1].Detail != "sent a message to the assistant in conversation "+idle.ID {
		t.Errorf("journal: %+v", journal)
	}
}

func TestAssistantDeletePassesToFlaiServe(t *testing.T) {
	p, serve := shipyard(t), t.TempDir()
	on := true
	journal := []Entry{}
	a := &fakeAssistant{}
	host := assistantHost(&on, &journal, a, serve)
	var got struct{ Data struct{ ID string } }
	if e := ask(t, host, p, "assistant.delete", assistantWrite(1, `"id":"c-1"`), &got); e != nil || got.Data.ID != "c-1" {
		t.Fatalf("delete: %+v %v", got, e)
	}
	if len(a.deleted) != 1 || a.deleted[0] != "shipyard "+p.Root+" c-1" {
		t.Errorf("deleted %v, want c-1 of shipyard", a.deleted)
	}
	a.deleteErr = &AssistantRefusal{Why: "a turn runs in conversation c-1 (pid 7, since 2026-09-20T07:59:00Z): wait for it to end"}
	if e := ask(t, host, p, "assistant.delete", assistantWrite(2, `"id":"c-1"`), nil); e == nil || e.Code != Rule || e.Message != a.deleteErr.Error() {
		t.Errorf("while its turn runs: %v, want flai serve's refusal as a rule", e)
	}
	a.deleteErr = fmt.Errorf("conversation c-2 in %s: %w", serve, assistant.ErrNotFound)
	if e := ask(t, host, p, "assistant.delete", assistantWrite(3, `"id":"c-2"`), nil); e == nil || e.Code != NotFound || strings.Contains(e.Message, serve) {
		t.Errorf("an unknown id: %v, want not found naming no folder of the host", e)
	}
	if len(journal) != 3 || journal[0].Outcome != "done" || journal[0].Detail != "deleted conversation c-1 with the assistant" || journal[1].Outcome != "failed" {
		t.Errorf("journal: %+v", journal)
	}
}

func TestAssistantWritesAreRefusedWhileTheActionIsOff(t *testing.T) {
	p, serve := shipyard(t), t.TempDir()
	c := newConversation(t, assistantStore(serve, p), "What is next?", t0.Add(-time.Hour), "S-0002.", nil)
	on := false
	journal := []Entry{}
	a := &fakeAssistant{sendID: c.ID}
	host := assistantHost(&on, &journal, a, serve)
	for method, params := range map[string]string{"assistant.send": assistantWrite(1, `"text":"hi"`), "assistant.read": assistantWrite(2, `"id":"`+c.ID+`"`), "assistant.delete": assistantWrite(3, `"id":"`+c.ID+`"`)} {
		if e := ask(t, host, p, method, params, nil); e == nil || e.Code != Disabled || !strings.Contains(e.Message, EnableCommand(ActionAssistant)) {
			t.Errorf("%s with the action off: %v, want disabled, naming %s", method, e, EnableCommand(ActionAssistant))
		}
	}
	if len(a.sent) != 0 || len(a.deleted) != 0 {
		t.Errorf("nothing reaches flai serve: sent %v, deleted %v", a.sent, a.deleted)
	}
	if got, err := assistantStore(serve, p).Get(c.ID); err != nil || !got.ReadAt.IsZero() {
		t.Errorf("nothing is marked read: %+v %v", got, err)
	}
	if len(journal) != 3 {
		t.Errorf("each refusal is journalled: %+v", journal)
	}
	for _, entry := range journal {
		if entry.Outcome != "disabled" || entry.Action != ActionAssistant {
			t.Errorf("a refusal is journalled as disabled under the assistant action: %+v", entry)
		}
	}
}

func TestAssistantReadMarksReadAtTheTimeGivenOrNow(t *testing.T) {
	p, serve := shipyard(t), t.TempDir()
	s := assistantStore(serve, p)
	c := newConversation(t, s, "What is next?", t0.Add(-time.Hour), "S-0002.", nil)
	on := true
	journal := []Entry{}
	a := &fakeAssistant{}
	host := assistantHost(&on, &journal, a, serve)
	seen := t0.Add(-59 * time.Minute) // the reply's at
	var got struct{ Data AssistantRead }
	if e := ask(t, host, p, "assistant.read", assistantWrite(1, `"id":"`+c.ID+`","at":"`+seen.Format(time.RFC3339)+`"`), &got); e != nil {
		t.Fatal(e)
	}
	if got.Data.ID != c.ID || !got.Data.ReadAt.Equal(seen) || got.Data.Unread {
		t.Errorf("read at the reply: %+v, want read at %s and nothing unread", got.Data, seen)
	}
	if stored, err := s.Get(c.ID); err != nil || !stored.ReadAt.Equal(seen) || stored.Unread() {
		t.Errorf("the store: %+v %v", stored, err)
	}
	earlier := t0.Add(-2 * time.Hour)
	if e := ask(t, host, p, "assistant.read", assistantWrite(2, `"id":"`+c.ID+`","at":"`+earlier.Format(time.RFC3339)+`"`), &got); e != nil || !got.Data.ReadAt.Equal(seen) {
		t.Errorf("an earlier at: %+v %v, want it still read at %s", got.Data, e, seen)
	}
	if e := ask(t, host, p, "assistant.read", assistantWrite(3, `"id":"`+c.ID+`"`), &got); e != nil || !got.Data.ReadAt.Equal(t0) {
		t.Errorf("no at: %+v %v, want read now, %s", got.Data, e, t0)
	}
	if e := ask(t, host, p, "assistant.read", assistantWrite(4, `"id":"c-none"`), nil); e == nil || e.Code != NotFound {
		t.Errorf("an unknown id: %v, want not found", e)
	}
	a.off = errors.New("the assistant host action is off for this project: flai serve enable assistant")
	if e := ask(t, host, p, "assistant.read", assistantWrite(5, `"id":"`+c.ID+`"`), nil); e == nil || e.Code != Rule {
		t.Errorf("with assistant.agent off: %v, want the refusal", e)
	}
	if len(journal) != 5 || journal[0].Outcome != "done" || journal[0].Detail != "marked conversation "+c.ID+" with the assistant read" {
		t.Errorf("journal: %+v", journal)
	}
}

// S-0970: assistant.list answers the assistant's permissions with what each
// means and whether the manifest has it on, none while it is off, so that the
// operator can allow one that is off; assistant.send passes on what a message
// allows, and refuses a name that is none of them as invalid.
func TestAssistantPermissionsAreListedAndAllowedForAMessage(t *testing.T) {
	p, serve := shipyard(t), t.TempDir()
	path := filepath.Join(p.Root, manifest.File)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, append(data, "roles:\n  assistant:\n    permissions:\n      use_kluster: true\n"...), 0o644); err != nil {
		t.Fatal(err)
	}
	on := true
	journal := []Entry{}
	a := &fakeAssistant{sendID: "c-1"}
	host := assistantHost(&on, &journal, a, serve)
	var got AssistantList
	if e := ask(t, host, p, "assistant.list", `{}`, &got); e != nil {
		t.Fatal(e)
	}
	var names []string
	for _, perm := range got.Permissions {
		names = append(names, perm.Name)
		if perm.On != (perm.Name == "use_kluster") || perm.Key != "roles.assistant.permissions."+perm.Name || perm.Meaning == "" || perm.Risk == "" {
			t.Errorf("permission %+v, want its key, its meaning, its risk, and on only for use_kluster", perm)
		}
	}
	if strings.Join(names, " ") != strings.Join(manifest.AssistantPermissions, " ") {
		t.Errorf("permissions %q, want %q", names, manifest.AssistantPermissions)
	}

	if e := ask(t, host, p, "assistant.send", assistantWrite(1, `"text":"Deploy","allow":["manage_deployments"]`), nil); e != nil {
		t.Fatal(e)
	}
	if want := "shipyard " + p.Root + "  Deploy manage_deployments"; len(a.sent) != 1 || a.sent[0] != want {
		t.Errorf("sent %q, want %q", a.sent, want)
	}
	if e := ask(t, host, p, "assistant.send", assistantWrite(2, `"text":"Accept","allow":["accept_reviews"]`), nil); e == nil || e.Code != channel.CodeInvalidParams || !strings.Contains(e.Message, "accept_reviews") {
		t.Errorf("a name that is not the assistant's: %v, want invalid params naming it", e)
	}
	if len(a.sent) != 1 {
		t.Errorf("the refused message was sent: %q", a.sent)
	}

	a.off = errors.New("off")
	var off map[string]json.RawMessage
	if e := ask(t, host, p, "assistant.list", `{}`, &off); e != nil || string(off["permissions"]) != "[]" {
		t.Errorf("off: %s %v, want no permissions", off["permissions"], e)
	}
}
