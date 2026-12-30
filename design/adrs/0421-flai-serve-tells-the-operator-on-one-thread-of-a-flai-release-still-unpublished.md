---
id: ADR-0421
title: "flai serve tells the operator on one thread of a flai release still unpublished an hour after it first found its tag, naming the tag's workflow run"
status: proposed
date: 2026-12-30
supersedes: []
superseded_by: []
refines: [ADR-0161, ADR-0392]
---

# ADR-0421 flai serve tells the operator on one thread of a flai release still unpublished an hour after it first found its tag, naming the tag's workflow run

## Context

[ADR-0161](0161-flai-serve-s-upgrade-thread-names-a-flai-release-only-once-it-is-published-and.md) and [ADR-0392](0392-flai-serve-asks-flai-host-for-a-flai-release-only-once-it-is-published-and.md) have `flai serve` wait until a flai release is published before it names the release on the upgrade thread or asks `flai host` for it. While it waits, it logs one line a minute. Both record the consequence: a release whose workflow fails is never published, so nobody is asked.

[I-0587](../issues/I-0587-a-tagged-flai-release-whose-workflow-fails-is-raised-to-nobody-flai-serve-says.md) is that consequence. Release workflows of `flai/v*` tags failed in a row, the host stayed on an older flai than main, and nothing told the operator. The log said only that the release was not published.

`flai serve` already tells the operator once, on a thread it later resolves itself, of a cause only they can end: [ADR-0332](0332-a-run-that-ends-on-the-harness-s-failed-login-holds-every-start-on-its-account.md) §4 does so for a failed login. It also already tells them of an upgrade the host has refused for an hour ([ADR-0158](0158-flai-serve-checks-each-served-project-for-a-newer-flai-release-every-minute-and.md)).

## Decision

**When a flai release tagged in a served project's history is still not published an hour after `flai serve` first found it so, `flai serve` opens one thread to the operator on the project's `system-flow.yaml`, naming the tag and its workflow run, and resolves the thread once a release at or above it is published or running.** This refines ADR-0161 and ADR-0392, which keep their waits; only their silence ends.

1. **The wait.** For each served project, with `auto-upgrade` on or off, `flai serve` keeps each newest release it finds not published, with the time of the look that first found it so. The record is `release-waits.json` in the serve folder, so a restart loses no wait. The time is the look's and not the tag's, since a lightweight tag gives only its commit's date. A release keeps its own wait after a newer tag arrives: tags pushed often do not put the thread off.
2. **The thread.** Once a release has waited an hour, `flai serve` reads the newest run of `release-flai.yml` that the tag's push started, and opens the thread. It names the tag, since when it has waited, the flai the host runs, and the run: failed, still running, passed with no release, none, or not readable. The run is linked where there is one. A run that cannot be read does not hold the thread back. The thread carries no command: its step is to open the run.
3. **One thread.** While the thread is open, another release that has waited its own hour adds one entry to it. Each release is told of once. The threads themselves say which releases were told of, so a restart or a lost record tells nothing twice, and a thread the operator resolved by hand is not opened again for a release it names.
4. **The end.** A release published, or run by `flai serve`, at or above a waiting one ends that wait. When none is left, `flai serve` resolves the thread, naming the release that ended it.
5. **What it does not judge.** When the published releases cannot be listed, no wait begins, ends, or is told of, unless the flai that runs ends it. After a failed list the wait asks again no sooner than 15 minutes later, but uses any list the upgrade itself makes. A project for which git names no newer release ends no wait by that. A development build of flai keeps no waits and opens no thread.
6. **One list a look.** A look lists the published releases at most once, for the ask of the host, the upgrade thread, and the wait of every project.
7. **How the run is read.** The run is read as the releases are: from the same repository, with the host's GitHub token when it has one and without one otherwise, and with no host action.

## Consequences

- A failed release reaches the operator within about an hour, on the board, with the run one click away. In I-0587's case several failed tags would have made one thread.
- The thread tells of the failure and repairs nothing. The fix is a run repeated on GitHub, or a later release.
- A release whose workflow takes more than an hour opens a thread that resolves itself.
- While a release waits, `flai serve` lists the releases each minute, as it did before. The run costs one more call for each release told of.
- `flai serve` now depends on the name of the workflow file, `release-flai.yml`. A test holds the name to the file in the repository.
- The hour is fixed, as the wait before a refused upgrade is told of is.
- Only flai's own releases are covered, since the host runs flai.

## Alternatives considered

- **Read the run only with the `forge` host action on,** as I-0587 suggests. `forge` lets flai push stories and merge pull requests, and does nothing under local acceptance. A project that accepts locally would get the thread without the run that explains it. The read needs no more than the list of releases, which has no host action.
- **Name the unpublished release on the upgrade thread.** Its button would install a release the host refuses, which is what ADR-0161 ended.
- **One thread for each release.** Several failed tags in a row have one cause, and one thread is answered once.
- **Tell as soon as the run fails.** It reads the run every minute, and tells of a failure that a repeated run mends within the hour.
- **Count from the tag's date.** A lightweight tag has none of its own, and a tag fetched late would be told of at once.
- **File an issue.** An issue waits for triage and is not resolved by the release that ends it.
