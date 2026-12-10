---
id: S-0926
type: story
nature: remediation
title: markdownlint-cli2 0.20.0's lockfile holds two high advisories, in js-yaml and markdown-it, that npm audit fails on and only markdownlint-cli2 0.24.2 fixes
status: done
owner: alex
created: 2026-12-10T02:33:14Z
updated: 2026-12-10T04:06:09Z
transitions:
  - to: ready
    at: 2026-12-10T02:40:01Z
    by: orchestrator
  - to: in-progress
    at: 2026-12-10T03:39:01Z
    by: agent-S-0926
  - to: review
    at: 2026-12-10T04:04:43Z
    by: agent-S-0926
  - to: done
    at: 2026-12-10T04:06:09Z
    by: orchestrator
tags: [markdownlint, security, dependencies]
topics: [tooling, security]
touches: [scripts/tools/markdownlint/package.json, scripts/tools/markdownlint/package-lock.json, flai/internal/mdlint/testdata/cases/expected.txt, flai/internal/mdlint/mdlint_test.go, design/tech/README.md, design/system/agent-prose.md, ".github/workflows/system-flow-check.yml", flai/internal/mdlint/inline.go, design/issues/I-0462-markdownlint-cli2-0-20-0-s-lockfile-holds-two-high-advisories-in-js-yaml-and.md, design/issues/summary.md, design/tech/ci.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 836
  estimated: true
  priced_by: estimate
  turns:
    - day: 2026-12-10
      test_runs: 10
      work: 30
  models:
    - model: claude-opus-5-5
      input: 86
      output: 417
      cache_read: 9195384
      cache_write: 279694
      cost: 3.7505
  strategic:
    - kind: planner
      seconds: 14
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 9
          output: 1931
          cache_read: 761512
          cache_write: 19090
          cost: 0.3411
    - kind: orchestrator
      seconds: 148
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 49
          output: 415
          cache_read: 2137625
          cache_write: 201867
          cost: 0.7994
        - model: claude-sonnet-5-5
          input: 2
          output: 8
          cache_read: 29999
          cache_write: 9478
          cost: 0.0334
cost_of_delay:
  inputs:
    time_lost_per_cycle: 5m
    by: flai
    at: 2026-12-10T02:33:14Z
  value: 12.5
  by: planner-S-0926
  at: 2026-12-10T02:37:19Z
forecast:
  duration: 1h
  delivery: 2026-12-10T05:41:00Z
  basis: flai forecast's 28m (164 s per unit over 79 medium remediation stories, size 10) raised to 1h for the integration and smoke close-out a flai/ touch selects and the unknown lint fallout of a four-minor markdownlint jump.
  by: planner-S-0926
  at: 2026-12-10T02:37:19Z
finalized:
  by: orchestrator
  at: 2026-12-10T02:39:56Z
---
# S-0926 markdownlint-cli2 0.20.0's lockfile holds two high advisories, in js-yaml and markdown-it, that npm audit fails on and only markdownlint-cli2 0.24.2 fixes

## Goal

This story remediates [I-0462](../../../design/issues/I-0462-markdownlint-cli2-0-20-0-s-lockfile-holds-two-high-advisories-in-js-yaml-and.md), "markdownlint-cli2 0.20.0's lockfile holds two high advisories, in js-yaml and markdown-it, that npm audit fails on and only markdownlint-cli2 0.24.2 fixes". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0462 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0462 is closed with `flai issue close I-0462 --reason` saying what fixed it

## Tasks
- T-3925 markdownlint-cli2 is pinned at 0.24.2 in scripts/tools/markdownlint, and its lockfile audits clean at the high level
- T-3926 The whole repository lints clean under the new markdownlint-cli2
- T-3928 flai's mdlint fixtures are regenerated with the new markdownlint-cli2, and mdlint agrees with it
- T-3933 The design records markdownlint-cli2's new pin, the repository lint test passes, and I-0462 is closed

## Notes

Cost of delay inputs set by flai from I-0462. time_lost_per_cycle 5m: 5m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-09T20:53:53Z, 0.2 days before this story; under one cycle counts as one).

