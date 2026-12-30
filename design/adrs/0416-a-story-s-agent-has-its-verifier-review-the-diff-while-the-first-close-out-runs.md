---
id: ADR-0416
title: "A story's agent has its verifier review the diff while the first close-out runs and fixes what both find in one commit, and the review after a fix reads the fix, the findings, and each met criterion whose files it changed"
status: accepted
date: 2026-12-30
supersedes: []
superseded_by: []
refines: [ADR-0405]
topics: [acceptance, workflow, testing, conventions, delegation]
---

# ADR-0416 A story's agent has its verifier review the diff while the first close-out runs and fixes what both find in one commit, and the review after a fix reads the fix, the findings, and each met criterion whose files it changed

## Context

[ADR-0405](0405-before-every-move-to-review-a-story-s-agent-has-its-verifier-review-the-diff-at.md) §1 has a fresh verifier review the whole diff once the close-out has passed, before every move to review. Its §5 has a fix after the review cost a commit, a new close-out, and a review at the new head. The steps run one after another. The agent waits for the close-out with nothing to do, then waits for the review, and each review that finds something starts both again.

Three stories accepted on 2026-12-30 show the cost:

| Story | In progress to review | Close-outs | Verifier runs | Time in close-outs |
|-------|-----------------------|------------|---------------|--------------------|
| S-1048 | 72 min | 5 | 4 | 36 min |
| S-1081 | 91 min | 3 | 3 | 59 min |
| S-1085 | 89 min | 3 | 2 | 17 min |

S-1048's first review found three things. The two reviews after it each found another wording in the documents the fix had just changed, and each cost a further round.

ADR-0405 put the review last for three reasons. The verifier reads the exact commit that goes to review, it is told that the run passed, and the files of each tick come from that commit. The review needs none of them to start. The verifier reads the diff and the criteria and runs no suite, so the close-out's verdict changes nothing it reads. What the order protects is a state at the move to review: a close-out passed at the head, and every criterion found met there. That state can be required without the order.

The operator chose both parts of the decision below on TH-1757, on 2026-12-30.

## Decision

**A story's agent has its verifier review the diff while the first close-out runs, and fixes what both find in one commit. The review after a fix reads the fix, the findings before it, and each criterion found met whose named files the fix changed.** This changes ADR-0405 §1 and §5. The rest of ADR-0405 stands.

### 1. The order

The agent commits everything and syncs. It asks flai serve for the close-out, which answers the job's id at once ([ADR-0229](0229-the-close-out-runs-as-a-flai-serve-job-the-story-s-agent-asks-for-with-the.md)). It then hands one fresh verifier the diff `main...<commit>`, at the commit it asked at, and each criterion.

### 2. How it waits for both

The agent launches the verifier in the foreground, so the review comes back as the tool's result. It then holds `wait_for_events` until it reports `verified`. `flai guard` refuses that wait only while a sub-agent runs ([ADR-0092](0092-a-story-s-agent-waits-for-a-sub-agent-by-launching-it-in-the-foreground-and.md)), and none runs once the launch has returned. A close-out that ended meanwhile is reported at that look. Neither the guard nor a tool changes.

### 3. A fixed commit

The close-out may rebase the branch and commit while the verifier reads. So the agent names the commit, not the branch, and the verifier reads `git diff main...<commit>`. When the worktree's head is no longer that commit, it reads a file with `git show <commit>:<path>`. It leaves the close-out's result out of its verdict, since the run has not ended.

### 4. No edit while the close-out runs

The agent edits nothing in the worktree until the `verified` event, even when the review came back first. The close-out commits an edit made while its tiers ran and records its pass over it ([I-0519](../issues/I-0519-the-close-out-commits-edits-made-while-its-tiers-ran-and-records-its-pass-at.md)), and a tier reads the files as it runs. Then the agent fixes what both found in one commit.

### 5. The review of a fix

