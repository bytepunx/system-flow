package cmd

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"maps"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/bytepunx/system-flow/flai/internal/guard"
	"github.com/bytepunx/system-flow/flai/internal/mcphttp"
	"github.com/bytepunx/system-flow/flai/internal/roles"
	"github.com/bytepunx/system-flow/flai/internal/serve"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// triagerFile is a role a project defines that lists two of flai's tools.
const triagerFile = `---
title: Triager
updated: 2026-12-30
status: active
name: triager
role: triage
action: triage
item: none
tools:
  - inbox
  - {call: item_move, when: {to: backlog}}
---

Triages what comes in.
`

// judgedLab is a project served over HTTP to a run of each kind, S-0001 in
// its backlog and a thread of the operator's on it. The bearer of a run is
// the credential its agent's name ends in.
type judgedLab struct {
	t      *testing.T
	ctx    context.Context
	root   string
	cfg    string
	url    string
	log    *bytes.Buffer
	repo   *workitem.Repo
	thread string
	state  serve.AgentState
	open   map[string]*mcp.ClientSession
}

func newJudgedLab(t *testing.T) *judgedLab {
	t.Helper()
	pid, _ := standInRun(t)
	root := tempProject(t)
	lab := &judgedLab{t: t, root: root, cfg: configOf(t), log: &bytes.Buffer{}, open: map[string]*mcp.ClientSession{}}
	lab.write("design/workflows/roles/triager.md", triagerFile)
	repo, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	lab.repo = repo
	run := func(r serve.AgentRun) *serve.AgentRun {
		r.PID, r.Started, r.MCPCredentialHash = pid, time.Now().UTC().Format(time.RFC3339), mcphttp.CredentialHash("flai-run-"+r.Agent)
		return &r
	}
	lab.state = serve.AgentState{
		Stories:      map[string]*serve.AgentRun{"S-0001": run(serve.AgentRun{Story: "S-0001", Agent: "agent-S-0001"})},
		Plans:        map[string]*serve.AgentRun{"S-0001": run(serve.AgentRun{Item: "S-0001", Agent: "planner-S-0001"})},
		Orchestrator: run(serve.AgentRun{Agent: "orchestrator"}),
		Analyzer:     run(serve.AgentRun{Agent: "analyzer", Focus: "all"}),
		Curator:      run(serve.AgentRun{Agent: "curator", Role: guard.RoleCurate}),
		Roles:        map[string]map[string]*serve.AgentRun{"triager": {"": run(serve.AgentRun{Agent: "triager", Role: "triage", RoleName: "triager"})}, "merger": {"": run(serve.AgentRun{Agent: "merger", Role: guard.RoleMerge, RoleName: "merger", Merge: "S-0001"})}, roles.Delegate: {"": run(serve.AgentRun{Agent: roles.Delegate, Role: guard.RoleDecide, RoleName: roles.Delegate})}},
		Assistant:    map[string]*serve.AgentRun{"c1": run(serve.AgentRun{Agent: "assistant-c1", Role: guard.RoleAssist, Conversation: "c1"})},
	}
	lab.record()
	a := &app{configPath: lab.cfg, out: &bytes.Buffer{}, errOut: &bytes.Buffer{}, cwd: root, log: slog.New(slog.NewTextHandler(lab.log, nil))}
	srv := httptest.NewServer(a.mcpHTTPHandler(repo, "token", nil, "", 0, 0, nil))
	t.Cleanup(srv.Close)
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	t.Cleanup(cancel)
	lab.ctx, lab.url = ctx, srv.URL
	lab.done("operator", "item_new", map[string]any{"type": "story", "title": "A slice", "nature": "feature"})
	var th struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal([]byte(lab.done("operator", "thread_open", map[string]any{"on": "S-0001", "title": "Which one", "text": "Which one?"})), &th); err != nil || th.ID == "" {
		t.Fatalf("thread_open: %+v, %v", th, err)
	}
	lab.thread = th.ID
	return lab
}

