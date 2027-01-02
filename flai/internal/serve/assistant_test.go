//go:build !windows

package serve

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/assistant"
	"github.com/bytepunx/system-flow/flai/internal/conventions"
	"github.com/bytepunx/system-flow/flai/internal/harness"
	"github.com/bytepunx/system-flow/flai/internal/mcphttp"
)

// assistantURL is the URL the lab's HTTP MCP server says it listens at.
const assistantURL = "http://127.0.0.1:4299/mcp"

// assistantLab is an agentLab whose claude-code program is an assistant
// stub, its assistant host action on and its HTTP MCP server running. The
// stub writes what it was given to turn-<n>.txt, n counting its runs, waits
// while held until released, then prints a stream-json session whose result
// is "The answer.", in the session it was given with --session-id or
// --resume; with fail it prints a line and exits 3 instead, and with error
// it ends on a result that is an error.
func assistantLab(t *testing.T) *agentLab {
	t.Helper()
	lab := newAgentLab(t)
	d := lab.outDir
	stub := filepath.Join(d, "assistant-agent")
	script := "#!/bin/sh\n" +
		"d=\"" + d + "\"\n" +
		"n=$(cat \"$d/count\" 2>/dev/null || echo 0); n=$((n+1)); echo \"$n\" > \"$d/count\"\n" +
		"session=''; prev=''\n" +
		"for a in \"$@\"; do case \"$prev\" in --session-id|--resume) session=\"$a\";; esac; prev=\"$a\"; done\n" +
		"{ echo \"args: $*\"; echo \"agent: $FLAI_AGENT\"; echo \"role: $FLAI_ROLE\"; echo \"by: $FLAI_STARTED_BY\"; echo \"allow: ${FLAI_ALLOW-unset}\"; echo \"roots: ${FLAI_IMPORT_ROOTS-unset}\"; echo \"mcp: ${FLAI_MCP_URL-unset} ${FLAI_MCP_TOKEN-unset}\"; } > \"$d/turn-$n.tmp\"\n" +
		"mv \"$d/turn-$n.tmp\" \"$d/turn-$n.txt\"\n" +
		"while [ -f \"$d/hold\" ] && [ ! -f \"$d/release\" ]; do sleep 0.05; done\n" +
		"touch \"$d/ended-$$\"\n" +
		"if [ -f \"$d/fail\" ]; then echo 'the harness fell over'; exit 3; fi\n" +
		"echo '{\"type\":\"system\",\"subtype\":\"init\",\"session_id\":\"'\"$session\"'\"}'\n" +
		"if [ -f \"$d/error\" ]; then echo '{\"type\":\"result\",\"subtype\":\"error_during_execution\",\"is_error\":true,\"result\":\"API Error: overloaded\",\"session_id\":\"'\"$session\"'\"}'; exit 0; fi\n" +
		"echo '{\"type\":\"result\",\"subtype\":\"success\",\"is_error\":false,\"result\":\"The answer.\",\"session_id\":\"'\"$session\"'\"}'\n"
	if err := os.WriteFile(stub, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	lab.cfg.Command = nil
	lab.cfg.Harnesses = map[string]harness.Host{harness.ClaudeCode: {Program: stub}}
	lab.cfg.Assistant = true
	lab.mcpRunning()
	return lab
}

// mcpRunning writes the state of a running HTTP MCP server for the lab's
// project, this process its own.
func (lab *agentLab) mcpRunning() {
	lab.t.Helper()
	cache := filepath.Join(lab.root, ".flai-cache")
	if err := os.MkdirAll(cache, 0o700); err != nil {
		lab.t.Fatal(err)
	}
	state := fmt.Sprintf(`{"pid": %d, "url": %q, "updated": %q}`, os.Getpid(), assistantURL, time.Now().UTC().Format(time.RFC3339))
	if err := os.WriteFile(filepath.Join(cache, MCPStateFile), []byte(state), 0o600); err != nil {
		lab.t.Fatal(err)
	}
}

func (lab *agentLab) assist(id, text string) (assistant.Conversation, error) {
	return Assist(context.Background(), lab.o, Entry{Key: "t", Name: "t", Root: lab.root}, id, text)
}

// turnGiven is what the stub's nth run was given, once it has written it.
func (lab *agentLab) turnGiven(n int) string {
	lab.t.Helper()
	out := filepath.Join(lab.outDir, fmt.Sprintf("turn-%d.txt", n))
	waitFor(lab.t, fmt.Sprintf("the assistant stub's run %d", n), func() bool { _, err := os.Stat(out); return err == nil })
	data, _ := os.ReadFile(out)
	return string(data)
}

func lastMessage(c assistant.Conversation) assistant.Message {
	if len(c.Messages) == 0 {
		return assistant.Message{}
	}
	return c.Messages[len(c.Messages)-1]
}

// ADR-0373 §§ 4, 5: a message runs one turn on the assistant's harness, as
// role assist, its message the prompt, in a session flai names; its reply is
// the assistant's message, and its session is recorded. The run is recorded
// under assistant by conversation, with the hash of the credential it was
// handed for the project's HTTP MCP server in its environment alone, and the
// MCP file under its cache, mode 0600, names the credential's variable, not
// the credential. A second message resumes the session.
func TestAnAssistantTurnAnswersAndIsRecordedWithItsCredential(t *testing.T) {
	lab := assistantLab(t)
	c, err := lab.assist("", "What is in progress?")
	if err != nil {
		t.Fatal(err)
	}
	given := lab.turnGiven(1)
	if len(c.Messages) != 2 || c.Messages[0].Author != assistant.AuthorOperator || !reflect.DeepEqual(lastMessage(c), assistant.Message{Author: assistant.AuthorAssistant, Text: "The answer.", At: lastMessage(c).At}) {
		t.Fatalf("messages = %+v, want the operator's and the assistant's reply", c.Messages)
	}
	if c.Session == "" || !strings.Contains(given, "--session-id "+c.Session) || strings.Contains(given, "--resume") {
		t.Errorf("session %q; the first turn was not started in it:\n%s", c.Session, given)
	}
	for _, want := range []string{"-p What is in progress?", "--agent assistant", "agent: assistant-" + c.ID + "\n", "role: " + conventions.RoleAssist + "\n", "by: flai-serve\n"} {
		if !strings.Contains(given, want) {
			t.Errorf("the turn was not given %q:\n%s", want, given)
		}
	}
	credential := handedCredential(t, given, assistantURL)
	if !strings.HasPrefix(credential, "flai-run-") || strings.Contains(strings.SplitN(given, "\n", 2)[0], credential) {
		t.Errorf("the turn was not handed a credential of its own by environment alone: %q\n%s", credential, given)
	}

	run := lab.state().Assistant[c.ID]
	if run == nil {
		t.Fatalf("the turn is not recorded under assistant: %+v", lab.state())
	}
	if run.MCPCredentialHash != mcphttp.CredentialHash(credential) || run.Outcome != OutcomeWorked || run.Ended == "" || run.Exit == nil || *run.Exit != 0 || run.Role != conventions.RoleAssist || run.Conversation != c.ID || run.Trigger != TriggerAsked || run.Session != c.Session {
		t.Errorf("run = %+v, want the worked turn with its credential's hash", run)
	}
	if found := lab.state().RunWithCredential(mcphttp.CredentialHash(credential)); found == nil || found.Agent != "assistant-"+c.ID {
		t.Errorf("RunWithCredential = %+v, want the turn found by its credential", found)
	}
	if !strings.HasPrefix(filepath.Base(run.Log), "t-assistant-"+c.ID+"-") || filepath.Dir(run.Log) != filepath.Join(string(lab.o.Dir), "agents") {
		t.Errorf("log = %s, want the conversation's beside the other runs' logs", run.Log)
	}

	mcpFile := filepath.Join(string(lab.o.Dir), "agents", "assistant-t-"+c.ID, "mcp.json")
	if !strings.Contains(given, "--mcp-config "+mcpFile) {
		t.Errorf("the turn was not given the MCP file %s:\n%s", mcpFile, given)
	}
	info, err := os.Stat(mcpFile)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Errorf("the MCP file's mode is %v, want 0600", info.Mode().Perm())
	}
	if dir, _ := os.Stat(filepath.Dir(mcpFile)); dir.Mode().Perm() != 0o700 {
		t.Errorf("the cache folder's mode is %v, want 0700", dir.Mode().Perm())
	}
	data, _ := os.ReadFile(mcpFile)
	if !strings.Contains(string(data), "${"+MCPTokenEnv+"}") || !strings.Contains(string(data), "${"+MCPURLEnv+"}") {
		t.Errorf("the MCP file does not name the server's variables:\n%s", data)
	}
	record, _ := os.ReadFile(lab.o.Dir.agents())
	runLog, _ := os.ReadFile(run.Log)
	for what, text := range map[string]string{"the MCP file": string(data), "serve/agents.json": string(record), "the journal": fmt.Sprintf("%+v", lab.entries()), "flai serve's log": lab.logText(), "the turn's log": string(runLog)} {
		if strings.Contains(text, credential) {
			t.Errorf("%s holds the credential:\n%s", what, text)
		}
	}
	if !strings.Contains(string(record), `"assistant": {`) || !strings.Contains(string(record), `"mcp_credential_hash": "`+run.MCPCredentialHash+`"`) {
		t.Errorf("serve/agents.json does not record the turn under assistant with its hash:\n%s", record)
	}
	if strings.Contains(fmt.Sprintf("%+v", lab.entries()), "What is in progress") || strings.Contains(lab.logText(), "What is in progress") {
		t.Error("the journal or flai serve's log holds the operator's message")
	}

	c, err = lab.assist(c.ID, "And why?")
	if err != nil {
		t.Fatal(err)
	}
	again := lab.turnGiven(2)
	if !strings.Contains(again, "--resume "+c.Session) || strings.Contains(again, "--session-id") {
		t.Errorf("the second turn did not resume session %s:\n%s", c.Session, again)
	}
	if second := handedCredential(t, again, assistantURL); second == credential {
		t.Error("two turns were handed one credential")
	}
	if len(c.Messages) != 4 || c.Messages[2].Text != "And why?" || lastMessage(c).Author != assistant.AuthorAssistant {
		t.Errorf("messages = %+v, want two exchanges in order", c.Messages)
	}
}

