---
id: T-4689
type: task
nature: improvement
title: Decide in an ADR which tiers a close-out runs again after a new commit on the story's branch, and which it reuses
status: done
parent: S-1089
owner: agent
created: 2026-12-30T07:51:22Z
updated: 2026-12-30T08:17:07Z
transitions:
  - to: ready
    at: 2026-12-30T08:14:15Z
    by: agent-S-1089
  - to: in-progress
    at: 2026-12-30T08:14:15Z
    by: agent-S-1089
  - to: done
    at: 2026-12-30T08:17:07Z
    by: agent-S-1089
stream: S-1089
tags: [cli]
touches: [design/adrs/README.md]
usage:
  source: log
  seconds: 172
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 195
      output: 3150
      cache_read: 622969
      cache_write: 20259
      cost: 0.3505
    - model: claude-sonnet-5-6
      input: 70
      output: 61407
      cache_read: 3255754
      cache_write: 509139
      cost: 2.2126
---
# T-4689 Decide in an ADR which tiers a close-out runs again after a new commit on the story's branch, and which it reuses

## Work

It waits for nothing, and the tasks after it read what it decides. Write it with `flai adr new`, refining ADR-0156 and ADR-0342, and ADR-0312 §7 where it changes the gate on a suite. The ADR's own file is the story's `design/adrs` touch.

Record these:

- **When the rule applies.** The branch's head descends from the commit the suite's entry was recorded at, the base commit is the same, both runs had a clean worktree, and the tiers are declared as they were. In every other case ADR-0156 and ADR-0342 decide as they do today.
- **What runs again.** Each tier whose `paths` match a path changed between the two commits, a deletion and both names of a rename among them. A tier that matches runs again even when its placeholders come to nothing for those paths.
- **A covered tier that the new commits select while its cover is not.** Follow the operator's answer on the story's plan thread. The plan assumes that the covered tier runs itself and the cover is reused. ADR-0342 §5 runs the cover again across a rebase, and stays so: say why the two cases differ.
- **The gate on the tiers.** Today a suite's `fingerprint` also hashes its tiers' filled commands. One more Markdown file in the `markdown` tier's `{files}` changes it, and would send back the whole `static` suite. The new rule needs the declared tiers to be the same, and judges each tier by its paths.
- **A changed declaration.** When a tier's definition in `system-flow.yaml` changed, the whole suite runs again, as today.
- **The packages of a tier that runs again.** `go-test` runs for the packages of the branch's whole change, as the story's Notes call the simple and safe reading.
- **Where the rule does not apply.** A run in a state whose `runs` flai serve starts, such as the validating lane, and a run with `--as-acceptance`.

Say what it gives up: a test that reads a file outside its tier's `paths` is not run again when that file changes. The lane's whole `integration` suite is what catches it.

Weigh these alternatives and record why not:

- Running `go-test` only for the packages changed since the report.
- Judging the branch's change path by path across a rebase too. ADR-0156 rejected a form of it, and the story leaves a rebase as it is.

## Done when

- An accepted ADR answers each point above, and `design/adrs/README.md` lists it
- It says which sentences of ADR-0156 §2, ADR-0342 §6, and ADR-0312 §7 it refines
- `flai check --strict` and the markdown lint pass

## Notes
