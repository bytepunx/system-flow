---
id: S-0997
type: story
nature: feature
title: An ADR makes the story's agent and its sub-agents built-in role files, and settles the epic's six choices with the operator
status: done
parent: E-0040
owner: alex
created: 2026-12-17T21:07:13Z
updated: 2027-01-02T12:36:48Z
transitions:
  - to: ready
    at: 2027-01-02T09:13:41Z
    by: orchestrator
  - to: in-progress
    at: 2027-01-02T11:38:59Z
    by: agent-S-0997
  - to: review
    at: 2027-01-02T12:06:10Z
    by: agent-S-0997
  - to: validate
    at: 2027-01-02T12:15:01Z
    by: flai
  - to: review
    at: 2027-01-02T12:24:06Z
    by: flai
  - to: validate
    at: 2027-01-02T12:29:35Z
    by: flai
  - to: done
    at: 2027-01-02T12:36:48Z
    by: orchestrator
blocked:
  - from: 2027-01-02T11:51:36Z
    until: 2027-01-02T11:56:36Z
    reason: awaiting the operator on TH-1898
tags: [cli, template, conventions]
topics: [cli, template, conventions]
touches: [design/adrs/README.md, design/workflows/roles/README.md, template/root/design/workflows/roles/README.md, template/CHANGELOG.md, design/adrs/0440-the-story-s-agent-the-explorer-and-the-verifier-are-built-in-role-files-in-adr.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 1361
  priced_by: harness
  turns:
    - day: 2027-01-02
      ceremony: 2
      work: 54
  subagents:
    - type: cold-reader
      runs: 1
      calls: 0
      cost: 0
      last: 2027-01-02T12:05:48Z
    - type: general-purpose
      runs: 1
      calls: 41
      cost: 3.2444
      last: 2027-01-02T11:40:12Z
    - type: verifier
      runs: 4
      calls: 23
      cost: 1.3829
      last: 2027-01-02T12:05:04Z
  models:
    - model: claude-opus-5-5
      input: 208
      output: 106954
      cache_read: 16882166
      cache_write: 507940
      cost: 8.8085
    - model: claude-sonnet-5-6
      input: 60
      output: 32944
      cache_read: 1729886
      cache_write: 352151
      cost: 1.3829
  strategic:
    - kind: planner
      seconds: 714
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 90
          output: 18724
          cache_read: 2780144
          cache_write: 114424
          cost: 1.8462
        - model: claude-opus-5-6
          input: 42
          output: 21074
          cache_read: 2949140
          cache_write: 177197
          cost: 2.4291
    - kind: orchestrator
      seconds: 747
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 39
          output: 239
          cache_read: 1224190
          cache_write: 171575
          cost: 0.5111
        - model: claude-opus-5-6
          input: 88
          output: 522
          cache_read: 3973824
          cache_write: 882154
          cost: 6.1332
        - model: claude-sonnet-5-5
          input: 1
          output: 4
          cache_read: 4272
          cache_write: 3454
          cost: 0.0065
        - model: claude-sonnet-5-6
          input: 42
          output: 243
          cache_read: 1865345
          cache_write: 310502
          cost: 1.0683
    - kind: delegate
      seconds: 83
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 12
          output: 52
          cache_read: 468386
          cache_write: 163412
          cost: 0.856
cost_of_delay:
  value: 30.88
  by: planner-E-0040
  at: 2027-01-02T09:11:48Z
forecast:
  duration: 21m
  delivery: 2027-01-02T14:27:00Z
  basis: "Its own forecast of 21m; 1st in the pull order with an in-progress limit of 2, with nothing ahead of it."
  by: flai
  at: 2027-01-02T11:38:52Z
finalized:
  by: alex
  at: 2026-12-23T00:40:10Z
evidence:
  - criterion: "An accepted ADR fixes the story role file, `design/workflows/roles/story.md`: its front matter fields with their types, meanings, and allowed values, as ADR-0207 §2 does for a strategic role, and its body as the definition's prompt with the baseline marker and `## Project additions`"
    commit: 92d4f7a0bdbbd565a39938e485d5b3033501cd34
    files: [design/adrs/0440-the-story-s-agent-the-explorer-and-the-verifier-are-built-in-role-files-in-adr.md]
    test: "ADR-0440 accepted, §1-§4 front matter table and body; verifier review at a14d11f7a and fixes; close-out passed at 92d4f7a0b"
    by: agent-S-0997
    at: 2027-01-02T12:05:39Z
  - criterion: "It names every situation `flai serve` starts or resumes a story's agent in (first start, restart, automatic restart, restart after a usage limit, a thread answered, a message from another story, sent back by flai, sent back by hand, commit-only, a formula instance, in a container or on the host), and the fields each template renders over"
    commit: 92d4f7a0bdbbd565a39938e485d5b3033501cd34
    files: [design/adrs/0440-the-story-s-agent-the-explorer-and-the-verifier-are-built-in-role-files-in-adr.md]
    test: "ADR-0440 §5 situations table checked against harness.Prompt, §6 fields; verifier review; close-out passed at 92d4f7a0b"
    by: agent-S-0997
    at: 2027-01-02T12:05:39Z
  - criterion: "It fixes the sub-agent role files, `explore.md` and `verify.md`, where their generated definitions go, and how the story role names the sub-agents it may hand work to"
    commit: 92d4f7a0bdbbd565a39938e485d5b3033501cd34
    files: [design/adrs/0440-the-story-s-agent-the-explorer-and-the-verifier-are-built-in-role-files-in-adr.md]
    test: "ADR-0440 §7 sub-agent files, generated definitions, sub_agents, cold reader; verifier review of fixes b183ca1cb and 92d4f7a0b found it met"
    by: agent-S-0997
    at: 2027-01-02T12:05:39Z
  - criterion: It names the vocabularies flai implements for the story role's grants, triggers, and task loop, and the guard's floor that no file loosens
    commit: 92d4f7a0bdbbd565a39938e485d5b3033501cd34
    files: [design/adrs/0440-the-story-s-agent-the-explorer-and-the-verifier-are-built-in-role-files-in-adr.md]
    test: "ADR-0440 §8-§11 grants, triggers, loop (names match taskdone.go), floor; verifier review; close-out passed"
    by: agent-S-0997
    at: 2027-01-02T12:05:39Z
  - criterion: "It says how a story role is chosen for a story, how `flai upgrade` treats the story role and sub-agent files, and that a story changing them is accepted by the operator alone"
    commit: 92d4f7a0bdbbd565a39938e485d5b3033501cd34
    files: [design/adrs/0440-the-story-s-agent-the-explorer-and-the-verifier-are-built-in-role-files-in-adr.md]
    test: "ADR-0440 §13 choosing a role, §14 upgrade and operator-only acceptance; verifier review; close-out passed"
    by: agent-S-0997
    at: 2027-01-02T12:05:39Z
  - criterion: Each of the six choices in E-0040's Notes is settled with the operator on a thread on this story, and the ADR records the answer and the alternatives
    commit: 92d4f7a0bdbbd565a39938e485d5b3033501cd34
    files: [design/adrs/0440-the-story-s-agent-the-explorer-and-the-verifier-are-built-in-role-files-in-adr.md]
    test: "TH-1898 on S-0997 decided by the delegate for the operator; ADR-0440 Choices for the operator records each answer and the alternatives; verifier checked against the decision"
    by: agent-S-0997
    at: 2027-01-02T12:05:39Z
  - criterion: It says that a project with no story role file runs the baseline flai carries, which renders today's prompts byte for byte
    commit: 92d4f7a0bdbbd565a39938e485d5b3033501cd34
    files: [design/adrs/0440-the-story-s-agent-the-explorer-and-the-verifier-are-built-in-role-files-in-adr.md]
    test: "ADR-0440 §15 baseline and Decision paragraph; verifier review; close-out passed"
    by: agent-S-0997
    at: 2027-01-02T12:05:39Z
  - criterion: "`design/workflows/roles/README.md`, here and in the template, names the story role and its sub-agents and links the ADR"
    commit: 92d4f7a0bdbbd565a39938e485d5b3033501cd34
    files: [design/workflows/roles/README.md, template/root/design/workflows/roles/README.md]
    test: "Both READMEs byte-identical, name story, explorer, verifier, cold reader and link ADR-0440; markdown tier passed; verifier review at 92d4f7a0b"
    by: agent-S-0997
    at: 2027-01-02T12:05:39Z
---
# S-0997 An ADR makes the story's agent and its sub-agents built-in role files, and settles the epic's six choices with the operator

## Goal

Before any code reads a story role file, one accepted ADR settles what the file is, so that every later story of E-0040 builds to one format. It makes the story's agent, the explorer, and the verifier built-in role files in ADR-0207's format, refining ADR-0207, ADR-0236, ADR-0250, and ADR-0060, and it settles the six choices in E-0040's Notes with the operator.

## Acceptance criteria

- [x] An accepted ADR fixes the story role file, `design/workflows/roles/story.md`: its front matter fields with their types, meanings, and allowed values, as ADR-0207 §2 does for a strategic role, and its body as the definition's prompt with the baseline marker and `## Project additions`
- [x] It names every situation `flai serve` starts or resumes a story's agent in (first start, restart, automatic restart, restart after a usage limit, a thread answered, a message from another story, sent back by flai, sent back by hand, commit-only, a formula instance, in a container or on the host), and the fields each template renders over
- [x] It fixes the sub-agent role files, `explore.md` and `verify.md`, where their generated definitions go, and how the story role names the sub-agents it may hand work to
- [x] It names the vocabularies flai implements for the story role's grants, triggers, and task loop, and the guard's floor that no file loosens
- [x] It says how a story role is chosen for a story, how `flai upgrade` treats the story role and sub-agent files, and that a story changing them is accepted by the operator alone
- [x] Each of the six choices in E-0040's Notes is settled with the operator on a thread on this story, and the ADR records the answer and the alternatives
- [x] It says that a project with no story role file runs the baseline flai carries, which renders today's prompts byte for byte
- [x] `design/workflows/roles/README.md`, here and in the template, names the story role and its sub-agents and links the ADR

## Tasks
- T-4224 Write the ADR, proposed, that makes the story's agent and its sub-agents built-in role files
- T-4225 Settle the ADR's six choices with the operator and accept it
- T-4226 The roles README names the story role and its sub-agents and links the accepted ADR

## Notes

- The epic's Notes list the choices and the recommendation for each. The vocabularies are lists flai implements, as a role file's conditions are (`flai/internal/roles/conditions.go`), not an expression language.
- Today `roles.ReservedRoles` refuses `role: story`, `explore`, and `verify`, and `roles.ReservedNames` refuses `explorer` and `verifier` (`flai/internal/roles/roles.go`). The ADR says which of them a built-in file may now use.
- Today only `design/workflows/board.md` is operator-only in code (`flai/internal/preview/accept.go`, `flai/internal/mergequeue/eligible.go`, `flai/internal/docedit/docedit.go`). The ADR says whether the rule covers the story role and sub-agent files alone or the whole roles folder.

### Planning

- Revisited on 2027-01-02 by planner-E-0040, against main at `f26ff7b8f`, once the epic had its cost of delay input (TH-1527). The value is new. The touches, the three tasks, the forecast, and no `after` stand. T-4224 gained a section of Notes: the starts and variations `Prompt` gained since 2026-12-29 (ADR-0418, ADR-0428, ADR-0432, ADR-0433, ADR-0436), and the answers the delegate confirmed on TH-1531, TH-1534, TH-1536, and TH-1721. T-4225 says how a decision of the delegate counts toward criterion 6.
- Revisited on 2026-12-29 by planner-S-0997, its third pass, after planner-E-0040's of the same day. The touches, the three tasks, and no `after` stand. The forecast goes down to 21m. The operator finalized this story on 2026-12-23, so its goal and criteria are as they stood.
- What the ADR must settle beyond the epic's list:
  - T-4224's Work, from planner-E-0040: three more starts of a story's agent (ADR-0401 §3, ADR-0407 §3, and S-1061's send back on a reply), the review of the diff (ADR-0405), the evidence at the head (ADR-0404), the operator's waivers (ADR-0379), and I-0514's question of whether the operator-only rule covers every file under `design/workflows/`.
  - T-4224's Notes, from this pass: the starts and variations in `harness.Prompt` that neither the Work nor criterion 2 names, and the points S-0998, S-0999, S-1001, S-1002, S-1003, and S-1005 assume the ADR decides. One is new: what runs when a project's `story.md` does not parse. A strategic role then runs the baseline (`roles.Builtin`), which could grant more than the project's file does.
  - Criterion 2 says every situation, so it covers all of them.
  - TH-1721, on S-1005, asks who may change which role works a story. The delegate confirmed on 2027-01-02 that the operator alone does, and T-4224 has it under choices 3 and 4.
- Touches, all files:
  - `design/adrs/README.md`: declared, and co-change. `flai adr new` and `flai adr accept` write the index again.
  - `design/workflows/roles/README.md` and its template copy: declared, and design (criterion 8).
  - `template/CHANGELOG.md`: declared, and co-change. The template's README changes, so the changelog takes a line under `## Unreleased`.
  - No folder touch on `design/adrs`. The ADR file takes the number `flai adr new` gives it when the story runs, and `--commit` adds it to the touches. The ADRs it refines do not change: the new one names them in `refines`.
  - Left out from `flai touches suggest`: `docs/users/flai.md` (27%), `design/system/flai-cli.md` (26%), and the other guides, designs, and conventions (10% or less). They describe what is built, and the stories that build it change them. `flai/internal/harness/harness.go` (4%) is read for the situations, not changed.
- No `after`: the story reads no other story's output. TH-1721's answer is an input to it, not a story's output.
- Tasks, one per layer, since each reads the one before: T-4224 (the ADR, proposed), T-4225 (the operator's answers and the acceptance), T-4226 (the README). This pass added Notes to T-4224 and T-4225 and changed no title, Work, or Done when.
- Forecast 21m, as `flai forecast` gives it for size 12 (101 s per unit over 6 done feature stories in the medium band). The earlier 45m rested on S-0736's forecast, not on what it took. The eight ADR stories done so far took this much agent time, each less than its forecast:
  - S-0576 11m, S-0659 10m, S-0733 12m, S-0736 11m
  - S-0883 6m, S-1008 15m, S-1015 7m, S-1030 30m
- Delivery 2027-01-02T13:13Z is flai's playout of the pull order. It counts no wait for the answers in T-4225.
- Cost of delay 30.88 USD a week: its 21m of the 17h forecast over the eleven open stories, of the 1500 USD a week E-0040 costs (`time_lost_per_cycle: 10h`, decided on TH-1527). Each share follows the forecast, so the eleven stories rank alike under `wsjf`. This one alone can start: the other ten wait for it, directly or through each other.
- 2027-01-02T12:15:01Z: moved to validate: approved by orchestrator at 2027-01-02T12:13:42Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)
- 2027-01-02T12:24:06Z: moved to review: flai serve's landing of S-0997 on state job S-0997-20270102T121502Z, as orchestrator approved it, was refused for the story's own reason: flai accept S-0997 --by=orchestrator --lane=S-0997-20270102T121502Z: exit status 1: {"ts":"2027-01-02T12:23:12.309Z","level":"INFO","msg":"lint fixed","component":"accept","item":"S-0997","paths":"wip/agents/index.md, wip/agents/orchestrator.md, wip/kanban/stories/S-1171-flai-guard-refuses-a-sub-agent-s-sh-run-of-an-untracked-script-that-holds-git.md, wip/kanban/tasks/T-5060-an-adr-says-which-script-a-task-sub-agent-may-run-without-flai-guard-judging-it.md, wip/kanban/tasks/T-5062-flai-guard-lets-a-task-sub-agent-run-the-script-files-its-story-s-in-progress.md, wip/kanban/tasks/T-5063-the-user-guide-and-the-design-say-which-scripts-a-task-sub-agent-may-run-and-i.md, wip/threads/TH-1905-plan-for-s-1171-may-a-task-sub-agent-run-any-script-its-task-names-git-commands.md"}; {"ts":"2027-01-02T12:23:12.309Z","level":"FATAL","msg":"command failed","component":"cmd","err":"rule: S-0997 cannot be accepted: the main checkout's uncommitted files hold lint the fix of the markdown tier could not fix:\n  markdown: lint-md: markdownlint-cli2 0.24.2, installed\n    markdownlint-cli2 v0.24.2 (markdownlint v0.42.2)\n    Finding: design/digest/D-0554-a-story-s-agent-works-a-task-itself-not-through-a-task-sub-agent-when-the-task.md design/digest/D-0827-a-story-s-agent-leaves-a-verifier-s-finding-that-bears-on-no-criterion-and.md design/digest/D-0843-an-owner-s-resolve-with-no-words-on-a-permission-thread-refuses-the-write-even.md design/digest/D-0877-a-story-that-adds-or-changes-a-sub-agent-s-definition-tries-it-by-handing-a.md design/issues/I-0663-adr-0440-s-table-of-the-guard-s-floor-says-every-session-flai-serve-starts-is.md design/issues/summary.md wip/agents/S-0997.md wip/agents/S-1148.md wip/agents/S-1160.md wip/agents/curator.md wip/agents/delegate.md wip/agents/index.md wip/agents/orchestrator.md wip/agents/planner.md wip/archive/kanban/epics/E-0047-agents-write-prose-a-reader-arriving-cold-can-follow.md wip/archive/kanban/stories/S-1115-before-review-a-reader-with-none-of-the-story-s-context-reads-what-the-story.md wip/kanban/board.md wip/kanban/epics/E-0040-configure-the-story-s-agent-through-data-files-its-prompts-sub-agents-grants.md wip/kanban/stories/S-0997-an-adr-makes-the-story-s-agent-and-its-sub-agents-built-in-role-files-and.md wip/kanban/stories/S-1148-flai-serve-s-auto-upgrade-restart-kills-an-assistant-turn-in-progress-and.md wip/kanban/stories/S-1160-agent-test-ts-fails-under-load-two-of-its-tests-go-on-before-the-hub-has.md wip/kanban/stories/S-1168-publishing-a-component-with-flai-template-push-has-no-host-api-method-so-the.md wip/kanban/stories/S-1170-a-container-harness-refused-for-a-checkout-with-no-git-asks-for-git-init-in-a.md wip/kanban/stories/S-1171-flai-guard-refuses-a-sub-agent-s-sh-run-of-an-untracked-script-that-holds-git.md wip/kanban/tasks/T-4224-write-the-adr-proposed-that-makes-the-story-s-agent-and-its-sub-agents-built-in.md wip/kanban/tasks/T-4225-settle-the-adr-s-six-choices-with-the-operator-and-accept-it.md wip/kanban/tasks/T-4226-the-roles-readme-names-the-story-role-and-its-sub-agents-and-links-the-accepted.md wip/kanban/tasks/T-4974-an-adr-says-the-auto-upgrade-waits-for-the-assistant-s-turns-in-flai-serve-and.md wip/kanban/tasks/T-4975-the-auto-upgrade-waits-for-the-assistant-s-turns-that-run-in-flai-serve-and.md wip/kanban/tasks/T-4976-the-operators-and-users-guides-say-that-an-upgrade-waits-for-the-assistant-s.md wip/kanban/tasks/T-4977-a-turn-that-flai-serve-s-stop-cuts-ends-failed-and-names-flai-serve-and-the.md wip/kanban/tasks/T-5019-agent-test-ts-goes-on-only-once-the-registry-has-taken-a-flai-up-refused-it-or.md wip/kanban/tasks/T-5020-agent-test-ts-checks-what-the-hub-heard-once-the-hub-has-handled-it-not-after-a.md wip/kanban/tasks/T-5021-i-0584-is-closed-naming-the-cause-the-waits-replaced-and-the-tests-that-hold-it.md wip/kanban/tasks/T-5032-an-adr-says-what-an-owner-s-resolve-of-a-permission-thread-answers-nothing.md wip/kanban/tasks/T-5033-permission-prompt-passes-over-an-owner-s-resolve-with-no-reason-and-takes-the.md wip/kanban/tasks/T-5034-the-flai-guide-and-the-design-say-what-resolving-a-permission-thread-answers.md wip/kanban/tasks/T-5035-i-0597-is-closed-with-what-fixed-it.md wip/kanban/tasks/T-5036-an-adr-says-the-merger-takes-a-story-s-rebase-merge-only-while-its-role-file.md wip/kanban/tasks/T-5037-the-merger-cannot-run-on-a-story-s-rebase-merge-while-the-project-s-merger-role.md wip/kanban/tasks/T-5038-the-story-s-agent-is-told-when-a-merger-run-on-its-rebase-merge-ends-and-which.md wip/kanban/tasks/T-5039-the-design-and-the-guides-say-that-an-older-merger-role-file-leaves-a-story-s.md wip/kanban/tasks/T-5040-flai-check-advises-on-a-merger-role-file-that-does-not-cover-a-story-s-rebase.md wip/kanban/tasks/T-5041-i-0607-is-closed-with-what-fixed-it.md wip/kanban/tasks/T-5042-flai-s-markdown-lint-turns-a-rule-off-when-its-options-say-enabled-false-as.md wip/kanban/tasks/T-5043-i-0615-is-closed-with-what-fixed-it.md wip/kanban/tasks/T-5044-the-tests-of-flai-cmd-start-without-the-session-s-claude-project-dir-and-a-test.md wip/kanban/tasks/T-5045-i-0633-is-closed-naming-the-change-that-fixed-it.md wip/kanban/tasks/T-5046-pushing-a-template-version-that-is-already-on-its-remote-answers-that-there-is.md wip/kanban/tasks/T-5047-publish-component-publishes-one-template-component-to-its-own-remote-under-the.md wip/kanban/tasks/T-5048-a-publish-whose-template-push-failed-carries-the-button-that-publishes-that.md wip/kanban/tasks/T-5049-the-publish-preview-names-each-released-template-version-that-its-own-remote.md wip/kanban/tasks/T-5050-the-publish-banner-keeps-a-failed-publish-in-view-and-draws-the-button-that.md wip/kanban/tasks/T-5051-the-operators-guide-no-longer-lists-publishing-a-component-as-a-shell-step-and.md wip/kanban/tasks/T-5052-item-edit-takes-clear-provider-which-removes-a-story-s-retired-provider-and.md wip/kanban/tasks/T-5053-the-refusal-of-a-start-whose-agent-names-a-retired-provider-carries-remove-the.md wip/kanban/tasks/T-5054-the-guides-and-the-design-name-remove-the-provider-in-place-of-the-command-and.md wip/kanban/tasks/T-5055-main-init-makes-the-project-s-folder-a-git-repository-or-writes-a-missing-git.md wip/kanban/tasks/T-5056-main-status-says-when-the-main-checkout-has-no-git-or-no-git-config-and-serves.md wip/kanban/tasks/T-5057-the-container-harness-s-refusal-of-a-checkout-with-no-git-or-no-git-config.md wip/kanban/tasks/T-5058-ops-main-checkout-draws-a-project-with-no-git-a-missing-git-config-and-a.md wip/kanban/tasks/T-5059-the-operators-guide-no-longer-lists-git-init-for-a-container-harness-as-a-shell.md wip/kanban/tasks/T-5060-an-adr-says-which-script-a-task-sub-agent-may-run-without-flai-guard-judging-it.md wip/kanban/tasks/T-5061-flai-guard-takes-git-for-each-ref-git-cherry-and-git-merge-file-to-standard.md wip/kanban/tasks/T-5062-flai-guard-lets-a-task-sub-agent-run-the-script-files-its-story-s-in-progress.md wip/kanban/tasks/T-5063-the-user-guide-and-the-design-say-which-scripts-a-task-sub-agent-may-run-and-i.md wip/threads/TH-1897-plan-for-s-1164-resolving-a-permission-thread-without-a-reason-no-longer.md wip/threads/TH-1898-adr-0440-six-choices-on-making-the-story-s-agent-and-its-sub-agents-role-files.md wip/threads/TH-1899-plan-for-s-1165-a-project-with-an-older-merger-role-file-gets-its-rebase.md wip/threads/TH-1900-plan-for-s-1166-flai-s-markdown-lint-turns-a-rule-off-on-enabled-false-in-two.md wip/threads/TH-1901-plan-for-s-1167-the-tests-of-flai-cmd-no-longer-inherit-the-session-s-project.md wip/threads/TH-1902-plan-for-s-1168-a-template-whose-own-push-failed-is-published-from-the-board-in.md wip/threads/TH-1903-plan-for-s-1169-a-story-s-retired-provider-is-removed-with-a-button-on-the.md wip/threads/TH-1904-plan-for-s-1170-a-project-whose-git-keeps-a-containerised-agent-from-starting.md wip/threads/TH-1905-plan-for-s-1171-may-a-task-sub-agent-run-any-script-its-task-names-git-commands.md\n    Linting: 75 files\n    [Error: ENOENT: no such file or directory, open '/home/alex/git/bytepunx/system-flow/wip/kanban/tasks/T-5060-an-adr-says-which-script-a-task-sub-agent-may-run-without-flai-guard-judging-it.md'] {\n      errno: -2,\n      code: 'ENOENT',\n      syscall: 'open',\n      path: '/home/alex/git/bytepunx/system-flow/wip/kanban/tasks/T-5060-an-adr-says-which-script-a-task-sub-agent-may-run-without-flai-guard-judging-it.md'\n    }\n    exit status 2\ncorrect them in the main checkout and run flai accept S-0997 again","actions":[{"method":"accept.run","params":{"id":"S-0997"},"label":"Accept","follow":{"kind":"run"},"confirm":"Accept S-0997? Its work merges into main and the story is archived."}]}; flai returned it to review and withdrew its approval, so it lands once it is approved again (ADR-0394 choice 7)
- 2027-01-02T12:29:35Z: moved to validate: approved by orchestrator at 2027-01-02T12:28:23Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)

### Accepted by the orchestrator

- Verified: d5f0d73543f92e9649b0b3a1a9cfc5655d186d6d
- Lane: S-0997-20270102T122936Z
- Enqueued verified: fa52ae7b35bf968948ae0c02168601bd5347a7ab
- At: 2027-01-02T12:36:48Z

Verdict: all eight criteria are met at fa52ae7b35bf968948ae0c02168601bd5347a7ab, and nothing found blocks acceptance.

- 1: design/adrs/0440-the-story-s-agent-the-explorer-and-the-verifier-are-built-in-role-files-in-adr.md
- 2: design/adrs/0440-the-story-s-agent-the-explorer-and-the-verifier-are-built-in-role-files-in-adr.md
- 3: design/adrs/0440-the-story-s-agent-the-explorer-and-the-verifier-are-built-in-role-files-in-adr.md
- 4: design/adrs/0440-the-story-s-agent-the-explorer-and-the-verifier-are-built-in-role-files-in-adr.md
- 5: design/adrs/0440-the-story-s-agent-the-explorer-and-the-verifier-are-built-in-role-files-in-adr.md
- 6: design/adrs/0440-the-story-s-agent-the-explorer-and-the-verifier-are-built-in-role-files-in-adr.md
- 7: design/adrs/0440-the-story-s-agent-the-explorer-and-the-verifier-are-built-in-role-files-in-adr.md
- 8: design/workflows/roles/README.md, template/root/design/workflows/roles/README.md
