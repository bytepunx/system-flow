---
id: ADR-0327
title: "A story's container asks flai serve for its kluster jobs through a requests folder in its agent cache folder, which flai serve takes from as well as from the main checkout's, answering in the folder each request came from"
status: accepted
date: 2026-11-29
supersedes: []
superseded_by: []
refines: [ADR-0292, ADR-0319]
topics: [kluster, harness]
---

# ADR-0327 A story's container asks flai serve for its kluster jobs through a requests folder in its agent cache folder, which flai serve takes from as well as from the main checkout's, answering in the folder each request came from

## Context

[ADR-0292](0292-a-story-s-agent-asks-flai-serve-to-deploy-check-and-tear-down-its-own-story-s.md) §1 gives a story's agent three ways to ask flai serve for a kluster job on the host's command line: `flai kluster deploy S-nnnn --job`, `flai kluster teardown S-nnnn --job`, and `flai checks run S-nnnn --job`. Each writes `S-nnnn.<kind>.request.json` under the main checkout's `.flai-cache/kluster/requests/`, waits for flai serve to take it and answer in `S-nnnn.<kind>.answer.json`, and, with `--wait`, reads the job's state, `S-nnnn.job.json`, from the same folder.

A story's container mounts no part of `.flai-cache/kluster` ([ADR-0253](0253-a-container-that-runs-a-story-s-agent-mounts-the-main-checkout-s-wip-and-system.md), [ADR-0319](0319-flai-copies-a-story-namespace-s-record-step-logs-state-and-kubeconfig-into-the.md) §4). So from a container's shell the request lands in the container's own filesystem, flai serve never sees it, and after ten seconds the command says flai serve is not running ([I-0405](../issues/I-0405-flai-kluster-deploy-job-teardown-job-and-flai-checks-run-job-from-a-story-s.md)). ADR-0319's Consequences name the gap and leave it outside that decision. The MCP tools `kluster_deploy`, `kluster_checks`, and `kluster_teardown` run on the host and work, so the documented commands are broken only where agents now run.

The container does mount the story's agent cache folder, `.flai-cache/agents/S-nnnn`, read-write at its host path. ADR-0319 already gave it a kluster use, the copy of the story's namespace in its `kluster/` folder, which a teardown that passes removes whole.

## Decision

**Where the main checkout's `.flai-cache/kluster` is absent, as in a story's container, `flai kluster deploy --job`, `flai kluster teardown --job`, and `flai checks run --job` ask through `.flai-cache/agents/S-nnnn/kluster-requests/`, a folder in the story's agent cache folder beside the copy, and flai serve takes requests from that folder of every story as well as from the main checkout's, answers each in the folder it came from, and writes the story's job state there too.**

### 1. Where a container asks

- **The folder.** `.flai-cache/agents/S-nnnn/kluster-requests/`, under the main checkout, at its host path. The container mounts it already as part of the agent cache folder, so no mount is added.
- **Beside the copy, not in it.** A teardown that passes removes the copy, `.flai-cache/agents/S-nnnn/kluster/`, whole (ADR-0319 §1). A request, its answer, and the job state of that teardown must outlive it.
- **Which folder.** The commands choose as ADR-0319 §2's readers choose their root: the main checkout's `.flai-cache/kluster/requests/` when `.flai-cache/kluster` is there, as on the host, else the story's folder.
- **The files and the protocol** are ADR-0292 §1's: the request, the taken request, the answer, and `S-nnnn.job.json`, with the same names, the same ten seconds to take and to answer, and the same refusals. Files are written whole, 0600, in a folder of mode 0700, as the copy's are.

### 2. What flai serve takes

- **Every story's folder.** Each look of the request pass, once a second, lists the main checkout's `requests/` and the `kluster-requests/` folder of each `S-nnnn` folder under `.flai-cache/agents/`. A role's folder, such as `orchestrator`, and any name that is not a story's ID are passed over.
- **Its own story only.** A request in a story's folder whose story is not that folder's is refused there, and nothing is queued. ADR-0292 §1's boundary holds: a story's container writes only its own folder, so it asks only for its own namespace.
- **The answer** is written in the folder the request came from, where its asker waits for it.
- **The job state** stays in the main checkout's `requests/`, where the review pass, `flai kluster deployments`, and the MCP tools read it. flai serve also writes it in the story's folder, whenever that folder is there, when the job is queued, when it starts, and when it ends, so `--wait` and the state of a found job read from the container. The sweep that ends interrupted, at flai serve's start, the jobs an earlier one left reads the main checkout's states and writes each end to both.

### 3. What stays

- On the host, nothing changes: the commands and the MCP tools ask under the main checkout's `requests/`.
- ADR-0253's mount list, and ADR-0319's copy and readers.
- The guard: the commands with `--job` are allowed as before, and no part of `.flai-cache/kluster` is reached from the container.

This refines ADR-0292 §1, whose request file is written under the main checkout's `.flai-cache/kluster/requests/` alone, and ADR-0319, giving the agent cache folder a third use beside its copy and no new mount.

## Consequences

- A story's agent in a container runs `flai kluster deploy --job`, `teardown --job`, and `flai checks run --job`, with `--wait`, as on the host. I-0405 closes.
- flai serve's request pass lists one more folder per story's agent cache folder each second. A project has a few stories in progress, so the cost is a few directory reads.
- A story's job state is kept twice while its folder exists. The main checkout's copy stays the one every other reader uses.
- A host whose main checkout has no `.flai-cache/kluster` yet, as before any kluster job, asks through the story's folder too. flai serve takes it there and answers there, so the command works either way.

## Alternatives considered

- **Mount `.flai-cache/kluster/requests` in the container.** It holds every story's requests and job states, so a container could ask for, or read, another story's. A bind-mounted folder that is removed and made again is also left stale in the container.
- **Refuse `--job` in a container at once, naming the MCP tool.** The documented commands would stay broken where agents now run.
- **Put the folder inside the copy, `.flai-cache/agents/S-nnnn/kluster/requests/`.** A teardown that passes removes the copy whole, with the request and the job state the teardown's asker is waiting on.
- **Record on each job where it was asked from, and write its state only there.** It needs a new field on the queue's job, and a container that asked once would not find the state of a job asked from the host. Writing to the story's folder whenever it is there needs neither.
