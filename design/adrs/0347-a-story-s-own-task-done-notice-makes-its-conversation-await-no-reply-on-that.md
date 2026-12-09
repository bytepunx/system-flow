---
id: ADR-0347
title: "A story's own task-done notice makes its conversation await no reply on that story's side, and a story's agent that ends on a non-zero exit with no question of its own open is judged failed and restarted, whatever conversations are open"
status: proposed
date: 2026-12-09
supersedes: []
superseded_by: []
refines: [ADR-0154, ADR-0252]
---

# ADR-0347 A story's own task-done notice makes its conversation await no reply on that story's side, and a story's agent that ends on a non-zero exit with no question of its own open is judged failed and restarted, whatever conversations are open

## Context

[ADR-0120](0120-agents-of-two-open-stories-message-each-other-in-conversations-kept-under-wip.md) keeps the messages between two open stories' agents in a conversation, which awaits the story that did not write its newest entry. [ADR-0154](0154-a-reply-may-settle-a-conversation-which-then-awaits-neither-story-and-flai.md) §2 starts a run that ended waiting on a conversation again once the conversation no longer awaits the other story, and `judgeIn` in `flai/internal/serve/agents_launch.go` records a run `asked` whenever a conversation of its story awaits the other story. [ADR-0252](0252-a-task-done-notice-is-marked-a-notice-and-flai-serve-does-not-start-an-agent.md) §1 marks the entry `flai task done` writes to tell another story of its commit `(notice)`. It awaits the told story's reply, which `work-management.md` asks for, settled when the change breaks nothing. Nothing reads the mark on the sender's side: the notice makes the conversation await the told story, so the sender's run waits on a reply its notice never asked for.

[I-0452](../issues/I-0452-a-story-s-agent-that-ends-with-only-a-notice-open-to-another-story-is-judged.md) records what that costs. In authstar on 2026-12-08, S-0096's T-0405 sent S-0094 the notice MS-0182 at 08:37Z. S-0094 did not reply: its own agent was asleep on a question to the operator. At 21:44Z S-0096's agent died on a host DNS failure, exit 1, with no question of its own open and no block. `judgeIn` read MS-0182 through `messages.AwaitingOther` and recorded the run `asked`, "waiting for S-0094's agent to reply on MS-0182". flai serve does not restart an asked run under `agent.auto_restarts` ([ADR-0108](0108-flai-serve-restarts-a-story-s-agent-that-ended-with-its-story-in-progress-up-to.md)), and `flai serve agent restart` refused it. S-0096 sat in progress with no agent for 1h15m, until the operator stopped and restarted it.

Two things went wrong. The notice made its sender wait. And a crash was taken for a question: `judgeIn` records `asked` whenever a conversation awaits the other story, whatever the exit, so any open conversation hides a crash from ADR-0108's restart.

## Decision

**A story's own task-done notice makes its conversation await no reply on that story's side, and a story's agent that ends on a non-zero exit with no question of its own open is judged failed and restarted, whatever conversations are open.** This refines ADR-0154 and ADR-0252; the rest of each stands.

1. **The sender passes over its own notices.** On a story's side, a conversation awaits the other story's reply only while its newest entry from either story, the story's own notices left out, is the story's own and not settled. So a conversation whose newest story entry is the story's own `(notice)` awaits no reply on that story's side, unless a message of its own that is not a notice stands behind the notice, still unanswered: that message still awaits the other story. A conversation that awaits no reply on the story's side:
   - makes no run of the story `asked`: `messages.AwaitingOther` leaves it out, for `judgeIn` at a run's end and for the live run's activity, which is not `waiting` on it;
   - ends no `wait_for_events` with `end: true` for the story's agent: `awaitingReplies` in `flai/internal/mcpserver/server.go` leaves it out;
   - answers a run already recorded `asked` on it, as ADR-0154 §2 answers a run whose conversation no longer awaits the other story: flai serve starts it again at its next look, as on an answer.

   The recipient's side is unchanged: the notice awaits the told story's reply, is listed in its inbox, and starts or holds its agent as ADR-0252 says. `Conversation.Awaiting()` is unchanged, and so are `flai message list`, `show`, `--json`, `inbox`, and the dashboard, which read it: they show the story that owes the reply. ADR-0154 §1's "the next message from either story, a notice from `flai task done` among them, makes it await the other story again" now holds on the told story's side only.
2. **A crash is not a question.** A story's agent's run that ends on an observed exit other than 0, with its story neither waiting nor accepted, is judged `failed` when no question of its own is open on a thread: neither one whose answer it still awaits nor one answered after the run started (S-0317). Conversations that await the other story's reply, and messages to its story with no reply, do not make it `asked`. The failed run is restarted under `agent.auto_restarts` (ADR-0108), and the restarted agent's first `inbox` lists those conversations and messages. A run whose exit nobody saw, with no exit code, is judged as before, and so is a run that exits 0.

## Consequences

- An agent that sends a notice and ends is not held for a reply the notice never asked for, and an agent that crashes is started again within a look, up to the limit, while another story's agent owes it a reply.
- A run that exits 0 with only its own notice open has nothing open: it is judged `failed` and restarted under the limit, as ADR-0108 restarts any early end.
- A crashed agent that was waiting on another story's reply is started before the reply comes. It finds the conversation still awaiting the other story and ends on it again, an exit 0 judged `asked` as before. That costs one run, counted against `agent.auto_restarts`.
- A run that ends on the harness's usage limit with a non-zero exit and a conversation open is now judged `failed`, so flai serve starts it again once its provider's budget state no longer holds it (S-0534), rather than when the reply comes. A failed login holds starts as [ADR-0332](0332-a-run-that-ends-on-the-harness-s-failed-login-holds-every-start-on-its-account.md) says.
- The told story still owes its reply, settled where the change breaks nothing. The sender's agent sees that reply at its next `inbox`, or when another cause starts it; the reply no longer starts it.
- A run that an older flai serve recorded `asked` on a notice only is started again at the first look of a flai serve with this change.

## Alternatives considered

- **Treat a conversation whose newest entry is a notice as settled, awaiting neither story.** Rejected: the told story owes a reply to a notice (ADR-0252 §1, `work-management.md`), and its agent must see the notice in its inbox as awaiting it.
- **Fail any non-zero exit, even with a question open.** Rejected: an agent that asked on a thread and then exited non-zero is waiting for the answer, the answer starts it again without spending a restart, and a restart before it would only end on the same question.
- **Leave a crashed run with conversations open to the operator.** Rejected: that is I-0452, a story in progress with no agent until someone notices.
- **Change `Conversation.Awaiting()` to pass over notices.** Rejected: it would change what the recipient's inbox, `flai message`, and the dashboard show, and the recipient does owe the reply.
