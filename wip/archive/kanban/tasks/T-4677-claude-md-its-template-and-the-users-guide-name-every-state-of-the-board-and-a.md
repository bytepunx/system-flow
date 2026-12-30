---
id: T-4677
type: task
nature: remediation
title: CLAUDE.md, its template, and the users guide name every state of the board, and a test holds them to it
status: done
parent: S-1088
owner: alex
created: 2026-12-30T06:24:07Z
updated: 2026-12-30T07:28:21Z
transitions:
  - to: ready
    at: 2026-12-30T07:25:08Z
    by: agent-S-1088
  - to: in-progress
    at: 2026-12-30T07:25:09Z
    by: agent-S-1088
  - to: done
    at: 2026-12-30T07:28:21Z
    by: agent-S-1088
stream: S-1088
tags: [conventions, template]
touches: [CLAUDE.md, template/root/CLAUDE.md.tmpl, docs/users/index.md, flai/internal/workflow/docs_test.go]
usage:
  source: log
  seconds: 192
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 369
      output: 4514
      cache_read: 1066103
      cache_write: 44978
      cost: 0.6648
    - model: claude-sonnet-5-6
      input: 88
      output: 53038
      cache_read: 4636280
      cache_write: 512756
      cost: 2.2761
---
# T-4677 CLAUDE.md, its template, and the users guide name every state of the board, and a test holds them to it

## Work

Waits for nothing.

- Write the test first, in a new `flai/internal/workflow/docs_test.go`. It parses `design/workflows/board.md` of this repository and of `template/root` with `Parse`, and looks for each state's name, in backticks, in the `## Work items` section of the `CLAUDE.md` beside it. For the template that is `CLAUDE.md.tmpl`. Run it on the unchanged files to see it fail on `validate`.
- In `CLAUDE.md` and `template/root/CLAUDE.md.tmpl`, change the sentence under `## Work items`. Items move through the states of the project's board, `design/workflows/board.md`: `backlog`, `ready`, `in-progress`, `review`, `validate`, `done`, or `cancelled`. Say that `validate` is the validating lane, which epics and stories pass and tasks do not. Point to the board file as the authority, since `flai upgrade` never writes a project's own (ADR-0307), so a project may lack the lane. The template's copy writes the path with `{{ .layout.design }}`.
- In `docs/users/index.md`, give the same states in the sentence that lists them. It lacks `validate` and `cancelled`.
- Leave `design/system/work-hierarchy.md` § States as it is: it says it lists the baseline workflow, which has no lane.

## Done when

- Both `CLAUDE.md` files and `docs/users/index.md` name every state of the board, `validate` among them.
- The test passes on the changed files, and failed on the old ones naming the file and the state it missed.
- The test covers the failure cases: a state left out of a section is reported, and a file with no `## Work items` section fails rather than passes.
- `flai test` passes on the changed paths.

## Notes
