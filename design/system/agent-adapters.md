---
title: Agent adapters for LiteLLM and OpenRouter
updated: 2027-01-01
status: active
topics: [cli, template]
---

# Agent adapters for LiteLLM and OpenRouter

The finding of S-0339. The operator asked for research toward an epic for agent adapters for LiteLLM and OpenRouter, and for the abstractions that free flai's intent, start an agent on a story, keep it to what the operator allows, and measure what it spent, from the specifics of one vendor: what Anthropic's SDK and Claude Code give against what OpenAI's SDK and the harnesses built on it give. This document says where flai is tied to Anthropic and Claude Code today, what LiteLLM and OpenRouter offer and the harnesses that drive them, the abstractions that would let another harness stand where Claude Code stands, and ends with a recommendation. Nothing here is built. The operator's decision and the epic are recorded at the end.

Every statement about this repository comes from its files, read on 2026-10-08, and names the file or ADR it comes from. Design documents are linked; code is named by its path.

## Today

flai has one harness it knows how to drive, `claude-code`, and one escape hatch, `command`, which runs whatever the operator writes. Everything below `flai serve` that reads an agent's output, guards its calls, or answers its permission prompts reads Claude Code's formats. The MCP server, `flai mcp`, is the one piece every harness could share as it stands: it speaks the Model Context Protocol over stdio and knows nothing of who called it. Each subsection names what is neutral already and what only Claude Code provides.

### Starting and resuming an agent

An agent is a harness, a model, and a flat `config` map, kept in `system-flow.yaml` as the project's default and copied into a story's front matter when it is made ([ADR-0037](../adrs/0037-a-story-carries-its-agent-copied-from-the-project-s-default-when-it-is-made.md)). `flai serve` starts the story's agent through an adapter for its harness ([ADR-0038](../adrs/0038-flai-serve-starts-a-story-s-own-agent-through-an-adapter-with-what-the-operator.md)).

The adapter boundary is `flai/internal/harness/harness.go`:

