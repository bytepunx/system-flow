---
id: E-0040
type: epic
nature: feature
title: "Configure the story's agent through data files: its prompts, sub-agents, grants, starts, and task loop"
status: in-progress
owner: alex
created: 2026-12-17T20:58:06Z
updated: 2027-01-02T11:38:59Z
transitions:
  - to: ready
    at: 2027-01-02T09:13:41Z
    by: orchestrator
  - to: in-progress
    at: 2027-01-02T11:38:59Z
    by: agent-S-0997
tags: [cli, template, conventions]
touches: [flai/internal/harness, flai/internal/roles, flai/internal/guard, flai/internal/serve, flai/internal/taskdone, design/workflows/roles, template/root/design/workflows/roles, template/root/.claude/agents, design/adrs]
usage:
  source: sum
  seconds: 1361
  priced_by: harness
  turns:
    - day: 2027-01-02
      ceremony: 2
      work: 54
  subagents:
    - type: cold-reader
      runs: 1
      calls: 0
      cost: 0
      last: 2027-01-02T12:05:48Z
    - type: general-purpose
      runs: 1
      calls: 41
      cost: 3.2444
      last: 2027-01-02T11:40:12Z
    - type: verifier
      runs: 4
      calls: 23
      cost: 1.3829
      last: 2027-01-02T12:05:04Z
  models:
    - model: claude-opus-5-5
      input: 208
      output: 106954
      cache_read: 16882166
      cache_write: 507940
      cost: 8.8085
    - model: claude-sonnet-5-6
      input: 60
      output: 32944
      cache_read: 1729886
      cache_write: 352151
      cost: 1.3829
  strategic:
    - kind: planner
      seconds: 20702
      estimated: true
      models:
        - model: claude-haiku-5-5
          input: 236
          output: 135179
          cache_read: 12956286
          cache_write: 549649
          cost: 1.0313
        - model: claude-opus-5-5
          input: 1730
          output: 445959
          cache_read: 131923565
          cache_write: 2246426
          cost: 53.2819
        - model: claude-opus-5-6
          input: 923
          output: 567320
          cache_read: 78015452
          cache_write: 4814287
          cost: 64.9054
    - kind: orchestrator
      seconds: 3976
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 671
          output: 4646
          cache_read: 22040682
          cache_write: 3881375
          cost: 9.5062
        - model: claude-opus-5-6
          input: 539
          output: 3622
          cache_read: 22399123
          cache_write: 4743079
          cost: 34.3069
        - model: claude-sonnet-5-5
          input: 6
          output: 43
          cache_read: 46987
          cache_write: 37985
          cost: 0.0715
        - model: claude-sonnet-5-6
          input: 60
          output: 353
          cache_read: 2565124
          cache_write: 466065
          cost: 1.5293
    - kind: delegate
      seconds: 631
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 84
          output: 324
          cache_read: 6666627
          cache_write: 975078
          cost: 6.9539
cost_of_delay:
  inputs:
    time_lost_per_cycle: 10h
    by: orchestrator
    at: 2027-01-02T09:06:23Z
---
# E-0040 Configure the story's agent through data files: its prompts, sub-agents, grants, starts, and task loop

## Outcome

A project changes how its stories are worked by editing files under `design/workflows/`, in a story the operator accepts, with no flai release. The front matter of those files is the structured part; their bodies, and the conventions, are the unstructured part.

Today the strategic roles are files (ADR-0207, ADR-0236, ADR-0250) and so is the board (ADR-0301), but the story's agent, the agent that does the work, is Go:

- every prompt it gets is a format string in `flai/internal/harness/harness.go` (`Prompt`, `rules`, `closeTasks`, `outside`, `instance`, `shared`, `answeredStep`), and ADR-0250's Consequences keep it there;
- its sub-agents are the static `explorer.md` and `verifier.md` the template copies into `.claude/agents/`, for Claude Code alone;
- what it and its sub-agents may do is the guard's Go (ADR-0060), and even a grant to a role file needs Go rows (D-0689);
- when `flai serve` starts or resumes it, and the steps `task_done` runs, are Go.

