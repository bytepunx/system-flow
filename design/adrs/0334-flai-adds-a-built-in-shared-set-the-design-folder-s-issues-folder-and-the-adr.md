---
id: ADR-0334
title: "flai adds a built-in shared set, the design folder's issues folder and the ADR index, to claims.shared wherever it judges an overlap, and flai task done's change notice leaves out issue files as it leaves out the generated files"
status: accepted
date: 2026-11-29
supersedes: []
superseded_by: []
refines: [ADR-0096, ADR-0154, ADR-0228]
topics: [cli, manifest, workflow]
---

# ADR-0334 flai adds a built-in shared set, the design folder's issues folder and the ADR index, to claims.shared wherever it judges an overlap, and flai task done's change notice leaves out issue files as it leaves out the generated files

## Context

[I-0432](../issues/I-0432-a-project-that-lists-no-shared-paths-gets-overlap-conversations-on-design.md) came from the authstar project, where it was recorded three times as I-0020, I-0022, and I-0034. It counts eight occurrences from 2026-11-09 to 2026-11-27, of 5m to 10m each:

- 2026-11-09 and 2026-11-10: S-0008's agent answered seven messages alike, all on `design/issues/summary.md`.
- 2026-11-10: S-0007's agent was started again for each other story that recorded an issue.
- 2026-11-14 and 2026-11-15: S-0014's agent was woken by four stories over two issue files, and two ready stories were held until it shared the path.
- 2026-11-27: again on `design/issues/summary.md`.

A story that records or bumps an issue with `--commit` widens its claim to the issue's file and to `design/issues/summary.md`. Every other open story that recorded an issue claims the summary too. So flai holds ready stories on it, `flai check` reports `wip.overlap`, a grown claim opens a conversation ([ADR-0121](0121-flai-tells-two-stories-of-a-trial-merge-conflict-or-a-grown-overlap-with-a.md)), flai serve asks about a held story ([ADR-0134](0134-flai-serve-asks-the-agent-of-a-story-in-progress-about-each-ready-story-it.md)), and `flai task done` messages each story that claims an issue file the commit changed. Each one starts an agent.

Every answer is the same, because none of these paths can truly conflict:

- flai writes `design/issues/summary.md` from the issue files, and writes it again at every rebase that stops on it ([ADR-0098](0098-flai-stream-sync-and-flai-accept-regenerate-design-issues-summary-md-when-a.md), [ADR-0228](0228-flai-generates-the-adr-index-from-the-adr-files-and-checks-the-issues-summary.md) §3).
- flai writes `design/adrs/README.md` from the ADR files in the same way (ADR-0228 §1).
- Two stories that bump one issue file each add instances, and a rebase merges them by instances ([ADR-0126](0126-a-rebase-of-a-story-branch-merges-an-issue-file-both-sides-changed-by-its.md)). A new issue is a new file.

[ADR-0096](0096-a-story-in-review-holds-nothing-an-overlap-inside-the-manifest-s-shared-paths.md) §2 frees such paths only when the manifest's `claims.shared` lists them. The template's `system-flow.yaml.tmpl` ships `<design>/adrs` and `<design>/issues` there. But `flai upgrade` never renders `system-flow.yaml` again: it updates only its `template` fields. authstar's manifest, written on 2026-10-20, had no `claims` block, and no upgrade gave it one. system-flow's own manifest lists both paths, which is why this repository did not see it. A project meets it until its operator learns to add the paths. authstar's operator added them on 2026-11-29.

[ADR-0154](0154-a-reply-may-settle-a-conversation-which-then-awaits-neither-story-and-flai.md) §4 leaves the generated files out of `flai task done`'s notice, but not the issue files, which are not generated.

## Decision

**flai adds a built-in shared set, the design folder's issues folder and the ADR index, to `claims.shared` wherever it judges an overlap, and `flai task done`'s change notice leaves out issue files as it leaves out the generated files.** This refines ADR-0096, ADR-0154, and ADR-0228.

1. **The built-in shared set.** flai keeps two patterns of its own: the design folder's `issues` folder, `<layout.design>/issues`, and the ADR index, `<layout.design>/adrs/README.md`. By default they are `design/issues` and `design/adrs/README.md`.
   - `Repo.SharedClaims` appends them after the manifest's own patterns. Every reader of that method sees them: the ready-story hold, `flai check`'s `wip.overlap` and `touches.folder`, the grown-claim message when a write grows a claim onto another open story's (ADR-0121), flai serve's ask about a held story (ADR-0134), the acceptance notice (ADR-0228 §5), the merge queue's classification of a stop, `flai stats`' claims figures, and the section merge's shared markdown.
   - A project cannot remove them. A project that already lists `design/issues` or `design/adrs` gains nothing new.
   - `flai shared list`, the MCP tool `shared_paths`, and the settings keep listing only the manifest's own patterns. The checks of `claims.shared` patterns, `Claims.Errors` and `SharedLines`, still read only the manifest's own list, so a finding always names a line of the file.
2. **No notice for an issue file.** `flai task done`'s change notice to other open stories leaves out every file under the issues folder, as it already leaves out `design/issues/summary.md` and the ADR index (ADR-0154 §4). A task commit that only records or bumps issues tells no other story.
3. **Unchanged.** The trial merge at `flai stream sync` already leaves out the summary, the ADR index, and the issue files (ADR-0098, ADR-0126, ADR-0157, ADR-0228), and the rebase merges stay as they are. A settled message still shows in `wait_for_events`, as ADR-0154 §2 keeps it, and flai serve starts no agent for it.

## Consequences

- A project that lists no shared paths is held, warned, and woken on none of the issues folder and the ADR index. authstar's eight occurrences would not have happened.
- A real conflict on these paths is not possible: flai writes the two indexes again, and merges an issue file by instances. A conflict on the rest of `design/adrs`, such as two supersedes of one ADR, is still caught.
- What an operator reads in `flai shared list` is not the whole set flai judges by. The operator documentation and the guide for `flai shared` say the built-in set is always added and need not be listed.
- A pattern of the built-in set never shows as a `claims.shared` finding, since it is on no line of the manifest.
- An older flai judges by the manifest's list alone, as before.

## Alternatives considered

- **A `flai check` advisory telling the operator to add the paths.** It reaches only the operator, and agents are woken until the operator acts. The template already ships the paths, and that did not reach authstar.
- **Build in the whole `design/adrs` folder.** A supersede edits an existing ADR's front matter, and two stories can truly conflict there. Only the generated index is built in.
- **Drop settled entries from `wait_for_events`.** It is a separate decision, and flai serve already starts no agent for them (ADR-0154 §2). Out of scope.
