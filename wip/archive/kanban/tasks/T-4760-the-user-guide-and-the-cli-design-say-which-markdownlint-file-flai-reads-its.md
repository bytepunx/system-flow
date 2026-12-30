---
id: T-4760
type: task
nature: remediation
title: The user guide and the CLI design say which markdownlint file flai reads its rules from
status: done
parent: S-1103
owner: alex
created: 2026-12-30T15:09:11Z
updated: 2026-12-30T16:11:14Z
transitions:
  - to: ready
    at: 2026-12-30T16:10:48Z
    by: agent-S-1103
  - to: in-progress
    at: 2026-12-30T16:10:49Z
    by: agent-S-1103
  - to: done
    at: 2026-12-30T16:11:14Z
    by: agent-S-1103
stream: S-1103
tags: [cli, docs]
touches: [docs/users/flai.md, design/system/flai-cli.md]
after: [T-4759]
usage:
  source: log
  seconds: 25
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 81
      output: 1881
      cache_read: 484586
      cache_write: 16912
      cost: 0.2702
---
# T-4760 The user guide and the CLI design say which markdownlint file flai reads its rules from

## Work

Waits for T-4759, whose order, `extends`, and refusals it describes.

- `docs/users/flai.md`, § Check the repository: the paragraph that begins "When the project has a markdownlint configuration at its root" lists the files with no order. Say that a `.markdownlint.*` file wins, that a `.markdownlint-cli2` file's `config` is read only when there is none, and what a cli2 file with neither gives. Say that `extends` is followed, what happens when it leads to no file, a broken one, or a cycle, that a package name is not read, and that a `.cjs` or `.mjs` file is not run, so nothing is linted from it.
- `design/system/flai-cli.md`: the paragraph that begins "The markdown lint of `wip` that `flai check` runs works the same way" says the hash is taken over the configuration file's bytes. Say it covers each file the rules came from. State the order and `extends` there in a sentence or two, and link the user guide for the rest rather than repeat it.

## Done when

- Both documents agree with `mdlint.Load`, and each `updated` date is bumped.
- `flai check --strict` and the markdown lint pass on them.

## Notes
