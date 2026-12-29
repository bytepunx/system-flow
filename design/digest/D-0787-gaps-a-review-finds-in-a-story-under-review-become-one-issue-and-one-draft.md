---
id: D-0787
title: Gaps a review finds in a story under review become one issue and one draft story each, at the operator's word, rather than more work on that story
kind: answer
sources: [TH-1615, TH-1606, S-1030, TH-1653, TH-1675, S-1056]
topics: [review, acceptance, planning, workflow]
paths: [wip/kanban/stories]
date: 2026-12-24
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0787 Gaps a review finds in a story under review become one issue and one draft story each, at the operator's word, rather than more work on that story

The orchestrator kept S-1030 in review on TH-1606 with three blocking findings: the E-0043 inventory missed rows, the operators guide's shell list used "Gap until S-nnnn" forward references, and `design/system/flai-cli.md` described unbuilt code as built. It asked S-1030's agent to fix them in S-1030.

The operator, alex, sent S-1030 back by hand instead (TH-1615) with this reason:

```text
Take the gaps identified in the story's thread 1606 and create stories for each of them
```

S-1030's agent read each gap as one of the three findings. For each it filed an issue on the story branch and made a draft story in E-0043 from that issue: I-0524 became S-1058, I-0525 became S-1059, and I-0526 became S-1060. It left S-1030's own files as they were. From its Decisions (`wip/archive/agents/S-1030.md`): "The operator's instruction overrides the orchestrator's request on TH-1606 to fix them here." The orchestrator then resolved TH-1606, since nothing there held S-1030 any longer, and the operator accepted S-1030.

So when the operator answers a reviewer's findings by asking for stories, the story's agent makes one issue and one draft story per finding, in the story's epic. It changes nothing more in the story under review. The drafts wait for the operator to finalise them. The reviewer's findings then no longer block the story.

It went the same way on S-1056. The orchestrator asked the operator on TH-1653 to tick two waived criteria, and named two defects its review had found. The operator, alex, answered at 2026-12-28T23:32:15Z:

```text
write the stor(y|ies) for the remediations
```

He also sent S-1056 back to in-progress by hand (TH-1675): "We should write remediation stories for the defects found". S-1056's agent made a draft story from each issue it had recorded, S-1071 to S-1075. Two of them, S-1071 and S-1072, build the parts of criteria 2 and 3 the operator had waived. The orchestrator then asked it for one more, for the two defects of the review that no issue held yet. The story's agent writes these stories, since the orchestrator's role cannot create one.

S-1056's agent fixed those two defects in S-1056 instead of drafting a story. From its Decisions (`wip/archive/agents/S-1056.md`):

```text
TH-1653's two defects (the wrong second button while the MCP server is down, and the stale Automatic restart paragraph) are fixed in S-1056, not drafted as a story: both are in S-1056's own diff, and the story was back in progress.
```

The orchestrator read the fix, told the operator that these two have no story of their own, and resolved TH-1653. S-1056 was then accepted. So a finding that is a defect in the story's own diff may be fixed there once the story is back in progress. The rest still become an issue and a draft story each.

So before it moves the story back to review, the agent checks that every finding on the thread, the reviewer's as well as its own, has an issue and a draft story, or a fix on the story's branch, and replies with their IDs or the commit. A thread left open for a missing one holds the acceptance.

Sources: TH-1615, TH-1606, TH-1653, TH-1675, and the Decisions of `wip/archive/agents/S-1030.md` and `wip/archive/agents/S-1056.md`.
