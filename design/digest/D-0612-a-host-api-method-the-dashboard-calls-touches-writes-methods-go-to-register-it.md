---
id: D-0612
title: A host API method the dashboard calls touches writes_methods.go to register it, guardreads_test.go to list it as a read or a write, and flaiover's agent.ts REQUIRED_METHODS, which hostapi's contract_test.go checks against flai's table
kind: decision
sources: [S-0757, T-3181, S-0785, T-3354, S-0804, T-3430, S-0872, T-3717, S-0945, T-3997, S-0946, T-4002, S-0954, T-4037, T-4061, S-0986, T-4201, S-0985, T-4216, S-0983, T-4212, S-1019, T-4328, T-4329, S-1031, T-4383, S-1039, S-1040, S-1041, S-1042, S-1043, S-1044, S-1045, I-0551, S-1046, T-4449, S-1092, TH-1770]
topics: [flai, flaiover, dashboard, planning]
paths: [flai/internal/hostapi/writes_methods.go, flai/internal/hostapi/guardreads_test.go, flai/internal/hostapi/contract_test.go, flaiover/src/lib/server/agent.ts, flai/internal/hostapi/writes_actions.go, flai/internal/serve/serve.go, flai/internal/guard/guard_tables.go, flai/internal/hostapi/writes_test.go, design/system/flai-cli.md, flai/internal/serve/assistanthost.go, flai/internal/hostapi/writes_host.go, docs/operators/settings.md, flai/internal/hostapi/upgrade.go, flai/internal/serve/upgradehost.go, flai/internal/hostapi/action_spec.go, flai/internal/actions/action.go]
date: 2026-11-13
status: absorbed
absorbed_by: "design/conventions/code-quality.md#project-additions"
asked_again: []
cited: [S-0785, S-0946, S-0948, S-0954, S-0958, S-0983, S-0984, S-0985, S-1019, S-1021, S-1031, S-1032, S-1039, S-1040, S-1041, S-1043, S-1044, S-1045, S-1046, S-1096, T-3354, T-4037, T-4057, T-4185, T-4212, T-4213, T-4216, T-4328, T-4338, T-4712, T-4724, T-4725, T-4727, T-4728, TH-1468, TH-1591, TH-1770]
---

# D-0612 A host API method the dashboard calls touches writes_methods.go to register it, guardreads_test.go to list it as a read or a write, and flaiover's agent.ts REQUIRED_METHODS, which hostapi's contract_test.go checks against flai's table

S-0757 added the host API methods `images.get`, `images.log`, and `images.ensure` for the dashboard's Agent images page (T-3181). The planner's touches named only the new `images.go` and its test, and the task had to widen. Its narrative, `wip/archive/agents/S-0757.md`, records under Decisions:

> T-3181 widened to writes_actions.go (Host.Images), writes_methods.go (registers imageSpecs), serve.go (wires the runner), guardreads_test.go (lists the new methods), and flaiover's agent.ts REQUIRED_METHODS, which is the method list contract_test.go reads. Methods: images.get and images.log, reads; images.ensure, a write under the agent host action.

So a planner or a story's agent adding a host API method the dashboard calls puts these files in the task's touches from the start:

- `flai/internal/hostapi/writes_methods.go`, or the file whose spec list registers it.
- `flai/internal/hostapi/guardreads_test.go`, which lists every method that is not in `guard.HostAPIReads` as a write, with its reason.
- `flaiover/src/lib/server/agent.ts`, whose `REQUIRED_METHODS` `flai/internal/hostapi/contract_test.go` reads and checks against flai's table.

A method with state in flai serve's process also touches `writes_actions.go`, for its `Host` field, and `flai/internal/serve/serve.go`, which wires it.

S-0785 confirmed it when it added `log.read` (T-3354, [ADR-0300](../adrs/0300-the-dashboard-reads-a-log-flai-wrote-through-log-read-confined-to-the-project-s.md)). Its plan, `wip/archive/agents/S-0785.md`, named these files from the start, citing this entry:

