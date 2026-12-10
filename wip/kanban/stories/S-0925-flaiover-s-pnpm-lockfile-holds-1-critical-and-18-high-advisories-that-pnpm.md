---
id: S-0925
type: story
nature: remediation
title: flaiover's pnpm lockfile holds 1 critical and 18 high advisories that pnpm audit fails on, most fixed by patch updates and one only by SvelteKit 3
status: in-progress
owner: alex
created: 2026-12-10T02:33:13Z
updated: 2026-12-10T20:27:56Z
transitions:
  - to: ready
    at: 2026-12-10T20:27:50Z
    by: alex
  - to: in-progress
    at: 2026-12-10T20:27:56Z
    by: agent-S-0925
tags: [flaiover, dependencies, security]
topics: [dependencies, security]
touches: [flaiover/package.json, flaiover/pnpm-lock.yaml, flaiover/pnpm-workspace.yaml, flaiover/src/lib/audit-ignores.test.ts, design/tech/README.md, design/tech/sveltekit.md, design/tech/markdown.md, design/tech/ci.md, design/issues/I-0461-flaiover-s-pnpm-lockfile-holds-1-critical-and-18-high-advisories-that-pnpm.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: planner
      seconds: 203
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 154
          output: 19484
          cache_read: 10818974
          cache_write: 478527
          cost: 4.4964
    - kind: orchestrator
      seconds: 53
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 15
          output: 176
          cache_read: 696191
          cache_write: 72617
          cost: 0.2627
        - model: claude-sonnet-5-5
          input: 2
          output: 20
          cache_read: 6963
          cache_write: 16694
          cost: 0.02
cost_of_delay:
  inputs:
    time_lost_per_cycle: 10m
    by: flai
    at: 2026-12-10T02:33:13Z
  value: 25
  by: planner-S-0925
  at: 2026-12-10T02:36:11Z
forecast:
  duration: 45m
  delivery: 2026-12-10T05:43:00Z
  basis: "Its own forecast of 45m; 2nd in the pull order with an in-progress limit of 2, behind S-0917, S-0924 and S-0241."
  by: flai
  at: 2026-12-10T04:06:09Z
finalized:
  by: alex
  at: 2026-12-10T20:27:48Z
---
# S-0925 flaiover's pnpm lockfile holds 1 critical and 18 high advisories that pnpm audit fails on, most fixed by patch updates and one only by SvelteKit 3

## Goal

This story remediates [I-0461](../../../design/issues/I-0461-flaiover-s-pnpm-lockfile-holds-1-critical-and-18-high-advisories-that-pnpm.md), "flaiover's pnpm lockfile holds 1 critical and 18 high advisories that pnpm audit fails on, most fixed by patch updates and one only by SvelteKit 3". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0461 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0461 is closed with `flai issue close I-0461 --reason` saying what fixed it

## Tasks
- T-3927 Raise flaiover's dependency floors and update the lockfile past the fixable advisories
- T-3930 Ignore SvelteKit's remote-function advisory in pnpm audit with its reason, and test that flaiover uses no remote functions
- T-3932 Bring design/tech's flaiover versions and the pnpm audit row up to date, and close I-0461

## Notes

Cost of delay inputs set by flai from I-0461. time_lost_per_cycle 10m: 10m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-09T20:47:49Z, 0.2 days before this story; under one cycle counts as one).

### Planning

Proposed solution, from I-0461's instance:

1. Raise the floors in `flaiover/package.json` that the scratch run used (vite ^8.4.2, markdown-it ^15.0.3, mermaid ^12.4.1, ws ^8.23.1) and update the lockfile, which clears every production advisory and the critical.
2. Leave `@sveltejs/kit` on 2.x and add GHSA-3r8g-jcqq-3p5j to pnpm's `auditConfig.ignoreGhsas`, with its reason beside it: the advisory is in remote-function form parsing, and flaiover has no `*.remote.*` file and no `$app/server` import. A vitest test fails once either appears while the ignore stands, so the ignore cannot outlive its reason unseen.
3. Moving to SvelteKit 3 is a story of its own, proposed on the plan's thread, not this one.

The test that reproduces the cause is `pnpm audit --audit-level=high` in `flaiover/`, as `.github/workflows/vulnerability-scan.yml` runs it. It needs the network, so it is no test tier; the story's agent runs it and records its output in these Notes.

Touches:

| Touch | Source | Why |
|-------|--------|-----|
| `flaiover/package.json` | design | Raised floors (I-0461) |
| `flaiover/pnpm-lock.yaml` | design | The updated lockfile pnpm audit reads |
| `flaiover/pnpm-workspace.yaml` | layout | Where pnpm 10 reads `auditConfig` beside the other pnpm settings, and `overrides` if a transitive fix needs one |
| `flaiover/src/lib/audit-ignores.test.ts` | layout | The guard test; vitest's server project includes `src/**/*.test.ts` |
| `design/tech/README.md` | co-change | Its table lists ws 8.21, markdown-it 15.0, mermaid 12.0, and SvelteKit 2.63 |
| `design/tech/sveltekit.md` | co-change | Lists `@sveltejs/kit` 2.70, vite 8, and ws 8.21 |
| `design/tech/markdown.md` | design | Lists markdown-it 15.0 and mermaid 12.0 |
| `design/tech/ci.md` | design | Its `pnpm audit` row says what fails the job; it gains the ignore list |
| `design/issues/I-0461-…md` | design | Criterion 2 closes it |

`flai touches suggest` on the two flaiover manifests listed past feature stories that added dependencies, such as `flaiover/src/routes/+layout.svelte`; none applies to an update, so only the tech documents were kept. No folder touch.

Figures:

- Forecast 45m, not flai's 30m: a dependency bump runs the whole `flaiover` tier by name (lint, vitest, svelte-check, the build), since a lockfile change alone selects no vitest tier, and mermaid 12.0 to 12.4 or vite 8.0 to 8.4 may need a fix. S-0905, S-0630, and S-0458, the nearest dependency and lockfile stories, took 17m to 33m of agent work.
- Cost of delay 25 USD a week, as `flai cod` gives it from the 10m per cycle input. It stands: the weekly scan and every lockfile pull request fail until this lands, which the input already counts.

No `after`: the scan workflow this story reads is S-0905's, which is done.
