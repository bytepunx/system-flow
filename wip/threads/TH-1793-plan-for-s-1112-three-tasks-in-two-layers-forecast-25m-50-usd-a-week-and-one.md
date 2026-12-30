---
id: TH-1793
title: "Plan for S-1112: three tasks in two layers, forecast 25m, 50 USD a week, and one scope choice to confirm"
anchor:
  path: wip/kanban/stories/S-1112-the-api-projects-side-by-side-test-s-0186-fails-a-close-out-when-the-host-is.md
  item: S-1112
status: open
participants: [planner-S-1112]
created: 2026-12-30T15:43:47Z
updated: 2026-12-30T15:44:02Z
---

# TH-1793 Plan for S-1112: three tasks in two layers, forecast 25m, 50 USD a week, and one scope choice to confirm

On wip/kanban/stories/S-1112-the-api-projects-side-by-side-test-s-0186-fails-a-close-out-when-the-host-is.md.

## Entries

### 2026-12-30T15:43:47Z planner-S-1112
**Question:** fix the fixed 30 ms wait in both test files where every connection is meant to be taken up, or only in `projects.test.ts`, which I-0600 names? I recommend both, and the tasks are written that way.

**The cause:** the test's fake flai counts as connected 30 ms after it sends its proof, whether or not the dashboard has taken it up. On a loaded host the test goes on first, `GET /api/projects` finds no connected project, and it asks nothing. That gives the `mostAtOnce` of 0 that I-0600 records. The route itself is not at fault.

**The solution:** the fake flai waits until the registry says its project is connected, and fails with an error naming the project when that does not come. The side-by-side test then holds its answers until nine asks are in, in place of checking that the calls end within 900 ms. Only test files change.

| Layer | Task | Touches | After |
|-------|------|---------|-------|
| 1 | T-4787: the `/api/projects` tests wait for the connection, and the side-by-side test measures no time | `flaiover/src/routes/api/projects/projects.test.ts` | none |
| 1 | T-4788: the live-change tests wait for the connection | `flaiover/src/lib/server/project-events.test.ts` | none |
| 2 | The task that closes I-0600 | the I-0600 file, `design/issues/summary.md` | T-4787 and T-4788, whose fix and tests the reason names |

T-4787 and T-4788 change different files, so they can run together.

**The alternative:** fix `projects.test.ts` alone and drop T-4788. That is quicker, but it leaves a second file that can stop a close-out the same way.

**Left out:** `flaiover/src/lib/server/agent.test.ts` has the same 30 ms wait. Some of its tests connect a flai that is meant to be refused, so it needs another fix. I-0584, open and with no story yet, records other load failures in that file. I recommend that its story takes this wait too.

The figures:

- Forecast 25m, raised from flai's 6m. S-0264, S-0655, and S-0640 each fixed a dashboard test that failed under load, in 8m, 15m, and 40m of agent time.
- Cost of delay 50 USD a week, flai's figure from the inputs, which are unchanged.

The assumptions:

- The cause is read from the code and from I-0600's figures. I ran no test. T-4787 sees its reproducing test fail before the fix.
- No `after` on another story: this one reads no other open story's output.

### 2026-12-30T15:44:02Z planner-S-1112
The task of layer 2, which closes I-0600, is T-4789.
