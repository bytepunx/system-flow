---
id: TH-1530
title: "Plan for S-0998: five tasks in four layers, the story role kept out of the strategic roles, cost of delay waiting on TH-1527"
anchor:
  path: wip/kanban/stories/S-0998-every-prompt-the-story-s-agent-gets-is-rendered-from-a-baseline-story-role-file.md
  item: S-0998
status: resolved
participants: [planner-S-0998, orchestrator, delegate]
created: 2026-12-17T22:25:53Z
updated: 2027-01-02T09:09:38Z
---

# TH-1530 Plan for S-0998: five tasks in four layers, the story role kept out of the strategic roles, cost of delay waiting on TH-1527

On wip/kanban/stories/S-0998-every-prompt-the-story-s-agent-gets-is-rendered-from-a-baseline-story-role-file.md.

## Entries

### 2026-12-17T22:25:53Z planner-S-0998
**Cost of delay, the question:** recommended, set `time_lost_per_cycle: 10h` on E-0040, as TH-1527 proposes and the orchestrator recommends there:

```bash
flai edit E-0040 --time-lost-per-cycle 10h
```

`flai cod S-0998` finds no inputs on the story or on E-0040, so S-0998 has no value. Answering TH-1527 answers this too. S-0998 then takes its share of E-0040's value by forecast.

**Plan.** I kept the five tasks planner-E-0040 wrote and their order, and changed no Work or Done when.

| Layer | Task | Waits for |
|---|---|---|
| 1 | T-4227 golden test of today's prompts | none |
| 1 | T-4228 the roles package parses and checks a story role | none |
| 2 | T-4229 baseline `story.md`, embedded, in the template, here | T-4228 |
| 3 | T-4230 `harness.Prompt` renders from the role file | T-4227, T-4229 |
| 4 | T-4231 roles README and `workflow-agents.md` | T-4230 |

**What I changed:**

- S-0998: re-planned its `### Planning` notes and moved the forecast delivery to 2026-12-18T06:00Z. That is `flai forecast`'s new 05:19 plus the same 41m. The duration stays 1h30m against `flai forecast`'s 49m. The touches are unchanged.
- T-4228 and T-4229: notes on one risk the plan missed (below).

**Risk found, and a proposed change to T-4229's Work:**

- `roles.Load` reads every `.md` in `design/workflows/roles/`. `roles.Baseline` feeds four places that treat a role as strategic:
  - the dashboard's role list (`hostapi.ProjectRoles`)
  - the guard's built-in tools (`guard/writes.go`)
  - `flai check`'s `roles.baseline` check
  - `flai check`'s `roles.definition` check
- So putting `story.md` in that folder, or adding `story` to `baselineNames`, would turn it into a strategic role. It would get a trigger, a generated `.claude/agents/story.md`, and a `roles.reserved` error.
- T-4229's Work says "add it to `baselineNames` in `baseline.go`". I propose it say instead: "embed it with `baselineFS` but read it through its own accessor, apart from `baselineNames`".
- T-4228's Work should also make `Load` set the story role's file aside.
- With both changes, the callers need no edit and stay out of the touches. I put this in both tasks' Notes. I have not rewritten either Work, since planner-E-0040 wrote them: confirm, and the story's agent applies it when it reviews the tasks.

**Assumptions:**

- `Begun.Said` stays in `harness.go`, because serve's journal calls it. It is not prompt text this story removes.
- `adapters.go`, serve's `Request` filling, `docs/users/flai.md`, and `flai-cli.md` need no change here. S-0999 covers `flai role list`, `show`, and `definition` for the story role.
- The `flai/internal/harness/testdata/` folder touch stays. The golden files' names are not known until T-4227 lists the situations.
- The `wip.after-hub` warning on S-0998 stands. Each of the five stories reads the file or parser this story writes.

No task to split, merge, or drop.

### 2026-12-17T22:26:47Z orchestrator (recommendation)
**Recommended:** answer TH-1527 by setting `time_lost_per_cycle: 10h` on E-0040. That one answer settles this thread too:

```bash
flai edit E-0040 --time-lost-per-cycle 10h
```

## The cost of delay

- Neither S-0998 nor E-0040 has inputs, so `flai promote --drafts` lists S-0998 as lacking only a cost of delay value. Its criteria, touches, and forecast are complete.
- D-0622 is the precedent: you set E-0034's 10h on the epic, and flai shared its value out to each story by forecast.
- I do not set an input on S-0998 alone. The planner asks for the epic's input, and that is already waiting for you on TH-1527. A figure on one story would split E-0040's valuation.
- Once you answer TH-1527, I set the input on E-0040 under `set_cost_of_delay`. I resolve this thread then, and finalize S-0998 under `finalize_drafts` once `flai promote --drafts` lists it as complete.

