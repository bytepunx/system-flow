---
id: D-0752
title: "A budget state kept per provider is keyed \"provider <harness name>\", such as \"provider claude-code\", never the bare harness name, which a budget state from before S-0720 used for a harness program"
kind: decision
sources: [S-0945]
topics: [agents, flai, go, budget]
paths: [flai/internal/serve/budget.go, design/adrs/0369-a-harness-carries-its-own-provider-and-the-host-s-providers-map-the-manifest-s.md, design/adrs/0290-the-host-s-budget-state-is-kept-per-provider-else-per-harness-program-and-login.md]
date: 2026-12-12
status: absorbed
absorbed_by: "design/system/flai-cli.md#the-hosts-budget-state"
asked_again: []
cited: []
---

# D-0752 A budget state kept per provider is keyed "provider <harness name>", such as "provider claude-code", never the bare harness name, which a budget state from before S-0720 used for a harness program

S-0945 made a harness carry its own provider ([ADR-0369](../adrs/0369-a-harness-carries-its-own-provider-and-the-host-s-providers-map-the-manifest-s.md)). ADR-0369 § 3 keeps the budget state of [ADR-0290](../adrs/0290-the-host-s-budget-state-is-kept-per-provider-else-per-harness-program-and-login.md) per provider, "now the name of the harness that carries it". Taken literally, that key is the bare harness name, which is also the key of a budget state of the shape before S-0720, kept under a harness program's name and still read under ADR-0290 § 2.

S-0945's narrative, `wip/archive/agents/S-0945.md`, records under Decisions:

> A budget kept per provider is keyed `provider <harness name>` rather than the bare harness name, so it cannot clash with a budget key from before S-0720 that named a harness program; ADR-0369 § 5's intent (per harness provider) stands.

So the key is the word `provider`, a space, and the harness's name, such as `provider claude-code` (`flai/internal/serve/budget.go`). Code or a test that reads, writes, or clears a provider's budget state, as `flai serve budget clear` does, uses that form, not the bare name.

Source: S-0945's narrative, § Decisions.
