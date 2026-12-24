---
id: D-0731
title: A flai serve event the browser must hear needs its own hop in flaiover's Repo, flaiover/src/lib/server/repo.ts, which re-emits only the event kinds it names
kind: cause
sources: [S-0921, S-1019, T-4329, S-1032, T-4386]
topics: [flaiover, dashboard, sveltekit, code]
paths: [flaiover/src/lib/server/repo.ts, flaiover/src/lib/server/project-events.test.ts, flaiover/src/lib/server/events-socket.ts, flaiover/src/lib/server/agent.ts, flaiover/src/lib/server/agent.test.ts, flaiover/src/lib/server/events-socket.test.ts, flaiover/src/lib/events.ts]
date: 2026-12-09
status: active
absorbed_by: ""
asked_again: []
cited: [S-1032, T-4386]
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

S-1019 met the same gap one step earlier, in flaiover's `AgentHub`, when T-4329 made flai serve send an `upgrade` notification as a template upgrade session changes. Its narrative, `wip/archive/agents/S-1019.md`, records under Decisions:

> T-4329 found the dashboard's hub drops notification methods it does not know, so it widened to flaiover/src/lib/server/agent.ts and events-socket.ts (and their tests) to relay upgrade as {type: 'upgrade', to, step, path, block, status, decision}; the browser's $lib/events.ts stays S-1020's.

So a new flai serve notification also needs the hub in `flaiover/src/lib/server/agent.ts` to know its method, and `flaiover/src/lib/server/events-socket.ts` to relay it to the browser, each with its test, before the page's listener in `flaiover/src/lib/events.ts` can hear it.

S-1032 met the gap a third time, for flai serve's `run` notification, and planned for it from the start by citing this entry. Its narrative, `wip/archive/agents/S-1032.md`, records under Decisions:

> flai serve's `run` notification reaches no browser today: AgentHub, Repo.watch, and events-socket relay change, agent, resolve, kluster, checks, assistant, and upgrade only (D-0731). T-4386 adds the server hops and T-4387 the events.ts listener

Sources: S-0921, S-1019, S-1032.
