---
title: Agents in the workflow, for testing and close-out
updated: 2026-12-11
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
- the workflow file, which says what a move needs and what a state runs.

Only the story's agent and its two sub-agents run a model.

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
- **The state job** ([ADR-0312](../adrs/0312-a-tier-belongs-to-a-suite-and-the-workflow-file-names-the-suites-a-transition.md) §4, S-0810), in `flai/internal/serve/statejob.go`. It runs a state's `runs` (below). On a stopped rebase or a failed suite, it sends the story back by the state's send-back transition, with the thread `sendback.StateJobTitle`.

A send back starts the story's agent again, resuming its session, with a prompt that says to fix the branch, close out, and move to review again (`agents_start.go`, and the send-back branch of `harness.Prompt`). The fix runs on the story's agent's harness and model. The merge queue's batch sends back the story a red batch is bisected to in the same way (`flai/internal/mergequeue/batch.go`).

### The explorer and the verifier

The story's agent hands reading to two sub-agents of its own session ([ADR-0059](../adrs/0059-a-story-s-agent-hands-search-test-runs-and-verification-to-an-explorer-and-a.md), [ADR-0110](../adrs/0110-a-story-s-agent-runs-the-close-out-which-runs-flai-verify-itself-before-review.md)).

| | Explorer | Verifier |
|-|----------|----------|
| Role verb | `explore` | `verify` |
| Definition | `.claude/agents/explorer.md`, from `template/root/.claude/agents/` | `.claude/agents/verifier.md`, from the same folder |
| Tools | `Read`, `Grep`, `Glob`, and flai's read MCP tools | the same, with `Bash` |
| Model in the definition | `haiku` | `sonnet` |
| Does | Finds and reads code, design, and logs, and answers with paths | Reviews the story's diff against its criteria and the conventions, reading the last `flai verify` result, never running the tests |
| May change | Nothing | Nothing |

- **Their model.** The story's `agent.roles` map gives each role verb its own `harness`, `model`, and `config` (`manifest.Role`; [ADR-0065](../adrs/0065-a-story-s-agent-carries-a-model-per-sub-agent-role-and-claude-code-runs-each.md)). For `claude-code`, `subAgents` in `flai/internal/harness/adapters.go` reads the definition named in `claudeCodeRoles` and passes it with the role's model in `--agents`. The definition file gives everything but the model.
- **Their limits.** `flai guard` refuses a sub-agent any call that changes a work item, a thread, or the repository's history ([ADR-0060](../adrs/0060-a-claude-code-pretooluse-hook-flai-guard-refuses-any-sub-agent-s-call-that.md)), and a read-only sub-agent a shell command that writes a file ([ADR-0141](../adrs/0141-flai-guard-refuses-a-read-only-sub-agent-a-shell-command-that-writes-a-file.md)). Only the story's agent commits, moves items, and asks the designer.
- **Their names.** `roles.ReservedNames` reserves the definitions' names, `explorer` and `verifier`. `roles.ReservedRoles` reserves the verbs `story`, `explore`, and `verify`. `conventions.SubAgentRoles` lists `explore` and `verify`. A convention's `roles` front matter names who reads it ([ADR-0068](../adrs/0068-a-convention-s-roles-list-every-agent-that-reads-it-the-story-s-agent-included.md)), and `flai prime --role explore|verify` gives each a smaller pack.

### The workflow file's `runs` and `verify`

The workflow file names test suites and the cluster's two steps, and nothing else ([ADR-0301](../adrs/0301-the-board-is-a-workflow-file-design-workflows-board-md-whose-front-matter-names.md), [ADR-0312](../adrs/0312-a-tier-belongs-to-a-suite-and-the-workflow-file-names-the-suites-a-transition.md), [ADR-0359](../adrs/0359-a-transition-s-verify-gives-when-path-patterns-per-suite-so-that-while-the.md)). The types are in `flai/internal/workflow/suites.go`, and the keys each mapping takes in `flai/internal/workflow/fields.go`.

| Key | Where | Takes | What reads it |
|-----|-------|-------|---------------|
| `verify` | a transition | `suites` (a list or `all`), `severity` (`refuse` or `warn`), `when` (path patterns per suite) | The `verified` rule of the move (`workflow.MoveRules`, `rules.go`), and the close-out's choice of suites (`verify.NeededSuites`). The acceptance's `verify` is what the merge queue and `verify_behind_main` judge. |
| `runs` | a state | `suites` (a list or `all`), `kluster` (`deploy`, `checks`) | `flai serve`'s state job, on each entry into the state |
| `verify_at` | the file | `batch`, `publish`, `ci`, each suites | The merge queue's batch, `flai release --pending`, and `flai test --at ci` |

