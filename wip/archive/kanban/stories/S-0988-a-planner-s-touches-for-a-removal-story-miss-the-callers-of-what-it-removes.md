---
id: S-0988
type: story
nature: improvement
title: A planner's touches for a removal story miss the callers of what it removes
status: done
owner: alex
created: 2026-12-17T08:26:30Z
updated: 2026-12-17T12:10:57Z
transitions:
  - to: ready
    at: 2026-12-17T08:34:12Z
    by: assistant-c-20261217T082810Z-f9ac7c
  - to: in-progress
    at: 2026-12-17T10:47:25Z
    by: agent-S-0988
  - to: review
    at: 2026-12-17T12:09:02Z
    by: agent-S-0988
  - to: done
    at: 2026-12-17T12:10:57Z
    by: orchestrator
tags: [flai, planning]
topics: [planning]
touches: [flai/internal/storygit/refs.go, flai/internal/storygit/refs_test.go, flai/cmd/touches.go, flai/cmd/touches_test.go, docs/users/flai-reference.md, docs/operators/settings.md, design/workflows/roles/planner.md, template/root/design/workflows/roles/planner.md, flai/internal/roles/baseline/planner.md, flai/internal/roles/start_test.go, design/conventions/strategic-agents.md, template/root/design/conventions/strategic-agents.md, template/CHANGELOG.md, design/system/strategic-agents.md, design/system/flai-cli.md, docs/users/flai.md, design/issues/I-0469-a-planner-s-touches-for-a-removal-story-miss-the-callers-of-what-it-removes.md, design/issues/summary.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 4907
  priced_by: harness
  turns:
    - day: 2026-12-17
      ceremony: 1
      test_runs: 2
      work: 93
  subagents:
    - type: general-purpose
      runs: 2
      calls: 31
      cost: 0.4688
      last: 2026-12-17T11:12:04Z
  models:
    - model: claude-opus-5-5
      input: 270
      output: 48650
      cache_read: 29671772
      cache_write: 525017
      cost: 10.5324
  strategic:
    - kind: planner
      seconds: 71
      estimated: true
      models:
        - model: claude-haiku-5-5
          input: 36
          output: 153
          cache_read: 4135644
          cache_write: 40157
          cost: 0.2848
        - model: claude-opus-5-5
          input: 225
          output: 14942
          cache_read: 21510901
          cache_write: 203880
          cost: 6.9135
    - kind: orchestrator
      seconds: 136
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 26
          output: 269
          cache_read: 932219
          cache_write: 121743
          cost: 0.3804
        - model: claude-sonnet-5-5
          input: 6
          output: 55
          cache_read: 45335
          cache_write: 36075
          cost: 0.0684
cost_of_delay:
  inputs:
    time_lost_per_cycle: 40m
    by: flai
    at: 2026-12-17T08:26:30Z
  value: 100
  by: planner-S-0988
  at: 2026-12-17T08:33:02Z
forecast:
  duration: 1h30m
  delivery: 2026-12-17T12:20:00Z
  basis: "Its own forecast of 1h30m; 2nd in the pull order with an in-progress limit of 2, behind S-0980, S-0991 and S-0981."
  by: flai
  at: 2026-12-17T09:44:00Z
finalized:
  by: system-flow
  at: 2026-12-17T08:34:04Z
---
# S-0988 A planner's touches for a removal story miss the callers of what it removes

## Goal

This story remediates [I-0469](../../../design/issues/I-0469-a-planner-s-touches-for-a-removal-story-miss-the-callers-of-what-it-removes.md), "A planner's touches for a removal story miss the callers of what it removes". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0469 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0469 is closed with `flai issue close I-0469 --reason` saying what fixed it

## Tasks
- T-4188 storygit lists the tracked files that name a word, outside the folders flai writes
- T-4189 flai touches suggest --refs lists the files that name what a story removes or renames
- T-4190 The planner's role file and convention tell it to run --refs on what a story removes or renames
- T-4191 The strategic agents design, the CLI design, and the users' guide describe flai touches suggest --refs
- T-4193 Close I-0469 naming flai touches suggest --refs and the planner's guidance

## Notes

Cost of delay inputs set by flai from I-0469. time_lost_per_cycle 40m: 40m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-12T04:24:33Z, 5.2 days before this story; under one cycle counts as one).

### Planning

Proposed solution, from I-0469's one instance (S-0945: 37 touches planned, about 95 files changed). The planner's only mechanical source of touches is `flai touches suggest`, which counts co-change in git history. A removal's callers are found by what names the removed thing, not by what changed with it, so co-change misses them. The fix has two parts:

