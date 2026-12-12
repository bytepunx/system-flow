package cmd

import (
	"context"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/bytepunx/system-flow/flai/internal/config"
	"github.com/bytepunx/system-flow/flai/internal/harness"
	"github.com/bytepunx/system-flow/flai/internal/hostapi"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/serve"
)

// harnessHost is the program and arguments the harness name runs with under
// agent, the settings that apply to a project (ADR-0261): the operator's
// where set, the defaults of the adapter its type names where not (S-0104,
// ADR-0367); the container harness's images, network, and login as the
// operator sets them, whose defaults the adapter applies (S-0508); and the
// harness's outside folders (ADR-0289). A name with no entry and no adapter
// runs nothing.
func (a *app) harnessHost(agent config.AgentStart, name string) harness.Host {
	set := agent.Harnesses[name]
	var h harness.Host
	if ad, ok := harness.Adapters[set.TypeFor(name)]; ok {
		h = ad.DefaultHost()
	}
	if set.Program != "" {
		h.Program = set.Program
	}
	if set.Args != nil {
		h.Args = *set.Args
	}
	h.Images, h.Network, h.Login = maps.Clone(set.Images), set.Network, set.Login
	h.Outside = slices.Clone(set.Outside)
	return h
}

// harnessIdentity is what a start on the harness name runs as under agent,
// as its budget state is keyed (serve.BudgetKey, providerBudgetKey): the
// command's program and arguments for a harness of type command, else
// harnessHost's, with the provider its entry carries (ADR-0369).
func (a *app) harnessIdentity(agent config.AgentStart, name string) harness.Host {
	entry := agent.Harnesses[name]
	var h harness.Host
	switch {
	case entry.TypeFor(name) != harness.Command:
		h = a.harnessHost(agent, name)
	case len(agent.Command) > 0:
		h = harness.Host{Program: agent.Command[0], Args: agent.Command[1:]}
	}
	h.Provider = entry.Provider()
	return h
}

// providerBudgetKey is what the budget state of a run through the provider
// of the harness name is kept under, "provider " and the harness's name
// (ADR-0369 § 3), mirroring serve's own, which keys the state it sets.
func providerBudgetKey(name string) string { return "provider " + name }

// identityChanges says what of was's identity changed from was to now, such
// as "program from rmhclod to meclod"; none when none did. A harness that
// carried a provider is held by its gateway's limit alone (ADR-0369 § 3), so
// its identity is the provider's api, base URL, and key variable, and its
// removal; one that carried none, its program, arguments, and login, which a
// provider added leaves the state of.
func identityChanges(was, now harness.Host) []string {
	if was.Provider != nil {
		return providerChanges(*was.Provider, now.Provider)
	}
	var out []string
	if was.Program != now.Program {
		out = append(out, fmt.Sprintf("program from %s to %s", orNone(was.Program), orNone(now.Program)))
	}
	if !slices.Equal(was.Args, now.Args) {
		out = append(out, fmt.Sprintf("arguments from %s to %s", orNone(quoteArgs(was.Args)), orNone(quoteArgs(now.Args))))
	}
	if was.Login != now.Login {
		out = append(out, fmt.Sprintf("login from %s to %s", orNone(was.Login), orNone(now.Login)))
	}
	return out
}

// providerChanges says what of the provider was changed in now, nil for
// none: its api, base URL, or key variable, or the provider removed.
func providerChanges(was manifest.Provider, now *manifest.Provider) []string {
	if now == nil {
		return []string{fmt.Sprintf("provider from %s to none", was.BaseURL)}
	}
	var out []string
	for _, f := range []struct{ what, was, now string }{
		{"provider api", was.API, now.API},
		{"provider base URL", was.BaseURL, now.BaseURL},
		{"provider key variable", was.KeyEnv, now.KeyEnv},
	} {
		if f.was != f.now {
			out = append(out, fmt.Sprintf("%s from %s to %s", f.what, orNone(f.was), orNone(f.now)))
		}
	}
	return out
}

// budgetLift is a budget state a change of a harness's identity cleared, and
// why, as the command that made the change prints it.
type budgetLift struct {
	Key string `json:"key"`
	Why string `json:"why"`
}

// liftBudgets lifts the hold the old identity of the harness name, was, puts
// on its starts, once by, such as flai serve agent harness, has saved a
// change to now for the project at root, or for every project with root ""
// (S-0720): when what identityChanges reads changed, it clears the state
// kept under was's key, providerBudgetKey's for a harness that carried a
// provider, else serve.BudgetKey's and one kept under the harness's name
// alone from before S-0720, journals each it removed under serve.budget, and
// sends its notice through notify when a channel is set, a failure of either
// warned of, as flai serve budget clear does. A change of nothing of those
// clears nothing. A clear that fails is an error that says the setting was
// saved and how to clear by hand.
func (a *app) liftBudgets(ctx context.Context, notify config.Notify, by, name, root string, was, now harness.Host) ([]budgetLift, error) {
	changes := identityChanges(was, now)
	if len(changes) == 0 {
		return nil, nil
	}
	// never no keys: ClearBudgets clears every state with none
	keys := []string{serve.BudgetKey(name, was)}
	switch {
	case was.Provider != nil:
		keys[0] = providerBudgetKey(name)
	case keys[0] != name:
		keys = append(keys, name)
	}
	dir := a.serveDir()
	cleared, err := dir.ClearBudgets(keys)
	if err != nil {
		hand := make([]string, len(keys))
		for i, k := range keys {
			hand[i] = serve.BudgetClearCommand(k)
		}
		return nil, fmt.Errorf("the setting was saved, but the budget state of the %s harness's old program and login, or provider, was not cleared: %w; clear it by hand with %s",
			name, err, strings.Join(hand, " and "))
	}
	if len(cleared.Removed) == 0 {
		return nil, nil
	}
	scope, project := "every project", ""
	if root != "" {
		scope = root
		registry, err := dir.Projects()
		if err != nil {
			a.logger().Warn("budget clear names no project: the registry is not read", "component", "serve", "err", err.Error())
		}
		for _, e := range registry {
			if e.Root == root {
				project = e.Key
			}
		}
	}
	why := fmt.Sprintf("%s changed the %s harness's %s for %s", by, name, strings.Join(changes, " and "), scope)
	a.announceBudgetClears(ctx, cleared.Removed, budgetClearing{why: why, by: by, project: project, root: root}, notify)
	out := make([]budgetLift, 0, len(cleared.Removed))
	for _, b := range cleared.Removed {
		out = append(out, budgetLift{Key: b.Provider, Why: why})
	}
	return out, nil
}

