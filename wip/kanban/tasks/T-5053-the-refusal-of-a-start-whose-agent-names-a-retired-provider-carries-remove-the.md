---
id: T-5053
type: task
nature: improvement
title: The refusal of a start whose agent names a retired provider carries Remove the provider, then Restart the agent
status: backlog
parent: S-1169
owner: alex
created: 2027-01-02T12:05:43Z
updated: 2027-01-02T12:06:18Z
transitions: []
stream: S-1169
tags: [cli]
touches: [flai/internal/actions/refusal_agent.go, flai/internal/actions/refusal_test.go, flai/internal/hostapi/contract_test.go, flai/internal/serve/agents_start.go, flai/internal/serve/agents_test.go, flai/internal/manifest/provider.go, flai/internal/manifest/provider_test.go]
after: [T-5052]
---
# T-5053 The refusal of a start whose agent names a retired provider carries Remove the provider, then Restart the agent

## Work

It waits for T-5052, which gives `item.edit` the key this action sends: the contract test holds every action to a method that reads its params.

**The action.** Add `RemoveProvider(story, provider)` to `flai/internal/actions/refusal_agent.go`: `item.edit` with `{id, clear_provider: true}`, the label **Remove the provider**, followed by its answer. It asks first, since the provider's name goes from the story's file: the question names the story and the provider, and says that the agent's model calls then go where its harness sends them. Give its example to `agentRefusalExamples`, and add `item.edit` with its host action to the methods the contract test in `flai/internal/hostapi/contract_test.go` knows.

**The refusal.** `refuseRetiredProvider` (`flai/internal/serve/agents_start.go`) returns its error with two actions, through `actions.WithActions`: `RemoveProvider`, then `actions.StartAgent`, as `mcpWait` gives its own second step. `startFailed` records them on the run, which the story's page and the board's notice already draw, and turns the second into **Restart the agent**.

- **Only for the story's own provider.** A story whose agent names no harness starts with the project's default agent laid under its own (`AgentOf`), so the provider may be the default's alone. Removing it from the story would change nothing, so that refusal carries no **Remove the provider**, and its words say to remove `provider` from `agent` in `system-flow.yaml`. Read the story's own agent, not the merged one the start is given.
- **When both name it** and the story names its harness, the story's own is enough to start it. The words say the default's should go too, since each new story copies it. When the story names no harness, both must go before it starts, and the words say so.
- **A strategic agent's refusal** carries no action for the provider, and its words on the manifest's key stay.

**The words.** They name no command to type (ADR-0402 § 3). In place of `flai serve agent harness ...` they say to set the gateway on the harness's page under Harnesses, with the retired entry's values where it has them: API, base URL, `key_env`, `spend_key_env`, and models. Write those values with a helper beside `HarnessAdvice` in `flai/internal/manifest/provider.go`, and keep its two rules: a variable name that is not one, which may be a pasted key, and a base URL that carries a user or password are never repeated. In place of `flai edit --provider ""` they name the button. `HarnessAdvice` itself stays as it is, for `flai check` and the refusals of a command's own flags.

## Done when

- [ ] A story's start refused for its own retired provider records the two actions on its run, in that order, and the refusal a Retry gives carries them too.
- [ ] Tests in `flai/internal/serve/agents_test.go` cover the story's own provider with values to move and with none, the default agent's provider alone (no **Remove the provider**), both at once, and a strategic agent's refusal. None of the refusals names a `flai` command.
- [ ] A test runs the action's params through `item.edit` on the refused story and shows that the next start is not refused for a provider. It fails without T-5052's key.
- [ ] Tests in `flai/internal/manifest/provider_test.go` show that the helper never repeats a pasted key or a URL's password, and says so when no value is known.
- [ ] `flai/internal/actions/refusal_test.go` holds the action's method, params, label, follow kind, and question, and the contract test passes with it.

## Notes
