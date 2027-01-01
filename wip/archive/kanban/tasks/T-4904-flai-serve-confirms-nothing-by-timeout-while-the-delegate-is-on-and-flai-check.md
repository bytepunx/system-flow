---
id: T-4904
type: task
nature: feature
title: flai serve confirms nothing by timeout while the delegate is on, and flai check advises when confirm_after is set beside it
status: done
parent: S-1138
owner: alex
created: 2027-01-01T02:19:34Z
updated: 2027-01-01T14:01:21Z
transitions:
  - to: ready
    at: 2027-01-01T13:51:25Z
    by: agent-S-1138
  - to: in-progress
    at: 2027-01-01T13:51:25Z
    by: agent-S-1138
  - to: done
    at: 2027-01-01T14:01:21Z
    by: agent-S-1138
stream: S-1138
tags: [cli]
touches: [flai/internal/serve/confirm.go, flai/internal/serve/confirm_test.go, flai/internal/check/hostchecks.go, flai/internal/check/hostchecks_test.go, flai/cmd/check.go, flai/internal/manifest/settings.go, design/system/project-manifest.md, docs/operators/settings.md, docs/users/flai-reference.md]
after: [T-4902]
usage:
  source: log
  seconds: 596
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 2834
      output: 19233
      cache_read: 1922870
      cache_write: 108397
      cost: 1.5568
---
# T-4904 flai serve confirms nothing by timeout while the delegate is on, and flai check advises when confirm_after is set beside it

## Work

Stop the timeout while somebody reads the threads, as ADR-0433 section 8 says. It waits for T-4902, whose credentials mark the timeout passes over, and which regenerates the same two lists of commands and flags.

**The timeout.** `confirmer` in `confirm.go` looks only while the `orchestrate` host action is on. Have it read the `delegate` host action at each look too, and do nothing while that is on, whatever `confirm_after` says. Turned off again, the timeout works as before from the next look, and a recommendation that waited long enough meanwhile is then due. A thread with the credentials mark is passed over in either case, with no warning each minute.

**The advice.** `flai check` gives an advisory warning on the `orchestration` block of `system-flow.yaml` when `confirm_after` is set and the `delegate` host action is on for the project. It says that nothing is confirmed by timeout while the delegate is on, and that removing the key clears it. Only the host's configuration says whether the action is on, so the advice belongs with the others in `hostchecks.go`:

- With no host configuration, as in CI, there is no finding.
- `--strict` passes over it.
- A check scoped to a story leaves it out, unless the story changes `system-flow.yaml`. This project sets `confirm_after: 48h`, so every close-out would otherwise record it in an issue once the operator turns the delegate on.

Drop `check_roles.go` from the touches if nothing in it changes.

**The words.** Say in the setting's description, which the settings page shows, that it does nothing while the delegate is on. Say the same in the manifest's design and in the operators' index of settings. Add the finding to `flai check`'s help, where it lists what it reads from the host, and regenerate the reference.

## Done when

- Tests find no confirmation with the delegate on, for a `confirm_after` long past and for `0`, and one on the first look after it is turned off.
- The tests of the timeout that are there today pass unchanged with the delegate off.
- Tests find no confirmation on a thread with the credentials mark, with the delegate on and off.
- Tests find the advice with both set, and none with either alone, with a `confirm_after` of `0` or of a value that is no duration, with no host configuration, and with one that does not parse. They find it left out of a check scoped to a story, and kept when the story changes `system-flow.yaml`.
- `flai check --strict` exits as before with the advice present.
- `flai test` passes on the paths, the settings index among them, and `flai test race` passes, since the look runs in a loop.

## Notes
