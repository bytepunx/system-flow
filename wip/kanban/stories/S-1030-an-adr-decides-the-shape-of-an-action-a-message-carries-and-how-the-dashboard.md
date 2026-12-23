---
id: S-1030
type: story
nature: research
title: An ADR decides the shape of an action a message carries and how the dashboard follows it, and settles where each step in E-0043's inventory lands
status: backlog
parent: E-0043
owner: alex
created: 2026-12-23T03:48:55Z
updated: 2026-12-23T04:24:57Z
transitions: []
tags: [dashboard, cli, docs]
topics: [dashboard, workflow]
touches: [design/adrs/0402-a-step-the-operator-is-told-to-take-is-an-action-the-dashboard-draws-as-a-button.md, design/adrs/README.md, design/system/flaiover-dashboard.md, design/system/flai-cli.md, docs/operators/index.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: orchestrator
      seconds: 23
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 10
          output: 51
          cache_read: 365669
          cache_write: 26000
          cost: 0.1466
forecast:
  duration: 2h
  delivery: 2026-12-24T01:47:00Z
  basis: "Raised from flai forecast's 13m: an ADR settled with the operator over about 60 inventoried places in two sub-projects, against S-1028's 1h20m for one dashboard page."
  by: system-flow
  at: 2026-12-23T04:12:17Z
finalized:
  by: alex
  at: 2026-12-23T04:24:57Z
---
# S-1030 An ADR decides the shape of an action a message carries and how the dashboard follows it, and settles where each step in E-0043's inventory lands

## Goal

Every later story of E-0043 builds on one decision: what a step the operator is told to take looks like as data, where it travels, and how the dashboard shows the run it starts. This story checks and completes the epic's inventory, writes that decision as an ADR, and settles with the operator where each inventoried step lands: a button through an existing host API method, a button through a new method, or a row in the operators guide that keeps it in a shell.

Today each message names a command in prose. `channel.Error` (`flai/internal/channel/channel.go`) already carries `data`, and `notEnabled` (`flai/internal/hostapi/writes_outcome.go`) puts `{action, enable}` there. Each page draws that `enable` text as a command to type. There is no generic record of a run the host API starts: each kind has its own status, such as `resolve.status`, the ADR-0357 job events in `flai/internal/serve/jobwatch.go`, the image job, and the upgrade watch.

## Acceptance criteria

- [ ] The inventory in E-0043's Notes is checked against the code and completed. Each row names its file, line, function, the text it writes, and its audience. Rows include those the epic's inventory missed, such as `flai/internal/serve/role.go`, `plan.go`, `analyze.go`, `lane.go`, `budget.go`, `notify.go`, `components.go`, the `rule:` refusals in `flai/cmd/accept.go`, and the dashboard's hard-coded `flai serve agent set`, `flai serve project add`, `flai config set dashboard.tag`, and `flai host start` notices. The inventory is kept as a table in `design/system/flaiover-dashboard.md`, in a new section on actions.
- [ ] A new ADR decides the shape of an action: its host API method, its parameters, its label, the host action it needs, and how it is followed. It decides how an action rides on a thread entry, on a send-back, on a host API refusal (`channel.Error.data`), and on a page notice. It also decides how the words beside the action read for the operator and for a story's agent, as epic outcome 5 requires.
- [ ] The ADR decides how the dashboard follows each action. For each method that already has a status, it names that status: `resolve.status`, the ADR-0357 `kluster` and `checks` events, the image job, the agent dots, the upgrade watch, the merge queue, and the validating lane. For actions with none, it decides on a generic run record that the host API keeps and serves, or on another mechanism, with its read method and its event.
- [ ] The ADR decides how a button behaves while its host action is off: it says which action is off and offers **Turn on** while `settings` is on. It confirms that nothing ADR-0039, ADR-0086, ADR-0158, ADR-0267, or ADR-0385 § 5 keeps in a shell becomes a button.
- [ ] Each inventory row has a settled place, agreed with the operator on a thread on this story: an existing method, a new method in one of E-0043's stories, or the shell with a reason. The rows still open in the epic, such as `git worktree repair`, `flai mcp start`, `flai design init`, and putting the main checkout right, are settled too. The new-method drafts of E-0043 match what was settled, and the thread names any draft to drop or add.
- [ ] The operators guide's [What you still do in a shell](../../../docs/operators/index.md#what-you-still-do-in-a-shell) lists each row kept in a shell, with its reason, and names the E-0043 story that removes each gap.

## Tasks
- T-4377 Check and complete E-0043's inventory against the code, as a table in the dashboard design
- T-4378 Write the ADR: a step the operator is told to take is an action, its shape, where it rides, and how the dashboard follows it
- T-4379 Settle each inventory row's place with the operator, and write it in the design table and the operators guide's shell list

## Notes

The epic's proposed story 1. The stories after it read the ADR, so nothing of E-0043 starts before this is done.

### Planning

Touches, where each came from:

| Touch | Source |
|-------|--------|
| `design/adrs/0402-…md`, `design/adrs/README.md` | Criteria 2 to 4. 0402 is a prediction: S-1029 is writing 0401 now. `flai task done` narrows the touch to the file written. |
| `design/system/flaiover-dashboard.md` | Criterion 1 and design: the inventory table goes in a new actions section. |
| `design/system/flai-cli.md` | Co-change, 32%: the shape of an action on a thread entry and in a refusal's data is flai's design as well as the dashboard's. |
| `docs/operators/index.md` | Criterion 6. |

Not taken: `docs/users/flai.md` (31%) and `docs/users/flaiover.md` (29%). The user guides change with the stories that build the buttons. No folder touch.

No `after`: the story builds on ADR-0385 and on the epic's inventory, both already on main.

Figures:

- Forecast 2h, raised from `flai forecast`'s 13m. That rate is the median over only five research stories, and the size counts six criteria and four touches. The work reads about 60 places in `flai/` and `flaiover/src`, writes an ADR, and settles each row with the operator on a thread. S-1028, one dashboard page, took 1h20m of agent time.
- Cost of delay: waiting for the epic's input on TH-1580.
