---
id: D-0755
title: The command harness does not refuse role assist, so an assistant turn on it starts and ends with no final text, which the conversation records as a failed turn
kind: decision
sources: [S-0953]
topics: [assistant, harness, agents]
paths: [flai/internal/serve/assistant.go, flai/internal/harness]
date: 2026-12-13
status: absorbed
absorbed_by: "design/system/strategic-agents.md#what-the-assistant-does-not-do"
asked_again: []
cited: [S-0975, T-4129, TH-1491]
---

# D-0755 The command harness does not refuse role assist, so an assistant turn on it starts and ends with no final text, which the conversation records as a failed turn

S-0953 left this gap for later. Its narrative's Known gaps say: "the command harness does not refuse role assist (a turn on it ends with no final text); the container harness and opencode refuse it".

The design says the assistant runs on claude-code on the host, and that the `container` harness and opencode refuse role `assist` ([strategic-agents.md](../system/strategic-agents.md#what-the-assistant-does-not-do)). It does not say that the `command` harness takes the turn: with a command set, the starter starts it, and since the log ends on no result text, the turn ends `failed` with a `flai` message naming its log. A story that sets `assistant.agent` to the `command` harness, or tests a turn on it, meets that failure, not a refusal.

Source: the Decisions of S-0953's narrative, `wip/archive/agents/S-0953.md`.
