---
id: I-0571
title: Confirming the orchestrator's allow recommendation on a permission thread refuses the write, since permission_prompt reads the confirmation's first word
class: defect
status: closed
count: 1
cost: 45m
first_reported: 2026-12-29T03:06:16Z
last_reported: 2026-12-29T03:06:16Z
updated: 2026-12-31T06:39:21Z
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
Closed 2026-12-31T06:39:21Z: Fixed by S-1100. An owner's confirmation of a recommendation on a permission thread is now their answer, by the recommendation's first word, allow or refuse, and flai refuses to write a recommendation there that begins with neither (ADR-0420). TestTheOwnersConfirmationAnswersAsTheRecommendationBegins in flai/internal/ask/ask_test.go reproduces TH-1687. D-0828 tells agents that a confirmed allow refuses the write, which no longer holds from the release with S-1100; its other half, on a bare Resolved. (I-0597), still does.
