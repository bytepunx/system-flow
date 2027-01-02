---
id: T-5005
type: task
nature: improvement
title: A rebase merges an issue file that main and the branch both added, in place of stopping for want of a base version
status: backlog
parent: S-1155
owner: alex
created: 2027-01-02T11:07:37Z
updated: 2027-01-02T11:07:37Z
transitions: []
stream: S-1155
tags: [flai, git]
touches: [flai/internal/issues/merge.go, flai/internal/issues/merge_test.go, flai/internal/issues/generated.go, flai/internal/issues/generated_test.go, flai/cmd/stream_sync_test.go, flai/cmd/stream.go, docs/users/flai-reference.md]
after: [T-5003]
---
# T-5005 A rebase merges an issue file that main and the branch both added, in place of stopping for want of a base version

## Work

When main and a story's branch each add the same issue file, git's stop has no base version. `storygit.Stages` then fails on stage 1, and `Merge` in `flai/internal/issues/merge.go` refuses an empty base. The acceptance of S-1024 was sent back for this. Merge the file as T-5003's second ADR decides:

- In `flai/internal/issues/generated.go`, read an issue file's stages so that a stage 1 the index does not have is an empty base. Ask git which stages there are (`git ls-files -u`), so that a git that fails is still an error. The other files a stop merges keep `Stages` as it is.
- In `merge.go`, an empty base is made from what the two versions share, and the merge then runs as it does now. Two versions with another ID, title, class, or description still return `ErrNotMerged`.
- The help of `flai stream sync` in `flai/cmd/stream.go` says that an issue file both sides added is merged too. `make flai-reference` writes `docs/users/flai-reference.md` again.

It waits for T-5003, whose ADR decides what is merged. It shares no file with the task on a story's start, so the two can run together.

## Done when

- A test that runs real git reproduces TH-1562: the branch holds a closed copy of an issue that main then commits open. `flai stream sync` finishes without a stop, the issue is closed with main's text and the branch's reason, and `summary.md` has no conflict marker.
- Tests of `Merge` with no base cover two equal versions, one closed and one open, an instance added on one side and on both, and the `remediates` line on main with the close on the branch. In each, no instance is lost or counted twice.
- Tests show that it still stops, and changes no file, when the title, the class, or the description differs, when a version is not a valid issue, when one side deleted the file, and when git cannot read the index.
- The "no base" case of `TestMergeRefusesWhatIsNotAnIssue` is changed to what the ADR decides.
- `flai test` passes on the changed paths, `TestReferenceIsCurrent` among them.

## Notes
