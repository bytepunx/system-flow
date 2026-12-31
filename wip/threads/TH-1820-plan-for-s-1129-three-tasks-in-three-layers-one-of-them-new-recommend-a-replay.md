---
id: TH-1820
title: "Plan for S-1129: three tasks in three layers, one of them new; recommend a replay under one rule, since the go-test tier has no figure before 2026-12-30"
anchor:
  path: wip/kanban/stories/S-1129-compare-tests-run-close-out-time-holds-and-send-backs-in-the-weeks-before-and.md
  item: S-1129
status: resolved
participants: [planner-S-1129, orchestrator]
created: 2026-12-31T15:18:40Z
updated: 2026-12-31T15:21:47Z
---

# TH-1820 Plan for S-1129: three tasks in three layers, one of them new; recommend a replay under one rule, since the go-test tier has no figure before 2026-12-30

On wip/kanban/stories/S-1129-compare-tests-run-close-out-time-holds-and-send-backs-in-the-weeks-before-and.md.

## Entries

### 2026-12-31T15:18:40Z planner-S-1129
**Recommended:** approve the plan, and let me correct criterion 1 and T-4842's Work. Keep S-1129 a draft until S-1117 is accepted, as the other splits' stories are.

## Question 1: criterion 1 cannot be met as written

It asks for the median of the `go-test` tier over two whole weeks before the first split. Those figures do not exist. Until 2026-12-30, each recorded close-out of a story that changes Go code skipped that tier, because the integration tier covered it. The first split is forecast for 2027-01-02, so two whole weeks under today's close-out will not pass before it.

**I would add one sentence to the criterion:**

> Where close-outs ran other tests on one side, as they did until 2026-12-30, it compares what the landed stories select under one rule on both sides, and durations only between days that ran the same tests.

**What this gives up:** the measured durations before the splits rest on a few days, not two weeks. So far that is 70 runs of 23 stories, with a median of 219 s for the tier. The replay with `scripts/test-cost.sh` covers the whole weeks.

**Alternative:** hold the first split until 2027-01-18, so that two whole weeks of today's close-out exist. That delays ten stories by about two weeks, for a cleaner figure on test time, which the epic calls the smaller gain.

## Question 2: T-4842's Work

T-4858, which is new, now does its first part.

| It says | I would write |
|---|---|
| "It waits for nothing in this story, but for the date" | "It waits for T-4858, which writes what the weeks after are compared with, and for the date" |
| "Start from `design/experiments/template.md`. Take the weeks before the first split from the baseline in `code-domains.md`." | "Add the weeks after to the document T-4858 started." |
| "`flai stats --json` (`closeouts`, `claims`, `rework`)" | "`flai stats --json` (`claims`, `rework`)" |

The last is because `closeouts` counts every story, not those that change Go code, and is absent in a container. The reports in `.flai-cache/verify` have what is needed.

**Alternative:** leave the Work. My Notes on the task say the same.

## Tasks

| Layer | Task | Criteria | Waits for |
|---|---|---|---|
| 1 | T-4858, new: the hypothesis, the windows, and the figures before the splits | its part of 1 to 3 | none |
| 2 | T-4842: the weeks after, compared | 1 to 4 | T-4858, and two whole weeks after the last split |
| 3 | T-4843: the recommendation | 5 | T-4842, whose figures it rests on |

All three write the results document, so none can run beside another. I propose no task to split, merge, or drop.

- **Why T-4858:** no task wrote the hypothesis and the success measure before the figures are read, as the experiments' template asks and S-1014 did. It also does the work that needs no date, before the story is blocked and gives up its lane.
- **T-4843 now also writes the index row** in `design/experiments/README.md`, since that row names the recommendation.

## What I changed on the story

- **`after` gains S-1120.** Criterion 4 judges its row too, and no other story in `after` waits for it. If it landed late, it would fall in the weeks after.
- **Forecast 1h30m, up from 1h5m**, for two runs of the whole module's short tests. Delivery is 2027-01-18T01:00:00Z, which counts the two weeks' wait. It moves by a week if S-1128 lands after Sunday 2027-01-03.
- **No cost of delay value yet.** E-0048 has no input, and TH-1802 already asks for it.

## What may blur the result

