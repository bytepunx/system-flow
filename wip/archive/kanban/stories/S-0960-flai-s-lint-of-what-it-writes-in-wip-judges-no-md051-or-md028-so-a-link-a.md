---
id: S-0960
type: story
nature: remediation
title: flai's lint of what it writes in wip judges no MD051 or MD028, so a link a planner wrote in a task and the orchestrator quoted in its activity log refused four acceptances until the operator fixed the lines
status: done
owner: alex
created: 2026-12-14T20:13:57Z
updated: 2026-12-14T21:55:12Z
transitions:
  - to: ready
    at: 2026-12-14T20:29:29Z
    by: orchestrator
  - to: in-progress
    at: 2026-12-14T20:37:26Z
    by: agent-S-0960
  - to: review
    at: 2026-12-14T21:53:39Z
    by: agent-S-0960
  - to: done
    at: 2026-12-14T21:55:12Z
    by: orchestrator
tags: [flai, mdlint]
topics: [markdown, lint]
touches: [flai/internal/mdlint/mdlint.go, flai/internal/mdlint/rules.go, flai/internal/mdlint/fragments.go, flai/internal/mdlint/mdlint_test.go, flai/internal/mdlint/testdata/cases/link-fragments.md, flai/internal/mdlint/testdata/cases/blockquote.md, flai/internal/mdlint/testdata/cases/expected.txt, flai/internal/mdlint/quote.go, flai/internal/mdlint/quote_test.go, flai/internal/serve/activity.go, flai/internal/serve/activity_test.go, flai/internal/workitem/lint_test.go, flai/internal/digest/write_test.go, design/system/flai-cli.md, design/issues/I-0473-flai-s-lint-of-what-it-writes-in-wip-judges-no-md051-or-md028-so-a-link-a.md, design/issues/summary.md, flai/internal/mdlint/inline.go, flai/internal/mdlint/doc.go]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 4583
  priced_by: harness
  turns:
    - day: 2026-12-14
      ceremony: 4
      test_runs: 3
      hand_edits: 1
      work: 67
  subagents:
    - type: general-purpose
      runs: 4
      calls: 72
      cost: 3.1212
      last: 2026-12-14T21:19:30Z
  models:
    - model: claude-opus-5-5
      input: 318
      output: 121920
      cache_read: 18236689
      cache_write: 899053
      cost: 11.1672
  strategic:
    - kind: planner
      seconds: 231
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 72
          output: 24420
          cache_read: 5354621
          cache_write: 193171
          cost: 3.105
    - kind: orchestrator
      seconds: 167
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 43
          output: 404
          cache_read: 1457928
          cache_write: 224253
          cost: 0.5952
        - model: claude-sonnet-5-5
          input: 4
          output: 32
          cache_read: 14109
          cache_write: 30741
          cost: 0.0379
    - kind: analyzer
      seconds: 98
      estimated: true
      models:
        - model: claude-fable-5-2
          input: 7
          output: 5231
          cache_read: 623054
          cache_write: 28285
          cost: 0.7865
        - model: claude-haiku-5-5
          input: 33
          output: 12547
          cache_read: 2158055
          cache_write: 43062
          cost: 0.1387
cost_of_delay:
  inputs:
    time_lost_per_cycle: 4h
    by: flai
    at: 2026-12-14T20:13:57Z
  value: 600
  by: planner-S-0960
  at: 2026-12-14T20:18:31Z
forecast:
  duration: 1h30m
  delivery: 2026-12-14T22:18:00Z
  basis: "Its own forecast of 1h30m; 1st in the pull order with an in-progress limit of 2, behind S-0963 and S-0964."
  by: flai
  at: 2026-12-14T20:29:33Z
finalized:
  by: orchestrator
  at: 2026-12-14T20:29:00Z
---
# S-0960 flai's lint of what it writes in wip judges no MD051 or MD028, so a link a planner wrote in a task and the orchestrator quoted in its activity log refused four acceptances until the operator fixed the lines

## Goal

This story remediates [I-0473](../../../design/issues/I-0473-flai-s-lint-of-what-it-writes-in-wip-judges-no-md051-or-md028-so-a-link-a.md), "flai's lint of what it writes in wip judges no MD051 or MD028, so a link a planner wrote in a task and the orchestrator quoted in its activity log refused four acceptances until the operator fixed the lines", which the analysis in [2026-12-14-all.md](../../../design/analysis/2026-12-14-all.md) found. The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0473 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0473 is closed with `flai issue close I-0473 --reason` saying what fixed it

