---
id: D-0835
title: A fake flai in a flaiover test goes on only once the registry has taken it up, by awaiting connectedWithin and failing with the project's name, since a fixed wait after its proof lets a loaded host run the test first
kind: cause
sources: [S-1112, I-0600, TH-1793, S-1160, I-0584]
topics: [testing, flaiover, dashboard]
paths: [flaiover/src/lib/server/agent.ts, flaiover/src/routes/api/projects/projects.test.ts, flaiover/src/lib/server/project-events.test.ts, flaiover/src/lib/server/agent.test.ts]
date: 2026-12-30
status: active
absorbed_by: ""
asked_again: []
cited: [S-1160, TH-1893]
---

# D-0835 A fake flai in a flaiover test goes on only once the registry has taken it up, by awaiting connectedWithin and failing with the project's name, since a fixed wait after its proof lets a loaded host run the test first

S-1112 fixed I-0600: the `/api/projects` side-by-side test failed a close-out on a loaded host because it saw no concurrent calls. The route was not at fault. From I-0600's closing reason:

> The cause was in the tests, not the route: their `connect` went on 30 ms after its proof, whether or not the registry had taken the flai up, so on a loaded host `GET` ran first and asked no project.

So a flaiover test that connects a fake flai waits for the dashboard's own state:

- Its `connect` awaits `connectedWithin(registry().hub(project.key), ms)`, exported by `flaiover/src/lib/server/agent.ts`, which answers false when the time passes. `connect` then rejects with an error that names the project. `projects.test.ts` and `project-events.test.ts` do this.
- A test that calls run side by side holds its answers until all the asks are in, and measures no time. The old one checked that the calls ended within 900 ms.

S-1160 fixed the same fault in `agent.test.ts` (I-0584), and found two limits of that rule.

`connectedWithin` does not fit a test that checks which projects are known, or that connects a flai meant to be refused. From its Decisions (`wip/archive/agents/S-1160.md`):

> that needs `registry.hub`, which makes a project known, and some tests here check which projects are known, or connect a flai that is refused. It listens for the registry's `connected` event or the connection's close instead.

Its `connect` asks `registry.peek`, which makes no project known, and then waits for that event or the close.

A connection's end needs the same care as its start. The fake flai can see its connection close before the dashboard has handled the close. So on a loaded host a hello in a row was refused with 429, and a candidate that had closed was still listed. The file's helpers each wait for the dashboard's side:

- `gone` waits until the hub has let its flai go. A test calls it before it connects the next flai of the same project.
- `sayHello` resolves once the registry no longer counts the connection as unproven.
- `handled` sends a ping and waits for the pong. The socket handles frames in order, so the pong says that everything sent before it was handled, dropped messages among them. This is how a test shows that a message was ignored, without a fixed wait.

Four tests named (I-0584) hold the waits. Three of them make the adoption or the close 300 ms late, and all four fail on the old waits.

D-0491 holds the same rule for Go tests that raced their own setup.

Sources: S-1112 (`wip/archive/agents/S-1112.md`), I-0600 (Remediation), TH-1793, S-1160 (`wip/archive/agents/S-1160.md`, Decisions), I-0584 (Remediation).
