---
id: T-5026
type: task
nature: remediation
title: The orchestrator's tools read the order policy and the release policy from system-flow.yaml at each call, as they read its permissions
status: backlog
parent: S-1162
owner: alex
created: 2027-01-02T11:31:49Z
updated: 2027-01-02T11:31:49Z
transitions: []
stream: S-1162
tags: [cli]
touches: [flai/internal/workitem/promote.go, flai/internal/workitem/promote_test.go, flai/internal/workitem/promotable.go, flai/internal/workitem/finalizable.go, flai/internal/workitem/finalizable_test.go, flai/internal/mcpserver/orchestrate.go, flai/internal/mcpserver/orchestrate_test.go]
after: [T-5025]
---
# T-5026 The orchestrator's tools read the order policy and the release policy from system-flow.yaml at each call, as they read its permissions

## Work

The orchestrator's tools read two more settings from the manifest the server opened at its start, so they have the fault I-0591 records. Here it is not on the safe side: `release_publish` may publish by a release policy the operator has since changed.

- `orchestration.policy`: in `Repo.PromotionCandidates` (`promote.go`), `Repo.Promotable` (`promotable.go`), `Repo.Drafts` (`finalizable.go`), and `orderByPolicy` when the call names no policy (`mcpserver/orchestrate.go`).
- `orchestration.release`: in `releaseEvaluate` and `releasePublish` (`mcpserver/orchestrate.go`).

Read each from the method T-5025 adds to `Repo`. In `releasePublish` read the manifest once, after the fetch, and use that one read for the judgement, the evaluation, and the covered releases, so that one publish goes by one policy.

When the file cannot be read, answer the error that names it, and publish and order nothing.

In `orchestrate_test.go`, `publishing.policy` and `TestReleaseEvaluate...`'s threshold set the release policy in memory: have them write the manifest file, with T-5025's helper where it fits.

It waits for T-5025, whose method it calls and whose test helper it uses, and which changes `promotable.go`, `promote_test.go`, and `orchestrate_test.go` too.

## Done when

- A test on one running server shows `promote_candidates`, and `order_by_policy` with no policy given, following a changed `orchestration.policy` at the next call.
- A test on one running server shows `release_evaluate` following a changed `orchestration.release`, and `release_publish` refusing by the new policy what the old one would have published.
- The failure case is covered: with a manifest that does not parse, `release_publish` names the file, publishes nothing, and leaves the tags and the remote as they were.
- `flai test` passes on the changed paths, and so does `flai test --suite integration-changed` on them.

## Notes
