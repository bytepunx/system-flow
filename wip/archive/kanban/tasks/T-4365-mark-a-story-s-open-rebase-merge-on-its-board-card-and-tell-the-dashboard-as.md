---
id: T-4365
type: task
nature: feature
title: Mark a story's open rebase merge on its board card and tell the dashboard as the merge changes
status: done
parent: S-1028
owner: alex
created: 2026-12-22T14:02:16Z
updated: 2026-12-23T01:04:46Z
transitions:
  - to: ready
    at: 2026-12-23T00:45:08Z
    by: agent-S-1028
  - to: in-progress
    at: 2026-12-23T00:45:08Z
    by: agent-S-1028
  - to: done
    at: 2026-12-23T01:04:46Z
    by: agent-S-1028
stream: S-1028
tags: [dashboard, cli]
touches: [flai/internal/workitem/boardview.go, flai/internal/hostapi/hostapi.go, flai/internal/hostapi/board_merge.go, flai/internal/hostapi/board_merge_test.go, flai/internal/serve/upgradewatch.go, flai/internal/serve/upgradewatch_test.go]
usage:
  source: log
  seconds: 1178
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 247
      output: 21987
      cache_read: 3443627
      cache_write: 117746
      cost: 1.8375
  strategic:
    - kind: orchestrator
      seconds: 3
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 0
          output: 5
          cache_read: 15728
          cache_write: 413
          cost: 0.006
---
# T-4365 Mark a story's open rebase merge on its board card and tell the dashboard as the merge changes

## Work

S-1028 criteria 2 and 3, flai side: what the board card and the open page need from flai that S-1027's host methods do not give.

- `board.get`'s story card gains the story's open rebase merge, read from the session S-1027 keeps under `.flai-cache/merge/S-nnnn/`. It gives the round, the files pending, and the blocks open, and is left out while no merge is open. Add it as a field on `flai/internal/workitem/boardview.go`'s card. Set it in a new `flai/internal/hostapi/board_merge.go`, called in `hostapi.go` beside `boardRebase`. Read the session through S-1027's loader in `flai/internal/upgrade`, never by parsing its files again.
- `flai serve`'s upgrade watch, `flai/internal/serve/upgradewatch.go`, also looks at each story's rebase merge. It sends the dashboard a notice when a merge opens, when a file or its status changes, when a block's decision is recorded, when a message is said, and when the merge ends. Each notice carries the story, so that a page knows its own. Use the `upgrade` notice with a story field, or the notice S-1027's ADR names if it names one. If S-1027 has already added such notices by the time this story starts, leave the watch as it is and say so in the story's narrative.
- This task waits for no other task of this story. It reads only S-1027's session and loader, which the story's `after` covers.

## Done when

- `board_merge_test.go` shows a card with an open merge's figures and a card with none.
- `upgradewatch_test.go` shows a notice naming the story for a story's merge opening, a block decided, a message said, and the merge ending, and the template upgrade's notices unchanged.
- `flai test` on the changed paths passes, the `flaiover-flai` tier included.

## Notes
