---
id: D-0474
title: The strategic agents' .claude/agents links dangle on every fresh checkout and story worktree until flai role definition --write runs there, so a walk of the repository's markdown leaves a dangling link out, as markdownlint-cli2 does
kind: decision
sources: [S-0572, S-0553]
topics: [testing, ci, markdown, conventions]
paths: [".claude/agents/planner.md", ".claude/agents/orchestrator.md", ".claude/agents/analyzer.md", ".claude/agents/curator.md", flai/internal/mdlint/repo_test.go]
date: 2026-11-03
status: compacted
absorbed_by: ""
asked_again: []
cited: [T-4243]
---

# D-0474 The strategic agents' .claude/agents links dangle on every fresh checkout and story worktree until flai role definition --write runs there, so a walk of the repository's markdown leaves a dangling link out, as markdownlint-cli2 does
