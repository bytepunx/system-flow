package harness

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/bytepunx/system-flow/flai/internal/manifest"
)

// What a harness refuses in an agent's block, said without building a start
// (ADR-0417 § 1, S-1091), so that a write of the block, flai check, and flai
// serve can judge it before any agent is started on it. Each adapter answers
// by the rules its own Start refuses with, so that what is saved and what is
// started cannot differ.

// The fields of an agent's block, or of a role in it, that a Refusal is about.
const (
	FieldConfig  = "config"
	FieldHarness = "harness"
)

// Refusal is one thing in an agent's block that its harness refuses.
type Refusal struct {
	// Role is the sub-agent role it is under; empty for the agent's own.
	Role string
	// Field is FieldConfig for an option, FieldHarness for a role on a
	// harness of another type, and empty for a role the harness has no
	// sub-agent for, which is refused whole.
	Field string
	// Key is the option's key, with FieldConfig alone.
	Key string
	// Reason is why, in the words a start refuses it with.
	Reason string
}

// Path is where in the agent's block it is, such as "config effort", "role
// explore config effort", "role explore harness", or "role plan".
func (r Refusal) Path() string {
	var words []string
	if r.Role != "" {
		words = append(words, "role", r.Role)
	}
	if r.Field != "" {
		words = append(words, r.Field)
	}
	if r.Key != "" {
		words = append(words, r.Key)
	}
	return strings.Join(words, " ")
}

// String is the refusal as flai says it of an agent's block, the key first, as
// the manifest's validation words its own: the dashboard places a refusal
// beside its field by those words (REFUSED_FIELD in flaiover's agents.ts).
func (r Refusal) String() string { return "agent " + r.Path() + ": " + r.Reason }

// err is the refusal as a start gives it.
func (r Refusal) err() error { return errors.New(r.Reason) }

// Resolver is the adapter type a harness's name resolves to on the host
// (ADR-0372 § 2), and whether it resolves. The empty name gives the harness an
// agent that names none falls back to (ADR-0261).
type Resolver func(name string) (adapter string, ok bool)

// Refused is everything in the agent's block a that its harness refuses: the
// agent's own options by key, then each role's by the role's name, so that the
// first is the one a start would give. resolve says what the harness names in a
// are, since this package reads no host configuration. A role in disabled, or
// one a itself turns off, is left out, as a story's start leaves it out.
//
// It is nil for no agent, for one that runs elsewhere, and for one whose
// harness does not resolve, which a start refuses for its name. A role whose
// harness does not resolve is not refused for that either, but its options
// still are. An agent turned off is judged as any other: whether to ask is the
// caller's.
//
// It judges the block alone. What a start refuses for the project, the host, or
// the run, such as roles on opencode in a project without its guard plugin, is
// the start's to say.
func Refused(a *manifest.Agent, resolve Resolver, disabled ...string) []Refusal {
	if a == nil || Elsewhere(a) {
		return nil
	}
	kind, ok := resolve(a.Harness)
	if !ok {
		return nil
	}
	ad, ok := Adapters[kind]
	if !ok {
		return nil
	}
	off := slices.Clone(disabled)
	for _, n := range a.RoleNames() {
		if !a.Roles[n].IsEnabled() {
			off = append(off, n)
		}
	}
	return ad.Refuses(typed(a, kind, resolve), off)
}

// typed is a copy of a on the adapter kind, each of its roles' harnesses named
// by the type it resolves to, as a start hands an agent to its adapter. A role
// whose harness does not resolve is given none, so that no adapter judges it by
// a name.
func typed(a *manifest.Agent, kind string, resolve Resolver) *manifest.Agent {
	t := a.Clone()
	t.Harness = kind
	for n, r := range t.Roles {
		if r.Harness == "" {
			continue
		}
		k, ok := resolve(r.Harness)
		if !ok {
			k = ""
		}
		r.Harness = k
		t.Roles[n] = r
	}
	return t
}

