---
id: T-4268
type: task
nature: feature
title: agent-context.md, agent-adapters.md, and the operator guide name the sub-agent role files in place of the static copies
status: backlog
parent: S-1001
owner: alex
created: 2026-12-17T22:50:32Z
updated: 2026-12-29T21:27:27Z
transitions: []
stream: S-1001
tags: [template]
touches: [design/system/agent-context.md, design/system/agent-adapters.md, docs/operators/index.md, docs/operators/settings.md]
after: [T-4244]
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: orchestrator
      seconds: 2
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 2
          output: 13
          cache_read: 62781
          cache_write: 17925
          cost: 0.0294
---
# T-4268 agent-context.md, agent-adapters.md, and the operator guide name the sub-agent role files in place of the static copies

## Work

Four documents outside criterion 8 still say the explorer and the verifier are static files:

- `design/system/agent-context.md` says the template ships them as `.claude/agents/explorer.md` and `verifier.md`.
- `design/system/agent-adapters.md`'s Roles row says `--agents` reads them from the project's `.claude/agents`, and the section on agent definitions says the template ships them there.
- `docs/operators/index.md` says in its Harnesses item that the template defines them in `.claude/agents/`, and in § A session you start by hand names links for the strategic roles only.
- `docs/operators/settings.md`'s row for `agent.roles.<name>.model` says the model goes over the one the definition in `.claude/agents/` names.

Make each name the role files `explore.md` and `verify.md`, the definitions flai generates from them, and the two links the operator makes, as for the strategic roles. In the settings row, name the role file's `definition.model`. Waits for T-4244, the last task whose behaviour the text describes. It shares no path with T-4245, so the two run together.

## Done when

- None of the four documents says the explorer or the verifier is a static file under `.claude/agents`.
- The settings index tests, the markdown lint, and `flai check --strict` pass.

## Notes
