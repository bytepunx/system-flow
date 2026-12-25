---
id: T-4509
type: task
nature: remediation
title: ADR-0402 carries topics so that the packs of the stories it bears on select it
status: done
parent: S-1060
owner: alex
created: 2026-12-24T04:31:43Z
updated: 2026-12-25T06:29:46Z
transitions:
  - to: ready
    at: 2026-12-25T06:26:27Z
    by: agent-S-1060
  - to: in-progress
    at: 2026-12-25T06:26:27Z
    by: agent-S-1060
  - to: done
    at: 2026-12-25T06:29:46Z
    by: agent-S-1060
stream: S-1060
tags: [cli]
touches: [design/adrs/0402-a-step-the-operator-is-told-to-take-is-an-action-the-dashboard-draws-as-a.md]
usage:
  source: log
  seconds: 199
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 6
      output: 957
      cache_read: 293486
      cache_write: 10051
      cost: 0.1583
  strategic:
    - kind: orchestrator
      seconds: 7
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 2
          output: 23
          cache_read: 111738
          cache_write: 3404
          cost: 0.0436
---
# T-4509 ADR-0402 carries topics so that the packs of the stories it bears on select it

## Work

ADR-0402 has no `topics`. Today a pack reaches it only by a link. Set its topics in the worktree:

```bash
flai adr topics 402 dashboard cli
```

`dashboard` is E-0043's topic and one of ADR-0385's, the ADR that ADR-0402 refines. `cli` is the tag of the E-0043 stories that build actions in flai, such as S-1031. Choose another set only if flai check refuses one of these, and say why in the narrative's `## Decisions`. `topics` is one of the two keys an accepted ADR may gain. Change nothing else in the file.

Waits for nothing: it changes another file from the subsection task, so the two run together.

## Done when

- ADR-0402's front matter has `topics`, and nothing else in the file changed.
- `flai check --strict` is clean.
- `flai prime --story S-1060` briefs ADR-0402 for its topics, not only for a link.

## Notes
