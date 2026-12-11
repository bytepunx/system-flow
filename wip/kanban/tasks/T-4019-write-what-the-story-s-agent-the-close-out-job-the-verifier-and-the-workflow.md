---
id: T-4019
type: task
nature: research
title: Write what the story's agent, the close-out job, the verifier, and the workflow file's runs and verify do today
status: in-progress
parent: S-0951
owner: alex
created: 2026-12-11T19:14:53Z
updated: 2026-12-11T19:57:17Z
transitions:
  - to: ready
    at: 2026-12-11T19:57:17Z
    by: agent-S-0951
  - to: in-progress
    at: 2026-12-11T19:57:17Z
    by: agent-S-0951
stream: S-0951
tags: [cli]
touches: [design/system/workflow-agents.md, design/system/README.md]
---
# T-4019 Write what the story's agent, the close-out job, the verifier, and the workflow file's runs and verify do today

## Work

Start `design/system/workflow-agents.md` with front matter and a Today section: what the story's agent does from start to review, what the close-out job runs and on what (`flai/internal/closeout`, `flai/internal/serve/verifyjob.go`, ADR-0229, ADR-0110), what the verifier sub-agent reviews (ADR-0059), and what the workflow file's states' `runs` and transitions' `verify` name and run (`flai/internal/workflow`, `flai/internal/serve/statejob.go`, ADR-0301, ADR-0312), with the code and ADRs each rests on. Hand the wide reading to the explorer. List the document in `design/system/README.md`. First layer: the designs build on it.

## Done when

The Today section answers the story's first criterion with paths and ADRs, and the markdown tier passes under `flai test` on the two files.

## Notes
