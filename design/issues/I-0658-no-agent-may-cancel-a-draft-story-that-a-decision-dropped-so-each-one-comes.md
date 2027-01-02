---
id: I-0658
title: No agent may cancel a draft story that a decision dropped, so each one comes back to the operator as an act
class: efficiency
status: open
count: 1
first_reported: 2027-01-02T09:44:00Z
last_reported: 2027-01-02T09:44:00Z
updated: 2027-01-02T09:44:00Z
---

# I-0658 No agent may cancel a draft story that a decision dropped, so each one comes back to the operator as an act

## Description
No agent may cancel a draft story that a decision dropped, so each one comes back to the operator as an act

## Instances

### 2027-01-02T09:44:00Z
TH-1863 is the newest of four threads that show it. The delegate dropped three drafts of E-0048 on TH-1826, and a second thread, TH-1863, was needed only because neither the planner nor the orchestrator may move a story to `cancelled`. The decision on TH-1826 also said that nothing was left for the operator, which was wrong for the same reason. Earlier: TH-1091 and TH-1101 both asked to cancel S-0709, after its merge into S-0712 was confirmed on TH-1017, and S-0709 held an in-progress place meanwhile. TH-0813 asked it for S-0543. No key of `orchestration.permissions` covers a cancel, and the orchestrator's role file allows `item_move` only to ready. Until the cancel, a dropped draft stays listed by `flai promote --drafts` as complete. What would stop the question: a permission of the orchestrator's, off by default, to cancel a backlog story that an answer or a decision on a thread says to drop, citing that thread in the reason.

## Remediation