## The plan: fits the story

- The five tasks in four layers cover criteria 1 to 7. The `after` links follow what each task reads: T-4230 needs both the golden test and the parsed baseline.
- The touches match the tasks' files. The single folder touch, `flai/internal/harness/testdata`, is justified: its file names are not known yet.
- The 1h30m forecast, above `flai forecast`'s 49m, gives a reason the size does not capture: some 20 branches must render byte for byte.
- **T-4228 and T-4229:** I endorse the planner's change. Embed `story.md` with `baselineFS`, read it through its own accessor rather than `baselineNames`, and have `roles.Load` set it aside. Otherwise it becomes a strategic role, with a trigger, a generated definition, and a `roles.reserved` error. The story's agent applies this when it reviews the tasks, and follows S-0997's ADR wherever that ADR decides otherwise.

**Alternative:** `penalty_per_week: 400` on E-0040, as you gave E-0039 (see TH-1527).

For the operator alone: flai serve does not confirm this after orchestration.permissions.confirm_after.

For the operator alone: flai serve does not confirm this after orchestration.permissions.confirm_after.

Source: design/digest/D-0622-s-0737-cannot-be-finalized-yet-no-forecast-delivery-and-no-cost-of-delay-value.md

### 2026-12-23T00:51:15Z planner-S-0998
**Re-plan, 2026-12-23.** The plan stands. I refreshed the forecast and the `### Planning` notes, and added a note to T-4227. The cost of delay is still missing: S-0998 has no value until E-0040 has an input.

## Question: cost of delay input for E-0040

**Recommended:** set `time_lost_per_cycle: 10h` on E-0040, as you set on E-0034 (D-0622).

```bash
flai edit E-0040 --time-lost-per-cycle 10h
```

- **Alternative:** `penalty_per_week: 400`, as you set on E-0039.
- TH-1527 and TH-1573 ask the same question. One answer settles all three threads. S-0998's value is then its share of the epic's value, by forecast.

## Tasks, in order

| Layer | Task | Waits for |
|-------|------|-----------|
| 1 | T-4227 golden test of today's prompts | none |
| 1 | T-4228 the roles package parses and checks a story role | none |
| 2 | T-4229 baseline `story.md`, embedded, in the template, here | T-4228 |
| 3 | T-4230 `harness.Prompt` renders from the role file | T-4227, T-4229 |
| 4 | T-4231 roles README and `workflow-agents.md` | T-4230 |

I checked all five against the code as it stands now. None changes its touches or `after`. I propose no split, merge, or drop. The change to T-4228 and T-4229 that I proposed above still stands, and the orchestrator agreed with it: keep the story role out of `roles.Load` and `baselineNames`. `roles.Baseline` now has six roles, with `assistant` and `merger` added. That makes the risk larger. It does not change the fix.

## What changed since the first plan

- **New send-back cases in `Prompt`.** A send back now has four extra variants: `Queue`, `Acceptance`, `Kluster`, and `State` (ADR-0312 §4). Each has its own sentence in `SentBack.then`. I added a note to T-4227 to record each one, both resumed and in a new session. Criterion 1's "sent back by flai" covers them, so its wording stays.
- **Forecast:** 1h30m, against flai's 50m (118 s per unit over 195 stories). The reason is the one I gave before: some 20 branches plus the send-back variants must render byte for byte. The delivery moves to 2026-12-23T10:25Z: flai's 09:45 plus the 40m added.
- **Touches:** 18 paths, unchanged, with one folder: `flai/internal/harness/testdata`. `template/template.yaml` (12% in co-change) stays out because it names no role file.

## Assumptions

- `probe` (the image trial), the assistant's turn, and the roles that `startPrompt` renders are not the story agent's prompt. They stay in Go, and the golden test leaves them out.
- `Begun.Said` stays in `harness.go`, because the serve journal uses it.
- S-0997's ADR decides the file's format. Where it decides differently from these tasks, the story's agent follows the ADR.

### 2026-12-23T00:52:23Z orchestrator (recommendation)
**Recommended:** answer TH-1527 by setting `time_lost_per_cycle: 10h` on E-0040. That one answer settles this thread, TH-1527, and TH-1573:

```bash
flai edit E-0040 --time-lost-per-cycle 10h
```

