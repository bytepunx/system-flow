---
id: T-4749
type: task
nature: improvement
title: kluster.AtHead judges a record by what differs between its commit's tree and the head's, whatever their history, by an ADR
status: done
parent: S-1101
owner: alex
created: 2026-12-30T13:33:03Z
updated: 2026-12-30T17:04:46Z
transitions:
  - to: ready
    at: 2026-12-30T16:54:08Z
    by: agent-S-1101
  - to: in-progress
    at: 2026-12-30T16:54:09Z
    by: agent-S-1101
  - to: done
    at: 2026-12-30T17:04:46Z
    by: agent-S-1101
stream: S-1101
tags: [cli]
touches: [design/adrs/README.md, flai/internal/kluster/evidence.go, flai/internal/kluster/evidence_test.go, flai/internal/kluster/evidence_git_test.go, flai/internal/kluster/deploy_test.go, flai/internal/serve/statejob.go, flai/internal/serve/statejob_test.go, flai/internal/serve/kluster_test.go, flai/cmd/verify_test.go, design/adrs/0423-a-kluster-namespace-s-record-is-at-a-story-s-head-when-no-path-outside-the.md, flai/internal/serve/kluster.go]
usage:
  source: log
  seconds: 637
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 251
      output: 9581
      cache_read: 1791761
      cache_write: 114322
      cost: 1.4656
    - model: claude-sonnet-5-6
      input: 58
      output: 30944
      cache_read: 1848349
      cache_write: 317467
      cost: 1.2881
---
# T-4749 kluster.AtHead judges a record by what differs between its commit's tree and the head's, whatever their history, by an ADR

## Work

First, since the documents and the issue's close describe what it does. Read the answer on the plan's thread first: it stands over what follows.

`AtHead` in `flai/internal/kluster/evidence.go` runs `git merge-base --is-ancestor <commit> <head>` before it diffs anything. A rebase takes the deployed commit out of the head's history, so the diff is never reached and the namespace is deployed again.

1. **The ADR.** Write it with `flai adr new`, refining ADR-0292 §3, "At the head", whose words are "every commit from the record's commit to the head". The decision: a record is at the head when no path outside the manifest's `design`, `docs`, and `wip` folders differs between its commit's tree and the head's, whatever their history. Record these with it:
   - Why: a deploy builds a tree, not a history.
   - A rebase that brings in main's code still deploys again, since that code differs.
   - A commit git no longer has is not at the head, so the story is deployed again.
   - It cuts both ways: a failed deploy or checks run at a commit whose tree matches the head's counts as failed at the head.
   - The alternatives, and why each lost: the state job writing the rebased commit into the record, which every other rebase would have to do too; and skipping the rebase when main changed only `wip/`, which misses `flai stream sync` and `design/`.
2. **`AtHead`.** Drop the ancestor gate and take the diff first. When the diff fails, ask git whether it has the commit: if not, answer not at the head, with a `Why` that says so; if it has it, return the error, as today. Correct the comments on `HeadJudgement` and `AtHead`.
3. **The state job.** `movedOff` in `flai/internal/serve/statejob.go` rests on the old rule: its comment says a deploy at the branch's new head is never at the old one. It can be now, when only those folders differ. Keep what ADR-0358 §3 decided: a job waiting at a head its branch has left ends as `head moved`, and does not pass on a deploy recorded at the new head. Correct the comment.

The three reads that keep the exact head, which `design/system/kluster.md` names, stay as they are.

The scripted gits in the tests walk one line of commits to answer a diff, so none can stand for a rebase yet: give the one a new case needs a way to. `flai/cmd/verify_test.go` and `deploy_test.go` expect the words "not in the history of the head", which go.

## Done when

- A test of flai serve's kluster pass in `flai/internal/serve/kluster_test.go` reproduces I-0528: a story in review was deployed and checked at a commit, then rebased over a main commit that changes only `wip/`, and the pass queues no deploy and no checks run. It fails without the change.
- A test with real git in `flai/internal/kluster/evidence_git_test.go`, skipped under `-short`, rebases a branch over such a commit and expects `AtHead` true and `Exact` false.
- Tests cover the refusals after a rebase: main's commit changes code, which is not at the head and names the path; and the recorded commit is one git no longer has, which is not at the head, with no error.
- A test covers a diff git cannot take while it has the commit: still an error, and the pass still deploys.
- A test covers a deploy that failed before such a rebase: it reads as failed at the head.
- A test covers a state job whose branch moved to a head that differs only in `wip/` and was deployed there: the job ends as `head moved`.
- The ADR is accepted, with its index row written.
- `flai test` passes on the changed files, and the real-git test passes when run by name.

## Notes