// ownConfig is the agent's own options, none when there is no agent.
func ownConfig(a *manifest.Agent) map[string]string {
	if a == nil {
		return nil
	}
	return a.Config
}

// configRefusals are the options in an agent's config that harness does not
// take, or not with that value, in key order.
func configRefusals(harness string, config map[string]string, takes map[string]option) []Refusal {
	var out []Refusal
	for _, k := range slices.Sorted(maps.Keys(config)) {
		o, ok := takes[k]
		reason := ""
		switch {
		case !ok && len(takes) == 0:
			reason = fmt.Sprintf("%s takes no config, and the agent sets %q; leave config out of the story's agent", harness, k)
		case !ok:
			reason = fmt.Sprintf("%s takes no config key %q; it takes %s", harness, k, strings.Join(slices.Sorted(maps.Keys(takes)), ", "))
		case !o.value.MatchString(config[k]):
			reason = fmt.Sprintf("%s config %s=%q: it must be %s", harness, k, config[k], o.says)
		default:
			continue
		}
		out = append(out, Refusal{Field: FieldConfig, Key: k, Reason: reason})
	}
	return out
}

// Refuses are the options claude takes no flag for, and what
// claudeCodeRoleRefusals says of each role not in disabled.
func (claudeCode) Refuses(a *manifest.Agent, disabled []string) []Refusal {
	out := configRefusals(ClaudeCode, ownConfig(a), claudeCodeTakes)
	for _, n := range a.RoleNames() {
		if !slices.Contains(disabled, n) {
			out = append(out, claudeCodeRoleRefusals(n, a.Roles[n])...)
		}
	}
	return out
}

// claudeCodeRoleRefusals are why claude-code cannot run the role named name as
// a sub-agent: it has none for it, and nothing more is said of the role; it is
// on a harness of another type, since a sub-agent runs in the session that
// starts it; and each option it sets, since --agents takes a model alone.
func claudeCodeRoleRefusals(name string, role manifest.Role) []Refusal {
	if _, ok := claudeCodeRoles[name]; !ok {
		return []Refusal{{Role: name, Reason: fmt.Sprintf("claude-code has no sub-agent for role %q; it runs %s", name, strings.Join(slices.Sorted(maps.Keys(claudeCodeRoles)), " and "))}}
	}
	var out []Refusal
	if role.Harness != "" && role.Harness != ClaudeCode {
		out = append(out, Refusal{Role: name, Field: FieldHarness, Reason: fmt.Sprintf("claude-code cannot run role %s on harness %q: a sub-agent runs in the story's own session, so name a harness of type claude-code for it, or none", name, role.Harness)})
	}
	for _, k := range slices.Sorted(maps.Keys(role.Config)) {
		out = append(out, Refusal{Role: name, Field: FieldConfig, Key: k, Reason: fmt.Sprintf("claude-code takes no config for role %s; it takes a model", name)})
	}
	return out
}

// Refuses are the options opencode takes no flag for. It reads nothing of a
// role, so it refuses none for what the block says of it.
func (openCode) Refuses(a *manifest.Agent, _ []string) []Refusal {
	return configRefusals(OpenCode, ownConfig(a), openCodeTakes)
}

// Refuses is nothing: the operator's program reads the options and the roles,
// and flai does not know which it takes.
func (command) Refuses(*manifest.Agent, []string) []Refusal { return nil }

// Refuses is an inner harness the container cannot run, alone, since nothing
// else can then be judged; otherwise what the inner harness refuses of the
// agent pilot starts it with.
func (container) Refuses(a *manifest.Agent, disabled []string) []Refusal {
	inner, err := innerOf(a)
	if err != nil {
		return []Refusal{{Field: FieldConfig, Key: "inner", Reason: err.Error()}}
	}
	out := Adapters[inner].Refuses(innerAgent(a, inner), disabled)
	for i := range out {
		out[i].Reason = innerRefuses(inner, out[i].err()).Error()
	}
	return out
}
