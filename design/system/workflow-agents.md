---
title: Agents in the workflow, for testing and close-out
updated: 2027-01-02
status: active
topics: [agents, workflow, cli]
---

# Agents in the workflow, for testing and close-out

The finding of S-0951, for E-0038. One story's agent writes a story's code, runs its tests, and closes it out, all on one harness and model. The close-out itself is a script `flai serve` runs as a job, with no model ([ADR-0229](../adrs/0229-the-close-out-runs-as-a-flai-serve-job-the-story-s-agent-asks-for-with-the.md)). The operator wants agents of their own for testing and for close-out work, so that a cheaper or a stronger model, or another harness, can take each. They also want each agent pluggable into the workflow file, `design/workflows/board.md` ([ADR-0301](../adrs/0301-the-board-is-a-workflow-file-design-workflows-board-md-whose-front-matter-names.md)). Today that file's states' `runs` and transitions' `verify` name only suites and the cluster's steps. This document says what each part does today, sets out designs for a testing agent and a close-out agent, and recommends one. The operator's decision is recorded at the end.

## Today

Five parts take a story from its start to its acceptance:

- the story's agent, which does the work;
- the close-out job, which verifies it before review;
- the jobs that send a story back to its agent;
- the explorer and the verifier, which the agent hands reading to;
- the cold reader, which the agent gives the texts it wrote for the operator;
- the workflow file, which says what a move needs and what a state runs.

Only the story's agent and its three sub-agents run a model.

### The story's agent

`flai serve` starts one agent per story when the story enters `ready` and the in-progress limit has room ([ADR-0043](../adrs/0043-flai-serve-starts-a-ready-story-s-agent-whenever-the-in-progress-limit-has-room.md)). The launch is `launcher.startOf` in `flai/internal/serve/agents_start.go`.

- **Its harness and model.** The agent is the story's `agent:` block. It is copied from the manifest's `agent:` when the story is made ([ADR-0037](../adrs/0037-a-story-carries-its-agent-copied-from-the-project-s-default-when-it-is-made.md)). A story that names no harness takes the project's default as it stands at the start ([ADR-0251](../adrs/0251-a-story-whose-agent-names-no-harness-is-started-with-the-project-s-default.md), [ADR-0261](../adrs/0261-a-story-or-strategic-agent-that-names-no-harness-falls-back-after-the-project-s.md)). The block holds `harness`, `model`, `provider`, `config`, `image`, and `roles` (`manifest.Agent` in `flai/internal/manifest/agent.go`).
- **Its prompt.** `harness.Prompt` in `flai/internal/harness/harness.go` builds it: `startStory` for a new story, and branches of its own for a resume, an answered thread, and a send back. Its rules name `task_done`, `verify`, and the close-out. The agent asks `flai serve` for the close-out with the MCP tool `verify` and waits for the `verified` event. It runs the close-out script itself only when `verify` says `flai serve` is not running.
- **What it does.** From `story_start` to the move to review, it does everything:
  - writes or reviews the tasks;
  - edits the code;
  - runs the tests of what it changed with `flai test`;
  - closes each task with `task_done`;
  - asks for the close-out;
  - reads a failed close-out with `flai verify S-nnnn --last`, fixes what it names, and asks again;
  - ticks the criteria and moves the story to review.

  Every step runs on the story's one harness and model, the test runs and the fixes after a failed close-out included.
- **Its definition.** The story's agent has no role file. `roles.ReservedRoles` in `flai/internal/roles/roles.go` reserves its verb, `story`.

### The close-out job

The close-out verifies a story at its branch's head before review. It runs no model ([ADR-0229](../adrs/0229-the-close-out-runs-as-a-flai-serve-job-the-story-s-agent-asks-for-with-the.md)).

- **The request.** The MCP tool `verify`, or `flai verify S-nnnn --job`, writes a request under `.flai-cache/verify/jobs/` (`closeout.Dir` in `flai/internal/closeout/closeout.go`). `flai serve`'s verify pass takes it within a second (`flai/internal/serve/verifyjob.go`). It answers the job's id at once. At a clean commit the verify record holds a passing verdict for, it answers that verdict and runs nothing.
- **What it runs.** `scripts/close-out.sh S-nnnn -m <message>` in the story's worktree, or `flai verify S-nnnn --record-issues` where the project has no script:
  1. `flai verify S-nnnn --record-issues`: no rebase left unfinished, the branch contains main, the narrative's state is written, `flai check --strict` scoped to the story, then the test and lint tiers the branch's paths select, cheapest first.
  2. When that stops at sync, the script commits what is outstanding, runs `flai stream sync`, and verifies again, at most three rounds ([ADR-0310](../adrs/0310-a-close-out-whose-first-flai-verify-stops-at-sync-syncs-and-verifies-again.md)).
  3. It commits what is outstanding and checks again with `flai verify --sync-only` that the branch contains main.
