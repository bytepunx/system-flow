---
id: T-4603
type: task
nature: remediation
title: The CLI design, the workflow, and the user guide say where a waiver is read, and I-0565 is closed
status: done
parent: S-1074
owner: alex
created: 2026-12-28T23:52:47Z
updated: 2026-12-29T08:26:29Z
transitions:
  - to: ready
    at: 2026-12-29T08:22:42Z
    by: agent-S-1074
  - to: in-progress
    at: 2026-12-29T08:22:42Z
    by: agent-S-1074
  - to: done
    at: 2026-12-29T08:26:29Z
    by: agent-S-1074
stream: S-1074
tags: [cli]
touches: [design/system/flai-cli.md, design/system/workflow.md, docs/users/flai.md, design/issues/I-0565-item-get-and-flai-criteria-list-do-not-show-a-story-s-waivers-so-its-agent.md, design/issues/summary.md]
after: [T-4600, T-4601, T-4602]
usage:
  source: log
  seconds: 227
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 35
      output: 609
      cache_read: 326745
      cache_write: 8080
      cost: 0.1423
---
# T-4603 The CLI design, the workflow, and the user guide say where a waiver is read, and I-0565 is closed

## Work

Describe what the other tasks built, in the present tense:

- `design/system/flai-cli.md`: the row of `flai criteria list` says that `--json` gives each criterion's waiver as `waived`, ticked or not. The row of `flai mcp` says that `item_get` gives a story's `waivers`.
- `design/system/workflow.md` § A criterion the operator waives, the item "What the story's agent does": it reads the waivers with `item_get` or `flai criteria list`, and a waived criterion needs no tick from it.
- `docs/users/flai.md`: the `item_get` row of the tools table names `waivers`, and § Waiving a criterion says that `flai criteria list` and `flai show` print a waiver after the criterion is ticked too.

`design/system/work-hierarchy.md` already says that `item_get` gives the waivers, so it stays as it is. S-1070 changes the same section of `workflow.md` and the same paragraph of `docs/users/flai.md`: sync first if it has landed, and keep its words on what a waiver passes.

Then close the issue with `flai issue close I-0565 --reason "<what fixed it>"`, naming S-1074, and commit the issue's file and `design/issues/summary.md`.

It waits for T-4600, T-4601, and T-4602, since it describes what they built and the issue closes only once all three are done.

## Done when

- Each document above says what the code does, and none says that only an unticked criterion shows its waiver.
- `design/issues/summary.md` no longer lists I-0565, and its file has status closed with the reason.
- `flai check --strict` and the markdown lint pass.

## Notes

Drafted by planner-S-1074.
