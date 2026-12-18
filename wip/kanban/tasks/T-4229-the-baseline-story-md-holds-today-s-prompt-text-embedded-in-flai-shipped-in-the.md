---
id: T-4229
type: task
nature: feature
title: The baseline story.md holds today's prompt text, embedded in flai, shipped in the template, and carried here
status: backlog
parent: S-0998
owner: alex
created: 2026-12-17T21:08:04Z
updated: 2026-12-17T22:25:38Z
transitions: []
stream: S-0998
tags: [cli, template]
touches: [flai/internal/roles/baseline/story.md, flai/internal/roles/baseline.go, flai/internal/roles/baseline_test.go, template/root/design/workflows/roles/story.md, design/workflows/roles/story.md]
after: [T-4228]
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: orchestrator
      seconds: 3
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 2
          output: 20
          cache_read: 70631
          cache_write: 22556
          cost: 0.0339
---
# T-4229 The baseline story.md holds today's prompt text, embedded in flai, shipped in the template, and carried here

## Work

Write `story.md` with today's text: each situation's template from `Prompt`'s branches, and the body from what every start shares (`rules`, `delegation`, and the rest). Put it in `flai/internal/roles/baseline/`, add it to `baselineNames` in `baseline.go`, and copy it to the template and this repository. Extend `TestBaselineIsTheTemplatesRoles` to it. Waits for T-4228, whose parser and check the file must pass.

## Done when

- The three copies are equal, the baseline test covers `story.md`, and `flai check --strict` reports nothing on it.

## Notes

- Planner (planner-S-0998): adding `story` to `baselineNames` puts it in `roles.Baseline`, which the dashboard's role list (`hostapi.ProjectRoles`), the guard's built-in tools (`guard/writes.go`), and `flai check`'s `roles.baseline` and `roles.definition` read as strategic roles. Embed `story.md` with the same `baselineFS`, but read it through its own accessor and keep it out of `baselineNames`; the plan's thread on S-0998 asks to change the Work to say so.
