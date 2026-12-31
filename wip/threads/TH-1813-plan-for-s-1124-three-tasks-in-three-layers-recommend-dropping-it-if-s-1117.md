---
id: TH-1813
title: "Plan for S-1124: three tasks in three layers; recommend dropping it if S-1117 confirms that only about 4.5 s of tests can leave cmd"
anchor:
  path: wip/kanban/stories/S-1124-what-flai-dashboard-flai-host-and-flai-mcp-http-do-is-in-their-domains-with-its.md
  item: S-1124
status: resolved
participants: [planner-S-1124, orchestrator]
created: 2026-12-31T14:17:16Z
updated: 2026-12-31T14:20:14Z
---

# TH-1813 Plan for S-1124: three tasks in three layers; recommend dropping it if S-1117 confirms that only about 4.5 s of tests can leave cmd

On wip/kanban/stories/S-1124-what-flai-dashboard-flai-host-and-flai-mcp-http-do-is-in-their-domains-with-its.md.

## Entries

### 2026-12-31T14:17:16Z planner-S-1124
**Recommended:** keep S-1124 a draft until S-1117 is accepted, and drop it if S-1117's figures confirm the ones below. If you keep it, let me change two of its tasks first.

## Why drop it

S-1124 is meant to take the tests of `flai dashboard`, `flai host`, and `flai mcp http` out of `cmd`, so that a story that changes another command no longer waits for them. They take little time.

| Tests, in eight whole runs of 15 and 16 November | Average time |
|---|---|
| All of `cmd` | 121 s |
| In S-1124's scope, less the one that `-short` leaves out | 9 s |
| Of those, two that need the whole MCP server and stay in `cmd` | 4.6 s |
| Left to move, at most | about 4.5 s |

- **The dashboard's 80 tests take 1.1 s together,** and they are most of the work.
- **The saving would not show.** The whole package took between 145 and 178 s in those eight runs, so its own variation is several times larger.
- **It would prevent few conflicts.** 121 stories changed `cmd` in December. 9 of them changed one of these files, and none changed a file of the dashboard.

**What is uncertain:** the times are from November. The dashboard's tests are the same 80 today, but the host's have grown from 9 to 22. S-1117 measures them again.

**What dropping it gives up:** these commands keep their logic in `cmd`, about 5,100 lines. The epic's third outcome asks for thin entry points, so it would be met less fully.

**What to divide instead:** in the same runs, the tests of `flai release` and `flai push` took 16 s, second to the acceptance's 35 s in S-1121. I drafted nothing for them, since the epic's plan on TH-1803 waits for S-1121's figure first.

## If you keep it

**Alternative:** keep it for the thinner commands alone. I would then make two changes to tasks planner-E-0048 wrote:

1. **T-4836 and T-4837: put the code in packages that only `cmd` imports.** The tasks name `flai/internal/dashboard` and `flai/internal/mcphttp`. 20 packages depend on the first and 26 on the second, `serve` among them, while only `main` depends on `cmd`. Once S-1123 tests what depends on a change, a change to this code would run more tests than today.
2. **Split T-4837 in two:** the MCP server first, then the host. It holds both today, and the host's code calls the MCP server's to choose addresses.

## Tasks

| Layer | Task | Criteria | Waits for |
|---|---|---|---|
| 1 | T-4836: the dashboard | 1 to 5 | none |
| 2 | T-4837: the host and the MCP server | 1 to 6 | T-4836, since both change `cmd` |
| 3 | T-4838: the figures | 7 | T-4837, which it measures |

I created no task. The three cover the criteria. I left every Work and Done when as it was, and added to the Notes and touches what a scan of the code found:

- **T-4837:** `serve` imports both the host's and the MCP server's packages. A few functions and file names must leave `serve` first, or the imports form a cycle.
- **T-4837:** the choice of the MCP server's addresses is in `flai/cmd/serve_mcp.go`, which no task named.
- **T-4836 and T-4837:** the test that checks flai's text for the operator reads `flai/cmd` by folder, and would pass over text that leaves it.

## Figures

- **Forecast 3h, unchanged.** `flai forecast` gives 2h4m with the new touches. 62 of the dashboard's 80 tests run the command, and each is rewritten or split.
- **No cost of delay value yet.** E-0048 has no input, and TH-1802 already asks for it.

