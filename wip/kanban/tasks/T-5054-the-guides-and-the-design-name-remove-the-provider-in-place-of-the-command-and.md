---
id: T-5054
type: task
nature: improvement
title: The guides and the design name Remove the provider in place of the command, and I-0522 is closed
status: backlog
parent: S-1169
owner: alex
created: 2027-01-02T12:05:57Z
updated: 2027-01-02T12:05:57Z
transitions: []
stream: S-1169
tags: [docs]
touches: [docs/operators/index.md, docs/users/flai.md, docs/users/flaiover.md, design/system/flai-cli.md, design/system/flaiover-dashboard.md, design/system/work-hierarchy.md, design/issues/I-0522-a-story-whose-agent-names-a-retired-provider-can-only-be-cleared-in-a-shell.md, design/issues/summary.md]
after: [T-5053]
---
# T-5054 The guides and the design name Remove the provider in place of the command, and I-0522 is closed

## Work

It waits for T-5053, whose button, words, and cases it describes, and which the reason for closing the issue names.

- `docs/operators/index.md`: remove the row "Clear a retired provider from a story's agent" from the list under "What you still do in a shell", since the step has a button now. Add a row for the refusal to the table under "The buttons on flai serve's threads and refusals", with its two buttons and where each run shows.
- `docs/users/flaiover.md`: say under "What a refusal shows", beside the refused start of an agent, what **Remove the provider** does, and that the gateway's values go on the harness's page first.
- `docs/users/flai.md`: in "Where its model's calls go", name the button beside `--provider ""`, which still works in a shell.
- `design/system/flaiover-dashboard.md`: row B42 of "Actions a message carries" names `item.edit` with `clear_provider`, the two buttons, and this story in place of the gap.
- `design/system/flai-cli.md` and `design/system/work-hierarchy.md`: the sentences on `refuseRetiredProvider` and on the retired `provider` key say what the refusal names and carries now.

`flai check`'s finding `item.agent-provider` still names `flai edit <id> --provider ""`, since it is read where the command was typed. Leave the sentences that say so.

Then close the issue with `flai issue close I-0522 --reason "<what fixed it>"`, naming the `clear_provider` key of `item.edit` and the button on the refusal.

## Done when

- [ ] No guide and no design document says that a story's retired provider is removed only in a shell, or that `item.edit` takes no provider.
- [ ] The operators guide, the users guides, and row B42 name the button as the code labels it.
- [ ] The guards that read the operators guide, the `TestOperatorText` tests and `flaiover/src/lib/no-host-commands.test.ts`, pass without the removed row.
- [ ] I-0522 is closed with a reason that says what fixed it, and `design/issues/summary.md` no longer lists it.
- [ ] `flai check --strict` and the markdown lint pass.

## Notes
