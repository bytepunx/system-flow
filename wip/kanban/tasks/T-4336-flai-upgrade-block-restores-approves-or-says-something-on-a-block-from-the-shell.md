---
id: T-4336
type: task
nature: feature
title: flai upgrade block restores, approves, or says something on a block from the shell
status: backlog
parent: S-1021
owner: alex
created: 2026-12-19T19:44:09Z
updated: 2026-12-19T19:44:09Z
transitions: []
stream: S-1021
tags: [cli, template]
touches: [flai/cmd/upgrade_block.go, flai/cmd/upgrade_block_test.go, docs/users/flai-reference.md, docs/operators/settings.md]
after: [T-4335]
---
# T-4336 flai upgrade block restores, approves, or says something on a block from the shell

## Work

Add `flai upgrade block <path> <block>` with `--restore`, `--approve`, or `--say "<text>"`, and `--json`, in `flai/cmd/upgrade_block.go`, registered as a subcommand of `flai upgrade`. Regenerate the reference and the settings index's flag tables. It waits for T-4335, whose actions it runs.

## Done when

Each of the three flags runs its action in a command test, and the reference and settings index are current.

## Notes
