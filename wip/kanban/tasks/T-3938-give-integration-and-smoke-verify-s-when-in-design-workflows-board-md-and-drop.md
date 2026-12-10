---
id: T-3938
type: task
nature: improvement
title: Give integration and smoke verify's when in design/workflows/board.md and drop their queue and when from system-flow.yaml
status: backlog
parent: S-0927
owner: alex
created: 2026-12-10T20:37:40Z
updated: 2026-12-10T20:37:40Z
transitions: []
stream: S-0927
tags: [flai]
touches: [design/workflows/board.md, system-flow.yaml]
---
# T-3938 Give integration and smoke verify's when in design/workflows/board.md and drop their queue and when from system-flow.yaml

## Work

It waits for no task of this story. It needs S-0917 accepted and a flai that reads `verify.when` installed on this host.

Before you change a file, check that the flai `flai serve` and the MCP server run reads `verify.when`. The workflow file's parse is strict, and a flai that cannot run the file refuses to open the repository (ADR-0307 §2). If the installed flai is older, block this task and ask on the story's plan thread.

- Run `flai check` and take the `verify.when` lines its advice gives for `integration` and `smoke`.
- In `design/workflows/board.md`, write those lines on the move from in-progress to review and on the acceptance, as ADR-0359's mapping does. Change nothing else of either transition.
- In `system-flow.yaml`, remove `queue` and `when` from the `integration` and `smoke` tiers. Change nothing else of the tiers.

## Done when

- `design/workflows/board.md` gives the `verify.when` that `flai check` advised, on both transitions.
- Neither `integration` nor `smoke` in `system-flow.yaml` gives `queue` or `when`.
- `flai check --strict` gives no `manifest.tests-retired` and no workflow finding.
- `flai test` passes on the changed paths.

## Notes
