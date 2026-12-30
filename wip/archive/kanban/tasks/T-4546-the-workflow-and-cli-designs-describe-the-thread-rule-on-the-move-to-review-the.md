---
id: T-4546
type: task
nature: remediation
title: The workflow and CLI designs describe the thread rule on the move to review, the awaiting status, and when the send-back thread resolves
status: done
parent: S-1067
owner: alex
created: 2026-12-24T17:24:40Z
updated: 2026-12-30T00:57:05Z
transitions:
  - to: ready
    at: 2026-12-30T00:32:15Z
    by: agent-S-1067
  - to: in-progress
    at: 2026-12-30T00:32:15Z
    by: agent-S-1067
  - to: done
    at: 2026-12-30T00:57:05Z
    by: agent-S-1067
stream: S-1067
tags: [cli]
touches: [design/system/workflow.md, design/system/flai-cli.md]
after: [T-4545, T-4542, T-4543, T-4571, T-4574]
usage:
  source: log
  seconds: 1490
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 252
      output: 37033
      cache_read: 7812225
      cache_write: 326176
      cost: 4.0399
---
# T-4546 The workflow and CLI designs describe the thread rule on the move to review, the awaiting status, and when the send-back thread resolves

## Work

Criterion 6. It waits for T-4545, T-4542, and T-4543, so that it describes what they built.

- `design/system/workflow.md` § Definition of done and § Transitions and who makes them: the thread rule on the move to review, and that a story whose thread awaits the operator stays in progress, blocked as awaiting the operator. § The validating lane: that the send-back thread resolves at the move back to review.
- `design/system/flai-cli.md`: the rule's vocabulary entry, the awaiting block, and the send-back thread's resolve.

## Done when

- Both designs describe the behaviour in the present tense, with no forward reference to unstarted stories.
- `flai check --strict` and the markdown lint pass on them.

## Notes

Drafted by planner-E-0045.
