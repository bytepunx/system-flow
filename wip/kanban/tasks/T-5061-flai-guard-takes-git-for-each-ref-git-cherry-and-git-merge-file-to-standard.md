---
id: T-5061
type: task
nature: improvement
title: flai guard takes git for-each-ref, git cherry, and git merge-file to standard output as reads
status: backlog
parent: S-1171
owner: alex
created: 2027-01-02T12:17:20Z
updated: 2027-01-02T12:17:20Z
transitions: []
stream: S-1171
tags: [cli]
touches: [flai/internal/guard/guard_tables.go, flai/internal/guard/guard_test.go]
---
# T-5061 flai guard takes git for-each-ref, git cherry, and git merge-file to standard output as reads

## Work

It waits for no task: it changes the tables of git commands alone.

I-0529 names three git commands that change nothing and that the guard refuses a sub-agent and a strategic role, on a line or in a script it reads.

- Add `for-each-ref` and `cherry` to `gitReads` in `flai/internal/guard/guard_tables.go`. Neither has a form that writes.
- `git merge-file` writes its first operand unless it is given `-p` or `--stdout`, so it belongs in `gitListForms`, where those two flags make it a read. Its `-L`, `--marker-size`, and `--diff-algorithm` may take the next word as their value. Mind a label glued to its flag: in `-Lp` the `p` is the label, so the command still writes, while in `-qp` the `p` is the flag.

Leave `git range-diff` alone: S-1188, a story of its own, adds it.

## Done when

- [ ] Cases in `flai/internal/guard/guard_test.go` pass a task sub-agent, a read-only one, and the planner `git for-each-ref`, `git cherry`, and `git merge-file` with `-p`, `--stdout`, and `-qp`, and each of them in a script file the guard reads.
- [ ] Cases refuse `git merge-file a b c`, `git merge-file -L p a b c`, `git merge-file -Lp a b c`, `git merge-file -q a b c`, and `git cherry-pick`.
- [ ] A read-only sub-agent's `git merge-file -p a b c > x` is still refused for the file it writes.

## Notes
