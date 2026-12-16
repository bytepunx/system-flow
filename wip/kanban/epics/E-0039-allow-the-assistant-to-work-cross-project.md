---
id: E-0039
type: epic
nature: feature
title: Allow the assistant to work cross-project
status: in-progress
owner: alex
created: 2026-12-16T09:27:46Z
updated: 2026-12-16T09:42:52Z
transitions:
  - to: ready
    at: 2026-12-16T09:42:44Z
    by: orchestrator
  - to: in-progress
    at: 2026-12-16T09:42:52Z
    by: agent-S-0972
tags: [dashboard, cli]
touches: [flai/cmd, flaiover/src]
usage:
  source: sum
  seconds: 6447
  estimated: true
  priced_by: estimate
  turns:
    - day: 2026-12-16
      ceremony: 1
      test_runs: 15
      work: 96
  models:
    - model: claude-opus-5-5
      input: 42796
      output: 143534
      cache_read: 25245590
      cache_write: 1833459
      cost: 19.5636
  strategic:
    - kind: planner
      seconds: 841
      estimated: true
      models:
        - model: claude-haiku-5-5
          input: 166
          output: 60571
          cache_read: 11690259
          cache_write: 239432
          cost: 0.7658
        - model: claude-opus-5-5
          input: 98
          output: 47438
          cache_read: 10973078
          cache_write: 305294
          cost: 5.5861
    - kind: orchestrator
      seconds: 387
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 80
          output: 579
          cache_read: 3299235
          cache_write: 565644
          cost: 1.377
        - model: claude-sonnet-5-5
          input: 22
          output: 129
          cache_read: 315568
          cache_write: 117392
          cost: 0.3633
cost_of_delay:
  inputs:
    penalty_per_week: 400
    by: alex
    at: 2026-12-16T09:27:46Z
---
# E-0039 Allow the assistant to work cross-project

## Outcome

The assistant should include permission settings that allow it to execute command line commands, import repositories as flai projects, and publish to git repos the operator has access to.

## Stories
- S-0972 Let the assistant run command-line commands that change files while its run_commands permission is on
- S-0973 Let the assistant import a repository as a flai project while its import_projects permission is on
- S-0974 Let the assistant publish to git repositories the operator can push to while its publish_repos permission is on

## Notes
- 2026-12-16T09:42:44Z: moved to ready: follows S-0972, which moved to ready
- 2026-12-16T09:42:52Z: moved to in-progress: follows S-0972, which moved to in-progress