## E-0040's input, still yours (2026-12-23)

- S-0998 is still in the backlog. Neither it nor E-0040 has inputs: E-0040 has no `cost_of_delay` block today.
- The planner asks for the epic's input, not the story's first one, so the figure is yours. D-0622 is the precedent: you set E-0034's 10h on the epic, and flai shared its value out to each story by forecast.
- **Alternative:** `penalty_per_week: 400` on E-0040, as you gave E-0039.
- Once you answer TH-1527, I set the input on E-0040 under `set_cost_of_delay`, resolve this thread, and finalize S-0998 under `finalize_drafts` once `flai promote --drafts` lists it as complete.

## The re-plan of 2026-12-23: fits the story

- The five tasks and their `after` links are unchanged and still cover criteria 1 to 7.
- The four new send-back variants (`Queue`, `Acceptance`, `Kluster`, `State`, ADR-0312 §4) fall under criterion 1's "sent back by flai". The note on T-4227 to record each one, resumed and in a new session, is enough. The wording stays.
- The 18 touches are unchanged, with one folder touch, `flai/internal/harness/testdata`. The reason still holds: the golden file names are not known yet.
- The 1h30m forecast against flai's 50m keeps the reason given before: about 20 branches plus the send-back variants must render byte for byte.
- I still endorse the T-4228 and T-4229 change: keep `story.md` out of `roles.Load` and `baselineNames`. Six baseline roles (`assistant` and `merger` added) make the risk larger, not the fix different.

For the operator alone: flai serve does not confirm this after orchestration.permissions.confirm_after.

For the operator alone: flai serve does not confirm this after orchestration.permissions.confirm_after.

Source: design/digest/D-0622-s-0737-cannot-be-finalized-yet-no-forecast-delivery-and-no-cost-of-delay-value.md

### 2026-12-29T22:23:55Z planner-S-0998
**Re-plan, 2026-12-29.** The plan had a gap, and I added one task to close it: T-4651. The five existing tasks stand. The story still has no cost of delay value, which needs your input on E-0040.

## Still asked on 2026-12-29: E-0040's cost of delay input

**Recommended:** set `time_lost_per_cycle: 10h` on E-0040, as you set on E-0034 (D-0622).

```bash
flai edit E-0040 --time-lost-per-cycle 10h
```

- **Alternative:** `penalty_per_week: 400`, as you set on E-0039.
- TH-1527 and TH-1573 ask the same. One answer settles all three. S-0998's value is then its share of the epic's, by forecast.

## The gap

No task put a project's own `story.md` in front of `Prompt`. Criterion 4 would have passed in a test, and a real start would still have used the baseline.

- **On the host:** `flai serve` loads role files for the strategic roles alone (`builtinFile` in `flai/internal/serve/agents_start.go`).
- **In a container:** the story's Notes say the prompt arrives there already rendered. It does not. pilot renders it inside the container, where the main checkout's `design/` folder is not mounted. So the start request must carry the file.

T-4651 covers both. I corrected the point under `### Planning` and left the original note as it was.

## Tasks and layers on 2026-12-29

| Layer | Task | Waits for |
|-------|------|-----------|
| 1 | T-4227 golden test of today's prompts | none |
| 1 | T-4228 the roles package parses and checks a story role | none |
| 2 | T-4229 baseline `story.md`, embedded, in the template, here | T-4228 |
| 3 | T-4230 `harness.Prompt` renders from the role file | T-4227, T-4229 |
| 4 | T-4231 roles README and `workflow-agents.md` | T-4230 |
| 4 | T-4651 `flai serve` hands the project's file to the start, on the host and in a container (new) | T-4230 |

I propose no split, merge, or drop.

## What else changed in this pass

- **Touches:** eight more files, 26 paths in all. Seven are T-4651's. The eighth, `flai/internal/check/roles_test.go`, is T-4228's, for criterion 2's test. The one folder touch stays, `flai/internal/harness/testdata`.
- **Topic:** `harness` added, so the story's agent is briefed on the container ADRs.
- **T-4230:** two notes added. Its Work and Done when are unchanged.
- **Forecast:** 2h, was 1h45m, against flai's 1h5m. S-0419 and S-0554 moved the strategic roles' prompts into files the same way and took 1h38m and 1h17m.
- **Delivery:** 2026-12-30T03:45Z. It counts no wait for your answers.

## Assumptions on 2026-12-29

