---
id: T-3932
type: task
nature: remediation
title: Bring design/tech's flaiover versions and the pnpm audit row up to date, and close I-0461
status: done
parent: S-0925
owner: alex
created: 2026-12-10T02:36:43Z
updated: 2026-12-10T20:37:26Z
transitions:
  - to: ready
    at: 2026-12-10T20:37:16Z
    by: agent-S-0925
  - to: in-progress
    at: 2026-12-10T20:37:16Z
    by: agent-S-0925
  - to: done
    at: 2026-12-10T20:37:26Z
    by: agent-S-0925
stream: S-0925
tags: [flaiover, dependencies, docs]
touches: [design/tech/README.md, design/tech/sveltekit.md, design/tech/markdown.md, design/tech/ci.md, design/issues/I-0461-flaiover-s-pnpm-lockfile-holds-1-critical-and-18-high-advisories-that-pnpm.md]
after: [T-3927, T-3930]
usage:
  source: log
  seconds: 10
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 2
      output: 455
      cache_read: 275142
      cache_write: 6447
      cost: 0.1157
---
# T-3932 Bring design/tech's flaiover versions and the pnpm audit row up to date, and close I-0461

## Work

Set the versions `design/tech` gives to what the lockfile now holds, at the precision each table already uses: in `design/tech/README.md` the SvelteKit, ws, markdown-it, and mermaid rows; in `design/tech/sveltekit.md` the `@sveltejs/kit`, `vite`, and `ws` rows; in `design/tech/markdown.md` the `markdown-it` and `mermaid` rows. Bump each document's `updated`.

In `design/tech/ci.md`, add to the `pnpm audit` row that it ignores GHSA-3r8g-jcqq-3p5j through `auditConfig.ignoreGhsas`, where that lives, why, and that `flaiover/src/lib/audit-ignores.test.ts` fails once flaiover uses remote functions. Change no other row: S-0926 may change the markdownlint rows.

Close the issue with `flai issue close I-0461 --reason`, saying the floors raised, the lockfile updated, and the one advisory ignored with its guard test.

Waits for T-3927 and T-3930: the versions are the ones T-3927 leaves, and the `pnpm audit` row describes the ignore T-3930 makes.

## Done when

- No version in the three documents differs from `flaiover/pnpm-lock.yaml`'s at the precision the document gives.
- `design/tech/ci.md`'s `pnpm audit` row names the ignored GHSA, its reason, and its test.
- I-0461 is closed with its reason, and criterion 2 of S-0925 is ticked.
- `flai test` on the changed documents passes.

## Notes
