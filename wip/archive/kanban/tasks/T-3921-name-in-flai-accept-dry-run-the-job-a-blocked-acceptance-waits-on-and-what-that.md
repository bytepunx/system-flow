---
id: T-3921
type: task
nature: remediation
title: Name in flai accept --dry-run the job a blocked acceptance waits on and what that job waits on
status: done
parent: S-0923
owner: alex
created: 2026-12-09T18:11:08Z
updated: 2026-12-09T19:56:21Z
transitions:
  - to: ready
    at: 2026-12-09T19:38:54Z
    by: system-flow
  - to: in-progress
    at: 2026-12-09T19:38:55Z
    by: system-flow
  - to: done
    at: 2026-12-09T19:56:21Z
    by: agent-S-0923
stream: S-0923
tags: [close-out, kluster, flai]
touches: [flai/internal/preview/accept.go, flai/internal/preview/accept_test.go, flai/cmd/accept.go, flai/cmd/accept_waiting_test.go]
after: [T-3918, T-3919]
usage:
  source: log
  seconds: 1046
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 510
      output: 21247
      cache_read: 3532024
      cache_write: 202298
      cost: 2.288
---
# T-3921 Name in flai accept --dry-run the job a blocked acceptance waits on and what that job waits on

## Work

Criterion 4. `preview.AcceptWith` in `flai/internal/preview/accept.go` gives a running close-out or state job only as the note `VerifyRunning` (`readLastVerify`, `verifyRunningWhy`). `klusterGate` and `KlusterBlocker` name only the namespace record. Nothing says what the job waits on.

When an acceptance is held by a running job, add to the preview the chain of waits, as far as the records go:

1. The job: its id, its kind (close-out or state), and its head.
2. What it waits on: the waits-on field T-3918 writes, such as the kluster deploy of S-nnnn at a commit, and since when.
3. What that waits on: the kluster job's state that T-3919 writes, such as queued, running, or held for the upgrade to a version.

Print the chain in `flai accept --dry-run`'s text in `flai/cmd/accept.go`, and give it in `--json` and in the `accept` MCP tool's preview, which share the same struct. Keep a waiting job as a note when it is one today, or make it a blocker if it should be one. Say which, and why, in the narrative.

Waits for T-3918 and T-3919, whose records this task reads.

## Done when

- `accept_test.go` covers a preview whose state job waits on a queued deploy held for an upgrade. The chain names the state job, the deploy, the commit, and the upgrade's version.
- `flai/cmd/accept_waiting_test.go` runs `flai accept --dry-run` on such a story and checks the printed chain.
- `flai test` passes on the changed paths.

## Notes

Layer 3.
