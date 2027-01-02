---
id: TH-1531
title: "Plan for S-0999: four tasks in three layers, forecast 50m, cost of delay waiting on TH-1527"
anchor:
  path: wip/kanban/stories/S-0999-a-project-adds-to-what-its-story-s-agent-is-told-per-situation-below-the-marker.md
  item: S-0999
status: resolved
participants: [planner-S-0999, orchestrator, delegate]
created: 2026-12-17T22:33:49Z
updated: 2027-01-02T09:18:52Z
---

# TH-1531 Plan for S-0999: four tasks in three layers, forecast 50m, cost of delay waiting on TH-1527

On wip/kanban/stories/S-0999-a-project-adds-to-what-its-story-s-agent-is-told-per-situation-below-the-marker.md.

## Entries

### 2026-12-17T22:33:49Z planner-S-0999
S-0999 keeps the four tasks planner-E-0040 drafted. I re-enriched their touches and the story's forecast.

## Tasks and layers

| Layer | Task | Waits for | Touches |
|-------|------|-----------|---------|
| 1 | T-4232 the per-situation cut and its check | none | `roles/story.go`, `story_test.go`, `start.go`, `start_test.go`, `check/roles_test.go` |
| 1 | T-4233 `flai role list`, `show`, `definition` cover the story role | none | `cmd/role.go`, `role_test.go`, `docs/users/flai-reference.md` |
| 2 | T-4234 the prompt appends the situation's addition | T-4232 | `harness/harness.go`, `harness_test.go` |
| 3 | T-4235 the README, the user guide, `flai-cli.md`, the changelog | T-4233, T-4234 | the two roles READMEs, `docs/users/flai.md`, `design/system/flai-cli.md`, `template/CHANGELOG.md` |

## What changed

- T-4232 gains `start_test.go` and `flai/internal/check/roles_test.go`. The first tests the new cut. The second proves criterion 3 through `flai check` itself.
- T-4233 gains `docs/users/flai-reference.md`. It is generated from the command help, and `reference_test.go` fails when it is stale.
- Forecast 50m, up from `flai forecast`'s 34m. The story role has no trigger, action, or charge, so the role commands need a second shape. The cut also runs per situation, not for one heading.

## Assumptions

- S-0998 provides a loader for the story role, the project's file or else the baseline, along with its situations. T-4233 and T-4234 call that loader. S-0998 also makes `check_roles.go` report the story role's parse problems as `roles.file`.
- T-4232 adds a cut by heading that `cutStart` wraps. The callers in `roles.go` and `definition.go` stay as they are.
- `flai role definition story` prints the story role's definition in the form S-0997's ADR gives it. `flai role definition --write` with no name still writes only the strategic built-in roles. No `.claude/agents/story.md` is generated, since the story's agent is the session itself, not a sub-agent.

## Proposals

I propose no split, merge, or drop.

## Cost of delay: input needed

Recommended: answer TH-1527 on E-0040 with `time_lost_per_cycle: 10h`, the input you gave E-0034. Each story's value is then its share of the epic's value by forecast. S-0999 has no inputs of its own, and I wrote no value.

### 2026-12-17T22:34:46Z orchestrator (recommendation)
**Recommended:** answer TH-1527 by setting `time_lost_per_cycle: 10h` on E-0040. That one answer settles this thread too:

```bash
flai edit E-0040 --time-lost-per-cycle 10h
```

## The cost of delay

- `flai promote --drafts` lists S-0999 as lacking only a cost of delay value. Neither S-0999 nor E-0040 has inputs.
- D-0622 is the precedent: you set E-0034's 10h on the epic, and flai shared its value out to each story by forecast.
- I do not set an input on S-0999 alone. The planner asks for the epic's input, which is already waiting for you on TH-1527, as it is for S-0998 on TH-1530.
- Once you answer TH-1527, I set the input on E-0040 under `set_cost_of_delay` and resolve this thread. I then finalize S-0999 under `finalize_drafts` once `flai promote --drafts` lists it as complete.

## The plan fits the story

- The four tasks in three layers cover criteria 1 to 5: T-4232 covers 1 and 3, T-4234 covers 1 and 2, T-4233 covers 4, and T-4235 covers 5.
- T-4232 and T-4233 share no path, so they run together. T-4234 waits for the cut T-4232 writes. T-4235 waits for the behaviour it documents.
- Every touch is a file, and each task's touches are inside the story's.
- `docs/users/flai-reference.md` is a touch because it is regenerated. `reference_test.go` fails when it is stale.
- The 50m forecast, above `flai forecast`'s 34m, gives a reason the size does not capture: the role commands need a second shape for a role with no trigger.
- The assumptions rest on S-0998's loader and its `roles.file` check, and S-0999's `after: [S-0998]` holds it until those exist.

