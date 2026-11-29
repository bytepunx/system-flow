---
id: S-0858
type: story
nature: remediation
title: flai guard refuses a strategic agent's flai command when an argument is the word git and more words follow, so the curator cannot write a digest entry with --topic git unless it is the last flag
status: done
owner: alex
created: 2026-11-29T07:35:33Z
updated: 2026-11-29T08:42:46Z
transitions:
  - to: ready
    at: 2026-11-29T07:38:55Z
    by: orchestrator
  - to: in-progress
    at: 2026-11-29T07:39:04Z
    by: agent-S-0858
  - to: review
    at: 2026-11-29T08:25:11Z
    by: agent-S-0858
  - to: done
    at: 2026-11-29T08:42:46Z
    by: orchestrator
tags: [flai]
topics: [guard]
touches: [flai/internal/guard/guard_refusals.go, flai/internal/guard/curate_test.go, flai/internal/guard/guard_test.go, design/system/flai-cli.md, design/issues/I-0427-a-story-made-from-an-issue-that-is-still-uncommitted-in-the-main-checkout.md, design/issues/summary.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 2781
  priced_by: harness
  turns:
    - day: 2026-11-29
      test_runs: 1
      work: 107
  models:
    - model: claude-opus-5-5
      input: 228
      output: 24369
      cache_read: 26929256
      cache_write: 268613
      cost: 8.023
  strategic:
    - kind: orchestrator
      seconds: 214
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 60
          output: 497
          cache_read: 2392467
          cache_write: 238678
          cost: 0.8502
        - model: claude-sonnet-5-5
          input: 14
          output: 943
          cache_read: 178083
          cache_write: 40800
          cost: 0.1812
cost_of_delay:
  inputs:
    time_lost_per_cycle: 40m
    by: flai
    at: 2026-11-29T07:35:33Z
  value: 100
  by: planner-S-0858
  at: 2026-11-29T07:37:51Z
forecast:
  duration: 45m
  delivery: 2026-11-29T09:00:00Z
  basis: "flai's 19m (157 s per unit over 73 medium remediations, size 7) raised to 45m for the kluster exec and wrapper cases the fix must keep refused and an integration close-out of 10-11 minutes as S-0852's and S-0855's took today; delivery once the draft is finalized and pulled behind S-0813 and S-0241."
  by: planner-S-0858
  at: 2026-11-29T07:37:51Z
finalized:
  by: orchestrator
  at: 2026-11-29T07:38:35Z
---
# S-0858 flai guard refuses a strategic agent's flai command when an argument is the word git and more words follow, so the curator cannot write a digest entry with --topic git unless it is the last flag

## Goal

This story remediates [I-0426](../../../design/issues/I-0426-flai-guard-refuses-a-strategic-agent-s-flai-command-when-an-argument-is-the.md), "flai guard refuses a strategic agent's flai command when an argument is the word git and more words follow, so the curator cannot write a digest entry with --topic git unless it is the last flag". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0426 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0426 is closed with `flai issue close I-0426 --reason` saying what fixed it

## Tasks
- T-3663 flai guard reads the words after a known flai command as its arguments, not as programs, but for what flai kluster exec runs
- T-3664 The flai guard row in flai-cli.md says a known flai command's arguments are not programs, and I-0426 is closed

## Notes

Cost of delay inputs set by flai from I-0426. time_lost_per_cycle 40m: 40m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-11-29T07:35:28Z, 0 days before this story; under one cycle counts as one).

### Planning

Proposed fix, from the instance in TH-1339: `Guard.refuse` in `flai/internal/guard/guard_refusals.go` looks at every word of a simple command to find a program behind a wrapper, so the word `git` given as the value of a flai flag (`--topic git --topic go`) takes the `git` branch, and `gitSubcommand` reads `go` as git's subcommand. Once a word is flai run with one of the commands the guard knows (`g.Commands`), the words after it are flai's arguments, not programs: `refuse` stops looking at them. The one flai command that runs another program, `flai kluster exec <story> -- <command>`, keeps the words after its `--` checked as a command line, as today. A flai word whose command the guard does not know keeps today's scan of the words after it.

Touches:

- `flai/internal/guard/guard_refusals.go`: design. `refuse` is where the scan lives (TH-1339, I-0426).
- `flai/internal/guard/curate_test.go`: declared by the issue's instance. `TestTheCuratorReadsAndWritesDigestEntries` covers `--topic git` only as the last flag; the reproducing test goes beside it.
- `flai/internal/guard/guard_test.go`: co-change (40% of the five commits that changed `guard_refusals.go`) and layout. The planner's and the analyzer's cases, and the cases that must stay refused, such as `flai kluster exec S-0001 -- git push` and `flai show S-0001; git push`.
- `design/system/flai-cli.md`: design. The `flai guard` row says the guard "looks at every word of each, not only the first"; it gains the rule that a known flai command's arguments are not programs.
- `design/issues/I-0426-…md`: the second criterion, `flai issue close I-0426 --reason`.
- Left out: `flai/internal/guard/guard_rules.go`, which co-changed in all five commits, since the fix reads its `kluster exec` helper and changes nothing there; `flai task done` widens the touches if it does.

Figures:

- Forecast: 45m. flai's `flai forecast` gives 19m, 157 s per unit of size over 73 done medium remediations, times size 7. Raised because the fix must keep refused every program a flai word does run (`flai kluster exec … --`) and every wrapper case its tests cover, and because the close-out runs the integration tier for a change under `flai/`, 10–11 minutes as S-0852's and S-0855's took today. Delivery 2026-11-29T09:00Z, once the draft is finalized and pulled behind S-0813 and S-0241.
- Cost of delay: 100 USD a week, `flai cod`'s figure from the input of 40m lost per 168h cycle at 150 USD an hour. It stands: the curator's workaround, `--topic git` as the last flag, holds meanwhile.
- No `after`: the story reads no other open story's output.

Tasks: T-3663 changes `refuse` and adds the tests (layer 1). T-3664 writes the rule in `design/system/flai-cli.md` and closes I-0426 (layer 2, after T-3663, since it describes and closes on the rule T-3663 lands).

### Accepted by the orchestrator

- Verified: e68d45b5a5f705780cc716526b4edf97a78f1d70
- At: 2026-11-29T08:42:46Z

Verdict: pass, verified at e68d45b5a5f705780cc716526b4edf97a78f1d70; close-out passed every tier there.
- 1: flai/internal/guard/guard_refusals.go, flai/internal/guard/curate_test.go, flai/internal/guard/guard_test.go, design/system/flai-cli.md
- 2: design/issues/I-0427-a-story-made-from-an-issue-that-is-still-uncommitted-in-the-main-checkout.md, design/issues/summary.md
