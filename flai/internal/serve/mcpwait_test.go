package serve

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/actions"
	"github.com/bytepunx/system-flow/flai/internal/harness"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
)

// mcpWaitLab is a lab whose story agents run on mcpAsking, an adapter whose
// agent reaches flai's MCP server over HTTP, with the project's server not
// running yet, as in the seconds after flai host restarts flai serve
// (I-0476), and a launcher that waits for it for bound, looking every few
// milliseconds.
func mcpWaitLab(t *testing.T, bound time.Duration) *agentLab {
	t.Helper()
	harness.Adapters[mcpAskingHarness] = mcpAsking{harness.Adapters[harness.ClaudeCode]}
	t.Cleanup(func() { delete(harness.Adapters, mcpAskingHarness) })
	lab := providerLab(t)
	lab.cfg.Harnesses[mcpAskingHarness] = harness.Host{Program: lab.stub}
	if err := os.MkdirAll(filepath.Join(lab.root, ".flai-cache"), 0o700); err != nil {
		t.Fatal(err)
	}
	lab.l.mcpBound, lab.l.mcpPoll = bound, 10*time.Millisecond
	return lab
}

// mcpUp writes the project's HTTP MCP server's state as flai mcp http does
// once it listens: this process's pid, its URL, and the time now.
func (lab *agentLab) mcpUp() {
	lab.t.Helper()
	cache := filepath.Join(lab.root, ".flai-cache")
	state := fmt.Sprintf(`{"pid": %d, "url": "http://127.0.0.1:4299/mcp", "addrs": ["127.0.0.1:4299"], "updated": %q}`, os.Getpid(), time.Now().UTC().Format(time.RFC3339))
	if err := os.WriteFile(filepath.Join(cache, MCPStateFile), []byte(state), 0o600); err != nil {
		lab.t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cache, MCPTokenFile), []byte("mcp-token-sentinel-I0476\n"), 0o600); err != nil {
		lab.t.Fatal(err)
	}
}

// heldForMCP makes a story on mcpAsking, has the lab's launcher look, and
// says the story's start is held for the server, as waiting: no process, no
// failure, and its run recorded mcp_held.
func heldForMCP(ctx context.Context, lab *agentLab, title string) string {
	lab.t.Helper()
	id := lab.readyOn(title, &manifest.Agent{Harness: mcpAskingHarness})
	lab.l.look(ctx, false)
	held := lab.run(id)
	if !held.mcpHeld() || !held.startHeld() || held.PID != 0 || held.Outcome != "" || held.Error != "" || !strings.Contains(held.Why, "HTTP MCP server") {
		lab.t.Fatalf("the start is not held for the server: %+v", held)
	}
	record, err := os.ReadFile(lab.o.Dir.agents())
	if err != nil || !strings.Contains(string(record), `"mcp_held": true`) {
		lab.t.Errorf("serve/agents.json does not record the run as mcp_held (%v):\n%s", err, record)
	}
	if n := lab.logged("agent start waits for the project's HTTP MCP server"); n != 1 {
		lab.t.Errorf("the hold was logged %d times, want once:\n%s", n, lab.logText())
	}
	return id
}

// I-0476: a story's agent's start whose harness reaches flai's MCP server
// over HTTP, made while the project's server is not running yet, is held
// for it rather than failed: its run reads as waiting and holds its place,
// a look meanwhile starts nothing again, and once the server's state says
// it runs the start goes on, with no failed run recorded.
func TestAStartWaitsForTheProjectsMCPServerToComeUp(t *testing.T) {
	lab := mcpWaitLab(t, 30*time.Second)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	id := heldForMCP(ctx, lab, "Started in the seconds after a restart")
	held := *lab.run(id)

	if a := Activity(ctx, lab.root, lab.state(), false)[id]; a.State != ActivityWaiting || !strings.Contains(a.Why, "HTTP MCP server") {
		t.Errorf("the activity of a start held for the server: %+v", a)
	}
	lab.l.look(ctx, false)
	if again := lab.run(id); again.Started != held.Started || !again.mcpHeld() {
		t.Fatalf("a look while it waits made the start again: %+v", again)
	}
	if n := lab.logged("agent start waits for the project's HTTP MCP server"); n != 1 {
		t.Errorf("a look while it waits held it again: logged %d times", n)
	}

	lab.hold() // the agent keeps running until the lab settles
	lab.mcpUp()
	waitFor(t, "the held start went on", func() bool { r := lab.run(id); return r != nil && r.PID != 0 })
	r := lab.run(id)
	if r.Error != "" || r.MCPHeld || r.Outcome == OutcomeFailed || r.MCPCredentialHash == "" {
		t.Errorf("the start that went on: %+v", r)
	}
	waitFor(t, "the agent was handed the server", func() bool {
		got, _ := os.ReadFile(filepath.Join(lab.outDir, id+".txt"))
		return strings.Contains(string(got), "mcp: http://127.0.0.1:4299/mcp flai-run-")
	})
	for _, e := range lab.entries() {
		if e.Outcome == "failed" {
			t.Errorf("a failed start was journalled: %+v", e)
		}
	}
	if n := lab.logged("agent could not be started"); n != 0 {
		t.Errorf("a failed start was logged:\n%s", lab.logText())
	}
}

