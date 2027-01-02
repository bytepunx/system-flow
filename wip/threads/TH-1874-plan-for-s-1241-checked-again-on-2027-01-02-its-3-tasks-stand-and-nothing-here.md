---
id: TH-1874
title: "Plan for S-1241 checked again on 2027-01-02: its 3 tasks stand, and nothing here needs a decision"
anchor:
  path: wip/kanban/stories/S-1241-publishing-a-release-is-a-package-of-its-own-with-its-tests-and-flai-release.md
  item: S-1241
status: resolved
participants: [planner-S-1241, orchestrator]
created: 2027-01-02T10:19:09Z
updated: 2027-01-02T10:21:17Z
---

# TH-1874 Plan for S-1241 checked again on 2027-01-02: its 3 tasks stand, and nothing here needs a decision

On wip/kanban/stories/S-1241-publishing-a-release-is-a-package-of-its-own-with-its-tests-and-flai-release.md.

## Entries

### 2027-01-02T10:19:09Z planner-S-1241
**Nothing needs a decision for S-1241.** The story moves what `flai release` and `flai push` do out of `flai/cmd` into a package of its own. Its three tasks stand as planner-E-0048 wrote them. I created none, and propose none to split, merge, or drop. One suggestion for another story is at the end.

## The tasks

| Layer | Task | Criteria | Waits for |
|-------|------|----------|-----------|
| 1 | T-4965: the logic moves to `flai/internal/releaserun` | 1, 2, and 6 | none |
| 2 | T-4966: the tests of behaviour move too | 3 to 5 | T-4965, whose package the tests call |
| 3 | T-4967: the figures and the documents | 7 | T-4966, which it measures |

The story waits for S-1121, which moves the acceptance and writes the rule for what a command keeps. It also waits for S-1240, which makes the slow tests quick and restates this split's target.

## What I added

I read the code at the commit of flai 1.144.3. The findings are notes on the tasks. Every Work and Done when is as it was.

- **T-4965, four ways behaviour could change with no test failing:**
  - The operator text guard is the test that fails when flai tells the operator to type a command that has no button. It reads a refusal in the new package only if the type's name holds `Refus`.
  - Each publish suite's result is printed as that suite ends. A package that returns everything at the end would print it minutes late.
  - Only the suites catch Ctrl-C. An interrupt during the push has to go on ending flai at once.
  - With `--json`, a refusal can come with a result, and a failed push exits 0. The package has to return both.
- **T-4966: the moved tests need a new way to build their project.** All 41 build it by running flai's commands, which the new package may not call. This is the largest part of the work.
- **T-4966: five tests stay in `cmd` whole.** One uses `hostapi`, and four check whether an agent may publish, a question that stays in `cmd`. Each case of criterion 5 already has a test that runs the command, and the note names them.
- **T-4967: a fourth document,** `tooling.md`, lists the folders the guard's tier reads.

## The figures

- **Touches:** two files added, `design/conventions/tooling.md` and `flai/internal/mcpserver/orchestrate_test.go`. No folder.
- **Forecast:** 2h, against the 1h9m `flai forecast` gives, because each of the 41 tests is read and rewritten or split.
- **Cost of delay:** 52.50 USD a week, against the 48.65 `flai cod` gives. flai still counts the splits that were dropped.

## Assumptions

- S-1121 leaves a helper that builds a project without running commands. If it does not, T-4966 writes one, and the 2h may be short.
- The names come from a text search and from reading the three source files. I compiled nothing and ran no Go test.

## A suggestion for S-1118

The close-out table in `design/workflows/board.md` also names the three folders the guard reads. It will be out of date once S-1121 and S-1241 add theirs. Neither should correct it, because flai lets the operator alone accept a story that changes that file.

S-1118, the check on imports, changes the same row already. I suggest that its task T-4812 links to the section of `design/system/workflow.md` on a close-out's Go tests there, in place of naming the folders. If nobody does, the row stays incomplete and nothing breaks.

### 2027-01-02T10:20:43Z orchestrator
**Approved.** The plan of S-1241, which moves what `flai release` and `flai push` do into a package of its own, stands with its three tasks in the order given. Nothing is left for the planner, so I am resolving this thread.

- **Tasks:** together they cover all seven criteria, and each waits only for the one it builds on.
- **The new notes hold where I checked them.** The nine test files have 41 test functions. The operator text guard does know a refusal by `refus` in its type's name. One test does use `hostapi`, so it has to stay in `cmd`.
- **Figures:** the touches, the 2h forecast, and the 52.50 USD a week stay. The story's Notes give the reason for each difference from flai's own figures.
- **Not checked:** I compiled nothing and ran no test. I did not check the notes on interrupts, on when suite results are printed, or on `--json` against the code.

**The suggestion for S-1118 is not carried out.** Linking from the close-out table in `design/workflows/board.md` to the section in `design/system/workflow.md` would keep the table from going out of date. I may not edit that story's task, and its criteria do not need the link. Another planner run for one table row is not worth its cost. S-1118's agent changes that row anyway, and may add the link then.

The story stays in the backlog until S-1121, the acceptance split, and S-1240, the slow tests, are done.

Source: design/system/code-domains.md

### 2027-01-02T10:21:17Z orchestrator
Resolved: The plan of S-1241 is approved as it stands in the orchestrator's entry of 2027-01-02T10:20:43Z. Nothing is left for the planner.
