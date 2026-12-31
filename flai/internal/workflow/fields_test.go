package workflow

import (
	"maps"
	"slices"
	"testing"
)

// S-0806: Fields lists the keys of the front matter and of each mapping in
// it from the types the file decodes into, ADR-0312's keys among them and
// ADR-0359's when in verify (S-0917), so that front-matter-fields.txt
// carries them and a release that adds them raises flai.minimum. S-1109: the
// names of the rules are among them, so a release that adds a rule does too
// (ADR-0427).
func TestFieldsAreTheDecodersKeys(t *testing.T) {
	f := Fields()
	names := slices.Sorted(maps.Keys(f))
	if want := []string{"workflow", "workflow.state", "workflow.state.runs", "workflow.timer", "workflow.timer.point", "workflow.timer.point.edge", "workflow.transition", "workflow.transition.rule", "workflow.transition.rule.names", "workflow.transition.verify", "workflow.verify_at"}; !slices.Equal(names, want) {
		t.Errorf("mappings %v, want %v", names, want)
	}
	for name, want := range map[string][]string{
		"workflow":                       {"states", "status", "timers", "title", "transitions", "updated", "verify_at"},
		"workflow.state":                 {"aliases", "initial", "kind", "limit", "name", "order", "runs", "title", "types"},
		"workflow.state.runs":            {"kluster", "suites"},
		"workflow.transition":            {"by", "effects", "from", "rules", "to", "types", "verify"},
		"workflow.transition.rule":       {"rule", "severity"},
		"workflow.transition.rule.names": {"after-done", "children-closed", "clean-worktree", "criteria-present", "criteria-ticked", "has-task", "kluster-verified", "no-open-question", "not-blocked", "not-draft", "not-held", "parent-open", "reason-given", "rebased", "task-after", "verified"},
		"workflow.transition.verify":     {"severity", "suites", "when"},
		"workflow.timer":                 {"counts", "from", "name", "sum", "title", "to", "types", "until"},
		"workflow.timer.point":           {"first", "last"},
		"workflow.timer.point.edge":      {"kind"},
		"workflow.verify_at":             {"batch", "ci", "publish"},
	} {
		if !slices.Equal(f[name], want) {
			t.Errorf("%s: %v, want %v", name, f[name], want)
		}
	}
	if Vocabulary[0].Name != RuleCriteriaPresent {
		t.Errorf("Fields reordered the vocabulary, whose first rule is now %s", Vocabulary[0].Name)
	}
}
