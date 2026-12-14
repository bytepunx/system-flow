---
id: T-4088
type: task
nature: remediation
title: Record the decision in an ADR refining ADR-0365, and document the sweep and the story field
status: done
parent: S-0965
owner: alex
created: 2026-12-14T20:35:04Z
updated: 2026-12-14T23:22:04Z
transitions:
  - to: ready
    at: 2026-12-14T23:09:07Z
    by: agent-S-0965
  - to: in-progress
    at: 2026-12-14T23:09:07Z
    by: agent-S-0965
  - to: done
    at: 2026-12-14T23:22:04Z
    by: agent-S-0965
stream: S-0965
tags: [cli, docs]
touches: [design/adrs/README.md, design/system/flai-cli.md, docs/users/flai.md, docs/users/flai-reference.md, docs/operators/settings.md, design/adrs/0377-a-thread-flai-moves-to-system-flow-yaml-names-its-story-a-thread-on-a-story-s.md, flai/cmd/thread.go]
after: [T-4086, T-4087]
usage:
  source: log
  seconds: 777
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 52
      output: 18073
      cache_read: 3493507
      cache_write: 146992
      cost: 1.9187
---
# T-4088 Record the decision in an ADR refining ADR-0365, and document the sweep and the story field

## Work

Write down what T-4083, T-4086, and T-4087 built. It waits for both of the later two, so it describes what landed rather than the plan.

- Write a new ADR with `flai adr new`, refining ADR-0365 and ADR-0109. It covers four things: a thread flai moves to `system-flow.yaml` records its story; a narrative anchor names its story; `flai formula stop` resolves its tasks' threads; and `flai thread resolve --finished` sweeps, with `threads.archived` widened. `flai adr new` writes the ADR's file and its row in `design/adrs/README.md`; `flai task done` adds the file to the touches.
- `docs/users/flai.md`: say it in the sections `### Threads`, `### Cancelling`, and `### Archiving`, and under `## Accept and release` where it says what an acceptance resolves.
- `docs/users/flai-reference.md`: run `make flai-reference` for the new `--finished` flag.
- `design/system/flai-cli.md`: write the sweep and the `story` field into the section on threads under Commands.

## Done when

- The ADR is accepted, and the index lists it.
- The three documents say what the code does, in the present tense, with no forward reference to a story.
- `TestReferenceIsCurrent` passes, and `flai test` on the changed paths passes.

## Notes
