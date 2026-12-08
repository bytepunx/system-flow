---
id: I-0444
title: A close-out runs its slow tiers again whole each time main moves under it, and a commit of digest entries alone moves it
class: efficiency
status: closed
count: 1
cost: 13m
first_reported: 2026-12-07T06:09:35Z
last_reported: 2026-12-07T06:09:35Z
updated: 2026-12-08T09:58:51Z
usage:
  strategic:
    - kind: analyzer
      seconds: 126
      estimated: true
      models:
        - model: claude-fable-5-2
          input: 21
          output: 12275
          cache_read: 2106470
          cache_write: 66189
          cost: 1.9715
        - model: claude-haiku-5-5
          input: 34
          output: 14650
          cache_read: 1748437
          cache_write: 62912
          cost: 0.1056
---

# I-0444 A close-out runs its slow tiers again whole each time main moves under it, and a commit of digest entries alone moves it

## Description
A close-out runs its slow tiers again whole each time main moves under it, and a commit of digest entries alone moves it

## Instances

### 2026-12-07T06:09:35Z
Report: design/analysis/2026-12-07-all.md.
Found by the analyzer's run of 2026-12-07. When main gains commits while a close-out runs, the close-out syncs and verifies again (ADR-0156), and every tier from the first that main's new paths select runs again. S-0872's round 2 on 2026-12-05 was started by three commits on main whose only paths outside wip were five digest entries, design/digest/D-0317, D-0346, D-0403, D-0583, and D-0637, in c2d3db82c (accept and archive S-0873) and f87915c89 (publish flaiover 0.65.10). Its log: "run again from here: the 5 paths main brought in since the last run select markdown". markdown stands before flaiover, integration, and smoke in the manifest's tests, so flaiover (4m0.9s), integration (12m26.7s), and smoke (38.6s) ran again, though no path of theirs matched. ADR-0156 leaves wip out of main's new paths because "the markdown tier's **/*.md would otherwise send back every tier after it on each of flai's replans"; design/digest, design/analysis, and design/issues are folders flai writes too (ADR-0284), and the curator now writes digest entries after every acceptance (ADR-0199). S-0866's second round began on the analyzer's own report and issue commit of 2026-12-02. The other rounds were started by a sibling story's acceptance or the publish commit that follows each acceptance (orchestration.release count 1), with five stories in progress at once on 2026-12-05; S-0870 and S-0872 passed on round 3 of 3.

## Impact
flai stats closeouts.weeks[] p50_seconds 314, 474, 602, 677, 738 from W45 to W49, and W49 p85_seconds 1,656 against W48's 855. Of the journal's 14 close-out jobs since 2026-12-02T20:00Z, five ran two or three rounds (S-0870 46m22s in 3 rounds, S-0872 41m40s in 3, S-0874 27m36s in 2, S-0866 25m49s in 2, S-0875 24m29s in 2), seven extra rounds in all, each the 11 to 14 minutes its integration tier takes; a one-round close-out of a flai story took 10m25s to 12m18s (S-0867, S-0868, S-0869). 1h30m is seven rounds at about 13 minutes. Logs: .flai-cache/verify/jobs/S-0870.log, S-0872.log, S-0874.log, S-0866.log, S-0875.log.

- time_lost_per_cycle: 1h30m

## Remediation

Found by the analysis in [2026-12-07-all.md](../analysis/2026-12-07-all.md).

Story S-0888 remediates this issue, created from it at 2026-12-08T08:46:48Z.
Closed 2026-12-08T09:58:51Z: S-0888, by ADR-0342. The close-out's sync step and last check, main's new paths for the reuse across a clean rebase, and the acceptance's verify_behind_main now leave out every folder flai writes (storygit.FlaiFolders: wip, design/digest, design/analysis, design/issues) but for the paths the branch changes, so a commit of digest entries, an analysis report, or an issue alone starts no round (TestVerifyPassesOverAndReusesAcrossMainsCommitsUnderFlaiFolders reproduces S-0872's round 2). A round reuses every tier main's new paths do not select, wherever it stands, so a markdown file on main runs only markdown again, not flaiover, integration, and smoke (TestVerifyReusesTheSlowTiersAfterAMarkdownTierMainsNewPathsSelect).
