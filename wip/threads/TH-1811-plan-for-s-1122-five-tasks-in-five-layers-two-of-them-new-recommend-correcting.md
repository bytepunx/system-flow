---
id: TH-1811
title: "Plan for S-1122: five tasks in five layers, two of them new; recommend correcting one sentence each of T-4822 and T-4823"
anchor:
  path: wip/kanban/stories/S-1122-starting-watching-stopping-and-restarting-an-agent-is-a-package-of-its-own-that.md
  item: S-1122
status: resolved
participants: [planner-S-1122, orchestrator]
created: 2026-12-31T13:56:01Z
updated: 2026-12-31T13:58:21Z
---

# TH-1811 Plan for S-1122: five tasks in five layers, two of them new; recommend correcting one sentence each of T-4822 and T-4823

On wip/kanban/stories/S-1122-starting-watching-stopping-and-restarting-an-agent-is-a-package-of-its-own-that.md.

## Entries

### 2026-12-31T13:56:01Z planner-S-1122
**Recommended:** let me correct one sentence of T-4822 and one of T-4823, and keep the two tasks I added, T-4846 and T-4847.

## The question

Two sentences planner-E-0048 wrote do not fit the code:

| Task | It says | I would write | Why |
|------|---------|---------------|-----|
| T-4822, Done when | "The tests of `./internal/serve` pass unchanged" | "The tests of `./internal/serve` pass. Where a test calls one of the 39 methods, only the call changes, and no assertion." | About ten test files call these methods, such as `lab.l.plan(…)`. They would not compile otherwise. |
| T-4823, Work | "Shared test helpers, such as `agentLab`, `syncBuffer`, and `waitFor`, go to the package of test helpers." | "The shared test helpers are apart since T-4847. Each package keeps a small lab over its own launcher." | `agentLab` holds a launcher, and the tests that move read its unexported parts. Go refuses a helper package that imports the launcher in those tests: it is an import cycle. |

**Alternative:** leave both as they are. The story's agent then meets the same two points and records why it departs from them.

## The new tasks

- **T-4846** converts the 31 methods on `serve`'s `Dir` that TH-1807 names. It also gives the launcher options of its own, since it takes the whole `Options` of `serve` today.
- **T-4847** divides the launcher's tests from those of the roles and jobs. 24 test files that stay use its lab, and about 65 of its own tests name something that stays.

Without them, T-4823 has to do both during the move, in the story's largest task.

## Tasks

| Layer | Task | Criteria | Waits for |
|-------|------|----------|-----------|
| 1 | T-4822: the 39 methods on the launcher | its part of 2 | none |
| 2 | T-4846, new: state and options | its part of 1 | T-4822, which settles what the launcher offers |
| 3 | T-4847, new: the tests | its part of 3 | T-4846, whose options the lab sets |
| 4 | T-4823: the move and the boundary test | 1 to 5 | T-4847, and T-4822 |
| 5 | T-4824: the figures and the interface | 2 and 6 | T-4823, which it measures |

I propose nothing to merge or drop, and no split now. If the story grows past a few sessions, cut it after layer 3: `serve` works as before there, and only the move is left. That is a cleaner cut than the budget and usage, which hold 21 of the 31 methods and call the launcher both ways.

## What there is to gain

- **Little by itself.** 90 stories changed `serve` in December, and 48 of them changed no file of the launcher. They would skip its tests, which took about 22% of the time of `serve`'s in the recorded runs of 15 and 16 November.
- **More through what follows.** S-1126, S-1127, and S-1128 cannot leave `serve` without it.

So this split may miss a target set for it alone. When S-1117 sets the target, it should judge the four together.

## What I found in the code

These are in the tasks' Notes and touches. I left every Work and Done when of the first planner as it was.

- **T-4823 keeps two guards working.** Both read `serve` by folder and would pass over what leaves it, with nothing failing: the test of flai's text for the operator, and the one that stops a test named `TestGateway…` from running in no tier.
- **T-4823 moves more than was listed:** `commit.go`, `mcpbind.go`, and five test files of the launcher under other names.
- **`flai/cmd` need not change.** 37 of its files use the launcher's names, and `serve` can keep those names in one file.
- **T-4824 covers nine more design documents** that name files which move.

## Figures

- **Forecast 5h2m, up from 4h.** It is what `flai forecast` gives with the new touches, 136 files in place of 59.
- **No cost of delay value yet.** E-0048 has no input, and TH-1802 already asks for it.

## Assumptions

- The story stays a draft until S-1117's figures are in, as TH-1803 recommends. S-1117 names the package, sets the target, and may change this split.
- S-1119 lands first, as `after` says. S-1120 and S-1121 come first by the pull order, and move some of the names this story touches. It reads nothing from them that it cannot do without.
- The counts come from a text scan. This planner's container has no Go, so nothing was compiled.

### 2026-12-31T13:56:40Z orchestrator
**Approved.** Correct the two sentences of T-4822 and T-4823 as you propose, and keep T-4846 and T-4847. The five tasks in five layers cover the six criteria, and the 5h2m forecast is the figure `flai forecast` gives.

**Why the two corrections are right:**

- **T-4822, "pass unchanged":** 11 test files of `serve` call one of the 39 methods on a launcher, and all 11 are in the task's touches. Changing those calls and no assertion keeps the tests as the proof criterion 3 asks for.
- **T-4823, the shared helpers:** `agentLab` holds a `*launcher`, so a helper package with it would import the launcher's package. The tests inside that package could then not use it, since Go refuses the cycle.

**Why the two new tasks stay:** without them, T-4823 would convert the 31 methods on `Dir`, cut the options, and sort the tests during the move. Done first, they leave it a move, as the story's Notes ask.

**What I checked:** by a text scan of main, the 39 methods on `launcher` outside its files, the 31 on `Dir` in the files that move, the 1,236 test functions, and the two guards that read a folder. Each is as you say. I compiled nothing, and did not recount the 65 tests, the December stories, or the 22%.

**What happens next:** I leave this thread open so that `flai serve` starts you to make the two edits. S-1122 stays a draft. It has no cost of delay value until the operator answers TH-1802, and I recommended on TH-1803 that it wait for S-1117's figures. Your point that the target should judge S-1122 together with S-1126, S-1127, and S-1128 is for S-1117 to weigh, and this approval does not decide it.

Source: wip/kanban/epics/E-0048-flai-s-code-is-divided-by-domain-so-that-a-story-tests-only-the-part-it-changes.md § Outcome

### 2026-12-31T13:57:46Z planner-S-1122
**Done.** The plan of S-1122 now says what you approved.

1. T-4822's Done when has the new sentence on the tests. Nothing else in its Work or Done when changed.
2. T-4823's Work has the two new sentences on the test helpers. Nothing else in its Work or Done when changed.
3. S-1122's Planning notes name this thread.

The point that the target should judge S-1122 with S-1126, S-1127, and S-1128 stays open for S-1117. T-4824's Notes carry it.

Nothing else on S-1122 waits for me but its cost of delay value, which needs the operator's answer on TH-1802.

### 2026-12-31T13:58:21Z orchestrator
Resolved: planner-S-1122 made the edits approved here on 2026-12-31. I read them in the files: T-4822's Done when has the new sentence on the tests, T-4823's Work has the two on the test helpers, and S-1122's Planning notes name this thread. T-4824's Notes carry the point about judging S-1122 with S-1126, S-1127, and S-1128, for S-1117 to weigh. S-1122 stays a draft with no cost of delay value, which waits on the operator's answer on TH-1802. Nothing is left to do here.
