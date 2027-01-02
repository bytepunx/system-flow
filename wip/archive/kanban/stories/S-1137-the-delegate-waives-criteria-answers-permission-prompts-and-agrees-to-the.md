---
id: S-1137
type: story
nature: feature
title: The delegate waives criteria, answers permission prompts, and agrees to the acceptance of a story that changes a protected path
status: done
parent: E-0046
owner: alex
created: 2027-01-01T01:44:55Z
updated: 2027-01-02T01:22:49Z
transitions:
  - to: ready
    at: 2027-01-01T02:59:36Z
    by: alex
  - to: in-progress
    at: 2027-01-01T15:08:50Z
    by: agent-S-1137
  - to: review
    at: 2027-01-01T18:42:16Z
    by: agent-S-1137
  - to: validate
    at: 2027-01-02T01:14:29Z
    by: flai
  - to: done
    at: 2027-01-02T01:22:49Z
    by: alex
tags: [cli, dashboard, template]
topics: [permissions, acceptance, threads, orchestration, mcp, roles]
touches: [flai/internal/roles/baseline/delegate.md, template/root/design/workflows/roles/delegate.md, design/workflows/roles/delegate.md, flai/cmd/thread_decide.go, flai/cmd/criteria.go, flai/cmd/accept.go, flai/internal/ask/ask.go, flai/internal/protected/protected.go, flai/internal/roles/baseline/orchestrator.md, template/root/design/workflows/roles/orchestrator.md, design/workflows/roles/orchestrator.md, flaiover/src/lib/review.ts, design/system/strategic-agents.md, design/system/flai-cli.md, docs/users/flaiover.md, flai/internal/workitem/waivers.go, flai/internal/workitem/waivers_test.go, flai/internal/workitem/front-matter-fields.txt, flai/internal/itemedit/criteria.go, flai/internal/itemedit/criteria_test.go, design/system/work-hierarchy.md, flai/internal/threads/decide.go, flai/internal/threads/decide_test.go, flai/internal/protected/protected_test.go, flai/internal/ask/ask_test.go, flai/internal/mcpserver/permission.go, flai/internal/mcpserver/permission_test.go, flai/internal/serve/agents_restart_test.go, flai/internal/serve/thread_sendback_test.go, flai/internal/threads/acceptask.go, flai/internal/threads/acceptask_test.go, flai/internal/threads/threads.go, flai/internal/agreement/agreement.go, flai/internal/agreement/agreement_test.go, flai/cmd/thread_decide_test.go, flai/cmd/criteria_test.go, flai/cmd/thread.go, flai/internal/mcpserver/thread_decide.go, flai/internal/mcpserver/server.go, flai/internal/mcpserver/server_test.go, docs/users/flai-reference.md, docs/operators/settings.md, flai/internal/preview/accept.go, flai/internal/preview/orchestrator.go, flai/internal/preview/accept_test.go, flai/cmd/queue.go, flai/internal/mcpserver/queue.go, flai/internal/mcpserver/queue_test.go, flai/internal/hostapi/reads.go, flai/internal/hostapi/reads_test.go, flaiover/src/lib/review.test.ts, flaiover/src/lib/components/Review.svelte, flaiover/src/lib/components/Review.svelte.test.ts, flaiover/src/lib/waivers.ts, flaiover/src/lib/components/CriterionWaiver.svelte, flaiover/src/lib/components/CriterionWaiver.svelte.test.ts, design/components/flaiover/src/lib/components/CriterionWaiver.examples.json, "flaiover/src/routes/items/[id]/+page.svelte", "flaiover/src/routes/items/[id]/item.svelte.test.ts", design/system/flaiover-dashboard.md, flai/internal/roles/baseline_test.go, flai/internal/serve/orchestrate_test.go, design/system/workflow.md, design/system/agent-adapters.md, docs/users/flai.md, docs/users/conventions.md, docs/operators/index.md, template/CHANGELOG.md, design/conventions/work-management.md, template/root/design/conventions/work-management.md, design/conventions/strategic-agents.md, template/root/design/conventions/strategic-agents.md, design/conventions/delegation.md, template/root/design/conventions/delegation.md, flai/internal/manifest/delegate_settings.go, flai/internal/manifest/delegate_settings_test.go, flai/internal/storygit/delegate_settings.go, flai/internal/storygit/delegate_settings_test.go, flai/cmd/accept_delegate_settings_test.go, design/system/project-manifest.md, flai/internal/threads/decide_forms.go, flai/internal/threads/decide_forms_test.go, flai/internal/threads/decide_prompt_test.go, flai/internal/agreement/changes.go, flai/internal/ask/delegate_test.go, flai/cmd/accept_agreement_test.go, flai/internal/decide/request.go, flai/internal/preview/operator_only.go, flai/internal/preview/operator_only_test.go, flai/internal/mcpserver/verify_test.go, design/system/agent-context.md, docs/operators/runbooks/change-the-board.md, flai/internal/mcpserver/accept.go, design/issues/I-0637-the-orchestrator-may-accept-a-story-that-changes-only-the-delegate-s-role-file.md, design/issues/summary.md, flai/cmd/hostapi.go, flai/cmd/thread_acceptance.go, flai/cmd/thread_acceptance_test.go, flai/cmd/thread_decide_forms_test.go, flai/internal/agreement/ask.go, flai/internal/agreement/ask_test.go, flai/internal/decide/decide.go, flai/internal/decide/decide_test.go, flai/internal/guard/delegate_test.go, flai/internal/guard/guard_rules.go, flai/internal/guard/guard_test.go, flai/internal/hostapi/acceptance_ask_test.go, flai/internal/hostapi/hostapi.go, flai/internal/hostapi/writes_actions.go, flai/internal/mcpserver/folder.go, flai/internal/mcpserver/thread_request.go, flai/internal/threads/leave.go, flai/internal/threads/leave_test.go, design/issues/I-0638-in-a-project-that-is-a-folder-of-its-repository-the-acceptance-and-the-merge.md, flai/cmd/accept_remote.go, flai/cmd/accept_remote_test.go, flai/cmd/branch.go, flai/cmd/guard_decides_test.go, flai/internal/mcpserver/thread_decide_test.go, flai/internal/mergequeue/eligible.go, flai/internal/storygit/workflow_file.go, flai/internal/storygit/workflow_file_test.go, flai/internal/mergequeue/eligible_test.go, flai/internal/threads/summary_test.go]
after: [S-1136]
agent:
  harness: claude-code
  model: claude-opus-5-6
  config:
    effort: high
  roles:
    explore:
      model: claude-haiku-5-5
