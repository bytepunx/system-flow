---
id: ADR-0402
title: "A step the operator is told to take is an action the dashboard draws as a button: a host API method, its parameters, a label, and how its run is followed, carried beside a message's words"
status: accepted
date: 2026-12-23
supersedes: []
superseded_by: []
refines: [ADR-0385]
topics: [cli, dashboard]
---

# ADR-0402 A step the operator is told to take is an action the dashboard draws as a button: a host API method, its parameters, a label, and how its run is followed, carried beside a message's words

## Context

[ADR-0385](0385-the-operator-works-through-flaiover-and-each-need-for-direct-shell-access-is.md) makes each trip to a shell friction to record and remove. Many of those trips start with a message. A thread flai writes, a send-back, a refusal the host API returns, or a notice on a dashboard page names a command, and the operator types it on the host. Often the host API already has a method that does the same step.

[design/system/flaiover-dashboard.md § Actions a message carries (E-0043)](../system/flaiover-dashboard.md#actions-a-message-carries-e-0043) lists every such place: 32 rows of threads and send-backs, 100 of refusals, and 59 of dashboard notices. The operator asked, on 2026-12-22, that each step become a button that takes it, and that they can follow what the button starts from where they clicked (E-0043).

What exists today:

- A refusal is a `channel.Error` (`flai/internal/channel/channel.go`) with `code`, `message`, and `data`. `notEnabled` (`flai/internal/hostapi/writes_outcome.go`) puts `{action, enable}` in `data`, where `enable` is the text `flai serve enable <action>`. flaiover turns the error into a `RepoError`, and each page draws `enable` as a command to type.
- A thread entry (`flai/internal/threads/threads.go`, `Entry`) is a heading, a body, an operator-only paragraph, and a `Source:` line ([ADR-0090](0090-a-thread-entry-is-marked-a-recommendation-in-its-heading-and-cites-its-source.md)). It carries no structured data.
- A send-back is a transition reason and a thread entry. Its words are written for the story's agent.
- The host API's writes are the `specs` table in `flai/internal/hostapi/writes_methods.go`. Each spec names the host action its method needs. A write carries a `request_id`. A detached write records the request before it acts. The host action journal (`hostapi.Entry`) records each write's outcome with its `request_id`.
- Some steps already have a status the dashboard follows. Each has its own read and its own event. Many have neither.

## Decision

**A step the operator is told to take is an action: a host API method, its parameters, a label, and how its run is followed. flai writes it beside a message's words, and the dashboard draws it as a button that runs the method and follows the run to its outcome.**

### 1. The shape of an action

An action is a JSON object with these keys:

| Key | What it holds |
|-----|---------------|
| `method` | A write method of the host API, such as `kluster.deploy`. |
| `params` | The method's parameters, without `project` and `request_id`, which the dashboard adds. |
| `label` | The button's words: a short imperative, such as **Deploy S-0123**, **Accept again**, or **Turn on checks**. |
| `follow` | How the dashboard follows the run: `{kind, ...}`, a kind from § 5's vocabulary, with the keys it names, such as `story`. |
| `confirm` | Optional. A question the dashboard asks before it runs an action that is hard to reverse, such as an acceptance, a publish, an upgrade, a teardown, or an agent's stop. |

The host action the method needs is not written into the message. The host API adds it when it serves the action, as `host_action`, read from the method's spec, with `enabled`, whether that host action is on where the method would run. So the host action never drifts from the method, and the button shows the state at the moment the page reads it.

flai makes actions through one Go package, `flai/internal/actions`, which holds the type and the follow vocabulary. A test in `flai/internal/hostapi` checks that every method an action names is in the write table and that its parameters decode as the method takes them. flai writes no action whose method is not a write the dashboard may call.

### 2. Where an action rides

- **A thread entry** carries `actions`, a list. In the thread's markdown the list is a fenced block with the info string `flai-actions`, holding the JSON array, after the entry's body and its operator-only paragraph and before its `Source:` line. `threads.list`, the MCP tool `thread_get`, and `flai thread show --json` give the list as `actions`, and leave the block out of the entry's text. `flai thread show` prints each action's label and method after the text. A flai older than this decision shows the block as part of the text, which still reads.
- **Only flai writes actions.** The block is read only on an entry whose author is flai's own, such as `flai serve` or `flai`. On any other author's entry it stays text. The MCP tools and commands that write an agent's or the operator's entry take no actions. So no agent can put a button in front of the operator.
- **A send-back** is a thread entry, and carries its actions there. The transition's reason stays words.
- **A refusal** carries `actions` in `channel.Error.data`, beside the keys it has now. `notEnabled` keeps `{action, enable}`, for dashboards older than this decision, and adds the action that turns the host action on: method `settings.action`, label **Turn on `<action>`**. A refusal that `flai` itself returns, such as one of `flai accept`'s, carries `actions` in its JSON refusal, and the host API's `outcome` passes them into `data` as it passes the refusal's other keys.
- **A page notice** is built in flaiover from the same shape, in `flaiover/src/lib/actions.ts`. A notice that says a host action is off, or that this flai cannot do something yet, is one component each, so that no page writes the command again.

### 3. The words beside an action

A message keeps one text, and its actions sit apart from it.

- **For the operator,** the text says what happened and what each button does. It names no command to type. Where a step stays in a shell, the text names the command and the reason, as the operators guide's list does.
- **For a story's agent,** the text keeps the commands the agent runs, as now. The actions sit beside them for the operator, and do not replace them (E-0043's outcome 5). Where the text names a step that is the operator's, it names the button by its label, such as "or the operator's **Rebase and resolve**".
- The same rule holds for a message both read: the agent's commands stay in the text, and the operator's steps are its buttons.

