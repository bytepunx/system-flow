package messages

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/mdlint"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workflow"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

var t0 = time.Date(2026, 10, 7, 9, 0, 0, 0, time.UTC)

// lintConfig is the repository's markdown lint configuration, so that a
// write the lint refuses fails the test.
const lintConfig = "default: true\nMD013: false\nMD022:\n  lines_below: 0\nMD024:\n  siblings_only: true\nMD025:\n  front_matter_title: \"\"\nMD032: false\nMD033: false\nMD041: false\nMD060: false\n"

// project builds a repository with the lint configuration, a file to talk
// about, and one story in each state: S-0001 and S-0002 in progress, S-0003
// in review, S-0004 in the backlog, S-0005 ready, S-0006 done, S-0007
// cancelled, and S-0008 done and archived.
func project(t *testing.T) *workitem.Repo {
	t.Helper()
	root := t.TempDir()
	write(t, filepath.Join(root, "system-flow.yaml"), "version: 1\nname: t\nkey: t\nlayout:\n  design: design\n  docs: docs\n  wip: wip\n")
	for _, d := range []string{"design/system", "wip/kanban/epics", "wip/kanban/stories", "wip/kanban/tasks", "wip/agents", "wip/archive"} {
		if err := os.MkdirAll(filepath.Join(root, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	write(t, filepath.Join(root, ".markdownlint.yaml"), lintConfig)
	write(t, filepath.Join(root, "design/system/plan.md"), "# Plan\n")
	r, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, state := range []string{workitem.InProgress, workitem.InProgress, workitem.Review, workitem.Backlog, workitem.Ready, workitem.Done, workitem.Cancelled, workitem.Done} {
		it, err := r.Create(workitem.NewOptions{Type: workitem.Story, Title: "Story " + state, Owner: "a", Now: t0})
		if err != nil {
			t.Fatal(err)
		}
		setStatus(t, r, it.ID, state)
	}
	archive(t, r, "S-0008")
	return r
}

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// setStatus writes a story's status as a move leaves it, without the rules a
// move applies, which these tests do not exercise.
func setStatus(t *testing.T, r *workitem.Repo, id, state string) {
	t.Helper()
	it, err := r.Get(id)
	if err != nil {
		t.Fatal(err)
	}
	it.Status = state
	if err := r.Save(it); err != nil {
		t.Fatal(err)
	}
}

// archive moves a story's file into wip/archive, as flai archive does.
func archive(t *testing.T, r *workitem.Repo, id string) {
	t.Helper()
	it, err := r.Get(id)
	if err != nil {
		t.Fatal(err)
	}
	dest := filepath.Join(r.ItemDir(workitem.Story, true), filepath.Base(it.Path))
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(it.Path, dest); err != nil {
		t.Fatal(err)
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// lintClean fails the test when the conversation's file has a lint finding.
func lintClean(t *testing.T, r *workitem.Repo, c *Conversation) {
	t.Helper()
	cfg, err := mdlint.Load(r.Root)
	if err != nil {
		t.Fatal(err)
	}
	if f := cfg.Lint(readFile(t, c.Path)); len(f) > 0 {
		t.Fatalf("lint findings %+v in:\n%s", f, readFile(t, c.Path))
	}
}

func ids(list []*Conversation) string {
	var out []string
	for _, c := range list {
		out = append(out, c.ID)
	}
	return strings.Join(out, " ")
}

func send(t *testing.T, r *workitem.Repo, from, to, text string, at time.Time) *Conversation {
	t.Helper()
	c, err := Send(r, SendOptions{From: from, To: to, Author: "agent-" + from, Text: text, Now: at})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// ADR-0120: a message between two stories in progress or in review starts a
// conversation in its own file, numbered one more than the highest.
func TestSendWritesTheConversation(t *testing.T) {
	r := project(t)
	c, err := Send(r, SendOptions{From: "s-1", To: "S-003", Author: "agent-S-0001", Text: "I am changing the board's columns. Will you leave flai/internal/workitem/board.go to me until Friday, please?\n\nIt is a small change.", About: []string{"./design/system/plan.md", "design/system/", "design/system/plan.md"}, Now: t0})
	if err != nil {
		t.Fatal(err)
	}
	want := "---\nid: MS-0001\ntitle: I am changing the board's columns. Will you leave\nfrom: S-0001\nto: S-0003\nabout: [design/system/plan.md, design/system]\nstatus: open\nparticipants: [agent-S-0001]\ncreated: 2026-10-07T09:00:00Z\nupdated: 2026-10-07T09:00:00Z\n---\n\n# MS-0001 I am changing the board's columns. Will you leave\n\nBetween S-0001 and S-0003, about `design/system/plan.md`, `design/system`.\n\n## Entries\n\n### 2026-10-07T09:00:00Z agent-S-0001 S-0001\nI am changing the board's columns. Will you leave flai/internal/workitem/board.go to me until Friday, please?\n\nIt is a small change.\n"
	if got := readFile(t, c.Path); got != want {
		t.Fatalf("file:\n%s\nwant:\n%s", got, want)
	}
	if filepath.Base(c.Path) != "MS-0001-i-am-changing-the-board-s-columns-will-you-leave.md" || filepath.Dir(c.Path) != Dir(r) {
		t.Errorf("path %s", c.Path)
	}
	lintClean(t, r, c)
	if err := c.Validate(); err != nil {
		t.Error(err)
	}
	if c.Awaiting() != "S-0003" {
		t.Errorf("a new conversation awaits the addressee: %s", c.Awaiting())
	}
	if closed, why := c.Closed(r); closed {
		t.Errorf("open conversation reads as closed: %s", why)
	}
	second := send(t, r, "S-0003", "S-0002", "Who owns the cache?", t0)
	if second.ID != "MS-0002" || second.Title != "Who owns the cache?" || second.About != nil || strings.Contains(readFile(t, second.Path), "about:") {
		t.Errorf("second: %+v", second)
	}
	lintClean(t, r, second)
}

// ADR-0120: a send is refused, writing nothing, with the reason, when a side
// is not a story in progress or in review, is the other side, or names a
// path that does not exist, and when the text or author is missing.
func TestSendRefusals(t *testing.T) {
	r := project(t)
	for _, tc := range []struct {
		name string
		opt  SendOptions
		want string
	}{
		{"empty text", SendOptions{From: "S-0001", To: "S-0002", Author: "a", Text: " \n"}, "needs text"},
		{"empty author", SendOptions{From: "S-0001", To: "S-0002", Author: " ", Text: "Hi"}, "an author is required (--by, FLAI_AGENT, or config author)"},
		{"same story", SendOptions{From: "S-0001", To: "s-1", Author: "a", Text: "Hi"}, "S-0001 cannot message itself"},
		{"no sender", SendOptions{To: "S-0002", Author: "a", Text: "Hi"}, "sender's story is required"},
		{"unknown story", SendOptions{From: "S-0001", To: "S-0099", Author: "a", Text: "Hi"}, "S-0099, the addressee, does not exist"},
		{"not a story", SendOptions{From: "T-0001", To: "S-0002", Author: "a", Text: "Hi"}, `"T-0001", the sender, is not a story ID`},
		{"not an ID", SendOptions{From: "S-0001", To: "S-x", Author: "a", Text: "Hi"}, `"S-x", the addressee, is not a story ID`},
		{"backlog", SendOptions{From: "S-0001", To: "S-0004", Author: "a", Text: "Hi"}, "S-0004 is in the backlog; a message goes only between stories in progress or in review"},
		{"ready", SendOptions{From: "S-0005", To: "S-0001", Author: "a", Text: "Hi"}, "S-0005 is ready; a message goes only between stories in progress or in review"},
		{"done", SendOptions{From: "S-0001", To: "S-0006", Author: "a", Text: "Hi"}, "S-0006 is done; a message goes only between stories in progress or in review"},
		{"cancelled", SendOptions{From: "S-0001", To: "S-0007", Author: "a", Text: "Hi"}, "S-0007 is cancelled; "},
		{"archived", SendOptions{From: "S-0001", To: "S-0008", Author: "a", Text: "Hi"}, "S-0008 is archived; "},
		{"missing about", SendOptions{From: "S-0001", To: "S-0002", Author: "a", Text: "Hi", About: []string{"design/nope.md"}}, "--about design/nope.md does not exist in the repository"},
		{"about outside", SendOptions{From: "S-0001", To: "S-0002", Author: "a", Text: "Hi", About: []string{"../x"}}, "not a path inside the repository"},
		{"lint", SendOptions{From: "S-0001", To: "S-0002", Author: "a", Text: "Hi\n\n**Bold as a heading**"}, "MD036"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tc.opt.Now = t0
			if _, err := Send(r, tc.opt); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("got %v, want an error containing %q", err, tc.want)
			}
		})
	}
	if list, err := List(r); err != nil || len(list) != 0 {
		t.Errorf("a refused send writes nothing, and a missing folder lists none: %v %v", ids(list), err)
	}
}

// ADR-0120: a reply from one of the two stories appends an entry, names its
// author among the participants, and awaits the other story; one in the same
// second by the same author for the same story joins the entry before it.
func TestReplyAppendsAndAwaitsTheOther(t *testing.T) {
	r := project(t)
	send(t, r, "S-0001", "S-0003", "May I take board.go?", t0)
	at := t0.Add(time.Minute)
	c, err := Reply(r, "ms-1", "S-3", "agent-S-0003", "Yes, after Friday.", at)
	if err != nil {
		t.Fatal(err)
	}
	if c.Awaiting() != "S-0001" || !contains(c.Participants, "agent-S-0003") || c.Updated != "2026-10-07T09:01:00Z" || c.Status != StatusOpen {
		t.Errorf("after the reply: awaiting %s, %+v", c.Awaiting(), c)
	}
	c, err = Reply(r, "MS-0001", "S-0003", "agent-S-0003", "Or now, if you prefer.", at)
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(c.Body, "### 2026-10-07T09:01:00Z agent-S-0003 S-0003"); n != 1 {
		t.Errorf("same heading joins: %d\n%s", n, c.Body)
	}
	c, err = Reply(r, "7", "S-0001", "agent-S-0001", "x", at)
	if err == nil || !strings.Contains(err.Error(), "MS-0007 not found") {
		t.Errorf("an unknown conversation: %v %v", c, err)
	}
	c, err = Reply(r, "MS-0001", "S-0001", "agent-S-0001", "Now, thanks.", at)
	if err != nil {
		t.Fatal(err)
	}
	want := []Entry{
		{At: "2026-10-07T09:00:00Z", Author: "agent-S-0001", Story: "S-0001", Text: "May I take board.go?"},
		{At: "2026-10-07T09:01:00Z", Author: "agent-S-0003", Story: "S-0003", Text: "Yes, after Friday.\n\nOr now, if you prefer."},
		{At: "2026-10-07T09:01:00Z", Author: "agent-S-0001", Story: "S-0001", Text: "Now, thanks."},
	}
	back, err := Read(c.Path)
	if err != nil {
		t.Fatal(err)
	}
	if got := back.Entries(); len(got) != len(want) || got[0] != want[0] || got[1] != want[1] || got[2] != want[2] {
		t.Fatalf("entries: %+v", got)
	}
	if back.Awaiting() != "S-0003" || back.Marshal() != c.Marshal() {
		t.Errorf("awaiting %s; the file round-trips:\n%s", back.Awaiting(), back.Marshal())
	}
	lintClean(t, r, c)

	was := readFile(t, c.Path)
	for _, tc := range []struct{ story, author, text, want string }{
		{"S-0002", "agent-S-0002", "Me too.", "S-0002 is not in MS-0001, which is between S-0001 and S-0003"},
		{"S-0001", "", "Hi", "an author is required"},
		{"S-0001", "a", "", "a reply needs text"},
		{"S-0001", "a", "Hi\n\n\n\nthere", "MD012"},
	} {
		if _, err := Reply(r, "MS-0001", tc.story, tc.author, tc.text, at); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("reply %+v: got %v", tc, err)
		}
	}
	var le *mdlint.Error
	if _, err := Reply(r, "MS-0001", "S-0001", "a", "Hi\n\n\n\nthere", at); !errors.As(err, &le) {
		t.Errorf("a reply the lint rejects is an *mdlint.Error: %v", err)
	}
	if readFile(t, c.Path) != was {
		t.Error("a refused reply leaves the conversation as it was")
	}
}

// ADR-0120: a conversation reads as closed, with the reason, once either
// story is done, cancelled, or archived, and takes no reply; a reply from a
// story moved back to ready is refused with its state.
func TestAConversationReadsAsClosedWhenAStoryLeaves(t *testing.T) {
	for _, tc := range []struct {
		name  string
		leave func(t *testing.T, r *workitem.Repo)
		why   string
	}{
		{"done", func(t *testing.T, r *workitem.Repo) { setStatus(t, r, "S-0003", workitem.Done) }, "S-0003 was accepted"},
		{"cancelled", func(t *testing.T, r *workitem.Repo) { setStatus(t, r, "S-0003", workitem.Cancelled) }, "S-0003 was cancelled"},
		{"archived", func(t *testing.T, r *workitem.Repo) { archive(t, r, "S-0003") }, "S-0003 is archived"},
		{"gone", func(t *testing.T, r *workitem.Repo) {
			it, _ := r.Get("S-0003")
			if err := os.Remove(it.Path); err != nil {
				t.Fatal(err)
			}
		}, "S-0003 does not exist"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := project(t)
			c := send(t, r, "S-0001", "S-0003", "Hello", t0)
			tc.leave(t, r)
			closed, why := c.Closed(r)
			if !closed || why != tc.why {
				t.Fatalf("reads as closed %v (%s), want %s", closed, why, tc.why)
			}
			v := View(r, c)
			if v["closed"] != true || v["closed_reason"] != tc.why || v["awaiting"] != "" || v["status"] != StatusOpen {
				t.Errorf("view: %+v", v)
			}
			if _, err := Reply(r, c.ID, "S-0001", "agent-S-0001", "Still there?", t0.Add(time.Minute)); err == nil || !strings.Contains(err.Error(), "MS-0001 is closed ("+tc.why+") and takes no reply") {
				t.Errorf("reply to a closed conversation: %v", err)
			}
		})
	}
	r := project(t)
	c := send(t, r, "S-0001", "S-0003", "Hello", t0)
	setStatus(t, r, "S-0001", workitem.Ready)
	if closed, _ := c.Closed(r); closed {
		t.Error("a story moved back to ready leaves the conversation open")
	}
	if _, err := Reply(r, c.ID, "S-0001", "agent-S-0001", "Back.", t0.Add(time.Minute)); err == nil || !strings.Contains(err.Error(), "S-0001 is ready; a message goes only between stories in progress or in review") {
		t.Errorf("a reply from a story no longer in progress: %v", err)
	}
}

// ADR-0120: CloseOn closes each conversation still stored open of the
// stories with a dated entry giving the reason, leaves the others byte for
// byte, and a closed conversation is not closed again or reopened.
func TestCloseOnClosesTheConversationsOfTheStories(t *testing.T) {
	r := project(t)
	send(t, r, "S-0001", "S-0003", "One", t0)
	send(t, r, "S-0002", "S-0001", "Two", t0)
	send(t, r, "S-0002", "S-0003", "Three", t0)
	send(t, r, "S-0003", "S-0001", "Four", t0)
	if _, err := Close(r, "MS-0004", "alex", "settled by hand", t0.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	untouched := map[string]string{}
	for _, id := range []string{"MS-0003", "MS-0004"} {
		c, _ := Get(r, id)
		untouched[id] = readFile(t, c.Path)
	}
	at := t0.Add(time.Hour)
	got, err := CloseOn(r, []string{"s-1"}, "flai", "accepted", at)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(got, " ") != "MS-0001 MS-0002" {
		t.Fatalf("CloseOn closed %v", got)
	}
	for _, id := range got {
		c, err := Get(r, id)
		if err != nil {
			t.Fatal(err)
		}
		es := c.Entries()
		last := es[len(es)-1]
		if c.Status != StatusClosed || last != (Entry{At: "2026-10-07T10:00:00Z", Author: "flai", Text: "Closed: S-0001 was accepted"}) || !contains(c.Participants, "flai") {
			t.Errorf("%s: status %s, last entry %+v", id, c.Status, last)
		}
		if closed, why := c.Closed(r); !closed || why != "S-0001 was accepted" {
			t.Errorf("%s reads as closed %v (%s)", id, closed, why)
		}
		if c.Awaiting() != c.To {
			t.Errorf("a closing entry has no story and does not change who is awaited: %s", c.Awaiting())
		}
		if err := c.Validate(); err != nil {
			t.Error(err)
		}
		lintClean(t, r, c)
	}
	for id, was := range untouched {
		c, _ := Get(r, id)
		if readFile(t, c.Path) != was {
			t.Errorf("%s must be left byte for byte", id)
		}
	}
	byHand, err := Get(r, "MS-0004")
	if err != nil {
		t.Fatal(err)
	}
	if closed, why := byHand.Closed(r); !closed || why != "settled by hand" {
		t.Errorf("a closed status reads its reason from the closing entry: %v %s", closed, why)
	}
	if _, err := Close(r, "MS-0004", "alex", "again", at); err == nil || !strings.Contains(err.Error(), "closed already") {
		t.Errorf("closing twice: %v", err)
	}
	if got, err := CloseOn(r, []string{"S-0002", "S-0003"}, "flai", "archived", at); err != nil || strings.Join(got, " ") != "MS-0003" {
		t.Fatalf("CloseOn both: %v %v", got, err)
	}
	if c, _ := Get(r, "MS-0003"); !strings.HasSuffix(c.Body, "### 2026-10-07T10:00:00Z flai\nClosed: S-0002 and S-0003 were archived\n") {
		t.Errorf("both stories leaving:\n%s", c.Body)
	}
	if got, err := CloseOn(r, []string{"S-0099"}, "flai", "archived", at); err != nil || len(got) != 0 {
		t.Errorf("no conversation of the stories is no work: %v %v", got, err)
	}
}

// List orders by number, For finds a story's conversations in any padding,
// and Get takes an ID in any padding.
func TestListForAndGet(t *testing.T) {
	r := project(t)
	for i := 0; i < 10; i++ {
		send(t, r, "S-0001", "S-0002", "Message", t0.Add(time.Duration(i)*time.Second))
	}
	send(t, r, "S-0003", "S-0002", "Other", t0)
	all, err := List(r)
	if err != nil || len(all) != 11 || all[9].ID != "MS-0010" || all[10].ID != "MS-0011" {
		t.Fatalf("list: %s %v", ids(all), err)
	}
	if list, _ := For(r, "s-3"); ids(list) != "MS-0011" {
		t.Errorf("For S-0003: %s", ids(list))
	}
	if list, _ := For(r, "S-002"); len(list) != 11 {
		t.Errorf("For S-0002 finds sent and received: %s", ids(list))
	}
	if list, _ := For(r, "S-0004"); len(list) != 0 {
		t.Errorf("For S-0004: %s", ids(list))
	}
	for _, id := range []string{"ms-11", "MS-011", "11", "MS-0011"} {
		if c, err := Get(r, id); err != nil || c.ID != "MS-0011" {
			t.Errorf("Get %s: %v", id, err)
		}
	}
	if CanonicalID("TH-0001") != "TH-0001" || CanonicalID("ms-0") != "MS-0000" {
		t.Errorf("CanonicalID leaves other IDs alone")
	}
	if NextID(r) != "MS-0012" {
		t.Errorf("next: %s", NextID(r))
	}
}

// S-0335: a story awaits the other's reply on the open conversations it
// wrote last, and a message to it since a time is one the other story wrote
// after it.
func TestAwaitingOtherAndToSince(t *testing.T) {
	r := project(t)
	send(t, r, "S-0001", "S-0002", "May I take board.go?", t0)
	send(t, r, "S-0002", "S-0001", "Do you need plan.md?", t0)
	send(t, r, "S-0001", "S-0003", "Too late", t0)
	setStatus(t, r, "S-0003", workitem.Done)
	if c, _ := Get(r, "MS-0001"); c.Other("s-1") != "S-0002" || c.Other("S-0002") != "S-0001" {
		t.Errorf("other: %s %s", c.Other("s-1"), c.Other("S-0002"))
	}
	if list, err := AwaitingOther(r, "S-0001"); err != nil || ids(list) != "MS-0001" {
		t.Errorf("S-0001 awaits S-0002 on MS-0001 alone, not on what it owes or on a closed one: %s %v", ids(list), err)
	}
	if list, _ := AwaitingOther(r, "S-0002"); ids(list) != "MS-0002" {
		t.Errorf("S-0002: %s", ids(list))
	}
	if list, _ := ToSince(r, "S-0001", t0.Add(-time.Second)); ids(list) != "MS-0002" {
		t.Errorf("to S-0001 since before: %s", ids(list))
	}
	if list, _ := ToSince(r, "S-0001", t0); len(list) != 0 {
		t.Errorf("nothing to S-0001 after t0: %s", ids(list))
	}
	if _, err := Reply(r, "MS-0001", "S-0002", "agent-S-0002", "Yes.", t0.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if list, _ := AwaitingOther(r, "S-0001"); len(list) != 0 {
		t.Errorf("answered: %s", ids(list))
	}
	if list, _ := ToSince(r, "S-0001", t0); ids(list) != "MS-0001" {
		t.Errorf("the reply is a message to S-0001: %s", ids(list))
	}
	if list, _ := ToSince(r, "S-0002", t0); len(list) != 0 {
		t.Errorf("its own reply is no message to S-0002: %s", ids(list))
	}
}

// I-0231: a file name's slug is cut at 80 bytes on a word, so that a tool's
// temporary suffix keeps the name under the 255-byte limit. A conversation's
// title keeps at most 72 runes, so the cut guards a longer title given to it.
func TestOrSlugCutsALongTitle(t *testing.T) {
	title := "Claude Code's Edit tool cannot write a work item whose file name is near the 255-byte limit, since its temporary file name adds about 25 bytes"
	got := orSlug(title)
	if len(got) > 80 || !strings.HasPrefix(got, "claude-code-s-edit-") || strings.HasSuffix(got, "-") {
		t.Errorf("orSlug is %d bytes, want at most 80 on a word: %s", len(got), got)
	}
	if got := orSlug("..."); got != "message" {
		t.Errorf("orSlug of no words = %q, want message", got)
	}
}

// ADR-0154, I-0125: a settled reply leaves the conversation open and awaiting
// neither story, so that an agreement wakes no one; its mark is in the
// heading, after the story, and is read back from the file.
func TestASettledReplyAwaitsNeitherStory(t *testing.T) {
	r := project(t)
	send(t, r, "S-0001", "S-0002", "I changed board.go; does it break you?", t0)
	at := t0.Add(time.Minute)
	if _, err := Reply(r, "MS-0001", "S-0002", "agent-S-0002", "Checking.", at); err != nil {
		t.Fatal(err)
	}
	c, err := ReplyWith(r, "MS-0001", "S-0002", "agent-S-0002", "Agreed, nothing to change.", at, Marks{Settled: true})
	if err != nil {
		t.Fatal(err)
	}
	if c.Awaiting() != "" || c.Status != StatusOpen {
		t.Errorf("settled: awaiting %q, status %s", c.Awaiting(), c.Status)
	}
	if closed, why := c.Closed(r); closed {
		t.Errorf("a settled conversation stays open: %s", why)
	}
	for _, s := range []string{"S-0001", "S-0002"} {
		if list, err := AwaitingOther(r, s); err != nil || len(list) != 0 {
			t.Errorf("%s awaits no one on a settled conversation: %s %v", s, ids(list), err)
		}
	}
	if list, _ := ToSince(r, "S-0001", t0); ids(list) != "MS-0001" {
		t.Errorf("the settled reply is still a message to S-0001: %s", ids(list))
	}
	if body := readFile(t, c.Path); !strings.Contains(body, "\n### 2026-10-07T09:01:00Z agent-S-0002 S-0002\nChecking.\n\n### 2026-10-07T09:01:00Z agent-S-0002 S-0002 (settled)\nAgreed, nothing to change.\n") {
		t.Errorf("the mark ends the heading, and a settled reply does not join a plain one:\n%s", body)
	}
	back, err := Read(c.Path)
	if err != nil {
		t.Fatal(err)
	}
	want := []Entry{
		{At: "2026-10-07T09:00:00Z", Author: "agent-S-0001", Story: "S-0001", Text: "I changed board.go; does it break you?"},
		{At: "2026-10-07T09:01:00Z", Author: "agent-S-0002", Story: "S-0002", Text: "Checking."},
		{At: "2026-10-07T09:01:00Z", Author: "agent-S-0002", Story: "S-0002", Text: "Agreed, nothing to change.", Settled: true},
	}
	if got := back.Entries(); len(got) != len(want) || got[0] != want[0] || got[1] != want[1] || got[2] != want[2] {
		t.Fatalf("entries read back: %+v", got)
	}
	if back.Awaiting() != "" || back.Marshal() != c.Marshal() {
		t.Errorf("awaiting %q; the file round-trips:\n%s", back.Awaiting(), back.Marshal())
	}
	if err := back.Validate(); err != nil {
		t.Error(err)
	}
	lintClean(t, r, c)

	v := View(r, back)
	if v["awaiting"] != "" || v["closed"] != false {
		t.Errorf("view: %+v", v)
	}
	if es, ok := v["entries"].([]Entry); !ok || len(es) != 3 || es[1].Settled || !es[2].Settled {
		t.Errorf("entries: %+v", v["entries"])
	}
	data, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	if js := string(data); !strings.Contains(js, `"settled":true`) || !strings.Contains(js, `"settled":false`) || !strings.Contains(js, `"awaiting":""`) {
		t.Errorf("json: %s", js)
	}

	if _, err := Close(r, c.ID, "alex", "done talking", at.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if closed, _ := Read(c.Path); closed.Awaiting() != "" {
		t.Errorf("a closing entry names no story and is passed over: awaiting %q", closed.Awaiting())
	}
}

// ADR-0154: after a settled reply, the next message from either story, a
// notice and an escalation among them, makes the conversation await the
// other story again; only a reply is written settled.
func TestAMessageAfterASettledReplyAwaitsTheOtherAgain(t *testing.T) {
	later := t0.Add(2 * time.Minute)
	for _, tc := range []struct {
		name  string
		write func(r *workitem.Repo) error
		want  string
	}{
		{"a reply from the settling story", func(r *workitem.Repo) error {
			_, err := Reply(r, "MS-0001", "S-0002", "agent-S-0002", "On second thought, one question.", later)
			return err
		}, "S-0001"},
		{"a reply from the other story", func(r *workitem.Repo) error {
			_, err := Reply(r, "MS-0001", "S-0001", "agent-S-0001", "One more change.", later)
			return err
		}, "S-0002"},
		{"a settled reply from the other story", func(r *workitem.Repo) error {
			_, err := ReplyWith(r, "MS-0001", "S-0001", "agent-S-0001", "Thanks.", later, Marks{Settled: true})
			return err
		}, ""},
		{"a notice from the other story", func(r *workitem.Repo) error {
			_, err := Notify(r, SendOptions{From: "S-0001", To: "S-0002", Author: "agent-S-0001", Text: "T-0002 of S-0001 changed board.go.", About: []string{"board.go"}, Now: later})
			return err
		}, "S-0002"},
		{"a notice from the settling story", func(r *workitem.Repo) error {
			_, err := Notify(r, SendOptions{From: "S-0002", To: "S-0001", Author: "agent-S-0002", Text: "T-0003 of S-0002 changed board.go.", About: []string{"board.go"}, Now: later})
			return err
		}, "S-0001"},
		{"an escalation", func(r *workitem.Repo) error {
			_, _, err := Escalate(r, "MS-0001", "S-0001", "agent-S-0001", "We do not agree after all.", later)
			return err
		}, "S-0002"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := project(t)
			send(t, r, "S-0001", "S-0002", "I changed board.go; does it break you?", t0)
			if _, err := ReplyWith(r, "MS-0001", "S-0002", "agent-S-0002", "Agreed, nothing to change.", t0.Add(time.Minute), Marks{Settled: true}); err != nil {
				t.Fatal(err)
			}
			if err := tc.write(r); err != nil {
				t.Fatal(err)
			}
			c, err := Get(r, "MS-0001")
			if err != nil {
				t.Fatal(err)
			}
			if c.Awaiting() != tc.want || c.Status != StatusOpen {
				t.Errorf("awaiting %q, want %q; status %s", c.Awaiting(), tc.want, c.Status)
			}
			if es := c.Entries(); es[len(es)-1].Settled != (tc.want == "") {
				t.Errorf("the newest entry: %+v", es[len(es)-1])
			}
			lintClean(t, r, c)
		})
	}
}

// S-0333: Notify starts a conversation as Send does when none is open between
// the two stories, taking about paths that do not exist, as a commit that
// deleted them names them.
func TestNotifyStartsAConversation(t *testing.T) {
	r := project(t)
	send(t, r, "S-0001", "S-0002", "Another pair", t0)
	c, err := Notify(r, SendOptions{From: "S-0001", To: "S-0003", Author: "agent-S-0001", Text: "T-0001 of S-0001 changed paths S-0003's claim covers.", About: []string{"./flai/gone.go", "design/system/plan.md", "flai/gone.go"}, Now: t0})
	if err != nil {
		t.Fatal(err)
	}
	if c.ID != "MS-0002" || c.From != "S-0001" || c.To != "S-0003" || strings.Join(c.About, ",") != "flai/gone.go,design/system/plan.md" {
		t.Fatalf("conversation: %+v", c)
	}
	if !strings.Contains(readFile(t, c.Path), "\nBetween S-0001 and S-0003, about `flai/gone.go`, `design/system/plan.md`.\n\n## Entries\n\n### 2026-10-07T09:00:00Z agent-S-0001 S-0001\nT-0001 of S-0001 changed paths S-0003's claim covers.\n") {
		t.Errorf("file:\n%s", readFile(t, c.Path))
	}
	if err := c.Validate(); err != nil {
		t.Error(err)
	}
	lintClean(t, r, c)
}

// ADR-0252, I-0232: a notice is headed with the notice mark after its story,
// on a new conversation and on the open one, is read back a notice and not
// settled, and still awaits the told story; Notify without Notice, as the
// conflict and grown-claim messages call it, writes no mark.
func TestANoticeIsMarkedAndAwaitsTheToldStory(t *testing.T) {
	r := project(t)
	c, err := Notify(r, SendOptions{From: "S-0001", To: "S-0002", Author: "agent-S-0001", Text: "T-0001 of S-0001 changed board.go.", About: []string{"board.go"}, Now: t0, Notice: true})
	if err != nil {
		t.Fatal(err)
	}
	if c.Awaiting() != "S-0002" {
		t.Errorf("a first notice awaits %q, want S-0002", c.Awaiting())
	}
	at := t0.Add(time.Minute)
	if _, err := Reply(r, c.ID, "S-0002", "agent-S-0002", "Does it change the API?", at); err != nil {
		t.Fatal(err)
	}
	if _, err = Notify(r, SendOptions{From: "S-0001", To: "S-0002", Author: "agent-S-0001", Text: "T-0002 of S-0001 changed board.go.", About: []string{"board.go"}, Now: at.Add(time.Minute), Notice: true}); err != nil {
		t.Fatal(err)
	}
	if c, err = Notify(r, SendOptions{From: "S-0002", To: "S-0001", Author: "flai", Text: "Your branch conflicts with S-0002's on board.go.", About: []string{"board.go"}, Now: at.Add(2 * time.Minute)}); err != nil {
		t.Fatal(err)
	}
	body := readFile(t, c.Path)
	for _, want := range []string{
		"\n### 2026-10-07T09:00:00Z agent-S-0001 S-0001 (notice)\nT-0001 of S-0001 changed board.go.\n",
		"\n### 2026-10-07T09:02:00Z agent-S-0001 S-0001 (notice)\nT-0002 of S-0001 changed board.go.\n",
		"\n### 2026-10-07T09:03:00Z flai S-0002\nYour branch",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("file lacks %q:\n%s", want, body)
		}
	}
	back, err := Read(c.Path)
	if err != nil {
		t.Fatal(err)
	}
	es := back.Entries()
	if len(es) != 4 || !es[0].Notice || es[0].Settled || es[0].Story != "S-0001" || es[1].Notice || !es[2].Notice || es[2].Settled || es[3].Notice || es[3].Settled {
		t.Fatalf("entries read back: %+v", es)
	}
	if back.Marshal() != c.Marshal() {
		t.Errorf("the file round-trips:\n%s", back.Marshal())
	}
	if err := back.Validate(); err != nil {
		t.Error(err)
	}
	lintClean(t, r, back)

	r2 := project(t)
	n, err := Notify(r2, SendOptions{From: "S-0001", To: "S-0002", Author: "agent-S-0001", Text: "T-0003 of S-0001 changed board.go.", About: []string{"board.go"}, Now: t0, Notice: true})
	if err != nil {
		t.Fatal(err)
	}
	if n.Awaiting() != "S-0002" {
		t.Errorf("a notice awaits %q, want the told story S-0002", n.Awaiting())
	}
	if list, err := AwaitingOther(r2, "S-0001"); err != nil || len(list) != 0 {
		t.Errorf("S-0001 awaits no reply to its own notice (ADR-0347): %s %v", ids(list), err)
	}
	data, err := json.Marshal(View(r2, n))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `"notice":true`) {
		t.Errorf("json: %s", data)
	}

	if got := entryHeadingOf("2026-10-07T09:00:00Z", "a", "S-0001", Marks{Notice: true, Settled: true}); got != "2026-10-07T09:00:00Z a S-0001 (notice)" {
		t.Errorf("a notice is never settled: %q", got)
	}
}

// ADR-0347, I-0452: on a story's side a conversation awaits the other
// story's reply only while its newest entry from either story, the story's
// own notices passed over, is the story's own and not settled; the told
// story still owes its reply to the notice.
func TestAStorysOwnNoticeAwaitsNoReplyOnItsSide(t *testing.T) {
	notice := func(t *testing.T, r *workitem.Repo, at time.Time) *Conversation {
		t.Helper()
		c, err := Notify(r, SendOptions{From: "S-0001", To: "S-0002", Author: "agent-S-0001", Text: "T-0001 of S-0001 changed board.go.", About: []string{"board.go"}, Now: at, Notice: true})
		if err != nil {
			t.Fatal(err)
		}
		return c
	}
	reply := func(t *testing.T, r *workitem.Repo, c *Conversation, story string, marks Marks) *Conversation {
		t.Helper()
		c, err := ReplyWith(r, c.ID, story, "agent-"+story, "Agreed.", t0.Add(time.Minute), marks)
		if err != nil {
			t.Fatal(err)
		}
		return c
	}
	for _, tc := range []struct {
		name        string
		build       func(t *testing.T, r *workitem.Repo) *Conversation
		awaits      bool
		otherAwaits bool
		awaiting    string
	}{
		{"only its own notice", func(t *testing.T, r *workitem.Repo) *Conversation {
			return notice(t, r, t0)
		}, false, false, "S-0002"},
		{"its own notice on its unanswered message", func(t *testing.T, r *workitem.Repo) *Conversation {
			send(t, r, "S-0001", "S-0002", "May I take board.go?", t0)
			return notice(t, r, t0.Add(time.Minute))
		}, true, false, "S-0002"},
		{"its own message after its notice", func(t *testing.T, r *workitem.Repo) *Conversation {
			return reply(t, r, notice(t, r, t0), "S-0001", Marks{})
		}, true, false, "S-0002"},
		{"the other story's reply to its message", func(t *testing.T, r *workitem.Repo) *Conversation {
			return reply(t, r, send(t, r, "S-0001", "S-0002", "May I take board.go?", t0), "S-0002", Marks{})
		}, false, true, "S-0001"},
		{"its own settled reply", func(t *testing.T, r *workitem.Repo) *Conversation {
			return reply(t, r, send(t, r, "S-0002", "S-0001", "May I take board.go?", t0), "S-0001", Marks{Settled: true})
		}, false, false, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := project(t)
			c := tc.build(t, r)
			if got := c.AwaitsOtherFor("s-1"); got != tc.awaits {
				t.Errorf("awaits the other story on S-0001's side: %v, want %v", got, tc.awaits)
			}
			if got := c.Awaiting(); got != tc.awaiting {
				t.Errorf("awaiting %q, want %q", got, tc.awaiting)
			}
			want := ""
			if tc.awaits {
				want = c.ID
			}
			if got := ids(AwaitingOtherIn(r, []*Conversation{c}, "S-0001")); got != want {
				t.Errorf("awaiting other for S-0001: %q, want %q", got, want)
			}
			if got := c.AwaitsOtherFor("S-0002"); got != tc.otherAwaits {
				t.Errorf("awaits the other story on S-0002's side: %v, want %v", got, tc.otherAwaits)
			}
		})
	}
}

// S-0333: Notify writes on the conversation open between the two stories,
// whichever started it, adding the about paths it does not name yet; a
// conversation stored closed is not written on again, and one is started in
// its place.
func TestNotifyReusesTheOpenConversation(t *testing.T) {
	r := project(t)
	first, err := Send(r, SendOptions{From: "S-0003", To: "S-0001", Author: "agent-S-0003", Text: "Who owns plan.md?", About: []string{"design/system/plan.md"}, Now: t0})
	if err != nil {
		t.Fatal(err)
	}
	at := t0.Add(time.Minute)
	c, err := Notify(r, SendOptions{From: "s-1", To: "S-3", Author: "agent-S-0001", Text: "I changed it.", About: []string{"design/system/plan.md", "flai/gone.go"}, Now: at})
	if err != nil {
		t.Fatal(err)
	}
	if c.ID != first.ID || strings.Join(c.About, ",") != "design/system/plan.md,flai/gone.go" || c.Updated != "2026-10-07T09:01:00Z" || !contains(c.Participants, "agent-S-0001") {
		t.Fatalf("the other direction reuses %s: %+v", first.ID, c)
	}
	es := c.Entries()
	if len(es) != 2 || es[1] != (Entry{At: "2026-10-07T09:01:00Z", Author: "agent-S-0001", Story: "S-0001", Text: "I changed it."}) || c.Awaiting() != "S-0003" {
		t.Errorf("entries %+v, awaiting %s", es, c.Awaiting())
	}
	if body := readFile(t, c.Path); !strings.Contains(body, "\nBetween S-0003 and S-0001, about `design/system/plan.md`, `flai/gone.go`.\n") {
		t.Errorf("the sentence under the heading names the paths added:\n%s", body)
	}
	lintClean(t, r, c)
	if err := c.Validate(); err != nil {
		t.Error(err)
	}

	again, err := Notify(r, SendOptions{From: "S-0003", To: "S-0001", Author: "agent-S-0003", Text: "Thanks.", About: []string{"flai/gone.go"}, Now: at.Add(time.Minute)})
	if err != nil {
		t.Fatal(err)
	}
	if again.ID != first.ID || len(again.About) != 2 || len(again.Entries()) != 3 {
		t.Errorf("the same direction reuses it, adding no path twice: %+v", again)
	}

	if _, err := Close(r, first.ID, "alex", "settled", at.Add(2*time.Minute)); err != nil {
		t.Fatal(err)
	}
	closed := readFile(t, first.Path)
	next, err := Notify(r, SendOptions{From: "S-0001", To: "S-0003", Author: "agent-S-0001", Text: "Changed again.", About: []string{"flai/gone.go"}, Now: at.Add(3 * time.Minute)})
	if err != nil {
		t.Fatal(err)
	}
	if next.ID != "MS-0002" || next.From != "S-0001" || strings.Join(next.About, ",") != "flai/gone.go" {
		t.Errorf("a closed conversation is not reused: %+v", next)
	}
	if readFile(t, first.Path) != closed {
		t.Error("the closed conversation was written to")
	}
}

// S-0333: Notify refuses what Send refuses but a path that does not exist,
// writing nothing.
func TestNotifyRefusals(t *testing.T) {
	r := project(t)
	for _, tc := range []struct {
		name string
		opt  SendOptions
		want string
	}{
		{"empty text", SendOptions{From: "S-0001", To: "S-0002", Author: "a", Text: " "}, "needs text"},
		{"same story", SendOptions{From: "S-0001", To: "S-1", Author: "a", Text: "Hi"}, "S-0001 cannot message itself"},
		{"backlog", SendOptions{From: "S-0001", To: "S-0004", Author: "a", Text: "Hi"}, "S-0004 is in the backlog"},
		{"about outside", SendOptions{From: "S-0001", To: "S-0002", Author: "a", Text: "Hi", About: []string{"../x"}}, "not a path inside the repository"},
		{"lint", SendOptions{From: "S-0001", To: "S-0002", Author: "a", Text: "Hi\n\n**Bold as a heading**"}, "MD036"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tc.opt.Now = t0
			if _, err := Notify(r, tc.opt); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("got %v, want an error containing %q", err, tc.want)
			}
		})
	}
	if list, err := List(r); err != nil || len(list) != 0 {
		t.Errorf("a refused notice writes nothing: %v %v", ids(list), err)
	}
}

