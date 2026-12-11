---
id: I-0456
title: The dashboard cannot make a story from an issue an open story recorded on its branch, because flai issue story --story leaves its Remediation edit uncommitted in that story's worktree
class: efficiency
status: closed
count: 1
cost: 10m
first_reported: 2026-12-09T03:48:52Z
last_reported: 2026-12-09T03:48:52Z
updated: 2026-12-11T07:02:19Z
---

# I-0456 The dashboard cannot make a story from an issue an open story recorded on its branch, because flai issue story --story leaves its Remediation edit uncommitted in that story's worktree

## Description
The dashboard cannot make a story from an issue an open story recorded on its branch, because flai issue story --story leaves its Remediation edit uncommitted in that story's worktree

## Instances

### 2026-12-09T03:48:52Z
Story: S-0900.
S-0900 made the Issues page list the issues open stories recorded on their branches (I-0449), but a branch issue's Create Story is disabled with "make a story once S-nnnn is accepted". The host method issue.story takes no recording story: flai issue story --story writes the issue's Remediation link into the recording story's worktree and commits nothing there (flai/cmd/issue.go, newIssueStoryCmd's Then returns no paths when the issue came from another worktree), so that story's move to review refuses on clean-worktree, its acceptance shows uncommitted changes, and its sync refuses, unless its next flai task done sweeps the edit into an unrelated commit. The operator confirmed on TH-1397 to leave it out of S-0900. Proposed fix: flai issue story --story commits its Remediation edit, the issue file and summary.md, on the recording story's branch itself, as issue new --commit does, refusing before it writes while a rebase is unfinished or a flai serve job runs in that worktree; then issue.story takes story, POST /api/issues/:id/story passes it, and the Issues page enables the branch issue's Create Story.

## Remediation

Story S-0933 remediates this issue, created from it at 2026-12-11T04:44:23Z.
Closed 2026-12-11T07:02:19Z: Fixed by S-0933: flai issue story --story, and the MCP tool issue_story with story, commit the issue that names the new story, and summary.md, on the recording story's branch, so its worktree is left as clean as it was, and refuse before writing anything while a rebase is unfinished or a flai serve job runs there. The host method issue.story and the Issues page pass the recording story, so the dashboard makes a story from an issue an open story recorded on its branch.
