---
id: T-4073
type: task
nature: feature
title: settings.get names the host action that gates each agent and whether it is on
status: done
parent: S-0963
owner: alex
created: 2026-12-14T20:32:25Z
updated: 2026-12-14T20:46:34Z
transitions:
  - to: ready
    at: 2026-12-14T20:32:51Z
    by: agent-S-0963
  - to: in-progress
    at: 2026-12-14T20:32:51Z
    by: agent-S-0963
  - to: done
    at: 2026-12-14T20:46:34Z
    by: agent-S-0963
stream: S-0963
tags: []
touches: [flai/cmd/serve_view.go, flai/internal/config/usedby.go, flai/internal/hostapi/writes_actions.go, flai/cmd/serve_view_test.go, docs/operators/settings.md, design/system/flai-cli.md]
usage:
  source: log
  seconds: 823
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 43
      output: 15243
      cache_read: 3833812
      cache_write: 79428
      cost: 1.5518
---
# T-4073 settings.get names the host action that gates each agent and whether it is on

## Work

Each entry of `settings.get`'s `host.agent.agents[]` (`config.AgentUse`, built by `projectAgentUses` and shown through `harnessUse`/`hostSettings`) gains two fields:

- `action`: the host action that gates the agent's start, omitted for none. `agent` for the story's agent (`agent`), none for `agent.roles.*` (they run in the story's session), `plan` for `planning.agent`, `orchestrate` for `orchestration.agent`, `analyze` for `analysis.agent`, `curate` for `digest.agent`, `assistant` for `assistant.agent`, and for `roles.<name>.agent` the `action` its role file names.
- `action_on`: whether that action is on for the project (`cfg.ActionEnabled(action, root)`), present with `action`.

`enabled` stays the block's own `enabled`. The dashboard shows an agent on only when both are on, and its Enabled turns the action on with the key. Waits for nothing. Document the two fields where `settings.get`'s agents are described (`design/system/flai-cli.md`, `docs/operators/settings.md` where it says the Features page holds the host actions: say the actions that gate an agent are set from the Agents page).

## Done when

- `settings.get` answers `action` and `action_on` for each agent as above, a project role's from its role file, with a Go test that fails without it.
- `flai test` on the changed paths passes.

## Notes