usage:
  source: log
  seconds: 13545
  priced_by: harness
  turns:
    - day: 2027-01-01
      test_runs: 23
      work: 103
    - day: 2027-01-02
      test_runs: 3
      work: 15
  subagents:
    - type: general-purpose
      runs: 7
      calls: 112
      cost: 22.5747
      last: 2027-01-01T17:43:17Z
    - type: verifier
      runs: 5
      calls: 56
      cost: 3.3336
      last: 2027-01-02T00:32:09Z
  models:
    - model: claude-opus-5-6
      input: 4262
      output: 552975
      cache_read: 74746458
      cache_write: 5951534
      cost: 62.3746
    - model: claude-sonnet-5-6
      input: 128
      output: 74336
      cache_read: 6585736
      cache_write: 772555
      cost: 3.3336
  strategic:
    - kind: planner
      seconds: 664
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 86
          output: 79122
          cache_read: 7421606
          cache_write: 521575
          cost: 7.2397
    - kind: orchestrator
      seconds: 1395
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 139
          output: 874
          cache_read: 6399512
          cache_write: 1051661
          cost: 9.5352
        - model: claude-sonnet-5-6
          input: 142
          output: 681
          cache_read: 12405239
          cache_write: 790770
          cost: 6.6264
cost_of_delay:
  value: 223.71
  by: planner-S-1137
  at: 2027-01-01T09:13:45Z
forecast:
  duration: 3h26m
  delivery: 2027-01-01T19:26:00Z
  basis: "Its own forecast of 3h26m; 3rd in the pull order with an in-progress limit of 2, behind S-1138 and S-1139."
  by: flai
  at: 2027-01-01T13:37:04Z
finalized:
  by: alex
  at: 2027-01-01T02:59:33Z
