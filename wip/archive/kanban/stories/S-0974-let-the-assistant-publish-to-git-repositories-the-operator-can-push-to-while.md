---
id: S-0974
type: story
nature: feature
title: Let the assistant publish to git repositories the operator can push to while its publish_repos permission is on
status: done
parent: E-0039
owner: alex
created: 2026-12-16T09:37:56Z
updated: 2026-12-16T11:22:01Z
transitions:
  - to: ready
    at: 2026-12-16T09:42:45Z
    by: orchestrator
  - to: in-progress
    at: 2026-12-16T10:16:08Z
    by: agent-S-0974
  - to: review
    at: 2026-12-16T11:19:59Z
    by: agent-S-0974
  - to: done
    at: 2026-12-16T11:22:01Z
    by: orchestrator
tags: [cli]
topics: [assistant, release]
touches: [flai/internal/manifest/manifest_roles.go, flai/internal/manifest/manifest_test.go, flai/internal/manifest/settings.go, flai/internal/roles/conditions.go, flai/internal/roles/roles.go, flai/internal/roles/roles_test.go, flai/internal/roles/baseline_test.go, flai/internal/roles/baseline/assistant.md, design/workflows/roles/assistant.md, template/root/design/workflows/roles/assistant.md, flai/internal/guard/assist_test.go, flai/internal/guard/roles.go, flai/internal/guard/guard_refusals.go, flai/internal/guard/guard_rules.go, flai/internal/guard/call.go, design/adrs/README.md, design/system/strategic-agents.md, docs/users/flai.md, docs/operators/settings.md, design/workflows/roles/README.md, template/root/design/workflows/roles/README.md, template/CHANGELOG.md, flai/cmd/assistant.go, flai/cmd/guard.go, docs/users/flai-reference.md, design/system/project-manifest.md, design/adrs/0383-the-operator-s-assistant-publishes-this-project-with-flai-release-pending-or.md, design/system/flai-cli.md, flai/cmd/guard_test.go, flai/cmd/mcp_http.go, flai/cmd/mcp_http_test.go, flai/internal/guard/guard.go, flai/internal/guard/guard_tables.go, flai/internal/guard/guard_test.go, flai/internal/guard/import.go, flai/internal/guard/import_test.go, flai/internal/guard/push.go, flai/internal/guard/push_test.go, flai/internal/mcpserver/orchestrate.go, flai/internal/mcpserver/orchestrate_test.go, flai/internal/mcpserver/server.go]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 3839
  priced_by: harness
  turns:
    - day: 2026-12-16
      test_runs: 5
      work: 53
  models:
    - model: claude-opus-5-5
      input: 13800
      output: 92649
      cache_read: 14214804
      cache_write: 689782
      cost: 10.2511
  strategic:
    - kind: orchestrator
      seconds: 183
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 34
          output: 306
          cache_read: 1236132
          cache_write: 248769
          cost: 0.5294
        - model: claude-sonnet-5-5
          input: 10
          output: 56
          cache_read: 126667
          cache_write: 54291
          cost: 0.1518
cost_of_delay:
  value: 136.17
  by: planner-E-0039
  at: 2026-12-16T09:38:52Z
forecast:
  duration: 1h20m
  delivery: 2026-12-16T13:41:00Z
  basis: flai forecast's 1h3m (117 s per unit of size over 179 done feature stories on claude-opus-5-5, size 32), raised to the 1h20m S-0970 spent in progress, since the guard gains an exception to the calls no role file may grant and reads every form of a force push.
  by: planner-E-0039
  at: 2026-12-16T09:38:44Z
finalized:
  by: orchestrator
  at: 2026-12-16T09:42:23Z
---
# S-0974 Let the assistant publish to git repositories the operator can push to while its publish_repos permission is on

## Goal

The operator's assistant publishes work to git repositories the operator's credentials can push to, while the operator's permission `publish_repos` is on or allowed for the message: in this project it publishes what was accepted with `flai release --pending`, the one way accepted work reaches the remote ([ADR-0067](../../../design/adrs/0067-accepted-work-reaches-the-remote-only-when-it-is-published-and-agents-publish.md)), and in another repository on the host, such as one it imported, it pushes with `git push` and names a remote with `git remote add`. Today no permission opens a publish or git's writes to the assistant ([ADR-0380](../../../design/adrs/0380-the-operator-s-assistant-acts-for-the-operator-through-flai-each-action-that.md) § 4).

## Acceptance criteria

- [x] `roles.assistant.permissions.publish_repos` is a setting, off by default and the assistant's alone: `flai manifest set` writes it, `settings.get` lists it with its meaning and its risk, the assistant's Settings tab shows a switch for it, and the message box offers it for one message while it is off.
- [x] While it is on, or allowed for the message with `flai assistant send --allow publish_repos`, the assistant publishes this project with `flai release --pending` or `release_publish`, which the `push` host action still holds, and in a repository outside this project's main checkout and its story worktrees runs `git push` and `git remote add`; while it is off each is refused, naming the setting.
- [x] Whatever its permissions, `flai guard` refuses the assistant a force push in any form (`--force`, `-f`, `--force-with-lease`, a `+` refspec), a push that deletes a ref (`--delete`, `:<ref>`), and `git push` in this project's main checkout or a story's worktree, each naming why.
- [x] The three copies of the assistant's role file grant `publish_repos` and stay equal, an ADR refining ADR-0380 and ADR-0067 records the decision, and `design/system/strategic-agents.md`, `docs/users/flai.md`, and `docs/operators/settings.md` describe it.