> Plan: layer 1 holds T-3354 (Go host method log.read, plus REQUIRED_METHODS in flaiover's agent.ts, which contract_test.go checks, D-0612) …

T-3354's touches also took `writes_actions.go` and `serve.go`, for the `Host.ServeDir` that flai serve sets so `log.read` can read its state folder.

S-0804 met it again when it added the host read `resolve.status` (T-3430, [ADR-0313](../adrs/0313-rebase-and-resolve-runs-as-a-flai-serve-job-that-rebases-a-review-story-s.md)). Its narrative, `wip/archive/agents/S-0804.md`, records under Decisions:

> T-3430 widened to the method lists a new host read must join: guard_tables.go's HostAPIReads, hostapi writes_test.go's good and refused tables, guardreads_test.go's comment, and flaiover's REQUIRED_METHODS in agent.ts, which the contract test checks; made by the story's agent after the sub-agent named them.

So a new host read also touches:

- `flai/internal/guard/guard_tables.go`, whose `HostAPIReads` lets every agent run it through `flai hostapi` (D-0538).
- `flai/internal/hostapi/writes_test.go`, whose good and refused tables list it.

S-0872 met it a fourth time when it added the host read `paths.complete` for the dashboard's touches box (T-3717). The planner's touches named only `paths.go`, its test, and `hostapi.go`. Its narrative, `wip/archive/agents/S-0872.md`, records under Decisions:

> T-3717 widened past its touches: paths.complete had to join guard.HostAPIReads (TestTheGuardsHostAPIReadsClassEveryMethod) and flaiover's REQUIRED_METHODS (TestTheDashboardAsksForExactlyWhatFlaiOffers), and flai-cli.md's flai hostapi row names it. Its sub-agent left those to me; I made them and added the paths to T-3717's touches.

So a new host method also touches `design/system/flai-cli.md`, whose `flai hostapi` row names every method.
The contract test holds the other way too. S-0945 retired the host method `settings.provider` ([ADR-0369](../adrs/0369-a-harness-carries-its-own-provider-and-the-host-s-providers-map-the-manifest-s.md)). Its narrative, `wip/archive/agents/S-0945.md`, records under Decisions:

> T-3997 took flaiover/src/lib/server/agent.ts's settings.provider line out, since hostapi's contract test fails while the dashboard asks for a method flai no longer offers; the rest of the dashboard stays T-3998's.

So the task that removes a host method from flai also removes it from `REQUIRED_METHODS` in `flaiover/src/lib/server/agent.ts`, even when a later task removes the rest of the dashboard's use of it.

S-0946 named these files from the start when it added the host read `settings.harness_test` (T-4002), citing this entry. Its narrative, `wip/archive/agents/S-0946.md`, records under Decisions:

> T-4002 also touches guardreads_test.go, writes_test.go, and flaiover's agent.ts REQUIRED_METHODS, the lists a new host method joins (D-0612). settings.harness_test is a read under no host action like settings.shared_check, left off guard.HostAPIReads since it runs programs (D-0538).

So a host read that runs programs on the host, as `settings.harness_test` runs a harness's programs, stays off `guard.HostAPIReads` in `guard_tables.go` and is listed in `guardreads_test.go` with that reason, while it still joins `writes_test.go`'s tables and `REQUIRED_METHODS`.

S-0954 named these files from the start when it added the host methods `assistant.list`, `get`, `send`, `read`, and `delete` (T-4037, [ADR-0374](../adrs/0374-the-dashboard-reaches-the-operator-s-assistant-through-five-host-methods-reads.md)), citing this entry, and met the case of a method whose work runs in flai serve's process. Its narrative, `wip/archive/agents/S-0954.md`, records under Decisions:

> T-4037 widened to the lists a new host method joins (D-0612: writes_methods.go, writes_test.go, guardreads_test.go, agent.ts REQUIRED_METHODS, flai-cli.md); added T-4061 for serve's implementation of the Host interface, since hostapi cannot import serve

So a host method backed by flai serve's state takes two tasks in layers: the hostapi task declares the `Host` interface, and a later task implements it in its own file under `flai/internal/serve/`, here `assistanthost.go`, and sets it in `serve.go` where the other `Host` fields are set, such as `o.Host.Images` (T-4061).

S-0986 met it once more when it added the host write `host.autostart` for the Host page's Start at boot switch (T-4201, [ADR-0390](../adrs/0390-flai-host-autostart-installs-a-per-user-service-that-starts-flai-host-when-the.md)). Its planner named `writes_host.go` and its test, but not the method lists. Its narrative, `wip/archive/agents/S-0986.md`, records under Decisions:

> Widened T-4200's touches to docs/operators/settings.md (the XDG_CONFIG_HOME row the settings index needs) and T-4201's to flai/internal/hostapi/guardreads_test.go and flaiover/src/lib/server/agent.ts (the method lists that must name host.autostart).

So a host write gated on a host action, as `host.autostart` is on `host`, joins the same lists as a read does, and a task that makes flai read a new environment variable, such as `XDG_CONFIG_HOME`, also touches `docs/operators/settings.md` for its row.

S-0985 added the host read `tests.manual` for the dashboard's Ops › Tests page (T-4216, [ADR-0391](../adrs/0391-a-manual-tier-is-run-from-the-dashboard-s-tests-page-and-on-a-schedule-the.md)), and also named it in `METHOD_RELEASES` in `flaiover/src/lib/server/agent.ts`, the table `tooOld` reads to tell the operator which flai release brings a method a host flai lacks. Its narrative, `wip/archive/agents/S-0985.md`, records under Decisions:

> METHOD_RELEASES names tests.manual with 1.127.11, as D-0612 asks; the release that ships S-0985 will be later, and a newer flai answers it.

So a new host method the dashboard requires also gets a `METHOD_RELEASES` row, so that an older host flai is told the release to upgrade to rather than only that it is too old. S-0985 wrote the release current when it worked, not yet the one that ships it.

S-0983 named these files from the start when it added the host methods `host.prune_list` and `host.prune` for the Host page's Clean up panel (T-4212, [ADR-0393](../adrs/0393-flai-host-prune-removes-the-flaiover-images-the-dashboard-does-not-run-the.md)), citing this entry. Its narrative, `wip/archive/agents/S-0983.md`, records under Decisions:

> Widened T-4212's touches to flai/internal/hostapi/writes_actions.go (the host action's description gains prune) and flaiover/src/lib/server/agent.ts (REQUIRED_METHODS, which contract_test.go checks), per D-0612.
>
> Chose the host host action for host.prune, as ADR-0390 did for host.autostart: the prune works on the whole host. host.prune_list runs docker, so it stays off guard.HostAPIReads (D-0538, D-0612).

