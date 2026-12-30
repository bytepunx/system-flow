package harness_test

import (
	"slices"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/harness"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// ADR-0417 § 2: a block of the manifest is judged over the default agent it
// falls back to and answered only for what it holds itself. One that is turned
// off is not judged, since nothing starts with it, but a role turned off in it
// is: enabled reaches no strategic agent's roles.
func TestAManifestsBlockIsRefusedWhatItHoldsItself(t *testing.T) {
	off := false
	effort := map[string]string{"effort": "medium"}
	explore := map[string]manifest.Role{manifest.RoleExplore: {Model: "claude-haiku-5-5", Config: effort}}
	m := manifest.Manifest{
		Agent:         &manifest.Agent{Harness: harness.ClaudeCode, Roles: explore},
		Planning:      manifest.Planning{Agent: &manifest.Agent{Model: "claude-opus-5-6"}},
		Orchestration: manifest.Orchestration{Agent: &manifest.Agent{Roles: map[string]manifest.Role{manifest.RoleVerify: {Config: effort}}}},
		Analysis:      manifest.Analysis{Agent: &manifest.Agent{Config: map[string]string{"zeal": "1"}, Enabled: &off}},
		Digest:        manifest.Digest{Agent: &manifest.Agent{Harness: harness.Command, Roles: explore}},
		Assistant: manifest.Assistant{Agent: &manifest.Agent{Roles: map[string]manifest.Role{
			manifest.RoleVerify: {Config: effort, Enabled: &off}}}},
		Roles: map[string]manifest.RoleSettings{"reviewer": {Agent: &manifest.Agent{Config: map[string]string{"zeal": "1"}}}},
	}
	for key, want := range map[string][]string{
		"agent":                {"role explore config effort"},
		"planning.agent":       nil, // the default's option is the default's
		"orchestration.agent":  {"role verify config effort"},
		"analysis.agent":       nil,
		"digest.agent":         nil,
		"assistant.agent":      {"role verify config effort"},
		"roles.reviewer.agent": {"config zeal"},
		"roles.nobody.agent":   nil,
	} {
		if got := paths(harness.RefusedIn(m, key, byType)); !slices.Equal(got, want) {
			t.Errorf("%s: refused %q, want %q", key, got, want)
		}
	}
	got := harness.RefusedIn(m, "orchestration.agent", byType)[0].In("orchestration.agent")
	if want := "orchestration.agent role verify config effort: claude-code takes no config for role verify; it takes a model"; got != want {
		t.Errorf("said as %q, want %q", got, want)
	}
}

// ADR-0372 § 4, ADR-0417 § 2: turning the default agent or its role off stops
// the stories' agents or their sub-agent alone, and every strategic agent
// still starts with the block's options, so it is judged all the same.
func TestADefaultTurnedOffIsStillRefusedWhatItHolds(t *testing.T) {
	off := false
	effort := map[string]string{"effort": "medium"}
	for name, a := range map[string]*manifest.Agent{
		"the agent off": {Harness: harness.ClaudeCode, Enabled: &off, Roles: map[string]manifest.Role{manifest.RoleExplore: {Config: effort}}},
		"the role off":  {Harness: harness.ClaudeCode, Roles: map[string]manifest.Role{manifest.RoleExplore: {Config: effort, Enabled: &off}}},
	} {
		m := manifest.Manifest{Agent: a}
		want := []string{"role explore config effort"}
		if got := paths(harness.RefusedIn(m, "agent", byType)); !slices.Equal(got, want) {
			t.Errorf("%s: refused %q, want %q", name, got, want)
		}
		if got := paths(harness.Refused(m.PlanningAgent(), byType)); !slices.Equal(got, want) {
			t.Errorf("%s: the planner's start is refused %q, want %q", name, got, want)
		}
	}
}

// ADR-0251, ADR-0417 § 4: a story that names a harness is judged whole on it,
// one that names none on the default's harness, and neither for a role the
// project turns off, nor for the default's options.
func TestAStorysBlockIsJudgedOnTheHarnessItStartsOn(t *testing.T) {
	off := false
	effort := map[string]string{"effort": "medium"}
	role := func(n string) map[string]manifest.Role { return map[string]manifest.Role{n: {Config: effort}} }
	repo := &workitem.Repo{Manifest: manifest.Manifest{Agent: &manifest.Agent{Harness: harness.OpenCode, Config: map[string]string{"zeal": "1"},
		Roles: map[string]manifest.Role{manifest.RoleVerify: {Enabled: &off}}}}}
	for _, c := range []struct {
		name string
		typ  string
		own  *manifest.Agent
		want []string
	}{
		{"no agent", workitem.Story, nil, nil},
		{"its own harness", workitem.Story, &manifest.Agent{Harness: harness.ClaudeCode, Roles: role(manifest.RoleExplore)}, []string{"role explore config effort"}},
		{"the default's harness", workitem.Story, &manifest.Agent{Roles: role(manifest.RoleExplore)}, nil},
		{"the default's option", workitem.Story, &manifest.Agent{Model: "m"}, nil},
		{"a role the project turns off", workitem.Story, &manifest.Agent{Harness: harness.ClaudeCode, Roles: role(manifest.RoleVerify)}, nil},
		{"elsewhere", workitem.Story, &manifest.Agent{Harness: harness.None, Roles: role(manifest.RoleExplore)}, nil},
		{"an epic", workitem.Epic, &manifest.Agent{Harness: harness.ClaudeCode, Roles: role(manifest.RoleExplore)}, nil},
	} {
		if got := paths(harness.RefusedItem(repo, &workitem.Item{Type: c.typ, Agent: c.own}, byType)); !slices.Equal(got, c.want) {
			t.Errorf("%s: refused %q, want %q", c.name, got, c.want)
		}
	}
	if harness.RefusedItem(repo, nil, byType) != nil {
		t.Error("no item was refused something")
	}
}

// Each refusal names the flag of flai edit that removes it.
func TestARefusalNamesTheFlagThatRemovesIt(t *testing.T) {
	a := &manifest.Agent{Harness: harness.ClaudeCode, Config: map[string]string{"zeal": "1"}, Roles: map[string]manifest.Role{
		manifest.RoleExplore: {Harness: harness.OpenCode}, "plan": {Model: "m"}, manifest.RoleVerify: {Config: map[string]string{"effort": "low"}}}}
	var got []string
	for _, r := range harness.Refused(a, byType) {
		got = append(got, r.Removal())
	}
	want := []string{"--agent-config zeal=", "--unset-role explore", "--unset-role plan", "--role-config verify.effort="}
	if !slices.Equal(got, want) {
		t.Errorf("removals %q, want %q", got, want)
	}
}
