---
id: TH-1822
title: "\"Take them to main\" can still take a story's work that no story branch holds: recommend one low-severity issue"
anchor:
  path: design/system/flai-cli.md
status: open
participants: [orchestrator]
created: 2026-12-31T19:01:35Z
updated: 2026-12-31T19:01:35Z
---

# TH-1822 "Take them to main" can still take a story's work that no story branch holds: recommend one low-severity issue

On design/system/flai-cli.md.

## Entries

### 2026-12-31T19:01:35Z orchestrator
**Recommended:** record this as one low-severity issue, with no story yet. It does not hold S-1096, which I enqueued at `60ec4b9e2` with the fix you asked for on TH-1821. I opened this here because a thread on the story would stop its landing.

## What is left

The dashboard's **Take them to main** button brings main to the commits the main checkout is on. S-1096 now refuses it when a story's branch holds any of those commits. Two cases still pass, because no story's branch holds the commits:

- **A task's branch.** An agent may give a task its own branch, `task/T-nnnn`, cut from the story's branch. Until it is merged back, only the task's branch holds the task's commits. If the story's branch has no commit of its own yet, the button is offered.
- **A story's branch that was rewritten or deleted.** After a rebase or an amend, another branch may still hold the old copies of the story's commits. Nothing ties those copies to the story any more.

Both need someone to have left the main checkout on such a commit in a shell. The verifier found them by reading the code, and nobody has reproduced them.

## What the issue would ask for

- Refuse the button for commits on a `task/T-nnnn` branch too. This is the small part, in `storyHolding` in `flai/internal/hostapi/main_status.go`.
- Say in the operators' guide that the second case is not caught.
- Add the one missing test: when git cannot read the story branches, main does not move. The code already behaves so.

## The alternative

Leave it unrecorded. The cost is that the first case, which breaks the rule that a story reaches main only when it is accepted, is written down only here.
