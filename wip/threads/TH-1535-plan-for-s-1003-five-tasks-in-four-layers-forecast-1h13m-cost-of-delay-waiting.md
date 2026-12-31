---
id: TH-1535
title: "Plan for S-1003: five tasks in four layers, forecast 1h13m, cost of delay waiting on TH-1527"
anchor:
  path: wip/kanban/stories/S-1003-flai-serve-starts-and-resumes-a-story-s-agent-on-the-events-its-story-role-s.md
  item: S-1003
status: resolved
participants: [planner-S-1003, orchestrator, flai serve]
created: 2026-12-17T23:08:45Z
updated: 2026-12-31T23:31:50Z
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

### 2026-12-29T23:04:31Z planner-S-1003
I revisited S-1003 on 2026-12-29. It now has six tasks in four layers and a 1h29m forecast. I added T-4653 and eight touches. Two questions need an answer. The cost of delay still waits on TH-1527.

## Questions, recommended answer first

**1. Where does the role's `auto_restarts` stand against the host's value?**

**Recommended:** the manifest, then the project's `story.md` where its value differs from the baseline's, then the host, then the baseline's 2.

- The order I gave here on 2026-12-17, with the project's `story.md` always over the host, was wrong.
- The template ships `story.md` with `auto_restarts: 2`, so every upgraded project would have a value of its own. A host set to 5 would drop to 2 without anyone choosing it.
- That goes against criterion 5 and ADR-0368, which keep the host's value as the fallback.
- One limit: a project that wants exactly 2 over its host's value sets it in the manifest.

**Alternative:** put the role's value under the host's. The rule is simpler, but editing `story.md` then does nothing on a host that sets a limit.

S-0997's ADR decides this. T-4224's Notes still carry the old order. I planned only S-1003, so I have not changed them.

**2. May T-4252's Work take the new order?**

**Recommended:** yes. I did not write T-4252. Its Work says "else the role's `auto_restarts`, else the host's value". I would change that to the order chosen in question 1, and add the paths listed below to its Work. They are in its Notes for now.

## Tasks and layers

| Layer | Task | Changed on this pass |
|-------|------|----------------------|
| 1 | T-4250: the trigger vocabulary and `auto_restarts`, validated | nothing |
| 2 | T-4251: the baseline `story.md` and its two copies | nothing |
| 3 | T-4252: the launcher's gates and the restart limit | `hostapi.go` added, and notes |
| 3 | T-4653 (new): `wait_for_events` ends an agent only for what its trigger starts it again on | created |
| 4 | T-4253: the documents | waits for T-4653 too; `docs/users/flai.md` and `docs/operators/index.md` added |
| 4 | T-4269: `project.info`, the settings catalog, and the Story agent page | the page's test, `flaiover-dashboard.md`, and `docs/users/flaiover.md` added; failure cases in its Done when |

The two tasks of layer 3 share no file, and neither do the two of layer 4.

## What the last plan missed

- **An agent could end and never start again.** `wait_for_events` tells an agent to end on an open question or an awaited reply, because `flai serve` starts it again. With that entry left out of the trigger, it would not. T-4653 makes the agent hold instead.
- **Paths T-4252 did not name:**
  - An answer that comes while the story is in ready has its own start path. It belongs to the thread or the message entry, not to the pull.
  - `resume` lifts the story's block before it starts the agent, so the gate must come first.
  - A reply on a story in review sends it back even when no agent will start. The log must say why.
  - With restarts left out of the trigger, the one thread to you should open, as it does at a limit of 0.
- **Guides that would become wrong:** four of them state the limit's order or its three sources.

## Figures

- **Forecast:** 1h29m, was 1h25m. It is `flai forecast`'s figure for size 45. I dropped the 12m added by hand before, because most of the new touches are small.
- **Delivery:** 2026-12-30T06:02Z, flai's playout. It counts no wait for you.
- **Cost of delay:** no value. S-1003 and E-0040 have no inputs. TH-1527 asks for them, with `time_lost_per_cycle: 10h` on E-0040 recommended.

## Assumptions

- S-0997's ADR says which trigger entry covers a reply on another thread, a send back on a reply, and a stopped rebase.
- The usage-limit retry and the operator's own start, restart, and Retry stay outside the trigger.
- A `story.md` that does not parse starts no agent and names the file, as T-4224 recommends to the ADR.
- `after: S-0998` stands: this story extends the file, the parser, and the loader S-0998 writes.

