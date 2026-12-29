---
id: T-4618
type: task
nature: remediation
title: Bring design/tech up to the versions the lockfile holds, and say how a transitive advisory is cleared
status: done
parent: S-1077
owner: alex
created: 2026-12-29T00:49:08Z
updated: 2026-12-29T03:20:28Z
transitions:
  - to: ready
    at: 2026-12-29T03:20:00Z
    by: agent-S-1077
  - to: in-progress
    at: 2026-12-29T03:20:02Z
    by: agent-S-1077
  - to: done
    at: 2026-12-29T03:20:28Z
    by: agent-S-1077
stream: S-1077
tags: [dashboard]
touches: [design/tech/README.md, design/tech/sveltekit.md, design/tech/markdown.md, design/tech/node.md]
after: [T-4617]
usage:
  source: log
  seconds: 26
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 12
      output: 2699
      cache_read: 797561
      cache_write: 29167
      cost: 0.4088
---
# T-4618 Bring design/tech up to the versions the lockfile holds, and say how a transitive advisory is cleared

## Work

It waits for T-4617, which settles the versions and whether an override stays.

- `design/tech/sveltekit.md`: the `jsdom` row gives the new version.
- `design/tech/README.md`: the "Vitest, jsdom, Playwright" row gives it too, and the mermaid row if mermaid moved.
- `design/tech/markdown.md`: the `mermaid` row gives its version, and says that the lockfile holds es-toolkit past GHSA-mc5p-3gj7-h877 inside mermaid's own range, with the version it holds.
- `design/tech/node.md`: a row says how an advisory in a package flaiover does not name is cleared: raise the package that brings it when a release does, else move it inside its range with an `overrides` entry that is then removed. It names each override kept, with the advisory it answers and when it can go, or says that none is kept.
- Leave `design/tech/ci.md` as it is unless its `pnpm audit` row is no longer true: it lists the ignored advisories, and none is added.
- Bump `updated` in each file changed.

## Done when

- Every version these files give for jsdom, mermaid, parse5, and es-toolkit is the one in `flaiover/pnpm-lock.yaml`.
- Each override in `flaiover/pnpm-workspace.yaml` is named in `design/tech/node.md` with its advisory and when it can go.
- `flai check --strict` and the markdown lint pass.

## Notes

Written by the planner. It covers the story's criterion 4.
