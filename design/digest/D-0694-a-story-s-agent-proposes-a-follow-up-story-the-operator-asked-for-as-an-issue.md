---
id: D-0694
title: "A story's agent proposes a follow-up story the operator asked for as an issue, not under the narrative's Open questions, since an open question refuses the move to review; the review page lists the issue for the operator to make a story at acceptance"
kind: decision
sources: [S-0813, TH-1336, I-0429]
topics: [workflow, review, conventions]
paths: [design/system/workflow.md, design/issues]
date: 2026-11-29
status: active
absorbed_by: ""
asked_again: []
cited: [S-0905]
---

# D-0694 A story's agent proposes a follow-up story the operator asked for as an issue, not under the narrative's Open questions, since an open question refuses the move to review; the review page lists the issue for the operator to make a story at acceptance

On TH-1336 the operator answered S-0813 "keep it exact", and asked for a follow-up story for a path condition on `verify`. The orchestrator's note on the thread said to propose that story in the narrative's `## Open questions`. S-0813's agent filed it as an issue instead. Its narrative's Decisions (`wip/archive/agents/S-0813.md`):

> The follow-up story the operator asked for is proposed as I-0429 rather than as a narrative open question, which would hold the move to review; the review page lists it for the operator to make a story at acceptance. Recorded in S-0813's Notes, with criterion 4's reading.

The move from in-progress to review needs "no open question in the narrative" (`design/system/workflow.md` § Transitions and who makes them, rule `no-open-question`). A story's agent cannot create a story. So it records the follow-up with `flai issue new` and names the issue in the story's Notes. The operator makes the story from the issue when they accept, as S-0813's Next steps asked for I-0424 and I-0429.

Source: S-0813, TH-1336, I-0429.
