---
id: ADR-0336
title: "An issue merge takes the earlier first_reported when both sides moved it, and the undone check keeps a tally line of main's in an issue file that the branch replaces with a line of the same key"
status: accepted
date: 2026-11-29
supersedes: []
superseded_by: []
refines: [ADR-0126, ADR-0155, ADR-0297, ADR-0309]
---

# ADR-0336 An issue merge takes the earlier first_reported when both sides moved it, and the undone check keeps a tally line of main's in an issue file that the branch replaces with a line of the same key

## Context

[ADR-0126](0126-a-rebase-of-a-story-branch-merges-an-issue-file-both-sides-changed-by-its.md) has a rebase that stops on an issue file both sides changed merge it by its instances. The counts and costs add up, `last_reported` and `updated` take the later side, and every other part takes the side that changed it. When both sides changed one part differently, the merge refuses and the stop is left for the agent. [ADR-0155](0155-a-rebased-story-branch-that-undoes-main-s-change-to-a-path-is-recorded-at-sync.md) has the sync record each path where the rebased branch removes lines main added, as [ADR-0297](0297-a-markdown-line-of-main-s-that-a-rebased-branch-removes-is-not-undone-when-a.md) and [ADR-0309](0309-a-line-main-added-is-undone-only-when-the-rebased-branch-removes-it-at-the-line.md) refine it. The check leaves out an issue file the merge settled at the sync.

[I-0428](../issues/I-0428-flai-stream-sync-flags-a-rebased-issue-bump-as-undoing-main-s-change-because.md) records what happens when the merge does not settle it. The issue was transferred from the authstar project, where it was I-0037. Two stories bump one issue. The second's rebase stops on the issue file, and the merge refuses, because both sides moved `first_reported` earlier. The agent resolves the stop by hand and continues the sync. The branch's `count:`, `last_reported:`, and `updated:` lines replace main's, since the merged file counts both sides' instances. The undone check then finds main's lines removed where main added them, and a changed count keeps none of main's words, so ADR-0297 does not keep them. The sync records the path, and the acceptance waits for `--keep-removal`. Authstar met it three times: S-0023 on I-0010 and on I-0019 on 2026-11-15, and S-0008 on I-0019 on 2026-11-28, which took `--keep-removal` with a reason. A file resolved by hand is not one the merge settled, so the check's exclusion of merged files does not cover it. A stop left for any other part both sides changed ends the same way.

The count itself is right. Tests of `mergedTally` show it counts each instance once: the base's count, plus each side's increments, less the instances both sides hold. Authstar's counts of 9 and 10 came from a hand merge or an older flai.

## Decision

An issue merge takes the earlier `first_reported` when both sides moved it. The undone check keeps a tally line of main's in an issue file that the branch replaces with a line of the same key.

- **The merge.** When only one side changed `first_reported`, the merge takes that side. When both changed it, the merge takes the earlier of the two, because a bump only moves it earlier. The merge no longer stops on it. The count and the cost are merged as before.
- **Issue files.** The rule applies to a file `<design>/issues/I-nnnn-<slug>.md`, directly in the issues folder of the design folder the manifest's `layout.design` names, `design` by default. It does not apply to `summary.md` or `README.md`.
- **Tally keys.** A tally line is `key:` at column zero, where the key is one of `count`, `cost`, `first_reported`, `last_reported`, and `updated`. These are the keys the issue merge recomputes from both sides.
- **The keep.** A tally line of main's that the branch removes where main added it is kept, not undone, when a line the branch adds is a tally line of the same key, whatever its value. The rule runs before ADR-0297's word rule.
- **Once.** Each line the branch adds keeps at most one line of main's, by this rule or the word rule.
- **A dropped key.** A tally line of main's whose key no added line has is still undone.
- **The revert.** A line the branch adds that is one of the lines main removed since the branch's old base keeps none, so ADR-0155's revert is still caught.
- **Shape, not place.** The rule judges a line by its shape, not by whether it lies in the front matter. The `-U0` hunks do not say where the front matter ends. An issue's body rarely has a line that starts with one of those keys and a colon.
- **Everything else.** Every other line of an issue file, and every other file, is judged as before.
- **The record.** `RecordedUndone` applies the same rule. A path recorded before the rule drops out of the record at its next read.

It applies wherever `FindUndone` and `RecordedUndone` are read: `flai stream sync`, `flai task done`'s sync, `flai accept`'s rebase and its preview, and the merge queue's eligibility. `FindUndone` takes the manifest, to know which paths are issue files.

## Consequences

- Two stories that bump one issue and both move its `first_reported` merge at the sync, with no stop for the agent.
- After a stop on an issue file the agent resolves by hand, the branch's own count, cost, and date lines replace main's, and the sync does not record the file as undoing main's change. The acceptance does not wait for `--keep-removal`.
- A branch that drops a tally key main added is still reported.
- A line in an issue's body that starts with a tally key and a colon is judged as a tally line too.
- The rule trusts the hand resolution's values. A count the agent got wrong is not reported by the undone check.

## Alternatives considered

- **Recount `count` from the instance blocks.** The merge would set the count to the number of instances, and `first_reported` and `last_reported` from their timestamps. An issue's count may exceed its blocks, as a transferred issue's does, so the recount would lower a true count. Lost.
- **Bound the rule to the front matter.** It needs each side's file, a `git show` per side per path, where the record's read runs one diff of the branch for all its paths ([I-0349](../issues/I-0349-board-get-s-undone-read-runs-one-git-diff-per-recorded-path-of-each-story-s.md)). The shape of a tally line is enough. Lost.
- **Leave it to `--keep-removal`.** Every second bump of one issue that stops would land by hand, outside the merge queue, for a removal that undoes nothing. Lost.
