---
id: ADR-0396
title: "flai stats reports per week, under rework, the revalidations of each story waiting for its acceptance by who asked and how they ended, its send-backs by cause, the agent time from each send-back to its return, and the job time, reading each state by its role"
status: accepted
date: 2026-12-18
supersedes: []
superseded_by: []
refines: [ADR-0394]
topics: [metrics, acceptance, merge-queue, flai, dashboard]
---

# ADR-0396 flai stats reports per week, under rework, the revalidations of each story waiting for its acceptance by who asked and how they ended, its send-backs by cause, the agent time from each send-back to its return, and the job time, reading each state by its role

## Context

E-0041 brings a validating lane that lands one story at a time ([ADR-0394](0394-a-validating-lane-a-state-of-the-waiting-kind-after-review-with-a-wip-limit-of.md)). Its Notes give the evidence for it, gathered on 2026-12-17. Between 2026-11-20 and 2026-12-17, 167 stories were accepted, and flai serve ran 232 close-out and rebase-and-resolve jobs for 165 stories. 14 stories needed three or more. On 2026-12-11, S-0940 was rebased and re-verified six times while seven faster stories landed past it.

No figure of `flai stats` shows this today. The close-outs section ([ADR-0229](0229-the-close-out-runs-as-a-flai-serve-job-the-story-s-agent-asks-for-with-the.md), S-0546) reads only the journal's `verify.job` entries, whatever state the story was in, so it mixes a story's own close-out with the re-verifications of a story already waiting. Rebase-and-resolve jobs (`resolve.job`) and state jobs (`state.job`) are counted nowhere. The merge queue section ([ADR-0177](0177-flai-stats-reports-per-week-the-stories-the-merge-queue-landed-or-sent-back.md), [ADR-0227](0227-the-merge-queue-logs-each-bisection-step-s-verification-as-a-step-verified.md)) counts verifications per landing only for the queue. Send-backs are counted nowhere, and nothing says what they cost the agent.

ADR-0394's choice 11 settles what rework means: a validation, a revalidation, a send-back and its cause, rework time, and job time. It leaves the section's sources, keys, and values to this ADR. The definitions must read today's board, where the acceptance leaves from review, and the lane's, where it leaves from validating, alike, so that the weeks before the lane are its baseline.

## Decision

**`flai stats` reports, under `rework` and per ISO week of the window, the stories landed, the revalidations of stories waiting for their acceptance by who asked and how they ended, the send-backs out of waiting by cause, the agent time from each send-back to the story's return, and the job time of the revalidations, with each story's figures in `items[].rework`.** Every state is read by its role in the workflow, never by its name. `design/system/metrics.md` § Rework (E-0041) defines each value.

### 1. Waiting for the acceptance

A story waits for its acceptance while it is in a state the acceptance leaves from (`workflow.AcceptFrom`), or in a state of the `waiting` kind that comes before such a state in the workflow's order. On the baseline that is review alone; with the lane it is review and validating. A story's state at a time is read from its transitions: the state of the last transition at or before that time.

### 2. Sources

| Source | What is read |
|--------|--------------|
| Serve journal | `journal.jsonl` in the serve folder, as the close-outs section reads it: entries with action `close-out`, methods `verify.job`, `resolve.job`, and `state.job`, and `root` the project's main checkout. The story is the first word of `detail`, the job's ID the word after `job`, the requester `by`, the verdict `verdict`, and the job's time `duration_ms` |
| Transitions | The stories' `transitions` and the move notes a move with a reason appends to their Notes, `- <at>: moved to <state>: <reason>` |
| Conflict log | `.flai-cache/conflicts.jsonl` in the main checkout: its `accept` and `resolve` lines |
| Queue event log | `.flai-cache/merge-queue/events.jsonl` in the main checkout, when there is one: its `enqueued`, `batch_built`, `bisected`, `verified`, `step_verified`, and `sent_back` lines |

A source that does not exist has no events. A source that exists and cannot be read is warned of on stderr, and the values it feeds are absent, never 0 (§7).

### 3. Validations and revalidations