func (lab *judgedLab) write(rel, text string) {
	lab.t.Helper()
	path := filepath.Join(lab.root, rel)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		lab.t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		lab.t.Fatal(err)
	}
}

// settings writes the project's manifest with more below it.
func (lab *judgedLab) settings(more string) {
	lab.t.Helper()
	lab.write("system-flow.yaml", "version: 1\nname: t\nkey: t\nlayout:\n  design: design\n  docs: docs\n  wip: wip\n"+more)
}

// record writes the lab's state as flai serve does.
func (lab *judgedLab) record() {
	lab.t.Helper()
	writeServeAgents(lab.t, lab.cfg, map[string]serve.AgentState{mainRootOf(lab.repo): lab.state})
}

// call is what tool answers the caller that presents the credential of the
// run of the agent who, or, for "operator", the project's token.
func (lab *judgedLab) call(who, tool string, args map[string]any) string {
	lab.t.Helper()
	cs := lab.open[who]
	if cs == nil {
		bearer := "flai-run-" + who
		if who == "operator" {
			bearer = "token"
		}
		var err error
		if cs, err = mcpHTTPClient(lab.ctx, lab.url, bearer, who); err != nil {
			lab.t.Fatalf("connect as %s: %v", who, err)
		}
		lab.t.Cleanup(func() { _ = cs.Close() })
		lab.open[who] = cs
	}
	return mcpAnswer(lab.ctx, lab.t, cs, mcp.CallToolParams{Name: tool, Arguments: args})
}

// done is call's answer, which must not be an error.
func (lab *judgedLab) done(who, tool string, args map[string]any) string {
	lab.t.Helper()
	got := lab.call(who, tool, args)
	if strings.HasPrefix(got, "error: ") {
		lab.t.Fatalf("%s: %s %v: %s", who, tool, args, got)
	}
	return got
}

// wip is every file under the project's wip folder but the agents' own, by
// path, with its text.
func (lab *judgedLab) wip() map[string]string {
	lab.t.Helper()
	files := map[string]string{}
	for _, dir := range []string{"wip/kanban", "wip/threads"} {
		if err := filepath.WalkDir(filepath.Join(lab.root, dir), func(path string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			data, err := os.ReadFile(path)
			files[path] = string(data)
			return err
		}); err != nil {
			lab.t.Fatal(err)
		}
	}
	return files
}

// I-0478, ADR-0413 §1: a request a role's own shell sends with its run's
// credential reaches no tool the role's file withholds, for the planner, the
// analyzer, the curator, the merger, the delegate, a role the project defines,
// and the assistant: the call is refused with the guard's words, nothing is written, and the
// refusal is logged with who, as what, and which tool, and nothing the call
// gave.
func TestMCPOverHTTPRefusesARunTheToolsItsRoleFileWithholds(t *testing.T) {
	t.Parallel()
	lab := newJudgedLab(t)
	before := lab.wip()
	calls := map[string]map[string]any{
		"item_edit":      {"id": "S-0001", "title": "secret words"},
		"item_move":      {"id": "S-0001", "to": "ready"},
		"thread_resolve": {"id": lab.thread},
		"story_start":    {"story": "S-0001"},
	}
	for who, withheld := range map[string][]string{
		"planner-S-0001": {"item_move", "thread_resolve", "story_start"},
		"analyzer":       {"item_edit", "item_move", "thread_resolve", "story_start"},
		"curator":        {"item_edit", "item_move", "thread_resolve", "story_start"},
		"triager":        {"item_edit", "item_move", "thread_resolve", "story_start"},
		"merger":         {"inbox", "item_edit", "item_move", "thread_resolve", "story_start"},
		"delegate":       {"inbox", "item_edit", "item_move", "thread_resolve", "story_start"},
		"assistant-c1":   {"item_move", "story_start"},
	} {
		role := map[string]string{"planner-S-0001": "plan", "analyzer": "analyze", "curator": "curate", "triager": "triage", "merger": "merge", "delegate": "decide", "assistant-c1": "assist"}[who]
		for _, tool := range withheld {
			lab.log.Reset()
			if got := lab.call(who, tool, calls[tool]); !strings.HasPrefix(got, "error: the ") || !strings.Contains(got, " cannot ") {
				t.Errorf("%s: %s answered %q, want the guard's refusal", who, tool, got)
			}
			said := lab.log.String()
			for _, want := range []string{"level=WARN", "agent=" + who, "role=" + role, "tool=" + tool} {
				if !strings.Contains(said, want) {
					t.Errorf("%s: %s: the log does not hold %q: %s", who, tool, want, said)
				}
			}
			for _, never := range []string{"secret words", "flai-run-", lab.thread} {
				if strings.Contains(said, never) {
					t.Errorf("%s: %s: the log holds %q: %s", who, tool, never, said)
				}
			}
		}
	}
	after := lab.wip()
	if len(after) != len(before) {
		t.Errorf("the refused calls left %d files, from %d", len(after), len(before))
	}
	for path, text := range before {
		if after[path] != text {
			t.Errorf("a refused call changed %s:\n%s", path, after[path])
		}
	}
}