func quoteArgs(args []string) string {
	quoted := make([]string, len(args))
	for i, arg := range args {
		quoted[i] = fmt.Sprintf("%q", arg)
	}
	return strings.Join(quoted, " ")
}

// flai serve agent harness: the operator's program and arguments for a
// harness a story may name (S-0104), what they lift on it (ADR-0131), and the
// provider it carries, where its agents' model calls go (ADR-0369).
// Arguments after -- replace the adapter's defaults, even with none; --guard
// and --deny-protected change only themselves; --reset goes back to the
// defaults and lifts nothing. A harness of type command takes only --guard,
// --deny-protected, --outside, the provider flags, and --reset: its program
// is flai serve agent set's. Only a harness of type container takes --image,
// --network, and --login (S-0508). A harness is a named entry of a project's (ADR-0367):
// --add, --clone, --enable, --disable, and --remove change the project's
// list, each the project's own.
func newServeAgentHarnessCmd(a *app) *cobra.Command {
	var program, guard, network, login, project, typ, cloneTo string
	var api, baseURL, keyEnv, spendKeyEnv string
	var images, outside, models []string
	var reset, denyProtected, all, add, enable, disable, remove bool
	c := &cobra.Command{
		Use:   "harness [<name>] [--add --type <type> | --clone <new name> | --enable | --disable | --remove] [--program <path>] [--guard none|\"\"] [--deny-protected=true|false] [--image <inner>=<image>]... [--network <name>] [--login <path>] [--outside <dir>]... [--api <api> --base-url <url> --key-env <variable>] [--spend-key-env <variable>] [--model <alias>=<name>]... [--reset] [--project <root> | --all-projects] [-- args...]",
		Short: "Add, clone, enable, disable, or remove a project's harness, or set the program it is, the arguments that say what its agent may do, what you lift on it, and where its model calls go",
		Long: `A harness is a named entry a project keeps on this host: a name you give,
the adapter type it runs (claude-code, command, container, or opencode), whether
it is on, and the settings its type takes (ADR-0367). Every project lists
Claude Code (Default), of type claude-code, whose settings are every
project's claude-code entry until the project sets its own. A name may hold
spaces and capitals, such as "Claude Code (fast)": quote it. With no name,
the settings and the project's harnesses are shown. flai serve agent harness
test <name> checks a harness's settings without starting an agent, so a
harness named test is not shown or set here by that name.

--add --type <type> adds a harness of that name and type to the project; the
setting flags and arguments after -- may come with it. --clone <new name>
copies the harness, every setting, its type, and whether it is on, under the
new name. --enable and --disable turn it on and off, keeping its settings.
--remove deletes the project's entry of it. Each is the project's own, so
--all-projects is refused with them, and they take one at a time. They
refuse a name the project lists already, a type no adapter has, the removal
of Claude Code (Default), which --disable turns off instead, and the removal
of a harness the project only reads from every project's settings.

A story names its harness by type, such as claude-code; you say here what
that is on this host. --program is what is run, and the arguments after --
replace the adapter's defaults, which say what the agent may do (for
claude-code: --permission-mode acceptEdits --allowedTools
Bash,Monitor,mcp__flai). "--" with nothing after it runs it with none.
--reset goes back to the defaults and clears --guard and --deny-protected; a
harness added under a name of its own keeps its type and whether it is on.
The setting flags change a harness the project lists, or one named by its
type; a name that is neither is refused, naming --add.

On a harness that cannot run flai guard, a story whose agent has roles is
refused (ADR-0131). --guard none lifts that: the story's sub-agents run
unguarded, so a sub-agent could move items, write threads, or commit, which
only the story's agent should. --guard "" puts the refusal back; no other
value is taken.

On a harness that cannot ask before a protected write, a start is refused
unless the project's auto-approve host action is on. --deny-protected says
that your arguments for the harness already deny the protected paths in its
own vocabulary, which flai cannot read, so flai starts the agent on a harness
that cannot ask before a protected write; --deny-protected=false takes it
back.

The opencode harness runs opencode run with no arguments of flai's: it can
neither run flai guard nor ask, so it starts only with the auto-approve host
action on or --deny-protected, and --deny-protected has flai give OpenCode a
deny rule for each protected path (ADR-0260).

A harness of type container runs an inner harness, claude-code, in a Docker
container, and only it takes --image, --network, and --login.
--image <inner>=<image> is the image the inner harness runs in,
flai-agent-<inner>:local (make agent-images) unless set; repeat it for each
inner harness. --network is the Docker network the container joins, Docker's
default bridge with the host reached through Docker's host gateway unless
set; --network "" goes back to it. --login is the folder holding your Claude
login, mounted read-only, an existing folder given as an absolute path or
under ~/; --login "" clears it.

--outside grants a folder outside the project that a story's agent and its
sub-agents may read and write, on every harness: the claude-code harness
passes it as --add-dir and the container harness mounts it at its own path
(ADR-0289). Repeat it once per folder; the folders given replace the list,
and --outside "" clears it. Each must be an existing folder, given absolute
or under ~/, and is kept absolute. It refuses your home folder, ~/.flai and
any folder under or holding it, and any folder that holds the project or
that the project holds; with --all-projects, every project this host knows.

A harness of any type may carry a provider, where its agents' model calls go
(ADR-0369): --api is what the gateway speaks (` + strings.Join(manifest.ProviderAPIs, ", ") + `),
--base-url where it answers, and --key-env the name of the environment
variable that holds its key, the three set together or not at all.
--spend-key-env names the variable of a key that can read the gateway's
spend log where the agent's own key cannot, such as LiteLLM's master key.
--model <alias>=<name>, repeated, maps the harness's model aliases to names
on the gateway; given at all, it replaces the aliases, and --model "" clears
them. An empty value clears any of the others. No flag takes a key: it stays
in the variable, which flai serve reads when it starts the agent and copies
into its environment, and is never written to the configuration. To send
agents to two gateways, keep two harnesses: choosing the harness is the whole
choice of where an agent's calls go. Show lists each harness's provider and
whether its key's variable is set in this environment, never its value.

A harness of type command takes only --guard, --deny-protected, --outside,
the provider flags, and --reset: its program and arguments are set with flai
serve agent set.

A change of the program, the arguments, or the login a harness runs with
lifts the hold of the old one's budget state: the state kept under the
harness and its old program and login, and one kept under the harness's name
alone from before S-0720, are cleared, journaled, and sent as a notice like
any other clear, so that the next start goes. A harness that carries a
provider is held by its gateway's limit, kept under "provider <name>": a
change of its api, base URL, or key variable, or its removal, lifts that
instead, and a change of its program does not. A change of anything else
clears nothing. A change of Claude Code (Default) lifts the claude-code
harness's.

A harness's entry is the project's in the working directory, or of
--project <root>, and every project's, the host-wide fallback a project that
sets none of its own reads, only with --all-projects (ADR-0261). A project's
entry replaces the host-wide entry of that harness whole: the first change
for a project starts from the entry it reads, and --reset for a project
removes its entry, so that it reads every project's again. Claude Code
(Default) with --all-projects writes every project's claude-code entry.`,
		Example: `  flai serve agent harness
  flai serve agent harness claude-code --program /opt/claude/bin/claude
  flai serve agent harness claude-code -- --permission-mode acceptEdits --allowedTools Bash,Edit,mcp__flai
  flai serve agent harness claude-code --reset
  flai serve agent harness "Claude Code (fast)" --add --type claude-code --program /opt/claude/bin/claude
  flai serve agent harness "Claude Code (Default)" --clone "Claude Code (careful)"
  flai serve agent harness "Claude Code (careful)" -- --permission-mode default
  flai serve agent harness "Claude Code (careful)" --disable
  flai serve agent harness "Claude Code (careful)" --enable
  flai serve agent harness "Claude Code (careful)" --remove
  flai serve agent harness "Claude Code (Default)" --all-projects --program /usr/local/bin/claude
  flai serve agent harness command --guard none
  flai serve agent harness command --guard ""
  flai serve agent harness command --deny-protected
  flai serve agent harness command --deny-protected=false
  flai serve agent harness opencode --program /opt/opencode/bin/opencode --deny-protected
  flai serve agent harness container --image claude-code=flai-agent-claude-code:local --login ~/.claude
  flai serve agent harness container --network flai-agents
  flai serve agent harness Sandbox --add --type container --network flai-agents
  flai serve agent harness claude-code --outside ~/src/other --outside /srv/data
  flai serve agent harness claude-code --outside ""
  flai serve agent harness "Claude Code (Default)" --api anthropic-messages --base-url http://127.0.0.1:4000 --key-env LITELLM_API_KEY
  flai serve agent harness LiteLLM --add --type claude-code --api anthropic-messages --base-url https://litellm.example.com --key-env LITELLM_API_KEY --spend-key-env LITELLM_MASTER_KEY --model opus=anthropic/claude-opus-5-5
  flai serve agent harness OpenRouter --add --type opencode --api openai-chat --base-url https://openrouter.ai/api/v1 --key-env OPENROUTER_API_KEY
  flai serve agent harness LiteLLM --model ""
  flai serve agent harness claude-code --all-projects --program /usr/local/bin/claude
  flai serve agent harness claude-code --project /home/me/src/other --reset`,
		RunE: func(cmd *cobra.Command, args []string) error {
			flags := cmd.Flags()
			guardSet, denySet := flags.Changed("guard"), flags.Changed("deny-protected")
			imageSet, networkSet, loginSet := flags.Changed("image"), flags.Changed("network"), flags.Changed("login")
			containerSet := imageSet || networkSet || loginSet
			outsideSet := flags.Changed("outside")
			providerSet := slices.ContainsFunc([]string{"api", "base-url", "key-env", "spend-key-env", "model"}, flags.Changed)
			cloneSet, typeSet := flags.Changed("clone"), flags.Changed("type")
			dash := cmd.ArgsLenAtDash()
			names, rest := args, []string(nil)
			if dash >= 0 {
				names, rest = args[:dash], args[dash:]
			}
			settingsSet := program != "" || dash >= 0 || guardSet || denySet || containerSet || outsideSet || providerSet
			var life []string
			for _, l := range []struct {
				flag string
				set  bool
			}{{"--add", add}, {"--clone", cloneSet}, {"--enable", enable}, {"--disable", disable}, {"--remove", remove}} {
				if l.set {
					life = append(life, l.flag)
				}
			}
			known := append(settable(), harness.Command)
			if len(names) == 0 {
				if settingsSet || reset || len(life) > 0 || typeSet {
					return fmt.Errorf("name the harness: one the project lists, which flai serve agent harness shows, or an adapter: %s", strings.Join(known, ", "))
				}
				return a.showAgentCommand("")
			}
			if len(names) > 1 {
				return fmt.Errorf("one harness at a time; arguments for it go after --, and a name with spaces is quoted, as \"Claude Code (fast)\"")
			}
			name := names[0]
			if err := config.CheckHarnessName(name); err != nil {
				return err
			}
			if err := lifecycleClash(life, name, typeSet, add, reset, settingsSet, all); err != nil {
				return err
			}
			if reset && settingsSet {
				return fmt.Errorf("--reset takes neither --program, --guard, --deny-protected, --image, --network, --login, --outside, --api, --base-url, --key-env, --spend-key-env, --model, nor arguments: it clears them all")
			}
			setImages, err := parseImages(images)
			if err != nil {
				return err
			}
			setModels, err := parseModels(models)
			if err != nil {
				return err
			}
			if loginSet && login != "" {
				if login, err = loginFolder(login); err != nil {
					return err
				}
			}
			root, err := a.agentScope(project, all)
			if err != nil {
				return err
			}
			cfg, path, err := a.loadConfig()
			if err != nil {
				return err
			}
			// apply sets the setting flags on h, the entry of the harness name
			// of type typ, refusing those its type does not take
			apply := func(h config.HarnessHost, name, typ string) (config.HarnessHost, error) {
				if typ == harness.Command && (program != "" || dash >= 0) {
					if name == harness.Command {
						return h, fmt.Errorf("the command's program and arguments are set with flai serve agent set -- <program> [args...]; flai serve agent harness command takes only --guard, --deny-protected, --outside, the provider flags, and --reset")
					}
					return h, fmt.Errorf("%s is of type command, which runs the program and arguments flai serve agent set -- <program> [args...] sets; it takes only --guard, --deny-protected, --outside, the provider flags, and --reset", name)
				}
				if containerSet && typ != config.ContainerHarness {
					which := name
					if name != typ {
						which = fmt.Sprintf("%s, of type %s,", name, typ)
					}
					return h, fmt.Errorf("--image, --network, and --login are the %s harness's, which %s is not; set them with flai serve agent harness %s, or on a harness added with --add --type %s", config.ContainerHarness, which, config.ContainerHarness, config.ContainerHarness)
				}
				h = h.Clone()
				if imageSet {
					if h.Images == nil {
						h.Images = map[string]string{}
					}
					maps.Copy(h.Images, setImages)
				}
				if networkSet {
					h.Network = network
				}
				if loginSet {
					h.Login = login
				}
				if outsideSet {
					var err error
					if h.Outside, err = a.outsideFolders(name, outside, root, cfg); err != nil {
						return h, err
					}
				}
				if program != "" {
					h.Program = program
				}
				if dash >= 0 {
					list := append([]string{}, rest...)
					h.Args = &list
				}
				if guardSet {
					h.Guard = guard
				}
				if denySet {
					h.DenyProtected = denyProtected
				}
				// the provider's fields, which config checks whole as it saves
				for _, f := range []struct {
					flag  string
					field *string
					value string
				}{{"api", &h.API, api}, {"base-url", &h.BaseURL, baseURL}, {"key-env", &h.KeyEnv, keyEnv}, {"spend-key-env", &h.SpendKeyEnv, spendKeyEnv}} {
					if flags.Changed(f.flag) {
						*f.field = strings.TrimSpace(f.value)
					}
				}
				if flags.Changed("model") {
					h.Models = setModels
				}
				return h, nil
			}
			before := cfg.Agent
			// key is the entry written: the harness's, or the clone's
			key, h, drop := name, config.HarnessHost{}, false
			switch {
			case add:
				if h, err = addedHarness(cfg.Agent, root, name, typ); err != nil {
					return err
				}
				if h, err = apply(h, name, typ); err != nil {
					return err
				}
			case cloneSet:
				src, ok := cfg.Agent.ProjectHarness(root, name)
				if !ok {
					return notListed(name)
				}
				if err := config.CheckHarnessName(cloneTo); err != nil {
					return fmt.Errorf("--clone: %w", err)
				}
				if _, ok := cfg.Agent.ProjectHarness(root, cloneTo); ok {
					return fmt.Errorf("this project lists a harness named %q already: give --clone another name, or remove that one first with flai serve agent harness %s --remove", cloneTo, harnessWord(cloneTo))
				}
				key, h = cloneTo, src.Clone() // every setting, its type, and its enabled flag
			case enable || disable:
				listed, ok := cfg.Agent.ProjectHarness(root, name)
				if !ok {
					return notListed(name)
				}
				if listed.Enabled == enable {
					// already so: nothing to write
					return a.showAgentCommand(root)
				}
				h = startingEntry(cfg.Agent, root, name).Clone()
				if name != config.DefaultHarness {
					// so that the entry stays listed when it sets nothing else
					h.Type = listed.Type
				}
				h.Enabled = nil
				if disable {
					off := false
					h.Enabled = &off
				}
			case remove:
				if err := removable(cfg.Agent, root, name, path); err != nil {
					return err
				}
				if err := unused(cfg.Agent, root, name); err != nil {
					return err
				}
				drop = true
			default:
				listed, isListed := cfg.Agent.ProjectHarness(root, name)
				typ := name
				if isListed {
					typ = listed.Type
				} else if !slices.Contains(known, name) {
					return unknownHarness(name, root, known)
				}
				if root == "" && name == config.DefaultHarness {
					// every project's Claude Code (Default) is the host-wide claude-code entry
					key = config.DefaultHarnessType
				}
				// a project's first change starts from the entry it reads
				h = startingEntry(cfg.Agent, root, key)
				if reset {
					h = resetEntry(key, h)
				} else if h, err = apply(h, name, typ); err != nil {
					return err
				}
			}
			if cfg.Agent, err = withHarnessEntry(cfg.Agent, root, key, h, drop); err != nil {
				return err
			}
			if err := config.Save(path, cfg); err != nil {
				return err
			}
			// a change of Claude Code (Default) is one of what claude-code agents run with
			lift := key
			if lift == config.DefaultHarness {
				lift = config.DefaultHarnessType
			}
			was := a.harnessIdentity(before.ForProject(root), lift)
			lifted, err := a.liftBudgets(cmd.Context(), cfg.Notify, "flai serve agent harness", lift, root, was, a.harnessIdentity(cfg.Agent.ForProject(root), lift))
			if err != nil {
				return err
			}
			return a.showAgentCommand(root, lifted...)
		},
	}
	c.Flags().StringVar(&project, "project", "", "the main checkout of the project whose harness this is, not the one in the working directory")
	c.Flags().BoolVar(&all, "all-projects", false, "every project's harness, the host-wide fallback a project that sets none of its own reads")
	c.Flags().BoolVar(&add, "add", false, "add a harness of this name and --type to the project (ADR-0367)")
	c.Flags().StringVar(&typ, "type", "", "the adapter the harness --add adds runs: "+strings.Join(config.HarnessTypes(), ", "))
	c.Flags().StringVar(&cloneTo, "clone", "", "copy the harness, every setting, its type, and whether it is on, under this new name in the project")
	c.Flags().BoolVar(&enable, "enable", false, "turn the project's harness on")
	c.Flags().BoolVar(&disable, "disable", false, "turn the project's harness off, keeping its settings")
	c.Flags().BoolVar(&remove, "remove", false, "remove the project's own entry of the harness")
	c.Flags().StringVar(&program, "program", "", "the program the harness is on this host")
	c.Flags().StringVar(&guard, "guard", "", `none lets a story's sub-agents run unguarded on a harness that cannot run flai guard; "" puts the refusal back`)
	c.Flags().BoolVar(&denyProtected, "deny-protected", false, "your arguments for the harness deny the protected paths, so flai starts the agent on a harness that cannot ask before a protected write")
	c.Flags().StringArrayVar(&images, "image", nil, "a container harness's image for an inner harness, as <inner>=<image>; repeat for each (flai-agent-<inner>:local unless set)")
	c.Flags().StringVar(&network, "network", "", `the Docker network a container harness's agents join; "" is Docker's default bridge`)
	c.Flags().StringVar(&login, "login", "", `the folder holding your Claude login, which a container harness mounts read-only; "" clears it`)
	c.Flags().StringArrayVar(&outside, "outside", nil, `a folder outside the project a story's agent and its sub-agents may read and write, as --add-dir or a container mount (ADR-0289); repeat for each, "" clears them`)
	c.Flags().StringVar(&api, "api", "", "what the harness's gateway speaks: "+strings.Join(manifest.ProviderAPIs, ", ")+`; "" clears it`)
	c.Flags().StringVar(&baseURL, "base-url", "", `the gateway's absolute http or https URL, with no user or password in it; "" clears it`)
	c.Flags().StringVar(&keyEnv, "key-env", "", `the name of the environment variable that holds the gateway's key, such as LITELLM_API_KEY, never the key; "" clears it`)
	c.Flags().StringVar(&spendKeyEnv, "spend-key-env", "", `the name of the environment variable that holds a key that can read the gateway's spend log where the agent's key cannot, such as LITELLM_MASTER_KEY, never the key; "" clears it`)
	c.Flags().StringArrayVar(&models, "model", nil, `a model alias and its name on the gateway, alias=name; repeat for each, replacing the aliases, and "" clears them`)
	c.Flags().BoolVar(&reset, "reset", false, "go back to the adapter's program and arguments, clear the provider, and lift nothing")
	c.AddCommand(newServeAgentHarnessTestCmd(a))
	return c
}

