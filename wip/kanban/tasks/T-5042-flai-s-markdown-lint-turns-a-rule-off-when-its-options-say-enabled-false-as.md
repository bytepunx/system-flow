---
id: T-5042
type: task
nature: remediation
title: "flai's markdown lint turns a rule off when its options say enabled: false, as markdownlint does"
status: in-progress
parent: S-1166
owner: alex
created: 2027-01-02T11:58:43Z
updated: 2027-01-02T12:58:55Z
transitions:
  - to: ready
    at: 2027-01-02T12:58:55Z
    by: agent-S-1166
  - to: in-progress
    at: 2027-01-02T12:58:55Z
    by: agent-S-1166
stream: S-1166
tags: [cli, mdlint]
touches: [flai/internal/mdlint/config.go, flai/internal/mdlint/mdlint_test.go, docs/users/flai.md, design/system/flai-cli.md]
---
# T-5042 flai's markdown lint turns a rule off when its options say enabled: false, as markdownlint does

## Work

It waits for no task.

`build` in `flai/internal/mdlint/config.go` turns a rule on whenever its value is an object. markdownlint 0.42.2, which the pinned markdownlint-cli2 runs, reads the object's `enabled` in `getEffectiveConfig`, in `lib/markdownlint.mjs`:

```js
enabled = (valueObject.enabled === undefined) || !!valueObject.enabled;
```

- In `build`, read `enabled` from a rule's object by the same test. Without the key the rule is on. With it, the rule is on only when the value is true in JavaScript's sense: `false`, `null`, `0`, and an empty string turn it off, and any other value, the string `"false"` among them, turns it on.
- Leave the rest of the loop as it is. A later key already replaces an earlier one's state and options whole, and a key that is an alias or a tag already reaches each rule it names, so both hold for `enabled` too.
- Raise `RulesVersion` from 2 to 3. The findings an older flai kept under `.flai-cache` for a configuration with `enabled: false` name a rule that is now off, and the configuration's bytes do not change with the fix.
- In `docs/users/flai.md`, § Check the repository, add one sentence to the paragraph that begins "So a `.markdownlint-cli2.yaml` that only ignores paths": a rule whose options hold `enabled: false` is off, as `false` alone makes it.
- In `design/system/flai-cli.md`, add one sentence to the paragraph that begins "`mdlint.Load` takes the rules from the file markdownlint-cli2 takes them from": `build` reads a rule's `enabled` as markdownlint's `getEffectiveConfig` does.

`severity` stays unread. markdownlint-cli2 still reports a rule set to `severity: warning`, and only its exit status differs, so that is another matter than a rule turned off.

Check the expectations of the new test against the pinned markdownlint-cli2 in a scratch folder, as S-1103 did for its own. The planner read them in the source and did not run them.

## Done when

- [ ] A test in `flai/internal/mdlint/mdlint_test.go` reproduces I-0615: with `MD022: {enabled: false}`, a heading with text directly below it has no MD022 finding. It fails on the code before this task.
- [ ] Its cases cover a rule that is off: `enabled: false` beside another option, on an alias, on a tag, and in a file reached through `extends`; and `enabled` given as `null`, `0`, and an empty string.
- [ ] Its cases cover a rule that is on: no `enabled` key, `enabled: true` under `default: false` with the rule's other options still applied, and `enabled: "false"`, a string.
- [ ] Its cases cover the order of keys: `headings: {enabled: false}` followed by `MD022: true` leaves MD022 on, and the other way round leaves it off.
- [ ] `RulesVersion` is 3, and the tests in `kept_test.go` pass unchanged.
- [ ] Both documents say what the code does, each with its `updated` date moved on.
- [ ] `flai test` passes on the changed paths, and `flai test --suite integration-changed flai/internal/mdlint/config.go` passes, which covers the packages that import the lint and its fixtures.

## Notes