| Piece | What it is |
|-------|------------|
| `Adapter` | Two methods: `DefaultHost() Host`, the program and arguments when the operator set none, and `Start(req Request, host Host) (Start, error)`, which builds the command and refuses what the story says that the harness does not take. |
| `Request` | What an agent is started for: `Story`, `Root`, `Project`, `Agent` (the `manifest.Agent`), `Name` (the `FLAI_AGENT` it works under), `Flai` (this executable, the agent's MCP server), `Role`, `Item`, `Focus`, `Session`, `Answered`, `SentBack` (the thread and what failed when flai sent the story back from review, and whether the agent goes on in `Session`, S-0394), `Restart`, `AutoRestart`, `Commit`, `Started`, `Past`, `Begun`. |
| `Host` | The operator's say on the host for one harness: `Program` and `Args`, set with `flai serve agent harness <name>` and the dashboard's `settings.harness` (`flai/internal/hostapi/settings.go`). |
| `Start` | `Harness`, `Argv` (program first), `Env` added to `flai serve`'s own. Run as it stands, never through a shell. |
| `Adapters` | A map of two: `ClaudeCode` (`"claude-code"`) and `Command` (`"command"`). `For` picks one by the story's `agent.harness`, falls back to `command` when the story names none and the operator set one, and to `claude-code` when the operator set none ([ADR-0261](../adrs/0261-a-story-or-strategic-agent-that-names-no-harness-falls-back-after-the-project-s.md)), and refuses any other name with `flai cannot start harness %q; it can start claude-code, command`. It refuses `none` first, in `ElsewhereRefusal`'s words: the story's agent runs elsewhere (harness none), `flai serve` starts nothing for it, and it is started with `flai story start` or given a harness `flai serve` can start. No path above the adapters starts it by mistake ([ADR-0242](../adrs/0242-a-story-s-agent-whose-harness-is-none-runs-elsewhere-and-flai-serve-starts.md)). `none` is not in the map and not in the unknown-harness list. |
| `Prompt` | The start prompt. Only the `claude-code` adapter sends it; the `command` adapter has no prompt and is told its context in environment variables. |

The two adapters are in `flai/internal/harness/adapters.go`:

| | `claude-code` | `command` |
|-|---------------|-----------|
| Program | `claude`, or the operator's | Whatever the operator set with `flai serve agent set -- <program> [args...]`; no default |
| Argument list | `claude -p <prompt> --output-format stream-json --verbose --mcp-config <json> --strict-mcp-config --name "<project> <story>"`, then `--session-id <uuid>` or `--resume <uuid>`, then `--model <model>`, the config flags, `--agents <json>`, `--agent <definition>` for a strategic agent, then `--permission-prompt-tool mcp__flai__permission_prompt`, an `--add-dir <folder>` for each of the operator's outside folders, and the operator's arguments, by default `--permission-mode acceptEdits --allowedTools Bash,Monitor,mcp__flai` ([ADR-0289](../adrs/0289-flai-serve-gives-a-story-s-agent-and-its-sub-agents-the-outside-folders-the.md)) | The operator's arguments with `{story}`, `{root}`, `{model}`, and `{harness}` replaced |
| Prompt | Positional, after `-p` | None |
| Model | `--model`, passed through unread | `{model}` and `FLAI_MODEL` |
| Config | Three keys, each checked against a pattern: `effort` (`low`, `medium`, `high`, `xhigh`, `max`) as `--effort`, `max_budget_usd` as `--max-budget-usd`, `fallback_model` as `--fallback-model`; any other key refuses the start | Not interpreted: `FLAI_AGENT_CONFIG`, a JSON object |
| Roles | `--agents`: the project's `.claude/agents/explorer.md` and `verifier.md` read as JSON definitions with the role's model laid over them ([ADR-0065](../adrs/0065-a-story-s-agent-carries-a-model-per-sub-agent-role-and-claude-code-runs-each.md)); a role on another harness, or with config, refuses the start | `FLAI_AGENT_ROLES`, a JSON object |
| MCP | `--mcp-config` with one server, `flai` on stdio, `<this flai> mcp --agent <name>`, and `--strict-mcp-config` so the project's `.mcp.json` and the operator's own servers are not loaded | Nothing: the command reaches flai however it likes |
| Session | A random UUID `flai serve` makes (`newSession` in `flai/internal/serve/agents_activity.go`, "the form Claude Code's sessions take"), passed as `--session-id` on a first start and as `--resume` when the agent is started again after its question was answered, or, since S-0394, after flai sent its story back from review on its pull request and its last run had a session ([ADR-0167](../adrs/0167-flai-serve-reads-each-pull-request-s-required-checks-and-reviews-into-kept.md)); a send back with no session to go on in starts a new one | Ignored; `FLAI_ANSWERED` carries the thread's ID instead. A send back sets nothing: the agent's inbox lists the thread |
| Environment | `FLAI_ROLE`, and `FLAI_ITEM` for the planner; `flai serve` adds `FLAI_AGENT`, `FLAI_SESSION`, `FLAI_STORY`, and `FLAI_STARTED_BY=flai-serve` | The same, plus `FLAI_MODEL`, `FLAI_HARNESS`, `FLAI_AGENT_CONFIG`, `FLAI_AGENT_ROLES`, `FLAI_ANSWERED`, `FLAI_COMMIT`, `FLAI_FOCUS` |

The manifest checks each part (`flai/internal/manifest/agent.go`): a harness matches `^[a-z][a-z0-9._-]{0,63}$`, a model `^[A-Za-z0-9][A-Za-z0-9._:/@+-]{0,127}$`, and a config key is a lower-case word with a one-line value. A harness is also one flai can start, `claude-code`, `command`, `container`, or `opencode`, or the reserved `none`: every save and `flai check` refuse any other, naming the ones flai can start ([I-0440](../issues/I-0440-the-dashboard-saves-an-agent-harness-flai-cannot-start-such-as-analysis-agent.md)). The manifest keeps its own list of those names, and a test in `flai/internal/harness` keeps it in step with `harness.Adapters`. Its error text names `claude-code` and `claude-opus-5-5` as examples, and the known roles are `explore` and `verify`. `harness.For` still refuses at the start a harness it has no adapter for. The reserved name `none` passes the check, so `flai edit --harness none` and `flai agent set --harness none` set it, and `harness.For` refuses it ([ADR-0242](../adrs/0242-a-story-s-agent-whose-harness-is-none-runs-elsewhere-and-flai-serve-starts.md)). No model name is validated anywhere: what the story writes goes to the harness as it stands.

`flai serve` reads the agent's standard output as Claude Code's stream-json, one event per line (`flai/internal/serve/stream.go`): a `system` event with subtype `init` is the session's start, `assistant` and `user` events are turn calls and tool results, `result` is the run's end, and any line that is not an event is kept as plain output. The same log feeds the live stream the dashboard shows and the usage measurement below. It is written under flai serve's state as `<key>-<story>-<start>.log`, and strategic runs as `<key>-planner-<start>.log`, `<key>-orchestrator-<start>.log`, and `<key>-analyzer-<start>.log` ([ADR-0082](../adrs/0082-flai-serve-starts-the-planner-for-an-epic-or-a-story-behind-the-plan-host.md), [ADR-0087](../adrs/0087-flai-serve-runs-one-orchestrator-per-project-behind-the-orchestrate-host-action.md), [ADR-0099](../adrs/0099-the-analyzer-runs-behind-the-analyze-host-action-and-writes-one-report-under.md)).

Neutral already: the `Adapter` interface, `Request`, `Host`, and `Start`; the manifest's agent shape and its role map; the operator's per-harness program and arguments; the MCP server the agent is given; the `command` adapter's environment contract. Claude Code's: every flag in the argument list, the three config keys, the sub-agent definitions as `--agents` JSON, the UUID session and `--resume`, and the stream-json reader every later step rests on. The `command` adapter gives flai no session to resume, no events to read, and no permission handler: an agent started through it is a black box that ends.

### Permissions

Claude Code run headless has no one to ask when a tool call needs a person's approval, so `flai serve` names flai's own MCP tool as the one Claude Code asks: `--permission-prompt-tool mcp__flai__permission_prompt`, passed by `permissionArgs` in `flai/internal/harness/adapters.go` ahead of the operator's arguments ([ADR-0086](../adrs/0086-flai-serve-gives-a-claude-code-agent-flai-s-permission-prompt-as-its-permission.md)).

The tool is `flai/internal/mcpserver/permission.go`. Its input and output are Claude Code's permission-prompt-tool contract:

| Direction | Shape |
|-----------|-------|
| In | `tool_name` (required), `input` (the tool call's input), `tool_use_id`, and flai's own `project` |
| Out | `{"behavior":"allow","updatedInput":<input>}` or `{"behavior":"deny","message":"<reason>"}` |

It approves one thing: an `Edit`, `Write`, `MultiEdit`, or `NotebookEdit` of a path Claude Code protects, inside an in-progress story's worktree, never a path in `.git`. Those paths are flai's copy of Claude Code's list, `flai/internal/protected/protected.go`: the folders `.git`, `.config/git`, `.vscode`, `.idea`, `.husky`, `.cargo`, `.devcontainer`, `.yarn`, `.mvn`, `.claude`, and files such as `.gitconfig`, `.bashrc`, `.npmrc`, `.pre-commit-config.yaml`, `.mcp.json`, and `.claude.json`. The same list drives the acceptance preview that leaves a story changing a protected path to the operator alone ([ADR-0106](../adrs/0106-a-story-whose-branch-changes-a-path-claude-code-protects-is-accepted-by-the.md)). Everything else is denied at once: the session's own `--allowedTools` and `--permission-mode` decide what a story's agent may do, as ADR-0038 has it.

Since S-0701 the default host arguments are `--permission-mode acceptEdits --allowedTools Bash,Monitor,mcp__flai`. Monitor runs a shell command, as Bash does, so a wait no longer falls to the prompt. Outside the project a session reaches only the folders the operator names on the host, per harness: `flai serve agent harness <name> --outside <dir>`, repeated per folder, `--outside ""` to clear, per project under `agent.projects` or for every project with `--all-projects`. Each must exist and is stored absolute. The setting refuses home itself, `~/.flai`, and any folder that holds the project root or that the project holds. `flai serve` puts the folders in the start request, `harness.Request`, because pilot starts the inner claude with an empty host. The claude-code adapter passes each as `--add-dir <folder>`. The container harness mounts each read-write at its own host path, and refuses home, `~/.flai`, the main checkout, the Docker socket, and any folder holding one of them, as `mountable` does for the login. The start prompt names the granted folders and says that Read, Grep, Glob, Edit, and Write are refused on any other path outside the project, where work goes through Bash and keeps its files under the worktree's git-ignored `bin/<story>/`. `permission_prompt` is unchanged, and a story names no folder ([ADR-0289](../adrs/0289-flai-serve-gives-a-story-s-agent-and-its-sub-agents-the-outside-folders-the.md), [I-0265](../issues/I-0265-a-story-s-sub-agents-write-and-monitor-are-refused-every-path-outside-its.md)).

It refuses at once, too, an `Edit`, or an edit of a `MultiEdit`, whose `old_string` ends in a space or a tab while its `new_string` does not, before any thread and under `auto-approve` alike (S-0539). Claude Code drops trailing whitespace from a new string before the call reaches flai, and flai passes `input` back as `updatedInput` unchanged, so allowing such an edit writes text the agent did not mean: S-0416's agent lost the space after `exit 0;` in a hook's condition, and fixing it took a second protected write ([I-0223](../issues/I-0223-an-edit-whose-old-and-new-strings-end-in-a-space-drops-the-space-so-a-protected-claude-settings-json-write-needs-a-second-permission-round-to-fix.md)). The refusal names the edit and tells the agent to end both strings on a character that is not a space or a tab.

Unless the project's `auto-approve` host action is on, the tool opens a thread on the story, `Allow <tool> <path>?`, showing the change, and waits at most four minutes over stdio (`mcpserver.StdioPermissionHold`), or at most 45 seconds over HTTP (`mcpserver.HTTPPermissionHold`), for an answer whose first word is `allow`, `yes`, `approve`, `approved`, or `ok` from the story's owner or the project's owner ([ADR-0097](../adrs/0097-permission-prompt-takes-an-answer-from-the-story-s-owner-or-the-project-s-owner.md)). An owner's confirmation of a recommendation on the thread answers as the recommendation begins, `allow` or `refuse` ([ADR-0420](../adrs/0420-the-owner-s-confirmation-of-a-recommendation-on-a-permission-thread-is-their.md)). Unanswered, it refuses the write and leaves the thread open, and takes the answer when the same write is made again ([ADR-0124](../adrs/0124-permission-prompt-holds-a-write-at-most-four-minutes-then-refuses-it-and-leaves.md)). Each bound sits below Claude Code's timeout on an MCP call over that transport, 30 minutes over stdio and 60 seconds over HTTP ([ADR-0215](../adrs/0215-permission-prompt-holds-a-write-at-most-four-minutes-over-stdio-and-at-most-45.md)).

The answer's owner is read from the thread entry's author, which is whatever the command that wrote it says: `--by`, else `FLAI_AGENT`, else the config's author. So `flai guard` refuses a story's agent, the planner, the analyzer, the curator, and any role a project defines a `Bash` call whose `--by` or `--placed-by` names another, or that sets `FLAI_AGENT` or `FLAI_SESSION` to anything but its own or unsets either ([ADR-0143](../adrs/0143-flai-guard-refuses-a-story-s-agent-the-planner-and-the-analyzer-a-call-that.md), [ADR-0210](../adrs/0210-flai-guard-holds-a-role-a-role-file-defines-to-its-own-name-and-session-as-adr.md)). A defined role's own name is the hook's `FLAI_AGENT`, or the name `flai serve` gives its run, `<name>` or `<name>-<item>`. A story's agent cannot answer its own permission thread as the owner.

Because a Claude Code release once changed what it accepts from the tool, `flai serve` checks each `claude` version it has not seen (`flai/internal/serve/claudecheck.go`): it reads `claude --version`, and when the version has no record in `claude-checks.json` beside its configuration, it builds a scratch project with one story in progress and auto-approve on, runs one headless `claude -p` on the model `haiku` with the adapter's own permission arguments, asks it to `Write` `.claude/flai-check.md`, and records `passed` or `failed` with Claude Code's output. Since S-0360 it runs through a provider, since [ADR-0369](../adrs/0369-a-harness-carries-its-own-provider-and-the-host-s-providers-map-the-manifest-s.md) the one the project's `claude-code` harness carries, with the environment and key a start on that harness gets, and records each version per provider, by the harness's name, `anthropic` for none; a provider whose key's variable is unset is skipped with a log line and no thread. A failure opens a thread on `system-flow.yaml` of every served project whose agents run `claude-code` and whose `claude-code` harness carries the provider the check ran through. Since S-0618 an agent on the container harness has its image's Claude Code checked inside the image: when a container start reads a version with no record through the provider of the start's harness, the same check runs, beside the start, as the image's `claude` in a `docker run` of the image, with the image's own `flai` as its MCP server on stdio, and is recorded with the image; a failure is told to that project alone ([flai-cli.md § The container harness](flai-cli.md#the-container-harness-s-0508), "The check inside an agent image"). Since S-0629 a check whose `claude -p` ends on the harness's usage limit, which the usage reader reads from its stream-json as it does a run's ([ADR-0214](../adrs/0214-a-curator-run-that-ends-on-the-harness-s-usage-limit-is-recorded-failed-with.md)), has no outcome: flai records nothing for the version and provider, opens no thread, logs the refusal with the reset time, and checks the version again at the first look after the reset, or an hour after the refusal when none is named, on the host and in an image alike. Every other failure stays final ([ADR-0270](../adrs/0270-a-permission-prompt-check-whose-claude-p-ends-on-the-harness-s-usage-limit.md), refining ADR-0106 § 2).

Neutral already: the decision itself, which files may be written, by whom, after whose answer, on which thread, and the `protected` list as a policy. Claude Code's: the tool being called by the harness rather than by the model, its `behavior`/`updatedInput`/`message` shape, the tool names it keys on, the list of protected paths being Claude Code's list, the four-minute bound, and the version check, which has no meaning for a harness that does not run `claude`.

### The guard

`flai guard` is a Claude Code hook ([ADR-0060](../adrs/0060-a-claude-code-pretooluse-hook-flai-guard-refuses-any-sub-agent-s-call-that.md)). `template/root/.claude/settings.json`, and this repository's `.claude/settings.json` which runs `"$CLAUDE_PROJECT_DIR"/scripts/flai.sh guard` instead of the installed `flai guard`, register it four times:

| Hook | Matcher | Runs when | Does |
|------|---------|-----------|------|
| `PreToolUse` | `Bash\|mcp__flai__.*` | Every session | Refuses with exit 2 and the reason on standard error; exit 0 passes |
| `PreToolUse` | `Edit\|MultiEdit\|Write\|NotebookEdit` | `FLAI_ROLE` or `FLAI_STORY` is set: `[ -n "$FLAI_ROLE" ] \|\| [ -n "$FLAI_STORY" ] \|\| exit 0` (S-0416; before it, `FLAI_ROLE` `plan`, `orchestrate`, `analyze`, or `curate`) | The same |
| `SubagentStart` | none | `FLAI_STORY` is set | Records the sub-agent; prints nothing, exit 0 |
| `SubagentStop` | none | `FLAI_STORY` is set | Removes it; prints nothing, exit 0 |

The hook's input is Claude Code's hook JSON on standard input, read by `Event` in `flai/internal/guard/claudecode.go`: `hook_event_name`, `session_id`, `tool_name`, `tool_input`, `agent_id`, and `agent_type`. From `tool_input` it reads `command` for `Bash`, `file_path` and `notebook_path` for the file tools, `content` for `Write`, the one file tool that replaces its file whole (S-0730), `old_string`, `new_string`, and `replace_all` for `Edit` and for each of `MultiEdit`'s `edits` (S-1135), and the fields of flai's own MCP tools, `id`, `to`, `type`, `draft`, `commit`, `recommendation`, `source`, and `cost_of_delay`. A sub-agent is recognised by one thing: `agent_id` is not empty. The story's agent and each strategic role are told apart by `FLAI_STORY` and `FLAI_ROLE` in the environment, which `flai serve` set: `FLAI_ROLE` is `plan`, `orchestrate`, `analyze`, `curate`, `merge`, `decide`, or the `role` of a role file a project defines.

What it keys on is Claude Code's tool vocabulary: `Bash`, `Edit`, `MultiEdit`, `Write`, `NotebookEdit`, and the MCP tool names under `MCPPrefix`, `mcp__flai__`. Within a `Bash` command it splits the shell line and judges each `git` and `flai` command by name. It refuses a sub-agent every flai MCP tool but the reads (`board`, `doc_get`, `doc_search`, `item_get`, `prime`, `thread_get`, `who_touches`, and a few more), every `git` and `flai` command that writes, a read-only sub-agent's shell command that writes a file outside the temporary folder ([ADR-0141](../adrs/0141-flai-guard-refuses-a-read-only-sub-agent-a-shell-command-that-writes-a-file.md)), and, while `auto-approve` is off, any write to a file under a `.claude/` folder ([ADR-0102](../adrs/0102-while-auto-approve-is-off-flai-guard-refuses-a-story-s-sub-agent-a-write-to-a.md)). It holds a strategic agent's own calls to its role file under `design/workflows/roles/`, or flai's baseline copy of a built-in role's, with the permissions the operator turned on in the manifest ([ADR-0207](../adrs/0207-a-strategic-role-is-a-markdown-file-under-design-workflows-roles-whose-front.md) §5, [strategic-agents.md](strategic-agents.md#role-files-s-0414)). It refuses every sub-agent and every session `flai serve` started, whatever its role or permissions, `flai shared add` and `remove` and `shared_paths_edit` ([ADR-0096](../adrs/0096-a-story-in-review-holds-nothing-an-overlap-inside-the-manifest-s-shared-paths.md)), `flai forge push` ([ADR-0166](../adrs/0166-under-pull-request-acceptance-flai-serve-pushes-a-story-s-branch-and-opens-or.md)), `flai criteria waive` and `unwaive`, the operator's approval that a story goes to review with a criterion unticked (`Guard.criteriaWaive`, S-0969, [ADR-0379](../adrs/0379-the-move-to-review-refuses-an-unticked-criterion-the-operator-has-not-waived.md)), and the `flai serve` sub-commands that write the host configuration or turn a host action on or off, `flai config set`, and `flai template use` ([ADR-0220](../adrs/0220-flai-guard-refuses-every-sub-agent-and-every-session-flai-serve-started-the.md)). It refuses every caller it runs for, before the sub-agent and role rules, a `Write`, or OpenCode's `write`, that replaces a work item file whole with content that is not that item: no front matter, front matter `workitem.ParseItem` cannot read, or an `id` or `type` other than the file's name and folder give. A work item file is `<ID>-<slug>.md` in a folder `epics`, `stories`, or `tasks` under a folder `kanban`, the archive's included, with the ID's prefix the folder's, in any checkout; the guard judges it by its path and reads nothing from disk. The refusal names the file, the item, and what is wrong, and points to `Edit` for the body and `flai edit` or `item_edit` for the fields. A `Write` that keeps the item's own `id` and `type` passes, a new item file's included, as do `Edit`, `MultiEdit`, `NotebookEdit`, and an OpenCode patch (S-0730, [ADR-0298](../adrs/0298-flai-guard-refuses-a-write-that-replaces-a-work-item-file-whole-with-content.md), [I-0352](../issues/I-0352-a-story-s-agent-can-overwrite-a-work-item-file-whole-with-write-front-matter.md)). It records each session's running sub-agents in `.flai-cache/guard/<session_id>.json` from the `SubagentStart` and `SubagentStop` hooks and refuses the story agent's `wait_for_events` while one runs and no thread is open ([ADR-0092](../adrs/0092-a-story-s-agent-waits-for-a-sub-agent-by-launching-it-in-the-foreground-and.md)). It fails open: input it cannot read passes. A guard that cannot start is the hook's case, not the guard's: the hooks in `.claude/settings.json` refuse the call with `flai guard did not run (exit N)` when the guard command exits 126 or 127, not found or not executable, and pass every exit but 2 otherwise ([ADR-0235](../adrs/0235-the-guard-hook-refuses-a-call-when-flai-guard-cannot-start-exit-126-or-127-and.md)). In this repository a failed build of the tree never passes a call: when `go build` fails, `scripts/flai.sh guard` runs the existing `bin/flai`, older than the sources, else the installed `flai`, each with a warning, else exits 127 so the hooks refuse; every other command exits with the build's status. This repository's `.opencode/plugins/flai-guard.js` judges the exit as the hooks do: 2 refuses, 126 or 127 is a guard that did not run, and any other status passes (S-0666, [ADR-0280](../adrs/0280-scripts-flai-sh-guard-runs-an-older-bin-flai-or-else-the-installed-flai-when.md)).

Neutral already: the policy, which caller may call which flai tool or command, and the shell-line parsing of `git` and `flai` commands. Claude Code's: the hook events and their JSON, the `settings.json` that registers them, `CLAUDE_PROJECT_DIR`, the built-in tool names, the `mcp__<server>__<tool>` naming, `agent_id` as the sign of a sub-agent, and the `SubagentStart` and `SubagentStop` record. A harness with no hooks has no guard at all: the guard runs only because Claude Code calls it before each tool.

### Sub-agents and strategic agents

The template ships six agent definitions in `template/root/.claude/agents/`, copied to this repository's `.claude/agents/`, each a markdown file with Claude Code's sub-agent front matter, `name`, `description`, `tools`, and `model`, and the prompt as its body:

| Definition | Role | Tools | Model | Decided in |
|------------|------|-------|-------|------------|
| `explorer.md` | `explore`: read-only search for a story's agent | `Read`, `Grep`, `Glob`, and seven flai reads | `haiku` | [ADR-0059](../adrs/0059-a-story-s-agent-hands-search-test-runs-and-verification-to-an-explorer-and-a.md) |
| `verifier.md` | `verify`: reviews the diff against the criteria | The explorer's and `Bash` | `sonnet` | ADR-0059 |
| `planner.md` | `plan`: plans one epic or story | Reads, `Bash`, `Agent`, and the item and thread tools | `inherit` | [ADR-0075](../adrs/0075-the-planner-the-orchestrator-and-the-analyzer-prime-by-role-plan-orchestrate-or.md), [ADR-0082](../adrs/0082-flai-serve-starts-the-planner-for-an-epic-or-a-story-behind-the-plan-host.md) |
| `orchestrator.md` | `orchestrate`: keeps the work moving | Reads, `Bash`, `Agent`, and the orchestration tools | `inherit` | ADR-0075, [ADR-0087](../adrs/0087-flai-serve-runs-one-orchestrator-per-project-behind-the-orchestrate-host-action.md) |
| `analyzer.md` | `analyze`: writes one report under `design/analysis/` | Reads, `Edit`, `Write`, `Bash`, `Agent`, and the thread and issue tools | `inherit` | ADR-0075, [ADR-0099](../adrs/0099-the-analyzer-runs-behind-the-analyze-host-action-and-writes-one-report-under.md) |
| `curator.md` | `curate`: keeps the digest through `flai digest new`, `edit`, `absorb`, and `compact` | Reads, `Bash`, `Agent`, and the thread tools | `inherit` | ADR-0075, [ADR-0196](../adrs/0196-the-curator-runs-behind-the-curate-host-action-and-takes-in-what-the-archive.md), [ADR-0199](../adrs/0199-the-curator-runs-after-acceptances-coalesced-and-on-digest-schedule-marks.md) |

The `tools` list is an allowlist in Claude Code's vocabulary, built-in names and `mcp__flai__*` names, and the `model` is a Claude Code alias (`haiku`, `sonnet`) or `inherit`. The explorer and verifier run as Claude Code sub-agents inside the story's session, started by the Agent tool; `flai serve` passes their definitions as `--agents` with the story's role model laid over them (ADR-0065). The three strategic agents are sessions of their own that `flai serve` starts with `--agent planner`, `--agent orchestrator`, or `--agent analyzer`, so the definition is the source of their tools and instructions (`claudeCodeStrategic` in `flai/internal/harness/adapters.go`).

The `tools` line also tells the guard which sub-agents are read-only ([ADR-0141](../adrs/0141-flai-guard-refuses-a-read-only-sub-agent-a-shell-command-that-writes-a-file.md)). A sub-agent whose definition names neither `Edit` nor `Write`, as the explorer and verifier do, and Claude Code's built-in `Explore` and `Plan`, are refused a shell command that writes a file outside the temporary folder, and `flai components serve`, which writes under `.flai-cache` and may install a worktree's dependencies; every sub-agent may run `flai components list` ([ADR-0186](../adrs/0186-flai-guard-lets-every-agent-run-flai-components-list-and-a-story-s-task-sub.md)). A task sub-agent, `general-purpose`, and a definition the guard cannot read or with no `tools` line still write through the shell.

A sub-agent reaches the same folders outside the project as the session that started it: the session's `--add-dir` folders, which Claude Code's sub-agents inherit, and in a container the same mounts. Before S-0701 none was granted, so an explorer was refused every Read, Grep, and Glob outside the worktree ([I-0265](../issues/I-0265-a-story-s-sub-agents-write-and-monitor-are-refused-every-path-outside-its.md)). The operator names the folders per harness with `flai serve agent harness <name> --outside <dir>` (§ Permissions). The strategic agents share the start request, so they get the same folders. That sub-agents inherit `--add-dir` rests on one scratch `claude -p` of T-3059, recorded in S-0701's narrative ([ADR-0289](../adrs/0289-flai-serve-gives-a-story-s-agent-and-its-sub-agents-the-outside-folders-the.md)).

The conventions lean on the Agent tool directly. [delegation.md](../conventions/delegation.md) tells a story's agent to launch each task sub-agent in the foreground, "in Claude Code, the Agent tool's `run_in_background` set to false", to name the task's ID in the Agent tool's `description` so that usage is apportioned, and to "use a fork, which inherits your conversation, where the harness offers one". A sub-agent is told apart from its parent in the log by `parent_tool_use_id`, the ID of the `Agent` (or `Task`) `tool_use` that started it (ADR-0059).

Neutral already: the roles, what each may do, and their prompts, which are plain markdown. Claude Code's: the file format and location (`.claude/agents/`), the `tools` and `model` vocabularies, the Agent tool and its `description` and `run_in_background` fields, the fork, `--agents` and `--agent`, and `parent_tool_use_id` as the sign of a sub-agent's call.

### Usage and cost

Work items carry `usage`, tokens and cost per model, measured from the agents' logs ([ADR-0051](../adrs/0051-work-items-record-the-tokens-and-cost-their-agents-spent-measured-from-the.md)). The reader is `flai/internal/usage/log.go`, and everything it reads is Claude Code's stream-json:

| Event | Fields read | Used for |
|-------|-------------|----------|
| `system` with `subtype: init` | `session_id` | A run's start |
| `assistant` | `message.id`, `message.model`, `message.usage` (`input_tokens`, `output_tokens`, `cache_read_input_tokens`, `cache_creation_input_tokens`), `message.content[].type`, `name`, `id`, `input.description`, `input.prompt`, and `parent_tool_use_id` | Each call to a model, which sub-agent made it, which turn it belongs to |
| `user` | `message.content[]` `tool_result` with `tool_use_id`, `is_error`, and `task_description` | Pairing a tool call with its result; empty wakes |
| `result` | `total_cost_usd`, `usage`, `modelUsage` keyed by model with `inputTokens`, `outputTokens`, `cacheReadInputTokens`, `cacheCreationInputTokens`, `costUSD` | A session's reported totals |

A session's newest `result` is its total. Calls after it, a run still going or one that died, are counted from their `assistant` events and priced at the model's blended rate, `Rates`, reported cost over reported tokens across the logs flai keeps, and marked estimated. flai has no price table of its own: with no `result` for a model ever, an estimate's cost stays at nothing. `flai/internal/metrics/` (`usage.go`, `spend.go`, `strategic.go`) sums the items' `usage` into cost per item, per agent hour, and spend over time, and names no model and no price.

A task is given each session's totals in the share of its calls' input and cache tokens that are its own: the calls of the sub-agents started for it, matched by the story's task ID in the `Agent` call's `description` or prompt, and an even share of the story agent's other calls while it was in progress ([ADR-0071](../adrs/0071-a-task-s-usage-is-the-calls-of-the-sub-agents-started-for-it-and-an-even-share.md)). An empty wake is a `tool_use` named `mcp__flai__wait_for_events` without `parent_tool_use_id` whose `tool_result` says `timed_out` with no events ([ADR-0105](../adrs/0105-a-story-s-empty-wakes-the-wait-for-events-calls-of-its-agents-that-timed-out.md)). A turn is one `assistant` message without `parent_tool_use_id` that calls a tool, gathered across Claude Code's repeats of its message ID, and classed in `flai/internal/usage/turns.go` as `test_runs`, `hand_edits`, `empty_wakes`, `ceremony`, or `work` by the tool names and shell commands it carries ([ADR-0116](../adrs/0116-when-flai-measures-a-story-s-usage-from-its-logs-it-classifies-each-turn-of-the.md)).

Neutral already: the `usage` schema on items (`models`, `input`, `output`, `cache_read`, `cache_write`, `cost`, `seconds`, `estimated`, `empty_wakes`, `turns`), the summing up the hierarchy, the metrics on top, and the five turn classes as ideas. Claude Code's: every field name above, `result` as the only source of a reported cost, `modelUsage` and `costUSD`, `parent_tool_use_id` for attribution, the repeated-message quirk, and the `Agent`/`Task` tool names the task apportionment matches on.

### Model names and files the harness reads

| Where | What names Claude |
|-------|-------------------|
| `system-flow.yaml` | This project's default agent is `claude-code` with `model: claude-opus-5-5`. A project made from the template gets `harness: claude-code` from it, and one with none starts on flai's built-in `claude-code` ([ADR-0261](../adrs/0261-a-story-or-strategic-agent-that-names-no-harness-falls-back-after-the-project-s.md)). |
| `flai/internal/manifest/agent.go` | Validates a model only by pattern. Validates a harness against the ones flai can start and `none` ([I-0440](../issues/I-0440-the-dashboard-saves-an-agent-harness-flai-cannot-start-such-as-analysis-agent.md)). Its examples and error text say `claude-code`, `claude-opus-5-5`, `verify=sonnet`. |
| `flai/cmd/agent.go`, `flai/cmd/manifest.go`, `flai/internal/manifest/settings.go`, `flai/internal/hostapi/settings.go` | Help text and refusals use `claude-code`, `claude-opus-5-5`, `claude-sonnet-5`, `effort=high` as examples. The dashboard's `settings.default_agent` and `settings.manifest` accept `harness`, `model`, `config`, `roles`, refuse a harness flai cannot start, naming the ones it can, and refuse `command` as a harness to set in `settings.harness`. Nothing restricts the model. |
| `flaiover/src/lib/components/AgentFields.svelte` | Placeholders `claude-code` and `claude-opus-5-5` when the project has no default. |
| `flaiover/src/lib/viz/palette.ts` | `MODEL_SLOT` and the mark shapes key on `opus`, `sonnet`, `haiku`, `fable` to colour usage charts by model family. |
| `flai/internal/serve/claudecheck.go` | `claudeCheckModel = "haiku"`, the cheapest model for the permission check. |
| `template/root/.claude/agents/*.md` | `model: haiku`, `model: sonnet`, `model: inherit`. |
| `template/root/design/conventions/git.md` and `flai/cmd/issue.go` | The commit trailer `Co-Authored-By: Claude ... <noreply@anthropic.com>`. |
| `docs/users/flai.md`, `docs/users/flai-reference.md`, `docs/operators/settings.md` | Examples: `claude-opus-5-5`, `claude-sonnet-5`, `claude-haiku-4-5`, `haiku`. |

The files a session reads are Claude Code's. `CLAUDE.md` at the root is the map every session loads; the harness prompt says `Follow CLAUDE.md, or AGENTS.md where there is no CLAUDE.md` (`flai/internal/harness/harness.go`), and `flai upgrade` merges the template's `CLAUDE.md` as a marker file (`flai/cmd/upgrade.go`). [agent-context.md](agent-context.md) surveys the equivalents, a root `AGENTS.md`, Copilot's and Cursor's rules, and keeps flai's answer in `flai prime`, which is neutral. `.mcp.json` names the `flai` server as `flai mcp` for the operator's own session; a session `flai serve` starts ignores it under `--strict-mcp-config`. The `.claude/` folder holds `settings.json` (the hooks) and `agents/`; both are protected paths, written only through `permission_prompt`.

### Summary

| Concern | Neutral already | Claude Code's |
|---------|-----------------|---------------|
| Starting and resuming | `Adapter`, `Request`, `Host`, `Start`; the manifest's agent and roles; per-harness program and arguments; the MCP server; the `command` adapter's environment | Every flag of `claude -p`; `effort`, `max_budget_usd`, `fallback_model`; `--agents`; UUID sessions and `--resume`; the stream-json reader |
| Permissions | The decision, the owners, the thread, the protected list as policy | `--permission-prompt-tool`; `behavior`/`updatedInput`/`message`; Claude Code's protected paths; the four-minute bound; the `claude --version` check |
| The guard | The policy per caller; the `git` and `flai` command parsing | `PreToolUse`, `SubagentStart`, `SubagentStop`; `settings.json`; the hook JSON; built-in tool names; `mcp__flai__*`; `agent_id` |
| Sub-agents and strategic agents | The roles and their prompts | `.claude/agents/` front matter; `tools` and `model` vocabularies; the Agent tool, `description`, `run_in_background`, the fork; `--agent`; `parent_tool_use_id` |
| Usage and cost | The `usage` schema, the hierarchy sums, the metrics, the turn classes | Every stream-json field; `result`, `modelUsage`, `costUSD`; the repeated-message quirk; `Agent`/`Task` names |
| Model names and files | The model pattern; `flai prime`; `.mcp.json` as MCP | Example and placeholder names; `haiku` for the check; chart colours by family; `CLAUDE.md`; `.claude/`; the commit trailer |

## LiteLLM and OpenRouter

What each gateway offers and which harnesses can run a story's agent over it, from the vendors' and harnesses' public documentation read on 2026-10-08. Every claim links its page. A claim the documentation does not settle is marked **to check**.

### LiteLLM

LiteLLM is two things: a Python SDK and a self-hosted proxy, which its documentation calls the AI gateway ([docs.litellm.ai](https://docs.litellm.ai/docs/)). Both are open source; the proxy runs from Docker or `litellm --config config.yaml`.

| Concern | SDK | Proxy (AI gateway) |
|---------|-----|--------------------|
| Hosting | A library in the caller's Python process | Self-hosted; an enterprise tier adds features, the gateway itself is free ([simple_proxy](https://docs.litellm.ai/docs/simple_proxy)) |
| APIs served | `completion()` and `responses()` in Python, OpenAI message shape in and out | OpenAI `/chat/completions`; OpenAI Responses API at `/v1/responses`, bridged to `/chat/completions` for providers without a native one, with `previous_response_id` for multi-turn ([response_api](https://docs.litellm.ai/docs/response_api)); an Anthropic-compatible `/v1/messages` that reaches every provider LiteLLM supports, `openai`, `anthropic`, `bedrock`, `vertex_ai`, `gemini`, `azure` and so on ([anthropic_unified](https://docs.litellm.ai/docs/anthropic_unified)); a pass-through `/anthropic/v1/messages` forwarded to Anthropic untranslated, Anthropic models only ([anthropic pass-through](https://docs.litellm.ai/docs/pass_through/anthropic_completion)) |
| Streaming | `stream=True` | `"stream": true` on every endpoint above, server-sent events; a WebSocket mode for the Responses API |
| Model names | `<provider>/<model>`: `anthropic/claude-sonnet-5`, `openai/gpt-5.6-terra`, `bedrock/us.anthropic.claude-sonnet-5`, `openrouter/anthropic/claude-sonnet-4` ([openrouter provider](https://docs.litellm.ai/docs/providers/openrouter)) | The names in `config.yaml`'s `model_list`: a `model_name` the caller sends, mapped to one or more `litellm_params.model` deployments in the SDK's form; `aliases` on a key map one name to another ([virtual_keys](https://docs.litellm.ai/docs/proxy/virtual_keys)) |
| Routing and fallbacks | `Router` with retries and fallbacks across deployments | `router_settings`: `fallbacks: [{"model-a": ["model-b"]}]`, `context_window_fallbacks`, `content_policy_fallbacks`, `num_retries`, `allowed_fails`, `cooldown_time`; load balancing across deployments of one `model_name`; `disable_fallbacks` per request or key ([reliability](https://docs.litellm.ai/docs/proxy/reliability)) |
| Tool calls | OpenAI `tools` and `tool_choice` translated to each provider | Passed through on every endpoint; on `/v1/messages` Anthropic's `tools` and `stop_reason: tool_use` ([anthropic_unified](https://docs.litellm.ai/docs/anthropic_unified)) |
| MCP | None | An MCP gateway: servers registered in `config.yaml` or the UI over streamable HTTP, SSE, or `transport: stdio` with `command` and `args`; clients reach them at `/mcp/` with `x-litellm-api-key` and per-server `x-mcp-<alias>-<header>` headers; with `require_approval: never` the proxy calls MCP tools itself inside a `/chat/completions` request ([mcp](https://docs.litellm.ai/docs/mcp)) |
| Authentication | Provider keys in the process environment, `ANTHROPIC_API_KEY`, `OPENAI_API_KEY`, `OPENROUTER_API_KEY` | A master key, `LITELLM_MASTER_KEY` or `general_settings.master_key`, `sk-` prefixed; virtual keys from `POST /key/generate` with `models`, `max_budget`, `tpm_limit`, `rpm_limit`, `budget_duration`; provider keys stay in `config.yaml` as `litellm_params.api_key` or `os.environ/ANTHROPIC_API_KEY`; the caller sends its virtual key as `Authorization: Bearer` or `x-api-key` ([virtual_keys](https://docs.litellm.ai/docs/proxy/virtual_keys)) |
| Usage and cost | `usage` in the response; `completion_cost()` prices it from LiteLLM's model cost map | `usage` in the body; headers `x-litellm-response-cost`, `x-litellm-key-spend`, `x-litellm-call-id`, `x-litellm-model-id`, `x-litellm-attempted-fallbacks` ([response_headers](https://docs.litellm.ai/docs/proxy/response_headers)); every call written to `LiteLLM_SpendLogs` with key, user, team, model, tokens, and spend, read at `/spend/logs`, `/spend/logs/v2` (filters `api_key`, `user_id`, `model`), `/key/info`, `/user/daily/activity`; custom prices per deployment in `model_info` ([cost_tracking](https://docs.litellm.ai/docs/proxy/cost_tracking)) |

LiteLLM documents Claude Code against the proxy: `ANTHROPIC_BASE_URL` at the proxy root for the unified `/v1/messages`, or at `<proxy>/anthropic` for the pass-through, and `ANTHROPIC_AUTH_TOKEN` a master or virtual key, which bounds the models Claude Code may name; Bedrock upstreams want `CLAUDE_CODE_DISABLE_EXPERIMENTAL_BETAS=1`, and non-Anthropic base URLs fill the context with MCP tools unless `ENABLE_TOOL_SEARCH=true` ([claude_responses_api](https://docs.litellm.ai/docs/tutorials/claude_responses_api)).

### OpenRouter

OpenRouter is a hosted service at `https://openrouter.ai/api/v1`; nothing runs on the operator's host ([quickstart](https://openrouter.ai/docs/quickstart)).

| Concern | OpenRouter |
|---------|------------|
| Hosting | Hosted only. Credits are bought up front; a 5.5% fee on credit purchases, and the provider's per-token rate ([Claude Code tutorial](https://openrouter.ai/blog/tutorials/claude-code-openrouter/)) |
| APIs served | OpenAI `/api/v1/chat/completions` and `/api/v1/completions`; an OpenAI-shaped Responses API at `/api/v1/responses` ([create a response](https://www.openrouter.ai/docs/api/api-reference/responses/create-a-response)); an Anthropic Messages endpoint at `/api/v1/messages` that takes any model on OpenRouter, with `models` and `fallbacks` arrays ([create a message](https://openrouter.ai/docs/api/api-reference/anthropic-messages/create-a-message)); `/api/v1/models`, `/api/v1/generation`, `/api/v1/key` |
| Streaming | `"stream": true` on each; server-sent events ending in `[DONE]`; usage in the final chunk ([usage accounting](https://openrouter.ai/docs/use-cases/usage-accounting)) |
| Model names | `<author>/<model>`: `anthropic/claude-sonnet-4`, `openai/gpt-5`; `~anthropic/claude-sonnet-latest` with a tilde is an alias that follows the family's newest version; suffixes `:nitro` (throughput) and `:floor` (price) ([provider routing](https://openrouter.ai/docs/features/provider-routing)) |
| Routing and fallbacks | A `provider` object per request: `order`, `allow_fallbacks` (default true), `only`, `ignore`, `sort` (`price`, `throughput`, `latency`), `require_parameters`, `data_collection`, `zdr`, `quantizations`; a `models` array for model fallbacks; BYOK endpoints are tried first ([provider routing](https://openrouter.ai/docs/features/provider-routing)) |
| Tool calls | OpenAI `tools` and `tool_choice`, passed to the provider; Anthropic `tools` on `/api/v1/messages` |
| MCP | None server-side. OpenRouter is a model API; the client connects to MCP servers and converts their tool definitions to OpenAI tools, by hand or with the `@openrouter/mcp` package ([MCP servers](https://openrouter.ai/docs/guides/coding-agents/mcp-servers)). A separate OpenRouter MCP server exposes OpenRouter's own data, models, prices, credits, to an editor ([mcp-server](https://openrouter.ai/docs/mcp-server)) |
| Authentication | `Authorization: Bearer <OPENROUTER_API_KEY>`; keys made at `openrouter.ai/keys` with a name and a credit limit ([authentication](https://openrouter.ai/docs/api-reference/authentication)). Provider keys, when the operator brings their own, live in OpenRouter's workspace integrations settings, not on the host; BYOK requests cost 5% of OpenRouter's list price for the same call, after a monthly allowance ([BYOK](https://openrouter.ai/docs/use-cases/byok)) |
| Usage and cost | Every response carries `usage` with `prompt_tokens`, `completion_tokens`, `total_tokens`, `cost` (credits charged), `cost_details.upstream_inference_cost` (BYOK only), `prompt_tokens_details.cached_tokens` and `cache_write_tokens`, `completion_tokens_details.reasoning_tokens`; the `usage: {include: true}` opt-in is deprecated because usage is now always included. `GET /api/v1/generation?id=<id>` returns the same after the fact. On `/api/v1/messages`, Anthropic's `input_tokens`, `output_tokens`, `cache_creation_input_tokens`, `cache_read_input_tokens` plus OpenRouter's `cost` and `cost_details` ([usage accounting](https://openrouter.ai/docs/use-cases/usage-accounting), [create a message](https://openrouter.ai/docs/api/api-reference/anthropic-messages/create-a-message)). `GET /api/v1/key` returns the key's `limit`, `limit_remaining`, `usage`, `usage_daily`, `usage_weekly`, `usage_monthly` ([limits](https://openrouter.ai/docs/api-reference/limits)) |

OpenRouter documents Claude Code and the Agent SDK against its Anthropic endpoint: `ANTHROPIC_BASE_URL="https://openrouter.ai/api"`, `ANTHROPIC_AUTH_TOKEN` the OpenRouter key, `ANTHROPIC_API_KEY=""` set empty rather than unset so Claude Code does not fall back to Anthropic, and `ANTHROPIC_DEFAULT_OPUS_MODEL`, `ANTHROPIC_DEFAULT_SONNET_MODEL`, `ANTHROPIC_DEFAULT_HAIKU_MODEL`, `CLAUDE_CODE_SUBAGENT_MODEL` naming OpenRouter slugs such as `~anthropic/claude-opus-latest`. It says the integration "is only guaranteed to work with the Anthropic first-party provider"; non-Anthropic models are not supported through Claude Code ([Claude Code tutorial](https://openrouter.ai/blog/tutorials/claude-code-openrouter/), [Anthropic Agent SDK](https://openrouter.ai/docs/guides/community/anthropic-agent-sdk)).

### Claude Code over a gateway

Claude Code speaks the Anthropic Messages format to whatever `ANTHROPIC_BASE_URL` names, calling `/v1/messages?beta=true` and, optionally, `/v1/messages/count_tokens`; it also accepts a gateway in Bedrock's format (`ANTHROPIC_BEDROCK_BASE_URL`, `CLAUDE_CODE_USE_BEDROCK=1`, `CLAUDE_CODE_SKIP_BEDROCK_AUTH=1`), Vertex's (`ANTHROPIC_VERTEX_BASE_URL`, `CLAUDE_CODE_USE_VERTEX=1`, `CLAUDE_CODE_SKIP_VERTEX_AUTH=1`), and Foundry's (`ANTHROPIC_FOUNDRY_BASE_URL`, `ANTHROPIC_FOUNDRY_API_KEY`) ([gateway compatibility guide](https://code.claude.com/docs/en/llm-gateway-protocol), [connect to a gateway](https://code.claude.com/docs/en/llm-gateway-connect)). The credential goes in `ANTHROPIC_AUTH_TOKEN` (`Authorization: Bearer`), `ANTHROPIC_API_KEY` (`x-api-key`), or an `apiKeyHelper` command in settings (both headers, cached five minutes). A gateway must forward `anthropic-beta` and `anthropic-version` unchanged and the streaming events as they come; it may consume `x-claude-code-session-id`, `x-claude-code-agent-id`, and `x-claude-code-parent-agent-id`, which attribute a request to a session and a sub-agent. Anthropic "doesn't support routing Claude Code to non-Claude models through any gateway" ([other LLM gateways](https://code.claude.com/docs/en/llm-gateway)). Gateway model discovery, `CLAUDE_CODE_ENABLE_GATEWAY_MODEL_DISCOVERY=1`, reads `/v1/models` and keeps only IDs containing `claude` or `anthropic`.

| Concern | Claude Code |
|---------|-------------|
| Headless, resume | `claude -p "<prompt>"`, `--session-id`, `--resume <id>`, `--continue`; `--bare` skips hooks, `.mcp.json`, agents, and `CLAUDE.md`, loading only what flags name ([run programmatically](https://code.claude.com/docs/en/headless)) |
| MCP | `--mcp-config <file-or-json>` with stdio servers, `--strict-mcp-config`; `system/init` reports `mcp_servers` and `mcp_server_errors` |
| Sub-agents, own model | `.claude/agents/*.md` or `--agents <json>`; `model` is `haiku`, `sonnet`, `opus`, `fable`, a full ID, or `inherit`; `CLAUDE_CODE_SUBAGENT_MODEL` sets the default ([subagents](https://code.claude.com/docs/en/sub-agents)) |
| Tool-refusal hook | `PreToolUse` in `settings.json`: exit 2, or JSON `hookSpecificOutput.permissionDecision: deny`; input has `session_id`, `tool_name`, `tool_input`, `agent_id`; `SubagentStart` and `SubagentStop` ([hooks](https://code.claude.com/docs/en/hooks)) |
| Permission handler | `--permission-prompt-tool mcp__<server>__<tool>`, `--permission-mode`, `--allowedTools`, `--permission-prompts none` for unattended runs; `permissionDecision: ask` from a hook escalates |
| Usage stream | `--output-format stream-json --verbose`: `assistant` events with `message.usage`, `parent_tool_use_id`; `result` with `total_cost_usd` and `modelUsage`; "client-side estimates" that can differ from the bill ([run programmatically](https://code.claude.com/docs/en/headless)) |
| Instruction files | `CLAUDE.md` at the root and in `~/.claude/`; agents in `.claude/agents/` |

What changes over a gateway: the model names in `--model`, the role models, and `--fallback-model` must be names the gateway serves, and `haiku`, `sonnet`, `opus` resolve only through the `ANTHROPIC_DEFAULT_*_MODEL` variables; `total_cost_usd` is Claude Code's own estimate, not what LiteLLM or OpenRouter charged (through OpenRouter it ran 3.2 to 4 times the charge, § Checked against OpenRouter); and the models stay Claude.

### OpenAI Codex CLI

Codex talks to any OpenAI-shaped endpoint through `[model_providers.<id>]` in `~/.codex/config.toml` or `.codex/config.toml`: `base_url`, `env_key` naming the environment variable that holds the key, `wire_api = "chat"` or `"responses"`, `http_headers`, `env_http_headers`, `request_max_retries`; the session picks it with `model_provider` and `model` ([config](https://learn.chatgpt.com/docs/config-file/config-advanced)). LiteLLM's `/v1/responses` or `/chat/completions` and OpenRouter's `/api/v1/responses` or `/api/v1/chat/completions` both fit; which `wire_api` each gateway serves well is **to check**. Codex has no Anthropic-format client.

| Concern | Codex |
|---------|-------|
| Headless, resume | `codex exec "<prompt>"` or stdin; `codex exec resume <SESSION_ID>` or `--last`; `--sandbox read-only`, `workspace-write`, `danger-full-access`; `-c key=value` overrides; `--output-last-message`, `--output-schema`; a required MCP server that fails to start ends the run ([non-interactive mode](https://learn.chatgpt.com/docs/non-interactive-mode)) |
| MCP | `[mcp_servers.<name>]` with `command`, `args`, `env` (stdio) or `url`, `bearer_token_env_var`; `enabled`, `startup_timeout_sec`, `tool_timeout_sec`, `enabled_tools`, `disabled_tools`, `default_tools_approval_mode`; `codex mcp add <name> -- <command>` ([MCP](https://learn.chatgpt.com/docs/extend/mcp?surface=cli)) |
| Sub-agents, own model | On by default; built-in `default`, `worker`, `explorer`; custom agents as TOML in `.codex/agents/` or `~/.codex/agents/` with `name`, `description`, `developer_instructions`, and optional `model`, `model_reasoning_effort`, `sandbox_mode`, `mcp_servers`; `agents.default_subagent_model`, `agents.max_concurrent_threads_per_session` ([subagents](https://learn.chatgpt.com/docs/agent-configuration/subagents)) |
| Tool-refusal hook | `PreToolUse` in `hooks.json` (`~/.codex/`, `.codex/`) or `[hooks]` in `config.toml`; covers Bash, `apply_patch` edits, and MCP tools; denies by exit 2 or `"permissionDecision": "deny"`, with `allow` and `ask`; input `session_id`, `tool_name`, `tool_input`, `cwd`; also `SubagentStart`, `SubagentStop`. Non-managed hooks need trust via `/hooks` or `--dangerously-bypass-hook-trust` ([hooks](https://learn.chatgpt.com/docs/hooks)) |
| Permission handler | `approval_policy`: `never`, `on-request`, `untrusted`, `on-failure`, or a `granular` table; headless, approvals follow the sandbox and policy, with no documented hook into an external approver. `ask` from a `PreToolUse` hook in `codex exec` is **to check** |
| Usage stream | `--json`: JSONL with `thread.started`, `turn.started`, `item.started`, `item.completed`, `turn.completed` carrying `usage` with `input_tokens`, `output_tokens`, `cached_input_tokens`, `turn.failed`, `error`. Tokens, no cost, no per-model split |
| Instruction files | `AGENTS.md` from the repository root down, `AGENTS.override.md`, `~/.codex/AGENTS.md`; `project_doc_fallback_filenames` can add `CLAUDE.md`; 32 KiB cap `project_doc_max_bytes` ([AGENTS.md](https://learn.chatgpt.com/docs/agent-configuration/agents-md)) |

### OpenCode

OpenCode reaches a gateway through `provider.<id>` in `opencode.json`: `npm: "@ai-sdk/openai-compatible"` for `/v1/chat/completions`, `npm: "@ai-sdk/openai"` for `/v1/responses`, `options.baseURL`, `options.apiKey` with `{env:VAR}`, `options.headers`, and a `models` map; OpenRouter is a first-class provider with per-model `provider.order` and `allow_fallbacks` options; models are named `provider/model` ([providers](https://opencode.ai/docs/providers/), [config](https://opencode.ai/docs/config/)). An Anthropic-compatible provider entry exists through the `@ai-sdk/anthropic` package; whether it accepts a custom `baseURL` toward LiteLLM's `/v1/messages` is **to check**.

| Concern | OpenCode |
|---------|----------|
| Headless, resume | `opencode run "<prompt>"`, `--session <id>`, `--continue`, `--fork`, `--agent`, `--model provider/model`, `--format json`, `--auto`; `--attach` to a running server avoids MCP startup on each call ([CLI](https://opencode.ai/docs/cli/)) |
| MCP | `mcp.<name>` with `type: "local"`, `command: [...]`, `environment`, `cwd`, `timeout`, or `type: "remote"` with `url`, `headers`, `oauth` ([MCP servers](https://opencode.ai/docs/mcp-servers/)) |
| Sub-agents, own model | `agent.<name>` in `opencode.json` or markdown in `.opencode/agents/` and `~/.config/opencode/agents/`; `mode: subagent`, `model`, `prompt`, `tools`, `permission`, `steps`; a subagent without `model` inherits the caller's; the Task tool gated by `permission.task` ([agents](https://opencode.ai/docs/agents/)) |
| Tool-refusal hook | A plugin in `.opencode/plugins/` or `~/.config/opencode/plugins/`: `tool.execute.before` throws to block the call; `permission.asked` and `permission.replied` are events ([plugins](https://opencode.ai/docs/plugins/)). A sub-agent's call is told by its `sessionID`: the Task tool runs it in a child session whose `parentID` is the caller's (§ Read from the source at v1.19.5) |
| Permission handler | `permission` map: `allow`, `ask`, `deny` per tool, with glob rules per command or path, and per agent ([permissions](https://opencode.ai/docs/permissions/)). Headless `opencode run` answers every `ask` itself, `reject`, or `once` under `--auto`; only a client of `opencode serve` can answer from outside, through `POST /permission/{requestID}/reply`, with no time bound (§ Read from the source at v1.19.5) |
| Usage stream | `--format json`: JSONL with `step_start`, `text`, `tool_use`, `step_finish`, `error`, and `reasoning` under `--thinking`; `step_finish` carries tokens (input, output, reasoning, cache read and write) and `cost` priced from OpenCode's own model table, no model, and only the root session's steps (§ Read from the source at v1.19.5) |
| Instruction files | `AGENTS.md` up the tree and `~/.config/opencode/AGENTS.md`; falls back to `CLAUDE.md` and `~/.claude/CLAUDE.md`, off under `OPENCODE_DISABLE_CLAUDE_CODE`; `instructions` in `opencode.json` adds paths, globs, or URLs ([rules](https://opencode.ai/docs/rules/)) |

Built since S-0406: the `opencode` adapter runs a story's agent with `opencode run`, resumes it, and gives OpenCode its configuration through the environment ([ADR-0260](../adrs/0260-the-opencode-adapter-gives-a-story-s-opencode-its-configuration-through-the.md), [flai-cli.md](flai-cli.md#the-opencode-harness-s-0406)).

Built since S-0407: the guard. The template's plugin `.opencode/plugins/flai-guard.js` runs `flai guard --harness opencode` on `tool.execute.before` and throws the guard's reason when it refuses. It sends each call with its session's `id`, `parentID`, and `agent`, which it reads with the plugin's `client.session.get`, and the guard's `opencode` reader marks a call from a session with a parent as a sub-agent's. Finding 1 below holds on the real 1.19.5: `TestFlaiGuardPluginOnOpenCode` runs `opencode run` against a scripted provider, and the built-in `general` sub-agent's `flai move` is refused while the agent's own goes through. The child session carries both `parentID` and `agent`, and `client.session.get({path: {id}})` answers it. So the adapter states `Guard: true`, and a story on `opencode` may name roles; one is refused only in a project without the plugin. Asking the owner before a protected write is not built (S-0408).

#### Read from the source at v1.19.5 (S-0406)

OpenCode's repository moved from `sst/opencode` to [`anomalyco/opencode`](https://github.com/anomalyco/opencode/tree/v1.19.5); GitHub redirects the old name. It is MIT-licensed. The pinned release is `v1.19.5`, tagged 2026-10-28 at commit `810c0eb`, the newest tagged release on 2026-11-07. Everything in this subsection was read from the source and documentation at that tag on 2026-11-07, not run against a binary. The documentation's pages are in the repository at `packages/web/src/content/docs/` and are served at opencode.ai/docs. Where the documentation and the source differ, this records the source and names the difference. Links go to files at the tag.

The four findings S-0406 settles:

1. **A plugin can tell a sub-agent's call, by `sessionID`.** `tool.execute.before` gets `{tool, sessionID, callID}` and `{args}`, with no agent or parent field ([plugin/src/index.ts](https://github.com/anomalyco/opencode/blob/v1.19.5/packages/plugin/src/index.ts), [session/tools.ts](https://github.com/anomalyco/opencode/blob/v1.19.5/packages/opencode/src/session/tools.ts)). The Task tool, `task`, runs a sub-agent in a new session created with `parentID` set to the caller's session and `agent` set to the sub-agent's name ([tool/task.ts](https://github.com/anomalyco/opencode/blob/v1.19.5/packages/opencode/src/tool/task.ts)). So any call whose `sessionID` is not the story's root session is a sub-agent's. The plugin learns it by looking the session up (`GET /session/{id}`, whose `Session` carries `parentID` and `agent`, [schema/src/v1/session.ts](https://github.com/anomalyco/opencode/blob/v1.19.5/packages/schema/src/v1/session.ts)), or by recording `session.created` events whose `info.parentID` is set. The `task` call itself arrives first, in the parent's session, with `args` `subagent_type`, `description`, `prompt`, and optional `task_id` and `background`. Sub-agents do not nest unless `subagent_depth` is raised from its default of 1. Read, not run.
2. **An `ask` in `opencode run` cannot be answered from outside.** The run's own event loop answers every `permission.asked` for its session and the sub-agent sessions it saw created: `reject` at once, printing `permission requested: <permission> (<patterns>); auto-rejecting`, or `once` under `--auto` ([cli/cmd/run.ts](https://github.com/anomalyco/opencode/blob/v1.19.5/packages/opencode/src/cli/cmd/run.ts)). Its server runs in-process, reached through a `fetch` function with no listening port, so no other process reaches its API. The plugin hook `permission.ask` is declared in [plugin/src/index.ts](https://github.com/anomalyco/opencode/blob/v1.19.5/packages/plugin/src/index.ts), but nothing in `packages/opencode/src` triggers it at this tag. A plugin's `event` hook does receive `permission.asked`, called without being awaited ([plugin/index.ts](https://github.com/anomalyco/opencode/blob/v1.19.5/packages/opencode/src/plugin/index.ts)), and the plugin's client could reply, but the run's reply follows at once, so a plugin that waits for a person loses the race. From outside, a client of `opencode serve` that drives the session itself answers with `POST /permission/{requestID}/reply` and `{"reply": "once" | "always" | "reject", "message"?: "..."}`, or the older `POST /session/{id}/permissions/{permissionID}` with `{"response", "remember"?}`; `GET /permission` lists the pending asks ([groups/permission.ts](https://github.com/anomalyco/opencode/blob/v1.19.5/packages/opencode/src/server/routes/instance/httpapi/groups/permission.ts), [server.mdx](https://github.com/anomalyco/opencode/blob/v1.19.5/packages/web/src/content/docs/server.mdx)). `opencode run --attach` is not such a client: it runs the same loop and rejects too. The server holds an ask with no time bound: it waits until a reply comes or the instance is disposed. A `reject` also rejects the session's other pending asks, and a `message` with it goes back to the model as the user's correction ([permission/index.ts](https://github.com/anomalyco/opencode/blob/v1.19.5/packages/opencode/src/permission/index.ts)). Under `opencode run`, the place flai can hold a call and ask is the plugin's `tool.execute.before`, which OpenCode awaits; no timeout around it was found at this tag, and a throw refuses the call. Read, not run.
3. **`step_finish` carries tokens and OpenCode's own cost, with no model and no gateway ID.** Its `part` has `id`, `sessionID`, `messageID`, `type: "step-finish"`, `reason`, `snapshot`, `cost`, and `tokens` with `total` (optional, the provider's), `input`, `output`, `reasoning`, and `cache.read` and `cache.write` ([schema/src/v1/session.ts](https://github.com/anomalyco/opencode/blob/v1.19.5/packages/schema/src/v1/session.ts)). `input` excludes the cache tokens and `output` excludes reasoning. `cost` is OpenCode's sum of each kind times the model's price in its catalogue or the config's `cost`, reasoning at the output rate, so it is 0 for a model with no price ([session/session.ts](https://github.com/anomalyco/opencode/blob/v1.19.5/packages/opencode/src/session/session.ts), [session/processor.ts](https://github.com/anomalyco/opencode/blob/v1.19.5/packages/opencode/src/session/processor.ts)). The model is on the assistant message (`providerID`, `modelID`), which `--format json` does not print. No provider response or generation ID is kept. The join a gateway can make is the session: every model request to a provider other than OpenCode's own carries `x-opencode-session-id`, `x-session-affinity`, and `X-Session-Id` set to the `sessionID`, and a sub-agent's request adds `x-opencode-parent-session-id` and `x-parent-session-id` ([session/llm/request.ts](https://github.com/anomalyco/opencode/blob/v1.19.5/packages/opencode/src/session/llm/request.ts)). The plugin hook `chat.headers` can add headers to each request. The stream holds the root session's steps only (§ The `--format json` events). Read, not run.
4. **One `opencode run` per story, not `--attach`.** `opencode serve` serves every directory from one process, one instance per directory, picked by the `x-opencode-directory` header or `--dir` ([cli/cmd/serve.ts](https://github.com/anomalyco/opencode/blob/v1.19.5/packages/opencode/src/cli/cmd/serve.ts)). Its environment is shared: `OPENCODE_CONFIG_CONTENT`, `OPENCODE_PERMISSION`, and `OPENCODE_CONFIG` are read from the server's environment, and each MCP server and shell inherits the server's environment ([mcp/index.ts](https://github.com/anomalyco/opencode/blob/v1.19.5/packages/opencode/src/mcp/index.ts)). So flai's per-story `FLAI_AGENT`, `FLAI_SESSION`, `FLAI_STORY`, `FLAI_ROLE`, and MCP arguments cannot be given per run; they would need a file in each worktree. `--attach` gains nothing for permissions, since its loop rejects every ask as a local run does. Under `--attach` the run does not wait for its event loop after the prompt returns and does not set exit 1 on a `session.error` ([cli/cmd/run.ts](https://github.com/anomalyco/opencode/blob/v1.19.5/packages/opencode/src/cli/cmd/run.ts)). One server is one process to fail for every story. What `--attach` saves is each run's start: the config load, the plugin install, and the MCP connections. flai starts one long run per story, so it pays that once per start. Read, not run.

#### `opencode run` at v1.19.5

From [cli/cmd/run.ts](https://github.com/anomalyco/opencode/blob/v1.19.5/packages/opencode/src/cli/cmd/run.ts) and [cli.mdx](https://github.com/anomalyco/opencode/blob/v1.19.5/packages/web/src/content/docs/cli.mdx):

| Flag or variable | At v1.19.5 |
|------------------|------------|
| Prompt | Positional, `run [message..]`: the words are joined with spaces, and a word holding a space is quoted. Piped standard input is appended after a newline. No message and no `--command` exits 1 |
| `--model`, `-m` | `provider/model`, split at the first `/`, so the model ID may hold more `/` |
| `--agent` | A primary agent; an unknown name or a subagent falls back to the default agent with a warning |
| `--format` | `default` or `json` |
| `--session`, `-s` | An existing session ID; one not found exits 1. OpenCode makes every session ID (`ses_` and 26 characters); no flag names a new one's, so flai reads it from the first event's `sessionID` |
| `--continue`, `-c`, `--fork` | `--continue` takes the most recently updated session without a parent; `--fork` copies the session first and needs `--continue` or `--session` |
| `--auto` | Replies `once` to every `ask`; a `deny` rule still refuses. Hidden aliases `--yolo` and `--dangerously-skip-permissions` |
| `--variant` | Provider-specific reasoning effort, such as `high` |
| `--thinking` | Prints `reasoning` events |
| `--dir` | The directory to run in, or the server's path under `--attach` |
| `--attach`, `--password`/`-p`, `--username`/`-u` | A running server's URL; basic auth from `OPENCODE_SERVER_PASSWORD` and `OPENCODE_SERVER_USERNAME` (default `opencode`) |
| `--port` | Declared, but not read by the handler at this tag |
| `--title`, `--file`/`-f`, `--command` | The session's title, files attached to the message, a slash command run with the message as its arguments |
| Session rules | A new run's session denies `question`, `plan_enter`, and `plan_exit` |
| End | When the root session's status is `idle`; exit 1 if a `session.error` came for it |

Variables that matter headless ([core/src/flag/flag.ts](https://github.com/anomalyco/opencode/blob/v1.19.5/packages/core/src/flag/flag.ts), [effect/runtime-flags.ts](https://github.com/anomalyco/opencode/blob/v1.19.5/packages/opencode/src/effect/runtime-flags.ts)): `OPENCODE_CONFIG`, `OPENCODE_CONFIG_CONTENT`, `OPENCODE_CONFIG_DIR`, `OPENCODE_PERMISSION`, `OPENCODE_DISABLE_PROJECT_CONFIG`, `OPENCODE_DISABLE_AUTOUPDATE`, `OPENCODE_DISABLE_CLAUDE_CODE` and its `_PROMPT` and `_SKILLS` forms, `OPENCODE_PURE` (no external plugins), and `OPENCODE_EXPERIMENTAL_BACKGROUND_SUBAGENTS` (the Task tool's `background`).

#### OpenCode's configuration and merging

From [config/config.ts](https://github.com/anomalyco/opencode/blob/v1.19.5/packages/opencode/src/config/config.ts), [config/paths.ts](https://github.com/anomalyco/opencode/blob/v1.19.5/packages/opencode/src/config/paths.ts), and [config.mdx](https://github.com/anomalyco/opencode/blob/v1.19.5/packages/web/src/content/docs/config.mdx). Sources load in this order, each over the last:

1. Remote config from the `.well-known/opencode` of a logged-in well-known provider.
2. The global files `~/.config/opencode/config.json`, `opencode.json`, and `opencode.jsonc`.
3. `OPENCODE_CONFIG`, one file's path.
4. Every `opencode.jsonc` and `opencode.json` from the run's directory up to the worktree root, the outermost first, unless `OPENCODE_DISABLE_PROJECT_CONFIG` is set.
5. The config folders: `~/.config/opencode`, each `.opencode/` from the directory up to the worktree root (not under `OPENCODE_DISABLE_PROJECT_CONFIG`), `~/.opencode`, and `OPENCODE_CONFIG_DIR`. From each: `opencode.json` and `opencode.jsonc`, `agent/` or `agents/**/*.md`, commands, and `plugin/` or `plugins/*.{ts,js}`.
6. `OPENCODE_CONFIG_CONTENT`, inline JSONC, merged as project config based at the run's directory.
7. The active OpenCode console organisation's config, when logged in.
8. Managed config, `/etc/opencode/opencode.json` and `.jsonc` on Linux, then macOS managed preferences.
9. `OPENCODE_PERMISSION`, a JSON permission object deep-merged into `permission`, last. The documentation's list stops at 8.

Each source is deep-merged over the result. Objects such as `mcp`, `permission`, `provider`, and `agent` merge key by key, and the later source wins on a conflict. A string or an array is replaced whole, except `instructions`, which is concatenated without duplicates, and `plugin`, which accumulates without duplicates. A key keeps its first position, so a `permission` key a later source adds comes after the keys already there.

Loading writes files. A config file without `$schema` gets one written into it. Each config folder gets a `.gitignore` if it has none and a background npm install of `@opencode-ai/plugin`. A worktree's `.opencode/`, if it exists, is written to.

So flai can give a story's MCP entry and deny rules without a file in the worktree: `mcp.flai` in `OPENCODE_CONFIG_CONTENT`, and the denies there or in `OPENCODE_PERMISSION`, which comes after every file. The guard plugin is the one part that is code. It can be named in `plugin` within `OPENCODE_CONFIG_CONTENT` by an absolute path or a `file://` URL, since a relative path is resolved against the file that declares it and inline content has none ([config/plugin.ts](https://github.com/anomalyco/opencode/blob/v1.19.5/packages/opencode/src/config/plugin.ts)). Or it can sit in `plugins/` under an `OPENCODE_CONFIG_DIR` that flai owns outside the worktree; that folder then also gets the npm install and holds the global `AGENTS.md`.

#### OpenCode's MCP entry

From [core/src/v1/config/mcp.ts](https://github.com/anomalyco/opencode/blob/v1.19.5/packages/core/src/v1/config/mcp.ts), [mcp/index.ts](https://github.com/anomalyco/opencode/blob/v1.19.5/packages/opencode/src/mcp/index.ts), and [mcp/catalog.ts](https://github.com/anomalyco/opencode/blob/v1.19.5/packages/opencode/src/mcp/catalog.ts):

```json
{
  "mcp": {
    "flai": {
      "type": "local",
      "command": ["/abs/path/to/flai", "mcp", "--agent", "S-0406"],
      "environment": { "FLAI_AGENT": "S-0406", "FLAI_STORY": "S-0406" },
      "enabled": true,
      "timeout": 1800000
    }
  }
}
```

| Field | At v1.19.5 |
|-------|------------|
| `type` | `"local"` (stdio); `"remote"` takes `url`, `headers`, `oauth`, `enabled`, `timeout` |
| `command` | An array, the program then its arguments |
| `cwd` | Optional; relative paths resolve from the run's directory, which is the default |
| `environment` | Laid over OpenCode's own process environment |
| `enabled` | `false` skips the server |
| `timeout` | Milliseconds. It bounds the connection (default 30000) and each tool call. A call with no `timeout` falls back to `experimental.mcp_timeout`, then to the MCP SDK's own default (SDK 1.29.0; not read here). A progress notification resets it. The schema's text says "Defaults to 5000"; the code does not. flai's long-holding tools need it set |

A server's tools reach the model as `<server>_<tool>`, each part sanitized, so `flai_inbox`; that name is the `tool` a plugin's `tool.execute.before` sees.

#### OpenCode's permission rules

From [core/src/v1/config/permission.ts](https://github.com/anomalyco/opencode/blob/v1.19.5/packages/core/src/v1/config/permission.ts), [permission/index.ts](https://github.com/anomalyco/opencode/blob/v1.19.5/packages/opencode/src/permission/index.ts), [agent/agent.ts](https://github.com/anomalyco/opencode/blob/v1.19.5/packages/opencode/src/agent/agent.ts), [core/src/util/wildcard.ts](https://github.com/anomalyco/opencode/blob/v1.19.5/packages/core/src/util/wildcard.ts), [tool/edit.ts](https://github.com/anomalyco/opencode/blob/v1.19.5/packages/opencode/src/tool/edit.ts), and [permissions.mdx](https://github.com/anomalyco/opencode/blob/v1.19.5/packages/web/src/content/docs/permissions.mdx):

- `permission` is one action, `"allow"`, `"ask"`, or `"deny"`, read as `{"*": action}`, or an object of keys. A key takes an action or an object of `{"<pattern>": action}`.
- Typed keys: `read`, `edit`, `glob`, `grep`, `list`, `bash`, `task`, `external_directory`, `lsp`, and `skill` take patterns; `todowrite`, `question`, `webfetch`, `websearch`, and `doom_loop` take an action only. Any other key is accepted and matched as a wildcard against the permission's name, an MCP tool's for one.
- `edit` covers the `edit`, `write`, and `apply_patch` tools. Their pattern is the file's path relative to the worktree root. A path outside it asks `external_directory` too.
- Each key and pattern becomes a rule, in the order written. The rules are concatenated: OpenCode's defaults for the agent, the config's `permission`, the agent's own `agent.<name>.permission`, then the session's. The last rule whose permission and pattern both match wins; with none, the action is `ask`.
- The defaults allow everything (`"*": "allow"`) except `doom_loop` and `external_directory`, which ask (OpenCode's own temporary and skill folders are allowed), and `read` of `*.env` and `*.env.*`, which asks.
- Wildcards: `*` matches any characters, `/` included, and `?` one; the whole string must match. A pattern ending in a space and `*`, such as `git status *`, also matches the command with nothing after it. A leading `~` or `$HOME` is the home folder.
- `deny` refuses at once, with no ask. A `deny` on `*` hides the tool from the model.

The form that denies writing a path is a pattern under `edit`. `*` crosses `/`, so `.claude/*` covers everything below `.claude/`, and `*/AGENTS.md` covers the file in any subfolder:

```json
{
  "permission": {
    "edit": {
      ".claude/*": "deny",
      "*/.claude/*": "deny",
      ".git/*": "deny",
      ".opencode/*": "deny",
      "opencode.json": "deny",
      "opencode.jsonc": "deny",
      "AGENTS.md": "deny",
      "*/AGENTS.md": "deny"
    }
  }
}
```

Three limits. `edit` rules do not cover a write through `bash`, whose patterns match the command text. If a project's `edit` is a string, such as `"ask"`, a later object for `edit` replaces it whole. And `tool.execute.before` runs before the tool's own permission check, so a write a plugin lets through is still refused by a `deny` rule.

#### The `--format json` events

Every line is one JSON object: `type`, `timestamp` (milliseconds since the epoch, when printed), `sessionID` (the run's root session), and `part` or `error` ([cli/cmd/run.ts](https://github.com/anomalyco/opencode/blob/v1.19.5/packages/opencode/src/cli/cmd/run.ts)). Each `part` is OpenCode's own part ([schema/src/v1/session.ts](https://github.com/anomalyco/opencode/blob/v1.19.5/packages/schema/src/v1/session.ts)), with `id` (`prt_`), `sessionID` (`ses_`), and `messageID` (`msg_`).

| `type` | Printed when | Carries |
|--------|--------------|---------|
| `step_start` | A model call starts | `part`: `type: "step-start"`, `snapshot` |
| `text` | A text part ends (`time.end` set) | `part`: `type: "text"`, `text`, `time.start`, `time.end`; optional `synthetic`, `ignored`, `metadata` |
| `reasoning` | A reasoning part ends, under `--thinking` only | `part`: `type: "reasoning"`, `text`, `time`, optional `metadata` |
| `tool_use` | A tool call completes or fails | `part`: `type: "tool"`, `callID`, `tool`, `state`. Completed: `status`, `input`, `output`, `title`, `metadata`, `time.start`, `time.end`, optional `attachments`. Failed: `status: "error"`, `input`, `error`, optional `metadata`, `time` |
| `step_finish` | A model call ends | `part`: `type: "step-finish"`, `reason`, `snapshot`, `cost`, `tokens` |
| `error` | A `session.error` for the root session, or the prompt request failed | `error`: `name` and `data`, with `data.message` |

Only parts whose `sessionID` is the root session's are printed: a sub-agent's steps, text, and tools are not in the stream. The `task` call's `tool_use` carries `state.metadata.sessionId` (the child session), `parentSessionId`, and `model` (`providerID`, `modelID`), and its `output` begins `<task id="ses_..." state="completed">`. A sub-agent's usage is read from its session: `opencode export <sessionID>` prints the session and its messages, and each assistant message carries `providerID`, `modelID`, `cost`, and `tokens`.

One line per type, with made-up values in the shapes above:

```jsonl
{"type":"step_start","timestamp":1794045600000,"sessionID":"ses_0b1c2d3e4f5aAbCdEfGhIjKlMn","part":{"id":"prt_9a8b7c6d5e4fAbCdEfGhIjKlM1","sessionID":"ses_0b1c2d3e4f5aAbCdEfGhIjKlMn","messageID":"msg_9a8b7c6d5e40AbCdEfGhIjKlMn","type":"step-start","snapshot":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}}
{"type":"text","timestamp":1794045602000,"sessionID":"ses_0b1c2d3e4f5aAbCdEfGhIjKlMn","part":{"id":"prt_9a8b7c6d5e4fAbCdEfGhIjKlM2","sessionID":"ses_0b1c2d3e4f5aAbCdEfGhIjKlMn","messageID":"msg_9a8b7c6d5e40AbCdEfGhIjKlMn","type":"text","text":"I will read the board first.","time":{"start":1794045601000,"end":1794045602000}}}
{"type":"tool_use","timestamp":1794045603000,"sessionID":"ses_0b1c2d3e4f5aAbCdEfGhIjKlMn","part":{"id":"prt_9a8b7c6d5e4fAbCdEfGhIjKlM3","sessionID":"ses_0b1c2d3e4f5aAbCdEfGhIjKlMn","messageID":"msg_9a8b7c6d5e40AbCdEfGhIjKlMn","type":"tool","callID":"call_1","tool":"bash","state":{"status":"completed","input":{"command":"git status --short"},"output":"","title":"git status --short","metadata":{"output":"","exit":0,"truncated":false},"time":{"start":1794045602500,"end":1794045603000}}}}
{"type":"step_finish","timestamp":1794045603100,"sessionID":"ses_0b1c2d3e4f5aAbCdEfGhIjKlMn","part":{"id":"prt_9a8b7c6d5e4fAbCdEfGhIjKlM4","sessionID":"ses_0b1c2d3e4f5aAbCdEfGhIjKlMn","messageID":"msg_9a8b7c6d5e40AbCdEfGhIjKlMn","type":"step-finish","reason":"tool-calls","snapshot":"4b825dc642cb6eb9a060e54bf8d69288fbee4904","cost":0.0123,"tokens":{"total":15230,"input":1200,"output":230,"reasoning":0,"cache":{"read":13800,"write":0}}}}
{"type":"reasoning","timestamp":1794045604000,"sessionID":"ses_0b1c2d3e4f5aAbCdEfGhIjKlMn","part":{"id":"prt_9a8b7c6d5e4fAbCdEfGhIjKlM5","sessionID":"ses_0b1c2d3e4f5aAbCdEfGhIjKlMn","messageID":"msg_9a8b7c6d5e41AbCdEfGhIjKlMn","type":"reasoning","text":"The tree is clean.","time":{"start":1794045603500,"end":1794045604000}}}
{"type":"error","timestamp":1794045605000,"sessionID":"ses_0b1c2d3e4f5aAbCdEfGhIjKlMn","error":{"name":"APIError","data":{"message":"Unauthorized","statusCode":401,"isRetryable":false}}}
```

The `bash` tool's `input` is `command` with optional `timeout` and `workdir`; `edit` takes `filePath`, `oldString`, `newString`, and `replaceAll`; `write` takes `filePath` and `content`; `apply_patch` takes `patchText`.

#### OpenCode's instruction files

From [session/instruction.ts](https://github.com/anomalyco/opencode/blob/v1.19.5/packages/opencode/src/session/instruction.ts) and [rules.mdx](https://github.com/anomalyco/opencode/blob/v1.19.5/packages/web/src/content/docs/rules.mdx):

- Global: the first that exists of `~/.config/opencode/AGENTS.md` (`$OPENCODE_CONFIG_DIR/AGENTS.md` when that is set) and `~/.claude/CLAUDE.md`.
- Project: the first name of `AGENTS.md`, `CLAUDE.md`, and `CONTEXT.md` (deprecated) found from the run's directory up to the worktree root. Every file of that name up the tree is loaded, and the later names are not looked for. A worktree with `CLAUDE.md` and no `AGENTS.md` gets `CLAUDE.md`.
- `instructions` in the config adds paths and globs, relative ones looked for up the tree, and URLs, fetched with a 5-second bound.
- The `CLAUDE.md` fallback, global and project, is off under `OPENCODE_DISABLE_CLAUDE_CODE=1` or `OPENCODE_DISABLE_CLAUDE_CODE_PROMPT=1`. The rules page says the second turns off only `~/.claude/CLAUDE.md`; the source turns off both. `OPENCODE_DISABLE_PROJECT_CONFIG` stops the project files too.

### Goose (Block)

Goose has providers for both gateways: `GOOSE_PROVIDER=litellm` with `LITELLM_HOST`, `LITELLM_BASE_PATH`, `LITELLM_API_KEY`, `LITELLM_CUSTOM_HEADERS`; `GOOSE_PROVIDER=openrouter` with `OPENROUTER_API_KEY`; `openai` with `OPENAI_HOST` for any OpenAI-compatible endpoint; `anthropic` with `ANTHROPIC_HOST`; and declarative JSON providers for OpenAI-, Anthropic-, or Ollama-shaped APIs; `GOOSE_MODEL` names the model ([providers](https://goose-docs.ai/docs/getting-started/providers)).

| Concern | Goose |
|---------|-------|
| Headless, resume | `goose run -t "<text>"` or `-i <file>` (`-` for stdin), `--recipe`, `-n <name>`, `-r` to resume the named session, `--no-session`, `--max-turns`, `--quiet`, `--provider`, `--model` ([running tasks](https://goose-docs.ai/docs/guides/running-tasks), [man page](https://www.mankier.com/1/goose-run)). Sessions are named, not UUIDs |
| MCP | `--with-extension "ENV=value <command> <args>"` adds a stdio server for the run; `--with-streamable-http-extension <url>`; `--with-builtin` |
| Sub-agents, own model | Subagents spawned on request or by recipe; `GOOSE_SUBAGENT_PROVIDER` and `GOOSE_SUBAGENT_MODEL` set defaults, a recipe's `settings` override them; extensions inherited from the parent unless restricted ([subagents](https://goose-docs.ai/docs/guides/context-engineering/subagents)) |
| Tool-refusal hook | Hooks in `hooks/hooks.json` under `~/.agents/plugins/<name>/` or `<project>/.agents/plugins/<name>/`, the Open Plugins specification: `PreToolUse`, `BeforeShellExecution`, `PostToolUse` and others; stdin JSON with `event`, `session_id`, `tool_name`, `tool_input`; deny by exit 2 or `{"decision":"block","reason":"..."}` ([hooks](https://goose-docs.ai/docs/guides/context-engineering/hooks/)). No `agent_id`: whether a hook can tell a subagent's call is **to check** |
| Permission handler | `GOOSE_MODE`: `auto`, `approve`, `smart_approve`, `chat`; per-tool permissions in `permission.yaml`. What `approve` does under `goose run` with no terminal is **to check** ([permissions](https://goose-docs.ai/docs/guides/managing-tools/goose-permissions)) |
| Usage stream | `--output-format json` (one document at the end) or `stream-json` (events as they happen); token totals in the session store `~/.local/share/goose/sessions/sessions.db` and `goose session export`; no cost ([logs](https://goose-docs.ai/docs/guides/logs)). The event fields are **to check** |
| Instruction files | `AGENTS.md` then `.goosehints` at each directory level, `~/.config/goose/.goosehints` globally; `CONTEXT_FILE_NAMES` (default `["AGENTS.md", ".goosehints"]`) can add `CLAUDE.md` ([goosehints](https://goose-docs.ai/docs/guides/context-engineering/using-goosehints)) |

### aider

aider calls models through the LiteLLM Python SDK, so every LiteLLM model name works: `openrouter/anthropic/claude-sonnet-4` with `OPENROUTER_API_KEY`, or `openai/<model>` with `OPENAI_API_BASE` and `OPENAI_API_KEY` against a LiteLLM proxy or OpenRouter's `/api/v1` ([other LLMs](https://aider.chat/docs/llms/other.html), [OpenRouter](https://aider.chat/docs/llms/openrouter.html), [OpenAI compatible](https://aider.chat/docs/llms/openai-compat.html)).

| Concern | aider |
|---------|-------|
| Headless, resume | `aider --message "<text>"` or `--message-file`, `--yes-always`, `--no-auto-commits`, `--dry-run`; `--restore-chat-history` reloads the chat history file, not a session by ID ([scripting](https://aider.chat/docs/scripting.html), [options](https://aider.chat/docs/config/options.html)) |
| MCP | Not in aider's documentation. Third-party pages describe an `mcp-server` list in `.aider.conf.yml` with `command`, `args`, `env`; **to check** against the current release |
| Sub-agents, own model | None. `--weak-model` and `--editor-model` give one session a second and third model for commit messages and edits, not sub-agents |
| Tool-refusal hook | None. aider's tools are its own edit formats and shell suggestions, not a tool loop |
| Permission handler | `--yes-always` or the interactive confirmation; nothing an external process answers |
| Usage stream | `/tokens` reports the context's size; `--llm-history-file` logs the raw exchange; the per-message token and cost line aider prints is **to check**; no structured event stream ([commands](https://aider.chat/docs/usage/commands.html)) |
| Instruction files | None by default; `--read CONVENTIONS.md` or `read:` in `.aider.conf.yml` ([conventions](https://aider.chat/docs/usage/conventions.html)) |

### Docker Agent

Added by S-0496 on 2026-10-25, from [Docker's documentation](https://docs.docker.com/ai/docker-agent/) and the release installed on this host, `docker agent` v1.124.0, the Docker CLI plugin `docker-agent` that Docker Desktop 4.63 and later ship (it was `cagent` in 4.49 to 4.62; Apache-2.0, [github.com/docker/docker-agent](https://github.com/docker/docker-agent)). Docker Agent is a YAML-defined team of agents, a root and its `sub_agents`, each with its own model, instruction, and toolsets, run by one binary; Docker Model Runner (`dmr`) is its local inference. It reaches models three ways, which is what makes it a candidate for a mixture of a Claude subscription and local models:

- **Provider APIs**, one `provider` per named model: `anthropic`, `openai`, `google`, `amazon-bedrock`, `dmr`, an `ollama` alias (`http://localhost:11434/v1`, no key), and any OpenAI-compatible endpoint by `base_url`, `api_type` (`openai_chatcompletions` or `openai_responses`), and `token_key`, the name of the variable that holds its key, which is the same split as [ADR-0129](../adrs/0129-a-story-s-agent-names-a-provider-beside-its-harness-and-model-and-the-providers.md)'s `providers` entry ([providers](https://docs.docker.com/ai/docker-agent/providers/overview/), [local models](https://docs.docker.com/ai/docker-agent/providers/local/), [models](https://docs.docker.com/ai/docker-agent/configuration/overview/)). Keys come from the environment, `/run/secrets/`, `~/.config/cagent/.env` (mode 0600, plain text), a credential helper command, or the Docker Desktop account; `op://` references resolve through 1Password's CLI ([secrets](https://docs.docker.com/ai/docker-agent/guides/secrets/)). Anthropic is an API key or workload identity federation; no subscription login ([Anthropic](https://docs.docker.com/ai/docker-agent/providers/anthropic/)).
- **A coding harness**, `harness: {type: claude-code | codex | opencode | pi}` on an agent instead of a `model`: Docker Agent runs the external CLI non-interactively and returns its final response to the orchestrator. The `claude-code` harness runs `claude` with `--dangerously-skip-permissions`, forwards `effort` as `--effort`, and uses the CLI's own login, so a claude.ai subscription suffices and Docker Agent never reads its tokens; `docker agent doctor <file>` checks the install and the login. A harness agent's `toolsets` are silently ignored, `models` routing does not apply, its tokens are recorded only when the CLI reports them (Claude Code and Codex do), and `--sandbox` does not carry `claude` or its login into the sandbox ([harnesses](https://docs.docker.com/ai/docker-agent/features/harnesses.md)). A harness agent can be a sub-agent of a model-backed root, which delegates to it with `transfer_task`; whether it can have sub-agents of its own the page does not say.
- **Docker Model Runner**, `docker model pull ai/qwen3` then `model: dmr/ai/qwen3`, a llama.cpp endpoint on port 12434 behind Docker Desktop's Model Runner setting or Docker Engine's plugin. On this host it answers 503 until enabled, and Ollama 0.40.11 is installed with no model pulled (`docker agent doctor`, 2026-10-25).

| Concern | Docker Agent |
|---------|--------------|
| Headless, resume | `docker agent run <file> --exec "<message>"` (or `-` for stdin), `--json` for one runtime event per line (`agent_choice`, `stream_stopped`, and the tool and error events the guide names without listing them), `--working-dir`, `--worktree` for a fresh git worktree, `--model [agent=]provider/model` overrides; `--session <id>` resumes a session, and an ID that does not exist is created with it, so a caller may choose the ID, as flai does with `--session-id`; sessions live in SQLite at `~/.cagent/session.db` ([headless](https://docs.docker.com/ai/docker-agent/guides/headless/), [sessions](https://docs.docker.com/ai/docker-agent/features/sessions/)). `docker agent serve api`, `acp`, `mcp`, `chat`, and `a2a` expose the same team as a server |
| MCP | A `toolsets` entry of `type: mcp` with `command`, `args`, `env`, `working_dir`, or `remote` (`url`, `transport_type`, `headers`, `oauth`), plus `tools` filters; stdio servers such as `flai mcp` fit. Not on a harness agent, whose toolsets are ignored: `claude` would read `.mcp.json` as it does today |
| Sub-agents, own model | `sub_agents` by name, each with its own `model`, `instruction`, and `toolsets`; a `background_agents` toolset dispatches them concurrently; `transfer_task` hands off and returns. Sub-agents inherit the session's safety mode ([permissions](https://docs.docker.com/ai/docker-agent/configuration/permissions/)) |
| Tool-refusal hook | `hooks.pre_tool_use` in the YAML, `settings.hooks` in `~/.config/cagent/config.yaml`, `hooks.d/`, or `--hook-pre-tool-use <cmd>`; stdin JSON with `session_id`, `cwd`, `hook_event_name`, `agent_name` (the active sub-agent, not always the root), `tool_name`, `tool_use_id`, `tool_input`; deny by exit 2 or `{"decision":"block","reason":...}`, or `hook_specific_output.permission_decision` `allow`, `deny`, or `ask` with `updated_input`; a failed `pre_tool_use` hook blocks regardless of `on_error`; `subagent_stop` carries `agent_name` and `parent_session_id`. Global hooks are additive and an agent file cannot suppress them. Hooks run for every agent of the team, so one guard sees the root's and each sub-agent's calls, named ([hooks](https://docs.docker.com/ai/docker-agent/configuration/hooks/)) |
| Permission handler | `permissions.allow`, `ask`, `deny` as `tool` or `tool:arg=glob` rules, merged with the user's; `--safety strict`, `balanced`, `restricted`, or `autonomous` (`--yolo`) for what no rule matches; headless, an `ask` is answered no. A `permission_request` hook fires just before the runtime would prompt and may answer `allow` or `deny`, with the same payload as `pre_tool_use`: an external approver in the shape of `permission_prompt`'s hold-and-ask, bounded by the hook's `timeout` (60 s by default, settable). Permissions are enforced client-side and are called defense in depth, not a boundary; `--sandbox` runs the session in a VM through the `sbx` CLI with only the working directory, the config directory, and the kit mounted, and a default-deny network allowlist ([permissions](https://docs.docker.com/ai/docker-agent/configuration/permissions/), [sandbox](https://docs.docker.com/ai/docker-agent/configuration/sandbox/)) |
| Usage stream | `after_llm_call` hooks carry `usage`, `cost`, `model_id`, and `agent_name`, with `session_id` set to a sub-session's for a sub-agent's calls; sessions keep cumulative input and output tokens and a cost priced from the models.dev catalogue, or a model's own `cost:` block, and $0 for a model the catalogue lacks; `track_usage: false` excludes a model. Outside the TUI's `/cost` and OpenTelemetry (`--otel`) there is no usage command ([issue #3943](https://github.com/docker/docker-agent/issues/3943), open); whether the `--json` stream carries tokens is **to check** against the release. A harness agent's tokens are what its CLI reports |
| Instruction files | `instruction` in the YAML, `add_prompt_files` (such as `AGENTS.md`), `--prompt-file`, skills under project and global skill directories; a `claude-code` harness agent reads `CLAUDE.md` through `claude` |

What the documentation does not settle: the `--json` event schema and whether it carries tokens and cost; whether a harness agent may have `sub_agents`; how a `permission_request` hook's answer and `pre_tool_use`'s `ask` interact under `--exec`; and what `docker agent` passes to `claude` beside `--dangerously-skip-permissions` and `--effort` (whether `.claude/settings.json` hooks, and so `flai guard`, still run inside it, which Claude Code's own rules suggest they do, since hooks are the repository's, not the permission mode's). Telemetry is on by default, sending command, tool, and model names, token counts, and estimated costs, and `TELEMETRY_ENABLED=false` turns it off ([telemetry](https://docs.docker.com/ai/docker-agent/community/telemetry.md)). Anthropic's terms let an end user sign in to the unmodified `claude` binary with their own subscription, including where a platform hosts it, and reserve OAuth for "ordinary use of Claude Code"; developers' products are to use API keys, and since 2026-04-04 subscription OAuth tokens no longer work in third-party harnesses that call the API themselves ([legal and compliance](https://code.claude.com/docs/en/legal-and-compliance)). Docker Agent's `claude-code` harness runs the unmodified binary, as `flai serve` does today; its Anthropic provider is the API-key path.

### An agent loop of flai's own

A Go loop in flai calling the gateway's OpenAI-compatible (`/chat/completions` or `/v1/responses`) or Anthropic-compatible (`/v1/messages`) API, with flai's MCP tools and a few file and shell tools, would make every concern flai's to decide, and flai's to build:

- An MCP client over stdio and streamable HTTP, listing tools and calling them, with `flai mcp` as one server among the project's.
- The tool loop: tool definitions in each API's shape, streamed responses parsed for `tool_use` or `tool_calls`, results appended, a turn budget, and context compaction when the window fills.
- A session store, so a run can be resumed by ID after a thread is answered, and a log in a shape `flai/internal/usage` can read.
- A guard and permission handler as function calls, not hooks: the loop asks the policy before each tool, and asks `permission_prompt` on a thread when the policy says ask.
- Sub-agents as nested loops with their own model and tool allowlist, tagged in the log so usage is apportioned.
- Pricing: `usage` from the gateway, plus `cost` from OpenRouter's body or LiteLLM's `x-litellm-response-cost` header, so no price table of its own.
- Instruction loading, `CLAUDE.md` or `AGENTS.md` and `flai prime`, and the system prompt that Claude Code supplies today.

What it would not get: Claude Code's prompt caching defaults, system prompt, built-in tools, and the years of harness behaviour the conventions assume.

### A container harness of flai's own

Added by S-0497 on 2026-10-25. The operator read the Docker Agent survey above and [ADR-0202](../adrs/0202-flai-gains-a-docker-agent-harness-adapter-that-runs-a-story-s-agent-as-a-docker.md) and found its prerequisites and limitations no clear win: Docker Desktop or a standalone plugin, a `claude-code` harness that ignores its toolsets and runs `claude` with `--dangerously-skip-permissions`, two agent loops to guard and measure, catalogue pricing, sessions outside the project, telemetry on by default, and global hooks an agent file cannot suppress. The alternative asked for is a baseline image of flai's own: a container flai builds, publishes, and starts, whose entrypoint is a harness flai writes, so that flai chooses what is mounted, which tools exist, how `flai mcp` and `flai guard` are reached, and how cost is captured per harness, model, and agent, across hosted and local models. This subsection says what that is, what it gives against each concern, and how it weighs against flai today and against Docker Agent. Nothing here is built; the proposal is [ADR-0203](../adrs/0203-flai-may-run-a-story-s-agent-in-a-container-from-a-baseline-image-it-builds.md), left proposed beside ADR-0202 for the operator to choose between.

Since S-0507 (2026-10-28), [ADR-0212](../adrs/0212-the-agent-images-are-layered-a-bedrock-layer-and-one-layer-per-inner-harness.md) refines this: the images are layered, a bedrock layer and one per inner harness, built locally rather than published and signed, and the entrypoint is `pilot`, not `flai agent run`. pilot relays the inner harness's log unchanged and writes no neutral usage events. Since E-0036, [ADR-0295](../adrs/0295-an-installed-flai-pulls-its-agent-images-by-the-digests-a-signed-list-on-its.md) refines where the images come from: an installed flai pulls the published images and builds them on the host when it cannot, in any project. The table below is the survey as it was; [flai-cli.md](flai-cli.md#pilot-the-agent-images-entrypoint-s-0507) describes pilot as built.

The shape, as a set of choices rather than a design:

| Piece | What it is | Why this way |
|-------|------------|--------------|
| Baseline image | `ghcr.io/bytepunx/flai-agent`, built and signed as `flaiover`'s is ([docker.md](../tech/docker.md), [release-signing.md](release-signing.md)): a small Linux base, `git`, the test tools the template's tiers need where a project's image layer adds them, the `flai` binary, and the inner harnesses the operator chooses to bake in (`claude`, or none). A project may extend it by one layer named in its manifest | One release train and one signing key, as for the dashboard; `flai dashboard` already runs a signed image by digest, so the start path exists |
| The harness | `flai agent run`, the container's entrypoint: reads one start request on standard input, the `Request` the adapters take today (`flai/internal/harness/harness.go`), fetches what the request names as secrets by name, starts the inner loop, and writes neutral usage events to standard output | The harness is flai, so ADR-0130's contracts are function calls in one process rather than hooks across two |
| The inner loop | Either flai's own loop (the [subsection above](#an-agent-loop-of-flais-own)) against a provider by `api` and `base_url`, hosted or local, or an existing CLI harness baked into the image and driven as the adapters drive it today, Claude Code first | A story's agent on the subscription keeps Claude Code's prompt, caching, and tools; a role on a local model gets a loop that speaks the model's API |
| Sub-agents | Nested loops in the same container, each with its own provider and model from the story's `roles`, or, later, one container each | The loop knows which sub-agent calls, which [ADR-0131](../adrs/0131-a-harness-without-a-guard-hook-runs-a-story-s-agent-but-none-of-its-roles.md) says `flai mcp` alone never can |
| Mounts | The story's worktree alone, read-write, at the same path as on the host; the story's own folder under `.flai-cache` for sessions and logs; nothing else: no home, no `~/.ssh`, no `~/.flai`, no main checkout. Since S-0517, also the main checkout's `.git` read-only and the story's registration, `.git/worktrees/<story>`, read-write over it, so git works in the worktree and every commit stays the host's ([ADR-0246](../adrs/0246-a-container-that-runs-a-story-s-agent-mounts-the-main-checkout-s-git-read-only.md)). Since S-0520, also the main checkout's `wip/` and `system-flow.yaml` read-only and its `.flai-cache/verify` read-write, so `flai verify` and the close-out run inside ([ADR-0253](../adrs/0253-a-container-that-runs-a-story-s-agent-mounts-the-main-checkout-s-wip-and-system.md)). Since S-0834 the story's cache folder also carries the copy of its kluster namespace, with no new mount ([ADR-0319](../adrs/0319-flai-copies-a-story-namespace-s-record-step-logs-state-and-kubeconfig-into-the.md)) | What the agent may change is what the story claims; `wip/` is written on the host through `flai mcp` as today ([ADR-0019](../adrs/0019-story-branches-and-touches.md)) |
| flai's MCP server | On the host, `flai mcp start` over HTTP ([ADR-0030](../adrs/0030-mcp-is-served-by-flai-on-the-host-over-stdio-and-http-and-the-dashboard-s-api.md)), reached with a credential `flai serve` makes for the run, by which the server knows the agent and names it, rather than with the project's token and a name in `X-Flai-Agent` ([ADR-0348](../adrs/0348-the-http-mcp-server-knows-a-caller-by-a-credential-flai-serve-makes-for-each.md)); `task_done`, moves, threads, and the narrative run on the host, in the worktree the container mounts | The container needs no git credentials, no `wip/`, and no writable `.git` of the main checkout but the story's registration ([ADR-0246](../adrs/0246-a-container-that-runs-a-story-s-agent-mounts-the-main-checkout-s-git-read-only.md)); the one write path into the project is the one agents use already |
| The guard | `Decide(Call)` as a function before each tool call in flai's loop, and `flai guard` as the hook of a baked-in CLI harness, as today | One policy, two input readers, as [ADR-0130](../adrs/0130-every-harness-meets-flai-through-neutral-contracts-an-adapter-s-capabilities-a.md) has it |
| The permission handler | The guard's hold-and-ask on a thread, with a bound flai sets rather than a harness's idle timeout | ADR-0124's four minutes was Claude Code's; here it is flai's |
| Usage and cost | Each model call is a neutral event on standard output: harness, agent, model, provider, tokens, and the cost the gateway reported in the response where it does; `flai serve` reads the container's standard output as it reads a log today. A cost no response carries is priced by the provider's spend log ([ADR-0132](../adrs/0132-a-story-s-cost-comes-from-its-provider-s-spend-log-when-it-has-a-provider-from.md)), or, for a local model, by a rate the operator sets on the host per provider and model, named `policy` in `priced_by` | A loop of flai's own is the one place that sees every response, which ADR-0132 noted and set aside |
| Secrets and configuration | Names only in the start request and the image: `flai serve` passes the key the `key_env` of the harness's provider names into the container's environment as it does into a child today, or, later, the harness fetches it at start from the operator's secrets service (signet) with a short-lived identity, so no key crosses the host's environment or the container's | The same rule as [ADR-0129](../adrs/0129-a-story-s-agent-names-a-provider-beside-its-harness-and-model-and-the-providers.md): the host keeps names, never keys |
| Local models | Ollama or Docker Model Runner on the host, reached at `host.docker.internal` or over the host network, or as a sidecar container `flai serve` starts beside the agent's; in a cluster, a model service | A `provider` entry with `api: openai-chat` and a `base_url`; nothing new in the story's schema |
| Start and resume | `docker run --rm` with the mounts, the user (`--user <uid>:<gid>`, as `flai dashboard`), the environment, and `--network` as the operator sets; the session is a store in the story's `.flai-cache` folder, so a start after a thread is answered mounts the same folder and resumes | What `flai serve` keeps per run today, in a folder it already owns |
| Kubernetes, later | One Job per agent run, from the same image; the worktree becomes a clone of the story branch pushed back to the host's repository or the forge, as pull-request acceptance already pushes ([ADR-0166](../adrs/0166-under-pull-request-acceptance-flai-serve-pushes-a-story-s-branch-and-opens-or.md)); `flai mcp` reached as a Service; secrets from signet, since no host environment exists to inherit | The harness and the image are the same; only the mount becomes a clone and the environment becomes a fetch |

What it gives against each concern, beside what today's `claude-code` adapter and Docker Agent give:

| Concern | flai today, Claude Code on the host | Docker Agent (ADR-0202) | Container harness of flai's own |
|---------|-------------------------------------|-------------------------|---------------------------------|
| Isolation | None: the agent runs as the operator, with the operator's home, keys, and every path on the machine; what it may do is `--allowedTools` and the guard | `--worktree` and `--sandbox`, a VM that does not carry `claude` or its login, so the subscription path is not sandboxed | The container: the worktree and one cache folder mounted, nothing else; the subscription inside it is the baked-in `claude` with a login state mounted read-only or kept in the story's cache folder |
| Tools | Claude Code's built-in tools and whatever is on the operator's `PATH` | Docker Agent's toolsets and the harness's own, the latter ignoring toolsets | What the image holds, per project layer; the loop's own file and shell tools, each named in the guard's vocabulary |
| `flai mcp` | Stdio child of the agent, the installed `flai` ([ADR-0030](../adrs/0030-mcp-is-served-by-flai-on-the-host-over-stdio-and-http-and-the-dashboard-s-api.md)) | A stdio toolset on model-backed agents; not reachable from a harness agent | HTTP to the host's server, the one `flai serve` chose, by the run's own credential, which names the agent ([ADR-0348](../adrs/0348-the-http-mcp-server-knows-a-caller-by-a-credential-flai-serve-makes-for-each.md)); the container holds no `wip/` |
| The guard | `PreToolUse` hook with `agent_id` | `pre_tool_use` hook with `agent_name`, and the inner Claude Code's own hook; the outer sees one `transfer_task` | A function in the loop, and the hook on a baked-in CLI harness; one policy, every call seen once by the harness that made it |
| Permission prompt | `--permission-prompt-tool`, four minutes | `permission_request` hook, its `timeout`; off inside the `claude-code` harness | Hold-and-ask in the loop, bound set by flai; on a baked-in Claude Code, `permission_prompt` over HTTP, 45 seconds ([ADR-0215](../adrs/0215-permission-prompt-holds-a-write-at-most-four-minutes-over-stdio-and-at-most-45.md)) |
| Subscription | Yes, the operator's `claude` login | Only through its `claude-code` harness, with `--dangerously-skip-permissions` | Yes, through the baked-in `claude`, run as `flai serve` runs it today, with its permission tool on |
| Local models | No: Claude Code speaks Anthropic's API to one provider per session | Yes, `dmr` and `ollama` providers per sub-agent | Yes, a provider entry per role; the loop speaks `openai-chat` or `anthropic-messages` |
| Mixing per role | No | Yes | Yes: a Claude Code root with local-model roles as nested loops, or a local root with a Claude Code role |
| Cost capture | Claude Code's `result`, an estimate; the gateway's spend log over a provider | models.dev catalogue, $0 for local or unknown; the harness's figure inside `claude-code` | The response's `usage` and `cost` per call where the gateway gives them; the spend log; a host rate per local model marked `policy`; one `priced_by` per model, not per story |
| Strategic agents | `--agent <definition>` sessions | Possible as a team of their own; not surveyed | The same image with `FLAI_ROLE`, as `flai serve` starts them today |
| Sessions and logs | A UUID and `--resume`; logs under `flai serve`'s state | `~/.cagent/session.db`, one per OS user, unless `--data-dir` | Under the story's `.flai-cache` folder, with the project |
| Telemetry to a vendor | Anthropic's, under the operator's account | Docker's, on by default | None but the providers' |
| Operational prerequisites | `claude` on the host | Docker Desktop 4.63 or the standalone plugin; Docker Model Runner behind Desktop or the Engine plugin | Docker Engine, which `flai dashboard` already needs ([docker.md](../tech/docker.md)); an image to pull; a model server for local models |
| Release surfaces to keep in step | Claude Code's flags, hooks, and stream-json | Those, plus Docker Agent's schema (v15), hooks, `--json` events, and the `cagent` rename | Claude Code's where it is baked in; otherwise the providers' APIs, which the gateways already hold still |
| Path to Kubernetes | None: the agent is a host process | None stated; `docker agent serve` exposes a team as a server | The same image as a Job, the mount made a clone, the environment made a fetch |
| What flai must build | Nothing more | An adapter: team file, two hooks, a reader of `--json` and `after_llm_call`, protected paths | The image and its release pipeline, `flai agent run`, the loop (MCP client, tool loop, session store, compaction, nested loops), the HTTP MCP path for agents, the `policy` rate, Kubernetes later |
| Effort | None | Medium | Large: the loop is Option E of [Options compared](#options-compared), plus the image |

Where the trade-off sits. Docker Agent and the container harness reach the same mixture of a subscription and local models. Docker Agent reaches it sooner, by adopting a loop, a hook set, a session store, and a sub-agent model that exist today, at the price of a second vendor's surface inside flai's agents and of a `claude-code` harness that turns Claude Code's permission prompts off. The container harness reaches it later, by building the loop flai has twice declined to build ([Recommendation](#recommendation), ADR-0130's alternatives), at the price of that effort, and buys with it what Docker Agent cannot give: a boundary around the agent that flai draws, one guard that sees every call, cost read from the response that made it, no vendor telemetry, sessions kept with the project, and a run that is the same thing on a laptop and in a cluster. Against flai today, both give up nothing a story's agent has now, so long as Claude Code stays available inside them; both add a runtime to install and a surface to keep in step.

What a spike would settle, before either is built:

- Whether `claude` signs in and runs inside a container from a login state mounted read-only, and what Anthropic's terms say of a login the operator makes once and a container reuses, beside the unmodified binary run by a platform, which they allow.
- Whether a bind mount of the worktree on this host, WSL2 with mirrored networking, is fast enough for a Go test suite, or whether the clone path is needed from the start.
- Whether `flai mcp start` over HTTP carries `task_done` and `permission_prompt` as the stdio server does, with the agent named by header, and how a container reaches the host's listener under each network mode.
- What a local model answers as `usage` on its OpenAI-compatible endpoint, and whether a 7B or 14B model holds the explorer's tool calls at all, which ADR-0202's consequences doubt for a task sub-agent.
- A middle path worth one measurement: Docker Agent as the inner loop of flai's container, which gives the mounts, the tools, and the telemetry switch without writing a loop, and keeps every limitation of the loop itself.

What the spike settled. S-0505 ran Claude Code 2.1.312 by hand in two images built locally from this tree, `flai-agent-bedrock:local` and `flai-agent-claude-code:local`, with the worktree, the story's `.flai-cache/agents/S-nnnn` as `CLAUDE_CONFIG_DIR`, and the operator's login mounted read-only. In that container it worked S-0513 to review over the project's HTTP MCP server ([results](../experiments/S-0505-claude-code-works-one-story-of-this-repository-inside-a-hand-built-container-from-a-bedrock-image-and-a-claude-code-layer-and-the-results-settle-what-adr-0203-leaves-open.md)). Claude Code signed in from the login, linked rather than copied into the cache folder, with no browser. The bind mount on WSL2's ext4 under Docker Desktop costs `git status` nothing and `flai check --strict` 8 percent, and three times the host's cost on a bare file walk, so the clone path is not needed from the start. Every flai tool the agent called answered over HTTP as on stdio, `task_done` among them. Seven limitations came with that, each an issue carried by a story of E-0029. The HTTP server refuses a container's `Host` header (S-0506). `permission_prompt`'s four-minute hold outlived Claude Code's tool timeout over HTTP, measured at 60 seconds; S-0519 fixed it with a 45-second hold over HTTP ([ADR-0215](../adrs/0215-permission-prompt-holds-a-write-at-most-four-minutes-over-stdio-and-at-most-45.md)). The same 60 seconds cut short every other long call over HTTP, such as `wait_for_events` and `verify` ([I-0228](../issues/I-0228-claude-code-drops-any-call-to-flai-s-http-mcp-server-that-answers-after-60-seconds-so-wait-for-events-wait-for-work-verify-and-a-slow-task-done-fail-for-an-agent-in-a-container.md)): the two waits now hold 45 seconds over HTTP ([ADR-0244](../adrs/0244-over-http-one-wait-for-events-or-wait-for-work-call-holds-at-most-the-45.md)), `verify` answers at once, and the container's MCP file names a `timeout` of 1800000 milliseconds that lets a call doing work run past 60 seconds ([ADR-0258](../adrs/0258-the-mcp-file-flai-writes-for-its-http-server-names-a-per-server-timeout-of.md)). This repository's guard hook could not start in the image and let every call through; S-0518 closed it: the hooks refuse a call when the guard cannot start, and `scripts/flai.sh` runs the image's flai when it has no `go` ([ADR-0235](../adrs/0235-the-guard-hook-refuses-a-call-when-flai-guard-cannot-start-exit-126-or-127-and.md)). `flai serve` started a host agent for the story the container was working, and `flai` in the container takes the worktree for the project (S-0508). Git needs the main checkout's `.git` mounted ([I-0215](../issues/I-0215-a-story-s-worktree-mounted-alone-into-a-container-is-not-a-git-repository-since-its-git-file-names-the-main-checkout-s-git-worktrees-folder.md)); S-0517 mounts it read-only with the story's registration read-write over it ([ADR-0246](../adrs/0246-a-container-that-runs-a-story-s-agent-mounts-the-main-checkout-s-git-read-only.md)). The close-out stops for want of the tiers' tools (S-0510). Bridge networking with `host.docker.internal` reached the host's loopback listener; Docker Desktop's host network did not. Still open: what an OAuth refresh does through the read-only login, and the local-model questions above.

What is built. Since S-0508 (2026-11-02) `flai serve` starts a story's agent on the harness `container` ([flai-cli.md](flai-cli.md#the-container-harness-s-0508)). Its inner loop is a baked-in CLI harness, Claude Code alone, named by the agent's `config.inner`; flai's own loop is not built. Its capabilities and usage reader are the inner harness's, which pilot relays unchanged, so usage is Claude Code's stream-json, not neutral events. It mounts what the Mounts row above says and nothing else: the worktree and `.flai-cache/agents/<story>` read-write at their host paths, and the operator's login folder read-only at `/run/claude-login`, never the Docker socket, the home, `~/.flai`, or the main checkout's files. Since S-0517 it mounts the main checkout's `.git` read-only and the story's registration read-write over it ([ADR-0246](../adrs/0246-a-container-that-runs-a-story-s-agent-mounts-the-main-checkout-s-git-read-only.md)): git in the worktree reads and refreshes its index, a commit inside is refused by git, and every commit is the host's, through `task_done` and the close-out job. Since S-0520 it mounts the main checkout's `wip/` and `system-flow.yaml` read-only and its `.flai-cache/verify` read-write, and gives git `safe.directory` for the main checkout ([ADR-0253](../adrs/0253-a-container-that-runs-a-story-s-agent-mounts-the-main-checkout-s-wip-and-system.md)): the close-out's stop inside the container (I-0218) is remedied by S-0518's `scripts/flai.sh` fallback to the installed flai without `go`, these mounts, and S-0510's layer for the tiers' tools. With the layer's `go`, `scripts/flai.sh guard` falls back the same way when the build of the tree fails, and exits 127 with no flai to run, so the hooks refuse ([ADR-0280](../adrs/0280-scripts-flai-sh-guard-runs-an-older-bin-flai-or-else-the-installed-flai-when.md)). The variables go by `-e NAME` and pilot's start request on standard input, so no value is in the argv. The image, the network, and the login are the host's, set with `flai serve agent harness container`; its images come from flai itself, in any project, since E-0036 ([ADR-0295](../adrs/0295-an-installed-flai-pulls-its-agent-images-by-the-digests-a-signed-list-on-its.md), [flai-cli.md](flai-cli.md#where-the-agent-images-come-from-adr-0295)). A released flai pulls `flai-agent-bedrock` and `flai-agent-claude-code` by the digests its release's signed lists name, and builds them on the host from the Dockerfiles it carries when the pull fails; a development flai is never pulled for. Over them flai builds the project's layer, `agent.image.layer`, with `BASE` set and the literal `agent.image.args`. The labels `dev.system-flow.flai`, `dev.system-flow.recipe`, and `dev.system-flow.base` tie each image to what it was built from, and an image whose labels differ from what flai would build now is stale. `flai serve`'s image job renews a missing or stale image before a start that needs it and holds the start; `flai serve agent image auto off` turns the job off, and such a start then refuses, naming `flai image ensure`. The operator may substitute a build command of their own, `flai serve agent image command`, which runs in place of the pull and the build and whose images flai judges after, or name with `--image` an image flai never pulls, builds, or judges. This repository names `scripts/agent-image.sh` as its command, since its flai is a development build. A stop runs `docker stop` on the container's name, and a resume runs on the same session and cache folder. Since S-0509 the planner, the orchestrator, the analyzer, and the curator run on it too, with the main checkout mounted read-write and its `.git/hooks` and `.git/config` read-only (ADR-0281), and the role's `.flai-cache/agents/<role>` ([ADR-0247](../adrs/0247-a-strategic-agent-s-container-mounts-the-main-checkout-read-write-at-its-host.md), [strategic-agents.md](strategic-agents.md#in-a-container-s-0509)). Since S-0705 a role a project defines runs on it too, its container and cache folder named for its name (I-0258). Since S-0628 a container story's close-out runs its verify in a container of its own from the story's image, and its commit and sync on the host through flai's own code ([ADR-0274](../adrs/0274-the-close-out-of-a-story-whose-agent-runs-in-a-container-runs-its-verify-in.md)). Since S-0618 ADR-0106's `permission_prompt` check runs inside the image for a Claude Code version it has no record of, beside the start ([flai-cli.md § The container harness](flai-cli.md#the-container-harness-s-0508), "The check inside an agent image"). Since S-0834 flai copies a story's kluster namespace, its record, step logs, state folder, and kubeconfig, into `.flai-cache/agents/<story>/kluster`, so `flai kluster log`, `env`, and `exec` work in the story's container with no new mount ([ADR-0319](../adrs/0319-flai-copies-a-story-namespace-s-record-step-logs-state-and-kubeconfig-into-the.md)). A story's container is also given `FLAI_KLUSTER_API_HOST=host.docker.internal` on every network but `host`, the host `env` and `exec` name the API server at there; strategic agents', the close-out's, and the checks' containers are not ([kluster.md § The agent's copy](kluster.md#the-agents-copy-s-0834)).

### Harnesses against the concerns

| Harness | Start/resume headless | MCP (stdio) | Sub-agents with own model | Tool-refusal hook | Permission handler | Usage stream | Instruction file |
|---------|-----------------------|-------------|---------------------------|-------------------|--------------------|--------------|------------------|
| Claude Code over a gateway | yes, `--session-id`, `--resume` | yes, `--mcp-config` | yes, `.claude/agents`, `--agents` | yes, `PreToolUse` with `agent_id` | yes, `--permission-prompt-tool` | yes, stream-json with cost (estimate) | `CLAUDE.md` |
| Codex CLI | yes, `exec`, `exec resume` | yes, `[mcp_servers]` | yes, `.codex/agents/*.toml` | yes, `PreToolUse`, needs hook trust | partial, `approval_policy`; no external approver | partial, JSONL tokens, no cost | `AGENTS.md` |
| OpenCode | yes, `run --session` | yes, `mcp.<name>` local | yes, `.opencode/agents` | yes, plugin `tool.execute.before` throws; a sub-agent by its session's `parentID` (S-0407) | partial, `permission` map, `--auto`; no external approver | yes, JSONL tokens and cost (**to check**) | `AGENTS.md`, falls back to `CLAUDE.md` |
| Goose | yes, `run -n`, `-r` | yes, `--with-extension` | yes, `GOOSE_SUBAGENT_*`, recipes | yes, `PreToolUse` hook; no sub-agent ID | partial, `GOOSE_MODE`; headless `approve` **to check** | partial, json/stream-json tokens, no cost | `AGENTS.md`, `.goosehints` |
| aider | partial, `--message`; no session ID | no (**to check**) | no | no | no | no | `--read` |
| Docker Agent | yes, `--exec`, `--session <id>` | yes, `toolsets: [{type: mcp}]`; not on a harness agent | yes, `sub_agents`, each a `model` or a `harness` | yes, `pre_tool_use` with `agent_name` | yes, `permission_request` hook answers allow or deny within its timeout | partial, `after_llm_call` tokens and catalogue cost; `--json` fields **to check** | `instruction`, `add_prompt_files`; `CLAUDE.md` through the `claude-code` harness |
| flai's own loop | to build | to build | to build | to build (a function, not a hook) | to build | to build, cost from the gateway | to build |
| Container harness of flai's own | yes since S-0508, `docker run --rm -i` of the inner harness's image, pilot's request on standard input, a resume on the same session and cache folder under `.flai-cache/agents/<story>` | yes, the host's `flai mcp start` over HTTP, named in `mcp.json` with a `timeout` of 30 minutes ([ADR-0258](../adrs/0258-the-mcp-file-flai-writes-for-its-http-server-names-a-per-server-timeout-of.md)) | the inner harness's own, Claude Code's; nested loops to build | to build (a function in the loop; `flai guard` on a baked-in CLI harness) | on the baked-in Claude Code, `permission_prompt` over HTTP, 45 seconds; hold-and-ask in a loop to build | the inner harness's log, relayed unchanged by pilot; per-call `usage` and `cost` to build | `CLAUDE.md` or `AGENTS.md`, and `flai prime` |

What the documentation does not settle:

- Whether LiteLLM's `/v1/messages` carries every beta header and body field Claude Code sends, which the compatibility guide says a gateway must forward byte for byte; LiteLLM's unified endpoint translates, so some fields may be dropped. Checked in part: with an Anthropic-format deployment it carried every feature the check exercised, and with its `openrouter/` provider Claude Code stalled (§ Checked against LiteLLM). OpenRouter's carried every feature the check exercised (§ Checked against OpenRouter).
- Whether Codex's `PreToolUse` `ask` and OpenCode's `permission.asked` can be answered by an outside process in a headless run, as `permission_prompt` is answered on a thread today.
- Whether Codex's and Goose's hooks tell a sub-agent's tool call from the main agent's, as Claude Code's `agent_id` does; Codex has `SubagentStart` and `SubagentStop`, Goose has neither.
- The exact fields of Goose's `stream-json` events, read only from third-party write-ups. OpenCode's `step_finish` is settled from its source in § OpenCode.
- Which `wire_api` Codex should use against each gateway, and whether OpenCode's Anthropic provider accepts a custom base URL.
- Whether aider's current release is an MCP client; its own documentation does not say.
- What any harness reports as cost over a gateway: Claude Code and OpenCode price from their own tables, Codex and Goose report tokens only. Only the gateway knows what was charged: OpenRouter's `usage.cost` and its key's `usage` (its `/api/v1/generation` cannot be reached from Claude Code's stream, § Checked against OpenRouter), LiteLLM's `x-litellm-response-cost` and `/spend/logs`.

### Checked against OpenRouter

S-0351's `TestGatewayOpenRouter` (`flai/internal/serve/gateway_test.go`) ran on 2026-10-12 with Claude Code 2.1.296, through `https://openrouter.ai/api` with the `claude-code` adapter's own arguments and environment for a provider: `--model haiku`, `ANTHROPIC_DEFAULT_HAIKU_MODEL=anthropic/claude-haiku-4.5`, `ANTHROPIC_API_KEY` empty, `ANTHROPIC_AUTH_TOKEN` the OpenRouter key, `--max-budget-usd`, `flai guard` registered as the template registers it, and `permission_prompt` with auto-approve on. The main session wrote a file under its story worktree's `.claude/`, and a `general-purpose` sub-agent called `item_edit`. Five runs; the figures below are the last's, which passed, and the first's, which Claude Code stopped on its budget.

| Question | What the run showed |
|----------|---------------------|
| Did the guard and `permission_prompt` work? | Yes. The protected `Write` went through `permission_prompt`, with `permission_denials` empty. The sub-agent's `item_edit` came back as `flai guard`'s refusal, and the story was unchanged. The hooks and the permission tool run in Claude Code, so the gateway does not bear on them. |
| Which beta headers and body fields reached the model? | What OpenRouter forwarded upstream cannot be read from the client, so it is judged by the features that need them, and every feature exercised worked: tool use and `tool_result`, MCP tools (the `flai` server connected, 44 of its tools listed), a sub-agent with its own `parent_tool_use_id`, prompt caching (`cache_creation_input_tokens` and `cache_read_input_tokens` nonzero in every message), extended thinking (`thinking_tokens` 285 on the last turn, 1219 in all), and the stream's events. `system/init` listed no `betas`. Message and tool IDs began `msg_bdrk_` and `toolu_bdrk_`: OpenRouter served the model from Amazon Bedrock, so a beta Bedrock lacks may be dropped there; none the check exercised was. |
| Did the alias resolve? | Yes. `system/init`'s model, every message's `model`, and `modelUsage`'s key were `anthropic/claude-haiku-4.5`. Claude Code printed `[claude-code:unrecognized_model]` on stderr and reported `costBasis: "unknown"` for it. |
| Are the stream's message IDs OpenRouter's generation IDs? | No. They are the upstream's (`msg_bdrk_…`), and `GET /api/v1/generation?id=<message id>` answers `400 Invalid generation ID` for each. Claude Code does not surface OpenRouter's own generation ID, so a call cannot be priced after the fact from its stream. |
| What did the gateway charge against `total_cost_usd`? | Last run: OpenRouter's key `usage` rose $0.060022, which is Haiku 4.5's list price on `modelUsage`'s tokens (2,979 input, 1,783 output, 18,921 cache write, 244,763 cache read); `total_cost_usd` was $0.191134, 3.2 times as much. First run, one turn: $0.0759 against $0.3035, 4.0 times. `--max-budget-usd` holds to Claude Code's figure, so a budget stops a run at a quarter to a third of what it names in OpenRouter's money. |
| What else? | `/api/v1/key` answered from copies that lag one another: one read gave $0.2791 between two of $0.3384, so a reading takes the highest of several, and the run showed in it only some seconds after it ended. A message's `usage` in the stream gave 1 to 7 output tokens, not its final count; `modelUsage` in `result` holds the totals. The session loaded the host's user-level tools beside flai's, 74 in all, so its first turn's prompt was about 59,000 tokens, 49,000 of them read from the cache. Claude Code warned that `claude.ai` connectors are off while an API key or token is set. |

What it settles for the contracts: an agent through OpenRouter runs with the guard and `permission_prompt` as against Anthropic; `total_cost_usd` is not the charge and must not price a story with a provider (ADR-0132); and OpenRouter's spend joins a story only through a key's `usage` read before and after, or a key per story or agent, not per call through `/api/v1/generation`. LiteLLM's half is § Checked against LiteLLM.

Both checks are `scripts/gateway-smoke.sh`, the `gateway` tier of `system-flow.yaml`, and they are the only check that the guard and `permission_prompt` hold through a gateway. They run only when the tier is named, `flai test gateway`, on its `test_schedules` entry while the `manual-tests` host action is on, or from the dashboard's Ops › Tests page ([ADR-0391](../adrs/0391-a-manual-tier-is-run-from-the-dashboard-s-tests-page-and-on-a-schedule-the.md)): no close-out and no merge queue batch runs them since S-0548, because each run spends on the gateway's key and its outcome is the provider's, as a 402 from OpenRouter on 2026-10-31 showed. How to run and schedule them, and what a run spends, is in the [contributors guide](../../docs/contributors/index.md#gateway-checks).

### Checked against LiteLLM

S-0356's `TestGatewayLiteLLM` (`flai/internal/serve/gateway_test.go`) ran on 2026-10-13 with Claude Code 2.1.296 against a local proxy, LiteLLM 1.104.2 (`ghcr.io/berriai/litellm:main-stable`, image `sha256:3d88bd75…`, from `scripts/litellm.sh`), with Postgres behind it for virtual keys and the spend log. It ran as the OpenRouter check runs: the `claude-code` adapter's arguments and environment for a provider whose `base_url` is the proxy's root, `ANTHROPIC_AUTH_TOKEN` a virtual key with a $5 `max_budget`, `flai guard` registered, and `permission_prompt` with auto-approve on. The operator chose not to buy Claude through the proxy (TH-0429): LiteLLM is there to reach other models. So `haiku` resolved to a free OpenRouter model, `nvidia/nemotron-3-super-120b-a12b:free`, and nothing was spent. A free model's run shows what LiteLLM forwards and logs, not how a Claude model behaves behind it, which Anthropic does not support. The figures below are the recorded run's, through `scripts/gateway-smoke.sh`; the runs before it are counted where they differ.

| Question | Unified `/v1/messages`, Anthropic-format deployment | `/anthropic` pass-through |
|----------|-----------------------------------------------------|---------------------------|
| Did the guard and `permission_prompt` work? | Yes. The protected `Write` passed through `permission_prompt`. The sub-agent's `item_edit` came back as `flai guard`'s refusal, the only entry in `permission_denials`, and the story was unchanged. The run ended `success` in 3 turns and 30 s. | Not run: it forwards to Anthropic alone, so a free model cannot stand behind it. It runs with `FLAI_TEST_LITELLM_PASSTHROUGH=1` on a proxy with an upstream Anthropic key. The first run, on 2026-10-12, reached it with a placeholder key: Anthropic answered `401 invalid x-api-key`. |
| Which fields reached the model? | Judged by the features that need them, as for OpenRouter: tool use and `tool_result`, the `flai` MCP server (44 tools), a foreground sub-agent with its own `parent_tool_use_id`, and extended thinking (1,031 thinking tokens) all worked. `system/init` listed no `betas`. Prompt caching cannot be judged on this model: `cacheReadInputTokens` was 185,328 while every message's cache counts were 0. | Not run |
| Did the alias resolve? | Yes. `system/init`, every message, and `modelUsage` named `openrouter-messages/nvidia/nemotron-3-super-120b-a12b:free`. Claude Code printed `[claude-code:unrecognized_model]` and reported `costBasis: "unknown"`. | `claude-haiku-4-5`, Anthropic's own ID, as the pass-through forwards the body untranslated |
| Can the spend log be joined to the session? | Yes. Each of the run's 5 rows in `/spend/logs` has `session_id` equal to `session_id` on `system/init`, and `end_user` holds it too, which suggests it comes from the request's `metadata.user_id`; which header or field LiteLLM reads it from was not looked at. Only the master key reads `/spend/logs`; a virtual key gets 401, and reads its own spend from `/key/info`. The proxy files a key's rows under its SHA-256. | Partly. On 2026-10-12 the row's `session_id` was one LiteLLM made itself; Claude Code's session ID was only in `end_user` |
| What did the gateway charge against `total_cost_usd`? | $0: the key's spend did not move, and every row's `spend` was 0, with the tokens counted (43,436 to 51,613 prompt tokens a call). `total_cost_usd` was $0.297314, Claude Code's own price for a model it does not know. So `--max-budget-usd` holds to a figure that has nothing to do with the bill; the check's default of 1.00 let the run finish, and 0.50 stopped the same model after 3 turns through OpenRouter. | Not run |
| What else? | Through LiteLLM's `openrouter/` provider, which translates to OpenRouter's chat completions, Claude Code stalled in all 4 runs: a request of about 50,000 tokens got no first byte for 5 minutes (`Slow first byte` in Claude Code's debug log). The proxy logged no response for it and no error. Small requests answered, a streamed tool call by `curl` ended correctly with `message_stop`, and the same model through OpenRouter's Anthropic API directly passed. So the deployment that works is `anthropic/<slug>` with `api_base: https://openrouter.ai/api`: Anthropic's format end to end, with LiteLLM keying, logging, and budgeting. On the working deployment, the close-out's run stalled once: the free model's stream took 4 minutes 40 seconds to finish, past the check's 5 minutes. `stream_timeout: 45` on the deployment ends such a stream so that Claude Code retries; three runs after it finished in 22 to 34 seconds. One run's model launched its sub-agent in the background, and one dropped the trailing period of the line it was to write; the check's prompt now asks for the foreground, and the line has no period. | |

What it settles: an agent runs through a LiteLLM proxy with the guard and `permission_prompt` as against Anthropic or OpenRouter. A provider entry names the proxy's root, so its unified `/v1/messages`, with a virtual key carrying a `max_budget`. Its models are served in Anthropic's format: Anthropic's own, or another gateway's Anthropic API, such as `openrouter-messages/<slug>` in `scripts/litellm.sh`, never a deployment LiteLLM translates to chat completions. The pass-through reaches Anthropic alone and gains nothing a provider needs. LiteLLM's spend joins a story by the session ID in `/spend/logs` rows, read with the master key, which a per-call price can come from (ADR-0132); `total_cost_usd` is not the bill here either.

The free model is not fixed. OpenRouter retired `nvidia/nemotron-3-super-120b-a12b:free`, and the proxy answered 404 for it. The check failed after a Claude Code session that showed only `[claude-code:unrecognized_model]`, a warning it also prints on passing runs, so the cause was read wrongly at first (I-0170, I-0171). The default moved to `nvidia/nemotron-3-ultra-550b-a55b:free` (S-0451). Three rules keep a retired model from hiding again (S-0455), and from failing the check while another free model answers (S-0456):

- The check probes its model first. Before the session, the unified case sends one message of one token through the proxy. A model the operator named that is not on the default list is probed alone and never replaced. An answer other than 2xx for it fails the check at once, naming the slug, where it was set, the status and the upstream's message, and how to name another model. On 2026-10-21, with the retired slug set, the check failed at the probe in 0.34 s on OpenRouter's 404. On the default, it passed in 156 s.
- The default is an ordered list of free OpenRouter models, `litellmHaikuDefaults` in `gateway_test.go`, each served as `openrouter-messages/<slug>`: `nvidia/nemotron-3-ultra-550b-a55b:free`, `scripts/litellm.sh`'s default, which stays first; `minimax/minimax-m3.1-flash:free`; and `nvidia/nemotron-3.5-lightning:free`. When `FLAI_TEST_LITELLM_HAIKU` is unset, or names a slug on the list as the key file's default does, the check probes the list in order and runs the session on the first slug the proxy answers 2xx. Any other answer passes a slug over, and the test log says `passed over <slug>: <answer>`; 404 for a retired model, 429, 502, and 403 were seen. A proxy that gives no HTTP answer stops the walk at once and fails the check, pointing at `scripts/litellm.sh status` and `up`. When every slug on the list is refused, the check fails, naming each slug and its answer and how to name another model. It never skips, so a run of the gateway tier cannot pass without the gateway check and nothing saying so (I-0170). On 2026-10-21, with Claude Code 2.1.296, each slug on the list passed the check through `scripts/gateway-smoke.sh`, and the key's spend did not move: nemotron-3-ultra in 146 s, picked from the key file's default; minimax-m3.1-flash in 148 s; nemotron-3.5-lightning in 161 s. With the retired nemotron-3-super put first for one run, the check passed over it on its 404 and passed on nemotron-3-ultra in 148 s. Probed alone, `poolside/laguna-s-2.1:free` and `cohere/north-mini-code:free` answered 200; three other free models answered 502, 429, and 403.
- `scripts/litellm.sh` keeps a model only when the operator chose one. It records `LITELLM_HAIKU_MODEL` in `admin.env` only when it is set, and otherwise writes its current default into `litellm.env` on every `up`. A recorded value on its list of retired defaults is dropped on any run. Before this rule, the first `up` froze the default into `admin.env`, and the host kept the retired slug after the default moved on. On this host, on the operator's word (TH-0547), the fixed `up` dropped the retired slug from `admin.env` and wrote nemotron-3-ultra into `litellm.env`, leaving everything else as it was. The check then passed in 145 s from that file alone, as `flai serve` runs it, with no proxy variables set in the environment.

## Abstractions

What flai needs from any agent, stated without Anthropic's or OpenAI's API in it. Each subsection gives the contract, how each harness in [LiteLLM and OpenRouter](#litellm-and-openrouter) could meet it, and what flai must refuse or degrade when one cannot. Nothing here is built; the shapes are proposals for the epic.

### Harness, provider, and model

A story's `agent` runs three things together today: `harness`, the program that runs the agent loop with its tools and sub-agents; the provider its model calls go to, which is nowhere in flai, since `claude` sends them to Anthropic unless the environment `flai serve` happens to run in says otherwise; and `model`, a name flai passes through unread (`flai/internal/manifest/agent.go`). Over a gateway the three come apart: the same harness, a different provider, and a model name that means something only on that provider (`anthropic/claude-opus-5-5` on LiteLLM, `~anthropic/claude-opus-latest` on OpenRouter).

The split was first built as an agent's `provider` naming an entry of a host-wide `providers` map ([ADR-0129](../adrs/0129-a-story-s-agent-names-a-provider-beside-its-harness-and-model-and-the-providers.md), S-0349). [ADR-0369](../adrs/0369-a-harness-carries-its-own-provider-and-the-host-s-providers-map-the-manifest-s.md) superseded it: a named harness ([ADR-0367](../adrs/0367-a-harness-is-a-named-entry-a-project-keeps-on-the-host-with-a-type-an-enabled.md)) carries its own provider, so choosing the harness is the whole choice of where an agent's calls go. The tables below say how it stands now.

| Thing | What it is | Today | Proposed |
|-------|------------|-------|----------|
| Harness | The program running the loop, its tools, its sub-agents | `agent.harness`, a name `harness.For` knows | Unchanged; more adapters |
| Provider | Where the model calls go: Anthropic direct, a LiteLLM proxy, OpenRouter | The harness's own default | The provider the named harness the agent runs on carries; none means the harness's own default ([ADR-0369](../adrs/0369-a-harness-carries-its-own-provider-and-the-host-s-providers-map-the-manifest-s.md)) |
| Model | The model's name on that provider | `agent.model`, pattern-checked only | Unchanged; its meaning is the provider's |

The harness's entry in the host configuration holds, beside its settings, what it needs to reach the gateway and nothing secret; the provider's name is the harness's:

```yaml
agent:
  harnesses:
    LiteLLM:
      type: claude-code
      api: anthropic-messages      # anthropic-messages | openai-chat | openai-responses
      base_url: http://127.0.0.1:4000
      key_env: LITELLM_VIRTUAL_KEY # the NAME of the variable holding the key; never the key
      spend_key_env: LITELLM_MASTER_KEY # optional: the NAME of the variable of a key that reads the spend log
      models:                      # optional: the harness's aliases on this provider
        haiku: anthropic/claude-haiku-4-5
        sonnet: anthropic/claude-sonnet-5
        opus: anthropic/claude-opus-5-5
```

The key stays in the operator's environment under the name `key_env` gives. `flai serve` reads that variable when it starts the agent and sets the harness's own variable in the child's environment, logging neither; the harness's `Start` record keeps the name, not the value. `flai serve` refuses a start whose harness's provider names a variable that is unset, as it refuses an unknown harness.

Where each piece belongs follows how `Host` works today: the story names, the host says what the name is ([ADR-0038](../adrs/0038-flai-serve-starts-a-story-s-own-agent-through-an-adapter-with-what-the-operator.md)).

| Level | Holds | Why |
|-------|-------|-----|
| Host, `~/.flai/config.json` | `agent.harnesses.<name>`, and a project's under `agent.projects.<root>.harnesses.<name>`: `type`, `program`, `args`, and the provider, `api`, `base_url`, `key_env`, `spend_key_env`, `models`, set with `flai serve agent harness <name>` and `settings.harness`. The `agent.providers` map, `flai serve agent provider`, and `settings.provider` are retired ([ADR-0369](../adrs/0369-a-harness-carries-its-own-provider-and-the-host-s-providers-map-the-manifest-s.md)) | What runs on this host and where its network goes are the operator's; whoever edits a story in the dashboard must not choose them |
| Manifest, `system-flow.yaml` | `agent.harness`, `agent.model`, `agent.config`, `agent.roles`; the same under `planning`, `orchestration`, `analysis`, `digest`. No provider: `agent.provider` and the `providers` override are retired, and `flai check` warns of them (`manifest.provider`, `manifest.providers`) | The project's default, copied into stories ([ADR-0037](../adrs/0037-a-story-carries-its-agent-copied-from-the-project-s-default-when-it-is-made.md)) |
| Story front matter | The same fields; a `provider` left from before ADR-0369 is warned of as `item.agent-provider` and refuses the start | The story's own; changing it restarts a ready story's agent |

An alternative was a `providers` map in the manifest, committed, so a clone carries it. Base URLs are host-bound (`127.0.0.1:4000`) and so is the key's variable name, which is why the host was recommended. ADR-0129 chose the host with a manifest override of the values that are not secrets; ADR-0369 retired the override with the map, since a harness has no manifest half either.

What each adapter derives from the provider of the harness it starts on:

| Harness | Derived from the harness's provider |
|---------|---------------------------------|
| `claude-code` | Requires `api: anthropic-messages`. `ANTHROPIC_BASE_URL=<base_url>`, `ANTHROPIC_AUTH_TOKEN=$<key_env>`, `ANTHROPIC_API_KEY=` set empty, `ANTHROPIC_DEFAULT_OPUS_MODEL`, `ANTHROPIC_DEFAULT_SONNET_MODEL`, `ANTHROPIC_DEFAULT_HAIKU_MODEL`, and `CLAUDE_CODE_SUBAGENT_MODEL` from `models`; `--model <model>`; `--fallback-model` must be a provider name. With no provider, nothing: today's behaviour |
| Codex | Requires `api: openai-chat` or `openai-responses`. `-c model_providers.<name>.base_url=<base_url> -c model_providers.<name>.env_key=<key_env> -c model_providers.<name>.wire_api=chat\|responses -c model_provider=<name> -c model=<model>`; Codex reads the key itself from `env_key`, so flai sets nothing secret |
| OpenCode | Built since S-0945, in `OPENCODE_CONFIG_CONTENT` rather than a file ([ADR-0260](../adrs/0260-the-opencode-adapter-gives-a-story-s-opencode-its-configuration-through-the.md)): `provider.flai-<harness>.npm` from `api` (`@ai-sdk/anthropic`, `@ai-sdk/openai-compatible`, or `@ai-sdk/openai`), `options.baseURL`, `options.apiKey: "{env:<key_env>}"`, a model for each of `models` and the agent's; `--model flai-<harness>/<model>` |
| Goose | `GOOSE_PROVIDER` from `api` and `base_url` (`litellm` with `LITELLM_HOST`, `openrouter`, `openai` with `OPENAI_HOST`, `anthropic` with `ANTHROPIC_HOST`), the provider's key variable set from `$<key_env>`, `GOOSE_MODEL=<model>` |
| `command` | `FLAI_PROVIDER`, the harness's name, `FLAI_PROVIDER_API`, `FLAI_PROVIDER_BASE_URL`, `FLAI_PROVIDER_KEY_ENV`, and `{provider}`, the harness's name, in its arguments; the command reads the key itself |
| flai's own loop | Calls `base_url` in the `api` shape with the key from `$<key_env>` |

### Starting and resuming an agent

The contract is today's `Adapter` with two additions: the provider, and a statement of what the harness can do, so `flai serve` refuses or degrades before a story is started rather than after it fails.

```go
type Adapter interface {
    DefaultHost() Host
    Capabilities() Capabilities      // what flai serve may count on
    Start(req Request, host Host, prov *Provider) (Start, error)
    Reader() usage.Reader            // reads this harness's log; see Usage and cost
}
type Capabilities struct{ Resume, Guard, Permission, RoleModels, StrategicAgents, Cost bool }
```

| Harness | Start | Resume after a thread is answered |
|---------|-------|-----------------------------------|
| Claude Code | `claude -p`, `--session-id <uuid>` flai makes | `--resume <uuid>` (today) |
| Codex | `codex exec "<prompt>"` | `codex exec resume <id>`; the ID comes from the `thread.started` event, so flai reads it from the log rather than choosing it |
| OpenCode | `opencode run --session <id>` | `--session <id>` again, or `--continue` |
| Goose | `goose run -n <name>` | `-r -n <name>` |
| aider | `aider --message` | None |
| flai's loop | Its own session store | Its own |

What a harness without resume loses: `flai serve` starts a fresh session with the answered thread named in the prompt, as `FLAI_ANSWERED` tells the `command` harness today. The agent primes again and has lost its context; the work goes on at a higher cost. Degrade, do not refuse.

### Refusing a sub-agent's write

Today `flai guard` is a hook whose input is Claude Code's JSON ([ADR-0060](../adrs/0060-a-claude-code-pretooluse-hook-flai-guard-refuses-any-sub-agent-s-call-that.md)). The contract is the decision under it: before each tool call, given who calls and what, allow or refuse with a reason.

```go
type Call struct {
    Session  string
    Subagent bool              // a sub-agent's call, not the session's own agent's
    ReadOnly bool              // a sub-agent granted neither Edit nor Write
    Role     string            // FLAI_ROLE: plan, orchestrate, analyze, curate, a role a project defines, or empty
    Kind     CallKind          // Shell, FileWrite, FlaiTool
    Command  string            // Shell: the line, split and judged as today
    Path     string            // FileWrite
    Tool     string            // FlaiTool: the tool's name without the harness's prefix
    Args     map[string]any
}
func Decide(c Call, running SubagentRecord) Verdict
```

`flai guard` keeps one `Decide` and gains one input reader per harness, each mapping the harness's tool names to `Kind`, its sub-agent sign to `Subagent`, and the sub-agent's tools to `ReadOnly`. A read-only sub-agent is refused a `Shell` command that writes a file outside the temporary folder, judged from the split line as `git` and `flai` commands are ([ADR-0141](../adrs/0141-flai-guard-refuses-a-read-only-sub-agent-a-shell-command-that-writes-a-file.md)). In Claude Code, `ReadOnly` comes from `agent_type`: the definition's `tools` line, or the built-in `Explore` and `Plan`.

| Harness | Hook | Sub-agent sign | Registration |
|---------|------|----------------|--------------|
| Claude Code | `PreToolUse`, exit 2 | `agent_id` | `.claude/settings.json` (today) |
| Codex | `PreToolUse`, exit 2 or `permissionDecision: deny` | None in the input; a record from `SubagentStart` and `SubagentStop`, as ADR-0092 keeps, **to check** | `.codex/hooks.json`; needs hook trust, `--dangerously-bypass-hook-trust` or a managed hook |
| OpenCode | A plugin's `tool.execute.before` throws | The calling session's `parentID`, which the plugin reads (S-0406; built in S-0407) | `.opencode/plugins/flai-guard.js`, which runs `flai guard --harness opencode` |
| Goose | `PreToolUse` in `hooks.json`, exit 2 or `decision: block` | None; every call looks like the agent's own | `.agents/plugins/flai/hooks/hooks.json` |
| aider | None | | |
| flai's loop | `Decide` called before each tool | The loop knows | None |

A second line the hook does not need: `flai mcp` could refuse a sub-agent itself if it knew the caller. It does not: a sub-agent shares its parent's MCP connection in every harness above. Shell and file writes never reach flai at all. The hook, or the loop, is the only place.

What a harness without a hook loses: flai cannot tell a sub-agent's write from the agent's. The story's agent may run; its roles may not. Refuse a role on such a harness, as a role on another harness is refused today, unless the operator sets `agent.harnesses.<name>.guard: none` on the host and takes the risk. Goose, until its hooks carry a sub-agent sign, is such a harness.

### Asking the owner before a protected write

Today Claude Code calls `permission_prompt` as its permission handler ([ADR-0086](../adrs/0086-flai-serve-gives-a-claude-code-agent-flai-s-permission-prompt-as-its-permission.md)). The contract: when the policy says ask, hold the call, put the question to the story's owner or the project's owner on a thread ([ADR-0097](../adrs/0097-permission-prompt-takes-an-answer-from-the-story-s-owner-or-the-project-s-owner.md)), and answer allow or deny within a bound ([ADR-0124](../adrs/0124-permission-prompt-holds-a-write-at-most-four-minutes-then-refuses-it-and-leaves.md)); operations `Ask(call) (allow|deny, reason)` and the bound.

| Harness | Way to ask | Bound |
|---------|------------|-------|
| Claude Code | `--permission-prompt-tool` (today), or the `PreToolUse` hook holding the call | Below the MCP tool-call timeout: four minutes over stdio, 45 seconds over HTTP ([ADR-0215](../adrs/0215-permission-prompt-holds-a-write-at-most-four-minutes-over-stdio-and-at-most-45.md)), whatever `timeout` the MCP file names ([ADR-0258](../adrs/0258-the-mcp-file-flai-writes-for-its-http-server-names-a-per-server-timeout-of.md)); a hook's own timeout |
| Codex | No external approver. A `PreToolUse` hook that holds the call and returns `allow` or `deny` itself: `flai guard --ask` | The hook timeout, **to check** |
| OpenCode | A plugin's `tool.execute.before` awaiting the answer | **To check** |
| Goose | A `PreToolUse` hook that holds | **To check** |
| flai's loop | `Ask` called by the loop | flai's own |

The common form is the guard holding the call and asking, with the MCP tool as Claude Code's variant of it. The four-minute bound becomes the harness's. The protected list stays flai's policy (`flai/internal/protected/protected.go`) and grows one entry per harness: the files that change what the harness's agent may do, `.codex/`, `.opencode/`, `.agents/plugins/`, `AGENTS.md`, beside `.claude/` and `.mcp.json`.

What a harness without a hook loses: a protected write is denied outright by the harness's own permission map, or allowed outright under its `--auto` or `danger-full-access`. Refuse to start a story's agent on such a harness unless `auto-approve` is on for the project or the host's arguments deny those paths in the harness's own vocabulary; say which in the refusal.

The answer counts only if its author is the owner (ADR-0097), and the author is what the writing command names. Under Claude Code, the guard refuses a story's agent a flai call naming another author or session ([ADR-0143](../adrs/0143-flai-guard-refuses-a-story-s-agent-the-planner-and-the-analyzer-a-call-that.md)), so the agent cannot answer its own thread as the owner. Two ways remain open: the story's own agent writing the thread file through the shell, and a call to the HTTP MCP server with another `X-Flai-Agent`. A harness without a hook has no such check.

### A model per sub-agent role

The contract is [ADR-0065](../adrs/0065-a-story-s-agent-carries-a-model-per-sub-agent-role-and-claude-code-runs-each.md)'s: `roles.<role>.model` laid over the role's definition, on the story's provider. A role's model is a name on that provider; the provider's `models` aliases resolve `haiku` and `sonnet`.

| Harness | How the role's model reaches it | Per role |
|---------|-------------------------------|----------|
| Claude Code | `--agents` JSON with `model` (today) | Yes |
| Codex | A TOML definition with `model`, written to `.codex/agents/<role>.toml` in the worktree, or a `CODEX_HOME` flai prepares; `-c agents.default_subagent_model` for the rest | Yes, **to check** |
| OpenCode | `agent.<role>.model` in the generated configuration | Yes |
| Goose | `GOOSE_SUBAGENT_MODEL`, one for every sub-agent; a recipe per role for more | One model for all roles |
| flai's loop | A nested loop with its own model | Yes |

What a harness without it loses: the role's model is ignored. Refuse the start when a story's role names a model the harness cannot honour, as today, rather than run the story on a model the story did not name.

### Definitions and the instructions file

A role definition is a name, a description, a prompt, a tool allowlist, and a model. Today the five live in `.claude/agents/` in Claude Code's format and vocabulary. Options:

| Option | Source | Cost |
|--------|--------|------|
| 1 | Keep `.claude/agents/*.md` as the source; each adapter translates at start into its own format (`--agents` JSON, `.codex/agents/*.toml`, OpenCode `agent.<name>`), with a tool-name table per harness (`Read`, `Grep`, `Glob`, `Bash`, `mcp__flai__*` to each harness's names) | One table per harness; the files stay where Claude Code reads them unchanged |
| 2 | Move the source to a neutral folder in the template and generate each harness's files with `flai upgrade` | A new folder in every project; `.claude/agents/` becomes generated and must not be hand-edited |
| 3 | A hand-kept copy per harness | Three copies that drift |

The instructions file: Codex, OpenCode, and Goose read `AGENTS.md`, and Codex (`project_doc_fallback_filenames`) and Goose (`CONTEXT_FILE_NAMES`) can be told to read `CLAUDE.md`; OpenCode falls back to it on its own. Keep `CLAUDE.md` the map and point each harness at it from the adapter, as [agent-context.md](agent-context.md) already leans; add `AGENTS.md` only if a harness that cannot be pointed is adopted.

What a harness without definitions loses: no roles, and the strategic agents run from flai's `Prompt` alone, which already carries the role (`FLAI_ROLE`), without the definition's tool allowlist. Refuse roles; let a strategic agent run only where the guard holds it to its role.

### Usage and cost

The contract is a reader per harness producing neutral events the measurement in `flai/internal/usage` already works from, and a source of price.

```go
type Reader interface{ Read(line []byte) (Event, bool) }
type Event struct {
    Kind       EventKind // SessionStart, Call, ToolResult, End
    Session    string
    Model      string
    Tokens     Tokens    // In, Out, CacheRead, CacheWrite
    CostUSD    *float64  // nil when the harness reports none
    ParentCall string    // the call that started this sub-agent; empty for the agent's own
    Tool, Description string
}
```

| Harness | Tokens per call | Per model | Cost | Sub-agent attribution |
|---------|-----------------|-----------|------|-----------------------|
| Claude Code | yes | yes | its own estimate from Anthropic's prices | `parent_tool_use_id` |
| Codex | `turn.completed` | no | none | **To check** |
| OpenCode | `step_finish` | **to check** | its own table, **to check** | **To check** |
| Goose | session store, `stream-json` **to check** | no | none | none |
| flai's loop | yes | yes | the gateway's | the loop's own |

Where a price comes from when the log gives none, or gives an estimate from the wrong price list:

| Source | How | Fits |
|--------|-----|------|
| The harness | `total_cost_usd`, OpenCode's `cost` | Today's `result`; wrong over a gateway |
| The gateway, per call | LiteLLM `x-litellm-response-cost`; OpenRouter `usage.cost` | Only flai's own loop sees the response |
| The gateway, after the fact | LiteLLM `/spend/logs` by virtual key; OpenRouter `/api/v1/key` | A key per project, or per agent, joins spend to a story: a `spend` reader per provider `api`; per-call joining needs the gateway to keep a session tag, LiteLLM's reading of `x-claude-code-session-id` **to check**. OpenRouter's `/api/v1/generation` takes its own generation ID, which Claude Code's stream does not carry (§ Checked against OpenRouter) |
| A price table | LiteLLM's public model cost map, or flai's own | ADR-0051 chose measured over tabulated; a table dates |
| Estimated | `Rates` from reported totals (today) | Nothing to rate when no run ever reported a cost |

Recommended: tokens and attribution from the harness's reader; cost from the gateway's spend log when the story's run went through a provider, since [ADR-0369](../adrs/0369-a-harness-carries-its-own-provider-and-the-host-s-providers-map-the-manifest-s.md) its harness's, from the harness when it has none, estimated otherwise, with the source named on the item's `usage` (`priced_by: harness | gateway | estimate`). That changes `design/system/metrics.md` and needs an ADR. What a harness that logs tokens only loses: cost stays estimated, marked so as today, and nothing when no rate exists.

### Settings each option adds

| Option | Host | Manifest and story | Also |
|--------|------|--------------------|------|
| All | `agent.harnesses.<name>.api`, `.base_url`, `.key_env`, `.spend_key_env`, `.models.<alias>`, `.guard` ([ADR-0369](../adrs/0369-a-harness-carries-its-own-provider-and-the-host-s-providers-map-the-manifest-s.md); first built as `agent.providers.<name>`, now retired) | None: an agent names the harness, which carries the provider (first built as `agent.provider`, now retired) | `settings.harness` in the host API; the Harnesses settings page (first built as `settings.provider` and a Providers section, now gone) |
| A, Claude Code over a gateway | None more | `fallback_model` and role models as provider names | |
| B, Codex | `agent.harnesses.codex.program` (default `codex`), `.args` (default sandbox and approval policy) | `config` keys the adapter takes, such as `reasoning_effort` | `.codex/hooks.json` in the template |
| C, OpenCode | `agent.harnesses.opencode.program`, `.args` | `config` keys | `.opencode/plugins/flai-guard.js` in the template |
| D, Goose | `agent.harnesses.goose.program`, `.args` | `config` keys | `.agents/plugins/flai/hooks/hooks.json` in the template |
| E, flai's loop | Tool and turn limits | `config` keys | New dependencies in `design/tech/` |

No key is stored anywhere: `key_env` is a name. Documentation each changes: `docs/operators/settings.md`, one row per key, and its test `TestSettingsIndexIsComplete` in `flai/cmd/settings_doc_test.go`; `docs/operators/index.md` under authentication, naming the key variable; `docs/users/flai.md`, "Starting an agent", "Sub-agents", and "Writes to paths Claude Code protects", the last renamed; `docs/users/flai-reference.md` through `make flai-reference`; `design/system/flai-cli.md`.

### Options compared

| Option | Met now | Partial | To build | Effort | Unlocks | Risk | ADRs |
|--------|---------|---------|----------|--------|---------|------|------|
| A, Claude Code over a gateway | Start, resume, guard, permission, roles, definitions | Cost (estimate, not the bill) | Provider split; gateway spend reader | Small | Self-hosted LiteLLM in front of Anthropic, Bedrock, Vertex; OpenRouter credits; one key per project | Beta headers dropped by LiteLLM's unified endpoint; Claude models only | Refines 0037, 0038, 0051 |
| B, Codex CLI | Start, resume, roles, MCP | Guard (sub-agent sign), cost (tokens only) | Adapter, JSONL reader, hooks.json, hold-and-ask in the guard, TOML definitions, hook trust | Medium | OpenAI models and anything OpenAI-shaped through either gateway, self-hosted included | Hook trust in headless runs; `ask` with no approver | Refines 0060, 0065, 0086, 0092, 0106, 0124 |
| C, OpenCode | Start, resume, roles, MCP, cost | Guard (plugin), permission | Adapter, JSONL reader, plugin, definitions | Medium | Any model either gateway serves | Plugin API stability; sub-agent sign unknown (since found: the session's `parentID`, S-0406) | As B |
| D, Goose | Start, resume, MCP | Roles (one model), guard (no sub-agent sign), cost (tokens) | Adapter, reader, hooks, provider mapping | Medium | Both gateways natively | No sub-agent sign: roles refused | As B, and 0071 |
| E, flai's loop | None | | Everything: MCP client, tool loop, session store, compaction, guard as a function, nested loops, pricing | Large | Any model, any API, exact gateway cost per call | Rebuilds a harness; loses Claude Code's prompt, caching, tools | Supersedes 0060 and 0086 for its own harness |

### Recommendation

Build in this order:

1. **A spike story first**: run `claude -p` with the adapter's own arguments through LiteLLM's unified `/v1/messages`, its `/anthropic` pass-through, and OpenRouter's `/api/v1/messages`, with `permission_prompt` and `flai guard` on, as `claudecheck.go` already does against Anthropic. It settles the beta-header question, what `total_cost_usd` says against the gateway's spend log, and whether the aliases resolve. One or two days; every later story depends on its answers.
2. **A, the provider split and Claude Code over a gateway.** The smallest change that reaches both gateways, and every concern stays met. It adds `providers` on the host, `agent.provider` on the manifest and story, the environment the adapter derives, and a `spend` reader per gateway API. Claude models only, which is what every project runs today.
3. **The neutral contracts, inside A**: `Capabilities`, `Reader`, `Call` and `Decide`, the guard's hold-and-ask, and the protected list per harness. They cost little while one adapter exists and make the next one an adapter, not a rewrite.
4. **B, Codex CLI.** The harness nearest Claude Code in shape: headless exec and resume, `PreToolUse` with `SubagentStart` and `SubagentStop`, MCP in configuration, sub-agent definitions with a model. It unlocks every OpenAI-shaped model either gateway serves, self-hosted ones included. Its open items, hook trust and the sub-agent sign, are checked in its first story.
5. **C, OpenCode**, if a second non-Anthropic harness is wanted; it reports cost and reads `CLAUDE.md`, but its guard is a plugin and its permission handling is less known.
6. **Not now**: D, Goose, until its hooks can tell a sub-agent's call, since without that no role may run; E, flai's own loop, which rebuilds what every harness gives and is justified only if B and C cannot hold the guard.

What the recommendation does to the current ADRs:

| ADR | Fate | Why |
|-----|------|-----|
| [0037](../adrs/0037-a-story-carries-its-agent-copied-from-the-project-s-default-when-it-is-made.md) | Refined | `agent` gains `provider`; the copy and merge rules stand |
| [0038](../adrs/0038-flai-serve-starts-a-story-s-own-agent-through-an-adapter-with-what-the-operator.md) | Refined | The host gains `providers` beside `harnesses`; adapters declare capabilities; what runs stays the operator's |
| [0051](../adrs/0051-work-items-record-the-tokens-and-cost-their-agents-spent-measured-from-the.md) | Refined | Cost may be read from the gateway's spend log; `usage` names its price source; still measured, never tabulated |
| [0059](../adrs/0059-a-story-s-agent-hands-search-test-runs-and-verification-to-an-explorer-and-a.md) | Untouched | The roles and their work are the same on any harness |
| [0060](../adrs/0060-a-claude-code-pretooluse-hook-flai-guard-refuses-any-sub-agent-s-call-that.md) | Refined by A and B; superseded by E for its harness | The policy stands; the input shapes and registrations multiply; a loop calls `Decide` with no hook |
| [0065](../adrs/0065-a-story-s-agent-carries-a-model-per-sub-agent-role-and-claude-code-runs-each.md) | Refined | Each adapter lays the role's model over the definition in its own format; a role's model is a provider name |
| [0071](../adrs/0071-a-task-s-usage-is-the-calls-of-the-sub-agents-started-for-it-and-an-even-share.md) | Untouched by A and B; refined by D | Attribution needs a parent call and the task's ID in the sub-agent's start; Goose has neither |
| [0086](../adrs/0086-flai-serve-gives-a-claude-code-agent-flai-s-permission-prompt-as-its-permission.md) | Refined | The MCP permission tool becomes Claude Code's form of the guard's hold-and-ask |
| [0092](../adrs/0092-a-story-s-agent-waits-for-a-sub-agent-by-launching-it-in-the-foreground-and.md) | Refined by B | The running-sub-agent record comes from each harness's start and stop events |
| [0097](../adrs/0097-permission-prompt-takes-an-answer-from-the-story-s-owner-or-the-project-s-owner.md) | Untouched | Who answers does not depend on the harness |
| [0102](../adrs/0102-while-auto-approve-is-off-flai-guard-refuses-a-story-s-sub-agent-a-write-to-a.md) | Untouched | The rule applies through whichever guard runs |
| [0105](../adrs/0105-a-story-s-empty-wakes-the-wait-for-events-calls-of-its-agents-that-timed-out.md) | Untouched | An empty wake is a tool name and a result, both in the neutral event |
| [0106](../adrs/0106-a-story-whose-branch-changes-a-path-claude-code-protects-is-accepted-by-the.md) | Refined | The protected list becomes flai's, with each harness's own files in it |
| [0116](../adrs/0116-when-flai-measures-a-story-s-usage-from-its-logs-it-classifies-each-turn-of-the.md) | Untouched | Turn classes come from tool names and shell commands the reader maps |
| [0124](../adrs/0124-permission-prompt-holds-a-write-at-most-four-minutes-then-refuses-it-and-leaves.md) | Refined | The bound is Claude Code's MCP idle timeout; each harness has its own |
| [0082](../adrs/0082-flai-serve-starts-the-planner-for-an-epic-or-a-story-behind-the-plan-host.md), [0087](../adrs/0087-flai-serve-runs-one-orchestrator-per-project-behind-the-orchestrate-host-action.md), [0099](../adrs/0099-the-analyzer-runs-behind-the-analyze-host-action-and-writes-one-report-under.md) | Untouched by A; refined by B and C | A strategic agent is started from its definition with `--agent`; Codex's and OpenCode's equivalents are **to check** |
| [0108](../adrs/0108-flai-serve-restarts-a-story-s-agent-that-ended-with-its-story-in-progress-up-to.md), [0064](../adrs/0064-a-story-in-ready-or-in-progress-with-no-agent-run-on-this-host-is-started-here.md) | Untouched | Restarts and begun-elsewhere starts are about outcomes, not harnesses |

Questions only the operator can answer, each with the recommended answer first:

1. **The split.** Add `provider` beside `harness` and `model`, with the `providers` map on the host; or put `providers` in the manifest with a host override. Recommended: the host, as `harnesses` is.
2. **Which adapters, in what order.** Recommended: the spike, then A with the neutral contracts, then B; C on demand; D and E not now.
3. **A harness without a guard hook or a permission handler.** May it run a story's agent, and with what limits? Recommended: the story's agent may run, its roles may not, unless `agent.harnesses.<name>.guard: none` is set on the host; a protected write on such a harness is refused unless `auto-approve` is on.
4. **Cost when a harness logs none.** The gateway's spend log, a price table, or an estimate. Recommended: the gateway's spend log per provider, keyed by a virtual key per project, named on `usage` as its source; a price table is not added.
5. **A paid trial before the epic.** The spike needs a LiteLLM proxy, free, and an OpenRouter key with a few dollars of credit. Recommended: yes, both, in the spike story.

## Decision

The five questions at the end of [Recommendation](#recommendation) were put to the operator on TH-0368 on 2026-10-08, recommendation first, and answered the same day. The first four are recorded as accepted ADRs; the fifth, the paid trial, is spend and is recorded in the epic.

| Question | Answer | ADR |
|----------|--------|-----|
| 1, the harness, provider, and model split | As recommended, `providers` on the host, and a project may override in its manifest the values of an entry that are not secrets: `api`, `base_url`, `models`; `key_env` stays the host's | [ADR-0129](../adrs/0129-a-story-s-agent-names-a-provider-beside-its-harness-and-model-and-the-providers.md) |
| 2, which adapters, in what order | Option A: the provider split and Claude Code over a gateway, with the neutral contracts. Codex CLI, OpenCode, Goose, and a loop of flai's own are not chosen; the spike's checks are the first story's work inside A | [ADR-0130](../adrs/0130-every-harness-meets-flai-through-neutral-contracts-an-adapter-s-capabilities-a.md) |
| 3, a harness without a guard hook or a permission handler | As recommended | [ADR-0131](../adrs/0131-a-harness-without-a-guard-hook-runs-a-story-s-agent-but-none-of-its-roles.md) |
| 4, where a story's cost comes from | Yes: the gateway's spend log, `priced_by` on `usage` | [ADR-0132](../adrs/0132-a-story-s-cost-comes-from-its-provider-s-spend-log-when-it-has-a-provider-from.md) |
| 5, a paid trial | Begin with OpenRouter. Its integration and smoke tests run only where an OpenRouter key is configured, and do nothing where it is not, so that no close-out and no CI run without the key fails for want of it | none; the epic's criteria |

The answer to question 1 is history: [ADR-0369](../adrs/0369-a-harness-carries-its-own-provider-and-the-host-s-providers-map-the-manifest-s.md) superseded ADR-0129 on 2026-12-12. A named harness carries its own provider; the host's `providers` map, the manifest's override, an agent's `provider`, `flai serve agent provider`, and `settings.provider` are retired, and `flai check` warns of each that a file still holds.

What the answer to question 2 leaves of the recommendation: the epic builds A alone. The two facts the spike was to settle, whether each gateway forwards what Claude Code sends and what the gateway's spend log says beside `total_cost_usd`, are checked by the epic's first story against OpenRouter, with the key the operator configures, before the contracts are fixed; LiteLLM follows OpenRouter. ADR-0130's contracts are built inside the Claude Code adapter, and Codex CLI stays the harness the finding recommends when a non-Claude model is wanted, as a later epic.

## Epic

E-0019, Agent adapters for LiteLLM and OpenRouter, in `wip/kanban/epics`, carries the outcome as acceptance criteria, one per decision above, the operator's answers in its notes, and no stories: the planner drafts them from this document. The planner reads first, in this order:

1. [Abstractions](#abstractions), for the harness, provider, and model split, the contract per concern, and the settings each adds, then [Decision](#decision) for what was chosen.
2. [ADR-0129](../adrs/0129-a-story-s-agent-names-a-provider-beside-its-harness-and-model-and-the-providers.md), [ADR-0130](../adrs/0130-every-harness-meets-flai-through-neutral-contracts-an-adapter-s-capabilities-a.md), [ADR-0131](../adrs/0131-a-harness-without-a-guard-hook-runs-a-story-s-agent-but-none-of-its-roles.md), and [ADR-0132](../adrs/0132-a-story-s-cost-comes-from-its-provider-s-spend-log-when-it-has-a-provider-from.md).
3. The two gateway subsections of [LiteLLM and OpenRouter](#litellm-and-openrouter) and its list of what the documentation does not settle, which the epic's first story checks against OpenRouter.
4. [Today](#today), for the code each concern lives in: `flai/internal/harness/adapters.go`, `flai/internal/guard/guard.go`, `flai/internal/mcpserver/permission.go`, `flai/internal/usage/log.go`, `flai/internal/manifest/agent.go`, `flai/internal/protected/protected.go`.

The order the epic builds in: the provider split and OpenRouter, the first story settling the open checks; the neutral contracts inside the Claude Code adapter; LiteLLM; cost from the spend log and `priced_by`; documentation and the template with each story. Codex CLI, OpenCode, Goose, and a loop of flai's own are not in E-0019.
