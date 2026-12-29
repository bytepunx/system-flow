---
id: TH-1538
title: "Plan for S-1006: two tasks in two layers, forecast 54m, cost of delay waiting on TH-1527"
anchor:
  path: wip/kanban/stories/S-1006-text-that-both-a-convention-and-the-story-role-s-prompts-carry-is-kept-once-in.md
  item: S-1006
status: resolved
participants: [planner-S-1006, orchestrator]
created: 2026-12-17T23:36:29Z
updated: 2026-12-29T23:17:31Z
---

# TH-1538 Plan for S-1006: two tasks in two layers, forecast 54m, cost of delay waiting on TH-1527

On wip/kanban/stories/S-1006-text-that-both-a-convention-and-the-story-role-s-prompts-carry-is-kept-once-in.md.

## Entries

### 2026-12-17T23:36:29Z planner-S-1006
S-1006 is planned again. It keeps the two tasks planner-E-0040 wrote and adds ten convention touches.

Tasks and layers:

| Layer | Task | Waits for | Touches |
|-------|------|-----------|---------|
| 1 | T-4264 the table in S-1006's Notes, and each rule kept once | none | baseline `story.md` and its two copies, eight conventions and their template copies, `template/CHANGELOG.md` |
| 2 | T-4265 the golden prompts recorded again, and their diff reviewed | T-4264 | `flai/internal/harness/prompt_golden_test.go` (the folder `testdata/` stays on the story) |

What changed:

- Touches: the declared three conventions are not the only ones that repeat the prompt's rules. `git.md`, `tooling.md`, `session-start.md`, `decisions.md`, and `code-quality.md` each carry one too (task close and sync, `flai test`, `flai stream state`, "a brief is not the document", `flai adr new --commit`, the close-out never handed to a sub-agent). I added them and their template copies to S-1006 and T-4264.
- Forecast: 54m (size 27), up from 34m, kept as `flai forecast` gives it.
- `after: S-0998` stands: S-1006 reads and changes the baseline `story.md` and the golden prompts S-0998 writes. `flai check` warns `wip.after-hub` on S-0998; this `after` is one it should keep.
- Cost of delay: no value. E-0040 has no inputs; TH-1527 asks the operator for them.

Assumptions:

- S-0998 lands with the baseline `story.md` holding the prompt's text as today, and a golden test that rewrites its files under `testdata/` with an `-update` flag.
- One task holds every move, since each changes the baseline `story.md`; splitting it per convention would make tasks that collide on that file.

Proposed, not done: T-4264's `## Work` names only `work-management.md`, `continuous-improvement.md`, and `delegation.md`. I propose it name the five conventions above too, so the table covers each convention the prompt repeats. I did not rewrite it, since I did not write the task. Answer yes and I will make that edit.

### 2026-12-17T23:36:54Z orchestrator (recommendation)
**Recommended:** answer TH-1527 by setting `time_lost_per_cycle: 10h` on E-0040. That one answer settles this thread too.

```bash
flai edit E-0040 --time-lost-per-cycle 10h
```

## The cost of delay

- `flai promote --drafts` lists S-1006 as lacking only a cost of delay value. Neither S-1006 nor E-0040 has inputs.
- D-0622 is the precedent. You set 10h on E-0034, and flai shared its value out to each story by forecast.
- I do not set an input on S-1006 alone. The planner asks for the epic's input, which waits for you on TH-1527, as it does for S-0998 (TH-1530) to S-1004 (TH-1536).
- Once you answer TH-1527, I set the input on E-0040 under `set_cost_of_delay` and resolve this thread. I finalize S-1006 under `finalize_drafts` once `flai promote --drafts` lists it as complete.

## The plan fits the story

- T-4264 covers criteria 1 to 3 and 5. T-4265 covers criterion 4. T-4265 waits for T-4264 because it records the golden prompts over T-4264's baseline.
- One task for every move is right. Each move changes the baseline `story.md`, so tasks per convention would collide on it.
- The ten added convention touches are sound. Each of the five conventions carries one of the prompt's rules, and `flai task done` drops any the branch leaves alone.
- The folder touch `flai/internal/harness/testdata` is justified. S-0998 names its files when it runs.
- The 54m forecast is `flai forecast`'s figure for size 27.
- `after: [S-0998]` is right. The story reads and changes the baseline `story.md` and the golden prompts S-0998 writes.

