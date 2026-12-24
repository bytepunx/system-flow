---
id: T-4488
type: task
nature: improvement
title: The flai design and guides describe an agent refusal's actions, and the operators guide drops the rows this story removes
status: backlog
parent: S-1056
owner: alex
created: 2026-12-23T20:59:18Z
updated: 2026-12-23T20:59:18Z
transitions: []
stream: S-1056
tags: [cli]
touches: [design/system/flai-cli.md, docs/operators/index.md, docs/users/flai.md]
after: [T-4487]
---
# T-4488 The flai design and guides describe an agent refusal's actions, and the operators guide drops the rows this story removes

## Work

- `design/system/flai-cli.md`: where it describes flai serve's agent start, restart, and commit, say that each refusal carries its actions, and which.
- `docs/operators/index.md` § What you still do in a shell: drop the rows S-1030 recorded as gaps for B41, B43 (the `--key-env` part), B44, B45 (the deny-protected part), B46, B48–B51, and B75, and keep the rows for setting a key's variable and turning on `auto-approve`, with their reasons.
- `docs/users/flai.md`: change the quoted start refusals to their new words.

## Done when

- [ ] The three documents match the refusals as T-4485, T-4486, and T-4487 left them, and the markdown lint passes.

## Notes

Last layer.
