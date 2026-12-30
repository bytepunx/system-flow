---
id: I-0605
title: flai issue new and bump write an instance whose markdown the project's lint rejects, which stops every story entering validate until a branch fixes it
class: defect
status: open
count: 1
cost: 25m
first_reported: 2026-12-30T14:04:49Z
last_reported: 2026-12-30T14:04:49Z
updated: 2026-12-30T14:04:49Z
---

# I-0605 flai issue new and bump write an instance whose markdown the project's lint rejects, which stops every story entering validate until a branch fixes it

## Description
flai issue new and bump write an instance whose markdown the project's lint rejects, which stops every story entering validate until a branch fixes it

## Instances

### 2026-12-30T14:04:49Z
Story: S-1095.
S-1095's validate job stopped at the smoke suite's markdown lint (TH-1782), with nothing of S-1095's wrong. I-0603, committed straight to main in b81e6e333, held the pattern `.markdownlint.*` twice outside a code span, which markdownlint reports as MD037. The writers of work items, threads, narratives, messages, and digest entries refuse such text through `workitem.Repo.LintGuard` (ADR-0061, ADR-0318); nothing in `flai/internal/issues` calls it. Two things to settle in the fix: whether `flai/internal/mdlint` implements MD037, without which the guard would not have caught this one, and that the close-out does not see it, since its markdown tier lints only what the branch and main's overlapping paths change. T-4758 puts the patterns in code spans on S-1095's branch.

## Remediation
