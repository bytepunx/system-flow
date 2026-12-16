---
id: T-4126
type: task
nature: remediation
title: Render the assistant's current definition on every turn, in an old session as in a new one
status: done
parent: S-0975
owner: alex
created: 2026-12-16T15:26:05Z
updated: 2026-12-16T15:48:35Z
transitions:
  - to: ready
    at: 2026-12-16T15:39:02Z
    by: agent-S-0975
  - to: in-progress
    at: 2026-12-16T15:39:02Z
    by: agent-S-0975
  - to: done
    at: 2026-12-16T15:48:35Z
    by: agent-S-0975
stream: S-0975
tags: [cli]
touches: [flai/internal/harness/adapters.go, flai/internal/harness/harness_test.go, flai/internal/serve/assistant_test.go]
after: [T-4125]
usage:
  source: log
  seconds: 573
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 199
      output: 3088
      cache_read: 526429
      cache_write: 28022
      cost: 0.3919
---
# T-4126 Render the assistant's current definition on every turn, in an old session as in a new one

## Work

Waits for T-4125, whose trial found the cause and the fix: claude-code records the system prompt on a session's first request and sends that record on every resume, whatever `--agents`, `--agent`, or `--append-system-prompt` a later launch passes. `--system-prompt-snapshot off` renders it fresh from what the launch passes, in the same session.

- The claude-code `Start` in `flai/internal/harness/adapters.go` passes `--system-prompt-snapshot off` for the role `assist`, on every turn, first or resumed, and for no other agent.
- The session, the resume, and the conversation's file stay as they are. No digest is recorded, since no turn has to know whether the definition changed. A conversation from before this change needs nothing either.

## Done when

- Every turn of the assistant is started with the flag, and a later one still resumes the conversation's session. No other agent is started with it.
- A turn after the role file changed is given the file as it is then, with the conversation's session and messages kept.
- `flai test` passes on the paths changed.

## Notes
