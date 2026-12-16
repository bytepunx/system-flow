---
id: T-4107
type: task
nature: feature
title: Give the assistant's role permissions of its own, for the kluster, deployments, scripts, and planning, and hold it to them in flai guard
status: done
parent: S-0970
owner: alex
created: 2026-12-16T01:51:05Z
updated: 2026-12-16T02:19:01Z
transitions:
  - to: ready
    at: 2026-12-16T01:51:33Z
    by: system-flow
  - to: in-progress
    at: 2026-12-16T01:51:33Z
    by: system-flow
  - to: done
    at: 2026-12-16T02:19:01Z
    by: agent-S-0970
stream: S-0970
tags: []
touches: [flai/internal/manifest/manifest_roles.go, flai/internal/manifest/settings.go, flai/internal/manifest/settings_test.go, flai/internal/manifest/manifest_test.go, flai/internal/roles/conditions.go, flai/internal/roles/roles.go, flai/internal/roles/roles_test.go, flai/internal/roles/baseline/assistant.md, template/root/design/workflows/roles/assistant.md, design/workflows/roles/assistant.md, flai/internal/guard/guard.go, flai/internal/guard/guard_rules.go, flai/internal/guard/guard_refusals.go, flai/internal/guard/roles.go, flai/internal/guard/call.go, flai/internal/guard/assist.go, flai/internal/guard/assist_test.go, flai/internal/guard/roles_test.go, flai/internal/roles/baseline_test.go]
usage:
  source: log
  seconds: 1648
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 7026
      output: 22594
      cache_read: 2715543
      cache_write: 184614
      cost: 2.4996
---
# T-4107 Give the assistant's role permissions of its own, for the kluster, deployments, scripts, and planning, and hold it to them in flai guard

## Work

- Add the permissions `use_kluster`, `manage_deployments`, and `run_scripts`, the assistant's alone, set as `roles.assistant.permissions.<p>`, off by default and listed with a meaning and a risk by `settings.get` beside the planning permissions the role file also declares.
- Name in the assistant's role file, in its three equal copies, what it does when the operator asks, and what each permission adds. Reword its body: it acts on the operator's behalf, asks when it is unsure or a permission is off, and never works around a refusal.
- Have `flai guard` hold the assistant's `flai kluster`, `flai checks run`, and kluster tool calls, and its script files, to those permissions instead of the general refusal. A host configuration write, the `kluster` program, the cluster's kubeconfig, and a waiver stay refused.
- Refuse `flai assistant`, and the host API's assistant methods, to every session flai serve starts and every sub-agent.

## Done when

- The guard's tests show each call refused while its permission is off, naming the setting, and allowed while it is on, and every other role refused as before.
- A setting under `orchestration.permissions` or another role's permissions that names one of the three is reported.

## Notes
