---
id: T-4693
type: task
nature: improvement
title: The workflow and CLI design, the users' guides, and the close-out script's comments say what a close-out after a fix runs
status: done
parent: S-1089
owner: agent
created: 2026-12-30T07:51:40Z
updated: 2026-12-30T08:34:05Z
transitions:
  - to: ready
    at: 2026-12-30T08:33:51Z
    by: agent-S-1089
  - to: in-progress
    at: 2026-12-30T08:33:52Z
    by: agent-S-1089
  - to: done
    at: 2026-12-30T08:34:05Z
    by: agent-S-1089
stream: S-1089
tags: [cli]
touches: [design/system/workflow.md, design/system/flai-cli.md, design/system/project-manifest.md, docs/users/flai.md, docs/users/flaiover.md, scripts/close-out.sh]
after: [T-4692]
usage:
  source: log
  seconds: 13
  estimated: true
  priced_by: estimate
  models: []
---
# T-4693 The workflow and CLI design, the users' guides, and the close-out script's comments say what a close-out after a fix runs

## Work

It waits for the command, whose behavior and words it describes. Write each change as a section, paragraph, or list item of its own: S-1090 changes some of these documents too.

- `design/system/workflow.md`: a new part under "What the move and the close-out read" on what a close-out after a fix runs, linked to the ADR. Correct "The record" there, which gives the gates of a suite's reuse.
- `design/system/flai-cli.md`: the `flai verify` row, the close-out script's row, which says the run after a commit is full, and the new field of `suite_runs`.
- `docs/users/flai.md`, "Verify a story before review": a part on resuming after a new commit, with an example of the output. Correct the two sentences that say a branch with a commit added reuses nothing and that the run after a close-out's own commit is full.
- `docs/users/flaiover.md`, "Verification": it says a reused tier passed at the same commit and main branch.
- `design/system/project-manifest.md`: `covers` says that a covered tier does not run while its cover is selected. Name the exception.
- `scripts/close-out.sh`: the comments on what a second run runs. The template's copy says nothing that stops being true, so it stays.

## Done when

- Each document above says what a close-out after a fix runs, and none says that a new commit makes the run full
- They name the cases that still run everything: a rebase with a changed branch, uncommitted changes, a changed tier declaration, and `--fresh`
- `scripts/close-out.sh` changes in its comments alone, and ShellCheck passes
- `flai check --strict` and the markdown lint pass

## Notes
