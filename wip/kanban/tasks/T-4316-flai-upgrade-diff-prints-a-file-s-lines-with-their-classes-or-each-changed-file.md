---
id: T-4316
type: task
nature: feature
title: flai upgrade diff prints a file's lines with their classes, or each changed file's counts
status: backlog
parent: S-1016
owner: alex
created: 2026-12-19T19:42:13Z
updated: 2026-12-19T19:42:13Z
transitions: []
stream: S-1016
tags: [cli, template]
touches: [flai/cmd/upgrade_diff.go, flai/cmd/upgrade_diff_test.go, flai/cmd/upgrade.go, docs/users/flai-reference.md, docs/operators/settings.md]
after: [T-4313, T-4314]
---
# T-4316 flai upgrade diff prints a file's lines with their classes, or each changed file's counts

## Work

Add `flai upgrade diff [path]` in `flai/cmd/upgrade_diff.go`, registered as a subcommand in `flai/cmd/upgrade.go` so that `flai upgrade` with no subcommand runs as today. With a path it prints the merged result with each line's class; with none it lists each file the upgrade would change with its count per class. `--json` gives the lines, their classes, and the blocks. Regenerate the reference and the settings index's flag tables with `make flai-reference`. It waits for T-4313 and T-4314: it renders the base with the first and classifies with the second.

## Done when

`flai upgrade diff` prints and answers JSON for a path and for the whole upgrade under tests, and the reference and settings index are current.

## Notes
