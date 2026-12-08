package serve

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/config"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
)

// Substitute replaces {story} with story and {root} with root in each
// argument; nothing else is interpreted. Shared by the agent command
// (S-0079) and checks commands (S-0082), the two places an operator's
// argument list is run as it stands, never through a shell.
func Substitute(args []string, story, root string) []string {
	out := make([]string, len(args))
	r := strings.NewReplacer("{story}", story, "{root}", root)
	for i, a := range args {
		out[i] = r.Replace(a)
	}
	return out
}

// ChecksConfig is the operator's say about running checks for a story in
// review (S-0082): the named commands, run in order in the story's
// worktree, and how long one run of all of them together may take.
type ChecksConfig struct {
	Enabled  bool
	Commands []manifest.NamedCommand
	Timeout  time.Duration
	// Refused, when set, is why no checks run on this host at all, as
	// HostWideRefusal words it: every run is refused with it, whatever
	// Commands names.
	Refused string
}

// HostWideRefusal is why every checks run on this host is refused while its
// configuration holds the retired host-wide checks list or timeout, naming
// them and the two commands that settle it (ADR-0341 §4), or "" when it holds
// neither.
func HostWideRefusal(cfg config.ChecksConfig) string {
	if !cfg.HostWideHeld() {
		return ""
	}
	var held []string
	if len(cfg.Commands) > 0 {
		names := make([]string, len(cfg.Commands))
		for i, nc := range cfg.Commands {
			names[i] = nc.Name
		}
		held = append(held, "checks.commands: "+strings.Join(names, ", "))
	}
	if cfg.TimeoutMinutes > 0 {
		held = append(held, fmt.Sprintf("checks.timeout_minutes: %d", cfg.TimeoutMinutes))
	}
	return fmt.Sprintf("this host's configuration still holds a host-wide checks list (%s), which reaches no project since ADR-0341: "+
		"every checks run on this host is refused until the operator moves it to the projects it was written for with "+
		"flai serve checks move --to <root> [--to <root> ...], or removes it with flai serve checks clear --host-wide",
		strings.Join(held, "; "))
}

// DefaultChecksTimeout is used when the operator has not set one.
const DefaultChecksTimeout = 15 * time.Minute

// Where a project's checks or their timeout come from (ADR-0341 §1, §2), as
// ResolvedChecks says it.
const (
	// ChecksFromProject is the project's own entry under checks.projects.
	ChecksFromProject = "project"
	// ChecksFromManifest is the manifest's checks: or checks_timeout_minutes.
	ChecksFromManifest = "manifest"
	// ChecksFromDefault is DefaultChecksTimeout, when nothing sets one.
	ChecksFromDefault = "default"
)

// ResolvedChecks is the commands one project's stories are checked with and
// the time one run of them may take, each with where it came from.
type ResolvedChecks struct {
	// Commands are the checks that run, in order; nil when none is named.
	Commands []manifest.NamedCommand
	// Source is where Commands came from: ChecksFromProject,
	// ChecksFromManifest, or "" when none is named.
	Source string
	// TimeoutMinutes bounds one run of every command together.
	TimeoutMinutes int
	// TimeoutFrom is where TimeoutMinutes came from: ChecksFromProject,
	// ChecksFromManifest, or ChecksFromDefault.
	TimeoutFrom string
}

// Timeout is TimeoutMinutes as a duration.
func (r ResolvedChecks) Timeout() time.Duration {
	return time.Duration(r.TimeoutMinutes) * time.Minute
}

// ResolveProjectChecks is the checks and timeout of the project whose main
// checkout is root, given the host's checks settings and the project's
// manifest (ADR-0341 §1, §2). The commands are the project's own entry's when
// it names any, else the manifest's checks:, never a merge. The timeout is
// resolved apart: the project's own, else the manifest's
// checks_timeout_minutes, else DefaultChecksTimeout. Neither another
// project's entry nor the retired host-wide list or timeout is ever read
// (ADR-0341 §4: while the host holds them, HostWideRefusal refuses every
// run instead). The lists are copies.
func ResolveProjectChecks(cfg config.ChecksConfig, root string, m manifest.Manifest) ResolvedChecks {
	own := cfg.Project(root)
	var out ResolvedChecks
	switch {
	case len(own.Commands) > 0:
		out.Commands, out.Source = copyCommands(own.Commands), ChecksFromProject
	case len(m.Checks) > 0:
		out.Commands, out.Source = copyCommands(m.Checks), ChecksFromManifest
	}
	switch {
	case own.TimeoutMinutes > 0:
		out.TimeoutMinutes, out.TimeoutFrom = own.TimeoutMinutes, ChecksFromProject
	case m.ChecksTimeoutMinutes > 0:
		out.TimeoutMinutes, out.TimeoutFrom = m.ChecksTimeoutMinutes, ChecksFromManifest
	default:
		out.TimeoutMinutes, out.TimeoutFrom = int(DefaultChecksTimeout/time.Minute), ChecksFromDefault
	}
	return out
}

// copyCommands copies named commands, the host configuration's or the
// manifest's, each argument list too, into the manifest's type, which a checks
// run takes.
func copyCommands[C config.NamedCommand | manifest.NamedCommand](cmds []C) []manifest.NamedCommand {
	out := make([]manifest.NamedCommand, len(cmds))
	for i, nc := range cmds {
		c := manifest.NamedCommand(nc)
		c.Command = slices.Clone(c.Command)
		out[i] = c
	}
	return out
}
