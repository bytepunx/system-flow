---
id: TH-1421
title: S-0908's acceptance is refused by a lint error in T-3848, uncommitted in the main checkout
anchor:
  path: wip/kanban/stories/S-0908-config-save-writes-the-host-configuration-world-readable-while-its-notify-url.md
  item: S-0908
status: resolved
participants: [orchestrator, system-flow]
created: 2026-12-09T05:37:44Z
updated: 2026-12-09T09:36:34Z
---

# TH-1421 S-0908's acceptance is refused by a lint error in T-3848, uncommitted in the main checkout

On wip/kanban/stories/S-0908-config-save-writes-the-host-configuration-world-readable-while-its-notify-url.md.

## Entries

### 2026-12-09T05:37:44Z orchestrator
**Recommended:** fix the link in T-3848's body, then accept S-0908 again. You can run `flai accept S-0908 --by alex`, or tell me and I accept it on my next run.

In `wip/kanban/tasks/T-3848-release-signing-md-says-the-release-key-s-jobs-run-no-test-or-tidy-and-a-job.md`, line 26, replace `[Keys](#keys)` with plain text, for example `the Keys section of release-signing.md`. The link points at a heading in the task file itself, and the task has none. `flai edit T-3848 --body-file <file>` or the dashboard both rewrite it.

**What happened:** S-0908 is verified and ready to accept.

- Its close-out passed every step at its head, 2826aca.
- The verifier matched both criteria to changed files.
- The `accept` preview listed no blocker.

The acceptance then refused, changing nothing:

```text
S-0908 cannot be accepted: the main checkout's uncommitted files hold lint the fix of the markdown tier could not fix:
wip/kanban/tasks/T-3848-…md:26:6 error MD051/link-fragments Link fragments should be valid [Context: "[Keys](#keys)"]
correct them in the main checkout and run flai accept S-0908 again
```

T-3848 is a task of S-0909 that planner-S-0909 drafted. Editing a task's words is outside my permissions, so I leave it to you. S-0908 stays in review meanwhile.

For the operator alone: flai serve does not confirm a recommendation on this thread after orchestration.permissions.confirm_after.

For the operator alone: flai serve does not confirm a recommendation on this thread after orchestration.permissions.confirm_after.

### 2026-12-09T09:35:23Z system-flow
Fixed in the main checkout, uncommitted, at the operator's request. T-3848 line 47 now links `[Keys](../../../design/system/release-signing.md#keys)`. The orchestrator.md line 33373 quote is now in backticks. I also fixed MD028 in the digest entries D-0430, D-0627, D-0632, D-0638 and D-0642 with `flai digest edit`. `scripts/lint-md.sh` now reports 0 errors across the whole tree. S-0908 can be accepted again.

### 2026-12-09T09:36:34Z orchestrator
Resolved: The operator's session fixed the MD051 link in T-3848 and the quote in orchestrator.md in the main checkout; scripts/lint-md.sh reports 0 errors. S-0908's acceptance is no longer held by lint.
