---
id: S-1096
type: story
nature: improvement
title: Git state in the main checkout that stops a publish or a landing is put right only in a shell
status: backlog
owner: alex
created: 2026-12-30T12:33:00Z
updated: 2026-12-30T12:33:00Z
transitions: []
tags: []
agent:
  harness: claude-code
  model: claude-opus-5-6
  config:
    effort: high
  roles:
    explore:
      model: claude-haiku-5-5
draft: true
cost_of_delay:
  inputs:
    time_lost_per_cycle: 30m
    by: flai
    at: 2026-12-30T12:33:00Z
---
# S-1096 Git state in the main checkout that stops a publish or a landing is put right only in a shell

## Goal

This story remediates [I-0490](../../../design/issues/I-0490-git-state-in-the-main-checkout-that-stops-a-publish-or-a-landing-is-put-right.md), "Git state in the main checkout that stops a publish or a landing is put right only in a shell". The issue recommends this solution:

S-1046 puts right the uncommitted changes that hold a landing, an acceptance, or the preflight. The host API's write `main.stash` sets aside only the files a hold names, in a stash named for the hold, `flai: <hold> hold for <story> at <time>`, and never drops one. The action **Set the changes aside** carries it on the merge queue panel's held-back row, on an acceptance refused as `dirty_main`, on a hand `flai accept --batch` of a story the landing held back, and on the preflight hold's thread for the files a tier's lint fails on.

What stays open here:

- A remote that has moved. A merge over the remote can conflict, and only the merger settles a conflict, so the fetch, the rebase, and the publish again stay a shell step.
- Adding the remote, with `git remote add origin`.
- Deleting a story's branch from the remote, with `git push origin --delete`, when flai could not.
- Restoring a stash **Set the changes aside** made: found by its name with `git stash list`, restored with `git stash apply <stash>`.
- A main checkout left on another branch, as in the instance of 2026-12-20.
- The other rows of the inventory in `design/system/flaiover-dashboard.md` that name this issue as their gap, such as A24, B6, B7, B14, B92, B117, and C43 for a moved remote.

## Acceptance criteria
- [ ] The cause I-0490 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0490 is closed with `flai issue close I-0490 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0490. time_lost_per_cycle 30m: 30m per occurrence × 2 occurrences ÷ 2 cycles of 168h (first reported 2026-12-16T16:26:27Z, 13.8 days before this story).
