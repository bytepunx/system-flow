---
title: The domains of flai's code
updated: 2026-12-31
status: active
topics: [cli, back-end, testing, architecture]
---

# The domains of flai's code

flai is one Go module of 90 packages. This document groups them into domains. It says what each domain is for, what it offers the others, and which way imports go between them. It also holds what a change to flai costs in tests, and where `serve`, `cmd`, and `hostapi` can be divided.

[flai/domains.yaml](../../flai/domains.yaml) says which domain each package is in and which domains each may import. It is the authority, and this document does not repeat it. [ADR-0431](../adrs/0431-flai-s-code-is-divided-into-domains-inside-one-go-module-and-one-binary-imports.md) decides why flai is divided this way and when a split is kept.

## The rule for imports

- Each package is in one domain. A package is a folder, so an external test package such as `check_test` is in the domain of its folder.
- A package may import any package of its own domain, and those of the domains its domain names under `may_import`.
- The domains stand in order. A domain names only domains listed before it, so imports between domains form no cycle.
- `entry-points` is closed to every other domain. Nothing imports a command, a tool of the MCP server, or a `main`.
- An import the rule does not allow is a fault, unless `exceptions` lists it with its reason. Each exception is one package importing one other. It goes when nothing uses it any more.
- A new package goes into the lowest domain that may import what it needs.

A `_test.go` file is judged by the same rule, as part of the package in its folder. A test that reaches up is a dependency like any other: a change to the package above can break it, and `flai test` selects it then. An exception with `tests: true` excuses test files alone, so the package's other files still may not make that import.

