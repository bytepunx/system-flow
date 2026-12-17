---
id: T-4202
type: task
nature: remediation
title: The design and the users' guide say the guard reads a role's permissions from the project's manifest with the baseline role file too, and names it when one is off
status: done
parent: S-0980
owner: alex
created: 2026-12-17T08:35:47Z
updated: 2026-12-17T09:47:19Z
transitions:
  - to: ready
    at: 2026-12-17T09:46:55Z
    by: agent-S-0980
  - to: in-progress
    at: 2026-12-17T09:46:55Z
    by: agent-S-0980
  - to: done
    at: 2026-12-17T09:47:19Z
    by: agent-S-0980
stream: S-0980
tags: [docs]
touches: [design/system/strategic-agents.md, docs/users/flai.md]
after: [T-4197, T-4199]
usage:
  source: log
  seconds: 24
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 14
      output: 2730
      cache_read: 1447401
      cache_write: 40638
      cost: 0.6318
---
# T-4202 The design and the users' guide say the guard reads a role's permissions from the project's manifest with the baseline role file too, and names it when one is off

## Work

Write down what T-4197 and T-4199 changed, in the present tense and with no story list.

- `design/system/strategic-agents.md`, section "Credential and permissions" under "The assistant (S-0953)". Its bullet "The guard" should say three things. The guard reads `roles.assistant.permissions` from the manifest of the turn's project, whether the project has its own role file or the role is held to flai's baseline file. That is the manifest the turn's note reads, so the note and the guard agree. A refusal for a setting that is off names that manifest. Also check the section "What a turn follows (S-0975)": its bullet "The permissions" says the guard decides. Change it only if it no longer matches what the guard does.
- `docs/users/flai.md`, where it describes the assistant's permissions under `roles.assistant.permissions`. Say that a refusal names the manifest it read the setting from, and that a project with no assistant role file of its own is held to the same settings.

It waits for T-4197 and T-4199, whose behaviour it describes.

## Done when

- Both documents describe the guard as T-4197 and T-4199 left it, and neither names a story in backlog or ready.
- `flai test design/system/strategic-agents.md docs/users/flai.md` passes the markdown lint.

## Notes

Drafted by planner-S-0980.
