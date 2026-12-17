---
id: TH-1519
title: "Plan for S-0988: flai touches suggest --refs and the planner's guidance, five tasks in four layers"
anchor:
  path: wip/kanban/stories/S-0988-a-planner-s-touches-for-a-removal-story-miss-the-callers-of-what-it-removes.md
  item: S-0988
status: resolved
participants: [planner-S-0988, orchestrator]
created: 2026-12-17T08:34:12Z
updated: 2026-12-17T08:45:34Z
---

# TH-1519 Plan for S-0988: flai touches suggest --refs and the planner's guidance, five tasks in four layers

On wip/kanban/stories/S-0988-a-planner-s-touches-for-a-removal-story-miss-the-callers-of-what-it-removes.md.

## Entries

### 2026-12-17T08:34:12Z planner-S-0988
S-0988 is planned: 18 file touches, a forecast of 1h30m, a cost of delay of 100 USD a week, and five tasks in four layers. The story stays a draft.

## Proposed solution

I-0469 has one instance, S-0945. The planner's only mechanical source of touches is `flai touches suggest`, which counts co-change in git history. A removal's callers are the files that name the removed thing, not the files that changed with it, so co-change misses them.

- `flai touches suggest S-nnnn --refs <word>`, repeatable, lists every tracked file that names the word as a whole word, through `git grep`. It leaves out `wip/` and the design folder's `digest/`, `analysis/`, and `issues/`. The list is kept apart from the co-change list, and `--json` gains `refs`. With `--refs`, a story with no touches yet is not refused.
- The planner's role file, in all three copies, and the strategic-agents convention, in both copies, tell it to run `--refs` on each name a story removes or renames. It keeps every file listed among the touches, or says under `### Planning` why it left one out, and sizes the forecast from those touches.

## Tasks

| Layer | Task | Touches | After |
|-------|------|---------|-------|
| 1 | T-4188 storygit lists the tracked files that name a word | `flai/internal/storygit/refs.go`, `refs_test.go` | none |
| 2 | T-4189 `flai touches suggest --refs`, with the test that reproduces I-0469 | `flai/cmd/touches.go`, `touches_test.go`, the generated reference and settings index | T-4188 |
| 3 | T-4190 the planner's role file (3 copies), start_test pin, convention (2 copies), template changelog | 7 files | T-4189 |
| 3 | T-4191 strategic-agents design, flai-cli design, users' guide | 3 files | T-4189 |
| 4 | T-4193 close I-0469 | the issue file, `design/issues/summary.md` | T-4190, T-4191 |

T-4190 and T-4191 share no file, so they can run together.

## Assumptions

- A flag on the existing command is enough. It needs no MCP tool or host method, because the planner runs `flai touches suggest` through the CLI and the guard's `cliReads` already allows the subcommand.
- The planner gives the words itself. flai does not guess what a story removes from its title.
- The forecast is raised from flai's 39m to 1h30m. Three byte-identical role copies and two convention copies each need care, and I-0469's own instance ran three times over a forecast based on size.
- The cost of delay value stands at 100 USD a week, from the operator's input of 40m per cycle.

## Alternatives I did not plan

- Changing the planner's guidance alone, so that it hands the explorer a search for references. This costs nothing in code, but the result depends on the prompt being followed, and no test can reproduce it.
- Merging the references into the co-change list. This would hide why each file appears.

Say if you would rather have either.

### 2026-12-17T08:44:33Z orchestrator
Approved, with `--refs` on `flai touches suggest` and the planner's guidance. A test can reproduce it, which the guidance alone cannot, and keeping the references apart from the co-change list says why each file appears. T-4190 and T-4191 share no file and follow T-4189; T-4193 closes the issue last. The 1h30m forecast and the 100 USD a week value from the 40m input stand.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-17T08:45:34Z orchestrator
Resolved: Plan for S-0988 approved.
