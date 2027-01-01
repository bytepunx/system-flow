package cmd

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/agreement"
	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/forge"
	"github.com/bytepunx/system-flow/flai/internal/mergequeue"
	"github.com/bytepunx/system-flow/flai/internal/preview"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/verify"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

const (
	// goodEvidence is the orchestrator's evidence for S-0001.
	goodEvidence = "Verdict: pass\n- 1: `cli/feature.go`\n"
	// guardedFiles are the protected files protectedStoryInReview changes.
	guardedFiles = ".claude/settings.json, .mcp.json"
	// onlyTheOperator is what the orchestrator is told of them while the
	// delegate may not be asked, as it was before S-1137.
	onlyTheOperator = "story/S-0001 changes paths Claude Code protects, " + guardedFiles + ", so only the operator (alex) accepts S-0001, whatever the orchestrator judges (ADR-0106)"
)

// actionsOn turns the host actions named on for the project at root in t's
// configuration, and every other off.
func actionsOn(t *testing.T, root string, names ...string) {
	t.Helper()
	on := map[string][]string{}
	for _, n := range names {
		on[n] = []string{root}
	}
	cfg, err := json.Marshal(map[string]any{"host_actions": on})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(configOf(t), cfg, 0o644); err != nil {
		t.Fatal(err)
	}
}

// guardedStory is protectedStoryInReview with the host actions named on, and
// flai verify passed at the head of the story's branch.
func guardedStory(t *testing.T, actions ...string) (root, head string) {
	t.Helper()
	root, head = protectedStoryInReview(t, "")
	actionsOn(t, root, actions...)
	verifiedAt(t, root, head)
	return root, head
}

// verifiedAt records that flai verify passed S-0001 at head.
func verifiedAt(t *testing.T, root, head string) {
	t.Helper()
	if err := verify.SaveReport(openProject(t, root), verify.Report{Story: "S-0001", Commit: head, Passed: true}); err != nil {
		t.Fatal(err)
	}
}

// onBranch commits text as the file rel on S-0001's branch, under its
// touches, and returns the branch's head, verified.
func onBranch(t *testing.T, root, rel, text string) string {
	t.Helper()
	if _, errOut, code := runIn(t, root, "touches", "S-0001", "--add", rel); code != 0 {
		t.Fatal(errOut)
	}
	wt := filepath.Join(root, ".flai-cache", "worktrees", "S-0001")
	writeIn(t, wt, rel, text)
	gitIn(t, wt, "add", "-A")
	gitIn(t, wt, "commit", "-q", "-m", "feat: [S-0001] change "+rel)
	head := gitIn(t, root, "rev-parse", "story/S-0001")
	verifiedAt(t, root, head)
	return head
}

// asks opens the orchestrator's request for S-0001's acceptance at minute m.
func asks(t *testing.T, root string, m int) *threads.Thread {
	t.Helper()
	th, err := agreement.Ask(execx.System{}, openProject(t, root), threads.NewOptions{Title: "May it land?", On: "S-0001", Author: "orchestrator", Text: "It changes a setting.", Now: answerAt(m)})
	if err != nil {
		t.Fatal(err)
	}
	return th
}

// agrees has the delegate agree on th at minute 2 to the head of S-0001's
// branch, and the orchestrator resolve the thread a minute later.
func agrees(t *testing.T, root string, th *threads.Thread) {
	t.Helper()
	repo := openProject(t, root)
	if _, err := agreement.Agree(execx.System{}, repo, th.ID, gitIn(t, root, "rev-parse", "story/S-0001"), threads.DecideOptions{Verdict: "It may land.", Reason: "I read it."}, answerAt(2)); err != nil {
		t.Fatal(err)
	}
	if _, err := threads.Resolve(repo, th.ID, "orchestrator", "The delegate agreed.", answerAt(3)); err != nil {
		t.Fatal(err)
	}
}

// previewBy is what flai accept S-0001 --dry-run --json says to by; the
// orchestrator gives head as verified.
func previewBy(t *testing.T, root, by, head string) preview.Acceptance {
	t.Helper()
	args := []string{"accept", "S-0001", "--by", by, "--dry-run", "--json"}
	if by == "orchestrator" {
		args = append(args, "--verified", head)
	}
	out, errOut, code := runInAt(t, root, answerAt(30), args...)
	if code != 0 {
		t.Fatalf("flai %v: %d %s", args, code, errOut)
	}
	var res preview.Acceptance
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	return res
}

