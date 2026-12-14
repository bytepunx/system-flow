---
id: ADR-0375
title: "An agent's Enabled on the dashboard's Agents page is the one switch for it: it shows the agent on only while its manifest block's enabled and the host action that gates its start are both on, turning it on turns that action on too, and the Features page lists no host action that gates an agent"
status: accepted
date: 2026-12-14
supersedes: []
superseded_by: []
refines: [ADR-0372, ADR-0373]
---

# ADR-0375 An agent's Enabled on the dashboard's Agents page is the one switch for it: it shows the agent on only while its manifest block's enabled and the host action that gates its start are both on, turning it on turns that action on too, and the Features page lists no host action that gates an agent

## Context

flai serve starts an agent only while two switches are on: its block's `enabled` in `system-flow.yaml` ([ADR-0372](0372-an-agent-names-a-project-harness-by-its-name-an-adapter-type-still-resolving.md)), and the host action that gates it. That action is `agent` for a story's agent, `plan`, `orchestrate`, `analyze`, `curate`, and `assistant` ([ADR-0373](0373-the-operator-s-assistant-is-a-built-in-role-behind-the-assistant-host-action.md)) for the built-in roles, and a role file's own action for a role it defines. The dashboard's Agents page showed only the block's `enabled`, and the host actions were checkboxes on the Features page. So the operator saw the assistant on, on the Agents page, while the Assistant page said it was off (S-0963).

## Decision

The Agents page's Enabled is the one switch for an agent: it shows the agent on only while its block's `enabled` and the host action that gates it are both on, and turning it on turns that action on too.

- `settings.get` gives each of `host.agent.agents[]` the host action that gates its start, as `action`. It gives `action_on` when that action is on for the project. A role under `agent.roles` runs in the story's session and has neither.
- Turning an agent on turns its host action on first, when the action is off, and then writes its enabled key. The same write turns off every other agent that action gates whose block is on, so that only the agent turned on starts.
- Turning an agent off writes its enabled key alone and leaves the host action as it is.
- The assistant's Settings tab and the Workflow agent pages follow the same rule.
- The Features page leaves out every host action that some agent names as its `action`, and points to the Agents page.
- flai serve's gate is unchanged: both switches are still needed. `flai serve enable <action>` stays the shell's way to turn an action on.

## Consequences

- The dashboard has one place where an agent is turned on or off, and what it shows matches what flai serve starts.
- An agent's host action is still the host's consent, kept on the host and off by default, so a newly imported project starts no agent until the operator turns it on.
- An agent turned off from the Agents page leaves its host action on. Only a shell command turns that action off.
- A dashboard talking to a flai older than this sends no `action`, and its Features page still lists every action.

## Alternatives considered

- Making the block's `enabled` the only gate and retiring the agent host actions. `enabled` defaults to true, so every agent of a newly imported project would start at once, and ADR-0373's gate would go. Rejected.
- Turning the host action off as well when an agent is turned off. The `agent` action also lets the dashboard stop agents and run image jobs, so turning it off would take more away than the agent. Rejected.