- **A validation** is a journal end entry, outcome `done` or `failed`, of one of the three methods, or a queue `verified` or `step_verified` line, counted once for each story it holds. An answer from the record, whose `detail` begins `from the record`, ran nothing and is no validation.
- **Its start** is the `at` of its job's `started` entry, matched by the job's ID; else its end less `duration_ms`; else its end. A queue run starts at its batch's `batch_built` line, or for a step at the batch's previous `bisected` or `step_verified` line.
- **A revalidation** is a validation that starts while its story waits for its acceptance (§1), save one: the state job flai serve starts as the story enters the state the acceptance leaves from, its `detail` saying `on entering <that state>`, the first of its stretch there. That job is the validation the story enters the state with. On the baseline the story's close-out runs while it is in progress, before it enters review, so every validation in review is a revalidation. Each later state job of the same stretch, such as the lane's restart, is a revalidation.
- **Who asked** is the entry's `by`: `flai` is flai on its own, `orchestrator` the orchestrator, the manifest's `owner` the operator, and any other name an agent, such as a story's agent that closes out again while its story waits. A queue run's requester is whoever enqueued the story, its latest `enqueued` line before the run.
- **How it ended** is the entry's `verdict`: `passed`, `stopped`, `failed`, or `interrupted`. A queue run passed or failed by its `passed`.

### 4. Send-backs and their causes

A send-back is a transition of a story out of a state where it waits for its acceptance (§1) into another state, where the workflow's transition between them has the `send-back` effect. Its reason is the move note of the same time. Its cause is the first of these that holds:

| Cause | When |
|-------|------|
| `conflict` | The reason says a rebase stopped or could not be made: it holds `stopped on conflicts`, `could not rebase`, or `rebase of … stopped`, as the acceptance's, the rebase and resolve job's, the state job's, and the merge queue batch's send-backs word it. Or the conflict log holds an `accept` or `resolve` line of the story in the 60 seconds up to the send-back |
| `queue` | The reason begins `merge queue batch`, a red batch's bisection. Or the queue log holds a `sent_back` line of the story in the 60 seconds up to it |
| `kluster` | The reason begins `flai serve's kluster` or `flai serve's checks of` |
| `review` | The reason names a pull request's `required check` or says a reviewer `requested changes` |
| `suite` | The reason begins `rebase and resolve job` or `state job`: a close-out or a state's step failed after a clean rebase |
| `hand` | Anything else: the operator's or an agent's move with a reason of their own |

### 5. Time

- **Rework time** of a send-back is the time from it to the story's next transition into a state where it waits for its acceptance. A send-back with no such transition yet adds nothing: it has not returned.
- **Job time** of a revalidation is its `duration_ms`. A queue run's time is from its start to its line, shared evenly among its stories for `items[].rework`, and counted once for its week. An interrupted job without `duration_ms` adds nothing.

### 6. Weeks and stories

Each event belongs to its story and to the ISO week, in UTC, that holds it: a revalidation its end, a send-back its transition, a landing its move into a state of kind `accepted`. Each value is counted from the window's start to now, as `coordination.weeks[]` is.

`rework.weeks[]` holds, per week:

```json
{
  "week": "2026-W50",
  "start": "2026-12-07",
  "landed": 41,
  "revalidations": {
    "total": 63,
    "by": {"flai": 30, "orchestrator": 20, "operator": 9, "agent": 4},
    "outcome": {"passed": 44, "stopped": 15, "failed": 2, "interrupted": 2}
  },
  "revalidations_per_landed": 1.54,
  "sent_back": {"total": 5, "conflict": 2, "suite": 2, "kluster": 0, "queue": 0, "review": 0, "hand": 1},
  "rework_seconds": 9120,
  "job_seconds": 41870,
  "repeated": [{"id": "S-0940", "revalidations": 6}]
}
```

- `landed`: the stories that moved into a state of kind `accepted` in the week.
- `revalidations_per_landed`: `revalidations.total` over `landed`, absent when nothing landed.
- `repeated`: the stories landed in the week with three or more revalidations, counted over all of the story's history, most first, then by ID.

`items[].rework` holds a story's `revalidations`, a count, `sent_back` with the same keys as the week's, `rework_seconds`, and `job_seconds`, each over the events of the window. It is absent from a story with no revalidation and no send-back in the window.

