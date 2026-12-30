---
id: I-0574
title: The validating lane's state job checks a story with flai serve's own flai, older than the release whose fields the story's agent was told to write, and sends it back
class: blocker
status: closed
count: 1
cost: 30m
first_reported: 2026-12-29T06:21:16Z
last_reported: 2026-12-29T06:21:16Z
updated: 2026-12-30T13:59:40Z
---

# I-0574 The validating lane's state job checks a story with flai serve's own flai, older than the release whose fields the story's agent was told to write, and sends it back

## Description
The validating lane's state job checks a story with flai serve's own flai, older than the release whose fields the story's agent was told to write, and sends it back

## Instances

### 2026-12-29T06:21:16Z
Story: S-1057.
S-1064 (ADR-0404) was accepted and published in flai 1.136.6. Under it, S-1057's agent re-ticked each criterion with `evidence`, through the tree's `scripts/flai.sh criteria tick --commit --file --test`, as work-management.md now asks. The close-out ran the worktree's tree-built flai and passed. flai serve on this host is still the installed 1.136.1 (`~/.flai/bin/flai serve`); the inbox's flai_outdated says so. Its validate state job (S-1057-20261229T062011Z) runs `flai verify --all --suite integration` with that executable. Its check failed S-1057 on its own file: `item.unknown-field: field "evidence" is not one this flai knows`. The story was sent back on TH-1696. S-1065, S-1076, and S-1077 carry evidence too and will hit the same. Neither the agent nor the conventions can fix this: the story passes only once flai serve runs a flai that knows the field, or once the evidence the convention asks for is dropped. Related: I-0561 (a field before its release) and I-0566 (unknown-field outside the story at close-out).

## Remediation
Closed 2026-12-30T13:59:40Z: The same cause as I-0575, recorded the same morning on S-1057, and fixed with it by S-1097 (ADR-0419): flai serve's state job runs each suite with the flai.command the story's worktree names.
