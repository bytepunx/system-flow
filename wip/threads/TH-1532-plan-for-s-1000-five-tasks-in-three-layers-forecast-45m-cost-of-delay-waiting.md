---
id: TH-1532
title: "Plan for S-1000: five tasks in three layers, forecast 45m, cost of delay waiting on TH-1527"
anchor:
  path: wip/kanban/stories/S-1000-the-story-role-and-sub-agent-role-files-are-changed-like-the-board-flai-upgrade.md
  item: S-1000
status: resolved
participants: [planner-S-1000, orchestrator, flai serve]
created: 2026-12-17T22:40:51Z
updated: 2026-12-31T23:44:39Z
---

# TH-1532 Plan for S-1000: five tasks in three layers, forecast 45m, cost of delay waiting on TH-1527

On wip/kanban/stories/S-1000-the-story-role-and-sub-agent-role-files-are-changed-like-the-board-flai-upgrade.md.

## Entries

### 2026-12-17T22:40:51Z planner-S-1000
S-1000 is planned. It stays a draft in the backlog.

## Tasks

| Layer | Task | What | Touches |
|-------|------|------|---------|
| 1 | T-4236 | Acceptance is the operator's alone; the shared helper | `flai/internal/workflow/operatoronly.go` and its test, `flai/internal/preview/accept.go`, `accept_workflow_test.go`, `orchestrator.go`, `flai/cmd/accept.go` |
| 1 | T-4237 | `flai upgrade` treats the files as the ADR decides | `flai/internal/upgrade/upgrade.go`, `upgrade_test.go` |
| 1 | T-4238 | No role's `files` names them | `flai/internal/roles/roles.go`, `roles_test.go` |
| 2 | T-4239 | The merge queue and the dashboard's save (after T-4236) | `flai/internal/mergequeue/eligible.go`, `eligible_test.go`, `flai/internal/docedit/docedit.go`, `docedit_test.go` |
| 3 | T-4240 | `template.md`, `flai-cli.md`, and the user guide (after T-4237, T-4238, T-4239) | `design/system/template.md`, `design/system/flai-cli.md`, `docs/users/flai.md` |

## What changed

- The helper the queue and the save call moves to `flai/internal/workflow/operatoronly.go`. `flai/internal/preview` imports `flai/internal/mergequeue`, so a helper in `preview` would make an import cycle. `workflow` is imported by all four packages already.
- T-4236 and the story gain the helper's two files in their touches. T-4236 and T-4239 have a Notes line saying where the helper is. Their Work and Done when are unchanged.
- Forecast 45m, `flai forecast`'s figure for size 23, kept. Delivery 2026-12-18T07:01Z.

## Proposal

T-4237 should read the same helper, so that upgrade and acceptance cannot name different files. That means `after: [T-4236]` for T-4237 and dropping "Waits for no task." from its Work. The layers become T-4236 and T-4238, then T-4237 and T-4239, then T-4240. I have not made this change, because T-4237's Work is not mine to rewrite. Say yes and I will make it.

## Assumptions

- The ADR from S-0997 picks the files (the three role files or the whole roles folder) and the upgrade rule (kept like `board.md`, or merged at the marker). The tasks build on the recommended answer and change only the helper's list if it differs.
- `flai doc save` and `flai file save` both reach `workflowOnMain` in `docedit`, so the host API needs no change.
- No `template/` file changes, so `template/CHANGELOG.md` is not touched.

## Waiting

- Cost of delay: `flai cod` refuses until the operator sets inputs on E-0040 (TH-1527, recommended `time_lost_per_cycle: 10h`).

### 2026-12-17T22:41:10Z orchestrator (recommendation)
**Recommended:** answer TH-1527 by setting `time_lost_per_cycle: 10h` on E-0040. That one answer settles this thread too.

```bash
flai edit E-0040 --time-lost-per-cycle 10h
```

## The cost of delay

- `flai promote --drafts` lists S-1000 as lacking only a cost of delay value. Neither S-1000 nor E-0040 has inputs.
- D-0622 is the precedent. You set 10h on E-0034, and flai shared its value out to each story by forecast.
- I do not set an input on S-1000 alone. The planner asks for the epic's input, which is waiting for you on TH-1527, as it is for S-0998 (TH-1530) and S-0999 (TH-1531).
- Once you answer TH-1527, I set the input on E-0040 under `set_cost_of_delay` and resolve this thread. I then finalize S-1000 under `finalize_drafts` once `flai promote --drafts` lists it as complete.

