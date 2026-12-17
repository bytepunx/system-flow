---
id: D-0766
title: flai guard lets the operator's assistant fetch or pull from this project's path into another repository's clone, unlike a push, since it only reads this project, runs none of its hooks, and moves none of its refs
kind: decision
sources: [S-0981, I-0499]
topics: [assistant, flai, go]
paths: [flai/internal/guard/update.go, flai/internal/guard/push.go, design/adrs/0388-the-operator-s-assistant-brings-another-repository-s-clone-up-to-date-with-git.md]
date: 2026-12-17
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0766 flai guard lets the operator's assistant fetch or pull from this project's path into another repository's clone, unlike a push, since it only reads this project, runs none of its hooks, and moves none of its refs

S-0981 opened `git fetch`, `ls-remote`, `switch`, `checkout`, `merge --ff-only`, and `pull --ff-only` to the operator's assistant in another repository's clone under `commit_repos` ([ADR-0388](../adrs/0388-the-operator-s-assistant-brings-another-repository-s-clone-up-to-date-with-git.md)). The ADR refuses each of them run in this project's main checkout or a story's worktree, and says a remote is a name, a URL, or a path. It does not say whether that path may be this project's own.

The story's agent decided it may, and recorded it in its narrative's decisions (`wip/archive/agents/S-0981.md`): "A fetch or pull from a path into this project is allowed, unlike a push: it only reads there, runs none of the project's hooks, and moves none of its refs."

A push to this project's path stays refused under [ADR-0383](../adrs/0383-the-operator-s-assistant-publishes-this-project-with-flai-release-pending-or.md). A later story that changes how `flai/internal/guard/update.go` judges a remote keeps the two apart.
