---
id: T-5016
type: task
nature: remediation
title: The host API's own refusal of a checks run with nothing deployed at the head carries Deploy and Run the checks
status: backlog
parent: S-1158
owner: alex
created: 2027-01-02T11:19:32Z
updated: 2027-01-02T11:19:40Z
transitions: []
stream: S-1158
tags: [cli, go, tests]
touches: [flai/internal/hostapi/kluster.go, flai/internal/hostapi/kluster_test.go, design/system/kluster.md]
---
# T-5016 The host API's own refusal of a checks run with nothing deployed at the head carries Deploy and Run the checks

## Work

It waits for none, and can run beside the task on the state job's step, since the two share no file.

S-1035 fixed the first half of I-0531: `askServe` passes the actions of a request `flai serve` refused on in the host API's refusal, and `TestKlusterChecksRefusedByFlaiServeCarriesItsActions` holds it. One refusal of the same click is still words alone. `klusterChecksDo` looks first whether the namespace is deployed at the story branch's head, and when it is not, it refuses before `flai serve` is asked. `flai serve`'s refusal for the same cause carries **Deploy** and **Run the checks**.

- Give that refusal `actions.Deploy(story)` and `actions.RunChecks(story)`, in that order, through `refusalWith`, as `deployFirstActions` in `flai/internal/serve/kluster.go` orders them.
- The operator reads these words on the dashboard, so they name the two buttons and no command to type ([ADR-0402](../../../design/adrs/0402-a-step-the-operator-is-told-to-take-is-an-action-the-dashboard-draws-as-a.md) § 3). Keep the part that says what is deployed and that nothing is queued.
- Leave `askServe` as it is.

In `design/system/kluster.md`, bring that row of the table of `kluster.checks`'s refusals in line, and say in the two rows on a refusal by `flai serve`'s kluster pass that it carries the pass's actions.

## Done when

- A test shows the two actions, served with `host_action` and `enabled`, on the refusal for each cause: never deployed, a deploy that failed, one at another commit, and no story branch. It fails on the code before the change.
- A test shows **Run the checks** served disabled while the `checks` host action is off, with **Deploy** still enabled beside it.
- The order of refusals in `TestKlusterChecksRefusesInKlusterDeploysOrder` is unchanged, and nothing is asked of `flai serve` when this refusal is given.
- `TestKlusterChecksRefusedByFlaiServeCarriesItsActions` still passes.
- `flai test` passes on the changed paths.

## Notes
