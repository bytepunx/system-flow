---
id: T-3763
type: task
nature: improvement
title: The orchestrator marks for the operator alone a recommendation whose act only the operator performs, in its role file, its convention, and the template
status: done
parent: S-0893
owner: alex
created: 2026-12-08T08:57:37Z
updated: 2026-12-08T11:18:10Z
transitions:
  - to: ready
    at: 2026-12-08T11:08:11Z
    by: agent-S-0893
  - to: in-progress
    at: 2026-12-08T11:08:11Z
    by: agent-S-0893
  - to: done
    at: 2026-12-08T11:18:10Z
    by: agent-S-0893
stream: S-0893
tags: [flai, orchestration, template]
touches: [design/workflows/roles/orchestrator.md, template/root/design/workflows/roles/orchestrator.md, flai/internal/roles/baseline/orchestrator.md, design/conventions/strategic-agents.md, template/root/design/conventions/strategic-agents.md, flai/internal/harness/harness_test.go, template/CHANGELOG.md]
usage:
  source: log
  seconds: 599
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 20
      output: 4848
      cache_read: 1281764
      cache_write: 54584
      cost: 0.6926
---
# T-3763 The orchestrator marks for the operator alone a recommendation whose act only the operator performs, in its role file, its convention, and the template

## Work

This task widens the orchestrator's own mark. It waits for T-3761, whose ADR gives the rule's words. It runs beside T-3762, since the two share no file.

The rule today, in the role file's prompt and its numbered item 11, and in `design/conventions/strategic-agents.md` § As the orchestrator: give `thread_reply` `operator_only: true` with a recommendation about money or a change to the host. Add the third case from the ADR: a recommendation whose act the operator must carry out, which neither the orchestrator nor the asking agent will make once it is confirmed. Give the ADR's examples, such as a setting in `system-flow.yaml` that is the operator's, a settings page, or anything outside the repository. Say that a recommendation in which the orchestrator writes that it changes nothing itself, and asks the operator to act, is one of these.

Edit, in step:

- `design/workflows/roles/orchestrator.md`, then copy it to `template/root/design/workflows/roles/orchestrator.md` and `flai/internal/roles/baseline/orchestrator.md`. `flai/internal/roles/baseline_test.go` fails when the two differ.
- `design/conventions/strategic-agents.md`, below the marker or in the baseline as the template carries it, and `template/root/design/conventions/strategic-agents.md`.
- `flai/internal/harness/harness_test.go`: the wants in `TestTheOrchestratorsPromptMarksARecommendationForTheOperatorAlone` and the orchestrator definition test that quotes the rule.
- `template/CHANGELOG.md` under `## Unreleased`.

Leave `flai/internal/metrics/testdata` alone unless a test needs it.

## Done when

- The orchestrator's generated prompt and definition carry the widened rule, and the harness tests assert it.
- `flai/internal/roles` and `flai/internal/harness` tests pass, and `flai test` passes on the changed paths.

## Notes
