---
id: T-4296
type: task
nature: improvement
title: flai upgrade names the states the template's board gained that the project's board lacks, once per change, and never writes the project's file
status: backlog
parent: S-1013
owner: alex
created: 2026-12-18T00:38:35Z
updated: 2026-12-18T00:38:55Z
transitions: []
stream: S-1013
tags: [cli, template]
touches: [flai/internal/upgrade/upgrade.go, flai/internal/upgrade/upgrade_test.go]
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
