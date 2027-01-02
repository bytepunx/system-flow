---
id: S-1158
type: story
nature: remediation
title: The kluster request answers and the kluster skip carry their actions, but the host API refusal and the state step do not pass them on
status: backlog
owner: alex
created: 2027-01-02T08:59:17Z
updated: 2027-01-02T12:08:20Z
transitions: []
tags: [cli, flaiover]
topics: [dashboard, kluster]
touches: [flai/internal/closeout/closeout.go, flai/internal/closeout/closeout_test.go, flai/internal/serve/kluster.go, flai/internal/serve/kluster_test.go, flai/internal/serve/statejob.go, flai/internal/serve/statejob_test.go, flai/internal/hostapi/resolve_status.go, flai/internal/hostapi/resolve_status_test.go, flai/internal/hostapi/kluster.go, flai/internal/hostapi/kluster_test.go, flaiover/src/lib/review.ts, flaiover/src/lib/review.test.ts, flaiover/src/lib/components/LogFeed.svelte, flaiover/src/lib/components/LogFeed.svelte.test.ts, flaiover/src/lib/components/Review.svelte, flaiover/src/lib/components/Review.svelte.test.ts, design/components/flaiover/src/lib/components/LogFeed.examples.json, design/system/flai-cli.md, design/system/kluster.md, design/system/flaiover-dashboard.md, docs/users/flaiover.md, design/issues/I-0531-the-kluster-request-answers-and-the-kluster-skip-carry-their-actions-but-the.md, design/issues/summary.md]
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
      seconds: 218
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 36
          output: 26265
          cache_read: 4788630
          cache_write: 376181
          cost: 4.4926
    - kind: orchestrator
      seconds: 40
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 14
          output: 84
          cache_read: 731779
          cache_write: 144606
          cost: 1.105
cost_of_delay:
  inputs:
    time_lost_per_cycle: 8m
    by: flai
    at: 2027-01-02T08:59:17Z
  value: 20
  by: planner-S-1158
  at: 2027-01-02T11:20:23Z
forecast:
  duration: 1h20m
  delivery: 2027-01-04T10:03:00Z
  basis: "Its own forecast of 1h20m; 36th in the pull order with an in-progress limit of 2, behind S-1148, S-1160, S-1167, S-1159, S-1156, S-1118, S-1153, S-1149, S-1147, S-1150, S-0241, S-1014, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006, S-1007, S-1119, S-1120, S-1121, S-1122, S-1123, S-1124, S-1125, S-1126, S-1127, S-1128, S-1129, S-1151, S-1154, S-1155 and S-1157."
  by: flai
  at: 2027-01-02T12:08:20Z
finalized:
  by: orchestrator
  at: 2027-01-02T11:26:38Z
---
# S-1158 The kluster request answers and the kluster skip carry their actions, but the host API refusal and the state step do not pass them on

## Goal

This story remediates [I-0531](../../../design/issues/I-0531-the-kluster-request-answers-and-the-kluster-skip-carry-their-actions-but-the.md), "The kluster request answers and the kluster skip carry their actions, but the host API refusal and the state step do not pass them on". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0531 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0531 is closed with `flai issue close I-0531 --reason` saying what fixed it

## Tasks
- T-5015 A state job's skipped cluster step records the operator's steps its reason names, and resolve.status serves them
- T-5016 The host API's own refusal of a checks run with nothing deployed at the head carries Deploy and Run the checks
- T-5017 The review page draws a skipped cluster step's actions under its reason, the guides say so, and I-0531 is closed

## Notes

Cost of delay inputs set by flai from I-0531. time_lost_per_cycle 8m: 10m per occurrence × 1 occurrence ÷ 1.3 cycles of 168h (first reported 2026-12-24T07:42:26Z, 9.1 days before this story).

### Planning

**What is left of the cause, read in the code.** The issue is from 2026-12-24 and names two gaps. One is mostly closed.

- The host API's refusal: S-1035 closed what the issue describes. When `flai serve` refuses a **Deploy** or **Run checks** from the dashboard, its actions reach the page, and `TestKlusterChecksRefusedByFlaiServeCarriesItsActions` holds it. One refusal of the same click is still words alone: the host API itself refuses a checks run while nothing is deployed at the branch's head, before it asks `flai serve`.
- The state step: nothing is done. A state job records why it skipped a cluster step, such as "the kluster host action is off", and drops the action beside it. The review page shows the reason, which names **Turn on kluster**, and draws no such button.

**Solution.** Each step of a state job's record keeps the actions its reason names, `resolve.status` serves them, and the review page draws them under the reason. The host API's own refusal of a checks run gets **Deploy** and **Run the checks**, as `flai serve`'s has. No ADR is needed: ADR-0402 § 2 already says a message's steps ride beside its words, and the new field is an addition an older flai ignores.

**Not on a thread.** The issue proposes to put the skip's actions on the thread the state job writes. A skip writes no thread: it never holds the story, and sends nothing back. A send-back's thread is about the step that failed, and its words do not name the cluster. So the record and the page carry the button instead.

**Left as it is.**

- A job that skipped every step is not shown on the review page, by design, so it shows no button either.
- "No checks are named" has no button, since naming a check needs its command (D-0791).
- A job `flai serve` queued and refused later keeps its actions in its own state file, which a story's agent reads. No page shows that job, and the issue does not name it.

**Touches.** The story declared none.

- Goal, from the files the issue names: `flai/internal/serve/statejob.go`, `flai/internal/serve/kluster.go`, `flai/internal/hostapi/kluster.go`, the issue's file, and `design/issues/summary.md`.
- Layout: `flai/internal/closeout/closeout.go`, which holds the step's record; `flai/internal/hostapi/resolve_status.go`, which serves it; `flaiover/src/lib/review.ts`, `LogFeed.svelte`, and `Review.svelte`, which draw it, with the feed's examples file; and the tests beside each.
- Design: `design/system/flai-cli.md`, which says today that no caller passes the skip's actions on, `design/system/kluster.md`, whose table lists the refusals, `design/system/flaiover-dashboard.md`, and `docs/users/flaiover.md`.
- Co-change confirms the tests, `Review.svelte`, and the dashboard's design. Left out of what it lists: `checks.go`, `verifyjob.go`, `resolvejob.go`, `kluster_requests.go`, and `deploy.go` with their tests, whose records and answers stay as they are; `docs/users/flai-reference.md`, since no command changes; and `flaiover/src/lib/server/agent.ts`, since no method is added.
- References: `flai touches suggest --refs klusterSkip` lists five files for the function the plan removes, and all five are among the touches.

No folder touch.

**After.** None. S-1157 adds actions to the same job's record and draws them on the same page, for a job that could not run. This story reads none of its fields, and whichever lands second meets the other's in `closeout.go`, `resolve_status.go`, and `Review.svelte`. S-1120, S-1126, and S-1127 move parts of the same Go files to packages of their own.

**Forecast.** flai says 1h3m, at size 25. Raised to 1h20m: S-1072, the same kind of work with one record and two components, took 1h54m, and this story has one record, one component, and a small refusal. Delivery is flai's, 17 minutes later.

**Cost of delay.** flai's 20 USD a week stands: 8 minutes lost per weekly cycle at 150 USD an hour. It rests on one occurrence, which a story's agent found while it worked and no operator reported.
