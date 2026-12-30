package config

import (
	"maps"
	"slices"

	"github.com/bytepunx/system-flow/flai/internal/manifest"
)

// CommandHarness is the harness that runs the host's command for the
// project, the command adapter's name: an agent that names no harness falls
// back to it when the project has a command (ADR-0261).
const CommandHarness = "command"

// AgentUse is one of a project's agents and the harness it runs on
// (ADR-0372 §§ 2, 5). Key is its manifest key, such as agent,
// agent.roles.explore, planning.agent, or roles.reviewer.agent. Harness is
// the harness name it runs on, as its block names it or as it falls back.
// Resolved is the name of the project's harness that name resolves to, empty
// for none and for a name that resolves to no harness. Model is its model as
// its block gives it, a strategic block's merged over the project's agent.
// Enabled is its own block's enabled. Action is the host action flai serve
// needs on before it starts the agent, empty for one that no action gates,
// such as a role under agent.roles, which runs in the story's session, and
// ActionOn is whether that action is on for the project; AgentUses leaves
// both empty, and settings.get fills them, as it has the host's
// configuration.
type AgentUse struct {
	Key      string `json:"key"`
	Harness  string `json:"harness"`
	Resolved string `json:"resolved"`
	Model    string `json:"model"`
	Enabled  bool   `json:"enabled"`
	Action   string `json:"action,omitempty"`
	ActionOn bool   `json:"action_on,omitempty"`
}

// AgentUses are the agents of the project at root, whose manifest is m, each
// with the harness it runs on (ADR-0372 §§ 2, 5), in this order: agent, a
// story's agent; agent.roles.explore, agent.roles.verify, and any other role
// agent.roles names, by name; planning.agent, orchestration.agent,
// analysis.agent, digest.agent, and assistant.agent; then roles.<name>.agent
// for each name in defined, the roles the project's role files define, by
// name, a built-in role's left out since its agent is one of the blocks
// before. Each is listed
// whether or not m sets its block, a disabled one too, since it still names
// its harness. An agent whose block, merged as flai serve starts it, names
// no harness falls back to the default agent's harness, else to
// CommandHarness when the host has a command for the project, else to
// DefaultHarness; a role under agent.roles that names none runs in the
// story's session, so it takes the story's agent's harness.
func (a AgentStart) AgentUses(root string, m manifest.Manifest, defined []string) []AgentUse {
	fallback := DefaultHarness
	if len(a.ForProject(root).Command) > 0 {
		fallback = CommandHarness
	}
	use := func(key string, agent *manifest.Agent, enabled bool) AgentUse {
		u := AgentUse{Key: key, Harness: fallback, Enabled: enabled}
		if agent != nil {
			if agent.Harness != "" {
				u.Harness = agent.Harness
			}
			u.Model = agent.Model
		}
		u.Resolved = a.resolvedName(root, u.Harness)
		return u
	}
	story := use("agent", m.Agent, m.Agent.IsEnabled())
	out := []AgentUse{story}
	var own map[string]manifest.Role
	if m.Agent != nil {
		own = m.Agent.Roles
	}
	roleNames := map[string]bool{manifest.RoleExplore: true, manifest.RoleVerify: true}
	for n := range own {
		roleNames[n] = true
	}
	for _, n := range slices.Sorted(maps.Keys(roleNames)) {
		r := own[n]
		u := AgentUse{Key: "agent.roles." + n, Harness: story.Harness, Resolved: story.Resolved, Model: r.Model, Enabled: r.IsEnabled()}
		if r.Harness != "" {
			u.Harness, u.Resolved = r.Harness, a.resolvedName(root, r.Harness)
		}
		out = append(out, u)
	}
	out = append(out,
		use("planning.agent", m.PlanningAgent(), m.Planning.Agent.IsEnabled()),
		use("orchestration.agent", m.OrchestrationAgent(), m.Orchestration.Agent.IsEnabled()),
		use("analysis.agent", m.AnalysisAgent(), m.Analysis.Agent.IsEnabled()),
		use("digest.agent", m.DigestAgent(), m.Digest.Agent.IsEnabled()),
		use("assistant.agent", m.AssistantAgent(), m.Assistant.Agent.IsEnabled()))
	names := slices.Clone(defined)
	slices.Sort(names)
	for _, n := range slices.Compact(names) {
		if !manifest.BuiltinRole(n) {
			out = append(out, use("roles."+n+".agent", m.RoleAgent(n), m.Roles[n].Agent.IsEnabled()))
		}
	}
	return out
}

// resolvedName is the name of the harness the agent's harness name resolves
// to in the project at root (ADR-0372 § 2): empty for none, which runs
// elsewhere, and for a name that resolves to no harness.
func (a AgentStart) resolvedName(root, name string) string {
	if name == manifest.HarnessNone {
		return ""
	}
	if h, ok := a.ResolveHarness(root, name); ok {
		return h.Name
	}
	return ""
}

// AdapterTypes is how an agent's harness name resolves to its adapter type in
// the project at root (ResolveHarness), for harness.Refused, which reads no
// host configuration (ADR-0417 § 1). The empty name is an agent's that names
// none, which starts on the project's command when the host has one, and on
// claude-code otherwise (ADR-0261).
func (a AgentStart) AdapterTypes(root string) func(name string) (string, bool) {
	command := len(a.ForProject(root).Command) > 0
	return func(name string) (string, bool) {
		if name == "" {
			name = DefaultHarnessType
			if command {
				name = CommandHarness
			}
		}
		h, ok := a.ResolveHarness(root, name)
		return h.Type, ok
	}
}

// HarnessUsers are the keys of the agents that use each harness, by the
// harness's name, each list sorted (ADR-0372 § 5): an agent is under the
// harness it resolves to, a disabled one too, and one that resolves to none
// is under no harness.
func HarnessUsers(agents []AgentUse) map[string][]string {
	out := map[string][]string{}
	for _, u := range agents {
		if u.Resolved != "" {
			out[u.Resolved] = append(out[u.Resolved], u.Key)
		}
	}
	for _, keys := range out {
		slices.Sort(keys)
	}
	return out
}