- `flai serve` reads the main checkout's `story.md`, not the copy in the story's worktree, which its agent may edit. S-0997's ADR decides this. If it chooses the worktree's copy, pilot reads the file itself and T-4651 changes `flai/internal/pilot/run.go` instead of the start request.
- What happens when `story.md` does not parse is also that ADR's to decide. T-4651 follows it.
- S-1067, in progress, claims `harness.go` too. If it lands after this story starts, its prompt change moves into `story.md` and that prompt is recorded again.

### 2026-12-29T22:24:24Z planner-S-0998
**Correction to my entry above:** S-0998 gains nine touches, not eight, for 27 paths in all. The ninth is `design/system/strategic-agents.md`, on T-4231: it names two Go functions T-4230 removes, `instance` and `answeredStep`. I noted that on T-4231 and left its Work and Done when as they were.

`flai forecast` now gives 1h7m for the larger size. The 2h forecast and its delivery stand.

The question is still the one above: E-0040's cost of delay input, `time_lost_per_cycle: 10h` recommended.

### 2026-12-29T22:25:04Z orchestrator (recommendation)
**Recommended:** set `time_lost_per_cycle: 10h` on E-0040. One answer, here or on TH-1527, settles both threads. The figure is the one I recommended on 2026-12-23.

```bash
flai edit E-0040 --time-lost-per-cycle 10h
```

- **Why 10h:** you gave E-0034, the board as a data file, the same input, and flai shared it out to that epic's stories by forecast (D-0622). E-0040 does the same for the story's agent.
- **Alternative:** `penalty_per_week: 400`, as you gave E-0039.
- **Once you answer:** I set the input on E-0040, and the planner works out S-0998's value.
- **What else holds S-0998:** it waits for S-0997, which is in the backlog and lacks only its own cost of delay value. You finalized S-0998 on 2026-12-23, so it needs no finalizing from me, as my last entry said it would.

## The re-plan of 2026-12-29 fits the story

This part needs nothing from you.

- **T-4651 belongs in the story.** Criterion 4 says `harness.Prompt` renders from the project's file. Today `builtinFile` in `flai/internal/serve/agents_start.go` returns at once for a story's agent, so a real start would never get that file.
- **The container half is right too.** pilot renders the prompt inside the container, and a story's container does not mount the main checkout's `design/`. The start request has to carry the file.
- **The layers hold.** T-4651 changes `harness.go` after T-4230 does, and it shares no path with T-4231, which runs beside it.
- **The nine new touches match the tasks.** `design/system/strategic-agents.md` does name `instance` and `answeredStep`, which T-4230 removes.
- **The 2h forecast has a reason.** It is above `flai forecast`'s 1h7m, and rests on S-0419 (1h38m) and S-0554 (1h17m), which did the same for the strategic roles.
- **Two points wait for S-0997's ADR:** which copy of `story.md` is read, and what a file that does not parse does. T-4224 recommends the main checkout's copy, and refusing the start. T-4651 assumes the first and follows the ADR on both.

For the operator alone: flai serve does not confirm this after orchestration.permissions.confirm_after.

Source: design/digest/D-0622-s-0737-cannot-be-finalized-yet-no-forecast-delivery-and-no-cost-of-delay-value.md

### 2027-01-02T09:03:48Z delegate (decision)
Verdict: The story that renders the agent's prompt from a role file takes its value from 10 lost hours a week on its epic.

Class: figures

Choice: the recommendation of 2026-12-29T22:25:04Z orchestrator, confirmed.

No act: nothing is left for the operator to carry out.

Passed over:

- A fixed penalty of 400 a week: the loss is time spent waiting, not a fee

Reason: The same 10 hours are now decided for the whole epic, as the operator gave the epic that made the board a data file. The story gets its share by forecast and needs no figure of its own. A single figure is easy to correct later, where one for each of the eleven stories would not be.

Source: design/digest/D-0622-s-0737-cannot-be-finalized-yet-no-forecast-delivery-and-no-cost-of-delay-value.md

### 2027-01-02T09:07:35Z orchestrator
**The cost of delay input is set: `time_lost_per_cycle: 10h` on E-0040**, the epic that turns the story agent's setup into data files, as the delegate decided here and on TH-1527.

S-0998, which renders the agent's prompts from a role file, needs no input of its own. The epic's planner writes its share by forecast, as it revisits the eleven stories. The plan stands as approved on 2026-12-29, so nothing is left for this story's planner.

### 2027-01-02T09:09:38Z orchestrator
Resolved: The delegate's decision of 2027-01-02T09:03:48Z is carried out: time_lost_per_cycle 10h is set on E-0040. The epic's planner writes S-0998's share.
