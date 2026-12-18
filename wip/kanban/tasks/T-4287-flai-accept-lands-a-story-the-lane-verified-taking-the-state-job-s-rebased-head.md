---
id: T-4287
type: task
nature: feature
title: flai accept lands a story the lane verified, taking the state job's rebased head in place of --verified and waiting for no verify_behind_main
status: backlog
parent: S-1012
owner: alex
created: 2026-12-18T00:19:49Z
updated: 2026-12-18T00:19:49Z
transitions: []
stream: S-1012
tags: [cli]
touches: [flai/cmd/accept.go, flai/cmd/accept_lane_test.go, flai/internal/preview/accept.go, flai/internal/preview/accept_test.go, docs/users/flai.md, docs/users/flai-reference.md, docs/operators/settings.md]
---
# T-4287 flai accept lands a story the lane verified, taking the state job's rebased head in place of --verified and waiting for no verify_behind_main

## Work

- `flai accept --batch` cannot land a lane's story: `mergequeue.Landable` refuses it without a batch in the queue's state. Add the option S-1008's ADR names, `--lane <job>` unless it names another, as `--batch` is built (`cmd/accept.go`, `acceptance()`; `preview/accept.go`, `batchLanding`).
- The preview takes the state job's record: the story is in the lane, the job is its latest for the story's entry and passed, the story's branch is still at the head the job rebased and verified, and main is where the job verified it or has moved only by commits the lane passes over (criterion 3's rule, `verify.MainPathsSince` with `storygit.FlaiFolders`, then `verify.OverlappingPaths`). It then sets the verified commit to the job's head and lists no `verify_behind_main` and no queue tier, as `--batch` skips them.
- `--by` is who approved the story, as the lane recorded it.
- Without the option, `flai accept` is unchanged.
- In `accept_lane_test.go` and `preview/accept_test.go`, show a landing that passes, and one refused for each condition above, each refusal naming it.
- Document the option in `docs/users/flai.md`'s `flai accept` entry, in its own sentence. Regenerate `docs/users/flai-reference.md` and the flag index in `docs/operators/settings.md` with `make flai-reference`.

This task waits for no other: it reads only the state job's record, which exists today.

## Done when

- `flai test` on the files this task changes passes, `TestReferenceIsCurrent` and `TestFlagIndexIsCurrent` among them.
- Every existing `flai accept` test passes unchanged.

## Notes
