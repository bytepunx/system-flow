---
id: T-4293
type: task
nature: feature
title: workflow.md and flai-cli.md describe the validating lane's pass as built, and an ADR records what the build decided beyond ADR-0394
status: done
parent: S-1012
owner: alex
created: 2026-12-18T00:20:34Z
updated: 2026-12-19T01:19:46Z
transitions:
  - to: ready
    at: 2026-12-19T00:43:10Z
    by: agent-S-1012
  - to: in-progress
    at: 2026-12-19T00:43:12Z
    by: agent-S-1012
  - to: done
    at: 2026-12-19T01:19:46Z
    by: agent-S-1012
stream: S-1012
tags: [cli]
touches: [design/system/workflow.md, design/system/flai-cli.md, design/adrs/README.md, design/adrs/0397-flai-serve-lands-a-story-from-the-validating-lane-with-flai-accept-lane-on-its.md]
after: [T-4289, T-4291, T-4307]
usage:
  source: log
  seconds: 2194
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 283
      output: 49059
      cache_read: 8652252
      cache_write: 708437
      cost: 6.4801
---
# T-4293 workflow.md and flai-cli.md describe the validating lane's pass as built, and an ADR records what the build decided beyond ADR-0394

## Work

- In `design/system/workflow.md`, under S-1008's `### The validating lane (E-0041)` in § Transitions and who makes them, add a subsection `#### How flai serve runs the lane`. S-1008's section is a table of ADR-0394's choices, with no subsection. Describe the pass as built:
  - approvals and their order;
  - the pull within the limit, the preflight, and the held pull;
  - the approver who lands it;
  - the state job's landing;
  - each failure, where it goes, and the room it frees;
  - which moves of main restart the job and which do not;
  - what a project with no lane keeps.
- Leave the map of which story builds what to the ADR. Change no other section: S-1008 wrote the lane's section, and S-1011 writes its paragraph in § What waits on an acceptance (S-0296).
- In `design/system/flai-cli.md`, add `### The validating lane pass` after § The merge queue pass. Give the functions, the `flai accept --lane` option the landing runs, approvals through the merge queue's enqueue, the journal's `lane.*` entries, and the merge queue holding off for a project with the lane. S-1010 wrote only the **The request.** item in § The close-out job.
- ADR-0394 decides the lane's behaviour. When the build decides something it leaves open, write an ADR refining ADR-0394 and ADR-0176 with `flai adr new`, and accept it: the `--lane` option in place of `--batch`, or an approval refused while the pull is held. Its file is the one `design/adrs` touch the story keeps. When nothing is left open, write none, and say so in the narrative's `## Decisions`.
- Describe each behaviour in its own sentence, in the present tense, naming no story in backlog or ready (`docs.unstarted-story`).

This task waits for T-4289, T-4291, and T-4307, the last tasks that change the behaviour it describes.

## Done when

- `flai test` on the two documents passes the markdown lint.
- `flai check --strict` reports nothing on them.

## Notes
