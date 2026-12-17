package manifest

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// ADR-0261: an agent that names no harness falls back to flai's built-in
// default, claude-code with no model, under its own words; one that names a
// harness is itself.
func TestOrBuiltinFallsBackToClaudeCodeOnlyWhenNoHarnessIsNamed(t *testing.T) {
	var none *Agent
	if got := none.OrBuiltin(); !got.Same(&Agent{Harness: "claude-code"}) {
		t.Errorf("nil: %+v", got)
	}
	if b := Builtin(); b.Harness != BuiltinHarness || b.Model != "" || len(b.Config) != 0 || len(b.Roles) != 0 {
		t.Errorf("built-in: %+v", b)
	}

	own := &Agent{Model: "claude-sonnet-5", Provider: "litellm", Config: map[string]string{"effort": "high"},
		Roles: map[string]Role{"explore": {Model: "haiku"}}, Image: &AgentImage{Layer: "images/agent/Dockerfile"}}
	got := own.OrBuiltin()
	if got.Harness != "claude-code" || got.Model != "claude-sonnet-5" || got.Provider != "litellm" || got.Config["effort"] != "high" || got.Roles["explore"].Model != "haiku" {
		t.Errorf("only a model: %+v", got)
	}
	if got.Image == nil || got.Image.Layer != "images/agent/Dockerfile" {
		t.Errorf("the image was not kept: %+v", got.Image)
	}
	if own.Harness != "" {
		t.Errorf("the agent was changed: %+v", own)
	}

	for _, h := range []string{"command", "none", "claude-code"} {
		named := &Agent{Harness: h, Model: "m"}
		if got := named.OrBuiltin(); got != named {
			t.Errorf("harness %s: %+v", h, got)
		}
	}
}

func TestAgentWithMergesAndOverrides(t *testing.T) {
	def := &Agent{Harness: "claude-code", Model: "claude-opus-5-5", Config: map[string]string{"effort": "high", "max_turns": "50"}}
	got := def.With(&Agent{Model: "claude-sonnet-5", Config: map[string]string{"effort": "low"}})
	if got.Harness != "claude-code" || got.Model != "claude-sonnet-5" || got.Config["effort"] != "low" || got.Config["max_turns"] != "50" {
		t.Errorf("merged: %+v", got)
	}
	if def.Config["effort"] != "high" {
		t.Error("the default was changed by a merge")
	}
	var none *Agent
	if none.With(nil) != nil || none.With(&Agent{}) != nil {
		t.Error("nothing with nothing is nil")
	}
	if got := none.With(&Agent{Harness: "codex"}); got == nil || got.Harness != "codex" {
		t.Errorf("an override with no default: %+v", got)
	}
}

func TestAgentValidate(t *testing.T) {
	good := &Agent{Harness: "claude-code", Model: "anthropic/claude-opus-5-5@2026", Config: map[string]string{"max_turns": "50", "permission.mode": "plan"}}
	if err := good.Validate(); err != nil {
		t.Errorf("good: %v", err)
	}
	for _, bad := range []*Agent{
		{Harness: " Claude Code"},
		{Model: "has space"},
		{Config: map[string]string{"Bad Key": "x"}},
		{Config: map[string]string{"k": "two\nlines"}},
	} {
		if err := bad.Validate(); err == nil {
			t.Errorf("accepted %+v", bad)
		}
	}
}

// ADR-0372 § 1: an agent's harness, and a role's, is a harness's name by
// ADR-0367 § 1's rule, checked only for its shape: spaces and capitals are
// taken, a name flai has no adapter of is saved, since which names a project
// has is the host's, and each adapter type and none still are. A name that
// breaks the rule is refused, naming the rule and an example.
func TestAgentValidateChecksOnlyTheHarnessNamesShape(t *testing.T) {
	long := strings.Repeat("é", 64)
	for _, h := range append(StartableHarnesses(), HarnessNone, "Claude Code (Default)", "Claude Code (fast)", "meclod", "codex", long) {
		a := &Agent{Harness: h, Roles: map[string]Role{"verify": {Harness: h}}}
		if err := a.Validate(); err != nil {
			t.Errorf("harness %q: %v", h, err)
		}
		if errs := (&Agent{Harness: h}).problems("analysis.agent"); len(errs) != 0 {
			t.Errorf("analysis.agent harness %q: %v", h, errs)
		}
	}
	for h, problem := range map[string]string{
		" Claude Code":       "starts or ends with a space",
		"Claude Code ":       "starts or ends with a space",
		"-fast":              `starts with "-", which reads as a flag`,
		"Claude\tCode":       "holds a control character",
		"Claude\nCode":       "holds a control character",
		long + "e":           "is 65 characters long",
		string([]byte{0xff}): "is not valid UTF-8",
	} {
		want := fmt.Sprintf(`agent harness %q %s: name a harness with 1 to 64 characters, no control character, no leading or trailing space, and no leading "-", such as "Claude Code (Default)", or none for an agent that runs elsewhere`, h, problem)
		if err := (&Agent{Harness: h}).Validate(); err == nil || err.Error() != want {
			t.Errorf("harness %q:\n got %v\nwant %s", h, err, want)
		}
		role := &Agent{Roles: map[string]Role{"verify": {Harness: h}}}
		if err := role.Validate(); err == nil || !strings.Contains(err.Error(), fmt.Sprintf("agent role verify harness %q %s", h, problem)) {
			t.Errorf("a role's harness %q: %v", h, err)
		}
	}
	list := StartableHarnesses()
	list[0] = "meclod"
	if StartableHarnesses()[0] != BuiltinHarness {
		t.Error("a caller changed the list of adapter types")
	}
}

