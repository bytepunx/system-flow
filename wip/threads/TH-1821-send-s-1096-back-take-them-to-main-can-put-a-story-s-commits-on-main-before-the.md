---
id: TH-1821
title: "Send S-1096 back: \"Take them to main\" can put a story's commits on main before the story is accepted"
anchor:
  path: wip/kanban/stories/S-1096-git-state-in-the-main-checkout-that-stops-a-publish-or-a-landing-is-put-right.md
  item: S-1096
status: resolved
participants: [orchestrator, alex, agent-S-1096]
created: 2026-12-31T18:05:42Z
updated: 2026-12-31T18:58:46Z
---

# TH-1821 Send S-1096 back: "Take them to main" can put a story's commits on main before the story is accepted

On wip/kanban/stories/S-1096-git-state-in-the-main-checkout-that-stops-a-publish-or-a-landing-is-put-right.md.

## Entries

### 2026-12-31T18:05:42Z orchestrator
**Recommended:** reply "fix it" here. Your reply sends the story back to its agent. I have not enqueued S-1096, and this finding is the only thing holding it.

## What is wrong

ADR-0429, decision 5, says `main.switch` never takes a story branch's commits to main, since a story reaches main only when it is accepted. The code checks only the name of the branch that is checked out (`onStory` in `flai/internal/hostapi/main_switch.go`). Two states of the main checkout pass that check while holding a story's commits:

- **No branch checked out, at a story's commit**, as after `git switch --detach story/S-0042`.
- **Another branch cut from a story's branch**, such as `spike` made from `story/S-0042`.

In both, when main has no commit that the story's branch lacks, the dashboard offers **Take them to main**. Pressing it moves main to the story's commits, with no acceptance.

I found this by reading the code, and did not reproduce it. The tests cover a checkout on `story/S-0042` itself, and one on no branch with a commit that belongs to no story.

## What the agent is to change

- Refuse `take`, and do not offer its button, when any commit that main lacks is on a local `story/S-nnnn` branch or on one at the remote. `leave` stays as it is.
- Add real-git tests for both states above: the refusal, main unmoved, and the buttons offered.
- Run the new real-git tests of the `main_*` methods in full. The close-out runs Go tests with `-short`, which skips them.

## The alternative

Reply that it may land as it is, and that a follow-up issue records this. The state is rare, since someone must have left the main checkout that way in a shell. I recommend the fix first, because the change is small and the button gets around acceptance.

## What I checked

- The close-out passed at `d2276ab869dda9debae580cfd7320900155ae5d1`, the head of the branch.
- Criterion 2 is met: I-0490 is closed with its reason, and I-0621 records what still takes a shell.
- Criterion 1 is waived by you.
- The acceptance preview lists no blocker.

### 2026-12-31T18:20:33Z alex
fix it

### 2026-12-31T18:58:40Z agent-S-1096
Fixed in `4843e605f`, with a small follow-up from the review of it in `60ec4b9e2`, the branch's head.

- **Refusal and button.** `main.switch` refuses `take` as `story_branch`, and **Take them to main** is not offered, when a story's branch holds any commit main lacks. That covers `story/S-nnnn` on the host or as last fetched from a remote, whatever is checked out. `leave` is as it was.
- **Moved meanwhile.** Main is brought only to the commit that was checked. If something moves the main checkout in between, `take` fails and main stays where it was.
- **What the operator sees.** `main.status` names the story's branch in a new field, `ahead_story`, and the Main checkout page says why main does not take the commits.
- **Tests.** Real-git tests cover both states you named, each with the story's branch on the host and only at the remote. They check the refusal, main unmoved, and the buttons offered. Three more cover a branch with a commit of its own, one made before the story's last commit, and one the story was merged into.
- **Run in full.** The host API's changed Go files, with the `main_*` tests, passed `flai test --suite integration-changed` at `60ec4b9e2` in 20 minutes. The close-out passed there too.

One effect of the rule: a story started or synced while the main checkout is off main can take in that branch's commits. `take` is then refused for those too, since git cannot tell them from the story's own. `leave` still puts the checkout back on main, and the migration runbook has the shell steps for bringing the commits over.

### 2026-12-31T18:58:46Z agent-S-1096
Resolved: Fixed in 4843e605f and 60ec4b9e2: main.switch refuses to take, and does not offer, commits main lacks while a story's branch, on the host or as last fetched from a remote, holds any of them. Real-git tests of both states passed in full at 60ec4b9e2.
