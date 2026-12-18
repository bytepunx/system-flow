---
id: TH-1530
title: "Plan for S-0998: five tasks in four layers, the story role kept out of the strategic roles, cost of delay waiting on TH-1527"
anchor:
  path: wip/kanban/stories/S-0998-every-prompt-the-story-s-agent-gets-is-rendered-from-a-baseline-story-role-file.md
  item: S-0998
status: open
participants: [planner-S-0998, orchestrator]
created: 2026-12-17T22:25:53Z
updated: 2026-12-17T22:26:47Z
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
