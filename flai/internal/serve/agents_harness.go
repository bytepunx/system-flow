package serve

import (
	"maps"
	"slices"

	"github.com/bytepunx/system-flow/flai/internal/config"
	"github.com/bytepunx/system-flow/flai/internal/harness"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
)

// Resolving an agent's harness at its start (ADR-0372).
//
// Every start, a story's agent's and a strategic agent's, gives its agent a
// harness by ADR-0251's and ADR-0261's fallbacks first, then resolves that
// name through the project's list of harnesses (AgentConfig.Listed): a name
// the list holds starts on that harness, its type's adapter with its
// settings; an adapter type the list does not hold starts as it did before
// ADR-0372, claude-code on the project's Claude Code (Default); any other
// name, and a harness that is disabled, refuses the start. The adapter is
// handed the agent with its harness, and its roles' harnesses, named by
// their adapter types, so that it judges a type and never a name; and the
// start reads the resolved harness's settings under that type, as every
// start read a type's settings before.
//
// An agent block whose enabled is false (ADR-0372 § 4) is turned off before
// any of this: flai serve starts nothing for it, opens no thread, and says
// so where a refused start of its kind is said (agentOff).

// resolvedHarness is the harness an agent's harness name resolves to: its
// name as the project lists it, or the adapter type an unlisted name names;
// the adapter it runs; whether it is on; and the settings and the lifts its
// start reads.
type resolvedHarness struct {
	name    string
	kind    string
	enabled bool
	host    harness.Host
	lifts   HarnessLifts
}

// resolveHarness is the harness name resolves to for the project (ADR-0372
// § 2), and whether it resolves. An adapter type that the list does not
// hold, or holds as a harness of that type, resolves as it did before
// ADR-0372, on the settings and lifts c holds under the type, so that a
// manifest written before it starts unchanged; claude-code is then the
// project's Claude Code (Default), whose enabled it takes. Any other name
// the list holds resolves to that harness, on its own settings. With no list
// (Listed nil), Claude Code (Default) resolves as claude-code does and no
// other name but an adapter type resolves.
func (c AgentConfig) resolveHarness(name string) (resolvedHarness, bool) {
	l, listed := c.listed(name)
	if _, adapter := harness.Adapters[name]; adapter && (!listed || l.Type == name) {
		h := resolvedHarness{name: name, kind: name, enabled: true, host: c.host(name), lifts: c.Lifts[name]}
		if listed {
			h.name, h.enabled = l.Name, l.Enabled
		}
		return h, true
	}
	if !listed {
		if name == config.DefaultHarness && c.Listed == nil {
			h, ok := c.resolveHarness(config.DefaultHarnessType)
			h.name = name
			return h, ok
		}
		return resolvedHarness{}, false
	}
	return resolvedHarness{name: l.Name, kind: l.Type, enabled: l.Enabled, host: c.listedHost(l), lifts: HarnessLifts{GuardNone: l.Guard == config.GuardNone, DenyProtected: l.DenyProtected}}, true
}

// listed is the harness of the project's list that name names, by its name,
// claude-code being Claude Code (Default) where the project lists no
// harness named claude-code (ADR-0367 § 3), and whether there is one.
func (c AgentConfig) listed(name string) (config.NamedHarness, bool) {
	for _, h := range c.Listed {
		if h.Name == name {
			return h, true
		}
	}
	if name == config.DefaultHarnessType {
		return c.listed(config.DefaultHarness)
	}
	return config.NamedHarness{}, false
}

// listedHost is what the listed harness l runs with, as flai serve reads a
// harness entry for its type: its adapter's defaults, the project's command
// for one of type command, then the program, the arguments, the container's
// images, network, and login, the outside folders, and the provider its
// entry sets.
func (c AgentConfig) listedHost(l config.NamedHarness) harness.Host {
	var h harness.Host
	if ad, ok := harness.Adapters[l.Type]; ok {
		h = ad.DefaultHost()
	}
	if l.Type == harness.Command && len(c.Command) > 0 {
		h.Program, h.Args = c.Command[0], slices.Clone(c.Command[1:])
	}
	if l.Program != "" {
		h.Program = l.Program
	}
	if l.Args != nil {
		h.Args = slices.Clone(*l.Args)
	}
	h.Images, h.Network, h.Login = maps.Clone(l.Images), l.Network, l.Login
	h.Outside = slices.Clone(l.Outside)
	h.Provider = l.Provider()
	return h
}

// resolved is the harness whose agent's harness name resolves to, refusing
// a name that does not resolve and a harness that is disabled, each refusal
// naming the harness, the dashboard's Harnesses page, and the command that
// fixes it (ADR-0372 §§ 2, 3).
func (c AgentConfig) resolved(whose, name string) (resolvedHarness, error) {
	h, ok := c.resolveHarness(name)
	switch {
	case !ok:
		return resolvedHarness{}, refused("%s", harness.UnlistedRefusal(whose, name))
	case !h.enabled:
		return resolvedHarness{}, refused("%s", harness.DisabledRefusal(whose, h.name))
	}
	return h, nil
}

