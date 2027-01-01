---
id: T-4862
type: task
nature: remediation
title: A story a job sent back with no thread gets its agent from the job's record, and the operator is told
status: done
parent: S-1130
owner: alex
created: 2026-12-31T23:49:12Z
updated: 2027-01-01T00:27:40Z
transitions:
  - to: ready
    at: 2027-01-01T00:08:02Z
    by: agent-S-1130
  - to: in-progress
    at: 2027-01-01T00:08:02Z
    by: agent-S-1130
  - to: done
    at: 2027-01-01T00:16:46Z
    by: agent-S-1130
stream: S-1130
tags: [flai]
touches: [flai/internal/serve/resolvejob.go, flai/internal/serve/resolvejob_test.go, flai/internal/serve/statejob.go, flai/internal/serve/statejob_test.go, flai/internal/serve/agents_start.go, flai/internal/serve/agents_restart.go, flai/internal/harness/harness.go, flai/internal/harness/harness_test.go, design/adrs/README.md, design/adrs/0432-a-send-back-whose-thread-cannot-be-written-starts-the-story-s-agent-from-the.md, flai/internal/serve/agents_launch.go, flai/internal/serve/sendback_record.go, flai/internal/serve/sendback_record_test.go, design/system/flai-cli.md, docs/operators/index.md, flai/internal/sendback/sendback.go, flai/internal/serve/claudecheck.go, flai/internal/serve/curate.go, flai/internal/serve/quoted_output_test.go, flai/internal/serve/tier_schedule.go, flai/internal/serve/tier_schedule_test.go]
after: [T-4860, T-4861]
usage:
  source: log
  seconds: 524
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 470
      output: 11797
      cache_read: 1639794
      cache_write: 100838
      cost: 1.3725
---
# T-4862 A story a job sent back with no thread gets its agent from the job's record, and the operator is told

## Work

A send back whose thread cannot be written for any reason, such as a full disk, still leaves the story in progress with nobody on it. `startAcceptSentBack` in `flai/internal/serve/agents_restart.go` starts an agent only on an open thread.

Record the decision first, in an ADR that refines [ADR-0313](../../../design/adrs/0313-rebase-and-resolve-runs-as-a-flai-serve-job-that-rebases-a-review-story-s.md) and [ADR-0248](../../../design/adrs/0248-every-acceptance-commits-the-main-checkout-s-uncommitted-files-under-wip-design.md): a send back with no thread starts the story's agent from the job's record, and the operator is told. Then build it.

- Have the launcher read each story in progress whose newest rebase and resolve job or state job ended `sent back` with no thread. Start its agent as for a send back with a thread: in its last session where it has one, and with no automatic restart spent.
- Start it once per job. Its newest run must have started before the job ended, and must have ended itself.
- Start none for a story that is blocked by hand, whose agent the operator stopped, whose agent is off or runs elsewhere, or that left the active state.
- Give the prompt in `flai/internal/harness/harness.go` words for a send back with no thread: the job, its reason, and its log, with no thread to read.
- Tell the operator from both jobs' failure path. Journal that the thread could not be opened and why, and open one thread on `system-flow.yaml` by `flai serve` in fixed words, with the error through `mdlint.Fenced`. When that fails too, the journal entry and the log line stand alone.
- Change `untoldAgent` in `flai/internal/serve/statejob.go` and the same words in `resolvejob.go` where they say the agent has not been told, since flai serve now starts it.

It waits for T-4861, which changes the same Go package and two of the same files, and for T-4860, whose fallback leaves only the failures this task handles.

## Done when

- A story either job sent back with no thread has its agent started once, told the job's reason and log, and the operator has the thread and the journal entry.
- Tests cover both jobs, a run with a session and one without, a restart of flai serve between the job's end and the start, and a second look that starts nothing.
- Tests cover what starts nothing: a story blocked by hand, an agent stopped or off, a job record that is missing or cannot be read, and a story no longer in progress.
- A test covers the operator's thread failing too: the agent still starts, and the journal says what failed.
- A send back whose thread was written starts its agent on the thread alone, as before.
- The ADR is accepted and its row is in `design/adrs/README.md`.
- `flai test` on the changed paths passes.

## Notes
