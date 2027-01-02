package serve

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/actions"
	"github.com/bytepunx/system-flow/flai/internal/assistant"
	"github.com/bytepunx/system-flow/flai/internal/atomicfile"
	"github.com/bytepunx/system-flow/flai/internal/conventions"
	"github.com/bytepunx/system-flow/flai/internal/harness"
	"github.com/bytepunx/system-flow/flai/internal/hostapi"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// The operator's assistant (ADR-0373): a built-in role behind the assistant
// host action, whose every message runs one turn.
//
// flai assistant send, and the dashboard through flai serve's host methods,
// send a message through Assist, which keeps the conversation in the
// project's store under flai serve's state folder (AssistantStore, § 3) and
// runs the turn as this process's own child, waiting for it (§ 4): with the
// project's assistant agent (assistant.agent over agent), the role file's
// definition as it is when the message is sent, the message as its prompt,
// a note of the permissions on and allowed for the message beside it, and
// the conversation's harness session, started on its first turn and resumed
// on every later one (S-0975). The
// turn reaches the project's HTTP MCP server, on any harness, with a
// credential made for it alone, whose hash its run records, so that the
// server binds it to the run while its process lives and serves it as the
// operator's own session (§ 5); claude-code on the host is given the server
// in an MCP file under the turn's cache folder, which names the
// credential's variable, never the credential. The run is recorded in
// serve/agents.json under assistant, by conversation, the newest turn
// alone, and its log beside the others, named for its conversation. No look
// of flai serve's starts, settles, or restarts it: the process that took the
// message records its end, and the reply, the final text its log ends on, is
// the assistant's message, or flai's message naming the log when the turn
// failed. It charges nothing and logs no activity: the conversation is the
// operator's, and never reaches the repository. DeleteConversation removes
// a conversation from the host, its file, its turns' cache folder, logs,
// and record with it.

// assistantName is the assistant's role's name, its role file's.
const assistantName = "assistant"

// AssistantStore is the store of project e's conversations with its
// assistant: assistant/<project key> in flai serve's state folder, outside
// every repository (ADR-0373 § 3).
func AssistantStore(o Options, e Entry) assistant.Store {
	return assistant.Open(filepath.Join(string(o.Dir), assistantName, e.Key))
}

// CheckAssistant refuses, as a *Refused, the operator's assistant of project
// e while the assistant host action is off for the project, or while its
// manifest turns assistant.agent off, saying which; nil while both allow
// it. It starts nothing and reads no conversation: what lists, shows, or
// deletes conversations asks it, and a turn asks it among its checks.
func CheckAssistant(o Options, e Entry) error {
	_, _, err := assistantOn(o, e)
	return err
}

// assistantOn is CheckAssistant, with the operator's say for project e and
// the project, once it allows the assistant.
func assistantOn(o Options, e Entry) (AgentConfig, *workitem.Repo, error) {
	var cfg AgentConfig
	if o.Agent != nil {
		cfg = o.Agent(e.Root)
	}
	if !cfg.Assistant {
		return AgentConfig{}, nil, hostActionOff("the assistant host action", hostapi.ActionAssistant)
	}
	repo, err := workitem.Open(e.Root)
	if err != nil {
		return AgentConfig{}, nil, err
	}
	if err := agentOff("the assistant", "assistant.agent", repo.Manifest.Assistant.Agent); err != nil {
		return AgentConfig{}, nil, err
	}
	return cfg, repo, nil
}

// Assist sends the operator's message text to the assistant of project e in
// conversation id, or with no id in a new conversation, and runs the turn
// that answers it as this process's child, waiting for it, and for the turn
// that runs in the conversation before it (assistant.SendWith). It returns the
// conversation as the turn left it: its reply, or flai's message that the
// turn failed, naming its log, last. It is refused, as a *Refused, with
// nothing written, while CheckAssistant refuses, when nothing can start the
// assistant's agent, while the project's HTTP MCP server is not running,
// and while the budget state of the agent's provider holds its start,
// naming the provider and until. allow are the assistant's permissions the
// operator allows for this turn alone, beyond those on in its settings
// (S-0970); a name that is none of them is refused so too.
func Assist(ctx context.Context, o Options, e Entry, id, text string, allow ...string) (assistant.Conversation, error) {
	allowed, err := manifest.CheckAllowed(allow)
	if err != nil {
		return assistant.Conversation{}, refused("%s", err)
	}
	s := &assistantStarter{l: newLauncher(o, e), o: o, e: e}
	return assistant.SendWith(ctx, AssistantStore(o, e), s, id, text, assistant.SendOptions{Now: o.Now, Allowed: allowed})
}

