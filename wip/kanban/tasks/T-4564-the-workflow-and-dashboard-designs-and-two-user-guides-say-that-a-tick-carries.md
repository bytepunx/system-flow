---
id: T-4564
type: task
nature: improvement
title: The workflow and dashboard designs and two user guides say that a tick carries evidence
status: done
parent: S-1064
owner: alex
created: 2026-12-28T19:58:56Z
updated: 2026-12-28T22:07:43Z
transitions:
  - to: ready
    at: 2026-12-28T22:04:13Z
    by: system-flow
  - to: in-progress
    at: 2026-12-28T22:04:13Z
    by: system-flow
  - to: done
    at: 2026-12-28T22:07:43Z
    by: agent-S-1064
stream: S-1064
tags: [cli, dashboard]
touches: [design/system/workflow.md, design/system/flaiover-dashboard.md, docs/users/conventions.md, docs/users/flaiover.md]
after: [T-4529, T-4531, T-4532, T-4560, T-4562]
usage:
  source: log
  seconds: 210
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 82
      output: 9210
      cache_read: 1631455
      cache_write: 73177
      cost: 0.9198
---
# T-4564 The workflow and dashboard designs and two user guides say that a tick carries evidence

## Work

The documents besides those T-4533 changes that state a rule this story replaces. It waits for the tasks whose behaviour it describes. It shares no path with T-4533, so the two run together.

- `design/system/workflow.md`: in § Definition of done (story), a tick carries evidence. In § Transitions and who makes them, the row for in-progress to review adds the refusal of evidence that no longer holds.
- `design/system/flaiover-dashboard.md`: the review page shows each ticked criterion's evidence.
- `docs/users/conventions.md`: the paragraph on what a story needs to go to review.
- `docs/users/flaiover.md` § Reviewing a story: the evidence under each ticked criterion.

Write each change as a sentence or bullet of its own, since S-1062, S-1063, S-1066, S-1067, and S-1069 change some of these files too.

## Done when

- None of the four documents still says that a tick needs only the agent's word.
- They describe the behaviour in the present tense, with no forward reference to unstarted stories.
- `flai check --strict` and the markdown lint pass.

## Notes

Drafted by planner-S-1064. Reworded for the split approved on TH-1666: T-4568 on S-1069 takes the verifier's part.
