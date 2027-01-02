---
id: ADR-0440
title: "The story's agent, the explorer, and the verifier are built-in role files in ADR-0207's format, rendered and judged from the main branch's copy above a floor in Go"
status: accepted
date: 2027-01-02
supersedes: []
superseded_by: []
refines: [ADR-0060, ADR-0107, ADR-0207, ADR-0236, ADR-0250, ADR-0368, ADR-0413]
topics: [cli, template, conventions, delegation, workflow]
---

# ADR-0440 The story's agent, the explorer, and the verifier are built-in role files in ADR-0207's format, rendered and judged from the main branch's copy above a floor in Go

## Context

The strategic roles are files: [ADR-0207](0207-a-strategic-role-is-a-markdown-file-under-design-workflows-roles-whose-front.md) gives each a file under `design/workflows/roles/`, [ADR-0236](0236-a-built-in-role-s-claude-code-definition-is-generated-into-flai-cache-agents-by.md) generates its harness definition into `.flai-cache/agents/`, and [ADR-0250](0250-a-role-file-s-start-prompt-is-a-text-template-in-its-front-matter-s-start-field.md) renders its start prompt from a template in the file. The board is a file too ([ADR-0301](0301-the-board-is-a-workflow-file-design-workflows-board-md-whose-front-matter-names.md)). The story's agent, the agent that does the work, is still Go:

- Every prompt it gets is a format string in `flai/internal/harness/harness.go`: `Prompt`, its `why` switch, and the helpers `rules`, `delegation`, `review`, `closeTasks`, `outside`, `instance`, `shared`, `answeredStep`, `startStory`, `takeUp`, and the `SentBack` methods such as `stays` and `staysInContainer`. ADR-0250's Consequences keep it there.
- Its sub-agents are the static `explorer.md`, `verifier.md`, and `cold-reader.md` ([ADR-0439](0439-before-the-operator-sees-a-text-a-story-s-agent-wrote-for-them-a-cold-reader.md)) that the template copies into `.claude/agents/`, for Claude Code alone. ADR-0236 left them hand-written because they are sub-agents and not roles.
- What it and its sub-agents may do is the guard's Go ([ADR-0060](0060-a-claude-code-pretooluse-hook-flai-guard-refuses-any-sub-agent-s-call-that.md), `flai/internal/guard/`). Even a grant to a role file needs Go rows (D-0689).
- When `flai serve` starts or resumes it, how many times it restarts it ([ADR-0368](0368-a-project-s-manifest-names-agent-auto-restarts-which-flai-serve-reads-over-the.md)), and the steps `task_done` runs ([ADR-0107](0107-flai-task-done-closes-a-task-in-one-call-commit-sync-move-log-widen-touches.md)) are Go.

E-0040 makes all of this data a project holds, so that a project changes how its stories are worked in a story the operator accepts, with no flai release. Ten stories build it, and each builds to the format this decision fixes. E-0040's Notes list six choices for the operator, each with a recommendation. The planners of the later stories found more points the format must settle, and the delegate confirmed several of them in the operator's place on TH-1531, TH-1534, TH-1535, TH-1536, and TH-1721. They are recorded here, with the six choices, which the delegate settled in the operator's place on TH-1898, a thread on S-0997.

Two constraints shape the answer. The host's flai is older than the main branch between a story's acceptance and the next upgrade, so a file that names what an older flai does not know must not stop every story's agent ([ADR-0427](0427-flai-runs-a-workflow-file-that-names-a-rule-it-does-not-implement-without-that.md)). And a role file is code the operator runs (ADR-0207 §7), so the story's agent must not be able to widen its own grants by editing the copy in its worktree.

## Decision

**The story's agent is a built-in role file, `design/workflows/roles/story.md`, in ADR-0207's format: its front matter names its definition, one start template per situation, the sub-agents it may hand work to, its grants, its triggers, its restart limit, its task loop, and its hand-off before review; its body is its definition's prompt, with the baseline marker and `## Project additions`. The explorer and the verifier are built-in sub-agent role files, `explore.md` and `verify.md`, whose harness definitions flai generates. Every reader takes the copy on the main branch, read with git, and a floor in Go holds the story's agent and its sub-agents whatever a file says. A project with no file runs the baseline flai carries, which renders today's prompts byte for byte.** This refines ADR-0060, ADR-0107, ADR-0207, ADR-0236, ADR-0250, ADR-0368, and [ADR-0413](0413-the-http-mcp-server-judges-each-tool-call-of-a-run-s-caller-with-flai-guard-s.md) as the sections below say; the rest of each stands.

Each of the six choices in E-0040's Notes was settled on TH-1898, by the delegate's decision in the operator's place (ADR-0433). `## Choices for the operator` gives each with the answer and the alternatives passed over. Choice 2's answer differs from the draft's recommendation, and §14 carries it; §4 carries the decision's two corrections.

### 1. Three kinds of role file, and the names they take

`design/workflows/roles/` now holds three kinds of file. flai tells them apart by their front matter:

| Kind | Told by | Baseline files | Loaded by |
|------|---------|----------------|-----------|
| Strategic role | `role` is neither `story` nor a sub-agent's, and `sub_agent` is absent | `planner.md`, `orchestrator.md`, `analyzer.md`, `curator.md`, `assistant.md`, `merger.md`, `delegate.md` | `roles.Load` and `roles.Baseline`, as today |
| Story role | `role: story` | `story.md` | A loader of its own (S-0998, S-1005) |
| Sub-agent role | `sub_agent: true` | `explore.md`, `verify.md` | A loader of its own (S-1001) |

- `story.md`, `explore.md`, and `verify.md`, and any further story role or sub-agent file a project writes, stay out of the strategic roles' list: `roles.Load` sets them aside, and `roles.Baseline` and `baselineNames` do not name them. The dashboard's role list, the strategic launchers, the guard's built-in tools, and `roles.reserved` then need no change, as S-0998 and S-1001 assume.
- `roles.ReservedRoles` (`story`, `explore`, `verify`) and `roles.ReservedNames` (`explorer`, `verifier`, `cold-reader`) stay refused to a strategic role file. `role: story` is now the story role's, in the baseline `story.md` and in any further story role a project defines (§13). `role: explore` with `name: explorer`, and `role: verify` with `name: verifier`, are now the built-in sub-agent files'. `story` joins `roles.ReservedNames`, so that no strategic role takes the story role's name.
- A name is unique across the three kinds. `flai check` reports `roles.file` for a second file of any kind with the same `name`.
- `flai role list`, `flai role show`, and `flai role definition` cover the story role and the sub-agents (S-0999, S-1001). `flai role definition --write` with no name still writes the strategic built-in roles, and the two sub-agents (§7); no definition is written for the story role, whose agent is the session itself.

### 2. The story role file's front matter

Every field is plain YAML. `flai check` reports `roles.file` for a file that does not parse, misses a required field, or gives a value outside the allowed ones, as ADR-0207 §2 does.