// ADR-0413 §1, §2: a run's caller is answered every tool its role file
// lists, under its condition, a story's agent its own tools, and the project
// token's caller all it had.
func TestMCPOverHTTPAnswersARunTheToolsItsRoleFileLists(t *testing.T) {
	t.Parallel()
	lab := newJudgedLab(t)
	lab.done("planner-S-0001", "item_new", map[string]any{"type": "story", "title": "A draft", "nature": "feature", "draft": true})
	if got := lab.call("planner-S-0001", "item_new", map[string]any{"type": "story", "title": "No draft", "nature": "feature"}); !strings.HasPrefix(got, "error: the planner cannot ") {
		t.Errorf("the planner made a story that is no draft: %s", got)
	}
	lab.done("planner-S-0001", "item_edit", map[string]any{"id": "S-0001", "title": "A thinner slice"})
	// the tool's own answer, not the guard's
	if got := lab.call("triager", "item_move", map[string]any{"id": "S-0001", "to": "backlog"}); !strings.Contains(got, "S-0001 is already backlog") {
		t.Errorf("the defined role's listed move did not reach the tool: %s", got)
	}
	for _, who := range []string{"planner-S-0001", "orchestrator", "analyzer", "curator", "triager", "assistant-c1", "agent-S-0001"} {
		lab.done(who, "inbox", map[string]any{})
		lab.done(who, "item_get", map[string]any{"id": "S-0001"})
	}
	for _, who := range []string{"orchestrator", "analyzer", "curator"} {
		lab.done(who, "thread_open", map[string]any{"on": "S-0001", "title": "From " + who, "text": "Is it?"})
	}
	if got := lab.call("merger", "activity_log", map[string]any{"text": "Merged S-0001."}); strings.Contains(got, "the merger cannot") {
		t.Errorf("the merger's listed tool did not reach the tool: %s", got)
	}
	lab.done("merger", "item_get", map[string]any{"id": "S-0001"})
	lab.done("agent-S-0001", "item_edit", map[string]any{"id": "S-0001", "title": "The slice"})
	lab.done("agent-S-0001", "thread_reply", map[string]any{"id": lab.thread, "text": "This one."})
	if got := lab.call("agent-S-0001", "shared_paths_edit", map[string]any{"add": []string{"x"}}); !strings.HasPrefix(got, "error: the story's agent cannot ") {
		t.Errorf("a story's agent changed the shared paths: %s", got)
	}
	lab.done("operator", "thread_resolve", map[string]any{"id": lab.thread})
}

