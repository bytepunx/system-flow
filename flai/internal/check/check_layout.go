package check

import (
	"cmp"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/goccy/go-yaml"
	"github.com/goccy/go-yaml/ast"
	"github.com/goccy/go-yaml/parser"

	"github.com/bytepunx/system-flow/flai/internal/config"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/workflow"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// codeTestsRetired is the advisory on a test tier that sets queue, with or
// without when (ADR-0323 §3, ADR-0359 §5).
const codeTestsRetired = "manifest.tests-retired"

func (c *checker) layout() {
	m := c.repo.Manifest
	// API responses name the project by this key (ADR-0024). A warning now;
	// an error after the template minor that ships the requirement.
	if strings.TrimSpace(m.Key) == "" {
		mf := filepath.Join(c.repo.Root, "system-flow.yaml")
		c.add(Warning, "manifest.key", mf, keyLine(mf, "name"), "system-flow.yaml has no key; add a short one (for example the project's initials), which the dashboard's API and a hub use to name this project")
	}
	if err := m.Agent.Validate(); err != nil {
		mf := filepath.Join(c.repo.Root, "system-flow.yaml")
		c.add(Error, "manifest.agent", mf, keyLine(mf, "agent"), "%s; flai agent set replaces it", err)
	}
	if _, err := m.Issues.StoryAfterDuration(); err != nil {
		mf := filepath.Join(c.repo.Root, "system-flow.yaml")
		c.add(Error, "manifest.issues", mf, keyLine(mf, "issues"), "%v", err)
	}
	for _, msg := range m.Planning.Errors() {
		mf := filepath.Join(c.repo.Root, "system-flow.yaml")
		c.add(Error, "manifest.planning", mf, keyLine(mf, "planning"), "%s", msg)
	}
	for _, msg := range m.Orchestration.Errors() {
		mf := filepath.Join(c.repo.Root, "system-flow.yaml")
		c.add(Error, "manifest.orchestration", mf, keyLine(mf, "orchestration"), "%s", msg)
	}
	c.roleErrors()
	for _, msg := range m.Analysis.Errors() {
		mf := filepath.Join(c.repo.Root, "system-flow.yaml")
		c.add(Error, "manifest.analysis", mf, keyLine(mf, "analysis"), "%s", msg)
	}
	for _, msg := range m.Digest.Errors() {
		mf := filepath.Join(c.repo.Root, "system-flow.yaml")
		c.add(Error, "manifest.digest", mf, keyLine(mf, "digest"), "%s", msg)
	}
	for _, msg := range m.Threads.Errors() {
		mf := filepath.Join(c.repo.Root, "system-flow.yaml")
		c.add(Error, "manifest.threads", mf, keyLine(mf, "threads"), "%s", msg)
	}
	for _, msg := range m.TestErrors() {
		mf := filepath.Join(c.repo.Root, "system-flow.yaml")
		c.add(Error, "manifest.tests", mf, keyLine(mf, "tests"), "%s", msg)
	}
	for _, msg := range m.TestWarnings() {
		mf := filepath.Join(c.repo.Root, "system-flow.yaml")
		c.add(Warning, "manifest.tests-timeout", mf, keyLine(mf, "tests"), "%s", msg)
	}
	c.retiredQueueKeys()
	for _, msg := range m.ProjectErrors(os.DirFS(c.repo.Root)) {
		mf := filepath.Join(c.repo.Root, "system-flow.yaml")
		c.add(Error, "manifest.projects", mf, keyLine(mf, "projects"), "%s", msg)
	}
	for _, msg := range m.ComponentErrors(os.DirFS(c.repo.Root)) {
		mf := filepath.Join(c.repo.Root, "system-flow.yaml")
		c.add(Error, "manifest.components", mf, keyLine(mf, "projects"), "%s", msg)
	}
	for _, msg := range m.InstallErrors() {
		mf := filepath.Join(c.repo.Root, "system-flow.yaml")
		c.add(Error, "manifest.install", mf, keyLine(mf, "projects"), "%s", msg)
	}
	c.retiredProviders()
	// the kluster: block (S-0577, ADR-0254): each finding names its key
	for _, msg := range m.KlusterErrors(os.DirFS(c.repo.Root)) {
		mf := filepath.Join(c.repo.Root, "system-flow.yaml")
		c.add(Error, "manifest.kluster", mf, keyLine(mf, "kluster"), "%s", msg)
	}
	c.sharedPatterns()
	if m.Template.Version != "" {
		if _, err := os.Stat(filepath.Join(c.repo.Root, "system-flow.lock.yaml")); err != nil {
			c.add(Warning, "layout.lock", filepath.Join(c.repo.Root, "system-flow.yaml"), keyLine(filepath.Join(c.repo.Root, "system-flow.yaml"), "template"), "template %s is recorded but there is no system-flow.lock.yaml; run flai upgrade --relock", m.Template.Version)
		}
	}
	for key, subs := range map[string][]string{
		"design": {"adrs", "system", "tech", "conventions"},
		"docs":   nil,
		"wip":    {"kanban", "agents", "archive"},
	} {
		dir := m.Dir(c.repo.Root, key)
		if st, err := os.Stat(dir); err != nil || !st.IsDir() {
			c.add(Error, "layout.folder", c.repo.Root, 1, "layout.%s folder %q does not exist", key, m.Layout[key])
			continue
		}
		for _, sub := range subs {
			if st, err := os.Stat(filepath.Join(dir, sub)); err != nil || !st.IsDir() {
				c.add(Warning, "layout.subfolder", dir, 1, "%s/%s is missing", m.Layout[key], sub)
			}
		}
	}
	for _, sub := range []string{"epics", "stories", "tasks"} {
		if st, err := os.Stat(filepath.Join(c.repo.KanbanDir(), sub)); err != nil || !st.IsDir() {
			c.add(Warning, "layout.subfolder", c.repo.KanbanDir(), 1, "kanban/%s is missing", sub)
		}
	}
	c.cacheIgnored()
}

// retiredProviders advises, under manifest.providers, of each entry of the
// manifest's providers, and, under manifest.provider, of each of its agents
// that names a provider (manifest.AgentProviders), which ADR-0369 retires,
// each a warning --strict passes over, as a retired key is (ADR-0323 §3), on
// its block's line and naming the harness setting that replaces it with the
// values the manifest has (manifest.HarnessAdvice).
func (c *checker) retiredProviders() {
	m := c.repo.Manifest
	mf := filepath.Join(c.repo.Root, manifest.File)
	for _, name := range slices.Sorted(maps.Keys(m.Providers)) {
		c.advise("manifest.providers", mf, keyLine(mf, "providers"), "providers.%s is retired (ADR-0369): a harness carries its own provider, and nothing reads this entry; set its values on the harness its agents run on with %s, and remove providers.%s from %s", name, manifest.HarnessAdvice("", m.Providers[name]), name, manifest.File)
	}
	for _, a := range m.AgentProviders() {
		block, _, _ := strings.Cut(a.Key, ".")
		c.advise("manifest.provider", mf, keyLine(mf, block), "%s.provider %s is retired (ADR-0369): a harness carries its own provider, and an agent that names one is not started; set the gateway on the harness the agent runs on with %s, and remove %s.provider from %s", a.Key, a.Provider, manifest.HarnessAdvice(a.Harness, m.Providers[a.Provider]), a.Key, manifest.File)
	}
}

// codeAgentHarness is the advisory on an agent of the manifest whose harness
// the host does not list for the project (ADR-0372 § 1).
const codeAgentHarness = "agent.harness"

// agentHarnesses adds agent.harness for each agent block of the manifest
// (manifest.KeyedAgents), and each role under one, whose harness is not
// empty, not none, not an adapter type, which still resolves for a manifest
// older than ADR-0372 (manifest.StartableHarnesses), and not a name cfg's
// list of the project's harnesses holds, for the project whose main checkout
// is repo's (config.AgentStart.ProjectHarnesses); a configuration that could
// not be read is the zero cfg, whose list is Claude Code (Default) alone.
// Each is a warning --strict passes over, marked unchecked with
// system-flow.yaml as its path, as the host's other findings are
// (addHostFinding): the host's harnesses are not the repository's, so a check
// on another host or in CI, which lists none of the operator's, must not fail
// (ADR-0372 § 1). It is on the line of the block's top-level key, and names
// the key, the dashboard's Harnesses page, the command that adds the harness,
// and the names the project has.
func agentHarnesses(res *Result, repo *workitem.Repo, cfg config.Config) {
	var listed []string
	for _, h := range cfg.Agent.ProjectHarnesses(mainRoot(repo)) {
		listed = append(listed, h.Name)
	}
	types := manifest.StartableHarnesses()
	mf := filepath.Join(repo.Root, manifest.File)
	warn := func(key, harness string) {
		if harness == "" || harness == manifest.HarnessNone || slices.Contains(types, harness) || slices.Contains(listed, harness) {
			return
		}
		block, _, _ := strings.Cut(key, ".")
		res.Findings = append(res.Findings, Finding{Level: Warning, Rule: codeAgentHarness, Path: manifest.File, Line: keyLine(mf, block),
			Message: fmt.Sprintf("%s names harness %q, which the host does not list for this project; add it on the dashboard's Harnesses page, /settings/harnesses, or with flai serve agent harness %q --add --type <type>, <type> one of %s, or name one the project has (%s)",
				key, harness, harness, strings.Join(types, ", "), strings.Join(listed, ", ")),
			advisory: true, unchecked: true})
		res.Warnings++
		res.Advisory++
	}
	for _, k := range repo.Manifest.KeyedAgents() {
		warn(k.Key, k.Agent.Harness)
		for _, n := range k.Agent.RoleNames() {
			warn(k.Key+".roles."+n, k.Agent.Roles[n].Harness)
		}
	}
}

// itemProvider advises, under item.agent-provider, of an open item whose
// agent names a provider, which ADR-0369 retires, a warning --strict passes
// over, on its agent key's line and naming the harness setting that replaces
// it (manifest.HarnessAdvice); a done, cancelled, or archived item is history
// and is left alone. A work item write (RunItemWrite) leaves it out, so that a
// story created while the project's default agent still names a provider,
// which the story copies and manifest.provider reports, is not refused for it.
func (c *checker) itemProvider(it *workitem.Item) {
	if c.write != nil || it.Agent == nil || it.Agent.Provider == "" || it.Closed() || it.Archived {
		return
	}
	advice := manifest.HarnessAdvice(it.Agent.Harness, c.repo.Manifest.Providers[it.Agent.Provider])
	c.advise("item.agent-provider", it.Path, keyLine(it.Path, "agent"), "agent.provider %s is retired (ADR-0369): a harness carries its own provider, and an agent that names one is not started; set the gateway on the harness the agent runs on with %s, and remove the provider with flai edit %s --provider \"\"", it.Agent.Provider, advice, it.ID)
}

// sharedPatterns reports each pattern of claims.shared that is not valid, on
// its line of the manifest: it frees nothing (ADR-0096).
func (c *checker) sharedPatterns() {
	errs := c.repo.SharedClaims().Errors() // as the file has them, like the lines
	if len(errs) == 0 {
		return
	}
	mf := filepath.Join(c.repo.Root, manifest.File)
	data, _ := os.ReadFile(mf) // without it, each is reported on line 1
	lines := manifest.SharedLines(data)
	for _, e := range errs {
		line := 1
		if e.Index < len(lines) {
			line = lines[e.Index]
		}
		c.add(Error, "manifest.claims", mf, line, "%s; until it is fixed it frees nothing", e)
	}
}

// retiredQueueKeys advises each test tier that sets queue, with or without
// when, under manifest.tests-retired, on its queue key's line (ADR-0323 §3,
// ADR-0359 §5); --strict passes over it, so that a project that still sets
// them is not refused. While flai honours a tier's keys, the project having
// no workflow file or one that gives none of ADR-0312's keys (ADR-0323 §2),
// or, for a queue tier that gives when, one whose transitions give no
// verify.when, the first such tier's advice gives the lines to write into
// the workflow file in their place, its when included, or for flai upgrade
// to add it with, the others' point at it; a queue tier whose suite stays in
// the move to review without a condition is told to take a suite of its own,
// and one whose suite's tiers give different when lists is told the lines
// give their union. Each such advice says flai ignores queue and when once a
// transition's verify gives when. A workflow file flai check finds refused
// runs the baseline in its place, so its tiers get that advice too. Once the
// file names suites, a queue without when is told that flai ignores it and
// to remove it, and once it gives verify.when, so is a queue with when.
func (c *checker) retiredQueueKeys() {
	tests := c.repo.Manifest.Tests
	tiers := make([]workflow.QueueTier, len(tests))
	for i, t := range tests {
		tiers[i] = workflow.QueueTier{Name: strings.TrimSpace(t.Name), Suite: strings.TrimSpace(t.Suite), Queue: t.Queue, Manual: t.Manual, When: t.When}
	}
	mig := workflow.MigrateQueueKeys(tiers)
	if !mig.Keys {
		return
	}
	mf := filepath.Join(c.repo.Root, manifest.File)
	data, _ := os.ReadFile(mf) // without it, each is reported on the tests key's line
	file, _ := parser.ParseBytes(data, 0)
	rel := c.workflowRel()
	// the baseline, which a project without the file or with one refused
	// runs, gives ADR-0312's keys, but is not a file that decides
	flow := c.repo.Flow()
	decides := flow.Path != workflow.BaselinePath && flow.UsesSuiteKeys()
	gives := decides && flow.GivesVerifyWhen()
	write := "write into " + rel
	if _, err := os.Stat(filepath.Join(c.repo.Root, filepath.FromSlash(rel))); err != nil {
		write = "run flai upgrade, which adds " + rel + " with"
	}
	first := ""
	for i, t := range tests {
		keys := retiredKeys(t)
		if keys == "" {
			continue
		}
		tier := fmt.Sprintf("tests[%d] (tier %q)", i, t.Name)
		line := tierKeyLine(file, i, keyLine(mf, "tests"))
		when := len(t.When) > 0
		switch {
		case gives:
			c.advise(codeTestsRetired, mf, line, "%s sets %s, which flai ignores: a transition's verify in %s gives when, so the close-out, the acceptance, and the batch run what its verify, its when, and verify_at say (ADR-0359 §5); remove %s from the tier", tier, keys, rel, keys)
			continue
		case decides && !when:
			c.advise(codeTestsRetired, mf, line, "%s sets %s without when, which flai ignores: %s names suites, so the close-out and the batch run what its verify and verify_at say (ADR-0323 §2); remove %s from the tier", tier, keys, rel, keys)
			continue
		}
		msg := fmt.Sprintf("%s sets %s without when, which ADR-0323 retires: in its place, %s ", tier, keys, write)
		if when {
			msg = fmt.Sprintf("%s sets %s, which ADR-0359 retires: in their place, %s ", tier, keys, write)
		}
		if first == "" {
			first = tier
			msg += "these lines: " + mig.Lines()
		} else {
			msg += "the lines the advice on " + first + " gives"
		}
		msg += ". Then remove " + keys + " from the tier"
		for _, mx := range mig.Mixed {
			if mx.Tier != tiers[i].Name {
				continue
			}
			if when {
				msg += fmt.Sprintf(". Its suite %s also has tiers that are not queue tiers with when, so the lines keep the suite in the move to review without a when; to leave the tier to the batch for a story its when does not match, give it a suite of its own", mx.Suite)
			} else {
				msg += fmt.Sprintf(". Its suite %s also has tiers the close-out runs, so the lines keep the suite in the move to review; to leave the tier to the batch, give it a suite of its own", mx.Suite)
			}
		}
		suite := cmp.Or(tiers[i].Suite, tiers[i].Name)
		if when && slices.Contains(mig.Unioned, suite) {
			msg += ". The tiers of its suite give different when lists, so the lines give the suite their union, which runs them for a story any of the patterns matches"
		}
		if when {
			msg += ". Once a transition's verify gives when, flai ignores queue and when on every tier (ADR-0359 §5)"
		}
		c.advise(codeTestsRetired, mf, line, "%s", msg)
	}
}

// roleErrors reports what is wrong with the manifest's roles, each on the
// line of the key it names, or of the nearest block above it that is there.
func (c *checker) roleErrors() {
	msgs := c.repo.Manifest.RoleErrors()
	if len(msgs) == 0 {
		return
	}
	mf := filepath.Join(c.repo.Root, manifest.File)
	data, _ := os.ReadFile(mf) // without it, each is reported on the roles key's line
	file, _ := parser.ParseBytes(data, 0)
	for _, msg := range msgs {
		key, _, _ := strings.Cut(msg, " ")
		c.add(Error, "manifest.roles", mf, nestedKeyLine(file, strings.Split(key, "."), keyLine(mf, "roles")), "%s", msg)
	}
}

// nestedKeyLine is the line of the key at path in the parsed file, or of the
// deepest block on the way to it that is there; fallback when the file did
// not parse or has not the first.
func nestedKeyLine(file *ast.File, path []string, fallback int) int {
	if file == nil || len(file.Docs) == 0 {
		return fallback
	}
	line := fallback
	node := file.Docs[0].Body
	for _, key := range path {
		var pairs []*ast.MappingValueNode
		switch n := node.(type) {
		case *ast.MappingNode:
			pairs = n.Values
		case *ast.MappingValueNode:
			pairs = []*ast.MappingValueNode{n}
		}
		i := slices.IndexFunc(pairs, func(kv *ast.MappingValueNode) bool {
			tok := kv.Key.GetToken()
			return tok != nil && tok.Value == key
		})
		if i < 0 {
			break
		}
		line, node = pairs[i].Key.GetToken().Position.Line, pairs[i].Value
	}
	return line
}

// retiredKeys names the retired keys tier t sets: "queue" for a queue
// without when, "queue and when" for a queue with when (ADR-0359 §5); empty
// otherwise.
func retiredKeys(t manifest.TestTier) string {
	switch {
	case t.Queue && len(t.When) == 0:
		return "queue"
	case t.Queue:
		return "queue and when"
	}
	return ""
}

// tierKeyLine is the line of the queue key of tests[i] in the parsed
// manifest file, else of its when key, else of the tier's entry; fallback
// when the file did not parse or has no such entry.
func tierKeyLine(file *ast.File, i, fallback int) int {
	if file == nil {
		return fallback
	}
	path, err := yaml.PathString(fmt.Sprintf("$.tests[%d]", i))
	if err != nil {
		return fallback
	}
	node, err := path.FilterFile(file)
	if err != nil || node == nil {
		return fallback
	}
	var pairs []*ast.MappingValueNode
	switch n := node.(type) {
	case *ast.MappingNode:
		pairs = n.Values
	case *ast.MappingValueNode:
		pairs = []*ast.MappingValueNode{n}
	}
	for _, key := range []string{"queue", "when"} {
		for _, kv := range pairs {
			if tok := kv.Key.GetToken(); tok != nil && tok.Value == key {
				return tok.Position.Line
			}
		}
	}
	if tok := node.GetToken(); tok != nil {
		return tok.Position.Line
	}
	return fallback
}

// cacheIgnored refuses a repository whose .flai-cache (dashboard token,
// worktrees, tool caches) could be committed (ADR-0018).
func (c *checker) cacheIgnored() {
	cache := filepath.Join(c.repo.Root, ".flai-cache")
	if st, err := os.Stat(cache); err != nil || !st.IsDir() {
		return
	}
	gi := filepath.Join(c.repo.Root, ".gitignore")
	data, err := os.ReadFile(gi)
	if err != nil {
		c.add(Error, "layout.gitignore", c.repo.Root, 1, ".flai-cache/ exists but there is no .gitignore; it holds the dashboard token and must be ignored")
		return
	}
	for _, line := range strings.Split(string(data), "\n") {
		switch strings.TrimSpace(line) {
		case ".flai-cache", ".flai-cache/", "/.flai-cache", "/.flai-cache/":
			return
		}
	}
	c.add(Error, "layout.gitignore", gi, 1, ".flai-cache/ is not ignored; it holds the dashboard token and must be")
}

var requiredHeadings = map[string][]string{
	workitem.Epic:  {"## Outcome", "## Stories", "## Notes"},
	workitem.Story: {"## Goal", "## Acceptance criteria", "## Tasks", "## Notes"},
	workitem.Task:  {"## Work", "## Done when", "## Notes"},
}
