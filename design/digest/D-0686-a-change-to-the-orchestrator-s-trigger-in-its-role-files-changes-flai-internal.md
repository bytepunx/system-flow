---
id: D-0686
title: A change to the orchestrator's trigger in its role files changes flai/internal/roles/roles_test.go too, since TestShippedOrchestratorNamesItsTriggerEvents checks both shipped orchestrator.md copies against the test's orchestratorTriggers list
kind: decision
sources: [S-0854, T-3646]
topics: [roles, go, code, testing]
paths: [flai/internal/roles/roles_test.go, design/workflows/roles/orchestrator.md, template/root/design/workflows/roles/orchestrator.md]
date: 2026-11-29
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0686 A change to the orchestrator's trigger in its role files changes flai/internal/roles/roles_test.go too, since TestShippedOrchestratorNamesItsTriggerEvents checks both shipped orchestrator.md copies against the test's orchestratorTriggers list

`TestShippedOrchestratorNamesItsTriggerEvents` in `flai/internal/roles/roles_test.go` reads `design/workflows/roles/orchestrator.md` and the template's copy, `template/root/design/workflows/roles/orchestrator.md`. It parses each one and requires its `trigger` to equal `orchestratorTriggers(13, 1)`. That helper, at the top of the same test file, lists every trigger entry in order, and the constant `orchestratorTrigger` beside it holds the same entries as one line. A story that adds, removes, or reorders a trigger in those role files therefore updates the helper and the constant in the same task. That edit goes with the task that changes the files, not the one that adds the event or condition to the vocabulary.

- S-0854, Decisions: "T-3646 also touches flai/internal/roles/roles_test.go: TestShippedOrchestratorNamesItsTriggerEvents reads the shipped orchestrator.md copies against orchestratorTriggers, so the expected trigger list changes with the files, not in T-3642."

S-0854 added `{event: verified, when: passed-in-review}` to the orchestrator's trigger.

Sources: the Decisions of wip/archive/agents/S-0854.md.
