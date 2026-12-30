package harness_test

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/harness"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
)

// byType resolves a harness's name as a host does that lists none of its own:
// each adapter type is itself, and an agent that names none falls back to
// claude-code.
func byType(name string) (string, bool) {
	if name == "" {
		return harness.ClaudeCode, true
	}
	return name, slices.Contains(harness.Names(), name)
}

// paths are where each of refused is in the block.
func paths(refused []harness.Refusal) []string {
	var out []string
	for _, r := range refused {
		out = append(out, r.Path())
	}
	return out
}

// startOf is a story's start on the adapter kind that lacks nothing but what
// its agent's block may be refused for: the sub-agents' definitions and
// opencode's guard plugin are in the project and in the story's worktree, and
// the host names a login and a command.
func startOf(t *testing.T, kind string, a *manifest.Agent, disabled []string) error {
	t.Helper()
	r, host := containerReq(t, a)
	r.DisabledRoles = disabled
	switch kind {
	case harness.Container:
	case harness.Command:
		host = harness.Host{Program: "run-agent"}
	default:
		host = harness.Host{}
	}
	for _, root := range []string{r.Root, filepath.Join(r.Root, ".flai-cache", "worktrees", r.Story)} {
		for path, text := range map[string]string{
			".claude/agents/explorer.md": "---\nname: explorer\ndescription: Finds code.\n---\n\nYou are the explorer.\n",
			".claude/agents/verifier.md": "---\nname: verifier\ndescription: Runs the checks.\n---\n\nYou are the verifier.\n",
			harness.OpenCodeGuardPlugin:  "export const FlaiGuard = async () => ({})\n",
		} {
			path = filepath.Join(root, filepath.FromSlash(path))
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	_, err := harness.Adapters[kind].Start(r, host)
	return err
}

// S-1091, I-0586: the default agent the operator saved on 2026-12-24, whose
// explorer's effort claude-code refused at every start for four days, is
// refused without a start, in the start's words and on the option's key.
func TestTheRoleOptionThatStoppedEveryStartIsRefusedWithoutOne(t *testing.T) {
	a := &manifest.Agent{Harness: harness.ClaudeCode, Model: "claude-opus-5-5", Config: map[string]string{"effort": "high"},
		Roles: map[string]manifest.Role{manifest.RoleExplore: {Model: "claude-haiku-5-5", Config: map[string]string{"effort": "medium"}}}}
	refused := harness.Refused(a, byType)
	want := harness.Refusal{Role: "explore", Field: harness.FieldConfig, Key: "effort", Reason: "claude-code takes no config for role explore; it takes a model"}
	if !slices.Equal(refused, []harness.Refusal{want}) {
		t.Fatalf("refused %+v, want %+v alone", refused, want)
	}
	if got, says := refused[0].String(), "agent role explore config effort: "+want.Reason; got != says {
		t.Errorf("said as %q, want %q", got, says)
	}
	if err := startOf(t, a.Harness, a, nil); err == nil || err.Error() != want.Reason {
		t.Errorf("the start says %v, want %q", err, want.Reason)
	}
}

// ADR-0417 § 1: what Refused says of a block and what a start on it does are
// one verdict, for every adapter: a block refused nothing starts, and one
// refused something is refused by the start in the first refusal's words.
func TestABlockIsRefusedAsItsStartRefusesIt(t *testing.T) {
	const model = "anthropic/claude-opus-5-5" // opencode takes no other form
	explore := func(r manifest.Role) map[string]manifest.Role {
		return map[string]manifest.Role{manifest.RoleExplore: r}
	}
	effort := map[string]string{"effort": "medium"}
	for _, c := range []struct {
		name     string
		config   map[string]string
		roles    map[string]manifest.Role
		disabled []string
		claude   []string // the paths claude-code refuses, and the container it runs in
		openCode []string
	}{
		{name: "nothing set"},
		{name: "a taken option", config: map[string]string{"effort": "high"}},
		{name: "an unknown key", config: map[string]string{"permission_mode": "bypassPermissions"},
			claude: []string{"config permission_mode"}, openCode: []string{"config permission_mode"}},
		{name: "a value out of range", config: map[string]string{"effort": "huge"},
			claude: []string{"config effort"}, openCode: []string{"config effort"}},
		{name: "an option one harness takes", config: map[string]string{"max_budget_usd": "5"},
			openCode: []string{"config max_budget_usd"}},
		{name: "several options", config: map[string]string{"effort": "huge", "zeal": "1", "agility": "1"},
			claude: []string{"config agility", "config effort", "config zeal"}, openCode: []string{"config agility", "config effort", "config zeal"}},
		{name: "a role with a model alone", roles: explore(manifest.Role{Model: "claude-haiku-5-5"})},
		{name: "a role with options", roles: explore(manifest.Role{Model: "claude-haiku-5-5", Config: map[string]string{"effort": "medium", "a": "b"}}),
			claude: []string{"role explore config a", "role explore config effort"}},
		{name: "a role on its harness's type", roles: explore(manifest.Role{Harness: harness.ClaudeCode})},
		{name: "a role on another harness type", roles: explore(manifest.Role{Harness: harness.Command, Config: effort}),
			claude: []string{"role explore harness", "role explore config effort"}},
		{name: "a role with no sub-agent", roles: map[string]manifest.Role{"plan": {Model: "claude-haiku-5-5", Config: effort}},
			claude: []string{"role plan"}},
		{name: "a role turned off", roles: explore(manifest.Role{Config: effort}), disabled: []string{manifest.RoleExplore}},
		{name: "one role turned off of two", disabled: []string{manifest.RoleExplore},
			roles:  map[string]manifest.Role{manifest.RoleExplore: {Config: effort}, manifest.RoleVerify: {Config: effort}},
			claude: []string{"role verify config effort"}},
		{name: "an option and a role's", config: map[string]string{"effort": "huge"}, roles: explore(manifest.Role{Config: effort}),
			claude: []string{"config effort", "role explore config effort"}, openCode: []string{"config effort"}},
	} {
		for _, kind := range harness.Names() {
			t.Run(c.name+" on "+kind, func(t *testing.T) {
				var want []string
				switch kind {
				case harness.ClaudeCode, harness.Container:
					want = c.claude
				case harness.OpenCode:
					want = c.openCode
				case harness.Command: // the operator's program reads them all
				default:
					t.Fatalf("no verdicts are given for the adapter %s; add its column", kind)
				}
				a := &manifest.Agent{Harness: kind, Model: model, Config: c.config, Roles: c.roles}
				refused := harness.Refused(a, byType, c.disabled...)
				if !slices.Equal(paths(refused), want) {
					t.Errorf("refused %q, want %q", paths(refused), want)
				}
				err := startOf(t, kind, a, c.disabled)
				switch {
				case len(refused) == 0 && err != nil:
					t.Errorf("nothing refused, and the start says %v", err)
				case len(refused) > 0 && (err == nil || err.Error() != refused[0].Reason):
					t.Errorf("refused as %q, and the start says %v", refused[0].Reason, err)
				}
			})
		}
	}
}

// A container's inner harness is refused as its start refuses it, and nothing
// else is said of a block no harness can then judge; one it can run is no
// option of the inner harness's.
func TestAContainerIsRefusedAnInnerHarnessItCannotRun(t *testing.T) {
	for _, inner := range []string{"cursor", harness.OpenCode, harness.Command, harness.Container} {
		a := &manifest.Agent{Harness: harness.Container, Config: map[string]string{"inner": inner, "zeal": "1"}}
		refused := harness.Refused(a, byType)
		if !slices.Equal(paths(refused), []string{"config inner"}) {
			t.Fatalf("inner %s: refused %q", inner, paths(refused))
		}
		if err := startOf(t, a.Harness, a, nil); err == nil || err.Error() != refused[0].Reason {
			t.Errorf("inner %s: refused as %q, and the start says %v", inner, refused[0].Reason, err)
		}
	}
	a := &manifest.Agent{Harness: harness.Container, Config: map[string]string{"inner": harness.ClaudeCode, "effort": "high"}}
	if refused := harness.Refused(a, byType); refused != nil {
		t.Errorf("inner claude-code: refused %v", refused)
	}
	if a.Config["inner"] != harness.ClaudeCode {
		t.Errorf("judging the block changed it: %v", a.Config)
	}
}

// An agent flai cannot tell the harness of is refused nothing for its options;
// one that names none is judged on what it falls back to, and a name of the
// host's on its type, a role's as the agent's.
func TestAnAgentIsJudgedOnTheHarnessItsNameResolvesTo(t *testing.T) {
	host := func(fallback string) harness.Resolver {
		return func(name string) (string, bool) {
			switch name {
			case "":
				return fallback, true
			case "Claude Code (fast)":
				return harness.ClaudeCode, true
			case "Open Code (home)":
				return harness.OpenCode, true
			case "from a later flai":
				return "cursor", true
			}
			return byType(name)
		}
	}
	bad := map[string]string{"zeal": "1"}
	for _, c := range []struct {
		name     string
		a        *manifest.Agent
		fallback string
		want     []string
	}{
		{"no agent", nil, harness.ClaudeCode, nil},
		{"one that runs elsewhere", &manifest.Agent{Harness: harness.None, Config: bad}, harness.ClaudeCode, nil},
		{"a name that does not resolve", &manifest.Agent{Harness: "cursor", Config: bad}, harness.ClaudeCode, nil},
		{"a type flai has no adapter for", &manifest.Agent{Harness: "from a later flai", Config: bad}, harness.ClaudeCode, nil},
		{"no harness, claude-code its fallback", &manifest.Agent{Config: bad}, harness.ClaudeCode, []string{"config zeal"}},
		{"no harness, the command its fallback", &manifest.Agent{Config: bad}, harness.Command, nil},
		{"a name of the host's", &manifest.Agent{Harness: "Claude Code (fast)", Config: bad}, harness.Command, []string{"config zeal"}},
		{"roles by names of the host's", &manifest.Agent{Harness: "Claude Code (fast)", Roles: map[string]manifest.Role{
			manifest.RoleExplore: {Harness: "Claude Code (fast)"}, manifest.RoleVerify: {Harness: "Open Code (home)"}}}, harness.Command, []string{"role verify harness"}},
		{"a role whose harness does not resolve", &manifest.Agent{Harness: harness.ClaudeCode, Roles: map[string]manifest.Role{
			manifest.RoleExplore: {Harness: "cursor"}, manifest.RoleVerify: {Harness: "cursor", Config: bad}}}, harness.ClaudeCode, []string{"role verify config zeal"}},
	} {
		before := c.a.Clone()
		if got := paths(harness.Refused(c.a, host(c.fallback))); !slices.Equal(got, c.want) {
			t.Errorf("%s: refused %q, want %q", c.name, got, c.want)
		}
		if !c.a.Same(before) {
			t.Errorf("%s: judging the block changed it to %+v", c.name, c.a)
		}
	}
}

// ADR-0372 § 4: a role the block itself turns off is left out, as flai serve
// leaves it out of a story's start.
func TestARoleItsBlockTurnsOffIsNotJudged(t *testing.T) {
	off := false
	a := &manifest.Agent{Harness: harness.ClaudeCode, Roles: map[string]manifest.Role{
		manifest.RoleExplore: {Config: map[string]string{"effort": "medium"}, Enabled: &off}}}
	if refused := harness.Refused(a, byType); refused != nil {
		t.Errorf("refused %v", refused)
	}
	if err := startOf(t, a.Harness, a, []string{manifest.RoleExplore}); err != nil {
		t.Errorf("the start says %v", err)
	}
}

// The dashboard places a refusal beside the field its first words name, by
// REFUSED_FIELD in flaiover/src/lib/agents.ts, the pattern here. A role refused
// whole has no such field, and is said of the agent as a whole.
func TestARefusalsFirstWordsNameItsField(t *testing.T) {
	field := regexp.MustCompile(`^(?:[\w.-]+ )?(?:role [\w-]+ )?(harness|model|config)\b`)
	a := &manifest.Agent{Harness: harness.ClaudeCode, Config: map[string]string{"zeal": "1"}, Roles: map[string]manifest.Role{
		manifest.RoleExplore: {Harness: harness.OpenCode}, "plan": {Model: "m"}, manifest.RoleVerify: {Config: map[string]string{"effort": "low"}}}}
	refused := harness.Refused(a, byType)
	if want := []string{"config zeal", "role explore harness", "role plan", "role verify config effort"}; !slices.Equal(paths(refused), want) {
		t.Fatalf("refused %q, want %q", paths(refused), want)
	}
	for _, r := range refused {
		got := ""
		if m := field.FindStringSubmatch(r.String()); m != nil {
			got = m[1]
		}
		if got != r.Field {
			t.Errorf("%q is placed beside %q, want %q", r, got, r.Field)
		}
	}
}
