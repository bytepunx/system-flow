---
id: I-0522
title: "A story whose agent names a retired provider can only be cleared in a shell: item.edit takes no provider"
class: efficiency
status: open
count: 1
cost: 5m
first_reported: 2026-12-23T20:51:03Z
last_reported: 2026-12-23T20:51:03Z
updated: 2027-01-02T08:59:29Z
---

# I-0522 A story whose agent names a retired provider can only be cleared in a shell: item.edit takes no provider

## Description
A story whose agent names a retired provider can only be cleared in a shell: item.edit takes no provider

## Instances

### 2026-12-23T20:51:03Z
Story: S-1030.
S-1030's inventory row B42: flai serve's refuseRetiredProvider (`flai/internal/serve/agents_start.go`) tells the operator to run `flai edit --provider ""`. The host API's item.edit takes no provider, so the refusal cannot carry an action the dashboard draws (ADR-0402). Settled on TH-1582 as a shell gap under this issue.

## Remediation

Story S-1169 remediates this issue, created from it at 2027-01-02T08:59:29Z.
