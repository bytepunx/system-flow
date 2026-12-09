---
id: I-0433
title: A rebase cannot settle an issue file whose close on the branch meets the remediates line main wrote when it made the story, so the story's first sync after the close stops
class: efficiency
status: closed
count: 1
cost: 5m
first_reported: 2026-11-29T08:27:35Z
last_reported: 2026-11-29T08:27:35Z
updated: 2026-12-09T17:22:39Z
---

# I-0433 A rebase cannot settle an issue file whose close on the branch meets the remediates line main wrote when it made the story, so the story's first sync after the close stops

## Description
A rebase cannot settle an issue file whose close on the branch meets the remediates line main wrote when it made the story, so the story's first sync after the close stops

## Instances

### 2026-11-29T08:27:35Z
Story: S-0859.
S-0859 closed I-0425 with flai issue close --commit, which wrote its Closed line under ## Remediation and set updated. Main had meanwhile written 'Story S-0859 remediates this issue' under the same heading and its own updated, when the story was made from the issue. The close-out's sync stopped on the issue file and design/issues/summary.md: the merge by instances does not settle two additions to ## Remediation, nor updated both changed. Resolved by hand: both Remediation lines, main's first, and the later updated. The sync then flagged the old updated line as undone (I-0428's case).

## Remediation

Story S-0912 remediates this issue, created from it at 2026-12-09T00:06:21Z.
Closed 2026-12-09T17:22:39Z: S-0912 fixed it: issues.Merge (flai/internal/issues/merge.go) now merges the body before and after an issue's Instances section by sections, as storygit.MergeMarkdown merges a markdown file, when both sides changed it, with main's insertions first, so a close on the branch meets main's remediates line under Remediation without a stop. T-3847's tests reproduce it, in merge_test.go and a real-git sync test in flai/cmd/stream_sync_test.go.