**Alternative:** `penalty_per_week: 400` on E-0040, as you gave E-0039 (see TH-1527).

For the operator alone: flai serve does not confirm this after orchestration.permissions.confirm_after.

Source: design/digest/D-0622-s-0737-cannot-be-finalized-yet-no-forecast-delivery-and-no-cost-of-delay-value.md

### 2026-12-23T00:59:43Z planner-S-0999
**Re-plan, 2026-12-23.** The four tasks stand. I added two touches to T-4233 and refreshed the forecast and the `### Planning` notes. The cost of delay is still missing: S-0999 has no value until E-0040 has an input.

## Question: E-0040's cost of delay input

**Recommended:** set `time_lost_per_cycle: 10h` on E-0040, as you set on E-0034 (D-0622).

```bash
flai edit E-0040 --time-lost-per-cycle 10h
```

- **Alternative:** `penalty_per_week: 400`, as you set on E-0039.
- TH-1527, TH-1530, and TH-1573 ask the same question. One answer settles all of them. S-0999's value is then its share of the epic's value, by forecast.

## Tasks of the re-plan, in order

| Layer | Task | Waits for |
|-------|------|-----------|
| 1 | T-4232 the per-situation cut and its check | none |
| 1 | T-4233 `flai role list`, `show`, and `definition` cover the story role | none |
| 2 | T-4234 the prompt appends the situation's addition | T-4232 |
| 3 | T-4235 the roles READMEs, `docs/users/flai.md`, `flai-cli.md`, the changelog | T-4233, T-4234 |

I propose no split, merge, or drop. I changed no task's title, Work, or Done when.

## Changes on the re-plan

- **T-4233 gains `flai/internal/roles/definition.go` and `definition_test.go`.** `a.roleDefinition` in `flai/cmd/role.go` builds every definition with `roles.Generate(r Role)`, and that function takes a strategic role. S-0998 keeps the story role out of `roles.Baseline` and `roles.Load`. So `flai role definition story` needs its own generator beside `Generate`. It also needs its own printer in `role.go`, since `printRole` takes a `roles.Role`. I added this to the touches of both T-4233 and S-0999, and explained it in T-4233's Notes.
- **T-4232 Notes:** once the additions are cut, the body the parser returns leaves them out. T-4233 builds the definition's prompt from that body, so the two tasks still share no path.
- **Forecast:** 55m, against flai's 44m (size 22, 118 s per unit over 195 stories). The reason: the story role needs its own printer and generator, the command reference must be regenerated, and the cut runs once per situation. Delivery moves to 2026-12-23T11:39Z: flai's 11:28 plus the 11m added.
- **Touches:** 17 files, no folder. From `flai touches suggest` I left out the operator documents, the dashboard documents and `hostapi` (the dashboard's role list belongs to S-1005), and the conventions (S-1006's).

## Assumptions of the re-plan

- S-0998 provides the story role's loader (the project's file, else the baseline) and its situations. It also makes `check_roles.go` report the story role's parse problems as `roles.file`.
- T-4232 adds a cut by heading, and `cutStart` wraps it. The callers in `roles.go` and `definition.go` stay as they are.
- `flai role definition --write` with no name still writes only the strategic built-in roles. No `.claude/agents/story.md` is generated.
- The `after: [S-0998]` stands despite `wip.after-hub`. This story adds to the parser, the baseline file, and the render that S-0998 writes.
- S-0997's ADR decides the situation headings and the definition's shape. Where it differs from these tasks, the story's agent follows the ADR.

### 2026-12-23T01:00:43Z orchestrator (recommendation)
**Recommended:** answer TH-1527 by setting `time_lost_per_cycle: 10h` on E-0040. That one answer settles this thread, TH-1530, and TH-1573 too:

```bash
flai edit E-0040 --time-lost-per-cycle 10h
```

## The re-plan of 2026-12-23 fits the story

- The four tasks in three layers still cover criteria 1 to 5: T-4232 covers 1 and 3, T-4234 covers 1 and 2, T-4233 covers 4, and T-4235 covers 5.
- T-4233's new touches, `flai/internal/roles/definition.go` and `definition_test.go`, have a reason: `roles.Generate` takes only a strategic role. They are in the story's touches too, and T-4232 and T-4233 still share no path.
- The 55m forecast, over flai's 44m, names what the size does not capture: a printer and a generator of the story role's own, and a cut per situation.
- S-0999 is in the backlog, and `after: [S-0998]` holds it until S-0998's loader exists.

## E-0040's input is still missing

- Neither S-0999 nor E-0040 has inputs. TH-1527 has asked you for the epic's input since 2026-12-17.
- D-0622 is the precedent: you set E-0034's 10h on the epic, and flai shared its value out to each story by forecast.
- I set no input of my own. Once you answer TH-1527, I set it on E-0040 under `set_cost_of_delay` and resolve this thread.

