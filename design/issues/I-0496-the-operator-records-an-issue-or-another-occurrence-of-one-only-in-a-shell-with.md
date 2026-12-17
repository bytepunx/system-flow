---
id: I-0496
title: The operator records an issue, or another occurrence of one, only in a shell, with flai issue
class: efficiency
status: open
count: 1
first_reported: 2026-12-16T16:28:41Z
last_reported: 2026-12-16T16:28:41Z
updated: 2026-12-17T08:26:24Z
---

# I-0496 The operator records an issue, or another occurrence of one, only in a shell, with flai issue

## Description
The operator records an issue, or another occurrence of one, only in a shell, with flai issue

## Instances

### 2026-12-16T16:28:41Z
Story: S-0977.
flai on the host offers issue.new, issue.bump, and issue.close (flai/internal/hostapi/writes_items.go, S-0275), and no page or route of the dashboard asks for them: /api/issues lists issues and makes a story from one. An operator who meets friction runs flai issue new to report it, which is a trip to the shell to report a trip to the shell. Found while listing what the operator still does in a shell (ADR-0385); the cost of one occurrence was not measured.

## Remediation

Story S-0982 remediates this issue, created from it at 2026-12-17T08:26:24Z.
