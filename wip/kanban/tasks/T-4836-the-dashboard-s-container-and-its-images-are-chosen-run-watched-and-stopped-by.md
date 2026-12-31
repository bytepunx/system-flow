---
id: T-4836
type: task
nature: improvement
title: The dashboard's container and its images are chosen, run, watched, and stopped by the dashboard's domain
status: backlog
parent: S-1124
owner: agent
created: 2026-12-31T13:03:45Z
updated: 2026-12-31T14:19:15Z
transitions: []
stream: S-1124
tags: [cli]
touches: [flai/cmd/dashboard.go, flai/cmd/dashboard_agent.go, flai/cmd/dashboard_agent_test.go, flai/cmd/dashboard_folder_test.go, flai/cmd/dashboard_porthold.go, flai/cmd/dashboard_porthold_test.go, flai/cmd/dashboard_test.go, flai/cmd/dashboard_token.go, flai/cmd/dashboard_upgrade.go, flai/cmd/dashboard_versions.go, flai/cmd/dashboard_versions_test.go, flai/cmd/dashboard_watch.go, flai/cmd/dashboard_watch_test.go, flai/internal/dashboard/digests.go, flai/domains.yaml, flai/cmd/serve.go, flai/cmd/serve_project.go, flai/cmd/import_serve.go, flai/cmd/image.go, flai/cmd/root.go, flai/cmd/host.go, flai/cmd/host_prune.go, flai/cmd/host_prune_test.go, flai/internal/serve/operator_text_test.go]
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: orchestrator
      seconds: 15
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 1
          output: 12
          cache_read: 110167
          cache_write: 2306
          cost: 0.1445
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

Added by planner-S-1124 on 2026-12-31, from a scan of the names each file uses. Nothing was compiled.

- **The folder in the Work costs more tests than it saves.** 20 packages depend on `flai/internal/dashboard`, among them `serve`, `hostapi`, and `mcpserver`. Only `main` depends on `cmd`. Where the code goes instead is open until S-1117 is accepted, as the Planning notes of S-1124 say. Until then the Work stands.
- **What of `serve` the files use besides the image's verdict:** the registry of projects and dashboards, `Entry`, and the state of a connection. `dashboard stop`, `connectServe`, and `hostFlai` read or write them. Leave that part in `cmd`, or pass it in as functions.
- **The states of the watch,** such as `DashboardPortHeld`, are in `flai/internal/host`, which imports only `buildinfo`. The moved code can import it, as long as `host` does not import the moved code back.
- **Callers in other files of `cmd`:**
  - `image.go` and `serve.go` use the release options, and `serve.go` the cache of digest lists.
  - `serve_project.go` and `import_serve.go` use the settings, and `serve_project.go` the credential.
  - `host.go` uses the watch, and `host_prune.go` the record of the container.
  - `root.go` holds what tests replace: the health and port probes, the process table, the sleep, and the releases.
- **`short`** is used by about ten other files of `cmd`, so it stays there.
- **The tests to account for:** 80 functions in six files. 18 call a function directly and can move as they are. The other 62 run the command, so each is rewritten or split.
- **`fakeRunner`, `runWith`, and `runWithApp`** are defined in `dashboard_test.go`, and 14 other test files use them. Keep them in `cmd` under their names.
- **The operator text guard,** `flai/internal/serve/operator_text_test.go`, reads `flai/cmd` by folder. Text that leaves the folder leaves the guard with nothing failing. Add the new package to its `opScanned`.
