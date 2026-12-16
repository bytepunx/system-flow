---
id: I-0491
title: The host's state is backed up, its agent credential rotated, and a half-made story start repaired only in a shell
class: efficiency
status: open
count: 1
first_reported: 2026-12-16T16:26:28Z
last_reported: 2026-12-16T16:26:28Z
updated: 2026-12-16T16:26:28Z
---

# I-0491 The host's state is backed up, its agent credential rotated, and a half-made story start repaired only in a shell

## Description
The host's state is backed up, its agent credential rotated, and a half-made story start repaired only in a shell

## Instances

### 2026-12-16T16:26:28Z
Story: S-0977.
The runbooks docs/operators/runbooks/backup.md and restore.md have the operator copy ~/.flai and each project's untracked files, and remove dashboard.agent-key and start the dashboard again to change the credential between the dashboard and the host. A start a crash cut short is finished with flai stream open. No page does any of the three. Restoring onto a new machine stays in a shell, since no flai runs there yet. Found while listing what the operator still does in a shell (ADR-0385); the cost of one occurrence was not measured.

## Remediation