// T-4875, ADR-0433, ADR-0413 §1: the delegate's run, known by its credential,
// gets over HTTP the answers flai guard gives in its session. It reads, logs,
// files and counts an issue, and makes a story of it that is a draft; every
// other write is refused in the guard's words and changes nothing; and with a
// delegate.md that does not parse it is answered the reads alone.
func TestMCPOverHTTPHoldsTheDelegateAsTheHookDoes(t *testing.T) {
	lab := newJudgedLab(t)
	who := roles.Delegate
	lab.done(who, "thread_get", map[string]any{"id": lab.thread})
	lab.done(who, "item_get", map[string]any{"id": "S-0001"})
	type made struct {
		ID    string `json:"id"`
		Count int    `json:"count"`
		Draft bool   `json:"draft"`
	}
	write := func(tool string, args map[string]any) made {
		t.Helper()
		var m made
		if err := json.Unmarshal([]byte(lab.done(who, tool, args)), &m); err != nil || m.ID == "" {
			t.Fatalf("%s: %+v, %v", tool, m, err)
		}
		return m
	}
	// with no delegate.md in the project, flai's baseline file holds it
	filed := write("issue_new", map[string]any{"title": "The same question comes back", "class": "efficiency", "note": "On " + lab.thread + "."})
	if bumped := write("issue_bump", map[string]any{"id": filed.ID, "note": "Again."}); bumped.Count != 2 {
		t.Errorf("issue_bump: %+v, want a count of 2", bumped)
	}
	story := write("issue_story", map[string]any{"id": filed.ID})
	if !story.Draft {
		t.Errorf("issue_story made %+v, want a draft", story)
	}
	if it, err := lab.repo.Get(story.ID); err != nil || !it.Draft || it.Status != guard.Backlog {
		t.Errorf("the story made of the issue is %+v, %v; want a draft in the backlog", it, err)
	}

	before := lab.wip()
	refused := []struct {
		tool string
		args map[string]any
	}{
		{"thread_open", map[string]any{"on": "S-0001", "title": "x", "text": "x"}},
		{"thread_reply", map[string]any{"id": lab.thread, "text": "Yes."}},
		{"thread_reply", map[string]any{"id": lab.thread, "text": "Yes.", "recommendation": true}},
		{"thread_resolve", map[string]any{"id": lab.thread}},
		{"item_new", map[string]any{"type": "story", "title": "x", "nature": "feature", "draft": true}},
		{"item_edit", map[string]any{"id": "S-0001", "title": "x"}},
		{"item_edit", map[string]any{"id": story.ID, "draft": false}},
		{"item_move", map[string]any{"id": "S-0001", "to": "ready"}},
		{"criteria_tick", map[string]any{"id": "S-0001", "tick": []int{1}}},
		{"accept", map[string]any{"story": "S-0001"}},
		{"queue_add", map[string]any{"story": "S-0001", "verified": "0123abc", "evidence": "x"}},
		{"release_publish", map[string]any{"reason": "x"}},
		{"subproject_edit", map[string]any{"op": "remove", "name": "x"}},
		{"shared_paths_edit", map[string]any{"add": []string{"x"}}},
		{"issue_close", map[string]any{"id": filed.ID, "reason": "x"}},
		{"issue_new", map[string]any{"title": "x", "class": "defect", "story": "S-0001", "commit": true}},
		{"issue_bump", map[string]any{"id": filed.ID, "story": "S-0001"}},
	}
	answers := make([]string, len(refused))
	for i, c := range refused {
		answers[i] = lab.call(who, c.tool, c.args)
		if !strings.HasPrefix(answers[i], "error: the role delegate cannot ") && c.tool != guard.SharedPathsEdit || !strings.Contains(answers[i], " cannot ") {
			t.Errorf("%s %v answered %q, want the guard's refusal", c.tool, c.args, answers[i])
		}
	}
	if after := lab.wip(); !maps.Equal(after, before) {
		t.Error("a refused call changed the project's work items or threads")
	}

	lab.write("design/workflows/roles/delegate.md", baselineDelegate(t))
	if got := lab.call(who, "activity_log", map[string]any{"kind": "delegate", "summary": "Read " + lab.thread + "."}); strings.Contains(got, " cannot ") {
		t.Errorf("activity_log did not reach the tool: %s", got)
	}
	lab.write("design/workflows/roles/delegate.md", "---\nname: [delegate\n---\n")
	lab.done(who, "item_get", map[string]any{"id": "S-0001"})
	for tool, args := range map[string]map[string]any{"activity_log": {"kind": "delegate", "summary": "x"}, "issue_bump": {"id": filed.ID}, "issue_story": {"id": filed.ID}, "thread_resolve": {"id": lab.thread}} {
		if got := lab.call(who, tool, args); !strings.HasPrefix(got, "error: the role delegate cannot ") || !strings.Contains(got, "delegate.md does not parse") || !strings.Contains(got, "run flai check") {
			t.Errorf("with its file not parsing, %s answered %q", tool, got)
		}
	}
	if err := os.Remove(filepath.Join(lab.root, "design", "workflows", "roles", "delegate.md")); err != nil {
		t.Fatal(err)
	}

	t.Setenv("FLAI_ROLE", guard.RoleDecide)
	t.Setenv("FLAI_AGENT", who)
	for i, c := range refused {
		_, said, code := runStdin(t, lab.root, hookedCall(t, "mcp__flai__"+c.tool, c.args, ""), "guard")
		if why := strings.TrimPrefix(answers[i], "error: "); code != 2 || !strings.Contains(said, why) {
			t.Errorf("%s %v: flai guard said %q (code %d), and the server %q", c.tool, c.args, said, code, why)
		}
	}
}

