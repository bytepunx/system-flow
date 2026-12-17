---
id: T-4191
type: task
nature: improvement
title: The strategic agents design, the CLI design, and the users' guide describe flai touches suggest --refs
status: done
parent: S-0988
owner: alex
created: 2026-12-17T08:33:51Z
updated: 2026-12-17T11:40:11Z
transitions:
  - to: ready
    at: 2026-12-17T11:11:39Z
    by: agent-S-0988
  - to: in-progress
    at: 2026-12-17T11:11:39Z
    by: agent-S-0988
  - to: done
    at: 2026-12-17T11:40:11Z
    by: agent-S-0988
stream: S-0988
tags: [flai, planning, docs]
touches: [design/system/strategic-agents.md, design/system/flai-cli.md, docs/users/flai.md]
after: [T-4189]
usage:
  source: log
  seconds: 1712
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 17
      output: 3136
      cache_read: 1912644
      cache_write: 33843
      cost: 0.6789
---
# T-4191 The strategic agents design, the CLI design, and the users' guide describe flai touches suggest --refs

## Work

Describe the flag T-4189 built, in the present tense and with no forward reference:

- `design/system/strategic-agents.md`, § The planner › Enriching a story (S-0210): add `--refs` to the command table's `touches suggest` row and its code (`storygit.FilesNaming`, or the name T-4188 gave), and a subsection after § Touches from co-change, such as "Touches from references (S-0988)", saying what `--refs` lists, what it leaves out, why co-change misses a removal's callers (I-0469, S-0945), and that the planner runs it on each name a story removes or renames. Add a line to § What the planner writes saying the same.
- `design/system/flai-cli.md`: the `flai touches suggest` row.
- `docs/users/flai.md`: an example beside the two `flai touches suggest` examples and a sentence after the paragraph that explains them.

It waits for T-4189, whose flag, output, and JSON it describes.

## Done when

- `flai test` on the three files passes (the markdown lint).
- `flai check --strict` reports nothing on them, `docs.unstarted-story` included.

## Notes
