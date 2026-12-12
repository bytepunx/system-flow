package check

import (
	"fmt"
	"maps"
	"os"
	"slices"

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

// HostChecks adds what the host configuration read gives holds that only the
// host clears, each a warning --strict passes over, marked unchecked, with
// system-flow.yaml as its path, so that a check scoped to a story that does
// not change system-flow.yaml leaves it out (ADR-0255): agent.harness
// (agentHarnesses), checks.host-wide (hostWideChecks), and host.providers
// (hostProviders). A configuration read cannot give adds only agent.harness,
// judged against Claude Code (Default) alone. The caller supplies read so
// this package's tests never read the host's own file.
func HostChecks(res *Result, repo *workitem.Repo, read func() (config.Config, bool)) {
	cfg, ok := read()
	if !ok {
		agentHarnesses(res, repo, config.Config{})
		return
	}
	agentHarnesses(res, repo, cfg)
	hostWideChecks(res, repo, cfg)
	hostProviders(res, cfg)
}

// hostWideChecks adds checks.host-wide when the checks host action is on for
// the project's main checkout and cfg still holds the retired host-wide
// checks list or timeout: it reaches no project, and every checks run on this
// host is refused until the operator moves it to the projects it was written
// for or removes it (ADR-0341 §4). The message is the refusal every run gets,
// ChecksConfig.HostWideRefusal, naming the list and both commands. The
// action off, or no list held, adds nothing.
func hostWideChecks(res *Result, repo *workitem.Repo, cfg config.Config) {
	if !cfg.Checks.HostWideHeld() {
		return
	}
	main := repo.MainRoot
	if main == "" {
		main = repo.Root
	}
	if !cfg.ActionEnabled(checksAction, main) {
		return
	}
	addHostFinding(res, "checks.host-wide", cfg.Checks.HostWideRefusal())
}

// hostProviders adds host.providers for each entry of cfg's agent.providers,
// which ADR-0369 retires: nothing reads it, and a harness carries its own
// provider. Each names the harness setting that replaces it with the entry's
// values (manifest.HarnessAdvice).
func hostProviders(res *Result, cfg config.Config) {
	for _, name := range slices.Sorted(maps.Keys(cfg.Agent.Providers)) {
		addHostFinding(res, "host.providers", fmt.Sprintf("agent.providers.%s in the host configuration is retired (ADR-0369): a harness carries its own provider, and nothing reads this entry; set its values on the harness its agents run on with %s, then remove agent.providers.%s from %s", name, manifest.HarnessAdvice("", cfg.Agent.Providers[name]), name, config.ResolvePath("")))
	}
}

// addHostFinding adds an advisory, unchecked warning under rule on
// system-flow.yaml's first line.
func addHostFinding(res *Result, rule, message string) {
	res.Findings = append(res.Findings, Finding{Level: Warning, Rule: rule, Path: manifest.File, Line: 1,
		Message: message, advisory: true, unchecked: true})
	res.Warnings++
	res.Advisory++
}
