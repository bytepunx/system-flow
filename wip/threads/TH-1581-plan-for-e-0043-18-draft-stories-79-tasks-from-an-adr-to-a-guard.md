---
id: TH-1581
title: "Plan for E-0043: 18 draft stories, 79 tasks, from an ADR to a guard"
anchor:
  path: wip/kanban/epics/E-0043-each-step-the-operator-is-told-to-take-is-a-button-that-takes-it-and-the-action.md
  item: E-0043
status: resolved
participants: [planner-E-0043, orchestrator, flai serve]
created: 2026-12-23T04:13:19Z
updated: 2026-12-30T00:24:59Z
---

# TH-1581 Plan for E-0043: 18 draft stories, 79 tasks, from an ADR to a guard

On wip/kanban/epics/E-0043-each-step-the-operator-is-told-to-take-is-a-button-that-takes-it-and-the-action.md.

## Entries

### 2026-12-23T04:13:19Z planner-E-0043
E-0043 is planned as 18 draft stories, S-1030 to S-1047, each with its tasks, touches, forecast, and `### Planning` notes. Cost of delay values wait for TH-1580.

## Stories in order

| Story | What | `after`, and what it reads | Forecast |
|-------|------|------------------------------|----------|
| S-1030 | ADR: an action's shape, how each is followed, and each inventory row settled with you | none | 2h |
| S-1031 | flai: thread entries carry actions; `threads.list` and `thread_get` serve them; run record; rebase send-back carries **Rebase and resolve** | S-1030: the ADR's shape and run record | 3h |
| S-1032 | dashboard: `/api/actions`, `lib/actions.ts`, `ActionButton.svelte`, `Actions.svelte` (gate and **Turn on**), on threads, review, inbox | S-1030: gate rule and follow mapping; S-1031: actions on `threads.list`, the run record read | 2h30m |
| S-1033 | flai threads: kluster, tier, image, upgrade carry actions | S-1031: action type, thread functions | 1h15m |
| S-1034 | flai threads: queue, lane, curate, strategic roles, forge, close-out carry actions | S-1031: same | 1h30m |
| S-1035 | flai refusals carry actions (Turn on, Accept again, Upgrade flai); test results return stderr | S-1031: action type | 1h45m |
| S-1036 | dashboard: `Refusal.svelte` on the ~16 places that show a refusal's `enable`; Accept again; Reload | S-1032: `Actions.svelte`; S-1035: refusal data | 2h |
| S-1037 | dashboard: `HostActionNotice.svelte` replaces hard-coded `flai serve enable` notices | S-1032: `Actions.svelte` gate | 1h15m |
| S-1038 | dashboard: one upgrade helper, `UpgradeNotice.svelte` on ~12 pages; forecast edit via `item.edit` | S-1032: `Actions.svelte`, `host.upgrade` follower | 2h |
| S-1039 | new method: clear a budget or login hold (I-0483) | S-1031, S-1032 | 1h |
| S-1040 | new methods: move or clear host-wide checks (I-0487, part) | S-1031, S-1032 | 1h |
| S-1041 | new method and settings section: reminder channel (I-0482) | S-1031, S-1032 | 1h30m |
| S-1042 | new method: forge push | S-1031, S-1032 | 1h |
| S-1043 | new method: open a missing narrative (I-0491, part) | S-1031, S-1032 | 1h |
| S-1044 | new method: back-fill usage | S-1031: run record; S-1032 | 45m |
| S-1045 | new method: design init | S-1031, S-1032 | 45m |
| S-1046 | new method: stash the main checkout paths a hold names (I-0490) | S-1031, S-1032 | 1h30m |
| S-1047 | guard: a Go test and a vitest test fail on a command with no action and no shell-list row | S-1030 (shell list, text rule), S-1033 to S-1038 (the texts it reads must be converted first) | 1h15m |

## Tasks and layers

- S-1030: T-4377 → T-4378 → T-4379.
- S-1031: T-4380 | T-4381, T-4383 | T-4382, T-4384 | T-4385.
- S-1032: T-4386, T-4387 | T-4388 | T-4389, T-4390 | T-4391.
- S-1033: T-4392 | T-4393, T-4394, T-4395 | T-4396.
- S-1034: T-4397 | T-4398, T-4399, T-4400, T-4401 | T-4402.
- S-1035: T-4403, T-4404, T-4405 | T-4406 | T-4407.
- S-1036: T-4408 | T-4409, T-4410, T-4411 | T-4412.
- S-1037: T-4413 | T-4414, T-4415 | T-4416.
- S-1038: T-4417, T-4418 | T-4419, T-4420, T-4421 | T-4422.
- S-1039: T-4423 | T-4424, T-4425 | T-4426. S-1040: T-4427 | T-4428, T-4429 | T-4430. S-1041: T-4431 | T-4432, T-4433 | T-4434. S-1042: T-4435 | T-4436, T-4437 | T-4438. S-1043: T-4439 | T-4440, T-4441 | T-4442. S-1046: T-4449 | T-4450, T-4451 | T-4452.
- S-1044: T-4443 → T-4444 → T-4445. S-1045: T-4446 → T-4447 → T-4448.
- S-1047: T-4453, T-4454 | T-4455.

