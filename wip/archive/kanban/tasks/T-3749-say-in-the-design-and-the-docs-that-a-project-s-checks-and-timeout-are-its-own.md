---
id: T-3749
type: task
nature: improvement
title: Say in the design and the docs that a project's checks and timeout are its own
status: done
parent: S-0885
owner: alex
created: 2026-12-08T03:16:19Z
updated: 2026-12-08T06:39:53Z
transitions:
  - to: ready
    at: 2026-12-08T06:35:35Z
    by: agent-S-0885
  - to: in-progress
    at: 2026-12-08T06:35:37Z
    by: agent-S-0885
  - to: done
    at: 2026-12-08T06:39:53Z
    by: agent-S-0885
stream: S-0885
tags: [flai]
touches: [docs/operators/settings.md, docs/users/flai.md, docs/users/flai-reference.md, docs/operators/index.md, docs/operators/runbooks/migrate.md, design/system/flai-cli.md, design/system/project-manifest.md]
after: [T-3747, T-3748]
usage:
  source: log
  seconds: 256
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 85
      output: 27458
      cache_read: 5408375
      cache_write: 233813
      cost: 2.9688
---
# T-3749 Say in the design and the docs that a project's checks and timeout are its own

## Work

Write only the parts the story's Notes name as this story's:

- `docs/operators/settings.md`: the `checks.*` rows under § flai configuration and the `checks` rows under § Project manifest.
- `docs/users/flai.md`: the `checks.commands` and `checks.timeout_minutes` rows under § Configuration.
- `docs/users/flai-reference.md`: regenerate with `make flai-reference`.
- `docs/operators/index.md` § The checks host action (S-0082): the command block, with `--project`, and the paragraph on naming checks.
- `docs/operators/runbooks/migrate.md`: the `flai serve checks show` step, per project.
- `design/system/flai-cli.md` § Commands: the `flai serve checks` row, and the paragraphs on `flai import --commit` and `flai import test` that name the host's `checks.commands`.
- `design/system/project-manifest.md`: a `checks:` entry, and the timeout key if the ADR puts one in the manifest.

Waits for T-3747 and T-3748: it describes the resolution and the views they build.

## Done when

- Each part above says a project's checks and timeout are its own and where they are named, and `TestSettingsIndex`, `TestReferenceIsCurrent`, and `TestFlagIndexIsCurrent` pass.
- The markdown lint passes on the changed files.

## Notes
