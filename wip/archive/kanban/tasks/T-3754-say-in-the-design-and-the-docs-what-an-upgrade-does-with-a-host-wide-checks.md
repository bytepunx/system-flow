---
id: T-3754
type: task
nature: remediation
title: Say in the design and the docs what an upgrade does with a host-wide checks list and how to move it
status: done
parent: S-0886
owner: alex
created: 2026-12-08T03:16:51Z
updated: 2026-12-08T07:50:47Z
transitions:
  - to: ready
    at: 2026-12-08T07:41:51Z
    by: agent-S-0886
  - to: in-progress
    at: 2026-12-08T07:41:51Z
    by: agent-S-0886
  - to: done
    at: 2026-12-08T07:50:47Z
    by: agent-S-0886
stream: S-0886
tags: [flai]
touches: [docs/operators/index.md, docs/operators/runbooks/update.md, docs/operators/settings.md, docs/users/flai.md, docs/users/flai-reference.md, design/system/flai-cli.md, design/system/project-manifest.md, design/system/workflow.md, flai/cmd/check.go, flai/cmd/check_stats_test.go]
after: [T-3750, T-3751]
usage:
  source: log
  seconds: 536
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 85
      output: 27562
      cache_read: 5634106
      cache_write: 267565
      cost: 3.2598
---
# T-3754 Say in the design and the docs what an upgrade does with a host-wide checks list and how to move it

## Work

Write only the parts the story's Notes name as this story's:

- `docs/operators/index.md` § The checks host action (S-0082): one paragraph on what an upgrade does with a host-wide list, what reaches it meanwhile, the advice and the log line, and the move.
- `docs/operators/runbooks/update.md`: a step that runs the move after an upgrade.
- `docs/operators/settings.md`: the host-wide `checks.commands` and `checks.timeout_minutes` rows, marked as the ADR leaves them.
- `docs/users/flai.md` § Configuration: the move command.
- `docs/users/flai-reference.md`: regenerate with `make flai-reference`.
- `design/system/flai-cli.md` § Commands: the move in the `flai serve checks` row.

Waits for T-3750 and T-3751: it describes the move, the reach, the advice, and the log line they build.

## Done when

- Each part above says what an upgrade does with a host-wide list and how to move it, and `TestSettingsIndex`, `TestReferenceIsCurrent`, and `TestFlagIndexIsCurrent` pass.
- The markdown lint passes on the changed files.

## Notes
