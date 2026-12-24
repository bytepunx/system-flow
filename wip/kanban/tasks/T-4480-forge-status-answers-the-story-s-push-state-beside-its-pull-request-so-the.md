---
id: T-4480
type: task
nature: improvement
title: forge.status answers the story's push state beside its pull request, so the dashboard can tell when a push is due
status: backlog
parent: S-1042
owner: alex
created: 2026-12-23T06:41:33Z
updated: 2026-12-23T06:41:33Z
transitions: []
stream: S-1042
tags: [cli]
touches: [flai/internal/hostapi/reads.go, flai/internal/hostapi/reads_test.go]
---
# T-4480 forge.status answers the story's push state beside its pull request, so the dashboard can tell when a push is due

## Work

Criterion 3 needs it. The review page cannot tell when a push is due today. `forge.status` (`flai/internal/hostapi/reads.go`, `storyPullRequest`) answers only the pull request flai serve last read, and a story never pushed has none. It waits for nothing in this story.

- Add `push` to what `forge.status` answers. It is what flai last did for the story, as `flai forge status` reports it from `.flai-cache/forge/<story>.json`: outcome, reason, `local_head`, `remote_head`, `last_pushed`, and the failure thread. It is null when flai has pushed nothing for the story. Read the kept file only, never the forge, so the method still needs no host action.
- `flai/internal/serve` imports `hostapi`, so `hostapi` cannot call `serve.ReadForgeState`. Read the file's JSON in `hostapi`, with the fields the dashboard needs, and give a path in a failure relative to the root as `keptPullRequest` does.
- Keep `pull_request` as it is, so the items page and the review page that read it now are unchanged.

## Done when

- Tests in `reads_test.go` cover a story with a kept push state, one with none, and a kept file that cannot be read.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-S-1042.
