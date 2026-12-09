---
id: I-0439
title: "A Go test that runs zsh -c reads the host's startup files, so a ~/.zshenv that prints terminal escapes fails TestKlusterEnvQuotesForTheShell"
class: defect
status: closed
count: 1
cost: 10m
first_reported: 2026-12-02T20:08:57Z
last_reported: 2026-12-02T20:08:57Z
updated: 2026-12-09T00:55:58Z
---

# I-0439 A Go test that runs zsh -c reads the host's startup files, so a ~/.zshenv that prints terminal escapes fails TestKlusterEnvQuotesForTheShell

## Description
A Go test that runs zsh -c reads the host's startup files, so a ~/.zshenv that prints terminal escapes fails TestKlusterEnvQuotesForTheShell

## Instances

### 2026-12-02T20:08:57Z
Story: S-0866.
S-0866's flai test on flai/cmd failed twice, about five minutes each, on TestKlusterEnvQuotesForTheShell in flai/cmd/kluster_test.go, a test the story did not touch: zsh -c read the operator's ~/.zshenv, changed that morning, which prints \x1b[<u\x1b[>4;0m before any output. T-3696 runs the test's zsh with -f, reading no startup file. Any other test that shells out to zsh (or to a shell reading the operator's rc files) can fail the same way on this host; grep for exec.Command("zsh" found no other in flai/cmd.

## Remediation

Story S-0899 remediates this issue, created from it at 2026-12-09T00:06:09Z.
Closed 2026-12-09T00:55:58Z: T-3696 (S-0866) runs TestKlusterEnvQuotesForTheShell's zsh with -f, so it reads none of the host's startup files; T-3798 (S-0899) runs that zsh with ZDOTDIR and HOME at a folder whose .zshenv prints the escapes this issue names, so dropping -f fails the test on any host.
