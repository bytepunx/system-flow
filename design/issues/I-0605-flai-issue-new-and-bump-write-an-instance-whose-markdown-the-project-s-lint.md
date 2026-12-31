---
id: I-0605
title: flai issue new and bump write an instance whose markdown the project's lint rejects, which stops every story entering validate until a branch fixes it
class: defect
status: closed
count: 1
cost: 25m
first_reported: 2026-12-30T14:04:49Z
last_reported: 2026-12-30T14:04:49Z
updated: 2026-12-31T07:40:19Z
---

# I-0605 flai issue new and bump write an instance whose markdown the project's lint rejects, which stops every story entering validate until a branch fixes it

## Description
flai issue new and bump write an instance whose markdown the project's lint rejects, which stops every story entering validate until a branch fixes it

## Instances

### 2026-12-30T14:04:49Z
Story: S-1095.
S-1095's validate job stopped at the smoke suite's markdown lint (TH-1782), with nothing of S-1095's wrong. I-0603, committed straight to main in b81e6e333, held the pattern `.markdownlint.*` twice outside a code span, which markdownlint reports as MD037. The writers of work items, threads, narratives, messages, and digest entries refuse such text through `workitem.Repo.LintGuard` (ADR-0061, ADR-0318); nothing in `flai/internal/issues` calls it. `flai/internal/mdlint` implements MD037, so the guard would have refused it. The close-out did not see it either, since its markdown tier runs again only for the paths of main's that overlap the branch's change set. T-4758 puts the patterns in code spans on S-1095's branch.

## Remediation

Story S-1107 remediates this issue, created from it at 2026-12-30T15:05:03Z.
Closed 2026-12-31T07:40:19Z: Fixed by S-1107 (ADR-0425): `flai issue new`, `bump`, and `close`, and the MCP tools and host methods that do the same, lint the issue as they would write it and refuse text the project's markdown lint rejects, such as `.markdownlint.*` twice outside a code span (MD037), with exit 4 and each finding's line and rule. Nothing is written or committed. `TestTextTheLintRejectsIsRefusedAndNothingIsWritten` in `flai/internal/issues` reproduces it.
