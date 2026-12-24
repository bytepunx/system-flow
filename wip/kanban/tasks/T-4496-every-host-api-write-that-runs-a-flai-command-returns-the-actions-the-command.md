---
id: T-4496
type: task
nature: improvement
title: Every host API write that runs a flai command returns the actions the command emitted in its refusal's data
status: done
parent: S-1035
owner: alex
created: 2026-12-23T21:01:54Z
updated: 2026-12-24T17:01:12Z
transitions:
  - to: ready
    at: 2026-12-24T16:32:16Z
    by: agent-S-1035
  - to: in-progress
    at: 2026-12-24T16:32:16Z
    by: agent-S-1035
  - to: done
    at: 2026-12-24T17:01:12Z
    by: agent-S-1035
stream: S-1035
tags: [cli]
touches: [flai/cmd/root.go, flai/cmd/refusal.go, flai/cmd/refusal_test.go, flai/internal/hostapi/writes_outcome.go, flai/internal/hostapi/writes_outcome_test.go, flai/internal/hostapi/writes_methods.go, flai/internal/hostapi/writes_test.go, flai/internal/hostapi/hostapi.go, flai/internal/hostapi/writes_run.go]
usage:
  source: log
  seconds: 1736
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 258
      output: 31846
      cache_read: 6116176
      cache_write: 246356
      cost: 3.2739
---
# T-4496 Every host API write that runs a flai command returns the actions the command emitted in its refusal's data

## Work

The carrier every other task of S-1035 builds on, so it comes first (replanned by agent-S-1035, see the narrative's Decisions).

The command's side, `flai/cmd`:

- `flai/cmd/refusal.go` (new): `withActions(err error, acts ...actions.Action) error`, an error that wraps `err` (same `Error()`, `Unwrap`) and has `Actions() []actions.Action`; and the interface it meets, which `serve.ImageJobError` and the image refusal already meet.
- `flai/cmd/root.go`: when the error a command returns, or one it wraps, has `Actions()` with any, the fatal event `fail` logs carries them as the field `actions`, so `LOG_FORMAT=json` writes them as a JSON array of action objects beside `err`. The message stays as it is.
- A refusal printed as `{"refused": {...}}` carries its actions as the key `actions` inside that object.

The host API's side, `flai/internal/hostapi`:

- `outcome` (`writes_outcome.go`) takes the actions the command emitted, from the fatal event's `actions` and from a refused payload's `actions`, for every non-zero exit, and puts them in the refusal's `data` as `actions`: a rule refusal, a not-found, and a failure get `data` with `actions` too when there are any. With none, the refusal is as before.
- A refusal's actions are served as a thread entry's are (`ServedAction`: `host_action`, `enabled`), by one helper in `writes_outcome.go` that both reads a command's emitted actions and takes the host API's own (`refusalWith(e, host, root, acts...)` or the like), so that T-4403 and T-4495 reuse it. The dispatcher in `writes_methods.go`, `Publisher.Publish`, and `Accepter.Accept` and `Resolve` serve them for the project's root.
- `outcome` keeps the command's standard error, the text of its log events cut to a bounded length (the tail, at most 4000 bytes), on the `Written` it answers, in a field the JSON does not carry, for T-4405's `testResult`, `verifyResult`, and `verifyStored`.

## Done when

- [ ] A refused write that runs a command which emitted actions returns them, served, in its refusal's data, and one that emitted none returns its refusal as before.
- [ ] A command's error with actions writes them in its fatal event under `--json`.
- [ ] `writes_outcome_test.go`, `writes_test.go`, and `refusal_test.go` cover both sides.

## Notes

Added by planner-E-0043 on 2026-12-23 for TH-1582 group 2d. S-1056 reads it.
