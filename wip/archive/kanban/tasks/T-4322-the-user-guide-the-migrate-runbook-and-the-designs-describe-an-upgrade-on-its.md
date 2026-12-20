---
id: T-4322
type: task
nature: feature
title: The user guide, the migrate runbook, and the designs describe an upgrade on its own branch
status: done
parent: S-1017
owner: alex
created: 2026-12-19T19:42:48Z
updated: 2026-12-20T00:26:30Z
transitions:
  - to: ready
    at: 2026-12-20T00:23:53Z
    by: agent-S-1017
  - to: in-progress
    at: 2026-12-20T00:23:53Z
    by: agent-S-1017
  - to: done
    at: 2026-12-20T00:26:30Z
    by: agent-S-1017
stream: S-1017
tags: [cli, template]
touches: [docs/users/flai.md, docs/operators/runbooks/migrate.md, design/system/template.md, design/system/flai-cli.md]
after: [T-4321]
usage:
  source: log
  seconds: 157
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 182
      output: 15129
      cache_read: 1923918
      cache_write: 71483
      cost: 1.1415
---
# T-4322 The user guide, the migrate runbook, and the designs describe an upgrade on its own branch

## Work

Add `An upgrade on its own branch` under `Upgrade to a newer template` in `docs/users/flai.md`; say under `A project to a newer template` in `docs/operators/runbooks/migrate.md` how to run a session, approve its files, and finish or abandon it; add `The upgrade session` under `An assisted upgrade` in `design/system/template.md`; and give the session's subcommands their own row or sentence in `design/system/flai-cli.md`. Write each in its own subsection, apart from S-1016's. It waits for T-4321: it describes the commands as built.

## Done when

The four documents describe a session as built, each in its own subsection.

## Notes
