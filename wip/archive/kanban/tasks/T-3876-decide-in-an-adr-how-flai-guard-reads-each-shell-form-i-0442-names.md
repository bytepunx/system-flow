---
id: T-3876
type: task
nature: improvement
title: Decide in an ADR how flai guard reads each shell form I-0442 names
status: done
parent: S-0919
owner: alex
created: 2026-12-09T05:07:26Z
updated: 2026-12-09T23:17:45Z
transitions:
  - to: ready
    at: 2026-12-09T23:17:11Z
    by: agent-S-0919
  - to: in-progress
    at: 2026-12-09T23:17:12Z
    by: agent-S-0919
  - to: done
    at: 2026-12-09T23:17:45Z
    by: agent-S-0919
stream: S-0919
tags: [adr, guard, security]
touches: [design/adrs/README.md]
usage:
  source: log
  seconds: 33
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 8
      output: 4116
      cache_read: 518188
      cache_write: 24316
      cost: 0.3255
---
# T-3876 Decide in an ADR how flai guard reads each shell form I-0442 names

## Work

Write an ADR with `flai adr new` that decides how `flai guard` reads each of the four forms I-0442 names, before any code changes. It changes what `docs/users/flai.md` § Sub-agents says today, that a command hidden on purpose, in a variable or with a backslash in its name, gets past the guard, and refines ADR-0060 and ADR-0143.

Start from the proposal under the story's `### Planning`, one remedy per form:

- A substitution inside double quotes is split into commands, as outside quotes.
- A backslash outside single quotes is removed, as the shell's quote removal does.
- A program in a variable: the literal values the line assigns are substituted, and under a role's rules a program word still an expansion is refused.
- A script piped, redirected, or named to a shell, or a file under the temporary folder run as a program: read where the guard can see it, and under a role's rules refused where it cannot. The checkout's committed scripts under `scripts/` pass as today.
- `-h` and `--help` pass a flai command over only where they stand as a flag, not as a flag's value.

Weigh the two fail-closed rules against the lines agents run in good faith: the commands `guard_test.go` allows, and a sample of Bash lines from recent served transcripts. Say for each whether it applies to sub-agents, strategic roles, and a story's agent alike, and what the refusal tells the agent to write instead. Accept the ADR when the decision follows from I-0442 and the ADRs it refines. Ask the operator on a thread on the story when a rule would refuse a story's agent a line it runs today. The tasks after this one build what it decides.

## Done when

- An ADR under `design/adrs/` states the remedy for each of the four forms, who each fail-closed rule applies to, and what each refusal says.
- The ADR index is regenerated and `flai check --strict` is clean.

## Notes
