---
id: T-4515
type: task
nature: improvement
title: The workflow design, the CLI design, and the operators guide say the operator's reply on a review thread sends the story back to its agent
status: done
parent: S-1061
owner: alex
created: 2026-12-24T17:18:09Z
updated: 2026-12-28T21:29:22Z
transitions:
  - to: ready
    at: 2026-12-28T21:14:53Z
    by: agent-S-1061
  - to: in-progress
    at: 2026-12-28T21:14:53Z
    by: agent-S-1061
  - to: done
    at: 2026-12-28T21:29:22Z
    by: agent-S-1061
stream: S-1061
tags: [cli]
touches: [design/system/workflow.md, design/system/flai-cli.md, docs/operators/index.md]
after: [T-4513, T-4514]
usage:
  source: log
  seconds: 869
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 158
      output: 11438
      cache_read: 2069821
      cache_write: 125261
      cost: 1.3599
---
# T-4515 The workflow design, the CLI design, and the operators guide say the operator's reply on a review thread sends the story back to its agent

## Work

Criterion 6. It waits for T-4513 and T-4514, so that it describes what they built.

- `design/system/workflow.md` § Transitions and who makes them: a paragraph of its own on the thread send-back, its reason, and the agent's start.
- `design/system/flai-cli.md`: the new pass, under the send-back section.
- `docs/operators/index.md`: what happens when the operator replies on a thread on a story in review, and that a resolve sends nothing back.

## Done when

- The three documents describe the behaviour in the present tense, with no forward reference to unstarted stories.
- `flai check --strict` and the markdown lint pass on them.

## Notes

Drafted by planner-E-0045.
