---
id: T-4662
type: task
nature: improvement
title: Time the story's own close-out by step and record it in the narrative beside the figures in the Goal
status: done
parent: S-1085
owner: alex
created: 2026-12-30T03:09:39Z
updated: 2026-12-30T05:05:44Z
transitions:
  - to: ready
    at: 2026-12-30T04:58:18Z
    by: agent-S-1085
  - to: in-progress
    at: 2026-12-30T04:58:19Z
    by: agent-S-1085
  - to: done
    at: 2026-12-30T05:05:44Z
    by: agent-S-1085
stream: S-1085
tags: [cli]
touches: [wip/agents/S-1085.md]
after: [T-4659, T-4660, T-4661]
usage:
  source: log
  seconds: 445
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 147
      output: 6500
      cache_read: 982290
      cache_write: 48748
      cost: 0.716
---
# T-4662 Time the story's own close-out by step and record it in the narrative beside the figures in the Goal

## Work

It waits for every other task, since it times the close-out of the finished branch.

- Ask `flai serve` for the story's close-out with the MCP tool `verify` and hold `wait_for_events` until it has ended.
- Read the report with `flai verify S-1085 --last --json`. Record in the narrative's `## Decisions`, with `flai stream state`, each step with its state and duration, the close-out's whole duration, and the host's load at the time.
- Put beside it the figures in the Goal, and those of the scoped tier in `.flai-cache/verify`: 15.5 to 18.7 minutes over S-1078's seven runs, and 13.4 to 14.5 minutes over S-1067's first three.
- Say which packages `go-test` ran out of how many, since a story that changes `flai/cmd` alone runs far fewer than one that changes a package most others import.
- This story changes no file under `flaiover/`, so its close-out does not show `go-test` beside `flaiover`. Say so. A later story's report shows it.

Commit nothing for this: the narrative is in the main checkout, so the close-out stays the passing run at the branch's head.

## Done when

- The narrative holds the close-out's duration by step, read from the report of a run that passed at the branch's head, beside the earlier figures.
- That report lists `go-test` as passed, and neither `integration-changed`, `integration`, nor `smoke` among its steps.
- A close-out that stops is fixed and run again, and the narrative gives the passing run's figures, not the stopped one's.

## Notes
