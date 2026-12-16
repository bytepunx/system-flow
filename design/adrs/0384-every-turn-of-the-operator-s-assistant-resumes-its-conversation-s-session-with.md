---
id: ADR-0384
title: "Every turn of the operator's assistant resumes its conversation's session with the system prompt rendered from the role file as it is when the message is sent, and is told its permissions beside the message"
status: accepted
date: 2026-12-16
supersedes: []
superseded_by: []
refines: [ADR-0373]
---

# ADR-0384 Every turn of the operator's assistant resumes its conversation's session with the system prompt rendered from the role file as it is when the message is sent, and is told its permissions beside the message

## Context

[ADR-0373](0373-the-operator-s-assistant-is-a-built-in-role-behind-the-assistant-host-action.md) § 4 has every later turn of a conversation resume its harness session, with the definition generated from the role file passed again. claude-code does not follow it. It records the system prompt of a session's first request and sends that record on every `--resume`, whatever `--agents`, `--agent`, or `--append-system-prompt` say. An old conversation therefore refused work the role file had opened since, after a `flai upgrade` or an edit of the project's additions.

The assistant also had no way to know its permissions. The role file names them all, `flai guard` alone reads which are on, and what the operator allowed for a message reached the hook's environment, not the model. The assistant could report one as missing without trying it.

`scripts/assistant-resume-trial.sh` tried each way to go on against Claude Code 2.1.346:

| A later turn | Follows the current definition | Recalls the first message |
|--------------|--------------------------------|---------------------------|
| `--resume`, alone, with `--append-system-prompt`, with the definition renamed, or with `--fork-session` | 0 of 7, each | 7 of 7, each |
| `--resume`, the definition in a note in the message | 1 of 7 | 7 of 7 |
| A new session, given the earlier messages | 7 of 7 | 7 of 7 |
| `--resume --system-prompt-snapshot off` | 4 of 4 | 4 of 4 |

With that option claude renders the system prompt from what the launch passes, in the same session, and `--append-system-prompt` reaches the turn. It records nothing of it: a later resume without the option sent the first prompt again, 4 of 4.

## Decision

**Every turn of the operator's assistant resumes its conversation's session with the system prompt rendered from the role file as it is when the message is sent, and is told its permissions beside the message.** This refines ADR-0373 § 4.

- **The definition.** The claude-code adapter passes `--system-prompt-snapshot off` on every turn of the role `assist`, the first included. The session, and all it read with its tools, goes on. Nothing records which definition a conversation began with, since no turn depends on it.
- **The permissions.** Each turn gets a note from flai with `--append-system-prompt`: the permissions on in `roles.assistant.permissions` as the turn's checks read them, those the operator allowed for this message alone, and the rest, off. It says that it is flai's and not the operator's, and that it replaces what was said of permissions earlier in the conversation. The operator's message stays the whole prompt, word for word. The note opens nothing: `flai guard` still decides each call.
- **Other agents.** A story's agent and every other role keep the prompt their session recorded, and a start that gives one of them the assistant's permissions is refused.
- **Other adapters.** claude-code on the host is the one that runs the assistant. `container` and `opencode` refuse the role. The `command` harness is given no message, session, definition, or note, and its turn ends failed, with no final text, as before.

## Consequences

- A conversation follows an upgrade, an edit of the role file, or a permission turned on from its next message, with nothing for the operator to do, conversations begun before this decision included.
- The assistant needs Claude Code 2.1.267 or newer on the host. An older one exits on the unknown option, and the turn fails, naming its log.
- A turn whose definition and permissions are those of the turn before reads its prompt from the provider's cache. One whose differ, which a permission allowed for one message makes of that turn and the next, pays to write the prompt and the conversation after it to the cache again.
- What the assistant said under older instructions stays in the session. The note says that the current ones hold.
- An `--append-system-prompt` among the operator's own claude-code arguments comes after flai's and replaces the note. The definition is followed all the same.

## Alternatives considered

- **Start a new session when the definition changed, with the conversation's earlier messages.** It follows the definition too, but loses what the session read with its tools, and the conversation must record a digest of its definition.
- **Put the current definition in a note in the message.** The old one stays the system prompt, and the model followed it 6 times of 7. The message would no longer be the operator's alone.
- **Pass the option only after a change.** The render is not recorded, so the turn after would go back to the first prompt. It also needs the digest.
- **Put the permissions in the message.** The turn was told each time, but flai's words would stand among the operator's and stay in the session's history as if still true.
- **Name the permissions in the role file's text.** It is the same for every turn, and does not know what a message allows.
