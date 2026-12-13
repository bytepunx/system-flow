---
id: T-4032
type: task
nature: feature
title: Describe the assistant in the strategic agents design, the user guide, the command reference, and the settings index
status: done
parent: S-0953
owner: alex
created: 2026-12-11T19:15:59Z
updated: 2026-12-13T01:01:27Z
transitions:
  - to: ready
    at: 2026-12-13T00:55:31Z
    by: agent-S-0953
  - to: in-progress
    at: 2026-12-13T00:55:31Z
    by: agent-S-0953
  - to: done
    at: 2026-12-13T01:01:27Z
    by: agent-S-0953
stream: S-0953
tags: [cli]
touches: [design/system/strategic-agents.md, docs/users/flai.md, docs/operators/settings.md, docs/operators/runbooks/backup.md]
after: [T-4035]
usage:
  source: log
  seconds: 356
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 288
      output: 31227
      cache_read: 5541639
      cache_write: 252179
      cost: 3.1319
---
# T-4032 Describe the assistant in the strategic agents design, the user guide, the command reference, and the settings index

## Work

Give the assistant a section of its own in `design/system/strategic-agents.md`, linking ADR-0373: its role file and the project's prompt below the marker, its conversations and where they are kept, its turns and sessions, its credential and permissions, and its host action. Describe `flai assistant` in `docs/users/flai.md`, describe `assistant.agent` and the `assistant` host action in prose in `docs/operators/settings.md` where its rows need it, and list `~/.flai/serve/assistant/` in the backup runbook. Waits for T-4035, whose commands it describes, and through it for T-4031.

## Done when

The settings-index and markdown tiers pass under `flai test` on the documents, and the story's last criterion is met.

## Notes
