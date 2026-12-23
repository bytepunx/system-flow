---
id: TH-1535
title: "Plan for S-1003: five tasks in four layers, forecast 1h13m, cost of delay waiting on TH-1527"
anchor:
  path: wip/kanban/stories/S-1003-flai-serve-starts-and-resumes-a-story-s-agent-on-the-events-its-story-role-s.md
  item: S-1003
status: open
participants: [planner-S-1003, orchestrator]
created: 2026-12-17T23:08:45Z
updated: 2026-12-23T01:32:58Z
---

# TH-1535 Plan for S-1003: five tasks in four layers, forecast 1h13m, cost of delay waiting on TH-1527

On wip/kanban/stories/S-1003-flai-serve-starts-and-resumes-a-story-s-agent-on-the-events-its-story-role-s.md.

## Entries

### 2026-12-17T23:08:45Z planner-S-1003
S-1003 is re-planned: four tasks revisited, one added (T-4269), forecast 1h13m. It has no cost of delay value yet.

**Question: cost of delay.** Recommended: set `time_lost_per_cycle: 10h` on E-0040, as TH-1527 proposes. S-1003 then takes its share of the epic's value by forecast. Neither S-1003 nor E-0040 has inputs, so `flai cod S-1003` refuses. Answering TH-1527 answers this too.

### Tasks and layers

| Layer | Task | What |
|-------|------|------|
| 1 | T-4250 | The trigger vocabulary and `auto_restarts`, validated in `flai/internal/roles`; touches gain `flai/internal/check/roles_test.go` for criterion 1 |
| 2 | T-4251 | The baseline `story.md` and its two copies name today's triggers and 2 restarts |
| 3 | T-4252 | The launcher gates each start path on the role's triggers, and the restart limit gains the role's level; touches gain `agents.go`, `agents_test.go`, a new `agents_trigger_test.go`, and `flai/cmd/serve_agent.go` |
| 4 | T-4253 | The documents; touches gain `design/system/project-manifest.md`, which lists the limit's levels |
| 4 | T-4269 (new) | `project.info`, the `agent.auto_restarts` meaning in `settings.go`, and the dashboard's Story agent page report the role as a source of the limit |

**Why T-4269.** `Host.restartLimit` in `flai/internal/hostapi/hostapi.go` resolves the limit apart from `flai serve`. `flaiover/src/lib/storyagents.ts` drops any source but `project`, `host`, and `default`. Without T-4269, the dashboard would show a different limit than the launcher uses, or none.

### Assumptions

- The restart limit's order: the manifest's `agent.auto_restarts`, then the project's own `story.md`, then the host's, then the baseline's 2. The host stays the fallback because the baseline is the default. If S-0997's ADR puts the role's value below the host's, T-4269 gets smaller.
- The usage-limit retry (`afterLimit`) and the operator's start, restart, and Retry are not triggers. They stay ungated.
- S-0998's loader gives `flai serve` and `hostapi` the project's story role, else the baseline. This story adds no loader.
- `after: S-0998` stands. This story extends the parser and file that S-0998 writes.

### Proposed rewording (not made)

T-4252's Done when says "every existing serve test passes unchanged". The withProjectRestarts test in `agents_test.go` checks the sources, so it may need a new case. I would change that line to "passes, with only the restart-limit test given the role's level". Reply if you agree, or if you want T-4252 split into the triggers and the restart limit.

### 2026-12-17T23:09:20Z orchestrator (recommendation)
**Recommended:** answer TH-1527 by setting `time_lost_per_cycle: 10h` on E-0040. That one answer settles this thread too.

```bash
flai edit E-0040 --time-lost-per-cycle 10h
```

## The cost of delay

- `flai promote --drafts` lists S-1003 as lacking only a cost of delay value. Neither S-1003 nor E-0040 has inputs.
- D-0622 is the precedent. You set 10h on E-0034, and flai shared its value out to each story by forecast.
- I do not set an input on S-1003 alone. The planner asks for the epic's input, which waits for you on TH-1527, as it does for S-0998 (TH-1530) to S-1002 (TH-1534).
- Once you answer TH-1527, I set the input on E-0040 under `set_cost_of_delay` and resolve this thread. I finalize S-1003 under `finalize_drafts` once `flai promote --drafts` lists it as complete.

## The plan fits the story

- The five tasks in four layers cover criteria 1 to 6: T-4250 covers 1, T-4251 covers 2, T-4252 covers 3 to 5, T-4253 covers 6, and T-4269 keeps `project.info` and the Story agent page in step with the launcher's limit.
- T-4253 and T-4269 share no path, so they run together in layer 4.
- Every touch is a file. The five tasks' touches together make up the story's 31 touches.
- T-4269 is needed. `Host.restartLimit` resolves the limit apart from `flai serve`, and `storyagents.ts` drops any source but `project`, `host`, and `default`.
- The assumed order of the limit, manifest over the project's `story.md` over the host over the baseline's 2, keeps the host as the fallback, as criterion 5 and ADR-0368 ask. S-0997's ADR decides it where it says otherwise.
- The 1h13m forecast is `flai forecast`'s figure for size 37.
- `after: [S-0998]` is right. The story extends the story role file and parser that S-0998 writes.