So a host method that works on the whole host goes under the `host` host action, whose description in `writes_actions.go` then names it, and a read that runs docker stays off `guard.HostAPIReads`, as a read that runs programs does.

S-1019 added the template upgrade host methods `upgrade.status`, `upgrade.file`, `upgrade.start`, `upgrade.approve`, `upgrade.finish`, and `upgrade.abandon` (T-4328, T-4329, [ADR-0398](../adrs/0398-an-assisted-template-upgrade-runs-as-a-session-on-its-own-branch-and-worktree.md) §8). Its planner followed the two-layer pattern above, a `Host` interface in hostapi and its implementation in serve, but the story's agent found the methods need none of flai serve's state. Its narrative, `wip/archive/agents/S-1019.md`, records under Decisions:

> T-4328 answers upgrade.status and upgrade.file in hostapi from flai/internal/upgrade, lock, manifest, and template, with no Host interface: serve can no more import flai/cmd than hostapi can, so a Host would only have moved the same code, and this way the reads also work under flai hostapi with no flai serve. This departs from D-0612's two-layer pattern for a serve-backed method, since these methods need none of serve's state.
>
> Rescoped T-4329 to flai/internal/serve/upgradewatch.go, the watch and notifications, since no Host is left to implement. S-1021's touches name flai/internal/serve/upgradehost.go, which this story does not make; its upgrade.block can join upgradeSpecs in hostapi/upgrade.go the same way.