// flai serve agent harness test: checks a project's harness's settings
// without starting an agent or making a model call (S-0946), each check
// passed, failed with its fix, or skipped with why; exit 1 when one failed.
func newServeAgentHarnessTestCmd(a *app) *cobra.Command {
	var project string
	c := &cobra.Command{
		Use:   "test <name> [--project <root>] [--json]",
		Short: "Check a harness's settings without starting an agent or making a model call",
		Long: `Checks the settings of a harness the project lists, as the project reads
them, without starting an agent or making a model call, so it spends nothing:

  program       the program is found on PATH, or the host's command for a
                harness of type command
  version       the program answers --version
  args          each flag the harness passes is one the program's help lists
  guard         the hooks or plugin that run flai guard are in the project,
                and the flai they run is found
  image         a container harness's images are on this host
  provider_key  the variable that holds the provider's key is set
  base_url      the provider's base URL is an absolute http or https URL

Each check is passed, failed with the setting or command that fixes it, or
skipped with why, as a check the harness's type has no use for is. A harness
of a type flai has no adapter for answers the single failed check type.

Run by hand, it reads this shell's environment for the provider's key and
PATH; run through the dashboard, it reads flai serve's, which is the one an
agent starts with.

The name is one the project lists, which flai serve agent harness shows,
quoted when it holds spaces, as "Claude Code (fast)"; a name it does not list
is refused, naming those it does. The project is the one in the working
directory, or --project <root>. With --json it prints the result as JSON:
the harness, its type, passed, and each check's name, state, detail, and fix.

It exits 0 when no check failed and 1 when one did, after printing every
check, the JSON too; a refusal, such as a name the project does not list,
exits 1 with nothing printed on stdout.`,
		Example: `  flai serve agent harness test "Claude Code (Default)"
  flai serve agent harness test "Claude Code (fast)" --json
  flai serve agent harness test Sandbox --project /home/me/src/other`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) != 1 {
				return fmt.Errorf("name one harness to test, one the project lists, which flai serve agent harness shows, quoted when it holds spaces, as flai serve agent harness test \"Claude Code (Default)\"")
			}
			root, err := a.agentScope(project, false)
			if err != nil {
				return err
			}
			cfg, _, err := a.loadConfig()
			if err != nil {
				return err
			}
			in, err := a.probeInput(cfg.Agent, root, args[0])
			if err != nil {
				return err
			}
			res := harness.ProbeHarness(in)
			if a.jsonOut {
				if err := a.printJSON(res); err != nil {
					return err
				}
			} else {
				printProbe(a.out, res)
			}
			if !res.Passed {
				return &exitError{code: 1, msg: fmt.Sprintf("the %s harness failed %s: fix each as its check says, then test it again", harnessWord(res.Harness), strings.Join(failedChecks(res), ", "))}
			}
			return nil
		},
	}
	c.Flags().StringVar(&project, "project", "", "the main checkout of the project whose harness this is, not the one in the working directory")
	return c
}

