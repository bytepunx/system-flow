---
id: I-0629
title: flai guard passes flai check --fix and --record-issues, and flai verify, as reads for every strategic role and every sub-agent, though they write
class: defect
status: open
count: 1
first_reported: 2027-01-01T04:24:14Z
last_reported: 2027-01-01T04:24:14Z
updated: 2027-01-01T04:24:14Z
---

# I-0629 flai guard passes flai check --fix and --record-issues, and flai verify, as reads for every strategic role and every sub-agent, though they write

## Description
flai guard passes flai check --fix and --record-issues, and flai verify, as reads for every strategic role and every sub-agent, though they write

## Instances

### 2027-01-01T04:24:14Z
Story: S-1134.
Found by the verifier of S-1134. cliReads lists check with no condition and flagReads lists verify with only --job and --record-issues left out (flai/internal/guard/guard_tables.go), so flai check --fix rewrites generated files, and flai verify runs the suites, writes the verify record, and rebases with --sync-only. S-1134 refuses these forms to the delegate and its sub-agents alone (writesAsRead); the other roles and sub-agents still pass.

## Remediation
