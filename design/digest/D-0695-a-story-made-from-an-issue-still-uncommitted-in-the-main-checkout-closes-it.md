---
id: D-0695
title: "A story made from an issue still uncommitted in the main checkout closes it with flai issue close in the main checkout, without --commit, since its worktree has no copy of the issue file; the acceptance commits it"
kind: decision
sources: [S-0858, I-0427, I-0426, S-0863, S-0866, S-0882, S-0891, S-0888, S-0892]
topics: [flai, cli, issues]
paths: [design/issues]
date: 2026-11-29
status: active
absorbed_by: ""
asked_again: []
cited: [S-0863, S-0865, S-0866, S-0882, S-0888, S-0891, S-0892, S-0894]
---

# D-0695 A story made from an issue still uncommitted in the main checkout closes it with flai issue close in the main checkout, without --commit, since its worktree has no copy of the issue file; the acceptance commits it

S-0858 was made from I-0426, whose file the main checkout held untracked, not yet on main. The story's worktree, branched from main, has no copy of it, so `flai issue close I-0426 --reason ... --commit` in the worktree answered `I-0426 not found`, though the story's criteria asked for the close.

S-0858's narrative records the decision:

```text
Closed it in the main checkout without --commit: the acceptance commits main's uncommitted design files (ADR-0248). The issue path stays out of the branch's change; recorded as I-0427.
```

So a story whose issue is untracked in the main checkout closes it there, without `--commit`, and keeps the issue's path out of its own branch. I-0427 records the friction and is open.

The rule turns on where the issue file is. When it is on main, the worktree has its copy, and the story closes it there with `--commit` as usual: S-0863's narrative records "I-0432 was on main, so it was closed in the worktree with --commit (D-0695 did not apply)" (wip/archive/agents/S-0863.md, Decisions), S-0866's "I-0438 is on main, so it is closed in the worktree with --commit (D-0695 does not apply)" (wip/archive/agents/S-0866.md, Decisions), S-0882's "I-0448 is on main, so T-3740 closes it in the worktree with --commit (D-0695 does not apply)" (wip/archive/agents/S-0882.md, Decisions), S-0891's "I-0446 is on main, so T-3760 closes it in the worktree with --commit (D-0695 does not apply)" (wip/archive/agents/S-0891.md, Decisions), S-0888's "I-0444 was on main, so it was closed in the worktree with commit (98a3f0451)" (wip/archive/agents/S-0888.md, Decisions), and S-0892's "I-0390 is on main, so T-3791 closes it in the worktree with --commit (D-0695 does not apply)" (wip/archive/agents/S-0892.md, Decisions).

Sources: S-0858 (`wip/archive/agents/S-0858.md` § Decisions), I-0427, I-0426, S-0863, S-0866, S-0882, S-0891, S-0888, S-0892; [ADR-0248](../adrs/0248-every-acceptance-commits-the-main-checkout-s-uncommitted-files-under-wip-design.md).
