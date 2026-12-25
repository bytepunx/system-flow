package serve

import (
	"errors"
	"fmt"

	"github.com/bytepunx/system-flow/flai/internal/actions"
	"github.com/bytepunx/system-flow/flai/internal/hostapi"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// The checks configuration a checks run of flai serve's kluster pass gets
// for a story, or why it gets none, in a refusal's words for who reads them,
// with the operator's steps they name (ADR-0353, ADR-0402).

// klusterReader is who reads a refusal's words: a story's agent, whose
// words keep the commands beside the operator's buttons, or the operator,
// whose words name the buttons and no command to type (ADR-0402 § 3).
type klusterReader int

const (
	// agentReads is a refusal a story's agent reads: an answer to its
	// request, or its asked job's end.
	agentReads klusterReader = iota
	// operatorReads is a refusal the operator reads, such as a state job's
	// skipped step.
	operatorReads
)

// checksRefusal is why a checks run for a story gets nothing, in a refusal's
// words that say what to do, empty when it gets its run: unread when it is
// the manifest, or its kluster: block, at the namespace's commit that cannot
// be read; deploy when the namespace is not deployed at the story branch's
// head with a deploy that passed, which a deploy first puts right
// (deployFirst); and acts, the operator's steps the words name otherwise
// (ADR-0402).
type checksRefusal struct {
	why    string
	unread bool
	deploy bool
	acts   []actions.Action
}

// checksReady is the checks configuration and the namespace's variables a
// checks run for story gets, or why it gets none, in a refusal's words that
// say what to do, for the story's agent: the checks host action off, with
// the operator's Turn on checks, a configuration or a record that cannot be
// read, the namespace not deployed at the story branch's head with a deploy
// that passed: at the head itself, or, with atHead, as kluster.AtHead judges
// it (klusterEnvWhy), deploy saying so; a kluster: block that cannot be read
// at the commit the namespace was deployed at; or no checks named, or a
// manifest that cannot be read, at that commit, which the run checks
// (ADR-0353 §1), unread saying it is the block or the manifest unread.
func (p *klusterPass) checksReady(repo *workitem.Repo, story string, atHead bool) (ChecksConfig, []string, checksRefusal) {
	cfg, why, acts := checksHostOf(p.o, repo, agentReads)
	if why != "" {
		return ChecksConfig{}, nil, checksRefusal{why: why, acts: acts}
	}
	_, env, why, err := klusterEnvWhy(repo, story, gitOf(p.o), p.o.Host.Enabled, atHead)
	var unreadBlock *blockUnreadError
	switch {
	case err != nil:
		p.o.Logger.Warn("kluster checks not run", "component", "serve", "root", p.e.Root, "story", story, "err", err.Error())
		// a block that cannot be read at the namespace's commit refuses the
		// run, as a manifest there does (ADR-0353 §3)
		return ChecksConfig{}, nil, checksRefusal{why: fmt.Sprintf("flai serve could not give the checks %s's namespace (%v)", story, err), unread: errors.As(err, &unreadBlock)}
	case env == nil:
		return ChecksConfig{}, nil, checksRefusal{why: why, deploy: true}
	}
	cfg, why, unread, acts := checksAtFor(p.o, repo, cfg, story, RunCommit(env), agentReads)
	if why != "" {
		if unread {
			p.o.Logger.Warn("kluster checks not run", "component", "serve", "root", p.e.Root, "story", story, "commit", RunCommit(env), "err", why)
		}
		return ChecksConfig{}, nil, checksRefusal{why: why, unread: unread, acts: acts}
	}
	return cfg, env, checksRefusal{}
}

// checksConfigOf is the checks configuration of story's run at commit, the
// head of its worktree when empty, as o's checks host action gives it, or
// why flai serve runs no checks for it, in a refusal's words naming what to
// do for the story's agent: checksConfigFor's, without its actions.
func checksConfigOf(o Options, repo *workitem.Repo, story, commit string) (ChecksConfig, string) {
	cfg, why, _ := checksConfigFor(o, repo, story, commit)
	return cfg, why
}

// checksConfigFor is checksConfigOf with the operator's steps its refusal
// names, as actions (ADR-0402): checksHostOf's, then checksAt's.
func checksConfigFor(o Options, repo *workitem.Repo, story, commit string) (ChecksConfig, string, []actions.Action) {
	cfg, why, acts := checksHostOf(o, repo, agentReads)
	if why != "" {
		return ChecksConfig{}, why, acts
	}
	cfg, why, _, acts = checksAtFor(o, repo, cfg, story, commit, agentReads)
	return cfg, why, acts
}

// checksHostOf is the host's say about the project's checks in repo as o's
// checks host action gives it, or why flai serve runs no checks for any of
// its stories, in a refusal's words for who reads them naming what the
// operator does: the checks host action off, with the operator's Turn on
// checks, a host-wide list the host still holds
// (config.ChecksConfig.HostWideRefusal), or a host configuration that cannot
// be read. A story's commands and timeout are checksAt's.
func checksHostOf(o Options, repo *workitem.Repo, who klusterReader) (ChecksConfig, string, []actions.Action) {
	off := "the checks host action is off for this project: turning it on is the operator's, with **Turn on checks** or flai serve enable checks"
	if who == operatorReads {
		off = "the checks host action is off for this project: turning it on is the operator's, with **Turn on checks** or the checks toggle on the Features page"
	}
	turnOn := []actions.Action{actions.TurnOn(hostapi.ActionChecks)}
	if o.Checks == nil {
		return ChecksConfig{}, off, turnOn
	}
	cfg, err := o.Checks(repo)
	switch {
	case err != nil:
		return ChecksConfig{}, fmt.Sprintf("flai serve could not read the project's checks (%v)", err), nil
	case !cfg.Enabled:
		return ChecksConfig{}, off, turnOn
	case cfg.Refused != "":
		return ChecksConfig{}, cfg.Refused, nil
	}
	return cfg, "", nil
}

// checksAt is cfg, the host's say, resolved for story's run at commit, the
// head of its worktree when empty (ChecksConfig.At, ADR-0353 §1), or why it
// runs nothing, in words for who reads them: no checks named, which the
// operator names in the Checks section of the Features page, a step no
// action takes since settings.check needs the check's command, or, with
// unread, a manifest at the commit that git cannot show or that does not
// parse, never main's in its place.
func checksAt(o Options, repo *workitem.Repo, cfg ChecksConfig, story, commit string, who klusterReader) (_ ChecksConfig, why string, unread bool) {
	cfg, why, unread, _ = checksAtFor(o, repo, cfg, story, commit, who)
	return cfg, why, unread
}

// checksAtFor is checksAt with the operator's steps an unread refusal names,
// as actions: those the error reading the checks carries, such as Open the
// narrative of a story with no worktree (S-1043).
func checksAtFor(o Options, repo *workitem.Repo, cfg ChecksConfig, story, commit string, who klusterReader) (_ ChecksConfig, why string, unread bool, acts []actions.Action) {
	if cfg.Override != nil {
		at, err := cfg.At(gitOf(o), ChecksAt{Story: story, Worktree: repo.WorktreePath(story), Commit: commit})
		if err != nil {
			return ChecksConfig{}, fmt.Sprintf("flai serve could not read the checks of %s: %v", story, err), true, carriedActions(err)
		}
		cfg = at
	}
	if len(cfg.Commands) == 0 {
		where := ""
		if cfg.Commit != "" {
			where = fmt.Sprintf(" by the host's override or by system-flow.yaml at %s on %s's branch", short(cfg.Commit), story)
		}
		how := "in the Checks section of the Features page or with flai serve checks set, or as checks: in the manifest"
		if who == operatorReads {
			how = "in the Checks section of the Features page, or as checks: in the manifest"
		}
		return ChecksConfig{}, "no checks are named for this project" + where + ": naming them is the operator's, " + how, false, nil
	}
	return cfg, "", false, nil
}
