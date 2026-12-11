---
id: T-3961
type: task
nature: improvement
title: The host method issue.story takes the recording story and passes it as --story
status: backlog
parent: S-0933
owner: alex
created: 2026-12-11T05:01:18Z
updated: 2026-12-11T05:01:18Z
transitions: []
stream: S-0933
tags: [flai]
touches: [flai/internal/hostapi/writes_items.go, flai/internal/hostapi/writes_test.go, design/system/flaiover-dashboard.md]
after: [T-3960]
---
# T-3961 The host method issue.story takes the recording story and passes it as --story

## Work

`issue.story` in `flai/internal/hostapi/writes_items.go` decodes `{id, epic}` only and runs `issue story <id> --owner=… --autocommit --trailer=… [--epic=…]`. A branch issue has no way to name its recording story.

- Add an optional `story` param, validated as `issue.new`'s is (`needStory` in `writes_spec.go`). Pass it as `--story=<S-nnnn>`, keeping `--autocommit` for the new story and epic on main and `--trailer` for both commits.
- Tests in `flai/internal/hostapi/writes_test.go`: the args with `story` given and left out, and a bad `story` refused, beside the existing `issue.story` cases.
- Update the `POST /api/issues/:id/story` row of `design/system/flaiover-dashboard.md` § API (S-0011): the body takes `story` for a branch issue, whose Remediation edit is committed on that story's branch.

It waits for T-3960: the host method may pass `--story` only once the command commits what it writes there. Otherwise the dashboard would leave the edit uncommitted, which is the cause I-0456 records.

## Done when

- `issue.story` with `story` runs `issue story <id> --story=<S-nnnn>` with its other flags, and without `story` it runs as it does today.
- The hostapi tests cover both, and a malformed `story` is refused.
- `flai test` passes on the changed paths.

## Notes
