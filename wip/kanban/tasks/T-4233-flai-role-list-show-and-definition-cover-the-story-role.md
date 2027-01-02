---
id: T-4233
type: task
nature: feature
title: flai role list, show, and definition cover the story role
status: backlog
parent: S-0999
owner: alex
created: 2026-12-17T21:11:58Z
updated: 2027-01-02T09:16:05Z
transitions: []
stream: S-0999
tags: [cli]
touches: [flai/cmd/role.go, flai/cmd/role_test.go, flai/internal/roles/definition.go, flai/internal/roles/definition_test.go, docs/users/flai-reference.md]
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: orchestrator
      seconds: 9
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 5
          output: 35
          cache_read: 177069
          cache_write: 44505
          cost: 0.0817
---
# T-4233 flai role list, show, and definition cover the story role

## Work

Make `newRoleListCmd` and `newRoleShowCmd` in `flai/cmd/role.go` list the story role with its situations, and `newRoleDefinitionCmd` print its definition, from the project's file or the baseline. Waits for no task: it reads the story role S-0998 parses, and shares no path with the additions.

## Done when

- `flai role list`, `flai role show story`, and `flai role definition story` print the story role, and `role_test.go` covers each.
- `role_test.go` covers a project with no `story.md`, which prints the baseline's, and one whose file does not parse, which is refused with the file named.

## Notes

- Re-planned by planner-S-0999 on 2026-12-23: `flai/internal/roles/definition.go` and `definition_test.go` added to the touches. `a.roleDefinition` in `role.go` builds every definition with `roles.Generate(r Role)`, which takes a strategic role, and S-0998 keeps the story role out of `roles.Baseline` and `roles.Load`. So the story role's definition needs a generator of its own beside `Generate`, in the shape S-0997's ADR gives it. `printRole` likewise takes a `roles.Role`, so the story role needs a printer of its own in `role.go`.
- Its prompt is the story role's body as S-0998's parser returns it. T-4232 makes that body leave out the situations' additions, and its test proves it, so the two tasks still share no path.
- `flai role definition --write` with no name still writes only the strategic built-in roles: no `.claude/agents/story.md` is generated, since the story's agent is the session itself.
- Planner (planner-S-0999, 2026-12-29):
  - `TestRoleList` and `TestRoleShow` hold a project with no role files to `no roles`, to `[]` with `--json`, and to `no role that loads`. With the baseline's story role always listed, all three change, and so do the commands' help texts that say so.
  - `flai role list` leaves a file that does not load out and names it on stderr. Keep that for a `story.md` that does not parse, and list the other roles. `flai role show story` and `flai role definition story` refuse it, naming the file.
  - `--json` gives an array of `roles.Role` today. Give the story role `name`, `role`, and `path` under the same keys, with its situations beside them, so that a reader of the array needs no second case.
- Planner (planner-S-0999, 2027-01-02):
  - **A name this flai does not know** does not refuse `story.md` (TH-1536, for S-0997's ADR). The three commands print the role, and name on stderr what S-0998's reader passed over. Only a file broken in another way is refused, or left out of the list. Test both.
  - **Which copy they read.** The commands read the checkout they run in, as they do for every role. An agent's start reads the main branch's copy (TH-1534, for S-0997's ADR). Say so in the commands' help, so that nobody takes an edit that is not on main yet for what the agent is told.
  - **`roles.Prompt` does not cut a situation's addition.** It cuts only an exact `### Start prompt`. Give it the body S-0998's parser returns, never the file's raw body, or every addition stays in the definition.
