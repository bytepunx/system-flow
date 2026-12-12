---
id: ADR-0373
title: "The operator's assistant is a built-in role behind the assistant host action whose conversations flai keeps in flai serve's state folder and whose every message runs one turn, resuming the conversation's harness session, under a per-run MCP credential served as the operator's own session is"
status: accepted
date: 2026-12-12
supersedes: []
superseded_by: []
refines: [ADR-0207, ADR-0250, ADR-0348]
---

# ADR-0373 The operator's assistant is a built-in role behind the assistant host action whose conversations flai keeps in flai serve's state folder and whose every message runs one turn, resuming the conversation's harness session, under a per-run MCP credential served as the operator's own session is

## Context

The operator sometimes wants to ask about a project, or to talk an idea through before it is a project, an epic, or a story, with an agent wired to the project's MCP server. Today that means starting a Claude Code or Claude Desktop session by hand with `flai mcp token`. E-0038 asks for it as an agent flai runs: the assistant. TH-1458's assumption 5, which the operator took by finalizing S-0953, settles its shape: a built-in role behind a new `assistant` host action, off by default, with conversations in `flai serve`'s state folder and turns that run with the operator's permissions under a per-run credential.

The four built-in roles each start for a reason and end ([ADR-0207](0207-a-strategic-role-is-a-markdown-file-under-design-workflows-roles-whose-front.md), [ADR-0250](0250-a-role-file-s-start-prompt-is-a-text-template-in-its-front-matter-s-start-field.md)). The assistant differs in three ways. It answers a person, one message at a time, so a run is one turn of a conversation. It keeps what was said between turns, so its runs resume a harness session. And what it is asked about is the operator's business, so its conversations are not committed and no agent reads them.

## Decision

**The operator's assistant is a built-in role behind the `assistant` host action whose conversations flai keeps in flai serve's state folder and whose every message runs one turn, resuming the conversation's harness session, under a per-run MCP credential served as the operator's own session is.** This refines ADR-0207 and ADR-0250 for a fifth built-in role, and ADR-0348 for a run that no `flai serve` look starts.

### 1. The role file

- The assistant is the built-in role `assistant`, verb `assist`, with the role file `design/workflows/roles/assistant.md`. flai carries its baseline, the template ships it, and this repository keeps a copy; the baseline test keeps the three equal, as it keeps the other four.
- Its front matter names `action: assistant`, `trigger: [asked]`, `item: none`, `works_story: false`, and `charge: none`. It has no `start`: a turn's prompt is the operator's message, word for word.
- Its body is its harness definition's prompt, as ADR-0207 § 4 has it. The project's text below the marker is added to that prompt, as for every role file, and `flai upgrade` keeps it while it replaces the baseline above the marker (ADR-0207 § 8). That text is the project's prompt.
- The baseline says how the assistant works: it answers from the project's documents and work items through the flai MCP tools, says where each answer comes from, and asks before any write the operator did not ask for.

### 2. Its agent and its host action

- The manifest's `assistant.agent` is its agent: a harness by name, a model, options, and `enabled` ([ADR-0372](0372-an-agent-names-a-project-harness-by-its-name-an-adapter-type-still-resolving.md)), over the project's default agent, set through `flai manifest set` like the other built-in roles' blocks. It is one of the project's agents, listed with them and counted in its harness's `used_by`.
- `assistant` is a host action, off by default like every host action. A turn is refused, saying which, while the action is off for the project or while `assistant.agent` has `enabled: false`.

### 3. Conversations

- A conversation is one JSON file, `assistant/<project key>/<id>.json`, in `flai serve`'s state folder (`~/.flai/serve` beside the operator's configuration). That folder is outside every repository, no container mounts it ([ADR-0348](0348-the-http-mcp-server-knows-a-caller-by-a-credential-flai-serve-makes-for-each.md)), and its files are the operator's alone, mode 0600 in folders of mode 0700. Only the operator's flai reads them: the shell's `flai assistant`, and the dashboard through host methods of its own.
- It holds its id, a title made from its first message, its messages in order, each with its author (`operator`, `assistant`, or `flai` for a turn that failed), its text, and its time, the harness session its turns resume, when the operator last read it, and whether a turn runs.
- Each write is atomic and made under the conversation's own lock. Deleting a conversation removes its file from the host; there is no copy elsewhere.

### 4. A turn

- Each message the operator sends appends the message and runs one turn of the assistant: its harness and model from `assistant.agent`, its definition from its role file, and the message as its prompt. The first turn starts the harness session flai names, `--session-id` on claude-code; every later turn resumes it, `--resume`.
- The process that takes the message runs the turn as its child and waits for it: the shell's `flai assistant send`, and `flai serve`'s own process for the dashboard. The run is recorded in `agents.json` under the project's `assistant` runs, by conversation, with its credential's hash, its process, and its log in `flai serve`'s `agents` folder. When the process ends, the taker appends the turn's final text as the assistant's message, or a `flai` message naming the log when the turn failed, records the session, and records the run's end.
- One turn runs per conversation at a time. A message sent while one runs waits for it, holding the conversation's turn lock, and is appended once that turn has ended, so the conversation stays in the order it was said.

### 5. Credential and permissions

- Every turn reaches the project's HTTP MCP server, on any harness, with a credential `flai` makes for it and records by its hash on the run, as ADR-0348 § 1 does for a run `flai serve` starts. claude-code on the host is given the server in an MCP file under the run's cache folder that names the credential's variable, never the credential. A turn refuses to start while the project's HTTP MCP server is not running, saying so.
- The server knows the bound caller as its run's agent, `assistant-<conversation>`, and serves it as it serves the operator's own session started with `flai mcp token`: every tool, no orchestrator role, and no `auto-approve` (ADR-0348 § 4 and § 5). That is the operator's permissions.
- `flai guard` holds the turn, `FLAI_ROLE=assist`, to its role file, as it holds the curator: the MCP tools and `flai` commands it names, no file edits, and none of what it refuses every session `flai serve` starts, such as writing the host configuration or turning a host action on ([ADR-0220](0220-flai-guard-refuses-every-sub-agent-and-every-session-flai-serve-started-the.md)).

## Consequences

- The operator talks to a project's assistant from a shell with `flai assistant list`, `show`, `send`, and `delete`. The dashboard's methods, its live notices, and its pages are built on this store and this turn.
- A project changes what its assistant knows and how it answers with text below the marker of its role file, kept across upgrades, with no flai release.
- Conversations never reach the repository, a commit, an agent's pack, or a container. A host that is lost loses them, and the backup runbook covers `flai serve`'s state folder.
- A turn needs the project's HTTP MCP server, which `flai host` runs for every project `flai serve` serves.
- The reply is appended when the turn ends, not as it is written. Live notices of a turn are the dashboard's, through `flai serve`.

## Alternatives considered

- **Conversations in the repository**, such as under `wip/`. They would be versioned and visible to agents, but what the operator asks is theirs, not the project's history, and every agent's pack and container would carry it. Rejected.
- **A turn as a run `flai serve` starts on a request file**, as the close-out job is. It would centralise runs, but the shell would wait on a second process for every message and a turn could not run with `flai serve` down. The taker runs it; `flai serve` takes the dashboard's messages in its own process.
- **claude-code over stdio with no credential**, as the other roles run on the host. The stdio server would serve the turn as whatever name it claims; a per-run credential binds the turn to its run and ends with it.
- **A defined role in a project's own role file.** It would need no flai change, but the operator asked for the assistant in every project, and a defined role takes no conversation or session.