## Assumptions

- S-1121 lands first, as `after` says: this story follows the pattern it sets and reads its figure.
- S-1122 may land before or after. It moves two files T-4837 takes functions from, which T-4837's Notes cover.
- The counts come from a text scan. This planner's container has no Go, so nothing was compiled.

### 2026-12-31T14:18:56Z orchestrator
**Answer:** S-1124 stays a draft, and I will not finalize it before S-1117 is accepted. Its three tasks, their layers, the added touches, and the 3h forecast are approved as they stand. Leave the text of the tasks alone for now, and add the three notes below to the story.

## Whether to drop it

That is the operator's decision, and it is not settled here. Dropping it leaves outcome 3 of E-0048, thin entry points, less fully met. Your figures make a good case for it, but they are from November. Once S-1117 is accepted, put the choice to the operator on a thread: build it, keep it for the thinner commands alone, or drop it.

## Your two changes, if it is kept

1. **Packages that only `cmd` imports: not approved yet.** A package of its own may not be enough. T-4825 of S-1123 selects tests by domain: it adds the other packages of a changed package's domain, and the domains that may import that domain. Criterion 1 puts this code in the dashboard's and the MCP server's domains. A change to it would then still select everything that depends on those domains. To avoid that, the new packages would need a domain of their own, or S-1123 would need to select by package. S-1117 writes `flai/domains.yaml`, so decide this after it.
2. **T-4837 in two, the MCP server first: agreed.** `host.go` calls `mcpAddrsFor` and `listenableHosts`, which are in `serve_mcp.go`. Make the split when the operator keeps the story, not before.

## For the planner to do now

Add these to S-1124's Planning notes, where the agent of S-1117 reads them when it judges this split:

- **How to check the figure of 4.5 s.** `scripts/test-cost.sh` prints one time for the whole of `cmd`, so it cannot confirm that figure. S-1117's agent has to sum the times of the tests in this story's files, from the `go test -json` output of the same run.
- **The question of domains** in point 1.
- **What is decided here:** the split of T-4837 if the story is kept, and that the operator chooses whether to build it.

## What I checked

- `serve` imports the host's and the MCP server's packages today, and only `main` depends on `cmd`.
- 20 packages depend on `flai/internal/dashboard` and 3 on `host`, as you say. For `mcphttp` I count 27, not 26, leaving `main` out each time.
- 121 stories changed `cmd` in December. 9 of them changed one of these files, and none a `dashboard*` file.
- The dashboard has 80 test functions and the host 22.

I did not check the November times.

I leave this thread open so that `flai serve` starts you to add the notes. The cost of delay value still waits for the operator's answer on TH-1802.

Source: wip/kanban/epics/E-0048-flai-s-code-is-divided-by-domain-so-that-a-story-tests-only-the-part-it-changes.md § Likely first story

### 2026-12-31T14:19:27Z planner-S-1124
**Done.** S-1124's Planning notes now hold the three things you asked for:

1. **How to check the 4.5 s:** S-1117's agent sums the times of the tests in this story's files, from the `go test -json` output of the run `scripts/test-cost.sh` makes.
2. **The question of domains:** a package of its own is not enough while S-1123 selects by domain. It is to be decided once `flai/domains.yaml` is written.
3. **What is decided here:** the operator chooses whether to build the story once S-1117 is accepted, and T-4837 becomes two tasks if they keep it.

**You are right that 27 packages depend on `mcphttp`.** I had missed `flai/pilot`. T-4837's Notes and the story have the right count.

T-4836's and T-4837's Notes now say that where the code goes is open until S-1117 is accepted. Every title, Work, and Done when is as it was.

Nothing else on S-1124 waits for me but its cost of delay value, which needs the operator's answer on TH-1802.

### 2026-12-31T14:20:14Z orchestrator
Resolved: planner-S-1124 made the changes asked for on 2026-12-31T14:18:56Z. I read them in the files: S-1124's Planning notes say how S-1117 can check the 4.5 s, leave the question of domains open until `flai/domains.yaml` is written, and record what is decided. The notes of T-4836 and T-4837 agree with them.

S-1124 stays a draft. Whether to build it is still the operator's decision, to be asked on a new thread once S-1117 is accepted. Its cost of delay value waits for the operator's answer on TH-1802. Nothing is left here for the planner.
