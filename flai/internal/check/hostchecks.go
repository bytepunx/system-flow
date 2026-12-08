package check

import (
	"os"

	"github.com/bytepunx/system-flow/flai/internal/config"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// checksAction is the host action that runs a project's checks on this host,
// hostapi.ActionChecks, which this package cannot import: hostapi imports it.
const checksAction = "checks"

// HostConfig is this host's configuration as flai serve reads it: from the
// file FLAI_CONFIG names, else ~/.flai/config.json. ok is false for a file
// that is missing or cannot be read or parsed, which is never written; flai
// serve refuses such a file itself.
func HostConfig() (cfg config.Config, ok bool) {
	data, err := os.ReadFile(config.ResolvePath(""))
	if err != nil {
		return config.Config{}, false
	}
	cfg, err = config.Parse(data)
	if err != nil {
		return config.Config{}, false
	}
	return cfg, true
}

// HostChecks adds checks.host-wide, a warning --strict passes over, on
// system-flow.yaml, when the checks host action is on for the project's main
// checkout and the host configuration read gives still holds the retired
// host-wide checks list or timeout: it reaches no project, and every checks
// run on this host is refused until the operator moves it to the projects it
// was written for or removes it (ADR-0341 §4). The message is the refusal
// every run gets, ChecksConfig.HostWideRefusal, naming the list and both
// commands. Only the host clears it, so it is marked unchecked, with the
// manifest as its path: a check scoped to a
// story that does not change system-flow.yaml leaves it out (ADR-0255). A
// configuration read cannot give, the action off, or no list held, adds
// nothing. The caller supplies read so this package's tests never read the
// host's own file.
func HostChecks(res *Result, repo *workitem.Repo, read func() (config.Config, bool)) {
	cfg, ok := read()
	if !ok || !cfg.Checks.HostWideHeld() {
		return
	}
	main := repo.MainRoot
	if main == "" {
		main = repo.Root
	}
	if !cfg.ActionEnabled(checksAction, main) {
		return
	}
	res.Findings = append(res.Findings, Finding{Level: Warning, Rule: "checks.host-wide", Path: manifest.File, Line: 1,
		Message: cfg.Checks.HostWideRefusal(), advisory: true, unchecked: true})
	res.Warnings++
	res.Advisory++
}
