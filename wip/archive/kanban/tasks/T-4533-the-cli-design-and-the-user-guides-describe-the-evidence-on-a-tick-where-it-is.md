---
id: T-4533
type: task
nature: improvement
title: The CLI design and the user guides describe the evidence on a tick, where it is kept, and the move's new refusal
status: done
parent: S-1064
owner: alex
created: 2026-12-24T17:21:45Z
updated: 2026-12-28T22:07:33Z
transitions:
  - to: ready
    at: 2026-12-28T22:04:12Z
    by: system-flow
  - to: in-progress
    at: 2026-12-28T22:04:13Z
    by: system-flow
  - to: done
    at: 2026-12-28T22:07:33Z
    by: agent-S-1064
stream: S-1064
tags: [cli]
touches: [design/system/flai-cli.md, docs/users/flai.md, docs/users/flai-reference.md]
after: [T-4530, T-4531, T-4532, T-4560, T-4561, T-4562]
usage:
  source: log
  seconds: 200
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 103
      output: 11690
      cache_read: 2070803
      cache_write: 92883
      cost: 1.1675
---
# T-4533 The CLI design and the user guides describe the evidence on a tick, where it is kept, and the move's new refusal

## Work

Criterion 5. It waits for T-4530, T-4531, T-4532, and T-4560 to T-4562, so that it describes what they built.

- `design/system/flai-cli.md`: the evidence a tick takes, the front-matter block, and the move to review's refusal of stale evidence.
- `docs/users/flai.md`: `flai criteria tick`'s new flags and `flai criteria list`'s output.
- `docs/users/flai-reference.md`: regenerate it with `make flai-reference`, since it follows the command's help.

## Done when

- The documents describe the behaviour in the present tense, with no forward reference to unstarted stories.
- `flai check --strict` and the markdown lint pass. `TestReferenceIsCurrent` passes.

## Notes

Drafted by planner-E-0045. planner-S-1064 changed the criterion's number and the tasks it waits for, for the split approved on TH-1666.
