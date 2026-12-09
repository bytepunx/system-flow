---
id: T-3905
type: task
nature: feature
title: Record in an ADR how the card, the Deployments page, and the review page learn that a story's deploy or checks run is running
status: done
parent: S-0921
owner: alex
created: 2026-12-09T17:21:32Z
updated: 2026-12-09T17:55:16Z
transitions:
  - to: ready
    at: 2026-12-09T17:47:53Z
    by: agent-S-0921
  - to: in-progress
    at: 2026-12-09T17:47:54Z
    by: agent-S-0921
  - to: done
    at: 2026-12-09T17:55:16Z
    by: agent-S-0921
stream: S-0921
tags: [adr, dashboard]
touches: [design/adrs/README.md, design/adrs/0357-a-story-s-card-names-its-running-deploy-and-checks-run-flai-serve-tells-the.md]
usage:
  source: log
  seconds: 442
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 289
      output: 26115
      cache_read: 4495423
      cache_write: 144355
      cost: 2.2961
---
# T-3905 Record in an ADR how the card, the Deployments page, and the review page learn that a story's deploy or checks run is running

## Work

Write the decision the later tasks build, with `flai adr new`, before any code. It waits for nothing.

- `board.get`'s story card gains a field for the story's running kluster job and its running checks run, filled per card as `cardCloseOut` fills `closeout` (`flai/internal/hostapi/board_rebase.go`): the kind (`deploy` or `checks`), the job or run id, its step, and when it started. A card with neither has no field.
- `flai serve` sends a channel notification when a story's kluster job or checks run starts and when it ends, as `tellResolve` sends `resolve` (`flai/internal/serve/autoresolve.go`), and flaiover relays it on the live-events socket, so the board, the Deployments page, and the review page read again without polling.
- Two built-in indicators join the table in `flaiover/src/lib/indicators.ts`: `deploying`, blue, icon `helm` (`@lucide/svelte`'s ship wheel, never the Helm logo), pulsing; and `checking`, blue, icon `checklist`, pulsing. `helm` joins flai's icon vocabulary (`IndicatorIcons`), which [ADR-0340](../../../design/adrs/0340-a-role-file-may-name-an-indicator-a-hue-and-an-icon-from-vocabularies-flai.md) defines, so a role file may name it too.
- The Deployments page and the review page show each deploy and checks run as running, passed, or failed, with its output in a collapsible pane that follows the log live while it runs, through `log.read` ([ADR-0300](../../../design/adrs/0300-the-dashboard-reads-a-log-flai-wrote-through-log-read-confined-to-the-project-s.md)) and `LogFeed`.

Say why a notification and not polling: the kluster records and the checks state live under `.flai-cache`, which the watcher does not watch, so nothing reaches the dashboard today until a reload.

## Done when

- The ADR is accepted and listed in `design/adrs/README.md`, and names the card field, the notification and its steps, the two indicators, and the live pane.

## Notes

The ADR's own file cannot be named before `flai adr new` numbers it; `flai task done` widens the touches with it.
