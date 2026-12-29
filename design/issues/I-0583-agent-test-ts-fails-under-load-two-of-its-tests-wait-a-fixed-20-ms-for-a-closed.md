---
id: I-0583
title: "agent.test.ts fails under load: two of its tests wait a fixed 20 ms for a closed connection to be dropped, and a close-out that does not touch it stops"
class: defect
status: closed
count: 1
cost: 10m
first_reported: 2026-12-29T23:34:29Z
last_reported: 2026-12-29T23:34:29Z
updated: 2026-12-29T23:44:27Z
---

# I-0583 agent.test.ts fails under load: two of its tests wait a fixed 20 ms for a closed connection to be dropped, and a close-out that does not touch it stops

## Description
agent.test.ts fails under load: two of its tests wait a fixed 20 ms for a closed connection to be dropped, and a close-out that does not touch it stops

## Instances

### 2026-12-29T23:34:29Z
Story: S-1080.
S-1080's close-out (job S-1080-20261229T232800Z, commit fc4872c) stopped at the flaiover tier with 2 of 4183 tests failed, both in flaiover/src/lib/server/agent.test.ts. "adopts a candidate as a repository offered for import", whose list assertion after a 20 ms wait did not get only harbour (its line 949), and "closes an unsigned flai with 4403 before the proof, and keeps the refusal against its project", whose connection was refused with 429, the answer to too many connections not yet proven. The load average was about 20 on 24 cores. The same tier passed at 86adc6b fifteen minutes before, and the file passed alone, 56 of 56, three times after. Likely cause, not proven: the hub handles a closed connection later than the 20 ms the tests wait, so the test after can still find it counted. S-1080's own test, which ran 128 flai processes in the same tier, may have added to the load. A fix would wait for the state, such as with vi.waitFor, in place of a fixed time.

## Remediation
Closed 2026-12-29T23:44:27Z: Recorded again as I-0584, not fixed. This issue's title and likely cause are wrong about its second test: "closes an unsigned flai with 4403 before the proof" waits no fixed time, and no test counts another's connections, since each makes its own registry.