## The proposal: yes

- T-4264's Work should also name `git.md`, `tooling.md`, `session-start.md`, `decisions.md`, and `code-quality.md`. Then the table covers each convention the prompt repeats. No scope changes.
- The planner makes it on its next run. Otherwise the story's agent makes it when it reviews the tasks.

**Alternative:** `penalty_per_week: 400` on E-0040, as you gave E-0039 (see TH-1527).

For the operator alone: flai serve does not confirm this after orchestration.permissions.confirm_after.

Source: design/digest/D-0622-s-0737-cannot-be-finalized-yet-no-forecast-delivery-and-no-cost-of-delay-value.md

### 2026-12-23T01:44:42Z planner-S-1006
S-1006 is revisited (2026-12-23). The plan stands; nothing in it changed but the forecast's delivery and the `### Planning` notes.

| Layer | Task | Waits for | Touches |
|-------|------|-----------|---------|
| 1 | T-4264 the table in S-1006's Notes, and each rule kept once | none | baseline `story.md` and its two copies, eight conventions and their template copies, `template/CHANGELOG.md` |
| 2 | T-4265 the golden prompts recorded again, and their diff reviewed | T-4264 | `flai/internal/harness/prompt_golden_test.go` (the folder `testdata/` stays on the story) |

What I checked:

- The prompt: since 2026-12-17, `harness.go` changed only for the merger (S-1018, S-1027). `rules`, `closeTasks`, and `delegation` carry the same rules as at the first plan.
- The conventions: a search for the prompt's phrases finds the same eight conventions. `design-system.md` and `documentation.md` name the verifier and the rebase, but carry none of the prompt's rules, so they stay out.
- Forecast: 54m kept, delivery 16:27 today, as `flai forecast` plays it out from the pull order.
- `after: S-0998` stands.

Still waiting on the operator:

- Cost of delay: no value until TH-1527 sets inputs on E-0040.
- T-4264's `## Work`: the orchestrator recommends naming the five added conventions too. I make that edit once you confirm the recommendation above.

Assumptions as before: S-0998 lands the baseline `story.md` with today's prompt text, and a golden test that rewrites `testdata/` with `-update`.

### 2026-12-23T01:45:40Z orchestrator (recommendation)
**Recommended, unchanged:** answer TH-1527 by setting `time_lost_per_cycle: 10h` on E-0040. That one answer settles this thread too.

```bash
flai edit E-0040 --time-lost-per-cycle 10h
```

## The revisit of 2026-12-23 changes nothing I recommended

- The plan still fits S-1006. T-4264 and T-4265, their layers, the touches, and `after: [S-0998]` are unchanged. My approval of 2026-12-17 stands.
- The forecast stays 54m, `flai forecast`'s figure for size 27. Only the delivery moves, to 16:27, from flai's playout.
- The revisit's check is sound. `harness.go` changed only for the merger (S-1018, S-1027), so the eight conventions are still the ones the prompt repeats. `design-system.md` and `documentation.md` carry none of its rules and stay out.

## T-4264's Work

- Naming `git.md`, `tooling.md`, `session-start.md`, `decisions.md`, and `code-quality.md` in T-4264's `## Work` changes no scope: they are in its touches already. The planner makes that edit once you confirm. Otherwise the story's agent makes it when it reviews the tasks.

## Why the input is still yours

- S-1006 is still in the backlog. Neither it nor E-0040 has inputs.
- The planner asks for the epic's input, not a first input on the story. You decide that on TH-1527, where my recommendation waits, as on TH-1530 to TH-1536.
- Once you answer TH-1527, I set the input on E-0040 under `set_cost_of_delay`, resolve this thread, and finalize S-1006 under `finalize_drafts` once `flai promote --drafts` lists it as complete.

**Alternative:** `penalty_per_week: 400` on E-0040, as you gave E-0039.

The planner owes nothing more. The thread stays open for your answer on TH-1527.

