---
id: T-4190
type: task
nature: improvement
title: The planner's role file and convention tell it to run --refs on what a story removes or renames
status: done
parent: S-0988
owner: alex
created: 2026-12-17T08:33:46Z
updated: 2026-12-17T11:32:02Z
transitions:
  - to: ready
    at: 2026-12-17T11:11:38Z
    by: agent-S-0988
  - to: in-progress
    at: 2026-12-17T11:11:38Z
    by: agent-S-0988
  - to: done
    at: 2026-12-17T11:32:02Z
    by: agent-S-0988
stream: S-0988
tags: [flai, planning, template]
touches: [design/workflows/roles/planner.md, template/root/design/workflows/roles/planner.md, flai/internal/roles/baseline/planner.md, flai/internal/roles/start_test.go, design/conventions/strategic-agents.md, template/root/design/conventions/strategic-agents.md, template/CHANGELOG.md]
after: [T-4189]
usage:
  source: log
  seconds: 1224
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 43
      output: 227
      cache_read: 1405053
      cache_write: 151724
      cost: 0.6306
---
# T-4190 The planner's role file and convention tell it to run --refs on what a story removes or renames

## Work

Say in the planner's guidance what the cause in I-0469 lacked: for a story that removes or renames a key, field, flag, command, type, or function, run `flai touches suggest <S-nnnn> --refs <name>` on each name, keep every file it lists among the story's touches and its tasks', or say under `### Planning` why one is left out, and size the forecast from those touches rather than from the idea that removing is quicker than writing.

- The role file: the start prompt's sentence that names `flai touches suggest` (front matter `start`) and step 3 of the body, in `design/workflows/roles/planner.md`, `template/root/design/workflows/roles/planner.md`, and `flai/internal/roles/baseline/planner.md`. Keep the last two byte-equal, as `TestBaselineIsTheTemplatesRoles` requires, and the project's copy the same above its marker.
- `flai/internal/roles/start_test.go`: pin the new sentence in the start prompt and the body, as the planner's other sentences are pinned.
- The convention's "As the planner" bullet on enriching a story, in `design/conventions/strategic-agents.md` and `template/root/design/conventions/strategic-agents.md`, above the marker, the two the same.
- `template/CHANGELOG.md`: a line under the top `## Unreleased` saying the planner's role file and convention now name `--refs`.

It waits for T-4189, so the words name the flag as it was built.

## Done when

- `flai test` on the seven files passes, `TestBaselineIsTheTemplatesRoles` and the start prompt tests included.
- `flai role definition planner` (or the start prompt rendered for a story) shows the new sentence, checked by hand.
- `flai check --strict` reports nothing on the role files.

## Notes
