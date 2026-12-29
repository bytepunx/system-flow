---
id: TH-1689
title: "The validating lane is held: the main checkout has files a landing would fail on"
anchor:
  path: system-flow.yaml
status: resolved
participants: [flai serve]
created: 2026-12-29T02:26:15Z
updated: 2026-12-29T05:57:56Z
---

# TH-1689 The validating lane is held: the main checkout has files a landing would fail on

On system-flow.yaml.

## Entries

### 2026-12-29T02:26:15Z flai serve
The validating lane's preflight found what a landing would fail on in the main checkout, at main's head `d514b34fc083`:

- `wip/kanban/stories/S-1057-flai-serve-puts-a-container-story-s-worktree-pointers-right-itself-before-its.md`, line 118, `item.unknown-field`: `field "evidence" is not one this flai knows: a newer flai wrote it, or it is misspelled` (flai check)
- `wip/kanban/stories/S-1076-three-flai-tests-commit-or-rebase-with-no-git-identity-of-their-own-so-each.md`, line 75, `item.unknown-field`: `field "evidence" is not one this flai knows: a newer flai wrote it, or it is misspelled` (flai check)

The lane pulls no approved story into it until these are fixed. It changes none of these files: they are yours. Fix them in the main checkout. The lane looks again as the main checkout changes and as main's head moves, and the look that finds main clean clears the hold, resolves this thread, and pulls approved stories again, with nothing else asked of you.

### 2026-12-29T05:57:56Z flai serve
Resolved: main is clean: the validating lane's preflight found nothing at 2026-12-29T05:57:56Z, so the lane pulls approved stories again
