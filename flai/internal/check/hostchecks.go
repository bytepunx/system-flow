package check

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/bytepunx/system-flow/flai/internal/config"
	"github.com/bytepunx/system-flow/flai/internal/harness"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// checksAction is the host action that runs a project's checks on this host,
// hostapi.ActionChecks, which this package cannot import: hostapi imports it.
const checksAction = "checks"

// delegateAction is the host action under which flai serve starts the
// delegate, hostapi.ActionDelegate, which this package cannot import either.
const delegateAction = "delegate"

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

// HostChecks adds what flai can say only with the host configuration read
// gives, each a warning --strict passes over, marked unchecked, on
// system-flow.yaml, so that a check scoped to a story that does not change
// system-flow.yaml leaves it out (ADR-0255): agent.harness (agentHarnesses),
// agent.refused (refusedOptions), which is on a story's own file for the
// story's own agent, checks.host-wide (hostWideChecks), host.confirm-after
// (confirmAfter), and host.providers (hostProviders). A configuration read cannot give adds only agent.harness,
// judged against Claude Code (Default) alone: what the host's harnesses refuse
// is not judged without it (ADR-0417 § 2). The caller supplies read so this
// package's tests never read the host's own file.
func HostChecks(res *Result, repo *workitem.Repo, read func() (config.Config, bool)) {
	cfg, ok := read()
	if !ok {
		agentHarnesses(res, repo, config.Config{})
		return
	}
	agentHarnesses(res, repo, cfg)
	refusedOptions(res, repo, cfg)
	hostWideChecks(res, repo, cfg)
	confirmAfter(res, repo, cfg)
	hostProviders(res, cfg)
}

// mainRoot is the project's main checkout, by which the host configuration
// names it: repo's own folder when it is no worktree of another.
func mainRoot(repo *workitem.Repo) string {
	if repo.MainRoot != "" {
		return repo.MainRoot
	}
	return repo.Root
}

// codeAgentRefused is the advisory on an option of an agent block that the
// block's harness refuses (ADR-0417 § 4).
const codeAgentRefused = "agent.refused"

// refusedOptions adds agent.refused for each option the harness of an agent
// refuses (ADR-0417 § 4): of each agent block of the manifest
// (harness.RefusedIn), on the line of the block's top-level key in
// system-flow.yaml, and of each open story's own block (RefusedStories), on
// the agent key's line in the story's file. Each names the key, the reason in
// the harness's words, and how to remove it.
func refusedOptions(res *Result, repo *workitem.Repo, cfg config.Config) {
	resolve := cfg.Agent.AdapterTypes(mainRoot(repo))
	mf := filepath.Join(repo.Root, manifest.File)
	for _, k := range repo.Manifest.KeyedAgents() {
		block, _, _ := strings.Cut(k.Key, ".")
		for _, r := range harness.RefusedIn(repo.Manifest, k.Key, resolve) {
			addHostFindingAt(res, codeAgentRefused, manifest.File, keyLine(mf, block), fmt.Sprintf("%s. It stops every start that uses it; remove it %s", r.In(k.Key), blockRemoval(k.Key, r)))
		}
	}
	items, err := repo.List(false)
	if err != nil {
		return // Run lists the same items first, and fails with this error
	}
	for _, s := range RefusedStories(repo, items, resolve) {
		path := s.Item.Path
		if rel, err := filepath.Rel(repo.Root, path); err == nil {
			path = rel
		}
		for _, r := range s.Refusals {
			addHostFindingAt(res, codeAgentRefused, path, keyLine(s.Item.Path, "agent"), fmt.Sprintf("%s's %s. flai serve does not start the story with it; remove it in the story's editor on the dashboard, or with flai edit %s %s", s.Item.ID, r, s.Item.ID, r.Removal()))
		}
	}
}

// blockRemoval is how what r refuses is removed from the manifest's agent
// block at key: the default agent's on the dashboard or with flai agent set,
// which writes that block alone; any other block's with flai manifest set,
// which writes it whole, or by hand where that command does not take the key.
// The Agents page shows no role of those blocks, so it is not named for them.
func blockRemoval(key string, r harness.Refusal) string {
	if key != "agent" {
		if _, ok := manifest.SettingFor(key); !ok {
			return "from " + manifest.File + " by hand"
		}
		return fmt.Sprintf("with flai manifest set %s=<json>, the block as JSON without it", key)
	}
	flag := r.Removal()
	if r.Role == "" {
		flag = "--unset " + r.Key
	}
	return "on the dashboard's Agents page, /settings/agents, or with flai agent set " + flag
}

// RefusedStory is an open story whose own agent block holds options its
// harness refuses, with what is refused.
type RefusedStory struct {
	Item     *workitem.Item
	Refusals []harness.Refusal
}

// RefusedStories are the stories among items, in their order, that are open,
// neither closed by the project's workflow nor archived, and whose own agent
// block holds an option its harness refuses, resolve saying what a harness's
// name is on the host (harness.RefusedItem). flai check and flai serve's
// thread both list them here, so that they name the same stories (ADR-0417
// §§ 4, 5).
func RefusedStories(repo *workitem.Repo, items []*workitem.Item, resolve harness.Resolver) []RefusedStory {
	var out []RefusedStory
	for _, it := range items {
		if it.Closed() || it.Archived {
			continue
		}
		if rs := harness.RefusedItem(repo, it, resolve); len(rs) > 0 {
			out = append(out, RefusedStory{Item: it, Refusals: rs})
		}
	}
	return out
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
	if !cfg.ActionEnabled(checksAction, mainRoot(repo)) {
		return
	}
	addHostFinding(res, "checks.host-wide", cfg.Checks.HostWideRefusal())
}

// confirmAfter adds host.confirm-after on the manifest's orchestration block
// when orchestration.permissions.confirm_after is set to more than zero and
// the delegate host action is on for the project's main checkout: flai serve
// confirms nothing by timeout while it is, so nobody is to count on the
// timeout (ADR-0433 § 8). A value that is no duration is
// manifest.orchestration's to report.
func confirmAfter(res *Result, repo *workitem.Repo, cfg config.Config) {
	p := repo.Manifest.Orchestration.Permissions
	if after, err := p.ConfirmAfterDuration(); err != nil || after == 0 || !cfg.ActionEnabled(delegateAction, mainRoot(repo)) {
		return
	}
	addHostFindingAt(res, "host.confirm-after", manifest.File, keyLine(filepath.Join(repo.Root, manifest.File), "orchestration"), fmt.Sprintf(
		"orchestration.permissions.confirm_after is %s, and nothing is confirmed by timeout while the delegate host action is on for this project, since the delegate answers the threads it would confirm (ADR-0433): remove the key with flai manifest set --unset orchestration.permissions.confirm_after, or keep it for when the action is off",
		strings.TrimSpace(p.ConfirmAfter)))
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
	addHostFindingAt(res, rule, manifest.File, 1, message)
}

// addHostFindingAt adds an advisory, unchecked warning under rule on line of
// path, relative to the project's root.
func addHostFindingAt(res *Result, rule, path string, line int, message string) {
	res.Findings = append(res.Findings, Finding{Level: Warning, Rule: rule, Path: path, Line: line,
		Message: message, advisory: true, unchecked: true})
	res.Warnings++
	res.Advisory++
}
