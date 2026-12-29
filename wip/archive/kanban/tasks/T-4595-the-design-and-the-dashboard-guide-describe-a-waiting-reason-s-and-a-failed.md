---
id: T-4595
type: task
nature: remediation
title: The design and the dashboard guide describe a waiting reason's and a failed start's buttons, and I-0563 is closed
status: done
parent: S-1072
owner: alex
created: 2026-12-28T23:44:53Z
updated: 2026-12-29T09:01:53Z
transitions:
  - to: ready
    at: 2026-12-29T09:01:15Z
    by: system-flow
  - to: in-progress
    at: 2026-12-29T09:01:16Z
    by: system-flow
  - to: done
    at: 2026-12-29T09:01:53Z
    by: agent-S-1072
stream: S-1072
tags: [cli, dashboard]
touches: [design/system/flai-cli.md, design/system/flaiover-dashboard.md, docs/users/flaiover.md, design/issues/I-0563-the-launcher-s-waiting-text-is-one-string-so-the-step-it-names-for-a-story-such.md, design/issues/summary.md]
after: [T-4593, T-4594]
usage:
  source: log
  seconds: 37
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 55
      output: 3091
      cache_read: 574417
      cache_write: 42452
      cost: 0.4379
---
# T-4595 The design and the dashboard guide describe a waiting reason's and a failed start's buttons, and I-0563 is closed

## Work

Describe what the other tasks built, in the present tense:

- `design/system/flai-cli.md`, under "Actions a message carries (ADR-0402)": a paragraph of its own, **On a waiting reason and a failed start**. It says what `waits` holds, which reasons carry an action, that a story's failed run records its error's actions, and how `agent.status` serves both.
- The same document's text under "An agent refusal's actions", which S-1056 writes, says that `agents.json` records only words and that the launcher's reason and a failed held start only name **Retry**. Correct both sentences. S-1071 changes the text there on `failedActs`, so touch no other sentence.
- `design/system/flaiover-dashboard.md`: the paragraphs "Agents started by flai (S-0079)" and "Each story's agent (S-0104)" say where a reason's and a failed start's buttons show, and when the story's page leaves one out for **Retry** or **Start agent**. The first says today that no button on the notice acts on the agent: correct it.
- Its inventory rows B46 and B125 name the button and S-1072.
- `docs/users/flaiover.md`: the board's paragraph **Agents** says that a waiting reason and a failed start show their steps as buttons, on the notice and on the story's page, with a link to [Action buttons].

Then close the issue with `flai issue close I-0563 --reason "<what fixed it>"`, naming S-1072, and commit the issue's file and `design/issues/summary.md`.

It waits for T-4593 and T-4594, since it describes what every other task built and the issue closes only once they are done.

## Done when

- Each document above says what the code does, and none says that the launcher's reason or a failed run's error carries no action.
- `design/issues/summary.md` no longer lists I-0563, and its file has status closed with the reason.
- `flai check --strict` and the markdown lint pass.

## Notes

Drafted by planner-S-1072.