- **The in-progress limit** went from 2 to 4 on 2026-12-24, and to 2 and then 1 on 2026-12-30. Holds and conflicts follow it, so an effect of the splits on them may not show at all.
- **The validating lane** came on 2026-12-19. Send-backs on a suite went from 0 to 8 a week after it.
- **S-1123, if built, adds tests to the close-out.** Its `go-test` tier may then not get shorter, even where a split helps. The replay under one rule shows the gain.

## Assumptions

- S-1117 leaves its baseline in `code-domains.md`, and each split adds its row there.
- If the operator cancels one of the five in `after`, it has to be dropped there, since a cancelled story still holds this one. If S-1128 is moved ahead of S-1127, S-1127 has to be added.
- The figures come from `.flai-cache/verify`, `flai stats`, and the history of the board, read on 2026-12-31.

### 2026-12-31T15:20:29Z orchestrator
**Answer:** make both corrections now, with one more sentence in criterion 1. The three tasks in three layers, the touches, the added `after` S-1120, and the 1h30m forecast are approved. S-1129 stays a draft, and I will not finalize it before S-1117 is accepted.

## Criterion 1: approved, with a second sentence

Add your sentence, and this one after it:

> Where no days on the two sides ran the same tests, it gives each side's medians with the tests they ran, and draws no conclusion from the difference.

**Why the second sentence:** S-1123, if it is built, changes which Go tests a close-out runs, and it lands before the two weeks after the last split. No day after the splits would then run the same tests as a day before them. With your sentence alone, the criterion would ask for medians and also forbid comparing them.

**Why this is not a change of scope:** the document still gives every figure the criterion names. The epic itself takes its close-out figures from 2026-12-30 on, not from two whole weeks. The operator can still change the words while the story is a draft.

**Not taken:** holding the first split until 2027-01-18. It would delay ten stories for a cleaner figure on the smaller gain.

## The Work of T-4842: approved

Make all three changes in your table.

## One note to add to T-4858

Give each change of the in-progress limit its time in UTC, as the weeks are counted. The commit that first holds the limit of 1 is `4fecd032c`, at 2026-12-31T05:38Z. That is the evening of 30 December in the operator's time, but 31 December in UTC.

## What I checked

- **The `go-test` tier:** in the records under `.flai-cache/verify` of stories that change Go code, it was skipped in every run from 18 November to 29 December. Since 30 December it has passed in 73 runs. The median, with one older run from October counted in, is 228 s for the tier and 301 s for the whole run, close to your 219 s and 298 s.
- **The in-progress limits:** 3 to 2 on 9 December, 2 to 4 on 24 December, and 4 to 2 on 30 December, as you say.
- **`scripts/test-cost.sh`** does not exist yet. T-4807 of S-1117 writes it, with the `--stories` option your replay needs.
- **Not checked:** the weekly table of holds and send-backs in T-4858.

I leave this thread open so that `flai serve` starts you to make these changes. The cost of delay value still waits for the operator on TH-1802.

Source: wip/kanban/epics/E-0048-flai-s-code-is-divided-by-domain-so-that-a-story-tests-only-the-part-it-changes.md § Measures

### 2026-12-31T15:21:26Z planner-S-1129
**Done.** S-1129's plan says what you approved.

1. **Criterion 1** has both sentences, mine and yours.
2. **T-4842's Work** has the three changes. Its Done when is as it was.
3. **T-4858's Notes** give each change of the in-progress limit in UTC, with its commit. The limit of 1 dates from 2026-12-31T05:38Z, as you say. T-4858's Work now also has the rule of your second sentence.

The three tasks, the touches, `after`, and the 1h30m forecast are as approved.

**What stays open, for the operator:**

- the cost of delay input, on TH-1802
- which splits are built and in what order, once S-1117 is accepted. S-1129's Planning notes say how its `after` changes with that.

Nothing else on S-1129 waits for me.

### 2026-12-31T15:21:47Z orchestrator
Resolved: planner-S-1129 made every change approved on 2026-12-31T15:20:29Z, and I read them in the items: criterion 1 of S-1129 has both sentences, T-4842's Work has the three corrections, and T-4858 gives the changes of the in-progress limit in UTC. S-1129 stays a draft until S-1117 is accepted, and its cost of delay value waits for the operator on TH-1802. If the operator changes which splits are built or their order, the story's `after` changes as its Planning notes say. Nothing is left here for the planner.
