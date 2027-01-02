---
id: T-4963
type: task
nature: improvement
title: The tests of guard judge their command lines in half the time, with every verdict the same
status: done
parent: S-1240
owner: alex
created: 2027-01-02T09:27:29Z
updated: 2027-01-02T10:22:23Z
transitions:
  - to: ready
    at: 2027-01-02T09:53:03Z
    by: agent-S-1240
  - to: in-progress
    at: 2027-01-02T09:53:04Z
    by: agent-S-1240
  - to: done
    at: 2027-01-02T10:22:23Z
    by: agent-S-1240
stream: S-1240
tags: [cli]
touches: [flai/internal/guard/roles.go, flai/internal/guard/roles_test.go]
usage:
  source: log
  seconds: 1759
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 3221
      output: 22475
      cache_read: 2478597
      cache_write: 239040
      cost: 2.4428
---
# T-4963 The tests of guard judge their command lines in half the time, with every verdict the same

## Work

Criterion 3, and its part of criterion 4. It waits for nothing.

`guard` took 84 and 116 s for 240 tests that judge command lines. The time is work and not waiting. `TestTheAssistantNeverForcesPrunesOrDiscardsInAClone` in `update_test.go` alone took 12 s: it judges some 60 lines, each in several wrappers and under two sets of permissions.

Take a processor profile first, of the whole package and of that test, with `go test -short -cpuprofile`. Then choose by what it shows:

- **Work `Decide` does again for each line** that is the same each time, such as building a table or a pattern, or reading the same text once per wrapper. Do it once. This makes the guard quicker for every agent's tool call too.
- **Tests that can run side by side.** Five use `t.Parallel()` today. The `go-test` tier runs on two threads, so this halves the time at best.
- **Repeated combinations.** A test may judge each line in every wrapper, where one line in every wrapper and every line in one cover the same rules. Change this last, and only where the narrative says which rule each case left out was covering, and by which case it still is.

The profile decides which files change. Widen the touches with `flai touches` when it names others.

## Done when

- The narrative has the package's time before and after, from two runs each in one session on one host, and what the profile showed.
- The time after is at most half, or a thread on S-1240 asks the operator whether what was reached is enough.
- No verdict, reason, or `Needs` that a test checks has changed. Where code of the guard changed, a run of the old and the new guard over every command line in the tests gives the same verdicts, and the narrative says how it was compared.
- Anything kept between two calls is safe when two goroutines judge at once, which a test under `-race` shows, and holds nothing of one call's project, role, or permissions.
- The tests of `./internal/guard` pass with `-short`, without it, and with `-race`.

## Notes

- The guard is what keeps an agent to what the operator allows. When a speed-up needs a rule to be judged differently, leave it out.
- 28 of the 170 stories measured changed `guard`, so a second saved here counts in about one story in six.