### Planning

The proposed fix: pin markdownlint-cli2 at 0.24.2, the one version npm offers as a fix, through `scripts/tools/README.md` § Change a pin. Then take in what the new markdownlint reports on the repository and on mdlint's fixtures. The test that reproduces I-0462 is the command the `npm-audit` job of `.github/workflows/vulnerability-scan.yml` runs, `npm audit --audit-level=high` in `scripts/tools/markdownlint/`. T-3925 runs it and records its result, and the job runs it on every lockfile change. No local test is added, since the audit needs the network.

Touches, and where each came from:

| Touch | Source | Why |
|-------|--------|-----|
| `scripts/tools/markdownlint/package.json` | design | The one home of the pin (`scripts/tools/README.md`); the issue names it |
| `scripts/tools/markdownlint/package-lock.json` | design | Rewritten from the pin; the lockfile the audit reads |
| `flai/internal/mdlint/testdata/cases/expected.txt` | design, co-change | The issue names it; `scripts/mdlint-fixtures.sh` regenerates it |
| `flai/internal/mdlint/rules.go` | co-change (5 of 29) | Changes only if the new markdownlint moves a rule mdlint implements |
| `flai/internal/mdlint/mdlint_test.go` | co-change (7 of 29) | The test for any rule mdlint changes |
| `.markdownlint.yaml` | layout | Set only if a new rule or default contradicts how the repository writes |
| `design/tech/README.md` | layout | Its markdownlint-cli2 row names 0.20.0 |
| `design/system/agent-prose.md` | layout | Two rows name 0.20.0 as the current pin |

`flai touches suggest` also listed `design/system/flai-cli.md`, `docs/users/flai.md`, `Makefile`, and flaiover's files at 17 to 28%. They are left out: they co-changed with these paths in unrelated stories, and no command, setting, or flaiover file changes here. `design/issues/` is left out because `flai issue close` writes it, and the touches drift leaves it out (ADR-0284). No folder touch is kept. The markdown files T-3926 may fix cannot be named until the new lint runs, and `flai task done` widens the touches with them.

Tasks, in three layers:

1. T-3925: the pin, the lockfile, and the audit.
2. T-3926 (the repository lint and `.markdownlint.yaml`) and T-3928 (mdlint's fixtures and rules), each after T-3925. They share no path.
3. T-3933, after T-3926 and T-3928: the design's records, `TestRepositoryLintsClean` in full, and the issue close.

Forecast: `flai forecast` gave 28m (164 s per unit of size over 79 done remediation stories in the medium band, size 10). It is raised to 1h. Touching `flai/` selects the integration and smoke tiers in the close-out, and today's close-outs of S-0904 and S-0916 took about 12m each. A jump of four minor versions of markdownlint may also report findings across files no task can name yet. Delivery moves by the same 32m, to 2026-12-10T05:41:00Z.

Cost of delay: `flai cod` gave 12.50 USD a week, from flai's input of 5m lost per 168h cycle at 150 USD an hour. It stands. The tool lints only this repository's own markdown, so the advisories' inputs are trusted, as the issue says. The cost is the red `npm-audit` job, not exposure.

The story has no `after`. It reads nothing another open story writes. S-0905, which added the scan and the lockfile, is done.

### Accepted by the orchestrator

- Verified: a346a996815333d4e71e4f7c9a89224e54689e72
- At: 2026-12-10T04:06:09Z

Verdict: met at a346a996815333d4e71e4f7c9a89224e54689e72
- 1: scripts/tools/markdownlint/package.json, scripts/tools/markdownlint/package-lock.json, flai/internal/mdlint/inline.go, flai/internal/mdlint/mdlint_test.go, flai/internal/mdlint/testdata/cases/expected.txt, .github/workflows/system-flow-check.yml, design/tech/ci.md, design/tech/README.md, design/system/agent-prose.md
- 2: design/issues/I-0462-markdownlint-cli2-0-20-0-s-lockfile-holds-two-high-advisories-in-js-yaml-and.md, design/issues/summary.md