A domain is a rule for imports. It is not the unit in which tests are selected. A change selects the packages that import the changed one, which are fewer than the domains that may. [What a change selects by domain](#what-a-change-selects-by-domain) has the figures.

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

The figures are of 2026-12-31, before any split. A test time is the mean of two runs of the whole module's `-short` tests with the settings of a close-out's `go-test` tier, one package at a time on two threads. The host was busy with other work, as it is when a close-out runs. The two runs took 528 and 571 s in all. They differed by 1 s for `serve` and 1 s for `cmd`, and by 32 s for `guard`, whose tests use the processor most.

Close-outs vary more. The seven that S-1096 ran of the same packages on 2026-12-31 took from 337 to 391 s in their `go-test` tier. A mean saving under 10 s a story cannot be seen in that, so this document calls it noise.

### Measures before any split

| Measure | Figure | Window | Command |
|---------|--------|--------|---------|
| Close-out, every story | p50 439 s, p85 1159 s | week of 2026-12-28 | 1 |
| Close-out, stories that change Go code | p50 305 s, p85 492 s, over 76 close-outs of 23 stories | from 2026-12-30T07:00Z to 2026-12-31T23:33Z | 2 |
| The `go-test` tier in those close-outs | p50 235 s, p85 374 s; 37 of the 76 over four minutes | the same | 2 |
| Packages a change to `serve` causes to be tested | 1 in a close-out, 121 s; 5 with those that import it, 295 s | 2026-12-31 | 3 |
| Packages the median story causes to be tested | 3 in a close-out, 168 s; 47 with those that import them, 490 s | the 169 stories accepted from 2026-12-04 to 2026-12-31 that changed a package under `flai/` | 4 |
| Time ready stories were held on overlapping touches | 165 h | week of 2026-12-28 | 5 |
| Stories sent back on a conflict, and on a failed suite in the lane | 2 and 8 | week of 2026-12-28 | 6 |

The close-out's own tests changed late on 2026-12-29, when [ADR-0411](../adrs/0411-this-repository-s-close-out-runs-no-integration-tier-it-runs-the-short-go-tests-of.md) took the integration tier out of it. The first row's week holds days on both sides of that, and the next two hold only days after it.

The commands run in the main checkout, but 3 and 4, which run in any checkout:

```bash
# 1
flai stats --json | jq '.closeouts.weeks[-1]'
# 2: each line is a story, a commit, and the seconds of the tier and of the close-out
jq -r 'select(.passed and .ran_at > "2026-12-30T07:00:00Z") | . as $r | .steps[]
  | select(.name == "go-test" and .state == "passed" and (.command | length) > 0)
  | [$r.story, $r.commit, .duration_ms / 1000, $r.duration_ms / 1000] | @tsv' \
  .flai-cache/verify/S-*/*.json | sort -u
# 3
scripts/test-cost.sh --save times.tsv
# 4
scripts/test-cost.sh --from times.tsv --stories 2026-12-04 --until 2027-01-01
# 5
flai stats --json | jq '.claims.weeks[-1].held_seconds.overlap / 3600'
# 6
flai stats --json | jq '.rework.weeks[-1].sent_back'
```

### What the packages cost

| Package | Tests alone, s | Packages that import it | With them, s | Stories that changed it |
|---------|----------------|-------------------------|--------------|-------------------------|
| `flai/cmd` | 142 | 1 | 142 | 119 |
| `flai/internal/serve` | 121 | 4 | 295 | 90 |
| `flai/internal/guard` | 100 | 46 | 490 | 28 |
| `flai/internal/components` | 36 | 47 | 526 | 0 |
| `flai/internal/mcpserver` | 32 | 4 | 295 | 32 |
| `flai/internal/check` | 20 | 46 | 490 | 17 |
| `flai/internal/verify` | 18 | 46 | 490 | 19 |
| `flai/internal/hostapi` | 16 | 46 | 490 | 61 |
| `flai/internal/channel` | 6 | 48 | 496 | 1 |
| `flai/internal/release` | 5 | 46 | 490 | 1 |

The other 80 packages take 53 s together. The importers are counted as `flai test --suite integration-changed` counts them: directly or through others, and through test files too.

Three things follow:

- **Every importer count ends in `cmd` and `mcpserver`.** With importers, the median story runs 490 of the module's 549 s. Of the 169 stories, 6 would run them within four minutes. No split of `serve` or `hostapi` changes that while `cmd` takes 142 s.
- **Some of the time is waiting, not work.** Six tests of `serve` wait about 40 s for processes that never answer. One test of `cmd` holds a lock for 10 s. Four tests of `components` take 31 s, 20 of them for three ports that are taken. `guard` takes 100 s, in 240 tests that judge command lines. Making these quick saves more than most splits, and moves no code.
- **Holds and conflicts are mostly not about packages.** Since 2026-12-04 flai has noted 412 times that a landed story changed a path another open story claims (`.flai-cache/overlaps.jsonl`). 248 of them name no Go file, and 141 name `flaiover-dashboard.md`. Stories claim files, and a file that moves to another package is still one file: of 203 stories created in December that touch `flai/`, 14 claimed the whole folder of `serve`, `cmd`, or `hostapi`. So a split of a package is not expected to shorten the holds.

### What a change selects by domain

The same 169 stories, by four rules:

| Rule | Packages, p50 | Seconds, p50 | Seconds, p85 |
|------|---------------|--------------|--------------|
| The changed packages, as a close-out does | 3 | 168 | 298 |
| And every package that imports them | 47 | 490 | 494 |
| The domains of the changed packages | 19 | 278 | 403 |
| And every domain that may import them | 54 | 500 | 548 |

By domain, a story runs the tests of packages its change cannot reach. The changed domains alone cost the median story 110 s more than the changed packages, and still leave out what imports them. A selection should therefore follow the imports of packages, and use the domains only to keep those imports few. Seven of the exceptions in `flai/domains.yaml` are made by tests alone, and they raise the median from 33 packages to 47.

## The seams

A seam is a place where a package can be divided. The saving is reckoned for a close-out, which tests the changed packages alone. A story is spared the tests of a part it does not change. It is measured on the 90 stories that changed `serve` and the 119 that changed `cmd` among those 169, by the files each changed. The mean spreads the saving over all of them. A package made from `serve` stays in the domain `serve`, whose loop imports it. The time of a part is its test files' share of the package's time.

One thing comes before every seam: the six tests of `serve` that wait, and the one of `cmd`, are made quick. That saves a story that changes `serve` about 40 s and one that changes `cmd` about 7 s. If a split came first, it would look as if it had saved them.

| Order | Seam | Verdict | Its tests, s | Stories spared them | Mean saving, s |
|-------|------|---------|--------------|---------------------|----------------|
| 1 | Base package and forge pass | stands, for the others | 1 | 83 of 90 | 1 |
| 2 | Acceptance | stands | 51 | 93 of 119 | 40 |
| 3 | Publishing a release | new | 29 | 116 of 119 | 29 |
| 4 | Launcher | stands | 31 | 48 of 90 | 16 |
| 5 | Strategic roles | stands, earlier | 61 | 59 of 90 | 40 |
| 6 | Host API's contract | waits | none | none | 0 |
| – | Kluster pass | dropped | 7 | 68 of 90 | 5 |
| – | Jobs and merge queue pass | dropped | 6 | 59 of 90 | 4 |
| – | Dashboard, host, and MCP over HTTP commands | dropped | 12 | 105 of 119 | 10 |

Of the strategic roles' 40 s, 26 are the waits of the six tests, and 14 are left without them.

Moves that share a type cost most. The counts below are of names one part's files use from another's, tests left out, and of methods declared on a type of another part, which must become functions first.

### 1. The base package and the forge pass

**Stands, as what the others need.** Alone it saves about a second. The launcher cannot leave `serve` without the base, and the acceptance uses the forge pass, which it can only import once that is out of `serve`.

- **Files:** `forge.go`, `forgemerge.go`, and `forgestatus.go` with their tests go to `flai/internal/serve/forgepass`. The state folder, the journal entry, the refusal, and the small helpers go to `flai/internal/serve/base`. Shared test helpers, such as `runGit`, go to `flai/internal/serve/servetest`.
- **What crosses:** the pass uses 7 names of the rest, `Entry`, `Options`, `openRepo`, and `gitOf` among them. The rest uses 15 of its names, and helpers for words among them belong in the base. No method crosses.
- **Boundary test:** `serve` starts the pass with the options it needs, and a refusal of the pass reaches the journal.
- **Target:** a change to the forge pass runs under 5 s of tests in a close-out, against 121 s.

### 2. The acceptance

**Stands, and is the best of those planned.** `flai/internal/accept`, in `delivery`.

- **Files:** `accept.go` and the nine `accept_*.go` files of `cmd`, with the behaviour that their 36 test files check.
- **What crosses:** it uses 32 names of the rest of `cmd`, and the rest uses 15 of its names. 61 methods are declared on `app` and need a value of the package's own. From above `delivery` it takes the forge's merge and the stopped rebase from `serve`, the orchestrator's enqueue from `mcpserver`, and three action names from `hostapi`. The first is passed in as a function, and the others move below it. The role's name it takes from `guard` is in `conventions` already.
- **Shared test helpers:** the repository labs of `cmd_test.go` and `workitems_test.go`.
- **Boundary test:** a refusal, a send-back, and a landed story each reach the command with the words and the exit code they had.
- **Target:** the short tests of `cmd` take at least 41 s less. That is four fifths of the acceptance's share, since the tests of flags, words, and exit codes stay.

### 3. Publishing a release

**New:** it was not in the first plan of the division. `flai/internal/releaserun`, in `delivery`.

- **Files:** `release.go`, `release_publish_suites.go`, and `push.go` of `cmd`, 1,214 lines, with their nine test files.
- **What crosses:** 15 names in, 2 out: the constructors of the two commands. 21 methods on `app` become functions. Two names of `hostapi` and two of `guard` have to move below `delivery`, or be passed in.
- **Boundary test:** a push that the remote refuses, and a lock that stays held, each reach the command with their words and exit code.
- **Why:** 3 of the 119 stories that changed `cmd` changed these files, and the other 116 ran their tests. 10 of the seconds are one test that waits on a lock. Without it the mean saving is 21 s, still over the noise.
- **Target:** the short tests of `cmd` take at least 23 s less.

### 4. The launcher

**Stands.** `flai/internal/serve/launch`: starting, watching, restarting, and stopping an agent, its container, its budget, and its usage.

- **Files:** 25 files, 11,200 lines, among them `agents*.go`, `budget*.go`, `claudecheck.go`, `container.go`, `usage.go`, `start.go`, and `stop.go`, with 29 test files.
- **What crosses:** it uses 67 names of the rest, 38 of them what the base takes. The rest uses 108 of its names, 74 of them in the strategic roles. 35 methods on the launcher are declared outside its files, 30 of them in the roles, and 31 methods on `serve`'s `Dir` inside them.
- **Shared test helpers:** the agent lab of `agents_test.go`.
- **Boundary test:** a story in ready gets its agent, a pass sees the run end, and a hold on the budget holds a role's start and a story's.
- **Target:** a change to another part of `serve` runs at least 25 s less.

### 5. The strategic roles

**Changes: it comes before the kluster pass and the jobs, and is measured once the slow tests are quick.** `flai/internal/serve/roleruns`.

- **Files:** 24 files, 9,900 lines: `orchestrate*.go`, `plan*.go`, `replan.go`, `curate*.go`, `analy*.go`, `assistant*.go`, `merger.go`, `role*.go`, and those that hold or confirm a role's start, with 28 test files.
- **What crosses:** it uses 121 names of the rest, 74 of the launcher and 32 of what stays. Of the jobs it uses 12, and `serve` passes those in. The rest uses 62 of its names. 30 methods on the launcher, 8 on `Dir`, and 11 on the upgrade become functions.
- **Shared test helpers:** the agent lab, and the lab of the loop.
- **Boundary test:** an event starts the role whose file names it, and a refused start opens its thread.
- **Why the order changes:** its tests are the largest part of `serve`'s, 61 s of 121. About 40 of those are the waits of six tests, which end without a split. The other 21 s are still more than the kluster pass and the jobs have together.
- **Target:** once the six tests are quick, a change to another part of `serve` runs at least 17 s less.

### 6. The host API's contract

**Changes: it waits for a close-out that tests importers.** `flai/internal/hostapi/contract`, in `hostapi`.

- **Files:** the types and names `serve` uses, from `hostapi.go`, `images.go`, `components.go`, and `kluster.go`. The handlers stay.
- **What crosses:** `serve` uses 43 names of `hostapi`. All but `MethodsFor`, `ImportMethods`, and `WritesRunning` are types, constants, or errors. The names of the host actions are better placed in `config`, which holds the setting they are keys of. Then `delivery` may use them too, and `check` loses an exception.
- **Boundary test:** `cmd` serves the real handlers through `serve`, once for each kind of method.
- **Why it waits:** the handlers' own tests take 16 s, and a close-out runs no importer's. So it saves nothing there today. With importers, a change to a handler would no longer run `serve`'s 121 s.
- **Target:** `flai test --suite integration-changed` selects 3 packages that import a changed handler, against 46. Nearly all of the 46 come through one test of `check`.

### Dropped: the kluster pass, and the jobs with the merge queue pass

Their tests take 7 s and 6 s. Each saving is noise. What is left of `serve` after the launcher and the roles have gone is 29 s with both of them in it, which is short enough to run for any change. They hold 4,100 and 8,500 lines, so there is a case for them for the reader's sake alone. The rule of this division is that a split moves its measure, and these would not.

### Dropped: the dashboard, host, and MCP over HTTP commands

Their tests take 12 s, and 5 s of that is MCP over HTTP, which drives the whole server and would stay. The tests of the dashboard and the host take 6 s together. 14 of the 119 stories that changed `cmd` changed these files.

### Narrowed: the MCP server's tests

`mcpserver` takes 32 s. The tests that hold a wait take about 40% of its test time and three that build flai 9%. Putting those on the tests' clock is worth doing. Moving the tests of a domain's behaviour is not, for the test time: they are short. The rules `mcpserver` holds itself, some of them a second time, are a reason of their own, since an entry point holds no rule of the project. That part has to be judged by the rules it moves and not by time.

### Changed: which tests a close-out selects

Selecting the packages that import a changed one within four minutes would leave some out for 163 of the 169 stories. For 71 of them the changed packages alone already take longer. It is worth building once `cmd` and `serve` have been divided, and it should select by the imports of packages and not by domain.

## Figures of each split

A split writes its figure here when it lands, from the command its measure had before.

| Split | Measure | Before | Target | After |
|-------|---------|--------|--------|-------|
| Base package and forge pass | Test time of a change to the forge pass in a close-out | 121 s | under 5 s | not split yet |
| Acceptance | Short tests of `cmd` | 142 s | 41 s less | not split yet |
| Publishing a release | Short tests of `cmd` | 142 s | 23 s less | not split yet |
| Launcher | Short tests of what is left of `serve` | 121 s | 25 s less | not split yet |
| Strategic roles | Short tests of what is left of `serve`, once the six slow tests are quick | about 81 s | 17 s less | not split yet |
| Host API's contract | Packages that import a changed handler, as `integration-changed` counts them | 46 | 3 | not split yet |
