---
id: I-0600
title: The /api/projects side-by-side test (S-0186) fails a close-out when the host is loaded, seeing no concurrent calls
class: efficiency
status: closed
count: 1
cost: 20m
first_reported: 2026-12-30T11:38:58Z
last_reported: 2026-12-30T11:38:58Z
updated: 2026-12-30T16:44:27Z
---

# I-0600 The /api/projects side-by-side test (S-0186) fails a close-out when the host is loaded, seeing no concurrent calls

## Description
The /api/projects side-by-side test (S-0186) fails a close-out when the host is loaded, seeing no concurrent calls

## Instances

### 2026-12-30T11:38:58Z
Story: S-1053.
S-1053's close-out at bf7daa1 stopped at the flaiover tier. The one failure was src/routes/api/projects/projects.test.ts, "serves calls made at once side by side, not one after another (S-0186)": expected mostAtOnce 0 to be greater than or equal to 9 at line 216. S-1053 changes no file that test reads. It ran while other stories' agents and close-outs loaded the host, and the next close-out ran the whole tier again.

## Remediation

Story S-1112 remediates this issue, created from it at 2026-12-30T15:05:32Z.
Closed 2026-12-30T16:44:27Z: The cause was in the tests, not the route: their `connect` went on 30 ms after its proof, whether or not the registry had taken the flai up, so on a loaded host `GET` ran first and asked no project. In `flaiover/src/routes/api/projects/projects.test.ts` and `flaiover/src/lib/server/project-events.test.ts`, `connect` now waits until the registry has taken the flai up (`connectedWithin`) and rejects, naming the project, when that does not come. The side-by-side test holds its answers until all nine asks are in and measures no time. In both files, "connect resolves only once the registry has taken the flai up, however late (I-0600)" and "connect rejects, naming the project, when the registry never takes the flai up (I-0600)" hold it. `agent.test.ts` has a wait like it, left to I-0584.
