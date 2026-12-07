---
id: S-0879
type: story
nature: improvement
title: Allow operators to create stories from issues in the Issues view
status: done
owner: alex
created: 2026-12-07T23:08:33Z
updated: 2026-12-07T23:21:29Z
transitions:
  - to: ready
    at: 2026-12-07T23:08:34Z
    by: alex
  - to: in-progress
    at: 2026-12-07T23:08:41Z
    by: agent-S-0879
  - to: review
    at: 2026-12-07T23:20:10Z
    by: agent-S-0879
  - to: done
    at: 2026-12-07T23:21:29Z
    by: orchestrator
tags: [dashboard]
touches: [flaiover/src, flaiover/src/lib/issues.ts, flaiover/src/lib/issues.test.ts, flaiover/src/lib/components/IssueStories.svelte, flaiover/src/lib/components/IssueStories.svelte.test.ts, "flaiover/src/routes/docs/[...path]/+page.svelte", flaiover/src/routes/docs/docs.svelte.test.ts, design/components/flaiover/src/lib/components/IssueStories.examples.json, design/system/flaiover-dashboard.md, docs/users/flaiover.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 699
  priced_by: harness
  turns:
    - day: 2026-12-07
      ceremony: 1
      work: 40
  models:
    - model: claude-opus-5-5
      input: 144
      output: 34112
      cache_read: 10152277
      cache_write: 360328
      cost: 5.2668
  strategic:
    - kind: orchestrator
      seconds: 142
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 49
          output: 466
          cache_read: 1447039
          cache_write: 243879
          cost: 0.557
        - model: claude-sonnet-5-5
          input: 4
          output: 40
          cache_read: 14255
          cache_write: 30422
          cost: 0.0371
cost_of_delay:
  inputs:
    time_lost_per_cycle: 2h
    by: alex
    at: 2026-12-07T23:08:33Z
  value: 300
  by: planner-S-0879
  at: 2026-12-07T23:12:14Z
forecast:
  duration: 1h
  delivery: 2026-12-08T00:10:00Z
  basis: "Planner's adjustment of flai forecast's 4m (48 s per size unit, size 4 from 1 folder touch): one new Svelte component with a jsdom test and examples, helpers in issues.ts, the docs page wiring, and two documents; S-0878, a comparable dashboard improvement, took about 30 min."
  by: planner-S-0879
  at: 2026-12-07T23:12:14Z
---
# S-0879 Allow operators to create stories from issues in the Issues view

## Goal

The issues view under Documentation does not currently provide any means for an operator to have stories created to address the issues.

Add the same style interface to the Issues page that already exists in the Review page for a story - allow the operator to select issues to generate stories for and a "Create Story for Selected Issues" button that is only enabled if one or more issues are checked. Please also add a select all/select none style toggle.

## Acceptance criteria
- [x] an operator can select the issues they want to create stories for in the Issues page
- [x] an operator can select all the issues or deselect all issues
- [x] an operator can create stories for selected issues so long as at least one issue is selected for story creation

## Tasks
- T-3733 Issue picker on the Issues page: select issues, select all or none, and create a story for each selected
- T-3734 Document the Issues page's story creation in the dashboard design and the operator guide

## Notes

### Planning

Touches, and where each came from:

- `flaiover/src`: declared by the operator, kept. It is a folder touch: the story may add a file under it that no task names yet, such as a route of its own for the Issues page if the agent moves the picker off the generic docs viewer. Its tasks' file touches narrow it in the story's claim (ADR-0096).
- `flaiover/src/lib/issues.ts`, `flaiover/src/lib/issues.test.ts`: layout. The shared issue helpers (`issueRows`, `issueDocPath`) the review page's Issues section already uses live there, and the picker's pure logic joins them.
- `flaiover/src/lib/components/IssueStories.svelte`, `flaiover/src/lib/components/IssueStories.svelte.test.ts`, `design/components/flaiover/src/lib/components/IssueStories.examples.json`: layout. The review page's checkbox list is inline in `Review.svelte`, so the picker is a new component with its jsdom test and its examples file.
- `flaiover/src/routes/docs/[...path]/+page.svelte`, `flaiover/src/routes/docs/docs.svelte.test.ts`: layout. The rail's Issues entry (`flaiover/src/lib/sitemenu.ts`) opens the generic docs viewer on `design/issues/summary.md`, which mounts the picker.
- `design/system/flaiover-dashboard.md`, `docs/users/flaiover.md`: design. The dashboard design and the operator guide describe the docs route and the Issues entry; documentation changes with behaviour.
- Co-change (`flai touches suggest`) named only flai and host API files (`design/system/flai-cli.md`, `flai/internal/hostapi/writes.go`, and the like). None is predicted: the host write `issue.story` and `POST /api/issues/:id/story` exist already and take one issue a call, so the page loops over the selected issues as the review page does.

Figures:

- Forecast: 1h, delivery 2026-12-08T00:10:00Z, counted from the start at 23:09. `flai forecast` gave 4m, from size 4 with the story's one folder touch; that undercounts a new component, its test and examples, the page wiring, and two documents. S-0878, a comparable dashboard improvement, took about 30 minutes from start to review.
- Cost of delay value: 300 USD a week, as `flai cod` works it out from the operator's input of 2h lost per cycle at 150 USD an hour, one cycle a week. It stands unchanged.

No `after`: the story reads nothing another open story writes.

### Accepted by the orchestrator

- Verified: f09cce17461ce58570f97c6ddbb66bd890d2db57
- At: 2026-12-07T23:21:29Z

Verdict: pass at f09cce17461ce58570f97c6ddbb66bd890d2db57
- 1: flaiover/src/lib/components/IssueStories.svelte, flaiover/src/lib/issues.ts, flaiover/src/routes/docs/[...path]/+page.svelte
- 2: flaiover/src/lib/components/IssueStories.svelte, flaiover/src/lib/issues.ts
- 3: flaiover/src/lib/components/IssueStories.svelte