### 7. What a source that cannot be read leaves out

- The journal or the queue log unreadable: `revalidations`, `revalidations_per_landed`, `job_seconds`, and `repeated` are absent from every week, and `revalidations` and `job_seconds` from every item.
- The conflict log or the queue log unreadable: `sent_back` is absent from every week and every item, since its causes read them.
- No journal at all, as in a container: the same as an unreadable journal, with no warning, as the close-outs section has it.
- `landed` and `rework_seconds` come from the transitions, which are always read, so the section is always present.

## Consequences

- The weeks before the lane are measured by the same definitions as the weeks after it, so S-1014 can compare them.
- A close-out the agent runs while its story is in progress is no revalidation: it is the agent's own work, not rework the waiting causes. So `revalidations` is far below the journal's count of jobs.
- A rebase and resolve job flai serve asked for on its own is counted under `flai`, so a trigger broader than the acceptance's gate shows as `flai` revalidations that passed.
- A cause read from a reason's words depends on how flai words its send-backs. A new send-back worded otherwise counts as `hand` until this ADR's table names it.
- The section reads the journal a second time beside the close-outs section. Both read the same parsed entries.

## Where the figures differ from E-0041's Notes

- **Jobs against revalidations.** E-0041's 232 jobs counts every close-out and rebase-and-resolve job, those of stories in progress included: each story's close-out before it moved to review, and its close-outs after a send-back. `revalidations` counts only the jobs that started while the story waited for its acceptance. It also counts state jobs and queue runs, which the 232 do not.
- **Stories with three or more.** The Notes count a story's jobs; `repeated` counts its revalidations, so a story needs three jobs while waiting, not three in all.
- **Answers from the record** ran nothing and are left out here; the Notes may have counted them.
- **Weeks.** The Notes count 2026-11-20 to 2026-12-17, which cuts two ISO weeks. The section counts whole ISO weeks from the window's start.

Measured on 2026-12-18, with `flai stats --since 29d` in this repository's main checkout on the host, over the weeks 2026-W47 to 2026-W51 (S-1009's Notes hold the weekly figures):

- **The 232 jobs are 203 close-outs and 29 rebase-and-resolve jobs** started from 2026-11-20 to 2026-12-17, as the journal has them. 200 of the 203 close-outs were asked by a story's agent, almost all while its story was in progress, and the orchestrator asked for the other 3. The section counts 33 revalidations, the jobs that started while their story was in review: rebase-and-resolve jobs, the orchestrator's close-outs, and 2 close-outs a story's agent asked for while its story was in review.
- **167 landed against 169.** The section counts the whole ISO weeks 2026-W47 to 2026-W51, from the window's start on 2026-11-19 to the run, so it takes in landings before 2026-11-20 and after 2026-12-17.
- **S-0940 has 6 revalidations, all in 2026-W50,** the six rebases and re-verifications of 2026-12-11 the Notes describe. The Notes' 7 jobs add its own close-out before review.
- **14 stories with three or more jobs against 4 repeated.** S-0905 and S-0940 have 6 revalidations, S-0811 and S-0915 3. The other ten have fewer than three revalidations: most of their jobs were their own close-outs while in progress, which is not rework the waiting caused.
- **2026-W49 and 2026-W51 have no revalidation.** The journal has no rebase-and-resolve job and no close-out of a story in review in those weeks.

## Alternatives considered

- **Count every job of a story, as the Notes did.** Rejected: a story's own close-out before review is not caused by waiting, and the lane does not change it. Mixing it in hides what the lane changes.
- **Read states by name, `review`.** Rejected: the lane moves the acceptance to validating, and the baseline would stop measuring the same thing across the change (ADR-0301 §2).
- **Read causes from the send-back threads' titles.** Rejected as the only source: a hand move opens no thread, and the move note carries the same words for every send-back flai makes.
- **Make a source that cannot be read count as 0.** Rejected: a host with no journal would read as a week with no rework, which is no evidence either way.
- **Count a revalidation only after the story's first passing validation in the state, as ADR-0394 words it.** Kept in substance: on the baseline that validation is the close-out the story entered review with, which ran before it; with the lane it is the entry's state job. Reading it so needs no record of which close-out came first.
