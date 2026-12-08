---
id: T-3783
type: task
nature: improvement
title: Say in the design and the operator docs that flai serve opens a thread per project while a host-wide checks list is held, and close I-0450
status: done
parent: S-0894
owner: alex
created: 2026-12-08T09:02:17Z
updated: 2026-12-08T10:57:37Z
transitions:
  - to: ready
    at: 2026-12-08T10:57:14Z
    by: agent-S-0894
  - to: in-progress
    at: 2026-12-08T10:57:14Z
    by: agent-S-0894
  - to: done
    at: 2026-12-08T10:57:37Z
    by: agent-S-0894
stream: S-0894
tags: [flai, docs]
touches: [design/system/flai-cli.md, docs/operators/index.md, docs/operators/runbooks/update.md]
after: [T-3782]
usage:
  source: log
  seconds: 23
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 14
      output: 2523
      cache_read: 1301846
      cache_write: 34669
      cost: 0.5388
  strategic:
    - kind: orchestrator
      seconds: 8
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 2
          output: 21
          cache_read: 162344
          cache_write: 1177
          cost: 0.0543
---
# T-3783 Say in the design and the operator docs that flai serve opens a thread per project while a host-wide checks list is held, and close I-0450

## Work

Describe what T-3782 built where S-0886 described only the start-up line. Each change goes in the place named here:

- `design/system/flai-cli.md`: in the `flai serve checks` row of § Commands, add what `flai serve` does beyond its start-up warning: one thread per served project with the `checks` action on, on its `system-flow.yaml`, resolved once the keys are gone. Word it like the login thread in § The host's budget state.
- `docs/operators/index.md`: in the paragraph **A host-wide list from an older flai.**, say that the operator also gets that thread on each project, which the dashboard shows, and that it resolves once they move or clear the list.
- `docs/operators/runbooks/update.md`: in step 7, name the thread beside `flai serve`'s start warning.

Then close the issue with `flai issue close I-0450 --reason "<what fixed it>"`, naming T-3782's thread and S-0894. That command rewrites the issue file and `design/issues/summary.md`.

Waits for T-3782, because it describes the thread T-3782 builds and closes the issue only once the fix is in.

## Done when

- The three documents say that the thread opens and that it resolves.
- `flai issue close I-0450` has run, and the issue reads `closed` with its reason.
- `flai test` passes on the changed paths, which runs the markdown lint.

## Notes
