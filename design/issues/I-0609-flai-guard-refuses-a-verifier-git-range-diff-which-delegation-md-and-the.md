---
id: I-0609
title: flai guard refuses a verifier git range-diff, which delegation.md and the verifier's definition tell it to run when it reviews a fix
class: defect
status: open
count: 1
cost: 5m
first_reported: 2026-12-30T14:14:59Z
last_reported: 2026-12-30T14:14:59Z
updated: 2027-01-02T08:59:50Z
---

# I-0609 flai guard refuses a verifier git range-diff, which delegation.md and the verifier's definition tell it to run when it reviews a fix

## Description
flai guard refuses a verifier git range-diff, which delegation.md and the verifier's definition tell it to run when it reviews a fix

## Instances

### 2026-12-30T14:14:59Z
Story: S-1095.
Met by the verifier that reviewed S-1095's fix T-4758: the guard refused `git range-diff` as a command that changes history, and the verifier compared the two commits with `git diff` instead. `gitReads` in `flai/internal/guard/guard_tables.go` lists the git commands that only read, and `range-diff` is not among them, though it writes nothing. A fix after a rebase is what the command is for, since the plain diff then mixes in what main brought.

## Remediation

Story S-1188 remediates this issue, created from it at 2027-01-02T08:59:50Z.