// probeInput is what flai serve agent harness test probes the harness name
// with, as the project at root lists and reads it (ADR-0261, ADR-0367): its
// type, its settings under the project's entries laid over every project's,
// with the provider its entry carries, its guard, the host's command for a
// harness of type command, and the app's runner. A name the project does
// not list is refused, naming those it does.
func (a *app) probeInput(agent config.AgentStart, root, name string) (harness.ProbeInput, error) {
	listed, ok := agent.ProjectHarness(root, name)
	if !ok {
		var names []string
		for _, h := range agent.ProjectHarnesses(root) {
			names = append(names, harnessWord(h.Name))
		}
		return harness.ProbeInput{}, fmt.Errorf("this project lists no harness named %q to test; it lists %s: test one of those, or add it with flai serve agent harness %s --add --type <type>, one of %s",
			name, strings.Join(names, ", "), harnessWord(name), strings.Join(config.HarnessTypes(), ", "))
	}
	resolved := agent.ForProject(root)
	// Claude Code (Default) runs as the project's claude-code entry, which
	// ForProject sets from it.
	key := name
	if key == config.DefaultHarness {
		key = config.DefaultHarnessType
	}
	entry := resolved.Harnesses[key]
	host := a.harnessHost(resolved, key)
	host.Provider = entry.Provider()
	in := harness.ProbeInput{Name: name, Type: listed.Type, Host: host, Guard: entry.Guard, Root: root, Runner: a.runner}
	if listed.Type == harness.Command {
		in.Command = slices.Clone(resolved.Command)
	}
	return in, nil
}