### 4. A button whose host action is off

The dashboard draws a button only while its action's `enabled` is true. Otherwise it draws, in the button's place, which host action is off and a **Turn on** button, which runs `settings.action` for that host action, while `settings` is on for the project. While `settings` is off, it says that `settings` is turned on in a shell, with that command and a link to the reason ([ADR-0039](0039-a-settings-host-action-turned-on-only-in-a-shell-lets-the-dashboard-change-the.md)). That is the one command such a notice shows.

No step a document keeps in a shell becomes a button, and flai writes no action for one:

- turning `settings` on or off ([ADR-0039](0039-a-settings-host-action-turned-on-only-in-a-shell-lets-the-dashboard-change-the.md), [ADR-0259 § 6](0259-enabling-kluster-on-a-project-with-no-kluster-block-writes-one-naming-only-its.md));
- turning on `auto-approve` ([ADR-0086](0086-flai-serve-gives-a-claude-code-agent-flai-s-permission-prompt-as-its-permission.md)), `auto-upgrade` ([ADR-0158 § 2](0158-flai-serve-checks-each-served-project-for-a-newer-flai-release-every-minute.md)), and `auto-publish`, and pushing with `flai push --pending` ([ADR-0067](0067-accepted-work-reaches-the-remote-only-when-it-is-published-and-agents-publish.md));
- steps that need root, such as freeing a dashboard port another process holds ([ADR-0267](0267-flai-host-does-not-restart-a-dashboard-whose-published-port-another-process.md)), and installing Docker, `kluster`, and `kubectl`;
- logins and keys: `claude /login`, `gh auth login`, `docker login`, a provider's key in serve's environment, and the login link ([ADR-0018](0018-dashboard-token.md), [ADR-0369](0369-a-harness-carries-its-own-provider-and-the-host-s-providers-map-the-manifest-s.md));
- granting a harness a folder outside the project ([ADR-0289](0289-flai-serve-gives-a-story-s-agent-and-its-sub-agents-the-outside-folders-the.md)), accepting without the queue tiers ([ADR-0221](0221-while-the-merge-queue-can-batch-a-hand-acceptance-is-refused-until-the-queue.md)), and allowing unsigned builds ([ADR-0070](0070-releases-are-signed-with-a-cosign-key-pair-verified-before-they-are-installed.md));
- starting flai on the host when no flai is connected: the dashboard reaches the host only through it ([ADR-0029](0029-the-dashboard-reaches-a-project-only-through-flai-on-the-host.md)).

Every other step in a shell is a gap, as ADR-0385 § 5 says, and its row in the operators guide names its issue.

### 5. How the dashboard follows an action

`follow.kind` is one of a fixed vocabulary. Each kind names the read and the event the dashboard already uses for that run, so a button reuses the status its page shows:

