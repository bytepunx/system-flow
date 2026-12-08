---
id: T-3787
type: task
nature: remediation
title: Correct project-manifest.md's pull-request sentence and document dashboard.bind
status: done
parent: S-0892
owner: alex
created: 2026-12-08T09:05:25Z
updated: 2026-12-08T10:28:19Z
transitions:
  - to: ready
    at: 2026-12-08T10:22:52Z
    by: system-flow
  - to: in-progress
    at: 2026-12-08T10:22:53Z
    by: system-flow
  - to: done
    at: 2026-12-08T10:28:19Z
    by: agent-S-0892
stream: S-0892
tags: [docs, manifest]
touches: [design/system/project-manifest.md]
usage:
  source: log
  seconds: 326
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 15
      output: 2686
      cache_read: 1092680
      cache_write: 22058
      cost: 0.4119
---
# T-3787 Correct project-manifest.md's pull-request sentence and document dashboard.bind

## Work

Two I-0390 instances stand in `design/system/project-manifest.md`. Waits for no task: no other task touches this file.

- "Nothing acts on pull-request yet", near line 398: `flai/cmd/accept.go` dispatches pull-request acceptance to `acceptThroughRemote` in `flai/cmd/accept_remote.go` (ADR-0170). Say what acting on it does now, linking ADR-0170 rather than restating it.
- `dashboard.bind`: the manifest reads it (`flai/internal/manifest/manifest.go`, the dashboard block's `Bind`), but the page's dashboard block, near line 47, does not name it. Add it to the example and the key's prose, from what the code does with it; `docs/operators/settings.md` already indexes it.

Bump the page's `updated`.

## Done when

- The page no longer says nothing acts on pull-request acceptance, and it names `dashboard.bind` with what it does.
- The markdown lint passes on the page.

## Notes
