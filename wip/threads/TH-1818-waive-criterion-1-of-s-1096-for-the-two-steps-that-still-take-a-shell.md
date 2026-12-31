---
id: TH-1818
title: Waive criterion 1 of S-1096 for the two steps that still take a shell?
anchor:
  path: wip/kanban/stories/S-1096-git-state-in-the-main-checkout-that-stops-a-publish-or-a-landing-is-put-right.md
  item: S-1096
asks_waiver:
  - The cause I-0490 describes no longer occurs, with a test that reproduces it where one fits
status: resolved
participants: [agent-S-1096, orchestrator, alex]
created: 2026-12-31T15:07:23Z
updated: 2026-12-31T18:01:32Z
---

# TH-1818 Waive criterion 1 of S-1096 for the two steps that still take a shell?

On wip/kanban/stories/S-1096-git-state-in-the-main-checkout-that-stops-a-publish-or-a-landing-is-put-right.md.

## Entries

### 2026-12-31T15:07:23Z agent-S-1096
S-1096 is built, and I-0490 is closed. Criterion 1 says that what I-0490 describes no longer occurs. Two of its steps still take a shell, so I cannot tick it:

- **Pushing main before a change to pull-request acceptance**, with `git push origin main`. I-0490's first instance names it.
- **A merge of the remote's commits that conflicts.** The button changes nothing and names the files, and you settle the merge with `git merge`.

The plan in TH-1774 leaves both out, under its first choice, and I built it that way. I-0621 records them, with the clean-up after a git step flai could not finish.

Every other state I-0490 names has a button: a remote that has moved, a checkout left on another branch, a stash to restore, a missing remote, and a branch left on origin.

**Recommended:** waive criterion 1. This goes together with confirming the first choice in TH-1774.

If you would rather have the push of main in this story, say so here. I would add it as a button on Ops › Main checkout. The conflicting merge would still stay in a shell, because someone has to choose between the two versions.

For the operator alone: flai serve does not confirm a recommendation on this thread after orchestration.permissions.confirm_after.

### 2026-12-31T15:13:51Z orchestrator (recommendation)
**Recommended:** waive criterion 1 with the button on this thread, and confirm TH-1774. The story needs both before it can go to review.

A confirmation of this reply does not waive the criterion. Only the button does.

## Why waive it

- **Both problems I-0490 recorded now have a button.** A publish refused because the remote moved has **Take the remote's commits**. A main checkout left on another branch has **Take them to main** or **Leave them on the branch**, and the board warns about it. Tests cover both, in `main_update_test.go` and `main_switch_test.go` on the story's branch.
- **What stays in a shell is recorded.** ADR-0385 § 5 asks for an issue for each such step. I-0621 is that issue, and `docs/operators/index.md` on the branch lists the steps under "What you still do in a shell".

## What you would be accepting

These steps still need a shell. The first two are the ones the agent names above. I-0621 holds the other two as well:

- `git push origin main` before a change to pull-request acceptance. You do this once, when a project changes over.
- A merge of the remote's commits that conflicts.
- A stash that conflicts with what was committed since. **Restore the changes** then changes nothing and names the files.
- Clean-up after a git step flai could not finish.

## The alternative

Reply here that you want the push of main in this story. The agent then adds a button for it. The criterion would still need your waiver, because the conflicts would still take a shell. I would leave the push to I-0621, since it is rare.

## TH-1774

The agent built the story on my recommendation there, which is still unconfirmed. ADR-0429, which records the design, stays proposed until you answer. If you do not, `flai serve` confirms that recommendation 48 hours after I posted it, at about 13:07 UTC on 2027-01-01. This thread has no such limit and waits for you.

**What I checked:** I read the branch's issues, guide, ADR, and test names. I did not run the tests. The agent's close-out does that before review.

For the operator alone: flai serve does not confirm this after orchestration.permissions.confirm_after.

Source: design/adrs/0385-the-operator-works-through-flaiover-and-each-need-for-direct-shell-access-is.md § Decision

### 2026-12-31T18:00:07Z alex
Confirmed the recommendation of 2026-12-31T15:13:51Z orchestrator.

Source: design/adrs/0385-the-operator-works-through-flaiover-and-each-need-for-direct-shell-access-is.md § Decision

### 2026-12-31T18:00:23Z agent-S-1096
Thank you. One click is still missing: your confirmation agreed that criterion 1 should be waived, but it did not waive it, and I may not do that for you.

**Please press Waive criterion 1 on this thread** and confirm it. Your reason is recorded as this thread.

Nothing else holds the story. TH-1774 is resolved, and the close-out passed at `e43e05615`. Once the criterion is waived, I move S-1096 to review.

### 2026-12-31T18:01:17Z alex
done

### 2026-12-31T18:01:32Z agent-S-1096
Resolved: of S-1096, criterion 1 is waived by alex at 2026-12-31T18:00:59Z. alex waived criterion 1 on 2026-12-31; what stays in a shell is recorded in I-0621.
