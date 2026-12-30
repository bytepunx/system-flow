package serve

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/conventions"
	"github.com/bytepunx/system-flow/flai/internal/roles"
)

// S-0874: agent.status's role state carries the indicator a role's file
// names, a copy of it, and null for a role whose file names none.
func TestRoleStatesCarryTheIndicator(t *testing.T) {
	in := &roles.Indicator{Hue: "blue", Icon: "brain", Label: "planning"}
	files := []roles.Role{
		{Name: "planner", Role: "plan", Path: "design/workflows/roles/planner.md", Action: "plan", Indicator: in},
		{Name: "curator", Role: "curate", Path: "design/workflows/roles/curator.md", Action: "curate"},
	}
	got := RoleStates(AgentState{}, files, nil)
	p := got["planner"]
	if p.Indicator == nil || *p.Indicator != *in {
		t.Fatalf("planner's indicator = %+v, want %+v", p.Indicator, in)
	}
	if p.Indicator == in {
		t.Error("the planner's indicator is the file's own; want a copy")
	}
	if c := got["curator"]; c.Indicator != nil {
		t.Errorf("curator's indicator = %+v, want none", c.Indicator)
	}
	for name, want := range map[string]string{"planner": `"indicator":{"hue":"blue","icon":"brain","label":"planning"}`, "curator": `"indicator":null`} {
		b, err := json.Marshal(got[name])
		if err != nil || !strings.Contains(string(b), want) {
			t.Errorf("%s reads %s, %v; want it to hold %s", name, b, err, want)
		}
	}
}

// ADR-0373 § 4: an assistant's turn is recorded under assistant, by its
// conversation, the newest turn alone, and is no story's run, nor the
// orchestrator's or the curator's; RunWithCredential finds it by its
// credential's hash (§ 5), and a copy of the state is a copy of its turns.
func TestAssistantTurnsAreKeptByConversation(t *testing.T) {
	turn := func(conversation, started, hash string) *AgentRun {
		return &AgentRun{Agent: "assistant-" + conversation, Role: conventions.RoleAssist, Conversation: conversation, Started: started, PID: 10, MCPCredentialHash: hash}
	}
	var s AgentState
	first, second, other := turn("c-1", "2026-12-12T10:00:00Z", "h1"), turn("c-1", "2026-12-12T10:05:00Z", "h2"), turn("c-2", "2026-12-12T10:01:00Z", "h3")
	for _, r := range []*AgentRun{first, other, second} {
		s.put(r)
	}
	if len(s.Assistant) != 2 || s.Assistant["c-1"] != second || s.Assistant["c-2"] != other {
		t.Fatalf("assistant = %+v, want each conversation's newest turn", s.Assistant)
	}
	if s.Stories != nil || s.Running != nil || s.Last != nil || s.Orchestrator != nil || s.Curator != nil || s.PastCurators != nil {
		t.Errorf("an assistant's turn was taken for another run: %+v", s)
	}
	if got := s.of(first); got != second {
		t.Errorf("of = %+v, want the conversation's newest turn", got)
	}
	if got := s.RunWithCredential("h2"); got != second {
		t.Errorf("RunWithCredential(h2) = %+v, want the newest turn", got)
	}
	if got := s.RunWithCredential("h1"); got != nil {
		t.Errorf("RunWithCredential(h1) = %+v, want none: a replaced turn binds no one", got)
	}
	c := s.clone()
	c.Assistant["c-1"].Why = "changed"
	if s.Assistant["c-1"].Why != "" {
		t.Error("the clone shares its assistant's turns with the original")
	}
	if first.slot() == other.slot() {
		t.Errorf("two conversations' turns share the slot %q", first.slot())
	}
	if first.same(&AgentRun{Agent: first.Agent, Role: first.Role, Conversation: "c-2", Started: first.Started, PID: first.PID}) {
		t.Error("turns of two conversations at one second with one pid are the same run")
	}
}

// ADR-0373: the assistant's role state lists its conversations' turns, the
// running one first.
func TestRoleStatesListTheAssistantsTurns(t *testing.T) {
	st := AgentState{Assistant: map[string]*AgentRun{
		"c-1": {Agent: "assistant-c-1", Role: conventions.RoleAssist, Conversation: "c-1", Started: "2026-12-12T10:00:00Z", PID: 10, Ended: "2026-12-12T10:01:00Z"},
		"c-2": {Agent: "assistant-c-2", Role: conventions.RoleAssist, Conversation: "c-2", Started: "2026-12-12T10:02:00Z", PID: 11},
	}}
	files := []roles.Role{{Name: "assistant", Role: conventions.RoleAssist, Path: "design/workflows/roles/assistant.md", Action: "assistant"}}
	got := RoleStates(st, files, func(string) bool { return true })["assistant"]
	if got.Run == nil || got.Run.Conversation != "c-2" || len(got.Running) != 1 || len(got.Runs) != 1 || got.Runs[0].Conversation != "c-1" {
		t.Errorf("assistant's role state = %+v, want c-2 running and c-1 ended", got)
	}
}