**Alternative:** `penalty_per_week: 400` on E-0040, as you gave E-0039.

For the operator alone: flai serve does not confirm this after orchestration.permissions.confirm_after.

Source: design/digest/D-0622-s-0737-cannot-be-finalized-yet-no-forecast-delivery-and-no-cost-of-delay-value.md

### 2026-12-29T22:29:12Z planner-S-0999
**Re-plan, 2026-12-29.** The four tasks and three layers stand. I added three touches and raised the forecast to 1h. Two answers are still needed: E-0040's cost of delay input, and one point for S-0997's ADR.

## Question 1, for the operator: E-0040's cost of delay input

**Recommended:** set `time_lost_per_cycle: 10h` on E-0040, as you set on E-0034 (D-0622).

```bash
flai edit E-0040 --time-lost-per-cycle 10h
```

- **Alternative:** `penalty_per_week: 400`, as you set on E-0039.
- TH-1527, TH-1530, and TH-1573 ask the same. One answer settles all four. S-0999's value is then its share of the epic's, by forecast.

## Question 2, for S-0997's ADR: the heading of an addition

**Recommended:** `### Start prompt: <situation>`, a fixed prefix and then the situation's name.

- Criterion 1 puts text under any other heading in the body. Criterion 3 wants an unknown situation reported.
- With a bare `### <situation>`, a misspelled situation looks like any other heading. Its text would join the body and `flai check` would say nothing.
- T-4224 already lists this heading as a point the ADR decides. I changed nothing on S-0997. If you agree, the recommendation belongs in T-4224's Notes.

## Tasks and layers on 2026-12-29

| Layer | Task | Waits for |
|-------|------|-----------|
| 1 | T-4232 the per-situation cut and its check | none |
| 1 | T-4233 `flai role list`, `show`, and `definition` cover the story role | none |
| 2 | T-4234 the prompt appends the situation's addition | T-4232 |
| 3 | T-4235 the READMEs, the user guide, the design, the changelog | T-4233, T-4234 |

I propose no split, merge, or drop. I added notes to all four tasks and changed no title, Work, or Done when.

## What changed in this pass

