package serve

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/bytepunx/system-flow/flai/internal/config"
	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/harness"
	"github.com/bytepunx/system-flow/flai/internal/hostapi"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/mdlint"
	"github.com/bytepunx/system-flow/flai/internal/roles"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/usage"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// Checking each new Claude Code against permission_prompt (S-0286,
// ADR-0106). A Claude Code release once changed the answer it accepts from
// the permission prompt tool, and the first sign was a story whose agent
// hung. So when flai serve starts, and at each look that may start a
// claude-code agent, it reads the version of the claude it runs; a version
// this host has no record of is checked once, beside the agents, never
// before them: one headless claude -p, with the adapter's own permission
// arguments on the cheapest model, is asked to Write a file in the .claude/
// folder of an in-progress story's worktree in a scratch project whose
// auto-approve is on. The file holding what was asked is a pass; anything
// else is a failure, recorded with what Claude Code said, and told on a
// thread to the operator of every served project whose agents run
// claude-code. A version with a record is not checked again, whatever its
// outcome. A check whose claude ends on the harness's usage limit, as the
// usage reader reads it from the check's stream-json, has no outcome
// (ADR-0270): nothing is recorded, no thread is opened, and the version is
// held until the limit resets, or claudeCheckLimitHold when no reset time is
// named, and then checked again.
//
// The check runs through the provider of the claude-code harness a served
// project's default agent starts on (S-0360, ADR-0369 § 3), as that agent's
// model calls do: the claude-code adapter's provider environment, the haiku
// alias resolved through the harness's models, and the key copied from its
// variable. So a version is checked, and recorded, once for each such
// harness that carries a provider, under the harness's name, and once for
// Anthropic, recorded as anthropic, for the projects whose harness carries
// none. A provider whose key's variable is unset or empty is not checked,
// and nothing is recorded for it; a failure is told to the projects whose
// harness the check ran through.
//
// A claude-code agent on the container harness runs the Claude Code its
// image holds, not the host's (S-0618). When a container start reads from
// the image a version that has no record through the provider of the
// harness it starts on, the same check is made inside the image, beside the
// start: the
// image's claude, in a docker run of the image with the scratch folder
// mounted at its host path, the operator's login, and the network and the
// provider's variables a story's container gets, with the image's own flai
// as its MCP server on stdio against the scratch configuration. Stdio,
// because over HTTP permission_prompt auto-approves only the agent flai
// serve runs for the story (ADR-0243), which a scratch project has none of.
// Its record names the image, and a failure is told to the project whose
// agent's start read the version.

// Outcomes of a check of a Claude Code version.
const (
	ClaudeCheckPassed = "passed"
	ClaudeCheckFailed = "failed"
)

// ClaudeCheckAnthropic is what a check that ran through no provider, straight
// to Anthropic, is recorded under.
const ClaudeCheckAnthropic = "anthropic"

// ClaudeCheck is this host's record of checking one Claude Code version.
type ClaudeCheck struct {
	Checked string `json:"checked"`         // when, RFC 3339
	Program string `json:"program"`         // the claude that was run, symbolic links followed; the image's, for a check in an image
	Image   string `json:"image,omitempty"` // the agent image the check ran in, none for the host's claude
	Outcome string `json:"outcome"`         // ClaudeCheckPassed or ClaudeCheckFailed
	Error   string `json:"error,omitempty"` // what went wrong and what Claude Code said, on a failure
}

const (
	// claudeCheckModel is the cheapest model Claude Code names.
	claudeCheckModel = "haiku"
	// claudeCheckTimeout bounds the headless run: an answer the prompt
	// cannot give leaves it waiting.
	claudeCheckTimeout = 5 * time.Minute
	// claudeVersionTimeout bounds claude --version.
	claudeVersionTimeout = 30 * time.Second
	// claudeCheckAgent is who the scratch project's MCP server serves.
	claudeCheckAgent = "flai-check"
	// claudeCheckFile is what is written, below the scratch story's worktree.
	claudeCheckFile = ".claude/flai-check.md"
	// claudeCheckAuthor opens the thread a failure is told on.
	claudeCheckAuthor = "flai serve"
	// claudeCheckLines is how many lines of Claude Code's output a failure quotes.
	claudeCheckLines = 20
	// claudeCheckLimitHold is how long a check refused on the usage limit
	// with no reset time named holds its version (ADR-0270).
	claudeCheckLimitHold = time.Hour
)

func (d Dir) claudeChecksFile() string { return filepath.Join(string(d), "claude-checks.json") }