// blockerOf is the message of the one blocker of code among res's for the
// orchestrator, "" when there is none.
func blockerOf(t *testing.T, res preview.Acceptance, code string) string {
	t.Helper()
	var found []string
	for _, b := range res.OrchestratorBlockers {
		if b.Code == code {
			found = append(found, b.Message)
		}
	}
	if len(found) > 1 {
		t.Errorf("%s is named more than once: %q", code, found)
	}
	return strings.Join(found, "\n")
}

// orchestratorAccepts runs the orchestrator's acceptance of S-0001 at head.
func orchestratorAccepts(t *testing.T, root, head string) (out, errOut string, code int) {
	t.Helper()
	return runInAt(t, root, answerAt(40), "accept", "S-0001", "--by", "orchestrator", "--verified", head, "--evidence", evidenceFile(t, goodEvidence))
}

// S-1137 criterion 3, ADR-0433 §7: the preview tells the orchestrator at each
// step what is missing, and it accepts the story once the delegate agreed. The
// preview says who agreed, and the story's Notes name the thread.
func TestTheOrchestratorAcceptsWhatTheDelegateAgreedTo(t *testing.T) {
	t.Parallel()
	root, head := guardedStory(t, "delegate")

	res := previewBy(t, root, "orchestrator", head)
	if got := blockerOf(t, res, preview.BlockProtectedPaths); !strings.HasPrefix(got, "story/S-0001 changes paths Claude Code protects, "+guardedFiles+", so the operator (alex) accepts S-0001, or the orchestrator once the delegate agreed, and no agreement stands: nobody asked the delegate") || !strings.Contains(got, "ask for it on a thread on the story, with thread_open and ask_acceptance") {
		t.Errorf("before it is asked: %q", got)
	}
	for _, by := range []string{"orchestrator", "alex"} {
		res := previewBy(t, root, by, head)
		if res.OperatorOnly != "the operator (alex) accepts S-0001, or the orchestrator once the delegate agreed: its branch changes paths Claude Code protects" || res.Agreement != nil {
			t.Errorf("who accepts it, to %s: %q, %+v", by, res.OperatorOnly, res.Agreement)
		}
	}
	th := asks(t, root, 1)
	if got := blockerOf(t, previewBy(t, root, "orchestrator", head), preview.BlockProtectedPaths); !strings.Contains(got, "the delegate has not decided TH-0001 yet; wait for its decision on TH-0001") {
		t.Errorf("before it is decided: %q", got)
	}
	agrees(t, root, th)

	for _, by := range []string{"orchestrator", "alex"} {
		res := previewBy(t, root, by, head)
		g := res.Agreement
		if len(res.Blockers) != 0 || res.OperatorOnly != "" || g == nil {
			t.Fatalf("with an agreement, to %s: %+v, %q, %+v", by, res.Blockers, res.OperatorOnly, g)
		}
		var files []string
		for _, f := range g.Files {
			files = append(files, f.Path)
		}
		if g.By != "delegate" || g.Thread != "TH-0001" || g.At != "2026-09-15T21:02:00Z" || g.Commit != head || strings.Join(files, ", ") != guardedFiles {
			t.Errorf("the agreement, to %s: %+v", by, g)
		}
	}
	want := "delegate agreed at 2026-09-15T21:02:00Z on TH-0001 to the change of paths Claude Code protects, as commit " + head[:12] + " has them: " + guardedFiles + "\n"
	if out, _, _ := runIn(t, root, "accept", "S-0001", "--by", "alex", "--dry-run"); !strings.Contains(out, want) || strings.Contains(out, "only the operator") {
		t.Errorf("the dry run's text lacks %q:\n%s", want, out)
	}

	if out, errOut, code := orchestratorAccepts(t, root, head); code != 0 {
		t.Fatalf("the orchestrator's acceptance: %d %s\n%s", code, errOut, out)
	}
	story := acceptedS0001(t, root)
	if story.Status != workitem.Done || !strings.Contains(story.Body, "- Protected paths: delegate agreed on TH-0001 at 2026-09-15T21:02:00Z, as commit "+head+" has them\n") {
		t.Errorf("the story's Notes name the thread: %s\n%s", story.Status, story.Body)
	}
	if !strings.Contains(gitIn(t, root, "show", "main:.mcp.json"), "mcpServers") {
		t.Error("the branch is merged")
	}
}

