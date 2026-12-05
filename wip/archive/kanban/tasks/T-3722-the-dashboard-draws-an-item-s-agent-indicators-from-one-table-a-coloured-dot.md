---
id: T-3722
type: task
nature: improvement
title: "The dashboard draws an item's agent indicators from one table: a coloured dot per indicator with a centred icon, sized in em"
status: done
parent: S-0874
owner: alex
created: 2026-12-05T20:31:29Z
updated: 2026-12-05T21:13:19Z
transitions:
  - to: ready
    at: 2026-12-05T20:31:50Z
    by: agent-S-0874
  - to: in-progress
    at: 2026-12-05T20:58:04Z
    by: agent-S-0874
  - to: done
    at: 2026-12-05T21:11:18Z
    by: agent-S-0874
stream: S-0874
tags: [dashboard]
touches: [flaiover/src/lib/indicators.ts, flaiover/src/lib/indicators.test.ts, flaiover/src/lib/activity.ts, flaiover/src/lib/activity.test.ts, flaiover/src/lib/roles.ts, flaiover/src/lib/server/board.ts, flaiover/src/routes/board/+page.svelte, flaiover/src/lib/components/AgentDot.svelte, flaiover/src/lib/components/AgentDot.svelte.test.ts, flaiover/src/lib/components/BoardCard.svelte, flaiover/src/lib/components/BoardCard.svelte.test.ts, flaiover/src/lib/components/BoardLegend.svelte, flaiover/src/lib/components/BoardLegend.svelte.test.ts, flaiover/src/lib/components/StoryAgent.svelte, flaiover/src/routes/layout.css, flaiover/src/lib/theme.test.ts, design/components/flaiover/src/lib/components/AgentDot.examples.json, design/components/flaiover/src/lib/components/BoardCard.examples.json, design/system/flaiover-dashboard.md, docs/users/flaiover.md, design/tech/icons.md, flaiover/src/lib/components/StoryAgent.svelte.test.ts, design/system/strategic-agents.md]
after: [T-3720, T-3721]
usage:
  source: log
  seconds: 794
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 143
      output: 47909
      cache_read: 12916614
      cache_write: 314587
      cost: 5.4718
---
# T-3722 The dashboard draws an item's agent indicators from one table: a coloured dot per indicator with a centred icon, sized in em

## Work

Replace the one-colour agent dot (S-0104) with indicators drawn from one table, so that a new state, or a role an operator defines, is one entry rather than new markup.

- `$lib/indicators.ts`: an `Indicator` is a key, a label, a hue (`blue`, `green`, `yellow`, `orange`, `red`, `purple`, `grey`, as `flai/internal/roles` names them, T-3720), an icon name from the same vocabulary as T-3720's, mapped to a `@lucide/svelte` icon, and whether it pulses. The built-in entries:

| Key | When | Hue | Icon | Pulses |
|-----|------|-----|------|--------|
| implementing | the story's agent is working | green | pencil | yes |
| closing-out | the card's `closeout` (T-3721), or `rebase.step` `closing out` | green | test-tube | yes |
| collaborating | the agent waits on another story's agent (`waits_on`, `conversations`) | green | conversation | yes |
| asking | the agent waits on the operator (`thread`) | orange | question | no |
| held | a hold, or any other wait (queued for room, blocked, begun elsewhere) | yellow | hourglass | no |
| failed | the agent failed or was stopped | red | cross | no |

  A role's run under way on an item (agent.status's `roles`, each role's `running`, by `item`) shows the role's own `indicator` when its file names one (T-3720): the planner's blue brain on an epic or story it plans. A function gives the list of indicators for an item from its activity, its card's `closeout` and `rebase`, and the roles' runs; implementing gives way to closing-out while the close-out runs, since the agent waits on it.
- The dot component draws each indicator as a round dot in its hue with its icon centred both ways inside it, in the hue's icon colour, sized in `em` so it grows with the text around it and the browser's zoom; large enough that the icon reads at the board card's `text-xs`. It pulses only under `motion-safe`. It keeps `role="img"`, the label as `aria-label` and `title` (the activity line where there is one), and `data-testid`/`data-state` the tests read. Several indicators sit in a row.
- `layout.css` gains a dot and an icon colour per hue for each theme (keep the existing `dot-working`, `dot-waiting`, `dot-failed` names only if something else still uses them), and `theme.test.ts` checks each icon colour against its dot at 3:1 or more, light and dark.
- BoardCard (stories and epics), StoryAgent, and ActivityView use it; the board legend lists the built-in indicators and each role indicator.
- Keep the component's examples (`design/components/.../*.examples.json`) in step with its props. Document the indicators and how a role file adds one in `design/system/flaiover-dashboard.md` and `docs/users/flaiover.md`.

Waits for T-3720 and T-3721: it reads the role indicator and the card's `closeout` they add to flai's answers.

## Done when

- Tests show each built-in indicator for its state, a role's indicator for its run under way, closing-out in place of implementing, the icon centred in a dot sized in em, and the contrast of every hue's icon in both themes.
- `flai test` passes on the changed paths.

## Notes
