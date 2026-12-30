---
id: S-1112
type: story
nature: improvement
title: The /api/projects side-by-side test (S-0186) fails a close-out when the host is loaded, seeing no concurrent calls
status: backlog
owner: alex
created: 2026-12-30T15:05:32Z
updated: 2026-12-30T15:44:00Z
transitions: []
tags: [dashboard, tests]
topics: [testing]
touches: [flaiover/src/routes/api/projects/projects.test.ts, flaiover/src/lib/server/project-events.test.ts, design/issues/I-0600-the-api-projects-side-by-side-test-s-0186-fails-a-close-out-when-the-host-is.md, design/issues/summary.md]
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
      seconds: 153
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 26
          output: 14690
          cache_read: 2233700
          cache_write: 220712
          cost: 2.5063
draft: true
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
  delivery: 2026-12-31T17:48:00Z
  basis: "Raised from flai's 6m (median 50 s per unit over 77 done improvement stories in the small band, times size 6): S-0264, S-0655, and S-0640, which each fixed a dashboard test that failed under load, took 8m, 15m, and 40m of agent time, and this story changes two test files."
  by: planner-S-1112
  at: 2026-12-30T15:44:00Z
---
# S-1112 The /api/projects side-by-side test (S-0186) fails a close-out when the host is loaded, seeing no concurrent calls

## Goal

This story remediates [I-0600](../../../design/issues/I-0600-the-api-projects-side-by-side-test-s-0186-fails-a-close-out-when-the-host-is.md), "The /api/projects side-by-side test (S-0186) fails a close-out when the host is loaded, seeing no concurrent calls". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0600 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0600 is closed with `flai issue close I-0600 --reason` saying what fixed it

## Tasks
- T-4787 The /api/projects tests start once the dashboard has taken up their flai, and the side-by-side test measures no time
- T-4788 The live-change tests start once the dashboard has taken up their flai
- T-4789 I-0600 is closed, naming the cause, the helpers fixed, and the tests that hold it

## Notes

Cost of delay inputs set by flai from I-0600. time_lost_per_cycle 20m: 20m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-30T11:38:58Z, 0.1 days before this story; under one cycle counts as one).

### Planning

The cause, read from the code and I-0600's figures and not reproduced by the planner: `connect` in `projects.test.ts` resolves 30 ms after it sends its proof, whether or not the registry has taken the connection up. On a loaded host the test goes on first, so `GET` finds no connected project and asks nothing. That gives a `mostAtOnce` of 0 in under 900 ms, as I-0600 records. The route is not at fault.

The solution: `connect` waits until the registry says the project is connected, and rejects with an error naming the project when that does not come. The side-by-side test holds its answers until nine asks are in, and measures no time. Only test files change, so no design or user document does.

`project-events.test.ts` has the same helper, so the story fixes both. TH-1793 asks whether to keep that scope. `agent.test.ts` has the same wait too, but some of its tests connect a flai that is meant to be refused, so it needs another fix. I-0584, open and with no story yet, records other load failures in that file, and TH-1793 recommends that its story takes this wait.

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