// printProbe writes a harness's probe as text: a line naming the harness and
// its type, then a line per check, its state, name, and detail, with a
// failed check's fix on the line after, and a closing count.
func printProbe(w io.Writer, res harness.ProbeResult) {
	fmt.Fprintf(w, "harness %s, type %s\n", harnessWord(res.Harness), res.Type)
	counts := map[string]int{}
	for _, c := range res.Checks {
		counts[c.State]++
		fmt.Fprintf(w, "  %-7s %-12s %s\n", c.State, c.Name, c.Detail)
		if c.State == harness.CheckFailed && c.Fix != "" {
			fmt.Fprintf(w, "          fix: %s\n", c.Fix)
		}
	}
	fmt.Fprintf(w, "%d passed, %d failed, %d skipped\n", counts[harness.CheckPassed], counts[harness.CheckFailed], counts[harness.CheckSkipped])
}

// failedChecks are the names of the probe's failed checks, in order.
func failedChecks(res harness.ProbeResult) []string {
	var out []string
	for _, c := range res.Checks {
		if c.State == harness.CheckFailed {
			out = append(out, c.Name)
		}
	}
	return out
}

// lifecycleClash refuses the lifecycle flags life given for the harness name
// with what they exclude (ADR-0367 § 4): more than one, --type without --add,
// --reset, the setting flags but with --add, and --all-projects, since each
// is a project's own.
func lifecycleClash(life []string, name string, typeSet, add, reset, settingsSet, all bool) error {
	word := harnessWord(name)
	switch {
	case len(life) > 1:
		return fmt.Errorf("%s exclude each other: give one at a time", strings.Join(life, " and "))
	case typeSet && !add:
		return fmt.Errorf("--type is the type of the harness --add adds, and a harness's type does not change once added: give flai serve agent harness %s --add --type <type>, or leave --type out", word)
	case len(life) == 0:
		return nil
	case reset:
		return fmt.Errorf("%s and --reset exclude each other: give one at a time", life[0])
	case settingsSet && !add:
		return fmt.Errorf("%s takes no setting flags or arguments: run it alone, then set them with flai serve agent harness %s --program <path> or the other setting flags", life[0], word)
	case all:
		return fmt.Errorf("%s is the project's own, so --all-projects is refused with it: leave --all-projects out, and give --project <root> for a project other than the one here (ADR-0367)", life[0])
	}
	return nil
}

