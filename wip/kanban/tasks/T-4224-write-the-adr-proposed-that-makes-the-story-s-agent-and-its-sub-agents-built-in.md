---
id: T-4224
type: task
nature: feature
title: Write the ADR, proposed, that makes the story's agent and its sub-agents built-in role files
status: backlog
parent: S-0997
owner: alex
created: 2026-12-17T21:07:23Z
updated: 2026-12-29T22:17:30Z
transitions: []
stream: S-0997
tags: [conventions]
touches: [design/adrs/README.md]
---
# T-4224 Write the ADR, proposed, that makes the story's agent and its sub-agents built-in role files

## Work

Write the ADR with `flai adr new`, status proposed. It refines ADR-0207, ADR-0236, ADR-0250, and ADR-0060. It covers the story role file's fields, situations, and template fields; the sub-agent role files and their generated definitions; the grant, trigger, and task loop vocabularies and the guard's floor; how a story role is chosen; how upgrade and acceptance treat the files; and the baseline. Read `flai/internal/harness/harness.go` (`Prompt`, its `why` switch, and `Request`) for the situations and fields, and `flai/internal/roles/start.go` for how a strategic role's `start` is rendered today. Name too what `Prompt` and the launcher gained after the epic was written:

- a send back on the operator's reply (`SentBack.RepliedIn`), a reply on any thread on a story in progress (`Replied`, ADR-0407 §3), and a rebase that stopped while the story waits in review (`Stays`, ADR-0401 §3), saying for each which trigger entry it falls under;
- who reviews the diff before the move to review (`review`, ADR-0405): the verifier, the agent itself with the verifier off or with no sub-agents, or nobody for a formula's instance.

In choice 2, ask whether the operator-only rule covers the story role and sub-agent files alone or every file under `design/workflows/`. Recommend every file, which I-0514 asks for. In choice 3, name beside the epic's list what the guard refuses in Go today: `flai criteria waive` and `unwaive` (ADR-0379), the host's configuration, and a call under another agent's name (ADR-0143). In choice 5, recommend that the close-out, the review of the diff (ADR-0405), and the evidence at the branch's head (ADR-0404) stay fixed in the hand-off before review.

Write each of the six choices in E-0040's Notes under `Choices for the operator`, with the recommendation first. Waits for no task.

## Done when

- The ADR is in `design/adrs/`, status proposed, with every section the story's criteria 1 to 5 and 7 name.
- `flai check --strict` passes.

## Notes

Added by planner-S-0997 on 2026-12-29, from `harness.go` and the plans of the stories that read this ADR.

Situations and fields that neither criterion 2's list nor the Work names:

- A story begun on another host (`Begun`), and the operator's own start, plain or past a hold or a full limit (`Started`, `Past`).
- What varies inside a situation: shares (`Shares`, ADR-0134), outside folders (`Outside`, ADR-0289), and sub-agents turned off (`DisabledRoles`, ADR-0372).
- Whether a situation carries the whole workflow. A new session does; a resumed one keeps its first prompt and gets only `rules` (D-0810).
- The probe (`Probe`) works no story. Say whether its prompt stays in Go.

Points the later stories assume and this ADR decides:

- **S-0999:** the heading under `## Project additions` that adds to one situation.
- **S-0998, S-1001:** whether `story.md`, `explore.md`, and `verify.md` stay out of the strategic roles' list (`roles.Load`, `roles.Baseline`), as both stories assume.
- **S-1001:** `agent.roles.<role>.enabled: false` still turns a sub-agent off over the story role's list, in a story's session alone (ADR-0372 §4, TH-1533).
- **S-1003:** the order of the restart limit. It assumes the manifest, the project's `story.md`, the host, then the baseline's 2.
- **S-1002, S-1005:** which copy flai and the guard read. Recommend the main checkout's, since an agent may edit the copy in its worktree.
- **A project's file that does not parse.** A strategic role then runs the baseline (`roles.Builtin`), which could grant a story's agent more than the project's file does. Recommend refusing the start, naming the file, and holding a session under way to the guard's floor.

TH-1721 asks who may change which role works a story. It is not settled yet. Read its answer before writing choices 3 and 4. With no answer, put its recommendation to the operator in those choices: the operator alone, for the item's `role` field, a direct edit of that line, and the manifest's mapping.
