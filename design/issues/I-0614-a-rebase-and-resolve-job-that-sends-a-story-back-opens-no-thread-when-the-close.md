---
id: I-0614
title: A rebase and resolve job that sends a story back opens no thread when the close-out output it quotes fails the markdown lint, so the story's agent is never started again and the story sits in progress with nobody on it
class: defect
status: closed
count: 1
cost: 5h
first_reported: 2026-12-30T15:20:06Z
last_reported: 2026-12-30T15:20:06Z
updated: 2027-01-01T00:18:55Z
---

# I-0614 A rebase and resolve job that sends a story back opens no thread when the close-out output it quotes fails the markdown lint, so the story's agent is never started again and the story sits in progress with nobody on it

## Description
A rebase and resolve job that sends a story back opens no thread when the close-out output it quotes fails the markdown lint, so the story's agent is never started again and the story sits in progress with nobody on it

## Instances

### 2026-12-30T15:20:06Z
S-1054 went to review at 2026-12-30T09:57:54Z and its agent ended. flai serve's rebase and resolve job S-1054-20261230T100438Z rebased it cleanly onto main, then its close-out stopped at the flaiover tier (eslint: 'idLinks' is assigned a value but never used, deployments.svelte.test.ts 159:7), and at 10:12:09Z flai moved the story back to in-progress. The send-back's thread was not written: serve.log has WARN "rebase and resolve's send back thread not opened", err "wip/threads/TH-1767-acceptance-sent-back-story-s-1054-s-close-out-after-its-rebase-onto-main.md would fail the project's markdown lint, so nothing was written: line 28: MD009/no-trailing-spaces Trailing spaces [Expected: 0 or 2; Actual: 6]". The thread quotes the close-out's last lines as they were printed, and the lint output's indented blank lines carry trailing spaces. With no thread, flai serve started no agent for the send-back (the job's record has thread ""), where S-1089, sent back three minutes later on a thread, got its agent again at once. Nothing told the operator either: the journal says only "sent back". The story then sat in progress for over five hours with no agent: its narrative still said it was in review, every sync from 12:24Z stopped on conflicts in flaiover/src/routes/design/+page.svelte and design.svelte.test.ts, its ticked criteria's evidence (a235714) was rebased out of the branch, so the operator's move to review at 15:16Z was refused, and it held S-1092 and S-1096 in ready on an overlap all that time. Not the first time: the same WARN is in serve.log for spotter S-0079 (2026-12-07, 12-08), spotter S-0085 (12-09, twice), authstar S-0137 (12-18), authstar S-0120 (12-19, MD037 from "** !" in the quoted lines), and spotter S-0111 (2026-12-30T14:36Z). I-0423 (state job, MD040) and I-0242 (merge queue, MD010) were the same class, each fixed for one writer and one rule. What it needs: the text flai quotes into a thread it writes itself is made to pass the lint whatever a tool printed (trailing spaces trimmed, the quote kept inside its text fence so emphasis and the like are not read), and a send-back whose thread still cannot be written starts the story's agent anyway and tells the operator, rather than ending in a WARN.

## Impact
serve.log lines of 2026-12-30T10:12:10Z for S-1054; seven more "send back thread not opened" warnings across spotter and authstar since 2026-12-07; S-1054 idle in progress 10:12Z to 15:20Z, holding S-1092 and S-1096.

## Remediation

Story S-1130 remediates this issue, created from it at 2026-12-31T23:45:43Z.
Closed 2027-01-01T00:18:55Z: S-1130. The findings, a suite's last lines, git's words, and a cluster error that flai serve quotes into a thread of its own go in one text block, whatever a tool printed, and a send-back's text the lint still refuses is written once more quoted whole (`sendback.Thread`). A send-back whose thread cannot be written at all starts the story's agent from the job's record and tells the operator on a thread on `system-flow.yaml` and in the journal (ADR-0432). `TestARebaseAndResolveOpensItsThreadWhateverTheFindingsSay` reproduces S-1054's refused thread and fails without the fix; `TestThreadQuotesWordsTheLintRefusesWhole`, `TestAStorySentBackWithNoThreadGetsItsAgentFromTheRecord`, and `TestAJobThatCannotOpenItsThreadTellsTheOperator` hold the rest.
