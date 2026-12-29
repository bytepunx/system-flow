---
id: T-4528
type: task
nature: improvement
title: A story keeps the evidence for each ticked criterion in a front-matter block beside its waivers
status: done
parent: S-1064
owner: alex
created: 2026-12-24T17:21:17Z
updated: 2026-12-28T20:31:10Z
transitions:
  - to: ready
    at: 2026-12-28T20:08:53Z
    by: system-flow
  - to: in-progress
    at: 2026-12-28T20:08:53Z
    by: system-flow
  - to: done
    at: 2026-12-28T20:31:10Z
    by: agent-S-1064
stream: S-1064
tags: [cli]
touches: [flai/internal/workitem/evidence.go, flai/internal/workitem/evidence_test.go, flai/internal/workitem/item.go, flai/internal/workitem/store.go, flai/internal/workitem/store_test.go, flai/internal/workitem/unknown.go, flai/internal/workitem/front-matter-fields.txt, flai/internal/workitem/fields_test.go, flai/internal/itemedit/criteria.go, flai/internal/itemedit/criteria_test.go, flai/internal/itemedit/itemedit.go, design/system/work-hierarchy.md, flai/cmd/criteria.go, flai/cmd/items.go, flai/internal/mcpserver/criteria.go]
after: [T-4527]
usage:
  source: log
  seconds: 1337
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 226
      output: 25543
      cache_read: 4524741
      cache_write: 202952
      cost: 2.5511
  strategic:
    - kind: orchestrator
      seconds: 20
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 1
          output: 4
          cache_read: 59612
          cache_write: 2005
          cost: 0.0676
---
# T-4528 A story keeps the evidence for each ticked criterion in a front-matter block beside its waivers

## Work

Criterion 1, the record. It waits for T-4527, whose ADR fixes the block's shape.

- Add an evidence block to a story's front matter in a new `flai/internal/workitem/evidence.go`, kept as `waivers` is (`waivers.go`, `item.go`). Each entry holds the criterion's words, the commit, the files that meet it, the test or check that shows it, who ticked it, and when. It is keyed on the words, not the number, so adding or removing another criterion does not move it.
- In `flai/internal/itemedit/criteria.go` and `itemedit.go`, take that evidence with an agent's tick and refuse a tick without it, saying what to give. An operator's tick takes none.
- A tick on a criterion already ticked replaces its evidence. The body is then unchanged, and the write must still be made.
- Unticking or rewording a criterion ends its entry, as `LiveWaivers` ends a waiver.
- Describe the block in `design/system/work-hierarchy.md` § Front matter schema.

## Done when

- Tests cover the success path: a tick with evidence is kept, a second tick replaces it, and an untick drops it. They also cover the failure paths:
  - an agent's tick without evidence is refused, saying what to give
  - evidence with no commit or no file is refused
  - the operator's tick without evidence is kept
  - rewording a ticked criterion drops its evidence, and adding a criterion above it does not
  - a block an older flai does not know is kept as it is
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0045. Reworded by planner-S-1064 to key an entry on the criterion's words, as approved on TH-1666.
