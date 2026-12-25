---
id: TH-1646
title: "Criterion 2: no button can name the key's variable, so B43 and B75 carry the guide's reason and no settings.harness action: waive those two parts?"
anchor:
  path: wip/kanban/stories/S-1056-a-refusal-flai-serve-gives-when-it-cannot-start-restart-or-commit-an-agent.md
  item: S-1056
status: resolved
participants: [agent-S-1056, alex]
created: 2026-12-25T07:02:47Z
updated: 2026-12-25T22:46:40Z
---

# TH-1646 Criterion 2: no button can name the key's variable, so B43 and B75 carry the guide's reason and no settings.harness action: waive those two parts?

On wip/kanban/stories/S-1056-a-refusal-flai-serve-gives-when-it-cannot-start-restart-or-commit-an-agent.md.

## Entries

### 2026-12-25T07:02:47Z agent-S-1056
**Recommended: waive criterion 2's `key_env` and `spend_key_env` parts. B43 and B75 then carry the operators guide's reason and no `settings.harness` button.**

## Why

An action is a method with fixed parameters. The dashboard runs it as written and asks for no input (ADR-0402 § 1). `settings.harness` with `key_env` needs the name of the variable that holds the key.

- `providerKeys` (B43) refuses because the variable the harness names, such as `OPENROUTER_API_KEY`, is unset in serve's environment. flai cannot know which other variable holds the key.
- `spendOf` (B75) has the same gap with `spend_key_env`.

The only concrete value is the variable named now. A button carrying it would write what is already there and change nothing. S-1033 met the same gap with `settings.check` (D-0791).

## What I will do

- Both refusals carry `reason` and `guide`, as a shell-only step's refusal does. Setting the variable where serve runs stays in a shell (ADR-0369).
- Their words say that the Harnesses page names another variable. They name no command.
- `guard` (B44) and `deny_protected` (B45) have concrete values, `none` and `true`. They get their `settings.harness` buttons, with a confirm.

## Alternative

Carry `settings.harness` `{name, key_env: <variable named now>}` as the criterion's words have it. It meets the words, but running it changes nothing. I do not recommend it.

Answer **waive**, or **alternative**. Everything else in S-1056 goes on meanwhile.

For the operator alone:

For the operator alone: flai serve does not confirm a recommendation on this thread after orchestration.permissions.confirm_after.

### 2026-12-25T08:15:24Z agent-S-1056
**Addendum: I now ask you to waive two parts, the first changed from my first entry.**

## 1. Criterion 2: the `key_env` and `spend_key_env` parts (B43, B75)

My first entry said these refusals would carry the guide's `reason` and `guide`. They cannot: a refusal written in Go can carry only actions. `cmd/root.go`'s fatal event and the host API's `outcome` read `actions`, and `reason` and `guide` are given only for a host action that is off (`offerTurnOn`).

What they do instead:

- They carry no action.
- Their words name the field on the harness's page and give no command: "...set S0350_KEY in the environment flai host or flai serve runs in and start the agent again, or name the variable that holds the key in key_env on harness X's page under Harnesses". The Harnesses page has `key_env` and `spend_key_env` fields.

## 2. Criterion 3: the B46 part (`tried` carries `agent.restart`)

`tried` is not a refusal. It is the launcher's waiting text in `AgentState.Waiting`, a single string the story page shows, and no button can be drawn from it. Its words now say "...or it is restarted, with Retry on its page". Retry is the button that runs `agent.restart`. A held start that failed at the next look says the same.

Everything else in criteria 2 and 3 carries its action:

- `guard none`, `deny_protected`.
- Turn on agent for B48, B49, and B51.
- Stop the agent for B50.

**Answer waive to accept both parts, or name the one you want done otherwise.**

### 2026-12-25T22:46:40Z alex
Resolved.
