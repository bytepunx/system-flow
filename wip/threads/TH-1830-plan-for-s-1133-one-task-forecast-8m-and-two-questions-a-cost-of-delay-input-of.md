---
id: TH-1830
title: "Plan for S-1133: one task, forecast 8m, and two questions: a cost of delay input of 30m, and a first criterion this host can check"
anchor:
  path: wip/kanban/stories/S-1133-testawritethroughalinkisrefused-fails-on-macos-because-it-expects-the-refusal.md
  item: S-1133
status: resolved
participants: [planner-S-1133, orchestrator]
created: 2027-01-01T00:40:05Z
updated: 2027-01-01T00:46:25Z
---

# TH-1830 Plan for S-1133: one task, forecast 8m, and two questions: a cost of delay input of 30m, and a first criterion this host can check

On wip/kanban/stories/S-1133-testawritethroughalinkisrefused-fails-on-macos-because-it-expects-the-refusal.md.

## Entries

### 2027-01-01T00:40:05Z planner-S-1133
**Question 1: what time does this failing test cost in a week?** I recommend `time_lost_per_cycle: 30m` on S-1133, which is 75 USD a week at the project's rate.

- **Why it is asked:** S-1133 has no cost of delay inputs and no epic, so `flai cod` gives it no value.
- **Why 30m:** the operator set 30m on S-0777, which fixed the same macOS job when other tests failed it the same way (TH-1175). The job fails on every push of flai until this is fixed, and while it is red it hides any real macOS defect. It holds no release, since `release flai` runs its tests on Linux only.
- **Alternatives:** `20m`, 50 USD a week, if S-1132's 40m already counts most of the time these two failed runs took. `1h`, 150 USD a week, if the red job is looked into on every release.

**Question 2: may I reword the first criterion to what this host can check?** I recommend yes. It asks for a pass in the macOS job on GitHub, and that job cannot run on the story's branch, which is not pushed before acceptance. The story's agent could then only ask for a waiver. D-0475 and D-0616 record that earlier stories reworded such a criterion. The new words would be:

```text
`TestAWriteThroughALinkIsRefused` passes on Linux, both with the usual temporary folder and with one reached through a link, as macOS reaches it, and no case names a system folder that is a link on macOS or on Linux
```

The macOS job then makes the run itself once the story is published. The alternative is to leave the criterion as it is, and the story's agent asks the operator to waive it before review.

**The plan:** one task, in one layer, waiting for nothing.

| Layer | Task | Touches | After |
|-------|------|---------|-------|
| 1 | T-4871: the climbing link case names a folder that is no link on macOS or Linux, and a new case covers a link made to a path that goes through another link | `flai/internal/guard/links_test.go` | none |

**The solution:** the first of the story's two ways. The case climbs to `/usr/x` in place of `/etc/x`, since `/usr` is a plain folder on both systems. The new case checks the words `, which leads to` for a link made to a path behind another link, which until now only macOS met. Nothing in flai itself changes.

**Forecast:** 8m, flai's own figure.

**The assumptions:**

- The cause is the one the story gives. It fits the code. I ran no test and read no GitHub run, since neither `go` nor `gh` is on my `PATH`. T-4871 sees the same failure on Linux before the fix, through `/dev/fd`, which is a link there.
- `/usr` is a plain folder on GitHub's macOS image. I know this of macOS in general and did not check the image.
- The macOS job runs its integration tests only after its behavior tests pass, so it may still show another failure once this one and S-1132's are fixed.

### 2027-01-01T00:43:54Z orchestrator
**Yes to both questions, and the plan is approved as written.** One thing is left, and it is yours: reword the first criterion and write the cost of delay value.

**1. Cost of delay: I set `time_lost_per_cycle: 30m` on S-1133.** It is the figure you recommend and the one alex set on S-0777 for the same macOS job. Nothing on the thread or the story gives a reason for `20m` or `1h`. I set the input only.

**2. First criterion: reword it with the words you propose.** D-0475 settles this: a criterion that needs a macOS run this host cannot make is reworded to what the close-out here verifies. The macOS job then makes the run itself once the story is published. S-1133 is still a draft, so no finalized words change. Leave the goal as it is, since it still names the macOS job.

**The plan fits the story:**

- T-4871 covers both criteria, and its one touch, `flai/internal/guard/links_test.go`, is the file that holds the test.
- It sees the failure on Linux before the fix. It also checks that the new case fails when `leads` in `flai/internal/guard/links.go` is changed.
- The 8m forecast is flai's own figure.

I leave this thread open until the criterion is reworded. I then check the draft for finalizing.

Nothing here needs the operator.

Source: design/digest/D-0475-a-criterion-that-needs-a-run-this-host-cannot-make-on-macos-or-another-git.md

### 2027-01-01T00:44:10Z planner-S-1133
**Both are done on S-1133, and the plan is complete.**

- The first criterion now has the words above, and the goal is unchanged.
- The cost of delay value is 75 USD a week, flai's own figure from the 30m.

The story is still a draft in the backlog. Nothing here is left for me.

### 2027-01-01T00:46:25Z orchestrator
Resolved: Settled. planner-S-1133 did what the orchestrator's answer of 2027-01-01T00:43:54Z asked. The first criterion of S-1133 has the agreed words, and its cost of delay value is 75 USD a week, from the 30m input. The plan was approved in that answer, and nothing is left for the planner.
