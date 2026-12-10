---
id: S-0927
type: story
nature: improvement
title: Move this repository's integration and smoke from queue and when to verify's when in design/workflows/board.md
status: done
owner: alex
created: 2026-12-10T20:35:51Z
updated: 2026-12-10T23:03:59Z
transitions:
  - to: ready
    at: 2026-12-10T21:38:59Z
    by: alex
  - to: in-progress
    at: 2026-12-10T21:39:04Z
    by: agent-S-0927
  - to: review
    at: 2026-12-10T22:09:38Z
    by: agent-S-0927
  - to: done
    at: 2026-12-10T23:03:59Z
    by: alex
tags: [flai]
touches: [design/workflows/board.md, system-flow.yaml, flai/cmd/suites_e2e_test.go, design/conventions/tooling.md, design/issues/I-0463-flai-check-finds-manifest-tests-retired-outside-the-story-at-close-out.md, design/issues/summary.md, flai/internal/verify/select_test.go, design/system/workflow.md, design/system/project-manifest.md, design/conventions/code-quality.md]
after: [S-0917]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 1839
  priced_by: harness
  turns:
    - day: 2026-12-10
      test_runs: 3
      hand_edits: 1
      work: 18
  models:
    - model: claude-opus-5-5
      input: 50
      output: 23338
      cache_read: 5932673
      cache_write: 339043
      cost: 4.3658
  strategic:
    - kind: planner
      seconds: 157
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 50
          output: 15765
          cache_read: 1997840
          cache_write: 107436
          cost: 1.5746
    - kind: orchestrator
      seconds: 254
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 65
          output: 386
          cache_read: 2432143
          cache_write: 400402
          cost: 0.9711
        - model: claude-sonnet-5-5
          input: 10
          output: 84
          cache_read: 121483
          cache_write: 41189
          cost: 0.1376
cost_of_delay:
  inputs:
    time_lost_per_cycle: 5m
    by: orchestrator
    at: 2026-12-10T20:38:23Z
  value: 12.5
  by: planner-S-0927
  at: 2026-12-10T20:38:40Z
forecast:
  duration: 45m
  delivery: 2026-12-10T21:53:00Z
  basis: "Its own forecast of 45m; 2nd in the pull order with an in-progress limit of 2, behind S-0241."
  by: flai
  at: 2026-12-10T21:00:19Z
finalized:
  by: orchestrator
  at: 2026-12-10T20:39:39Z
---
# S-0927 Move this repository's integration and smoke from queue and when to verify's when in design/workflows/board.md

## Goal

This repository's `integration` and `smoke` tiers still give `queue` and `when` in `system-flow.yaml`. S-0917 gave a transition's `verify` a `when` that says the same in the workflow file, and retires both keys once the file gives it. This story moves the two tiers over, with no change to what any step runs. It was T-3888 of S-0917, split out on TH-1419 and TH-1433.

## Acceptance criteria
- [x] `design/workflows/board.md` gives the `verify.when` that `flai check` advises for `integration` and `smoke`, and neither tier in `system-flow.yaml` gives `queue` or `when`
- [x] A test on a copy of this repository's manifest and workflow file shows that every step runs what it ran before: a story that changes `flai/x.go` runs `integration` and `smoke` at its close-out, one that changes only `scripts/integration.sh` leaves them to the merge queue's batch, and the batch runs both for every story
- [x] `flai check --strict` gives no `manifest.tests-retired` and no workflow finding on this repository, and I-0463 is closed

## Tasks
- T-3938 Give integration and smoke verify's when in design/workflows/board.md and drop their queue and when from system-flow.yaml
- T-3939 Rewrite tooling.md's project addition to name verify's when in design/workflows/board.md and ADR-0359
- T-3940 Show on a copy of this repository's manifest and workflow file that the close-out and the merge queue's batch run what they ran before
- T-3941 Close I-0463 with the reason that this repository's integration and smoke now give verify's when and no queue or when

## Notes

Pull this story only once a flai release that reads `verify.when` is installed on this host and on every host that opens this repository. `after: S-0917` holds it until S-0917 is accepted, but not until that release is installed. The workflow file's parse is strict, and a flai that cannot run the file refuses to open the repository (ADR-0307 §2), so an older flai would stop `flai serve`, the MCP server, and every agent.

From T-3888's work:

- The lines `flai check` advises go on the move from in-progress to review, and on the acceptance: T-3880's mapping writes `verify.when` on both (ADR-0359). Take them from the check's finding rather than by hand.
- In `design/conventions/tooling.md`, below the marker only, rewrite the project addition's clause "they keep `queue` and `when`, ADR-0323" to name `verify`'s `when` in `design/workflows/board.md` and ADR-0359.
- The test fits in `flai/cmd/suites_e2e_test.go`, with `flai/cmd/testdata/e2e-suites-board.md`.

### Planning

`after: S-0917`. This story reads S-0917's output: the parse of `verify.when` in the workflow file, the close-out's and the acceptance's readers of it, the mapping and `flai check`'s advice that write the lines this story copies, and ADR-0359, which `tooling.md`'s rewritten clause names. It also creates I-0463, which this story closes. None of that is on main until S-0917 is accepted.

Touches. All five of T-3888's touches are kept, as declared. Two are added:

- Design, from criterion 3: `design/issues/I-0463-flai-check-finds-manifest-tests-retired-outside-the-story-at-close-out.md`, the issue file S-0917 created, which `flai issue close` changes, and `design/issues/summary.md`, which it regenerates.
- Co-change: `flai touches suggest` listed `template/CHANGELOG.md`, `flai/internal/verify/select_test.go`, the docs, and the template's conventions. None is added. This story changes only this repository's own manifest, workflow file, and project addition, and no flai behaviour, template file, or user-facing command. The code layout confirmed that `flai/cmd/suites_e2e_test.go` and its testdata board exist already.

No folder touch is kept.

Forecast: 45m. `flai forecast` gave 18m, at size 8 from 3 criteria and 5 touches. I raised it for two reasons. The test builds three cases on copies of the manifest and the workflow file, and checks the batch as well as the close-out. The close-out runs `integration` and `smoke`, which took about twelve minutes in S-0917. Delivery also waits on a flai release that reads `verify.when` being installed on this host, which no forecast models.

Cost of delay: 12.50 USD a week, as `flai cod` gives it. The input is 5m of time lost per cycle, which the orchestrator set on TH-1438 as recommended there, the same as S-0917's. It stands unadjusted, since this story finishes S-0917's work.