So the `Host` interface and its file under `flai/internal/serve/` are for a method backed by state in flai serve's process alone. A method that reads or runs what a command does, from packages hostapi may import, is answered in hostapi itself, in one task, and works under `flai hostapi` on a terminal too. The upgrade methods are registered in `upgradeSpecs` in `flai/internal/hostapi/upgrade.go`, and there is no `flai/internal/serve/upgradehost.go`: a later upgrade method, such as S-1021's `upgrade.block`, joins `upgradeSpecs`.

S-1019 also wrote its `METHOD_RELEASES` row for the release likely to ship it, not the current one as S-0985 did:

> METHOD_RELEASES names upgrade. with 1.134.0, the minor release after the newest tag flai/v1.133.0, the release likely to ship S-1019 (D-0612 records S-0985 writing the current one).

S-1031 met it again when it added the host read `run.status` (T-4383, [ADR-0402](../adrs/0402-a-step-the-operator-is-told-to-take-is-an-action-the-dashboard-draws-as-a.md) § 5). Its planner left out the method lists, and the task widened. Its narrative, `wip/archive/agents/S-1031.md`, records under Decisions:

> T-4383 went outside its touches in two files: writes_test.go, since TestEveryWriteIsCovered needs run.status, and flaiover/src/lib/server/agent.ts, since REQUIRED_METHODS lists run.status.

So a new host read names `flai/internal/hostapi/writes_test.go` and `flaiover/src/lib/server/agent.ts` in its task's touches from the start, as this entry says above.

Six of E-0043's stories (S-1039 to S-1045) each added a host write, and two things changed.

First, a write's spec table is registered in `writeTables` in `flai/internal/hostapi/action_spec.go`, not in `writes_methods.go`. S-1044 and S-1042 both narrowed `writes_methods.go` out of their touches for it. From `wip/archive/agents/S-1044.md`, Decisions:

> T-4443 registered usageSpecs in action_spec.go's writeTables, where the tables live, not writes_methods.go as planned

Second, a `METHOD_RELEASES` row names the next flai release, as `flai release --pending --dry-run` gives it, not the current one and not a guess. From `wip/archive/agents/S-1040.md`, Decisions:

> METHOD_RELEASES names 1.136.3 for the two methods, the next flai release that flai release --pending --dry-run gave on 2026-12-24. S-1040 is an improvement, so its release is a patch, not the 1.137.0 the sub-agent guessed.

S-1041 planned to leave `settings.notify` out of `REQUIRED_METHODS`, so that an older flai would refuse only that section. It put it back, because the contract test fails a write the dashboard does not list.

Every such story appended to the end of the same lists, so each acceptance sent the next story back on a conflict (I-0551). S-1092 closed that issue and changed where each part goes ([ADR-0422](../adrs/0422-a-list-that-several-stories-add-to-is-kept-so-that-each-addition-is-a-unit-of.md)):

- A write's spec goes in a table of its own, registered with `registerWrites` in an `init` beside it, not on a line of `writeTables`.
- The method and its release are one line of `METHODS` in `agent.ts`, in name order. `REQUIRED_METHODS` is made from it, and `METHOD_RELEASES` is gone.
- The method's text in `design/system/flai-cli.md` is a list item of its own.

The project's part of [code-quality.md](../conventions/code-quality.md) now lists every place. Where the paragraphs above differ from it, it holds.

S-1046 met it once more with `main.stash` (T-4449). Its planner had put `agent.ts` in the later dashboard task. From `wip/archive/agents/S-1046.md`, Decisions:

> flaiover/src/lib/server/agent.ts moved from T-4451 to T-4449, which needed main.stash in REQUIRED_METHODS for the contract test; guardreads_test.go added to T-4449 for the guard's list of host API writes.

So `agent.ts` belongs to the task that adds the method, not to the one that draws its button.