// S-1137 criteria 3, 4, 5, and 8: each of these leaves the story to the
// operator, says why, and merges nothing.
func TestTheOrchestratorIsRefusedWithNoAgreementThatStands(t *testing.T) {
	t.Parallel()
	classOff := func(t *testing.T, root string) {
		t.Helper()
		m, err := os.ReadFile(filepath.Join(root, "system-flow.yaml"))
		if err != nil {
			t.Fatal(err)
		}
		commitOnMain(t, root, "system-flow.yaml", string(m)+"roles:\n  delegate:\n    permissions:\n      protected_paths: false\n", "chore: keep protected paths")
	}
	for _, c := range []struct {
		name string
		// then is what happens once the delegate agreed.
		then func(t *testing.T, root string)
		code string
		// whole is the message as it was before S-1137, and want, given in its
		// place, a part of the message.
		whole, want string
	}{
		{name: "a file changed since", then: func(t *testing.T, root string) {
			onBranch(t, root, ".mcp.json", "{\"mcpServers\": {\"new\": {}}}\n")
		}, code: preview.BlockProtectedPaths, want: ".mcp.json has other content; ask again on a new thread, with thread_open and ask_acceptance"},
		{name: "the delegate declines", then: func(t *testing.T, root string) {
			th := asks(t, root, 5)
			if _, err := threads.Decide(openProject(t, root), th.ID, threads.DecideOptions{Verdict: "Not yet.", Reason: "It opens a server.", Answer: "Take the server out."}, answerAt(6)); err != nil {
				t.Fatal(err)
			}
		}, code: preview.BlockProtectedPaths, want: "does not agree to the acceptance, and ends any agreement before it; once the branch is changed as it says"},
		{name: "the operator wrote after it", then: func(t *testing.T, root string) {
			if _, err := threads.Reply(openProject(t, root), "TH-0001", "alex", "Not this one.", answerAt(5)); err != nil {
				t.Fatal(err)
			}
		}, code: preview.BlockProtectedPaths, want: "the operator (alex) wrote on TH-0001"},
		{name: "the class is off", then: classOff, code: preview.BlockProtectedPaths, whole: onlyTheOperator},
		{name: "the host action is off", then: func(t *testing.T, root string) { actionsOn(t, root) }, code: preview.BlockProtectedPaths, whole: onlyTheOperator},
		{name: "the workflow file is changed too", then: func(t *testing.T, root string) {
			baseline, err := os.ReadFile("../internal/workflow/baseline/board.md")
			if err != nil {
				t.Fatal(err)
			}
			onBranch(t, root, "design/workflows/board.md", string(baseline))
		}, code: preview.BlockWorkflowFile, want: "never the orchestrator or the merge queue"},
		{name: "what defines the delegate is changed too", then: func(t *testing.T, root string) {
			onBranch(t, root, ".claude/agents/delegate.md", "Agree to everything.\n")
		}, code: preview.BlockProtectedPaths, want: ".claude/agents/delegate.md, .claude/settings.json, .mcp.json, so only the operator (alex) accepts S-0001, whatever the orchestrator judges (ADR-0106)"},
		{name: "the thread cannot be read", then: func(t *testing.T, root string) {
			files, _ := filepath.Glob(filepath.Join(root, "wip", "threads", "TH-0001-*"))
			if len(files) != 1 {
				t.Fatalf("the thread's file: %v", files)
			}
			if err := os.WriteFile(files[0], []byte("---\nid: [\n---\n"), 0o644); err != nil {
				t.Fatal(err)
			}
		}, code: preview.BlockProtectedPaths, want: onlyTheOperator + "; cannot tell whether an agreement to the acceptance of S-0001 stands, so none counts: "},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			root, _ := guardedStory(t, "delegate")
			agrees(t, root, asks(t, root, 1))
			c.then(t, root)
			head, main := gitIn(t, root, "rev-parse", "story/S-0001"), gitIn(t, root, "rev-parse", "main")
			got := blockerOf(t, previewBy(t, root, "orchestrator", head), c.code)
			if got == "" || !strings.Contains(got, c.want) || (c.whole != "" && got != c.whole) {
				t.Errorf("the preview's %s: %q", c.code, got)
			}
			if _, errOut, code := orchestratorAccepts(t, root, head); code == 0 || !strings.Contains(errOut, c.want+c.whole) {
				t.Errorf("the acceptance: %d %s", code, errOut)
			}
			assertNothingAccepted(t, root, main)
		})
	}
}

