---
id: I-0648
title: flai issue accepts text that breaks two markdown rules flai does not check, a reversed link and an undefined reference link
class: defect
status: open
count: 1
first_reported: 2027-01-02T09:05:16Z
last_reported: 2027-01-02T09:05:16Z
updated: 2027-01-02T09:05:16Z
---

# I-0648 flai issue accepts text that breaks two markdown rules flai does not check, a reversed link and an undefined reference link

## Description
flai issue accepts text that breaks two markdown rules flai does not check, a reversed link and an undefined reference link

## Instances

### 2027-01-02T09:05:16Z
Shown by TH-1801, from reading the code. `flai/internal/mdlint/mdlint.go` has neither MD011 nor MD052, and `.markdownlint.yaml` turns neither off. Code outside backticks, such as `f(x)[0]` or `args[i][j]`, may therefore be accepted in an issue's note and rejected by the project's lint once it is on main, where it would stop stories in the validating lane, as I-0605 tells. `docs/users/flai.md` says flai refuses what the project's lint rejects, and names no limit. Nobody has run markdownlint on those two examples: do that first. The fix: add the two rules, or state the limit in the guide.

## Remediation
