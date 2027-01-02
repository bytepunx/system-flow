---
id: D-0835
title: A fake flai in a flaiover test goes on only once the registry has taken it up, by awaiting connectedWithin and failing with the project's name, since a fixed wait after its proof lets a loaded host run the test first
kind: cause
sources: [S-1112, I-0600, TH-1793]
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

- Its `connect` awaits `connectedWithin(registry().hub(project.key), ms)`, exported by `flaiover/src/lib/server/agent.ts`, which answers false when the time passes. `connect` then rejects with an error that names the project.
- A test that calls run side by side holds its answers until all the asks are in, and measures no time. The old one checked that the calls ended within 900 ms.

`projects.test.ts` and `project-events.test.ts` do this. `agent.test.ts` still has the fixed 30 ms wait. TH-1793 left it out, since some of its tests connect a flai that is meant to be refused, which `connectedWithin` never reports as connected. The story for I-0584 is to take it.

D-0491 holds the same rule for Go tests that raced their own setup.

Sources: S-1112 (`wip/archive/agents/S-1112.md`), I-0600 (Remediation), TH-1793.
