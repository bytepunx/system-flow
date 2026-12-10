---
id: T-3927
type: task
nature: remediation
title: Raise flaiover's dependency floors and update the lockfile past the fixable advisories
status: done
parent: S-0925
owner: alex
created: 2026-12-10T02:36:26Z
updated: 2026-12-10T20:34:42Z
transitions:
  - to: ready
    at: 2026-12-10T20:28:35Z
    by: system-flow
  - to: in-progress
    at: 2026-12-10T20:28:35Z
    by: system-flow
  - to: done
    at: 2026-12-10T20:34:42Z
    by: agent-S-0925
stream: S-0925
tags: [flaiover, dependencies, security]
touches: [flaiover/package.json, flaiover/pnpm-lock.yaml]
usage:
  source: log
  seconds: 367
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 11
      output: 2323
      cache_read: 1403244
      cache_write: 32879
      cost: 0.5902
---
# T-3927 Raise flaiover's dependency floors and update the lockfile past the fixable advisories

## Work

Run `scripts/flaiover-pnpm.sh audit --audit-level=high` first and keep its summary: it is the cause I-0461 records, reproduced.

In `flaiover/package.json`, raise the floors the I-0461 scratch run used: `vite` ^8.4.2, `markdown-it` ^15.0.3, `mermaid` ^12.4.1 (its chevrotain 13 drops lodash-es), and `ws` ^8.23.1. Then update the lockfile with `scripts/flaiover-pnpm.sh update` for the transitive fixes: @grpc/grpc-js 1.14.5, devalue 5.9.3, dompurify 3.5.0, cross-spawn 7.1.1 (the critical), undici 8.12.2, and source-map-js 1.2.2. Use `scripts/flaiover-pnpm.sh`, never a bare `pnpm`, so the store stays env.sh's. Only if a transitive fix stays out of reach of its parents' ranges, pin it with an `overrides` entry in `flaiover/pnpm-workspace.yaml` and say why in a comment.

A lockfile change selects no vitest tier, so run the whole flaiover tier by name, `flai test flaiover`, and the build, `scripts/flaiover-build.sh`, and fix what a minor update breaks.

Waits for nothing: it is the first layer.

## Done when

- `scripts/flaiover-pnpm.sh audit --audit-level=high` reports no critical and no high advisory but GHSA-3r8g-jcqq-3p5j in `@sveltejs/kit`.
- `flai test flaiover` and `scripts/flaiover-build.sh` pass.
- The audit's summary before and after is in the story's Notes.

## Notes