- `flai touches suggest S-nnnn --refs <word>`, repeatable, lists apart from the co-change list every tracked file outside the folders flai writes (`wip/`, and the design folder's `digest/`, `analysis/`, and `issues/`) that names the word as a whole word, through `git grep` in the main checkout. With `--refs`, a story that touches nothing yet is not refused. `--json` gains `refs`, one entry per word with its files.
- The planner's guidance (its role file's start prompt and body, in all three copies, and the strategic-agents convention, in both copies) tells it: for a story that removes or renames a key, field, flag, command, type, or function, run `--refs` on each name, keep every file it lists among the touches or say under `### Planning` why one is left out, and size the forecast from those touches.

Touches, where each came from:

| Touch | From |
|-------|------|
| `flai/cmd/touches.go`, `flai/cmd/touches_test.go` | layout: the command (`newTouchesSuggestCmd`) and its tests; co-change with the role file |
| `flai/internal/storygit/refs.go`, `flai/internal/storygit/refs_test.go` | layout: new, beside `storygit/cochange.go`, which reads git for the co-change list |
| `docs/users/flai-reference.md`, `docs/operators/settings.md` | layout: generated from the command's flags by `make flai-reference`; `TestReferenceIsCurrent` and `TestFlagIndexIsCurrent` fail until regenerated |
| `design/workflows/roles/planner.md`, `template/root/design/workflows/roles/planner.md`, `flai/internal/roles/baseline/planner.md` | design: the planner's start prompt and body name `flai touches suggest`; co-change lists the baseline copy; `TestBaselineIsTheTemplatesRoles` keeps the last two byte-equal |
| `flai/internal/roles/start_test.go` | layout: pins the planner's sentences in the start prompt and the body |
| `design/conventions/strategic-agents.md`, `template/root/design/conventions/strategic-agents.md` | design: "As the planner" names `flai touches suggest` |
| `template/CHANGELOG.md` | layout: the template's convention and role file change |
| `design/system/strategic-agents.md` | design: § Enriching a story, its command table and § Touches from co-change |
| `design/system/flai-cli.md` | design: the command's row |
| `docs/users/flai.md` | design: the user guide's `flai touches suggest` paragraph |
| `design/issues/I-0469-…md`, `design/issues/summary.md` | criterion 2: `flai issue close` writes both |

The story declared no touches, so none was kept. `flai touches suggest` refused the story with none, and run from `flai/cmd/touches.go`, `flai/internal/planning/cochange.go`, and `design/workflows/roles/planner.md` it listed, at two or more of 19 commits, the files above and others (`flai/internal/mcpserver/items_write.go`, `flai/internal/itemedit/itemedit.go`, the other role files) that this change does not reach: no MCP tool or host method serves `touches suggest`, and the guard's `cliReads` gates subcommands, not flags, so `flai/internal/guard/guard_tables.go` needs no change.

Forecast: `flai forecast` gave 39m (115 s per unit of size over 232 done large improvement stories on claude-opus-5-5, size 20) and delivery 2026-12-17T13:04Z. Raised to 1h30m, since a third of the size is three byte-identical role copies and two convention copies that each take a careful edit, the new flag reads git and needs a test with a real repository, and the reference is regenerated. I-0469's own instance is a story forecast by size that ran three times over. Delivery moved by the same play-out to 2026-12-17T14:14Z.

Cost of delay: `flai cod` gave 100 USD a week from the operator's input of 40m lost per 168h cycle at 150 USD an hour. It stands.

No `after`: the story reads no other open story's output.

### Accepted by the orchestrator

- Verified: 8b18e68cc72dbc19fbf43290487d217c1bfe3754
- At: 2026-12-17T12:10:57Z

Verdict: pass
- 1: flai/internal/storygit/refs.go, flai/internal/storygit/refs_test.go, flai/cmd/touches.go, flai/cmd/touches_test.go, design/workflows/roles/planner.md, template/root/design/workflows/roles/planner.md, flai/internal/roles/baseline/planner.md, flai/internal/roles/start_test.go, design/conventions/strategic-agents.md, template/root/design/conventions/strategic-agents.md, template/CHANGELOG.md, design/system/strategic-agents.md, design/system/flai-cli.md, docs/users/flai.md, docs/users/flai-reference.md, docs/operators/settings.md
- 2: design/issues/I-0469-a-planner-s-touches-for-a-removal-story-miss-the-callers-of-what-it-removes.md, design/issues/summary.md