// assistantStarter runs the turns of project e's assistant through its
// launcher: Check makes the checks, and keeps what the turn starts with.
type assistantStarter struct {
	l     *launcher
	o     Options
	e     Entry
	cfg   AgentConfig
	agent *manifest.Agent
	// permitted are the permissions on in the assistant's settings
	permitted []string
	// cut is, for a turn flai serve runs, why it cut the turn off at a time,
	// once the turn's context ended; nil for a turn whose context the
	// operator ends, as in a shell (ADR-0441).
	cut func(at string) string
}

// Check refuses a turn, as a *Refused, while CheckAssistant does, when
// nothing can start the assistant's agent, while the project's HTTP MCP
// server is not running, carrying the operator's Start the MCP server
// (ADR-0402), and while the budget state of
// the agent's provider holds its start; it keeps the operator's say, the
// agent, and the permissions on in the assistant's settings for the turn.
func (s *assistantStarter) Check() error {
	cfg, repo, err := assistantOn(s.o, s.e)
	if err != nil {
		return err
	}
	// flai's built-in default when nothing names a harness and no command is
	// set (ADR-0261)
	agent := cfg.startAgent(repo.Manifest.AssistantAgent())
	if err := cfg.refuseUnstartable("the assistant", agent); err != nil {
		return err
	}
	if _, running := mcpServerAt(repo.CacheDir(), s.l.now()); !running {
		return strategicRefused([]actions.Action{actions.StartMCP()}, "the assistant reaches flai through the project's HTTP MCP server, which is not running: flai host starts it for every project flai serve serves, and **Start the MCP server** starts it now; send the message again once it runs")
	}
	if err := s.l.budgetRefusal(cfg, agent); err != nil {
		return err
	}
	s.cfg, s.agent, s.permitted = cfg, agent, repo.Manifest.AssistantPermitted()
	return nil
}

