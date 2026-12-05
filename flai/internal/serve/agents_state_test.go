package serve

import (
	"encoding/json"
	"strings"
	"testing"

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
