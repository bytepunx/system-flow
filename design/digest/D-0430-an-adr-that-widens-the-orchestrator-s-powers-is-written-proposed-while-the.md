---
id: D-0430
title: An ADR that widens the orchestrator's powers is written proposed while the operator's answer on its plan thread is pending, and accepted on that answer, a confirm_after confirmation included
kind: decision
sources: [S-0524, TH-0695, S-0529, TH-0701, S-0576, TH-0832, S-0852, TH-1329, S-0883, TH-1375, S-0978, TH-1500, S-1113, TH-1829]
topics: [orchestration, planning, conventions]
paths: [design/adrs, design/adrs/0222-with-plan-backlog-epics-or-plan-backlog-stories-on-the-orchestrator-may-ask-the.md, design/adrs/0221-while-the-merge-queue-can-batch-a-hand-acceptance-is-refused-until-the-queue.md, design/adrs/0254-flai-runs-one-kluster-per-project-from-the-config-its-manifest-s-kluster-block.md, design/adrs/0322-with-keep-removals-on-the-orchestrator-keeps-a-recorded-removal-of-main-s-lines.md]
date: 2026-10-30
status: compacted
absorbed_by: ""
asked_again: []
cited: [S-0883, S-0893, S-0978, S-1015, S-1092, S-1095, S-1096, S-1098, S-1099, S-1100, S-1114, T-3761, TH-1388, TH-1421]
---

# D-0430 An ADR that widens the orchestrator's powers is written proposed while the operator's answer on its plan thread is pending, and accepted on that answer, a confirm_after confirmation included

S-0524 built a change that lets the orchestrator start the planner on items planned before. Its story's agent wrote the ADR before the operator had confirmed the plan, and kept it `proposed` until then:

> The ADR was written `proposed` while the operator's confirmation on TH-0695 was pending, since the change widens the orchestrator's powers.

The answer came from `flai serve`, not the operator. It confirmed the orchestrator's recommendation once `orchestration.permissions.confirm_after` had passed, as ADR-0206 allows. The agent took that confirmation as the answer and accepted the ADR:

> TH-0695 settled: flai serve confirmed the orchestrator's recommendation to approve the remedy at 2026-10-30T14:44:33Z, after 48h with no answer from the operator (orchestration.permissions.confirm_after, ADR-0206), and the orchestrator resolved the thread. ADR-0222 is accepted on that answer. The operator can still send S-0524 back at review if they would have chosen otherwise.

S-0529 did the same for a fix that limits the operator's own acceptance rather than widening the orchestrator's powers. Its planner proposed the fix on TH-0701, and the orchestrator recommended it there because it reverses a consequence of ADR-0174 and binds the operator. The story's agent built it before the answer came:

> Build the fix the planner proposed and the orchestrator recommends on TH-0701, whose confirmation by the operator is still pending. The ADR is written `proposed` until the operator confirms. If the operator picks another fix there, T-2263 and T-2264 are redone and the ADR is rejected.

`flai serve` confirmed that recommendation after `confirm_after` (48h) at 2026-10-30T18:19:21Z, and T-2346 accepted ADR-0221 on it.

S-0576 met the case where the operator's first answer changes the ADR rather than accepting it. On TH-0832 the operator answered ADR-0254's four points with changes. The story's agent revised the ADR while it was still `proposed`, asked on the same thread for a final "accept", and meanwhile let the tasks that only describe the ADR run, since the answer had settled its content:

> Plan changed: T-2470 and T-2471 lost their `after` on T-2469 and ran while the final "accept" is pending. The operator's answer settled the ADR's content, and only the formal acceptance remains. If the operator changes anything else, T-2469 reopens the work on `design/system/kluster.md`.

The operator confirmed the orchestrator's recommendation to accept on TH-0832, and the agent then ran `flai adr accept 254` and committed it with T-2469.

S-0852 met the case where the answer comes from a session the operator delegated. Its plan on TH-1329 widened the orchestrator's powers with ADR-0322, `keep_removals`. A session the operator had told to complete drafts and queue ready work, `claude-concierge`, answered there for the operator: "the plan stands, with keep_removals off by default so ADR-0155's rule holds until the operator turns the permission on. The operator was told this refines ADR-0155 and can still cancel the story or reject the ADR at review." The story's agent took that as the answer, from its narrative's Decisions:

> ADR-0322 status is accepted: the operator delegated the plan's confirmation on TH-1329 and can still reject it at review.

S-0883 applied the rule to an ADR-only story whose choices were the operator's: ADR-0341, where a project's checks are named and what an upgrade does with a host-wide list. Its two tasks sat in two layers, the first writing the ADR `proposed` and asking on TH-1375, the second accepting it with the answer. From its Decisions (`wip/archive/agents/S-0883.md`):

> ADR-0341 is proposed, not accepted (D-0679 / D-0430): its decision waits on the operator's answer on TH-1375.
>
> Operator's answer on TH-1375 (2026-12-08, confirming the orchestrator's recommendation): 1B and 2C. ADR-0341's Decision states them and cites the thread; it was accepted with flai adr accept, which regenerated the index row.

The orchestrator's recommendation there was marked for the operator alone, since it changes host configuration, so only the operator's own confirmation could settle it. A sibling story, S-0884, was accepted while the thread waited, and the agent updated ADR-0341's Consequences to say so before accepting it.

So an ADR whose decision waits on the operator's answer on a thread stays `proposed` until that thread is answered, whether it widens an agent's powers, limits the operator's, or sets anything else the operator must choose. A confirmation after `confirm_after` counts as that answer, unless the recommendation is marked for the operator alone, and so does an answer by a session the operator delegated the confirmation to. Review is the operator's last chance to decline it. Should the operator pick another fix, the ADR is set `rejected` (ADR-0223) and the work redone. When the answer changes the ADR, it is revised while still `proposed` and accepted on a final confirmation, and the design and convention tasks that describe it may run once the answer has settled its content, to be reopened if the operator changes more. D-0679 is the other side: an ADR whose decision waits on no thread is written `accepted`.

S-0978 cited this entry for ADR-0387, which widens where the operator's assistant may write. It built all four tasks on the recommendation pending on TH-1499, with the ADR `proposed`, and passed its close-out before the answer came. From its Decisions (`wip/archive/agents/S-0978.md`): "The ADR stays `proposed` until the thread is answered, as D-0430 says." The operator's confirmation on TH-1500 let it accept the ADR. That commit moved the branch's head, so the close-out ran a second time, 13m36s, before the move to review.

S-1113 applied the rule to ADR-0433, which settles the delegate, the role that decides threads for the operator. It wrote the ADR `proposed` and put five choices to the operator on TH-1829. Their answer overruled one of them, the acceptance of a story that changes a protected path, so the agent changed the ADR before accepting it. It had a second reason to wait, from its Decisions (`wip/archive/agents/S-1113.md`): "The ADR stays proposed until T-4792 has written the story IDs into its table, because an accepted ADR is not edited." So an ADR that lists the stories that build it is accepted once those stories exist as drafts.

Source: the Decisions of wip/archive/agents/S-0524.md and TH-0695; the Decisions of wip/archive/agents/S-0529.md and TH-0701; the Decisions of wip/archive/agents/S-0576.md and TH-0832; the Decisions of wip/archive/agents/S-0852.md and TH-1329; the Decisions of wip/archive/agents/S-0883.md and TH-1375; the Decisions of wip/archive/agents/S-0978.md and TH-1500; the Decisions of wip/archive/agents/S-1113.md and TH-1829.