## Tasks
- T-4066 Judge MD051 link fragments in flai's markdown lint as markdownlint-cli2 does
- T-4067 Judge MD028 blank lines inside a blockquote in flai's markdown lint
- T-4068 Put a fragment link in a code span where flai serve quotes a run's reply into an activity summary
- T-4069 Reproduce I-0473's two writes as refused, record the rules in flai-cli.md, and close I-0473

## Notes

The analyzer found I-0473: the analysis the goal links gives its evidence.

Cost of delay inputs set by flai from I-0473. time_lost_per_cycle 4h carried over from I-0473's Impact section. Its Impact time_lost_per_cycle was taken rather than the 4h derived from its cost and count.

Strategic usage carried over from I-0473: analyzer 1m38s, 0.9252 USD.

### Planning

The proposed fix, from I-0473's instances: flai's lint (`flai/internal/mdlint`, ADR-0061) gains MD051 and MD028, matched to markdownlint-cli2 on fixtures. The guard every wip writer and `flai digest` already call then refuses the task body and the digest entries that reached main. flai serve's run-end activity summary, text no agent checked, puts a fragment-only link in a code span, as it does a bare URL, so that the new rule never loses an entry.

Touches:

- Layout, from reading `flai/internal/mdlint`: `mdlint.go` registers the rules, `rules.go` holds their checks, `fragments.go` is new for MD051, and `mdlint_test.go` with `testdata/cases/expected.txt` compares them with markdownlint-cli2. The fixtures are `link-fragments.md` (new) and `blockquote.md`.
- Layout: `quote.go` and `quote_test.go` hold `QuoteBareURLs`, which `flai/internal/serve/activity.go` applies to the run-end summary (`activity_test.go` tests it).
- Layout: `flai/internal/workitem/lint_test.go` and `flai/internal/digest/write_test.go` hold the guard's tests for item and digest writes, where the reproductions go.
- Design: `design/system/flai-cli.md`'s internal structure line for `mdlint/` names the rules added since ADR-0061.
- Design: the I-0473 issue file and `design/issues/summary.md`, which `flai issue close` changes.
- Co-change: `flai touches suggest` listed only the repository's hub files (`docs/users/flai.md` at 26% and below), none specific to these paths, so none was added. No command changes, so `docs/users` needs no change.

The story declared no touches, so all of them are predicted. No folder touch.

Forecast: `flai forecast` gave 41m (135 s per size unit over 114 large remediation stories, size 18). Raised to 1h30m: the story adds two rules matched to markdownlint-cli2, a quoting helper, and two reproductions. Each past single-rule mdlint story took 16m to 48m (S-0262, S-0836). Delivery follows from its place behind S-0241.

Cost of delay: `flai cod` gives 600 USD a week from the operator's input, time_lost_per_cycle 4h, at 150 USD an hour over one 168h cycle a week. It stands: the instance cost about 4h of review wait on each of four stories, and recurs whenever an agent writes a fragment link.

No `after`: the story reads no other story's output.

### Accepted by the orchestrator

- Verified: 570e732aecf75fea475cf3ddf3077618d647f770
- At: 2026-12-14T21:55:12Z

Verdict: pass
- 1: flai/internal/mdlint/fragments.go, flai/internal/mdlint/rules.go, flai/internal/mdlint/mdlint.go, flai/internal/mdlint/inline.go, flai/internal/mdlint/doc.go, flai/internal/mdlint/quote.go, flai/internal/mdlint/quote_test.go, flai/internal/mdlint/mdlint_test.go, flai/internal/mdlint/testdata/cases/link-fragments.md, flai/internal/mdlint/testdata/cases/blockquote.md, flai/internal/mdlint/testdata/cases/expected.txt, flai/internal/serve/activity.go, flai/internal/serve/activity_test.go, flai/internal/workitem/lint_test.go, flai/internal/digest/write_test.go, design/system/flai-cli.md
- 2: design/issues/I-0473-flai-s-lint-of-what-it-writes-in-wip-judges-no-md051-or-md028-so-a-link-a.md, design/issues/summary.md
