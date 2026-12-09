---
id: ADR-0353
title: "A story's checks run takes its commands and timeout from the host's override for the project, else from the manifest at the commit it checks, and its kluster variables from the block its namespace was deployed with"
status: accepted
date: 2026-12-09
supersedes: []
superseded_by: []
refines: [ADR-0341]
topics: [kluster, manifest, flai]
---

# ADR-0353 A story's checks run takes its commands and timeout from the host's override for the project, else from the manifest at the commit it checks, and its kluster variables from the block its namespace was deployed with

## Context

[ADR-0341](0341-a-project-s-checks-and-timeout-are-named-in-its-manifest-and-may-be-overridden.md) §1 and §2 name a project's checks and timeout in its manifest, `checks:` and `checks_timeout_minutes`, and let the host override them for that project alone under `checks.projects`. `serve.ResolveProjectChecks` (`flai/internal/serve/checks_config.go`) answers which apply. Every caller passes it the manifest of the project's main checkout:

| Caller | Code |
|--------|------|
| `flai checks run S-nnnn`, its `--job`, the MCP tool `kluster_checks`, the run after a deploy, and the review pass | `checksConfig` in `flai/cmd/serve_agent.go`, which `flai serve` wires as `Options.Checks`; the kluster pass's `checksConfigOf` in `flai/internal/serve/kluster.go` |
| `flai serve checks show` and the dashboard's checks settings | `flai/cmd/serve_checks.go`, `flai/cmd/serve_view.go` |
| `flai import`'s tests | `flai/cmd/import_commit.go` |

So a story's checks run, even one against the story's own namespace, runs main's `checks:` within main's `checks_timeout_minutes`.

On TH-1382, on S-0890, the operator answered that a story's branch controls how its namespace is "configured, deployed, tested, torn-down, and watched for time out" ([D-0717](../digest/D-0717-s-0890-a-story-s-deploy-builds-kluster-build-or-kluster-components-from-its.md)). S-0890 built the rest of that answer: a story's deploy and teardown run with the `kluster:` block of `system-flow.yaml` at the commit they deploy, read with `git show` in the story's worktree (`Cluster.AtCommit`, `manifest.ReadKluster`; [kluster.md](../system/kluster.md#the-steps-and-their-variables)). A manifest at that commit that git cannot show or that does not parse refuses the deploy, naming the commit.

S-0890 left the checks main's. The operator confirmed the orchestrator's recommendation on TH-1382 at 2026-12-08T09:27:42Z: the checks are top-level keys that ADR-0341 resolves, so taking them from the branch is a story of its own. The recommendation also said that a host override still wins, so a branch's checks matter only for a project with no override. [I-0451](../issues/I-0451-a-story-s-checks-run-against-its-namespace-uses-main-s-checks-list-and-checks.md) records the gap. A story that changes its checks cannot run them against its namespace before acceptance.

Two more readings are main's today:

- The variables a checks run against a story's namespace gets, `FLAI_KLUSTER_NAME` and the rest, come from main's `kluster:` block. A branch that names another cluster deploys there, and its checks are pointed at main's.
- The refusal of a run when no checks are named, and the kluster pass's skip of the checks for the same reason, read main's `checks:`. A branch that adds `checks:` to a project with none is refused.

## Decision

**A story's checks run takes its commands and timeout from the host's override for the project, else from `system-flow.yaml` at the commit the run checks, and its kluster variables from the `kluster:` block of the commit its namespace was deployed with.** This refines ADR-0341 §1 and §2 for a story's run. It builds what the operator answered on TH-1382 for "tested", as the recommendation they confirmed there scoped it.

### 1. Which commands and timeout a story's run takes

A story's checks run resolves its commands in this order:

1. The host's override for the project, when it names any command.
2. Else the `checks:` of `system-flow.yaml` at the commit the run checks, read with `git show <commit>:system-flow.yaml` in the story's worktree.
3. Else none.

The timeout resolves the same way, field by field: the override's `timeout_minutes`, else that commit's `checks_timeout_minutes`, else 15. Two lists are never merged, as ADR-0341 §1 says.