| Field | Type | Meaning | Allowed values |
|-------|------|---------|----------------|
| `title` | string | The document's title. | Any. Required. |
| `updated` | date | The day of the last meaningful edit. | `YYYY-MM-DD`. Required. |
| `status` | string | The documentation standard's status. It gates nothing. | `draft`, `active`, `deprecated`. Required. |
| `name` | string | The story role's name. The item's `role` field and the manifest's mapping name it (§13), and `flai role`, `item_get`, and the dashboard show it. | Kebab-case; equal to the file stem; unique across every role file; `story` for the baseline; not `explorer`, `verifier`, or `cold-reader`. Required. |
| `role` | string | The verb `flai prime --role`, `FLAI_ROLE`, and a convention's `roles` take. | `story`. Required. |
| `definition` | mapping | What describes the session, and the model it runs on. | The keys `description`, required, and `tools` and `model`, each optional. Required. |
| `definition.description` | string | What the role is for, as `flai role list` shows it. | Not empty. Required. |
| `definition.tools` | list of strings | The harness tools the session has, in Claude Code's names, when the file restricts them. | Tool names as ADR-0207 §2 takes them. Default: absent, the harness's own set with the host's allowed tools, as today. |
| `definition.model` | string | The model. The story's agent's model in the manifest (`agent.model`, a story's own `agent` block) wins over it, as ADR-0207 §4 puts a role's agent's model over its file's. | `inherit` or a model ID. Default `inherit`. |
| `topics` | list of strings | The topics the role's pack selects, first in the pack, before the story's own. | Topic names `flai check` accepts. Default `[]`. |
| `starts` | mapping | One Go `text/template` per situation, keyed by the situation's name (§5, choice 1). | Keys from §5's table; each value a block scalar that parses over §6's fields. A situation the file leaves out renders the baseline's template. Default: the baseline's, every situation. |
| `parts` | mapping | Named templates the situations share, each called with `{{template "<name>" .}}`, so that a paragraph every situation carries is written once (§5). | Keys from the baseline's list of parts, or a project's own kebab-case name; each value a template over §6's fields. A part the file leaves out is the baseline's. Default: the baseline's. |
| `sub_agents` | list of strings | The sub-agent role files the story's agent may hand work to, by `name` (§7). | Names of sub-agent role files, the project's or the baseline's. Default `[explorer, verifier]`. |
| `tools` | list of call entries | flai's MCP tools the session may call beyond the reads every agent has (§8). | As ADR-0207 §2 and §5, with the story role's conditions. Default: the baseline's list, today's calls. |
| `commands` | list of call entries | flai commands the session may run beyond the reads (§8). | As ADR-0207 §2 and §5. Default: the baseline's list. |
| `files` | list of strings | Folders beyond the story's worktree under which the session may edit a file (§8). | As ADR-0207 §2: not the root, `.git/`, `.claude/`, or `{design}/workflows/`, nor a folder holding one. Default `[]`. |
| `trigger` | list of strings | The kinds of start on which `flai serve` starts or resumes a story's agent (§9). | Names from §9's table; `asked` and `rebase-stopped` required. Default: every name. |
| `auto_restarts` | integer | How many times in a row `flai serve` restarts a story's agent that ended with its story in progress (§9). | A whole number of 0 or more. Default `2`. |
| `loop` | list of strings | The steps `task_done` runs, in order (§10, choice 5). | Step names from §10; every fixed step once, in its order. Default `[commit, tell, sync, move, log, touches, check, inbox]`. |
| `hand_off` | list of strings | The steps before the move to review, in the order each begins (§10). | `close-out`, `review`, `evidence`, `move`, each once, in that order. Default: that list. |

A call entry is ADR-0207 §2's: the call's name, or `{call: <name>, when: <condition>}`. A story role file takes no `action`, `item`, `charge`, `works_story`, `permissions`, `start`, or `indicator`: each is a strategic role's, and `flai check` reports `roles.file` for one here. A story role runs behind no host action of its own; `flai serve`'s story launcher and the `agent` host action start it, as today.

### 3. The body, and a project's additions per situation

- The body is the definition's prompt, as ADR-0207 §4 has it. It carries the baseline marker `<!-- system-flow:end-of-baseline -->`; above it is the baseline text, and below it, under `## Project additions`, the project's own.
- The baseline's body holds no text above the marker. A session whose story role's body, without the marker line and without the `### Start prompt` sections, holds no text starts as today, with no definition passed. A body that holds text is passed to the session as its definition's prompt on a harness that takes one (claude-code, through `--agents` and `--agent <name>`), and left out on one that does not, as the adapter's capabilities say ([ADR-0130](0130-every-harness-meets-flai-through-neutral-contracts-an-adapter-s-capabilities-a.md)). S-1001, which generates the definitions, builds it.
- A project adds to one situation's prompt under a heading `### Start prompt: <situation>` in `## Project additions`, with the situation's name from §5 (TH-1531). The text from that heading to the next heading of level three or above, or the end of the body, is rendered over the same fields and appended to that situation's rendered prompt after a blank line, as ADR-0250 §1 appends a strategic role's. It is left out of the definition's prompt.
- In `story.md`, a `### Start prompt` with no situation is `roles.file`, since it names no situation to add to, and so is a heading that names a situation §5 does not list. A strategic role's `### Start prompt` keeps its meaning (ADR-0250 §1).

### 4. A file flai cannot read, or reads only in part

- **A file that does not parse.** A story role whose file does not parse, or breaks a rule `flai check` reports as `roles.file` other than an unknown name, refuses the start: `flai serve` starts no agent for the story, and logs and says why. It does not fall back to the baseline, as `roles.Builtin` does for a strategic role, since the baseline could grant the story's agent more than the project's file does.
- **The way out of a broken file** (TH-1898). While the main branch's `story.md` does not parse, no story's agent starts, so no story can repair it. The operator corrects the file, or reverts the commit that broke it, on the main branch. The refusal to start says so, naming the file and the parse error, and `flai check` in the close-out keeps such a file from landing in the first place.
- **A session already under way when the file breaks** keeps, until the file parses again, only these calls (TH-1898): the reads every agent has; edits in its own story's worktree; and what closes the work in hand, such as `task_done`, `stream_state`, `test`, `verify`, `criteria_tick`, and its own threads and conversations (`thread_reply`, `thread_open` on its story, `message_reply`). The floor (§11) holds throughout, and every other call is refused, naming the file and its error.
- **A name an older flai does not know** (TH-1536), such as a field, a situation, a part, a template field, a trigger, a step, or a condition that a later story of E-0040 adds. flai passes over it with a warning in its log and still starts the agent, as ADR-0427 has it for the workflow file, and `flai check` still fails on it, so a misspelled name cannot land.
  - An unknown field of the front matter is passed over.
  - A situation's template that names a field this flai does not know renders the baseline's template for that situation instead. A `### Start prompt: <situation>` addition that does is left out.
  - An unknown name among the grants allows nothing, and an unknown name among the triggers starts nothing. A call entry with a condition flai does not know is dropped whole, not only its condition, since dropping the condition alone would allow the call without its limit.
  - An unknown step of the loop is passed over; the fixed steps are always there.
  - The story role's field names, and the sub-agent files', join `flai/internal/workitem/front-matter-fields.txt`, so that the first release with a new field raises `flai.minimum`, and an upgraded host reads the field.
- **A template that does not parse**, or a part a template calls that exists nowhere, refuses the start, as above.
- **A broken sub-agent file.** A sub-agent file (`explore.md`, `verify.md`, or one a project wrote) that, on the main branch, does not parse, or breaks a rule `flai check` reports as `roles.file` other than an unknown name, refuses the start of every story whose role names it in `sub_agents`, as a broken `story.md` does, with the same way out, since the start would otherwise hand work to a sub-agent whose grants flai cannot read.

### 5. The situations

A situation is one kind of start or resumption of a story's agent, and the key of its template under `starts:`. flai takes the first row below that applies to the start, in the order `Prompt` checks them today. The probe (`Request.Probe`), a trial of an agent image that `scripts/agent-container.sh --probe` starts, works no story: it is no situation, and its prompt stays in Go (`probe`), since what a trial of an image is told is no project's to change. The strategic roles, the merger, and the delegate render their own files' `start` (ADR-0250), and the assistant's turn is the operator's message; none of them is a story's situation.

The column *Carries* says what the prompt holds. *Workflow* is the whole workflow: how to start or take the story up, the delegation and review, the close of tasks, the rules, and the fields' paragraphs. *Rules* is the situation's own words and the part `rules` alone. *Own* is the situation's words alone. A new session carries the whole workflow, but for `commit` and `rebase-stopped`; a session that goes on in the last one keeps its first prompt and gets only its own words and `rules` (D-0810).

| Situation | Applies when (`Request`, in `Prompt`'s order) | Trigger | Carries | Fields its template renders over, beyond `.Name`, `.Story`, `.Root` |
|-----------|-----------------------------------------------|---------|---------|---------------------------------------------------------------------|
| `commit` | `Commit` is set and `Answered` is not: the operator asked for the worktree's uncommitted work to be committed (S-0140) | `asked` | Own | `.Commit`, the worktree |
| `message` | `Answered` is a conversation, `MS-nnnn`: another story's agent wrote to the story (S-0335) | `message` | Rules | `.Answered` |
| `answered` | `Answered` is a thread: the question the agent ended on is answered, or the delegate decided it (ADR-0433 §5) | `answered` | Rules | `.Answered`, `.SentBack.Decided`, `.Formula` (the part `answered-step`) |
| `rebase-stopped-resumed` | `SentBack.Stays` and `SentBack.Resumed` are set: flai serve's rebase of the waiting story stopped on conflicts the merger cannot take ([ADR-0401](0401-when-main-s-head-moves-flai-serve-rebases-each-story-waiting-before-the.md) §3) | `rebase-stopped` | Rules | `.SentBack.Stays`, `.SentBack.Thread`, `.InContainer` (the container's text, `staysInContainer`, [ADR-0428](0428-a-rebase-stop-of-a-story-waiting-before-the-validating-lane-always-has-one-who.md) §4) |
| `rebase-stopped` | `SentBack.Stays` is set, in a new session | `rebase-stopped` | Rules | As `rebase-stopped-resumed` |
| `sent-back-by-hand-resumed` | `SentBack.Resumed` and `SentBack.ByHand` are set: someone moved the story back from review by hand (I-0397) | `sent-back` | Rules | `.SentBack.ByHand`, `.SentBack.Thread` |
| `sent-back-on-reply-resumed` | `SentBack.Resumed` and `SentBack.RepliedIn` are set: flai sent the story back from review or the validating lane on the operator's reply on an open thread (S-1061) | `sent-back` | Rules | `.SentBack.RepliedIn`, `.SentBack.Reply`, `.SentBack.Thread`, `.SentBack.Theirs` ([ADR-0410](0410-a-story-s-move-to-review-refuses-while-a-thread-on-it-is-open-or-answered-and.md) §2), `.SentBack.Decided`, `.SentBack.ActDone` |
| `reply-resumed` | `SentBack.Resumed` and `SentBack.Replied` are set: a reply on a thread of the story in progress that its last run did not read ([ADR-0407](0407-a-thread-on-a-started-story-is-its-agent-s-and-any-other-its-opener-s-and-an.md) §3, [ADR-0412](0412-a-run-has-read-a-reply-on-a-thread-its-agent-owns-when-the-agent-s-last-look-at.md)) | `reply` | Rules | `.SentBack.Reply`, `.SentBack.Thread`, `.SentBack.Decided`, `.SentBack.ActDone` |
| `sent-back-no-thread-resumed` | `SentBack.Resumed` and `SentBack.Job` are set: the job that sent the story back could not open its thread, and the agent starts from the job's record ([ADR-0432](0432-a-send-back-whose-thread-cannot-be-written-starts-the-story-s-agent-from-the.md), `startRecordSentBack` in `flai/internal/serve/sendback_record.go`) | `sent-back` | Rules | `.SentBack.Job`, `.SentBack.What`, `.SentBack.Log`, `.SentBack.State`, `.SentBack.From` |
| `sent-back-resumed` | `SentBack.Resumed` is set: flai sent the story back on a thread, on its pull request, from the merge queue, an acceptance, its kluster namespace, or a state's job | `sent-back` | Rules | `.SentBack.Thread`, `.SentBack.What`, `.SentBack.From`, `.SentBack.Queue`, `.SentBack.Acceptance`, `.SentBack.Kluster`, `.SentBack.State`, `.SentBack.Repeat` |
| `sent-back-by-hand` | `SentBack.ByHand` is set, in a new session | `sent-back` | Workflow | As `sent-back-by-hand-resumed` |
| `sent-back-on-reply` | `SentBack.RepliedIn` is set, in a new session | `sent-back` | Workflow | As `sent-back-on-reply-resumed` |
| `reply` | `SentBack.Replied` is set, in a new session | `reply` | Workflow | As `reply-resumed` |
| `sent-back-no-thread` | `SentBack.Job` is set, in a new session | `sent-back` | Workflow | As `sent-back-no-thread-resumed` |
| `sent-back` | `SentBack` is set otherwise, in a new session | `sent-back` | Workflow | As `sent-back-resumed` |
| `begun` | `Begun` is set: the operator started here a story in progress that was begun on another host, or outside flai serve ([ADR-0064](0064-a-story-in-ready-or-in-progress-with-no-agent-run-on-this-host-is-started-here.md)) | `asked` | Workflow | `.Begun` |
| `auto-restart` | `Restart` and `AutoRestart` are set: flai serve restarted the agent on its own ([ADR-0108](0108-flai-serve-restarts-a-story-s-agent-that-ended-with-its-story-in-progress-up-to.md)) | `auto-restart` | Workflow | `.Restart`, `.AutoRestart` |
| `usage-limit` | `Restart` and `AfterLimit` are set: the last agent ended on the usage limit, and the host's budget no longer holds its provider (ADR-0209 §5) | `usage-limit` | Workflow | `.Restart` |
| `restart` | `Restart` is set: the operator restarted the agent (S-0116) | `asked` | Workflow | `.Restart` |
| `started-past` | `Started` is set and `Past` is not empty: the operator started the story now, past a hold or a full in-progress limit (S-0182) | `asked` | Workflow | `.Past` |
| `started` | `Started` is set: the operator started the story now, from its page or with `flai serve agent start` (S-0115) | `asked` | Workflow | none beyond the workflow's |
| `pull` | none of the above: the story entered ready and flai serve pulled it, a story whose dated block flai serve closed when its date came among them ([ADR-0418](0418-a-story-blocked-until-a-date-gives-up-its-lane-and-waits-in-ready-and-flai.md)) | `pull` | Workflow | none beyond the workflow's |

Each situation's template holds its own words: the sentence that says who the agent is and why it was started, and, in a new session, how it starts the story or takes it up (`startStory` or `takeUp` today, which a situation may call as a part). What the situations share is in `parts`. The baseline's parts replace the Go helpers one for one: `rules`, `delegation`, `review`, `close-tasks` (`closeTasks`), `outside`, `shared`, `instance`, `answered-step` (`answeredStep`), `start-story` (`startStory`), `take-up` (`takeUp`), and `cold-read` (`coldRead`, ADR-0439), and the words of the `SentBack` methods (`stays`, `staysInContainer`, `then`, `fromRecord`, `byHand`, `replied`, `onReply`, `actDone`, `listed`) as parts or inside the situations that use them, as S-0998 cuts them. `harness.go` computes the fields and holds none of the text.

**What varies inside a situation and makes none of its own.** Each of these is a field every situation that carries the workflow renders over, and the baseline's parts render today's words for each value:

| Variation | Field | What it changes |
|-----------|-------|-----------------|
| In a container or on the host | `.InContainer`, from `Request.Inner` | Closing tasks with `task_done` alone, the moves with `item_move`, the close-out's commit and sync on the host ([ADR-0246](0246-a-container-that-runs-a-story-s-agent-mounts-the-main-checkout-s-git-read-only.md), I-0272), and the whole text of a stopped rebase (`staysInContainer`, ADR-0428 §4) |
| A formula's instance | `.Formula` | The paragraph `instance`, the part `answered-step` in `answered`, the delegation without the verifier, and the review `none` (S-0422, ADR-0404 §5) |
| Shares | `.Shares` | The paragraph `shared` ([ADR-0134](0134-flai-serve-asks-the-agent-of-a-story-in-progress-about-each-ready-story-it.md)) |
| Outside folders | `.Outside` | The paragraph `outside` and the delegation's words to a sub-agent ([ADR-0289](0289-flai-serve-gives-a-story-s-agent-and-its-sub-agents-the-outside-folders-the.md) §6) |
| Sub-agents turned off | `.DisabledRoles` | The delegation and the review (ADR-0372 §4) |
| Who reviews the diff before the move to review | `.Review` | `verifier`: a fresh verifier while the close-out runs, with the agent reviewing itself where the harness gives it no sub-agents; `self`: the agent, since the project turned its verifier off; `none`: a formula's instance, which has no diff ([ADR-0405](0405-before-every-move-to-review-a-story-s-agent-has-its-verifier-review-the-diff-at.md), ADR-0416 §9, `review` in `harness.go`) |
| The delegate's decision | `.SentBack.Decided` | In `answered`, `reply`, and `sent-back-on-reply`, that the decision stands as the operator's answer (ADR-0433 §5) |
| An act the decision left the operator, now done | `.SentBack.ActDone` | In `reply` and `sent-back-on-reply`, that the thread is resolved and the agent writes nothing on it ([ADR-0436](0436-a-resolve-that-ends-the-wait-for-an-act-the-delegate-s-decision-left-the.md)), under the thread's trigger entry |

### 6. The fields the templates render over

The template is Go's `text/template` with its built-ins, as ADR-0250 §2 has it, and the rendered text is trimmed of the whitespace around it. The fields are named after `harness.Request` and `harness.SentBack`, so that each is found in the code by its name:

| Field | Type | What it holds |
|-------|------|---------------|
| `.Situation` | string | The situation's key. |
| `.Name` | string | The run's `FLAI_AGENT`. |
| `.Story` | string | The story's ID. |
| `.Root` | string | The project's directory, where the agent runs. |
| `.Commit` | string | The story's worktree, in `commit`; empty otherwise. |
| `.Answered` | string | The thread answered, or the conversation written on. |
| `.Restart` | string | How the last agent ended. |
| `.AutoRestart` | string | Which automatic restart this is, such as `1 of 2`. |
| `.AfterLimit` | bool | Whether the restart follows a usage limit. |
| `.Started` | bool | Whether the operator started the story now. |
| `.Past` | list of strings | What that start went past. |
| `.Begun` | mapping | `.By`, `.At`, `.Agent`, `.Host`, `.Threads`, and `.Said`, the clause `Begun.Said` gives; nil when not begun elsewhere. |
| `.Shares` | list | Each share's `.Conversation`, `.Holder`, `.Paths`, and `.Split`. |
| `.Formula` | string | The formula the story is an instance of; empty for none. |
| `.Outside` | list of strings | The folders outside the project the operator grants. |
| `.DisabledRoles` | list of strings | The sub-agents' roles turned off, sorted. |
| `.InContainer` | bool | Whether the agent runs in the container harness's container. |
| `.Review` | string | `verifier`, `self`, or `none`, as §5 says. |
| `.SentBack` | mapping | Nil when the start is no send back, reply, or rebase stop; else `.Thread`, `.What`, `.Resumed`, `.Queue`, `.Acceptance`, `.Kluster`, `.ByHand`, `.RepliedIn`, `.Reply`, `.Theirs`, `.Replied`, `.Decided`, `.ActDone`, `.State`, `.Repeat`, `.Job`, `.Log`, `.Stays`, and the computed `.From` (`from`), `.Replier` (`Replier`), and `.RepliedBy` (`repliedBy`). |

Where the built-ins cannot render today's words byte for byte, such as a list joined with its own separators, S-0998 may add a field that holds the text Go computes, named in the roles README and known to `flai check`. `flai check` executes each situation's template and each part over a start with every field empty and over one with every field set, as ADR-0250 §2 does, and reports the template's error with the field it names.

### 7. The sub-agent role files

`explore.md` and `verify.md` are built-in sub-agent role files. A project may write more, each a sub-agent its story role may name.

| Field | Type | Meaning | Allowed values |
|-------|------|---------|----------------|
| `title`, `updated`, `status` | | As in §2. | Required. |
| `name` | string | The definition's name, which the Agent tool takes as `subagent_type`. | Kebab-case; equal to the stem, except `explorer` in `explore.md` and `verifier` in `verify.md`; unique across every role file; not `cold-reader`, which stays the hand-written definition's. Required. |
| `role` | string | The verb `flai prime --role` and `agent.roles.<role>` in the manifest take. | `explore` in `explore.md`, `verify` in `verify.md`; a project's own kebab-case verb otherwise, not a strategic role's or `story`. Required. |
| `sub_agent` | boolean | Marks the file as a sub-agent's. | `true`. Required. |
| `definition` | mapping | What flai generates the definition from: `description`, `tools`, `model`. | As ADR-0207 §2; all three required. The baseline's are today's `.claude/agents/explorer.md` and `verifier.md`, with `model: haiku` and `model: sonnet`. |
| `topics` | list of strings | The topics its pack selects ([ADR-0059](0059-a-story-s-agent-hands-search-test-runs-and-verification-to-an-explorer-and-a.md)). | Default `[]`. |
| `tools`, `commands`, `files` | lists | What the guard allows it beyond the reads, under the floor for sub-agents (§8, §11). | As ADR-0207 §2. Default `[]` each: the explorer and the verifier read. |

The body is the definition's prompt, with the marker and `## Project additions`, as ADR-0207 §4 has it. A sub-agent file takes no `starts`, `parts`, `sub_agents`, `trigger`, `auto_restarts`, `loop`, `hand_off`, `action`, `item`, `charge`, `works_story`, or `permissions`.

- **Generated definitions.** flai generates each sub-agent's harness definition from its file, as ADR-0236 does for a strategic role: `flai role definition explorer` prints it, and `flai role definition --write` writes `.flai-cache/agents/explorer.md` and `verifier.md` with the strategic roles'. The static `.claude/agents/explorer.md` and `verifier.md` give way to relative links to them, which the operator makes once and commits, and the template ships no copy. `flai check` holds an existing `.claude/agents/<name>.md` to its file as ADR-0236 says. `flai serve` passes each sub-agent the story role names in the `--agents` JSON at every start, from the main branch's copy (§12), and to a strategic run whose `definition.tools` holds `Agent` too (TH-1533). `flai guard` reads a sub-agent's tools from its generated definition.
- **A sub-agent's model** (choice 6). `agent.roles.<role>.model` in the manifest stays, and wins over the file's `definition.model`, as ADR-0236 puts a role's agent's model over its file's.
- **The story role names its sub-agents** in `sub_agents`. A sub-agent with a role file that the story role does not name is denied the session by name, `Agent(<name>)`, as `disallowedRoles` denies one today.
- **Turned off.** `agent.roles.<role>.enabled: false` still turns a sub-agent off over the story role's list, in a story's session alone ([ADR-0372](0372-an-agent-names-a-project-harness-by-its-name-an-adapter-type-still-resolving.md) §4, TH-1533): the session is denied it and its definition is not passed, and `.Review` becomes `self` for the verifier. A strategic run keeps both.
- **A sub-agent with no role file**, such as Claude Code's `general-purpose`, `Explore`, and `Plan`, or the fork, keeps today's rules in Go, unchanged (ADR-0060, [ADR-0141](0141-flai-guard-refuses-a-read-only-sub-agent-a-shell-command-that-writes-a-file.md)), and is never denied by the story role's list. The task sub-agents the story's agent hands its tasks to are such sub-agents, and they edit code.
- A project with no `explore.md` or `verify.md` runs the baseline flai carries for it, which generates today's definitions.
- **The cold reader** ([ADR-0439](0439-before-the-operator-sees-a-text-a-story-s-agent-wrote-for-them-a-cold-reader.md)) gets no role file here. It stays the hand-written `.claude/agents/cold-reader.md` the template ships, a sub-agent with no role file under the rule above, so `sub_agents` never denies it, and its name stays in `roles.ReservedNames`. What the story's agent is told about it is the part `cold-read`. Making it a role file would be a decision of its own.

### 8. The grants

The grants are lists flai implements, as a strategic role's are, not an expression language: a call entry names a call, plainly or under one condition from `flai/internal/roles/conditions.go`, and entries for one call are alternatives (ADR-0207 §5). A file names a condition; it cannot define one.

- **`tools` and `commands`.** The story's agent may make the reads every agent has and the calls its file lists; the guard refuses every other call, naming the file. The baseline lists the calls a story's agent makes today, among them `story_start`, `task_done`, `criteria_tick`, `stream_state`, the `message_` tools, `item_new`, `item_edit`, `item_move`, the thread tools, `issue_new`, `issue_bump`, `adr_new`, `verify`, `test`, `kluster_deploy`, and `subproject_edit`, and their commands, so that a project with the baseline sees no change. The conditions those calls need today in Go, such as a move only of the story's own items, are added to `conditions.go` by S-1002, each named in the roles README.
- **`files`.** The worktree needs no entry, as today: ADR-0207 §2 refuses the project root, `.claude/`, and `design/workflows/` in `files`, so the story role could not list its own worktree. The session edits any file in its story's worktree, held by the floor, whose protected paths hold inside it. A `files` entry names a folder of the main checkout beyond the worktree, under `under-folder`; the baseline names none. The folders outside the project are the operator's host setting (ADR-0289), not the file's.
- **A sub-agent's grants** are read from its file in the same way, beneath the floor for sub-agents (§11). A sub-agent whose `definition.tools` holds neither `Edit` nor `Write` writes no file through the shell but under the temporary folder, as ADR-0141 has it.

### 9. The triggers and the restart limit

`trigger` names the kinds of start on which `flai serve`'s story launcher starts or resumes a story's agent, from this list flai implements. A kind of start the file leaves out starts nothing: the story waits as it would with the agent off, and the operator starts it by hand.

| Entry | Starts or resumes a story's agent | Situations |
|-------|-----------------------------------|------------|
| `pull` | When a ready story is pulled in order within the in-progress limit, a story whose dated block closed among them (ADR-0418) | `pull` |
| `asked` | When the operator starts it: from the story's page, with `flai serve agent start`, past a hold or a full limit, a restart, a commit of the worktree, or a story begun elsewhere | `started`, `started-past`, `restart`, `commit`, `begun` |
| `auto-restart` | When the last agent ended with the story in progress, up to the limit below (ADR-0108) | `auto-restart` |
| `usage-limit` | When the last agent ended on the usage limit and the host's budget no longer holds its provider, spending no automatic restart | `usage-limit` |
| `answered` | When the thread the agent ended on is answered or decided | `answered` |
| `message` | When another story's agent writes on a conversation with the story ([ADR-0121](0121-flai-tells-two-stories-of-a-trial-merge-conflict-or-a-grown-overlap-with-a.md), ADR-0134) | `message` |
| `reply` | When a reply on a thread of the story in progress, or a decision, or a resolve that ends an act's wait (ADR-0436), was not read by the last run (ADR-0407 §3, ADR-0412) | `reply`, `reply-resumed` |
| `sent-back` | When the story is sent back to in-progress from review or a later waiting state: by flai on a thread, by hand, on the operator's reply (`SentBack.RepliedIn`), or with no thread (`SentBack.Job`, ADR-0432) | the eight `sent-back` situations |
| `rebase-stopped` | When flai serve's rebase of a story waiting before the validating lane stops and the merger cannot take it (`SentBack.Stays`, ADR-0401 §3, ADR-0428) | `rebase-stopped`, `rebase-stopped-resumed` |

`asked` and `rebase-stopped` are required, and `flai check` reports `roles.file` for a story role without them. The operator's own start is never a file's to take away, and ADR-0428 holds that a rebase stop always has one who can settle it. `flai serve` reads the entries at each look, from the main branch's copy (§12), for the story role that works each story (§13).

**The restart limit.** `flai serve` takes a story's restart limit from the first of these that sets it (TH-1535):

1. the project's manifest `agent.auto_restarts`, as the main checkout holds it;
2. the project's story role's `auto_restarts`, where it differs from the baseline's;
3. the host's `agent.auto_restarts`;
4. the baseline's `auto_restarts`, 2.

This refines ADR-0368 §2, whose order was the manifest, the host, then 2, and §3, whose sources gain `role` beside `project`, `host`, and `default`; the host API and the thread past the limit name it. The template ships `story.md` with 2: counted always, the role's value would drop a host's 5 to 2 on upgrade with nobody choosing it, and ADR-0368 says nothing breaks for an existing host. A project that wants exactly 2 over its host's value sets it in its manifest.

### 10. The task loop and the hand-off before review

**The loop.** `loop` names the steps `task_done` runs, from this list flai implements, with the names `flai/internal/taskdone` gives them:

| Step | What it does | Fixed |
|------|--------------|-------|
| `commit` | Commits the worktree on the story's branch | Yes, first |
| `tell` | Messages each other open story whose claim covers what the commit changed | Yes, after `commit` and before `sync` (TH-1536) |
| `sync` | `flai stream sync`: the rebase, the trial merge, and what lies outside the claim | Yes, after `tell` |
| `move` | Moves the task to done, with any story or epic that moves with it | Yes, after `sync` |
| `log` | Writes the narrative's log entry | No |
| `touches` | Widens the task's and the story's touches to the paths the commit changed | Yes, after `move` |
| `check` | `flai check --strict` scoped to the story | No |
| `inbox` | Answers the agent's inbox | No |

The fixed steps are present once each and in that order, since holds, overlaps, and the board rely on them (choice 5). `tell` is fixed because it reads the commit the close just made: after a sync that stopped on conflicts, a second call has nothing to commit, so a `tell` placed later would lose the notice, and `tell` never stops a close, so fixing it costs a project nothing. `log`, `check`, and `inbox` may be left out, or placed in any order among the steps after `sync`, since a step before `sync` runs again on the call that follows a stopped sync. `flai check` reports `roles.file` for a loop that leaves out a fixed step, names a step twice, puts the fixed steps out of order, or puts a free one before `sync`. A close stops at the first step that fails and answers as ADR-0107 says. This refines ADR-0107, which fixed the steps and their order: they are now data, with today's as the baseline.

**The hand-off before review.** `hand_off` names the steps before the move of the story to review: `close-out` (the close-out job, or the script where flai serve is not running, [ADR-0229](0229-the-close-out-runs-as-a-flai-serve-job-the-story-s-agent-asks-for-with-the.md)), `review` (the review of the diff at the commit asked at, ADR-0405, beginning while the close-out runs, ADR-0416), `evidence` (each criterion ticked again with evidence from the branch's head, [ADR-0404](0404-an-agent-s-tick-of-a-criterion-carries-evidence-the-commit-the-files-and-the.md) §6, or left unticked where the operator waived it, [ADR-0379](0379-the-move-to-review-refuses-an-unticked-criterion-the-operator-has-not-waived.md), ADR-0406), and `move`. Each is fixed, in that order, the order in which each begins. The list is in the front matter so that a later flai may add steps a project chooses, and so that the prompt renders the hand-off from it. The waivers stay the operator's: no file lets the story's agent waive a criterion (§11).

### 11. The guard's floor

The floor is what `flai guard` refuses in Go whatever a role file, a sub-agent file, or a permission says (choice 3). A file's grant of a call the floor refuses is `roles.grant` in `flai check`, and the guard refuses the call if it is made.

| Refused | To | Where it is held today |
|---------|----|------------------------|
| An acceptance: `flai accept`, `flai move S-nnnn done`, `item_move` to done, `queue_add`, `flai queue add`, and `flai queue remove`, `hold`, and `resume` | A story's agent and every sub-agent | ADR-0207 §5, the guard's acceptance rules |
| A push or a publish: `flai push`, `git push`, `git tag` that makes a tag, `flai release` but with `--evaluate`, `release_publish`, and `flai forge push` | A story's agent and every sub-agent | ADR-0207 §5, S-0393 |
| A write to a path Claude Code protects, such as `.claude/` and `.mcp.json`, but through `permission_prompt`, which asks the operator | A story's agent; a sub-agent's write under a `.claude/` folder is refused unless auto-approve is on | [ADR-0106](0106-a-story-whose-branch-changes-a-path-claude-code-protects-is-accepted-by-the.md), ADR-0124, S-0299 |
| The kluster outside its tools: `flai kluster up`, `down`, `deploy`, `teardown`, and `promote` | Every session flai serve starts and every sub-agent; `kluster_deploy` stays the story's agent's | ADR-0254 §7 |
| A change to a work item, a thread, a conversation with another story, or the repository's history | Every sub-agent | ADR-0059, ADR-0060 |
| `flai criteria waive` and `unwaive` | Every session flai serve starts and every sub-agent | ADR-0379, ADR-0406 |
| A write of the host's configuration, `~/.flai/config.json` or the file `FLAI_CONFIG` names | Every session flai serve starts and every sub-agent | [ADR-0220](0220-flai-guard-refuses-every-sub-agent-and-every-session-flai-serve-started-the.md) |
| A call under another agent's name: `--by` or `--placed-by` naming another, or a change of `FLAI_AGENT` or `FLAI_SESSION` | A story's agent, every role, and every sub-agent | [ADR-0143](0143-flai-guard-refuses-a-story-s-agent-the-planner-and-the-analyzer-a-call-that.md) |
| `flai thread confirm`, `decide`, and `overrule`, and their host API methods | Every session flai serve starts but the delegate's own for `decide`, and every sub-agent | ADR-0090, ADR-0433 |
| `flai preference add` and `strike`, and any write of the operator's standing preferences | Every session flai serve starts but the delegate's own for `add`, and every sub-agent | ADR-0433 §9 |
| A change of the delegate's classes of decision, `roles.delegate.permissions` | Every session flai serve starts and every sub-agent | ADR-0433 §4 |
| The HTTP MCP server's bearer on a shell line (`FLAI_MCP_TOKEN`, `.flai-cache/mcp.token`), and `flai mcp` | A story's agent too, now, beside every role and sub-agent (TH-1534) | ADR-0413 §6, §8 |
| A change to the manifest's shared paths | Every session flai serve starts and every sub-agent | [ADR-0096](0096-a-story-in-review-holds-nothing-an-overlap-inside-the-manifest-s-shared-paths.md) §2 |
| `flai assistant`, and the host API's assistant methods | Every session flai serve starts and every sub-agent | S-0970 |
| A change of an item's `role` field (§13) | Every session flai serve starts and every sub-agent | New, S-1005 |

The rows on `flai thread confirm`, `decide`, and `overrule`, on the preferences, and on the delegate's classes restate what the guard holds today under ADR-0433 and the operator's answer on TH-1835; this ADR adds nothing to the delegate's powers.

What stays open: on the host, a story's agent can still read the token's file with its harness's Read tool, which the guard does not hook, and be served as the operator's session is ([I-0590](../issues/I-0590-on-the-host-a-role-can-read-the-project-s-mcp-token-with-its-harness-s-read.md)). In a container the mount of ADR-0413 §7 closes it. The rules of a story's agent's own flow stay in Go too, such as its `wait_for_events` refused while a sub-agent runs (S-0285): they are no grant.

### 12. Which copy every reader uses

Every reader of the story role and the sub-agent files takes the copy on the main branch, read with git from the main checkout's repository (TH-1534): `flai serve`'s start and its prompt (S-0998), the guard's hook and the HTTP MCP server's gate (S-1002), the triggers and the restart limit (S-1003), `task_done`'s loop (S-1004), a further story role (S-1005), and the sub-agents' generated definitions (S-1001). One copy for every reader means that a session is not started from one text and held to another.

- ADR-0207 §7 has a role file change only through a story the operator accepts. The worktree's copy would break that, since the story's agent can edit it.
- A story's container mounts the main checkout's `.git` read-only (ADR-0246) and not its `design/` (ADR-0253), so git reads the file there and on the host with no new mount. For a start in a container, `flai serve` reads the file on the host and the start request pilot reads carries it, as S-0998's T-4651 builds it.
- A main branch with no `story.md` runs the baseline. When git itself fails, the start refuses and the close stops, each saying why; the guard then holds a session under way to the calls §4 says such a session keeps, with the floor throughout.
- This refines ADR-0413 §2, whose role files are read from the main checkout: for the story role and its sub-agents, the gate reads the main branch's copy.
- `flai role` and `flai check` read the checkout they run in, so that a story that changes the file can check its change.

Effects: an uncommitted edit of a role file in the main checkout grants nothing until it is committed on the main branch. A story that changes its story role sees the change only after it lands: a story that changes the loop closes its own tasks by the old loop until then.

### 13. How a story role is chosen for a story

A story is worked by the first of these that names a story role (choice 4):

1. the story's own `role` field;
2. its epic's `role` field;
3. the manifest's mapping, a list of entries each naming a story role and the natures or tags it takes, of which the first that matches the story wins (its key and form are S-1005's to name);
4. `story`, the default.

A name that is no story role's file, the project's or the baseline's, is reported by `flai check`, and `flai serve` refuses the start naming it rather than fall back to `story`. `flai role list`, `item_get`, and the dashboard show the role working each story (S-1005).

**Only the operator changes which role works a story** (TH-1721). A role decides what an agent may do, so an agent that set its own story's role could widen its grants. ADR-0096 §2 is the precedent: no agent changes the shared paths. `flai guard` refuses the item's `role` field, in `flai edit` and `item_edit`, to every session flai serve started and to every sub-agent, whatever a role file grants, and the operator alone accepts a story that changes the manifest's mapping, which has the same effect. The gap that an `Edit` of the `role:` line in an item's file passes the guard today, since [ADR-0298](0298-flai-guard-refuses-a-write-that-replaces-a-work-item-file-whole-with-content.md) judges only a `Write` of the whole file, is closed: the guard refuses an `Edit`, `MultiEdit`, or `Write` of a work item file after which its `role` reads otherwise than before, and a story or an epic created with a role (`item_new`, `flai story new`, `flai epic new`) by any of them. A write through the shell stays open on the host, as the delegate's classes' does (ADR-0433), since the guard reads the line and not what a program writes; in a story's container the `wip/` folder is read-only (ADR-0253), which closes it there.

### 14. Upgrade and acceptance

- **Upgrade** (choice 2, TH-1898). `flai upgrade` adds `story.md`, `explore.md`, and `verify.md` when the project lacks them. It replaces one that still matches the hash the lock records for what the template last gave, as it replaces an ordinary template file today, and it keeps one the project changed and reports that the template's baseline moved, so that the operator can carry the change over in a story. Text added below the marker, under `## Project additions`, counts as a change: such a file is kept whole, with its baseline text too, and reported. A situation, a part, or a field a kept file lacks renders or runs the baseline's, so a file from before a new situation keeps working. The strategic role files keep ADR-0207 §8's merge.
- **Acceptance** (choice 2, TH-1898). A story whose branch changes a file under `design/workflows/` is accepted by the operator alone, never by the orchestrator or the merge queue: the story role, the sub-agent files, the strategic role files, the formulas, and `board.md`. Only the index files named `README.md` there are left out, since flai loads none of them as a role or a formula. The dashboard's saves take such a file only on a story's branch, as they take `board.md` (ADR-0301 §7). Today only `design/workflows/board.md` is operator-only in code (`flai/internal/preview/accept.go`, `flai/internal/mergequeue/eligible.go`, `flai/internal/docedit/docedit.go`); S-1000 widens the rule to the folder, which closes I-0514 and I-0637.
- **The delegate.** This ADR adds no rule about the delegate's role file, settings, or powers. `delegate.md` is held as every file of the folder is. What is already decided stands: the delegate decides no question about its own role file, its settings, or ADR-0433 (ADR-0433 §7), the board's workflow file is still the operator's alone to accept (ADR-0433 §7, ADR-0301 §7), and the operator alone accepts a story whose branch changes the delegate's settings (the operator's answer on TH-1835). A new rule about the delegate would be asked of the operator on a thread of its own.

### 15. The baseline

A project with no story role file runs the baseline flai carries embedded, `flai/internal/roles/baseline/story.md`, and the template ships the same file as `design/workflows/roles/story.md`, held equal by the baseline test (D-0433); the same holds for `explore.md` and `verify.md`. The baseline renders today's prompts byte for byte in every situation of §5 and every variation beside it, on the host and in a container, proven by a golden test per situation that records today's prompt before the change (S-0998). Its grants are today's, its triggers every entry, its `auto_restarts` 2, its loop today's, and its sub-agents today's definitions, so a project without the files behaves as today.

## Choices for the operator

E-0040's six choices, each with the recommendation first, its alternatives with what each costs, the points the later stories' planners attached to it, and the answer. All six were answered on TH-1898 on 2027-01-02 by the delegate's decision, which counts as the operator's does (ADR-0433). The decision took choice 2's third alternative, which the orchestrator's recommendation on the same thread had proposed, and corrected §4 in two places.

### 1. Situations

**Recommended: a `starts:` mapping with one template per situation** (§2, §5), so that each situation reads on its own, a project overrides one without copying the others, and `flai check` reports a misspelled situation.

- **Alternative: one `start` template with a `.Situation` field.** It keeps one field, as a strategic role has. Its cost: one long template with a branch for each of some twenty situations; a project that changes one copies all; and a misspelled situation is a branch that never runs, which nothing reports.
- The shared paragraphs go in `parts`, so that the mapping does not repeat `rules` and the workflow in every situation.
- **Answer (TH-1898): as recommended.** One template per situation under `starts:`, with the shared paragraphs in `parts`. Passed over: one start template with branches.

### 2. Upgrade

**Recommended: `board.md`'s rule** for `story.md`, `explore.md`, and `verify.md`: added when missing, never changed afterwards, and `flai upgrade` says when the baseline moved. The point of the epic is that the project controls them.

- **Alternative: the built-in roles' rule** (ADR-0207 §8): the template's front matter replaces the project's, keeping `topics` and the additions. Its cost: every upgrade undoes the project's templates, grants, triggers, and loop, which is what the project changed the file for.
- **Alternative: replace a file the project never changed.** `flai upgrade` replaces the file when it equals what the lock records the template last gave, and keeps and reports one the project changed. Its cost: a third upgrade rule, beside the merge and `board.md`'s. It spares the operator carrying over a baseline the project never touched, which under the recommendation they must do in a story after each template release that moves it.
- **Which files are operator-only.** Recommended: every file under `design/workflows/`, as I-0514 asks, which also holds `delegate.md` and closes I-0637 (S-1234 was drafted for that issue alone). Alternative: the story role and sub-agent files alone, beside `board.md`; its cost is that a story that changes a strategic role file, a formula, or the delegate's file can still be accepted by the orchestrator, with nobody asked.
- **Answer (TH-1898): the third alternative, and every file under `design/workflows/` but its `README.md` files.** `flai upgrade` adds the three files when missing, replaces one that still matches the hash in the lock, and keeps and reports one the project changed; text added below the marker counts as a change, so such a file is kept whole (§14). The reason: these files carry prompts that describe what flai does, so an untouched copy should follow flai, while a changed one stays the project's; the price is that one added line freezes a project's copy. The operator alone accepts a story that changes a file under `design/workflows/`; the `README.md` index files are left out, since flai loads none of them as a role or a formula, and holding them would bring the operator reviews that guard nothing. Passed over: `board.md`'s rule, under which every project would need a story for each improved prompt; the built-in roles' merge, under which each upgrade would undo what the project changed; holding only the story role and sub-agent files, under which other role files and formulas could land with nobody asked; and holding the index files too.

### 3. The guard's floor

**Recommended: no file loosens the refusals of §11**: acceptance, push and publish, protected paths, writes under `.claude/`, the kluster outside its tools, and a sub-agent's changes to items, threads, conversations, and history (ADR-0059, ADR-0060), beside what the guard refuses in Go today: `flai criteria waive` and `unwaive` (ADR-0379), the host's configuration (ADR-0220), a call under another agent's name (ADR-0143), `flai thread confirm`, `decide`, and `overrule`, `flai preference add` and `strike`, a change of the delegate's classes (ADR-0433), the HTTP MCP server's bearer and `flai mcp` (TH-1534), the shared paths (ADR-0096), and the item's `role` field.

- **Alternative: a narrower floor**, the epic's list alone, with the later refusals as absences from the baseline's grants. Its cost: a project's file that lists one grants a story's agent an operator's approval, such as a waiver or a confirmation.
- **Alternative: the floor in a file** the operator alone accepts. Its cost: a second file with the same review as the role file, and the floor then rests on a review rather than on tested Go.
- **Which copy is read** (§12). Recommended: the main branch's, read with git, for every reader. Alternative: the worktree's copy, which the story's agent can edit to widen itself; or the main checkout's, where an uncommitted edit would change every session at once; or mounting the main checkout's roles folder in the container, which needs a new ADR and one more task in S-1002.
- **A sub-agent with no role file** (§7). Recommended: today's rules in Go, unchanged. Alternative: refusing it everything but reads, which would stop the task sub-agents from editing code.
- **The story role's `files`** (§8). Recommended: the worktree needs no entry, as today; the floor holds the protected paths inside it. Alternative: an entry for the worktree, which ADR-0207 §2 would have to allow for the project root.
- **The `role` field and its gap** (§13). Recommended: the guard refuses a change of the field in `flai edit` and `item_edit`, an `Edit`, `MultiEdit`, or `Write` that changes it, and an item created with one, to every session flai serve started and every sub-agent; a write through the shell stays open on the host and is named. Alternative: leave the file edit open too, and say so.
- The gap that stays: on the host an agent can read the token's file with its harness's Read tool (I-0590).
- **Answer (TH-1898): as recommended**, with every reader taking the main branch's copy through git, today's Go rules for a sub-agent with no role file, and I-0590's gap named as open. A strict floor in tested code fits the operator's preference for strict rules. The decision also corrected §4: it names the way out of a broken `story.md`, and the calls a session under way keeps. Passed over: a narrower floor, and the floor in a file.

### 4. Choosing a story role

**Recommended: both, the item's `role` field, on the story or its epic, over the manifest's mapping by nature or tags**, with `story` the default (§13).

- **Alternative: the manifest's mapping alone.** Its cost: one story is worked otherwise only by giving it a tag the mapping reads.
- **Alternative: the item's field alone.** Its cost: every story of a kind is set by hand.
- **Who sets the field** (TH-1721). Recommended: the operator alone; `flai guard` refuses it to every session flai serve started and every sub-agent. Alternative: planners may also set it on a draft; its cost is that the orchestrator can finalize drafts, so a role an agent chose could stand without the operator seeing it.
- **The manifest's mapping.** The operator alone accepts a story that changes it (TH-1721), since it has the same effect; S-1005 builds the rule.
- **Answer (TH-1898): as recommended.** The story's `role` field, then its epic's, then the manifest's mapping, then `story`; only the operator changes the field. Passed over: the mapping alone, and the field alone.

### 5. The task loop

**Recommended: `commit`, `tell`, `sync`, `move`, and `touches` stay fixed, since holds, overlaps, and the board rely on them; `log`, `check`, and `inbox` may be left out or reordered after `sync`** (§10).

- **`tell` is fixed, after `commit` and before `sync`** (TH-1536). Alternative: a project may leave it out; other stories then learn of a change from a trial merge that conflicts (ADR-0121), or when it lands.
- **The hand-off before review.** Recommended: the close-out, the review of the diff (ADR-0405), and the evidence at the branch's head (ADR-0404) stay fixed in it, with the operator's waivers (ADR-0379) the operator's alone. Alternative: a free hand-off; its cost is a story that reaches review with no close-out or review, which the board's rules would then have to catch.
- **Alternative: every step free.** Its cost: a project that drops `sync` or `touches` breaks the holds and the overlaps other stories rely on.
- **Alternative: every step fixed.** Its cost: the loop is no data, and S-1004 builds nothing a project can use.
- This refines ADR-0107, which fixed the steps and their order. A close reads the main branch's `story.md` (§12), so a story that changes the loop closes its own tasks by the old loop until it lands.
- **Answer (TH-1898): as recommended.** `commit`, `tell`, `sync`, `move`, and `touches` are fixed in that order; `log`, `check`, and `inbox` are free after `sync`; the hand-off before review is fixed. Passed over: a free task loop, and every step fixed.

### 6. A sub-agent's model

**Recommended: it stays in the manifest's `agent.roles.<role>.model`, over the file's `definition.model`**, as ADR-0236 puts a role's agent's model over its file's (§7).

- **Alternative: the file's model over the manifest's.** Its cost: a change of model needs a story the operator accepts, where today it is a setting on the dashboard's agent page, and the sub-agents would differ from the strategic roles.
- **Answer (TH-1898): as recommended.** The manifest's model wins over the file's. Passed over: the file's model over the manifest's.

### Also settled here

These points the delegate confirmed in the operator's place, each on its thread. TH-1898 confirmed them with the six choices.

- **TH-1531**: an addition to one situation goes under `### Start prompt: <situation>`, and a `### Start prompt` with no situation is `roles.file` in `story.md` (§3).
- **TH-1534**: every reader takes the main branch's copy, read with git (§12), and the floor refuses a story's agent the HTTP MCP server's bearer and `flai mcp`, with I-0590 named as the gap that stays (§11).
- **TH-1535**: the restart limit's order is the manifest, the project's `story.md` where it differs from the baseline, the host, then 2 (§9).
- **TH-1536**: a name an older flai does not know passes with a warning and still starts, an unknown grant or trigger allows and starts nothing, a call with an unknown condition is dropped whole, `flai check` fails on it, and the field names join `front-matter-fields.txt` (§4); and `tell` is a fixed step after `commit` and before `sync` (§10).
- **TH-1721**: only the operator changes an item's `role`, and the operator alone accepts a story that changes the manifest's mapping (§13).
- **TH-1898**: three smaller calls the draft made stand: a `story.md` that does not parse refuses the start (§4), `asked` and `rebase-stopped` are required triggers (§9), and the restart limit is read in §9's order.

## Consequences

- A project changes what its story's agent is told, which sub-agents it has, what the guard allows it, when `flai serve` starts it, and what `task_done` does, in a story the operator accepts, with no flai release. A project without the files behaves as today.
- `harness.go` computes fields and holds no story prompt text. ADR-0250's Consequences, which kept the story agent's prompt in Go, no longer hold.
- Three copies of each baseline file, embedded in flai, in the template, and in this repository, carry the prompts, and the baseline test keeps them equal. A change to a prompt is a change to a file, reviewed as text.
- A project that never changed its `story.md`, `explore.md`, or `verify.md` gets each improvement to the baseline's prompts with the upgrade, so its agents follow the flai they run on (choice 2). A project that changed a file, even by one line below the marker, keeps it whole, and an improvement reaches it only through a story the operator accepts; `flai upgrade` says when one is waiting.
- A story role file that breaks stops the project's story starts until the operator corrects it, or reverts the commit that broke it, on the main branch, where a strategic role's would fall back to the baseline. `flai check` in the close-out keeps a broken file from landing.
- An edit of a role file takes effect only once it is on the main branch. A story that changes its own role is worked by the old one, and its tasks are closed by the old loop, until it lands.
- A change to what a close does raises the task-done rules number ([ADR-0180](0180-flai-task-done-refuses-an-older-flai-only-when-the-newest-flai-release-raised.md)), which S-1004 does, so that an older flai does not close tasks by a loop it cannot read.
- The static `.claude/agents/explorer.md` and `verifier.md` give way to links the operator makes once here, and the template ships no copy of them; `cold-reader.md` stays as ADR-0439 made it.
- Every file under `design/workflows/` but its `README.md` index files becomes operator-only at acceptance, under choice 2: the orchestrator no longer accepts a story that changes a strategic role file, a formula, or the story agent's prompts, so the operator reviews more stories.
- The guard reads the story's agent's and its sub-agents' grants from their files, so a new grant needs no Go rows (D-0689), and its refusals name the file.

## Alternatives considered

- **An expression language for grants, triggers, and the loop**, such as `item_move: {to: [backlog]}` or `trigger: "event == 'sent-back' && state != 'validate'"`. The guard and `flai serve` would need a small language to evaluate, and a file could state a rule no test covers. Lists of names flai implements, as `conditions.go` does, keep the logic in tested Go and the file readable, as ADR-0207 chose for the strategic roles.
- **Keeping the story agent's prompts in Go**, as ADR-0250's Consequences did. It needs no format, but a change to what a story's agent is told stays a flai release, which is what E-0040 exists to end.
- **Reading the worktree's copy.** The story's agent can edit it, so it could drop `check` from its own loop or widen its own grants, against ADR-0207 §7.
- **Reading the main checkout's copy**, as ADR-0413 §2 does for the strategic roles. An uncommitted edit there would change every session at once, with no story and no acceptance; and a story's container mounts no `design/` of the main checkout (ADR-0253), so it would need a new mount.
- **Situation templates in the body**, in fenced sections. Every reader of the body, the definition's generation, the packs, and the dashboard, would have to cut them out, as ADR-0250 found for `start`.
- **One file for the story role and its sub-agents.** It keeps one file, but the sub-agents' definitions would be generated from sections of another role's front matter, and a project could not add a sub-agent without editing the story role.
- **The sub-agents in the strategic roles' list.** `roles.Load` and `roles.Baseline` would then give them triggers, a dashboard entry, and `roles.reserved` errors, and every caller of the list would need a case for them.
- **Falling back to the baseline when a project's `story.md` does not parse**, as `roles.Builtin` does. The baseline could grant the story's agent more than the project's file, so a broken file would widen its grants.