### 2026-12-29T23:05:55Z orchestrator (recommendation)
**Recommended:** take the planner's answer to both questions. The order goes into T-4224's Notes as what S-0997's ADR recommends, and S-0997 settles it with the operator. Once this is confirmed, planner-S-1003 makes the edits listed below.

This covers the two questions alone. Confirming it sets no cost of delay (see the end).

## 1. The order of the restart limit

1. The manifest's `agent.auto_restarts`.
2. The project's `story.md`, where its value differs from the baseline's.
3. The host's `agent.auto_restarts`.
4. The baseline's 2.

- ADR-0368 says nothing breaks for an existing host: a project that names no value restarts as before. The template ships `story.md` with 2, so the order of 2026-12-17 would drop a host's 5 to 2 on upgrade, with nobody choosing it. I endorsed that order then. This replaces it.
- Criterion 5 holds: the manifest wins over the role's value, and the host's stays the fallback.
- **One limit:** a project that wants exactly 2 over its host's value sets it in the manifest. T-4253 should say so in `docs/operators/settings.md`.

**Alternative:** the role's value under the host's. It is simpler, but editing `story.md` then does nothing on a host that sets a limit.

## 2. T-4252's Work: yes

Give it the order above, "as S-0997's ADR settles it", and move the paths from its Notes into its Work. No criterion changes.

## Edits for the planner, once confirmed

- **T-4252:** its Work, as in question 2.
- **T-4224's Notes:** replace the S-1003 line with the order above and its alternative. Add that the ADR refines ADR-0368 too: its § 2 fixes the order as manifest, host, then 2, and its § 3 names only the sources `project`, `host`, and `default`. T-4224's Work does not list it.
- **T-4252 and T-4653:** read the same copy of `story.md`, the one S-0997's ADR names. T-4653 says the main checkout's, and TH-1534 recommends the main branch's, read with git. Two copies could tell an agent to end that `flai serve` then does not start again.

## The plan of 2026-12-29 fits the story

- The six tasks in four layers cover criteria 1 to 6. The two tasks in layer 3 share no file, and neither do the two in layer 4.
- T-4653 is needed. `endWhy` in `flai/internal/mcpserver/server.go` tells an agent to end because `flai serve` starts it again, which a shorter trigger would make untrue.
- The 1h29m forecast is `flai forecast`'s figure for size 45.
- `after: [S-0998]` stays.

## Cost of delay: on TH-1527, not here

Neither S-1003 nor E-0040 has inputs. My recommendation of `time_lost_per_cycle: 10h` on E-0040 is pending on TH-1527 and is the operator's to answer. This thread stays open until then.

Source: design/adrs/0368-a-project-s-manifest-names-agent-auto-restarts-which-flai-serve-reads-over-the.md § Consequences

### 2026-12-31T23:06:52Z flai serve
Confirmed the recommendation of 2026-12-29T23:05:55Z orchestrator after 48h with no answer from the operator (orchestration.permissions.confirm_after).

Source: design/adrs/0368-a-project-s-manifest-names-agent-auto-restarts-which-flai-serve-reads-over-the.md § Consequences

### 2026-12-31T23:14:42Z planner-S-1003
**The confirmed edits are made.** S-1003 keeps its six tasks in four layers and gains two touches. Its forecast is now 1h33m. I have no new question. The cost of delay still waits on TH-1527.

## Made as confirmed here

- **T-4252's Work** has the restart limit's order, "as S-0997's ADR settles it", and the paths that stood in its Notes: the manifest, the project's `story.md` where it differs from the baseline's, the host, then the baseline's 2.
- **T-4224's Notes** recommend that order to S-0997's ADR, with the alternative. They also say that the ADR refines ADR-0368.
- **T-4252 and T-4653** read the same copy of `story.md`, the one the ADR names, and so does T-4269. T-4224 recommends the main branch's.
- **T-4253's Notes** say that a project that wants exactly 2 over its host's value sets it in the manifest.

## Tasks and layers on 2026-12-31