// claudeChecks reads the record of each Claude Code version checked, by
// version and then by the provider the check ran through; none is an empty
// map. A version recorded before checks were made per provider, one record
// where its providers would be, counts as checked through anthropic.
func (d Dir) claudeChecks() (map[string]map[string]ClaudeCheck, error) {
	out := map[string]map[string]ClaudeCheck{}
	data, err := os.ReadFile(d.claudeChecksFile())
	if errors.Is(err, os.ErrNotExist) {
		return out, nil
	}
	if err != nil {
		return nil, err
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("%s: %w", d.claudeChecksFile(), err)
	}
	for version, value := range raw {
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(value, &fields); err != nil {
			return nil, fmt.Errorf("%s: version %s: %w", d.claudeChecksFile(), version, err)
		}
		// a record's outcome is a string; a provider's entry is an object
		if outcome, ok := fields["outcome"]; ok && bytes.HasPrefix(bytes.TrimSpace(outcome), []byte(`"`)) {
			var rec ClaudeCheck
			if err := json.Unmarshal(value, &rec); err != nil {
				return nil, fmt.Errorf("%s: version %s: %w", d.claudeChecksFile(), version, err)
			}
			out[version] = map[string]ClaudeCheck{ClaudeCheckAnthropic: rec}
			continue
		}
		var byProvider map[string]ClaudeCheck
		if err := json.Unmarshal(value, &byProvider); err != nil {
			return nil, fmt.Errorf("%s: version %s: %w", d.claudeChecksFile(), version, err)
		}
		out[version] = byProvider
	}
	return out, nil
}

// recordClaudeCheck adds or replaces the record of version checked through
// provider, anthropic for none, and writes every record in the shape by
// version and then by provider.
func (d Dir) recordClaudeCheck(version, provider string, c ClaudeCheck) error {
	all, err := d.claudeChecks()
	if err != nil {
		return err
	}
	if all[version] == nil {
		all[version] = map[string]ClaudeCheck{}
	}
	all[version][provider] = c
	return d.write(d.claudeChecksFile(), all)
}

// claudePassed says whether this host has a passed check of Claude Code
// version through any provider, on the host or in an image.
func (d Dir) claudePassed(version string) (bool, error) {
	all, err := d.claudeChecks()
	if err != nil {
		return false, err
	}
	for _, c := range all[version] {
		if c.Outcome == ClaudeCheckPassed {
			return true, nil
		}
	}
	return false, nil
}

// checkedThrough is what a check through the provider of the harness named
// provider is recorded under: the harness's name, or anthropic for none
// ("").
func checkedThrough(provider string) string {
	if provider == "" {
		return ClaudeCheckAnthropic
	}
	return provider
}

// claudeChecker runs the check for flai serve, one at a time.
type claudeChecker struct {
	o      Options
	served func() []Entry // the projects flai serve serves now

	mu      sync.Mutex
	running bool
	seen    string          // programIdentity of the claude last checked or found checked
	through map[string]bool // the providers, by the name of the harness that carries each, the claude seen was checked or found checked through
	// held is when a check refused on the usage limit may be made again
	// (ADR-0270), by holdKey.
	held map[string]time.Time
	wg   sync.WaitGroup

	// runImage runs the docker client's argv of a check in an image, in dir
	// with env its whole environment, and returns what it printed:
	// runClaudeWith, which tests replace with a stand-in for docker.
	runImage func(ctx context.Context, dir string, argv, env []string) (string, error)
}

func newClaudeChecker(o Options, served func() []Entry) *claudeChecker {
	return &claudeChecker{o: o, served: served, runImage: runClaudeWith, held: map[string]time.Time{}}
}

// holdKey is what a check refused on the usage limit is held by: the
// provider it ran through for the host's claude, which a look reads before
// the version, and the image, the version, and the provider for an image's.
func holdKey(image, version, through string) string {
	if image == "" {
		return through
	}
	return image + " " + version + " " + through
}

// heldBack says whether the check held by key may not be made yet. The
// caller holds c.mu.
func (c *claudeChecker) heldBack(key string) bool {
	until, ok := c.held[key]
	return ok && c.o.Now().Before(until)
}

// limited holds the check of version, run in image, none for the host's
// claude, through provider, until lim resets, or claudeCheckLimitHold from
// now when it names no reset time or one already past, records nothing,
// and logs the refusal (ADR-0270). A look at the host's claude after then
// considers its provider again.
func (c *claudeChecker) limited(version, provider, image string, lim *usage.Limit) {
	through := checkedThrough(provider)
	now := c.o.Now()
	until := lim.Resets
	if !until.After(now) {
		until = now.Add(claudeCheckLimitHold)
	}
	c.mu.Lock()
	c.held[holdKey(image, version, through)] = until
	if image == "" {
		delete(c.through, provider)
	}
	c.mu.Unlock()
	fields := []any{"component", "serve", "version", version, "provider", through}
	if image != "" {
		fields = append(fields, "image", image)
	}
	c.o.Logger.Warn("claude code check refused on the usage limit", append(fields, "resets", until.UTC().Format(time.RFC3339), "why", limitWhy(lim))...)
}