// S-0975: a later turn of a conversation is given the assistant's role file
// as it is when its message is sent, the project's additions included, in the
// session the conversation has, and the conversation keeps what it said.
func TestALaterTurnIsGivenTheRoleFileAsItIsNow(t *testing.T) {
	lab := assistantLab(t)
	c, err := lab.assist("", "What is in progress?")
	if err != nil {
		t.Fatal(err)
	}
	const added = "Answer in the voice of the changed role file."
	first := lab.turnGiven(1)
	if strings.Contains(first, added) {
		t.Fatalf("the first turn was given what its role file does not say:\n%s", first)
	}
	file, err := os.ReadFile(filepath.Join("..", "roles", "baseline", "assistant.md"))
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(lab.root, "design", "workflows", "roles")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "assistant.md"), append(file, "\n"+added+"\n"...), 0o644); err != nil {
		t.Fatal(err)
	}
	session := c.Session
	if c, err = lab.assist(c.ID, "And now?"); err != nil {
		t.Fatal(err)
	}
	second := lab.turnGiven(2)
	for _, want := range []string{added, "--resume " + session, "--system-prompt-snapshot off"} {
		if !strings.Contains(second, want) {
			t.Errorf("the turn after the change was not given %q:\n%s", want, second)
		}
	}
	if c.Session != session || len(c.Messages) != 4 || c.Messages[0].Text != "What is in progress?" || c.Messages[1].Text != "The answer." || c.Messages[2].Text != "And now?" {
		t.Errorf("the conversation = %+v, want session %s and both exchanges", c, session)
	}
}

