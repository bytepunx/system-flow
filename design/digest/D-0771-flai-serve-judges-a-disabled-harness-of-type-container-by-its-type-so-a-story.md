---
id: D-0771
title: flai serve judges a disabled harness of type container by its type, so a story whose agent started in that container keeps its checks and close-out in a container, off the host
kind: decision
sources: [S-0995, I-0470]
topics: [agents, harness, flai, go]
paths: [flai/internal/serve/agents_harness.go, flai/internal/serve/checks.go, flai/internal/serve/verifyjob_container.go]
date: 2026-12-17
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0771 flai serve judges a disabled harness of type container by its type, so a story whose agent started in that container keeps its checks and close-out in a container, off the host

S-0995 made `AgentConfig.onContainer` resolve an agent's harness name to its type, as the start does (ADR-0372 § 2), so that the checks and the close-out of a story on a named harness of type `container` run in its container (I-0470). It also decided what a disabled harness of that type gives.

From S-0995's narrative (`wip/archive/agents/S-0995.md`, Decisions):

```text
T-4192's sub-agent judges a disabled harness of type container by its type
in onContainer: a story whose agent started in that container keeps its
checks and close-out off the host (ADR-0274).
```

Disabling the harness stops new starts on it. It does not move a story already working in that container onto the host for its checks or its close-out.