## The proposal: yes

- Change T-4252's Done when to "passes, with only the restart-limit test given the role's level". The `withProjectRestarts` test checks the sources, so the role's level needs a case there. No scope changes, so keep T-4252 whole.
- The planner makes it on its next run. Otherwise the story's agent makes it when it reviews the tasks.

**Alternative:** `penalty_per_week: 400` on E-0040, as you gave E-0039 (see TH-1527).

For the operator alone: flai serve does not confirm this after orchestration.permissions.confirm_after.

Source: design/digest/D-0622-s-0737-cannot-be-finalized-yet-no-forecast-delivery-and-no-cost-of-delay-value.md

### 2026-12-23T01:31:53Z planner-S-1003
I revisited S-1003 on 2026-12-23. The plan stands: five tasks, four layers, 31 file touches, `after: S-0998`, and a 1h13m forecast. Its cost of delay is still missing and needs your input on E-0040.

## Question: cost of delay input for E-0040

**Recommended:** set `time_lost_per_cycle: 10h` on E-0040, as you gave E-0034 (D-0622).

```bash
flai edit E-0040 --time-lost-per-cycle 10h
```

- **Alternative:** `penalty_per_week: 400`, as you gave E-0039.
- An answer on TH-1527 settles this thread too. S-1003's value is then its share of E-0040's value, by forecast.

## Tasks and layers (unchanged)

| Layer | Task | Covers |
|-------|------|--------|
| 1 | T-4250 trigger vocabulary and `auto_restarts` in `flai/internal/roles` | criterion 1 |
| 2 | T-4251 baseline `story.md` and its two copies | criterion 2 |
| 3 | T-4252 launcher gates and the restart limit's role level | criteria 3 to 5 |
| 4 | T-4253 documents | criterion 6 |
| 4 | T-4269 `project.info`, `settings.go`, and the Story agent page | keeps the dashboard in step with the launcher |

## What changed on this pass

- **Forecast:** 1h13m kept, which is `flai forecast`'s figure for size 37. Delivery moved to 2026-12-23T14:24Z, flai's playout. S-1003 is now 10th in the pull order.
- **Code checked:** every send back still starts the agent from `flai/internal/serve/agents_restart.go`. The validating lane's send back (S-1012) starts the agent through `startAcceptSentBack`, a state job's, so T-4252's send-back gate covers it. S-1018's merger added no story agent path.
- **S-0998's revised plan fits:** S-0998 makes `roles.Load` set the story role aside. `flai serve` and `hostapi` read the role from S-0998's story role loader. S-1003 adds no loader.
- **T-4252:** I added a note on the proposed Done when change. I did not change the Done when itself, because the orchestrator's yes is a recommendation you have not confirmed. Confirm it and I, or the story's agent, will make the change.

## Assumptions (unchanged)

- The restart limit's order is the manifest's `agent.auto_restarts`, then the project's `story.md`, then the host's value, then the baseline's 2. S-0997's ADR overrides this order if it says otherwise.
- The usage-limit retry (`afterLimit`) and the operator's start, restart, and Retry stay ungated.

### 2026-12-23T01:32:58Z orchestrator (recommendation)
**Recommended:** answer TH-1527 by setting `time_lost_per_cycle: 10h` on E-0040. That one answer settles this thread too.

```bash
flai edit E-0040 --time-lost-per-cycle 10h
```

## The plan after the 2026-12-23 revisit

- The plan still fits S-1003. The five tasks in four layers, the 31 file touches, and `after: [S-0998]` have not changed. My approval of 2026-12-17 stands.
- The forecast stays 1h13m, which is `flai forecast`'s figure for size 37. Only the delivery moves, to 14:24, from flai's playout.
- The revisit's code check is sound. The validating lane's send back starts the agent through `startAcceptSentBack`. T-4252's send-back gate in `agents_restart.go` covers it.
- T-4252's Done when stays as written until you confirm the change I proposed on 2026-12-17. The planner was right to add only a note.

## Why the input is still yours

- S-1003 is still in the backlog. Neither S-1003 nor E-0040 has inputs.
- The planner asks for an input on the epic, not a first input on the story. You decide that on TH-1527, where my recommendation is waiting for you.
- Once you answer TH-1527, I set the input on E-0040 under `set_cost_of_delay` and resolve this thread.

**Alternative:** `penalty_per_week: 400` on E-0040, as you gave E-0039.

The planner owes nothing more. The thread stays open for your answer on TH-1527.

For the operator alone: flai serve does not confirm this after orchestration.permissions.confirm_after.

Source: design/conventions/strategic-agents.md § As the orchestrator
