# roles

One file per strategic role, `<name>.md`: an agent `flai serve` starts as a session of its own behind a host action, or, for the assistant, one turn of the operator's conversation. flai reads every `*.md` here but this README. [ADR-0207](../../adrs/0207-a-strategic-role-is-a-markdown-file-under-design-workflows-roles-whose-front.md) defines the format.

A role file's front matter names the role (`name`, `role`), the harness definition flai generates for it (`definition`: `description`, `tools`, `model`), the host action that gates it (`action`), what starts it (`trigger`), the items a run takes (`item`), its `topics`, how its usage is charged (`charge`), and the calls the guard allows it: flai's MCP tools (`tools`), flai's commands (`commands`), the folders it may edit (`files`), the calls only an operator's setting allows (`permissions`), what one run is told (`start`), and, optionally, how the dashboard shows a run of it under way (`indicator`, [The indicator](#the-indicator)). A call is named plainly or under a condition flai implements. An entry of `permissions` names its `setting` and the `tools` and `commands` it allows; the assistant's under `run_scripts` has `scripts: true`, which allows it a script run from a file, the one under `run_commands` has `writes: true`, which allows its shell commands to write files outside the temporary folder, the one under `import_projects` names `git clone` and `flai import`, each `when: under-import-root`, the one under `publish_repos` names `flai release` `when: pending-only`, and `git push` and `git remote add` `when: outside-project`, the one under `commit_repos` names `git add`, `git commit`, `git tag`, `git fetch`, `git ls-remote`, `git switch`, `git checkout`, `git merge`, and `git pull`, the one under `publish_packages` names `npm publish`, `pnpm publish`, and `yarn publish`, each `when: outside-project`, and the one under `edit_documents` names `flai doc save` and `flai file save`, each `when: under-documents`, and `flai adr new`, `flai adr accept`, and `flai adr topics`, each `when: on-main`. Another role's file names these five plainly. A role file may name no other command of git or of a package manager than these. The body is the definition's prompt, with the baseline marker; a project adds its own below it, under `## Project additions`, and keeps it through `flai upgrade`, as it keeps its `topics`.

The template ships seven baseline roles. A role file the template does not ship is the project's own. `flai role list` prints every role; `flai check` reports `roles.file`, `roles.grant`, and `roles.definition`, and advises `roles.baseline` for each of the seven the project lacks, whose baseline flai runs in its place. Convention: [strategic-agents.md](../../conventions/strategic-agents.md).

The trigger column says what each baseline file's `trigger` names. `flai serve` starts each role on its file's entries alone ([Triggers](#triggers)).

| File | Role | Action | Trigger |
|------|------|--------|---------|
| [planner.md](planner.md) | `plan` | `plan` | Asked; an edit that makes a story's figures stale; an acceptance, cancellation, or reorder while `planning.replan` is `agent`; `planning.schedule`, for every ready story |
| [orchestrator.md](orchestrator.md) | `orchestrate` | `orchestrate` | Asked; a thread that awaits it or the operator; a move to review or to backlog; a job that passed on a story in review; an edit of a draft; a planner's run that wrote items; `release-due`; `ready-empty`; a reorder; `orchestration.schedule`. Each run acts on its reasons and ends |
| [analyzer.md](analyzer.md) | `analyze` | `analyze` | Asked; `analysis.schedule` |
| [curator.md](curator.md) | `curate` | `curate` | Asked; an acceptance; `digest.schedule` |
| [assistant.md](assistant.md) | `assist` | `assistant` | Asked: each message the operator sends runs one turn ([ADR-0373](../../adrs/0373-the-operator-s-assistant-is-a-built-in-role-behind-the-assistant-host-action.md)). It has no `start`: a turn's prompt is the message |
| [merger.md](merger.md) | `merge` | `template-upgrade` | Asked: a template upgrade session starts it on the session's worktree, `.flai-cache/upgrade/worktree/`, its one `files` entry ([ADR-0398](../../adrs/0398-an-assisted-template-upgrade-runs-as-a-session-on-its-own-branch-and-worktree.md)), and a message on a block's conversation starts it again. It records each block with `flai upgrade resolve`, and answers a block's conversation with `flai upgrade block --say` |
| [delegate.md](delegate.md) | `decide` | `delegate` | A thread that awaits the operator, at once or after `roles.delegate.after`; a decision of the delegate's that the operator overruled with no preference; `roles.delegate.schedule`, every hour when unset, for the threads it missed ([ADR-0433](../../adrs/0433-a-delegate-role-decides-for-the-operator-on-each-thread-that-awaits-them-except.md)). Each run decides its threads or leaves them to the operator, works a preference out from an overrule, logs which, and ends. It has no `asked` |

## The story role and its sub-agents

[ADR-0440](../../adrs/0440-the-story-s-agent-the-explorer-and-the-verifier-are-built-in-role-files-in-adr.md) makes the story's agent, the explorer, and the verifier built-in role files here, beside the strategic roles. The cold reader ([ADR-0439](../../adrs/0439-before-the-operator-sees-a-text-a-story-s-agent-wrote-for-them-a-cold-reader.md)) has no role file: it stays `.claude/agents/cold-reader.md`, under the guard's rules for a sub-agent with no role file.

In flai today:

- The story's agent's prompts, grants, starts, and task loop are Go.
- flai reads none of the three files below.
- The template ships the explorer and the verifier as `.claude/agents/explorer.md` and `verifier.md`.

The table and the paragraphs after it say what ADR-0440 decides for them.

| File | Role | Name | What it is |
|------|------|------|------------|
| `story.md` | `story` | `story` | The story's agent. Its front matter names one start template per situation `flai serve` starts or resumes it in (`starts`) and the paragraphs they share (`parts`), the sub-agents it may hand work to (`sub_agents`), its grants (`tools`, `commands`, `files`), the starts it takes (`trigger`), its `auto_restarts`, the steps `task_done` runs (`loop`), and the hand-off before review (`hand_off`). Its body is its definition's prompt, and a project adds to one situation's prompt under `### Start prompt: <situation>` below the marker |
| `explore.md` | `explore` | `explorer` | The read-only search sub-agent, with `sub_agent: true`. flai generates its harness definition into `.flai-cache/agents/explorer.md` |
| `verify.md` | `verify` | `verifier` | The sub-agent that reviews a story's diff against its criteria before review, with `sub_agent: true`. flai generates its harness definition into `.flai-cache/agents/verifier.md` |

These files stay out of the strategic roles' list: they have no action, no `start`, and no launcher of their own. A project may define further story roles, each with `role: story`, and further sub-agents, and chooses which story role works a story by the item's `role` field, which only the operator changes, or by the manifest's mapping, with `story` the default. Every reader takes the main branch's copy, so an edit in a story's worktree changes nothing until the story lands. A floor in `flai guard` holds whatever a file grants. A project with no file runs the baseline flai carries, which tells the agent exactly what it is told today.

`flai upgrade` adds each of the three files when it is missing, replaces one the project never changed, and keeps one it changed, text below the marker included, reporting when the template's baseline moved. A story that changes any file in this folder but this README is accepted by the operator alone.

## The indicator

`indicator` is optional: `{hue: <hue>, icon: <icon>, label: <words>}`. The dashboard draws a run of the role under way on an item as a dot in the hue with the icon centred in it, and gives the label to a screen reader and a tooltip. A role you define names its own here, with no change to flai or the dashboard.

| Key | Takes |
|-----|-------|
| `hue` | `blue`, `green`, `yellow`, `orange`, `red`, `purple`, `grey` |
| `icon` | `brain`, `pencil`, `hourglass`, `question`, `conversation`, `test-tube`, `cross`, `search`, `eye`, `wrench`, `shield`, `sparkles`, `bot`, `book`, `merge`, `rocket`, `bug`, `checklist`, `helm` |
| `label` | Words, such as `planning` |

The baseline planner names `{hue: blue, icon: brain, label: planning}`; the other baseline roles name none. A project's file for a built-in role that names no `indicator`, as one made before the key existed does, shows the baseline's, which the next `flai upgrade` writes there. `flai check` reports `roles.file` for an empty `indicator`, a hue or icon not in its list, or a label with no words.

## The harness definition

flai generates a role's whole harness definition from its file: `name`, `definition.description`, `definition.tools`, `definition.model`, and the body without the marker line as the prompt. `flai serve` puts the role's agent's model over `definition.model` and passes the definition in `--agents` at every start, reading nothing under `.claude/`. So a role's prompt and definition are changed in its file alone ([ADR-0236](../../adrs/0236-a-built-in-role-s-claude-code-definition-is-generated-into-flai-cache-agents-by.md)).

- `flai role definition <name>` prints the generated definition as a Claude Code agent file.
- `flai role definition --write [<name>...]` writes each named role's definition, or every built-in role's when none is named, to `.flai-cache/agents/<name>.md`, which git ignores. For each built-in role whose `.claude/agents/<name>.md` is not a link to it, it prints the command that makes the link, `ln -sf ../../.flai-cache/agents/<name>.md .claude/agents/<name>.md`. flai never writes under `.claude/`, so the operator runs each command once and commits the links.
- A session the operator starts by hand reads `.claude/agents/<name>.md`, the link. Never edit the generated file: after a role file changes, run `flai role definition --write` again. Until it runs in a checkout, such as a fresh clone or a story's worktree, the link dangles and a session started there has no such agent.
- `flai check` reports `roles.definition` for a built-in role's `.claude/agents/<name>.md` that is neither the link nor equal to the generated definition, as a copy made before the template stopped shipping one may be. A missing file or a dangling link is no finding.

## The start prompt

The body says what the role is. The start prompt says what one run is for: the item it is on, why it was started, and what to do first. It is the front matter's `start` field, a Go `text/template` written as a block scalar, `start: |` ([ADR-0250](../../adrs/0250-a-role-file-s-start-prompt-is-a-text-template-in-its-front-matter-s-start-field.md)). flai renders it over the run's fields at every start and trims the whitespace around it. The template has no functions beyond `text/template`'s own.

| Field | What it holds |
|-------|---------------|
| `.Name` | The run's `FLAI_AGENT`: the role's name, or `<name>-<item>` for a run on an item |
| `.Root` | The project's directory, where the run works |
| `.Role` | The role's verb, the file's `role` |
| `.RoleName` | The role's name, the file's `name` |
| `.File` | The role file's path from the project root |
| `.Body` | The definition's prompt: the body without the marker and without the `### Start prompt` section |
| `.Item` | The epic or story the run is on; empty for none |
| `.Kind` | The item's kind, `epic` or `story`; empty for none |
| `.AskedOn` | The thread with a reply since the item was last planned, when the planner is started to plan it again for that reply, whoever wrote it and whoever asked for the run; empty otherwise |
| `.Reasons` | Why the run was started, each with `.Line`, its line, and `.Prime`, the form `flai prime --reason` takes; empty for none |
| `.Primed` | Whether every reason has a form, so that the run primes with them |
| `.PrimeForms` | Each reason's form once, in the order first given |
| `.Queue` | Whether the merge queue runs for the project |
| `.Focus` | What the analyzer looks for: `bottlenecks`, `intent`, or `risk`; empty for all three |
| `.Since` | The start of the curator's window, its last run; empty on a first run |
| `.Inputs` | A defined role's run's inputs, in the order given, each with `.Name` and `.Value` |

A project adds to a role's start prompt under a `### Start prompt` heading in its `## Project additions`, below the marker. The text runs to the next heading of level three or above, or the end of the body. flai renders it over the same fields and appends it to the rendered `start` after a blank line. It stays out of the definition's prompt, so it changes what a run is told and not what the role is. `flai upgrade` keeps it, as it keeps all the text from the marker on.

A built-in role's file with no `start`, such as one from before ADR-0250, renders the baseline's `start` that flai carries. A role the project defines with no `start` renders flai's default: who the role is, its file's body, its item, and its inputs. `flai check` reports `roles.file` for a `start` or a `### Start prompt` section that does not parse, or that names a field not in the table.

## Triggers

A `trigger` entry is `asked`, `{event: <event>, when?: <condition>}`, or `{schedule: <setting>, when?: <condition>}`. Each event is a change flai's `inbox` and `wait_for_events` report, or one kind of it, such as a move to done. A schedule names the manifest setting that holds it: `planning.schedule`, `analysis.schedule`, `digest.schedule`, `orchestration.schedule`, or the role's own `roles.<name>.schedule`.

`continuous` is no trigger since [ADR-0209](../../adrs/0209-the-orchestrator-runs-for-a-reason-and-ends-started-by-flai-serve-on-the-events.md): every role runs for a reason and ends. `flai check` reports it on any role as `roles.file`.

`flai serve` reads each built-in role's triggers from its file, the project's or the baseline flai carries, at every look ([ADR-0250](../../adrs/0250-a-role-file-s-start-prompt-is-a-text-template-in-its-front-matter-s-start-field.md) §4). It starts the role only on the entries the file names, judged as a defined role's are. Each built-in role keeps a launcher of its own, which serves only some entries. `asked` is every role's but the delegate's.

| Role | Entries its launcher serves | Started |
|------|-----------------------------|---------|
| Planner | `{event: edited}`, `{event: accepted}`, `{event: cancelled}`, and `{event: reordered}`, each with or without a condition; `{schedule: <setting>, when: each-ready-story}` | Once per item, through its queue. An event with no condition queues the event's item when the planner takes its kind; `reordered` has none |
| Orchestrator | The events its file names, under their conditions, and `{schedule: orchestration.schedule}` | One run for the reasons queued meanwhile, as [ADR-0209](../../adrs/0209-the-orchestrator-runs-for-a-reason-and-ends-started-by-flai-serve-on-the-events.md) says |
| Analyzer | `{schedule: <setting>}` | Once each time the setting comes round, for all three focuses, or the formula `analysis.formula` names |
| Curator | `{event: accepted}`; `{schedule: <setting>}` | Once for the acceptances seen meanwhile, and once each time the setting comes round |
| Assistant | `asked` alone | Once for each message the operator sends, by the process that takes the message |
| Merger | `asked` alone | Once when a template upgrade session asks for it, and again when the last message on one of its blocks' conversations is not the merger's |
| Delegate | `{event: thread, when: awaits-delegate}`; `{schedule: <setting>}` | One run for the threads queued meanwhile, and one each time the setting comes round for those it missed |

`flai check` reports `roles.file` for an entry a built-in role's launcher does not serve, naming those it serves. It also reports a schedule entry without `when: each-ready-story` on a role that takes an item, since such a run has no item to be on, and one under `when: each-ready-story` on a role whose `item` does not list `story`, which no ready story could start. A role you define that takes stories, under `{schedule: <setting>, when: each-ready-story}`, is started once for each ready story, in pull order, each time the setting comes round. Taking an entry out of a file stops the role's starts on it: a planner's file without `{schedule: planning.schedule, when: each-ready-story}` queues nothing when `planning.schedule` comes round. Replaying the forecasts after an acceptance, a cancellation, or a reorder is flai's own work under `planning.replan`, and no entry gates it.

A project changes a built-in role's start prompt for good by adding a `### Start prompt` section below the marker. An edit of the file's `start` or `trigger` holds only until the next `flai upgrade`, which replaces the front matter with the template's, all but `topics`. A project that wants a built-in role told otherwise, or started otherwise, for good turns the role's action off and defines a role of its own. A role file changes only through a story the operator accepts.

| Event | Happens when |
|-------|--------------|
| `accepted` | A story moved to done |
| `cancelled` | An item was cancelled |
| `ready` | A story moved to ready |
| `review` | A story moved to review |
| `edited` | An item's own words were edited |
| `reordered` | The pull order changed |
| `thread-opened` | A thread was opened |
| `moved` | An item moved to a state |
| `thread` | A thread's newest entry makes it await the reader, or, in the orchestrator's role, the operator |
| `planned` | A planner's run wrote items beyond the item it planned |
| `ready-empty` | The ready count fell below the in-progress room, once per draining |
| `release-due` | An acceptance changed what `flai release --evaluate` answers |
| `verified` | A close-out, rebase-and-resolve, or state job `flai serve` ran for a story ended, or a request for one was answered from the verify record |

[ADR-0207](../../adrs/0207-a-strategic-role-is-a-markdown-file-under-design-workflows-roles-whose-front.md) defines the first seven. [ADR-0211](../../adrs/0211-the-orchestrator-s-trigger-vocabulary-gains-the-events-moved-thread-planned.md) adds `moved`, `thread`, `planned`, `ready-empty`, and `release-due`. [ADR-0329](../../adrs/0329-a-passed-close-out-or-rebase-and-resolve-job-of-a-story-still-in-review-starts.md) adds `verified` and its condition `passed-in-review`.

A condition narrows a trigger to the events it holds for. flai implements each one.

| Condition | Qualifies | Holds when |
|-----------|-----------|------------|
| `stale-figures` | `edited` | Someone other than a planner or the story's own agent edited a backlog or ready story's goal, criteria, or touches when its forecast or cost of delay value is older than the edit, or its cost of delay's inputs after its value |
| `replan-agent` | `accepted`, `cancelled`, `reordered` | `planning.replan` is `agent`; for each story whose delivery moved, in the order the replay moved them |
| `each-ready-story` | a schedule | Once for every ready story, in pull order |
| `to`, written `{to: <state>}` | `moved` | The item moved to `<state>`, any state the workflow has; on a call, `item_move` and `flai move`, it allows only a move to `<state>`, which must be the workflow's initial state, `backlog` in the baseline |
| `draft-changed` | `edited` | The item edited is a story that is a draft after the edit |
| `awaits-orchestrator` | `thread` | The thread awaits the orchestrator, or awaits the operator and its newest entry is by a story's agent, `agent-S-nnnn`, or a planner. It does not hold for a thread that awaits the operator and whose newest entry is by `flai serve`, by the orchestrator, or by anyone else ([ADR-0350](../../adrs/0350-the-condition-awaits-orchestrator-holds-for-a-thread-that-awaits-the-operator.md)) |
| `awaits-delegate` | `thread` | The thread awaits the operator, and one of these is so: another author's recommendation is pending on it, it is a permission prompt, it asks for a waiver, the orchestrator opened it, or the orchestrator may not answer threads. On any other thread that awaits the operator, it holds once `roles.delegate.after` has passed, 30 minutes when unset. None of these holds on a thread that needs a credential, on one the delegate left to the operator, save for a class since turned on, or on one whose decision left the operator an act that waits for them. So that the delegate works out a preference and decides nothing, it also holds on a thread whose newest decision the operator overruled in the last 30 days with no preference, while no standing preference names the thread, a struck one included, and its item is not cancelled. Only the role `delegate` may name it |
| `passed-in-review` | `verified` | The verdict is `passed`, a job ran rather than the verify record answering, and the story is in a state of the workflow's waiting kind, `review` in the baseline, when `flai serve` looks |

ADR-0211 adds `draft-changed`, `awaits-orchestrator`, and the two conditions `to-review` and `to-backlog`, which [ADR-0304](../../adrs/0304-a-role-file-names-the-state-a-move-goes-to-with-one-condition-to-written-when.md) makes one, `to`. An entry reads `{event: moved, when: {to: review}}` or `{call: item_move, when: {to: backlog}}`. A state the workflow lacks is `roles.file`, and on a call a state other than the initial state is `roles.grant`. [ADR-0433](../../adrs/0433-a-delegate-role-decides-for-the-operator-on-each-thread-that-awaits-them-except.md) adds `awaits-delegate`. `when: to-review` and `when: to-backlog` still work, with no finding: flai reads them as `{to: review}` and `{to: backlog}`, which a file writes instead.
