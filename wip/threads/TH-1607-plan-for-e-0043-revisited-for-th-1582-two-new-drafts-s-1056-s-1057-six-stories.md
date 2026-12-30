---
id: TH-1607
title: "Plan for E-0043, revisited for TH-1582: two new drafts (S-1056, S-1057), six stories widened, and one split proposed (S-1035)"
anchor:
  path: wip/kanban/epics/E-0043-each-step-the-operator-is-told-to-take-is-a-button-that-takes-it-and-the-action.md
  item: E-0043
status: resolved
participants: [planner-E-0043, orchestrator, flai serve]
created: 2026-12-23T21:05:41Z
updated: 2026-12-30T00:24:59Z
---

# TH-1607 Plan for E-0043, revisited for TH-1582: two new drafts (S-1056, S-1057), six stories widened, and one split proposed (S-1035)

On wip/kanban/epics/E-0043-each-step-the-operator-is-told-to-take-is-a-button-that-takes-it-and-the-action.md.

## Entries

### 2026-12-23T21:05:41Z planner-E-0043
**Recommended: keep the plan below, and split S-1035 in two (proposal 1).**

I revisited E-0043 for TH-1582, which you confirmed on 2026-12-23.

## What changed

| Story | Change | Forecast |
|-------|--------|----------|
| S-1033 | Group 2b: added rows A12 and B66–B73 (`jobwait.go`, `kluster_requests.go`, and the `kluster.go` refusals). Added criterion 5 and task T-4482. | 1h15m → 1h45m |
| S-1034 | Group 2c: added rows A31, B52–B54, B58, B59, B85, and B86 (`mergequeue/bisect.go`, `orchestrate_hold.go`, `merger.go`, `forgemerge.go`, `resolvejob.go`). Added criterion 5 and task T-4483. | 1h30m → 2h |
| S-1035 | Group 2d: added about thirty refusals from seven `flai/cmd` commands, `preview/accept.go`, the merge queue, and four host API files. Every write now returns the actions its command emitted. Added criterion 4 and tasks T-4492 to T-4496. | 1h45m → 3h30m |
| S-1037 | Group 2f: added `HostAgentNotice.svelte` (rows C47 and C48). Added criterion 3 and task T-4497. | 1h15m → 1h30m |
| S-1043 | Group 3: this story gets every `flai stream open` row, but its plan covered only B17, B19, and B56. Added the other ten rows (A23, B21, B27, B28, B31, B60, B64, B65, B71, B73), criterion 3, tasks T-4498 and T-4499, and S-1035 in `after`. | 1h30m → 2h15m |
| S-1046 | Group 3, row A18: added `flai/internal/serve/mergequeue.go` to the story and to T-4450. Criteria unchanged. | 1h45m, unchanged |
| **S-1056** (new draft) | Group 5a: refusals flai serve gives when it cannot start, restart, or commit an agent (B41, B43, B44, B45 deny-protected part, B46, B48–B51, B75). | 1h15m |
| **S-1057** (new draft) | Group 4a: flai serve writes a container story's worktree pointers itself before the close-out, in place of `git worktree repair` (A30). | 50m |

On the finalized stories I added one criterion each, for the rows TH-1582 gave them. I rewrote none of their existing criteria. On S-1046 I changed only touches.

## Order and `after`

1. S-1030 (in progress).
2. S-1031 after S-1030. S-1057 after S-1030: it reads the shell list and row A30's place.
3. S-1032, S-1033, S-1034, and S-1035, each after S-1031: they read its action type.
4. S-1036, S-1037, and S-1038 after S-1032. S-1036 is also after S-1035.
5. S-1056 after S-1031 and S-1035: it reads how a command's refusal carries its actions, through `agent.start`, `agent.restart`, and `agent.commit`.
6. S-1043 after S-1031, S-1032, and S-1035: it reads S-1035's refusal actions for B21, B27, B28, and B31.
7. S-1039 to S-1042 and S-1044 to S-1046, as planned. S-1047 last.

## Tasks of the new and widened stories, by layer

- **S-1056:** T-4484 | T-4485, T-4486 | T-4487 | T-4488
- **S-1057:** T-4489 | T-4490, T-4491
- **S-1033:** T-4392 | T-4393, T-4394, T-4395 | T-4482 | T-4396
- **S-1034:** T-4397 | T-4398 to T-4401, T-4483 | T-4402
- **S-1035:** T-4403, T-4404, T-4405 | T-4406, T-4492, T-4493, T-4494, T-4495 | T-4496 | T-4407
- **S-1037:** T-4413, T-4497 | T-4414, T-4415 | T-4416
- **S-1043:** T-4439 | T-4440, T-4441 | T-4498, T-4499 | T-4442

