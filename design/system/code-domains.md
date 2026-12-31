---
title: The domains of flai's code
updated: 2026-12-31
status: active
topics: [cli, back-end, testing, architecture]
---

# The domains of flai's code

flai is one Go module of 90 packages. This document groups them into domains. It says what each domain is for, what it offers the others, and which way imports go between them. It also holds what a change to flai costs in tests, and where `serve`, `cmd`, and `hostapi` can be divided.

[flai/domains.yaml](../../flai/domains.yaml) says which domain each package is in and which domains each may import. It is the authority, and this document does not repeat it.

## The rule for imports

- Each package is in one domain. A package is a folder, so an external test package such as `check_test` is in the domain of its folder.
- A package may import any package of its own domain, and those of the domains its domain names under `may_import`.
- The domains stand in order. A domain names only domains listed before it, so imports between domains form no cycle.
- `entry-points` is closed to every other domain. Nothing imports a command, a tool of the MCP server, or a `main`.
- An import the rule does not allow is a fault, unless `exceptions` lists it with its reason. Each exception is one package importing one other. It goes when nothing uses it any more.
- A new package goes into the lowest domain that may import what it needs.

A `_test.go` file is judged by the same rule, as part of the package in its folder. A test that reaches up is a dependency like any other: a change to the package above can break it, and `flai test` selects it then. An exception with `tests: true` excuses test files alone, so the package's other files still may not make that import.

A domain is a rule for imports. It is not the unit in which tests are selected. A change selects the packages that import the changed one, which are fewer than the domains that may.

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
