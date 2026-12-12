package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/bytepunx/system-flow/flai/internal/config"
	"github.com/bytepunx/system-flow/flai/internal/hostmigrate"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
)

// flai migrate settings: the host settings a project's manifest now holds
// over the host's configuration, listed, and copied into the manifest of
// each project flai serve serves (ADR-0371 part 1 and 2).
func newMigrateSettingsCmd(a *app) *cobra.Command {
	var dryRun bool
	c := &cobra.Command{
		Use:   "settings [<key>]",
		Short: "List the host settings a project's manifest now holds, or copy one into each served project's system-flow.yaml",
		Long: `With no key, lists each host setting that a project's manifest now holds over
the host's configuration (ADR-0371): the host's value, or unset, and the value
of each project flai serve serves, or unset, or why its manifest cannot be
read. The served projects are the registered projects and the repositories
below the folders named for import, each once, as flai serve serves them.

With a key, writes the host's value into the system-flow.yaml of each served
project that does not set the key, checked as flai manifest set checks it,
and commits system-flow.yaml alone in that project's main checkout, whatever
the manifest's autocommit says; the commit message names the setting and says
the value came from the host configuration. A project that sets its own value
is left as it is and named. When the host does not set the key there is
nothing to write: every project falls back to the same default without it. A
project whose system-flow.yaml has uncommitted changes, whose manifest cannot
be read, or that is not a git repository is refused and named, nothing is
written there, and the others go on; the exit status is then 1. An unknown key
is refused, naming the keys there are. The host's value is left as it is: it
stays the fallback of each project that unsets the key. Run with --dry-run
first: it names every write and commit it would make and changes nothing.

flai guard refuses the writing form, with a key and without --dry-run, to
every sub-agent and every session flai serve started (ADR-0371): the operator
runs it in their own shell. The listing and --dry-run are allowed.

The keys: ` + strings.Join(hostmigrate.Keys(), ", ") + `.`,
		Example: `  flai migrate settings
  flai migrate settings agent.auto_restarts --dry-run
  flai migrate settings agent.auto_restarts
  flai migrate settings agent.auto_restarts --json`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			if len(args) == 0 {
				return a.listHostSettings()
			}
			return a.migrateHostSetting(args[0], dryRun)
		},
	}
	c.Flags().BoolVar(&dryRun, "dry-run", false, "name every write and commit it would make, changing nothing")
	return c
}

// servedProjects are the host's configuration and the projects flai serve
// serves on this host, each with its manifest or why it cannot be read.
func (a *app) servedProjects() (config.Config, []hostmigrate.Project, error) {
	cfg, _, err := a.loadConfig()
	if err != nil {
		return config.Config{}, nil, err
	}
	roots, err := hostmigrate.ServedRoots(a.serveDir(), cfg.ImportRoots)
	if err != nil {
		return config.Config{}, nil, err
	}
	return cfg, hostmigrate.ReadProjects(roots), nil
}

// projectSetting is a served project's own value of a host setting, as the
// listing shows it.
type projectSetting struct {
	Root  string `json:"root"`
	Value string `json:"value"`
	Set   bool   `json:"set"`
	Error string `json:"error,omitempty"`
}

// hostSetting is a host setting a project now holds, as the listing shows
// it: the host's value and each served project's.
type hostSetting struct {
	Key      string           `json:"key"`
	Host     string           `json:"host"`
	HostSet  bool             `json:"host_set"`
	Projects []projectSetting `json:"projects"`
}