- **The suites it runs.** `verify.NeededSuites` in `flai/internal/verify/suites.go` reads the `verify` of each transition out of the story's state. It runs every suite when one gives `all` or none gives `verify` ([ADR-0312](../adrs/0312-a-tier-belongs-to-a-suite-and-the-workflow-file-names-the-suites-a-transition.md) §2).
- **The verdict.** `passed`, `stopped` at a named step, `failed`, or `interrupted` (`closeout.Verdict*`). The job's end appends a `verified` event, which only the story's agent and readers with no story of their own receive.
- **A failed close-out.** Nothing in `verifyjob.go` moves the story or starts a model. The story's agent asked for the job and is still running. It reads the findings, fixes them on its own model, commits, and asks again. A verifier sub-agent never runs the close-out ([ADR-0110](../adrs/0110-a-story-s-agent-runs-the-close-out-which-runs-flai-verify-itself-before-review.md)).

### The jobs that send a story back

Two jobs of `flai serve` run tests with no model while a story waits, and hand a failure back to the story's agent:

- **Rebase and resolve** ([ADR-0313](../adrs/0313-rebase-and-resolve-runs-as-a-flai-serve-job-that-rebases-a-review-story-s.md)), `resolveJob` in `flai/internal/serve/resolvejob.go`. It rebases a story in review onto main and runs the close-out. On a conflict or a failed step, `sendBack` moves the story back to `in-progress` with a thread.
- **The state job** ([ADR-0312](../adrs/0312-a-tier-belongs-to-a-suite-and-the-workflow-file-names-the-suites-a-transition.md) §4, S-0810), in `flai/internal/serve/statejob.go`. It runs a state's `runs` (below). On a stopped rebase or a failed suite, it sends the story back by the state's send-back transition, with the thread `sendback.StateJobTitle`. In the validating lane a rebase that stops on conflicts is the exception: the story returns to review with its approval kept while the merger or its agent settles them, and is sent back only when neither can (S-1029, [ADR-0401](../adrs/0401-when-main-s-head-moves-flai-serve-rebases-each-story-waiting-before-the.md) §5, [workflow.md](workflow.md#what-a-landing-does-to-each-open-story-s-1029)).

A send back starts the story's agent again, resuming its session, with a prompt that says to fix the branch, close out, and move to review again (`agents_start.go`, and the send-back branch of `harness.Prompt`). The fix runs on the story's agent's harness and model. The merge queue's batch sends back the story a red batch is bisected to in the same way (`flai/internal/mergequeue/batch.go`).

### The explorer and the verifier

The story's agent hands reading to two sub-agents of its own session ([ADR-0059](../adrs/0059-a-story-s-agent-hands-search-test-runs-and-verification-to-an-explorer-and-a.md), [ADR-0110](../adrs/0110-a-story-s-agent-runs-the-close-out-which-runs-flai-verify-itself-before-review.md)).

| | Explorer | Verifier |
|-|----------|----------|
| Role verb | `explore` | `verify` |
| Definition | `.claude/agents/explorer.md`, from `template/root/.claude/agents/` | `.claude/agents/verifier.md`, from the same folder |
| Tools | `Read`, `Grep`, `Glob`, and flai's read MCP tools | the same, with `Bash` |
| Model in the definition | `haiku` | `sonnet` |
| Does | Finds and reads code, design, and logs, and answers with paths | Reviews the story's diff against its criteria and the conventions while the first close-out runs, and each fix while the close-out runs again, never running the tests ([ADR-0405](../adrs/0405-before-every-move-to-review-a-story-s-agent-has-its-verifier-review-the-diff-at.md), [ADR-0416](../adrs/0416-a-story-s-agent-has-its-verifier-review-the-diff-while-the-first-close-out-runs.md)). It reads the last `flai verify` result only when its prompt says the run has ended |
| May change | Nothing | Nothing |

- **Their model.** The story's `agent.roles` map gives each role verb its own `harness`, `model`, and `config` (`manifest.Role`; [ADR-0065](../adrs/0065-a-story-s-agent-carries-a-model-per-sub-agent-role-and-claude-code-runs-each.md)). For `claude-code`, `subAgents` in `flai/internal/harness/adapters.go` reads the definition named in `claudeCodeRoles` and passes it with the role's model in `--agents`. The definition file gives everything but the model.
- **Their limits.** `flai guard` refuses a sub-agent any call that changes a work item, a thread, or the repository's history ([ADR-0060](../adrs/0060-a-claude-code-pretooluse-hook-flai-guard-refuses-any-sub-agent-s-call-that.md)), and a read-only sub-agent a shell command that writes a file ([ADR-0141](../adrs/0141-flai-guard-refuses-a-read-only-sub-agent-a-shell-command-that-writes-a-file.md)). Only the story's agent commits, moves items, and asks the designer.
- **The cold reader.** A third sub-agent, `cold-reader`, is defined in `.claude/agents/cold-reader.md`, from the template's folder as the other two are, on `sonnet` and with `Read` alone ([ADR-0439](../adrs/0439-before-the-operator-sees-a-text-a-story-s-agent-wrote-for-them-a-cold-reader.md)). It is given one text the story's agent wrote for the operator, and nothing else about the story. It says what it understood, then what it could not follow, and the agent revises the text. It does not prime, changes nothing, and holds nothing. It has no role verb, so `agent.roles` does not reach it: its `model` line sets its model.
- **Their names.** `roles.ReservedNames` reserves the definitions' names, `explorer`, `verifier`, and `cold-reader`. `roles.ReservedRoles` reserves the verbs `story`, `explore`, and `verify`. `conventions.SubAgentRoles` lists `explore` and `verify`. A convention's `roles` front matter names who reads it ([ADR-0068](../adrs/0068-a-convention-s-roles-list-every-agent-that-reads-it-the-story-s-agent-included.md)), and `flai prime --role explore|verify` gives each a smaller pack.

### The workflow file's `runs` and `verify`

The workflow file names test suites and the cluster's two steps, and nothing else ([ADR-0301](../adrs/0301-the-board-is-a-workflow-file-design-workflows-board-md-whose-front-matter-names.md), [ADR-0312](../adrs/0312-a-tier-belongs-to-a-suite-and-the-workflow-file-names-the-suites-a-transition.md), [ADR-0359](../adrs/0359-a-transition-s-verify-gives-when-path-patterns-per-suite-so-that-while-the.md)). The types are in `flai/internal/workflow/suites.go`, and the keys each mapping takes in `flai/internal/workflow/fields.go`.

| Key | Where | Takes | What reads it |
|-----|-------|-------|---------------|
| `verify` | a transition | `suites` (a list or `all`), `severity` (`refuse` or `warn`), `when` (path patterns per suite) | The `verified` rule of the move (`workflow.MoveRules`, `rules.go`), and the close-out's choice of suites (`verify.NeededSuites`). The acceptance's `verify` is what the merge queue and `verify_behind_main` judge. |
| `runs` | a state | `suites` (a list or `all`), `kluster` (`deploy`, `checks`) | `flai serve`'s state job, on each entry into the state |
| `verify_at` | the file | `batch`, `publish`, `ci`, each suites | The merge queue's batch, `flai release --pending`, and `flai test --at ci` |

- **The state job.** `lookStates` in `statejob.go` looks every ten seconds for a story that entered a state whose `runs` name something, once per entry. It rebases the branch onto main. It runs each suite as `flai verify S-nnnn --all --suite <suite>`, in the story's container when its agent runs in one ([ADR-0274](../adrs/0274-the-close-out-of-a-story-whose-agent-runs-in-a-container-runs-its-verify-in.md)). On the host it runs the flai the worktree's manifest names in `flai.command`, else flai serve's own ([ADR-0419](../adrs/0419-when-the-manifest-in-a-story-s-worktree-names-flai-command-the-state-job-runs.md)). In the validating lane it adds `--over` with the commit of main it rebased over, and alone judges main's later moves ([ADR-0426](../adrs/0426-a-validating-lane-s-state-job-has-flai-verify-judge-the-branch-over-the-commit.md)). It then waits for the kluster pass to deploy and check. A pass leaves the story where it is. A failure sends it back, as above, save the lane's conflicted rebase, which returns it to review. Its record is `S-nnnn.state.json` and its output `S-nnnn.state.log`, and `flai serve` tells the dashboard as it starts ([ADR-0355](../adrs/0355-flai-serve-tells-the-dashboard-when-a-state-s-runs-job-starts-and-the-review.md)).
- **This repository's file.** `validate` runs `{suites: [integration, smoke], kluster: [deploy, checks]}`. The moves to review and into `validate` give `verify: {suites: [static, behavior], severity: warn}` ([ADR-0411](../adrs/0411-this-repository-s-close-out-runs-no-integration-tier-it-runs-the-short-go-tests-of.md)), so no close-out runs an integration tier. The acceptance gives `{suites: all, …}`, with `when` limiting `integration` and `smoke` to stories that touch `flai/**` or `template/**`. `verify_at` is `{batch: all, ci: all}`.
- **The parse and the check.** The parse is strict (`yaml.Strict()` in `workflow.go`), so an unknown key refuses the file, and with it every flai command but `flai check` ([ADR-0307](../adrs/0307-flai-reads-the-workflow-file-of-the-checkout-it-opens-refuses-to-open-a.md)). `flai check` reports:
  - `workflow.file` for a file that does not parse;
  - `workflow.suite` for a suite no tier has;
  - `workflow.suite-unnamed` for a suite no step names;
  - `workflow.state`, `workflow.unreachable`, `workflow.dead-end`, `workflow.no-pull`, and `workflow.no-accept` for the board's shape (`flai/internal/check/check_workflow.go`, `flai/internal/workflow/validate.go`).
- **What it cannot name.** A state's `runs` and a transition's `verify` name no agent, role, or model. A transition has no `runs` of its own.

### Strategic roles and their triggers

A strategic role is a markdown file under `design/workflows/roles/` ([ADR-0207](../adrs/0207-a-strategic-role-is-a-markdown-file-under-design-workflows-roles-whose-front.md)). The baseline ships seven: planner, orchestrator, analyzer, curator, assistant, merger, and delegate. A project may define more.

- **What a file holds.** The `roles.Role` struct in `flai/internal/roles/roles.go`: `name`, `role`, `definition` (its harness definition's `description`, `tools`, `model`), `action`, `trigger`, `item` (`epic`, `story`, or none), `topics`, `works_story`, `charge`, `tools`, `commands`, `files`, `permissions`, `indicator`, and `start`, a `text/template` prompt ([ADR-0250](../adrs/0250-a-role-file-s-start-prompt-is-a-text-template-in-its-front-matter-s-start-field.md)).
- **When it starts.** A trigger names an event or a schedule. The event `moved` with the condition `{to: <state>}` starts a role when an item enters any state of the workflow ([ADR-0304](../adrs/0304-a-role-file-names-the-state-a-move-goes-to-with-one-condition-to-written-when.md)). The orchestrator's file starts it on `{event: moved, when: {to: review}}`. The event `thread` under `awaits-delegate` starts the delegate on a thread that awaits the operator ([strategic-agents.md](strategic-agents.md#how-the-delegate-starts)). The event `verified` under `passed-in-review` starts it on a passed close-out of a story in review ([ADR-0329](../adrs/0329-a-passed-close-out-or-rebase-and-resolve-job-of-a-story-still-in-review-starts.md)). A run is also started by hand, or by a formula's role step, with `role_run` (`RunRole` in `flai/internal/serve/role.go`).
- **What it may do.** A role reads what every agent reads and writes only what its file lists. `files` lets it edit under folders. `works_story: true` lets it make a story's agent's calls: `story_start`, `task_done`, `criteria_tick`, `stream_state`, the message tools, and the moves to in-progress and review. Every built-in role sets `works_story: false`. A role runs in the main checkout, or in a container that mounts it ([ADR-0247](../adrs/0247-a-strategic-agent-s-container-mounts-the-main-checkout-read-write-at-its-host.md)), not in a story's worktree.
- **Its harness and model.** `Manifest.RoleAgent` in `flai/internal/manifest/manifest_roles.go` takes them from the manifest: `planning.agent`, `orchestration.agent`, `analysis.agent`, `digest.agent`, or `roles.<name>.agent`, each over the project's `agent:`. The file's `definition.model` feeds only the generated definition.
- **Its names.** A role file may not be named `explorer`, `verifier`, or `cold-reader`, nor take the verbs `story`, `explore`, or `verify`. The host actions in `roles.ReservedActions` are no role's. The built-in roles' actions, `plan`, `orchestrate`, `analyze`, `curate`, `assistant`, `delegate`, and the merger's `template-upgrade` and `rebase-merge`, are each only their own role's. The verb `decide` and the condition `awaits-delegate` are the delegate's alone.

### Agents' settings

- **In the manifest.** Each agent is a `manifest.Agent` merged over the project's `agent:` (`Agent.With`): the story's default at `agent:`, its sub-agents at `agent.roles.explore` and `agent.roles.verify`, and each strategic role at the keys above. No agent has an `enabled` flag. A role runs only while its host action is on (`roleCheck` in `serve/role.go`).
- **On the dashboard.** The Agents settings page (`flaiover/src/lib/settingspages.ts`, `SettingsPanel.svelte`) sets the default agent, the providers, and shows planning. `AgentFields.svelte` sets `harness`, `model`, `provider`, and `config`, through the host methods `settings.default_agent` and `settings.agent` (`flai/internal/hostapi/settings.go`). It lists no strategic agent, no explorer, and no verifier.
- **In E-0038.** Draft stories of E-0038 make each agent name a project harness by name and carry `enabled`, and make the Agents page a rail with a tile per agent: the story's agent, the explorer, the verifier, the four built-in roles, and each defined role.

### What this leaves

| Work | Who does it today | On which model |
|------|-------------------|----------------|
| Writing the code | The story's agent | The story's |
| Running the tests of what changed | The story's agent, with `flai test` | The story's |
| Reviewing every story's diff against its criteria before each move to review (ADR-0405, ADR-0416) | The verifier | `agent.roles.verify`'s |
| Running the close-out | `flai serve`'s job | None |
| Fixing a failed close-out | The story's agent, still running | The story's |
| Fixing a failed state job, rebase and resolve, or batch | The story's agent, started again on a send back | The story's |
| Running a state's suites on entry | `flai serve`'s state job | None |

Every fix after a failed test run lands on the story's agent's model. So does every test run the agent makes while it works. The workflow file can say which suites run where, but not who acts on what they find.

## What the two agents are for

E-0038 asks for agents for testing and for close-out work, each on a harness and model the operator chooses, each pluggable into the workflow. Read against Today, two kinds of work fit them:

- **Testing work.** Running the suites a step needs, reading what fails, and changing the branch until they pass: the test or the code under it. Today the story's agent does it while it works, and again each time a state job, rebase and resolve, or the merge queue's batch sends the story back.
- **Close-out work.** Asking for the close-out, reading its findings, fixing the narrow things it most often finds, and asking again until it passes, then moving the story on. The findings are lint, `flai check`, a narrative section, a sync. Today the story's agent does it at the end of its run, on the model and with the context it wrote the code with.

Both are loops of a test run and a fix. Each round of the story's agent's loop re-reads its whole context. A fresh session on a cheaper model starts from a small pack and the findings. Where the fix needs the story's reasoning, the story's agent, which holds it, does it better.

## Designs

Three designs follow. Each says what the agents are given, what they may change, what they answer, and when they run.

### Design 1: two sub-agent roles beside `explore` and `verify`

The story's agent gains two sub-agent roles. It hands work to them as it hands reading to the explorer.

| | Testing sub-agent | Close-out sub-agent |
|-|-------------------|---------------------|
| Verb, definition | `test`, `tester` | `close`, `closer` |
| Given | The worktree, the story and task IDs, the paths changed, and the suites to run, in the story's agent's prompt; `flai prime --role test` | The worktree, the story, and the last `flai verify S-nnnn --last`; `flai prime --role close` |
| May change | Files in the worktree, as a task sub-agent may; no commit, no item, no thread | The same |
| Answers | Its final message: what failed, what it changed, what still fails | The same, for the close-out's findings |
| Runs | When the story's agent hands it the work | When the story's agent hands it a failed close-out |

- **Its settings.** `agent.roles.test` and `agent.roles.close` give each a harness, a model, and config, as `explore` and `verify` have them ([ADR-0065](../adrs/0065-a-story-s-agent-carries-a-model-per-sub-agent-role-and-claude-code-runs-each.md)). The template ships their definitions.
- **What it costs.** Little. Two definitions, two verbs, a prime pack per role, and a guard rule each. Nothing changes in `flai serve`.
- **What it cannot do.** A sub-agent cannot call the `verify` job: `flai guard` refuses it to every sub-agent. So the story's agent still asks for the close-out, waits, and wakes for each round. Its context is still read on every wake. The work moves to another model, but the waiting does not.
- **Pluggable only in name.** The workflow cannot start a sub-agent: only the story's agent can. A transition could carry `agent: closer` as advice the prompt passes on, which the story's agent may ignore. A harness with no sub-agents cannot run them, and only `claude-code` passes a model per role today.

### Design 2: agents `flai serve` starts when one of its jobs fails

The two places the workflow file already runs tests gain an agent. When the job a place runs fails, `flai serve` starts that agent in the story's worktree, in place of sending the failure to the story's agent at once.

| | Testing agent | Close-out agent |
|-|---------------|-----------------|
| Named by | A state's `runs: {suites: […], agent: tester}` | A transition's `verify: {suites: …, agent: closer}` |
| Runs | When the state job's rebase passes and a suite fails | When the close-out the story's agent asked for before that move ends `stopped` or `failed` |
| Given | A pack for its role, the story's narrative, the failing suite's findings and the job's log, and its start prompt | A pack for its role, the narrative, and `flai verify S-nnnn --last` |
| May change | The files of the story's branch and the tests beside them. It commits nothing itself: it asks for the close-out with a message, which commits what is outstanding, as the job does today | The same; and the move by that transition, once the close-out passes |
| Answers | Once its close-out passes, `flai serve` runs the state job again. A pass leaves the story where it is. After `max_rounds` failures, or when it gives up, `flai serve` sends the story back as it does today, the agent's notes in the thread | It asks for the close-out again. A pass makes the move. After `max_rounds` failures, or when it gives up, `flai serve` starts the story's agent again with the findings and the agent's notes |

- **The story's agent's part.** For the close-out agent, `verify` answers that the close-out is handed to the closer, and the story's agent writes its narrative's state and ends its session. `flai serve` does not restart it while the hand-off is open. Two agents never work one worktree at once. The testing agent works a story in a `waiting` state, whose agent has already ended.
- **Its settings.** Each is a built-in role with a role file, as the planner is, with `works_story: true`, `item: [story]`, and no trigger: only the workflow starts it. Its settings are `roles.tester` and `roles.closer` in the manifest: `agent` and `max_rounds`, with `enabled` beside the other agents' once E-0038 gives every agent one.
- **When it is off.** An agent that is disabled, or a project whose file names none, runs as today: the failure goes straight to the story's agent. The baseline names no agent, so a project that changes nothing sees no change.
- **What it costs.** A medium change:
  - two baseline role files;
  - two keys in the workflow file, with their check;
  - the close-out job's hand-off and rounds, and the state job's rounds;
  - a start prompt branch per agent, and the guard's hold on each;
  - a send back that carries the agent's notes.
- **What it risks.** A fix made without the story's reasoning can pass the tests and miss the intent. `max_rounds` bounds it. The agent's prompt says to hand back a failure whose fix would change what the story does. Its commits are on the branch the operator reviews.

### Design 3: a state names the agent that works it

A workflow state names the agent `flai serve` starts when a story enters it, as `in-progress` starts the story's agent today. A project adds states such as `testing` and `closing`, of kind `active`, between `in-progress` and `review`, each with its agent.

```yaml
states:
  - {name: in-progress, kind: active, limit: true}           # agent: story, the default
  - {name: testing, kind: active, agent: tester}
  - {name: closing, kind: active, agent: closer}
  - {name: review, kind: waiting, limit: true}
```

| | Testing agent in `testing` | Close-out agent in `closing` |
|-|----------------------------|------------------------------|
| Given | The story's pack for its role, the narrative, and what the move into the state names | The same |
| May change | The branch, as the story's agent may; the move to the next state or back | The same |
| Answers | It moves the story on, or back to `in-progress` with a reason | It closes the story out and moves it to `review`, or back |
| Runs | On every entry into its state | The same |

- **What it gives.** The most general form. Every stage of a story can have its own agent, and the board shows which stage a story is in. A testing agent can write tests for the criteria, not only fix failures.
- **What it costs.** The most. Today one agent per story is assumed in many places:
  - `flai serve`'s start and restart of an `active` story ([ADR-0108](../adrs/0108-flai-serve-restarts-a-story-s-agent-that-ended-with-its-story-in-progress-up-to.md));
  - the pull, which starts exactly one agent at the `pull` effect;
  - claims, holds, and WIP limits, which count each `active` state;
  - the narrative's hand-off between sessions;
  - usage, which charges a story's agents;
  - the dashboard's indicators.

  Each must learn that an `active` state names its agent. A story would cross two more columns, so its cycle time and WIP change in meaning.
- **What it risks.** Each hand-off loses what the last agent knew but did not write down. On the baseline, which names no agent but `story`, nothing changes.

### Compared

| | Design 1: sub-agent roles | Design 2: agents on a failed job | Design 3: an agent per state |
|-|---------------------------|----------------------------------|------------------------------|
| Pluggable into the workflow | No: the story's agent chooses | Yes: `runs` and `verify` name it | Yes: a state names it |
| Harnesses | Those with sub-agents, `claude-code` today | Any harness that runs a strategic role | Any harness that runs a story's agent |
| Where the saving is | The work of a round, not the story's agent's wakes | Every round of a failed close-out or state job, on a small context | Every stage after the code |
| Changes to the board | None | None; two keys | New states and kinds' meaning |
| Change to build | Small | Medium | Large |
| Risk | Low | A fix without the story's reasoning, bounded by rounds | Hand-offs at every stage; metrics change |
| Testing agent writes tests | When asked | No: it fixes failures | Yes |

## How a workflow file names an agent

Under Design 2, the two keys the workflow file has for running things each take one more key, `agent`. Under Design 3, a state takes `agent` itself; it is set out above.

```yaml
states:
  - name: integrating
    kind: waiting
    runs: {suites: [integration, smoke], agent: tester}
transitions:
  - from: in-progress
    to: review
    verify: {suites: all, severity: warn, agent: closer}
```

- **`runs.agent`** names the agent that fixes a failed suite of that state's job. It is allowed only beside `suites`, since it acts on their failures.
- **`verify.agent`** names the agent that takes over the close-out before a move by that transition. It is allowed only on a transition out of a state of kind `active`, since only the story's agent asks for a close-out.
- **The value** is a role's name: `tester`, `closer`, or a role a project defines whose file has `works_story: true` and takes a story as its item. A project's own fixer, such as one for its UI tests, is then a role file, not a release of flai.
- **`max_rounds`** stays in the agent's settings, not in the file. The operator changes it without a story, as a WIP limit's value is changed.

`flai check` checks:

| Finding | Severity | When |
|---------|----------|------|
| `workflow.file` | error | `agent` on a `runs` without `suites`, or on a `verify` of a transition out of a state that is not `active` |
| `workflow.agent` | error | `agent` names no built-in workflow agent and no role file, or a role file without `works_story: true` or without `story` in its `item` |
| `workflow.agent-off` | warning | `agent` names an agent whose settings turn it off: the step runs, and its failures go to the story's agent as today |

The keys are new to the strict parse, so a flai older than the release that reads them refuses a file that uses them ([ADR-0312](../adrs/0312-a-tier-belongs-to-a-suite-and-the-workflow-file-names-the-suites-a-transition.md)'s consequence). The template's file must not use them before that release is the oldest a project runs, and the baseline names no agent. `board.get` answers the keys with the rest, so the dashboard's lanes and its fixture change with them (D-0681).

### On the Agents settings page

E-0038 turns the Agents settings page into a rail with one tile per agent of the project, each with its enablement, its harness by name, its model, and its options. The two agents join it as two more tiles:

| Tile | Settings | Saved to | Default |
|------|----------|----------|---------|
| Tester | enabled, harness, model, options, rounds | `roles.tester.agent`, `roles.tester.max_rounds` | Off, the project's harness and model, 2 rounds |
| Closer | enabled, harness, model, options, rounds | `roles.closer.agent`, `roles.closer.max_rounds` | Off, the project's harness and model, 2 rounds |

- Each tile says which states and transitions of the workflow name it, as a harness says which agents use it.
- A tile for an agent no step names says so, since turning it on does nothing until the workflow file names it.
- A project role that the workflow names gets its tile as every defined role does.
- Under Design 1 the two tiles set `agent.roles.test` and `agent.roles.close` beside the explorer and the verifier, and name no step.

## Names

| Agent | Name | Verb | Settings |
|-------|------|------|----------|
| Testing agent | `tester` | `test` | `roles.tester` |
| Close-out agent | `closer` | `close` | `roles.closer` |

Checked against what `flai/internal/roles/roles.go` and `flai/internal/conventions/conventions.go` reserve:

- `roles.ReservedNames` is `explorer`, `verifier`, and `cold-reader`. None of the names is taken.
- `roles.ReservedRoles` and `conventions.Roles` hold the verbs `story`, `explore`, `verify`, `plan`, `orchestrate`, `analyze`, and `curate`. Neither verb is taken.
- `roles.BuiltinActions` and `roles.ReservedActions` name host actions. `test` and `close` are not among them. The close-out job's journal action, `close-out`, is a journal entry's name, not a host action. The verb `close` keeps clear of it.
- `test` is also the name of an MCP tool and a flai command. A verb lives in `FLAI_ROLE`, a convention's `roles`, and `flai prime --role`, which never name a tool, so they do not collide. A reader could confuse them, which is why the agent's name, `tester`, is the one the workflow file and the Agents page show.
- The built-in roles' names are not reserved for a project file. The story that adds the two agents adds `tester` and `closer` to `ReservedNames`, so that no project role file takes them, and `test` and `close` to `ReservedRoles` and `conventions.Roles`.

## Recommendation

Design 2: agents `flai serve` starts when one of its jobs fails, named by the workflow file's `runs.agent` and `verify.agent`.

- **It is pluggable where the workflow already runs things.** A state's `runs` and a transition's `verify` say what runs; `agent` says who fixes what fails. A project names its own fixers as role files.
- **It saves where the cost is.** The loop of a failed close-out, and the story's agent restarted on a send back, are the rounds that re-read the story's whole context. A fresh session on a cheaper model takes them.
- **It changes no one's board.** It adds no state, no kind, and no metric. The baseline names no agent, so nothing changes until a project's file does.
- **It never puts two agents in one worktree.** The story's agent hands the close-out over and ends. The testing agent works a story that waits.
- **It keeps the story's agent the owner.** A fix that needs the story's reasoning goes back to it after the rounds, with the agent's notes.

Design 3 stays open: a project that wants a stage per agent can reach it later, by giving an `active` state an `agent`. Design 2's settings, role files, and names carry over to it unchanged.

### Stories

These stories, in this order, would build Design 2. The operator deferred it (§ Decision), so none is drafted:

1. **The two agents' ADR, role files, and settings.** A baseline role file each, `tester` and `closer`, with `works_story: true`, `item: [story]`, and no trigger; their template copies; `roles.tester` and `roles.closer` with `agent` and `max_rounds`; the names and verbs reserved; `flai prime --role test|close`; and the conventions' `roles` lists. Needs the E-0038 story that gives every agent `enabled`.
2. **The workflow file's `agent` keys.** `runs.agent` and `verify.agent` in `flai/internal/workflow`, their fields, the findings `workflow.agent` and `workflow.agent-off`, `board.get`, flaiover's lanes and fixture, and `design/system/workflow.md`. The baseline names none.
3. **The closer.** The close-out job hands a failed close-out to the closer when the move names one and it is on: `verify`'s answer, the story's agent's end and no restart, the closer's start prompt, its rounds, the move on a pass, the hand back to the story's agent, and the guard's hold on its calls.
4. **The tester.** The state job hands a failed suite to the tester when the state names one and it is on: the tester's start prompt, its commits, the state job asked again, its rounds, and the send back with its notes.
5. **The Agents page and the board.** The Tester and Closer tiles, which steps name each, and the board card's indicator while either works a story. Needs the E-0038 story that makes the Agents page a rail.

### Choices for the operator

Each is recommended as the first option.

1. **The design.** Design 2. Alternatives: Design 1, smaller and not pluggable; Design 3, the most general and the largest.
2. **The names.** `tester` and `closer`, with the verbs `test` and `close`. Alternative: `testing` and `close-out`, as the epic words them.
3. **Where their settings live.** `roles.tester` and `roles.closer`, as a defined role's do. Alternative: top-level `testing:` and `closeout:` blocks, as the planner has `planning:`.
4. **Their default.** Off, so a project turns each on from the Agents page once its workflow file names it. Alternative: on wherever the file names it.
5. **Rounds.** Two before the work goes back to the story's agent. Alternative: one, or a number per step in the workflow file.
6. **Who makes the move after a passing close-out.** The closer, through the transition, by its rules. Alternative: `flai serve` itself, which would need `flai` in the transition's `by`.
7. **A tester on entry, with no failure,** to write tests for the criteria. Not now: it is Design 3's testing state, and can follow it.

## Decision

The operator deferred the feature on TH-1464, on 2026-12-12: "After reading the findings, I would like to defer this change / feature for now and hold off on introducing separate agents for test and close out."

- **Nothing is built.** flai keeps no separate testing or close-out agent. The story's agent keeps running the tests, asking for the close-out, and fixing what fails, on its own harness and model, as § Today says.
- **The workflow file is unchanged.** A state's `runs` and a transition's `verify` keep naming only suites and the cluster's steps, and take no `agent` key.
- **No name is reserved.** `tester`, `closer`, `test`, and `close` stay free in `flai/internal/roles` and `flai/internal/conventions`.
- **The recommendation was declined for now.** That covers Design 2 with its seven choices, and the orchestrator's recommendation on the thread to take it as recommended. The designs, the comparison, and the stories above stay as the finding that a later story starts from when the operator takes the feature up.
- **E-0038's other strands are unaffected.** They give every agent a harness by name and `enabled`, an Agents page rail, and the assistant.
