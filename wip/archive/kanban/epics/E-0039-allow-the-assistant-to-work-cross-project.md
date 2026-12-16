---
id: E-0039
type: epic
nature: feature
title: Allow the assistant to work cross-project
status: done
owner: alex
created: 2026-12-16T09:27:46Z
updated: 2026-12-16T11:22:01Z
transitions:
  - to: ready
    at: 2026-12-16T09:42:44Z
    by: orchestrator
  - to: in-progress
    at: 2026-12-16T09:42:52Z
    by: agent-S-0972
  - to: review
    at: 2026-12-16T11:19:59Z
    by: agent-S-0974
  - to: done
    at: 2026-12-16T11:22:01Z
    by: orchestrator
tags: [dashboard, cli]
touches: [flai/cmd, flaiover/src]
usage:
  source: sum
  seconds: 9343
  priced_by: harness
  turns:
    - day: 2026-12-16
      ceremony: 1
      test_runs: 20
      work: 128
  models:
    - model: claude-opus-5-5
      input: 56548
      output: 236007
      cache_read: 36511481
      cache_write: 2024822
      cost: 28.4248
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
      seconds: 582
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 112
          output: 874
          cache_read: 4354066
          cache_write: 745658
          cost: 1.8175
        - model: claude-sonnet-5-5
          input: 32
          output: 185
          cache_read: 442235
          cache_write: 171683
          cost: 0.5151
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
- 2026-12-16T11:19:59Z: moved to review: follows S-0974, which moved to review
- 2026-12-16T11:22:01Z: moved to done: follows S-0974, which moved to done
