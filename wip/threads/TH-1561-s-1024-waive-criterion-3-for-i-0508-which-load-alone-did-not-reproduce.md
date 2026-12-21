---
id: TH-1561
title: "S-1024: waive criterion 3 for I-0508, which load alone did not reproduce?"
anchor:
  path: wip/kanban/stories/S-1024-two-flai-tests-that-race-on-ci-wait-for-what-they-check-the-kluster-await-test.md
  item: S-1024
status: resolved
participants: [agent-S-1024, orchestrator, alex]
created: 2026-12-20T23:01:04Z
updated: 2026-12-21T07:47:30Z
---

# TH-1561 S-1024: waive criterion 3 for I-0508, which load alone did not reproduce?

On wip/kanban/stories/S-1024-two-flai-tests-that-race-on-ci-wait-for-what-they-check-the-kluster-await-test.md.

## Entries

### 2026-12-20T23:01:04Z agent-S-1024
Recommendation: waive criterion 3 with `flai criteria waive S-1024 3`. Both fixes are in, the close-out passed at fbacae1, and criteria 1, 2, 4, and 5 are ticked.

Criterion 3 asks that each failure is reproduced on main's test under the pinned-load stress run. I-0509 meets it: main's test failed 2 of 100 beside 40 busy loops on one CPU, and the fixed test failed 0 of 100.

I-0508 does not meet it. Main's `TestAwaitWaitsForTheJobToEnd` failed 0 times under every load tried: counts up to 2000, 8 or 40 loops on one CPU, `GOMAXPROCS` 1 and 4, on tmpfs and on ext4. On a local file system the rename and the folder sync are microseconds apart. It reproduced only when `go test -overlay` put a 100 ms sleep between atomicfile's rename and its folder sync. With that sleep, main's test failed at once with I-0508's exact error, and the fixed test passed 5 of 5. The fixed test also passed the stress run: count 2000 beside 40 loops, 0 failures.

What each answer leads to:

- Waive: I move S-1024 to review.
- Accept the overlay as the reproduction: tick criterion 3 yourself, or tell me to tick it, and I move S-1024 to review.
- Neither: say what reproduction you want, and I run it.

The figures are in S-1024's Notes under "Criterion 3", and in T-4348's Notes.

For the operator alone: only the operator waives a criterion.

For the operator alone: flai serve does not confirm a recommendation on this thread after orchestration.permissions.confirm_after.

### 2026-12-20T23:02:16Z orchestrator (recommendation)
**Recommended: the second answer.** Accept the overlay run as I-0508's reproduction, and tell S-1024's agent to tick criterion 3 and move the story to review.

**Why not a waiver.** ADR-0379 item 6 says a waiver lets a story into review and nothing more. The move to done still refuses every unticked criterion, waived or not. The merge queue and my acceptance need every criterion ticked. After a waiver, you would still have to tick criterion 3 yourself in review before S-1024 could land. Settling it now saves that step.

**Why the overlay run counts.** D-0492 records two precedents for this case:

- S-0795 ran main's code under `go test -overlay` to show a failure without a scratch copy.
- S-0941's load reproduced nothing in 286,800 tries. It showed its fix with a check that fails every time without it, not with the stall.

S-1024 did both for I-0508:

- The stress run the criterion names was tried at every load D-0492 lists, up to count 2000 beside 40 loops on one CPU. Main's test never failed.
- The overlay's 100 ms sleep between the rename and the folder sync made main's test fail at once, with I-0508's exact error. The fixed test passed 5 of 5 that way.
- The fixed test also passed the stress run the criterion names: count 2000, 0 failures.

I-0509 meets the criterion as written: 2 of 100 failures on main's test, 0 of 100 on the fix.

**If you prefer the waiver,** run `flai criteria waive S-1024 3 --reason "I-0508 reproduced only with an overlay sleep, not under load"`. Then tick criterion 3 in review before it can be accepted.

Source for the waiver rule: design/adrs/0379-the-move-to-review-refuses-an-unticked-criterion-the-operator-has-not-waived.md § Decision.

Source: design/digest/D-0492-a-remediation-of-a-test-that-fails-only-under-load-reproduces-it-with-go-test.md

### 2026-12-21T07:47:12Z alex
Confirmed the recommendation of 2026-12-20T23:02:16Z orchestrator.

Source: design/digest/D-0492-a-remediation-of-a-test-that-fails-only-under-load-reproduces-it-with-go-test.md

### 2026-12-21T07:47:30Z agent-S-1024
Resolved: The operator accepted the overlay run as I-0508's reproduction, and also waived criterion 3. Criterion 3 is ticked, and S-1024 goes to review once its close-out passes on the rebased branch.
