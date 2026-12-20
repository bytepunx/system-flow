---
id: T-4324
type: task
nature: feature
title: The merger's role file, in the template, in this repository, and in flai's baseline
status: done
parent: S-1018
owner: alex
created: 2026-12-19T19:43:01Z
updated: 2026-12-20T01:39:08Z
transitions:
  - to: ready
    at: 2026-12-20T00:52:17Z
    by: agent-S-1018
  - to: in-progress
    at: 2026-12-20T00:52:17Z
    by: agent-S-1018
  - to: done
    at: 2026-12-20T01:39:08Z
    by: agent-S-1018
stream: S-1018
tags: [cli, template, agents]
touches: [template/root/design/workflows/roles/merger.md, design/workflows/roles/merger.md, flai/internal/roles/baseline/merger.md, design/workflows/roles/README.md, template/root/design/workflows/roles/README.md, template/CHANGELOG.md, flai/internal/roles/baseline.go, flai/internal/roles/roles.go, flai/internal/conventions/conventions.go, flai/internal/metrics/testdata/good/design/workflows/roles/merger.md, flai/internal/metrics/testdata/good.stats.golden.json, flai/internal/statsread/testdata/good-report.json, flai/internal/check/roles_test.go, flai/internal/harness/harness_test.go, flai/internal/hostapi/hostapi_test.go, flai/internal/hostapi/settings_test.go, flai/internal/hostapi/settings_roles_test.go, flai/cmd/check_stats_test.go, flai/cmd/role_test.go, flai/cmd/serve_actions_test.go, flai/cmd/serve_harness_test.go]
usage:
  source: log
  seconds: 2811
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 857
      output: 40438
      cache_read: 9711340
      cache_write: 305615
      cost: 4.5456
---
# T-4324 The merger's role file, in the template, in this repository, and in flai's baseline

## Work

Write `merger.md` in ADR-0207's format, as ADR-0398 §4 fixes it: `name: merger`, `role: merge`, `action: template-upgrade`, `trigger: [asked]`, `item: none`, `works_story: false`, `charge: none`, `topics: [template]`, `files: [.flai-cache/upgrade/worktree/]`, commands `flai upgrade status` and `flai upgrade resolve` beside the reads, and a `start` prompt (ADR-0250) naming the session's worktree. Its body tells it to read, for each pending file of the session, the base, template, and project copies under `.flai-cache/upgrade/base/`, `template/`, and `project/`, and the blocks `flai upgrade status <path>` lists as `start` left them; to carry the project's customizations over the new template by rewriting the file in the worktree; to record each block it settles with `flai upgrade resolve <path> <block> --note "<how>"`, and each it cannot settle with `--open` and a note saying why; never to commit, approve, finish, or abandon; and to leave `.claude/` and `.mcp.json` to the operator. Put the same bytes in `template/root/design/workflows/roles/`, `design/workflows/roles/`, and `flai/internal/roles/baseline/` (D-0433), register it in `baseline.go` and `roles.go`, give it its verb in `conventions.go`, name it in both roles READMEs, and add a line to `template/CHANGELOG.md` under `## Unreleased`. Where the role file's checks (`roles.file`, `roles.grant`, `roles.definition`) refuse a `files` entry under `.flai-cache/`, widen them for this one built-in entry and say so. It waits for no task: the role file names the resolve command as T-4323 builds it.

## Done when

`flai role list` and `flai role show merger` show the role, `TestBaselineIsTheTemplatesRoles` passes, and `flai check --strict` validates the file.

## Notes
