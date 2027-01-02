---
id: I-0545
title: flai upgrade start never layers the project's changes over the new template, so every project edit in a conflicting file is dropped
class: defect
status: open
count: 1
first_reported: 2026-12-25T05:14:38Z
last_reported: 2026-12-25T05:14:38Z
updated: 2027-01-02T09:00:28Z
---

# I-0545 flai upgrade start never layers the project's changes over the new template, so every project edit in a conflicting file is dropped

## Description
flai upgrade start never layers the project's changes over the new template, so every project edit in a conflicting file is dropped

## Instances

### 2026-12-25T05:14:38Z
Project: spotter.
Upgrading spotter from v1.1.49 to v1.1.92 with flai 1.136.1. ADR-0398 §2 and design/system/template.md say a three-way merge writes each hunk it settles into the worktree's file, and that a file only the project changed comes back whole. The code does not: apply in flai/internal/upgrade/session.go gives every conflict the policy replace and commits the template's file, and never calls MergeFile, which only flai upgrade diff and rebase.go use. startProvenance in resolve.go then classes the template's own text as the result, so each project change shows as project-dropped. Evidence: Makefile and scripts/lint-md.sh are the same in the old and new template, yet the session's first commit cut Makefile from 59 lines to 31 and lint-md.sh from 9 to 6, and opened dropped blocks on both. The operator had to restore 35 blocks by hand. Proposed fix: write MergeFile's text into the worktree at start and class from it, with a test that a file only the project changed comes back byte for byte.

## Remediation

Story S-1212 remediates this issue, created from it at 2027-01-02T09:00:28Z.
