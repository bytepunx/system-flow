---
id: D-0787
title: Gaps a review finds in a story under review become one issue and one draft story each, at the operator's word, rather than more work on that story
kind: answer
sources: [TH-1615, TH-1606, S-1030]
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

Sources: TH-1615, TH-1606, and the Decisions of `wip/archive/agents/S-1030.md`.
