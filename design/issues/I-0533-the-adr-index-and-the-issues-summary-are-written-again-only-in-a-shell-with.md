---
id: I-0533
title: The ADR index and the issues summary are written again only in a shell, with flai check --fix, flai adr index, or flai issue summary
class: efficiency
status: open
count: 1
cost: 5m
first_reported: 2026-12-24T16:23:37Z
last_reported: 2026-12-24T16:23:37Z
updated: 2027-01-02T08:59:34Z
---

# I-0533 The ADR index and the issues summary are written again only in a shell, with flai check --fix, flai adr index, or flai issue summary

## Description
The ADR index and the issues summary are written again only in a shell, with flai check --fix, flai adr index, or flai issue summary

## Instances

### 2026-12-24T16:23:37Z
Story: S-1058.
S-1058's sweep (row B140 of design/system/flaiover-dashboard.md § Actions a message carries) found check findings in flai/internal/check/check_docs.go line 78, check_records.go lines 204-208, and fix.go lines 58, 68 telling the operator to run flai check --fix, flai adr index, or flai issue summary. No host API method takes the step; TH-1620 settled that it needs an issue (ADR-0385 § 5).

## Remediation

Story S-1173 remediates this issue, created from it at 2027-01-02T08:59:34Z.
