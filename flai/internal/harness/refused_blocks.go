package harness

import (
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// Judging an agent block where it is written (ADR-0417 § 2, S-1091). A block
// is judged as its agent starts, over the block it falls back to, and is
// answered only for what it holds itself: an option that comes from the
// default agent under it is the default's to put right. Every writer, flai
// check, and flai serve ask here, so that they name the same options.

// RefusedOver is what own's harness refuses of own, laid over base as a start
// lays it (manifest.Agent.With): the refusals of an option, a role's harness,
// or a role that own itself sets. It is nil for a block turned off with
// enabled: false, so that an agent that cannot start can always be turned off
// (ADR-0417 § 2).
func RefusedOver(base, own *manifest.Agent, resolve Resolver, disabled ...string) []Refusal {
	if own == nil || !own.IsEnabled() {
		return nil
	}
	off := disabled
	for _, n := range own.RoleNames() {
		if !own.Roles[n].IsEnabled() {
			off = append(off[:len(off):len(off)], n) // With carries no role's enabled
		}
	}
	var out []Refusal
	for _, r := range Refused(base.With(own), resolve, off...) {
		if r.heldBy(own) {
			out = append(out, r)
		}
	}
	return out
}

// heldBy is whether a sets what r is about.
func (r Refusal) heldBy(a *manifest.Agent) bool {
	config := a.Config
	if r.Role != "" {
		role, ok := a.Roles[r.Role]
		switch {
		case !ok:
			return false
		case r.Field == FieldHarness:
			return role.Harness != ""
		case r.Field == "":
			return true
		}
		config = role.Config
	}
	_, ok := config[r.Key]
	return ok
}

// RefusedIn is what is refused of the manifest's agent block at key, such as
// agent or planning.agent, as KeyedAgents names it: over the project's default
// agent, which every other block is laid over at its start. Nil for a block
// that is not there.
func RefusedIn(m manifest.Manifest, key string, resolve Resolver) []Refusal {
	for _, k := range m.KeyedAgents() {
		if k.Key != key {
			continue
		}
		if key == "agent" {
			return RefusedOver(nil, k.Agent, resolve)
		}
		return RefusedOver(m.Agent, k.Agent, resolve)
	}
	return nil
}

// RefusedStory is what is refused of own, the agent block of a story of the
// project whose manifest is m, as workitem's AgentOf falls back for it
// (ADR-0251): one that names a harness is judged whole, any other over the
// project's default. A role the project turns off is left out, as the story's
// start leaves it out.
func RefusedStory(m manifest.Manifest, own *manifest.Agent, resolve Resolver) []Refusal {
	if own == nil {
		return nil
	}
	base := m.Agent
	if own.Harness != "" {
		base = nil
	}
	var off []string
	if m.Agent != nil {
		for _, n := range m.Agent.RoleNames() {
			if !m.Agent.Roles[n].IsEnabled() {
				off = append(off, n)
			}
		}
	}
	return RefusedOver(base, own, resolve, off...)
}

// RefusedItem is RefusedStory of it, a story of repo; nil for any other item.
func RefusedItem(repo *workitem.Repo, it *workitem.Item, resolve Resolver) []Refusal {
	if it == nil || it.Type != workitem.Story {
		return nil
	}
	return RefusedStory(repo.Manifest, it.Agent, resolve)
}

// In is the refusal as flai says it of the manifest's agent block at key, such
// as "planning.agent role explore config effort: ...", the key first, where the
// dashboard's pane finds the field it is about.
func (r Refusal) In(key string) string { return key + " " + r.Path() + ": " + r.Reason }

// Removal is the flag of flai edit that removes what is refused from a story's
// agent: its option, or, for a role that cannot run at all, or not on the
// harness it names, the role.
func (r Refusal) Removal() string {
	switch {
	case r.Role != "" && r.Field == FieldConfig:
		return "--role-config " + r.Role + "." + r.Key + "="
	case r.Role != "":
		return "--unset-role " + r.Role
	}
	return "--agent-config " + r.Key + "="
}
