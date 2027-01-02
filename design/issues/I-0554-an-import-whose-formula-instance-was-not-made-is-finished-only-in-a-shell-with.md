---
id: I-0554
title: An import whose formula instance was not made is finished only in a shell, with flai formula run
class: efficiency
status: open
count: 1
cost: 5m
first_reported: 2026-12-25T08:17:28Z
last_reported: 2026-12-25T08:17:28Z
updated: 2027-01-02T08:59:40Z
---

# I-0554 An import whose formula instance was not made is finished only in a shell, with flai formula run

## Description
An import whose formula instance was not made is finished only in a shell, with flai formula run

## Instances

### 2026-12-25T08:17:28Z
Story: S-1047.
S-1047's flai guard found it: flai import's error, when the import formula's instance was not made, tells whoever imported to make it with `flai formula run import --input path=<root> --ready --autocommit` in the imported project. The host API has formula.run, but flai/internal/actions has no constructor for it, so the error carries no action.

## Remediation

Story S-1179 remediates this issue, created from it at 2027-01-02T08:59:40Z.
