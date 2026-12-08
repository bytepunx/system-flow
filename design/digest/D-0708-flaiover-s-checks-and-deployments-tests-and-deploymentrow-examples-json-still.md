---
id: D-0708
title: "flaiover's checks and deployments tests and DeploymentRow.examples.json still give sample checks log paths under .flai-cache/serve/checks after S-0884 moved a checks run to .flai-cache/checks; they are sample values that pass, not a defect"
kind: decision
sources: [S-0884]
topics: [checks, kluster, flaiover, testing]
paths: [flaiover/src/routes/api/kluster/checks/checks.test.ts, flaiover/src/routes/api/kluster/deployments.test.ts, flaiover/src/routes/ops/deployments/deployments.svelte.test.ts, flaiover/src/lib/components/DeploymentRow.svelte.test.ts, design/components/flaiover/src/lib/components/DeploymentRow.examples.json]
date: 2026-12-08
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0708 flaiover's checks and deployments tests and DeploymentRow.examples.json still give sample checks log paths under .flai-cache/serve/checks after S-0884 moved a checks run to .flai-cache/checks; they are sample values that pass, not a defect

S-0884 moved where a checks run is kept: its state, cancel file, and log are now under `.flai-cache/checks/` of the project's main checkout (`serve.ChecksOf`), and flai no longer writes `~/.flai/serve/checks/` ([flai-cli.md](../system/flai-cli.md)). Several flaiover tests and one component examples file still give a `checks_log` or checks folder under `.flai-cache/serve/checks`:

- `flaiover/src/routes/api/kluster/checks/checks.test.ts`
- `flaiover/src/routes/api/kluster/deployments.test.ts`
- `flaiover/src/routes/ops/deployments/deployments.svelte.test.ts`
- `flaiover/src/lib/components/DeploymentRow.svelte.test.ts`
- `design/components/flaiover/src/lib/components/DeploymentRow.examples.json`

S-0884 left them on purpose. They are sample values the dashboard only displays or passes to `log.read`, so they pass as they are, and they were outside that story's touches. A story that changes the dashboard's checks panel or the Deployments page may bring them to `.flai-cache/checks/` with its own change. A story that finds them need not treat them as a defect or a missed move.

- S-0884, Decisions: "Left flaiover's test fixtures and design/components/flaiover/.../DeploymentRow.examples.json with example checks_log paths under .flai-cache/serve/checks: they are sample values that pass, outside this story's touches, and S-0887 changes the dashboard's checks panel."

Sources: the Decisions of wip/archive/agents/S-0884.md.