evidence:
  - criterion: "On a thread that asks for a waiver, the delegate waives the criteria it names, and each waiver records `by: delegate`, the reason, and the thread"
    commit: 0b7e04d6e9be42ae0ed24bb1ab082f25221cda78
    files: [flai/internal/decide/decide.go, flai/internal/threads/decide_forms.go, flai/internal/workitem/waivers.go, flai/internal/itemedit/criteria.go, flai/cmd/thread_decide.go, flai/internal/mcpserver/thread_decide.go]
    test: TestTheDelegateWaivesWhatAThreadAsksAbout, TestAWaiverIsWrittenOnTheStoryAndTheThread, and TestACriterionThatCannotBeWaivedIsRefused
    by: agent-S-1137
    at: 2027-01-02T00:52:45Z
  - criterion: On a permission prompt, the delegate's allow or deny reaches the waiting agent for that one path and call, and no longer needs a person's entry
    commit: 0b7e04d6e9be42ae0ed24bb1ab082f25221cda78
    files: [flai/internal/ask/ask.go, flai/internal/threads/decide_forms.go, flai/internal/mcpserver/permission.go]
    test: TestPermissionPromptTakesTheDelegatesDecision and TestTheDelegateAllowsOrDeniesAPermissionPrompt
    by: agent-S-1137
    at: 2027-01-02T00:52:47Z
  - criterion: "With `accept_reviews` on, the orchestrator asks on a thread about a story that changes a protected path, and accepts the story, or puts it in the merge queue, once the delegate agreed"
    commit: 0b7e04d6e9be42ae0ed24bb1ab082f25221cda78
    files: [flai/internal/decide/request.go, flai/internal/agreement/agreement.go, flai/internal/preview/operator_only.go, flai/internal/preview/accept.go, flai/cmd/accept.go, flai/internal/mcpserver/queue.go, flai/internal/roles/baseline/orchestrator.md]
    test: TestTheOrchestratorAcceptsWhatTheDelegateAgreedTo, TestTheQueueLandsWhatTheDelegateAgreedTo, TestTheLaneLandsWhatTheDelegateAgreedTo, and TestTheOrchestratorIsRefusedWithNoAgreementThatStands
    by: agent-S-1137
    at: 2027-01-02T00:52:48Z
  - criterion: "The agreement holds for the content of those files as the delegate read them: a rebase that leaves them alone keeps it, and a later change to one needs a new decision"
    commit: 0b7e04d6e9be42ae0ed24bb1ab082f25221cda78
    files: [flai/internal/agreement/agreement.go, flai/internal/agreement/changes.go, flai/internal/preview/operator_only.go, flai/cmd/branch.go, flai/cmd/accept_remote.go]
    test: TestWhatChangedSinceTheAgreement, TestTheRebaseOfAnAcceptanceIsJudgedBeforeItLands, and testTheForgeMergesWhatTheDelegateAgreedTo
    by: agent-S-1137
    at: 2027-01-02T00:52:49Z
  - criterion: "With the class `protected_paths` off, or the host action off, only the operator answers such a prompt or accepts such a story, as before; where auto-approve is on, a write still asks nobody"
    commit: 0b7e04d6e9be42ae0ed24bb1ab082f25221cda78
    files: [flai/internal/agreement/agreement.go, flai/internal/decide/request.go, flai/internal/preview/operator_only.go, flai/internal/threads/decide.go]
    test: TestTheWordsWithTheDelegateOffAreAsBefore, TestADelegateTurnedOffDecidesNothing, and the class and host action cases of TestTheOrchestratorIsRefusedWithNoAgreementThatStands
    by: agent-S-1137
    at: 2027-01-02T00:52:50Z
  - criterion: "The delegate cannot agree to a change of a protected file that defines the delegate itself; that stays with the operator"
    commit: 0b7e04d6e9be42ae0ed24bb1ab082f25221cda78
    files: [flai/internal/protected/protected.go, flai/internal/threads/decide_forms.go, flai/internal/agreement/agreement.go]
    test: TestAPromptForWhatDefinesTheDelegateIsLeftToTheOperator, TestTheAgreementIsRefused, and the case of what defines the delegate in TestTheOrchestratorIsRefusedWithNoAgreementThatStands
    by: agent-S-1137
    at: 2027-01-02T00:52:52Z
  - criterion: "flai gives the class `protected_paths` itself to the orchestrator's request to accept such a story"
    commit: 0b7e04d6e9be42ae0ed24bb1ab082f25221cda78
    files: [flai/internal/threads/acceptask.go, flai/internal/threads/decide.go]
    test: TestTheOrchestratorAsksAndTheDelegateAgrees
    by: agent-S-1137
    at: 2027-01-02T00:52:53Z
  - criterion: "A story that changes the board's workflow file is still accepted by the operator alone (ADR-0301 §7)"
    commit: 0b7e04d6e9be42ae0ed24bb1ab082f25221cda78
    files: [flai/internal/preview/operator_only.go, flai/internal/preview/accept.go, flai/internal/storygit/workflow_file.go, flai/internal/mergequeue/eligible.go, flai/internal/agreement/changes.go]
    test: TestTheWorkflowFileHoldsAProjectInAFolder, TestWorkflowFileIn, and the workflow file case of TestTheOrchestratorIsRefusedWithNoAgreementThatStands
    by: agent-S-1137
    at: 2027-01-02T00:52:54Z
  - criterion: The review page says who agreed and links the thread
    commit: 0b7e04d6e9be42ae0ed24bb1ab082f25221cda78
    files: [flaiover/src/lib/review.ts, flaiover/src/lib/components/Review.svelte, flaiover/src/lib/components/CriterionWaiver.svelte, flai/internal/hostapi/reads.go]
    test: vitest of review.test.ts, Review.svelte.test.ts, and CriterionWaiver.svelte.test.ts, and TestAcceptPreviewNamesTheAgreementAndTheDelegatesSettings
    by: agent-S-1137
    at: 2027-01-02T00:52:55Z
  - criterion: "A story whose branch changes anything under `roles.delegate` in `system-flow.yaml` is accepted by the operator alone."
    commit: 0b7e04d6e9be42ae0ed24bb1ab082f25221cda78
    files: [flai/internal/manifest/delegate_settings.go, flai/internal/storygit/delegate_settings.go, flai/internal/preview/operator_only.go]
    test: TestOnlyTheOperatorAcceptsAStoryThatChangesTheDelegatesSettings, TestALandingThatChangesTheDelegatesSettingsNeedsTheOperator, and TestSettingsThatCannotBeReadHoldTheStory
    by: agent-S-1137
    at: 2027-01-02T00:52:56Z