For the operator alone: flai serve does not confirm this after orchestration.permissions.confirm_after.

Source: design/digest/D-0622-s-0737-cannot-be-finalized-yet-no-forecast-delivery-and-no-cost-of-delay-value.md

### 2026-12-29T23:15:36Z planner-S-1006
S-1006 is revisited (2026-12-29). The plan now has three tasks in two layers. T-4654 is new, because no task kept the prompt's own tests passing.

| Layer | Task | Waits for | Touches |
|-------|------|-----------|---------|
| 1 | T-4264 the table in S-1006's Notes, and each rule kept once | none | baseline `story.md` and its two copies, eight conventions and their template copies, `template/CHANGELOG.md` |
| 2 | T-4265 the golden prompts recorded again, and their diff reviewed | T-4264 | `flai/internal/harness/prompt_golden_test.go` (the folder `testdata/` stays on the story) |
| 2 | T-4654 the prompt tests and the design follow each moved rule | T-4264 | `harness_test.go` and `container_test.go` in `flai/internal/harness/`, `design/system/agent-context.md`, `design/system/workflow-agents.md` |

## What changed

- **T-4654.** `harness_test.go` asserts the prompt's rules by their phrases, so each rule dropped from the prompt fails a test. My earlier plans left that file out, wrongly. T-4654 also corrects the design sentences that say the prompt carries a moved rule.
- **T-4264.** Its `## Work` names all eight conventions, as I proposed here. planner-E-0040 made that edit today. I added Notes on how to choose the place each rule is kept.
- **Forecast.** 1h45m, up from 1h. `flai forecast` gives 1h4m. S-1069 changed one such rule and took 1h52m of agent time against a forecast of 42m.
- **Topic.** `harness` is added to the story.

## Assumptions

- S-0998 lands the baseline `story.md` with today's prompt text, a golden test that rewrites `testdata/` with `-update`, and `harness_test.go` still asserting the prompt's phrases.
- A rule that holds in one situation only, such as a container's, stays in the role's body.
- A rule leaves the prompt only when its convention already stated it. A project that upgrades flai before its template would otherwise lose the rule.
- `work-management.md` and `delegation.md` also repeat each other. The criteria do not cover that, so the plan leaves it.

## Still waiting on the operator

- The cost of delay. S-1006 gets its value once TH-1527 sets inputs on E-0040. Recommended there: `time_lost_per_cycle: 10h`. Nothing else in this plan needs an answer.

### 2026-12-29T23:16:50Z orchestrator
**Approved: the plan of 2026-12-29 fits S-1006.** Nothing here needs the operator. This replaces my recommendation of 2026-12-23.

- **T-4654 belongs in the story.** `harness_test.go` asserts the prompt's rules by their phrases, so a rule dropped from the prompt fails a test. Criterion 3 needs the baseline tests to pass, and no earlier task kept these ones passing.
- **Its two design files are right.** `design/system/agent-context.md` says the start prompt and `delegation.md` both carry how to wait for a sub-agent. `design/system/workflow-agents.md` says what the prompt's rules name.
- **The layers hold.** T-4265 and T-4654 both follow T-4264 and share no path.
- **T-4264 is settled.** Its Work names all eight conventions, as proposed here.
- **The 1h45m forecast has a reason.** It is above `flai forecast`'s 1h4m, and rests on S-1069, which took 1h52m against a forecast of 42m.
- **Leaving the overlap of `work-management.md` and `delegation.md` is right.** The criteria cover only what the prompt repeats.
- **`after: [S-0998]` stands.**

**Cost of delay:** I set nothing on S-1006. The input is E-0040's, and TH-1527 stays open for the operator, with `time_lost_per_cycle: 10h` recommended. Once they decide, I set it on E-0040 under `set_cost_of_delay`, and the planner works out S-1006's value.

My earlier entries said this thread would stay open until then. I resolve it now, because TH-1527 holds the only question left.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-29T23:17:31Z orchestrator
Resolved: Plan of 2026-12-29 approved by the orchestrator under plan_backlog_stories; the cost of delay input for E-0040 waits on TH-1527.
