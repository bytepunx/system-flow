---
id: T-4540
type: task
nature: improvement
title: The dashboard design and its user guide say the review page follows threads and edits as they happen
status: backlog
parent: S-1066
owner: alex
created: 2026-12-24T17:23:09Z
updated: 2026-12-24T17:23:09Z
transitions: []
stream: S-1066
tags: [dashboard]
touches: [design/system/flaiover-dashboard.md, docs/users/flaiover.md]
after: [T-4539]
---
# T-4540 The dashboard design and its user guide say the review page follows threads and edits as they happen

## Work

Criterion 5. It waits for T-4539, so that it describes what the story built.

- `design/system/flaiover-dashboard.md`: in the review page's section, which events it follows and what it reads again, and Reply and Resolve on a blocking thread.
- `docs/users/flaiover.md`: that the review page shows blockers as they are, with no reload, and that a blocking thread can be resolved there.

## Done when

- Both documents describe the behaviour in the present tense, with no forward reference to unstarted stories.
- `flai check --strict` and the markdown lint pass. The `design-routes` test passes.

## Notes

Drafted by planner-E-0045.
