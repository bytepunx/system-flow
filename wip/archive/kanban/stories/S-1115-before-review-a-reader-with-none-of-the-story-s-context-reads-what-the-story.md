---
id: S-1115
type: story
nature: feature
title: Before review, a reader with none of the story's context reads what the story wrote for the operator and says what it understood
status: done
parent: E-0047
owner: alex
created: 2026-12-31T05:01:41Z
updated: 2027-01-02T11:46:42Z
transitions:
  - to: ready
    at: 2027-01-02T10:05:55Z
    by: orchestrator
  - to: in-progress
    at: 2027-01-02T10:52:34Z
    by: agent-S-1115
  - to: review
    at: 2027-01-02T11:14:50Z
    by: agent-S-1115
  - to: validate
    at: 2027-01-02T11:39:16Z
    by: flai
  - to: done
    at: 2027-01-02T11:46:42Z
    by: orchestrator
blocked:
  - from: 2027-01-02T10:52:36Z
    until: 2027-01-02T10:54:26Z
    reason: awaiting the operator on TH-1799
  - from: 2027-01-02T10:57:17Z
    until: 2027-01-02T10:58:11Z
    reason: awaiting the operator on TH-1881
  - from: 2027-01-02T10:58:17Z
    until: 2027-01-02T10:59:38Z
    reason: awaiting the operator on TH-1883
  - from: 2027-01-02T11:05:59Z
    until: 2027-01-02T11:06:54Z
    reason: awaiting the operator on TH-1885
  - from: 2027-01-02T11:06:59Z
    until: 2027-01-02T11:08:02Z
    reason: awaiting the operator on TH-1886
tags: [template, cli]
topics: [communication, delegation, workflow]
touches: [template/root/design/conventions/delegation.md, design/conventions/delegation.md, template/root/design/conventions/work-management.md, design/conventions/work-management.md, template/root/.claude/agents/cold-reader.md, ".claude/agents/cold-reader.md", template/CHANGELOG.md, design/adrs/README.md, design/system/workflow.md, design/system/agent-context.md, design/system/workflow-agents.md, design/system/conventions.md, design/system/flai-cli.md, docs/users/flai.md, docs/operators/index.md, flai/internal/harness/harness.go, flai/internal/harness/harness_test.go, flai/internal/roles/roles.go, flai/internal/roles/roles_test.go, design/system/agent-adapters.md, design/adrs/0439-before-the-operator-sees-a-text-a-story-s-agent-wrote-for-them-a-cold-reader.md, design/system/flaiover-dashboard.md]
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
  seconds: 1343
  priced_by: harness
  turns:
    - day: 2027-01-02
      test_runs: 2
      hand_edits: 1
      work: 42
  subagents:
    - type: general-purpose
      runs: 8
      calls: 0
      cost: 0
      last: 2027-01-02T11:14:28Z
    - type: verifier
      runs: 2
      calls: 17
      cost: 1.0814
      last: 2027-01-02T11:12:36Z
  models:
    - model: claude-haiku-5-5
      input: 4
      output: 4232
      cache_read: 8541
      cache_write: 37053
      cost: 0.0068
    - model: claude-opus-5-6
      input: 1837
      output: 66340
      cache_read: 8611165
      cache_write: 599911
      cost: 7.7446
    - model: claude-sonnet-5-6
      input: 46
      output: 24092
      cache_read: 1316802
      cache_write: 283476
      cost: 1.0814
  strategic:
    - kind: planner
      seconds: 694
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 119
          output: 51907
          cache_read: 11567640
          cache_write: 847237
          cost: 10.5741
    - kind: orchestrator
      seconds: 696
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 105
          output: 693
          cache_read: 5222378
          cache_write: 787452
          cost: 7.6351
        - model: claude-sonnet-5-6
          input: 22
          output: 134
          cache_read: 538589
          cache_write: 132018
          cost: 0.3277
    - kind: delegate
      seconds: 258
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 81
          output: 373
          cache_read: 2692613
          cache_write: 630648
          cost: 4.1827
cost_of_delay:
  value: 87.71
  by: planner-S-1115
  at: 2027-01-02T10:04:56Z
forecast:
  duration: 46m
  delivery: 2027-01-02T11:49:00Z
  basis: "Its own forecast of 46m; 1st in the pull order with an in-progress limit of 2, behind S-1240."
  by: flai
  at: 2027-01-02T10:52:31Z
