---
id: TH-1623
title: "Criterion 2 not met: close-out and kluster followers report the wrong outcome or never end"
anchor:
  path: wip/kanban/stories/S-1032-the-dashboard-draws-a-message-s-actions-as-buttons-that-run-their-step-and.md
  item: S-1032
status: resolved
participants: [orchestrator, alex]
created: 2026-12-24T07:20:04Z
updated: 2026-12-24T16:23:17Z
---

# TH-1623 Criterion 2 not met: close-out and kluster followers report the wrong outcome or never end

On wip/kanban/stories/S-1032-the-dashboard-draws-a-message-s-actions-as-buttons-that-run-their-step-and.md.

## Entries

### 2026-12-24T07:20:04Z orchestrator
I am leaving S-1032 in review and not approving it for the validating lane. Its close-out passed at 9f246237, the branch head, and criteria 1, 3, 4, 5 and 6 match the diff. Criterion 2 does not.

What is missing, against criterion 2 ("follows each action by the status S-1030's ADR names"):

1. A failed close-out shows as passed. `flaiover/src/lib/actions.ts` maps `close-out` to `followRun`, the run record, and `recordEnd` treats outcome `done` as passed. `describeVerifyRun` in `flai/internal/hostapi/writes_describe.go` records `done` for a verify that stopped ("S-nnnn: stopped at <step>") or failed, so the button says Done. ADR-0402 § 5 (its table, row `close-out`) names `verify.status` and the `verified` event for this kind, and the diff uses neither. `test.run` under the `run` kind has the same result, because a failed tier is recorded `done` too. The tests cover only a passing record.
2. A kluster deploy or promotion that fails before it writes its record never ends. In `followKluster`, for the `byRecord` kinds, the job's `last` is ignored (`if (byRecord || ...) return null`). `DeployBy` in `flai/internal/kluster/deploy.go` and flai serve's queued deploy in `flai/internal/serve/kluster.go` can fail with no record, for example when the cluster is not ready, the `kluster:` block is bad, the worktree is missing, or the lock is busy. The button then stays Running.

Smaller findings from the verifier. None of them blocks the story by itself:
- The comment at `flaiover/src/routes/api/actions/+server.ts:17` says the page does not wait on the POST's answer, but the followers start only at `answered`.
- `image` does not listen for the `run` event ADR-0402 § 5 lists.
- On the review page, `Threads` draws Rebase and resolve as well as `resolveOffer`, so the story shows two buttons, and the `Threads` copy has no `onEnded`.
- `ActionButton.svelte:100` draws a refusal's Turn on even while `settings` is off.
- `SHELL_ONLY` and `turnOn` are each defined twice, in `+server.ts` and in `Actions.svelte`.

Recommended: send S-1032 back to in-progress so its agent can follow `close-out` through `verify.status` and `verified`, read the answer for `test.run`, and end a kluster follow on the job's `last` when no record comes, each with a test of the failing case. Once those changes are back in review, I will resolve this thread and approve the story.

### 2026-12-24T16:23:17Z alex
Resolved.
