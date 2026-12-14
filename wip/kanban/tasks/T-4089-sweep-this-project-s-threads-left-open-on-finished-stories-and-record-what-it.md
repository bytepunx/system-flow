---
id: T-4089
type: task
nature: remediation
title: Sweep this project's threads left open on finished stories and record what it resolved
status: in-progress
parent: S-0965
owner: alex
created: 2026-12-14T20:35:08Z
updated: 2026-12-14T23:09:08Z
transitions:
  - to: ready
    at: 2026-12-14T23:09:07Z
    by: agent-S-0965
  - to: in-progress
    at: 2026-12-14T23:09:08Z
    by: agent-S-0965
stream: S-0965
tags: [cli]
after: [T-4087]
---
# T-4089 Sweep this project's threads left open on finished stories and record what it resolved

## Work

Meet criterion 2 on this project. It waits for T-4087, whose sweep it runs.

- In the story's worktree, build flai from the tree with `scripts/flai.sh`. Run `thread resolve --finished --dry-run --json` against this project, whose `wip/threads` is the main checkout's.
- Read the threads it lists. Resolve them with `thread resolve --finished` when each is on a finished story, done, cancelled, or archived.
- Where the tree's flai cannot write the main checkout's threads, resolve each listed thread with `flai thread resolve TH-nnnn` and the same reason.
- Write in the story's Notes which threads it resolved, or that it found none. On 2026-12-14 the planner found no open thread anchored on a finished item.

## Done when

- `thread resolve --finished --dry-run` lists nothing for this project.
- The story's Notes name what the sweep resolved, or say it found nothing.

## Notes