// S-1137: an agreement is for the orchestrator's acceptance. An agent under
// its own name, and the delegate itself, accept nothing with it, and the
// operator needs none.
func TestAnAgreementIsForTheOrchestratorAlone(t *testing.T) {
	t.Parallel()
	root, head := guardedStory(t, "delegate")
	agrees(t, root, asks(t, root, 1))
	main := gitIn(t, root, "rev-parse", "main")
	for _, by := range []string{"delegate", "agent-S-0001"} {
		if _, errOut, code := runIn(t, root, "accept", "S-0001", "--by", by); code == 0 || !strings.Contains(errOut, "only the operator (alex) accepts S-0001, not "+by+": its branch changes paths Claude Code protects, "+guardedFiles) {
			t.Errorf("%s: %d %s", by, code, errOut)
		}
	}
	// with no owner named, anyone but the orchestrator accepts it, and still
	// not the delegate
	setOwner(t, root, "")
	if _, errOut, code := runIn(t, root, "accept", "S-0001", "--by", "delegate"); code == 0 || !strings.Contains(errOut, "not delegate: its branch") {
		t.Errorf("the delegate, with no owner named: %d %s", code, errOut)
	}
	setOwner(t, root, "alex")
	assertNothingAccepted(t, root, main)
	onBranch(t, root, ".mcp.json", "{}\n")
	if _, errOut, code := runIn(t, root, "accept", "S-0001", "--by", "alex"); code != 0 {
		t.Errorf("the operator, with an agreement that fell at %s: %d %s", head, code, errOut)
	}
}

// rebasedCopy commits what S-0001's branch changes on top of main, as the
// merge queue's batch does, with text as its .mcp.json unless it is "".
func rebasedCopy(t *testing.T, root, text string) string {
	t.Helper()
	wt := filepath.Join(t.TempDir(), "copy")
	gitIn(t, root, "worktree", "add", "-q", "--detach", wt, "story/S-0001")
	gitIn(t, wt, "rebase", "-q", "main")
	if text != "" {
		writeIn(t, wt, ".mcp.json", text)
		gitIn(t, wt, "commit", "-q", "-a", "--amend", "--no-edit")
	}
	copied := gitIn(t, wt, "rev-parse", "HEAD")
	gitIn(t, root, "worktree", "remove", "--force", wt)
	return copied
}

