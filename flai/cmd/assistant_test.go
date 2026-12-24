//go:build !windows

package cmd

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/assistant"
	"github.com/bytepunx/system-flow/flai/internal/serve"
)

// assistantProject is a project whose assistant host action is on, with the
// serve folder of its config, and the store of its conversations there.
func assistantProject(t *testing.T) (root string, dir serve.Dir, store assistant.Store) {
	t.Helper()
	cfg := filepath.Join(t.TempDir(), "cfg.json")
	useConfig(t, cfg)
	root = tempProject(t)
	if out, errOut, code := runIn(t, root, "serve", "enable", "assistant"); code != 0 {
		t.Fatalf("enable: %d %s %s", code, out, errOut)
	}
	dir = serve.DirFor(cfg)
	return root, dir, assistant.Open(filepath.Join(string(dir), "assistant", "t"))
}

// appendToManifest appends text to the project's system-flow.yaml.
func appendToManifest(t *testing.T, root, text string) {
	t.Helper()
	path := filepath.Join(root, "system-flow.yaml")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, append(data, text...), 0o644); err != nil {
		t.Fatal(err)
	}
}

// S-0953 criterion 6, ADR-0373 § 2: every flai assistant subcommand
// refuses, saying which, while the assistant host action is off for the
// project and while assistant.agent is disabled, and a refused send writes
// nothing.
func TestAssistantRefusesWhileOffSayingWhich(t *testing.T) {
	cfg := filepath.Join(t.TempDir(), "cfg.json")
	useConfig(t, cfg)
	root := tempProject(t)
	store := assistant.Open(filepath.Join(string(serve.DirFor(cfg)), "assistant", "t"))
	c, err := store.Create("Hello", time.Date(2026, 9, 15, 20, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	commands := [][]string{{"assistant", "list"}, {"assistant", "show", c.ID}, {"assistant", "send", "Hi"}, {"assistant", "send", "--to", c.ID, "Hi"}, {"assistant", "delete", c.ID}}
	check := func(why string) {
		t.Helper()
		for _, args := range commands {
			if out, errOut, code := runIn(t, root, args...); code == 0 || !strings.Contains(errOut, "rule: "+why) {
				t.Errorf("%s: %d %s %s, want the refusal %q", strings.Join(args, " "), code, out, errOut, why)
			}
		}
		list, err := store.List()
		if err != nil || len(list) != 1 || len(list[0].Messages) != 1 || !list[0].ReadAt.IsZero() {
			t.Errorf("after the refusals the conversations are %+v, %v; want the one, unchanged", list, err)
		}
	}
	check("the assistant host action is off for this project: turning it on is the operator's, with **Turn on assistant**")
	if out, errOut, code := runIn(t, root, "serve", "enable", "assistant"); code != 0 {
		t.Fatalf("enable: %d %s %s", code, out, errOut)
	}
	appendToManifest(t, root, "assistant:\n  agent:\n    enabled: false\n")
	check("the assistant's agent is turned off: assistant.agent.enabled is false in system-flow.yaml")
}

// S-0953 criterion 6: flai assistant list shows the conversations, the
// newest first, marking the unread and the running; show prints the
// messages with their authors and times and marks the conversation read;
// each gives JSON; an unknown id is said, naming flai assistant list.
func TestAssistantListAndShow(t *testing.T) {
	root, _, store := assistantProject(t)
	if out, _, code := runIn(t, root, "assistant", "list"); code != 0 || !strings.Contains(out, "no conversations with the assistant: start one with flai assistant send") {
		t.Errorf("no conversations: %d %s", code, out)
	}
	at := time.Date(2026, 9, 15, 20, 0, 0, 0, time.UTC)
	older, err := store.Create("What is in progress?", at)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.Append(older.ID, assistant.Message{Author: assistant.AuthorAssistant, Text: "S-0001, held by a thread.", At: at.Add(time.Minute)}); err != nil {
		t.Fatal(err)
	}
	newer, err := store.Create("Is anything running?", at.Add(2*time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.SetTurn(newer.ID, &assistant.Turn{Started: at.Add(2 * time.Minute), PID: os.Getpid()}); err != nil {
		t.Fatal(err)
	}

	out, errOut, code := runIn(t, root, "assistant", "list")
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if code != 0 || len(lines) != 3 || !strings.HasPrefix(lines[0], "ID") {
		t.Fatalf("list: %d %s %s", code, out, errOut)
	}
	if f := strings.Fields(lines[1]); len(f) < 6 || f[0] != newer.ID || f[2] != "1" || f[3] != "-" || f[4] != "running" || !strings.Contains(lines[1], "Is anything running?") {
		t.Errorf("the newest conversation's line = %q, want it first, one message, read, running", lines[1])
	}
	if f := strings.Fields(lines[2]); len(f) < 6 || f[0] != older.ID || f[1] != "2026-09-15T20:01:00Z" || f[2] != "2" || f[3] != "unread" || f[4] != "-" || !strings.Contains(lines[2], "What is in progress?") {
		t.Errorf("the older conversation's line = %q, want two messages, unread, not running", lines[2])
	}
	out, _, code = runIn(t, root, "assistant", "list", "--json")
	var listed []map[string]any
	if err := json.Unmarshal([]byte(out), &listed); code != 0 || err != nil || len(listed) != 2 {
		t.Fatalf("list --json: %d %v %s", code, err, out)
	}
	if listed[1]["id"] != older.ID || listed[1]["messages"] != float64(2) || listed[1]["unread"] != true || listed[1]["running"] != false || listed[0]["running"] != true || listed[0]["turn"] == nil {
		t.Errorf("list --json = %s", out)
	}

	out, errOut, code = runIn(t, root, "assistant", "show", older.ID)
	want := older.ID + " What is in progress?\n\n[operator] 2026-09-15T20:00:00Z\nWhat is in progress?\n\n[assistant] 2026-09-15T20:01:00Z\nS-0001, held by a thread.\n"
	if code != 0 || out != want {
		t.Errorf("show: %d %s\n got %q\nwant %q", code, errOut, out, want)
	}
	if c, err := store.Get(older.ID); err != nil || c.Unread() {
		t.Errorf("after show the conversation is %+v, %v; want it read", c, err)
	}
	if out, _, _ := runIn(t, root, "assistant", "list"); !strings.Contains(out, older.ID) || strings.Contains(out, "unread") {
		t.Errorf("list after show still marks it unread:\n%s", out)
	}
	out, _, code = runIn(t, root, "assistant", "show", newer.ID)
	if code != 0 || !strings.Contains(out, fmt.Sprintf("a turn runs (pid %d, since 2026-09-15T20:02:00Z)", os.Getpid())) {
		t.Errorf("show of a running conversation: %d %s", code, out)
	}
	out, _, code = runIn(t, root, "assistant", "show", older.ID, "--json")
	var shown assistant.Conversation
	if err := json.Unmarshal([]byte(out), &shown); code != 0 || err != nil || shown.ID != older.ID || len(shown.Messages) != 2 || shown.Messages[1].Author != assistant.AuthorAssistant || shown.ReadAt.IsZero() {
		t.Errorf("show --json: %d %v %s", code, err, out)
	}
	for _, id := range []string{"c-20260101T000000Z-000000", "../escape"} {
		if _, errOut, code := runIn(t, root, "assistant", "show", id); code == 0 || !strings.Contains(errOut, "flai assistant list") {
			t.Errorf("show %s: %d %s, want it said unknown, naming flai assistant list", id, code, errOut)
		}
	}
}

// S-0953 criteria 4 and 6: flai assistant delete removes the conversation's
// file and the cache folder of its turns from the host, refuses while a
// turn runs in it, saying to wait or stop it, and says an unknown id.
func TestAssistantDelete(t *testing.T) {
	root, dir, store := assistantProject(t)
	at := time.Date(2026, 9, 15, 20, 0, 0, 0, time.UTC)
	c, err := store.Create("Forget this", at)
	if err != nil {
		t.Fatal(err)
	}
	cache := filepath.Join(string(dir), "agents", "assistant-t-"+c.ID)
	if err := os.MkdirAll(cache, 0o700); err != nil {
		t.Fatal(err)
	}
	if _, err := store.SetTurn(c.ID, &assistant.Turn{Started: at, PID: os.Getpid()}); err != nil {
		t.Fatal(err)
	}
	if _, errOut, code := runIn(t, root, "assistant", "delete", c.ID); code == 0 || !strings.Contains(errOut, "rule: a turn runs in conversation "+c.ID) || !strings.Contains(errOut, "wait for it to end, or stop it") {
		t.Errorf("delete while a turn runs: %d %s", code, errOut)
	}
	if _, err := store.SetTurn(c.ID, nil); err != nil {
		t.Fatal(err)
	}
	out, errOut, code := runIn(t, root, "assistant", "delete", c.ID)
	if code != 0 || out != "deleted conversation "+c.ID+"\n" {
		t.Fatalf("delete: %d %s %s", code, out, errOut)
	}
	for _, p := range []string{filepath.Join(string(dir), "assistant", "t", c.ID+".json"), cache} {
		if _, err := os.Stat(p); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("%s is still on the host: %v", p, err)
		}
	}
	if _, errOut, code := runIn(t, root, "assistant", "delete", c.ID); code == 0 || !strings.Contains(errOut, "no such conversation") || !strings.Contains(errOut, "flai assistant list") {
		t.Errorf("delete again: %d %s, want it said unknown, naming flai assistant list", code, errOut)
	}
	other, err := store.Create("And this", at)
	if err != nil {
		t.Fatal(err)
	}
	out, _, code = runIn(t, root, "assistant", "delete", other.ID, "--json")
	var deleted map[string]any
	if err := json.Unmarshal([]byte(out), &deleted); code != 0 || err != nil || deleted["deleted"] != other.ID {
		t.Errorf("delete --json: %d %v %s", code, err, out)
	}
}

// S-0953 criterion 6, ADR-0373 § 4: flai assistant send runs the turn in
// its own process on the assistant's harness, prints the reply and, on
// standard error, the conversation to go on with; --to sends to that
// conversation; --json prints the conversation; a turn that fails is said
// by flai and exits 1; and with the project's HTTP MCP server down it is
// refused with nothing written.
func TestAssistantSendRunsATurnAndPrintsItsReply(t *testing.T) {
	root, _, store := assistantProject(t)
	onTheHostsCommand(t, root)
	bin := t.TempDir()
	answer := filepath.Join(bin, "answer")
	fail := filepath.Join(bin, "fail")
	for path, script := range map[string]string{
		answer: "#!/bin/sh\necho \"allow: ${FLAI_ALLOW-unset}\" >> \"$0.allow\"\necho \"${FLAI_IMPORT_ROOTS-unset}\" > \"$0.roots\"\necho '{\"type\":\"result\",\"subtype\":\"success\",\"is_error\":false,\"result\":\"The answer.\",\"session_id\":\"s-1\"}'\n",
		fail:   "#!/bin/sh\necho 'the harness fell over'\nexit 3\n",
	} {
		if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	runIn(t, root, "serve", "agent", "set", "--", answer)

	if _, errOut, code := runIn(t, root, "assistant", "send", "Hello"); code == 0 || !strings.Contains(errOut, "rule: the assistant reaches flai through the project's HTTP MCP server, which is not running") {
		t.Errorf("server down: %d %s", code, errOut)
	}
	if list, err := store.List(); err != nil || len(list) != 0 {
		t.Errorf("a refused send wrote %+v, %v", list, err)
	}
	cache := filepath.Join(root, ".flai-cache")
	if err := os.MkdirAll(cache, 0o700); err != nil {
		t.Fatal(err)
	}
	state := fmt.Sprintf(`{"pid": %d, "url": "http://127.0.0.1:4299/mcp", "updated": "2026-09-15T21:00:00Z"}`, os.Getpid())
	if err := os.WriteFile(filepath.Join(cache, serve.MCPStateFile), []byte(state), 0o600); err != nil {
		t.Fatal(err)
	}

	out, errOut, code := runIn(t, root, "assistant", "send", "What", "is", "in", "progress?")
	if code != 0 || out != "The answer.\n" {
		t.Fatalf("send: %d %q %s", code, out, errOut)
	}
	list, err := store.List()
	if err != nil || len(list) != 1 || len(list[0].Messages) != 2 || list[0].Messages[0].Text != "What is in progress?" || list[0].Session != "s-1" {
		t.Fatalf("conversations = %+v, %v; want one exchange in session s-1", list, err)
	}
	id := list[0].ID
	if !strings.Contains(errOut, "conversation "+id+": go on with flai assistant send --to "+id) {
		t.Errorf("send did not say the conversation to go on with: %s", errOut)
	}

	out, _, code = runIn(t, root, "assistant", "send", "--to", id, "--json", "And", "why?")
	var c assistant.Conversation
	if err := json.Unmarshal([]byte(out), &c); code != 0 || err != nil || c.ID != id || len(c.Messages) != 4 || c.Messages[2].Text != "And why?" || c.Messages[3].Text != "The answer." {
		t.Errorf("send --to --json: %d %v %s", code, err, out)
	}

	// S-0970: --allow allows a permission for this message alone
	if _, errOut, code := runIn(t, root, "assistant", "send", "--to", id, "--allow", "accept_reviews", "Accept"); code == 0 || !strings.Contains(errOut, "accept_reviews") || !strings.Contains(errOut, "use_kluster") {
		t.Errorf("--allow of no permission of the assistant's: %d %s", code, errOut)
	}
	if said, err := os.ReadFile(answer + ".roots"); err != nil || string(said) != "unset\n" {
		t.Errorf("with no import folder the turn was told %q, %v", said, err)
	}
	// S-0973: the turn is told the host's import folders, for import_projects
	runIn(t, root, "serve", "import", "add", bin)
	if _, errOut, code := runIn(t, root, "assistant", "send", "--to", id, "--allow", "use_kluster", "--allow", "run_scripts", "Deploy"); code != 0 {
		t.Fatalf("send --allow: %d %s", code, errOut)
	}
	if said, err := os.ReadFile(answer + ".allow"); err != nil || string(said) != "allow: unset\nallow: unset\nallow: use_kluster,run_scripts\n" {
		t.Errorf("the turns were told %q, %v; want the third alone allowed", said, err)
	}
	if said, err := os.ReadFile(answer + ".roots"); err != nil || string(said) != bin+"\n" {
		t.Errorf("the turn was told the import folders %q, %v; want %s", said, err, bin)
	}
	if out, _, code := runIn(t, root, "assistant", "show", id); code != 0 || !strings.Contains(out, " allowing use_kluster, run_scripts\nDeploy\n") {
		t.Errorf("show does not say what the message allowed: %d %s", code, out)
	}

	runIn(t, root, "serve", "agent", "set", "--", fail)
	out, _, code = runIn(t, root, "assistant", "send", "--to", id, "Again?")
	if code != 1 || !strings.HasPrefix(out, "The turn failed: ended (exit 3)") {
		t.Errorf("a failed turn: %d %s, want flai's word that it failed and exit 1", code, out)
	}
	if c, err := store.Get(id); err != nil || len(c.Messages) != 8 || c.Messages[7].Author != assistant.AuthorFlai {
		t.Errorf("after a failed turn the conversation is %+v, %v; want flai's message last", c, err)
	}
	if _, errOut, code := runIn(t, root, "assistant", "send", "--to", "c-20260101T000000Z-000000", "Hello"); code == 0 || !strings.Contains(errOut, "flai assistant list") {
		t.Errorf("send to an unknown conversation: %d %s", code, errOut)
	}
}