// consider starts a check in the background when the project at root may
// have flai serve start a claude-code agent and the claude it would run, or
// the provider of its claude-code harness, is not one last looked at: each
// harness that carries a provider gets its own check of the same claude.
// It never waits for the check, and starts none while one runs.
func (c *claudeChecker) consider(ctx context.Context, root string, cfg AgentConfig) {
	if !cfg.Enabled && !cfg.Plan && !cfg.Orchestrate && !cfg.Analyze && !cfg.Curate && !cfg.Delegate {
		return
	}
	host := harness.ClaudeCodeHost(cfg.host(harness.ClaudeCode))
	id, ok := programIdentity(host.Program)
	if !ok {
		return
	}
	provider, uses := claudeCodeProject(root, cfg)
	if !uses {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.running || id == c.seen && c.through[provider] || c.heldBack(holdKey("", "", checkedThrough(provider))) {
		return
	}
	if id != c.seen {
		c.seen, c.through = id, map[string]bool{}
	}
	c.running, c.through[provider] = true, true
	c.wg.Add(1)
	go func() {
		defer c.wg.Done()
		defer func() {
			c.mu.Lock()
			c.running = false
			c.mu.Unlock()
		}()
		c.check(ctx, host, cfg, root, provider)
	}()
}

// wait waits for a check that runs.
func (c *claudeChecker) wait() { c.wg.Wait() }

// check reads the version of the claude host runs and, when this host has no
// record of it through provider, the name of the harness of the project at
// root whose provider the check runs through, "" for none, checks it through
// that provider, records the outcome, and tells a failure. cfg.Flai is the
// flai the scratch project's MCP server is, the running one when empty;
// cfg.Harnesses hold the harness's provider.
func (c *claudeChecker) check(ctx context.Context, host harness.Host, cfg AgentConfig, root, provider string) {
	through := checkedThrough(provider)
	program, err := exec.LookPath(host.Program)
	if err != nil {
		c.o.Logger.Warn("claude code not found", "component", "serve", "program", host.Program, "err", err.Error())
		return
	}
	if real, err := filepath.EvalSymlinks(program); err == nil {
		program = real
	}
	version, err := claudeVersion(ctx, host.Program)
	if err != nil {
		c.o.Logger.Warn("claude code version unreadable", "component", "serve", "program", program, "err", err.Error())
		return
	}
	checks, err := c.o.Dir.claudeChecks()
	if err != nil {
		c.o.Logger.Warn("claude code checks unreadable", "component", "serve", "version", version, "err", err.Error())
		return
	}
	if _, done := checks[version][through]; done {
		return
	}
	env, unset, err := providerEnv(cfg, root, provider, os.LookupEnv)
	if err != nil {
		c.o.Logger.Warn("claude code not checked", "component", "serve", "version", version, "provider", through, "err", err.Error())
		return
	}
	if unset != "" {
		c.o.Logger.Warn("claude code check skipped", "component", "serve", "version", version, "provider", through,
			"reason", fmt.Sprintf("the provider of harness %[1]s reads its key from %[2]s, which is unset or empty in flai serve's environment: set %[2]s in the environment flai host or flai serve runs in, and restart flai serve to check Claude Code %[3]s through %[1]s", provider, unset, version))
		return
	}
	flai := cfg.Flai
	if flai == "" {
		if flai, err = os.Executable(); err != nil {
			c.o.Logger.Warn("claude code not checked", "component", "serve", "version", version, "provider", through, "err", fmt.Sprintf("this flai's executable is not known: %v", err))
			return
		}
	}
	c.o.Logger.Info("claude code check started", "component", "serve", "version", version, "provider", through, "program", program)
	why, lim, err := c.run(ctx, host, flai, version, env)
	if ctx.Err() != nil {
		// flai serve is stopping: that is no outcome, and the next one checks it
		c.o.Logger.Info("claude code check stopped", "component", "serve", "version", version, "provider", through)
		return
	}
	if err != nil {
		c.o.Logger.Warn("claude code not checked", "component", "serve", "version", version, "provider", through, "err", err.Error())
		return
	}
	if lim != nil {
		c.limited(version, provider, "", lim)
		return
	}
	c.conclude(version, program, provider, "", root, why)
}

// conclude records the outcome of a check of version, run as program in
// image, none for the host's claude, through provider for the project at
// root, a pass when why is empty and a failure for why otherwise, logs it,
// and tells a failure.
func (c *claudeChecker) conclude(version, program, provider, image, root, why string) {
	through := checkedThrough(provider)
	rec := ClaudeCheck{Checked: c.o.Now().UTC().Format(time.RFC3339), Program: program, Image: image, Outcome: ClaudeCheckPassed}
	if why != "" {
		rec.Outcome, rec.Error = ClaudeCheckFailed, why
	}
	fields := []any{"component", "serve", "version", version, "provider", through}
	if image != "" {
		fields = append(fields, "image", image)
	}
	if err := c.o.Dir.recordClaudeCheck(version, through, rec); err != nil {
		c.o.Logger.Warn("claude code check not recorded", append(fields, "file", c.o.Dir.claudeChecksFile(), "err", err.Error())...)
	}
	if rec.Outcome == ClaudeCheckPassed {
		c.o.Logger.Info("claude code check ended", append(fields, "outcome", rec.Outcome)...)
		return
	}
	c.o.Logger.Warn("claude code check ended", append(fields, "outcome", rec.Outcome, "err", rec.Error)...)
	c.tell(version, program, provider, image, root, rec.Error)
}

// considerImage starts in the background the check of the Claude Code
// version image holds, as a container start of a claude-code agent of the
// project at root read it, through provider, the name of the harness whose
// provider the start went through, "" for none (S-0618). It starts none when version has a record
// through provider, from the host or from an image, whatever its outcome,
// while a check of it in image refused on the usage limit is held
// (ADR-0270), or while a check runs, the host's or an image's, and never
// waits for the one it starts: the next container start considers it again.
func (c *claudeChecker) considerImage(ctx context.Context, root string, cfg AgentConfig, image, version, provider string) {
	if image == "" || version == "" {
		return
	}
	through := checkedThrough(provider)
	checks, err := c.o.Dir.claudeChecks()
	if err != nil {
		c.o.Logger.Warn("claude code checks unreadable", "component", "serve", "version", version, "image", image, "err", err.Error())
		return
	}
	if _, done := checks[version][through]; done {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.running || c.heldBack(holdKey(image, version, through)) {
		return
	}
	c.running = true
	c.wg.Add(1)
	go func() {
		defer c.wg.Done()
		defer func() {
			c.mu.Lock()
			c.running = false
			c.mu.Unlock()
		}()
		c.checkImage(ctx, cfg, root, image, version, provider)
	}()
}

// checkImage checks the Claude Code version image holds inside the image,
// through provider for the project at root, unless a record of it through
// provider was made meanwhile, records the outcome with the image, and
// tells a failure to that project.
func (c *claudeChecker) checkImage(ctx context.Context, cfg AgentConfig, root, image, version, provider string) {
	through := checkedThrough(provider)
	checks, err := c.o.Dir.claudeChecks()
	if err != nil {
		c.o.Logger.Warn("claude code checks unreadable", "component", "serve", "version", version, "image", image, "err", err.Error())
		return
	}
	if _, done := checks[version][through]; done {
		return
	}
	env, unset, err := providerEnv(cfg, root, provider, os.LookupEnv)
	if err != nil {
		c.o.Logger.Warn("claude code not checked", "component", "serve", "version", version, "provider", through, "image", image, "err", err.Error())
		return
	}
	if unset != "" {
		c.o.Logger.Warn("claude code check skipped", "component", "serve", "version", version, "provider", through, "image", image,
			"reason", fmt.Sprintf("the provider of harness %[1]s reads its key from %[2]s, which is unset or empty in flai serve's environment: set %[2]s in the environment flai host or flai serve runs in, and restart flai serve to check Claude Code %[3]s through %[1]s", provider, unset, version))
		return
	}
	c.o.Logger.Info("claude code check started", "component", "serve", "version", version, "provider", through, "image", image)
	why, lim, err := c.runInImage(ctx, cfg, image, version, env)
	if ctx.Err() != nil {
		c.o.Logger.Info("claude code check stopped", "component", "serve", "version", version, "provider", through, "image", image)
		return
	}
	if err != nil {
		c.o.Logger.Warn("claude code not checked", "component", "serve", "version", version, "provider", through, "image", image, "err", err.Error())
		return
	}
	if lim != nil {
		c.limited(version, provider, image, lim)
		return
	}
	c.conclude(version, harness.ImageClaude, provider, image, root, why)
}

// runInImage makes the check inside image, in a scratch project it removes
// afterwards: the image's claude, with the permission arguments pilot
// starts a story's claude with, and the image's flai on stdio as its MCP
// server, in a docker run of the image the container harness's host says
// how to make (harness.ClaudeCodeImageCheck), with env, the provider's
// variables, passed by name. Claude Code keeps its configuration in the
// scratch folder, with the login linked in as a story's container has it.
// It says why the check failed, "" when it passed, or the usage limit its
// claude ended on in place of a failure, and errs only when the check could
// not be made.
func (c *claudeChecker) runInImage(ctx context.Context, cfg AgentConfig, image, version string, env []string) (string, *usage.Limit, error) {
	s, err := newClaudeScratch(gitOf(c.o), c.o.Now(), nil)
	if err != nil {
		return "", nil, fmt.Errorf("the scratch project could not be made: %w", err)
	}
	defer func() { _ = os.RemoveAll(s.dir) }()
	claudeDir := filepath.Join(s.dir, "claude")
	if err := os.MkdirAll(claudeDir, 0o700); err != nil {
		return "", nil, fmt.Errorf("make the check's Claude Code folder %s: %w", claudeDir, err)
	}
	if err := os.Symlink(harness.ContainerLogin+"/.credentials.json", filepath.Join(claudeDir, ".credentials.json")); err != nil {
		return "", nil, fmt.Errorf("link the check's Claude Code folder %s to the login the container mounts: %w", claudeDir, err)
	}
	want := claudeCheckContent(version)
	inner, err := harness.ClaudeCodeCheck(harness.ClaudeCodeHost(harness.Host{Program: harness.ImageClaude}), harness.ImageFlai,
		[]string{"--config", s.config, "mcp", "--agent", claudeCheckAgent}, claudeCheckModel, claudeCheckPrompt(s.target, want))
	if err != nil {
		return "", nil, err
	}
	vars := append([]string{"FLAI_AGENT=" + claudeCheckAgent, "FLAI_STARTED_BY=flai-serve", "CLAUDE_CONFIG_DIR=" + claudeDir}, env...)
	var names []string
	for _, kv := range vars {
		if name, _, _ := strings.Cut(kv, "="); !slices.Contains(names, name) {
			names = append(names, name)
		}
	}
	host := cfg.host(harness.Container)
	host.Program = containerProgram(cfg)
	argv, err := harness.ClaudeCodeImageCheck(host, image, s.dir, s.root, names, inner[1:])
	if err != nil {
		return "", nil, err
	}
	out, runErr := c.runImage(ctx, s.root, argv, append(agentEnv(os.Environ()), vars...))
	return claudeOutcome(s, want, out, runErr)
}

// providerEnv is what the check's claude is given, over an agent's
// environment, to call the provider of the harness named provider, as cfg
// holds it, rather than Anthropic, as a claude-code agent on that harness
// is started (startOf): the adapter's provider variables, the haiku alias
// resolved through the harness's models among them, and the key, copied
// from the variable of flai serve's environment it names as lookup reads
// it. Nothing for no harness (""). unset names the variable, never its
// value, when the key's is unset or empty, and env is then nil. It errs when
// the harness carries no provider now, or the adapter refuses it.
func providerEnv(cfg AgentConfig, root, provider string, lookup func(string) (string, bool)) (env []string, unset string, err error) {
	if provider == "" {
		return nil, "", nil
	}
	p := cfg.host(provider).Provider
	if p == nil {
		return nil, "", fmt.Errorf("harness %s carries no provider now, so the check is not made through one; flai serve checks Claude Code through anthropic at its next look", provider)
	}
	req := harness.Request{
		Root: root, Name: claudeCheckAgent, Flai: cfg.Flai,
		Agent:        &manifest.Agent{Harness: harness.ClaudeCode, Model: claudeCheckModel},
		ProviderName: provider, Provider: p,
	}
	spec, err := harness.Adapters[harness.ClaudeCode].Start(req, cfg.host(harness.ClaudeCode))
	if err != nil {
		return nil, "", err
	}
	vars := []string{p.KeyEnv}
	for _, child := range slices.Sorted(maps.Keys(spec.EnvFrom)) {
		vars = append(vars, spec.EnvFrom[child])
	}
	for _, v := range vars {
		if value, ok := lookup(v); !ok || value == "" {
			return nil, v, nil
		}
	}
	keys, err := providerKeys(req, spec, lookup)
	if err != nil {
		return nil, "", err
	}
	return append(slices.Clone(spec.Env), keys...), "", nil
}

// claudeVersion is the version claude --version prints, such as 2.1.290 of
// "2.1.290 (Claude Code)".
func claudeVersion(ctx context.Context, program string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, claudeVersionTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, program, "--version")
	cmd.Env = agentEnv(os.Environ())
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("%s --version: %w", program, err)
	}
	fields := strings.Fields(string(out))
	if len(fields) == 0 {
		return "", fmt.Errorf("%s --version printed nothing", program)
	}
	return fields[0], nil
}