// S-0189: an agent's roles merge role by role and key by key, compare, check,
// print, and read back as they were written.
func TestAgentRoles(t *testing.T) {
	def := &Agent{Harness: "claude-code", Model: "claude-opus-5-5", Roles: map[string]Role{
		"explore": {Model: "haiku"},
		"verify":  {Model: "sonnet", Config: map[string]string{"effort": "medium"}},
	}}
	got := def.With(&Agent{Roles: map[string]Role{"verify": {Config: map[string]string{"effort": "high"}}, "plan": {Model: "opus"}}})
	if got.Roles["explore"].Model != "haiku" || got.Roles["verify"].Model != "sonnet" || got.Roles["verify"].Config["effort"] != "high" || got.Roles["plan"].Model != "opus" {
		t.Errorf("merged: %+v", got.Roles)
	}
	if def.Roles["verify"].Config["effort"] != "medium" {
		t.Error("the default's role was changed by a merge")
	}
	if def.Same(got) || !got.Same(def.With(got)) {
		t.Error("Same does not compare roles")
	}
	if (&Agent{Roles: map[string]Role{"verify": {Model: "sonnet"}}}).IsZero() {
		t.Error("an agent with only roles is not empty")
	}
	if s := got.String(); s != "claude-code, claude-opus-5-5; explore: haiku; plan: opus; verify: sonnet, effort=high" {
		t.Errorf("String: %s", s)
	}
	for _, bad := range []*Agent{
		{Roles: map[string]Role{"Verify": {Model: "sonnet"}}},
		{Roles: map[string]Role{"verify": {}}},
		{Roles: map[string]Role{"verify": {Model: "has space"}}},
		{Roles: map[string]Role{"verify": {Config: map[string]string{"Bad": "x"}}}},
	} {
		if err := bad.Validate(); err == nil {
			t.Errorf("accepted %+v", bad.Roles)
		}
	}
	path := filepath.Join(t.TempDir(), File)
	if err := os.WriteFile(path, []byte("version: 1\nname: Harbour\nlayout:\n  design: design\n  docs: docs\n  wip: wip\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := WriteAgent(path, got); err != nil {
		t.Fatal(err)
	}
	m, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if !m.Agent.Same(got) {
		data, _ := os.ReadFile(path)
		t.Errorf("read back %+v from:\n%s", m.Agent, data)
	}
}

// S-0349: an agent's provider is checked as a harness is, carried by a merge
// and a copy, compared, printed, and read back as it was written.
func TestAgentProvider(t *testing.T) {
	def := &Agent{Harness: "claude-code", Model: "claude-opus-5-5", Provider: "litellm"}
	if err := def.Validate(); err != nil {
		t.Errorf("good: %v", err)
	}
	for _, bad := range []string{"Lite LLM", "LiteLLM", "-litellm"} {
		err := (&Agent{Provider: bad}).Validate()
		if err == nil || !strings.Contains(err.Error(), `agent provider "`+bad+`"`) {
			t.Errorf("%q: %v", bad, err)
		}
	}
	if got := def.With(&Agent{Model: "claude-sonnet-5"}); got.Provider != "litellm" {
		t.Errorf("a merge that leaves provider out dropped it: %+v", got)
	}
	if got := def.With(&Agent{Provider: "openrouter"}); got.Provider != "openrouter" || got.Model != "claude-opus-5-5" {
		t.Errorf("a merge that sets provider: %+v", got)
	}
	if def.Provider != "litellm" {
		t.Error("the default was changed by a merge")
	}
	if got := (*Agent)(nil).With(&Agent{Provider: "litellm"}); got == nil || got.Provider != "litellm" {
		t.Errorf("only a provider: %+v", got)
	}
	if (&Agent{Provider: "litellm"}).IsZero() {
		t.Error("an agent with only a provider is not empty")
	}
	if c := def.Clone(); c.Provider != "litellm" || !c.Same(def) {
		t.Errorf("clone: %+v", c)
	}
	if def.Same(&Agent{Harness: "claude-code", Model: "claude-opus-5-5"}) {
		t.Error("Same does not compare providers")
	}
	if s := (&Agent{Harness: "claude-code", Model: "claude-opus-5-5", Provider: "litellm", Config: map[string]string{"effort": "high"}}).String(); s != "claude-code, claude-opus-5-5, provider litellm, effort=high" {
		t.Errorf("String: %s", s)
	}
	block := AgentBlock(def, "")
	if !strings.Contains(block, "  provider: litellm\n") {
		t.Errorf("block:\n%s", block)
	}
	path := filepath.Join(t.TempDir(), File)
	if err := os.WriteFile(path, []byte("version: 1\nname: Harbour\nlayout:\n  design: design\n  docs: docs\n  wip: wip\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := WriteAgent(path, def); err != nil {
		t.Fatal(err)
	}
	m, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if !m.Agent.Same(def) {
		data, _ := os.ReadFile(path)
		t.Errorf("read back %+v from:\n%s", m.Agent, data)
	}
}

func TestParseRoles(t *testing.T) {
	got, err := ParseRoles([]string{"verify=claude-code"}, []string{"explore=haiku", "verify = sonnet"}, []string{"verify.effort=medium"})
	if err != nil {
		t.Fatal(err)
	}
	if got["explore"].Model != "haiku" || got["verify"].Harness != "claude-code" || got["verify"].Model != "sonnet" || got["verify"].Config["effort"] != "medium" {
		t.Errorf("parsed: %+v", got)
	}
	if got, err := ParseRoles(nil, nil, nil); got != nil || err != nil {
		t.Errorf("nothing: %v %v", got, err)
	}
	for _, bad := range [][]string{{"", "verify", ""}, {"", "", "verify=x"}, {"", "", ".effort=x"}} {
		if _, err := ParseRoles(split(bad[0]), split(bad[1]), split(bad[2])); err == nil {
			t.Errorf("accepted %q", bad)
		}
	}
}

func split(s string) []string {
	if s == "" {
		return nil
	}
	return []string{s}
}

// flai owns the agent block of system-flow.yaml and nothing else of it.
func TestWriteAgentKeepsEverythingElse(t *testing.T) {
	path := filepath.Join(t.TempDir(), File)
	orig := "version: 1\nname: Harbour\n# a comment the operator wrote\nlayout:\n  design: design\n  docs: docs\n  wip: wip\ndashboard:\n  port: 4242\n"
	if err := os.WriteFile(path, []byte(orig), 0o644); err != nil {
		t.Fatal(err)
	}
	a := &Agent{Harness: "claude-code", Model: "claude-opus-5-5", Config: map[string]string{"effort": "high", "note": "yes"}}
	if err := WriteAgent(path, a); err != nil {
		t.Fatal(err)
	}
	m, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if m.Agent.Harness != "claude-code" || m.Agent.Model != "claude-opus-5-5" || m.Agent.Config["effort"] != "high" || m.Agent.Config["note"] != "yes" || m.Dashboard.Port != 4242 {
		t.Errorf("read back: %+v %+v", m.Agent, m.Dashboard)
	}
	data, _ := os.ReadFile(path)
	if !strings.HasPrefix(string(data), orig) || !strings.Contains(string(data), `note: "yes"`) {
		t.Errorf("written:\n%s", data)
	}
	// replaced, not appended twice, and removed when cleared
	if err := WriteAgent(path, &Agent{Model: "claude-sonnet-5"}); err != nil {
		t.Fatal(err)
	}
	data, _ = os.ReadFile(path)
	if strings.Count(string(data), "agent:") != 1 || strings.Contains(string(data), "claude-code") {
		t.Errorf("replaced:\n%s", data)
	}
	if err := WriteAgent(path, nil); err != nil {
		t.Fatal(err)
	}
	if data, _ = os.ReadFile(path); string(data) != orig {
		t.Errorf("cleared:\n%s", data)
	}
	if err := WriteAgent(path, &Agent{Harness: "-Not Valid"}); err == nil {
		t.Error("an invalid agent was written")
	}
}

// I-0468: an agent block in the middle of the manifest is rewritten where it
// stands, keeping its comments, the comments of the key after it, and the
// line of a field that says what it did; cleared, it goes and they stay.
func TestWriteAgentKeepsTheBlocksPlaceAndComments(t *testing.T) {
	path := filepath.Join(t.TempDir(), File)
	head := "version: 1\nname: Harbour\nlayout:\n  design: design\n  docs: docs\n  wip: wip\n# who works the stories\n"
	tail := "# how the planner plans\nplanning:\n  replan: true # on every edit\ndashboard:\n  port: 4242\n"
	block := "agent: # the default\n  harness: claude-code\n  model: claude-opus-5-5 # the strongest\n  config:\n    # how hard it thinks\n    effort: high\n"
	if err := os.WriteFile(path, []byte(head+block+tail), 0o644); err != nil {
		t.Fatal(err)
	}
	// the agent it already has: nothing changes
	same := &Agent{Harness: "claude-code", Model: "claude-opus-5-5", Config: map[string]string{"effort": "high"}}
	if err := WriteAgent(path, same); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(path); string(data) != head+block+tail {
		t.Errorf("the same agent rewrote the file:\n%s", data)
	}
	// another model: its line changes, every comment stays where it was
	other := &Agent{Harness: "claude-code", Model: "claude-sonnet-5", Config: map[string]string{"effort": "high"}}
	if err := WriteAgent(path, other); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(path)
	want := head + "agent: # the default\n  harness: claude-code\n  model: claude-sonnet-5 # the strongest\n  config:\n    # how hard it thinks\n    effort: high\n" + tail
	if string(data) != want {
		t.Errorf("another model:\n%s\nwant:\n%s", data, want)
	}
	m, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if m.Agent.Model != "claude-sonnet-5" || m.Agent.Config["effort"] != "high" || m.Dashboard.Port != 4242 {
		t.Errorf("read back: %+v %+v", m.Agent, m.Dashboard)
	}
	// cleared: the block goes, the lines around it stay
	if err := WriteAgent(path, nil); err != nil {
		t.Fatal(err)
	}
	if data, _ = os.ReadFile(path); string(data) != head+tail {
		t.Errorf("cleared:\n%s\nwant:\n%s", data, head+tail)
	}
}

// S-0510: the project's agent names an image layer, which counts as set,
// copies and compares, and is never carried by a merge into a story's agent
// or a strategic role's.
func TestAgentImage(t *testing.T) {
	def := &Agent{Harness: "claude-code", Model: "claude-opus-5-5", Image: &AgentImage{Layer: "images/agent/Dockerfile"}}
	if (&Agent{Image: &AgentImage{Layer: "Dockerfile"}}).IsZero() {
		t.Error("an agent with only an image is not empty")
	}
	if c := def.Clone(); !c.Same(def) || c.Image == def.Image {
		t.Errorf("clone shares or loses the image: %+v", c)
	}
	if def.Same(&Agent{Harness: "claude-code", Model: "claude-opus-5-5"}) || def.Same(&Agent{Harness: "claude-code", Model: "claude-opus-5-5", Image: &AgentImage{Layer: "other/Dockerfile"}}) {
		t.Error("Same does not compare images")
	}
	// S-0745: the args are compared, and copied rather than shared.
	withArgs := func(args map[string]string) *Agent {
		return &Agent{Image: &AgentImage{Layer: "Dockerfile", Args: args}}
	}
	for _, c := range []struct {
		name string
		a, b map[string]string
		same bool
	}{
		{"the same args", map[string]string{"GO_VERSION": "1.26.0"}, map[string]string{"GO_VERSION": "1.26.0"}, true},
		{"no args either side", nil, map[string]string{}, true},
		{"another value", map[string]string{"GO_VERSION": "1.26.0"}, map[string]string{"GO_VERSION": "1.25.0"}, false},
		{"another name", map[string]string{"GO_VERSION": "1.26.0"}, map[string]string{"GO": "1.26.0"}, false},
		{"args on one side", map[string]string{"GO_VERSION": "1.26.0"}, nil, false},
	} {
		if got := withArgs(c.a).Same(withArgs(c.b)); got != c.same {
			t.Errorf("%s: Same = %v, want %v", c.name, got, c.same)
		}
	}
	args := withArgs(map[string]string{"GO_VERSION": "1.26.0"})
	for name, c := range map[string]*Agent{"clone": args.Clone(), "OrBuiltin": args.OrBuiltin()} {
		c.Image.Args["GO_VERSION"] = "0"
		if args.Image.Args["GO_VERSION"] != "1.26.0" {
			t.Errorf("%s shares the args", name)
		}
		args.Image.Args["GO_VERSION"] = "1.26.0"
	}
	for _, c := range []struct {
		name string
		got  *Agent
	}{
		{"a story with nothing of its own", def.With(nil)},
		{"a story with a model of its own", def.With(&Agent{Model: "claude-sonnet-5"})},
		{"an override that names an image", (&Agent{Model: "claude-sonnet-5"}).With(def)},
	} {
		if c.got == nil || c.got.Image != nil || c.got.Harness != "claude-code" {
			t.Errorf("%s: %+v", c.name, c.got)
		}
	}
	if got := (&Agent{Image: def.Image}).With(nil); got != nil {
		t.Errorf("an agent of only an image merged into a story: %+v", got)
	}
}

// S-0510: agent.image.layer is a clean path inside the repository on one
// line, an image block sets it, and only the project's agent names one.
func TestAgentImageProblems(t *testing.T) {
	for _, c := range []struct {
		what  string
		layer *AgentImage
		want  string
	}{
		{"agent", &AgentImage{Layer: "flai/images/system-flow/Dockerfile"}, ""},
		{"agent", &AgentImage{Layer: "Dockerfile"}, ""},
		{"agent", &AgentImage{}, "agent image sets nothing; name a Dockerfile with layer"},
		{"agent", &AgentImage{Layer: "/srv/Dockerfile"}, `agent image layer "/srv/Dockerfile" is an absolute path`},
		{"agent", &AgentImage{Layer: "C:/images/Dockerfile"}, `agent image layer "C:/images/Dockerfile" is an absolute path`},
		{"agent", &AgentImage{Layer: "../other/Dockerfile"}, `agent image layer "../other/Dockerfile" leaves the repository`},
		{"agent", &AgentImage{Layer: ".."}, `agent image layer ".." leaves the repository`},
		{"agent", &AgentImage{Layer: "images//Dockerfile"}, `agent image layer "images//Dockerfile" is not a clean path`},
		{"agent", &AgentImage{Layer: "./Dockerfile"}, `agent image layer "./Dockerfile" is not a clean path`},
		{"agent", &AgentImage{Layer: `images\Dockerfile`}, `agent image layer "images\\Dockerfile" is not a clean path; write it with forward slashes`},
		{"agent", &AgentImage{Layer: "images/\nDockerfile"}, "agent image layer spans lines"},
		{"planning.agent", &AgentImage{Layer: "Dockerfile"}, "planning.agent image is the project's alone; name the layer under agent.image"},
		// S-0745, ADR-0295: args beside the layer, ARG names other than BASE,
		// with literal values on one line.
		{"agent", &AgentImage{Layer: "Dockerfile", Args: map[string]string{"GO_VERSION": "1.26.0", "_pnpm2": "10.34.5", "EMPTY": ""}}, ""},
		{"agent", &AgentImage{Layer: "Dockerfile", Args: map[string]string{"GO-VERSION": "1.26.0"}}, `agent image args name "GO-VERSION" is not a Dockerfile ARG name such as GO_VERSION`},
		{"agent", &AgentImage{Layer: "Dockerfile", Args: map[string]string{"2GO": "1"}}, `agent image args name "2GO" is not a Dockerfile ARG name`},
		{"agent", &AgentImage{Layer: "Dockerfile", Args: map[string]string{"BASE": "debian"}}, "agent image args set BASE, which flai sets to the harness image it builds the layer over; leave BASE out of agent.image.args"},
		{"agent", &AgentImage{Layer: "Dockerfile", Args: map[string]string{"GO_VERSION": "1.26.0\nRUN x"}}, "agent image args GO_VERSION spans lines; write its value in agent.image.args as one literal line"},
		{"agent", &AgentImage{Args: map[string]string{"GO_VERSION": "1.26.0"}}, "agent image args name no layer to build; name its Dockerfile with agent.image.layer"},
		{"agent", &AgentImage{Layer: "Dockerfile", Args: map[string]string{"Z-1": "", "BASE": "x", "A-1": ""}}, `agent image args set BASE, which flai sets to the harness image it builds the layer over; leave BASE out of agent.image.args; agent image args name "Z-1"`},
		{"agent", &AgentImage{Layer: "/srv/Dockerfile", Args: map[string]string{"BASE": "x"}}, `agent image layer "/srv/Dockerfile" is an absolute path`},
	} {
		got := strings.Join((&Agent{Image: c.layer}).problems(c.what), "; ")
		if c.want == "" && got != "" || !strings.Contains(got, c.want) {
			t.Errorf("%s %q %v: got %q, want %q", c.what, c.layer.Layer, c.layer.Args, got, c.want)
		}
	}
	// Each problem is reported by name, in order, the layer's first.
	got := (&Agent{Image: &AgentImage{Layer: "/srv/Dockerfile", Args: map[string]string{"Z-1": "", "BASE": "x", "A-1": ""}}}).problems("agent")
	if len(got) != 4 || !strings.Contains(got[0], "absolute path") || !strings.Contains(got[1], `"A-1"`) || !strings.Contains(got[2], "BASE") || !strings.Contains(got[3], `"Z-1"`) {
		t.Errorf("problems in order: %q", got)
	}
}

// S-0510: the image is written under the agent block, reads back as written,
// and stays when flai agent set or clear rewrites the block without one.
func TestWriteAgentKeepsTheImage(t *testing.T) {
	path := filepath.Join(t.TempDir(), File)
	orig := "version: 1\nname: Harbour\nlayout:\n  design: design\n  docs: docs\n  wip: wip\n"
	if err := os.WriteFile(path, []byte(orig), 0o644); err != nil {
		t.Fatal(err)
	}
	image := &AgentImage{Layer: "images/agent/Dockerfile"}
	argsImage := &AgentImage{Layer: "images/agent/Dockerfile", Args: map[string]string{"GO_VERSION": "1.26.0", "PNPM_VERSION": "10.34.5", "NODE": "true"}}
	for _, c := range []struct {
		name  string
		write *Agent
		want  *Agent
	}{
		{"only an image", &Agent{Image: image}, &Agent{Image: image}},
		{"an agent set without one", &Agent{Model: "claude-opus-5-5"}, &Agent{Model: "claude-opus-5-5", Image: image}},
		{"the agent cleared", nil, &Agent{Image: image}},
		{"another image", &Agent{Harness: "claude-code", Image: &AgentImage{Layer: "Dockerfile"}}, &Agent{Harness: "claude-code", Image: &AgentImage{Layer: "Dockerfile"}}},
		{"an image with args", &Agent{Image: argsImage}, &Agent{Image: argsImage}},
		{"an agent set beside args", &Agent{Model: "claude-opus-5-5"}, &Agent{Model: "claude-opus-5-5", Image: argsImage}},
	} {
		if err := WriteAgent(path, c.write); err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		m, err := Load(path)
		data, _ := os.ReadFile(path)
		if err != nil || !m.Agent.Same(c.want) || strings.Count(string(data), "image:") != 1 {
			t.Errorf("%s: read back %+v, %v, from:\n%s", c.name, m.Agent, err, data)
		}
	}
	for _, bad := range []*AgentImage{{Layer: "/abs/Dockerfile"}, {Layer: "Dockerfile", Args: map[string]string{"BASE": "x"}}} {
		if err := WriteAgent(path, &Agent{Image: bad}); err == nil {
			t.Errorf("an invalid image was written: %+v", bad)
		}
	}
}

// ADR-0368: auto_restarts is the project's agent's alone. It counts as set,
// is compared and copied, and is never carried into a story's agent or a
// strategic one; a story's own agent block that names it is refused, as is a
// strategic agent's, and the project's refuses a negative one.
func TestAgentAutoRestartsIsTheProjectsAlone(t *testing.T) {
	two, three := 2, 3
	def := &Agent{Harness: "claude-code", AutoRestarts: &two}
	if (&Agent{AutoRestarts: &two}).IsZero() {
		t.Error("an agent with only auto_restarts is not empty")
	}
	if c := def.Clone(); !c.Same(def) || c.AutoRestarts == def.AutoRestarts {
		t.Errorf("clone shares or loses auto_restarts: %+v", c)
	}
	if def.Same(&Agent{Harness: "claude-code"}) || def.Same(&Agent{Harness: "claude-code", AutoRestarts: &three}) {
		t.Error("Same does not compare auto_restarts")
	}
	for name, got := range map[string]*Agent{
		"a story with nothing of its own": def.With(nil),
		"a story with a model":            def.With(&Agent{Model: "claude-sonnet-5"}),
		"an override that names it":       (&Agent{Model: "claude-sonnet-5"}).With(def),
	} {
		if got == nil || got.AutoRestarts != nil || got.Harness != "claude-code" {
			t.Errorf("%s: %+v", name, got)
		}
	}
	if got := (&Agent{AutoRestarts: &two}).With(nil); got != nil {
		t.Errorf("an agent of only auto_restarts merged into a story: %+v", got)
	}

	if errs := def.Problems(); len(errs) != 0 {
		t.Errorf("the project's agent: %v", errs)
	}
	zero := 0
	if errs := (&Agent{AutoRestarts: &zero}).Problems(); len(errs) != 0 {
		t.Errorf("0 turns the restarts off: %v", errs)
	}
	neg := -1
	if err := (&Agent{AutoRestarts: &neg}).Validate(); err == nil || !strings.Contains(err.Error(), "agent.auto_restarts -1 is not a whole number of 0 or more") {
		t.Errorf("a negative one: %v", err)
	}
	if errs := (&Agent{Harness: "claude-code"}).StoryProblems(); len(errs) != 0 {
		t.Errorf("a story's agent without it: %v", errs)
	}
	err := def.ValidateStory()
	if err == nil || !strings.Contains(err.Error(), "agent auto_restarts is the project's alone, not a story's; set it with flai manifest set agent.auto_restarts") {
		t.Errorf("a story's agent that names it: %v", err)
	}
	if errs := def.problems("planning.agent"); !slices.ContainsFunc(errs, func(e string) bool {
		return strings.Contains(e, "planning.agent auto_restarts is the project's alone")
	}) {
		t.Errorf("the planner's agent that names it: %v", errs)
	}
}

// ADR-0368: flai agent set and flai agent clear keep the auto_restarts the
// file names, and write the one given.
func TestWriteAgentKeepsAutoRestarts(t *testing.T) {
	path := filepath.Join(t.TempDir(), File)
	orig := "version: 1\nname: Harbour\nlayout:\n  design: design\n  docs: docs\n  wip: wip\n"
	if err := os.WriteFile(path, []byte(orig), 0o644); err != nil {
		t.Fatal(err)
	}
	one, four := 1, 4
	image := &AgentImage{Layer: "images/agent/Dockerfile"}
	for _, c := range []struct {
		name  string
		write *Agent
		want  *Agent
	}{
		{"only auto_restarts", &Agent{AutoRestarts: &one}, &Agent{AutoRestarts: &one}},
		{"an agent set without it", &Agent{Model: "claude-opus-5-5"}, &Agent{Model: "claude-opus-5-5", AutoRestarts: &one}},
		{"the agent cleared", nil, &Agent{AutoRestarts: &one}},
		{"another value with an image", &Agent{Harness: "claude-code", Image: image, AutoRestarts: &four}, &Agent{Harness: "claude-code", Image: image, AutoRestarts: &four}},
		{"an agent set beside both", &Agent{Model: "claude-opus-5-5"}, &Agent{Model: "claude-opus-5-5", Image: image, AutoRestarts: &four}},
	} {
		if err := WriteAgent(path, c.write); err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		m, err := Load(path)
		data, _ := os.ReadFile(path)
		if err != nil || !m.Agent.Same(c.want) || strings.Count(string(data), "auto_restarts:") != 1 {
			t.Errorf("%s: read back %+v, %v, from:\n%s", c.name, m.Agent, err, data)
		}
	}
}

// ADR-0372 § 4: enabled false turns an agent or a role off. Absent or true
// is on and says nothing: it is not set, not written, and the same as
// absent. It is compared and copied, and With never carries it, the agent's
// or a role's, so a role that said only enabled is left out of the merge. A
// story's own agent block is refused it, and so is a role's under a block
// other than the project's agent.
func TestAgentEnabled(t *testing.T) {
	on, off := true, false
	if !(*Agent)(nil).IsEnabled() || !(&Agent{}).IsEnabled() || !(&Agent{Enabled: &on}).IsEnabled() || (&Agent{Enabled: &off}).IsEnabled() {
		t.Error("IsEnabled: nil and true are on, false is off")
	}
	if !(Role{}).IsEnabled() || (Role{Enabled: &off}).IsEnabled() {
		t.Error("a role's IsEnabled")
	}
	if !(&Agent{Enabled: &on}).IsZero() || (&Agent{Enabled: &off}).IsZero() || !(Role{Enabled: &on}).IsZero() || (Role{Enabled: &off}).IsZero() {
		t.Error("IsZero: enabled true says nothing, false is set")
	}
	def := &Agent{Harness: "Claude Code (Default)", Enabled: &off, Roles: map[string]Role{"explore": {Enabled: &off}, "verify": {Model: "sonnet", Enabled: &off}}}
	if c := def.Clone(); !c.Same(def) || c.Enabled == def.Enabled || c.Roles["verify"].Enabled == def.Roles["verify"].Enabled {
		t.Errorf("clone shares or loses enabled: %+v", c)
	}
	if def.Same(&Agent{Harness: "Claude Code (Default)", Roles: def.Roles}) || !(&Agent{Harness: "x", Enabled: &on}).Same(&Agent{Harness: "x"}) {
		t.Error("Same compares enabled, true as absent")
	}
	if def.Same(&Agent{Harness: "Claude Code (Default)", Enabled: &off, Roles: map[string]Role{"explore": {Enabled: &off}, "verify": {Model: "sonnet"}}}) {
		t.Error("Same compares a role's enabled")
	}
	for name, got := range map[string]*Agent{
		"a story with nothing of its own": def.With(nil),
		"a story with a model":            def.With(&Agent{Model: "claude-sonnet-5"}),
		"an override that names it":       (&Agent{Harness: "Claude Code (Default)"}).With(def),
	} {
		if got == nil || got.Enabled != nil || got.Harness != "Claude Code (Default)" {
			t.Errorf("%s: %+v", name, got)
			continue
		}
		if _, ok := got.Roles["explore"]; ok || got.Roles["verify"].Model != "sonnet" || got.Roles["verify"].Enabled != nil {
			t.Errorf("%s: roles %+v", name, got.Roles)
		}
		if errs := got.StoryProblems(); len(errs) != 0 {
			t.Errorf("%s: a story made with it is refused: %v", name, errs)
		}
	}
	if got := (&Agent{Enabled: &off, Roles: map[string]Role{"verify": {Enabled: &off}}}).With(nil); got != nil {
		t.Errorf("an agent of only enabled merged into a story: %+v", got)
	}

	if errs := def.Problems(); len(errs) != 0 {
		t.Errorf("the project's agent: %v", errs)
	}
	for _, key := range []string{"planning.agent", "orchestration.agent", "analysis.agent", "digest.agent", "roles.reviewer.agent"} {
		if errs := (&Agent{Enabled: &off}).problems(key); len(errs) != 0 {
			t.Errorf("%s enabled false: %v", key, errs)
		}
		errs := (&Agent{Roles: map[string]Role{"verify": {Enabled: &off}}}).problems(key)
		if len(errs) != 1 || !strings.Contains(errs[0], key+" role verify enabled is the project's agent's alone; turn the verify sub-agent off with flai manifest set agent.roles.verify.enabled false") {
			t.Errorf("%s role enabled: %v", key, errs)
		}
	}
	if errs := (&Agent{Harness: "claude-code"}).StoryProblems(); len(errs) != 0 {
		t.Errorf("a story's agent without it: %v", errs)
	}
	for _, story := range []*Agent{{Harness: "claude-code", Enabled: &off}, {Harness: "claude-code", Enabled: &on}} {
		err := story.ValidateStory()
		if err == nil || !strings.Contains(err.Error(), "agent enabled is not a story's: a story is kept from its agent with harness: none, and the project's story agent is turned off with flai manifest set agent.enabled false in system-flow.yaml") {
			t.Errorf("a story's agent that names enabled %v: %v", *story.Enabled, err)
		}
	}
	err := (&Agent{Roles: map[string]Role{"verify": {Model: "sonnet", Enabled: &off}}}).ValidateStory()
	if err == nil || !strings.Contains(err.Error(), "agent role verify enabled is not a story's: the verify sub-agent is turned off for every story with flai manifest set agent.roles.verify.enabled false") {
		t.Errorf("a story's role that names enabled: %v", err)
	}
}

// ADR-0372 § 4: enabled reads back from each agent block of the manifest,
// written false only, the project's agent's roles' too; KeyedAgents lists
// the blocks by key, without a built-in role's roles.<name>.agent.
func TestEnabledReadsBackFromEveryAgentBlock(t *testing.T) {
	data := "version: 1\nname: demo\nlayout:\n  design: d\n  docs: docs\n  wip: wip\n" +
		"agent:\n  harness: Claude Code (Default)\n  enabled: false\n  roles:\n    explore:\n      enabled: false\n    verify:\n      model: sonnet\n" +
		"planning:\n  agent:\n    enabled: false\n" +
		"orchestration:\n  agent:\n    model: claude-sonnet-5\n    enabled: true\n" +
		"analysis:\n  agent:\n    enabled: false\n" +
		"digest:\n  agent:\n    harness: \"Claude Code (fast)\"\n    enabled: false\n" +
		"roles:\n  reviewer:\n    agent:\n      enabled: false\n"
	m := loaded(t, []byte(data))
	got := map[string]bool{}
	var keys []string
	for _, k := range m.KeyedAgents() {
		keys = append(keys, k.Key)
		got[k.Key] = k.Agent.IsEnabled()
	}
	if want := []string{"agent", "planning.agent", "orchestration.agent", "analysis.agent", "digest.agent", "roles.reviewer.agent"}; !slices.Equal(keys, want) {
		t.Errorf("keys %v, want %v", keys, want)
	}
	for key, on := range map[string]bool{"agent": false, "planning.agent": false, "orchestration.agent": true, "analysis.agent": false, "digest.agent": false, "roles.reviewer.agent": false} {
		if got[key] != on {
			t.Errorf("%s on = %v, want %v", key, got[key], on)
		}
	}
	if m.Agent.Roles["explore"].IsEnabled() || !m.Agent.Roles["verify"].IsEnabled() || m.Digest.Agent.Harness != "Claude Code (fast)" {
		t.Errorf("the project's agent: %+v", m.Agent)
	}
	if errs := m.settingsProblems(); len(errs) != 0 {
		t.Errorf("a manifest with every block off: %v", errs)
	}
	block := AgentBlock(m.Agent, "")
	if want := "agent:\n  harness: \"Claude Code (Default)\"\n  enabled: false\n  roles:\n    explore:\n      enabled: false\n    verify:\n      model: sonnet\n"; block != want {
		t.Errorf("block:\n%s\nwant:\n%s", block, want)
	}
	if block := AgentBlock(m.Orchestration.Agent, ""); strings.Contains(block, "enabled") {
		t.Errorf("enabled true is written:\n%s", block)
	}
	if ks := (Manifest{Roles: map[string]RoleSettings{"planner": {Agent: &Agent{Model: "x"}}}}).KeyedAgents(); len(ks) != 0 {
		t.Errorf("a built-in role's roles.<name>.agent is listed: %+v", ks)
	}
}

// ADR-0372 § 4: flai agent set and flai agent clear keep the enabled the file
// names, the agent's and each role's, since With, which flai agent set builds
// from, never carries it; and write the one given.
func TestWriteAgentKeepsEnabled(t *testing.T) {
	path := filepath.Join(t.TempDir(), File)
	orig := "version: 1\nname: Harbour\nlayout:\n  design: design\n  docs: docs\n  wip: wip\n"
	if err := os.WriteFile(path, []byte(orig), 0o644); err != nil {
		t.Fatal(err)
	}
	off := false
	offRoles := map[string]Role{"verify": {Enabled: &off}}
	for _, c := range []struct {
		name  string
		write *Agent
		want  *Agent
	}{
		{"only enabled", &Agent{Enabled: &off, Roles: offRoles}, &Agent{Enabled: &off, Roles: offRoles}},
		{"an agent set without it", &Agent{Harness: "Claude Code (Default)"}, &Agent{Harness: "Claude Code (Default)", Enabled: &off, Roles: offRoles}},
		{"a role set without it", &Agent{Harness: "Claude Code (Default)", Roles: map[string]Role{"verify": {Model: "sonnet"}}}, &Agent{Harness: "Claude Code (Default)", Enabled: &off, Roles: map[string]Role{"verify": {Model: "sonnet", Enabled: &off}}}},
		{"the agent cleared", nil, &Agent{Enabled: &off, Roles: offRoles}},
	} {
		if err := WriteAgent(path, c.write); err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		m, err := Load(path)
		data, _ := os.ReadFile(path)
		if err != nil || !m.Agent.Same(c.want) {
			t.Errorf("%s: read back %+v, %v, from:\n%s", c.name, m.Agent, err, data)
		}
	}
}