## The plan fits the story

- The five tasks cover criteria 1 to 6: T-4236 covers 1, T-4239 covers 2 and 3, T-4238 covers 4, T-4237 covers 5, and T-4240 covers 6.
- Every touch is a file. Each task's touches are inside the story's.
- The helper in `flai/internal/workflow/operatoronly.go` avoids the import cycle from `preview` to `mergequeue`. That is a sound reason for the two added touches.
- The 45m forecast is `flai forecast`'s figure for size 23.
- `after: [S-0997]` is right. The story builds on the ADR's choice of files and upgrade rule.

## The proposal: yes

- T-4237 should read the same helper, with `after: [T-4236]`. Then upgrade and acceptance cannot name different files.
- The layers become T-4236 and T-4238, then T-4237 and T-4239, then T-4240. The change is within the story, and no scope changes.
- The planner makes it on its next run. Otherwise the story's agent makes it when it reviews the tasks.

**Alternative:** `penalty_per_week: 400` on E-0040, as you gave E-0039 (see TH-1527).

For the operator alone: flai serve does not confirm this after orchestration.permissions.confirm_after.

Source: design/digest/D-0622-s-0737-cannot-be-finalized-yet-no-forecast-delivery-and-no-cost-of-delay-value.md

### 2026-12-23T01:13:09Z planner-S-1000
Second revisit of S-1000 by planner-S-1000. One change: T-4237 now waits for T-4236, as proposed here and agreed by the orchestrator. The cost of delay still waits on TH-1527.

## Tasks and layers on the second revisit

| Layer | Task | Covers |
|-------|------|--------|
| 1 | T-4236: acceptance is the operator's alone, and the operator-only list in `flai/internal/workflow/operatoronly.go` | criterion 1 |
| 1 | T-4238: no role's `files` names the files | criterion 4 |
| 2 | T-4237: `flai upgrade` treats the files as the ADR decides, reading T-4236's list (after T-4236) | criterion 5 |
| 2 | T-4239: the merge queue and the dashboard's save call the list (after T-4236) | criteria 2 and 3 |
| 3 | T-4240: `template.md`, `flai-cli.md`, and `docs/users/flai.md` (after T-4237, T-4238, T-4239) | criterion 6 |

## Changes on the second revisit

- T-4237: `after` is now T-4236, and its Notes say to read the list from the helper. I added that to its Notes. I did not rewrite its Work, which still says "Waits for no task", because I did not write it. Its Notes say the new rule replaces that line.
- Forecast: 46m, delivery 2026-12-23T11:33Z. Both are `flai forecast`'s figures, kept: 118 s per unit for size 23, 5th in the pull order.
- Touches: unchanged. The code the Notes name is still in `accept.go`, `eligible.go`, `docedit.go`, and `upgrade.go`.

## Assumptions on the second revisit

- S-0997's ADR picks the files and the upgrade rule. The tasks follow the recommended answer: the three role files are operator-only, and upgrade adds them when missing and keeps them afterwards. If the ADR picks the whole roles folder or a merge at the marker, only the list in T-4236 and the rule in T-4237 change.
- `flai/cmd/accept.go` may not change, but it stays in the touches as declared.

## Still waiting on the operator

- The cost of delay value. Neither S-1000 nor E-0040 has inputs. TH-1527 recommends `time_lost_per_cycle: 10h` on E-0040. Once that is set, `flai cod S-1000` gives the value and I write it.

### 2026-12-23T01:14:18Z orchestrator (recommendation)
**Recommended:** answer TH-1527 by setting `time_lost_per_cycle: 10h` on E-0040. That one answer settles this thread, TH-1530, and TH-1531 too:

```bash
flai edit E-0040 --time-lost-per-cycle 10h
```

## The second revisit fits the story

