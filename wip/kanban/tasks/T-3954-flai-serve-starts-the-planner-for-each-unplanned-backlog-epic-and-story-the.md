---
id: T-3954
type: task
nature: remediation
title: flai serve starts the planner for each unplanned backlog epic and story the orchestrator may plan
status: done
parent: S-0940
owner: agent-S-0940
created: 2026-12-11T04:53:17Z
updated: 2026-12-11T05:05:08Z
transitions:
  - to: ready
    at: 2026-12-11T04:53:20Z
    by: agent-S-0940
  - to: in-progress
    at: 2026-12-11T04:53:20Z
    by: agent-S-0940
  - to: done
    at: 2026-12-11T05:05:08Z
    by: agent-S-0940
stream: S-0940
tags: []
touches: [flai/internal/serve/plancandidates.go, flai/internal/serve/plancandidates_test.go, flai/internal/serve/replan.go, flai/internal/serve/plan.go, flai/cmd/plan.go]
usage:
  source: log
  seconds: 708
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 1484
      output: 7041
      cache_read: 1119614
      cache_write: 59270
      cost: 0.8445
---
# T-3954 flai serve starts the planner for each unplanned backlog epic and story the orchestrator may plan

## Work

Nothing starts a planner when an unplanned item lands in the backlog: no trigger of the orchestrator's matches an item's creation or a draft's finalizing. Have the replanner queue the planner, at each look, for each epic and story `flai plan --candidates` lists as lacking a plan, while `plan` and `orchestrate` are on, the operator does not hold the orchestrator stopped, and the permission for its type is on. Move the candidates' judgement from `cmd` to `serve`, so both read it. Bound the runs: an epic unchanged since its planner ended is left out, as a story is; a replay of the forecasts is no change; a failed run leaves its item out for an hour, not until it changes.

## Done when

- [ ] A test shows a backlog epic and story planned with no event, and none planned with the permission or the action off
- [ ] Tests show each bound

## Notes
