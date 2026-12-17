---
id: T-4187
type: task
nature: feature
title: The guides and the design say a formula is run from the Formulas page, the shell list drops it, and I-0494 is closed
status: done
parent: S-0984
owner: alex
created: 2026-12-17T08:33:15Z
updated: 2026-12-17T16:07:19Z
transitions:
  - to: ready
    at: 2026-12-17T16:05:28Z
    by: agent-S-0984
  - to: in-progress
    at: 2026-12-17T16:05:28Z
    by: agent-S-0984
  - to: done
    at: 2026-12-17T16:07:19Z
    by: agent-S-0984
stream: S-0984
tags: [docs]
touches: [docs/users/flaiover.md, docs/users/flai.md, docs/operators/index.md, design/system/strategic-agents.md]
after: [T-4186]
usage:
  source: log
  seconds: 106
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 46
      output: 394
      cache_read: 2293869
      cache_write: 77482
      cost: 0.9614
---
# T-4187 The guides and the design say a formula is run from the Formulas page, the shell list drops it, and I-0494 is closed

## Work

Say what the Formulas page does where the operator and a builder look for it.

- `docs/users/flaiover.md`: a `## Formulas` section beside `## A role's page` and `## Analyzer`, saying what the page lists, how a run takes its inputs, an epic, and "Make it ready", and that a run makes a backlog story with one task per step.
- `docs/operators/index.md`: take the row "Run a formula by hand, with `flai formula run`" out of `## What you still do in a shell`. In `### Writing and running a formula (S-0421)`, say the Formulas page runs one, and add the dashboard to the sentence naming who may run `flai formula run`.
- `docs/users/flai.md`: in `### A story from a formula`, name the Formulas page beside the other starters.
- `design/system/strategic-agents.md`: a row for the dashboard's Formulas page in the table of `### What starts a formula (S-0422)`, naming `formula.run`, that it asks for no host action, and why: the `formula` action is the schedule's consent, and a run by hand needs none in a shell either.
- Close I-0494 in the story's worktree with `flai issue close I-0494 --reason "<what fixed it>"`, naming `formula.list`, `formula.run`, and the Formulas page.

It waits for T-4186, whose page and its labels these documents describe.

## Done when

- The four documents say the above, and no line names a story in backlog or ready (`docs.unstarted-story`).
- I-0494 is closed, and the markdown lint passes on the changed files.

## Notes
