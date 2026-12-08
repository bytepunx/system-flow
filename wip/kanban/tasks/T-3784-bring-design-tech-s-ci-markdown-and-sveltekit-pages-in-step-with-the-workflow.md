---
id: T-3784
type: task
nature: remediation
title: Bring design/tech's CI, markdown, and SvelteKit pages in step with the workflow and flaiover's lockfile
status: done
parent: S-0892
owner: alex
created: 2026-12-08T09:05:11Z
updated: 2026-12-08T10:27:59Z
transitions:
  - to: ready
    at: 2026-12-08T10:22:51Z
    by: system-flow
  - to: in-progress
    at: 2026-12-08T10:22:51Z
    by: system-flow
  - to: done
    at: 2026-12-08T10:27:59Z
    by: agent-S-0892
stream: S-0892
tags: [docs]
touches: [design/tech/ci.md, design/tech/markdown.md, design/tech/sveltekit.md]
usage:
  source: log
  seconds: 308
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 23
      output: 5146
      cache_read: 1080381
      cache_write: 44036
      cost: 0.5949
---
# T-3784 Bring design/tech's CI, markdown, and SvelteKit pages in step with the workflow and flaiover's lockfile

## Work

Correct three `design/tech` pages that I-0390 names. Waits for no task: no other task touches these files.

- `design/tech/ci.md`: the race detector runs on Linux only. Read `.github/workflows/flai.yml` (the `-race` step and its comment) and make the sentence near line 37 agree with it and with line 45.
- `design/tech/markdown.md`: flaiover does not depend on `yaml`; it reaches the lockfile only transitively, and `flaiover/src/lib/server/no-project-files.test.ts` asserts it stays out of the dependencies. Remove or correct the `yaml` 2.9 row near line 13.
- `design/tech/sveltekit.md`: set each version to what `flaiover/pnpm-lock.yaml` resolves, as major.minor: `@sveltejs/kit` 2.70, `svelte` 5.57, `@playwright/test` 1.63, `prettier` 3.9. Check every other row on the page against the lockfile too.

Bump each page's `updated`.

## Done when

- No sentence in the three pages contradicts `.github/workflows/flai.yml`, `flaiover/package.json`, or `flaiover/pnpm-lock.yaml`.
- Each page's `updated` is today's date and the markdown lint passes on them.

## Notes
