---
id: I-0534
title: A role's harness definition is written again only in a shell, with flai role definition
class: efficiency
status: open
count: 1
cost: 5m
first_reported: 2026-12-24T16:23:38Z
last_reported: 2026-12-24T16:23:38Z
updated: 2027-01-02T08:59:35Z
---

# I-0534 A role's harness definition is written again only in a shell, with flai role definition

## Description
A role's harness definition is written again only in a shell, with flai role definition

## Instances

### 2026-12-24T16:23:38Z
Story: S-1058.
S-1058's sweep (row B142 of design/system/flaiover-dashboard.md § Actions a message carries) found flai/internal/check/check_roles.go line 181, agentCopies, telling the operator to run flai role definition. No host API method takes the step; TH-1620 settled that it needs an issue (ADR-0385 § 5).

## Remediation

Story S-1174 remediates this issue, created from it at 2027-01-02T08:59:35Z.
