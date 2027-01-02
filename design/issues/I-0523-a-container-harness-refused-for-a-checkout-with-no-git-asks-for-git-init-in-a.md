---
id: I-0523
title: A container harness refused for a checkout with no git asks for git init in a shell, with no host API method for it
class: efficiency
status: open
count: 1
cost: 5m
first_reported: 2026-12-23T20:51:05Z
last_reported: 2026-12-23T20:51:05Z
updated: 2027-01-02T08:59:30Z
---

# I-0523 A container harness refused for a checkout with no git asks for git init in a shell, with no host API method for it

## Description
A container harness refused for a checkout with no git asks for git init in a shell, with no host API method for it

## Instances

### 2026-12-23T20:51:05Z
Story: S-1030.
S-1030's inventory row B80: containerHooks in `flai/internal/serve/container.go` tells the operator to run `git init` or repair the checkout. The host API has no method for it, so the dashboard cannot draw it as a button (ADR-0402). Settled on TH-1582 as a shell gap under this issue.

## Remediation

Story S-1170 remediates this issue, created from it at 2027-01-02T08:59:30Z.
