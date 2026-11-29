---
id: ADR-0332
title: "A run that ends on the harness's failed login holds every start on its account as the budget state's limit authentication_failed, with its backoff and probe, and flai serve opens one thread to the operator on each served project's system-flow.yaml until the state clears"
status: accepted
date: 2026-11-29
supersedes: []
superseded_by: []
refines: [ADR-0209, ADR-0290]
---

# ADR-0332 A run that ends on the harness's failed login holds every start on its account as the budget state's limit authentication_failed, with its backoff and probe, and flai serve opens one thread to the operator on each served project's system-flow.yaml until the state clears

## Context

[ADR-0209](0209-the-orchestrator-runs-for-a-reason-and-ends-started-by-flai-serve-on-the-events.md) §5 holds every start on an account while its usage limit is reached. [ADR-0290](0290-the-host-s-budget-state-is-kept-per-provider-else-per-harness-program-and-login.md) keys that state by provider, else by harness, program, and login. The state reads a run as limited only when its log shows a 429 or a rejecting `rate_limit_event` (`usage.claudeCodeReader.ended`).

[I-0412](../issues/I-0412-flai-serve-restarts-the-orchestrator-every-minute-while-the-harness-s-login-has.md) records a case that matches neither. From 2026-11-17T17:24Z to 2026-11-18T07:07Z the Claude Code login on the host had expired. Every orchestrator start failed within about 90 ms. `flai serve` started the next run once `orchestrateRetry` had passed, 666 times in 14 hours. No hold, thread, or notice told the operator, and the orchestrator did nothing all that time. The same loop ran from 2026-10-26 to 2026-10-28.

Claude Code says so as data. In `~/.flai/serve/agents/sf-orchestrator-20261117T180109Z.log` the assistant line carries `"error":"authentication_failed"` and `"is_api_error_message":true`, with the text "Failed to authenticate: OAuth session expired and could not be refreshed". The `result` line that follows has `is_error: true`, `terminal_reason: api_error`, `api_error_status: null`, and the same text as its `result`.

A failed login is like a usage limit in what follows from it. It belongs to the account, not to the run. Every start on that account fails the same way until something outside flai changes. Starting again each minute costs runs and tells no one. It is unlike a usage limit in two ways: no reset time comes with it, and only the operator can end it, by renewing the login.

## Decision

**A run that ends on the harness's failed login holds every start on its account through the budget state, as a limit named `authentication_failed` with no reset time, and so with the state's backoff and probe. While such a state is set, `flai serve` keeps one thread to the operator open on each served project's `system-flow.yaml`, saying the login failed and how to renew it, and resolves it when the state clears.** This refines ADR-0209 §5 and ADR-0290. The rest of each stands.

1. **What counts as a failed login.** The claude-code reader marks a run whose assistant line names `error: authentication_failed`. The `result` with `is_error` that ends that run gives the run's `Limit` with `Error` `authentication_failed` (`usage.LoginFailed`), no status, and no reset time. flai matches the field, not Claude Code's text. Any other error result stays as it was: a failed run, under `orchestrateRetry` and `agent.auto_restarts`.
2. **The hold.** The state is set, kept, and cleared as a usage limit's is, under the same key. With no reset time, the hold lasts the backoff: 5 minutes at first, doubled after each refused probe, up to an hour. After the backoff one probe starts. A probe that ends on anything but the failed login clears the state. One that ends on the failed login again extends it. So 14 hours of an expired login cost at most about 18 refused runs, not 666. A story's agent that ended on it starts again after the hold, as after a limit, spending no automatic restart.
3. **What the state says.** The run is recorded `failed` and `usage_limited`, and its why says `ended on the harness's failed login (authentication_failed); renew the harness's login, and flai serve probes it again`. A start refused while the state holds says `held: <key> login failed (authentication_failed) until <until>`, followed by how to renew it and the `flai serve budget clear` command. The journal and the ADR-0205 notice carry the limit as they do now. The inbox's `budget` and the dashboard's banner say the login failed and that `claude /login` on the host renews it, in place of "usage limit".
4. **The thread.** When a failed-login state is set, `flai serve` opens one thread by `flai serve` on `system-flow.yaml` in each project it serves. The thread names the key, when the state was set, the run that set it, how to renew the login, and that `flai serve budget clear <key>` lifts the hold by hand. Each thread is recorded in the serve folder by key and project, so it is opened once and is not opened again on an extension or a restart of `flai serve`. When the state clears, by a clean probe, by hand, or by a change of the harness, `flai serve` resolves each recorded thread with an entry saying how it cleared, and forgets it. A usage limit opens no thread: it resets on its own.
5. **What stays.** The key, the file, the lock, the probe's rules, `flai serve budget clear`, and the clear on a change of the harness are as ADR-0290 and the budget section of `flai-cli.md` describe them.

## Consequences

- In I-0412's case the orchestrator would have been refused about 18 times, not 666. The operator would have had a thread in each project within the first look, and the banner on the dashboard.
- The login is renewed outside flai, and the next probe after renewal clears the state. The probe can be up to an hour late. `flai serve budget clear` lifts it at once.
- A failed login holds every project on that account, as a limit does, since every start would fail.
- `serve/agents.json`'s `usage_limited` now covers a failed login too. The `limit` field tells the two apart.
- `design/system/flai-cli.md` § The host's budget state, `strategic-agents.md`, and the operator and user docs describe the failed login.

## Alternatives considered

- **Back off the orchestrator's restart on any quick failure.** It would slow the loop, but it would tell no one, hold nothing else on the account, and also back off failures a restart does fix.
- **A state of its own beside the budget state.** It would repeat the key, the lock, the probe, and the clear for no difference in behaviour. The budget state already holds an account until a probe says it works.
- **Match Claude Code's text "Failed to authenticate".** It depends on Claude Code's wording. The `error` field does not.
- **A thread on the story or role whose run failed.** The failure is the account's. The run is chance, and a held story gets no run to fail.
- **One thread for the host.** Threads belong to a project, and the operator reads each project's board.
