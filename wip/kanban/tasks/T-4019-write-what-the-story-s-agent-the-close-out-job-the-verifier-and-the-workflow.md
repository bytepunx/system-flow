---
id: T-4019
type: task
nature: research
title: Write what the story's agent, the close-out job, the verifier, and the workflow file's runs and verify do today
status: done
parent: S-0951
owner: alex
created: 2026-12-11T19:14:53Z
updated: 2026-12-11T20:00:23Z
transitions:
  - to: ready
    at: 2026-12-11T19:57:17Z
    by: agent-S-0951
  - to: in-progress
    at: 2026-12-11T19:57:17Z
    by: agent-S-0951
  - to: done
    at: 2026-12-11T20:00:23Z
    by: agent-S-0951
stream: S-0951
tags: [cli]
touches: [design/system/workflow-agents.md, design/system/README.md]
usage:
  source: log
  seconds: 186
  estimated: true
  priced_by: harness
  models:
    - model: claude-haiku-5-5
      input: 86
      output: 33124
      cache_read: 2288462
      cache_write: 231233
      cost: 0.0684
    - model: claude-opus-5-5
      input: 27
      output: 14666
      cache_read: 3047560
      cache_write: 134931
      cost: 1.9824
---
# T-4019 Write what the story's agent, the close-out job, the verifier, and the workflow file's runs and verify do today

## Work

Start `design/system/workflow-agents.md` with front matter and a Today section: what the story's agent does from start to review, what the close-out job runs and on what (`flai/internal/closeout`, `flai/internal/serve/verifyjob.go`, ADR-0229, ADR-0110), what the verifier sub-agent reviews (ADR-0059), and what the workflow file's states' `runs` and transitions' `verify` name and run (`flai/internal/workflow`, `flai/internal/serve/statejob.go`, ADR-0301, ADR-0312), with the code and ADRs each rests on. Hand the wide reading to the explorer. List the document in `design/system/README.md`. First layer: the designs build on it.

## Done when

The Today section answers the story's first criterion with paths and ADRs, and the markdown tier passes under `flai test` on the two files.

## Notes
