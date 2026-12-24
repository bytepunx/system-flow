---
id: I-0482
title: The reminder channel is set only in a shell, with flai serve notify
class: efficiency
status: closed
count: 1
first_reported: 2026-12-16T16:26:25Z
last_reported: 2026-12-16T16:26:25Z
updated: 2026-12-24T22:56:14Z
---

# I-0482 The reminder channel is set only in a shell, with flai serve notify

## Description
The reminder channel is set only in a shell, with flai serve notify

## Instances

### 2026-12-16T16:26:25Z
Story: S-0977.
Where flai serve reminds the operator of what awaits them, notify.url and notify.command, is set and cleared only with flai serve notify set and clear. flai on the host offers the dashboard no method for it and no page shows it. ADR-0205 keeps agents from setting it, since notify.command runs through a shell on the host; no document says why the operator cannot set it, or at least the webhook, from the dashboard. Found while listing what the operator still does in a shell (ADR-0385); the cost of one occurrence was not measured.

## Remediation
Closed 2026-12-24T22:56:14Z: S-1041: the dashboard's Reminders section on Configuration › Features sets the reminder channel through the host API method settings.notify, and the starved-board thread links it.
