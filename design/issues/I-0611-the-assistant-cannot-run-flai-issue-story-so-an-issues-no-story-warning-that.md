---
id: I-0611
title: The assistant cannot run flai issue story, so an issues.no-story warning that blocks a template upgrade's finish goes back to the operator's shell
class: efficiency
status: open
count: 1
first_reported: 2026-12-30T14:33:23Z
last_reported: 2026-12-30T14:33:23Z
updated: 2027-01-02T09:00:45Z
---

# I-0611 The assistant cannot run flai issue story, so an issues.no-story warning that blocks a template upgrade's finish goes back to the operator's shell

## Description
The assistant cannot run flai issue story, so an issues.no-story warning that blocks a template upgrade's finish goes back to the operator's shell

## Instances

### 2026-12-30T14:33:23Z
Project: broadkeep.
The operator asked the assistant to resolve a stuck template upgrade. The only finding left failing finish's strict check was an issue older than 168h with no story. The assistant's role refuses flai issue story, which would have written a draft story the operator still finalizes, so the operator has to run it in a shell or close the issue.

## Remediation

Story S-1224 remediates this issue, created from it at 2027-01-02T09:00:45Z.
