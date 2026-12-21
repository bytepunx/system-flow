---
id: T-4353
type: task
nature: remediation
title: With the validating lane on, accept.preview and the operator's flai accept --dry-run preview a story's approval in review instead of refusing it
status: done
parent: S-1026
owner: alex
created: 2026-12-21T08:00:30Z
updated: 2026-12-21T08:30:21Z
transitions:
  - to: ready
    at: 2026-12-21T08:08:01Z
    by: agent-S-1026
  - to: in-progress
    at: 2026-12-21T08:08:01Z
    by: agent-S-1026
  - to: done
    at: 2026-12-21T08:30:21Z
    by: agent-S-1026
stream: S-1026
tags: [flai, accept, lane]
touches: [flai/internal/preview/accept.go, flai/internal/preview/accept_test.go, flai/internal/hostapi/reads.go, flai/internal/hostapi/reads_test.go, flai/cmd/accept.go, flai/internal/mergequeue/state.go, flai/internal/mergequeue/state_test.go, docs/users/flai-reference.md, design/adrs/0399-the-operator-s-approval-of-a-story-for-the-validating-lane-does-not-wait-for.md, design/adrs/README.md, flai/cmd/accept_approve_test.go, flai/cmd/queue.go, flai/internal/preview/orchestrator.go]
usage:
  source: log
  seconds: 1340
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 5688
      output: 16320
      cache_read: 2315987
      cache_write: 170870
      cost: 2.1793
  strategic:
    - kind: orchestrator
      seconds: 4
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 2
          output: 15
          cache_read: 64551
          cache_write: 22951
          cost: 0.0325
---
# T-4353 With the validating lane on, accept.preview and the operator's flai accept --dry-run preview a story's approval in review instead of refusing it

## Work

The dashboard's Accept button for a story in `review` is always disabled while the validating lane is on. The suites are not the cause. The host's `accept.preview` (`flai/internal/hostapi/reads.go`) calls `preview.AcceptWith` with no `Approval` option. `AcceptWith` (`flai/internal/preview/accept.go`, the state check near line 383) then refuses the story: "S-nnnn is review; a story is accepted from validating". The page gets no preview, and `acceptHolds` holds the button. The operator's `flai accept <id> --dry-run` has the same gap: `acceptance` in `flai/cmd/accept.go` sets `Approval` only for the orchestrator. Its help says "--dry-run approves nothing".

- Make `accept.preview` and the operator's dry run preview the approval when the story waits in the lane's approve state (`laneApproval`, `preview.Approving`). Pass `Approval` for them, as the orchestrator's dry run does.
- Make the operator's approval preview hold only on what the operator's real approval checks (`approveAccepted`, `mergequeue.Add`). One example is the lane's pull being held by `flai queue hold`, which `laneHeld` refuses (ADR-0397 §2). Do not add blockers that the lane itself settles after it pulls the story:
  - the kluster deploy and checks (`klusterGate`), which run in the lane (`design/workflows/board.md`, the lane's `runs`);
  - the verify-behind-main gate, since the lane rebases the story over main;
  - the acceptance's suites, which belong to `validating → done`.
  Keep the orchestrator's approval preview exactly as it is (ADR-0394 §4).
- The answer must say that the acceptance is an approval and name the lane, so the dashboard can tell an approval from a landing. Reuse a field the preview already has if one fits. Otherwise add one, and name it in this task's Notes for the dashboard task that follows.
- Update the `flai accept` help on `--dry-run`, and its entry in `docs/users/flai-reference.md`.
- Tests: in `flai/internal/hostapi/reads_test.go`, `accept.preview` answers a preview with no blockers for a story in review with the lane on and the kluster action on, and a blocker while the lane's pull is held. In `flai/cmd/accept_lane_test.go`, the operator's `--dry-run` previews the approval and changes nothing. In `flai/internal/preview/accept_test.go`, `AcceptWith` with `Approval` for the operator skips the kluster gate.

Waits for no task.

## Done when

- `accept.preview` and `flai accept <id> --dry-run` return an approval preview for a story in review while the lane is on. Its only blockers are what the real approval would refuse.
- The orchestrator's approval preview and every acceptance from the lane are unchanged. Their existing tests pass untouched.
- The new tests pass, and `flai test` passes on every file this task touches.

## Notes