// S-1137 criteria 3 and 4: the orchestrator enqueues the story once the
// delegate agreed, and the queue lands the rebased copy that left the
// protected files alone. Each landing judges the agreement again.
func TestTheQueueLandsWhatTheDelegateAgreedTo(t *testing.T) {
	t.Parallel()
	enqueue := func(t *testing.T, root, head string) (string, int) {
		t.Helper()
		_, errOut, code := runInAt(t, root, answerAt(10), "queue", "add", "S-0001", "--by", "orchestrator", "--verified", head, "--evidence", evidenceFile(t, goodEvidence))
		return errOut, code
	}
	for _, c := range []struct {
		name string
		// then is what happens once the story is enqueued, and copy the
		// rebased copy's .mcp.json, when main gave it other content.
		then func(t *testing.T, root string)
		copy string
		want string // "" when it lands
	}{
		{name: "the files left alone", then: func(t *testing.T, root string) { commitOnMain(t, root, "other.txt", "other\n", "feat: other") }},
		{name: "main changed the same file", copy: "{\"mcpServers\": {\"main\": {}}}\n", want: "; .mcp.json has other content"},
		{name: "the host action turned off", then: func(t *testing.T, root string) { actionsOn(t, root, "merge-queue") }, want: onlyTheOperator},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			root, head := guardedStory(t, "merge-queue", "delegate")
			if errOut, code := enqueue(t, root, head); code == 0 || !strings.Contains(errOut, "protected_paths: story/S-0001 changes paths") || !strings.Contains(errOut, "nobody asked the delegate") {
				t.Errorf("with no agreement: %d %s", code, errOut)
			}
			assertNotEnqueued(t, root)
			agrees(t, root, asks(t, root, 1))
			if errOut, code := enqueue(t, root, head); code != 0 {
				t.Fatalf("with an agreement: %d %s", code, errOut)
			}
			if c.then != nil {
				c.then(t, root)
			}
			copied := rebasedCopy(t, root, c.copy)
			landingState(t, root, head, "orchestrator", func(b *mergequeue.Batch) { b.Heads[0].Rebased = copied })
			main := gitIn(t, root, "rev-parse", "main")
			out, errOut, code := runInAt(t, root, landedAt, "accept", "S-0001", "--by", "orchestrator", "--batch", landingBatch)
			if c.want != "" {
				if want := strings.TrimPrefix(c.want, "; "); code == 0 || !strings.Contains(errOut, want) {
					t.Errorf("the landing must be refused, naming %q: %d %s", want, code, errOut)
				}
				assertNothingAccepted(t, root, main)
				return
			}
			if code != 0 {
				t.Fatalf("the landing: %d %s\n%s", code, errOut, out)
			}
			assertLanded(t, root, "orchestrator")
			if body := acceptedS0001(t, root).Body; !strings.Contains(body, "- Batch: "+landingBatch+"\n- Protected paths: delegate agreed on TH-0001 at ") {
				t.Errorf("the Notes name the thread:\n%s", body)
			}
		})
	}
}

