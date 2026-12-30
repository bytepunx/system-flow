package mcpserver

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// judging is a Judge that keeps the calls it was asked about and answers why
// and err for the tools in refuses, or for every tool when it is nil.
type judging struct {
	mu      sync.Mutex
	asked   []string
	why     string
	err     error
	refuses []string
}

func (j *judging) judge(tool string, args json.RawMessage) (string, error) {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.asked = append(j.asked, tool+" "+string(args))
	if j.refuses != nil && !slices.Contains(j.refuses, tool) {
		return "", nil
	}
	return j.why, j.err
}

// ADR-0413 § 1: a call the Judge refuses is answered with the refusal as a
// tool error and its tool never runs, one it allows is answered as before,
// and the Judge is given the tool's name and its arguments.
func TestAJudgedCallRunsOnlyWhenItIsAllowed(t *testing.T) {
	t.Parallel()
	j := &judging{why: "the role planner cannot move S-0001 to ready", refuses: []string{"item_move"}}
	f := setupWith(t, func(o *Options) { o.Judge = j.judge })
	before, err := f.repo.Get(f.story.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, failed := f.call(t, "item_move", map[string]any{"id": f.story.ID, "to": "cancelled"}); failed != j.why {
		t.Errorf("the refused call answered %q, want the refusal %q", failed, j.why)
	}
	after, err := f.repo.Get(f.story.ID)
	if err != nil {
		t.Fatal(err)
	}
	if after.Status != before.Status {
		t.Errorf("the refused call moved the story from %s to %s", before.Status, after.Status)
	}
	if out, failed := f.call(t, "item_get", map[string]any{"id": f.story.ID}); failed != "" || len(out) == 0 {
		t.Errorf("the allowed call answered %v, %q", out, failed)
	}
	if len(j.asked) != 2 || !strings.HasPrefix(j.asked[0], "item_move {") || !strings.Contains(j.asked[0], `"to":"cancelled"`) || !strings.HasPrefix(j.asked[1], "item_get {") {
		t.Errorf("the judge was asked %q, want each call with its arguments", j.asked)
	}
}

// ADR-0413 § 4: while the Judge cannot tell, the caller keeps the reads every
// sub-agent has and is refused every other tool, saying why.
func TestACallThatCannotBeJudgedKeepsTheReads(t *testing.T) {
	t.Parallel()
	j := &judging{err: errors.New("no live run is recorded for planner-E-0001")}
	f := setupWith(t, func(o *Options) { o.Judge = j.judge })
	for _, tool := range []string{"board", "item_get"} {
		if _, failed := f.call(t, tool, map[string]any{"id": f.story.ID}); strings.Contains(failed, "ADR-0413") {
			t.Errorf("the read %s was refused: %s", tool, failed)
		}
	}
	for tool, args := range map[string]map[string]any{"item_move": {"id": f.story.ID, "to": "cancelled"}, "inbox": {}, "release_publish": {}} {
		if _, failed := f.call(t, tool, args); !strings.Contains(failed, tool+" is refused") || !strings.Contains(failed, j.err.Error()) {
			t.Errorf("%s answered %q, want it refused with why it could not be judged", tool, failed)
		}
	}
}

// ADR-0413 § 3: permission_prompt, which the harness calls and no role file
// lists, and a method that calls no tool pass a Judge that refuses all.
func TestWhatIsNotTheAgentsCallIsNotJudged(t *testing.T) {
	t.Parallel()
	j := &judging{why: "refused"}
	f := setupWith(t, func(o *Options) { o.Judge = j.judge })
	tools, err := f.cs.ListTools(context.Background(), nil)
	if err != nil || len(tools.Tools) == 0 {
		t.Errorf("tools/list = %+v, %v; want the tools", tools, err)
	}
	res, err := f.cs.CallTool(context.Background(), &mcp.CallToolParams{Name: "permission_prompt", Arguments: map[string]any{"tool_name": "Write", "input": map[string]any{"file_path": "/elsewhere/a.txt"}}})
	if err != nil || len(res.Content) == 0 {
		t.Fatalf("permission_prompt = %+v, %v", res, err)
	}
	if text, ok := res.Content[0].(*mcp.TextContent); !ok || text.Text == "refused" {
		t.Errorf("permission_prompt was judged: %+v", res.Content[0])
	}
	if len(j.asked) != 0 {
		t.Errorf("the judge was asked %q, want nothing", j.asked)
	}
}

// ADR-0413 § 1: a call whose tool the server cannot read is refused rather
// than passed on, and with no Judge every call passes.
func TestACallWithNoToolToReadIsRefused(t *testing.T) {
	t.Parallel()
	ran := 0
	next := func(context.Context, string, mcp.Request) (mcp.Result, error) {
		ran++
		return &mcp.CallToolResult{}, nil
	}
	unread := &mcp.ServerRequest[*mcp.ListToolsParams]{Params: &mcp.ListToolsParams{}}
	res, err := judged((&judging{}).judge)(next)(context.Background(), toolsCall, unread)
	if r, ok := res.(*mcp.CallToolResult); err != nil || !ok || !r.IsError || ran != 0 {
		t.Errorf("an unread call = %+v, %v, ran %d; want it refused", res, err, ran)
	}
	if _, err := judged(nil)(next)(context.Background(), toolsCall, unread); err != nil || ran != 1 {
		t.Errorf("with no judge: %v, ran %d; want the call passed on", err, ran)
	}
}