// View is what --json prints: the front matter, the path from the root, who
// is awaited, and the entries.
func TestView(t *testing.T) {
	r := project(t)
	c, err := Send(r, SendOptions{From: "S-0001", To: "S-0002", Author: "agent-S-0001", Text: "Hi", About: []string{"design/system/plan.md"}, Now: t0})
	if err != nil {
		t.Fatal(err)
	}
	v := View(r, c)
	if v["path"] != "wip/messages/MS-0001-hi.md" || v["awaiting"] != "S-0002" || v["closed"] != false || v["closed_reason"] != "" || v["from"] != "S-0001" || v["to"] != "S-0002" {
		t.Errorf("view: %+v", v)
	}
	if es, ok := v["entries"].([]Entry); !ok || len(es) != 1 || es[0].Story != "S-0001" {
		t.Errorf("entries: %+v", v["entries"])
	}
	if about, ok := v["about"].([]string); !ok || len(about) != 1 {
		t.Errorf("about: %+v", v["about"])
	}
	c2 := send(t, r, "S-0002", "S-0001", "Hello", t0)
	if about, ok := View(r, c2)["about"].([]string); !ok || about == nil || len(about) != 0 {
		t.Errorf("no about is an empty list, not null: %#v", View(r, c2)["about"])
	}
}

