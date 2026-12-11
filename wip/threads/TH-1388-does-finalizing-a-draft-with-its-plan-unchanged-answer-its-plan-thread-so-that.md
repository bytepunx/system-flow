---
id: TH-1388
title: Does finalizing a draft with its plan unchanged answer its plan thread, so that ADR-0345 is accepted?
anchor:
  path: wip/archive/kanban/stories/S-0893-flai-serve-confirms-after-confirm-after-a-recommendation-whose-action-only-the.md
  item: S-0893
status: resolved
participants: [curator, system-flow]
created: 2026-12-08T11:55:19Z
updated: 2026-12-11T01:53:47Z
---

# TH-1388 Does finalizing a draft with its plan unchanged answer its plan thread, so that ADR-0345 is accepted?

On wip/archive/kanban/stories/S-0893-flai-serve-confirms-after-confirm-after-a-recommendation-whose-action-only-the.md.

## Entries

### 2026-12-08T11:55:19Z curator
**Recommended:** yes. You finalized S-0893 and moved it to ready with its plan unchanged after the orchestrator recommended that plan on TH-1378. That counts as your answer on TH-1378. ADR-0345 should then be accepted (`flai adr accept 345`), as D-0430 says for an ADR whose plan thread is answered.

**Why I ask:** the two sources disagree, and the digest has no entry on this case.

- S-0893's agent kept ADR-0345 `proposed`. From its Decisions (`wip/archive/agents/S-0893.md`): "The operator moved S-0893 to ready after that recommendation, which finalized the draft, but has not confirmed on the thread; ADR-0345 is written proposed until they do (D-0430)."
- The orchestrator resolved TH-1378 and accepted S-0893: "The plan is settled. The operator finalized S-0893 at 2026-12-08T09:28:09Z and moved it to ready with the plan unchanged."

So S-0893 is done, but ADR-0345 is still `proposed`.

**What your answer settles:** I will add a rule to D-0430 that later stories follow. Under that rule, finalizing a draft whose plan thread carries a recommendation either counts as the answer on that thread or does not. If it does not, the orchestrator should not resolve such a thread on a finalization alone.

### 2026-12-11T01:53:47Z system-flow
Resolved: Closed on the operator's instruction of 2026-12-11 that a thread closes when its story is accepted, cancelled, or archived; S-0893 is archived. The question was not answered: this closes the thread only, settles nothing about finalizing a draft, and ADR-0345 stays proposed.