// addedHarness is the entry --add starts the harness name of type typ from
// in the project at root, refusing a missing or unknown type and a name the
// project lists already.
func addedHarness(agent config.AgentStart, root, name, typ string) (config.HarnessHost, error) {
	types := strings.Join(config.HarnessTypes(), ", ")
	if typ == "" {
		return config.HarnessHost{}, fmt.Errorf("--add needs --type <type>, the adapter the harness runs: one of %s, as flai serve agent harness %s --add --type claude-code", types, harnessWord(name))
	}
	if !slices.Contains(config.HarnessTypes(), typ) {
		return config.HarnessHost{}, fmt.Errorf("--type %q is no adapter's: give one of %s", typ, types)
	}
	if _, ok := agent.ProjectHarness(root, name); ok {
		return config.HarnessHost{}, fmt.Errorf("this project lists a harness named %q already: change it with flai serve agent harness %s and the setting flags, copy it with --clone <new name>, or add yours under another name", name, harnessWord(name))
	}
	return config.HarnessHost{Type: typ}, nil
}

// removable refuses --remove of the harness name from the project at root:
// Claude Code (Default), a name the project does not list, and a harness it
// only reads from every project's settings, naming the fix; path is the
// configuration file's.
func removable(agent config.AgentStart, root, name, path string) error {
	word := harnessWord(name)
	if name == config.DefaultHarness {
		return fmt.Errorf("%s is every project's and is not removed: turn it off with flai serve agent harness %s --disable, or go back to every project's claude-code entry with --reset", config.DefaultHarness, word)
	}
	listed, ok := agent.ProjectHarness(root, name)
	if !ok {
		return notListed(name)
	}
	if listed.From != config.FromProject {
		fix := fmt.Sprintf("remove agent.harnesses.%s from the configuration file, %s", name, path)
		if slices.Contains(config.HarnessTypes(), name) {
			fix = fmt.Sprintf("flai serve agent harness %s --all-projects --reset removes it", word)
		}
		return fmt.Errorf("this project reads %s from every project's settings and has no entry of its own to remove: turn it off here with flai serve agent harness %s --disable, or, for every project, %s", name, word, fix)
	}
	return nil
}