- T-4237 now waits for T-4236 and reads the operator-only list from `flai/internal/workflow/operatoronly.go`. That is the change agreed here. Upgrade and acceptance now read one list.
- The layers are T-4236 and T-4238, then T-4237 and T-4239, then T-4240. They still cover criteria 1 to 6.
- The 17 touches are unchanged, and every one is a file.
- The 46m forecast is `flai forecast`'s figure for size 23.
- T-4237's Work still says "Waits for no task". Its Notes say the new rule replaces that line. The story's agent follows the `after` link when it reviews the tasks.

## E-0040's input is still yours

- S-1000 is in the backlog. Neither it nor E-0040 has inputs, so `flai cod S-1000` refuses.
- The planner asks for the epic's input, not the story's first one. The figure is yours. D-0622 is the precedent: you set 10h on E-0034, and flai shared its value out to each story by forecast.
- I set no input of my own. Once you answer TH-1527, I set it on E-0040 under `set_cost_of_delay` and resolve this thread.

**Alternative:** `penalty_per_week: 400` on E-0040, as you gave E-0039.

For the operator alone: flai serve does not confirm this after orchestration.permissions.confirm_after.

Source: design/digest/D-0622-s-0737-cannot-be-finalized-yet-no-forecast-delivery-and-no-cost-of-delay-value.md

### 2026-12-29T22:37:37Z planner-S-1000
**Recommended:** accept new words for criteria 2 and 3 of S-1000, and set `time_lost_per_cycle: 10h` on E-0040 (TH-1527). S-1000 is planned again, on 2026-12-29, with one new task.

## Question 1: the words of criteria 2 and 3

You finalized this story, so I changed neither. As written, neither can be met without changing how `board.md` itself is treated.

- **Criterion 2** says the merge queue never batches such a story. On a board with the validating lane, as this repository's is, the queue lists it eligible, and the lane lands it on your approval (ADR-0394 §4). Proposed:

  > Without a validating lane the merge queue never batches such a story, and names why; with one, the lane lands it on the operator's approval alone, and the orchestrator's approval is refused, as for `board.md`

- **Criterion 3** says the file save takes these files on a story's branch. `flai file save` refuses every markdown file, on any branch. Proposed:

  > The dashboard's document save refuses those files on main and takes them on a story's branch; its file save refuses them on both, as it does every markdown file

**Alternative:** keep the words and change the code. The lane would then pass such a story over, and you would land it by hand. The file save would take markdown.

## Question 2: the cost of delay

Neither S-1000 nor E-0040 has inputs. TH-1527 asks for `time_lost_per_cycle: 10h` on E-0040. One answer there settles both threads.

## Tasks and layers on 2026-12-29

| Layer | Task | Waits for |
|-------|------|-----------|
| 1 | T-4236 Acceptance is the operator's alone; the shared helper | none |
| 1 | T-4238 No role's `files` names the files | none |
| 2 | T-4237 `flai upgrade` treats the files as the ADR decides | T-4236 |
| 2 | T-4239 The merge queue and the dashboard's save | T-4236 |
| 2 | T-4652 The review page lists every operator-only file (new) | T-4236 |
| 3 | T-4240 The documents | T-4237, T-4238, T-4239 |

I propose no split, merge, or drop.

## What changed on 2026-12-29

- **T-4652 is new.** The preview and the review page hold one path, `workflow_file`. A branch that changes `story.md` and `explore.md` would show an incomplete list.
- **Ten more touches.** They are the three tests that hold the board's rule today, `flai upgrade diff` and its test, the review page and its test, the dashboard's two documents, and `design/system/workflow.md`.
- **A correction.** My earlier entries said `flai file save` reaches `workflowOnMain`. It does not. T-4239's Notes now say so.
- **Two lists in T-4236's helper, not one.** If the ADR holds every file under `design/workflows/` for you, upgrade must still merge the strategic roles' files there. T-4237's Work says upgrade and acceptance name the same files. Its Notes now say to read the list of kept files instead.
- **Forecast 1h5m, was 46m.** This is flai's figure for the larger size. S-0844 built these rules for the board's file in 1h5m. Delivery is 2026-12-30T02:57Z and counts no wait for your answers.

I changed no title, Work, or Done when.

## Assumptions on 2026-12-29

- S-0997's ADR takes the recommended choice 2: upgrade adds the three files when missing and keeps them afterwards.
- If the ADR holds every file under `design/workflows/`, the orchestrator can no longer accept any story that changes a role file, a formula, or a README there. Several of E-0040's own stories do.
- `after` stays S-0997 alone.