// ADR-0373 § 5, ADR-0348: while a turn runs, the HTTP MCP server finds its
// run by the credential it was handed, and the run runs; once it ended, the
// run no longer runs, so the credential admits no one. The conversation
// says which turn runs meanwhile.
func TestARunningTurnIsFoundByItsCredential(t *testing.T) {
	lab := assistantLab(t)
	lab.hold()
	done := make(chan error, 1)
	go func() {
		_, err := lab.assist("", "Hold on")
		done <- err
	}()
	credential := handedCredential(t, lab.turnGiven(1), assistantURL)
	// flai records the run, then the turn, once the stub has started, so the
	// stub's file may be there before either (I-0642)
	var list []assistant.Conversation
	waitFor(t, "the conversation records the turn that runs", func() bool {
		var err error
		if list, err = AssistantStore(lab.o, Entry{Key: "t", Root: lab.root}).List(); err != nil {
			t.Fatal(err)
		}
		return len(list) == 1 && list[0].Turn != nil
	})
	run := lab.state().RunWithCredential(mcphttp.CredentialHash(credential))
	if run == nil || !run.running() || !strings.HasPrefix(run.Agent, "assistant-c-") {
		t.Fatalf("RunWithCredential while the turn runs = %+v, want its running run", run)
	}
	if list[0].Turn.PID != run.PID {
		t.Errorf("conversations while the turn runs = %+v, want its turn with pid %d", list, run.PID)
	}
	_ = os.WriteFile(filepath.Join(lab.outDir, "release"), nil, 0o644)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if run := lab.state().RunWithCredential(mcphttp.CredentialHash(credential)); run == nil || run.running() {
		t.Errorf("the ended turn's run = %+v, want it recorded and not running", run)
	}
}

