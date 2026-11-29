---
id: T-3663
type: task
nature: remediation
title: flai guard reads the words after a known flai command as its arguments, not as programs, but for what flai kluster exec runs
status: done
parent: S-0858
owner: alex
created: 2026-11-29T07:38:07Z
updated: 2026-11-29T07:49:49Z
transitions:
  - to: ready
    at: 2026-11-29T07:40:27Z
    by: agent-S-0858
  - to: in-progress
    at: 2026-11-29T07:40:27Z
    by: agent-S-0858
  - to: done
    at: 2026-11-29T07:49:49Z
    by: agent-S-0858
stream: S-0858
tags: [flai, guard]
touches: [flai/internal/guard/guard_refusals.go, flai/internal/guard/curate_test.go, flai/internal/guard/guard_test.go]
usage:
  source: log
  seconds: 562
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 17
      output: 1843
      cache_read: 2036605
      cache_write: 20315
      cost: 0.6068
  strategic:
    - kind: orchestrator
      seconds: 6
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 1
          output: 11
          cache_read: 31655
          cache_write: 687
          cost: 0.0104
---
# T-3663 flai guard reads the words after a known flai command as its arguments, not as programs, but for what flai kluster exec runs

## Work

In `Guard.refuse` (`flai/internal/guard/guard_refusals.go`), once a word is `flai` or `flai.sh` run with a command in `g.Commands`, stop looking at the words after it as programs: they are flai's arguments, so a flag value such as `--topic git` no longer takes the `git` branch. For `flai kluster exec <story> -- <command>`, check the words after its `--` as a simple command with `refuse`, as the scan reaches them today, so a command it runs is still refused where it is refused now. A `flai` word whose command the guard does not know keeps today's scan of the words after it.

Tests, written first so they fail before the change:

- `flai/internal/guard/curate_test.go`: the curator's `flai digest new "<fact>" --kind decision --source S-0857 --topic git --topic go --topic code --body-file -` passes, the call TH-1339 was refused, beside `TestTheCuratorReadsAndWritesDigestEntries`.
- `flai/internal/guard/guard_test.go`: the planner's and the analyzer's own calls with `git` as a flai flag's value followed by more words pass; `flai kluster exec S-0001 -- git push`, `flai show S-0001; git push`, `env git push`, and `sh -c 'git push'` stay refused to each role that is refused them today.

No `after`: it is the story's first layer.

## Done when

- The curator's `flai digest new` with `--topic git` followed by more flags passes the guard, and the test that shows it failed before the change.
- Every guard test passes, the cases that must stay refused among them, and `flai test` on the three files passes.

## Notes
