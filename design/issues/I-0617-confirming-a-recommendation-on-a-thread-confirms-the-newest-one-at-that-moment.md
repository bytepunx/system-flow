---
id: I-0617
title: Confirming a recommendation on a thread confirms the newest one at that moment, not the one the operator saw, so one posted meanwhile is confirmed unread
class: defect
status: open
count: 1
cost: 5m
first_reported: 2026-12-31T06:46:22Z
last_reported: 2026-12-31T06:46:22Z
updated: 2027-01-02T08:59:52Z
---

# I-0617 Confirming a recommendation on a thread confirms the newest one at that moment, not the one the operator saw, so one posted meanwhile is confirmed unread

## Description
Confirming a recommendation on a thread confirms the newest one at that moment, not the one the operator saw, so one posted meanwhile is confirmed unread

## Instances

### 2026-12-31T06:46:22Z
Story: S-1100.
Found by reading, in the review of S-1100's diff, and not run. The host API's thread.confirm sends the thread's ID alone, and threads.Confirm takes the pending recommendation when it runs. When a second recommendation arrives between the operator's reading and their click, the click confirms that one. Since S-1100 a confirmation on a permission thread decides a protected write (ADR-0420), so a refuse the operator read can become an allow. A remedy: the confirm action names the time and author of the recommendation shown, and flai refuses it when another is pending.

## Remediation

Story S-1189 remediates this issue, created from it at 2027-01-02T08:59:52Z.
