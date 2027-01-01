package preview

import (
	"errors"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/agreement"
	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/gittest"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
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
		o := readOperatorsOnly(noGit{}, repo, s, opts, res.Protected, "", "HEAD", log)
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
	o := readOperatorsOnly(noGit{}, repo, s, opts, []string{".mcp.json"}, "", "HEAD", log)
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

// S-1137 criterion 8: in a project that is a folder of its repository, a
// workflow file changed after the agreement still holds the orchestrator.
func TestTheWorkflowFileHoldsAProjectInAFolder(t *testing.T) {
	if testing.Short() {
		t.Skip("integration: runs real git")
	}
	gittest.Identity(t, "t", "t@t")
	top := t.TempDir()
	root := filepath.Join(top, "sub")
	git := func(args ...string) string {
		t.Helper()
		out, err := (execx.System{}).Run(top, "git", args...)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	write := func(rel, text string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(filepath.Join(root, rel)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, rel), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("system-flow.yaml", "version: 1\nname: t\nkey: t\nowner: alex\nlayout:\n  design: design\n  docs: docs\n  wip: wip\norchestration:\n  permissions:\n    accept_reviews: true\n")
	git("init", "-q", "-b", "main")
	git("add", "-A")
	git("commit", "-q", "-m", "chore: one")
	repo, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	at := time.Date(2027, 1, 1, 8, 0, 0, 0, time.UTC)
	s, err := repo.Create(workitem.NewOptions{Type: workitem.Story, Title: "S", Owner: "alex", Now: at})
	if err != nil {
		t.Fatal(err)
	}
	s.Status = workitem.Review
	if err := repo.Save(s); err != nil {
		t.Fatal(err)
	}
	branch := "story/" + s.ID
	git("branch", branch)
	// the main branch is the one the main checkout is on
	change := func(rel, text string) {
		t.Helper()
		git("checkout", "-q", branch)
		write(rel, text)
		git("add", "--", "sub/"+rel)
		git("commit", "-q", "-m", "feat: "+rel)
		git("checkout", "-q", "main")
	}
	change(".mcp.json", "{}\n")
	th, err := agreement.Ask(execx.System{}, repo, threads.NewOptions{Title: "May it land?", On: s.ID, Author: "orchestrator", Text: "It adds a server.", Now: at})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := agreement.Agree(execx.System{}, repo, th.ID, git("rev-parse", branch), threads.DecideOptions{Verdict: "It may land.", Reason: "I read it."}, at.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	opts := AcceptOptions{Orchestrator: true, DelegateOn: func() (bool, error) { return true, nil }}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	if err := RefuseLanding(execx.System{}, repo, s, "orchestrator", opts, git("rev-parse", branch), log); err != nil {
		t.Errorf("with the agreement: %v", err)
	}
	agreed := git("rev-parse", branch)
	change("design/workflows/board.md", "another board\n")
	// it is the commit given that is judged, and not the branch's head
	if err := RefuseLanding(execx.System{}, repo, s, "orchestrator", opts, agreed, log); err != nil {
		t.Errorf("the commit before the workflow file changed: %v", err)
	}
	if err := RefuseLanding(execx.System{}, repo, s, "orchestrator", opts, git("rev-parse", branch), log); err == nil || !strings.Contains(err.Error(), "changes the workflow file sub/design/workflows/board.md") {
		t.Errorf("with the workflow file changed since: %v", err)
	}
	if !ChangesWorkflowFile(execx.System{}, repo, s.ID) {
		t.Error("the operator's acceptance is told that the workflow file changes")
	}
	res, err := AcceptWith(execx.System{}, repo, s, "orchestrator", at.Add(time.Hour), log, opts)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.ContainsFunc(res.OrchestratorBlockers, func(b Blocker) bool { return b.Code == BlockWorkflowFile }) || res.WorkflowFile != "sub/design/workflows/board.md" {
		t.Errorf("the preview: %q, %+v", res.WorkflowFile, res.OrchestratorBlockers)
	}
	if err := RefuseLanding(execx.System{}, repo, s, "alex", AcceptOptions{}, branch, log); err != nil {
		t.Errorf("the operator: %v", err)
	}
	if err := RefuseLanding(noGit{}, repo, s, "orchestrator", opts, branch, log); err == nil || !strings.Contains(err.Error(), "is not merged: cannot read") {
		t.Errorf("git that cannot be read: %v", err)
	}
}
