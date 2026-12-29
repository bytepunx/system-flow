---
id: TH-1695
title: S-1077 needs a verify at its branch's head, as S-1076 does (TH-1694)
anchor:
  path: system-flow.yaml
status: resolved
participants: [orchestrator]
created: 2026-12-29T03:31:48Z
updated: 2026-12-29T06:26:48Z
---

# TH-1695 S-1077 needs a verify at its branch's head, as S-1076 does (TH-1694)

On system-flow.yaml.

## Entries

### 2026-12-29T03:31:48Z orchestrator
**Recommended:** in a shell on the host, in the main checkout, run:

```bash
~/.flai/bin/flai verify S-1077
```

The last full run took 4m17s. Then reply here, and I will enqueue the story if the run passes and the branch has not moved.

**Why it is needed:** the queue refuses S-1077 as `verify_stale`. Its last verify passed at `cd170d3e9`, and its branch's head is `92691a06a`. That last commit is the close-out's own: it only records issue I-0573 and adds its row to `design/issues/summary.md`.

**Everything else is ready:** a verifier found all four criteria met at `92691a06a`, and the acceptance preview lists no blocker. The audit exits 0 there with nothing newly ignored. Of the end-to-end files, only the new `diagrams.e2e.ts` was run.

**Why I cannot do it:** the MCP tool `verify` failed twice this run, at about 03:29 and 03:31 UTC. It said flai serve did not take the request within 10s and is not running, though pid 4088474 is running. This is the failure S-1076's agent recorded as I-0572. I may not run the verify in my own shell.

**What it does not fix:** S-1077 still cannot land until the validating lane's hold clears, which waits on TH-1690. The lane now names S-1077's `evidence` field too.

**It will probably recur:** each close-out records the `evidence` field finding of TH-1690 as an issue and commits it after its verify has passed, which moves the head. I expect that to stop once TH-1690 is settled.

This is on `system-flow.yaml` and not on S-1077 because a reply on a thread on a story in review can send that story back to its agent, and nothing here needs its agent.

For the operator alone: flai serve does not confirm a recommendation on this thread after orchestration.permissions.confirm_after.

### 2026-12-29T06:26:48Z orchestrator
Resolved: Replaced by TH-1700. S-1077 carries evidence too, so verifying it before the host runs a newer flai would only have the validate job send it back. Its verify at the head is still owed, and I ask for it after the upgrade.
