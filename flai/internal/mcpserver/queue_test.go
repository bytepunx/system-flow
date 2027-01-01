package mcpserver

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/agreement"
	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/guard"
	"github.com/bytepunx/system-flow/flai/internal/hostapi"
	"github.com/bytepunx/system-flow/flai/internal/mergequeue"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/verify"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// queueFixture is verifyFixture served to the orchestrator, with its story
// in review, accept_reviews on when permit says so, a change to a file under
// the story's touches committed on its branch, and flai verify passed at
// its head, which head is: a story the merge queue finds eligible.
func queueFixture(t *testing.T, permit bool) (f *fixture, head string) {
	t.Helper()
	f, _, git := verifyFixtureWith(t, func(o *Options) { o.Agent, o.Role = workitem.ActivityOrchestrator, guard.RoleOrchestrate })
	f.repo.Manifest.Orchestration.Permissions.AcceptReviews = permit
	wt := f.repo.WorktreePath(f.story.ID)
	file := filepath.Join(wt, "flai", "internal", "mcpserver", "x.go")
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte("package mcpserver\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	git(wt, "add", "-A")
	git(wt, "commit", "-q", "-m", "feat: x")
	for _, st := range []string{workitem.Ready, workitem.InProgress, workitem.Done} {
		if _, err := f.repo.Transition(f.task, st, "alex", "", t0); err != nil {
			t.Fatal(err)
		}
	}
	story, err := f.repo.Get(f.story.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.repo.Transition(story, workitem.Review, "alex", "", t0); err != nil {
		t.Fatal(err)
	}
	head = gitIn(t, f.repo.Root, "rev-parse", "story/"+f.story.ID)
	if err := verify.SaveReport(f.repo, verify.Report{Story: f.story.ID, Commit: head, Passed: true}); err != nil {
		t.Fatal(err)
	}
	return f, head
}

// S-0403 criterion 1: queue_add enqueues a story in review as the
// orchestrator, recording the commit its verifier checked and its evidence
// as given, and answers the change.
func TestQueueAddEnqueuesWithTheOrchestratorsEvidence(t *testing.T) {
	t.Parallel()
	f, head := queueFixture(t, true)
	evidence := "Verdict: pass\n- 1: `flai/internal/mcpserver/x.go`"
	out, failed := f.call(t, "queue_add", map[string]any{"story": f.story.ID, "verified": head, "evidence": evidence})
	if failed != "" {
		t.Fatal(failed)
	}
	if out["action"] != "add" || out["story"] != f.story.ID || out["changed"] != true || out["by"] != workitem.ActivityOrchestrator {
		t.Errorf("the change: %v", out)
	}
	st, err := mergequeue.ReadState(f.repo.CacheDir())
	if err != nil {
		t.Fatal(err)
	}
	if len(st.Enqueued) != 1 {
		t.Fatalf("enqueued %+v", st.Enqueued)
	}
	if e := st.Enqueued[0]; e.Story != f.story.ID || e.By != workitem.ActivityOrchestrator || e.Verified != head || e.Evidence != evidence || !e.At.Equal(*f.clock) {
		t.Errorf("enqueued %+v", e)
	}
}

// S-0403 criterion 1: queue_add is refused, and nothing written, while
// accept_reviews is off, for evidence that leaves a criterion out or names
// no changed file for it, and for a verified commit that is not the head.
func TestQueueAddRefusesAsTheOrchestratorsAcceptanceWould(t *testing.T) {
	t.Parallel()
	off, head := queueFixture(t, false)
	good := "Verdict: pass\n- 1: `flai/internal/mcpserver/x.go`"
	if _, failed := off.call(t, "queue_add", map[string]any{"story": off.story.ID, "verified": head, "evidence": good}); !strings.Contains(failed, "only with orchestration.permissions.accept_reviews, which is off") {
		t.Errorf("accept_reviews off: %q", failed)
	}
	f, head := queueFixture(t, true)
	main := gitIn(t, f.repo.Root, "rev-parse", "main")
	for name, c := range map[string]struct{ verified, evidence, want string }{
		"criterion missing": {head, "Verdict: pass\n- 2: `flai/internal/mcpserver/x.go`", "criterion_unevidenced: the evidence has no item for acceptance criterion 1 (works)"},
		"file unchanged":    {head, "Verdict: pass\n- 1: `flai/internal/mcpserver/y.go`", "criterion_unevidenced: the evidence for acceptance criterion 1 (works) names no file the branch changes"},
		"no verdict":        {head, "- 1: `flai/internal/mcpserver/x.go`", "the evidence has no Verdict line"},
		"not the head":      {"main", good, "unverified: --verified " + main[:12] + " is not the head of story/" + f.story.ID},
	} {
		_, failed := f.call(t, "queue_add", map[string]any{"story": f.story.ID, "verified": c.verified, "evidence": c.evidence})
		if !strings.Contains(failed, c.want) {
			t.Errorf("%s: %q, want %q", name, failed, c.want)
		}
	}
	for _, x := range []*fixture{off, f} {
		if _, err := os.Stat(mergequeue.StatePath(x.repo.CacheDir())); err == nil {
			t.Error("a refused queue_add wrote the state")
		}
	}
}

// S-1137 criteria 3 and 10: queue_add enqueues a story that changes a path
// Claude Code protects once the delegate agreed, with its host action on, and
// none that changes the delegate's settings.
func TestQueueAddTakesTheDelegatesAgreement(t *testing.T) {
	t.Parallel()
	on := false
	f, _, git := verifyFixtureWith(t, func(o *Options) {
		o.Agent, o.Role = workitem.ActivityOrchestrator, guard.RoleOrchestrate
		o.HostAction = func(action, _ string) (bool, error) { return on && action == hostapi.ActionDelegate, nil }
	})
	manifestFile := filepath.Join(f.repo.Root, "system-flow.yaml")
	m, err := os.ReadFile(manifestFile)
	if err != nil {
		t.Fatal(err)
	}
	m = append(m, "orchestration:\n  permissions:\n    accept_reviews: true\n"...)
	if err := os.WriteFile(manifestFile, m, 0o644); err != nil {
		t.Fatal(err)
	}
	git(f.repo.Root, "commit", "-q", "-m", "chore: accept reviews", "--", "system-flow.yaml")
	git(f.repo.WorktreePath(f.story.ID), "rebase", "-q", "main")
	f.repo.Manifest.Orchestration.Permissions.AcceptReviews = true
	wt := f.repo.WorktreePath(f.story.ID)
	commit := func(rel, text string) string {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(filepath.Join(wt, rel)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(wt, rel), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		git(wt, "add", "-A")
		git(wt, "commit", "-q", "-m", "feat: x")
		head := gitIn(t, f.repo.Root, "rev-parse", "story/"+f.story.ID)
		if err := verify.SaveReport(f.repo, verify.Report{Story: f.story.ID, Commit: head, Passed: true}); err != nil {
			t.Fatal(err)
		}
		return head
	}
	commit("flai/internal/mcpserver/x.go", "package mcpserver\n")
	head := commit("flai/internal/mcpserver/.mcp.json", "{}\n")
	for _, st := range []string{workitem.Ready, workitem.InProgress, workitem.Done} {
		if _, err := f.repo.Transition(f.task, st, "alex", "", t0); err != nil {
			t.Fatal(err)
		}
	}
	story, err := f.repo.Get(f.story.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.repo.Transition(story, workitem.Review, "alex", "", t0); err != nil {
		t.Fatal(err)
	}
	add := func() string {
		t.Helper()
		_, failed := f.call(t, "queue_add", map[string]any{"story": f.story.ID, "verified": head, "evidence": "Verdict: pass\n- 1: `flai/internal/mcpserver/x.go`"})
		return failed
	}
	if failed := add(); !strings.Contains(failed, "protected_paths: story/"+f.story.ID+" changes paths Claude Code protects, flai/internal/mcpserver/.mcp.json, so only the operator") {
		t.Errorf("the host action off: %q", failed)
	}
	on = true
	if failed := add(); !strings.Contains(failed, "nobody asked the delegate") {
		t.Errorf("nobody asked: %q", failed)
	}
	th, err := agreement.Ask(execx.System{}, f.repo, threads.NewOptions{Title: "May it land?", On: f.story.ID, Author: "orchestrator", Text: "It adds a server.", Now: t0})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := agreement.Agree(execx.System{}, f.repo, th.ID, head, threads.DecideOptions{Verdict: "It may land.", Reason: "I read it."}, t0.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if _, err := threads.Resolve(f.repo, th.ID, "orchestrator", "The delegate agreed.", t0.Add(2*time.Minute)); err != nil {
		t.Fatal(err)
	}
	agreed := head
	head = commit("system-flow.yaml", string(m)+"roles:\n  delegate:\n    after: 1h\n")
	if failed := add(); !strings.Contains(failed, "delegate_settings: ") || !strings.Contains(failed, "roles.delegate.after") || strings.Contains(failed, "protected_paths: ") {
		t.Errorf("with the delegate's settings changed: %q", failed)
	}
	git(wt, "reset", "-q", "--hard", agreed)
	head = agreed
	if err := verify.SaveReport(f.repo, verify.Report{Story: f.story.ID, Commit: head, Passed: true}); err != nil {
		t.Fatal(err)
	}
	if failed := add(); failed != "" {
		t.Errorf("once the delegate agreed: %q", failed)
	}
}
