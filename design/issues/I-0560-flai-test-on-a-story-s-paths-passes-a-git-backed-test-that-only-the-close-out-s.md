---
id: I-0560
title: flai test on a story's paths passes a git-backed test that only the close-out's integration tier runs and fails
class: efficiency
status: closed
count: 1
cost: 30m
first_reported: 2026-12-28T22:02:41Z
last_reported: 2026-12-28T22:02:41Z
updated: 2026-12-29T19:59:05Z
---

# I-0560 flai test on a story's paths passes a git-backed test that only the close-out's integration tier runs and fails

## Description
flai test on a story's paths passes a git-backed test that only the close-out's integration tier runs and fails

## Instances

### 2026-12-28T22:02:41Z
Story: S-1062.
S-1062: flai test on flai/internal/taskdone and the other changed packages passed go-test at 21:25. The close-out at f948df7 then failed in its integration tier (14m52s) on taskdone's TestRunFitsTheAnswerByShorteningTheStorysThreads, a git-backed test that go-test skips and only the all_only integration tier runs. Finding it took a close-out round and a fix task, T-4576. A story agent cannot run the integration tier for one package without `all`, which runs the whole tier.

## Remediation
Closed 2026-12-29T19:59:05Z: S-1078: `flai test --suite integration-changed <paths>` runs the git-backed tests of a story's paths before the close-out, the same tier the close-out runs, so one that would fail there fails here first. `flai test <paths>` with no suite still runs the Go tests with `-short`.
