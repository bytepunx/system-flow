package cmd

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/bytepunx/system-flow/flai/internal/config"
	"github.com/bytepunx/system-flow/flai/internal/hostapi"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/serve"
)

// flai serve checks: the named commands a story in review is checked with
// (S-0082), each project's own on this host (ADR-0341 §1). Unlike agent,
// there can be several, so set names one at a time and clear takes an
// optional name; show lists all of them and says which apply.
func newServeChecksCmd(a *app) *cobra.Command {
	var showProject string
	c := &cobra.Command{
		Use:   "checks",
		Short: "A project's own named commands a story in review is checked with, on this host",
		Long: `flai serve can run checks for a story in review, in the story's worktree, and
keep the outcome with it until it is accepted. It is a host action, off
until you enable it (flai serve enable checks). A project's checks are named
in its manifest's checks:, and its timeout in checks_timeout_minutes; by
default nothing is named here. Naming any command here, on this host, for one
project, runs this list in place of that project's manifest's, never a merge
of the two, and for that project alone; a timeout named here bounds its runs
in place of the manifest's (ADR-0341).

Each subcommand acts on the project in the working directory, or on the one
--project <root> names, by its main checkout, and refuses with neither.

Each command is an argument list, run as it stands in the worktree, as you,
never through a shell. In an argument {story} is replaced by the story's ID
and {root} by the worktree's directory; nothing else is interpreted. Every
named command runs in order; the first to fail stops the rest. One run per
story at a time; every run and every refusal is in flai serve journal.`,
		Example: `  flai serve checks set --name flai -- scripts/flai-test.sh
  flai serve checks set --name flaiover -- bash -c "cd flaiover && pnpm run check && pnpm run test:unit -- run && pnpm run lint"
  flai serve checks show --project ~/git/other
  flai serve enable checks
  flai serve checks clear flaiover
  flai serve checks timeout 20`,
		Args: cobra.NoArgs,
		RunE: func(*cobra.Command, []string) error { return a.showProjectChecks(showProject) },
	}
	c.Flags().StringVar(&showProject, "project", "", "the main checkout of the project whose checks to show, not the one in the working directory")
	var name, setProject string
	set := &cobra.Command{
		Use:   "set --name <name> [--project <root>] -- <program> [args...]",
		Short: "Add or replace one of the project's own named commands, as an argument list after --",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			if strings.TrimSpace(name) == "" {
				return fmt.Errorf("--name is required")
			}
			if !config.CheckName.MatchString(name) {
				return fmt.Errorf("%q is not a check's name", name)
			}
			if strings.TrimSpace(args[0]) == "" {
				return fmt.Errorf("the program is empty")
			}
			return a.editProjectChecks(setProject, func(p *config.ProjectChecks) {
				for i, nc := range p.Commands {
					if nc.Name == name {
						p.Commands[i].Command = args
						return
					}
				}
				p.Commands = append(p.Commands, config.NamedCommand{Name: name, Command: args})
			})
		},
	}
	set.Flags().StringVar(&name, "name", "", "the check's name (required): a letter or digit, then up to 31 letters, digits, '.', '_', or '-'")
	set.Flags().StringVar(&setProject, "project", "", "the main checkout of the project whose check this is, not the one in the working directory")
	var timeoutProject string
	timeout := &cobra.Command{
		Use:   "timeout [--project <root>] <minutes>",
		Short: "Bound how long one run of every command of the project's together may take, over its manifest's",
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			minutes, err := strconv.Atoi(args[0])
			if err != nil || minutes <= 0 {
				return fmt.Errorf("timeout must be a positive number of minutes, got %q", args[0])
			}
			return a.editProjectChecks(timeoutProject, func(p *config.ProjectChecks) { p.TimeoutMinutes = minutes })
		},
	}
	timeout.Flags().StringVar(&timeoutProject, "project", "", "the main checkout of the project whose timeout this is, not the one in the working directory")
	var clearProject string
	clear := &cobra.Command{
		Use:   "clear [--project <root>] [name]",
		Short: "Remove one of the project's own named commands, or, with no name, every one and its timeout",
		Long: `Removes one of the project's own named commands on this host; with no name,
every one of them and its timeout, so that the project runs its manifest's
checks: and checks_timeout_minutes again.`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			return a.editProjectChecks(clearProject, func(p *config.ProjectChecks) {
				if len(args) == 0 {
					*p = config.ProjectChecks{}
					return
				}
				var kept []config.NamedCommand
				for _, nc := range p.Commands {
					if nc.Name != args[0] {
						kept = append(kept, nc)
					}
				}
				p.Commands = kept
			})
		},
	}
	clear.Flags().StringVar(&clearProject, "project", "", "the main checkout of the project whose checks to remove, not the one in the working directory")
	show := &cobra.Command{Use: "show [--project <root>]", Short: "Print the project's own commands and timeout, its manifest's, which apply, and whether the action is on for it", Args: cobra.NoArgs,
		RunE: func(*cobra.Command, []string) error { return a.showProjectChecks(showProject) }}
	show.Flags().StringVar(&showProject, "project", "", "the main checkout of the project whose checks to show, not the one in the working directory")
	c.AddCommand(set, timeout, clear, show)
	return c
}

// checksScope is the project flai serve checks acts on (ADR-0341 §1): the one
// --project names, or the one in the working directory, by its main checkout.
// With neither it refuses; there is no every-project scope.
func (a *app) checksScope(project string) (string, error) {
	if project != "" {
		return a.agentScope(project, false)
	}
	repo, err := a.project()
	if err != nil {
		return "", fmt.Errorf("%w; or name a project with --project <root>", err)
	}
	return mainRootOf(repo), nil
}

