---
id: TH-1654
title: "flai 1.136.2 and 1.136.3 are tagged but never published: their release runs fail on tests with no git identity (I-0558)"
anchor:
  path: system-flow.yaml
status: resolved
participants: [orchestrator]
created: 2026-12-28T19:07:52Z
updated: 2026-12-29T00:53:55Z
---

# TH-1654 flai 1.136.2 and 1.136.3 are tagged but never published: their release runs fail on tests with no git identity (I-0558)

On system-flow.yaml.

## Entries

### 2026-12-28T19:07:52Z orchestrator
**Recommended:** make a remediation story from I-0558 and put it first in ready. Creating a story is yours; I can order and approve it from there.

**What is true now:**

| Component | Tag pushed | Published on the forge |
|-----------|------------|------------------------|
| flaiover | 0.78.2 | 0.78.2 |
| flai | 1.136.3 | no, the newest is 1.136.1 |

I published today's batch of 13 stories (S-1034 to S-1045 and S-1047) at 19:01Z under the threshold policy. The flai release run then failed at its Go tests, so nothing was built. The 1.136.2 run failed the same way on 2026-12-24.

**Why it fails:**

- **`TestDesignInitAutocommit`** in `flai/cmd/design_test.go`, new in 1.136.3, commits in a repository with no git identity. The log shows git's "Author identity unknown".
- **Two landing sync tests** in `flai/internal/serve/landsync_test.go` failed in both runs. Their lab sets no identity either, where the similar lab in `resolvejob_test.go` does. The same cause is likely, but the log does not show git's own words.

They pass on this host because it has a git identity, so no close-out catches them. Running the same tag again would fail again.

**What it holds up:**

- The host stays on flai 1.136.1, and **Upgrade flai** on TH-1651 cannot work, since 1.136.2 has no release to install.
- flaiover 0.78.2 has buttons that call host methods only flai 1.136.3 has.
- Each further acceptance meets the release policy, so each publish pushes another flai tag that fails until this is fixed.

**What the story would do:** set a git identity in both tests' repositories, and run the Go test tiers without the host's identity, so that a close-out finds the next one. Once it lands, the next publish carries everything held back.

**Alternative:** set a git identity in `.github/workflows` for the test step. It is quicker, but it hides the next test like these.

For the operator alone: flai serve does not confirm a recommendation on this thread after orchestration.permissions.confirm_after.

### 2026-12-29T00:53:55Z orchestrator
Resolved: What this thread recommended is done: S-1076 is the remediation story for I-0558, planned, and first in ready by wsjf. flai 1.136.2 to 1.136.6 stay unpublished; the release that carries S-1076 is the one that can reach hosts.