// listHostSettings prints each host setting a project now holds, with the
// host's value and each served project's (ADR-0371 part 1).
func (a *app) listHostSettings() error {
	cfg, projects, err := a.servedProjects()
	if err != nil {
		return err
	}
	var listed []hostSetting
	for _, s := range hostmigrate.Settings() {
		host, hostSet := s.Host(cfg)
		h := hostSetting{Key: s.Key, Host: host, HostSet: hostSet, Projects: []projectSetting{}}
		for _, step := range hostmigrate.Plan(s, cfg, projects) {
			p := projectSetting{Root: step.Root}
			switch step.Outcome {
			case hostmigrate.Keep:
				p.Value, p.Set = step.Project, true
			case hostmigrate.Refused:
				p.Error = step.Reason
			}
			h.Projects = append(h.Projects, p)
		}
		listed = append(listed, h)
	}
	if a.jsonOut {
		return a.printJSON(map[string]any{"settings": listed})
	}
	for _, h := range listed {
		fmt.Fprintf(a.out, "%s: host %s\n", h.Key, valueOrUnset(h.Host, h.HostSet))
		if len(h.Projects) == 0 {
			fmt.Fprintln(a.out, "  no project is served on this host: flai serve project add, or flai serve import add, names one")
			continue
		}
		unset := false
		for _, p := range h.Projects {
			if p.Error != "" {
				fmt.Fprintf(a.out, "  %s: cannot be read: %s\n", p.Root, p.Error)
				continue
			}
			fmt.Fprintf(a.out, "  %s: %s\n", p.Root, valueOrUnset(p.Value, p.Set))
			unset = unset || !p.Set
		}
		if unset && h.HostSet {
			fmt.Fprintf(a.out, "  flai migrate settings %s writes the host's %s into each project that leaves it unset; --dry-run names each write first\n", h.Key, h.Host)
		}
	}
	return nil
}

// valueOrUnset is value, or unset when it is not set.
func valueOrUnset(value string, set bool) string {
	if !set {
		return "unset"
	}
	return value
}

// settingMigration is what flai migrate settings did, or with --dry-run
// would do, on one project: the plan's step, and for a write the commit's
// message and, once made, its short hash.
type settingMigration struct {
	hostmigrate.Step
	Message string `json:"message,omitempty"`
	Commit  string `json:"commit,omitempty"`
}

// migrateHostSetting carries out the plan of migrating the host setting key
// into each served project's manifest, or with dryRun names what it would
// do, and exits 1 when any project was refused (ADR-0371 part 2).
func (a *app) migrateHostSetting(key string, dryRun bool) error {
	s, err := hostmigrate.Lookup(key)
	if err != nil {
		return err
	}
	cfg, projects, err := a.servedProjects()
	if err != nil {
		return err
	}
	host, hostSet := s.Host(cfg)
	steps := hostmigrate.Plan(s, cfg, projects)
	done := make([]settingMigration, len(steps))
	counts := map[hostmigrate.Outcome]int{}
	for i, step := range steps {
		done[i] = settingMigration{Step: step}
		if step.Outcome == hostmigrate.Write {
			a.migrateInto(&done[i], dryRun)
		}
		counts[done[i].Outcome]++
	}
	if !dryRun && counts[hostmigrate.Write] > 0 {
		a.logger().Info("host setting migrated", "component", "cmd", "key", key,
			"written", counts[hostmigrate.Write], "kept", counts[hostmigrate.Keep], "refused", counts[hostmigrate.Refused])
	}
	if a.jsonOut {
		if err := a.printJSON(map[string]any{"key": key, "host": host, "host_set": hostSet, "dry_run": dryRun, "projects": done}); err != nil {
			return err
		}
	} else {
		a.printSettingMigration(key, host, hostSet, dryRun, done, counts)
	}
	if n := counts[hostmigrate.Refused]; n > 0 {
		return &exitError{code: 1, msg: fmt.Sprintf("migrate %s: refused %d of %d served project(s), each named with its reason; nothing is written in those, so clear what each reason names and run flai migrate settings %s again", key, n, len(done), key)}
	}
	return nil
}

// migrationMessage is the message of the commit that writes the host's
// value of key into a project's manifest.
func migrationMessage(key, value string) string {
	return fmt.Sprintf("chore: set %s to %s from the host configuration (flai migrate settings)", key, value)
}

