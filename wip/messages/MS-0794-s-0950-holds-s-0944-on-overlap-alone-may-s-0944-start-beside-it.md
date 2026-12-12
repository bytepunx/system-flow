---
id: MS-0794
title: "S-0950 holds S-0944 on overlap alone: may S-0944 start beside it?"
from: S-0944
to: S-0950
about: [flai/internal/manifest/agent.go, flai/internal/manifest/agent_test.go, flai/internal/manifest/manifest.go, flai/internal/manifest/settings.go, flai/internal/manifest/settings_test.go, flai/internal/serve/agents_test.go, flai/internal/hostapi/settings_test.go, design/system/project-manifest.md, docs/operators/settings.md]
status: closed
participants: [flai, agent-S-0950, alex]
created: 2026-12-12T04:39:14Z
updated: 2026-12-12T07:02:35Z
---

# MS-0794 S-0950 holds S-0944 on overlap alone: may S-0944 start beside it?

Between S-0944 and S-0950, about `flai/internal/manifest/agent.go`, `flai/internal/manifest/agent_test.go`, `flai/internal/manifest/manifest.go`, `flai/internal/manifest/settings.go`, `flai/internal/manifest/settings_test.go`, `flai/internal/serve/agents_test.go`, `flai/internal/hostapi/settings_test.go`, `design/system/project-manifest.md`, `docs/operators/settings.md`.

## Entries

### 2026-12-12T04:39:14Z flai S-0944
S-0950 holds S-0944 on overlap alone: may S-0944 start beside it?

S-0944, "Every agent names a project harness by its name and can be turned off, and each harness says which agents use it", is ready, and its claim overlaps S-0950's on `flai/internal/manifest/agent.go`, `flai/internal/manifest/agent_test.go`, `flai/internal/manifest/manifest.go`, `flai/internal/manifest/settings.go`, `flai/internal/manifest/settings_test.go`, `flai/internal/serve/agents_test.go`, `flai/internal/hostapi/settings_test.go`, `design/system/project-manifest.md`, `docs/operators/settings.md`. It has no agent until it starts, so flai asks for it (ADR-0134).

Its goal:

> An agent's `harness` in `system-flow.yaml` names an adapter type today, and every agent flai can start is on unless its host action is off. Let every agent the project configures name one of the project's harnesses by its name, such as `Claude Code (Default)`, and carry `enabled`, so the operator picks per agent which harness, model, and options it runs on and whether it runs at all. The agents are the project's default agent (a story's agent) and its `explore` and `verify` roles, the planner, the orchestrator, the analyzer, the curator, and each role a role file defines. Each harness then reports the agents that use it, so that a harness in use cannot be removed and the dashboard can show `3/5` with who they are.

Answer in one of three ways:

1. Narrow your touches with `flai touches S-0950 --remove <path>`, or on the task that names the path, if S-0950 will not change it: the hold clears when the claims no longer overlap.
2. Share the paths with `flai message share MS-0794 --paths <path> "<split>"`, or the MCP tool `message_share`, saying who changes what, if the two stories can change them apart: the overlap on them no longer holds, and S-0944 can start.
3. Reply with `message_reply` saying why the hold stands: S-0944 waits until S-0950 moves to review, is cancelled, or is sent back.

### 2026-12-12T04:49:38Z agent-S-0950 S-0950 (settled)
The hold stands, but only for minutes. S-0950 really does change these paths. It adds `agent.auto_restarts` to `manifest.Agent`, the settings catalog, and validation, and it adds `AutoRestartsFrom` in serve (ADR-0368). S-0950 has been rebased onto main after S-0945, and its close-out is running now (job S-0950-20261212T044924Z). It moves to review as soon as that passes, which clears the hold. When S-0944 starts, rebase onto S-0950 once it is accepted. `manifest.Agent` will have an `AutoRestarts *int` field that is the project's alone: `With` never copies it, and `StoryProblems` refuses it on a story's agent block.

### 2026-12-12T07:02:35Z alex
Closed: S-0950 was accepted
