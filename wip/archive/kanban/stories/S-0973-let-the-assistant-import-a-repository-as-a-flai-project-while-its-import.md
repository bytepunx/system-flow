---
id: S-0973
type: story
nature: feature
title: Let the assistant import a repository as a flai project while its import_projects permission is on
status: done
parent: E-0039
owner: alex
created: 2026-12-16T09:37:43Z
updated: 2026-12-16T10:18:27Z
transitions:
  - to: ready
    at: 2026-12-16T09:42:44Z
    by: orchestrator
  - to: in-progress
    at: 2026-12-16T09:42:57Z
    by: agent-S-0973
  - to: review
    at: 2026-12-16T10:16:03Z
    by: agent-S-0973
  - to: done
    at: 2026-12-16T10:18:27Z
    by: orchestrator
tags: [cli]
topics: [assistant]
touches: [flai/internal/manifest/manifest_roles.go, flai/internal/manifest/manifest_test.go, flai/internal/manifest/settings.go, flai/internal/roles/conditions.go, flai/internal/roles/roles.go, flai/internal/roles/roles_test.go, flai/internal/roles/baseline_test.go, flai/internal/roles/baseline/assistant.md, design/workflows/roles/assistant.md, template/root/design/workflows/roles/assistant.md, flai/internal/guard/assist_test.go, flai/internal/guard/roles.go, flai/internal/guard/guard_refusals.go, design/adrs/README.md, design/system/strategic-agents.md, docs/users/flai.md, docs/operators/settings.md, design/workflows/roles/README.md, template/root/design/workflows/roles/README.md, template/CHANGELOG.md, flai/cmd/assistant.go, flai/cmd/guard.go, docs/users/flai-reference.md, design/system/project-manifest.md, design/adrs/0381-the-operator-s-assistant-clones-a-repository-with-git-clone-and-imports-one.md, flai/cmd/assistant_test.go, flai/cmd/guard_test.go, flai/cmd/plan.go, flai/internal/guard/guard.go, flai/internal/guard/guard_rules.go, flai/internal/guard/import.go, flai/internal/guard/import_test.go, flai/internal/harness/harness.go, flai/internal/harness/harness_test.go, flai/internal/serve/agents_start.go, flai/internal/serve/assistant.go, flai/internal/serve/assistant_test.go, flai/internal/serve/serve.go, design/system/flai-cli.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 1994
  priced_by: harness
  turns:
    - day: 2026-12-16
      ceremony: 1
      test_runs: 8
      work: 33
  models:
    - model: claude-opus-5-5
      input: 27275
      output: 75770
      cache_read: 11532028
      cache_write: 686474
      cost: 9.4212
  strategic:
    - kind: orchestrator
      seconds: 192
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 37
          output: 279
          cache_read: 1509793
          cache_write: 235025
          cost: 0.6217
        - model: claude-sonnet-5-5
          input: 12
          output: 67
          cache_read: 190168
          cache_write: 63756
          cost: 0.2131
cost_of_delay:
  value: 136.17
  by: planner-E-0039
  at: 2026-12-16T09:38:51Z
forecast:
  duration: 1h20m
  delivery: 2026-12-16T12:23:00Z
  basis: flai forecast's 59m (117 s per unit of size over 179 done feature stories on claude-opus-5-5, size 30), raised to the 1h20m S-0970 spent in progress, since the guard gains a condition that reads the host's import folders and judges a clone's target.
  by: planner-E-0039
  at: 2026-12-16T09:38:43Z
finalized:
  by: orchestrator
  at: 2026-12-16T09:42:22Z
---
# S-0973 Let the assistant import a repository as a flai project while its import_projects permission is on

## Goal

The operator's assistant imports a repository the operator names, by its path on the host or by its URL, as a flai project that `flai serve` then serves, while the operator's permission `import_projects` is on or allowed for the message. Today its role file grants no `flai import`, and `flai guard` refuses it git's writes, `git clone` among them ([ADR-0380](../../../design/adrs/0380-the-operator-s-assistant-acts-for-the-operator-through-flai-each-action-that.md) § 4), so the operator imports from a shell or from the board alone ([ADR-0035](../../../design/adrs/0035-repositories-under-folders-the-operator-names-can-be-imported-from-the-board.md), [ADR-0045](../../../design/adrs/0045-a-system-flow-repository-under-a-folder-named-for-import-is-served-whether-or.md)).

## Acceptance criteria

- [x] `roles.assistant.permissions.import_projects` is a setting, off by default and the assistant's alone: `flai manifest set` writes it, `settings.get` lists it with its meaning and its risk, the assistant's Settings tab shows a switch for it, and the message box offers it for one message while it is off.
- [x] While it is on, or allowed for the message with `flai assistant send --allow import_projects`, the assistant clones a repository with `git clone` into a folder below one of the host's import folders, and imports a repository below one with `flai import` and no prompt, and `flai serve` serves the imported project.
- [x] A clone or an import whose folder is below none of the host's import folders is refused, naming the folders and that only the operator adds one, with `flai serve import add`; either is refused while the permission is off, naming the setting.
- [x] The three copies of the assistant's role file grant `import_projects` and stay equal, an ADR refining ADR-0380 and ADR-0035 records the decision, and `design/system/strategic-agents.md`, `docs/users/flai.md`, and `docs/operators/settings.md` describe it.

## Tasks
- T-4117 Add import_projects to the assistant's permissions in the manifest and its settings
- T-4118 Grant git clone and flai import below the host's import folders in the assistant's role files
- T-4119 Hold the assistant's git clone and flai import to import_projects and the host's import folders in flai guard
- T-4120 Record the import_projects decision and document it

## Notes

The documents E-0039's three stories share each get their own place for this story: its own row in the permissions table and its own bullet under § What it does for the operator (S-0970) of `design/system/strategic-agents.md`, its own list item under § What the assistant may do for you of `docs/users/flai.md`, and its own row in `docs/operators/settings.md`.

The import folders are the host's `import_roots`, which `flai serve import add` and `remove` keep and only the operator changes ([ADR-0220](../../../design/adrs/0220-flai-guard-refuses-every-sub-agent-and-every-session-flai-serve-started-the.md)). Naming a folder there is already the operator's consent to importing what is in it (ADR-0035), so the assistant imports only there.

### Planning

Touches, and where each came from. The story declared none before this plan; every touch is a file, and no folder touch is kept.

- `flai/internal/manifest/manifest_roles.go`, `manifest_test.go`, `settings.go`, `settings_test.go`: design and layout. `AssistantPermissions`, `AssistantOnly`, `CheckAllowed`, and `assistantPermissionText` hold the assistant's permissions since S-0970.
- `flai/internal/roles/conditions.go`, `roles.go`, `roles_test.go`, `baseline_test.go`, and the three copies of the role file, `design/workflows/roles/assistant.md`, `flai/internal/roles/baseline/assistant.md`, `template/root/design/workflows/roles/assistant.md`: design and layout. The new condition joins the vocabulary in `conditions.go`, and `roles.go`'s `call()` refuses every `git` call in a role file today.
- `flai/internal/guard/assist.go`, `assist_test.go`, `roles.go`, `guard_refusals.go`: layout. `roles.go` refuses a strategic role's git writes ("it runs only git's reads") and `guard_refusals.go` judges the shell line. `flai/internal/guard/hostconfig.go` keeps refusing `flai serve import add` and `remove` unchanged, so it is not a touch.
- `flai/cmd/assistant.go`, `flai/cmd/guard.go`, `docs/users/flai-reference.md`: layout. The `--allow` help, the guard's help, and the reference generated from them.
- `design/adrs/README.md`: design. The ADR index; the ADR file is named when `flai adr new` makes it, and `flai task done` widens the touches with it.
- `design/system/strategic-agents.md`, `docs/users/flai.md`, `docs/operators/settings.md`, `design/system/project-manifest.md`, `design/workflows/roles/README.md` and its template copy, `template/CHANGELOG.md`: design and co-change, the files S-0970 changed to document the assistant's permissions.

`flai/cmd/import.go`, `import_serve.go`, and `flai/internal/hostapi/import.go` are not predicted: `flai import --yes` already imports with no prompt and registers the project with a running `flai serve`, as the board's `import.run` does; T-4119 checks it and widens the touches if it does not. `flai touches suggest` also ranked `design/system/flai-cli.md`, `docs/operators/index.md`, and the dashboard's documents; none lists the assistant's permissions, and the dashboard draws whatever `settings.get` and `assistant.list` give.

Figures:

- Forecast 1h20m, delivery 2026-12-16T12:23:00Z. `flai forecast` gave 59m: 117 s per unit of size over 179 done feature stories on claude-opus-5-5, times size 30 (4 criteria, 26 touches). Raised to the 1h20m S-0970 spent in progress on the same files, since the guard gains a condition that reads the host's import folders and judges where a clone lands, with `..` and links. Delivery is flai's 11:50 moved by the 12 minutes added to S-0972, ahead of it in the pull order, and the 21 added here.
- Cost of delay 136.17 USD a week, as `flai cod` gives it: S-0973's share, by forecast, of E-0039's 400 USD a week penalty, 1h20m of the 3h55m forecast over the epic's three stories. The story has no inputs of its own, and none is assumed.

No `after`: the story reads no output of another open story. S-0972 and S-0974 change many of the same files, which a trial merge judges.

### Accepted by the orchestrator

- Verified: 907f258905d6626bdebb85add519793c74226035
- At: 2026-12-16T10:18:27Z

Verdict: S-0973 meets all four criteria at 907f258905d6626bdebb85add519793c74226035; its close-out passed every step there, and no gap in the guard breaks a criterion.

- 1: flai/internal/manifest/manifest_roles.go, flai/internal/manifest/settings.go, flai/internal/manifest/manifest_test.go, flai/cmd/assistant.go, flai/cmd/assistant_test.go
- 2: flai/internal/guard/import.go, flai/internal/guard/import_test.go, flai/internal/guard/roles.go, flai/internal/roles/conditions.go, flai/internal/roles/roles.go, flai/internal/harness/harness.go, flai/internal/serve/assistant.go, flai/cmd/guard.go
- 3: flai/internal/guard/import.go, flai/internal/guard/import_test.go, flai/internal/guard/guard_refusals.go
- 4: design/workflows/roles/assistant.md, flai/internal/roles/baseline/assistant.md, template/root/design/workflows/roles/assistant.md, design/adrs/0381-the-operator-s-assistant-clones-a-repository-with-git-clone-and-imports-one.md, design/system/strategic-agents.md, docs/users/flai.md, docs/operators/settings.md