// migrateInto writes the host's value of m's setting into the manifest at
// m's root and commits system-flow.yaml alone there, or with dryRun checks
// that it could; it refuses, writing nothing, a project that is not a git
// repository, whose system-flow.yaml has uncommitted changes, or whose
// manifest's validation refuses the value.
func (a *app) migrateInto(m *settingMigration, dryRun bool) {
	refuse := func(reason string) {
		m.Outcome, m.Reason, m.Message = hostmigrate.Refused, reason, ""
	}
	m.Message = migrationMessage(m.Key, m.Host)
	path := filepath.Join(m.Root, manifest.File)
	status, err := a.runner.Run(m.Root, "git", "status", "--porcelain", "--", manifest.File)
	if err != nil {
		refuse(fmt.Sprintf("read the git status of %s in %s: %s; the write could not be committed there, so nothing is written; make %s a git repository's checkout, or set the key there yourself with flai manifest set %s=%s", manifest.File, m.Root, oneLine(err.Error()), m.Root, m.Key, m.Host))
		return
	}
	if status = strings.TrimSpace(status); status != "" {
		refuse(fmt.Sprintf("%s in %s has uncommitted changes (%s), so nothing is written there; commit or discard them, as git status shows in %s, then migrate again", manifest.File, m.Root, oneLine(status), m.Root))
		return
	}
	before, err := os.ReadFile(path)
	if err != nil {
		refuse(fmt.Sprintf("read %s in %s: %v; nothing is written there; fix it so that flai check passes there, then migrate again", manifest.File, m.Root, err))
		return
	}
	set := []manifest.Assignment{{Key: m.Key, Value: m.Host}}
	if dryRun {
		if _, err := manifest.EditSettings(before, set, nil); err != nil {
			refuse(settingRefusal(m, err))
		}
		return
	}
	if err := manifest.WriteSettings(path, set, nil); err != nil {
		refuse(settingRefusal(m, err))
		return
	}
	if _, err := a.runner.Run(m.Root, "git", "commit", "-q", "-m", m.Message, "--", manifest.File); err != nil {
		reason := fmt.Sprintf("commit %s in %s: %s; the write is undone, so nothing is changed there; clear what git said, then migrate again", manifest.File, m.Root, oneLine(err.Error()))
		if rerr := os.WriteFile(path, before, 0o644); rerr != nil {
			reason = fmt.Sprintf("commit %s in %s: %s; undoing the write failed too (%v), so restore it with git checkout -- %s there, then migrate again", manifest.File, m.Root, oneLine(err.Error()), rerr, manifest.File)
		}
		refuse(reason)
		return
	}
	if sha, err := a.runner.Run(m.Root, "git", "rev-parse", "--short", "HEAD"); err == nil {
		m.Commit = strings.TrimSpace(sha)
	}
}

// settingRefusal says why the manifest's validation refuses writing m's
// setting, and that nothing is written.
func settingRefusal(m *settingMigration, err error) string {
	return fmt.Sprintf("write %s=%s into %s in %s: %s; nothing is written there; fix it so that flai check passes there, then migrate again", m.Key, m.Host, manifest.File, m.Root, oneLine(err.Error()))
}

// printSettingMigration prints, for each served project, what migrating key
// did or with dryRun would do, then the counts.
func (a *app) printSettingMigration(key, host string, hostSet, dryRun bool, done []settingMigration, counts map[hostmigrate.Outcome]int) {
	fmt.Fprintf(a.out, "%s: host %s\n", key, valueOrUnset(host, hostSet))
	if len(done) == 0 {
		fmt.Fprintln(a.out, "  no project is served on this host, so there is nothing to migrate: flai serve project add, or flai serve import add, names one")
		return
	}
	for _, m := range done {
		switch m.Outcome {
		case hostmigrate.Write:
			if dryRun {
				fmt.Fprintf(a.out, "  %s: would write %s: %s into %s and commit it alone: %s\n", m.Root, key, m.Host, manifest.File, m.Message)
			} else {
				fmt.Fprintf(a.out, "  %s: written %s: %s, committed %s: %s\n", m.Root, key, m.Host, m.Commit, m.Message)
			}
		case hostmigrate.Keep:
			fmt.Fprintf(a.out, "  %s: left as it is: it sets its own %s, %s\n", m.Root, key, m.Project)
		case hostmigrate.Nothing:
			fmt.Fprintf(a.out, "  %s: nothing to do: the host does not set %s, so the project falls back to the same default without it\n", m.Root, key)
		case hostmigrate.Refused:
			fmt.Fprintf(a.out, "  %s: refused: %s\n", m.Root, m.Reason)
		}
	}
	verb, tail := "written", "the host's value is left as it is: it stays the fallback of each project that unsets it (ADR-0371)"
	if dryRun {
		verb, tail = "would write", "nothing is changed (--dry-run)"
	}
	fmt.Fprintf(a.out, "%s %d, left %d, nothing to do %d, refused %d; %s\n", verb, counts[hostmigrate.Write], counts[hostmigrate.Keep], counts[hostmigrate.Nothing], counts[hostmigrate.Refused], tail)
}