// projectAgentUses are the agents of the project at root, its main checkout,
// each with the harness it runs on (ADR-0372 § 5), read from its manifest
// and the roles its role files define.
func projectAgentUses(agent config.AgentStart, root string) ([]config.AgentUse, error) {
	m, err := manifest.Load(filepath.Join(root, manifest.File))
	if err != nil {
		return nil, fmt.Errorf("read the manifest of the project at %s to see which agents use its harnesses: %w; fix it, then try again", root, err)
	}
	var defined []string
	for _, r := range hostapi.ProjectRoles(root) {
		defined = append(defined, r.Name)
	}
	return agent.AgentUses(root, m, defined), nil
}

// usedHarnessView is a harness of the project's list, as the settings page
// shows it, with used_by, the keys of the agents that use it, sorted, an
// empty list for none (ADR-0372 § 5).
type usedHarnessView struct {
	namedHarnessView
	UsedBy []string `json:"used_by"`
}

// harnessUse is what ADR-0372 § 5 adds to settings.get's agent for the
// project at root: named_harnesses, the project's list of harnesses as
// namedHarnesses gives it, each with used_by; agents, the project's agents,
// each with its key, the harness it names or falls back to, the harness that
// resolves to, empty for none, its model, and enabled; and agents_count, how
// many there are, so that the page can show 3/5. With the project's manifest
// unreadable, used_by is empty, agents is empty, and agents_error says why.
func harnessUse(agent config.AgentStart, root string) map[string]any {
	uses, err := projectAgentUses(agent, root)
	users := config.HarnessUsers(uses)
	list := namedHarnesses(agent, root)
	named := make([]usedHarnessView, 0, len(list))
	for _, h := range list {
		named = append(named, usedHarnessView{namedHarnessView: h, UsedBy: nonNil(users[h.Name])})
	}
	if uses == nil {
		uses = []config.AgentUse{}
	}
	out := map[string]any{"named_harnesses": named, "agents": uses, "agents_count": len(uses)}
	if err != nil {
		out["agents_error"] = err.Error()
	}
	return out
}

// unused refuses --remove of the harness name from the project at root
// while any of the project's agents uses it, a disabled one too (ADR-0372
// § 5), listing them and saying how to point them elsewhere.
func unused(agent config.AgentStart, root, name string) error {
	uses, err := projectAgentUses(agent, root)
	if err != nil {
		return err
	}
	keys := config.HarnessUsers(uses)[name]
	if len(keys) == 0 {
		return nil
	}
	return fmt.Errorf("harness %q is used by %s, so it is not removed: point each at another harness first, on the dashboard's Agents page (%s), with flai agent set --harness <name> for agent, --role-harness <role>=<name> for agent.roles.<role>, or with flai manifest set <key> '<agent as JSON>' for the others; then remove it", name, strings.Join(keys, ", "), harness.AgentsPage)
}

// notListed refuses the harness name the project does not list.
func notListed(name string) error {
	return fmt.Errorf("this project lists no harness named %q: add it with flai serve agent harness %s --add --type <type>, one of %s; flai serve agent harness shows the project's", name, harnessWord(name), strings.Join(config.HarnessTypes(), ", "))
}

// unknownHarness refuses a setting flag on the harness name, which the
// project at root, or with root "" every project, does not list and no
// adapter has.
func unknownHarness(name, root string, known []string) error {
	if root == "" {
		return fmt.Errorf("there is no harness %q to set for every project: every project's harnesses are the adapters', %s, %s, and those every project's settings name; a project's own is set and added without --all-projects", name, strings.Join(known, ", "), config.DefaultHarness)
	}
	return fmt.Errorf("there is no harness %q to set: this project lists none of that name and no adapter has it; add it with flai serve agent harness %s --add --type <type>, one of %s", name, harnessWord(name), strings.Join(config.HarnessTypes(), ", "))
}

