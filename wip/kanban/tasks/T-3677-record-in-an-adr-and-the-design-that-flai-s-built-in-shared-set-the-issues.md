---
id: T-3677
type: task
nature: improvement
title: Record in an ADR and the design that flai's built-in shared set, the issues folder and the ADR index, clears every overlap whatever claims.shared says
status: done
parent: S-0863
owner: alex
created: 2026-11-29T08:52:13Z
updated: 2026-11-29T08:58:29Z
transitions:
  - to: ready
    at: 2026-11-29T08:54:43Z
    by: agent-S-0863
  - to: in-progress
    at: 2026-11-29T08:54:43Z
    by: agent-S-0863
  - to: done
    at: 2026-11-29T08:58:29Z
    by: agent-S-0863
stream: S-0863
tags: [docs, design]
touches: [design/adrs/README.md, design/system/workflow.md, design/system/project-manifest.md, docs/operators/settings.md, docs/users/flai.md, design/adrs/0334-flai-adds-a-built-in-shared-set-the-design-folder-s-issues-folder-and-the-adr.md]
usage:
  source: log
  seconds: 220
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 66
      output: 464
      cache_read: 2668976
      cache_write: 79853
      cost: 1.0685
---
# T-3677 Record in an ADR and the design that flai's built-in shared set, the issues folder and the ADR index, clears every overlap whatever claims.shared says

## Work

Write a new ADR with `flai adr new` that refines ADR-0096. It decides that flai adds a built-in shared set to the manifest's `claims.shared` wherever it judges an overlap: the design folder's `issues` folder and the ADR index, `<design>/adrs/README.md`. Give the reason from I-0432: flai writes `summary.md` and the ADR index again at every rebase (ADR-0098, ADR-0228) and merges an issue file by its instances (ADR-0126), so an overlap there is never a real conflict. Say that the pull hold, `wip.overlap`, the grown-claim message, the ask about a held story (ADR-0134), and the acceptance notice read the set, and that the task-close notice leaves out issue files as it leaves out the generated files. Say that the set is not listed by `flai shared list` and cannot be removed. Say that the inbox's `message` change for a settled entry stays as ADR-0154 §2 has it.

Then bring the living design in line, each in its own paragraph or list item:

- `design/system/workflow.md` § Branches and collisions: the **Shared paths** item, and the task-close **Tell** step.
- `design/system/project-manifest.md`: the `claims.shared` item.
- `docs/operators/settings.md`: the `claims.shared` row.
- `docs/users/flai.md` § Shared paths.

This task waits for no other: the code tasks build on the decision it records.

## Done when

- The ADR is accepted and listed in `design/adrs/README.md`.
- The four documents describe the built-in set and link the ADR.
- `flai check --strict` and the markdown lint pass on the changed files.

## Notes
