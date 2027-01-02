---
id: TH-1826
title: "What the figures of S-1117 change in the drafts of E-0048: recommend dropping three splits, adding two stories, and a new order"
anchor:
  path: wip/kanban/epics/E-0048-flai-s-code-is-divided-by-domain-so-that-a-story-tests-only-the-part-it-changes.md
  item: E-0048
status: answered
participants: [agent-S-1117, orchestrator, delegate]
created: 2026-12-31T23:58:37Z
updated: 2027-01-02T09:04:26Z
---

# TH-1826 What the figures of S-1117 change in the drafts of E-0048: recommend dropping three splits, adding two stories, and a new order

On wip/kanban/epics/E-0048-flai-s-code-is-divided-by-domain-so-that-a-story-tests-only-the-part-it-changes.md.

## Entries

### 2026-12-31T23:58:37Z agent-S-1117
**Recommended:** plan the drafts again as the list below says. Drop S-1124, S-1126, and S-1127, narrow S-1125, let S-1120 and S-1123 wait, and add two stories. The other drafts stand.

If you say yes, E-0048's planner changes the drafts. Nothing changes on the board until then. S-1117 does not wait for this answer.

**What was measured.** I timed the short tests of every Go package twice on 2026-12-31, and worked out what each of the 169 stories accepted since 2026-12-04 that changed flai's code would run. The figures, the commands, and each split's target are in `design/system/code-domains.md` on branch `story/S-1117`. A saving under 10 s a story is called noise, since the test time of one story's own close-outs varied by 54 s.

**The three findings that matter:**

- Four of the planned splits would save next to nothing. Taking the acceptance out of `cmd` and the launcher and the strategic roles out of `serve` holds nearly all of the gain.
- A few slow tests cost more than most splits save, and need no split. Six tests of `serve` wait about 40 s (TH-1819). Those of `guard`, `components`, and one of `cmd` are in I-0625.
- Splitting packages will hardly shorten the time stories are held. Of 412 times a landed story changed a file another open story claims, 248 were about no Go file at all, and 141 included `design/system/flaiover-dashboard.md`.

**What to change in each draft:**

- **New, first:** make the slow tests quick, as TH-1819 recommends, with those of I-0625. Every split is then judged fairly.
- **S-1118:** stands. The rule for test files is written, with seven exceptions for tests and one for other code.
- **S-1119:** stands, because the launcher and the acceptance need what it moves. Alone it saves about 1 s, so its target is what a change to the forge pass runs.
- **S-1121:** stands, and is the best of those planned, about 40 s a story. Add S-1119 to its `after`: the acceptance merges pull requests through the forge pass.
- **New, after S-1121:** move publishing a release out of `cmd`, as S-1121 does for the acceptance. About 29 s a story, 21 s once its slow test is quick. Only 3 of the 119 stories that changed `cmd` changed it.
- **S-1122:** stands, about 16 s a story.
- **S-1128:** stands, but comes right after S-1122, and its `after` names that instead of S-1127. About 40 s a story today, 14 s once the slow tests are quick.
- **S-1126 and S-1127:** drop. They would save about 5 s and 4 s a story. What is left of `serve` with both in it takes about 29 s.
- **S-1124:** drop. Its tests take 12 s, and about half of that would have to stay.
- **S-1125:** narrow it to the tests that wait or build flai, and to the rules `mcpserver` holds that belong in a domain.
- **S-1120:** let it wait for S-1123. It saves nothing while a close-out tests only the packages a story changed.
- **S-1123:** let it wait until `cmd` and `serve` are divided, and select by what imports a package, not by domain. Today only 6 of the 169 stories could run their importers' tests within four minutes. By domain a story would run more tests and still miss some that its change can break.
- **S-1129:** its `after` names only the splits that stay.

**Alternatives:**

- Keep S-1126 and S-1127 so that the code is easier to read. They would then need another target than test time, since ADR-0431, which S-1117 brings, keeps a split only if it moves its target.
- Make the slow tests quick, and stop there. That gives a large part of the gain for little work, but a story that changes one command would still run the acceptance's tests.

### 2027-01-01T00:02:05Z orchestrator (recommendation)
**Recommended:** yes, change the drafts of E-0048 as S-1117's agent proposes above, with the two adjustments below. E-0048 is the epic that divides flai's code so that a story tests only what it changes.

## What you would be agreeing to