// A title is the first line of the first message, cleaned and cut on a word.
func TestTitleOf(t *testing.T) {
	for _, tc := range []struct{ text, want string }{
		{"\n\n  Hello there.  \nMore", "Hello there"},
		{"Who owns it?", "Who owns it?"},
		{"...", "From S-0001"},
		{strings.Repeat("word ", 20), "word word word word word word word word word word word word word word"},
		{strings.Repeat("x", 80), strings.Repeat("x", 72)},
		{strings.Repeat("a", 60) + " bcdef, ghijklmnop", strings.Repeat("a", 60) + " bcdef"},
	} {
		if got := titleOf(tc.text, "S-0001"); got != tc.want {
			t.Errorf("titleOf(%q) = %q, want %q", tc.text, got, tc.want)
		}
	}
}

// Parse keeps fields this flai does not know, and Marshal writes them back.
func TestUnknownFieldsRoundTrip(t *testing.T) {
	r := project(t)
	c := send(t, r, "S-0001", "S-0002", "Hi", t0)
	doc := strings.Replace(readFile(t, c.Path), "\n---\n", "\npriority: high\n---\n", 1)
	write(t, c.Path, doc)
	list, err := List(r)
	if err != nil || len(list) != 1 || len(list[0].Unknown) != 1 || list[0].Unknown[0].Name != "priority" || list[0].Marshal() != doc {
		t.Fatalf("listing: %v %+v", err, list)
	}
	if _, err := Reply(r, c.ID, "S-0002", "agent-S-0002", "Yes.", t0.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if after := readFile(t, c.Path); !strings.Contains(after, "priority: high\n---\n") || !strings.Contains(after, "Yes.") {
		t.Errorf("a reply dropped the unknown field:\n%s", after)
	}
}

func TestValidate(t *testing.T) {
	good := func() *Conversation {
		return &Conversation{ID: "MS-0001", Title: "Hi", From: "S-0001", To: "S-0002", About: []string{"design"}, Status: StatusOpen, Participants: []string{"a"}, Created: "2026-10-07T09:00:00Z", Updated: "2026-10-07T09:00:00Z"}
	}
	if err := good().Validate(); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		edit func(c *Conversation)
		want string
	}{
		{func(c *Conversation) { c.ID = "TH-0001" }, `id "TH-0001" must look like MS-0001`},
		{func(c *Conversation) { c.Title = " " }, "title is required"},
		{func(c *Conversation) { c.From = "T-0001" }, `from "T-0001" must be a story ID`},
		{func(c *Conversation) { c.To = "" }, `to "" must be a story ID`},
		{func(c *Conversation) { c.To = "S-001" }, "from and to are both S-0001"},
		{func(c *Conversation) { c.About = []string{"../out"} }, "about: ../out is not a path inside the repository"},
		{func(c *Conversation) { c.Status = "resolved" }, `status "resolved" must be one of open, closed`},
		{func(c *Conversation) { c.Participants = nil }, "participants must name at least the sender"},
		{func(c *Conversation) { c.Updated = "yesterday" }, `updated "yesterday" is not a UTC timestamp`},
	} {
		c := good()
		tc.edit(c)
		if err := c.Validate(); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("got %v, want %q", err, tc.want)
		}
	}
}

