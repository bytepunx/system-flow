---
id: E-0038
type: epic
nature: feature
title: Agent Overhaul
status: backlog
owner: alex
created: 2026-12-11T19:02:37Z
updated: 2026-12-11T19:02:37Z
transitions: []
tags: [dashboard, cli]
touches: [flaiover/src, flai/cmd]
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

## Notes