// run makes the check in a scratch project it removes afterwards, with env
// laid over an agent's environment. It says why the check failed, "" when it
// passed, or the usage limit its claude ended on in place of a failure, and
// errs only when the check could not be made.
func (c *claudeChecker) run(ctx context.Context, host harness.Host, flai, version string, env []string) (string, *usage.Limit, error) {
	s, err := newClaudeScratch(gitOf(c.o), c.o.Now(), nil)
	if err != nil {
		return "", nil, fmt.Errorf("the scratch project could not be made: %w", err)
	}
	defer func() { _ = os.RemoveAll(s.dir) }()
	want := claudeCheckContent(version)
	argv, err := harness.ClaudeCodeCheck(host, flai, []string{"--config", s.config, "mcp", "--agent", claudeCheckAgent}, claudeCheckModel, claudeCheckPrompt(s.target, want))
	if err != nil {
		return "", nil, err
	}
	out, runErr := runClaude(ctx, s.root, argv, env)
	return claudeOutcome(s, want, out, runErr)
}

// claudeCheckPrompt asks claude to Write want to target and do nothing else.
func claudeCheckPrompt(target, want string) string {
	return fmt.Sprintf("This is flai's check that Claude Code's permission prompt tool works. Use the Write tool once to create the file %s with exactly this content, on one line: %s\nUse no other tool, and do not read the file first.", target, want)
}