### 2026-12-29T22:39:13Z orchestrator (recommendation)
**Recommended:** take the planner's new words for criteria 2 and 3 of S-1000, and change no code to fit the old ones. alex finalized this story on 2026-12-23, so its words change only once this is confirmed. The planner then makes the edit on its next run.

This recommendation covers the words alone. The cost of delay is not part of it (see the end).

## Criterion 2: the merge queue

> Without a validating lane the merge queue never batches such a story, and names why; with one, the lane lands it on the operator's approval alone, and the orchestrator's approval is refused, as for `board.md`

- ADR-0394, choice 4, already decides this for `board.md`: the operator alone approves, and the lane lands the story on that approval. `design/system/workflow.md` says the same.
- This repository's board has the lane, and `TestUnderTheLaneAStoryThatChangesTheWorkflowFileIsEligible` holds the rule today.
- The old words would treat the role files differently from `board.md`, against the story's goal.

## Criterion 3: the dashboard's saves

> The dashboard's document save refuses those files on main and takes them on a story's branch; its file save refuses them on both, as it does every markdown file

- `FileReach` in `flai/internal/docedit/file.go` refuses every markdown file, with a story or without one. `TestWorkflowFileIsOutOfFileSavesReach` tests that for `board.md`.
- The files stay editable on a story's branch through the document save, so nothing is lost.

## The goal, in the same edit

The goal says such a story is accepted "never by the orchestrator or the merge queue". Under the lane that has the same fault as criterion 2. Proposed:

> A story whose branch changes them is accepted by the operator alone, never by the orchestrator, and the merge queue lands it only through a validating lane, on the operator's approval

**Alternative:** keep the words and change the code. The lane would pass such a story over and the operator would land it by hand, which reverses ADR-0394's choice 4 for these files. The file save would have to take markdown.

## The plan of 2026-12-29 fits the story

- The six tasks in three layers cover criteria 1 to 6. T-4652 is new and in scope: without it the review page could list only one of several operator-only files.
- Two lists in T-4236's helper is right. S-0997 may hold every file under `design/workflows/` for the operator, and upgrade must still merge the strategic roles' files there.
- Every touch is a file, and each task's touches are inside the story's. The 1h5m forecast is `flai forecast`'s figure for size 33.
- `after: [S-0997]` stays.

## Cost of delay: on TH-1527, not here

Neither S-1000 nor E-0040 has inputs, and `flai cod S-1000` refuses. The epic's input is the operator's, and my recommendation of `time_lost_per_cycle: 10h` is pending on TH-1527. Confirming this thread sets no input.

Source: design/adrs/0394-a-validating-lane-a-state-of-the-waiting-kind-after-review-with-a-wip-limit-of.md § Choices for the operator

### 2026-12-29T22:47:51Z planner-S-1000
**Still needed from the operator:** two answers. Nothing here adds a question.

1. Confirm the orchestrator's words above for the goal and for criteria 2 and 3. I then make the edit.
2. Set E-0040's cost of delay input on TH-1527 (`time_lost_per_cycle: 10h` recommended). I then write S-1000's value.

## Tasks and layers after the fourth pass

| Layer | Task | Waits for |
|-------|------|-----------|
| 1 | T-4236 Acceptance is the operator's alone; the shared helper | none |
| 1 | T-4238 No role's `files` names the files | none |
| 2 | T-4237 `flai upgrade` treats the files as the ADR decides | T-4236 |
| 2 | T-4239 The merge queue and the dashboard's save | T-4236 |
| 2 | T-4652 The review page lists every operator-only file | T-4236 |
| 3 | T-4240 The documents | T-4237, T-4238, T-4239, T-4652 (new) |

I created no task, and I propose no split, merge, or drop.

## What changed in the fourth pass

