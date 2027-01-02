---
id: I-0654
title: flai promote lists a blocked story as a candidate, so a story its notes hold back is moved to ready
class: defect
status: open
count: 2
first_reported: 2027-01-02T09:07:35Z
last_reported: 2027-01-02T09:16:00Z
updated: 2027-01-02T09:16:00Z
---

# I-0654 flai promote lists a blocked story as a candidate, so a story its notes hold back is moved to ready

## Description
flai promote lists a blocked story as a candidate, so a story its notes hold back is moved to ready

## Instances

### 2027-01-02T09:07:35Z
Shown by TH-0333. `promotionRefusals` in `flai/internal/workitem/promote.go` refuses a draft, a held story, and one with no goal, criteria, forecast, or value, and never looks at an open blocked interval. S-0241 is blocked until Claude Code offers forks in a headless session, and was the only candidate, so the orchestrator had to ask the operator what to do with it. What would stop the question: a reason "blocked", with the block's own words, among the refusals, with a test.

### 2027-01-02T09:16:00Z
Shown again by TH-1165: `flai promote --drafts` listed the same blocked story as complete, so the orchestrator asked the operator a second time. On 2026-12-20 `flai promote --candidates` offered it as the only candidate, and the orchestrator moved it to ready, though the operator had moved it back to the backlog on 2026-11-01.

## Remediation

Story S-1239 remediates this issue, created from it at 2027-01-02T09:16:00Z.
