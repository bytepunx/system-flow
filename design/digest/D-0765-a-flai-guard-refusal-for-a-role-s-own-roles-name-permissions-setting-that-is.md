---
id: D-0765
title: "A flai guard refusal for a role's own roles.<name>.permissions setting that is off names the manifest it read, for every role, while the orchestrator's orchestration.permissions refusals do not"
kind: decision
sources: [S-0980, T-4199]
topics: [flai, code, assistant]
paths: [flai/internal/guard/roles.go, flai/cmd/guard_roles_test.go]
date: 2026-12-17
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0765 A flai guard refusal for a role's own roles.<name>.permissions setting that is off names the manifest it read, for every role, while the orchestrator's orchestration.permissions refusals do not

S-0980's task T-4199 added the manifest to the refusal `flai guard` gives for a permission that is off: `which is off in <root>/system-flow.yaml`, or `which is off, as the project's manifest could not be read`. The design and the users' guide describe it for the assistant (`design/system/strategic-agents.md`, the assistant's guard; `docs/users/flai.md`). The story's narrative records that it reaches further:

> T-4199 names the manifest for every role's own roles.<name>.permissions setting, not only the assistant's; the orchestrator's orchestration.permissions refusals are unchanged.

So a project's defined role, such as a reviewer, gets the manifest in its refusal too, and `flai/cmd/guard_roles_test.go` expects it. A story that changes the orchestrator's refusal text, `Guard.orchestrate`, should not expect the manifest there. Sources: S-0980 (`wip/archive/agents/S-0980.md`, Decisions) and T-4199.
