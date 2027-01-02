---
id: T-5069
type: task
nature: improvement
title: "Ops › Main checkout names the generated files that are out of date and draws Write them again"
status: backlog
parent: S-1173
owner: alex
created: 2027-01-02T12:34:21Z
updated: 2027-01-02T12:34:21Z
transitions: []
stream: S-1173
tags: [dashboard]
touches: [flaiover/src/lib/checkout.ts, flaiover/src/lib/components/MainCheckout.svelte, flaiover/src/lib/components/MainCheckout.svelte.test.ts, design/components/flaiover/src/lib/components/MainCheckout.examples.json, design/system/flaiover-dashboard.md, docs/users/flaiover.md]
after: [T-5068]
---
# T-5069 Ops › Main checkout names the generated files that are out of date and draws Write them again

## Work

It waits for T-5068, whose `generated` list and button it draws. It changes `docs/users/flaiover.md` after T-5067 too.

On the page Ops › Main checkout, add a section, **Generated files**, to `flaiover/src/lib/components/MainCheckout.svelte`, and the list's type to `flaiover/src/lib/checkout.ts`.

- While a file is out of date, the section names it, says what differs in flai's words, and draws the button flai serves, **Write them again**, through `Actions.svelte`. It says that nothing is committed by it and that the next acceptance commits the files.
- A file whose source cannot be read shows that source and the reason in place of what differs. The words say that the source file is to be corrected first, and name no command.
- When nothing is out of date, the section says that the ADR index and the issues summary are up to date.
- While a rebase or a merge waits, flai serves no button, and the line at the top of the page already says why.
- A flai on the host older than the list answers without it. The section is then left out, so the field is optional in the type.

When the run ends, the page reads the state again and says what was written, as it does for the other buttons.

Add an example for each state to `design/components/flaiover/src/lib/components/MainCheckout.examples.json`. Describe the section in `docs/users/flaiover.md` under Main checkout, and in `design/system/flaiover-dashboard.md` in the row of `/ops/checkout`.

The board's notice does not change: a file out of date holds nothing, and the next acceptance writes it again.

## Done when

- [ ] Component tests cover a file out of date with its button, a source that cannot be read, both at once, nothing out of date, a waiting rebase with no button, and an answer without the list, which draws no section.
- [ ] Tests cover a run that passes, after which the page reads the state again and says what was written, and one that fails or is refused, whose words show under the button.
- [ ] The component's examples hold each state and pass `flai check`.
- [ ] The guide and the design describe the section.

## Notes
