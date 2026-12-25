package serve

import (
	"cmp"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/actions"
	"github.com/bytepunx/system-flow/flai/internal/config"
	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/hostapi"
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
	// config.ChecksConfig.HostWideRefusal words it: every run is refused
	// with it, whatever Commands names.
	Refused string
	// Override, set by HostChecks, is the host's own entry for the project
	// under checks.projects, over which At resolves Commands and Timeout for
	// the commit a story's run checks (ADR-0353 §1): until then they are
	// unset. Nil when Commands and Timeout stand as given.
	Override *config.ProjectChecks
	// From says where Commands and Timeout came from, as At words it, which
	// the run's log names (ADR-0353 §6); empty when they stand as given.
	From string
	// Commit is the commit whose system-flow.yaml At read, empty when the
	// host's override named both and no manifest was read.
	Commit string
}

// HostChecks is the host's say, in cfg, about running checks for the stories
// of the project whose main checkout is root: whether the checks host action
// is on for it, the refusal every run gets while the host holds a host-wide
// list (ADR-0341 §4), and the project's own entry, over which At resolves a
// story's commands and timeout at the commit its run checks (ADR-0353). Its
// Commands and Timeout are unset until At resolves them.
func HostChecks(cfg config.Config, root string) ChecksConfig {
	own := cfg.Checks.Project(root)
	return ChecksConfig{
		Enabled:  cfg.ActionEnabled(hostapi.ActionChecks, root),
		Refused:  cfg.Checks.HostWideRefusal(),
		Override: &own,
	}
}

// ChecksAt is where a story's checks run reads its commands and timeout
// (ADR-0353 §1): the story, its worktree, in which git reads, and the commit
// the run checks, the one it records; empty for the worktree's head, as for a
// refusal decided before a run.
type ChecksAt struct {
	Story    string
	Worktree string
	Commit   string
}

// RunCommit is the commit a checks run given env records, the
// FLAI_KLUSTER_COMMIT its namespace's variables name, or empty for a run with
// no namespace, which checks the head of the story's worktree.
func RunCommit(env []string) string { return envValue(env, "FLAI_KLUSTER_COMMIT") }

// At is c resolved for the story's run at, as ADR-0353 §1 and §2 order it:
// the commands of the host's override for the project when it names any,
// else the checks: of system-flow.yaml at the commit the run checks, read
// with git show in the story's worktree, else none; the override's timeout,
// else that commit's checks_timeout_minutes, else DefaultChecksTimeout. Its
// From says where each came from. The manifest is read only for what the
// override leaves unset. A c that is Refused, or holds no Override, is
// answered as it stands. An error says the worktree is missing, or that git
// could not resolve its head or show the manifest at the commit, or that the
// manifest does not parse, naming the commit; main's manifest is never read
// in its place.
func (c ChecksConfig) At(git execx.Runner, at ChecksAt) (ChecksConfig, error) {
	if c.Refused != "" || c.Override == nil {
		return c, nil
	}
	own := *c.Override
	commit, m := "", manifest.Manifest{}
	if len(own.Commands) == 0 || own.TimeoutMinutes <= 0 {
		var err error
		if commit, m, err = manifestAt(git, at); err != nil {
			return ChecksConfig{}, err
		}
	}
	r := resolveChecks(own, m)
	out := c
	out.Override = nil
	out.Commands, out.Timeout, out.From, out.Commit = r.Commands, r.Timeout(), r.said(commit), commit
	return out, nil
}

// manifestAt is the commit at names, or its worktree's head when it names
// none, and the name, checks:, and checks_timeout_minutes of system-flow.yaml
// there, read with git in the worktree; an error names the commit and the
// fault, and what to do; the refusal of a story with no worktree carries
// the operator's Open the narrative (ADR-0402 § 2).
func manifestAt(git execx.Runner, at ChecksAt) (string, manifest.Manifest, error) {
	if info, err := os.Stat(at.Worktree); err != nil || !info.IsDir() {
		// the words keep the agent's command; the operator's step is the
		// button beside them (ADR-0402 § 3)
		return "", manifest.Manifest{}, actions.WithActions(fmt.Errorf("%s has no worktree at %s, in which its checks are read from system-flow.yaml at the commit they check; open one with flai stream open %s", at.Story, at.Worktree, at.Story),
			actions.OpenNarrative(at.Story))
	}
	commit := at.Commit
	if commit == "" {
		out, err := git.Run(at.Worktree, "git", "rev-parse", "--verify", "HEAD^{commit}")
		if commit = strings.TrimSpace(out); err != nil || commit == "" {
			return "", manifest.Manifest{}, fmt.Errorf("resolve the head of %s's worktree %s with git rev-parse, to read its checks from system-flow.yaml there: %w; commit on the story's branch and ask for its checks again", at.Story, at.Worktree, cmp.Or(err, errors.New("no commit")))
		}
	}
	data, err := git.Run(at.Worktree, "git", "show", commit+":system-flow.yaml")
	if err != nil {
		return "", manifest.Manifest{}, fmt.Errorf("read system-flow.yaml at %s with git show %s:system-flow.yaml in %s's worktree %s, for its checks: %w; commit the manifest on the story's branch and ask for its checks again", short(commit), commit, at.Story, at.Worktree, err)
	}
	m, err := manifest.ReadChecks([]byte(data))
	if err != nil {
		return "", manifest.Manifest{}, fmt.Errorf("system-flow.yaml at %s, on %s's branch, gives no checks: %w; fix it on the branch, commit, and ask for its checks again", short(commit), at.Story, err)
	}
	return commit, m, nil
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
// (ADR-0341 §4: while the host holds them, ChecksConfig.HostWideRefusal refuses every
// run instead). The lists are copies.
func ResolveProjectChecks(cfg config.ChecksConfig, root string, m manifest.Manifest) ResolvedChecks {
	return resolveChecks(cfg.Project(root), m)
}

// resolveChecks is ResolveProjectChecks for own, the project's own entry on
// the host, over m, the manifest its stories' checks read: main's, or a
// story's at the commit its run checks (ADR-0353 §1).
func resolveChecks(own config.ProjectChecks, m manifest.Manifest) ResolvedChecks {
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

// said is where r's commands and timeout came from, as a run's log names
// them (ADR-0353 §6): the host's override for the project, system-flow.yaml
// at commit by its short hash, or, for the timeout, the default.
func (r ResolvedChecks) said(commit string) string {
	from := func(source string) string {
		switch source {
		case ChecksFromProject:
			return "the host's override for the project"
		case ChecksFromManifest:
			return "system-flow.yaml at " + short(commit)
		}
		return "the default"
	}
	commands := "no commands are named"
	if r.Source != "" {
		commands = "the commands from " + from(r.Source)
	}
	return fmt.Sprintf("%s; the timeout of %d minutes from %s", commands, r.TimeoutMinutes, from(r.TimeoutFrom))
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
