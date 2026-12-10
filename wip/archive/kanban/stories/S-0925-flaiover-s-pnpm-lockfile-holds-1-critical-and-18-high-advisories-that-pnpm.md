---
id: S-0925
type: story
nature: remediation
title: flaiover's pnpm lockfile holds 1 critical and 18 high advisories that pnpm audit fails on, most fixed by patch updates and one only by SvelteKit 3
status: done
owner: alex
created: 2026-12-10T02:33:13Z
updated: 2026-12-10T20:47:22Z
transitions:
  - to: ready
    at: 2026-12-10T20:27:50Z
    by: alex
  - to: in-progress
    at: 2026-12-10T20:27:56Z
    by: agent-S-0925
  - to: review
    at: 2026-12-10T20:42:48Z
    by: agent-S-0925
  - to: done
    at: 2026-12-10T20:47:22Z
    by: alex
tags: [flaiover, dependencies, security]
topics: [dependencies, security]
touches: [flaiover/package.json, flaiover/pnpm-lock.yaml, flaiover/pnpm-workspace.yaml, flaiover/src/lib/audit-ignores.test.ts, design/tech/README.md, design/tech/sveltekit.md, design/tech/markdown.md, design/tech/ci.md, design/issues/I-0461-flaiover-s-pnpm-lockfile-holds-1-critical-and-18-high-advisories-that-pnpm.md, design/issues/summary.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 899
  priced_by: harness
  turns:
    - day: 2026-12-10
      ceremony: 1
      test_runs: 1
      hand_edits: 2
      work: 42
  models:
    - model: claude-opus-5-5
      input: 98
      output: 20081
      cache_read: 12131280
      cache_write: 284247
      cost: 5.1022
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
      seconds: 115
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 27
          output: 220
          cache_read: 1203434
          cache_write: 177045
          cost: 0.4723
        - model: claude-sonnet-5-5
          input: 8
          output: 72
          cache_read: 52067
          cache_write: 59080
          cost: 0.094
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
- [x] The cause I-0461 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0461 is closed with `flai issue close I-0461 --reason` saying what fixed it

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

### Results

`scripts/flaiover-pnpm.sh audit --audit-level=high`, run on 2026-12-10:

| When | Low | Moderate | High | Critical | Exit |
|------|-----|----------|------|----------|------|
| Before, on main | 13 | 21 | 18 | 1 | 1 |
| After T-3927 | 3 | 9 | 1 | 0 | 1 |
| After T-3930 | 3 | 9 | 1, ignored | 0 | 0 |

- `flai test flaiover` and `scripts/flaiover-build.sh` passed at T-3927's commit. mermaid 12.4.1 parsed a flowchart, a sequence, a state, a gantt, and an ER diagram; no diagram was looked at in a browser.
- `audit-ignores.test.ts` failed on a scratch `*.remote.ts` file, on a scratch import of `$app/server`, and on an ignored GHSA with no check, and passes without them.
- The lockfile moves only the packages the advisories name and what those pull in. A whole `pnpm update`, as the plan had it, also moved prettier-plugin-svelte to 4.2, whose style 83 Svelte files fail; that update is left out. The transitive packages were moved with `overrides` that were then removed, so `flaiover/pnpm-workspace.yaml` keeps none.
- vite 8.4.2 brings one package that is new here, `napi-windows-process-start-time`: optional, for Windows only, with no install script, by a Vite maintainer. It is not installed on Linux.
- A change that adds a remote function selects the guard test in no `flai test` run for its paths, since vitest finds related tests by imports. The whole `flaiover` tier and `flaiover.yml` in CI run it.
