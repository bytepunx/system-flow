---
id: I-0626
title: "flai guard ends a $'…' quote at its first escaped quote, so a refused command behind one passes"
class: defect
status: open
count: 1
cost: 5m
first_reported: 2027-01-01T02:38:56Z
last_reported: 2027-01-01T02:38:56Z
updated: 2027-01-02T08:59:57Z
---

# I-0626 flai guard ends a $'…' quote at its first escaped quote, so a refused command behind one passes

## Description
flai guard ends a $'…' quote at its first escaped quote, so a refused command behind one passes

## Instances

### 2027-01-01T02:38:56Z
Story: S-1131.
Found while S-1131's guard rule was probed, and confirmed with `FLAI_ROLE=assist flai guard`: `git commit -m x` is refused, and the same command after `echo $'\\'' ;` with `#'` at the line's end passes. In bash, `\\'` inside `$'…'` is a quote and the string goes on. The guard's parser in `flai/internal/guard/guard_shell.go` reads a plain single quote, takes the command for text, and judges nothing of it. It holds for every session the guard holds, not the assistant alone. `withoutBodies` in `documents.go` leaves a line with such a quote whole for this reason, which covers the document saves only.

## Remediation

Story S-1192 remediates this issue, created from it at 2027-01-02T08:59:57Z.
