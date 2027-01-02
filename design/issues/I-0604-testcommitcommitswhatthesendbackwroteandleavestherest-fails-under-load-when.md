---
id: I-0604
title: TestCommitCommitsWhatTheSendBackWroteAndLeavesTheRest fails under load when flai keeps its parsed items in a repository with no .gitignore
class: defect
status: open
count: 1
first_reported: 2026-12-30T13:57:11Z
last_reported: 2026-12-30T13:57:11Z
updated: 2027-01-02T09:00:42Z
---

# I-0604 TestCommitCommitsWhatTheSendBackWroteAndLeavesTheRest fails under load when flai keeps its parsed items in a repository with no .gitignore

## Description
TestCommitCommitsWhatTheSendBackWroteAndLeavesTheRest fails under load when flai keeps its parsed items in a repository with no .gitignore

## Instances

### 2026-12-30T13:57:11Z
Story: S-1094.
Met in S-1094's flai test race run on 2026-12-30, at a load of 40 to 60: git status after the commit also listed ?? .flai-cache/items-wip-kanban-stories.jsonl. The test's repository has no .gitignore, and flai writes the kept items file only once an item's parse is older than racyWindow, which a slow run reaches. It passed 5 of 5 alone under -race. A .gitignore with .flai-cache/ in the test's repository would end it.

## Remediation

Story S-1222 remediates this issue, created from it at 2027-01-02T09:00:42Z.
