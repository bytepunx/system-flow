---
id: T-3745
type: task
nature: remediation
title: Say in the design and the docs that a checks run is kept under its project
status: done
parent: S-0884
owner: alex
created: 2026-12-08T03:15:50Z
updated: 2026-12-08T04:14:08Z
transitions:
  - to: ready
    at: 2026-12-08T03:57:00Z
    by: agent-S-0884
  - to: in-progress
    at: 2026-12-08T03:57:02Z
    by: agent-S-0884
  - to: done
    at: 2026-12-08T04:14:08Z
    by: agent-S-0884
stream: S-0884
tags: [flai]
touches: [design/system/kluster.md, design/system/flai-cli.md, docs/operators/index.md, docs/operators/runbooks/backup.md, docs/users/flai.md]
after: [T-3742]
usage:
  source: log
  seconds: 1026
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 39
      output: 10565
      cache_read: 2458979
      cache_write: 94521
      cost: 1.2887
---
# T-3745 Say in the design and the docs that a checks run is kept under its project

## Work

Write only the parts the story's Notes name as this story's:

- `design/system/kluster.md` § What is recorded and read: the **checks status** item, which names `serve/checks/<story>.json` beside the host configuration.
- `design/system/flai-cli.md` § Commands: the `flai checks run|status|cancel|tail` row.
- `docs/operators/index.md`: the Logs row of the first table, and one paragraph in § The checks host action (S-0082) on where a run is kept, and that `~/.flai/serve/checks/` is no longer written and may be deleted.
- `docs/operators/runbooks/backup.md`: the `agents.json`, `agents/`, `checks/` row, with the run now under each project's `.flai-cache/checks/`.
- `docs/users/flai.md`: the example log path under § A story's agent checks its story before review.

Waits for T-3742: it describes the place T-3742 chooses. It shares no path with T-3744 and runs beside it.

## Done when

- Each part above names the run's place under the project, and no line names `~/.flai/serve/checks/` as where a run is written.
- The markdown lint passes on the changed files.

## Notes
