---
id: T-4313
type: task
nature: feature
title: Render the previous template version from the lock as the merge base
status: backlog
parent: S-1016
owner: alex
created: 2026-12-19T19:41:59Z
updated: 2026-12-19T19:41:59Z
transitions: []
stream: S-1016
tags: [cli, template]
touches: [flai/internal/upgrade/base.go, flai/internal/upgrade/base_test.go]
---
# T-4313 Render the previous template version from the lock as the merge base

## Work

Add a function in `flai/internal/upgrade/base.go` that renders, in memory, the template at the repo, ref, version, and variables `system-flow.lock.yaml` records, through `template.Resolve` and `template.Render` with `Options.Collect`, and answers each rendered path's text. When no base can be rendered, it answers why: no lock, a local template directory whose old content is gone, or a ref the remote no longer has. Test each case with a local git template holding two tagged versions. It waits for no task: it reads only the lock and the template packages.

## Done when

The base renders from a lock's recorded version and variables, and each case with no base answers its reason, under tests.

## Notes
