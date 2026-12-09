---
id: D-0731
title: A flai serve event the browser must hear needs its own hop in flaiover's Repo, flaiover/src/lib/server/repo.ts, which re-emits only the event kinds it names
kind: cause
sources: [S-0921]
topics: [flaiover, dashboard, sveltekit, code]
paths: [flaiover/src/lib/server/repo.ts, flaiover/src/lib/server/project-events.test.ts, flaiover/src/lib/server/events-socket.ts]
date: 2026-12-09
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0731 A flai serve event the browser must hear needs its own hop in flaiover's Repo, flaiover/src/lib/server/repo.ts, which re-emits only the event kinds it names

S-0921 added two events, `kluster` and `checks`, that flai serve sends when a story's deploy or checks run starts and ends. ADR-0357 names the path through flaiover's `AgentHub`, the registry, and the live-events socket, but not the `Repo`. The task's sub-agent found the browser never heard them, because `Repo` passes on only the kinds it subscribes to.

From S-0921's narrative (`wip/archive/agents/S-0921.md`, Decisions):

```text
T-3907's sub-agent found that flaiover's Repo (flaiover/src/lib/server/repo.ts)
re-emits only change, agent, and resolve, so the browser never heard kluster
or checks; I added the hop and its test in project-events.test.ts to T-3907,
and it drops the cached board answer so the card fields are current.
```

So a story that adds an event the dashboard's pages listen to adds a `reg.on('<kind>', ...)` hop in `Repo` that re-emits it for the project, and a test in `flaiover/src/lib/server/project-events.test.ts`. Since S-0921 the hops are `change`, `agent`, `resolve`, `kluster`, and `checks`.

Source: S-0921.
