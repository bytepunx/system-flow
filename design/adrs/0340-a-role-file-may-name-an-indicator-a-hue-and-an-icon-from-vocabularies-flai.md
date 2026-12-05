---
id: ADR-0340
title: "A role file may name an indicator, a hue and an icon from vocabularies flai checks, which the dashboard draws as a dot on each item a run of the role is under way on, beside the built-in indicators of a story's agent"
status: accepted
date: 2026-12-05
supersedes: []
superseded_by: []
refines: [ADR-0207]
---

# ADR-0340 A role file may name an indicator, a hue and an icon from vocabularies flai checks, which the dashboard draws as a dot on each item a run of the role is under way on, beside the built-in indicators of a story's agent

## Context

The board showed a story's agent as one dot in three colours: green at work, yellow waiting, red failed (S-0104). The operator asked for more states, each a coloured dot with an icon inside: planning, implementing, held, waiting on the operator, collaborating with other agents, and running the close-out. They also asked that an operator who defines their own workflow and agents can extend the display (S-0874). A role a project defines is a markdown file under `design/workflows/roles` ([ADR-0207](0207-a-strategic-role-is-a-markdown-file-under-design-workflows-roles-whose-front.md)). Its runs are kept per item, and agent.status reports them. The dashboard runs in a container from a released image, so an operator can extend it only through data.

## Decision

A role file's front matter may name an `indicator`, which the dashboard draws on each item a run of the role is under way on, beside the built-in indicators of a story's agent.

- The indicator has three keys:
  - `hue` is one of `blue`, `green`, `yellow`, `orange`, `red`, `purple`, `grey` (`roles.IndicatorHues`).
  - `icon` is one of a fixed list of names (`roles.IndicatorIcons`), which the dashboard maps to `@lucide/svelte` icons.
  - `label` is the words a tooltip and a screen reader give.
- `flai check` reports a hue or an icon outside its list, or an empty label, at the file's line.
- agent.status gives each role its `indicator`, null when its file names none.
- The dashboard draws every indicator from one table in `flaiover/src/lib/indicators.ts`. Each is a round dot in its hue, with its icon centred inside it, sized in `em` so it grows with the text and the zoom.
  - The built-in entries show the story's agent: implementing, closing out, collaborating, asking, held, and failed.
  - A role's run under way on an item adds its role's indicator to that item.
  - The planner's role file names the blue brain.
- board.get gives a story's card `closeout` while the story's own close-out job runs, so that the card can show closing out.

## Consequences

- An operator adds an indicator for their own agent by writing its role file. The dashboard needs no change.
- A new built-in state is one entry in the table.
- The two lists are fixed. A new hue or icon needs flai, the dashboard, and the contrast test changed together, and a dashboard older than flai draws an unknown one as the grey bot.
- `theme.test.ts` checks each hue's icon colour against its dot at 3:1 or more in both themes.

## Alternatives considered

- **Any lucide icon by name, and any colour.** It needs the whole icon library in the bundle, or a lookup at run time, and its contrast cannot be checked ahead of time. Rejected.
- **The indicators in the workflow file rather than the role files.** A state is not an agent. The roles are what an operator defines to add agents, and their runs are what is under way on an item. Rejected.
- **Built-in indicators only.** It does not meet the story's extensibility criterion. Rejected.