// ADR-0413 §1: a run's caller is judged on either revision of the protocol,
// with sessions and without, which the server answers by handlers of their
// own.
func TestMCPOverHTTPJudgesARunOnEitherRevision(t *testing.T) {
	t.Parallel()
	lab := newJudgedLab(t)
	for _, revision := range []string{"", "2025-11-25"} {
		cs, err := mcpHTTPClientAt(lab.ctx, lab.url, "flai-run-planner-S-0001", "orchestrator", revision)
		if err != nil {
			t.Fatalf("revision %q: %v", revision, err)
		}
		if got := mcpAnswer(lab.ctx, t, cs, mcp.CallToolParams{Name: "item_move", Arguments: map[string]any{"id": "S-0001", "to": "ready"}}); !strings.HasPrefix(got, "error: the planner cannot ") {
			t.Errorf("revision %q: item_move answered %q, want the guard's refusal", revision, got)
		}
		if got := mcpAnswer(lab.ctx, t, cs, mcp.CallToolParams{Name: "inbox", Arguments: map[string]any{}}); strings.HasPrefix(got, "error: ") {
			t.Errorf("revision %q: inbox: %s", revision, got)
		}
		_ = cs.Close()
	}
}

// ADR-0413 §2: a run whose agent the operator named with characters the
// server makes safe, or past the length it keeps, is found by that name and
// judged as itself.
func TestMCPOverHTTPJudgesARunWhoseNameIsMadeSafe(t *testing.T) {
	t.Parallel()
	lab := newJudgedLab(t)
	run := *lab.state.Stories["S-0001"]
	for _, name := range []string{"Claude Code-S-0001", strings.Repeat("long", 20) + "-S-0001"} {
		named := run
		named.Agent, named.MCPCredentialHash = name, mcphttp.CredentialHash("flai-run-"+name)
		lab.state.Stories["S-0001"] = &named
		lab.record()
		lab.done(name, "inbox", map[string]any{})
		if got := lab.call(name, "shared_paths_edit", map[string]any{"add": []string{"x"}}); !strings.HasPrefix(got, "error: the story's agent cannot ") {
			t.Errorf("%s: shared_paths_edit answered %q, want the guard's refusal", name, got)
		}
	}
}