// Run runs the turn req as this process's child and waits for it, or for
// ctx, when it stops the turn's process group: recorded under the project's
// assistant runs, by conversation, as started, then as ended with its exit
// and its outcome. A first turn starts a session of its own, and a later
// one resumes req's. Its result's session is the one its log names, else,
// when it answered, the one it was started in.
func (s *assistantStarter) Run(ctx context.Context, req assistant.TurnRequest, started func(pid int)) assistant.TurnResult {
	l := s.l
	now := l.now().UTC()
	run := &AgentRun{Agent: assistantName + "-" + req.Conversation, Role: conventions.RoleAssist, Conversation: req.Conversation, Started: now.Format(time.RFC3339), Session: req.Session, Trigger: TriggerAsked, Allowed: slices.Clone(req.Allowed)}
	if run.Session == "" {
		run.Session = newSession()
	}
	if s.agent != nil {
		run.Model = s.agent.Model
	}
	entry := hostapi.Entry{At: run.Started, Action: hostapi.ActionAssistant, Method: "serve.assistant", Project: l.entry.Key, Root: l.entry.Root, By: "flai serve"}
	fail := func(err error) assistant.TurnResult {
		run.Error, run.Ended, run.Outcome, run.Why = err.Error(), run.Started, OutcomeFailed, "could not be started: "+err.Error()
		l.told(run)
		entry.Outcome, entry.Detail = "failed", fmt.Sprintf("the assistant's turn in conversation %s could not be started: %s", req.Conversation, run.Error)
		if l.record != nil {
			l.record(entry)
		}
		l.log("assistant turn could not be started", "conversation", req.Conversation, "harness", run.Harness, "err", run.Error)
		return assistant.TurnResult{Failed: run.Why, Log: run.Log}
	}
	// the harness its name resolves to, on that harness's settings (ADR-0372)
	on, err := s.cfg.harnessFor("the assistant", s.agent)
	run.Harness = on.name
	if err != nil {
		return fail(err)
	}
	cache, err := s.turnCache(req.Conversation)
	if err != nil {
		return fail(err)
	}
	var roots []string
	if s.o.ImportRoots != nil {
		roots = s.o.ImportRoots()
	}
	spec, keys, err := l.startOf(on.cfg, run, on.adapter, on.name, harness.Request{Role: conventions.RoleAssist, Message: req.Message, Root: l.entry.Root, Project: l.entry.Key, Agent: on.agent,
		Name: run.Agent, Flai: s.cfg.Flai, Session: run.Session, Resume: req.Resume, Allowed: req.Allowed, Permitted: s.permitted, ImportRoots: roots, MCPURLEnv: MCPURLEnv, MCPTokenEnv: MCPTokenEnv, Cache: cache})
	if w := (*imageWait)(nil); errors.As(err, &w) {
		// a turn is not held for its image job: the operator sends again
		return fail(fmt.Errorf("the agent images %s: flai serve's image job %s makes them, its log %s; send the message again once it passes", w.why, w.job.ID(), w.job.Log()))
	}
	if err != nil {
		return fail(err)
	}
	if err := writeStartFiles(spec.Files); err != nil {
		return fail(err)
	}
	cmd, out, held, err := l.spawnGatedWith(ctx, run, spec.Argv, assistantLogSubject(req.Conversation), now, append(spec.Env, keys...), spec.Stdin)
	if held != nil {
		return fail(l.budgetRefused(*held))
	}
	if err != nil {
		return fail(err)
	}
	l.told(run)
	entry.Outcome, entry.Detail = "done", fmt.Sprintf("started %s for the assistant's turn in conversation %s as %s (pid %d); log %s", run.startedSaid(), req.Conversation, run.Agent, run.PID, run.Log)
	if len(req.Allowed) > 0 {
		entry.Detail += "; the operator allowed it " + strings.Join(req.Allowed, ", ") + " for this message"
	}
	if l.record != nil {
		l.record(entry)
	}
	l.log("assistant turn started", "conversation", req.Conversation, "harness", run.Harness, "command", run.Command, "pid", run.PID, "resume", req.Resume)
	started(run.PID)
	code, stopped := waitTurn(ctx, cmd, run.PID)
	_ = out.Close()
	return s.turnEnded(run, code, stopped)
}

// turnCache is the cache folder of the turns of conversation, mode 0700, in
// flai serve's agents folder beside the turns' logs: where the MCP file
// naming the HTTP server is written for claude-code on the host (ADR-0373
// § 5). It is absolute, as the start request needs it.
func (s *assistantStarter) turnCache(conversation string) (string, error) {
	dir, err := filepath.Abs(assistantCache(s.l.dir, s.l.entry.Key, conversation))
	if err != nil {
		return "", fmt.Errorf("the assistant's cache folder for conversation %s: %w", conversation, err)
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", fmt.Errorf("create the assistant's cache folder %s: %w", dir, err)
	}
	return dir, nil
}

// assistantCache is the cache folder of the turns of conversation of the
// project named key, in flai serve's agents folder under d: what turnCache
// creates and DeleteConversation removes.
func assistantCache(d Dir, key, conversation string) string {
	return filepath.Join(string(d), "agents", assistantName+"-"+key+"-"+conversation)
}

// assistantLogSubject is the subject the logs of the turns of conversation
// are named for, so that each log is its conversation's (openLog):
// <key>-assistant-<conversation>-<start>.log.
func assistantLogSubject(conversation string) string {
	return assistantName + "-" + conversation
}

