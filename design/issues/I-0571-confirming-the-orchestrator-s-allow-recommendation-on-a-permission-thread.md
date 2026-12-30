---
id: I-0571
title: Confirming the orchestrator's allow recommendation on a permission thread refuses the write, since permission_prompt reads the confirmation's first word
class: defect
status: open
count: 1
cost: 45m
first_reported: 2026-12-29T03:06:16Z
last_reported: 2026-12-29T03:06:16Z
updated: 2026-12-30T12:33:05Z
---

# I-0571 Confirming the orchestrator's allow recommendation on a permission thread refuses the write, since permission_prompt reads the confirmation's first word

## Description
Confirming the orchestrator's allow recommendation on a permission thread refuses the write, since permission_prompt reads the confirmation's first word

## Instances

### 2026-12-29T03:06:16Z
Story: S-1069.
S-1069's write of template/root/.claude/agents/verifier.md asked on TH-1687. The orchestrator posted `allow` as a recommendation, and the operator confirmed it. The confirmation's first word is "Confirmed", which permission_prompt reads as a refusal (flai/internal/ask/ask.go: the owner's first entry must begin with allow, yes, approve, approved, or ok). The next write was refused with "the operator refused: Confirmed the recommendation…". A third write opened a new thread, TH-1692, which waits for the operator's plain `allow`. About 45 minutes lost, plus another round of the operator's attention. Remedy: permission_prompt takes the confirmation of a pending allow recommendation as an allow, or the dashboard offers no confirm action on a permission thread.

## Remediation

Story S-1100 remediates this issue, created from it at 2026-12-30T12:33:05Z.
