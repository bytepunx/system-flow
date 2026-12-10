---
id: I-0419
title: "flai check finds `issues.summary` outside the story at close-out"
class: efficiency
status: closed
count: 1
first_reported: 2026-11-27T22:49:52Z
last_reported: 2026-11-27T22:49:52Z
updated: 2026-12-10T02:02:53Z
---

# I-0419 flai check finds `issues.summary` outside the story at close-out

## Description
flai check finds `issues.summary` outside the story at close-out

## Instances

### 2026-11-27T22:49:52Z
Story: S-0850.
flai check found outside the story:
`design/issues/summary.md`: summary.md differs from what its issue files render; run flai check --fix or flai issue summary, which rewrite it

## Remediation

Story S-0916 remediates this issue, created from it at 2026-12-09T00:06:26Z.
Closed 2026-12-10T02:02:53Z: S-0916: every acceptance now writes design/issues/summary.md and the ADR index again in the main checkout from the files it is about to commit, before its acceptance commit (ADR-0363, storygit.WriteGeneratedAgain called from commitAcceptance in flai/cmd/accept.go). An analyzer's uncommitted issue bump can no longer land beside a summary the story's branch wrote from its own copy. TestAnAcceptanceWritesTheSummaryAgainFromTheFilesItCommits reproduces the case.
