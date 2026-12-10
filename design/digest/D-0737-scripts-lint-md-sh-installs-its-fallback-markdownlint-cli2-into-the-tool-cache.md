---
id: D-0737
title: scripts/lint-md.sh installs its fallback markdownlint-cli2 into the tool cache in a fresh folder renamed into place, never npm ci over the shared prefix, because many worktrees and close-outs lint at once
kind: decision
sources: [S-0905]
topics: [tooling, close-out]
paths: [scripts/lint-md.sh, scripts/tools/markdownlint/package-lock.json]
date: 2026-12-10
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0737 scripts/lint-md.sh installs its fallback markdownlint-cli2 into the tool cache in a fresh folder renamed into place, never npm ci over the shared prefix, because many worktrees and close-outs lint at once

S-0905 (I-0394) made `scripts/lint-md.sh` install markdownlint-cli2 with `npm ci` from `scripts/tools/markdownlint/package-lock.json` when the pinned version is not on `PATH`, in place of `npx`. Its narrative's Decisions (`wip/archive/agents/S-0905.md`):

> lint-md.sh's fallback installs into the tool cache atomically (a fresh folder renamed into place) rather than npm ci over a shared prefix, so two close-outs linting at once do not break each other.

The script runs `npm ci` in a `mktemp -d` folder beside the cache prefix and renames it into place once whole. A run that loses the race keeps the winner's copy, so another run sees no copy or a whole one. `npm ci` over the shared prefix would delete and rewrite `node_modules` under a run that is linting with it. Keep the rename when changing the fallback.

Source: S-0905.
