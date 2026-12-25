---
id: T-4481
type: task
nature: improvement
title: flai design init commits what it writes with --autocommit and --trailer, as the dashboard's other writes do
status: done
parent: S-1045
owner: alex
created: 2026-12-23T06:54:06Z
updated: 2026-12-25T01:15:55Z
transitions:
  - to: ready
    at: 2026-12-25T00:55:35Z
    by: agent-S-1045
  - to: in-progress
    at: 2026-12-25T00:55:35Z
    by: agent-S-1045
  - to: done
    at: 2026-12-25T01:15:55Z
    by: agent-S-1045
stream: S-1045
tags: [cli]
touches: [flai/cmd/design.go, flai/cmd/design_test.go, flai/cmd/subproject.go, docs/users/flai-reference.md, docs/operators/settings.md, docs/users/flai.md]
usage:
  source: log
  seconds: 1220
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 303
      output: 15811
      cache_read: 4568405
      cache_write: 146002
      cost: 2.1545
  strategic:
    - kind: orchestrator
      seconds: 6
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 1
          output: 7
          cache_read: 19240
          cache_write: 783
          cost: 0.0075
---
# T-4481 flai design init commits what it writes with --autocommit and --trailer, as the dashboard's other writes do

## Work

Criterion 1 says the method commits "as the dashboard's other writes do", but `flai design init` commits nothing (`flai/cmd/design.go`, `newDesignInitCmd`). The host API runs flai commands with `build`'s arguments, as `adr.new` runs `flai adr new --autocommit --trailer=…`. So the command needs the flags first. It waits for nothing in this story.

- Add `--autocommit` and `--trailer` (repeatable) to `flai design init`, as `flai adr new` has them (`flai/cmd/adr.go`, about line 186). With `--autocommit`, commit the token file, the guidance, and the stylesheet when one is written, in one commit, unless the manifest sets `dashboard.autocommit: false`.
- With `--json`, name the commit in the answer, as `flai adr new --autocommit` does.
- Say in the command's help that the host method `design.init` runs it, as `flai analyze`'s help names `analyze.run`.

## Done when

- Tests in `flai/cmd/design_test.go` cover a commit of the token file and the guidance, a commit with the stylesheet, `dashboard.autocommit: false`, and no commit without the flag.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-S-1045.
