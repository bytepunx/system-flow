---
id: D-0695
title: "A story made from an issue still uncommitted in the main checkout closes it with flai issue close in the main checkout, without --commit, since its worktree has no copy of the issue file; the acceptance commits it"
kind: decision
sources: [S-0858, I-0427, I-0426, S-0863, S-0866, S-0882, S-0891, S-0888, S-0892, S-0894, S-0898, S-0895, S-0899, S-0918, S-0900, S-0908, S-0915, S-0920]
topics: [flai, cli, issues]
paths: [design/issues]
date: 2026-11-29
status: active
absorbed_by: ""
asked_again: []
cited: [S-0863, S-0865, S-0866, S-0882, S-0888, S-0891, S-0892, S-0894, S-0895, S-0898, S-0899, S-0900, S-0901, S-0903, S-0908, S-0911, S-0915, S-0918, S-0920, T-3844, TH-1408]
---

# D-0695 A story made from an issue still uncommitted in the main checkout closes it with flai issue close in the main checkout, without --commit, since its worktree has no copy of the issue file; the acceptance commits it

S-0858 was made from I-0426, whose file the main checkout held untracked, not yet on main. The story's worktree, branched from main, has no copy of it, so `flai issue close I-0426 --reason ... --commit` in the worktree answered `I-0426 not found`, though the story's criteria asked for the close.

S-0858's narrative records the decision:

```text
Closed it in the main checkout without --commit: the acceptance commits main's uncommitted design files (ADR-0248). The issue path stays out of the branch's change; recorded as I-0427.
```

So a story whose issue is untracked in the main checkout closes it there, without `--commit`, and keeps the issue's path out of its own branch. I-0427 records the friction and is open.

The rule turns on where the issue file is. When it is on main, the worktree has its copy, and the story closes it there with `--commit` as usual. Each of these stories' narratives records that case under Decisions, in the words "I-nnnn is on main, so it is closed in the worktree with --commit (D-0695 does not apply)":

| Story | Issue | Narrative |
|-------|-------|-----------|
| S-0863 | I-0432 | `wip/archive/agents/S-0863.md` |
| S-0866 | I-0438 | `wip/archive/agents/S-0866.md` |
| S-0882 | I-0448 | `wip/archive/agents/S-0882.md` |
| S-0888 | I-0444 | `wip/archive/agents/S-0888.md` |
| S-0891 | I-0446 | `wip/archive/agents/S-0891.md` |
| S-0892 | I-0390 | `wip/archive/agents/S-0892.md` |
| S-0894 | I-0450 | `wip/archive/agents/S-0894.md` |
| S-0898 | I-0420 | `wip/archive/agents/S-0898.md` |
| S-0895 | I-0452 | `wip/archive/agents/S-0895.md` |
| S-0899 | I-0439 | `wip/archive/agents/S-0899.md` |
| S-0918 | I-0440 | `wip/archive/agents/S-0918.md` |
| S-0900 | I-0449 | `wip/archive/agents/S-0900.md` |
| S-0908 | I-0417 | `wip/archive/agents/S-0908.md` |
| S-0915 | I-0445 | `wip/archive/agents/S-0915.md` |
| S-0920 | I-0443 | `wip/archive/agents/S-0920.md` |

S-0895 closed I-0452 with `flai issue close --commit` after its last task's `task_done`, so the close is a commit of its own on the branch.

Sources: S-0858 (`wip/archive/agents/S-0858.md` § Decisions), I-0427, I-0426, S-0863, S-0866, S-0882, S-0888, S-0891, S-0892, S-0894, S-0898, S-0895, S-0899, S-0918, S-0900, S-0908, S-0915, S-0920; [ADR-0248](../adrs/0248-every-acceptance-commits-the-main-checkout-s-uncommitted-files-under-wip-design.md).
