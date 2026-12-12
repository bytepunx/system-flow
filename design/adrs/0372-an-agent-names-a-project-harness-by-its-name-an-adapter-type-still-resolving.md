---
id: ADR-0372
title: "An agent names a project harness by its name, an adapter type still resolving for an older manifest, a disabled harness refuses the start, and an agent block's enabled false makes flai serve start nothing for it"
status: accepted
date: 2026-12-12
supersedes: []
superseded_by: []
refines: [ADR-0251, ADR-0367]
topics: [agents, harness, settings, cli]
---

# ADR-0372 An agent names a project harness by its name, an adapter type still resolving for an older manifest, a disabled harness refuses the start, and an agent block's enabled false makes flai serve start nothing for it

## Context

[ADR-0367](0367-a-harness-is-a-named-entry-a-project-keeps-on-the-host-with-a-type-an-enabled.md) made a harness a named entry the project keeps on the host: a name such as `Claude Code (Default)`, an adapter type, an enabled flag, and the settings its type takes. It left two things to a record of their own: an agent naming a harness by that name, and what a start on a disabled harness does. An agent's `harness` in `system-flow.yaml` still names an adapter type, and the manifest refuses any other value (S-0918, `flai/internal/manifest/agent.go`). So the operator cannot point an agent at one of two Claude Code harnesses, and turning a harness off reaches nothing.

Every agent flai can start is also on unless its host action is off. The operator wants to turn one agent off without turning off the host action for every project. Those agents are the project's default agent (a story's agent) and its `explore` and `verify` roles, the planner, the orchestrator, the analyzer, the curator, and each role a role file defines. The dashboard's Harnesses page wants to show, per harness, which agents use it, and refuse to remove one in use.

[ADR-0251](0251-a-story-whose-agent-names-no-harness-is-started-with-the-project-s-default.md) starts a story whose agent names no harness with the project's default agent at the start, under what the story's agent says. [ADR-0261](0261-a-story-or-strategic-agent-that-names-no-harness-falls-back-after-the-project-s.md) falls back from there to the project's host command and then to flai's built-in default, `claude-code`. [ADR-0242](0242-a-story-s-agent-whose-harness-is-none-runs-elsewhere-and-flai-serve-starts.md) reserves `none` for an agent that runs elsewhere.

## Decision

**An agent's `harness` names one of the project's harnesses by its name, and every agent block the project configures may carry `enabled: false`, which makes `flai serve` start nothing for that agent.**

### 1. The name

An agent's `harness`, and a role's under `agent.roles`, is a harness name by ADR-0367 § 1's rule: 1 to 64 characters, no control character, no leading or trailing space, no leading `-`. Spaces and capitals are taken, such as `Claude Code (Default)`. `none` stays reserved (ADR-0242).

The manifest checks only the name's shape. A save of an agent no longer refuses a name that is not an adapter type, since which names a project has is the host's. `flai check` warns `agent.harness` of an agent whose harness the host does not list for the project and that is not an adapter type. The warning names the agent's key, the dashboard's Harnesses page, and `flai serve agent harness "<name>" --add --type <type>`. It is a warning, not an error, because the host configuration is not the repository's: a check on another host, or in CI, does not list the operator's harnesses.

### 2. What a name resolves to

At each start, `flai serve` resolves the agent's harness, after ADR-0251's and ADR-0261's fallbacks have given it one, through the project's list of harnesses (ADR-0367 § 2):

- **A name the list holds** starts on that harness: its type's adapter, with its settings.
- **A name equal to an adapter type** (`claude-code`, `command`, `container`, `opencode`) that the list does not hold resolves as it did before this record, so a manifest written before it starts unchanged. `claude-code` reads the project's `claude-code` entry where it sets one, else `Claude Code (Default)` (ADR-0367 § 3). The other types run their adapter with the host-wide entry of that name, or the adapter's defaults.
- **Any other name** refuses the start. The refusal names the harness, the Harnesses page, and `flai serve agent harness "<name>" --add --type <type>`.

A role under `agent.roles` resolves the same way. Its harness's type is what the story's adapter judges: claude-code runs a role whose harness is of type `claude-code`, such as `Claude Code (Default)`, as it ran one naming `claude-code`.

