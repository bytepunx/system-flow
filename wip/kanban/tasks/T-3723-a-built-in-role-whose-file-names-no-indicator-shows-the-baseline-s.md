---
id: T-3723
type: task
nature: feature
title: A built-in role whose file names no indicator shows the baseline's
status: done
parent: S-0875
owner: alex
created: 2026-12-06T07:29:38Z
updated: 2026-12-06T07:38:58Z
transitions:
  - to: ready
    at: 2026-12-06T07:29:57Z
    by: system-flow
  - to: in-progress
    at: 2026-12-06T07:29:57Z
    by: system-flow
  - to: done
    at: 2026-12-06T07:38:58Z
    by: agent-S-0875
stream: S-0875
tags: []
touches: [flai/internal/hostapi/hostapi.go, design/system/flaiover-dashboard.md, design/workflows/roles/README.md, template/root/design/workflows/roles/README.md, design/system/strategic-agents.md, flai/internal/hostapi/hostapi_test.go]
usage:
  source: log
  seconds: 541
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 22
      output: 145
      cache_read: 3197314
      cache_write: 11421
      cost: 1.2524
---
# T-3723 A built-in role whose file names no indicator shows the baseline's

## Work

`hostapi.ProjectRoles` reads a project's role files and fills each built-in role it lacks with the baseline. A project made from a template before 1.1.60 keeps its own `planner.md`, written before the `indicator` key existed (authstar at 1.1.24, spotter at 1.1.49), so agent.status answers the planner with `indicator: null` and the dashboard draws no dot on what it plans. In this repository, whose `planner.md` names the blue brain, the API answers it.

Give a built-in role whose file names no `indicator` the baseline's, as the next `flai upgrade` would, since it replaces a role file's front matter with the template's, all but `topics`. Test it in `flai/internal/hostapi`, and say so in the design's Agent indicators section and in the roles README, here and in the template.

No `after`: the story's only task.

## Done when

- agent.status gives the planner the baseline's indicator in a project whose `planner.md` names none, and a role the project defines keeps none when its file names none.
- A test in `flai/internal/hostapi` fails without the change.
- `design/system/flaiover-dashboard.md` and both roles READMEs say it.

## Notes
