---
id: T-4323
type: task
nature: feature
title: flai upgrade resolve records a block's resolution and note in the session's state
status: backlog
parent: S-1018
owner: alex
created: 2026-12-19T19:42:55Z
updated: 2026-12-19T19:42:55Z
transitions: []
stream: S-1018
tags: [cli, template]
touches: [flai/internal/upgrade/resolve.go, flai/internal/upgrade/resolve_test.go, flai/cmd/upgrade_resolve.go, flai/cmd/upgrade_resolve_test.go, docs/users/flai-reference.md, docs/operators/settings.md]
---
# T-4323 flai upgrade resolve records a block's resolution and note in the session's state

## Work

In `flai/internal/upgrade/resolve.go`, record a block's resolution in the session's state: the block, how it was settled (carried over, kept from the template, or left to the operator), and a note saying why. Add `flai upgrade resolve <path> <block> --how <how> --note <text>` in `flai/cmd/upgrade_resolve.go`, registered as a subcommand of `flai upgrade`, with `--json`; a block left to the operator stays a conflict with its note. Regenerate the reference and the settings index's flag tables. It waits for no task: it builds on S-1017's session alone.

## Done when

A block's resolution and note are recorded and shown by `flai upgrade status`, and a block left to the operator stays a conflict, under tests.

## Notes