// editProjectChecks applies edit to the entry of the project project names,
// or the working directory's, saves it, removing it when it is left setting
// nothing, and shows that project's checks.
func (a *app) editProjectChecks(project string, edit func(*config.ProjectChecks)) error {
	root, err := a.checksScope(project)
	if err != nil {
		return err
	}
	cfg, path, err := a.loadConfig()
	if err != nil {
		return err
	}
	p := cfg.Checks.Project(root)
	edit(&p)
	if cfg.Checks, err = cfg.Checks.WithProject(root, p); err != nil {
		return err
	}
	if err := config.Save(path, cfg); err != nil {
		return err
	}
	return a.showChecksOf(root)
}

// showProjectChecks shows the checks of the project project names, or the
// working directory's.
func (a *app) showProjectChecks(project string) error {
	root, err := a.checksScope(project)
	if err != nil {
		return err
	}
	return a.showChecksOf(root)
}

// checksShown is one place's checks as show --json gives them.
type checksShown struct {
	Commands       []config.NamedCommand `json:"commands"`
	TimeoutMinutes int                   `json:"timeout_minutes"`
}

// checksFromSaid and timeoutFromSaid are where a project's checks and its
// timeout came from, as show prints them.
var (
	checksFromSaid = map[string]string{
		serve.ChecksFromProject:  "this project's own, on this host",
		serve.ChecksFromHostWide: "the host-wide checks.commands, read for every project with none of its own",
		serve.ChecksFromManifest: "the manifest's checks:",
	}
	timeoutFromSaid = map[string]string{
		serve.ChecksFromProject:  "this project's own, on this host",
		serve.ChecksFromHostWide: "the host-wide checks.timeout_minutes",
		serve.ChecksFromManifest: "the manifest's checks_timeout_minutes",
		serve.ChecksFromDefault:  "the default",
	}
)

// showChecksOf prints the checks of the project at root (ADR-0341): its own
// on this host, the host-wide list when the host holds one, its manifest's,
// which apply and where they came from, and whether the checks action is on
// for it.
func (a *app) showChecksOf(root string) error {
	cfg, _, err := a.loadConfig()
	if err != nil {
		return err
	}
	m, err := manifest.Load(filepath.Join(root, manifest.File))
	if err != nil {
		return err
	}
	own := cfg.Checks.Project(root)
	applies := serve.ResolveProjectChecks(cfg.Checks, root, m)
	hostWide := len(cfg.Checks.Commands) > 0 || cfg.Checks.TimeoutMinutes > 0
	enabled := cfg.ActionEnabled(hostapi.ActionChecks, root)
	if a.jsonOut {
		listed := func(cmds []config.NamedCommand) []config.NamedCommand {
			if cmds == nil {
				return []config.NamedCommand{}
			}
			return cmds
		}
		manifestChecks, appliedCommands := m.Checks, applies.Commands
		if manifestChecks == nil {
			manifestChecks = []manifest.NamedCommand{}
		}
		if appliedCommands == nil {
			appliedCommands = []manifest.NamedCommand{}
		}
		shown := map[string]any{
			"project":  root,
			"override": checksShown{Commands: listed(own.Commands), TimeoutMinutes: own.TimeoutMinutes},
			"manifest": map[string]any{"checks": manifestChecks, "checks_timeout_minutes": m.ChecksTimeoutMinutes},
			"applies": map[string]any{"source": applies.Source, "commands": appliedCommands,
				"timeout_minutes": applies.TimeoutMinutes, "timeout_from": applies.TimeoutFrom},
			"enabled_here": enabled,
		}
		if hostWide {
			shown["host_wide"] = checksShown{Commands: listed(cfg.Checks.Commands), TimeoutMinutes: cfg.Checks.TimeoutMinutes}
		}
		return a.printJSON(shown)
	}
	fmt.Fprintf(a.out, "project: %s\n", root)
	if applies.Source == "" {
		fmt.Fprintln(a.out, "no command is named for this project: not here, not host-wide, and not in its manifest's checks:; flai serve checks set --name <name> -- <program> [args...] names one")
	} else {
		fmt.Fprintf(a.out, "commands: %s\n", checksFromSaid[applies.Source])
		for _, nc := range applies.Commands {
			fmt.Fprintf(a.out, "  %s: %s\n", nc.Name, quoteArgs(nc.Command))
		}
	}
	fmt.Fprintf(a.out, "timeout: %d minute%s (%s)\n", applies.TimeoutMinutes, map[bool]string{true: "", false: "s"}[applies.TimeoutMinutes == 1], timeoutFromSaid[applies.TimeoutFrom])
	if applies.Source != serve.ChecksFromHostWide && len(cfg.Checks.Commands) > 0 {
		fmt.Fprintln(a.out, "the host-wide checks.commands, not run for this project:")
		for _, nc := range cfg.Checks.Commands {
			fmt.Fprintf(a.out, "  %s: %s\n", nc.Name, quoteArgs(nc.Command))
		}
	}
	if applies.Source != serve.ChecksFromManifest && len(m.Checks) > 0 {
		fmt.Fprintln(a.out, "the manifest's checks:, not run while another list is named:")
		for _, nc := range m.Checks {
			fmt.Fprintf(a.out, "  %s: %s\n", nc.Name, quoteArgs(nc.Command))
		}
	}
	if enabled {
		fmt.Fprintln(a.out, "the checks action is on for this project; flai serve disable checks turns it off")
	} else {
		fmt.Fprintln(a.out, "the checks action is off for this project; flai serve enable checks turns it on")
	}
	return nil
}
