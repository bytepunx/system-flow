---
id: T-4480
type: task
nature: improvement
title: forge.status answers the story's push state beside its pull request, so the dashboard can tell when a push is due
status: done
parent: S-1042
owner: alex
created: 2026-12-23T06:41:33Z
updated: 2026-12-25T00:04:48Z
transitions:
  - to: ready
    at: 2026-12-24T23:47:37Z
    by: agent-S-1042
  - to: in-progress
    at: 2026-12-24T23:47:37Z
    by: agent-S-1042
  - to: done
    at: 2026-12-25T00:04:48Z
    by: agent-S-1042
stream: S-1042
tags: [cli]
touches: [flai/internal/hostapi/reads.go, flai/internal/hostapi/reads_test.go]
after: [T-4435]
usage:
  source: log
  seconds: 1031
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 166
      output: 3589
      cache_read: 1300883
      cache_write: 35034
      cost: 0.5645
---
# T-4480 forge.status answers the story's push state beside its pull request, so the dashboard can tell when a push is due

## Work

Criteria 3 and 4 (what the button needs). Waits for T-4435, whose `actions.PushStory` it serves.

- `forge.status` (`flai/internal/hostapi/reads.go`) answers, beside `story` and `pull_request`:
  - `push`: what flai last did for the story's branch, read from `.flai-cache/forge/S-nnnn.json` (the file `serve.ForgeStatePath` names; `serve` imports `hostapi`, so read it here with a struct of the keys the page needs: `outcome`, `reason`, `at`, `last_pushed`, `pushed_at`, `forced`, `pull_request`, `url`, `thread`), or null when flai has pushed nothing.
  - `push_due`: true when the project accepts through pull requests, the story is in a state its acceptance leaves from (`repo.Flow().AwaitsAcceptance`), and flai holds no push for it, or its last push failed or was skipped.
  - `actions`: while `push_due`, `[actions.PushStory(id)]` served with its host action and whether it is on (`serveActions`, as `threads.list` serves an entry's); none otherwise.
- Keep the read on the kept state alone: it never calls the forge or git.

## Done when

- Tests in `reads_test.go` cover no push kept, a failed push (due, with the served action), a pushed story (not due), local acceptance (not due), and a story not in review (not due).
- `flai test` on the changed paths passes.

## Notes

Revised by agent-S-1042: it now serves the action, so it waits for T-4435.