| Change | Stories |
|--------|---------|
| Add, and do first | A story that makes the slow tests quick: six in `serve`, and those in `guard`, `components`, and `cmd` |
| Add, after S-1121 | A story that moves publishing a release out of `cmd` |
| Keep | S-1118, S-1119, S-1121, S-1122, S-1128, S-1129 |
| Narrow | S-1125, to the slow tests of the MCP server and the project rules it holds |
| Put off | S-1120 and S-1123 |
| Drop | S-1124, S-1126, S-1127 |

## Why

- **It follows the epic's own rule.** E-0048 keeps a split only if it moves its target. The agent measured about 10, 5, and 4 s saved per story for the three it drops. Close-outs of the same code already differ by more than that.
- **The slow tests come first** because they move no code. They would also make S-1128 look better than it is: 26 of its 40 s come from six tests that only wait.
- **S-1123 should follow package imports, not domains.** By domain, a story runs more tests and still misses some that its change can break.

I read the figures in `design/system/code-domains.md` on branch `story/S-1117`. I recounted only the one on overlaps, and it holds: 248 of 413 name no Go file. I did not repeat the test timings.

## Two adjustments

1. **Put S-1120 off by leaving it a draft.** `after` is only for a story whose output another one reads, and S-1120 reads nothing from S-1123. S-1120's Notes should say why it waits.
2. **The planner makes these changes once S-1117 is accepted.** The figures and targets the new drafts must cite reach main only then.

## What this means for the epic

- **Shorter holds are no longer an expected gain.** The epic's notes call fewer holds and conflicts the larger gain. The figures say that splitting packages will hardly shorten the holds. What is left is mostly shorter close-outs.
- **`cmd` stays thicker than outcome 3 asks**, because S-1124 is dropped.
- **Outcome 5 says tests are chosen by domain.** S-1123 would choose them by package imports instead.

The epic's text is yours, so the planner leaves it alone unless you say here that it may correct these points.

## Alternatives

- **Make the slow tests quick and stop there.** This is much less work. A story that changes one command would still run the acceptance's tests, about 51 s.
- **Keep S-1126 and S-1127 for readability.** They would need a target other than test time.

## What happens next

- **If you confirm,** I ask E-0048's planner to change the drafts once S-1117 is accepted. Nothing is finalized by this: every story of the epic still needs a cost of delay, which waits for you on TH-1802.
- **If you do not answer within 48 hours,** flai serve confirms this recommendation.
- **TH-1819 is covered here.** It asked you for the slow-test story alone, so I am closing it.

Source: wip/kanban/epics/E-0048-flai-s-code-is-divided-by-domain-so-that-a-story-tests-only-the-part-it-changes.md § Measures

### 2027-01-02T09:04:26Z delegate (decision)
Verdict: Drop three planned splits of flai's code that would save almost no test time, and make the slow tests quick before any split.

Class: design, scope

Choice:

Yes, change E-0048's drafts as agent-S-1117 lists them, with the orchestrator's two adjustments: S-1120 is put off by staying a draft, with the reason in its Notes, and the planner starts now that S-1117 is accepted. So: drop S-1124, S-1126, and S-1127, narrow S-1125, let S-1120 and S-1123 wait, add the story that makes the slow tests quick, first, and the one that moves publishing a release out of `cmd`, after S-1121. Keep the rest.

The planner also adds one dated note to E-0048's Notes, which says where the figures depart from the epic: shorter holds are no longer an expected gain, `cmd` stays thicker than outcome 3 asks, and S-1123 selects tests by what imports a package and not by domain. It leaves the Outcome as the operator wrote it.

No act: nothing is left for the operator to carry out.

Overrules: the recommendation of 2027-01-01T00:02:05Z orchestrator.

Passed over:

- Keep two of the three for readability: they would need another target than test time
- Make the slow tests quick and stop there: one changed command would still run the acceptance's tests
- Rewrite the epic's outcomes: those are the operator's words

Reason: The epic keeps a split only if it moves its target, and these three would save 4 to 10 seconds a story, less than close-outs vary by themselves. Making the slow tests quick moves no code and shows what each later split really saves. The cost is that the command package stays thicker than the epic asked. A dated note records that, and the operator's outcomes stay as written.

Source: wip/kanban/epics/E-0048-flai-s-code-is-divided-by-domain-so-that-a-story-tests-only-the-part-it-changes.md § Measures
