---
id: T-4748
type: task
nature: remediation
title: I-0571 is closed with what fixed it
status: backlog
parent: S-1100
owner: alex
created: 2026-12-30T13:29:22Z
updated: 2026-12-30T13:29:22Z
transitions: []
stream: S-1100
tags: [cli]
touches: [design/issues/I-0571-confirming-the-orchestrator-s-allow-recommendation-on-a-permission-thread.md, design/issues/summary.md]
after: [T-4746]
---
# T-4748 I-0571 is closed with what fixed it

## Work

Waits for T-4746, whose test shows that the cause is gone.

- Close the issue with `flai issue close I-0571 --reason`, naming the fix, the ADR, the test that reproduces TH-1687, and D-0828, the digest entry that tells agents a confirmed `allow` refuses the write (the orchestrator's second point on TH-1778). The entry's other half, on I-0597, still holds.
- Leave I-0597 open: a bare `Resolved.` entry read as a refusal is another cause in the same function, unless the operator adds it to this story on the plan's thread.

## Done when

- I-0571 is closed with that reason, and `design/issues/summary.md` no longer lists it as open.
- `flai check --strict` passes.

## Notes