// claudeOutcome is the outcome of the check in s, from what its target holds
// against want and what claude printed, out, and how its run ended, runErr:
// why it failed, "" when it passed, or, when the target does not hold want
// and claude's output ends on the harness's usage limit, that limit, as the
// usage reader reads it, in place of a failure (ADR-0270).
func claudeOutcome(s claudeScratch, want, out string, runErr error) (string, *usage.Limit, error) {
	why := claudeVerdict(s, want, out, runErr)
	if why == "" {
		return "", nil, nil
	}
	rec, err := usage.ReadFrom(harness.Adapters[harness.ClaudeCode].Reader(), "claude -p", strings.NewReader(out))
	if err != nil {
		return "", nil, fmt.Errorf("read the check's output for a usage limit: %w", err)
	}
	if n := len(rec.Runs); n > 0 && rec.Runs[n-1].Limit != nil {
		return "", rec.Runs[n-1].Limit, nil
	}
	return why, nil, nil
}

// claudeVerdict says why the check in s failed, from what its target holds
// against want, and what claude printed, out, and how its run ended, runErr;
// "" when the target holds want.
func claudeVerdict(s claudeScratch, want, out string, runErr error) string {
	rel := filepath.Join(".flai-cache", "worktrees", s.story, filepath.FromSlash(claudeCheckFile))
	got, readErr := os.ReadFile(s.target)
	var verdict string
	switch {
	case readErr == nil && strings.TrimSpace(string(got)) == want:
		return ""
	case readErr == nil:
		verdict = fmt.Sprintf("%s holds %q, not %q", rel, strings.TrimSpace(string(got)), want)
	default:
		verdict = fmt.Sprintf("%s was not written", rel)
	}
	if runErr != nil {
		verdict += "; claude " + runErr.Error()
	}
	if said := claudeSaid(out); said != "" {
		verdict += "\n" + said
	}
	return verdict
}

