---
id: D-0389
title: flai's execx runner trims command output, so a parser of column-positioned output such as git status --porcelain must not rely on the first line's leading space
kind: decision
sources: [S-0046, S-1017]
topics: [flai, go, code, template]
paths: [flai/internal/execx/execx.go, flai/internal/upgrade/session.go]
date: 2026-10-28
status: compacted
absorbed_by: ""
asked_again: []
cited: []
---

# D-0389 flai's execx runner trims command output, so a parser of column-positioned output such as git status --porcelain must not rely on the first line's leading space

flai's `execx` runner trims a command's output. That breaks any reader that depends on the output's exact edges.

S-0046 found that a parser of column-positioned output, such as `git status --porcelain`, cannot rely on the first line's leading space, because the trim removes it.

S-1017 found that file text read through the runner, such as a blob from `git show`, loses its trailing newlines. Its narrative's Decisions (`wip/archive/agents/S-1017.md`) say:

> Status counts a file's lines against a project copy that start keeps under `.flai-cache/upgrade/project/`, not against main's committed blob: execx's runner trims the output, which loses a file's trailing newlines.

When the exact bytes matter, read a file from disk or from a copy kept on disk, not through `execx`.

Source: S-0046, S-1017.
