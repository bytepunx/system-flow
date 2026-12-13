---
id: E-0038
type: epic
nature: feature
title: Agent Overhaul
status: done
owner: alex
created: 2026-12-11T19:02:37Z
updated: 2026-12-13T03:32:46Z
transitions:
  - to: ready
    at: 2026-12-11T19:22:34Z
    by: orchestrator
  - to: in-progress
    at: 2026-12-11T19:22:40Z
    by: agent-S-0947
  - to: review
    at: 2026-12-13T03:31:02Z
    by: agent-S-0955
  - to: done
    at: 2026-12-13T03:32:46Z
    by: orchestrator
tags: [dashboard, cli]
touches: [flaiover/src, flai/cmd]
usage:
  source: sum
  seconds: 74656
  estimated: true
  priced_by: estimate
  turns:
    - day: 2026-12-11
      ceremony: 5
      work: 175
    - day: 2026-12-12
      ceremony: 33
      hand_edits: 1
      work: 531
    - day: 2026-12-13
      ceremony: 8
      hand_edits: 1
      work: 196
  subagents:
    - type: explorer
      runs: 3
      calls: 93
      cost: 0.6725
      last: 2026-12-13T01:18:50Z
    - type: general-purpose
      runs: 32
      calls: 1512
      cost: 93.8661
      last: 2026-12-13T03:13:13Z
  models:
    - model: claude-haiku-5-5
      input: 398
      output: 157163
      cache_read: 16649621
      cache_write: 894230
      cost: 0.9619
    - model: claude-opus-5-5
      input: 32279
      output: 2679281
      cache_read: 570705806
      cache_write: 21532425
      cost: 293.8787
  strategic:
    - kind: planner
      seconds: 1758
      estimated: true
      models:
        - model: claude-haiku-5-5
          input: 84
          output: 40928
          cache_read: 2788190
          cache_write: 233127
          cost: 0.1478
        - model: claude-opus-5-5
          input: 251
          output: 111687
          cache_read: 21383541
          cache_write: 607782
          cost: 11.3737
    - kind: orchestrator
      seconds: 2555
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 662
          output: 6224
          cache_read: 24370640
          cache_write: 3645483
          cost: 10.0128
        - model: claude-sonnet-5-5
          input: 109
          output: 5656
          cache_read: 1213385
          cache_write: 508751
          cost: 1.4479
cost_of_delay:
  inputs:
    penalty_per_week: 500
    by: alex
    at: 2026-12-11T19:02:37Z
---
# E-0038 Agent Overhaul

## Outcome

The operator occasionally needs or benefits from invoking a claude-code or claude desktop session wired into a project's MCP so that they can get additional support.

There are also use cases where discussing an project, epic, or story first allows the operator to flesh out an idea before creating anything formally as a project, a new epic or story.

Additionally, the harness and agent configurations are a bit scattered and difficult (or impossible) to configure exactly the way an operator would like. This epic is intended to improve and introduce a few features related to agent use in flai/flaiover.

### Assistant

A new agent that allows an operator to spawn an assistant to chat through the project that operates through the MCP with the same permissions as the user. The assistant's interface should have a vertical rail with the prior conversations (so history is maintained) with the option for the operator to delete them when they choose to. Conversations should be ordered by latest message received from agent or operator with a date/time stamp in the upper right corner of each chat's tile. Unread tiles should show a clear indicator of unread reply as well as a pulsing status indicator to let the operator know when an agent is performing a task.

