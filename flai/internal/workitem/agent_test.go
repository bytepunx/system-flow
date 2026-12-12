package workitem

import (
	"os"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/manifest"
)

// S-0103: a story created while the project has a default agent gets a copy
// in its front matter; what is given for the story wins over it.
func TestAStoryGetsTheProjectsAgent(t *testing.T) {
	r := newProject(t)
	plain := mustCreate(t, r, Story, "Before any default", "")
	if plain.Agent != nil {
		t.Fatalf("no default, no agent: %+v", plain.Agent)
	}
	data, _ := os.ReadFile(plain.Path)
	if strings.Contains(string(data), "agent:") {
		t.Errorf("an item with no agent writes no agent key, so an older flai still reads it:\n%s", data)
	}

	r.Manifest.Agent = &manifest.Agent{Harness: "claude-code", Model: "claude-opus-5-5", Config: map[string]string{"effort": "high"}}
	s := mustCreate(t, r, Story, "With the default", "")
	if s.Agent.Harness != "claude-code" || s.Agent.Model != "claude-opus-5-5" || s.Agent.Config["effort"] != "high" {
		t.Errorf("copied: %+v", s.Agent)
	}
	over, err := r.Create(NewOptions{Type: Story, Title: "Overridden", Owner: "alex", Now: t0, Agent: &manifest.Agent{Model: "claude-sonnet-5", Config: map[string]string{"max_turns": "20"}}})
	if err != nil {
		t.Fatal(err)
	}
	if over.Agent.Harness != "claude-code" || over.Agent.Model != "claude-sonnet-5" || over.Agent.Config["effort"] != "high" || over.Agent.Config["max_turns"] != "20" {
		t.Errorf("overridden: %+v", over.Agent)
	}
	// read back from the file, as every other flai command sees it
	back, err := r.Get(over.ID)
	if err != nil {
		t.Fatal(err)
	}
	if back.Agent.Model != "claude-sonnet-5" || back.Agent.Config["max_turns"] != "20" {
		t.Errorf("read back: %+v", back.Agent)
	}
	// a changed default does not change stories already made
	r.Manifest.Agent = &manifest.Agent{Model: "other"}
	if again, _ := r.Get(s.ID); again.Agent.Model != "claude-opus-5-5" {
		t.Errorf("an existing story changed with the default: %+v", again.Agent)
	}

	// epics and tasks carry none
	if _, err := r.Create(NewOptions{Type: Epic, Title: "E", Owner: "alex", Now: t0, Agent: &manifest.Agent{Model: "x"}}); err == nil {
		t.Error("an epic was given an agent")
	}
	e := mustCreate(t, r, Epic, "Epic with a project default", "")
	if e.Agent != nil {
		t.Errorf("an epic got the default: %+v", e.Agent)
	}
	e.Agent = &manifest.Agent{Model: "x"}
	if err := e.Validate(); err == nil || !strings.Contains(err.Error(), "only a story carries an agent") {
		t.Errorf("validate an epic with an agent: %v", err)
	}
}

