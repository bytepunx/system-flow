---
id: T-4569
type: task
nature: improvement
title: The strategic agents, conventions, and workflow designs say that failure paths are tested, planned, and reviewed
status: done
parent: S-1065
owner: alex
created: 2026-12-28T20:06:09Z
updated: 2026-12-29T02:19:45Z
transitions:
  - to: ready
    at: 2026-12-29T02:05:59Z
    by: agent-S-1065
  - to: in-progress
    at: 2026-12-29T02:06:00Z
    by: agent-S-1065
  - to: done
    at: 2026-12-29T02:19:45Z
    by: agent-S-1065
stream: S-1065
tags: [conventions]
touches: [design/system/strategic-agents.md, design/system/conventions.md, design/system/workflow.md]
usage:
  source: log
  seconds: 825
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 254
      output: 3151
      cache_read: 1358685
      cache_write: 57997
      cost: 0.7998
---
# T-4569 The strategic agents, conventions, and workflow designs say that failure paths are tested, planned, and reviewed

## Work

The design behind criteria 1, 2, and 3. Three design documents describe the rules this story changes, and `documentation.md` has them change with the rules. It waits for nothing: the story's criteria give the rules' words, and it shares no path with the other tasks.

- `design/system/strategic-agents.md` § What it is told, under the planner: a task that changes behaviour names the failure cases its tests cover beside the success case. Say it once below the table, not in each row.
- The same document, § Accepting a story (S-0221): the verifier's match of each criterion to its files includes the tests of its failure paths. The orchestrator reports a missing one as a finding against that criterion.
- `design/system/conventions.md` § Baseline topics: the `code-quality.md` row says that tests cover failure paths as well as the success path.
- `design/system/workflow.md` § Definition of done (story): the agent ticks a criterion once its tests cover its failure paths too.

Write each as a sentence of its own, and link to `code-quality.md` for the list of failure paths rather than repeat it. S-1061, S-1062, S-1063, S-1064, S-1067, and S-1069 change some of these documents too.

## Done when

- The three documents agree with the conventions as T-4534, T-4535, and T-4536 change them.
- `flai check --strict` and the markdown lint pass on them.

## Notes

Drafted by planner-S-1065. It changes no behaviour, so it names no test cases.
