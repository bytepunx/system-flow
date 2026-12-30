---
id: T-4698
type: task
nature: remediation
title: An ADR decides where flai refuses an agent's setting its harness refuses, and how the operator learns of an agent that cannot start
status: done
parent: S-1091
owner: alex
created: 2026-12-30T12:37:22Z
updated: 2026-12-30T13:17:05Z
transitions:
  - to: ready
    at: 2026-12-30T13:16:07Z
    by: agent-S-1091
  - to: in-progress
    at: 2026-12-30T13:16:08Z
    by: agent-S-1091
  - to: done
    at: 2026-12-30T13:17:05Z
    by: agent-S-1091
stream: S-1091
tags: [cli]
touches: [design/adrs/README.md, design/adrs/0417-flai-refuses-an-agent-s-option-where-it-is-set-in-its-harness-s-own-words-and.md]
usage:
  source: log
  seconds: 57
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 43
      output: 2953
      cache_read: 344050
      cache_write: 42904
      cost: 0.3728
    - model: claude-sonnet-5-6
      input: 40
      output: 23420
      cache_read: 1973845
      cache_write: 242505
      cost: 1.0379
---
# T-4698 An ADR decides where flai refuses an agent's setting its harness refuses, and how the operator learns of an agent that cannot start

## Work

I-0586 recommends no solution, so record one before anything is built, with `flai adr new`. It refines ADR-0372 §1 and ADR-0037, and follows the thread pattern of ADR-0332 §4. The planner's proposal, with any answer on the plan's thread over it:

1. **Refused where it is set.** A write that sets an agent block resolves the harness on the host, as a start does (ADR-0372 §2). It refuses each option of the agent, or of a sub-agent role under it, that the harness's adapter refuses, in the adapter's own words. A harness that does not resolve, or a host configuration that cannot be read, is not judged there: `flai check` and the start still say it.
2. **A copied default is no refusal.** A story made with the project's default agent is made even when the default holds a refused option, so that a scheduled story is not lost. It is warned of and listed.
3. **One thread.** While the newest run of a strategic role is one that could not be started, or an open story's own agent block holds a refused option, `flai serve` keeps one thread open on `system-flow.yaml`. The thread names each agent, the reason, and where to fix it. `flai serve` resolves it once nothing is left to name. A start held for the budget, an image job, or the MCP server records no failed run, so it opens none.
4. **Stories are listed, not rewritten.** `flai check` advises on each open story whose block holds a refused option, and the operator removes it in the story's editor or with `flai edit`.

Weigh these alternatives in the record: checking only at the start, as today; judging in `flai/internal/manifest`, which does not know what a harness's name resolves to; flai rewriting the stories itself; one thread per role; and passing a role's options to Claude Code instead of refusing them.

## Done when

- The ADR is accepted, says what it refines, and is in `design/adrs/README.md`.
- It answers, for each of the three parts I-0586 names, what flai does and which code does it.
- It says what happens when the host configuration cannot be read, when a harness does not resolve, when a default that is already refused is changed in another field, and when the operator resolves the thread while an agent still cannot start.
- `flai check --strict` reports nothing on it.

## Notes