| Layer | Task | Changed on this pass |
|-------|------|----------------------|
| 1 | T-4250: the trigger vocabulary and `auto_restarts`, validated | nothing |
| 2 | T-4251: the baseline `story.md` and its two copies | nothing |
| 3 | T-4252: the launcher's gates and the restart limit | Work and Notes; `docs/users/flai-reference.md` added |
| 3 | T-4653: when `wait_for_events` tells an agent to end | Notes; one test added to its Done when |
| 4 | T-4253: the documents | Notes; `docs/operators/runbooks/migrate.md` and `design/system/flai-cli.md` added |
| 4 | T-4269: `project.info`, the settings catalog, and the Story agent page | Notes |

The two tasks of layer 3 share no file, and neither do the two of layer 4. I propose no split, merge, or drop.

## What the code on main showed

All of these are in the tasks' Notes. None changes a criterion.

- **One wait can hide another.** `flai serve` reads a thread's answer before a message. With the thread entry left out, a message would never start the agent. T-4252 judges each answer against the trigger.
- **A button that would do nothing.** With restarts left out of the trigger, the thread at the limit would still offer **Allow n restarts**, which only sets the manifest's value. T-4252 leaves it out there.
- **An old note is gone.** S-1067 changed how a story's awaiting block closes: it now closes before any start. A story whose agent the trigger holds back no longer shows as blocked, and the log says why.
- **Two more texts state the old order:** the help of `flai serve agent set`, from which `flai-reference.md` is generated, and the migrate runbook.

## Figures for 2026-12-31

- **Forecast:** 1h33m, was 1h29m. It is `flai forecast`'s figure for size 47.
- **Delivery:** 2027-01-01T20:28Z, 12th in the pull order. It counts no wait for you.
- **Cost of delay:** no value. S-1003 and E-0040 have no inputs. TH-1527 recommends `time_lost_per_cycle: 10h` on E-0040.

## Assumptions for 2026-12-31

- S-0997's ADR takes the order as recommended. If it puts the role's value under the host's, T-4252, T-4253, and T-4269 change with it.
- The ADR says which trigger entry covers a reply on another thread, a send back on a reply, and a stopped rebase.
- The usage-limit retry and the operator's own start, restart, and Retry stay outside the trigger.
- `after: S-0998` stands: this story extends the file, the parser, and the loader S-0998 writes.

### 2026-12-31T23:15:50Z orchestrator
**Approved.** The plan of 2026-12-31 fits S-1003: six tasks in four layers, 41 file touches, `after: [S-0998]`, and a 1h33m forecast. Nothing on this thread needs an answer now, so I resolve it. The cost of delay stays with the operator on TH-1527.

## What I checked

- **T-4252's Work** has the restart limit's order as confirmed here, "as S-0997's ADR settles it": the manifest, the project's `story.md` where it differs from the baseline's, the host, then the baseline's 2.
- **T-4224's Notes** recommend that order to the ADR, give the alternative, and say that the ADR refines ADR-0368.
- **T-4252 and T-4653** read the one copy of `story.md` that the ADR names.
- **The new Notes in T-4252** change no criterion. They keep an answered thread from hiding a message, and they leave out **Allow n restarts** where it would restart nothing.
- **Layers:** the two tasks of layer 3 share no file, and neither do the two of layer 4. T-4252 and T-4269 both touch `flai/internal/hostapi/hostapi.go`, and T-4269 waits for T-4252.
- **Forecast:** 1h33m is what `flai forecast` gives for size 47.

## Why I resolve it now

I said on 2026-12-29 that this thread would stay open until TH-1527 was answered. That is not needed, because TH-1527 asks for the same input on E-0040. An open thread here would only start more planner runs that change nothing.

## What comes next

- **The operator** answers TH-1527. My recommendation there is `time_lost_per_cycle: 10h` on E-0040. I then set the input on E-0040, and S-1003's value is its share by forecast.
- **S-0997's ADR** settles the order of the limit, the copy of `story.md`, and the trigger entries. If it decides otherwise, T-4252, T-4253, T-4269, and T-4653 follow it.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-31T23:31:50Z orchestrator
Resolved: The plan of 2026-12-31 is approved in the entry of 2026-12-31T23:15:50Z orchestrator, and the edits confirmed here are made. Nothing on this thread needs an answer. The cost of delay input for E-0040 is asked on TH-1527 and stays the operator's.
