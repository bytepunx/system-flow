---
id: ADR-0413
title: "The HTTP MCP server judges each tool call of a run's caller with flai guard's rules, as the role flai serve recorded on the run, before the tool runs"
status: accepted
date: 2026-12-30
supersedes: []
superseded_by: []
refines: [ADR-0207, ADR-0247, ADR-0348, ADR-0373]
topics: [mcp, security]
---

# ADR-0413 The HTTP MCP server judges each tool call of a run's caller with flai guard's rules, as the role flai serve recorded on the run, before the tool runs

## Context

A strategic role is held to the tools its role file lists ([ADR-0207](0207-a-strategic-role-is-a-markdown-file-under-design-workflows-roles-whose-front.md) §5) by two things: its harness definition, and `flai guard`, a hook on the harness's own tool calls. Neither sees a request the role's shell sends.

A run that reaches flai over HTTP holds a credential of its own in `FLAI_MCP_TOKEN` ([ADR-0348](0348-the-http-mcp-server-knows-a-caller-by-a-credential-flai-serve-makes-for-each.md)). The server knows from it which run calls. It does not ask what that run's role may call: it registers every tool for every caller, and tests the role only in `accept`, `resolve`, `queue_add`, `release_publish`, and a few writes of work items. So a planner, an analyzer, a curator, a role a project defines, or a turn of the operator's assistant whose shell sends a request with its own credential reaches `item_edit`, `item_move`, `thread_resolve`, or `story_start`. Text in a document the agent reads could steer it there. `release_publish` is served to the assistant on the guard's word alone, so a request from its shell passes no check of `publish_repos`. [I-0478](../issues/I-0478-the-http-mcp-server-registers-every-tool-for-every-bound-caller-and-gates-only.md) records this, reported by the analyses of 2026-12-14 and 2026-12-21.

What decides a call exists already. `guard.Decide` takes a call in no harness's terms ([ADR-0130](0130-every-harness-meets-flai-through-neutral-contracts-an-adapter-s-capabilities-a.md)) and reads the role file, its conditions, and the operator's settings. The question is where the server asks it, with what, and what is left when it has.

## Decision

**The HTTP MCP server judges each tool call of a run's caller with flai guard's rules, as the role flai serve recorded on the run, before the tool runs.** This refines ADR-0348 §4 and §5, ADR-0207 §5, ADR-0247's mounts, and [ADR-0373](0373-the-operator-s-assistant-is-a-built-in-role-behind-the-assistant-host-action.md) §5, whose assistant is no longer served every tool.

1. **The gate.** The server judges every `tools/call` of a bound caller with `guard.Decide`, given the tool's name and its arguments, before the tool runs. A refusal is a tool error with the guard's words, and the tool never runs. Both the hook and the server read a call's arguments with one function, so that they decide alike. The checks the tools make themselves stay.
2. **What it reads, and when.** All of it is read at each call, since the server is kept per caller's name and outlives a change.

   | What | From |
   |------|------|
   | The role, the item, the story, and the session | The run's record in `agents.json`, never the request |
   | What the operator allowed the assistant for one message | The turn's record, where the names are written when the turn starts |
   | The role file, the role's permissions, and the workflow | The main checkout |

   A story's agent has no role and is judged as the guard judges it: it keeps its tools, and is refused those the guard refuses it, such as `shared_paths_edit`.
