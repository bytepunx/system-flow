---
id: T-4690
type: task
nature: improvement
title: flai verify runs again the tiers the branch's new commits select, and reuses the rest, when the head descends from the last report's commit
status: done
parent: S-1089
owner: agent
created: 2026-12-30T07:51:34Z
updated: 2026-12-30T08:22:14Z
transitions:
  - to: ready
    at: 2026-12-30T08:21:15Z
    by: agent-S-1089
  - to: in-progress
    at: 2026-12-30T08:21:15Z
    by: agent-S-1089
  - to: done
    at: 2026-12-30T08:22:14Z
    by: agent-S-1089
stream: S-1089
tags: [cli]
touches: [flai/internal/verify/story.go, flai/internal/verify/newcommits.go, flai/internal/verify/newcommits_test.go, flai/internal/verify/record.go, flai/internal/verifyrecord/record.go, flai/internal/verifyrecord/record_test.go]
after: [T-4689]
usage:
  source: log
  seconds: 59
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 151
      output: 2286
      cache_read: 403906
      cache_write: 14850
      cost: 0.2459
---
# T-4690 flai verify runs again the tiers the branch's new commits select, and reuses the rest, when the head descends from the last report's commit

## Work

It waits for the ADR, whose rule it builds. The place is `storyRun.gate` in `flai/internal/verify/story.go`, which today answers a suite as not reusable when the patch id differs.

- Add the case the ADR names: the suite entry's commit is an ancestor of the head, the base commit is the same, and the entry and this run are both clean. List the paths changed between the two commits with `BetweenPaths`. Judge each suite against its own entry's commit, since a run that stopped early leaves an older entry in place.
- Record on each suite of the verify record a hash of the project's tiers as declared, apart from the `fingerprint`, and gate the new case on it. An entry without the hash, from an older flai, reuses nothing in this case.
- Compare a tier with its own entry, not the suite's list of tiers: a commit that selects a tier for the first time runs that tier and leaves the others reusable.
- Put a note on each tier run again, naming the branch's new commits and the first of the paths that select it. Put one on the first reused tier, naming the commit it passed at.
- Keep today's gates for every other case, and put the new code in a file of its own.

`TestVerifyRunsEveryTierWhenTheLastRunIsNotTheSame` has a case "a new head", which must still run everything when the head does not descend from the reported commit.

Give the tests a fake git where they can, as `TestVerifyAcrossARebaseReusesWhatMainsNewPathsDoNotSelect` does: the close-out's `go-test` skips tests that need real git.

## Done when

- Tests show a tier the new paths select run again, and every other passed or reused tier reused with the time of the run that ran it
- A test of three commits shows a tier reused at the second and the third keep its first run's time, and run again at the third when the paths since the second select it
- A new Markdown file on the branch sends back `markdown` alone, not its suite
- Tests cover the cases that reuse nothing by this rule:
  - a head that does not descend from the reported commit, after an amend and after a rebase
  - another base commit
  - uncommitted changes in either run
  - a changed tier declaration, and an entry without its hash
  - a git command that fails
- Tests show a tier that failed, was not reached, or was queued run again, and `--fresh` reuse nothing
- A test shows the steps before the tiers run in every round
- A deleted file, and a renamed one by either name, sends back the tiers whose `paths` match it

## Notes
