---
id: S-1115
type: story
nature: feature
title: Before review, a reader with none of the story's context reads what the story wrote for the operator and says what it understood
status: backlog
parent: E-0047
owner: alex
created: 2026-12-31T05:01:41Z
updated: 2027-01-02T09:43:14Z
transitions: []
tags: [template, cli]
topics: [communication, delegation, workflow]
touches: [template/root/design/conventions/delegation.md, design/conventions/delegation.md, template/root/design/conventions/work-management.md, design/conventions/work-management.md, template/root/.claude/agents/cold-reader.md, ".claude/agents/cold-reader.md", template/CHANGELOG.md, design/adrs/README.md, design/system/workflow.md, design/system/agent-context.md, design/system/workflow-agents.md, design/system/conventions.md, design/system/flai-cli.md, docs/users/flai.md, docs/operators/index.md, flai/internal/harness/harness.go, flai/internal/harness/harness_test.go, flai/internal/roles/roles.go, flai/internal/roles/roles_test.go, design/system/agent-adapters.md]
agent:
  harness: claude-code
  model: claude-opus-5-6
  config:
    effort: high
  roles:
    explore:
      model: claude-haiku-5-5
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: planner
      seconds: 508
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 78
          output: 45753
          cache_read: 9046028
          cache_write: 685104
          cost: 8.2054
    - kind: orchestrator
      seconds: 331
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 59
          output: 371
          cache_read: 2317766
          cache_write: 443646
          cost: 3.5266
    - kind: delegate
      seconds: 38
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 5
          output: 19
          cache_read: 235165
          cache_write: 46348
          cost: 0.3031
draft: true
forecast:
  duration: 46m
  delivery: 2027-01-03T01:05:00Z
  basis: "Its own forecast of 46m; 17th in the pull order with an in-progress limit of 2, behind S-1145, S-1235, S-1240, S-1114, S-0997, S-1118, S-0241, S-1014, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006 and S-1007."
  by: flai
  at: 2027-01-02T09:43:14Z
---
# S-1115 Before review, a reader with none of the story's context reads what the story wrote for the operator and says what it understood

## Goal

Give each story a cold read of its prose before it goes to review.

The agent that wrote a report knows everything behind it, so it cannot see what a reader coming to it fresh would miss. No linter can see it either: a sentence can be short and plain and still mean nothing without three other files. A reader that has none of the story's context can. It reads what the story wrote for the operator, says what it took from it, and names what it could not follow. Where its account differs from what the agent meant, the agent revises the text.

## Acceptance criteria

- [ ] Before the move to review, the story's agent hands a fresh sub-agent the text the story wrote for the operator, and nothing else about the story: no narrative, no diff, no conversation
- [ ] The convention names which text that is, at least the report the operator reads at review and the thread entries the story's agent wrote to the operator
- [ ] The reader answers in its own words what was done, what is true now, and what the operator has to do next, and lists each ID, term, or sentence it could not understand from the text alone
- [ ] The story's agent revises the text where the reader's account differs from what it meant or where the reader got lost, and records in the narrative that the read was done
- [ ] The cold read refuses nothing: a story can move to review whatever the reader said
- [ ] The delegation convention describes the step, in `template/` and in this repository's `design/conventions/` in the same story, and an ADR records the decision, including which sub-agent role does the read and on which model
- [ ] The step is run on this story's own text, and the narrative records what the reader missed and what the read cost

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

- **Role:** a sub-agent of its own, `cold-reader`, on `haiku` unless a trial shows it misses what `sonnet` finds.
- **Order:** the report is read after the last close-out has passed, because only then does it say what is finally true. It is in the main checkout's `wip/`, so revising it needs no new close-out. This was part of the confirmed answer, so the ADR records it.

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

The story names no other in `after`, because it reads no other story's output. S-1001 turns the sub-agents' definitions into role files and S-0998 moves the prompt into one. T-4798, T-4799, and T-4800 say what to do if those are on main first.

- **Forecast, 46m:** flai's figure for the 20 touches, unchanged. It was 52m for 19 touches on 2026-12-31. flai's measured pace has since got quicker, which outweighs the added file. Two stories that changed nearly the same files took 32m (S-1090, the verifier's review beside the close-out) and 1h52m (S-1069, the verifier's review before every move), so the figure lies between them.
- **Cost of delay:** no value yet, because neither the story nor its epic, E-0047, has an input from the operator. TH-1798, the plan of S-1114, already asks for one on the epic, with 3h a week recommended. Once it is set, this story's value is its share of the epic's by forecast.
