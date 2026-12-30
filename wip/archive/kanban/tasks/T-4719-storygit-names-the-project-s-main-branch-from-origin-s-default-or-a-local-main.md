---
id: T-4719
type: task
nature: remediation
title: storygit names the project's main branch from origin's default or a local main or master, and says when the main checkout is not on it
status: done
parent: S-1095
owner: alex
created: 2026-12-30T12:56:59Z
updated: 2026-12-30T13:20:11Z
transitions:
  - to: ready
    at: 2026-12-30T13:15:32Z
    by: agent-S-1095
  - to: in-progress
    at: 2026-12-30T13:15:33Z
    by: agent-S-1095
  - to: done
    at: 2026-12-30T13:20:11Z
    by: agent-S-1095
stream: S-1095
tags: [cli]
touches: [flai/internal/storygit/projectmain.go, flai/internal/storygit/projectmain_test.go, design/adrs/0418-a-template-upgrade-session-starts-and-finishes-only-on-the-project-s-main.md, design/adrs/README.md]
usage:
  source: log
  seconds: 278
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 263
      output: 8971
      cache_read: 1295547
      cache_write: 83001
      cost: 1.0971
    - model: claude-sonnet-5-6
      input: 31
      output: 14664
      cache_read: 809760
      cache_write: 185036
      cost: 0.6903
---
# T-4719 storygit names the project's main branch from origin's default or a local main or master, and says when the main checkout is not on it

## Work

First, since T-4720's refusals read it. `storygit.MainBranch` answers the branch checked out in the main checkout, whatever it is, so nothing in flai can tell a checkout left on another branch. Read the answer on the plan's thread first: it stands over the rule below.

Add to `flai/internal/storygit/projectmain.go`, with the runner passed in as the package's other functions take it:

1. **The project's main branch.** The first of these that exists:
   - the branch `refs/remotes/origin/HEAD` names, when the repository has it as a local branch;
   - the local branch `main`;
   - the local branch `master`;
   - the branch checked out, for a project whose one main branch has another name.
2. **A check that the main checkout is on it.** It answers the main branch's name when that is the branch checked out. Otherwise it refuses with an error a caller can tell apart, holding both names. A detached HEAD is refused too, naming the main branch to check out.

The error's words say which branch is checked out, which is main, and what to do: commit or carry over the uncommitted files, then `git switch <main>` in the main checkout. When origin's default is what named main, they add that `git remote set-head origin <branch>` corrects a wrong default.

Leave `MainBranch` and its callers as they are. What an acceptance, a sync, or a publish does on a checkout off main is I-0490's, which S-1096 remediates and which may use this check.

## Done when

- Tests with a fake runner, which run under `-short`, cover each source of the main branch in its order, and a checkout on it.
- They cover the failures: a checkout on another branch, a detached HEAD, with and without a main branch to name, an origin default with no local branch of that name, no `origin/HEAD`, and a git command that fails for another reason, whose error is returned and not read as "no such branch".
- `flai test` passes on both files.

## Notes
