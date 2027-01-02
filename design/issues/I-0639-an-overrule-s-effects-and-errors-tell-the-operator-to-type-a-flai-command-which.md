---
id: I-0639
title: An overrule's effects and errors tell the operator to type a flai command, which the dashboard's ledger card shows
class: efficiency
status: open
count: 1
cost: 5m
first_reported: 2027-01-02T07:00:59Z
last_reported: 2027-01-02T07:00:59Z
updated: 2027-01-02T09:00:00Z
---

# I-0639 An overrule's effects and errors tell the operator to type a flai command, which the dashboard's ledger card shows

## Description
An overrule's effects and errors tell the operator to type a flai command, which the dashboard's ledger card shows

## Instances

### 2027-01-02T07:00:59Z
Story: S-1141.
In `flai/internal/overrule/overrule.go`, the effects on a blocked story name `flai unblock`, and the error of an overrule that stopped before its draft story names `flai story new`. The card shows flai's words as they come, and ADR-0402 wants no command on a page where a button does the step. `operator_text_test.go` does not scan that package. The sentences on what happens next, which `afterOverrule` in `flai/cmd/thread_overrule.go` makes, can also name `flai serve enable agent`, `flai ledger`, `flai preference add`, and `flai host start`.

## Remediation

Story S-1194 remediates this issue, created from it at 2027-01-02T09:00:00Z.