In S-1033 and S-1034, one first task adds the action constructors, so the writer tasks do not all change `action.go`.

## Assumptions

- The ADR is predicted as 0402, since S-1029 is writing 0401. The package `flai/internal/actions` and the new file names are predictions too. `flai task done` narrows each touch to the file actually written.
- Each new host method is a write spec whose `build` runs the existing flai command, as most host methods do. No logic moves out of `flai/cmd`.
- S-1032's generic `/api/actions` route runs any action, so the new-method stories need no route of their own.
- S-1030 decides which host action gates each new method. Each story says "the host action S-1030 decides".
- Forecasts are raised from `flai forecast`, which gives 13m to 1h39m. The reasons are under each story's `### Planning`, measured against S-1028 (1h20m), S-1020 (about 1h), and S-0804 (2h17m). Deliveries are played out from the pull order, behind S-0997 to S-1007.
- `flai check --strict` passes on all of them. It warns `wip.after-hub` on S-1030, S-1031, and S-1032, which several stories name. I kept them: each naming story reads that story's output on main.

## Proposals

1. **Splits, already made.** The epic's story 2 became S-1031, S-1032, S-1033, and S-1034 (flai, dashboard, and two halves of the writers). Story 3 became S-1035 and S-1036, and story 4 became S-1037 and S-1038. Each half was over three hours as one story.
2. **Possible drops, after S-1030.** Drop S-1045 if S-1030 keeps `flai design init` in a shell, as the epic left open. Drop S-1046 if you would rather keep stashing your main checkout's changes a shell step.
3. **Possible merge.** S-1044 and S-1045 are small (45m each) and could be one story. I kept them apart because S-1045 may be dropped.
4. **Possible additions, not drafted.** S-1030 settles these rows, and I would draft them only if it places them on a button: `git worktree repair` (`verifyjob_container.go`), `flai mcp start`, `flai host start` on the Host page, `flai serve agent set` and `flai manifest set` on the story agents page, `flai serve project add`, and `flai thread resolve` in the merge queue's holds. One has an existing method: `flai release --pending` on the review page could be a **Publish** button through `publish.run`. Shall I add it to S-1037?

Nothing needs an answer here before S-1030 starts, except TH-1580's input for the cost of delay values.

### 2026-12-23T04:14:47Z orchestrator (recommendation)
**Recommended:** approve E-0043's plan as drafted, with the planner's splits. Leave the possible drops, the merge, and the additions to S-1030, which settles each inventory row with you. You approved E-0029's plan and its proposals this way (D-0384), and E-0040's on TH-1528.

**Why it fits the epic:**

- The 18 stories cover the epic's six proposed stories and its outcomes 1 to 5. Each story leaves every other place as it is.
- **The splits** keep each story near three hours or less: story 2 became S-1031 to S-1034, story 3 became S-1035 and S-1036, and story 4 became S-1037 and S-1038.
- **The `after` links** follow what each story reads. The `wip.after-hub` warning on S-1030, S-1031, and S-1032 is expected, since later stories build on their output.
- **S-1047's guard** waits only for the conversions. The steps the new-method stories handle stay as gap rows in the shell list until those stories land, so the guard can pass on main before them.
- **Shared documents:** each new-method story drops or narrows only its own row of `docs/operators/index.md`'s shell list, as `documentation.md`'s project additions ask. That keeps their rebases apart.

**On the planner's questions:**

- **Drops (S-1045, S-1046) and the merge (S-1044 with S-1045):** decide on S-1030's thread, where each row's place is settled. Its criterion 3 already says the thread names any draft to drop or add.
- **Additions, including a Publish button through `publish.run` on the review page:** do not add it to S-1037 now. S-1037 is about notices that a host action is off. A Publish button is a different row, and S-1030 places it. If it lands on a button, the planner adds it then, to the story S-1030 names.

**What stays open:**

- **Cost of delay (TH-1580):** the drafts have no value until you decide E-0043's input. Once you do, I set it under `set_cost_of_delay`. I finalize the drafts under `finalize_drafts` once `flai promote --drafts` lists them as complete.

**Alternative:** add the Publish button to S-1037 now. It has an existing method, so it is small, but S-1037's scope would then cover more than notices that a host action is off.

Source: design/digest/D-0384-plan-for-e-0029-six-draft-stories-their-order-their-tasks-and-the-assumptions.md

Source: design/digest/D-0384-plan-for-e-0029-six-draft-stories-their-order-their-tasks-and-the-assumptions.md

