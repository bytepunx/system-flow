---
id: T-4735
type: task
nature: remediation
title: The design and the settings index say which flai a state job runs
status: done
parent: S-1097
owner: alex
created: 2026-12-30T13:12:39Z
updated: 2026-12-30T14:00:42Z
transitions:
  - to: ready
    at: 2026-12-30T13:59:18Z
    by: system-flow
  - to: in-progress
    at: 2026-12-30T13:59:18Z
    by: system-flow
  - to: done
    at: 2026-12-30T14:00:42Z
    by: agent-S-1097
stream: S-1097
tags: [cli]
touches: [design/system/flai-cli.md, design/system/workflow.md, design/system/workflow-agents.md, design/system/project-manifest.md, docs/operators/settings.md]
after: [T-4734]
usage:
  source: log
  seconds: 84
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 332
      output: 1670
      cache_read: 267654
      cache_write: 18498
      cost: 0.2362
---
# T-4735 The design and the settings index say which flai a state job runs

## Work

Waits for T-4734, whose ADR and behaviour these describe. Link that ADR from each, and state the rule once, in `flai-cli.md`.

- `design/system/flai-cli.md`, The close-out job, **The state job (S-0810)**: it says each suite step runs "this flai's `flai verify`". Say which flai runs it on the host, in a container, and without the key.
- `design/system/flai-cli.md`, Versions: the host's flai and the tree: a list item of its own beside "The tree's flai checks a close where the manifest names it", with the reader that passes over `flai.minimum`.
- `design/system/workflow.md`, What a state's `runs` starts, step 2, and `design/system/workflow-agents.md`, the state job's item: which flai runs the suite, in a sentence.
- `design/system/project-manifest.md`, the `flai.command` item, and `docs/operators/settings.md`, the `flai.command` row: the state job is the key's second use beside task done's check. Name the preflight's use (ADR-0311) too where the text lists the uses.

Write each in the present tense, as `documentation.md` says.

## Done when

- No passage under `design/system` or `docs` says that a state job on the host always runs flai serve's own flai.
- The five files describe the behaviour T-4734 delivered, its fallback to flai serve's own flai included.
- `flai check --strict` and the markdown lint pass, and `flai test` passes on the changed files, the `settings-index` tier among them.

## Notes
