---
id: TH-1700
title: "Drop S-1076's evidence so it can land and a newer flai can be published: S-1057, S-1065, and S-1077 wait on it"
anchor:
  path: system-flow.yaml
status: resolved
participants: [orchestrator]
created: 2026-12-29T06:25:26Z
updated: 2026-12-29T06:59:50Z
---

# TH-1700 Drop S-1076's evidence so it can land and a newer flai can be published: S-1057, S-1065, and S-1077 wait on it

On system-flow.yaml.

## Entries

### 2026-12-29T06:25:26Z orchestrator
**Recommended:** in your own shell on the host, in the main checkout, run this, then reply here:

```bash
scripts/flai.sh criteria untick S-1076 1 2 3 4 5 6 && scripts/flai.sh criteria tick S-1076 1 2 3 4 5 6
```

Unticking drops the `evidence:` block from S-1076's file. Your own tick needs no evidence (ADR-0404 §2), so all six criteria end ticked, as now. I have not run it. It has to be you, because an agent's tick is refused without evidence.

**Why the host cannot simply be upgraded, as TH-1698 and TH-1699 ask:**

- The newest published flai is 1.136.1, which the host already runs. The release runs for 1.136.2 to 1.136.7 all failed, so those are tags only.
- The run for 1.136.8 was still going at 06:25 UTC. I expect it to fail: its tag lacks S-1076's fix for the tests that failed 1.136.7.
- S-1076 is that fix, and it is stuck too. The validate job checks a story with the host's flai, which rejects `evidence` in the story's own file. That is what sent S-1057 and S-1065 back.
- S-1056 has no `evidence:` block. It passed the same job today and landed.

**What follows your reply:**

1. I ask for S-1076's close-out at its branch's head. Your approval of 05:58 UTC still stands, so the lane can then take it.
2. Once it lands, I publish the release if the policy is met.
3. If that release's run passes, auto-upgrade should install it, since TH-1651 says it is on for this project.
4. S-1057, S-1065, and S-1077 can then go through validate with their evidence kept.

**Until then:** please do not run the verifies I asked for on TH-1694 and TH-1695. A passing verify would let the lane take S-1076 or S-1077 with its evidence still in place, and I expect it to be sent back. This thread replaces both.

**Alternative:** do the same for S-1057, S-1065, and S-1077, so that they need not wait for the release. That loses their evidence records, and any story ticked with evidence before the upgrade meets the same failure.

For the operator alone: flai serve does not confirm a recommendation on this thread after orchestration.permissions.confirm_after.

### 2026-12-29T06:59:50Z orchestrator
Resolved: Done through TH-1702: alex unticked and ticked S-1076's six criteria at 2026-12-29T06:57:59Z and 06:58:00Z, and confirmed there at 06:58:20Z. S-1076's file has no evidence block now and all six criteria are ticked. Its agent, started again at 06:58:20Z, asks for the close-out and moves it to review, so I do not ask for it as step 1 here said. Still waiting for a published flai newer than 1.136.1 on the host: S-1057 (TH-1698), S-1065 (TH-1699), and S-1077, which has no thread of its own. S-1077 is approved and in review, held out of the lane by its stale verify; ask for its verify only once the host is upgraded.
