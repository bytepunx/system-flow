---
id: I-0532
title: A container flai serve could not stop is stopped only in a shell, with docker stop
class: efficiency
status: open
count: 1
cost: 5m
first_reported: 2026-12-24T16:23:37Z
last_reported: 2026-12-24T16:23:37Z
updated: 2027-01-02T08:59:32Z
---

# I-0532 A container flai serve could not stop is stopped only in a shell, with docker stop

## Description
A container flai serve could not stop is stopped only in a shell, with docker stop

## Instances

### 2026-12-24T16:23:37Z
Story: S-1058.
S-1058's sweep (row B128 of design/system/flaiover-dashboard.md § Actions a message carries) found flai/internal/serve/container.go line 651, stopContainer, telling the operator to stop a container still running with docker stop. No host API method takes the step, and no document keeps it in a shell; TH-1620 settled that it needs an issue (ADR-0385 § 5).

## Remediation

Story S-1172 remediates this issue, created from it at 2027-01-02T08:59:32Z.
