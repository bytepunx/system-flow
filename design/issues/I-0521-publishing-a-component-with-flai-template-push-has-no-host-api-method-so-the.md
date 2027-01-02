---
id: I-0521
title: Publishing a component with flai template push has no host API method, so the operator types it in a shell
class: efficiency
status: open
count: 1
cost: 5m
first_reported: 2026-12-23T20:51:00Z
last_reported: 2026-12-23T20:51:00Z
updated: 2027-01-02T08:59:28Z
---

# I-0521 Publishing a component with flai template push has no host API method, so the operator types it in a shell

## Description
Publishing a component with flai template push has no host API method, so the operator types it in a shell

## Instances

### 2026-12-23T20:51:00Z
Story: S-1030.
S-1030's inventory row B15: flai release and flai push (`flai/cmd/release.go` publishPending, `flai/cmd/push.go` newPushCmd) tell the operator to publish a component with `flai template push --tag`. The host API has no method for it, so the dashboard cannot draw it as a button (ADR-0385 § 5, ADR-0402). Settled on TH-1582 as a shell gap under this issue.

## Remediation

Story S-1168 remediates this issue, created from it at 2027-01-02T08:59:28Z.