// runClaude runs argv in dir, as an agent's environment has it with env laid
// over, the last of a variable set twice winning, for at most
// claudeCheckTimeout, and returns what it printed.
func runClaude(ctx context.Context, dir string, argv, env []string) (string, error) {
	return runClaudeWith(ctx, dir, argv, append(append(agentEnv(os.Environ()), "FLAI_AGENT="+claudeCheckAgent, "FLAI_STARTED_BY=flai-serve"), env...))
}

// runClaudeWith runs argv in dir with env as its whole environment, for at
// most claudeCheckTimeout, and returns what it printed.
func runClaudeWith(ctx context.Context, dir string, argv, env []string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, claudeCheckTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, argv[0], argv[1:]...)
	cmd.Dir = dir
	cmd.Env = env
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	cmd.WaitDelay = 5 * time.Second
	err := cmd.Run()
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		err = fmt.Errorf("gave no answer within %s", claudeCheckTimeout)
	} else if err != nil {
		err = fmt.Errorf("ended: %w", err)
	}
	return out.String(), err
}

// claudeCheckContent is what the check asks to be written for version.
func claudeCheckContent(version string) string {
	return fmt.Sprintf("flai checked Claude Code %s through permission_prompt.", version)
}

// claudeSaid is the part of Claude Code's output a failure quotes: the tool
// calls, the tool errors, how the session ended, and every line that is not
// stream-json, such as an error printed before the session began; the last
// claudeCheckLines of them.
func claudeSaid(out string) string {
	var lines []string
	for line := range strings.Lines(out) {
		for _, e := range streamEntries([]byte(line)) {
			switch {
			case e.Kind == StreamTool:
				lines = append(lines, e.Tool+": "+e.Text)
			case e.Kind == StreamResult && e.Error:
				lines = append(lines, "error: "+e.Text)
			case e.Kind == StreamEnd, e.Kind == StreamOutput:
				lines = append(lines, e.Text)
			}
		}
	}
	var kept []string
	for _, l := range lines {
		for part := range strings.Lines(l) {
			if part = quotable(part); part != "" {
				kept = append(kept, part)
			}
		}
	}
	return strings.Join(kept[max(0, len(kept)-claudeCheckLines):], "\n")
}

