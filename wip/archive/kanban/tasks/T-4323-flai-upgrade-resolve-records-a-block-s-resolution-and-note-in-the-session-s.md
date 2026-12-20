---
id: T-4323
type: task
nature: feature
title: flai upgrade resolve records a block's resolution and note in the session's state
status: done
parent: S-1018
owner: alex
created: 2026-12-19T19:42:55Z
updated: 2026-12-20T01:37:58Z
transitions:
  - to: ready
    at: 2026-12-20T00:52:16Z
    by: agent-S-1018
  - to: in-progress
    at: 2026-12-20T00:52:16Z
    by: agent-S-1018
  - to: done
    at: 2026-12-20T01:37:58Z
    by: agent-S-1018
stream: S-1018
tags: [cli, template]
touches: [flai/internal/upgrade/resolve.go, flai/internal/upgrade/resolve_test.go, flai/internal/upgrade/session.go, flai/internal/upgrade/approve.go, flai/cmd/upgrade_resolve.go, flai/cmd/upgrade_resolve_test.go, flai/cmd/upgrade_session.go, flai/cmd/upgrade_session_test.go, docs/users/flai-reference.md, docs/operators/settings.md]
usage:
  source: log
  seconds: 2742
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 725
      output: 34201
      cache_read: 8213524
      cache_write: 258479
      cost: 3.8445
---
# T-4323 flai upgrade resolve records a block's resolution and note in the session's state

## Work

S-1017's session keeps no block state: a file's blocks come from `Classify` over the file on disk, numbered per file, and they move as soon as the worktree's file is rewritten. So a block is named here by the session's start state, which never changes: block `n` of a path is block `n` of `Classify(base, hasBase, template, project, template)`, the classing of the file as `start` left it (the template's text, every project change dropped), over the copies `start` kept under `.flai-cache/upgrade/`.

- In `flai/internal/upgrade/session.go`, give `Session` a list of block decisions (ADR-0398 §5): each with the path, the block's number, its kind, a sha256 of its base, template, and project lines (so a decision whose block no longer matches is reported, never applied to another block), its decision (`open` or `merged` here; `restored` and `erased` are S-1021's), the note, who, and when.
- In `flai/internal/upgrade/resolve.go`: `StartBlocks(root, path)` answers the file's blocks as `start` left them, each with its decision and note (none recorded is `open`); `Resolve(root, path, block, note, open bool, by, now)` records decision `merged` with the note, or with `open` keeps the block `open` with the note saying why it was left to the operator. It refuses a path the session does not hold, a block number the file has not, and an empty note, before writing anything; resolving again replaces the earlier decision.
- In `flai/internal/upgrade/approve.go`, `StatusOf` gives each file its blocks' count per decision (`open`, `merged`), and the session's totals.
- Add `flai upgrade resolve <path> <block> --note <text> [--open]` in `flai/cmd/upgrade_resolve.go`, registered as a subcommand of `flai upgrade`, with `--json`. Give `flai upgrade status` an optional `<path>` (`flai/cmd/upgrade_session.go`): with one, it prints the file's blocks as `start` left them, each with its number, kind, base, template, and project text, decision, and note, then the file's lines classed on disk as now; `--json` the same as an object. Without one it prints as now, with each file's open and merged block counts.
- Regenerate the reference and the settings index's flag tables (`make flai-reference`, D-0711).

It waits for no task: it builds on S-1017's session alone.

## Done when

A block's decision and note are recorded by `flai upgrade resolve` and shown by `flai upgrade status` and `flai upgrade status <path>`; a block resolved with `--open` stays open, with its note; a bad path, block, or empty note is refused writing nothing; all under tests.

## Notes
