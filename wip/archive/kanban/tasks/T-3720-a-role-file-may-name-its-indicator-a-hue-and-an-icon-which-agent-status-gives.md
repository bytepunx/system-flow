---
id: T-3720
type: task
nature: improvement
title: A role file may name its indicator, a hue and an icon, which agent.status gives its role and the planner's names blue and brain
status: done
parent: S-0874
owner: alex
created: 2026-12-05T20:31:09Z
updated: 2026-12-05T20:57:42Z
transitions:
  - to: ready
    at: 2026-12-05T20:31:48Z
    by: agent-S-0874
  - to: in-progress
    at: 2026-12-05T20:31:49Z
    by: agent-S-0874
  - to: done
    at: 2026-12-05T20:46:10Z
    by: agent-S-0874
stream: S-0874
tags: [cli]
touches: [flai/internal/roles/roles.go, flai/internal/roles/roles_test.go, flai/internal/roles/baseline/planner.md, flai/internal/serve/agents_state.go, flai/internal/serve/agents_state_test.go, flai/internal/serve/agents_test.go, flai/internal/hostapi/hostapi.go, flai/internal/hostapi/contract_test.go, flai/cmd/serve_actions_test.go, flaiover/src/lib/roles.ts, design/workflows/roles/planner.md, template/root/design/workflows/roles/planner.md, design/system/strategic-agents.md, design/workflows/roles/README.md, template/root/design/workflows/roles/README.md, flaiover/src/lib/roles.test.ts, "flaiover/src/routes/api/roles/[name]/roles.test.ts"]
usage:
  source: log
  seconds: 861
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 49
      output: 16269
      cache_read: 4386326
      cache_write: 106830
      cost: 1.8582
---
# T-3720 A role file may name its indicator, a hue and an icon, which agent.status gives its role and the planner's names blue and brain

## Work

A role file's front matter gains an optional block `indicator`, how the dashboard shows a run of the role under way on an item: `hue`, one of `blue`, `green`, `yellow`, `orange`, `red`, `purple`, `grey`; `icon`, one of a fixed vocabulary of names (`brain`, `pencil`, `hourglass`, `question`, `conversation`, `test-tube`, `cross`, `search`, `eye`, `wrench`, `shield`, `sparkles`, `bot`, `book`, `merge`, `rocket`, `bug`, `checklist`); and `label`, the words a screen reader and a tooltip give, such as `planning`.

- `roles.Role` carries it (`Indicator *Indicator`, json `indicator,omitempty`), and `roles.Validate` reports a hue or icon outside the vocabulary, or an empty label, as a finding with the file's line, as it reports its other keys. The two vocabularies are exported (`roles.IndicatorHues`, `roles.IndicatorIcons`) so the docs and the dashboard name the same lists.
- agent.status's role state (`serve.RoleState` in `flai/internal/serve/agents_state.go`, and its typed copy in `flai/internal/hostapi/hostapi.go`) gives each role its `indicator` when its file names one.
- The planner's role file names `indicator: {hue: blue, icon: brain, label: planning}` in all three copies: `design/workflows/roles/planner.md`, `template/root/design/workflows/roles/planner.md`, and the embedded `flai/internal/roles/baseline/planner.md`, which stay byte copies.
- Document the key where the role file's keys are documented (`design/system/strategic-agents.md`, and the roles folder's README if it lists keys).

## Done when

- A role file with a valid `indicator` parses and its role state carries it; one with an unknown hue or icon, or no label, is a `flai check` finding naming the file and line; tests show both.
- The planner's three role files name the blue brain and stay byte copies (the baseline test passes).
- `flai test` passes on the changed paths.

## Notes