// I-0476: a start held for the project's HTTP MCP server that does not come
// up within the wait's bound fails, made again once, with the words it
// failed with at once before I-0476, through a start's usual failure: its
// run, which records Start the MCP server and Restart the agent (S-1072),
// journal entry, and log line; it asks for no second wait.
func TestAStartWhoseMCPServerNeverComesFailsPastTheBound(t *testing.T) {
	lab := mcpWaitLab(t, 200*time.Millisecond)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	id := heldForMCP(ctx, lab, "Started while the server never comes")

	waitFor(t, "the held start failed", func() bool { r := lab.run(id); return r != nil && r.Outcome == OutcomeFailed })
	r := lab.run(id)
	want := "harness " + mcpAskingHarness + " reaches flai's MCP server over HTTP, and the project's is not running: flai host starts it for every project flai serve serves, and **Start the MCP server** starts it now; start the agent again once it runs"
	if r.Error != want || r.Why != "could not be started: "+want || r.PID != 0 || r.MCPHeld {
		t.Errorf("the start past the bound: %+v\nwant the error %q", r, want)
	}
	if got, want := lab.recordedRun(id).Actions, []actions.Action{actions.StartMCP(), actions.RestartAgent(id)}; !reflect.DeepEqual(got, want) {
		t.Errorf("the run past the bound records the actions %+v, want %+v", got, want)
	}
	// startFailed records the run before it journals it (I-0509).
	waitFor(t, "the failed start was journalled", func() bool {
		for _, e := range lab.entries() {
			if e.Outcome == "failed" {
				return true
			}
		}
		return false
	})
	failed := 0
	for _, e := range lab.entries() {
		if e.Outcome == "failed" {
			failed++
			if !strings.Contains(e.Detail, want) {
				t.Errorf("the failure journalled does not say why: %+v", e)
			}
		}
	}
	if failed != 1 {
		t.Errorf("journalled %d failed starts, want 1: %+v", failed, lab.entries())
	}
	if n := lab.logged("agent start waits for the project's HTTP MCP server"); n != 1 {
		t.Errorf("the start made again waited anew: the hold was logged %d times", n)
	}
	lab.l.look(ctx, false)
	if again := lab.run(id); again.Started != r.Started || again.Outcome != OutcomeFailed {
		t.Errorf("a look after the failure started it again: %+v", again)
	}
}

