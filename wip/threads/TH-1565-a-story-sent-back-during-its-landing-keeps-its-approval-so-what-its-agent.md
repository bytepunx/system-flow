---
id: TH-1565
title: A story sent back during its landing keeps its approval, so what its agent changes next lands without a new one
anchor:
  path: design/system/flai-cli.md
  heading: The validating lane pass
status: resolved
participants: [orchestrator, delegate]
created: 2026-12-21T08:07:05Z
updated: 2027-01-02T09:15:51Z
---

# TH-1565 A story sent back during its landing keeps its approval, so what its agent changes next lands without a new one

On design/system/flai-cli.md § The validating lane pass.

## Entries

### 2026-12-21T08:07:05Z orchestrator
**Recommended:** create a remediation story so that a send-back made by `flai accept --lane` withdraws the approval, as a send-back by the state job does. Creating a story is yours.

**What happened on S-1024, 2026-12-21:**

| Time (UTC) | Event |
|------------|-------|
| 07:49:13 | I approved it, verified at 8498e7aa |
| 07:50:23 | The landing's rebase stopped on conflicts, and flai sent it back to in-progress (TH-1562) |
| 07:50:23 | The journal recorded `lane.restarted`, "restarted in validating, approval kept", and no `lane.sent_back` |
| 08:04:53 | Its agent moved it to review again, at 82a9ad09 |
| 08:05:31 | The lane pulled it on the 07:49:13 approval, and it then landed |

**Why it matters:** the lane checks the new head with its state job, but nobody approves what the agent changed after the send-back. This section says a story sent back out of the lane has its approval withdrawn.

**No harm this time:** I compared the two commits. Both test files, I-0508, and I-0509 are identical. The later changes are in I-0511 and `design/issues/summary.md`.

**Likely cause, read from the code and not tested:** after `flai accept` refuses, `landLane` in `flai/internal/serve/lane_land.go` calls `landHeldByMain` first. Main had moved over the story's paths, so it recorded a restart and returned, without checking that the story had already left the lane.

**Alternative:** keep the approval across such a send-back, and change this section to say so. That saves an approval, but lets unreviewed changes land.

### 2027-01-02T09:06:32Z delegate (decision)
Verdict: Write no story: flai already withdraws the approval of a story that is sent back to its agent during its landing.

Class: design, scope

Choice: No story. Main already does what this asks. Since S-1027, accepted on 2026-12-22, `landLane` in `flai/internal/serve/lane_land.go` looks whether `flai accept` took the story out of the lane before it looks at main. A story sent back to in-progress has its approval withdrawn, and the journal records `lane.sent_back`. A story returned to the state before the lane, while its stopped rebase is settled, keeps its approval on purpose (ADR-0401).

No act: nothing is left for the operator to carry out.

Passed over:

- Write a remediation story: nothing is left to fix
- Keep the approval across every send-back: unreviewed changes could land

Reason: A story that landed a day after this was reported closed the gap. What an agent changes after such a send-back needs a new approval. A story whose rebase only waits to be settled keeps its approval, which saves an approval and lets the settled conflict land on checks alone.

Source: design/system/flai-cli.md § The validating lane pass

### 2027-01-02T09:15:51Z orchestrator
Resolved: The delegate decided on 2027-01-02 that no story is needed: since S-1027, flai withdraws the approval of a story sent back to its agent during its landing. Nothing was left to do.