// ADR-0413 §2: release_publish, which the assistant was served on the hook's
// word alone, is answered it only while publish_repos is on, or for the
// message the operator allowed it for, and is refused again at the next call
// once neither holds, in the session it opened before.
func TestMCPOverHTTPHoldsTheAssistantToWhatTheOperatorAllowed(t *testing.T) {
	t.Parallel()
	lab := newJudgedLab(t)
	const off = "roles.assistant.permissions.publish_repos"
	refused := func(when string, want bool) {
		t.Helper()
		got := lab.call("assistant-c1", "release_publish", map[string]any{"reason": "asked"})
		if strings.Contains(got, off) != want {
			t.Errorf("%s: refused for the permission %v, want %v: %s", when, !want, want, got)
		}
	}
	refused("with nothing on", true)
	lab.settings("roles:\n  assistant:\n    permissions:\n      publish_repos: true\n")
	refused("with publish_repos on", false)
	lab.settings("")
	refused("once it is off again", true)
	turn := *lab.state.Assistant["c1"]
	allowed := turn
	allowed.Allowed = []string{"publish_repos"}
	lab.state.Assistant["c1"] = &allowed
	lab.record()
	refused("allowed for the message", false)
	next := turn
	lab.state.Assistant["c1"] = &next
	lab.record()
	refused("on the next turn", true)
}

// ADR-0413 §9: a call the orchestrator is refused over HTTP is logged in its
// activity document with the permission that would allow it, as the hook's
// refusals are, and one its permission allows is answered.
func TestMCPOverHTTPLogsTheOrchestratorsRefusal(t *testing.T) {
	t.Parallel()
	lab := newJudgedLab(t)
	move := map[string]any{"id": "S-0001", "to": "ready"}
	if got := lab.call("orchestrator", "item_move", move); !strings.Contains(got, "promote_to_ready") {
		t.Fatalf("item_move to ready with the permission off: %s", got)
	}
	data, err := os.ReadFile(filepath.Join(lab.root, "wip", "agents", "orchestrator.md"))
	if err != nil || !strings.Contains(string(data), "item_move S-0001 ready") || !strings.Contains(string(data), "orchestration.permissions.promote_to_ready") {
		t.Errorf("the activity document does not hold the refusal: %v\n%s", err, data)
	}
	lab.settings("orchestration:\n  permissions:\n    promote_to_ready: true\n")
	a := &app{configPath: lab.cfg, errOut: &bytes.Buffer{}, log: slog.New(slog.DiscardHandler)}
	if why, err := a.mcpJudge(mainRootOf(lab.repo), "orchestrator")("item_move", json.RawMessage(`{"id":"S-0001","to":"ready"}`)); why != "" || err != nil {
		t.Errorf("item_move to ready with the permission on = %q, %v; want it allowed", why, err)
	}
}