// threadFiles lists what wip/threads holds.
func threadFiles(t *testing.T, r *workitem.Repo) []string {
	t.Helper()
	matches, err := filepath.Glob(filepath.Join(threads.Dir(r), "*.md"))
	if err != nil {
		t.Fatal(err)
	}
	return matches
}

// lintFile fails the test when the file has a lint finding.
func lintFile(t *testing.T, r *workitem.Repo, path string) {
	t.Helper()
	cfg, err := mdlint.Load(r.Root)
	if err != nil {
		t.Fatal(err)
	}
	if f := cfg.Lint(readFile(t, path)); len(f) > 0 {
		t.Fatalf("lint findings %+v in:\n%s", f, readFile(t, path))
	}
}

// ADR-0121: either story of a conversation escalates it. The thread opens on
// the escalating story, by its agent, titled for both stories, and its first
// entry names both, gives the conversation's path, and quotes the reason; the
// conversation gets an entry from the escalating story naming the thread, so
// that it awaits the other, and stays open.
func TestEscalateFromEitherStory(t *testing.T) {
	for _, tc := range []struct {
		name, mine, other string
	}{
		{"from the sender", "S-0001", "S-0003"},
		{"from the addressee", "S-0003", "S-0001"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := project(t)
			c, err := Send(r, SendOptions{From: "S-0001", To: "S-0003", Author: "agent-S-0001", Text: "May I take plan.md?", About: []string{"design/system/plan.md"}, Now: t0})
			if err != nil {
				t.Fatal(err)
			}
			at := t0.Add(time.Hour)
			reason := "We both need plan.md this week.\n\nNeither can wait for the other."
			got, th, err := Escalate(r, "ms-1", strings.ToLower(tc.mine), "agent-"+tc.mine, "  "+reason+"\n", at)
			if err != nil {
				t.Fatal(err)
			}

			if th.ID != "TH-0001" || th.Title != tc.mine+" and "+tc.other+" do not agree: May I take plan.md?" || th.Anchor.Item != tc.mine || th.Status != "open" || th.Opener() != "agent-"+tc.mine {
				t.Errorf("thread: %+v", th)
			}
			es := th.Entries()
			if len(es) != 1 {
				t.Fatalf("one entry: %+v", es)
			}
			for _, want := range []string{
				tc.mine + " and " + tc.other + " do not agree in their conversation MS-0001",
				"`" + relTo(r, c.Path) + "`",
				"about `design/system/plan.md`",
				"What they could not agree:\n\n> We both need plan.md this week.\n>\n> Neither can wait for the other.\n",
				"flai message show MS-0001",
			} {
				if !strings.Contains(es[0].Text, want) {
					t.Errorf("the thread's entry does not say %q:\n%s", want, es[0].Text)
				}
			}
			if !strings.HasPrefix(relTo(r, c.Path), "wip/messages/MS-0001-") {
				t.Errorf("the conversation's path is from the root: %s", relTo(r, c.Path))
			}
			lintFile(t, r, th.Path)

			if got.Status != StatusOpen || got.Awaiting() != tc.other || got.Updated != "2026-10-07T10:00:00Z" || !contains(got.Participants, "agent-"+tc.mine) {
				t.Errorf("the conversation stays open and awaits %s: awaiting %s, %+v", tc.other, got.Awaiting(), got)
			}
			if closed, why := got.Closed(r); closed {
				t.Errorf("an escalated conversation reads as closed: %s", why)
			}
			back, err := Read(c.Path)
			if err != nil {
				t.Fatal(err)
			}
			ces := back.Entries()
			last := ces[len(ces)-1]
			if len(ces) != 2 || last.Story != tc.mine || last.Author != "agent-"+tc.mine || last.At != "2026-10-07T10:00:00Z" {
				t.Fatalf("the conversation's new entry: %+v", ces)
			}
			for _, want := range []string{"Asked the operator on TH-0001, `" + relTo(r, th.Path) + "`", "> We both need plan.md this week.", "This conversation stays open."} {
				if !strings.Contains(last.Text, want) {
					t.Errorf("the conversation's entry does not say %q:\n%s", want, last.Text)
				}
			}
			lintClean(t, r, back)
			if err := back.Validate(); err != nil {
				t.Error(err)
			}
		})
	}
}

