---
id: T-4314
type: task
nature: feature
title: Merge a project's file over the new render three ways and give each line its class
status: backlog
parent: S-1016
owner: alex
created: 2026-12-19T19:42:03Z
updated: 2026-12-19T19:42:03Z
transitions: []
stream: S-1016
tags: [cli, template]
touches: [flai/internal/upgrade/provenance.go, flai/internal/upgrade/provenance_test.go]
---
# T-4314 Merge a project's file over the new render three ways and give each line its class

## Work

In `flai/internal/upgrade/provenance.go`, take three texts, the base, the new render, and the project's file, merge the project's changes over the new render, and give each line of the result its class as S-1015's ADR names them: unchanged template line, project line, project line dropped, template line dropped, or conflict. Group conflicting lines into blocks, each with its base, template, and project text. Give the same classification for any result text against the three, so a file a merge agent wrote is classified too. With no base, each line that differs from the new render is a conflict. Test a file the project never changed, one it added lines to, changes in different places and in the same place, a marker file, and no base. It waits for no task: it works on texts alone.

## Done when

Each line of a merged or given result gets its class and conflicts come in blocks, for every case the story names, under tests.

## Notes
