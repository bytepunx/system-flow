---
id: S-1160
type: story
nature: remediation
title: "agent.test.ts fails under load: two of its tests go on before the hub has handled a closed connection"
status: backlog
owner: alex
created: 2027-01-02T08:59:19Z
updated: 2027-01-02T11:38:52Z
transitions: []
tags: [dashboard, tests]
topics: [testing]
touches: [flaiover/src/lib/server/agent.test.ts, design/issues/I-0584-agent-test-ts-fails-under-load-two-of-its-tests-go-on-before-the-hub-has.md, design/issues/summary.md]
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
      seconds: 139
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 24
          output: 15597
          cache_read: 2154653
          cache_write: 240751
          cost: 2.669
    - kind: orchestrator
      seconds: 113
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 20
          output: 181
          cache_read: 1192586
          cache_write: 137704
          cost: 1.677
cost_of_delay:
  inputs:
    time_lost_per_cycle: 10m
    by: flai
    at: 2027-01-02T08:59:19Z
  value: 25
  by: planner-S-1160
  at: 2027-01-02T11:25:23Z
forecast:
  duration: 20m
  delivery: 2027-01-04T09:21:00Z
  basis: "Its own forecast of 20m; 38th in the pull order with an in-progress limit of 2, behind S-0997, S-1148, S-1156, S-1118, S-1153, S-1149, S-1147, S-1150, S-0241, S-1014, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006, S-1007, S-1119, S-1120, S-1121, S-1122, S-1123, S-1124, S-1125, S-1126, S-1127, S-1128, S-1129, S-1151, S-1154, S-1155, S-1157, S-1158 and S-1159."
  by: flai
  at: 2027-01-02T11:38:52Z
finalized:
  by: orchestrator
  at: 2027-01-02T11:31:15Z
---
# S-1160 agent.test.ts fails under load: two of its tests go on before the hub has handled a closed connection

## Goal

This story remediates [I-0584](../../../design/issues/I-0584-agent-test-ts-fails-under-load-two-of-its-tests-go-on-before-the-hub-has.md), "agent.test.ts fails under load: two of its tests go on before the hub has handled a closed connection". The issue recommends this solution:

The file's `connect` also goes on a fixed 30 ms after its proof, whether or not the registry has taken the flai up, the cause of I-0600. S-1112 fixed that wait in `projects.test.ts` and `project-events.test.ts` with `connectedWithin` and left it here, since some of this file's tests connect a flai that is meant to be refused. The story for this issue is to take it.

## Acceptance criteria
- [ ] The cause I-0584 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0584 is closed with `flai issue close I-0584 --reason` saying what fixed it

## Tasks
- T-5019 agent.test.ts goes on only once the registry has taken a flai up, refused it, or let it go
- T-5020 agent.test.ts checks what the hub heard once the hub has handled it, not after a fixed wait
- T-5021 I-0584 is closed, naming the cause, the waits replaced, and the tests that hold it

## Notes

Cost of delay inputs set by flai from I-0584. time_lost_per_cycle 10m: 10m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-29T23:44:23Z, 3.4 days before this story; under one cycle counts as one).

### Planning

The cause, read from the code and not reproduced by the planner: the registry lowers its count of unproven connections, and a hub drops its flai, on the dashboard's own `close` event. On a loaded host that can come after the client's, which is all the tests wait for. So a sixth hello in a row can meet the limit of four unproven connections and get 429, and a candidate that closed can still be listed after 20 ms. The registry is not at fault, so only the test file changes, and no design or user document does.

The solution: the file's helpers and tests wait for the registry's state in place of a fixed time. `connect` goes on once the flai is taken up or its connection has closed, which covers the tests of a refused flai that S-1112 left it out for. D-0835 and D-0869 hold the same rule for other flaiover tests.

The file's other fixed waits, most of them 50 ms after a notification, fail the same way on a loaded host. The story takes them too, in T-5020, which can be dropped without changing the other two tasks' work.

The story declared no touches. Where each came from:

| Touch | Source |
|-------|--------|
| `flaiover/src/lib/server/agent.test.ts` | Goal: the file I-0584 names |
| The I-0584 file, `design/issues/summary.md` | Criterion 2: closing the issue writes both |

No touch is a folder. What co-change lists, such as `flai/internal/hostapi/writes_test.go`, is left out: those files change with the methods flai offers, and no method changes here. `agent.ts` is left out because its behaviour stays.

- **Forecast, 20m:** raised from flai's 13m. The file holds about twenty fixed waits, and S-1112, which fixed the same wait in two smaller files, took 12m of agent time. Delivery moves by the same 7m.
- **Cost of delay, 25 USD a week:** flai's figure from the inputs, unchanged. The race is still on main, and one loss of 10m is all there is to go by.
- **No `after`:** the story reads no other open story's output. `connectedWithin` is on main already.
