---
id: T-4961
type: task
nature: improvement
title: The six slow tests of serve end as soon as the agents they started have
status: done
parent: S-1240
owner: alex
created: 2027-01-02T09:27:14Z
updated: 2027-01-02T10:21:53Z
transitions:
  - to: ready
    at: 2027-01-02T09:52:59Z
    by: agent-S-1240
  - to: in-progress
    at: 2027-01-02T09:53:00Z
    by: agent-S-1240
  - to: done
    at: 2027-01-02T10:21:53Z
    by: agent-S-1240
stream: S-1240
tags: [cli]
touches: [flai/internal/serve/agents_test.go]
usage:
  source: log
  seconds: 1733
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 2075
      output: 14474
      cache_read: 1596207
      cache_write: 153941
      cost: 1.5731
    - model: claude-sonnet-5-6
      input: 38
      output: 22213
      cache_read: 1426141
      cache_write: 196222
      cost: 0.8554
---
# T-4961 The six slow tests of serve end as soon as the agents they started have

## Work

Criterion 1, and its part of criterion 4. It waits for nothing.

`settle` in `agents_test.go` is the cleanup of the test lab. It waits up to five seconds for each process the journal names as started to leave a file `ended-<pid>`. In these six tests that file never comes, so `settle` gives up. Two of them call it once themselves and once more as their cleanup, which makes 10 s.

Find for each test why the file never comes, and make the lab know it. A test may have made up the run, so that no stub agent started, or have replaced the stub by one that leaves no file, or have stopped it in a way that leaves none. Change the lab or the tests, and nothing of `serve` itself.

Keep what `settle` is for: a second launcher that still records an agent's end must not write into a folder the test has removed (I-0343).

## Done when

- Each of the six takes under 1 s, and no test of the package logs `settle gave up waiting`.
- `TestTheLabSettlesEveryLauncherItMade` passes unchanged.
- A test of the lab shows that `settle` waits for a stub agent that is still running, and that it does not wait for a run the test made up. It shows too that a stub that ended without its file does not hold it until the deadline.
- The package's tests pass ten times in a row with `-short`, and once with `-race`, with no folder that cannot be removed.
- The narrative has the package's time before and after.

## Notes

- Measured on 2026-12-31: the six took about 40 of the 111 to 121 s of `serve`'s short tests. S-1240's Notes name them.
- A test that must wait for a real process waits for that process, and not for a fixed time.
