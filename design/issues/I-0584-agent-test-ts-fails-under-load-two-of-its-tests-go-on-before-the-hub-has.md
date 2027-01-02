---
id: I-0584
title: "agent.test.ts fails under load: two of its tests go on before the hub has handled a closed connection"
class: defect
status: closed
count: 1
cost: 10m
first_reported: 2026-12-29T23:44:23Z
last_reported: 2026-12-29T23:44:23Z
updated: 2027-01-02T12:14:10Z
---

# I-0584 agent.test.ts fails under load: two of its tests go on before the hub has handled a closed connection

## Description
agent.test.ts fails under load: two of its tests go on before the hub has handled a closed connection

## Instances

### 2026-12-29T23:44:23Z
Story: S-1080.
S-1080's close-out (job S-1080-20261229T232800Z, commit fc4872c) stopped at the flaiover tier with 2 of 4183 tests failed, both in flaiover/src/lib/server/agent.test.ts, which S-1080 does not change. "adopts a candidate as a repository offered for import" waits a fixed 20 ms after a connection closes, and its list then did not hold only harbour (its line 949). "closes an unsigned flai with 4403 before the proof, and keeps the refusal against its project" says hello six times in a row, each once its client has seen the last connection close, and one was refused with 429, the answer to four connections not yet proven. The load average was about 20 on 24 cores; the tier passed at 86adc6b before and at 98e8564 after, and the file alone passed three times, 56 of 56. Likely cause, from reading the code and not reproduced: the hub drops a connection, and lowers its count of unproven ones, on its own side's close event (agent.ts, handshake), which under load can come after the client's. A fix would wait for the hub's state: vi.waitFor on the list in the first, and in the second a wait for the count to fall, or a higher maxUnproven.

## Remediation

The file's `connect` also goes on a fixed 30 ms after its proof, whether or not the registry has taken the flai up, the cause of I-0600. S-1112 fixed that wait in `projects.test.ts` and `project-events.test.ts` with `connectedWithin` and left it here, since some of this file's tests connect a flai that is meant to be refused. The story for this issue is to take it.

Story S-1160 remediates this issue, created from it at 2027-01-02T08:59:19Z.
Closed 2027-01-02T12:14:10Z: Fixed by S-1160 in `flaiover/src/lib/server/agent.test.ts`; `agent.ts` was not at fault. The cause: the tests went on once the client had seen a connection close, or after a fixed time, before the dashboard's own side had handled it, so on a loaded host a hello in a row was refused with 429 and a candidate that had closed was still listed. The fix: `connect` resolves once the registry has taken the flai up or its connection has closed, `sayHello` once the registry no longer counts the connection as unproven, and each test that closes a connection, sends a notification, or leaves a request waiting waits for the state it checks. The fixed 30 ms wait of `connect`, which S-1112 left to this issue, is gone too. Four tests named (I-0584) hold it, with adoption or closes made 300 ms late: connect resolves only once the registry has taken the flai up, connect rejects when it never does, sayHello is not refused with 429 in a row, and a candidate that closed leaves the list. Three of them fail for that lateness on the old waits, and the fourth because the old `connect` never rejected.
