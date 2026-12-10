---
id: T-3930
type: task
nature: remediation
title: Ignore SvelteKit's remote-function advisory in pnpm audit with its reason, and test that flaiover uses no remote functions
status: backlog
parent: S-0925
owner: alex
created: 2026-12-10T02:36:34Z
updated: 2026-12-10T02:36:34Z
transitions: []
stream: S-0925
tags: [flaiover, dependencies, security, test]
touches: [flaiover/pnpm-workspace.yaml, flaiover/src/lib/audit-ignores.test.ts]
after: [T-3927]
---
# T-3930 Ignore SvelteKit's remote-function advisory in pnpm audit with its reason, and test that flaiover uses no remote functions

## Work

GHSA-3r8g-jcqq-3p5j, a denial of service in `@sveltejs/kit`'s remote-function form parsing, is fixed only in Kit 3.1.1. flaiover stays on Kit 2 in this story and uses no remote functions: it has no `*.remote.*` file and imports nothing from `$app/server`.

Add the GHSA to pnpm's `auditConfig.ignoreGhsas` in `flaiover/pnpm-workspace.yaml`, with a comment naming the advisory, why it does not reach flaiover, and that Kit 3 removes the need for it. If pnpm 10.34.5 does not read `auditConfig` there, put it under `pnpm.auditConfig` in `flaiover/package.json` instead and say so in the story's Notes.

Write `flaiover/src/lib/audit-ignores.test.ts`, in vitest's server project: while the ignore lists GHSA-3r8g-jcqq-3p5j, it fails when any file under `flaiover/src` is named `*.remote.*` or imports `$app/server`, naming the file. So the ignore cannot outlive its reason unseen.

Waits for T-3927: the ignore is judged against the audit that task leaves, and both change `flaiover/pnpm-workspace.yaml`.

## Done when

- `scripts/flaiover-pnpm.sh audit --audit-level=high` exits 0 in `flaiover/`, and its output is in the story's Notes.
- `flai test flaiover/src/lib/audit-ignores.test.ts` passes, and fails on a scratch `*.remote.ts` file under `flaiover/src`, which is then removed.

## Notes
