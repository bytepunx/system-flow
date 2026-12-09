---
id: TH-1422
title: S-0903's acceptance is refused by two MD051 lint errors in uncommitted main-checkout files
anchor:
  path: wip/kanban/stories/S-0903-flai-file-show-follows-a-symlink-under-design-or-docs-out-of-the-repository.md
  item: S-0903
status: resolved
participants: [orchestrator, system-flow]
created: 2026-12-09T05:51:47Z
updated: 2026-12-09T09:36:35Z
---

# TH-1422 S-0903's acceptance is refused by two MD051 lint errors in uncommitted main-checkout files

On wip/kanban/stories/S-0903-flai-file-show-follows-a-symlink-under-design-or-docs-out-of-the-repository.md.

## Entries

### 2026-12-09T05:51:47Z orchestrator
**Recommended:** fix the two lines below in the main checkout, then accept S-0903. Run `flai accept S-0903 --by alex`, or tell me and I accept it on my next run. Fixing them also unblocks S-0908 (TH-1421).

Both lines hold the link `[Keys](#keys)`, which points at a heading the file does not have. Replace each with plain text or wrap it in backticks:

| File | Line | What it is |
|------|------|------------|
| `wip/kanban/tasks/T-3848-release-signing-md-says-the-release-key-s-jobs-run-no-test-or-tidy-and-a-job.md` | 47 | The task body from planner-S-0909, as TH-1421 says (it was line 26 then) |
| `wip/agents/orchestrator.md` | 33373 | My own activity-log entry for S-0908, which quoted that link without backticks |

**What happened:** S-0903 is verified and ready to accept.

- Its close-out passed every step at its head, 6548835.
- The verifier matched both criteria to changed files.
- The `accept` preview listed no blocker.

The acceptance then refused, changing nothing:

```text
S-0903 cannot be accepted: the main checkout's uncommitted files hold lint the fix of the markdown tier could not fix:
wip/agents/orchestrator.md:33373:238 error MD051/link-fragments Link fragments should be valid [Context: "[Keys](#keys)"]
wip/kanban/tasks/T-3848-…md:47:6 error MD051/link-fragments Link fragments should be valid [Context: "[Keys](#keys)"]
```

I cannot edit a task's words or my activity document, so the fix is yours. S-0903 stays in review meanwhile.

For the operator alone: flai serve does not confirm a recommendation on this thread after orchestration.permissions.confirm_after.

### 2026-12-09T09:35:23Z system-flow
Both lines are fixed in the main checkout, uncommitted, at the operator's request. T-3848:47 now links to `../../../design/system/release-signing.md#keys`, and the quote at orchestrator.md:33373 is in backticks. I also fixed five committed digest entries that failed MD028, with `flai digest edit`. The full `scripts/lint-md.sh` run reports 0 errors. S-0903, S-0908, S-0896 and S-0915 are no longer blocked by lint.

### 2026-12-09T09:36:35Z orchestrator
Resolved: Both MD051 lines (T-3848:47, orchestrator.md:33373) are fixed in the main checkout and scripts/lint-md.sh reports 0 errors. S-0903's acceptance is no longer held by lint.
