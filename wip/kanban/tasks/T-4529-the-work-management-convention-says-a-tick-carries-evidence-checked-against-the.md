---
id: T-4529
type: task
nature: improvement
title: The work-management convention says a tick carries evidence, checked against the diff at the head
status: done
parent: S-1064
owner: alex
created: 2026-12-24T17:21:23Z
updated: 2026-12-28T20:30:39Z
transitions:
  - to: ready
    at: 2026-12-28T20:08:53Z
    by: system-flow
  - to: in-progress
    at: 2026-12-28T20:08:54Z
    by: system-flow
  - to: done
    at: 2026-12-28T20:30:39Z
    by: agent-S-1064
stream: S-1064
tags: [conventions, template]
touches: [design/conventions/work-management.md, template/root/design/conventions/work-management.md, template/CHANGELOG.md]
after: [T-4527]
usage:
  source: log
  seconds: 1305
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 26
      output: 151
      cache_read: 819982
      cache_write: 48473
      cost: 0.3587
---
# T-4529 The work-management convention says a tick carries evidence, checked against the diff at the head

## Work

Criterion 2. It waits for T-4527, whose ADR the text follows. It shares no path with T-4528.

- `design/conventions/work-management.md` § Rules, the tick bullet: a tick carries evidence, which is the commit, the changed files that meet the criterion, and the test or check that shows it. A sync makes earlier evidence stale. So after the close-out has passed, the agent checks each criterion against the diff at the head and records its evidence again in one call, before it moves the story.
- The bullet on a formula's instance: a step's criterion is ticked with the step's task.
- Write the same text in the template's copy, and add a line to `template/CHANGELOG.md`.
- Leave the verifier's review and the rule on a criterion met only in part to S-1069. Keep each change in its own bullet or sentence, since S-1062, S-1065, S-1067, and S-1069 also change this file.

## Done when

- The two copies say the same, and `flai check --strict` and the markdown lint pass on them.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0045. Reworded by planner-S-1064 for the split approved on TH-1666: T-4566 on S-1069 takes the rest of it.
