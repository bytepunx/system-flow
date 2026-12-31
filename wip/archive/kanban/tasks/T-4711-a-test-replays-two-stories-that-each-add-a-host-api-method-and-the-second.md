---
id: T-4711
type: task
nature: improvement
title: A test replays two stories that each add a host API method, and the second rebases onto the first with nothing left to settle
status: done
parent: S-1092
owner: alex
created: 2026-12-30T12:44:39Z
updated: 2026-12-30T16:56:08Z
transitions:
  - to: ready
    at: 2026-12-30T16:22:07Z
    by: agent-S-1092
  - to: in-progress
    at: 2026-12-30T16:22:07Z
    by: agent-S-1092
  - to: done
    at: 2026-12-30T16:56:08Z
    by: agent-S-1092
stream: S-1092
tags: [cli, dashboard]
touches: [flai/internal/hostapi/additions_test.go, design/adrs/0422-a-list-that-several-stories-add-to-is-kept-so-that-each-addition-is-a-unit-of.md]
after: [T-4707, T-4708, T-4710]
usage:
  source: log
  seconds: 2041
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 3059
      output: 34776
      cache_read: 4229943
      cache_write: 330677
      cost: 3.9791
---
# T-4711 A test replays two stories that each add a host API method, and the second rebases onto the first with nothing left to settle

## Work

Waits for T-4707, T-4708, and T-4710, and through T-4710 for T-4706 and T-4709: it runs on the files in the shape they leave.

Criterion 1 asks for a test that reproduces the cause. In a temporary git repository, commit the real files that a host API story adds to. Make two branches that each add a method, land the first, and rebase the second onto it with `storygit.Rebase`, the rebase the validating lane runs.

- Take the additions from the recorded stories: `forge.push` of S-1042 against `design.init` of S-1045 (TH-1649), and `main.stash` of S-1046 against each of them. Take the methods out of the copies first, so that the test adds them as the stories did.
- Each branch adds what a story adds: a table in a file of its own, its test rows, a constructor with its example and test case, its expected host action, its line of the dashboard's table, its line of `hostAPIWrites`, and its item in `flai-cli.md`.
- Build the additions from the names and check that each was put where its list wants it, so that the test fails with words when a list changes shape, and not with a merge that proves nothing.
- Include the control: the same additions to the lists in their old shape, as small text the test holds, stop the rebase. It shows that the test sees the conflict I-0551 records.
- Follow `code-quality.md` on git identity, with `gittest`. The test needs real git, so it skips under `-short`, as the others do: it first runs in the validating lane unless it is run by name.

## Done when

- For each pair, the second branch rebases with no path left in conflict, and both additions are in every file.
- The control stops, and names the paths.
- The test also shows the conflict that stays possible, two methods with neighbouring names in the dashboard's table, as a stop that names `agent.ts` alone.
- It skips, saying why, when flaiover is not beside flai in the checkout.
- `flai test --suite integration-changed` passes on the test's path, and its output shows that the test ran.

## Notes
