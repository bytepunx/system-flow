---
id: S-0874
type: story
nature: improvement
title: Add more color coded agent indicators
status: done
owner: alex
created: 2026-12-05T20:28:34Z
updated: 2026-12-05T21:42:43Z
transitions:
  - to: ready
    at: 2026-12-05T20:28:36Z
    by: alex
  - to: in-progress
    at: 2026-12-05T20:28:43Z
    by: agent-S-0874
  - to: review
    at: 2026-12-05T21:41:18Z
    by: agent-S-0874
  - to: done
    at: 2026-12-05T21:42:43Z
    by: orchestrator
tags: [dashboard, cli]
touches: [flaiover/src, flai/cmd, flai/internal/roles/roles.go, flai/internal/roles/roles_test.go, flai/internal/roles/baseline/planner.md, flai/internal/serve/agents_state.go, flai/internal/serve/agents_state_test.go, flai/internal/hostapi/hostapi.go, flai/internal/hostapi/board_rebase.go, flai/internal/hostapi/board_rebase_test.go, flai/internal/workitem/boardview.go, design/workflows/roles/planner.md, template/root/design/workflows/roles/planner.md, design/workflows/roles/README.md, template/root/design/workflows/roles/README.md, design/system/strategic-agents.md, design/system/flaiover-dashboard.md, docs/users/flaiover.md, design/components/flaiover/src/lib/components/AgentDot.examples.json, design/components/flaiover/src/lib/components/BoardCard.examples.json, flai/internal/hostapi/contract_test.go, flai/internal/serve/agents_test.go, design/tech/icons.md, design/adrs/0340-a-role-file-may-name-an-indicator-a-hue-and-an-icon-from-vocabularies-flai.md, design/adrs/README.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 4366
  priced_by: harness
  turns:
    - day: 2026-12-05
      ceremony: 2
      work: 80
  models:
    - model: claude-opus-5-5
      input: 426
      output: 142805
      cache_read: 38501571
      cache_write: 937714
      cost: 16.3102
  strategic:
    - kind: planner
      seconds: 39
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 8
          output: 1641
          cache_read: 357925
          cache_write: 9849
          cost: 0.1832
    - kind: orchestrator
      seconds: 100
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 30
          output: 285
          cache_read: 1004087
          cache_write: 126638
          cost: 0.3708
        - model: claude-sonnet-5-5
          input: 6
          output: 37
          cache_read: 48375
          cache_write: 41110
          cost: 0.0742
cost_of_delay:
  inputs:
    penalty_per_week: 5
    by: alex
    at: 2026-12-05T20:28:34Z
  value: 5
  by: planner-S-0874
  at: 2026-12-05T20:32:48Z
forecast:
  duration: 3h
  delivery: 2026-12-05T23:30:00Z
  basis: "Three tasks in two layers across flai (role file key, role state, card close-out field) and flaiover (indicator table, dot component, tokens, contrast tests, docs), plus a close-out with integration and smoke; flai's 5m counted only the two declared folders."
  by: planner-S-0874
  at: 2026-12-05T20:32:48Z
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
- [x] Ensure the dots are large enough that the icons within are legible/distinguishable
- [x] The dot must encompass the entire icon and the icon must be centered vertically and horizontally
- [x] Tie the size of the icon to a heading so that if the user increases the magnification in their browser, the dot and icon grow with the text.
- [x] The implementation should be an extensible way of visualizing the agents and their current activity such that an operator defining their own workflows and agents can extend and customize this for their projects.

## Tasks
- T-3720 A role file may name its indicator, a hue and an icon, which agent.status gives its role and the planner's names blue and brain
- T-3721 board.get gives a story's card its running close-out job and the tier it runs
- T-3722 The dashboard draws an item's agent indicators from one table: a coloured dot per indicator with a centred icon, sized in em

## Notes

### Planning

Touches, by source:

- Declared: `flaiover/src` and `flai/cmd`, the operator's, kept. `flaiover/src` stays a folder touch because the story adds files there that no task could name before it started (`$lib/indicators.ts` and its test, a new `AgentDot.svelte.test.ts`); in the story's claim flai replaces it with the files its tasks name (ADR-0096). `flai/cmd` is kept as declared; no task names a file under it, since agent.status and board.get are answered from `flai/internal/hostapi`.
- Layout, and the tasks the story's agent wrote: the role file's new `indicator` key in `flai/internal/roles/roles.go` and its test; the planner's three byte-copied role files (`design/workflows/roles/planner.md`, `template/root/design/workflows/roles/planner.md`, `flai/internal/roles/baseline/planner.md`); the role state in `flai/internal/serve/agents_state.go` and `flai/internal/hostapi/hostapi.go` (T-3720); the card's `closeout` in `flai/internal/workitem/boardview.go` and `flai/internal/hostapi/board_rebase.go` (T-3721).
- Design and docs: `design/system/strategic-agents.md` and the roles README in both copies, where role file keys are documented; `design/system/flaiover-dashboard.md` § Writes and `docs/users/flaiover.md` § Board, which describe the dot today; the `AgentDot` and `BoardCard` examples under `design/components/`.
- Co-change: `flai touches suggest` ranks the CLI reference and `design/system/flai-cli.md` highest, from the history of `flai/cmd`. None is added, since no command changes.
- Added to T-3722 by the planner: `flaiover/src/lib/server/board.ts`, which types the card's `rebase` and passes it through today and must pass `closeout` too; and `flaiover/src/routes/board/+page.svelte`, which hands each card its activity and must hand it the roles' runs.

Figures:

- Forecast: flai gave 5m from size 6 (4 criteria, 2 touches), counting the two declared folders only. Adjusted to 3h: three tasks across Go (a role file key with validation, the role state, a card field read from close-out jobs) and Svelte (an indicator table, a dot component, per-hue colour tokens with contrast tests in two themes, a legend, docs), and a close-out that runs the integration and smoke tiers because the story changes `flai/`.
- Cost of delay: 5 USD a week, from the operator's `penalty_per_week` of 5 with no revenue or time lost. `flai cod` gives the same, and it stands.

### Accepted by the orchestrator

- Verified: f69cf4b542eb5815aa53bc364efa92deef1adfe5
- At: 2026-12-05T21:42:43Z

Verdict: pass — every criterion met at f69cf4b; close-out passed every suite (static, behavior, integration, smoke) at that commit.
- 1: flaiover/src/lib/components/AgentDot.svelte, flaiover/src/routes/layout.css, flaiover/src/lib/theme.test.ts, flaiover/src/lib/indicators.ts, flaiover/src/lib/components/AgentDot.svelte.test.ts, flaiover/src/lib/indicators.test.ts
- 2: flaiover/src/lib/components/AgentDot.svelte, flaiover/src/lib/components/BoardCard.svelte, flaiover/src/lib/components/StoryAgent.svelte, flaiover/src/lib/components/BoardLegend.svelte, flaiover/src/lib/components/AgentDot.svelte.test.ts
- 3: flaiover/src/lib/components/AgentDot.svelte, flaiover/src/lib/components/BoardCard.svelte, flaiover/src/lib/components/BoardLegend.svelte
- 4: flai/internal/roles/roles.go, flai/internal/roles/roles_test.go, flai/internal/serve/agents_state.go, flai/internal/hostapi/hostapi.go, flai/internal/hostapi/board_rebase.go, flai/internal/workitem/boardview.go, flaiover/src/lib/indicators.ts, flaiover/src/lib/roles.ts, flaiover/src/lib/server/board.ts, flaiover/src/routes/board/+page.svelte, design/adrs/0340-a-role-file-may-name-an-indicator-a-hue-and-an-icon-from-vocabularies-flai.md, design/workflows/roles/README.md, design/workflows/roles/planner.md, design/system/strategic-agents.md, docs/users/flaiover.md
