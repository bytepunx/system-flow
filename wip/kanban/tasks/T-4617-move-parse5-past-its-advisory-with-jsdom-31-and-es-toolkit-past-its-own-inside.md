---
id: T-4617
type: task
nature: remediation
title: Move parse5 past its advisory with jsdom 31 and es-toolkit past its own inside mermaid 12's range
status: done
parent: S-1077
owner: alex
created: 2026-12-29T00:48:59Z
updated: 2026-12-29T03:18:56Z
transitions:
  - to: ready
    at: 2026-12-29T02:57:25Z
    by: agent-S-1077
  - to: in-progress
    at: 2026-12-29T02:57:27Z
    by: agent-S-1077
  - to: done
    at: 2026-12-29T03:18:56Z
    by: agent-S-1077
stream: S-1077
tags: [dashboard, ci]
touches: [flaiover/package.json, flaiover/pnpm-lock.yaml, flaiover/src/routes/board/board.svelte.test.ts, flaiover/src/lib/components/design/TokenSheet.svelte.test.ts]
after: [T-4616]
usage:
  source: log
  seconds: 1289
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 71
      output: 15436
      cache_read: 4561577
      cache_write: 166818
      cost: 2.3379
---
# T-4617 Move parse5 past its advisory with jsdom 31 and es-toolkit past its own inside mermaid 12's range

## Work

It waits for T-4616: that task's test must have drawn the diagrams on the old versions before this one moves them.

Work through `scripts/flaiover-pnpm.sh`, never a bare `pnpm`, and move only the packages the two advisories name and what those pull in. A whole `pnpm update` also moves `prettier-plugin-svelte`, which restyles 83 files ([D-0742](../../../design/digest/D-0742-a-flaiover-lockfile-update-for-pnpm-audit-advisories-moves-only-the-packages.md)).

1. Record `scripts/flaiover-pnpm.sh audit --audit-level=high` as it fails now: its counts by severity and its exit.
2. parse5: raise `jsdom` in `flaiover/package.json` to the newest 31.x. From 31.1.0 it asks for parse5 `^8.1.1`; 30.1.3, the last 30.x, still asks for `^8.0.1`. Read jsdom 31.0.0's breaking changes first. The planner could not reach its release notes. Its dependencies show that jsdom 31.3.0 no longer uses css-tree and `@asamuzakjp/dom-selector`, so watch tests that read computed styles or use unusual selectors.
3. es-toolkit: keep mermaid at 12.4.1, which asks for es-toolkit `^1.45.1`, and move the lockfile's es-toolkit to 1.53.1 or newer with an entry under `overrides` in `flaiover/pnpm-workspace.yaml`. Remove the entry once the lockfile holds the version, install again, and check that it stays. The story's `### Planning` says why not mermaid 13.
4. Keep an override only when the lockfile falls back without it. Give it a comment naming the advisory and when it can go.
5. Add no advisory to `auditConfig.ignoreGhsas`.
6. Run `flai test flaiover` by name, since a lockfile change selects no vitest tier, then `scripts/flaiover-build.sh`, then `scripts/flaiover-e2e.sh diagrams.e2e.ts`.

When jsdom 31 breaks component tests, fix the tests and add their files to this task's touches. When that is more than a few files, go back to jsdom 30.1 with parse5 moved inside its range as es-toolkit is, and say so in the narrative's Decisions.

## Done when

- `scripts/flaiover-pnpm.sh audit --audit-level=high` exits 0 with pnpm 10.34.5, and `ignoreGhsas` is unchanged.
- `flaiover/pnpm-lock.yaml` holds no parse5 below 8.1.1 and no es-toolkit below 1.53.1.
- The lockfile's diff moves only jsdom, parse5, es-toolkit, and what they pull in.
- The `flaiover` tier, the build, and the diagram test pass.
- The narrative says how each package moved, and why for each override kept.

## Notes

Written by the planner. When the audit names a high advisory published after 2026-12-28, move that package too if a patch or minor release fixes it; otherwise ask on a thread on the story.
