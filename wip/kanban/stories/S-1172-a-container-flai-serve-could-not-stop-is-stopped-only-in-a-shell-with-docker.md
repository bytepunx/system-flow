---
id: S-1172
type: story
nature: improvement
title: A container flai serve could not stop is stopped only in a shell, with docker stop
status: backlog
owner: alex
created: 2027-01-02T08:59:32Z
updated: 2027-01-02T12:36:52Z
transitions: []
tags: [cli, dashboard]
topics: [docker, harness, dashboard]
touches: [flai/internal/serve/container_left.go, flai/internal/serve/container_left_test.go, flai/internal/serve/container.go, flai/internal/serve/container_test.go, flai/internal/serve/stop.go, flai/internal/serve/orchestrate.go, flai/internal/serve/orchestrate_hold.go, flai/internal/serve/agents_state.go, flai/internal/serve/serve.go, flai/cmd/serve_actions.go, flai/cmd/serve_actions_test.go, flaiover/src/lib/activity.ts, flaiover/src/lib/components/ContainersLeft.svelte, flaiover/src/lib/components/ContainersLeft.svelte.test.ts, design/components/flaiover/src/lib/components/ContainersLeft.examples.json, flaiover/src/routes/activity/+page.svelte, flaiover/src/routes/activity/activity.svelte.test.ts, design/system/flai-cli.md, design/system/flaiover-dashboard.md, docs/users/flai.md, docs/users/flaiover.md, docs/operators/index.md, design/issues/I-0532-a-container-flai-serve-could-not-stop-is-stopped-only-in-a-shell-with-docker.md, design/issues/summary.md]
agent:
  harness: claude-code
  model: claude-opus-5-6
  config:
    effort: high
  roles:
    explore:
      model: claude-haiku-5-5
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: planner
      seconds: 260
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 40
          output: 27493
          cache_read: 4282264
          cache_write: 292538
          cost: 3.7468
    - kind: orchestrator
      seconds: 231
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 9
          output: 140
          cache_read: 718125
          cache_write: 48493
          cost: 0.9631
cost_of_delay:
  inputs:
    time_lost_per_cycle: 4m
    by: flai
    at: 2027-01-02T08:59:32Z
  value: 10
  by: planner-S-1172
  at: 2027-01-02T12:27:24Z
forecast:
  duration: 1h30m
  delivery: 2027-01-04T17:48:00Z
  basis: "Its own forecast of 1h30m; 46th in the pull order with an in-progress limit of 2, behind S-1148, S-1167, S-1159, S-1166, S-1156, S-1118, S-1153, S-1149, S-1147, S-1150, S-0241, S-1014, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006, S-1007, S-1119, S-1120, S-1121, S-1122, S-1123, S-1124, S-1125, S-1126, S-1127, S-1128, S-1129, S-1151, S-1154, S-1155, S-1157, S-1158, S-1161, S-1162, S-1163, S-1164, S-1165, S-1168, S-1169, S-1170 and S-1171."
  by: flai
  at: 2027-01-02T12:36:52Z
finalized:
  by: orchestrator
  at: 2027-01-02T12:30:53Z
---
# S-1172 A container flai serve could not stop is stopped only in a shell, with docker stop

## Goal

This story remediates [I-0532](../../../design/issues/I-0532-a-container-flai-serve-could-not-stop-is-stopped-only-in-a-shell-with-docker.md), "A container flai serve could not stop is stopped only in a shell, with docker stop". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0532 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0532 is closed with `flai issue close I-0532 --reason` saying what fixed it

## Tasks
- T-5064 flai serve records a container it could not stop and stops it itself, every minute until it is gone
- T-5065 The activity page says which stopped agent's container still runs, and that flai serve goes on trying to stop it
- T-5066 The operators guide no longer lists docker stop for a story's container as a shell step, and I-0532 is closed

## Notes

Cost of delay inputs set by flai from I-0532. time_lost_per_cycle 4m: 5m per occurrence × 1 occurrence ÷ 1.2 cycles of 168h (first reported 2026-12-24T16:23:37Z, 8.7 days before this story).

### Planning

Planned on 2027-01-02 by planner-S-1172, from a reading of the code.

- **What goes wrong.** When an agent that runs in a container is stopped, flai runs `docker stop` once. If that fails, the run is recorded as stopped all the same, and the journal tells the operator to run `docker stop` in a shell. Nothing tries again, and the dashboard does not show that the container still runs.
- **The solution.** `flai serve` keeps a record of the container and tries to stop it every minute until it is gone. Meanwhile the activity page says that it still runs, and why.
- **Why not a button.** [ADR-0402](../../../design/adrs/0402-a-step-the-operator-is-told-to-take-is-an-action-the-dashboard-draws-as-a.md) makes a step the operator is told to take a button. Here no step is left to take: a button would run the same `docker stop` that flai repeats by itself, and when docker refuses flai it refuses the button too.
- **No new ADR, and no host action.** The retry finishes a stop already asked for. [ADR-0058](../../../design/adrs/0058-the-agent-host-action-lets-the-dashboard-stop-a-story-s-agent-and-a-stop.md) already lets flai stop only what it started, and the container's name is the one the run recorded.
- **Left out.** Two things stay as they are. Retry still starts a new agent in the story's worktree while the old container runs: the notice shows it, and nothing refuses it. A checks run that is cancelled still ignores a failed `docker stop` of its own container.
- **Layers.** T-5064, then T-5065, which shows what it records, then T-5066.
- **`after`.** None: the story reads no other open story's output. S-1122 moves the code that stops an agent into a package of its own. If it lands first, the files T-5064 names are there.
- **Touches.** The story declared none. All are files.
  - Goal and criteria: `container.go`, which holds the failed stop, with its tests, the issue, and its summary.
  - Layout: `stop.go`, `orchestrate.go`, and `orchestrate_hold.go` call it. `agents_state.go` keeps the record, and `serve.go` runs the retry. `container_left.go` and its test are new. `serve_actions.go` with its test, `activity.ts`, and the activity page with its test serve and draw the notice, whose component, test, and examples are new.
  - Design: `flai-cli.md` and `flaiover-dashboard.md` describe the stop, its page, and the gap, and the three guides do the same for users and operators.
  - Left out of what co-change lists: `flai-reference.md` and `settings.md`, since no command or setting is added; `workflow.md` and `strategic-agents.md`, which do not describe this; and the template's changelog, since no template file changes.
- **Forecast 1h30m**, against the 56m `flai forecast` gives. Eight done stories of 19 to 28 touches that changed flai serve and the dashboard together took 57m to 3h36m of agent time, with a median of 1h49m. This one is smaller than most of them, with one retry and one notice. The delivery is moved by the same difference.
- **Cost of delay 10 USD a week**, as `flai cod` gives it: 4 minutes lost each weekly cycle at 150 USD an hour. Unadjusted, since the issue has one occurrence, found in an inventory and not met in use.