// ADR-0121: an escalation from a third story, by no author, with an empty
// reason, on a conversation that reads as closed or does not exist, from a
// story no longer in progress or in review, or with a reason the lint rejects
// is refused, and nothing is written.
func TestEscalateRefusals(t *testing.T) {
	r := project(t)
	open := send(t, r, "S-0001", "S-0003", "May I take plan.md?", t0)
	closed := send(t, r, "S-0002", "S-0001", "Who writes the row?", t0)
	if _, err := Close(r, closed.ID, "operator", "settled", t0); err != nil {
		t.Fatal(err)
	}
	accepted := send(t, r, "S-0002", "S-0003", "And the docs?", t0)
	before := map[string]string{}
	for _, c := range []*Conversation{open, closed, accepted} {
		before[c.Path] = readFile(t, c.Path)
	}
	at := t0.Add(time.Hour)
	for _, tc := range []struct {
		name, id, story, author, reason, want string
		setup                                 func()
	}{
		{"third story", open.ID, "S-0002", "a", "No.", "S-0002 is not in MS-0001, which is between S-0001 and S-0003", nil},
		{"empty reason", open.ID, "S-0001", "a", " \n ", "an escalation needs a reason", nil},
		{"no author", open.ID, "S-0001", " ", "No.", "an author is required", nil},
		{"closed", closed.ID, "S-0001", "a", "No.", "MS-0002 is closed (settled) and cannot be escalated", nil},
		{"unknown", "MS-9", "S-0001", "a", "No.", "MS-0009 not found", nil},
		{"lint", open.ID, "S-0001", "a", "one\ttwo", "MD010", nil},
		{"story gone", accepted.ID, "S-0002", "a", "No.", "MS-0003 is closed (S-0002 was accepted)", func() { setStatus(t, r, "S-0002", workitem.Done) }},
		{"story not open", open.ID, "S-0001", "a", "No.", "S-0001 is ready; a message goes only between stories in progress or in review", func() { setStatus(t, r, "S-0001", workitem.Ready) }},
	} {
		if tc.setup != nil {
			tc.setup()
		}
		if _, th, err := Escalate(r, tc.id, tc.story, tc.author, tc.reason, at); err == nil || th != nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: got %v %v, want an error containing %q", tc.name, th, err, tc.want)
		}
	}
	if files := threadFiles(t, r); len(files) != 0 {
		t.Errorf("a refused escalation opens no thread: %v", files)
	}
	for path, was := range before {
		if readFile(t, path) != was {
			t.Errorf("a refused escalation leaves %s as it was:\n%s", path, readFile(t, path))
		}
	}
}

