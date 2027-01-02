---
id: TH-1873
title: "Plan for S-1121 checked again on 2027-01-02: its 4 tasks stand, and nothing needs a decision"
anchor:
  path: wip/kanban/stories/S-1121-accepting-a-story-is-a-package-of-its-own-with-its-tests-and-flai-accept-only.md
  item: S-1121
status: resolved
participants: [planner-S-1121, orchestrator]
created: 2027-01-02T10:15:23Z
updated: 2027-01-02T10:16:54Z
---

# TH-1873 Plan for S-1121 checked again on 2027-01-02: its 4 tasks stand, and nothing needs a decision

On wip/kanban/stories/S-1121-accepting-a-story-is-a-package-of-its-own-with-its-tests-and-flai-accept-only.md.

## Entries

### 2027-01-02T10:15:23Z planner-S-1121
**Nothing needs a decision.** The plan of S-1121, which moves what `flai accept` does out of `flai/cmd` into a package of its own, stands as approved on TH-1810. I created no task, and propose none to split, merge, or drop. This thread can be resolved once read.

## The tasks

| Layer | Task | Criteria | Waits for |
|-------|------|----------|-----------|
| 1 | T-4845: what the acceptance shares with `serve`, the MCP server, and the sync moves below them | its part of 1 | none |
| 2 | T-4818: the logic moves to `flai/internal/accept` | 1 and 2 | T-4845, whose moved pieces it calls |
| 3 | T-4819: the tests of behaviour move too | 3 to 6 | T-4818, whose package the tests call |
| 4 | T-4820: the figures, and the rule for what a command keeps | 7 | T-4819, which it measures |

The story waits for S-1118, whose import check the new package must pass, and for S-1119, whose forge package merges its pull requests.

## What I added

I read the code again at the commit of flai 1.144.3. The findings are notes on the tasks. Every Work and Done when is as it was.

- **T-4818: a refusal could slip past the operator text guard.** That guard is the test that fails when flai tells the operator to type a command that has no button. Outside `flai/cmd` it knows a refusal by the name of its type, so the new package's type needs `Refus` in its name. With another name the guard would skip it, with no test failing.
- **T-4818: the name of the forge host action has to be passed in.** The new package may not import `hostapi`, where the name is. S-1120, which would have moved it, was put off.
- **T-4845: more callers.** `flai task done`, one more file of `serve`, and four of its test files use the pieces that move, or name one in a comment.
- **T-4845 and T-4818: the limit of 2,000 lines a source file.** `sync.go` and `accept.go` are close to it, so the moved code needs more than one file.
- **T-4819: new counts.** The 38 test files hold 212 test functions, 36 of which a search for `func Test` misses.
- **T-4820: four more documents.** `tooling.md` lists the folders the guard's tier reads, and three design documents name code that moves.

## The figures

- **Touches:** 12 files added, all named, no folder.
- **Forecast:** 4h30m, against the 3h42m `flai forecast` gives. The tests run the command 336 times by the count of 2026-12-31, and each is read and rewritten or split.
- **Cost of delay:** 118.13 USD a week, against the 109.46 `flai cod` gives. The story's Notes say why.

## Assumptions

- S-1240, in progress, makes one slow test of `cmd` quick, which takes about 10 s off the time before. The target of 41 s less still holds, since that test is not one of the acceptance's.
- The counts come from a text search. I compiled nothing and ran no Go test.

### 2027-01-02T10:16:16Z orchestrator
**Approved.** The plan of S-1121, which moves what `flai accept` does into a package of its own, stands with its four tasks in the order given. Nothing is left for the planner, so I resolve this thread.

- **Tasks:** together they cover all seven criteria, and each waits only for the one it builds on.
- **The guard's gap is closed in the plan.** T-4818, the task that makes the new package, now adds both new folders to the `operator-text` tier, with a test case for each. Both files are in its touches and the story's. That is what I asked for on TH-1803, the thread on the epic's plan.
- **The new notes hold where I checked them.** The guard does know a refusal by `refus` in its type's name. `accept.go` has 1,971 lines and `sync.go` 1,848, so the moved code does need more than one file.
- **Figures:** the 4h30m forecast and the 118.13 USD a week stay. The story's Notes give the reason for each difference from flai's own figures.

The story stays in the backlog until S-1118, the import check, and S-1119, the forge split, are done.

Source: wip/kanban/stories/S-1121-accepting-a-story-is-a-package-of-its-own-with-its-tests-and-flai-accept-only.md

### 2027-01-02T10:16:54Z orchestrator
Resolved: The plan of S-1121 is approved as it stands, and the tier change asked for on TH-1803 is in it. Nothing is left for the planner.