## Tasks
- T-4121 Add publish_repos to the assistant's permissions in the manifest and its settings
- T-4122 Grant publishing and git push outside the project in the assistant's role files, as the one exception to the calls no role may take
- T-4123 Hold the assistant's publish and pushes to publish_repos in flai guard, and refuse every force push and ref deletion
- T-4124 Record the publish_repos decision and document it

## Notes

The documents E-0039's three stories share each get their own place for this story: its own row in the permissions table and its own bullet under § What it does for the operator (S-0970) of `design/system/strategic-agents.md`, its own list item under § What the assistant may do for you of `docs/users/flai.md`, and its own row in `docs/operators/settings.md`.

The table of calls no role file may grant, in `flai/internal/roles/conditions.go`, names `flai release`, `flai push`, and `git push` today; this story makes the assistant's `publish_repos` the one exception, as the orchestrator's `publish` is through `release_publish` ([ADR-0094](../../../design/adrs/0094-with-publish-on-the-orchestrator-publishes-only-through-release-publish-by-its.md)).

### Planning

Touches, and where each came from. The story declared none before this plan; every touch is a file, and no folder touch is kept.

- `flai/internal/manifest/manifest_roles.go`, `manifest_test.go`, `settings.go`, `settings_test.go`: design and layout. `AssistantPermissions`, `AssistantOnly`, `CheckAllowed`, and `assistantPermissionText` hold the assistant's permissions since S-0970.
- `flai/internal/roles/conditions.go`, `roles.go`, `roles_test.go`, `baseline_test.go`, and the three copies of the role file, `design/workflows/roles/assistant.md`, `flai/internal/roles/baseline/assistant.md`, `template/root/design/workflows/roles/assistant.md`: design and layout. `conditions.go` holds the table of calls no role may take (`flai release`, `flai push`, `git push`, `git tag`, `flai forge push`) and `Forbids`; `roles.go`'s `call()` refuses every `git` call in a role file.
- `flai/internal/guard/assist.go`, `assist_test.go`, `roles.go`, `guard_refusals.go`, `guard_rules.go`, `call.go`: layout. `roles.go` and `guard_refusals.go` refuse git's writes, and `guard_rules.go` and `call.go` refuse `release_publish` to every caller but the orchestrator.
- `flai/cmd/assistant.go`, `flai/cmd/guard.go`, `docs/users/flai-reference.md`: layout. The `--allow` help, the guard's help, and the reference generated from them.
- `design/adrs/README.md`: design. The ADR index; the ADR file is named when `flai adr new` makes it, and `flai task done` widens the touches with it.
- `design/system/strategic-agents.md`, `docs/users/flai.md`, `docs/operators/settings.md`, `design/system/project-manifest.md`, `design/workflows/roles/README.md` and its template copy, `template/CHANGELOG.md`: design and co-change, the files S-0970 changed to document the assistant's permissions.

`flai/cmd/release.go` and `flai/cmd/push.go` are not predicted: `flai release --pending` already refuses an agent `flai serve` started while the `push` host action is off and never forces, and `flai push` stays refused. `design/system/pushing-from-the-board.md` keeps its history as it is. `flai touches suggest` also ranked `design/system/flai-cli.md`, `docs/operators/index.md`, and the dashboard's documents; none lists the assistant's permissions, and the dashboard draws whatever `settings.get` and `assistant.list` give.

Figures:

- Forecast 1h20m, delivery 2026-12-16T13:41:00Z. `flai forecast` gave 1h3m: 117 s per unit of size over 179 done feature stories on claude-opus-5-5, times size 32 (4 criteria, 28 touches). Raised to the 1h20m S-0970 spent in progress on the same files, since the guard gains an exception to the calls no role may take, a condition on where a push runs, and every form of a force push and a ref deletion to refuse. Delivery is flai's 12:51 moved by the 33 minutes added to S-0972 and S-0973, ahead of it in the pull order, and the 17 added here.
- Cost of delay 136.17 USD a week, as `flai cod` gives it: S-0974's share, by forecast, of E-0039's 400 USD a week penalty, 1h20m of the 3h55m forecast over the epic's three stories. The story has no inputs of its own, and none is assumed.

No `after`: the story reads no output of another open story. It pushes any repository outside the project, one S-0973 imported or not, so it needs nothing S-0973 writes. S-0972 and S-0973 change many of the same files, which a trial merge judges.

### Accepted by the orchestrator

- Verified: bd497ad8c2639f3dcbf43de9a7b9f9845d469103
- At: 2026-12-16T11:22:01Z

Verdict: all four criteria are met at bd497ad8c2639f3dcbf43de9a7b9f9845d469103; the close-out passed there, and the verifier found no criterion failure and no broken convention in the diff. The dashboard was not rendered: its switch is drawn from settings.get.

- 1: flai/internal/manifest/manifest_roles.go, flai/internal/manifest/settings.go, flai/internal/manifest/manifest_test.go, flai/cmd/assistant.go
- 2: flai/internal/guard/push.go, flai/internal/guard/roles.go, flai/internal/roles/conditions.go, flai/internal/guard/push_test.go, flai/internal/guard/assist_test.go, flai/internal/mcpserver/orchestrate.go, flai/internal/mcpserver/orchestrate_test.go, flai/cmd/mcp_http.go
- 3: flai/internal/guard/push.go, flai/internal/guard/push_test.go
- 4: design/workflows/roles/assistant.md, flai/internal/roles/baseline/assistant.md, template/root/design/workflows/roles/assistant.md, design/adrs/0383-the-operator-s-assistant-publishes-this-project-with-flai-release-pending-or.md, design/adrs/README.md, design/system/strategic-agents.md, docs/users/flai.md, docs/operators/settings.md