The commit the run checks is the one the run records as its `commit`. For a run against the story's namespace it is the commit the namespace was deployed with. Where no run has a commit yet, such as a refusal decided before a run, the story worktree's head is read.

This holds at every entry point: `flai checks run S-nnnn`, its `--job`, the MCP tool `kluster_checks`, the run after a deploy, and the review pass.

### 2. The host override still wins

An override on the host names commands that need this host's own setup (ADR-0341 §1). A branch cannot replace them. A branch's `checks:` and `checks_timeout_minutes` matter only for a project, or a field, the override leaves unset.

### 3. A manifest that cannot be read refuses the run

A manifest at the commit that git cannot show, or that does not parse, refuses the run before it starts. The refusal names the commit. The run never falls back to main's manifest. A story's deploy is refused the same way (S-0890).

### 4. The refusal and the skip read the same answer

The refusal of a run when no checks are named reads the answer of §1. So do the kluster pass's skip reasons and its judgement of whether a story needs its checks run. A branch that adds `checks:` to a project with none is not refused, and its checks run.

### 5. The variables come from the deployed commit's block

A checks run against a story's namespace gets its variables, `FLAI_KLUSTER_NAME` and the rest, from the `kluster:` block of the commit the namespace was deployed with, the one its record names. Its teardown reads the same block. So the checks reach the cluster the branch deployed to.

When that block cannot be read, the run is refused, naming the commit. Unlike a teardown, it does not fall back to main's block: a teardown must always be able to remove a namespace, and a check pointed at the wrong cluster gives a wrong answer.

A run against the default namespace keeps main's block.

### 6. The log names the source

A run's log names where its commands came from and where its timeout came from: the host override, the manifest at the commit by its short hash, or, for the timeout, the default.

### 7. What stays main's

- `flai serve checks show` and the dashboard's checks settings show the project's answer with main's manifest. They describe the project, not a story.
- `flai import`'s tests run in the imported project's main checkout, with no story.
- `kluster.agent_namespaces` is counted from main's block (D-0717).
- The held host-wide refusal of ADR-0341 §4 is read before any manifest. While the host holds a host-wide list, every run is refused, whatever the branch names.

## Consequences

- A story that changes its checks or their timeout runs them against its namespace before acceptance, which I-0451 asks for. S-0901 builds it and closes I-0451.
- A branch that names a check reaches the cluster its namespace runs on, as its deploy and teardown already do.
- A run reads the commit, not the worktree's file. An agent commits a change to `checks:` before a run uses it, as it commits a change to its `kluster:` block before a deploy uses it.
- A branch whose manifest does not parse cannot run its checks. Its deploy is refused already, so this adds no new failure.
- An agent reading its branch's manifest still does not see the host override. The run's log says which list ran.
- `flai serve checks show` can differ from what a story's run takes, when the story's branch changes `checks:` and the project has no override. The run's log is where a story's answer is read.

## Alternatives considered

- **The branch's `checks:` over the host override.** Left: the override holds commands that need this host's own setup, which a branch cannot name, and the recommendation the operator confirmed on TH-1382 keeps it winning.
- **The worktree's `system-flow.yaml` in place of the commit's.** Left: a run records the commit it checked, and a namespace is deployed from a commit. Reading uncommitted changes would check a list no record names.
- **Main's manifest when the commit's cannot be read.** Left: it runs the wrong commands silently. S-0890 refuses a deploy in the same case.
- **The branch's list merged with main's.** Left, as ADR-0341 left a merge: it makes it unclear which commands run.
- **Main's `kluster:` block for the variables.** Left: a branch that names another cluster would deploy there while its checks reached main's.
- **Main's block for the variables when the deployed commit's cannot be read, as a teardown does.** Left: a teardown must remove the namespace whatever happens; a check pointed at the wrong cluster passes or fails for the wrong reason, and a refusal costs only the run.
- **The branch's checks for runs through flai serve only, main's for `flai checks run` in a shell.** Left: one story would get two answers, and the refusal and the run could disagree.
