package mcpserver

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/guard"
	"github.com/bytepunx/system-flow/flai/internal/mergequeue"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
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

// undoneNotes is the path the story's branch undoes of main's change in
// undoneQueueFixture, and the line main added there.
const undoneNotes, undoneLine = "notes.txt", "Nothing else reads the keys yet."

// undoneQueueFixture is queueFixture with accept_reviews on and
// keep_removals on when keep says so, whose story's branch, rebased onto
// notes.txt, lacks the line main added to it since, as I-0415's rewrite of
// main's sentence did, recorded as undone in the story's record; the
// narrative's ## Decisions holds decisions. It returns the fixture and the
// branch's head, where flai verify passed.
func undoneQueueFixture(t *testing.T, keep bool, decisions string) (*fixture, string) {
	t.Helper()
	f, _ := queueFixture(t, true)
	f.repo.Manifest.Orchestration.Permissions.KeepRemovals = keep
	root, wt := f.repo.Root, f.repo.WorktreePath(f.story.ID)
	notes := filepath.Join(root, undoneNotes)
	if err := os.WriteFile(notes, []byte("# Notes\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitIn(t, root, "add", undoneNotes)
	gitIn(t, root, "commit", "-q", "-m", "notes")
	gitIn(t, wt, "rebase", "-q", "main")
	oldBase := gitIn(t, root, "rev-parse", "main")
	if err := os.WriteFile(notes, []byte("# Notes\n"+undoneLine+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitIn(t, root, "commit", "-q", "-am", "the keys")
	rec := storygit.UndoneRecord{Story: f.story.ID, Paths: []storygit.UndoneEntry{{Undone: storygit.Undone{Path: undoneNotes, Lines: []string{undoneLine}, OldBase: oldBase}, FoundAt: t0}}}
	data, err := json.Marshal(rec)
	if err != nil {
		t.Fatal(err)
	}
	path := storygit.UndoneRecordPath(f.repo.CacheDir(), f.story.ID)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	narrative := f.repo.NarrativePath(f.story.ID)
	text, err := os.ReadFile(narrative)
	if err != nil || !strings.Contains(string(text), "## Decisions\n") {
		t.Fatalf("the narrative must have ## Decisions: %v\n%s", err, text)
	}
	if err := os.WriteFile(narrative, []byte(strings.Replace(string(text), "## Decisions\n", "## Decisions\n\n"+decisions+"\n", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	head := gitIn(t, root, "rev-parse", "story/"+f.story.ID)
	if err := verify.SaveReport(f.repo, verify.Report{Story: f.story.ID, Commit: head, Passed: true}); err != nil {
		t.Fatal(err)
	}
	return f, head
}

// queueAddKeeping calls queue_add on f's story at head with keeps, each
// path and its reason.
func queueAddKeeping(t *testing.T, f *fixture, head string, keeps ...[2]string) (map[string]any, string) {
	t.Helper()
	var kr []map[string]string
	for _, k := range keeps {
		kr = append(kr, map[string]string{"path": k[0], "reason": k[1]})
	}
	args := map[string]any{"story": f.story.ID, "verified": head, "evidence": "Verdict: pass\n- 1: `flai/internal/mcpserver/x.go`"}
	if kr != nil {
		args["keep_removals"] = kr
	}
	return f.call(t, "queue_add", args)
}

// I-0415, ADR-0322 §5: with keep_removals on, queue_add enqueues a story
// whose branch undoes main's change to a path its narrative names under
// ## Decisions, keeping that removal, and records the keep with the entry;
// without the keep the queue refuses the story as undone_main.
func TestQueueAddKeepsARemovalTheNarrativeNames(t *testing.T) {
	t.Parallel()
	f, head := undoneQueueFixture(t, true, "- The story rewrites main's sentence in "+undoneNotes+".")
	if _, failed := queueAddKeeping(t, f, head); !strings.Contains(failed, "undone_main: story/"+f.story.ID+" undoes the main branch's change to "+undoneNotes) {
		t.Fatalf("without a keep the enqueue must be refused for the undone path, as in I-0415: %q", failed)
	}
	out, failed := queueAddKeeping(t, f, head, [2]string{undoneNotes, "the story's narrative records the rewrite"})
	if failed != "" {
		t.Fatal(failed)
	}
	if out["changed"] != true {
		t.Errorf("the change: %v", out)
	}
	st, err := mergequeue.ReadState(f.repo.CacheDir())
	if err != nil {
		t.Fatal(err)
	}
	want := []mergequeue.KeptRemoval{{Path: undoneNotes, Reason: "the story's narrative records the rewrite"}}
	if en, ok := st.EnqueuedAs(f.story.ID); !ok || !slices.Equal(en.KeepRemovals, want) || en.Verified != head {
		t.Errorf("enqueued %+v, want the keep %+v recorded", st.Enqueued, want)
	}
}

// ADR-0322 §1, §2, §5: queue_add refuses the orchestrator's keep, writing
// nothing, while keep_removals is off, for a path the narrative's
// ## Decisions does not name, for a path the story's record does not hold,
// and for a blank reason.
func TestQueueAddRefusesAKeepAsTheOrchestratorsAcceptanceWould(t *testing.T) {
	t.Parallel()
	off, head := undoneQueueFixture(t, false, "- The story rewrites "+undoneNotes+".")
	if _, failed := queueAddKeeping(t, off, head, [2]string{undoneNotes, "rewritten"}); !strings.Contains(failed, "only with orchestration.permissions.keep_removals, which is off") || !strings.Contains(failed, "ADR-0155's rule holds") {
		t.Errorf("keep_removals off: %q", failed)
	}
	unnamed, head2 := undoneQueueFixture(t, true, "- The story rewrites docs/other.md.")
	if _, failed := queueAddKeeping(t, unnamed, head2, [2]string{undoneNotes, "rewritten"}); !strings.Contains(failed, "only while the narrative of "+unnamed.story.ID+" names the path under ## Decisions") || !strings.Contains(failed, "does not name it under ## Decisions") {
		t.Errorf("a path the narrative does not name: %q", failed)
	}
	f, head3 := undoneQueueFixture(t, true, "- The story rewrites "+undoneNotes+" and other.txt.")
	if _, failed := queueAddKeeping(t, f, head3, [2]string{undoneNotes, "rewritten"}, [2]string{"other.txt", "rewritten"}); !strings.Contains(failed, "--keep-removal other.txt names a path story/"+f.story.ID+" does not undo of the main branch's changes: its record holds only "+undoneNotes) {
		t.Errorf("a path the record does not hold: %q", failed)
	}
	if _, failed := queueAddKeeping(t, f, head3, [2]string{undoneNotes, " "}); !strings.Contains(failed, "the reason for keeping the removal at "+undoneNotes+" is blank") {
		t.Errorf("a blank reason: %q", failed)
	}
	if _, failed := queueAddKeeping(t, f, head3, [2]string{undoneNotes, "a"}, [2]string{"./" + undoneNotes, "b"}); !strings.Contains(failed, "the keep of the removal at "+undoneNotes+" is given twice") {
		t.Errorf("a path given twice: %q", failed)
	}
	for _, x := range []*fixture{off, unnamed, f} {
		if _, err := os.Stat(mergequeue.StatePath(x.repo.CacheDir())); err == nil {
			t.Error("a refused queue_add wrote the state")
		}
	}
}