The assistant's settings should include a prompt-editor window that allows the operator to hand-edit their project's assistant (this content gets appended to the template's definition of how the assistant should work).

The Assistant page should be under Flow beneath `Board` for interacting with it directly. The Assistant configuration page should still appear beneath the main rail's `Agents` heading.

### Harness configurations
Harness configuration and the UX need an overhaul.

A project can have one or more harnesses, each with its own unique configuration.

The harnesses page should allow for the management of one or more harnesses per-project. Harness management should not be global for the machine.

A vertical rail lists each configured harness. An operator can delete a harness only if no agents are using that harness. The harness tile in the rail should show:

- the harness name
- whether the harness is enabled
- the # of agents in the project using it (something like `3/5`) with a tool tip explaining the which agents use the harness

When a tile is selected/active, a set of tabs should separate each of the configuration groupings to avoid the long vertical scroll that exists on today's page.

Each harness has a name provided by the operator which is then used to populate drop-downs for each agent (more on that later).

A right-click menu allows for enable/disable, copy/clone, and delete actions (delete is only enabled if the # of agents using the harness is zero).

When configuring harnesses, there should be some reasonable validation in place to help the operator avoid issues due to typos. Perhaps a `test` button that will determine whether the harness configuration is valid.

#### Default harness

As it works today, every project should get the same default that can be set at a machine level. The name of this harness should be added to every project created or migrated to this version of flai/flaiover and named `Claude Code (Default)`.

#### Harness cloning
To make it easy for an operator to create a copy of an existing harness and make edits to it, a clone/copy button/function should exist.

### Agents

Today, the agents page under configuration is confusing. The providers section (which no project currently makes use of) is the incorrect way to manage things. Each agent and harness configuration pair should be able to manage everything necessary.

For configuration/agents, there should be a vertical rail, similar to the new Harness page. Each tile reflects one of the configured agent types for the project, whether it is enabled or not, the configured model + version, and its harness's name. This gives the operator a quick glance at which agents the project has turned on and what model and harness each is configured to use.

The right click menu should allow the operator to enable/disable the agent.

#### Agent Configuration
Agent configuration under configuration/agents should focus on its enablement, its harness, and its model/version/command-line config

For everything else, every agent in system-flow should have its own agent page listed under the main page rail's Agents section.

Each agent should specify its own specific settings section that affect what the agent can do and how it behaves (see the orchestrator's page as an example)

Every agent page should use the same nested vertical or horizontal (tabs) design to separate the sections. For activity logs, it is essential to page them and default the page size to 20 entries.

These changes are essential and will be necessary to support additions like the Assistant agent as intended.

### Missing Agent Types

As of now, system flow uses different agents at different stages of the story's lifecycle via the workflow configuration (which does not have any UX or customizations in any project using system-flow yet).

Create and name agents for testing and close-out tasks where a user would be likely to want to have a different harness/model in use for different types of work. Ensure that the way these agents are set up makes them pluggable into workflows.

## Stories
- S-0943 A project keeps named harnesses of its own, each with a type, an enabled flag, and its settings, seeded with Claude Code (Default)
- S-0944 Every agent names a project harness by its name and can be turned off, and each harness says which agents use it
- S-0945 A harness carries its own provider, and the host's providers map and an agent's provider key are retired
- S-0946 flai tests a harness's settings and names each problem before an agent starts on it
- S-0947 The strategic agents' pages share one layout with tabs, and each pages its activity log twenty entries at a time
- S-0948 The Harnesses page lists the project's harnesses in a rail, edits one in tabs, and enables, clones, deletes, and tests it from a menu
- S-0949 The Agents settings page lists every agent of the project in a rail with its harness and model, and sets each one's harness, model, and options
- S-0950 The story's agent, the explorer, and the verifier each get a page of their own under the rail's Agents group
- S-0951 Decide what a testing agent and a close-out agent do and how a workflow file plugs each into a state or a transition
- S-0952 A testing agent and a close-out agent run where the workflow file names them, each on the harness and model the operator chose
- S-0953 flai runs the operator's assistant: conversations kept on the host, a turn per message on the assistant's harness, and the project's prompt added to the baseline
- S-0954 The host API serves the assistant's conversations and tells the dashboard as a turn starts, writes, and ends
- S-0955 The Assistant page under Flow lists the operator's conversations in a rail, newest first, and chats with the assistant in the selected one
- S-0956 The assistant's page under Agents holds its settings and a prompt editor for the project's additions to its baseline
- S-0957 flai migrates host settings that a project now holds into each project's manifest, starting with agent.auto_restarts
- S-0958 flai records each story's explorer and verifier runs in its usage, so the Explorer and Verifier pages list the stories that used them

## Notes
- 2026-12-11T19:22:34Z: moved to ready: follows S-0947, which moved to ready
- 2026-12-11T19:22:40Z: moved to in-progress: follows S-0947, which moved to in-progress
- 2026-12-13T03:31:02Z: moved to review: follows S-0955, which moved to review
- 2026-12-13T03:32:46Z: moved to done: follows S-0955, which moved to done