// I-0476: outside flai serve's run, with no wait for the server, such a
// start is refused at once, as before; and a run recorded as held for the
// server that no start in this flai serve holds, as after a restart while
// it waited, fails at the next look, saying to start the agent again: a
// story's with Restart the agent recorded on it, which its next start's run
// does not carry, and a strategic agent's with no action (S-1072, I-0563).
func TestAStartHeldForTheMCPServerOutsideAHold(t *testing.T) {
	lab := mcpWaitLab(t, 0)
	ctx := context.Background()
	id := lab.readyOn("Refused at once", &manifest.Agent{Harness: mcpAskingHarness})
	lab.l.look(ctx, false)
	if r := lab.run(id); r == nil || r.Outcome != OutcomeFailed || r.MCPHeld || !strings.Contains(r.Error, "**Start the MCP server**") || strings.Contains(r.Error, "flai mcp start") {
		t.Fatalf("a start with no wait was not refused at once: %+v", r)
	}

	orphan := lab.readyOn("Held by a flai serve that stopped", &manifest.Agent{Harness: mcpAskingHarness})
	started := time.Now().UTC().Format(time.RFC3339)
	lab.o.Dir.updateAgent(lab.root, func(s *AgentState) {
		s.put(&AgentRun{Story: orphan, Agent: "builder-" + orphan, Started: started, Harness: mcpAskingHarness, MCPHeld: true})
		s.put(&AgentRun{Item: orphan, Agent: "planner-" + orphan, Started: started, Harness: mcpAskingHarness, MCPHeld: true})
	})
	lab.l.look(ctx, false)
	r := lab.run(orphan)
	if r == nil || r.Outcome != OutcomeFailed || r.MCPHeld || r.Started != started || !strings.Contains(r.Error, "HTTP MCP server") || !strings.Contains(r.Error, "Retry on "+orphan+"'s page restarts it") {
		t.Errorf("an orphaned held run: %+v", r)
	}
	if got, want := lab.recordedRun(orphan).Actions, []actions.Action{actions.RestartAgent(orphan)}; !reflect.DeepEqual(got, want) {
		t.Errorf("an orphaned held run records the actions %+v, want %+v", got, want)
	}
	if p := lab.state().Plans[orphan]; p == nil || p.Outcome != OutcomeFailed || p.MCPHeld || p.Actions != nil {
		t.Errorf("a planner's orphaned held run: %+v, want it failed with no action", p)
	}

	lab.hold() // the agent keeps running until the lab settles
	lab.mcpUp()
	if !lab.l.start(ctx, lab.cfg, readyStory{ID: orphan, Agent: &manifest.Agent{Harness: mcpAskingHarness}}) {
		t.Fatalf("the start made again with the server up failed: %+v", lab.run(orphan))
	}
	if again := lab.recordedRun(orphan); again.PID == 0 || again.Error != "" || again.Actions != nil {
		t.Errorf("the run of the start made again: %+v, want it started with no action", again)
	}
}

// S-1056, ADR-0402 (B41): a start that waits for the project's HTTP MCP
// server, held or refused at once, carries Start the MCP server
// (host.process, mcp, start), then, for a story's agent, Start its agent
// (agent.start, the story), and names no command to type; the refusal of a
// start that does not wait carries them too, but is no wait to hold on.
// A strategic agent's start, with no story, carries Start the MCP server
// alone.
func TestTheMCPWaitCarriesStartTheMCPServerThenStartItsAgent(t *testing.T) {
	lab := mcpWaitLab(t, 0)
	adapter := harness.Adapters[mcpAskingHarness]
	const story = "S-0001"
	mcp := map[string]any{"process": "mcp", "action": "start"}
	carries := func(t *testing.T, err error, want ...map[string]any) {
		t.Helper()
		var carried interface{ Actions() []actions.Action }
		if !errors.As(err, &carried) {
			t.Fatalf("%v carries no actions", err)
		}
		acts := carried.Actions()
		var got []string
		for _, a := range acts {
			got = append(got, a.Method)
		}
		methods := []string{"host.process", "agent.start"}[:len(want)]
		if !reflect.DeepEqual(got, methods) {
			t.Fatalf("%v carries %v, want %v", err, got, methods)
		}
		for i, a := range acts {
			if !reflect.DeepEqual(a.Params, want[i]) {
				t.Errorf("action %d (%s) has params %v, want %v", i, a.Method, a.Params, want[i])
			}
		}
		if strings.Contains(err.Error(), "flai mcp start") {
			t.Errorf("the refusal still names flai mcp start: %v", err)
		}
	}

	_, _, err := mcpEnv(adapter, mcpAskingHarness, lab.root, &AgentRun{Story: story}, time.Now, false)
	var w *mcpWait
	if !errors.As(err, &w) {
		t.Fatalf("mcpEnv = %v, want an *mcpWait", err)
	}
	carries(t, err, mcp, map[string]any{"id": story})
	refused := w.refusal()
	carries(t, refused, mcp, map[string]any{"id": story})
	if refused.Error() != w.Error() {
		t.Errorf("the refusal says %q, want the wait's words %q", refused, w)
	}
	if sw := startWait(nil); errors.As(refused, &sw) {
		t.Errorf("the refusal of a start that does not wait is a wait: %v", refused)
	}

	_, _, err = mcpEnv(adapter, mcpAskingHarness, lab.root, &AgentRun{Item: "E-0001"}, time.Now, true)
	carries(t, err, mcp)
}
