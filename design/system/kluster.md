---
title: Running a project's kluster
updated: 2026-12-08
status: active
topics: [kluster, deployment, manifest]
---

# Running a project's kluster

How flai runs a project's local Kubernetes cluster, made by `bytepunx/kluster`, so that each story that enters a state whose `runs:` names the deploy, review on the baseline, is deployed into a namespace of its own over the project's shared infrastructure, checked there, and promoted to the default namespace on acceptance. [ADR-0254](../adrs/0254-flai-runs-one-kluster-per-project-from-the-config-its-manifest-s-kluster-block.md) decides it and gives the reasons. [S-0575's results](../experiments/S-0575-two-builds-of-authstar-run-side-by-side-in-one-kluster-each-in-a-namespace.md) show it working by hand on authstar, with the times of each step. [ADR-0259](../adrs/0259-enabling-kluster-on-a-project-with-no-kluster-block-writes-one-naming-only-its.md) refines it (S-0586): turning kluster on gives a project with no block one that names only its config, `deploy` is optional, and the dashboard's Klusters page holds the whole setup. [ADR-0263](../adrs/0263-a-kluster-block-may-list-components-each-built-as-its-own-step-with-its-own-log.md) refines both (S-0595): a block may list components, each built as its own step with its own log, a job's record lists every step before the first runs, `kluster.log` reads a step's log from an offset, and the Deployments page holds the deploy setup, the builds, and the live logs in an in-page rail.

[ADR-0292](../adrs/0292-a-story-s-agent-asks-flai-serve-to-deploy-check-and-tear-down-its-own-story-s.md) refines ADR-0254 for a story in progress (S-0659): its agent asks flai serve to deploy, check, and tear down its own story's namespace before review, the namespace lives from its first deploy until acceptance or cancellation, `kluster.agent_namespaces` bounds how many stories in progress hold one, and the namespace's record at the story's head is the evidence the move to review, the close-out, and an acceptance read. S-0660 built the deploy and teardown requests, the `kluster` event and the wait for it, `kluster.agent_namespaces`, the namespace kept while its story is in progress, and the guard's rules for the requests. S-0661 built the checks request, `flai checks run S-nnnn --job` and the MCP tool `kluster_checks`, the checks run's log in the namespace's record, `flai kluster env`, and the guard's rules for them. S-0662 built what the move to review, the close-out, `flai verify --last`, the MCP `item_get`, the review page, and the orchestrator's acceptance read of the namespace, the namespace and its commands in the story's prime pack, and "at the head" as ADR-0292 §3 widens it. S-0663 shows the namespaces of stories in progress on the Deployments page. S-0763 built the namespace's own kubeconfig, `flai kluster exec`, `flai kluster log`, and the guard's rules for them, for the `kluster` program, and for flai's kubeconfig for the cluster. [ADR-0319](../adrs/0319-flai-copies-a-story-namespace-s-record-step-logs-state-and-kubeconfig-into-the.md) refines ADR-0292 and ADR-0253 (S-0834): flai copies the namespace into the story's agent cache folder, which its container mounts, and `log`, `env`, and `exec` read that copy in the container. [Deploys a story's agent asks for](#deploys-a-storys-agent-asks-for-adr-0292) describes it, and each part not built names the story that builds it.

system-flow itself runs no cluster. This is what flai does for a project that names one in its manifest, behind the `kluster` host action.

## The project's cluster

- A project has at most one cluster. It is made from the kluster config file `kluster.config` names, as that file stands on the main branch. A story that changes the file changes nothing in the running cluster.
- The cluster's name is the config's `name`. Its provider is `k3d`; `flai check` reports any other.
- The shared infrastructure is what the config's profile installs. kluster v1.3.1 has no profile that installs nothing: a config with no `profile` gets `spire`, which installs cert-manager, SPIRE, and traefik-tls ([ADR-0259](../adrs/0259-enabling-kluster-on-a-project-with-no-kluster-block-writes-one-naming-only-its.md)). For authstar's `integration/kluster.yaml`, profile `authstar`, it is SPIRE, signet, RabbitMQ, Postgres, ClickHouse, and Dex. flai installs nothing in the cluster and changes no shared service's own settings.
- flai brings the cluster up with `kluster --config <config> up` and takes it down with `kluster down`, in the main checkout. A bring-up took 11m31s in S-0575.
- A bring-up reads `kluster status` first, since `kluster up` refuses a cluster that exists before flai can write its kubeconfig (S-0840, [I-0367](../issues/I-0367-flai-kluster-up-cannot-refresh-a-stale-kubeconfig-kluster-up-refuses-an.md), decided on TH-1305). A cluster that runs is not brought up again: flai says it was up already and writes its kubeconfig again. That is how a stale kubeconfig is refreshed, such as after the k3d node containers restart and the API port moves. A cluster that is listed but stopped is refused, and nothing runs: start its k3d node containers with `docker start` and bring it up again, or take it down and bring it up anew. A cluster that is not listed is brought up with `kluster up`. `flai kluster up`, the dashboard's **Up** job, and flai serve's bring-up before a deploy all run this one bring-up (`Cluster.Up`).
- flai writes the cluster's kubeconfig to `.flai-cache/kluster/kubeconfig` with `kluster kubeconfig --name <name> --output`, and passes it to every command as `KUBECONFIG`. It never merges it into `~/.kube/config`. The context is `k3d-<name>`.
- Each job heals a stale kubeconfig before it uses it (`Cluster.Heal`; S-0891, [I-0446](../issues/I-0446-after-a-k3d-api-port-moves-flai-kluster-deploy-s-own-flai-agent-serviceaccount.md), decided on TH-1377). A story's agent may not run `flai kluster up`, and a project's script must not write flai's file, so flai heals it itself.
  - **The probe.** Heal reads the server and the certificate authority of the context `k3d-<name>` from the kept kubeconfig. It makes a TLS handshake to that server, verified against that authority, within 5 seconds. The handshake fails on a refused connection, a timeout, or a certificate the kept authority did not sign. That last case covers a port another cluster's API server now holds. A kubeconfig that names no server for that context fails the probe too.
  - **The heal.** A handshake that succeeds writes nothing. One that fails runs `kluster status`. While the cluster runs, Heal writes the kubeconfig again with `kluster kubeconfig`, as a bring-up of a running cluster does, and says so in the job's output, which `flai kluster` and the dashboard's job show; flai serve's own jobs keep no such output. While the cluster is stopped or absent, Heal writes nothing, and the job goes on as before: flai serve's deploy brings the cluster up, and other jobs fail on the cluster.
  - **The namespaces' kubeconfigs.** After it writes the kubeconfig again, Heal writes each story namespace's own kubeconfig again, `agents/s-nnnn.kubeconfig`, with the cluster entry the new kubeconfig names. It keeps each one's token, so `flai kluster env` and `exec` recover without a new deploy. It copies each one into its story's agent copy when the story has a record, as a record's write does. One it cannot write is named in the job's output, with deploying it again as the remedy, and fails nothing. The output says how many it wrote, and never a token.
  - **Where.** A deploy, a teardown, and a promotion heal once they hold the project's job lock, whether flai serve, the dashboard, or `flai kluster` runs them. `Cluster.Ready`, which the dashboard asks before it starts a job, still checks only that the file exists. flai serve's checks job heals before a checks run against a story's namespace, as [flai serve](#flai-serve-s-0579) says.
  - **Its failure.** A heal that cannot write the kubeconfig again fails the job before its first step, naming the error and `flai kluster up`.

What flai keeps, all under `.flai-cache/kluster/`:

| Path | What it holds |
|------|---------------|
| `kubeconfig` | The cluster's kubeconfig |
| `agents/s-nnnn.kubeconfig` | A story's namespace's own kubeconfig, held to the namespace, which its deploy writes and its teardown removes (S-0763), as [the namespace's own kubeconfig](#the-namespaces-own-kubeconfig-s-0763) says |
| `deployments/<namespace>.json` | The namespace's record: its commit, the outcome and times of each step, and their logs |
| `logs/<namespace>/<step>.log` | Each step's output in the namespace's last job, which `flai kluster log` prints, and `images`, or `images-<name>` per component, the lists the builds wrote |
| `job.lock`, `job.json` | The project's job lock, and the job that holds it |
| `state/<namespace>/` | The namespace's state folder, `FLAI_KLUSTER_STATE` |
| `main/` | A worktree of main's head, where a promotion builds and deploys |
| `refusals.json`, `refusals.lock` | The deploy requests flai serve refused for `kluster.agent_namespaces`, the 10 newest, newest first, and the lock their writes take (S-0663), as [the limit](#the-limit-s-0660) says |

## The `kluster:` block

The block in `system-flow.yaml` is optional. Without it, flai runs no cluster for the project. Turning the `kluster` host action on gives a project with no block one, as [the `kluster` host action](#the-kluster-host-action) says ([ADR-0259](../adrs/0259-enabling-kluster-on-a-project-with-no-kluster-block-writes-one-naming-only-its.md)):

```yaml
kluster:
  config: kluster.yaml
```

with `kluster.yaml` at the repository root, written when absent and kept when there:

```yaml
name: <the manifest's name as a DNS label>-local
provider: k3d
profile: spire
```

A full block, such as authstar's:

```yaml
kluster:
  config: integration/kluster.yaml
  namespace: authstar
  build: [scripts/kluster-build.sh]
  deploy: [scripts/kluster-deploy.sh]
  teardown: [scripts/kluster-teardown.sh]
  timeout: 30m
```

| Key | Required | Default | Meaning |
|-----|----------|---------|---------|
| `config` | yes | none | The kluster config file, from the repository root |
| `namespace` | no | the manifest's `name` as a DNS label | The default namespace, which main deploys into |
| `build` | no | none: nothing is loaded | Builds the images and lists their references in the file `FLAI_KLUSTER_IMAGES` names |
| `components` | no | none: `build` builds, or nothing is loaded | In place of `build`: a list of components, each a `name`, a DNS label unique in the list, and its own `build`, an argument list, run one at a time as the steps `build-<name>` |
| `deploy` | no | none: the cluster comes up and goes down, and flai deploys nothing | Makes the namespace's settings in the shared services, applies the project's manifests into the namespace, and waits for their rollouts |
| `teardown` | no | none: flai deletes only the namespace | Removes what `deploy` made outside the namespace |
| `timeout` | no | `30m` | The most one job may take, a Go duration |
| `agent_namespaces` | no | `2` | The most stories in progress that hold a namespace at once, from deploys their agents asked for; `0` turns deploys before review off. Stories in review do not count. [ADR-0292](../adrs/0292-a-story-s-agent-asks-flai-serve-to-deploy-check-and-tear-down-its-own-story-s.md) §4, built by S-0660; [project-manifest.md](project-manifest.md) and the [settings index](../../docs/operators/settings.md#project-manifest) list it |

A project that builds several images names one build per component instead of `build` ([ADR-0263](../adrs/0263-a-kluster-block-may-list-components-each-built-as-its-own-step-with-its-own-log.md)):

```yaml
kluster:
  config: kluster.yaml
  components:
    - name: api
      build: [scripts/build.sh, api]
    - name: web
      build: [scripts/build.sh, web]
  deploy: [scripts/kluster-deploy.sh]
```

A block names `build` or `components`, not both.

Each command is an argument list, run as it stands, never through a shell, as the manifest's `tests` are. It runs in the checkout being deployed, with the variables below in its environment. A command that exits other than 0 fails its job. `deploy` is idempotent: a second deploy into the same namespace, at a new commit, updates it in place.

- A block with no `deploy` is a project whose deploys are not set up yet ([ADR-0259](../adrs/0259-enabling-kluster-on-a-project-with-no-kluster-block-writes-one-naming-only-its.md), replacing ADR-0254's `deploy` required). `flai serve` deploys and promotes nothing for it, and `flai kluster deploy` and `promote` refuse it.
- Each key is a setting `flai manifest set` writes, `kluster.config` to `kluster.timeout`, the commands as JSON argument lists such as `["scripts/kluster-deploy.sh","--wait"]`, `[]` to unset one, and `kluster.components` as a JSON list such as `[{"name":"api","build":["scripts/build.sh","api"]}]`, `[]` to unset it, written into the block as a YAML list. The setup form both Ops pages show writes them through `settings.manifest`, under the `settings` host action, since the commands run on the host as the operator.
- The config file `kluster.config` names is read and saved from the Klusters page through `file.get` and `file.save` ([ADR-0147](../adrs/0147-the-dashboard-reads-and-saves-a-text-file-that-is-not-markdown-through-file-get.md)), whatever `settings` says: it names a profile and addons, not a command.

## The namespaces

| Namespace | Who deploys into it | Name | Prefix |
|-----------|---------------------|------|--------|
| A story's | The story, while in a state whose `runs:` names the deploy, review on the baseline (S-0810), and while in progress when its agent asks (ADR-0292, S-0660) | Its ID in lower case, with the zero padding: `s-0576` | `s0576_`: the namespace without hyphens, then an underscore |
| The default | Main, on each acceptance | `kluster.namespace`, such as `authstar` | Empty, so main keeps the names the profile made |

- `flai check` reports a default namespace that is not a DNS label, or that has a story namespace's form, `s-` and digits.
- A story's namespace lives from its first deploy, in progress or in review, until the story is accepted, cancelled, or moved back to ready or backlog, or its agent or the operator tears it down (ADR-0292, S-0660). `kluster.agent_namespaces` bounds how many stories in progress hold one.
- The prefix is for the names a namespace makes in shared services, such as databases: `s0576_tower`.
- What a story owns in the shared services is the project's to make and remove: its RabbitMQ vhost and user, its databases, its signet bundles and policies, its keys and tokens, and its tenant where the project has tenants, as authstar has. `deploy` makes them from the namespace and the prefix, and `teardown` removes them. flai does not know them.
- A project's Kubernetes manifests and scripts take the namespace as a parameter, with the default namespace as its default, and never name it as a constant. authstar's manifests still name `authstar`, which S-0575 renamed with `sed`; that is authstar's to change.

## The steps and their variables

A deploy is the first three steps, and a teardown the fourth:

1. **Build.** `build` builds the project's images in the checkout and writes each reference, one a line, to `FLAI_KLUSTER_IMAGES`. With `components`, each component's build is a step of its own, `build-<name>`, in the list's order, with its own log and its own images file, and `FLAI_KLUSTER_COMPONENT` set to its name. A failed build stops the deploy, and the steps after it are recorded `skipped`.
2. **Load.** flai loads each listed image into every node of the cluster: `docker save -o` into a temporary file, which is then fed to `docker exec -i <node> ctr -n k8s.io images import -`, for each container labelled `k3d.cluster=<name>` with `k3d.role` `server` or `agent`. Once kluster has an image import, flai calls that instead.
3. **Deploy.** `deploy` makes the namespace's settings and applies the manifests, with the images tagged `FLAI_KLUSTER_TAG`. For a story's namespace, once `deploy` passes, flai writes the namespace's own kubeconfig within the same step and its log (S-0763), as [the namespace's own kubeconfig](#the-namespaces-own-kubeconfig-s-0763) says; a failure to write it fails the step. The default namespace gets none.
4. **Teardown.** `teardown` removes the namespace's settings in the shared services; then flai deletes the namespace with `kubectl delete namespace --wait`. A namespace already gone is torn down. When both pass, flai removes the namespace's record, state folder, logs, own kubeconfig, and, since S-0834, [the agent's copy](#the-agents-copy-s-0834).

A story's namespace runs with its branch's `kluster:` block, whole (S-0890, [I-0447](../issues/I-0447-flai-kluster-deploy-builds-and-loads-the-main-checkout-s-kluster-components-not.md); the operator's answer on TH-1382). The branch controls how its namespace is configured, built, deployed, torn down, and timed out, so a story that adds a component, or changes how it deploys, deploys it before acceptance.

- **A deploy.** A story's deploy, from every entry point, reads `system-flow.yaml` at the commit it deploys, with `git show <commit>:system-flow.yaml` in the story's worktree (`Cluster.AtCommit`, `manifest.ReadKluster`). It runs with that block's `build` or `components`, `deploy`, and `timeout`, and with the cluster name, provider, and profile its `config` file names at that commit (`manifest.ParseKlusterConfig`). Main's block must still name a block and its cluster must have a kubeconfig, or the deploy is refused as before.
- **Refusals.** A manifest at the commit that git cannot show or that does not parse, one with no `kluster:` block, one whose block `flai check` would fault under `manifest.kluster` but for its config file, and a config file that cannot be read or names no cluster each refuse the deploy before it starts, naming the commit and each fault; nothing is recorded.
- **A teardown.** A story's teardown runs with the block of the commit its namespace's record names, the one it was deployed with, read in the story's worktree, or in the main checkout once the worktree is gone. When that block cannot be read, it tears down with main's block and says so in its output, so a namespace can always be removed.
- **The dashboard's bound.** The dashboard bounds its deploy and teardown jobs by the `timeout` of that same commit's block (`klusterBound`), so its bound is never shorter than the job's own.
- **What stays main's.** A promotion, and so the default namespace, runs with main's block. `kluster.agent_namespaces` is counted across every story in progress when a deploy is asked for, from main's block, and the checks a review's checks run gets are main's (ADR-0341).

Every command, and a checks run against a namespace, gets these variables. No placeholder is replaced in their arguments.

| Variable | A story's namespace | The default namespace |
|----------|---------------------|-----------------------|
| `FLAI_STORY` | `S-0576` | empty |
| `FLAI_KLUSTER_NAME` | The cluster's name, such as `authstar-integration` | The same |
| `FLAI_KLUSTER_NAMESPACE` | `s-0576` | `authstar` |
| `FLAI_KLUSTER_PREFIX` | `s0576_` | empty |
| `FLAI_KLUSTER_COMMIT` | The story branch's head, the whole hash | Main's head |
| `FLAI_KLUSTER_TAG` | `s-0576-` and the head's first 12 hex digits | `main-` and the head's first 12 hex digits |
| `FLAI_KLUSTER_IMAGES` | A build only: the file it lists its images in, `logs/<namespace>/images` for `build` and `logs/<namespace>/images-<name>` for a component | The same |
| `FLAI_KLUSTER_COMPONENT` | A component's build only: the component's name | The same |
| `FLAI_KLUSTER_STATE` | `.flai-cache/kluster/state/s-0576` | `.flai-cache/kluster/state/authstar` |
| `KUBECONFIG` | flai's kubeconfig for the cluster | The same |
| `FLAI_KLUSTER_CONTEXT` | `k3d-` and the cluster's name | The same |

- `FLAI_KLUSTER_STATE` is where `deploy` keeps what the checks need, such as a namespace's operator tokens. It is git-ignored, holds only values that work against the local cluster, and is deleted after the teardown.
- flai gives no shared service's address. The project's scripts know their profile's.
- A story's agent gets the same variables for its own namespace from `flai kluster exec` (S-0763), at the commit the namespace's record names, but for `FLAI_KLUSTER_IMAGES` and `FLAI_KLUSTER_COMPONENT`, which only a build gets, and with `KUBECONFIG` the namespace's own kubeconfig in place of flai's ([ADR-0292](../adrs/0292-a-story-s-agent-asks-flai-serve-to-deploy-check-and-tear-down-its-own-story-s.md) §2, `Cluster.AgentEnv`). `flai kluster env` prints them (S-0661), as [Commands](#commands-s-0577-s-0578) says. Where `exec` and `env` read [the agent's copy](#the-agents-copy-s-0834), `KUBECONFIG` and `FLAI_KLUSTER_STATE` name the copy's kubeconfig and state folder (S-0834).
- A checks run the agent asks for with `kluster_checks` gets the variables a review's checks run gets, with flai's whole kubeconfig (S-0661), as [what the review checks see](#what-the-review-checks-see) says.

## What happens when

While the `kluster` host action is on for a project with a `kluster:` block that names a `deploy`, `flai serve` runs these jobs, with no model. With no `deploy` it runs only the teardowns. The table is [ADR-0292](../adrs/0292-a-story-s-agent-asks-flai-serve-to-deploy-check-and-tear-down-its-own-story-s.md) §3's, which replaces ADR-0254 §5's; its last column says what is built and, for each row that is not, what flai does until the story named builds it:

| When | Job | Where it runs | Built |
|------|-----|---------------|-------|
| The agent asks for a deploy, its story in progress with no namespace, under `kluster.agent_namespaces` | Deploy: the namespace is made | The story's worktree, at its head | Yes (S-0660) |
| The agent asks for a deploy, its story's namespace there | Deploy again, in place | The story's worktree, at its head | Yes (S-0660) |
| The agent asks for a checks run, its story's namespace deployed at its head | Checks run against the namespace as deployed | The story's worktree | Yes (S-0661) |
| The agent asks for a teardown | Teardown | The story's worktree | Yes (S-0660) |
| A story in progress gains commits, and its agent asks nothing | None: the namespace stays at the commit it was deployed at | Nowhere | Yes |
| A story enters a state whose `runs:` names `deploy`, review on the baseline, its namespace's deploy passed at its head, and its checks too while `checks` is on and the state names them | None: those stand as the state's, and the state job's cluster steps pass with them | Nowhere | Yes (S-0660); at the head as **At the head** below says since S-0662; in any such state since S-0810 |
| A story enters such a state otherwise: no namespace, a commit not at the head, a record git cannot judge, or a failure | The state job rebases the branch onto main and runs the state's suites; then the deploy, then the checks when the state names them, or the checks run alone when only they have not passed at the head | The story's worktree, at the head the job left | Yes, the deploy and its checks; the checks run alone since S-0835 ([I-0362](../issues/I-0362-flai-serve-s-review-pass-deploys-again-a-story-in-review-whose-deploy-passed-at.md)) |
| A story enters a state whose `runs:` names `checks` and no `deploy` | A checks run against its namespace, when the namespace is deployed at the head with a deploy that passed; otherwise the job's checks step is skipped | The story's worktree | Yes (S-0810) |
| A story enters a state whose `runs:` names no cluster step, or that gives no `runs:` | None | Nowhere | Yes (S-0810) |
| A story in a state whose `runs:` names `deploy` gets a new head | Deploy again, in place | The story's worktree, at its new head | Yes |
| A story leaves such a state, sent back by a failure along the state's send-back transition, review to in-progress on the baseline, or moved by anyone | None: the namespace stays | Nowhere | Yes: by a failure since S-0694, by anyone else since S-0660; out of any such state since S-0810 |
| A story moves back to ready or backlog | Teardown | The story's worktree, or the main checkout when it is gone | Yes |
| A story is cancelled, from any column | Teardown | The story's worktree, or the main checkout when it is gone | Yes |
| A story is accepted | Teardown of its namespace, then a promotion | The teardown as above; the promotion in `.flai-cache/kluster/main` | Yes |
| A job finds the cluster absent | Bring the cluster up first | The main checkout | Yes, for the deploy a state's `runs:` starts and for a request (S-0660) |

- **Where the cluster runs** (S-0810, [ADR-0312](../adrs/0312-a-tier-belongs-to-a-suite-and-the-workflow-file-names-the-suites-a-transition.md) §4). The deploy and the checks of a story's entry run only in a state whose `runs:` names them, as `kluster: [deploy, checks]`, and in no other state, whatever its kind. The baseline names them on review alone, so the baseline's stories are deployed on entering review, as before S-0810. A workflow file that gives none of ADR-0312's keys runs the baseline's review runs on each state an acceptance leaves from (`workflow.StateRuns`). The deploy and the checks are the last steps of the state job, which runs on entering such a state, as [what a state's runs starts](workflow.md#what-a-states-runs-starts-s-0810) says. The job rebases the branch onto main first. So with a cluster configured, entering review on the baseline now rebases the branch before the deploy.
- **The job's cluster steps wait for the pass.** The kluster pass, not the job, deploys and checks. The pass waits while the story's state job for its entry still rebases or runs suites, so it deploys the head the job left. The job's deploy and checks steps wait for what the pass records at that head, and pass or fail with it. Only the pass sends a cluster failure back, once, with its own thread, as [a failed deploy holds the story](#a-failed-deploy-holds-the-story) says. A step the job waits on fails at the job's time limit, or when the story leaves the entry first.
- **The checks alone** (S-0835, `kluster.ReviewNeeds`). The pass judges each story in such a state by what its namespace's record needs at the head: nothing, the checks alone, or a deploy. When the deploy passed at the head and the checks are on and named, but no checks run passed there, because it failed, never ran, or ran at a commit not at the head, the pass queues a checks run alone against the namespace as deployed, and deploys nothing, as ADR-0292 §3's row says. So a story whose agent's deploy passed and whose agent's checks failed, or ran with the checks off, is checked again in review, not built and deployed again. The job's deploy step passes with the record, and its checks step waits for the pass's run. A checks run alone is tried once per head in a state, as a deploy is: one that is refused is not queued again at that head until the story is back from a send-back or gets a new head. One that flai serve's own stop cuts is queued again at the same head after the restart, as [a failed deploy holds the story](#a-failed-deploy-holds-the-story) says. One that fails sends the story back with the checks' thread, as a failed checks run after a deploy does.
- **A skipped step never holds the story** (ADR-0312 §5). The job skips a cluster step, and records why, when the manifest has no `kluster:` block, the block names no `deploy`, or the `kluster` host action is off. It skips it too when no agent namespace is available: the story is in a state of the `active` kind, has no namespace record, and `kluster.agent_namespaces` is 0 or every namespace it allows is held. A story in any other state, review on the baseline, always has one (ADR-0292 §4). It skips the checks when the `checks` host action is off or no checks are named. A skipped deploy skips the checks. A project with no cluster, such as system-flow, runs nothing on entering review: the baseline's review runs only the cluster's steps, so the job skips them, rebases nothing, and sends nothing back.

- **At the head**, decided by ADR-0292 §3 and built by S-0662 (`kluster.AtHead`, `flai/internal/kluster/evidence.go`). A record's commit is at the story branch's head when it is the head, or when it is in the head's history and every path that differs between them, as `git diff --name-only --no-renames <commit> <head>` lists it in the main checkout, is under the manifest's `design`, `docs`, and `wip` folders, each the layout's folder or its key when the layout names none. The diff is the net change, so a path changed and changed back does not count. A commit not in the head's history, as after a rebase or a reset, is not at the head. A judgement that is not at the head says why, naming up to five of the paths outside the folders. Only a diff git cannot take is an error. So a namespace deployed and checked before the issues its close-out commits under `design/issues` still stands at the head.
- **Where it holds.** The review row above, the acceptance gate and the merge queue's eligibility, the move to review's warnings, the close-out's `kluster` step, `item_get`, the review page, and the orchestrator's evidence, as [what is recorded and read](#what-is-recorded-and-read-s-0660-s-0661-s-0662) says. Three reads keep the exact head: `KlusterEnv`, which gives `flai kluster env`, `exec`, and `flai checks` the namespace's variables; the gate of a checks request a story's agent makes (`klusterEnvWhy`); and the answer from the record to a request for a story in review (`passedAt`). So a checks request after a docs commit is refused until the agent deploys again. The checks the pass runs alone take the record at the head as `kluster.AtHead` judges it (S-0835), so a namespace deployed before the close-out's commits under `design/issues` is checked where it stands; the run is recorded at the record's commit.
- **A send-back needs no case of its own** (S-0660). A namespace stays while its story is in progress, whoever moved it there, so the kept namespace of a send-back is the ordinary case. A deploy and its checks that pass at the head resolve the send-back's threads, whether the agent or the review asked for them.
- **The namespace's own kubeconfig follows the jobs** (S-0763). Each deploy into a story's namespace whose deploy step passes, the agent's, the review's, or one from a shell, writes it anew with a new token, and each teardown that passes removes it. A promotion writes none.

- A promotion builds, loads, and deploys main's head into the default namespace. There `deploy` replaces what the profile deployed. Promotions queued behind one another run once, at main's newest head.
- Jobs run one at a time per project, in the order their causes came.
- A story never deployed is not torn down.
- `flai serve` never takes the cluster down.
- The close-out and `flai verify` run nothing on the cluster. Since S-0662 their `kluster` step reads the namespace's record against the head, keeps it in the report, and fails only on a deploy or checks run that failed at the head, as [the close-out's `kluster` step](#the-close-outs-kluster-step-s-0662) says.

## Deploys a story's agent asks for (ADR-0292)

[ADR-0292](../adrs/0292-a-story-s-agent-asks-flai-serve-to-deploy-check-and-tear-down-its-own-story-s.md) decides it and gives the reasons. S-0660 built the deploy and teardown requests, the limit, the `kluster` event, and the guard's rules for them. S-0763 built the namespace's own kubeconfig, `flai kluster exec` and `log`, and the guard's rules for them. S-0661 built the checks request, `flai kluster env`, and the guard's rules for them. S-0662 built what the move to review, the close-out, `item_get`, the review page, and the orchestrator's acceptance read of the namespace, and the pack's commands. S-0834 built [the agent's copy](#the-agents-copy-s-0834) and its readers in a story's container ([ADR-0319](../adrs/0319-flai-copies-a-story-namespace-s-record-step-logs-state-and-kubeconfig-into-the.md)). Each part not built names the story that builds it.

### The requests (S-0660, S-0661)

A story's agent asks flai serve for a job on its own story's namespace, as it asks for the close-out ([ADR-0229](../adrs/0229-the-close-out-runs-as-a-flai-serve-job-the-story-s-agent-asks-for-with-the.md)):

| Request | MCP tool | On the host | Built |
|---------|----------|-------------|-------|
| Deploy at the branch's head: build, load, deploy, then the checks while `checks` is on | `kluster_deploy` | `flai kluster deploy S-nnnn --job` | Yes (S-0660) |
| Run the checks again against the namespace as deployed | `kluster_checks` | `flai checks run S-nnnn --job` | Yes (S-0661) |
| Tear the namespace down | `kluster_teardown` | `flai kluster teardown S-nnnn --job` | Yes (S-0660) |

- **The request file** (`flai/internal/kluster/request.go`). The tool or the command writes `S-nnnn.<kind>.request.json` under the main checkout's `.flai-cache/kluster/requests/`, `<kind>` `deploy`, `checks` (`kluster.KindChecks`, S-0661), or `teardown`. It names the story, the kind, the agent that asks (`FLAI_AGENT`), and the time. flai serve takes it by renaming it `S-nnnn.<kind>.taken.json`, and answers in `S-nnnn.<kind>.answer.json`. The asker waits at most ten seconds for the take, and ten more for the answer. A request not taken in ten seconds is withdrawn, and the asker is told flai serve is not running. The agent cannot run the job itself. A story's container does not mount `requests/`, so there the commands write the request in the story's agent cache folder, as [a container's requests](#a-containers-requests-s-0849) says.
- **The answer.** flai serve looks for requests every second, beside the minute's looks, and answers each at once. The answer has the job's id, such as `S-0660-deploy-20261113T073353Z`, `job_kind`, the job's kind, the request's kind, the story, `ahead`, the jobs that run or wait before it, `started`, whether this request queued it, and `log`, the namespace's log folder, or for a checks request the folder of the checks runs' logs. `job_kind` differs from the request's kind when a job of the story that waits or runs answers a request of another kind. A deploy that answers a checks request runs the checks as its tail, so `log` is still the checks runs' log folder. An answer that names no job, from the record, a refusal, or a held request, has no `job_kind`. A refusal has `reason` instead, saying why and what to do, and nothing is queued.
- **Its own story only.** The story is the session's own: `FLAI_STORY`, else the story in an agent name `agent-S-nnnn`. The tool takes it when `story` is left out, and refuses another. The command refuses another before it asks. A session with no story of its own, such as the operator's shell, names the story.
- **In progress.** A story in review is answered with the job of the story that waits or runs, or from its record when its deploy passed at its head exactly, its checks too while `checks` is on: `recorded` true, with the record's commit and outcome, and nothing queued. A checks request is answered from the record only when its checks passed there too, whatever `checks` says, with the checks run's commit, outcome, and log. Otherwise a deploy or checks request for it is refused, saying the review deploys it at each new head and runs its checks once the deploy passes. A teardown request for a story in review is refused: its namespace is the review's evidence. A story in any other column, or archived, is refused, saying to move it to in-progress.
- **At a committed head.** A request is refused while the worktree has uncommitted changes to tracked files, naming at most ten of them: commit first. It is refused for a story with no worktree, naming `flai stream open`. The job builds the branch's head and records it.
- **Gated.** A request is refused while the manifest has no `kluster:` block or the `kluster` host action is off, naming `flai serve enable kluster` as the operator's. A deploy or checks request is refused while the block names no `deploy`, saying deploys are not set up yet. A deploy request is refused while `kluster.agent_namespaces` is 0. A checks request is refused while the `checks` host action is off, naming `flai serve enable checks` as the operator's, and while no checks are named, naming `flai serve checks set` or the manifest's `checks:` (S-0661). These refusals tell the agent to say in the story's Notes which criteria it could not verify, and why.
- **Nothing to tear down.** A teardown request for a namespace with no record is refused.
- **Nothing deployed to check** (S-0661, `klusterEnvWhy`). A checks request is refused while the namespace is not deployed at the story branch's head with a deploy that passed: never deployed, its last deploy failed, or deployed at another commit. The refusal says which, and says to deploy first with `flai kluster deploy S-nnnn --job` or `kluster_deploy`, which runs the checks once the deploy passes. A checks request is not counted against `kluster.agent_namespaces`: it needs a namespace the story holds already.
- **One job per story** (`klusterPass.answerRequest`). A request while a job of the story runs, or waits with another kind or at the same head, is answered with that job's id and kind, `started` false, and queues nothing. A checks request while any job of the story waits or runs is answered with that job. A checks request for a story in review while its deploy waits or runs is answered with the deploy, `job_kind` `deploy`. A deploy request at a newer head takes the place of the deploy waiting, in its place in the queue. A request runs whatever the pass's rule that a head is tried once says, and writes nothing to what the pass tried.
- **Queued in the one queue.** The job waits in the project's one queue, behind review deploys, teardowns, and promotions, which wait behind it in turn. It brings the cluster up first when it finds it absent. A deploy builds every component, as a review deploy does.

### The limit (S-0660)

- `kluster.agent_namespaces`, default 2, is the most stories in progress that hold a namespace at once. 0 turns deploys before review off. [project-manifest.md](project-manifest.md) and the [settings index](../../docs/operators/settings.md#project-manifest) list it. `flai manifest set kluster.agent_namespaces` writes it, and `flai check` reports a value that is not a whole number of 0 or more as `manifest.kluster`. The dashboard's setup form, on the Klusters page and the Deployments page's Setup pane, shows it below the timeout and saves it through `settings.manifest` (S-0830).
- A story in progress holds a namespace when its namespace has a record, or when a deploy its agent asked for waits or runs.
- Stories in review do not count, and their deploys are never refused for the limit.
- The limit makes no namespace and tears none down: a story sent back from review keeps its namespace whatever the count. A request for a story whose namespace has a record is never over it, and neither is a teardown.
- A deploy request for a story with no namespace, over the limit, is refused at once. The refusal names the limit and each other story in progress that holds a namespace, with its record's commit and start, or its waiting deploy's head, asker, and time. It is not queued: a namespace frees only when its story is accepted, cancelled, moved back to ready or backlog, or torn down.
- **The refusal is kept** (S-0663, `klusterPass.refuseOverLimit`). flai serve keeps each refusal for the limit in `.flai-cache/kluster/refusals.json` of the main checkout (`kluster.KeepRefusal`): its `story`, `by`, the agent that asked, `at`, `limit`, the limit then, and `reason`, the refusal's words. It keeps the 10 newest (`kluster.RefusalsKept`), newest first, and writes the file whole under `refusals.lock`. A refusal it cannot keep is logged as a warning, and refused all the same.
- **The count is shown** (S-0663, `kluster.List`). `flai kluster deployments`, `kluster.deployments`, and the Deployments page count the stories in progress that hold a namespace against the limit, by the rule above, and list the refusals kept. A deploy of a story in progress the operator asks for from the Deployments page is a request like an agent's, so it counts and is refused over the limit too, as [the host methods](#the-host-methods) say.

### What the agent runs against its namespace (S-0660, S-0661, S-0763)

- **The project's checks, through flai serve.** The checks run after a passing deploy the agent asked for is the review's, with the namespace's variables and flai's whole kubeconfig, in the same job. Its outcome goes in the namespace's record as `checks_commit` and `checks_outcome`. A run that does not pass ends the job `failed` at the step `checks`.
- **The checks alone, through flai serve** (S-0661, `klusterPass.checksJob`). `kluster_checks` and `flai checks run S-nnnn --job` run the checks again against the namespace as deployed, with no build or deploy, in a job of their own in the one queue, after the jobs ahead. The job runs through the same code as the review's checks run (`klusterPass.runChecks`), with the namespace's variables and flai's whole kubeconfig ([ADR-0292](../adrs/0292-a-story-s-agent-asks-flai-serve-to-deploy-check-and-tear-down-its-own-story-s.md) §2). When it starts it asks again that the `checks` action is on, checks are named, and the namespace is deployed at the head, and ends `refused`, running nothing, otherwise. Its outcome and log go in the namespace's record as `checks_commit`, `checks_outcome`, and `checks_log`. A run that does not pass ends the job `failed` at the check it stopped at, with that check's exit code.
- **Its own commands** (S-0763). `flai kluster exec S-nnnn -- <command>` runs a command in the story's worktree with the namespace's variables and its own kubeconfig, and `flai kluster log S-nnnn --step <step>` prints a step's log, as [Commands](#commands-s-0577-s-0578) says. The agent runs its project's own tests, `kubectl get`, `kubectl logs`, or a port-forward through `exec`. Both are reads of flai's state, open while the namespace has a record, a failed one included, for diagnosis.
- **The variables for its own commands** (S-0661). `flai kluster env S-nnnn` prints the variables `exec` runs a command with, as `export NAME='value'` lines sorted by name and quoted for sh and zsh, or, with `--json`, one object, as [Commands](#commands-s-0577-s-0578) says. The guard refuses a story's agent a line with `$`, as one not written plainly, so the agent writes them to a file and sources it on the same line, `flai kluster env S-nnnn > /tmp/s-nnnn.env && . /tmp/s-nnnn.env && <command>`, or runs the command with `exec`. `eval "$(flai kluster env S-nnnn)"` is for the operator's shell.
- **Reads.** `flai kluster deployments` and `flai kluster status` are open to every agent: `flai guard` lists both in `cliReads`, its table of the flai commands a sub-agent may run, so every sub-agent and every strategic role reads them, where until S-0829 a sub-agent's call fell through to the generic refusal (I-0355). `flai kluster log`, `exec`, and `env` read the main checkout's `.flai-cache/kluster` on the host. In a story's container, which does not mount it ([agent-adapters.md](agent-adapters.md)), they read the story's copy and the kluster config in the story's worktree, as [the agent's copy](#the-agents-copy-s-0834) says ([ADR-0319](../adrs/0319-flai-copies-a-story-namespace-s-record-step-logs-state-and-kubeconfig-into-the.md), S-0834). A container's agent asks for deploys, checks runs, and teardowns with the MCP tools `kluster_deploy`, `kluster_checks`, and `kluster_teardown`, or with `--job` from its shell, which asks through the story's agent cache folder, as [a container's requests](#a-containers-requests-s-0849) says.
- **What `flai guard` lets through** (`klustering` and `klusterTool` in `flai/internal/guard/guard_rules.go`). A story's agent, its story from `FLAI_STORY` or its name `agent-S-nnnn`, served or not, with no role, may run `flai kluster deploy S-nnnn --job` and `flai kluster teardown S-nnnn --job` for its own story. The flags after the subcommand may stand in any order and form: `--job`, `--job=true`, `--json`, `--yes`, `--wait 5m`, `--wait=5m`. flai's own flags may stand before `kluster`, such as `--config c.json`. So may `--wait 5m`, which flai reads wherever it stands, so the guard reads `flai --wait 5m kluster deploy S-nnnn` as the deploy it runs. The line may run flai through `scripts/flai.sh` or a path, after `cd <dir> &&`, or in `bash -c`. It may call `kluster_deploy` and `kluster_teardown` with no story or its own.
- **What `flai guard` lets through of the checks request** (S-0661, `checking` and `klusterTools` in `flai/internal/guard/guard_rules.go`). A story's agent, as above, may run `flai checks run S-nnnn --job` for its own story, in the forms `deploy --job` takes, and call `kluster_checks` with no story or its own. `flai checks run` with no `--job` in any form is no request, and the guard holds it as it did before.
- **What `flai guard` refuses the story's agent.** A request for another story, for none, or for two. A request not written plainly: a line with `$`, a backtick, a brace, a glob (`*`, `?`, `[`, `]`), `~`, or a backslash, since the shell could expand one into `--job=false`; the refusal says to write it as `flai kluster <kind> S-nnnn --job` in a Bash call of its own, or call the tool. `--job` set false by its last form, such as `--job --job=false`, or after `--`. `--job` or `--wait` between `kluster` and the subcommand, where flai would read the flag as taking the next word. `deploy` and `teardown` without `--job`, and `up`, `down`, and `promote` in any form. The tools for another story. The same holds for `flai checks run S-nnnn --job` (S-0661): another story, none, or two, a line not written plainly, `--job` left false, and a flag between `checks` and `run`, each refused, saying to write it as `flai checks run S-nnnn --job` in a Bash call of its own, or call `kluster_checks`.
- **What `flai guard` refuses everyone else.** Every sub-agent is refused every request, its parent's story included, by command and by tool, with the reason that the request is the story's agent's: it puts what it needs in its final message. Every other session flai serve started, the planner and the orchestrator among them, is refused the command as it is every `flai kluster` command that writes, and `flai checks run --job` as a session with no story of its own. The operator's own session runs the requests as it runs the writes.
- **What `flai guard` lets through of `env`, `exec`, and `log`** (S-0763, `env` since S-0661, `klusterReaches` and `reaching` in `flai/internal/guard/guard_rules.go`). A story's agent and its sub-agents, served or not, may run `flai kluster env S-nnnn`, `flai kluster exec S-nnnn -- <command>`, and `flai kluster log S-nnnn --step <step>` for their own story, as flai, `scripts/flai.sh`, or a path runs them, after `cd <dir> &&` or in `bash -c`, with flai's own flags before `kluster` and the command's own flags, such as `--step` and `--json`, in any order. What follows `exec`'s `--` may use the shell freely, as in `sh -c 'kubectl get pods -n $FLAI_KLUSTER_NAMESPACE'`. The operator's own session, with no story of its own, runs them for any story. A sub-agent's `exec` is let through its sub-agent rules (`reachOpen`), but a read-only sub-agent's is held to its no-writes rule: the command after `--` is read as the sub-agent's own, so `exec S-nnnn -- rm -rf build` is refused it as `rm -rf build` is.
- **What `flai guard` refuses of `env`, `exec`, and `log`.** For a story's agent or its sub-agents: another story's namespace, the default one, none, or two, a second `exec` inside the command the first runs included; a line not written plainly, with `$`, a backtick, a brace, a glob, `~`, or a backslash before the `--` where the command `exec` runs begins, or, with one after it, `kluster` more than once on the line, since the shell could expand one into another namespace; and a flag between `kluster` and the subcommand, where flai could read another subcommand. Each refusal says to write it as `flai kluster env S-nnnn`, `flai kluster exec S-nnnn -- <command>`, or `flai kluster log S-nnnn --step <step>`. For a session with no story of its own, the planner, the orchestrator, the analyzer, every other session flai serve started, and the operator's sub-agents: `env`, `exec`, and `log` for any story, saying to ask the operator on a thread or to put the need in the final message.
- **What `flai guard` refuses on every line** (S-0763, `klusterLine`, `runsKluster`, and `namesKubeconfig`). Every sub-agent, every session flai serve started, and every story's agent is refused the `kluster` program but `kluster status`, as a line's program, past assignments and wrappers such as `env`, `sudo`, `timeout`, and `xargs`, inside `sh -c` or another shell's `-c` script, `eval`, `find -exec`, and the command `flai kluster exec` runs; the refusal says to read the cluster with `flai kluster status` and run commands with `flai kluster exec`. They are refused too any shell line that names flai's kubeconfig for the cluster, `.flai-cache/kluster/kubeconfig`, whole or as the end of a path, in an argument, an assignment, or a flag's value. The operator's own session, with no story of its own, is refused neither. The API server's refusal through the namespace's kubeconfig is the boundary; these refusals keep an agent from reaching around it from its shell. A script the agent runs is not read by the guard, which is why the kubeconfig, not the guard, holds the namespace.

### The namespace's own kubeconfig (S-0763)

`flai/internal/kluster/agentconfig.go` makes it, [ADR-0292](../adrs/0292-a-story-s-agent-asks-flai-serve-to-deploy-check-and-tear-down-its-own-story-s.md) §2 decides it, and `flai kluster exec` gives it as `KUBECONFIG`.

- **When.** Within the deploy step of a deploy into a story's namespace, once the block's `deploy` passes. Its progress goes in the step's log, `deploy.log`, and a failure to make it fails the deploy step, naming what failed. A deploy again writes a new one, with a new token. The default namespace gets none.
- **The account.** flai runs `kubectl --context k3d-<name> --namespace s-nnnn apply -f -`, with flai's kubeconfig, for a ServiceAccount `flai-agent` in the namespace and a RoleBinding `flai-agent` binding it to the cluster's `edit` ClusterRole. So its token reads and changes what is in the namespace, and the API server refuses it anything in another namespace and anything cluster-wide.
- **The token.** `kubectl create token flai-agent --duration 24h`, with flai's kubeconfig, its last one-word line. It goes in the kubeconfig alone, never in a log.
- **The file.** `.flai-cache/kluster/agents/s-nnnn.kubeconfig`, written whole (`atomicfile`), readable by its owner alone (0600), in a folder of mode 0700. It holds the cluster entry flai's kubeconfig names for the context `k3d-<name>`, its server and certificate authority, a certificate authority file made absolute; one user, `flai-agent`, with the token; and one context, named `k3d-<name>` as `FLAI_KLUSTER_CONTEXT` says, its namespace the story's, and current.
- **Refusals.** No kubeconfig for the cluster, one with no context `k3d-<name>`, no cluster for it, or no server, and no `kubectl` on `PATH`, each fail the step, saying what to do.
- **The teardown** removes it with the record, the state folder, and the logs, once the teardown passes. A failed teardown keeps it.
- **The copy** (S-0834). Each write of the namespace's record copies the kubeconfig into the story's agent cache folder, its certificate authority file written into it as `certificate-authority-data`. In a container off the host's network, `env` and `exec` give a second kubeconfig that names the API server at the host. A passing teardown removes both. [The agent's copy](#the-agents-copy-s-0834) says how.
- **A failed deploy.** A deploy that failed before its deploy step passed leaves the last kubeconfig, or none. `flai kluster exec` runs all the same and says on standard error that the namespace has no kubeconfig yet when the file is absent.

### The agent's copy (S-0834)

[ADR-0319](../adrs/0319-flai-copies-a-story-namespace-s-record-step-logs-state-and-kubeconfig-into-the.md) decides it and gives the reasons, and `flai/internal/kluster/agentcopy.go` writes it. A story's container mounts the story's agent cache folder, `.flai-cache/agents/S-nnnn`, and nothing of `.flai-cache/kluster`, which holds flai's kubeconfig for the cluster and every namespace's token ([agent-adapters.md](agent-adapters.md)). So flai copies the story's namespace into the cache folder, in the layout of `.flai-cache/kluster`, and the agent's commands read it there. It closes [I-0361](../issues/I-0361-flai-kluster-exec-and-log-read-flai-cache-kluster-which-a-story-s-agent-in-a.md).

What `.flai-cache/agents/S-nnnn/kluster/` holds:

| Path | What it holds |
|------|---------------|
| `deployments/s-nnnn.json` | The namespace's record, as the main checkout's; its steps' `log` and its `checks_log` name the main checkout's paths |
| `logs/s-nnnn/` | The namespace's step logs, `<step>.log`, and the builds' image lists |
| `state/s-nnnn/` | The namespace's state folder |
| `agents/s-nnnn.kubeconfig` | The namespace's own kubeconfig, its certificate authority file written into it as `certificate-authority-data`, so it names no file outside the copy |
| `agents/s-nnnn.container.kubeconfig` | The kubeconfig `env` and `exec` write in a container off the host's network, below; no job writes it |

- **When.** Each time flai writes the namespace's record: each step's start and end, the job's end, and a checks run's outcome (`kluster.RecordChecks`). That holds whoever runs the job, flai serve or the operator's `flai kluster`, and whatever the story's harness, so an agent restarted in a container finds the copy. A step's log is not followed while the step runs: the agent waits for the job's `kluster` event and reads the log then.
- **How.** Files are written whole (`atomicfile`), 0600, in folders of mode 0700. A file whose size and modification time match the source's is not written again, so a write copies only what changed. What the main checkout no longer holds leaves the copy. Links and other special files are not copied.
- **Only the story's namespace.** Nothing of another namespace or of the cluster's kubeconfig is copied. The default namespace has no copy. The checks run's own log, under flai serve's checks folder, is not copied.
- **A failed copy** fails nothing: the main checkout's files stay the evidence, and the next write of the record copies again. The failure is noted in the step's log.
- **Removal.** A teardown that passes removes the copy whole, with the record, the state folder, the logs, and the kubeconfig. A failed teardown keeps it.
- **The readers** (`kluster.AgentFolder`, `kluster.NewOr` in `flai/internal/kluster`). `flai kluster log`, `env`, and `exec` read the main checkout's `.flai-cache/kluster` when that folder is there, as on the host, and otherwise the copy. `env` and `exec` read the kluster config from the main checkout's root, and otherwise from the story's worktree, which tracks it. With the copy read, `KUBECONFIG` names the copy's kubeconfig and `FLAI_KLUSTER_STATE` the copy's state folder. A command that writes under that state folder writes only the copy, which the next job writes again. `log --json` gives `log` as the path from the main checkout's root. On the host nothing changes.
- **The API server's host** (`flai/internal/harness/container.go`). The kubeconfig names the API server as the host sees it, such as `https://127.0.0.1:<port>`, and off the host's network `127.0.0.1` is the container itself. So a story's container is given `FLAI_KLUSTER_API_HOST=host.docker.internal` on every network but `host`, beside `--add-host host.docker.internal:host-gateway`. Strategic agents' containers, the close-out's, and the checks' get none. `scripts/agent-container.sh` gives it on `bridge`. Where it is set and the copy is read, `env` and `exec` write `agents/s-nnnn.container.kubeconfig` in the copy on each call, so it follows a new token. It is the copy's kubeconfig with each server's host replaced by the variable's value, its scheme and port kept, and `tls-server-name` set to the host it replaced unless the entry names one, so the certificate is still verified against the name it was issued for. `KUBECONFIG` names it. With no kubeconfig in the copy, the one written before is removed.
- **What it needs.** The container reaches the API server only where k3d publishes it on an address the network's gateway reaches, such as `0.0.0.0`, k3d's default. This repository runs no kluster, so the tests cover the copy, the readers, and the rewrite, not a live API server.
- **The guard** is unchanged. The copy holds no kubeconfig for the cluster, so the refusal of a line naming `.flai-cache/kluster/kubeconfig` still holds every agent from it.

### A container's requests (S-0849)

[ADR-0327](../adrs/0327-a-story-s-container-asks-flai-serve-for-its-kluster-jobs-through-a-requests.md) decides it and gives the reasons. It is the agent cache folder's second kluster use, beside the copy.

- **The folder.** `.flai-cache/agents/S-nnnn/kluster-requests/`, beside the copy `.flai-cache/agents/S-nnnn/kluster/` and outside it, so a teardown that passes, which removes the copy whole, leaves the teardown's request, answer, and state where its asker reads them. The container mounts it as part of the agent cache folder. Files are 0600 in a folder of mode 0700, as the copy's are.
- **Which folder a command asks through** (`kluster.RequestsFor`). `flai kluster deploy --job`, `flai kluster teardown --job`, and `flai checks run --job` ask through the main checkout's `.flai-cache/kluster/requests/` when `.flai-cache/kluster` is there, as on the host, and otherwise through the story's folder, as the readers choose the copy. The files, the waits, and the refusals are [the requests'](#the-requests-s-0660-s-0661). `--wait` and the state of a found job read the same folder. The MCP tools run on the host and keep the main checkout's folder.
- **What flai serve takes** (`kluster.AgentRequestFolders`, `takeRequests` in `flai/internal/serve/kluster_requests.go`). Each second the pass takes from the main checkout's folder and from the `kluster-requests/` folder of each `S-nnnn` folder under `.flai-cache/agents/`. A role's folder, such as `orchestrator`, is passed over. A request in a story's folder for another story is refused there, and nothing is queued. Every answer is written in the folder the request came from.
- **The job's state.** flai serve keeps it in the main checkout's folder, where the review pass, `flai kluster deployments`, and the MCP tools read it, and writes it in the story's folder too while that folder is there, never making it: at the queueing, the start, the end, and the interrupted end the sweep gives a job an earlier flai serve left.

### Waiting and failures (S-0660)

- **The answer at once.** A request answers at once. The agent does the work that needs no namespace and holds `wait_for_events` for the `kluster` event, again each time it returns.
- **The `kluster` event** (`inbox.KlusterEvent`). When a job an agent asked for ends, flai serve appends a `kluster` event to `.flai-cache/events.jsonl`. Its ID is the story, its `to` the outcome, its `by` `flai serve`. Its fields are `job`, the job's id; `kind`, `deploy`, `checks` (S-0661), or `teardown`; `commit`, the head it built or checked; `outcome`, `passed`, `failed`, `refused`, or `interrupted`; `failed_step`, for a checks job the check it stopped at; `exit_code`, -1 when the step's program gave none and empty when no step failed; and `log`, the failed step's log or the namespace's log folder, for a checks job the run's log. The inbox reports it to the story's agent and to readers with no story of their own, as it does a `verified` event, and says it in one sentence.
- **The job's state.** flai serve keeps the job's state in `S-nnnn.job.json` under `.flai-cache/kluster/requests/`, one per story: its id, kind, asker, namespace, and when it was queued, started, and ended; then its commit, outcome, failed step, exit code, error, each step, and its log. Since S-0661 it holds `checks`, the checks run the job ran, a checks job's or a deploy's once it passed: its outcome, commit, log, and each check's `name`, `outcome`, `exit_code`, and `log` (`kluster.ChecksResult`). It writes it when the job is queued, starts, and ends. It writes it in the story's agent cache folder too while the story has a requests folder there, as [a container's requests](#a-containers-requests-s-0849) says.
- **Waiting in the call.** `--wait <duration>`, with `--job` only, and `wait_seconds`, 0 to 45, wait that long for the job to end, reading its state. A job that ends in the wait is answered with its state, and `ended` true. One that outlasts the wait is said to be still queued or running, with how to read it later: its `kluster` event, or `flai kluster deployments`, `flai checks status S-nnnn` for a checks job. `wait_seconds` over 45 is refused, saying to hold `wait_for_events` instead.
- **The session is not ended under it.** `wait_for_events` answers a story's agent no `end` while a job of its story waits or runs, as its job state says.
- **How long.** A job waits for those ahead of it, each bounded by `kluster.timeout`, then runs within it. A deploy and its checks run are one job.
- **Refused after it was queued.** A job ends `refused`, running nothing, when the `kluster` host action is turned off, the block removed, or `deploy` unset while it waits; when its story left in-progress and review; when another job, run from a shell or the dashboard, holds the lock; or when a teardown's story moved to review. A checks job ends `refused` too when, as it starts, the `checks` action is off, no checks are named, or the namespace is no longer deployed at the head with a deploy that passed. The agent asks again.
- **Interrupted** (S-0862, [ADR-0335](../adrs/0335-a-kluster-job-that-flai-serve-s-own-stop-cuts-ends-interrupted-not-failed-sends.md)). A job still waiting or running when flai serve stops ends `interrupted` at flai serve's start, with its event and a journal entry. flai serve ends the kluster pass with a cause of its own when it stops, or stops serving the project, and a job reads the stop from the pass. A job the stop cuts records `interrupted` in the namespace's record, at the step it cut or as the checks run's `checks_outcome`, not `failed`. So the close-out's `kluster` step does not fail on it. A timeout and an operator's `flai checks cancel` end a job as before.
- **Asked again once** (S-0862, ADR-0335 §3). When the sweep ends a deploy, checks run, or teardown `interrupted`, flai serve asks for it again. It writes a request for the same story, kind, and asker, marked `again: true`, and the job that request queues carries `again: true` in its state. It asks for none when the interrupted job was itself asked again, when a request or a held request of the story waits, or when the story is archived or no longer in progress. The interrupted end's error and its journal entry say that flai serve asked for it again. So the agent's `interrupted` event is followed by the new job's event, and the agent waits for that event rather than asking. A request asked again that the pass refuses gets a `kluster` event with the outcome `refused` and the reason. A job asked again that is interrupted once more is the agent's to ask for again.
- **Held while an upgrade drains** (S-0862, ADR-0335 §4). While the auto-upgrade waits for the jobs flai serve runs to end, as [ADR-0320](../adrs/0320-the-auto-upgrade-drains-the-verify-pass-s-jobs-before-it-restarts-holds-new.md) has it, the kluster pass's running job counts among them, and the pass starts no job. A request that would queue a job is kept as `S-nnnn.<kind>.held.json` in the folder it came from, and answered at once with `held: true` and a reason naming the release. The MCP tools and the `--job` commands take it as an answer and exit 0, and the host methods `kluster.deploy` and `kluster.checks` answer `held` too. The first look for requests once the drain no longer holds renames it back to its request and takes it, unless a newer request of the same story and kind waits. The drain's logs name kluster jobs beside close-outs.
- **A failure before review is the agent's.** A deploy, checks run, or teardown the agent asked for that fails opens no thread, sends nothing back, and starts no agent. The event and the job state name the step, its exit code, and its log. The namespace stays as the failure left it. The failure reaches the operator only when the agent says on a thread on its story that the cause is outside the story, or at review, where [a failed deploy holds the story](#a-failed-deploy-holds-the-story).

### What is recorded and read (S-0660, S-0661, S-0662)

- **The namespace's record** holds a deploy the agent asked for as it holds a review's. Its `asked_by` names the agent that asked, `flai serve` for the review pass, and is empty for a job run in a shell. A failed teardown's kept record names its asker too. `job.json`, the job that holds the lock, names it as `by`. Since S-0661 it keeps `checks_log`, the last checks run's log, beside `checks_commit` and `checks_outcome`, for a checks run the agent asked for and for the review's alike.
- **The checks status** (S-0661). `.flai-cache/checks/<story>.json` in the project's main checkout (`serve.ChecksRun`, S-0884), which `flai checks status` reads, gains `asked_by`, the agent that asked, `flai serve` for the review pass, and empty for a run from a shell or the dashboard; and `namespace` and `commit`, the namespace the run ran against and the commit it was deployed at, empty for a run with no namespace.
- **The journal** names who asked, as [flai serve (S-0579)](#flai-serve-s-0579) says, for a checks run too.
- **Who reads it** (S-0662). The move to review, the close-out, `flai verify --last`, `item_get`, the review page, and the orchestrator's acceptance read the record as the evidence below, judged at the head. An acceptance reads it through the `kluster` blocker, at the head the same way: a deploy and checks run the agent asked for that passed at the head lift it without a review deploy. The Deployments page will show the namespaces of stories in progress (S-0663).

### What the namespace shows (S-0662)

`kluster.ReadEvidence` (`flai/internal/kluster/evidence.go`) reads the story's namespace's record in the main checkout and judges it against the head of `story/S-nnnn` there, with the `kluster` and `checks` host actions as the caller reads them. It applies only while the manifest has a `kluster:` block, the `kluster` host action is on, and the block names a `deploy`; otherwise `applies` is false and `why` says which. Only an invalid ID, a record that cannot be read, or a diff git cannot take is an error.

| Field | What it holds |
|-------|---------------|
| `applies`, `why` | Whether the evidence applies, and why not |
| `story`, `namespace`, `head` | The story, its namespace, and its branch's head; `head` is empty when the branch cannot be resolved, and nothing is at the head then |
| `checks_on` | Whether the `checks` host action is on, so that the checks must pass at the head too |
| `deploy` | The record's last job, absent with no record: `commit`, `outcome`, `failed_step`, `exit_code`, `error`, `job` (`deploy` or `teardown`) and `said`, its outcome in words, `asked_by`, `started_at`, `ended_at`, and `steps`, each with its log; `head`, the judgement of its commit (`commit`, `head`, `at_head`, `exact`, `outside`, `why`); and `passed_at_head`, a deploy that passed at the head |
| `checks` | The last checks run since the deploy, absent until one ended: `commit`, `outcome` (`passed`, `failed`, `timed-out`, or `cancelled`), `log`, `head`, and `passed_at_head`. The record keeps no asker and no end time for a checks run, so it has neither; `flai checks status S-nnnn` has the run's `asked_by` |
| `passed` | The deploy passed at the head, and, while `checks_on`, the checks run too |
| `commands` | `deploy`, `flai kluster deploy S-nnnn --job`; `deploy_tool`, `kluster_deploy`; `checks`, `flai checks run S-nnnn --job`; `checks_tool`, `kluster_checks` |

`Evidence.Summary` says it in one sentence, such as `S-0662's namespace s-0662 is deployed and checked at the head 4f1c2a9e0b7d (at 1a2b3c4d5e6f, followed only by changes under the design, docs, and wip folders)`, or what stands instead: no deploy recorded, the last deploy at another commit and why it is not at the head, the deploy failed or still running, or the checks run missing, failed, or not at the head. `Evidence.Next` names the command and the tool that make it pass: the deploy, or the checks run alone once the deploy passed at the head.

### The move to review (S-0662)

The move reads the evidence through the `kluster-verified` rule, and only on a transition that names the rule ([Transitions and who makes them](workflow.md#transitions-and-who-makes-them)). The baseline names it at `warn` on in-progress to review. Since S-0810 the move itself evaluates the rule: `flai move` and `item_move` pass `Repo.Move` a check through `MoveOptions.Kluster` (`mcpserver.ReviewKluster`), with the host actions from the configuration the running flai reads. The rule passes, saying nothing, when the manifest has no `kluster:` block or no `deploy`, the `kluster` host action is off, or `kluster.agent_namespaces` is 0, since no story's agent deploys before review then ([ADR-0312](../adrs/0312-a-tier-belongs-to-a-suite-and-the-workflow-file-names-the-suites-a-transition.md) §5). While the evidence applies:

- **The namespace's finding.** When it did not pass at the head, the rule warns or refuses at its severity: the summary, then what to run. It names `flai kluster deploy S-nnnn --job` and `kluster_deploy`, which runs the checks once the deploy passes, and with `checks` on `flai checks run S-nnnn --job` and `kluster_checks`, which run the checks alone. When only the checks have not passed, it names the checks first. A warning ends `The move is made all the same: the review deploys what has not passed at the head (ADR-0292)`. A refusal ends `then move it again (ADR-0312)`.
- **The unticked criteria.** The warning that the story goes to review with unticked acceptance criteria gains a semicolon and the summary, whether the namespace passed or not, when the move's rule read the evidence.
- **Unread.** A host configuration or record that cannot be read is a warning, whatever the rule's severity, and the move is made: `S-nnnn went to <state>, but what its kluster namespace shows at its head was not read`, with the error.

A transition that names no `kluster-verified`, a task, and a project with no block, with the action off, or with no `deploy` get the warnings they had. On the baseline the move to review warns in the same words as before S-0810.

### The close-out's `kluster` step (S-0662)

`flai verify` runs a step `kluster` after `check` and before the tiers, while the main checkout's manifest has a `kluster:` block (`verify.StepKluster`, `flai/internal/verify/kluster.go`). It runs nothing. It reads the evidence from the main checkout, with the `kluster` and `checks` host actions from the configuration the running flai reads; a configuration it cannot read is warned of and reads both off.

- **It passes with a note, and records nothing,** when the main checkout's manifest cannot be read, the block names no `deploy`, `kluster.agent_namespaces` is 0, the main checkout's `.flai-cache/kluster` is not there to read, the `kluster` host action is off, or the record cannot be read. The folder is absent in a story's container, which does not mount it ([ADR-0274](../adrs/0274-the-close-out-of-a-story-whose-agent-runs-in-a-container-runs-its-verify-in.md)), and in a project where no kluster job has run; the note says `item_get` and the review page read the record on the host.
- **Otherwise it records the evidence** as the report's `kluster`. It passes with the summary, and the next command when the namespace did not pass at the head, as its note.
- **It fails only** when the deploy failed at the head, naming its error, `flai kluster log S-nnnn --step <step>`, and the deploy command; or, while `checks` is on, when the checks run failed or timed out at the head, naming its log. A cancelled checks run, a deploy still running, a record at a commit not at the head, and no deploy at all are no failure: the review deploys what has not passed.

`flai verify S-nnnn --last` prints, after the verdict, the stored part: a line `kluster:` and the summary; a deploy line with its commit, `said`, exit code, who asked (`asked in a shell` when no one is named), when it ended, the failed step's log, and how it stands to the head (`at the head`, `at the head <head> but for changes under the design, docs, and wip folders`, or `not at the head:` and why); and a checks line with its commit, outcome, log, and the same, or `checks: none ended since the deploy`, or `checks: none ended; the checks host action is off`. `--last --json` carries it as `kluster`. The part is the close-out's reading; `item_get` and `verify.status` read the record anew.

### What `item_get`, the review page, and the pack name (S-0662)

- **`item_get`** gives a story `kluster`, the evidence read live in the main checkout, beside `pull_request`, while the evidence applies, with the host actions from the configuration the MCP server's flai reads. `kluster_error` says why it could not be read, and the item is still served. A task has neither.
- **The review page** reads the evidence through the host method `verify.status`, which since S-0662 answers in flai serve's process: the stored report, its `kluster` part read anew from the main checkout's record, against the story branch's head, with the host's `kluster` and `checks` actions. The part is left out while the evidence does not apply, and, with a warning in flai serve's log, while it cannot be read. Under the acceptance criteria the page shows the namespace, whether it is deployed, and checked, at the head, and a row each for the deploy and the checks run, with a link to each log ([flaiover-dashboard.md](flaiover-dashboard.md#views)).
- **The orchestrator's acceptance** takes an evidence item `- <n>: kluster deploy and checks passed at <commit>`, or `- <n>: kluster deploy passed at <commit>` with `checks` off, in place of files, as [strategic-agents.md](strategic-agents.md#accepting-a-story-s-0221) says.
- **The prime pack.** A story's pack, in a project whose block names a `deploy` and whose `kluster.agent_namespaces` is not 0, carries `kluster` (`context.NewKluster`): the namespace, the deploy and checks commands and their MCP tools, and `flai kluster exec S-nnnn -- <command>`, `flai kluster env S-nnnn`, and `flai kluster log S-nnnn --step <step>`, with a line telling the agent to deploy and check before review, tick what it verified there, and leave unticked only what it could not verify, with the reason in Notes. It is read from the manifest alone, whatever the host action says, and the line says the action gates the requests. The pack's header prints it after the story's line, before the topics, and the MCP `prime` JSON, `story_start`'s pack included, gives it in part 1. A sub-agent's pack, `--role explore` or `verify`, has none. The [work-management convention](../conventions/work-management.md) says the same.

## A failed deploy holds the story

This is ADR-0254 §5a's, built by S-0694. S-0579 built the thread alone: a failure moved nothing, and no acceptance waited for the story's deploy ([I-0268](../issues/I-0268-adr-0254-5a-s-send-back-of-a-story-whose-kluster-deploy-or-checks-failed-and.md)). [flai serve (S-0579)](#flai-serve-s-0579) says how it is built.

- A story's failed deploy, or a checks run against its namespace that fails, times out, or is cancelled, is recorded. `flai serve` opens one thread on the story, naming the job, the step, the commit, and the log, and sends the story back by the send-back transition out of its state, review to in-progress on the baseline, starting its agent (S-0810, [ADR-0312](../adrs/0312-a-tier-belongs-to-a-suite-and-the-workflow-file-names-the-suites-a-transition.md) §4). The agent fixes the change, or says on the thread that the cause is outside the story.
- The kluster pass sends the failure back, and the state job's failed cluster step moves nothing, so the story is sent back once, with the kluster thread alone.
- **A stop of flai serve is no failure** (S-0862, [ADR-0335](../adrs/0335-a-kluster-job-that-flai-serve-s-own-stop-cuts-ends-interrupted-not-failed-sends.md) §2). A deploy, checks run, teardown, or promotion that flai serve's own stop cuts ends `interrupted`. It opens no thread, sends nothing back, and logs no `kluster checks failed` or `kluster deploy failed` warning. What the pass tried keeps no head for it, so after the restart the pass's first look queues the deploy, or the checks run alone, again at the same head. A promotion of main the stop cuts, or one still queued when the stop comes, is kept in `.flai-cache/kluster/serve/promote.json`, and the next serve's first look queues it. An operator's `flai checks cancel` of a review checks run, and a deploy or checks run past its timeout, still send the story back.
- A story that is no longer in a state whose `runs:` names a cluster step at the failed head, or whose action went off meanwhile, is not sent back. Nor is one in a state the workflow gives no send-back transition out of. The thread says why.
- A story sent back keeps its namespace, as the failure left it, as every story in progress does since S-0660 ([ADR-0292](../adrs/0292-a-story-s-agent-asks-flai-serve-to-deploy-check-and-tear-down-its-own-story-s.md) §3). Only cancellation, acceptance, a move back to ready or backlog, or a teardown its agent or the operator asks for tears it down. Back in the state, it is deployed again in place, unless its deploy passed at its head: then only its checks run, alone, when they have not passed there while `checks` is on (S-0835). A deploy and checks run that pass resolve the send-back's threads, whether the agent or the state's runs asked for them.
- This holds for failures in a state whose `runs:` names the cluster's steps, review on the baseline. A deploy or checks run the agent asked for that fails before review sends nothing back and opens no thread: it is the agent's to fix, as [waiting and failures](#waiting-and-failures-s-0660) says (S-0660).
- A cluster step the state job skips, as [what happens when](#what-happens-when) lists, never holds the story and sends nothing back.
- While the action is on, every acceptance of a story is refused with the blocker `kluster`, unless the story's namespace was deployed at its head and, while `checks` is on, its checks run against it passed there. This holds for the operator's acceptance, the dashboard's, the orchestrator's, and the merge queue's landing. The blocker names the namespace's last job, its commit, and its outcome.
- The merge queue lists a story the gate refuses as ineligible, with the reason `kluster`, and does not batch it. The orchestrator's enqueue is not refused for it: the queue waits for the gate, so a story may be enqueued before its deploy has run.
- `flai accept --without-kluster`, and `flai move S-nnnn done --without-kluster`, land the story anyway, by hand and outside the merge queue. It is the operator's alone, refused with `--by orchestrator` and `--batch`, and recorded under `### Accepted without the kluster gate` in the story's Notes.
- A failed promotion has no story to send back. `flai serve` records it and opens one thread to the operator on `system-flow.yaml`, naming the commit, the step, and the log. The next acceptance promotes again.
- Until a project's baseline passes in the default namespace, each of its stories is sent back at its first deploy or checks run.

## The `kluster` host action

| State | What it allows |
|-------|----------------|
| Off, the default | `flai serve` starts no job and leaves every namespace as it is. Turning the action off tears nothing down. |
| On | `flai serve` runs the jobs above, and the dashboard may bring the cluster up or down and deploy, run checks, tear down, or promote through flai; a checks run needs the `checks` host action too (S-0663) |

- The operator turns it on from the Klusters page's setup, its toggle on the dashboard's Features page, or `flai serve enable kluster`. All three run `flai serve enable kluster`. For a project with no `kluster:` block it writes the block and `kluster.yaml` shown in [the `kluster:` block](#the-kluster-block), and commits those two files alone, with the dashboard's trailer, unless the project sets `dashboard.autocommit: false`. It says what it wrote and the commit. `--all-projects` writes no block ([ADR-0259](../adrs/0259-enabling-kluster-on-a-project-with-no-kluster-block-writes-one-naming-only-its.md)). The dashboard's toggle needs the `settings` host action, which is turned on only in a shell ([ADR-0039](../adrs/0039-a-settings-host-action-turned-on-only-in-a-shell-lets-the-dashboard-change-the.md)).
- While it is on, the Deployments page starts and stops each service's port-forward, which `flai serve` runs bound to `0.0.0.0`, as [the Deployments page](#the-deployments-page) says.
- `flai kluster up`, `down`, `status`, `deploy`, `teardown`, and `promote` work from the operator's shell whatever the action says.
- `flai guard` refuses every agent and sub-agent the `flai kluster` commands that write. `flai kluster status` is a read any agent may run. Since S-0660 a story's agent asks flai serve for deploys and teardowns of its own namespace through the requests above, `--job` and the MCP tools, the host action still gating each. The guard lets those through for its own story, written plainly, and refuses every sub-agent them, as [what the agent runs against its namespace](#what-the-agent-runs-against-its-namespace-s-0660-s-0661-s-0763) lists. Since S-0763 a story's agent and its sub-agents run `flai kluster exec` and `log` for their own story, which need no host action, and no agent runs the `kluster` program but `status` or names flai's kubeconfig for the cluster. Since S-0661 a story's agent asks for a checks run against its namespace with `flai checks run S-nnnn --job` or `kluster_checks`, the `kluster` and `checks` host actions gating it, and it and its sub-agents run `flai kluster env` for their own story, which needs no host action.

## What the review checks see

- With `kluster` and `checks` both on, `flai serve` starts a story's checks run once its deploy has passed at the story's head, not when the story enters review.
- A checks run for a story whose namespace is deployed at its head gets the variables above for that namespace, beside `{story}` and `{root}` in its arguments. A check such as authstar's golden path reaches the namespace through `KUBECONFIG` and `FLAI_KLUSTER_NAMESPACE`.
- A checks run for a story with no namespace deployed at its head gets none of them.
- Checks runs against the cluster run one at a time per project, after the job queue.
- With `checks` off, a story is deployed and nothing is checked against it.
- Before review (ADR-0292): the checks run after a deploy the agent asked for is this same run, with the same variables, recorded in the namespace's record (S-0660). One it asks for alone with `kluster_checks` or `flai checks run S-nnnn --job` is this same run too, through the same code, with the same variables and flai's whole kubeconfig, and is recorded the same way, its log as `checks_log` (S-0661). It runs only while the namespace is deployed at the story's head with a deploy that passed. A story that enters review with its deploy and checks passed at its head is not checked again there.
- A checks run the agent asked for that fails opens no thread and sends nothing back; one that passes resolves the story's open checks thread, as a review's does.
- In review, when only the checks have not passed at the head, the pass runs them alone against the namespace as deployed, with no build or deploy, through the same code (S-0835), as [what happens when](#what-happens-when) says.

## The Ops pages in the dashboard

E-0032 gives the dashboard's rail an Ops group with two pages, each behind the `kluster` host action and acting only through flai:

| Page | What it shows | What it does |
|------|---------------|--------------|
| Klusters | The setup's steps and what each lacks; then the project's cluster: its name, profile, provider, state, and age, the up or down flai serve runs or last ran, `flai check`'s findings, and the nodes and pods | Turns the action on, edits the block and the config, makes a story for the scripts, brings the cluster up or takes it down |
| Deployments | Main's namespace and each story's, in progress or in review, with its column, commit, whether that is its head, last deploy and checks run, who asked, each build and step with its live log, and how to reach it for a demo; how many story namespaces stories in progress hold against the limit, and the last deploy refused for it (S-0663) | Deploys, runs checks, tears down, or promotes, starts and stops port-forwards, and edits the block's deploy setup |

## Commands (S-0577, S-0578)

S-0577 built `flai kluster up`, `down`, and `status`, the check of the `kluster:` block, the `kluster` host action, and the guard's rule. S-0578 built `deploy`, `teardown`, `promote`, and `deployments`, with the image load, the job lock, the records, and the logs. S-0763 built `log` and `exec`, for a story's agent against its own namespace ([ADR-0292](../adrs/0292-a-story-s-agent-asks-flai-serve-to-deploy-check-and-tear-down-its-own-story-s.md) §2). S-0661 built `env`, and `flai checks run S-nnnn --job`, which `flai/cmd/checks.go` holds beside the checks run in the caller. S-0663 gave `deployments` each story's column, head, last checks run, and who asked, and the count of story namespaces against `kluster.agent_namespaces`.

The commands run `kluster` in the project's main checkout, with the block's config, whatever the host action says (`flai/internal/kluster`, `flai/cmd/kluster.go`). Each passes `--config <config> --provider <provider>`, the provider as the config names it.

| Command | What it runs | What it prints | Exit |
|---------|--------------|----------------|------|
| `flai kluster up` | `kluster status` first (S-0840). For a cluster it does not list: `kluster up`, its output streamed. For one that runs: no `kluster up`. Then, for either: `kluster kubeconfig --name <name> --output .flai-cache/kluster/kubeconfig`. For one that is listed but stopped: nothing more | kluster's output, or for a cluster that runs a line saying it was up already and that its kubeconfig is written again; then the cluster's name, the kubeconfig's path, and the context `k3d-<name>` | 1 when a step fails, naming it; a failed `up` writes no kubeconfig. 1 for a stopped cluster, naming the fixes: `docker start` its k3d node containers and run `flai kluster up` again, or `flai kluster down` and then `flai kluster up` |
| `flai kluster down [--yes]` | `kluster down --name <name> --yes`, so kluster never prompts | kluster's output, then `<name> is down` | 1 when kluster fails, when the operator answers no, or without a terminal and without `--yes` |
| `flai kluster status [--json]` | `kluster status`, read by its `NAME`, `RUNNING`, and `AGE` headers, the row of the config's `name` | The name and running, stopped, or not created, then the profile, provider, context, and age; `--json` prints one object with `name`, `profile`, `provider`, `context`, `exists`, `running`, `age`, and `age_seconds` | 0 whether the cluster runs, is stopped, or is absent; 1 when kluster fails or prints a table without `NAME` and `RUNNING` |
| `flai kluster deploy S-nnnn [--json]` | `git rev-parse HEAD` in the story's worktree, then build, load, and deploy into the story's namespace from that worktree, with the `kluster:` block of the manifest at that head, whole (S-0890, [the steps](#the-steps-and-their-variables)) | A line per step, `<namespace>: <step>, log <path>`, then the record: outcome, commit, tag, images, and each step with its outcome and log; `--json` prints the record and sends the step lines to standard error | 1 when a step fails, naming the step, its exit code, and its log, after printing the record; 1 on a refusal |
| `flai kluster deploy S-nnnn --job [--wait <duration>] [--json]` | Nothing here: it asks flai serve for the deploy as a job, as [the requests](#the-requests-s-0660-s-0661) say (S-0660) | flai serve's answer: the job queued, or found waiting or running, its id and the jobs ahead, and where its output goes; or, for a story in review, the record's commit and outcome. With `--wait`, the job's outcome, commit, each step with its outcome, exit code, and log, and its error, or that it is still queued or running and how to read it later. `--json` prints `answer`, and with `--wait` `job` and `ended` | 1 on a refusal, printing flai serve's reason; 1 when no flai serve takes the request in ten seconds; 1 when the job ended other than `passed` in the wait; 0 when it outlasts the wait; `--wait` without `--job` is refused |
| `flai kluster teardown S-nnnn [--yes] [--json]` | The block's `teardown`, when it names one, then `kubectl delete namespace`, in the story's worktree, or the main checkout when it is gone | `<story>'s namespace <namespace> is torn down`; `--json` prints the record removed | 0, saying nothing was deployed, for a story with no record; 1 when a step fails, or when the operator answers no, or without a terminal and without `--yes` |
| `flai kluster teardown S-nnnn --job [--wait <duration>] [--json]` | Nothing here: it asks flai serve for the teardown as a job (S-0660); it needs no `--yes` | As `deploy --job` | As `deploy --job` |
| `flai kluster promote [--json]` | Moves the worktree `.flai-cache/kluster/main` to the main branch's head, then build, load, and deploy into the default namespace from it | As `deploy`, for the default namespace | As `deploy` |
| `flai kluster deployments [--json [--with-limit]]` | Nothing: it reads the records, the board, each story branch's head, the job states stories' agents asked for, and the refusals kept (`kluster.List`, S-0663) | A table, `NAMESPACE`, `STORY` (`(main)` for the default namespace), `COLUMN` (the story's column, `-` for main or a story the board does not hold), `COMMIT` (12 digits), `HEAD` (`yes` when the commit is the story branch's head, `no` when it is not, `-` when the head is not known, as for main), `OUTCOME` (or the running job's kind and `running`), `CHECKS` (the last checks run's outcome, with `by <asker>` when it names one, or `-`), `BY` (who asked for the last job, `-` for a shell), and `ENDED`, or `no deployments`; then the line of the count against the limit, below. `--json` prints an array of records, `[]` for none; `--json --with-limit` prints the whole listing, below | 0; 1 when a record, a job state, or the refusals cannot be read; 1 for `--with-limit` without `--json` |
| `flai kluster log S-nnnn --step <step> [--json]` (S-0763) | Nothing: it reads `.flai-cache/kluster/logs/s-nnnn/<step>.log` in the main checkout, or, where the main checkout's `.flai-cache/kluster` is not there, as in a story's container, `logs/s-nnnn/<step>.log` in [the agent's copy](#the-agents-copy-s-0834) (S-0834, `kluster.ReadLogIn`), from its start to its end, in the 64 KB parts `kluster.ReadLog` answers the host method `kluster.log`, reading again from the start a log a new job clears meanwhile | The whole log; `--json` prints one object, `kluster.log`'s fields with `offset` 0 and `text` the whole log, its `log` the path from the main checkout's root, the copy's included | 0; 1 for a log that is not there, saying no job ran that step or a teardown removed it; 1 for a step that is not `build`, `build-<name>`, `load`, `deploy`, or `teardown`, and for another story than the session's own |
| `flai kluster exec S-nnnn -- <command> [args...]` (S-0763) | The command, in the story's worktree, with the namespace's variables at the record's commit, but `FLAI_KLUSTER_IMAGES` and `FLAI_KLUSTER_COMPONENT`, and `KUBECONFIG` the namespace's own kubeconfig (`Cluster.AgentEnv`); the shell's own `KUBECONFIG` and `FLAI_KLUSTER_*` variables are replaced or dropped, and the rest of its environment kept. Standard input, output, and error are the command's, and an interrupt or a termination is passed on to it | What the command prints; a line on standard error when the namespace has no kubeconfig yet, as when its deploy failed before its deploy step passed, and the command still runs | The command's exit code, 128 and the signal's number for one a signal ended; 1 for a story with no record, saying to deploy it with `flai kluster deploy S-nnnn --job`, with no worktree, naming `flai stream open`, with no command after `--`, and for another story than the session's own |
| `flai kluster env S-nnnn [--json]` (S-0661) | Nothing: it reads the block and the namespace's record, and gives the variables `exec` runs a command with (`Cluster.AgentEnv`), at the record's commit, `KUBECONFIG` the namespace's own kubeconfig, without `FLAI_KLUSTER_IMAGES` and `FLAI_KLUSTER_COMPONENT` | One line a variable, sorted by name, `export NAME='value'`, each value quoted for sh and zsh; `--json` prints one object of each name and value; a line on standard error when the namespace has no kubeconfig yet, and the variables all the same | 0; 1 for a story with no record, saying to deploy it with `flai kluster deploy S-nnnn --job`, and for another story than the session's own |
| `flai checks run S-nnnn --job [--wait <duration>] [--json]` (S-0661) | Nothing here: it asks flai serve for a checks run against the story's namespace as deployed, as [the requests](#the-requests-s-0660-s-0661) say | As `deploy --job`; for a story in review, the record's checks run, its commit, outcome, and log. With `--wait`, the run's outcome, the commit checked, the namespace, each check's name, outcome, exit code, and log, the run's log, and the check it failed at with its exit code; one that outlasts the wait says to read it later with `flai checks status S-nnnn`. `--json` as `deploy --job`, the job's state with `namespace` and `checks` | As `deploy --job`; a refusal says to deploy first when the namespace is not deployed at the story branch's head with a deploy that passed |

- `deployments` (S-0663, `kluster.List` in `flai/internal/kluster/deploy.go`) ends its table with one line that counts the stories in progress holding a namespace against `kluster.agent_namespaces`, names them, and names the newest refusal for the limit:

  ```text
  story namespaces live: 1 of 2, kluster.agent_namespaces (S-0663); last refused: S-0664's deploy, asked by agent-S-0664 at 2026-11-13T07:40:00Z
  ```

  With none holding one, the parenthesis is left out. At limit 0 the line adds `; deploys before review are off`. With no refusal kept it ends `; no request refused for the limit`, and a refusal with no asker says `asked by -`. `--json` adds to each record `log`, `column`, `head`, `head_error`, `at_head`, and `checks_asked_by`, as **The list** below says. `--json --with-limit` prints one object: `deployments`, that array; `live`, the count; `holding`, those stories by number; `limit`; and `refusals`, the refusals kept, newest first, each `story`, `by`, `at`, `limit`, and `reason`. `--with-limit` without `--json` is refused, since the table always ends with the line.
- `up` and `down` stop on Ctrl-C or SIGTERM. Neither has a timeout of its own; `kluster.timeout` is for `flai serve`'s jobs.
- `down` asks on a terminal unless `--yes`, and refuses a non-terminal without it, since it deletes the cluster and every namespace in it.
- A column a later kluster adds to its table is passed over. Once kluster has a JSON status, flai reads that instead ([ADR-0254 § Proposals for kluster's repository](../adrs/0254-flai-runs-one-kluster-per-project-from-the-config-its-manifest-s-kluster-block.md#proposals-for-klusters-repository)).
- `--job` asks for the session's own story alone: `FLAI_STORY`, else the story in an agent name `agent-S-nnnn`. A session with a story of its own is refused another before anything is asked. With neither, as in the operator's shell, the story given is asked for. The MCP tools `kluster_deploy`, `kluster_checks` (S-0661), and `kluster_teardown` ask the same, with `story` optional and `wait_seconds`, 0 to 45, in place of `--wait`; a refusal is the tool's error (`flai/internal/mcpserver/kluster.go`). `flai checks run` without `--job` runs the checks in the caller, as before.
- `log`, `exec`, and `env` act for the session's own story alone, as `--job` does. None needs flai serve or the `kluster` host action. `log` needs no `kluster:` block, since it only reads files. `exec` and `env` read the block for the cluster's name and the record for the commit, and run no `kluster`, so they need none on `PATH`; `env` needs no worktree either. Both run while the namespace has a record, a failed one included. Where the main checkout's `.flai-cache/kluster` is not there, as in a story's container, all three read [the agent's copy](#the-agents-copy-s-0834), and `exec` and `env` read the kluster config from the story's worktree when the main checkout's root has none (`kluster.AgentFolder`, `kluster.NewOr`, S-0834).
- `flai guard` refuses every agent `deploy` and `teardown` without `--job`, and every sub-agent the requests too, `flai checks run --job` among them, and lets a story's agent and its sub-agents run `env`, `exec`, and `log` for their own story, as [what the agent runs against its namespace](#what-the-agent-runs-against-its-namespace-s-0660-s-0661-s-0763) says.
- A project with no block is refused, saying to turn the `kluster` host action on, which writes the block (S-0586), and a host with no `kluster` on `PATH` with kluster's `install.sh` and `go install github.com/bytepunx/kluster/kluster@latest`. The tests fake `kluster` on `PATH`; none needs a cluster or Docker.

What else S-0577 built:

- **The check.** `flai check` reports each fault of the block as the error `manifest.kluster` on its line, one sentence each beginning with the key: an unknown key, a value of the wrong kind, a `config` missing, absent, unreadable, naming no cluster, or naming a provider other than `k3d`, a default namespace that is not a DNS label or has a story namespace's form, a command with no program, and a `timeout` that is not a duration above zero. Since S-0595 it also reports `build` and `components` both set, and a component that is not a block, has an unknown key, has no `name`, a name that is not a DNS label or that another component has, or has no `build` or no program ([ADR-0263](../adrs/0263-a-kluster-block-may-list-components-each-built-as-its-own-step-with-its-own-log.md)). `manifest.Load` never refuses the block ([project-manifest.md](project-manifest.md)). Since S-0586 a missing `deploy` is no fault ([ADR-0259](../adrs/0259-enabling-kluster-on-a-project-with-no-kluster-block-writes-one-naming-only-its.md)).
- **The host action.** `kluster` is in `hostapi.Actions`, seen by the dashboard, so the Features page lists it and turns it on and off with no change to flaiover. `flai serve enable kluster`, which that toggle runs, was refused for a project with no block until S-0586, which has it write the block instead ([the `kluster` host action](#the-kluster-host-action)). Since S-0579, `flai serve` runs its jobs while it is on ([flai serve (S-0579)](#flai-serve-s-0579)).
- **The guard.** `flai guard` refuses every session `flai serve` started and every sub-agent `flai kluster up`, `down`, `deploy`, `teardown`, and `promote`, named in one list, with the reason and what to do instead; `status` stays open ([flai-cli.md](flai-cli.md#commands)). Since S-0660 it lets a story's agent's `--job` request for its own story through, since S-0763 a story's agent's and its sub-agents' `exec` and `log` for their own story, and since S-0661 the story's agent's `flai checks run S-nnnn --job` and its and its sub-agents' `env`, and it refuses every agent the `kluster` program but `status` and a line naming `.flai-cache/kluster/kubeconfig` ([what the agent runs against its namespace](#what-the-agent-runs-against-its-namespace-s-0660-s-0661-s-0763)).

What S-0578 built, in `flai/internal/kluster/deploy.go`, for the commands above and for `flai serve`'s jobs (S-0579):

- **The refusals.** A deploy refuses a story that is not in progress or in review, a story with no worktree (open it with `flai stream open`), a block with no `deploy`, a cluster with no kubeconfig at `.flai-cache/kluster/kubeconfig` (bring it up with `flai kluster up`), and a commit that is not a whole hash. Teardown and promote refuse the same where they apply. Every job refuses while another holds the lock.
- **The lock.** One job runs at a time per project: a deploy, a teardown, or a promotion. A job takes `.flai-cache/kluster/job.lock`, waiting at most 200 ms, and names itself in `job.json`: its kind, story, namespace, start, and process. A job that finds the lock held is refused with `kluster.ErrBusy`, naming the job that holds it. The lock is released when the process ends, so a crashed job leaves none held; a `job.json` without a held lock names no running job.
- **The record.** Each namespace has one record, `.flai-cache/kluster/deployments/<namespace>.json`, written whole each time (`atomicfile`). A job writes it as `running` when it starts, with every step it will run listed `pending` (S-0595, [ADR-0263](../adrs/0263-a-kluster-block-may-list-components-each-built-as-its-own-step-with-its-own-log.md)): a deploy or a promotion its builds, `load`, and `deploy`, a teardown its `teardown` after the steps the record already holds. Each step is written `running`, with its start and its log, when it starts, and with its outcome when it ends, in place of its pending entry. At the job's end the steps still pending, those after a failure, are written `skipped`. So the record says at any moment which steps passed, which runs, which failed, and which wait, and a job cut short leaves what it did. A deploy again at a new commit replaces it. Since S-0834 each write of a story's record writes [the agent's copy](#the-agents-copy-s-0834) after it.

  | Field | Meaning |
  |-------|---------|
  | `story` | The story deployed; empty for the default namespace |
  | `namespace` | The namespace |
  | `commit` | The checkout's head, the whole hash |
  | `tag` | `FLAI_KLUSTER_TAG` |
  | `checkout` | The folder the commands ran in |
  | `images` | The images the build listed |
  | `started_at`, `ended_at` | When the job started and ended; `ended_at` is absent while it runs |
  | `outcome` | `running`, then `passed` or `failed` |
  | `failed_step`, `exit_code`, `error` | Which step failed, its exit code (-1 when its program gave none, as when it was killed at `kluster.timeout`), and the error; absent when it passed |
  | `checks_commit`, `checks_outcome`, `checks_log` | The commit, the outcome, `passed`, `failed`, `timed-out`, or `cancelled`, and the log of the last checks run against the namespace since its deploy, the review's or one its agent asked for; absent until a run ends, and cleared by a deploy (S-0694; `checks_log` since S-0661) |
  | `checks_asked_by` | Who asked for that checks run, as its request named them: the story's agent, the operator for a run asked from the Deployments page, or `flai serve` for the review pass; absent when no one was named, and in a record written before S-0663 |
  | `asked_by` | Who asked for the record's last job, as [what is recorded and read](#what-is-recorded-and-read-s-0660-s-0661-s-0662) says |
  | `steps` | Each step: `name` (`build`, `build-<name>`, `load`, `deploy`, or `teardown`), `started_at`, absent while it is pending, `ended_at`, `outcome` (`pending`, `running`, `passed`, `failed`, or `skipped`), `exit_code`, and `log` |

- **The list.** `kluster.Deployments` reads every record: the default namespace's first, then the stories' by their number, then any other by name. Each carries `default`, and `job` while a running job acts on its namespace. A record that still says `running` while no job runs for its namespace is shown `interrupted`. Since S-0663 `kluster.List` lists them as `Deployments` does and adds to each `log`, where its last job's output is: the log of the step it failed at, else its log folder. To each story's it adds `column`, the story's column on the board, empty for one the board does not hold; `head`, the story branch's head, or `head_error`, why it could not be resolved; and `at_head`, whether the commit is the head. It counts the stories in progress that hold a namespace, as [the limit](#the-limit-s-0660) says, and reads the refusals kept.
- **The logs.** Each step's output goes to `.flai-cache/kluster/logs/<namespace>/<step>.log`, named in the record. A deploy clears the namespace's logs first, so they are its last job's. The build lists its images in `logs/<namespace>/images`, and a component's build in `logs/<namespace>/images-<name>`, the file `FLAI_KLUSTER_IMAGES` names; the load takes the images of every build.
- **The steps.** Each command runs as an argument list, never through a shell, in the checkout, with the namespace's variables over flai's own environment; a program named with a relative path, such as `scripts/kluster-deploy.sh`, is found from the checkout. A block with no `build` and no `components` records build and load as `skipped`. The whole job is bounded by `kluster.timeout`. Since S-0763 the deploy step of a story's namespace, once its command passes, writes the namespace's own kubeconfig (`Cluster.writeAgentKubeconfig`), as [the namespace's own kubeconfig](#the-namespaces-own-kubeconfig-s-0763) says.
- **The load as built.** flai lists the nodes with `docker ps --filter label=k3d.cluster=<name>`, keeping the containers whose `k3d.role` label is `server` or `agent`. For each image it runs `docker save -o` into a temporary file, then gives that file to `docker exec -i <node> ctr -n k8s.io images import -` on each node. A build that lists no image loads nothing.
- **Teardown.** It reads the story's record, runs the block's `teardown`, when it names one, with the namespace's variables at the record's commit, then `kubectl --context k3d-<name> delete namespace <namespace> --wait --ignore-not-found`, both to the namespace's `teardown.log`. When both pass it removes the record, the state folder, the logs, since S-0763 the namespace's own kubeconfig, and since S-0834 [the agent's copy](#the-agents-copy-s-0834). When either fails it keeps them, the record marked `failed` at `teardown`. A story with no record is `kluster.ErrNotDeployed`: nothing runs.
- **Promote.** Under the lock, it resolves the main branch's head with `git rev-parse --verify <branch>^{commit}` in the main checkout. It moves the worktree `.flai-cache/kluster/main` there with `git checkout --detach --force`, or, when there is none, makes it with `git worktree prune` and `git worktree add --detach`. Then it deploys from that worktree into the default namespace, as a story's deploy does, with an empty `FLAI_STORY` and prefix and the tag `main-<commit>`. A failure of the git steps writes no record.

## flai serve (S-0579)

`flai/internal/serve/kluster.go` is the kluster pass. `serve.Run` starts one per served project, beside the forge pass. It does nothing, and runs no kluster command, unless the project's manifest has a `kluster:` block and the `kluster` host action is on for it. Both are asked at every look and again before every job. A block that names no `deploy` queues only teardowns: no deploy, no promotion, and no bring-up, and a deploy or promotion queued before `deploy` was removed does not run. The pass reads the block at every look, so a story in a state whose `runs:` names `deploy`, review on the baseline, is deployed at the first look after a `deploy` is set; an acceptance made meanwhile promotes nothing (S-0586, [ADR-0259](../adrs/0259-enabling-kluster-on-a-project-with-no-kluster-block-writes-one-naming-only-its.md)).

**The looks.** The pass looks at once and then every minute. Each look queues jobs. It takes the agents' requests every second, beside the looks, as [the requests](#the-requests-s-0660-s-0661) say (`flai/internal/serve/kluster_requests.go`, S-0660):

| It finds | It queues |
|----------|-----------|
| A story in a state whose `runs:` names `deploy`, review on the baseline, whose namespace's record did not pass at its branch's head, `refs/heads/story/S-nnnn` in the main checkout, its checks too while `checks` is on and the state names them, and whose head the pass did not last try in that state, or that is back in it after a send-back, at any head | A deploy at that head. A deploy waiting for the story at an older head takes the new one in its place, keeping its id and who asked. A story whose state job for its entry still rebases or runs suites is left for a later look, and one in a state of the `active` kind with no agent namespace available is passed over (S-0810) |
| A story in a state whose `runs:` names `checks` and no `deploy`, whose namespace's deploy passed at its head and whose checks did not, while `checks` is on | A checks run against the namespace (S-0810) |
| A story namespace with a record, whose story is in neither review nor in-progress, whoever moved it there, archived ones included | A teardown, unless one failed while the story stood in that column |
| A story moved to done since the last look, while the action was on | One promotion, after the teardowns. A promotion already waiting is not queued again |

- The pass finds acceptances with the curate scheduler's `news` and `accepted`, from its own start. So an acceptance made before `flai serve` started, or while the action was off, promotes nothing.
- A namespace whose story flai cannot find is left as it is.
- Since S-0660 ([ADR-0292](../adrs/0292-a-story-s-agent-asks-flai-serve-to-deploy-check-and-tear-down-its-own-story-s.md) §3):
  - A namespace whose story is in progress is not torn down, whoever moved the story there, until it is accepted, cancelled, moved back to ready or backlog, or its agent or the operator asks.
  - The pass queues no deploy for a story in review whose record passed at its head, its checks too while `checks` is on, whoever asked for that deploy. Since S-0662 it asks `kluster.AcceptGate`, so the record stands at the head as [what happens when](#what-happens-when) defines it: a story whose namespace passed before only design, docs, and wip commits, such as the issues its close-out commits, is not deployed again on entering review. A record or a diff git cannot judge is logged, and the story is deployed again.
  - The agents' requests join the one queue as jobs of their own, with an id and who asked.

**The worker.** One worker per project runs the queue in order, one job at a time. A look never waits for a job. Each job runs through `KlusterRunner`: `SystemKluster` calls `Cluster.DeployBy`, `TeardownBy`, `Promote`, `Status`, and `Up` from `flai/internal/kluster`, as the commands do, `DeployBy` and `TeardownBy` naming who asked in the record and `job.json` (S-0660), and the tests give their own (`Options.Kluster`).

- **A deploy** first checks that the story is still in a state whose `runs:` names `deploy`, or in progress or in review for one its agent asked for, and has a worktree. When the cluster has no kubeconfig, or `kluster status` does not list it running, the pass brings it up, as `flai kluster up` does. The output goes to `.flai-cache/kluster/up.log`, bounded by `kluster.timeout`. A bring-up the dashboard runs counts as busy. The pass then deploys from the worktree at the queued head.
- **A teardown** runs from the story's worktree, or the main checkout once the worktree is gone. A story with no record is not torn down. A teardown a look queued runs nothing for a story back in progress or in review; one its agent asked for runs nothing for a story that moved to review.
- **A checks run** (S-0661), which only an agent asks for, first checks that the story is still in progress or in review, then runs as **The checks** below says (`klusterPass.checksJob`). It takes no job lock. It heals the cluster's kubeconfig first, as [the project's cluster](#the-projects-cluster) says, which runs `kluster status` and `kluster kubeconfig` only when the kept server fails its probe.
- **A promotion** promotes the main branch's head as it is when the job runs, so promotions queued together deploy main's newest head once.
- **The lock.** A job refused with `kluster.ErrBusy`, because `flai kluster` in a shell or the dashboard holds the lock, is no failure. The next look queues it again. A job an agent asked for ends `refused` instead, and the agent asks again.
- **A job an agent asked for** writes its state when it starts and ends, and its end appends a `kluster` event, as [waiting and failures](#waiting-and-failures-s-0660) says. One that the pass could not run, as the action went off, ends `refused`. One left waiting or running by an earlier flai serve ends `interrupted` at the pass's first look for requests.

**Not retrying a failure.** The pass keeps what it last tried for each story namespace in `.flai-cache/kluster/serve/<namespace>.json`: the head, the outcome, and, after a failed teardown, the story's column then.

- A head is tried once in a state, passed or failed, even when a refusal wrote no record, until the story returns to that state after a send-back. Since S-0810 the file names the state, `state`; a file from before names none and stands for every state.
- Since S-0694 the file also keeps the send-back, `sent_back`: the head that failed, the thread, the move's reason, and its time. The next deploy writes the file afresh, without it.
- A failed teardown is tried again only once the story moves to another column. A story back in review clears it.
- A failed promotion waits for the next acceptance.
- The file is removed after a teardown that passes, and for a namespace with no record once its story is in neither review nor in-progress.
- A job an agent asked for writes nothing here, so the review still deploys a head the agent's deploy failed at.

**The checks.** A checks run against the namespace runs in the same job as the deploy, before the next job. It runs only when the deploy passed, `Options.Checks` (`checksConfig`, wired by `flai serve`) has the `checks` host action on, and checks are named. Since S-0661 a checks run an agent asks for runs as a job of its own, under the same conditions but for the deploy, which must have passed at the story branch's head before it. Both run through `klusterPass.runChecks` and `Dir.RunChecksAs`, with the namespace's variables, and keep who asked as the run's `asked_by`. `KlusterEnv` decides those variables for every checks run, the pass's, `flai checks run`'s, and the dashboard's alike. It answers `Cluster.Env` for the story's namespace only when all of these hold:

- the action is on;
- the block is set;
- the namespace's record passed;
- the record's commit is the story branch's head, exactly: a commit after it, even one that changes only design, docs, or wip, gives the run no variables until the namespace is deployed again.

Otherwise it answers nothing, and the run is as before. A run with the variables writes `=== against the kluster namespace <ns> ===` at the top of its log, and `flai checks run` says `S-nnnn: checks run against its kluster namespace s-nnnn` on standard error.

Since S-0694 a run that ends keeps its outcome, at the head it ran at, in the namespace's record as `checks_commit` and `checks_outcome` (`kluster.RecordChecks`), which an acceptance reads, and since S-0661 its log as `checks_log`. Every write of a record takes `.flai-cache/kluster/deployments.lock`, so the outcome never overwrites a deploy's write. An outcome is not kept for a namespace deployed again at another commit while the run ran.

**Failures.** Each kind has one thread by `flai serve`, found again by its title while it is open. A later failure adds an entry to it, and a later success resolves it:

| Failure | Thread title | On |
|---------|--------------|----|
| A deploy, or its bring-up | `flai serve could not deploy S-nnnn into its kluster namespace` | The story |
| The checks run against the namespace | `flai serve's checks against S-nnnn's kluster namespace failed` | The story |
| A teardown | `flai serve could not tear down S-nnnn's kluster namespace` | The story, or `system-flow.yaml` once the story is archived, since a thread on an archived item is a `threads.archived` finding |
| A promotion | `flai serve could not promote main into the kluster's default namespace` | `system-flow.yaml` |

Each entry names the job, the step (or "before its first step" for a refusal), its exit code, the commit, the namespace, the log, and the error.

A job an agent asked for opens no thread, a failed deploy, checks run, or teardown alike, and sends nothing back (S-0660). Its `kluster` event tells the agent the step, the exit code, and the log. One that passes still resolves the story's open deploy or checks thread, as a review's does.

**The send-back (S-0694).** A failed deploy, its bring-up included, or a checks run that does not pass, sends the story back, as a failing required check does ([ADR-0167](../adrs/0167-flai-serve-reads-each-pull-request-s-required-checks-and-reviews-into-kept.md)). Once the thread is open, the pass reads the project and the story again, and moves the story as `flai` by the send-back transition out of its state, review to in-progress on the baseline (S-0810), with a reason naming the job, the step, and the commit, such as `flai serve's kluster deploy of S-nnnn failed at the deploy step, at commit <commit>`. It moves nothing when the action went off meanwhile, the story is no longer in a state whose `runs:` names a cluster step, its branch is no longer at the failed head, or the workflow has no send-back transition out of its state; the thread's entry says which. The thread's entry says too that the namespace is kept as the failure left it, that the agent fixes the change or says the cause is outside the story, that the agent may ask flai serve to deploy the story at its committed head before review, with `kluster_deploy` or `flai kluster deploy S-nnnn --job`, which runs the checks once the deploy passes while `checks` is on, that back in review the story is deployed again in place only when its deploy, and its checks while `checks` is on, have not passed at its head, that the thread is resolved once its deploy or its checks pass, whether the agent or the review asked for them, and that cancelling or accepting the story tears the namespace down (`heldText` in `serve/kluster.go`; S-0831, [I-0357](../issues/I-0357-the-kluster-send-back-s-texts-to-the-agent-do-not-say-it-can-ask-for-its-own.md)). A failed teardown or promotion sends nothing back: it has no story in review.

- **The namespace kept.** The send-back needs no case of its own since S-0660: its story is in progress, so the pass queues no teardown, whoever moves it there later. The send-back is still kept in what the pass tried, for its agent's start and its redeploy in review.
- **The agent.** With the `agent` host action on, `flai serve` starts the story's agent once per send-back, while the thread is open, its last run having started before the send-back and ended, as for a story the forge sent back (`startKlusterSentBack` in `serve/agents_restart.go`). It resumes the last run's session where it has one. `harness.SentBack.Kluster` tells the agent, resumed or in a new session, that before it moves the story to review again it may ask flai serve to deploy the story at its committed head with `kluster_deploy` or `flai kluster deploy S-nnnn --job`, which runs the checks once the deploy passes while `checks` is on, and hold `wait_for_events` for the story's `kluster` event; that a deploy and its checks that pass at the head resolve the thread; that back in review `flai serve` deploys the story again in place only when those have not passed at its head, and resolves the thread once they pass; and that a cause outside the story is said on the thread (S-0831, I-0357).
- **Back in review**, or in the state it was sent back from. The story is deployed again in place, at a new head or the same one, unless its deploy passed at its head, such as after a deploy its agent asked for before review: then its checks run alone when, while `checks` is on, they have not passed there, and nothing runs when they have, as [what happens when](#what-happens-when) says (S-0835). A deploy that passes resolves the deploy's thread, and a checks run that passes the checks'. A story cancelled or accepted is torn down, and its failure threads are resolved.

**The acceptance gate (S-0694).** `kluster.AcceptGate(git, root, m, story, head, checksOn)` passes only when the namespace's record says its deploy passed at `head`, the story branch's head (`kluster.StoryHead`), and, with `checksOn`, that a checks run against it passed there. Since S-0662 the record's commit, and the checks run's, is at `head` as `kluster.AtHead` judges it with git in `root` and the manifest `m`'s layout ([what happens when](#what-happens-when)), so a close-out's commit of issue records does not undo the evidence. Otherwise it names the last job, its commit, and its outcome: never deployed, at a commit not at the head and why, failed at a step, still running, interrupted, or deployed with no checks run ended there yet. A diff git cannot take is an error, which the acceptance gives as its `kluster` reason and the merge queue as `unreadable`. While the `kluster` host action is on and the manifest has a `kluster:` block, `preview.AcceptWith` turns its reason into the blocker `kluster`, for every acceptance of a story with a branch that is not a resumed one: `flai accept` and `flai move S-nnnn done`, the dashboard's `accept.preview` and `accept.run`, `--by orchestrator`, among its `orchestrator_blockers`, and the queue's landing, `--batch`. `--dry-run --json` gives `kluster_blocker` and `kluster_why`. `--without-kluster` lifts it for the operator by hand, outside the merge queue, and writes `### Accepted without the kluster gate`, with `- Why:`, `- By:`, and `- At:`, under the story's Notes; it is refused with `--by orchestrator` and with `--batch`, and changes nothing while the action is off or the gate passes ([flai-cli.md](flai-cli.md#commands)).

**The merge queue (S-0694).** While the `kluster` host action is on and the manifest has a `kluster:` block, `mergequeue.ComputeWith` lists a story in review that the gate refuses as ineligible, with the reason kind `kluster` naming what failed, and the queue does not batch it. `flai serve`'s queue pass and `flai queue` read the `kluster` and `checks` host actions for it. The orchestrator's enqueue, `queue_add`, is not refused for the gate: the queue waits for it, so the orchestrator may enqueue a story whose deploy has not run yet.

**The journal.** Each job writes two entries to the host journal, one when it starts and one when it ends `done` or `failed`. Each entry has the action `kluster` and the method `serve.kluster`, and names the story, the namespace, the commit, and the failed step. A job refused for the lock ends `failed`, "not run, another job holding the lock". An entry for a job an agent asked for is by that agent, and its detail ends "asked by" and the agent; one for a job a look queued is by `flai serve` (S-0660). A job an agent asked for that ran nothing gets one `failed` entry saying why, and one interrupted by a stop gets one at the next start. Each entry has an slog line beside it with `component` `serve`. A send-back adds a `done` entry naming the story, the thread, and the reason.

## The dashboard (S-0580, S-0581)

The rail's Ops group sits between Design and Documentation. Its first page is Klusters, at `/ops/klusters` (S-0580), and its second Deployments, at `/ops/deployments` (S-0581). The page's layout and its routes are in [flaiover-dashboard.md](flaiover-dashboard.md#views).

### The host methods

`flai/internal/hostapi/kluster.go` gives the dashboard these methods. None runs a flai command: each reads the manifest and opens the cluster as `flai kluster` does. The block's keys are written through `settings.manifest`, the config file through `file.get` and `file.save`, and the action turned on through `settings.action` ([ADR-0259](../adrs/0259-enabling-kluster-on-a-project-with-no-kluster-block-writes-one-naming-only-its.md)).

| Method | Kind | What it does |
|--------|------|--------------|
| `kluster.status` | Read, whatever the host action says | The host action, the block, the cluster as `kluster status` reports it, and the up or down flai serve runs or last ran |
| `kluster.up` | Write, under the `kluster` host action | Starts kluster up in the background and answers the job at once |
| `kluster.down` | Write, under the `kluster` host action | Starts kluster down the same way |
| `kluster.deployments` | Read, whatever the host action says | The namespaces' deployment records, main's first, each with its story, column, head, last checks run, who asked, steps' logs, and how to reach it for a demo; the stories in progress or in review with none; the stories in progress that hold a namespace against `kluster.agent_namespaces`, and the deploys refused for it; and the deploy, teardown, or promotion that runs (S-0581, S-0663) |
| `kluster.deploy` | Write, under the `kluster` host action, with `{"story": "S-nnnn"}` | For a story in review, starts what `flai kluster deploy` runs, from the story's worktree at its head, and answers the job at once. For a story in progress, asks flai serve's kluster pass for the deploy on the operator's behalf, as `flai kluster deploy S-nnnn --job` asks, and answers what the pass answers (S-0663), below |
| `kluster.checks` | Write, under the `kluster` host action, with `{"story": "S-nnnn"}` | Asks flai serve's kluster pass for a checks run against the story's namespace as deployed, on the operator's behalf, as `flai checks run S-nnnn --job` asks, and answers what the pass answers (S-0663), below |
| `kluster.teardown` | Write, under the `kluster` host action, with `{"story": "S-nnnn"}` | Starts what `flai kluster teardown` runs the same way |
| `kluster.promote` | Write, under the `kluster` host action | Starts what `flai kluster promote` runs, main's head into the default namespace, the same way |
| `kluster.workloads` | Read, whatever the host action says | The cluster's nodes and each namespace's pods (S-0586), below |
| `kluster.log` | Read, whatever the host action says, with `{"namespace", "step", "offset"}` | At most 64 KB of a step's log from an offset, for the live feed (S-0595), below |
| `kluster.forward.start`, `kluster.forward.stop` | Write, under the `kluster` host action | Start or stop a service port's port-forward, which flai serve runs bound to `0.0.0.0` (S-0586), below |

`kluster.status` answers these fields. Those marked optional are left out when empty.

| Field | What it holds |
|-------|---------------|
| `enabled` | Whether the `kluster` host action is on for the project |
| `enable` | The command that turns it on, `flai serve enable kluster` |
| `block` | Whether the manifest has a `kluster:` block |
| `no_block`, optional | flai's sentence, when there is no block, saying to turn the `kluster` host action on, which writes one |
| `cluster`, optional | `flai kluster status --json`'s object: `name`, `profile`, `provider`, `context`, `exists`, `running`, `age`, `age_seconds`. Absent with no block or a config flai cannot read. When `kluster status` fails, it holds what the config names, with `exists` false |
| `status_error`, optional | Why the cluster could not be read, such as `kluster` missing from the host's `PATH` |
| `running`, optional | The job that runs now |
| `last`, optional | The last job to end since flai serve started |
| `settings` | The block's keys as `flai manifest set` writes them, `kluster.config` to `kluster.timeout`, each with its `kind` (`text`, `command`, `components`, or `duration`), `default`, `meaning`, `value`, and `set`; listed with no block too, since setting `kluster.config` adds one (S-0586) |
| `settings_on` | Whether the `settings` host action is on, which the block's writes need |
| `settings_enable` | What the operator runs on the host to turn `settings` on, `flai serve enable settings` |
| `config`, optional | The config file the block names |
| `config_file`, optional | What that file names, as kluster reads it: `exists`, `name`, `provider`, `profile`, `default_profile` (`spire`), `profiles` (`spire`, `signet`, `authstar`), `addons`, and `error` when it cannot be read |
| `findings` | `flai check`'s sentences on the block |
| `deployable` | Whether the block names a `deploy` |
| `tools` | `kluster`, `docker`, and `kubectl`, each with `found`, its `path`, what flai `need`s it for, the `install` sentence for a missing one (none for Docker), and `docs`, a link to its install documentation |

A job carries `action` (`up`, `down`, `deploy`, `teardown`, or `promote`), `cluster`, `started_at`, and `log`, the file its output goes to: `.flai-cache/kluster/<action>.log`. A deploy, a teardown, or a promotion also carries `namespace`, `story` when it is a story's, and `logs`, the folder its steps' own logs go to, `.flai-cache/kluster/logs/<namespace>`. Once it ends it carries `ended_at`, `outcome` (`done` or `failed`), and `error` when it failed. `kluster.status` and `kluster.deployments` add `log_tail`, the last 4 KB of the log cut to whole lines, since the dashboard cannot read files under `.flai-cache`. The writes answer the job as it started, with no `log_tail`.

**A request on the operator's behalf** (S-0663, `askServe`). `kluster.deploy` of a story in progress and `kluster.checks` run no job in flai's host process. Each writes a kluster request for the story through `kluster.Ask`, as a story's agent's request is written ([the requests](#the-requests-s-0660-s-0661)), with `by` the manifest's `owner`, else `designer`. So the job waits in flai serve's one kluster queue, a deploy counts against `kluster.agent_namespaces` and is refused over it, and the record and the journal name the operator as who asked. Neither waits for the job to end. The answer, `KlusterAsked`, holds a job's fields, with `action` `deploy` or `checks`, `started_at` when the operator asked, `log` where the request's output goes as flai serve's answer gives it (the namespace's log folder for a deploy, the checks runs' log folder for a checks request, even one a deploy answers), and `logs` the namespace's log folder, and these:

| Field | What it holds |
|-------|---------------|
| `job`, optional | The job's id, such as `S-0663-deploy-20261113T073353Z`; absent for an answer from the record |
| `job_kind`, optional | The kind of the job `job` names, `deploy`, `checks`, or `teardown`; `deploy` for a checks request the story's deploy answers, whose checks run as its tail; absent when no job answers |
| `ahead` | How many jobs of the queue wait or run before it |
| `queued` | Whether this request queued the job; false when the story's job that waits or runs, or the record, answered it |
| `recorded`, optional | True for an answer from the namespace's record, as for a story in review whose run passed at its head; `commit` and `outcome` are then the record's |
| `asked_by` | Who the request names as asking, the operator |

The journal names the job's kind when it differs from the request's action, as `answered with S-0092's deploy job S-0092-deploy-20261113T073353Z, which waits or runs, with 0 ahead, whose checks run as its tail, its output in /home/you/authstar/.flai-cache/checks`.

`kluster.deployments` answers these fields. Those marked optional are left out when empty.

| Field | What it holds |
|-------|---------------|
| `enabled`, `enable`, `block`, `no_block` | As `kluster.status` answers them |
| `status_error`, optional | Why the block's config could not be read |
| `cluster`, optional | The cluster's name |
| `default_namespace`, optional | The namespace main is promoted into |
| `deployments` | One row per namespace with a record, main's first, then the stories' by number, then any other by name |
| `review` | The stories in review with no record, each `story`, `title`, `head`, and `head_error` when the head could not be read, kept for a dashboard older than S-0663 |
| `undeployed` | The stories in progress or in review with no record, by ID, each as in `review` with `column`, `in-progress` or `review` (S-0663) |
| `live`, `holding` | How many stories in progress hold a namespace, and which, by number, as [the limit](#the-limit-s-0660) counts them (S-0663) |
| `limit` | `kluster.agent_namespaces`; 0 with no block (S-0663) |
| `refusals` | The deploy requests refused for the limit, newest first, at most 10, each `story`, `by`, `at`, `limit`, and `reason` (S-0663) |
| `running`, optional | The deploy, teardown, or promotion that runs now. When another process holds kluster's lock, such as `flai kluster deploy` in a shell, it is built from the lock's job, with no log |
| `last`, optional | The last deploy, teardown, or promotion this flai serve ran |

A row of `deployments` holds the record's fields, `story`, `namespace`, `commit`, `tag`, `checkout`, `images`, `started_at`, `ended_at`, `outcome`, `failed_step`, `exit_code`, `error`, `asked_by`, `checks_commit`, `checks_outcome`, `checks_log`, and `checks_asked_by`, with the project's root left out of their paths, and these:

| Field | What it holds |
|-------|---------------|
| `default` | Whether it is the default namespace |
| `job`, optional | The job holding kluster's lock against the namespace: `kind`, `story`, `namespace`, `started_at`, `pid`, and `by`, who asked for it. A record that says `running` with no such job reads `interrupted` |
| `steps` | Each step's `name`, `started_at`, `ended_at`, `outcome`, `exit_code`, `log`, from the root, and `log_tail`, its last 4 KB |
| `title`, `status`, optional | The story's, for a story's namespace |
| `column`, optional | The story's column on the board, as `kluster.List` gives it; absent for the default namespace (S-0663) |
| `head`, optional | The story branch's head now, as `kluster.List` resolves it, or main's for the default namespace, so a deploy at another commit shows; `head_error` says why it could not be read |
| `at_head` | Whether the record's commit is `head` (S-0663) |
| `log`, optional | Where the last job's output is, from the root: the log of the step it failed at, else the namespace's log folder (S-0663) |
| `checks_log_tail`, optional | The end of the last checks run's log, at most 4 KB, cut to whole lines; absent with no run or no log to read (S-0663) |
| `access` | How to reach the namespace for a demo, below |

`access` follows [ADR-0254](../adrs/0254-flai-runs-one-kluster-per-project-from-the-config-its-manifest-s-kluster-block.md): a demo reaches a namespace through a port-forward, until a project gives each namespace a host of its own. flai reads the services with one `kubectl get services --all-namespaces --output json` per list, with its kubeconfig and the cluster's context, within 10 seconds, and only when the kubeconfig exists. Its commands name the kubeconfig from the root, so they are run in the project's main checkout.

| Field | What it holds |
|-------|---------------|
| `kubeconfig` | flai's kubeconfig of the cluster, `.flai-cache/kluster/kubeconfig` |
| `context` | The cluster's kube context, `k3d-` and its name |
| `namespace` | The namespace |
| `list` | The `kubectl` command that lists the namespace's services |
| `services` | Each service's `name`, `host` (`<name>.<namespace>.svc.cluster.local`), `ports` (`name`, `port`, `protocol`), and `port_forward`, the `kubectl port-forward service/<name>` command that forwards each port to the same port on the host |
| `services_error`, optional | Why the services could not be read: no kubeconfig, `kubectl` missing from the host's `PATH`, or kubectl's error |
| `forwards` | The port-forwards flai serve runs, or ran, into the namespace (S-0586), each `namespace`, `service`, `port`, `local_port`, `address` (`0.0.0.0`), `started_at`, `running`, and, once it ended on its own, `ended_at` and the end of its `output` |

`kluster.workloads` answers `block`, `no_block`, `cluster`, `context`, `nodes` (each `name`, `ready`, `roles`, `version`), `namespaces` (each `namespace` and its `pods`, each `name`, `phase`, `ready` and `containers`, and `restarts`), and `workloads_error`, why they could not be read: no kubeconfig yet, `kubectl` missing, or kubectl's error. It runs `kubectl get nodes` and `kubectl get pods --all-namespaces`, each `--output json`, with flai's kubeconfig and the cluster's context, within 10 seconds, only when the kubeconfig exists.

`kluster.forward.start` runs `kubectl port-forward --address 0.0.0.0` for one service port of a namespace, on a local port flai picks, and `kluster.forward.stop` stops it ([ADR-0259](../adrs/0259-enabling-kluster-on-a-project-with-no-kluster-block-writes-one-naming-only-its.md)). Both take `{namespace, service, port}` and answer the forward. A start checks that the cluster lists that service port, needs flai's kubeconfig, and answers once kubectl says it is forwarding, or kubectl's output when it exits first or says nothing within 15 seconds; a second start of a running forward answers it and starts nothing. A stop of a port with no forward is refused. Neither looks at the story's column, so a forward into a story in progress's namespace starts and stops as one into a story in review's (S-0663). flai serve keeps the forwards in memory, on its kluster jobs; they stop when it stops. A teardown through `kluster.teardown` stops its namespace's forwards first. One run by flai serve's pass does not: their kubectl exits when the namespace goes, and the forward is kept as ended, with its output. A running forward is reachable by anything that reaches the host's network, with no sign-in of its own.

`kluster.log` reads `.flai-cache/kluster/logs/<namespace>/<step>.log` ([ADR-0263](../adrs/0263-a-kluster-block-may-list-components-each-built-as-its-own-step-with-its-own-log.md)) through `kluster.ReadLog` (`flai/internal/kluster/log.go`), the reader `flai kluster log` reads the whole log through too (S-0763). It needs no `kluster:` block, since it only reads files. `namespace` is a DNS label, `step` is `build`, `build-<name>`, `load`, `deploy`, or `teardown`, and `offset` is 0 or more; anything else is refused as invalid params. It answers:

| Field | What it holds |
|-------|---------------|
| `namespace`, `step` | As asked |
| `log` | The log's path from the root |
| `exists` | Whether the log is there; without it the text is empty |
| `offset` | Where `text` starts: the offset asked, or 0 after a reset |
| `next` | The offset to ask from next, `offset` and the length of `text` in bytes |
| `size` | The log's size when it was read |
| `text` | At most 64 KB of the log from `offset`, ending on a whole character |
| `reset`, optional | True when the log is shorter than the offset asked, or gone while the offset asked was above 0, as when a new job cleared it; `text` then starts at 0 |
| `outcome`, optional | The step's outcome in the namespace's record |

### The jobs

- flai serve runs the jobs in its own process, one per project at a time, each bounded by `kluster.timeout`. An up, a down, a deploy, a teardown, and a promotion share that one slot.
- A deploy, a teardown, or a promotion also runs under kluster's own lock, `.flai-cache/kluster/job.lock`, which the commands and flai serve's own kluster jobs take too, so none of them runs beside another.
- It keeps the running job, the last up or down, and the last deploy, teardown, or promotion in memory, apart, so the Klusters page's last job stays the last up or down. A restart of flai serve forgets them; the log files stay.
- Stopping flai serve cuts a running job short, and it ends `failed`.
- The start of each job goes in the host journal. Its end is an info log line, `kluster job ended`.

### Refusals

Every write reads its params before the host action is looked at: one with no `request_id`, or, for a write that takes a story, a story that is not an ID, is refused as invalid params first, even while the action is off (`methodsFrom` in `flai/internal/hostapi/writes_methods.go`). Then each refuses in the order below, with flai's own sentence.

An up and a down refuse in this order:

| Case | Answer |
|------|--------|
| The host action is off | `Disabled`, naming `flai serve enable kluster` |
| A flai that runs no kluster jobs | A rule refusal saying flai serve runs them, or to run `flai kluster up` or `down` in a shell |
| No `kluster:` block | A rule refusal, the sentence `flai kluster up` gives, which says to turn the `kluster` host action on |
| A config flai cannot read | A rule refusal, the kluster package's error |
| An up or down already runs | A rule refusal naming the job, the cluster, and when it started |

A deploy, a teardown, and a promotion refuse in this order:

| Case | Answer |
|------|--------|
| A story that is not an ID, for a deploy or a teardown | Invalid params, before the host action is looked at or the manifest read |
| The host action is off | `Disabled`, naming `flai serve enable kluster` |
| A flai that runs no kluster jobs | A rule refusal saying flai serve runs them, or to run `flai kluster deploy S-nnnn`, `teardown`, or `promote` in a shell |
| No `kluster:` block | A rule refusal, the sentence `flai kluster up` gives |
| A config flai cannot read | A rule refusal, the kluster package's error |
| No `deploy` command, for a deploy or a promotion, or no kubeconfig | A rule refusal, as `flai kluster deploy` gives it |
| A job holds kluster's lock, but for a deploy of a story in progress, which waits in flai serve's queue instead (S-0663) | A rule refusal naming the job, the namespace, and when it started |
| A deploy of a story not on the board, not in progress or in review, or with no worktree | A rule refusal, as `flai kluster deploy` gives it |
| A teardown of a story with no deployment recorded | A rule refusal |
| A promotion with no default namespace | A rule refusal naming `kluster.namespace` |
| A deploy of a story in progress that flai serve's kluster pass does not take in time (S-0663) | A rule refusal saying nothing is queued and flai serve's log says why |
| A deploy of a story in progress that flai serve's kluster pass refuses (S-0663) | A rule refusal, the pass's reason word for word, such as the limit or uncommitted changes, as [the requests](#the-requests-s-0660-s-0661) and [the limit](#the-limit-s-0660) say |
| A job already runs in flai serve, for a deploy of a story in review, a teardown, or a promotion | A rule refusal naming the job, the cluster, and when it started |

A checks run, `kluster.checks` (S-0663, `klusterChecksDo`), refuses in this order:

| Case | Answer |
|------|--------|
| A story that is not an ID | Invalid params, before the host action is looked at |
| The `kluster` host action is off | `Disabled`, naming `flai serve enable kluster` |
| A flai that runs no kluster jobs | A rule refusal saying flai serve runs the checks run, or to run `flai checks run S-nnnn --job` in a shell on the host while flai serve runs |
| No `kluster:` block | A rule refusal, the sentence `flai kluster up` gives |
| A config flai cannot read | A rule refusal, the kluster package's error |
| A namespace not deployed at the story branch's head with a deploy that passed | A rule refusal saying which: never deployed, its last deploy ended other than `passed`, no story branch, or deployed at another commit; that nothing is queued; and to deploy first, with `kluster.deploy` or `flai kluster deploy S-nnnn`, which runs the checks once the deploy passes while the `checks` host action is on |
| The `checks` host action is off | A rule refusal naming `flai serve enable checks` |
| flai serve's kluster pass does not take the request in time | A rule refusal saying nothing is queued and flai serve's log says why |
| flai serve's kluster pass refuses it | A rule refusal, the pass's reason word for word, such as no checks named or uncommitted changes |

A host without `kluster` on its `PATH` is not refused: the job starts and ends `failed` with kluster's install sentence, which `status_error` shows beforehand.

### The Klusters page

The page holds everything setting up and running the project's cluster needs, with no command or file edit outside the dashboard but the two host steps below ([ADR-0259](../adrs/0259-enabling-kluster-on-a-project-with-no-kluster-block-writes-one-naming-only-its.md)). Its **Set up** panel lists five steps, each saying Done or To do. It is open until every step is done, then folded away:

1. **The host's tools.** `kluster`, `docker`, and `kubectl`, each found with its path or missing, with what flai needs it for, the sentence that installs it, and a link to its documentation. flai installs none of them.
2. **Turn kluster on.** A button that turns the `kluster` host action on through `settings.action`. For a project with no block it says what flai wrote and the commit.
3. **The cluster.** The config file's name, provider, profile, and addons; a choice of profile, saved by rewriting the file's `profile:` line; the whole file, edited in place; and the `kluster.config` path. The file is saved through `file.save`, whatever `settings` says.
4. **Deploying stories.** The setup form, `DeploySettings`, which the Deployments page's Setup pane shows too, so the two pages cannot drift (S-0595, [ADR-0263](../adrs/0263-a-kluster-block-may-list-components-each-built-as-its-own-step-with-its-own-log.md)). It has fields for `namespace`, `deploy`, `teardown`, `timeout`, and `agent_namespaces` (S-0830), the last a whole number that `flai manifest set` checks, and a choice between one build command, `build`, and one build per component, `components`, edited as rows of a name and its command, with add, remove, and move up and down. Commands are one argument a line. A save goes through `settings.manifest`, sets the chosen build key and unsets the other in the same call, and shows flai's refusal beside the field it names. The choice is hidden when flai lists no `kluster.components`, as an older flai does. With no `deploy`, the form says the cluster can run but no story is deployed yet. **Write these with an agent** makes a backlog story, under an open epic the operator picks, to write the project's build, deploy, and teardown scripts and name them in the block, and links it; with components, the story names them. Below the form a link opens the Deployments page's Setup pane.
5. **Bring it up.** **Up**.

Below it the page shows the cluster's name, profile, provider, state (Running, Stopped, or Not created), and age, with **Up**, offered only while the cluster is not running, **Down**, which asks for confirmation first, **Turn kluster off**, a link to Deployments, `flai check`'s findings on the block, and the nodes and pods from `kluster.workloads`, read when the page opens and after each job. While a job runs the page says so, shows the end of its log, and asks for the status again every 3 seconds until it ends. Then it shows how the last job ended. flai's refusals and errors are shown word for word.

The two steps left on the host are turning `settings` on and installing the tools. With `settings` off, one notice, **One step on the host**, says what the action allows and shows `settings_enable`. The steps that write the action or the block are shown but cannot be saved; the config file still can. With the action off, the managing view points to step 2.

### The Deployments page

Since S-0595 the page groups what it shows in an in-page rail, the `PageSidebar` the item page uses, with one pane per entry, kept in the URL's hash ([ADR-0263](../adrs/0263-a-kluster-block-may-list-components-each-built-as-its-own-step-with-its-own-log.md)). It reads `kluster.deployments`, and `kluster.status` for the settings and `deployable`.

Above the rail a row of badges says whether the `kluster` host action is on, the cluster's name, how many story namespaces stories in progress hold against the limit, `N of L story namespaces`, or `deploys before review off` at limit 0, warn-toned while a refusal is listed (S-0663), whether deploys are set up, and whether a job runs. Below them come flai's errors word for word, the notice that the host action is off, linking the Klusters page's setup, and the job that runs, with **Follow it**, which opens Logs at its namespace, or the job a shell holds kluster's lock for, or the last job and its outcome. With no `kluster:` block the page shows only a notice linking the Klusters page's setup, with no rail, and a flai too old shows the notice the Klusters page shows.

| Pane | Hash | What it shows and does |
|------|------|------------------------|
| Overview | `#overview`, the default | Main's namespace first, then each story's, in progress and in review alike, then the stories in progress or in review not yet deployed, each with its column. Main's row shows `main`, the namespace, the commit, the head when it differs, when it was deployed, the outcome, and its step badges. Each story's row, `DeploymentRow` (`$lib/components/DeploymentRow.svelte`, S-0663), shows below. Above the rows, the count against the limit and the last refusal, below. The entry counts the rows |
| Build | `#build` | A choice of namespace, then one panel per build step of its record, `build` or `build-<name>` per component, in order, each with its status and its live feed; a line counting them, such as "3 builds: 1 passed, 1 running, 1 waiting"; then the load step, with the images it loaded. A deploy that built nothing says so and links Setup. The entry counts the build steps |
| Logs | `#logs` | The running or last job's own log path and the end of its log, then one panel per step of the chosen namespace, each with its live feed and its log's path. A row's step badge or log link opens Build or Logs at its step, that step's panel open |
| Access | `#access` | Each namespace's `access`: each service's host and ports, with **Start** and **Stop** for each port's forward and a link to it once it runs, and `services_error`. A story in progress's namespace is listed and forwarded as a story in review's is (S-0663). The pane says once, while a forward runs, that it is reachable from the host's network, with no sign-in of its own ([ADR-0259](../adrs/0259-enabling-kluster-on-a-project-with-no-kluster-block-writes-one-naming-only-its.md)). The entry counts the running forwards |
| Setup | `#setup` | The setup form the Klusters page's step 4 shows, `DeploySettings`, which writes the new status back into the page after a save, and a link to the Klusters page for the cluster and its config file |

The chosen namespace is the one the reader picked, else the running job's, else main's, else the first.

**A story's row** (S-0663, `DeploymentRow`) shows:

| Part | What it shows |
|------|---------------|
| Story | The story's ID and title, linking its item page, and a badge of its column, `in progress` or `in review`, from `column`, else `status` from an older flai |
| Namespace | The namespace |
| Commit | Its first 12 digits, and `at its head` when `at_head`, or `behind its head` with the head's when the head differs; `head_error` when the head could not be read |
| Last deploy | The outcome, with the step it failed at; when it ended, and who asked, `asked_by`, or `a shell` when empty; **Its log**, which opens Logs at the step it failed at, else at the namespace |
| Last checks | The outcome; the commit it ran at, and who asked, `checks_asked_by`, or `a shell or the dashboard` when empty; then, in a fold, the run's log path and `checks_log_tail`. With no run, `none since this deploy` |
| Steps | A badge per step with its outcome, which opens Build for a build step and Logs for any other, at that step |

The row also shows the record's error and the job that runs against it. Beside **Run checks** for a story in review, a story in the board's waiting lane, it says that in review flai serve runs the checks itself, so the click queues nothing and shows the job that waits or runs, or the namespace's record.

**The count against the limit** (S-0663). Above the rows Overview says `N of L story namespaces live for stories in progress: S-…. Stories in review do not count.`, the stories `holding` names after the colon, left out with none. At limit 0 it says `Deploys before review are off: no story in progress may hold a namespace. Stories in review do not count.` When `refusals` lists one, it adds the newest, `Refused for the limit: S-…'s deploy, asked by … at <time>.`, `a shell` for an empty asker, with flai's reason under it. A flai that sends no `limit`, one older than S-0663, gets neither the line nor the badge.

Overview's actions, each through flai under the `kluster` host action:

| Row | Its actions |
|-----|-------------|
| Main's namespace | **Promote** |
| A story's namespace | **Deploy** when the story is in progress or in review and is deployed at a commit other than its head, or its deploy failed or was interrupted, through `kluster.deploy`; **Run checks** when it is deployed at its head with a deploy that passed, through `kluster.checks`; **Teardown**, after the row's own confirmation, **Tear it down** or **Keep it**, through `kluster.teardown` |
| A story in progress or in review not deployed | **Deploy** |
| Main not deployed | **Promote**, beside the sentence saying so |

A deploy of a story in progress and a checks run are asked of flai serve's kluster pass on the operator's behalf, as [the host methods](#the-host-methods) say: the deploy counts against the limit and is refused over it, and the page shows the pass's refusal word for word. A teardown of a story in progress runs as one of a story in review does.

**What Run checks answers** (I-0448). `POST /api/kluster/checks` answers the deployments with `asked`, flai's `KlusterAsked`, beside their fields. After the click, a notice above the rows says what flai serve did with the request, in one of these sentences:

| Answer | What the notice says |
|--------|----------------------|
| `queued` | The checks are queued as the job `job`, with `ahead` jobs ahead |
| A job of the story waits or runs, `job_kind` `deploy` | Nothing new is queued: the story's deploy `job` waits or runs, with `ahead` ahead, and its checks run as the deploy's tail |
| A job of the story waits or runs, another `job_kind` | Nothing new is queued: the story's job of that kind waits or runs, with `ahead` ahead |
| `recorded` | The story is in review, so nothing is queued: the namespace's record answers, with the checks' commit and outcome |
| `held` | flai serve holds the request and queues nothing yet, with `reason` under it |

Under the sentence the notice names `log`: the folder the checks runs' logs go to, for a job, or a link to the checks run's log, for an answer from the record. The notice stays until the next action. flai's refusal shows in its place, word for word.

With no `deploy` set, read from `kluster.status`'s `deployable`, Overview says deploys are not set up yet, and **Deploy** and **Promote** give way to **Set up deploys**, which opens Setup and asks flai nothing; **Run checks** and **Teardown** stay. While a job runs, or the host action is off, the actions wait, and while a job runs the page asks for the deployments again every 3 seconds until it ends. flai's refusals and errors are shown word for word.

**The live feed.** Each step's panel, `LogFeed`, shows the step's name, a badge of its outcome, its duration or when it started, and its exit code. It starts folded. Opened, it reads the step's log through `kluster.log`, from 0 and then from each answer's `next`, again at once while `next` is below `size`, about every second while the step runs, and once more when it ends. A `reset` clears the text. It keeps the newest 256 KB, cut at a whole line, saying earlier lines are in the log on the host, and stays scrolled to the end unless the reader scrolls up. After a failed read it tries again every 5 seconds while the step runs. Folding it or leaving the page stops the reads.
