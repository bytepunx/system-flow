---
id: T-5084
type: task
nature: improvement
title: The operators guide no longer lists serving a removed project again as a gap, and I-0552 is closed
status: backlog
parent: S-1177
owner: alex
created: 2027-01-02T12:49:13Z
updated: 2027-01-02T12:49:13Z
transitions: []
stream: S-1177
tags: [docs]
touches: [docs/operators/index.md, docs/operators/runbooks/backup.md, design/issues/I-0552-a-project-the-dashboard-stopped-serving-is-served-again-only-in-a-shell-with.md, design/issues/summary.md]
after: [T-5082, T-5083]
---
# T-5084 The operators guide no longer lists serving a removed project again as a gap, and I-0552 is closed

## Work

It waits for T-5082 and T-5083, whose behaviour it describes and names as the fix.

- **The shell list.** Under "What you still do in a shell" in `docs/operators/index.md`, the row on `flai serve project add <root>` names I-0552 as a gap. Do not delete the row: `MergerCanRun` and `StoryAgentCanRun` in `flai/internal/serve` still name the command, and `operator_text_test.go` needs a row for it. Rewrite it for what is left, a project `flai serve` does not serve and the Projects page does not list. The reason is that the dashboard reaches a project only through the flai that serves it ([ADR-0029](../../../design/adrs/0029-the-dashboard-reaches-a-project-only-through-flai-on-the-host.md)), so it cannot know of that folder. Say that adding the folder above it under Import folders serves a git repository there without a shell, and that a project you removed comes back with **Serve** on the Projects page.
- **The rest of the guide.** The item "Which projects it serves" says that `remove` lists every project whose folder is there, and that the page serves it again. "Where its files are", and the row of `removed.json` in `docs/operators/runbooks/backup.md`, no longer say that the list holds only projects below a folder.
- **The issue.** Run `flai issue close I-0552 --reason "<what fixed it>"`, naming S-1177, and have the summary follow.

## Done when

- [ ] The row gives the reason the step stays, names no open issue, and the tiers `operator-text` and `no-host-commands` pass.
- [ ] No document says that a removed project is served again only in a shell, or that the list holds only projects below a folder.
- [ ] I-0552 is closed with a reason that says what fixed it, and `design/issues/summary.md` no longer lists it as open.
- [ ] `flai check --strict` and the markdown lint pass.

## Notes