// startingEntry is the entry of the harness name a change for the project at
// root starts from, the one it reads (ADR-0261, ADR-0367): its own; else, for
// Claude Code (Default), every project's claude-code entry; else the one
// every project's settings give it. With root "" it is every project's.
func startingEntry(agent config.AgentStart, root, name string) config.HarnessHost {
	if root == "" {
		return agent.Harnesses[name]
	}
	if h, ok := agent.Project(root).Harnesses[name]; ok {
		return h
	}
	if name == config.DefaultHarness {
		return agent.Harnesses[config.DefaultHarnessType]
	}
	return agent.ForProject(root).Harnesses[name]
}

// resetEntry is the entry h of the harness name after --reset: none, for a
// harness named by its type or Claude Code (Default), whose name gives its
// type; for one added under a name of its own, its type and whether it is
// on, so that it stays listed.
func resetEntry(name string, h config.HarnessHost) config.HarnessHost {
	if name == config.DefaultHarness || slices.Contains(config.HarnessTypes(), name) {
		return config.HarnessHost{}
	}
	return config.HarnessHost{Type: h.Type, Enabled: h.Enabled}
}

// withHarnessEntry is agent with the entry of the harness name set to h, or
// removed with drop, in the project at root's entries, or with root "" every
// project's; an entry that sets nothing is removed.
func withHarnessEntry(agent config.AgentStart, root, name string, h config.HarnessHost, drop bool) (config.AgentStart, error) {
	if root == "" {
		if drop {
			h = config.HarnessHost{}
		}
		return agent.WithHarness(name, h)
	}
	p := agent.Project(root)
	p.Harnesses = maps.Clone(p.Harnesses)
	if p.Harnesses == nil {
		p.Harnesses = map[string]config.HarnessHost{}
	}
	if drop {
		delete(p.Harnesses, name)
	} else {
		p.Harnesses[name] = h
	}
	return agent.WithProject(root, p)
}

// harnessPlain are the bytes a harness's name may hold and still be one
// shell word unquoted.
const harnessPlain = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_@%+=:,./-"

// harnessWord is the harness's name as one word of a command a refusal
// names: as it is when it is all harnessPlain, else shellQuote's.
func harnessWord(name string) string {
	if name != "" && strings.Trim(name, harnessPlain) == "" {
		return name
	}
	return shellQuote(name)
}

// parseImages reads the --image flags, each <inner>=<image>, into the images
// they set; config refuses an inner harness or an image it does not take.
func parseImages(flags []string) (map[string]string, error) {
	out := map[string]string{}
	for _, f := range flags {
		inner, ref, ok := strings.Cut(f, "=")
		if !ok || inner == "" {
			return nil, fmt.Errorf("--image %q is not <inner>=<image>: give the inner harness and its image, as --image claude-code=%s", f, config.DefaultImage("claude-code"))
		}
		out[inner] = ref
	}
	return out, nil
}

// parseModels reads the --model flags, each alias=name, into the model
// aliases they set; "" alone, or none at all, is no alias. config checks the
// aliases and names with the rest of the provider.
func parseModels(flags []string) (map[string]string, error) {
	var out map[string]string
	for _, f := range flags {
		if f == "" {
			continue
		}
		alias, model, ok := strings.Cut(f, "=")
		alias = strings.TrimSpace(alias)
		if !ok || alias == "" {
			return nil, fmt.Errorf("--model %q is not alias=name: give the alias and its name on the gateway, as --model opus=anthropic/claude-opus-5-5, or --model \"\" to clear them", f)
		}
		if out == nil {
			out = map[string]string{}
		}
		out[alias] = strings.TrimSpace(model)
	}
	return out, nil
}

// loginFolder is the --login folder as an absolute path, ~/ expanded,
// refusing one that is not an existing folder: Docker would create a missing
// one, empty, for the mount.
func loginFolder(p string) (string, error) {
	expanded := config.ExpandHome(p)
	if strings.HasPrefix(expanded, "~") {
		return "", fmt.Errorf("--login %q: give the folder holding your Claude login as an absolute path or under ~/, as --login ~/.claude", p)
	}
	abs, err := filepath.Abs(expanded)
	if err != nil {
		return "", fmt.Errorf("--login %q: resolve it to an absolute path: %w", p, err)
	}
	if info, err := os.Stat(abs); err != nil || !info.IsDir() {
		return "", fmt.Errorf("--login %q: %s is not a folder; give the folder holding your Claude login, as --login ~/.claude", p, abs)
	}
	return abs, nil
}

// outsideFolders is the --outside folders of the harness name, checked by
// config.OutsideFolders against the home folder and the project at root, or
// with root "" (--all-projects) every project this host knows: those flai
// serve serves, the one in the working directory, and those with settings in
// cfg. "" alone, or none at all, clears the list (ADR-0289).
func (a *app) outsideFolders(name string, flags []string, root string, cfg config.Config) ([]string, error) {
	dirs := slices.DeleteFunc(slices.Clone(flags), func(d string) bool { return d == "" })
	if len(dirs) == 0 {
		return nil, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("--outside: find your home folder, which no outside folder may be: %w; set HOME", err)
	}
	roots := []string{root}
	if root == "" {
		roots = append(a.servedRoots(), slices.Collect(maps.Keys(cfg.Agent.Projects))...)
		for _, list := range cfg.HostActions {
			roots = append(roots, slices.DeleteFunc(slices.Clone(list), func(r string) bool { return !filepath.IsAbs(r) })...)
		}
	}
	return config.OutsideFolders(name, dirs, home, roots)
}

// settable are the harnesses the operator sets with flai serve agent harness:
// all but the command, which flai serve agent set sets.
func settable() []string {
	var out []string
	for _, n := range harness.Names() {
		if n != harness.Command {
			out = append(out, n)
		}
	}
	return out
}