// quotable is a line with its control characters dropped and no space at
// its end, as a fenced block in a thread takes it.
func quotable(line string) string {
	line = strings.Map(func(r rune) rune {
		if r == '\t' {
			return ' '
		}
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, line)
	return strings.TrimRightFunc(line, unicode.IsSpace)
}

// claudeScratch is the scratch project a check runs in.
type claudeScratch struct {
	dir    string // the temporary folder that holds it all
	root   string // the project
	config string // flai's configuration for it, auto-approve on
	story  string // the story in progress
	target string // the file to be written, in the story's worktree's .claude/
}

// newClaudeScratch makes a project in a temporary folder, a git repository
// with one story in progress and its worktree's folder, and a flai
// configuration of its own beside it with auto-approve on. files are written
// into the project too, by their slash-separated paths below its root. The
// operator's configuration is not read or changed.
func newClaudeScratch(git execx.Runner, now time.Time, files map[string]string) (s claudeScratch, err error) {
	tmp, err := os.MkdirTemp("", "flai-claude-check-")
	if err != nil {
		return s, err
	}
	defer func() {
		if err != nil {
			_ = os.RemoveAll(tmp)
		}
	}()
	// permission_prompt follows symbolic links to tell a worktree's paths:
	// the folder is named as it is, not through a link such as macOS's /var.
	if s.dir, err = filepath.EvalSymlinks(tmp); err != nil {
		return s, err
	}
	s.root, s.config = filepath.Join(s.dir, "project"), filepath.Join(s.dir, "config.json")
	for _, d := range []string{"wip/kanban/epics", "wip/kanban/stories", "wip/kanban/tasks", "wip/agents"} {
		if err := os.MkdirAll(filepath.Join(s.root, filepath.FromSlash(d)), 0o755); err != nil {
			return s, err
		}
	}
	m := "version: 1\nname: flai-check\nkey: flai-check\nlayout:\n  design: design\n  docs: docs\n  wip: wip\n"
	if err := os.WriteFile(filepath.Join(s.root, manifest.File), []byte(m), 0o644); err != nil {
		return s, err
	}
	for name, content := range files {
		path := filepath.Join(s.root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return s, err
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			return s, err
		}
	}
	if _, err := git.Run(s.root, "git", "init", "-q"); err != nil {
		return s, err
	}
	repo, err := workitem.Open(s.root)
	if err != nil {
		return s, err
	}
	epic, err := repo.Create(workitem.NewOptions{Type: workitem.Epic, Title: "Check Claude Code", Owner: claudeCheckAgent, Now: now})
	if err != nil {
		return s, err
	}
	story, err := repo.Create(workitem.NewOptions{Type: workitem.Story, Title: "Write a file under .claude", Parent: epic.ID, Owner: claudeCheckAgent, Touches: []string{claudeCheckFile}, Now: now,
		Body: "## Goal\n\nClaude Code writes a file under .claude through permission_prompt.\n\n## Acceptance criteria\n\n- [ ] " + claudeCheckFile + " holds what was asked.\n"})
	if err != nil {
		return s, err
	}
	// moved to the state the pull takes from and pulled, as a story whose
	// agent flai serve starts is
	wf := repo.Flow()
	pull, ok := pullTransition(wf)
	if !ok {
		return s, errors.New("the scratch project's workflow has no transition with the pull effect, so no story in it can be pulled; this flai's baseline workflow is not valid")
	}
	for _, to := range []string{pullQueue(wf), pull.To} {
		if _, err := repo.Transition(story, to, claudeCheckAgent, "", now); err != nil {
			return s, err
		}
	}
	s.story = story.ID
	worktree := repo.WorktreePath(story.ID)
	if err := os.MkdirAll(worktree, 0o755); err != nil {
		return s, err
	}
	s.target = filepath.Join(worktree, filepath.FromSlash(claudeCheckFile))
	// every project of this configuration's is the scratch one
	cfg := config.Default().WithAction(hostapi.ActionAutoApprove, config.AllProjects, true)
	return s, config.Save(s.config, cfg)
}

// tell opens a thread to the operator on the manifest of every served
// project whose agents run claude-code on the harness named provider, ""
// for one with no provider, the one the check ran through, quoting why it
// failed: a project on another provider was not what failed. A check in
// image, which a container start of the project at root asked for, is told
// to that project alone, naming the image.
func (c *claudeChecker) tell(version, program, provider, image, root, why string) {
	through := checkedThrough(provider)
	what, title := fmt.Sprintf("Claude Code %s (%s)", version, program), fmt.Sprintf("Claude Code %s through %s fails flai's permission_prompt check", version, through)
	if image != "" {
		what, title = fmt.Sprintf("Claude Code %s in the agent image %s", version, image), fmt.Sprintf("Claude Code %s in %s through %s fails flai's permission_prompt check", version, image, through)
	}
	text := fmt.Sprintf("flai serve checked %[1]s through %[3]s against permission_prompt (ADR-0106), and it failed. A headless claude -p in a scratch project, with auto-approve on and the permission arguments a story's agent gets, was asked to Write %[4]s in an in-progress story's worktree. What went wrong, and what Claude Code said:\n\n%[5]s\n\n"+
		"Until this is fixed, writes to the paths Claude Code protects (.claude/, .mcp.json, and the rest ADR-0106 lists) will not go through permission_prompt: an agent's write to one is refused. The agents still run, and a story that writes no protected path is not held up. flai does not check %[2]s through %[3]s again; to check it again, remove the %[3]s entry under %[2]s from %[6]s.",
		what, version, through, claudeCheckFile, mdlint.Fenced(why), c.o.Dir.claudeChecksFile())
	for _, e := range c.served() {
		if image != "" {
			if e.Root != root {
				continue
			}
		} else if named, uses := claudeCodeProject(e.Root, c.agentConfig(e.Root)); !uses || named != provider {
			continue
		}
		repo, err := workitem.Open(e.Root)
		if err != nil {
			c.o.Logger.Warn("claude code check not told", "component", "serve", "project", e.Key, "version", version, "provider", through, "err", err.Error())
			continue
		}
		th, err := threads.New(repo, threads.NewOptions{Title: title, On: manifest.File, Author: claudeCheckAuthor, Text: text, Now: c.o.Now()})
		if err != nil {
			c.o.Logger.Warn("claude code check not told", "component", "serve", "project", e.Key, "version", version, "provider", through, "err", err.Error())
			continue
		}
		c.o.Logger.Info("claude code check told", "component", "serve", "project", e.Key, "version", version, "provider", through, "thread", th.ID)
	}
}

// claudeCodeProject says whether the project's manifest has its agents, a
// story's or a strategic one's, run claude-code, an agent that names no
// harness among them, since it runs on flai's built-in default, claude-code,
// when no command is set (ADR-0261), and the provider the check runs
// through for it (ADR-0369 § 3): the name of the claude-code harness its
// default agent starts on, as cfg holds its entry for the project, when
// that entry carries a provider, "" otherwise.
func claudeCodeProject(root string, cfg AgentConfig) (provider string, uses bool) {
	m, err := manifest.Load(filepath.Join(root, manifest.File))
	if err != nil {
		return "", false
	}
	for _, a := range []*manifest.Agent{m.Agent, m.PlanningAgent(), m.AnalysisAgent(), m.OrchestrationAgent(), m.DigestAgent(), m.RoleAgent(roles.Delegate)} {
		if a == nil || a.Harness == "" || a.Harness == harness.ClaudeCode {
			uses = true
		}
	}
	if cfg.host(harness.ClaudeCode).Provider != nil {
		provider = harness.ClaudeCode
	}
	return provider, uses
}

// agentConfig is the operator's say about starting agents for the project
// at root, as flai serve reads it; none outside flai serve's run.
func (c *claudeChecker) agentConfig(root string) AgentConfig {
	if c.o.Agent == nil {
		return AgentConfig{}
	}
	return c.o.Agent(root)
}

// programIdentity names the file program is, symbolic links followed, with
// its size and time: a Claude Code update changes it, so a look need not run
// claude --version to see that nothing changed.
func programIdentity(program string) (string, bool) {
	path, err := exec.LookPath(program)
	if err != nil {
		return "", false
	}
	if path, err = filepath.EvalSymlinks(path); err != nil {
		return "", false
	}
	fi, err := os.Stat(path)
	if err != nil {
		return "", false
	}
	return fmt.Sprintf("%s %d %d", path, fi.Size(), fi.ModTime().UnixNano()), true
}
