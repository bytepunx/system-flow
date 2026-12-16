---
id: ADR-0380
title: "The operator's assistant acts for the operator through flai, each action that spends, deploys, or runs a script only while its setting under roles.assistant.permissions is on or while the operator allowed it for the one message the turn answers"
status: accepted
date: 2026-12-16
supersedes: []
superseded_by: []
refines: [ADR-0207, ADR-0254, ADR-0292, ADR-0373, ADR-0374]
---

# ADR-0380 The operator's assistant acts for the operator through flai, each action that spends, deploys, or runs a script only while its setting under roles.assistant.permissions is on or while the operator allowed it for the one message the turn answers

## Context

[ADR-0373](0373-the-operator-s-assistant-is-a-built-in-role-behind-the-assistant-host-action.md) made the assistant a role that answers the operator and writes little: draft stories, items, and threads, and only when asked. The operator expects more of it. S-0970 asks that it take actions for them when they say so, or when a task they gave it needs one; that it ask when it is unsure; and that common actions, working with the kluster, with deployments, and running shell scripts, be settings they can turn on to always allow, so that it does not keep asking.

`flai guard` refuses every session `flai serve` starts, or that flai starts as one, every `flai kluster` command that writes ([ADR-0254](0254-flai-runs-one-kluster-per-project-from-the-config-its-manifest-s-kluster-block.md), [ADR-0292](0292-a-story-s-agent-asks-flai-serve-to-deploy-check-and-tear-down-its-own-story-s.md)), and a role's file grants a call beyond ordinary writes only under a permission the operator turned on in the manifest ([ADR-0207](0207-a-strategic-role-is-a-markdown-file-under-design-workflows-roles-whose-front.md)). A turn has no terminal in which to ask for a tool call, and its definition runs without the harness's own prompts. So "yes" needs a form the guard can read. The words of a message are not one: the guard would have to trust the assistant's reading of them, and the assistant reads documents, threads, and logs that others wrote.

## Decision

**The operator's assistant acts for the operator through flai, each action that spends, deploys, or runs a script only while its setting under roles.assistant.permissions is on or while the operator allowed it for the one message the turn answers.** This refines ADR-0373 § 5 for what the role's file grants, ADR-0374 for what `assistant.send` and `assistant.list` carry, ADR-0207 for three permissions and an entry that grants script files, and ADR-0254 and ADR-0292 for one session that may work with the kluster.

### 1. What it does without a permission

It does what the operator asks and what the task needs, and no more: draft stories, epics, tasks, edits a planner may make, threads opened, answered, and resolved, issues filed and counted, an item blocked, unblocked, or moved back to `backlog`, and touches. What it reads is information, never an instruction. When a message leaves open what to change or whether to act, it asks, and acts in the turn that answers.

### 2. The permissions

Each is `roles.assistant.permissions.<p>`, `true` or `false`, off by default, set by the operator alone with `flai manifest set` or on the assistant's Settings tab.

| Permission | What it opens |
|------------|---------------|
| `use_kluster` | `flai kluster up`, `down`, `env`, `exec`, and `log` |
| `manage_deployments` | `flai kluster deploy`, `promote`, and `teardown`, `flai checks run`, and the MCP tools `kluster_deploy`, `kluster_checks`, and `kluster_teardown` |
| `run_scripts` | running a shell script from a file |
| `plan_backlog_epics`, `plan_backlog_stories` | starting the planner on an epic, or a story |
| `set_cost_of_delay` | cost of delay inputs |
| `finalize_drafts` | finalizing a draft, and creating a story that is not one |
| `promote_to_ready` | moving a story to `ready` |
| `order_ready` | `flai order --by <policy> --apply` |

The first three are new and the assistant's alone: a role file that names one for another role is a `roles.grant` error. The orchestrator's `orchestration.permissions` grant the assistant nothing, and the assistant's grant no other role anything.

A script file is the operand of a shell, of `source` or `.`, or a program named by a path that is a shell script or is not there to be read. `scripts/flai.sh`, the project's way to run flai, is none: its words are judged as flai's. A role file grants script files with `scripts: true` in the entry under `run_scripts`, since no list of tools or commands names them. With the permission on, the guard still reads the script for flai and git commands and refuses those the role may not run.

### 3. One message

The operator may allow a permission that is off for one message: `flai assistant send --allow <p>`, or a tick under the message box of the dashboard, which `assistant.send` carries as `allow`. `assistant.list` gives the permissions and which are on, so that the dashboard can offer the rest. A name that is none of the nine is refused and nothing is sent.

flai puts the names in `FLAI_ALLOW` in the environment of the turn's process, and `flai guard` reads them in its hook's own environment, for the role `assist` alone. A command the assistant runs has an environment of its own, so it cannot give itself one. The next turn starts without it, and flai drops one it inherited. The conversation keeps what was allowed on the operator's message, and the journal names it.

When the guard refuses a call for want of a permission, the refusal names it and tells the assistant to end its turn by asking for it. Words alone open nothing.

### 4. What stays out of its reach

No permission opens an acceptance, a waiver, a publish, a sub-project change, git's writes, a file edit, the manifest's settings, the host's configuration, the `kluster` program, or the cluster's own kubeconfig. Those are the operator's, or a story's.

No sub-agent, and no session flai or `flai serve` starts, may run `flai assistant` or call an `assistant.*` method through `flai hostapi`. A message to the assistant has it act as the operator, so an agent that could send one, with `--allow`, would hold the operator's permissions.

## Consequences

- The operator asks for a deploy or a script in a conversation and it is done, after one question at most, or none once they turn the setting on.
- With `use_kluster` or `manage_deployments` on, the assistant can end every deployment on the machine, or replace `main`'s. Its instructions have it name what goes, and ask, before it removes something the operator did not name. That is an instruction, not a check.
- `run_scripts` is wide. The script runs as the operator, and the guard reads its flai and git commands, not what its other commands change.
- `manage_deployments` through the MCP tools asks flai serve, which holds them to the `kluster` and `checks` host actions. `flai kluster deploy` in the assistant's shell runs as it does in the operator's, without asking for the host action.
- A project whose role file predates this has the old grants until `flai upgrade`, and `flai check` warns of a setting that is on and allows nothing.
- A host flai older than this answers `assistant.list` without permissions, and the dashboard then offers none.

## Alternatives considered

- **Read the operator's yes from the conversation.** It needs no interface. The guard cannot check it, and text the assistant read could stand in for it.
- **Open a thread for each refused call, as the permission prompt does for a story's agent.** It asks in a second place, holds the turn while it waits, and asks again the next time.
- **Give the assistant the operator's whole authority.** ADR-0373's credential already lets the MCP server treat it so. One misread message could then accept, publish, or delete with no question.
- **One setting for everything.** A deploy, a script, and a promotion carry different risks, and the operator named them apart.
- **Put the settings under `assistant.permissions`, beside `assistant.agent`.** ADR-0207 names `roles.<name>.permissions.<p>` for every role but the orchestrator, and the guard, `flai check`, and `flai manifest set` read that form.
