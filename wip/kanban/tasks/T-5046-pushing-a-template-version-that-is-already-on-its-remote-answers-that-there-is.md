---
id: T-5046
type: task
nature: improvement
title: Pushing a template version that is already on its remote answers that there is nothing to push
status: backlog
parent: S-1168
owner: alex
created: 2027-01-02T12:03:47Z
updated: 2027-01-02T12:03:47Z
transitions: []
stream: S-1168
tags: [cli]
touches: [flai/internal/publish/publish.go, flai/internal/publish/publish_test.go, flai/cmd/template.go, flai/cmd/template_push_test.go, design/system/flai-cli.md, design/system/template.md, docs/contributors/template.md, docs/users/flai.md, docs/users/flai-reference.md]
---
# T-5046 Pushing a template version that is already on its remote answers that there is nothing to push

## Work

It waits for no task. A button may be pressed twice, and today the second `flai template push --tag` of one version fails with "tag v1.2.0 already exists", though nothing is wrong.

In `publish.Run` (`flai/internal/publish/publish.go`), when `--tag` is given without `--force` and `v<version>` is on the remote already:

- **The remote's branch has the same contents as the local template.** The result is `nothing_to_push`, with the version and the tag, and nothing is committed, tagged, or pushed.
- **The contents differ.** It is refused as now. The words say that the version is published already with other contents, and that a new version has to be released.

A push whose branch reached the remote and whose tag did not stays as it is: the next run sends the tag alone.

`flai template push` prints "nothing to push" for the new case. Say the new behaviour where a refused tag is described: the command's long help, from which `make flai-reference` writes `docs/users/flai-reference.md`, the command's row in `design/system/flai-cli.md`, `design/system/template.md` § "Publishing a template", `docs/contributors/template.md` § "Publishing", and `docs/users/flai.md` § "Publish a template".

## Done when

- [ ] Tests cover: a second push of a tagged version with the same contents, which changes nothing and exits 0; one with other contents, refused and nothing pushed; a branch on the remote without its tag, where only the tag is sent; and a remote that cannot be reached, whose git error comes back as it is.
- [ ] `--force` still replaces a tag.
- [ ] The five documents say what a second push does, and `flai test` on the changed paths passes.

## Notes
