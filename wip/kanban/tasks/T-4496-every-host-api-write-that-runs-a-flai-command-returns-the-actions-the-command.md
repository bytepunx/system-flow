---
id: T-4496
type: task
nature: improvement
title: Every host API write that runs a flai command returns the actions the command emitted in its refusal's data
status: backlog
parent: S-1035
owner: alex
created: 2026-12-23T21:01:54Z
updated: 2026-12-23T21:01:54Z
transitions: []
stream: S-1035
tags: [cli]
touches: [flai/internal/hostapi/writes_describe.go, flai/internal/hostapi/writes_describe_test.go]
after: [T-4405, T-4406]
---
# T-4496 Every host API write that runs a flai command returns the actions the command emitted in its refusal's data

## Work

T-4406 returns the actions `flai accept` emitted for `accept.run`. Do the same for every write method whose `build` runs a flai command and whose exit is mapped to `Refused` (`flai/internal/hostapi/writes_describe.go`), so that `item.move`, `publish.run`, `upgrade.start`, `verify.run`, `story.start`, `kluster.deploy`, and `test.run` return the actions their command emitted. The agent methods follow in S-1056.

## Done when

- [ ] A refused write that runs a command which emitted actions returns them in its refusal's data, and one that emitted none returns its message as before.
- [ ] `writes_describe_test.go` covers both.

## Notes

Added by planner-E-0043 on 2026-12-23 for TH-1582 group 2d. Third layer: it generalises T-4406 and comes after T-4405, which changes the same file. S-1056 reads it.