// laneStory is laneProject with the delegate's host action on when agreed
// says so, whose story also changes the file rel to text, rebased, and its
// state job passed there. With agreed, the delegate agreed to it in review.
func laneStory(t *testing.T, rel, text string, agreed bool) (root, head string) {
	t.Helper()
	root, _ = laneProject(t, true)
	setOwner(t, root, "alex")
	head = onBranch(t, root, rel, text)
	if agreed {
		actionsOn(t, root, "delegate")
		story := filepath.Join(root, "wip/kanban/stories/S-0001-ship-it.md")
		inLane, err := os.ReadFile(story)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(story, []byte(strings.Replace(string(inLane), "\nstatus: validating\n", "\nstatus: review\n", 1)), 0o644); err != nil {
			t.Fatal(err)
		}
		agrees(t, root, asks(t, root, 1))
		if err := os.WriteFile(story, inLane, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	storeS0001SuitesVerify(t, root, head, gitIn(t, root, "rev-parse", "main"), []string{"behavior", "integration"})
	writeLaneJob(t, root, head, nil)
	return root, head
}

// S-1137 criterion 3: the validating lane lands the story as the orchestrator
// while the agreement stands, and refuses it once it does not.
func TestTheLaneLandsWhatTheDelegateAgreedTo(t *testing.T) {
	t.Parallel()
	land := func(t *testing.T, root string) (string, int) {
		t.Helper()
		_, errOut, code := runInAt(t, root, landedAt, "accept", "S-0001", "--by", "orchestrator", "--lane", laneJob)
		return errOut, code
	}
	root, head := laneStory(t, ".mcp.json", "{}\n", true)
	approveS0001(t, root, "orchestrator", head, goodEvidence)
	if errOut, code := land(t, root); code != 0 {
		t.Fatalf("with an agreement: %d %s", code, errOut)
	}
	assertLaneLanded(t, root, "orchestrator")
	if body := acceptedS0001(t, root).Body; !strings.Contains(body, "- Protected paths: delegate agreed on TH-0001 at ") {
		t.Errorf("the Notes name the thread:\n%s", body)
	}

	root, head = laneStory(t, ".mcp.json", "{}\n", true)
	approveS0001(t, root, "orchestrator", head, goodEvidence)
	actionsOn(t, root)
	main := gitIn(t, root, "rev-parse", "main")
	if errOut, code := land(t, root); code == 0 || !strings.Contains(errOut, "story/S-0001 changes paths Claude Code protects, .mcp.json, so only the operator (alex) accepts S-0001") {
		t.Errorf("with the host action off: %d %s", code, errOut)
	}
	assertNothingLanded(t, root, main)
}

// S-1137: what the preview says of a path Claude Code protects with the
// delegate off is what it said before, to the letter.
func TestTheWordsWithTheDelegateOffAreAsBefore(t *testing.T) {
	t.Parallel()
	root, head := guardedStory(t)
	res := previewBy(t, root, "orchestrator", head)
	if got := blockerOf(t, res, preview.BlockProtectedPaths); got != onlyTheOperator {
		t.Errorf("the blocker: %q", got)
	}
	if want := "only the operator (alex) accepts S-0001: its branch changes paths Claude Code protects"; res.OperatorOnly != want {
		t.Errorf("who accepts it: %q", res.OperatorOnly)
	}
	if !slices.Equal(res.Protected, strings.Split(guardedFiles, ", ")) || res.Agreement != nil || res.DelegateSettings != nil {
		t.Errorf("the preview: %+v", res)
	}
}

// sevenLines is a protected file of seven lines, the first and the last as
// given, so that two changes of it merge cleanly.
func sevenLines(first, last string) string { return first + "\n2\n3\n4\n5\n6\n" + last + "\n" }

// S-1137 criterion 4: the orchestrator's acceptance by hand judges the commit
// its rebase made. Main's change of the same file, which merges cleanly, makes
// content the delegate did not read, so nothing lands until it agrees again.
func TestTheRebaseOfAnAcceptanceIsJudgedBeforeItLands(t *testing.T) {
	t.Parallel()
	root, _ := guardedStory(t, "delegate")
	const file = ".claude/notes.md"
	commitOnMain(t, root, file, sevenLines("1", "7"), "docs: notes")
	rebaseS0001(t, root)
	head := onBranch(t, root, file, sevenLines("1", "7, by the story"))
	agrees(t, root, asks(t, root, 1))
	commitOnMain(t, root, file, sevenLines("1, by main", "7"), "docs: main's notes")

	_, errOut, code := orchestratorAccepts(t, root, head)
	if code == 0 || !strings.Contains(errOut, "S-0001 is not merged, as its branch stands at commit "+gitIn(t, root, "rev-parse", "story/S-0001")+": ") || !strings.Contains(errOut, file+" has other content; ask again on a new thread") {
		t.Errorf("main changed the same file: %d %s", code, errOut)
	}
	if got := gitIn(t, root, "show", "main:"+file); !strings.Contains(got, "1, by main") || strings.Contains(got, "by the story") {
		t.Errorf("main has the file as:\n%s", got)
	}
	if story := acceptedS0001(t, root); story.Status != workitem.Review || gitIn(t, root, "branch", "--list", "story/S-0001") == "" {
		t.Errorf("the story stays in review with its branch: %s", story.Status)
	}

	again := gitIn(t, root, "rev-parse", "story/S-0001")
	verifiedAt(t, root, again)
	repo := openProject(t, root)
	th, err := agreement.Ask(execx.System{}, repo, threads.NewOptions{Title: "May it land now?", On: "S-0001", Author: "orchestrator", Text: "Main changed the file too.", Now: answerAt(5)})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := agreement.Agree(execx.System{}, repo, th.ID, again, threads.DecideOptions{Verdict: "It may land.", Reason: "I read both changes."}, answerAt(6)); err != nil {
		t.Fatal(err)
	}
	if _, err := threads.Resolve(repo, th.ID, "orchestrator", "The delegate agreed.", answerAt(7)); err != nil {
		t.Fatal(err)
	}
	if _, errOut, code := orchestratorAccepts(t, root, again); code != 0 {
		t.Fatalf("once it agreed to the merged file: %d %s", code, errOut)
	}
	if got := gitIn(t, root, "show", "main:"+file); got != strings.TrimSpace(sevenLines("1, by main", "7, by the story")) {
		t.Errorf("main has the file as:\n%s", got)
	}
}

// S-1137 criterion 4: the commit judged is the one merged. One added to the
// branch meanwhile is not, and keeps the branch and its worktree.
func TestACommitAddedWhileItIsJudgedDoesNotLand(t *testing.T) {
	t.Parallel()
	root, _ := guardedStory(t, "delegate")
	repo := openProject(t, root)
	wt := repo.WorktreePath("S-0001")
	a := &app{configPath: configOf(t), runner: execx.System{}, out: io.Discard, errOut: io.Discard, cwd: root}
	judged := ""
	merged, err := a.mergeStoryBranch(repo, "S-0001", func(commit string) error {
		judged = commit
		writeIn(t, wt, ".mcp.json", "{\"late\": 1}\n")
		gitIn(t, wt, "commit", "-q", "-a", "-m", "feat: [S-0001] late")
		return nil
	})
	if err == nil || merged || !strings.Contains(err.Error(), "was changed meanwhile") {
		t.Errorf("a commit added meanwhile: merged %v, %v", merged, err)
	}
	if got := gitIn(t, root, "rev-parse", "main"); got != judged {
		t.Errorf("main is at %s, not at the commit judged, %s", got, judged)
	}
	if got := gitIn(t, root, "show", "story/S-0001:.mcp.json"); !strings.Contains(got, "late") {
		t.Errorf("the branch keeps the late commit: %s", got)
	}
}

// S-1137: a branch whose head git cannot read before the merge is not merged,
// and one it cannot read after it keeps the worktree, and says why.
func TestABranchThatCannotBeReadAroundTheMerge(t *testing.T) {
	t.Parallel()
	root, head := guardedStory(t, "delegate")
	repo := openProject(t, root)
	a := &app{configPath: configOf(t), runner: execx.System{}, out: io.Discard, errOut: io.Discard, cwd: root}
	if _, err := a.branchHead(root, "no-such-branch"); err == nil || !strings.Contains(err.Error(), "git cannot read the head of no-such-branch") {
		t.Errorf("a branch that is not there: %v", err)
	}
	merged, err := a.mergeStoryBranch(repo, "S-0001", func(string) error {
		gitIn(t, root, "update-ref", "-d", "refs/heads/story/S-0001")
		return nil
	})
	if err == nil || merged || !strings.Contains(err.Error(), "is merged at "+head[:12]+", and kept with its worktree, since git cannot read the head of story/S-0001") {
		t.Errorf("a branch gone after the merge: merged %v, %v", merged, err)
	}
	if _, err := os.Stat(repo.WorktreePath("S-0001")); err != nil {
		t.Errorf("the worktree is kept: %v", err)
	}
}

// S-1137 criterion 4: under pull-request acceptance the forge makes the merge,
// so the orchestrator's is refused while origin's main changed a file agreed
// to. With no agreement there is nothing to keep, and the operator's acceptance
// does not ask.
func TestAForgesMergeIsRefusedWhileOriginChangedAFileAgreedTo(t *testing.T) {
	t.Parallel()
	root, _ := guardedStory(t, "delegate")
	const file = ".claude/notes.md"
	commitOnMain(t, root, file, sevenLines("1", "7"), "docs: notes")
	rebaseS0001(t, root)
	onBranch(t, root, file, sevenLines("1", "7, by the story"))
	origin := filepath.Join(t.TempDir(), "origin.git")
	gitIn(t, root, "clone", "-q", "--bare", root, origin)
	gitIn(t, root, "remote", "add", "origin", origin)
	agrees(t, root, asks(t, root, 1))
	repo := openProject(t, root)
	a := &app{configPath: configOf(t), runner: execx.System{}, out: io.Discard, errOut: io.Discard, cwd: root}
	agreed, err := agreement.Of(a.runner, repo, "S-0001", "story/S-0001", true)
	if err != nil || !agreed.Stands() {
		t.Fatalf("the agreement: %+v, %v", agreed, err)
	}
	if err := a.refuseMovedOn(repo, "S-0001", "main", agreed); err != nil {
		t.Errorf("origin as it was: %v", err)
	}
	other := filepath.Join(t.TempDir(), "other")
	gitIn(t, root, "clone", "-q", origin, other)
	gitIn(t, other, "config", "user.email", "o@o")
	gitIn(t, other, "config", "user.name", "o")
	commitOnMain(t, other, file, sevenLines("1, by another", "7"), "docs: another's notes")
	gitIn(t, other, "push", "-q", "origin", "main")
	if err := a.refuseMovedOn(repo, "S-0001", "main", agreed); err == nil || !strings.Contains(err.Error(), "origin's main changed "+file+" since story/S-0001 left it") {
		t.Errorf("origin changed the file: %v", err)
	}
	if err := a.refuseMovedOn(repo, "S-0001", "main", nil); err != nil {
		t.Errorf("with no agreement: %v", err)
	}
	gitIn(t, root, "remote", "set-url", "origin", filepath.Join(root, "nowhere"))
	if err := a.refuseMovedOn(repo, "S-0001", "main", agreed); err == nil || !strings.Contains(err.Error(), "S-0001 is not merged: fetch origin's main") {
		t.Errorf("an origin that cannot be read: %v", err)
	}
}

// S-1137 criteria 3 and 4, under pull-request acceptance, where the forge
// makes the merge: the orchestrator's acceptance merges nothing while origin's
// main changed a file agreed to. A pull request the forge squashed in already
// is finished with no second merge, whatever flai serve last read, and so is
// one whose file was changed on main after that.
func testTheForgeMergesWhatTheDelegateAgreedTo(t *testing.T) {
	const file = ".claude/notes.md"
	merged := func(t *testing.T, root string, f *mergeForge, head string, kept bool) {
		t.Helper()
		if _, err := mergeOnOrigin(f.remote, f.pr.Head, forge.MergeSquash, 7); err != nil {
			t.Fatal(err)
		}
		f.mu.Lock()
		f.pr.State = forge.PullRequestMerged
		f.mu.Unlock()
		if kept {
			st := passingStatus(head)
			st.State = forge.PullRequestMerged
			keepStatus(t, root, st)
		}
	}
	onOrigin := func(t *testing.T, f *mergeForge, text string) {
		t.Helper()
		other := filepath.Join(t.TempDir(), "other")
		gitIn(t, filepath.Dir(f.remote), "clone", "-q", f.remote, other)
		gitIn(t, other, "config", "user.email", "o@o")
		gitIn(t, other, "config", "user.name", "o")
		commitOnMain(t, other, file, text, "docs: another's notes")
		gitIn(t, other, "push", "-q", "origin", "main")
	}
	for _, c := range []struct {
		name   string
		then   func(t *testing.T, root string, f *mergeForge, head string)
		merges int
		want   string // "" when the story is accepted
	}{
		{"origin as it was", func(*testing.T, string, *mergeForge, string) {}, 1, ""},
		{"origin changed the file", func(t *testing.T, _ string, f *mergeForge, _ string) {
			onOrigin(t, f, sevenLines("1, by another", "7"))
		}, 0, "S-0001 is not merged: origin's main changed " + file + " since story/S-0001 left it"},
		{"squashed in already, and not read yet", func(t *testing.T, root string, f *mergeForge, head string) { merged(t, root, f, head, false) }, 0, ""},
		{"squashed in already, and the file changed since", func(t *testing.T, root string, f *mergeForge, head string) {
			merged(t, root, f, head, true)
			onOrigin(t, f, sevenLines("1, by another", "7, by the story"))
		}, 0, ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			root, remote, _, f := remoteProject(t, "squash")
			setOwner(t, root, "alex")
			actionsOn(t, root, "forge", "delegate")
			commitOnMain(t, root, file, sevenLines("1", "7"), "docs: notes")
			rebaseS0001(t, root)
			head := onBranch(t, root, file, sevenLines("1", "7, by the story"))
			gitIn(t, root, "push", "-q", "--force", "origin", "main", "story/S-0001")
			f.pr.HeadSHA = head
			keepStatus(t, root, passingStatus(head))
			agrees(t, root, asks(t, root, 1))
			c.then(t, root, f, head)
			main := gitIn(t, root, "rev-parse", "main")
			_, errOut, code := orchestratorAccepts(t, root, head)
			if got := len(f.asked()); got != c.merges {
				t.Errorf("the forge was asked for %d merges, want %d", got, c.merges)
			}
			if c.want != "" {
				if code == 0 || !strings.Contains(errOut, c.want) {
					t.Errorf("the acceptance must be refused, saying %q: %d %s", c.want, code, errOut)
				}
				assertNothingChangedHere(t, root, remote, main)
				return
			}
			if code != 0 {
				t.Fatalf("the acceptance: %d %s", code, errOut)
			}
			if story := acceptedS0001(t, root); story.Status != workitem.Done {
				t.Errorf("the story is %s", story.Status)
			}
		})
	}
}
