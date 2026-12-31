---
id: S-1112
type: story
nature: improvement
title: The /api/projects side-by-side test (S-0186) fails a close-out when the host is loaded, seeing no concurrent calls
status: done
owner: alex
created: 2026-12-30T15:05:32Z
updated: 2026-12-30T16:54:35Z
transitions:
  - to: ready
    at: 2026-12-30T15:54:06Z
    by: orchestrator
  - to: in-progress
    at: 2026-12-30T16:39:25Z
    by: agent-S-1112
  - to: review
    at: 2026-12-30T16:51:17Z
    by: agent-S-1112
  - to: validate
    at: 2026-12-30T16:53:22Z
    by: flai
  - to: done
    at: 2026-12-30T16:54:35Z
    by: orchestrator
tags: [dashboard, tests]
topics: [testing]
touches: [flaiover/src/routes/api/projects/projects.test.ts, flaiover/src/lib/server/project-events.test.ts, design/issues/I-0600-the-api-projects-side-by-side-test-s-0186-fails-a-close-out-when-the-host-is.md, design/issues/summary.md, design/issues/I-0584-agent-test-ts-fails-under-load-two-of-its-tests-go-on-before-the-hub-has.md, design/issues/I-0572-the-mcp-verify-tool-says-flai-serve-is-not-running-while-it-runs-and-the.md]
agent:
  harness: claude-code
  model: claude-opus-5-6
  config:
    effort: high
  roles:
    explore:
      model: claude-haiku-5-5
usage:
  source: log
  seconds: 722
  priced_by: harness
  turns:
    - day: 2026-12-30
      test_runs: 2
      work: 20
  subagents:
    - type: verifier
      runs: 2
      calls: 10
      cost: 0.5166
      last: 2026-12-30T16:46:26Z
  models:
    - model: claude-opus-5-6
      input: 48
      output: 19297
      cache_read: 5787679
      cache_write: 305664
      cost: 3.989
    - model: claude-sonnet-5-6
      input: 28
      output: 12027
      cache_read: 469927
      cache_write: 139707
      cost: 0.5166
  strategic:
    - kind: planner
      seconds: 220
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 36
          output: 19813
          cache_read: 2754372
          cache_write: 416964
          cost: 4.283
    - kind: orchestrator
      seconds: 126
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 21
          output: 182
          cache_read: 1383340
          cache_write: 81261
          cost: 1.8574
cost_of_delay:
  inputs:
    time_lost_per_cycle: 20m
    by: flai
    at: 2026-12-30T15:05:32Z
  value: 50
  by: planner-S-1112
  at: 2026-12-30T15:44:00Z
forecast:
  duration: 25m
  delivery: 2026-12-30T18:27:00Z
  basis: "Its own forecast of 25m; 3rd in the pull order with an in-progress limit of 2, behind S-1091, S-1092, S-1103 and S-1098."
  by: flai
  at: 2026-12-30T15:54:12Z
finalized:
  by: orchestrator
  at: 2026-12-30T15:52:56Z
evidence:
  - criterion: The cause I-0600 describes no longer occurs, with a test that reproduces it where one fits
    commit: 98862662993562ad3d15a9af907f3abf5445dcfe
    files: [flaiover/src/routes/api/projects/projects.test.ts, flaiover/src/lib/server/project-events.test.ts]
    test: "connect resolves only once the registry has taken the flai up, however late (I-0600), in both files: failed on the 30 ms wait, passes in the close-out at 988626629"
    by: agent-S-1112
    at: 2026-12-30T16:51:13Z
  - criterion: "I-0600 is closed with `flai issue close I-0600 --reason` saying what fixed it"
    commit: 98862662993562ad3d15a9af907f3abf5445dcfe
    files: [design/issues/I-0600-the-api-projects-side-by-side-test-s-0186-fails-a-close-out-when-the-host-is.md, design/issues/summary.md]
    test: "I-0600 is closed with its reason and is not in the summary; flai check --strict passed in the close-out"
    by: agent-S-1112
    at: 2026-12-30T16:51:15Z
---
# S-1112 The /api/projects side-by-side test (S-0186) fails a close-out when the host is loaded, seeing no concurrent calls

## Goal

This story remediates [I-0600](../../../design/issues/I-0600-the-api-projects-side-by-side-test-s-0186-fails-a-close-out-when-the-host-is.md), "The /api/projects side-by-side test (S-0186) fails a close-out when the host is loaded, seeing no concurrent calls". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0600 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0600 is closed with `flai issue close I-0600 --reason` saying what fixed it

## Tasks
- T-4787 The /api/projects tests start once the dashboard has taken up their flai, and the side-by-side test measures no time
- T-4788 The live-change tests start once the dashboard has taken up their flai
- T-4789 I-0600 is closed, naming the cause, the helpers fixed, and the tests that hold it

## Notes

Cost of delay inputs set by flai from I-0600. time_lost_per_cycle 20m: 20m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-30T11:38:58Z, 0.1 days before this story; under one cycle counts as one).

### Planning

The cause, read from the code and I-0600's figures and not reproduced by the planner: `connect` in `projects.test.ts` resolves 30 ms after it sends its proof, whether or not the registry has taken the connection up. On a loaded host the test goes on first, so `GET` finds no connected project and asks nothing. That gives a `mostAtOnce` of 0 in under 900 ms, as I-0600 records. The route is not at fault.

The solution: `connect` waits until the registry says the project is connected, and rejects with an error naming the project when that does not come. The side-by-side test holds its answers until nine asks are in, and measures no time. Only test files change, so no design or user document does.

`project-events.test.ts` has the same helper, so the story fixes both. The orchestrator approved that scope, the three tasks, and the figures on TH-1793, at 2026-12-30T15:52:22Z. `agent.test.ts` has the same wait too and stays out: some of its tests connect a flai that is meant to be refused, so it needs another fix. I-0584, open and with no story yet, records other load failures in that file, and its story is to take this wait.

The story declared no touches. Where each came from:

| Touch | Source |
|-------|--------|
| `flaiover/src/routes/api/projects/projects.test.ts` | Goal: holds the test I-0600 names |
| `flaiover/src/lib/server/project-events.test.ts` | Layout: holds a helper written the same way |
| The I-0600 file, `design/issues/summary.md` | Criterion 2: closing the issue writes both |

No touch is a folder. What co-change lists, such as `project.svelte.ts` and the route's `+server.ts`, is left out because no behaviour of flaiover changes.

- **Forecast, 25m:** raised from flai's 6m. S-0264, S-0655, and S-0640 each fixed a dashboard test that failed under load, in 8m, 15m, and 40m of agent time. Delivery moves by the same 19m.
- **Cost of delay, 50 USD a week:** flai's figure from the inputs, unchanged. The wait is still on main, and one loss of 20m in its first week is all there is to go by.
- **No `after`:** the story reads no other open story's output.
- 2026-12-30T16:53:22Z: moved to validate: approved by orchestrator at 2026-12-30T16:53:18Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)

### Accepted by the orchestrator

- Verified: 0efbae77cc637090accacf65b6c834b83b9fe149
- Lane: S-1112-20261230T165331Z
- Enqueued verified: 0b3283ea322b2a6861b40d001db8c235d4cfc450
- At: 2026-12-30T16:54:35Z

Verdict: pass. Both criteria are met at 0b3283ea3, whose close-out passed.

- 1: flaiover/src/routes/api/projects/projects.test.ts, flaiover/src/lib/server/project-events.test.ts
- 2: design/issues/I-0600-the-api-projects-side-by-side-test-s-0186-fails-a-close-out-when-the-host-is.md, design/issues/summary.md
