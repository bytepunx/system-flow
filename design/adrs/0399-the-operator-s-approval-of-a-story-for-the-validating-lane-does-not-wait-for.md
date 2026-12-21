---
id: ADR-0399
title: "The operator's approval of a story for the validating lane does not wait for its flai verify to finish: the approval is kept, and the lane pulls the story once a verify passed at its head"
status: accepted
date: 2026-12-21
supersedes: []
superseded_by: []
refines: [ADR-0394, ADR-0397]
---

# ADR-0399 The operator's approval of a story for the validating lane does not wait for its flai verify to finish: the approval is kept, and the lane pulls the story once a verify passed at its head

## Context

In a project whose workflow has the validating lane, the operator's acceptance of a story in review is its approval, and the lane verifies and lands the story afterwards ([ADR-0394](0394-a-validating-lane-a-state-of-the-waiting-kind-after-review-with-a-wip-limit-of.md) choice 3). Two things still tied that approval to test runs (S-1026):

- The acceptance preview, `accept.preview` on the host and `flai accept --dry-run`, judged a landing. It refused every story in review, so the dashboard's review page had no preview and its Accept button was never enabled.
- The approval is the merge queue's enqueue, which refuses a story that is not eligible. A story whose last `flai verify` is missing, still running, from before its branch's head, or without a suite the acceptance needs is not eligible.

The operator asked that, with the lane in place, the review button no longer be gated on the test runs completing.

The lane already passes over an approved story that is not eligible at its turn, and the story keeps its place (ADR-0394 choice 9). So the pull checks the verify whether the approval does or not.

## Decision

**The operator's approval of a story for the validating lane is kept while the story's `flai verify` has not finished at the head of its branch, and the lane pulls the story only once one passed there.** This refines ADR-0394 choices 3 and 5 and ADR-0397 §2.

- **What the approval no longer waits for.** The merge queue's reasons `verify_missing`, `verify_running`, `verify_stale`, and `verify_suites`. The answer names each as what the lane waits for: `queue.waits` from `flai accept --json`, `waits` from `flai queue add --json`, and a line of the text output.
- **What still refuses it.** Every other reason: a `flai verify` that failed, an unticked criterion, an open thread, uncommitted files of the main checkout the story would overwrite, and a result or branch that cannot be read. So does `flai queue hold` for an acceptance (ADR-0397 §2).
- **Eligibility is unchanged.** `flai queue`, the board, and the lane's pull judge a story as before, so no story enters the lane without a passing verify at its head.
- **The orchestrator's approval is unchanged.** It vouches for the commit its verifier passed ([ADR-0093](0093-with-accept-reviews-on-the-orchestrator-accepts-a-story-in-review-through-flai.md)), so it still needs that verify. So does every enqueue in a project with no lane.
- **The preview is the approval's.** For a story waiting in the state before the lane, `accept.preview` and the operator's `flai accept --dry-run` preview the approval. `approves` names the lane, `blockers` lists what holds the approval, and `approval_waits` lists what the lane would wait for. `queue_tiers`, `verify_behind_main`, `verify_suites`, and `kluster` are not among the blockers, since the lane rebases the story, runs its suites, and deploys and checks it. The preview also holds on what the lane could not land: an open task, uncommitted files in the story's worktree, conflict markers, or a missing results document.

## Consequences

- The operator can approve a story as soon as they have reviewed it, and the lane takes it when its tests pass.
- An approval can wait in line for a verify nobody has asked for. The answer, the board's card, and the review page say what it waits for.
- `flai accept` keeps an approval the preview holds for an open task, uncommitted files in the worktree, or conflict markers, as it did before. The lane or its landing then stops the story.

## Alternatives considered

- **Fix the preview alone.** Lost: the button would be enabled and the click refused while the verify is unfinished.
- **Leave out of eligibility the suites the lane runs itself.** Lost: a verify that is still running would refuse the approval all the same, and the pull would take a story with a suite known to fail.
- **Keep the approval after a failed verify too.** Lost: a failure is a finished result that needs a fix, and the fix goes through in-progress, which withdraws the approval.
- **Drop the verify from the lane's pull as well.** Lost: the lane runs the suites its `runs` names, and nothing else would test a story against the others before it lands.