// ADR-0373 § 4: a turn that fails, or ends on an error, is said by flai,
// naming its log, and records no session when its log names none.
func TestAFailedTurnIsSaidByFlaiNamingItsLog(t *testing.T) {
	for _, tc := range []struct{ mark, why string }{{"fail", "ended (exit 3)"}, {"error", "ended on an error: API Error: overloaded"}} {
		t.Run(tc.mark, func(t *testing.T) {
			lab := assistantLab(t)
			_ = os.WriteFile(filepath.Join(lab.outDir, tc.mark), nil, 0o644)
			c, err := lab.assist("", "Hello")
			if err != nil {
				t.Fatal(err)
			}
			run := lab.state().Assistant[c.ID]
			last := lastMessage(c)
			if run == nil || run.Outcome != OutcomeFailed || !strings.HasPrefix(run.Why, tc.why) {
				t.Fatalf("run = %+v, want failed, %s", run, tc.why)
			}
			if len(c.Messages) != 2 || last.Author != assistant.AuthorFlai || !strings.Contains(last.Text, "failed") || !strings.Contains(last.Text, tc.why) || !strings.Contains(last.Text, run.Log) {
				t.Errorf("messages = %+v, want flai's word that the turn failed, why, and its log %s", c.Messages, run.Log)
			}
			if tc.mark == "fail" && c.Session != "" {
				t.Errorf("session = %q after a turn whose log names none, want none", c.Session)
			}
		})
	}
}

