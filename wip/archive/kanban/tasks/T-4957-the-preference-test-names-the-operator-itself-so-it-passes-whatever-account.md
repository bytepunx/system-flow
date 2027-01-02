---
id: T-4957
type: task
nature: remediation
title: The preference test names the operator itself, so it passes whatever account runs it
status: done
parent: S-1235
owner: alex
created: 2027-01-02T09:16:24Z
updated: 2027-01-02T09:51:31Z
transitions:
  - to: ready
    at: 2027-01-02T09:42:26Z
    by: agent-S-1235
  - to: in-progress
    at: 2027-01-02T09:42:27Z
    by: agent-S-1235
  - to: done
    at: 2027-01-02T09:51:31Z
    by: agent-S-1235
stream: S-1235
tags: [cli, tests]
touches: [flai/cmd/preference_test.go]
usage:
  source: log
  seconds: 544
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 2
      output: 637
      cache_read: 273561
      cache_write: 10204
      cost: 0.1491
    - model: claude-sonnet-5-6
      input: 20
      output: 7953
      cache_read: 600926
      cache_write: 101588
      cost: 0.3936
---
# T-4957 The preference test names the operator itself, so it passes whatever account runs it

## Work

`TestPreferenceListsAddsAndStrikes` in `flai/cmd/preference_test.go` points its commands at a configuration file that does not exist. flai writes that file on first use, with the operating system account as its `author` (`currentUser` in `flai/internal/config/config.go`). The strike then carries that name, and the test expects `alex`.

Write the configuration file in the test, with an `author` that is neither the project's owner (`alex`) nor a likely account name, such as `sam`. Expect that name in both places: the strike's output, and `Struck[0].By` in the JSON. The test then shows that a strike carries the name the configuration gives.

Leave `TestTheGuidesWayToAddAndStrikeAPreference` as it is. Its configuration names no author, so its strike carries the project's owner, whatever the account. Change no code outside the test: naming the account on first use is what flai is meant to do.

This task waits for none.

## Done when

- The test sets the author itself, and nothing it compares comes from the account that runs it.
- Before the change, the test fails when it runs as an account not named `alex`. After it, the test passes there. `unshare -r` runs a command as `root` on Linux without changing the host; a container does too. If neither is available, say so in the task's notes, and show the same by reading which name the strike takes.
- Both names a strike can carry are covered: the configuration's author by this test, and the project's owner, when the configuration names none, by `TestTheGuidesWayToAddAndStrikeAPreference`. Both pass.
- `flai test flai/cmd/preference_test.go` passes.

## Notes