| Kind | Methods | Read | Event | Where the run shows |
|------|---------|------|-------|---------------------|
| `answer` | Writes that end with their answer, such as `settings.action`, `item.move`, `item.edit`, `item.criteria`, `thread.new`, `queue.add`, `queue.remove`, `queue.hold`, `settings.*` | The write's answer | none | The button itself |
| `run` | Writes with no status of their own, such as `publish.run`, `test.run`, `accept.run`, `host.process`, `components.start`, `images.ensure` | `run.status` | `run` | The button, and the journal row |
| `resolve` | `accept.resolve` | `resolve.status` | `resolve` ([ADR-0313](0313-rebase-and-resolve-runs-as-a-flai-serve-job-that-rebases-a-review-story-s.md)) | The review page |
| `kluster` | `kluster.deploy`, `kluster.up`, `kluster.teardown`, `kluster.promote` | `kluster.deployments`, `kluster.status` | `kluster` ([ADR-0357](0357-a-story-s-card-names-its-running-deploy-and-checks-run-flai-serve-tells-the.md)) | Ops › Deployments and the card's deploy indicator |
| `checks` | `checks.run` | `checks.status`, `checks.tail` | `checks` ([ADR-0357](0357-a-story-s-card-names-its-running-deploy-and-checks-run-flai-serve-tells-the.md)) | The review page and the card's checks indicator |
| `image` | `images.ensure` | `images.get`, `images.log`, by the image job's id | `run` | Ops › Images |
| `agent` | `agent.start`, `agent.restart`, `agent.stop`, `plan.run`, `analyze.run`, `curate.run`, `role.run`, `orchestrate.start` | `agent.status` | `agent` | The agent's dots ([ADR-0340](0340-a-role-file-may-name-an-indicator-a-hue-and-an-icon-from-vocabularies-flai.md)) and the role's page |
| `close-out` | `verify.run` | `verify.status` | `verified`, which the live-events socket gains | The review page |
| `upgrade` | `host.upgrade`, `dashboard.upgrade` | `host.versions` once the connection is back | The connection's drop and its `ready` | The Host page's upgrade watch |
| `template-upgrade` | `upgrade.start` | `upgrade.status` | `upgrade` | The Template upgrade page |
| `queue` | `queue.add`, `queue.hold`, when what follows is the batch | `board.get`'s merge queue | `change` | MergeQueue ([ADR-0173](0173-a-merge-queue-in-flai-serve-with-no-model-runs-behind-the-merge-queue-host.md)) |
| `lane` | A move into the validating lane | `board.get`'s card | `change` | The board's lane ([ADR-0394](0394-a-validating-lane-a-state-of-the-waiting-kind-after-review-with-a-wip-limit-of.md)) |

**The run record.** A write with no status of its own is followed through a run record that the host API keeps and serves, keyed by the `request_id` the dashboard sent. It is the request store and the host action journal flai already keeps, not a new store:

- Every write a button starts records its request as begun before it acts, as a detached write does now, and its outcome when it ends, as the journal does now.
- `run.status`, a read under no host action, takes `{request_id}` and answers `{request_id, method, state, started, ended, outcome, detail, link}`. `state` is `running` or `ended`; `outcome` is the journal's: `done`, `failed`, `refused`, or `disabled`. `link` names where the run shows, when it has a page.
- flai serve sends a `run` notification, `{project, request_id, state}`, as the record begins and as it ends. flaiover's live-events socket passes it on, and `events.ts` gives its listeners `run(request_id, state)`.
- A run whose method starts something with a status of its own, such as `curate.run` or `images.ensure`, ends its record when the start ends, and its button then follows the kind it names.

**The button.** After the click, the button turns into its running state, with a link to where the run shows, and then shows its outcome: done, or failed with the refusal's message and the refusal's own actions. A page that loads while a run it started is running finds it through the read its kind names.

An `upgrade` restarts the host, which ends the connection. The button stays running until the connection returns with the version asked for, as the Host page's watch does now. It shows the refusal when the method refuses before the restart, and says the host did not come back in time when it does not.

## Consequences

- Each message that names a step the host API can take carries that step as a button, and the operator follows its run from the button.
- The words of a message for the operator lose their commands. A message for a story's agent keeps them.
- flai and flaiover each gain one place where actions are made: `flai/internal/actions` and `flaiover/src/lib/actions.ts`. A test in each can then find a command written for the operator with no action and no row in the operators guide.
- The host API gains one read, `run.status`, and flai serve one notification, `run`. The live-events socket gains `run` and `verified`.
- A dashboard older than flai passes over `actions` and shows the words, which still name what to do. A flai older than the dashboard writes no actions, and the dashboard shows the words as now.
- A thread file holds a fenced JSON block for each entry with actions. It reads as data in the markdown view, and the Threads view draws buttons in its place.

## Alternatives considered

- **Prose with links to dashboard pages.** It takes the operator to the page but not through the step, and the page has to find the story or the job again. Rejected.
- **Buttons the dashboard derives from the words, keyed by the command's text.** Every change of wording breaks a button, and the dashboard would have to parse flai's prose. Rejected.
- **A page per action.** Many steps have a page already, and the rest are one click. A page per step multiplies pages without adding anything a button does not. Rejected.
- **Two texts per message, one for the operator and one for the agent.** Every writer then keeps two texts in step, and the thread file holds both. One text with actions beside it says the same once. Rejected.
- **The host action written into the message.** It would go stale when a method's host action changes. The host API reads it from the method's spec when it serves the action. Rejected.
- **An HTML comment in the thread's markdown to hold the actions.** The dashboard shows raw HTML as text, so the comment would show anyway, and a fenced block is easier to read and to lint. Rejected.
- **A new store of runs.** The request store and the journal already record a write's start and its outcome by `request_id`. Serving them is enough. Rejected.
