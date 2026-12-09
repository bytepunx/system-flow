---
id: ADR-0352
title: "flai story start and flai stream open commit the main checkout's uncommitted issue files on main, in a commit of their own, before they cut a new story branch whose story one of those issues names as made from it"
status: accepted
date: 2026-12-09
supersedes: []
superseded_by: []
refines: [ADR-0248]
---

# ADR-0352 flai story start and flai stream open commit the main checkout's uncommitted issue files on main, in a commit of their own, before they cut a new story branch whose story one of those issues names as made from it

## Context

[I-0427](../issues/I-0427-a-story-made-from-an-issue-that-is-still-uncommitted-in-the-main-checkout.md) records S-0858, made from I-0426 while the main checkout held I-0426's file untracked. The orchestrator had recorded the issue with `flai issue new` and made the story from it with `flai issue story` five seconds later, neither committing. `flai story start` cut `story/S-0858` from main's commit, so the story's worktree had no copy of I-0426, and `flai issue close I-0426 --commit` there answered `I-0426 not found`. The agent closed it in the main checkout without `--commit` and left it for the acceptance to commit ([ADR-0248](0248-every-acceptance-commits-the-main-checkout-s-uncommitted-files-under-wip-design.md)); D-0695 records that workaround, and every story since has had to judge which case it is in.

An issue file is left uncommitted in the main checkout whenever it is written there without `--autocommit`: `flai issue new`, `bump`, and `story` from a shell or a strategic agent, the MCP tools `issue_new`, `issue_bump`, and `issue_story`, and the close-out's notes outside the story. `flai issue story` and `issue_story` also write the line `Story S-nnnn remediates this issue, created from it at ...` into the issue's `## Remediation`, uncommitted, even when the issue itself is on main. The dashboard's story creation commits the story and the issue, so its stories do not meet this.

The same uncommitted remediation line is what S-0912's case meets: the story closes the issue on its branch, from a base without the line, and the acceptance later commits main's line, so the rebase finds both sides changed the same section.

## Decision

flai story start and flai stream open commit the main checkout's uncommitted issue files on main, in a commit of their own, before they cut a new story branch whose story one of those issues names as made from it.

- **When.** Only when the story's branch is cut new from the main branch: this clone has no `story/S-nnnn` and none was fetched. A branch that exists already, locally or on the remote, is checked out as before.
- **What triggers it.** An issue in the main checkout's issues folder whose `## Remediation` names the story as made from it (`issues.StoriesMade`), and whose file git reports as untracked or changed there.
- **What is committed.** Every uncommitted path under the main checkout's issues folder, the issue files and `summary.md` together, staged with `git add` and committed with that folder as the only pathspec, as `chore: [S-nnnn] commit the issues it remediates before its branch is cut`. The summary is generated from every issue file in the folder, so committing the folder whole keeps the committed summary true to the committed files; committing one issue file alone would leave main's summary naming an issue it lacks, or lacking one it has. Nothing outside the issues folder is staged or committed, and what the index held staged elsewhere stays staged.
- **A commit that fails** is logged as a warning naming the paths, and the branch is cut as before, so a story never fails to start for it. Its agent then closes the issue in the main checkout without `--commit`, as D-0695 says.

`flai issue close --commit` in the story's worktree then finds the issue, with its remediation line in the branch's base, and commits the close on the branch.

## Consequences

- A story made from an issue in any way has the issue file in its worktree, and closes it there with `--commit`, as every other story does.
- The remediation line is in the branch's base, so a close on the branch and the line never meet in a rebase, which removes S-0912's case for every story started after this.
- The main branch gains a commit at a story's start, beside the acceptances' and the dashboard's. It holds only files flai wrote in the issues folder, which ADR-0248's acceptance would have committed anyway.
- Issue files another writer left uncommitted in the same folder are committed with the story's, a little earlier than the next acceptance would have.

## Alternatives considered

- **Fall back to the main checkout's copy at the close.** `flai issue close` and `issue_close` in a worktree that lacks the issue would close the main checkout's copy and leave it for the acceptance. Lost: the close would not be on the story's branch, `--commit` would commit nothing while saying it was asked to, and S-0912's conflict between the close and main's remediation line would remain for every issue that is on main.
- **Always commit at the making.** `flai issue story` and `issue_story` would commit the issue they name, as `--autocommit` does. Lost: it covers only stories made after the change and through those two calls; a story made earlier, or an issue another writer bumped uncommitted after the story was made, still misses. The start is the one moment that sees what the branch is cut from.
- **Commit the issue file alone.** Lost: main's committed `summary.md` would then disagree with its committed issue files, and the branch's `flai check` reports `issues.summary`.
- **Commit the whole shared set of ADR-0248 at every start.** Lost: it would commit `wip/` and the digest at every start, which nothing here needs.
