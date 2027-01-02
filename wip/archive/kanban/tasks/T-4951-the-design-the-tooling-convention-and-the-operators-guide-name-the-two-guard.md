---
id: T-4951
type: task
nature: remediation
title: The design, the tooling convention, and the operators guide name the two guard tiers, and I-0555 is closed with what fixed it
status: done
parent: S-1144
owner: alex
created: 2027-01-01T15:24:58Z
updated: 2027-01-02T01:07:06Z
transitions:
  - to: ready
    at: 2027-01-01T16:52:33Z
    by: agent-S-1144
  - to: in-progress
    at: 2027-01-02T01:02:25Z
    by: agent-S-1144
  - to: done
    at: 2027-01-02T01:07:06Z
    by: agent-S-1144
stream: S-1144
tags: [docs]
touches: [design/system/devex.md, design/system/project-manifest.md, design/system/workflow.md, design/system/flaiover-dashboard.md, design/conventions/tooling.md, design/workflows/board.md, docs/operators/index.md, design/issues/I-0555-the-operator-text-guards-do-not-run-when-only-a-page-a-refusal-s-source-or-the.md, design/issues/summary.md]
after: [T-4950]
usage:
  source: log
  seconds: 281
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 256
      output: 4789
      cache_read: 717539
      cache_write: 57377
      cost: 0.699
---
# T-4951 The design, the tooling convention, and the operators guide name the two guard tiers, and I-0555 is closed with what fixed it

## Work

Waits for T-4950: this describes the tiers as they landed there, and the issue closes only once they are in place.

Say in each place what `operator-text` and `no-host-commands` run and which files select them:

- `design/system/workflow.md`, "What a close-out's Go tests run (S-0722)": `operator-text` is a third exception to ADR-0411 § 2, beside `settings-index` and `source-size`, and why. Name it in the table of the close-out's Go tests too, and name both tiers in the table of what a new commit runs again, in the row for a design document or a guide.
- `design/system/project-manifest.md`, the table of this repository's suites: both under `behavior`.
- `design/system/devex.md`, the test tiers row: both, with the time measured for each.
- `design/system/flaiover-dashboard.md`, "The guard (S-1047)": the tier that runs each test, and when.
- `design/conventions/tooling.md`, the `flai test` item under Project additions, below the marker, which also lists what the `flaiover` tier covers.
- `design/workflows/board.md`, the row for the close-out, which lists the Go tests it runs by name.
- `docs/operators/index.md`, the paragraph on what a story's close-out runs, which counts the small tiers, and the paragraph above the shell list, which names the two tests.

Then close the issue with `flai issue close I-0555 --reason`, naming the two tiers. flai writes the issue file and `design/issues/summary.md`. S-1139's branch adds a second instance to the same issue file: a sync that brings it in keeps both.

## Done when

- [ ] Each of the seven documents names the tiers it concerns and what selects them, with `updated` bumped, and says it as the manifest has it
- [ ] `design/system/workflow.md` says `operator-text` is a third exception to ADR-0411 § 2, and why
- [ ] The time given for each tier was measured, not estimated
- [ ] I-0555 is closed with a reason that names the fix, and `design/issues/summary.md` no longer lists it as open
- [ ] `flai check --strict` and the markdown lint pass on the changed files, and both new tiers pass after the change to `docs/operators/index.md`

## Notes
