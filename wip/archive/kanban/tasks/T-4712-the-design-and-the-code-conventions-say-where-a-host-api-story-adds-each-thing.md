---
id: T-4712
type: task
nature: improvement
title: The design and the code conventions say where a host API story adds each thing, and I-0551 is closed
status: done
parent: S-1092
owner: alex
created: 2026-12-30T12:44:49Z
updated: 2026-12-30T16:56:31Z
transitions:
  - to: ready
    at: 2026-12-30T16:56:19Z
    by: agent-S-1092
  - to: in-progress
    at: 2026-12-30T16:56:19Z
    by: agent-S-1092
  - to: done
    at: 2026-12-30T16:56:31Z
    by: agent-S-1092
stream: S-1092
tags: [cli, dashboard]
touches: [design/system/flai-cli.md, design/system/flaiover-dashboard.md, design/conventions/code-quality.md, design/issues/I-0551-every-host-api-story-appends-to-the-same-last-lines-of-writetables-required.md, design/issues/summary.md]
after: [T-4711]
usage:
  source: log
  seconds: 12
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 209
      output: 2376
      cache_read: 289060
      cache_write: 22597
      cost: 0.2719
---
# T-4712 The design and the code conventions say where a host API story adds each thing, and I-0551 is closed

## Work

Waits for T-4711, whose test is the evidence the issue is closed on, and through it for every change this describes.

- `design/system/flai-cli.md`, "Actions a message carries": the paragraphs "The type" and "The check against the host API" describe `Examples()` and `writeTables` as lists in an order. Say how each is put together now. Correct each sentence on a method that says `METHOD_RELEASES` names its release.
- `design/system/flaiover-dashboard.md`: three passages name `METHOD_RELEASES`, on the actions route, on the need of a newer flai, and on the assistant's methods. Name the one table. Say that the methods a banner lists come in order of name.
- `design/conventions/code-quality.md`, below the marker: one item saying how a list that several stories add to is kept here, linking the ADR of T-4705, and where a story that adds a host API method puts each part. Do not change the baseline.
- Close the issue with `flai issue close I-0551 --reason "<what fixed it>"`, naming the ADR, the tasks, and the commits, and the conflict that stays possible. The command writes the issue's file and `design/issues/summary.md`.

## Done when

- No document under `design/system` or `docs` names `METHOD_RELEASES`, and each passage above says what the code does.
- The convention's item names each place a host API story adds to, so that an agent finds them without D-0612.
- I-0551 is closed with a reason that names what fixed it and the test that reproduces it.
- `flai check --strict` and the markdown lint are clean for the story.

## Notes
