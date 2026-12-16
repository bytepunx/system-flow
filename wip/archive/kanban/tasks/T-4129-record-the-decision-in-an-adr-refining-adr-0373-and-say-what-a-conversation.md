---
id: T-4129
type: task
nature: remediation
title: Record the decision in an ADR refining ADR-0373 and say what a conversation does after an upgrade
status: done
parent: S-0975
owner: alex
created: 2026-12-16T15:26:33Z
updated: 2026-12-16T16:02:43Z
transitions:
  - to: ready
    at: 2026-12-16T16:01:48Z
    by: agent-S-0975
  - to: in-progress
    at: 2026-12-16T16:01:48Z
    by: agent-S-0975
  - to: done
    at: 2026-12-16T16:02:43Z
    by: agent-S-0975
stream: S-0975
tags: [cli]
touches: [design/adrs/README.md, design/system/strategic-agents.md, docs/users/flai.md, design/adrs/0384-every-turn-of-the-operator-s-assistant-resumes-its-conversation-s-session-with.md]
after: [T-4127]
usage:
  source: log
  seconds: 55
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 322
      output: 4990
      cache_read: 850576
      cache_write: 45277
      cost: 0.6332
---
# T-4129 Record the decision in an ADR refining ADR-0373 and say what a conversation does after an upgrade

## Work

Waits for T-4127: it records what T-4126 and T-4127 built. It shares no path with T-4128 and runs beside it.

- Write the ADR with `flai adr new`, refining ADR-0373 § 4: every turn renders the assistant's current definition in the conversation's own session, why, and the trial T-4125 ran with its outcome, beside the alternatives it rejected. Also record that every turn is told its permissions.
- `design/system/strategic-agents.md`, under § The assistant (S-0953): § How a turn runs says what a later turn follows and why. § Credential and permissions names the note each turn gets.
- The adapters. Only claude-code runs the assistant: the container and opencode adapters refuse the role `assist`. The `command` harness starts the operator's command with no message, no session, and no note, and its turn ends as failed (D-0755). Write that difference down.
- `docs/users/flai.md`, § Talking to the assistant: what an existing conversation does after a `flai upgrade` or an edit of the role file, that each turn knows the permissions on and those allowed for its message, and the Claude Code version it needs.

## Done when

- The ADR is accepted, refines ADR-0373, and is listed in `design/adrs/README.md`.
- `design/system/strategic-agents.md` and `docs/users/flai.md` say what a conversation does after an upgrade, and the first names each adapter's difference.
- `flai check --strict` and the markdown lint pass on the changed documents.

## Notes
