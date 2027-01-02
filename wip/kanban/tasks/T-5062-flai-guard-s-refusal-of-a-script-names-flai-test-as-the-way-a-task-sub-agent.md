---
id: T-5062
type: task
nature: improvement
title: flai guard's refusal of a script names flai test as the way a task sub-agent runs the script's test
status: backlog
parent: S-1171
owner: alex
created: 2027-01-02T12:17:34Z
updated: 2027-01-02T12:22:21Z
transitions: []
stream: S-1171
tags: [cli]
touches: [flai/internal/guard/call.go, flai/internal/guard/guard_refusals.go, flai/internal/guard/guard_scripts_test.go, flai/cmd/guard.go, docs/users/flai-reference.md]
after: [T-5061]
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: orchestrator
      seconds: 13
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 0
          output: 8
          cache_read: 49467
          cache_write: 440
          cost: 0.0627
---
# T-5062 flai guard's refusal of a script names flai test as the way a task sub-agent runs the script's test

## Work

It waits for T-5061, whose git commands the same help lists and whose reads its tests use.

The guard goes on reading an untracked script and refusing the git writes in it, as ADR-0361 says and the decision on TH-1905 keeps. What changes is that a task sub-agent is told how to run its test.

- **The refusal.** When `asSubAgent` in `flai/internal/guard/call.go` refuses a sub-agent that is not read-only a script file, for a command in it or because the guard cannot read it, the message adds that the script's test runs with `flai test <paths>`, given the script and its test. Say it for a script file alone, in every way a shell is given one: named to a shell, `source`, or `.`, redirected or piped in, and run by its path. A refused command on the line itself, a heredoc, and a shell's `-c` keep today's words.
- **The help.** `flai guard --help` says the same and lists the git commands T-5061 added. Generate `docs/users/flai-reference.md` again with `make flai-reference`.

## Done when

- [ ] Tests in `flai/internal/guard/guard_scripts_test.go` show that a task sub-agent may run a new, untracked script that holds `git for-each-ref`, `git cherry`, and `git merge-file -p`.
- [ ] They show that it may run `flai test`, `scripts/flai.sh test`, and the MCP tool `test` on a new script and its test, where the test makes a repository with `git init` and `git commit` in a temporary folder, while running that test directly is refused.
- [ ] They show that running a script with `git commit` or `git push` directly is still refused, in each way a shell is given a file, and that the refusal names `flai test`.
- [ ] They show the words are absent from a read-only sub-agent's refusal, a strategic role's, and the refusal of a git command on the line itself, and present for a script that is missing or over 64 KB.
- [ ] `TestReferenceIsCurrent` passes.

## Notes

The planner read the cause in the code and could not run it, since the guard refuses a planner `flai guard` itself. Write the tests that reproduce I-0529 first.
