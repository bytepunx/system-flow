---
id: T-4599
type: task
nature: remediation
title: The design and the guides say a send-back carries the step that lets the story's agent start, and I-0564 is closed
status: done
parent: S-1073
owner: alex
created: 2026-12-28T23:49:15Z
updated: 2026-12-29T22:45:27Z
transitions:
  - to: ready
    at: 2026-12-29T22:45:05Z
    by: system-flow
  - to: in-progress
    at: 2026-12-29T22:45:06Z
    by: system-flow
  - to: done
    at: 2026-12-29T22:45:27Z
    by: agent-S-1073
stream: S-1073
tags: [docs]
touches: [design/system/flai-cli.md, design/system/flaiover-dashboard.md, docs/users/flai.md, docs/users/flaiover.md, design/issues/I-0564-storyagentcanrun-s-reasons-tell-the-operator-to-run-flai-serve-enable-agent-and.md, design/issues/summary.md]
after: [T-4597, T-4598]
usage:
  source: log
  seconds: 21
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 33
      output: 1149
      cache_read: 254586
      cache_write: 11292
      cost: 0.1644
---
# T-4599 The design and the guides say a send-back carries the step that lets the story's agent start, and I-0564 is closed

## Work

- `design/system/flai-cli.md`: the three items that describe `StoryAgentCanRun` and `storyAgentCanRun` (the conflicted rebase back to review, `flai accept --lane <job>`, and the story's agent while the merger cannot run) say that it answers an error with the operator's action, and that the send-back's thread gives its words and carries that action before **Rebase and resolve**.
- `design/system/flaiover-dashboard.md`: § The guard says that it reads the literals of a function whose name ends in `CanRun`. The inventory gains a row for `StoryAgentCanRun`, with `settings.action` for `agent` and `agent.restart`, placed on S-1073, and the paragraph above its tables that says where the rows come from names it.
- `docs/users/flai.md`: the rebase and resolve item on conflicts neither can take, the paragraph on the actions its threads carry, and the acceptance's send-back say that the thread gives the reason and offers **Turn on agent** or **Restart the agent**.
- `docs/users/flaiover.md` § Action buttons: a paragraph of its own on a send-back whose agent cannot be started, saying which button shows and what flai serve does after it.
- Close the issue with `flai issue close I-0564 --reason` saying what fixed it, and tick no criterion you did not verify.

Describe the behaviour in the present tense, each in its own sentence or list item. Bump `updated` in each file.

It waits for T-4597 and T-4598, whose behaviour it describes.

## Done when

- Each document says what the code does, and none names `flai serve enable agent` or `flai serve agent restart` as the step for a send-back whose agent cannot be started.
- I-0564 is closed with a reason naming what fixed it, and `design/issues/summary.md` agrees with its folder.
- `flai check --strict` and the markdown lint pass on the changed paths.

## Notes

Drafted by planner-S-1073.
