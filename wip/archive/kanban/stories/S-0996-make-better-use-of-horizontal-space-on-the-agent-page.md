---
id: S-0996
type: story
nature: improvement
title: Make better use of horizontal space on the agent page
status: done
owner: alex
created: 2026-12-17T20:51:13Z
updated: 2026-12-17T21:04:28Z
transitions:
  - to: ready
    at: 2026-12-17T20:51:14Z
    by: alex
  - to: in-progress
    at: 2026-12-17T20:51:20Z
    by: agent-S-0996
  - to: review
    at: 2026-12-17T21:02:30Z
    by: agent-S-0996
  - to: done
    at: 2026-12-17T21:04:28Z
    by: orchestrator
tags: [dashboard]
touches: [flaiover/src, flaiover/src/routes/+layout.svelte, flaiover/src/routes/layout.svelte.test.ts, flaiover/src/lib/components/AssistantChat.svelte, flaiover/src/lib/components/AssistantChat.svelte.test.ts, design/system/flaiover-dashboard.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 678
  priced_by: harness
  turns:
    - day: 2026-12-17
      ceremony: 1
      work: 40
  models:
    - model: claude-opus-5-5
      input: 88
      output: 14549
      cache_read: 9251792
      cache_write: 252089
      cost: 4.1584
  strategic:
    - kind: planner
      seconds: 125
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 36
          output: 9366
          cache_read: 1119056
          cache_write: 87733
          cost: 1.1131
    - kind: orchestrator
      seconds: 172
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 38
          output: 396
          cache_read: 1155159
          cache_write: 191188
          cost: 0.4878
        - model: claude-sonnet-5-5
          input: 6
          output: 46
          cache_read: 44231
          cache_write: 32599
          cost: 0.0648
cost_of_delay:
  inputs:
    time_lost_per_cycle: 15m
    by: alex
    at: 2026-12-17T20:51:13Z
forecast:
  duration: 1h
  delivery: 2026-12-17T21:52:00Z
  basis: "Two small Svelte class changes with unit tests and one design section, plus a close-out that took 12 to 27 minutes on the stories accepted today; flai's 3m from size 3 leaves out the close-out."
  by: planner-S-0996
  at: 2026-12-17T20:52:45Z
---
# S-0996 Make better use of horizontal space on the agent page

## Goal

The the Flow/Assistant page does not make good use of available horizontal space. The margins for the page itself are too wide so that the conversation pane doesn't expand as the browser does so much as a lot of empty margin appears. This forces operators to scroll more for long responses making them harder to read.

Additionally - there is too much margin to either side of the text entries in the window itself. Make better use of the empty space, the indentation doesn't need to be that large in order for the operator to differentiate between their entries and the agent's.

## Acceptance criteria
- [x] Reduce the horizontal margin for the page so that the contents make better use of the additional real estate.
- [x] Reduce the "gap" to either side of the text entries in the chat pane so that operators don't have to scroll as far if they have more screen real estate.

## Tasks
- T-4222 The Assistant page takes the whole main area beside the rail, as the board does
- T-4223 The chat's messages use the chat's width, with a small indent to tell the operator's from the assistant's

## Notes

### Planning

Touches:

- `flaiover/src`: declared by the operator, kept as declared. It is a folder touch; the story's claim replaces it with the files its tasks name (ADR-0096), so it holds no more than they do.
- `flaiover/src/routes/+layout.svelte` and `flaiover/src/routes/layout.svelte.test.ts`: layout. `main` caps every page but `/board` at `max-w-6xl` (the `wide` rule), which is the page margin of criterion 1. T-4222 names them.
- `flaiover/src/lib/components/AssistantChat.svelte` and `flaiover/src/lib/components/AssistantChat.svelte.test.ts`: layout. Each message bubble is `max-w-prose`, aligned `items-end` or `items-start`, inside a `p-3` scroll pane, which is the gap of criterion 2. T-4223 names them.
- `design/system/flaiover-dashboard.md`: design. The `/board` row says the layout drops `max-w-6xl` on `/board` only, and The Assistant page (S-0955) describes the chat. Both tasks name it, so T-4223 waits for T-4222.
- `flai touches suggest` listed co-change from the whole of `flaiover/src` only (the dashboard design, the user docs, and host API files). None but the design document bears on two class changes, so none other was added.

Figures:

- Forecast: flai's 3m (49 s per unit times size 3) was raised to 1h. The size counts two criteria and one touch, and leaves out the close-out, which took 12 to 27 minutes on each story accepted today.
- Cost of delay: `flai cod` gives 37.50 USD a week from the operator's 15m lost per cycle. The story was already in progress when it was planned, and a value orders only the backlog and ready, so none was written.
- After: none. The story reads nothing another open story writes.

### Accepted by the orchestrator

- Verified: 023b75b9c158d1fa0708d876b8c1bf96b70285b4
- At: 2026-12-17T21:04:28Z

Verdict: pass
- 1: flaiover/src/routes/+layout.svelte, flaiover/src/routes/layout.svelte.test.ts, design/system/flaiover-dashboard.md
- 2: flaiover/src/lib/components/AssistantChat.svelte, flaiover/src/lib/components/AssistantChat.svelte.test.ts, design/system/flaiover-dashboard.md