// ADR-0373 §§ 2, 5: a turn is refused, saying which, with nothing written,
// while the assistant host action is off, while assistant.agent is
// disabled, and while the project's HTTP MCP server is not running.
// CheckAssistant refuses the first two alone. The first and the last carry
// the operator's step in place of a command, Turn on assistant and Start the
// MCP server (S-1034).
func TestARefusedTurnWritesNothing(t *testing.T) {
	for _, tc := range []struct {
		name, want string
		check      bool
		set        func(lab *agentLab)
		method     string
		params     map[string]any
		gone       string
	}{
		{"action off", "the assistant host action is off for this project: turning it on is the operator's, with **Turn on assistant** or the assistant toggle on the Features page", true, func(lab *agentLab) { lab.cfg.Assistant = false }, "settings.action", turnOnParams("assistant"), "flai serve enable"},
		{"agent disabled", "assistant.agent.enabled is false", true, func(lab *agentLab) {
			if err := os.WriteFile(filepath.Join(lab.root, "system-flow.yaml"), []byte("version: 1\nname: t\nkey: t\nlayout:\n  design: design\n  docs: docs\n  wip: wip\nassistant:\n  agent:\n    enabled: false\n"), 0o644); err != nil {
				lab.t.Fatal(err)
			}
		}, "", nil, ""},
		{"server down", "the assistant reaches flai through the project's HTTP MCP server, which is not running: flai host starts it for every project flai serve serves, and **Start the MCP server** starts it now; send the message again once it runs", false, func(lab *agentLab) {
			if err := os.Remove(filepath.Join(lab.root, ".flai-cache", MCPStateFile)); err != nil {
				lab.t.Fatal(err)
			}
		}, "host.process", map[string]any{"process": "mcp", "action": "start"}, "flai mcp start"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			lab := assistantLab(t)
			tc.set(lab)
			e := Entry{Key: "t", Root: lab.root}
			_, err := lab.assist("", "Hello")
			var no *Refused
			if !errors.As(err, &no) || !strings.Contains(no.Why, tc.want) {
				t.Fatalf("err = %v, want a refusal saying %q", err, tc.want)
			}
			if tc.method != "" {
				refusalCarries(t, err, tc.want, tc.method, tc.params, tc.gone)
			}
			if err := CheckAssistant(lab.o, e); (err != nil) != tc.check {
				t.Errorf("CheckAssistant = %v, want a refusal %v", err, tc.check)
			}
			if list, err := AssistantStore(lab.o, e).List(); err != nil || len(list) != 0 {
				t.Errorf("conversations = %+v, %v; want none", list, err)
			}
			if st := lab.state(); len(st.Assistant) != 0 {
				t.Errorf("runs recorded = %+v, want none", st.Assistant)
			}
			if _, err := os.Stat(filepath.Join(lab.outDir, "turn-1.txt")); err == nil {
				t.Error("the assistant's harness was started")
			}
		})
	}
}

// ADR-0373 § 3: the conversations are kept in flai serve's state folder,
// under assistant/<project key>.
func TestAssistantStoreIsInServesStateFolder(t *testing.T) {
	lab := assistantLab(t)
	c, err := lab.assist("", "Where are you kept?")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(string(lab.o.Dir), "assistant", "t", c.ID+".json")); err != nil {
		t.Errorf("the conversation is not in flai serve's state folder: %v", err)
	}
}

