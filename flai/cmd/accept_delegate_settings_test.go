package cmd

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/mergequeue"
	"github.com/bytepunx/system-flow/flai/internal/preview"
)

// spendKey is the delegate's setting the stories below change.
const spendKey = "roles.delegate.permissions.spend"

// heldSettings is what the orchestrator is told of a change of spendKey.
const heldSettings = "story/S-0001 changes the delegate's settings in system-flow.yaml, " + spendKey + ", so only the operator (alex) accepts S-0001, whatever the orchestrator judges and the delegate agreed to (ADR-0433 §7)"

// manifestOf is the system-flow.yaml of the main checkout at root.
func manifestOf(t *testing.T, root string) string {
	t.Helper()
	m, err := os.ReadFile(filepath.Join(root, "system-flow.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	return string(m)
}

// settingsOn is the manifest text with spendKey set.
func settingsOn(m, spend string) string {
	return m + "roles:\n  delegate:\n    permissions:\n      spend: " + spend + "\n"
}

// settingsStory is guardedStory's project, whose main sets spendKey when
// before says so and whose story's branch changes the manifest as edit does.
// With protect the branch changes protected files too.
func settingsStory(t *testing.T, before, protect bool, edit func(m string) string, actions ...string) (root, head string) {
	t.Helper()
	if protect {
		root, _ = protectedStoryInReview(t, "")
	} else {
		root, _ = orchestratedStoryInReview(t, true)
		setOwner(t, root, "alex")
	}
	actionsOn(t, root, actions...)
	plain := manifestOf(t, root)
	if before {
		commitOnMain(t, root, "system-flow.yaml", settingsOn(plain, "true"), "chore: a setting")
		rebaseS0001(t, root)
	}
	return root, onBranch(t, root, "system-flow.yaml", edit(plain))
}

func changesSpend(m string) string { return settingsOn(m, "false") }

// S-1137 criterion 10, ADR-0433 §7, TH-1835: only the operator accepts a
// story whose branch changes or removes a key under roles.delegate, with the
// delegate on or off, and beside an agreement to a protected path.
func TestOnlyTheOperatorAcceptsAStoryThatChangesTheDelegatesSettings(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name            string
		before, protect bool
		edit            func(string) string
		actions         []string
	}{
		{name: "a key added, the delegate on", edit: changesSpend, actions: []string{"delegate"}},
		{name: "a key added, the delegate off", edit: changesSpend},
		{name: "a key changed", before: true, edit: changesSpend, actions: []string{"delegate"}},
		{name: "a key removed", before: true, edit: func(m string) string { return m }, actions: []string{"delegate"}},
		{name: "beside an agreement", protect: true, edit: nil, actions: []string{"delegate"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			var root, head string
			if c.protect {
				// flai refuses an agreement on such a branch, so the settings
				// change after it
				root, _ = guardedStory(t, c.actions...)
				agrees(t, root, asks(t, root, 1), 2)
				head = onBranch(t, root, "system-flow.yaml", changesSpend(manifestOf(t, root)))
			} else {
				root, head = settingsStory(t, c.before, false, c.edit, c.actions...)
			}
			main := gitIn(t, root, "rev-parse", "main")

			res := previewBy(t, root, "orchestrator", head)
			if got := blockerOf(t, res, preview.BlockDelegateSettings); got != heldSettings || len(res.OrchestratorBlockers) != 1 {
				t.Errorf("the orchestrator's blockers: %+v", res.OrchestratorBlockers)
			}
			if !slices.Equal(res.DelegateSettings, []string{spendKey}) || (res.Agreement != nil) != c.protect {
				t.Errorf("the preview: %v, %+v", res.DelegateSettings, res.Agreement)
			}
			if want := "only the operator (alex) accepts S-0001: its branch changes the delegate's settings " + spendKey + " in system-flow.yaml (ADR-0433 §7)"; res.OperatorOnly != want {
				t.Errorf("who accepts it: %q", res.OperatorOnly)
			}
			if _, errOut, code := orchestratorAccepts(t, root, head); code == 0 || !strings.Contains(errOut, heldSettings) {
				t.Errorf("the orchestrator's acceptance: %d %s", code, errOut)
			}
			if _, errOut, code := runIn(t, root, "queue", "add", "S-0001", "--by", "orchestrator", "--verified", head, "--evidence", evidenceFile(t, goodEvidence)); code == 0 || !strings.Contains(errOut, "delegate_settings: "+heldSettings) {
				t.Errorf("the orchestrator's enqueue: %d %s", code, errOut)
			}
			assertNotEnqueued(t, root)
			for _, by := range []string{"agent-S-0001", "delegate"} {
				if _, errOut, code := runIn(t, root, "accept", "S-0001", "--by", by); code == 0 || !strings.Contains(errOut, "only the operator (alex) accepts S-0001, not "+by+": its branch changes the delegate's settings in system-flow.yaml, "+spendKey+"; the operator reads them in the diff and accepts it (ADR-0433 §7)") {
					t.Errorf("%s: %d %s", by, code, errOut)
				}
			}
			assertNothingAccepted(t, root, main)

			if res := previewBy(t, root, "alex", ""); len(res.Blockers) != 0 || !slices.Equal(res.DelegateSettings, []string{spendKey}) {
				t.Errorf("the operator's preview: %+v, %v", res.Blockers, res.DelegateSettings)
			}
			if _, errOut, code := runIn(t, root, "accept", "S-0001", "--by", "alex"); code != 0 {
				t.Errorf("the operator's acceptance: %d %s", code, errOut)
			}
		})
	}
}

// S-1137 criterion 10: the queue and the lane land such a story on the
// operator's approval alone.
func TestALandingThatChangesTheDelegatesSettingsNeedsTheOperator(t *testing.T) {
	t.Parallel()
	for _, by := range []string{"orchestrator", "alex"} {
		t.Run("the queue, as "+by, func(t *testing.T) {
			t.Parallel()
			root, head := settingsStory(t, false, false, changesSpend, "merge-queue", "delegate")
			copied := rebasedCopy(t, root, "")
			landingState(t, root, head, by, func(b *mergequeue.Batch) { b.Heads[0].Rebased = copied })
			main := gitIn(t, root, "rev-parse", "main")
			_, errOut, code := runInAt(t, root, landedAt, "accept", "S-0001", "--by", by, "--batch", landingBatch)
			if by == "alex" {
				if code != 0 {
					t.Fatalf("the operator's landing: %d %s", code, errOut)
				}
				assertLanded(t, root, by)
				return
			}
			if code == 0 || !strings.Contains(errOut, heldSettings) {
				t.Errorf("the orchestrator's landing: %d %s", code, errOut)
			}
			assertNothingAccepted(t, root, main)
		})
		t.Run("the lane, as "+by, func(t *testing.T) {
			t.Parallel()
			root, head := laneStory(t, "other.txt", "other\n", false)
			head = onBranch(t, root, "system-flow.yaml", changesSpend(manifestOf(t, root)))
			storeS0001SuitesVerify(t, root, head, gitIn(t, root, "rev-parse", "main"), []string{"behavior", "integration"})
			writeLaneJob(t, root, head, nil)
			approveS0001(t, root, by, "", "")
			main := gitIn(t, root, "rev-parse", "main")
			_, errOut, code := runInAt(t, root, landedAt, "accept", "S-0001", "--by", by, "--lane", laneJob)
			if by == "alex" {
				if code != 0 {
					t.Fatalf("the operator's landing: %d %s", code, errOut)
				}
				assertLaneLanded(t, root, by)
				return
			}
			if code == 0 || !strings.Contains(errOut, heldSettings) {
				t.Errorf("the orchestrator's landing: %d %s", code, errOut)
			}
			assertNothingLanded(t, root, main)
		})
	}
}

// S-1137: a story that changes only other settings is the orchestrator's to
// enqueue and accept, as before.
func TestOtherSettingsAreTheOrchestratorsAsBefore(t *testing.T) {
	t.Parallel()
	root, head := settingsStory(t, true, false, func(m string) string { return settingsOn(m+"prime:\n  budget: 90KB\n", "true") }, "delegate")
	res := previewBy(t, root, "orchestrator", head)
	if len(res.OrchestratorBlockers) != 0 || res.OperatorOnly != "" || res.DelegateSettings != nil {
		t.Errorf("the preview: %+v, %q, %v", res.OrchestratorBlockers, res.OperatorOnly, res.DelegateSettings)
	}
	if _, errOut, code := runIn(t, root, "queue", "add", "S-0001", "--by", "orchestrator", "--verified", head, "--evidence", evidenceFile(t, goodEvidence)); code != 0 {
		t.Errorf("the enqueue: %d %s", code, errOut)
	}
	if _, errOut, code := orchestratorAccepts(t, root, head); code != 0 {
		t.Errorf("the acceptance: %d %s", code, errOut)
	}
}

// S-1137: a manifest on the branch that flai cannot read holds the story for
// everyone but the operator, and says why.
func TestSettingsThatCannotBeReadHoldTheStory(t *testing.T) {
	t.Parallel()
	root, head := settingsStory(t, false, false, func(m string) string { return m + "roles: [\n" }, "delegate")
	main := gitIn(t, root, "rev-parse", "main")
	const unread = "cannot tell whether S-0001 changes the delegate's settings: "
	res := previewBy(t, root, "orchestrator", head)
	if got := blockerOf(t, res, preview.BlockDelegateSettings); !strings.HasPrefix(got, "only the operator (alex) accepts S-0001 until it can be told whether story/S-0001 changes the delegate's settings: "+unread) {
		t.Errorf("the blocker: %q", got)
	}
	if !strings.HasPrefix(res.OperatorOnly, "only the operator (alex) accepts S-0001: flai cannot tell whether its branch changes the delegate's settings") {
		t.Errorf("who accepts it: %q", res.OperatorOnly)
	}
	if _, errOut, code := runIn(t, root, "accept", "S-0001", "--by", "agent-S-0001"); code == 0 || !strings.Contains(errOut, unread) {
		t.Errorf("an agent: %d %s", code, errOut)
	}
	assertNothingAccepted(t, root, main)
	if res := previewBy(t, root, "alex", ""); len(res.Blockers) != 0 {
		t.Errorf("the operator reads the diff and may accept it: %+v", res.Blockers)
	}
}
