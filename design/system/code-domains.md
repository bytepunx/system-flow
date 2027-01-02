---
title: The domains of flai's code
updated: 2027-01-02
status: active
topics: [cli, back-end, testing, architecture]
---

# The domains of flai's code

flai is one Go module of 96 packages. This document groups them into domains. It says what each domain is for, what it offers the others, and which way imports go between them. It also holds what a change to flai costs in tests, and where `serve`, `cmd`, and `hostapi` can be divided.

[flai/domains.yaml](../../flai/domains.yaml) says which domain each package is in and which domains each may import. It is the authority, and this document does not repeat it. [ADR-0431](../adrs/0431-flai-s-code-is-divided-into-domains-inside-one-go-module-and-one-binary-imports.md) decides why flai is divided this way and when a split is kept.

## The rule for imports

- Each package is in one domain. A package is a folder, so an external test package such as `check_test` is in the domain of its folder.
- A package may import any package of its own domain, and those of the domains its domain names under `may_import`.
- The domains stand in order. A domain names only domains listed before it, so imports between domains form no cycle.
- `entry-points` is closed to every other domain. No package outside it imports the commands, the MCP server, or a `main`, but for the one exception listed today, a test of `serve` that runs the MCP server.
- An import the rule does not allow is a fault, unless `exceptions` lists it with its reason. Each exception is one package importing one other. It goes when nothing uses it any more.
- A new package goes into the lowest domain that may import what it needs.

A `_test.go` file is judged by the same rule, as part of the package in its folder. A test that reaches up is a dependency like any other: a change to the package above can break it, and a run of the tests that import a changed package, such as `flai test --suite integration-changed`, selects it then. An exception with `tests: true` excuses test files alone, so the package's other files still may not make that import.