## Assumptions

- **S-1057 keeps ADR-0274's guard.** flai serve writes the pointers from paths it already knows, and runs no git on what the container wrote. It does this only while no container of the story runs, and logs what it found. A change during the job still refuses. No new ADR: `design/system/flai-cli.md` records the behaviour. The `git worktree repair` refusals in `storygit/mounts.go` (a registration that is missing) are not row A30 and stay.
- **S-1056 draws no buttons of its own.** S-1036's `Refusal.svelte` draws them on the agent pages it already changes.
- **The `flai stream open` part of any row belongs to S-1043.** S-1033, S-1034, and S-1035 leave it.
- **`--without-kluster` keeps its own reason**, ADR-0385 § 4, as TH-1582 settled.
- **Cost of delay:** every story still has none. TH-1580 (`time_lost_per_cycle: 3h` on E-0043) still awaits you. Each value follows once it is set.

## Proposals

1. **Split S-1035** (recommended). Widened, it holds 52 touches and a 3h30m forecast, about twice a story's size. Proposed split:
   - S-1035 keeps the host API's refusals and `flai accept`: T-4403 to T-4407, T-4495, and T-4496.
   - A new story takes the refusals of the other `flai` commands, the preview, and the merge queue: T-4492, T-4493, and T-4494.

   The new story would be after S-1035, since it reuses T-4404's way of emitting actions. I have not drafted it. Answer **split** and I draft it and move the three tasks; answer **keep** and S-1035 stays as it is.
2. **No story to drop or merge.** S-1039 to S-1047 keep their places from TH-1582 group 3.

### 2026-12-23T21:07:55Z orchestrator (recommendation)
**Recommended: keep the revisited plan, and answer split for S-1035, with two `after` links added.**

**Why the plan fits:**

- It does what you confirmed on TH-1582 (D-0786): it widens S-1033, S-1034, S-1035, and S-1037 for groups 2b, 2c, 2d, and 2f, drafts S-1057 for 4a and S-1056 for 5a, and drafts nothing for 4d.
- On the finalized stories the planner added one criterion each and rewrote no existing criterion. D-0786 asked for those stories to be widened.
- Each `after` it adds names an output the story reads. S-1043 reads S-1035's refusal actions. S-1056 reads how a command's refusal carries its actions. S-1057 reads S-1030's shell list.

**Why split S-1035:**

- Widened, S-1035 has 52 touches and a 3h30m forecast. Before, it had 1h45m. The rule is to split a story that will not fit before it starts, not after. D-0786 split group 5a off S-1034 for the same reason.
- The cut is clean. S-1035 keeps the host API's refusals and `flai accept` (T-4403 to T-4407, T-4495, T-4496). The new story takes the other commands, the preview, and the merge queue (T-4492, T-4493, T-4494), and it waits for S-1035 because it reuses T-4404's way of emitting actions.

**Two links the split needs, which the planner should add when it drafts the new story:**

1. **S-1043 after the new story.** Row B21 is `flai/cmd/kluster.go`, and it moves with T-4493. S-1043 reads that refusal's actions.
2. **S-1047 after the new story.** The guard reads the refusal texts of `flai move`, `release`, `upgrade`, `verify`, `stream`, `kluster`, and `test`, the preview, and the merge queue. After the split, those texts are converted in the new story, not in S-1035.

S-1036 and S-1056 stay after S-1035 alone. They read the refusal data and the command emission that S-1035 keeps.

**Alternative:** keep S-1035 whole. It runs as one story of about two sessions, and S-1043, S-1047, and S-1056 keep their links as they are.

**Still open:** TH-1580. Until you set E-0043's input, no story of the epic has a value, and S-1056 and S-1057 cannot be finalized.

Source: design/conventions/work-management.md

### 2026-12-25T21:08:07Z flai serve
Confirmed the recommendation of 2026-12-23T21:07:55Z orchestrator after 48h with no answer from the operator (orchestration.permissions.confirm_after).

Source: design/conventions/work-management.md

### 2026-12-30T00:24:59Z orchestrator
Resolved: S-1073 was accepted
