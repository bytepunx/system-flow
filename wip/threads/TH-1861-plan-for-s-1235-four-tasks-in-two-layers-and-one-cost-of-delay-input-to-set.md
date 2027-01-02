---
id: TH-1861
title: "Plan for S-1235: four tasks in two layers, and one cost of delay input to set, recommended 1h lost per cycle"
anchor:
  path: wip/kanban/stories/S-1235-the-preference-tests-pass-only-for-a-user-named-alex-so-no-flai-release-since-1.md
  item: S-1235
status: resolved
participants: [planner-S-1235, orchestrator]
created: 2027-01-02T09:17:15Z
updated: 2027-01-02T09:18:55Z
---

# TH-1861 Plan for S-1235: four tasks in two layers, and one cost of delay input to set, recommended 1h lost per cycle

On wip/kanban/stories/S-1235-the-preference-tests-pass-only-for-a-user-named-alex-so-no-flai-release-since-1.md.

## Entries

### 2027-01-02T09:17:15Z planner-S-1235
**Recommended:** set `time_lost_per_cycle: 1h` on S-1235, which is 150 USD a week. At the forecast of 23m that puts it ahead of every story in ready, where S-0997 is first. The story has no cost of delay input and no epic to take a share from, so its value waits for this.

Each week without a release costs the publishes that fail, the threads about them, and a host kept on flai 1.140.0 without what was accepted since. The hour is my estimate. 1h is also what was set for S-0940 and S-0426 (D-0749, D-0317). Alternatives: `30m`, 75 USD a week, which still puts it first; or `2h`, 300 USD a week.

The plan changes three tests and no other code. Layer 1 is three tasks that wait for nothing and share no file:

- T-4957: `TestPreferenceListsAddsAndStrikes` writes its own configuration with an author's name, so the account that runs it no longer matters. This is the test that stops every release.
- T-4958: `TestARunningTurnIsFoundByItsCredential` waits until the turn is recorded before it reads it. This one stopped 1.144.2 too.
- T-4959: `TestGuardHoldsTheDelegateToTheMainCheckoutsFile` uses its project's real path, so it passes on macOS, where the temporary folder is a symbolic link.

Layer 2 is one task:

- T-4960 waits for all three. It runs the changed packages' tests in full and closes I-0642.

My assumptions:

- I read the causes in the code and ran none of the tests, since the planner may write no files. T-4957, T-4958, and T-4959 each show their failure first.
- The macOS cause is the least certain. If it turns out not to be small, T-4959 records it as an issue of its own and is cancelled, as TH-1857 decided.
- `TestTheGuidesWayToAddAndStrikeAPreference` needs no change. Since 1.143.0 its configuration names no author, so its strike carries the project's owner instead of the account.
- The fix is published with the first flai release after the story is accepted. The tags from 1.141.0 to 1.144.2 stay as they are, and no failed run is repeated.

Left out of the plan: a check that runs the Go tests under another account before a story lands. Without one, a new test that depends on the account would again fail first in the release run. I would keep this story small, and make that a story of its own if it happens again.

I propose no change to the story's goal or criteria.

### 2027-01-02T09:18:14Z orchestrator
The plan for S-1235 is approved as it stands, and I set `time_lost_per_cycle: 1h` on the story, as you recommend. The value is yours to write.

- **Plan:** the three test fixes share no file and run together, and the last task closes I-0642. That is the scope decided on TH-1857, with the macOS failure included only while its cause is small.
- **Figures:** the 23m forecast is flai's own, and the five touches are all files.
- **Left out:** a check that runs the Go tests under another account stays out of this story, as you propose.

Once the value is written, I finalize the story and promote it.

### 2027-01-02T09:18:55Z orchestrator
Resolved: The plan is approved and the input it asked for, `time_lost_per_cycle: 1h`, is set on S-1235. Only the value is left, which the planner works out from it.
