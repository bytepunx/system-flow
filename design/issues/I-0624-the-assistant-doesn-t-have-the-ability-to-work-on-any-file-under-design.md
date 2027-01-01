---
id: I-0624
title: The assistant doesn't have the ability to work on any file under design
class: blocker
status: closed
count: 1
first_reported: 2026-12-31T23:46:16Z
last_reported: 2026-12-31T23:46:16Z
updated: 2027-01-01T02:39:37Z
---

# I-0624 The assistant doesn't have the ability to work on any file under design

## Description
The assistant doesn't have the ability to work on any file under design

## Instances

### 2026-12-31T23:46:16Z
First occurrence.

## Remediation

Story S-1131 remediates this issue, created from it at 2026-12-31T23:46:32Z.
Closed 2027-01-01T02:39:37Z: S-1131: the assistant writes documents under design and docs through flai doc save, flai file save, and flai adr, while the operator's permission roles.assistant.permissions.edit_documents is on or allowed for the message (ADR-0434). It is off by default: the operator turns it on in the assistant's settings or with flai manifest set, once the release that carries S-1131 is installed. Files under design/workflows still change through a story.
