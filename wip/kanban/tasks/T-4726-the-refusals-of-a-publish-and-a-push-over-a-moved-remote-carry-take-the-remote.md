---
id: T-4726
type: task
nature: improvement
title: The refusals of a publish and a push over a moved remote carry Take the remote's commits
status: backlog
parent: S-1096
owner: alex
created: 2026-12-30T13:04:11Z
updated: 2026-12-30T13:04:11Z
transitions: []
stream: S-1096
tags: [cli]
touches: [flai/cmd/release.go, flai/cmd/release_moved_test.go, flai/cmd/release_pending_test.go, flai/cmd/release_behind_test.go, flai/cmd/push.go, flai/cmd/push_test.go, flai/internal/release/release.go, flai/internal/release/release_test.go, flai/internal/preview/push.go]
after: [T-4724]
---
# T-4726 The refusals of a publish and a push over a moved remote carry Take the remote's commits

## Work

After T-4724, whose action these carry. It changes no file of T-4725's, so the two can run together. These are rows B14, B92, and B117 of the inventory in `design/system/flaiover-dashboard.md`.

- `remoteTagsInStep` and `remoteMovedUnderPush` in `flai/cmd/release.go`: carry **Take the remote's commits** first, then **Publish**. When tags of the refused push reached the remote and are kept, the merge is right as it is, since it keeps them.
- `fieldsChanged` in `internal/release/release.go`: its refusal over missing tags carries both too.
- `Push` in `internal/preview/push.go` and `flai push --pending`: the refusal over a remote that has diverged carries **Take the remote's commits**.
- The words keep the git commands for an agent and for a shell, and name the button by its label beside them (ADR-0402 § 3).

## Done when

- Tests find the actions, in that order, in each refusal's data and in `--json`, for a remote ahead before the tagging and for one that moved under the push, with and without tags kept.
- Tests show that a push refused for another reason, and a remote that cannot be asked, carry no **Take the remote's commits**.
- The exit codes are unchanged.
- `flai test` passes on the files, and so does `flai test --suite integration-changed`.

## Notes
