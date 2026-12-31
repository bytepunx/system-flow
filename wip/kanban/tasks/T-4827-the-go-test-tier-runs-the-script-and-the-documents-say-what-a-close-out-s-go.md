---
id: T-4827
type: task
nature: improvement
title: The go-test tier runs the script, and the documents say what a close-out's Go tests are now
status: backlog
parent: S-1123
owner: agent
created: 2026-12-31T13:02:59Z
updated: 2026-12-31T13:03:24Z
transitions: []
stream: S-1123
tags: [cli]
touches: [system-flow.yaml, scripts/go-test-domains.sh, design/system/project-manifest.md, design/system/workflow.md, design/conventions/tooling.md]
after: [T-4826]
---
# T-4827 The go-test tier runs the script, and the documents say what a close-out's Go tests are now

## Work

Criterion 7, and criterion 1 in the manifest. Its place in the plan: last, once the operator has settled the limit.

Set the limit in the script. Point the `go-test` tier's command at it in `system-flow.yaml`, by hand and leaving the other lines as they are (D-0449). Then correct what describes the tier: the section on a close-out's Go tests in `workflow.md`, `project-manifest.md`, and the project additions of `tooling.md`.

Run `flai test` on one path of a small domain, one of the base, and one of `cmd`, and keep each time and selection in the narrative.

## Done when

- `flai test` and `flai verify` run the tier through the script, and `flai test --all` still leaves `go-test` to `integration`, which covers it.
- A tier run whose script is missing or refuses fails the tier and does not pass it.
- `flai check --strict` and the markdown lint pass.

## Notes