When this epic is done:

1. **A story role file.** `design/workflows/roles/story.md` is a built-in role file in ADR-0207's format: front matter for the definition, grants, triggers, and loop; a body that is the definition's prompt, with the baseline marker and `## Project additions`. flai carries its baseline embedded and the template ships it, held equal by the baseline test (D-0433). A project without the file runs the baseline.
2. **Every prompt the story's agent gets is rendered from it.** Each situation `flai serve` starts or resumes it in, today's branches of `Prompt` (first start, restart, auto-restart, restart after a usage limit, a thread answered, a message from another story, sent back by flai, sent back by hand, commit-only, a formula instance, in a container or on the host), is a `text/template` over documented fields: story, worktree, branch, thread, the state it was sent back from, formula, container, shares, and the like. `harness.go` computes the fields and holds no prompt text. `flai check` reports a template that does not parse, or names an unknown field or situation.
3. **The baseline is today, exactly.** For every situation the baseline file renders byte for byte what flai sends today, and a test proves it, so a project with no file sees no change.
4. **Sub-agents are role files.** The explorer and the verifier, and any sub-agent a project defines for its story's agent, are role files (`explore.md`, `verify.md`) whose harness definitions flai generates into `.flai-cache/agents/`, as ADR-0236 does for the strategic roles, for each harness flai drives. The static `.claude/agents` copies give way to links. The story role names the sub-agents it may hand work to.
5. **What it may do is data, above a floor.** The story role's and each sub-agent's `tools`, `commands`, and `files` say what the guard allows, under conditions flai implements, as a strategic role's do. A floor stays in Go that no file loosens (choice 3 below).
6. **When it starts is data.** The story role's `trigger` names the events on which `flai serve` starts or resumes a story's agent (the pull, a thread answered, a message, a send back, a restart with work left), from a vocabulary flai implements. Its default for `auto_restarts` is there too, with the manifest's `agent.auto_restarts` over it.
7. **Its task loop is structured data.** The steps `task_done` runs (commit, sync, move, log, widen touches, check, inbox) and the hand-off before review are named in the story role's front matter, from a vocabulary flai implements, in an order `flai check` validates, with today's as the baseline.
8. **More than one story role.** A project may define further story roles, `design/workflows/roles/<name>.md` with `role: story`, and choose which one works a story (choice 4). `story` is the default. `flai role list`, `item_get`, and the dashboard show the role working each story.
9. **One source for each rule.** Text that both a convention and today's Go prompts carry, such as recording issues, ticking criteria, and asking on threads, is kept once, in the convention or the role body.
10. **Changed like the board.** These files are code the operator runs (`design/workflows/README.md`, ADR-0301 §7): a story that changes them is accepted by the operator alone, and no role's `files` may name them. `flai upgrade` treats them as the ADR decides (choice 2).
11. **Documented.** `design/workflows/roles/README.md` describes the story role, its situations, fields, triggers, and loop vocabulary; a runbook, `docs/operators/runbooks/change-the-story-agent.md`, says how to change each part; `design/system/` and `docs/users/` follow.

End to end: a project's own `story.md`, changed in a story, changes what a story's agent is told, which sub-agents it has, what the guard allows it, when `flai serve` starts it, and what `task_done` does, with no flai release; and a project without the file behaves as today.

