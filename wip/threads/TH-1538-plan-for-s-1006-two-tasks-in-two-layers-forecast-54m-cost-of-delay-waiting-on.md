---
id: TH-1538
title: "Plan for S-1006: two tasks in two layers, forecast 54m, cost of delay waiting on TH-1527"
anchor:
  path: wip/kanban/stories/S-1006-text-that-both-a-convention-and-the-story-role-s-prompts-carry-is-kept-once-in.md
  item: S-1006
status: open
participants: [planner-S-1006, orchestrator]
created: 2026-12-17T23:36:29Z
updated: 2026-12-17T23:36:54Z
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
