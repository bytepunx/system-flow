---
id: T-4322
type: task
nature: feature
title: The user guide, the migrate runbook, and the designs describe an upgrade on its own branch
status: backlog
parent: S-1017
owner: alex
created: 2026-12-19T19:42:48Z
updated: 2026-12-19T19:42:48Z
transitions: []
stream: S-1017
tags: [cli, template]
touches: [docs/users/flai.md, docs/operators/runbooks/migrate.md, design/system/template.md, design/system/flai-cli.md]
after: [T-4321]
---
# T-4322 The user guide, the migrate runbook, and the designs describe an upgrade on its own branch

## Work

Add `An upgrade on its own branch` under `Upgrade to a newer template` in `docs/users/flai.md`; say under `A project to a newer template` in `docs/operators/runbooks/migrate.md` how to run a session, approve its files, and finish or abandon it; add `The upgrade session` under `An assisted upgrade` in `design/system/template.md`; and give the session's subcommands their own row or sentence in `design/system/flai-cli.md`. Write each in its own subsection, apart from S-1016's. It waits for T-4321: it describes the commands as built.

## Done when

The four documents describe a session as built, each in its own subsection.

## Notes
