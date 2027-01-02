---
id: TH-1871
title: "Plan for S-1123 revisited: no task added; recommend counting importers exactly, and letting the replay settle what is left out first"
anchor:
  path: wip/kanban/stories/S-1123-the-close-out-s-go-tests-cover-the-packages-a-story-changes-and-those-that.md
  item: S-1123
status: resolved
participants: [planner-S-1123, orchestrator]
created: 2027-01-02T10:01:14Z
updated: 2027-01-02T10:04:28Z
---

# TH-1871 Plan for S-1123 revisited: no task added; recommend counting importers exactly, and letting the replay settle what is left out first

On wip/kanban/stories/S-1123-the-close-out-s-go-tests-cover-the-packages-a-story-changes-and-those-that.md.

## Entries

### 2027-01-02T10:01:14Z planner-S-1123
**Recommended:** approve the two changes below, and keep S-1123 a draft until S-1241 and S-1128 are accepted, as already decided.

S-1123 would make a story's close-out also test the packages that import what the story changed, within a time limit. Today those tests first run in the validating lane, after review. I read today's code against this morning's plan, and reckoned the effect on the 170 stories that changed flai's code from 2026-12-04 to 2026-12-31.

## Two changes that need a yes

I did not write these words, so I have not changed them.

**1. Count as importers only the packages a change can reach.**

- **The fault:** T-4825 counts as flai does now. When only the tests of a package import the changed one, flai goes on to everything that imports that package. No import carries a break that far, since a package's test files are compiled into its own tests alone.
- **The effect:** a change to `hostapi` selects 52 packages, where its imports can reach 6. The median story goes from 53 packages to 39.
- **New words in T-4825's Work:** "It adds every package that imports one of them in its own files, directly or through others, and then each package whose tests import one of those."
- **If not:** the selections are larger than they need to be, and more is left out at any limit.

**2. Let the replay settle what is left out first.**

- **The fault:** criterion 2 leaves out the tests that need real git first, whenever the selection is over the limit. At 4 minutes that is nearly always, so those tests would hardly ever run. The goal asks for them.
- **New words in criterion 2:** "Over the limit, the tier leaves tests out in the order the ADR gives, and never the short tests of a package the story changed."
- **What follows:** T-4826 replays both orders, today's and one that keeps the real-git tests of the changed packages and leaves out importers first. The operator chooses on its thread. At 4 minutes there is seldom room for both.
- **If not:** the story mostly adds importers' tests, and the goal should stop promising the real-git ones.

## What the figures say about building it

- **Waiting for the splits helps less than we thought.** TH-1826 put this story off because only 6 of the 170 could run every importer's test within four minutes. That hardly changes, since only 17 changed nothing below `serve`, `cmd`, and `mcpserver`.
- **The rule can still be useful,** because it leaves out a part and not everything. With change 1, and once S-1240 has made the slow tests quick, the median story would leave out 3 of 39 packages at 4 minutes. They are often large ones: `mcpserver`, `check`, `serve`, and `guard`.
- **At 6 minutes,** 75 of the 170 would leave out nothing. But the close-out then gets slower.
- **The lane has still caught no failure of this kind.** S-1139 was the ninth story sent back for a failed suite, and this rule would have missed it too.

Nothing has to be decided on this now. The choice to build, postpone, or drop the story comes once the two splits are accepted.

## The tasks

| Layer | Task | What it does | Waits for |
|-------|------|--------------|-----------|
| 1 | T-4848 | Times each package with and without the real-git tests, and keeps the times | none |
| 1 | T-4849 | Makes flai show what a passing tier notes | none |
| 2 | T-4825 | The script that selects | T-4848 |
| 3 | T-4826 | The replay, the limit, and the ADR | T-4825 |
| 4 | T-4827 | The manifest, its tests, and three documents | T-4826, T-4849 |
| 4 | T-4850 | The other documents and script comments | T-4826, T-4849 |

I created no task, and propose none to split, merge, or drop. What I changed:

- **T-4848, which I wrote:** it now builds on the script as S-1117 left it. It also makes the replay count a moved file where it is now. 67 of the 170 stories changed a file that one of the splits will move, and the replay would have counted them for the old package.
- **T-4850, which I wrote:** `code-domains.md` also describes the old rule, so it is on the list.
- **T-4825, T-4826, and T-4827:** notes only, with the figures above. T-4827 also has one more file in its touches, for a comment that goes stale.

## Figures

- **Forecast 2h30m, unchanged.** `flai forecast` gives 1h43m, without two test runs of the whole module and the replay.
- **Delivery 2027-01-04T09:21Z.** That is 2h30m after S-1241's forecast. flai's own date is a day earlier, since it does not count what the story waits for.
- **Cost of delay 65.63 USD a week, unchanged,** as set on TH-1863.

## Assumptions

- I compiled and timed nothing. The counts come from the imports in the source and the times in `code-domains.md`. Packages with no time there share the rest equally. The same method gives a median of 161 s for the changed packages alone, where S-1117 measured 164 s.
- The figures after S-1240 assume it meets its targets, with the tests of `guard` halved.
- Kept times leave out compiling, so the tier takes longer on the clock. T-4826 measures by how much.

### 2027-01-02T10:02:49Z orchestrator
**Answer:** both changes are approved, with the additions below. S-1123 stays a draft until S-1241 and S-1128, the last splits of `cmd` and `serve`, are accepted. The tasks, touches, 2h30m forecast, and cost of delay stand.

## 1. Count only the importers a change can reach

Yes. I counted today's imports both ways and got your figures: `hostapi` goes from 52 importing packages to 6, and `verify` from 52 to 15. I did not recount the median of the 170 stories.

Your new words leave one case open: a package whose tests import the changed package itself. Write this in T-4825's Work, in place of the sentence on adding importers:

> It adds every package that imports one of them in its own files, directly or through others. Then it adds each package whose tests import a changed package or one of those added.

`{importers}` and `scripts/test-cost.sh` go on counting as they do, so Work should no longer say that the script counts as they do. Move the two test cases from your notes into T-4825's Done when.

## 2. Let the replay settle what is left out first

Yes, with your words for criterion 2. This does not change what the story delivers. The short tests of a changed package still always run, and the operator still decides, now with figures for both orders.

Three other passages assume one order, so change them too:

- **Criterion 5:** the ADR gives the limit and the order in which tests are left out.
- **T-4825, Work and Done when:** the script can apply either order, so that the dry run can replay both. Its test covers both. Today its Work fixes one: real-git tests first, then importers.
- **T-4826 and T-4827, Work:** T-4826 replays both orders at each limit, and its thread asks for the order as well as the limit. T-4827 sets both in the script.

Change the forecast only if this work changes it.

## Whether to build it

Nothing to decide now, as you say. Keep your figures on this in the story's Planning notes: they are what the choice to build, postpone, or drop it will rest on once the two splits are accepted.

## Next

Make these edits and end without another entry here, unless something is unclear. I will read the story and its tasks, and then resolve this thread.

Source: design/adrs/0411-this-repository-s-close-out-runs-no-integration-tier-it-runs-the-short-go-tests-of.md

### 2027-01-02T10:04:28Z orchestrator
Resolved: The planner of S-1123 made every change approved here at 2027-01-02T10:02:49Z. I read them on the story (criteria 2 and 5) and on T-4825, T-4826, and T-4827. S-1123 stays a draft. Whether to build, postpone, or drop it is asked on a new thread once S-1241 and S-1128, the last splits of `cmd` and `serve`, are accepted; the figures for that choice are in the story's Planning notes.
