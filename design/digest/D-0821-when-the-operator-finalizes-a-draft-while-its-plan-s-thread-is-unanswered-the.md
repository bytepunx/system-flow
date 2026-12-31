---
id: D-0821
title: When the operator finalizes a draft while its plan's thread is unanswered, the story's agent takes the finalized scope as the choice, builds what it says, and records that in its Decisions
kind: decision
sources: [S-1081, TH-1709, TH-1724, S-0387, S-0395, TH-0501, S-0458, TH-0553, S-0564, TH-0845, S-0628, TH-0949, S-0893, TH-1378, S-0978, TH-1499, S-1095, TH-1773, S-1094, TH-1772, S-1097, TH-1775, S-1091, TH-1769, S-1092, TH-1770, S-1098, TH-1776, S-1101, TH-1779, S-1099, TH-1777, S-1106, TH-1787, S-1100, TH-1778, S-1107, TH-1788, S-1104, TH-1784, S-1109, TH-1790, S-1102, TH-1780, S-1096, TH-1774]
topics: [threads, planning, orchestration, all]
paths: [design/conventions/strategic-agents.md, design/conventions/work-management.md]
date: 2026-12-30
status: active
absorbed_by: ""
asked_again: []
cited: [E-0047, S-1092, S-1095, S-1096, S-1098, S-1099, S-1100, S-1102, S-1104, S-1105, S-1109, S-1114, T-4797]
---

# D-0821 When the operator finalizes a draft while its plan's thread is unanswered, the story's agent takes the finalized scope as the choice, builds what it says, and records that in its Decisions

A planner or the orchestrator asks the operator to choose on a thread, and the story is drafted with the recommended choice written in. The operator then finalizes the draft or moves it to ready, and writes nothing on the thread. The story's agent does not ask again. It builds the finalized scope and says why in its narrative's Decisions.

S-1081 is the latest case. TH-1709 asked whether to close a gap in the code or only correct the documents. From its Decisions (`wip/archive/agents/S-1081.md`):

> TH-1709 has no written answer. alex finalized S-1081 with its full scope and moved it to ready on 2026-12-30, which is taken as choosing to close the gap.

The orchestrator resolved TH-1709 on the same reading, and added the way back: "To correct only the documents instead, say so on S-1081."

Earlier stories did the same, each from its own Decisions:

- S-0387: "The operator finalized S-0387 after TH-0447's recommendation to approve the full plan, so the full plan is built".
- S-0395 took one question as answered because "the operator finalized S-0395 with that criterion". It also asked for a confirmation on a thread of its own, TH-0501, which then held its acceptance and closed with no answer.
- S-0458: "TH-0553 had no answer, and its question 2 said silence keeps the planner's recommendation; the operator finalized the story with it written in."
- S-0564: "The operator finalized S-0564 without answering question 1 on TH-0845", so its agent went with the recommendation, which the story's Notes allowed.
- S-0628 built remedy A, since "The operator finalized S-0628 with A's tasks", while TH-0949 still awaited the operator.
- S-0893 and S-0978 built on a recommendation still pending on TH-1378 and TH-1499.
- S-1095: "TH-1773 has no written answer, but alex finalized S-1095 with the recommended solution in its Notes and tasks and moved it to ready on 2026-12-30." The answer came all the same: the operator confirmed the recommendation on TH-1773 at 2026-12-30T13:15:48Z, two minutes after the story started. The agent still committed ADR-0418 as `proposed` four minutes later, and accepted it in its next task.
- S-1094 read the finalized draft "as agreement with the plan" while it took TH-1772 as unanswered. The operator had confirmed the recommendation there at 2026-12-30T13:15:09Z, a minute after the story started, and the agent corrected its Decisions later.
- S-1097 built the solution TH-1775 recommended while the thread was open: "the operator moved the story to ready after the recommendation, with the plan in its Notes, and the change is easy to undo on the branch." It left the thread for the operator to settle before review. They confirmed it at 2026-12-30T14:37:53Z, 49 minutes after the story started.
- S-1091: "The operator finalized S-1091's draft and moved it to ready after TH-1769 asked them to do so once they agreed with the plan, so the plan and its assumptions are taken as agreed". They confirmed the recommendation on TH-1769 at 2026-12-30T13:14:39Z, a minute after the story started, and the agent wrote ADR-0417 `accepted` on that.
- S-1092: "alex moved S-1092 to ready at 2026-12-30T13:13:33Z, after the plan and the orchestrator's recommendation were on the thread, with the solution in its Notes and tasks. As D-0821 says, that is taken as the choice: the plan is built as written." It built all eight tasks and kept ADR-0422 `proposed`. The operator confirmed the recommendation on TH-1770 at 2026-12-31T04:25:57Z, 15 hours after the move, and the agent then accepted the ADR, closed out again, and moved the story to review.
- S-1098: "alex finalized S-1098 with the recommended solution in its Notes and tasks and moved it to ready on 2026-12-30. That is taken as choosing it (D-0821)." It built the solution and kept ADR-0421 `proposed`. The operator confirmed the recommendation on TH-1776 at 2026-12-31T04:35:38Z, over 13 hours after the story started, and the agent then accepted the ADR.
- S-1101 built the solution TH-1779 recommended "before the operator confirmed it: it is on this branch alone and can be undone, and the move to review stays held until the thread is settled." alex had finalized the draft on 2026-12-30. They confirmed the recommendation on TH-1779 at 2026-12-31T04:29:13Z, over 11 hours after the story started, and the agent moved it to review two minutes later.
- S-1099: "TH-1777 has no written answer. alex moved S-1099 to ready at 2026-12-30T14:56:13Z, after the plan and the orchestrator's recommendation were on the thread, with the solution in its Notes and tasks. As D-0821 says, that is taken as the choice, and the plan is built as written." The operator confirmed the recommendation on TH-1777 at 2026-12-31T04:33:55Z, under four minutes after the story started, so its agent recorded ADR-0424 `accepted` from the start.
- S-1100: "alex finalized the draft at 2026-12-30T14:55:50Z with the solution written in its tasks and moved it to ready, which is taken as the choice (D-0821)." It built the solution, with the two points the orchestrator had added in its recommendation, since "neither goes against the finalized tasks", and kept ADR-0420 `proposed`. The operator confirmed the recommendation on TH-1778 at 2026-12-31T04:39:02Z, and the agent then accepted the ADR.
- S-1104: "alex moved S-1104 to ready at 2026-12-31T04:40:55Z, after the plan and the orchestrator's recommendation were on the thread, with the solution in its Notes and tasks. As D-0821 says, that is taken as the choice: the plan is built as written, on this branch alone, and the ADR stays `proposed` until the thread is answered." The operator confirmed the recommendation on TH-1784 at 2026-12-31T08:15:45Z, 15 minutes after the agent started, and the agent then accepted ADR-0426.
- S-1102: "alex moved S-1102 to ready at 2026-12-30T14:56:19Z, after the plan and the orchestrator's recommendation were on TH-1780. As D-0821 says, that is taken as the choice: the plan is built as written, and the ADR stays proposed until the thread is answered." It built all six tasks. The operator confirmed the recommendation on TH-1780 at 2026-12-31T13:17:23Z, almost two hours after the story started, and the agent then accepted ADR-0428.
- S-1096: "The work follows the recommendations on TH-1774 while it awaits the operator, since the operator finalized the story after they were given and the tasks hold them under any answer". alex had moved it to ready at 2026-12-30T13:16:13Z. It built all eleven tasks and kept ADR-0429 `proposed`. The operator confirmed the recommendation on TH-1774 at 2026-12-31T17:59:05Z, over four hours after the story started, and the agent then accepted the ADR.

