---
id: I-0428
title: flai stream sync flags a rebased issue bump as undoing main's change, because the issue's count line changes on both sides
class: efficiency
status: closed
count: 2
cost: 5m
first_reported: 2026-11-29T07:53:22Z
last_reported: 2026-11-29T08:27:39Z
updated: 2026-11-29T09:23:46Z
---

# I-0428 flai stream sync flags a rebased issue bump as undoing main's change, because the issue's count line changes on both sides

## Description
flai stream sync flags a rebased issue bump as undoing main's change, because the issue's count line changes on both sides

## Instances

### 2026-11-29T07:53:22Z
Transferred from the authstar project (bytepunx/authstar), where it was I-0037 with draft story S-0036, at the operator's request on 2026-11-29: the defect is flai's, so its fix belongs here.

What happens: two stories each bump the same issue. When the second rebases onto main, flai merges the issue's instances from both sides, but the front matter's count line (and sometimes first_reported) differs on both sides. Whatever count the branch ends with, main's count line is replaced, so flai stream sync warns that the story removes a line main added, and flai accept blocks until the operator passes --keep-removal for the issue file.

Instances in authstar:
- 2026-11-15, S-0023, I-0010: instances merged, count left at the branch's old 9 against main's 8, for 10 instances; set to 10 by hand, and the sync still warned.
- 2026-11-15, S-0023, I-0019: flai kept the story's instance but took main's count 10, for 11 instances.
- 2026-11-28, S-0008, I-0019, on flai 1.112 to 1.113: the branch raised count 14 to 15, moved first_reported earlier, and added its instance; acceptance was blocked as undoing main's change and took --keep-removal with a reason.

S-0767 (ADR-0297) and S-0800 fixed other cases of the undone check; neither covers this one, since a changed count keeps none of main's words.

Recommended in authstar's issue: the issue merge that keeps both sides' instances recounts count from the instances and sets first_reported and last_reported from them, and the undone check does not treat a replaced count, first_reported, last_reported, or updated line of an issue's front matter as a removal.

### 2026-11-29T08:27:39Z
Story: S-0859.
S-0859's sync, after closing I-0425 on the branch, flagged I-0425's updated: line as undoing main's change: main had set it when it made S-0859 from the issue, and the close set a later one. A deliberate rewrite, recorded in the narrative's Decisions.

## Impact
Three occurrences in the authstar project between 2026-11-15 and 2026-11-28, about 8m each; the 16m per cycle is the input flai derived for authstar's S-0036

- time_lost_per_cycle: 16m

## Remediation

Story S-0860 remediates this issue, created from it at 2026-11-29T07:53:25Z.
Closed 2026-11-29T09:23:46Z: S-0860 fixed it. T-3670: the issue merge takes the earlier first_reported when both sides moved it, so a merge no longer stops on it. T-3671: the undone check keeps main's count, cost, first_reported, last_reported, and updated lines in an issue file when the branch adds a line of the same key, so a stop resolved by hand is not recorded as undoing main's change. T-3669's tests reproduce both: TestMergeCountsTheInstancesBothSidesAdded and the sync test SyncRecordsNoUndoneIssueTheAgentMergedByHand.