// on is c with h's settings and lifts under its adapter type, which is what
// the start of an agent on h reads.
func (c AgentConfig) on(h resolvedHarness) AgentConfig {
	hosts := maps.Clone(c.Harnesses)
	if hosts == nil {
		hosts = map[string]harness.Host{}
	}
	hosts[h.kind] = h.host
	lifts := maps.Clone(c.Lifts)
	if lifts == nil {
		lifts = map[string]HarnessLifts{}
	}
	lifts[h.kind] = h.lifts
	c.Harnesses, c.Lifts = hosts, lifts
	return c
}

// startOn is what an agent's start runs on once its harness resolves: the
// adapter's name, which the run records, the adapter, the agent with its
// harness and its roles' named by their adapter types, which the start
// request carries, and the agent settings the start reads, the resolved
// harness's under its type.
type startOn struct {
	name    string
	adapter harness.Adapter
	agent   *manifest.Agent
	cfg     AgentConfig
}

// harnessFor resolves the harness of whose agent, a story's ID or a role
// such as "the planner", given it by the fallbacks already (storyAgent,
// startAgent), and picks its adapter as harness.For does (ADR-0372 § 2). It
// refuses a harness name that does not resolve or a disabled harness, as
// resolved does, a role whose harness does not resolve, and what
// harness.For refuses; the adapter's name is given with a refusal of
// harness.For's, for the run to record. An agent that names no harness, or
// none, is left to harness.For as before.
func (c AgentConfig) harnessFor(whose string, agent *manifest.Agent) (startOn, error) {
	on, typed := c, agent
	if agent != nil && agent.Harness != "" && agent.Harness != harness.None {
		h, err := c.resolved(whose, agent.Harness)
		if err != nil {
			return startOn{}, err
		}
		on = c.on(h)
		cp := *agent
		cp.Harness = h.kind
		typed = &cp
	}
	typed, err := on.typedRoles(whose, typed)
	if err != nil {
		return startOn{}, err
	}
	name, adapter, err := harness.For(typed, on.commandSet())
	return startOn{name: name, adapter: adapter, agent: typed, cfg: on}, err
}

// onContainer is agent, a story's given its harness by the fallbacks already
// (storyAgent), with its harness named container, and c with the settings of
// the harness its name resolves to under that type, when the name resolves
// to a harness of type container as harnessFor resolves it (ADR-0372 § 2),
// so that its checks and its close-out run in the container its start runs
// in, from that harness's images (ADR-0274); ok is false for any other type,
// for an agent that names no harness or none, and for a name that does not
// resolve. A disabled harness is judged by its type, as one that was enabled
// when the story's agent started in its container: its worktree is still the
// container's to write, so nothing of it runs on the host.
func (c AgentConfig) onContainer(agent *manifest.Agent) (*manifest.Agent, AgentConfig, bool) {
	if agent == nil || agent.Harness == "" || agent.Harness == harness.None {
		return nil, AgentConfig{}, false
	}
	h, ok := c.resolveHarness(agent.Harness)
	if !ok || h.kind != harness.Container {
		return nil, AgentConfig{}, false
	}
	typed := *agent
	typed.Harness = harness.Container
	return &typed, c.on(h), true
}

// typedRoles is a with each of its roles' harnesses named by the adapter
// type its name resolves to, so that the story's adapter judges a role by
// its type (ADR-0372 § 2): claude-code runs a role on Claude Code (Default)
// as it runs one on claude-code. A role that names no harness runs in the
// session as before. A role whose harness does not resolve is refused. a
// itself when nothing changes; otherwise a copy, a's roles left as they
// were.
func (c AgentConfig) typedRoles(whose string, a *manifest.Agent) (*manifest.Agent, error) {
	if a == nil {
		return nil, nil
	}
	var roles map[string]manifest.Role
	for _, n := range a.RoleNames() {
		r := a.Roles[n]
		if r.Harness == "" {
			continue
		}
		h, ok := c.resolveHarness(r.Harness)
		if !ok {
			return nil, refused("%s", harness.UnlistedRefusal(whose+"'s role "+n, r.Harness))
		}
		if h.kind == r.Harness {
			continue
		}
		if roles == nil {
			roles = maps.Clone(a.Roles)
		}
		r.Harness = h.kind
		roles[n] = r
	}
	if roles == nil {
		return a, nil
	}
	cp := *a
	cp.Roles = roles
	return &cp, nil
}

// agentOff refuses to start whose agent, a story's ID, "the story" for
// every story, or a role such as "the planner", when its block in the
// project's manifest, at key such as agent or planning.agent, says enabled:
// false (ADR-0372 § 4); nil when it is on, as a block that is not there is.
// The operator turned it off, so the refusal is the reason alone, with no
// fix to ask for.
func agentOff(whose, key string, block *manifest.Agent) error {
	if block.IsEnabled() {
		return nil
	}
	return refused("%s's agent is turned off: %s.enabled is false in %s", whose, key, manifest.File)
}

// disabledRoles are the roles of the project's agent, a, that it turns off
// with enabled: false (ADR-0372 § 4), by name, in RoleNames' order; none
// when it turns none off.
func disabledRoles(a *manifest.Agent) []string {
	if a == nil {
		return nil
	}
	var out []string
	for _, n := range a.RoleNames() {
		if !a.Roles[n].IsEnabled() {
			out = append(out, n)
		}
	}
	return out
}