A domain is a rule for imports. It is not the unit in which tests are selected. A close-out tests the changed packages alone ([ADR-0411](../adrs/0411-this-repository-s-close-out-runs-no-integration-tier-it-runs-the-short-go-tests-of.md)), and where importers are tested too, they are the packages that import a changed one, not all of the domains that may. [What a change selects by domain](#what-a-change-selects-by-domain) has the figures.

## The domains

They are listed from the bottom up.

### foundation

What every program needs and no project knows of: running a command, writing a file in one step, locking one, logging, timing, reading a cron line, and searching text. It also holds the shape of a button flai puts beside its words, the paths flai protects, and the helper that makes a scratch repository for tests.

It offers small functions and the interfaces that tests replace, first of all the runner of commands in `execx`. It knows no work item, no thread, and no manifest.

### project

What a system-flow project's files say: the manifest, the host's configuration, the board and its rules, work items, role files, formulas, conventions, topics, components, and the template a project was rendered from. It also reads and writes what a work item's front matter carries, such as token usage and a verify record.

It offers the project as types: `workitem.Repo` with its items, `manifest.Manifest`, `workflow.Workflow`. It offers the checked reads and writes of those files, and the markdown lint. It asks git and the network nothing.

### distribution

What flai ships and how it gets onto a host: the version a release has and the changelog that goes with it, publishing a release, checking a signature, replacing the binary, finding the dashboard's image, and keeping `flai host` running.

It offers the evaluation of a release, the resolved and verified digest of an image, and the client of `flai host`.

### threads

What agents and the operator say to each other: threads with the designer, and conversations between stories.

It offers opening, replying to, resolving, and listing them, and says whom each one awaits. It does not decide what an answer means for a story.

### branches

A story's branch and worktree in git: opening them, committing, rebasing, and saying what conflicts. It also reads the job files a close-out leaves, since a sync must not run beside one.

It offers the operations on a branch and the refusals they give. It is the only domain that rebases a story.

### agents

How an agent is run and what it may do: the harness's command and container, the image, the MCP connection, the guard that judges each tool call, and the assistant's conversations.

It offers the command of a run for a role and a story, the image it needs, and the guard's decision. It does not decide when an agent starts.

### documents

What a project knows about itself in documents: ADRs in their index, issues, digest entries, experiments, analyses, the design system, and the pack an agent is primed with.

It offers reading and writing each kind of document, and the pack for a story or a role.

### check

Whether a project's files are right, and the writes that must leave them right: `flai check`, a new item or ADR, an edit of an item or a document, and an upgrade to a newer template.

It offers one result type with its findings, scoped to a story or not, and writes that are undone when a check refuses them.

### delivery

The way of a story from its start to main: starting it, closing its tasks, its inbox, verifying it, its namespace in kluster, the preview of an acceptance, the merge queue, sending it back, and the pull request on the forge.

It offers each step as a function that takes a repository and answers what was done or why not. It runs no loop and starts no agent. That is why it may not import `agents`.

### measures

What a project's history says: throughput, times, rework, cost, forecasts, and the pull order.

It offers the figures that [metrics.md](metrics.md) defines, as data. It writes nothing.

### hostapi

What the dashboard can ask of the host, and the connection it asks over.

It offers the methods with their parameters, answers, and errors, the names of the host actions, and the channel's client. A write that needs a process of `flai serve` goes through an interface the caller fills in.

### serve

The process on the host that keeps projects moving: it watches them, starts agents and roles, runs jobs, lands stories, and answers the dashboard.

It offers the start of that process, its state on disk, and the requests a command leaves for it.

### entry-points

The programs: `flai` with its commands, `pilot`, the release server, and the MCP server, which is an entry point for agents as the commands are for people. The tests that drive the built programs are here too.

An entry point reads its input, calls a domain, and prints or returns the answer. It offers nothing to another domain. `flai/internal/pilot`, the code the `pilot` program runs, is in `agents`, because the harness tests hold it against what the harness asks of it.

## What a change costs today

The figures are of 2026-12-31, before any split, unless a date says otherwise. S-1240 then made the slow tests quick, and [Since the slow tests are quick](#since-the-slow-tests-are-quick) has the times of 2027-01-02. A test time is the mean of two runs of the whole module's `-short` tests with the settings of a close-out's `go-test` tier, one package at a time on two threads. The host was busy with other work, as it is when a close-out runs. The two runs took 528 and 571 s in all. They differed by 1 s for `serve` and 1 s for `cmd`, and by 32 s for `guard`, whose tests use the processor most.

Close-outs vary more. The seven that S-1096 ran of the same packages on 2026-12-31 took from 337 to 391 s in their `go-test` tier. A mean saving under 10 s a story cannot be seen in that, so this document calls it noise.

### Measures before any split

| Measure | Figure | Window | Command |
|---------|--------|--------|---------|
| Close-out, every story | p50 439 s, p85 1159 s | week of 2026-12-28 | 1 |
| Close-out, stories that change Go code | p50 305 s, p85 492 s, over 76 close-outs of 23 stories | from 2026-12-30T07:00Z to 2026-12-31T23:33Z | 2 |
| The `go-test` tier in those close-outs | p50 235 s, p85 374 s; 37 of the 76 over four minutes | the same | 2 |
| Packages a change to `serve` causes to be tested | 1 in a close-out, 121 s; 5 with those that import it, 295 s | 2026-12-31 | 3 |
| Packages the median story causes to be tested | 3 in a close-out, 164 s; 47 with those that import them, 490 s | the 170 stories accepted from 2026-12-04 to 2026-12-31 that changed a package under `flai/` | 4 |
| Time ready stories were held on overlapping touches | 165 h | week of 2026-12-28 | 5 |
| Stories sent back on a conflict, and on a failed suite in the lane | 2 and 8 | week of 2026-12-28 | 6 |

The close-out's own tests changed late on 2026-12-29, when [ADR-0411](../adrs/0411-this-repository-s-close-out-runs-no-integration-tier-it-runs-the-short-go-tests-of.md) took the integration tier out of it. The first row's week holds days on both sides of that, and the next two hold only days after it.

The week of 2026-12-28 is measured to 23:45Z on the 31st, and its figures grow until it ends. The commands run in the main checkout, but 3 and 4, which run in any checkout:

```bash
# 1
flai stats --json | jq '.closeouts.weeks[] | select(.start == "2026-12-28")'
# 2: each line is a story, a commit, and the seconds of the tier and of the close-out
jq -r 'select(.passed and .ran_at > "2026-12-30T07:00:00Z" and .ran_at < "2026-12-31T23:33:00Z") | . as $r | .steps[]
  | select(.name == "go-test" and .state == "passed" and (.command | length) > 0)
  | [$r.story, $r.commit, .duration_ms / 1000, $r.duration_ms / 1000] | @tsv' \
  .flai-cache/verify/S-*/*.json | sort -u
# 3
scripts/test-cost.sh --save times.tsv
# 4
scripts/test-cost.sh --from times.tsv --stories 2026-12-04 --until 2027-01-01
# 5
flai stats --json | jq '.claims.weeks[] | select(.start == "2026-12-28") | .held_seconds.overlap / 3600'
# 6
flai stats --json | jq '.rework.weeks[] | select(.start == "2026-12-28") | .sent_back'
```

### What the packages cost

The first times are of 2026-12-31, as are the last three columns. Those of 2027-01-02 are after S-1240: the mean of two runs for the first four packages, and one run for the others.

| Package | Tests alone, 2026-12-31, s | Tests alone, 2027-01-02, s | Packages that import it | With them, s | Stories that changed it |
|---------|----------------------------|----------------------------|-------------------------|--------------|-------------------------|
| `flai/cmd` | 142 | 154 | 1 | 142 | 120 |
| `flai/internal/serve` | 121 | 93 | 4 | 295 | 90 |
| `flai/internal/guard` | 100 | 9 | 46 | 490 | 28 |
| `flai/internal/components` | 36 | 6 | 47 | 526 | 0 |
| `flai/internal/mcpserver` | 32 | 33 | 4 | 295 | 32 |
| `flai/internal/check` | 20 | 22 | 46 | 490 | 17 |
| `flai/internal/verify` | 18 | 18 | 46 | 490 | 19 |
| `flai/internal/hostapi` | 16 | 14 | 46 | 490 | 61 |
| `flai/internal/channel` | 6 | 7 | 48 | 496 | 1 |
| `flai/internal/release` | 5 | 6 | 46 | 490 | 1 |

On 2026-12-31 the other 80 packages took 53 s together. The importers are counted as `flai test --suite integration-changed` counts them: directly or through others, and through test files too.

Three things follow:

- **Every importer count ends in `cmd` and `mcpserver`.** With importers, the median story runs 490 of the module's 549 s. Of the 170 stories, 6 would run them within four minutes. No split of `serve` or `hostapi` changes that while `cmd` takes 142 s.
- **Some of the time was waiting, or the same work done again.** Six tests of `serve` waited about 40 s for processes that never answer. One test of `cmd` held a lock for 10 s. Four tests of `components` took 31 s, 20 of them for three ports that are taken. `guard` took 100 s, in 240 tests that judge command lines. Making these quick saves more than most splits, and moves no code. S-1240 has done it.
- **Holds and conflicts are mostly not about packages.** From 2026-12-04 to 2026-12-31 flai noted 412 times that a landed story changed a path another open story claims (`.flai-cache/overlaps.jsonl`). 248 of them name no Go file, and 141 name `flaiover-dashboard.md`. Stories claim files, and a file that moves to another package is still one file: of 202 stories created in December that touch `flai/`, 11 claimed the whole folder of `serve`, `cmd`, or `hostapi`. So a split of a package is not expected to shorten the holds.

### Since the slow tests are quick

S-1240 made the slow tests quick and moved no code between packages. These figures are of 2027-01-02. The times after are the mean of two runs, which differed by 2 s at most for each package. The times before are of the tests at commit 5fb0200c8, on the same host and the same day. For the first three they are one run each, right after. For `guard` they are the mean of two runs that took turns with the new tests, which took 10 s there.

| Package | Before, s | After, s | What S-1240 changed |
|---------|-----------|----------|---------------------|
| `flai/cmd` | 182 | 154 | The test of a lock that stays held adds up the waits and does not spend them: 10 s became 1 s |
| `flai/internal/serve` | 133 | 93 | The cleanup of six tests waits only for agents that run: 40 s became under 1 s |
| `flai/internal/components` | 25 | 6 | Four tests shorten the probe of a port, or end the deadline once they have seen what they wait for: 21 s became about 2 s |
| `flai/internal/guard` | 176 | 9 | The guard parses flai's baseline role files once, and not for each call it judges |

- **`cmd` is hardly quicker.** S-1240 saved it 9 s, the time of one test. The other 19 s between the two figures are not its doing: they hold the spread of the runs, and S-1145, which landed between the two trees and changed `root.go` and its tests. It takes longer than the 142 s of 2026-12-31. S-1137, S-1140, and S-1143 have added code and tests to it since.
- **The whole module takes 429 s,** against 549 s. The median of the same 170 stories runs 171 s with the changed packages alone, against 164 s, since `cmd` takes longer. At p85 it is 271 s, against 298 s. With every importer the median is 399 s, against 490 s.
- **Judge a split in one session.** Runs of `cmd` on one day differed by as much as some targets ask for. So a split's story times its package before and after on one host, one after the other, and adds up the time of the test files that move.
- **Keep the scratch folder in memory.** The tests make their repositories under `TMPDIR`. With `/tmp` in memory the tests of `hostapi` took 14 s, and with a folder on the disk 73 s.

The commands, from the repository root:

```bash
# The table of the packages, and the times after, first run
scripts/test-cost.sh --save times.tsv
# The times after, second run, of the four packages alone
(cd flai && ../scripts/no-git-identity.sh env GOMAXPROCS=2 go test -json -p 1 -short -count=1 -timeout 20m -skip '^TestGateway' \
  ./cmd ./internal/serve ./internal/components ./internal/guard)
# The stories
scripts/test-cost.sh --from times.tsv --stories 2026-12-04 --until 2027-01-01
# The times before, for each package: its test binary, built at 5fb0200c8, run in its folder
(cd flai && go test -c -o /tmp/before.test ./cmd)
(cd flai/cmd && ../../scripts/no-git-identity.sh env GOMAXPROCS=2 /tmp/before.test -test.short -test.count=1 -test.skip '^TestGateway')
```

### What a change selects by domain

The same 170 stories, by four rules:

| Rule | Packages, p50 | Seconds, p50 | Seconds, p85 |
|------|---------------|--------------|--------------|
| The changed packages, as a close-out does | 3 | 164 | 298 |
| And every package that imports them | 47 | 490 | 494 |
| The domains of the changed packages | 19 | 277 | 403 |
| And every domain that may import them | 54 | 500 | 548 |

By domain, a story runs the tests of packages its change cannot reach. The changed domains alone cost the median story 113 s more than the changed packages, and still leave out what imports them. A selection should therefore follow the imports of packages, and use the domains only to keep those imports few. Seven of the exceptions in `flai/domains.yaml` are made by tests alone, and they raise the median from 33 packages to 47.

## The seams

A seam is a place where a package can be divided. The saving is reckoned for a close-out, which tests the changed packages alone. A story is spared the tests of a part it does not change. It is measured on the 90 stories that changed `serve` and the 120 that changed `cmd` among those 170, by the files each changed. The mean spreads the saving over all of them. A package made from `serve` stays in the domain `serve`, whose loop imports it. The time of a part is its test files' share of the package's time.

One thing came before every seam: S-1240 made the six tests of `serve` that waited quick, and the one of `cmd`. That saves a story that changes `serve` 40 s and one that changes `cmd` 9 s. If a split had come first, it would look as if it had saved them. The table is of 2026-12-31, before S-1240.

| Order | Seam | Verdict | Its tests, s | Stories spared them | Mean saving, s |
|-------|------|---------|--------------|---------------------|----------------|
| 1 | Base package and forge pass | stands, for the others | 1 | 83 of 90 | 1 |
| 2 | Acceptance | stands | 51 | 94 of 120 | 40 |
| 3 | Publishing a release | new | 29 | 117 of 120 | 29 |
| 4 | Launcher | stands | 31 | 48 of 90 | 16 |
| 5 | Strategic roles | stands, earlier | 61 | 59 of 90 | 40 |
| 6 | Host API's contract | waits | none | none | 0 |
| – | Kluster pass | dropped | 7 | 68 of 90 | 5 |
| – | Jobs and merge queue pass | dropped | 6 | 59 of 90 | 4 |
| – | Dashboard, host, and MCP over HTTP commands | dropped | 12 | 106 of 120 | 10 |

Of the strategic roles' 40 s, 26 are the waits of the six tests, and 14 are left without them.

Moves that share a type cost most. The counts below are of names one part's files use from another's, tests left out, and of methods declared on a type of another part, which must become functions first. [Names that cross each seam](#names-that-cross-each-seam) lists them.

### 1. The base package and the forge pass

**Stands, as what the others need.** Alone it saves about a second. The launcher cannot leave `serve` without the base, and the acceptance uses the forge pass, which it can only import once that is out of `serve`.

- **Files:** `forge.go`, `forgemerge.go`, and `forgestatus.go` with their tests go to `flai/internal/serve/forgepass`. The state folder, the journal entry, the refusal, and the small helpers go to `flai/internal/serve/base`. Shared test helpers, such as `runGit`, go to `flai/internal/serve/servetest`.
- **What crosses:** the pass uses 7 names of the rest, `Entry`, `Options`, `openRepo`, and `gitOf` among them. The rest uses 15 of its names, and helpers for words among them belong in the base. No method crosses.
- **Boundary test:** none goes through `serve`'s loop today. `TestFlaiServePushesAStoryInReviewToABareRemote` and `TestAFailedPushOpensOneThreadThatASuccessfulOneResolves` call the pass itself and move with it. The split adds one in `serve`: the loop starts the pass with the options it needs, and a refusal of the pass reaches the journal.
- **Target:** a change to the forge pass runs under 5 s of tests in a close-out, against the 93 s of `serve` on 2027-01-02.

### 2. The acceptance

**Stands, and is the best of those planned.** `flai/internal/accept`, in `delivery`.

- **Files:** `accept.go` and the nine `accept_*.go` files of `cmd`, with the behaviour that their 36 test files check.
- **What crosses:** it uses 34 names of the rest of `cmd`, and the rest uses 15 of its names. 61 methods are declared on `app` and need a value of the package's own. From above `delivery` it takes the forge's merge and the stopped rebase from `serve`, the orchestrator's enqueue from `mcpserver`, and three action names from `hostapi`. The first is passed in as a function, and the others move below it. The role's name it takes from `guard` is in `conventions` already.
- **Shared test helpers:** the repository labs of `cmd_test.go` and `workitems_test.go`.
- **Boundary test:** three that run the command, and stay in `cmd`, cover it today. `TestAcceptRefusesABranchCarryingConflictMarkers` has a refusal, `TestAnAcceptanceByHandSendsBackAStoryWhoseRebaseItCannotSettle` a send-back, and `TestAcceptEndToEnd` a landed story. The split adds the exit code and the words to each that lacks them.
- **Target:** the short tests of `cmd` take at least 41 s less. That is four fifths of the acceptance's share on 2026-12-31, since the tests of flags, words, and exit codes stay. Its share on 2027-01-02 is 61 s.

### 3. Publishing a release

**New:** it was not in the first plan of the division. `flai/internal/releaserun`, in `delivery`.

- **Files:** `release.go`, `release_publish_suites.go`, and `push.go` of `cmd`, 1,214 lines, with their nine test files.
- **What crosses:** 15 names in, 2 out: the constructors of the two commands. 21 methods on `app` become functions. Two names of `hostapi` and two of `guard` have to move below `delivery`, or be passed in.
- **Boundary test:** two that run the command, and stay in `cmd`, cover it today: `TestPushPendingOverADivergedRemoteCarriesTheButtonThatTakesItsCommits` and `TestReleasePendingFailsWhenTheIndexLockStaysHeld`.
- **Why:** 3 of the 120 stories that changed `cmd` changed these files, and the other 117 ran their tests. 10 of the 29 seconds were one test that waited on a lock, which S-1240 made quick. On 2027-01-02 its tests take 23 s, and the mean saving is 22 s, still over the noise.
- **Target:** the short tests of `cmd` take at least 18 s less than the 154 s of 2027-01-02. That is four fifths of the 23 s. The target set on 2026-12-31 was 23 s, four fifths of 29.

### 4. The launcher

**Stands.** `flai/internal/serve/launch`: starting, watching, restarting, and stopping an agent, its container, its budget, and its usage.

- **Files:** 25 files, 11,200 lines, among them `agents*.go`, `budget*.go`, `claudecheck.go`, `container.go`, `usage.go`, `start.go`, and `stop.go`, with 29 test files.
- **What crosses:** it uses 67 names of the rest, 38 of them what the base takes. The rest uses 108 of its names, 74 of them in the strategic roles. 35 methods on the launcher are declared outside its files, 30 of them in the roles, and 31 methods on `serve`'s `Dir` inside them.
- **Shared test helpers:** the agent lab of `agents_test.go`.
- **Boundary test:** `TestServeTellsTheDashboardWhenAStorysAgentStartsAndEnds` runs `serve`'s loop and stays there. It covers the start and the end of a run. The split adds one for the budget: a hold holds a role's start and a story's.
- **Target:** a change to another part of `serve` runs at least 25 s less.

### 5. The strategic roles

**Changes: it comes before the kluster pass and the jobs, and is measured from the times after S-1240.** `flai/internal/serve/roleruns`.

- **Files:** 24 files, 9,900 lines: `orchestrate*.go`, `plan*.go`, `replan.go`, `curate*.go`, `analy*.go`, `assistant*.go`, `merger.go`, `role*.go`, and those that hold or confirm a role's start, with 28 test files.
- **What crosses:** it uses 121 names of the rest, 74 of the launcher and 32 of what stays. Of the jobs it uses 12, and `serve` passes those in. The rest uses 62 of its names. 30 methods on the launcher, 8 on `Dir`, and 11 on the upgrade become functions.
- **Shared test helpers:** the agent lab, and the lab of the loop.
- **Boundary test:** `TestServeStartsADefinedRoleOnAnEventAndOnASchedule` runs the loop and stays in `serve`. The split adds one for a refused start, which opens its thread through the loop. The tests of that thread today call the roles themselves.
- **Why the order changes:** its tests were the largest part of `serve`'s on 2026-12-31, 61 s of 121. About 40 of those were the waits of six tests, which S-1240 ended without a split. On 2027-01-02 its tests take 24 s of 93, still more than the kluster pass and the jobs have together.
- **Target:** a change to another part of `serve` runs at least 19 s less than the 93 s of 2027-01-02. That is four fifths of the 24 s. Before it was measured, the target was 17 s, four fifths of the 21 s reckoned from the figures of 2026-12-31.

### 6. The host API's contract

**Changes: it waits for a close-out that tests importers.** `flai/internal/hostapi/contract`, in `hostapi`.

- **Files:** the types and names `serve` uses, from `hostapi.go`, `images.go`, `components.go`, and `kluster.go`. The handlers stay.
- **What crosses:** `serve` uses 40 names of `hostapi`. All but `MethodsFor`, `ImportMethods`, and `WritesRunning` are types, constants, or errors. The names of the host actions are better placed in `config`, which holds the setting they are keys of. Then `delivery` may use them too, and `check` loses an exception.
- **Boundary test:** `TestTheDashboardAsksForExactlyWhatFlaiOffers` holds the methods against the dashboard, and stays. None serves the real handlers through `serve` from outside it. The split adds one in `cmd`, with a read and a write.
- **Why it waits:** the handlers' own tests take 14 s, and a close-out runs no importer's. So it saves nothing there today. With importers, a change to a handler would no longer run `serve`'s 93 s.
- **Target:** `flai test --suite integration-changed` selects 3 packages that import a changed handler, against 46 on 2026-12-31 and 52 on 2027-01-02. Nearly all of them come through one test of `check`.

### Dropped: the kluster pass, and the jobs with the merge queue pass

Their tests take 7 s and 6 s. Each saving is noise. What is left of `serve` after the launcher and the roles have gone is 29 s with both of them in it, which is short enough to run for any change. They hold 4,100 and 8,500 lines, so there is a case for them for the reader's sake alone. The rule of this division is that a split moves its measure, and these would not.

### Dropped: the dashboard, host, and MCP over HTTP commands

Their tests take 12 s, and 5 s of that is MCP over HTTP, which drives the whole server and would stay. The tests of the dashboard and the host take 6 s together. 14 of the 120 stories that changed `cmd` changed these files.

### Narrowed: the MCP server's tests

`mcpserver` takes 32 s. The tests that hold a wait take about 40% of its test time and three that build flai 9%. Putting those on the tests' clock is worth doing. Moving the tests of a domain's behaviour is not, for the test time: they are short. The rules `mcpserver` holds itself, some of them a second time, are a reason of their own, since an entry point holds no rule of the project. That part has to be judged by the rules it moves and not by time.

### Changed: which tests a close-out selects

Selecting the packages that import a changed one within four minutes would leave some out for 164 of the 170 stories. For 71 of them the changed packages alone already take longer. It is worth building once `cmd` and `serve` have been divided, and it should select by the imports of packages and not by domain.

## Figures of each split

A split writes its figure here when it lands, from the command its measure had before. The figures before are of 2027-01-02, after S-1240, from `scripts/test-cost.sh`. What each was on 2026-12-31 stands in brackets.

| Split | Measure | Before | Target | After |
|-------|---------|--------|--------|-------|
| Base package and forge pass | Test time of a change to the forge pass in a close-out | 93 s (121 s) | under 5 s | not split yet |
| Acceptance | Short tests of `cmd` | 154 s (142 s) | 41 s less | not split yet |
| Publishing a release | Short tests of `cmd` | 154 s (142 s) | 18 s less | not split yet |
| Launcher | Short tests of what is left of `serve` | 93 s (121 s) | 25 s less | not split yet |
| Strategic roles | Short tests of what is left of `serve` | 93 s (121 s) | 19 s less | not split yet |
| Host API's contract | Packages that import a changed handler, as `integration-changed` counts them | 52 (46) | 3 | not split yet |

## Names that cross each seam

The names are those of 2026-12-31, read from the source with its types. Tests are left out. A name two parts use is listed for each.

### The forge pass

- It uses of the kluster pass (1): `carriedActions`.
- It uses of what stays (5): `Entry`, `Options`, `exists`, `gitOf`, `openRepo`.
- It uses of the strategic roles (1): `withActions`.
- Used by the jobs (4): `codeSpan`, `forgeAuthor`, `mainCheckout`, `short`.
- Used by the kluster pass (4): `forgeAuthor`, `mainCheckout`, `sendBackBy`, `short`.
- Used by the launcher (7): `OpenSendBack`, `codeSpan`, `forgeAuthor`, `mainCheckout`, `openThread`, `sendBackReason`, `short`.
- Used by what stays (6): `ForgeToken`, `NewForge`, `forgePass.start`, `mergePass.start`, `newForgePass`, `newMergePass`.
- Used by the strategic roles (2): `codeSpan`, `link`.

### The acceptance

- It uses of the dashboard and host commands (1): `short`.
- It uses of what stays (33): `app.author`, `app.branchExists`, `app.hostActionOn`, `app.inGitWorkTree`, `app.loadConfig`, `app.logger`, `app.mainBranch`, `app.mergeStoryBranch`, `app.mergerCanRun`, `app.now`, `app.orchestratorInRoleContainer`, `app.printJSON`, `app.project`, `app.queueBatches`, `app.refreshIndex`, `app.serveForgeToken`, `app.serveOptions`, `app.servingWait`, `app`, `errorActions`, `exitDocRefused`, `exitError`, `gitSaid`, `mainRootOf`, `newForge`, `nonNil`, `orDefault`, `plural`, `relPath`, `shortCommit`, `storyBranch`, `syncStopped`, `withActions`.
- Used by publishing a release (1): `firstLine`.
- Used by what stays (15): `acceptOptions`, `addAcceptFlags`, `among`, `app.acceptItem`, `app.acceptRefusal`, `app.printAccept`, `app.readEvidence`, `app.refuseUnfixedBranch`, `app.resolveRefused`, `app.warnSkipped`, `approvalMove`, `closingLines`, `firstLine`, `newAcceptCmd`, `openConversations`.
- Methods in its files on a type of another part (61): `app.acceptItem`, `app.acceptRefusal`, `app.acceptRefused`, `app.acceptStep`, `app.acceptThroughRemote`, `app.acceptance`, `app.answerRelease`, `app.approveAccepted`, `app.catchUpMain`, `app.changedSince`, `app.checkUnfixed`, `app.closeAccepted`, `app.commitAcceptance`, `app.commitSharedBeforeMerge`, `app.enqueueAccepted`, `app.enqueuedEvidence`, `app.escalateRepeat`, `app.fetchMain`, `app.finishCommit`, `app.fixPaths`, `app.fixUncommitted`, `app.followAccepted`, `app.forgeActionOn`, `app.handAcceptStop`, `app.headOf`, `app.installAccepted`, `app.klusterGateOn`, `app.leaveQueue`, `app.leaveUnfixed`, `app.logAcceptConflict`, `app.mergeRemote`, `app.openSentBack`, `app.previewedToLint`, `app.printAccept`, `app.readEvidence`, `app.readResolveVerify`, `app.rebaseUnpublished`, `app.refuseRemaining`, `app.refuseUnfixed`, `app.refuseUnfixedBranch`, `app.refuseUnfixedUncommitted`, `app.releaseDue`, `app.remotePreflight`, `app.remoteRoute`, `app.removeStoryCheckout`, `app.resolveAccept`, `app.resolveAccepted`, `app.resolveFlagsRefused`, `app.resolveRefused`, `app.returnLaneStop`, `app.sendBackStop`, `app.sendBackUnsettled`, `app.storyAgentCanRun`, `app.tellAccepted`, `app.tellOverlaps`, `app.touchedByStory`, `app.uncommittedToLint`, `app.unfixedLeavable`, `app.unpublishedOutsideWip`, `app.warnSkipped`, `app.writeGeneratedAgain`.

### Publishing a release

- It uses of the acceptance (1): `firstLine`.
- It uses of the dashboard and host commands (1): `short`.
- It uses of what stays (13): `app.hostActionOn`, `app.loadConfig`, `app.logger`, `app.now`, `app.printJSON`, `app.project`, `app.publishTemplate`, `app`, `errorActions`, `exitError`, `mainRootOf`, `tagsNote`, `withActions`.
- Used by what stays (2): `newPushCmd`, `newReleaseCmd`.
- Methods in its files on a type of another part (21): `app.applyAndTagPending`, `app.computeApplyAndTagPending`, `app.evaluateRelease`, `app.nothingPending`, `app.planPending`, `app.planRelease`, `app.planReleaseAt`, `app.previewPublishSuites`, `app.printEvaluation`, `app.printPendingPlan`, `app.printPlan`, `app.printPublishSuitesPreview`, `app.printSuiteResult`, `app.publishPending`, `app.remoteMovedUnderPush`, `app.remoteTagsInStep`, `app.reportRaise`, `app.runPublishSuites`, `app.servedPublishHeld`, `app.suiteFailed`, `app.templatesMoved`.

### The launcher

- It uses of the forge pass (7): `OpenSendBack`, `codeSpan`, `forgeAuthor`, `mainCheckout`, `openThread`, `sendBackReason`, `short`.
- It uses of the jobs (3): `isRebaseStopped`, `isUncontinued`, `openRebaseStoppedOn`.
- It uses of the kluster pass (5): `ChecksConfig`, `klusterKept`, `klusterTriedNamespaces`, `launcher.noteChecksThread`, `readKlusterTried`.
- It uses of what stays (38): `BudgetHref`, `BudgetNotice`, `Dir.Projects`, `Dir.write`, `Dir`, `Entry`, `Options`, `SendBudget`, `activeRoom`, `awaitsOperator`, `begunBy`, `dockerOf`, `gitOf`, `heldStart`, `imageJob.Done`, `imageJob.ID`, `imageJob.Log`, `imageJobRunner.request`, `imageJobRunner`, `imageJob`, `imageNeed`, `isAccepted`, `isActive`, `isClosed`, `isPullable`, `isQueued`, `isUnderway`, `isWaitingBeforeLane`, `isWaiting`, `launcher.open`, `lockFile`, `openRepo`, `pullQueue`, `pullTransition`, `refused`, `remindersPlace`, `restartWhy`, `startNow`.
- It uses of the strategic roles (14): `ConfirmTrigger`, `assistantName`, `hostActionOff`, `launcher.analyzeEnded`, `launcher.curateEnded`, `launcher.noteReadyEmpty`, `launcher.noteRefusedThread`, `launcher.noteStarved`, `launcher.orchestrateEnded`, `launcher.planEnded`, `launcher.roleEnded`, `readyEmptyAuthor`, `readyNotHeldOnAfter`, `withActions`.
- Used by the jobs (13): `AgentConfig.onContainer`, `AgentConfig.refuseHarness`, `AgentConfig.storyAgent`, `AgentConfig`, `AgentRun.running`, `Detach`, `Dir.AgentStates`, `Started`, `containerImage`, `containerProgram`, `firstLine`, `innerOf`, `runMarks`.
- Used by the kluster pass (15): `AgentConfig.onContainer`, `AgentConfig.storyAgent`, `AgentConfig`, `Alive`, `Detach`, `KillGroup`, `TerminateGroup`, `containerImageJudged`, `containerImage`, `imageJudgement.byHand`, `imageJudgement.why`, `imageWait`, `innerOf`, `launcher`, `openTitled`.
- Used by what stays (47): `AgentConfig.refuseHarness`, `AgentConfig.resolveHarness`, `AgentConfig.storyAgent`, `AgentConfig`, `AgentRun.analyzes`, `AgentRun.assists`, `AgentRun.awaits`, `AgentRun.curates`, `AgentRun.defined`, `AgentRun.imageHeld`, `AgentRun.live`, `AgentRun.mcpHeld`, `AgentRun.orchestrates`, `AgentRun.running`, `AgentRun`, `AgentState.put`, `AgentState`, `Alive`, `Budget`, `Dir.AgentStates`, `Dir.agents`, `Dir.notifyBudget`, `Dir.updateAgent`, `OutcomeAsked`, `StoryID`, `budgetCleared`, `budgetExtended`, `budgetHeldWhy`, `budgetKeyFor`, `budgetSet`, `claudeChecker.considerImage`, `claudeChecker.consider`, `claudeChecker.wait`, `containerProgram`, `errorActs`, `firstLine`, `launcher.budgetHolds`, `launcher.look`, `launcher.start`, `launcher`, `newClaudeChecker`, `newLauncher`, `orStates`, `readyStory`, `restartStates`, `roomFor`, `withTrial`.
- Used by the strategic roles (74): `AgentConfig.commandSet`, `AgentConfig.harnessFor`, `AgentConfig.refuseUnstartable`, `AgentConfig.resolveHarness`, `AgentConfig.startAgent`, `AgentConfig`, `AgentRun.limitEnded`, `AgentRun.live`, `AgentRun.mcpHeld`, `AgentRun.running`, `AgentRun.same`, `AgentRun.startHeld`, `AgentRun.startedSaid`, `AgentRun.stopped`, `AgentRun`, `AgentState.put`, `AgentState`, `Alive`, `Budget`, `Dir.AgentStates`, `Dir.agents`, `Dir.updateAgent`, `KillGroup`, `MCPTokenEnv`, `MCPURLEnv`, `Options.stopGrace`, `OutcomeAsked`, `OutcomeFailed`, `OutcomeStopped`, `OutcomeWorked`, `TerminateGroup`, `agentOff`, `appendAgentEnd`, `appendAgentEvent`, `awaitsAnswer`, `budgetHeldWhy`, `budgetKeyFor`, `cut`, `errorActs`, `failedKey`, `firstLine`, `gone`, `imageWait`, `launcher.await`, `launcher.budgetEnd`, `launcher.budgetHolds`, `launcher.budgetRelease`, `launcher.budgetSpawned`, `launcher.budgetStart`, `launcher.ended`, `launcher.holdFor`, `launcher.keepFailure`, `launcher.notStarted`, `launcher.spawnWith`, `launcher.startOf`, `launcher.stopContainer`, `launcher.told`, `launcher`, `limitAuthor`, `limitWhy`, `logRunEndSaying`, `logRunEnd`, `mcpServerAt`, `newLauncher`, `newSession`, `oneLine`, `openTitled`, `orSomeone`, `outcomeOf`, `readyStory`, `replyRead`, `runBudgetKey`, `runLimit`, `startWait`.
- Methods in its files on a type of another part (32): `Dir.ActivityLogs`, `Dir.AgentLogs`, `Dir.AgentStates`, `Dir.Budgets`, `Dir.ClearBudgets`, `Dir.LoggedStories`, `Dir.Rates`, `Dir.activityLogs`, `Dir.agents`, `Dir.budgetChannel`, `Dir.budgetEnded`, `Dir.budgetFile`, `Dir.budgetHeld`, `Dir.budgetLock`, `Dir.budgetRelease`, `Dir.budgetSpawned`, `Dir.budgetStart`, `Dir.budgetThreadsFile`, `Dir.budgets`, `Dir.claudeChecks`, `Dir.claudeChecksFile`, `Dir.claudePassed`, `Dir.keepLoginThreads`, `Dir.loginClearWhy`, `Dir.loginThreads`, `Dir.noteLoginClear`, `Dir.notifyBudget`, `Dir.notifyBudgetWith`, `Dir.recordClaudeCheck`, `Dir.statesToChange`, `Dir.updateAgent`, `Options.stopGrace`.
- Methods in other files on its types (37): `AgentConfig.adapterType`, `AgentConfig.containerImages`, `launcher.analyze`, `launcher.analyzeEnded`, `launcher.analyzeOn`, `launcher.budgetRefusal`, `launcher.budgetRefused`, `launcher.checksThreadText`, `launcher.curate`, `launcher.curateEnded`, `launcher.hasReminderChannel`, `launcher.heldOnce`, `launcher.keepStarved`, `launcher.merge`, `launcher.noteChecksThread`, `launcher.noteReadyEmpty`, `launcher.noteRefusedThread`, `launcher.noteStarved`, `launcher.open`, `launcher.openChecksThread`, `launcher.orchestrate`, `launcher.orchestrateEnded`, `launcher.plan`, `launcher.planEnded`, `launcher.raiseCurateLimit`, `launcher.resolveChecksThread`, `launcher.role`, `launcher.roleEnded`, `launcher.roleRun`, `launcher.roleRunFor`, `launcher.settleReasons`, `launcher.spawnGatedWith`, `launcher.starve`, `launcher.starvedText`, `launcher.unstartable`, `launcher.unstarve`, `launcher.writeRefusedThread`.

### The strategic roles

- It uses of the forge pass (2): `codeSpan`, `link`.
- It uses of the jobs (12): `acceptEnv`, `autoResolveAsked`, `autoResolveBy`, `closeOutAction`, `jobEnded`, `jobStarted`, `lastLines`, `mergerOut`, `mergerWatch.lookStalled`, `requestWaits`, `resolveMethod`, `writeNewRequest`.
- It uses of the kluster pass (1): `exitCodeOf`.
- It uses of the launcher (74): `AgentConfig.commandSet`, `AgentConfig.harnessFor`, `AgentConfig.refuseUnstartable`, `AgentConfig.resolveHarness`, `AgentConfig.startAgent`, `AgentConfig`, `AgentRun.limitEnded`, `AgentRun.live`, `AgentRun.mcpHeld`, `AgentRun.running`, `AgentRun.same`, `AgentRun.startHeld`, `AgentRun.startedSaid`, `AgentRun.stopped`, `AgentRun`, `AgentState.put`, `AgentState`, `Alive`, `Budget`, `Dir.AgentStates`, `Dir.agents`, `Dir.updateAgent`, `KillGroup`, `MCPTokenEnv`, `MCPURLEnv`, `Options.stopGrace`, `OutcomeAsked`, `OutcomeFailed`, `OutcomeStopped`, `OutcomeWorked`, `TerminateGroup`, `agentOff`, `appendAgentEnd`, `appendAgentEvent`, `awaitsAnswer`, `budgetHeldWhy`, `budgetKeyFor`, `cut`, `errorActs`, `failedKey`, `firstLine`, `gone`, `imageWait`, `launcher.await`, `launcher.budgetEnd`, `launcher.budgetHolds`, `launcher.budgetRelease`, `launcher.budgetSpawned`, `launcher.budgetStart`, `launcher.ended`, `launcher.holdFor`, `launcher.keepFailure`, `launcher.notStarted`, `launcher.spawnWith`, `launcher.startOf`, `launcher.stopContainer`, `launcher.told`, `launcher`, `limitAuthor`, `limitWhy`, `logRunEndSaying`, `logRunEnd`, `mcpServerAt`, `newLauncher`, `newSession`, `oneLine`, `openTitled`, `orSomeone`, `outcomeOf`, `readyStory`, `replyRead`, `runBudgetKey`, `runLimit`, `startWait`.
- It uses of what stays (32): `Dir.ReadStatus`, `Dir.reasonQueue`, `Dir.updateReasonQueue`, `Dir.write`, `Dir`, `Entry`, `Options.flow`, `Options`, `Refused`, `Status`, `activeRoom`, `baselineFlow`, `gitOf`, `imageJob.ID`, `imageJob.Log`, `isAccepted`, `isClosed`, `isPullable`, `isUnderway`, `isWaiting`, `lockFile`, `openRepo`, `publishedTimeout`, `pullQueue`, `refused`, `reminderReader`, `stateName`, `upgradeAuthor`, `upgradeRetry`, `upgrader.listPublished`, `upgrader.runsRelease`, `upgrader`.
- Used by the forge pass (1): `withActions`.
- Used by the jobs (15): `MergerCanRun`, `askRebaseContinuation`, `awaitingBlocks`, `hostActionOff`, `mergerAgent`, `mergerRunFor`, `mergerWatch.once`, `mergerWatch`, `queueBatches`, `rebaseMergeOff`, `roundKey`, `servesRoot`, `startedSince`, `timeoutText`, `withActions`.
- Used by the kluster pass (2): `news`, `readyEmptyAuthor`.
- Used by the launcher (14): `ConfirmTrigger`, `assistantName`, `hostActionOff`, `launcher.analyzeEnded`, `launcher.curateEnded`, `launcher.noteReadyEmpty`, `launcher.noteRefusedThread`, `launcher.noteStarved`, `launcher.orchestrateEnded`, `launcher.planEnded`, `launcher.roleEnded`, `readyEmptyAuthor`, `readyNotHeldOnAfter`, `withActions`.
- Used by what stays (38): `PublishedReleases`, `ReleaseRun`, `analysisScheduler.look`, `assistantHost.wait`, `assistantWatch.start`, `confirmer.look`, `conversationBlock`, `curateScheduler.look`, `formulaSaid`, `formulaScheduler.look`, `hostActionOff`, `mergerWatch.start`, `newAnalysisScheduler`, `newAssistantHost`, `newAssistantWatch`, `newConfirmer`, `newCurateScheduler`, `newFormulaScheduler`, `newMergerWatch`, `newOrchestrator`, `newReplanner`, `newRoleEvents`, `newRoleScheduler`, `orchestrator.look`, `outputRunner`, `readyEmptyAuthor`, `reasonQueue`, `releaseWatch`, `replanner.look`, `roleEvents.look`, `roleScheduler.look`, `runOutput`, `scheduleDue`, `scheduleTrigger`, `servesRoot`, `sessionKey`, `upgrader.watchReleases`, `withActions`.
- Methods in its files on a type of another part (50): `AgentConfig.adapterType`, `Dir.keepRefusedThread`, `Dir.refusedThreads`, `Dir.refusedThreadsFile`, `Dir.releaseWaits`, `Dir.releaseWaitsFile`, `Dir.roleQueues`, `Dir.roleQueuesFile`, `Dir.updateRoleQueues`, `launcher.analyze`, `launcher.analyzeEnded`, `launcher.analyzeOn`, `launcher.budgetRefusal`, `launcher.budgetRefused`, `launcher.curate`, `launcher.curateEnded`, `launcher.hasReminderChannel`, `launcher.heldOnce`, `launcher.keepStarved`, `launcher.merge`, `launcher.noteReadyEmpty`, `launcher.noteRefusedThread`, `launcher.noteStarved`, `launcher.orchestrate`, `launcher.orchestrateEnded`, `launcher.plan`, `launcher.planEnded`, `launcher.raiseCurateLimit`, `launcher.role`, `launcher.roleEnded`, `launcher.roleRun`, `launcher.roleRunFor`, `launcher.settleReasons`, `launcher.spawnGatedWith`, `launcher.starve`, `launcher.starvedText`, `launcher.unstartable`, `launcher.unstarve`, `launcher.writeRefusedThread`, `upgrader.endReleaseThreads`, `upgrader.highestPublic`, `upgrader.keepWait`, `upgrader.listForWaits`, `upgrader.readReleaseThreads`, `upgrader.recallReleases`, `upgrader.releaseReached`, `upgrader.runOf`, `upgrader.tellRelease`, `upgrader.watchProject`, `upgrader.watchReleases`.
- Methods in other files on its types (1): `mergerWatch.lookStalled`.

### The host API's contract

- `serve` uses of `hostapi` (40): `ActionAgent`, `ActionAnalyze`, `ActionAssistant`, `ActionAutoApprove`, `ActionAutoUpgrade`, `ActionChecks`, `ActionCurate`, `ActionForge`, `ActionFormula`, `ActionKluster`, `ActionManualTests`, `ActionMergeQueue`, `ActionOrchestrate`, `ActionPlan`, `ActionRebaseMerge`, `ActionTemplateUpgrade`, `AssistantRefusal`, `CandidatePrefix`, `ComponentServer`, `ComponentStopped`, `Entry`, `ErrComponentServersFull`, `ErrNoAgent`, `ErrNoImages`, `Host`, `ImageJob`, `ImageJobBusy`, `ImageJobEnded`, `ImageJobQueued`, `ImageJobRunning`, `ImageStarted`, `ImageWay`, `ImagesState`, `ImportMethods`, `MethodsFor`, `Request`, `RoleAction`, `RoleState`, `Runner`, `WritesRunning`.
