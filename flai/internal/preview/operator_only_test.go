package preview

import (
	"errors"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/agreement"
)

// S-1137: what cannot be read counts as no agreement, and as a change of the
// delegate's settings, for everyone but the operator, and the blocker says why.
func TestWhatCannotBeReadHoldsTheStory(t *testing.T) {
	at := time.Date(2027, 1, 1, 8, 0, 0, 0, time.UTC)
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	repo, s := forgeRepo(t, "local", at)
	file := filepath.Join(repo.MainRoot, "system-flow.yaml")
	m, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, append(m, "orchestration:\n  permissions:\n    accept_reviews: true\n"...), 0o644); err != nil {
		t.Fatal(err)
	}
	only := "story/" + s.ID + " changes paths Claude Code protects, .mcp.json, so only the operator (alex) accepts " + s.ID + ", whatever the orchestrator judges (ADR-0106)"
	for _, c := range []struct {
		name string
		on   func() (bool, error)
		want string // of the blocker on protected paths
	}{
		{"nothing to read the host action with", nil, only},
		{"the host action off", func() (bool, error) { return false, nil }, only},
		{"a configuration that does not parse", func() (bool, error) { return false, errors.New("parse the configuration: bad") }, only + "; cannot tell whether the host action delegate is on, so it counts as off: parse the configuration: bad"},
	} {
		opts := AcceptOptions{Orchestrator: true, DelegateOn: c.on}
		res := &Acceptance{Protected: []string{".mcp.json"}}
		o := readOperatorsOnly(noGit{}, repo, s, opts, res, log)
		o.fill(repo, s, "orchestrator", opts, res)
		held := map[string]string{}
		for _, b := range o.orchestratorHeld(repo, s) {
			held[b.Code] = b.Message
		}
		if held[BlockProtectedPaths] != c.want || res.Agreement != nil {
			t.Errorf("%s: %q, %+v", c.name, held[BlockProtectedPaths], res.Agreement)
		}
		if !strings.Contains(held[BlockDelegateSettings], "cannot tell whether "+s.ID+" changes the delegate's settings: ") {
			t.Errorf("%s: the settings git cannot read: %q", c.name, held[BlockDelegateSettings])
		}
		if !strings.HasPrefix(res.OperatorOnly, "only the operator (alex) accepts "+s.ID+": flai cannot tell whether its branch changes the delegate's settings (ADR-0433 §7), and its branch changes paths Claude Code protects") {
			t.Errorf("%s: who accepts it: %q", c.name, res.OperatorOnly)
		}
	}
	// nobody asked, and git cannot say whether anyone may
	opts := AcceptOptions{Orchestrator: true, DelegateOn: func() (bool, error) { return true, nil }}
	o := readOperatorsOnly(noGit{}, repo, s, opts, &Acceptance{Protected: []string{".mcp.json"}}, log)
	if b := o.orchestratorHeld(repo, s); o.agreed != nil || o.askable || !strings.HasPrefix(b[0].Message, only+"; cannot tell ") {
		t.Errorf("git that cannot be read: %+v", b)
	}
}

// S-1137: the sentence names each thing that leaves the story to the operator,
// and an agreement takes the protected paths out of it.
func TestTheSentenceNamesWhatIsTheOperators(t *testing.T) {
	stands := &agreement.Standing{State: agreement.Stands}
	const wf, key = "design/workflows/board.md", "roles.delegate.after"
	for want, o := range map[string]operatorsOnly{
		"": {protected: []string{".mcp.json"}, agreed: stands},
		"only the operator (alex) accepts S-1: its branch changes the workflow file design/workflows/board.md (ADR-0301 §7) and paths Claude Code protects":                                                                                  {protected: []string{".mcp.json"}, workflowFile: wf},
		"only the operator (alex) accepts S-1: its branch changes the workflow file design/workflows/board.md (ADR-0301 §7)":                                                                                                                 {protected: []string{".mcp.json"}, workflowFile: wf, agreed: stands},
		"only the operator (alex) accepts S-1: its branch changes the workflow file design/workflows/board.md (ADR-0301 §7), the delegate's settings roles.delegate.after in system-flow.yaml (ADR-0433 §7), and paths Claude Code protects": {protected: []string{".mcp.json"}, workflowFile: wf, settings: []string{key}},
		"only the operator (alex) accepts S-1: flai cannot tell whether its branch changes the delegate's settings (ADR-0433 §7)":                                                                                                            {settingsErr: errors.New("git")},
	} {
		if got := o.sentence("alex", "S-1"); got != want {
			t.Errorf("got %q\nwant %q", got, want)
		}
	}
}
