---
id: D-0754
title: flai guard lets a story's agent run flai assistant send, as it runs flai analyze and flai curate, while a turn, held to the assist role file, cannot start another turn
kind: decision
sources: [S-0953, T-4060]
topics: [assistant, agents, guard]
paths: [flai/internal/guard/roles.go, design/workflows/roles/assistant.md]
date: 2026-12-13
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0754 flai guard lets a story's agent run flai assistant send, as it runs flai analyze and flai curate, while a turn, held to the assist role file, cannot start another turn

S-0953 decided who may start an assistant turn. Its narrative says: "A story's agent may run flai assistant send, as it may run flai analyze and flai curate today; the assist role itself is held to its role file's commands, so a turn cannot start another turn."

So `flai guard` does not refuse `flai assistant send` to a story's agent, which a story such as a dashboard story can use to exercise a real turn. A turn itself runs with `FLAI_ROLE=assist`, and its guard passes only what `design/workflows/roles/assistant.md` names, which leaves `flai assistant send` out ([ADR-0373](../adrs/0373-the-operator-s-assistant-is-a-built-in-role-behind-the-assistant-host-action.md) § 5).

Source: the Decisions of S-0953's narrative, `wip/archive/agents/S-0953.md`.
