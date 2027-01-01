package hostapi

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/roles"
)

// S-0748, ADR-0304: a permission's calls name a to condition with the state
// it names, as the role file writes it, by the old name or the new.
func TestADefinedRolesPermissionNamesTheStateItsToConditionNames(t *testing.T) {
	p := harbour(t)
	dir := filepath.Join(p.Root, "design", "workflows", "roles")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	file := strings.Replace(reviewerRole, "permissions: []", "permissions:\n  - setting: roles.reviewer.permissions.publish\n    tools: [{call: item_move, when: {to: backlog}}]\n    commands: [{call: flai move, when: to-backlog}]", 1)
	if err := os.WriteFile(filepath.Join(dir, "reviewer.md"), []byte(file), 0o644); err != nil {
		t.Fatal(err)
	}
	got := DefinedRoleSettings(p.Root, manifest.Manifest{})
	if len(got) != 3 || got[2].Name != "reviewer" || len(got[2].Settings) == 0 {
		t.Fatalf("want the baseline delegate and merger, then the reviewer and its settings, got %+v", got)
	}
	s := got[2].Settings[len(got[2].Settings)-1]
	if want := []string{"item_move when {to: backlog}", "flai move when {to: backlog}"}; s.Key != "roles.reviewer.permissions.publish" || !slices.Equal(s.Allows, want) {
		t.Errorf("the permission: %+v, want it to allow %v", s, want)
	}
}

// ADR-0433 §4: the dashboard is given the delegate's nine classes after its
// agent, schedule, and wait, each a switch that is on when unset, with what it
// covers, and with its value only while it is off; and is given them for no
// other role.
func TestTheDelegateAloneIsListedWithItsClassesOfDecision(t *testing.T) {
	covers := [][2]string{
		{"design", "A choice in an ADR, a plan, or a design document"},
		{"scope", "What a story covers, and what is left to another"},
		{"waivers", "A criterion that goes to review unticked"},
		{"protected_paths", "A permission prompt for a path Claude Code protects, and the acceptance of a story that changes one"},
		{"figures", "A cost of delay input, an estimate, or a limit"},
		{"spend", "Money: a paid service, a price, or a budget"},
		{"host", "Software or configuration on your machine, and your settings"},
		{"outside", "An act outside the repository: a message, a publish, or a change in another service"},
		{"routine", "Anything else, such as an order of steps, a retry, or a sync"},
	}
	p := harbour(t)
	dir := filepath.Join(p.Root, "design", "workflows", "roles")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "reviewer.md"), []byte(scheduledReviewer), 0o644); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(p.Root, "system-flow.yaml")
	head, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, append(head, "roles:\n  delegate:\n    permissions:\n      spend: false\n      host: true\n"...), 0o644); err != nil {
		t.Fatal(err)
	}
	m, err := manifest.Load(file)
	if err != nil {
		t.Fatal(err)
	}
	listed := false
	for _, r := range DefinedRoleSettings(p.Root, m) {
		if r.Name != roles.Delegate {
			for _, s := range r.Settings {
				if _, perm, ok := strings.Cut(s.Key, ".permissions."); ok && slices.Contains(manifest.DelegateClassNames(), perm) {
					t.Errorf("%s is listed with the class %s", r.Name, s.Key)
				}
			}
			continue
		}
		listed = true
		if len(r.Settings) != 3+len(covers) {
			t.Fatalf("the delegate has %d settings, want its agent, schedule, and wait, then its %d classes: %+v", len(r.Settings), len(covers), r.Settings)
		}
		for i, c := range covers {
			s := r.Settings[3+i]
			if s.Key != "roles.delegate.permissions."+c[0] || s.Kind != manifest.KindBoolean || s.Default != "true" || !slices.Equal(s.Values, []string{"true", "false"}) {
				t.Errorf("class %d: %+v, want the switch %s, on when unset", i, s, c[0])
			}
			if want := c[1] + ". Off, the delegate leaves such a thread to you."; s.Meaning != want {
				t.Errorf("%s means %q, want %q", c[0], s.Meaning, want)
			}
			out, err := json.Marshal(s)
			if err != nil {
				t.Fatal(err)
			}
			if off := c[0] == "spend"; s.Set != off || strings.Contains(string(out), `"value":false`) != off || strings.Contains(string(out), `"value":true`) {
				t.Errorf("%s is given as %s, want a value, false, only while it is off", c[0], out)
			}
		}
	}
	if !listed {
		t.Error("the delegate is not listed")
	}
}