finalized:
  by: orchestrator
  at: 2027-01-02T10:05:50Z
evidence:
  - criterion: "Before the move to review, the story's agent hands a fresh sub-agent the text the story wrote for the operator, and nothing else about the story: no narrative, no diff, no conversation"
    commit: bc1e5ec3294d29957096a12d7b12b0320d4c9433
    files: [flai/internal/harness/harness.go, flai/internal/harness/harness_test.go, design/conventions/delegation.md, template/root/design/conventions/delegation.md, ".claude/agents/cold-reader.md"]
    test: TestEveryStoryAgentsPromptAsksForTheColdReadOfWhatTheOperatorReads, go-test tier of the close-out at bc1e5ec32
    by: agent-S-1115
    at: 2027-01-02T11:14:35Z
  - criterion: The convention names which text that is, at least the report the operator reads at review and the thread entries the story's agent wrote to the operator
    commit: bc1e5ec3294d29957096a12d7b12b0320d4c9433
    files: [design/conventions/delegation.md, template/root/design/conventions/delegation.md, design/conventions/work-management.md, template/root/design/conventions/work-management.md]
    test: "verifier's review at 825ffa47e; markdown and template tiers of the close-out at bc1e5ec32"
    by: agent-S-1115
    at: 2027-01-02T11:14:35Z
  - criterion: The reader answers in its own words what was done, what is true now, and what the operator has to do next, and lists each ID, term, or sentence it could not understand from the text alone
    commit: bc1e5ec3294d29957096a12d7b12b0320d4c9433
    files: [".claude/agents/cold-reader.md", template/root/.claude/agents/cold-reader.md, design/conventions/delegation.md, flai/internal/harness/harness.go]
    test: "the reader's answer to this story's report, recorded in the narrative's Decisions; TestEveryStoryAgentsPromptAsksForTheColdReadOfWhatTheOperatorReads"
    by: agent-S-1115
    at: 2027-01-02T11:14:35Z
  - criterion: The story's agent revises the text where the reader's account differs from what it meant or where the reader got lost, and records in the narrative that the read was done
    commit: bc1e5ec3294d29957096a12d7b12b0320d4c9433
    files: [design/conventions/delegation.md, template/root/design/conventions/delegation.md, flai/internal/harness/harness.go]
    test: TestEveryStoryAgentsPromptAsksForTheColdReadOfWhatTheOperatorReads, go-test tier of the close-out at bc1e5ec32
    by: agent-S-1115
    at: 2027-01-02T11:14:35Z
  - criterion: "The cold read refuses nothing: a story can move to review whatever the reader said"
    commit: bc1e5ec3294d29957096a12d7b12b0320d4c9433
    files: [design/conventions/delegation.md, template/root/design/conventions/delegation.md, flai/internal/harness/harness.go, design/system/workflow.md]
    test: "TestEveryStoryAgentsPromptAsksForTheColdReadOfWhatTheOperatorReads; the diff adds no check or refusal (verifier's review at 20aa0de38)"
    by: agent-S-1115
    at: 2027-01-02T11:14:35Z
  - criterion: "The delegation convention describes the step, in `template/` and in this repository's `design/conventions/` in the same story, and an ADR records the decision, including which sub-agent role does the read and on which model"
    commit: bc1e5ec3294d29957096a12d7b12b0320d4c9433
    files: [template/root/design/conventions/delegation.md, design/conventions/delegation.md, design/adrs/0439-before-the-operator-sees-a-text-a-story-s-agent-wrote-for-them-a-cold-reader.md]
    test: "verifier's review at 825ffa47e: both copies the same above the marker; check step of the close-out at bc1e5ec32"
    by: agent-S-1115
    at: 2027-01-02T11:14:35Z
  - criterion: The step is run on this story's own text, and the narrative records what the reader missed and what the read cost
    commit: bc1e5ec3294d29957096a12d7b12b0320d4c9433
    files: [design/system/agent-context.md]
    test: the narrative's Decisions in wip/agents/S-1115.md hold the read of this story's report, what the reader missed, 24,075 tokens and 6.9 seconds
    by: agent-S-1115
    at: 2027-01-02T11:14:35Z
---
# S-1115 Before review, a reader with none of the story's context reads what the story wrote for the operator and says what it understood

## Goal

Give each story a cold read of its prose before it goes to review.