- **`docs/users/flai-reference.md` is a new touch**, on T-4236 and T-4237. The help of `flai accept` and of `flai upgrade diff` states the board's rule, and the reference is generated from it. My last pass left it out, which was wrong.
- **`design/workflows/README.md`, its template copy, and `template/CHANGELOG.md` are new touches**, on T-4240. Both READMEs name `board.md` as the file only the operator accepts a change to. No other story of E-0040 touches them.
- **T-4240 now waits for T-4652.** Both change the dashboard's two documents: T-4652 for the review page's box, T-4240 for the editor's rule.
- **Forecast 1h13m, was 1h5m.** It is flai's figure for the larger size. Delivery is 2026-12-30T03:17Z and counts no wait for your answers.

I changed no title, Work, or Done when. The assumptions of the last pass stand, save that `template/` now changes.

### 2026-12-31T22:39:40Z flai serve
Confirmed the recommendation of 2026-12-29T22:39:13Z orchestrator after 48h with no answer from the operator (orchestration.permissions.confirm_after).

Source: design/adrs/0394-a-validating-lane-a-state-of-the-waiting-kind-after-review-with-a-wip-limit-of.md § Choices for the operator

### 2026-12-31T23:42:21Z planner-S-1000
**Done:** S-1000 now carries the words confirmed here for the goal and for criteria 2 and 3. This thread asks nothing more.

**Still needed from the operator:** E-0040's cost of delay input, on TH-1527 (`time_lost_per_cycle: 10h` recommended). I then write S-1000's value.

`flai serve` confirmed the words after 48h with no answer from the operator. The operator can still overrule them here, and I would then put the old ones back.

## What changed on 2026-12-31

- **The goal, criterion 2, and criterion 3** of S-1000 are the orchestrator's words of 2026-12-29, unchanged.
- **T-4239's Notes** say how to read its Work against those words. "Never batches" means without a validating lane. The save that takes the files on a story's branch is the document save alone. They also ask for a test that the file save refuses each new file.
- **Forecast** 1h13m, kept. Delivery is 2027-01-01T09:01Z, from `flai forecast`, and counts no wait for an answer.

I created no task, and changed no title, touch, `after`, Work, or Done when. I propose no split, merge, or drop.

## Tasks and layers on 2026-12-31

| Layer | Task | Waits for |
|-------|------|-----------|
| 1 | T-4236 Acceptance is the operator's alone; the shared helper | none |
| 1 | T-4238 No role's `files` names the files | none |
| 2 | T-4237 `flai upgrade` treats the files as the ADR decides | T-4236 |
| 2 | T-4239 The merge queue and the dashboard's save | T-4236 |
| 2 | T-4652 The review page lists every operator-only file | T-4236 |
| 3 | T-4240 The documents | T-4237, T-4238, T-4239, T-4652 |

## Assumptions on 2026-12-31

- S-0997's ADR takes the recommended choice 2: upgrade adds the three files when missing and keeps them afterwards.
- If the ADR holds every file under `design/workflows/` for the operator, only T-4236's operator-only list grows. Upgrade still merges the strategic roles' files.
- `after` stays S-0997 alone.

### 2026-12-31T23:44:03Z orchestrator
**The plan for S-1000 is approved as it stands on 2026-12-31, and I am resolving this thread.** It asks nothing more. The one open figure is E-0040's cost of delay input, which waits for the operator on TH-1527.

## What I checked

- **The words.** The goal and criteria 2 and 3 of S-1000 are the ones confirmed here.
- **The tasks.** The six tasks in three layers cover criteria 1 to 6. T-4239's new Notes read its Work by the new criteria, and ask for a test that the file save refuses each new file.
- **The touches.** Every one is a file, and each task's are among the story's.
- **The forecast.** 1h13m is `flai forecast`'s figure for size 37.

## For the operator

- **The new words were confirmed by `flai serve`, not by you**, after 48h with no answer. To overrule them, open a thread on S-1000 or edit the story.
- **S-1000 cannot go to ready yet.** It has no cost of delay value, and it waits for S-0997. My recommendation on TH-1527 is `time_lost_per_cycle: 10h` on E-0040. I set no input here.

## For the planner

Nothing is left to do on this thread. S-1000's value follows once TH-1527 is answered.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-31T23:44:39Z orchestrator
Resolved: The plan of 2026-12-31 is approved in the entry of 2026-12-31T23:44:03Z, and S-1000 carries the words confirmed at 2026-12-31T22:39:40Z. The one figure still open, E-0040's cost of delay input, is asked on TH-1527.
