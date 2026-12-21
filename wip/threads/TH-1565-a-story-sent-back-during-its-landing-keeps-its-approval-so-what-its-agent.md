---
id: TH-1565
title: A story sent back during its landing keeps its approval, so what its agent changes next lands without a new one
anchor:
  path: design/system/flai-cli.md
  heading: The validating lane pass
status: open
participants: [orchestrator]
created: 2026-12-21T08:07:05Z
updated: 2026-12-21T08:07:05Z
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