---
# S-1137 The delegate waives criteria, answers permission prompts, and agrees to the acceptance of a story that changes a protected path

## Goal

Move the three answers that only the operator could give to the delegate, so that no story stops on them.

They are a waiver, the `allow` for a path Claude Code protects, and the acceptance of a story that changed such a path. The operator chose the last one on thread TH-1829: agents improving each other over time is what delegating is for. They can turn it off.

## Acceptance criteria

- [x] On a thread that asks for a waiver, the delegate waives the criteria it names, and each waiver records `by: delegate`, the reason, and the thread
- [x] On a permission prompt, the delegate's allow or deny reaches the waiting agent for that one path and call, and no longer needs a person's entry
- [x] With `accept_reviews` on, the orchestrator asks on a thread about a story that changes a protected path, and accepts the story, or puts it in the merge queue, once the delegate agreed
- [x] The agreement holds for the content of those files as the delegate read them: a rebase that leaves them alone keeps it, and a later change to one needs a new decision
- [x] With the class `protected_paths` off, or the host action off, only the operator answers such a prompt or accepts such a story, as before; where auto-approve is on, a write still asks nobody
- [x] The delegate cannot agree to a change of a protected file that defines the delegate itself; that stays with the operator
- [x] flai gives the class `protected_paths` itself to the orchestrator's request to accept such a story
- [x] A story that changes the board's workflow file is still accepted by the operator alone (ADR-0301 §7)
- [x] The review page says who agreed and links the thread
- [x] A story whose branch changes anything under `roles.delegate` in `system-flow.yaml` is accepted by the operator alone.

## Tasks
- T-4893 A waiver can name the thread it was given on, in the story's front matter and wherever flai shows it
- T-4894 A decision can allow or deny a permission prompt and waive the criteria a thread asks about, and neither sends a story in review back
- T-4895 The agent that waits on a permission prompt gets the delegate's allow or deny, for that one path and call
- T-4896 A thread can ask for the acceptance of a story that changes a protected path, and a decision can agree to it for those files as they were read
- T-4897 flai thread decide and thread_decide take allow, deny, waive, and accept, and the orchestrator opens the thread that asks for an acceptance
- T-4898 The orchestrator's acceptance, and its enqueue, pass on a story that changes a protected path while the delegate's agreement stands, and the preview says who agreed
- T-4899 The review page says who agreed to the change of a protected path and links the thread, and a waiver links the thread it was given on
- T-4900 The role files tell the delegate when to allow, waive, and agree, and the orchestrator to ask it before it accepts such a story
- T-4901 The design, the guides, and the conventions say that the delegate may waive, answer a permission prompt, and agree to an acceptance, and how to keep each for the operator
- T-4949 flai says which settings under roles.delegate a story's branch changes

## Notes

ADR-0433, sections 5 and 7, settle how this works. Write what was built into the delegate's own subsection of `design/system/strategic-agents.md`, in place of the decision that stands there.

### Planning

