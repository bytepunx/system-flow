---
id: T-5036
type: task
nature: remediation
title: An ADR says the merger takes a story's rebase merge only while its role file covers one
status: backlog
parent: S-1165
owner: alex
created: 2027-01-02T11:55:54Z
updated: 2027-01-02T11:55:54Z
transitions: []
stream: S-1165
tags: [cli]
touches: [design/adrs/README.md]
---
# T-5036 An ADR says the merger takes a story's rebase merge only while its role file covers one

## Work

It waits for no task: the others build what it decides.

Write an ADR with `flai adr new` that refines ADR-0400, whose §1 and §6 say when the merger can run on a story's rebase merge and what each place does while it cannot. Take its facts from I-0607: in authstar, whose merger role file was template 1.1.90's, a run ended after 14 seconds with all three blocks open. It decides:

- **When a role file covers a story's rebase merge.** The project's own merger role file covers it while its `files` name `.flai-cache/worktrees/`. The baseline flai carries covers it, so a project that lacks the file, or whose file does not parse, is covered, since `roles.Builtin` then runs the baseline.
- **What happens when it does not.** The merger cannot run on a story's rebase merge, as while `rebase-merge` is off. The stop goes to the story's agent (ADR-0400 §6, ADR-0401 §3), and an open merge the merger can no longer settle stalls (ADR-0428 §1). The merger still merges a template upgrade session, which is how such a project gets the newer file.
- **What `flai check` says.** An advisory finding, `roles.rebase-merge`, on a merger role file that is there, parses, and does not cover one. `--strict` passes over it, since only a template upgrade clears it.
- **How the story's agent learns that a run ended.** The `agent` event of a merger run on a story's merge is on that story, and its `why` says what the run left: the blocks with no decision, which the story's agent settles, and the blocks left open with a note, which wait for the operator.

Give as alternatives considered: running flai's baseline in place of the project's older file, which would drop the project's own rules without a word; and reading the template version from `system-flow.lock.yaml`, which says nothing of a file the project kept at an upgrade.

Accept the ADR with `flai adr accept`, and let flai write the index, `design/adrs/README.md`.

## Done when

- [ ] An accepted ADR that refines ADR-0400 decides the four points, names I-0607 as what led to it, and gives the alternatives with the reason each was declined.
- [ ] `design/adrs/README.md` lists it, and `flai check --strict` passes.

## Notes