3. **What passes unjudged.** `permission_prompt`, which the harness calls and no role file lists: it grants nothing by itself and asks the operator. And every method that is no tool call, such as listing the tools or reading a document.
4. **A run it cannot judge.** When the state names no live run for the caller, or more than one, or the project cannot be read, the caller keeps the reads every sub-agent has (`guard.MCPReads`) and every other tool is refused, saying why. A role file that does not parse does the same, as it does in the hook.
5. **Sub-agents.** A sub-agent holds its session's credential, so the server judges it as its session: it cannot tell the two apart. The hook still holds a sub-agent's own tool calls to its narrower rules. For a call its shell sends, `flai guard` refuses the shell line (6). A role's sub-agent loses `adr_new` over HTTP, which the hook lets every sub-agent call, unless the role's file lists it: no role writes an ADR, and none hands one to a sub-agent. A story's agent's sub-agents keep it.
6. **The shell line.** `flai guard` refuses every sub-agent, and every session held to a role file, a shell line that takes the bearer: one that expands `FLAI_MCP_TOKEN` or prints it, or has a command read `.flai-cache/mcp.token`. No role file and no permission opens it. A line that only searches for either name passes.
7. **The project's token.** Its caller stays unbound and unjudged (ADR-0348 §4): it is the session the operator starts by hand. In a strategic agent's container a mount keeps a role from presenting it; on the host only the guard's rule in 6 stands in the way, and it reads shell lines alone. The mount: `/dev/null` is mounted read-only over the main checkout's `.flai-cache/mcp.token`, as ADR-0281 mounts `.git/config` read-only, so the container holds no copy to read. `flai serve` makes the file, empty, when it is missing, since docker would make it the root user's; the server writes its token into an empty file.
8. **Stdio and the folder server are unchanged.** Over stdio the server is the caller's own child, with the role in an environment the caller controls, so a gate there would hold nothing the hook does not. The guard refuses a role and a sub-agent `flai mcp`.
9. **Logs.** A refusal is logged at `warn` with the agent, its role, and the tool, never the arguments, the credential, or its hash. The orchestrator's is written to its activity document too, as the hook's is. A tool refused because the run cannot be judged is logged with why, in the log alone.

## Consequences

- A role's shell that presents its run's credential reaches the tools its role file lists, under the same conditions and settings as the harness's own calls, and no other. I-0478 closes.
- `release_publish` is served to the assistant only while `publish_repos` is on, or for the message the operator allowed it for.
- A permission the operator turns off holds at the next call, not at the next run.
- A tool added to flai is refused to every role over HTTP until a role file lists it, as in the hook.
- Each call of a run's caller reads the state, the manifest, and the role files. They are a few small files, and `agents.json` is parsed again only when it changed.
- **What stays open.**
  - The guard reads a shell line, not what a program does. An interpreter that reads the environment by itself still takes the session's credential, for a role with no gain over its own tools, and for a sub-agent with its session's tools. [ADR-0414](0414-flai-guard-judges-the-files-that-code-a-program-and-a-link-under-the-temporary.md) reads such code for the files it writes, not for what it reads.
  - The rule in 6 names the ways a line usually takes a bearer. A shell can spell one in more: a loop that reads the file's name, a name put together from pieces, or a pattern in a session that is in `.flai-cache` already. What holds a run's own credential is the server's judgment in 1; the rule keeps a session from taking it by an ordinary line, and is all that keeps a sub-agent from its session's tools.
  - On the host nothing hides `.flai-cache/mcp.token` from a role. Its process runs as the operator, and the guard's rule in 6 covers shell lines alone: the harness's Read tool is not hooked, so a role on the host can read the file with it, send the token it read, and be served as the operator's session is. An interpreter that reads the file does the same. In a strategic agent's container the mount in 7 closes both. [I-0590](../issues/I-0590-on-the-host-a-role-can-read-the-project-s-mcp-token-with-its-harness-s-read.md) records it.
- A run started before this change is judged by what its record says of it, and a turn of the assistant started before it is allowed only what the settings allow.

## Alternatives considered

- **Register for each role only the tools its file lists.** The role would not see the others. But the server is built once per name and kept, so a permission turned off or a role file changed would not hold until the run ends, a condition such as a move only to `backlog` cannot be a registration, and a per-message permission changes between turns. Rejected.
- **A check in each tool.** It is what `accept` and `resolve` do. A tool added without its check is open, which is how `release_publish` became the third instance, and each check would restate a role file's rule in Go. Rejected.
- **Judge the role by the name or a header the caller sends.** The caller chooses both. ADR-0348 settled that the run's record says who calls.
- **Give a sub-agent a credential of its own.** The harness starts a sub-agent inside its session's process, with the same environment. flai has no place to hand it another.
- **Take the bearer out of the run's environment.** The harness reads the variable when it connects to the server, so it is in the environment its shell inherits. Keeping it from the shell would be a feature of each harness, and the gate has to hold on every one.
- **Refuse the project token over HTTP, or bind it to a role.** ADR-0348 rejected the first: it ends the sessions the operator starts by hand. Nothing in a request tells such a session from a role that read the file.
- **Leave the container's mounts as they are.** The guard's rule would be all that keeps a role from the project's token, and one line of Python passes it, with every tool as the result. One mount closes it.
