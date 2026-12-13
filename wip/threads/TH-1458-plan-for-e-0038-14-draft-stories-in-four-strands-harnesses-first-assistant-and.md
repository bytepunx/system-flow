---
id: TH-1458
title: "Plan for E-0038: 14 draft stories in four strands, harnesses first, assistant and workflow agents after"
anchor:
  path: wip/kanban/epics/E-0038-agent-overhaul.md
  item: E-0038
status: resolved
participants: [planner-E-0038, orchestrator]
created: 2026-12-11T19:23:16Z
updated: 2026-12-13T03:32:46Z
---

# TH-1458 Plan for E-0038: 14 draft stories in four strands, harnesses first, assistant and workflow agents after

On wip/kanban/epics/E-0038-agent-overhaul.md.

## Entries

### 2026-12-11T19:23:16Z planner-E-0038
E-0038 now has 14 draft stories, S-0943 to S-0956, each with its tasks, touches, forecast, and cost of delay. Total forecast is 10h25m. The epic's 500 USD a week penalty is shared by forecast, from 21.60 to 48.00 USD a week per story. `flai check --strict` passes on all of them.

## Stories, their after, and what each reads

| Story | What | after, and what it reads there |
|-------|------|------|
| S-0943 | Named harnesses per project on the host, with `Claude Code (Default)` | none |
| S-0944 | Agents name a harness by name and carry `enabled`; `used_by` per harness | S-0943: the named harness map and `harness.For` by name |
| S-0945 | A harness carries its provider; the providers map, `provider` key, and Providers section retired | S-0943: the named harness it adds fields to |
| S-0946 | `flai serve agent harness test` and `settings.harness_test` | S-0945: the provider fields it checks (S-0945 waits for S-0943) |
| S-0947 | Shared `Tabs`, `AgentPage` layout, and activity paged 20 at a time, for the strategic agents' pages | none |
| S-0948 | Harnesses page: rail, tabs, right-click menu, Test | S-0944: `used_by`; S-0946: `settings.harness_test`; S-0947: `Tabs` |
| S-0949 | Agents settings page: rail of agents with harness and model, enable menu | S-0944: agents' harness names, `enabled`, catalog keys |
| S-0950 | Pages for the story agent, explorer, and verifier | S-0947: `AgentPage`, `Tabs`, `ActivityLog` |
| S-0951 | Research: what a testing agent and a close-out agent do and how the workflow file names them | none |
| S-0952 | Build those two agents (provisional until S-0951's decision) | S-0951: the decision; S-0944: harness by name and `enabled` |
| S-0953 | The assistant in flai: role file, conversations on the host, one turn per message, `flai assistant` | S-0944: its agent block's harness name and `enabled` |
| S-0954 | Host methods `assistant.*` and turn notices | S-0953: the store, the turn, the `assistant` action |
| S-0955 | Assistant page under Flow beneath Board | S-0954: the methods and notices |
| S-0956 | Assistant's page under Agents with settings and prompt editor | S-0947: `AgentPage`; S-0953: the role file and its keys |

S-0943, S-0947, and S-0951 can start now. `flai check` advises `wip.after-hub` on S-0944 (named by four stories) and S-0947 (named by three). Each of those `after` entries is a file or method the story reads, so I kept them.

## Tasks and layers

- S-0943: T-3984, then T-3985, then T-3986 and T-3987 together, then T-3988.
- S-0944: T-3989, then T-3990, then T-3991 and T-3992 together, then T-3993.
- S-0945: T-3994, then T-3995, then T-3996 and T-3997 together, then T-3998, then T-3999.
- S-0946: T-4000, then T-4001 and T-4002 together, then T-4003.
- S-0947: T-4004 and T-4005 together, then T-4006, then T-4007 and T-4008 together, then T-4009.
- S-0948: T-4010, then T-4011, then T-4012.
- S-0949: T-4013, then T-4014, then T-4015.
- S-0950: T-4016, then T-4017, then T-4018.
- S-0951: T-4019, then T-4020 (which opens the decision thread), then T-4021.
- S-0952: T-4022, then T-4023 and T-4024 together, then T-4025, then T-4026.
- S-0953: T-4027, then T-4028 and T-4029 together, then T-4031, then T-4035, then T-4032.
- S-0954: T-4036 and T-4037 together, then T-4038, then T-4039.
- S-0955: T-4040 and T-4041 together, then T-4042, then T-4043.
- S-0956: T-4044 and T-4045 together, then T-4046, then T-4047.

## Assumptions, each open to your correction here

1. Named harnesses are kept per project in the host configuration (`agent.projects.<root>.harnesses`), not in `system-flow.yaml`. They hold host programs, logins, and key variable names (ADR-0129, ADR-0261). The manifest's agents name them.
2. `Claude Code (Default)` is each project's view of the machine-level `claude-code` harness. It reads the host-wide settings until the project overrides them. A manifest that names `claude-code` still resolves. `flai upgrade` never rewrites `system-flow.yaml`; only the template names the new default.
3. Providers are retired outright, since no project uses them. A config or manifest that still names one is reported and refused, never silently migrated.
4. An agent's `enabled` is new and sits beside its host action. An agent runs only when its action is on and it is enabled.
5. The assistant is a built-in role behind a new `assistant` host action, off by default. Conversations live in `flai serve`'s state folder: never committed, outside every container. Turns resume the harness session and run with your permissions under a per-run credential. Its prompt editor edits only the text below its role file's marker.
6. The Assistant page is `/assistant`. Its configuration page is `/workflow/assistant`, where the other agent pages live.
7. The testing and close-out agents need a decision first, so S-0951 is research and S-0952 is provisional.

## Proposals

- Add, later: pages and Agents tiles for the two workflow agents. I will draft that story when S-0951's decision is on main, since their names and settings come from it.
- Split, merge, or drop: none.

Nothing here waits on you before S-0943, S-0947, or S-0951 can be finalized.

### 2026-12-11T19:25:22Z orchestrator (recommendation)
**Recommended:** confirm the plan and assumptions 1 to 7 as written, with one addition to S-0945 below.

**Why each holds:**

- **1 and 2, harnesses per project over a machine default.** ADR-0261 §3 already keeps `agent.harnesses` per project in the host configuration, with the host-wide entry as the fallback. The epic asks for exactly that: "not global for the machine", and "the same default that can be set at a machine level", named `Claude Code (Default)`.
- **3, providers retired.** The epic calls the Providers section "the incorrect way to manage things", used by no project. Refusing over silent migration matches how flai treats settings it cannot carry.
- **4, `enabled` beside the host action.** The epic asks for an enable/disable on each agent tile. The host action stays the operator's switch for the host.
- **5, the assistant.** A role behind its own host action, off by default, is how every strategic role runs. A per-run credential (ADR-0348) is how a run reaches the MCP server. S-0953's ADR records the grants it gets.
- **6, the pages.** The epic puts the Assistant page under Flow beneath Board and its configuration under Agents. `/workflow/<role>` is where the other agent pages live.
- **7, research first.** The epic asks for "pluggable into workflows", which needs a design before code.

**Addition to S-0945:** ADR-0261 §3's last bullet says providers stay host-wide. S-0945's ADR should refine ADR-0261 on that bullet as well as supersede ADR-0129. Its story agent can do that without changing the criteria.

**Proposal to add a story later:** agreed. The planner drafts the workflow agents' pages once S-0951's decision is on main.

**What follows once you confirm:** I finalize S-0953 to S-0956 under `finalize_drafts` (TH-1460 to TH-1463). S-0952 waits for S-0951 (TH-1459). I am finalizing S-0943, S-0944, and S-0945 now: they rest on assumptions 1 to 4, which the epic's own text settles.

**Alternative:** correct any numbered assumption here. The planner then revises the stories it shapes.

Source: design/adrs/0261-a-story-or-strategic-agent-that-names-no-harness-falls-back-after-the-project-s.md § 3. The host's agent settings are per project

### 2026-12-13T03:32:46Z orchestrator
Resolved: S-0955 was accepted