// assistantLogs are the logs of the turns of conversation of the project
// named key, in flai serve's agents folder under d: those named for its
// subject and a start time alone, so that no other conversation's id that
// begins with this one lends its logs.
func assistantLogs(d Dir, key, conversation string) ([]string, error) {
	prefix := key + "-" + assistantLogSubject(conversation) + "-"
	paths, err := filepath.Glob(filepath.Join(string(d), "agents", prefix+"*.log"))
	if err != nil {
		return nil, err
	}
	var out []string
	for _, p := range paths {
		stamp := strings.TrimSuffix(strings.TrimPrefix(filepath.Base(p), prefix), ".log")
		if _, err := time.Parse("20060102T150405Z", stamp); err == nil {
			out = append(out, p)
		}
	}
	return out, nil
}

// deleteWait is how long DeleteConversation waits for a conversation's turn
// lock before it says that a message there waits for or runs its turn.
const deleteWait = 200 * time.Millisecond

// DeleteConversation deletes conversation id of project e's assistant from
// the host (ADR-0373 § 3): its file and lock files in the store, the cache
// folder of its turns, the logs of its turns, which hold what the assistant
// answered, and its newest turn's record in serve/agents.json. It is
// refused, as a *Refused, while CheckAssistant refuses, and while a turn
// runs in the conversation or a message sent to it holds its turn lock,
// saying to wait for the turn or stop it. An id the store has no
// conversation for is its error, naming flai assistant list.
func DeleteConversation(o Options, e Entry, id string) error {
	if err := CheckAssistant(o, e); err != nil {
		return err
	}
	s := AssistantStore(o, e)
	c, err := s.Get(id)
	if err != nil {
		return err
	}
	if c.Turn != nil && Alive(c.Turn.PID) {
		return refused("a turn runs in conversation %s (pid %d, since %s): wait for it to end, or stop it with Ctrl-C in the send that waits for it, or by stopping pid %d, then delete the conversation again", id, c.Turn.PID, c.Turn.Started.UTC().Format(time.RFC3339), c.Turn.PID)
	}
	unlock, err := s.LockTurn(id, deleteWait)
	if errors.Is(err, assistant.ErrNotFound) {
		return err
	}
	if err != nil {
		return refused("a message sent to conversation %s waits for its turn or runs one (%v): wait for its reply, then delete the conversation again", id, err)
	}
	// released before the delete, which removes the turn lock's file: a
	// file held open cannot be removed on Windows
	unlock()
	if err := s.Delete(id); err != nil {
		return err
	}
	cache := assistantCache(o.Dir, e.Key, id)
	if err := os.RemoveAll(cache); err != nil {
		return fmt.Errorf("delete conversation %s: its messages are gone, but removing the cache folder of its turns %s failed: %w: remove it by hand", id, cache, err)
	}
	logs, err := assistantLogs(o.Dir, e.Key, id)
	if err != nil {
		return fmt.Errorf("delete conversation %s: its messages are gone, but listing the logs of its turns failed: %w: remove %s by hand", id, err, filepath.Join(string(o.Dir), "agents", e.Key+"-"+assistantLogSubject(id)+"-*.log"))
	}
	for _, p := range logs {
		if err := os.Remove(p); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("delete conversation %s: its messages are gone, but removing the log of a turn %s failed: %w: remove it by hand", id, p, err)
		}
	}
	if o.Dir.AgentStates()[e.Root].Assistant[id] != nil {
		o.Dir.updateAgent(e.Root, func(st *AgentState) { delete(st.Assistant, id) })
	}
	return nil
}

// writeStartFiles writes each file a start needs before its child is
// spawned, such as the MCP file of an assistant's turn, with its mode, in a
// folder of mode 0700.
func writeStartFiles(files []harness.File) error {
	for _, f := range files {
		if err := os.MkdirAll(filepath.Dir(f.Path), 0o700); err != nil {
			return fmt.Errorf("create the folder of %s: %w", f.Path, err)
		}
		if err := atomicfile.WriteFile(f.Path, f.Data, f.Mode); err != nil {
			return fmt.Errorf("write %s: %w", f.Path, err)
		}
	}
	return nil
}

