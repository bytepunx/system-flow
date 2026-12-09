---
id: ADR-0356
title: "An issue merge merges the body before or after an issue's instances by sections when both sides changed it, main's added lines first"
status: accepted
date: 2026-12-09
supersedes: []
superseded_by: []
refines: [ADR-0126, ADR-0336]
---

# ADR-0356 An issue merge merges the body before or after an issue's instances by sections when both sides changed it, main's added lines first

## Context

[ADR-0126](0126-a-rebase-of-a-story-branch-merges-an-issue-file-both-sides-changed-by-its.md) has a rebase that stops on an issue file both sides changed merge it by its instances. The counts and costs add up, `last_reported` and `updated` take the later side, and [ADR-0336](0336-an-issue-merge-takes-the-earlier-first-reported-when-both-sides-moved-it-and.md) has `first_reported` take the earlier. Every other field and the rest of the body take the side that changed them. When both sides changed one of them differently, the merge refuses and the stop is left for the agent. The merge takes the body before the `## Instances` section, and the body after it, each whole.

[I-0433](../issues/I-0433-a-rebase-cannot-settle-an-issue-file-whose-close-on-the-branch-meets-the.md) records a stop this leaves on every story made from an issue that closes it. When a story is made from an issue, main writes `Story S-nnnn remediates this issue, created from it at <ts>.` under the issue's `## Remediation`. When the story's branch closes the issue with `flai issue close`, it appends `Closed <ts>: <reason>` under the same heading, and sets `status: closed` and `updated`. Both sides then changed the body after the instances, so the merge refuses and the story's first sync after the close stops. S-0859 met it on 2026-11-29 when it closed I-0425. The agent resolved it by hand by keeping both lines, main's first.

`status` changes on the branch only, and `updated` already takes the later side, so neither stopped the merge. Only the body after the instances did.

## Decision

An issue merge merges the body before the instances, and the body after their section, by sections when both sides changed it, with main's added lines first.

- **One side.** A part only one side changed takes that side, as before.
- **Both sides.** A part both sides changed is merged as a markdown file is merged by sections ([ADR-0175](0175-a-rebase-that-stops-on-a-markdown-file-inside-the-manifest-s-shared-paths.md), [ADR-0276](0276-a-rebase-that-stops-on-a-markdown-file-under-the-manifest-s-design-or-docs.md)), with its line merge, its sentence merge ([ADR-0287](0287-a-section-merge-merges-a-paragraph-both-sides-change-by-its-sentences-keeping.md)), and its word merge ([ADR-0314](0314-a-section-merge-merges-a-line-both-sides-change-by-its-words-keeping-both.md)).
- **Order.** Lines both sides add at one place take ours's first. In a rebase, ours is the branch being rebased onto, main. So main's remediates line comes before the branch's `Closed` line, as the hand resolution kept them.
- **What still refuses.** What the section merge cannot settle, such as both sides changing the same words of one line, still refuses. The refusal names the part and the section merge's reason, for example `the body after its Instances section (section "Remediation": both sides change the same lines)`, and the stop is left for the agent.
- **Everything else.** The front matter, the instances, the count, and the cost merge as ADR-0126 and ADR-0336 have them.

The trial merge still leaves out issue files, and the fold of an open issue into main's of the same title is unchanged.

## Consequences

- A story's branch that closes the issue it was made from syncs without a stop, and the issue keeps both the remediates line and the `Closed` line, main's first.
- Any other change both sides make to an issue's description or remediation in different places merges too.
- A change both sides make to the same words of one line still stops the sync.
- The issue merge depends on the section merge, so a change to the section merge changes how an issue's body merges.

## Alternatives considered

- **Append the branch's `## Remediation` lines after main's, by a rule for that section alone.** It settles I-0433's case and no other, and the section merge already settles it. Lost.
- **Have the story's link and the close write in different sections.** Every issue file already written keeps both in `## Remediation`, and a reader looks for both there. Lost.
- **Leave it to the agent.** Every story made from an issue that closes it would stop at its first sync after the close, for a merge that needs no judgment. Lost.