// ADR-0373 § 3: a deleted conversation is gone from the host: its file, the
// cache folder of its turns, the logs of its turns, and its turn's record,
// while another conversation keeps its own, even one whose log a careless
// match on the id's prefix would take.
func TestDeleteConversationRemovesItFromTheHost(t *testing.T) {
	lab := assistantLab(t)
	e := Entry{Key: "t", Root: lab.root}
	c, err := lab.assist("", "Forget this")
	if err != nil {
		t.Fatal(err)
	}
	other, err := lab.assist("", "Keep this")
	if err != nil {
		t.Fatal(err)
	}
	run := lab.state().Assistant[c.ID]
	kept := lab.state().Assistant[other.ID]
	if run == nil || kept == nil {
		t.Fatalf("runs = %+v, want both conversations' turns", lab.state().Assistant)
	}
	cache := filepath.Join(string(lab.o.Dir), "agents", "assistant-t-"+c.ID)
	lookalike := filepath.Join(string(lab.o.Dir), "agents", "t-assistant-"+c.ID+"-x-20261212T100000Z.log")
	if err := os.WriteFile(lookalike, []byte("another conversation's\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{cache, run.Log} {
		if _, err := os.Stat(p); err != nil {
			t.Fatalf("the turn left no %s: %v", p, err)
		}
	}
	if err := DeleteConversation(lab.o, e, c.ID); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{filepath.Join(string(lab.o.Dir), "assistant", "t", c.ID+".json"), cache, run.Log} {
		if _, err := os.Stat(p); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("%s is still on the host: %v", p, err)
		}
	}
	if r := lab.state().Assistant[c.ID]; r != nil {
		t.Errorf("the deleted conversation's turn is still recorded: %+v", r)
	}
	for _, p := range []string{filepath.Join(string(lab.o.Dir), "assistant", "t", other.ID+".json"), filepath.Join(string(lab.o.Dir), "agents", "assistant-t-"+other.ID), kept.Log, lookalike} {
		if _, err := os.Stat(p); err != nil {
			t.Errorf("another conversation lost %s: %v", p, err)
		}
	}
	if lab.state().Assistant[other.ID] == nil {
		t.Error("another conversation's turn is no longer recorded")
	}
	if err := DeleteConversation(lab.o, e, c.ID); !errors.Is(err, assistant.ErrNotFound) || !strings.Contains(err.Error(), "flai assistant list") {
		t.Errorf("delete again = %v, want no such conversation, naming flai assistant list", err)
	}
}

