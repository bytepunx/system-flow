---
id: T-4528
type: task
nature: improvement
title: A story keeps the evidence for each ticked criterion in a front-matter block beside its waivers
status: backlog
parent: S-1064
owner: alex
created: 2026-12-24T17:21:17Z
updated: 2026-12-24T17:21:17Z
transitions: []
stream: S-1064
tags: [cli]
touches: [flai/internal/workitem/evidence.go, flai/internal/workitem/evidence_test.go, flai/internal/workitem/item.go, flai/internal/itemedit/criteria.go, flai/internal/itemedit/criteria_test.go, design/system/work-hierarchy.md]
after: [T-4527]
---
# T-4528 A story keeps the evidence for each ticked criterion in a front-matter block beside its waivers

## Work

Criterion 1, the record. It waits for T-4527, whose ADR fixes the block's shape.

- Add an evidence block to a story's front matter in a new `flai/internal/workitem/evidence.go`, kept as `waivers` is (`waivers.go`, `item.go`). Each entry holds the criterion's number, the commit, the files that meet it, the test or check that shows it, who ticked it, and when.
- In `itemedit.Tick` (`flai/internal/itemedit/criteria.go`), take that evidence for an agent's tick and refuse a tick without it, saying what to give. An operator's tick takes none. An untick removes the criterion's entry.
- Describe the block in `design/system/work-hierarchy.md` § Front matter schema.

## Done when

- Tests cover the success path: a tick with evidence is kept, and an untick drops it. They also cover the failure paths:
  - an agent's tick without evidence is refused, saying what to give
  - evidence with no commit or no file is refused
  - the operator's tick without evidence is kept
  - a block an older flai does not know is kept as it is
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0045.
