---
id: T-4186
type: task
nature: feature
title: The dashboard's Formulas page lists the formulas and runs one with the inputs the operator gives
status: done
parent: S-0984
owner: alex
created: 2026-12-17T08:33:08Z
updated: 2026-12-17T16:04:26Z
transitions:
  - to: ready
    at: 2026-12-17T15:52:40Z
    by: agent-S-0984
  - to: in-progress
    at: 2026-12-17T15:52:41Z
    by: agent-S-0984
  - to: done
    at: 2026-12-17T16:04:26Z
    by: agent-S-0984
stream: S-0984
tags: [flaiover, dashboard]
touches: [flaiover/src/routes/api/formulas/+server.ts, flaiover/src/routes/api/formulas/formulas.test.ts, flaiover/src/routes/formulas/+page.svelte, flaiover/src/routes/formulas/formulas.svelte.test.ts, flaiover/src/lib/sitemenu.ts, flaiover/src/lib/sitemenu.test.ts, design/system/flaiover-dashboard.md]
after: [T-4185]
usage:
  source: log
  seconds: 705
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 131
      output: 39047
      cache_read: 10455937
      cache_write: 302506
      cost: 4.6311
---
# T-4186 The dashboard's Formulas page lists the formulas and runs one with the inputs the operator gives

## Work

Add a Formulas page to the dashboard, at `/formulas`, under the Flow group beside Issues in `flaiover/src/lib/sitemenu.ts`. Leave the Workflow placeholder there alone: it is S-0458's.

- `flaiover/src/routes/api/formulas/+server.ts`: `GET` asks `formula.list`; `POST` writes `formula.run` through `repo().write`, as the analyzer's and a role's routes do, with the formula's name, its inputs, an optional epic, and whether to make the story ready. A refusal from flai is shown in flai's words (ADR-0016).
- `flaiover/src/routes/formulas/+page.svelte`: each formula with its title, description, and steps; a form per formula with a field per input, its description, and its default, required inputs marked; an optional epic; a "Make it ready" choice, off by default, saying that flai serve then starts its story's agent; and a Run button. A formula with a finding shows the finding and cannot be run. After a run, link the story it made.
- Keep the form in the page. A component made for it takes its examples file under `design/components/flaiover/src/lib/components/`, which `flai check` reports as `components.examples`.
- Name the page and its route in `design/system/flaiover-dashboard.md`, under `## Views` and the routes bullet of `## Writes (S-0075, ADR-0029)`, so that `design-routes.test.ts` passes.
- Tests: the route asks `formula.list` and writes `formula.run` with what the form gave (a scripted channel, as `roles.test.ts` does); the page lists a formula's inputs, refuses to run one with a finding, and shows flai's refusal; `sitemenu.test.ts` locates `/formulas` under Flow.

It waits for T-4185, whose `formula.list` and `formula.run`, and their place in `REQUIRED_METHODS`, it calls.

## Done when

- The page lists the project's formulas and runs one with its inputs, making its story and tasks.
- `flai test` passes on the changed paths: flaiover-lint, vitest, design-routes, and svelte-check.

## Notes
