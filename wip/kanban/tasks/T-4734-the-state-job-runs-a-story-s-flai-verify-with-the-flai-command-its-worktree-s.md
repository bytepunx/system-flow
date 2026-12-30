---
id: T-4734
type: task
nature: remediation
title: The state job runs a story's flai verify with the flai.command its worktree's manifest names, by an ADR
status: done
parent: S-1097
owner: alex
created: 2026-12-30T13:12:31Z
updated: 2026-12-30T13:58:36Z
transitions:
  - to: ready
    at: 2026-12-30T13:49:54Z
    by: agent-S-1097
  - to: in-progress
    at: 2026-12-30T13:49:55Z
    by: agent-S-1097
  - to: done
    at: 2026-12-30T13:58:36Z
    by: agent-S-1097
stream: S-1097
tags: [cli]
touches: [design/adrs/README.md, flai/internal/manifest/flai_command.go, flai/internal/manifest/flai_command_test.go, flai/internal/serve/statejob.go, flai/internal/serve/statejob_flai_test.go, design/adrs/0419-when-the-manifest-in-a-story-s-worktree-names-flai-command-the-state-job-runs.md, flai/internal/manifest/manifest.go]
usage:
  source: log
  seconds: 521
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 3547
      output: 17852
      cache_read: 2861719
      cache_write: 197783
      cost: 2.5258
    - model: claude-sonnet-5-6
      input: 40
      output: 23038
      cache_read: 1396897
      cache_write: 220720
      cost: 0.9219
---
# T-4734 The state job runs a story's flai verify with the flai.command its worktree's manifest names, by an ADR

## Work

First, since the documents and the issues' close describe what it does. Read the answer on the plan's thread first: it stands over what follows.

`runSuite` in `flai/internal/serve/statejob.go` runs each suite on the host as `p.exe()`, flai serve's own executable. The close-out runs the worktree's script, and so the tree's flai. A host behind main then fails a story the close-out passed.

1. **The ADR.** Write it with `flai adr new`, refining ADR-0201 and ADR-0312 §4. The decision: when the manifest in a story's worktree names `flai.command`, the state job runs that command's `flai verify` there, in place of flai serve's own. Record these with it:
   - The container path stays the image's flai, which must hold the version main's `flai.command` prints (ADR-0295 §3), and which the close-out used too.
   - The rebase and the landing stay flai serve's own flai: neither runs `flai check`.
   - The alternative of holding state jobs while flai serve is outdated, and why it lost: it stops the lane until a release is published, and S-1076, the story that repaired the releases, needed the lane.
2. **Reading the key.** Add to `flai/internal/manifest/flai_command.go` a reader that answers the `flai.command` of the manifest at a path without `Load`'s other rules. `Load` refuses a manifest whose `flai.minimum` is above the running flai, which is the very case of a host behind the branch. Keep `Load`'s rule for the path: an absolute path, one that leaves the repository, or one that is not clean is refused.
3. **The state job.** After the rebase step, `runSuite` runs `<worktree>/<flai.command> verify S-nnnn --all --suite <suite>` when the worktree's manifest names one, with the same directory and environment as today. It runs flai serve's own flai when the key is unset, or when the manifest is missing, does not parse, or gives a path the rule refuses, which that flai's verify then reports. The step's reason and a line in the job's log name the command that ran, so that a send-back's thread says which flai judged the story.

Do not hand the command flai serve's own configuration path in `FLAI_CONFIG`. `scripts/env.sh` keeps one that is set, and the tiers' tests would then run against the operator's configuration. Unset, it gives the close-out's.

A wrapper that falls back to the installed flai, as `scripts/flai.sh` does without go, says so in the output, which the log and the thread carry. No version check is needed: the result is then the one of today.

## Done when

- A test reproduces I-0575: flai serve's own flai is a stub that fails its check on `item.unknown-field`, the worktree's manifest names a stub `flai.command` that passes, and the story entering the state stays there with no thread. It fails without the change.
- That test runs both stubs as processes in the worktree, so the path and the directory are exercised, and it runs under `-short`.
- Tests cover the failures of the command: it exits non-zero, it is missing, and it is not executable. Each sends the story back once, with the command named in the reason and the thread.
- Tests cover flai serve's own flai being used: no key, no manifest, a manifest that does not parse, and a refused path, which is never run.
- A test covers a worktree's manifest whose `flai.minimum` is above the running flai: its `flai.command` still runs.
- A test shows a container story still runs the image's flai with the key set.
- The reader's own tests cover each of its answers and refusals.
- The ADR is accepted, with its index row written.
- `flai test` passes on the changed files.

## Notes
