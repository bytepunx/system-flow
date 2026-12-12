package usage

import (
	"slices"
	"testing"
)

// startCall is a tool_use block of the tool name, Agent or Task, that starts
// sub-agent id of type kind; with no kind its input names no subagent_type.
func startCall(id, name, kind string) string {
	input := `{"description":"x","prompt":"y"`
	if kind != "" {
		input += `,"subagent_type":"` + kind + `"`
	}
	return toolUse(id, name, input+`}`)
}

// S-0958, ADR-0370: a story's sub-agent runs are counted per type, each with
// the calls of its runs' sub-agents, every message once, their share of the
// session's reported cost by weight, those no result covered estimated, and
// the time of its newest run. A Task call that names no type is a
// general-purpose run; a sub-agent whose run was not seen is no type's.
func TestSubagentRunsAreCountedPerTypeWithTheirCallsAndCost(t *testing.T) {
	first := writeLog(t, "a.log",
		opusCall("a1", "2026-12-12T10:00:00Z", 1000, "", "", startCall("toolu_E1", "Agent", "explorer")),
		user("s", "2026-12-12T10:00:30Z"),
		opusCall("e1", "2026-12-12T10:01:00Z", 2000, "toolu_E1", "x", ""),
		opusCall("e1", "2026-12-12T10:01:01Z", 2000, "toolu_E1", "x", ""),
		opusCall("e2", "2026-12-12T10:02:00Z", 1000, "toolu_E1", "x", ""),
		// one message starts a verifier and an explorer, a block a line
		opusCall("a2", "2026-12-12T10:05:00Z", 1000, "", "", startCall("toolu_V1", "Agent", "verifier")),
		opusCall("a2", "2026-12-12T10:05:00Z", 1000, "", "", startCall("toolu_E2", "Agent", "explorer")),
		opusCall("v1", "2026-12-12T10:06:00Z", 3000, "toolu_V1", "x", ""),
		opusCall("x1", "2026-12-12T10:07:00Z", 500, "toolu_E2", "x", ""),
		opusCall("a3", "2026-12-12T10:10:00Z", 500, "", "", startCall("toolu_G", "Task", "")),
		opusCall("g1", "2026-12-12T10:11:00Z", 1000, "toolu_G", "x", ""),
		opusCall("d1", "2026-12-12T10:12:00Z", 1000, "toolu_D", "unseen", ""),
		result(11000))
	// after the result: an explorer's call no result covers
	second := writeLog(t, "b.log", opusCall("x2", "2026-12-12T11:00:00Z", 700, "toolu_E2", "x", ""))
	rec, err := Read(ClaudeCode(), first, second)
	if err != nil {
		t.Fatal(err)
	}
	u := rec.Total(nil)
	if u == nil {
		t.Fatal("total = nil")
	}
	// of 11.0 for 11000 read: explorer e1, e2, x1, and x2 at the result's
	// rate, 11 dollars for 12100 tokens, 3.5 + 0.6364; verifier v1;
	// general-purpose g1
	want := []Subagent{
		{Type: "explorer", Runs: 2, Calls: 4, Cost: 4.1364, Last: "2026-12-12T10:05:00Z"},
		{Type: "general-purpose", Runs: 1, Calls: 1, Cost: 1, Last: "2026-12-12T10:10:00Z"},
		{Type: "verifier", Runs: 1, Calls: 1, Cost: 3, Last: "2026-12-12T10:05:00Z"},
	}
	if !slices.Equal(u.Subagents, want) {
		t.Fatalf("subagents = %+v, want %+v", u.Subagents, want)
	}
	tasks := rec.Tasks(map[string][]Span{"T-0001": {span("2026-12-12T09:00:00Z", "2026-12-12T12:00:00Z")}}, nil)
	if len(tasks) != 1 || tasks["T-0001"].Subagents != nil {
		t.Errorf("tasks = %+v, want T-0001 with no sub-agent runs", tasks)
	}
	for i, run := range rec.RunTotals(nil) {
		if run.Subagents != nil {
			t.Errorf("run %d = %+v, want no sub-agent runs", i, run.Subagents)
		}
	}
}

// A story whose agents started no sub-agent has no sub-agent runs.
func TestAStoryWithNoAgentCallsHasNoSubagentRuns(t *testing.T) {
	rec, err := Read(ClaudeCode(), writeLog(t, "a.log", run1...))
	if err != nil {
		t.Fatal(err)
	}
	if u := rec.Total(nil); u == nil || u.Subagents != nil {
		t.Errorf("total = %+v, want usage with no sub-agent runs", u)
	}
}

// An epic's sub-agent runs are its stories' summed type by type: runs,
// calls, and cost added, last the newest, in order of type.
func TestSubagentRunsAreComparedClonedAndSummedByType(t *testing.T) {
	a := agents(60, Model{Model: opus, Input: 1, Cost: 1})
	a.Subagents = []Subagent{
		{Type: "verifier", Runs: 1, Calls: 2, Cost: 0.25, Last: "2026-12-10T09:00:00Z"},
		{Type: "explorer", Runs: 2, Calls: 5, Cost: 0.5, Last: "2026-12-11T09:00:00Z"},
	}
	b := agents(60, Model{Model: opus, Input: 1, Cost: 1})
	b.Subagents = []Subagent{{Type: "explorer", Runs: 1, Calls: 3, Cost: 0.125, Last: "2026-12-10T10:00:00Z"}}
	sum := Sum(a, b, agents(60, Model{Model: opus, Input: 1, Cost: 1}))
	want := []Subagent{
		{Type: "explorer", Runs: 3, Calls: 8, Cost: 0.625, Last: "2026-12-11T09:00:00Z"},
		{Type: "verifier", Runs: 1, Calls: 2, Cost: 0.25, Last: "2026-12-10T09:00:00Z"},
	}
	if sum == nil || !slices.Equal(sum.Subagents, want) {
		t.Fatalf("sum = %+v, want %+v", sum, want)
	}
	if b.Subagents[0].Runs != 1 {
		t.Errorf("summing changed a part: %+v", b.Subagents)
	}
	c := sum.Clone()
	if !Same(c, sum) {
		t.Errorf("a clone is not the same as its usage")
	}
	c.Subagents[0].Runs++
	if sum.Subagents[0].Runs != 3 || Same(c, sum) {
		t.Errorf("clone shares its sub-agent runs, or Same leaves them out: %+v", sum.Subagents)
	}
	for _, share := range sum.Split(2) {
		if share.Subagents != nil {
			t.Errorf("a share = %+v, want no sub-agent runs", share.Subagents)
		}
	}
}
