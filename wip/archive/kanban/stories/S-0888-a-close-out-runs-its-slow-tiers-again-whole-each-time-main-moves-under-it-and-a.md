---
id: S-0888
type: story
nature: improvement
title: A close-out runs its slow tiers again whole each time main moves under it, and a commit of digest entries alone moves it
status: done
owner: alex
created: 2026-12-08T08:46:48Z
updated: 2026-12-08T10:23:31Z
transitions:
  - to: ready
    at: 2026-12-08T09:02:40Z
    by: orchestrator
  - to: in-progress
    at: 2026-12-08T09:02:45Z
    by: agent-S-0888
  - to: review
    at: 2026-12-08T10:22:15Z
    by: agent-S-0888
  - to: done
    at: 2026-12-08T10:23:31Z
    by: orchestrator
blocked:
  - from: 2026-12-08T09:04:47Z
    until: 2026-12-08T09:07:46Z
    reason: awaiting the operator on TH-1384
tags: [flai, cli]
topics: [verify, testing, conventions, template]
touches: [design/adrs, design/adrs/README.md, flai/internal/verify/story.go, flai/internal/verify/story_test.go, flai/internal/verify/behindmain.go, flai/internal/verify/behindmain_test.go, flai/internal/storygit/committed.go, flai/cmd/verify.go, flai/cmd/verify_test.go, design/system/flai-cli.md, docs/users/flai.md, docs/users/flai-reference.md, design/conventions/work-management.md, template/root/design/conventions/work-management.md, template/CHANGELOG.md, design/issues/I-0444-a-close-out-runs-its-slow-tiers-again-whole-each-time-main-moves-under-it-and-a.md, design/issues/summary.md, flai/internal/storygit/committed_test.go, flai/internal/verify/asacceptance_reuse_test.go, design/system/devex.md, design/system/workflow.md, scripts/README.md, scripts/close-out.sh, template/root/scripts/README.md, template/root/scripts/close-out.sh]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 4597
  priced_by: harness
  turns:
    - day: 2026-12-08
      ceremony: 6
      work: 57
  models:
    - model: claude-opus-5-5
      input: 4771
      output: 163231
      cache_read: 34255779
      cache_write: 1184976
      cost: 17.3172
  strategic:
    - kind: planner
      seconds: 56
      estimated: true
      models:
        - model: claude-haiku-5-5
          input: 64
          output: 223
          cache_read: 3116410
          cache_write: 102961
          cost: 0.2206
        - model: claude-opus-5-5
          input: 18
          output: 7240
          cache_read: 1310810
          cache_write: 34342
          cost: 0.6818
    - kind: orchestrator
      seconds: 164
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 45
          output: 412
          cache_read: 1783556
          cache_write: 244672
          cost: 0.6744
        - model: claude-sonnet-5-5
          input: 6
          output: 56
          cache_read: 45374
          cache_write: 32273
          cost: 0.0647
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
cost_of_delay:
  inputs:
    time_lost_per_cycle: 1h30m
    by: flai
    at: 2026-12-08T08:46:48Z
  value: 225
  by: planner-S-0888
  at: 2026-12-08T08:59:57Z
forecast:
  duration: 1h
  delivery: 2026-12-08T10:30:00Z
  basis: "flai forecast's 36m (112 s a unit times size 19) raised to 1h for an ADR the operator answers, two behaviour changes in verify's reuse, and a baseline convention change; S-0374, which built ADR-0156, took 35m of agent time and S-0824 65m"
  by: planner-S-0888
  at: 2026-12-08T08:59:57Z
finalized:
  by: orchestrator
  at: 2026-12-08T09:02:19Z
---
# S-0888 A close-out runs its slow tiers again whole each time main moves under it, and a commit of digest entries alone moves it

## Goal

This story remediates [I-0444](../../../design/issues/I-0444-a-close-out-runs-its-slow-tiers-again-whole-each-time-main-moves-under-it-and-a.md), "A close-out runs its slow tiers again whole each time main moves under it, and a commit of digest entries alone moves it", which the analysis in [2026-12-07-all.md](../../../design/analysis/2026-12-07-all.md) found. The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0444 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0444 is closed with `flai issue close I-0444 --reason` saying what fixed it

## Tasks
- T-3776 Propose the fix for I-0444 to the operator in an ADR that refines ADR-0135 and ADR-0156
- T-3778 The sync step and main's new paths leave out flai's folders, not the wip folder alone, with a test that reproduces I-0444
- T-3779 A round across a clean rebase reuses every tier main's new paths do not select, not only the tiers before the first they do
- T-3780 The design, the guides, the help text, and the definition of done say which of main's commits a close-out passes over and which tiers a round runs again
- T-3781 Close I-0444 with what fixed it

## Notes

The analyzer found I-0444: the analysis the goal links gives its evidence.

Cost of delay inputs set by flai from I-0444. time_lost_per_cycle 1h30m carried over from I-0444's Impact section. Its Impact time_lost_per_cycle was taken rather than the 13m derived from its cost and count.

Strategic usage carried over from I-0444: analyzer 2m6s, 2.0771 USD.

### Planning

Planned by planner-S-0888 on 2026-12-08.

**The proposed fix.** I-0444's instances have two causes, both in `flai/internal/verify/story.go`:

