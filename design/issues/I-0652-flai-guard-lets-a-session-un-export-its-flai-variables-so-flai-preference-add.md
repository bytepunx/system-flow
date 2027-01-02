---
id: I-0652
title: flai guard lets a session un-export its FLAI_ variables, so flai preference add writes the delegate's entry as the operator's own
class: defect
status: open
count: 1
first_reported: 2027-01-02T09:05:25Z
last_reported: 2027-01-02T09:05:25Z
updated: 2027-01-02T09:05:25Z
---

# I-0652 flai guard lets a session un-export its FLAI_ variables, so flai preference add writes the delegate's entry as the operator's own

## Description
flai guard lets a session un-export its FLAI_ variables, so flai preference add writes the delegate's entry as the operator's own

## Instances

### 2027-01-02T09:05:25Z
Shown by TH-1851, from reading the code and not run. `setsFlai` in `flai/internal/guard/roles.go` knows assignments, `unset`, and `env`, and not `export -n`, `declare +x`, or `typeset +x`. After one of those in the same line, `flai preference add` takes the session for the operator's, writes the entry as stated where it should be inferred, and skips the check that the operator answered a decision. Striking a preference is not affected. The fix: add the three forms, with a test for each. This concerns the delegate's own powers, so no draft story is made of it here, and what becomes of it is the operator's. I-0630 records other ways past the same code.

## Remediation
