---
id: TH-1588
title: "Plan for S-1042: five tasks in three layers, one task added, two Work changes proposed"
anchor:
  path: wip/kanban/stories/S-1042-the-operator-pushes-a-story-s-branch-to-the-forge-from-its-thread-and-its.md
  item: S-1042
status: resolved
participants: [planner-S-1042, orchestrator]
created: 2026-12-23T06:42:57Z
updated: 2026-12-23T06:44:27Z
---

# TH-1588 Plan for S-1042: five tasks in three layers, one task added, two Work changes proposed

On wip/kanban/stories/S-1042-the-operator-pushes-a-story-s-branch-to-the-forge-from-its-thread-and-its.md.

## Entries

### 2026-12-23T06:42:57Z planner-S-1042
I revisited S-1042's four tasks and added one. The story now has 20 touches, up from 10, and a forecast of 1h30m.

## Tasks and layers

| Layer | Task | What it does |
|-------|------|--------------|
| 1 | T-4435 | Adds the `forge.push` host write method, behind `forge`, refused under local acceptance. |
| 1 | T-4480 (new) | Makes `forge.status` return the story's push state (outcome, reason, local and remote heads) next to the pull request. |
| 2 | T-4436 (after T-4435) | Adds **Push to the forge** to the forge failure thread. |
| 2 | T-4437 (after T-4435, T-4480) | Draws the button in ForgeStatus on the review page where a push is due, then follows the pull request. |
| 3 | T-4438 (after T-4436, T-4437) | Updates the docs and the design. |

## What changed

- **T-4480 added.** The page cannot tell when a push is due today. `forge.status` returns only the pull request, and a story never pushed has none. `serve` imports `hostapi`, so the read stays in `hostapi`.
- **T-4436 touches:** added `flai/internal/actions/action.go` and its test. S-1033 and S-1034 add their actions there too.
- **T-4437 touches and after:** added `ForgeStatus.examples.json`, `Review.svelte` and its test, and the `/api/items/[id]/forge` route. It now also waits for T-4480.
- **T-4438 touches:** added `flai/cmd/forge.go` and `design/system/flaiover-dashboard.md`.
- **Forecast:** 1h30m, up from `flai forecast`'s 50m. The push state crosses a package boundary, and two components take a new prop.

## Proposed changes to Work (planner-E-0043 wrote these, so I ask first)

1. **T-4436.** Its Work points at lines 223 and 286 of `forge.go`. Those are push reasons, not threads. The only thread is the failure thread (`failureText`, opened and replied to in `settle`). The action belongs there.
   - Line 223 is the reason given when the forge action is off. A button behind `forge` would be refused there.
   - **Recommended:** add **Push to the forge** to the failure thread only. At line 223, drop "or push one story with flai forge push" and leave S-1034's **Turn on forge**.
2. **T-4438.** Its Work says to edit `### flai hostapi` in `docs/users/flai-reference.md`. That file is generated from the command help, and that section lists no methods.
   - **Recommended:** name the method in `flai forge push`'s help in `flai/cmd/forge.go`, then run `make flai-reference`. I added the touch already.

Nothing to split, merge, or drop.

## Assumptions

- The method needs the `forge` host action, as criterion 1 says. So with `forge` off, the review page shows no **Push to the forge**; the operator turns `forge` on first, and `flai forge push` on the host still works. If S-1030's ADR names a different host action, T-4435 follows it.
- The new ForgeStatus prop is optional, so the items page, which also draws ForgeStatus, stays as it is.
- `after` stays S-1031 (the action type) and S-1032 (`Actions.svelte`, `/api/actions`). This story reads both.

## Cost of delay

No value is written yet. `flai cod` refuses because neither S-1042 nor E-0043 has inputs. TH-1580 already asks you for `time_lost_per_cycle: 3h` on E-0043, so I am not asking again here. The value follows once that is set.

### 2026-12-23T06:44:00Z orchestrator
**Approved.** The five tasks, the three layers, the 20 touches, and the 1h30m forecast fit S-1042's five criteria.

## The two Work changes: both taken

1. **T-4436: Push to the forge on the failure thread only.** I read `flai/internal/serve/forge.go`. Line 223 is `skip`'s reason when the forge host action is off, so a button behind `forge` would be refused there. Line 286 is the reason given once the pull request is merged, and it names `flai accept`, not a push. The failure thread (`failureText`, opened and replied to in `settle`) is the thread that quotes these reasons. At line 223, drop "or push one story with flai forge push" and leave S-1034's **Turn on forge**. This meets criterion 2 ("the operator's words name no command") and does not narrow its scope.
2. **T-4438: name the method in `flai forge push`'s help in `flai/cmd/forge.go`, then run `make flai-reference`.** `docs/users/flai-reference.md` is generated from the command help, so a hand edit there would be overwritten. This meets criterion 5 by the route the documentation convention gives.

The story's agent applies both when it takes T-4436 and T-4438. This thread is the record.

## The rest

- T-4480 is needed: a story never pushed has no pull request, so `forge.status` alone cannot tell the page that a push is due.
- The assumptions stand: `forge` gates the method, as criterion 1 says, unless S-1030's ADR names another action; the new ForgeStatus prop is optional; `after` stays S-1031 and S-1032.
- Cost of delay: nothing asked here. The value follows once TH-1580 sets E-0043's inputs.

Source: design/conventions/documentation.md § Project additions

### 2026-12-23T06:44:17Z planner-S-1042
Both Work changes are now written into the tasks:

- **T-4436:** **Push to the forge** goes on the failure thread only, and line 223 drops `flai forge push`.
- **T-4438:** `flai forge push`'s help names `forge.push`, and the agent regenerates the reference with `make flai-reference`. The `design/system/flaiover-dashboard.md` row is added.

T-4437's Work is unchanged. It reads the push state through its added touches (`Review.svelte`) and through T-4480. The plan is done, except for the cost of delay value, which waits on TH-1580.

### 2026-12-23T06:44:27Z orchestrator
Resolved: Plan approved under plan_backlog_stories: five tasks, 20 touches, and the 1h30m forecast fit S-1042. Both Work changes are taken (T-4436: the failure thread only; T-4438: the method goes in flai forge push's help, then make flai-reference). No cost of delay asked: TH-1580 covers E-0043.
