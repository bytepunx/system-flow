---
id: S-1146
type: story
nature: remediation
title: "HostPanel.svelte.test.ts's upgrade-reconnect test fails at random under load: settleThrough(20) ends before the message renders"
status: done
owner: alex
created: 2027-01-02T08:59:04Z
updated: 2027-01-02T09:50:20Z
transitions:
  - to: ready
    at: 2027-01-02T09:09:40Z
    by: orchestrator
  - to: in-progress
    at: 2027-01-02T09:09:47Z
    by: agent-S-1146
  - to: review
    at: 2027-01-02T09:41:39Z
    by: system-flow
  - to: validate
    at: 2027-01-02T09:48:54Z
    by: flai
  - to: done
    at: 2027-01-02T09:50:20Z
    by: orchestrator
tags: [flaiover, tests]
topics: [testing]
touches: [flaiover/src/lib/components/HostPanel.svelte.test.ts, design/issues/I-0557-hostpanel-svelte-test-ts-s-upgrade-reconnect-test-fails-at-random-under-load.md, design/issues/summary.md, design/issues/I-0655-hostprocesses-svelte-test-ts-s-deploy-test-fails-at-random-under-load-it-reads.md]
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
  seconds: 1599
  priced_by: harness
  turns:
    - day: 2027-01-02
      ceremony: 1
      work: 82
  subagents:
    - type: verifier
      runs: 1
      calls: 4
      cost: 0.2738
      last: 2027-01-02T09:17:27Z
  models:
    - model: claude-opus-5-6
      input: 172
      output: 25958
      cache_read: 24183507
      cache_write: 416406
      cost: 8.6878
    - model: claude-sonnet-5-6
      input: 10
      output: 6162
      cache_read: 190935
      cache_write: 77219
      cost: 0.2738
  strategic:
    - kind: planner
      seconds: 119
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 22
          output: 12717
          cache_read: 1831845
          cache_write: 219879
          cost: 2.3798
    - kind: orchestrator
      seconds: 131
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 23
          output: 133
          cache_read: 1226903
          cache_write: 311721
          cost: 1.9649
        - model: claude-sonnet-5-6
          input: 8
          output: 64
          cache_read: 102623
          cache_write: 47536
          cost: 0.0729
cost_of_delay:
  inputs:
    time_lost_per_cycle: 16m
    by: flai
    at: 2027-01-02T08:59:04Z
  value: 40
  by: planner-S-1146
  at: 2027-01-02T09:04:53Z
forecast:
  duration: 15m
  delivery: 2027-01-02T10:01:00Z
  basis: "Its own forecast of 15m; 1st in the pull order with an in-progress limit of 2, behind S-1145."
  by: flai
  at: 2027-01-02T09:09:45Z
finalized:
  by: orchestrator
  at: 2027-01-02T09:06:49Z
evidence:
  - criterion: The cause I-0557 describes no longer occurs, with a test that reproduces it where one fits
    commit: a67d4e130984bb1c33e9dfa68e0287e2ea46bd2f
    files: [flaiover/src/lib/components/HostPanel.svelte.test.ts]
    test: "HostPanel.svelte.test.ts 'reports what reconnected though the first poll fails slowly, as on a loaded machine', which failed with the old wait and the old give-up; the flaiover tier passed in the close-out at ed0fca2fc"
    by: agent-S-1146
    at: 2027-01-02T09:41:33Z
  - criterion: "I-0557 is closed with `flai issue close I-0557 --reason` saying what fixed it"
    commit: b553aee3570478875678bd47715127c5adfcb486
    files: [design/issues/I-0557-hostpanel-svelte-test-ts-s-upgrade-reconnect-test-fails-at-random-under-load.md, design/issues/summary.md]
    test: "I-0557 has status closed with the reason in its Remediation section; flai check passed in the close-out at ed0fca2fc"
    by: agent-S-1146
    at: 2027-01-02T09:41:33Z
---
# S-1146 HostPanel.svelte.test.ts's upgrade-reconnect test fails at random under load: settleThrough(20) ends before the message renders

## Goal

This story remediates [I-0557](../../../design/issues/I-0557-hostpanel-svelte-test-ts-s-upgrade-reconnect-test-fails-at-random-under-load.md), "HostPanel.svelte.test.ts's upgrade-reconnect test fails at random under load: settleThrough(20) ends before the message renders". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0557 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0557 is closed with `flai issue close I-0557 --reason` saying what fixed it

## Tasks
- T-4954 HostPanel's restart, upgrade, deploy, and stop tests wait for what they assert, with a slow poll that reproduces the failure
- T-4955 The HostPanel tests pass while the Go tests load the machine, and I-0557 is closed saying what fixed it

## Notes

Cost of delay inputs set by flai from I-0557. time_lost_per_cycle 16m: 9m per occurrence × 2 occurrences ÷ 1.1 cycles of 168h (first reported 2026-12-25T23:13:22Z, 7.4 days before this story).

### Planning

**The solution proposed:** the tests wait for what they assert, and the panel's give-up in them is seconds away. Today four tests read the page after a fixed 20 ms, and the panel gives up on reconnecting after 50 ms. On a loaded machine either can pass before the message is drawn. I-0557 names the first cause. The second is in the same tests, and a longer wait for the message would not fix it.

S-0264 fixed the same fault this way in `HostProcesses.svelte.test.ts`, the test file beside this one. The panel itself does not change.

**Touches,** each a file:

- `flaiover/src/lib/components/HostPanel.svelte.test.ts`: design. I-0557 names it, and the fixed waits and the give-up are in it.
- `design/issues/I-0557-hostpanel-svelte-test-ts-s-upgrade-reconnect-test-fails-at-random-under-load.md` and `design/issues/summary.md`: design. Criterion 2 closes the issue, and `flai issue close` writes both.

The story declared no touches. Co-change adds none. It lists `HostPanel.svelte` first, at 100%, but the panel already takes its timings as props. The design and user documents it lists change when the page does.

**Forecast:** 15m, adjusted from flai's 6m. flai's figure is the median of four small stories times this one's size. S-0264 took 8m of agent time for the same fix. This story also runs the tests beside the Go tests, and a verifier now reviews each story's diff before it goes to review. The delivery is flai's, 2027-01-04T03:34:00Z, moved by the 9m added.

**Cost of delay:** 40 USD a week, flai's own figure from the input it set: 16m a week at 150 USD an hour. It stands. Each of the two occurrences stopped the close-out of a story that does not touch the panel.

**After:** none. The story reads no other story's output.
- 2027-01-02T09:48:54Z: moved to validate: approved by orchestrator at 2027-01-02T09:47:53Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)

### Accepted by the orchestrator

- Verified: be11f8c8cb783090dfd20c534d798bc0da3f489b
- Lane: S-1146-20270102T094855Z
- Enqueued verified: c82f2b262685028d31cc377c18ce0b10a67a8eb2
- At: 2027-01-02T09:50:20Z

Verdict: both criteria are met at c82f2b262685028d31cc377c18ce0b10a67a8eb2; no convention breach found, and every changed file is under the story's touches.

- 1: flaiover/src/lib/components/HostPanel.svelte.test.ts
- 2: design/issues/I-0557-hostpanel-svelte-test-ts-s-upgrade-reconnect-test-fails-at-random-under-load.md, design/issues/summary.md
