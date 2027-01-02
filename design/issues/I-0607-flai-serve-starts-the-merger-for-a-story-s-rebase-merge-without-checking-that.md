---
id: I-0607
title: flai serve starts the merger for a story's rebase merge without checking that the project's merger role file covers it, so a project at template 1.1.90 gets a merger run that settles nothing
class: defect
status: open
count: 1
cost: 10m
first_reported: 2026-12-30T14:10:37Z
last_reported: 2026-12-30T14:10:37Z
updated: 2027-01-02T08:59:25Z
---

# I-0607 flai serve starts the merger for a story's rebase merge without checking that the project's merger role file covers it, so a project at template 1.1.90 gets a merger run that settles nothing

## Description
flai serve starts the merger for a story's rebase merge without checking that the project's merger role file covers it, so a project at template 1.1.90 gets a merger run that settles nothing

## Instances

### 2026-12-30T14:10:37Z
Story: S-0157.
Project: authstar (S-0157, I-0128). S-0136's close-out stopped at flai stream sync and flai serve recorded a story rebase merge (ADR-0400) and started the merger. authstar's design/workflows/roles/merger.md was template 1.1.90's: action template-upgrade, start speaking only of the upgrade session, files [.flai-cache/upgrade/worktree/]. The merger found no upgrade session and ended in 14 seconds with all 3 blocks open; S-0136's agent settled them with flai upgrade resolve --story. Cause: MergerCanRun in flai/internal/serve/merger.go checks flai serve, the rebase-merge host action, and the merger's agent, but not that the project's merger role file (which roles.Builtin takes over flai's baseline) covers a story's rebase merge, e.g. that its files include .flai-cache/worktrees/. Nothing tells the story's agent when a merger run ends with blocks still open. Proposed fix: MergerCanRun answers false, so the stop falls back to the story's agent, while the project's merger role file's files do not cover .flai-cache/worktrees/; flai check warns of a merger role file that lags host flai's rebase merge; flai serve tells the story's agent when a merger run on its rebase merge ends with blocks open. Reproducing test: a project whose merger role file is template 1.1.90's, a recorded story rebase merge, and MergerCanRun answering false with a reason naming the role file. authstar fixed its half by upgrading the template to 1.1.105.

## Remediation

Story S-1165 remediates this issue, created from it at 2027-01-02T08:59:25Z.