The agent that wrote a report knows everything behind it, so it cannot see what a reader coming to it fresh would miss. No linter can see it either: a sentence can be short and plain and still mean nothing without three other files. A reader that has none of the story's context can. It reads what the story wrote for the operator, says what it took from it, and names what it could not follow. Where its account differs from what the agent meant, the agent revises the text.

## Acceptance criteria

- [x] Before the move to review, the story's agent hands a fresh sub-agent the text the story wrote for the operator, and nothing else about the story: no narrative, no diff, no conversation
- [x] The convention names which text that is, at least the report the operator reads at review and the thread entries the story's agent wrote to the operator
- [x] The reader answers in its own words what was done, what is true now, and what the operator has to do next, and lists each ID, term, or sentence it could not understand from the text alone
- [x] The story's agent revises the text where the reader's account differs from what it meant or where the reader got lost, and records in the narrative that the read was done
- [x] The cold read refuses nothing: a story can move to review whatever the reader said
- [x] The delegation convention describes the step, in `template/` and in this repository's `design/conventions/` in the same story, and an ADR records the decision, including which sub-agent role does the read and on which model
- [x] The step is run on this story's own text, and the narrative records what the reader missed and what the read cost

## Tasks
- T-4797 An ADR decides who does the cold read, on which model, on which text, and when
- T-4798 The conventions describe the cold read, and the template defines the sub-agent that does it
- T-4799 The design and the guides say when a story's prose is read cold, and by whom
- T-4800 The story agent's prompt asks for the cold read, and the reader's name is reserved
- T-4801 The story's own text is read cold, and what the reader missed and the read cost are recorded

## Notes

The operator asked for this in the assistant's conversation on 2026-12-30.

The earlier research (S-0413, `design/system/agent-prose.md`, under "A style judge at review") considered a model that scores prose against a rubric. This differs: the reader does not score style, it reports what it understood, which tests the thing the operator complains of.

Open for the planner or the story's agent to settle in the ADR:

- **Which role reads.** The verifier already runs before every move to review, but it is given the diff and the criteria, which is context the cold reader must not have. A separate launch, or a role of its own on a small model, keeps the read cold.
- **Where it sits in the close-out order.** The verifier's review runs while the close-out job runs (ADR-0405, ADR-0416). The cold read changes only prose, so it could run beside it.

The sibling story of this epic rewrites the communication convention around the reader. This one does not wait for it: the cold read is useful under either wording.

### Planning

The plan is on TH-1799. Its one choice, when a thread entry gets its read, is settled there: before the entry is posted. By the time a story goes to review its threads are settled, and no posted entry can be edited. flai confirmed that recommendation on 2027-01-02, after 48 hours without a reply from the operator.

The two questions above are answered in T-4797 as recommendations for the ADR to settle:

- **Role:** a sub-agent of its own, `cold-reader`, on `haiku` unless a trial shows it misses what `sonnet` finds. A reader on `opus` gets the same text, as the yardstick for what the two smaller models miss.
- **Order:** the report is read after the last close-out has passed, because only then does it say what is finally true. It is in the main checkout's `wip/`, so revising it needs no new close-out. This was part of the confirmed answer, so the ADR records it.

Three points come from S-1116, the research on why agent prose is hard to follow. The orchestrator accepted them on TH-1799 on 2027-01-02, and they are now in the tasks:

- The agent acts first on the reader's list of what it could not follow, and then compares the reader's account with what it meant (T-4797 and T-4798).
- The trial of models has the `opus` reader named above (T-4797).
- The ADR says that the reader is not wholly cold, because Claude Code gives each sub-agent this repository's `CLAUDE.md` (T-4797).

"The report" is read here as the narrative's Current state and Next steps, the two sections the review page shows. The first criterion's "no narrative" then means the rest of that file: the reader gets those two sections as text, not the narrative.

T-4797 comes first. T-4798, T-4799, and T-4800 follow it together, since they share no file. T-4801 comes last, because it runs the step they describe.

