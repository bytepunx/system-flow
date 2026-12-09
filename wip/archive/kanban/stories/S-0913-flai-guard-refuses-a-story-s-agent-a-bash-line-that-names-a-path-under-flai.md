---
id: S-0913
type: story
nature: improvement
title: flai guard refuses a story's agent a Bash line that names a path under flai/internal/kluster/, reading it as the kluster program
status: done
owner: alex
created: 2026-12-09T00:06:22Z
updated: 2026-12-09T16:34:43Z
transitions:
  - to: ready
    at: 2026-12-09T05:12:10Z
    by: alex
  - to: in-progress
    at: 2026-12-09T15:46:28Z
    by: agent-S-0913
  - to: review
    at: 2026-12-09T16:33:27Z
    by: agent-S-0913
  - to: done
    at: 2026-12-09T16:34:43Z
    by: orchestrator
tags: [flai, guard]
topics: [guard, kluster]
touches: [flai/internal/guard/guard_shell.go, flai/internal/guard/guard_test.go, flai/internal/guard/kluster_test.go, design/system/kluster.md, docs/users/flai.md, design/issues/I-0434-flai-guard-refuses-a-story-s-agent-a-bash-line-that-names-a-path-under-flai.md, design/issues/summary.md, flai/internal/guard/guard_rules.go]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 2829
  priced_by: harness
  turns:
    - day: 2026-12-09
      ceremony: 3
      work: 72
  models:
    - model: claude-opus-5-5
      input: 158
      output: 19195
      cache_read: 18782183
      cache_write: 275935
      cost: 6.3484
  strategic:
    - kind: planner
      seconds: 32
      estimated: true
      models:
        - model: claude-haiku-5-5
          input: 60
          output: 258
          cache_read: 5042320
          cache_write: 73783
          cost: 0.3499
        - model: claude-opus-5-5
          input: 170
          output: 7525
          cache_read: 11199882
          cache_write: 131020
          cost: 3.4244
    - kind: orchestrator
      seconds: 102
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 27
          output: 257
          cache_read: 939421
          cache_write: 121882
          cost: 0.3582
        - model: claude-sonnet-5-5
          input: 4
          output: 44
          cache_read: 14474
          cache_write: 30713
          cost: 0.038
cost_of_delay:
  inputs:
    time_lost_per_cycle: 4m
    by: flai
    at: 2026-12-09T00:06:22Z
  value: 10
  by: planner-S-0913
  at: 2026-12-09T05:05:39Z
forecast:
  duration: 45m
  delivery: 2026-12-09T16:26:00Z
  basis: "Its own forecast of 45m; 1st in the pull order with an in-progress limit of 3, behind S-0901, S-0911 and S-0920."
  by: flai
  at: 2026-12-09T15:31:12Z
finalized:
  by: alex
  at: 2026-12-09T05:11:59Z
---
# S-0913 flai guard refuses a story's agent a Bash line that names a path under flai/internal/kluster/, reading it as the kluster program

## Goal

This story remediates [I-0434](../../../design/issues/I-0434-flai-guard-refuses-a-story-s-agent-a-bash-line-that-names-a-path-under-flai.md), "flai guard refuses a story's agent a Bash line that names a path under flai/internal/kluster/, reading it as the kluster program". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0434 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0434 is closed with `flai issue close I-0434 --reason` saying what fixed it

## Tasks
- T-3839 flai guard's parser keeps a brace expansion inside its word and splits only at a group's braces
- T-3841 Say in kluster.md and the users' guide that a brace expansion stays in its word for flai guard
- T-3842 Close I-0434 with what fixed it

## Notes

Cost of delay inputs set by flai from I-0434. time_lost_per_cycle 4m: 5m per occurrence × 1 occurrence ÷ 1.4 cycles of 168h (first reported 2026-11-29T10:20:46Z, 9.6 days before this story).

### Planning

The cause, read from the code: `parse` in `flai/internal/guard/guard_shell.go` splits a simple command at every `{` and `}` outside quotes, not only at a group's reserved words. A brace expansion such as `flai/internal/serve/{kluster.go,request.go} flai/internal/kluster/{deploy.go,request.go}` therefore leaves `flai/internal/kluster/` as the first word of a simple command of its own. `runsKluster` takes `path.Base` of that word, `kluster`, for the program, and `klusterLine` refuses the line, naming the call `"flai/internal/kluster/"` exactly as I-0434's instance quotes it. The issue's own suggestion, matching `kluster` only as a command word, is already what `runsKluster` does; the command word is wrong because the parser split inside a word.

Proposed fix: `parse` keeps a brace expansion inside its word, and splits at `{` and `}` only where they are a group's reserved words, `{` as a word of its own where a command begins and `}` as a word of its own where a command begins (after `;`, `&`, a newline, or blanks after one). `{}` stays a word, and `{ a; b; }` still splits into `a` and `b`, as `TestCommandsKeepARedirectionWhole` checks.

Touches:

| Path | Source | Why |
|------|--------|-----|
| `flai/internal/guard/guard_shell.go` | layout | `parse`, where the split happens |
| `flai/internal/guard/guard_test.go` | layout | `TestCommandsKeepARedirectionWhole` holds the parser's split cases |
| `flai/internal/guard/kluster_test.go` | layout | the guard's kluster-line tests, where the I-0434 line is reproduced |
| `design/system/kluster.md` | design | its "What `flai guard` refuses on every line" bullet describes `runsKluster` |
| `docs/users/flai.md` | design | its paragraph on how the guard reads a command line |
| `design/issues/I-0434-…md`, `design/issues/summary.md` | criteria | `flai issue close` writes both |

`flai touches suggest S-0913` listed nothing, since the story declared no touches. `guard_rules.go` is left out: `runsKluster` needs no change once the parser keeps the word whole.

Figures: flai forecast answered 2m with no touches, then 19m with these seven; raised to 45m, for the reasons in the forecast's basis. Cost of delay value 10 USD a week, as flai cod computed from the 4m per 168h cycle at 150 USD an hour; it stands.

No `after`: the story reads no other story's output.

### Accepted by the orchestrator

- Verified: d70d00e770197cdb5d7b8bab0c363c6f7ad5c4c6
- At: 2026-12-09T16:34:43Z

Verdict: met at d70d00e770197cdb5d7b8bab0c363c6f7ad5c4c6
- 1: flai/internal/guard/guard_shell.go, flai/internal/guard/guard_rules.go, flai/internal/guard/kluster_test.go, flai/internal/guard/guard_test.go, design/system/kluster.md, docs/users/flai.md
- 2: design/issues/I-0434-flai-guard-refuses-a-story-s-agent-a-bash-line-that-names-a-path-under-flai.md, design/issues/summary.md