- **The state job.** `lookStates` in `statejob.go` looks every ten seconds for a story that entered a state whose `runs` name something, once per entry. It rebases the branch onto main. It runs each suite as `flai verify S-nnnn --all --suite <suite>`, in the story's container when its agent runs in one ([ADR-0274](../adrs/0274-the-close-out-of-a-story-whose-agent-runs-in-a-container-runs-its-verify-in.md)). It then waits for the kluster pass to deploy and check. A pass leaves the story where it is. A failure sends it back, as above. Its record is `S-nnnn.state.json` and its output `S-nnnn.state.log`, and `flai serve` tells the dashboard as it starts ([ADR-0355](../adrs/0355-flai-serve-tells-the-dashboard-when-a-state-s-runs-job-starts-and-the-review.md)).
- **This repository's file.** `review` runs `{kluster: [deploy, checks]}`. The move to review and the acceptance each give `verify: {suites: all, …}`, the first at `warn`, with `when` limiting `integration` and `smoke` to stories that touch `flai/**` or `template/**`. `verify_at` is `{batch: all, ci: all}`.
- **The parse and the check.** The parse is strict (`yaml.Strict()` in `workflow.go`), so an unknown key refuses the file, and with it every flai command but `flai check` ([ADR-0307](../adrs/0307-flai-reads-the-workflow-file-of-the-checkout-it-opens-refuses-to-open-a.md)). `flai check` reports:
  - `workflow.file` for a file that does not parse;
  - `workflow.suite` for a suite no tier has;
  - `workflow.suite-unnamed` for a suite no step names;
  - `workflow.state`, `workflow.unreachable`, `workflow.dead-end`, `workflow.no-pull`, and `workflow.no-accept` for the board's shape (`flai/internal/check/check_workflow.go`, `flai/internal/workflow/validate.go`).
- **What it cannot name.** A state's `runs` and a transition's `verify` name no agent, role, or model. A transition has no `runs` of its own.

### Strategic roles and their triggers

A strategic role is a markdown file under `design/workflows/roles/` ([ADR-0207](../adrs/0207-a-strategic-role-is-a-markdown-file-under-design-workflows-roles-whose-front.md)). The baseline ships four: planner, orchestrator, analyzer, and curator. A project may define more.

- **What a file holds.** The `roles.Role` struct in `flai/internal/roles/roles.go`: `name`, `role`, `definition` (its harness definition's `description`, `tools`, `model`), `action`, `trigger`, `item` (`epic`, `story`, or none), `topics`, `works_story`, `charge`, `tools`, `commands`, `files`, `permissions`, `indicator`, and `start`, a `text/template` prompt ([ADR-0250](../adrs/0250-a-role-file-s-start-prompt-is-a-text-template-in-its-front-matter-s-start-field.md)).
- **When it starts.** A trigger names an event or a schedule. The event `moved` with the condition `{to: <state>}` starts a role when an item enters any state of the workflow ([ADR-0304](../adrs/0304-a-role-file-names-the-state-a-move-goes-to-with-one-condition-to-written-when.md)). The orchestrator's file starts it on `{event: moved, when: {to: review}}`. The event `verified` under `passed-in-review` starts it on a passed close-out of a story in review ([ADR-0329](../adrs/0329-a-passed-close-out-or-rebase-and-resolve-job-of-a-story-still-in-review-starts.md)). A run is also started by hand, or by a formula's role step, with `role_run` (`RunRole` in `flai/internal/serve/role.go`).
- **What it may do.** A role reads what every agent reads and writes only what its file lists. `files` lets it edit under folders. `works_story: true` lets it make a story's agent's calls: `story_start`, `task_done`, `criteria_tick`, `stream_state`, the message tools, and the moves to in-progress and review. Every built-in role sets `works_story: false`. A role runs in the main checkout, or in a container that mounts it ([ADR-0247](../adrs/0247-a-strategic-agent-s-container-mounts-the-main-checkout-read-write-at-its-host.md)), not in a story's worktree.
- **Its harness and model.** `Manifest.RoleAgent` in `flai/internal/manifest/manifest_roles.go` takes them from the manifest: `planning.agent`, `orchestration.agent`, `analysis.agent`, `digest.agent`, or `roles.<name>.agent`, each over the project's `agent:`. The file's `definition.model` feeds only the generated definition.
- **Its names.** A role file may not be named `explorer` or `verifier`, nor take the verbs `story`, `explore`, or `verify`. The host actions in `roles.ReservedActions` are no role's. The built-in roles' actions, `plan`, `orchestrate`, `analyze`, and `curate`, are each only their own role's.

### Agents' settings

- **In the manifest.** Each agent is a `manifest.Agent` merged over the project's `agent:` (`Agent.With`): the story's default at `agent:`, its sub-agents at `agent.roles.explore` and `agent.roles.verify`, and each strategic role at the keys above. No agent has an `enabled` flag. A role runs only while its host action is on (`roleCheck` in `serve/role.go`).
- **On the dashboard.** The Agents settings page (`flaiover/src/lib/settingspages.ts`, `SettingsPanel.svelte`) sets the default agent, the providers, and shows planning. `AgentFields.svelte` sets `harness`, `model`, `provider`, and `config`, through the host methods `settings.default_agent` and `settings.agent` (`flai/internal/hostapi/settings.go`). It lists no strategic agent, no explorer, and no verifier.
- **In E-0038.** Draft stories of E-0038 make each agent name a project harness by name and carry `enabled`, and make the Agents page a rail with a tile per agent: the story's agent, the explorer, the verifier, the four built-in roles, and each defined role.

### What this leaves

| Work | Who does it today | On which model |
|------|-------------------|----------------|
| Writing the code | The story's agent | The story's |
| Running the tests of what changed | The story's agent, with `flai test` | The story's |
| Reading a large diff against the criteria | The verifier | `agent.roles.verify`'s |
| Running the close-out | `flai serve`'s job | None |
| Fixing a failed close-out | The story's agent, still running | The story's |
| Fixing a failed state job, rebase and resolve, or batch | The story's agent, started again on a send back | The story's |
| Running a state's suites on entry | `flai serve`'s state job | None |

Every fix after a failed test run lands on the story's agent's model. So does every test run the agent makes while it works. The workflow file can say which suites run where, but not who acts on what they find.