| Touch | Source |
|-------|--------|
| `delegation.md` in both conventions folders | Declared |
| `work-management.md` in both conventions folders, `template/CHANGELOG.md` | Co-change (50% and 63%): the first lists the steps before a move to review, the second records a change to a baseline convention |
| `cold-reader.md` under `.claude/agents/` and `template/root/.claude/agents/` | Layout: new files, where the two existing sub-agents are defined |
| `design/adrs/README.md` | Design: the ADR index. The ADR's own file has no name yet, so its task gains it as a touch when it closes |
| `workflow.md`, `agent-context.md`, `workflow-agents.md`, `conventions.md`, and `flai-cli.md` under `design/system/` | Design and co-change: each describes the sub-agents or the review before the move |
| `design/system/agent-adapters.md` | Design, asked for on TH-1799: its table lists every sub-agent definition the template ships. T-4799 changes it |
| `docs/users/flai.md`, `docs/operators/index.md` | Co-change: the guides that name the sub-agents |
| `harness.go`, `harness_test.go` under `flai/internal/harness/` | Co-change (30%): the prompt that lists a story agent's steps before review |
| `roles.go`, `roles_test.go` under `flai/internal/roles/` | Layout: the reserved names of the sub-agents |

No touch is a folder. Left out, from what co-change lists and what a search found:

- The guard's files. `flai guard` already holds any sub-agent whose definition names only read-only tools.
- The settings and dashboard files. The new sub-agent gets no `agent.roles` entry and no page of its own. Its runs and their cost are recorded by its name without a change (ADR-0370).
- `code-quality.md`, `git.md`, and the other conventions, which changed beside `delegation.md` in wider edits and do not describe this step.

The story names no other in `after`, because it reads no other story's output. The three points from S-1116 are written out in the tasks, so the story does not wait for its document. S-1001 turns the sub-agents' definitions into role files and S-0998 moves the prompt into one. T-4798, T-4799, and T-4800 say what to do if those are on main first.

- **Forecast, 46m:** flai's figure for the 20 touches, unchanged. It was 52m for 19 touches on 2026-12-31. flai's measured pace has since got quicker, which outweighs the added file. Two stories that changed nearly the same files took 32m (S-1090, the verifier's review beside the close-out) and 1h52m (S-1069, the verifier's review before every move), so the figure lies between them.
- **Cost of delay, 87.71 USD a week:** flai's figure, unchanged. It is this story's share of the 225 USD a week on its epic, E-0047: 46m of the 1h58m forecast for the epic's three open stories. The epic's figure comes from the 1h30m a week of lost time decided on TH-1798, the plan of S-1114, at 150 USD an hour. The story has no input of its own, so that `flai cod` keeps working its share out from the epic. The share changes when a forecast in the epic does; this is the one of 2027-01-02.
- 2027-01-02T11:39:16Z: moved to validate: approved by orchestrator at 2027-01-02T11:26:36Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)

### Accepted by the orchestrator

- Verified: 48965217a4c2576ba150c3ea52ab817807669619
- Lane: S-1115-20270102T113925Z
- Enqueued verified: f7dbd11e5e6d075c8b4b32606c7faf3760c26d72
- Protected paths: delegate agreed on TH-1892 at 2027-01-02T11:24:34Z, as commit f7dbd11e5e6d075c8b4b32606c7faf3760c26d72 has them
- At: 2027-01-02T11:46:42Z

Verdict: all seven criteria are met at f7dbd11e5e6d075c8b4b32606c7faf3760c26d72, and nothing found stands against acceptance. The delegate agreed on TH-1892 to the two protected files. What the read missed and cost rests on the story's own narrative, not on a run by the verifier.

- 1: flai/internal/harness/harness.go, flai/internal/harness/harness_test.go, design/conventions/delegation.md, template/root/design/conventions/delegation.md, .claude/agents/cold-reader.md
- 2: design/conventions/delegation.md, template/root/design/conventions/delegation.md, design/conventions/work-management.md, template/root/design/conventions/work-management.md, flai/internal/harness/harness.go
- 3: .claude/agents/cold-reader.md, template/root/.claude/agents/cold-reader.md, design/conventions/delegation.md, flai/internal/harness/harness.go
- 4: design/conventions/delegation.md, template/root/design/conventions/delegation.md, flai/internal/harness/harness.go, flai/internal/harness/harness_test.go
- 5: design/conventions/delegation.md, design/conventions/work-management.md, design/system/workflow.md, flai/internal/harness/harness.go
- 6: design/conventions/delegation.md, template/root/design/conventions/delegation.md, design/adrs/0439-before-the-operator-sees-a-text-a-story-s-agent-wrote-for-them-a-cold-reader.md, design/adrs/README.md
- 7: design/system/agent-context.md
