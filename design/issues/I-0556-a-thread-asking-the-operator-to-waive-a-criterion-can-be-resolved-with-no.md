---
id: I-0556
title: A thread asking the operator to waive a criterion can be resolved with no waiver recorded, and the story stays held
class: efficiency
status: open
count: 1
cost: 15m
first_reported: 2026-12-25T22:47:41Z
last_reported: 2026-12-25T22:47:41Z
updated: 2026-12-25T22:47:41Z
---

# I-0556 A thread asking the operator to waive a criterion can be resolved with no waiver recorded, and the story stays held

## Description
A thread asking the operator to waive a criterion can be resolved with no waiver recorded, and the story stays held

## Instances

### 2026-12-25T22:47:41Z
Story: S-1056.
S-1056's agent asked on TH-1646 (operator_only) for a waiver of parts of criteria 2 and 3. The operator resolved the thread with "Resolved." and no criteria waive, so S-1056 recorded no waiver and its move to review would still refuse. flai serve started the agent again on the resolution, and it had to open TH-1648 to ask a second time. The thread knows nothing of the criterion it asks about: resolving it neither waives nor asks whether to waive.

## Remediation
