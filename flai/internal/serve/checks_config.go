package serve

import (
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
}

// DefaultChecksTimeout is used when the operator has not set one.
const DefaultChecksTimeout = 15 * time.Minute

// ResolveChecks is the operator's real choice of where to name checks: the
// host's own configuration, when it names any, else the manifest's. Never
// both, never a merge of the two.
func ResolveChecks(hostCommands, manifestCommands []manifest.NamedCommand) []manifest.NamedCommand {
	if len(hostCommands) > 0 {
		return hostCommands
	}
	return manifestCommands
}

// Where a project's checks or their timeout come from (ADR-0341 §1, §2), as
// ResolvedChecks says it.
const (
	// ChecksFromProject is the project's own entry under checks.projects.
	ChecksFromProject = "project"
	// ChecksFromHostWide is the host-wide checks.commands or
	// checks.timeout_minutes, the legacy keys ADR-0341 §4 retires.
	ChecksFromHostWide = "host-wide"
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
	// ChecksFromHostWide, ChecksFromManifest, or "" when none is named.
	Source string
	// TimeoutMinutes bounds one run of every command together.
	TimeoutMinutes int
	// TimeoutFrom is where TimeoutMinutes came from: ChecksFromProject,
	// ChecksFromManifest, ChecksFromHostWide, or ChecksFromDefault.
	TimeoutFrom string
}

// Timeout is TimeoutMinutes as a duration.
func (r ResolvedChecks) Timeout() time.Duration {
	return time.Duration(r.TimeoutMinutes) * time.Minute
}

// ResolveProjectChecks is the checks and timeout of the project whose main
// checkout is root, given the host's checks settings and the project's
// manifest (ADR-0341 §1, §2). The commands are the project's own entry's when
// it names any, else the host-wide list when it names any (the legacy reach
// S-0886 replaces), else the manifest's checks:, never a merge. The timeout
// is resolved apart: the project's own, else the manifest's
// checks_timeout_minutes, else the host-wide one, else DefaultChecksTimeout.
// No other project's entry is ever read. The lists are copies.
func ResolveProjectChecks(cfg config.ChecksConfig, root string, m manifest.Manifest) ResolvedChecks {
	own := cfg.Project(root)
	var out ResolvedChecks
	switch {
	case len(own.Commands) > 0:
		out.Commands, out.Source = manifestCommands(own.Commands), ChecksFromProject
	case len(cfg.Commands) > 0:
		out.Commands, out.Source = manifestCommands(cfg.Commands), ChecksFromHostWide
	case len(m.Checks) > 0:
		out.Commands, out.Source = slices.Clone(m.Checks), ChecksFromManifest
	}
	switch {
	case own.TimeoutMinutes > 0:
		out.TimeoutMinutes, out.TimeoutFrom = own.TimeoutMinutes, ChecksFromProject
	case m.ChecksTimeoutMinutes > 0:
		out.TimeoutMinutes, out.TimeoutFrom = m.ChecksTimeoutMinutes, ChecksFromManifest
	case cfg.TimeoutMinutes > 0:
		out.TimeoutMinutes, out.TimeoutFrom = cfg.TimeoutMinutes, ChecksFromHostWide
	default:
		out.TimeoutMinutes, out.TimeoutFrom = int(DefaultChecksTimeout/time.Minute), ChecksFromDefault
	}
	return out
}

// manifestCommands copies the host configuration's named commands into the
// manifest's type, which a checks run takes.
func manifestCommands(cmds []config.NamedCommand) []manifest.NamedCommand {
	out := make([]manifest.NamedCommand, len(cmds))
	for i, nc := range cmds {
		out[i] = manifest.NamedCommand{Name: nc.Name, Command: slices.Clone(nc.Command)}
	}
	return out
}
