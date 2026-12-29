---
id: I-0556
title: A thread asking the operator to waive a criterion can be resolved with no waiver recorded, and the story stays held
class: efficiency
status: closed
count: 2
cost: 10m
first_reported: 2026-12-25T22:47:41Z
last_reported: 2026-12-28T23:33:57Z
updated: 2026-12-29T13:29:37Z
---

# I-0556 A thread asking the operator to waive a criterion can be resolved with no waiver recorded, and the story stays held

## Description
A thread asking the operator to waive a criterion can be resolved with no waiver recorded, and the story stays held

## Instances

### 2026-12-25T22:47:41Z
Story: S-1056.
S-1056's agent asked on TH-1646 (operator_only) for a waiver of parts of criteria 2 and 3. The operator resolved the thread with "Resolved." and no criteria waive, so S-1056 recorded no waiver and its move to review would still refuse. flai serve started the agent again on the resolution, and it had to open TH-1648 to ask a second time. The thread knows nothing of the criterion it asks about: resolving it neither waives nor asks whether to waive.

### 2026-12-28T23:33:57Z
Story: S-1056.
A correction to the first instance's sequel: on TH-1648 the operator did waive criteria 2 and 3 (at 2026-12-28T18:57Z, in S-1056's `waivers:`) and then resolved the thread. S-1056's agent could not see the waivers, because item_get and flai criteria list do not show them (I-0565). On TH-1646 no waiver was recorded. The gap stands: resolving a thread that asks for a waiver neither waives nor says whether a waiver was made.

## Remediation

When the operator resolves a thread that asks for a waiver, flai says whether the story's criteria were waived. If the asking agent named criteria on the thread and none of them is waived, flai asks the operator to waive them or answer otherwise, rather than resolving it silently. A cheaper first step: the thread's resolve offers **Waive criteria n, m** as an action, and the story's agent reads waivers from `item_get` once I-0565 is fixed.

Story S-1075 remediates this issue, created from it at 2026-12-28T23:35:30Z.
Closed 2026-12-29T13:29:37Z: Fixed by S-1075 (ADR-0408): a thread that asks for a waiver names its criteria, a resolve with no reason is refused while one is neither ticked nor waived and nobody has answered, the refusal and the dashboard offer the button that waives them, and the resolving entry says what became of each.
