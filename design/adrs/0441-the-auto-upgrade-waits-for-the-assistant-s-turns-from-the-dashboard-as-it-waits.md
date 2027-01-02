---
id: ADR-0441
title: "The auto-upgrade waits for the assistant's turns from the dashboard as it waits for jobs, for at most 45 minutes, and a turn flai serve cuts ends failed, saying that flai serve cut it, not stopped by the operator"
status: accepted
date: 2027-01-02
supersedes: []
superseded_by: []
refines: [ADR-0320, ADR-0373, ADR-0374]
---

# ADR-0441 The auto-upgrade waits for the assistant's turns from the dashboard as it waits for jobs, for at most 45 minutes, and a turn flai serve cuts ends failed, saying that flai serve cut it, not stopped by the operator

## Context

[I-0536](../issues/I-0536-flai-serve-s-auto-upgrade-restart-kills-an-assistant-turn-in-progress-and.md) records the operator's assistant losing an answer. `flai serve` upgraded itself while a turn sent from the dashboard ran. The restart killed the turn, and the conversation said that it was `stopped by the operator`, who had stopped nothing.

Two faults made that happen.

- **The upgrade does not see the turn.** [ADR-0320](0320-the-auto-upgrade-drains-the-verify-pass-s-jobs-before-it-restarts-holds-new.md) has the auto-upgrade wait for the jobs `flai serve` runs, and [ADR-0335](0335-a-kluster-job-that-flai-serve-s-own-stop-cuts-ends-interrupted-not-failed-sends.md) §4 added the kluster jobs. A turn from the dashboard is also a child of `flai serve` ([ADR-0374](0374-the-dashboard-reaches-the-operator-s-assistant-through-five-host-methods-reads.md) §2), and the upgrade counts none.
- **Every ended context reads as the operator's stop.** [ADR-0373](0373-the-operator-s-assistant-is-a-built-in-role-behind-the-assistant-host-action.md) ends a turn `stopped` when the context of the process that took the message ends. In a shell that is the operator's Ctrl-C. In `flai serve` it is `flai serve` stopping, or no longer serving the project.

A turn takes minutes. It may already have acted when it is cut, such as by writing a story.

## Decision

The auto-upgrade waits for the assistant's turns as it waits for jobs, and a turn that `flai serve` cuts ends `failed`, saying that `flai serve` cut it.

1. **The upgrade waits for turns.** While a turn sent from the dashboard runs in any served project, `flai serve` does not ask the host for the upgrade. The wait is the one ADR-0320 §1 and §4 describe: one wait for jobs and turns together, at most 45 minutes from the look that first found the upgrade waiting, with no new job started meanwhile. Its log lines name turns and give their number as `turns`. They are `flai upgrade waits for a job or an assistant turn` (info) and `flai upgrade stops waiting for jobs and assistant turns` (warn). A turn that `flai assistant send` runs in a shell is a child of that shell. The restart does not cut it, so it is not counted.
2. **A message sent during the wait is answered.** It starts its turn, and the upgrade waits for that turn too, within the same 45 minutes.
3. **A message sent once the host is asked is refused.** From the ask until the host refuses it or restarts `flai serve`, a send from the dashboard starts no turn and writes nothing. The refusal reads: `flai serve is upgrading flai to <release> and is about to restart, so it starts no turn: send the message again once flai serve is back`. Once the host has refused the upgrade, a send works again.
4. **A cut turn ends `failed`.** It has no `stopped` time. Its `why`, which the conversation, the run's record, and the `agent` event carry, is one of three:
   - After the host was asked for an upgrade: `flai serve cut it off at <time>, when it stopped to upgrade flai to <release>: send the message again`.
   - When `flai serve` stopped with no upgrade asked for: `flai serve cut it off at <time>, when it stopped: send the message again`.
   - When `flai serve` stopped serving the project: `flai serve cut it off at <time>, when it stopped serving this project: send the message again once it serves the project`.
5. **`stopped by the operator` is the operator's own stop.** A turn in a shell whose context ends still ends `stopped`, with those words.
6. **A cut turn feeds no budget state.** How it ended says nothing of the provider, as with the operator's stop.

An upgrade the operator asks for, with `flai host upgrade` or from the dashboard, waits for no turn, as it waits for no job. A turn it cuts is told as in 4.

## Consequences

- An answer that ends within 45 minutes is no longer lost to an auto-upgrade.
- An upgrade may land up to 45 minutes later than it would have, and close-outs wait that long too while a long turn runs.
- Sends are refused for as long as the host takes to download, verify, and install the release, at most six minutes for each ask, and until the restart after it.
- A cut turn is not run again on its own. The operator reads what happened and sends the message again, and the next turn resumes the session.

## Alternatives considered

- **Run a cut turn again after the restart.** The turn may already have acted, and a second run could act twice. The operator can see the conversation and decide.
- **Refuse messages for the whole wait.** The operator could then be kept from the assistant for 45 minutes by a close-out.
- **Keep starting jobs while only a turn runs.** A job started then would itself have to be waited for, so the upgrade would seldom find nothing running, as ADR-0320 found.
- **Detach the turn so that it outlives the restart.** The taker reads the reply and appends it when the process ends. The new `flai serve` would have to adopt the turn, which needs a turn runner outside `flai serve`.
- **End a cut turn `stopped` with other words.** The dashboard and the events read `stopped` as the operator's act.
