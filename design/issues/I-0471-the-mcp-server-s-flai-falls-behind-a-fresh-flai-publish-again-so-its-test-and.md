---
id: I-0471
title: The MCP server's flai falls behind a fresh flai publish again, so its test and task_done tools refuse the story's manifest
class: efficiency
status: closed
count: 2
cost: 10m
first_reported: 2026-12-12T23:18:52Z
last_reported: 2026-12-14T06:11:49Z
updated: 2026-12-17T13:44:34Z
usage:
  strategic:
    - kind: analyzer
      seconds: 98
      estimated: true
      models:
        - model: claude-fable-5-2
          input: 7
          output: 5231
          cache_read: 623054
          cache_write: 28285
          cost: 0.7865
        - model: claude-haiku-5-5
          input: 34
          output: 12547
          cache_read: 2158055
          cache_write: 43062
          cost: 0.1387
---

# I-0471 The MCP server's flai falls behind a fresh flai publish again, so its test and task_done tools refuse the story's manifest

## Description
The MCP server's flai falls behind a fresh flai publish again, so its test and task_done tools refuse the story's manifest

## Instances

### 2026-12-12T23:18:52Z
Story: S-0949.
After the sync brought flai 1.120.0's publish onto story/S-0949, the MCP server's flai 1.119.0 refused the worktree's system-flow.yaml (needs flai 1.120.0 or newer) for the test and task_done tools, so the story's agent ran scripts/flai.sh test and scripts/flai.sh task done from the tree. I-0157 recorded the same and is closed.

### 2026-12-14T06:11:49Z
Report: design/analysis/2026-12-14-all.md.
Analyzer run of 2026-12-14 (S-0959). Why the MCP server's flai falls behind: with a release per accepted story, flai serve asks for each release within a minute of its tag, before its binaries are published, is refused, and by ADR-0158 point 6 asks again no sooner than 15 minutes later, though ADR-0161 already has it look up whether a release is published before it opens the upgrade thread. 44 of the week's 100 asks were refused so, each leaving the host and its MCP servers a release behind main for a quarter of an hour, in which a sync brings the newer manifest into a worktree. The upgrade thread flai serve opens after an hour is not resolved once the release is installed.

## Impact
Serve journal, project sf, 2026-12-07T06:02Z to 2026-12-14: 77 pushes, 100 auto-upgrade asks, 56 done and 44 failed, each failure "has no published release tagged flai/v<version> (drafts and prereleases are not published)", and each followed by a done ask for the same release about 15 minutes later (00:32:08Z then 00:47:19Z, 04:53:46Z then 05:09:00Z, 06:53:33Z then 07:08:44Z on 2026-12-08). flai/internal/serve/upgrade.go line 52: upgradeRetry = 15 * time.Minute, as ADR-0158 point 6 decides. Flai 1.115.57 was first asked for at 2026-12-10T23:04:50Z and installed at 2026-12-11T01:21:41Z; TH-1442, opened for it at 00:05:47Z, is still open at flai 1.122.0, as TH-1272 of 2026-11-17 is. The time lost is the one measured instance, 10 minutes.

- time_lost_per_cycle: 10m

## Remediation

Found by the analysis in [2026-12-14-all.md](../analysis/2026-12-14-all.md).

Story S-0990 remediates this issue, created from it at 2026-12-17T08:26:33Z.
Closed 2026-12-17T13:44:34Z: S-0990 fixed it (ADR-0392). flai serve now asks flai host for a flai release only once it is published: while the release is not, each minute's look logs that the upgrade waits, asks nothing, and records no attempt, so the host installs it on the first look after publication rather than 15 minutes after a refusal. On its first look at each served project after it starts, flai serve resolves its open upgrade threads for a release at or below the flai it runs, so TH-1272 and TH-1442 close on the first start of the new flai. TestTheUpgradeWaitsForTheReleaseToBePublished and TestTheUpgradeThreadIsResolvedOnceItsReleaseIsInstalled in flai/internal/serve/upgrade_test.go reproduce both causes.
