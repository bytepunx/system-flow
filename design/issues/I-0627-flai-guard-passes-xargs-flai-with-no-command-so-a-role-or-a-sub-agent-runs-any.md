---
id: I-0627
title: flai guard passes xargs flai with no command, so a role or a sub-agent runs any flai command from xargs's input
class: defect
status: open
count: 1
cost: 5m
first_reported: 2027-01-01T03:01:19Z
last_reported: 2027-01-01T03:01:19Z
updated: 2027-01-02T08:59:59Z
---

# I-0627 flai guard passes xargs flai with no command, so a role or a sub-agent runs any flai command from xargs's input

## Description
flai guard passes xargs flai with no command, so a role or a sub-agent runs any flai command from xargs's input

## Instances

### 2027-01-01T03:01:19Z
Story: S-1131.
Found while S-1131 closed a gap in how the guard reads `xargs`, and confirmed with a test of `Decide`: `xargs -a /tmp/t flai`, `echo x | xargs scripts/flai.sh`, and `xargs -I{} flai {}` pass for the role `assistant` and for a sub-agent, whatever the input holds, so the words from it can be any command the guard refuses by name. The guard refuses the same with `git` and `npm`, whose command it then cannot see (`fed` in `flai/internal/guard/npm.go`). A flai command that is a read, such as `xargs flai doc show`, passes too, and its input adds only operands and flags. S-1131 refuses `xargs` only on a line that also holds a command the assistant needs a permission for, such as a save or a push.

## Remediation

Story S-1193 remediates this issue, created from it at 2027-01-02T08:59:59Z.
