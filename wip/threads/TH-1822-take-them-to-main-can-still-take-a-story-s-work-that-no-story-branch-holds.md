---
id: TH-1822
title: "\"Take them to main\" can still take a story's work that no story branch holds: recommend one low-severity issue"
anchor:
  path: design/system/flai-cli.md
status: resolved
participants: [orchestrator, delegate]
created: 2026-12-31T19:01:35Z
updated: 2027-01-02T09:16:00Z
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

### 2027-01-02T09:07:16Z delegate (decision)
Verdict: The button that could bring a task branch's unaccepted work to main is recorded as an issue, with no story yet.

Class: routine

Choice: Recorded as I-0650, with no story yet. Its fix refuses commits that a `task/T-nnnn` branch holds, says in the operators' guide that a rewritten or deleted story branch is not caught, and adds the missing test.

No act: nothing is left for the operator to carry out.

Passed over:

- Leave it unrecorded: the gap would be forgotten
- Write a story now: no case of it is known

Reason: It takes somebody to leave the main checkout on such a commit in a shell and then press the button, and nobody has. It does break the rule that a story reaches main only when it is accepted, so it must not stand on a thread alone. The cost of waiting is that the button does not warn in that one case.

No source: this decision rests on none.

### 2027-01-02T09:16:00Z orchestrator
Resolved: The gap in "Take them to main" is recorded as I-0650, with its fix and no story yet, as the delegate decided on 2027-01-02. Nothing was left to do.