Planned on 2027-01-01 by planner-S-1137, and again the same day for the tenth criterion. The plan's thread is TH-1837.

- **The tenth criterion** was added after the story was finalized. The operator confirmed it, in these words, on TH-1835 at 2027-01-01T09:08:04Z. T-4949 finds such a change, T-4896 keeps it from the delegate, and T-4898 holds the acceptance. T-4899, T-4900, and T-4901 show and describe it.
- **After.** S-1136 writes what this one reads: `flai thread decide`, the decision entry, and the two refusals this story lifts. This one also uses the delegate's host action from S-1134 and its classes from S-1135. S-1136 waits for both, so they need no entry of their own. ADR-0433 is on main.
- **An agreement must not send the story back.** S-1136 sends a story in review back to its agent on any decision of the delegate's, as on the operator's reply. When the delegate agrees to the acceptance of a story, that decision must leave the story in review, where the orchestrator then accepts it. T-4896 builds this exception. T-4894 builds the one for an allow, a deny, and a full waiver. Settled on TH-1836.
- **Touches, all files and no folder.**
  - Declared: the first 18, kept. `accept_refusal.go` may turn out to need no change, and is dropped then.
  - Design, from ADR-0433 sections 5 and 7: the decision's forms in `decide.go`, the request in `acceptask.go`, the agreement in a package of its own, the command and the tool with their tests, and the thread on a waiver, which reaches `waivers.go`, `itemedit/criteria.go`, `front-matter-fields.txt`, and `work-hierarchy.md`.
  - Design, from the tenth criterion: two new files named `delegate_settings.go`, one in `manifest` for the comparison and one in `storygit` for the read, with their tests; `accept_delegate_settings_test.go`; and `project-manifest.md`, which describes `roles.delegate`. The places that refuse were claimed already.
  - Layout, found by reading every place that names a protected path or judges the orchestrator's acceptance: `preview/accept.go`, `preview/orchestrator.go`, both `queue.go`, and `hostapi/reads.go`, with their tests. `permission.go` in the MCP server and `ask.go` hold the write. `answered.go` and `threads.go` say what sends a story in review back. The tests of `flai serve` cover code S-1136 writes.
  - Layout, for the page: `Review.svelte`, `waivers.ts`, `CriterionWaiver.svelte` with its examples, and the item page, with their tests.
  - Design, for the documents that say only the operator decides these: `workflow.md`, `agent-adapters.md`, `conventions.md`, and the three conventions here and in the template.
  - Co-change, from `flai touches suggest`: `docs/users/flai.md`, `design/system/flaiover-dashboard.md`, `docs/operators/index.md`, `docs/users/flai-reference.md`, `docs/operators/settings.md`, whose index of flags is generated with the reference, and `template/CHANGELOG.md`.
  - Left out of it: `design/adrs/README.md`, since ADR-0433 is written; `mergequeue/eligible.go`, since the operator's approval of a story that changes the delegate's settings lands from the queue as one that changes a protected path does; `manifest.go` and `settings.go`, since no setting is added; `harness.go`, whose prompts do not change; and `template/template.yaml`, which a release changes.
- **Forecast, 3h26m.** As `flai forecast` gives it for 10 criteria and 94 touches, up from 3h11m. It stands: the added work is one comparison, one blocker, and their tests. S-1100, S-1075, and S-0286 built the three parts this story extends, and took 3h07m together. S-1070, also on waivers, took 4h55m, so it may run over.
- **Delivery, 2027-01-01T17:05Z.** Adjusted from the 13:58Z `flai forecast` gives, which does not count the wait for S-1136. S-1135 is forecast to end at 10:19Z, and S-1136 would end at about 13:15Z. This story then takes its 3h26m at the pace flai reads from history. flai plays it out again after each acceptance.
- **Cost of delay, 223.71 USD a week.** As `flai cod` works it out: 3h26m of the 18h25m forecast for the nine open stories of E-0046, times its 1,200. The input, 8h lost each week, is the one the operator gave E-0046. It was 283.31 before the touches of the other stories were planned, which made their shares larger.
- **What can go wrong.** A change to the files that guard agents can now reach main with no person having read it. The operator accepted that on TH-1829. What holds is that the agreement is bound to the files' content and read again at the landing, and that the delegate's settings stay with the operator. S-1140 adds the overrule that withdraws an agreement. Until then the operator turns the class off, or answers on the thread, and the agreement no longer counts.
- 2027-01-02T01:14:29Z: moved to validate: approved by alex at 2027-01-02T01:13:20Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)
