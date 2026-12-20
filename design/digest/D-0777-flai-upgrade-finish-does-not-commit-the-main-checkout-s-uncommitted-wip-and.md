---
id: D-0777
title: "flai upgrade finish does not commit the main checkout's uncommitted wip/ and design/ files before it merges, as ADR-0398 §7 says it does; it refuses only when a dirty main file is one the upgrade branch changes"
kind: decision
sources: [S-1017]
topics: [template, cli, git, flai, go]
paths: [flai/internal/upgrade/finish.go, design/adrs/0398-an-assisted-template-upgrade-runs-as-a-session-on-its-own-branch-and-worktree.md, design/system/template.md]
date: 2026-12-20
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0777 flai upgrade finish does not commit the main checkout's uncommitted wip/ and design/ files before it merges, as ADR-0398 §7 says it does; it refuses only when a dirty main file is one the upgrade branch changes

ADR-0398 §7 says `flai upgrade finish` commits the main checkout's uncommitted files under `wip/` and the design folder first, as an acceptance does (ADR-0248), and refuses when another uncommitted file is one the upgrade changes. S-1017 built it otherwise. Its narrative's Decisions (`wip/archive/agents/S-1017.md`) say:

> Finish does not commit main's uncommitted wip/ or design/ files first. It refuses only when a dirty main file is one that the branch changes, so the merge never overwrites work in progress.

The `git merge --no-ff` lands on main without committing anything else first. `design/system/template.md` § The upgrade session does not mention a commit of those files either. A story that drives `finish` from a host method or the dashboard, or that brings it into line with the ADR, starts from this behaviour, not from the ADR's wording.

Source: S-1017.
