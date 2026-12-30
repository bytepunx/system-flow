---
id: T-4770
type: task
nature: improvement
title: The design and the tooling convention name the source-size tier, and I-0598 is closed with what fixed it
status: backlog
parent: S-1106
owner: alex
created: 2026-12-30T15:20:54Z
updated: 2026-12-30T15:20:54Z
transitions: []
stream: S-1106
tags: [docs]
touches: [design/system/flai-cli.md, design/system/devex.md, design/system/project-manifest.md, design/system/workflow.md, design/conventions/tooling.md, design/issues/I-0598-the-close-out-runs-testnosourcefileisover2000lines-only-when-the-branch-changes.md, design/issues/summary.md]
after: [T-4769]
---
# T-4770 The design and the tooling convention name the source-size tier, and I-0598 is closed with what fixed it

## Work

Waits for T-4769: this describes the tier as it landed there, and the issue closes only once the tier is in place.

Say in each place what the `source-size` tier runs and which files select it:

- `design/system/flai-cli.md`, the paragraph on the 2,000-line limit: which tier runs the guard, and that it runs for any Go file that is not a test.
- `design/system/devex.md`, the test tiers row, beside `settings-index`, with the time measured for it.
- `design/system/project-manifest.md`, the table of this repository's suites: `source-size` under `static`.
- `design/system/workflow.md`, "What a close-out's Go tests run (S-0722)": the tier beside `settings-index`.
- `design/conventions/tooling.md`, the `flai test` item under Project additions, below the marker: the tier and what selects it.

Then close the issue with `flai issue close I-0598 --reason`, naming the tier. flai writes the issue file and `design/issues/summary.md`.

## Done when

- [ ] Each of the five documents names the tier and what selects it, with `updated` bumped, and says it as the manifest has it
- [ ] The time given for the tier was measured, not estimated
- [ ] I-0598 is closed with a reason that names the fix, and `design/issues/summary.md` no longer lists it as open
- [ ] `flai check --strict` and the markdown lint pass on the changed files

## Notes
