---
id: S-0972
type: story
nature: feature
title: Let the assistant run command-line commands that change files while its run_commands permission is on
status: done
parent: E-0039
owner: alex
created: 2026-12-16T09:37:29Z
updated: 2026-12-16T10:43:21Z
transitions:
  - to: ready
    at: 2026-12-16T09:42:44Z
    by: orchestrator
  - to: in-progress
    at: 2026-12-16T09:42:52Z
    by: agent-S-0972
  - to: review
    at: 2026-12-16T10:41:13Z
    by: agent-S-0972
  - to: done
    at: 2026-12-16T10:43:21Z
    by: orchestrator
tags: [cli]
topics: [assistant]
touches: [flai/internal/manifest/manifest_roles.go, flai/internal/manifest/manifest_test.go, flai/internal/manifest/settings.go, flai/internal/roles/roles.go, flai/internal/roles/roles_test.go, flai/internal/roles/baseline/assistant.md, design/workflows/roles/assistant.md, template/root/design/workflows/roles/assistant.md, flai/internal/guard/assist.go, flai/internal/guard/assist_test.go, flai/internal/guard/roles.go, flai/internal/guard/guard_refusals.go, flai/internal/guard/guard_scripts_test.go, design/adrs/README.md, design/system/strategic-agents.md, docs/users/flai.md, docs/operators/settings.md, design/workflows/roles/README.md, template/root/design/workflows/roles/README.md, template/CHANGELOG.md, flai/cmd/assistant.go, flai/cmd/guard.go, docs/users/flai-reference.md, design/system/project-manifest.md, flai/internal/roles/conditions.go, design/adrs/0382-the-assistant-s-shell-commands-write-files-in-any-folder-only-while-run.md, flai/cmd/guard_test.go, flai/internal/guard/guard_shell.go, flai/internal/guard/interpreters.go, flai/internal/guard/interpreters_test.go, design/system/flai-cli.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 3510
  priced_by: harness
  turns:
    - day: 2026-12-16
      test_runs: 7
      work: 42
  models:
    - model: claude-opus-5-5
      input: 15473
      output: 67588
      cache_read: 10764649
      cache_write: 648566
      cost: 8.7525
  strategic:
    - kind: orchestrator
      seconds: 179
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 35
          output: 263
          cache_read: 1352782
          cache_write: 215412
          cost: 0.5589
        - model: claude-sonnet-5-5
          input: 10
          output: 62
          cache_read: 125400
          cache_write: 53636
          cost: 0.1502
cost_of_delay:
  value: 127.66
  by: planner-E-0039
  at: 2026-12-16T09:38:51Z
forecast:
  duration: 1h15m
  delivery: 2026-12-16T11:03:00Z
  basis: flai forecast's 1h3m (117 s per unit of size over 179 done feature stories on claude-opus-5-5, size 32), raised to the 1h20m S-0970 spent in progress on the assistant's first permissions, less its planning permissions this story does not add.
  by: planner-E-0039
  at: 2026-12-16T09:38:41Z
finalized:
  by: orchestrator
  at: 2026-12-16T09:42:22Z
---
# S-0972 Let the assistant run command-line commands that change files while its run_commands permission is on

## Goal

The operator's assistant runs the command-line commands a task they gave it needs, such as installing dependencies, building, or making a folder, in this project's checkout and in other folders on the host, while the operator's permission `run_commands` is on or allowed for the message. Today `flai guard` refuses every shell command of the assistant's that writes a file outside the system temporary folder ([ADR-0351](../../../design/adrs/0351-flai-guard-holds-a-strategic-role-s-shell-command-to-the-folders-its-role-file.md), [ADR-0380](../../../design/adrs/0380-the-operator-s-assistant-acts-for-the-operator-through-flai-each-action-that.md)), so it can read the host but not act on it.

## Acceptance criteria

- [x] `roles.assistant.permissions.run_commands` is a setting, off by default and the assistant's alone: `flai manifest set` writes it, `settings.get` lists it with its meaning and its risk, the assistant's Settings tab shows a switch for it, and the message box offers it for one message while it is off.
- [x] While it is on, or allowed for the message with `flai assistant send --allow run_commands`, `flai guard` lets the assistant's shell commands write files outside the temporary folder, in any folder; while it is off they are refused as today, and the refusal names the setting.
- [x] With it on, `flai guard` still refuses the assistant git's writes, the flai commands its role file does not grant, writes to the host's configuration, and file edits with Edit and Write.
- [x] A script file run by an interpreter other than a shell, such as `python3 build.py` or `node tool.js`, is judged under `run_scripts` as a shell script is, so it is refused while that permission is off.
- [x] The three copies of the assistant's role file grant `run_commands` and stay equal, an ADR refining ADR-0380 records the decision, and `design/system/strategic-agents.md`, `docs/users/flai.md`, and `docs/operators/settings.md` describe it.

## Tasks
- T-4113 Add run_commands to the assistant's permissions in the manifest and its settings
- T-4114 Grant run_commands in the assistant's role files with an entry the roles package checks
- T-4115 Hold the assistant's shell writes to run_commands, and scripts run by any interpreter to run_scripts, in flai guard
- T-4116 Record the run_commands decision and document it

## Notes

The documents E-0039's three stories share each get their own place for this story: its own row in the permissions table and its own bullet under § What it does for the operator (S-0970) of `design/system/strategic-agents.md`, its own list item under § What the assistant may do for you of `docs/users/flai.md`, and its own row in `docs/operators/settings.md`.

### Planning

Touches, and where each came from. The story declared none before this plan; every touch is a file, and no folder touch is kept.

- `flai/internal/manifest/manifest_roles.go`, `manifest_test.go`, `settings.go`, `settings_test.go`: design and layout. `AssistantPermissions`, `AssistantOnly`, `CheckAllowed`, and `assistantPermissionText` are where S-0970 put the assistant's nine permissions ([strategic-agents.md § What it does for the operator (S-0970)](../../../design/system/strategic-agents.md)).
- `flai/internal/roles/roles.go`, `roles_test.go`, `baseline_test.go`, and the three copies of the role file, `design/workflows/roles/assistant.md`, `flai/internal/roles/baseline/assistant.md`, `template/root/design/workflows/roles/assistant.md`: design and layout. `permission()` checks a permission entry and its `scripts: true`, and the baseline test keeps the copies equal.
- `flai/internal/guard/assist.go`, `assist_test.go`, `roles.go`, `writes.go`, `guard_refusals.go`, `guard_scripts_test.go`: layout. `shellWrite` and the ADR-0351 rule (`writes.go`'s `temporary()` and `outside()`) refuse the writes today, and `runScript` judges only files with a shell shebang, so `python3 build.py` passes with every permission off.
- `flai/cmd/assistant.go`, `flai/cmd/guard.go`, `docs/users/flai-reference.md`: layout. The `--allow` help names every permission, the guard's help names what each opens, and the reference is generated from both.
- `design/adrs/README.md`: design. The ADR index, written again from the new ADR's file; the ADR file itself is named when `flai adr new` makes it, and `flai task done` widens the touches with it.
- `design/system/strategic-agents.md`, `docs/users/flai.md`, `docs/operators/settings.md`, `design/system/project-manifest.md`, `design/workflows/roles/README.md` and its template copy, `template/CHANGELOG.md`: design and co-change. They are the files S-0970 changed to document the assistant's permissions; `flai touches suggest` ranks `design/system/project-manifest.md` among the files most often changed with these touches.

`flai touches suggest` also ranked `design/system/flai-cli.md`, `docs/operators/index.md`, `design/system/flaiover-dashboard.md`, and `docs/users/flaiover.md`. None is predicted: none lists the assistant's permissions by name, and the dashboard's Settings tab and message box draw every permission `settings.get` and `assistant.list` give, so no flaiover file changes.

Figures:

- Forecast 1h15m, delivery 2026-12-16T11:03:00Z. `flai forecast` gave 1h3m: 117 s per unit of size over 179 done feature stories on claude-opus-5-5, times size 32 (5 criteria, 27 touches). Raised to 1h15m because S-0970, which added the assistant's first permissions through the same files in four tasks, spent 1h20m in progress, and this story adds one permission with a new guard rule and the interpreter check in its place. Delivery is flai's 10:51 moved by the 12 minutes added.
- Cost of delay 127.66 USD a week, as `flai cod` gives it: S-0972's share, by forecast, of E-0039's 400 USD a week penalty, 1h15m of the 3h55m forecast over the epic's three stories. The story has no inputs of its own, and none is assumed.

No `after`: the story reads no output of another open story. S-0973 and S-0974 change many of the same files, which a trial merge judges.

### Accepted by the orchestrator

- Verified: ae9661adb22e13c58c537b15327072f7464d867c
- At: 2026-12-16T10:43:21Z

Verdict: all five criteria are met at ae9661adb22e13c58c537b15327072f7464d867c, and the verifier found no defect that stops one.

- 1: flai/internal/manifest/manifest_roles.go, flai/internal/manifest/settings.go, flai/cmd/assistant.go
- 2: flai/internal/guard/roles.go, flai/internal/guard/assist.go, flai/internal/guard/guard_refusals.go, flai/internal/guard/assist_test.go
- 3: flai/internal/guard/assist.go, flai/internal/guard/assist_test.go
- 4: flai/internal/guard/interpreters.go, flai/internal/guard/interpreters_test.go, flai/internal/guard/guard_refusals.go, flai/internal/guard/guard_scripts_test.go
- 5: design/workflows/roles/assistant.md, flai/internal/roles/baseline/assistant.md, template/root/design/workflows/roles/assistant.md, design/adrs/0382-the-assistant-s-shell-commands-write-files-in-any-folder-only-while-run.md, design/system/strategic-agents.md, docs/users/flai.md, docs/operators/settings.md