// waitTurn waits for cmd, the turn's process, pid, to end, and asks its
// process group to stop once ctx ends first; it returns its exit code, -1
// when it ended on a signal, and whether ctx stopped it.
func waitTurn(ctx context.Context, cmd *exec.Cmd, pid int) (code int, stopped bool) {
	waited := make(chan error, 1)
	go func() { waited <- cmd.Wait() }()
	var err error
	select {
	case err = <-waited:
	case <-ctx.Done():
		stopped = true
		_ = TerminateGroup(pid)
		err = <-waited
	}
	return *exitCodeOf(err), stopped
}

// turnEnded records run, an assistant's turn whose process ended with code,
// or that ctx stopped, as ended, and returns how the turn ended: stopped,
// when the operator stopped it; failed, saying so, when flai serve cut it
// off (cut); failed on the harness's usage limit or failed login when its
// log ends on one (limitWhy); failed on a failed exit; failed when its log
// ends on no final text, or on an error; and answered otherwise, its log's
// final text the reply. Every end but one ctx made feeds its provider's
// budget state once (budgetEnd).
func (s *assistantStarter) turnEnded(run *AgentRun, code int, stopped bool) assistant.TurnResult {
	l := s.l
	ended := *run
	ended.Ended, ended.Exit = l.now().UTC().Format(time.RFC3339), &code
	end, err := readTurnEnd(run.Log)
	if err != nil {
		l.warn("assistant turn's log not read for its reply", "log", run.Log, "err", err)
	}
	lim, _ := runLimit(run, l.warn)
	ended.limitEnded(lim)
	switch {
	case stopped && s.cut != nil:
		ended.Outcome, ended.Why = OutcomeFailed, s.cut(ended.Ended)
	case stopped:
		ended.Stopped = ended.Ended
		ended.stopped()
	case lim != nil:
		ended.Outcome, ended.Why = OutcomeFailed, limitWhy(lim)
	case code != 0:
		ended.Outcome, ended.Why = OutcomeFailed, fmt.Sprintf("ended (exit %d)", code)
		if end.result != "" {
			ended.Why += ": " + firstLine(end.result, "")
		}
	case !end.found || strings.TrimSpace(end.result) == "":
		ended.Outcome, ended.Why = OutcomeFailed, "ended with no final text"
	case end.isError:
		ended.Outcome, ended.Why = OutcomeFailed, "ended on an error: "+firstLine(end.result, "")
	default:
		ended.Outcome, ended.Why = OutcomeWorked, ""
	}
	first := l.ended(&ended)
	l.budgetEnd(&ended, lim, first && !stopped)
	l.log("assistant turn ended", "conversation", run.Conversation, "pid", run.PID, "exit", code, "outcome", ended.Outcome)
	res := assistant.TurnResult{Session: end.session, Log: run.Log}
	if ended.Outcome != OutcomeWorked {
		res.Failed = ended.Why
		return res
	}
	res.Reply = end.result
	if res.Session == "" {
		res.Session = run.Session
	}
	return res
}

// turnEnd is what a turn's stream-json log ends on: the final result event's
// text, whether it was an error, and whether there was one, and the newest
// harness session the log names.
type turnEnd struct {
	result  string
	isError bool
	found   bool
	session string
}

// readTurnEnd reads the stream-json log at path, as Claude Code writes it,
// for its last result event and the newest session_id any event names. A
// line that is not a JSON object, such as a harness's own output, is
// skipped; none ending the log on a result is no final text.
func readTurnEnd(path string) (turnEnd, error) {
	var end turnEnd
	f, err := os.Open(path)
	if err != nil {
		return end, err
	}
	defer func() { _ = f.Close() }()
	r := bufio.NewReader(f)
	for {
		line, err := r.ReadBytes('\n')
		if line = bytes.TrimSpace(line); len(line) > 0 && line[0] == '{' {
			var e struct {
				Type      string `json:"type"`
				Result    string `json:"result"`
				IsError   bool   `json:"is_error"`
				SessionID string `json:"session_id"`
			}
			if json.Unmarshal(line, &e) == nil {
				if e.SessionID != "" {
					end.session = e.SessionID
				}
				if e.Type == "result" {
					end.result, end.isError, end.found = e.Result, e.IsError, true
				}
			}
		}
		if errors.Is(err, io.EOF) {
			return end, nil
		}
		if err != nil {
			return end, err
		}
	}
}
