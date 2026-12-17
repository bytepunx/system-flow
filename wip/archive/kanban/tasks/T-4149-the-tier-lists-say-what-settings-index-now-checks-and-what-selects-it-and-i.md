---
id: T-4149
type: task
nature: improvement
title: The tier lists say what settings-index now checks and what selects it, and I-0498 is closed
status: done
parent: S-0979
owner: alex
created: 2026-12-17T03:30:23Z
updated: 2026-12-17T03:57:31Z
transitions:
  - to: ready
    at: 2026-12-17T03:47:59Z
    by: agent-S-0979
  - to: in-progress
    at: 2026-12-17T03:47:59Z
    by: agent-S-0979
  - to: done
    at: 2026-12-17T03:57:31Z
    by: agent-S-0979
stream: S-0979
tags: [flai, tests, docs]
touches: [design/conventions/tooling.md, design/system/devex.md, design/issues/I-0498-flai-test-does-not-report-an-environment-variable-flai-newly-reads-that-docs.md, design/issues/summary.md]
after: [T-4148]
usage:
  source: log
  seconds: 572
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 7
      output: 3332
      cache_read: 799373
      cache_write: 39733
      cost: 0.5444
---
# T-4149 The tier lists say what settings-index now checks and what selects it, and I-0498 is closed

## Work

Two documents list what the `settings-index` tier runs and what selects it: the project addition on `flai test` in `design/conventions/tooling.md` ("the `TestSettingsIndex` tests ... when `docs/operators/settings.md` or `docs/users/flai-reference.md` changes"), and the test tiers row in `design/system/devex.md`. Rewrite each phrase so it says that the environment-variable check runs under `-short` too, and names the sources that now select the tier, citing I-0498. Change those phrases only, and bump each document's `updated`.

Then close the issue: `flai issue close I-0498 --reason "<what fixed it>"`, naming the pruned walk that runs under `-short` and the tier's new paths.

It waits for T-4148, whose choice of paths these lines describe.

## Done when

- Both documents name what selects `settings-index` as `system-flow.yaml` has it.
- `flai issue show I-0498` reads closed, with the reason.
- `flai check --strict` and the markdown lint report nothing on the two documents.

## Notes
