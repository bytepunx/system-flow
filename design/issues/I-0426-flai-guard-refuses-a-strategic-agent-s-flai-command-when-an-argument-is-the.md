---
id: I-0426
title: flai guard refuses a strategic agent's flai command when an argument is the word git and more words follow, so the curator cannot write a digest entry with --topic git unless it is the last flag
class: defect
status: closed
count: 1
cost: 40m
first_reported: 2026-11-29T07:35:28Z
last_reported: 2026-11-29T07:35:28Z
updated: 2026-11-29T07:50:47Z
---

# I-0426 flai guard refuses a strategic agent's flai command when an argument is the word git and more words follow, so the curator cannot write a digest entry with --topic git unless it is the last flag

## Description
flai guard refuses a strategic agent's flai command when an argument is the word git and more words follow, so the curator cannot write a digest entry with --topic git unless it is the last flag

## Instances

### 2026-11-29T07:35:28Z
TH-1339, 2026-11-29: the curator's flai digest new with --topic git --topic go was refused as 'runs only git's reads'. As the curator reads it, Guard.refuse in flai/internal/guard/guard_refusals.go matches every word of a simple command, not only the program, so the value git takes the git branch and gitSubcommand reads the next word as a subcommand. Five digest entries from S-0857 and S-0848 waited on the answer. The planner and analyzer are probably hit the same way.

## Remediation

Story S-0858 remediates this issue, created from it at 2026-11-29T07:35:33Z.
Closed 2026-11-29T07:50:47Z: Fixed by S-0858 (T-3663): Guard.refuse in flai/internal/guard/guard_refusals.go no longer looks at the words after flai run with one of its commands, up to find -exec's ; or +, but for flai kluster exec, so the word git given as a flag's value is flai's argument, not git run with a subcommand; TestTheCuratorsFlaiArgumentGitIsNotAProgram and TestAFlaiCommandsArgumentGitIsNotAProgram reproduce it
