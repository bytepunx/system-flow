---
id: D-0854
title: "Plan for S-1130: four tasks in three layers, forecast 1h31m, 750 USD a week, and one choice of scope to confirm: Recommended: yes, a send back with no thread starts the story's agent anyway"
kind: answer
sources: [TH-1824]
topics: [flai, cli, go, code, all]
paths: [flai/internal/sendback/sendback.go, flai/internal/sendback/sendback_test.go, flai/internal/serve/resolvejob.go, flai/internal/serve/resolvejob_test.go, flai/internal/serve/statejob.go, flai/internal/serve/statejob_test.go, flai/internal/serve/kluster.go, flai/internal/serve/kluster_test.go, flai/internal/serve/forge.go, flai/internal/serve/forge_test.go, flai/internal/serve/closeoutcontinue.go, flai/internal/serve/closeoutcontinue_test.go, flai/internal/serve/agents.go, flai/internal/serve/agents_start.go, flai/internal/serve/agents_restart.go, flai/internal/serve/agents_restart_test.go, flai/internal/serve/operator_text_test.go, flai/internal/harness/harness.go, flai/internal/harness/harness_test.go, design/adrs/README.md, design/system/flai-cli.md, docs/operators/index.md, design/issues/I-0614-a-rebase-and-resolve-job-that-sends-a-story-back-opens-no-thread-when-the-close.md, design/issues/summary.md]
date: 2026-12-31
status: absorbed
absorbed_by: "design/adrs/0432-a-send-back-whose-thread-cannot-be-written-starts-the-story-s-agent-from-the.md#decision"
asked_again: []
cited: []
---

# D-0854 Plan for S-1130: four tasks in three layers, forecast 1h31m, 750 USD a week, and one choice of scope to confirm: Recommended: yes, a send back with no thread starts the story's agent anyway

The operator, alex, answered TH-1824 at 2026-12-31T23:52:21Z.

What was asked:

```text
S-1130 is planned as four tasks. One choice is yours, and I recommend the full scope written into the tasks.
```

The answer:

```text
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
```

Source: TH-1824.
