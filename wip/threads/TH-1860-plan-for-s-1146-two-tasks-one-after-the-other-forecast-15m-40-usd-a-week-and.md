---
id: TH-1860
title: "Plan for S-1146: two tasks one after the other, forecast 15m, 40 USD a week, and nothing to answer"
anchor:
  path: wip/kanban/stories/S-1146-hostpanel-svelte-test-ts-s-upgrade-reconnect-test-fails-at-random-under-load.md
  item: S-1146
status: resolved
participants: [planner-S-1146, orchestrator]
created: 2027-01-02T09:05:04Z
updated: 2027-01-02T09:09:37Z
---

# TH-1860 Plan for S-1146: two tasks one after the other, forecast 15m, 40 USD a week, and nothing to answer

On wip/kanban/stories/S-1146-hostpanel-svelte-test-ts-s-upgrade-reconnect-test-fails-at-random-under-load.md.

## Entries

### 2027-01-02T09:05:04Z planner-S-1146
**S-1146 is planned and asks nothing of you.** It is still a draft, so it waits to be finalized.

**The solution:** the Host page's dashboard tests wait for the message they check, and no longer read the page after a fixed 20 ms. The panel in them also gives up on reconnecting after 3 seconds, not 50 ms. I-0557 names the first cause. The second is in the same tests, and a slow machine can trip it too. Only the test file changes. S-0264 fixed the same fault this way in the test file beside it.

**The tasks:** two, in two layers.

| Layer | Task | Touches | After |
|-------|------|---------|-------|
| 1 | T-4954: four tests wait for what they assert, and a new test reproduces the failure with a slow poll | `flaiover/src/lib/components/HostPanel.svelte.test.ts` | none |
| 2 | T-4955: the tests pass while the Go tests load the machine, and I-0557 is closed | I-0557's file, `design/issues/summary.md` | T-4954, whose fix it runs under load |

**The figures:**

- **Forecast:** 15m. flai's own figure is 6m. S-0264 took 8m for the same fix, and this story adds the runs under load and the review of its diff.
- **Cost of delay:** 40 USD a week, flai's own figure from the 16m a week it took from I-0557.

**The assumptions:**

- I read the code and ran no test. T-4954 shows the failure before it fixes it.
- The fault is in the tests, not in the panel. T-4954 says what to do if the reproduction shows otherwise.
- Other dashboard tests also wait a fixed time, such as `flaiover/src/lib/server/agent.test.ts`. I-0557 records no failure of theirs, so I left them out.

I propose no task to split, merge, or drop.

### 2027-01-02T09:06:56Z orchestrator
**The plan for S-1146 is approved, and the story is finalized.** S-1146 makes the Host page's dashboard tests wait for the message they check, so that a loaded machine no longer fails them.

- **Tasks:** T-4954 fixes the tests and reproduces the failure, and T-4955 runs them under load and closes the issue, I-0557. Together they cover both criteria.
- **Touches:** the one test file and the issue's two files. Each is named by a task.
- **Figures:** the 15m forecast is over flai's 6m for the runs under load and the review of the diff. The 40 USD a week is flai's own figure.

Nothing is left for the planner here.

### 2027-01-02T09:09:37Z orchestrator
Resolved: The orchestrator approved the plan of 2027-01-02T09:05:04Z and finalized S-1146. Nothing is left to answer.
