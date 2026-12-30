---
id: ADR-0423
title: "A kluster namespace's record is at a story's head when no path outside the design, docs, and wip folders differs between its commit's tree and the head's, whatever a rebase did to the history"
status: accepted
date: 2026-12-30
supersedes: []
superseded_by: []
refines: [ADR-0292]
topics: [kluster, deployment]
---

# ADR-0423 A kluster namespace's record is at a story's head when no path outside the design, docs, and wip folders differs between its commit's tree and the head's, whatever a rebase did to the history

## Context

[ADR-0292](0292-a-story-s-agent-asks-flai-serve-to-deploy-check-and-tear-down-its-own-story-s.md) §3 says a namespace's record is at the story's head "when its commit is the head, or when every commit from the record's commit to the head changes only paths under the manifest's `design`, `docs`, and `wip` folders". `kluster.AtHead` read that as two tests: the record's commit is in the head's history, by `git merge-base --is-ancestor`, and no path outside those folders differs between the two.

A rebase gives every commit of a branch a new name, so a commit deployed before one is never in the new head's history, and the second test was never reached. When a story enters review, the state job rebases its branch onto main before its cluster steps. A main commit that changed only `wip/` was enough to have the namespace deployed and checked again, though the files to build were the same. [I-0528](../issues/I-0528-flai-serve-s-review-state-job-rebases-a-story-s-branch-before-its-cluster-steps.md) counts three such deploys in authstar, 33 minutes each on average.

A deploy builds the files of a commit. It does not build its history.

## Decision

**A namespace's record is at a story's head when no path outside the manifest's `design`, `docs`, and `wip` folders differs between its commit's tree and the head's, whatever a rebase or a reset did to the history between them.**

This refines ADR-0292 §3, "At the head". The rest of ADR-0292 stands, the three reads that keep the exact head among it.

- **The diff alone judges.** `git diff --name-only --no-renames <commit> <head>` lists what differs. No test of ancestry comes before it.
- **A rebase that brings in main's code still deploys again.** That code differs between the two trees, and the judgement names up to five of the paths.
- **A commit git no longer has is not at the head.** When the diff fails, flai asks git whether it has the commit. When it does not, the judgement says so, with no error, and the story is deployed again. When it does, the failed diff is an error, as before.
- **It cuts both ways.** A deploy or checks run that failed at a commit whose files match the head's counts as failed at the head. The close-out's `kluster` step then stops on it until the story is deployed or checked again.
- **A state job still ends when its branch moves** ([ADR-0358](0358-the-upgrade-s-drain-starts-a-kluster-job-a-running-state-job-waits-on-a-state.md) §3). A deploy recorded at the branch's new head may now stand at the old one too. The job does not pass on it: its rebase and suites ran at the old head. It ends as `head moved`, and a new job starts at the new head.
- **A state job does not read an earlier failure as the run under way.** After a send-back for failed checks, a rebase that changes no code leaves that failure at the head, so the review runs the checks alone. Until that run ends, the record still holds the failure. The kluster pass marks what it tried as running, and the state job waits for the run's own outcome. A run refused before a check ran, as when the cluster cannot be reached, is marked refused, and the failure before it is not the job's either: the step waits as for any checks run that was refused.

## Consequences

- A story deployed and checked before a rebase over commits that change only those folders enters review with no deploy and no checks run.
- The rule holds after every rebase, by the state job, `flai stream sync`, and rebase and resolve, with one test in one place.
- A checks request by a story's agent still needs the exact head, so after such a rebase the agent is told to deploy first, as after a docs commit.
- A project whose deploy builds something from its `design`, `docs`, or `wip` folder, or from the commit's name or history, is not deployed again when only those change. ADR-0292 accepted that for commits on top of a deploy. It now holds after a rebase too.
- The namespace keeps the image tag and record of the commit it was deployed at, which after a rebase is on no branch. The judgement names it.

## Alternatives considered

- **The state job writes the rebased commit into the namespace's record.** Every other rebase would have to do the same, and the record would name a commit nobody deployed.
- **The state job skips its rebase when main changed only `wip/`.** `flai stream sync` and rebase and resolve would still lose the deploy, and so would a main commit under `design/`.
- **Compare the patch of the branch before and after the rebase.** An unchanged patch over main's new code still builds something new, so it would need the diff between the trees as well.
- **Keep the ancestry test only to word the refusal.** The paths that differ say more than that a rebase happened.
