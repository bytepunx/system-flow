---
id: T-4242
type: task
nature: feature
title: The baseline explore.md and verify.md hold today's explorer and verifier, and the baseline story.md names them
status: backlog
parent: S-1001
owner: alex
created: 2026-12-17T21:12:40Z
updated: 2026-12-17T21:12:40Z
transitions: []
stream: S-1001
tags: [cli, template]
touches: [flai/internal/roles/baseline.go, flai/internal/roles/baseline_test.go, flai/internal/roles/baseline/explore.md, flai/internal/roles/baseline/verify.md, flai/internal/roles/baseline/story.md, template/root/design/workflows/roles/explore.md, template/root/design/workflows/roles/verify.md, template/root/design/workflows/roles/story.md, design/workflows/roles/explore.md, design/workflows/roles/verify.md, design/workflows/roles/story.md]
after: [T-4241]
---
# T-4242 The baseline explore.md and verify.md hold today's explorer and verifier, and the baseline story.md names them

## Work

Write `explore.md` and `verify.md` from today's `.claude/agents/explorer.md` and `verifier.md`: their description, tools, and model in `definition`, their bodies whole, with the marker. Name both in the baseline `story.md`'s list. Embed them, ship them in the template, carry them here, and extend the baseline test to them. Waits for T-4241, whose parser and check the files must pass.

## Done when

- The three copies of each file are equal, the baseline test covers them, and `flai check --strict` reports nothing on them.

## Notes
