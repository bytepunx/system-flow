---
id: S-0937
type: story
nature: remediation
title: The work-management convention says an agent over HTTP sends the project token and names itself in X-Flai-Agent, which since ADR-0348 holds only for a session started by hand
status: done
owner: alex
created: 2026-12-11T04:44:28Z
updated: 2026-12-11T06:40:53Z
transitions:
  - to: ready
    at: 2026-12-11T05:17:18Z
    by: orchestrator
  - to: in-progress
    at: 2026-12-11T06:09:47Z
    by: agent-S-0937
  - to: review
    at: 2026-12-11T06:39:23Z
    by: agent-S-0937
  - to: done
    at: 2026-12-11T06:40:53Z
    by: orchestrator
tags: [conventions, template]
topics: [conventions, template, mcp]
touches: [design/conventions/work-management.md, template/root/design/conventions/work-management.md, template/CHANGELOG.md, design/issues/I-0455-the-work-management-convention-says-an-agent-over-http-sends-the-project-token.md, design/issues/summary.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 1779
  priced_by: harness
  turns:
    - day: 2026-12-11
      work: 44
  models:
    - model: claude-opus-5-5
      input: 92
      output: 7832
      cache_read: 9477819
      cache_write: 223096
      cost: 3.8373
  strategic:
    - kind: planner
      seconds: 127
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 65
          output: 1996
          cache_read: 3775292
          cache_write: 94941
          cost: 1.1553
    - kind: orchestrator
      seconds: 236
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 41
          output: 311
          cache_read: 1522560
          cache_write: 246735
          cost: 0.6113
        - model: claude-sonnet-5-5
          input: 6
          output: 36
          cache_read: 50029
          cache_write: 40488
          cost: 0.0762
cost_of_delay:
  inputs:
    time_lost_per_cycle: 5m
    by: flai
    at: 2026-12-11T04:44:28Z
  value: 12.5
  by: planner-S-0937
  at: 2026-12-11T05:15:11Z
forecast:
  duration: 20m
  delivery: 2026-12-11T06:20:00Z
  basis: "Its own forecast of 20m; 1st in the pull order with an in-progress limit of 2, behind S-0932 and S-0940."
  by: flai
  at: 2026-12-11T05:17:21Z
finalized:
  by: alex
  at: 2026-12-11T04:47:06Z
---
# S-0937 The work-management convention says an agent over HTTP sends the project token and names itself in X-Flai-Agent, which since ADR-0348 holds only for a session started by hand

## Goal

This story remediates [I-0455](../../../design/issues/I-0455-the-work-management-convention-says-an-agent-over-http-sends-the-project-token.md), "The work-management convention says an agent over HTTP sends the project token and names itself in X-Flai-Agent, which since ADR-0348 holds only for a session started by hand". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0455 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0455 is closed with `flai issue close I-0455 --reason` saying what fixed it

## Tasks
- T-3970 Say in the work-management convention and its template copy how a run and a session started by hand reach the HTTP MCP server
- T-3971 Close I-0455 saying the convention's bullet now follows ADR-0348

## Notes

Cost of delay inputs set by flai from I-0455. time_lost_per_cycle 5m: 5m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-09T03:36:58Z, 2 days before this story; under one cycle counts as one).

### Planning

Proposed solution, from I-0455's one instance: rewrite the last sentences of the second bullet of `## Rules` in `design/conventions/work-management.md`, and identically in its baseline copy `template/root/design/conventions/work-management.md`, so that a run `flai serve` starts reaches the HTTP server with the credential it was handed in `FLAI_MCP_TOKEN` and is named by its run, and only a session started by hand sends the token `flai mcp token` prints and names itself in `X-Flai-Agent`, with no orchestrator role and no auto-approve ([ADR-0348](../../../design/adrs/0348-the-http-mcp-server-knows-a-caller-by-a-credential-flai-serve-makes-for-each.md)). The design and guides already say this (`design/system/flai-cli.md`, `design/system/agent-narrative.md`, `docs/users/flai.md`, `docs/operators/index.md`); only the convention lags.

Touches and where each came from:

- `design/conventions/work-management.md`: declared by the issue's instance (design), the line that holds the stale sentence.
- `template/root/design/conventions/work-management.md`: declared by the issue's instance (design); a baseline rule changes in `template/` in the same story, as `CLAUDE.md` says.
- `template/CHANGELOG.md`: co-change, 67% of the 84 commits that changed the two conventions; every template change adds an entry under `## Unreleased`.
- `design/issues/I-0455-the-work-management-convention-says-an-agent-over-http-sends-the-project-token.md` and `design/issues/summary.md`: layout, written by `flai issue close` for criterion 2.

No folder touch. No `after`: the story reads only ADR-0348, which is accepted and on main.

Figures:

- Forecast 20m, delivery 2026-12-11T09:20:00Z: flai's figure, kept. Its first run, before the touches were set, gave 6m on size 2; with the five touches it is size 7 in the medium band. The edit is small, but the close-out's check and tiers take most of a story this size.
- Cost of delay 12.50 USD a week: flai's figure from the operator's input, 5m lost per 168h cycle at 150 USD an hour, kept. No penalty or revenue applies to a stale sentence.
- Criterion 1's test: none fits. The defect is a sentence of prose, and no flai test reads the convention's wording; the fix is checked by reading the two copies against ADR-0348 and by `flai check --strict` and the markdown lint.

### Accepted by the orchestrator

- Verified: 1e8310455816592a88dc6e0a083ec6285849b183
- At: 2026-12-11T06:40:53Z

Verdict: both criteria are met at 1e8310455816592a88dc6e0a083ec6285849b183, and no defect withholds acceptance.

- 1: design/conventions/work-management.md, template/root/design/conventions/work-management.md, template/CHANGELOG.md
- 2: design/issues/I-0455-the-work-management-convention-says-an-agent-over-http-sends-the-project-token.md, design/issues/summary.md
