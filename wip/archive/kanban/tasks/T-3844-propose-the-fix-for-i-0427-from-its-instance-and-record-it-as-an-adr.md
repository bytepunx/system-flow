---
id: T-3844
type: task
nature: research
title: Propose the fix for I-0427 from its instance and record it as an ADR
status: done
parent: S-0911
owner: alex
created: 2026-12-09T05:06:20Z
updated: 2026-12-09T10:08:22Z
transitions:
  - to: ready
    at: 2026-12-09T10:07:48Z
    by: agent-S-0911
  - to: in-progress
    at: 2026-12-09T10:07:49Z
    by: agent-S-0911
  - to: done
    at: 2026-12-09T10:08:22Z
    by: agent-S-0911
stream: S-0911
tags: [flai, issues]
touches: [design/adrs/README.md]
usage:
  source: log
  seconds: 33
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 4
      output: 27
      cache_read: 525445
      cache_write: 2855
      cost: 0.1781
---
# T-3844 Propose the fix for I-0427 from its instance and record it as an ADR

## Work

Reproduce I-0427 from its one instance: an issue file written in the main checkout and left uncommitted, a story made from it, and `flai issue close <id> --reason ... --commit` run in that story's worktree, which answers `<id> not found` because the worktree, branched from main's commit, has no copy (S-0858 with I-0426, D-0695). Find every path that leaves the issue uncommitted when the story is made: `flai issue story` without `--autocommit`, the MCP tool `issue_story`, and an issue another writer left in the main checkout, such as an analyzer's.

Weigh at least these and choose:

- At the root (T-3846): when `flai story start` or `flai stream open` cuts the story's branch, first commit on main the issue files the story remediates, and `design/issues/summary.md`, when the main checkout holds them uncommitted, as ADR-0248's acceptance already commits main's uncommitted design files.
- At the close (T-3849): `flai issue close` and `issue_close`, run for a story whose worktree lacks the issue while the main checkout holds it, close it in the main checkout and say it is left for the acceptance to commit, in place of `not found`; with `--commit`, commit nothing of it on the branch and say so.
- At the making: `flai issue story` and `issue_story` always commit the issue they name, as `--autocommit` does. Add a task for it if it is chosen.

Say which a rebase settles cleanly, given S-0912's case of a close on the branch meeting main's remediation line. Record the choice with `flai adr new`, naming I-0427. Ask the operator on a thread on S-0911 only when the choice changes what the operator sees or commits on main beyond what ADR-0248 already does.

T-3846 and T-3849 wait for this task because each builds one of the options; cancel the one the decision leaves out, saying why in the narrative's Decisions.

## Done when

- An ADR records the chosen fix, the options left out and why, and names I-0427.
- The narrative's Decisions say which of T-3846 and T-3849 stand.

## Notes
