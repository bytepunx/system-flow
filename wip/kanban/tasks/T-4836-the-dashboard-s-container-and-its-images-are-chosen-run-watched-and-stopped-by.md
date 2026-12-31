---
id: T-4836
type: task
nature: improvement
title: The dashboard's container and its images are chosen, run, watched, and stopped by the dashboard's domain
status: backlog
parent: S-1124
owner: agent
created: 2026-12-31T13:03:45Z
updated: 2026-12-31T13:03:45Z
transitions: []
stream: S-1124
tags: [cli]
touches: [flai/cmd/dashboard.go, flai/cmd/dashboard_agent.go, flai/cmd/dashboard_agent_test.go, flai/cmd/dashboard_folder_test.go, flai/cmd/dashboard_porthold.go, flai/cmd/dashboard_porthold_test.go, flai/cmd/dashboard_test.go, flai/cmd/dashboard_token.go, flai/cmd/dashboard_upgrade.go, flai/cmd/dashboard_versions.go, flai/cmd/dashboard_versions_test.go, flai/cmd/dashboard_watch.go, flai/cmd/dashboard_watch_test.go, flai/internal/dashboard/digests.go, flai/domains.yaml]
---
# T-4836 The dashboard's container and its images are chosen, run, watched, and stopped by the dashboard's domain

## Work

Criteria 1 to 5 for the dashboard. It waits for nothing.

Follow the section of `code-domains.md` on what an entry point keeps. Move into `flai/internal/dashboard`, in files of their own, the functions of `dashboard.go` and its neighbours that decide or run: the settings read, the image chosen, pulled, or built, the container run, watched, and stopped, the port's holder, and the token. Docker stays behind `execx.Runner`.

The functions return data and typed errors, and `cmd` prints. Then move or split the tests as that section says, and keep the list of each test function in the narrative.

`dashboard.go` reads `serve.ImageVerdict` for the image flai serve measured. Pass the verdict in, so that the dashboard's domain does not import `serve`.

## Done when

- The package imports neither Cobra, `cmd`, nor `serve`.
- The tests cover a pull that fails, an image with no manifest for the host, an unsigned image refused and allowed, a port another process holds, Docker missing, and a container that ends.
- The list accounts for every test function there was before, and the tests of `./cmd` and `./internal/dashboard` pass, those that need real git too.

## Notes
