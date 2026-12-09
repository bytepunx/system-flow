---
id: T-3859
type: task
nature: remediation
title: Close I-0418 with what fixed it
status: backlog
parent: S-0909
owner: alex
created: 2026-12-09T05:06:51Z
updated: 2026-12-09T05:06:51Z
transitions: []
stream: S-0909
tags: [issues]
touches: [design/issues/I-0418-the-release-build-s-goreleaser-hooks-run-go-mod-tidy-and-the-whole-test-suite.md, design/issues/summary.md]
after: [T-3845, T-3848]
---
# T-3859 Close I-0418 with what fixed it

## Work

Third layer: it waits for T-3845, whose check shows the cause no longer occurs, and for T-3848, so that the issue closes once the fix is built, checked, and described.

Run `flai issue close I-0418 --reason "<reason>"`. The reason names the three changes: `flai/.goreleaser.yaml` has no `before` hooks; `release-flai.yml`'s `verify` job runs `go mod tidy -diff` and the Go tests without the release key, before the `goreleaser` job; and `scripts/ci-pins.sh` fails a `before` hook or a release-environment job that runs the tree's tests or tooling.

## Done when

- I-0418 is closed with that reason, and `design/issues/summary.md` no longer lists it.
- `flai check --strict` is clean for the story.

## Notes