// age moves every conversation's modification time an hour back, out of the
// racy window, so that what the kept store parsed of it is trusted.
func age(t *testing.T, r *workitem.Repo) {
	t.Helper()
	entries, err := os.ReadDir(Dir(r))
	if err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-time.Hour)
	for _, e := range entries {
		if err := os.Chtimes(filepath.Join(Dir(r), e.Name()), old, old); err != nil {
			t.Fatal(err)
		}
	}
}

// S-0602: List keeps the conversations it parsed, so a second List with
// nothing changed parses no file, and a reply written, a conversation added,
// and one removed are each seen on the next read; changing a conversation
// read changes nothing the next read returns.
func TestListKeepsWhatItParsed(t *testing.T) {
	r := project(t)
	send(t, r, "S-0001", "S-0002", "First", t0)
	send(t, r, "S-0003", "S-0002", "Second", t0)
	age(t, r)
	if all, err := List(r); err != nil || ids(all) != "MS-0001 MS-0002" {
		t.Fatalf("first list: %s %v", ids(all), err)
	}
	before := kept.Parses()
	if all, err := List(r); err != nil || ids(all) != "MS-0001 MS-0002" {
		t.Fatalf("second list: %s %v", ids(all), err)
	}
	if n := kept.Parses() - before; n != 0 {
		t.Errorf("a second List with nothing changed parsed %d files", n)
	}

	if _, err := Reply(r, "MS-0001", "S-0002", "agent-S-0002", "Agreed.", t0.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	all, err := List(r)
	if err != nil || len(all) != 2 || len(all[0].Entries()) != 2 || all[0].Entries()[1].Text != "Agreed." {
		t.Errorf("a reply written is not seen: %v %+v", err, all)
	}
	if c, err := Get(r, "MS-0001"); err != nil || len(c.Entries()) != 2 {
		t.Errorf("Get misses the reply: %v %+v", err, c)
	}
	send(t, r, "S-0001", "S-0003", "Third", t0)
	if all, err := List(r); err != nil || ids(all) != "MS-0001 MS-0002 MS-0003" {
		t.Errorf("a conversation added is not seen: %s %v", ids(all), err)
	}
	gone, err := Get(r, "MS-0002")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(gone.Path); err != nil {
		t.Fatal(err)
	}
	if all, err := List(r); err != nil || ids(all) != "MS-0001 MS-0003" {
		t.Errorf("a conversation removed is still seen: %s %v", ids(all), err)
	}
	if list, _ := For(r, "S-0002"); ids(list) != "MS-0001" {
		t.Errorf("For still finds the removed conversation: %s", ids(list))
	}

	all, _ = List(r)
	all[0].Title = "changed"
	all[0].Participants[0] = "changed"
	again, _ := List(r)
	if again[0].Title == "changed" || again[0].Participants[0] == "changed" {
		t.Errorf("changing a conversation read changed the kept one: %+v", again[0])
	}
}

// S-0602: two Lists at once return equal conversations.
func TestListsAtOnceAgree(t *testing.T) {
	r := project(t)
	for i := 0; i < 5; i++ {
		send(t, r, "S-0001", "S-0002", "Message", t0.Add(time.Duration(i)*time.Second))
	}
	age(t, r)
	got := make([][]*Conversation, 8)
	errs := make([]error, len(got))
	var wg sync.WaitGroup
	for i := range got {
		wg.Add(1)
		go func() {
			defer wg.Done()
			got[i], errs[i] = List(r)
		}()
	}
	wg.Wait()
	for i := range got {
		if errs[i] != nil || len(got[i]) != 5 || !reflect.DeepEqual(got[i], got[0]) {
			t.Errorf("list %d: %s %v, want %s", i, ids(got[i]), errs[i], ids(got[0]))
		}
	}
}

// otherWorkflow is a board unlike the baseline (ADR-0301 §6): ready is
// renamed selected, review acceptance-review, done shipped, and cancelled
// dropped, none keeping its old name as an alias, and testing, of the
// active-work kind, sits between in-progress and acceptance-review.
const otherWorkflow = `---
title: Board
updated: 2026-11-15
status: active
states:
  - {name: backlog, kind: queue, initial: true, order: true}
  - {name: selected, kind: queue, order: true, limit: true}
  - {name: in-progress, kind: active, limit: true}
  - {name: testing, kind: active, limit: true}
  - {name: acceptance-review, kind: waiting, limit: true}
  - {name: shipped, kind: accepted}
  - {name: dropped, kind: cancelled}
transitions:
  - {from: backlog, to: selected, effects: [commit]}
  - {from: selected, to: in-progress, effects: [pull]}
  - {from: in-progress, to: testing}
  - {from: testing, to: acceptance-review}
  - {from: acceptance-review, to: shipped, types: [epic, story], by: [acceptance], effects: [accept]}
  - {from: acceptance-review, to: in-progress, effects: [send-back]}
  - {from: in-progress, to: selected}
  - {from: selected, to: backlog}
  - {from: [backlog, selected, in-progress, testing], to: dropped, effects: [cancel]}
  - {from: acceptance-review, to: dropped, by: [cascade], effects: [cancel]}
  - {from: dropped, to: backlog, effects: [reopen]}
---
`

// otherProject is project under otherWorkflow, with one story in each of
// its open states and one in the backlog: S-0001 in-progress, S-0002
// testing, S-0003 acceptance-review, S-0004 backlog, S-0005 selected.
func otherProject(t *testing.T) *workitem.Repo {
	t.Helper()
	w, p := workflow.Parse("design/workflows/board.md", otherWorkflow)
	if p != nil {
		t.Fatalf("the test's workflow does not parse: %s", p)
	}
	root := t.TempDir()
	write(t, filepath.Join(root, "system-flow.yaml"), "version: 1\nname: t\nkey: t\nlayout:\n  design: design\n  docs: docs\n  wip: wip\n")
	for _, d := range []string{"design/system", "wip/kanban/epics", "wip/kanban/stories", "wip/kanban/tasks", "wip/agents", "wip/archive"} {
		if err := os.MkdirAll(filepath.Join(root, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	write(t, filepath.Join(root, ".markdownlint.yaml"), lintConfig)
	r, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	r.Workflow = &w
	for _, state := range []string{"in-progress", "testing", "acceptance-review", "backlog", "selected"} {
		it, err := r.Create(workitem.NewOptions{Type: workitem.Story, Title: "Story " + state, Owner: "a", Now: t0})
		if err != nil {
			t.Fatal(err)
		}
		setStatus(t, r, it.ID, state)
	}
	return r
}

// S-0749: under a board with states renamed and one added, a story talks in
// each state of the active-work and the wait kinds, testing among them, and
// a conversation closes when either story reaches the accepted or the
// cancelled kind, whatever the state's name.
func TestAConversationClosesByKindUnderAnotherWorkflow(t *testing.T) {
	for _, tc := range []struct{ state, why string }{
		{"shipped", "S-0003 was accepted"},
		{"dropped", "S-0003 was cancelled"},
	} {
		t.Run(tc.state, func(t *testing.T) {
			r := otherProject(t)
			c := send(t, r, "S-0002", "S-0003", "Hello", t0)
			if closed, why := c.Closed(r); closed {
				t.Fatalf("open stories read as closed (%s)", why)
			}
			setStatus(t, r, "S-0003", tc.state)
			if closed, why := c.Closed(r); !closed || why != tc.why {
				t.Fatalf("reads as closed %v (%s), want %s", closed, why, tc.why)
			}
		})
	}
	r := otherProject(t)
	c := send(t, r, "S-0001", "S-0002", "Hello", t0)
	if got := ids(AwaitingOtherIn(r, []*Conversation{c}, "S-0001")); got != c.ID {
		t.Errorf("a story in testing owes the reply: awaiting other %q", got)
	}
	setStatus(t, r, "S-0002", "selected")
	if closed, _ := c.Closed(r); closed {
		t.Error("a story moved back to selected leaves the conversation open")
	}
	if got := AwaitingOtherIn(r, []*Conversation{c}, "S-0001"); len(got) != 0 {
		t.Errorf("a selected story has no agent to reply: awaiting other %s", ids(got))
	}
	for _, id := range []string{"S-0004", "S-0005"} {
		_, err := Send(r, SendOptions{From: "S-0001", To: id, Author: "agent-S-0001", Text: "Hi", Now: t0})
		if err == nil || !strings.Contains(err.Error(), "a message goes only between stories in progress, in testing, or in acceptance review") {
			t.Errorf("a message to %s: %v", id, err)
		}
	}
	if _, err := Send(r, SendOptions{From: "S-0001", To: "S-0004", Author: "agent-S-0001", Text: "Hi", Now: t0}); err == nil || !strings.Contains(err.Error(), "S-0004 is in the backlog;") {
		t.Errorf("a message to a story in the backlog: %v", err)
	}
}

// S-0749: a state reads in a sentence by its kind, as the baseline's always
// read.
func TestStateWords(t *testing.T) {
	base := workflow.Baseline()
	for status, want := range map[string]string{
		"backlog": "in the backlog", "ready": "ready", "in-progress": "in progress", "review": "in review",
		"done": "done", "cancelled": "cancelled", "nowhere": "nowhere",
	} {
		if got := stateWords(base, status); got != want {
			t.Errorf("stateWords(%s) = %q, want %q", status, got, want)
		}
	}
	if got := talkingWords(base); got != "in progress or in review" {
		t.Errorf("talking words on the baseline: %q", got)
	}
}