// ADR-0373 §§ 2, 4: a conversation is not deleted while a turn runs in it,
// or a message sent to it holds its turn lock, nor while the assistant is
// off, each refusal saying why; a turn recorded whose process is gone does
// not hold it.
func TestDeleteConversationIsRefusedWhileATurnRuns(t *testing.T) {
	lab := assistantLab(t)
	e := Entry{Key: "t", Root: lab.root}
	s := AssistantStore(lab.o, e)
	c, err := s.Create("Hello", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	var no *Refused
	if _, err := s.SetTurn(c.ID, &assistant.Turn{Started: time.Now(), PID: os.Getpid()}); err != nil {
		t.Fatal(err)
	}
	if err := DeleteConversation(lab.o, e, c.ID); !errors.As(err, &no) || !strings.Contains(no.Why, "a turn runs in conversation "+c.ID) || !strings.Contains(no.Why, fmt.Sprint(os.Getpid())) {
		t.Errorf("a running turn: %v, want a refusal naming its pid", err)
	}
	gone := exec.Command("true")
	if err := gone.Run(); err != nil {
		t.Skip("cannot run true: ", err)
	}
	if _, err := s.SetTurn(c.ID, &assistant.Turn{Started: time.Now(), PID: gone.ProcessState.Pid()}); err != nil {
		t.Fatal(err)
	}
	unlock, err := s.LockTurn(c.ID, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if err := DeleteConversation(lab.o, e, c.ID); !errors.As(err, &no) || !strings.Contains(no.Why, "waits for its turn or runs one") {
		t.Errorf("a held turn lock: %v, want a refusal saying a message waits", err)
	}
	unlock()
	lab.cfg.Assistant = false
	refusalCarries(t, DeleteConversation(lab.o, e, c.ID), "the assistant host action is off for this project", "settings.action", turnOnParams("assistant"), "flai serve enable")
	lab.cfg.Assistant = true
	if err := DeleteConversation(lab.o, e, c.ID); err != nil {
		t.Errorf("a turn whose process is gone: %v, want it deleted", err)
	}
	if _, err := s.Get(c.ID); !errors.Is(err, assistant.ErrNotFound) {
		t.Errorf("the conversation is still there: %v", err)
	}
}

// ADR-0373 § 1: the assistant is a built-in role, which a formula's role
// step or flai role run does not start as a role the project defines; its
// refusal names the Assistant page and carries no action, since no button
// supplies the operator's message (S-1034).
func TestTheAssistantIsABuiltinRole(t *testing.T) {
	lab := newAgentLab(t)
	_, err := definedRole(lab.repo, "assistant")
	refusalCarries(t, err, "assistant is a built-in role, which the operator starts with a message on the Assistant page, not as a role the project defines", "", nil, "flai assistant send")
}

// readTurnEnd reads the last result of a stream-json log, skipping what is
// not JSON, with the newest session any event named.
func TestReadTurnEnd(t *testing.T) {
	path := filepath.Join(t.TempDir(), "turn.log")
	log := "not json\n" +
		`{"type":"system","subtype":"init","session_id":"s-1"}` + "\n" +
		`{"type":"result","subtype":"success","is_error":false,"result":"first","session_id":"s-1"}` + "\n" +
		`{"type":"result","subtype":"error_during_execution","is_error":true,"result":"second","session_id":"s-2"}`
	if err := os.WriteFile(path, []byte(log), 0o600); err != nil {
		t.Fatal(err)
	}
	end, err := readTurnEnd(path)
	if err != nil {
		t.Fatal(err)
	}
	if end != (turnEnd{result: "second", isError: true, found: true, session: "s-2"}) {
		t.Errorf("end = %+v, want the last result, an error, in s-2", end)
	}
	if err := os.WriteFile(path, []byte("only output\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if end, err := readTurnEnd(path); err != nil || end.found {
		t.Errorf("end = %+v, %v; want no result found", end, err)
	}
}

// S-0970: a permission the operator allows for a message is in the
// environment of the turn that answers it, for flai guard, and the journal
// names it; the next turn has none, nor one flai serve itself was started
// with; and a name that is no permission of the assistant's writes nothing.
func TestAnAssistantTurnIsToldWhatItsMessageAllows(t *testing.T) {
	t.Setenv("FLAI_ALLOW", "run_scripts")
	lab := assistantLab(t)
	e := Entry{Key: "t", Name: "t", Root: lab.root}
	var no *Refused
	if _, err := Assist(context.Background(), lab.o, e, "", "Accept it", "accept_reviews"); !errors.As(err, &no) || !strings.Contains(err.Error(), "accept_reviews") || !strings.Contains(err.Error(), "use_kluster") {
		t.Errorf("a name that is not the assistant's: %v, want a refusal naming it and those there are", err)
	}
	if list, err := AssistantStore(lab.o, e).List(); err != nil || len(list) != 0 {
		t.Fatalf("the refused message wrote %+v, %v", list, err)
	}
	c, err := Assist(context.Background(), lab.o, e, "", "Deploy it", "manage_deployments", "use_kluster")
	if err != nil {
		t.Fatal(err)
	}
	if given := lab.turnGiven(1); !strings.Contains(given, "\nallow: use_kluster,manage_deployments\n") && !strings.Contains(given, "\nallow: manage_deployments,use_kluster\n") {
		t.Errorf("the turn was not told what its message allows:\n%s", given)
	}
	if said := fmt.Sprintf("%+v", lab.entries()); !strings.Contains(said, "the operator allowed it ") || !strings.Contains(said, "manage_deployments") {
		t.Errorf("the journal does not name what was allowed: %s", said)
	}
	// the HTTP MCP server judges the turn's calls by its record (ADR-0413 § 2)
	allowed := slices.Sorted(slices.Values(lab.state().Assistant[c.ID].Allowed))
	if !slices.Equal(allowed, []string{"manage_deployments", "use_kluster"}) {
		t.Errorf("the turn's record allows %v, want what its message allows", allowed)
	}
	if _, err := lab.assist(c.ID, "And now?"); err != nil {
		t.Fatal(err)
	}
	if given := lab.turnGiven(2); !strings.Contains(given, "\nallow: unset\n") {
		t.Errorf("the next turn was allowed something:\n%s", given)
	}
	if got := lab.state().Assistant[c.ID].Allowed; len(got) != 0 {
		t.Errorf("the next turn's record allows %v, want nothing", got)
	}
}

// S-0975: each turn is told the permissions on in the assistant's settings as
// they are when its message is sent, and those its message alone allows; one
// allowed for an earlier message is told as off again.
func TestAnAssistantTurnIsToldItsPermissions(t *testing.T) {
	lab := assistantLab(t)
	e := Entry{Key: "t", Name: "t", Root: lab.root}
	c, err := Assist(context.Background(), lab.o, e, "", "Deploy it", "use_kluster")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(lab.root, "system-flow.yaml"), []byte("version: 1\nname: t\nkey: t\nlayout:\n  design: design\n  docs: docs\n  wip: wip\nroles:\n  assistant:\n    permissions:\n      publish_repos: true\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := lab.assist(c.ID, "And now?"); err != nil {
		t.Fatal(err)
	}
	for n, want := range map[int][]string{
		1: {"-p Deploy it --", "On in your settings: none.", "for this message alone: use_kluster."},
		2: {"-p And now? --", "On in your settings: publish_repos.", "for this message alone: none.", "Off: use_kluster, "},
	} {
		given := lab.turnGiven(n)
		for _, w := range want {
			if !strings.Contains(given, w) {
				t.Errorf("turn %d was not given %q:\n%s", n, w, given)
			}
		}
	}
}

// S-0973: each turn's environment names the host's import folders as they
// are when it starts, for flai guard, and none while there is none, whatever
// flai serve itself was started with.
func TestAnAssistantTurnIsToldTheImportFolders(t *testing.T) {
	t.Setenv("FLAI_IMPORT_ROOTS", "/etc")
	lab := assistantLab(t)
	var roots []string
	lab.o.ImportRoots = func() []string { return roots }
	for i, c := range []struct {
		roots []string
		want  string
	}{{nil, "unset"}, {[]string{"/srv/repos", "/srv/more"}, "/srv/repos:/srv/more"}} {
		roots = c.roots
		if _, err := lab.assist("", "Import it"); err != nil {
			t.Fatal(err)
		}
		if given := lab.turnGiven(i + 1); !strings.Contains(given, "\nroots: "+c.want+"\n") {
			t.Errorf("with the import folders %q the turn was told:\n%s", c.roots, given)
		}
	}
}

// ADR-0441 §5: a turn whose context the operator ends, as Ctrl-C ends flai
// assistant send, still ends stopped, by the operator, with its time.
func TestATurnTheOperatorStopsInAShellSaysSo(t *testing.T) {
	lab := assistantLab(t)
	lab.hold()
	ctx, interrupt := context.WithCancel(context.Background())
	defer interrupt()
	type end struct {
		c   assistant.Conversation
		err error
	}
	done := make(chan end, 1)
	go func() {
		c, err := Assist(ctx, lab.o, Entry{Key: "t", Name: "t", Root: lab.root}, "", "Hold on")
		done <- end{c, err}
	}()
	waitFor(t, "the turn recorded as running", func() bool {
		list, err := AssistantStore(lab.o, Entry{Key: "t", Root: lab.root}).List()
		return err == nil && len(list) == 1 && list[0].Turn != nil
	})
	interrupt()
	got := <-done
	if got.err != nil {
		t.Fatal(got.err)
	}
	run := lab.state().Assistant[got.c.ID]
	if run == nil || run.Outcome != OutcomeStopped || run.Stopped == "" || run.Why != "stopped by the operator at "+run.Stopped {
		t.Fatalf("run = %+v, want it stopped by the operator at its stopped time", run)
	}
	if last := lastMessage(got.c); last.Author != assistant.AuthorFlai || !strings.Contains(last.Text, run.Why) {
		t.Errorf("the conversation ends on %+v, want flai's word holding %q", last, run.Why)
	}
}