`used_by` and the Harnesses page count an agent under the harness its name resolves to. An agent that names none counts under the harness its fallback reaches: the default agent's harness, else the host's command, else `Claude Code (Default)`. An `explore` or `verify` role that names none runs in the story's own session, so it counts under the default agent's harness.

### 3. A disabled harness

A start whose harness resolves to a harness that is disabled is refused, as a harness flai cannot start is refused (ADR-0261 § 4). The refusal names the harness, the Harnesses page, and `flai serve agent harness "<name>" --enable`. The harness keeps its settings, and the agents that name it keep naming it.

### 4. A disabled agent

Each agent block may carry `enabled`. Absent or `true` is on, and nothing is written for on. `false` is off:

| Block | What `enabled: false` turns off |
|-------|---------------------------------|
| `agent` | every story's agent in the project: `flai serve` starts none, a ready story stays ready, and a restart from the dashboard is refused |
| `agent.roles.explore`, `agent.roles.verify` | that sub-agent in each story's session: claude-code denies the session the role's definition (`--disallowedTools "Agent(<definition>)"`), and an adapter without sub-agents has nothing to deny |
| `planning.agent`, `orchestration.agent`, `analysis.agent`, `digest.agent` | every run of the planner, the orchestrator, the analyzer, or the curator |
| `roles.<name>.agent` | every run of the role its role file defines |

`flai serve` reads `enabled` from the manifest at each start, before it resolves the harness, so a disabled agent never reaches a refusal about its harness. The start it passes over is logged where a refused start is logged, with the reason `<whose> agent is turned off: <key>.enabled is false in system-flow.yaml`. It opens no thread and asks no one, because the operator turned it off.

`enabled` belongs to the block that names it alone. `Agent.With` never carries it from the default agent into a story's agent or a strategic role's agent. A story's own agent block is refused `enabled`, as it is refused `auto_restarts` ([ADR-0368](0368-a-project-s-manifest-names-agent-auto-restarts-which-flai-serve-reads-over-the.md)): a story is kept from its agent with `harness: none`, and every story the default agent covers is turned off with `agent.enabled`. Each key is in `flai manifest set`'s catalog: `agent.enabled`, `agent.roles.<role>.enabled`, `planning.agent.enabled`, `orchestration.agent.enabled`, `analysis.agent.enabled`, `digest.agent.enabled`, and `roles.<name>.agent.enabled`.

### 5. The agents that use a harness

`settings.get` gives each harness of the project's list `used_by`, the agents whose harness resolves to it by § 2, each by its key (`agent`, `agent.roles.explore`, `planning.agent`, `roles.<name>.agent`, and so on). It also gives the count of the project's agents, so the dashboard can show `3/5` and who the three are. A disabled agent still counts, since it still names the harness and would start on it once enabled.

Removing a harness that any agent uses is refused, by `flai serve agent harness "<name>" --remove` and by `settings.harness` with `remove`. The refusal lists the agents and says to point them at another harness first.

## Consequences

- The operator gives each agent its own harness from the project's list, and turns any one agent off without touching a host action or another project.
- A manifest written before this record starts unchanged: its adapter-type names resolve as they did.
- The template's default agent names `harness: Claude Code (Default)`.
- An agent's harness name is checked against the host only by `flai check`'s warning and at the start. A name saved for a harness the host lacks is caught when the agent next starts, with the command that adds it.
- The settings index gains `enabled` under each agent block.

## Alternatives considered

- **Keep the manifest's refusal of a name that is not an adapter type, and add a separate key naming the harness.** That means two keys for one choice, and the old key would still have to resolve.
- **Error, not warn, on a name the host does not list.** `flai check` in CI and on another host would then fail a valid project.
- **Carry the default agent's `enabled` into each story's agent through `With`.** Since ADR-0037, a story carries a copy of the default agent, so a story that names a harness would never see the default's `enabled`, and turning the story agent off would reach only stories made with no agent.
- **Turn an agent off by removing its block or naming `none`.** Removing the block falls back to the default agent rather than turning it off. `none` means the agent runs elsewhere, not that it does not run. Neither keeps the settings for turning it on again.
- **Leave `used_by` to the dashboard.** The dashboard would have to repeat § 2's fallbacks, and the removal refusal on the command line would not have them.