1. `storyRun.sync` (ADR-0135) and `outsideWip` (ADR-0156 §2) leave out only the `wip` folder. A commit on main that changes only `design/digest/`, `design/analysis/`, or `design/issues/` fails the close-out's last check, starts a round, and counts among main's new paths. Those are the folders flai writes, which ADR-0284 already names in one function, `storygit.FlaiFolders`. The fix leaves out all of flai's folders, but the paths the branch changes, in three places: the sync step, main's new paths for the reuse, and `MainPathsSince`, which the acceptance's `verify_behind_main` reads. S-0872's round 2 and S-0866's round 2 would not have run.
2. `reusable` reuses only the tiers before the first one main's new paths select: "every tier after it runs again too". So a markdown file on main sends back `flaiover`, `integration`, and `smoke`, though none of their paths matches. The fix reuses every tier main's new paths do not select, wherever it stands in the order. ADR-0156 §3's safeguard holds: every tier main's change can reach still runs again.

T-3776 puts both parts to the operator in an ADR, refining ADR-0135 and ADR-0156, before any code is written. A round started by a sibling's acceptance that changes `flai/**` still runs the slow tiers again. That is ADR-0156 §3's safeguard, and this story keeps it.

**Tasks and layers.**

| Layer | Task | Waits for | Why |
|-------|------|-----------|-----|
| 1 | T-3776 the ADR, after the operator's answer | none | The goal asks for the fix to be proposed first |
| 2 | T-3778 flai's folders in the sync step and main's new paths | T-3776 | The ADR decides the folders |
| 3 | T-3779 reuse every tier main's paths do not select | T-3776, T-3778 | The ADR decides whether it is built; it changes the same two files as T-3778 |
| 4 | T-3780 design, guides, help text, definition of done | T-3778, T-3779 | The guides quote the messages and notes those two write |
| 4 | T-3781 close I-0444 | T-3778, T-3779 | The fix must be in; its paths differ from T-3780's, so the two run together |

**Touches, and where each came from.** `flai touches suggest` had nothing to start from, since the story declared no touches. These come from the issue, the ADRs it names, and the code layout, which the explorer read. Run again with them, it lists co-changes of the large design documents and `docs/users/flai-reference.md`. Of those, only `docs/users/flai-reference.md` is kept, since `flai/cmd/verify.go`'s help text names the `wip` folder.

| Touch | Source | Why |
|-------|--------|-----|
| `design/adrs` | design | The new ADR. Its file name comes from `flai adr new`, so no task can name it yet. This is the one folder touch kept. |
| `design/adrs/README.md` | design | The ADR index, which `flai adr new` writes |
| `flai/internal/verify/story.go` | layout | `sync`, `outsideWip`, `MainPathsSince`, `reusable`, `sentBackNote` |
| `flai/internal/verify/story_test.go` | layout | Tests of the sync step and of the reuse across a rebase |
| `flai/internal/verify/behindmain.go` | layout | `mainPathsSinceVerify` passes the wip prefix to `MainPathsSince` |
| `flai/internal/verify/behindmain_test.go` | layout | The acceptance gate's tests |
| `flai/internal/storygit/committed.go` | layout | `FlaiFolders`, ADR-0284's one function; it reads the raw `Layout["wip"]`, while verify reads `WipDir()` |
| `flai/cmd/verify.go` | layout | The help text names the `wip` folder |
| `flai/cmd/verify_test.go` | layout | `TestVerifySyncOnlyPassesOverWipCommitsAndStoresNoReport` |
| `design/system/flai-cli.md` | design | § The close-out job, its sync and reuse bullets |
| `docs/users/flai.md` | design | § Resuming across a clean rebase, and the sync step |
| `docs/users/flai-reference.md` | co-change | Generated from the help text by `make flai-reference` |
| `design/conventions/work-management.md` | design | The definition of done lets the branch lack commits that change only `wip/` |
| `template/root/design/conventions/work-management.md` | design | The same rule in the template |
| `template/CHANGELOG.md` | design | The template's convention change |
| `design/issues/I-0444-…md`, `design/issues/summary.md` | criteria | `flai issue close` |

**Figures.**

- Forecast: 1h, delivery 2026-12-08T10:30:00Z. `flai forecast` gives 36m, 112 s a unit times size 19. It is raised to 1h for three reasons: an ADR the operator answers first, two behaviour changes in verify's reuse, and a baseline convention changed in the template too. Comparable stories took 35m to 65m of agent time: S-0374, which built ADR-0156 with less to document, took 35m, and S-0824 took 65m. The delivery adds the operator's answer on T-3776 to flai's place in the pull order.
- Cost of delay value: 225 USD a week, as `flai cod` gives it from the operator's input. The input is `time_lost_per_cycle` 1h30m at 150 USD an hour, one cycle a week. It stands. The input is seven extra rounds a week at about 13 minutes each. The fix removes the rounds flai's folders start, and the slow tiers of the rounds whose main paths select only cheap tiers.

### Accepted by the orchestrator

- Verified: c6e1c2c90d4d77fab2f30851c17f9c491edbaa14
- At: 2026-12-08T10:23:31Z

Verdict: pass. Close-out passed at c6e1c2c90d4d77fab2f30851c17f9c491edbaa14, every tier including integration and smoke; the diff meets both criteria.
- 1: flai/internal/storygit/committed.go, flai/internal/storygit/committed_test.go, flai/internal/verify/story.go, flai/internal/verify/story_test.go, flai/internal/verify/behindmain.go, flai/internal/verify/behindmain_test.go, flai/internal/verify/asacceptance_reuse_test.go, flai/cmd/verify.go, flai/cmd/verify_test.go
- 2: design/issues/I-0444-a-close-out-runs-its-slow-tiers-again-whole-each-time-main-moves-under-it-and-a.md, design/issues/summary.md
