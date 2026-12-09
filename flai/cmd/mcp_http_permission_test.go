//go:build !windows

package cmd

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/bytepunx/system-flow/flai/internal/mcphttp"
	"github.com/bytepunx/system-flow/flai/internal/serve"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// ADR-0243: the server over HTTP reads the auto-approve host action as flai
// mcp over stdio does, and narrows it to the agent flai serve records as
// running for the story: by its name, for that story, in that project, while
// the process it started is the one alive.
func TestMCPOverHTTPAutoApprovesOnlyTheAgentFlaiServeRunsForTheStory(t *testing.T) {
	t.Parallel()
	cfg := filepath.Join(t.TempDir(), "cfg.json")
	a := &app{configPath: cfg, out: &bytes.Buffer{}, errOut: &bytes.Buffer{}}
	if a.mcpServedAgent("/p", "agent-S-0001", "S-0001") {
		t.Error("with no state flai serve wrote, no agent is flai serve's")
	}
	opt := a.mcpHTTPOptions(nil, "agent-S-0001", nil, "")
	if opt.AutoApprove == nil || opt.ServedAgent == nil {
		t.Fatal("over HTTP the server reads the auto-approve host action and narrows it to the agents flai serve started")
	}

	agent := exec.Command("sleep", "30")
	serve.Detach(agent) // the leader of its own session, as flai serve starts an agent
	if err := agent.Start(); err != nil {
		t.Fatal(err)
	}
	waited := make(chan struct{})
	go func() { _ = agent.Wait(); close(waited) }()
	t.Cleanup(func() { _ = agent.Process.Kill(); <-waited })
	now := time.Now().UTC().Format(time.RFC3339)
	pid := agent.Process.Pid
	state := map[string]serve.AgentState{"/p": {Stories: map[string]*serve.AgentRun{
		"S-0001": {Story: "S-0001", Agent: "agent-S-0001", PID: pid, Started: now},
		"S-0002": {Story: "S-0002", Agent: "agent-S-0002", PID: pid, Started: now, Ended: now},
		"S-0003": {Story: "S-0003", Agent: "agent-S-0003", Started: now, Error: "no harness"},
	}}}
	dir := serve.DirFor(cfg)
	if err := os.MkdirAll(string(dir), 0o700); err != nil {
		t.Fatal(err)
	}
	data, _ := json.Marshal(state)
	if err := os.WriteFile(filepath.Join(string(dir), "agents.json"), data, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		why                string
		root, agent, story string
		want               bool
	}{
		{"the agent flai serve runs for the story", "/p", "agent-S-0001", "S-0001", true},
		{"another name, claimed by any holder of the token", "/p", "claude", "S-0001", false},
		{"the agent of another story", "/p", "agent-S-0001", "S-0002", false},
		{"a run that ended", "/p", "agent-S-0002", "S-0002", false},
		{"a run that could not be started", "/p", "agent-S-0003", "S-0003", false},
		{"another project", "/q", "agent-S-0001", "S-0001", false},
	} {
		if got := a.mcpServedAgent(c.root, c.agent, c.story); got != c.want {
			t.Errorf("%s: flai serve's is %v, want %v", c.why, got, c.want)
		}
	}
	_ = agent.Process.Kill()
	<-waited
	if a.mcpServedAgent("/p", "agent-S-0001", "S-0001") {
		t.Error("once the process flai serve started has gone, its name is no longer flai serve's agent")
	}
}

// I-0416, ADR-0348: under auto-approve, the server over HTTP allowed a
// protected write at once to any holder of the project's token that named
// the story's running agent in X-Flai-Agent. Now it allows it at once only to
// the caller presenting the credential flai serve made for the story's run,
// whatever name it claims, and asks the project token's caller on a thread,
// whatever name it claims.
func TestMCPOverHTTPAutoApprovesOnlyTheStorysRunsCredential(t *testing.T) {
	t.Parallel()
	pid, _ := standInRun(t)
	root := moveProject(t)
	for _, args := range [][]string{{"move", "S-0001", "ready"}, {"move", "S-0001", "in-progress"}, {"serve", "enable", "auto-approve"}} {
		if _, errOut, code := runIn(t, root, args...); code != 0 {
			t.Fatalf("flai %v: %s", args, errOut)
		}
	}
	repo, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	cfg := configOf(t)
	a := &app{configPath: cfg, out: &bytes.Buffer{}, errOut: &bytes.Buffer{}, cwd: root, log: slog.New(slog.DiscardHandler)}
	const credential = "flai-run-story"
	now := time.Now().UTC().Format(time.RFC3339)
	writeServeAgents(t, cfg, map[string]serve.AgentState{mainRootOf(repo): {Stories: map[string]*serve.AgentRun{
		"S-0001": {Story: "S-0001", Agent: "agent-S-0001", PID: pid, Started: now, MCPCredentialHash: mcphttp.CredentialHash(credential)},
	}}})
	// closed, so that a write asked on a thread is refused at once, naming
	// it, rather than held for the operator's answer
	closing := make(chan struct{})
	close(closing)
	srv := httptest.NewServer(a.mcpHTTPHandler(repo, "token", closing, "", 0, 0, nil))
	defer srv.Close()
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	write := mcp.CallToolParams{Name: "permission_prompt", Arguments: map[string]any{"tool_name": "Write", "input": map[string]any{"file_path": filepath.Join(repo.WorktreePath("S-0001"), ".claude", "settings.json"), "content": "{}"}}}
	asks := func(bearer, agent string) (string, []*threads.Thread) {
		t.Helper()
		cs, err := mcpHTTPClient(ctx, srv.URL, bearer, agent)
		if err != nil {
			t.Fatalf("connect as %s: %v", agent, err)
		}
		defer func() { _ = cs.Close() }()
		got := mcpAnswer(ctx, t, cs, write)
		all, err := threads.List(repo)
		if err != nil {
			t.Fatal(err)
		}
		return got, all
	}

	if got, all := asks(credential, "claude"); !strings.Contains(got, `"behavior":"allow"`) || len(all) != 0 {
		t.Errorf("the story's run's credential is not allowed the write at once: %s, %d threads", got, len(all))
	}
	got, all := asks("token", "agent-S-0001")
	if len(all) != 1 || !all[0].Open() {
		t.Fatalf("the project token's caller naming the story's agent is not asked on a thread: %s, %+v", got, all)
	}
	if !strings.Contains(got, `"behavior":"deny"`) || !strings.Contains(got, "No answer on "+all[0].ID+" yet") {
		t.Errorf("the project token's caller naming the story's agent is not refused naming the thread it was asked on: %s", got)
	}
}
