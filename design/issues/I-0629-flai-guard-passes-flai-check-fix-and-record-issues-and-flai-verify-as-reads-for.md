---
id: I-0629
title: flai guard passes flai check --fix and --record-issues, and flai verify, as reads for every strategic role and every sub-agent, though they write
class: defect
status: open
count: 2
first_reported: 2027-01-01T04:24:14Z
last_reported: 2027-01-01T04:47:54Z
updated: 2027-01-02T09:00:52Z
---

# I-0629 flai guard passes flai check --fix and --record-issues, and flai verify, as reads for every strategic role and every sub-agent, though they write

## Description
flai guard passes flai check --fix and --record-issues, and flai verify, as reads for every strategic role and every sub-agent, though they write

## Instances

### 2027-01-01T04:24:14Z
Story: S-1134.
Found by the verifier of S-1134. cliReads lists check with no condition and flagReads lists verify with only --job and --record-issues left out (flai/internal/guard/guard_tables.go), so flai check --fix rewrites generated files, and flai verify runs the suites, writes the verify record, and rebases with --sync-only. S-1134 refuses these forms to the delegate and its sub-agents alone (writesAsRead); the other roles and sub-agents still pass.

### 2027-01-01T04:47:54Z
Story: S-1134.
S-1134's verifier again: a command taken for a read, such as flai serve mcp show, makes the file --config or FLAI_CONFIG names when there is none (config.Load), and flai verify S-nnnn --job's check and given() take a flag for given though it is another flag's value, as in flai verify S-nnnn --config --last. S-1134 closes both for the delegate and its sub-agents alone.

## Remediation

Story S-1230 remediates this issue, created from it at 2027-01-02T09:00:52Z.
