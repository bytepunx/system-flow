---
id: S-0904
type: story
nature: improvement
title: A formula input's value is substituted raw into a step's command line, and only ADR-0273's wording keeps the orchestrator's judgement shell-safe
status: done
owner: alex
created: 2026-12-09T00:06:14Z
updated: 2026-12-10T01:39:12Z
transitions:
  - to: ready
    at: 2026-12-09T05:09:06Z
    by: orchestrator
  - to: backlog
    at: 2026-12-09T05:12:18Z
    by: alex
  - to: ready
    at: 2026-12-09T17:16:18Z
    by: orchestrator
  - to: in-progress
    at: 2026-12-10T01:01:12Z
    by: agent-S-0904
  - to: review
    at: 2026-12-10T01:38:01Z
    by: agent-S-0904
  - to: done
    at: 2026-12-10T01:39:12Z
    by: orchestrator
tags: [flai, template]
topics: [formulas]
touches: [flai/internal/formulas/formulas.go, flai/internal/formulas/formulas_test.go, flai/cmd/formula_test.go, flai/internal/mcpserver/role.go, flai/internal/mcpserver/role_test.go, design/system/strategic-agents.md, design/workflows/formulas/README.md, template/root/design/workflows/formulas/README.md, template/CHANGELOG.md, docs/users/flai.md, design/issues/I-0393-a-formula-input-s-value-is-substituted-raw-into-a-step-s-command-line-and-only.md, design/system/flai-cli.md, design/adrs/0362-a-formula-input-s-value-fills-a-flai-or-script-step-s-run-line-as-one-shell.md, design/adrs/README.md, docs/operators/index.md, design/issues/summary.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 2234
  priced_by: harness
  turns:
    - day: 2026-12-10
      ceremony: 1
      work: 36
  models:
    - model: claude-opus-5-5
      input: 230
      output: 67076
      cache_read: 12592339
      cache_write: 724371
      cost: 8.3084
  strategic:
    - kind: planner
      seconds: 8
      estimated: true
      models:
        - model: claude-haiku-5-5
          input: 12
          output: 54
          cache_read: 1090003
          cache_write: 21315
          cost: 0.076
        - model: claude-opus-5-5
          input: 31
          output: 1174
          cache_read: 1994496
          cache_write: 22712
          cost: 0.6028
    - kind: orchestrator
      seconds: 101
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 24
          output: 297
          cache_read: 1063092
          cache_write: 108100
          cost: 0.397
        - model: claude-sonnet-5-5
          input: 6
          output: 43
          cache_read: 45602
          cache_write: 39331
          cost: 0.0718
    - kind: analyzer
      seconds: 98
      estimated: true
      models:
        - model: claude-fable-5-1
          input: 47
          output: 6584
          cache_read: 349359
          cache_write: 34305
          cost: 1.1031
        - model: claude-haiku-5-5
          input: 35
          output: 14842
          cache_read: 2398930
          cache_write: 47317
          cost: 0.1557
cost_of_delay:
  inputs:
    time_lost_per_cycle: 2m
    by: flai
    at: 2026-12-09T00:06:14Z
  value: 5
  by: planner-S-0904
  at: 2026-12-09T05:06:24Z
forecast:
  duration: 1h30m
  delivery: 2026-12-10T03:08:00Z
  basis: "Its own forecast of 1h30m; 1st in the pull order with an in-progress limit of 2, behind S-0917."
  by: flai
  at: 2026-12-10T01:00:55Z
finalized:
  by: orchestrator
  at: 2026-12-09T05:08:41Z
---
# S-0904 A formula input's value is substituted raw into a step's command line, and only ADR-0273's wording keeps the orchestrator's judgement shell-safe

## Goal

This story remediates [I-0393](../../../design/issues/I-0393-a-formula-input-s-value-is-substituted-raw-into-a-step-s-command-line-and-only.md), "A formula input's value is substituted raw into a step's command line, and only ADR-0273's wording keeps the orchestrator's judgement shell-safe", which the analysis in [2026-11-16-all.md](../../../design/analysis/2026-11-16-all.md) found. The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0393 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0393 is closed with `flai issue close I-0393 --reason` saying what fixed it

## Tasks
- T-3836 Fill a formula input into a step's run as one shell word, and refuse what cannot be one
- T-3837 Reproduce I-0393 through flai formula run, and quote the input values role_run names
- T-3838 Record how a formula input fills a run line in an ADR, the design, the formulas README, and the users guide
- T-3840 Close I-0393 with what fixed it

## Notes

The analyzer found I-0393: the analysis the goal links gives its evidence.

Cost of delay inputs set by flai from I-0393. time_lost_per_cycle 2m: 5m per occurrence × 1 occurrence ÷ 3.2 cycles of 168h (first reported 2026-11-16T06:16:44Z, 22.7 days before this story).

Strategic usage carried over from I-0393: analyzer 1m38s, 1.2588 USD.

### Planning

The proposed solution, which T-3836 builds and the story's agent may revise in `## Decisions`: a value used in a `flai` or `script` step's run line is filled as one POSIX shell word. A value made only of safe characters is filled bare. Any other value is single-quoted, as `shellQuote` in `flai/cmd/kluster.go` does. A control character in such a value is refused, and `flai check` reports a run line that wraps a use in quotes. Titles and a role step's prompt stay plain text. [ADR-0316](../../../design/adrs/0316-a-publish-the-orchestrator-starts-is-a-release-publish-call-and-makes-no-story.md) superseded ADR-0273 and retired the `publish` formula whose `judgement` input the issue names. The cause in `formulas.Fill` still stands for any formula a project writes, so the story is still needed.

Touches, and where each came from:

| Touch | Source |
|-------|--------|
| `flai/internal/formulas/formulas.go`, `formulas_test.go` | design: I-0393's Impact names `Fill`, `Filled`, and the unchecked values |
| `flai/cmd/formula_test.go` | layout: the end-to-end test of `flai formula run`, whose `formulaTaskSections` writes the run into a task |
| `flai/internal/mcpserver/role.go`, `role_test.go` | design: I-0393's Impact names `role.go`'s `--input name=value` text |
| `design/system/strategic-agents.md` | design: § Formulas (S-0421), the **Inputs.** bullet says values are "filled in as text" |
| `design/system/flai-cli.md` | co-change (62% of the commits that changed the declared paths), and its `flai formula run` row lists `formulas.Filled` and the run's refusals |
| `design/workflows/formulas/README.md`, `template/root/design/workflows/formulas/README.md` | layout: the formula author's guide and its template copy |
| `template/CHANGELOG.md` | layout: a template change takes an Unreleased line |
| `docs/users/flai.md` | design: § A story from a formula describes `--input` and its refusals |
| `design/issues/I-0393-…md` | design: criterion 2 closes it |

There is no folder touch. The new ADR's file name is known only once `flai adr new` numbers it. So T-3838 leaves it, and the generated `design/adrs/README.md`, to `flai task done`'s widening. `flai/cmd/formula.go` is left out because the filled steps already reach it, and T-3837 widens to it if its test shows otherwise. Co-change paths at 24% or below, such as `docs/operators/index.md` and `docs/users/flai-reference.md`, were left out: no flag or setting changes.

Forecast: `flai forecast` gave 27m (median 112 s per unit of size over 211 done large improvement stories on claude-opus-5-5, times size 14). Raised to 1h30m: the size counts criteria and touches but not the new ADR, and touching `flai/` and `template/` makes the close-out run the integration and smoke tiers. The recent close-outs of S-0897 and S-0900 took 14m and 31m. Delivery is moved by the same hour, to 2026-12-09T07:20Z, 5th in the pull order.

Cost of delay: `flai cod` gives 5.00 USD a week from flai's input of 2m lost per 168h cycle at 150 USD an hour. The value stands as computed. No instance has been observed, and no formula in this repository or the template uses an input in a run line today, so nothing argues for a higher figure. The inputs are flai's from I-0393 and are left as they are.

No `after`: the story reads no other open story's output.

### Accepted by the orchestrator

- Verified: 847a4c8cca244f7df0a4fe51b1926c38bb75168c
- At: 2026-12-10T01:39:12Z

Verdict: meets all criteria (verified at commit 847a4c8cca244f7df0a4fe51b1926c38bb75168c)
- 1: flai/internal/formulas/formulas.go, flai/internal/formulas/formulas_test.go, flai/cmd/formula_test.go, flai/internal/mcpserver/role.go, flai/internal/mcpserver/role_test.go
- 2: design/issues/I-0393-a-formula-input-s-value-is-substituted-raw-into-a-step-s-command-line-and-only.md, design/issues/summary.md
