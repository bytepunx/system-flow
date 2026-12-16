---
id: S-0970
type: story
nature: improvement
title: The Assistant agent should be able to act on the behalf of the operator. If it is unsure, it can ask for permission and permissions for common actions should be added to its settings
status: done
owner: alex
created: 2026-12-16T01:46:06Z
updated: 2026-12-16T03:08:57Z
transitions:
  - to: ready
    at: 2026-12-16T01:46:09Z
    by: alex
  - to: in-progress
    at: 2026-12-16T01:46:17Z
    by: agent-S-0970
  - to: review
    at: 2026-12-16T03:06:05Z
    by: system-flow
  - to: done
    at: 2026-12-16T03:08:57Z
    by: orchestrator
tags: [dashboard, cli]
touches: [flaiover/src, flai/cmd, design/workflows/roles/assistant.md, flai/internal/guard/assist.go, flai/internal/guard/assist_test.go, flai/internal/guard/call.go, flai/internal/guard/guard.go, flai/internal/guard/guard_refusals.go, flai/internal/guard/guard_rules.go, flai/internal/guard/roles.go, flai/internal/guard/roles_test.go, flai/internal/manifest/manifest_roles.go, flai/internal/manifest/manifest_test.go, flai/internal/manifest/settings.go, flai/internal/manifest/settings_test.go, flai/internal/roles/baseline/assistant.md, flai/internal/roles/baseline_test.go, flai/internal/roles/conditions.go, flai/internal/roles/roles.go, flai/internal/roles/roles_test.go, template/root/design/workflows/roles/assistant.md, flai/internal/assistant/assistant.go, flai/internal/assistant/assistant_test.go, flai/internal/assistant/store.go, flai/internal/harness/harness.go, flai/internal/harness/harness_test.go, flai/internal/hostapi/assistant.go, flai/internal/hostapi/assistant_test.go, flai/internal/serve/agents_start.go, flai/internal/serve/assistant.go, flai/internal/serve/assistant_test.go, flai/internal/serve/assistanthost.go, flai/internal/serve/assistanthost_test.go, design/adrs/0380-the-operator-s-assistant-acts-for-the-operator-through-flai-each-action-that.md, design/adrs/README.md, design/system/flai-cli.md, design/system/flaiover-dashboard.md, design/system/kluster.md, design/system/project-manifest.md, design/system/strategic-agents.md, design/workflows/roles/README.md, docs/operators/settings.md, docs/users/flai-reference.md, docs/users/flai.md, docs/users/flaiover.md, template/CHANGELOG.md, template/root/design/workflows/roles/README.md, design/issues/I-0477-strategic-agents-md-still-says-the-dashboard-has-no-host-method-or-page-for-the.md, design/issues/summary.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 4798
  priced_by: harness
  turns:
    - day: 2026-12-16
      test_runs: 9
      work: 56
  models:
    - model: claude-opus-5-5
      input: 37410
      output: 120295
      cache_read: 14458308
      cache_write: 982934
      cost: 13.3088
  strategic:
    - kind: orchestrator
      seconds: 207
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 20
          output: 189
          cache_read: 750197
          cache_write: 146383
          cost: 0.3188
        - model: claude-sonnet-5-5
          input: 28
          output: 157
          cache_read: 786311
          cache_write: 84713
          cost: 0.735
---
# S-0970 The Assistant agent should be able to act on the behalf of the operator. If it is unsure, it can ask for permission and permissions for common actions should be added to its settings

## Goal

The Assistant is meant to take actions on behalf of the operator when prompted to or when a task it is asked to complete require them. Common actions (like working with the kluster/deployments) should be options in settings that the operator can opt-in to always allowing to avoid constant questions.

## Acceptance criteria
- [x] The agent acts on behalf of the operator
- [x] The agent has options for settings that allow it to work against the kluster, work on deployments, and run bash scripts

## Tasks
- T-4107 Give the assistant's role permissions of its own, for the kluster, deployments, scripts, and planning, and hold it to them in flai guard
- T-4108 Let the operator allow the assistant a permission for one message, from flai assistant send and the host API
- T-4109 Show the assistant's permissions on its Settings tab, and offer those that are off beside the message box
- T-4110 Record the decision and document what the assistant may do for the operator and how it is allowed

## Notes

### Accepted by the orchestrator

- Verified: d0053e1c01cc46e0b611cbec12800af35b4aac5f
- At: 2026-12-16T03:08:57Z

Verdict: both criteria are met at d0053e1c01cc46e0b611cbec12800af35b4aac5f; the verifier read the diff and the passing close-out, and found no defect that stops either.

- 1: design/workflows/roles/assistant.md, flai/internal/roles/baseline/assistant.md, flai/internal/guard/assist.go, flai/internal/guard/roles.go, flai/cmd/assistant.go, flai/internal/serve/assistant.go, flaiover/src/lib/components/AssistantChat.svelte
- 2: flai/internal/manifest/manifest_roles.go, flai/internal/manifest/settings.go, flai/internal/roles/conditions.go, flai/internal/guard/guard_rules.go, flai/internal/guard/guard_refusals.go, flaiover/src/lib/components/AssistantSettings.svelte