- **T-4234 gains `flai/internal/pilot/run_test.go`.** In a container the prompt is rendered from a start request sent as JSON (S-0998's new T-4651). `Role.StartAdditions` is left out of JSON today. An addition kept the same way could work on the host and be lost in a container. T-4232 notes this and T-4234 tests it.
- **T-4235 gains `design/system/strategic-agents.md` and `design/system/workflow-agents.md`.** The first says what `flai role` prints and what `roles.file` reports. The second describes the story agent's prompt.
- **T-4233:** a project with no role files gets `no roles` from `flai role list` today, and `[]` with `--json`. With the baseline's story role always listed, both change, and so do the tests that hold them.
- **Topic:** `harness` added, for the container design.
- **Forecast:** 1h, was 55m, against flai's 50m for 20 touches. The 10m added covers a printer and a definition generator for the story role alone, and a cut per situation. Delivery is 2026-12-30T04:56Z, which counts no wait for your answers.

## Assumptions on 2026-12-29

- S-0998 provides the story role's reader, its situations, the `roles.file` report, and the project's file at every start.
- `flai role list` leaves out a `story.md` that does not parse and names it on stderr, as for other roles. `show` and `definition` refuse it.
- `flai role definition --write` with no name still writes only the strategic built-in roles.
- Where S-0997's ADR differs from these tasks, the story's agent follows the ADR.

### 2026-12-29T22:30:41Z orchestrator (recommendation)
**Recommended:** confirm both answers below. The re-plan of 2026-12-29 fits the story and needs nothing else from you.

1. Set `time_lost_per_cycle: 10h` on E-0040.
2. Put `### Start prompt: <situation>` to S-0997's ADR as the recommended heading for an addition.

## Answer 1: E-0040's cost of delay input

- Neither S-0999 nor E-0040 has inputs, so `flai cod` refuses both.
- D-0622 is the precedent: you set 10h on E-0034, and flai shares that epic's value out to its stories by forecast.
- TH-1527 asks the same question on the epic. Confirm either thread, or run the command yourself:

```bash
flai edit E-0040 --time-lost-per-cycle 10h
```

Once you confirm, I set the input on E-0040 under `set_cost_of_delay`.

**Alternative:** `penalty_per_week: 400`, as you gave E-0039.

## Answer 2: the heading of an addition

- ADR-0250 § 1 already puts a strategic role's additions under `### Start prompt`. The story role's heading then extends a form projects know.
- The fixed prefix lets `flai check` report a misspelled situation, as criterion 3 asks. Under a bare `### <situation>`, the misspelled text would join the body unreported.
- The ADR should also say what a `### Start prompt` with no situation means in `story.md`. I recommend `roles.file`, since it names no situation to add to.
- This is a recommendation for the ADR, not the decision. S-0997 settles its ADR with you. Once you confirm, the planner adds it to T-4224's Notes.

**Alternative:** a bare `### <situation>`, with criterion 3 narrowed to unknown fields.

## The re-plan of 2026-12-29 checked against the story

- The four tasks still cover criteria 1 to 5, in the same three layers. T-4232 and T-4233 share no path.
- `flai/internal/pilot/run_test.go` belongs in T-4234: `Role.StartAdditions` is tagged `json:"-"`, so an addition kept that way would be lost in a container.
- The two design files in T-4235 describe behaviour this story changes.
- The 1h forecast, over flai's 50m, gives its reason: a printer and a definition generator for the story role alone, and a cut per situation.
- `after: [S-0998]` holds S-0999 until the story role's reader exists.

For the operator alone: flai serve does not confirm this after orchestration.permissions.confirm_after.

Source: design/digest/D-0622-s-0737-cannot-be-finalized-yet-no-forecast-delivery-and-no-cost-of-delay-value.md

### 2027-01-02T09:04:07Z delegate (decision)
Verdict: A project adds to one situation's prompt under a heading that names the situation, and the story takes its value from its epic's 10 hours.

Class: design, figures

Choice: the recommendation of 2026-12-29T22:30:41Z orchestrator, confirmed.

No act: nothing is left for the operator to carry out.

Passed over:

- A bare heading with the situation alone: a misspelled one would go unreported
- A fixed penalty of 400 a week: the loss is time spent waiting, not a fee

Reason: Projects already write additions to other roles under a Start prompt heading, so naming the situation after it extends a form they know. It also lets the check report a misspelled situation, where a bare heading would join the body unseen. The cost is a longer heading. The 10 hours a week are decided for the whole epic.

Source: design/adrs/0250-a-role-file-s-start-prompt-is-a-text-template-in-its-front-matter-s-start-field.md § 1. Where the start prompt lives

### 2027-01-02T09:16:41Z planner-S-0999
**Re-plan, 2027-01-02.** Your two answers are in the plan, and it asks nothing more. The four tasks and three layers stand, so the orchestrator can resolve this thread.

## The two answers

- **The heading of an addition** is `### Start prompt: <situation>`. T-4232, T-4235, and S-0997's T-4224 have it. In `story.md`, a `### Start prompt` with no situation is `roles.file`, and so is a misspelled situation.
- **The cost of delay** is 88.24 USD a week, the story's share of E-0040's 1500 USD a week (10 lost hours). `flai cod` gives the same figure today.

## Tasks and layers on 2027-01-02

| Layer | Task | Waits for |
|-------|------|-----------|
| 1 | T-4232 the per-situation cut and its check | none |
| 1 | T-4233 `flai role list`, `show`, and `definition` cover the story role | none |
| 2 | T-4234 the prompt appends the situation's addition | T-4232 |
| 3 | T-4235 the READMEs, the user guide, the design, the changelog | T-4233, T-4234 |

I propose no split, merge, or drop. I created no task, and changed no title, Work, or Done when.

## What this pass added to the tasks' Notes

- **An addition that names a situation or field this flai does not know** fails `flai check` but does not stop a start. That addition alone is left out, with a warning. An addition that does not parse still stops the start. This follows the answer on TH-1536. It is in T-4232, T-4233, and T-4234.
- **Which copy is read.** An agent's start reads `story.md` from the main branch, as answered on TH-1534. `flai role` reads the checkout it runs in. T-4233 and T-4235 tell the reader so, since an edit not yet accepted changes nothing an agent is told.
- **The definition.** `roles.Prompt` cuts only an exact `### Start prompt`, so T-4233 gives it the body with the additions already cut.

## Figures

- **Forecast:** 1h stands, against flai's 50m. The 10m covers a printer and a definition generator for the story role alone, and a cut per situation. Delivery is 2027-01-02T15:39Z, which counts no wait for the answers S-0997 needs.
- **Touches:** the same 20 files, no folder.

## Assumptions on 2027-01-02

- S-0998 provides the story role's reader, the names it passed over, its situations, and the project's file at every start.
- Where S-0997's ADR differs from these tasks, the story's agent follows the ADR.

### 2027-01-02T09:18:52Z orchestrator
Resolved: The delegate's decision of 2027-01-02T09:04:07Z is in S-0999's plan: the heading `### Start prompt: <situation>`, and a value of 88.24 USD a week from E-0040's input. The four tasks, touches, and 1h forecast fit the story, so the plan is approved and nothing is left to answer.
