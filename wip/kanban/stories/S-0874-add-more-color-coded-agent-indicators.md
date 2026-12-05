---
id: S-0874
type: story
nature: improvement
title: Add more color coded agent indicators
status: in-progress
owner: alex
created: 2026-12-05T20:28:34Z
updated: 2026-12-05T20:31:29Z
transitions:
  - to: ready
    at: 2026-12-05T20:28:36Z
    by: alex
  - to: in-progress
    at: 2026-12-05T20:28:43Z
    by: agent-S-0874
tags: [dashboard, cli]
touches: [flaiover/src, flai/cmd]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
cost_of_delay:
  inputs:
    penalty_per_week: 5
    by: alex
    at: 2026-12-05T20:28:34Z
---
# S-0874 Add more color coded agent indicators

## Goal

Make it easier for the operator to know an epic/story/task's status using the indicator dots and high-contrast svg icons within them:

1. Actively being planned (epics and stories) - dot color: blue, icon: brain
1. Active implementation - dot color: green, icon: pencil, pen, or writing
1. Waiting due to a hold - dot color: yellow, icon: hour glass or watch face
1. Waiting on operator input - dot color: orange, icon: question mark
1. Collaborating with other agents - dot color: green, icon: conversation
1. Running the close-out - dot color: green, icon: test tube

Make sure that the implementation is general purpose so that different statuses added in the future to indicate that state of the card in relation to the agentic workflow can be represented with a growing number of colored, pulsing dots, and svg icons with appropriate contrast. This is likely to grow over time and to also allow an operator creating their own workflow with their own custom agents to extend this display system.

## Acceptance criteria
- [ ] Ensure the dots are large enough that the icons within are legible/distinguishable
- [ ] The dot must encompass the entire icon and the icon must be centered vertically and horizontally
- [ ] Tie the size of the icon to a heading so that if the user increases the magnification in their browser, the dot and icon grow with the text.
- [ ] The implementation should be an extensible way of visualizing the agents and their current activity such that an operator defining their own workflows and agents can extend and customize this for their projects.

## Tasks
- T-3720 A role file may name its indicator, a hue and an icon, which agent.status gives its role and the planner's names blue and brain
- T-3721 board.get gives a story's card its running close-out job and the tier it runs
- T-3722 The dashboard draws an item's agent indicators from one table: a coloured dot per indicator with a centred icon, sized in em

## Notes
