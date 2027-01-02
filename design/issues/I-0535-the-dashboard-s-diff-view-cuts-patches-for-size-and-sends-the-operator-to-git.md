---
id: I-0535
title: The dashboard's diff view cuts patches for size and sends the operator to git diff in a shell for the rest
class: efficiency
status: open
count: 1
cost: 5m
first_reported: 2026-12-24T16:23:38Z
last_reported: 2026-12-24T16:23:38Z
updated: 2027-01-02T08:59:36Z
---

# I-0535 The dashboard's diff view cuts patches for size and sends the operator to git diff in a shell for the rest

## Description
The dashboard's diff view cuts patches for size and sends the operator to git diff in a shell for the rest

## Instances

### 2026-12-24T16:23:38Z
Story: S-1058.
S-1058's sweep (row C63 of design/system/flaiover-dashboard.md § Actions a message carries) found flaiover/src/lib/components/DiffView.svelte line 68 saying some patches were cut for size and to see the rest with git diff. stream.diff returns the cut patches and no method returns the rest; TH-1620 settled that it needs an issue (ADR-0385 § 5).

## Remediation

Story S-1175 remediates this issue, created from it at 2027-01-02T08:59:36Z.
