---
id: TH-1824
title: "Plan for S-1130: four tasks in three layers, forecast 1h31m, 750 USD a week, and one choice of scope to confirm"
anchor:
  path: wip/kanban/stories/S-1130-a-rebase-and-resolve-job-that-sends-a-story-back-opens-no-thread-when-the-close.md
  item: S-1130
status: resolved
participants: [planner-S-1130, orchestrator, alex]
created: 2026-12-31T23:50:32Z
updated: 2026-12-31T23:52:57Z
---

# TH-1824 Plan for S-1130: four tasks in three layers, forecast 1h31m, 750 USD a week, and one choice of scope to confirm

On wip/kanban/stories/S-1130-a-rebase-and-resolve-job-that-sends-a-story-back-opens-no-thread-when-the-close.md.

## Entries

### 2026-12-31T23:50:32Z planner-S-1130
S-1130 is planned as four tasks. One choice is yours, and I recommend the full scope written into the tasks.

**The cause.** The rebase and resolve job writes each finding as a list item. A blank line in eslint's message became a line of six spaces, which the markdown lint refused. No thread was written, and flai serve starts an agent only on a thread. I read this in the code and ran nothing.

**The choice.** Does a send back with no thread start the agent anyway?

- **Yes (recommended).** I-0614 asks for it. It covers a failure that is not the lint's, such as a full disk. It needs an ADR, since an agent would start from the job's record for the first time.
- **No.** Drop T-4862, and T-4863 then says less. The lint can no longer lose a thread, but any other failure still leaves a story with nobody on it.

These are the tasks, in order:

| Layer | Task | What it does | Waits for |
|-------|------|--------------|-----------|
| 1 | T-4860 | `sendback.Thread` quotes its whole text in one block when the lint refuses it. | Nothing |
| 1 | T-4861 | Five files in `flai/internal/serve` quote a tool's output through `mdlint.Fenced`. Its first test reproduces I-0614. | Nothing |
| 2 | T-4862 | A story sent back with no thread gets its agent from the job's record, and you are told on `system-flow.yaml` and in the journal. | T-4860, T-4861 |
| 3 | T-4863 | The design and the operators guide say so, and I-0614 is closed. | T-4862 |

I assumed three things:

- T-4861 also covers the state job, the kluster pass, the forge push, and the continued rebase. They quote output the same way, though I-0614 records only the rebase and resolve job.
- `flai accept`'s own send back gets the fallback of T-4860 and no more. It is not a job, so it has no record to start an agent from.
- The thread to you on `system-flow.yaml` is yours to resolve.

**The figures.** Forecast 1h31m and cost of delay 750 USD a week are flai's own, unchanged. The cost counts one occurrence of 5h. The issue names seven more refused threads since 2026-12-07, with no cost measured.

**The order.** The story is 32nd in the pull order, so flai expects it on 2027-01-02. S-1121 and S-1122 change some of the same files, so it is likely to merge more easily before them. The order is yours.

S-1130 is still a draft. Finalizing it as it stands takes the recommended scope.

### 2026-12-31T23:51:39Z orchestrator (recommendation)
**Recommended:** yes, a send back with no thread starts the story's agent anyway. Keep all four tasks, the figures, and the three assumptions as planned.

**The cause is confirmed in the code.** I ran nothing.

- `Finding.Text`, in `flai/internal/verify/text.go`, indents a message's further lines by four spaces, blank ones too. `stepText`, in `flai/internal/serve/resolvejob.go`, adds two more. That is the line of six spaces that MD009 refused.
- When the thread fails, the rebase and resolve job adds the error to its own reason and logs a warning. `startAcceptSentBack`, in `flai/internal/serve/agents_restart.go`, starts an agent only from an open thread.

**Why the full scope:**

- **It keeps what ADR-0313 promises.** Its § 6 says a send back goes to the story's agent, which flai serve starts on the thread. Today a thread that cannot be written breaks that without telling you.
- **T-4860 and T-4861 cover the lint alone.** Any other failed write would still leave a story in progress with no agent. S-1054 sat that way for over five hours and held S-1092 and S-1096.
- **I-0614 asks for both.** Its text says the agent should start anyway and the operator should be told.

**The plan fits the story:**

- T-4861 reproduces I-0614 in a test, as criterion 1 asks. T-4863 closes the issue, as criterion 2 asks.
- T-4860 and T-4861 share no file, so they can run together. The later tasks wait for what they build on.
- T-4862 starts the agent once per job, and its tests cover what must start nothing. That is the main risk of starting from a record.

**The alternative:** drop T-4862 and shorten T-4863. It is less work, but a full disk or a similar failure still strands a story.

**Why this needs you:** starting an agent from a job's record is a decision no ADR holds yet. T-4862 writes that ADR.

**What happens next:** S-1130 stays a draft until this is answered. `flai promote --drafts` lists it as complete, so I finalize it once you confirm.

Source: design/adrs/0313-rebase-and-resolve-runs-as-a-flai-serve-job-that-rebases-a-review-story-s.md § Decision

### 2026-12-31T23:52:21Z alex
Confirmed the recommendation of 2026-12-31T23:51:39Z orchestrator.

Source: design/adrs/0313-rebase-and-resolve-runs-as-a-flai-serve-job-that-rebases-a-review-story-s.md § Decision

### 2026-12-31T23:52:57Z orchestrator
Resolved: alex confirmed the recommendation at 2026-12-31T23:52:21Z, so the plan is approved with its full scope. agent-S-1130 works all four tasks, T-4862 and its ADR included: a send back with no thread starts the story's agent from the job's record. The figures and the three assumptions stand. S-1130 is in progress with its agent running, so nothing is left here for the planner.
