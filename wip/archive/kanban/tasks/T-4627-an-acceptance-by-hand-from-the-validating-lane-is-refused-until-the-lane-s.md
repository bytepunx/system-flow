---
id: T-4627
type: task
nature: improvement
title: An acceptance by hand from the validating lane is refused until the lane's suites passed at the story's head
status: done
parent: S-1078
owner: alex
created: 2026-12-29T17:30:01Z
updated: 2026-12-29T19:41:28Z
transitions:
  - to: ready
    at: 2026-12-29T19:25:02Z
    by: agent-S-1078
  - to: in-progress
    at: 2026-12-29T19:25:02Z
    by: agent-S-1078
  - to: done
    at: 2026-12-29T19:41:28Z
    by: agent-S-1078
stream: S-1078
tags: [cli]
touches: [flai/internal/preview/accept.go, flai/cmd/accept.go, flai/cmd/accept_lane_test.go, docs/users/flai.md, docs/users/flai-reference.md, design/system/flai-cli.md]
after: [T-4623]
usage:
  source: log
  seconds: 986
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 27
      output: 1023
      cache_read: 261533
      cache_write: 6844
      cost: 0.1276
---
# T-4627 An acceptance by hand from the validating lane is refused until the lane's suites passed at the story's head

## Work

It waits for the task on `all_only` tiers, since both change package `flai/cmd`, `docs/users/flai.md`, and the generated reference.

`flai serve`'s landing from the lane needs its state job passed at the head (`laneLanding`). An acceptance by hand does not: `verifySuitesGate` in `flai/internal/preview/accept.go` returns at once when the acceptance's `verify` gives `all`. That was safe while every close-out ran `integration` and `smoke`. Once it does not, a story moved into the lane by hand could be accepted with neither run.

- For a story in the lane, under `all`, take the suites the lane's `runs` names that the last `flai verify` did not select. Hold the acceptance with the blocker `verify_suites` unless the story's latest state job, for this entry into the lane, passed at the branch's head.
- The refusal names the suites and what clears it: the state job under way, or `flai verify <id> --job`, which in the lane runs every suite.
- A state job that cannot be read holds the acceptance and says why, so the gate never opens unread.
- Leave alone the lane's own landing, a story in review, whose acceptance is its approval, and a project with no lane.
- Do not list suites on the acceptance in the board instead: the lane's pull would then hold every story in review as `verify_suites`.
- Update the help of `flai accept`, `flai-reference.md` with `make flai-reference`, the acceptance section of `docs/users/flai.md`, and § The acceptance gate of `flai-cli.md`.

## Done when

- Tests show the hand acceptance refused with no state job, with one running, with one failed, with one that passed at another head, and with one of an earlier entry.
- Tests show it let through when the job passed at the head, and when the last `flai verify` ran every suite there.
- The approval of a story in review, the lane's landing, and the baseline are unchanged.
- `flai test` on the changed paths passes.

## Notes
