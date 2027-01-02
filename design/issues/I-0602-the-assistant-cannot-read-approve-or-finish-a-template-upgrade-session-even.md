---
id: I-0602
title: The assistant cannot read, approve, or finish a template upgrade session, even when the operator asks it to resolve one
class: efficiency
status: open
count: 2
first_reported: 2026-12-30T11:58:04Z
last_reported: 2026-12-30T13:51:50Z
updated: 2027-01-02T09:00:41Z
---

# I-0602 The assistant cannot read, approve, or finish a template upgrade session, even when the operator asks it to resolve one

## Description
The assistant cannot read, approve, or finish a template upgrade session, even when the operator asks it to resolve one

## Instances

### 2026-12-30T11:58:04Z
Project: spotter.
The operator asked the assistant to resolve a stuck template upgrade. flai guard refused flai upgrade status, since the assistant's role file lists no flai upgrade call and no permission covers one, so it could not see which files were pending or why finish refused. It found the cause from git and flai check in the upgrade's worktree: the template's longer code-quality convention plus the project's own additions passed the 120-line limit, conventions.length, which the merger had not noticed. It shortened the file there, and the operator still has to approve the files and finish the upgrade by hand.

### 2026-12-30T13:51:50Z
Project: authstar.
The operator asked the assistant to resolve a template upgrade whose finish was refused on a strict-check warning: an old issue still open with no story, whose closing was lost when its remediation story was cancelled. The assistant could neither close that issue (flai issue close is not in its role) nor approve the changed files and finish the session, so the operator has to close the issue, approve, and finish from a shell or the dashboard.

## Remediation

Story S-1221 remediates this issue, created from it at 2027-01-02T09:00:41Z.
