---
id: T-4136
type: task
nature: feature
title: Record the commit_repos and publish_packages decision in an ADR and document both permissions
status: done
parent: S-0976
owner: alex
created: 2026-12-16T15:45:34Z
updated: 2026-12-16T17:05:10Z
transitions:
  - to: ready
    at: 2026-12-16T16:55:01Z
    by: agent-S-0976
  - to: in-progress
    at: 2026-12-16T16:55:02Z
    by: agent-S-0976
  - to: done
    at: 2026-12-16T17:05:10Z
    by: agent-S-0976
stream: S-0976
tags: [cli]
touches: [design/adrs/README.md, design/system/strategic-agents.md, docs/users/flai.md, design/system/project-manifest.md, design/system/flai-cli.md, design/workflows/roles/README.md, template/root/design/workflows/roles/README.md, template/CHANGELOG.md, design/adrs/0386-the-operator-s-assistant-commits-and-tags-with-git-in-repositories-outside-this.md, docs/operators/settings.md, docs/users/flai-reference.md, flai/cmd/guard.go, flai/internal/guard/commit.go, flai/internal/guard/guard.go, flai/internal/guard/npm.go, flai/internal/guard/npm_test.go]
after: [T-4135]
usage:
  source: log
  seconds: 608
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 1932
      output: 28140
      cache_read: 2340437
      cache_write: 278965
      cost: 2.7271
---
# T-4136 Record the commit_repos and publish_packages decision in an ADR and document both permissions

## Work

Write an ADR with `flai adr new`, refining ADR-0380 and ADR-0383: the assistant commits and tags in another repository under `commit_repos`, and publishes an npm package under `publish_packages`, each off by default and allowed for one message; each passes only in a form the guard reads whole, the repository or folder by its full path outside this project's checkouts; whatever the permissions, it never amends, skips the hooks, moves or deletes a tag, takes back a published version, changes the npm account, or runs `npm version`. Index it in `design/adrs/README.md`. Describe both permissions in their own rows of the permissions table and their own bullets of `design/system/strategic-agents.md`, their own list items under the section of `docs/users/flai.md` on what the assistant may do, and where S-0974 described `publish_repos` in `design/system/project-manifest.md`, `design/system/flai-cli.md`, `design/workflows/roles/README.md` and its template copy. Add the change to `template/CHANGELOG.md`.

It waits for T-4135, the last of the behaviour it describes.

## Done when

- The ADR is accepted, refines ADR-0380 and ADR-0383, and is indexed.
- `design/system/strategic-agents.md`, `docs/users/flai.md`, and `docs/operators/settings.md` (its rows from T-4130 and T-4133) describe both permissions, their risks, and what stays refused.
- `flai check --strict` and `flai test` pass on the changed paths.

## Notes
