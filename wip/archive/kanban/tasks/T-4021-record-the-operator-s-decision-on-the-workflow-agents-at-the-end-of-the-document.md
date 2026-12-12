---
id: T-4021
type: task
nature: research
title: Record the operator's decision on the workflow agents at the end of the document
status: done
parent: S-0951
owner: alex
created: 2026-12-11T19:15:00Z
updated: 2026-12-12T07:27:05Z
transitions:
  - to: ready
    at: 2026-12-12T07:26:42Z
    by: agent-S-0951
  - to: in-progress
    at: 2026-12-12T07:26:45Z
    by: agent-S-0951
  - to: done
    at: 2026-12-12T07:27:05Z
    by: agent-S-0951
stream: S-0951
tags: [cli]
touches: [design/system/workflow-agents.md]
after: [T-4020]
usage:
  source: log
  seconds: 20
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 10
      output: 4177
      cache_read: 1290081
      cache_write: 72350
      cost: 0.9204
---
# T-4021 Record the operator's decision on the workflow agents at the end of the document

## Work

Once the operator answers the story's thread, write a Decision section at the end of `design/system/workflow-agents.md` with what they chose, the names, and the stories to build, citing the thread. Waits for T-4020, whose thread the decision answers.

## Done when

The Decision section records the operator's answer and the markdown tier passes under `flai test` on the document.

## Notes
