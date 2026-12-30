---
id: T-4739
type: task
nature: improvement
title: The design and the guides say what flai serve does about a flai release that is never published
status: backlog
parent: S-1098
owner: alex
created: 2026-12-30T13:16:53Z
updated: 2026-12-30T13:16:53Z
transitions: []
stream: S-1098
tags: [cli]
touches: [design/system/flai-cli.md, design/tech/ci.md, docs/operators/index.md, docs/operators/runbooks/backup.md, docs/users/flai.md]
after: [T-4738]
---
# T-4739 The design and the guides say what flai serve does about a flai release that is never published

## Work

Waits for T-4738, whose ADR, thread, and record these describe.

- `design/system/flai-cli.md`: a list item of its own after "It catches up, or asks", with the wait, the thread, its end, the record, and the log lines. Leave that item's text alone.
- `docs/operators/index.md` § "Keeping the host's flai current": a list item of its own, saying what the thread means, what to look at in the run, that a fix is published under a newer tag, and that the thread then resolves itself. Say too that a tag with no run may be one of more than three pushed at once, which start no workflow (D-0067).
- `docs/operators/runbooks/backup.md`: a row for `release-waits.json`, saying what is lost without it.
- `docs/users/flai.md`: one paragraph after the one on the upgrade thread, linking to the operators guide.
- `design/tech/ci.md`: flai reads the runs of `release-flai.yml` by its file name, so a rename changes `flai/internal/selfupgrade` with it.

## Done when

- Each of the five documents says what the code does, checked against it and the ADR.
- No document still says that an unpublished release is only logged.
- `flai check --strict` and the markdown lint pass on them.

## Notes