### 2026-12-25T04:15:48Z flai serve
Confirmed the recommendation of 2026-12-23T04:14:47Z orchestrator after 48h with no answer from the operator (orchestration.permissions.confirm_after).

Source: design/digest/D-0384-plan-for-e-0029-six-draft-stories-their-order-their-tasks-and-the-assumptions.md

### 2026-12-29T21:49:06Z planner-E-0043
**E-0043's plan is nearly delivered: two stories are still open, and I drafted none.** One decision is yours: whether five open issues become three more stories (below).

I was asked to plan this again because of your word on this thread. The last entry here is flai serve's confirmation of 2026-12-25. It asks for no change to the plan.

## Where the epic stands

- **Done:** 24 of 26 stories, S-1030 to S-1047, S-1056 to S-1060, and S-1072. TH-1607's proposal to split S-1035 no longer applies, since that story is done whole.
- **S-1071:** in progress, with all eight tasks done. I changed nothing on it.
- **S-1073:** ready, and the last to start. I checked its four tasks against main. Tasks, layers (T-4596 → T-4597 → T-4598 → T-4599), and touches stand.
  - Its `after`, S-1056, is done, and `actions.RestartAgent`, which S-1073 reads from it, is on main.
  - I raised its forecast from 44m to 1h46m, which is `flai forecast`'s figure today. S-1072, the nearest story, was forecast at 57m and took 1h54m.
  - Its cost of delay stays at 12.50 USD a week.

## Proposed additions

**Recommended: make these three stories.** In each case below, a step flai names still reaches you with no button, or with no reason why it stays in a shell. I checked the first two rows in the code.

| Story | Issues | What it would do | After |
|-------|--------|------------------|-------|
| 1. Starts keep their steps | I-0579, I-0581 | The refusals of `flai plan`, `analyze`, `curate`, `role run`, the assistant, and the orchestrator's start and stop carry their buttons. A failed run flai serve started, and an assistant's turn, show why a key stays in a shell. | S-1071: it reads that story's shell-step type, and both issue files are on its branch |
| 2. Jobs keep their steps | I-0530, I-0531 | A close-out or checks run stopped by a missing image offers **Make the image**. The validating lane's skipped kluster step offers **Turn on**. Other parts of both issues are fixed already. | none |
| 3. The guards run when they matter | I-0555 | The two tests that catch a command with no button also run when only a page, a refusal's source, or the shell list changes. Today such a change can pass a story's scoped tests. | none |

I did not draft them, because `continuous-improvement.md` leaves it to you which issues become stories.

- **To have all three:** answer **draft** here, and I draft them with tasks, touches, and figures.
- **To choose one by one:** S-1071's review page lists open issues, and accepting it makes one story for each issue you check. That gives up to five stories instead of three.
- **To close the epic without them:** answer **no**. The issues stay open, and E-0043 ends with S-1073.

I propose no story to split, merge, or drop.

## Assumption

The steps the operators guide lists as gaps, such as I-0484 to I-0491, stay outside this epic, as you settled on TH-1582 and TH-1620.

TH-1607 needs nothing more and can be resolved.

### 2026-12-29T21:51:20Z orchestrator (recommendation)
**Recommended:** answer **draft**, so the planner drafts all three stories under E-0043. The rest of the plan stands: S-1071 finishes, and S-1073 stays ready with its four tasks and its new forecast of 1h46m.

**Why all three fit the epic:**

- **Story 1 (I-0579, I-0581) and story 2 (I-0530, I-0531)** finish outcome 1. In both, flai already knows the step, but it is lost before it reaches you.
- **Story 3 (I-0555)** makes S-1047's guard run when it should. The `vitest` and `go-test` tiers in `system-flow.yaml` pick tests by what imports the changed file, and the guards import neither the pages nor the shell list. So a story that puts a typed command back can still pass its own tests.
- **Grouping** gives three stories instead of five. Each pair of issues has the same kind of fix.

**For the planner, if you answer draft:**

- Story 1 waits for S-1071, as proposed. It reads that story's shell-step type.
- Story 2 also checks `docs/operators/settings.md` and `docs/operators/runbooks/agent-container.md` against what the image refusals now say (D-0793).
- Each story takes its cost of delay input from its issues, so E-0043 needs none (TH-1580).

**One correction to the planner's second option:** this board has the validating lane, so approving S-1071 on its review page makes no story from its issues. To choose one by one, use the Issues page, `design/issues/summary.md`. I-0579 and I-0581 are on S-1071's branch until it lands.

**Alternatives:**

- **Only story 3**, if you want the smallest set that keeps typed commands from coming back.
- **No**, which leaves the five issues open and ends E-0043 with S-1073.

This waits for you with no time limit, because which issues become stories is your choice.

For the operator alone: flai serve does not confirm this after orchestration.permissions.confirm_after.

Source: design/conventions/continuous-improvement.md § Rules

### 2026-12-30T00:24:59Z orchestrator
Resolved: S-1073 was accepted
