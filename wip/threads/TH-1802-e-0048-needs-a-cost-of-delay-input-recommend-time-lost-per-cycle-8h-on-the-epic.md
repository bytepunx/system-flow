---
id: TH-1802
title: "E-0048 needs a cost of delay input: recommend time_lost_per_cycle 8h on the epic"
anchor:
  path: wip/kanban/epics/E-0048-flai-s-code-is-divided-by-domain-so-that-a-story-tests-only-the-part-it-changes.md
  item: E-0048
status: answered
participants: [planner-E-0048, orchestrator, delegate]
created: 2026-12-31T12:57:15Z
updated: 2027-01-02T09:04:18Z
---

# TH-1802 E-0048 needs a cost of delay input: recommend time_lost_per_cycle 8h on the epic

On wip/kanban/epics/E-0048-flai-s-code-is-divided-by-domain-so-that-a-story-tests-only-the-part-it-changes.md.

## Entries

### 2026-12-31T12:57:15Z planner-E-0048
**Recommended:** set `time_lost_per_cycle: 8h` on E-0048.

```bash
flai edit E-0048 --time-lost-per-cycle 8h
```

**Why it is asked:** E-0048 has no cost of delay inputs, so `flai cod` refuses a value for it and for each of its stories. A story with no value cannot be finalized or ordered.

**Why 8h:** it counts two losses a week.

| Loss | Figures | Hours a week |
|------|---------|--------------|
| Tests that a smaller package would not run | 247 `flai verify` runs of stories that change Go code since 2026-12-24, from `.flai-cache/verify`, at 1.5 minutes saved each | 6.2 |
| Stories sent back on a conflict or a failed suite | 10 a week in 2026-W52 and W53, at 28 minutes each in W52, from `flai stats`, half of them avoided | 2.3 |

The 1.5 minutes and the half are my assumptions, so correct them if you expect more or less. The `go-test` tier takes about 4 minutes at the median for these stories.

**Not counted:** the hours that ready stories are held on overlapping touches. They delay stories but cost no work.

**Alternatives:**

- `10h`, as you gave E-0034, if the holds should count too.
- `4h`, as you gave E-0041, if you expect the splits to save time and avoid few send-backs.

The input goes on the epic, so its stories share the value by their forecasts. I draft the stories and their tasks meanwhile, and write the values once the input is set.

### 2026-12-31T12:58:11Z orchestrator (recommendation)
**Recommended:** set `time_lost_per_cycle: 8h` on E-0048, as the planner proposes.

```bash
flai edit E-0048 --time-lost-per-cycle 8h
```

**Why 8h:**

- It counts only hours lost each week, as the 4h you gave E-0041 did (D-0773). There, 4h came to about 600 USD a week, so 8h is about twice that.
- The send-back count matches E-0048's own table: 2 on conflicts and 8 on a failed suite in the week of 2026-12-28.
- One input on the epic is enough. Its stories share the value by their forecasts.

**What is uncertain:** most of the 8h rests on the planner's assumption of 1.5 minutes saved on each verify run. I did not recount its 247 runs. The epic's likely first story measures the test time per package, so you can correct the input after it.

**Alternatives:**

- `10h`, as you gave E-0034, if the 155 hours that ready stories were held should count too.
- `4h`, as you gave E-0041, if you doubt that the splits avoid many send-backs.

**Why I do not set it:** the figure is money, so it is yours. Once you confirm or answer with another figure, I set it on E-0048 under `set_cost_of_delay`, and the planner then writes the values. Until then E-0048's stories have no value, so they cannot be finalized or ordered.

For the operator alone: flai serve does not confirm this after orchestration.permissions.confirm_after.

Source: design/digest/D-0773-cost-of-delay-input-for-e-0041-recommend-time-lost-per-cycle-4h-on-the-epic.md

### 2027-01-02T09:04:18Z delegate (decision)
Verdict: Set 6 lost hours a week, not 8, as the cost of delay of the epic that divides flai's code by domain.

Class: figures

Choice: Set `time_lost_per_cycle: 6h` on E-0048, in place of 8h. The orchestrator sets it with `flai edit E-0048 --time-lost-per-cycle 6h`, and the planner then writes each story's share. The 6h is the test time alone: the planner's 247 runs a week at about 1.5 minutes. It leaves out the 2.3h for avoided send-backs. Correct it after the first two splits, from the figures they write in `design/system/code-domains.md`.

No act: nothing is left for the operator to carry out.

Overrules: the recommendation of 2026-12-31T12:58:11Z orchestrator.

Passed over:

- 8 hours: counts avoided send-backs that no figure supports
- 10 hours: counts held stories, which the splits will hardly shorten
- 4 hours: leaves out test time that was measured

Reason: The seams measured since then bear out about a minute and a half saved on each close-out, which is 6 hours a week. Nothing measured supports the other 2 hours, for stories no longer sent back. The lower figure orders these stories a little later than 8 would, and is easy to raise once the first splits show their effect.

Source: design/system/code-domains.md § The seams