// S-0956: the assistant's role state lists every conversation's newest turn
// that ended, newest first, past the 20 another role keeps, so that the
// dashboard can page them.
func TestRoleStatesListEveryEndedAssistantTurn(t *testing.T) {
	st := AgentState{Assistant: map[string]*AgentRun{}, Roles: map[string]map[string]*AgentRun{"helper": {}}}
	const n = pastRuns + 5
	for i := range n {
		started := time.Date(2026, 12, 12, 10, i, 0, 0, time.UTC).Format(time.RFC3339)
		ended := time.Date(2026, 12, 12, 10, i, 30, 0, time.UTC).Format(time.RFC3339)
		id := fmt.Sprintf("c-%02d", i)
		st.Assistant[id] = &AgentRun{Agent: "assistant-" + id, Role: conventions.RoleAssist, Conversation: id, Started: started, Ended: ended, PID: 100 + i}
		st.Roles["helper"][fmt.Sprintf("S-%04d", i)] = &AgentRun{Agent: "helper", Role: "helper", Item: fmt.Sprintf("S-%04d", i), Started: started, Ended: ended, PID: 200 + i}
	}
	files := []roles.Role{
		{Name: "assistant", Role: conventions.RoleAssist, Path: "design/workflows/roles/assistant.md", Action: "assistant"},
		{Name: "helper", Role: "helper", Path: "design/workflows/roles/helper.md", Action: "helper"},
	}
	got := RoleStates(st, files, func(string) bool { return true })
	runs := got["assistant"].Runs
	if len(runs) != n {
		t.Fatalf("assistant's ended runs = %d, want all %d", len(runs), n)
	}
	if runs[0].Conversation != fmt.Sprintf("c-%02d", n-1) || runs[n-1].Conversation != "c-00" {
		t.Errorf("assistant's runs run from %s to %s, want newest first", runs[0].Conversation, runs[n-1].Conversation)
	}
	if h := len(got["helper"].Runs); h != pastRuns {
		t.Errorf("a defined role's ended runs = %d, want %d", h, pastRuns)
	}
}

// ADR-0413 § 2: a run's role is the one flai guard holds its session to, read
// from its record, whichever kind of run it is, and one recorded before the
// change allows nothing for its message.
func TestARunsGuardRoleIsReadFromItsRecord(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ name, record, want string }{
		{"a story's agent", `{"story":"S-0001","agent":"agent-S-0001"}`, ""},
		{"the planner", `{"story":"","item":"E-0001","agent":"planner-E-0001"}`, conventions.RolePlan},
		{"the orchestrator", `{"story":"","agent":"orchestrator"}`, conventions.RoleOrchestrate},
		{"the analyzer", `{"story":"","agent":"analyzer","focus":"all"}`, conventions.RoleAnalyze},
		{"the curator", `{"story":"","agent":"curator","role":"curate"}`, conventions.RoleCurate},
		{"the assistant", `{"story":"","agent":"assistant-c-1","role":"assist","conversation":"c-1"}`, conventions.RoleAssist},
		{"the merger", `{"story":"","agent":"merger","role":"merge","role_name":"merger","merge":"S-0001"}`, conventions.RoleMerge},
		{"a defined role on an item", `{"story":"","item":"S-0001","agent":"triager-S-0001","role":"triage","role_name":"triager"}`, "triage"},
	} {
		var r AgentRun
		if err := json.Unmarshal([]byte(c.record), &r); err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if got := r.GuardRole(); got != c.want {
			t.Errorf("%s: GuardRole = %q, want %q", c.name, got, c.want)
		}
		if len(r.Allowed) != 0 {
			t.Errorf("%s: a record with no allowed allows %v", c.name, r.Allowed)
		}
	}
}

// ADR-0413 § 4: RunsOf finds a caller's runs by its agent's name among the
// newest of each kind that hold a credential, as the HTTP MCP server makes the
// name safe, and never a past run.
func TestRunsOfFindsTheCurrentRunsOfAnAgent(t *testing.T) {
	t.Parallel()
	var s AgentState
	past := &AgentRun{Item: "E-0001", Agent: "planner-E-0001", Started: "2026-12-12T10:00:00Z", MCPCredentialHash: "h1"}
	now := &AgentRun{Item: "E-0001", Agent: "planner-E-0001", Started: "2026-12-12T10:05:00Z", MCPCredentialHash: "h2"}
	role := &AgentRun{Agent: "triager", Role: "triage", RoleName: "triager", Started: "2026-12-12T10:05:00Z", MCPCredentialHash: "h3"}
	stdio := &AgentRun{Story: "S-0001", Agent: "agent-S-0001", Started: "2026-12-12T10:05:00Z"}
	spaced := &AgentRun{Story: "S-0002", Agent: "Claude Code-S-0002", Started: "2026-12-12T10:05:00Z", MCPCredentialHash: "h4"}
	for _, r := range []*AgentRun{past, now, role, stdio, spaced} {
		s.put(r)
	}
	if got := s.RunsOf("planner-E-0001"); len(got) != 1 || got[0] != now {
		t.Errorf("RunsOf(planner-E-0001) = %+v, want its newest run alone", got)
	}
	if got := s.RunsOf("triager"); len(got) != 1 || got[0] != role {
		t.Errorf("RunsOf(triager) = %+v, want the defined role's run", got)
	}
	if got := s.RunsOf("Claude-Code-S-0002"); len(got) != 1 || got[0] != spaced {
		t.Errorf("RunsOf(Claude-Code-S-0002) = %+v, want the run whose agent's name is made safe so", got)
	}
	for _, none := range []string{"agent-S-0001", "orchestrator", ""} {
		if got := s.RunsOf(none); len(got) != 0 {
			t.Errorf("RunsOf(%q) = %+v, want none", none, got)
		}
	}
}