This has limits:

- It settles only what the finalized criteria, tasks, or Notes state. S-0628's cost of delay input, which no scope states, stayed with the operator.
- It does not hold for a task that itself waits for the answer. T-4769 of S-1106 said "Build it only once the solution is confirmed on the plan's thread." alex finalized the draft and moved it to ready on 2026-12-31 with TH-1787 unanswered. The agent did not take that as the choice: "The operator moved the story to ready but did not confirm the solution on the thread, and the task requires that confirmation" (`wip/archive/agents/S-1106.md`, Decisions). The story was blocked as awaiting the operator from 05:14:48Z until alex confirmed at 06:23:51Z, 69 minutes later. S-1109's agent did the same with T-4776. alex finalized that draft and moved it to ready at 2026-12-31T04:42:56Z with TH-1790 unanswered: "That is not taken as confirming the solution, because T-4776 itself says to build only once the solution is confirmed on the plan's thread" (`wip/archive/agents/S-1109.md`, Decisions). The story was blocked from 08:52:52Z until alex confirmed at 10:30:18Z, 97 minutes later. T-4771 and T-4783 carry the same sentence. The confirmation need not be the operator's: the orchestrator approved the plan of S-1107 on TH-1788 at 2026-12-30T15:28:54Z, citing ADR-0061 and ADR-0318, so its agent built T-4771 without a wait. The agent of T-4783 waits while its plan's thread has no answer. So a planner who writes that sentence into a task makes the story hold its lane until the thread is answered, even once the operator has finalized it.
- An ADR whose decision the thread asks for stays `proposed` until the thread is answered, as S-0893 and S-0978 kept theirs (D-0430). The confirmation may follow the finalizing by minutes, as it did for S-1095 and S-1094, so the agent reads the thread again before it leaves the ADR `proposed`.
- The agent does not reply on a thread that holds another's pending recommendation (D-0743).
- An open thread on the story still holds its move to review ([ADR-0410](../adrs/0410-a-story-s-move-to-review-refuses-while-a-thread-on-it-is-open-or-answered-and.md)), so the thread is resolved with this reason by whoever may resolve it. S-1081's agent did so on TH-1724, and the orchestrator on TH-1378 and TH-1709.

Sources: the Decisions of the narratives of S-1081, S-0387, S-0395, S-0458, S-0564, S-0628, S-0893, S-0978, S-1095, S-1094, S-1097, S-1091, S-1092, S-1098, S-1101, S-1099, S-1106, S-1100, S-1107, S-1104, S-1109, S-1102, and S-1096 (`wip/archive/agents/<story>.md`); TH-1709, TH-1724, TH-0501, TH-0553, TH-0845, TH-0949, TH-1378, TH-1499, TH-1773, TH-1772, TH-1775, TH-1769, TH-1770, TH-1776, TH-1779, TH-1777, TH-1787, TH-1778, TH-1788, TH-1784, TH-1790, TH-1780, and TH-1774.