## Stories
- S-0997 An ADR makes the story's agent and its sub-agents built-in role files, and settles the epic's six choices with the operator
- S-0998 Every prompt the story's agent gets is rendered from a baseline story role file, byte for byte as today
- S-0999 A project adds to what its story's agent is told, per situation, below the marker, and flai role list, show, and definition cover the story role
- S-1000 The story role and sub-agent role files are changed like the board: flai upgrade treats them as the ADR decides, and a story that changes them is accepted by the operator alone
- S-1001 The explorer and the verifier are role files whose definitions flai generates, and the story role names the sub-agents it may hand work to
- S-1002 flai guard reads what the story's agent and its sub-agents may do from their role files, above a floor no file loosens
- S-1003 flai serve starts and resumes a story's agent on the events its story role's trigger names, with the role's auto_restarts under the manifest's
- S-1004 task_done runs the steps its story role's loop names, in an order flai check validates, with today's as the baseline
- S-1005 A project defines more than one story role and chooses which works a story, shown in flai role list, item_get, and the dashboard
- S-1006 Text that both a convention and the story role's prompts carry is kept once, in the convention or in the role's body
- S-1007 A project's own story role changes its story agent end to end with no flai release, and a runbook says how to change each part

## Notes

### Proposed stories

In order. Each leaves a project with no file behaving as today.

1. The ADR: the story's agent and its sub-agents are built-in role files. It refines ADR-0207, ADR-0236, ADR-0250, and ADR-0060, and settles the choices below with the operator on a thread.
2. The baseline `story.md`, embedded in flai and shipped in the template. Every story prompt is rendered from it, `harness.go` keeps the fields alone, a test checks every situation byte for byte, and `flai check` validates the file.
3. A project's additions to the story role, per situation, below the marker. The upgrade rule, `flai role list` and `flai role definition` for the story role, and the runbook.
4. `explore.md` and `verify.md` as role files with generated definitions, replacing the static `.claude/agents` copies in the template and here; `flai check` reports `roles.definition` for them.
5. The guard reads the story role's and sub-agents' grants from their files, above the floor, with refusal texts that name the file. A new grant then needs no Go rows (D-0689).
6. The story role's triggers and `auto_restarts`, read by `flai serve`'s story launcher.
7. `task_done`'s steps and the review hand-off as a vocabulary in the story role's front matter.
8. Several story roles, chosen per story, shown on the dashboard and in `item_get`.
9. Text that conventions and prompts both carry is kept once; the end-to-end test of the outcome.

### Choices for the operator (for the ADR)

1. **Situations.** One `start` template with a `.Situation` field, or a `starts:` mapping with one template per situation. Recommended: the mapping, so each situation reads on its own and a project overrides one.
2. **Upgrade.** `story.md` and the sub-agents' files follow `board.md`'s rule (added when missing, never changed afterwards, `flai upgrade` says when the baseline moved), or the built-in roles' rule (the template's front matter replaces the project's, keeping `topics` and the additions). Recommended: `board.md`'s, since the point is that the project controls them.
3. **The guard's floor.** Recommended: no file loosens the refusals of acceptance, push and publish, protected paths, writes under `.claude/`, kluster outside its tools, or a sub-agent's changes to items, threads, conversations, and history (ADR-0059, ADR-0060).
4. **Choosing a story role.** By the manifest (nature or tags to role), by a `role` field on the story or its epic, or both. Recommended: both, the item's field over the manifest's mapping.
5. **The task loop.** Recommended: commit, sync, move, and widen touches stay fixed, since holds, overlaps, and the board rely on them; log, check, and inbox may be left out or reordered.
6. **A sub-agent's model.** Recommended: it stays in the manifest's `agent.roles`, over the file's `definition.model`, as ADR-0236 puts the role's agent's model over the file's.

### Not in this epic

The assistant's analysis of 2026-12-17 found more of the SDLC in Go than the story's agent. This epic leaves it as it is:

- the board's rule and effect vocabularies and what each does (ADR-0301 chose that);
- the acceptance gate and the merge queue;
- the item types and natures (ADR-0003);
- the story body's and the narrative's sections, branch and commit names;
- the planning and release formulas, the metrics contract, and the prime pack's shares.

Each could be a later epic.
- 2027-01-02T09:13:41Z: moved to ready: follows S-0997, which moved to ready
- 2027-01-02T11:38:59Z: moved to in-progress: follows S-0997, which moved to in-progress