After a fix the agent asks for the close-out again and, while it runs, hands a fresh verifier the review of the fix. It gives the verifier:

- the reviewed commit and the new one, and the fix's diff between them. When a sync rebased the branch in between, `git range-diff main <reviewed> <new>` shows which commits are the fix's
- each criterion the review before it found unmet
- each other finding, the close-out's among them
- each criterion found met whose named files the fix changed

The verifier answers for each whether it is now met or settled, naming the files, and names anything the fix broke. A finding there is fixed and reviewed in the same way.

The whole diff is reviewed again only when the fix changed a file that no finding named or asked for. A file a finding asks for, such as a missing test, counts as named, and so does a file the close-out's findings name. The files flai writes itself (§6) do not count.

### 6. What the move to review needs

- A close-out has passed at the branch's head.
- Every criterion was found met by a review, the first or one of a fix, or is waived by the operator.
- The reviews together cover the branch's own change at the head.

The close-out's sync renames the commits, so the agent compares them with `git range-diff main <last reviewed commit> HEAD`. A commit marked `=` is covered. So is one that differs only in the lines of main's around the change, and one that changes only files flai writes itself: issue files and their summary, the ADR index, the branch's changelog lines put back under `## Unreleased`, and what a tier's `fix_command` formats. Any other difference is reviewed as a fix is, a change made in resolving a conflict among them.

The agent then ticks each criterion again with evidence from the head, giving the files the review that found it met named ([ADR-0404](0404-an-agent-s-tick-of-a-criterion-carries-evidence-the-commit-the-files-and-the.md) §6).

### 7. A close-out that stops with nothing to fix in the branch

When a close-out stops on something the branch did not cause, such as a test that fails at random, the agent asks for it again. It asks for no review, since the reviews still cover the head.

### 8. Where flai serve does not run

The agent runs the close-out itself. It launches the verifier and the close-out in one message where the harness runs them at once, and one after the other where it does not.

### 9. What stands of ADR-0405

§2, §3, §4, and §6 stand: an unmet criterion is unticked, the verifier's files are the evidence, a part is never ticked, and a formula's instance needs no review. §7 stands in the new order: an agent whose harness has no sub-agents, or whose project has turned its verifier off, reviews the diff itself while the close-out runs, and a fix as §5 says. The orchestrator's own verifier is unchanged. The documents ADR-0405 §8 lists say the new order, and so do `design/system/flai-cli.md` and `design/system/workflow-agents.md`.

## Consequences

- The agent waits for the longer of the close-out and the review, not for one and then the other.
- A round in which both find something costs one fix, one close-out, and one review.
- A review after a fix reads the fix and a few criteria, not the whole diff.
- When the close-out stops on something that needs a large change, part of the first review was spent on code that then changed.
- A fix that breaks a criterion in a file that neither the fix nor the criterion's named files touch may pass the review of the fix. The close-out's tests, the orchestrator's verifier, and the operator's review stand behind it.
- The verifier no longer says whether the run passed when its review runs beside one. The agent reads that itself.

## Alternatives considered

- **Keep the review after the passing close-out, as ADR-0405 §1 has it.** The agent waits twice, and findings from both cost two rounds.
- **Review the whole diff after every fix, as ADR-0405 §5 has it.** S-1048 ran four whole reviews this way, 2.06 USD of verifier use in all, and the later ones found faults in what the fix had just written.
- **Review only the fix, the unmet criteria, and the findings.** Slightly cheaper, but it relies on the verifier noticing that a fix broke a criterion already found met. The files that criterion names say which ones to check again.
- **Launch the verifier in the background and hold `wait_for_events` for both.** The wait does not see a sub-agent end, the guard refuses it while one runs, and a session ends ten minutes after its turn does (ADR-0092).
- **Have flai enforce the coverage at the move.** Not chosen, for ADR-0405's own reason: the evidence at the head is the record, and the move already refuses evidence that no longer holds there.
