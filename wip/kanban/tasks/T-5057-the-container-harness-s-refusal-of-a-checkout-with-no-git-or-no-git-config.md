---
id: T-5057
type: task
nature: improvement
title: The container harness's refusal of a checkout with no git or no .git/config carries the button that puts it right, and names no command
status: backlog
parent: S-1170
owner: alex
created: 2027-01-02T12:13:17Z
updated: 2027-01-02T12:13:17Z
transitions: []
stream: S-1170
tags: [cli]
touches: [flai/internal/serve/container.go, flai/internal/serve/container_test.go, flai/internal/serve/plan_test.go, flai/internal/serve/refused_thread_test.go, design/system/flai-cli.md, docs/users/flai.md]
after: [T-5056]
---
# T-5057 The container harness's refusal of a checkout with no git or no .git/config carries the button that puts it right, and names no command

## Work

It waits for T-5056: its words send the operator to Ops › Main checkout, which shows the button only with that task's answer, and both change `design/system/flai-cli.md`. It runs beside the task on the page, which changes other files.

`containerHooks` in `flai/internal/serve/container.go` refuses a strategic agent's start when the main checkout has no `.git` folder, or a `.git/config` that is no file. The second refusal says to run `git init`, and neither carries a button. This is the cause I-0523 records.

- Read the state with T-5055's reader, in place of the two checks there now.
- With no `.git`, with the config missing, and with the config a folder, give the error, with `actions.WithActions`, the action of T-5055 for that state. The words say what is wrong, name the button by its label, say that it is on Ops › Main checkout too, and keep running the agent on another harness as the other way. They name no command.
- For a folder inside another repository, a `.git` that is a file, and a `.git` that is no repository, carry no button and say why, with another harness as the way.
- Still start nothing and change nothing in the checkout: flai does not make the repository or the config on its own, since a lost config took the remote and the settings with it and the operator has to know (ADR-0281 § 2).

`notStarted` passes an error's actions on, so `plan.run` and the other starts the operator asks for carry the button in their refusal with no change there. The thread on agents that cannot be started draws the button for a start flai serve made itself, and has only the words after one the operator asked for. That is why the words name the page.

`containerWorktree` refuses a story's agent in a project with no git. Say there too that the project can be made a repository on Ops › Main checkout, and that its files have to be committed before a story starts. It gets no button, since a repository with no commit would not do for it.

Bring `containerReady`'s item in `design/system/flai-cli.md` in line, and the row for a project with no git in the table of refused starts in `docs/users/flai.md`, with what a strategic agent's start is refused for in the section on strategic agents in a container.

## Done when

- [ ] A test reproduces I-0523: the planner on the container harness, in a checkout whose `.git/config` is missing, is refused with the action in the refusal and with no `git init` in the words. It fails on the code before the change.
- [ ] Tests cover the same for a config that is a folder and for no `.git`, and the three states with no button.
- [ ] A test shows the start go ahead once `main.init` has put the checkout right.
- [ ] A test shows the action on the thread about agents that cannot be started, after a start flai serve made itself, and the page named in the words after one the operator asked for.
- [ ] The tests that hold a refusal to leave the checkout as it was still pass.
- [ ] The two documents describe it, and `flai test` on the changed paths passes, the `operator-text` tier among them.

## Notes
