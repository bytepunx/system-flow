---
id: T-4955
type: task
nature: remediation
title: The HostPanel tests pass while the Go tests load the machine, and I-0557 is closed saying what fixed it
status: done
parent: S-1146
owner: alex
created: 2027-01-02T09:04:31Z
updated: 2027-01-02T09:16:48Z
transitions:
  - to: ready
    at: 2027-01-02T09:12:43Z
    by: agent-S-1146
  - to: in-progress
    at: 2027-01-02T09:12:43Z
    by: agent-S-1146
  - to: done
    at: 2027-01-02T09:16:48Z
    by: agent-S-1146
stream: S-1146
tags: [flaiover, tests]
touches: [design/issues/I-0557-hostpanel-svelte-test-ts-s-upgrade-reconnect-test-fails-at-random-under-load.md, design/issues/summary.md]
after: [T-4954]
usage:
  source: log
  seconds: 245
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 4
      output: 559
      cache_read: 582721
      cache_write: 8319
      cost: 0.1943
---
# T-4955 The HostPanel tests pass while the Go tests load the machine, and I-0557 is closed saying what fixed it

## Work

Both of I-0557's failures came in a close-out, and in the first the integration tier was running beside the tests. Show that the fix holds under that load, then close the issue.

It waits for T-4954, whose fix it runs under load and whose commit the issue's closing reason names.

- Work in the story's worktree. Start `scripts/integration.sh`, which runs the Go tests. While it runs, run the file at least five times with `scripts/flaiover-unit.sh run src/lib/components/HostPanel.svelte.test.ts`.
- If a run fails, go back to T-4954's work before you close the issue.
- A Go test that fails in the load does not hold this story. Record one that main has too with `flai issue new` or `flai issue bump`.
- Close the issue with `flai issue close I-0557 --reason "<what fixed it>" --commit`, with the trailer `git.md` asks for. Never edit `summary.md` by hand: flai writes it.

## Done when

- The narrative records the runs under load: the commit, how many, and that each passed.
- I-0557 is closed. Its reason says that the tests now wait for what they assert, that the give-up is seconds away, and which test reproduces the failure.
- `flai check --strict` is clean for the story.

## Notes
