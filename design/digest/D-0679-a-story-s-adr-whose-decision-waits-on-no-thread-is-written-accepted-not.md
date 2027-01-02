---
id: D-0679
title: "A story's ADR whose decision waits on no thread is written accepted, not proposed: the operator reviews it when they accept the story, and a proposed ADR would leave the code with no decision to follow"
kind: decision
sources: [S-0846, S-0261, S-0837, S-0845, S-1030, S-1117, S-1143]
topics: [conventions, design, flai]
paths: [design/adrs, design/conventions/decisions.md]
date: 2026-11-28
status: active
absorbed_by: ""
asked_again: []
cited: [S-0883, S-0969, S-1030, S-1143]
---

# D-0679 A story's ADR whose decision waits on no thread is written accepted, not proposed: the operator reviews it when they accept the story, and a proposed ADR would leave the code with no decision to follow

S-0846 wrote ADR-0320, on how the auto-upgrade drains close-out jobs, with status `accepted` on its own branch, and gave its reason:

> ADR-0320 is written accepted rather than proposed: the operator's acceptance of S-0846 is where it is reviewed, and a proposed ADR would leave the code without a decision to follow.

S-0261 did the same with ADR-0104: "Accepted rather than proposed, since the plan asked for a thread only if the fix overrode TH-0032."

S-0837 did the same with ADR-0316, though its task T-3600's Work had drafted a thread to the operator first. From its Decisions (`wip/archive/agents/S-0837.md`):

```text
Accepted ADR-0316 without a thread to the operator, though T-3600's Work drafted one: the story's Goal, which the operator finalized, says to accept it, and the operator wrote the ADR (7c369edb3). Moved ADR-0240 and ADR-0273 from its refines to its supersedes, kept ADR-0094 under refines, and set superseded_by on both, as ADR-0302 and ADR-0313 did.
```

S-0845 did the same with ADR-0331, naming S-0854's ADR-0329 as the precedent. From its Decisions (`wip/archive/agents/S-0845.md`): "Fix chosen (ADR-0331, accepted as S-0854 did ADR-0329)".

So when no thread holds an operator's answer the decision depends on, the story's agent writes its ADR `accepted` and the code follows it. That holds the more when the operator wrote the ADR, or the Goal they finalized says to accept it: a task's drafted thread asking to accept it is not needed. The operator reviews the ADR with the story's diff at acceptance, and sends the story back if they would decide otherwise. When an answer on a thread is still pending, the other rule applies: the ADR stays `proposed` until that answer comes (D-0430). Until the ADR reaches main it is the story's own draft, amended in place (D-0591).

Sources: the Decisions of wip/archive/agents/S-0846.md, wip/archive/agents/S-0261.md, wip/archive/agents/S-0837.md, and wip/archive/agents/S-0845.md.

S-1030 did the same with ADR-0402, on the shape of an action a message carries. From its Decisions (`wip/archive/agents/S-1030.md`): "ADR-0402 written accepted (D-0679): its decision waits on no thread; TH-1582 settles only where rows land." A thread that settles how the decision is applied, not the decision itself, does not keep the ADR proposed.

S-1117 did the same with ADR-0431, on the domains of flai's code. From its Decisions (`wip/archive/agents/S-1117.md`): "ADR-0431 is accepted without a thread: E-0048 settles each of its choices, one binary and one module, thin entry points, and that a split is kept only if it moves its target." So an epic that settles an ADR's choices stands in for a thread, as a finalized Goal does.

S-1143 did the same with ADR-0438, on the overrule rate. From its Decisions (`wip/archive/agents/S-1143.md`): "ADR-0438 written accepted without a thread (D-0679): ADR-0433 section 12 settles the rate, and the ADR adds only the edges." So an earlier accepted ADR that settles the choice stands in for a thread too, when the new ADR only fills in what it left open.
