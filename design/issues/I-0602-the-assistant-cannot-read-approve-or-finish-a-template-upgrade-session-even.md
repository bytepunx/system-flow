---
id: I-0602
title: The assistant cannot read, approve, or finish a template upgrade session, even when the operator asks it to resolve one
class: efficiency
status: open
count: 1
first_reported: 2026-12-30T11:58:04Z
last_reported: 2026-12-30T11:58:04Z
updated: 2026-12-30T11:58:04Z
---

# I-0602 The assistant cannot read, approve, or finish a template upgrade session, even when the operator asks it to resolve one

## Description
The assistant cannot read, approve, or finish a template upgrade session, even when the operator asks it to resolve one

## Instances

### 2026-12-30T11:58:04Z
Project: spotter.
The operator asked the assistant to resolve a stuck template upgrade. flai guard refused flai upgrade status, since the assistant's role file lists no flai upgrade call and no permission covers one, so it could not see which files were pending or why finish refused. It found the cause from git and flai check in the upgrade's worktree: the template's longer code-quality convention plus the project's own additions passed the 120-line limit, conventions.length, which the merger had not noticed. It shortened the file there, and the operator still has to approve the files and finish the upgrade by hand.

## Remediation
