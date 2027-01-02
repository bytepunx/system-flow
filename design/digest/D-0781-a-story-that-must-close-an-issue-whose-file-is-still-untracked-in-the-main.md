---
id: D-0781
title: A story that must close an issue whose file is still untracked in the main checkout does not copy the file into its worktree, since the acceptance commits main's copy first and the rebase stops on a file both sides added
kind: decision
sources: [S-1024, I-0511, TH-1562]
topics: [flai, cli, issues]
paths: [design/issues, flai/internal/issues/merge.go, flai/internal/storygit/open.go]
date: 2026-12-21
status: active
absorbed_by: ""
asked_again: []
cited: [S-1155, T-5007]
---

# D-0781 A story that must close an issue whose file is still untracked in the main checkout does not copy the file into its worktree, since the acceptance commits main's copy first and the rebase stops on a file both sides added

S-1024 was made to remediate I-0508 and I-0509, whose files the main checkout still held untracked when `flai story start` cut its branch. [ADR-0352](../adrs/0352-flai-story-start-and-flai-stream-open-commit-the-main-checkout-s-uncommitted.md) has the start commit such files on main first, but only when an uncommitted issue's `## Remediation` names the story as made from it. Neither issue named S-1024, so the branch lacked both files and `issue_close` in the worktree refused them.

The agent copied the two files into the worktree and closed them there, expecting the acceptance to settle main's copies. It did not. The second instance of [I-0511](../issues/I-0511-issues-a-story-was-made-from-stay-uncommitted-in-the-main-checkout-so-issue.md) records what followed:

```text
The acceptance first committed the main checkout's open copies on main (972bdb32d), so main and the branch each added the same files, and the rebase stopped: an issue merge needs the file's base version, and a file both sides added has none (git show :1: failed).
```

The story was sent back from acceptance on TH-1562 and had to close out again.

So a story that finds its issue missing from the worktree keeps the file off its branch. It closes the issue in the main checkout with `flai issue close`, without `--commit`, and the acceptance commits it, as D-0695 records and ADR-0352 keeps for a start whose commit failed. Whoever makes a story from an issue avoids the case with `flai issue story`, which writes the line that names the story.

When the copy has been made already and the rebase stops, S-1024's settlement was to take the branch's closed copies, once they were seen to hold all of main's text, and to regenerate `design/issues/summary.md` with `flai issue summary`.

I-0511 was open on 2026-12-21. A fix that commits the files before the branch is cut, or merges an issue with no base version, ends the need for this.

Sources: S-1024 (`wip/archive/agents/S-1024.md` § Decisions), I-0511, TH-1562.
