---
id: T-4975
type: task
nature: remediation
title: The auto-upgrade waits for the assistant's turns that run in flai serve, and none starts once the host is asked
status: done
parent: S-1148
owner: alex
created: 2027-01-02T10:26:28Z
updated: 2027-01-02T11:47:16Z
transitions:
  - to: ready
    at: 2027-01-02T11:44:42Z
    by: agent-S-1148
  - to: in-progress
    at: 2027-01-02T11:44:43Z
    by: agent-S-1148
  - to: done
    at: 2027-01-02T11:47:15Z
    by: agent-S-1148
stream: S-1148
tags: [cli, go, tests]
touches: [flai/internal/serve/upgrade.go, flai/internal/serve/upgrade_test.go, flai/internal/serve/assistanthost.go, flai/internal/serve/assistanthost_test.go, flai/internal/serve/serve.go, flai/internal/serve/kluster_requests.go, flai/internal/serve/kluster_requests_test.go, flai/internal/serve/verifyjob.go, flai/internal/serve/verifyjob_test.go]
after: [T-4974]
usage:
  source: log
  seconds: 152
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 57
      output: 2272
      cache_read: 339868
      cache_write: 19812
      cost: 0.2721
---
# T-4975 The auto-upgrade waits for the assistant's turns that run in flai serve, and none starts once the host is asked

## Work

- `jobDrain` in `flai/internal/serve/upgrade.go` counts the turns too, apart from the jobs. A turn starts while the upgrade waits, unlike a job, and is counted then as well. It is refused only once the upgrade is being asked for. `hold` answers whether anything runs and, under the same lock, marks the ask as begun when nothing does, so that no turn starts between the count and the ask. The bound of 45 minutes marks it too. `lift` clears it. Keep the release that is asked for where a turn's end can read it: the task on a cut turn's words needs it.
- `assistantHost` in `flai/internal/serve/assistanthost.go` takes the drain. `Send` counts its turn from `begin` until the turn has ended, and answers the refusal T-4974 words, as an `*hostapi.AssistantRefusal`, when the drain takes no turn.
- In `flai/internal/serve/serve.go` the assistant host is made before the drain is: make the drain first and give it to both.
- The two log lines, `flai upgrade waits for a close-out or kluster job` and `flai upgrade stops waiting for close-out and kluster jobs`, name the turns too and carry their number. The tests in `upgrade_test.go` read both lines.

It waits for T-4974, whose ADR says what is counted, when a send is refused, and in which words.

## Done when

- A test replays I-0536: with a turn running through the assistant host, a look that finds a newer release asks the host for nothing. It fails on the code before the fix. The look after the turn has ended asks.
- A test shows that a message sent while the upgrade waits for a job starts its turn, and that the upgrade then waits for both.
- Tests cover the failure cases: a turn that runs past 45 minutes no longer holds the ask; a send made while the host is being asked is refused and writes nothing; after the host refuses the upgrade, a send starts its turn again; and a send that is refused before its turn starts, or a turn that fails to start, leaves nothing counted.
- The tests of the drain for the verify and kluster passes pass with their jobs still held.
- `flai test` passes on the changed paths, `flai test --suite integration-changed` on the changed Go files, and `flai test race`, since the drain is shared between goroutines.

## Notes
