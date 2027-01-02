---
id: T-4242
type: task
nature: feature
title: The baseline explore.md and verify.md hold today's explorer and verifier, and the baseline story.md names them
status: backlog
parent: S-1001
owner: alex
created: 2026-12-17T21:12:40Z
updated: 2027-01-02T09:09:54Z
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
- Planner (planner-E-0040, 2027-01-02): S-1115 plans a third sub-agent, the cold reader, as a static `.claude/agents/cold-reader.md` in the template. If it has landed when this runs, give it a role file here beside the other two, name it in `story.md`'s list, and add its files to the touches. Otherwise `subAgents`, which then reads no static copy, would no longer find it.