// S-0189: a story gets the default's roles, merged with its own role by role,
// and writes and reads them back as they were.
func TestAStoryGetsTheProjectsRoles(t *testing.T) {
	r := newProject(t)
	r.Manifest.Agent = &manifest.Agent{Harness: "claude-code", Model: "claude-opus-5-5", Roles: map[string]manifest.Role{"explore": {Model: "haiku"}, "verify": {Model: "sonnet"}}}
	s, err := r.Create(NewOptions{Type: Story, Title: "With roles", Owner: "alex", Now: t0, Agent: &manifest.Agent{Roles: map[string]manifest.Role{"verify": {Model: "opus", Config: map[string]string{"effort": "high"}}}}})
	if err != nil {
		t.Fatal(err)
	}
	want := &manifest.Agent{Harness: "claude-code", Model: "claude-opus-5-5", Roles: map[string]manifest.Role{"explore": {Model: "haiku"}, "verify": {Model: "opus", Config: map[string]string{"effort": "high"}}}}
	back, err := r.Get(s.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !back.Agent.Same(want) {
		data, _ := os.ReadFile(s.Path)
		t.Errorf("read back %s from:\n%s", back.Agent, data)
	}
	data, _ := os.ReadFile(s.Path)
	if !strings.Contains(string(data), "agent:\n  harness: claude-code\n  model: claude-opus-5-5\n  roles:\n    explore:\n      model: haiku\n    verify:\n      model: opus\n      config:\n        effort: high\n") {
		t.Errorf("written:\n%s", data)
	}
}

// ADR-0261: with neither the story, the project, nor the host's command
// naming a harness, a story starts with flai's built-in default under its own
// words; with a command set it names none, so the command starts it; a story
// or a project that names a harness keeps it.
func TestStartAgentOfFallsBackToTheBuiltinWithNoCommand(t *testing.T) {
	r := newProject(t)
	if r.Manifest.Agent != nil {
		t.Fatalf("the fixture has a default: %+v", r.Manifest.Agent)
	}
	bare := mustCreate(t, r, Story, "No agent anywhere", "")
	if got := r.StartAgentOf(bare, false); !got.Same(&manifest.Agent{Harness: "claude-code"}) {
		t.Errorf("no agent, no default, no command: %+v", got)
	}
	if got := r.StartAgentOf(bare, true); got != nil {
		t.Errorf("no agent, no default, a command: %+v", got)
	}
	if again, err := r.Get(bare.ID); err != nil || again.Agent != nil {
		t.Errorf("the story was written: %+v, %v", again, err)
	}
	if got := r.StartAgentOf(nil, false); got != nil {
		t.Errorf("no item: %+v", got)
	}

	modelOnly := &Item{ID: "S-9001", Type: Story, Agent: &manifest.Agent{Model: "claude-sonnet-5"}}
	if got := r.StartAgentOf(modelOnly, false); !got.Same(&manifest.Agent{Harness: "claude-code", Model: "claude-sonnet-5"}) {
		t.Errorf("only a model, no command: %+v", got)
	}
	if got := r.StartAgentOf(modelOnly, true); !got.Same(&manifest.Agent{Model: "claude-sonnet-5"}) {
		t.Errorf("only a model, a command: %+v", got)
	}

	named := &Item{ID: "S-9002", Type: Story, Agent: &manifest.Agent{Harness: "none"}}
	for _, cmd := range []bool{false, true} {
		if got := r.StartAgentOf(named, cmd); !got.Same(&manifest.Agent{Harness: "none"}) {
			t.Errorf("harness none, command %v: %+v", cmd, got)
		}
	}

	r.Manifest.Agent = &manifest.Agent{Harness: "command"}
	if got := r.StartAgentOf(bare, false); !got.Same(&manifest.Agent{Harness: "command"}) {
		t.Errorf("the project names a harness: %+v", got)
	}
}

// S-0573, ADR-0251: a story whose agent names no harness starts with the
// project's default as it is now, under what its own agent does say; one that
// names a harness keeps its own whole.
func TestAgentOfFallsBackToTheDefaultForAStoryThatNamesNoHarness(t *testing.T) {
	r := newProject(t)
	bare := mustCreate(t, r, Story, "Made before any default", "")
	if bare.Agent != nil {
		t.Fatalf("no default, no agent: %+v", bare.Agent)
	}
	if got := r.AgentOf(bare); got != nil {
		t.Errorf("no agent and no default: %+v", got)
	}
	if got := r.AgentOf(nil); got != nil {
		t.Errorf("no item: %+v", got)
	}

	// the default is set after the story was made, so creation copied nothing
	r.Manifest.Agent = &manifest.Agent{
		Harness: "claude-code",
		Model:   "claude-opus-5-5",
		Config:  map[string]string{"effort": "high"},
		Roles:   map[string]manifest.Role{"explore": {Model: "haiku"}},
	}
	got := r.AgentOf(bare)
	if got == nil || got.Harness != "claude-code" || got.Model != "claude-opus-5-5" || got.Config["effort"] != "high" || got.Roles["explore"].Model != "haiku" {
		t.Errorf("no agent, a default: %+v", got)
	}
	if again, err := r.Get(bare.ID); err != nil || again.Agent != nil {
		t.Errorf("the story was written: %+v, %v", again, err)
	}

	modelOnly := &Item{ID: "S-9001", Type: Story, Agent: &manifest.Agent{Model: "claude-sonnet-5", Config: map[string]string{"max_turns": "20"}}}
	got = r.AgentOf(modelOnly)
	if got == nil || got.Harness != "claude-code" || got.Model != "claude-sonnet-5" || got.Config["effort"] != "high" || got.Config["max_turns"] != "20" {
		t.Errorf("only a model: %+v", got)
	}
	if modelOnly.Agent.Harness != "" || len(modelOnly.Agent.Config) != 1 {
		t.Errorf("the story's own agent was changed: %+v", modelOnly.Agent)
	}

	for _, harness := range []string{"claude-code", "none"} {
		own := &manifest.Agent{Harness: harness, Model: "claude-sonnet-5"}
		named := &Item{ID: "S-9002", Type: Story, Agent: own}
		got := r.AgentOf(named)
		if !got.Same(&manifest.Agent{Harness: harness, Model: "claude-sonnet-5"}) {
			t.Errorf("harness %s: %+v", harness, got)
		}
		if len(got.Config) != 0 || len(got.Roles) != 0 {
			t.Errorf("harness %s took the default's config or roles: %+v", harness, got)
		}
	}
}

// ADR-0368: a story never gets the project's agent.auto_restarts, and a
// story whose own agent names one is refused.
func TestAStoryTakesNoAutoRestarts(t *testing.T) {
	r := newProject(t)
	three := 3
	r.Manifest.Agent = &manifest.Agent{Harness: "claude-code", AutoRestarts: &three}
	s := mustCreate(t, r, Story, "With the default", "")
	if s.Agent == nil || s.Agent.Harness != "claude-code" || s.Agent.AutoRestarts != nil {
		t.Fatalf("copied: %+v", s.Agent)
	}
	if data, _ := os.ReadFile(s.Path); strings.Contains(string(data), "auto_restarts") {
		t.Errorf("the story's file names auto_restarts:\n%s", data)
	}
	s.Agent.AutoRestarts = &three
	if err := s.Validate(); err == nil || !strings.Contains(err.Error(), "agent auto_restarts is the project's alone, not a story's") {
		t.Errorf("validate a story whose agent names auto_restarts: %v", err)
	}
}
