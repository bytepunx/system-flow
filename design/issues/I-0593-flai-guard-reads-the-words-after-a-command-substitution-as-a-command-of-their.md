---
id: I-0593
title: flai guard reads the words after a command substitution as a command of their own, so a write or a git command split by one passes
class: defect
status: open
count: 1
cost: 5m
first_reported: 2026-12-30T07:41:41Z
last_reported: 2026-12-30T07:41:41Z
updated: 2027-01-02T08:59:46Z
---

# I-0593 flai guard reads the words after a command substitution as a command of their own, so a write or a git command split by one passes

## Description
flai guard reads the words after a command substitution as a command of their own, so a write or a git command split by one passes

## Instances

### 2026-12-30T07:41:41Z
Story: S-1087.
S-1087's verifier found it, and FLAI_ROLE=plan flai guard shows it: curl -H "Date: $(date)" -o design/x https://a, cp $(cat list) x, and sed -i "s/a/$(date)/" x.go each exit 0. parse in flai/internal/guard/guard_shell.go ends the command at $( or a backtick and begins another after it closes (ADR-0361), so -o design/x is judged as a command named -o. It was so before S-1087, which leaves it: every rule reads the line through parse, and the same command would have to go on past the substitution for all of them.

## Remediation

Story S-1184 remediates this issue, created from it at 2027-01-02T08:59:46Z.