// ADR-0413 §4: while a role's file does not parse, the project cannot be
// read, or the state does not name one running run for the caller, it is
// answered the reads and refused the rest, saying why, and each refusal is
// logged with why.
func TestMCPOverHTTPLeavesARunItCannotJudgeTheReads(t *testing.T) {
	t.Parallel()
	lab := newJudgedLab(t)
	lab.done("triager", "inbox", map[string]any{})
	lab.write("design/workflows/roles/triager.md", strings.Replace(triagerFile, "tools:", "tools: [", 1))
	if got := lab.call("triager", "inbox", map[string]any{}); !strings.HasPrefix(got, "error: ") || !strings.Contains(got, "triager.md") || !strings.Contains(got, "flai check") {
		t.Errorf("with its file not parsing, the role was answered: %s", got)
	}
	if said := lab.log.String(); !strings.Contains(said, "tool call refused") || !strings.Contains(said, "err=") || !strings.Contains(said, "triager.md") {
		t.Errorf("the log does not say why the role's file holds it to nothing: %s", said)
	}
	lab.done("triager", "item_get", map[string]any{"id": "S-0001"})
	lab.write("design/workflows/roles/triager.md", triagerFile)
	lab.done("triager", "inbox", map[string]any{})

	a := &app{configPath: lab.cfg, errOut: &bytes.Buffer{}, log: slog.New(slog.NewTextHandler(lab.log, nil))}
	root := mainRootOf(lab.repo)
	logged := func(when string, wants ...string) {
		t.Helper()
		said := lab.log.String()
		for _, want := range append(wants, "level=WARN", "tool call refused") {
			if !strings.Contains(said, want) {
				t.Errorf("%s: the log does not hold %q: %s", when, want, said)
			}
		}
		lab.log.Reset()
	}
	lab.log.Reset()
	if why, err := a.mcpJudge(root, "nobody")("item_edit", nil); err == nil || !strings.Contains(err.Error(), "0 running runs of nobody") {
		t.Errorf("a caller with no run = %q, %v; want an error", why, err)
	}
	logged("with no run", "agent=nobody", "tool=item_edit", "0 running runs")
	if _, err := a.mcpJudge(root, "nobody")("item_get", nil); err == nil || lab.log.Len() > 0 {
		t.Errorf("a read that is answered was logged as refused, %v: %s", err, lab.log)
	}
	twin := *lab.state.Curator
	twin.Role, twin.RoleName = "triage", "curator"
	lab.state.Roles["curator"] = map[string]*serve.AgentRun{"": &twin}
	lab.record()
	if why, err := a.mcpJudge(root, "curator")("inbox", nil); err == nil || !strings.Contains(err.Error(), "2 running runs of curator") {
		t.Errorf("a name two runs share = %q, %v; want an error", why, err)
	}
	logged("with two runs of the name", "agent=curator", "2 running runs")
	if why, err := a.mcpJudge(root, "triager")("item_edit", json.RawMessage(`["S-0001"]`)); err == nil || !strings.Contains(err.Error(), "arguments") {
		t.Errorf("arguments that are no object = %q, %v; want an error", why, err)
	}
	if strings.Contains(lab.log.String(), "S-0001") {
		t.Errorf("the log holds the arguments: %s", lab.log)
	}
	logged("with arguments that are no object", "agent=triager", "role=triage")
	lab.write("system-flow.yaml", "version: [\n")
	if why, err := a.mcpJudge(root, "triager")("inbox", nil); err == nil || !strings.Contains(err.Error(), "the project cannot be read") {
		t.Errorf("a project that cannot be read = %q, %v; want an error", why, err)
	}
	logged("with a project that cannot be read", "agent=triager", "role=triage", "tool=inbox")
}

// ADR-0413 §6: the guard names the variable flai serve hands a run its
// credential in, and flai guard reads whether its session holds one.
func TestTheGuardKnowsTheRunsCredentialByItsVariable(t *testing.T) {
	if guard.BearerEnv != serve.MCPTokenEnv {
		t.Fatalf("the guard names %s, flai serve %s", guard.BearerEnv, serve.MCPTokenEnv)
	}
	root := tempProject(t)
	in, _ := json.Marshal(map[string]any{"tool_name": "Bash", "tool_input": map[string]string{"command": "env | sort"}})
	t.Setenv("FLAI_ROLE", guard.RolePlan)
	for value, want := range map[string]int{"": 0, "flai-run-x": 2} {
		t.Setenv(serve.MCPTokenEnv, value)
		if _, errOut, code := runStdin(t, root, string(in), "guard"); code != want || strings.Contains(errOut, "flai-run-x") || (code == 2) != strings.Contains(errOut, "ADR-0413") {
			t.Errorf("with %s=%q: code %d, %s; want %d", serve.MCPTokenEnv, value, code, errOut, want)
		}
	}
}
