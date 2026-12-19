---
id: T-4296
type: task
nature: improvement
title: flai upgrade names the states the template's board gained that the project's board lacks, once per change, and never writes the project's file
status: done
parent: S-1013
owner: alex
created: 2026-12-18T00:38:35Z
updated: 2026-12-19T02:12:28Z
transitions:
  - to: ready
    at: 2026-12-19T01:39:17Z
    by: agent-S-1013
  - to: in-progress
    at: 2026-12-19T01:39:17Z
    by: agent-S-1013
  - to: done
    at: 2026-12-19T02:12:28Z
    by: agent-S-1013
stream: S-1013
tags: [cli, template]
touches: [flai/internal/upgrade/upgrade.go, flai/internal/upgrade/upgrade_test.go]
usage:
  source: log
  seconds: 1991
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 125
      output: 6422
      cache_read: 1117996
      cache_write: 47639
      cost: 0.622
---
# T-4296 flai upgrade names the states the template's board gained that the project's board lacks, once per change, and never writes the project's file

## Work

- For the workflow file classed `Keep`, `Describe` in `flai/internal/upgrade/upgrade.go` says today only that the template's baseline changed. Read the states of the template's file and of the project's file. When the template's has states the project's lacks, name them: for example `the template's board gained the state validating, which the project's board lacks: carry it over in a story`. Keep the existing sentence for any other change.
- The class stays `Keep`, and `Relock` still records the new hash, so the notice is given once per change (ADR-0307 §4). Upgrade never writes the project's file.
- A file that does not parse on either side keeps today's sentence.
- In `upgrade_test.go`, render a template whose board has `validating` over a project whose board lacks it. Show that the plan keeps the project's file, that the summary names `validating`, and that a second upgrade says nothing more.

This task waits for no other task. It reads only the state names in the two files, so it does not need T-4294's template lane to be written first.

## Done when

- `flai test flai/internal/upgrade` passes.
- The new test shows the notice once, naming the gained state, and the project's file unchanged.

## Notes
