---
id: I-0518
title: An older flai refuses to open a project whose board names a rule a newer flai added, so a story cannot add a new rule to this repository's own board
class: efficiency
status: closed
count: 1
cost: 20m
first_reported: 2026-12-22T13:57:55Z
last_reported: 2026-12-22T13:57:55Z
updated: 2026-12-31T10:46:07Z
---

# I-0518 An older flai refuses to open a project whose board names a rule a newer flai added, so a story cannot add a new rule to this repository's own board

## Description
An older flai refuses to open a project whose board names a rule a newer flai added, so a story cannot add a new rule to this repository's own board

## Instances

### 2026-12-22T13:57:55Z
Story: S-1027.
S-1027 added the workflow rule `rebased` and named it on design/workflows/board.md's move to review. The MCP server's installed flai (1.135.3) then refused task_done on the worktree: "transitions[2] names rule rebased, which flai does not implement" (ADR-0307 refuses a board with a workflow.rule error). After acceptance the same refusal would stop the operator's flai serve on this project until the release carrying the rule is published and installed. S-1027 therefore puts the rule only in the baseline and the template's board; this repository's board gains it by hand once the host's flai knows it. A board naming a rule unknown to an older flai could instead be read with a warning, skipping that rule, so new rules roll out with the story that adds them.

## Remediation

Story S-1109 remediates this issue, created from it at 2026-12-30T15:05:13Z.
Closed 2026-12-31T10:46:07Z: S-1109: a board that names a rule flai lacks no longer refuses the project (ADR-0427). flai runs the board without the rule, warns at each move that skips it, and flai check still reports workflow.rule. TestLoadRunsABoardThatNamesUnknownRules reproduces the refusal and fails without the fix; TestToolCallsGoOnWhenTheBoardGainsAnUnknownRule covers the MCP server's calls. The rule names are in the fields file, so the publish that adds a rule raises flai.minimum.
